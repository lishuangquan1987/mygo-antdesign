package ant_test

import (
	"image"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// uiuxRingPx 在圆心(cx,cy)、半径r的环上按“12点为0°、顺时针为正”的度数取样。
func uiuxRingPx(img *image.RGBA, cx, cy, r float32, deg float64) uint32 {
	a := deg * math.Pi / 180
	x := cx + r*float32(math.Sin(a))
	y := cy - r*float32(math.Cos(a))
	return uiuxPx(img, float32(math.Round(float64(x))), float32(math.Round(float64(y))))
}

func uiuxCircleStepsShot(t *testing.T, value float64, opts ...ant.ProgressOption) (*image.RGBA, *ui.Tester) {
	t.Helper()
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
			base := []ant.ProgressOption{ant.ProgressShowText(false)}
			ant.ProgressCircle(value, append(base, opts...)...)
		})
	}, 240, 240)
	tt.Frame()
	tt.Frame()
	return uiuxCopy(tt.Image()), tt
}

// TestUIUXProgressCircleSteps：ProgressCircle 消费既有 ProgressSteps(n)，对齐
// rc-progress 1.1.0 getStepStokeList：n 个等角弧、butt端帽、step 尾扣 gap
// （默认2个100-viewBox单位，120px圆≈2.4 DIP），不画连续整圈 rail；前
// round(n×percent/100) 段点亮，否则用可见 rail 色（FillSecondary，未传
// railColor 时采用可读轨道而非 antd 6.7.2 的 defaultColor 上游回退）。
func TestUIUXProgressCircleSteps(t *testing.T) {
	red := s.RGB(230, 60, 40)
	blue := s.RGB(120, 160, 220)
	redRGB, blueRGB := uiuxColorRGB(red), uiuxColorRGB(blue)
	var bgRGB, accentRGB, successRGB uint32
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		th := ui.Current().Theme()
		bgRGB = uiuxColorRGB(th.Background)
		accentRGB = uiuxColorRGB(th.Accent)
		successRGB = uiuxColorRGB(th.Success)
		ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
			ant.ProgressCircle(50, ant.ProgressSteps(4), ant.ProgressStrokeColor(red), ant.ProgressRailColor(blue), ant.ProgressShowText(false))
		})
	}, 240, 240)
	tt.Frame()
	img := uiuxCopy(tt.Image())
	const cx, cy, radius = 84, 84, 57
	for _, tc := range []struct {
		deg  float64
		want uint32
		name string
	}{
		{45, redRGB, "段0中心点亮"}, {135, redRGB, "段1中心点亮"},
		{225, blueRGB, "段2中心未亮"}, {315, blueRGB, "段3中心未亮"},
		{1, redRGB, "段0起点"},
		// 每段从 i×90° 起，弧尾扣 gap≈2.41°：88.8/178.8/268.8/358.8 应露背景。
		{88.8, bgRGB, "段0尾 gap"}, {178.8, bgRGB, "段1尾 gap"},
		{268.8, bgRGB, "段2尾 gap"}, {358.8, bgRGB, "段3尾 gap"},
	} {
		got := uiuxRingPx(img, cx, cy, radius, tc.deg)
		if got != tc.want {
			t.Errorf("%s（%.1f°）颜色=#%06x，want #%06x", tc.name, tc.deg, got, tc.want)
		}
	}
	if progressColorCount(img, redRGB) == 0 || progressColorCount(img, blueRGB) == 0 {
		t.Error("Circle steps 应同时有主色点亮段与可见轨道段")
	}
	if progressColorCount(img, successRGB) != 0 {
		t.Error("未传 ProgressSuccess 的 steps 不应出现成功色")
	}
	tt.Close()

	// 静态四分段的目标值取整边界：12→0、13→1、62→2、62.5→3（.5向上）、
	// 87.5→4（全亮）；每行按四个90°段中心采样。
	for _, tc := range []struct {
		value float64
		lit   int
	}{{12, 0}, {13, 1}, {62, 2}, {62.5, 3}, {87.5, 4}} {
		img, tt := uiuxCircleStepsShot(t, tc.value,
			ant.ProgressSteps(4), ant.ProgressStrokeColor(red), ant.ProgressRailColor(blue))
		for i := 0; i < 4; i++ {
			got := uiuxRingPx(img, cx, cy, radius, float64(45+i*90))
			want := blueRGB
			if i < tc.lit {
				want = redRGB
			}
			if got != want {
				t.Errorf("value=%.1f 段%d颜色=#%06x，want #%06x（应为%d段亮）", tc.value, i, got, want, tc.lit)
			}
		}
		tt.Close()
	}

	// 默认 railColor 必须是可读的 FillSecondary（不是点亮色）。
	var defaultRail uint32
	ttDefaultRail := ui.NewTester(func() {
		ant.Apply(ant.Light())
		defaultRail = uiuxColorRGB(internal.FillSecondary(ui.Current().Theme()))
		ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
			ant.ProgressCircle(50, ant.ProgressSteps(4), ant.ProgressShowText(false))
		})
	}, 240, 240)
	ttDefaultRail.Frame()
	defaultRailImg := uiuxCopy(ttDefaultRail.Image())
	if got := uiuxRingPx(defaultRailImg, cx, cy, radius, 225); got != defaultRail {
		t.Errorf("默认未点亮段=#%06x，want FillSecondary #%06x（应可辨于主色 #%06x）", got, defaultRail, accentRGB)
	}
	if got := uiuxRingPx(defaultRailImg, cx, cy, radius, 45); got != accentRGB {
		t.Errorf("默认点亮段=#%06x，want Accent #%06x", got, accentRGB)
	}
	ttDefaultRail.Close()
}

// TestUIUXProgressCircleStepsGap：默认按 antd gap=2 折算为2.4 DIP；显式
// GapDIP(2.4) 与默认逐字节一致；GapDIP(0) 无间隔、GapDIP(6) 间隔更大（红+
// 蓝纯色像素依次减少），负数按0。线形 Steps 和未启用 steps 的 Circle
// 忽略 gap。
func TestUIUXProgressCircleStepsGap(t *testing.T) {
	red := s.RGB(230, 60, 40)
	blue := s.RGB(120, 160, 220)
	redRGB, blueRGB := uiuxColorRGB(red), uiuxColorRGB(blue)
	colored := func(img *image.RGBA) int {
		return progressColorCount(img, redRGB) + progressColorCount(img, blueRGB)
	}
	shot := func(opts ...ant.ProgressOption) *image.RGBA {
		img, tt := uiuxCircleStepsShot(t, 50, opts...)
		tt.Close()
		return img
	}
	common := []ant.ProgressOption{ant.ProgressSteps(4), ant.ProgressStrokeColor(red), ant.ProgressRailColor(blue)}
	def := shot(common...)
	two := shot(append(append([]ant.ProgressOption{}, common...), ant.ProgressStepsGapDIP(2.4))...)
	zero := shot(append(append([]ant.ProgressOption{}, common...), ant.ProgressStepsGapDIP(0))...)
	six := shot(append(append([]ant.ProgressOption{}, common...), ant.ProgressStepsGapDIP(6))...)
	neg := shot(append(append([]ant.ProgressOption{}, common...), ant.ProgressStepsGapDIP(-5))...)
	n0, n2, n6 := colored(zero), colored(def), colored(six)
	t.Logf("colored pixels gap0=%d default(2.4 DIP)=%d gap6DIP=%d", n0, n2, n6)
	if n0 <= n2 || n2 <= n6 {
		t.Errorf("gap 应越大彩色弧像素越少: gap0=%d default2=%d gap6=%d", n0, n2, n6)
	}
	if !uiuxSameRGBA(def, two) {
		t.Error("未传 ProgressStepsGapDIP 应与显式 GapDIP(2.4) 一致")
	}
	if !uiuxSameRGBA(zero, neg) {
		t.Error("ProgressStepsGapDIP 负数应按0处理")
	}
	// 每个 gap 中点仍露背景：GapDIP(6) 时约6px ≈ 6.03° gap。
	const cx, cy, radius = 84, 84, 57
	var bg uint32
	ttBG := ui.NewTester(func() {
		ant.Apply(ant.Light())
		bg = uiuxColorRGB(ui.Current().Theme().Background)
	}, 40, 40)
	ttBG.Frame()
	ttBG.Close()
	if got := uiuxRingPx(six, cx, cy, radius, 180-3.0); got != bg {
		t.Errorf("GapDIP(6) 的 gap 中点(177°)应露背景 #%06x，实际 #%06x", bg, got)
	}

	// 线形 steps 忽略 ProgressStepsGapDIP；连续 Circle 也忽略 gap 设置。
	line := func(gap bool) *image.RGBA {
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
				opts := []ant.ProgressOption{ant.ProgressSteps(5), ant.ProgressStrokeColor(red), ant.ProgressRailColor(blue), ant.ProgressShowText(false)}
				if gap {
					opts = append(opts, ant.ProgressStepsGapDIP(6))
				}
				ant.Progress(50, opts...).Style(s.Width(s.Fill))
			})
		}, 300, 200)
		tt.Frame()
		img := uiuxCopy(tt.Image())
		tt.Close()
		return img
	}
	if !uiuxSameRGBA(line(false), line(true)) {
		t.Error("线形 ProgressSteps 应忽略 ProgressStepsGapDIP")
	}
	cont := func(gap bool) *image.RGBA {
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
				opts := []ant.ProgressOption{ant.ProgressShowText(false)}
				if gap {
					opts = append(opts, ant.ProgressStepsGapDIP(6))
				}
				ant.ProgressCircle(50, opts...)
			})
		}, 240, 240)
		tt.Frame()
		img := uiuxCopy(tt.Image())
		tt.Close()
		return img
	}
	if !uiuxSameRGBA(cont(false), cont(true)) {
		t.Error("未启用 ProgressSteps 的 Circle 应忽略 ProgressStepsGapDIP")
	}
}

// TestUIUXProgressCircleStepsDynamic：ProgressValue 12→75 时点亮数按目标值即时
// 改为3段，颜色按 antd .circle-path 的 300ms ease 过渡（80ms 中间色、380ms
// 稳定）；段弧角度不变，未变亮段保持 rail。随后回到12同样反向过渡。
func TestUIUXProgressCircleStepsDynamic(t *testing.T) {
	red := s.RGB(230, 60, 40)
	blue := s.RGB(120, 160, 220)
	redRGB, blueRGB := uiuxColorRGB(red), uiuxColorRGB(blue)
	value := ui.NewSignal(float64(12))
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
			ant.ProgressCircle(0, ant.ProgressValue(value), ant.ProgressSteps(4),
				ant.ProgressStrokeColor(red), ant.ProgressRailColor(blue), ant.ProgressShowText(false))
		})
	}, 240, 240)
	tt.Frame()
	tt.Frame()
	const cx, cy, radius = 84, 84, 57
	if got := uiuxRingPx(uiuxCopy(tt.Image()), cx, cy, radius, 45); got != blueRGB {
		t.Errorf("初始12%%四段应全 rail，段0=#%06x", got)
	}
	value.Set(75)
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	mid := uiuxCopy(tt.Image())
	for i := 0; i < 3; i++ {
		got := uiuxRingPx(mid, cx, cy, radius, float64(45+i*90))
		if got == redRGB || got == blueRGB {
			t.Errorf("80ms 新点亮段%d应处于 rail→active 中间色，实际 #%06x", i, got)
		}
	}
	if got := uiuxRingPx(mid, cx, cy, radius, 315); got != blueRGB {
		t.Errorf("75%%时第4段仍未点亮应保持 rail，实际 #%06x", got)
	}
	tt.Advance(340 * time.Millisecond)
	tt.Frame()
	final := uiuxCopy(tt.Image())
	for i := 0; i < 4; i++ {
		got := uiuxRingPx(final, cx, cy, radius, float64(45+i*90))
		want := blueRGB
		if i < 3 {
			want = redRGB
		}
		if got != want {
			t.Errorf("75%%稳定后段%d=#%06x，want #%06x", i, got, want)
		}
	}
	// 回到12：前三段应反向过渡回 rail。
	value.Set(12)
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	backMid := uiuxRingPx(uiuxCopy(tt.Image()), cx, cy, radius, 45)
	if backMid == redRGB || backMid == blueRGB {
		t.Errorf("反向回落80ms段0应为中间色，实际 #%06x", backMid)
	}
	tt.Advance(340 * time.Millisecond)
	tt.Frame()
	back := uiuxCopy(tt.Image())
	for i := 0; i < 4; i++ {
		if got := uiuxRingPx(back, cx, cy, radius, float64(45+i*90)); got != blueRGB {
			t.Errorf("回到12%%后段%d=#%06x，want rail #%06x", i, got, blueRGB)
		}
	}
	tt.Close()
}

// TestUIUXProgressCircleStepsSuccess：antd Circle 的 steps 分支把
// percentArray[1]（value-successPercent）交给 rc，不画成功弧也不用成功色。
// 60%+Success30%+steps4 → round(4×30/100)=1段主色；20%+Success30% → 0段，
// 全部 rail。点亮颜色随各段自身状态。
func TestUIUXProgressCircleStepsSuccess(t *testing.T) {
	blue := s.RGB(120, 160, 220)
	blueRGB := uiuxColorRGB(blue)
	var accent, success uint32
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		th := ui.Current().Theme()
		accent, success = uiuxColorRGB(th.Accent), uiuxColorRGB(th.Success)
		ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
			ant.ProgressCircle(60, ant.ProgressSuccess(30), ant.ProgressSteps(4),
				ant.ProgressRailColor(blue), ant.ProgressShowText(false))
		})
	}, 240, 240)
	tt.Frame()
	img := uiuxCopy(tt.Image())
	const cx, cy, radius = 84, 84, 57
	if got := uiuxRingPx(img, cx, cy, radius, 45); got != accent {
		t.Errorf("60/30 steps4 段0=#%06x，want Accent #%06x", got, accent)
	}
	for _, deg := range []float64{135, 225, 315} {
		if got := uiuxRingPx(img, cx, cy, radius, deg); got != blueRGB {
			t.Errorf("60/30 steps4 剩余段 %.0f°=#%06x，want rail #%06x", deg, got, blueRGB)
		}
	}
	if progressColorCount(img, success) != 0 {
		t.Error("Circle steps + ProgressSuccess 不应绘成功绿弧")
	}
	tt.Close()

	var acc2, suc2 uint32
	tt2 := ui.NewTester(func() {
		ant.Apply(ant.Light())
		th := ui.Current().Theme()
		acc2, suc2 = uiuxColorRGB(th.Accent), uiuxColorRGB(th.Success)
		ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
			ant.ProgressCircle(20, ant.ProgressSuccess(30), ant.ProgressSteps(4),
				ant.ProgressRailColor(blue), ant.ProgressShowText(false))
		})
	}, 240, 240)
	tt2.Frame()
	img2 := uiuxCopy(tt2.Image())
	for _, deg := range []float64{45, 135, 225, 315} {
		if got := uiuxRingPx(img2, cx, cy, radius, deg); got != blueRGB {
			t.Errorf("20/30 steps4 剩余为0应全 rail，%.0f°=#%06x", deg, got)
		}
	}
	if progressColorCount(img2, acc2) != 0 || progressColorCount(img2, suc2) != 0 {
		t.Error("20/30 steps4 不应有主色或 success 弧")
	}
	tt2.Close()
}
