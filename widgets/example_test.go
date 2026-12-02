package ant_test

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/theme"
	ant "github.com/lishuangquan1987/mygo-antdesign/widgets"
)

// 本文件是 pkg.go.dev 上的可运行示例（Godoc Example）。每个示例用 ui.NewTester
// 在无窗口环境渲染一帧，再打印断言到的文字，既当文档也当冒烟测试。

// 一行接入主题后，按钮的五种类型与主要按钮的点击回调。
func ExampleButton() {
	clicks := 0
	view := func(c *ui.Context) {
		theme.Apply(c, theme.Light())
		col := ui.Column(c).Gap(c.Theme().Space(2))
		col.Children(func() {
			ant.Button(c, "默认")
			ant.Button(c, "主要", ant.Primary(), ant.OnClick(func() { clicks++ }))
			ant.Button(c, "虚线", ant.Dashed())
			ant.Button(c, "文字", ant.Text())
			ant.Button(c, "链接", ant.Link())
		})
	}
	tt := ui.NewTester(view, 240, 200)
	tt.Frame()
	for _, label := range []string{"默认", "主要", "虚线", "文字", "链接"} {
		fmt.Println("rendered:", tt.HasText(label))
	}
	_ = tt.Click("主要")
	fmt.Println("clicks:", clicks)
	// Output:
	// rendered: true
	// rendered: true
	// rendered: true
	// rendered: true
	// rendered: true
	// clicks: 1
}

// 输入框绑定到 View 外部的状态；占位文字、禁用与变更回调都是 Option。
func ExampleInput() {
	name := ""
	changed := 0
	view := func(c *ui.Context) {
		theme.Apply(c, theme.Light())
		ant.Input(c, &name, ant.PlaceholderText("用户名"),
			ant.OnChanged(func() { changed++ }))
		ant.Input(c, &name, ant.InputDisabled(true), ant.PlaceholderText("禁用"))
	}
	tt := ui.NewTester(view, 240, 100)
	tt.Frame()
	tt.ClickAt(120, 16) // 点击第一个输入框聚焦
	tt.Type("Alice")
	tt.Frame()
	fmt.Println("state:", name)
	fmt.Println("changed:", changed > 0)
	// Output:
	// state: Alice
	// changed: true
}

// 表单项即时校验：FormItemValue 提供当前值，FormItemRules 声明规则，
// 错误文案由控件画在输入框下方；值变化时下一帧自动重新校验。
func ExampleForm() {
	name := ""
	view := func(c *ui.Context) {
		theme.Apply(c, theme.Light())
		ant.Form(c, func() {
			ant.FormItem(c, "用户名", func() {
				ant.Input(c, &name)
			},
				ant.FormItemValue(func() string { return name }),
				ant.FormItemRules(ant.FormRule{Required: true, MinLen: 2, Message: "至少 2 个字符"}))
		})
	}
	tt := ui.NewTester(view, 240, 120)
	tt.Frame()
	fmt.Println("error when empty:", tt.HasText("至少 2 个字符"))
	name = "Bob"
	tt.Frame()
	fmt.Println("error when valid:", tt.HasText("至少 2 个字符"))
	// Output:
	// error when empty: true
	// error when valid: false
}

// 表格：表头排序、右对齐列、限高滚动与汇总行。
func ExampleTable() {
	rows := [][]string{{"张三", "34"}, {"李四", "28"}}
	view := func(c *ui.Context) {
		theme.Apply(c, theme.Light())
		ant.Table(c, []ant.TableColumn{
			{Title: "姓名", Sortable: true},
			{Title: "年龄", Sortable: true, Align: ui.End},
		}, rows, ant.TableVirtual(200), ant.TableSummary(func(c *ui.Context) {
			ui.Text(c, "合计 2 人")
		}))
	}
	tt := ui.NewTester(view, 320, 240)
	tt.Frame()
	for _, want := range []string{"姓名", "年龄", "张三", "合计 2 人"} {
		fmt.Println(want, tt.HasText(want))
	}
	// Output:
	// 姓名 true
	// 年龄 true
	// 张三 true
	// 合计 2 人 true
}
