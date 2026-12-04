package ant

import "github.com/egoist/mygo/ui"

// antd 6.7.2 默认色板（v6 与 v5 视觉默认 Token 一致；docs/design/04-theme-system.md 的映射表）。
// 语义色阶的完整表（浅底 / 描边 / 悬浮 / 激活，亮暗各一套）在 palette.go。
var (
	antdBlue      = ui.Hex("#1677ff") // colorPrimary（亮）
	antdBlueDark  = ui.Hex("#1668dc") // colorPrimary（暗）
	antdGreen     = ui.Hex("#52c41a") // colorSuccess（亮）
	antdGreenDark = ui.Hex("#49aa19") // colorSuccess（暗）
	antdGold      = ui.Hex("#faad14") // colorWarning（亮）
	antdGoldDark  = ui.Hex("#d89614") // colorWarning（暗）
	antdRed       = ui.Hex("#ff4d4f") // colorError（亮）
	antdRedDark   = ui.Hex("#dc4446") // colorError（暗）
	antdPurple    = ui.Hex("#722ed1") // colorPurple（亮；暗色见 PresetColor）
	antdGeekblue  = ui.Hex("#2f54eb") // colorGeekblue（亮；暗色见 PresetColor）
	antdCyan      = ui.Hex("#13c2c2") // colorCyan（亮；暗色见 PresetColor）
	antdYellow    = ui.Hex("#fadb14") // yellow-6，antd Rating 选中星色

	// 扩展色板导出：ui.Theme 无对应槽位，控件代码通过 palette.go 的
	// HoverColor / ActiveColor 等取用；这几个常量是亮色主题的便捷值。
	BlueHover   = scaleBlue.Light.Hover   // blue-5
	BlueActive  = scaleBlue.Light.Active  // blue-7
	RedHover    = scaleRed.Light.Hover    // red-5
	RedActive   = scaleRed.Light.Active   // red-7
	GreenHover  = scaleGreen.Light.Hover  // green-4（colorSuccessHover）
	GreenActive = scaleGreen.Light.Active // green-7
	GoldHover   = scaleGold.Light.Hover   // gold-4（colorWarningHover）
	GoldActive  = scaleGold.Light.Active  // gold-7

	// PurpleColor / GeekblueColor / CyanColor 是亮色主题下的预设色基色；
	// 暗色主题请用 PresetColor(t, PresetPurple) 等（暗色色板的基色不同）。
	PurpleColor   = antdPurple
	GeekblueColor = antdGeekblue
	CyanColor     = antdCyan
	// YellowColor 是 antd Rating 的选中星色（yellow-6，亮暗同值）。
	YellowColor = antdYellow
	// 中性色（themes/default|dark/colors.js）：亮色 colorBorder = 白色加深 15%，
	// colorBgLayout = 白色加深 4%；暗色 colorBorder = 黑色提亮 26%（实色，非透明白）。
	antdGrayBorder = ui.Hex("#d9d9d9") // colorBorder（亮）
	antdLayout     = ui.Hex("#f5f5f5") // colorBgLayout（亮）
	antdDarkBorder = ui.Hex("#424242") // colorBorder（暗）
	antdDarkBg     = ui.Hex("#000000") // colorBgLayout（暗）
	antdDarkPanel  = ui.Hex("#141414") // colorBgContainer（暗）
	white          = ui.RGB(255, 255, 255)
	black          = ui.RGB(0, 0, 0)
)

// Light 返回 Ant Design 亮色主题（标准密度）。
func Light(opts ...Option) *AntToken {
	t := &AntToken{
		Primary:       antdBlue,
		Success:       antdGreen,
		Warning:       antdGold,
		Error:         antdRed,
		Info:          antdBlue,
		Text:          black.Alpha(0.88), // antd colorText
		TextSecondary: black.Alpha(0.65), // antd colorTextSecondary
		BgContainer:   white,             // antd colorBgContainer
		BgLayout:      antdLayout,        // antd colorBgLayout
		Border:        antdGrayBorder,    // antd colorBorder
		Radius:        6,
		FontSize:      14,
		Spacing:       4,
		Density:       Comfortable,
	}
	apply(t, opts)
	return t
}

// Dark 返回 Ant Design 暗色主题（标准密度），色值对齐 antd dark 算法。
func Dark(opts ...Option) *AntToken {
	t := &AntToken{
		Primary:       antdBlueDark,
		Success:       antdGreenDark,
		Warning:       antdGoldDark,
		Error:         antdRedDark,
		Info:          antdBlueDark,
		Text:          white.Alpha(0.85), // antd colorText（dark）
		TextSecondary: white.Alpha(0.65), // antd colorTextSecondary（dark）
		BgContainer:   antdDarkPanel,
		BgLayout:      antdDarkBg,
		Border:        antdDarkBorder, // antd colorBorder（暗）：#424242 实色
		Radius:        6,
		FontSize:      14,
		Spacing:       4,
		Density:       Comfortable,
		isDark:        true,
	}
	apply(t, opts)
	return t
}

// apply 依序套用 Option。WithDensity 会重置度量，因此密度选项应放在
// 字号/圆角等覆盖之前传入；这里通过"先整体后个别"的顺序保证直觉行为：
// 传入的 Option 按顺序执行，WithDensity 放前面即可被后续覆盖。
func apply(t *AntToken, opts []Option) {
	for _, o := range opts {
		o(t)
	}
}

// HighContrast 返回高对比预设：亮色底 + 纯黑正文 + 加深的次要文字与描边，
// 用于无障碍/强光场景（docs/04）。密度/品牌色等 Option 在预设之后套用。
func HighContrast(opts ...Option) *AntToken {
	t := Light()
	t.Text = black
	t.TextSecondary = ui.Hex("#4d4d4d")
	t.Border = ui.Hex("#8c8c8c")
	t.BgLayout = ui.Hex("#f0f0f0")
	t.BgContainer = white
	apply(t, opts)
	return t
}
