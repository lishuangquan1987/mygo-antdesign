package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// TestUIUXSegmentedItemPressedCSSEase：antd 6.7.2 segmented/style/index.js
// 的 `.ant-segmented-item` 只声明 `color 200ms`，`::after` 的
// `opacity/background-color 200ms` 同样未写 timing-function → CSS 默认 ease
// （line80,107）；选中 thumb 的 transform/width 才是显式 300ms EaseInOut
// （line198-201）。本库 item 的 Colors 此前用 internal.MotionMid()
// （200ms antd easeInOut），pressed 背景因此偏慢。hover 的 FillSecondary 与
// track 只差 5 个 RGB 阶，8bit 量化不足以判别曲线，故以 hover 停稳后按下到
// Fill 的 240→217 阶采样。
func TestUIUXSegmentedItemPressedCSSEase(t *testing.T) {
	seg := ui.NewSignal(1)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.Segmented(seg, []string{"一", "二", "三"})
		})
	}, 420, 180)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	tt.Frame()
	r, ok := tt.Find("一")
	if !ok {
		t.Fatal("找不到未选中分段「一」")
	}
	pt := ui.Point{X: r.X - 6, Y: r.Y + r.H/2}
	if tt.FrameRequested() {
		t.Fatal("静止 Segmented 不应请求帧")
	}
	if err := tt.Hover("一"); err != nil {
		t.Fatalf("悬停分段「一」失败：%v", err)
	}
	if !tt.FrameRequested() {
		t.Fatal("Segmented 未选 item hover 应启动 200ms 颜色过渡")
	}
	tt.Advance(300 * time.Millisecond)
	if tt.FrameRequested() {
		t.Fatal("Segmented item hover 300ms 后仍请求帧")
	}
	hoverC := tt.Image().RGBAAt(int(pt.X), int(pt.Y))
	tt.Press(pt, 0) // Tester.Press 自带一次 Frame；不要再额外 Frame 以免采样时点变晚
	if !tt.FrameRequested() {
		t.Fatal("Segmented 按下应启动到 colorFill 的 200ms 背景过渡")
	}
	tt.Advance(96 * time.Millisecond)
	midC := tt.Image().RGBAAt(int(pt.X), int(pt.Y))
	if !tt.FrameRequested() {
		t.Fatal("Segmented 按下 96ms 时应仍在 200ms 过渡中")
	}
	tt.Advance(204 * time.Millisecond)
	finalC := tt.Image().RGBAAt(int(pt.X), int(pt.Y))
	if tt.FrameRequested() {
		t.Fatal("Segmented 按下 300ms 后仍请求帧")
	}
	if finalC.R != 217 || finalC.G != 217 || finalC.B != 217 {
		t.Fatalf("Segmented 按下终态=%v，want colorFill #d9d9d9", finalC)
	}
	if hoverC.R == 245 || hoverC.R != hoverC.G || hoverC.G != hoverC.B {
		t.Fatalf("Segmented hover 终态=%v，want 中性 #f0f0f0", hoverC)
	}
	if midC.R == hoverC.R || midC.R == finalC.R {
		t.Fatalf("Segmented 按下应走中间色：hover=%v mid=%v final=%v", hoverC, midC, finalC)
	}
	got := inputMotionProgress(hoverC.R, midC.R, finalC.R)
	want := float64(internal.EaseCSS(0.64))
	t.Logf("Segmented pressed 96ms R: hover=%d mid=%d final=%d progress=%.3f want CSS ease=%.3f",
		hoverC.R, midC.R, finalC.R, got, want)
	if inputMotionAbs(got-want) > 0.04 {
		t.Errorf("Segmented item 按下 96ms 进度=%.3f，want CSS ease %.3f（旧 EaseAntdInOut 约 .826）", got, want)
	}
	if seg.Get() != 1 {
		t.Fatalf("按下不应改变选中值：got=%d want=1", seg.Get())
	}
	tt.Advance(16 * time.Millisecond)
	if tt.FrameRequested() {
		t.Fatal("Segmented 按下过渡停稳后不应再请求帧")
	}
}
