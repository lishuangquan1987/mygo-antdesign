package ant

import s "github.com/egoist/mygo/style"

// antd 6.7.2 默认色板（v6 与 v5 视觉默认 Token 一致；docs/design/04-theme-system.md 的映射表）。
// 语义色阶的完整表（浅底 / 描边 / 悬浮 / 激活，亮暗各一套）在 palette.go。
var (
	antdBlue      = s.Hex("#1677ff") // colorPrimary（亮）
	antdBlueDark  = s.Hex("#1668dc") // colorPrimary（暗）
	antdGreen     = s.Hex("#52c41a") // colorSuccess（亮）
	antdGreenDark = s.Hex("#49aa19") // colorSuccess（暗）
	antdGold      = s.Hex("#faad14") // colorWarning（亮）
	antdGoldDark  = s.Hex("#d89614") // colorWarning（暗）
	antdRed       = s.Hex("#ff4d4f") // colorError（亮）
	antdRedDark   = s.Hex("#dc4446") // colorError（暗）
	antdYellow    = s.Hex("#fadb14") // yellow-6，antd Rating 选中星色

	// 预设色的交互色阶一律经 palette.go 的 HoverColor / ActiveColor / PresetColor
	// 按当前主题取用，不导出「仅亮色」的便捷常量（暗色主题下会取错基色）。
	// 中性色（themes/default|dark/colors.js）：亮色 colorBorder = 白色加深 15%，
	// colorBgLayout = 白色加深 4%；暗色 colorBorder = 黑色提亮 26%（实色，非透明白）。
	antdGrayBorder = s.Hex("#d9d9d9") // colorBorder（亮）
	antdLayout     = s.Hex("#f5f5f5") // colorBgLayout（亮）
	antdDarkBorder = s.Hex("#424242") // colorBorder（暗）
	antdDarkBg     = s.Hex("#000000") // colorBgLayout（暗）
	antdDarkPanel  = s.Hex("#141414") // colorBgContainer（暗）
	white          = s.RGB(255, 255, 255)
	black          = s.RGB(0, 0, 0)
)

// Light 返回 Ant Design 亮色主题（标准密度）。
func Light(opts ...ThemeOption) *AntToken {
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
func Dark(opts ...ThemeOption) *AntToken {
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

// apply 依序套用 ThemeOption。WithDensity 只覆盖用户未经 WithSpacing / WithRadius /
// WithFontSize 显式设置的字段（见 token.go 的 overrides 位标记），因此密度选项
// 与度量覆盖选项的先后顺序不影响结果。
func apply(t *AntToken, opts []ThemeOption) {
	for _, o := range opts {
		if o != nil {
			o(t)
		}
	}
}

// HighContrast 返回高对比预设：亮色底 + 纯黑正文 + 加深的次要文字与描边，
// 用于无障碍/强光场景（见 docs/design/04-theme-system.md）。只有亮色版本；
// 密度/品牌色等 ThemeOption 在预设之后套用。
//
// 次要文字（#4d4d4d，白底 8.45:1）与描边（#8c8c8c，3.36:1）直接写入 AntToken。
// Typography 的 secondary、占位与禁用文字并不都读 Theme.TextMuted，它们由
// internal/style.go 通过「亮色 + 不透明纯黑正文」识别本预设并提高对比（描述
// 8.45:1、占位 5.74:1、禁用 4.74:1）。
//
// 焦点环由 bridge 覆盖：HighContrast 下改用主色（默认 #1677ff 对白底 4.10:1；
// 不再用 antd 默认的 colorPrimaryBorder #91caff 1.74:1）；若调用方
// WithPrimary 给了浅主色，焦点环对比不足 3:1 时回退到正文色（纯黑）。
// 默认 Light / Dark 的 antd colorPrimaryBorder 值保持不变。
func HighContrast(opts ...ThemeOption) *AntToken {
	t := Light()
	t.Text = black
	t.TextSecondary = s.Hex("#4d4d4d")
	t.Border = s.Hex("#8c8c8c")
	t.BgLayout = s.Hex("#f0f0f0")
	t.BgContainer = white
	apply(t, opts)
	return t
}
