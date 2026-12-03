package ant

import (
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// DividerVariant 分割线变体（antd variant）：实线 / 虚线 / 点线。
type DividerVariant string

const (
	DividerSolid  DividerVariant = "solid"
	DividerDashed DividerVariant = "dashed"
	DividerDotted DividerVariant = "dotted"
)

// DividerOption 定制 Divider。
type DividerOption func(*dividerConfig)

type dividerConfig struct {
	variant DividerVariant
	text    string
	plain   bool
	place   ui.Align // 带文字时的文字位置（antd titlePlacement）
	size    SizeKind // 间距大小：small 8 / middle 16 / large 24（antd size）
}

// DashedDivider 虚线分割线（antd dashed / variant="dashed"）。
func DashedDivider() DividerOption {
	return func(c *dividerConfig) { c.variant = DividerDashed }
}

// DottedDivider 点线分割线（antd variant="dotted"）。
func DottedDivider() DividerOption {
	return func(c *dividerConfig) { c.variant = DividerDotted }
}

// DividerVariantOf 设置分割线变体：solid / dashed / dotted。
func DividerVariantOf(v DividerVariant) DividerOption {
	return func(c *dividerConfig) { c.variant = v }
}

// DividerText 带文字的分割线（antd Divider 的 children）。不再使用裸名
// WithText：它与 AntToken 的 With* 选项（WithPrimary / WithDensity …）
// 重名易混淆，控件专属选项统一带控件前缀。
func DividerText(s string) DividerOption { return func(c *dividerConfig) { c.text = s } }

// Plain 分割文字使用正文样式：14px、常规字重、正文色（antd plain）；
// 默认为 16px、字重 500、标题色。
func Plain() DividerOption { return func(c *dividerConfig) { c.plain = true } }

// TextLeft 文字靠左（antd titlePlacement="start"，左侧短线占 5%）。
func TextLeft() DividerOption { return func(c *dividerConfig) { c.place = ui.Start } }

// TextCenter 文字居中（antd titlePlacement="center"，默认）。
func TextCenter() DividerOption { return func(c *dividerConfig) { c.place = ui.Center } }

// TextRight 文字靠右（antd titlePlacement="end"，右侧短线占 5%）。
func TextRight() DividerOption { return func(c *dividerConfig) { c.place = ui.End } }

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
// 默认上下留白 24px：
//
//	ant.Divider(c)
//	ant.Divider(c, ant.DividerText("分组"), ant.TextLeft())
//	ant.Divider(c, ant.DottedDivider(), ant.DividerSize(ant.Small))
func Divider(c *ui.Context, opts ...DividerOption) ui.Element {
	cfg := &dividerConfig{place: ui.Center, size: Large}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	split := internal.SplitColor(t)

	if cfg.text == "" {
		// 纯线条：1px 线 + 上下外边距。
		line := dividerRail(c, t, split, cfg.variant, false)
		line.FillWidth().Margin(dividerMargin(t, cfg.size, false), 0)
		return line
	}

	// 带文字：线 - 文字 - 文字。文字左右各 1em 内边距（antd textPaddingInline），
	// 靠左 / 靠右时近端线只占 5%（antd orientationMargin 0.05）。
	font, weight, color := internal.Rem(t, 1.14), 500, t.Text
	if cfg.plain {
		font, weight = t.FontSize, 400
	}
	row := ui.Row(c).FillWidth().AlignItems(ui.Center).
		Margin(dividerMargin(t, cfg.size, true), 0)
	row.Children(func() {
		left, right := float32(1), float32(1)
		switch cfg.place {
		case ui.Start:
			left, right = 0.05, 0.95
		case ui.End:
			left, right = 0.95, 0.05
		}
		l := dividerRail(c, t, split, cfg.variant, false)
		l.Grow(left)
		ui.Text(c, cfg.text).FontSize(font).FontWeight(weight).TextColor(color).
			LineHeight(bodyLineHeight).Padding(0, font).Shrink(0)
		r := dividerRail(c, t, split, cfg.variant, false)
		r.Grow(right)
	})
	return row
}

// VerticalDivider 垂直分割线（antd orientation="vertical"）：高 0.9em、
// 垂直居中、左右各 8px 外边距：
//
//	ant.Paragraph(c, "文本"), ant.VerticalDivider(c), ant.Hyperlink(c, "链接", url)
func VerticalDivider(c *ui.Context, opts ...DividerOption) ui.Element {
	cfg := &dividerConfig{size: Large}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	line := dividerRail(c, t, internal.SplitColor(t), cfg.variant, true)
	line.Height(t.Rem(0.9)).AlignSelf(ui.Center).Shrink(0).Margin(0, t.Space(2))
	return line
}

// DashedVerticalDivider 虚线垂直分割线。
func DashedVerticalDivider(c *ui.Context) ui.Element {
	return VerticalDivider(c, DashedDivider())
}

// DottedVerticalDivider 点线垂直分割线。
func DottedVerticalDivider(c *ui.Context) ui.Element {
	return VerticalDivider(c, DottedDivider())
}

// dividerRail 一条 1px 分割线（以 t.Space(0.25) 高 / 宽的盒子 + 单侧描边表达）：
// 实线与虚线用描边，点线用 Draw 逐点绘制（MyGo 没有 dotted 描边样式）。
// vertical 决定线的方向。
func dividerRail(c *ui.Context, t *ui.Theme, color ui.Color, variant DividerVariant, vertical bool) ui.Element {
	if vertical {
		line := ui.Box(c).Width(t.Space(0.25))
		switch variant {
		case DividerDotted:
			line.Draw(func(p *ui.Painter, r ui.Rect) {
				for y := r.Y; y < r.Y+r.H; y += 3 {
					p.Fill(ui.Rect{X: r.X, Y: y, W: 1, H: 1}, color, 0.5)
				}
			})
		case DividerDashed:
			line.Border(1, color).BorderStyle(ui.BorderDashed).BorderWidth(0, 1, 0, 0)
		default:
			line.Border(1, color).BorderWidth(0, 1, 0, 0)
		}
		return line
	}
	line := ui.Box(c).Height(t.Space(0.25))
	switch variant {
	case DividerDotted:
		line.Draw(func(p *ui.Painter, r ui.Rect) {
			for x := r.X; x < r.X+r.W; x += 3 {
				p.Fill(ui.Rect{X: x, Y: r.Y, W: 1, H: 1}, color, 0.5)
			}
		})
	case DividerDashed:
		line.Border(1, color).BorderStyle(ui.BorderDashed).BorderWidth(0, 0, 1, 0)
	default:
		line.Border(1, color).BorderWidth(0, 0, 1, 0)
	}
	return line
}
