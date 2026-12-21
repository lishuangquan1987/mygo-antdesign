package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Divider（antd-mobile v5.43.0 Divider 换肤，docs/design/16 §6.2）。
//
// 视觉规格（divider.less）：横线上下外边距 16px、1px Border 色、文字弱色
// 14px、文字两侧 16px；内容偏左 / 偏右时对应一侧的线最短 10%；
// 竖线高 0.9em、左右外边距 16px。

// DividerOption 定制分隔线。
type DividerOption func(*dividerConfig)

type dividerConfig struct {
	vertical  bool
	position  string // left / center / right（horizontal 且有文字时生效）
	onClick   func()
	ariaLabel string
	hasMargin bool
	margin    float32
}

// DividerVertical 竖向分隔线（默认横向）。
func DividerVertical(b bool) DividerOption { return func(c *dividerConfig) { c.vertical = b } }

// DividerTextPosition 文字位置（left / center / right，默认 center）。
func DividerTextPosition(pos string) DividerOption {
	return func(c *dividerConfig) { c.position = pos }
}

// DividerOnClick 点击回调。
func DividerOnClick(fn func()) DividerOption { return func(c *dividerConfig) { c.onClick = fn } }

// DividerAriaLabel 给可点击分隔线提供无障碍朗读名。横向分隔线默认取可见
// 文字 label；竖向分隔线不显示文字，label 为空或需要更明确的读屏名时用本项。
// 没给出任何名字时，点击只能由指针触发，不会暴露无名的 RoleButton。
func DividerAriaLabel(label string) DividerOption {
	return func(c *dividerConfig) { c.ariaLabel = label }
}

// DividerMarginDIP 覆盖分隔线的主外边距（裸 DIP；默认 16）：横向分隔线为
// 上下外边距，竖向分隔线为左右外边距。传 0 可作无额外间距的细线（本地扩展）。
func DividerMarginDIP(dip float32) DividerOption {
	return func(c *dividerConfig) { c.hasMargin, c.margin = true, dip }
}

// Divider 渲染分隔线（无文字时是纯 1px 线）：
//
//	antmobile.Divider("")
//	antmobile.Divider("分割线", antmobile.DividerTextPosition("left"))
func Divider(label string, opts ...DividerOption) ui.Element {
	cfg := dividerConfig{position: "center"}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	sp := tok.Spacing
	font14 := tok.FontSize(6)
	dividerName := cfg.ariaLabel
	if dividerName == "" {
		dividerName = label
	}
	finish := func(el ui.Element) ui.Element {
		if cfg.onClick != nil {
			makeClickable(el, dividerName, cfg.onClick)
		}
		return el
	}
	if cfg.vertical {
		// 竖线：高 0.9em（按主字号 13px ≈ 12px）、左右 16px、1px 左描边。
		el := ui.Box().Style(
			s.Width(1),
			s.Height(tok.FontSizeMain*0.9),
			s.Margin(0, dip16),
			s.Shrink(0),
			s.AlignSelf(s.Center),
			s.Background(tok.Border),
		)
		if cfg.hasMargin {
			el.Style(s.Margin(0, cfg.margin))
		}
		return finish(el)
	}
	row := ui.Row().Style(
		s.Margin(dip16, 0),
		s.Align(s.Center),
		s.AlignSelf(s.Stretch),
	)
	if cfg.hasMargin {
		row.Style(s.Margin(cfg.margin, 0))
	}
	row.Children(func() {
		// 左线：无文字时占满；文字偏左时最短 10%。
		left := ui.Box().Style(
			s.Height(1),
			s.Shrink(1),
			s.Background(tok.Border),
		)
		if label != "" && cfg.position == "left" {
			left.Style(s.Grow(0), s.Basis(s.Percent(10)), s.Shrink(0))
		} else {
			left.Style(s.Grow(1))
		}
		if label != "" {
			ui.Text(label).Style(
				s.TextColor(tok.Weak),
				s.FontSize(font14),
				s.Padding(0, sp*4),
				s.Shrink(0),
			)
		}
		// 右线：文字偏右时最短 10%。
		right := ui.Box().Style(
			s.Height(1),
			s.Shrink(1),
			s.Background(tok.Border),
		)
		if label != "" && cfg.position == "right" {
			right.Style(s.Grow(0), s.Basis(s.Percent(10)), s.Shrink(0))
		} else {
			right.Style(s.Grow(1))
		}
	})
	return finish(row)
}
