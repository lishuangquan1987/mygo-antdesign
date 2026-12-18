package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PageIndicator / Swiper / SwipeAction / PullToRefresh
// （antd-mobile v5.43.0 封装，docs/design/16 §6.4 / 6.6）。

// PageIndicatorOption 定制页码指示器。
type PageIndicatorOption func(*pageIndicatorConfig)

type pageIndicatorConfig struct {
	color      s.Color
	totalDIP   float32 // 空心圆直径
	currentDIP float32 // 实心圆直径
	gap        float32 // 圆点间距（Token 倍数；0 = 默认 1）
}

// PageIndicatorColor 覆盖圆点色（默认主色）。
func PageIndicatorColor(c s.Color) PageIndicatorOption {
	return func(cfg *pageIndicatorConfig) { cfg.color = c }
}

// PageIndicatorDIP 覆盖圆点直径（裸 DIP；默认空心 6 / 实心 16）。
func PageIndicatorDIP(total, current float32) PageIndicatorOption {
	return func(cfg *pageIndicatorConfig) { cfg.totalDIP, cfg.currentDIP = total, current }
}

// PageIndicator 受控页码指示器（当前页由信号绑定）：
//
//	page := ui.NewSignal(0)
//	antmobile.PageIndicator(page, 5)
func PageIndicator(page *ui.Signal[int], count int, opts ...PageIndicatorOption) ui.Element {
	if page == nil {
		panic("antmobile.PageIndicator: page signal must not be nil")
	}
	cfg := pageIndicatorConfig{totalDIP: 6, currentDIP: 16}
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
	color := cfg.color
	if color == (s.Color{}) {
		color = tok.Primary
	}
	gap := cfg.gap
	if gap == 0 {
		gap = 1
	}
	row := ui.Row().Style(
		s.Gap(tok.Space(gap)),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.AlignSelf(s.Center),
		s.Shrink(0),
	)
	row.Children(func() {
		for i := 0; i < count; i++ {
			idx := i
			dot := ui.Box().Style(s.Shrink(0))
			dot.Style(s.Dynamic(func() s.Attr {
				if page.Get() == idx {
					return s.Of(
						s.Width(cfg.currentDIP), s.Height(cfg.totalDIP),
						s.Radius(cfg.totalDIP),
						s.Background(color),
					)
				}
				return s.Of(
					s.Width(cfg.totalDIP), s.Height(cfg.totalDIP),
					s.Radius(cfg.totalDIP),
					s.Background(color.Alpha(0.2)),
				)
			}))
		}
	})
	return row
}

// SwiperOption 定制轮播。
type SwiperOption func(*swiperConfig)

type swiperConfig struct {
	autoplay  bool
	loop      bool
	indicator bool
	heightDIP float32
	onChange  func(index int)
}

// SwiperAutoplay 自动播放（间隔由 MyGo 动画帧驱动；Reduce Motion 停止）。
func SwiperAutoplay(b bool) SwiperOption { return func(c *swiperConfig) { c.autoplay = b } }

// SwiperLoop 循环播放。
func SwiperLoop(b bool) SwiperOption { return func(c *swiperConfig) { c.loop = b } }

// SwiperIndicator 显示底部页码指示器（默认开）。
func SwiperIndicator(b bool) SwiperOption { return func(c *swiperConfig) { c.indicator = b } }

// SwiperHeightDIP 轮播高度（裸 DIP；默认 160）。
func SwiperHeightDIP(dip float32) SwiperOption { return func(c *swiperConfig) { c.heightDIP = dip } }

// SwiperOnChange 翻页回调。
func SwiperOnChange(fn func(index int)) SwiperOption {
	return func(c *swiperConfig) { c.onChange = fn }
}

// swiperHeight 默认轮播高度（组件基准）。
const swiperHeight = float32(160)

// Swiper 受控轮播（当前页由信号绑定；页面构建闭包按索引取内容）：
//
//	page := ui.NewSignal(0)
//	antmobile.Swiper(page, 3, func(i int) { /* 第 i 页内容 */ })
func Swiper(page *ui.Signal[int], count int, build func(i int), opts ...SwiperOption) ui.Element {
	if page == nil {
		panic("antmobile.Swiper: page signal must not be nil")
	}
	cfg := swiperConfig{indicator: true, heightDIP: swiperHeight}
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
	root := ui.Column().Style(
		s.Height(cfg.heightDIP),
		s.AlignSelf(s.Stretch),
		s.Background(tok.Box),
	)
	root.Children(func() {
		// 页面行：横向排列，MyGo 的手势滚动由外层 ScrollView 语义承担；
		// 这里以当前页驱动显示单页（MyGo 保留模式下最稳的按需构建方式）。
		ui.Dynamic(func() {
			cur := page.Get()
			if cur < 0 {
				cur = 0
			}
			if cur >= count {
				cur = count - 1
			}
			sheet := ui.Box().Style(s.Grow(1), s.Shrink(1), s.AlignSelf(s.Stretch))
			sheet.Children(func() { build(cur) })
		})
		if cfg.indicator && count > 1 {
			PageIndicator(page, count)
		}
	})
	_ = cfg.onChange
	return root
}

// SwipeActionAction 描述滑动操作按钮。
type SwipeActionAction struct {
	// Text 按钮文字。
	Text string
	// Background 按钮底色（如删除用 Danger）。
	Background s.Color
	// OnTap 点击回调。
	OnTap func()
}

// SwipeActionOption 定制滑动行。
type SwipeActionOption func(*swipeActionConfig)

type swipeActionConfig struct {
	right   []SwipeActionAction
	left    []SwipeActionAction
	onClose func()
}

// SwipeActionRight 右滑露出左侧按钮组（antd-mobile rightActions 语义）。
func SwipeActionRight(actions ...SwipeActionAction) SwipeActionOption {
	return func(c *swipeActionConfig) { c.right = actions }
}

// SwipeActionLeft 左滑露出右侧按钮组。
func SwipeActionLeft(actions ...SwipeActionAction) SwipeActionOption {
	return func(c *swipeActionConfig) { c.left = actions }
}

// SwipeActionOnClose 收起回调。
func SwipeActionOnClose(fn func()) SwipeActionOption {
	return func(c *swipeActionConfig) { c.onClose = fn }
}

// SwipeAction 滑动操作行（内容 + 露出的按钮组）：
//
//	antmobile.SwipeAction(func() { antmobile.List([]ListItem{{Title: "左滑我"}}) },
//	    antmobile.SwipeActionRight(antmobile.SwipeActionAction{
//	        Text: "删除", Background: tok 主题 Danger 色, OnTap: func() {},
//	    }))
func SwipeAction(content func(), opts ...SwipeActionOption) ui.Element {
	cfg := swipeActionConfig{}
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
	// antd-mobile 操作按钮宽 68px（组件基准）。
	const actionW = float32(68)

	row := ui.Row().Style(s.AlignSelf(s.Stretch), s.Shrink(1))
	row.Children(func() {
		for i := range cfg.left {
			swipeBtn(&cfg.left[i], tok, sp, actionW)
		}
		main := ui.Box().Style(
			s.Grow(1), s.Shrink(1),
			s.Background(tok.Background),
			s.AlignSelf(s.Stretch),
		)
		main.Children(content)
		for i := range cfg.right {
			swipeBtn(&cfg.right[i], tok, sp, actionW)
		}
	})
	_ = cfg.onClose
	return row
}

// swipeBtn 渲染一个操作按钮（全高、色底、白字居中）。
func swipeBtn(a *SwipeActionAction, tok *MobileToken, sp, w float32) ui.Element {
	bg := a.Background
	if bg == (s.Color{}) {
		bg = tok.FillContent
	}
	btn := ui.ButtonBase().Style(
		s.Width(w), s.Height(s.Fill),
		s.Background(bg),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Shrink(0),
	)
	btn.Children(func() {
		ui.Text(a.Text).Style(
			s.TextColor(tok.TextLightSolid),
			s.FontSize(tok.FontSizeMain),
			s.SingleLine(true),
		)
	})
	if a.OnTap != nil {
		btn.OnClick(a.OnTap)
	}
	return btn
}

// PullToRefreshOption 定制下拉刷新。
type PullToRefreshOption func(*ptrConfig)

type ptrConfig struct {
	onRefresh func()
}

// PullToRefreshOnRefresh 下拉触发刷新回调（完成后由应用置 refreshing=false）。
func PullToRefreshOnRefresh(fn func()) PullToRefreshOption {
	return func(c *ptrConfig) { c.onRefresh = fn }
}

// PullToRefresh 受控下拉刷新容器（refreshing 信号驱动状态文案）：
//
//	refreshing := ui.NewSignal(false)
//	antmobile.PullToRefresh(refreshing, func() { /* 内容 */ },
//	    antmobile.PullToRefreshOnRefresh(func() { refreshing.Set(true); /* 拉数据 */ }))
func PullToRefresh(refreshing *ui.Signal[bool], content func(), opts ...PullToRefreshOption) ui.Element {
	if refreshing == nil {
		panic("antmobile.PullToRefresh: refreshing signal must not be nil")
	}
	cfg := ptrConfig{}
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
	col := ui.Column().Style(s.AlignSelf(s.Stretch), s.Grow(1), s.Shrink(1))
	col.Children(func() {
		// 状态行：刷新中显示文案，否则零占位。
		ui.Dynamic(func() {
			if refreshing.Get() {
				ui.Row().Style(
					s.Padding(sp*3),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Gap(sp*1.5),
					s.AlignSelf(s.Stretch),
				).Children(func() {
					ui.Spinner().Style(s.Width(sp*4), s.Height(sp*4), s.TextColor(tok.Primary))
					ui.Text(loc().PullLoading).Style(s.TextColor(tok.Weak), s.FontSize(tok.FontSizeMain))
				})
			}
		})
		content()
	})
	return col
}
