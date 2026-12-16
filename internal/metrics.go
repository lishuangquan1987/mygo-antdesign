// Package internal 存放换肤控件共享的状态映射与度量 helper。
// 样式铁律要求所有控件的颜色/间距经由此处或 theme 包取值（AGENTS.md 2.1）。
package internal

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SizeKind 控件尺寸档（对齐 antd size: large / medium / small；medium 在
// antd 6.3 之前叫 middle）。
type SizeKind int

const (
	// SizeMiddle 是零值：控件配置「未指定」与「显式中档」语义一致，
	// 无需额外的 sizeSet 标记或归一化（Go 惯例：零值应有用）。
	SizeMiddle SizeKind = iota
	SizeSmall
	SizeLarge
)

// PanelShadow 浮层阴影参数（y 偏移 6 / 模糊 16 / 不透明度 8%）。
// 暗色主题返回全透明：MyGo 的阴影按矩形绘制、不跟随圆角，暗色下会在
// 圆角面板外侧留下方角黑块；antd 暗色的浮层本身也几乎无阴影。
func PanelShadow(t *ui.Theme) style.Color {
	if IsDark(t) {
		return t.Text.Alpha(0)
	}
	return t.Text.Alpha(0.08)
}

// Luma 返回颜色的感知亮度（0 黑 ~ 1 白）。R/G/B 为 0-255 的字节，按
// Rec.709 权重换算——IsDark 与控件的反差文字色共用这一个实现，避免
// 两套亮度公式并存。
func Luma(c style.Color) float64 {
	return (0.2126*float64(c.R) + 0.7152*float64(c.G) + 0.0722*float64(c.B)) / 255
}

// IsDark 判断当前主题是否为暗色（按背景色相对亮度，阈值取 antd 暗色
// colorBgBase 与亮色 colorBgLayout 之间的中点）。
func IsDark(t *ui.Theme) bool {
	return Luma(t.Background) < 0.4
}

// ControlHeight 控件标准高度：large 40 / middle 32 / small 24（antd
// controlHeight × 1.25 / × 1 / × 0.75）。数值以主题 Spacing 为单位表达
// （4×10 / 4×8 / 4×6），紧凑密度（Spacing=3）下自动缩为 30 / 24 / 18。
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

// ControlRadius 控件按尺寸档的圆角（antd themes/shared/genRadius）：
// 以全局 Radius 为基准，large 取 borderRadiusLG（6→8），small 取
// borderRadiusSM（6→4），middle 取全局值。
func ControlRadius(t *ui.Theme, s SizeKind) float32 {
	r := t.Radius
	switch s {
	case SizeLarge:
		switch {
		case r >= 5 && r < 6:
			return r + 1
		case r >= 6 && r < 16:
			return r + 2
		case r >= 16:
			return 16
		}
		return r
	case SizeSmall:
		switch {
		case r >= 5 && r < 7:
			return 4
		case r >= 7 && r < 8:
			return 5
		case r >= 8 && r < 14:
			return 6
		case r >= 14 && r < 16:
			return 7
		case r >= 16:
			return 8
		}
		return r
	}
	return r
}

// ButtonPaddingX 按钮水平内边距（antd Button token paddingInline）：
// medium / large 15、small 7，均为「视觉留白 16 / 8 减去 1px 描边」——
// MyGo 的 Padding 从描边内侧起算，与 CSS 盒模型一致。
func ButtonPaddingX(t *ui.Theme, s SizeKind) float32 {
	if s == SizeSmall {
		return t.Space(2) - 1
	}
	return t.Space(4) - 1
}

// InputPaddingX 输入类控件（Input / Select / Combobox / DateInput）的水平
// 内边距（antd Input paddingInline）：middle / large 11、small 7（视觉留白
// 12 / 8 减去 1px 描边），比按钮的 16 窄一档。
func InputPaddingX(t *ui.Theme, s SizeKind) float32 {
	if s == SizeSmall {
		return t.Space(2) - 1
	}
	return t.Space(3) - 1
}

// ControlFont 控件字号：large 16（antd fontSizeLG），middle / small 14。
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
