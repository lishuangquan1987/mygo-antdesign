package ant

import (
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"testing"
)

// TestIconsFollowTextColor 内置图标不得在子元素上硬编码 fill="#xxx"：图标用
// ui.Image 以 TextColor 作为 currentColor 绘制，硬编码的填充色会让图标脱离主题
// （More 曾永远是 #333，暗色主题下几乎不可见）。tools/genicons 已剥离此类属性，
// 此处守住生成结果。
func TestIconsFollowTextColor(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "icons_gen.go", nil, 0)
	if err != nil {
		t.Fatalf("解析 icons_gen.go: %v", err)
	}
	hexFill := regexp.MustCompile(`fill="#[0-9a-fA-F]+"`)
	n := 0
	ast.Inspect(f, func(nd ast.Node) bool {
		vs, ok := nd.(*ast.ValueSpec)
		if !ok {
			return true
		}
		for _, v := range vs.Values {
			lit, ok := v.(*ast.BasicLit)
			if !ok {
				continue
			}
			n++
			if hexFill.MatchString(lit.Value) {
				t.Errorf("图标 %s 含硬编码填充色，应剥离后跟随文本色", vs.Names[0].Name)
			}
		}
		return true
	})
	if n < 40 {
		t.Fatalf("只解析到 %d 个图标常量，文件结构可能变了", n)
	}
}
