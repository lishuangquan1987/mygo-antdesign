package ant

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// ControlOptionConstructorsForTest 解析 ant/ 的非测试源码，返回所有最后一个参数
// 为 `...ControlOption` 的导出函数名（供 ant_test 的 option_matrix_test.go 比对）。
func ControlOptionConstructorsForTest(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	fset := token.NewFileSet()
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, file, nil, 0)
		if err != nil {
			t.Fatalf("解析 %s: %v", file, err)
		}
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Type.Params == nil || !fn.Name.IsExported() || fn.Recv != nil {
				continue
			}
			// 排除本身就是选项的函数（如 DropdownButtonStyle 返回 DropdownOption）。
			if fn.Type.Results != nil && len(fn.Type.Results.List) == 1 {
				if id, ok := fn.Type.Results.List[0].Type.(*ast.Ident); ok && strings.HasSuffix(id.Name, "Option") {
					continue
				}
			}
			params := fn.Type.Params.List
			if len(params) == 0 {
				continue
			}
			last := params[len(params)-1]
			elt, ok := last.Type.(*ast.Ellipsis)
			if !ok {
				continue
			}
			if id, ok := elt.Elt.(*ast.Ident); ok && id.Name == "ControlOption" {
				names = append(names, fn.Name.Name)
			}
		}
	}
	sort.Strings(names)
	return names
}
