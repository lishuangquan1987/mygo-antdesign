package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// List（antd-mobile v5.43.0 List 封装+换肤，docs/design/16 §6.4）。
//
// 视觉规格（list.css）：header 弱文本色、字号第 7 档（15px）、内边距 8px 12px
// （card 模式左内边距 0）；body 背景 Background、仅上下 1px 边（card 模式
// 12px 外边距 + 8px 圆角、无描边）；item 左内边距 12px、行高 1.5；content
// 右内边距 12px、上 1px 分隔线；main 上下 12px；主文字 17px、description
// 弱色 13px；prefix 右内边距 12px；extra 弱色 15px、左内边距 12px、最宽 70%；
// arrow 浅色 19px、左外边距 4px。禁用仅内容 40%；可点击 item 按压底色变
// Border 色并补底部 1px 线。

// ListItem 描述一个列表行（antd-mobile List.Item 的数据形态）。
type ListItem struct {
	// Title 行主标题（主文字，17px；对应 antd-mobile List.Item 的 children）。
	Title string
	// Description 次行描述（弱色 13px）。
	Description string
	// Extra 右侧附加文字（弱色 15px）。
	Extra string
	// Prefix 左侧前缀（图标 / 头像），内容闭包。
	Prefix func()
	// Arrow 是否显示右箭头（可点击行的惯例）。
	Arrow bool
	// Disabled 禁用行（仅内容 40% 不透明度、不响应点击）。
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
	container := ui.Column().Style(s.AlignSelf(s.Stretch))
	if cfg.card {
		// card 模式：外边距 12px。
		container.Style(s.Margin(dip12))
	}
	container.Children(func() {
		if cfg.header != "" {
			padLeft := float32(12)
			if cfg.card {
				padLeft = 0
			}
			ui.Text(cfg.header).Style(
				s.TextColor(tok.Weak),
				s.FontSize(tok.FontSize7),
				s.Padding(dip8, dip12, dip8, padLeft),
				s.AlignSelf(s.Stretch),
			)
		}
		body := ui.Column().Style(
			s.Background(tok.Background),
			s.Overflow(s.Clip),
			s.AlignSelf(s.Stretch),
		)
		if cfg.card {
			// card 模式：body 圆角 8px、无边框。
			body.Style(s.Radius(tok.RadiusM))
		} else {
			// default 模式：body 仅上下 1px 边。
			body.Style(
				s.BorderWidth(1, 0, 1, 0),
				s.BorderColor(tok.Border),
			)
		}
		body.Children(func() {
			for i := range items {
				listItem(&items[i], tok, i > 0)
			}
		})
		if cfg.footer != "" {
			ui.Text(cfg.footer).Style(
				s.TextColor(tok.Weak),
				s.FontSize(tok.FontSize7),
				s.Padding(dip8, dip12, dip8, dip12),
				s.AlignSelf(s.Stretch),
			)
		}
	})
	return container
}

// listItem 渲染一行（content 的上描边从第二行开始，首行与 body 上边合并）。
func listItem(item *ListItem, tok *MobileToken, withTopBorder bool) {
	row := ui.Box().Style(
		s.PaddingStart(dip12),
		s.Background(tok.Background),
		s.LineHeight(1.5),
		s.Position(s.Relative),
		s.AlignSelf(s.Stretch),
	)
	row.Children(func() {
		content := ui.Row().Style(
			s.Align(s.Center),
			s.PaddingEnd(dip12),
			s.BorderColor(tok.Border),
		)
		if withTopBorder {
			content.Style(s.BorderWidth(1, 0, 0, 0))
		}
		// antd 禁用规则作用于 content 的每个直接子项（不淡化分隔线）。
		content.Children(func() {
			if item.Prefix != nil {
				prefix := ui.Row().Style(s.Shrink(0), s.PaddingEnd(dip12), s.Align(s.Center))
				if item.Disabled {
					prefix.Style(s.Opacity(0.4))
				}
				prefix.Children(item.Prefix)
			}
			main := ui.Column().Style(s.Grow(1), s.Shrink(1), s.Padding(dip12, 0))
			if item.Disabled {
				main.Style(s.Opacity(0.4))
			}
			main.Children(func() {
				if item.Title != "" {
					ui.Text(item.Title).Style(
						s.TextColor(tok.Text),
						s.FontSize(tok.FontSize9),
						s.LineHeight(1.5),
						s.SingleLine(true),
					)
				}
				if item.Description != "" {
					ui.Text(item.Description).Style(
						s.TextColor(tok.Weak),
						s.FontSize(tok.FontSizeMain),
						s.LineHeight(1.5),
					)
				}
			})
			if item.Extra != "" {
				extraText := ui.Text(item.Extra).Style(
					s.TextColor(tok.Weak),
					s.FontSize(tok.FontSize7),
					s.LineHeight(1.5),
					s.Shrink(0),
					s.PaddingStart(dip12),
					s.MaxWidth(s.Percent(70)),
					s.SingleLine(true),
				)
				if item.Disabled {
					extraText.Style(s.Opacity(0.4))
				}
			}
			// antd List.Item：clickable（有 onClick）时默认显示右箭头，也可 Arrow 显式开。
			if item.Arrow || item.OnClick != nil {
				arrow := ui.Row().Style(s.Shrink(0), s.PaddingStart(dip4), s.Align(s.Center))
				if item.Disabled {
					arrow.Style(s.Opacity(0.4))
				}
				arrow.Children(func() {
					Icon(IconRightOutline, IconColor(tok.Light), IconSizeDIP(19))
				})
			}
		})
		if item.OnClick != nil && !item.Disabled {
			row.Style(s.Pressed(
				s.Background(tok.Border),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(tok.Border),
			))
		}
	})
	guard := item.Disabled
	row.Disabled(guard).DimDisabled(false)
	if item.OnClick != nil && !guard {
		// 可点击行具备 button 语义与键盘激活；读屏名称取自行内标题 / 描述。
		row.Focusable().Role(ui.RoleButton)
		if item.Title != "" {
			row.Label(item.Title)
		}
		row.OnClick(item.OnClick)
		row.OnKey(func(k ui.KeyEvent) bool {
			switch k.Key {
			case ui.KeyEnter, ui.KeySpace:
				item.OnClick()
				return true
			}
			return false
		})
	}
}
