package internal

import (
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/theme"
)

// ButtonPalette 是一种按钮形态在各交互状态下的颜色组合。
// 全部取值来自主题，禁止硬编码（AGENTS.md 2.1：状态样式集中管理）。
type ButtonPalette struct {
	Bg, BgHover, BgPressed             ui.Color
	Fg, FgHover, FgPressed             ui.Color
	Border, BorderHover, BorderPressed ui.Color
	BorderWidth                        float32
	Dashed                             bool
}

// ButtonColors 返回 antd Button 的色板。typ 为 antd 的 type
// （default/primary/dashed/text/link），danger 为危险变体。
// 状态取值规则对齐 antd v5：
//
//   - primary：实底主色，hover/pressed 用 WithAccent 派生的色阶；
//     danger 实底由 Danger 派生（无独立 hover 槽位，用 Mix）。
//   - default / dashed：白底描边，hover 时文字与描边变主色（antd 行为）。
//   - text：透明底，hover 出浅填充（SurfaceHover）；danger 变红字。
//   - link：透明底主色文字，hover 用主色 hover 阶。
func ButtonColors(t *ui.Theme, typ string, danger bool) ButtonPalette {
	switch typ {
	case "primary":
		if danger {
			return ButtonPalette2(t, "solid", "danger")
		}
		return ButtonPalette2(t, "solid", "primary")
	case "text":
		if danger {
			return ButtonPalette2(t, "text", "danger")
		}
		return ButtonPalette2(t, "text", "default")
	case "link":
		if danger {
			return ButtonPalette2(t, "link", "danger")
		}
		return ButtonPalette2(t, "link", "primary")
	case "dashed":
		if danger {
			return ButtonPalette2(t, "dashed", "danger")
		}
		return ButtonPalette2(t, "dashed", "default")
	default:
		if danger {
			return ButtonPalette2(t, "outlined", "danger")
		}
		return ButtonPalette2(t, "outlined", "default")
	}
}

// ButtonPalette2 返回 antd 5.27 Button 的 color × variant 组合色板：
// variant 为 solid/outlined/dashed/filled/text/link，color 为
// default/primary/danger/purple/geekblue/cyan。状态取值对齐 antd：
// 实底 hover 提亮 / pressed 加深；描边 hover 文字描边同色加深、
// 底色出浅色调；填充 hover 加深一档；文字/链接 hover 出浅填充。
func ButtonPalette2(t *ui.Theme, variant, color string) ButtonPalette {
	p := ButtonPalette{}

	// base 解析出主色；default 无主色（灰系，hover 特殊处理）。
	var base ui.Color
	hasBase := true
	switch color {
	case "primary":
		base = t.Accent
	case "danger":
		base = t.Danger
	case "purple":
		base = theme.PurpleColor
	case "geekblue":
		base = theme.GeekblueColor
	case "cyan":
		base = theme.CyanColor
	default:
		hasBase = false
	}

	// solidFg 实底上的文字（白/近白，跟随主题）。
	solidFg := t.AccentText

	switch variant {
	case "solid":
		if !hasBase {
			// default 色的实底：浅灰实底深字（antd default solid）。
			p.Bg, p.BgHover, p.BgPressed = t.Border.Mix(t.Surface, 0.55), lighten(t, t.Border), darken(t, t.Border)
			p.Fg, p.FgHover, p.FgPressed = t.Text, t.Text, t.Text
			p.Border, p.BorderHover, p.BorderPressed = p.Bg, p.BgHover, p.BgPressed
		} else {
			p.Bg, p.BgHover, p.BgPressed = base, lighten(t, base), darken(t, base)
			p.Fg, p.FgHover, p.FgPressed = solidFg, solidFg, solidFg
			p.Border, p.BorderHover, p.BorderPressed = p.Bg, p.BgHover, p.BgPressed
		}
		p.BorderWidth = 1

	case "filled":
		if !hasBase {
			p.Bg, p.BgHover, p.BgPressed = t.SurfaceHover, t.SurfacePressed, t.SurfacePressed
			p.Fg, p.FgHover, p.FgPressed = t.Text, t.Text, t.Text
		} else {
			p.Bg = base.Mix(t.Surface, 0.86)
			p.BgHover = base.Mix(t.Surface, 0.76)
			p.BgPressed = base.Mix(t.Surface, 0.66)
			p.Fg, p.FgHover, p.FgPressed = base, darken(t, base), darken(t, base)
		}
		p.BorderWidth = 0

	case "text":
		p.Bg, p.BgHover, p.BgPressed = ui.Transparent, t.SurfaceHover, t.SurfacePressed
		if !hasBase {
			p.Fg, p.FgHover, p.FgPressed = t.Text, t.Text, t.Text
		} else {
			p.Fg, p.FgHover, p.FgPressed = base, darken(t, base), darken(t, base)
		}
		p.BorderWidth = 0

	case "link":
		p.Bg, p.BgHover, p.BgPressed = ui.Transparent, ui.Transparent, ui.Transparent
		if !hasBase {
			p.Fg, p.FgHover, p.FgPressed = t.Accent, t.AccentHover, t.AccentPressed
		} else {
			p.Fg, p.FgHover, p.FgPressed = base, darken(t, base), darken(t, base)
		}
		p.BorderWidth = 0

	default: // outlined / dashed
		p.Bg, p.BgHover, p.BgPressed = t.Surface, t.Surface, t.Surface
		if !hasBase {
			// antd：default 描边 hover 文字与描边变主色，底色不变。
			p.Fg, p.FgHover, p.FgPressed = t.Text, t.Accent, t.AccentPressed
			p.Border, p.BorderHover, p.BorderPressed = t.Border, t.Accent, t.AccentPressed
		} else {
			p.Fg, p.FgHover, p.FgPressed = base, darken(t, base), darken(t, base)
			p.Border, p.BorderHover, p.BorderPressed = base, p.FgHover, p.FgPressed
			p.BgHover = base.Mix(t.Surface, 0.94)
		}
		p.BorderWidth = 1
		p.Dashed = variant == "dashed"
	}
	return p
}

// lighten/danger 系的 hover 与 pressed 派生：hover 提亮、pressed 加深
// （暗色主题的实底按钮 hover 同样更亮，与 antd dark 行为一致）。
func lighten(t *ui.Theme, c ui.Color) ui.Color {
	return c.Mix(ui.RGB(255, 255, 255), 0.12)
}

func darken(t *ui.Theme, c ui.Color) ui.Color {
	if t.Dark {
		return c.Mix(ui.RGB(255, 255, 255), 0.06)
	}
	return c.Mix(ui.RGB(0, 0, 0), 0.12)
}
