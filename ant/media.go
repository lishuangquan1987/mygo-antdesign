package ant

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// imagePreviewMotion 对齐 antd image/style/index.js:191-224（singleBtn 的
// `transition: all 300ms`）、:306-318（preview actions-action 的 `all 300ms`）：
// 未写 timing-function → CSS 默认 ease。作用于预览关闭/切换按钮的 hover 底色
// 与工具条图标 opacity。
var imagePreviewMotion = ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}

// imageHoverCoverMotion 对齐 antd 6.7.2 image/style/index.js:18-33：
// `.ant-image-cover` 的 `transition: opacity ${motionDurationSlow}`（300ms，
// 未写 timing-function → CSS 默认 ease）；hover / focus-visible 显示遮罩。
var imageHoverCoverMotion = ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}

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

// Image 图片（antd Image）：可指定显示宽度，默认可点击在全屏遮罩中放大预览
// （antd preview；原生 ui.Image 只是惰性图片，没有预览，不需要时用 ImagePreview(false)）：
//
//	ant.Image(img, ant.ImageWidth(40))
//	ant.Image(svg, ant.ImageWidth(8), ant.ImagePreview(false))
//
// v2 中预览的打开态与缩放 / 旋转由控件内部信号持有（视图只创建一次）；
// 参数仍收 ui.ImageSource，内部包成跟随函数交给 ui.Image。缩略图在 hover /
// focus-visible 时显示 antd 的 30% 黑遮罩与 Eye；预览底部工具条为 antd 的
// 药丸样式（缩小 / 放大 / 顺时针旋转 / 重置 1:1）。
func Image(src ui.ImageSource, opts ...ImageOption) ui.Element {
	c := ui.Current()
	cfg := &imageConfig{preview: true, maxWidth: 200}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	state := newImagePreviewState([]ui.ImageSource{src}, cfg.maxWidth)
	host := ui.Column().Style(s.Align(s.Start), s.Gap(t.Space(1)))
	host.Children(func() {
		if cfg.preview {
			imageThumb(t, cfg, func() ui.ImageSource { return src }, func() {
				state.index.Set(0)
				state.open.Set(true)
			})
			imagePreview(t, state)
		} else {
			ui.Image(func() ui.ImageSource { return src }).Style(imageDisplayAttrs(t, cfg)...)
		}
	})
	return host
}

// ImageGroup 组图（antd Image.PreviewGroup）：把多张图缩略排成一行，点击任一
// 张进入同一预览层；组图在预览左右显示切换按钮，并可键盘 ←/→ 切换。切换后
// 缩放 / 旋转重置。其余选项同 Image：ImageWidth 作用于每个缩略图，
// ImagePreview(false) 只展示不预览，ImageMaxWidth 作用于预览层。
//
//	ant.ImageGroup([]ui.ImageSource{first, second, third}, ant.ImageWidth(16))
func ImageGroup(items []ui.ImageSource, opts ...ImageOption) ui.Element {
	c := ui.Current()
	cfg := &imageConfig{preview: true, maxWidth: 200}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	state := newImagePreviewState(items, cfg.maxWidth)
	host := ui.Column().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(t.Space(1)))
	host.Children(func() {
		row := ui.Row().Style(s.Gap(t.Space(4)), s.Wrap(true), s.Align(s.Center))
		row.Children(func() {
			for i := range items {
				if cfg.preview {
					imageThumb(t, cfg, func() ui.ImageSource { return items[i] }, func() {
						state.index.Set(i)
						state.open.Set(true)
					})
				} else {
					ui.Image(func() ui.ImageSource { return items[i] }).Style(imageDisplayAttrs(t, cfg)...)
				}
			}
		})
		if cfg.preview && len(items) > 0 {
			imagePreview(t, state)
		}
	})
	return host
}

// imagePreviewState 是一次 Image / ImageGroup 的预览状态（构建视图时创建一次）。
type imagePreviewState struct {
	open     *ui.Signal[bool]
	index    *ui.Signal[int]
	zoom     *ui.Signal[float32]
	rotate   *ui.Signal[float32]
	items    []ui.ImageSource
	maxWidth float32
}

func newImagePreviewState(items []ui.ImageSource, maxWidth float32) *imagePreviewState {
	return &imagePreviewState{
		open:     ui.NewSignal(false),
		index:    ui.NewSignal(0),
		zoom:     ui.NewSignal(float32(1)),
		rotate:   ui.NewSignal(float32(0)),
		items:    items,
		maxWidth: maxWidth,
	}
}

func imageDisplayAttrs(t *ui.Theme, cfg *imageConfig) []s.Attr {
	attrs := []s.Attr{s.Radius(t.Radius)}
	if cfg.width > 0 {
		attrs = append(attrs, s.Width(t.Space(cfg.width)))
	}
	return attrs
}

// imageThumb 是带 hover / focus-visible 遮罩的缩略图按钮（antd .ant-image-cover：
// 30% 黑底 + Eye；遮罩透明度 300ms 过渡）。按钮是 Group，遮罩用 GroupHover；
// 键盘 focus-visible 用按钮的 FocusVisible 查询直接驱动遮罩透明度。
func imageThumb(t *ui.Theme, cfg *imageConfig, src func() ui.ImageSource, onOpen func()) ui.Element {
	box := ui.ButtonBase().Style(s.Padding(0), s.Radius(t.Radius), s.Position(s.Relative)).Label(loc().PreviewLabel).Group()
	box.Children(func() {
		ui.Image(src).Style(imageDisplayAttrs(t, cfg)...)
		cover := ui.Box().Style(
			s.Position(s.Absolute),
			s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
			s.Radius(t.Radius),
			s.Background(internal.Mask().Alpha(0.3)),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Opacity(func() float32 {
				if box.FocusVisible() {
					return 1
				}
				return 0
			}),
			ui.Animate(&ui.Transition{Animation: imageHoverCoverMotion, Opacity: true}),
			s.GroupHover(s.Opacity(1)),
		)
		cover.Children(func() {
			Icon(Eye, IconSizeDIP(t.Space(6)), IconColor(internal.OnMask()))
		})
	})
	box.OnClick(onOpen)
	return box
}

// imagePreview 是 antd Image preview：全屏 45% 黑遮罩 + 居中大图 + 右上角
// 圆形关闭 + 底部居中药丸工具条；组图另有两侧切换按钮与键盘 ←/→。
func imagePreview(t *ui.Theme, st *imagePreviewState) {
	count := len(st.items)
	step := func(delta int) {
		if count <= 1 {
			return
		}
		next := st.index.Peek() + delta
		if next < 0 || next >= count {
			return
		}
		st.index.Set(next)
		st.zoom.Set(1)
		st.rotate.Set(0)
	}
	keyFn := func(k ui.KeyEvent) bool {
		if k.Mods != 0 {
			return false
		}
		switch k.Key {
		case ui.KeyLeft:
			step(-1)
			return true
		case ui.KeyRight:
			step(1)
			return true
		}
		return false
	}
	ui.DialogBase(st.open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(internal.Mask()))
		panel.Style(
			s.Background(internal.Transparent()),
			s.Padding(0),
			s.Gap(t.Space(3)),
			s.Align(s.Center),
		)
		if count > 1 {
			// 与轨迹/引导一致：backdrop 与 panel 都接键盘，焦点落在哪都能切换。
			backdrop.OnKey(keyFn)
			panel.OnKey(keyFn)
		}
		// 关闭、切换、工具条都相对 backdrop 定位（s.Attach 相对父容器）。
		backdrop.Children(func() {
			// 关闭按钮：右上 32px 圆形，默认 10% 黑底（antd singleBtn），hover 20%。
			closeBtn := ui.ButtonBase().Style(
				s.Width(t.Space(8)),
				s.Height(t.Space(8)),
				s.Radius(t.Space(4)),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Background(internal.Mask().Alpha(0.1)),
				s.Hover(s.Background(internal.Mask().Alpha(0.2))),
				ui.Animate(&ui.Transition{Animation: imagePreviewMotion, Colors: true}),
				s.Attach(s.AnchorTopRight, s.AnchorTopRight),
				s.Margin(t.Space(3), t.Space(3), 0, 0),
			).Label(loc().Close)
			closeBtn.Children(func() {
				Icon(Close, IconSizeDIP(t.Space(4)), IconColor(internal.OnMask()))
			})
			closeBtn.OnClick(func() {
				st.open.Set(false)
			})

			if count > 1 {
				switchBtn := func(anchor s.Anchor, margin s.Attr, svg, label string, delta int, atEnd func() bool) {
					btn := ui.ButtonBase().Style(
						s.Width(t.Space(10)),
						s.Height(t.Space(10)),
						s.Radius(t.Space(5)),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Background(internal.Mask().Alpha(0.1)),
						s.Hover(s.Background(internal.Mask().Alpha(0.2))),
						ui.Animate(&ui.Transition{Animation: imagePreviewMotion, Colors: true, Opacity: true}),
						s.Attach(anchor, anchor),
						margin,
						s.Opacity(func() float32 {
							if atEnd() {
								return 0.25
							}
							return 1
						}),
					).Label(label)
					btn.Children(func() {
						Icon(svg, IconSizeDIP(t.Space(4)), IconColor(internal.OnMask()))
					})
					btn.OnClick(func() { step(delta) })
				}
				switchBtn(s.AnchorLeft, s.Margin(0, 0, 0, t.Space(3)), Left, loc().FindPrevious, -1, func() bool { return st.index.Get() <= 0 })
				switchBtn(s.AnchorRight, s.Margin(0, t.Space(3), 0, 0), Right, loc().FindNext, 1, func() bool { return st.index.Get() >= count-1 })
			}

			// 底部工具条：antd footer actions 是 100 圆角的药丸，底色
			// colorBgMask@0.1（不是 45% 实黑），按钮透明、图标白色 65%→85%。
			tools := ui.Row().Style(
				s.Gap(t.Space(2)),
				s.Align(s.Center),
				s.Padding(0, t.Space(4)),
				s.Radius(t.Space(25)),
				s.Background(internal.Mask().Alpha(0.1)),
				s.Attach(s.AnchorBottom, s.AnchorBottom),
				s.Margin(0, 0, t.Space(8), 0),
			)
			tools.Children(func() {
				tool := func(svg string, label string, fn func()) {
					btn := ui.ButtonBase().Style(
						s.Width(t.Space(8)),
						s.Height(t.Space(8)),
						s.Radius(t.Space(4)),
						s.Align(s.Center),
						s.Justify(s.Center),
					).Label(label).Group()
					btn.Children(func() {
						Icon(svg, IconSizeDIP(t.Space(4)), IconColor(internal.OnMask())).
							Style(s.Opacity(0.65), s.GroupHover(s.Opacity(0.85)),
								ui.Animate(&ui.Transition{Animation: imagePreviewMotion, Opacity: true}))
					})
					btn.OnClick(func() {
						fn()
					})
				}
				tool(Minus, loc().PreviewZoomOut, func() {
					if z := st.zoom.Peek() - 0.25; z >= 0.25 {
						st.zoom.Set(z)
					}
				})
				tool(Plus, loc().PreviewZoomIn, func() {
					if z := st.zoom.Peek() + 0.25; z <= 4 {
						st.zoom.Set(z)
					}
				})
				tool(Reload, loc().PreviewRotate, func() { st.rotate.Set(st.rotate.Peek() + 90) })
				reset := ui.ButtonBase().Style(
					s.Height(t.Space(8)),
					s.Padding(0, t.Space(2)),
					s.Radius(t.Space(4)),
					s.Align(s.Center),
					s.Justify(s.Center),
				).Label(loc().PreviewReset).Group()
				reset.Children(func() {
					ui.Text("1:1").Style(
						s.TextColor(internal.OnMask()),
						s.Opacity(0.65),
						s.GroupHover(s.Opacity(0.85)),
						s.FontSize(internal.ControlFont(t, internal.SizeSmall)),
						ui.Animate(&ui.Transition{Animation: imagePreviewMotion, Opacity: true}),
					)
				})
				reset.OnClick(func() {
					st.zoom.Set(1)
					st.rotate.Set(0)
				})
			})
		})
		panel.Children(func() {
			ui.Image(func() ui.ImageSource { return st.items[st.index.Get()] }).Style(
				s.MaxWidth(t.Space(st.maxWidth)),
				s.MaxHeight(t.Space(150)),
				s.Scale(st.zoom),
				s.Rotate(st.rotate),
			)
		})
	})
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
			// antd color-picker/style/index.js:203-213 的 trigger 声明
			// transition: all 200ms（缺省 CSS ease）。本库 hover 边框、展开后
			// 描边主色与 2px 10% 光环都由 Colors / Shadow 补间。
			ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true, Shadow: true}),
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
			// antd 取色面板浮层使用 colorBgElevated（暗色比容器亮一档，
			// 与 PopupPanel 同源）；不能用普通 Surface 在暗色里和页面同色。
			s.Background(internal.BgElevated(t)),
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
