package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// TestUIUXCardHoverBorderCSSEase：antd 6.7.2 card/style/index.js:253-259 的
// `.ant-card-hoverable` 声明 `transition: box-shadow 200ms, border-color
// 200ms`，未写 timing-function → CSS 默认 ease。此前本库用
// internal.MotionMid()（200ms antd motionEaseInOut），与 Tag 同类的曲线偏差：
// 96ms 采样时下边框红通道旧 progress≈.80（EaseAntdInOut(.64)=.821），
// CSS ease 应为 .910。本测试以初始图扫描到的底边框像素量该曲线。
func TestUIUXCardHoverBorderCSSEase(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
			ant.Card("悬停查看", func() { ant.Paragraph("说明") }, ant.CardHoverable())
		})
	}, 300, 200)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	before := tt.Image()
	var sampleX, sampleY int
	found := false
	// hover 前无阴影，底边框是一条连续的 colorBorderSecondary(#f0f0f0)
	// 横线；从底向上找第一条长 run 并取其中点，避开四角圆弧。
	for y := before.Bounds().Dy() - 1; y >= 0 && !found; y-- {
		runStart, run := -1, 0
		for x := 0; x < before.Bounds().Dx(); x++ {
			c := before.RGBAAt(x, y)
			if c.R == 240 && c.G == 240 && c.B == 240 {
				if run == 0 {
					runStart = x
				}
				run++
				if run >= 120 {
					sampleX, sampleY = runStart+run/2, y
					found = true
					break
				}
			} else {
				run = 0
			}
		}
	}
	if !found {
		t.Fatal("找不到 Card 底边框的 #f0f0f0 长横线，无法采样过渡曲线")
	}
	beforeC := before.RGBAAt(sampleX, sampleY)
	if beforeC.R != 240 || beforeC.G != 240 || beforeC.B != 240 {
		t.Fatalf("Card 底边框初始色=%v，want #f0f0f0", beforeC)
	}
	if tt.FrameRequested() {
		t.Fatal("静止 Card 不应请求帧")
	}
	if err := tt.Hover("悬停查看"); err != nil {
		t.Fatalf("悬停 Card 失败：%v", err)
	}
	if !tt.FrameRequested() {
		t.Fatal("CardHoverable hover 应启动 200ms Shadow/Colors 过渡")
	}
	tt.Advance(96 * time.Millisecond)
	midC := tt.Image().RGBAAt(sampleX, sampleY)
	if !tt.FrameRequested() {
		t.Fatal("CardHoverable hover 96ms 时应仍在 200ms 过渡中")
	}
	tt.Advance(204 * time.Millisecond)
	finalC := tt.Image().RGBAAt(sampleX, sampleY)
	if tt.FrameRequested() {
		t.Fatal("CardHoverable hover 300ms 后仍请求帧")
	}
	if finalC.R != 255 || finalC.G != 255 || finalC.B != 255 {
		t.Errorf("CardHoverable hover 底边框终态=%v，want transparent 后露白 #ffffff", finalC)
	}
	if midC.R == beforeC.R || midC.R == finalC.R {
		t.Fatalf("CardHoverable hover 应走中间色：before=%v mid=%v final=%v", beforeC, midC, finalC)
	}
	got := inputMotionProgress(beforeC.R, midC.R, finalC.R)
	want := float64(internal.EaseCSS(0.64))
	t.Logf("Card border 96ms R: before=%d mid=%d final=%d progress=%.3f want CSS ease=%.3f",
		beforeC.R, midC.R, finalC.R, got, want)
	if inputMotionAbs(got-want) > 0.04 {
		t.Errorf("CardHoverable 96ms 进度=%.3f，want CSS ease %.3f（旧 EaseAntdInOut 约 .821）", got, want)
	}
	tt.Advance(16 * time.Millisecond)
	if tt.FrameRequested() {
		t.Fatal("CardHoverable hover 停稳后不应再请求帧")
	}
}
