package antmobile

import (
	"fmt"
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
}

// PageIndicatorColor 覆盖圆点色（默认主色）。
func PageIndicatorColor(c s.Color) PageIndicatorOption {
	return func(cfg *pageIndicatorConfig) { cfg.color = c }
}

// PageIndicatorDIP 覆盖圆点直径（裸 DIP；默认普通 3 / 激活 13）。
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
	cfg := pageIndicatorConfig{totalDIP: 3, currentDIP: 13}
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
	activeColor := cfg.color
	inactiveColor := tok.Light
	if activeColor == (s.Color{}) {
		activeColor = tok.Primary
	} else {
		inactiveColor = activeColor.Alpha(0.5)
	}
	const dotGap = float32(3)    // page-indicator.css --dot-spacing: 3px
	const dotRadius = float32(1) // --dot-border-radius: 1px
	row := ui.Row().Style(
		s.Gap(dotGap),
		s.Align(s.Center),
		s.AlignSelf(s.Start),
		s.Shrink(0),
	).Role(ui.RoleStatus).Label(func() string {
		if count <= 0 {
			return ""
		}
		cur := clampInt(page.Get(), 0, count-1)
		return fmt.Sprintf(loc().PageIndicatorFormat, cur+1, count)
	})
	row.Children(func() {
		for i := 0; i < count; i++ {
			idx := i
			dot := ui.Box().Style(s.Shrink(0))
			dot.Style(s.Dynamic(func() s.Attr {
				if page.Get() == idx {
					return s.Of(
						s.Width(cfg.currentDIP), s.Height(cfg.totalDIP),
						s.Radius(dotRadius),
						s.Background(activeColor),
					)
				}
				return s.Of(
					s.Width(cfg.totalDIP), s.Height(cfg.totalDIP),
					s.Radius(dotRadius),
					s.Background(inactiveColor),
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
		mobile.PageView(page, count, build).Style(s.Grow(1), s.Shrink(1), s.AlignSelf(s.Stretch))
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
	// Background 按钮底色（零值 = antd-mobile 默认 light，即主题 Light 色）。
	Background s.Color
	// OnTap 点击回调。
	OnTap func()
}

// SwipeActionOption 定制滑动行。
type SwipeActionOption func(*swipeActionConfig)

type swipeActionConfig struct {
	right               []SwipeActionAction
	left                []SwipeActionAction
	onClose             func()
	closeOnTouchOutside bool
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

// SwipeActionCloseOnTouchOutside 展开后点击行外区域是否自动收起（默认开，
// 对齐 antd-mobile closeOnTouchOutside 默认 true）；收起时触发 OnClose。
func SwipeActionCloseOnTouchOutside(b bool) SwipeActionOption {
	return func(c *swipeActionConfig) { c.closeOnTouchOutside = b }
}

// SwipeAction 滑动操作行（复用 mobile.SwipeRow：手指横滑露出按钮、松手
// 回弹吸附；点击内容区收起）：
//
//	antmobile.SwipeAction(func() { antmobile.List([]antmobile.ListItem{{Title: "左滑我"}}) },
//	    antmobile.SwipeActionRight(antmobile.SwipeActionAction{Text: "删除", OnTap: func() {}}))
func SwipeAction(content func(), opts ...SwipeActionOption) ui.Element {
	cfg := swipeActionConfig{closeOnTouchOutside: true}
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

	// antd-mobile swipe-action.css：spring tension 200 / friction 30。
	anim := ui.NewAnimated(0, ui.Animation{Spring: ui.SpringOptions{Mass: 1, Stiffness: 200, Damping: 30}})
	// settled 表示操作区停在展开位（用于盖上点击层：展开时点内容先收起并
	// 拦截内容自身的点击，对应 antd-mobile content onClickCapture）。
	settled := ui.NewSignal(false)
	var leftRow, rightRow ui.Element
	var dragging bool
	var startWinX, startX float32
	// closeSwipe 统一收起路径：动作按钮 / 点击内容 / 点击行外都触发 OnClose
	// （antd-mobile 的 close() 内统一调用 props.onClose）。
	closeSwipe := func() {
		anim.Set(0)
		settled.Set(false)
		if cfg.onClose != nil {
			cfg.onClose()
		}
	}

	rowWidth := func(el ui.Element) float32 {
		b := el.Bounds()
		if b.W < 0 {
			return 0
		}
		return b.W
	}
	nearest := func(p float32, bounds []float32) float32 {
		best := bounds[0]
		bestD := absf(p - best)
		for _, b := range bounds[1:] {
			if d := absf(p - b); d < bestD {
				best, bestD = b, d
			}
		}
		return best
	}
	onPtr := func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			dragging = true
			startWinX = ev.Window.X
			startX = anim.Peek()
		case ui.PointerMove:
			if !dragging {
				return
			}
			leftW := rowWidth(leftRow)
			rightW := rowWidth(rightRow)
			x := startX + ev.Window.X - startWinX
			if x > leftW {
				x = leftW
			}
			if x < -rightW {
				x = -rightW
			}
			anim.Jump(x)
		case ui.PointerRelease, ui.PointerCancel:
			if !dragging {
				return
			}
			dragging = false
			if ev.Kind != ui.PointerRelease {
				anim.Set(0)
				settled.Set(false)
				return
			}
			leftW := rowWidth(leftRow)
			rightW := rowWidth(rightRow)
			x := anim.Peek()
			target := nearest(x, []float32{-rightW, 0, leftW})
			anim.Set(target)
			settled.Set(target != 0)
		}
	}

	root := ui.Box().Style(
		s.Width(s.Fill),
		s.AlignSelf(s.Stretch),
		s.Position(s.Relative),
		s.Overflow(s.Clip),
		s.Background(tok.Background),
	)
	root.DragAxis(s.Horizontal).OnPointer(onPtr)
	root.Children(func() {
		track := ui.Box().Style(
			s.Width(s.Fill),
			s.Position(s.Relative),
			ui.LivePose(ui.AnimatedPose{X: anim}),
		)
		track.Children(func() {
			renderActions := func(actions []SwipeActionAction, rightSide bool) ui.Element {
				row := ui.Row().Style(
					s.Position(s.Absolute),
					s.Top(0), s.Bottom(0),
					s.Align(s.Stretch),
					s.Shrink(0),
				)
				if rightSide {
					row.Style(s.Left(s.Percent(100)))
				} else {
					row.Style(s.Right(s.Percent(100)))
				}
				row.Children(func() {
					for i := range actions {
						a := &actions[i]
						bg := a.Background
						if bg == (s.Color{}) {
							// antd-mobile swipe-action 默认 action color = 'light'。
							bg = tok.Light
						}
						btn := ui.ButtonBase().Style(
							s.Padding(0, dip20),
							s.Radius(0),
							s.BorderWidth(0),
							s.Background(bg),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.Shrink(0),
							s.AlignSelf(s.Stretch),
							s.Pressed(s.Background(darken(bg, 0.08))),
						)
						btn.Children(func() {
							if a.Icon != "" {
								Icon(a.Icon, IconColor(tok.TextLightSolid), IconSizeDIP(tok.FontSize7))
							}
							ui.Text(a.Text).Style(
								s.TextColor(tok.TextLightSolid),
								s.FontSize(tok.FontSize9),
								s.LineHeight(1.4),
								s.SingleLine(true),
							)
						})
						if a.OnTap != nil || cfg.onClose != nil {
							btn.OnClick(func() {
								closeSwipe()
								if a.OnTap != nil {
									a.OnTap()
								}
							})
						}
					}
				})
				return row
			}
			// 左 / 右动作行（绝对定位在内容外两侧，随 track 位移露出）。
			if len(cfg.left) > 0 {
				leftRow = renderActions(cfg.left, false)
			}
			if len(cfg.right) > 0 {
				rightRow = renderActions(cfg.right, true)
			}
			// 内容层。
			body := ui.Box().Style(s.Width(s.Fill), s.Position(s.Relative), s.Background(tok.Background))
			body.Children(func() {
				content()
				// 展开后内容上方盖一层透明点击层：点击内容只收起，不透传给内容按钮。
				ui.Dynamic(func() {
					if !settled.Get() {
						return
					}
					blocker := ui.Box().Style(
						s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
						s.Background(s.Transparent),
					).Role(ui.RoleButton)
					blocker.OnClick(func() {
						closeSwipe()
					})
				})
			})
		})
	})
	if cfg.closeOnTouchOutside {
		root.OnPressOutside(func() {
			if settled.Peek() {
				closeSwipe()
			}
		})
	}
	return root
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
	// antd-mobile PullToRefresh：可滚动内容顶部下拉超过阈值（60px）后刷新；
	// 刷新中 head 高 40px（文案「加载中...」）。手势 / 回弹由 MyGo
	// ScrollView.PullToRefresh 提供（touchPull 阈值同为 60）。
	root := ui.Column().Style(
		s.AlignSelf(s.Stretch),
		s.Grow(1), s.Shrink(1),
		s.Position(s.Relative),
		s.Background(tok.Background),
	)
	root.Children(func() {
		scroll := ui.ScrollView().Style(
			s.Width(s.Fill),
			s.Grow(1), s.Shrink(1),
			s.AlignSelf(s.Stretch),
		).PullToRefresh(refreshing, func() {
			if cfg.onRefresh != nil {
				cfg.onRefresh()
			} else {
				refreshing.Set(true)
			}
		})
		scroll.Children(content)
		// 下拉松手触发刷新期间显示状态文案（antd-mobile head 文案）。
		ui.Dynamic(func() {
			if !refreshing.Get() {
				return
			}
			row := ui.Row().Style(
				s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0),
				s.Height(dip60),
				s.Align(s.Center), s.Justify(s.Center),
				s.PaddingTop(dip24),
			).PassThrough(true)
			row.Children(func() {
				ui.Text(loc().PullLoading).Style(
					s.TextColor(tok.Weak),
					s.FontSize(tok.FontSizeMain),
					s.SingleLine(true),
				)
			})
		})
	})
	return root
}
