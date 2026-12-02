package widgets_test

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal/theme"
	"github.com/lishuangquan1987/mygo-antdesign/internal/widgets"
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
			widgets.Button(c, "默认")
			widgets.Button(c, "主要", widgets.Primary(), widgets.OnClick(func() { clicks++ }))
			widgets.Button(c, "虚线", widgets.Dashed())
			widgets.Button(c, "文字", widgets.Text())
			widgets.Button(c, "链接", widgets.Link())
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
		widgets.Input(c, &name, widgets.PlaceholderText("用户名"),
			widgets.OnChanged(func() { changed++ }))
		widgets.Input(c, &name, widgets.InputDisabled(true), widgets.PlaceholderText("禁用"))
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
		widgets.Form(c, func() {
			widgets.FormItem(c, "用户名", func() {
				widgets.Input(c, &name)
			},
				widgets.FormItemValue(func() string { return name }),
				widgets.FormItemRules(widgets.FormRule{Required: true, MinLen: 2, Message: "至少 2 个字符"}))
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
		widgets.Table(c, []widgets.TableColumn{
			{Title: "姓名", Sortable: true},
			{Title: "年龄", Sortable: true, Align: ui.End},
		}, rows, widgets.TableVirtual(200), widgets.TableSummary(func(c *ui.Context) {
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

// 下拉选择：候选是字符串切片，选中值写回调用方的 *string；OnChange 在值
// 真正变化时触发。这里走键盘路径（↓ 高亮、Enter 确认），鼠标点击同理。
func ExampleSelect() {
	city, changed := "", 0
	view := func(c *ui.Context) {
		theme.Apply(c, theme.Light())
		widgets.Select(c, &city, []string{"北京", "上海", "广州"},
			widgets.OnChange(func() { changed++ }))
	}
	tt := ui.NewTester(view, 240, 240)
	tt.Frame()
	rect, ok := tt.Find("请选择")
	fmt.Println("placeholder:", ok)
	tt.ClickAt(rect.X+rect.W/2, rect.Y+rect.H/2) // 点触发器展开候选面板
	tt.Frame()
	fmt.Println("opened:", tt.HasText("广州"))
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	fmt.Println("value:", city)
	fmt.Println("changed:", changed)
	// Output:
	// placeholder: true
	// opened: true
	// value: 北京
	// changed: 1
}

// 多选下拉：选中项以标签形式排在触发器内，点标签上的 × 单独移除，
// ControlMaxCount 可限制上限。
func ExampleSelectMulti() {
	tags := []string{}
	calls := 0
	view := func(c *ui.Context) {
		theme.Apply(c, theme.Light())
		widgets.SelectMulti(c, &tags, []string{"前端", "后端", "设计"},
			widgets.ControlPlaceholder("选择岗位"),
			widgets.ControlMaxCount(2),
			widgets.OnChange(func() { calls++ }))
	}
	tt := ui.NewTester(view, 360, 320)
	tt.Frame()
	_ = tt.Click("多选下拉") // 打开候选浮层
	tt.Frame()
	_ = tt.Click("前端")
	tt.Frame()
	fmt.Println("selected:", tags)
	fmt.Println("changed:", calls)
	// Output:
	// selected: [前端]
	// changed: 1
}

// 页签：selected 为选中下标，TabsOnChange 报告新下标；文案与样式都跟随主题。
func ExampleTabs() {
	tab, changed := 0, -1
	view := func(c *ui.Context) {
		theme.Apply(c, theme.Light())
		widgets.Tabs(c, &tab, []string{"常规", "外观", "高级"},
			widgets.TabsOnChange(func(i int) { changed = i }))
	}
	tt := ui.NewTester(view, 420, 120)
	tt.Frame()
	if err := tt.Click("外观"); err != nil {
		fmt.Println("click:", err)
	}
	tt.Frame()
	fmt.Println("selected:", tab)
	fmt.Println("changed:", changed)
	// Output:
	// selected: 1
	// changed: 1
}

// 弹窗：open 由调用方持有；OnOk / OnCancel 里改状态即关闭（控件自身不改 open）。
func ExampleModal() {
	open, clickedOk := true, 0
	view := func(c *ui.Context) {
		theme.Apply(c, theme.Light())
		widgets.Modal(c, &open, "确认删除", func() {
			ui.Text(c, "删除后不可恢复，是否继续？")
		}, widgets.OnOk(func() { clickedOk++ }))
	}
	tt := ui.NewTester(view, 640, 400)
	tt.Frame()
	fmt.Println("body:", tt.HasText("删除后不可恢复，是否继续？"))
	_ = tt.Click("确定")
	tt.Frame()
	fmt.Println("ok:", clickedOk)
	// Output:
	// body: true
	// ok: 1
}

// 抽屉：从右侧滑入的面板，内容区可滚动；DrawerWidth 以主题单位指定宽度，
// 点标题栏关闭按钮或遮罩都会把 open 置为 false。
func ExampleDrawer() {
	open := true
	view := func(c *ui.Context) {
		theme.Apply(c, theme.Light())
		widgets.Drawer(c, &open, "筛选条件", func() {
			ui.Text(c, "按状态、时间范围过滤列表")
		}, widgets.DrawerWidth(40))
	}
	tt := ui.NewTester(view, 720, 400)
	tt.Frame()
	fmt.Println("title:", tt.HasText("筛选条件"))
	fmt.Println("body:", tt.HasText("按状态、时间范围过滤列表"))
	// 等滑入动画结束（动画期间面板还在窗口右缘外，点不到关闭按钮）。
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	_ = tt.Click("关闭")
	tt.Frame()
	fmt.Println("open after close:", open)
	// Output:
	// title: true
	// body: true
	// open after close: false
}

// 通知卡片：右上角浮层，带类型图标、标题与描述；关闭按钮写回 open。
func ExampleNotification() {
	open := true
	view := func(c *ui.Context) {
		theme.Apply(c, theme.Light())
		widgets.Notification(c, &open, "部署完成", "v0.6.1 已上线到生产环境",
			widgets.NotificationType(widgets.AlertSuccess))
	}
	tt := ui.NewTester(view, 720, 300)
	tt.Frame()
	fmt.Println("title:", tt.HasText("部署完成"))
	fmt.Println("desc:", tt.HasText("v0.6.1 已上线到生产环境"))
	_ = tt.Click("关闭")
	tt.Frame()
	fmt.Println("open:", open)
	// Output:
	// title: true
	// desc: true
	// open: false
}

// 步骤条：current 为进行中的下标，之前的步骤显示对勾；StepsError 可把
// 某一步标为失败态。
func ExampleSteps() {
	step := 1
	view := func(c *ui.Context) {
		theme.Apply(c, theme.Light())
		widgets.Steps(c, &step, []string{"填写信息", "确认订单", "支付"})
	}
	tt := ui.NewTester(view, 480, 140)
	tt.Frame()
	for _, label := range []string{"填写信息", "确认订单", "支付"} {
		fmt.Println(label, tt.HasText(label))
	}
	fmt.Println("done mark:", tt.HasText("已完成"))
	// Output:
	// 填写信息 true
	// 确认订单 true
	// 支付 true
	// done mark: true
}

// 分页：total 为数据总条数（不是页数），页码窗口自动省略；点页码写回
// current 并触发 OnPageChange。
func ExamplePagination() {
	page, changed := 1, 0
	view := func(c *ui.Context) {
		theme.Apply(c, theme.Light())
		widgets.Pagination(c, &page, 42, widgets.OnPageChange(func(p int) { changed++ }))
	}
	tt := ui.NewTester(view, 480, 120)
	tt.Frame()
	fmt.Println("ellipsis:", tt.HasText("…"))
	_ = tt.Click("42")
	tt.Frame()
	fmt.Println("page:", page)
	fmt.Println("changed:", changed)
	// Output:
	// ellipsis: true
	// page: 42
	// changed: 1
}
