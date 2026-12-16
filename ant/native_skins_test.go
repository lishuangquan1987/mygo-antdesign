package ant_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestNativeSkins 验证无 antd 对应物、直接换肤的入口都能渲染。
func TestNativeSkins(t *testing.T) {
	level := 1
	_ = level
	rating := ui.NewSignal(3)
	progress := 42.0
	low, high := ui.NewSignal(20.0), ui.NewSignal(80.0)
	number := ui.NewSignal(12.0)
	name := "李"
	query := ui.NewSignal("")
	findOpen := ui.NewSignal(false)
	findCurrent := ui.NewSignal(0)

	view := func() {
		c := ui.Current()
		ant.Apply(ant.Light())
		t := c.Theme()
		ui.Column().Style(s.Padding(t.Space(8)), s.Gap(t.Space(3))).Children(func() {
			ant.Breadcrumbs([]ant.BreadcrumbItem{ant.Breadcrumb("首页"), ant.Breadcrumb("列表"), ant.Breadcrumb("详情")},
				ant.BreadcrumbsOnClick(func(i int) { level = i }))
			ant.Avatar(name)
			ant.NumberInput(number)
			ant.Progress(progress)
			ant.RangeSlider(low, high)
			ant.Rating(rating)
			ant.Spinner()
			ant.RichText(ui.Span{Text: "富文本"}, ui.Span{Text: "片段", Style: s.FontWeight(600)})
			ant.Button("保存", ant.Primary())
			ant.Toolbar(func() {
				ant.Button("加粗")
				ant.Button("斜体")
			})
			ant.FindBar(findOpen, query, ant.FindBarMatches(0), ant.FindBarCurrent(findCurrent))
		})
	}
	tt := ui.NewTester(view, 640, 520)
	tt.Frame()
	for _, want := range []string{"首页", "保存", "富文本"} {
		if !tt.HasText(want) {
			t.Errorf("缺少文本 %q", want)
		}
	}
}

// TestMygoNamedGridView 验证网格视图入口可渲染惰性项。
func TestMygoNamedGridView(t *testing.T) {
	// v2：GridView 改为数据驱动（items、键函数、条目内容回调），不再接收 ui.GridState。
	items := make([]int, 8)
	for i := range items {
		items[i] = i
	}
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(560)).Children(func() {
			ant.GridView(items, func(i int) int { return i }, func(i int) {
				ui.Textf("项目 %d", i)
			}, ant.GridViewMinWidthDIP(120), ant.GridViewHeightDIP(80))
		})
	}
	tt := ui.NewTester(view, 600, 320)
	tt.Frame()
	if !tt.HasText("项目 0") {
		t.Error("网格视图未渲染首项")
	}
}

// TestMygoNamedCheckboxGroup 验证复选组入口渲染标签。
func TestMygoNamedCheckboxGroup(t *testing.T) {
	mail, chat := ui.NewSignal(false), ui.NewSignal(false)
	view := func() {
		ant.Apply(ant.Light())
		ant.CheckboxGroup("通知", func() {
			ant.Checkbox(mail, "邮件")
			ant.Checkbox(chat, "聊天")
		})
	}
	tt := ui.NewTester(view, 360, 200)
	tt.Frame()
	if !tt.HasText("通知") || !tt.HasText("邮件") {
		t.Error("复选组未渲染标签或子项")
	}
}
