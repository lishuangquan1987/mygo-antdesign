package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Popup / CenterPopup（antd-mobile v5.43.0 Popup 自建，docs/design/16 §6.6）。
//
// 与 mobile.Sheet 语义不同：Popup 是四向滑出层（top/bottom/left/right），
// CenterPopup 是居中弹出层；body 白底，close 图标 18px Weak 色、内边距 4px、
// 距角 8px。遮罩点击关闭（closeOnMaskClick 默认开）。

// PopupPosition 弹出方向。
type PopupPosition string

const (
	PopupBottom PopupPosition = "bottom"
	PopupTop    PopupPosition = "top"
	PopupLeft   PopupPosition = "left"
	PopupRight  PopupPosition = "right"
	PopupCenter PopupPosition = "center" // CenterPopup
)

// PopupOption 定制弹出层。
type PopupOption func(*popupConfig)

type popupConfig struct {
	position      PopupPosition
	closeOnMask   bool
	showCloseIcon bool
	onClose       func()
}

// PopupPositionOf 设置弹出方向（默认 bottom；center 即 CenterPopup）。
func PopupPositionOf(p PopupPosition) PopupOption { return func(c *popupConfig) { c.position = p } }

// PopupCloseOnMaskClick 点击遮罩关闭（默认开；false 关闭该行为）。
func PopupCloseOnMaskClick(b bool) PopupOption { return func(c *popupConfig) { c.closeOnMask = b } }

// PopupShowCloseIcon 显示右上 / 内侧关闭图标（默认关）。
func PopupShowCloseIcon(b bool) PopupOption { return func(c *popupConfig) { c.showCloseIcon = b } }

// PopupOnClose 关闭回调（遮罩 / 图标 / 应用侧 Set(false) 不触发——与
// antd-mobile 一致，只有用户交互关闭才回调）。
func PopupOnClose(fn func()) PopupOption { return func(c *popupConfig) { c.onClose = fn } }

// Popup 受控弹出层（开合由信号绑定）：
//
//	open := ui.NewSignal(false)
//	antmobile.Popup(open, antmobile.PopupPositionOf(antmobile.PopupBottom),
//	    func() { /* 内容 */ })
func Popup(open *ui.Signal[bool], content func(), opts ...PopupOption) ui.Element {
	if open == nil {
		panic("antmobile.Popup: open signal must not be nil")
	}
	cfg := popupConfig{position: PopupBottom, closeOnMask: true}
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

	ui.Show(open, func() {
		ui.Overlay(func() {
			if cfg.closeOnMask {
				Mask(MaskOnClick(func() {
					open.Set(false)
					if cfg.onClose != nil {
						cfg.onClose()
					}
				}))
			} else {
				Mask()
			}
			body := ui.Column().Style(
				s.Position(s.Absolute),
				s.Background(tok.Background),
				s.AlignSelf(s.Stretch),
			)
			switch cfg.position {
			case PopupBottom:
				body.Style(s.Left(0), s.Right(0), s.Bottom(0), s.Width(s.Fill))
				if cfg.showCloseIcon {
					popupCloseIcon(body, tok, closeSpot{right: sp * 2, top: sp * 2}, open, cfg)
				}
			case PopupTop:
				body.Style(s.Left(0), s.Right(0), s.Top(0), s.Width(s.Fill))
				if cfg.showCloseIcon {
					popupCloseIcon(body, tok, closeSpot{right: sp * 2, bottom: sp * 2}, open, cfg)
				}
			case PopupLeft:
				body.Style(s.Direction(s.Horizontal), s.Left(0), s.Top(0), s.Bottom(0), s.Height(s.Fill))
				if cfg.showCloseIcon {
					popupCloseIcon(body, tok, closeSpot{right: sp * 2, top: sp * 2}, open, cfg)
				}
			case PopupRight:
				body.Style(s.Direction(s.Horizontal), s.Right(0), s.Top(0), s.Bottom(0), s.Height(s.Fill))
				if cfg.showCloseIcon {
					popupCloseIcon(body, tok, closeSpot{left: sp * 2, top: sp * 2}, open, cfg)
				}
			case PopupCenter:
				// 居中形态：全屏透明容器做居中排版，内容包在白色圆角卡片内
				// （antd-mobile 的 center popup body；遮罩仍可见）。
				body.Style(
					s.Background(s.Transparent),
					s.Align(s.Center), s.Justify(s.Center),
					s.Left(0), s.Right(0), s.Top(0), s.Bottom(0),
					s.Width(s.Fill), s.Height(s.Fill),
				)
			}
			if cfg.position == PopupCenter {
				card := ui.Column().Style(
					s.Background(tok.Background),
					s.Radius(tok.RadiusM),
					s.AlignSelf(s.Center),
					s.Shrink(0),
				)
				card.Children(content)
			} else {
				body.Children(content)
			}
		})
	})
	return ui.Box()
}

// closeSpot 关闭图标在弹出体内的方位（DIP 距角 8px，popup.less）。
type closeSpot struct {
	left, right, top, bottom float32
}

// popupCloseIcon 在弹出体内放一个绝对定位的关闭图标（18px Weak 色）。
func popupCloseIcon(body ui.Element, tok *MobileToken, spot closeSpot, open *ui.Signal[bool], cfg popupConfig) {
	attrs := []s.Attr{s.Position(s.Absolute), s.Padding(sp4)}
	switch {
	case spot.right > 0 && spot.top > 0:
		attrs = append(attrs, s.Right(spot.right), s.Top(spot.top))
	case spot.right > 0 && spot.bottom > 0:
		attrs = append(attrs, s.Right(spot.right), s.Bottom(spot.bottom))
	case spot.left > 0 && spot.top > 0:
		attrs = append(attrs, s.Left(spot.left), s.Top(spot.top))
	}
	body.Children(func() {
		icon := ui.ButtonBase().Style(attrs...)
		icon.Children(func() {
			Icon(IconCloseOutline, IconColor(tok.Weak), IconSizeDIP(18))
		})
		icon.OnClick(func() {
			open.Set(false)
			if cfg.onClose != nil {
				cfg.onClose()
			}
		})
	})
}

// sp4 popup.less close-icon padding: 4px（组件基准）。
const sp4 = float32(4)

// CenterPopup 居中弹出层（Popup 的 center 档独立入口，与 antd-mobile 的
// CenterPopup 对应）：
//
//	open := ui.NewSignal(false)
//	antmobile.CenterPopup(open, func() { /* 居中内容 */ })
func CenterPopup(open *ui.Signal[bool], content func(), opts ...PopupOption) ui.Element {
	if open == nil {
		panic("antmobile.CenterPopup: open signal must not be nil")
	}
	all := append([]PopupOption{PopupPositionOf(PopupCenter)}, opts...)
	return Popup(open, content, all...)
}
