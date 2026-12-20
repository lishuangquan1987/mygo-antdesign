package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Card（antd-mobile v5.43.0 Card 自建，docs/design/16 §6.4）。
//
// 视觉规格（card.css）：白底圆角卡片（RadiusM）、左右内边距 12px；标题行
// 上下 12px、标题 15px 粗体行高 1.4、副标题 13px 弱色、extra 13px 主文本色
// 靠右；标题有后续内容时下 0.5px 分隔线；正文区上下 12px；本地扩展页脚
// 上下 12px、上 0.5px 分隔线、15px 弱色；可点击时按压态底色变 Box。

// CardOption 定制卡片。
type CardOption func(*cardConfig)

type cardConfig struct {
	title    string
	subtitle string
	extra    string
	footer   string
	onClick  func()
	label    string
}

// CardTitle 卡片标题（17px 主文本色）。
func CardTitle(text string) CardOption { return func(c *cardConfig) { c.title = text } }

// CardSubtitle 副标题（13px 弱色，标题下一行）。
func CardSubtitle(text string) CardOption { return func(c *cardConfig) { c.subtitle = text } }

// CardExtra 标题行右侧附加内容（15px 弱色）。
func CardExtra(text string) CardOption { return func(c *cardConfig) { c.extra = text } }

// CardFooter 页脚文案（分隔线下方 15px 弱色）。
func CardFooter(text string) CardOption { return func(c *cardConfig) { c.footer = text } }

// CardOnClick 点击回调（整卡可点，按压态底色变 Box）。
func CardOnClick(fn func()) CardOption { return func(c *cardConfig) { c.onClick = fn } }

// CardAriaLabel 无障碍朗读名。
func CardAriaLabel(label string) CardOption { return func(c *cardConfig) { c.label = label } }

// Card 渲染一张卡片，body 为正文区闭包（可为 nil）：
//
//	antmobile.Card(func() { ui.Text("卡片正文") },
//	    antmobile.CardTitle("标题"), antmobile.CardSubtitle("副标题"),
//	    antmobile.CardExtra("更多"), antmobile.CardFooter("更新时间 12:00"))
func Card(body func(), opts ...CardOption) ui.Element {
	cfg := cardConfig{}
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

	card := ui.Column().Style(
		s.AlignSelf(s.Stretch),
		s.Shrink(1),
		s.Background(tok.Background),
		s.Radius(tok.RadiusM),
		s.Padding(0, dip12),
	)
	card.Children(func() {
		if cfg.title != "" || cfg.subtitle != "" || cfg.extra != "" {
			header := ui.Row().Style(
				s.Padding(dip12, 0),
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
				s.Gap(dip8),
				s.AlignSelf(s.Stretch),
			)
			if body != nil || cfg.footer != "" {
				header.Style(s.BorderWidth(0, 0, 0.5, 0), s.BorderColor(tok.Border))
			}
			header.Children(func() {
				col := ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(dip2))
				col.Children(func() {
					if cfg.title != "" {
						ui.Text(cfg.title).Style(
							s.TextColor(tok.Text),
							s.FontSize(tok.FontSize7),
							s.FontWeight(700),
							s.LineHeight(1.4),
						)
					}
					if cfg.subtitle != "" {
						ui.Text(cfg.subtitle).Style(
							s.TextColor(tok.Weak),
							s.FontSize(tok.FontSizeMain),
							s.SingleLine(true),
						)
					}
				})
				if cfg.extra != "" {
					ui.Text(cfg.extra).Style(
						s.TextColor(tok.Text),
						s.FontSize(tok.FontSizeMain),
						s.Shrink(0),
						s.SingleLine(true),
					)
				}
			})
		}
		if body != nil {
			section := ui.Box().Style(
				s.Padding(dip12, 0),
				s.AlignSelf(s.Stretch),
			)
			section.Children(body)
		}
		if cfg.footer != "" {
			footer := ui.Box().Style(
				s.Padding(dip12, 0),
				s.AlignSelf(s.Stretch),
				s.BorderWidth(0.5, 0, 0, 0),
				s.BorderColor(tok.Border),
			)
			footer.Children(func() {
				ui.Text(cfg.footer).Style(
					s.TextColor(tok.Weak),
					s.FontSize(tok.FontSize7),
				)
			})
		}
	})
	guard := cfg.onClick != nil
	if guard {
		card.Focusable().Role(ui.RoleButton)
		card.OnKey(func(k ui.KeyEvent) bool {
			switch k.Key {
			case ui.KeyEnter, ui.KeySpace:
				cfg.onClick()
				return true
			}
			return false
		})
		card.OnClick(cfg.onClick)
		card.Style(s.Pressed(s.Background(tok.Box)))
	}
	if cfg.label != "" {
		card.Label(cfg.label)
	} else if guard {
		for _, name := range []string{cfg.title, cfg.subtitle, cfg.footer} {
			if name != "" {
				card.Label(name)
				break
			}
		}
	}
	return card
}
