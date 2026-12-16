package ant

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// ImageOption 定制 Image。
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

// Image 图片（antd Image）：可指定显示宽度，默认可点击在模态框中放大预览
// （antd preview；原生 ui.Image 只是惰性图片，没有预览，不需要时用 ImagePreview(false)）：
//
//	ant.Image(c, img, ant.ImageWidth(40))
//	ant.Image(c, svg, ant.ImageWidth(8), ant.ImagePreview(false))
func Image(src ui.ImageSource, opts ...ImageOption) ui.Element {
	c := ui.Current()
	cfg := &imageConfig{preview: true, maxWidth: 200}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()

	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	host := ui.Column().Style(s.Align(s.Start), s.Gap(t.Space(1)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(host, "ant.image.open", func() bool { return false })
	host.Children(func() {
		if cfg.preview {
			box := ui.ButtonBase().Style(s.Padding(0), s.Radius(t.Radius)).Label(loc().PreviewLabel)
			box.Children(func() {
				img := ui.Image(src)
				if cfg.width > 0 {
					// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
					img.Width(t.Space(cfg.width))
				}
				// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
				img.Radius(t.Radius)
			})
			// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			box.OnClick(func() {
				*open = true
			})
		} else {
			img := ui.Image(src)
			if cfg.width > 0 {
				// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
				img.Width(t.Space(cfg.width))
			}
			// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
			img.Radius(t.Radius)
		}
		// 预览：antd Image preview 是「全屏黑色遮罩 + 居中大图 + 底部工具条 +
		// 右上角关闭」，没有白色面板。此前用 ui.Modal 会在图外裹一层白底
		// 对话框，既不符合 antd，也看不出来是预览。
		ui.DialogBase(open, func(backdrop, panel ui.Element) {
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			backdrop.Background(internal.Mask())
			// TODO(mygo 1.0): .AlignItems is an attribute now: put s.Align(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			panel.Background(internal.Transparent()).Padding(0).Gap(t.Space(3)).AlignItems(s.Center)
			// 缩放 / 旋转 / 重置。状态由 ui.Local 持有，关闭预览不重置（对齐 antd）。
			zoom := ui.Local(host, "ant.image.zoom", func() float32 { return 1 })
			rotate := ui.Local(host, "ant.image.rotate", func() float32 { return 0 })

			// 关闭按钮固定在遮罩右上角（antd 的 closeIcon 位置）。
			// TODO(mygo 1.0): .Size(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Radius(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			closeBtn := ui.ButtonBase().Style(s.Width(t.Space(8)), s.Height(t.Space(8)), s.Radius(t.Space(4)), s.Align(s.Center), s.Justify(s.Center)).Label(loc().Close)
			// TODO(mygo 1.0): .AttachTo is not in 1.0: see docs/ui/migration.md
			closeBtn.AttachTo(backdrop, s.AnchorTopRight, s.AnchorTopRight)
			// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
			closeBtn.Margin(t.Space(4), t.Space(5), 0, 0)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if closeBtn.Hovered() {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				closeBtn.Background(internal.OnMaskHover())
			}
			closeBtn.Children(func() {
				Icon(Close, IconSizeDIP(t.Space(3.5)), IconColor(internal.OnMask()))
			})
			closeBtn.OnClick(func() {
				*open = false
			})

			panel.Children(func() {
				// TODO(mygo 1.0): .MaxWidth(t.Space(cfg.maxWidth)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .MaxHeight(t.Space(150)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				ui.Image(src).Style(s.MaxWidth(t.Space(cfg.maxWidth)), s.MaxHeight(t.Space(150))).
					Scale(*zoom, *zoom).Rotate(*rotate)
			})

			// 底部工具条：半透明黑底 + 白色图标（antd preview 的 toolbar 固定在
			// 视口底部居中，不随图片大小浮动）。
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			tools := ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(2)), s.Radius(t.Radius), s.Background(internal.Mask()))
			tools.AttachTo(backdrop, s.AnchorBottom, s.AnchorBottom)
			// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
			tools.Margin(0, 0, t.Space(8), 0)
			tools.Children(func() {
				tool := func(svg string, label string, fn func()) {
					// TODO(mygo 1.0): .Size(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					btn := ui.ButtonBase().Style(s.Width(t.Space(8)), s.Height(t.Space(8)), s.Radius(t.Radius), s.Align(s.Center), s.Justify(s.Center)).Label(label)
					btn.Children(func() {
						Icon(svg, IconSizeDIP(t.Space(3.5)), IconColor(internal.OnMask()))
					})
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					if btn.Hovered() {
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						btn.Background(internal.OnMaskHover())
					}
					btn.OnClick(func() {
						fn()
					})
				}
				tool(Minus, loc().PreviewZoomOut, func() {
					if z := *zoom - 0.25; z >= 0.25 {
						*zoom = z
					}
				})
				tool(Plus, loc().PreviewZoomIn, func() {
					if z := *zoom + 0.25; z <= 4 {
						*zoom = z
					}
				})
				tool(Reload, loc().PreviewRotate, func() { *rotate += 90 })
				// TODO(mygo 1.0): .Height(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				reset := ui.ButtonBase().Style(s.Height(t.Space(8)), s.Padding(0, t.Space(2)), s.Radius(t.Radius), s.Align(s.Center), s.Justify(s.Center)).Label(loc().PreviewReset)
				reset.Children(func() {
					ui.Text("1:1").Style(s.TextColor(internal.OnMask()), s.FontSize(internal.ControlFont(t, internal.SizeSmall)))
				})
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				if reset.Hovered() {
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					reset.Background(internal.OnMaskHover())
				}
				// TODO(mygo 1.0): this handler changes *zoom, *rotate, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				reset.OnClick(func() {
					*zoom, *rotate = 1, 0
				})
			})
		})
	})
	return host
}

// ColorPicker 颜色选择（antd ColorPicker）：32px 描边触发器内嵌 24px 色块，
// 点击展开取色面板（面板复用 MyGo 的 ColorPicker；Esc / 点外关闭）。与原生
// ui.ColorPicker(c, color) 同名不同义：原生是常驻的取色面板（对应 ant.ColorPanel），
// 本控件是「色块触发器 + 弹出面板」，对应原生 ui.ColorWell。共享选项中 Size /
// Disabled / OnChange / AriaLabel / Invalid（含 Warning）可用；Loading /
// Placeholder / AllowClear / OnClick 不生效：
//
//	ant.ColorPicker(c, &app.accent)
func ColorPicker(color *s.Color, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := c.Theme()
	host := ui.Row().Style(s.Align(s.Center))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(host, "ant.colorpicker.open", func() bool { return false })
	var trig ui.Element
	host.Children(func() {
		size := internal.ControlHeight(t, cfg.size)
		// TODO(mygo 1.0): .Size(size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		trig = ui.ButtonBase().Style(s.Width(size), s.Height(size), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(controlBorder(t, cfg)), s.Background(s.Palette.
			Surface)).Label(loc().ColorPickerLabel)
		if cfg.label != "" {
			trig.Label(cfg.label)
		}
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if cfg.disabled {
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			trig.Disabled(true).DimDisabled(false).Background(internal.FillDisabled(t))
		} else if trig.Hovered() {
			// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
			trig.Border(1, inputStatusColor(t, cfg.inputStatus()))
		}
		trig.Children(func() {
			inner := t.Space(6) // antd 色块 24px
			if cfg.size == internal.SizeSmall {
				inner = t.Space(4)
			}
			// TODO(mygo 1.0): .Size(inner) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(*color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Width(inner), s.Height(inner), s.Radius(internal.ControlRadius(t, Small)), s.Background(*color), s.BorderWidth(1), s.BorderColor(internal.SplitColor(t)))
		})
		// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		trig.OnClick(func() {
			*open = !*open
		})
	})
	if cfg.disabled {
		*open = false
	}
	ui.PopoverBase(trig, open, func(panel ui.Element) {
		internal.PopupPanel(t, panel)
		el := ui.ColorPicker(color)
		applyControl(el, cfg)
	})
	return host
}

// ColorPanel 常驻的取色面板（antd ColorPicker 展开后的面板，不收起）。
// 共享选项 Disabled / OnChange / AriaLabel 可用；其余不生效。
func ColorPanel(color *s.Color, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	// 常驻色板套 antd 浮层面板：容器白底、12px 内边距、圆角、描边与阴影，
	// 不直接铺在页面灰底上。
	t := c.Theme()
	host := ui.Row().Style(s.Align(s.Start))
	host.Children(func() {
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Radius(t.Radius + t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		panel := ui.Column().Style(s.Padding(t.Space(3)), s.Radius(t.Radius+t.Space(0.5)), s.Background(s.Palette.
			Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border), s.Shadow(s.BoxShadow{X: 0, Y: 6, Blur: 16, Spread: 0, Color: internal.PanelShadow(t)}))
		panel.Children(func() {
			el := ui.ColorPicker(color)
			// AriaLabel：godoc 一直声明可用，实现漏接（矩阵测试现在逐格验证）。
			if cfg.label != "" {
				el.Label(cfg.label)
			}
			applyControl(el, cfg)
		})
	})
	return host
}
