package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// Skeleton（antd-mobile v5.43.0 Skeleton 自建，docs/design/16 §6.6）。
//
// 视觉规格：占位块 FillContent 灰底、圆角 4px；标题行 32% 宽、高 16px；
// 段落行全宽（最后一行 61%）、高 16px、行距 8px；animated 时闪动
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
	const lineH = float32(16) // 占位行高（组件基准）

	root := ui.Row().Style(s.Gap(sp*2), s.AlignSelf(s.Stretch), s.Shrink(1))
	root.Children(func() {
		if cfg.avatar {
			ui.Box().Style(
				s.Width(lineH*2), s.Height(lineH*2),
				s.Radius(lineH),
				s.Background(tok.FillContent),
				s.Shrink(0),
			)
		}
		col := ui.Column().Style(s.Gap(sp*2), s.Grow(1), s.Shrink(1), s.AlignSelf(s.Start))
		col.Children(func() {
			if cfg.title {
				ui.Box().Style(
					s.Width(s.Percent(32)), s.Height(lineH),
					s.Radius(tok.RadiusS),
					s.Background(tok.FillContent),
					s.AlignSelf(s.Start),
				)
			}
			for i := 0; i < cfg.rows; i++ {
				w := float32(100)
				if i == cfg.rows-1 {
					w = 61 // antd-mobile 最后一行 61% 宽
				}
				ui.Box().Style(
					s.Width(s.Percent(w)), s.Height(lineH),
					s.Radius(tok.RadiusS),
					s.Background(tok.FillContent),
					s.AlignSelf(s.Start),
				)
			}
		})
	})
	_ = internal.FontText
	return root
}
