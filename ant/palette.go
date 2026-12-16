package ant

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// antd 6.7.2 预设色板的语义色阶（本文件是 Token 真源之一，与 preset.go 同为
	// 裸色值的唯一豁免）。数值取自 antd 的派生算法（themes/shared/genColorMapToken）：
	//
	//   - 亮色：Base = 色板 6，Hover = 色板 5，Active = 色板 7，Bg / BgHover / Border =
	//     色板 1 / 2 / 3；成功色与警告色的 Hover 例外，取色板 4。
	//   - 暗色（themes/dark）：Base = 暗色色板 6，Hover = 7（更亮），Active = 5（更暗），
	//     Bg / BgHover / Border = 暗色色板 1 / 2 / 3；主色的 Bg / BgHover 特例取
	//     Border / BorderHover（dark/index.js 对选中项底色的覆盖）。
	//
	// 色板值由 @ant-design/colors 的 generate(base, {theme}) 生成后固定于此，
	// 控件通过 HoverColor / ActiveColor / BgColor / BgHoverColor / BorderColor 取用；
	// 自定义品牌色（非官方色板）由混合派生兜底。
)

// colorScale 一个预设色的语义色阶，命名对齐 antd token：Base = colorXxx，
// Hover = colorXxxHover，Active = colorXxxActive，Bg = colorXxxBg，
// BgHover = colorXxxBgHover，Border = colorXxxBorder；HoverLight 是色板 4
// （colorLinkHover / colorXxxBorderHover，成功与警告色的 Hover 取此档）。
type colorScale struct {
	Base, Hover, Active, HoverLight style.Color
	Bg, BgHover, Border             style.Color
}

// presetScale 一个预设色在亮 / 暗主题下的两套色阶。
type presetScale struct{ Light, Dark colorScale }

func cs(base, hover, active, hoverLight, bg, bgHover, border string) colorScale {
	return colorScale{style.Hex(base), style.Hex(hover), style.Hex(active), style.Hex(hoverLight), style.Hex(bg), style.Hex(bgHover), style.Hex(border)}
}

var (
	scaleBlue = presetScale{
		Light: cs("#1677ff", "#4096ff", "#0958d9", "#69b1ff", "#e6f4ff", "#bae0ff", "#91caff"),
		Dark:  cs("#1668dc", "#3c89e8", "#1554ad", "#15417e", "#15325b", "#15417e", "#15325b"),
	}
	scaleRed = presetScale{
		Light: cs("#ff4d4f", "#ff7875", "#d9363e", "#ffa39e", "#fff1f0", "#ffccc7", "#ffa39e"),
		Dark:  cs("#dc4446", "#e86e6b", "#ad393a", "#7e2e2f", "#2c1618", "#451d1f", "#5b2526"),
	}
	scaleGreen = presetScale{ // colorSuccessHover = green-4（非 5）
		Light: cs("#52c41a", "#95de64", "#389e0d", "#95de64", "#f6ffed", "#d9f7be", "#b7eb8f"),
		Dark:  cs("#49aa19", "#6abe39", "#3c8618", "#306317", "#162312", "#1d3712", "#274916"),
	}
	scaleGold = presetScale{ // colorWarningHover = gold-4（非 5）
		Light: cs("#faad14", "#ffd666", "#d48806", "#ffd666", "#fffbe6", "#fff1b8", "#ffe58f"),
		Dark:  cs("#d89614", "#e8b339", "#aa7714", "#7c5914", "#2b2111", "#443111", "#594214"),
	}
	scalePurple = presetScale{
		Light: cs("#722ed1", "#9254de", "#531dab", "#b37feb", "#f9f0ff", "#efdbff", "#d3adf7"),
		Dark:  cs("#642ab5", "#854eca", "#51258f", "#3e2069", "#1a1325", "#24163a", "#301c4d"),
	}
	scaleGeekblue = presetScale{
		Light: cs("#2f54eb", "#597ef7", "#1d39c4", "#85a5ff", "#f0f5ff", "#d6e4ff", "#adc6ff"),
		Dark:  cs("#2b4acb", "#5273e0", "#263ea0", "#203175", "#131629", "#161d40", "#1c2755"),
	}
	scaleCyan = presetScale{
		Light: cs("#13c2c2", "#36cfc9", "#08979c", "#5cdbd3", "#e6fffb", "#b5f5ec", "#87e8de"),
		Dark:  cs("#13a8a8", "#33bcb7", "#138585", "#146262", "#112123", "#113536", "#144848"),
	}
	scaleMagenta = presetScale{ // 官方洋红色板（generate("#EB2F96")）
		Light: cs("#eb2f96", "#f759ab", "#c41d7f", "#ff85c0", "#fff0f6", "#ffd6e7", "#ffadd2"),
		Dark:  cs("#cb2b83", "#e0529c", "#a02669", "#75204f", "#291321", "#40162f", "#551c3b"),
	}
	// presetScales 查表顺序即 Preset 枚举的取值顺序。
	presetScales = []presetScale{scaleBlue, scaleRed, scaleGreen, scaleGold, scalePurple, scaleGeekblue, scaleCyan, scaleMagenta}
)

// Preset 预设色名（与 antd 的 color 属性值一一对应）。
type Preset int

const (
	PresetBlue Preset = iota
	PresetRed
	PresetGreen
	PresetGold
	PresetPurple
	PresetGeekblue
	PresetCyan
	PresetMagenta
)

func (p presetScale) scale(t *ui.Theme) colorScale {
	if t.Dark {
		return p.Dark
	}
	return p.Light
}

// PresetColor 返回预设色在当前主题下的基色（colorXxx）。暗色主题下紫 / 幻蓝 /
// 青的基色与亮色不同（antd 暗色色板由同一算法重新生成）：
//
//	ant.PresetColor(c.Theme(), ant.PresetPurple)
func PresetColor(t *ui.Theme, p Preset) style.Color {
	return presetScales[p].scale(t).Base
}

// 亮 / 暗两张「基色 → 官方色板」索引表，进程内只读。scaleOf 被
// HoverColor / ActiveColor 等在每帧每个控件里调用，用 map 查找替代线性
// 扫描。索引只取决于主题的明暗（色板的取值与主题实例无关），所以按
// 明暗各建一张静态表即可——不能以 *ui.Theme 指针为键：Apply / Sub 每帧
// 都经 toTheme 生成新的主题指针，以指针为键的缓存会每帧新增条目且
// 永不回收（TestScaleOfIsThemeInstanceIndependent 守卫）。
var (
	lightScaleByBase = scaleIndex(false)
	darkScaleByBase  = scaleIndex(true)
)

// scaleIndex 为指定明暗建立「基色 → 色板」索引。
func scaleIndex(dark bool) map[style.Color]colorScale {
	m := make(map[style.Color]colorScale, len(presetScales))
	for _, p := range presetScales {
		s := p.Light
		if dark {
			s = p.Dark
		}
		m[s.Base] = s
	}
	return m
}

// scaleOf 返回 base 命中的官方色板；非官方色返回 ok=false。
func scaleOf(t *ui.Theme, base style.Color) (colorScale, bool) {
	m := lightScaleByBase
	if t.Dark {
		m = darkScaleByBase
	}
	s, ok := m[base]
	return s, ok
}

// HoverColor 返回 base 的悬浮色（colorXxxHover）：官方色板取色板值，
// 自定义色亮暗两套都提亮（antd 暗色的 hover 同样更亮）。主色 / 危险色取
// 色板 5；成功色、警告色与链接色例外取色板 4（见 HoverLightColor）。
func HoverColor(t *ui.Theme, base style.Color) style.Color {
	if s, ok := scaleOf(t, base); ok {
		if s.Base == scaleGreen.scale(t).Base || s.Base == scaleGold.scale(t).Base {
			return s.HoverLight
		}
		return s.Hover
	}
	return base.Mix(style.RGB(255, 255, 255), 0.2)
}

// HoverLightColor 返回色板 4（colorXxxBorderHover）：成功 / 警告 / 信息语义色的
// Hover 阶（genColorMapToken：colorSuccessHover = colorWarningHover = colorInfoHover
// = 色板 4）以及链接的悬浮色（colorLinkHover）。
func HoverLightColor(t *ui.Theme, base style.Color) style.Color {
	if s, ok := scaleOf(t, base); ok {
		return s.HoverLight
	}
	return base.Mix(style.RGB(255, 255, 255), 0.3)
}

// ActiveColor 返回 base 的激活 / 按下色（colorXxxActive）。
func ActiveColor(t *ui.Theme, base style.Color) style.Color {
	if s, ok := scaleOf(t, base); ok {
		return s.Active
	}
	return base.Mix(style.RGB(0, 0, 0), 0.2)
}

// BgColor 返回 base 的浅底色（colorXxxBg，色板 1）：选中项底、填充按钮底、
// 各语义色 Alert / Tag 的底色。
func BgColor(t *ui.Theme, base style.Color) style.Color {
	if s, ok := scaleOf(t, base); ok {
		return s.Bg
	}
	if t.Dark {
		return base.Mix(style.RGB(0, 0, 0), 0.88)
	}
	return base.Mix(style.RGB(255, 255, 255), 0.9)
}

// BgHoverColor 返回 base 浅底色的悬浮阶（colorXxxBgHover，色板 2）。
func BgHoverColor(t *ui.Theme, base style.Color) style.Color {
	if s, ok := scaleOf(t, base); ok {
		return s.BgHover
	}
	if t.Dark {
		return base.Mix(style.RGB(0, 0, 0), 0.8)
	}
	return base.Mix(style.RGB(255, 255, 255), 0.8)
}

// BorderColor 返回 base 的描边色阶（colorXxxBorder，色板 3）：滑块描边、
// 填充按钮的激活底色、键盘焦点环（genFocusOutline）。
func BorderColor(t *ui.Theme, base style.Color) style.Color {
	if s, ok := scaleOf(t, base); ok {
		return s.Border
	}
	if t.Dark {
		return base.Mix(style.RGB(0, 0, 0), 0.6)
	}
	return base.Mix(style.RGB(255, 255, 255), 0.45)
}

// errorBgFilledHover 返回 colorErrorBgFilledHover（危险填充按钮的悬浮底色）：
// antd 取 error-1 与 error-3 的 50% 混合（亮色 #ffcac7）。
func errorBgFilledHover(t *ui.Theme, danger style.Color) style.Color {
	return BgColor(t, danger).Mix(BorderColor(t, danger), 0.5)
}

// SelectionBg 选中项底色（antd controlItemBgActive = colorPrimaryBg）：
// Menu / Select / Table / Tree 选中行与选中项的浅底，亮 #e6f4ff、暗 #15325b。
func SelectionBg(t *ui.Theme) style.Color { return BgColor(t, t.Accent) }
