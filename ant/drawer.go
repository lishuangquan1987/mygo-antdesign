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
	t := ui.Untrack(c.Theme)

	host := ui.Row()
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		// 遮罩：从背景与文字色混出中性灰，再压暗，亮/暗主题都成立。
		// 面板贴右、撑满高度（原 AttachTo 左上/右上对齐的等价写法）。DialogBase
		// 的背板是纵向布局：Align 控制横向、Justify 控制纵向（见 dialog 文档里
		// 用 Justify(End) 从底部滑出的示例），故贴右用 Align(End)、靠上用 Justify(Start)。
		backdrop.Style(
			s.Background(internal.Mask()), s.Align(s.End), s.Justify(s.Start),
			ui.Animate(&ui.Transition{Animation: internal.MotionMid(), Opacity: true}),
			s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
		)

		// 面板：宽 378、圆角 0、容器色、仅左侧 1px 描边；从右侧滑入（antd Drawer
		// 的 open 动效），入场与退场由 DialogBase 的浮层过渡驱动。
		panel.Style(
			s.Width(t.Space(cfg.width)),
			s.Height(s.Fill),
			s.Radius(0),
			s.Background(s.Palette.Surface),
			s.BorderWidth(0, 0, 0, 1),
			s.BorderColor(s.Palette.Border),
			// v1 的 AttachTo 默认给浮层四边留 4px 内距；DialogBase 面板贴边，
			// 这里显式补回，保持抽屉与外框之间的呼吸缝一致。
			s.Margin(t.Space(1)),
			s.Padding(0),
			s.Gap(0),
			ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseAntdOut}, Pose: true, Opacity: true}),
			s.Enter(s.X(t.Space(cfg.width)), s.Opacity(0)),
			s.Exit(s.X(t.Space(cfg.width)), s.Opacity(0)),
		)

		panel.Children(func() {
			// 标题栏：内边距 16px 24px（高 56）、标题 16px/600、底线 colorSplit；
			// 关闭按钮悬停出浅底、图标 colorTextTertiary。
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
						s.Width(t.Space(8)),
						s.Height(t.Space(8)),
						s.Radius(t.Radius),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Hover(s.Background(internal.FillSecondary(t))),
					).Label(loc().Close)
					closeBtn.Children(func() {
						Icon(Close, IconSizeDIP(t.Space(3)), IconColor(internal.TextTertiary(t)))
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
