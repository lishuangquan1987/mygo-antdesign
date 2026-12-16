package ant_test

import (
	"strings"
	"testing"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestExportMatchesPreset 导出的每个 token 都必须与预设字段逐条一致
// （导出只是另一种表示，不允许出现另一套数值）。
func TestExportMatchesPreset(t *testing.T) {
	cases := []struct {
		name string
		tok  *ant.AntToken
		want map[string]string
	}{
		{
			name: "light-standard",
			tok:  ant.Light(),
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
				// 派生层：交互色阶来自官方色板，度量来自 internal 派生函数，
				// 与控件运行时取值严格同源。
				"colorPrimaryHover":  "#4096ff",
				"colorPrimaryBg":     "#e6f4ff",
				"colorSuccessBorder": "#b7eb8f",
				"controlHeight":      "32",
				"controlHeightSM":    "24",
				"fontSizeLG":         "16",
				"borderRadiusLG":     "8",
			},
		},
		{
			name: "dark-standard",
			tok:  ant.Dark(),
			want: map[string]string{
				"colorPrimary":     "#1668dc",
				"colorText":        "rgba(255, 255, 255, 0.85)",
				"colorBgContainer": "#141414",
				"colorBorder":      "#424242",
				"borderRadius":     "6",
			},
		},
		{
			name: "light-compact",
			tok:  ant.Light(ant.WithDensity(ant.Compact)),
			want: map[string]string{
				"borderRadius": "4",
				"fontSize":     "13",
				"spacing":      "3",
			},
		},
	}
	for _, c := range cases {
		got := map[string]string{}
		for _, e := range ant.ExportTokens(c.tok) {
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
	cases := map[string]*ant.AntToken{
		"light-standard": ant.Light(),
		"dark-standard":  ant.Dark(),
		"light-compact":  ant.Light(ant.WithDensity(ant.Compact)),
		"dark-compact":   ant.Dark(ant.WithDensity(ant.Compact)),
	}
	for want, tok := range cases {
		if got := ant.PresetName(tok); got != want {
			t.Errorf("PresetName = %q, want %q", got, want)
		}
	}
}

// TestExportCSS 生成 CSS Variables 规则：变量名 kebab-case，数值可直接粘贴。
func TestExportCSS(t *testing.T) {
	css := ant.ExportCSS(":root, .ant-light-standard", ant.Light())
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
	if strings.Count(css, "\n") != len(ant.ExportTokens(ant.Light()))+2 {
		t.Errorf("CSS 行数应为 token 数 + 2，实际：\n%s", css)
	}
}

func TestExportCSSVarNames(t *testing.T) {
	css := ant.ExportCSS(":root", ant.Light())
	for _, want := range []string{
		"--ant-color-primary: #1677ff;",
		"--ant-color-bg-container: #ffffff;",
		"--ant-border-radius: 6;",
		"--ant-spacing: 4;",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("ExportCSS 输出应包含 %q，实际：\n%s", want, css)
		}
	}
}

func TestExportCSSColorAlpha(t *testing.T) {
	light := ant.ExportTokens(ant.Light())
	if light[9].Name != "colorBorder" || light[9].Value != "#d9d9d9" {
		t.Errorf("不透明色应输出 #rrggbb，实际 %s=%s", light[9].Name, light[9].Value)
	}
	dark := ant.ExportTokens(ant.Dark())
	if dark[5].Name != "colorText" || dark[5].Value != "rgba(255, 255, 255, 0.85)" {
		t.Errorf("带透明度应输出 rgba()，实际 %s=%s", dark[5].Name, dark[5].Value)
	}
}
