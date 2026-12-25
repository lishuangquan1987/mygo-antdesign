package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// 示例覆盖守卫（docs/design/14 §四）：Gallery 是调用者的参考，每个导出的
// 构造函数与用户面选项都应该能在 samples/ 或 gallery/ 里找到用法。
//
//   - 构造函数：返回 ui.Element / *ui.ListElement 的导出函数，另加 Message /
//     Notify 消息系列（v2 的构造函数不再接收 c *ui.Context）；
//   - 选项：返回类型名以 Option 结尾的导出函数；
//   - 白名单：需要平台资源、无法在无头示例中演示的控件，以及面向扩展控件
//     作者 / 导出工具的底层 API（见 docs/design/14 §四的分类）。
//
// 新增导出后若零调用，本测试失败：要么补示例，要么在白名单里写明理由。

var coverageCtorAllowlist = map[string]string{
	"Video":             "需要平台媒体框架（video.Open 可能 ErrUnsupported），截图不可控",
	"WebView":           "需要平台 WebView 资源",
	"NativeView":        "需要平台原生视图句柄",
	"SpaceCompactBlock": "Deprecated 兼容别名（同 SpaceCompactGrowFirst），示例统一用 SpaceCompactGrowFirst",
}

var coverageOptionAllowlist = map[string]string{
	"MarkdownLinkMenu": "需要 ui.Menu 构建 API；主路径由 MarkdownOnLink 示例覆盖",
	"CardActions":      "旧的单闭包 API，保留兼容；等宽推荐 CardActionsEach，示例已覆盖新 API",
}

type apiKind int

const (
	apiCtor apiKind = iota
	apiOption
)

// antExportedAPI 解析 ant/ 的非测试源码，收集导出构造函数与选项函数。
func antExportedAPI(t *testing.T) map[string]apiKind {
	t.Helper()
	fset := token.NewFileSet()
	entries, err := os.ReadDir(filepath.Join("..", "..", "ant"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]apiKind{}
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join("..", "..", "ant", name), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || !fn.Name.IsExported() || fn.Type.Results == nil {
				continue
			}
			// 构造函数：v2 返回 ui.Element / *ui.ListElement 的导出函数，另加
			// Message / Notify 消息系列（见 constructors_test.go）。
			if isConstructor(fn) {
				out[fn.Name.Name] = apiCtor
				continue
			}
			// 选项：func X(...) XxxOption（恰好一个结果，类型名以 Option 结尾）
			if len(fn.Type.Results.List) == 1 {
				rt := fn.Type.Results.List[0].Type
				var name string
				switch ty := rt.(type) {
				case *ast.Ident:
					name = ty.Name
				case *ast.SelectorExpr:
					name = ty.Sel.Name
				}
				if strings.HasSuffix(name, "Option") {
					out[fn.Name.Name] = apiOption
				}
			}
		}
	}
	return out
}

// sampleSources 读取 samples/ 与 gallery/ 的非测试源码。
func sampleSources(t *testing.T) string {
	t.Helper()
	var sb strings.Builder
	for _, root := range []string{filepath.Join("..", "..", "samples"), filepath.Join("..", "..", "gallery")} {
		err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			sb.Write(data)
			sb.WriteByte('\n')
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return sb.String()
}

func TestSamplesCoverExportedAPI(t *testing.T) {
	api := antExportedAPI(t)
	src := sampleSources(t)
	var missingCtors, missingOpts []string
	for name, kind := range api {
		// ant.Name( 或 ant.Name[（泛型构造函数）
		if regexp.MustCompile(`\bant\.` + regexp.QuoteMeta(name) + `[\(\[]`).MatchString(src) {
			continue
		}
		switch kind {
		case apiCtor:
			if coverageCtorAllowlist[name] == "" {
				missingCtors = append(missingCtors, name)
			}
		case apiOption:
			if coverageOptionAllowlist[name] == "" {
				missingOpts = append(missingOpts, name)
			}
		}
	}
	sort.Strings(missingCtors)
	sort.Strings(missingOpts)
	if len(missingCtors) > 0 {
		t.Errorf("以下导出构造函数在 samples/ 与 gallery/ 中零调用，请补示例（或在 coverageCtorAllowlist 写明理由）：\n  %s",
			strings.Join(missingCtors, ", "))
	}
	if len(missingOpts) > 0 {
		t.Errorf("以下导出选项在 samples/ 与 gallery/ 中零调用，请补示例（或在 coverageOptionAllowlist 写明理由）：\n  %s",
			strings.Join(missingOpts, ", "))
	}
}
