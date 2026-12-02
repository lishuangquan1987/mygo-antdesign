package theme_test

import (
	"strings"
	"testing"

	"github.com/lishuangquan1987/mygo-antdesign/internal/theme"
)

// TestExportMatchesPreset 导出的每个 token 都必须与预设字段逐条一致
// （导出只是另一种表示，不允许出现另一套数值）。
func TestExportMatchesPreset(t *testing.T) {
	cases := []struct {
		name string
		tok  *theme.AntToken
		want map[string]string
	}{
		{
			name: "light-standard",
			tok:  theme.Light(),
			want: map[string]string{
				"colorPrimary":       "#1677ff",
				"colorSuccess":       "#52c41a",
				"colorWarning":       "#faad14",
				"colorError":         "#ff4d4f",
				"colorText":          "rgba(0, 0, 0, 0.88)",
				"colorTextSecondary": "rgba(0, 0, 0, 0.65)",
				"colorBgContainer":   "#ffffff",
				"colorBgLayout":      "#f5f5f5",
				"colorBorder":        "#d9d9d9",
				"borderRadius":       "6",
				"fontSize":           "14",
				"spacing":            "4",
			},
		},
		{
			name: "dark-standard",
			tok:  theme.Dark(),
			want: map[string]string{
				"colorPrimary":     "#1668dc",
				"colorText":        "rgba(255, 255, 255, 0.85)",
				"colorBgContainer": "#141414",
				"colorBorder":      "rgba(255, 255, 255, 0.15)",
				"borderRadius":     "6",
			},
		},
		{
			name: "light-compact",
			tok:  theme.Light(theme.WithDensity(theme.Compact)),
			want: map[string]string{
				"borderRadius": "4",
				"fontSize":     "13",
				"spacing":      "3",
			},
		},
	}
	for _, c := range cases {
		got := map[string]string{}
		for _, e := range theme.Export(c.tok) {
			got[e.Name] = e.Value
		}
		for k, want := range c.want {
			if got[k] != want {
				t.Errorf("%s: %s = %q, want %q", c.name, k, got[k], want)
			}
		}
	}
}

// TestPresetName 预设名用于文件名与 CSS 类名，需稳定。
func TestPresetName(t *testing.T) {
	cases := map[string]*theme.AntToken{
		"light-standard": theme.Light(),
		"dark-standard":  theme.Dark(),
		"light-compact":  theme.Light(theme.WithDensity(theme.Compact)),
		"dark-compact":   theme.Dark(theme.WithDensity(theme.Compact)),
	}
	for want, tok := range cases {
		if got := theme.PresetName(tok); got != want {
			t.Errorf("PresetName = %q, want %q", got, want)
		}
	}
}

// TestExportCSS 生成 CSS Variables 规则：变量名 kebab-case，数值可直接粘贴。
func TestExportCSS(t *testing.T) {
	css := theme.ExportCSS(":root, .ant-light-standard", theme.Light())
	for _, want := range []string{
		":root, .ant-light-standard {",
		"--ant-color-primary: #1677ff;",
		"--ant-color-text: rgba(0, 0, 0, 0.88);",
		"--ant-color-bg-container: #ffffff;",
		"--ant-border-radius: 6;",
		"--ant-font-size: 14;",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("CSS 缺少 %q\n%s", want, css)
		}
	}
	// 选择器行 + 每条 token 一行 + 收尾的右花括号。
	if strings.Count(css, "\n") != len(theme.Export(theme.Light()))+2 {
		t.Errorf("CSS 行数应为 token 数 + 2，实际：\n%s", css)
	}
}

func TestCSSVarName(t *testing.T) {
	cases := map[string]string{
		"colorPrimary":     "--ant-color-primary",
		"colorBgContainer": "--ant-color-bg-container",
		"borderRadius":     "--ant-border-radius",
		"spacing":          "--ant-spacing",
	}
	for in, want := range cases {
		if got := theme.CSSVarName(in); got != want {
			t.Errorf("CSSVarName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCSSColorAlpha(t *testing.T) {
	if got := theme.CSSColor(theme.Light().Border); got != "#d9d9d9" {
		t.Errorf("不透明色应输出 #rrggbb，实际 %q", got)
	}
	if got := theme.CSSColor(theme.Dark().Border); got != "rgba(255, 255, 255, 0.15)" {
		t.Errorf("带透明度应输出 rgba()，实际 %q", got)
	}
}
