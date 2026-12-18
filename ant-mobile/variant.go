package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// 状态样式集中管理（docs/design/16 §4.3 / AGENTS 2.1）：hover / pressed /
// disabled / selected 的颜色映射统一在此，控件不得各写一套分支。
//
// antd-mobile 没有独立的 hover 色变量——交互态按主题模式用文本色透明度叠加
// （亮色向黑、暗色向白）；语义色的交互态直接用 MyGo 的 WithAccent 派生阶
// （AccentHover / AccentPressed）。

// colorOf 返回 ColorKind 对应的语义色；Default（或未知）返回零色，
// 由调用方回退中性配色。tok 为 nil（纯 ui 主题下嵌用）时按亮色预设的
// 对应语义色返回，保证控件不 panic。
func colorOf(tok *MobileToken, k ColorKind) s.Color {
	if tok == nil {
		tok = fallbackToken
	}
	switch k {
	case ColorPrimary:
		return tok.Primary
	case ColorSuccess:
		return tok.Success
	case ColorWarning:
		return tok.Warning
	case ColorDanger:
		return tok.Danger
	}
	return s.Color{}
}

// fallbackToken 是纯 ui 主题（未走 Apply / Sub）下的兜底 Token（亮色预设
// 的语义色部分），只用于防 nil；正常应用都应 Apply。
var fallbackToken = Light()

// fillTertiary / fillSecondary：容器上的浅填充（antd-mobile 用
// --adm-color-fill-content 或透明度叠加；这里按主题模式向 Ink 叠加，
// 与 internal.Fill* 同算法但基于移动端主题）。
func fillTertiary(th *ui.Theme) s.Color  { return internal.FillTertiary(th) }
func fillSecondary(th *ui.Theme) s.Color { return internal.FillSecondary(th) }

// textDisabled 返回禁用文本色（antd-mobile --adm-color-text 25% 透明度级别）。
func textDisabled(th *ui.Theme) s.Color { return internal.TextDisabled(th) }

// placeholder 返回占位文本色。
func placeholder(th *ui.Theme) s.Color { return internal.PlaceholderColor(th) }

// pressedAlpha 返回按压态的背景：中性面（无语义色）按主题向 Ink 叠加。
func pressedBg(th *ui.Theme, base s.Color) s.Color {
	if base == (s.Color{}) {
		return fillSecondary(th)
	}
	return internal.Ink(th).Alpha(0.08).Over(base)
}
