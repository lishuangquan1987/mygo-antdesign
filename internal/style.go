package internal

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// 本文件集中 antd 6.7.2 的「中性色」派生（themes/default|dark/colors.js 与
	// theme/util/alias.js）：antd 的 fill / placeholder / disabled 令牌在亮暗两套
	// 主题里方向不同（亮色是黑色叠层、暗色是白色叠层），控件里直接
	// Background/Surface 混合会在暗色下把层级做反（例如禁用输入框比卡片更暗、
	// 表头比容器更黑）。统一走这里的 helper，数值与 antd 一致。
)

// Ink 是 antd 中性色的叠层基色（colorTextBase）：亮色主题叠黑、暗色主题叠白。
// 所有 fill / 禁用 / 占位色都以它与容器色混合得到，而不要用 Text 本身
// （Text 自带 0.88 / 0.85 透明度，再叠会让暗色的浅色层偏暗）。
func Ink(t *ui.Theme) s.Color {
	if IsDark(t) {
		return s.RGB(255, 255, 255)
	}
	return s.RGB(0, 0, 0)
}

// highContrast 识别库的 HighContrast 预设：亮色底 + 不透明纯黑正文。
// AntToken.Text 只有 HighContrast 会设为不透明纯黑（Light 是 0.88 黑、Dark 是
// 0.85 白），且 HighContrast 不改亮色底；ui.Theme 目前没有独立的高对比标记，
// 派生文字 helper 用这个可观察特征提高对比。若以后 Theme 增加显式标记，应改为
// 读标记，而不是依赖颜色值。
func highContrast(t *ui.Theme) bool {
	return !IsDark(t) && t.Text == s.RGB(0, 0, 0)
}

// HighContrast reports whether t is the library's HighContrast preset. 桥接层
// 用它把焦点环从 antd 默认的低对比 colorPrimaryBorder 改用主色（默认
// #1677ff 对白底 4.10:1）；浅主色时桥接层再回退到正文色，保证高对比预设下
// 键盘焦点仍然清晰可见。派生文字 helper 也用同一判定提高对比。
func HighContrast(t *ui.Theme) bool { return highContrast(t) }

// TextTertiary antd colorTextTertiary：第三级文字（描述文字 colorTextDescription），
// 亮 rgba(0,0,0,0.45)、暗 rgba(255,255,255,0.45)。HighContrast 预设下改用该预设
// 的次要文字色（#4d4d4d，白底 8.45:1），否则 Typography 的 secondary 仍停在
// 0.45 的 3.36:1，预设声称的「加深次要文字」对它不生效。
func TextTertiary(t *ui.Theme) s.Color {
	if highContrast(t) {
		return t.TextMuted
	}
	return Ink(t).Alpha(0.45)
}

// TextQuaternary antd colorTextQuaternary：第四级文字。HighContrast 预设下提高到
// 黑 0.6（#666，白底 5.74:1），占位文字随之达到正文 4.5:1 要求。
func TextQuaternary(t *ui.Theme) s.Color {
	if highContrast(t) {
		return Ink(t).Alpha(0.6)
	}
	return Ink(t).Alpha(0.25)
}

// TextDisabled antd colorTextDisabled（= colorTextQuaternary）。HighContrast 预设下
// 用黑 0.55（#737373，白底 4.74:1），仍弱于正文/占位但可辨认。
func TextDisabled(t *ui.Theme) s.Color {
	if highContrast(t) {
		return Ink(t).Alpha(0.55)
	}
	return TextQuaternary(t)
}

// PlaceholderColor antd colorTextPlaceholder（= colorTextQuaternary）：占位文字。
// HighContrast 下随 TextQuaternary 提升到 0.6（5.74:1）。
func PlaceholderColor(t *ui.Theme) s.Color { return TextQuaternary(t) }

// FillQuaternary antd colorFillQuaternary：亮 0.02、暗 0.04。
func FillQuaternary(t *ui.Theme) s.Color { return t.Surface.Mix(Ink(t), fillAlpha(t, 0.02, 0.04)) }

// FillTertiary antd colorFillTertiary：亮 0.04、暗 0.08。也是 colorBgContainerDisabled
// （禁用容器底）与 controlItemBgHover（菜单 / 下拉项悬浮底）。
func FillTertiary(t *ui.Theme) s.Color { return t.Surface.Mix(Ink(t), fillAlpha(t, 0.04, 0.08)) }

// FillDisabled antd colorBgContainerDisabled：禁用控件的底色（= colorFillTertiary）。
func FillDisabled(t *ui.Theme) s.Color { return FillTertiary(t) }

// FillSecondary antd colorFillSecondary：亮 0.06、暗 0.12（colorBgTextHover：
// 文字按钮与表格行的悬浮底）。
func FillSecondary(t *ui.Theme) s.Color { return t.Surface.Mix(Ink(t), fillAlpha(t, 0.06, 0.12)) }

// LineWidth 1px 线宽（描边、分隔线、步骤条连接线的视觉基准）：不随密度缩放，
// 也不写作裸字面量（样式铁律要求间距 / 尺寸经主题或 internal 取值）。
const LineWidth float32 = 1

// HalfLineWidth 0.5px（BorderBeam 的渐变描边厚度等半像素视觉基准）。
const HalfLineWidth float32 = LineWidth / 2

// CircleRadius 圆形半径 = 尺寸一半（Slider 手柄、FloatButton、开关等
// 「正圆 = 控件高度 / 2」的几何派生；经具名 helper 表达，避免裸除法字面量）。
func CircleRadius(size float32) float32 { return size / 2 }

// FillContent antd colorFillContent：亮 0.06、暗 0.08（Skeleton 骨架条的填充）。
func FillContent(t *ui.Theme) s.Color { return t.Surface.Mix(Ink(t), fillAlpha(t, 0.06, 0.08)) }

// Fill antd colorFill：亮 0.15、暗 0.18（colorFillContentHover / colorBgTextActive：
// 最深的一级填充，默认填充按钮的按下底色）。
func Fill(t *ui.Theme) s.Color { return t.Surface.Mix(Ink(t), fillAlpha(t, 0.15, 0.18)) }

// FillAlter antd colorFillAlter：容器的次级填充（Table/Descriptions 表头、
// 折叠面板头部）（= colorFillQuaternary）。
func FillAlter(t *ui.Theme) s.Color { return FillQuaternary(t) }

// BgSolid antd colorBgSolid：默认色实心按钮的底色。亮 #000、暗 rgba(255,255,255,0.95)。
func BgSolid(t *ui.Theme) s.Color { return inkAlpha(t, 1, 0.95) }

// BgSolidHover antd colorBgSolidHover：亮 rgba(0,0,0,0.75)、暗 #fff。
func BgSolidHover(t *ui.Theme) s.Color { return inkAlpha(t, 0.75, 1) }

// BgSolidActive antd colorBgSolidActive：亮 rgba(0,0,0,0.95)、暗 rgba(255,255,255,0.9)。
func BgSolidActive(t *ui.Theme) s.Color { return inkAlpha(t, 0.95, 0.9) }

// SolidText antd solidTextColor：默认实心按钮上的文字——底色亮（暗色主题的
// 白底）时为黑，否则为白。
func SolidText(t *ui.Theme) s.Color {
	if IsDark(t) {
		return s.RGB(0, 0, 0)
	}
	return s.RGB(255, 255, 255)
}

// BgElevated antd colorBgElevated：浮层（下拉、气泡、通知）的底色。
// MyGo 的 Background/Surface 是容器色，浮层要再亮一档：暗色 #1f1f1f、亮色与容器相同。
func BgElevated(t *ui.Theme) s.Color {
	if !IsDark(t) {
		return t.Surface
	}
	return t.Surface.Mix(s.RGB(255, 255, 255), 0.045)
}

// SplitColor antd colorSplit：分割线。亮 rgba(5,5,5,0.06)、暗 rgba(253,253,253,0.12)。
func SplitColor(t *ui.Theme) s.Color { return inkAlpha(t, 0.06, 0.12) }

// BorderSecondary antd colorBorderSecondary：比 colorBorder 浅一级的实色描边
// （亮 #f0f0f0、暗 #303030），用于 Tabs 导航底线、卡片页签描边。
func BorderSecondary(t *ui.Theme) s.Color {
	if IsDark(t) {
		return t.Surface.Mix(s.RGB(255, 255, 255), 0.11)
	}
	return t.Surface.Mix(s.RGB(0, 0, 0), 0.06)
}

// HandleShadow 开关滑块阴影（antd switch handleShadow 字面量 0 2px 4px #00230b 20%）。
func HandleShadow(t *ui.Theme) s.Color { return s.RGB(0, 35, 11).Alpha(0.2) }

// Typography 重置样式的字面量（antd typography/style/mixins.js getResetStyles）：
// 行内代码底色 rgba(150,150,150,0.1)、键盘底色 rgba(150,150,150,0.06)、
// 描边 rgba(100,100,100,0.2)。半透明灰叠在容器色上，亮暗主题同值。
var (
	CodeBg     = s.RGB(150, 150, 150).Alpha(0.1)
	KeyboardBg = s.RGB(150, 150, 150).Alpha(0.06)
	CodeBorder = s.RGB(100, 100, 100).Alpha(0.2)
)

func fillAlpha(t *ui.Theme, light, dark float32) float32 {
	if IsDark(t) {
		return dark
	}
	return light
}

func inkAlpha(t *ui.Theme, light, dark float32) s.Color {
	return Ink(t).Alpha(fillAlpha(t, light, dark))
}
