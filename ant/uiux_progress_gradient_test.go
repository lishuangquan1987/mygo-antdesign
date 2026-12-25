package ant_test

import (
	"image"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// progressGradientSpan 找出非背景像素最长的水平连续段，即填充块的包围
// 宽（圆角中心行的最长段）。测试把 rail 设为透明，所以填充外即主题底色。
func progressGradientSpan(img *image.RGBA, bg uint32) (x0, x1, y int, ok bool) {
	best := 0
	for yy := 0; yy < img.Bounds().Dy(); yy++ {
		start := -1
		for xx := 0; xx <= img.Bounds().Dx(); xx++ {
			on := xx < img.Bounds().Dx() && uiuxPx(img, float32(xx), float32(yy)) != bg
			if on {
				if start < 0 {
					start = xx
				}
				continue
			}
			if start >= 0 && xx-start > best {
				best, x0, x1, y, ok = xx-start, start, xx-1, yy, true
			}
			start = -1
		}
	}
	return x0, x1, y, ok
}

func progressGradientRGB(c uint32) (r, g, b uint32) {
	return (c >> 16) & 0xff, (c >> 8) & 0xff, c & 0xff
}

func progressGradientAt(img *image.RGBA, x, y int) (r, g, b uint32) {
	return progressGradientRGB(uiuxPx(img, float32(x), float32(y)))
}

// TestUIUXProgressStrokeGradientLine：antd Line 对 object strokeColor 把
// background 设为 linear-gradient(...)，渐变的盒子是 track 填充块自身。
// 40% 的 432px 轨道中填充宽约 172.8px；渐变从填充左界红到右界蓝，中段
// 是插值色，填充右界之后仍是透明 rail（背景）。Angle:90 为从左到右。
func TestUIUXProgressStrokeGradientLine(t *testing.T) {
	const trackW = float32(432)
	tt, theme := progressArrayShot(t, 40,
		ant.ProgressStrokeGradient(ui.LinearGradient{
			From: s.Hex("#ff0000"), To: s.Hex("#0000ff"), Angle: 90,
		}),
		ant.ProgressShowText(false), ant.ProgressRailColor(s.Transparent),
	)
	defer tt.Close()
	img := uiuxCopy(tt.Image())
	bg := uiuxColorRGB(theme.Background)
	x0, x1, y, ok := progressGradientSpan(img, bg)
	if !ok {
		t.Fatal("没找到渐变填充段")
	}
	width := x1 - x0 + 1
	want := float64(trackW) * 0.4
	if diff := float64(width) - want; diff < -2 || diff > 2 {
		t.Errorf("渐变填充宽=%d，want≈%.1f（40%% × 432）", width, want)
	}
	leftR, _, leftB := progressGradientAt(img, x0+4, y)
	midR, _, midB := progressGradientAt(img, (x0+x1)/2, y)
	rightR, _, rightB := progressGradientAt(img, x1-4, y)
	t.Logf("gradient 40%% x=%d..%d y=%d: left rgb=(%d,_,%d) mid=(%d,_,%d) right=(%d,_,%d)", x0, x1, y, leftR, leftB, midR, midB, rightR, rightB)
	if leftR < 200 || leftB > 80 {
		t.Errorf("左端应接近 From 红：rgb R=%d B=%d", leftR, leftB)
	}
	if rightR > 80 || rightB < 190 {
		t.Errorf("右端应接近 To 蓝：rgb R=%d B=%d", rightR, rightB)
	}
	if leftR <= midR || midR <= rightR || leftB >= midB || midB >= rightB {
		t.Errorf("渐变应单调 红→紫→蓝：左(%d,%d) 中(%d,%d) 右(%d,%d)", leftR, leftB, midR, midB, rightR, rightB)
	}
	if px := uiuxPx(img, float32(x1+4), float32(y)); px != bg {
		t.Errorf("填充右界外应为透明 rail/背景 %06x，实际 %06x（渐变可能铺到整条轨道）", bg, px)
	}
}

// TestUIUXProgressStrokeGradientStopsAndCopy：Stops 优先于 From/To（同 antd
// handleGradient 的 rest 分支）；选项调用时复制 Stops，之后改调用方切片
// 不应影响渲染。颜色用绿→黄，和 From/To 的红色明显区分。
func TestUIUXProgressStrokeGradientStopsAndCopy(t *testing.T) {
	green, yellow := s.Hex("#00b050"), s.Hex("#ffe000")
	stops := []ui.GradientStop{{Color: green, At: 0}, {Color: yellow, At: 1}}
	opt := ant.ProgressStrokeGradient(ui.LinearGradient{
		From: s.Hex("#ff0000"), To: s.Hex("#ff0000"), Stops: stops, Angle: 90,
	})
	stops[0].Color = s.Hex("#ff0000")
	tt, theme := progressArrayShot(t, 60, opt,
		ant.ProgressShowText(false), ant.ProgressRailColor(s.Transparent),
	)
	defer tt.Close()
	img := uiuxCopy(tt.Image())
	x0, x1, y, ok := progressGradientSpan(img, uiuxColorRGB(theme.Background))
	if !ok {
		t.Fatal("没找到 Stops 渐变填充段")
	}
	lR, lG, lB := progressGradientAt(img, x0+4, y)
	rR, rG, rB := progressGradientAt(img, x1-4, y)
	t.Logf("stops gradient: left=(%d,%d,%d) right=(%d,%d,%d)", lR, lG, lB, rR, rG, rB)
	if lR >= 100 || lG <= 120 || lG <= lR || lB >= 130 {
		t.Errorf("左端应由 Stops[0] 的绿色起作用（不是 From 的红色，也不受后续切片改动影响）：got rgb=(%d,%d,%d)", lR, lG, lB)
	}
	if rR <= 200 || rG <= 170 || rB >= 80 {
		t.Errorf("右端应为 Stops[1] 黄色：got rgb=(%d,%d,%d)", rR, rG, rB)
	}
}

// TestUIUXProgressStrokeGradientFillRelativeDynamic：25% 时填充只 108px，
// 右端仍应到渐变终点蓝（证明渐变以填充块自身宽为盒，而非整条轨道）。
// ProgressValue 25→75 的 300ms 过渡中宽度增加，停稳后仍应按新填充宽铺
// 满红→蓝渐变。
func TestUIUXProgressStrokeGradientFillRelativeDynamic(t *testing.T) {
	const trackW = float32(432)
	value := ui.NewSignal(float64(25))
	grad := ui.LinearGradient{From: s.Hex("#ff0000"), To: s.Hex("#0000ff"), Angle: 90}
	var theme *ui.Theme
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		theme = ui.Current().Theme()
		ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
			ant.Progress(0,
				ant.ProgressValue(value), ant.ProgressStrokeGradient(grad),
				ant.ProgressShowText(false), ant.ProgressRailColor(s.Transparent),
			).Style(s.Width(s.Fill))
		})
	}, 480, 140)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	bg := uiuxColorRGB(theme.Background)
	check := func(label string, wantW float32) {
		t.Helper()
		img := uiuxCopy(tt.Image())
		x0, x1, y, ok := progressGradientSpan(img, bg)
		if !ok {
			t.Fatalf("%s：没找到渐变填充", label)
		}
		w := x1 - x0 + 1
		if diff := float64(w) - float64(wantW); diff < -3 || diff > 3 {
			t.Errorf("%s 填写宽=%d，want≈%.1f", label, w, wantW)
		}
		r, _, b := progressGradientAt(img, x1-4, y)
		if r > 80 || b < 190 {
			t.Errorf("%s 填充右端应为渐变终点蓝，即使只到 %.0f%%：R=%d B=%d", label, wantW/trackW*100, r, b)
		}
	}
	check("25%", trackW*0.25)
	value.Set(75)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("ProgressValue 25→75 未开始宽度过渡")
	}
	tt.Advance(80 * time.Millisecond)
	imgMid := uiuxCopy(tt.Image())
	mx0, mx1, _, ok := progressGradientSpan(imgMid, bg)
	if !ok {
		t.Fatal("80ms 过渡中没找到渐变填充")
	}
	midW := mx1 - mx0 + 1
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	check("75% 终态", trackW*0.75)
	if float32(midW) >= trackW*0.75 || float32(midW) <= trackW*0.25 {
		t.Errorf("80ms 填充宽=%d 应在 25%% 与 75%% 之间", midW)
	}
}

// TestUIUXProgressStrokeGradientOverrides：单色/数组/渐变共用 strokeColor
// 一个槽，后调用者覆盖；Steps 按 antd strokeColorNotGradient 忽略渐变。
func TestUIUXProgressStrokeGradientOverrides(t *testing.T) {
	red, blue := s.Hex("#ff0000"), s.Hex("#0000ff")
	grad := ui.LinearGradient{From: red, To: blue, Angle: 90}
	base := []ant.ProgressOption{ant.ProgressShowText(false), ant.ProgressRailColor(s.Transparent)}

	t.Run("solid then gradient uses gradient", func(t *testing.T) {
		opts := append(append([]ant.ProgressOption{}, base...), ant.ProgressStrokeColor(s.Hex("#00a000")), ant.ProgressStrokeGradient(grad))
		tt, theme := progressArrayShot(t, 40, opts...)
		defer tt.Close()
		img := uiuxCopy(tt.Image())
		x0, x1, y, ok := progressGradientSpan(img, uiuxColorRGB(theme.Background))
		if !ok {
			t.Fatal("没找到填充")
		}
		_, _, b := progressGradientAt(img, x1-4, y)
		_, _, lb := progressGradientAt(img, x0+4, y)
		if lb > 80 || b < 190 {
			t.Errorf("后调渐变应覆盖先调单色：左 B=%d 右 B=%d", lb, b)
		}
	})
	t.Run("gradient then solid uses solid", func(t *testing.T) {
		opts := append(append([]ant.ProgressOption{}, base...), ant.ProgressStrokeGradient(grad), ant.ProgressStrokeColor(red))
		tt, theme := progressArrayShot(t, 40, opts...)
		defer tt.Close()
		img := uiuxCopy(tt.Image())
		x0, x1, y, ok := progressGradientSpan(img, uiuxColorRGB(theme.Background))
		if !ok {
			t.Fatal("没找到填充")
		}
		r1, _, b1 := progressGradientAt(img, x0+4, y)
		r2, _, b2 := progressGradientAt(img, x1-4, y)
		if r1 < 200 || r2 < 200 || b1 > 60 || b2 > 60 {
			t.Errorf("后调单色应覆盖先前渐变，整段应为纯红：左(%d,%d) 右(%d,%d)", r1, b1, r2, b2)
		}
	})
	t.Run("array then gradient uses gradient", func(t *testing.T) {
		opts := append(append([]ant.ProgressOption{}, base...), ant.ProgressStrokeColors([]s.Color{red, s.Hex("#00a000")}), ant.ProgressStrokeGradient(grad))
		tt, theme := progressArrayShot(t, 40, opts...)
		defer tt.Close()
		img := uiuxCopy(tt.Image())
		_, x1, y, ok := progressGradientSpan(img, uiuxColorRGB(theme.Background))
		if !ok {
			t.Fatal("没找到填充")
		}
		_, _, b := progressGradientAt(img, x1-4, y)
		if b < 190 {
			t.Errorf("后调渐变应覆盖先调数组色：右端 B=%d", b)
		}
	})
	t.Run("steps ignore gradient", func(t *testing.T) {
		plainOpts := append(append([]ant.ProgressOption{}, base...), ant.ProgressSteps(5))
		gradOpts := append(append([]ant.ProgressOption{}, plainOpts...), ant.ProgressStrokeGradient(grad))
		tt1, _ := progressArrayShot(t, 60, plainOpts...)
		tt2, _ := progressArrayShot(t, 60, gradOpts...)
		defer tt1.Close()
		defer tt2.Close()
		if !uiuxSameRGBA(uiuxCopy(tt1.Image()), uiuxCopy(tt2.Image())) {
			t.Error("antd Steps 不接收渐变对象；ProgressSteps 应忽略 ProgressStrokeGradient，与未设渐变逐像素一致")
		}
	})
}

// TestUIUXProgressStrokeGradientDefaults：LinearGradient 未设 From/To 时
// 分别回退主题 Accent（antd 缺省回退 presetPrimaryColors.blue），因此空
// From/To 的渐变就是 Accent 实色填充，不出现透明段。
func TestUIUXProgressStrokeGradientDefaults(t *testing.T) {
	tt, theme := progressArrayShot(t, 40,
		ant.ProgressStrokeGradient(ui.LinearGradient{Angle: 90}),
		ant.ProgressShowText(false), ant.ProgressRailColor(s.Transparent),
	)
	defer tt.Close()
	img := uiuxCopy(tt.Image())
	if progressColorCount(img, uiuxColorRGB(theme.Accent)) == 0 {
		t.Error("From/To 缺省时应回退 Accent 渐变填充")
	}
	x0, x1, _, ok := progressGradientSpan(img, uiuxColorRGB(theme.Background))
	if !ok || x1-x0+1 < 168 || x1-x0+1 > 178 {
		t.Errorf("From/To 缺省渐变填充应完整约 173px（40%%），实际 x=%d..%d ok=%v", x0, x1, ok)
	}
}

// TestUIUXProgressStrokeGradientBrightInner：inner 百分比沿用 antd
// indicator-bright：渐变取首个有效颜色判亮度（每项回退后的首个 Stops 项）。
// 首色 #B7EB8F 为浅绿，因此 60% 文字应改黑色 45%，不是白色。
func TestUIUXProgressStrokeGradientBrightInner(t *testing.T) {
	tt, _ := progressArrayShot(t, 60,
		ant.ProgressPercentPosition(ant.ProgressAlignCenter, ant.ProgressPositionInner),
		ant.ProgressHeight(5), ant.ProgressShowText(true),
		ant.ProgressStrokeGradient(ui.LinearGradient{
			From: s.Hex("#B7EB8F"), To: s.Hex("#001342"), Angle: 90,
		}),
	)
	defer tt.Close()
	rect, ok := tt.Find("60%")
	if !ok {
		t.Fatal("浅绿渐变 inner 未显示 60% 文字")
	}
	img := uiuxCopy(tt.Image())
	dark, whiteLike := 0, 0
	for yy := int(rect.Y - 1); yy < int(rect.Y+rect.H)+1; yy++ {
		for xx := int(rect.X - 1); xx < int(rect.X+rect.W)+1; xx++ {
			r, g, b, _ := img.At(xx, yy).RGBA()
			r8, g8, b8 := r>>8, g>>8, b>>8
			if r8 < 160 && g8 < 180 && b8 < 140 {
				dark++
			}
			if r8 > 235 && g8 > 235 && b8 > 235 {
				whiteLike++
			}
		}
	}
	t.Logf("gradient bright inner pixels: dark=%d white-like=%d", dark, whiteLike)
	if dark == 0 {
		t.Errorf("首色浅绿渐变上的 inner 应用黑色45%%文字：dark=%d white=%d", dark, whiteLike)
	}
}

// circleGradientPoint 返回 ProgressCircle 绘制弧在整圈比例 t 处的路径
// 中心（与 drawArc 相同：t=0 为 12 点，顺时针；r 为 120 圆、6 线宽时的
// 中心线半径 57，box 左边距 24，圆心=(84,84)）。
func circleGradientPoint(t float64) (x, y int) {
	const cx, cy, radius = 84.0, 84.0, 57.0
	a := -math.Pi/2 + 2*math.Pi*t
	return int(math.Round(cx + radius*math.Cos(a))), int(math.Round(cy + radius*math.Sin(a)))
}

// progressCircleGradientShot 在 240×240 的 Tester 中按与上面 Line helper 相同
// 的 24 Padding 渲染 120 圆，透明 rail 以便检查超出当前弧长的位置仍露背景。
func progressCircleGradientShot(t *testing.T, value float64, opts ...ant.ProgressOption) (*ui.Tester, *ui.Theme) {
	t.Helper()
	var theme *ui.Theme
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		theme = ui.Current().Theme()
		ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
			ant.ProgressCircle(value, append([]ant.ProgressOption{
				ant.ProgressShowText(false), ant.ProgressRailColor(s.Transparent),
			}, opts...)...)
		})
	}, 240, 240)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	return tt, theme
}

// TestUIUXProgressStrokeGradientCircleConic：antd Circle 的 strokeColor
// object 走 PtgCircle 的 conic-gradient（from 0deg，顶为 0，顺时针满一圈），
// 且 isConicGradient 时 mergedStrokeLinecap 强制为 butt。本库以
// StrokePathConicGradient 在 50% 弧上复刻该取色：0→.5 的点按整圈比例采
// 4 色 Stops（红0/绿.25/蓝.5/黄1），不是按残缺弧的包围盒中心取色；弧外
// 的 .6 仍为透明 rail/背景。Angle 对 Circle 无效（这样测同样可从 23° 得到
// 顶部起色的结果）。
func TestUIUXProgressStrokeGradientCircleConic(t *testing.T) {
	red, green, blue, yellow := s.Hex("#ff0000"), s.Hex("#00ff00"), s.Hex("#0000ff"), s.Hex("#ffff00")
	stops := []ui.GradientStop{
		{Color: red, At: 0}, {Color: green, At: 0.25},
		{Color: blue, At: 0.5}, {Color: yellow, At: 1},
	}
	tt, theme := progressCircleGradientShot(t, 50,
		ant.ProgressStrokeGradient(ui.LinearGradient{Stops: stops, Angle: 23}),
	)
	defer tt.Close()
	img := uiuxCopy(tt.Image())
	at := func(t float64) (r, g, b uint32) {
		x, y := circleGradientPoint(t)
		return progressGradientAt(img, x, y)
	}
	r1, g1, b1 := at(0.02)
	r2, g2, b2 := at(0.25)
	r3, g3, b3 := at(0.49)
	r4, g4, b4 := at(0.60)
	t.Logf("circle conic 50%%: t=.02=(%d,%d,%d) t=.25=(%d,%d,%d) t=.49=(%d,%d,%d) t=.60=(%d,%d,%d) bg=%06x",
		r1, g1, b1, r2, g2, b2, r3, g3, b3, r4, g4, b4, uiuxColorRGB(theme.Background))
	if r1 < 180 || g1 > 80 || b1 > 80 {
		t.Errorf("整圈 0.02 应接近红（ci 中心非按弧包围盒偏移）：(%d,%d,%d)", r1, g1, b1)
	}
	if g2 < 180 || r2 > 80 || b2 > 80 {
		t.Errorf("整圈 0.25 应为绿：(%d,%d,%d)", r2, g2, b2)
	}
	if b3 < 180 || r3 > 80 || g3 > 80 {
		t.Errorf("整圈 0.49 应接近蓝：(%d,%d,%d)", r3, g3, b3)
	}
	bg := uiuxColorRGB(theme.Background)
	if r4<<16|g4<<8|b4 != bg {
		t.Errorf("50%% 弧外的 t=.60 应为透明 rail/背景 %06x，实际 (%d,%d,%d)", bg, r4, g4, b4)
	}
	// antd 的 mergedStrokeLinecap 在 isConicGradient 时为 butt。弧起于 12 点
	// 且沿水平切线向右起步：butt 端帽不会向左（t=0 的 -x 方向）延伸出
	// 线宽半圆；若误用 RoundCap，左界会到 x≈81，butt 最左只到 ≈84（AA 可
	// 到 83）。这里扫描透明 rail 背景外的有色像素做几何守卫。
	minX := img.Bounds().Dx()
	for yy := 0; yy < img.Bounds().Dy(); yy++ {
		for xx := 0; xx < img.Bounds().Dx(); xx++ {
			if uiuxPx(img, float32(xx), float32(yy)) != bg && xx < minX {
				minX = xx
			}
		}
	}
	t.Logf("circle gradient butt-cap min colored x=%d (cx=84)", minX)
	if minX < 83 {
		t.Errorf("渐变圆环应用 antd 的 butt 线帽，不能像 RoundCap 伸到 x=%d (<83)", minX)
	}
}

// TestUIUXProgressStrokeGradientCircleFromToDynamic：无 Stops 时 From/To 应
// 映射 conic 0→1（顶红→底蓝），且 ProgressValue 25→70 的 300ms 弧长动画
// 不改变整圈取色相位：之前 .25 为中间混色，动画后仍同色；新增的 .6 处
// 则呈现继续沿 Stops 推进的蓝绿色过渡。成功双弧的分支不在本轮渐变范围。
func TestUIUXProgressStrokeGradientCircleFromToDynamic(t *testing.T) {
	value := ui.NewSignal(float64(25))
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
			ant.ProgressCircle(0,
				ant.ProgressValue(value),
				ant.ProgressStrokeGradient(ui.LinearGradient{
					From: s.Hex("#ff0000"), To: s.Hex("#0000ff"), Angle: 90,
				}),
				ant.ProgressShowText(false), ant.ProgressRailColor(s.Transparent),
			)
		})
	}, 240, 240)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	img := uiuxCopy(tt.Image())
	// .24 而非端点 .25：25% 弧的 butt 端帽正好切在 .25 垂线上，端点像素
	// 带抗锯齿/透明边，取端点内侧 1% 才能稳定采到取色。
	x, y := circleGradientPoint(0.24)
	r0, g0, b0 := progressGradientAt(img, x, y)
	if r0 < 150 || r0 > 225 || g0 > 40 || b0 < 30 || b0 > 100 {
		t.Errorf("25%% 弧端内（整圈 .24）应约为红 3:蓝 1 的偏红紫：(%d,%d,%d)", r0, g0, b0)
	}
	value.Set(70)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("Circle ProgressValue 25→70 未开始弧长过渡")
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	if !tt.Animating() {
		t.Error("Circle 渐变弧 80ms 时应仍在动画")
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if tt.Animating() {
		t.Error("Circle 渐变弧超过 300ms 后仍请求动画")
	}
	final := uiuxCopy(tt.Image())
	r1, g1, b1 := progressGradientAt(final, x, y)
	if absDiff(int(r1), int(r0)) > 16 || absDiff(int(b1), int(b0)) > 16 || g1 > 40 {
		t.Errorf("弧长变化后整圈 .24 的取色应保持：之前 (%d,%d,%d) 之后 (%d,%d,%d)", r0, g0, b0, r1, g1, b1)
	}
	x, y = circleGradientPoint(0.60)
	r2, g2, b2 := progressGradientAt(final, x, y)
	if b2 < 110 || r2 > 130 || b2 <= r2 {
		t.Errorf("70%% 时整圈 .60 应在红→蓝渐变的蓝色端：(%d,%d,%d)", r2, g2, b2)
	}
}

func absDiff(a, b int) int {
	if a < b {
		return b - a
	}
	return a - b
}

// TestUIUXProgressStrokeGradientCircleSuccessBoundary：antd 渐变 Circle 还
// 有 conic+linear 底层与 cap 的细节；本库本轮只承诺单一连续弧。ProgressSuccess
// 双弧时走既有成功色/主色实弧，不把 gradient option 部分塞进成功分段。
func TestUIUXProgressStrokeGradientCircleSuccessBoundary(t *testing.T) {
	var accent uint32
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		accent = uiuxColorRGB(ui.Current().Theme().Accent)
		ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
			ant.ProgressCircle(60,
				ant.ProgressSuccess(30),
				ant.ProgressStrokeGradient(ui.LinearGradient{
					From: s.Hex("#ff0000"), To: s.Hex("#0000ff"), Angle: 90,
				}),
				ant.ProgressShowText(false), ant.ProgressRailColor(s.Transparent),
			)
		})
	}, 240, 240)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	img := uiuxCopy(tt.Image())
	if progressColorCount(img, accent) == 0 {
		t.Error("Circle + ProgressSuccess 开启时梯度不参与，主进度剩余段应保留 Accent 实弧")
	}
	if progressColorCount(img, uiuxColorRGB(s.Hex("#ff0000"))) != 0 || progressColorCount(img, uiuxColorRGB(s.Hex("#0000ff"))) != 0 {
		t.Error("Circle + ProgressSuccess 不应意外把 LinearGradient 当作红/蓝实色")
	}
}
