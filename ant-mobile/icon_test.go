package antmobile

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// iconsList 收集 icons_gen.go 的全部图标常量（生成文件增删图标时由
// go generate / geniconsmobile 维护，这里反射不便——直接枚举核心图标，
// 全量解析由 TestAllIconsParse 用清单守卫覆盖）。
func TestCoreIconsParse(t *testing.T) {
	for name, svg := range map[string]string{
		"IconAddOutline":      IconAddOutline,
		"IconSearchOutline":   IconSearchOutline,
		"IconCheckOutline":    IconCheckOutline,
		"IconCloseOutline":    IconCloseOutline,
		"IconLeftOutline":     IconLeftOutline,
		"IconRightOutline":    IconRightOutline,
		"IconDownOutline":     IconDownOutline,
		"IconUpOutline":       IconUpOutline,
		"IconSetOutline":      IconSetOutline,
		"IconAppOutline":      IconAppOutline,
		"IconAntOutline":      IconAntOutline,
		"IconCheckCircleFill": IconCheckCircleFill,
	} {
		if svg == "" {
			t.Errorf("%s 常量为空（生成器可能失败）", name)
			continue
		}
		if _, err := ui.ParseSVG([]byte(svg)); err != nil {
			t.Errorf("%s 解析失败: %v", name, err)
		}
	}
}

// 全量守卫：icons_gen.go 内每个常量都能被 ui.ParseSVG 解析。解析失败时
// Icon 会退化成 "?" 占位，视觉静默劣化——在这里用 AST 逐条取源字符串，
// 不依赖手写的名字清单（避免"全量"实际只校验少数图标）。
func TestAllIconsParse(t *testing.T) {
	icons := generatedIcons(t)
	if len(icons) != 151 {
		t.Errorf("icons_gen.go 图标常量 = %d, want 151", len(icons))
	}
	for name, svg := range icons {
		if _, err := ui.ParseSVG([]byte(svg)); err != nil {
			t.Errorf("%s 解析失败: %v", name, err)
		}
	}
}

// generatedIcons parses icons_gen.go and returns every Icon* string constant by
// name. Reading the generated source itself keeps this guard in lockstep with
// what the generator emits.
func generatedIcons(t *testing.T) map[string]string {
	t.Helper()
	data, err := os.ReadFile("icons_gen.go")
	if err != nil {
		t.Fatalf("读取 icons_gen.go 失败: %v", err)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "icons_gen.go", data, 0)
	if err != nil {
		t.Fatalf("解析 icons_gen.go 失败: %v", err)
	}
	out := map[string]string{}
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.CONST {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, name := range vs.Names {
				if !strings.HasPrefix(name.Name, "Icon") || i >= len(vs.Values) {
					continue
				}
				lit, ok := vs.Values[i].(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					continue
				}
				svg, err := strconv.Unquote(lit.Value)
				if err != nil {
					t.Fatalf("%s: unquote 失败: %v", name.Name, err)
				}
				out[name.Name] = svg
			}
		}
	}
	return out
}

// Icon 渲染元素可构建、默认 22 DIP。
func TestIconRender(t *testing.T) {
	view := func() {
		el := Icon(IconSearchOutline)
		_ = el
	}
	ui.NewTester(view, 100, 100).Frame()
}

// SVG 结构冒烟：根元素带 fill="currentColor"、无 viewBox 之外的 1em 尺寸。
func TestIconSVGShape(t *testing.T) {
	if !strings.Contains(IconAddOutline, `fill="currentColor"`) {
		t.Error("根元素应带 fill=currentColor")
	}
	if strings.Contains(IconAddOutline, `width="1em"`) {
		t.Error("不应携带 1em 尺寸（渲染方决定）")
	}
	if !strings.Contains(IconAddOutline, `viewBox=`) {
		t.Error("应保留 viewBox")
	}
}
