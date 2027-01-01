package ant

import (
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// 本文件集中管理控件在各交互状态下的颜色映射（hover / pressed / disabled / selected），
// 全部取值来自主题或 palette.go 的官方色板，禁止硬编码（AGENTS.md 2.1）。
// SelectionBg 在 palette.go，中性填充 / 禁用色在 internal/style.go。
//
// buttonPalette 是一种按钮形态在各交互状态下的颜色组合。
type buttonPalette struct {
	Bg, BgHover, BgPressed             ui.Color
	Fg, FgHover, FgPressed             ui.Color
	Border, BorderHover, BorderPressed ui.Color
	BorderWidth                        float32
	Dashed                             bool
}

// buttonBaseColor 解析 antd color 属性：default 无主色（hasBase=false），
// primary / danger 取主题语义色，预设色取当前主题色板的基色。
func buttonBaseColor(t *ui.Theme, color string) (base ui.Color, hasBase bool) {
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
	return ui.Color{}, false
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
		p.Bg, p.BgHover, p.BgPressed = ui.Transparent, ui.Transparent, ui.Transparent
		return p
	}
	if ghost {
		// 默认色幽灵：白字白描边（defaultGhostColor = colorBgContainer）。
		p.Bg, p.BgHover, p.BgPressed = ui.Transparent, ui.Transparent, ui.Transparent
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
		} else {
			p.Bg, p.BgHover, p.BgPressed = base, HoverColor(t, base), ActiveColor(t, base)
			// 彩色实底上的文字恒为 colorTextLightSolid（#fff）。
			p.Fg, p.FgHover, p.FgPressed = white, white, white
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
			p.Bg, p.BgHover, p.BgPressed = ui.Transparent, internal.FillTertiary(t), internal.Fill(t)
			p.Fg, p.FgHover, p.FgPressed = t.Text, t.Text, t.Text
		} else {
			p.Bg, p.BgHover, p.BgPressed = ui.Transparent, BgColor(t, base), BorderColor(t, base)
			p.Fg, p.FgHover, p.FgPressed = base, HoverColor(t, base), ActiveColor(t, base)
		}
		p.BorderWidth = 0

	case "link":
		p.Bg, p.BgHover, p.BgPressed = ui.Transparent, ui.Transparent, ui.Transparent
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
		} else {
			p.Fg, p.FgHover, p.FgPressed = base, HoverColor(t, base), ActiveColor(t, base)
			p.Border, p.BorderHover, p.BorderPressed = base, p.FgHover, p.FgPressed
		}
		p.BorderWidth = 1
		p.Dashed = variant == "dashed"
	}
	return p
}

// buttonDisabled 返回 antd 禁用态配色（variant.js「Disabled」段）：底色
// colorBgContainerDisabled、文字 colorTextDisabled、描边 colorBorder；
// 文字 / 链接变体的底与描边透明。
func buttonDisabled(t *ui.Theme, variant string) buttonPalette {
	p := buttonPalette{BorderWidth: 1}
	bg, fg, border := internal.FillDisabled(t), internal.TextDisabled(t), t.Border
	switch variant {
	case "text", "link":
		bg, border = ui.Transparent, ui.Transparent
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
	return p
}

// selectClearIconColor 计算 antd 6.7.2 `.ant-select-clear` 的图标色并用
// host 上的动画通道补间：常态 colorTextQuaternary，悬停或 :focus-visible
// 为 colorIcon（默认映射到 colorTextTertiary）。CSS 的 clear 是
// `transition: color 200ms ease, opacity 200ms ease`；本 helper 只覆盖
// color（200ms CSS ease，复用 MotionInput）；opacity / suffix 淡入淡出
// 仍是 §3 边界。通道挂在持续存在的 trigger host 上并在 clear 隐藏时也
// 保持 target=常态，保证从别处直接移入 clear 时仍从常态色起补间。
// Select / SelectMulti / SelectSearch / Combobox / Autocomplete 与共享
// triggerBox 的 Cascader / TreeSelect 共用；clear 的悬停只换图标色，无背景。
func selectClearIconColor(t *ui.Theme, host ui.Element, active bool) ui.Color {
	target := internal.TextQuaternary(t)
	if active {
		target = internal.TextTertiary(t)
	}
	return host.AnimateColor("ant.select.clear.color", target, internal.MotionInput())
}
