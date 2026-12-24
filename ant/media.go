package ant

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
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
//	ant.Image(img, ant.ImageWidth(40))
//	ant.Image(svg, ant.ImageWidth(8), ant.ImagePreview(false))
//
// v2 中预览的打开态与缩放 / 旋转由控件内部信号持有（视图只创建一次）；
// 参数仍收 ui.ImageSource，内部包成跟随函数交给 ui.Image。
func Image(src ui.ImageSource, opts ...ImageOption) ui.Element {
	c := ui.Current()
	cfg := &imageConfig{preview: true, maxWidth: 200}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	// 预览状态在组件（图像）级别创建一次：关闭预览不重置缩放 / 旋转（对齐 antd）。
	open := ui.NewSignal(false)
	zoom := ui.NewSignal(float32(1))
	rotate := ui.NewSignal(float32(0))
	// ui.Image 接收函数 / 信号 / 记忆值，这里源在创建时固定，包成闭包。
	imgSrc := func() ui.ImageSource { return src }

	imgAttrs := func() []s.Attr {
		attrs := []s.Attr{s.Radius(t.Radius)}
		if cfg.width > 0 {
			attrs = append(attrs, s.Width(t.Space(cfg.width)))
		}
		return attrs
	}

	host := ui.Column().Style(s.Align(s.Start), s.Gap(t.Space(1)))
	host.Children(func() {
		if cfg.preview {
			box := ui.ButtonBase().Style(s.Padding(0), s.Radius(t.Radius)).Label(loc().PreviewLabel)
			box.Children(func() {
				ui.Image(imgSrc).Style(imgAttrs()...)
			})
			box.OnClick(func() {
				open.Set(true)
			})
		} else {
			ui.Image(imgSrc).Style(imgAttrs()...)
		}
		// 预览：antd Image preview 是「全屏黑色遮罩 + 居中大图 + 底部工具条 +
		// 右上角关闭」，没有白色面板。此前用 ui.Modal 会在图外裹一层白底
		// 对话框，既不符合 antd，也看不出来是预览。
		ui.DialogBase(open, func(backdrop, panel ui.Element) {
			backdrop.Style(s.Background(internal.Mask()))
			panel.Style(
				s.Background(internal.Transparent()),
				s.Padding(0),
				s.Gap(t.Space(3)),
				s.Align(s.Center),
			)
			// 关闭按钮与底部工具条相对遮罩定位：s.Attach 相对父容器，
			// 因此把它们挂到 backdrop 下（而非居中的 panel 内）。
			backdrop.Children(func() {
				// 关闭按钮固定在遮罩右上角（antd 的 closeIcon 位置）。
				closeBtn := ui.ButtonBase().Style(
					s.Width(t.Space(8)),
					s.Height(t.Space(8)),
					s.Radius(t.Space(4)),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Hover(s.Background(internal.OnMaskHover())),
					s.Attach(s.AnchorTopRight, s.AnchorTopRight),
					s.Margin(t.Space(4), t.Space(5), 0, 0),
				).Label(loc().Close)
				closeBtn.Children(func() {
					Icon(Close, IconSizeDIP(t.Space(3.5)), IconColor(internal.OnMask()))
				})
				closeBtn.OnClick(func() {
					open.Set(false)
				})

				// 底部工具条：半透明黑底 + 白色图标（antd preview 的 toolbar 固定在
				// 视口底部居中，不随图片大小浮动）。
				tools := ui.Row().Style(
					s.Gap(t.Space(1)),
					s.Align(s.Center),
					s.Padding(t.Space(1), t.Space(2)),
					s.Radius(t.Radius),
					s.Background(internal.Mask()),
					s.Attach(s.AnchorBottom, s.AnchorBottom),
					s.Margin(0, 0, t.Space(8), 0),
				)
				tools.Children(func() {
					tool := func(svg string, label string, fn func()) {
						btn := ui.ButtonBase().Style(
							s.Width(t.Space(8)),
							s.Height(t.Space(8)),
							s.Radius(t.Radius),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.Hover(s.Background(internal.OnMaskHover())),
						).Label(label)
						btn.Children(func() {
							Icon(svg, IconSizeDIP(t.Space(3.5)), IconColor(internal.OnMask()))
						})
						btn.OnClick(func() {
							fn()
						})
					}
					tool(Minus, loc().PreviewZoomOut, func() {
						if z := zoom.Peek() - 0.25; z >= 0.25 {
							zoom.Set(z)
						}
					})
					tool(Plus, loc().PreviewZoomIn, func() {
						if z := zoom.Peek() + 0.25; z <= 4 {
							zoom.Set(z)
						}
					})
					tool(Reload, loc().PreviewRotate, func() { rotate.Set(rotate.Peek() + 90) })
					reset := ui.ButtonBase().Style(
						s.Height(t.Space(8)),
						s.Padding(0, t.Space(2)),
						s.Radius(t.Radius),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Hover(s.Background(internal.OnMaskHover())),
					).Label(loc().PreviewReset)
					reset.Children(func() {
						ui.Text("1:1").Style(
							s.TextColor(internal.OnMask()),
							s.FontSize(internal.ControlFont(t, internal.SizeSmall)),
						)
					})
					reset.OnClick(func() {
						zoom.Set(1)
						rotate.Set(0)
					})
				})
			})
			panel.Children(func() {
				ui.Image(imgSrc).Style(
					s.MaxWidth(t.Space(cfg.maxWidth)),
					s.MaxHeight(t.Space(150)),
					s.Scale(zoom),
					s.Rotate(rotate),
				)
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
//	accent := ui.NewSignal(s.Hex("#1677ff"))
//	ant.ColorPicker(accent)
func ColorPicker(color *ui.Signal[s.Color], opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)
	host := ui.Row().Style(s.Align(s.Center))
	open := ui.NewSignal(false)
	var trig ui.Element
	inv := formItemInvalidSnapshot()
	host.Children(func() {
		size := internal.ControlHeight(t, cfg.size)
		invalid := inv.staticForStyle()
		baseBorder := controlBorderWith(t, cfg, invalid)
		statusColor := inputStatusBaseWith(t, cfg.inputStatus(), invalid)
		attrs := []s.Attr{
			s.Width(size),
			s.Height(size),
			s.Align(s.Center),
			s.Justify(s.Center),
			// antd genSizeStyle：触发器圆角 6 / 4 / 8 随 Size(Small/Middle/Large)。
			s.Radius(internal.ControlRadius(t, cfg.size)),
			s.BorderWidth(1),
			s.BorderColor(baseBorder),
			s.Background(s.Palette.Surface),
		}
		if cfg.disabled {
			attrs = append(attrs, s.Background(internal.FillDisabled(t)))
		} else {
			attrs = append(attrs,
				s.Hover(s.BorderColor(inputStatusColorWith(t, cfg.inputStatus(), invalid))),
				// antd trigger-active（面板展开 / 触发按钮激活）：描边转主色（错误/警告
				// 态取各自语义色）+ controlOutline 2px 同色 10% 光环。
				s.Dynamic(func() s.Attr {
					if !open.Get() {
						return s.Of(s.BorderColor(baseBorder))
					}
					return s.Of(
						s.BorderColor(statusColor),
						s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 2, Color: statusColor.Alpha(0.1)}),
					)
				}),
			)
		}
		trig = ui.ButtonBase().Style(attrs...).Label(loc().ColorPickerLabel)
		trig = bindFormInvalidControl(trig, t, cfg, inv)
		if cfg.label != "" {
			trig.Label(cfg.label)
		}
		if cfg.disabled {
			trig = trig.Disabled(true).DimDisabled(false)
		}
		trig.Children(func() {
			// antd genSizeStyle：内色块 medium 24×24 / small 16×16 / large 32×32；
			// 圆角分别取 borderRadiusSM(4) / borderRadiusXS(2) / borderRadius(6)。
			inner := t.Space(6)                                          // antd 24px
			innerRadius := internal.ControlRadius(t, internal.SizeSmall) // 6→4
			switch cfg.size {
			case internal.SizeSmall:
				inner = t.Space(4)
				innerRadius = internal.ControlRadius(t, internal.SizeSmall) / 2
			case internal.SizeLarge:
				inner = t.Space(8)
				innerRadius = t.Radius
			}
			ui.Box().Style(
				s.Width(inner),
				s.Height(inner),
				s.Radius(innerRadius),
				s.Background(color),
				s.BorderWidth(1),
				s.BorderColor(internal.SplitColor(t)),
			)
		})
		trig.OnClick(func() {
			if cfg.disabled {
				return
			}
			open.Set(!open.Peek())
		})
	})
	ui.PopoverBase(trig, open, func(panel ui.Element) {
		internal.PopupPanel(t, panel)
		el := ui.ColorPicker(color)
		bindPickerOnChange(el, cfg)
		applyControl(el, cfg)
	})
	return host
}

// ColorPanel 常驻的取色面板（antd ColorPicker 展开后的面板，不收起）。
// 共享选项 Disabled / OnChange / AriaLabel 可用；其余不生效。
func ColorPanel(color *ui.Signal[s.Color], opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	// 常驻色板套 antd 浮层面板：容器白底、12px 内边距、圆角、描边与阴影，
	// 不直接铺在页面灰底上。
	t := ui.Untrack(c.Theme)
	host := ui.Row().Style(s.Align(s.Start))
	host.Children(func() {
		panel := ui.Column().Style(
			s.Padding(t.Space(3)),
			s.Radius(t.Radius+t.Space(0.5)),
			s.Background(s.Palette.Surface),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Shadow(s.BoxShadow{X: 0, Y: 6, Blur: 16, Spread: 0, Color: internal.PanelShadow(t)}),
		)
		panel.Children(func() {
			el := ui.ColorPicker(color)
			// AriaLabel：godoc 一直声明可用，实现漏接（矩阵测试现在逐格验证）。
			if cfg.label != "" {
				el.Label(cfg.label)
			}
			bindPickerOnChange(el, cfg)
			applyControl(el, cfg)
		})
	})
	return host
}

// bindPickerOnChange 把 cfg.onChg 接到原生 ui.ColorPicker 的 OnChange（用户改色
// 触发，带禁用守卫）。
func bindPickerOnChange(el ui.Element, cfg *controlConfig) {
	if cfg.onChg == nil {
		return
	}
	onChg, disabled := cfg.onChg, cfg.disabled
	el.OnChange(func() {
		if disabled {
			return
		}
		onChg()
	})
}
