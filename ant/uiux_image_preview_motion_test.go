package ant_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func newImagePreviewMotionTester(t *testing.T) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.ImageGroup([]ui.ImageSource{display2SolidBitmap(255, 0, 0), display2SolidBitmap(0, 0, 255)}, ant.ImageWidth(8))
	}, 480, 360)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if err := tt.Click("放大预览"); err != nil {
		t.Fatalf("打开 Image preview 失败：%v", err)
	}
	tt.Frame()
	for i := 0; i < 60 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
	if tt.FrameRequested() {
		t.Fatal("Image preview 打开动画超过预期帧仍未停稳")
	}
	return tt
}

// TestUIUXImagePreviewControlTransitions：antd 6.7.2
// image/style/index.js:191-224 的 singleBtn（关闭 / 上一个 / 下一个）声明
// `transition: all 300ms`（缺省 CSS ease），hover 背景从
// colorBgMask@.1 变 @.2；:306-323 的 preview actions-action 同样 all 300ms，
// 图标 opacity 0.65→0.85。本库这些 hover 此前都是硬切。给这些预览控件挂
// 300ms EaseCSS：关闭/切换按钮 Colors（切换按钮的 atEnd Opacity 也走同一条
// transition）、底部工具条图标 Opacity。
func TestUIUXImagePreviewControlTransitions(t *testing.T) {
	t.Run("close background", func(t *testing.T) {
		tt := newImagePreviewMotionTester(t)
		defer tt.Close()
		btn, ok := tt.AccessByRole(ui.RoleButton, "关闭")
		if !ok {
			t.Fatal("找不到关闭按钮")
		}
		x := int(btn.Bounds.X + btn.Bounds.W/2)
		y := int(btn.Bounds.Y) + 5
		px := func() uint32 { return uiuxPx(tt.Image(), float32(x), float32(y)) }
		before := px()
		if before != 0x858585 {
			t.Fatalf("关闭按钮纯背景=%06x，want #858585", before)
		}
		tt.MoveTo(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
		tt.Frame()
		if !tt.FrameRequested() {
			t.Fatal("关闭按钮 hover 应启动 300ms 背景色过渡并请求帧")
		}
		samples := append([]uint32{px()}, uploadColorLoop(tt, px)...)
		if tt.FrameRequested() {
			t.Fatal("关闭按钮 hover 过渡超过预期帧仍未停稳")
		}
		final := samples[len(samples)-1]
		if final != 0x7f7f7f {
			t.Errorf("关闭按钮 hover 终态=%06x，want #7f7f7f", final)
		}
		if !containsOtherThan(samples, before, final) {
			t.Errorf("关闭按钮 hover 应经过中间色：before=%06x samples=%06x", before, samples)
		}
		tt.MoveTo(ui.Point{X: 4, Y: 4})
		tt.Frame()
		if !tt.FrameRequested() {
			t.Fatal("关闭按钮 hover 移出应启动回程过渡")
		}
		back := append([]uint32{px()}, uploadColorLoop(tt, px)...)
		if tt.FrameRequested() {
			t.Fatal("关闭按钮移出过渡超过预期帧仍未停稳")
		}
		if got := back[len(back)-1]; got != before {
			t.Errorf("关闭按钮移出终态=%06x，want %06x", got, before)
		}
		if !containsOtherThan(back, final, before) {
			t.Errorf("关闭按钮移出应经过中间色：samples=%06x", back)
		}
	})

	t.Run("switch background", func(t *testing.T) {
		tt := newImagePreviewMotionTester(t)
		defer tt.Close()
		btn, ok := tt.AccessByRole(ui.RoleButton, "下一个")
		if !ok {
			t.Fatal("找不到下一个按钮")
		}
		x := int(btn.Bounds.X) + 5
		y := int(btn.Bounds.Y + btn.Bounds.H/2)
		px := func() uint32 { return uiuxPx(tt.Image(), float32(x), float32(y)) }
		before := px()
		if before != 0x858585 {
			t.Fatalf("下一个按钮纯背景=%06x，want #858585", before)
		}
		tt.MoveTo(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
		tt.Frame()
		if !tt.FrameRequested() {
			t.Fatal("下一个按钮 hover 应启动 300ms 背景色过渡并请求帧")
		}
		samples := append([]uint32{px()}, uploadColorLoop(tt, px)...)
		if tt.FrameRequested() {
			t.Fatal("下一个按钮 hover 过渡超过预期帧仍未停稳")
		}
		final := samples[len(samples)-1]
		if final != 0x7f7f7f {
			t.Errorf("下一个按钮 hover 终态=%06x，want #7f7f7f", final)
		}
		if !containsOtherThan(samples, before, final) {
			t.Errorf("下一个按钮 hover 应经过中间色：before=%06x samples=%06x", before, samples)
		}
		tt.MoveTo(ui.Point{X: 4, Y: 4})
		tt.Frame()
		if !tt.FrameRequested() {
			t.Fatal("下一个按钮 hover 移出应启动回程过渡")
		}
		back := append([]uint32{px()}, uploadColorLoop(tt, px)...)
		if tt.FrameRequested() {
			t.Fatal("下一个按钮移出过渡超过预期帧仍未停稳")
		}
		if got := back[len(back)-1]; got != before {
			t.Errorf("下一个按钮移出终态=%06x，want %06x", got, before)
		}
		if !containsOtherThan(back, final, before) {
			t.Errorf("下一个按钮移出应经过中间色：samples=%06x", back)
		}
	})

	t.Run("zoom tool opacity", func(t *testing.T) {
		tt := newImagePreviewMotionTester(t)
		defer tt.Close()
		btn, ok := tt.AccessByRole(ui.RoleButton, "放大")
		if !ok {
			t.Fatal("找不到放大工具")
		}
		x := int(btn.Bounds.X + btn.Bounds.W/2)
		y := int(btn.Bounds.Y + btn.Bounds.H/2)
		px := func() uint32 { return uiuxPx(tt.Image(), float32(x), float32(y)) }
		before := px()
		if before != 0xc7c7c7 {
			t.Fatalf("放大工具图标=%06x，want #c7c7c7", before)
		}
		tt.MoveTo(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
		tt.Frame()
		if !tt.FrameRequested() {
			t.Fatal("放大工具 hover 应启动 300ms opacity 过渡并请求帧")
		}
		samples := append([]uint32{px()}, uploadColorLoop(tt, px)...)
		if tt.FrameRequested() {
			t.Fatal("放大工具 hover 过渡超过预期帧仍未停稳")
		}
		final := samples[len(samples)-1]
		if final != 0xdcdcdc {
			t.Errorf("放大工具 hover 终态=%06x，want #dcdcdc（opacity .85）", final)
		}
		if !containsOtherThan(samples, before, final) {
			t.Errorf("放大工具 hover 应经过中间 opacity：before=%06x samples=%06x", before, samples)
		}
		tt.MoveTo(ui.Point{X: 4, Y: 4})
		tt.Frame()
		if !tt.FrameRequested() {
			t.Fatal("放大工具移出应启动 opacity 回程过渡")
		}
		back := append([]uint32{px()}, uploadColorLoop(tt, px)...)
		if tt.FrameRequested() {
			t.Fatal("放大工具移出过渡超过预期帧仍未停稳")
		}
		if got := back[len(back)-1]; got != before {
			t.Errorf("放大工具移出终态=%06x，want %06x", got, before)
		}
		if !containsOtherThan(back, final, before) {
			t.Errorf("放大工具移出应经过中间 opacity：samples=%06x", back)
		}
	})
}
