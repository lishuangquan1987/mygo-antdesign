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

// marqueeSpeedPxPerMs 跑马灯线速 50px/s（notice-bar.css 滚动动画的节拍，
// antd-mobile 用 content 滚动速度折算），单位 px/ms。
const marqueeSpeedPxPerMs = float64(0.05)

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

// NoticeBarScroll 内容超宽时跑马灯滚动（antd-mobile 默认即超宽滚动：延迟 2s、
// 速度 50px/s 循环；传 false 关闭，退化为单行裁切）。
func NoticeBarScroll(b bool) NoticeBarOption { return func(c *noticeBarConfig) { c.scroll = b } }

// NoticeBarWrap 多行换行显示（antd-mobile wrap）。
func NoticeBarWrap(b bool) NoticeBarOption { return func(c *noticeBarConfig) { c.wrap = b } }

// NoticeBar 公告栏：
//
//	antmobile.NoticeBar("活动倒计时 3 天")
func NoticeBar(content string, opts ...NoticeBarOption) ui.Element {
	cfg := noticeBarConfig{icon: IconSoundOutline, scroll: true}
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

	visible := ui.NewSignal(true) // true = 显示（此前误名 hidden，语义相反）
	root := ui.Box().Style(s.AlignSelf(s.Stretch))
	root.Children(func() {
		ui.Show(visible, func() {
			var stopMarquee func()
			// 清理挂在可见分支本身：关闭/隐藏会 dispose 这个 owner，跑马灯
			// 定时器随之停止；外层组件的 cleanup 在整条公告销毁前不会跑。
			ui.OnCleanup(func() {
				if stopMarquee != nil {
					stopMarquee()
				}
			})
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
					// 跑马灯：内容超宽时按 antd-mobile 节奏滚动（延迟 2s、线速
					// 50px/s，首轮从 0 滚出左缘，之后从容器右缘滚入并循环）。
					font := tok.FontSize7
					slide := ui.NewAnimated(0, ui.Animation{Duration: time.Second, Ease: ui.Linear})
					var txt ui.Element
					box := ui.Row().Style(
						s.Grow(1), s.Shrink(1),
						s.MinWidth(0),
						s.AlignSelf(s.Stretch),
						s.Align(s.Center),
						s.Overflow(s.Clip),
					)
					box.Children(func() {
						txt = ui.Text(content).Style(
							s.TextColor(fg),
							s.FontSize(font),
							s.SingleLine(true),
							s.Grow(0), s.Shrink(0),
							ui.LivePose(ui.AnimatedPose{X: slide}),
						)
					})
					// started 是闭包布尔：建树时一次性决定是否滚动（尺寸就绪 +
					// 超宽即启动），之后不做运行时跟随——与 antd-mobile 在
					// mount 时决定的行为一致，不是遗漏。
					started := false
					ui.Effect(func() {
						tw := txt.Size().Get().Width
						bw := box.Size().Get().Width
						if tw <= 0 || bw <= 0 || tw <= bw || started {
							return
						}
						started = true
						if ui.Untrack(c.Preferences).ReduceMotion {
							// 减弱动态：内容超出时保持单行裁切，不滚动。
							return
						}
						var timer func()
						stopMarquee = func() {
							if timer != nil {
								timer()
								timer = nil
							}
						}
						var cycle func(fromRight bool, delay time.Duration)
						cycle = func(fromRight bool, delay time.Duration) {
							timer = c.After(delay, func() {
								timer = nil
								if fromRight {
									slide.Jump(bw)
								}
								dist := float64(tw)
								if fromRight {
									dist = float64(bw + tw)
								}
								dur := time.Duration(dist / marqueeSpeedPxPerMs * float64(time.Millisecond))
								slide.Animate(-tw, ui.Animation{Duration: dur, Ease: ui.Linear})
								cycle(true, dur)
							})
						}
						cycle(false, 2*time.Second)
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
							s.MarginEnd(-dip3),
							s.Background(s.Transparent),
							s.Align(s.Center), s.Justify(s.Center),
						)
						closeBtn.Label(loc().Close)
						closeBtn.Children(func() {
							Icon(IconCloseOutline, IconColor(fg), IconSizeDIP(tok.FontSize10))
						})
						closeBtn.OnClick(func() {
							if stopMarquee != nil {
								stopMarquee()
							}
							visible.Set(false)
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
