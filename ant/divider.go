package ant

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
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
	place   s.Alignment // 带文字时的文字位置（antd titlePlacement）
	size    SizeKind    // 间距大小：small 8 / middle 16 / large 24（antd size）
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
func DividerTextLeft() DividerOption { return func(c *dividerConfig) { c.place = s.Start } }

// DividerTextCenter 文字居中（antd titlePlacement="center"，默认）。
func DividerTextCenter() DividerOption { return func(c *dividerConfig) { c.place = s.Center } }

// DividerTextRight 文字靠右（antd titlePlacement="end"，右侧短线占 5%）。
func DividerTextRight() DividerOption { return func(c *dividerConfig) { c.place = s.End } }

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
//	ant.Divider()
//	ant.Divider(ant.DividerText("分组"), ant.DividerTextLeft())
//	ant.Divider(ant.DividerDotted(), ant.DividerSize(ant.Small))
func Divider(opts ...DividerOption) ui.Element {
	c := ui.Current()
	cfg := &dividerConfig{place: s.Center, size: Large}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	split := internal.SplitColor(t)

	if cfg.text == "" {
		// 纯线条：1px 线 + 上下外边距。
		line := dividerRail(t, split, cfg.variant, false)
		line.Style(s.Width(s.Fill), s.Margin(dividerMargin(t, cfg.size, false), 0))
		return line
	}

	// 带文字：线 - 文字 - 线。文字左右各 1em 内边距（antd textPaddingInline），
	// 靠左 / 靠右时近端线只占 5%（antd orientationMargin 0.05）。
	font, weight, color := internal.Rem(t, 1.14), 500, s.Palette.Text
	if cfg.plain {
		font, weight = t.FontSize, 400
	}
	row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Margin(dividerMargin(t, cfg.size, true), 0))
	row.Children(func() {
		left, right := float32(1), float32(1)
		switch cfg.place {
		case s.Start:
			left, right = 0.05, 0.95
		case s.End:
			left, right = 0.95, 0.05
		}
		dividerRail(t, split, cfg.variant, false).Style(s.Grow(left))
		ui.Text(cfg.text).Style(s.FontSize(font), s.FontWeight(s.Weight(weight)), s.TextColor(color), s.LineHeight(bodyLineHeight), s.Padding(0, font), s.NoShrink(true))
		dividerRail(t, split, cfg.variant, false).Style(s.Grow(right))
	})
	return row
}

// VerticalDivider 垂直分割线（antd orientation="vertical"）：高 0.9em、
// 垂直居中、左右各 8px 外边距。仅 DividerDashed / DividerDotted 生效，
// 其余水平分割线选项（DividerText / DividerPlain / DividerTextLeft… /
// DividerSize）被忽略：
//
//	ant.Paragraph("文本"), ant.VerticalDivider(), ant.Link("链接", url)
func VerticalDivider(opts ...DividerOption) ui.Element {
	c := ui.Current()
	cfg := &dividerConfig{size: Large}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	line := dividerRail(t, internal.SplitColor(t), cfg.variant, true)
	line.Style(s.Height(t.Rem(0.9)), s.AlignSelf(s.Center), s.NoShrink(true), s.Margin(0, t.Space(2)))
	return line
}

// dividerDotPeriod 点线的点距：Chromium 对 1px dotted 边框画 1px 方点 + 1px
// 间隙（不足 3px 的 dotted 走方点路径），周期 2px。此前用 3px 周期只有 1/3
// 覆盖率，亮色 colorSplit（#f0f0f0）下与白底几乎无差；2px 与 antd 在 Chromium
// 的 dotted 观感一致。
const dividerDotPeriod = 2

// dividerRail 一条 1px 分割线（以 t.Space(0.25) 高 / 宽的盒子 + 单侧描边表达）：
// 实线与虚线用描边，点线用 Draw 逐点绘制（MyGo 的 BorderStyle 只有 Solid /
// Dashed，没有 dotted）。点线：1px 方点、dividerDotPeriod 周期，颜色仍是
// antd 的 colorSplit。vertical 决定线的方向。
func dividerRail(t *ui.Theme, color s.Color, variant dividerVariant, vertical bool) ui.Element {
	if vertical {
		line := ui.Box().Style(s.Width(t.Space(0.25)))
		switch variant {
		case dividerDotted:
			line.Draw(func(p *ui.Painter, r ui.Rect) {
				for y := r.Y; y < r.Y+r.H; y += dividerDotPeriod {
					p.Fill(ui.Rect{X: r.X, Y: y, W: 1, H: 1}, color, 0.5)
				}
			})
		case dividerDashed:
			line.Style(s.BorderWidth(0, 1, 0, 0), s.BorderStyle(s.Dashed), s.BorderColor(color))
		default:
			line.Style(s.BorderWidth(0, 1, 0, 0), s.BorderColor(color))
		}
		return line
	}
	line := ui.Box().Style(s.Height(t.Space(0.25)))
	switch variant {
	case dividerDotted:
		line.Draw(func(p *ui.Painter, r ui.Rect) {
			for x := r.X; x < r.X+r.W; x += dividerDotPeriod {
				p.Fill(ui.Rect{X: x, Y: r.Y, W: 1, H: 1}, color, 0.5)
			}
		})
	case dividerDashed:
		line.Style(s.BorderWidth(0, 0, 1, 0), s.BorderStyle(s.Dashed), s.BorderColor(color))
	default:
		line.Style(s.BorderWidth(0, 0, 1, 0), s.BorderColor(color))
	}
	return line
}
