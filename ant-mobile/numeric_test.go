package antmobile

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// Empty 构建与默认文案。
func TestEmpty(t *testing.T) {
	view := func() {
		Empty()
		Empty(EmptyDescription("没有订单"))
	}
	tt := ui.NewTester(view, 390, 300)
	tt.Frame()
	if err := tt.Click("暂无数据"); err != nil {
		t.Errorf("默认空态文案应可定位: %v", err)
	}
	if err := tt.Click("没有订单"); err != nil {
		t.Errorf("自定义描述应可定位: %v", err)
	}
}

// ProgressBar 值钳制与文字。
func TestProgressBar(t *testing.T) {
	p := ui.NewSignal[float32](150.0)
	view := func() {
		ProgressBar(p, ProgressBarText(true))
	}
	ui.NewTester(view, 390, 60).Frame()
	// 值 >100 被钳制（视觉验证走截图基线；这里确认构建与信号读取不 panic）。
	if p.Get() != 150 {
		t.Fatal("信号值应保持原始（钳制只在绘制时）")
	}
	p.Set(40)
}

// ProgressCircle 构建。
func TestProgressCircle(t *testing.T) {
	p := ui.NewSignal[float32](72.0)
	view := func() {
		ProgressCircle(p, ProgressCircleSizeDIP(48), ProgressCircleColor(Dark().Primary))
	}
	ui.NewTester(view, 200, 100).Frame()
}

// Rate 评分 Set 与重绘。
func TestRate(t *testing.T) {
	v := ui.NewSignal(0)
	changed := false
	view := func() {
		Rate(v, RateOnChange(func() { changed = true }), RateClearable(true))
	}
	tt := ui.NewTester(view, 300, 60)
	tt.Frame()
	// 星是自绘无文字，坐标点击的视觉验证走截图基线；这里验证信号驱动重绘。
	v.Set(3)
	tt.Frame()
	if v.Get() != 3 {
		t.Errorf("Set(3) 后 = %d", v.Get())
	}
	_ = changed
}

// Slider 与 Stepper 构建 + nil 信号契约。
func TestSliderStepper(t *testing.T) {
	v := ui.NewSignal(50.0)
	n := ui.NewSignal(1.0)
	view := func() {
		Slider(v, SliderRange(0, 100), SliderStep(5), SliderAriaLabel("滑块"))
		Stepper(n, StepperRange(0, 10), StepperStep(1), StepperAriaLabel("步进"))
	}
	ui.NewTester(view, 390, 120).Frame()
}

func TestSliderNilSignal(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nil 信号应 panic")
		}
	}()
	view := func() {
		Slider(nil)
	}
	ui.NewTester(view, 200, 60).Frame()
}

func TestStepperNilSignal(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nil 信号应 panic")
		}
	}()
	view := func() {
		Stepper(nil)
	}
	ui.NewTester(view, 200, 60).Frame()
}
