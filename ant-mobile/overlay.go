package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WaterMark / ImageViewer / IndexBar（antd-mobile v5.43.0 M3，
// docs/design/16 §6.4）。独立实现，不导入 ant 包。

// WaterMarkOption 定制水印。
type WaterMarkOption func(*waterMarkConfig)

type waterMarkConfig struct {
	rotation float32 // 逆时针角度（默认 -20，antd-mobile 默认）
	opacity  float32 // 0–1（默认 0.15）
	gapX     float32 // 水平间距（DIP）
	gapY     float32 // 垂直间距
}

// WaterMarkRotation 覆盖旋转角度（度；0–360）。
func WaterMarkRotation(deg float32) WaterMarkOption {
	return func(c *waterMarkConfig) { c.rotation = deg }
}

// WaterMarkOpacity 覆盖不透明度（0–1；默认 0.15）。
func WaterMarkOpacity(o float32) WaterMarkOption { return func(c *waterMarkConfig) { c.opacity = o } }

// WaterMarkGap 覆盖平铺间距（DIP；默认 120×100）。
func WaterMarkGap(x, y float32) WaterMarkOption {
	return func(c *waterMarkConfig) { c.gapX, c.gapY = x, y }
}

// waterMarkDefaults 水印默认参数（antd-mobile 组件基准）。
var waterMarkDefaults = waterMarkConfig{rotation: -20, opacity: 0.15, gapX: 120, gapY: 100}

// WaterMark 平铺文字水印（铺满父容器、不拦截输入）：
//
//	antmobile.WaterMark(func() { /* 页面内容 */ }, antmobile.WaterMarkGap(100, 80))
func WaterMark(content func(), text string, opts ...WaterMarkOption) ui.Element {
	cfg := waterMarkDefaults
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

	host := ui.Box().Style(s.Position(s.Relative), s.AlignSelf(s.Stretch), s.Grow(1), s.Shrink(1))
	host.Children(func() {
		content()
		// 水印层：DrawOver 铺满宿主、不拦截输入（PointerEvents 不注册点击）。
		// 与 ant.Watermark 同一绘制约定：在 DrawOver 回调内用画笔排版
		// （构建期预排的 TextLayout 不保证绘制期有效），并先 Clip 到宿主矩形。
		host.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.H <= 0 {
				return
			}
			const fontSize = float32(14) // 水印字号（antd-mobile 组件基准）
			color := tok.Text.Alpha(cfg.opacity)
			// 平铺步距：字号 14 × 1.4 行高 + gap（近似 antd-mobile 的间距语义）。
			tileH := fontSize * 1.4
			p.Clip(r, 0, func() {
				line := p.ShapeText(text, s.FontSize(fontSize), r.W)
				tw := line.Width
				for y := r.Y; y+tileH <= r.Y+r.H+tileH; y += tileH + cfg.gapY {
					if y > r.Y+r.H {
						break
					}
					for x := r.X; x < r.X+r.W; x += tw + cfg.gapX {
						p.Text(line, x, y, color)
					}
				}
			})
		})
	})
	return host
}

// ImageViewerOption 定制图片查看器。
type ImageViewerOption func(*viewerConfig)

type viewerConfig struct {
	onClose func()
}

// ImageViewerOnClose 关闭回调。
func ImageViewerOnClose(fn func()) ImageViewerOption { return func(c *viewerConfig) { c.onClose = fn } }

// ImageViewer 受控图片查看层（open 由 bool 信号绑定、当前页由 int 信号绑定；
// 多图捏合缩放由应用配 mobile.Zoomable；这里提供遮罩 + 页码 + 关闭的骨架）：
//
//	open := ui.NewSignal(false)
//	page := ui.NewSignal(0)
//	antmobile.ImageViewer(open, page, 3, func(i int) { /* 第 i 张图 */ })
func ImageViewer(open *ui.Signal[bool], page *ui.Signal[int], count int, build func(i int), opts ...ImageViewerOption) ui.Element {
	if open == nil {
		panic("antmobile.ImageViewer: open signal must not be nil")
	}
	if page == nil {
		panic("antmobile.ImageViewer: page signal must not be nil")
	}
	cfg := viewerConfig{}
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
	root := ui.Box()
	root.Children(func() {
		ui.Show(open, func() {
			ui.Overlay(func() {
				// 查看层底：纯黑（亮暗都用黑，与 antd-mobile 一致）。
				ui.Box().Style(
					s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
					s.Background(s.RGB(0, 0, 0)),
				)
				pageBtn := ui.ButtonBase().Style(
					s.Position(s.Absolute), s.Top(sp*3), s.Right(sp*3),
					s.Background(s.RGB(255, 255, 255).Alpha(0.15)),
					s.Radius(tok.RadiusM),
					s.Padding(sp, sp*2),
				)
				pageBtn.Children(func() {
					// Textf 的参数读信号值（页码 0 起算，与信号一致）。
					ui.Textf(loc().ImagePreviewPageFormat, page, count).Style(
						s.TextColor(tok.TextLightSolid),
						s.FontSize(tok.FontSizeMain),
					)
				})
				pageBtn.OnClick(func() {
					if cfg.onClose != nil {
						cfg.onClose()
					}
				})
				// 图片区：随当前页信号重建（翻页换图）。
				sheet := ui.Box().Style(s.Grow(1), s.Shrink(1), s.AlignSelf(s.Stretch))
				sheet.Children(func() {
					ui.Dynamic(func() {
						build(page.Get())
					})
				})
			})
		})
	})
	return root
}

// IndexBarOption 定制索引条。
type IndexBarOption func(*indexBarConfig)

type indexBarConfig struct {
	onSelect func(index int)
}

// IndexBarOnSelect 选中索引回调。
func IndexBarOnSelect(fn func(index int)) IndexBarOption {
	return func(c *indexBarConfig) { c.onSelect = fn }
}

// IndexBar 右侧索引条（选中索引由信号绑定；触摸滑动定位走真机手势测试）：
//
//	cur := ui.NewSignal(0)
//	antmobile.IndexBar(cur, []string{"A", "B", "C"})
func IndexBar(selected *ui.Signal[int], items []string, opts ...IndexBarOption) ui.Element {
	if selected == nil {
		panic("antmobile.IndexBar: selected signal must not be nil")
	}
	cfg := indexBarConfig{}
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

	col := ui.Column().Style(
		s.Background(s.Transparent),
		s.AlignSelf(s.Center),
		s.Shrink(0),
	)
	col.Children(func() {
		for i, label := range items {
			idx := i
			btn := ui.ButtonBase().Style(
				s.Padding(sp*0.5, sp*1.5),
				s.Background(s.Transparent),
				s.Shrink(0),
			)
			btn.Children(func() {
				// 选中主色 / 未选弱色随信号刷新（Text 不继承容器文字色，
				// 动态色放在 Text 自身的 Style 上）。
				ui.Text(label).Style(
					s.Dynamic(func() s.Attr {
						if selected.Get() == idx {
							return s.TextColor(tok.Primary)
						}
						return s.TextColor(tok.Weak)
					}),
					s.FontSize(tok.FontSize(2)),
					s.SingleLine(true),
				)
			})
			btn.OnClick(func() {
				selected.Set(idx)
				if cfg.onSelect != nil {
					cfg.onSelect(idx)
				}
			})
		}
	})
	return col
}
