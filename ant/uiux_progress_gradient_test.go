package ant_test

import (
	"image"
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
	t.Run("circle ignores gradient", func(t *testing.T) {
		var accent uint32
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			accent = uiuxColorRGB(ui.Current().Theme().Accent)
			ant.ProgressCircle(40, ant.ProgressStrokeGradient(grad))
		}, 240, 240)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		img := uiuxCopy(tt.Image())
		if progressColorCount(img, accent) == 0 {
			t.Error("Circle 的渐变选项未生效时应回退默认 Accent 进度弧")
		}
		if progressColorCount(img, uiuxColorRGB(red)) != 0 || progressColorCount(img, uiuxColorRGB(blue)) != 0 {
			t.Error("Circle 梯度仍属边界；不应意外把 LinearGradient 当作实色")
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
