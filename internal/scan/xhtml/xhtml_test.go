package xhtml

import "testing"

func TestFindOpenTagAndAttrs(t *testing.T) {
	doc := `<html xmlns="http://www.w3.org/1999/xhtml" xml:lang="zh-CN" lang="zh-CN">
<body class="a b">
<img src='x.png' alt=cover />
</body>
</html>`
	html, ok := FindOpenTag(doc, "html", 0)
	if !ok {
		t.Fatal("html 未找到")
	}
	if html.Name != "html" || html.Span.Start != 0 {
		t.Errorf("html tag = %+v", html)
	}
	if a, ok := html.Attr("xml:lang"); !ok || a.Value != "zh-CN" || a.Quote != '"' {
		t.Errorf("xml:lang = %+v", a)
	}
	if a, ok := html.Attr("lang"); !ok || a.Value != "zh-CN" {
		t.Errorf("lang = %+v", a)
	}

	img, ok := FindOpenTag(doc, "img", 0)
	if !ok {
		t.Fatal("img 未找到")
	}
	if !img.SelfClose {
		t.Error("img 应识别为自闭合")
	}
	if a, ok := img.Attr("src"); !ok || a.Value != "x.png" || a.Quote != '\'' {
		t.Errorf("src = %+v", a)
	}
	if a, ok := img.Attr("alt"); !ok || a.Value != "cover" || a.Quote != 0 {
		t.Errorf("alt = %+v", a)
	}
}

func TestTagWordBoundary(t *testing.T) {
	doc := `<spanx>1</spanx><span>2</span>`
	tag, ok := FindOpenTag(doc, "span", 0)
	if !ok || tag.Span.Start != 16 {
		t.Fatalf("span 起点 = %+v, ok=%v", tag, ok)
	}
}
