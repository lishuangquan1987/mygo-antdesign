package ant_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

func uiuxSwitchInnerTester(on, disabled *bool, opts ...ant.ControlOption) *ui.Tester {
	return ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(24).Children(func() {
			all := []ant.ControlOption{
				ant.AriaLabel("轨道文字"),
				ant.SwitchCheckedChildren("开"),
				ant.SwitchUncheckedChildren("关"),
				ant.Disabled(*disabled),
			}
			all = append(all, opts...)
			ant.Switch(c, on, all...)
		})
	}, 320, 140)
}

func uiuxSwitchInnerSettle(tt *ui.Tester) {
	for i := 0; i < 3; i++ {
		tt.Frame()
	}
	tt.Move(2, 2)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
}

func uiuxSwitchInnerTrack(t *testing.T, tt *ui.Tester) ui.Rect {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleSwitch, "轨道文字")
	if !ok {
		t.Fatal("找不到带轨道文字的 Switch")
	}
	return info.Bounds
}

func uiuxSwitchInnerVisible(t *testing.T, tt *ui.Tester, label string, wantX, wantW, tol float32) {
	t.Helper()
	got, ok := tt.Find(label)
	if !ok {
		t.Fatalf("找不到可见标签 %q", label)
	}
	if math.Abs(float64(got.X-wantX)) > float64(tol) || math.Abs(float64(got.W-wantW)) > float64(tol) {
		t.Fatalf("标签 %q 可见 bounds = %+v，want X≈%.3f W≈%.3f (±%.2f)", label, got, wantX, wantW, tol)
	}
}

func uiuxSwitchInnerHidden(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	got, ok := tt.Find(label)
	if !ok {
		t.Fatalf("隐藏标签 %q 仍应存在于 inner（antd 两个 span 始终渲染）", label)
	}
	if got.W > 0.01 {
		t.Fatalf("标签 %q 应被 inner Clip 隐藏，got 可见宽 %.3f bounds=%+v", label, got.W, got)
	}
}

// TestUIUXMotionSwitchInnerTextSlide：antd 6.7.2 switch/style 的
// `.ant-switch-inner` 同时渲染 checked 与 unchecked 两个 span（rc-switch
// 1.0.3 es/index.js:58-66），由 inner padding-inline-start/end 与 span
// margin-inline-start/end 的 200ms ease-in-out 组成横向滑动：
//   - 默认 22 高 / 18 knob / padding 2：innerMin=9、innerMax=24；
//     old off checkedX=24−38=−14、uncheckedX=24；on checkedX=9、uncheckedX=47。
//   - 小号 16 / 12 / 2：innerMin=6、innerMax=18、shift=32；
//     checked/unchecked 为 −14/18 → 6/38。
//   - 根宽随两标签中较宽者增长：默认 45（无字仍 44）、小号 36、长标签 69。
//
// v1 旧实现只渲染当前一个 label，切换时旧字消失、新字直接换位；本轮按
// antd 的 span 位移公式，单向段以等价的 AnimateTo 200ms EaseInOutCSS
// 通道复刻（reversal-shortening 的边界见 reversal_continues_from_current），
// 且 knob 的 ZIndex(1) 保持在裁剪的绝对定位文字层之上。
// 另对齐 :active 的可见 span margin 微移（默认 4px、小号 2px）及禁用/
// loading 不微移。状态数值均据 light、默认 middle 密度（antd 默认）。
func TestUIUXMotionSwitchInnerTextSlide(t *testing.T) {
	t.Run("default_slide", func(t *testing.T) {
		on, disabled := false, false
		tt := uiuxSwitchInnerTester(&on, &disabled)
		uiuxSwitchInnerSettle(tt)
		tr := uiuxSwitchInnerTrack(t, tt)
		if tr.W != 45 || tr.H != 22 {
			t.Fatalf("带「开/关」的默认 Switch = %+v，want 45×22（旧 44×22）", tr)
		}
		uiuxSwitchInnerVisible(t, tt, "关", tr.X+24, 12, 0.01)
		uiuxSwitchInnerHidden(t, tt, "开")
		if tt.FramePending() {
			t.Fatal("静止 Switch 不应请求帧")
		}
		on = true
		tt.Frame()
		if !tt.FramePending() {
			t.Fatal("off→on 未启动 200ms inner 文字滑动")
		}
		uiuxSwitchInnerVisible(t, tt, "关", tr.X+24, 12, 0.01)
		uiuxSwitchInnerHidden(t, tt, "开")
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		// CSS ease-in-out(0.4)=0.3319：checked −14→9、unchecked 24→47，同时补间；
		// checked 仍从 inner 左缘被 Clip 切入，只露 5.63 宽。
		uiuxSwitchInnerVisible(t, tt, "开", tr.X, 5.633, 0.1)
		uiuxSwitchInnerVisible(t, tt, "关", tr.X+31.633, 12, 0.1)
		if !tt.FramePending() {
			t.Fatal("off→on 80ms 应仍在文字滑动中")
		}
		tt.Advance(120 * time.Millisecond)
		tt.Frame()
		uiuxSwitchInnerVisible(t, tt, "开", tr.X+9, 12, 0.01)
		uiuxSwitchInnerHidden(t, tt, "关")
		if tt.FramePending() {
			t.Fatal("off→on 200ms 文字滑动结束后仍请求帧")
		}
		on = false
		tt.Frame()
		if !tt.FramePending() {
			t.Fatal("on→off 未启动 200ms inner 文字滑动")
		}
		uiuxSwitchInnerVisible(t, tt, "开", tr.X+9, 12, 0.01)
		uiuxSwitchInnerHidden(t, tt, "关")
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		uiuxSwitchInnerVisible(t, tt, "开", tr.X+1.36, 12, 0.1)
		uiuxSwitchInnerVisible(t, tt, "关", tr.X+39.36, 5.633, 0.1)
		if !tt.FramePending() {
			t.Fatal("on→off 80ms 应仍在文字滑动中")
		}
		tt.Advance(120 * time.Millisecond)
		tt.Frame()
		uiuxSwitchInnerVisible(t, tt, "关", tr.X+24, 12, 0.01)
		uiuxSwitchInnerHidden(t, tt, "开")
		if tt.FramePending() {
			t.Fatal("on→off 200ms 文字滑动结束后仍请求帧")
		}
	})

	t.Run("small_geometry", func(t *testing.T) {
		on, disabled := false, false
		tt := uiuxSwitchInnerTester(&on, &disabled, ant.Size(ant.Small))
		uiuxSwitchInnerSettle(tt)
		tr := uiuxSwitchInnerTrack(t, tt)
		if tr.W != 36 || tr.H != 16 {
			t.Fatalf("小号带文字 Switch = %+v，want 36×16", tr)
		}
		uiuxSwitchInnerVisible(t, tt, "关", tr.X+18, 12, 0.01)
		uiuxSwitchInnerHidden(t, tt, "开")
		on = true
		tt.Frame()
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		uiuxSwitchInnerVisible(t, tt, "开", tr.X, 4.638, 0.1)
		uiuxSwitchInnerVisible(t, tt, "关", tr.X+24.638, 11.362, 0.1)
		if !tt.FramePending() {
			t.Fatal("小号 off→on 80ms 应仍在文字滑动中")
		}
		tt.Advance(120 * time.Millisecond)
		tt.Frame()
		uiuxSwitchInnerVisible(t, tt, "开", tr.X+6, 12, 0.01)
		uiuxSwitchInnerHidden(t, tt, "关")
		if tt.FramePending() {
			t.Fatal("小号 off→on 200ms 文字滑动结束后仍请求帧")
		}
	})

	t.Run("long_labels", func(t *testing.T) {
		on, disabled := false, false
		tt := uiuxSwitchInnerTester(&on, &disabled,
			ant.SwitchCheckedChildren("已开启"), ant.SwitchUncheckedChildren("已关闭"))
		uiuxSwitchInnerSettle(tt)
		tr := uiuxSwitchInnerTrack(t, tt)
		if tr.W != 69 || tr.H != 22 {
			t.Fatalf("长标签 Switch = %+v，want 69×22", tr)
		}
		uiuxSwitchInnerVisible(t, tt, "已关闭", tr.X+24, 36, 0.01)
		uiuxSwitchInnerHidden(t, tt, "已开启")
		on = true
		tt.Frame()
		tt.Advance(200 * time.Millisecond)
		tt.Frame()
		uiuxSwitchInnerVisible(t, tt, "已开启", tr.X+9, 36, 0.01)
		uiuxSwitchInnerHidden(t, tt, "已关闭")
		if tt.FramePending() {
			t.Fatal("长标签 off→on 200ms 文字滑动结束后仍请求帧")
		}
	})

	t.Run("narrow_labels_min_width", func(t *testing.T) {
		on, disabled := false, false
		tt := uiuxSwitchInnerTester(&on, &disabled,
			ant.SwitchCheckedChildren("I"), ant.SwitchUncheckedChildren("1"))
		uiuxSwitchInnerSettle(tt)
		tr := uiuxSwitchInnerTrack(t, tt)
		if tr.W != 44 || tr.H != 22 {
			t.Fatalf("窄标签 Switch = %+v，want minWidth 44×22", tr)
		}
		// minWidth 占主导时 antd span 仍填满 inner 内容盒（44−24−9=11），
		// 文字在 span 内居中；若按字宽当内容宽会错位。
		uiuxSwitchInnerHidden(t, tt, "I")
		got, ok := tt.Find("1")
		if !ok || got.W >= 11 || math.Abs(float64(got.X+got.W/2-(tr.X+24+5.5))) > 0.1 {
			t.Fatalf("窄标签 off 文字 = %+v，应居中在 x=%.1f 的 11px span 内", got, tr.X+24+5.5)
		}
		on = true
		tt.Frame()
		tt.Advance(200 * time.Millisecond)
		tt.Frame()
		uiuxSwitchInnerHidden(t, tt, "1")
		got, ok = tt.Find("I")
		if !ok || got.W >= 11 || math.Abs(float64(got.X+got.W/2-(tr.X+9+5.5))) > 0.1 {
			t.Fatalf("窄标签 on 文字 = %+v，应居中在 x=%.1f 的 11px span 内", got, tr.X+9+5.5)
		}
		if tt.FramePending() {
			t.Fatal("窄标签 off→on 200ms 后仍请求帧")
		}
	})

	t.Run("mixed_length_labels", func(t *testing.T) {
		on, disabled := false, false
		tt := uiuxSwitchInnerTester(&on, &disabled,
			ant.SwitchCheckedChildren("开"), ant.SwitchUncheckedChildren("已关闭"))
		uiuxSwitchInnerSettle(tt)
		tr := uiuxSwitchInnerTrack(t, tt)
		if tr.W != 69 || tr.H != 22 {
			t.Fatalf("不等宽标签 Switch = %+v，want 由较宽 unchecked 决定的 69×22", tr)
		}
		uiuxSwitchInnerVisible(t, tt, "已关闭", tr.X+24, 36, 0.01)
		uiuxSwitchInnerHidden(t, tt, "开")
		on = true
		tt.Frame()
		tt.Advance(200 * time.Millisecond)
		tt.Frame()
		// antd 的两个 span 都是 contentW=36；较窄的「开」居中在 span 内
		// （span 起点 9 + (36−12)/2 = 21），不能按 12px 宽的 span 摆放。
		uiuxSwitchInnerVisible(t, tt, "开", tr.X+21, 12, 0.01)
		uiuxSwitchInnerHidden(t, tt, "已关闭")
		if tt.FramePending() {
			t.Fatal("不等宽标签 off→on 200ms 后仍请求帧")
		}
	})

	t.Run("active_nudge_off", func(t *testing.T) {
		on, disabled := false, false
		tt := uiuxSwitchInnerTester(&on, &disabled)
		uiuxSwitchInnerSettle(tt)
		tr := uiuxSwitchInnerTrack(t, tt)
		tt.Press(tr.X+tr.W/2, tr.Y+tr.H/2)
		tt.Frame()
		uiuxSwitchInnerVisible(t, tt, "关", tr.X+24, 12, 0.01)
		if !tt.FramePending() {
			t.Fatal("按下未启动 inner :active margin 微移")
		}
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		uiuxSwitchInnerVisible(t, tt, "关", tr.X+25.3275, 12, 0.1)
		tt.Advance(120 * time.Millisecond)
		tt.Frame()
		uiuxSwitchInnerVisible(t, tt, "关", tr.X+28, 12, 0.01)
		if tt.FramePending() || on {
			t.Fatalf("按下 200ms pending=%v on=%v，want false/false", tt.FramePending(), on)
		}
		tt.CancelPress()
		tt.Frame()
		uiuxSwitchInnerVisible(t, tt, "关", tr.X+28, 12, 0.01)
		if !tt.FramePending() {
			t.Fatal("取消按下未启动 inner margin 回程")
		}
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		if mid, ok := tt.Find("关"); !ok || mid.X <= tr.X+24 || mid.X >= tr.X+28 {
			t.Fatalf("取消按下 80ms 轨道文字 = %+v，应处于 28→24 中间", mid)
		}
		tt.Advance(120 * time.Millisecond)
		tt.Frame()
		uiuxSwitchInnerVisible(t, tt, "关", tr.X+24, 12, 0.01)
		if tt.FramePending() || on {
			t.Fatalf("取消按下 200ms pending=%v on=%v，want false/false", tt.FramePending(), on)
		}
	})

	t.Run("active_nudge_on", func(t *testing.T) {
		on, disabled := true, false
		tt := uiuxSwitchInnerTester(&on, &disabled)
		uiuxSwitchInnerSettle(tt)
		tr := uiuxSwitchInnerTrack(t, tt)
		tt.Press(tr.X+tr.W/2, tr.Y+tr.H/2)
		tt.Frame()
		uiuxSwitchInnerVisible(t, tt, "开", tr.X+9, 12, 0.01)
		if !tt.FramePending() {
			t.Fatal("开态按下未启动 inner :active margin 微移")
		}
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		uiuxSwitchInnerVisible(t, tt, "开", tr.X+7.6725, 12, 0.1)
		tt.Advance(120 * time.Millisecond)
		tt.Frame()
		uiuxSwitchInnerVisible(t, tt, "开", tr.X+5, 12, 0.01)
		if tt.FramePending() || !on {
			t.Fatalf("开态按下 200ms pending=%v on=%v，want false/true", tt.FramePending(), on)
		}
		tt.CancelPress()
		tt.Frame()
		tt.Advance(200 * time.Millisecond)
		tt.Frame()
		uiuxSwitchInnerVisible(t, tt, "开", tr.X+9, 12, 0.01)
		if tt.FramePending() {
			t.Fatal("开态取消按下 200ms 后仍请求帧")
		}
	})

	t.Run("active_nudge_small_and_guards", func(t *testing.T) {
		// 小号 :active 用 marginXXS/2 = 2px。
		on, disabled := false, false
		tt := uiuxSwitchInnerTester(&on, &disabled, ant.Size(ant.Small))
		uiuxSwitchInnerSettle(tt)
		tr := uiuxSwitchInnerTrack(t, tt)
		tt.Press(tr.X+tr.W/2, tr.Y+tr.H/2)
		tt.Frame()
		tt.Advance(200 * time.Millisecond)
		tt.Frame()
		uiuxSwitchInnerVisible(t, tt, "关", tr.X+20, 12, 0.01)
		if tt.FramePending() {
			t.Fatal("小号按下 200ms 后仍请求帧")
		}
		tt.CancelPress()
		tt.Frame()
		tt.Advance(200 * time.Millisecond)
		tt.Frame()
		uiuxSwitchInnerVisible(t, tt, "关", tr.X+18, 12, 0.01)

		// 禁用的文字不动，也不启动 :active margin。
		on, disabled = false, true
		tt = uiuxSwitchInnerTester(&on, &disabled)
		uiuxSwitchInnerSettle(tt)
		tr = uiuxSwitchInnerTrack(t, tt)
		tt.Press(tr.X+tr.W/2, tr.Y+tr.H/2)
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("禁用 Switch 按下不应启动 :active 微移")
		}
		tt.Advance(200 * time.Millisecond)
		tt.Frame()
		uiuxSwitchInnerVisible(t, tt, "关", tr.X+24, 12, 0.01)
		if on {
			t.Fatal("禁用 Switch 按下不应改 on")
		}

		// loading 并入 antd mergedDisabled，也不触发 :active 文字微移。
		on, disabled = false, false
		tt = uiuxSwitchInnerTester(&on, &disabled, ant.Loading(true))
		uiuxSwitchInnerSettle(tt)
		tr = uiuxSwitchInnerTrack(t, tt)
		tt.Press(tr.X+tr.W/2, tr.Y+tr.H/2)
		tt.Frame()
		tt.Advance(200 * time.Millisecond)
		tt.Frame()
		uiuxSwitchInnerVisible(t, tt, "关", tr.X+24, 12, 0.01)
		if on {
			t.Fatal("loading Switch 按下不应改 on")
		}
	})

	t.Run("click_release_continues_from_nudged", func(t *testing.T) {
		on, disabled, calls := false, false, 0
		tt := uiuxSwitchInnerTester(&on, &disabled, ant.OnChange(func() { calls++ }))
		uiuxSwitchInnerSettle(tt)
		tr := uiuxSwitchInnerTrack(t, tt)
		cx, cy := tr.X+tr.W/2, tr.Y+tr.H/2
		tt.Press(cx, cy)
		tt.Frame()
		tt.Advance(200 * time.Millisecond)
		tt.Frame()
		uiuxSwitchInnerVisible(t, tt, "关", tr.X+28, 12, 0.01)
		tt.Release(cx, cy)
		tt.Frame()
		if on != true || calls != 1 || !tt.FramePending() {
			t.Fatalf("松开点击 on=%v calls=%d pending=%v，want true/1/true", on, calls, tt.FramePending())
		}
		// 松开起跳点是按下微移后的 28，不是静止的 24；随后 200ms 滑到 on 态。
		uiuxSwitchInnerVisible(t, tt, "关", tr.X+28, 12, 0.01)
		uiuxSwitchInnerHidden(t, tt, "开")
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		uiuxSwitchInnerVisible(t, tt, "开", tr.X, 5.633, 0.1)
		uiuxSwitchInnerVisible(t, tt, "关", tr.X+34.305, 10.694, 0.1)
		tt.Advance(120 * time.Millisecond)
		tt.Frame()
		uiuxSwitchInnerVisible(t, tt, "开", tr.X+9, 12, 0.01)
		uiuxSwitchInnerHidden(t, tt, "关")
		if tt.FramePending() {
			t.Fatal("松开点击 200ms 文字滑动结束后仍请求帧")
		}
	})

	t.Run("reversal_continues_from_current", func(t *testing.T) {
		// 边界：v1 的 AnimateTo 重定目标时总是完整 200ms，不模拟 CSS
		// reversing-shortening（真实 antd 在 t=80ms 撤销时新 transition
		// duration 约 66ms，rev+66 已到端点；v1 要到 rev+200ms）。本测按
		// v1 的 200ms 语义只锁 from-current 连续、无跳变，不代表 antd 的
		// 压缩时序语义。
		on, disabled := false, false
		tt := uiuxSwitchInnerTester(&on, &disabled)
		uiuxSwitchInnerSettle(tt)
		tr := uiuxSwitchInnerTrack(t, tt)
		on = true
		tt.Frame()
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		midOn, _ := tt.Find("开")
		midOff, _ := tt.Find("关")
		on = false
		tt.Frame()
		if !tt.FramePending() {
			t.Fatal("中段反向未启动回程")
		}
		uiuxSwitchInnerVisible(t, tt, "开", midOn.X, midOn.W, 0.01)
		uiuxSwitchInnerVisible(t, tt, "关", midOff.X, midOff.W, 0.01)
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		if !tt.FramePending() {
			t.Fatal("中段反向 80ms 应仍在滑回")
		}
		if got, ok := tt.Find("开"); !ok || got.W <= 0 || got.W >= midOn.W-0.01 {
			t.Fatalf("中段反向 80ms checked 可见宽 = %+v，应缩小但未消失", got)
		}
		tt.Advance(120 * time.Millisecond)
		tt.Frame()
		uiuxSwitchInnerVisible(t, tt, "关", tr.X+24, 12, 0.01)
		uiuxSwitchInnerHidden(t, tt, "开")
		if tt.FramePending() {
			t.Fatal("中段反向结束后仍请求帧")
		}
	})

	t.Run("rtl_mirror", func(t *testing.T) {
		on, disabled := true, false
		tt := uiuxSwitchInnerTester(&on, &disabled)
		tt.SetDirection(ui.RightToLeft)
		uiuxSwitchInnerSettle(tt)
		tr := uiuxSwitchInnerTrack(t, tt)
		uiuxSwitchInnerVisible(t, tt, "开", tr.X+tr.W-9-12, 12, 0.01)
		uiuxSwitchInnerHidden(t, tt, "关")
		on = false
		tt.Frame()
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		uiuxSwitchInnerVisible(t, tt, "开", tr.X+31.633, 12, 0.1)
		uiuxSwitchInnerVisible(t, tt, "关", tr.X, 5.633, 0.1)
		tt.Advance(120 * time.Millisecond)
		tt.Frame()
		uiuxSwitchInnerVisible(t, tt, "关", tr.X+9, 12, 0.01)
		uiuxSwitchInnerHidden(t, tt, "开")
		if tt.FramePending() {
			t.Fatal("RTL on→off 200ms 后仍请求帧")
		}
	})
}
