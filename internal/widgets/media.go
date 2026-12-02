package widgets

import (
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
	"github.com/lishuangquan1987/mygo-antdesign/internal/icon"
)

// ImageOption 定制 ImageEl。
type ImageOption func(*imageConfig)

type imageConfig struct {
	width    float32 // 主题单位数；0 = 原始尺寸
	preview  bool
	maxWidth float32
}

// ImageWidth 显示宽度（主题单位数，随密度缩放）。
func ImageWidth(units float32) ImageOption { return func(c *imageConfig) { c.width = units } }

// ImagePreview 点击放大预览（antd Image preview，默认开启）。
func ImagePreview(b bool) ImageOption { return func(c *imageConfig) { c.preview = b } }

// ImageMaxWidth 预览大图的最大宽度（主题单位数）。
func ImageMaxWidth(units float32) ImageOption {
	return func(c *imageConfig) { c.maxWidth = units }
}

// ImageEl 图片（antd Image）：可指定显示宽度，点击后在模态框中放大预览。
//
//	ant.ImageEl(c, img, ant.ImageWidth(40))
//	ant.ImageEl(c, svg, ant.ImageWidth(8), ant.ImagePreview(false))
func ImageEl(c *ui.Context, src ui.ImageSource, opts ...ImageOption) ui.Element {
	cfg := &imageConfig{preview: true, maxWidth: 200}
	for _, o := range opts {
		o(cfg)
	}
	t := c.Theme()

	host := ui.Column(c).AlignItems(ui.Start).Gap(t.Space(1))
	open := ui.Local(host, "ant.image.open", func() bool { return false })
	host.Children(func() {
		if cfg.preview {
			box := ui.ButtonBase(c).Padding(0).Radius(t.Radius).Label("放大预览")
			box.Children(func() {
				img := ui.Image(c, src)
				if cfg.width > 0 {
					img.Width(t.Space(cfg.width))
				}
				img.Radius(t.Radius)
			})
			if box.Clicked() {
				*open = true
			}
		} else {
			img := ui.Image(c, src)
			if cfg.width > 0 {
				img.Width(t.Space(cfg.width))
			}
			img.Radius(t.Radius)
		}
		ui.Modal(c, open, func() {
			// 预览工具条（antd Image preview 的 toolbar）：缩放 / 旋转 /
			// 重置。状态由 ui.Local 持有，关闭预览不重置（对齐 antd）。
			zoom := ui.Local(host, "ant.image.zoom", func() float32 { return 1 })
			rotate := ui.Local(host, "ant.image.rotate", func() float32 { return 0 })
			panel := ui.Column(c).Gap(t.Space(3)).AlignItems(ui.Center)
			panel.Children(func() {
				ui.Image(c, src).MaxWidth(t.Space(cfg.maxWidth)).
					Scale(*zoom, *zoom).Rotate(*rotate)
				tools := ui.Row(c).Gap(t.Space(2)).AlignItems(ui.Center)
				tools.Children(func() {
					tool := func(svg string, label string, fn func()) {
						btn := ui.ButtonBase(c).Size(t.Space(7), t.Space(7)).Radius(t.Space(3.5)).
							Center().Label(label)
						btn.Children(func() {
							icon.Icon(c, svg, t.Space(3), icon.WithColor(t.Text))
						})
						if btn.Hovered() {
							btn.Background(t.SurfaceHover)
						}
						if btn.Clicked() {
							fn()
						}
					}
					tool(icon.Minus, "缩小", func() {
						if z := *zoom - 0.25; z >= 0.25 {
							*zoom = z
						}
					})
					tool(icon.Plus, "放大", func() {
						if z := *zoom + 0.25; z <= 4 {
							*zoom = z
						}
					})
					tool(icon.Reload, "旋转", func() { *rotate += 90 })
					reset := ui.ButtonBase(c).Height(t.Space(7)).Padding(0, t.Space(3)).
						Radius(t.Space(3.5)).Center().Label("重置")
					reset.Children(func() {
						ui.Text(c, "1:1").TextColor(t.Text).FontSize(internal.ControlFont(t, internal.SizeSmall))
					})
					if reset.Hovered() {
						reset.Background(t.SurfaceHover)
					}
					if reset.Clicked() {
						*zoom, *rotate = 1, 0
					}
				})
			})
		})
	})
	return host
}

// ColorPicker 颜色选择（antd ColorPicker）：色块触发器 + 展开的取色面板，
// 复用 MyGo 的 ColorWell（点击/Esc/点外关闭，键盘可用）：
//
//	ant.ColorPicker(c, &app.accent)
func ColorPicker(c *ui.Context, color *ui.Color, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		o(cfg)
	}
	host := ui.Row(c).AlignItems(ui.Center)
	host.Children(func() {
		el := ui.ColorWell(c, color)
		applyControl(el, cfg)
	})
	return host
}

// ColorPanel 常驻的取色面板（antd ColorPicker 展开后的面板，不收起）。
func ColorPanel(c *ui.Context, color *ui.Color, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		o(cfg)
	}
	host := ui.Row(c).AlignItems(ui.Start)
	host.Children(func() {
		el := ui.ColorPicker(c, color)
		applyControl(el, cfg)
	})
	return host
}
