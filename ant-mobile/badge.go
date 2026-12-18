package antmobile

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Badge（antd-mobile v5.43.0 Badge 自建，docs/design/16 §6.7；ui 包没有
// Badge 构造函数）。
//
// 视觉规格（badge.less / badge.tsx）：全圆角胶囊、底色 Highlight（默认即
// Danger）、内容字号第 1 档（9px）行高 12px、内边距 1px 4px、白字；
// 无内容（content 为 dot）时 10px 圆点；有 children 时徽标绝对定位在
// 右上角（translate(50%,-50%)）。overflow 数字走 antd 的惯例由调用方
// 预格式化（antd-mobile 同样直接显示 content 字符串）。

// BadgeDot 是 Badge 的「无内容圆点」标记。
type BadgeDot struct{ _ byte }

// BadgeOption 定制徽标。
type BadgeOption func(*badgeConfig)

type badgeConfig struct {
	color    s.Color // 零值 = Highlight
	bordered bool
	dot      bool
}

// BadgeColor 覆盖徽标底色（默认 Highlight，即主题的 Danger）。
func BadgeColor(c s.Color) BadgeOption { return func(cfg *badgeConfig) { cfg.color = c } }

// BadgeBordered 徽标加 1px 白描边（badge-bordered，浮在图片上时用）。
func BadgeBordered(b bool) BadgeOption { return func(cfg *badgeConfig) { cfg.bordered = b } }

// badgeElement 渲染徽标本体（content 为空 = 圆点）。
func badgeElement(content string, cfg badgeConfig, standalone bool) ui.Element {
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	sp := float32(4)
	color := tok.Highlight
	if cfg.color != (s.Color{}) {
		color = cfg.color
	}
	el := ui.Box().Style(
		s.Background(color),
		s.Radius(100),
		s.Align(s.Center),
		s.Justify(s.Center),
	)
	if cfg.bordered {
		el.Style(s.BorderWidth(1), s.BorderColor(s.RGB(255, 255, 255)))
	}
	if content == "" {
		// 圆点：10px（badge-dot）。
		el.Style(s.Width(10), s.Height(10), s.Radius(5))
	} else {
		// 内容：min-width 8、padding 1px 4px、字号 9 行高 12（badge-content）。
		el.Style(
			s.Padding(sp/4, sp),
			s.MinWidth(8),
		)
		el.Children(func() {
			font := tok.FontSize(1)
			ui.Text(content).Style(
				s.TextColor(tokTextLightSolid(tok)),
				s.FontSize(font),
				s.SingleLine(true),
			)
		})
	}
	_ = standalone
	return el
}

// Badge 独立徽标（无锚元素）：
//
//	antmobile.Badge("5")
//	antmobile.Badge("") // 圆点
func Badge(content string, opts ...BadgeOption) ui.Element {
	cfg := badgeConfig{}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	return badgeElement(content, cfg, true)
}

// BadgeOn 把徽标钉在锚元素右上角（antd-mobile children + fixed）。anchor
// 作为内容闭包传入（MyGo 视图惯例），徽标本体绝对定位、不占布局：
//
//	antmobile.BadgeOn("3", func() { antmobile.Icon(antmobile.IconAppOutline) })
func BadgeOn(content string, anchor func(), opts ...BadgeOption) ui.Element {
	cfg := badgeConfig{}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	wrapper := ui.Box().Style(s.Position(s.Relative), s.ZIndex(1))
	wrapper.Children(func() {
		host := ui.Row()
		host.Children(anchor)
		badge := badgeElement(content, cfg, false)
		badge.Style(s.Position(s.Absolute), s.Right(-5), s.Top(-5), s.Shrink(0))
	})
	return wrapper
}

// BadgeCount 数字徽标的便捷包装（strconv.Itoa）。
func BadgeCount(n int, opts ...BadgeOption) ui.Element {
	return Badge(strconv.Itoa(n), opts...)
}

// BadgeCountOn 数字徽标钉在锚元素上。
func BadgeCountOn(n int, anchor func(), opts ...BadgeOption) ui.Element {
	return BadgeOn(strconv.Itoa(n), anchor, opts...)
}
