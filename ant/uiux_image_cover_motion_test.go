package ant_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// TestUIUXImageCoverHoverCSSEase：antd 6.7.2 image/style/index.js:18-33 的
// `.ant-image-cover` 声明 `transition: opacity 300ms`（motionDurationSlow，
// 未写 timing-function → CSS 默认 ease）；hover / focus-visible 显示 30% 黑
// 遮罩。本库 imageThumb 的遮罩原用 internal.MotionSlow()（300ms
// EaseAntdInOut）驱动同一 Opacity。
func TestUIUXImageCoverHoverCSSEase(t *testing.T) {
	white := display2SolidBitmap(255, 255, 255)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Image(white, ant.ImageWidth(8))
	}, 240, 160)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	r := display2Rect(t, tt, "放大预览")
	cx, cy := int(r.X+r.W/2), int(r.Y+r.H/2)
	sample := func() uint8 { return tt.Image().RGBAAt(cx, cy).R }
	before := sample()
	if tt.FrameRequested() {
		t.Fatal("静止 Image 不应请求帧")
	}
	if err := tt.Hover("放大预览"); err != nil {
		t.Fatalf("悬停 Image 缩略图失败：%v", err)
	}
	if !tt.FrameRequested() {
		t.Fatal("Image hover 应启动 300ms cover opacity 过渡")
	}
	tt.Advance(96 * time.Millisecond)
	mid := sample()
	if !tt.FrameRequested() {
		t.Fatal("Image cover hover 96ms 时应仍在 300ms 过渡中")
	}
	tt.Advance(204 * time.Millisecond)
	final := sample()
	if tt.FrameRequested() {
		t.Fatal("Image cover hover 300ms 后仍请求帧")
	}
	if final >= before || final > 240 {
		t.Fatalf("Image hover 终态未变暗：before=%d final=%d（应 30%% 黑遮罩）", before, final)
	}
	if mid == before || mid == final {
		t.Fatalf("Image cover hover 应走中间透明度：before=%d mid=%d final=%d", before, mid, final)
	}
	got := inputMotionProgress(before, mid, final)
	want := float64(internal.EaseCSS(128.0 / 300.0))
	t.Logf("Image cover center (%d,%d) R: before=%d mid=%d final=%d progress=%.3f want CSS ease=%.3f",
		cx, cy, before, mid, final, got, want)
	if inputMotionAbs(got-want) > 0.04 {
		t.Errorf("Image cover hover 96ms 进度=%.3f，want CSS ease %.3f（旧 EaseAntdInOut 约 .329）", got, want)
	}
	tt.Advance(16 * time.Millisecond)
	if tt.FrameRequested() {
		t.Fatal("Image cover hover 停稳后不应再请求帧")
	}
}
