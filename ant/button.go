package ant

import (
	"regexp"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// SizeKind 控件尺寸档（antd size）。提供 Small / Middle / Large 常量
// （antd 6.3 起把 middle 更名为 medium，取值含义不变）。
type SizeKind = internal.SizeKind

const (
	Small  = internal.SizeSmall
	Middle = internal.SizeMiddle
	Large  = internal.SizeLarge
)

// ButtonColorKind 对齐 antd Button 的 color 属性（选项 ButtonColor 的取值类型）。
type ButtonColorKind string

const (
	ColorDefault  ButtonColorKind = "default"
	ColorPrimary  ButtonColorKind = "primary"
	ColorDanger   ButtonColorKind = "danger"
	ColorPurple   ButtonColorKind = "purple"
	ColorGeekblue ButtonColorKind = "geekblue"
	ColorCyan     ButtonColorKind = "cyan"
	ColorMagenta  ButtonColorKind = "magenta"
)

// ButtonVariantKind 对齐 antd Button 的 variant 属性（选项 ButtonVariant 的取值类型）。
type ButtonVariantKind string

const (
	VariantSolid    ButtonVariantKind = "solid"
	VariantOutlined ButtonVariantKind = "outlined"
	VariantDashed   ButtonVariantKind = "dashed"
	VariantFilled   ButtonVariantKind = "filled"
	VariantText     ButtonVariantKind = "text"
	VariantLink     ButtonVariantKind = "link"
)

// ButtonShapeKind 按钮形状（antd shape；选项 ButtonShape 的取值类型）。
type ButtonShapeKind string

const (
	ShapeDefault ButtonShapeKind = "default"
	ShapeCircle  ButtonShapeKind = "circle" // 圆形：图标按钮为正圆
	ShapeRound   ButtonShapeKind = "round"  // 胶囊：两端半圆
)

// ButtonIconPlacementKind 按钮图标位置（antd iconPlacement；选项 ButtonIconPlacement 的取值类型）。
type ButtonIconPlacementKind string

const (
	IconPlacementStart ButtonIconPlacementKind = "start"
	IconPlacementEnd   ButtonIconPlacementKind = "end"
)

// Primary 主按钮（antd type="primary"，等价 VariantSolid + ColorPrimary）。
func Primary() ControlOption {
	return func(c *controlConfig) { c.variant = VariantSolid; c.color = ColorPrimary }
}

// Dashed 虚线按钮（antd type="dashed"，等价 VariantDashed）。
func Dashed() ControlOption {
	return func(c *controlConfig) { c.variant = VariantDashed }
}

// ButtonText 文字按钮（antd type="text"，等价 VariantText）。
func ButtonText() ControlOption {
	return func(c *controlConfig) { c.variant = VariantText }
}

// ButtonLink 链接按钮（antd type="link"，等价 VariantLink + ColorPrimary）。
func ButtonLink() ControlOption {
	return func(c *controlConfig) { c.variant = VariantLink; c.color = ColorPrimary }
}

// ButtonColor 设置按钮色彩（antd color 属性）。与 ButtonVariant 组合可派生
// 更多变体；默认 ColorDefault（灰系）。
func ButtonColor(v ButtonColorKind) ControlOption {
	return func(c *controlConfig) { c.color = v }
}

// ButtonVariant 设置按钮变体（antd variant 属性）。默认
// VariantOutlined。
func ButtonVariant(v ButtonVariantKind) ControlOption {
	return func(c *controlConfig) { c.variant = v }
}

// Danger 危险变体（antd danger）。
func Danger() ControlOption { return func(c *controlConfig) { c.danger = true } }

// Size 设置尺寸档。
func Size(s SizeKind) ControlOption { return func(c *controlConfig) { c.size = s } }

// Loading 加载态（antd loading）：禁点。Button 整颗按钮 65% 不透明度并在文字前
// 显示加载指示；Switch 在滑块内显示旋转指示。其余收 ControlOption 的控件暂不支持。
func Loading(b bool) ControlOption { return func(c *controlConfig) { c.loading = b } }

// Disabled 禁用（antd disabled）。按钮为 antd 禁用配色（浅灰底、25% 文字、
// 灰描边），其余控件各自按 antd 的禁用态绘制。
func Disabled(b bool) ControlOption { return func(c *controlConfig) { c.disabled = b } }

// Block 宽度撑满父容器（antd block）。
func Block() ControlOption { return func(c *controlConfig) { c.block = true } }

// Ghost 幽灵按钮：背景透明，文字与描边保留变体色；默认色幽灵为白字白描边，
// 用于深色 / 花色背景（antd ghost）。实底变体会按 antd 规则转为描边。
func Ghost() ControlOption { return func(c *controlConfig) { c.ghost = true } }

// ButtonShape 设置形状：ShapeCircle（圆形）/ ShapeRound（胶囊）。图标按钮配
// ShapeCircle 即 antd 的圆形图标按钮。
func ButtonShape(s ButtonShapeKind) ControlOption { return func(c *controlConfig) { c.shape = s } }

// ButtonIcon 设置图标，svg 为包内图标常量（Search / Download / Plus …），
// 图标颜色跟随按钮文字：
//
//	ant.Button("搜索", ant.Primary(), ant.ButtonIcon(ant.Search))
//	ant.Button("", ant.Primary(), ant.ButtonIcon(ant.Search), ant.ButtonShape(ant.ShapeCircle))
func ButtonIcon(svg string) ControlOption { return func(c *controlConfig) { c.icon = svg } }

// ButtonIconPlacement 设置图标位置：IconPlacementStart（默认，在文字前）或
// IconPlacementEnd（在文字后）。
func ButtonIconPlacement(p ButtonIconPlacementKind) ControlOption {
	return func(c *controlConfig) { c.iconPos = p }
}

// ButtonAutoInsertSpace 两个汉字的按钮文案之间是否插入空格（antd
// autoInsertSpace，默认 true）。只对无图标的非文字 / 链接变体（描边 /
// 虚线 / 实底 / 填充）按钮生效。
func ButtonAutoInsertSpace(b bool) ControlOption { return func(c *controlConfig) { c.insertSp = b } }

// OnClick 点击回调，目前仅 Button 与 Link 读取（其余收 ControlOption 的控件
// 暂不支持，见 option_matrix_test.go）。直接绑定 MyGo 的 Element.OnClick，
// 语义对齐 React 的 onClick：一次点击只触发一次；loading / disabled 时由
// 守卫拦截。
func OnClick(fn func()) ControlOption { return func(c *controlConfig) { c.onClick = fn } }

// rxTwoCNChar 与 antd 一致：恰好两个 CJK 统一表意文字。
var rxTwoCNChar = regexp.MustCompile(`^[\x{4e00}-\x{9fa5}]{2}$`)

// Button 创建 Ant Design 风格的按钮，基于 MyGo 的 ButtonBase（无外观
// 底座，自带焦点、键盘 Enter/Space 与无障碍支持）：
//
//	ant.Button("保存", ant.Primary())
//	ant.Button("删除", ant.Danger(), ant.OnClick(app.remove))
//	ant.Button("下载", ant.ButtonIcon(ant.Download), ant.ButtonIconPlacement(ant.IconPlacementEnd))
//
// 默认 type=default / variant=outlined / size=middle；推荐按
// type → shape → size → loading → disabled 的顺序设置选项（同 antd）。
// 共享选项中 Size / Disabled / Loading / AriaLabel 与 OnClick 生效；
// OnChange 不是按钮语义（用 OnClick），Placeholder / AllowClear / Invalid 不生效。
func Button(label string, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{
		variant: VariantOutlined, color: ColorDefault,
		size: internal.SizeMiddle, insertSp: true, iconPos: IconPlacementStart,
	}
	applyOptions(cfg, opts)

	t := ui.Untrack(c.Theme)
	// danger 优先于 color（antd：danger 标志使按钮呈红色语义）。
	if cfg.danger {
		cfg.color = ColorDanger
	}
	variant, color := string(cfg.variant), string(cfg.color)
	pal := buttonPalette2(t, variant, color, cfg.ghost)
	if cfg.disabled {
		pal = buttonDisabled(t, variant)
	}
	guard := cfg.disabled || cfg.loading
	iconOnly := cfg.icon != "" && label == ""

	// 图标尺寸 = 按钮内容字号（antd .anticon 1em）；圆形 / 仅图标的按钮是
	// 控件高度见方的正方形，内边距归零。
	font := internal.ControlFont(t, cfg.size)
	h := internal.ControlHeight(t, cfg.size)
	padX := internal.ButtonPaddingX(t, cfg.size)
	radius := internal.ControlRadius(t, cfg.size)
	fg := pal.Fg
	ringRadius := radius

	bw, borderColor := pal.BorderWidth, pal.Border
	if bw == 0 {
		// antd 所有按钮都保留 1px 描边（无描边变体用透明描边），否则 text/link/
		// filled 会比同文案的描边按钮窄 2px，并排成列时左缘累积错位。
		bw, borderColor = 1, style.Transparent
	}
	attrs := []style.Attr{
		style.Height(h),
		style.Padding(0, padX),
		style.Radius(radius),
		// antd 6 Button：color/background/border/box-shadow 200ms easeInOut 过渡。
		ui.Animate(&ui.Transition{Animation: internal.MotionMid(), Colors: true, Shadow: true}),
		// 图标与文字的间距，antd iconGap = marginXS = 8。
		style.Gap(t.Space(2)),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Background(pal.Bg),
		style.BorderWidth(bw),
		style.BorderColor(borderColor),
		// 文字色落在按钮底座上，子 Text / Icon 继承；Hover / Pressed 才能用状态色
		// 覆盖它（v1 每帧按交互态取 pal.FgHover / pal.FgPressed）。
		style.TextColor(fg),
	}
	if pal.Shadow.A > 0 {
		// antd 6.7.2 Button：solid / outlined / dashed 带 `0 2px 0 0` 的底部
		// 描边阴影（button/style/variant.js 的 boxShadow: varRef('shadow')；
		// token.js 的 defaultShadow / primaryShadow / dangerShadow / 预设色）。
		// 偏移 2px 即 controlOutlineWidth；不随密度缩放，与描边同属 1–2px 视觉基准。
		// filled / text / link / ghost 与禁用态没有阴影（pal.Shadow 为零值）。
		attrs = append(attrs, style.Shadow(style.BoxShadow{Y: 2 * internal.LineWidth, Color: pal.Shadow}))
	}
	if pal.Dashed {
		attrs = append(attrs, style.BorderStyle(style.Dashed))
	}
	if cfg.block {
		// antd block：宽度撑满父容器（Column 中需显式交叉轴拉伸）。
		attrs = append(attrs, style.Width(style.Fill), style.AlignSelf(style.Stretch))
	} else {
		// antd 按钮是行内元素、按内容取宽：MyGo 的 Column 默认在交叉轴拉伸子级，
		// 不显式 Start 时竖排按钮会被拉成整列宽。
		attrs = append(attrs, style.AlignSelf(style.Start))
	}
	if iconOnly {
		// antd .ant-btn-icon-only：宽度 = 控件高度（正方形），内边距归零。
		attrs = append(attrs, style.Width(h), style.Height(h), style.Padding(0))
	}
	switch cfg.shape {
	case ShapeCircle:
		// 圆形：minWidth = 控件高度、无内边距、border-radius 50%。
		attrs = append(attrs, style.Padding(0), style.MinWidth(h), style.Radius(h/2))
		ringRadius = h / 2
	case ShapeRound:
		attrs = append(attrs, style.Radius(h/2))
		ringRadius = h / 2
	}
	if !guard {
		// 交互态交给 MyGo 的样式状态（不再每帧轮询）：底色、描边与文字三态
		// 接线——variant.go 已计算 FgHover / FgPressed，默认描边悬停变主色
		// 文字、彩色 text/link 悬停文字变 hover 阶，与 antd 一致。
		attrs = append(attrs,
			style.Hover(style.Background(pal.BgHover), style.BorderColor(pal.BorderHover), style.TextColor(pal.FgHover)),
			style.Pressed(style.Background(pal.BgPressed), style.BorderColor(pal.BorderPressed), style.TextColor(pal.FgPressed)),
		)
	}
	if cfg.loading {
		// loading：整颗按钮 65% 不透明度（antd opacityLoading），点击由下方
		// guard 拦截；配色由 DimDisabled(false) 保持原样。注意 antd 的 loading
		// 不等于 disabled：按钮仍可聚焦（antd Button.js 只把 Disabled 传给
		// disabled），因此这里不再把 loading 并入 Disabled（见文件末尾的
		// .Disabled 调用），两处语义保持一致。
		attrs = append(attrs, style.Opacity(0.65))
	}
	el := ui.ButtonBase().Style(attrs...)
	el = joinRadius(el, radius)
	var wave *clickWave
	var hover *ui.Signal[bool]
	if !guard && !isUnBorderedVariant(variant) {
		// antd 6.7.2 Button.js 只在非 text/link 变体上挂 Wave，且 disabled
		// 由浏览器阻止 click、loading 明确传 disabled: innerLoading。
		join := joinPos(compactJoin.Load())
		hover = ui.NewSignal(false)
		wave = attachClickWave(el, clickWaveConfig{
			radii: func(ui.Rect) [4]float32 {
				switch join {
				case joinFirst:
					return [4]float32{radius, 0, 0, radius}
				case joinLast:
					return [4]float32{0, radius, radius, 0}
				case joinMiddle:
					return [4]float32{}
				}
				return [4]float32{ringRadius, ringRadius, ringRadius, ringRadius}
			},
			color: func() style.Color {
				// antd 在 click 后的 rAF 读 getComputedStyle；鼠标点击时
				// :hover 生效，边框/底色已经切到 hover 阶（默认按钮的环是
				// colorPrimaryHover，而不是灰描边）。键盘激活用常态。
				if hover.Peek() {
					return targetWaveColor(t, pal.BorderHover, pal.BgHover)
				}
				return targetWaveColor(t, pal.Border, pal.Bg)
			},
			fallback: t.Accent,
		})
		el.OnHover(func(in bool) { hover.Set(in) })
	}
	el.Children(func() {
		icon := func() {
			if cfg.loading {
				// 加载指示与文字同色（antd .ant-btn-loading-icon color: inherit）。
				ui.Spinner().Style(style.Width(font), style.Height(font), style.TextColor(fg))
			} else if cfg.icon != "" {
				// 不显式给色：图标继承按钮底座（含 Hover / Pressed 状态）的文字色。
				Icon(cfg.icon, IconSizeDIP(font))
			}
		}
		if cfg.iconPos == IconPlacementEnd {
			buttonLabel(label, font, cfg)
			icon()
		} else {
			icon()
			buttonLabel(label, font, cfg)
		}
	})

	// 禁用态由 antd 配色自行绘制：关闭 MyGo 的半透明置灰（DimDisabled），
	// 只保留「不响应点击、不取焦点」。loading 只拦截点击（上方 guard 与
	// OnClick 守卫），不做 Disabled：antd 的 loading 按钮仍可聚焦，Disabled
	// 才是不可聚焦 / 朗读为禁用的唯一来源。
	el.Disabled(cfg.disabled).DimDisabled(false)
	// AriaLabel：显式朗读名（antd aria-label），图标按钮尤其需要。
	if cfg.label != "" {
		el.Label(cfg.label)
	}

	if cfg.onClick != nil || wave != nil {
		el.OnClick(func() {
			if guard {
				return
			}
			if wave != nil {
				wave.start()
			}
			if cfg.onClick != nil {
				cfg.onClick()
			}
		})
	}
	return el
}

// buttonLabel 渲染按钮文字：autoInsertSpace 为开、无图标、非文字 / 链接变体且
// 文案恰为两个汉字时，在两字之间留 0.34em——与 antd 相同用 letter-spacing 实现
// （尾部多出的一档用负外边距抵消），文本节点保持完整，便于查找与无障碍朗读。
func buttonLabel(label string, font float32, cfg *controlConfig) {
	if label == "" {
		return
	}
	txt := ui.Text(label).Style(style.FontSize(font), style.SingleLine(true))
	if cfg.insertSp && cfg.icon == "" && !cfg.loading && !isUnBorderedVariant(string(cfg.variant)) && rxTwoCNChar.MatchString(label) {
		sp := font * 0.34
		txt.Style(style.LetterSpacing(sp), style.MarginEnd(-sp))
	}
}
