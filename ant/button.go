package ant

import (
	"regexp"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// ButtonType 对齐 antd Button 的 type（语法糖：type 映射到 color × variant）。
type ButtonType string

const (
	DefaultButton ButtonType = "default"
	PrimaryType   ButtonType = "primary"
	DashedType    ButtonType = "dashed"
	TextType      ButtonType = "text"
	LinkType      ButtonType = "link"
)

// SizeKind 控件尺寸档（antd size）。提供 Small / Middle / Large 常量
// （antd 6.3 起把 middle 更名为 medium，取值含义不变）。
type SizeKind = internal.SizeKind

const (
	Small  = internal.SizeSmall
	Middle = internal.SizeMiddle
	Large  = internal.SizeLarge
)

// ButtonColor 对齐 antd Button 的 color 属性。
type ButtonColor string

const (
	ColorDefault  ButtonColor = "default"
	ColorPrimary  ButtonColor = "primary"
	ColorDanger   ButtonColor = "danger"
	ColorPurple   ButtonColor = "purple"
	ColorGeekblue ButtonColor = "geekblue"
	ColorCyan     ButtonColor = "cyan"
)

// ButtonVariant 对齐 antd Button 的 variant 属性。
type ButtonVariant string

const (
	VariantSolid    ButtonVariant = "solid"
	VariantOutlined ButtonVariant = "outlined"
	VariantDashed   ButtonVariant = "dashed"
	VariantFilled   ButtonVariant = "filled"
	VariantText     ButtonVariant = "text"
	VariantLink     ButtonVariant = "link"
)

// ButtonShape 按钮形状（antd shape）。
type ButtonShape string

const (
	ShapeDefault ButtonShape = "default"
	ShapeCircle  ButtonShape = "circle" // 圆形：图标按钮为正圆
	ShapeRound   ButtonShape = "round"  // 胶囊：两端半圆
)

// ButtonIconPlacement 按钮图标位置（antd iconPlacement）。
type ButtonIconPlacement string

const (
	IconPlacementStart ButtonIconPlacement = "start"
	IconPlacementEnd   ButtonIconPlacement = "end"
)

// ButtonOption 定制 Button。
type ButtonOption func(*buttonConfig)

type buttonConfig struct {
	typ      ButtonType
	variant  ButtonVariant
	color    ButtonColor
	danger   bool
	loading  bool
	disabled bool
	block    bool
	ghost    bool
	shape    ButtonShape
	icon     string // antd 图标常量（如 Search）；空为无图标
	iconPos  ButtonIconPlacement
	insertSp bool // 两个汉字之间插入空格（antd autoInsertSpace，默认开）
	size     internal.SizeKind
	onClick  func()
}

// Primary 主按钮（antd type="primary"，等价 VariantSolid + ColorPrimary）。
func Primary() ButtonOption {
	return func(c *buttonConfig) { c.typ = PrimaryType; c.variant = VariantSolid; c.color = ColorPrimary }
}

// Dashed 虚线按钮（antd type="dashed"，等价 VariantDashed）。
func Dashed() ButtonOption {
	return func(c *buttonConfig) { c.typ = DashedType; c.variant = VariantDashed }
}

// Text 文字按钮（antd type="text"，等价 VariantText）。
func Text() ButtonOption {
	return func(c *buttonConfig) { c.typ = TextType; c.variant = VariantText }
}

// ButtonLink 链接按钮（antd type="link"，等价 VariantLink + ColorPrimary）。
func ButtonLink() ButtonOption {
	return func(c *buttonConfig) { c.typ = LinkType; c.variant = VariantLink; c.color = ColorPrimary }
}

// Color 设置按钮色彩（antd color 属性）。与 Variant 组合可派生
// 更多变体；默认 ColorDefault（灰系）。
func Color(v ButtonColor) ButtonOption { return func(c *buttonConfig) { c.color = v } }

// Variant 设置按钮变体（antd variant 属性）。默认
// VariantOutlined。
func Variant(v ButtonVariant) ButtonOption { return func(c *buttonConfig) { c.variant = v } }

// Danger 危险变体（antd danger）。
func Danger() ButtonOption { return func(c *buttonConfig) { c.danger = true } }

// Size 设置尺寸档。
func Size(s SizeKind) ButtonOption { return func(c *buttonConfig) { c.size = s } }

// Loading 加载态：禁点、整颗按钮 65% 不透明度并在文字前显示加载指示
// （antd loading）。
func Loading(b bool) ButtonOption { return func(c *buttonConfig) { c.loading = b } }

// Disabled 禁用（antd 禁用配色：浅灰底、25% 文字、灰描边）。
func Disabled(b bool) ButtonOption { return func(c *buttonConfig) { c.disabled = b } }

// Block 宽度撑满父容器（antd block）。
func Block(b bool) ButtonOption { return func(c *buttonConfig) { c.block = b } }

// Ghost 幽灵按钮：背景透明，文字与描边保留变体色；默认色幽灵为白字白描边，
// 用于深色 / 花色背景（antd ghost）。实底变体会按 antd 规则转为描边。
func Ghost() ButtonOption { return func(c *buttonConfig) { c.ghost = true } }

// Shape 设置形状：ShapeCircle（圆形）/ ShapeRound（胶囊）。图标按钮配
// ShapeCircle 即 antd 的圆形图标按钮。
func Shape(s ButtonShape) ButtonOption { return func(c *buttonConfig) { c.shape = s } }

// WithIcon 设置图标，svg 为包内图标常量（Search / Download / Plus …），
// 图标颜色跟随按钮文字：
//
//	ant.Button(c, "搜索", ant.Primary(), ant.WithIcon(ant.Search))
//	ant.Button(c, "", ant.Primary(), ant.WithIcon(ant.Search), ant.Shape(ant.ShapeCircle))
func WithIcon(svg string) ButtonOption { return func(c *buttonConfig) { c.icon = svg } }

// IconPlacement 设置图标位置：IconPlacementStart（默认，在文字前）或
// IconPlacementEnd（在文字后）。
func IconPlacement(p ButtonIconPlacement) ButtonOption {
	return func(c *buttonConfig) { c.iconPos = p }
}

// AutoInsertSpace 两个汉字的按钮文案之间是否插入空格（antd autoInsertSpace，
// 默认 true）。只对无图标的描边 / 实底 / 填充按钮生效。
func AutoInsertSpace(b bool) ButtonOption { return func(c *buttonConfig) { c.insertSp = b } }

// OnClick 点击回调。MyGo v0.10.0 的 Element 只有 Clicked() 帧内查询，
// 这里用 ui.Local 记录上一帧状态、以上升沿触发，语义对齐 React 的
// onClick：一次点击只触发一次。
func OnClick(fn func()) ButtonOption { return func(c *buttonConfig) { c.onClick = fn } }

// rxTwoCNChar 与 antd 一致：恰好两个 CJK 统一表意文字。
var rxTwoCNChar = regexp.MustCompile(`^[\x{4e00}-\x{9fa5}]{2}$`)

// Button 创建 Ant Design 风格的按钮，基于 MyGo 的 ButtonBase（无外观
// 底座，自带焦点、键盘 Enter/Space 与无障碍支持）：
//
//	ant.Button(c, "保存", ant.Primary())
//	ant.Button(c, "删除", ant.Danger(), ant.OnClick(app.remove))
//	ant.Button(c, "下载", ant.WithIcon(ant.Download), ant.IconPlacement(ant.IconPlacementEnd))
//
// 默认 type=default / variant=outlined / size=middle；推荐按
// type → shape → size → loading → disabled 的顺序设置选项（同 antd）。
func Button(c *ui.Context, label string, opts ...ButtonOption) ui.Element {
	cfg := &buttonConfig{
		typ: DefaultButton, variant: VariantOutlined, color: ColorDefault,
		size: internal.SizeMiddle, insertSp: true, iconPos: IconPlacementStart,
	}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}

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
	el := ui.ButtonBase(c).
		Height(h).
		Padding(0, internal.ButtonPaddingX(t, cfg.size)).
		Radius(internal.ControlRadius(t, cfg.size)).
		// 图标与文字的间距，antd iconGap = marginXS = 8。
		Gap(t.Space(2)).
		Center()
	if cfg.block {
		el.FillWidth()
	}
	if iconOnly {
		// antd .ant-btn-icon-only：宽度 = 控件高度（正方形），内边距归零。
		el.Size(h, h).Padding(0)
	}
	switch cfg.shape {
	case ShapeCircle:
		// 圆形：minWidth = 控件高度、无内边距、border-radius 50%。
		el.Padding(0).MinWidth(h).Radius(h / 2)
	case ShapeRound:
		el.Radius(h / 2)
	}

	// 即时模式状态：每帧查询 hover / pressed 后取对应颜色。
	bg, fg, border := pal.Bg, pal.Fg, pal.Border
	if !guard {
		switch {
		case el.Pressed():
			bg, fg, border = pal.BgPressed, pal.FgPressed, pal.BorderPressed
		case el.Hovered():
			bg, fg, border = pal.BgHover, pal.FgHover, pal.BorderHover
		}
	}

	el.Background(bg)
	// antd 所有按钮都保留 1px 描边（无描边变体用透明描边），否则 text/link/
	// filled 会比同文案的描边按钮窄 2px，并排成列时左缘累积错位。
	if pal.BorderWidth > 0 {
		el.Border(pal.BorderWidth, border)
		if pal.Dashed {
			el.BorderStyle(ui.BorderDashed)
		}
	} else {
		el.Border(1, ui.Transparent)
	}

	// loading：整颗按钮 65% 不透明度（antd opacityLoading），点击被拦截。
	if cfg.loading {
		el.Opacity(0.65)
	}

	el.Children(func() {
		icon := func() {
			if cfg.loading {
				// 加载指示与文字同色（antd .ant-btn-loading-icon color: inherit）。
				ui.Spinner(c).Size(font, font).TextColor(fg)
			} else if cfg.icon != "" {
				Icon(c, cfg.icon, font, WithColor(fg))
			}
		}
		if cfg.iconPos == IconPlacementEnd {
			buttonLabel(c, label, font, fg, cfg)
			icon()
		} else {
			icon()
			buttonLabel(c, label, font, fg, cfg)
		}
	})

	// 禁用态由 antd 配色自行绘制：关闭 MyGo 的半透明置灰（DimDisabled），
	// 只保留「不响应点击、不取焦点」。
	el.Disabled(cfg.disabled).DimDisabled(false)

	if cfg.onClick != nil {
		prev := ui.Local(el, "ant.button.clicked", func() bool { return false })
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
func buttonLabel(c *ui.Context, label string, font float32, fg ui.Color, cfg *buttonConfig) {
	if label == "" {
		return
	}
	txt := ui.Text(c, label).TextColor(fg).FontSize(font).SingleLine()
	if cfg.insertSp && cfg.icon == "" && !cfg.loading && !isUnBorderedVariant(string(cfg.variant)) && rxTwoCNChar.MatchString(label) {
		sp := font * 0.34
		txt.LetterSpacing(sp).MarginEnd(-sp)
	}
}
