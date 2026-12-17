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

	sample "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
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
		{"README.md", `(\d+) documented control pages`, "documented control pages", pages},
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

// countConstructors 统计 v2 的「N 个控件构造函数」：返回 ui.Element（List 为
// *ui.ListElement[T, K]）的导出函数，另加 Message / Notify 消息系列（返回 string
// 句柄，v1 口径即计入）；v1「首参为 *ui.Context」的口径在 v2 已不适用。
// 详见 isConstructor（constructors_test.go）与 docs/design/15。
// ant/ 包里不属于控件构造函数口径的文件：主题、图标与包内 helper。
var nonWidgetFiles = map[string]bool{
	"theme.go": true, "token.go": true, "preset.go": true, "bridge.go": true, "export.go": true,
	"icon.go": true, "icons_gen.go": true, "variant.go": true, "palette.go": true, "doc.go": true,
}

func countConstructors(t *testing.T, dir string, skip map[string]bool) int {
	t.Helper()
	n := 0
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
			if !ok || !isConstructor(fn) {
				continue
			}
			n++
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

// TestPublishedPageCountsAreInjected 守卫发布站点加载页的计数不走硬编码：
// 早先 release.yml 内联的 HTML 写着「100 个控件页」，新增控件后无人察觉地过期。
// 现在页面模板用 {{PAGES}} 占位符，由 tools/pages 从注册表注入；这里禁止
// workflow 与模板再次出现写死的「N 个控件页」。
func TestPublishedPageCountsAreInjected(t *testing.T) {
	hardcoded := regexp.MustCompile(`\d+\s*个控件页|\d+\s*documented control pages|\d+\s*control pages`)

	workflows, err := filepath.Glob(filepath.Join("..", "..", ".github", "workflows", "*.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(workflows) == 0 {
		t.Fatal("没有找到任何 workflow 文件")
	}
	for _, wf := range workflows {
		data, err := os.ReadFile(wf)
		if err != nil {
			t.Fatal(err)
		}
		if m := hardcoded.FindString(string(data)); m != "" {
			t.Errorf("%s 硬编码了控件页数 %q：应改由 tools/pages 从注册表注入", filepath.Base(wf), m)
		}
	}

	tmplPath := filepath.Join("..", "pages", "index.html.tmpl")
	data, err := os.ReadFile(tmplPath)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := string(data)
	if !strings.Contains(tmpl, "{{PAGES}}") || !strings.Contains(tmpl, "在线体验 {{PAGES}} 个控件页") {
		t.Errorf("tools/pages/index.html.tmpl 必须使用 {{PAGES}} 占位符注入控件页数")
	}
	if m := hardcoded.FindString(tmpl); m != "" {
		t.Errorf("tools/pages/index.html.tmpl 出现硬编码页数 %q", m)
	}
}
