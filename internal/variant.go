package internal

import (
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal/theme"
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
			// antd：text 变体 hover 提亮一档、active 加深一档（与实底同规则）。
			p.Fg, p.FgHover, p.FgPressed = base, lighten(t, base), darken(t, base)
		}
		p.BorderWidth = 0

	case "link":
		p.Bg, p.BgHover, p.BgPressed = ui.Transparent, ui.Transparent, ui.Transparent
		if !hasBase {
			// antd 链接按钮 hover 提亮、active 加深主色阶（与描边同规则）。
			p.Fg, p.FgHover, p.FgPressed = t.Accent, lighten(t, t.Accent), darken(t, t.Accent)
		} else {
			p.Fg, p.FgHover, p.FgPressed = base, lighten(t, base), darken(t, base)
		}
		p.BorderWidth = 0

	default: // outlined / dashed
		p.Bg, p.BgHover, p.BgPressed = t.Surface, t.Surface, t.Surface
		if !hasBase {
			// antd：default 描边 hover 文字与描边变主色 hover 阶（提亮），
			// active 加深一档；底色不变。
			p.Fg, p.FgHover, p.FgPressed = t.Text, lighten(t, t.Accent), darken(t, t.Accent)
			p.Border, p.BorderHover, p.BorderPressed = t.Border, p.FgHover, p.FgPressed
		} else {
			// antd：危险/彩色描边 hover 提亮一档（colorErrorHover 等），
			// active 加深一档；hover 底色出浅色调。
			p.Fg, p.FgHover, p.FgPressed = base, lighten(t, base), darken(t, base)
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
	if v, ok := paletteHover(t, c); ok {
		return v
	}
	return c.Mix(ui.RGB(255, 255, 255), 0.12)
}

// paletteHover 语义色命中 antd 官方色板时返回 5 号色（hover），
// 非语义色（品牌自定义色等）返回 ok=false 交给混合兜底。
func paletteHover(t *ui.Theme, c ui.Color) (ui.Color, bool) {
	switch c {
	case t.Accent:
		return theme.BlueHover, true
	case t.Danger:
		return theme.RedHover, true
	case t.Success:
		return theme.GreenHover, true
	case t.Warning:
		return theme.GoldHover, true
	}
	return ui.Color{}, false
}

// paletteActive 同 paletteHover，取 7 号色（active/pressed）。
func paletteActive(t *ui.Theme, c ui.Color) (ui.Color, bool) {
	switch c {
	case t.Accent:
		return theme.BlueActive, true
	case t.Danger:
		return theme.RedActive, true
	case t.Success:
		return theme.GreenActive, true
	case t.Warning:
		return theme.GoldActive, true
	}
	return ui.Color{}, false
}

func darken(t *ui.Theme, c ui.Color) ui.Color {
	if v, ok := paletteActive(t, c); ok {
		return v
	}
	if t.Dark {
		return c.Mix(ui.RGB(255, 255, 255), 0.06)
	}
	return c.Mix(ui.RGB(0, 0, 0), 0.12)
}

// SelectionBg 选中项底色（antd Menu/Table/Tree 的 colorPrimaryBg）：
// 主色约 10% 叠在容器色上。MyGo 主题的 Selection 是 25% 主色，
// 亮色下偏重、暗色下主色文字对比度不足，统一改用更浅的一档。
func SelectionBg(t *ui.Theme) ui.Color { return t.Surface.Mix(t.Accent, 0.10) }
