package ant_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestUIUXSelectArrowColorNoHoverOrFocusChange：antd 6.7.2
// select/style/select-input.js:159-164 的 `.ant-select-suffix` 恒为
// colorTextQuaternary（transition color/opacity 200ms 只是 suffix 显隐/开关
// 用，源码没有 hover/focus 变深规则）。本库旧值：Select 默认 597→hover/focus
// 462；SelectSearch 默认 597→hover 462；Cascader/TreeSelect 默认、hover、
// focus 均 327（TextTertiary，比 Quaternary 深）；SelectMulti 已是 597（恒
// Quaternary，作为正确基线）。修复后五个有箭头的家族初始/hover/focus 均恒 597。
func TestUIUXSelectArrowColorNoHoverOrFocusChange(t *testing.T) {
	skip := map[string]bool{"Combobox": true, "Autocomplete": true} // 两者无箭头
	for _, b := range uiuxSelectTriggerCases() {
		if skip[b.name] {
			continue
		}
		t.Run(b.name, func(t *testing.T) {
			tt := uiuxSelectTriggerTester(b.build)
			defer tt.Close()
			info := uiuxSelectTriggerBounds(t, tt)
			bx, by, bw, bh := int(info.Bounds.X), int(info.Bounds.Y), int(info.Bounds.W), int(info.Bounds.H)
			if info.Role == ui.RoleComboBox {
				// ComboBox 的 Bounds 是内层输入；外框为 Column(24,24,312,32)。
				bx, by, bw, bh = 24, 24, 312, 32
			}
			// 右端箭头区域（避开右边框）：宽 24、高 20（触发器高32的中间条）。
			region := ui.Rect{X: float32(bx + bw - 30), Y: float32(by + 6), W: 24, H: float32(bh - 12)}
			arrow := func() int { return uploadMinRGBSum(uiuxCopy(tt.Image()), region) }
			base := arrow()
			if tt.FrameRequested() {
				t.Fatal("静止 Select 家族不应请求帧")
			}
			if base < 590 || base > 605 {
				t.Errorf("%s 初始箭头 minSum=%d，antd colorTextQuaternary 应约 597（旧 triggerBox 327）", b.name, base)
			}
			cx := int(info.Bounds.X + info.Bounds.W/2)
			cy := int(info.Bounds.Y + info.Bounds.H/2)
			tt.MoveTo(ui.Point{X: float32(cx), Y: float32(cy)})
			tt.Advance(350 * time.Millisecond)
			hover := arrow()
			if hover < base-8 || hover > base+8 {
				t.Errorf("%s hover 箭头 minSum=%d，应保持 colorTextQuaternary 约 %d（旧 Select/SelectSearch 462）", b.name, hover, base)
			}
			if tt.FrameRequested() {
				t.Error("hover 350ms 后应停帧")
			}
			tt.MoveTo(ui.Point{X: 2, Y: 130})
			tt.Advance(350 * time.Millisecond)
			tt.Key(0, ui.KeyTab)
			tt.Advance(350 * time.Millisecond)
			focus := arrow()
			if focus < base-8 || focus > base+8 {
				t.Errorf("%s focus 箭头 minSum=%d，应保持 colorTextQuaternary 约 %d（旧 Select 462、triggerBox 327）", b.name, focus, base)
			}
			if tt.FrameRequested() {
				t.Error("focus 350ms 后应停帧")
			}
			t.Logf("%s arrow minSum: base=%d hover=%d focus=%d", b.name, base, hover, focus)
		})
	}
}
