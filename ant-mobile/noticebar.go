package antmobile

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NoticeBar（antd-mobile v5.43.0 NoticeBar，docs/design/16 §6.7）。
//
// 视觉规格（notice-bar.css）：默认 Weak 底 / Weak 上下边 / 白字；高 40px、
// 盒模型 border-box、左右 12px；左侧 18px 图标（SoundOutline）右间距 8px；
// 内容区 flex:1 裁切单行 15px；右侧关闭按钮 24×24、margin-right -3px、
// 18px 图标。NoticeBarColor 覆盖时按自定义主题色淡化底 / 描边 + 该色字与
// 图标。wrap 模式（NoticeBarScroll 以外的多行形态）按 8px 上下内边距 /
// 22px 行高。点击关闭按钮隐藏整条并触发回调。

// NoticeBarOption 定制公告栏。
type NoticeBarOption func(*noticeBarConfig)

type noticeBarConfig struct {
	icon     string
	color    s.Color
	closable bool
	onClick  func()
	onClose  func()
	scroll   bool
	wrap     bool
}

// NoticeBarIcon 覆盖左侧图标（默认 SoundOutline）。
func NoticeBarIcon(svg string) NoticeBarOption { return func(c *noticeBarConfig) { c.icon = svg } }

// NoticeBarColor 覆盖主题色（自定义背景淡化 + 文字/图标色）。
func NoticeBarColor(c s.Color) NoticeBarOption { return func(cfg *noticeBarConfig) { cfg.color = c } }

// NoticeBarClosable 显示右侧关闭按钮。
func NoticeBarClosable(b bool) NoticeBarOption { return func(c *noticeBarConfig) { c.closable = b } }

// NoticeBarOnClick 点击回调（整条公告栏）。
func NoticeBarOnClick(fn func()) NoticeBarOption { return func(c *noticeBarConfig) { c.onClick = fn } }

// NoticeBarOnClose 点击关闭按钮回调（隐藏整条并触发；未设置时回退到 OnClick）。
func NoticeBarOnClose(fn func()) NoticeBarOption { return func(c *noticeBarConfig) { c.onClose = fn } }

// NoticeBarScroll 内容超宽时跑马灯滚动（antd-mobile 默认延迟 2s、速度 50px/s，
// 超宽后循环滚动；静态关闭时为单行裁切）。
func NoticeBarScroll(b bool) NoticeBarOption { return func(c *noticeBarConfig) { c.scroll = b } }

// NoticeBarWrap 多行换行显示（antd-mobile wrap）。
func NoticeBarWrap(b bool) NoticeBarOption { return func(c *noticeBarConfig) { c.wrap = b } }

// NoticeBar 公告栏：
//
//	antmobile.NoticeBar("活动倒计时 3 天")
func NoticeBar(content string, opts ...NoticeBarOption) ui.Element {
	cfg := noticeBarConfig{icon: IconSoundOutline}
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
	bg, border, fg := tok.Weak, tok.Weak, tok.TextLightSolid
	if cfg.color != (s.Color{}) {
		// 自定义色：淡化底（12%）+ 20% 描边 + 原色文字/图标。
		bg = cfg.color.Alpha(0.12)
		border = cfg.color.Alpha(0.2)
		fg = cfg.color
	}

	hidden := ui.NewSignal(true)
	root := ui.Box().Style(s.AlignSelf(s.Stretch))
	root.Children(func() {
		ui.Dynamic(func() {
			if !hidden.Get() {
				return
			}
			bar := ui.Row().Style(
				s.AlignSelf(s.Stretch),
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
				s.Padding(0, dip12),
				s.Background(bg),
				s.BorderWidth(1, 0, 1, 0),
				s.BorderColor(border),
			)
			if cfg.wrap {
				bar.Style(s.Height(s.Auto), s.Padding(dip8, dip12), s.Align(s.Start))
			} else {
				bar.Style(s.Height(dip40))
			}
			bar.Children(func() {
				left := ui.Row().Style(s.Shrink(0), s.PaddingEnd(dip8))
				left.Children(func() {
					Icon(cfg.icon, IconColor(fg), IconSizeDIP(18))
				})
				if cfg.scroll && !cfg.wrap {
					// 跑马灯：内容超宽时按 antd-mobile 节奏滚动（2s 延迟、50px/s，
					// 首轮从 0 滚到 -文本宽，之后从容器右缘滚入并循环）。
					marquee := ui.Box().Style(
						s.Grow(1), s.Shrink(1),
						s.MinWidth(0),
						s.AlignSelf(s.Stretch),
						s.Overflow(s.Clip),
					)
					font := tok.FontSize7
					var startMS int64
					marquee.Draw(func(p *ui.Painter, r ui.Rect) {
						if r.W <= 0 || r.H <= 0 {
							return
						}
						line := p.ShapeText(content, s.FontSize(font), 0)
						tw := line.Width
						y := r.Y + (r.H-line.Height)/2
						offset := float32(0)
						if tw > r.W && !p.ReduceMotion() {
							now := p.Now().UnixMilli()
							if startMS == 0 {
								startMS = now
							}
							elapsed := now - startMS
							p.RepaintAfter(16 * time.Millisecond)
							if elapsed > 2000 {
								t1 := float64(tw) / 0.05 // ms：首轮距离 tw、速度 50px/s
								e := float64(elapsed - 2000)
								if e < t1 {
									offset = -float32(tw * float32(e/t1))
								} else {
									t2 := float64(r.W+tw) / 0.05
									r2 := e - t1
									r2 = r2 - float64(int64(r2/t2))*t2
									offset = r.W - float32((float64(r.W+tw))*r2/t2)
								}
							}
						}
						p.Clip(r, 0, func() {
							p.Text(line, r.X+offset, y, fg)
						})
					})
				} else {
					contentBox := ui.Row().Style(
						s.Grow(1), s.Shrink(1),
						s.MinWidth(0),
						s.Overflow(s.Clip),
						s.Align(s.Center),
					)
					contentBox.Children(func() {
						txt := ui.Text(content).Style(
							s.TextColor(fg),
							s.FontSize(tok.FontSize7),
						)
						if cfg.wrap {
							txt.Style(s.LineHeight(22.0 / 15.0))
						} else {
							txt.Style(s.SingleLine(true))
						}
					})
				}
				if cfg.closable {
					right := ui.Row().Style(s.Shrink(0), s.PaddingStart(dip12), s.Align(s.Center))
					right.Children(func() {
						closeBtn := ui.ButtonBase().Style(
							s.Width(dip24), s.Height(dip24),
							s.MarginEnd(-3),
							s.Background(s.Transparent),
							s.Align(s.Center), s.Justify(s.Center),
						)
						closeBtn.Label(loc().Close)
						closeBtn.Children(func() {
							Icon(IconCloseOutline, IconColor(fg), IconSizeDIP(tok.FontSize10))
						})
						closeBtn.OnClick(func() {
							hidden.Set(false)
							if cfg.onClose != nil {
								cfg.onClose()
							} else if cfg.onClick != nil {
								cfg.onClick()
							}
						})
					})
				}
			})
			if cfg.onClick != nil {
				bar.OnClick(cfg.onClick)
			}
		})
	})
	return root
}
