package antmobile

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestStepperModifiedKeysDoNotStep 覆盖审查发现的问题：带 Shift/Ctrl/Alt 的
// Home/End/↑/↓ 属于文本编辑快捷键，不能被 Stepper 当作步进 / 跳边界。
func TestStepperModifiedKeysDoNotStep(t *testing.T) {
	v := ui.NewSignal(3.0)
	tt := ui.NewTester(func() {
		Stepper(v, StepperRange(0, 10), StepperStep(1), StepperAriaLabel("数量"))
	}, 300, 200)
	tt.Frame()
	tt.Frame()
	if err := tt.Focus("数量"); err != nil {
		t.Fatalf("聚焦 Stepper 失败: %v", err)
	}
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if v.Get() != 4 {
		t.Fatalf("裸 Up 步进后 = %v，期望 4", v.Get())
	}
	for _, tc := range []struct {
		mods ui.Modifiers
		key  ui.Key
	}{
		{ui.Shift, ui.KeyHome},
		{ui.Ctrl, ui.KeyEnd},
		{ui.Alt, ui.KeyDown},
		{ui.Shift, ui.KeyUp},
	} {
		tt.Key(tc.mods, tc.key)
		tt.Frame()
		if v.Get() != 4 {
			t.Fatalf("修饰键 %v + %v 不应步进 / 跳边界，值变成了 %v", tc.mods, tc.key, v.Get())
		}
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if v.Get() != 10 {
		t.Fatalf("裸 End 应跳到上限 10，得到 %v", v.Get())
	}
}
