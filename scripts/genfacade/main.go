// Command genfacade 从 widgets 包（目录名 widgets、包名 ant）生成同名门面包
// ant/：目录名与包名一致，使用者可以直接
//
//	import "github.com/lishuangquan1987/mygo-antdesign/ant"
//
// 而不必写别名。门面里的每个符号都是 widgets 对应导出符号的别名（类型 /
// 常量 / 变量）或一行转发函数，注释原样复制；两个包可以混用。
//
//	go generate ./widgets        # 在仓库根目录执行，重新生成 ant/ant.go
//
// ant/facade_test.go 会重新生成并与文件比对，保证门面不过期。
package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
)

var (
	flagSrc = flag.String("src", "widgets", "源包目录")
	flagOut = flag.String("out", "ant/ant.go", "输出文件")
)

const srcImport = `"github.com/lishuangquan1987/mygo-antdesign/widgets"`

func main() {
	flag.Parse()
	code, err := generate(*flagSrc)
	if err != nil {
		fmt.Fprintln(os.Stderr, "genfacade:", err)
		os.Exit(1)
	}
	// 输出直接是 gofmt 格式，CI 里 `go generate` 后 diff 才能为空。
	code, err = format.Source(code)
	if err != nil {
		fmt.Fprintln(os.Stderr, "genfacade: 生成结果无法格式化:", err)
		os.Exit(1)
	}
	if err := os.MkdirAll(filepath.Dir(*flagOut), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "genfacade:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*flagOut, code, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "genfacade:", err)
		os.Exit(1)
	}
	fmt.Printf("genfacade: 写入 %s（%d 行）\n", *flagOut, bytes.Count(code, []byte("\n")))
}

// generate 解析 src 目录全部非测试文件，产出可用 gofmt 格式化的门面源码。
// 返回未格式化源码；测试用 go/format.Source 规范化后比对。
func generate(src string) ([]byte, error) {
	fset := token.NewFileSet()
	entries, err := os.ReadDir(src)
	if err != nil {
		return nil, err
	}
	var files []*ast.File
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(src, name), nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("%s 下没有可解析的 Go 源文件", src)
	}

	// 别名 → 导入路径（按文件收集，签名里出现的限定符据此决定 import）。
	imports := map[string]string{} // ident -> path
	for _, f := range files {
		for _, im := range f.Imports {
			path := strings.Trim(im.Path.Value, `"`)
			alias := filepath.Base(path)
			if im.Name != nil {
				alias = im.Name.Name
			}
			imports[alias] = path
		}
	}

	needed := map[string]bool{} // 签名里出现的限定符
	// 输出按符号名排序：门面与「符号写在哪个源文件」解耦，拆文件 / 改文件名
	// 不会产生无意义 diff（CI 校验 go generate 后工作区无变更）。
	type entry struct{ name, text string }
	var symbols []entry
	var buf bytes.Buffer // 单个符号（含注释）的输出缓冲
	w := bufio.NewWriter(&buf)

	// collect 扫描表达式里的 SelectorExpr，记录 X 标识符。
	collect := func(exprs ...ast.Node) {
		for _, e := range exprs {
			if e == nil || reflect.ValueOf(e).Kind() == reflect.Pointer && reflect.ValueOf(e).IsNil() {
				continue
			}
			ast.Inspect(e, func(n ast.Node) bool {
				if sel, ok := n.(*ast.SelectorExpr); ok {
					if id, ok := sel.X.(*ast.Ident); ok {
						needed[id.Name] = true
					}
				}
				return true
			})
		}
	}
	// emit 向缓冲区写一行；bytes.Buffer 的写入不会失败，忽略 err 以过 errcheck。
	emit := func(format string, a ...any) { _, _ = fmt.Fprintf(w, format, a...) }
	doc := func(cg *ast.CommentGroup) {
		if cg == nil {
			return
		}
		for _, c := range cg.List {
			emit("%s\n", c.Text)
		}
	}
	exprStr := func(e ast.Expr) string {
		var b bytes.Buffer
		_ = printer.Fprint(&b, fset, e)
		return b.String()
	}
	// flush 收尾一个符号：把缓冲内容挂到 entries 上，稍后统一按名字排序输出。
	flush := func(name string) {
		_ = w.Flush()
		symbols = append(symbols, entry{name, buf.String()})
		buf.Reset()
	}

	for _, f := range files {
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv != nil || !d.Name.IsExported() || d.Type.TypeParams != nil {
					continue
				}
				var args []string
				n := 0
				for _, field := range d.Type.Params.List {
					names := field.Names
					if len(names) == 0 {
						names = []*ast.Ident{ast.NewIdent(fmt.Sprintf("a%d", n))}
					}
					collect(field.Type)
					for _, id := range names {
						n++
						if _, variadic := field.Type.(*ast.Ellipsis); variadic {
							args = append(args, id.Name+"...")
						} else {
							args = append(args, id.Name)
						}
					}
				}
				collect(d.Type.Results)
				// 重建参数/返回类型字符串。
				var params []string
				for _, field := range d.Type.Params.List {
					typ := exprStr(field.Type)
					if len(field.Names) == 0 {
						params = append(params, typ)
						continue
					}
					var names []string
					for _, id := range field.Names {
						names = append(names, id.Name)
					}
					params = append(params, strings.Join(names, ", ")+" "+typ)
				}
				sig := "func " + d.Name.Name + "(" + strings.Join(params, ", ") + ")"
				if d.Type.Results != nil && len(d.Type.Results.List) > 0 {
					if len(d.Type.Results.List) == 1 && len(d.Type.Results.List[0].Names) == 0 {
						sig += " " + exprStr(d.Type.Results.List[0].Type)
					} else {
						var rs []string
						for _, r := range d.Type.Results.List {
							var names []string
							for _, id := range r.Names {
								names = append(names, id.Name)
							}
							if len(names) == 0 {
								rs = append(rs, exprStr(r.Type))
							} else {
								rs = append(rs, strings.Join(names, ", ")+" "+exprStr(r.Type))
							}
						}
						sig += " (" + strings.Join(rs, ", ") + ")"
					}
				}
				doc(d.Doc)
				call := "widgets." + d.Name.Name + "(" + strings.Join(args, ", ") + ")"
				if d.Type.Results != nil && len(d.Type.Results.List) > 0 {
					emit("%s { return %s }\n\n", sig, call)
				} else {
					emit("%s { %s }\n\n", sig, call)
				}
				flush(d.Name.Name)
			case *ast.GenDecl:
				if d.Tok == token.IMPORT {
					continue
				}
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if !s.Name.IsExported() || s.TypeParams != nil {
							continue
						}
						if d.Doc != nil {
							doc(d.Doc)
						} else {
							doc(s.Doc)
						}
						emit("type %s = widgets.%s\n\n", s.Name.Name, s.Name.Name)
						flush(s.Name.Name)
					case *ast.ValueSpec:
						for _, name := range s.Names {
							if !name.IsExported() {
								continue
							}
							if d.Doc != nil && len(d.Specs) == 1 {
								doc(d.Doc)
							} else {
								doc(s.Doc)
							}
							emit("%s %s = widgets.%s\n\n", strings.ToLower(d.Tok.String()), name.Name, name.Name)
							flush(name.Name)
						}
					}
				}
			}
		}
	}
	_ = w.Flush()

	// 按符号名排序（同名常量组保持源文件内顺序），再拼成 body。
	sort.SliceStable(symbols, func(i, j int) bool { return symbols[i].name < symbols[j].name })
	var used bytes.Buffer
	for _, e := range symbols {
		used.WriteString(e.text)
	}
	// import 列表：widgets 固定；其余按签名里的限定符补充。
	var imps []string
	for ident := range needed {
		if ident == "widgets" {
			continue
		}
		if path, ok := imports[ident]; ok {
			if ident == filepath.Base(path) {
				imps = append(imps, fmt.Sprintf("%q", path))
			} else {
				imps = append(imps, fmt.Sprintf("%s %q", ident, path))
			}
		} else {
			// 签名里的限定符只能是源文件导入过的包；未知即报错，避免生成坏代码。
			return nil, fmt.Errorf("签名里的限定符 %q 找不到对应 import", ident)
		}
	}
	sort.Strings(imps)

	var out bytes.Buffer
	fmt.Fprintf(&out, `// Code generated by scripts/genfacade from package widgets; DO NOT EDIT.
//
// Package ant 是 widgets 包（目录 widgets、包名 ant）的门面：目录名与包名一致，
// 使用者可以直接
//
//	import "github.com/lishuangquan1987/mygo-antdesign/ant"
//
// 而无需写别名。本文件中的每个符号都是 widgets 对应导出符号的别名（类型 /
// 常量 / 变量）或一行转发函数，注释原样复制，两包可混用。用法与控件列表见
// widgets 包文档与 https://lishuangquan1987.github.io/mygo-antdesign/controls/
package ant

import (
	widgets %s
%s)
`, srcImport, strings.Join(imps, "\n"))
	out.Write(used.Bytes())
	return out.Bytes(), nil
}
