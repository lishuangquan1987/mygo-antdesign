package ant_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// TestGodocExamplesRun godoc 示例已由 `go test` 执行（不 panic 即过）；本守卫
// 断言每个 Example 至少带一个 `// Output:` 或 `// Unordered output:` 注释，
// 防止新增「只当文档」的示例退化为没有输出断言的空壳（输出断言才是 pkg.go.dev
// 展示为「可运行示例」的依据）。
func TestGodocExamplesRun(t *testing.T) {
	fset := token.NewFileSet()
	files, err := filepath.Glob("example_test.go")
	if err != nil || len(files) == 0 {
		t.Fatal("找不到 example_test.go")
	}
	for _, f := range files {
		af, err := parser.ParseFile(fset, f, nil, parser.ParseComments)
		if err != nil {
			t.Fatalf("解析 %s 失败: %v", f, err)
		}
		for _, d := range af.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || !strings.HasPrefix(fn.Name.Name, "Example") || fn.Recv != nil {
				continue
			}
			// Output 断言是函数体内最后一条语句后的注释（go/doc 识别的正是这个
			// 位置）：注释组的起始行号比函数结束行号小（在闭合 } 之前）。
			hasOutput := false
			if af.Comments != nil {
				for _, cg := range af.Comments {
					line := fset.Position(cg.Pos()).Line
					if line < fset.Position(fn.End()).Line && line > fset.Position(fn.Body.Pos()).Line {
						for _, c := range cg.List {
							if strings.HasPrefix(strings.TrimSpace(c.Text), "// Output:") {
								hasOutput = true
							}
						}
					}
				}
			}
			if !hasOutput {
				t.Errorf("%s 无「// Output:」断言：godoc 示例应有输出校验（pkg.go.dev 上才显示为可运行示例）", fn.Name.Name)
			}
		}
	}
}
