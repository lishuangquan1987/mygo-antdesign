package ant_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func TestBreadcrumbAndTabs(t *testing.T) {
	// Breadcrumbs 语义：最后一项是当前页不可点。
	level := -1
	tab := ui.NewSignal(0)
	view := func() {
		ant.Apply(ant.Light())
		col := ui.Column().Style(s.Gap(8))
		col.Children(func() {
			ant.Breadcrumbs([]ant.BreadcrumbItem{ant.Breadcrumb("首页"), ant.Breadcrumb("列表"), ant.Breadcrumb("详情")},
				ant.BreadcrumbsOnClick(func(i int) { level = i }))
			ant.Tabs(tab, []ant.TabItem{ant.Tab("常规"), ant.Tab("外观"), ant.Tab("高级")})
		})
	}
	tt := ui.NewTester(view, 400, 160)
	tt.Frame()
	if err := tt.Click("列表"); err != nil {
		t.Fatalf("点击面包屑失败: %v", err)
	}
	tt.Frame()
	if level != 1 {
		t.Errorf("面包屑层级 = %d, want 1", level)
	}
	if err := tt.Click("外观"); err != nil {
		t.Fatalf("点击页签失败: %v", err)
	}
	tt.Frame()
	if tab.Peek() != 1 {
		t.Errorf("页签 = %d, want 1", tab.Peek())
	}
}

func TestDropdownMenu(t *testing.T) {
	selected := ""
	view := func() {
		ant.Apply(ant.Light())
		ant.Dropdown("操作", []ant.MenuItem{
			{Label: "编辑", OnSelect: func() { selected = "编辑" }},
			{Separator: true},
			{Label: "删除", Danger: true, OnSelect: func() { selected = "删除" }},
		}, ant.DropdownTrigger(ant.TriggerClick))
	}
	tt := ui.NewTester(view, 320, 200)
	tt.Frame()
	if err := tt.Click("操作"); err != nil {
		t.Fatalf("点击菜单按钮失败: %v", err)
	}
	tt.Frame()
	// 菜单是 PopoverBase 浮层里的真实元素，可按文字点击。
	if err := tt.Click("编辑"); err != nil {
		t.Fatalf("选择菜单项失败: %v", err)
	}
	tt.Frame()
	if selected != "编辑" {
		t.Errorf("选择 = %q, want 编辑", selected)
	}
}

// TestDropdownClickTriggerKeepsUserOnClick 点击触发模式下，调用方经
// DropdownButtonStyle 传入的 OnClick 不能覆盖内部的开合逻辑（曾导致菜单打不开）。
func TestDropdownClickTriggerKeepsUserOnClick(t *testing.T) {
	clicked := 0
	view := func() {
		ant.Apply(ant.Light())
		ant.Dropdown("操作", []ant.MenuItem{{Label: "编辑"}}, ant.DropdownTrigger(ant.TriggerClick),
			ant.DropdownButtonStyle(ant.OnClick(func() { clicked++ })))
	}
	tt := ui.NewTester(view, 320, 200)
	tt.Frame()
	if err := tt.Click("操作"); err != nil {
		t.Fatalf("点击菜单按钮失败: %v", err)
	}
	tt.Frame()
	if clicked != 1 {
		t.Errorf("调用方 OnClick 触发 %d 次, want 1", clicked)
	}
	if !tt.HasText("编辑") {
		t.Error("点击后菜单未打开")
	}
}

func TestPagination(t *testing.T) {
	page, changed := ui.NewSignal(1), 0
	view := func() {
		ant.Apply(ant.Light())
		ant.Pagination(page, 42, ant.PaginationOnChange(func(p int) { changed++; _ = p }))
	}
	tt := ui.NewTester(view, 480, 120)
	tt.Frame()
	// 总数 42 > 7，窗口为 1 2 3 4 ••• 42。
	if !tt.HasText("•••") {
		t.Error("省略号未渲染")
	}
	if err := tt.Click("42"); err != nil {
		t.Fatalf("点击尾页失败: %v", err)
	}
	tt.Frame()
	if page.Peek() != 42 {
		t.Errorf("页码 = %d, want 42", page.Peek())
	}
	if changed != 1 {
		t.Errorf("PaginationOnChange 触发 %d 次, want 1", changed)
	}
	// 跳到尾页后窗口翻转。
	if !tt.HasText("39") {
		t.Error("尾页窗口未渲染 39")
	}
}

func TestStepsStates(t *testing.T) {
	step := ui.NewSignal(1)
	view := func() {
		ant.Apply(ant.Light())
		ant.Steps(step, []ant.StepItem{ant.Step("填写信息"), ant.Step("确认订单"), ant.Step("支付")})
	}
	tt := ui.NewTester(view, 480, 140)
	tt.Frame()
	for _, want := range []string{"填写信息", "确认订单", "支付"} {
		if !tt.HasText(want) {
			t.Errorf("步骤 %q 未渲染", want)
		}
	}
	if !tt.HasText("已完成") {
		t.Error("完成步骤的对勾未渲染")
	}
}

func TestNavFollowsThemeAndDensity(t *testing.T) {
	for _, tk := range []*ant.AntToken{
		ant.Light(),
		ant.Dark(),
		ant.Light(ant.WithDensity(ant.Compact)),
		ant.Dark(ant.WithDensity(ant.Compact), ant.WithPrimary(s.Hex("#7c3aed"))),
	} {
		token := tk
		level := 0
		_ = level
		tab := ui.NewSignal(0)
		page := ui.NewSignal(5)
		step := ui.NewSignal(1)
		view := func() {
			ant.Apply(token)
			col := ui.Column().Style(s.Gap(8), s.Width(s.Fill))
			col.Children(func() {
				ant.Breadcrumbs([]ant.BreadcrumbItem{ant.Breadcrumb("首页"), ant.Breadcrumb("设置")}, ant.BreadcrumbsOnClick(func(i int) { level = i }))
				ant.Tabs(tab, []ant.TabItem{ant.Tab("一"), ant.Tab("二")})
				ant.Pagination(page, 42)
				ant.Steps(step, []ant.StepItem{ant.Step("甲"), ant.Step("乙"), ant.Step("丙")})
				ant.Dropdown("菜单", []ant.MenuItem{{Label: "项"}})
			})
		}
		tt := ui.NewTester(view, 480, 320)
		tt.Frame()
		if tt.FrameRequested() {
			t.Errorf("密度 %v 下导航控件持续请求帧", token.Density)
		}
	}
}

func TestPaginationQuickJumper(t *testing.T) {
	page, changed := ui.NewSignal(1), 0
	view := func() {
		ant.Apply(ant.Light())
		ant.Pagination(page, 42,
			ant.PaginationOnChange(func(p int) { changed++; _ = p }),
			ant.PaginationQuickJumper())
	}
	tt := ui.NewTester(view, 640, 120)
	tt.Frame()
	// 点击快跳输入框（分页器行尾的窄输入框），键入页码并回车。
	rect, ok := tt.Find("跳转到页")
	if !ok {
		t.Fatal("未找到快跳输入框")
	}
	tt.ClickAt(rect.Center())
	tt.Type("3")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if page.Peek() != 3 {
		t.Errorf("页码 = %d, want 3", page.Peek())
	}
	if changed != 1 {
		t.Errorf("PaginationOnChange 触发 %d 次, want 1", changed)
	}
}
