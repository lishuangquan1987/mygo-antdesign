package theme

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

// TokenEntry 是一条可导出的 design token。Name 对齐 antd v5 的 token 名
// （colorPrimary、borderRadius…），Value 是 CSS 里可直接使用的字面量。
//
// 导出的用途是设计协作：设计师在 Figma / 前端在 CSS 里拿到与 Gallery
// 完全一致的数值，而不必从 Go 代码里抄。（见 docs/design/04-theme-system.md）
type TokenEntry struct {
	Name  string
	Value string
}

// Export 返回一套 Token 的有序键值。顺序固定（不依赖 map 迭代），便于
// diff 与逐条断言；颜色按 CSS 习惯输出 `#rrggbb`，带透明度时输出 `rgba()`。
func Export(t *AntToken) []TokenEntry {
	return []TokenEntry{
		{"colorPrimary", CSSColor(t.Primary)},
		{"colorSuccess", CSSColor(t.Success)},
		{"colorWarning", CSSColor(t.Warning)},
		{"colorError", CSSColor(t.Error)},
		{"colorInfo", CSSColor(t.Info)},
		{"colorText", CSSColor(t.Text)},
		{"colorTextSecondary", CSSColor(t.TextSecondary)},
		{"colorBgContainer", CSSColor(t.BgContainer)},
		{"colorBgLayout", CSSColor(t.BgLayout)},
		{"colorBorder", CSSColor(t.Border)},
		{"borderRadius", CSSNumber(t.Radius)},
		{"fontSize", CSSNumber(t.FontSize)},
		{"spacing", CSSNumber(t.Spacing)},
	}
}

// ExportCSS 把一套 Token 渲染为一条 CSS Variables 规则，例如
//
//	:root { --ant-color-primary: #1677ff; ... }
//
// selector 由调用方决定（`:root`、`.ant-dark` 或 `[data-theme="dark"]`）。
func ExportCSS(selector string, t *AntToken) string {
	var b strings.Builder
	b.WriteString(selector)
	b.WriteString(" {\n")
	for _, e := range Export(t) {
		fmt.Fprintf(&b, "  %s: %s;\n", CSSVarName(e.Name), e.Value)
	}
	b.WriteString("}\n")
	return b.String()
}

// CSSVarName 把 antd 的 camelCase token 名转成 CSS 自定义属性名：
// colorPrimary → --ant-color-primary。
func CSSVarName(name string) string {
	var b strings.Builder
	b.WriteString("--ant-")
	for i, r := range name {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				b.WriteByte('-')
			}
			b.WriteRune(r - 'A' + 'a')
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// CSSColor 把 ui.Color 输出为 CSS 字面量：不透明用 #rrggbb，带透明度用
// rgba(r, g, b, a)（alpha 保留三位小数，与 antd 的写法一致）。
func CSSColor(c ui.Color) string {
	if c.A == 255 {
		return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
	}
	// 两位小数足以复刻 antd 的写法（0.88 / 0.65 / 0.15），且与 antd token
	// 文档里的数值完全一致。
	a := strconv.FormatFloat(float64(c.A)/255, 'f', 2, 64)
	a = strings.TrimRight(strings.TrimRight(a, "0"), ".")
	if a == "" {
		a = "0"
	}
	return fmt.Sprintf("rgba(%d, %d, %d, %s)", c.R, c.G, c.B, a)
}

// CSSNumber 输出不带多余小数与单位的数值（`6`、`13.5`）。
func CSSNumber(v float32) string {
	return strconv.FormatFloat(float64(v), 'f', -1, 32)
}

// DensityName 返回密度的导出名：标准密度在 antd 里没有对应 token，导出时用
// "standard" 而不是 Go 内部值 "comfortable"，避免与 antd 的
// "compact" 不成对。
func DensityName(d Density) string {
	if d == Compact {
		return "compact"
	}
	return "standard"
}

// ThemeName 返回 "light" / "dark"。
func ThemeName(t *AntToken) string {
	if t.isDark {
		return "dark"
	}
	return "light"
}

// PresetName 返回预设名，例如 "light-standard" / "dark-compact"。
func PresetName(t *AntToken) string {
	return ThemeName(t) + "-" + DensityName(t.Density)
}
