// Reference rewriting preserves markup regions and uses lossless CSS token spans.
package cover

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/liyafly/epub-handbook/internal/book/pypath"
	"github.com/liyafly/epub-handbook/internal/editset"
	"github.com/liyafly/epub-handbook/internal/scan/css"
	"github.com/liyafly/epub-handbook/internal/scan/xhtml"
)

// rewriteMarkupReferences delegates region and tag scanning to scan/xhtml while
// retaining this capability's URI resolution and CSS/entity escaping adapters.
func rewriteMarkupReferences(text, oldDocument, newDocument string, pathMap map[string]string, knownFiles map[string]bool, warn func(format string, a ...any)) (string, error) {
	rewriteURIValue := func(uri string) string {
		return pypath.RewriteURIForChangedTargets(uri, oldDocument, newDocument, pathMap, knownFiles, warn)
	}
	rewriteCSSValue := func(raw, document string, quote byte, rewrite func(string) string) (string, error) {
		if strings.Contains(raw, "&") {
			return rewriteCSSWithEntityMap(raw, document, quote, rewrite)
		}
		edits, err := css.ReferenceEdits(document, []byte(raw), rewrite)
		if err != nil {
			return "", toolErrf("%s: CSS reference scan: %v", document, err)
		}
		updated, err := editset.Apply(document, []byte(raw), edits)
		return string(updated), err
	}
	return xhtml.RewriteMarkup(text, oldDocument, rewriteURIValue, rewriteCSSValue, attrEscapeFor, warn)
}

func rewriteCSSWithEntityMap(raw, path string, quote byte, rewrite func(string) string) (string, error) {
	decoded, rawOff, err := xhtml.DecodeAttrWithMap(raw)
	if err != nil {
		return "", fmt.Errorf("%s: CSS entity decode: %w", path, err)
	}
	edits, err := css.ReferenceEdits(path, []byte(decoded), rewrite)
	if err != nil {
		return "", toolErrf("%s: CSS reference scan: %v", path, err)
	}
	if len(edits) == 0 {
		return raw, nil
	}
	mapped, err := css.MapEntityDecodedEdits(path, []byte(raw), rawOff, edits, func(replacement string) string {
		if quote == 0 {
			replacement = pypath.EscapeText(replacement)
		} else {
			replacement = attrEscapeFor(quote, replacement)
		}
		return replacement
	})
	if err != nil {
		return "", err
	}
	updated, err := editset.Apply(path, []byte(raw), mapped)
	if err != nil {
		return "", err
	}
	return string(updated), nil
}

func hasAttrName(names []string, candidate string) bool {
	for _, name := range names {
		if strings.EqualFold(candidate, name) {
			return true
		}
	}
	return false
}

// rewriteCSSOnly 只做 CSS url()/@import 重写（不含 srcset / URI 属性），
// 用于 <style> 元素内容与 style="…" 属性值——这两处都已经确定是 CSS 语义，
// 不需要也不应该再跑属性名匹配。
func rewriteCSSOnly(text, oldDocument, newDocument string, pathMap map[string]string, knownFiles map[string]bool, warn func(format string, a ...any)) (string, error) {
	edits, err := css.ReferenceEdits(oldDocument, []byte(text), func(uri string) string {
		return pypath.RewriteURIForChangedTargets(uri, oldDocument, newDocument, pathMap, knownFiles, warn)
	})
	if err != nil {
		return "", toolErrf("%s: CSS reference scan: %v", oldDocument, err)
	}
	updated, err := editset.Apply(oldDocument, []byte(text), edits)
	return string(updated), err
}

// transformResource 复刻 core.transform_resource，但按文件类型分流重写
// 策略：独立 .css 文件整份就是 CSS，全文正则替换是正确语义；markupExtensions
// （XHTML/NCX/OPF 同族标记文件）改用区域感知重写，避免字符数据里的转义
// 示例文本被当成标记误改（见上方 rewriteMarkupReferences 注释）。
func transformResource(data []byte, oldPath, newPath string, pathMap map[string]string, knownFiles map[string]bool, warn func(format string, a ...any)) ([]byte, error) {
	ext := strings.ToLower(pypath.PathExt(oldPath))
	if ext != ".css" && !markupExtensions[ext] {
		return data, nil
	}
	if !utf8.Valid(data) {
		return nil, toolErrf("%s: reference resource is not UTF-8", oldPath)
	}
	var updated string
	var err error
	if ext == ".css" {
		updated, err = rewriteCSSOnly(string(data), oldPath, newPath, pathMap, knownFiles, warn)
	} else {
		updated, err = rewriteMarkupReferences(string(data), oldPath, newPath, pathMap, knownFiles, warn)
	}
	if err != nil {
		return nil, err
	}
	return []byte(updated), nil
}

// ---- 通用扫描器 ----

type uriMatch struct {
	start, end int
	prefix     string
	quote      byte
	uri        string
}

func isWordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}
