package ant_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// TestUIUXCascaderTreeSelectClearHoverColorCSSEase：antd 6.7.2 的 Cascader 与
// TreeSelect 经 useSelectStyle 共享 Select 的 `.ant-select-clear` 规则
// （select/style/index.js:48-82）：colorTextQuaternary、hover / focus-visible
// → colorIcon，color/opacity 200ms ease，无 hover 背景。本库 triggerBox 此前
// 给子 Close 图标恒定 TextMuted，并有 Hover(SurfaceHover) 灰底、无 ui.Animate；
// 旧探针初始 minSum 360（比 Quaternary 的 609 深）、hover 仅灰底 345、不请求帧。
func TestUIUXCascaderTreeSelectClearHoverColorCSSEase(t *testing.T) {
	nodes := []ant.CascaderNode{{Label: "浙江", Value: "zj", Children: []ant.CascaderNode{{Label: "杭州", Value: "hz"}}}}
	tree := []ant.TreeNode{{Label: "杭州", Key: "hz"}}
	cases := []struct {
		name  string
		build func() ui.Element
	}{
		{"Cascader", func() ui.Element {
			return ant.Cascader(ui.NewSignalFunc([]string{"zj", "hz"}, slices.Equal), nodes, ant.AllowClear())
		}},
		{"TreeSelect", func() ui.Element {
			return ant.TreeSelect(ui.NewSignal("hz"), tree, ant.AllowClear())
		}},
	}
	for _, b := range cases {
		t.Run(b.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Padding(20)).Children(func() { b.build() })
			}, 360, 160)
			defer tt.Close()
			tt.SetLocale("zh-Hans")
			tt.Frame()
			tt.Frame()
			rect, ok := tt.Find(ant.CurrentLocale().ClearSelect)
			if !ok {
				t.Fatal("找不到清除按钮")
			}
			minSum := func() int { return uploadMinRGBSum(tt.Image(), rect) }
			base := minSum()
			if tt.FrameRequested() {
				t.Fatal("静止触发器不应请求帧")
			}
			if err := tt.Hover(ant.CurrentLocale().ClearSelect); err != nil {
				t.Fatalf("悬停清除按钮失败：%v", err)
			}
			if !tt.FrameRequested() {
				t.Fatal("清除按钮 hover 应启动 200ms Colors 过渡")
			}
			early := minSum()
			tt.Advance(96 * time.Millisecond)
			mid := minSum()
			if !tt.FrameRequested() {
				t.Fatal("清除按钮 hover 96ms 时应仍在 200ms 过渡中")
			}
			tt.Advance(104 * time.Millisecond)
			final := minSum()
			// 清除按钮自身 200ms Colors 已到终态；同一 hover 还触发触发器
			// 300ms 边框过渡（selectTriggerMotion），此刻窗口仍应请求帧。
			if !tt.FrameRequested() {
				t.Fatal("清除按钮 200ms 已到终态，但触发器 300ms 边框过渡仍应请求帧")
			}
			tt.Advance(104 * time.Millisecond)
			if tt.FrameRequested() {
				t.Fatal("触发器 300ms 边框过渡结束后应停帧")
			}
			if got := minSum(); got != final {
				t.Errorf("%s clear 300ms 后 minSum=%d，应保持在 200ms 终态 %d", b.name, got, final)
			}
			want128 := float64(internal.EaseCSS(0.64))
			got128 := (float64(base) - float64(mid)) / (float64(base) - float64(final))
			t.Logf("%s clear minSum: base=%d early=%d mid=%d final=%d progress(t128)=%.3f want EaseCSS(.64)=%.3f",
				b.name, base, early, mid, final, got128, want128)
			if base < 560 {
				t.Errorf("%s clear 初始 minSum=%d，antd colorTextQuaternary 应约 609 而非旧 TextMuted 360", b.name, base)
			}
			if early >= base || early < 560 {
				t.Errorf("%s clear hover 首帧 minSum=%d，应仅略低于基线 %d 而非无响应或跳到终态", b.name, early, base)
			}
			if mid <= final || mid >= base {
				t.Errorf("%s clear hover 96ms minSum=%d 已到终态 %d（应仍在中间色）", b.name, mid, final)
			}
			if inputMotionAbs(got128-want128) > 0.04 {
				t.Errorf("%s clear hover 96ms 进度=%.3f，want CSS ease %.3f", b.name, got128, want128)
			}
			if mid < 460 || mid > 540 || final > 510 {
				t.Errorf("%s clear minSum 中间/终态=%d/%d 不在预期区间", b.name, mid, final)
			}
			// 移出后原路淡回 colorTextQuaternary，且 hover 不再有灰背景。
			tt.MoveTo(ui.Point{X: 2, Y: 150})
			tt.Advance(320 * time.Millisecond)
			if got := minSum(); got > base+15 {
				t.Errorf("%s clear 移出后 minSum=%d，应淡回基线约 %d", b.name, got, base)
			}
			if tt.FrameRequested() {
				t.Errorf("%s clear 移出 320ms 后应停帧", b.name)
			}
		})
	}
}
