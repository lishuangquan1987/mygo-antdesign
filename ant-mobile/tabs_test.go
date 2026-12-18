package antmobile

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// Tabs 受控选中、禁用项拦截。
func TestTabsSelect(t *testing.T) {
	cur := ui.NewSignal(0)
	changed := -1
	view := func() {
		Tabs(cur, []string{"首页", "订单", "我的"},
			TabsDisabled([]bool{false, false, true}),
			TabsOnChange(func(i int) { changed = i }))
	}
	tt := ui.NewTester(view, 390, 120)
	tt.Frame()
	if err := tt.Click("订单"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	if cur.Get() != 1 {
		t.Errorf("selected = %d, want 1", cur.Get())
	}
	if changed != 1 {
		t.Errorf("onChange = %d, want 1", changed)
	}
}

// Tabs nil 信号 panic。
func TestTabsNilSignal(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nil 信号应 panic")
		}
	}()
	view := func() {
		Tabs(nil, nil)
	}
	ui.NewTester(view, 200, 60).Frame()
}

// CapsuleTabs 受控选中。
func TestCapsuleTabs(t *testing.T) {
	cur := ui.NewSignal(0)
	view := func() {
		CapsuleTabs(cur, []string{"选项一", "选项二"}, CapsuleTabsOnChange(func(i int) {}))
	}
	tt := ui.NewTester(view, 390, 80)
	tt.Frame()
	if err := tt.Click("选项二"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	if cur.Get() != 1 {
		t.Errorf("selected = %d, want 1", cur.Get())
	}
}
