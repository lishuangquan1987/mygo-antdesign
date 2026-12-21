package antmobile

import (
	s "github.com/egoist/mygo/style"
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

// fallbackToken 只在上下文连 ui.Theme 都取不到时防 nil；纯 ui 主题（未走
// Apply / Sub）下由 bridge.tokenOf 从 ui.Theme 合成 Token，不落到这里。
var fallbackToken = Light()
