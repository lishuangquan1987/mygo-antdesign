package ant

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// 本文件集中管理控件在各交互状态下的颜色映射（hover / pressed / disabled / selected），
// 全部取值来自主题或 palette.go 的官方色板，禁止硬编码（AGENTS.md 2.1）。
// SelectionBg 在 palette.go，中性填充 / 禁用色在 internal/style.go。
//
// buttonPalette 是一种按钮形态在各交互状态下的颜色组合。
type buttonPalette struct {
	Bg, BgHover, BgPressed             s.Color
	Fg, FgHover, FgPressed             s.Color
	Border, BorderHover, BorderPressed s.Color
	// Shadow is antd 6.7.2 Button's 0 2px 0 0 box-shadow (variant.js
	// `boxShadow: varRef('shadow')`, token.js defaultShadow / primaryShadow /
	// dangerShadow / preset shadowColorTokens). Zero (A == 0) means none, as
	// for filled / text / link / ghost and the disabled state.
	Shadow      s.Color
	BorderWidth float32
	Dashed      bool
}

// buttonBaseColor 解析 antd color 属性：default 无主色（hasBase=false），
// primary / danger 取主题语义色，预设色取当前主题色板的基色。
func buttonBaseColor(t *ui.Theme, color string) (base s.Color, hasBase bool) {
	switch color {
	case "primary":
		return t.Accent, true
	case "danger":
		return t.Danger, true
	case "purple":
		return PresetColor(t, PresetPurple), true
	case "geekblue":
		return PresetColor(t, PresetGeekblue), true
	case "cyan":
		return PresetColor(t, PresetCyan), true
	case "magenta":
		return PresetColor(t, PresetMagenta), true
	}
	return s.Color{}, false
}

// isUnBorderedVariant 文字 / 链接变体（antd isUnBorderedButtonVariant）：
// 不插汉字空格、不做幽灵按钮、不画点击波纹。
func isUnBorderedVariant(variant string) bool { return variant == "text" || variant == "link" }

// buttonPalette2 返回 antd 6.7.2 Button 的 color × variant 组合色板
// （components/button/style/variant.js）：
//
//   - solid：底色 = 色板基色，hover / active 取色板 5 / 7；默认色的实底是
//     colorBgSolid（黑 / 暗色白），文字 colorTextLightSolid；
//   - outlined / dashed：描边与文字同取色板三态，底色恒为容器色
//     （默认色 hover 时描边与文字变主色 hover 阶）；
//   - filled：浅底三级（Bg → BgHover → Border），文字恒为基色；
//   - text / link：透明底；彩色文字按钮 hover 出浅底，链接取 colorLink 三态。
//
// ghost 为 true 时（antd 把 solid 转为 outlined）底色恒透明：默认色用
// 容器色作文字与描边（用于深色 / 花色背景），彩色沿用 outlined 的三态。
func buttonPalette2(t *ui.Theme, variant, color string, ghost bool) buttonPalette {
	if ghost && variant == "solid" {
		variant = "outlined"
	}
	p := buttonPalette{}
	base, hasBase := buttonBaseColor(t, color)
	if hasBase && ghost {
		// 彩色幽灵：outlined 规则，底色透明。
		p = buttonPalette2(t, "outlined", color, false)
		p.Bg, p.BgHover, p.BgPressed = s.Transparent, s.Transparent, s.Transparent
		p.Shadow = s.Color{} // antd ghost: box-shadow none
		return p
	}
	if ghost {
		// 默认色幽灵：白字白描边（defaultGhostColor = colorBgContainer）。
		p.Bg, p.BgHover, p.BgPressed = s.Transparent, s.Transparent, s.Transparent
		p.Fg, p.FgHover, p.FgPressed = t.Surface, t.Surface, t.Surface
		p.Border, p.BorderHover, p.BorderPressed = t.Surface, t.Surface, t.Surface
		p.BorderWidth = 1
		p.Dashed = variant == "dashed"
		return p
	}

	switch variant {
	case "solid":
		if !hasBase {
			// 默认色实底：colorBgSolid 三态，文字按底色亮度取白 / 黑。
			p.Bg, p.BgHover, p.BgPressed = internal.BgSolid(t), internal.BgSolidHover(t), internal.BgSolidActive(t)
			p.Fg, p.FgHover, p.FgPressed = internal.SolidText(t), internal.SolidText(t), internal.SolidText(t)
			p.Shadow = defaultOutlineShadow(t) // defaultShadow: colorTmpOutline
		} else {
			p.Bg, p.BgHover, p.BgPressed = base, HoverColor(t, base), ActiveColor(t, base)
			// 彩色实底上的文字恒为 colorTextLightSolid（#fff）。
			p.Fg, p.FgHover, p.FgPressed = white, white, white
			p.Shadow = buttonOutlineShadow(t, color)
		}
		p.BorderWidth = 1
		p.Border, p.BorderHover, p.BorderPressed = p.Bg, p.BgHover, p.BgPressed

	case "filled":
		if !hasBase {
			p.Bg, p.BgHover, p.BgPressed = internal.FillTertiary(t), internal.FillSecondary(t), internal.Fill(t)
			p.Fg, p.FgHover, p.FgPressed = t.Text, t.Text, t.Text
		} else {
			p.Bg, p.BgHover, p.BgPressed = BgColor(t, base), BgHoverColor(t, base), BorderColor(t, base)
			if color == "danger" {
				p.BgHover = errorBgFilledHover(t, base)
			}
			p.Fg, p.FgHover, p.FgPressed = base, base, base
		}
		p.BorderWidth = 0

	case "text":
		if !hasBase {
			// 默认文字按钮：悬浮 colorFillTertiary、按下 colorFill，文字不变。
			p.Bg, p.BgHover, p.BgPressed = s.Transparent, internal.FillTertiary(t), internal.Fill(t)
			p.Fg, p.FgHover, p.FgPressed = t.Text, t.Text, t.Text
		} else {
			p.Bg, p.BgHover, p.BgPressed = s.Transparent, BgColor(t, base), BorderColor(t, base)
			p.Fg, p.FgHover, p.FgPressed = base, HoverColor(t, base), ActiveColor(t, base)
		}
		p.BorderWidth = 0

	case "link":
		p.Bg, p.BgHover, p.BgPressed = s.Transparent, s.Transparent, s.Transparent
		if !hasBase {
			// 默认链接取 colorLink 三态：colorLink / colorLinkHover（色板 4）/ colorLinkActive。
			p.Fg, p.FgHover, p.FgPressed = t.Accent, HoverLightColor(t, t.Accent), ActiveColor(t, t.Accent)
		} else {
			p.Fg, p.FgHover, p.FgPressed = base, HoverColor(t, base), ActiveColor(t, base)
		}
		p.BorderWidth = 0

	default: // outlined / dashed
		p.Bg, p.BgHover, p.BgPressed = t.Surface, t.Surface, t.Surface
		if !hasBase {
			// 默认描边：描边 #d9d9d9，hover / active 时描边与文字变主色 hover / active 阶。
			p.Fg, p.FgHover, p.FgPressed = t.Text, HoverColor(t, t.Accent), ActiveColor(t, t.Accent)
			p.Border, p.BorderHover, p.BorderPressed = t.Border, p.FgHover, p.FgPressed
			p.Shadow = defaultOutlineShadow(t) // defaultShadow: colorTmpOutline
		} else {
			p.Fg, p.FgHover, p.FgPressed = base, HoverColor(t, base), ActiveColor(t, base)
			p.Border, p.BorderHover, p.BorderPressed = base, p.FgHover, p.FgPressed
			p.Shadow = buttonOutlineShadow(t, color)
		}
		p.BorderWidth = 1
		p.Dashed = variant == "dashed"
	}
	return p
}

// controlTmpOutlineAlpha 是 antd controlTmpOutline = colorFillQuaternary 的
// alpha：亮 0.02、暗 0.04（theme/util/alias.js + themes/{default,dark}/colors.js）。
func controlTmpOutlineAlpha(t *ui.Theme) float32 {
	if internal.IsDark(t) {
		return 0.04
	}
	return 0.02
}

// defaultOutlineShadow 是 antd defaultShadow 的底色（colorTmpOutline），
// 供默认色按钮的 0 2px 0 0 底部阴影使用。
func defaultOutlineShadow(t *ui.Theme) s.Color {
	return internal.Ink(t).Alpha(controlTmpOutlineAlpha(t))
}

// outlineAlpha 复刻 antd theme/util/getAlphaColor：把 front（不透明）叠在 bg
// 上，找最小 alpha 使其整数 RGB 仍等于 front。antd 的 controlOutline /
// colorXxxOutline / 预设色 shadowColor 都是这样从色板 1 阶（暗色主色为 3 阶）
// 求出来的，例如 blue-1 #e6f4ff 叠白得到 rgba(5,145,255,0.1)（不是
// #e6f4ff@0.1）。找不到则退回 front 本身。
func outlineAlpha(front, bg s.Color) s.Color {
	fr, fg, fb := float64(front.R), float64(front.G), float64(front.B)
	br, bgc, bb := float64(bg.R), float64(bg.G), float64(bg.B)
	for i := 1; i <= 100; i++ {
		a := float64(i) / 100
		r := math.Round((fr - br*(1-a)) / a)
		g := math.Round((fg - bgc*(1-a)) / a)
		b := math.Round((fb - bb*(1-a)) / a)
		if r >= 0 && r <= 255 && g >= 0 && g <= 255 && b >= 0 && b <= 255 {
			return s.RGBA(uint8(r), uint8(g), uint8(b), float32(i)/100)
		}
	}
	return front
}

// buttonOutlineShadow 返回 antd 6.7.2 彩色按钮的底部阴影色（variant.js 的
// shadow 变量）：
//   - primary → controlOutline = getAlphaColor(colorPrimaryBg, colorBgContainer)；
//     暗色算法把 colorPrimaryBg 指到 colorPrimaryBorder（暗色 3 阶）；
//   - danger → colorErrorOutline = getAlphaColor(colorErrorBg, colorBgContainer)；
//   - 预设色 → 预设的 `colorXxxShadowColor`，同样取 colorXxx1 叠容器色。
//
// colorErrorBg / colorXxx1 在明暗都是各自主题色板的 1 阶（internal.BgColor）。
func buttonOutlineShadow(t *ui.Theme, color string) s.Color {
	if color == "default" {
		return defaultOutlineShadow(t)
	}
	base, hasBase := buttonBaseColor(t, color)
	if !hasBase {
		return defaultOutlineShadow(t)
	}
	target := BgColor(t, base)
	if color == "primary" && internal.IsDark(t) {
		target = BorderColor(t, base)
	}
	return outlineAlpha(target, t.Surface)
}

// buttonDisabled 返回 antd 禁用态配色（variant.js「Disabled」段）：底色
// colorBgContainerDisabled、文字 colorTextDisabled、描边 colorBorder；
// 文字 / 链接变体的底与描边透明。
func buttonDisabled(t *ui.Theme, variant string) buttonPalette {
	p := buttonPalette{BorderWidth: 1}
	bg, fg, border := internal.FillDisabled(t), internal.TextDisabled(t), t.Border
	switch variant {
	case "text", "link":
		bg, border = s.Transparent, s.Transparent
		p.BorderWidth = 0
	case "filled":
		border = bg
		p.BorderWidth = 0
	case "solid":
		// antd 6 禁用态对所有变体统一 colorBorderDisabled 描边；实底禁用为浅灰底 + 灰描边，
		// 否则在同色背景上只剩文字、看不出按钮轮廓。
		border = t.Border
	case "dashed":
		p.Dashed = true
	}
	p.Bg, p.BgHover, p.BgPressed = bg, bg, bg
	p.Fg, p.FgHover, p.FgPressed = fg, fg, fg
	p.Border, p.BorderHover, p.BorderPressed = border, border, border
	p.Shadow = s.Color{} // antd &:disabled { box-shadow: none }
	return p
}
