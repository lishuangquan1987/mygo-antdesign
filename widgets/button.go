// Package ant 提供 Ant Design 风格的 MyGo 原生 UI 控件。
//
// 目录名为 widgets/（见 docs/06-development-plan.md 第 3 节），包名 ant，
// 导入方式：import "github.com/lishuangquan1987/mygo-antdesign/widgets"。
//
// 所有控件遵守样式铁律：颜色只读 c.Theme()（或 internal 的集中映射），
// 间距只用 t.Space / t.Rem，状态样式集中在 internal/variant.go。
package ant

import (
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// ButtonType 对齐 antd Button 的 type。
type ButtonType string

const (
	DefaultButton ButtonType = "default"
	PrimaryType   ButtonType = "primary"
	DashedType    ButtonType = "dashed"
	TextType      ButtonType = "text"
	LinkType      ButtonType = "link"
)

// SizeKind 控件尺寸档（antd size）。提供 Small / Middle / Large 常量。
type SizeKind = internal.SizeKind

const (
	Small  = internal.SizeSmall
	Middle = internal.SizeMiddle
	Large  = internal.SizeLarge
)

// ButtonColor 对齐 antd 5.27 Button 的 color（antd color 属性）。
type ButtonColor string

const (
	ColorDefault  ButtonColor = "default"
	ColorPrimary  ButtonColor = "primary"
	ColorDanger   ButtonColor = "danger"
	ColorPurple   ButtonColor = "purple"
	ColorGeekblue ButtonColor = "geekblue"
	ColorCyan     ButtonColor = "cyan"
)

// ButtonVariant 对齐 antd 5.27 Button 的 variant。
type ButtonVariant string

const (
	VariantSolid    ButtonVariant = "solid"
	VariantOutlined ButtonVariant = "outlined"
	VariantDashed   ButtonVariant = "dashed"
	VariantFilled   ButtonVariant = "filled"
	VariantText     ButtonVariant = "text"
	VariantLink     ButtonVariant = "link"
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

// Link 链接按钮（antd type="link"，等价 VariantLink + ColorPrimary）。
func Link() ButtonOption {
	return func(c *buttonConfig) { c.typ = LinkType; c.variant = VariantLink; c.color = ColorPrimary }
}

// Color 设置按钮色彩（antd 5.27 color 属性）。与 Variant 组合可派生
// 更多变体；默认 ColorDefault（灰系）。
func Color(v ButtonColor) ButtonOption { return func(c *buttonConfig) { c.color = v } }

// Variant 设置按钮变体（antd 5.27 variant 属性）。默认
// VariantOutlined。
func Variant(v ButtonVariant) ButtonOption { return func(c *buttonConfig) { c.variant = v } }

// Danger 危险变体（antd danger）。
func Danger() ButtonOption { return func(c *buttonConfig) { c.danger = true } }

// Size 设置尺寸档。
func Size(s SizeKind) ButtonOption { return func(c *buttonConfig) { c.size = s } }

// Loading 加载态：禁点并显示加载指示（antd loading）。
func Loading(b bool) ButtonOption { return func(c *buttonConfig) { c.loading = b } }

// Disabled 禁用。
func Disabled(b bool) ButtonOption { return func(c *buttonConfig) { c.disabled = b } }

// Block 宽度撑满父容器（antd block）。
func Block(b bool) ButtonOption { return func(c *buttonConfig) { c.block = b } }

// OnClick 点击回调。MyGo v0.10.0 的 Element 只有 Clicked() 帧内查询，
// 这里用 ui.Local 记录上一帧状态、以上升沿触发，语义对齐 React 的
// onClick：一次点击只触发一次。
func OnClick(fn func()) ButtonOption { return func(c *buttonConfig) { c.onClick = fn } }

// Button 创建 Ant Design 风格的按钮，基于 MyGo 的 ButtonBase（无外观
// 底座，自带焦点、键盘 Enter/Space 与无障碍支持）：
//
//	ant.Button(c, "保存", ant.Primary())
//	ant.Button(c, "删除", ant.Danger(), ant.OnClick(app.remove))
func Button(c *ui.Context, label string, opts ...ButtonOption) ui.Element {
	cfg := &buttonConfig{typ: DefaultButton, variant: VariantOutlined, color: ColorDefault, size: internal.SizeMiddle}
	for _, o := range opts {
		o(cfg)
	}

	t := c.Theme()
	// danger 优先于 color（antd：danger 标志使按钮呈红色语义）。
	if cfg.danger {
		cfg.color = ColorDanger
	}
	// variant/color 为 5.27 的新 API；仅设置旧 typ 的调用按 type 映射。
	pal := internal.ButtonPalette2(t, string(cfg.variant), string(cfg.color))
	// loading 态对齐 antd：按钮颜色（文字/背景）保持正常态，仅不可点；
	// 置灰只用于真正的 disabled。
	disabled := cfg.disabled
	guard := disabled || cfg.loading

	el := ui.ButtonBase(c).
		Height(internal.ControlHeight(t, cfg.size)).
		Padding(0, internal.ControlPaddingX(t, cfg.size)).
		Radius(t.Radius).
		// 图标（loading Spinner / 图标按钮）与文字的间距，antd 为 8px。
		Gap(t.Space(2)).
		Center()

	if cfg.block {
		el.FillWidth()
	}

	// 即时模式状态：每帧查询 hover / pressed 后取对应颜色。
	// loading 态不响应 hover/pressed（antd loading 按钮无状态反馈）。
	bg, fg, border := pal.Bg, pal.Fg, pal.Border
	if !guard {
		switch {
		case el.Pressed():
			bg, fg, border = pal.BgPressed, pal.FgPressed, pal.BorderPressed
		case el.Hovered():
			bg, fg, border = pal.BgHover, pal.FgHover, pal.BorderHover
		}
	}

	// 注意：禁用态描边由 ui.ButtonBase.Disabled(true) 自行绘制（#EAEAEA），
	// 与 antd 的 colorBorder #d9d9d9 差一档；此处设置会被原语覆盖，
	// 若要精确对齐需改为「不禁用原语 + 自行拦截点击」，记入待优化。
	el.Background(bg)
	// antd 所有按钮都保留 1px 描边（无描边变体用颜色==底色的「透明」描边），
	// 否则 text/link/filled 会比同文案的描边按钮窄 2–3px，并排成列时左缘累积错位。
	if pal.BorderWidth > 0 {
		el.Border(pal.BorderWidth, border)
		if pal.Dashed {
			el.BorderStyle(ui.BorderDashed)
		}
	} else {
		el.Border(1, bg)
	}

	el.Children(func() {
		if cfg.loading {
			// 加载指示走 ant.Spin（主题色旋转器），与 Spin 控件观感一致。
			Spin(c)
		}
		ui.Text(c, label).
			TextColor(fg).
			FontSize(internal.ControlFont(t, cfg.size)).
			SingleLine()
	})

	el.Disabled(disabled)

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
