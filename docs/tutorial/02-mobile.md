# 从桌面到手机：用 ant-mobile 写一个移动端应用

本教程面向已经读过[入门教程](01-getting-started.md)、想在 MyGo 上做手机界面的开发者。`ant-mobile` 是 v2 模块里的独立公开包，与桌面 `ant` 并列共存、互不依赖——本教程只讲移动包，**两者不能混进同一个页面**。每一步都是完整可编译的程序（代码块由 `docs/tutorial/tutorial_test.go` 在 CI 中逐个编译）。

> 与桌面教程相同的信号模型在这里全部适用：状态放 `*ui.Signal[T]`，视图只跑一次。移动端特有的两条是：主题 `antmobile.Apply` 要在**根视图构建期内**调用（它需要窗口上下文，并顺带安装 Toast 视口），以及组件尺寸按 390px 手机宽度、13px 主字号设计。

## 1. 第一个手机窗口：NavBar + List

```go
package main

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
)

type app struct{}

func main() {
	g := &app{}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Demo",
			Width:   390,
			Height:  844,
			Content: ui.View(g.View),
		})
	})
	mygo.App.Run()
}

func (a *app) View() {
	antmobile.Apply(antmobile.Light())

	root := ui.Column().Style(s.Background(antmobile.Light().Background))
	root.Children(func() {
		antmobile.NavBar("订单", antmobile.NavBarBack(true), antmobile.NavBarBackText("返回"))
		antmobile.List([]antmobile.ListItem{
			{Title: "待付款", Extra: "2 笔", Arrow: true},
			{Title: "已发货", Extra: "1 笔", Arrow: true},
		}, antmobile.ListHeader("我的订单"))
	})
}
```

三个要点：

- `Apply` 在视图里调用后，后续控件全部拿到 antd-mobile 主题；运行时切换亮暗需要重建根视图（同桌面教程的说明）。
- `List` 条目是切片（对齐 antd-mobile 的数据形态），`OnClick` / `Disabled` 直接写在条目上。
- `NavBar` 的返回文案与回调都是 Option；真机上顶部的系统状态栏由 `antmobile.SafeArea` 处理。

## 2. 表单：输入、校验与提交

```go
package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
)

type app struct {
	name    *ui.Signal[string]
	phone   *ui.Signal[string]
	invalid *ui.Signal[bool]
}

func main() {
	a := &app{
		name:    ui.NewSignal(""),
		phone:   ui.NewSignal(""),
		invalid: ui.NewSignal(false),
	}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Form",
			Width:   390,
			Height:  500,
			Content: ui.View(a.View),
		})
	})
	mygo.App.Run()
}

func (a *app) View() {
	antmobile.Apply(antmobile.Light())

	antmobile.Form([]antmobile.FormItemConfig{
		{Label: "姓名", Required: true, Child: func() {
			antmobile.Input(a.name, antmobile.InputPlaceholder("请输入姓名"))
		}},
		{Label: "手机号", Child: func() {
			antmobile.Input(a.phone, antmobile.InputPlaceholder("11 位手机号"))
		}},
		{Label: "地址", Child: func() {
			antmobile.TextArea(ui.NewSignal(""), antmobile.TextAreaRows(3))
		}},
	}, antmobile.FormFooter(func() {
		antmobile.Button("提交", antmobile.ButtonColor(antmobile.ColorPrimary),
			antmobile.ButtonBlock(),
			antmobile.ButtonOnClick(func() {}))
	}))
}
```

校验逻辑由应用持有：把校验结果写进信号，再把它接到 `FormItemConfig.Invalid` 与 `InvalidText`（错误文案红字）。

## 3. 弹层与轻提示：Dialog / ActionSheet / Toast

```go
package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
)

type app struct {
	dialog *ui.Signal[bool]
	sheet  *ui.Signal[bool]
}

func main() {
	a := &app{dialog: ui.NewSignal(false), sheet: ui.NewSignal(false)}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Feedback",
			Width:   390,
			Height:  400,
			Content: ui.View(a.View),
		})
	})
	mygo.App.Run()
}

func (a *app) View() {
	antmobile.Apply(antmobile.Light())

	antmobile.Button("删除订单", antmobile.ButtonColor(antmobile.ColorDanger),
		antmobile.ButtonOnClick(func() { a.dialog.Set(true) }))
	antmobile.Button("更多操作",
		antmobile.ButtonOnClick(func() { a.sheet.Set(true) }))

	antmobile.Dialog(a.dialog, "确认删除",
		antmobile.DialogContent("删除后不可恢复"),
		antmobile.DialogOnConfirm(func() {
			antmobile.Toast("已删除", antmobile.ToastIcon(antmobile.ToastSuccess))
		}))
	antmobile.ActionSheet(a.sheet, []antmobile.ActionSheetAction{
		{Text: "拍照"},
		{Text: "从相册选择"},
		{Text: "删除", Danger: true},
	})
}
```

命令式静态方法映射：`Dialog.alert()` / `Dialog.confirm()` 对应 `antmobile.DialogAlert` / `antmobile.DialogConfirm`；`Toast.show()` 对应包级 `antmobile.Toast(...)`。宿主视口由 `Apply` 安装，一个窗口只有一个。

## 4. 底部导航：TabBar 受控切页

```go
package main

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
)

type app struct {
	tab *ui.Signal[int]
}

func main() {
	a := &app{tab: ui.NewSignal(0)}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Tabs",
			Width:   390,
			Height:  500,
			Content: ui.View(a.View),
		})
	})
	mygo.App.Run()
}

func (a *app) View() {
	antmobile.Apply(antmobile.Light())

	col := ui.Column().Style(s.Gap(0))
	col.Children(func() {
		ui.Dynamic(func() {
			body := ui.Box().Style(s.Grow(1), s.AlignSelf(s.Stretch))
			body.Children(func() {
				ui.Textf("第 %d 页", a.tab.Get()+1)
			})
		})
		antmobile.TabBar(a.tab, []antmobile.TabBarItem{
			{Title: "首页", Icon: func() { antmobile.Icon(antmobile.IconAppOutline) }},
			{Title: "我的", Icon: func() { antmobile.Icon(antmobile.IconUserOutline) }, Badge: "3"},
		})
	})
}
```

选中索引由 `*ui.Signal[int]` 持有；内容区用 `ui.Dynamic` 跟随信号切页（视图只跑一次，`if` 不会重跑）。

## 5. 选择器：滚轮与级联

```go
package main

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
)

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Picker",
			Width:   390,
			Height:  600,
			Content: ui.View(pickerView),
		})
	})
	mygo.App.Run()
}

func pickerView() {
	antmobile.Apply(antmobile.Light())

	city := ui.NewSignal(0)
	col := ui.Column().Style(s.Gap(16))
	col.Children(func() {
		antmobile.Picker(city, []string{"北京", "上海", "广州"},
			antmobile.PickerTitle("选择城市"),
			antmobile.PickerOnSelect(func(values []int) {}))
		antmobile.CascadePickerView(city, []antmobile.CascaderOptionData{
			{Label: "浙江", Children: []antmobile.CascaderOptionData{{Label: "杭州"}, {Label: "宁波"}}},
			{Label: "江苏", Children: []antmobile.CascaderOptionData{{Label: "南京"}}},
		})
	})
}
```

滚轮惯性、触感由 MyGo 的 `ui/mobile.Wheel` 提供；桌面预览用鼠标滚轮即可体验。

## 6. 主题：亮暗切换与品牌色

```go-fragment
package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
)

var dark *ui.Signal[bool]

func view() {
	if dark.Get() {
		antmobile.Apply(antmobile.Dark(antmobile.WithPrimary(s.Hex("#3086ff"))))
	} else {
		antmobile.Apply(antmobile.Light())
	}
	antmobile.Button("切换主题", antmobile.ButtonOnClick(func() {
		dark.Set(!dark.Get())
	}))
}
```

`WithPrimary` 覆盖品牌主色；运行时切换与桌面一致——改信号后让根视图重建（`ui.Dynamic` 包住 Apply 与控件树）。

## 7. 桌面预览与真机

- 桌面预览：仓库内 `go run ./gallery-mobile`，所有示例在 390×844 手机外框里渲染。
- 手机 / 模拟器：按 MyGo 的文档用 `mygo dev -platform ios` / `-platform android` 运行，`mygo build -platform ios` / `android` 出包；触摸手势（滚轮、滑动、下拉刷新）在手机上自动生效。
- Web/WASM：`GOOS=js GOARCH=wasm go build ./ant-mobile` 已在 CI 验证，纯 Go 交叉编译。

## 与桌面 ant 包的关系

`ant`（Ant Design v6.7.2 桌面规范）与 `antmobile`（Ant Design Mobile v5.43.0 规范）是两个独立包：不同的 Token、图标、Locale 与状态样式。一个页面只用其中一套；两套主题可在同一个窗口的不同子树里并排预览（`ant.Sub` 与 `antmobile.Sub`）。更多差异与实施台账见 [docs/design/16-mobile.md](../design/16-mobile.md)。
