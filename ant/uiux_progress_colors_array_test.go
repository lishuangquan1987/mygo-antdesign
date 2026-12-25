package ant_test

import (
	"image"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// progressArrayShot 渲染单个 Progress，可附加位置/宽度/无文本以纯像素检查色值。
func progressArrayShot(t *testing.T, value float64, opts ...ant.ProgressOption) (*ui.Tester, *ui.Theme) {
	t.Helper()
	var theme *ui.Theme
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		theme = ui.Current().Theme()
		ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
			ant.Progress(value, opts...).Style(s.Width(s.Fill))
		})
	}, 480, 140)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	return tt, theme
}

// TestUIUXProgressStrokeColorsSteps 对齐 antd 6.7.2 Progress.js:46 与
// Steps.js:33-35,39：strokeColor 的数组只给 Steps 的已完成段逐项上色；
// 当前 round(5×60%)=3 段点亮，段0/1/2分别取 colors[0/1/2]，其余仍用
// railColor。色序必须与视觉段从左到右一致，并与 ProgressStrokeColor 的
// 单色回退互斥。
func TestUIUXProgressStrokeColorsSteps(t *testing.T) {
	c := []s.Color{s.Hex("#d4380d"), s.Hex("#389e0d"), s.Hex("#722ed1"), s.Hex("#fa8c16"), s.Hex("#13c2c2")}
	rail := s.Hex("#e6f4ff")
	tt, _ := progressArrayShot(t, 60,
		ant.ProgressSteps(5),
		ant.ProgressStrokeColors(c),
		ant.ProgressRailColor(rail),
		ant.ProgressShowText(false),
	)
	defer tt.Close()
	img := uiuxCopy(tt.Image())
	var boxes []image.Rectangle
	for i := 0; i < 3; i++ {
		rgb := uiuxColorRGB(c[i])
		b, ok := progressColorBounds(img, rgb)
		if !ok {
			t.Errorf("Steps 第%d个点亮段没有 colors[%d] 的颜色 (%06x)", i, i, rgb)
			continue
		}
		boxes = append(boxes, b)
		if progressColorCount(img, rgb) != b.Dx()*b.Dy() {
			t.Errorf("Steps colors[%d] 像素数 %d 与包围盒 %d×%d 不一致（可能和其它段混色）",
				i, progressColorCount(img, rgb), b.Dx(), b.Dy())
		}
	}
	for i := 3; i < 5; i++ {
		if progressColorCount(img, uiuxColorRGB(c[i])) != 0 {
			t.Errorf("未点亮的第%d段不应使用 colors[%d]", i, i)
		}
	}
	if progressColorCount(img, uiuxColorRGB(rail)) == 0 {
		t.Errorf("未点亮段应使用 ProgressRailColor %06x", uiuxColorRGB(rail))
	}
	if len(boxes) == 3 {
		slices.SortFunc(boxes, func(a, b image.Rectangle) int { return a.Min.X - b.Min.X })
		if boxes[0].Max.X > boxes[1].Min.X || boxes[1].Max.X > boxes[2].Min.X {
			t.Errorf("Steps 颜色数组应按从左到右段序应用: boxes=%v", boxes)
		}
	}
}

// TestUIUXProgressStrokeColorsFallbackAndOrder：
//   - 数组短于点亮段数/某项零值：antd 未指定 backgroundColor 时该段回落
//     .steps-item-active 的 defaultColor（本库 Accent）；不能错拿第一项。
//   - 空数组只清掉自定义色，回到状态色（若 value=100 自动 success 则绿）。
//   - ProgressStrokeColor 与 ProgressStrokeColors 共用槽，后调用者覆盖。
//   - 选项复制输入切片，调用后外部修改不会改变已渲染色。
func TestUIUXProgressStrokeColorsFallbackAndOrder(t *testing.T) {
	red := s.Hex("#d4380d")
	green := s.Hex("#389e0d")
	purple := s.Hex("#722ed1")
	rail := s.Hex("#e6f4ff")
	render := func(value float64, opts ...ant.ProgressOption) (*image.RGBA, uint32) {
		tt, theme := progressArrayShot(t, value, append([]ant.ProgressOption{
			ant.ProgressSteps(5), ant.ProgressRailColor(rail), ant.ProgressShowText(false),
		}, opts...)...)
		defer tt.Close()
		return uiuxCopy(tt.Image()), uiuxColorRGB(theme.Accent)
	}
	img, accent := render(60, ant.ProgressStrokeColors([]s.Color{red, green}))
	if progressColorCount(img, uiuxColorRGB(red)) == 0 || progressColorCount(img, uiuxColorRGB(green)) == 0 {
		t.Error("短数组中前两段没有使用显式颜色")
	}
	if progressColorCount(img, accent) == 0 {
		t.Error("数组不足时第3个点亮段应回落 Accent，而不是留空或复用前色")
	}
	// 空数组恢复主题 Accent（默认状态色）。
	empty, accent := render(60, ant.ProgressStrokeColors(nil))
	if progressColorCount(empty, accent) == 0 || progressColorCount(empty, uiuxColorRGB(red)) != 0 {
		t.Error("空 strokeColor 数组应恢复默认状态色")
	}
	// 后调用者覆盖：单色→数组，数组→单色；覆盖后不应残留另一组颜色。
	a, _ := render(60, ant.ProgressStrokeColor(red), ant.ProgressStrokeColors([]s.Color{green, purple}))
	if progressColorCount(a, uiuxColorRGB(green)) == 0 || progressColorCount(a, uiuxColorRGB(red)) != 0 {
		t.Error("后调用的 ProgressStrokeColors 应覆盖单色 ProgressStrokeColor")
	}
	b, _ := render(60, ant.ProgressStrokeColors([]s.Color{green, purple}), ant.ProgressStrokeColor(red))
	if progressColorCount(b, uiuxColorRGB(red)) == 0 || progressColorCount(b, uiuxColorRGB(purple)) != 0 {
		t.Error("后调用的 ProgressStrokeColor 应覆盖数组色，且清掉旧数组")
	}
	// 切片复制：生成 option 后修改原切片，渲染仍用旧颜色。
	src := []s.Color{red, green}
	opt := ant.ProgressStrokeColors(src)
	src[0] = purple
	copyShot, _ := render(60, opt)
	if progressColorCount(copyShot, uiuxColorRGB(red)) == 0 || progressColorCount(copyShot, uiuxColorRGB(purple)) != 0 {
		t.Error("ProgressStrokeColors 未复制切片：调用方后续修改污染了控件颜色")
	}
	// 隐式 success（100，不显式设状态）空数组回默认成功绿。
	themeTester, theme := progressArrayShot(t, 100)
	themeTester.Close()
	success := uiuxColorRGB(theme.Success)
	greenOnDone, _ := render(100, ant.ProgressStrokeColors([]s.Color{}))
	if progressColorCount(greenOnDone, success) == 0 {
		t.Error("value=100 自动 success + 空数组应使用 Success 状态色")
	}
}

// TestUIUXProgressStrokeColorsLineCircleFirst：antd Progress.js:46 把数组
// 拆成 strokeColorNotArray=strokeColor[0] 后传给连续 Line/Circle，故只有
// 首色生效；整幅画面应与 ProgressStrokeColor(首色) 单色渲染逐像素一致。
// 首项为零值（未设置）时，按 antd undefined 处理回退状态色而非取第二色。
func TestUIUXProgressStrokeColorsLineCircleFirst(t *testing.T) {
	first := s.Hex("#d4380d")
	second := s.Hex("#389e0d")
	rail := s.Hex("#e6f4ff")
	args := func(opts ...ant.ProgressOption) []ant.ProgressOption {
		return append([]ant.ProgressOption{ant.ProgressRailColor(rail), ant.ProgressShowText(false)}, opts...)
	}
	tt1, _ := progressArrayShot(t, 40, args(ant.ProgressStrokeColors([]s.Color{first, second}))...)
	img1 := uiuxCopy(tt1.Image())
	tt1.Close()
	tt2, _ := progressArrayShot(t, 40, args(ant.ProgressStrokeColor(first))...)
	img2 := uiuxCopy(tt2.Image())
	tt2.Close()
	if !uiuxSameRGBA(img1, img2) {
		t.Error("Line 的 strokeColor[] 未按 antd 只取首色（与单色首色画面不同）")
	}
	if progressColorCount(img1, uiuxColorRGB(second)) != 0 {
		t.Error("Line 不应使用数组的第二色")
	}

	// Circle 同样只取首色。
	tt3 := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.ProgressCircle(40, ant.ProgressStrokeColors([]s.Color{first, second}),
				ant.ProgressRailColor(rail), ant.ProgressShowText(false))
		})
	}, 240, 220)
	tt3.Frame()
	img3 := uiuxCopy(tt3.Image())
	tt3.Close()
	tt4 := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.ProgressCircle(40, ant.ProgressStrokeColor(first),
				ant.ProgressRailColor(rail), ant.ProgressShowText(false))
		})
	}, 240, 220)
	tt4.Frame()
	img4 := uiuxCopy(tt4.Image())
	tt4.Close()
	if !uiuxSameRGBA(img3, img4) {
		t.Error("Circle 的 strokeColor[] 未按 antd 只取首色（与单色首色画面不同）")
	}

	// 首项零值：连续 Line 回退状态 Accent，不能偷取第二项。
	tt5, theme := progressArrayShot(t, 40,
		args(ant.ProgressStrokeColors([]s.Color{{}, second}))...)
	img5 := uiuxCopy(tt5.Image())
	tt5.Close()
	if progressColorCount(img5, uiuxColorRGB(second)) != 0 {
		t.Error("首项为零值时 Line 不应取 second 色")
	}
	if progressColorCount(img5, uiuxColorRGB(theme.Accent)) == 0 {
		t.Error("首项为零值时 Line 应回退主题 Accent")
	}
}
