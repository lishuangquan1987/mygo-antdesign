package antmobile

// 共享枚举与选项类型：antd-mobile 的 color / fill / shape / size 属性统一
// 在此定义（docs/design/16 §4.1），各控件不再各起一套。各控件目前用各自的
// XxxOption（配置类型共享为 controlConfig，只增字段），为未来统一到共享
// ControlOption 预留配置承载。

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

// ControlOption 是共享选项类型的预留声明（目前各控件用各自的 XxxOption，
// 配置承载共用 controlConfig；输入 / 选择类控件接入统一选项后再启用）。
// 保留导出以维持 api 基线稳定，v2 正式发布前评估去留。
type ControlOption func(*controlConfig)

// controlConfig 是共用 ControlOption 的全部控件的配置：只增字段不改语义，
// 每个控件只读自己关心的字段，其余保持零值。
type controlConfig struct {
	// —— 通用 ——
	disabled bool
	loading  bool
	label    string // 无障碍标签（aria-label）
	size     SizeKind
	// loadingText 加载中的替换文字（ButtonLoadingText）。
	loadingText string

	// —— 按钮专用（antd-mobile Button）——
	color ColorKind
	fill  FillKind
	shape ShapeKind
	block bool
	onClk func()
	// content 自定义按钮子内容（ButtonContent）。非空时替代 label 文本子项；
	// loading 态仍由加载圈 + loadingText 替换。
	content func()
}

// 枚举零值 / 未知值的归一：文档约定零值即默认档（ColorKind→Default、
// FillKind→Solid、ShapeKind→Default、SizeKind→Middle）。控件在应用选项
// 后调用这些函数，避免显式零值或拼写错误落入语义色分支得到未设置颜色。
func normalizeColorKind(k ColorKind) ColorKind {
	switch k {
	case ColorPrimary, ColorSuccess, ColorWarning, ColorDanger:
		return k
	}
	return ColorDefault
}

func normalizeFillKind(k FillKind) FillKind {
	switch k {
	case FillOutline, FillNone:
		return k
	}
	return FillSolid
}

func normalizeShapeKind(k ShapeKind) ShapeKind {
	switch k {
	case ShapeRounded, ShapeRectangular:
		return k
	}
	return ShapeDefault
}

func normalizeSizeKind(k SizeKind) SizeKind {
	switch k {
	case SizeMini, SizeSmall, SizeLarge:
		return k
	}
	return SizeMiddle
}
