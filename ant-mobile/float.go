package antmobile

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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
// 进入视口触发 OnLoad，底部预留 250 DIP（antd-mobile threshold 默认值）提前量）：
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
	more := func() bool {
		if cfg.hasMoreS != nil {
			return cfg.hasMoreS.Get()
		}
		if cfg.hasMore != nil {
			return cfg.hasMore()
		}
		return true
	}
	retrying := ui.NewSignal(false)
	retrySeq := 0
	// 独立监听 loading 的升降沿：OnRetry 里 failed=true 时再 loading.Set(true)
	// 不会改变 old predicate (loading||failed) 的值，旧写法因此永远清不掉
	// retrying。这里只看 loading 本身，true→false 的回落必然能解除抑制。
	if cfg.loading != nil {
		ui.Watch(cfg.loading.Get, func(v, _ bool) {
			if !v && retrying.Peek() {
				retrying.Set(false)
			}
		})
	}
	row := ui.Row().Style(
		s.Padding(dip18),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.AlignSelf(s.Stretch),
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
			if retrying.Get() {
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
					s.MarginEnd(dip8),
				)
				retry := ui.ButtonBase().Style(
					s.Background(s.Transparent),
					s.Padding(0),
					s.Shrink(0),
				)
				retry.Children(func() {
					ui.Text(loc().InfRetry).Style(
						s.TextColor(tok.Primary),
						s.FontSize(tok.FontSizeMain),
					)
				})
				retry.OnClick(func() {
					if cfg.onRetry != nil {
						// failed=false 会让 Watch 的 predicate 变成 true；在
						// OnRetry 自己完成一次加载前先抑制它，避免同一个
						// 重试同时触发 OnRetry 和 OnLoad 两次。
						retrySeq++
						seq := retrySeq
						retrying.Set(true)
						if cfg.failed != nil {
							cfg.failed.Set(false)
						}
						cfg.onRetry()
						// OnRetry 若同步 Set(true) 后保持 true：上面的 loading
						// Watch 等它回落；若同步 true→false 或没碰 loading，
						// 值没有可被 Watch 观察到的变化，下一帧检查当前值再
						// 解除抑制（避免回到同一事件里 OnRetry+OnLoad 双回调）。
						c.After(0, func() {
							if retrySeq != seq {
								return
							}
							if cfg.loading == nil || !cfg.loading.Peek() {
								retrying.Set(false)
							}
						})
						return
					}
					if cfg.failed != nil {
						cfg.failed.Set(false)
					}
				})
			case !hasMore:
				ui.Text(loc().InfNoMore).Style(
					s.TextColor(tok.Weak),
					s.FontSize(tok.FontSizeMain),
				)
			default:
				ui.Text(loc().InfLoading).Style(
					s.TextColor(tok.Weak),
					s.FontSize(tok.FontSizeMain),
				)
				DotLoading()
			}
		})
	})
	return row
}

// infiniteScrollMargin 触底触发提前量（antd-mobile threshold 默认 250px）。
const infiniteScrollMargin = float32(250)

// finiteFloat32 reports whether v is a finite float32 (not NaN / ±Inf).
func finiteFloat32(v float32) bool {
	f := float64(v)
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

// finiteOr returns v when finite, otherwise fallback. Used before handing
// values to MyGo animations/painters, which reject non-finite numbers.
func finiteOr(v, fallback float32) float32 {
	if finiteFloat32(v) {
		return v
	}
	return fallback
}

// FloatingBubbleOption 定制悬浮气泡。
type FloatingBubbleOption func(*bubbleConfig)

type bubbleConfig struct {
	icon           func()
	onClick        func()
	axis           string // "y"（默认）/ "xy" / "x"
	magnetic       string // ""（默认不吸附）/ "x" / "y"
	offsetX        float32
	offsetY        float32
	onOffsetChange func(x, y float32)
}

// FloatingBubbleIcon 覆盖气泡图标（默认 主色底 + 白色 Plus 图标）。
func FloatingBubbleIcon(fn func()) FloatingBubbleOption { return func(c *bubbleConfig) { c.icon = fn } }

// FloatingBubbleOnClick 点击回调。
func FloatingBubbleOnClick(fn func()) FloatingBubbleOption {
	return func(c *bubbleConfig) { c.onClick = fn }
}

// FloatingBubbleAxis 可拖拽方向（antd-mobile axis）：默认 "y" 仅纵向，
// "xy" 可任意拖动；"x" 仅横向。
func FloatingBubbleAxis(axis string) FloatingBubbleOption {
	return func(c *bubbleConfig) { c.axis = axis }
}

// FloatingBubbleMagnetic 松手磁吸方向（antd-mobile magnetic）：空串不吸附
// （默认），"x" 吸附左右边界，"y" 吸附上下边界。
func FloatingBubbleMagnetic(axis string) FloatingBubbleOption {
	return func(c *bubbleConfig) { c.magnetic = axis }
}

// FloatingBubbleOffset 初始偏移（相对布局位置；antd-mobile defaultOffset）。
func FloatingBubbleOffset(x, y float32) FloatingBubbleOption {
	return func(c *bubbleConfig) { c.offsetX, c.offsetY = x, y }
}

// FloatingBubbleOnOffsetChange 偏移变化回调（拖动 / 磁吸后）。
func FloatingBubbleOnOffsetChange(fn func(x, y float32)) FloatingBubbleOption {
	return func(c *bubbleConfig) { c.onOffsetChange = fn }
}

// bubbleSize 悬浮气泡直径（antd-mobile 组件基准 48px）。
const bubbleSize = float32(48)

// FloatingBubble 可拖拽悬浮气泡按钮（antd-mobile FloatingBubble）：默认仅
// 纵向拖动、限制在窗口边界内；antd-mobile 的 useSpring（tension 170 /
// friction 26）在松手吸附时平滑过渡，拖动中 opacity 0.8（150ms 过渡）；
// FloatingBubbleAxis("xy") 可任意拖动，FloatingBubbleMagnetic("x"/"y") 松手
// 磁吸到对应边界。
//
//	antmobile.FloatingBubble(antmobile.FloatingBubbleOnClick(func() {}))
func FloatingBubble(opts ...FloatingBubbleOption) ui.Element {
	cfg := bubbleConfig{axis: "y"}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	if cfg.axis == "" {
		cfg.axis = "y"
	}
	// 初始偏移必须有限，否则 NewAnimated 直接 panic（自定义配置/外部
	// 计算得到 NaN/Inf 时归零）。
	cfg.offsetX = finiteOr(cfg.offsetX, 0)
	cfg.offsetY = finiteOr(cfg.offsetY, 0)
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	sp := tok.Spacing
	sizeReader := c.Size()

	// antd-mobile useSpring 默认物理参数（tension 170 / friction 26 / mass 1）。
	spring := ui.Animation{Spring: ui.SpringOptions{Mass: 1, Stiffness: 170, Damping: 26}}
	offX := ui.NewAnimated(cfg.offsetX, spring)
	offY := ui.NewAnimated(cfg.offsetY, spring)
	opacity := ui.NewAnimated(1, ui.Animation{Duration: 150 * time.Millisecond, Ease: easeCSS})
	var (
		pressing bool
		moved    bool
		dragged  bool
		startWin ui.Point
		startOff ui.Point
		minOff   ui.Point
		maxOff   ui.Point
		lastX    float32
		lastY    float32
	)
	el := ui.ButtonBase().Style(
		s.Width(bubbleSize), s.Height(bubbleSize),
		s.Radius(bubbleSize),
		s.Background(tok.Primary),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Shrink(0),
		ui.LivePose(ui.AnimatedPose{X: offX, Y: offY}),
		ui.LiveOpacity(opacity),
	)
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			pressing, moved, dragged = true, false, false
			startWin = ev.Window
			startOff = ui.Point{X: offX.Peek(), Y: offY.Peek()}
			win := sizeReader.Get()
			// 边界：气泡视觉矩形限制在窗口内（antd-mobile boundary + edge-distance 0）。
			b := el.Bounds()
			baseX, baseY := b.X-startOff.X, b.Y-startOff.Y
			minOff = ui.Point{X: -baseX, Y: -baseY}
			maxOff = ui.Point{X: win.Width - (baseX + b.W), Y: win.Height - (baseY + b.H)}
			minOff.X, minOff.Y = finiteOr(minOff.X, 0), finiteOr(minOff.Y, 0)
			maxOff.X, maxOff.Y = finiteOr(maxOff.X, 0), finiteOr(maxOff.Y, 0)
			if minOff.X > maxOff.X {
				minOff.X, maxOff.X = 0, 0
			}
			if minOff.Y > maxOff.Y {
				minOff.Y, maxOff.Y = 0, 0
			}
		case ui.PointerMove:
			if !pressing {
				return
			}
			dx, dy := ev.Window.X-startWin.X, ev.Window.Y-startWin.Y
			if !moved {
				// antd-mobile filterTaps：移动超过 3px 才算拖动，纯点击不吸附、
				// 不回调 onOffsetChange。
				if math.Abs(float64(dx)) < 3 && math.Abs(float64(dy)) < 3 {
					return
				}
				moved = true
				opacity.Set(0.8)
			}
			nx, ny := startOff.X, startOff.Y
			if cfg.axis == "xy" || cfg.axis == "x" {
				nx = startOff.X + dx
			}
			if cfg.axis == "xy" || cfg.axis == "y" {
				ny = startOff.Y + dy
			}
			if nx < minOff.X {
				nx = minOff.X
			}
			if nx > maxOff.X {
				nx = maxOff.X
			}
			if ny < minOff.Y {
				ny = minOff.Y
			}
			if ny > maxOff.Y {
				ny = maxOff.Y
			}
			nx, ny = finiteOr(nx, startOff.X), finiteOr(ny, startOff.Y)
			offX.Jump(nx)
			offY.Jump(ny)
			lastX, lastY = nx, ny
			if cfg.onOffsetChange != nil {
				cfg.onOffsetChange(nx, ny)
			}
		case ui.PointerRelease, ui.PointerCancel:
			if !pressing {
				return
			}
			pressing = false
			opacity.Set(1)
			dragged = moved
			if !moved || ev.Kind != ui.PointerRelease {
				return
			}
			x, y := offX.Peek(), offY.Peek()
			win := sizeReader.Get()
			b := el.Bounds()
			// 磁吸：antd-mobile magnetic 仅在拖动松手时把气泡贴到对应边界。
			if cfg.magnetic == "x" {
				centerX := b.X + b.W/2
				if centerX < win.Width/2 {
					x = minOff.X
				} else {
					x = maxOff.X
				}
			}
			if cfg.magnetic == "y" {
				centerY := b.Y + b.H/2
				if centerY < win.Height/2 {
					y = minOff.Y
				} else {
					y = maxOff.Y
				}
			}
			x, y = finiteOr(x, offX.Peek()), finiteOr(y, offY.Peek())
			x = clampFinite(x, minOff.X, maxOff.X)
			y = clampFinite(y, minOff.Y, maxOff.Y)
			offX.Set(x)
			offY.Set(y)
			if cfg.onOffsetChange != nil && (x != lastX || y != lastY) {
				cfg.onOffsetChange(x, y)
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
		el.OnClick(func() {
			// 拖动松手不触发点击（antd-mobile filterTaps）。
			if dragged {
				dragged = false
				return
			}
			cfg.onClick()
		})
	}
	return el
}

// clampFinite clamps v to [lo, hi] only when all three are finite; a
// non-finite v falls back to lo (or 0 when lo is non-finite too).
func clampFinite(v, lo, hi float32) float32 {
	if !finiteFloat32(v) {
		if finiteFloat32(lo) {
			return lo
		}
		return 0
	}
	if finiteFloat32(lo) && v < lo {
		return lo
	}
	if finiteFloat32(hi) && v > hi {
		return hi
	}
	return v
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

	host := ui.Column().Style(s.AlignSelf(s.Start), s.Shrink(0))
	host.Children(func() {
		anchorHost := ui.Box().Style(s.AlignSelf(s.Start), s.Shrink(0))
		anchorHost.Children(anchor)
		ui.Show(open, func() {
			ui.Overlay(func() {
				mask := Mask(MaskOnClick(func() { open.Set(false) }))
				mask.Style(
					ui.Animate(&ui.Transition{Animation: maskSpring, Opacity: true}),
					s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
				)
				// 面板挂到锚点下方 / 上方（空间不足时自动翻面），与 antd-mobile
				// Dropdown 弹层一致，而不是相对窗口左上角定位。
				ui.AttachTo(anchorHost, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 4}, func(panel ui.Element) {
					panel.Style(
						s.MinWidth(dip120),
						s.Background(tok.Background),
						s.Radius(tok.RadiusM),
						s.Shadow(s.BoxShadow{Y: 6, Blur: 16, Spread: 0, Color: overlayBlack(0.15)}),
						s.Shrink(0),
						s.Overflow(s.Clip),
						ui.Animate(&ui.Transition{Animation: popupSlideSpring, Pose: true}),
						s.Enter(s.Pose(s.Transform{YPercent: -100})),
						s.Exit(s.Pose(s.Transform{YPercent: -100})),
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
	})
	return host
}
