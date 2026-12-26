package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXNumberInputStepHoverHeightMotion：antd 6.7.2
// input-number/style/index.js:205-208 的 input-mode action hover 非 disabled
// 高度 50%→60%，action 的 `transition: all ... linear` 是 200ms linear。
// .actions 为 flex 列、两项 flex:auto，另一项仍 height50%；Edge159 实测
// 100px 容器最终 hovered 54.5469px / sibling 45.4531px（60/110 与 50/110），
// 不是 60/40。MyGo 的 Column 只压缩后一项，故本库用两侧 hover 信号同步
// 驱动高度。360×180、padding24 时 contentH=30：终态 16.363636 / 13.636364。
func TestUIUXNumberInputStepHoverHeightMotion(t *testing.T) {
	v := ui.NewSignal(12.0)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.NumberInput(v, ant.NumberRange(0, 99), ant.AriaLabel("数量"))
		})
	}, 360, 180)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	inc := ux3AllNamed(tt, ant.DefaultLocale().NumberIncrease)[0]
	dec := ux3AllNamed(tt, ant.DefaultLocale().NumberDecrease)[0]
	absf := func(x float32) float32 {
		if x < 0 {
			return -x
		}
		return x
	}
	checkH := func(tag string, got, want float32) {
		t.Helper()
		if absf(got-want) > 0.01 {
			t.Errorf("%s 高度=%.6f，want %.6f", tag, got, want)
		}
	}
	if absf(inc.Bounds.H-15) > 0.01 || absf(dec.Bounds.H-15) > 0.01 {
		t.Fatalf("初始步进按钮高度 inc=%.6f dec=%.6f，want 15/15", inc.Bounds.H, dec.Bounds.H)
	}
	centerInc := ui.Point{X: inc.Bounds.X + inc.Bounds.W/2, Y: inc.Bounds.Y + inc.Bounds.H/2}
	tt.MoveTo(centerInc)
	tt.Frame()
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("NumberInput 上步进按钮 hover 未启动高度过渡")
	}
	tt.Advance(96 * time.Millisecond)
	if !tt.FrameRequested() {
		t.Fatal("NumberInput 上步进按钮 hover 96ms 时应仍在 200ms 高度过渡中")
	}
	incMid := ux3AllNamed(tt, ant.DefaultLocale().NumberIncrease)[0]
	decMid := ux3AllNamed(tt, ant.DefaultLocale().NumberDecrease)[0]
	if absf(incMid.Bounds.H+decMid.Bounds.H-30) > 0.01 {
		t.Errorf("hover 中间帧两按钮高度和=%.6f，应保持内容高 30", incMid.Bounds.H+decMid.Bounds.H)
	}
	logHeight := func(tag string, i, d ui.Rect) {
		t.Helper()
		p := absf((i.H - 15) / (16.363636 - 15))
		sibling := absf((d.H - 15) / (13.636364 - 15))
		t.Logf("%s inc=%.6f dec=%.6f progress=%.3f/%.3f", tag, i.H, d.H, p, sibling)
	}
	logHeight("top hover mid", incMid.Bounds, decMid.Bounds)
	if absf((incMid.Bounds.H-15)/(16.363636-15)-0.64) > 0.05 {
		t.Errorf("上步进按钮 96ms 高度进度=%.3f，want linear 0.64", (incMid.Bounds.H-15)/(16.363636-15))
	}
	for i := 0; i < 40 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("NumberInput 上步进按钮 hover 高度过渡超过预期帧仍未停稳")
	}
	incFin := ux3AllNamed(tt, ant.DefaultLocale().NumberIncrease)[0]
	decFin := ux3AllNamed(tt, ant.DefaultLocale().NumberDecrease)[0]
	logHeight("top hover settled", incFin.Bounds, decFin.Bounds)
	checkH("hover上步进按钮终态", incFin.Bounds.H, 16.363636)
	checkH("hover下步进按钮终态", decFin.Bounds.H, 13.636364)

	// 指针仍在上按钮时到达上界：:hover:not(action-up-disabled) 不再增高，
	// 另一项也不该被已耗尽按钮的 hover 缩到 13.636364（Round108 探针回归）。
	v.Set(99)
	tt.Frame()
	if !tt.FrameRequested() || !tt.Animating() {
		t.Fatal("NumberInput 悬停中耗尽未启动高度回退")
	}
	for i := 0; i < 40 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("NumberInput 悬停中耗尽高度回退超过预期帧仍未停稳")
	}
	incExh := ux3AllNamed(tt, ant.DefaultLocale().NumberIncrease)[0]
	decExh := ux3AllNamed(tt, ant.DefaultLocale().NumberDecrease)[0]
	checkH("悬停中耗尽的上按钮", incExh.Bounds.H, 15)
	checkH("悬停中耗尽的下按钮", decExh.Bounds.H, 15)
	v.Set(12)
	tt.Frame()
	if !tt.FrameRequested() || !tt.Animating() {
		t.Fatal("NumberInput 仍在悬停时恢复可步进未重新应用 hover 高度")
	}
	for i := 0; i < 40 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
	incBack := ux3AllNamed(tt, ant.DefaultLocale().NumberIncrease)[0]
	decBack := ux3AllNamed(tt, ant.DefaultLocale().NumberDecrease)[0]
	checkH("恢复可步进后上按钮", incBack.Bounds.H, 16.363636)
	checkH("恢复可步进后下按钮", decBack.Bounds.H, 13.636364)

	// 移出：两项都走回 15/15；不在文字/背景上做额外断言。
	tt.MoveTo(ui.Point{X: 2, Y: 170})
	tt.Advance(16 * time.Millisecond)
	for i := 0; i < 40 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
	if tt.FrameRequested() {
		t.Fatal("NumberInput 步进按钮移出高度过渡超过预期帧仍未停稳")
	}
	incLeft := ux3AllNamed(tt, ant.DefaultLocale().NumberIncrease)[0]
	decLeft := ux3AllNamed(tt, ant.DefaultLocale().NumberDecrease)[0]
	checkH("移出后上步进按钮", incLeft.Bounds.H, 15)
	checkH("移出后下步进按钮", decLeft.Bounds.H, 15)

	// 下按钮 hover：方向对称，上缩下增（不是只缩最后一项）。
	centerDec := ui.Point{X: decLeft.Bounds.X + decLeft.Bounds.W/2, Y: decLeft.Bounds.Y + decLeft.Bounds.H/2}
	tt.MoveTo(centerDec)
	tt.Frame()
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("NumberInput 下步进按钮 hover 未启动高度过渡")
	}
	tt.Advance(96 * time.Millisecond)
	if !tt.FrameRequested() {
		t.Fatal("NumberInput 下步进按钮 hover 96ms 时应仍在 200ms 高度过渡中")
	}
	incMid = ux3AllNamed(tt, ant.DefaultLocale().NumberIncrease)[0]
	decMid = ux3AllNamed(tt, ant.DefaultLocale().NumberDecrease)[0]
	logHeight("bottom hover mid", incMid.Bounds, decMid.Bounds)
	if absf(incMid.Bounds.H+decMid.Bounds.H-30) > 0.01 {
		t.Errorf("下项 hover 96ms 两按钮高度和=%.6f，应保持内容高 30", incMid.Bounds.H+decMid.Bounds.H)
	}
	if absf((decMid.Bounds.H-15)/(16.363636-15)-0.64) > 0.05 {
		t.Errorf("下步进按钮 96ms 高度进度=%.3f，want linear 0.64", (decMid.Bounds.H-15)/(16.363636-15))
	}
	for i := 0; i < 40 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("NumberInput 下步进按钮 hover 高度过渡超过预期帧仍未停稳")
	}
	incFin = ux3AllNamed(tt, ant.DefaultLocale().NumberIncrease)[0]
	decFin = ux3AllNamed(tt, ant.DefaultLocale().NumberDecrease)[0]
	logHeight("bottom hover settled", incFin.Bounds, decFin.Bounds)
	checkH("hover下步进按钮终态", decFin.Bounds.H, 16.363636)
	checkH("hover上步进按钮终态", incFin.Bounds.H, 13.636364)
	if v.Peek() != 12 {
		t.Errorf("仅 hover 步进按钮不应改值: %v", v.Peek())
	}
}

// TestUIUXNumberInputStepExhaustedSiblingHeightMotion：antd 的 exhausted/disabled
// action 仍 flex:auto 参与 shrink。耗尽项自己不增高，但当另一项 hover 时应按
// 50/110 缩小（contentH30 => 13.636364），而不是固定 half15（否则和超30）。
// v=99 悬停可用的下项、v=0 悬停可用的上项为对称两例；并覆盖值恢复与直接跨项。
func TestUIUXNumberInputStepExhaustedSiblingHeightMotion(t *testing.T) {
	v := ui.NewSignal(99.0)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.NumberInput(v, ant.NumberRange(0, 99), ant.AriaLabel("数量"))
		})
	}, 360, 180)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	absf := func(x float32) float32 {
		if x < 0 {
			return -x
		}
		return x
	}
	checkH := func(tag string, got, want float32) {
		t.Helper()
		if absf(got-want) > 0.01 {
			t.Errorf("%s 高度=%.6f，want %.6f", tag, got, want)
		}
	}
	heights := func() (ui.Rect, ui.Rect) {
		i := ux3AllNamed(tt, ant.DefaultLocale().NumberIncrease)[0]
		d := ux3AllNamed(tt, ant.DefaultLocale().NumberDecrease)[0]
		return i.Bounds, d.Bounds
	}
	settle := func() {
		for i := 0; i < 40 && tt.FrameRequested(); i++ {
			tt.Advance(16 * time.Millisecond)
			tt.Frame()
		}
	}
	checkSum := func(tag string, i, d ui.Rect) {
		t.Helper()
		if absf(i.H+d.H-30) > 0.01 {
			t.Errorf("%s 两按钮高度和=%.6f，应保持 contentH30", tag, i.H+d.H)
		}
	}
	inc, dec := heights()
	checkH("初始耗尽的上按钮", inc.H, 15)
	checkH("初始可步进的下按钮", dec.H, 15)

	// v=99 上项已耗尽；悬停可用的下项 => 上 50/110、下 60/110。
	centerDec := ui.Point{X: dec.X + dec.W/2, Y: dec.Y + dec.H/2}
	tt.MoveTo(centerDec)
	tt.Frame()
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("NumberInput v=99 悬停下项未启动高度过渡")
	}
	settle()
	inc, dec = heights()
	checkH("v=99 悬停下项时耗尽的上项", inc.H, 13.636364)
	checkH("v=99 悬停可用的下项", dec.H, 16.363636)
	checkSum("v=99 悬停下项", inc, dec)

	// 指针不动，值恢复 12：下项仍 hover，上项不再 disabled，维持 50/110 与 60/110。
	v.Set(12)
	tt.Frame()
	settle()
	inc, dec = heights()
	checkH("恢复12后耗尽解除的上项", inc.H, 13.636364)
	checkH("恢复12后仍在悬停的下项", dec.H, 16.363636)

	// 指针仍在下项，v=0 令它自己耗尽：没有有效 hover 增高项，回 15/15。
	v.Set(0)
	tt.Frame()
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("NumberInput 下项悬停中耗尽未启动高度回退")
	}
	settle()
	inc, dec = heights()
	checkH("v=0 自身耗尽的下项", dec.H, 15)
	checkH("v=0 未悬停的上项", inc.H, 15)

	// 指针直接移到可用的上项：上 60/110、已耗尽的下项作 sibling 仍缩到 50/110。
	centerInc := ui.Point{X: inc.X + inc.W/2, Y: inc.Y + inc.H/2}
	tt.MoveTo(centerInc)
	tt.Frame()
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("NumberInput v=0 悬停上项未启动高度过渡")
	}
	settle()
	inc, dec = heights()
	checkH("v=0 悬停可用的上项", inc.H, 16.363636)
	checkH("v=0 悬停可用的上项时耗尽的下项", dec.H, 13.636364)
	checkSum("v=0 悬停上项", inc, dec)

	// 指针不动，值恢复12：两项都可用，上项仍 hover，保持上下 60/110 与 50/110。
	v.Set(12)
	tt.Frame()
	settle()
	inc, dec = heights()
	checkH("恢复12后仍在悬停的上项", inc.H, 16.363636)
	checkH("恢复12后耗尽解除的下项", dec.H, 13.636364)

	// 直接从上项跨到下项（不先移出）：上保留 50/110、下变 60/110。
	centerDec = ui.Point{X: dec.X + dec.W/2, Y: dec.Y + dec.H/2}
	tt.MoveTo(centerDec)
	tt.Frame()
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("NumberInput 直接跨项到下按钮未启动高度过渡")
	}
	settle()
	inc, dec = heights()
	checkH("直接跨项后上按钮", inc.H, 13.636364)
	checkH("直接跨项后下按钮", dec.H, 16.363636)
	if v.Peek() != 12 {
		t.Errorf("仅 hover 跨项不应改值: %v", v.Peek())
	}
}
