package ant

import (
	"fmt"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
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

// ExportTokens 返回一套 Token 的有序键值。顺序固定（不依赖 map 迭代），便于
// diff 与逐条断言；颜色按 CSS 习惯输出 `#rrggbb`，带透明度时输出 `rgba()`。
// 名字带 Tokens 是为了与同族的 ExportCSS / ThemeName / PresetName 区分动词对象。
//
// 组合式导出：前 13 条是 AntToken 的基础字段，其余为派生层——交互色阶
// （colorXxxHover/Active/Bg/Border，与控件运行时经 palette.go 取的值同源）、
// 度量派生（controlHeight 系、borderRadius 系、fontSizeSM/LG）与填充/文字
// 辅助色，设计师对齐 Figma 时可拿到完整中间层。
func ExportTokens(t *AntToken) []TokenEntry {
	out := []TokenEntry{
		{"colorPrimary", cssColor(t.Primary)},
		{"colorSuccess", cssColor(t.Success)},
		{"colorWarning", cssColor(t.Warning)},
		{"colorError", cssColor(t.Error)},
		{"colorInfo", cssColor(t.Info)},
		{"colorText", cssColor(t.Text)},
		{"colorTextSecondary", cssColor(t.TextSecondary)},
		{"colorBgContainer", cssColor(t.BgContainer)},
		{"colorBgLayout", cssColor(t.BgLayout)},
		{"colorBorder", cssColor(t.Border)},
		{"borderRadius", cssNumber(t.Radius)},
		{"fontSize", cssNumber(t.FontSize)},
		{"spacing", cssNumber(t.Spacing)},
	}

	// —— 派生层：与控件同一套派生函数（palette.go / internal），保证
	// 导出值与运行时渲染严格一致（WithFollowSystem 叠加的桌面偏好除外：
	// 导出不读取桌面偏好，运行时渲染会）——
	th := t.toTheme()
	for _, sem := range []struct {
		name  string
		color s.Color
	}{
		{"Primary", t.Primary},
		{"Success", t.Success},
		{"Warning", t.Warning},
		{"Error", t.Error},
		{"Info", t.Info},
	} {
		out = append(out,
			TokenEntry{"color" + sem.name + "Hover", cssColor(HoverColor(th, sem.color))},
			TokenEntry{"color" + sem.name + "Active", cssColor(ActiveColor(th, sem.color))},
			TokenEntry{"color" + sem.name + "Bg", cssColor(BgColor(th, sem.color))},
			TokenEntry{"color" + sem.name + "BgHover", cssColor(BgHoverColor(th, sem.color))},
			TokenEntry{"color" + sem.name + "Border", cssColor(BorderColor(th, sem.color))},
		)
	}

	out = append(out,
		TokenEntry{"controlHeightSM", cssNumber(internal.ControlHeight(th, internal.SizeSmall))},
		TokenEntry{"controlHeight", cssNumber(internal.ControlHeight(th, internal.SizeMiddle))},
		TokenEntry{"controlHeightLG", cssNumber(internal.ControlHeight(th, internal.SizeLarge))},
		TokenEntry{"borderRadiusSM", cssNumber(internal.ControlRadius(th, internal.SizeSmall))},
		TokenEntry{"borderRadiusLG", cssNumber(internal.ControlRadius(th, internal.SizeLarge))},
		TokenEntry{"fontSizeSM", cssNumber(internal.Rem(th, 0.86))},
		TokenEntry{"fontSizeLG", cssNumber(internal.Rem(th, 1.15))},
		TokenEntry{"colorTextTertiary", cssColor(internal.TextTertiary(th))},
		TokenEntry{"colorTextQuaternary", cssColor(internal.TextQuaternary(th))},
		TokenEntry{"colorFillSecondary", cssColor(internal.FillSecondary(th))},
		TokenEntry{"colorFillTertiary", cssColor(internal.FillTertiary(th))},
		TokenEntry{"colorSplit", cssColor(internal.SplitColor(th))},
	)
	return out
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
	for _, e := range ExportTokens(t) {
		fmt.Fprintf(&b, "  %s: %s;\n", cssVarName(e.Name), e.Value)
	}
	b.WriteString("}\n")
	return b.String()
}

// CSSVarName 把 antd 的 camelCase token 名转成 CSS 自定义属性名：
// colorPrimary → --ant-color-primary。
func cssVarName(name string) string {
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
// rgba(r, g, b, a)（alpha 保留两位小数，与 antd 的写法一致）。
func cssColor(c s.Color) string {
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
func cssNumber(v float32) string {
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

// PresetName 返回主题预设名（明暗-密度），例如 "light-standard" / "dark-compact"。
// 与颜色预设枚举 Preset（PresetBlue …）无关；颜色预设的取值用 PresetColor。
func PresetName(t *AntToken) string {
	return ThemeName(t) + "-" + DensityName(t.Density)
}
