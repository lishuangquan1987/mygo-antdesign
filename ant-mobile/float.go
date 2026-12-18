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
	hasMore func() bool
	onLoad  func()
	onRetry func()
}

// InfiniteScrollHasMore 是否还有更多（false 显示「没有更多了」）。
func InfiniteScrollHasMore(fn func() bool) InfiniteScrollOption {
	return func(c *infScrollConfig) { c.hasMore = fn }
}

// InfiniteScrollOnLoad 触底加载回调。
func InfiniteScrollOnLoad(fn func()) InfiniteScrollOption {
	return func(c *infScrollConfig) { c.onLoad = fn }
}

// InfiniteScrollOnRetry 失败重试回调。
func InfiniteScrollOnRetry(fn func()) InfiniteScrollOption {
	return func(c *infScrollConfig) { c.onRetry = fn }
}

// InfiniteScroll 触底加载指示器（放在滚动列表末尾；触底语义由应用结合
// ui.ScrollView.OnScroll 驱动 onLoad）：
//
//	antmobile.InfiniteScroll(antmobile.InfiniteScrollHasMore(func() bool { return more }),
//	    antmobile.InfiniteScrollOnLoad(load))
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
	row := ui.Row().Style(
		s.Padding(sp*4),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(sp*1.5),
		s.AlignSelf(s.Stretch),
	)
	row.Children(func() {
		ui.Dynamic(func() {
			loading := false
			hasMore := true
			if cfg.hasMore != nil {
				hasMore = cfg.hasMore()
			}
			switch {
			case !hasMore:
				ui.Text(loc().InfNoMore).Style(
					s.TextColor(tok.Weak),
					s.FontSize(internal.FontText(tok2Theme(tok), 0.9)),
				)
			default:
				// 加载中 / 触底待加载：文案 + 可选重试。
				loading = true
			}
			_ = loading
			if hasMore {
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

// FloatingBubbleOption 定制悬浮气泡。
type FloatingBubbleOption func(*bubbleConfig)

type bubbleConfig struct {
	icon    func()
	onClick func()
	axis    string // y / both
}

// FloatingBubbleIcon 覆盖气泡图标（默认 主色底 + 白色 Plus 图标）。
func FloatingBubbleIcon(fn func()) FloatingBubbleOption { return func(c *bubbleConfig) { c.icon = fn } }

// FloatingBubbleOnClick 点击回调。
func FloatingBubbleOnClick(fn func()) FloatingBubbleOption {
	return func(c *bubbleConfig) { c.onClick = fn }
}

// bubbleSize 悬浮气泡直径（antd-mobile 48px 组件基准）。
const bubbleSize = float32(48)

// FloatingBubble 悬浮气泡按钮（定位由调用方给绝对坐标；磁吸边缘随
// 拖拽手势，M3 简版先提供点击形态）：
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
	el := ui.ButtonBase().Style(
		s.Width(bubbleSize), s.Height(bubbleSize),
		s.Radius(bubbleSize),
		s.Background(tok.Primary),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Shrink(0),
		s.Shadow(s.BoxShadow{Y: 2, Blur: 8, Spread: 0, Color: s.RGB(0, 0, 0).Alpha(0.15)}),
	)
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
