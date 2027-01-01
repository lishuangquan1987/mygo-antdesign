package ant_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXMotionSwitchPressedHandleStretch：antd 6.7.2 switch/style/index.js
// `switchHandleActiveInset: '-30%'` 让非禁用 Switch 在 :active 时把
// `.ant-switch-handle::before` 的一侧 inset 从 0 变到 -30%：关态（handle 在
// 左）固定左缘向右拉，开态（handle 在右）固定右缘向左拉；transition 是
// 200ms ease-in-out，松开按同一曲线收回。handle 自身 18×18（small 12×12）
// 的布局和 Position 位移不变，所以内部文字 / 轨道布局不能被 handle 的
// 拉伸挤动。antd 另有 Switch inner 自身的 :active margin 微移（默认 4px，
// small 2px；Round22 已实现并单独断言），那不是 handle 拉伸造成的重排。
// RTL 下 antd 的 inset-inline-start/end 与 handle 位置镜像：关态固定右缘
// 向左（物理）扩、开态固定左缘向右扩；face 必须用逻辑 MarginStart，不能
// 写死物理左 margin。
func TestUIUXMotionSwitchPressedHandleStretch(t *testing.T) {
	run := func(t *testing.T, name, label string, startOn, rtl bool, opts ...ant.ControlOption) {
		t.Helper()
		on, calls := startOn, 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				swOpts := append([]ant.ControlOption{
					ant.AriaLabel(name),
					ant.OnChange(func() { calls++ }),
				}, opts...)
				ant.Switch(c, &on, swOpts...)
			})
		}, 320, 140)
		if rtl {
			tt.SetDirection(ui.RightToLeft)
		}
		tt.Frame()
		tt.Move(2, 2)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		info, ok := tt.AccessByRole(ui.RoleSwitch, name)
		if !ok {
			t.Fatal("找不到 Switch")
		}
		bounds := info.Bounds
		baseL, baseR := uiuxMotionKnobRun(tt, bounds)
		if baseL < 0 {
			t.Fatal("找不到静止的 handle 白底")
		}
		baseW := baseR - baseL + 1
		var labelBefore ui.Rect
		if label != "" {
			var ok bool
			labelBefore, ok = tt.Find(label)
			if !ok {
				t.Fatalf("找不到轨道文字 %q", label)
			}
		}
		if tt.FramePending() {
			t.Fatal("静止 Switch 不应请求帧")
		}
		tt.Press(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
		tt.Frame()
		// 按下首帧从静止宽度起跳；不立即变宽，也不能改 on 或回调。
		if l, r := uiuxMotionKnobRun(tt, bounds); l != baseL || r != baseR {
			t.Fatalf("按下首帧 handle 白底 %d..%d 立即改变，want 仍在 %d..%d", l, r, baseL, baseR)
		}
		if on != startOn || calls != 0 {
			t.Fatalf("按下未松开就改值/回调：on=%v calls=%d", on, calls)
		}
		if !tt.FramePending() {
			t.Fatal("按下应启动 200ms handle 拉伸")
		}
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		midL, midR := uiuxMotionKnobRun(tt, bounds)
		midW := midR - midL + 1
		if midW <= baseW || midW >= int(float32(baseW)*1.30) {
			t.Fatalf("按下 80ms handle 宽度 = %d，未处于 %d→1.3× 中间", midW, baseW)
		}
		if !tt.FramePending() {
			t.Fatal("按下 80ms 拉伸应仍在进行")
		}
		if label != "" {
			labelMid, ok := tt.Find(label)
			if !ok || math.Abs(float64(labelMid.X-labelBefore.X-1.3275)) > 0.05 ||
				labelMid.Y != labelBefore.Y || labelMid.W != labelBefore.W || labelMid.H != labelBefore.H {
				t.Fatalf("按下 80ms 轨道文字未按 antd :active 微移 4px 的 CSS ease 中段走：%+v → %+v (ok=%v)", labelBefore, labelMid, ok)
			}
		}
		tt.Advance(120 * time.Millisecond)
		tt.Frame()
		fullL, fullR := uiuxMotionKnobRun(tt, bounds)
		fullW := fullR - fullL + 1
		wantDelta := (baseW*3 + 5) / 10 // 30% 的像素取整
		if d := fullW - baseW; d < wantDelta-1 || d > wantDelta+1 {
			t.Fatalf("按下 200ms handle 宽 = %d，旧 %d，增量 %d，want ≈%d", fullW, baseW, d, wantDelta)
		}
		if rtl {
			if startOn {
				if fullL != baseL {
					t.Fatalf("RTL 开态按下应固定左缘 %d，实际 %d", baseL, fullL)
				}
			} else if fullR != baseR {
				t.Fatalf("RTL 关态按下应固定右缘 %d，实际 %d", baseR, fullR)
			}
		} else if startOn {
			if fullR != baseR {
				t.Fatalf("开态按下应固定右缘 %d，实际 %d", baseR, fullR)
			}
		} else if fullL != baseL {
			t.Fatalf("关态按下应固定左缘 %d，实际 %d", baseL, fullL)
		}
		if tt.FramePending() {
			t.Fatal("按下 200ms 拉伸结束后仍请求帧")
		}
		if label != "" {
			labelAfter, ok := tt.Find(label)
			if !ok || math.Abs(float64(labelAfter.X-(labelBefore.X+4))) > 0.01 ||
				labelAfter.Y != labelBefore.Y || labelAfter.W != labelBefore.W || labelAfter.H != labelBefore.H {
				t.Fatalf("按下 200ms 轨道文字 = %+v，want antd :active 右移 4px（原 %+v，ok=%v）", labelAfter, labelBefore, ok)
			}
		}

		// 取消按下（不触发点击）：t=0 仍是拉伸后白底，80ms 处于回程中间，
		// 200ms 收回原宽度；on 与 OnChange 均不变。
		tt.CancelPress()
		tt.Frame()
		if l, r := uiuxMotionKnobRun(tt, bounds); l != fullL || r != fullR {
			t.Fatalf("松开首帧 handle 白底 %d..%d 已立即收回，want %d..%d", l, r, fullL, fullR)
		}
		if !tt.FramePending() {
			t.Fatal("松开按下应启动 200ms handle 收回")
		}
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		backL, backR := uiuxMotionKnobRun(tt, bounds)
		backW := backR - backL + 1
		if backW >= fullW || backW <= baseW {
			t.Fatalf("松开 80ms handle 宽 = %d，未处于 %d→%d 中间", backW, fullW, baseW)
		}
		if !tt.FramePending() {
			t.Fatal("松开 80ms 收回应仍在进行")
		}
		tt.Advance(120 * time.Millisecond)
		tt.Frame()
		if l, r := uiuxMotionKnobRun(tt, bounds); l != baseL || r != baseR {
			t.Fatalf("松开 200ms handle 白底 %d..%d，want 回到 %d..%d", l, r, baseL, baseR)
		}
		if tt.FramePending() {
			t.Fatal("松开 200ms 收回结束后仍请求帧")
		}
		if on != startOn || calls != 0 {
			t.Fatalf("取消按下不应改值/回调：on=%v calls=%d", on, calls)
		}
		if label != "" {
			got, ok := tt.Find(label)
			if !ok || math.Abs(float64(got.X-labelBefore.X)) > 0.01 || got.Y != labelBefore.Y ||
				got.W != labelBefore.W || got.H != labelBefore.H {
				t.Fatalf("取消按下 200ms 轨道文字 = %+v，want 回到 %+v（ok=%v）", got, labelBefore, ok)
			}
		}
	}

	t.Run("off_default", func(t *testing.T) { run(t, "关默认伸缩", "", false, false) })
	t.Run("on_default", func(t *testing.T) { run(t, "开默认伸缩", "", true, false) })
	t.Run("off_small", func(t *testing.T) {
		run(t, "关小号伸缩", "", false, false, ant.Size(ant.Small))
	})
	t.Run("on_small", func(t *testing.T) {
		run(t, "开小号伸缩", "", true, false, ant.Size(ant.Small))
	})
	t.Run("label_active_nudge", func(t *testing.T) {
		run(t, "文字伸缩", "关", false, false,
			ant.SwitchCheckedChildren("开"), ant.SwitchUncheckedChildren("关"))
	})
	t.Run("rtl_off_default", func(t *testing.T) {
		run(t, "RTL 关默认伸缩", "", false, true)
	})
	t.Run("rtl_on_default", func(t *testing.T) {
		run(t, "RTL 开默认伸缩", "", true, true)
	})

	// 按住拉长后松开是真实点击：on 立刻翻转，但 :active 消失时两个 inset
	// 的目标归 0，白底应沿按下时的旧方向收回，不能首帧跳边或瞬间恢复原宽。
	// k 同时走 200ms Position 位移；到 200ms 应回到新状态的静止滑块。
	clickRelease := func(t *testing.T, startOn bool) {
		t.Helper()
		on, calls := startOn, 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.Switch(c, &on, ant.AriaLabel("松开伸缩"), ant.OnChange(func() { calls++ }))
			})
		}, 320, 140)
		tt.Frame()
		tt.Move(2, 2)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		info, ok := tt.AccessByRole(ui.RoleSwitch, "松开伸缩")
		if !ok {
			t.Fatal("找不到 Switch")
		}
		bounds := info.Bounds
		baseL, baseR := uiuxMotionKnobRun(tt, bounds)
		baseW := baseR - baseL + 1
		cx, cy := bounds.X+bounds.W/2, bounds.Y+bounds.H/2
		tt.Press(cx, cy)
		tt.Frame()
		tt.Advance(200 * time.Millisecond)
		tt.Frame()
		fullL, fullR := uiuxMotionKnobRun(tt, bounds)
		if fullR-fullL+1 <= baseW {
			t.Fatal("按住 200ms 后 handle 白底没有拉长")
		}
		tt.Release(cx, cy)
		tt.Frame()
		if on == startOn || calls != 1 {
			t.Fatalf("松开点击后 on=%v calls=%d，want %v/1", on, calls, !startOn)
		}
		if !tt.FramePending() {
			t.Fatal("松开点击后应同时进行 handle 位移与 inset 收回")
		}
		if l, r := uiuxMotionKnobRun(tt, bounds); l != fullL || r != fullR {
			t.Fatalf("松开点击 t0 白底 %d..%d 跳离按下末帧 %d..%d", l, r, fullL, fullR)
		}
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		midL, midR := uiuxMotionKnobRun(tt, bounds)
		if midW := midR - midL + 1; midW <= baseW || midW >= fullR-fullL+1 {
			t.Fatalf("松开点击 80ms 白底宽 = %d，未处于 %d→%d 中间", midW, fullR-fullL+1, baseW)
		}
		if !tt.FramePending() {
			t.Fatal("松开点击 80ms 应仍在过渡")
		}
		tt.Advance(120 * time.Millisecond)
		tt.Frame()
		offL := int(bounds.X) + 2
		offR := offL + baseW - 1
		onR := int(bounds.X+bounds.W) - 3
		onL := onR - baseW + 1
		wantL, wantR := onL, onR
		if startOn { // 松开后回到关态，滑块在左
			wantL, wantR = offL, offR
		}
		if l, r := uiuxMotionKnobRun(tt, bounds); l != wantL || r != wantR {
			t.Fatalf("松开点击 200ms 滑块=%d..%d，want %d..%d", l, r, wantL, wantR)
		}
		if tt.FramePending() {
			t.Fatal("松开点击 200ms 过渡结束后仍请求帧")
		}
		if on == startOn || calls != 1 {
			t.Fatalf("松开点击 200ms 后 on=%v calls=%d，want %v/1", on, calls, !startOn)
		}
	}
	t.Run("release_click_off_to_on", func(t *testing.T) { clickRelease(t, false) })
	t.Run("release_click_on_to_off", func(t *testing.T) { clickRelease(t, true) })

	// antd 的 active 规则是 &:not(.ant-switch-disabled):active；loading 在
	// Switch 里也并入 mergedDisabled，所以两者都不能启动拉伸，也不回调。
	t.Run("disabled", func(t *testing.T) {
		on, calls := false, 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.Switch(c, &on, ant.AriaLabel("禁用伸缩"), ant.Disabled(true),
					ant.OnChange(func() { calls++ }))
			})
		}, 320, 140)
		tt.Frame()
		tt.Move(2, 2)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		info, ok := tt.AccessByRole(ui.RoleSwitch, "禁用伸缩")
		if !ok {
			t.Fatal("找不到禁用 Switch")
		}
		l, r := uiuxMotionKnobRun(tt, info.Bounds)
		tt.Press(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
		tt.Frame()
		tt.Advance(100 * time.Millisecond)
		tt.Frame()
		if gotL, gotR := uiuxMotionKnobRun(tt, info.Bounds); gotL != l || gotR != r {
			t.Fatalf("禁用 Switch 按下拉伸了 handle：%d..%d → %d..%d", l, r, gotL, gotR)
		}
		if tt.FramePending() {
			t.Fatal("禁用 Switch 按下不应启动拉伸帧")
		}
		if on || calls != 0 {
			t.Fatalf("禁用按下改值/回调：on=%v calls=%d", on, calls)
		}
		tt.CancelPress()
		tt.Frame()
	})
	t.Run("loading", func(t *testing.T) {
		on, calls := false, 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.Switch(c, &on, ant.AriaLabel("加载伸缩"), ant.Loading(true),
					ant.OnChange(func() { calls++ }))
			})
		}, 320, 140)
		tt.Frame()
		tt.Move(2, 2)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		info, ok := tt.AccessByRole(ui.RoleSwitch, "加载伸缩")
		if !ok {
			t.Fatal("找不到加载中 Switch")
		}
		tt.Press(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
		tt.Frame()
		tt.Advance(100 * time.Millisecond)
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("loading Switch 按下不应启动 handle 拉伸帧")
		}
		if on || calls != 0 {
			t.Fatalf("loading 按下改值/回调：on=%v calls=%d", on, calls)
		}
		tt.CancelPress()
		tt.Frame()
	})
}
