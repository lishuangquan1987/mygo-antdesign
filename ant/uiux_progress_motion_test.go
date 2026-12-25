package ant_test

import (
	"fmt"
	"image"
	"math"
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

// progressColorBounds 返回给定纯色像素的包围盒，用于定位填充轨道的
// 左右/上下边界（内嵌文字会把单行纯色切成多段，不能用最长连续段）。
func progressColorBounds(img *image.RGBA, color uint32) (image.Rectangle, bool) {
	var box image.Rectangle
	found := false
	for yy := 0; yy < img.Bounds().Dy(); yy++ {
		for xx := 0; xx < img.Bounds().Dx(); xx++ {
			if uiuxPx(img, float32(xx), float32(yy)) != color {
				continue
			}
			pt := image.Pt(xx, yy)
			if !found {
				box = image.Rectangle{Min: pt, Max: pt.Add(image.Pt(1, 1))}
				found = true
			} else {
				box = box.Union(image.Rectangle{Min: pt, Max: pt.Add(image.Pt(1, 1))})
			}
		}
	}
	return box, found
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

// TestUIUXProgressPercentPosition：antd Progress 的 percentPosition 有
// align(start/center/end) × type(outer/inner)。outer 的 start 在轨道前、
// end 在轨道后、center 把数值放在轨道下方居中（Column，gap 4px）；inner
// 把白色百分比放进填充轨道并按 align 对齐，success 也仍显示百分比。
// ProgressHeight 可加高轨道（antd 文档的内嵌示例配 20px 高）。
func TestUIUXProgressPercentPosition(t *testing.T) {
	const boxWidth, boxHeight, origin = 480, 180, 24
	accent := uint32(0)
	render := func(value float64, opts ...ant.ProgressOption) (*ui.Tester, image.Rectangle, ui.Rect) {
		t.Helper()
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			accent = uiuxColorRGB(ui.Current().Theme().Accent)
			ui.Column().Style(s.Width(s.Fill), s.Padding(origin)).Children(func() {
				ant.Progress(value, opts...).Style(s.Width(s.Fill))
			})
		}, boxWidth, boxHeight)
		tt.Frame()
		tt.Frame()
		bb, ok := progressColorBounds(uiuxCopy(tt.Image()), accent)
		if !ok {
			tt.Close()
			t.Fatal("Progress 未找到主色填充")
		}
		text, ok := tt.Find("41%")
		if !ok {
			text, ok = tt.Find("51%")
		}
		if !ok {
			tt.Close()
			t.Fatal("Progress 未找到百分比文字")
		}
		return tt, bb, text
	}

	// start + outer：数值在左、轨道在右。
	tt, bb, text := render(41, ant.ProgressPercentPosition(ant.ProgressAlignStart, ant.ProgressPositionOuter))
	t.Logf("outer start: text=%+v fill=%v", text, bb)
	if text.X > origin+1 || bb.Min.X < int(text.X+text.W) {
		t.Errorf("start outer 数值应在轨道左侧: text=%+v fill=%v", text, bb)
	}
	tt.Close()

	// center + outer：数值在轨道下方并水平居中。
	tt, bb, text = render(41, ant.ProgressPercentPosition(ant.ProgressAlignCenter, ant.ProgressPositionOuter))
	textMid := text.X + text.W/2
	centerX := float32(boxWidth) / 2
	t.Logf("outer center: text=%+v fill=%v textMid=%.1f progressMid=%.1f", text, bb, textMid, centerX)
	if text.Y <= float32(bb.Max.Y) {
		t.Errorf("center outer 数值应在轨道下方: text.y=%.1f fill.bottom=%d", text.Y, bb.Max.Y)
	}
	if textMid < centerX-2 || textMid > centerX+2 {
		t.Errorf("center outer 数值未水平居中: textMid=%.1f progressMid=%.1f", textMid, centerX)
	}
	tt.Close()

	// inner + center：白字在填充轨道内、沿填充区居中；轨道高度 20。
	tt, bb, text = render(51,
		ant.ProgressPercentPosition(ant.ProgressAlignCenter, ant.ProgressPositionInner),
		ant.ProgressHeight(5),
	)
	textMid = text.X + text.W/2
	fillMid := float32(bb.Min.X+bb.Max.X) / 2
	t.Logf("inner center: text=%+v fill=%v textMid=%.1f fillMid=%.1f", text, bb, textMid, fillMid)
	if bb.Dy() != 20 {
		t.Errorf("ProgressHeight(5) 轨道高=%d，want 20", bb.Dy())
	}
	if text.X < float32(bb.Min.X) || text.X+text.W > float32(bb.Max.X) {
		t.Errorf("inner 文字未落在填充轨道内: text=%+v fill=%v", text, bb)
	}
	if textMid < fillMid-2 || textMid > fillMid+2 {
		t.Errorf("inner center 未沿填充轨道居中: textMid=%.1f fillMid=%.1f", textMid, fillMid)
	}
	if text.Y < float32(bb.Min.Y)-1 || text.Y+text.H > float32(bb.Max.Y)+1 {
		t.Errorf("inner 文字未垂直居中在填充轨道: text=%.1f..%.1f fill=%d..%d", text.Y, text.Y+text.H, bb.Min.Y, bb.Max.Y)
	}
	white := 0
	for yy := bb.Min.Y + 3; yy < bb.Max.Y-2; yy++ {
		for xx := bb.Min.X + 8; xx < bb.Max.X-7; xx++ {
			r, g, b, _ := tt.Image().At(xx, yy).RGBA()
			if r > 0x8000 && g > 0x8000 && b > 0x8000 {
				white++
			}
		}
	}
	if white == 0 {
		t.Fatal("inner 百分比不是白色文字")
	}
	t.Logf("inner white-like pixels=%d", white)
	tt.Close()

	// inner + start / end：文字沿填充区左/右对齐，padding-inline 4px。
	tt, bb, text = render(51,
		ant.ProgressPercentPosition(ant.ProgressAlignStart, ant.ProgressPositionInner),
		ant.ProgressHeight(5),
	)
	t.Logf("inner start: text=%+v fill=%v", text, bb)
	if math.Abs(float64(text.X-(float32(bb.Min.X)+4))) > 1.5 {
		t.Errorf("inner start 文字 x=%.1f，want 填充左界+4px=%.1f", text.X, float32(bb.Min.X)+4)
	}
	tt.Close()
	tt, bb, text = render(51,
		ant.ProgressPercentPosition(ant.ProgressAlignEnd, ant.ProgressPositionInner),
		ant.ProgressHeight(5),
	)
	t.Logf("inner end: text=%+v fill=%v", text, bb)
	if math.Abs(float64((text.X+text.W)-(float32(bb.Max.X)-4))) > 1.5 {
		t.Errorf("inner end 文字右界=%.1f，want 填充右界-4px=%.1f", text.X+text.W, float32(bb.Max.X)-4)
	}
	tt.Close()

	// inner 即使 success 也显示百分比而不是状态徽标；Circle 的共享 Text 分支
	// 同理（但 Circle 忽略布局/高度，不影响这里对文字切换的断言）。
	var success ui.Element
	tt = ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Padding(origin)).Children(func() {
			success = ant.Progress(100,
				ant.ProgressPercentPosition(ant.ProgressAlignCenter, ant.ProgressPositionInner),
				ant.ProgressHeight(5),
			)
		})
	}, boxWidth, boxHeight)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("100%") {
		t.Error("inner success 应以百分比文字代替状态徽标")
	}
	if success.ID() == 0 {
		t.Error("inner success Progress 未构建")
	}
	tt.Close()

	// antd 的 info-position 文档还展示 percent=0 的 inner center：进度为 0
	// 时仍要能读到「0%」，不能被 0 宽填充裁掉。
	tt = ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Padding(origin)).Children(func() {
			ant.Progress(0,
				ant.ProgressPercentPosition(ant.ProgressAlignCenter, ant.ProgressPositionInner),
				ant.ProgressHeight(5),
			).Style(s.Width(s.Fill))
		})
	}, boxWidth, boxHeight)
	tt.Frame()
	tt.Frame()
	zeroText, ok := tt.Find("0%")
	if !ok {
		t.Fatal("inner center 在 percent=0 时缺少 0% 文字")
	}
	bb0, ok := progressColorBounds(uiuxCopy(tt.Image()), accent)
	t.Logf("inner center at 0%%: text=%+v fill=%v found=%v", zeroText, bb0, ok)
	if zeroText.W <= 1 || zeroText.X < origin || zeroText.X+zeroText.W > boxWidth-origin {
		t.Errorf("inner center 的 0%% 文字被裁掉或越界: %+v", zeroText)
	}
	tt.Close()

	// Circle 的 antd 共享 Text 分支：inner 时 success 也改为百分比，但
	// ProgressHeight / align 只属于 line，环形进度不改变布局。
	tt = ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.ProgressCircle(100,
			ant.ProgressPercentPosition(ant.ProgressAlignStart, ant.ProgressPositionInner),
		)
	}, 220, 220)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("100%") {
		t.Error("Circle 配 inner 时 success 应显示 100% 而非勾图标")
	}
	tt.Close()
}

// TestUIUXProgressPercentPositionDynamic：内嵌百分比随 ProgressValue 的
// 300ms 宽度动画移动（文字即时换为目标值，但位置随填充中心/边缘过渡），
// 而不是只在静态值下正确。外层 center 与 start 的布局由静态用例覆盖。
func TestUIUXProgressPercentPositionDynamic(t *testing.T) {
	const width, height, origin = 480, 180, 24
	value := ui.NewSignal(float64(20))
	accent := uint32(0)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		accent = uiuxColorRGB(ui.Current().Theme().Accent)
		ui.Column().Style(s.Width(s.Fill), s.Padding(origin)).Children(func() {
			ant.Progress(0,
				ant.ProgressValue(value),
				ant.ProgressPercentPosition(ant.ProgressAlignCenter, ant.ProgressPositionInner),
				ant.ProgressHeight(5),
			).Style(s.Width(s.Fill))
		})
	}, width, height)
	tt.Frame()
	tt.Frame()
	center := func(label string, img *image.RGBA) (float32, image.Rectangle) {
		t.Helper()
		text, ok := tt.Find(label)
		if !ok {
			t.Fatalf("缺少内嵌百分比 %q", label)
		}
		bb, ok := progressColorBounds(img, accent)
		if !ok {
			t.Fatalf("%s 未找到填充", label)
		}
		if text.X < float32(bb.Min.X) || text.X+text.W > float32(bb.Max.X) {
			t.Errorf("%s 文字未落在填充内: text=%+v fill=%v", label, text, bb)
		}
		return (float32(bb.Min.X) + float32(bb.Max.X)) / 2, bb
	}
	initial := uiuxCopy(tt.Image())
	midX0, _ := center("20%", initial)
	value.Set(70)
	tt.Frame()
	if !tt.HasText("70%") {
		t.Fatal("ProgressValue 更新后内嵌文字未立即变为 70%")
	}
	if !tt.Animating() {
		t.Fatal("内嵌百分比模式未启动 300ms 填充宽度过渡")
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	mid80 := uiuxCopy(tt.Image())
	midX80, _ := center("70%", mid80)
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	final := uiuxCopy(tt.Image())
	finalX, _ := center("70%", final)
	t.Logf("inner fill center: 20%%=%.1f 70%%@80ms=%.1f 70%%=%.1f", midX0, midX80, finalX)
	if midX80 <= midX0+2 || midX80 >= finalX-2 {
		t.Errorf("80ms 内嵌文字应随填充移动在旧/新中心之间: %.1f -> %.1f -> %.1f", midX0, midX80, finalX)
	}
	if tt.Animating() {
		t.Error("内嵌百分比宽度过渡 300ms 后仍请求帧")
	}
	tt.Close()
}

// TestUIUXProgressFormat：antd 的 format 模板。传了自定义模板后，即使
// success / error 也显示该文字（线形外置文字颜色跟随状态，不再切徽标）；
// 默认模板的取整/钳制规则不变。inner 的最小宽度要用自定义文案实测（0% 时
// 仍能完整读到较长文案）；Circle 与 ProgressValue 动态更新同步使用模板。
func TestUIUXProgressFormat(t *testing.T) {
	const width, height, origin = 480, 260, 24
	var success, danger uint32
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		success = uiuxColorRGB(ui.Current().Theme().Success)
		danger = uiuxColorRGB(ui.Current().Theme().Danger)
		ui.Column().Style(s.Width(s.Fill), s.Padding(origin), s.Gap(8)).Children(func() {
			ant.Progress(68.4, ant.ProgressFormat(func(p int) string {
				return fmt.Sprintf("%d pts", p)
			})).Style(s.Width(s.Fill))
			ant.Progress(100, ant.ProgressFormat(func(p int) string {
				return fmt.Sprintf("done %d", p)
			})).Style(s.Width(s.Fill))
			ant.Progress(68, ant.ProgressFormat(func(p int) string {
				return fmt.Sprintf("bad %d", p)
			}), ant.ProgressStatus(ant.StatusError)).Style(s.Width(s.Fill))
		})
	}, width, height)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("68 pts") {
		t.Fatal("ProgressFormat 未使用自定义文字（68.4 应按既有规则取整为 68）")
	}
	if tt.HasText("68%") {
		t.Fatal("ProgressFormat 生效后仍显示默认 68% 文案")
	}
	successText, ok := tt.Find("done 100")
	if !ok {
		t.Fatal("format 下 success 未显示模板文字")
	}
	if badText, ok := tt.Find("bad 68"); !ok {
		t.Fatal("format 下 error 未显示模板文字")
	} else if danger == 0 {
		t.Fatal("Danger 主题色未取到")
	} else {
		dangerPixels := progressColorInRect(tt.Image(), danger, badText)
		t.Logf("format danger text %+v pure-danger pixels=%d", badText, dangerPixels)
		if dangerPixels == 0 {
			t.Error("format 下 error 外置文字未跟随状态错误色")
		}
	}
	successPixels := progressColorInRect(tt.Image(), success, successText)
	t.Logf("format success text %+v pure-success pixels=%d", successText, successPixels)
	if successPixels == 0 {
		t.Error("format 下 success 外置文字未跟随状态成功色")
	}
	if tt.HasText("100%") {
		t.Error("format 下 success 仍同时显示默认 100% 文案")
	}
	tt.Close()

	// inner 的最小宽度用最长自定义文案实测；percent=0 时仍完整可读。
	var accent uint32
	tt = ui.NewTester(func() {
		ant.Apply(ant.Light())
		accent = uiuxColorRGB(ui.Current().Theme().Accent)
		ui.Column().Style(s.Width(s.Fill), s.Padding(origin)).Children(func() {
			ant.Progress(0,
				ant.ProgressPercentPosition(ant.ProgressAlignCenter, ant.ProgressPositionInner),
				ant.ProgressHeight(5),
				ant.ProgressFormat(func(p int) string { return fmt.Sprintf("%d points remaining", p) }),
			).Style(s.Width(s.Fill))
		})
	}, width, 160)
	tt.Frame()
	tt.Frame()
	long, ok := tt.Find("0 points remaining")
	if !ok {
		t.Fatal("inner + ProgressFormat 未显示自定义长文案")
	}
	bb, _ := progressColorBounds(uiuxCopy(tt.Image()), accent)
	t.Logf("inner format at 0%%: text=%+v fill=%v", long, bb)
	if long.W <= 40 || long.X < float32(bb.Min.X) || long.X+long.W > float32(bb.Max.X) {
		t.Errorf("inner 最小宽度未按自定义文字扩到能容纳文案: text=%+v fill=%v", long, bb)
	}
	tt.Close()

	// Circle success 有自定义模板时走文字分支，不再画勾图标。
	tt = ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.ProgressCircle(100, ant.ProgressFormat(func(p int) string { return fmt.Sprintf("done %d", p) }))
	}, 220, 220)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("done 100") {
		t.Error("Circle + ProgressFormat 的 success 未显示模板文字")
	}
	tt.Close()

	// ProgressValue 改变目标值时，format 收到新值并即时重建文字。
	value := ui.NewSignal(float64(20))
	tt = ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Padding(origin)).Children(func() {
			ant.Progress(0, ant.ProgressValue(value),
				ant.ProgressFormat(func(p int) string { return fmt.Sprintf("%d pts", p) }),
			).Style(s.Width(s.Fill))
		})
	}, width, 140)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("20 pts") {
		t.Fatal("ProgressValue+format 初始文案应为 20 pts")
	}
	value.Set(70)
	tt.Frame()
	if !tt.HasText("70 pts") {
		t.Fatal("ProgressValue 变更后 format 未即时使用 70")
	}
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if tt.Animating() {
		t.Error("ProgressFormat 不应让静态目标值动画持续")
	}
	tt.Close()
}

// progressColorInRect 统计给定文字矩形内与目标色完全相同的像素，用于验证
// 自定义 format 的状态色仍由主题语义色驱动。
func progressColorInRect(img *image.RGBA, color uint32, r ui.Rect) int {
	n := 0
	x0, y0 := int(r.X), int(r.Y)
	x1, y1 := int(r.X+r.W)+1, int(r.Y+r.H)+1
	for yy := y0; yy < y1 && yy < img.Bounds().Dy(); yy++ {
		for xx := x0; xx < x1 && xx < img.Bounds().Dx(); xx++ {
			if xx >= 0 && yy >= 0 && uiuxPx(img, float32(xx), float32(yy)) == color {
				n++
			}
		}
	}
	return n
}

// TestUIUXProgressCustomColors：antd strokeColor / railColor 的实色子集。
// 自定义填充覆盖 default/success/error 状态色、连续/Steps/Circle 都生效；
// railColor 改未完成轨道（含 Steps 未点亮段/Circle rail）。inner 线形配浅
// 自定义填充时 antd 的 indicator-bright 用黑色45%文字，深填充仍用白字。
func TestUIUXProgressCustomColors(t *testing.T) {
	const width, height, origin = 480, 140, 24
	fill := s.Hex("#7c3aed")
	rail := s.Hex("#e9d5ff")
	fillRGB := uiuxColorRGB(fill)
	railRGB := uiuxColorRGB(rail)

	// 连续线形：填充/未完成轨道都用自定义色；40% 填充宽度仍按 432px 轨道。
	var accentRGB uint32
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		accentRGB = uiuxColorRGB(ui.Current().Theme().Accent)
		ui.Column().Style(s.Width(s.Fill), s.Padding(origin)).Children(func() {
			ant.Progress(40, ant.ProgressStrokeColor(fill), ant.ProgressRailColor(rail)).Style(s.Width(s.Fill))
		})
	}, width, height)
	tt.Frame()
	tt.Frame()
	img := uiuxCopy(tt.Image())
	bb, ok := progressColorBounds(img, fillRGB)
	if !ok {
		t.Fatal("ProgressStrokeColor 未绘制自定义填充")
	}
	railBB, railOK := progressColorBounds(img, railRGB)
	if !railOK || railBB.Dy() == 0 {
		t.Fatal("ProgressRailColor 未绘制自定义轨道")
	}
	t.Logf("custom color spans: fill=%v rail=%v", bb, railBB)
	trackSpan := railBB.Max.X - bb.Min.X + 1 // fill+rail 的完整轨道（扣除右侧文字/间距）
	if ratio := float64(bb.Dx()) / float64(trackSpan); math.Abs(ratio-0.40) > 0.02 {
		t.Errorf("40%% 自定义填充占轨道%.3f（宽%d / 轨道%d），want≈.40", ratio, bb.Dx(), trackSpan)
	}
	if railBB.Min.X < bb.Max.X {
		t.Errorf("自定义 rail 应在已完成填充之后: fill=%v rail=%v", bb, railBB)
	}
	midY := (bb.Min.Y + bb.Max.Y) / 2
	if got := uiuxPx(img, float32(bb.Min.X+4), float32(midY)); got != fillRGB {
		t.Errorf("填充取样=%06x，want 自定义 fill %06x", got, fillRGB)
	}
	if got := uiuxPx(img, float32(railBB.Max.X-10), float32(midY)); got != railRGB {
		t.Errorf("未完成轨道取样=%06x，want 自定义 rail %06x", got, railRGB)
	}
	if progressColorCount(img, accentRGB) != 0 {
		t.Error("显式自定义色后仍残留主题 Accent 像素")
	}
	tt.Close()

	// 自定义 strokeColor 覆盖自动 success 状态色（填充不看状态）。
	tt = ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Padding(origin)).Children(func() {
			ant.Progress(100, ant.ProgressStrokeColor(fill)).Style(s.Width(s.Fill))
		})
	}, width, height)
	tt.Frame()
	tt.Frame()
	if _, ok := progressColorBounds(uiuxCopy(tt.Image()), fillRGB); !ok {
		t.Error("value=100 自动 success 时自定义 strokeColor 未覆盖成功绿")
	}
	tt.Close()

	// Steps：点亮段用 strokeColor，未点亮段用 railColor。
	tt = ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Padding(origin)).Children(func() {
			ant.Progress(60, ant.ProgressSteps(5), ant.ProgressStrokeColor(fill), ant.ProgressRailColor(rail)).Style(s.Width(s.Fill))
		})
	}, width, height)
	tt.Frame()
	tt.Frame()
	stepsImg := uiuxCopy(tt.Image())
	if progressColorCount(stepsImg, fillRGB) == 0 {
		t.Error("ProgressSteps 点亮段未用自定义 strokeColor")
	}
	if progressColorCount(stepsImg, railRGB) == 0 {
		t.Error("ProgressSteps 未点亮段未用自定义 railColor")
	}
	tt.Close()

	// Circle：进度弧用自定义 strokeColor，底轨用 railColor。
	tt = ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Padding(origin)).Children(func() {
			ant.ProgressCircle(40, ant.ProgressStrokeColor(fill), ant.ProgressRailColor(rail))
		})
	}, 240, 240)
	tt.Frame()
	tt.Frame()
	circleImg := uiuxCopy(tt.Image())
	if progressColorCount(circleImg, fillRGB) == 0 {
		t.Error("ProgressCircle 进度弧未用自定义 strokeColor")
	}
	if progressColorCount(circleImg, railRGB) == 0 {
		t.Error("ProgressCircle 底轨未用自定义 railColor")
	}
	tt.Close()

	// inner + 浅色自定义填充：文字改深色（indicator-bright），保证可读。
	bright := s.Hex("#B7EB8F")
	brightRGB := uiuxColorRGB(bright)
	tt = ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Padding(origin)).Children(func() {
			ant.Progress(60,
				ant.ProgressPercentPosition(ant.ProgressAlignCenter, ant.ProgressPositionInner),
				ant.ProgressHeight(5),
				ant.ProgressStrokeColor(bright),
			).Style(s.Width(s.Fill))
		})
	}, width, 160)
	tt.Frame()
	tt.Frame()
	brightImg := uiuxCopy(tt.Image())
	text, ok := tt.Find("60%")
	if !ok {
		t.Fatal("浅色 inner 未显示百分比")
	}
	darkPixels, lightPixels := 0, 0
	for yy := int(text.Y - 1); yy < int(text.Y+text.H)+1; yy++ {
		for xx := int(text.X - 1); xx < int(text.X+text.W)+1; xx++ {
			r, g, b, _ := brightImg.At(xx, yy).RGBA()
			r8, g8, b8 := r>>8, g>>8, b>>8
			if r8 < 160 && g8 < 180 && b8 < 140 {
				darkPixels++
			}
			if r8 > 235 && g8 > 235 && b8 > 235 {
				lightPixels++
			}
		}
	}
	if _, ok := progressColorBounds(brightImg, brightRGB); !ok {
		t.Fatal("浅色自定义填充未绘制")
	}
	t.Logf("bright inner pixels: dark=%d white-like=%d", darkPixels, lightPixels)
	if darkPixels == 0 {
		t.Errorf("浅色自定义轨道上的 inner 应用黑色45%%文字: dark=%d white=%d", darkPixels, lightPixels)
	}
	tt.Close()

	// 深色自定义填充仍用白字（#001342 的亮度低于 half）。
	dark := s.Hex("#001342")
	tt = ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Padding(origin)).Children(func() {
			ant.Progress(60,
				ant.ProgressPercentPosition(ant.ProgressAlignCenter, ant.ProgressPositionInner),
				ant.ProgressHeight(5),
				ant.ProgressStrokeColor(dark),
			).Style(s.Width(s.Fill))
		})
	}, width, 160)
	tt.Frame()
	tt.Frame()
	text, ok = tt.Find("60%")
	if !ok {
		t.Fatal("深色 inner 未显示百分比")
	}
	whitePixels := 0
	for yy := int(text.Y - 1); yy < int(text.Y+text.H)+1; yy++ {
		for xx := int(text.X - 1); xx < int(text.X+text.W)+1; xx++ {
			r, g, b, _ := tt.Image().At(xx, yy).RGBA()
			if r>>8 > 200 && g>>8 > 200 && b>>8 > 200 {
				whitePixels++
			}
		}
	}
	if whitePixels == 0 {
		t.Error("深色自定义填充上的 inner 未保持白字")
	}
	tt.Close()
}

// TestUIUXProgressSuccessSegment：antd 6.7.2 Line 的 success track 嵌套在
// 当前完成 track 内：Progress(60, ProgressSuccess(30)) 的绿色段宽度是 60%
// 填充的 30%（整条轨道 18%），蓝段继续到 60%。ProgressValue 动画中绿色段
// 随当前填充按比例伸缩；默认主题 Success 可用 ProgressSuccessColor 覆盖；
// Steps 不使用 success（antd Steps 只画 steps-item），保持既有分段外观。
func TestUIUXProgressSuccessSegment(t *testing.T) {
	const width, height, origin = 480, 140, 24
	var accent, success uint32
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		accent = uiuxColorRGB(ui.Current().Theme().Accent)
		success = uiuxColorRGB(ui.Current().Theme().Success)
		ui.Column().Style(s.Width(s.Fill), s.Padding(origin)).Children(func() {
			ant.Progress(60, ant.ProgressSuccess(30)).Style(s.Width(s.Fill))
		})
	}, 480, height)
	tt.Frame()
	tt.Frame()
	img := uiuxCopy(tt.Image())
	green, ok := progressColorBounds(img, success)
	if !ok {
		t.Fatal("ProgressSuccess(30) 未绘制成功色段")
	}
	blue, ok := progressColorBounds(img, accent)
	if !ok {
		t.Fatal("ProgressSuccess 未保留剩余主色填充")
	}
	filled := blue.Max.X - green.Min.X + 1
	t.Logf("success segment: green=%v blue=%v filled=%d green/fill=%.3f（whole-track≈18%%）", green, blue, filled, float64(green.Dx())/float64(filled))
	if green.Dx() < 64 || green.Dx() > 75 {
		t.Errorf("绿色段纯色宽=%d，want≈71（轨道宽≈395 × 60%% × 30%%）", green.Dx())
	}
	if ratio := float64(green.Dx()) / float64(filled); math.Abs(ratio-0.30) > 0.02 {
		t.Errorf("success 绿色段应占当前填充约30%%（整条轨道≈18%%），实际 %.3f", ratio)
	}
	if green.Min.X >= blue.Min.X {
		t.Errorf("绿色段应在填充左端、剩余蓝段在其右: green=%v blue=%v", green, blue)
	}
	tt.Close()

	// 动态填充：success 段宽度随 60→80% 的填充动画按比例伸缩。
	value := ui.NewSignal(float64(60))
	tt = ui.NewTester(func() {
		ant.Apply(ant.Light())
		accent = uiuxColorRGB(ui.Current().Theme().Accent)
		success = uiuxColorRGB(ui.Current().Theme().Success)
		ui.Column().Style(s.Width(s.Fill), s.Padding(origin)).Children(func() {
			ant.Progress(0,
				ant.ProgressValue(value),
				ant.ProgressSuccess(30),
			).Style(s.Width(s.Fill))
		})
	}, 480, height)
	tt.Frame()
	tt.Frame()
	greenWidth := func(img *image.RGBA) (int, int) {
		g, ok := progressColorBounds(img, success)
		b, ok2 := progressColorBounds(img, accent)
		if !ok || !ok2 {
			t.Fatal("动态 success 段/填充缺少纯色像素")
		}
		return g.Dx(), b.Max.X - g.Min.X + 1
	}
	g60, total60 := greenWidth(uiuxCopy(tt.Image()))
	value.Set(80)
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	gMid, totalMid := greenWidth(uiuxCopy(tt.Image()))
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	g80, total80 := greenWidth(uiuxCopy(tt.Image()))
	t.Logf("dynamic success widths: 60%%=%d/%d mid80=%d/%d 80%%=%d/%d", g60, total60, gMid, totalMid, g80, total80)
	if g80 <= g60 || gMid <= g60 || gMid >= g80 {
		t.Errorf("success 段未随填充动画按比例伸缩: 60=%d mid=%d 80=%d", g60, gMid, g80)
	}
	if math.Abs(float64(g80)/float64(total80)-0.30) > 0.02 {
		t.Errorf("80%% 终态 success 应仍占当前填充≈30%%: %d/%d", g80, total80)
	}
	tt.Close()

	// 自定义 success.strokeColor 覆盖默认成功绿。
	custom := s.Hex("#fa541c")
	customRGB := uiuxColorRGB(custom)
	tt = ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Padding(origin)).Children(func() {
			ant.Progress(60,
				ant.ProgressSuccess(30),
				ant.ProgressSuccessColor(custom),
			).Style(s.Width(s.Fill))
		})
	}, 480, height)
	tt.Frame()
	tt.Frame()
	if progressColorCount(uiuxCopy(tt.Image()), customRGB) == 0 {
		t.Error("ProgressSuccessColor 未覆盖成功段默认绿色")
	}
	tt.Close()

	// Steps 不渲染 success 轨（与 antd Steps 不使用 success 一致）。
	tt = ui.NewTester(func() {
		ant.Apply(ant.Light())
		success = uiuxColorRGB(ui.Current().Theme().Success)
		ui.Column().Style(s.Width(s.Fill), s.Padding(origin)).Children(func() {
			ant.Progress(60, ant.ProgressSteps(5), ant.ProgressSuccess(30)).Style(s.Width(s.Fill))
		})
	}, 480, height)
	tt.Frame()
	tt.Frame()
	if progressColorCount(uiuxCopy(tt.Image()), success) != 0 {
		t.Error("Steps 不应叠加 success track（antd Steps 不支持 success）")
	}
	tt.Close()
}

// TestUIUXProgressCircleSuccess：Circle 与 Line 的 success 语义不同。antd
// 6.7.2 的 Circle 走 @rc-component/progress 的 getPercentage，把
// [successPercent, percent-successPercent] 画成从12点开始的绝对弧；成功弧
// 在前，剩余弧从 success% 继续到 percent%，圆帽处成功色在上。验证弧位置、
// ProgressValue 动态伸展、自定义 success 色，以及 success>percent 时只画
// 成功弧（与 rc-progress 一致）。
func TestUIUXProgressCircleSuccess(t *testing.T) {
	var accent, success uint32
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		accent = uiuxColorRGB(ui.Current().Theme().Accent)
		success = uiuxColorRGB(ui.Current().Theme().Success)
		ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
			ant.ProgressCircle(60, ant.ProgressSuccess(30))
		})
	}, 240, 240)
	tt.Frame()
	tt.Frame()
	img := uiuxCopy(tt.Image())
	title, ok := tt.Find("60%")
	if !ok {
		t.Fatal("Circle success 未显示中心百分比")
	}
	cx, cy := float64(title.X+title.W/2), float64(title.Y+title.H/2)
	ringHas := func(img *image.RGBA, deg float64, color uint32) bool {
		a := deg * math.Pi / 180
		px := int(math.Round(cx + 57*math.Sin(a)))
		py := int(math.Round(cy - 57*math.Cos(a)))
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				if uiuxPx(img, float32(px+dx), float32(py+dy)) == color {
					return true
				}
			}
		}
		return false
	}
	t.Logf("Circle success ring center=(%.1f,%.1f)", cx, cy)
	if !ringHas(img, 20, success) {
		t.Error("Circle 的 0→30% 弧段（顶部顺时针约20°）应为成功色")
	}
	if !ringHas(img, 120, accent) || !ringHas(img, 180, accent) {
		t.Error("Circle 的 30→60% 剩余弧段（约120°/180°）应为主色")
	}
	if ringHas(img, 270, accent) || ringHas(img, 270, success) {
		t.Error("Circle 的 60% 以外区域不应有填充色（左/下区域应露底轨）")
	}
	tt.Close()

	// ProgressValue 60→80：成功弧固定0→30%，剩余弧从30向80平滑延长。
	value := ui.NewSignal(float64(60))
	tt = ui.NewTester(func() {
		ant.Apply(ant.Light())
		accent = uiuxColorRGB(ui.Current().Theme().Accent)
		success = uiuxColorRGB(ui.Current().Theme().Success)
		ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
			ant.ProgressCircle(0, ant.ProgressValue(value), ant.ProgressSuccess(30))
		})
	}, 240, 240)
	tt.Frame()
	tt.Frame()
	a0 := progressColorCount(uiuxCopy(tt.Image()), accent)
	s0 := progressColorCount(uiuxCopy(tt.Image()), success)
	value.Set(80)
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	aMid := progressColorCount(uiuxCopy(tt.Image()), accent)
	sMid := progressColorCount(uiuxCopy(tt.Image()), success)
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	a80 := progressColorCount(uiuxCopy(tt.Image()), accent)
	s80 := progressColorCount(uiuxCopy(tt.Image()), success)
	t.Logf("Circle success dynamic accent=%d→%d→%d success=%d→%d→%d", a0, aMid, a80, s0, sMid, s80)
	if a0 <= 0 || aMid <= a0 || aMid >= a80 {
		t.Errorf("Circle 剩余弧未按 ProgressValue 动画延长: accent 60=%d mid=%d 80=%d", a0, aMid, a80)
	}
	if s0 == 0 || s0 != s80 || s0 != sMid {
		t.Errorf("Circle 成功弧应固定0→30%%: %d→%d→%d", s0, sMid, s80)
	}
	tt.Close()

	// 自定义 success.strokeColor 作用于 Circle 成功弧。
	custom := s.Hex("#fa541c")
	customRGB := uiuxColorRGB(custom)
	tt = ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
			ant.ProgressCircle(60, ant.ProgressSuccess(30), ant.ProgressSuccessColor(custom))
		})
	}, 240, 240)
	tt.Frame()
	tt.Frame()
	if progressColorCount(uiuxCopy(tt.Image()), customRGB) == 0 {
		t.Error("Circle 的 ProgressSuccessColor 未绘制自定义成功弧")
	}
	tt.Close()

	// rc-progress getPercentage：[30, max(20-30,0)] = [30,0]，只看到0→30%
	// 的成功弧（不因整体percent小于success而裁掉成功弧）。
	tt = ui.NewTester(func() {
		ant.Apply(ant.Light())
		accent = uiuxColorRGB(ui.Current().Theme().Accent)
		success = uiuxColorRGB(ui.Current().Theme().Success)
		ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
			ant.ProgressCircle(20, ant.ProgressSuccess(30))
		})
	}, 240, 240)
	tt.Frame()
	tt.Frame()
	small := uiuxCopy(tt.Image())
	if progressColorCount(small, success) == 0 {
		t.Error("Circle success>percent 时仍应画 success 绝对弧")
	}
	if progressColorCount(small, accent) != 0 {
		t.Error("Circle success>percent 时剩余弧长度应为0")
	}
	tt.Close()
}
