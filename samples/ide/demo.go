// Package ide 提供「IDE / 上位机」风格的紧凑密度示例（docs/06 E3）：
// 在同一个示例里用 ant.Sub 演示紧凑密度下的侧栏、标签页、代码区与状态栏。
package ide

import (
	_ "embed"
	"strings"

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
func Layout(c *ui.Context) {
	// 局部紧凑密度：跟随当前亮暗，只覆盖密度与字号。
	tk := ant.Light(ant.WithDensity(ant.Compact))
	if c.Theme().Dark {
		tk = ant.Dark(ant.WithDensity(ant.Compact))
	}
	ant.Sub(c, tk).Fill().Children(func() {
		t := c.Theme()
		host := ui.Column(c).Fill()
		// 页签、文件树选中项与右侧大纲共用同一个 tab 下标：点树项即切换页签。
		tab := ui.Local(host, "ant.sample.ide.tab", func() int { return 0 })
		// 三个文件各有一段源码；编辑区与大纲按当前页签取对应文件。
		files := []struct{ name, code string }{
			{"main.go", "package main\n\nfunc main() {\n    ant.Apply(c, ant.Light())\n    ant.Button(c, \"保存\", ant.Primary())\n}"},
			{"tabs.go", "package ant\n\n// Tabs 页签（antd Tabs）。\nfunc Tabs(c *ui.Context, selected *int, items []TabItem, opts ...TabsOption) ui.Element {\n    return tabsOf(c, selected, items)\n}\n\nfunc tabsOf(c *ui.Context, selected *int, items []TabItem) ui.Element {\n    return nil\n}"},
			{"drawer.go", "package ant\n\n// Drawer 抽屉（antd Drawer）。\nfunc Drawer(c *ui.Context, open *bool, title string, body func()) ui.Element {\n    return drawerOf(c, open, title, body)\n}"},
		}
		host.Children(func() {
			ui.Column(c).Fill().Border(1, t.Border).Radius(t.Radius).Children(func() {
				// 主体：左文件树 + 中编辑区 + 右大纲（纵向撑满剩余空间）。
				ui.Row(c).FillWidth().Grow(1).AlignItems(ui.Stretch).Children(func() {
					// 左侧文件树。
					left := ui.Column(c).Width(t.Space(34)).
						Padding(0, t.Space(1)).
						Background(t.Surface).Border(1, t.Border)
					left.BorderWidth(0, 1, 0, 0)
					left.Children(func() {
						ui.Text(c, "资源管理器").TextColor(t.TextMuted).FontSize(t.Rem(0.92)).
							Padding(t.Space(1), t.Space(1))
						// 文件树：选中项绑定 tab 下标，点击某一行即切换页签。
						for i, f := range files {
							row := ui.ButtonBase(c).FillWidth().Height(t.Space(7)).
								Padding(0, t.Space(1)).Radius(t.Radius * 0.5).
								Gap(t.Space(1.5)).AlignItems(ui.Center)
							if i == *tab {
								row.Background(t.Selection)
							}
							row.Children(func() {
								ant.Icon(c, ant.File, ant.IconSizeDIP(t.Space(3)), ant.IconColor(t.TextMuted))
								ui.Text(c, f.name).TextColor(t.Text).FontSize(t.Rem(0.92))
							})
							if row.Clicked() {
								*tab = i
							}
						}
					})

					// 中间编辑区。
					main := ui.Column(c).Grow(1).Background(t.Surface)
					main.Children(func() {
						// ant.Tabs 自带整行下边线，这里不要再画第二条边框，
						// 否则暗色下两条线之间会露出 3px 纯黑缝。
						tabs := ui.Row(c).Gap(t.Space(1)).
							Padding(t.Space(1), t.Space(2), 0, t.Space(2)).
							Background(t.Surface)
						tabs.Children(func() {
							items := make([]ant.TabItem, len(files))
							for i, f := range files {
								items[i] = ant.Tab(f.name)
							}
							ant.Tabs(c, tab, items)
						})
						code := ui.Column(c).Fill().Padding(t.Space(2)).Gap(t.Space(1))
						code.Children(func() {
							// 代码随当前页签切换。
							for i, line := range strings.Split(files[*tab].code, "\n") {
								row := ui.Row(c).Gap(t.Space(2))
								row.Children(func() {
									ui.Textf(c, "%d", i+1).TextColor(t.TextMuted).FontSize(t.Rem(0.92))
									ui.Text(c, line).TextColor(t.Text).FontSize(t.Rem(0.92))
								})
							}
						})
					})

					// 右侧大纲：列出当前文件里真实声明的函数（func 开头的行）。
					right := ui.Column(c).Width(t.Space(28)).
						Padding(t.Space(1)).Gap(t.Space(1)).
						Background(t.Surface).Border(1, t.Border)
					right.BorderWidth(0, 0, 0, 1)
					right.Children(func() {
						ui.Text(c, "大纲").TextColor(t.TextMuted).FontSize(t.Rem(0.92))
						for _, line := range strings.Split(files[*tab].code, "\n") {
							if !strings.HasPrefix(line, "func ") {
								continue
							}
							name := strings.TrimPrefix(line, "func ")
							if p := strings.Index(name, "("); p > 0 {
								name = name[:p] + "()"
							}
							ui.Text(c, name).TextColor(t.Text).FontSize(t.Rem(0.92))
						}
					})
				})

				// 底部状态栏。
				status := ui.Row(c).FillWidth().Height(t.Space(7)).
					Padding(0, t.Space(2)).
					Justify(ui.SpaceBetween).AlignItems(ui.Center).
					Background(t.Accent)
				status.Children(func() {
					ui.Text(c, "Go 1.27.4").TextColor(t.AccentText).FontSize(t.Rem(0.92))
					ui.Text(c, "紧凑密度 · Compact").TextColor(t.AccentText).FontSize(t.Rem(0.92))
				})
			})
		})
	})
}

// /sample
