package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// NoticeBar（antd-mobile v5.43.0 NoticeBar 自建，docs/design/16 §6.7）。
//
// 视觉规格（notice-bar.less）：Wathet 底、主色图标与内容、圆角 4px、
// 内边距 8px 12px；左侧公告图标、右侧可关闭。

// NoticeBarOption 定制公告栏。
type NoticeBarOption func(*noticeBarConfig)

type noticeBarConfig struct {
	icon     string
	color    s.Color
	closable bool
	onClick  func()
	// scroll 内容超宽时跑马灯滚动（视觉基线走截图；静态实现为单行截断）。
	scroll bool
}

// NoticeBarIcon 覆盖左侧图标（默认 InformationCircleOutline）。
func NoticeBarIcon(svg string) NoticeBarOption { return func(c *noticeBarConfig) { c.icon = svg } }

// NoticeBarColor 覆盖主题色（默认 Primary：底用 Wathet 淡化）。
func NoticeBarColor(c s.Color) NoticeBarOption { return func(cfg *noticeBarConfig) { cfg.color = c } }

// NoticeBarClosable 显示右侧关闭按钮。
func NoticeBarClosable(b bool) NoticeBarOption { return func(c *noticeBarConfig) { c.closable = b } }

// NoticeBarOnClick 点击回调。
func NoticeBarOnClick(fn func()) NoticeBarOption { return func(c *noticeBarConfig) { c.onClick = fn } }

// NoticeBarScroll 内容超宽时跑马灯滚动。
func NoticeBarScroll(b bool) NoticeBarOption { return func(c *noticeBarConfig) { c.scroll = b } }

// NoticeBar 公告栏：
//
//	antmobile.NoticeBar("活动倒计时 3 天")
func NoticeBar(content string, opts ...NoticeBarOption) ui.Element {
	cfg := noticeBarConfig{icon: IconInformationCircleOutline}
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
	accent := cfg.color
	if accent == (s.Color{}) {
		accent = tok.Primary
	}

	row := ui.Row().Style(
		s.Gap(sp*2),
		s.Align(s.Center),
		s.Padding(sp*2, sp*3),
		s.Radius(tok.RadiusS),
		s.Background(tok.Wathet),
		s.AlignSelf(s.Stretch),
		s.Shrink(1),
	)
	row.Children(func() {
		Icon(cfg.icon, IconColor(accent), IconSizeDIP(tok.FontSize(7)))
		ui.Text(content).Style(
			s.TextColor(tok.Text),
			s.FontSize(internal.FontText(tok2Theme(tok), 1.0)),
			s.Shrink(1),
			s.Grow(1),
			s.SingleLine(true),
		)
		if cfg.closable {
			// 关闭按钮：点击整条移除由应用状态驱动；这里回调通知。
			closeBtn := ui.ButtonBase().Style(s.Background(s.Transparent), s.Shrink(0), s.Padding(sp*0.5))
			closeBtn.Children(func() {
				Icon(IconCloseOutline, IconColor(accent), IconSizeDIP(tok.FontSize(7)))
			})
			closeBtn.OnClick(func() {
				if cfg.onClick != nil {
					cfg.onClick()
				}
			})
		}
	})
	if cfg.onClick != nil {
		row.OnClick(cfg.onClick)
	}
	return row
}
