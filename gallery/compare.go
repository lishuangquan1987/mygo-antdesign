package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// comparePane 并排对比中的一栏：小标题 + 局部主题容器。tk 由调用方决定：
// 亮暗对比用当前主题（tokenOf），密度对比用独立的 standard/compact
// （densityCompareToken），避免全局「尺寸」把两栏压成同一套密度。
func (g *Gallery) comparePane(label string, tk *ant.AntToken, view func()) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	pane := ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Gap(t.Space(1)))
	pane.Children(func() {
		ui.Text(label).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(fontAt(t, 0.8)), s.FontWeight(500))
		// 子主题面板：底色/描边跟随各自主题（暗色面板用 BgContainer）。
		// 面板半高显示；内容超出时在面板内滚动（此前注释称 body 滚动兜底
		// 但 body 并无 Scroll，超高内容会被截断）。
		sub := ant.Sub(tk).Style(
			s.Width(s.Fill), s.Grow(1), s.Radius(t.Radius), s.Background(tk.BgContainer), s.BorderWidth(1), s.BorderColor(tk.Border),
		)
		sub.Children(func() {
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				inner := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(3), t.Space(4)))
				inner.Children(func() {
					view()
				})
			})
		})
	})
}
