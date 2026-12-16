package ant

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// dividerVariant 分割线变体（antd variant）：实线 / 虚线 / 点线。没有公开选项
// 直接接收它（变体经 DividerDashed / DividerDotted 设置），故不导出。
type dividerVariant string

const (
	dividerSolid  dividerVariant = "solid"
	dividerDashed dividerVariant = "dashed"
	dividerDotted dividerVariant = "dotted"
)

// DividerOption 定制 Divider。
type DividerOption func(*dividerConfig)

type dividerConfig struct {
	variant dividerVariant
	text    string
	plain   bool
	place   style.Alignment // 带文字时的文字位置（antd titlePlacement）
	size    SizeKind        // 间距大小：small 8 / middle 16 / large 24（antd size）
}

// DividerDashed 虚线分割线（antd dashed / variant="dashed"）。
func DividerDashed() DividerOption {
	return func(c *dividerConfig) { c.variant = dividerDashed }
}

// DividerDotted 点线分割线（antd variant="dotted"）。
func DividerDotted() DividerOption {
	return func(c *dividerConfig) { c.variant = dividerDotted }
}

// DividerText 带文字的分割线（antd Divider 的 children）。不再使用裸名
// WithText：它与 AntToken 的 With* 选项（WithPrimary / WithDensity …）
// 重名易混淆，控件专属选项统一带控件前缀。
func DividerText(s string) DividerOption { return func(c *dividerConfig) { c.text = s } }

// DividerPlain 分割文字使用正文样式：14px、常规字重、正文色（antd plain）；
// 默认为 16px、字重 500、标题色。
func DividerPlain() DividerOption { return func(c *dividerConfig) { c.plain = true } }

// DividerTextLeft 文字靠左（antd titlePlacement="start"，左侧短线占 5%）。
func DividerTextLeft() DividerOption { return func(c *dividerConfig) { c.place = style.Start } }

// DividerTextCenter 文字居中（antd titlePlacement="center"，默认）。
func DividerTextCenter() DividerOption { return func(c *dividerConfig) { c.place = style.Center } }

// DividerTextRight 文字靠右（antd titlePlacement="end"，右侧短线占 5%）。
func DividerTextRight() DividerOption { return func(c *dividerConfig) { c.place = style.End } }

// DividerSize 设置水平分割线的上下间距（antd size）：Small 8 / Middle 16 /
// Large 24（默认）。
func DividerSize(s SizeKind) DividerOption { return func(c *dividerConfig) { c.size = s } }

// dividerMargin 水平分割线的上下外边距（antd marginLG / margin / marginXS；
// 带文字时 large 档也取 margin 16）。
func dividerMargin(t *ui.Theme, size SizeKind, withText bool) float32 {
	switch size {
	case Small:
		return t.Space(2)
	case Middle:
		return t.Space(4)
	}
	if withText {
		return t.Space(4)
	}
	return t.Space(6)
}

// Divider 水平分割线（antd Divider）。线色 colorSplit（比描边浅一档），
// 默认上下留白 24px。与原生 ui.Divider 同名异义：原生按父容器自动取横 /
// 竖向且无留白，ant.Divider 恒为水平并带留白，垂直分割线用 VerticalDivider：
//
//	ant.Divider(c)
//	ant.Divider(c, ant.DividerText("分组"), ant.DividerTextLeft())
//	ant.Divider(c, ant.DividerDotted(), ant.DividerSize(ant.Small))
func Divider(opts ...DividerOption) ui.Element {
	c := ui.Current()
	cfg := &dividerConfig{place: style.Center, size: Large}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	split := internal.SplitColor(t)

	if cfg.text == "" {
		// 纯线条：1px 线 + 上下外边距。
		line := dividerRail(t, split, cfg.variant, false)
		// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .FillWidth is an attribute now: put s.Width(s.Fill) in the element's Style, given a signal or a function of the state
		line.FillWidth().Margin(dividerMargin(t, cfg.size, false), 0)
		return line
	}

	// 带文字：线 - 文字 - 线。文字左右各 1em 内边距（antd textPaddingInline），
	// 靠左 / 靠右时近端线只占 5%（antd orientationMargin 0.05）。
	font, weight, color := internal.Rem(t, 1.14), 500, style.Palette.Text
	if cfg.plain {
		font, weight = t.FontSize, 400
	}
	// TODO(mygo 1.0): .Margin(dividerMargin(t, cfg.size, true)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Margin(dividerMargin(t, cfg.size, true), 0))
	row.Children(func() {
		left, right := float32(1), float32(1)
		switch cfg.place {
		case style.Start:
			left, right = 0.05, 0.95
		case style.End:
			left, right = 0.95, 0.05
		}
		l := dividerRail(t, split, cfg.variant, false)
		// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
		l.Grow(left)
		ui.Text(cfg.text).Style(style.FontSize(font), style.FontWeight(style.Weight(weight)), style.TextColor(color), style.LineHeight(bodyLineHeight), style.Padding(0, font), style.NoShrink(true))
		r := dividerRail(t, split, cfg.variant, false)
		// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
		r.Grow(right)
	})
	return row
}

// VerticalDivider 垂直分割线（antd orientation="vertical"）：高 0.9em、
// 垂直居中、左右各 8px 外边距。仅 DividerDashed / DividerDotted 生效，
// 其余水平分割线选项（DividerText / DividerPlain / DividerTextLeft… /
// DividerSize）被忽略：
//
//	ant.Paragraph(c, "文本"), ant.VerticalDivider(c), ant.Link(c, "链接", url)
func VerticalDivider(opts ...DividerOption) ui.Element {
	c := ui.Current()
	cfg := &dividerConfig{size: Large}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	line := dividerRail(t, internal.SplitColor(t), cfg.variant, true)
	// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Shrink is an attribute now: put s.Shrink(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .AlignSelf is an attribute now: put s.AlignSelf(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
	line.Height(t.Rem(0.9)).AlignSelf(style.Center).Shrink(0).Margin(0, t.Space(2))
	return line
}

// dividerRail 一条 1px 分割线（以 t.Space(0.25) 高 / 宽的盒子 + 单侧描边表达）：
// 实线与虚线用描边，点线用 Draw 逐点绘制（MyGo 没有 dotted 描边样式）。
// vertical 决定线的方向。
func dividerRail(t *ui.Theme, color style.Color, variant dividerVariant, vertical bool) ui.Element {
	if vertical {
		// TODO(mygo 1.0): .Width(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		line := ui.Box().Style(style.Width(t.Space(0.25)))
		switch variant {
		case dividerDotted:
			line.Draw(func(p *ui.Painter, r ui.Rect) {
				for y := r.Y; y < r.Y+r.H; y += 3 {
					p.Fill(ui.Rect{X: r.X, Y: y, W: 1, H: 1}, color, 0.5)
				}
			})
		case dividerDashed:
			// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .BorderStyle is an attribute now: put s.BorderStyle(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
			line.Border(1, color).BorderStyle(style.Dashed).BorderWidth(0, 1, 0, 0)
		default:
			// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
			line.Border(1, color).BorderWidth(0, 1, 0, 0)
		}
		return line
	}
	// TODO(mygo 1.0): .Height(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	line := ui.Box().Style(style.Height(t.Space(0.25)))
	switch variant {
	case dividerDotted:
		line.Draw(func(p *ui.Painter, r ui.Rect) {
			for x := r.X; x < r.X+r.W; x += 3 {
				p.Fill(ui.Rect{X: x, Y: r.Y, W: 1, H: 1}, color, 0.5)
			}
		})
	case dividerDashed:
		// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .BorderStyle is an attribute now: put s.BorderStyle(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
		line.Border(1, color).BorderStyle(style.Dashed).BorderWidth(0, 0, 1, 0)
	default:
		// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
		line.Border(1, color).BorderWidth(0, 0, 1, 0)
	}
	return line
}
