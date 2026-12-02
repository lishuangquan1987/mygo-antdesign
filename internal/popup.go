package internal

import "github.com/egoist/mygo/ui"

// 本文件集中两层「底色」语义，避免浮层与页面底色互相污染：
//
//   - 容器/浮层色（antd colorBgContainer）：MyGo 用 Theme.Background 画
//     浮层面板、窗口底与未选中控件，所以桥接层把 Theme.Background 映射为
//     容器色；浮层因此天然是白（暗色 #141414）；
//   - 页面底色（antd colorBgLayout）：控件里需要「比容器更暗一层」的派生
//     （斑马纹、滑轨槽、时间轴圆点、代码块底）一律走 LayoutBg，不要混
//     Theme.Background。

// LayoutBg antd colorBgLayout（页面底色）：亮 #f5f5f5、暗 #000。
func LayoutBg(t *ui.Theme) ui.Color {
	if IsDark(t) {
		// 暗色页面底色是纯黑：容器色 #141414 压到 0。
		return t.Surface.Mix(ui.RGB(0, 0, 0), 1)
	}
	return t.Surface.Mix(t.Text, 0.04) // #fff → #f5f5f5
}

// PopupPanel 给浮层面板套上 antd 面板外观（容器色 + 1px 描边 + 圆角 +
// 轻阴影）。ui.PopoverBase 不做默认样式，浮层必须显式套这层。
func PopupPanel(t *ui.Theme, panel ui.Element) ui.Element {
	return panel.
		Radius(t.Radius+t.Space(0.5)).
		Background(t.Surface).
		Border(1, t.Border).
		Shadow(0, 6, 16, 0, PanelShadow(t))
}

// Mask 浮层遮罩（antd colorBgMask）：亮暗都用黑色 45%。
//
// 不能用页面底色派生：暗色页面底是 #000，混白会得到一层浅灰遮罩，
// 弹窗后面的内容反而变亮。
func Mask() ui.Color {
	return ui.RGB(0, 0, 0).Alpha(0.45)
}

// InverseFill 反色浮层（Tooltip / Toast）的底色。
//
// MyGo 的 Theme.Inverse 留零时由引擎回退到 Text，但控件里读到的是零值
// （全透明）——直接用它画底色会让气泡变成「透明底 + 透明字」，看起来
// 就是悬停没有提示。这里显式做同样的回退。
func InverseFill(t *ui.Theme) ui.Color {
	if t.Inverse == (ui.Color{}) {
		return t.Text
	}
	return t.Inverse
}

// InverseText 反色浮层上的文字：Theme.InverseText 留零时回退到 Background。
func InverseText(t *ui.Theme) ui.Color {
	if t.InverseText == (ui.Color{}) {
		return t.Background
	}
	return t.InverseText
}
