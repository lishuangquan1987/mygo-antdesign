package theme

import (
	"runtime"

	"github.com/egoist/mygo/ui"
)

// toTheme 把 AntToken 映射为 ui.Theme（docs/design/04-theme-system.md 的映射表）。
// Accent 相关色阶（hover、pressed、选中、焦点环、文字）由 MyGo 的
// WithAccent 派生，保证与品牌色成套。
func (t *AntToken) toTheme() *ui.Theme {
	base := ui.LightTheme()
	if t.isDark {
		base = ui.DarkTheme()
	}
	th := *base

	// —— 语义色映射 ——
	th.Accent = t.Primary
	th.Danger = t.Error
	th.Warning = t.Warning
	th.Success = t.Success
	th.Text = t.Text
	th.TextMuted = t.TextSecondary
	// TextInverse 是 Tooltip/Toast 上的文字；零值保持 MyGo 默认
	// （Inverse = Text、InverseText = Background）。
	if t.TextInverse != (ui.Color{}) {
		th.InverseText = t.TextInverse
	}
	// Background 在 MyGo 里既是窗口底，也是浮层面板（stylePanel）、
	// 未选中复选框与弹窗面板的底色——语义更接近 antd 的 colorBgContainer。
	// 页面底色（colorBgLayout）由应用自己画（Gallery 内容区、控件派生色走
	// internal.LayoutBg），这样所有弹出层都是容器色而不是页面灰。
	th.Background = t.BgContainer
	th.Surface = t.BgContainer
	th.Border = t.Border

	// Surface 的 hover / pressed 由容器底色与文本色混合派生
	// （antd colorFillSecondary ≈ 文本色 6% / 12% 的叠加）。
	th.SurfaceHover = t.BgContainer.Mix(t.Text, 0.06)
	th.SurfacePressed = t.BgContainer.Mix(t.Text, 0.12)

	// —— 度量映射 ——
	th.Radius = t.Radius
	th.FontSize = t.FontSize
	th.Spacing = t.Spacing
	// 字族：Windows 默认字族缺中文字形时 DirectWrite 会回退到宋体，
	// 中文变成衬线体，与 antd 的无衬线基调不符（标题里中英文两种字形
	// 并排尤其明显）。显式指定中文无衬线字族；macOS/Linux 的系统默认
	// 字体本身就是无衬线，保持空串。
	if runtime.GOOS == "windows" {
		th.Font = "Microsoft YaHei"
	}

	// —— 由主色派生成套色阶 ——
	// WithAccent 生成 AccentHover / AccentPressed / Selection / Focus /
	// AccentText（暗主题下色阶整体更亮）。Info 无独立槽位，跟随主色。
	out := th.WithAccent(t.Primary)

	// 静态渲染场景禁用焦点环（见 WithoutFocusRing）。必须在 WithAccent
	// 之后：它会重算 Focus，先置空会被覆盖（此前的实现因此是无效的）。
	if t.noFocusRing {
		out.Focus = ui.Transparent
	}
	return out
}
