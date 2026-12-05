// Package fontsubset implements the font subsetting capability through the
// separately installed epub-font provider.
package fontsubset

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/liyafly/epub-handbook/internal/book"
	"github.com/liyafly/epub-handbook/internal/editset"
	"github.com/liyafly/epub-handbook/internal/extern"
	"github.com/liyafly/epub-handbook/internal/report"
	opfscan "github.com/liyafly/epub-handbook/internal/scan/opf"
)

// CapabilityID is the contract id for font subsetting.
const CapabilityID = "epub.font.subset"

const (
	providerReportSchemaVersion = 3
	legacyProviderReportVersion = 2
	maxProviderReportBytes      = 8 << 20
)

type providerArtifact struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type providerOutputArtifact struct {
	Path     string   `json:"path"`
	SHA256   string   `json:"sha256"`
	Warnings []string `json:"warnings"`
}

type providerFontMeta struct {
	Source  string `json:"source"`
	SHA256  string `json:"sha256"`
	Bytes   int64  `json:"bytes"`
	Glyphs  int    `json:"glyphs"`
	Outline string `json:"outline"`
}

type providerFontOutput struct {
	SHA256  string   `json:"sha256"`
	Bytes   int64    `json:"bytes"`
	Glyphs  int      `json:"glyphs"`
	Outline string   `json:"outline"`
	Axes    []string `json:"axes"`
}

type providerVariation struct {
	Mode string `json:"mode"`
}

type providerFontUsage struct {
	Mode               string `json:"mode"`
	RequiredCodepoints *int   `json:"requiredCodepoints"`
	RequiredSequences  *int   `json:"requiredSequences"`
}

type providerUsageReport struct {
	Mode            string   `json:"mode"`
	Algorithm       string   `json:"algorithm"`
	FallbackReasons []string `json:"fallbackReasons"`
}

type providerFontDigest struct {
	SHA256 string `json:"sha256"`
	Bytes  int64  `json:"bytes"`
}

type providerFontResult struct {
	Target             string             `json:"target"`
	ManifestID         string             `json:"manifestId"`
	MediaType          string             `json:"mediaType"`
	Action             string             `json:"action"`
	Reason             string             `json:"reason"`
	SourceFont         providerFontMeta   `json:"sourceFont"`
	Original           providerFontDigest `json:"original"`
	Output             providerFontOutput `json:"output"`
	Variation          providerVariation  `json:"variation"`
	Usage              providerFontUsage  `json:"usage"`
	RequiredCodepoints *int               `json:"requiredCodepoints"`
	NotInMaster        []string           `json:"notInMaster"`
	NotInMasterCount   *int               `json:"notInMasterCount"`
	// NotInMasterBodyCount 是缺字里正文实际出现的部分（epub-font 2.2.0 起提供，可缺省）。
	NotInMasterBodyCount *int                       `json:"notInMasterBodyCount"`
	Checks               map[string]json.RawMessage `json:"checks"`
	OK                   bool                       `json:"ok"`
	Warnings             []string                   `json:"warnings"`
}

type providerSubsetReport struct {
	SchemaVersion   int                     `json:"schemaVersion"`
	Tool            string                  `json:"tool"`
	ProviderVersion string                  `json:"providerVersion"`
	FontTools       string                  `json:"fontTools"`
	Input           providerArtifact        `json:"input"`
	Fonts           []providerFontResult    `json:"fonts"`
	Usage           *providerUsageReport    `json:"usage"`
	OK              bool                    `json:"ok"`
	Output          *providerOutputArtifact `json:"output"`
}

type providerFontSummary struct {
	Target               string                    `json:"target"`
	Action               string                    `json:"action"`
	Reason               string                    `json:"reason"`
	MasterSHA256         string                    `json:"masterSHA256"`
	OriginalSHA256       string                    `json:"originalSHA256"`
	OutputSHA256         string                    `json:"outputSHA256"`
	MasterBytes          int64                     `json:"masterBytes"`
	OriginalBytes        int64                     `json:"originalBytes"`
	OutputBytes          int64                     `json:"outputBytes"`
	MasterGlyphs         int                       `json:"masterGlyphs"`
	OutputGlyphs         int                       `json:"outputGlyphs"`
	RequiredCodepoints   *int                      `json:"requiredCodepoints"`
	NotInMaster          []string                  `json:"notInMaster"`
	NotInMasterCount     *int                      `json:"notInMasterCount"`
	NotInMasterBodyCount *int                      `json:"notInMasterBodyCount,omitempty"`
	Checks               map[string]map[string]any `json:"checks"`
	Warnings             []string                  `json:"warnings"`
	Usage                *providerFontUsage        `json:"usage,omitempty"`
}

type providerReportSummary struct {
	SchemaVersion    int                   `json:"schemaVersion"`
	ProviderVersion  string                `json:"providerVersion"`
	FontToolsVersion string                `json:"fontToolsVersion"`
	InputSHA256      string                `json:"inputSHA256"`
	OutputSHA256     string                `json:"outputSHA256"`
	OK               bool                  `json:"ok"`
	Fonts            []providerFontSummary `json:"fonts"`
	Usage            *providerUsageReport  `json:"usage,omitempty"`
	Warnings         []string              `json:"warnings"`
}

// Params contains the user-selected font master configuration.
type Params struct {
	FontConfig string
	ToolPath   string // Provider executable; empty means `epub-font` on PATH.
}

// Run subsets manifest fonts against the complete font masters available to
// the provider. It applies only changed font entries to the in-memory book;
// the pipeline writes the final EPUB once after the complete redline gate.
func Run(ctx context.Context, b *book.Book, p Params) (report.Result, error) {
	res := report.Result{Capability: CapabilityID, Status: report.StatusComplete}
	if err := ctx.Err(); err != nil {
		return res, err
	}
	if len(b.ModifiedNames()) > 0 {
		return failure(&res, "font-subset.stale-input", "font subsetting requires the unmodified input EPUB; run it before applying in-memory edits")
	}
	input := b.InputPath()
	if input == "" {
		return failure(&res, "font-subset.input-missing", "font subset requires an EPUB file input")
	}
	input, err := filepath.Abs(input)
	if err != nil {
		return failure(&res, "font-subset.input-path-invalid", err.Error())
	}
	manifestItems, err := readManifestItems(ctx, b)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return res, err
		}
		return failure(&res, "font-subset.manifest-invalid", err.Error())
	}
	manifestFontItems := make([]opfscan.ManifestItem, 0, len(manifestItems))
	seenFontPaths := make(map[string]struct{}, len(manifestItems))
	manifestPaths := make(map[string]struct{}, len(manifestItems))
	for _, item := range manifestItems {
		if item.ArchivePath == "" {
			continue
		}
		manifestPaths[item.ArchivePath] = struct{}{}
		fontItem := isFont(item.ArchivePath, item.MediaType)
		prefix, err := b.OriginalPrefixContext(ctx, item.ArchivePath, 4)
		if errors.Is(err, book.ErrMissingEntry) {
			if fontItem {
				if _, seen := seenFontPaths[item.ArchivePath]; !seen {
					seenFontPaths[item.ArchivePath] = struct{}{}
					manifestFontItems = append(manifestFontItems, item)
				}
			}
			continue
		}
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return res, err
			}
			return res, fmt.Errorf("inspect EPUB resource %q: %w", item.ArchivePath, err)
		}
		if isFontMagic(prefix) && !isFontMediaType(item.MediaType) {
			return failure(&res, "font-subset.disguised-font", item.ArchivePath)
		}
		if fontItem {
			if _, seen := seenFontPaths[item.ArchivePath]; seen {
				continue
			}
			seenFontPaths[item.ArchivePath] = struct{}{}
			manifestFontItems = append(manifestFontItems, item)
		}
	}
	unmanifestedFonts := make([]string, 0)
	for _, name := range b.OriginalNames() {
		if _, manifested := manifestPaths[name]; manifested {
			continue
		}
		if !isFont(name, "") {
			prefix, err := b.OriginalPrefixContext(ctx, name, 4)
			if err != nil {
				if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
					return res, err
				}
				return res, fmt.Errorf("inspect EPUB resource %q: %w", name, err)
			}
			if !isFontMagic(prefix) {
				continue
			}
		}
		if _, manifested := manifestPaths[name]; !manifested {
			unmanifestedFonts = append(unmanifestedFonts, name)
		}
	}
	if len(unmanifestedFonts) > 0 {
		return failure(&res, "font-subset.unmanifested-font", strings.Join(unmanifestedFonts, ", "))
	}
	if len(manifestFontItems) == 0 {
		return failure(&res, "font-subset.no-fonts", "the EPUB has no manifest fonts to subset")
	}
	fontPaths := make([]string, 0, len(manifestFontItems))
	for _, item := range manifestFontItems {
		fontPaths = append(fontPaths, item.ArchivePath)
	}
	tool := p.ToolPath
	if tool == "" {
		tool = "epub-font"
	}
	if err := extern.Require(tool); err != nil {
		return failure(&res, "font-subset.provider-missing", "install the epub-font provider and retry")
	}
	workspace, cleanup, err := extern.TempDir("", "epub-font-subset-")
	if err != nil {
		return failure(&res, "font-subset.workspace-failed", err.Error())
	}
	defer func() { _ = cleanup() }()

	candidatePath := filepath.Join(workspace, "subset.epub")
	argv := []string{tool, "subset", input, "--out", candidatePath}
	if p.FontConfig != "" {
		configPath, err := filepath.Abs(p.FontConfig)
		if err != nil {
			return failure(&res, "font-subset.config-path-invalid", err.Error())
		}
		argv = append(argv, "--config", configPath)
	}
	provider, err := extern.Run(ctx, workspace, argv)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return res, err
		}
		return failure(&res, "font-subset.provider-failed", providerDetail(provider, err))
	}
	if provider.ExitCode != 0 {
		if provider.ExitCode == 2 {
			return failure(&res, "font-subset.provider-rejected-input", providerDetail(provider, fmt.Errorf("provider exit code %d", provider.ExitCode)))
		}
		return failure(&res, "font-subset.check-failed", providerDetail(provider, fmt.Errorf("provider exit code %d", provider.ExitCode)))
	}
	providerReportPath := filepath.Join(workspace, "subset.font-report.json")
	providerReportBytes, err := readProviderReport(ctx, providerReportPath)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return res, err
		}
		return failure(&res, "font-subset.report-invalid", err.Error())
	}
	var reportVersion struct {
		SchemaVersion int `json:"schemaVersion"`
	}
	if err := json.Unmarshal(providerReportBytes, &reportVersion); err != nil {
		return failure(&res, "font-subset.report-invalid", fmt.Sprintf("decode provider report: %v", err))
	}
	if reportVersion.SchemaVersion == 1 {
		return failure(&res, "font-subset.provider-outdated", "provider report schemaVersion 1 is no longer supported; install the current provider with `uv tool install --editable --reinstall tools-font/epub-font`")
	}
	if reportVersion.SchemaVersion != legacyProviderReportVersion && reportVersion.SchemaVersion != providerReportSchemaVersion {
		return failure(&res, "font-subset.report-invalid", fmt.Sprintf("unsupported provider report schemaVersion %d", reportVersion.SchemaVersion))
	}
	var reportedTargets struct {
		Fonts []struct {
			Target string `json:"target"`
		} `json:"fonts"`
	}
	if err := json.Unmarshal(providerReportBytes, &reportedTargets); err != nil {
		return failure(&res, "font-subset.report-invalid", fmt.Sprintf("decode provider report: %v", err))
	}
	reportedFonts := make(map[string]struct{}, len(reportedTargets.Fonts))
	for _, font := range reportedTargets.Fonts {
		if _, ok := manifestPaths[font.Target]; !ok {
			return failure(&res, "font-subset.report-invalid", fmt.Sprintf("provider report target %q is not a current manifest font", font.Target))
		}
		if _, duplicate := reportedFonts[font.Target]; duplicate {
			return failure(&res, "font-subset.report-invalid", fmt.Sprintf("provider report repeats font target %q", font.Target))
		}
		reportedFonts[font.Target] = struct{}{}
	}
	unhandledFonts := make([]string, 0)
	for _, item := range manifestFontItems {
		if _, ok := reportedFonts[item.ArchivePath]; !ok {
			unhandledFonts = append(unhandledFonts, item.ArchivePath)
		}
	}
	if len(unhandledFonts) > 0 {
		return failure(&res, "font-subset.unhandled-font", strings.Join(unhandledFonts, ", "))
	}

	candidate, err := book.OpenContext(ctx, candidatePath)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return res, err
		}
		return failure(&res, "font-subset.output-invalid", fmt.Sprintf("provider did not produce a valid EPUB: %v", err))
	}
	defer candidate.Close()
	if !slices.Equal(b.OriginalNames(), candidate.OriginalNames()) {
		return failure(&res, "font-subset.entry-set-changed", "provider changed EPUB entry names or order")
	}
	providerReport, findings, err := validateProviderReport(ctx, providerReportBytes, input, candidatePath, b, candidate, manifestFontItems)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return res, err
		}
		return failure(&res, "font-subset.report-invalid", err.Error())
	}

	edits := make([]editset.Edit, 0, len(fontPaths))
	changed := make([]string, 0, len(fontPaths))
	for _, fontPath := range fontPaths {
		original, err := b.CurrentContext(ctx, fontPath)
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return res, err
			}
			return failure(&res, "font-subset.input-font-missing", fmt.Sprintf("%s: %v", fontPath, err))
		}
		subset, err := candidate.OriginalContext(ctx, fontPath)
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return res, err
			}
			return failure(&res, "font-subset.output-font-missing", fmt.Sprintf("%s: %v", fontPath, err))
		}
		if bytes.Equal(original, subset) {
			continue
		}
		edits = append(edits, editset.Edit{Path: fontPath, Offset: 0, Length: int64(len(original)), Replacement: subset})
		changed = append(changed, fontPath)
	}
	if err := b.Apply(edits); err != nil {
		return failure(&res, "font-subset.apply-failed", err.Error())
	}
	res.Facts = map[string]any{
		"provider":       "epub-font",
		"fontEntries":    fontPaths,
		"changedFonts":   changed,
		"providerLog":    strings.ReplaceAll(providerDetail(provider, nil), workspace, "<provider-workspace>"),
		"providerReport": providerReport,
	}
	res.Findings = append(res.Findings, findings...)
	return res, nil
}

func readProviderReport(ctx context.Context, path string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return nil, fmt.Errorf("provider report is missing or unreadable: %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("provider report is not a regular file")
	}
	if info.Size() <= 0 || info.Size() > maxProviderReportBytes {
		return nil, fmt.Errorf("provider report size %d is outside the 1..%d byte limit", info.Size(), maxProviderReportBytes)
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open provider report: %w", err)
	}
	defer file.Close()
	openedInfo, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("stat provider report: %w", err)
	}
	if !openedInfo.Mode().IsRegular() || openedInfo.Size() <= 0 || openedInfo.Size() > maxProviderReportBytes {
		return nil, fmt.Errorf("provider report changed or exceeds the %d byte limit", maxProviderReportBytes)
	}
	data, err := io.ReadAll(io.LimitReader(file, maxProviderReportBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read provider report: %w", err)
	}
	if len(data) == 0 || len(data) > maxProviderReportBytes {
		return nil, fmt.Errorf("provider report exceeds the %d byte limit or is empty", maxProviderReportBytes)
	}
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("provider report is not valid UTF-8")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return data, nil
}

func validateProviderReport(ctx context.Context, data []byte, inputPath, outputPath string, source, candidate *book.Book,
	manifestFontItems []opfscan.ManifestItem) (providerReportSummary, []report.Finding, error) {
	var providerReport providerSubsetReport
	if err := json.Unmarshal(data, &providerReport); err != nil {
		return providerReportSummary{}, nil, fmt.Errorf("decode provider report: %w", err)
	}
	if providerReport.SchemaVersion != providerReportSchemaVersion && providerReport.SchemaVersion != legacyProviderReportVersion {
		return providerReportSummary{}, nil, fmt.Errorf("unsupported provider report schemaVersion %d", providerReport.SchemaVersion)
	}
	if providerReport.SchemaVersion == providerReportSchemaVersion {
		if providerReport.Usage == nil {
			return providerReportSummary{}, nil, fmt.Errorf("provider report is missing usage metadata")
		}
		algorithm := map[string]string{"book": "book-v1", "css": "css-conservative-v1"}[providerReport.Usage.Mode]
		if algorithm == "" || providerReport.Usage.Algorithm != algorithm {
			return providerReportSummary{}, nil, fmt.Errorf("provider report has unsupported usage mode or algorithm")
		}
		if err := validateWarningList("usage.fallbackReasons", providerReport.Usage.FallbackReasons); err != nil {
			return providerReportSummary{}, nil, err
		}
	}
	if providerReport.Tool != "epub-font subset" || providerReport.ProviderVersion == "" || providerReport.FontTools == "" {
		return providerReportSummary{}, nil, fmt.Errorf("provider report is missing tool or version identity")
	}
	if len(providerReport.ProviderVersion) > 100 || len(providerReport.FontTools) > 100 {
		return providerReportSummary{}, nil, fmt.Errorf("provider report version field is too long")
	}
	if !providerReport.OK || providerReport.Output == nil {
		return providerReportSummary{}, nil, fmt.Errorf("provider report does not describe a successful output")
	}
	inputPathMatches := filepath.Clean(providerReport.Input.Path) == filepath.Clean(inputPath)
	outputPathMatches := filepath.Clean(providerReport.Output.Path) == filepath.Clean(outputPath)
	if !inputPathMatches || !outputPathMatches {
		return providerReportSummary{}, nil, fmt.Errorf("provider report paths do not match the input and candidate")
	}
	if !validSHA256(providerReport.Input.SHA256) || !validSHA256(providerReport.Output.SHA256) {
		return providerReportSummary{}, nil, fmt.Errorf("provider report contains an invalid EPUB SHA-256")
	}
	inputSHA, err := source.InputSHA256Context(ctx)
	if err != nil {
		return providerReportSummary{}, nil, fmt.Errorf("hash provider input: %w", err)
	}
	if providerReport.Input.SHA256 != inputSHA {
		return providerReportSummary{}, nil, fmt.Errorf("provider input SHA-256 does not match the open source EPUB")
	}
	outputSHA, err := candidate.InputSHA256Context(ctx)
	if err != nil {
		return providerReportSummary{}, nil, fmt.Errorf("hash provider candidate: %w", err)
	}
	if providerReport.Output.SHA256 != outputSHA {
		return providerReportSummary{}, nil, fmt.Errorf("provider output SHA-256 does not match the candidate EPUB")
	}
	if providerReport.Output.Warnings == nil {
		return providerReportSummary{}, nil, fmt.Errorf("provider report output.warnings must be an array")
	}
	if err := validateWarningList("output.warnings", providerReport.Output.Warnings); err != nil {
		return providerReportSummary{}, nil, err
	}
	if len(providerReport.Fonts) != len(manifestFontItems) {
		return providerReportSummary{}, nil, fmt.Errorf("provider report fonts count %d does not match manifest scope", len(providerReport.Fonts))
	}

	manifestFonts := make(map[string]opfscan.ManifestItem, len(manifestFontItems))
	fontPaths := make([]string, 0, len(manifestFontItems))
	for _, item := range manifestFontItems {
		manifestFonts[item.ArchivePath] = item
		fontPaths = append(fontPaths, item.ArchivePath)
	}
	seen := make(map[string]struct{}, len(providerReport.Fonts))
	summary := providerReportSummary{
		SchemaVersion:    providerReport.SchemaVersion,
		ProviderVersion:  providerReport.ProviderVersion,
		FontToolsVersion: providerReport.FontTools,
		InputSHA256:      providerReport.Input.SHA256,
		OutputSHA256:     providerReport.Output.SHA256,
		OK:               providerReport.OK,
		Fonts:            make([]providerFontSummary, 0, len(providerReport.Fonts)),
		Warnings:         cloneStrings(providerReport.Output.Warnings),
		Usage:            cloneProviderUsage(providerReport.Usage),
	}
	findings := make([]report.Finding, 0)
	for _, font := range providerReport.Fonts {
		if font.Target == "" || len(font.Target) > 2048 || font.ManifestID == "" || font.MediaType == "" {
			return providerReportSummary{}, nil, fmt.Errorf("provider report has an incomplete font target")
		}
		manifestItem, ok := manifestFonts[font.Target]
		if !ok {
			return providerReportSummary{}, nil, fmt.Errorf("provider report target %q is not a current manifest font", font.Target)
		}
		if font.ManifestID != manifestItem.ID || font.MediaType != manifestItem.MediaType {
			return providerReportSummary{}, nil, fmt.Errorf("provider report manifest identity does not match font target %q", font.Target)
		}
		if _, duplicate := seen[font.Target]; duplicate {
			return providerReportSummary{}, nil, fmt.Errorf("provider report repeats font target %q", font.Target)
		}
		seen[font.Target] = struct{}{}
		if !font.OK {
			return providerReportSummary{}, nil, fmt.Errorf("provider report marks font %q as failed", font.Target)
		}
		if providerReport.SchemaVersion == providerReportSchemaVersion {
			if !validFontUsage(providerReport.Usage.Mode, font.Usage) {
				return providerReportSummary{}, nil, fmt.Errorf("provider report has invalid usage facts for %q", font.Target)
			}
			if providerReport.Usage.Mode == "book" && font.Usage.Mode != "book" {
				return providerReportSummary{}, nil, fmt.Errorf("book usage report contains a narrower font scope for %q", font.Target)
			}
			if font.Action == "subset" && font.RequiredCodepoints != nil && *font.RequiredCodepoints != *font.Usage.RequiredCodepoints {
				return providerReportSummary{}, nil, fmt.Errorf("provider requiredCodepoints does not match usage facts for %q", font.Target)
			}
		}
		sourceFont := font.SourceFont
		if sourceFont.Source == "" || len(sourceFont.Source) > 4096 || sourceFont.Bytes < 0 || sourceFont.Glyphs < 0 || sourceFont.Outline == "" ||
			!validSHA256(sourceFont.SHA256) {
			return providerReportSummary{}, nil, fmt.Errorf("provider report has invalid master facts for %q", font.Target)
		}
		if font.Output.Bytes < 0 || font.Output.Glyphs < 0 || font.Output.Outline == "" || !validSHA256(font.Output.SHA256) {
			return providerReportSummary{}, nil, fmt.Errorf("provider report has invalid output facts for %q", font.Target)
		}
		if err := validateWarningList("font.warnings", font.Warnings); err != nil {
			return providerReportSummary{}, nil, fmt.Errorf("%s: %w", font.Target, err)
		}
		checks, err := summarizeProviderChecks(font.Checks)
		if err != nil {
			return providerReportSummary{}, nil, fmt.Errorf("%s: %w", font.Target, err)
		}
		if _, ok := font.Checks["independent-coverage"]; !ok {
			return providerReportSummary{}, nil, fmt.Errorf("provider report is missing the independent-coverage check for %q", font.Target)
		}
		original, err := source.OriginalContext(ctx, font.Target)
		if err != nil {
			return providerReportSummary{}, nil, fmt.Errorf("read source font %s: %w", font.Target, err)
		}
		if !validSHA256(font.Original.SHA256) || font.Original.SHA256 != sha256Hex(original) || font.Original.Bytes != int64(len(original)) {
			return providerReportSummary{}, nil, fmt.Errorf("provider original SHA-256 or size does not match %q", font.Target)
		}
		outputFont, err := candidate.OriginalContext(ctx, font.Target)
		if err != nil {
			return providerReportSummary{}, nil, fmt.Errorf("read candidate font %s: %w", font.Target, err)
		}
		if font.Output.SHA256 != sha256Hex(outputFont) || font.Output.Bytes != int64(len(outputFont)) {
			return providerReportSummary{}, nil, fmt.Errorf("provider output SHA-256 or size does not match %q", font.Target)
		}
		if sourceFont.Source != "epub:"+font.Target || sourceFont.SHA256 != font.Original.SHA256 {
			return providerReportSummary{}, nil, fmt.Errorf("source font must be the original EPUB target %q with a matching SHA-256", font.Target)
		}
		switch font.Action {
		case "subset":
			if font.Variation.Mode != "static" && font.Variation.Mode != "instance" {
				return providerReportSummary{}, nil, fmt.Errorf("provider report has unsupported subset variation mode %q for %q", font.Variation.Mode, font.Target)
			}
			if font.Output.Axes == nil || len(font.Output.Axes) != 0 {
				return providerReportSummary{}, nil, fmt.Errorf("subset output for %q must have an empty axes array", font.Target)
			}
			if font.RequiredCodepoints == nil || *font.RequiredCodepoints < 0 || font.NotInMasterCount == nil || *font.NotInMasterCount < 0 || font.NotInMaster == nil {
				return providerReportSummary{}, nil, fmt.Errorf("provider report has incomplete subset counts for %q", font.Target)
			}
			if body := font.NotInMasterBodyCount; body != nil && (*body < 0 || *body > *font.NotInMasterCount) {
				return providerReportSummary{}, nil, fmt.Errorf("provider report has inconsistent notInMasterBodyCount for %q", font.Target)
			}
			if len(font.NotInMaster) > 200 || len(font.NotInMaster) > *font.NotInMasterCount {
				return providerReportSummary{}, nil, fmt.Errorf("provider report has inconsistent notInMaster details for %q", font.Target)
			}
			for _, missing := range font.NotInMaster {
				if missing == "" || len(missing) > 128 {
					return providerReportSummary{}, nil, fmt.Errorf("provider report has invalid notInMaster item for %q", font.Target)
				}
			}
		case "preserve":
			if font.Reason != "math-table" || font.RequiredCodepoints != nil || font.NotInMaster != nil || font.NotInMasterCount != nil || font.NotInMasterBodyCount != nil {
				return providerReportSummary{}, nil, fmt.Errorf("provider report has invalid preserve facts for %q", font.Target)
			}
			if font.Output.Axes == nil || len(font.Output.Axes) != 0 {
				return providerReportSummary{}, nil, fmt.Errorf("preserve output for %q must have an empty axes array", font.Target)
			}
			hasMath, err := fontHasMathTable(original)
			if err != nil {
				return providerReportSummary{}, nil, fmt.Errorf("cannot verify MATH table for %q: %w", font.Target, err)
			}
			if !hasMath {
				return providerReportSummary{}, nil, fmt.Errorf("provider claimed preserve for %q, but the original font has no MATH table", font.Target)
			}
			if font.Original.SHA256 != font.Output.SHA256 || !bytes.Equal(original, outputFont) {
				return providerReportSummary{}, nil, fmt.Errorf("provider did not preserve MATH font bytes for %q", font.Target)
			}
		default:
			return providerReportSummary{}, nil, fmt.Errorf("provider report has unsupported action %q for %q", font.Action, font.Target)
		}
		fontSummary := providerFontSummary{
			Target: font.Target, Action: font.Action, Reason: font.Reason,
			MasterSHA256: sourceFont.SHA256, OriginalSHA256: font.Original.SHA256, OutputSHA256: font.Output.SHA256,
			MasterBytes: sourceFont.Bytes, OriginalBytes: font.Original.Bytes, OutputBytes: font.Output.Bytes,
			MasterGlyphs: sourceFont.Glyphs, OutputGlyphs: font.Output.Glyphs,
			RequiredCodepoints: font.RequiredCodepoints, NotInMaster: cloneOptionalStrings(font.NotInMaster),
			NotInMasterCount: font.NotInMasterCount, NotInMasterBodyCount: font.NotInMasterBodyCount,
			Checks: checks, Warnings: cloneStrings(font.Warnings),
		}
		if providerReport.SchemaVersion == providerReportSchemaVersion {
			fontSummary.Usage = new(font.Usage)
		}
		summary.Fonts = append(summary.Fonts, fontSummary)
		if font.NotInMasterCount != nil && *font.NotInMasterCount > 0 {
			detail := fmt.Sprintf("%d required characters are absent from the master font; fallback fonts must cover them", *font.NotInMasterCount)
			if body := font.NotInMasterBodyCount; body != nil {
				detail = fmt.Sprintf("%d required characters are absent from the master font (%d in body text, %d from CSS/config/generated text); fallback fonts must cover them",
					*font.NotInMasterCount, *body, *font.NotInMasterCount-*body)
			}
			if len(font.NotInMaster) > 0 {
				examples := font.NotInMaster
				if len(examples) > 10 {
					examples = examples[:10]
				}
				detail += "; examples: " + strings.Join(examples, ", ")
			}
			findings = append(findings, report.Finding{
				Level: "warn", ID: "font-subset.not-in-master", Title: "Font master lacks required characters",
				Detail: detail, Location: font.Target,
			})
		}
		for _, warning := range font.Warnings {
			if font.NotInMasterCount != nil && *font.NotInMasterCount > 0 && strings.Contains(warning, "required characters are not in the master font") {
				continue
			}
			findings = append(findings, report.Finding{
				Level: "warn", ID: "font-subset.provider-warning", Title: "Font subset provider reported a warning",
				Detail: warning, Location: font.Target,
			})
		}
	}

	for _, fontPath := range fontPaths {
		original, err := source.OriginalContext(ctx, fontPath)
		if err != nil {
			return providerReportSummary{}, nil, fmt.Errorf("read source font %s: %w", fontPath, err)
		}
		outputFont, err := candidate.OriginalContext(ctx, fontPath)
		if err != nil {
			return providerReportSummary{}, nil, fmt.Errorf("read candidate font %s: %w", fontPath, err)
		}
		if !bytes.Equal(original, outputFont) {
			if _, reported := seen[fontPath]; !reported {
				return providerReportSummary{}, nil, fmt.Errorf("provider changed unreported font target %q", fontPath)
			}
		}
	}
	for _, warning := range providerReport.Output.Warnings {
		findings = append(findings, report.Finding{
			Level: "warn", ID: "font-subset.provider-output-warning", Title: "Font subset provider reported an EPUB warning",
			Detail: warning, Location: "EPUB output",
		})
	}
	if providerReport.Usage != nil && len(providerReport.Usage.FallbackReasons) > 0 {
		findings = append(findings, report.Finding{
			Level: "warn", ID: "font-subset.usage-fallback", Title: "Font usage analysis broadened a subset",
			Detail:   fmt.Sprintf("%d conservative fallback(s); %s", len(providerReport.Usage.FallbackReasons), providerReport.Usage.FallbackReasons[0]),
			Location: "EPUB font usage",
		})
	}
	return summary, findings, nil
}

func validFontUsage(reportMode string, usage providerFontUsage) bool {
	if usage.RequiredCodepoints == nil || usage.RequiredSequences == nil ||
		*usage.RequiredCodepoints < 0 || *usage.RequiredCodepoints > 0x110000 ||
		*usage.RequiredSequences < 0 || *usage.RequiredSequences > maxProviderReportBytes {
		return false
	}
	switch reportMode {
	case "book":
		return usage.Mode == "book"
	case "css":
		return usage.Mode == "css" || usage.Mode == "book"
	default:
		return false
	}
}

func cloneProviderUsage(usage *providerUsageReport) *providerUsageReport {
	if usage == nil {
		return nil
	}
	cloned := *usage
	cloned.FallbackReasons = slices.Clone(usage.FallbackReasons)
	return &cloned
}

// fontHasMathTable inspects the table directory without depending on the Python
// provider. TTC collections and WOFF2 require container decoders and are rejected.
func fontHasMathTable(data []byte) (bool, error) {
	if len(data) < 4 {
		return false, errors.New("font header is truncated")
	}
	switch string(data[:4]) {
	case "wOF2":
		return false, errors.New("WOFF2 fonts are not supported for preserve validation")
	case "ttcf":
		return false, errors.New("TTC collections are not supported for preserve validation")
	case "wOFF":
		return woffHasMathTable(data)
	case "\x00\x01\x00\x00", "OTTO", "true", "typ1":
		return sfntHasMathTable(data)
	default:
		return false, fmt.Errorf("unsupported font signature %q", data[:4])
	}
}

func sfntHasMathTable(data []byte) (bool, error) {
	if len(data) < 12 {
		return false, errors.New("SFNT header is truncated")
	}
	numTables := int(binary.BigEndian.Uint16(data[4:6]))
	const headerSize, recordSize = 12, 16
	directorySize := numTables * recordSize
	if directorySize > len(data)-headerSize {
		return false, errors.New("SFNT table directory is truncated")
	}
	for index := range numTables {
		record := data[headerSize+index*recordSize : headerSize+(index+1)*recordSize]
		if string(record[:4]) != "MATH" {
			continue
		}
		offset := uint64(binary.BigEndian.Uint32(record[8:12]))
		length := uint64(binary.BigEndian.Uint32(record[12:16]))
		directoryEnd := uint64(headerSize + directorySize)
		if length == 0 || offset < directoryEnd || offset > uint64(len(data)) || length > uint64(len(data))-offset {
			return false, errors.New("SFNT MATH table is empty or outside the font file")
		}
		return true, nil
	}
	return false, nil
}

func woffHasMathTable(data []byte) (bool, error) {
	const headerSize, recordSize = 44, 20
	if len(data) < headerSize {
		return false, errors.New("WOFF header is truncated")
	}
	totalLength := uint64(binary.BigEndian.Uint32(data[8:12]))
	if totalLength != uint64(len(data)) {
		return false, errors.New("WOFF length does not match the font file")
	}
	numTables := int(binary.BigEndian.Uint16(data[12:14]))
	directorySize := numTables * recordSize
	if directorySize > len(data)-headerSize {
		return false, errors.New("WOFF table directory is truncated")
	}
	for index := range numTables {
		record := data[headerSize+index*recordSize : headerSize+(index+1)*recordSize]
		if string(record[:4]) != "MATH" {
			continue
		}
		offset := uint64(binary.BigEndian.Uint32(record[4:8]))
		compressedLength := uint64(binary.BigEndian.Uint32(record[8:12]))
		originalLength := uint64(binary.BigEndian.Uint32(record[12:16]))
		directoryEnd := uint64(headerSize + directorySize)
		if compressedLength == 0 || originalLength == 0 || offset < directoryEnd || offset > uint64(len(data)) || compressedLength > uint64(len(data))-offset {
			return false, errors.New("WOFF MATH table is empty or outside the font file")
		}
		return true, nil
	}
	return false, nil
}

func summarizeProviderChecks(raw map[string]json.RawMessage) (map[string]map[string]any, error) {
	if len(raw) == 0 || len(raw) > 32 {
		return nil, fmt.Errorf("provider report checks must contain 1..32 entries")
	}
	checks := make(map[string]map[string]any, len(raw))
	for name, encoded := range raw {
		if name == "" || len(name) > 100 {
			return nil, fmt.Errorf("provider report has an invalid check name")
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(encoded, &fields); err != nil || fields == nil {
			return nil, fmt.Errorf("provider report check %q is not an object", name)
		}
		passedRaw, ok := fields["ok"]
		if !ok {
			return nil, fmt.Errorf("provider report check %q is missing ok", name)
		}
		var passed bool
		if err := json.Unmarshal(passedRaw, &passed); err != nil || !passed {
			return nil, fmt.Errorf("provider report check %q did not pass", name)
		}
		decoder := json.NewDecoder(bytes.NewReader(encoded))
		decoder.UseNumber()
		var details map[string]any
		if err := decoder.Decode(&details); err != nil || details == nil {
			return nil, fmt.Errorf("provider report check %q cannot be retained", name)
		}
		checks[name] = details
	}
	return checks, nil
}

func validateWarningList(name string, warnings []string) error {
	if warnings == nil || len(warnings) > 64 {
		return fmt.Errorf("provider report %s must be an array of at most 64 warnings", name)
	}
	for _, warning := range warnings {
		if strings.TrimSpace(warning) == "" || len(warning) > 4096 {
			return fmt.Errorf("provider report %s contains an empty or oversized warning", name)
		}
	}
	return nil
}

func validSHA256(value string) bool {
	if len(value) != sha256.Size*2 || value != strings.ToLower(value) {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil
}

func sha256Hex(data []byte) string {
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:])
}

func cloneStrings(values []string) []string {
	cloned := make([]string, len(values))
	copy(cloned, values)
	return cloned
}

func cloneOptionalStrings(values []string) []string {
	if values == nil {
		return nil
	}
	return cloneStrings(values)
}

func readManifestItems(ctx context.Context, b *book.Book) ([]opfscan.ManifestItem, error) {
	container, err := b.CurrentContext(ctx, opfscan.ContainerPath)
	if err != nil {
		return nil, fmt.Errorf("read container.xml: %w", err)
	}
	opfPath, err := opfscan.FindOPFPath(container)
	if err != nil {
		return nil, err
	}
	opfBytes, err := b.CurrentContext(ctx, opfPath)
	if err != nil {
		return nil, fmt.Errorf("read package document: %w", err)
	}
	pkg, err := opfscan.Parse(opfPath, opfBytes)
	if err != nil {
		return nil, err
	}
	return pkg.Manifest, nil
}

func isFont(archivePath, mediaType string) bool {
	if isFontMediaType(mediaType) {
		return true
	}
	switch strings.ToLower(filepath.Ext(archivePath)) {
	case ".ttf", ".otf", ".woff", ".woff2", ".ttc", ".otc":
		return true
	default:
		return false
	}
}

func isFontMediaType(mediaType string) bool {
	mediaType = strings.ToLower(strings.TrimSpace(mediaType))
	return strings.Contains(mediaType, "font") || mediaType == "application/vnd.ms-opentype"
}

func isFontMagic(data []byte) bool {
	if len(data) < 4 {
		return false
	}
	switch string(data[:4]) {
	case "\x00\x01\x00\x00", "OTTO", "true", "typ1", "ttcf", "wOFF", "wOF2":
		return true
	default:
		return false
	}
}

func providerDetail(result extern.CmdResult, err error) string {
	parts := make([]string, 0, 3)
	if err != nil {
		parts = append(parts, err.Error())
	}
	if detail := excerpt(result.Stderr); detail != "" {
		parts = append(parts, detail)
	}
	if detail := excerpt(result.Stdout); detail != "" {
		parts = append(parts, detail)
	}
	if len(parts) == 0 {
		return "provider did not return diagnostic output"
	}
	return strings.Join(parts, ": ")
}

func excerpt(data []byte) string {
	const limit = 4096
	value := strings.ToValidUTF8(strings.TrimSpace(string(data)), "�")
	if len(value) > limit {
		value = value[:limit] + "…"
	}
	return value
}

func failure(res *report.Result, id, detail string) (report.Result, error) {
	res.Status = report.StatusFailed
	res.Findings = append(res.Findings, report.Finding{
		Level: "error", ID: id, Title: "Font subsetting failed", Detail: detail,
	})
	return *res, nil
}
