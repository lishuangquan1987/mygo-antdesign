package antmobile

// 共享枚举与选项类型：antd-mobile 的 color / fill / shape / size 属性统一
// 在此定义（docs/design/16 §4.1），各控件不再各起一套。共享选项类型为
// ControlOption（配置 controlConfig，只增字段），同一语义的选项在按钮、
// 输入与选择类控件上同名可用。

// ColorKind 是 antd-mobile 的 color 属性（按钮 / 标签 / 进度等）：Default 与
// Primary / Success / Warning / Danger。零值即 Default。
type ColorKind string

const (
	ColorDefault ColorKind = "default"
	ColorPrimary ColorKind = "primary"
	ColorSuccess ColorKind = "success"
	ColorWarning ColorKind = "warning"
	ColorDanger  ColorKind = "danger"
)

// FillKind 是 antd-mobile 的 fill 属性（solid / outline / none）。零值即 Solid。
type FillKind string

const (
	FillSolid   FillKind = "solid"
	FillOutline FillKind = "outline"
	FillNone    FillKind = "none"
)

// ShapeKind 是 antd-mobile 的 shape 属性（default / rounded / rectangular）。
// 零值即 Default（组件级默认圆角）。
type ShapeKind string

const (
	ShapeDefault     ShapeKind = "default"
	ShapeRounded     ShapeKind = "rounded"
	ShapeRectangular ShapeKind = "rectangular"
)

// SizeKind 是 antd-mobile 的 size 属性（mini / small / middle / large）。
// 零值即 Middle（默认档）。
type SizeKind string

const (
	SizeMini   SizeKind = "mini"
	SizeSmall  SizeKind = "small"
	SizeMiddle SizeKind = "middle"
	SizeLarge  SizeKind = "large"
)

// ControlOption 输入 / 选择 / 按钮类控件共用的选项类型。同一语义的选项在所有
// 这些控件上同名：Size / Disabled / Loading / OnChange / OnClick / Placeholder /
// AriaLabel。类型共用不等于处处生效：各控件实际支持的组合见其 godoc，
// 暂不支持的组合传入了会被静默忽略。nil 选项会被跳过。
type ControlOption func(*controlConfig)

// controlConfig 是共用 ControlOption 的全部控件的配置：只增字段不改语义，
// 每个控件只读自己关心的字段，其余保持零值。
type controlConfig struct {
	// —— 通用 ——
	disabled bool
	loading  bool
	onChg    func() // 值变化回调
	ph       string
	label    string // 无障碍标签（aria-label）
	size     SizeKind

	// —— 按钮专用（antd-mobile Button）——
	color ColorKind
	fill  FillKind
	shape ShapeKind
	block bool
	onClk func()

	// —— 输入类专用 ——
	readonly bool
	invalid  bool
}
