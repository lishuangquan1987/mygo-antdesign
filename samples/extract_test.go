package sample

import (
	"strings"
	"testing"
)

func TestExtractDoesNotMatchLongerName(t *testing.T) {
	src := strings.Join([]string{
		"package demo",
		"",
		"// sample:fooBar",
		"func FooBar() {}",
		"// /sample",
		"",
		"// sample:foo",
		"func Foo() {}",
		"// /sample",
		"",
	}, "\n")
	if got, want := Extract(src, "foo"), "func Foo() {}"; got != want {
		t.Errorf("Extract(foo) = %q, want %q（不能命中 sample:fooBar）", got, want)
	}
	if got, want := Extract(src, "fooBar"), "func FooBar() {}"; got != want {
		t.Errorf("Extract(fooBar) = %q, want %q", got, want)
	}
}

func TestExtractHandlesMarkerPrefixInsideNamesAndComments(t *testing.T) {
	src := strings.Join([]string{
		"// sample:barbaz",
		"not this",
		"// /sample",
		"// // sample:foo",
		"not this either",
		"// /sample",
		"// sample:fooBarExtra",
		"nor this",
		"// /sample",
		"// sample:foo",
		"right",
		"// /sample",
	}, "\n")
	if got, want := Extract(src, "foo"), "right"; got != want {
		t.Errorf("Extract(foo) = %q, want %q", got, want)
	}
}

func TestExtractRequiresWholeLineMarkers(t *testing.T) {
	src := "// sample:foo // 行尾附注\nfunc Foo() {}\n// /sample // 结束附注\n"
	if got, want := Extract(src, "foo"), "func Foo() {}"; got != want {
		t.Errorf("带行尾附注的标记应按整行消费，got %q, want %q", got, want)
	}

	indented := "package demo\n\n    // sample:foo\n    func Foo() {}\n    // /sample\n"
	if got, want := Extract(indented, "foo"), "    func Foo() {}"; got != want {
		t.Errorf("缩进标记提取结果 = %q, want %q", got, want)
	}
}

func TestExtractEndMarkerBoundaryAndCRLF(t *testing.T) {
	// 代码中的 // /sampleExtra 不能被当作结束标记提前截断。
	src := strings.Join([]string{
		"// sample:foo",
		"a",
		"// /sampleExtra",
		"b",
		"// /sample",
	}, "\n")
	if got, want := Extract(src, "foo"), "a\n// /sampleExtra\nb"; got != want {
		t.Errorf("结束标记前缀误命中：got %q, want %q", got, want)
	}

	crlf := "// sample:foo\r\nline1\r\nline2\r\n// /sample\r\n"
	if got, want := Extract(crlf, "foo"), "line1\r\nline2"; got != want {
		t.Errorf("CRLF 提取结果 = %q, want %q", got, want)
	}
}

func TestExtractErrorMessages(t *testing.T) {
	if got := Extract("package demo\n", "missing"); !strings.HasPrefix(got, "// 未找到标记段 // sample:missing") {
		t.Errorf("缺少标记段提示异常: %q", got)
	}
	if got := Extract("// sample:foo\ncode\n", "foo"); !strings.HasPrefix(got, "// 标记段 // sample:foo 缺少结束标记") {
		t.Errorf("缺少结束标记提示异常: %q", got)
	}
	if got := Extract("// sample:foo\n\n// /sample\n", "foo"); !strings.HasPrefix(got, "// 标记段 // sample:foo 为空") {
		t.Errorf("空标记段提示异常: %q", got)
	}
	if got := Extract("// sample:foo\n   \n// /sample\n", "foo"); !strings.HasPrefix(got, "// 标记段 // sample:foo 为空") {
		t.Errorf("纯空白标记段应提示为空: %q", got)
	}
}
