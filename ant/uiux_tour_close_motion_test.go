package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// TestUIUXTourCloseColorAndGeometry：antd 6.7.2 tour/style/index.js:65-87
// 的 `.ant-tour-close` 与普通 Button 的 text 变体不同：尺寸 closeBtnSize =
// fontSize × lineHeight（14×1.5715≈22，非 Small 按钮的 24）；初始
// colorIcon、hover colorIconHover + colorBgTextHover（#f0f0f0）、active
// colorBgTextActive（#d9d9d9）；color/background-color 为 200ms，未写
// timing-function → CSS 默认 ease。此前本库直接复用 ButtonText()/Size(Small)：
// 24×24、初始正文深色、hover 背景仅 FillTertiary #f5f5f5、200ms easeInOut。
func TestUIUXTourCloseColorAndGeometry(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.Button("背景按钮", ant.OnClick(func() {}))
			ant.Tour(open, []ant.TourStep{{Title: "欢迎", Description: "第一步"}})
		})
	}, 800, 500)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	open.Set(true)
	tt.Frame()
	for i := 0; i < 80 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
	if tt.FrameRequested() {
		t.Fatal("Tour 入场超过预期帧仍未停稳")
	}
	btn, ok := tt.AccessByRole(ui.RoleButton, ant.DefaultLocale().Close)
	if !ok {
		t.Fatal("找不到 Tour 关闭按钮")
	}
	b := btn.Bounds
	if b.W < 21.9 || b.W > 22.11 || b.H < 21.9 || b.H > 22.11 {
		t.Fatalf("Tour 关闭按钮 bounds=%+v，want antd closeBtnSize 14×1.5715≈22×22", b)
	}
	center := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	bgPoint := ui.Point{X: b.X + 3, Y: b.Y + b.H/2}
	bg := func() uint32 { return uiuxPx(tt.Image(), bgPoint.X, bgPoint.Y) }
	minSum := func() int { return uploadMinRGBSum(tt.Image(), b) }
	redAt := func() uint8 { return tt.Image().RGBAAt(int(bgPoint.X), int(bgPoint.Y)).R }
	beforeBg, beforeMin, beforeR := bg(), minSum(), redAt()
	if beforeBg != 0xffffff {
		t.Fatalf("Tour 关闭按钮初始背景=%06x，want ffffff", beforeBg)
	}
	if beforeMin < 395 || beforeMin > 445 {
		t.Fatalf("Tour 关闭按钮初始最深色 minSum=%d，want colorIcon/TextTertiary（旧 ButtonText 正文色约 123）", beforeMin)
	}
	if tt.FrameRequested() {
		t.Fatal("静止 Tour 关闭按钮不应请求帧")
	}
	tt.MoveTo(center)
	if !tt.FrameRequested() {
		t.Fatal("Tour 关闭按钮 hover 应启动 200ms 颜色过渡")
	}
	tt.Advance(96 * time.Millisecond)
	midBg, midMin, midR := bg(), minSum(), redAt()
	if !tt.FrameRequested() {
		t.Fatal("Tour 关闭按钮 hover 96ms 时应仍在 200ms 过渡中")
	}
	tt.Advance(204 * time.Millisecond)
	finalBg, finalMin, finalR := bg(), minSum(), redAt()
	if tt.FrameRequested() {
		t.Fatal("Tour 关闭按钮 hover 300ms 后仍请求帧")
	}
	if finalBg != 0xf0f0f0 {
		t.Errorf("Tour 关闭按钮 hover 背景=%06x，want colorBgTextHover f0f0f0（旧 FillTertiary f5f5f5）", finalBg)
	}
	if finalMin >= beforeMin || finalMin > 160 {
		t.Errorf("Tour 关闭按钮 hover 最深色 minSum=%d（初始 %d），want colorIconHover 附近约 117", finalMin, beforeMin)
	}
	if midBg == beforeBg || midBg == 0xf0f0f0 || midMin == beforeMin || midMin == finalMin {
		t.Fatalf("Tour 关闭按钮 hover 应走中间色：bg %06x→%06x→%06x minSum %d→%d→%d",
			beforeBg, midBg, finalBg, beforeMin, midMin, finalMin)
	}
	got := inputMotionProgress(beforeR, midR, finalR)
	want := float64(internal.EaseCSS(0.64))
	t.Logf("Tour close 96ms R: before=%d mid=%d final=%d progress=%.3f want CSS ease=%.3f",
		beforeR, midR, finalR, got, want)
	if inputMotionAbs(got-want) > 0.04 {
		t.Errorf("Tour 关闭按钮 96ms 进度=%.3f，want CSS ease %.3f（旧 EaseAntdInOut 约 .80）", got, want)
	}
	// antd &:active 只改背景 colorBgTextActive（色不变）；按下与取消按下
	// 都走同一条 200ms CSS ease，取消后指针仍在按钮上 → 回 hover 色。
	tt.Press(center, 0)
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Tour 关闭按钮按下应启动 colorBgTextActive 背景过渡")
	}
	pressBg := []uint32{bg()}
	for i := 0; i < 24 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		pressBg = append(pressBg, bg())
	}
	if tt.FrameRequested() {
		t.Fatal("Tour 关闭按钮按下过渡超过预期帧仍未停稳")
	}
	if got := pressBg[len(pressBg)-1]; got != 0xd9d9d9 {
		t.Errorf("Tour 关闭按钮按下背景=%06x，want colorBgTextActive / Fill d9d9d9", got)
	}
	if !containsOtherThan(pressBg, 0xf0f0f0, 0xd9d9d9) {
		t.Fatalf("Tour 关闭按钮按下应经过中间背景色：%06x", pressBg)
	}
	tt.CancelPress()
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Tour 关闭按钮取消按下应启动回 hover 背景色的过渡")
	}
	releaseBg := []uint32{bg()}
	for i := 0; i < 24 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		releaseBg = append(releaseBg, bg())
	}
	if tt.FrameRequested() {
		t.Fatal("Tour 关闭按钮取消按下过渡超过预期帧仍未停稳")
	}
	if got := releaseBg[len(releaseBg)-1]; got != 0xf0f0f0 {
		t.Errorf("Tour 关闭按钮取消按下后背景=%06x，want 回 hover f0f0f0", got)
	}
	if !containsOtherThan(releaseBg, 0xd9d9d9, 0xf0f0f0) {
		t.Fatalf("Tour 关闭按钮取消按下应经过中间背景色：%06x", releaseBg)
	}
	tt.Advance(16 * time.Millisecond)
	if tt.FrameRequested() {
		t.Fatal("Tour 关闭按钮 hover 停稳后不应再请求帧")
	}
}
