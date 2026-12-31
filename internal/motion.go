package internal

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// cubicBezier 返回 CSS cubic-bezier(x1,y1,x2,y2) 缓动函数（输入输出 0..1）。
func cubicBezier(x1, y1, x2, y2 float64) func(float32) float32 {
	solveX := func(t float64) float64 {
		lo, hi := 0.0, 1.0
		s := t
		for i := 0; i < 8; i++ {
			u := 1 - s
			x := 3*u*u*s*x1 + 3*u*s*s*x2 + s*s*s
			dx := 3*u*u*x1 + 6*u*s*(x2-x1) + 3*s*s*(1-x2)
			if math.Abs(x-t) < 1e-6 {
				return s
			}
			if dx > 1e-6 {
				ns := s - (x-t)/dx
				if ns >= 0 && ns <= 1 {
					s = ns
					continue
				}
			}
			if x < t {
				lo = s
			} else {
				hi = s
			}
			s = (lo + hi) / 2
		}
		return s
	}
	return func(t float32) float32 {
		if t <= 0 {
			return 0
		}
		if t >= 1 {
			return 1
		}
		s := solveX(float64(t))
		u := 1 - s
		y := 3*u*u*s*y1 + 3*u*s*s*y2 + s*s*s
		return float32(y)
	}
}

// antd 6.7.2 动效时长 / 曲线（theme/themes/seed.js + genCommonMapToken）：
// motionDurationFast 0.1s / Mid 0.2s / Slow 0.3s；motionEaseInOut =
// cubic-bezier(0.645,0.045,0.355,1)、EaseOut = cubic-bezier(0.215,0.61,0.355,1)、
// EaseOutBack = cubic-bezier(0.12,0.4,0.29,1.46)、EaseOutQuint = cubic-bezier(0.23,1,0.32,1)、
// EaseInQuint = cubic-bezier(0.755,0.05,0.855,0.06)、
// EaseOutCirc = cubic-bezier(0.08,0.82,0.17,1)、
// EaseInBack = cubic-bezier(0.71,-0.46,0.88,0.6)、
// EaseInOutCirc = cubic-bezier(0.78,0.14,0.15,0.86)；CSS 默认 ease、ease-in-out 与 ease-out 也登记。
var (
	EaseCSS       = cubicBezier(0.25, 0.1, 0.25, 1)     // CSS "ease"
	EaseInOutCSS  = cubicBezier(0.42, 0, 0.58, 1)       // CSS "ease-in-out"
	EaseOutCSS    = cubicBezier(0, 0, 0.58, 1)          // CSS "ease-out"
	EaseAntdInOut = cubicBezier(0.645, 0.045, 0.355, 1) // antd motionEaseInOut
	EaseAntdOut   = cubicBezier(0.215, 0.61, 0.355, 1)  // antd motionEaseOut
	EaseOutCirc   = cubicBezier(0.08, 0.82, 0.17, 1)    // antd motionEaseOutCirc
	EaseInBack    = cubicBezier(0.71, -0.46, 0.88, 0.6) // antd motionEaseInBack
	EaseInQuint   = cubicBezier(0.755, 0.05, 0.855, 0.06)
	EaseOutBack   = cubicBezier(0.12, 0.4, 0.29, 1.46)
	EaseOutQuint  = cubicBezier(0.23, 1, 0.32, 1)
	EaseInOutCirc = cubicBezier(0.78, 0.14, 0.15, 0.86)
)

// MotionFast / Mid / Slow 返回 antd 6 的 100 / 200 / 300ms 渐入缓出动画。
func MotionFast() ui.Animation {
	return ui.Animation{Duration: 100 * time.Millisecond, Ease: EaseAntdInOut}
}
func MotionMid() ui.Animation {
	return ui.Animation{Duration: 200 * time.Millisecond, Ease: EaseAntdInOut}
}
func MotionSlow() ui.Animation {
	return ui.Animation{Duration: 300 * time.Millisecond, Ease: EaseAntdInOut}
}

// MotionInput 是 antd 6 Input / InputNumber 的 `transition: all .2s`（CSS
// ease）颜色/阴影规则；MotionTextArea 是 textarea 的 300ms 同类规则。
// 两组都用独立的函数表达，控件侧不重复写裸时长。
func MotionInput() ui.Animation {
	return ui.Animation{Duration: MotionMid().Duration, Ease: EaseCSS}
}
func MotionTextArea() ui.Animation {
	return ui.Animation{Duration: MotionSlow().Duration, Ease: EaseCSS}
}

// MotionSelectTrigger 是 antd 6.7.2 Select 触发器根 `.ant-select` 的
// `transition: all 300ms`（未写 timing-function → CSS 默认 ease）：
// hover / focus 的描边、焦点阴影与背景色按该时长补间。
func MotionSelectTrigger() ui.Animation {
	return ui.Animation{Duration: MotionSlow().Duration, Ease: EaseCSS}
}

// MotionCheckbox / MotionRadioRing / MotionSwitch 是选择类控件的 antd 6.7.2
// 状态色过渡：Checkbox 方块 300ms CSS ease，Radio 外环 200ms CSS ease，
// Switch 根轨道 transition: all 200ms（未写 timing-function → CSS 默认 ease）。
func MotionCheckbox() ui.Animation {
	return ui.Animation{Duration: MotionSlow().Duration, Ease: EaseCSS}
}
func MotionRadioRing() ui.Animation {
	return ui.Animation{Duration: MotionMid().Duration, Ease: EaseCSS}
}
func MotionSwitch() ui.Animation {
	return ui.Animation{Duration: MotionMid().Duration, Ease: EaseCSS}
}

// MotionSwitchHandle 是 antd 6.7.2 Switch handle（及 ::before）的
// `transition: all 200ms ease-in-out` 位移/阴影几何过渡。
func MotionSwitchHandle() ui.Animation {
	return ui.Animation{Duration: MotionMid().Duration, Ease: EaseInOutCSS}
}

// MotionSegmentedItem 是 antd 6.7.2 Segmented item 的状态色过渡：
// `.ant-segmented-item` 的 color 与 `::after` 的 opacity/background-color
// 都是 200ms（未写 timing-function → CSS 默认 ease）。
func MotionSegmentedItem() ui.Animation {
	return ui.Animation{Duration: MotionMid().Duration, Ease: EaseCSS}
}

// MotionSegmentedThumb 是 antd 6.7.2 Segmented 选中 thumb 的位移/宽度
// 过渡：`transform / width 300ms motionEaseInOut`。
func MotionSegmentedThumb() ui.Animation {
	return ui.Animation{Duration: MotionSlow().Duration, Ease: EaseAntdInOut}
}

// MotionRadioButton 是 antd 6.7.2 Radio.Button wrapper 的状态色过渡：
// `transition: color, background-color, box-shadow 200ms`（未写
// timing-function → CSS 默认 ease）。Toggle / ToggleGroup 均映射该按钮。
func MotionRadioButton() ui.Animation {
	return ui.Animation{Duration: MotionMid().Duration, Ease: EaseCSS}
}

// MotionCheckboxCheck / MotionCheckboxCheckExit 是 antd 6.7.2 Checkbox 勾的
// 入场（200ms EaseOutBack，延迟 100ms）与退场（100ms EaseInBack）；
// MotionCheckboxMixed 是半选中心点（100ms EaseInBack）。
// MotionRadioDot 是 Radio 内点（300ms EaseInOutCirc）。
func MotionCheckboxCheck() ui.Animation {
	return ui.Animation{Duration: MotionMid().Duration, Ease: EaseOutBack, Delay: MotionFast().Duration}
}
func MotionCheckboxCheckExit() ui.Animation {
	return ui.Animation{Duration: MotionFast().Duration, Ease: EaseInBack}
}
func MotionCheckboxMixed() ui.Animation {
	return ui.Animation{Duration: MotionFast().Duration, Ease: EaseInBack}
}

// MotionCheckboxMarkFade 是 antd checkbox ::after 基础规则里单独声明的
// `opacity 100ms`（未写 timing-function → CSS 默认 ease）；checked 进入时
// 由 200ms EaseOutBack 延迟 100ms 的 all 规则覆盖。
func MotionCheckboxMarkFade() ui.Animation {
	return ui.Animation{Duration: MotionFast().Duration, Ease: EaseCSS}
}
func MotionRadioDot() ui.Animation {
	return ui.Animation{Duration: MotionSlow().Duration, Ease: EaseInOutCirc}
}

// MotionZoomIn / MotionZoomFastIn / MotionSlideIn 是 antd 浮层 motion 的入场
// 曲线（style/motion/{zoom,slide}.js）。v1 的 ui.ElementTransition 用
// ExitEase 填退场曲线（zoom → EaseInOutCirc，slide → EaseInQuint）。
func MotionZoomIn() ui.Animation {
	return ui.Animation{Duration: 200 * time.Millisecond, Ease: EaseOutCirc}
}
func MotionZoomFastIn() ui.Animation {
	return ui.Animation{Duration: 100 * time.Millisecond, Ease: EaseOutCirc}
}
func MotionSlideIn() ui.Animation {
	return ui.Animation{Duration: 200 * time.Millisecond, Ease: EaseOutQuint}
}

// MotionCollapse 是 antd Collapse 头部与展开箭头的 300ms 过渡（默认 CSS
// ease）：header 的 all 300ms 与箭头 transform 300ms。
func MotionCollapse() ui.Animation {
	return ui.Animation{Duration: 300 * time.Millisecond, Ease: EaseCSS}
}
