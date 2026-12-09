// 主题与 Token：Ant Design 语义 Token，并桥接到 MyGo 的 ui.Theme。
//
// 控件只从 c.Theme() 读取颜色与度量；AntToken 是构建 ui.Theme 的唯一输入。
// 见 docs/design/04-theme-system.md。
package ant

import "github.com/egoist/mygo/ui"

// Density 控件密度。
type Density string

const (
	// Comfortable 是 Ant Design 默认密度（Theme.Spacing = 4）。
	Comfortable Density = "comfortable"
	// Compact 是紧凑密度（Theme.Spacing = 3），用于上位机、IDE 等
	// 信息密集场景。见 docs/design/05-compact-density.md。
	Compact Density = "compact"
)

// AntToken 是 Ant Design 语义 Token 的常用子集。字段名对齐 antd 的
// design token 语义（colorPrimary、colorText、colorBgContainer…），
// 数值对齐 antd 6.7.2 默认主题（v6 视觉默认 Token 与 v5 一致）。
//
// 零值 token 不可用；请用 Light 或 Dark 工厂创建。
type AntToken struct {
	// Primary 品牌主色（antd colorPrimary）。
	Primary ui.Color
	// Success / Warning / Error / Info 语义色。
	Success ui.Color
	Warning ui.Color
	Error   ui.Color
	Info    ui.Color

	// Text 主文本（antd colorText）；TextSecondary 次要文本。
	Text          ui.Color
	TextSecondary ui.Color
	// TextInverse 反色文本（Tooltip/Toast 上的文字）。零值表示跟随
	// MyGo 默认（Inverse = Text、InverseText = Background），antd 的
	// 反色行为与之一致，预设通常不设。
	TextInverse ui.Color

	// BgContainer 组件容器背景（antd colorBgContainer，即按钮、输入框的底色）。
	BgContainer ui.Color
	// BgLayout 页面底色（antd colorBgLayout）。
	BgLayout ui.Color
	// Border 描边（antd colorBorder）。
	Border ui.Color

	// Radius 全局圆角（antd borderRadius）。
	Radius float32
	// FontSize 基准字号（antd fontSize）。
	FontSize float32
	// Spacing MyGo 的留白单位：标准密度 4，紧凑 3。
	Spacing float32
	// Density 当前密度。
	Density Density

	// isDark 标记来自哪个工厂，桥接时选择 ui 基底主题。
	isDark bool
	// noFocusRing 为 true 时桥接层把焦点环设为透明。静态截图/录屏等
	// 无键盘交互的场景应禁用——antd 的焦点环只在键盘导航（:focus-visible）
	// 时出现，常驻渲染反而偏离规范。
	noFocusRing bool
	// followSystem 为 true 时，Apply/Sub 会叠加桌面的强调色、高对比与
	// 文字缩放（见 ADR 0002）。
	followSystem bool
	// overrides 记录用户经 ThemeOption 显式覆盖过的度量字段（WithSpacing /
	// WithRadius / WithFontSize），WithDensity 只覆盖未显式设置的——
	// 选项顺序不再影响结果。
	overrides uint8
}

// ThemeOption 定制 AntToken。
type ThemeOption func(*AntToken)

// overrides 的位标记：用户显式设置过的度量字段。
const (
	ovSpacing uint8 = 1 << iota
	ovRadius
	ovFontSize
)

// Default 返回标准亮色预设（antd 默认主题）。Default 是 Light 的别名：
// 与 Go「var t ant.AntToken」的零值习惯区分——零值 token 不可用，
// 请一律用工厂。
func Default(opts ...ThemeOption) *AntToken { return Light(opts...) }

// WithPrimary 设置品牌主色（antd colorPrimary）。交互色阶（hover、pressed、
// 选中底色、焦点环）在桥接时由 palette.go 派生：主色是 antd 官方预设色时取
// 官方色板，否则按明暗混合兜底。
func WithPrimary(c ui.Color) ThemeOption {
	return func(t *AntToken) { t.Primary = c }
}

// WithDensity 设置密度。紧凑档把 Spacing、Radius 与 FontSize 调整为
// 紧凑值；仅覆盖用户尚未经 WithSpacing / WithRadius / WithFontSize
// 显式设置的字段——WithDensity(Compact) 与 WithFontSize(15) 的先后
// 顺序不影响结果（字号总是 15）。
func WithDensity(d Density) ThemeOption {
	return func(t *AntToken) {
		t.Density = d
		sp, ra, fs := float32(4), float32(6), float32(14)
		if d == Compact {
			sp, ra, fs = 3, 4, 13
		}
		if t.overrides&ovSpacing == 0 {
			t.Spacing = sp
		}
		if t.overrides&ovRadius == 0 {
			t.Radius = ra
		}
		if t.overrides&ovFontSize == 0 {
			t.FontSize = fs
		}
	}
}

// WithFontSize 覆盖基准字号（px）。
func WithFontSize(px float32) ThemeOption {
	return func(t *AntToken) { t.FontSize = px; t.overrides |= ovFontSize }
}

// WithRadius 覆盖全局圆角（px）。
func WithRadius(px float32) ThemeOption {
	return func(t *AntToken) { t.Radius = px; t.overrides |= ovRadius }
}

// WithFollowSystem 让 Apply/Sub 叠加桌面偏好（强调色、高对比、文字缩放）。
// 默认关闭，以保证 Ant Design 品牌色忠实呈现（见 ADR 0002）。
func WithFollowSystem() ThemeOption { return func(t *AntToken) { t.followSystem = true } }

// WithTextInverse 设置反色背景上的文字色（Tooltip/Toast）。
func WithTextInverse(c ui.Color) ThemeOption {
	return func(t *AntToken) { t.TextInverse = c }
}

// WithoutFocusRing 禁用焦点环（渲染为透明）。用于截图、录屏等无键盘
// 交互的静态渲染：antd 的焦点环仅键盘导航时出现（:focus-visible），
// 常驻绘制会污染画面并误导视觉回归对比。
func WithoutFocusRing() ThemeOption { return func(t *AntToken) { t.noFocusRing = true } }

// WithSpacing 直接覆盖 Spacing 单位（高级用法；常规请用 WithDensity）。
func WithSpacing(px float32) ThemeOption {
	return func(t *AntToken) { t.Spacing = px; t.overrides |= ovSpacing }
}
