// Package ide 提供「IDE / 上位机」风格的紧凑密度示例（docs/06 E3）：
// 在同一个示例里用 ant.Sub 演示紧凑密度下的侧栏、标签页、代码区与状态栏。
package ide

import (
	_ "embed"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	samples "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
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
	if ui.Untrack(c.Theme).Dark {
		tk = ant.Dark(ant.WithDensity(ant.Compact))
	}
	ant.Sub(tk).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		t := ui.Untrack(c.Theme)
		// 页签、文件树选中项与右侧大纲共用同一个 tab 信号：点树项即切换页签。
		tab := ui.NewSignal(0)
		// 三个文件各有一段源码；编辑区与大纲按当前页签取对应文件。
		files := []struct{ name, code string }{
			{"main.go", "package main\n\nfunc main() {\n    ant.Apply(ant.Light())\n    ant.Button(\"保存\", ant.Primary())\n}"},
			{"tabs.go", "package ant\n\n// Tabs 页签（antd Tabs）。\nfunc Tabs(selected *ui.Signal[int], items []TabItem, opts ...TabsOption) ui.Element {\n    return tabsOf(selected, items)\n}\n\nfunc tabsOf(selected *ui.Signal[int], items []TabItem) ui.Element {\n    return nil\n}"},
			{"drawer.go", "package ant\n\n// Drawer 抽屉（antd Drawer）。\nfunc Drawer(open *ui.Signal[bool], title string, body func()) ui.Element {\n    return drawerOf(open, title, body)\n}"},
		}
		host := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
		host.Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(t.Radius)).Children(func() {
				// 主体：左文件树 + 中编辑区 + 右大纲（纵向撑满剩余空间）。
				ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Stretch)).Children(func() {
					// 左侧文件树。
					left := ui.Column().Style(s.Width(t.Space(34)), s.Padding(0, t.Space(1)), s.Background(s.Palette.
						Surface), s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border))
					left.Children(func() {
						ui.Text("资源管理器").Style(s.TextColor(s.Palette.TextMuted), s.FontSize(t.Rem(0.92)), s.Padding(t.Space(1), t.Space(1)))
						// 文件树：选中底色绑定 tab 信号，点击某一行即切换页签。
						for i, f := range files {
							row := ui.ButtonBase().Style(
								s.Width(s.Fill), s.Height(t.Space(7)), s.Padding(0, t.Space(1)),
								s.Radius(t.Radius*0.5), s.Gap(t.Space(1.5)), s.Align(s.Center),
								s.Background(func() s.Color {
									if tab.Get() == i {
										return s.Palette.Selection
									}
									return s.Transparent
								}),
								// hover 用主题常量色（s.Hover 内不能放函数/信号）；
								// 悬停时给出可点击反馈。
								s.Hover(s.Background(s.Palette.SurfaceHover)),
							)
							row.Children(func() {
								ant.Icon(ant.File, ant.IconSizeDIP(t.Space(3)), ant.IconColor(s.Palette.TextMuted))
								// 选中行在 hover 变灰底时仍保留主色文字，选中状态不丢。
								ui.Text(f.name).Style(
									s.TextColor(func() s.Color {
										if tab.Get() == i {
											return t.Accent
										}
										return s.Palette.Text
									}),
									s.FontSize(t.Rem(0.92)),
								)
							})
							row.OnClick(func() {
								tab.Set(i)
							})
						}
					})

					// 中间编辑区。
					main := ui.Column().Style(s.Grow(1), s.Background(s.Palette.Surface))
					main.Children(func() {
						// ant.Tabs 自带整行下边线，这里不要再画第二条边框，
						// 否则暗色下两条线之间会露出 3px 纯黑缝。
						tabs := ui.Row().Style(s.Gap(t.Space(1)), s.Padding(t.Space(1), t.Space(2), 0, t.Space(2)), s.Background(s.Palette.Surface))
						tabs.Children(func() {
							items := make([]ant.TabItem, len(files))
							for i, f := range files {
								items[i] = ant.Tab(f.name)
							}
							ant.Tabs(tab, items)
						})
						code := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(t.Space(2)), s.Gap(t.Space(1)))
						code.Children(func() {
							// 代码随当前页签切换：Dynamic 读取 tab 信号后重建行。
							// 代码区用等宽字体（与 ant.CodeBlock / CodeEditor 一致），
							// 保证缩进对齐；UI 文本仍保持原字体。
							const mono = "Consolas, 'Courier New', monospace"
							ui.Dynamic(func() {
								for i, line := range strings.Split(files[tab.Get()].code, "\n") {
									row := ui.Row().Style(s.Gap(t.Space(2)))
									row.Children(func() {
										ui.Textf("%d", i+1).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(t.Rem(0.92)), s.Font(mono))
										ui.Text(line).Style(s.TextColor(s.Palette.Text), s.FontSize(t.Rem(0.92)), s.Font(mono))
									})
								}
							})
						})
					})

					// 右侧大纲：列出当前文件里真实声明的函数（func 开头的行）。
					right := ui.Column().Style(s.Width(t.Space(28)), s.Padding(t.Space(1)), s.Gap(t.Space(1)), s.Background(s.Palette.
						Surface), s.BorderWidth(0, 0, 0, 1), s.BorderColor(s.Palette.Border))
					right.Children(func() {
						ui.Text("大纲").Style(s.TextColor(s.Palette.TextMuted), s.FontSize(t.Rem(0.92)))
						ui.Dynamic(func() {
							for _, line := range strings.Split(files[tab.Get()].code, "\n") {
								if !strings.HasPrefix(line, "func ") {
									continue
								}
								name := strings.TrimPrefix(line, "func ")
								if p := strings.Index(name, "("); p > 0 {
									name = name[:p] + "()"
								}
								ui.Text(name).Style(s.TextColor(s.Palette.Text), s.FontSize(t.Rem(0.92)))
							}
						})
					})
				})

				// 底部状态栏。
				status := ui.Row().Style(s.Width(s.Fill), s.Height(t.Space(7)), s.Padding(0, t.Space(2)), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Background(s.Palette.
					Accent))
				status.Children(func() {
					ui.Text("Go 1.27.3").Style(s.TextColor(s.Palette.AccentText), s.FontSize(t.Rem(0.92)))
					ui.Text("紧凑密度 · Compact").Style(s.TextColor(s.Palette.AccentText), s.FontSize(t.Rem(0.92)))
				})
			})
		})
	})
}

// /sample
