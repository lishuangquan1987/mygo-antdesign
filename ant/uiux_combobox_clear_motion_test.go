package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// TestUIUXComboboxAutocompleteClearHoverColorCSSEase：antd 6.7.2 AutoComplete 由
// Select 渲染（auto-complete/AutoComplete.js:9,101,152-159），清除按钮走
// `.ant-select-clear`（select/style/index.js:48-82）：colorTextQuaternary→
// hover colorIcon（本库 TextTertiary），color/opacity 200ms ease。本库
// comboboxCore 的 Combobox / Autocomplete 共用 clearControl：12px 实心圆叉、
// 300ms；旧探针两者 rect {312,28,16,16}、dark=120、minSum 573→Hover567→
// 96ms462→200ms423（仍动）→304ms420。
func TestUIUXComboboxAutocompleteClearHoverColorCSSEase(t *testing.T) {
	cases := []struct {
		name  string
		build func(*ui.Signal[string]) ui.Element
	}{
		{"Combobox", func(v *ui.Signal[string]) ui.Element {
			return ant.Combobox(v, []string{"北京", "上海"}, ant.AllowClear())
		}},
		{"Autocomplete", func(v *ui.Signal[string]) ui.Element {
			return ant.Autocomplete(v, []string{"北京", "上海"}, ant.AllowClear())
		}},
	}
	for _, b := range cases {
		t.Run(b.name, func(t *testing.T) {
			selected := ui.NewSignal("北京")
			tt := ui.NewTester(func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Padding(20)).Children(func() { b.build(selected) })
			}, 360, 160)
			defer tt.Close()
			tt.SetLocale("zh-Hans")
			tt.Frame()
			tt.Frame()
			rect, ok := tt.Find(ant.CurrentLocale().Clear)
			if !ok {
				t.Fatal("找不到清除按钮")
			}
			stats := func() (int, int) {
				img := uiuxCopy(tt.Image())
				dark := 0
				for y := int(rect.Y); y < int(rect.Y+rect.H); y++ {
					for x := int(rect.X); x < int(rect.X+rect.W); x++ {
						p := img.RGBAAt(x, y)
						if int(p.R)+int(p.G)+int(p.B) < 700 {
							dark++
						}
					}
				}
				return uploadMinRGBSum(img, rect), dark
			}
			base, dark := stats()
			if tt.FrameRequested() {
				t.Fatal("静止键入下拉不应请求帧")
			}
			if err := tt.Hover(ant.CurrentLocale().Clear); err != nil {
				t.Fatalf("悬停清除按钮失败：%v", err)
			}
			if !tt.FrameRequested() {
				t.Fatal("清除按钮 hover 应启动 200ms Colors 过渡")
			}
			early, _ := stats()
			tt.Advance(96 * time.Millisecond)
			mid, _ := stats()
			if !tt.FrameRequested() {
				t.Fatal("清除按钮 hover 96ms 时应仍在 200ms 过渡中")
			}
			tt.Advance(104 * time.Millisecond)
			final, _ := stats()
			// 清除按钮自身 200ms Colors 已到终态；同一 hover 还触发触发器
			// 300ms 边框过渡（selectTriggerMotion），此刻窗口仍应请求帧。
			if !tt.FrameRequested() {
				t.Fatal("清除按钮 200ms 已到终态，但触发器 300ms 边框过渡仍应请求帧")
			}
			tt.Advance(104 * time.Millisecond)
			if tt.FrameRequested() {
				t.Fatal("触发器 300ms 边框过渡结束后应停帧")
			}
			if got, _ := stats(); got != final {
				t.Errorf("%s clear 300ms 后 minSum=%d，应保持在 200ms 终态 %d", b.name, got, final)
			}
			want128 := float64(internal.EaseCSS(0.64))
			got128 := (float64(base) - float64(mid)) / (float64(base) - float64(final))
			t.Logf("%s clear rect=%+v minSum: base=%d early=%d mid=%d final=%d dark=%d progress(t128)=%.3f want EaseCSS(.64)=%.3f",
				b.name, rect, base, early, mid, final, dark, got128, want128)
			if dark < 4 || dark > 40 {
				t.Errorf("%s clear dark=%d，antd .ant-select-clear 应是线形 ×（约 12），不是实心圆叉（旧 120）", b.name, dark)
			}
			if base < 560 {
				t.Errorf("%s clear 初始 minSum=%d，antd colorTextQuaternary 应约 609", b.name, base)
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
			// 移出后原路淡回 colorTextQuaternary。
			tt.MoveTo(ui.Point{X: 2, Y: 150})
			tt.Advance(320 * time.Millisecond)
			if got := uploadMinRGBSum(tt.Image(), rect); got > base+15 {
				t.Errorf("%s clear 移出后 minSum=%d，应淡回基线约 %d", b.name, got, base)
			}
			if tt.FrameRequested() {
				t.Errorf("%s clear 移出 320ms 后应停帧", b.name)
			}
		})
	}
}
