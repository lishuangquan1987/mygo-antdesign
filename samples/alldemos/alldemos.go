// Package alldemos 集中维护 Gallery 的示例分组注册清单与顺序，
// 避免 gallery、tools 与测试各自复制一份列表导致漏注册或顺序漂移。
package alldemos

import (
	sample "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/button"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/display"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/divider"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/extrademo"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/feedback"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/ide"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/input"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/layout"
	mobiledemo "github.com/lishuangquan1987/mygo-antdesign/v2/samples/mobile"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/nav"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/selectdemo"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/table"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/theme"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/typography"
)

// Common 返回桌面与 Web 通用示例分组（顺序即 Gallery 侧栏顺序）。
func Common() []sample.WidgetDemo {
	return []sample.WidgetDemo{
		button.Demo(), theme.Demo(), typography.Demo(), divider.Demo(),
		layout.Demo(), input.Demo(), selectdemo.Demo(), display.Demo(),
		table.Demo(), feedback.Demo(), nav.Demo(), extrademo.Demo(), ide.Demo(),
	}
}

// Web 返回发布到 Web/WASM 站点的示例分组：排除依赖桌面能力的 native 示例。
func Web() []sample.WidgetDemo { return Common() }

// Mobile 返回移动端示例分组（docs/design/16 §8：独立注册表，
// 不加入桌面 All() 的统计口径）。
func Mobile() []sample.WidgetDemo {
	return mobiledemo.MobileDemos()
}

// RegisterAll 按当前构建的平台注册全部示例分组。
func RegisterAll() {
	for _, d := range All() {
		sample.Register(d)
	}
}

// RegisterMobile 只注册移动端示例分组（Gallery 启动时调用一次）。它不
// 调用 antmobile.Apply：Apply 需要窗口上下文并安装 Toast 视口，应由根
// 视图在构建期自行调用（见 gallery-mobile/main.go 的 View）。
func RegisterMobile() {
	mobiledemo.RegisterMobile()
}
