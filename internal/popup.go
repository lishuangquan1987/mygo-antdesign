package internal

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// 本文件集中两层「底色」语义，避免浮层与页面底色互相污染：
	//
	//   - 容器/浮层色（antd colorBgContainer）：MyGo 用 Theme.Background 画
	//     浮层面板、窗口底与未选中控件，所以桥接层把 Theme.Background 映射为
	//     容器色；浮层因此天然是白（暗色 #141414）；
	//   - 页面底色（antd colorBgLayout）：控件里需要「比容器更暗一层」的派生
	//     （斑马纹、滑轨槽、时间轴圆点、代码块底）一律走 LayoutBg，不要混
	//     Theme.Background。
)

// LayoutBg antd colorBgLayout（页面底色）：亮 #f5f5f5、暗 #000。
func LayoutBg(t *ui.Theme) s.Color {
	if IsDark(t) {
		// 暗色页面底色是纯黑：容器色 #141414 压到 0。
		return t.Surface.Mix(s.RGB(0, 0, 0), 1)
	}
	return t.Surface.Mix(t.Text, 0.04) // #fff → #f5f5f5
}

// PopupPanel 给浮层面板套上 antd 面板外观（容器色 + 1px 描边 + 圆角 +
// 轻阴影）。ui.PopoverBase 不做默认样式，浮层必须显式套这层。
func PopupPanel(t *ui.Theme, panel ui.Element) ui.Element {
	// MyGo 的 stylePanel 自带 4px 内边距；这里清零后由各控件的内容容器自己
	// 给内边距（12px / 4px 等），否则每个浮层都会多出一圈 4px 的「白边」，
	// 尺寸也比 antd 大一圈。外边距（与锚点的 4px 间距）保留。
	return panel.Style(
		s.Padding(0),
		s.Radius(t.Radius+t.Space(0.5)),
		s.Background(BgElevated(t)),
		s.BorderWidth(1),
		s.BorderColor(t.Border),
		s.Shadow(s.BoxShadow{X: 0, Y: 6, Blur: 16, Spread: 0, Color: PanelShadow(t)}),
		// antd 6 zoom-big：scale(0.8)→1 + opacity 0→1，200ms；入场 EaseOutCirc、
		// 退场 EaseInOutCirc（style/motion/zoom.js）。Popover / Popconfirm 共用。
		ui.Animate(&ui.Transition{Animation: MotionZoomIn(), ExitEase: EaseInOutCirc, Pose: true, Opacity: true}),
		s.Enter(s.Opacity(0), s.Pose(s.Transform{Scale: 0.8})),
		s.Exit(s.Opacity(0), s.Pose(s.Transform{Scale: 0.8})),
	)
}

// PopupPanelSlide 同 PopupPanel，但使用 antd Select / Dropdown 的 slide-up /
// slide-down（scaleY(0.8)→1 + opacity，原点在靠近锚点的一侧）。入场
// EaseOutQuint、退场 EaseInQuint，200ms（style/motion/slide.js）；originBottom
// 为 true 时按 slide-down 取右下原点（100% 100%），否则按 slide-up 取左上
// 原点（0% 0%）。
func PopupPanelSlide(t *ui.Theme, panel ui.Element, originBottom bool) ui.Element {
	originY := s.Frac(0)
	originX := s.Frac(0)
	if originBottom {
		originY = s.Frac(1)
		originX = s.Frac(1)
	}
	return panel.Style(
		s.Padding(0),
		s.Radius(t.Radius+t.Space(0.5)),
		s.Background(BgElevated(t)),
		s.BorderWidth(1),
		s.BorderColor(t.Border),
		s.Shadow(s.BoxShadow{X: 0, Y: 6, Blur: 16, Spread: 0, Color: PanelShadow(t)}),
		ui.Animate(&ui.Transition{Animation: MotionSlideIn(), ExitEase: EaseInQuint, Pose: true, Opacity: true}),
		s.Enter(s.Opacity(0), s.Pose(s.Transform{ScaleY: 0.8, OriginX: originX, OriginY: originY})),
		s.Exit(s.Opacity(0), s.Pose(s.Transform{ScaleY: 0.8, OriginX: originX, OriginY: originY})),
	)
}

// Mask 浮层遮罩（antd colorBgMask）：亮暗都用黑色 45%。
//
// 不能用页面底色派生：暗色页面底是 #000，混白会得到一层浅灰遮罩，
// 弹窗后面的内容反而变亮。
func Mask() s.Color {
	return s.RGB(0, 0, 0).Alpha(0.45)
}

// OnMask 遮罩之上的前景色（图片预览的关闭 / 工具图标）。antd 的预览控件
// 在亮暗两套主题下都画白，不能用 t.Text / t.Background 派生（暗色主题的
// Background 是近黑色，图标会消失）。
func OnMask() s.Color {
	return s.RGB(255, 255, 255)
}

// OnMaskHover 遮罩之上图标按钮的悬停底色（白色低透明，antd 预览工具条
// 的 hover 态）。与 OnMask 同理，亮暗两套主题都画白。
func OnMaskHover() s.Color {
	return s.RGB(255, 255, 255).Alpha(0.16)
}

// Transparent 完全透明：预览的 panel 只做容器（放大 / 旋转的载体），
// 不画任何底色。
func Transparent() s.Color {
	return s.RGB(0, 0, 0).Alpha(0)
}

// InverseFill 反色浮层（Tooltip / Toast）的底色。
//
// MyGo 的 Theme.Inverse 留零时由引擎回退到 Text，但控件里读到的是零值
// （全透明）——直接用它画底色会让气泡变成「透明底 + 透明字」，看起来
// 就是悬停没有提示。这里显式做同样的回退。
func InverseFill(t *ui.Theme) s.Color {
	if t.Inverse == (s.Color{}) {
		return t.Text
	}
	return t.Inverse
}

// InverseText 反色浮层上的文字：Theme.InverseText 留零时回退到 Background。
func InverseText(t *ui.Theme) s.Color {
	if t.InverseText == (s.Color{}) {
		return t.Background
	}
	return t.InverseText
}
