package ant

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// DrawerOption 定制 Drawer。
type DrawerOption func(*drawerConfig)

type drawerConfig struct {
	width    float32 // 主题单位数
	closable bool
}

// DrawerWidth 抽屉宽度（主题单位数，默认 94.5 ≈ antd 378px；随密度缩放）。
// 为保证标题/关闭按钮/正文可读，宽度下限为 40 单位（标准 160px / 紧凑 120px），
// 小于该值会被抬到下限；正常宽度（如 80、94.5）不受影响。
func DrawerWidth(units float32) DrawerOption {
	return func(c *drawerConfig) { c.width = units }
}

// DrawerClosable 显示右上角关闭按钮（默认 true）。
func DrawerClosable(b bool) DrawerOption {
	return func(c *drawerConfig) { c.closable = b }
}

// Drawer 抽屉（antd Drawer）：从窗口右侧滑入的面板，带遮罩、标题栏与
// 可滚动内容区。open 由调用方用 *ui.Signal[bool] 持有，点遮罩、Esc 或右上角
// 关闭按钮都会把它置 false（MyGo 1.0 的 DialogBase 在信号为 true 时显示，
// 关闭即卸载内容）：
//
//	drawerOpen := ui.NewSignal(false)
//	ant.Drawer(drawerOpen, "设置", func() {
//	    ant.Paragraph("抽屉内容")
//	}, ant.DrawerWidth(80))
func Drawer(open *ui.Signal[bool], title string, body func(), opts ...DrawerOption) ui.Element {
	c := ui.Current()
	cfg := &drawerConfig{width: 94.5, closable: true}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	// 下限：至少能容纳标题 + 关闭按钮 + 左右 padding（旧示例传 20 单位=80px，
	// 标题会被压成一字一行）。40 单位 = 160px 是仍可读的窄抽屉。
	if cfg.width < 40 {
		cfg.width = 40
	}
	t := ui.Untrack(c.Theme)

	host := ui.Row()
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		// 遮罩：从背景与文字色混出中性灰，再压暗，亮/暗主题都成立。
		// 面板贴右、撑满高度（原 AttachTo 左上/右上对齐的等价写法）。DialogBase
		// 的背板是纵向布局：Align 控制横向、Justify 控制纵向（见 dialog 文档里
		// 用 Justify(End) 从底部滑出的示例），故贴右用 Align(End)、靠上用 Justify(Start)。
		backdrop.Style(
			s.Background(internal.Mask()), s.Align(s.End), s.Justify(s.Start),
			// antd Drawer mask：fade 0→1，motionDurationSlow 300ms（默认 CSS ease；
			// drawer/style/motion.js:20-34,48）。
			ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}, Opacity: true}),
			s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
		)

		// 面板：宽 378（或 DrawerWidth）、圆角 0、容器色；贴右/上/下边（antd Drawer
		// 的 wrapper 无外边距、无描边，靠 boxShadowDrawerRight 分层），从右侧滑入。
		// 阴影只在亮色画：PanelShadow 暗色返回透明（MyGo 矩形阴影在暗色圆角外会
		// 露方角），与 Modal 的处理一致。
		panelAttrs := []s.Attr{
			s.Width(t.Space(cfg.width)),
			s.Height(s.Fill),
			s.Radius(0),
			s.Background(s.Palette.Surface),
			s.Padding(0),
			s.Gap(0),
			// antd Drawer panel：300ms（默认 CSS ease），translateX(100%)→none 且
			// opacity 0.7→1；退场回到 translateX(100%) 与 opacity 0.7（drawer/
			// style/motion.js:35-39,50-54）。
			ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}, Pose: true, Opacity: true}),
			s.Enter(s.X(t.Space(cfg.width)), s.Opacity(0.7)),
			s.Exit(s.X(t.Space(cfg.width)), s.Opacity(0.7)),
		}
		if !internal.IsDark(t) {
			panelAttrs = append(panelAttrs, s.Shadow(s.BoxShadow{X: -6, Y: 0, Blur: 16, Spread: 0, Color: internal.PanelShadow(t)}))
		}
		panel.Style(panelAttrs...)

		panel.Children(func() {
			// 标题栏：内边距 16px 24px（高 56）、标题 16px/600、底线 colorSplit；
			// 关闭按钮 colorIcon→hover colorIconHover、浅底、200ms 过渡。
			head := ui.Row().Style(
				s.Width(s.Fill),
				s.Height(t.Space(14)),
				s.Padding(0, t.Space(6)),
				s.Justify(s.SpaceBetween),
				s.Align(s.Center),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(internal.SplitColor(t)),
			)
			head.Children(func() {
				ui.Text(title).Style(s.TextColor(s.Palette.Text), s.FontSize(internal.ControlFont(t, Large)), s.FontWeight(600))
				if cfg.closable {
					closeBtn := ui.ButtonBase().Style(
						// antd 6.7.2 的 Drawer close 是 24×24（fontSizeLG 16 + paddingXS 8），
						// 但项目 Gallery 工具条统一要求 36px 触控目标（选中/关闭等图标按钮）。
						// 按项目口径取 36×36（t.Space(9)），文案/图标/圆角/悬停仍对齐 antd：
						// 图标 16px、radius 4（borderRadiusSM）、hover colorBgTextHover 浅底。
						// 这是有意的可点性取舍，不再声称与 antd 的 24px 完全一致。
						s.Width(t.Space(9)),
						s.Height(t.Space(9)),
						s.Radius(internal.ControlRadius(t, Small)),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.TextColor(internal.TextTertiary(t)),
						s.Hover(s.Background(internal.FillSecondary(t)), s.TextColor(s.Palette.Text)),
						// antd 6.7.2 drawer/style/index.js:145-183 的 .ant-drawer-close：
						// all 200ms（motionDurationMid，未写 timing-function → CSS ease），
						// color colorIcon→colorIconHover，hover 背景 colorBgTextHover，
						// active 背景 colorBgTextActive（本地 Fill(t)，同 Modal）。
						s.Pressed(s.Background(internal.Fill(t))),
						ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true}),
					).Label(loc().Close)
					closeBtn.Children(func() {
						Icon(Close, IconSizeDIP(t.Space(4)))
					})
					closeBtn.OnClick(func() {
						open.Set(false)
					})
				}
			})
			// 可滚动内容区。
			ui.ScrollView().Style(s.Width(s.Fill)).Children(func() {
				inner := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(6)), s.Gap(t.Space(4)))
				inner.Children(body)
			})
		})
	})
	return host
}
