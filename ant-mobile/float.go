package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// InfiniteScroll / FloatingBubble / Dropdown（antd-mobile v5.43.0 M3，
// docs/design/16 §6.4 / 6.8）。

// InfiniteScrollOption 定制无限滚动。
type InfiniteScrollOption func(*infScrollConfig)

type infScrollConfig struct {
	hasMore  func() bool
	hasMoreS *ui.Signal[bool]
	onLoad   func()
	onRetry  func()
	loading  *ui.Signal[bool]
	failed   *ui.Signal[bool]
}

// InfiniteScrollHasMore 是否还有更多（false 显示「没有更多了」）。
func InfiniteScrollHasMore(fn func() bool) InfiniteScrollOption {
	return func(c *infScrollConfig) { c.hasMore = fn }
}

// InfiniteScrollHasMoreSignal 用信号驱动「是否还有更多」：信号变化时自动
// 重算三态（false 显示「没有更多了」并停止触底加载）。与 InfiniteScrollHasMore
// 同时提供时以信号为准。
func InfiniteScrollHasMoreSignal(more *ui.Signal[bool]) InfiniteScrollOption {
	return func(c *infScrollConfig) { c.hasMoreS = more }
}

// InfiniteScrollOnLoad 触底加载回调。
func InfiniteScrollOnLoad(fn func()) InfiniteScrollOption {
	return func(c *infScrollConfig) { c.onLoad = fn }
}

// InfiniteScrollOnRetry 失败重试回调。
func InfiniteScrollOnRetry(fn func()) InfiniteScrollOption {
	return func(c *infScrollConfig) { c.onRetry = fn }
}

// InfiniteScrollLoading 加载中信号（true 时显示加载指示并抑制重复触发；
// 置回 false 后若仍处于视口内会再次触发 OnLoad）。
func InfiniteScrollLoading(loading *ui.Signal[bool]) InfiniteScrollOption {
	return func(c *infScrollConfig) { c.loading = loading }
}

// InfiniteScrollFailed 加载失败信号（true 时显示失败文案与重试按钮；
// 点击重试清为 false 并触发 OnRetry，随后再次 OnLoad）。
func InfiniteScrollFailed(failed *ui.Signal[bool]) InfiniteScrollOption {
	return func(c *infScrollConfig) { c.failed = failed }
}

// InfiniteScroll 列表尾部加载指示器（放进滚动列表末尾；经 InView 观察自身
// 进入视口触发 OnLoad，底部预留 60 DIP 提前量）：
//
//	loading := ui.NewSignal(false)
//	antmobile.InfiniteScroll(
//	    antmobile.InfiniteScrollHasMore(func() bool { return more() }),
//	    antmobile.InfiniteScrollOnLoad(load),
//	    antmobile.InfiniteScrollLoading(loading))
func InfiniteScroll(opts ...InfiniteScrollOption) ui.Element {
	cfg := infScrollConfig{}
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
	more := func() bool {
		if cfg.hasMoreS != nil {
			return cfg.hasMoreS.Get()
		}
		if cfg.hasMore != nil {
			return cfg.hasMore()
		}
		return true
	}
	row := ui.Row().Style(
		s.Padding(sp*4),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(sp*1.5),
		s.AlignSelf(s.Stretch),
		s.MinHeight(sp*10),
	)
	if cfg.onLoad != nil {
		inView := row.InView(ui.InViewOptions{Margin: s.Edges{Bottom: infiniteScrollMargin}})
		ui.Watch(func() bool {
			if !inView.Get() {
				return false
			}
			if cfg.loading != nil && cfg.loading.Get() {
				return false
			}
			if cfg.failed != nil && cfg.failed.Get() {
				return false
			}
			if !more() {
				return false
			}
			return true
		}, func(v, _ bool) {
			if v {
				cfg.onLoad()
			}
		})
	}
	row.Children(func() {
		ui.Dynamic(func() {
			failed := cfg.failed != nil && cfg.failed.Get()
			hasMore := more()
			switch {
			case failed:
				ui.Text(loc().InfFailed).Style(
					s.TextColor(tok.Weak),
					s.FontSize(tok.FontSizeMain),
				)
				retry := ui.ButtonBase().Style(
					s.Background(s.Transparent),
					s.Padding(sp*0.5, sp*2),
					s.Shrink(0),
				)
				retry.Children(func() {
					ui.Text(loc().InfRetry).Style(
						s.TextColor(tok.Primary),
						s.FontSize(tok.FontSizeMain),
					)
				})
				retry.OnClick(func() {
					if cfg.failed != nil {
						cfg.failed.Set(false)
					}
					if cfg.onRetry != nil {
						cfg.onRetry()
					}
				})
			case !hasMore:
				ui.Text(loc().InfNoMore).Style(
					s.TextColor(tok.Weak),
					s.FontSize(internal.FontText(tok2Theme(tok), 0.9)),
				)
			default:
				ui.Spinner().Style(s.Width(sp*3.5), s.Height(sp*3.5), s.TextColor(tok.Primary))
				ui.Text(loc().InfLoading).Style(
					s.TextColor(tok.Weak),
					s.FontSize(internal.FontText(tok2Theme(tok), 0.9)),
				)
			}
		})
	})
	return row
}

// infiniteScrollMargin 触底触发提前量（DIP；距视口底部进入即触发）。
const infiniteScrollMargin = float32(60)

// FloatingBubbleOption 定制悬浮气泡。
type FloatingBubbleOption func(*bubbleConfig)

type bubbleConfig struct {
	icon    func()
	onClick func()
}

// FloatingBubbleIcon 覆盖气泡图标（默认 主色底 + 白色 Plus 图标）。
func FloatingBubbleIcon(fn func()) FloatingBubbleOption { return func(c *bubbleConfig) { c.icon = fn } }

// FloatingBubbleOnClick 点击回调。
func FloatingBubbleOnClick(fn func()) FloatingBubbleOption {
	return func(c *bubbleConfig) { c.onClick = fn }
}

// bubbleSize 悬浮气泡直径（antd-mobile 组件基准 48px）。
const bubbleSize = float32(48)

// FloatingBubble 可拖拽悬浮气泡按钮（按住拖动，松手吸附到窗口左右边缘，
// 垂直位置保持；视觉偏移不参与布局，调用方按绝对坐标摆放初始位置）：
//
//	antmobile.FloatingBubble(antmobile.FloatingBubbleOnClick(func() {}))
func FloatingBubble(opts ...FloatingBubbleOption) ui.Element {
	cfg := bubbleConfig{}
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
	sizeReader := c.Size()

	offX := ui.NewSignal(float32(0))
	offY := ui.NewSignal(float32(0))
	dragging := ui.NewSignal(false)
	var startWin, startOff ui.Point
	el := ui.ButtonBase().Style(
		s.Width(bubbleSize), s.Height(bubbleSize),
		s.Radius(bubbleSize),
		s.Background(tok.Primary),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Shrink(0),
		s.Shadow(s.BoxShadow{Y: 2, Blur: 8, Spread: 0, Color: s.RGB(0, 0, 0).Alpha(0.15)}),
	)
	el.Style(s.Dynamic(func() s.Attr {
		return s.Of(s.X(offX.Get()), s.Y(offY.Get()))
	}))
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			startWin = ev.Window
			startOff = ui.Point{X: offX.Peek(), Y: offY.Peek()}
			dragging.Set(true)
		case ui.PointerMove:
			if !dragging.Peek() {
				return
			}
			offX.Set(startOff.X + ev.Window.X - startWin.X)
			offY.Set(startOff.Y + ev.Window.Y - startWin.Y)
		case ui.PointerRelease, ui.PointerCancel:
			if !dragging.Peek() {
				return
			}
			dragging.Set(false)
			if ev.Kind != ui.PointerRelease {
				return
			}
			// 磁吸：按当前视觉矩形吸附到左 / 右边缘（留 8 DIP 边距）。
			b := el.Bounds()
			win := sizeReader.Get().Width
			const margin = float32(8)
			if b.X+b.W/2 < win/2 {
				offX.Set(offX.Peek() - (b.X - margin))
			} else {
				offX.Set(offX.Peek() + (win - margin - (b.X + b.W)))
			}
		}
	})
	el.Children(func() {
		if cfg.icon != nil {
			cfg.icon()
			return
		}
		Icon(IconAddOutline, IconColor(tok.TextLightSolid), IconSizeDIP(sp*6))
	})
	if cfg.onClick != nil {
		el.OnClick(cfg.onClick)
	}
	return el
}

// DropdownOption 定制下拉菜单。
type DropdownOption func(*dropdownConfig)

type dropdownConfig struct {
	options  []string
	onSelect func(index int)
}

// DropdownOptions 菜单项。
func DropdownOptions(items []string) DropdownOption {
	return func(c *dropdownConfig) { c.options = items }
}

// DropdownOnSelect 选中回调（参数为索引）。
func DropdownOnSelect(fn func(index int)) DropdownOption {
	return func(c *dropdownConfig) { c.onSelect = fn }
}

// Dropdown 受控下拉菜单（展开由信号绑定；锚元素由调用方给）：
//
//	open := ui.NewSignal(false)
//	antmobile.Dropdown(open, func() { antmobile.Button("筛选", ...) },
//	    antmobile.DropdownOptions([]string{"全部", "进行中", "已完成"}))
func Dropdown(open *ui.Signal[bool], anchor func(), opts ...DropdownOption) ui.Element {
	if open == nil {
		panic("antmobile.Dropdown: open signal must not be nil")
	}
	cfg := dropdownConfig{}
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

	host := ui.Column().Style(s.AlignSelf(s.Start), s.Position(s.Relative))
	host.Children(func() {
		anchor()
		// 弹出面板：锚下方绝对定位（应用可用 PopupPositionOf 自定义复杂场景）。
		ui.Show(open, func() {
			ui.Overlay(func() {
				Mask(MaskOnClick(func() { open.Set(false) }))
				panel := ui.Column().Style(
					s.Position(s.Absolute), s.Top(sp*8), s.Left(sp*2),
					s.MinWidth(120),
					s.Background(tok.Background),
					s.Radius(tok.RadiusM),
					s.Shadow(s.BoxShadow{Y: 6, Blur: 16, Spread: 0, Color: s.RGB(0, 0, 0).Alpha(0.15)}),
					s.Shrink(0),
				)
				panel.Children(func() {
					for i, label := range cfg.options {
						idx := i
						item := ui.ButtonBase().Style(
							s.Padding(sp*3, sp*4),
							s.Background(s.Transparent),
							s.AlignSelf(s.Stretch),
							s.Pressed(s.Background(tok.Border)),
						)
						item.Children(func() {
							ui.Text(label).Style(s.TextColor(tok.Text), s.FontSize(tok.FontSizeMain), s.SingleLine(true))
						})
						item.OnClick(func() {
							open.Set(false)
							if cfg.onSelect != nil {
								cfg.onSelect(idx)
							}
						})
					}
				})
			})
		})
	})
	return host
}
