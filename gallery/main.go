// Gallery 应用入口：注册控件示例并打开窗口。
package main

import (
	"log"

	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"

	samples "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/button"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/display"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/divider"
	extrademo "github.com/lishuangquan1987/mygo-antdesign/v2/samples/extrademo"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/feedback"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/ide"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/input"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/layout"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/native"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/nav"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/selectdemo"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/table"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/theme"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/typography"
)

// version 由发布流水线注入：go build -ldflags "-X main.version=v0.1.0"。
var version = "dev"

func main() {
	log.Printf("mygo-antdesign Gallery %s", version)

	// 原生控件（日期 / 时间 / 月历 / 查找栏 / 编辑器）的文案与格式随 MyGo 的
	// App Locale；ant 包自身的文案走 ant.Locale（默认已是中文）。
	mygo.App.SetLocale("zh-Hans")

	// 注册控件示例：新增控件时在此追加一行。
	samples.Register(button.Demo())
	samples.Register(theme.Demo())
	samples.Register(typography.Demo())
	samples.Register(divider.Demo())
	samples.Register(layout.Demo())
	samples.Register(input.Demo())
	samples.Register(selectdemo.Demo())
	samples.Register(display.Demo())
	samples.Register(table.Demo())
	samples.Register(feedback.Demo())
	samples.Register(nav.Demo())
	samples.Register(extrademo.Demo())
	samples.Register(ide.Demo())
	samples.Register(native.Demo())

	g := NewGallery()
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "mygo-antdesign Gallery " + version,
			Width:     1280,
			Height:    800,
			MinWidth:  960,
			MinHeight: 600,
			Content:   ui.View(g.View),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
