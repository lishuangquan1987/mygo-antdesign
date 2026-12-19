package antmobile

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Skeleton（antd-mobile v5.43.0 Skeleton 自建，docs/design/16 §6.6）。
//
// 视觉规格（skeleton.css）：占位块 rgba(190,190,190,0.2)、圆角 2px；
// 标题 45% 宽、高 32px、上下外边距 16px；段落行 100% 宽（末行 65%）、
// 高 18px、上下外边距 12px；animated 时 400% 宽三色渐变 1.4s 扫动
// （Reduce Motion 下静止）。

// SkeletonOption 定制骨架屏。
type SkeletonOption func(*skeletonConfig)

type skeletonConfig struct {
	animated bool
	title    bool
	rows     int
	avatar   bool
}

// SkeletonAnimated 闪动动画（Reduce Motion 时自动静止）。
func SkeletonAnimated(b bool) SkeletonOption { return func(c *skeletonConfig) { c.animated = b } }

// SkeletonTitle 显示标题占位行（默认有）。
func SkeletonTitle(b bool) SkeletonOption { return func(c *skeletonConfig) { c.title = b } }

// SkeletonRows 段落占位行数（默认 3）。
func SkeletonRows(n int) SkeletonOption { return func(c *skeletonConfig) { c.rows = n } }

// SkeletonAvatar 头像占位（标题行左侧圆形）。
func SkeletonAvatar(b bool) SkeletonOption { return func(c *skeletonConfig) { c.avatar = b } }

// skeletonBlock 渲染一个骨架占位块；animated 时由时间驱动渐变扫动。
func skeletonBlock(widthPercent, height float32, animated bool) ui.Element {
	el := ui.Box().Style(
		s.Width(s.Percent(widthPercent)),
		s.Height(height),
		s.Radius(dip2),
		s.AlignSelf(s.Start),
		s.Shrink(0),
	)
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		base := s.RGB(190, 190, 190).Alpha(0.2)
		if !animated || p.ReduceMotion() {
			p.Fill(r, base, 2)
			return
		}
		phase := float32(p.Now().UnixMilli()%1400) / 1400
		p.RepaintAfter(16 * time.Millisecond)
		p.Clip(r, 2, func() {
			p.Fill(r, base, 0)
			hi := s.RGB(129, 129, 129).Alpha(0.24)
			clear := s.RGB(129, 129, 129).Alpha(0)
			bandW := r.W * 0.8
			bx := r.X - bandW + phase*2*r.W
			p.FillGradient(ui.Rect{X: bx, Y: r.Y, W: bandW, H: r.H}, ui.LinearGradient{
				Angle: 90,
				Stops: []ui.GradientStop{
					{Color: clear, At: 0},
					{Color: hi, At: 0.5},
					{Color: clear, At: 1},
				},
			}, 0)
		})
	})
	return el
}

// Skeleton 骨架屏占位：
//
//	antmobile.Skeleton(antmobile.SkeletonRows(3))
func Skeleton(opts ...SkeletonOption) ui.Element {
	cfg := skeletonConfig{title: true, rows: 3}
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

	if cfg.avatar {
		root := ui.Row().Style(s.Gap(sp*2), s.AlignSelf(s.Stretch), s.Shrink(1))
		root.Children(func() {
			ui.Box().Style(
				s.Width(dip32), s.Height(dip32),
				s.Radius(dip32),
				s.Background(s.RGB(190, 190, 190).Alpha(0.2)),
				s.Shrink(0),
			)
			col := ui.Column().Style(s.Grow(1), s.Shrink(1), s.AlignSelf(s.Start))
			col.Children(func() {
				skeletonBlocks(&cfg)
			})
		})
		return root
	}
	col := ui.Column().Style(s.AlignSelf(s.Stretch), s.Shrink(1))
	col.Children(func() {
		skeletonBlocks(&cfg)
	})
	return col
}

// skeletonBlocks 渲染标题与段落占位行。
func skeletonBlocks(cfg *skeletonConfig) {
	if cfg.title {
		title := skeletonBlock(45, 32, cfg.animated)
		title.Style(s.Margin(dip16, 0))
	}
	for i := 0; i < cfg.rows; i++ {
		w := float32(100)
		if i == cfg.rows-1 {
			w = 65
		}
		line := skeletonBlock(w, 18, cfg.animated)
		// CSS 块级外边距折叠后等效间距：行间 12px、末行后 12px（Flex 列不折叠，
		// 这里只保留下外边距避免叠加成 24px）。
		line.Style(s.MarginBottom(dip12))
	}
}
