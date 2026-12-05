package csscleanup

// Test-only: composes the same edit helpers the write path calls directly,
// so the sanitize tests exercise live code through one convenient entry point.

import (
	"github.com/liyafly/epub-handbook/internal/editset"
	"github.com/liyafly/epub-handbook/internal/scan/css"
)

// sanitizeCSS retains the old test-facing convenience signature. The write
// path below uses the individual edit-producing helpers directly, so a parse
// error never results in a replacement string being written.
func sanitizeCSS(value string) (string, int) {
	data := []byte(value)
	edits, rewrites, err := sanitizeCSSData("<css>", data)
	if err != nil {
		return value, 0
	}
	cleaned, err := editset.Apply("<css>", data, edits)
	if err != nil {
		return value, 0
	}
	return string(cleaned), rewrites
}

func sanitizeCSSData(path string, data []byte) ([]editset.Edit, int, error) {
	ornament, err := ornamentEditsFor(path, data)
	if err != nil {
		return nil, 0, err
	}
	cleaned, err := editset.Apply(path, data, ornament)
	if err != nil {
		return nil, 0, err
	}
	sheet, err := css.Parse(cleaned)
	if err != nil {
		return nil, 0, err
	}
	missing, err := missingSemicolonEdits(path, cleaned, sheet)
	if err != nil {
		return nil, 0, err
	}
	fixed, err := editset.Apply(path, cleaned, missing)
	if err != nil {
		return nil, 0, err
	}
	sheet, err = css.Parse(fixed)
	if err != nil {
		return nil, 0, err
	}
	embeddedFamilies := map[string]bool{}
	collectEmbeddedFontFamilies(fixed, sheet, embeddedFamilies)
	fontEdits, rewrites, err := fontFamilyEdits(path, fixed, sheet, embeddedFamilies)
	if err != nil {
		return nil, 0, err
	}
	// Return edits in the original coordinate space. Each later pass was
	// rebased by composing the in-memory projection, just as fileModel.patch
	// does for a multi-stage cleanup.
	all := append([]editset.Edit(nil), ornament...)
	var missingOriginal []editset.Edit
	if len(missing) > 0 {
		// Translate the edits from the ornament projection to original offsets.
		missingOriginal, err = rebaseCSSStage(path, data, ornament, missing)
		if err != nil {
			return nil, 0, err
		}
		all = append(all, missingOriginal...)
	}
	if len(fontEdits) > 0 {
		// fontEdits are relative to the fixed projection. First map them
		// back through the missing-semicolon edits into the ornament
		// projection, then through ornament deletion into the original.
		translated, err := rebaseCSSStage(path, cleaned, missing, fontEdits)
		if err != nil {
			return nil, 0, err
		}
		translated, err = rebaseCSSStage(path, data, ornament, translated)
		if err != nil {
			return nil, 0, err
		}
		all = append(all, translated...)
	}
	return all, rewrites, editset.Validate(all)
}

// rebaseCSSStage is a small local adapter around fileModel's coordinate
// composition. It applies old edits to a synthetic path and maps new edits by
// searching the unchanged source boundaries. The cleanup Run path uses
// fileModel.patch; this helper only serves the compatibility sanitizeCSS API.
func rebaseCSSStage(path string, base []byte, old, next []editset.Edit) ([]editset.Edit, error) {
	if len(old) == 0 {
		return append([]editset.Edit(nil), next...), nil
	}
	projected, err := editset.Apply(path, base, old)
	if err != nil {
		return nil, err
	}
	var out []editset.Edit
	for _, e := range next {
		offset, length, err := rebaseRange(e.Offset, e.Length, old, len(projected))
		if err != nil {
			return nil, err
		}
		out = append(out, editset.Replace(path, offset, length, e.Replacement))
	}
	return out, nil
}
