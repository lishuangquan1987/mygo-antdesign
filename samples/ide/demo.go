// Package ide 提供「IDE / 上位机」风格的紧凑密度示例（docs/06 E3）：
// 在同一个示例里用 ant.Sub 演示紧凑密度下的侧栏、标签页、代码区与状态栏。
package ide

import (
	_ "embed"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
	samples "github.com/lishuangquan1987/mygo-antdesign/samples"
)

//go:embed demo.go
var demoSrc string

// Demo 返回 IDE 风格示例。
func Demo() samples.WidgetDemo {
	return samples.WidgetDemo{
		Name:     "IDE 风格",
		Package:  "ant",
		Category: samples.CatOther,
		Summary:  "紧凑密度落地上位机 / IDE 场景：侧栏 + 标签页 + 代码区 + 状态栏。",
		Samples: []samples.Sample{
			{
				Title:       "紧凑型 IDE 布局",
				Description: "ant.Sub + Compact 局部紧凑：点击文件树切换页签，大纲列出当前文件的函数，底部状态栏。",
				Code:        samples.Extract(demoSrc, "layout"),
				View:        Layout,
				Fill:        true,
			},
		},
	}
}

// sample:layout
func Layout() {
	// 局部紧凑密度：跟随当前亮暗，只覆盖密度与字号。
	c := ui.Current()
	tk := ant.Light(ant.WithDensity(ant.Compact))
	if c.Theme().Dark {
		tk = ant.Dark(ant.WithDensity(ant.Compact))
	}
	ant.Sub(tk).Fill().Children(func() {
		t := c.Theme()
		host := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
		// 页签、文件树选中项与右侧大纲共用同一个 tab 下标：点树项即切换页签。
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		tab := ui.Local(host, "ant.sample.ide.tab", func() int { return 0 })
		// 三个文件各有一段源码；编辑区与大纲按当前页签取对应文件。
		files := []struct{ name, code string }{
			{"main.go", "package main\n\nfunc main() {\n    ant.Apply(c, ant.Light())\n    ant.Button(c, \"保存\", ant.Primary())\n}"},
			{"tabs.go", "package ant\n\n// Tabs 页签（antd Tabs）。\nfunc Tabs(c *ui.Context, selected *int, items []TabItem, opts ...TabsOption) ui.Element {\n    return tabsOf(c, selected, items)\n}\n\nfunc tabsOf(c *ui.Context, selected *int, items []TabItem) ui.Element {\n    return nil\n}"},
			{"drawer.go", "package ant\n\n// Drawer 抽屉（antd Drawer）。\nfunc Drawer(c *ui.Context, open *bool, title string, body func()) ui.Element {\n    return drawerOf(c, open, title, body)\n}"},
		}
		host.Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(t.Radius)).Children(func() {
				// 主体：左文件树 + 中编辑区 + 右大纲（纵向撑满剩余空间）。
				ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Stretch)).Children(func() {
					// 左侧文件树。
					// TODO(mygo 1.0): .Width(t.Space(34)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					left := ui.Column().Style(s.Width(t.Space(34)), s.Padding(0, t.Space(1)), s.Background(s.Palette.
						Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
						Border))
					// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
					left.BorderWidth(0, 1, 0, 0)
					left.Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.92)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text("资源管理器").Style(s.TextColor(s.Palette.TextMuted), s.FontSize(t.Rem(0.92)), s.Padding(t.Space(1), t.Space(1)))
						// 文件树：选中项绑定 tab 下标，点击某一行即切换页签。
						for i, f := range files {
							// TODO(mygo 1.0): .Height(t.Space(7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							row := ui.ButtonBase().Style(s.Width(s.Fill), s.Height(t.Space(7)), s.Padding(0, t.Space(1)), s.Radius(t.Radius*0.5), s.Gap(t.Space(1.5)), s.Align(s.Center))
							if i == *tab {
								// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
								row.Background(s.Palette.Selection)
							}
							row.Children(func() {
								ant.Icon(ant.File, ant.IconSizeDIP(t.Space(3)), ant.IconColor(s.Palette.TextMuted))
								// TODO(mygo 1.0): .FontSize(t.Rem(0.92)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(f.name).Style(s.TextColor(s.Palette.Text), s.FontSize(t.Rem(0.92)))
							})
							// TODO(mygo 1.0): this handler changes *tab, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
							row.OnClick(func() {
								*tab = i
							})
						}
					})

					// 中间编辑区。
					main := ui.Column().Style(s.Grow(1), s.Background(s.Palette.Surface))
					main.Children(func() {
						// ant.Tabs 自带整行下边线，这里不要再画第二条边框，
						// 否则暗色下两条线之间会露出 3px 纯黑缝。
						// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						tabs := ui.Row().Style(s.Gap(t.Space(1)), s.Padding(t.Space(1), t.Space(2), 0, t.Space(2)), s.Background(s.Palette.
							Surface))
						tabs.Children(func() {
							items := make([]ant.TabItem, len(files))
							for i, f := range files {
								items[i] = ant.Tab(f.name)
							}
							ant.Tabs(tab, items)
						})
						// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						code := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(t.Space(2)), s.Gap(t.Space(1)))
						code.Children(func() {
							// 代码随当前页签切换。
							// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
							for i, line := range strings.Split(files[*tab].code, "\n") {
								// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								row := ui.Row().Style(s.Gap(t.Space(2)))
								row.Children(func() {
									// TODO(mygo 1.0): .FontSize(t.Rem(0.92)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									ui.Textf("%d", i+1).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(t.Rem(0.92)))
									// TODO(mygo 1.0): .FontSize(t.Rem(0.92)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									ui.Text(line).Style(s.TextColor(s.Palette.Text), s.FontSize(t.Rem(0.92)))
								})
							}
						})
					})

					// 右侧大纲：列出当前文件里真实声明的函数（func 开头的行）。
					// TODO(mygo 1.0): .Width(t.Space(28)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					right := ui.Column().Style(s.Width(t.Space(28)), s.Padding(t.Space(1)), s.Gap(t.Space(1)), s.Background(s.Palette.
						Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
						Border))
					// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
					right.BorderWidth(0, 0, 0, 1)
					right.Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.92)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text("大纲").Style(s.TextColor(s.Palette.TextMuted), s.FontSize(t.Rem(0.92)))
						// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
						for _, line := range strings.Split(files[*tab].code, "\n") {
							if !strings.HasPrefix(line, "func ") {
								continue
							}
							name := strings.TrimPrefix(line, "func ")
							if p := strings.Index(name, "("); p > 0 {
								name = name[:p] + "()"
							}
							// TODO(mygo 1.0): .FontSize(t.Rem(0.92)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(name).Style(s.TextColor(s.Palette.Text), s.FontSize(t.Rem(0.92)))
						}
					})
				})

				// 底部状态栏。
				// TODO(mygo 1.0): .Height(t.Space(7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				status := ui.Row().Style(s.Width(s.Fill), s.Height(t.Space(7)), s.Padding(0, t.Space(2)), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Background(s.Palette.
					Accent))
				status.Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.92)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("Go 1.27.4").Style(s.TextColor(s.Palette.AccentText), s.FontSize(t.Rem(0.92)))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.92)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("紧凑密度 · Compact").Style(s.TextColor(s.Palette.AccentText), s.FontSize(t.Rem(0.92)))
				})
			})
		})
	})
}

// /sample
