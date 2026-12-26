package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// TestUIUXBadgeProcessingRingCSSEaseInOut：antd 6.7.2 badge/style/index.js:188-191
// 的 .ant-badge-status-processing::after 动画为 badgeProcessingDuration 1.2s、
// animationTimingFunction: 'ease-in-out'（CSS 关键字 cubic-bezier(.42,0,.58,1)），
// antStatusProcessing keyframes 从 scale(.8)/opacity .5 到 scale(2.4)/opacity 0。
// 本库 display.go::BadgeStatus 的 scale/fade 两个 Keyframes 原用 MyGo 三次方
// ui.EaseInOut（t=.24 时 .0553，CSS ease-in-out .1188；t=.32 时 .1311 vs .2135）。
func TestUIUXBadgeProcessingRingCSSEaseInOut(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Row().Style(s.Padding(8)).Children(func() {
			ant.BadgeStatus(ant.BadgeStatusProcessing, "部署中")
		})
	}, 240, 40)
	defer tt.Close()
	tt.Frame()
	text, ok := tt.Find("部署中")
	if !ok {
		t.Fatal("找不到 processing 徽标文案")
	}
	// 只扫文本左缘之前的 dot/圆环区域（text.X=22；x<21 避开文字抗锯齿）。
	ring := func() (changed, sumDef int) {
		img := uiuxCopy(tt.Image())
		bg := img.RGBAAt(2, 2)
		for y := 0; y < 40; y++ {
			for x := 0; x < int(text.X)-1; x++ {
				p := img.RGBAAt(x, y)
				d := int(bg.R) - int(p.R) + int(bg.G) - int(p.G) + int(bg.B) - int(p.B)
				if d > 9 {
					changed++
					sumDef += d
				}
			}
		}
		return changed, sumDef
	}
	c0, s0 := ring()
	if c0 == 0 || s0 == 0 {
		t.Fatal("processing 徽标初始未画 dot/脉冲圆环")
	}
	if !tt.FrameRequested() {
		t.Fatal("processing 状态应持续请求帧")
	}
	// 用与探针相同的逐 96ms 推进：Tester.Advance 一次跨度较大与分次 96ms
	// 的帧时点略有差别，前者会少算末帧。
	for i := 0; i < 3; i++ {
		tt.Advance(96 * time.Millisecond)
		if !tt.FrameRequested() {
			t.Fatal("processing 脉冲 96ms 步进时仍应请求帧")
		}
	}
	c288, s288 := ring()
	if !tt.FrameRequested() {
		t.Fatal("processing 脉冲 288ms 时仍应请求帧")
	}
	tt.Advance(96 * time.Millisecond)
	c384, s384 := ring()
	if !tt.FrameRequested() {
		t.Fatal("processing 脉冲 384ms 时仍应请求帧")
	}
	want24 := float64(internal.EaseInOutCSS(0.24))
	want32 := float64(internal.EaseInOutCSS(0.32))
	t.Logf("Badge ring changed/sumDef: t0=%d/%d t288=%d/%d t384=%d/%d (CSS ease-in-out .24=%.3f .32=%.3f; old cubic .055/.131 gave 32/10264 and 52/11568)",
		c0, s0, c288, s288, c384, s384, want24, want32)
	if s288 < s0+600 || s384 < s0+1900 {
		t.Errorf("Badge 脉冲扩散 288/384ms 的色差总量=%d/%d，未达 CSS ease-in-out 预期（基线 %d；旧 cubic 为 10264/11568）", s288, s384, s0)
	}
	if c288 < c0+8 || c384 < c0+24 {
		t.Errorf("Badge 圆环像素数 288/384ms=%d/%d，CSS ease-in-out 应明显早于旧 cubic 扩散（基线 %d；旧为 32/52）", c288, c384, c0)
	}
}
