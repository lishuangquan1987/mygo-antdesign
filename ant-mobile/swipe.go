package antmobile

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mobile "github.com/egoist/mygo/ui/mobile"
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

// swiperAutoplayInterval 自动播放间隔（antd-mobile 默认 3000ms）。
const swiperAutoplayInterval = 3 * time.Second

// Swiper 受控轮播（当前页由信号绑定；页面构建闭包按索引取内容；手指横滑
// 翻页由 mobile.PageView 承担，PageIndicator 悬浮在底部）：
//
//	page := ui.NewSignal(0)
//	antmobile.Swiper(page, 3, func(i int) { /* 第 i 页内容 */ },
//	    antmobile.SwiperAutoplay(true))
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
	sp := tok.Spacing

	root := ui.Column().Style(
		s.Height(cfg.heightDIP),
		s.AlignSelf(s.Stretch),
		s.Background(tok.Box),
		s.Position(s.Relative),
	)
	root.Children(func() {
		pv := mobile.PageView(page, count, build).Style(s.Grow(1), s.Shrink(1), s.AlignSelf(s.Stretch))
		_ = pv
		if cfg.indicator && count > 1 {
			ui.Row().Style(
				s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(sp*2),
				s.Justify(s.Center),
			).Children(func() {
				PageIndicator(page, count)
			})
		}
	})
	if cfg.onChange != nil && count > 0 {
		first := true
		ui.Watch(page.Get, func(v, prev int) {
			if first {
				first = false
				return
			}
			if v != prev {
				cfg.onChange(v)
			}
		})
	}
	if cfg.autoplay && count > 1 {
		var cancel func()
		var schedule func()
		stop := func() {
			if cancel != nil {
				cancel()
				cancel = nil
			}
		}
		schedule = func() {
			cancel = c.After(swiperAutoplayInterval, func() {
				cancel = nil
				if ui.Untrack(c.Preferences).ReduceMotion {
					return // 减弱动态：不自动翻页
				}
				cur := page.Peek()
				next := cur + 1
				if next >= count {
					if !cfg.loop {
						return
					}
					next = 0
				}
				page.Set(next)
				schedule()
			})
		}
		ui.OnCleanup(stop)
		schedule()
	}
	return root
}

// SwipeActionAction 描述滑动操作按钮。
type SwipeActionAction struct {
	// Text 按钮文字。
	Text string
	// Icon 按钮图标（包内 SVG 常量，可选；有图标时图标在文案上方）。
	Icon string
	// Background 按钮底色（零值 = 主题主色；如需 Danger 传 tok 的 Danger）。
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

// SwipeActionRight 左侧滑露出的按钮组（antd-mobile rightActions 语义）。
func SwipeActionRight(actions ...SwipeActionAction) SwipeActionOption {
	return func(c *swipeActionConfig) { c.right = actions }
}

// SwipeActionLeft 右侧滑露出的按钮组（antd-mobile leftActions 语义）。
func SwipeActionLeft(actions ...SwipeActionAction) SwipeActionOption {
	return func(c *swipeActionConfig) { c.left = actions }
}

// SwipeActionOnClose 动作点击后收起回调。
func SwipeActionOnClose(fn func()) SwipeActionOption {
	return func(c *swipeActionConfig) { c.onClose = fn }
}

// SwipeAction 滑动操作行（复用 mobile.SwipeRow：手指横滑露出按钮、松手
// 回弹吸附；点击内容区收起）：
//
//	antmobile.SwipeAction(func() { antmobile.List([]antmobile.ListItem{{Title: "左滑我"}}) },
//	    antmobile.SwipeActionRight(antmobile.SwipeActionAction{Text: "删除", OnTap: func() {}}))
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
	convert := func(actions []SwipeActionAction) []mobile.SwipeAction {
		out := make([]mobile.SwipeAction, len(actions))
		for i := range actions {
			a := &actions[i]
			bg := a.Background
			if bg == (s.Color{}) {
				bg = tok.Primary // mobile.SwipeRow 的零值会落到 style.Palette.Accent
			}
			m := mobile.SwipeAction{Label: a.Text, Color: bg, OnTap: a.OnTap}
			if a.Icon != "" {
				if svg, ok := parseSVG(a.Icon); ok {
					m.Icon = svg
				}
			}
			if cfg.onClose != nil {
				tap := a.OnTap
				closeFn := cfg.onClose
				m.OnTap = func() {
					if tap != nil {
						tap()
					}
					closeFn()
				}
			}
			out[i] = m
		}
		return out
	}
	o := mobile.SwipeOptions{
		Leading:  convert(cfg.left),
		Trailing: convert(cfg.right),
	}
	return mobile.SwipeRow(nil, o, content)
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
