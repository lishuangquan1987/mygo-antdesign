package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Popover（antd-mobile v5.43.0 Popover 自建，docs/design/16 §6.6）。
//
// 锚点旁的气泡面板：默认深色底（主文本色作深底、页面底色作反色文字，
// 跟随亮/暗主题反相）、圆角 RadiusM、阴影、顶部/对应侧箭头；面板经
// MyGo 的 AttachTo 跟随锚点并在空间不足时翻面；点击外部或 Esc 关闭。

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
	sp := tok.Spacing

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
	ui.Show(open, func() {
		ui.AttachTo(anchor, ui.Placement{Side: side, Offset: sp * 2}, func(panel ui.Element) {
			panel.Style(
				s.Background(tok.Text),
				s.Radius(tok.RadiusM),
				s.Padding(sp*2.5, sp*3),
				s.Shadow(s.BoxShadow{Y: 6, Blur: 16, Spread: 0, Color: s.RGB(0, 0, 0).Alpha(0.18)}),
				s.MaxWidth(240),
			)
			// Esc 关闭（overlay 层快捷键；与注释「点击外部或 Esc 关闭」一致）。
			panel.OverlayShortcut(0, ui.KeyEscape, closePop)
			if cfg.arrow {
				arrow := ui.Box().Style(
					s.Position(s.Absolute),
					s.Width(sp*2.5), s.Height(sp*2.5),
					s.Background(tok.Text),
					s.Rotate(45),
				)
				// 箭头贴在朝向锚点的那条边上。
				switch cfg.placement {
				case PopoverTop:
					arrow.Style(s.Bottom(-sp*1.25), s.Left(sp*4))
				case PopoverLeft:
					arrow.Style(s.Right(-sp*1.25), s.Top(sp*4))
				case PopoverRight:
					arrow.Style(s.Left(-sp*1.25), s.Top(sp*4))
				default:
					arrow.Style(s.Top(-sp*1.25), s.Left(sp*4))
				}
			}
			if cfg.content != nil {
				cfg.content()
			}
		})
	})
	return anchor
}
