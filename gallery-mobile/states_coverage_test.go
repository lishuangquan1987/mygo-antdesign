package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// stateInventoryEntry 是 ant-mobile/inventory_test.go 清单项的最小副本。
type stateInventoryEntry struct {
	Name  string
	Kind  string
	Alias string
}

// loadStateInventory 解析 ant-mobile 的单真源 inventory，避免在 Gallery
// 测试里另抄一份控件名单。
func loadStateInventory(t *testing.T) []stateInventoryEntry {
	t.Helper()
	path := filepath.Join("..", "ant-mobile", "inventory_test.go")
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		t.Fatalf("解析 %s 失败: %v", path, err)
	}
	stringLit := func(e ast.Expr) (string, bool) {
		lit, ok := e.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return "", false
		}
		v, err := strconv.Unquote(lit.Value)
		return v, err == nil
	}
	var entries []stateInventoryEntry
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok || len(vs.Names) != 1 || vs.Names[0].Name != "inventory" || len(vs.Values) != 1 {
				continue
			}
			lit, ok := vs.Values[0].(*ast.CompositeLit)
			if !ok {
				t.Fatalf("%s: inventory 不是复合字面量", path)
			}
			for _, elt := range lit.Elts {
				row, ok := elt.(*ast.CompositeLit)
				if !ok {
					continue
				}
				var positional []string
				fields := map[string]string{}
				for _, fe := range row.Elts {
					if kv, ok := fe.(*ast.KeyValueExpr); ok {
						if id, ok := kv.Key.(*ast.Ident); ok {
							if v, ok := stringLit(kv.Value); ok {
								fields[id.Name] = v
							}
						}
						continue
					}
					if v, ok := stringLit(fe); ok {
						positional = append(positional, v)
					}
				}
				e := stateInventoryEntry{Name: fields["Name"], Kind: fields["Kind"], Alias: fields["Alias"]}
				if e.Name == "" && len(positional) > 0 {
					e.Name = positional[0]
				}
				if e.Kind == "" && len(positional) > 1 {
					e.Kind = positional[1]
				}
				if e.Alias == "" && len(positional) > 2 {
					e.Alias = positional[2]
				}
				if e.Name != "" {
					entries = append(entries, e)
				}
			}
		}
	}
	if len(entries) == 0 {
		t.Fatalf("%s: 未解析到 inventory 条目", path)
	}
	return entries
}

// stateMatrixCalls 解析 gallery-mobile/states.go 中对 ant-mobile 的直接调用
// （只统计 CallExpr，注释 / 字符串中出现不算）。
func stateMatrixCalls(t *testing.T) map[string]bool {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "states.go", nil, 0)
	if err != nil {
		t.Fatalf("解析 states.go 失败: %v", err)
	}
	locals := map[string]bool{}
	for _, imp := range f.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil || p != "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile" {
			continue
		}
		if imp.Name != nil {
			locals[imp.Name.Name] = true
		} else {
			locals["antmobile"] = true
		}
	}
	calls := map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		id, ok := sel.X.(*ast.Ident)
		if ok && locals[id.Name] {
			calls[sel.Sel.Name] = true
		}
		return true
	})
	return calls
}

// TestStatesPageCoversInventory 回归：状态矩阵声称展示每个控件的状态；
// 每个 ant-mobile inventory 组件（除 ConfigProvider 机制）都必须在
// states.go 中直接调用，防止漏页/漏控件。
func TestStatesPageCoversInventory(t *testing.T) {
	inv := loadStateInventory(t)
	if len(inv) != 84 {
		t.Fatalf("inventory 条目 = %d，期望 84（与 ant-mobile/inventory_test.go 同步）", len(inv))
	}
	calls := stateMatrixCalls(t)
	var missing []string
	checked := 0
	for _, e := range inv {
		if e.Kind == "mechanism" {
			continue
		}
		sym := e.Alias
		if sym == "" {
			sym = e.Name
		}
		if i := strings.LastIndexByte(sym, '.'); i >= 0 {
			sym = sym[i+1:]
		}
		checked++
		if !calls[sym] {
			missing = append(missing, e.Name+" -> antmobile."+sym+"(")
		}
	}
	if checked != 83 {
		t.Fatalf("参与状态矩阵覆盖断言 = %d，期望 83（84 - ConfigProvider）", checked)
	}
	if len(missing) > 0 {
		t.Errorf("状态矩阵 states.go 缺少以下 inventory 控件的直接调用：\n  %s", strings.Join(missing, "\n  "))
	}
	t.Logf("状态矩阵直接覆盖 %d/%d 个 ant-mobile inventory 组件", checked-len(missing), checked)
}

// TestStatesPageHasNoRemoteImage 回归：状态矩阵的图片示例必须离线可用，
// 不能依赖 dummyimage 等外部服务。
func TestStatesPageHasNoRemoteImage(t *testing.T) {
	data, err := os.ReadFile("states.go")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "dummyimage.com") {
		t.Error("states.go 仍包含 dummyimage 外链；状态矩阵图片应使用内联 SVG")
	}
	svg := stateIllustration("#1677ff", 0)
	if !strings.HasPrefix(svg, "<svg") || !strings.Contains(svg, "fill=\"#1677ff\"") {
		t.Errorf("stateIllustration 未生成内联 SVG：%.120q", svg)
	}
}
