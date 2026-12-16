package ant

import (
	"regexp"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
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
//	ant.Button(c, "搜索", ant.Primary(), ant.ButtonIcon(ant.Search))
//	ant.Button(c, "", ant.Primary(), ant.ButtonIcon(ant.Search), ant.ButtonShape(ant.ShapeCircle))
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
// 暂不支持，见 option_matrix_test.go）。MyGo v0.11.1 已提供 Element.OnClick；
// 本实现沿用 v0.10.0 时代引入的上升沿方案（ui.Local 记录上一帧状态），
// 语义对齐 React 的 onClick：一次点击只触发一次，行为与原生等价。
func OnClick(fn func()) ControlOption { return func(c *controlConfig) { c.onClick = fn } }

// rxTwoCNChar 与 antd 一致：恰好两个 CJK 统一表意文字。
var rxTwoCNChar = regexp.MustCompile(`^[\x{4e00}-\x{9fa5}]{2}$`)

// Button 创建 Ant Design 风格的按钮，基于 MyGo 的 ButtonBase（无外观
// 底座，自带焦点、键盘 Enter/Space 与无障碍支持）：
//
//	ant.Button(c, "保存", ant.Primary())
//	ant.Button(c, "删除", ant.Danger(), ant.OnClick(app.remove))
//	ant.Button(c, "下载", ant.ButtonIcon(ant.Download), ant.ButtonIconPlacement(ant.IconPlacementEnd))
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

	t := c.Theme()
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
	// TODO(mygo 1.0): .Height(h) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(internal.ButtonPaddingX(t, cfg.size)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(internal.ControlRadius(t, cfg.size)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	el := ui.ButtonBase().
		Style(style.Height(h), style.Padding(0, internal.ButtonPaddingX(t, cfg.size)), style.Radius(internal.ControlRadius(t, cfg.size)), style.Gap(t.Space(2)), style.Align(style.Center), style.Justify(style.Center))
	if cfg.block {
		// antd block：宽度撑满父容器（Column 中需显式交叉轴拉伸，见下）。
		// TODO(mygo 1.0): .AlignSelf is an attribute now: put s.AlignSelf(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .FillWidth is an attribute now: put s.Width(s.Fill) in the element's Style, given a signal or a function of the state
		el.FillWidth().AlignSelf(style.Stretch)
	} else {
		// antd 按钮是行内元素、按内容取宽：MyGo 的 Column 默认在交叉轴拉伸子级，
		// 不显式 Start 时竖排按钮会被拉成整列宽。
		// TODO(mygo 1.0): .AlignSelf is an attribute now: put s.AlignSelf(…) in the element's Style, given a signal or a function of the state
		el.AlignSelf(style.Start)
	}
	if iconOnly {
		// antd .ant-btn-icon-only：宽度 = 控件高度（正方形），内边距归零。
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Size is an attribute now: put s.Width(…), s.Height(…) in the element's Style, given a signal or a function of the state
		el.Size(h, h).Padding(0)
	}
	switch cfg.shape {
	case ShapeCircle:
		// 圆形：minWidth = 控件高度、无内边距、border-radius 50%。
		// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .MinWidth is an attribute now: put s.MinWidth(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		el.Padding(0).MinWidth(h).Radius(h / 2)
	case ShapeRound:
		// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
		el.Radius(h / 2)
	}
	joinRadius(el, internal.ControlRadius(t, cfg.size))

	// 即时模式状态：每帧查询 hover / pressed 后取对应颜色。
	bg, fg, border := pal.Bg, pal.Fg, pal.Border
	if !guard {
		// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		switch {
		case el.Pressed():
			bg, fg, border = pal.BgPressed, pal.FgPressed, pal.BorderPressed
		case el.Hovered():
			bg, fg, border = pal.BgHover, pal.FgHover, pal.BorderHover
		}
	}

	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	el.Background(bg)
	// antd 所有按钮都保留 1px 描边（无描边变体用透明描边），否则 text/link/
	// filled 会比同文案的描边按钮窄 2px，并排成列时左缘累积错位。
	if pal.BorderWidth > 0 {
		// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
		el.Border(pal.BorderWidth, border)
		if pal.Dashed {
			// TODO(mygo 1.0): .BorderStyle is an attribute now: put s.BorderStyle(…) in the element's Style, given a signal or a function of the state
			el.BorderStyle(style.Dashed)
		}
	} else {
		// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
		el.Border(1, style.Transparent)
	}

	// loading：整颗按钮 65% 不透明度（antd opacityLoading），点击被拦截。
	if cfg.loading {
		// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
		el.Style(ui.LiveOpacity(0.65))
	}

	el.Children(func() {
		icon := func() {
			if cfg.loading {
				// 加载指示与文字同色（antd .ant-btn-loading-icon color: inherit）。
				// TODO(mygo 1.0): .Size(font) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(fg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Spinner().Style(style.Width(font), style.Height(font), style.TextColor(fg))
			} else if cfg.icon != "" {
				Icon(cfg.icon, IconSizeDIP(font), IconColor(fg))
			}
		}
		if cfg.iconPos == IconPlacementEnd {
			buttonLabel(label, font, fg, cfg)
			icon()
		} else {
			icon()
			buttonLabel(label, font, fg, cfg)
		}
	})

	// 禁用态由 antd 配色自行绘制：关闭 MyGo 的半透明置灰（DimDisabled），
	// 只保留「不响应点击、不取焦点」。
	el.Disabled(cfg.disabled).DimDisabled(false)
	// AriaLabel：显式朗读名（antd aria-label），图标按钮尤其需要。
	if cfg.label != "" {
		el.Label(cfg.label)
	}

	if cfg.onClick != nil {
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		prev := ui.Local(el, "ant.button.clicked", func() bool { return false })
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		cur := el.Clicked()
		if cur && !*prev && !guard {
			cfg.onClick()
		}
		*prev = cur
	}
	return el
}

// buttonLabel 渲染按钮文字：autoInsertSpace 为开、无图标、非文字 / 链接变体且
// 文案恰为两个汉字时，在两字之间留 0.34em——与 antd 相同用 letter-spacing 实现
// （尾部多出的一档用负外边距抵消），文本节点保持完整，便于查找与无障碍朗读。
func buttonLabel(label string, font float32, fg style.Color, cfg *controlConfig) {
	if label == "" {
		return
	}
	txt := ui.Text(label).Style(style.TextColor(fg), style.FontSize(font), style.SingleLine(true))
	if cfg.insertSp && cfg.icon == "" && !cfg.loading && !isUnBorderedVariant(string(cfg.variant)) && rxTwoCNChar.MatchString(label) {
		sp := font * 0.34
		// TODO(mygo 1.0): .MarginEnd is an attribute now: put s.MarginEnd(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .LetterSpacing is an attribute now: put s.LetterSpacing(…) in the element's Style, given a signal or a function of the state
		txt.LetterSpacing(sp).MarginEnd(-sp)
	}
}
