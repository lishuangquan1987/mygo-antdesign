package ant

import (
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
func Image(c *ui.Context, src ui.ImageSource, opts ...ImageOption) ui.Element {
	cfg := &imageConfig{preview: true, maxWidth: 200}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()

	host := ui.Column(c).AlignItems(ui.Start).Gap(t.Space(1))
	open := ui.Local(host, "ant.image.open", func() bool { return false })
	host.Children(func() {
		if cfg.preview {
			box := ui.ButtonBase(c).Padding(0).Radius(t.Radius).Label(loc().PreviewLabel)
			// antd image/style/index.js:18-29：.ant-image-cover 覆盖图片整块
			// 的预览触发层 cursor:pointer（悬停显隐不改 cursor）。
			box.Cursor(ui.CursorPointer)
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
		// 预览：antd Image preview 是「全屏黑色遮罩 + 居中大图 + 底部工具条 +
		// 右上角关闭」，没有白色面板。此前用 ui.Modal 会在图外裹一层白底
		// 对话框，既不符合 antd，也看不出来是预览。
		ui.DialogBase(c, open, func(backdrop, panel ui.Element) {
			backdrop.Background(internal.Mask())
			panel.Background(internal.Transparent()).Padding(0).Gap(t.Space(3)).AlignItems(ui.Center)
			// 缩放 / 旋转 / 重置。状态由 ui.Local 持有，关闭预览不重置（对齐 antd）。
			zoom := ui.Local(host, "ant.image.zoom", func() float32 { return 1 })
			rotate := ui.Local(host, "ant.image.rotate", func() float32 { return 0 })

			// 关闭按钮固定在遮罩右上角（antd 的 closeIcon 位置）。
			closeBtn := ui.ButtonBase(c).Size(t.Space(8), t.Space(8)).Radius(t.Space(4)).Center().Label(loc().Close)
			// antd image/style/index.js:191-210/258-263：preview-close
			// 共用 singleBtn，cursor:pointer。
			closeBtn.Cursor(ui.CursorPointer)
			closeBtn.AttachTo(backdrop, ui.AnchorTopRight, ui.AnchorTopRight)
			closeBtn.Margin(t.Space(4), t.Space(5), 0, 0)
			if closeBtn.Hovered() {
				closeBtn.Background(internal.OnMaskHover())
			}
			closeBtn.Children(func() {
				Icon(c, Close, IconSizeDIP(t.Space(3.5)), IconColor(internal.OnMask()))
			})
			if closeBtn.Clicked() {
				*open = false
			}

			panel.Children(func() {
				ui.Image(c, src).MaxWidth(t.Space(cfg.maxWidth)).MaxHeight(t.Space(150)).
					Scale(*zoom, *zoom).Rotate(*rotate)
			})

			// 底部工具条：半透明黑底 + 白色图标（antd preview 的 toolbar 固定在
			// 视口底部居中，不随图片大小浮动）。
			tools := ui.Row(c).Gap(t.Space(1)).AlignItems(ui.Center).
				Padding(t.Space(1), t.Space(2)).
				Radius(t.Radius).Background(internal.Mask())
			tools.AttachTo(backdrop, ui.AnchorBottom, ui.AnchorBottom)
			tools.Margin(0, 0, t.Space(8), 0)
			tools.Children(func() {
				tool := func(svg string, label string, fn func()) {
					btn := ui.ButtonBase(c).Size(t.Space(8), t.Space(8)).Radius(t.Radius).
						Center().Label(label)
					// antd image/style/index.js:306-323：preview-actions-action
					// 启用时 pointer（v1 工具按钮无 disabled 状态，见文档边界）。
					btn.Cursor(ui.CursorPointer)
					btn.Children(func() {
						Icon(c, svg, IconSizeDIP(t.Space(3.5)), IconColor(internal.OnMask()))
					})
					if btn.Hovered() {
						btn.Background(internal.OnMaskHover())
					}
					if btn.Clicked() {
						fn()
					}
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
				reset := ui.ButtonBase(c).Height(t.Space(8)).Padding(0, t.Space(2)).
					Radius(t.Radius).Center().Label(loc().PreviewReset)
				// v1 既有的「1:1」重置扩展动作复用 antd image/style/
				// index.js:306-323 preview-actions-action 的 pointer 语义。
				reset.Cursor(ui.CursorPointer)
				reset.Children(func() {
					ui.Text(c, "1:1").TextColor(internal.OnMask()).FontSize(internal.ControlFont(t, internal.SizeSmall))
				})
				if reset.Hovered() {
					reset.Background(internal.OnMaskHover())
				}
				if reset.Clicked() {
					*zoom, *rotate = 1, 0
				}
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
func ColorPicker(c *ui.Context, color *ui.Color, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := c.Theme()
	host := ui.Row(c).AlignItems(ui.Center)
	open := ui.Local(host, "ant.colorpicker.open", func() bool { return false })
	var trig ui.Element
	host.Children(func() {
		size := internal.ControlHeight(t, cfg.size)
		trig = ui.ButtonBase(c).Size(size, size).Center().Radius(t.Radius).
			Border(1, controlBorder(t, cfg)).Background(t.Surface).Label(loc().ColorPickerLabel)
		if cfg.label != "" {
			trig.Label(cfg.label)
		}
		if cfg.disabled {
			trig.Disabled(true).DimDisabled(false).Background(internal.FillDisabled(t))
		} else if trig.Hovered() {
			trig.Border(1, inputStatusColor(t, cfg.inputStatus()))
		}
		// antd color-picker/style/index.js:203-212 的 trigger 明示
		// cursor:pointer（:236-243 的 trigger-disabled 覆盖为
		// cursor:not-allowed）；v1 的 ButtonBase 触发器不自带 cursor。
		if cfg.disabled {
			trig.Cursor(ui.CursorNotAllowed)
		} else {
			trig.Cursor(ui.CursorPointer)
		}
		trig.Children(func() {
			inner := t.Space(6) // antd 色块 24px
			if cfg.size == internal.SizeSmall {
				inner = t.Space(4)
			}
			ui.Box(c).Size(inner, inner).Radius(internal.ControlRadius(t, Small)).
				Background(*color).Border(1, internal.SplitColor(t))
		})
		if trig.Clicked() {
			*open = !*open
		}
	})
	if cfg.disabled {
		*open = false
	}
	ui.PopoverBase(c, trig, open, func(panel ui.Element) {
		internal.PopupPanel(t, panel)
		el := ui.ColorPicker(c, color)
		applyControl(el, cfg)
	})
	return host
}

// ColorPanel 常驻的取色面板（antd ColorPicker 展开后的面板，不收起）。
// 共享选项 Disabled / OnChange / AriaLabel 可用；其余不生效。
func ColorPanel(c *ui.Context, color *ui.Color, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	// 常驻色板套 antd 浮层面板：容器白底、12px 内边距、圆角、描边与阴影，
	// 不直接铺在页面灰底上。
	t := c.Theme()
	host := ui.Row(c).AlignItems(ui.Start)
	host.Children(func() {
		panel := ui.Column(c).Padding(t.Space(3)).
			Radius(t.Radius+t.Space(0.5)).
			Background(t.Surface).Border(1, t.Border).
			Shadow(0, 6, 16, 0, internal.PanelShadow(t))
		panel.Children(func() {
			el := ui.ColorPicker(c, color)
			// AriaLabel：godoc 一直声明可用，实现漏接（矩阵测试现在逐格验证）。
			if cfg.label != "" {
				el.Label(cfg.label)
			}
			applyControl(el, cfg)
		})
	})
	return host
}
