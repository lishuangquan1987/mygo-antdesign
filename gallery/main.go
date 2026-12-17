// Gallery 应用入口：注册控件示例并打开窗口。
package main

import (
	"log"

	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/alldemos"
)

// version 由发布流水线注入：go build -ldflags "-X main.version=v0.1.0"。
var version = "dev"

func main() {
	log.Printf("mygo-antdesign Gallery %s", version)

	// 原生控件（日期 / 时间 / 月历 / 查找栏 / 编辑器）的文案与格式随 MyGo 的
	// App Locale；ant 包自身的文案走 ant.Locale（默认已是中文）。
	mygo.App.SetLocale("zh-Hans")

	// 注册控件示例：新增控件时在 samples/alldemos 里追加，native 示例
	// 依赖桌面能力，在 Web/WASM 构建中自动排除（见该包的构建标签文件）。
	alldemos.RegisterAll()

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
