package ant

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// carouselSlideMotion 对齐 antd 6.7.2 Carousel 所用的
// @ant-design/react-slick 2.0.0 默认值：default-props speed=500、cssEase="ease"
// （CSS 默认 ease）；getTrackAnimateCSS 为 track 写
// `transition: transform 500ms ease`。本地切页内容从 ±100% 滑回 0 的 Pose 用它。
var carouselSlideMotion = ui.Animation{Duration: 500 * time.Millisecond, Ease: internal.EaseCSS}

// CarouselOption 定制 Carousel。
type CarouselOption func(*carouselConfig)

type carouselConfig struct {
	height   float32         // 页面区高度（主题单位数）；0 表示随内容
	arrows   bool            // 左右切换箭头（antd arrows）
	dots     bool            // 底部指示点（默认开启）
	autoplay time.Duration   // 自动播放间隔；0 关闭
	current  *ui.Signal[int] // 受控当前页（antd current）；nil 表示库内状态
	onChange func(index int) // 页码变化回调
}

// CarouselHeight 页面区高度（主题单位数，随密度缩放；antd 用像素高度）。
func CarouselHeight(units float32) CarouselOption {
	return func(c *carouselConfig) { c.height = units }
}

// CarouselArrows 显示左右切换箭头（antd arrows）。
func CarouselArrows() CarouselOption { return func(c *carouselConfig) { c.arrows = true } }

// CarouselDots 显示底部指示点（默认开启）。
func CarouselDots(b bool) CarouselOption { return func(c *carouselConfig) { c.dots = b } }

// CarouselAutoplay 自动播放间隔（antd autoplay，如 3*time.Second）；0 关闭。
// 系统开启「减少动态效果」时自动停止（Preferences.ReduceMotion）。悬停时暂停，
// 移出后重新按完整间隔计时。
func CarouselAutoplay(d time.Duration) CarouselOption {
	return func(c *carouselConfig) { c.autoplay = d }
}

// CarouselCurrent 绑定当前页下标（antd current，0 起）：由调用方持有信号，
// 对信号 Set 即可切页；不传时页码由控件内部信号保存。越界值按第 0 页显示。
// v2 起绑定为 *ui.Signal[int]（v1 为 *int）。
func CarouselCurrent(index *ui.Signal[int]) CarouselOption {
	return func(c *carouselConfig) { c.current = index }
}

// CarouselOnChange 页码变化回调（antd onChange）：当前页变化时触发（用户点击
// 箭头 / 指示点、自动播放，或程序设置 CarouselCurrent 绑定的信号）；首次显示
// 不触发。
func CarouselOnChange(fn func(index int)) CarouselOption {
	return func(c *carouselConfig) { c.onChange = fn }
}

// Carousel 走马灯（antd Carousel）：一次显示一页，底部指示点切换，可选左右
// 箭头与自动播放。pages 为各页的构建函数；v2 保留模式下仅当前页被构建，
// 切页时用 ui.Dynamic 重建当前页，并带 500ms CSS ease 滑入动效（减少动态效果时就位）。
//
//	ant.Carousel([]func(){
//	    func() { ant.Title("第一页", ant.H3) },
//	    func() { ant.Title("第二页", ant.H3) },
//	}, ant.CarouselArrows(), ant.CarouselAutoplay(3*time.Second))
//
// 与 v1 的差异：CarouselCurrent 绑定改为 *ui.Signal[int]；自动播放由 c.After
// 定时器驱动（悬停暂停、移出恢复），不再每帧轮询。
func Carousel(pages []func(), opts ...CarouselOption) ui.Element {
	c := ui.Current()
	cfg := &carouselConfig{dots: true}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	n := len(pages)
	// 指示点尺寸（antd 6.7.2 token）：非当前 16×3、当前 24×3。dotProgress 是
	// 自动播放时当前点 16→24 的宽度进度；无自动播放（或减少动态效果）时不启用。
	dotBase, dotActive := t.Space(4), t.Space(6)
	autoplayOn := cfg.autoplay > 0 && n > 1 && !ui.Untrack(c.Preferences).ReduceMotion

	// 页面状态：调用方信号或控件自管信号（只在构造时创建一次）。
	index := cfg.current
	if index == nil {
		index = ui.NewSignal(0)
	}
	current := func() int {
		i := index.Get()
		if i < 0 || i >= n {
			return 0
		}
		return i
	}

	host := ui.Column().Style(s.Gap(t.Space(2)), s.Width(s.Fill))
	if n == 0 {
		return host
	}

	// 切页滑入动效：页码变化时内容从方向侧沿 antd slick 的 500ms CSS ease 滑入
	//（减少动态效果时自动就位）。
	// 首次显示直接就位，不平移。动效只作用于内容层，锚定在页面上的箭头不跟随平移。
	slide := ui.NewAnimated(0, carouselSlideMotion)
	var dotProgress *ui.Animated
	if autoplayOn {
		// antd carousel/style/index.js:243-254 的 dot 进度动画
		// animationTimingFunction: 'ease-out'（CSS ease-out 关键字）。
		dotProgress = ui.NewAnimated(dotBase, ui.Animation{Duration: cfg.autoplay, Ease: internal.EaseOutCSS})
		dotProgress.Set(dotActive)
	}
	first := true
	ui.Watch(func() int { return current() }, func(cur, prev int) {
		if first {
			first = false
			return
		}
		// 向后翻页从右侧滑入，向前翻页从左侧滑入。
		dir := float32(1)
		if cur < prev {
			dir = -1
		}
		slide.Jump(dir * 100)
		slide.Set(0)
		if dotProgress != nil {
			dotProgress.Jump(dotBase)
			dotProgress.Set(dotActive)
		}
		if cfg.onChange != nil {
			cfg.onChange(cur)
		}
	})

	// 自动播放：到点切下一页；悬停暂停（取消耗时器），移出后重新起算完整间隔。
	if autoplayOn {
		var cancel func()
		var tick func()
		tick = func() {
			cur := current()
			index.Set((cur + 1) % n)
			cancel = c.After(cfg.autoplay, tick)
		}
		cancel = c.After(cfg.autoplay, tick)
		host.OnHover(func(in bool) {
			if in {
				if cancel != nil {
					cancel()
					cancel = nil
				}
				if dotProgress != nil {
					dotProgress.Stop()
				}
			} else if cancel == nil {
				cancel = c.After(cfg.autoplay, tick)
				if dotProgress != nil {
					dotProgress.Set(dotActive)
				}
			}
		})
		ui.OnCleanup(func() {
			if cancel != nil {
				cancel()
				cancel = nil
			}
		})
	}

	host.Children(func() {
		// 页面区。
		pageStyle := []s.Attr{
			s.Width(s.Fill),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Radius(t.Radius),
			s.Background(s.Palette.SurfaceHover),
		}
		if cfg.height > 0 {
			pageStyle = append(pageStyle, s.Height(t.Space(cfg.height)))
		} else {
			pageStyle = append(pageStyle, s.MinHeight(t.Space(20)))
		}
		page := ui.Box().Style(pageStyle...)
		page.Children(func() {
			content := ui.Box().Style(
				s.Width(s.Fill),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Grow(1),
				s.Pose(func() s.Transform { return s.Transform{XPercent: slide.Get()} }),
			)
			content.Children(func() {
				ui.Dynamic(func() {
					if cur := current(); cur >= 0 && cur < n {
						pages[cur]()
					}
				})
			})
			// 左右切换箭头（antd arrows）：16px 透明 chevron、白色 40%→100%、
			// 距页边 8px（carousel/style/index.js：arrowSize 16、arrowOffset
			// marginXS；箭头自身无底 / 无边框）。命中区仍是 32×32，图标居中
			// 16px，所以视觉上正好离页边 8px；颜色用主题正文色而非常量白，
			// 以适配本库默认浅灰页面区（亮暗均可见）。
			if cfg.arrows && n > 1 {
				arrow := func(svg string, label string, delta int) {
					anchor := s.AnchorRight
					if delta < 0 {
						anchor = s.AnchorLeft
					}
					btn := ui.ButtonBase().Style(
						s.Width(t.Space(8)),
						s.Height(t.Space(8)),
						s.Padding(0),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Opacity(0.4),
						s.Hover(s.Opacity(1)),
						s.Attach(anchor, anchor),
						// antd carousel/style arrows: `transition: opacity
						// motionDurationSlow` (300ms CSS ease), 40% → 100%。
						ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}, Opacity: true}),
					).Label(label)
					btn.Children(func() {
						Icon(svg, IconSizeDIP(t.Space(4)), IconColor(s.Palette.Text))
					})
					btn.OnClick(func() {
						index.Set((current() + delta + n) % n)
					})
				}
				arrow(Left, loc().PaginationPrev, -1)
				arrow(Right, loc().PaginationNext, 1)
			}
			// 指示点（antd dots）：绝对覆盖在页面底部 12px（dotOffset），不再另占
			// 一行高度（Carousel 行高 = 页面区高度）。非当前 16×3、当前 24×3；
			// autoplay 时用 16→24 的宽度进度表示自动播放（dotDuration），悬停
			// 暂停时冻结进度。颜色随主题正文色，保证默认浅灰页面区上也可读。
			if cfg.dots && n > 1 {
				dots := ui.Row().Style(
					s.Width(s.Fill),
					s.Gap(t.Space(2)),
					s.Justify(s.Center),
					s.Align(s.Center),
					s.Attach(s.AnchorBottom, s.AnchorBottom),
					s.Padding(0, 0, t.Space(3), 0),
				)
				dots.Children(func() {
					for i := 0; i < n; i++ {
						dot := ui.ButtonBase().Style(
							s.Height(t.Space(3)),
							s.Padding(0),
							s.Align(s.Center),
							s.Justify(s.Center),
							// antd dots `li` 的 width 走 `transition: all 300ms`（CSS
							// 默认 ease）；当前项 16→24 的手动切换不能硬跳。自动播放
							// 仍由 dotProgress 以间隔时长推进，同时落入同一 300ms
							// 几何过渡，悬停/点击时的宽度变化保持连续。
							ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}, Size: true}),
							s.Width(func() float32 {
								if current() == i {
									if dotProgress != nil {
										return dotProgress.Get()
									}
									return dotActive
								}
								return dotBase
							}),
						).Label(sprintf(loc().CarouselPageFormat, i+1)).
							AccessSelected(func() bool { return current() == i })
						dot.Children(func() {
							ui.Box().Style(
								s.Width(s.Fill),
								s.Height(t.Space(0.75)),
								s.Radius(t.Space(0.375)),
								// antd dots button `transition: all 300ms`：激活前后
								// 的轨道色与 hover 态也随宽度同一曲线过渡。
								ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true}),
								s.When(func() bool { return current() == i }, s.Background(s.Palette.Accent)),
								s.When(func() bool { return current() != i },
									s.Background(internal.TextQuaternary(t)),
									s.Hover(s.Background(internal.TextTertiary(t))),
								),
							).Children(func() {})
						})
						dot.OnClick(func() {
							index.Set(i)
						})
					}
				})
			}
		})
	})
	return host
}
