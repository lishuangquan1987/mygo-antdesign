package ant

import (
	"runtime"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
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
	if t.TextInverse != (s.Color{}) {
		th.InverseText = t.TextInverse
	}
	// Background 在 MyGo 里既是窗口底，也是浮层面板（stylePanel）、
	// 未选中复选框与弹窗面板的底色——语义更接近 antd 的 colorBgContainer。
	// 页面底色（colorBgLayout）由应用自己画（Gallery 内容区、控件派生色走
	// internal.LayoutBg），这样所有弹出层都是容器色而不是页面灰。
	th.Background = t.BgContainer
	th.Surface = t.BgContainer
	th.Border = t.Border
	// antd 6.7.2 Tooltip / Popover 的默认 mouseEnterDelay 为 0.1s（此前沿用
	// MyGo 默认 600ms，提示出现明显偏慢）。MyGo 用主题字段统一承载该延迟。
	th.TooltipDelay = 100 * time.Millisecond

	// Surface 的 hover / pressed 对齐 antd 的填充令牌：colorFillTertiary（0.04 /
	// 0.08）与 colorFillSecondary（0.06 / 0.12）——文字按钮悬浮底、表格行悬浮、
	// 菜单项悬浮（controlItemBgHover）都用这一对。MyGo 默认的 0.06 / 0.12 偏重。
	th.SurfaceHover = internal.FillTertiary(&th)
	th.SurfacePressed = internal.FillSecondary(&th)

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
	// WithAccent 生成 AccentText / Selection 等；AccentHover / AccentPressed
	// 与 Focus 随后按 antd 色板覆盖（见下）。
	out := th.WithAccent(t.Primary)

	// antd 的主色交互阶取自色板而非明暗混合：亮色 hover 提亮（blue-5）、
	// active 加深（blue-7）；暗色 hover 更亮（暗色板 7）、active 更暗（暗色板 5）。
	// MyGo 的 WithAccent 在亮色下把 hover 做成加深，与 antd 相反，这里覆盖。
	out.AccentHover = HoverColor(out, t.Primary)
	out.AccentPressed = ActiveColor(out, t.Primary)
	// 键盘焦点环（genFocusOutline）：lineWidthFocus 3px、colorPrimaryBorder
	// （blue-3 #91caff）、外扩 1px。MyGo 默认 2px、55% 主色。
	out.Focus = BorderColor(out, t.Primary)
	out.FocusRingWidth = 3
	out.FocusRingOffset = 1

	// HighContrast 预设的 colorPrimaryBorder (#91caff) 在纯白上只有 1.74:1，
	// 不满足 WCAG 2.2 焦点外观建议的 3:1。高对比预设改用主色作 3px 焦点环
	// （默认 #1677ff 对白底 4.1:1）；默认 Light / Dark 的 antd 值保持不变。
	if internal.HighContrast(out) {
		out.Focus = t.Primary
	}

	// 静态渲染场景禁用焦点环（见 WithoutFocusRing）。必须在 WithAccent
	// 之后：它会重算 Focus，先置空会被覆盖（此前的实现因此是无效的）。
	if t.noFocusRing {
		out.Focus = s.Transparent
	}
	return out
}
