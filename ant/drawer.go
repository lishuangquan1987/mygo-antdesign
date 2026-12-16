package ant

import (
	"github.com/lishuangquan1987/mygo-antdesign/internal"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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
// 可滚动内容区。open 由调用方持有，点遮罩或 Esc 关闭：
//
//	app.drawerOpen = false // 跨帧存活的状态（App 字段）
//	ant.Drawer(c, &app.drawerOpen, "设置", func() {
//	    ant.Paragraph(c, "抽屉内容")
//	}, ant.DrawerWidth(80))
func Drawer(open *bool, title string, body func(), opts ...DrawerOption) ui.Element {
	c := ui.Current()
	cfg := &drawerConfig{width: 94.5, closable: true}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()

	host := ui.Row()
	// 打开首帧记录一次：从屏幕右缘滑入（antd Drawer 的 open 动效）。
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	opened := ui.Local(host, "ant.drawer.opened", func() bool { return false })
	if !*open {
		*opened = false
	}
	host.Children(func() {
		ui.DialogBase(open, func(backdrop, panel ui.Element) {
			// 遮罩：从背景与文字色混出中性灰，再压暗，亮/暗主题都成立。
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			backdrop.Background(internal.Mask())

			if !*opened {
				// TODO(mygo 1.0): animations keyed on an element are gone: Jump, Velocity and Settled are methods of the *ui.Animated made once (see docs/ui/migration.md#animation)
				panel.Jump("ant.drawer.slide", t.Space(cfg.width))
				*opened = true
			}
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			slide := panel.AnimateTo("ant.drawer.slide", 0, ui.Animation{Duration: 220 * time.Millisecond})

			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .FillHeight is an attribute now: put s.Height(s.Fill) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
			panel.Width(t.Space(cfg.width)).
				FillHeight().
				Radius(0).
				Background(s.Palette.Surface).
				Border(1, s.Palette.Border).
				Translate(slide, 0)
			// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
			panel.BorderWidth(0, 0, 0, 1)
			// TODO(mygo 1.0): .AttachTo is not in 1.0: see docs/ui/migration.md
			panel.AttachTo(backdrop, s.AnchorTopRight, s.AnchorTopRight)

			panel.Children(func() {
				// 标题栏：内边距 16px 24px（高 56）、标题 16px/600、底线 colorSplit；
				// 关闭按钮悬停出浅底、图标 colorTextTertiary。
				// TODO(mygo 1.0): .Height(t.Space(14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				head := ui.Row().Style(s.Width(s.Fill), s.Height(t.Space(14)), s.Padding(0, t.Space(6)), s.Justify(s.SpaceBetween), s.Align(s.Center), s.BorderWidth(1), s.BorderColor(internal.SplitColor(t)))
				// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
				head.BorderWidth(0, 0, 1, 0)
				head.Children(func() {
					ui.Text(title).Style(s.TextColor(s.Palette.Text), s.FontSize(internal.ControlFont(t, Large)), s.FontWeight(600))
					if cfg.closable {
						// TODO(mygo 1.0): .Size(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						closeBtn := ui.ButtonBase().Style(s.Width(t.Space(8)), s.Height(t.Space(8)), s.Radius(t.Radius), s.Align(s.Center), s.Justify(s.Center)).Label(loc().Close)
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						if closeBtn.Hovered() {
							// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
							closeBtn.Background(internal.FillSecondary(t))
						}
						closeBtn.Children(func() {
							Icon(Close, IconSizeDIP(t.Space(3)), IconColor(internal.TextTertiary(t)))
						})
						// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
						closeBtn.OnClick(func() {
							*open = false
						})
					}
				})
				// 可滚动内容区。
				ui.ScrollView().Style(s.Width(s.Fill)).Children(func() {
					// TODO(mygo 1.0): .Padding(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					inner := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(6)), s.Gap(t.Space(4)))
					inner.Children(body)
				})
			})
		})
	})
	return host
}
