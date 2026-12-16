package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// comparePane 并排对比中的一栏：小标题 + 局部主题容器。
func (g *Gallery) comparePane(label string, dark bool, density ant.Density, view func()) {
	c := ui.Current()
	t := c.Theme()
	tk := g.tokenOf(dark, density)
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	pane := ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Gap(t.Space(1)))
	pane.Children(func() {
		ui.Text(label).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(fontAt(t, 0.8)), s.FontWeight(500))
		// 子主题面板：底色/描边跟随各自主题（暗色面板用 BgContainer）。
		// 面板半高显示；内容超出时在面板内滚动（此前注释称 body 滚动兜底
		// 但 body 并无 Scroll，超高内容会被截断）。
		sub := ant.Sub(tk).
			FillWidth().Grow(1).
			Radius(t.Radius).
			Background(tk.BgContainer).
			Border(1, tk.Border)
		sub.Children(func() {
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				inner := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(3), t.Space(4)))
				inner.Children(func() {
					view()
				})
			})
		})
	})
}
