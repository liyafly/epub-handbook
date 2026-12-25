package navaudit

import (
	"path/filepath"
	"testing"

	"github.com/liyafly/epub-handbook/internal/book"
)

func TestTextIndentFindings(t *testing.T) {
	path := writeNativeFixture(t)
	input := filepath.Join(t.TempDir(), "text-indent.epub")
	rewriteZipEntry(t, path, input, "OEBPS/Styles/main.css", func([]byte) []byte {
		return []byte(`@page { margin: 0.75em; padding: 0; }
body { text-indent: 2em; padding: 0 0.5em; }
html { text-indent: 0; }
:root { text-indent: 1.5em; }
* { text-indent: 0px; }
p { text-indent: 21pt; }
p.hang { text-indent: -24px hanging; }
p.cm { text-indent: 0.74cm !important; }
p.vw { text-indent: 5vw; }
p.clean { text-indent: 2em; }
p.en { text-indent: 1.5em; }
p.pct { text-indent: 4%; }
p.rem { text-indent: 2rem; }
p.reset { text-indent: 0px; }
p.inh { text-indent: inherit; }
body.fullpage { text-indent: 20px; padding: 1em; }
body.fullpage .poster-line { text-indent: 18px; }
`)
	})
	b, err := book.Open(input)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	res, err := run(t.Context(), b, Params{}, stubProbe(false))
	if err != nil {
		t.Fatal(err)
	}
	var inherited, fixed, leftSpace []string
	for _, f := range res.Findings {
		switch f.Detail {
		case "css-inherited-text-indent":
			if f.Level != "warn" {
				t.Errorf("inherited finding level = %q", f.Level)
			}
			inherited = append(inherited, f.Location)
		case "css-fixed-text-indent":
			if f.Level != "warn" {
				t.Errorf("fixed finding level = %q", f.Level)
			}
			fixed = append(fixed, f.Location)
		case "css-page-left-space":
			if f.Level != "info" {
				t.Errorf("page-left-space finding level = %q", f.Level)
			}
			leftSpace = append(leftSpace, f.Location)
		}
	}
	wantInherited := []string{
		"Styles/main.css -> body { text-indent: 2em }",
		"Styles/main.css -> :root { text-indent: 1.5em }",
	}
	wantFixed := []string{
		"Styles/main.css -> p { text-indent: 21pt }",
		"Styles/main.css -> p.hang { text-indent: -24px hanging }",
		"Styles/main.css -> p.cm { text-indent: 0.74cm !important }",
		"Styles/main.css -> p.vw { text-indent: 5vw }",
	}
	wantLeftSpace := []string{
		"Styles/main.css -> @page { margin: 0.75em }",
		"Styles/main.css -> body { padding: 0 0.5em }",
	}
	if diff := diffJSON(t, inherited, wantInherited); diff != "" {
		t.Errorf("inherited findings:\n%s", diff)
	}
	if diff := diffJSON(t, fixed, wantFixed); diff != "" {
		t.Errorf("fixed findings:\n%s", diff)
	}
	if diff := diffJSON(t, leftSpace, wantLeftSpace); diff != "" {
		t.Errorf("page-left-space findings:\n%s", diff)
	}
}

func TestTextIndentCleanStylesheetHasNoFinding(t *testing.T) {
	path := writeNativeFixture(t)
	input := filepath.Join(t.TempDir(), "clean-text-indent.epub")
	rewriteZipEntry(t, path, input, "OEBPS/Styles/main.css", func([]byte) []byte {
		return []byte(`@page { margin: 0; padding: 0; }
body { margin: 0; padding: 0; line-height: 1.7; }
p { text-indent: 2em; duokan-text-indent: 2em; }
h1, .no-indent { text-indent: 0; }
`)
	})
	res := runNativeAudit(t, input)
	for _, f := range res.Findings {
		if f.Detail == "css-inherited-text-indent" || f.Detail == "css-fixed-text-indent" || f.Detail == "css-page-left-space" {
			t.Fatalf("unexpected text-indent finding: %+v", f)
		}
	}
}

func TestTextIndentSkippedForFXLStylesheet(t *testing.T) {
	kinds := findingKinds(t, packFXL(t, map[string]func(string) string{
		"OEBPS/page.css": func(s string) string {
			return s + "\n@page { margin: 1em; }\nbody { text-indent: 24px; padding: 1em; }\n"
		},
	}))
	for _, id := range []string{"css-fixed-text-indent", "css-inherited-text-indent", "css-page-left-space"} {
		if _, ok := kinds[id]; ok {
			t.Errorf("fixed-layout stylesheet should skip %s: %v", id, kinds)
		}
	}
}
