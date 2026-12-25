package ant_test

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func progressDIPShot(t *testing.T, w, h float32, theme ant.ThemeOption, build func()) (*ui.Tester, *image.RGBA) {
	t.Helper()
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light(theme))
		build()
	}, w, h)
	t.Cleanup(tt.Close)
	tt.Frame()
	return tt, uiuxCopy(tt.Image())
}

func progressDIPLineOpts(extra ...ant.ProgressOption) []ant.ProgressOption {
	return append([]ant.ProgressOption{
		ant.ProgressShowText(false),
		ant.ProgressStrokeColor(progressSizeRed),
		ant.ProgressRailColor(s.RGB(70, 130, 240)),
	}, extra...)
}

func progressDIPLineShot(t *testing.T, theme ant.ThemeOption, fill bool, opts ...ant.ProgressOption) *image.RGBA {
	t.Helper()
	_, img := progressDIPShot(t, 280, 100, theme, func() {
		ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
			el := ant.Progress(50, progressDIPLineOpts(opts...)...)
			if fill {
				el.Style(s.Width(s.Fill))
			}
		})
	})
	return img
}

func progressDIPStepsShot(t *testing.T, opts ...ant.ProgressOption) *image.RGBA {
	t.Helper()
	_, img := progressDIPShot(t, 360, 100, nil, func() {
		ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
			all := append(progressDIPLineOpts(), ant.ProgressSteps(5))
			all = append(all, opts...)
			ant.Progress(60, all...)
		})
	})
	return img
}

func progressDIPCircleShot(t *testing.T, theme ant.ThemeOption, opts ...ant.ProgressOption) (*ui.Tester, *image.RGBA) {
	t.Helper()
	return progressDIPShot(t, 260, 270, theme, func() {
		ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
			all := []ant.ProgressOption{
				ant.ProgressStrokeColor(progressSizeRed),
				ant.ProgressRailColor(s.RGB(70, 130, 240)),
			}
			all = append(all, opts...)
			ant.ProgressCircle(50, all...)
		})
	})
}

// progressDIPRedRun 计算红色像素位于 y 时一整段连续红线的宽度（50% 圆在
// 圆心水平线上右半环只有一段）。用来实测 Circle 线宽随直径的变化。
func progressDIPRedRun(img *image.RGBA, y int) int {
	mask := progressSizeRedMask(img)
	b := progressSizeRedBounds(mask)
	best := 0
	run := 0
	for x := b.Min.X; x < b.Max.X; x++ {
		if mask.RGBAAt(x, y).A != 0 {
			run++
			if run > best {
				best = run
			}
		} else {
			run = 0
		}
	}
	return best
}

// TestUIUXProgressSizeDIPLine：antd utils.js getSize 的数值 size 对 Line 是
// [size,size]；[width,height] 用 width 固定 body 宽、height 覆盖轨道高。
// 数值/数组与预设共用同一槽，后调用者覆盖。
func TestUIUXProgressSizeDIPLine(t *testing.T) {
	numeric := progressDIPLineShot(t, nil, false, ant.ProgressSizeDIP(44))
	b := progressSizeRedBounds(progressSizeRedMask(numeric))
	if b.Dx() != 22 || b.Dy() != 44 {
		t.Errorf("ProgressSizeDIP(44) 的 50%% 填充边界=%dx%d，want 22x44", b.Dx(), b.Dy())
	}

	pair := progressDIPLineShot(t, nil, false, ant.ProgressSizePairDIP(160, 12))
	b = progressSizeRedBounds(progressSizeRedMask(pair))
	if b.Dx() != 80 || b.Dy() != 12 {
		t.Errorf("ProgressSizePairDIP(160,12) 的 50%% 填充边界=%dx%d，want 80x12", b.Dx(), b.Dy())
	}
	if !uiuxSameRGBA(numeric, progressDIPLineShot(t, nil, false, ant.ProgressSizePairDIP(44, 44))) {
		t.Error("Line 的数值 size=44 应与数组 [44,44] 逐像素一致")
	}

	// width≤0 不固定宽度：调用方给的 Fill 仍是原先的 240px，只有高度变16。
	autoWidth := progressDIPLineShot(t, nil, true, ant.ProgressSizePairDIP(0, 16))
	b = progressSizeRedBounds(progressSizeRedMask(autoWidth))
	if b.Dx() != 120 || b.Dy() != 16 {
		t.Errorf("Pair(0,16) + 外部 Fill：50%% 填充=%dx%d，want 120x16", b.Dx(), b.Dy())
	}
	plainHeight := progressDIPLineShot(t, nil, true, ant.ProgressHeight(4)) // 4 单位 = 16 DIP
	if !uiuxSameRGBA(autoWidth, plainHeight) {
		t.Error("Pair(0,16) 应等同 ProgressHeight(4) 的默认宽度与16px高度")
	}

	// 数值/数组的显式 height 优先于 ProgressHeight；数组 height≤0 才落回高度选项。
	withHeight := progressDIPLineShot(t, nil, false, ant.ProgressHeight(5), ant.ProgressSizePairDIP(160, 12))
	b = progressSizeRedBounds(progressSizeRedMask(withHeight))
	if b.Dy() != 12 {
		t.Errorf("Pair height=12 应优先于 ProgressHeight(5)：实测高=%d", b.Dy())
	}
	fallbackHeight := progressDIPLineShot(t, nil, false, ant.ProgressHeight(5), ant.ProgressSizePairDIP(160, 0))
	b = progressSizeRedBounds(progressSizeRedMask(fallbackHeight))
	if b.Dy() != 20 {
		t.Errorf("Pair height=0 应回退 ProgressHeight(5)=20：实测高=%d", b.Dy())
	}
	numericOverHeight := progressDIPLineShot(t, nil, false, ant.ProgressHeight(5), ant.ProgressSizeDIP(44))
	b = progressSizeRedBounds(progressSizeRedMask(numericOverHeight))
	if b.Dy() != 44 {
		t.Errorf("ProgressSizeDIP(44) 应优先于 ProgressHeight(5)：实测高=%d", b.Dy())
	}
}

// TestUIUXProgressSizeDIPSteps：Steps 的数值 size 每段 width=height=size；
// 数组 width 是每段宽（缺省/0 取14）、height 段高；后调用的尺寸选项覆盖。
func TestUIUXProgressSizeDIPSteps(t *testing.T) {
	measure := func(img *image.RGBA) (int, int) {
		mask := progressSizeRedMask(img)
		cols := progressSizeColoredColumns(mask)
		if len(cols) == 0 {
			t.Fatal("Steps 未找到红色已点亮段")
		}
		first, width := cols[0], 1
		for width < len(cols) && cols[width] == cols[width-1]+1 {
			width++
		}
		return width, progressSizeLineHeight(img, first)
	}

	img := progressDIPStepsShot(t, ant.ProgressSizeDIP(16))
	if w, h := measure(img); w != 16 || h != 16 {
		t.Errorf("Steps ProgressSizeDIP(16) 首段=%dx%d，want 16x16", w, h)
	}
	img = progressDIPStepsShot(t, ant.ProgressSizePairDIP(20, 6))
	if w, h := measure(img); w != 20 || h != 6 {
		t.Errorf("Steps Pair(20,6) 首段=%dx%d，want 20x6", w, h)
	}
	img = progressDIPStepsShot(t, ant.ProgressSizePairDIP(0, 10))
	if w, h := measure(img); w != 14 || h != 10 {
		t.Errorf("Steps Pair(0,10) 首段=%dx%d，want 14x10", w, h)
	}

	img = progressDIPStepsShot(t, ant.ProgressSize(ant.Small), ant.ProgressSizeDIP(16))
	if w, h := measure(img); w != 16 || h != 16 {
		t.Errorf("Small 后调 ProgressSizeDIP(16) 应覆盖：首段=%dx%d", w, h)
	}
	img = progressDIPStepsShot(t, ant.ProgressSizeDIP(16), ant.ProgressSize(ant.Small))
	if w, h := measure(img); w != 2 || h != 8 {
		t.Errorf("ProgressSizeDIP 后调 Small 应恢复2x8：首段=%dx%d", w, h)
	}
}

// TestUIUXProgressSizeDIPCircle：Circle 的数值 size 是直径；Round 39 同时
// 校正 antd 的真实线宽 max(3,D×.06)DIP 与 width×.15+6 中心字号。默认120、
// Small60 与数值120/60 应逐像素相同（含成功图标字号、渐变等所有既有路径）。
func TestUIUXProgressSizeDIPCircle(t *testing.T) {
	ttDef, def := progressDIPCircleShot(t, nil)
	_, n120 := progressDIPCircleShot(t, nil, ant.ProgressSizeDIP(120))
	if !uiuxSameRGBA(def, n120) {
		t.Error("Circle 默认与 ProgressSizeDIP(120) 应逐像素一致")
	}
	bDef := progressSizeRedBounds(progressSizeRedMask(def))
	if got := progressDIPRedRun(def, bDef.Min.Y+bDef.Dy()/2); got != 7 {
		t.Errorf("默认120 Circle 线宽=round(7.2)的实红像素，want 7 实测=%d", got)
	}
	_, small := progressDIPCircleShot(t, nil, ant.ProgressSize(ant.Small))
	_, n60 := progressDIPCircleShot(t, nil, ant.ProgressSizeDIP(60))
	if !uiuxSameRGBA(small, n60) {
		t.Error("Circle Small 与 ProgressSizeDIP(60) 应逐像素一致")
	}

	tt44, img44 := progressDIPCircleShot(t, nil, ant.ProgressSizeDIP(44))
	b44 := progressSizeRedBounds(progressSizeRedMask(img44))
	if b44.Dy() != 44 {
		t.Errorf("ProgressSizeDIP(44) 红弧上下跨度=%d，want 44", b44.Dy())
	}
	if got := progressDIPRedRun(img44, b44.Min.Y+b44.Dy()/2); got != 3 {
		t.Errorf("ProgressSizeDIP(44) 线宽=max(3,44×.06)=3：实测=%d", got)
	}
	if r, ok := tt44.Find("50%"); !ok || r.H < 12 {
		t.Errorf("D44 中心文字应存在且按12.6→13px取整绘制：ok=%v H=%v", ok, r.H)
	}

	tt200, img200 := progressDIPCircleShot(t, nil, ant.ProgressSizeDIP(200))
	b200 := progressSizeRedBounds(progressSizeRedMask(img200))
	if b200.Dy() != 200 {
		t.Errorf("ProgressSizeDIP(200) 红弧上下跨度=%d，want 200", b200.Dy())
	}
	if got := progressDIPRedRun(img200, b200.Min.Y+b200.Dy()/2); got != 12 {
		t.Errorf("ProgressSizeDIP(200) 线宽=200×.06=12：实测=%d", got)
	}
	defText, okDef := ttDef.Find("50%")
	bigText, okBig := tt200.Find("50%")
	if !okDef || !okBig || bigText.H <= defText.H {
		t.Errorf("中心字号应随直径缩放：默认 H=%v(ok=%v) 200px H=%v(ok=%v)", defText.H, okDef, bigText.H, okBig)
	}

	// 数组/object 提示不接受在 Circle 上：与未指定尺寸逐像素一致。
	_, pairOnCircle := progressDIPCircleShot(t, nil, ant.ProgressSizePairDIP(160, 20))
	if !uiuxSameRGBA(def, pairOnCircle) {
		t.Error("Circle 应忽略 ProgressSizePairDIP（antd 的数组/object size 只用于 line/steps）")
	}

	// 直径≤20 按 antd smallCircle 不再渲染中心文字/图标。
	ttTiny, _ := progressDIPCircleShot(t, nil, ant.ProgressSizeDIP(20))
	if _, ok := ttTiny.Find("50%"); ok {
		t.Error("Circle 直径≤20 时 antd 隐藏 children，不应有 50% 文字")
	}

	// 紧凑密度下默认直径随 Spacing 变成90；数值90须与预设逐像素相同，
	// 字号取 round(90×.15+6)=20、线宽=5.4，同样随直径而非写死值变化。
	_, compact := progressDIPCircleShot(t, ant.WithDensity(ant.Compact))
	_, compact90 := progressDIPCircleShot(t, ant.WithDensity(ant.Compact), ant.ProgressSizeDIP(90))
	if !uiuxSameRGBA(compact, compact90) {
		t.Error("紧凑密度 Circle 默认直径90应与 ProgressSizeDIP(90) 逐像素一致")
	}
	if b := progressSizeRedBounds(progressSizeRedMask(compact90)); b.Dy() != 90 {
		t.Errorf("紧凑密度 Circle 直径=%d，want 90（30×Spacing3）", b.Dy())
	}
}
