// Package internal 存放换肤控件共享的状态映射与度量 helper。
// 样式铁律要求所有控件的颜色/间距经由此处或 theme 包取值（AGENTS.md 2.1）。
package internal

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// SizeKind 控件尺寸档（对齐 antd size: large / middle / small）。
type SizeKind int

const (
	SizeSmall SizeKind = iota
	SizeMiddle
	SizeLarge
)

// PanelShadow 浮层阴影参数（y 偏移 6 / 模糊 16 / 不透明度 8%）。
// 暗色主题返回全透明：MyGo 的阴影按矩形绘制、不跟随圆角，暗色下会在
// 圆角面板外侧留下方角黑块；antd 暗色的浮层本身也几乎无阴影。
func PanelShadow(t *ui.Theme) ui.Color {
	if IsDark(t) {
		return t.Text.Alpha(0)
	}
	return t.Text.Alpha(0.08)
}

// IsDark 判断当前主题是否为暗色（按背景色相对亮度，阈值取 antd 暗色
// colorBgBase 与亮色 colorBgLayout 之间的中点）。
func IsDark(t *ui.Theme) bool {
	bg := t.Background
	// R/G/B 为 0-255 的字节，按 Rec.709 权重换算成 0-1 亮度。
	lum := (0.2126*float64(bg.R) + 0.7152*float64(bg.G) + 0.0722*float64(bg.B)) / 255
	return lum < 0.4
}

// SizeOf 归一尺寸档：控件配置的零值表示「未指定」，按中档处理
// （SizeKind 的零值是 SizeSmall，直接用零值会误成小号）。
func SizeOf(s SizeKind) SizeKind {
	if s == SizeSmall {
		return SizeMiddle
	}
	return s
}

// ControlHeight 控件标准高度：large 40 / middle 32 / small 24（antd
// controlHeightLG/HS）。数值以主题 Spacing 为单位表达（4×10 / 4×8 / 4×6），
// 紧凑密度（Spacing=3）下自动缩为 30 / 24 / 18。
func ControlHeight(t *ui.Theme, s SizeKind) float32 {
	switch s {
	case SizeLarge:
		return t.Space(10)
	case SizeSmall:
		return t.Space(6)
	default:
		return t.Space(8)
	}
}

// ControlPaddingX 控件水平内边距（antd paddingContentHorizontal）。
// 小档 12 / 中大档 16：两档只差 4px（antd 为 7/11 的比例），同一列里
// 不同尺寸控件的文字起始位置肉眼基本对齐。
func ControlPaddingX(t *ui.Theme, s SizeKind) float32 {
	switch s {
	case SizeSmall:
		return t.Space(3)
	default:
		return t.Space(4)
	}
}

// ControlFont 控件字号：large 约为基准字号的 1.15 倍（antd 16px），
// middle / small 用基准字号。
func ControlFont(t *ui.Theme, s SizeKind) float32 {
	if s == SizeLarge {
		return Rem(t, 1.15)
	}
	return t.FontSize
}

// Rem 取整的 rem 字号：等于 n × 基准字号并舍入整数像素。
//
// MyGo 的 DirectWrite 以 fontEmSize = 字号 × 缩放 栅格化字形，非整数字号
// 无法贴合像素网格，笔画边缘会出现灰色雾感、显得模糊；而 antd 网页版用
// 的都是 14 / 12 这类整数 px 字号。所有需要非整数倍的场景（如 antd 的
// 0.86rem、0.9rem）都应改用本函数，既保留 antd 比例又保证字形锐利。
func Rem(t *ui.Theme, n float32) float32 {
	return float32(math.Round(float64(n * t.FontSize)))
}

// MinFont 文本最小字号。antd 的最小字号是 12（fontSizeSM），更小的
// 文字 DirectWrite 难以栅格化清晰——10px 上下的小字笔画发虚、灰软
// （真机 1:1 截图放大对比：13px 中文锐利、10px 英文明显发虚）。
// 对齐 antd：文本一律不低于 12px。
const MinFont = 12

// FontText 文本字号：Rem 取整后不低于 MinFont。只用于 ui.Text 的
// FontSize；图标等非文字尺寸继续用 Rem（小图标不需要下限）。
func FontText(t *ui.Theme, ratio float32) float32 {
	if px := Rem(t, ratio); px > MinFont {
		return px
	}
	return MinFont
}
