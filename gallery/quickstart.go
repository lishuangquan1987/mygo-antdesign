package main

// 本文件与 README.md「Quick start」/ README.zh-CN.md「快速开始」的代码块
// 逐字同步（gallery/quickstart_test.go 断言一致），改 README 时同步这里。

const quickStartCode = `package main

import (
	"fmt"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

func main() {
	name := ""
	remember := false

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title: "Hello mygo-antdesign",
			Content: ui.View(func(c *ui.Context) {
				// One line to apply the theme: light preset + custom brand color.
				ant.Apply(c, ant.Light(ant.WithPrimary(ui.RGB(0x16, 0x77, 0xff))))

				// Spacing always comes from theme metrics, so density scales everything.
				t := c.Theme()
				col := ui.Column(c).Gap(t.Space(3)).Padding(t.Space(6))
				col.Children(func() {
					ant.Title(c, "登录", ant.H2)
					ant.TextInput(c, &name, ant.PlaceholderText("用户名"))
					ant.Checkbox(c, &remember, "记住我")
					ant.Button(c, "登录", ant.Primary(), ant.OnClick(func() {
						fmt.Println("登录：", name, remember)
					}))
				})
			}),
		})
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}`
