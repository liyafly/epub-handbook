package navaudit

import (
	"context"
	"fmt"
	"strings"

	cssscan "github.com/liyafly/epub-handbook/internal/scan/css"
	"github.com/liyafly/epub-handbook/internal/scan/opf"
)

// checkTextIndent 报告首行缩进中在跨阅读器与大字号下容易错位或缩水的写法。
//
// SPEC §5.5.2：
//   - 非零 text-indent 使用绝对单位（px/pt/cm/mm/in/pc/q）或视口单位（vw/vh/…）
//     时，缩进不会随阅读器字号等比放大，大字号下视觉变窄，按 warn 报告
//     （css-fixed-text-indent）。A-lite 海报页（.fullpage）除外。
//   - 在 html / :root / `*` / body 上声明非零 text-indent 时，CSS 会以计算后的
//     长度值继承给子元素，子段落或内联字号变化会稀释缩进，也会波及标题与表格，
//     按 warn 报告（css-inherited-text-indent）。body.fullpage 除外。
//   - 在 @page 或普通 body 上声明非零左侧 margin / padding 时，Kindle KFX 会把
//     em 缩进折算为页宽百分比导致大字号下缩水；通用版直接设为 0 即可兼容全部主流
//     阅读器，按 info 提示（css-page-left-space）。body.fullpage 除外。
//
// 只被固定版式页面引用的样式表（SPEC §5.13）跳过这三项。
func (ins *inspector) checkTextIndent(ctx context.Context, pkg *opf.Package) {
	fxlOnly := ins.fixedLayoutOnlyStylesheets(ctx, pkg)
	seen := make(map[string]bool)
	for _, item := range pkg.Manifest {
		if ctx.Err() != nil {
			return
		}
		if item.MediaType != "text/css" || item.ArchivePath == "" || seen[item.ArchivePath] {
			continue
		}
		seen[item.ArchivePath] = true
		if !hasEntry(ins.b, item.ArchivePath) || fxlOnly[item.ArchivePath] {
			continue
		}
		raw, err := ins.b.Current(item.ArchivePath)
		if err != nil {
			continue
		}
		sheet, err := cssscan.Parse(raw)
		if err != nil {
			// 解析失败已由 CSS reference 扫描或其它检查报告，这里不重复。
			continue
		}
		for _, rule := range sheet.Rules {
			if rule.AtRule {
				if strings.EqualFold(rule.AtRuleName, "page") {
					if name, val, ok := nonZeroLeftSpaceDecl(rule.Declarations); ok {
						detail := fmt.Sprintf("%s -> @page { %s: %s }", item.Href, name, collapseSpace(val))
						ins.addFinding("info", "CSS non-zero left margin/padding on @page or body may cause Kindle KFX to convert em text-indent to %", detail, "css-page-left-space")
					}
				}
				continue
			}
			root, body := selectorTargetsReaderScale(rule.Selector)
			selector := collapseSpace(cssscan.StripComments(rule.Selector))
			isFullpage := strings.Contains(strings.ToLower(selector), ".fullpage")
			if body {
				if name, val, ok := nonZeroLeftSpaceDecl(rule.Declarations); ok {
					detail := fmt.Sprintf("%s -> %s { %s: %s }", item.Href, selector, name, collapseSpace(val))
					ins.addFinding("info", "CSS non-zero left margin/padding on @page or body may cause Kindle KFX to convert em text-indent to %", detail, "css-page-left-space")
				}
			}
			for _, decl := range rule.Declarations {
				if decl.Property() != "text-indent" {
					continue
				}
				val := decl.PropertyValue()
				detail := fmt.Sprintf("%s -> %s { %s: %s }", item.Href, selector, decl.Property(), collapseSpace(val))
				if (root || body) && isNonZeroTextIndent(val) {
					ins.addFinding("warn", "CSS non-zero text-indent on html/:root/body is inherited as a computed length", detail, "css-inherited-text-indent")
					ins.addSkill("epub-cleanup", "warn")
				}
				if !isFullpage && isFixedTextIndent(val) {
					ins.addFinding("warn", "CSS text-indent uses an absolute or viewport unit and will not scale with reader font size", detail, "css-fixed-text-indent")
					ins.addSkill("epub-cleanup", "warn")
				}
			}
		}
	}
}

func cleanTextIndentTokens(value string) []string {
	v := strings.TrimSpace(value)
	if len(v) >= len("!important") && strings.EqualFold(v[len(v)-len("!important"):], "!important") {
		v = strings.TrimSpace(v[:len(v)-len("!important")])
	}
	return strings.Fields(strings.ToLower(v))
}

// isNonZeroTextIndent 判断 text-indent 是否声明了非零缩进值（排除 0 与全局关键字）。
func isNonZeroTextIndent(value string) bool {
	tokens := cleanTextIndentTokens(value)
	if len(tokens) == 0 {
		return false
	}
	for _, tok := range tokens {
		switch tok {
		case "hanging", "each-line":
			continue
		case "inherit", "initial", "unset", "revert", "revert-layer":
			return false
		default:
			if isZeroLengthToken(tok) {
				return false
			}
			return true
		}
	}
	return false
}

// isFixedTextIndent 判断 text-indent 是否包含非零绝对长度或视口单位。
func isFixedTextIndent(value string) bool {
	for _, tok := range cleanTextIndentTokens(value) {
		if fixedTextIndentToken(tok) {
			return true
		}
	}
	return false
}

func splitNumberUnit(tok string) (number, unit string, ok bool) {
	if tok == "" {
		return "", "", false
	}
	i := 0
	if tok[i] == '+' || tok[i] == '-' {
		i++
	}
	numStart := i
	hasDigit := false
	for i < len(tok) && (tok[i] == '.' || (tok[i] >= '0' && tok[i] <= '9')) {
		if tok[i] >= '0' && tok[i] <= '9' {
			hasDigit = true
		}
		i++
	}
	if !hasDigit {
		return "", "", false
	}
	return tok[numStart:i], tok[i:], true
}

func isZeroLengthToken(tok string) bool {
	num, _, ok := splitNumberUnit(tok)
	return ok && strings.Trim(num, "0.") == ""
}

func fixedTextIndentToken(tok string) bool {
	num, unit, ok := splitNumberUnit(tok)
	if !ok || strings.Trim(num, "0.") == "" {
		return false
	}
	switch unit {
	case "px", "pt", "pc", "cm", "mm", "in", "q",
		"vw", "vh", "vmin", "vmax", "svw", "svh", "lvw", "lvh", "dvw", "dvh", "vi", "vb":
		return true
	}
	return false
}

func nonZeroLeftSpaceDecl(declarations []cssscan.Declaration) (string, string, bool) {
	for _, decl := range declarations {
		name := decl.Property()
		val := decl.PropertyValue()
		switch name {
		case "margin-left", "padding-left":
			if tokens := cleanTextIndentTokens(val); len(tokens) > 0 && isNonZeroLengthToken(tokens[0]) {
				return name, val, true
			}
		case "margin", "padding":
			if left := leftShorthandToken(cleanTextIndentTokens(val)); isNonZeroLengthToken(left) {
				return name, val, true
			}
		}
	}
	return "", "", false
}

func leftShorthandToken(tokens []string) string {
	switch len(tokens) {
	case 1:
		return tokens[0]
	case 2, 3:
		return tokens[1]
	case 4:
		return tokens[3]
	default:
		return ""
	}
}

func isNonZeroLengthToken(tok string) bool {
	switch tok {
	case "", "0", "auto", "inherit", "initial", "unset", "revert", "revert-layer":
		return false
	}
	num, _, ok := splitNumberUnit(tok)
	return ok && strings.Trim(num, "0.") != ""
}
