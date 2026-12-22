package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Tag（antd-mobile v5.43.0 Tag 自建，docs/design/16 §6.4）。
//
// 视觉规格（tag.less / tag.tsx）：padding 2px 4px、字号第 3 档（11px）、
// 行高 1、圆角 2px（round 时 100px 全圆）、描边与底同色；color 五档语义色
// （default 用 TextSecondary），fill=solid 时白字 + 语义色底、fill=outline
// 时语义色字 + 透明底。无独立关闭按钮（antd 桌面有、antd-mobile 没有）。

// TagOption 定制 Tag。
type TagOption func(*tagConfig)

type tagConfig struct {
	color   ColorKind
	fill    FillKind
	round   bool
	onClick func()
	accent  bool
	accFg   s.Color
	accBg   s.Color
}

// TagColor 设置语义色（default / primary / success / warning / danger）。
func TagColor(k ColorKind) TagOption { return func(c *tagConfig) { c.color = k } }

// TagFill 设置填充（solid / outline，默认 solid；antd-mobile 的 Tag 没有 none）。
func TagFill(k FillKind) TagOption { return func(c *tagConfig) { c.fill = k } }

// TagRound 全圆角胶囊。
func TagRound(b bool) TagOption { return func(c *tagConfig) { c.round = b } }

// TagOnClick 点击回调。
func TagOnClick(fn func()) TagOption { return func(c *tagConfig) { c.onClick = fn } }

// TagAccent 使用自定义的强调色前景 / 浅色底（本地扩展，用于主题色标签）。
// 设置后覆盖 TagColor / TagFill 的语义配色与填充，仍可用 TagRound；适合
// 主题强调色、弱色底等不属于五档语义色的标签。
func TagAccent(fg, bg s.Color) TagOption {
	return func(c *tagConfig) { c.accent, c.accFg, c.accBg = true, fg, bg }
}

// Tag 返回一个 antd-mobile 外观的标签：
//
//	antmobile.Tag("标签", antmobile.TagColor(antmobile.ColorPrimary))
func Tag(label string, opts ...TagOption) ui.Element {
	cfg := tagConfig{color: ColorDefault, fill: FillSolid}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	// 零值 / 未知值即文档默认（ColorKind 零值 Default / FillKind 零值 Solid）；
	// 未归一会让零值色走进语义色分支、底色与描边取到未设置色而不可见。
	cfg.color = normalizeColorKind(cfg.color)
	cfg.fill = normalizeFillKind(cfg.fill)
	c := ui.Current()
	t := themeOf(c)
	tok := tokenOf(c)

	font11, radius := float32(11), float32(2)
	secondary := t.TextMuted
	if tok != nil {
		font11 = tok.FontSize(3)
		radius = 2 // tag.less --border-radius: 2px（视觉基准，非主题圆角档）
		secondary = tok.TextSecondary
	}
	base := colorOf(tok, cfg.color)
	if cfg.color == ColorDefault {
		base = secondary
	}
	textCol, bg := tokTextLightSolid(tok), base
	if cfg.fill == FillOutline {
		textCol, bg = base, s.Transparent
	}
	borderCol := base
	if cfg.accent {
		textCol, bg, borderCol = cfg.accFg, cfg.accBg, cfg.accBg
	}
	el := ui.Box().Style(
		s.Height(dip17), // line-height 11 + padding 4 + border 2（tag.css）
		s.Padding(dip2, dip4),
		s.FontSize(font11),
		s.Radius(radius),
		s.Background(bg),
		s.TextColor(textCol),
		s.BorderWidth(1),
		s.BorderColor(borderCol),
		s.AlignSelf(s.Start),
		s.Align(s.Center),
		s.Justify(s.Center),
	)
	if cfg.round {
		// tag.less 的 round：border-radius 100px（视觉基准，饱和为胶囊）。
		el.Style(s.Radius(100))
	}
	el.Children(func() {
		ui.Text(label).Style(s.TextColor(textCol), s.FontSize(font11), s.LineHeight(1), s.SingleLine(true))
	})
	if cfg.onClick != nil {
		// Tag 的 label 是可见文字，直接作为按钮的可访问名；空 label 时
		// makeClickable 只保留指针点击，不暴露无名按钮。
		makeClickable(el, label, cfg.onClick)
	}
	return el
}
