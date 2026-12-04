package docguard

// Repository hygiene rules that used to live only as AGENTS.md prose. Each test
// names the rule it replaces; the prose was deleted when the test landed.

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// trackedTextFiles lists git-tracked UTF-8 files (skips binaries and LICENSES/).
func trackedTextFiles(t *testing.T, root string) map[string]string {
	t.Helper()
	out, err := exec.Command("git", "-C", root, "ls-files", "-z").Output()
	if err != nil {
		t.Skipf("git ls-files unavailable: %v", err)
	}
	files := map[string]string{}
	for rel := range strings.SplitSeq(string(out), "\x00") {
		if rel == "" || strings.HasPrefix(rel, "LICENSES/") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil || bytes.IndexByte(raw, 0) >= 0 || !utf8.Valid(raw) {
			continue
		}
		files[rel] = string(raw)
	}
	return files
}

// TestNoPrivatePaths replaces "不提交私人路径": no home-directory paths in
// tracked files.
func TestNoPrivatePaths(t *testing.T) {
	root := repoRoot(t)
	re := regexp.MustCompile(`/Users/[A-Za-z0-9._-]+/|/home/[a-z][a-z0-9._-]*/|[A-Za-z]:\\Users\\`)
	for rel, text := range trackedTextFiles(t, root) {
		if strings.HasPrefix(rel, "internal/docguard/") {
			continue
		}
		if m := re.FindString(text); m != "" {
			t.Errorf("%s: private home path %q; use a placeholder", rel, m)
		}
	}
}

// TestNoPrivateBookNames replaces "不提交真实书名": book directory names and
// book.json titles found in the local, git-ignored work-epub/ must not appear
// in any tracked file. Skips when work-epub/ is absent (CI, clean checkout);
// the names themselves are never printed.
func TestNoPrivateBookNames(t *testing.T) {
	root := repoRoot(t)
	work := filepath.Join(root, "work-epub")
	if _, err := os.Stat(work); err != nil {
		t.Skip("work-epub/ absent; private-name check runs only locally")
	}
	names := map[string]bool{}
	_ = filepath.WalkDir(work, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil
		}
		if rel, _ := filepath.Rel(work, path); strings.Count(rel, string(filepath.Separator)) > 2 {
			return filepath.SkipDir
		}
		_, hasBook := os.Stat(filepath.Join(path, "book.json"))
		_, hasBuild := os.Stat(filepath.Join(path, "build.sh"))
		if hasBook != nil && hasBuild != nil {
			return nil
		}
		names[filepath.Base(path)] = true
		if raw, err := os.ReadFile(filepath.Join(path, "book.json")); err == nil {
			var meta struct{ Title string }
			if json.Unmarshal(raw, &meta) == nil {
				names[meta.Title] = true
			}
		}
		return filepath.SkipDir
	})
	for rel, text := range trackedTextFiles(t, root) {
		for name := range names {
			if utf8.RuneCountInString(name) >= 3 && strings.Contains(text, name) {
				t.Errorf("%s: contains a private book name from work-epub/ (%d runes); anonymize it", rel, utf8.RuneCountInString(name))
			}
		}
	}
}

// TestRecordsAnonymous replaces the de-identification rule for
// records/typeset-decisions.jsonl: a named book must be anonymous-*.
func TestRecordsAnonymous(t *testing.T) {
	root := repoRoot(t)
	for _, rel := range globRel(t, root, "records/*.jsonl") {
		for i, line := range strings.Split(readText(t, root, rel), "\n") {
			if strings.TrimSpace(line) == "" {
				continue
			}
			var rec struct{ Book string }
			if err := json.Unmarshal([]byte(line), &rec); err != nil {
				t.Errorf("%s:%d: invalid JSON: %v", rel, i+1, err)
				continue
			}
			if rec.Book != "" && !strings.HasPrefix(rec.Book, "anonymous-") {
				t.Errorf("%s:%d: book must be empty or anonymous-*, got a real-looking name", rel, i+1)
			}
		}
	}
}

// matrixRecord is one `  - key: value` entry of a top-level list in
// reader-matrix.yaml (flat scalars only; the file has no nested maps there).
type matrixRecord struct {
	line   int
	fields map[string]string
}

func parseMatrixSection(text, section string) []matrixRecord {
	var recs []matrixRecord
	in := false
	keyRe := regexp.MustCompile(`^(?:  - |    )([a-z_]+):\s*(.*)$`)
	for i, line := range strings.Split(text, "\n") {
		if len(line) > 0 && line[0] != ' ' && line[0] != '#' {
			in = strings.HasPrefix(line, section+":")
			continue
		}
		if !in {
			continue
		}
		m := keyRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		if strings.HasPrefix(line, "  - ") {
			recs = append(recs, matrixRecord{line: i + 1, fields: map[string]string{}})
		}
		if len(recs) > 0 {
			v := strings.TrimSpace(m[2])
			v = strings.Trim(v, `"'`)
			recs[len(recs)-1].fields[m[1]] = v
		}
	}
	return recs
}

// TestReaderMatrixRecords replaces AGENTS.md「阅读器闭环」 prose and
// .github/scripts/reader-matrix-guard.sh: every expectation names a known
// reader and case, uses status pass|warn|fail|na, records artifact,
// reader_version and issue, and a pass carries screenshot/log/conversion_log.
func TestReaderMatrixRecords(t *testing.T) {
	root := repoRoot(t)
	rel := "docs/final/reader-matrix.yaml"
	text := readText(t, root, rel)
	ids := func(section string) []string {
		var out []string
		for _, r := range parseMatrixSection(text, section) {
			if id := r.fields["id"]; id != "" {
				out = append(out, id)
			}
			if id := r.fields["case"]; id != "" {
				out = append(out, id)
			}
		}
		return out
	}
	readers := ids("readers")
	cases := slices.Concat(ids("cases"), ids("retired_cases"), ids("untested_cases"))
	exps := parseMatrixSection(text, "expectations")
	if len(exps) == 0 || len(readers) == 0 {
		t.Fatalf("%s: parser found no readers/expectations; guard would be vacuous", rel)
	}
	for _, r := range exps {
		f := r.fields
		for _, key := range []string{"reader", "case", "status", "reader_version", "artifact", "issue"} {
			if f[key] == "" {
				t.Errorf("%s:%d: expectation missing %s", rel, r.line, key)
			}
		}
		if !slices.Contains(readers, f["reader"]) {
			t.Errorf("%s:%d: unknown reader %q (add it under readers:)", rel, r.line, f["reader"])
		}
		if f["case"] != "" && !slices.Contains(cases, f["case"]) {
			t.Errorf("%s:%d: unknown case %q (add it under cases: or untested_cases:)", rel, r.line, f["case"])
		}
		status := strings.ToLower(f["status"])
		if !slices.Contains([]string{"pass", "warn", "fail", "na"}, status) {
			t.Errorf("%s:%d: status %q not in pass|warn|fail|na", rel, r.line, f["status"])
		}
		if status == "pass" && f["screenshot"] == "" && f["log"] == "" && f["conversion_log"] == "" {
			t.Errorf("%s:%d: pass without screenshot/log/conversion_log; use warn until evidence exists", rel, r.line)
		}
		if strings.Contains(f["artifact"], "work-epub/") {
			t.Errorf("%s:%d: artifact points into private work-epub/; use an anonymous-* name", rel, r.line)
		}
	}
}

// TestGuideBilingual replaces "用户指南 → docs/guide/（中英双语）".
func TestGuideBilingual(t *testing.T) {
	root := repoRoot(t)
	files := globRel(t, root, "docs/guide/*.md")
	for _, rel := range files {
		var pair string
		if base, ok := strings.CutSuffix(rel, ".en.md"); ok {
			pair = base + ".md"
		} else {
			pair = strings.TrimSuffix(rel, ".md") + ".en.md"
		}
		if !slices.Contains(files, pair) {
			t.Errorf("%s: missing bilingual counterpart %s", rel, pair)
		}
	}
}

// TestCLIHarnessNeutral replaces "CLI 保持 harness 中立，不含模型 key、endpoint
// 或厂商适配层".
func TestCLIHarnessNeutral(t *testing.T) {
	root := repoRoot(t)
	re := regexp.MustCompile(`(?i)ANTHROPIC_API_KEY|OPENAI_API_KEY|GEMINI_API_KEY|api\.anthropic\.com|api\.openai\.com|generativelanguage\.googleapis\.com`)
	for _, dir := range []string{"cmd", "internal"} {
		_ = filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			raw, _ := os.ReadFile(path)
			if m := re.Find(raw); m != nil {
				rel, _ := filepath.Rel(root, path)
				t.Errorf("%s: model vendor key/endpoint %q; the CLI stays harness-neutral", filepath.ToSlash(rel), m)
			}
			return nil
		})
	}
}

// TestSkillsUsePublicSurface replaces "skills/ 不依赖 Go internal 或私有
// provider 路径": skill docs never name internal/ or tools-font/ paths.
func TestSkillsUsePublicSurface(t *testing.T) {
	root := repoRoot(t)
	re := regexp.MustCompile("(?:^|[\\s`(\"'/])(internal|tools-font)/")
	files := slices.Concat(globRel(t, root, "skills/*.md"), globRel(t, root, "skills/*/*.md"))
	for _, rel := range files {
		for i, line := range strings.Split(readText(t, root, rel), "\n") {
			if re.MatchString(line) {
				t.Errorf("%s:%d: names a private path; use `epub run` / `epub capabilities` instead", rel, i+1)
			}
		}
	}
}

// TestMatrixParserSelfCheck: the parser must see a bad pass row.
func TestMatrixParserSelfCheck(t *testing.T) {
	text := "readers:\n  - id: r\nexpectations:\n  - reader: r\n    case: c\n    status: \"pass\"\n    issue: x\n# comment\nuntested_cases:\n  - case: c\n"
	exps := parseMatrixSection(text, "expectations")
	if len(exps) != 1 || exps[0].fields["status"] != "pass" || exps[0].fields["screenshot"] != "" {
		t.Fatalf("parser misread a minimal matrix: %+v", exps)
	}
	if got := parseMatrixSection(text, "untested_cases"); len(got) != 1 || got[0].fields["case"] != "c" {
		t.Fatalf("parser misread untested_cases: %+v", got)
	}
}
