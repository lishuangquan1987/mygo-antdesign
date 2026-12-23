// 命令 check 是样式铁律的静态检查工具（CI 门禁）：
//
//	go run ./internal/check
//
// 扫描 ant/ 与 ant-mobile/ 控件库包的非测试 Go 文件（samples/ 与 gallery/ 为
// 展示应用，不在检查范围），禁止：
//   - 裸颜色：任意包的 Hex / RGB / RGBA / Oklch 调用（含 style 别名 s.*；颜色必须来自主题）
//   - 裸间距：Padding/Gap/Margin/Size( 后直接跟数字字面量
//     （间距必须走 t.Space / t.Rem）
//   - 非 ASCII 字符串字面量：控件可见文案 / 朗读名必须走 ant.Locale
//     （SetLocale 才能替换；豁免符号见 allowedLiterals）
//
// 此外校验仓库内全部文件路径都符合 Go 模块 zip 的路径字符规则（ASCII 字母
// 数字与有限标点、Unicode 字母；段不以点结尾、不是 Windows 保留名）：全角
// 标点等非字母字符会导致 `go get` 时模块代理打包失败（malformed file path /
// invalid char），参见 golang.org/x/mod/module 的 CheckFilePath。
//
// 豁免：preset.go / palette.go（Token 真源）、icons_gen.go / icon.go（图标）、
// variant.go（派生色）、locale.go（默认文案真源）、*_test.go、goldens，见 exemptFiles。
package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// 扫描的目录。
var targets = []string{"ant", "ant-mobile"}

// 不检查的文件（按文件名）：
//   - preset.go：Token 真源（seed 色值）本身就要写颜色；
//   - palette.go：antd 预设色板的语义色阶（亮 / 暗 各一套），与 preset.go 同为 Token 真源；
//   - icons_gen.go / icon.go：生成的图标数据；SVG 解析失败时的占位文本字号；
//   - variant.go：hover/pressed 派生色需把主题色与纯黑 / 纯白混合；
//   - locale.go：默认文案（简体中文）的唯一真源，控件代码经 Locale 取用。
//
// ant-mobile 的豁免按目录登记（AGENTS.md §2.1 / docs/design/16 §4.3、§12.6）：
// theme.go / token.go / icons_gen.go / icon.go / variant.go / locale.go / cssbase.go。
var exemptFiles = map[string]bool{"preset.go": true, "palette.go": true, "icons_gen.go": true, "icon.go": true, "variant.go": true, "locale.go": true}

// exemptByDir 按目录追加的豁免：键为相对路径前缀（'/' 分隔），值为该目录内
// 额外豁免的文件名集合（叠加在 exemptFiles 之上）。
var exemptByDir = map[string]map[string]bool{
	"ant-mobile": {"theme.go": true, "token.go": true, "cssbase.go": true},
}

// 禁止的裸颜色构造（按方法名匹配，不依赖导入别名：ant-mobile 以 s 别名
// 导入 style，同样必须拦截）。
var rawColorFns = map[string]bool{
	"Hex": true, "RGB": true, "RGBA": true, "Oklch": true,
}

// allowedLiterals 允许出现在控件代码里的非 ASCII 字符串字面量（排版符号，
// 不是可翻译文案）：
//   - "•••"：Pagination 省略号（antd jump-prev/next）；
//   - "…"：截断省略号（trimName 等拼接用）；
//   - "→"：RangePicker 起止分隔符；
//   - "•"：ant-mobile PasscodeInput 密码点。
var allowedLiterals = map[string]bool{"•••": true, "…": true, "→": true, "•": true}

// 间距方法与最小参数个数：Padding(v ...)、Size(w,h) 全查；
// Gap 单参数方法由裸数字规则覆盖。方向性 / 定位方法同样拦截（此前缺失
// 导致 s.PaddingTop(8) 等裸字面量绕过门禁）。
var spacingMethods = map[string]bool{
	"Padding": true, "PaddingX": true, "PaddingY": true,
	"PaddingStart": true, "PaddingEnd": true,
	"PaddingTop": true, "PaddingBottom": true, "PaddingLeft": true, "PaddingRight": true,
	"Margin": true, "MarginX": true, "MarginY": true,
	"MarginStart": true, "MarginEnd": true, "MarginTop": true, "MarginBottom": true,
	"MarginLeft": true, "MarginRight": true,
	"Gap": true, "GapX": true, "GapY": true,
	"Size": true, "Width": true, "Height": true, "MinWidth": true, "MinHeight": true,
	"MaxWidth": true, "MaxHeight": true,
	"Top": true, "Bottom": true, "Left": true, "Right": true,
	"Radius": true,
}

// radiusBaseline Radius 的视觉基准字面量：0 = 无圆角（rectangular），
// 100 / 1000 = 全圆角胶囊（antd-mobile 的 round / badge / toast，任意尺寸下
// 饱和为半圆）。其余非零字面量仍按裸间距拦截。
var radiusBaseline = map[string]bool{"0": true, "0.0": true, "100": true, "1000": true}

// offsetBaseline 是裸 DIP 的视觉基准：s.Offset 的 0 / ±0.5 / ±1（墨条压住
// 1px 描边、半像素对齐），以及加减表达式里的 ±1 / ±0.5 微调（h/2-1、x+0.5）；
// 按绝对值比较（取负的字面量在 spacingLiteral 里只留数值）。其余偏移 /
// 加减操作数必须走 t.Space / t.Rem。
var offsetBaseline = map[string]bool{"0": true, "0.0": true, "0.5": true, "1": true, "1.0": true}

// themeMeasureCalls 是「参数是主题单位 / 画布百分比」的度量调用白名单：
// 它们的实参数字不是裸 DIP，解包调用时不得误报。除此之外的任意调用
// （someCall(8)、float32(8) 等类型转换 / 辅助函数）都要继续向下检查字面量。
// 只收录「真有单位语义」的调用：s.Offset(v) 是裸 DIP 偏移、internal.CircleRadius
// 只是 size/2 的几何派生（Radius(CircleRadius(h)) 的 h 是变量，不受影响），
// 参数里的数字仍是裸像素，不在白名单内——s.Top(s.Offset(8))、
// Radius(CircleRadius(8)) 同样会被拦下。
var themeMeasureCalls = map[string]bool{
	"Space": true, "Rem": true,
	"ControlHeight": true, "ControlRadius": true, "ControlFont": true,
	"FontText": true, "InputPaddingX": true,
	"Percent": true,
}

func callFuncName(call *ast.CallExpr) string {
	switch fn := call.Fun.(type) {
	case *ast.SelectorExpr:
		return fn.Sel.Name
	case *ast.Ident:
		return fn.Name
	}
	return ""
}

// spacingLiteral 取参数中的数字字面量（含负号与 t.Space(n)+4 这类二元
// 表达式里的裸操作数——只拦字面量本身，t.Space / 变量调用放行）。
// 会解包括号、正负号、类型转换与普通函数调用：float32(8)、someCall(8)
// 这类把裸字面量藏在调用里的写法同样会被拦下；主题度量调用（t.Space /
// t.Rem / internal.ControlHeight / s.Percent 等）按其单位语义放行。
func spacingLiteral(arg ast.Expr) *ast.BasicLit {
	switch a := arg.(type) {
	case *ast.BasicLit:
		if a.Kind == token.FLOAT || a.Kind == token.INT {
			return a
		}
	case *ast.UnaryExpr: // 负数字面量 / 取负的派生表达式
		if a.Op == token.SUB || a.Op == token.ADD {
			return spacingLiteral(a.X)
		}
	case *ast.ParenExpr:
		return spacingLiteral(a.X)
	case *ast.BinaryExpr:
		lx, ly := spacingLiteral(a.X), spacingLiteral(a.Y)
		xCall, yCall := hasCall(a.X), hasCall(a.Y)
		// 拦三类：调用与裸字面量混合（t.Space(2)+4——裸 4 绕过主题度量）、
		// 两侧全字面量的裸算术（2+4）、加减表达式里与变量 / 乘法派生并列的
		// 裸操作数（font17*6.8+12、h/2+4：旁边的变量不改变「+12 是裸像素」）。
		// 纯变量派生（h/2、thumb/2）、乘法缩放（2*width：倍数不是像素）放行，
		// 它们是构建期算出的尺寸；±1 / ±0.5 的加减微调属视觉基准，放行。
		if lx != nil && yCall {
			return lx
		}
		if ly != nil && xCall {
			return ly
		}
		if lx != nil && ly != nil {
			return lx
		}
		if a.Op == token.ADD || a.Op == token.SUB {
			if lx != nil && !offsetBaseline[lx.Value] {
				return lx
			}
			if ly != nil && !offsetBaseline[ly.Value] {
				return ly
			}
		}
	case *ast.CallExpr:
		// 主题度量 / 画布单位调用：数字参数属于主题比例 / 百分比，放行。
		if themeMeasureCalls[callFuncName(a)] {
			return nil
		}
		// 解包类型转换（float32(8)）与普通调用（someCall(8)）：优先取
		// 非零字面量，避免 someCall(0, 8) 被首个 0 掩蔽。
		var zero *ast.BasicLit
		for _, sub := range a.Args {
			lit := spacingLiteral(sub)
			if lit == nil {
				continue
			}
			if lit.Value != "0" && lit.Value != "0.0" {
				return lit
			}
			if zero == nil {
				zero = lit
			}
		}
		return zero
	}
	return nil
}

// hasCall 判断表达式内是否含函数调用（t.Space / internal.Rem 等合法度量）。
func hasCall(e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		if _, ok := n.(*ast.CallExpr); ok {
			found = true
			return false
		}
		return true
	})
	return found
}

// isRawSpacing 判断「方法后直接跟非零数字字面量」这一类明显违规。0 豁免——
// Padding(0, …) 的 0 是「无边距」语义，与 1px 描边同属视觉基准例外；
// s.Offset 的基准见 offsetBaseline。
func isRawSpacing(call *ast.CallExpr) bool {
	sel, _ := call.Fun.(*ast.SelectorExpr)
	isRadius := sel != nil && sel.Sel.Name == "Radius"
	for _, arg := range call.Args {
		if c, ok := arg.(*ast.CallExpr); ok && callFuncName(c) == "Offset" {
			lit := spacingLiteral(c)
			if lit == nil || offsetBaseline[lit.Value] {
				continue // Offset(0 / ±0.5 / ±1 / 主题度量)：偏移视觉基准
			}
			return true
		}
		if lit := spacingLiteral(arg); lit != nil {
			if lit.Value == "0" || lit.Value == "0.0" {
				continue // 0 = 无边距 / 无圆角，豁免
			}
			if isRadius && radiusBaseline[lit.Value] {
				continue // Radius 视觉基准（见 radiusBaseline）
			}
			if lit.Value == "1" && sel != nil && (sel.Sel.Name == "Width" || sel.Sel.Name == "Height") {
				continue // 1px 基准线（Divider 的 1px 线条、1px 描边同语义）
			}
			return true
		}
	}
	return false
}

// 字号小于 antd 最小字号 fontSizeSM=12 的文本在 DirectWrite 下笔画发虚，
// 控件内文本必须走 internal.FontText（自带 12px 下限），不能用 Rem 直降。
// ant-mobile 豁免：antd-mobile 的字号体系本身就定义了 9–11px 档
// （--adm-font-size-1..3，如 Badge 数字、辅助说明），其视觉基线在
// docs/design/16 §5.1 固化；这些档位按规范原样输出，不做 12px 提升。
const minFont = 12.0

// minFontExemptByDir 按目录豁免小字号检查（键为目录，值是否豁免）。
var minFontExemptByDir = map[string]bool{"ant-mobile": true}

// rawFontSize 判断一次 FontSize(...) 调用是否把文本压到 12px 以下：
//   - FontSize(10) / FontSize(12-4) / FontSize(float32(10)) / FontSize(someCall(8))
//     这类常量或可解包的字面量 < 12；
//   - FontSize(internal.Rem(t, 0.86)) / FontSize(t.Rem(0.86))：比例 < 1，
//     紧凑档（基准 12）会算成 10px，必须改用 internal.FontText；
//   - 已走主题字号封底的 internal.FontText / internal.ControlFont 放行。
func rawFontSize(call *ast.CallExpr) (string, bool) {
	if len(call.Args) != 1 {
		return "", false
	}
	return fontLiteral(call.Args[0])
}

func fontLiteral(arg ast.Expr) (string, bool) {
	switch a := arg.(type) {
	case *ast.BasicLit:
		if a.Kind != token.FLOAT && a.Kind != token.INT {
			return "", false
		}
		if v, err := strconv.ParseFloat(a.Value, 64); err == nil && v > 0 && v < minFont {
			return a.Value, true
		}
	case *ast.ParenExpr:
		return fontLiteral(a.X)
	case *ast.UnaryExpr:
		if a.Op == token.ADD {
			return fontLiteral(a.X)
		}
		if a.Op == token.SUB {
			if v, ok := constNumber(a); ok && v > 0 && v < minFont {
				return formatNumber(v), true
			}
			return "", false
		}
	case *ast.BinaryExpr:
		if v, ok := constNumber(a); ok && v > 0 && v < minFont {
			return formatNumber(v), true
		}
	case *ast.CallExpr:
		switch callFuncName(a) {
		case "FontText", "ControlFont":
			return "", false // 自带 12px 下限的主题字号
		case "Rem":
			if len(a.Args) == 0 {
				return "", false
			}
			v, ok := constNumberAny(a.Args[len(a.Args)-1])
			if ok && v > 0 && v < 1 {
				return formatNumber(v), true
			}
			return "", false
		}
		// 其它调用（含 float32(10) 等类型转换 / someCall(8)）：解包实参。
		for _, sub := range a.Args {
			if desc, bad := fontLiteral(sub); bad {
				return desc, true
			}
		}
	}
	return "", false
}

// constNumber 计算纯数字常量表达式（支持括号、正负号与四则运算），用于
// 识别 s.FontSize(12-4) / Rem(t, 0.5+0.3) 这类被算术包装的字面量。
func constNumber(e ast.Expr) (float64, bool) {
	switch x := e.(type) {
	case *ast.BasicLit:
		if x.Kind != token.FLOAT && x.Kind != token.INT {
			return 0, false
		}
		v, err := strconv.ParseFloat(x.Value, 64)
		return v, err == nil
	case *ast.ParenExpr:
		return constNumber(x.X)
	case *ast.UnaryExpr:
		v, ok := constNumber(x.X)
		if !ok {
			return 0, false
		}
		switch x.Op {
		case token.SUB:
			return -v, true
		case token.ADD:
			return v, true
		}
	case *ast.BinaryExpr:
		lv, lok := constNumber(x.X)
		rv, rok := constNumber(x.Y)
		if !lok || !rok {
			return 0, false
		}
		switch x.Op {
		case token.ADD:
			return lv + rv, true
		case token.SUB:
			return lv - rv, true
		case token.MUL:
			return lv * rv, true
		case token.QUO:
			if rv == 0 {
				return 0, false
			}
			return lv / rv, true
		}
	}
	return 0, false
}

// constNumberAny 在 constNumber 之外额外解包单参数数值类型转换（float32(...)）。
func constNumberAny(e ast.Expr) (float64, bool) {
	if v, ok := constNumber(e); ok {
		return v, true
	}
	if call, ok := e.(*ast.CallExpr); ok && len(call.Args) == 1 {
		switch callFuncName(call) {
		case "float32", "float64", "int", "int32", "int64":
			return constNumberAny(call.Args[0])
		}
	}
	return 0, false
}

func formatNumber(v float64) string {
	return strconv.FormatFloat(math.Round(v*1e6)/1e6, 'g', -1, 64)
}

// exprString 给出违规参数的简短描述（字面量或调用名），够定位即可。
func exprString(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.BasicLit:
		return x.Value
	case *ast.ParenExpr:
		return "(" + exprString(x.X) + ")"
	case *ast.UnaryExpr:
		return x.Op.String() + exprString(x.X)
	case *ast.BinaryExpr:
		return exprString(x.X) + x.Op.String() + exprString(x.Y)
	case *ast.CallExpr:
		if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
			if n := selectorName(sel); n != "" {
				return n + "(…)"
			}
			return sel.Sel.Name + "(…)"
		}
		if id, ok := x.Fun.(*ast.Ident); ok {
			return id.Name + "(…)"
		}
	}
	return "…"
}

func selectorName(e ast.Expr) string {
	if s, ok := e.(*ast.SelectorExpr); ok {
		if x, ok := s.X.(*ast.Ident); ok {
			return x.Name + "." + s.Sel.Name
		}
	}
	return ""
}

func checkFile(path string) []string {
	var issues []string
	dir := filepath.Dir(filepath.ToSlash(path))
	fontExempt := minFontExemptByDir[dir]
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		return []string{fmt.Sprintf("%s: 解析失败: %v", path, err)}
	}
	// 非 ASCII 字符串字面量：扫描全文件（含包级 var/const），文案必须走 Locale。
	ast.Inspect(f, func(n ast.Node) bool {
		lit, ok := n.(*ast.BasicLit)
		if !ok || (lit.Kind != token.STRING && lit.Kind != token.CHAR) {
			return true
		}
		s, err := strconv.Unquote(lit.Value)
		if err != nil || !strings.ContainsFunc(s, func(r rune) bool { return r > 127 }) {
			return true
		}
		if allowedLiterals[s] {
			return true
		}
		pos := fset.Position(lit.Pos())
		issues = append(issues, fmt.Sprintf("%s:%d 非 ASCII 字符串字面量 %q：文案必须走 ant.Locale（SetLocale 可替换）",
			pos.Filename, pos.Line, s))
		return true
	})
	// 调用检查扫描整个文件 AST，而不是只看 FuncDecl 的函数体：包级 var /
	// const 初始化器、函数字面量（含立即调用）里的裸颜色 / 裸间距 / 小字号
	// 同样被拦截。ast.Inspect 会覆盖所有这些节点，且每个调用只访问一次。
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		// 裸颜色
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok && rawColorFns[sel.Sel.Name] {
			pos := fset.Position(call.Pos())
			issues = append(issues, fmt.Sprintf("%s:%d 裸颜色 %s(…)，颜色必须来自主题",
				pos.Filename, pos.Line, selectorName(call.Fun)))
		}
		// 裸间距
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok && spacingMethods[sel.Sel.Name] {
			if isRawSpacing(call) {
				pos := fset.Position(call.Pos())
				args := make([]string, len(call.Args))
				for i, arg := range call.Args {
					args[i] = types.ExprString(arg)
				}
				issues = append(issues, fmt.Sprintf("%s:%d 裸间距 %s(%s)，间距必须走 t.Space/t.Rem",
					pos.Filename, pos.Line, sel.Sel.Name, strings.Join(args, ", ")))
			}
		}
		// 文本字号低于 12px（ant-mobile 豁免：antd-mobile 字号体系含
		// 9–11px 档，见 minFontExemptByDir）
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "FontSize" && !fontExempt {
			if v, bad := rawFontSize(call); bad {
				pos := fset.Position(call.Pos())
				issues = append(issues, fmt.Sprintf("%s:%d 字号 %s 低于 12px（%s），文本必须走 internal.FontText",
					pos.Filename, pos.Line, v, exprString(call.Args[0])))
			}
		}
		return true
	})
	return issues
}

// fileNameOK 与 golang.org/x/mod/module 对模块 zip 文件名的字符规则一致：
// ASCII 字母数字、!#$%&()+,-.=@[]^_{}~ 和空格，以及 Unicode 字母。
// 其余字符（例如全角括号、中文逗号）会被模块代理拒绝。
func fileNameOK(r rune) bool {
	if '0' <= r && r <= '9' || 'A' <= r && r <= 'Z' || 'a' <= r && r <= 'z' {
		return true
	}
	return unicode.IsLetter(r) || strings.ContainsRune("!#$%&()+,-.=@[]^_{}~ ", r)
}

// badWindowsNames Windows 保留设备名（COM/LPT 补全到 9）。
var badWindowsNames = []string{
	"CON", "PRN", "AUX", "NUL",
	"COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9",
	"LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9",
}

// skipDirs 本地可再生缓存 / 工具目录，不属于仓库内容（均被 .gitignore 忽略），
// 不参与模块路径检查：例如 .mygopreview 是 MyGo 预览缓存、.workbuddy 是本地
// 代理工作记忆，其中可能含非 ASCII 标点的文件名，会让本检查在本地误报
// （CI 无这些目录不受影响）。
var skipDirs = map[string]bool{
	".git": true, ".mygopreview": true, ".workbuddy": true, ".audit": true,
	".visualcheck": true, ".idea": true, ".vscode": true, ".build": true, ".mygo": true,
}

// checkModulePaths 检查仓库内（除 .git 与本地缓存目录）路径是否满足
// Go 模块 zip 约束。
func checkModulePaths() []string {
	var issues []string
	err := filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			name := info.Name()
			if skipDirs[name] || path == ".git" || strings.HasSuffix(path, string(os.PathSeparator)+".git") {
				return filepath.SkipDir
			}
			return nil
		}
		rel := filepath.ToSlash(path)
		rel = strings.TrimPrefix(rel, "./")
		issues = append(issues, modulePathIssues(rel)...)
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	return issues
}

// modulePathIssues 返回 slash 分隔的相对路径 rel 中第一处违反模块 zip
// 路径规则的说明（最多一条）。与 golang.org/x/mod/module.CheckFilePath 对齐：
// 合法字符见 fileNameOK；段不能以点结尾、不能是全点段，Windows 保留设备名
// （带任意扩展名）同样不允许。文件路径允许以点开头的隐藏文件/目录。
func modulePathIssues(rel string) []string {
	for _, elem := range strings.Split(rel, "/") {
		if elem == "" || elem == "." || elem == ".." || strings.HasSuffix(elem, ".") {
			return []string{fmt.Sprintf("%s: 模块路径段 %q 非法", rel, elem)}
		}
		for _, r := range elem {
			if !fileNameOK(r) {
				return []string{fmt.Sprintf("%s: 文件名含模块 zip 不允许的字符 %q", rel, r)}
			}
		}
		short := elem
		if i := strings.Index(short, "."); i >= 0 {
			short = short[:i]
		}
		for _, w := range badWindowsNames {
			if strings.EqualFold(w, short) {
				return []string{fmt.Sprintf("%s: 路径段 %q 是 Windows 保留名", rel, elem)}
			}
		}
	}
	return nil
}

// goModModuleRe 匹配 go.mod 的 module 指令行。
var goModModuleRe = regexp.MustCompile(`(?m)^\s*module\s+\S+`)

// checkLayout 校验运行位置：必须是 Go 模块根目录（可读且有 module 指令），
// 且所有必需扫描目录都存在。缺失时返回明确错误，避免命令在错误目录里
// 跳过全部目标后「零违规」假绿。
func checkLayout() error {
	mod, err := readGoMod()
	if err != nil {
		return fmt.Errorf("不在 Go 模块根目录运行（无法读取 go.mod：%v）；请在仓库根目录执行 go run ./internal/check", err)
	}
	if !goModModuleRe.Match(mod) {
		return fmt.Errorf("go.mod 缺少 module 指令，无法确认模块根目录")
	}
	for _, dir := range targets {
		info, err := os.Stat(dir)
		if err != nil {
			return fmt.Errorf("缺少必需扫描目录 %s/：%v", dir, err)
		}
		if !info.IsDir() {
			return fmt.Errorf("必需扫描目标 %s 不是目录", dir)
		}
	}
	return nil
}

// readGoMod 读取 go.mod 并去掉可能存在的 UTF-8 BOM（编辑器 / PowerShell
// 写出的带 BOM 文件不应让 module 指令匹配失败）。
func readGoMod() ([]byte, error) {
	b, err := os.ReadFile("go.mod")
	if err != nil {
		return nil, err
	}
	return bytes.TrimPrefix(b, []byte{0xEF, 0xBB, 0xBF}), nil
}

func main() {
	if err := checkLayout(); err != nil {
		fmt.Fprintln(os.Stderr, "check: "+err.Error())
		os.Exit(2)
	}
	var all []string
	for _, dir := range targets {
		dirExempt := exemptByDir[dir]
		err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") ||
				exemptFiles[info.Name()] || (dirExempt != nil && dirExempt[info.Name()]) {
				return nil
			}
			all = append(all, checkFile(path)...)
			return nil
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	}
	all = append(all, checkModulePaths()...)
	all = append(all, checkMygoVersion()...)
	all = append(all, checkGoVersionPin()...)
	if len(all) > 0 {
		fmt.Println("样式铁律违规：")
		for _, s := range all {
			fmt.Println("  " + s)
		}
		os.Exit(1)
	}
	fmt.Println("样式铁律检查通过（ant/ 无裸颜色与裸间距，文案均走 Locale，模块路径合法，MyGo 版本各处一致）")
}

// checkMygoVersion 校验「安装 / 调用 MyGo CLI 的版本」与 go.mod 中锁定的
// github.com/egoist/mygo 版本一致：升级依赖时容易漏改某个 workflow 的
// `cmd/mygo@vX` 或 Makefile 的 MYGO_VERSION，造成本地与 CI 用的工具版本漂移。
// 检查范围是 Makefile 与 .github/workflows/*.yml 中的显式版本片段。
func checkMygoVersion() []string {
	mod, err := readGoMod()
	if err != nil {
		return []string{fmt.Sprintf("无法读取 go.mod：%v（请在仓库根目录运行，才能校验 MyGo 版本一致性）", err)}
	}
	m := regexp.MustCompile(`(?m)^\s*(?:require\s+)?github\.com/egoist/mygo\s+(v\S+)`).FindSubmatch(mod)
	if m == nil {
		return []string{"go.mod 中未找到 github.com/egoist/mygo 依赖版本，无法校验 MyGo 版本一致性"}
	}
	want := string(m[1])
	// 只查「版本片段」：cmd/mygo@vX 与 MYGO_VERSION := vX。
	cliRe := regexp.MustCompile(`cmd/mygo@(v[0-9][0-9A-Za-z.\-]*)`)
	envRe := regexp.MustCompile(`MYGO_VERSION\s*:?=\s*(v[0-9][0-9A-Za-z.\-]*)`)

	files := []string{"Makefile"}
	if wfs, err := filepath.Glob(filepath.Join(".github", "workflows", "*.yml")); err == nil {
		files = append(files, wfs...)
	}
	var out []string
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		for i, line := range strings.Split(string(data), "\n") {
			// v1 旧版归档预览固定用 MyGo v0.11.1 构建（独立 GOBIN=v1bin），
			// 不跟随 v2 主线的依赖版本。
			if strings.Contains(line, "v1bin") {
				continue
			}
			for _, re := range []*regexp.Regexp{cliRe, envRe} {
				for _, mm := range re.FindAllStringSubmatch(line, -1) {
					if mm[1] != want {
						out = append(out, fmt.Sprintf("%s:%d 的 MyGo CLI 版本是 %s，但 go.mod 锁定的是 %s：请同步升级", path, i+1, mm[1], want))
					}
				}
			}
		}
	}
	return out
}

// pinnedGoVersion 是仓库固定的 Go 最低版本下限（与 MyGo 的 go.mod 一致）。
// 禁止因 govulncheck / 标准库漏洞告警抬高 go.mod 或 CI 最低版本（AGENTS.md §3）。
const pinnedGoVersion = "1.27.3"

var (
	goModGoDirectiveRe = regexp.MustCompile(`(?m)^go\s+(\S+)\s*$`)
	ciMatrixGoRe       = regexp.MustCompile(`(?m)^\s*go:\s*\[([^\]]*)\]`)
	ciMatrixCondRe     = regexp.MustCompile(`(?m)^\s*if:\s*matrix\.go\s*==\s*'([^']+)'`)
)

func goVersionAtMost(v, limit string) bool {
	parts := strings.Split(v, ".")
	limitParts := strings.Split(limit, ".")
	for i := 0; i < len(limitParts); i++ {
		p := "0"
		if i < len(parts) {
			p = parts[i]
		}
		a, errA := strconv.Atoi(strings.TrimRight(p, "-rcbeta"))
		b, errB := strconv.Atoi(limitParts[i])
		if errA != nil || errB != nil {
			return false
		}
		if a != b {
			return a < b
		}
	}
	return true
}

// checkGoVersionPin 校验 go.mod 的 go 指令等于 1.27.3，且 ci.yml 的最低版本
// 矩阵与 matrix.go 条件未被抬高。
func checkGoVersionPin() []string {
	var out []string
	mod, err := readGoMod()
	if err != nil {
		return []string{fmt.Sprintf("无法读取 go.mod 校验 Go 版本下限：%v", err)}
	}
	m := goModGoDirectiveRe.FindSubmatch(mod)
	if m == nil {
		out = append(out, "go.mod 缺少 go 版本指令（应固定为 go "+pinnedGoVersion+"）")
	} else if string(m[1]) != pinnedGoVersion {
		out = append(out, fmt.Sprintf("go.mod 的 go 指令是 %s，仓库规定固定为 %s（禁止抬高 Go 最低版本，见 AGENTS.md §3）", m[1], pinnedGoVersion))
	}

	ciPath := filepath.Join(".github", "workflows", "ci.yml")
	ci, err := os.ReadFile(ciPath)
	if err != nil {
		return append(out, fmt.Sprintf("无法读取 %s 校验 Go 最低版本矩阵：%v", ciPath, err))
	}
	for _, line := range strings.Split(string(ci), "\n") {
		if mm := ciMatrixGoRe.FindStringSubmatch(line); mm != nil {
			versions := strings.Fields(strings.ReplaceAll(mm[1], ",", " "))
			if len(versions) == 0 {
				out = append(out, fmt.Sprintf("%s 的 Go 版本矩阵为空，最低版本应固定为 %s", ciPath, pinnedGoVersion))
			}
			for _, v := range versions {
				v = strings.Trim(v, `"'`)
				if v == "stable" || v == "oldstable" {
					continue
				}
				if !goVersionAtMost(v, pinnedGoVersion) {
					out = append(out, fmt.Sprintf("%s 的 Go 矩阵版本 %s 高于固定下限 %s（禁止抬高，见 AGENTS.md §3）", ciPath, v, pinnedGoVersion))
				}
			}
		}
		if mm := ciMatrixCondRe.FindStringSubmatch(line); mm != nil && mm[1] != "stable" && mm[1] != "oldstable" && mm[1] != pinnedGoVersion {
			out = append(out, fmt.Sprintf("%s 的 matrix.go 条件版本是 %s，应与固定下限 %s 一致", ciPath, mm[1], pinnedGoVersion))
		}
	}
	return out
}
