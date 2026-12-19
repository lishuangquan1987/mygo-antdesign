package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// List（antd-mobile v5.43.0 List 封装+换肤，docs/design/16 §6.4）。
//
// 视觉规格（list.less）：header 弱文本色、字号第 7 档（15px）、内边距 8px 12px；
// body 白底、上下 1px 描边（card 模式 12px 外边距 + 8px 圆角、无描边）；
// item 左右 12px、内容主区上下 12px、主文字第 9 档（17px）行高 1.5、
// title/description 弱色 13px；prefix 区右 12px；extra 弱色第 7 档（15px）
// 最宽 70%；arrow 箭头浅色 19px。可点击 item 按压态底色变 Border 色。

// ListItem 描述一个列表行（antd-mobile List.Item 的数据形态）。
type ListItem struct {
	// Title 行主标题（主文字，17px）。
	Title string
	// Description 次行描述（弱色 13px）。
	Description string
	// Extra 右侧附加文字（弱色 15px）。
	Extra string
	// Prefix 左侧前缀（图标 / 头像），内容闭包。
	Prefix func()
	// Arrow 是否显示右箭头（可点击行的惯例）。
	Arrow bool
	// Disabled 禁用行（40% 不透明度、不响应点击）。
	Disabled bool
	// OnClick 点击回调（设置后行可点击、按压态生效）。
	OnClick func()
}

// ListOption 定制列表容器。
type ListOption func(*listConfig)

type listConfig struct {
	header string
	footer string
	card   bool
}

// ListHeader 列表头文案（弱色 15px）。
func ListHeader(text string) ListOption { return func(c *listConfig) { c.header = text } }

// ListFooter 列表尾文案（与 header 同样式）。
func ListFooter(text string) ListOption { return func(c *listConfig) { c.footer = text } }

// ListCard 卡片形态：外边距 12px、圆角 8px、无上下描边。
func ListCard(b bool) ListOption { return func(c *listConfig) { c.card = b } }

// List 渲染一个 antd-mobile 列表（条目切片驱动，见 1.0 公约第 5 条）：
//
//	antmobile.List([]antmobile.ListItem{
//	    {Title: "标题", Extra: "内容", Arrow: true, OnClick: ...},
//	}, antmobile.ListHeader("分组"))
func List(items []ListItem, opts ...ListOption) ui.Element {
	cfg := listConfig{}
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
	container := ui.Column()
	attrs := []s.Attr{s.AlignSelf(s.Stretch)}
	if cfg.card {
		// card 模式：外边距 12px、圆角 8px。
		container.Style(attrs...)
		container.Style(s.Margin(sp*3), s.Radius(tok.RadiusM), s.Background(tok.Background))
	} else {
		container.Style(attrs...)
	}

	container.Children(func() {
		if cfg.header != "" {
			ui.Text(cfg.header).Style(
				s.TextColor(tok.Weak),
				s.FontSize(tok.FontSize(7)),
				s.Padding(sp*2, sp*3),
				s.AlignSelf(s.Start),
			)
		}
		body := ui.Column().Style(
			s.Background(tok.Background),
			s.AlignSelf(s.Stretch),
		)
		if !cfg.card {
			body.Style(s.BorderWidth(1), s.BorderColor(tok.Border))
		}
		body.Children(func() {
			for i := range items {
				listItem(&items[i], tok, sp, i > 0)
			}
		})
	})
	return container
}

// listItem 渲染一行（divider 用行自身的上描边，首行无）。
func listItem(item *ListItem, tok *MobileToken, sp float32, withTopBorder bool) {
	row := ui.Row().Style(
		s.Padding(0, sp*3),
		s.Background(tok.Background),
		s.Align(s.Center),
		s.AlignSelf(s.Stretch),
	)
	if withTopBorder {
		row.Style(s.BorderWidth(1, 0, 0, 0), s.BorderColor(tok.Border))
	}
	row.Children(func() {
		if item.Prefix != nil {
			prefix := ui.Row().Style(s.Shrink(0), s.Padding(0, sp*3, 0, 0), s.Align(s.Center))
			prefix.Children(item.Prefix)
		}
		main := ui.Column().Style(s.Shrink(1), s.Grow(1), s.Padding(sp*3, 0))
		main.Children(func() {
			ui.Text(item.Title).Style(
				s.TextColor(tok.Text),
				s.FontSize(tok.FontSize(9)),
				s.SingleLine(true),
			)
			if item.Description != "" {
				ui.Text(item.Description).Style(
					s.TextColor(tok.Weak),
					s.FontSize(tok.FontSizeMain),
					s.MarginTop(sp*0.5),
				)
			}
		})
		if item.Extra != "" {
			ui.Text(item.Extra).Style(
				s.TextColor(tok.Weak),
				s.FontSize(tok.FontSize(7)),
				s.Shrink(0),
				s.MarginStart(sp*3),
				s.SingleLine(true),
			)
		}
		if item.Arrow {
			Icon(IconRightOutline, IconColor(tok.Light), IconSizeDIP(19)).
				Style(s.Shrink(0), s.MarginStart(sp))
		}
	})
	guard := item.Disabled
	row.Disabled(guard).DimDisabled(false)
	if guard {
		row.Style(s.Opacity(0.4))
	}
	if item.OnClick != nil && !guard {
		row.OnClick(item.OnClick)
		// 按压态：底色变 Border 色（list.less active-background-color）。
		row.Style(s.Pressed(s.Background(tok.Border)))
	}
}
