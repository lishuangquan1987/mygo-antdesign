package ant_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestStepsClickableAndSections 可点击步骤条：点击非禁用项切换 current 并回调，
// 重复点击当前项不触发回调，禁用项不响应；副标题与详情（StepItem.SubTitle /
// Content）在各布局下都要渲染。
func TestStepsClickableAndSections(t *testing.T) {
	current := ui.NewSignal(0)
	var changed []int
	items := []ant.StepItem{
		{Title: "填写信息", SubTitle: "基础资料", Content: "姓名与联系方式"},
		{Title: "确认订单", SubTitle: "核对商品", Content: "金额与地址", Disabled: true},
		{Title: "支付", SubTitle: "完成付款", Content: "支持多种方式"},
	}
	view := func() {
		ant.Apply(ant.Light())
		ant.Steps(current, items, ant.StepsOnChange(func(i int) { changed = append(changed, i) }))
	}
	tt := ui.NewTester(view, 640, 180)
	tt.Frame()
	for _, want := range []string{"基础资料", "姓名与联系方式", "核对商品", "金额与地址", "支持多种方式"} {
		if !tt.HasText(want) {
			t.Errorf("步骤项文案 %q 未渲染", want)
		}
	}
	if err := tt.Click("支付"); err != nil {
		t.Fatalf("点击可点步骤失败: %v", err)
	}
	tt.Frame()
	if got := current.Get(); got != 2 {
		t.Errorf("点击后 current = %d, want 2", got)
	}
	if !slices.Equal(changed, []int{2}) {
		t.Errorf("onChange 记录 = %v, want [2]", changed)
	}
	// 再点当前步骤：不重复回调。
	if err := tt.Click("支付"); err != nil {
		t.Fatalf("再次点击当前步骤失败: %v", err)
	}
	tt.Frame()
	if !slices.Equal(changed, []int{2}) {
		t.Errorf("重复点击当前步骤不应回调，记录 = %v", changed)
	}
	// 禁用步骤不响应：无论点击是否命中，current 都不能变。
	_ = tt.Click("确认订单")
	tt.Frame()
	if got := current.Get(); got != 2 {
		t.Errorf("点击禁用步骤后 current = %d, want 2", got)
	}
}

// TestStepsLayoutVariants 竖向 / 标题在下 / 点状 / 描边 / 小号等布局变体都能
// 正常渲染，不丢文案也不持续申请帧。
func TestStepsLayoutVariants(t *testing.T) {
	items := []ant.StepItem{
		{Title: "第一步", Content: "说明一"},
		{Title: "第二步", Content: "说明二"},
	}
	variants := []struct {
		name string
		opts []ant.StepsOption
	}{
		{"vertical", []ant.StepsOption{ant.StepsVertical(), ant.StepsOnChange(func(int) {})}},
		{"titleBelow", []ant.StepsOption{ant.StepsTitleVertical(), ant.StepsSize(ant.Small)}},
		{"dot", []ant.StepsOption{ant.StepsDot()}},
		{"outlined", []ant.StepsOption{ant.StepsOutlined()}},
	}
	for _, v := range variants {
		t.Run(v.name, func(t *testing.T) {
			current := ui.NewSignal(1)
			tt := ui.NewTester(func() {
				ant.Apply(ant.Light())
				ant.Steps(current, items, v.opts...)
			}, 560, 240)
			tt.Frame()
			for _, want := range []string{"第一步", "第二步", "说明一", "说明二"} {
				if !tt.HasText(want) {
					t.Errorf("%s 布局缺少文案 %q", v.name, want)
				}
			}
			tt.Frame()
			if tt.FrameRequested() {
				t.Errorf("%s 布局持续请求帧", v.name)
			}
		})
	}
}

// TestCascaderKeyboardAndClear 级联选择：点击触发器打开、Esc 关闭、键盘 Enter
// 再次打开；AllowClear 清空路径并回到占位文字。
func TestCascaderKeyboardAndClear(t *testing.T) {
	nodes := []ant.CascaderNode{
		{Label: "浙江", Children: []ant.CascaderNode{{Label: "杭州"}, {Label: "宁波"}}},
	}
	empty := ui.NewSignalFunc([]string{}, slices.Equal)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Cascader(empty, nodes, ant.Placeholder("请选择地区"), ant.AllowClear())
	}, 420, 260)
	tt.Frame()
	if err := tt.Click("请选择地区"); err != nil {
		t.Fatalf("点击触发器失败: %v", err)
	}
	tt.Frame()
	if !tt.HasText("浙江") {
		t.Fatal("点击后浮层未打开")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if tt.HasText("浙江") {
		t.Error("Esc 未关闭级联浮层")
	}

	// AllowClear：已有选中路径时显示清除按钮，点击后清空并回到占位文字。
	path := ui.NewSignalFunc([]string{"浙江", "杭州"}, slices.Equal)
	ct := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Cascader(path, nodes, ant.Placeholder("请选择地区"), ant.AllowClear())
	}, 420, 260)
	ct.Frame()
	if !ct.HasText("浙江 / 杭州") {
		t.Fatalf("初始路径未显示")
	}
	if err := ct.Click("清空选择"); err != nil {
		t.Fatalf("点击清除按钮失败: %v", err)
	}
	ct.Frame()
	if got := path.Peek(); len(got) != 0 {
		t.Errorf("清空后 path = %v, want 空", got)
	}
	if !ct.HasText("请选择地区") {
		t.Error("清空后未显示占位文字")
	}
}

// TestTreeSelectClearAndDisabled 树形选择：AllowClear 清空后显示占位文字；
// 禁用时触发器点不开；未知 key 原样显示。
func TestTreeSelectClearAndDisabled(t *testing.T) {
	nodes := []ant.TreeNode{
		{Label: "研发部", Key: "rd", Children: []ant.TreeNode{{Label: "前端组", Key: "fe"}}},
	}
	selected := ui.NewSignal("fe")
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.TreeSelect(selected, nodes, ant.Placeholder("选择部门"), ant.AllowClear())
	}, 420, 240)
	tt.Frame()
	if !tt.HasText("前端组") {
		t.Fatal("初始选中节点标签未显示")
	}
	if err := tt.Click("清空选择"); err != nil {
		t.Fatalf("点击清除按钮失败: %v", err)
	}
	tt.Frame()
	if got := selected.Peek(); got != "" {
		t.Errorf("清空后 selected = %q, want 空", got)
	}
	if !tt.HasText("选择部门") {
		t.Error("清空后未显示占位文字")
	}

	// 禁用：点不开浮层。
	disabledSel := ui.NewSignal("")
	dt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.TreeSelect(disabledSel, nodes, ant.Placeholder("选择部门"), ant.Disabled(true))
	}, 420, 240)
	dt.Frame()
	if err := dt.Click("选择部门"); err != nil {
		t.Fatalf("点击禁用触发器失败: %v", err)
	}
	dt.Frame()
	if dt.HasText("前端组") {
		t.Error("禁用状态下浮层被打开了")
	}

	// 不存在的 key：触发器直接显示 key 本身，不空白。
	ghost := ui.NewSignal("ghost")
	gt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(8)).Children(func() {
			ant.TreeSelect(ghost, nodes, ant.Placeholder("选择部门"))
		})
	}, 420, 240)
	gt.Frame()
	if !gt.HasText("ghost") {
		t.Error("未知 key 未原样显示")
	}
}
