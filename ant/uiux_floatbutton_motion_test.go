package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXFloatButtonHoverColorTransition：antd FloatButton 复用 ant-btn 的
// 200ms easeInOut color/background/border/box-shadow transition；本库
// FloatButton 之前复刻了 Button 配色却漏挂 Colors/Shadow。对实底
// FloatPrimary 按钮，hover 背景应从 colorPrimary #1677ff 平滑到
// colorPrimaryHover #4096ff。BackTop 是 FloatButton 的包装，应同样生效。
func TestUIUXFloatButtonHoverColorTransition(t *testing.T) {
	for _, tc := range []struct {
		name string
		view func()
	}{
		{"floatbutton", func() {
			ant.FloatButton(ant.FloatInline(), ant.FloatPrimary())
		}},
		{"backtop", func() {
			ant.BackTop(ant.FloatInline(), ant.FloatPrimary())
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Padding(24)).Children(tc.view)
			}, 300, 220)
			defer tt.Close()
			tt.SetLocale("zh-Hans")
			tt.Frame()
			tt.Frame()
			var btn ui.AccessInfo
			for _, a := range tt.AccessAll() {
				if a.Bounds.W == 40 && a.Bounds.H == 40 {
					btn = a
					break
				}
			}
			if btn.Bounds.W == 0 {
				t.Fatal("找不到 40×40 FloatButton")
			}
			// 右缘内 8px、行中心是圆角内的纯背景（避开中心图标）。
			x := int(btn.Bounds.X+btn.Bounds.W) - 8
			y := int(btn.Bounds.Y + btn.Bounds.H/2)
			pix := func() uint32 { return uiuxPx(tt.Image(), float32(x), float32(y)) }
			if got := pix(); got != 0x1677ff {
				t.Fatalf("FloatPrimary 初始底色=%06x，want #1677ff", got)
			}
			if tt.FrameRequested() {
				t.Fatal("FloatButton 静止时不应请求帧")
			}
			tt.MoveTo(ui.Point{X: float32(x), Y: float32(y)})
			tt.Frame()
			if !tt.FrameRequested() {
				t.Fatal("FloatButton hover 应启动 200ms Colors 过渡并请求帧")
			}
			first := pix()
			if first == 0x1677ff || first == 0x4096ff {
				t.Errorf("FloatButton hover 首帧应在 colorPrimary→colorPrimaryHover 之间：got=%06x", first)
			}
			var samples []uint32
			for i := 0; i < 24 && tt.FrameRequested(); i++ {
				tt.Advance(16 * time.Millisecond)
				tt.Frame()
				samples = append(samples, pix())
			}
			if tt.FrameRequested() {
				t.Fatal("FloatButton hover 过渡超过预期帧仍未停稳")
			}
			if got := samples[len(samples)-1]; got != 0x4096ff {
				t.Errorf("FloatButton hover 终态=%06x，want colorPrimaryHover #4096ff", got)
			}
			if !containsOtherThan(append([]uint32{first}, samples...), 0x1677ff, 0x4096ff) {
				t.Errorf("FloatButton hover 应经过中间色：first=%06x samples=%06x", first, samples)
			}
			// 移出：平滑回到 colorPrimary。
			tt.MoveTo(ui.Point{X: 4, Y: 210})
			tt.Frame()
			if !tt.FrameRequested() {
				t.Fatal("FloatButton 移出应启动 200ms Colors 回程并请求帧")
			}
			var back []uint32
			for i := 0; i < 24 && tt.FrameRequested(); i++ {
				tt.Advance(16 * time.Millisecond)
				tt.Frame()
				back = append(back, pix())
			}
			if tt.FrameRequested() {
				t.Fatal("FloatButton hover 移出过渡超过预期帧仍未停稳")
			}
			if got := back[len(back)-1]; got != 0x1677ff {
				t.Errorf("FloatButton 移出终态=%06x，want colorPrimary #1677ff", got)
			}
			if !containsOtherThan(back, 0x1677ff, 0x4096ff) {
				t.Errorf("FloatButton 移出应经过中间色：samples=%06x", back)
			}
		})
	}
}
