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
	hasBg    bool
	bg       s.Color
	radius   float32 // >0 覆盖默认 RadiusM
	bordered bool
	flush    bool
}

// CardTitle 卡片标题（17px 主文本色）。
func CardTitle(text string) CardOption { return func(c *cardConfig) { c.title = text } }

// CardSubtitle 副标题（13px 弱色，标题下一行）。
func CardSubtitle(text string) CardOption { return func(c *cardConfig) { c.subtitle = text } }

// CardExtra 标题行右侧附加内容（15px 弱色）。
func CardExtra(text string) CardOption { return func(c *cardConfig) { c.extra = text } }

// CardFooter 页脚文案（分隔线下方 15px 弱色）。
func CardFooter(text string) CardOption { return func(c *cardConfig) { c.footer = text } }

// CardOnClick 点击回调（整卡可点；默认底色按压态变 Box，自定义 CardBackground
// 时按压态按该底色压暗 8%）。
func CardOnClick(fn func()) CardOption { return func(c *cardConfig) { c.onClick = fn } }

// CardAriaLabel 无障碍朗读名。
func CardAriaLabel(label string) CardOption { return func(c *cardConfig) { c.label = label } }

// CardBackground 覆盖卡片底色（本地扩展；默认 tok.Background）。
// 可用于主色概览卡、强调卡等非白底场景，内容颜色仍由调用方用 token 指定。
func CardBackground(c s.Color) CardOption {
	return func(cfg *cardConfig) { cfg.hasBg, cfg.bg = true, c }
}

// CardRadiusDIP 覆盖卡片圆角（裸 DIP；<=0 保持默认 RadiusM）。
func CardRadiusDIP(dip float32) CardOption { return func(c *cardConfig) { c.radius = dip } }

// CardBordered 是否加 1px 主题描边（默认无描边，与 antd-mobile 一致）。
func CardBordered(b bool) CardOption { return func(c *cardConfig) { c.bordered = b } }

// CardFlush 去掉卡片外层左右内边距与正文区默认 12px 内边距（本地扩展）。
// 传入 true 后正文 / 自绘内容可从卡片边缘开始，由调用方自行设置内边距；
// 适合概览卡、图表卡或需要整块自定义布局的卡片。标题 / 页脚不受影响。
func CardFlush(b bool) CardOption { return func(c *cardConfig) { c.flush = b } }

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
	if cfg.hasBg {
		card.Style(s.Background(cfg.bg))
	}
	if cfg.radius > 0 {
		card.Style(s.Radius(cfg.radius))
	}
	if cfg.bordered {
		card.Style(s.BorderWidth(1), s.BorderColor(tok.Border))
	}
	if cfg.flush {
		// Flush 允许正文从边缘铺满（彩色通栏 / 图片等），必须裁剪到卡片圆角内，
		// 否则子元素会盖住圆角外侧。
		card.Style(s.Padding(0), s.Overflow(s.Clip))
	}
	card.Children(func() {
		if cfg.title != "" || cfg.subtitle != "" || cfg.extra != "" {
			header := ui.Row().Style(
				s.Padding(dip12, 0),
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
				s.Gap(dip8),
				s.AlignSelf(s.Stretch),
			)
			if cfg.flush {
				// Flush 只移除卡片外层左右内边距；标题行自带左右 12px，避免贴边。
				header.Style(s.Padding(dip12, dip12))
			}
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
			if cfg.flush {
				section.Style(s.Padding(0))
			}
			section.Children(body)
		}
		if cfg.footer != "" {
			footer := ui.Box().Style(
				s.Padding(dip12, 0),
				s.AlignSelf(s.Stretch),
				s.BorderWidth(0.5, 0, 0, 0),
				s.BorderColor(tok.Border),
			)
			if cfg.flush {
				footer.Style(s.Padding(dip12, dip12))
			}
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
		pressedBg := tok.Box
		if cfg.hasBg {
			if cfg.bg == s.Transparent {
				pressedBg = overlayBlack(0.08)
			} else {
				pressedBg = darken(cfg.bg, 0.08)
			}
		}
		card.Style(s.Pressed(s.Background(pressedBg)))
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
