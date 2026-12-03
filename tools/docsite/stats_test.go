package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	sample "github.com/lishuangquan1987/mygo-antdesign/samples"
)

// TestDocsStatsUpToDate 守卫文档里手写的统计数字（控件页数 / 示例片段数 /
// 截图基线张数）。这些数字散落在 README 与 docs/design/07，新增示例后很容易忘记
// 更新；这里用真实注册表比对，漂移时直接指出该改哪一处。
func TestDocsStatsUpToDate(t *testing.T) {
	// 单独运行本测试时注册表是空的（generate() 未跑），按 docsite 的顺序补注册。
	if len(sample.All()) == 0 {
		for _, d := range allDemos() {
			sample.Register(d)
		}
	}

	pages := len(sample.Pages())
	snippets := 0
	for _, d := range sample.All() {
		snippets += len(d.Samples)
	}
	shots := countPNG(t, filepath.Join("..", "..", "samples", "testdata", "golden", "controls"))

	// 控件、主题、图标同在 ant/ 包，只统计控件文件（口径与原 widgets + extra 一致）。
	constructors := countConstructors(t, filepath.Join("..", "..", "ant"), nonWidgetFiles)

	read := func(path string) string {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	firstNumber := func(text, pattern string) (int, bool) {
		m := regexp.MustCompile(pattern).FindStringSubmatch(text)
		if m == nil {
			return 0, false
		}
		n, err := strconv.Atoi(m[1])
		return n, err == nil
	}

	// README.md 是英文主文档，README.zh-CN.md 是中文补充，两份都要与实际一致。
	docs := map[string]string{
		"README.md":                         read(filepath.Join("..", "..", "README.md")),
		"README.zh-CN.md":                   read(filepath.Join("..", "..", "README.zh-CN.md")),
		"docs/design/07-samples-gallery.md": read(filepath.Join("..", "..", "docs", "design", "07-samples-gallery.md")),
	}

	cases := []struct {
		doc, pattern, what string
		want               int
	}{
		{"README.md", `(\d+) control constructors`, "control constructors", constructors},
		{"README.md", `(\d+) widget pages`, "widget pages", pages},
		{"README.md", `(\d+) runnable examples`, "runnable examples", snippets},
		{"README.md", `(\d+) per-sample screenshot baselines`, "screenshot baselines", shots},
		{"README.zh-CN.md", `(\d+) 个控件构造函数`, "控件构造函数", constructors},
		{"README.zh-CN.md", `(\d+) 个控件页`, "控件页", pages},
		{"README.zh-CN.md", `(\d+) 个片段聚合`, "示例片段", snippets},
		{"README.zh-CN.md", `(\d+) 张逐示例截图基线`, "逐示例截图基线", shots},
		{"docs/design/07-samples-gallery.md", `(\d+) 个片段聚合`, "示例片段", snippets},
		{"docs/design/07-samples-gallery.md", `(\d+) 张逐示例基线`, "逐示例截图基线", shots},
	}
	for _, c := range cases {
		text := docs[c.doc]
		got, ok := firstNumber(text, c.pattern)
		if !ok {
			t.Errorf("%s 里找不到「%s」的统计数字（模式 %s），请检查措辞是否改动", c.doc, c.what, c.pattern)
			continue
		}
		if got != c.want {
			t.Errorf("%s 的%s为 %d，实际是 %d：请更新文档", c.doc, c.what, got, c.want)
		}
	}
}

// countConstructors 统计「首参为 *ui.Context 的导出函数」——文档里「N 个控件
// 构造函数」的口径（见 docs/design/02）。
// ant/ 包里不属于控件构造函数口径的文件：主题、图标与包内 helper。
var nonWidgetFiles = map[string]bool{
	"theme.go": true, "token.go": true, "preset.go": true, "bridge.go": true, "export.go": true,
	"icon.go": true, "icons_gen.go": true, "variant.go": true, "doc.go": true,
}

func countConstructors(t *testing.T, dir string, skip map[string]bool) int {
	t.Helper()
	n := 0
	{
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			name := e.Name()
			if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || skip[name] {
				continue
			}
			f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, name), nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			for _, d := range f.Decls {
				fn, ok := d.(*ast.FuncDecl)
				if !ok || fn.Recv != nil || !fn.Name.IsExported() {
					continue
				}
				if fn.Type.Params == nil || len(fn.Type.Params.List) == 0 {
					continue
				}
				first := fn.Type.Params.List[0]
				star, ok := first.Type.(*ast.StarExpr)
				if !ok {
					continue
				}
				sel, ok := star.X.(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "Context" {
					continue
				}
				n++
			}
		}
	}
	return n
}

func countPNG(t *testing.T, dir string) int {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".png") {
			n++
		}
	}
	return n
}
