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
		{"h/2+4", ""},   // 纯变量派生 + 字面量：现行规则放行
		{"2*width", ""}, // 纯变量派生子表达式（规则只拦调用/字面量混合）
		{"width*2", ""},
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
