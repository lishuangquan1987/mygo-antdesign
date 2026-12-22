package main

import (
	"go/ast"
	"go/parser"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func parseTestExpr(t *testing.T, src string) ast.Expr {
	t.Helper()
	expr, err := parser.ParseExpr(src)
	if err != nil {
		t.Fatalf("解析表达式 %q: %v", src, err)
	}
	return expr
}

func parseTestCall(t *testing.T, src string) *ast.CallExpr {
	t.Helper()
	call, ok := parseTestExpr(t, src).(*ast.CallExpr)
	if !ok {
		t.Fatalf("%q 不是调用表达式", src)
	}
	return call
}

func TestSpacingLiteral(t *testing.T) {
	tests := []struct {
		expr string
		want string // 空串表示应放行（nil）
	}{
		{"8", "8"},
		{"-8", "8"},
		{"0", "0"},
		{"t.Space(2)", ""},
		{"t.Space(2)+4", "4"},
		{"4+t.Space(2)", "4"},
		{"t.Space(2)*3", "3"},
		{"2+4", "2"},
		{"2*4", "2"},
		{"h/2", ""},     // 变量除以 2：圆形半径的几何派生
		{"h/2+4", "4"},  // 变量派生旁边的裸 +4 仍是裸像素
		{"2*width", ""}, // 乘法缩放：倍数不是像素
		{"width*2", ""},
		{"font17*6.8+12", "12"}, // em 换算旁的裸 12px 内边距
		{"h+4", "4"},
		{"h-4", "4"},
		{"4+h", "4"},
		{"h+1", ""}, // ±1 微调：视觉基准
		{"h-1", ""},
		{"h+0.5", ""}, // 半像素对齐：视觉基准
		{"h-0.5", ""},
		{"t.Rem(0.5)", ""},
	}
	for _, tt := range tests {
		t.Run(tt.expr, func(t *testing.T) {
			lit := spacingLiteral(parseTestExpr(t, tt.expr))
			got := ""
			if lit != nil {
				got = lit.Value
			}
			if got != tt.want {
				t.Errorf("spacingLiteral(%s) = %q, want %q", tt.expr, got, tt.want)
			}
		})
	}
}

func TestIsRawSpacing(t *testing.T) {
	tests := []struct {
		call string
		want bool
	}{
		{"s.Padding(8)", true},
		{"s.Padding(0)", false},
		{"s.Padding(t.Space(2))", false},
		{"s.Padding(t.Space(2) + 4)", true},
		{"s.Padding(2 + 4)", true},
		{"s.Padding(-8)", true},
		{"s.Padding(x * 2)", false}, // 变量派生（非调用/字面量混合），按现行规则放行
		{"s.PaddingTop(8)", true},
		{"s.MarginLeft(8)", true},
		{"s.Radius(100)", false}, // 胶囊视觉基准
		{"s.Radius(1000)", false},
		{"s.Radius(12)", true},
		{"s.Radius(h / 2)", false}, // 圆形几何派生
		{"s.Width(1)", false},      // 1px 描边基准
		{"s.Height(1)", false},
		{"s.Width(2)", true},
	}
	for _, tt := range tests {
		t.Run(tt.call, func(t *testing.T) {
			if got := isRawSpacing(parseTestCall(t, tt.call)); got != tt.want {
				t.Errorf("isRawSpacing(%s) = %v, want %v", tt.call, got, tt.want)
			}
		})
	}
}

func TestCheckFileReportsNewRuleViolations(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sample.go")
	src := `package sample

func f() {
	s.Hex("#fff")
	s.RGB(0, 0, 0)
	s.PaddingTop(8)
	s.Radius(12)
	s.FontSize(10)
	_ = "中文文案"
	_ = '中'
	_ = "…"
	_ = '…'
	s.Padding(0)
	s.Width(1)
	s.Padding(t.Space(2))
}
`
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	got := checkFile(path)
	if len(got) != 7 {
		t.Fatalf("应有 7 条违规，实际 %d:\n%s", len(got), strings.Join(got, "\n"))
	}
	joined := strings.Join(got, "\n")
	for _, want := range []string{
		"裸颜色 s.Hex", "裸颜色 s.RGB", "裸间距 PaddingTop",
		"裸间距 Radius", "字号 10 低于 12px", `非 ASCII 字符串字面量 "中文文案"`,
		`非 ASCII 字符串字面量 "中"`,
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("违规输出中缺少 %q:\n%s", want, joined)
		}
	}
	// 第 11–15 行分别是 "…"、'…'、Padding(0)、Width(1)、Padding(t.Space(2))。
	for _, line := range []string{"11", "12", "13", "14", "15"} {
		if strings.Contains(joined, "sample.go:"+line+" ") {
			t.Errorf("不应把合规写法（第 %s 行）判成违规:\n%s", line, joined)
		}
	}
}

func TestFileNameOKMatchesModuleZipRules(t *testing.T) {
	allowed := []rune{'a', 'Z', '5', ' ', '!', '#', '中', 'é', 'Ω'}
	for _, r := range allowed {
		if !fileNameOK(r) {
			t.Errorf("fileNameOK(%q) 应为 true（与 x/mod fileNameOK 的 Unicode 字母规则一致）", r)
		}
	}
	disallowed := []rune{'（', '）', '，', '。', '→', '•', '\n', '\t', '*', '"', ':', '/', '\\', '|', '<', '>', '?', '`'}
	for _, r := range disallowed {
		if fileNameOK(r) {
			t.Errorf("fileNameOK(%q) 应为 false", r)
		}
	}
}

func TestModulePathIssues(t *testing.T) {
	tests := []struct {
		rel     string
		wantBad bool
	}{
		{"controls/按钮.md", false}, // Unicode 字母在模块 zip 中合法
		{"docs/README.md", false},
		{".gitignore", false}, // 隐藏文件（前导点）合法
		{"controls/按钮（新）.md", true},
		{"docs/name./x.go", true},
		{"CON.txt", true},
		{"sub/aux.png", true},
		{"sub/COM1.tar.gz", true},
		{"sub/COM0.txt", false},
		{"dir/...", true},
		{"dir/a b.txt", false},
		{"dir/a* b.txt", true},
		{"dir/NUL", true},
	}
	for _, tt := range tests {
		t.Run(tt.rel, func(t *testing.T) {
			got := modulePathIssues(tt.rel)
			if (len(got) > 0) != tt.wantBad {
				t.Errorf("modulePathIssues(%q) = %v, wantBad %v", tt.rel, got, tt.wantBad)
			}
		})
	}
}

func TestCheckModulePathsSkipsLocalToolDirs(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	for _, p := range []string{
		".mygopreview/中文（预览）.png",
		".workbuddy/说明（草稿）.md",
		".audit/截图（旧）.png",
		".visualcheck/核对（图）.png",
		"正常/控件.go",
		"bad/全角（括号）.txt",
	} {
		full := filepath.Join(dir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got := checkModulePaths()
	if len(got) != 1 || !strings.Contains(got[0], "全角（括号）.txt") {
		t.Errorf("只应报告 bad 文件，实际: %v", got)
	}
}

func TestSpacingLiteralUnwrapsCallsAndConversions(t *testing.T) {
	tests := []struct {
		expr string
		want string
	}{
		{"float32(8)", "8"},
		{"int(8)", "8"},
		{"someCall(8)", "8"},
		{"someCall(0, 8)", "8"},
		{"someCall(0)", "0"},
		{"float32(8) + t.Space(2)", "8"},
		{"someCall(8) * t.Space(2)", "8"},
		{"someCall(t.Space(2), 8)", "8"},
		{"(8)", "8"},
		{"-someCall(8)", "8"},
		{"float32(t.Space(2))", ""},  // 仅包装主题度量，不产生裸数字
		{"someCall(t.Space(2))", ""}, // 仅包装主题度量，不产生裸数字
		{"t.Space(2)", ""},
		{"t.Rem(0.5)", ""},
		{"internal.Rem(t, 1.5)", ""},
		{"internal.ControlHeight(t, Large)", ""},
		{"s.Percent(75)", ""}, // 百分比不是主题间距字面量
		{"s.Offset(-1)", "1"}, // Offset 是裸 DIP：解包取数值（基准由 isRawSpacing 按值豁免）
		{"s.Offset(8)", "8"},
		{"s.Offset(t.Space(1))", ""},
		{"internal.CircleRadius(8)", "8"}, // size/2 的几何派生，参数仍是裸像素
		{"internal.CircleRadius(h)", ""},
		{"h/2", ""},
		{"h/2+4", "4"},
	}
	for _, tt := range tests {
		t.Run(tt.expr, func(t *testing.T) {
			lit := spacingLiteral(parseTestExpr(t, tt.expr))
			got := ""
			if lit != nil {
				got = lit.Value
			}
			if got != tt.want {
				t.Errorf("spacingLiteral(%s) = %q, want %q", tt.expr, got, tt.want)
			}
		})
	}
}

func TestIsRawSpacingUnwrapsCallsAndConversions(t *testing.T) {
	tests := []struct {
		call string
		want bool
	}{
		{"s.Padding(float32(8))", true},
		{"s.Padding(int(8))", true},
		{"s.Padding(someCall(8))", true},
		{"s.Width(someCall(8))", true},
		{"s.Padding(someCall(0, 8))", true},
		{"s.Padding(float32(0))", false},
		{"s.Width(float32(1))", false},
		{"s.Padding(s.Percent(75))", false},
		{"s.Bottom(s.Offset(-1))", false},
		{"s.Top(s.Offset(8))", true},
		{"s.Top(s.Offset(t.Space(1)))", false},
		{"s.Radius(internal.CircleRadius(8))", true},
		{"s.Radius(internal.CircleRadius(h))", false},
		{"s.Width(font17*6.8+12)", true},
		{"s.Padding(h+4)", true},
		{"s.Padding(h-1)", false},
		{"s.Height(h+0.5)", false},
		{"s.Padding(internal.Rem(t, 1.5))", false},
		{"s.Padding(float32(t.Space(2)))", false},
		{"s.Padding(someCall(t.Space(2)))", false},
		{"s.Height(internal.ControlHeight(t, size))", false},
		{"s.Radius(float32(100))", false}, // 胶囊视觉基准按值豁免
		{"s.Radius(float32(12))", true},
	}
	for _, tt := range tests {
		t.Run(tt.call, func(t *testing.T) {
			if got := isRawSpacing(parseTestCall(t, tt.call)); got != tt.want {
				t.Errorf("isRawSpacing(%s) = %v, want %v", tt.call, got, tt.want)
			}
		})
	}
}

func TestRawFontSizeUnwrapsCallsAndArithmetic(t *testing.T) {
	tests := []struct {
		call string
		want string
		bad  bool
	}{
		{"s.FontSize(10)", "10", true},
		{"s.FontSize(12)", "", false},
		{"s.FontSize(12-4)", "8", true},
		{"s.FontSize(10 + 1)", "11", true},
		{"s.FontSize(0.5 * 20)", "10", true},
		{"s.FontSize(8 * 2)", "", false},
		{"s.FontSize((10))", "10", true},
		{"s.FontSize(float32(10))", "10", true},
		{"s.FontSize(int(12 - 4))", "8", true},
		{"s.FontSize(someCall(8))", "8", true},
		{"s.FontSize(someCall(14))", "", false},
		{"s.FontSize(internal.Rem(t, 0.86))", "0.86", true},
		{"s.FontSize(t.Rem(0.86))", "0.86", true},
		{"s.FontSize(internal.Rem(t, 0.9+0.05))", "0.95", true},
		{"s.FontSize(internal.Rem(t, 0.5 * 2))", "", false},
		{"s.FontSize(internal.Rem(t, 1.14))", "", false},
		{"s.FontSize(internal.FontText(t, 0.86))", "", false},
		{"s.FontSize(internal.ControlFont(t, size))", "", false},
		{"s.FontSize(-2)", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.call, func(t *testing.T) {
			got, bad := rawFontSize(parseTestCall(t, tt.call))
			if bad != tt.bad || (bad && got != tt.want) {
				t.Errorf("rawFontSize(%s) = (%q, %v), want (%q, %v)", tt.call, got, bad, tt.want, tt.bad)
			}
		})
	}
}

func TestCheckFileScansTopLevelAndFunctionLiterals(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sample.go")
	src := `package sample

var topRaw = s.Hex("#fff")
var topPad = s.Padding(float32(8))
var topFont = s.FontSize(12 - 4)
var fn = func() {
	s.PaddingTop(someCall(8))
	s.Margin(t.Space(1), 0)
	_ = "中文文案"
}

var okNested = someCall(s.Padding(t.Space(2)))
var okPercent = s.Width(s.Percent(75))
var okOffset = s.Bottom(s.Offset(-1))
var badOffset = s.Top(s.Offset(8))
var badSum = s.Width(font17*6.8+12)
`
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	got := checkFile(path)
	if len(got) != 7 {
		t.Fatalf("应报告 7 条违规（包级 var 5 + 函数字面量 2），实际 %d:\n%s", len(got), strings.Join(got, "\n"))
	}
	joined := strings.Join(got, "\n")
	for _, want := range []string{
		"sample.go:3 裸颜色", "sample.go:4 裸间距 Padding", "sample.go:5 字号 8 低于 12px",
		"sample.go:7 裸间距 PaddingTop", "sample.go:9 非 ASCII 字符串字面量",
		"sample.go:15 裸间距 Top", "sample.go:16 裸间距 Width",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("违规输出中缺少 %q:\n%s", want, joined)
		}
	}
	for _, line := range []string{"8", "12", "13", "14"} {
		if strings.Contains(joined, "sample.go:"+line+" ") {
			t.Errorf("合规写法（第 %s 行）不应判违规:\n%s", line, joined)
		}
	}
}

func TestCheckFileScansNestedCallArgumentsAndFuncLiterals(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sample.go")
	src := `package sample

var _ = someCall(s.Hex("#fff"), func() {
	s.Padding(someCall(8))
	s.FontSize(someCall(8))
	s.FontSize(internal.FontText(t, 0.86))
})
`
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	got := checkFile(path)
	if len(got) != 3 {
		t.Fatalf("应报告 3 条违规（嵌套裸颜色 + 函数字面量内裸间距/字号），实际 %d:\n%s", len(got), strings.Join(got, "\n"))
	}
	joined := strings.Join(got, "\n")
	for _, want := range []string{"sample.go:3 裸颜色", "sample.go:4 裸间距 Padding", "sample.go:5 字号 8 低于 12px"} {
		if !strings.Contains(joined, want) {
			t.Errorf("违规输出中缺少 %q:\n%s", want, joined)
		}
	}
	if strings.Contains(joined, "sample.go:6 ") {
		t.Errorf("internal.FontText 合规字号不应判违规:\n%s", joined)
	}
}

func TestCheckLayoutRejectsOutsideModuleAndMissingTargets(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if err := checkLayout(); err == nil || !strings.Contains(err.Error(), "go.mod") {
		t.Errorf("不在模块根目录时应明确提示 go.mod，实际: %v", err)
	}
	// 带 UTF-8 BOM 的 go.mod 也应能识别 module 指令（PowerShell 等编辑器会写 BOM）。
	if err := os.WriteFile("go.mod", []byte("\xef\xbb\xbfmodule example.com/checkprobe\n\ngo 1.27.5\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkLayout(); err == nil || !strings.Contains(err.Error(), "ant") {
		t.Errorf("缺少 ant/ 目录时应明确报错，实际: %v", err)
	}
	if err := os.MkdirAll("ant", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := checkLayout(); err == nil || !strings.Contains(err.Error(), "ant-mobile") {
		t.Errorf("缺少 ant-mobile/ 目录时应明确报错，实际: %v", err)
	}
	if err := os.MkdirAll("ant-mobile", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := checkLayout(); err != nil {
		t.Errorf("模块根目录且目标目录齐全时不应报错，实际: %v", err)
	}
	if err := os.RemoveAll("ant-mobile"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("ant-mobile", []byte("not a dir"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkLayout(); err == nil || !strings.Contains(err.Error(), "不是目录") {
		t.Errorf("目标路径不是目录时应明确报错，实际: %v", err)
	}
}

func TestCheckMygoVersionFailsWithoutModuleInfo(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if got := checkMygoVersion(); len(got) != 1 || !strings.Contains(got[0], "go.mod") {
		t.Errorf("缺少 go.mod 时应报告问题而不是静默通过，实际: %v", got)
	}
	if err := os.WriteFile("go.mod", []byte("module example.com/x\n\ngo 1.27.5\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := checkMygoVersion(); len(got) != 1 || !strings.Contains(got[0], "mygo") {
		t.Errorf("go.mod 缺少 MyGo 依赖版本时应报告问题，实际: %v", got)
	}
}
