package theme_test

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal/theme"
)

// Example 演示 theme.Apply 的三种常见组合：全局亮色 + 品牌色、全局暗色、
// 以及同一窗口内用 Sub 并排两套主题。切密度只需加 WithDensity。
func Example() {
	var accent string
	view := func(c *ui.Context) {
		// 全局：亮色 + 品牌色 + 紧凑密度
		theme.Apply(c, theme.Light(
			theme.WithPrimary(ui.Hex("#1677ff")),
			theme.WithDensity(theme.Compact),
		))
		a := c.Theme().Accent
		accent = fmt.Sprintf("#%02x%02x%02x", a.R, a.G, a.B)

		// 局部：左右并排两套主题（Sub 返回一棵子树，用 Children 填内容）
		left := theme.Sub(c, theme.Light())
		right := theme.Sub(c, theme.Dark())
		row := ui.Row(c).Gap(16)
		row.Children(func() {
			left.Children(func() { ui.Text(c, "light") })
			right.Children(func() { ui.Text(c, "dark") })
		})
	}
	ui.NewTester(view, 320, 120).Frame()
	fmt.Println("global accent:", accent)
	// Output:
	// global accent: #1677ff
}
