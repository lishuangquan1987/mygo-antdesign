package ant_test

import (
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// progressColorSpan 返回给定纯色像素的最长水平连续段，用于测量线形填充宽度。
func progressColorSpan(img *image.RGBA, color uint32) (x0, x1, y int, ok bool) {
	best := 0
	for yy := 0; yy < img.Bounds().Dy(); yy++ {
		start := -1
		for xx := 0; xx <= img.Bounds().Dx(); xx++ {
			same := xx < img.Bounds().Dx() && uiuxPx(img, float32(xx), float32(yy)) == color
			if same {
				if start < 0 {
					start = xx
				}
				continue
			}
			if start >= 0 && xx-start > best {
				best = xx - start
				x0, x1, y, ok = start, xx-1, yy, true
			}
			start = -1
		}
	}
	return x0, x1, y, ok
}

// progressColorCount 数全图给定纯色像素，用于确认环形弧长确实推进。
func progressColorCount(img *image.RGBA, color uint32) int {
	n := 0
	for yy := 0; yy < img.Bounds().Dy(); yy++ {
		for xx := 0; xx < img.Bounds().Dx(); xx++ {
			if uiuxPx(img, float32(xx), float32(yy)) == color {
				n++
			}
		}
	}
	return n
}

// TestUIUXMotionProgressLineValue：antd 6.7.2 线形 Progress 的 track 是
// `transition: all 300ms motionEaseInOutCirc`（progress/style/index.js:100-106）。
// ProgressValue 绑定后，滑块从 20→70：目标文字立即变 70%，填充宽度在 80ms
// 处于途中、超过 300ms 到达终态。静态 Progress 仍不建动画。
func TestUIUXMotionProgressLineValue(t *testing.T) {
	value := ui.NewSignal(float64(20))
	var accent uint32
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		accent = uiuxColorRGB(ui.Current().Theme().Accent)
		ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
			ant.Progress(0, ant.ProgressValue(value)).Style(s.Width(s.Fill))
		})
	}, 520, 120)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("20%") {
		t.Fatal("ProgressValue 初始值未显示为 20%")
	}
	if tt.Animating() {
		t.Error("ProgressValue 初值到位时不应仍在播动画")
	}
	initial := uiuxCopy(tt.Image())
	x0, x1, _, ok := progressColorSpan(initial, accent)
	if !ok {
		t.Fatal("20% 进度未找到主色填充")
	}
	w20 := x1 - x0 + 1

	value.Set(70)
	tt.Frame()
	if !tt.HasText("70%") {
		t.Fatal("目标值改为 70 后百分比文字未立即更新")
	}
	if !tt.Animating() {
		t.Fatal("ProgressValue 从 20→70 后未开始宽度过渡")
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	mid := uiuxCopy(tt.Image())
	mx0, mx1, _, ok := progressColorSpan(mid, accent)
	if !ok {
		t.Fatal("80ms 过渡途中未找到主色填充")
	}
	wMid := mx1 - mx0 + 1
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	final := uiuxCopy(tt.Image())
	fx0, fx1, _, ok := progressColorSpan(final, accent)
	if !ok {
		t.Fatal("70% 终态未找到主色填充")
	}
	w70 := fx1 - fx0 + 1
	t.Logf("Progress line fill widths: 20%%=%d 80ms=%d 70%%=%d", w20, wMid, w70)
	if wMid <= w20 || wMid >= w70 {
		t.Errorf("80ms 时宽度应在 20%% 与 70%% 之间：20=%d mid=%d 70=%d", w20, wMid, w70)
	}
	if w70 <= w20*2 {
		t.Errorf("70%% 终态宽度明显不足：20=%d 70=%d", w20, w70)
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if tt.Animating() {
		t.Error("宽度过渡超过 300ms 后仍请求动画帧")
	}
	tt.Close()
}

// TestUIUXMotionProgressLineStatusColor：线形 track 的 all 过渡也包含背景色。
// 自动达成 100% 时：百分比立即换为 success 徽标，填充色在 80ms 介于主色与
// success 绿之间，300ms 后为绿。初值 20% 时同一位置的填充是主色。
func TestUIUXMotionProgressLineStatusColor(t *testing.T) {
	value := ui.NewSignal(float64(20))
	var accent, success uint32
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		accent = uiuxColorRGB(ui.Current().Theme().Accent)
		success = uiuxColorRGB(ui.Current().Theme().Success)
		ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
			ant.Progress(0, ant.ProgressValue(value)).Style(s.Width(s.Fill))
		})
	}, 520, 120)
	tt.Frame()
	tt.Frame()
	initial := uiuxCopy(tt.Image())
	x0, _, y, ok := progressColorSpan(initial, accent)
	if !ok {
		t.Fatal("自动成功态切换前未找到主色填充")
	}
	px, py := x0+6, y
	if got := uiuxPx(initial, float32(px), float32(py)); got != accent {
		t.Fatalf("取样点初始色=%06x，want 主色 %06x", got, accent)
	}

	value.Set(100)
	tt.Frame()
	if tt.HasText("100%") {
		t.Error("自动进入 success 后仍显示 100% 文字，应换成实心圆徽标")
	}
	if !tt.Animating() {
		t.Fatal("自动进入 success 后轨道颜色未开始过渡")
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	mid := uiuxCopy(tt.Image())
	midColor := uiuxPx(mid, float32(px), float32(py))
	if midColor == accent || midColor == success {
		t.Errorf("80ms 时轨道色已硬切：initial=%06x mid=%06x success=%06x", accent, midColor, success)
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	final := uiuxCopy(tt.Image())
	if got := uiuxPx(final, float32(px), float32(py)); got != success {
		t.Errorf("300ms 后轨道色=%06x，want success %06x", got, success)
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if tt.Animating() {
		t.Error("状态色过渡超过 300ms 后仍请求动画帧")
	}
	tt.Close()
}

// TestUIUXMotionProgressCircleValue：环形 Progress 走 antd 依赖的
// @rc-component/progress Circle：stroke-dashoffset/stroke 均 300ms ease。
// 20→70 的弧线在 80ms 位于中间，300ms 后到达更长的终态；中心目标文字即时
// 更新，跨 100 自动切成功图标。
func TestUIUXMotionProgressCircleValue(t *testing.T) {
	value := ui.NewSignal(float64(20))
	var accent uint32
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		accent = uiuxColorRGB(ui.Current().Theme().Accent)
		ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
			ant.ProgressCircle(0, ant.ProgressValue(value))
		})
	}, 240, 180)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("20%") {
		t.Fatal("ProgressCircle 的 ProgressValue 初值未显示为 20%")
	}
	if tt.Animating() {
		t.Error("ProgressCircle 初值到位时不应仍在播动画")
	}
	initial := uiuxCopy(tt.Image())
	c20 := progressColorCount(initial, accent)
	if c20 == 0 {
		t.Fatal("20% 环形进度未找到主色弧线像素")
	}

	value.Set(70)
	tt.Frame()
	if !tt.HasText("70%") {
		t.Fatal("环形目标值改为 70 后中心文字未立即更新")
	}
	if !tt.Animating() {
		t.Fatal("ProgressCircle 从 20→70 后未开始弧线过渡")
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	mid := uiuxCopy(tt.Image())
	cMid := progressColorCount(mid, accent)
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	final := uiuxCopy(tt.Image())
	c70 := progressColorCount(final, accent)
	t.Logf("Progress circle accent pixels: 20%%=%d 80ms=%d 70%%=%d", c20, cMid, c70)
	if cMid <= c20 || cMid >= c70 {
		t.Errorf("80ms 时弧长应在 20%% 与 70%% 之间：20=%d mid=%d 70=%d", c20, cMid, c70)
	}
	if c70 <= c20*2 {
		t.Errorf("70%% 终态弧长明显不足：20=%d 70=%d", c20, c70)
	}
	value.Set(100)
	tt.Frame()
	if tt.HasText("100%") {
		t.Error("环形自动进入 success 后仍显示 100% 文字，应换成勾图标")
	}
	tt.Advance(350 * time.Millisecond)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if tt.Animating() {
		t.Error("环形进度终态超过 300ms 后仍请求动画帧")
	}
	tt.Close()
}

// TestUIUXProgressActiveStripe：antd 线形 status="active" 在 track::after 上
// 循环播放 progressActiveMotionDuration=2.4s 的容器色扫光，0–20% 宽度为 0，
// 20–100% 在 EaseOutQuint 下从左侧展开、透明度 .5→0；ReduceMotion 下不动。
func TestUIUXProgressActiveStripe(t *testing.T) {
	var accent, container uint32
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		accent = uiuxColorRGB(ui.Current().Theme().Accent)
		container = uiuxColorRGB(ui.Current().Theme().Background)
		ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
			ant.Progress(60, ant.ProgressActive()).Style(s.Width(s.Fill))
		})
	}, 520, 120)
	tt.Frame()
	tt.Frame()
	base := uiuxCopy(tt.Image())
	x0, _, y, ok := progressColorSpan(base, accent)
	if !ok {
		t.Fatal("active 线形进度未找到主色填充")
	}
	px := x0 + 6
	if got := uiuxPx(base, float32(px), float32(y)); got != accent {
		t.Fatalf("active t=0 扫光应从 0 宽度开始，取样点=%06x want accent=%06x", got, accent)
	}
	if !tt.FrameRequested() {
		t.Fatal("active 线形进度未持续请求动画帧（infinite 扫光未启动）")
	}
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	lit := uiuxCopy(tt.Image())
	got := uiuxPx(lit, float32(px), float32(y))
	t.Logf("active stripe after 600ms sample=%06x accent=%06x container=%06x", got, accent, container)
	if got == accent || got == container {
		t.Errorf("600ms 扫光未处于中间透明度：sample=%06x accent=%06x container=%06x", got, accent, container)
	}
	tt.Advance(1800 * time.Millisecond)
	tt.Frame()
	if got := uiuxPx(tt.Image(), float32(px), float32(y)); got != accent {
		t.Errorf("2.4s 一个周期后扫光应回到左侧零点：sample=%06x accent=%06x", got, accent)
	}
	tt.Close()

	var accentRM uint32
	trm := ui.NewTester(func() {
		ant.Apply(ant.Light())
		accentRM = uiuxColorRGB(ui.Current().Theme().Accent)
		ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
			ant.Progress(60, ant.ProgressActive()).Style(s.Width(s.Fill))
		})
	}, 520, 120)
	trm.SetReduceMotion(true)
	trm.Frame()
	trm.Frame()
	if trm.FrameRequested() {
		t.Error("ReduceMotion 下 active 扫光仍请求动画帧")
	}
	if _, _, _, ok := progressColorSpan(uiuxCopy(trm.Image()), accentRM); !ok {
		t.Error("ReduceMotion 下 active 填充缺失")
	}
	trm.Close()
}

// TestUIUXProgressSteps：antd Progress steps 默认每段 14×8、间隔 2px，
// current = round(steps × percent /100)，索引 ≤ current-1 的段点亮；remaining
// 用 colorFillSecondary，active 用 defaultColor。绑 ProgressValue 时新增点亮段
// 走 300ms CSS ease 颜色过渡，而不是硬切。
func TestUIUXProgressSteps(t *testing.T) {
	value := ui.NewSignal(float64(60))
	var accent uint32
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		accent = uiuxColorRGB(ui.Current().Theme().Accent)
		ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
			ant.Progress(0, ant.ProgressValue(value), ant.ProgressSteps(5))
		})
	}, 520, 120)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("60%") {
		t.Fatal("ProgressSteps 未显示 60%")
	}
	base := uiuxCopy(tt.Image())
	x0, x1, y, ok := progressColorSpan(base, accent)
	if !ok {
		t.Fatal("ProgressSteps(5) 60% 未找到点亮段")
	}
	if w := x1 - x0 + 1; w != 14 {
		t.Errorf("单个点亮段宽=%d，want 14（antd stepWidth）", w)
	}
	// 第 4 段（索引 3）在 60% 时未点亮；第 5 段（索引 4）在 80% 时仍未点亮。
	firstNew := x0 + 3*(14+2) + 7
	if got := uiuxPx(base, float32(firstNew), float32(y)); got == accent {
		t.Fatal("60% / 5 段时第 4 段不应已点亮")
	}
	value.Set(80)
	tt.Frame()
	if !tt.HasText("80%") {
		t.Fatal("ProgressSteps 目标值 80 后文字未更新")
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	mid := uiuxPx(uiuxCopy(tt.Image()), float32(firstNew), float32(y))
	t.Logf("ProgressSteps segment width=%d firstNewColor=%06x accent=%06x", x1-x0+1, mid, accent)
	if mid == accent {
		t.Error("80ms 时新点亮段已为纯主色（应还在 300ms 过渡途中）")
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	final := uiuxPx(uiuxCopy(tt.Image()), float32(firstNew), float32(y))
	if final != accent {
		t.Errorf("300ms 后第 4 段颜色=%06x，want accent %06x", final, accent)
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if tt.Animating() {
		t.Error("ProgressSteps 颜色过渡超过 300ms 后仍请求帧")
	}
	tt.Close()
}
