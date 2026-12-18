package antmobile

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// Collapse 展开收起。
func TestCollapseToggle(t *testing.T) {
	active := ui.NewSignal(-1)
	changed := -1
	view := func() {
		Collapse(active, []CollapseItem{
			{Title: "第一项", Content: func() { ui.Text("内容一") }},
			{Title: "第二项", Content: func() { ui.Text("内容二") }},
			{Title: "禁用项", Disabled: true},
		}, CollapseOnChange(func(i int) { changed = i }))
	}
	tt := ui.NewTester(view, 390, 300)
	tt.Frame()
	if err := tt.Click("第一项"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	if active.Get() != 0 {
		t.Errorf("active = %d, want 0", active.Get())
	}
	if changed != 0 {
		t.Errorf("onChange = %d, want 0", changed)
	}
	// 再点收起。
	if err := tt.Click("第一项"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	if active.Get() != -1 {
		t.Errorf("再点应收起: %d", active.Get())
	}
}

// Collapse nil 信号 panic。
func TestCollapseNilSignal(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nil 信号应 panic")
		}
	}()
	view := func() {
		Collapse(nil, nil)
	}
	ui.NewTester(view, 200, 60).Frame()
}

// Steps 水平与纵向构建。
func TestSteps(t *testing.T) {
	cur := ui.NewSignal(1)
	view := func() {
		Steps(cur, []Step{
			{Title: "填写信息"},
			{Title: "确认订单", Description: "请核对"},
			{Title: "完成"},
		})
		Steps(cur, []Step{{Title: "甲"}, {Title: "乙"}}, StepsVertical(true))
		Steps(cur, []Step{{Title: "错误步", Status: "error"}, {Title: "乙"}})
	}
	ui.NewTester(view, 390, 200).Frame()
}

func TestStepsNilSignal(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nil 信号应 panic")
		}
	}()
	view := func() {
		Steps(nil, nil)
	}
	ui.NewTester(view, 200, 60).Frame()
}

// Skeleton 变体构建。
func TestSkeleton(t *testing.T) {
	view := func() {
		Skeleton()
		Skeleton(SkeletonRows(2), SkeletonTitle(false), SkeletonAvatar(true))
	}
	ui.NewTester(view, 390, 200).Frame()
}
