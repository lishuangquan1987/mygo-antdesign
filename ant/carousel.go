package ant

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// CarouselOption 定制 Carousel。
type CarouselOption func(*carouselConfig)

type carouselConfig struct {
	height   float32       // 页面区高度（主题单位数）；0 表示随内容
	arrows   bool          // 左右切换箭头（antd arrows）
	dots     bool          // 底部指示点（默认开启）
	autoplay time.Duration // 自动播放间隔；0 关闭
	current  *int          // 受控当前页（antd current）；nil 表示库内状态
	onChange func(index int)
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
// 系统开启「减少动态效果」时自动停止（Preferences.ReduceMotion）。
func CarouselAutoplay(d time.Duration) CarouselOption {
	return func(c *carouselConfig) { c.autoplay = d }
}

// CarouselCurrent 绑定当前页下标（antd current，0 起）：由调用方持有，
// 程序修改 *index 即可切页；不传时页码为库内状态。
func CarouselCurrent(index *int) CarouselOption {
	return func(c *carouselConfig) { c.current = index }
}

// CarouselOnChange 页码变化回调（antd onChange）：当前页相对上一帧变化时触发
// （用户点击箭头 / 指示点、自动播放，或程序修改 CarouselCurrent 绑定的值）；
// 首帧不触发。
func CarouselOnChange(fn func(index int)) CarouselOption {
	return func(c *carouselConfig) { c.onChange = fn }
}

// Carousel 走马灯（antd Carousel）：一次显示一页，底部指示点切换，
// 可选左右箭头与自动播放。pages 为各页的构建函数（即时模式，每帧构建
// 当前页）：
//
//	ant.Carousel(c, []func(){
//	    func() { ant.Title(c, "第一页", ant.H3) },
//	    func() { ant.Title(c, "第二页", ant.H3) },
//	}, ant.CarouselArrows(), ant.CarouselAutoplay(3*time.Second))
func Carousel(c *ui.Context, pages []func(), opts ...CarouselOption) ui.Element {
	cfg := &carouselConfig{dots: true}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()

	host := ui.Column(c).Gap(t.Space(2)).FillWidth()
	index := cfg.current
	if index == nil {
		index = ui.Local(host, "ant.extra.carousel.index", func() int { return 0 })
	}
	next := ui.Local(host, "ant.extra.carousel.next", func() time.Time { return time.Time{} })

	if len(pages) == 0 {
		host.Children(func() {})
		return host
	}
	if *index < 0 || *index >= len(pages) {
		*index = 0
	}

	// 页码变化回调：以上一帧的页码为基准，首帧不触发。
	last := ui.Local(host, "ant.extra.carousel.last", func() int { return -1 })
	if *last >= 0 && *last != *index && cfg.onChange != nil {
		cfg.onChange(*index)
	}
	*last = *index

	// 自动播放：到点切下一页，并用 After 安排下一次重绘（悬停或减少动效时暂停）。
	if cfg.autoplay > 0 && len(pages) > 1 && !c.Preferences().ReduceMotion {
		now := c.Now()
		if host.Hovered() {
			// 暂停：清空截止期（真·暂停）。否则移出后的第一帧因 now ≥ 旧
			// 截止期立即补翻一页（悬停多久都与未暂停一样翻页，antd/slick
			// 的恢复是重新起算满间隔）。
			*next = time.Time{}
		} else if next.IsZero() {
			*next = now.Add(cfg.autoplay)
			c.After(cfg.autoplay)
		} else if !now.Before(*next) {
			*index = (*index + 1) % len(pages)
			*next = now.Add(cfg.autoplay)
			c.After(cfg.autoplay)
		}
	}

	host.Children(func() {
		// 页面区。
		page := ui.Box(c).FillWidth().Center()
		if cfg.height > 0 {
			page.Height(t.Space(cfg.height))
		} else {
			page.MinHeight(t.Space(20))
		}
		page.Radius(t.Radius).Background(t.SurfaceHover)

		// 切页动效（antd Carousel 的滑入）：页码变化后新页内容从方向侧
		// 滑入 250ms；减少动态效果时直接就位。动效只作用于内容层，
		// 锚定在 page 上的左右箭头不跟随平移。
		prev := ui.Local(host, "ant.extra.carousel.prev", func() int { return -1 })
		page.Children(func() {
			content := ui.Box(c).FillWidth().Center().Grow(1)
			if *index != *prev {
				if *prev < 0 {
					// 首帧：直接就位，不平移。
					content.Jump("ant.extra.carousel.slide", 0)
				} else {
					dir := float32(1)
					if *index < *prev {
						dir = -1
					}
					content.Jump("ant.extra.carousel.slide", dir*100)
				}
				*prev = *index
			}
			if !c.Preferences().ReduceMotion {
				slide := content.AnimateTo("ant.extra.carousel.slide", 0,
					ui.Animation{Duration: 250 * time.Millisecond, Ease: ui.EaseOut})
				content.TranslatePercent(slide, 0)
			}
			content.Children(func() {
				if *index >= 0 && *index < len(pages) {
					pages[*index]()
				}
			})
			// 左右切换箭头（antd arrows）：圆形半透明按钮，锚在页面两侧。
			if cfg.arrows && len(pages) > 1 {
				arrow := func(svg string, label string, delta int) {
					btn := ui.ButtonBase(c).Size(t.Space(8), t.Space(8)).
						Radius(t.Space(4)).
						Background(t.Surface.Alpha(0.9)).
						Border(1, t.Border).Center().Label(label).
						Cursor(ui.CursorPointer)
					btn.Children(func() {
						Icon(c, svg, IconSizeDIP(t.Space(3)), IconColor(t.Text))
					})
					if btn.Clicked() {
						*index = (*index + delta + len(pages)) % len(pages)
					}
					if delta < 0 {
						btn.AttachTo(page, ui.AnchorLeft, ui.AnchorCenter)
					} else {
						btn.AttachTo(page, ui.AnchorRight, ui.AnchorCenter)
					}
				}
				arrow(Left, loc().PaginationPrev, -1)
				arrow(Right, loc().PaginationNext, 1)
			}
		})
		// 指示点：外层 12×12 命中区，内含 8×8 视觉圆点。
		if cfg.dots && len(pages) > 1 {
			dots := ui.Row(c).Gap(t.Space(2)).Justify(ui.Center).FillWidth()
			dots.Children(func() {
				for i := range pages {
					dot := ui.ButtonBase(c).Size(t.Space(4), t.Space(3)).Center().Label(sprintf(loc().CarouselPageFormat, i+1)).
						Cursor(ui.CursorPointer)
					dot.Children(func() {
						// antd Carousel 指示点：16×3 圆角胶囊，当前为主色，其余 colorTextQuaternary。
						inner := ui.Box(c).Width(t.Space(4)).Height(t.Space(0.75)).Radius(t.Space(0.375))
						inner.Children(func() {})
						if i == *index {
							inner.Background(t.Accent)
						} else {
							inner.Background(internal.TextQuaternary(t))
						}
					})
					if dot.Clicked() {
						*index = i
					}
				}
			})
		}
	})
	return host
}
