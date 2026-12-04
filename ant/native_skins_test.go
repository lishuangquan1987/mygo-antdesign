package ant_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestNativeSkins 验证无 antd 对应物、直接换肤的入口都能渲染。
func TestNativeSkins(t *testing.T) {
	level := 1
	_ = level
	rating := 3
	progress := 42.0
	low, high := 20.0, 80.0
	number := 12.0
	name := "李"
	query := ""
	findOpen := false

	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		t := c.Theme()
		ui.Column(c).Padding(t.Space(8)).Gap(t.Space(3)).Children(func() {
			ant.Breadcrumbs(c, []ant.BreadcrumbItem{ant.BreadcrumbCrumb("首页"), ant.BreadcrumbCrumb("列表"), ant.BreadcrumbCrumb("详情")},
				ant.BreadcrumbsOnClick(func(i int) { level = i }))
			ant.Avatar(c, name)
			ant.NumberInput(c, &number)
			ant.Progress(c, progress)
			ant.RangeSlider(c, &low, &high)
			ant.Rating(c, &rating, 5)
			ant.Spinner(c)
			ant.RichText(c, ui.Span{Text: "富文本"}, ui.Span{Text: "片段", Weight: 600})
			ant.Button(c, "保存", ant.Primary())
			ant.Toolbar(c, func() {
				ant.Button(c, "加粗")
				ant.Button(c, "斜体")
			})
			ant.FindBar(c, &findOpen, &query, ant.FindBarMatches(0), ant.FindBarCurrent(new(int)))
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
	var st ui.GridState
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(24).Width(560).Children(func() {
			ant.GridView(c, &st, 8, func(i int) {
				ui.Textf(c, "项目 %d", i)
			}, ant.GridViewMinWidth(120), ant.GridViewHeight(80))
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
	var mail, chat bool
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.CheckboxGroup(c, "通知", func() {
			ant.Checkbox(c, &mail, "邮件")
			ant.Checkbox(c, &chat, "聊天")
		})
	}
	tt := ui.NewTester(view, 360, 200)
	tt.Frame()
	if !tt.HasText("通知") || !tt.HasText("邮件") {
		t.Error("复选组未渲染标签或子项")
	}
}
