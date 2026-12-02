// Command genfacade 生成唯一公开包 ant：使用者只 import 这一个包即可同时拿到
//
//	internal/widgets  换肤后的控件（Button / Table / Form …）
//	internal/theme    主题与 Token（Light / Dark / Apply / Sub / AntToken …）
//	internal/extra    缺口控件（Tree / Upload / Transfer / Carousel / QRCode …）
//	internal/icon     antd 图标常量与渲染函数（Close / Search / Icon / WithColor …）
//
// 实现包全部下沉在 internal/ 下，外部只能通过 ant 使用（Go 的 internal 规则
// 在编译期保证这一点）。
//
// 门面里的每个符号都是源包对应导出符号的别名（类型 / 常量 / 变量）或一行
// 转发函数，注释原样复制；四个源包仍可直接导入，两套写法可混用。
//
//	go generate ./ant        # 在仓库根目录执行，重新生成 ant/ant.go
//	go run ./tools/genfacade   # 等价（默认 -root . -out ant/ant.go）
//
// 跨包重名由 sources 顺序 + renames 显式改名（见下），改不掉的冲突会让生成
// 直接失败，不会静默丢符号。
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
	"regexp"
	"sort"
	"strings"
)

var (
	flagRoot = flag.String("root", ".", "仓库根目录（go:generate 在 widgets/ 内运行时传 ..）")
	flagOut  = flag.String("out", "ant/ant.go", "输出文件")
)

// source 是参与门面的源包。alias 同时用作门面里的 import 别名。
type source struct {
	alias string
	dir   string
}

// sources 顺序决定同名符号的优先级（先到先得）；真正的冲突用 renames 解决。
var sources = []source{
	{"widgets", "internal/widgets"},
	{"theme", "internal/theme"},
	{"extra", "internal/extra"},
	{"icon", "internal/icon"},
}

// renames 处理跨包重名：
//   - 图标常量与控件同名时加 Icon 前缀（Calendar → IconCalendar …），控件保留
//     自然名字；
//   - widgets.Icon 收 *ui.SVG，改名 SVGIcon，把最常用的 Icon 让给
//     icon.Icon(c, svgData, size, opts...)。
var renames = map[string]map[string]string{
	"widgets": {"Icon": "SVGIcon"},
	"icon": {
		"Calendar":     "IconCalendar",
		"Delete":       "IconDelete",
		"Export":       "IconExport",
		"Loading":      "IconLoading",
		"Notification": "IconNotification",
		"Upload":       "IconUpload",
	},
}

// entry 是一个待输出的门面声明。
type entry struct {
	name string // 门面里的最终名字（排序、查重用）
	text string // 已渲染的声明（含注释）
}

// pkg 是解析后的源包信息。
type pkg struct {
	src     source
	files   []*ast.File
	imports map[string]string // 别名 → 导入路径（包内并集）
	types   map[string]bool   // 导出的类型名（签名里需要加包前缀）
}

// renderer 收集单个声明的注释与代码，take 时一次性取出。
type renderer struct {
	buf bytes.Buffer
	w   *bufio.Writer
}

func newRenderer() *renderer {
	r := &renderer{}
	r.w = bufio.NewWriter(&r.buf)
	return r
}

func (r *renderer) emit(format string, a ...any) { _, _ = fmt.Fprintf(r.w, format, a...) }

func (r *renderer) doc(cg *ast.CommentGroup) {
	if cg == nil {
		return
	}
	for _, c := range cg.List {
		r.emit("%s\n", c.Text)
	}
}

func (r *renderer) take() string {
	_ = r.w.Flush()
	s := r.buf.String()
	r.buf.Reset()
	return s
}

func main() {
	flag.Parse()
	code, err := generate(*flagRoot)
	if err != nil {
		fmt.Fprintln(os.Stderr, "genfacade:", err)
		os.Exit(1)
	}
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

// qualifier 把「本包自有类型名」加上包前缀，避免门面里出现未定义的
// AntToken / TransferOption 之类。
func qualifier(p *pkg) func(string) string {
	names := make([]string, 0, len(p.types))
	for n := range p.types {
		names = append(names, n)
	}
	sort.Strings(names)
	res := make([]*regexp.Regexp, len(names))
	for i, n := range names {
		// 前面不是标识符字符或点（避免把已限定的 pkg.Name 再限定一次）。
		res[i] = regexp.MustCompile(`(^|[^A-Za-z0-9_.])` + regexp.QuoteMeta(n) + `\b`)
	}
	return func(s string) string {
		for i, re := range res {
			s = re.ReplaceAllString(s, "${1}"+p.src.alias+"."+names[i])
		}
		return s
	}
}

// generate 解析 sources 并产出可用 gofmt 格式化的门面源码（未格式化）。
func generate(root string) ([]byte, error) {
	fset := token.NewFileSet()
	var pkgs []*pkg
	for _, src := range sources {
		files, err := parseDir(fset, filepath.Join(root, src.dir))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", src.alias, err)
		}
		if len(files) == 0 {
			return nil, fmt.Errorf("%s 下没有可解析的 Go 源文件", src.dir)
		}
		p := &pkg{src: src, files: files, imports: map[string]string{}, types: map[string]bool{}}
		for _, f := range files {
			for _, im := range f.Imports {
				path := strings.Trim(im.Path.Value, `"`)
				alias := filepath.Base(path)
				if im.Name != nil {
					alias = im.Name.Name
				}
				p.imports[alias] = path
			}
			declTypes(f, p.types)
		}
		pkgs = append(pkgs, p)
	}

	var entries []entry
	final := map[string]string{}   // 最终名 → 来源包（查重用）
	needed := map[string]bool{}    // 签名里出现的限定符（ui / time …）
	imports := map[string]string{} // 限定符 → 导入路径（跨包并集）

	for _, p := range pkgs {
		qualify := qualifier(p)
		exprStr := func(e ast.Expr) string {
			var b bytes.Buffer
			_ = printer.Fprint(&b, fset, e)
			// 变参 ``...T`` 里的 T 前面是点，会被「已限定」的规则跳过；
			// 先把省略号换成占位符，限定完再换回来。
			s := strings.ReplaceAll(b.String(), "...", "\x00")
			s = qualify(s)
			return strings.ReplaceAll(s, "\x00", "...")
		}
		// collect 记录类型表达式里的限定符（ui.Element 的 ui），用于补 import。
		collect := func(e ast.Node) {
			if e == nil {
				return
			}
			v := reflect.ValueOf(e)
			if v.Kind() == reflect.Pointer && v.IsNil() {
				return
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

		for _, f := range p.files {
			for _, d := range f.Decls {
				switch x := d.(type) {
				case *ast.FuncDecl:
					if x.Recv != nil || !x.Name.IsExported() {
						continue
					}
					name, _ := mappedName(p.src.alias, x.Name.Name)
					r := newRenderer()
					r.doc(x.Doc)
					r.emit("%s\n\n", renderFunc(x, p, name, exprStr, collect))
					if err := addEntry(&entries, final, p.src.alias, x.Name.Name, name, r.take()); err != nil {
						return nil, err
					}
				case *ast.GenDecl:
					if x.Tok == token.IMPORT {
						continue
					}
					for _, spec := range x.Specs {
						switch s := spec.(type) {
						case *ast.TypeSpec:
							if !s.Name.IsExported() || s.TypeParams != nil {
								continue
							}
							name, _ := mappedName(p.src.alias, s.Name.Name)
							r := newRenderer()
							if x.Doc != nil {
								r.doc(x.Doc)
							} else {
								r.doc(s.Doc)
							}
							r.emit("type %s = %s.%s\n\n", name, p.src.alias, s.Name.Name)
							if err := addEntry(&entries, final, p.src.alias, s.Name.Name, name, r.take()); err != nil {
								return nil, err
							}
						case *ast.ValueSpec:
							for _, n := range s.Names {
								if !n.IsExported() {
									continue
								}
								name, _ := mappedName(p.src.alias, n.Name)
								r := newRenderer()
								if x.Doc != nil && len(x.Specs) == 1 {
									r.doc(x.Doc)
								} else {
									r.doc(s.Doc)
								}
								r.emit("%s %s = %s.%s\n\n",
									strings.ToLower(x.Tok.String()), name, p.src.alias, n.Name)
								if err := addEntry(&entries, final, p.src.alias, n.Name, name, r.take()); err != nil {
									return nil, err
								}
							}
						}
					}
				}
			}
		}

		// 记录该包的导入别名，供签名里的限定符反查路径。
		for alias, path := range p.imports {
			if prev, ok := imports[alias]; ok && prev != path {
				return nil, fmt.Errorf("导入别名 %q 同时指向 %s 与 %s", alias, prev, path)
			}
			imports[alias] = path
		}
	}

	// import 列表：四个源包 + 签名里用到的其它包。
	imps := map[string]string{}
	for _, p := range pkgs {
		imps[p.src.alias] = "github.com/lishuangquan1987/mygo-antdesign/" + p.src.dir
	}
	for ident := range needed {
		if _, ok := imps[ident]; ok {
			continue
		}
		path, ok := imports[ident]
		if !ok {
			return nil, fmt.Errorf("签名里的限定符 %q 找不到对应 import", ident)
		}
		imps[ident] = path
	}
	aliases := make([]string, 0, len(imps))
	for a := range imps {
		aliases = append(aliases, a)
	}
	sort.Strings(aliases)
	// 源包一律显式起别名：import 路径末段与包名不一定相同（且 internal/ 前缀
	// 会让默认包名带歧义），写清别名可避免生成代码里出现意外的包名。
	srcAlias := map[string]bool{}
	for _, p := range pkgs {
		srcAlias[p.src.alias] = true
	}
	var importBlock strings.Builder
	for _, a := range aliases {
		path := imps[a]
		if a == filepath.Base(path) && !srcAlias[a] {
			fmt.Fprintf(&importBlock, "\t%q\n", path)
		} else {
			fmt.Fprintf(&importBlock, "\t%s %q\n", a, path)
		}
	}

	// 按最终名字排序，输出与文件布局解耦（拆文件不产生无意义 diff）。
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].name < entries[j].name })
	var body bytes.Buffer
	for _, e := range entries {
		body.WriteString(e.text)
	}

	var out bytes.Buffer
	fmt.Fprintf(&out, `// Code generated by tools/genfacade from packages widgets, theme, extra, icon; DO NOT EDIT.
//
// Package ant 是整套库的唯一入口：目录名与包名一致，一次 import 即可拿到
// 控件、主题、缺口控件与图标：
//
//	import (
//	    "github.com/egoist/mygo/ui"
//	    "github.com/lishuangquan1987/mygo-antdesign/ant"
//	)
//
//	ant.Apply(c, ant.Dark())                                         // theme.Apply
//	ant.Button(c, "保存", ant.Primary())                              // widgets.Button
//	ant.Tree(c, nodes, ant.TreeDefaultExpand())                       // extra.Tree
//	ant.Icon(c, ant.Close, ant.Space(2.5), ant.WithColor(t.TextMuted)) // icon.Icon
//
// 本文件里的每个符号都是 internal/widgets、internal/theme、internal/extra、
// internal/icon 对应导出符号的别名（类型 / 常量 / 变量）或一行转发函数，注释
// 原样复制。实现包全部位于 internal/ 下，外部无法直接导入——本包是唯一入口。
// 跨包重名已显式改名：图标常量与控件同名时加 Icon 前缀（ant.IconCalendar、
// ant.IconUpload），widgets.Icon（收 *ui.SVG）改名为 ant.SVGIcon。
package ant

import (
%s)
`, importBlock.String())
	out.Write(body.Bytes())
	return out.Bytes(), nil
}

// mappedName 返回符号在门面里的名字；第二个返回值表示是否改过名。
func mappedName(pkgAlias, orig string) (string, bool) {
	if m, ok := renames[pkgAlias]; ok {
		if renamed, ok := m[orig]; ok {
			return renamed, true
		}
	}
	return orig, false
}

// addEntry 记录一个声明并查重；改名的符号补一行说明，方便与原名对上。
func addEntry(entries *[]entry, final map[string]string, pkgAlias, orig, name, text string) error {
	if name != orig {
		text = fmt.Sprintf("// %s 对应 %s.%s（跨包重名，已改名）。\n", name, pkgAlias, orig) + text
	}
	if prev, ok := final[name]; ok {
		return fmt.Errorf("符号 %q 同时来自 %s 与 %s：请在 renames 里显式改名", name, prev, pkgAlias)
	}
	final[name] = pkgAlias
	*entries = append(*entries, entry{name: name, text: text})
	return nil
}

// parseDir 解析目录下的非测试 Go 文件。
func parseDir(fset *token.FileSet, dir string) ([]*ast.File, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var files []*ast.File
	for _, e := range ents {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	return files, nil
}

// declTypes 收集文件里声明的导出类型名。
func declTypes(f *ast.File, set map[string]bool) {
	for _, d := range f.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok || g.Tok != token.TYPE {
			continue
		}
		for _, sp := range g.Specs {
			if s, ok := sp.(*ast.TypeSpec); ok && s.Name.IsExported() {
				set[s.Name.Name] = true
			}
		}
	}
}

// renderFunc 渲染一个转发函数；泛型函数保留类型参数。
func renderFunc(d *ast.FuncDecl, p *pkg, name string,
	exprStr func(ast.Expr) string, collect func(ast.Node)) string {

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

	sig := "func " + name
	if tp := d.Type.TypeParams; tp != nil && len(tp.List) > 0 {
		var ts []string
		for _, f := range tp.List {
			typ := exprStr(f.Type)
			if len(f.Names) == 0 {
				ts = append(ts, typ)
				continue
			}
			var names []string
			for _, id := range f.Names {
				names = append(names, id.Name)
			}
			ts = append(ts, strings.Join(names, ", ")+" "+typ)
		}
		sig += "[" + strings.Join(ts, ", ") + "]"
	}
	sig += "(" + strings.Join(params, ", ") + ")"

	hasResult := d.Type.Results != nil && len(d.Type.Results.List) > 0
	if hasResult {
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

	call := p.src.alias + "." + d.Name.Name + "(" + strings.Join(args, ", ") + ")"
	if hasResult {
		return sig + " { return " + call + " }"
	}
	return sig + " { " + call + " }"
}
