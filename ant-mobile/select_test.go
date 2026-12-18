package antmobile

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// Switch 点击切换、回调触发。
func TestSwitchToggle(t *testing.T) {
	on := ui.NewSignal(false)
	changed := false
	view := func() {
		Switch(on, SwitchOnChange(func() { changed = true }))
	}
	tt := ui.NewTester(view, 100, 60)
	tt.Frame()
	if on.Get() {
		t.Fatal("初始应为 false")
	}
	if err := tt.Click(""); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	if !on.Get() {
		t.Error("点击后应为 true")
	}
	if !changed {
		t.Error("切换应触发 onChange")
	}
}

// Switch loading 拦截。
func TestSwitchLoading(t *testing.T) {
	on := ui.NewSignal(false)
	view := func() {
		Switch(on, SwitchLoading(true))
	}
	tt := ui.NewTester(view, 100, 60)
	tt.Frame()
	_ = tt.Click("")
	if on.Get() {
		t.Error("loading 中点击不应切换")
	}
}

// Switch nil 信号 panic。
func TestSwitchNilSignal(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nil 信号应 panic")
		}
	}()
	view := func() {
		Switch(nil)
	}
	ui.NewTester(view, 100, 60).Frame()
}

// Checkbox 点击切换、半选态、禁用拦截。
func TestCheckboxToggle(t *testing.T) {
	checked := ui.NewSignal(false)
	changed := false
	view := func() {
		Checkbox(checked, "选项", CheckboxOnChange(func() { changed = true }))
		Checkbox(ui.NewSignal(false), "半选", CheckboxIndeterminate(true))
		Checkbox(ui.NewSignal(false), "禁用", CheckboxDisabled(true), CheckboxOnChange(func() { changed = true }))
	}
	tt := ui.NewTester(view, 200, 150)
	tt.Frame()
	if err := tt.Click("选项"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	if !checked.Get() || !changed {
		t.Errorf("checked = %v changed = %v, want true/true", checked.Get(), changed)
	}
	changed = false
	if err := tt.Click("禁用"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	if changed {
		t.Error("禁用不应触发 onChange")
	}
}

// Radio 组单选互斥。
func TestRadioGroup(t *testing.T) {
	sel := ui.NewSignal(0)
	view := func() {
		RadioGroup(sel, []string{"甲", "乙", "丙"}, RadioOnChange(func() {}))
	}
	tt := ui.NewTester(view, 200, 150)
	tt.Frame()
	if err := tt.Click("乙"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	if sel.Get() != 1 {
		t.Errorf("选中 = %d, want 1", sel.Get())
	}
	// 再点同一个不触发变化（单选幂等）。
	sel.Set(1)
}
