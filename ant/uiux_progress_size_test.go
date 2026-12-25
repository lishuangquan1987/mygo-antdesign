package ant_test

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

var progressSizeRed = s.RGB(230, 60, 40)

func progressSizeRedMask(img *image.RGBA) *image.RGBA {
	out := image.NewRGBA(img.Bounds())
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if c.R >= 180 && c.G < 140 && c.B < 130 {
				out.SetRGBA(x, y, c)
			}
		}
	}
	return out
}

func progressSizeRedBounds(mask *image.RGBA) image.Rectangle {
	b := mask.Bounds()
	minX, minY, maxX, maxY := b.Max.X, b.Max.Y, b.Min.X-1, b.Min.Y-1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if mask.RGBAAt(x, y).A != 0 {
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	return image.Rect(minX, minY, maxX+1, maxY+1)
}

func progressSizeColoredColumns(mask *image.RGBA) []int {
	b := mask.Bounds()
	var cols []int
	for x := b.Min.X; x < b.Max.X; x++ {
		for y := b.Min.Y; y < b.Max.Y; y++ {
			if mask.RGBAAt(x, y).A != 0 {
				cols = append(cols, x)
				break
			}
		}
	}
	return cols
}

func progressSizeOptions(kind ant.SizeKind, use bool, opts ...ant.ProgressOption) []ant.ProgressOption {
	out := append([]ant.ProgressOption{}, opts...)
	if use {
		out = append(out, ant.ProgressSize(kind))
	}
	return out
}

func progressSizeLineHeight(img *image.RGBA, x int) int {
	mask := progressSizeRedMask(img)
	b := progressSizeRedBounds(mask)
	if x < b.Min.X || x >= b.Max.X {
		return 0
	}
	minY, maxY, n := 0, -1, 0
	for y := mask.Bounds().Min.Y; y < mask.Bounds().Max.Y; y++ {
		if mask.RGBAAt(x, y).A != 0 {
			if n == 0 {
				minY = y
			}
			maxY = y
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return maxY - minY + 1
}

func progressSizeLineImage(t *testing.T, opts ...ant.ProgressOption) *image.RGBA {
	t.Helper()
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
			ant.Progress(50, opts...).Style(s.Width(s.Fill))
		})
	}, 360, 70)
	defer tt.Close()
	tt.Frame()
	return uiuxCopy(tt.Image())
}

func progressSizeStepsImage(t *testing.T, opts ...ant.ProgressOption) *image.RGBA {
	t.Helper()
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
			ant.Progress(60, opts...)
		})
	}, 360, 70)
	defer tt.Close()
	tt.Frame()
	return uiuxCopy(tt.Image())
}

// TestUIUXProgressSizeLineAndSteps：antd 6.7.2 utils.js getSize：
// Line 的 size="small" 是 6px 高（默认8）；Steps 每段 small 2×8（默认
// 14×8），gap 仍2。ProgressSize(Small) 必须映射到这些值；Middle/零值/
// Large（antd ProgressSize 不含 large，运行时回退默认）保持原像素。
func TestUIUXProgressSizeLineAndSteps(t *testing.T) {
	baseLine := []ant.ProgressOption{ant.ProgressShowText(false), ant.ProgressStrokeColor(progressSizeRed), ant.ProgressRailColor(s.RGB(70, 130, 240))}
	line := func(use bool, kind ant.SizeKind) *image.RGBA {
		return progressSizeLineImage(t, progressSizeOptions(kind, use, baseLine...)...)
	}
	unset, mid, large, small := line(false, ant.Middle), line(true, ant.Middle), line(true, ant.Large), line(true, ant.Small)
	for _, tc := range []struct {
		name string
		img  *image.RGBA
		want int
	}{
		{"未传", unset, 8}, {"Middle", mid, 8}, {"Large回退", large, 8}, {"Small", small, 6},
	} {
		if got := progressSizeLineHeight(tc.img, 80); got != tc.want {
			t.Errorf("Line %s 轨道高=%d，want %d", tc.name, got, tc.want)
		}
	}
	if !uiuxSameRGBA(unset, mid) || !uiuxSameRGBA(unset, large) {
		t.Error("Line 未传/Middle/Large 回退应逐像素一致")
	}

	baseSteps := append([]ant.ProgressOption{}, baseLine...)
	baseSteps = append(baseSteps, ant.ProgressSteps(5))
	steps := func(use bool, kind ant.SizeKind) *image.RGBA {
		return progressSizeStepsImage(t, progressSizeOptions(kind, use, baseSteps...)...)
	}
	unset, mid, large, small = steps(false, ant.Middle), steps(true, ant.Middle), steps(true, ant.Large), steps(true, ant.Small)
	for _, tc := range []struct {
		name      string
		img       *image.RGBA
		wantWidth int
		wantH     int
	}{
		{"未传", unset, 14, 8}, {"Middle", mid, 14, 8}, {"Large回退", large, 14, 8}, {"Small", small, 2, 8},
	} {
		mask := progressSizeRedMask(tc.img)
		cols := progressSizeColoredColumns(mask)
		if len(cols) == 0 {
			t.Fatalf("Steps %s 未找到点亮段", tc.name)
		}
		first := cols[0]
		w := 1
		for w < len(cols) && cols[w] == cols[w-1]+1 {
			w++
		}
		if w != tc.wantWidth {
			t.Errorf("Steps %s 首段宽=%d，want %d", tc.name, w, tc.wantWidth)
		}
		if got := progressSizeLineHeight(tc.img, first); got != tc.wantH {
			t.Errorf("Steps %s 段高=%d，want %d", tc.name, got, tc.wantH)
		}
	}
	if !uiuxSameRGBA(unset, mid) || !uiuxSameRGBA(unset, large) {
		t.Error("Steps 未传/Middle/Large 回退应逐像素一致")
	}
}

// TestUIUXProgressSizeCircle：antd Circle size="small" 的宽高 60（默认120），
// 中心文字大小 width*.15+6=15（默认24）。按红色进度弧的外接框上下跨度实测
// 直径，并核对百分比文字高度变小；Middle/Large/未传仍是原默认像素。
func TestUIUXProgressSizeCircle(t *testing.T) {
	type metric struct {
		img      *image.RGBA
		diameter int
		textH    float32
	}
	render := func(use bool, kind ant.SizeKind) metric {
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
				opts := progressSizeOptions(kind, use, ant.ProgressShowText(true), ant.ProgressStrokeColor(progressSizeRed))
				ant.ProgressCircle(50, opts...)
			})
		}, 360, 200)
		defer tt.Close()
		tt.Frame()
		img := uiuxCopy(tt.Image())
		b := progressSizeRedBounds(progressSizeRedMask(img))
		text, ok := tt.Find("50%")
		if !ok {
			t.Fatal("Circle 未找到 50% 文字")
		}
		return metric{img: img, diameter: b.Dy(), textH: text.H}
	}
	unset, mid, large, small := render(false, ant.Middle), render(true, ant.Middle), render(true, ant.Large), render(true, ant.Small)
	for _, tc := range []struct {
		name string
		m    metric
		want int
	}{
		{"未传", unset, 120}, {"Middle", mid, 120}, {"Large回退", large, 120}, {"Small", small, 60},
	} {
		if tc.m.diameter != tc.want {
			t.Errorf("Circle %s 直径（红色弧外框上下跨度）=%d，want %d", tc.name, tc.m.diameter, tc.want)
		}
		t.Logf("Circle %s diameter=%d textH=%.2f", tc.name, tc.m.diameter, tc.m.textH)
	}
	if !uiuxSameRGBA(unset.img, mid.img) || !uiuxSameRGBA(unset.img, large.img) {
		t.Error("Circle 未传/Middle/Large 回退应逐像素一致")
	}
	if small.textH >= unset.textH-3 {
		t.Errorf("Circle Small 文字高=%.2f，未比默认 %.2f 缩小（antd 24→15）", small.textH, unset.textH)
	}
}

// TestUIUXProgressSizeText：antd Progress small 给线形 indicator 用 fontSizeSM
// （12px；默认14）。分别从线形与 Steps 的百分比文字 bounds 高度确认缩小，
// 同时确认显式 ProgressHeight 仍优先于 Small 默认的6px。
func TestUIUXProgressSizeText(t *testing.T) {
	textH := func(kind ant.SizeKind, use bool, steps int) float32 {
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
				opts := progressSizeOptions(kind, use)
				if steps > 0 {
					opts = append(opts, ant.ProgressSteps(steps))
				}
				ant.Progress(60, opts...).Style(s.Width(s.Fill))
			})
		}, 360, 70)
		defer tt.Close()
		tt.Frame()
		r, ok := tt.Find("60%")
		if !ok {
			t.Fatal("未找到 60% 文字")
		}
		return r.H
	}
	defH, smallH := textH(ant.Middle, false, 0), textH(ant.Small, true, 0)
	t.Logf("line indicator height default=%.2f small=%.2f", defH, smallH)
	if smallH >= defH {
		t.Errorf("线形 small 百分比文字高=%.2f，未小于默认 %.2f", smallH, defH)
	}
	defStepsH, smallStepsH := textH(ant.Middle, false, 5), textH(ant.Small, true, 5)
	t.Logf("steps indicator height default=%.2f small=%.2f", defStepsH, smallStepsH)
	if smallStepsH >= defStepsH {
		t.Errorf("Steps small 百分比文字高=%.2f，未小于默认 %.2f", smallStepsH, defStepsH)
	}

	// 显式 ProgressHeight 优先：Small + ProgressHeight(5)=20px，不能仍用 6px。
	tall := progressSizeLineImage(t,
		ant.ProgressShowText(false),
		ant.ProgressStrokeColor(progressSizeRed),
		ant.ProgressRailColor(s.RGB(70, 130, 240)),
		ant.ProgressSize(ant.Small),
		ant.ProgressHeight(5),
	)
	if got := progressSizeLineHeight(tall, 80); got != 20 {
		t.Errorf("Small + ProgressHeight(5) 线高=%d，want 20（显式高度应覆盖 Small 的6px）", got)
	}
}

func progressSizeGreenBounds(img *image.RGBA) image.Rectangle {
	b := img.Bounds()
	minX, minY, maxX, maxY := b.Max.X, b.Max.Y, b.Min.X-1, b.Min.Y-1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.RGBAAt(x, y)
			g, r, b := int(c.G), int(c.R), int(c.B)
			if g > r+20 && g > b+20 && g > 120 {
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if maxX < minX || maxY < minY {
		return image.Rectangle{}
	}
	return image.Rect(minX, minY, maxX+1, maxY+1)
}

// TestUIUXProgressSizeStatusIcons：antd small 线形的 indicator 用 12px
// 状态图标（默认14，style/index.js:252-261）。Blue 的自定义 stroke 让填充
// 与状态徽标分色，绿色夹层的外接框即可量徽标；Circle 的绿色成功/失败图标
// 走 antd circleIconFontSize=fontSize/fontSizeSM em：默认 indicator 字号24
// ×14/12=28（像素外接框22×18）、Small 15×14/12=17.5（14×12），随 Small 缩小。
func TestUIUXProgressSizeStatusIcons(t *testing.T) {
	lineBadge := func(use bool) image.Rectangle {
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
				opts := progressSizeOptions(ant.Small, use, ant.ProgressStrokeColor(s.RGB(50, 130, 240)))
				ant.Progress(100, opts...).Style(s.Width(s.Fill))
			})
		}, 360, 70)
		defer tt.Close()
		tt.Frame()
		return progressSizeGreenBounds(tt.Image())
	}
	defLine, smallLine := lineBadge(false), lineBadge(true)
	t.Logf("line status badge default=%v small=%v", defLine, smallLine)
	if defLine.Dx() != 14 || smallLine.Dx() != 12 {
		t.Errorf("线形状态徽标宽 default=%d small=%d，want 14/12", defLine.Dx(), smallLine.Dx())
	}

	circleIcon := func(use bool) image.Rectangle {
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
				opts := progressSizeOptions(ant.Small, use, ant.ProgressStrokeColor(s.RGB(50, 130, 240)))
				ant.ProgressCircle(100, append(opts, ant.ProgressStatus(ant.StatusSuccess))...)
			})
		}, 360, 200)
		defer tt.Close()
		tt.Frame()
		return progressSizeGreenBounds(tt.Image())
	}
	defCircle, smallCircle := circleIcon(false), circleIcon(true)
	t.Logf("circle success icon default=%v small=%v", defCircle, smallCircle)
	if defCircle.Dx() != 22 || defCircle.Dy() != 18 {
		t.Errorf("Circle 状态图标 default 像素外接框=%v，want 22×18（24×14/12 的渲染结果）", defCircle)
	}
	if smallCircle.Dx() != 14 || smallCircle.Dy() != 12 {
		t.Errorf("Circle 状态图标 Small 像素外接框=%v，want 14×12（15×14/12 的渲染结果）", smallCircle)
	}
}
