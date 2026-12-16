package ant_test

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// Example 演示 Apply 的三种常见组合：全局亮色 + 品牌色、全局暗色、
// 以及同一窗口内用 Sub 并排两套主题。切密度只需加 WithDensity。
func Example() {
	var accent string
	view := func() {
		// 全局：亮色 + 品牌色 + 紧凑密度
		ant.Apply(ant.Light(
			ant.WithPrimary(s.Hex("#1677ff")),
			ant.WithDensity(ant.Compact),
		))
		a := ui.Current().Theme().Accent
		accent = fmt.Sprintf("#%02x%02x%02x", a.R, a.G, a.B)

		// 局部：左右并排两套主题（Sub 返回一棵子树，用 Children 填内容）
		left := ant.Sub(ant.Light())
		right := ant.Sub(ant.Dark())
		row := ui.Row().Style(s.Gap(16))
		row.Children(func() {
			left.Children(func() { ui.Text("light") })
			right.Children(func() { ui.Text("dark") })
		})
	}
	ui.NewTester(view, 320, 120).Frame()
	fmt.Println("global accent:", accent)
	// Output:
	// global accent: #1677ff
}
