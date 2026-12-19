package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Popover（antd-mobile v5.43.0 Popover 自建，docs/design/16 §6.6）。
//
// 锚点旁的气泡面板：默认浅色（Background 底 + 0 0 30px rgba(51,51,51,.2)
// 阴影 + 15px 文字，对齐 antd-mobile mode='light'），PopoverDark(true) 切深色
// （黑 75% 底、白字无阴影，mode='dark'）；圆角 RadiusM、内边距 8px 12px、
// 8px 箭头；面板经 MyGo 的 AttachTo 跟随锚点并在空间不足时翻面；点击外部
// 或 Esc 关闭。

// PopoverPlacement 气泡相对锚点的方位。
type PopoverPlacement string

const (
	PopoverBottom PopoverPlacement = "bottom"
	PopoverTop    PopoverPlacement = "top"
	PopoverLeft   PopoverPlacement = "left"
	PopoverRight  PopoverPlacement = "right"
)

// PopoverOption 定制气泡。
type PopoverOption func(*popoverConfig)

type popoverConfig struct {
	content   func()
	placement PopoverPlacement
	arrow     bool
	dark      bool
	onClose   func()
}

// PopoverContent 气泡内容闭包。
func PopoverContent(fn func()) PopoverOption { return func(c *popoverConfig) { c.content = fn } }

// PopoverPlacementOf 气泡方位（默认下方）。
func PopoverPlacementOf(p PopoverPlacement) PopoverOption {
	return func(c *popoverConfig) { c.placement = p }
}

// PopoverArrow 显示指向锚点的箭头（默认开）。
func PopoverArrow(b bool) PopoverOption { return func(c *popoverConfig) { c.arrow = b } }

// PopoverDark 深色气泡（antd-mobile mode='dark'：黑 75% 底、白字、无阴影；默认浅色）。
func PopoverDark(b bool) PopoverOption { return func(c *popoverConfig) { c.dark = b } }

// PopoverOnClose 关闭回调（点击外部 / Esc）。
func PopoverOnClose(fn func()) PopoverOption { return func(c *popoverConfig) { c.onClose = fn } }

// Popover 在锚元素旁显示受控气泡面板（open 由信号绑定）：
//
//	open := ui.NewSignal(false)
//	btn := antmobile.Button("更多", antmobile.ButtonOnClick(func() { open.Set(!open.Peek()) }))
//	antmobile.Popover(btn, open, antmobile.PopoverContent(func() { ui.Text("气泡内容") }))
func Popover(anchor ui.Element, open *ui.Signal[bool], opts ...PopoverOption) ui.Element {
	if open == nil {
		panic("antmobile.Popover: open signal must not be nil")
	}
	cfg := popoverConfig{placement: PopoverBottom, arrow: true}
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

	closePop := func() {
		if open.Peek() {
			open.Set(false)
			if cfg.onClose != nil {
				cfg.onClose()
			}
		}
	}
	// 点击锚点外部关闭（锚点本身由应用切换 open，故不在此关闭）。
	anchor.OnPressOutside(closePop)
	side := ui.SideBottom
	switch cfg.placement {
	case PopoverTop:
		side = ui.SideTop
	case PopoverLeft:
		side = ui.SideLeft
	case PopoverRight:
		side = ui.SideRight
	case PopoverBottom:
	}
	bg := tok.Background // popover default mode=light --background #fff
	panelAttrs := []s.Attr{
		s.Background(bg),
		s.Radius(tok.RadiusM),
		s.Padding(dip8, dip12),
		s.MinWidth(dip32),
		s.FontSize(tok.FontSize7),
		s.TextColor(tok.Text),
		// popover.css .adm-popover-inner: box-shadow 0 0 30px 0 rgba(51,51,51,.2)
		s.Shadow(s.BoxShadow{Blur: 30, Color: popoverLightShadow}),
	}
	if cfg.dark {
		bg = overlayBlack(0.75) // popover-dark --background
		panelAttrs = []s.Attr{
			s.Background(bg),
			s.Radius(tok.RadiusM),
			s.Padding(dip8, dip12),
			s.MinWidth(dip32),
			s.FontSize(tok.FontSize7),
			s.TextColor(tok.TextLightSolid),
		}
	}
	ui.Show(open, func() {
		ui.AttachTo(anchor, ui.Placement{Side: side, Offset: 12}, func(panel ui.Element) {
			panel.Style(panelAttrs...)
			// Esc 关闭（overlay 层快捷键；与注释「点击外部或 Esc 关闭」一致）。
			panel.OverlayShortcut(0, ui.KeyEscape, closePop)
			if cfg.arrow {
				arrow := ui.Box().Style(
					s.Position(s.Absolute),
					s.Width(dip8), s.Height(dip8),
					s.Background(bg),
					s.Rotate(45),
				)
				// 箭头贴在朝向锚点的那条边上。
				switch cfg.placement {
				case PopoverTop:
					arrow.Style(s.Bottom(-dip4), s.Left(dip16))
				case PopoverLeft:
					arrow.Style(s.Right(-dip4), s.Top(dip16))
				case PopoverRight:
					arrow.Style(s.Left(-dip4), s.Top(dip16))
				default:
					arrow.Style(s.Top(-dip4), s.Left(dip16))
				}
			}
			if cfg.content != nil {
				cfg.content()
			}
		})
	})
	return anchor
}
