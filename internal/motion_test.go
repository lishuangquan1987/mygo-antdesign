package internal

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestMotionTimingTokens 固定内部动效 token 的时长、延迟与曲线归属，防止把
// Switch 根轨道（CSS 默认 ease）错配成 ease-in-out 或把 Input 的 CSS ease
// 错换为 motionEaseInOut；控件测试另有像素补间断言。
func TestMotionTimingTokens(t *testing.T) {
	cases := []struct {
		name string
		got  ui.Animation
		want ui.Animation
	}{
		{"MotionFast", MotionFast(), ui.Animation{Duration: 100 * time.Millisecond, Ease: EaseAntdInOut}},
		{"MotionMid", MotionMid(), ui.Animation{Duration: 200 * time.Millisecond, Ease: EaseAntdInOut}},
		{"MotionSlow", MotionSlow(), ui.Animation{Duration: 300 * time.Millisecond, Ease: EaseAntdInOut}},
		{"MotionInput", MotionInput(), ui.Animation{Duration: 200 * time.Millisecond, Ease: EaseCSS}},
		{"MotionTextArea", MotionTextArea(), ui.Animation{Duration: 300 * time.Millisecond, Ease: EaseCSS}},
		{"MotionSelectTrigger", MotionSelectTrigger(), ui.Animation{Duration: 300 * time.Millisecond, Ease: EaseCSS}},
		{"MotionCheckbox", MotionCheckbox(), ui.Animation{Duration: 300 * time.Millisecond, Ease: EaseCSS}},
		{"MotionRadioRing", MotionRadioRing(), ui.Animation{Duration: 200 * time.Millisecond, Ease: EaseCSS}},
		{"MotionSwitch", MotionSwitch(), ui.Animation{Duration: 200 * time.Millisecond, Ease: EaseCSS}},
		{"MotionSwitchHandle", MotionSwitchHandle(), ui.Animation{Duration: 200 * time.Millisecond, Ease: EaseInOutCSS}},
		{"MotionSegmentedItem", MotionSegmentedItem(), ui.Animation{Duration: 200 * time.Millisecond, Ease: EaseCSS}},
		{"MotionSegmentedThumb", MotionSegmentedThumb(), ui.Animation{Duration: 300 * time.Millisecond, Ease: EaseAntdInOut}},
		{"MotionRadioButton", MotionRadioButton(), ui.Animation{Duration: 200 * time.Millisecond, Ease: EaseCSS}},
		{"MotionCheckboxCheck", MotionCheckboxCheck(), ui.Animation{Duration: 200 * time.Millisecond, Ease: EaseOutBack, Delay: 100 * time.Millisecond}},
		{"MotionCheckboxCheckExit", MotionCheckboxCheckExit(), ui.Animation{Duration: 100 * time.Millisecond, Ease: EaseInBack}},
		{"MotionCheckboxMixed", MotionCheckboxMixed(), ui.Animation{Duration: 100 * time.Millisecond, Ease: EaseInBack}},
		{"MotionCheckboxMarkFade", MotionCheckboxMarkFade(), ui.Animation{Duration: 100 * time.Millisecond, Ease: EaseCSS}},
		{"MotionRadioDot", MotionRadioDot(), ui.Animation{Duration: 300 * time.Millisecond, Ease: EaseInOutCirc}},
		{"MotionZoomIn", MotionZoomIn(), ui.Animation{Duration: 200 * time.Millisecond, Ease: EaseOutCirc}},
		{"MotionZoomFastIn", MotionZoomFastIn(), ui.Animation{Duration: 100 * time.Millisecond, Ease: EaseOutCirc}},
		{"MotionSlideIn", MotionSlideIn(), ui.Animation{Duration: 200 * time.Millisecond, Ease: EaseOutQuint}},
		{"MotionCollapse", MotionCollapse(), ui.Animation{Duration: 300 * time.Millisecond, Ease: EaseCSS}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got.Duration != tc.want.Duration {
				t.Errorf("duration = %v，want %v", tc.got.Duration, tc.want.Duration)
			}
			if tc.got.Delay != tc.want.Delay || tc.got.Spring != tc.want.Spring {
				t.Errorf("delay/spring = %v/%+v，want %v/%+v", tc.got.Delay, tc.got.Spring, tc.want.Delay, tc.want.Spring)
			}
			for _, x := range []float32{0.25, 0.4, 0.75} {
				if got, want := tc.got.Ease(x), tc.want.Ease(x); got != want {
					t.Errorf("ease(%v) = %v，want %v", x, got, want)
				}
			}
		})
	}
}
