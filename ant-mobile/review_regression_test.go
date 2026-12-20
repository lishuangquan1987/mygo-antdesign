package antmobile

import (
	"fmt"
	"image"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 统计矩形内指定颜色（主色蓝）像素数，用于验证控件确实画出了点 / 线。
func countBluePixels(img *image.RGBA, r ui.Rect, minX, minY, maxX, maxY int) int {
	if img == nil {
		return 0
	}
	n := 0
	for y := minY; y < maxY; y++ {
		for x := minX; x < maxX; x++ {
			if x < 0 || y < 0 || x >= img.Bounds().Dx() || y >= img.Bounds().Dy() {
				continue
			}
			px := img.RGBAAt(x, y)
			if int(px.B) > int(px.R)+60 && int(px.B) > int(px.G)+30 {
				n++
			}
		}
	}
	return n
}

// LineChart 的 NaN / ±Inf 必须按 0 处理，不能把纵轴刻度或曲线整体毁掉。
func TestLineChartNonFiniteValuesSanitized(t *testing.T) {
	cases := []struct {
		name   string
		values []float64
	}{
		{"first NaN", []float64{math.NaN(), 10, 5}},
		{"middle NaN", []float64{1, math.NaN(), 5}},
		{"+Inf", []float64{1, math.Inf(1), 5}},
		{"-Inf", []float64{1, math.Inf(-1), 5}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sel := ui.NewSignal(-1)
			var pts []LineChartPoint
			for i, v := range tc.values {
				pts = append(pts, LineChartPoint{Label: fmt.Sprintf("P%d", i), FullLabel: fmt.Sprintf("P%d", i), Value: v, Count: 2})
			}
			view := func() {
				ui.Column().Style(s.Padding(12), s.Width(360)).Children(func() {
					LineChart(sel, pts, LineChartAriaLabel("测试趋势图"), LineChartOverview("三点的测试图"))
				})
			}
			tt := ui.NewTester(view, 390, 300)
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleImage, "测试趋势图"); !ok {
				t.Fatal("图表应可定位")
			}
			for _, tx := range tt.Texts() {
				if strings.Contains(tx, "NaN") || strings.Contains(tx, "Inf") {
					t.Errorf("刻度/文本不应出现非有限值：%q", tx)
				}
			}
			// 纵轴至少应画出若干刻度（被 NaN/Inf 污染时会一个刻度都没有）。
			yTicks := 0
			for _, tx := range tt.Texts() {
				if tx == "0" || tx == "2" || tx == "4" || tx == "6" || tx == "8" || tx == "10" || tx == "0.0" {
					yTicks++
				}
			}
			if yTicks == 0 {
				t.Errorf("纵轴刻度缺失（文本：%q）", tt.Texts())
			}
			// 选点仍应正常工作。
			if err := tt.Focus("测试趋势图"); err != nil {
				t.Fatalf("聚焦失败: %v", err)
			}
			tt.Key(0, ui.KeyHome)
			tt.Frame()
			if sel.Peek() != 0 {
				t.Errorf("Home 后选中 = %d, want 0", sel.Peek())
			}
		})
	}
}

// 负值应进入纵轴范围并可见（纯负数、混合正负），而不是落到图外。
func TestLineChartNegativeValuesInDomain(t *testing.T) {
	sel := ui.NewSignal(-1)
	pts := []LineChartPoint{
		{Label: "A", Value: -2, Count: 1},
		{Label: "B", Value: -5, Count: 1},
		{Label: "C", Value: -1, Count: 1},
	}
	view := func() {
		ui.Column().Style(s.Padding(12), s.Width(360)).Children(func() {
			LineChart(sel, pts, LineChartAriaLabel("负值图"))
		})
	}
	tt := ui.NewTester(view, 390, 300)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleImage, "负值图")
	if !ok {
		t.Fatal("负值图应可定位")
	}
	hasNegTick := false
	for _, tx := range tt.Texts() {
		if strings.HasPrefix(tx, "-") {
			hasNegTick = true
			break
		}
	}
	if !hasNegTick {
		t.Errorf("负值数据的纵轴应包含负刻度（文本：%q）", tt.Texts())
	}
	img := tt.Image()
	// 绘图区内应有蓝色曲线 / 数据点像素。
	b := info.Bounds
	if n := countBluePixels(img, b, int(b.X), int(b.Y), int(b.X+b.W), int(b.Y+b.H)); n < 20 {
		t.Errorf("负值曲线蓝色像素 = %d，期望至少 20（数据可能落在图外）", n)
	}
}

// 单点且 Count==0 时也应画一个圆点，否则零宽曲线完全不可见。
func TestLineChartSingleZeroCountPointStillVisible(t *testing.T) {
	sel := ui.NewSignal(-1)
	pts := []LineChartPoint{{Label: "唯一", Value: 3, Count: 0}}
	view := func() {
		ui.Column().Style(s.Padding(12), s.Width(360)).Children(func() {
			LineChart(sel, pts, LineChartAriaLabel("单点图"))
		})
	}
	tt := ui.NewTester(view, 390, 300)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleImage, "单点图")
	if !ok {
		t.Fatal("单点图应可定位")
	}
	b := info.Bounds
	img := tt.Image()
	if n := countBluePixels(img, b, int(b.X), int(b.Y), int(b.X+b.W), int(b.Y+b.H)); n < 10 {
		t.Errorf("单点 Count==0 时蓝色像素 = %d，期望至少 10（未画点会完全不可见）", n)
	}
}

// 显式 LineChartColor(s.Transparent) 应被尊重：零值颜色不能静默回退为主色。
func TestLineChartExplicitTransparentColor(t *testing.T) {
	sel := ui.NewSignal(-1)
	pts := []LineChartPoint{
		{Label: "A", Value: 4, Count: 1},
		{Label: "B", Value: 8, Count: 1},
		{Label: "C", Value: 6, Count: 1},
	}
	view := func() {
		ui.Column().Style(s.Padding(12), s.Width(360)).Children(func() {
			LineChart(sel, pts, LineChartAriaLabel("透明线图"), LineChartColor(s.Transparent))
		})
	}
	tt := ui.NewTester(view, 390, 300)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleImage, "透明线图")
	if !ok {
		t.Fatal("透明线图应可定位")
	}
	b := info.Bounds
	img := tt.Image()
	if n := countBluePixels(img, b, int(b.X), int(b.Y), int(b.X+b.W), int(b.Y+b.H)); n > 0 {
		t.Errorf("显式透明色时仍画出了 %d 个主色蓝像素（零值颜色被误当成未设置）", n)
	}
}

// CardFlush 让通栏子元素（红块）铺满时仍须被裁剪在卡片圆角/边界内。
func TestCardFlushClipsFullBleedChild(t *testing.T) {
	view := func() {
		ui.Column().Style(s.Padding(20), s.Width(220)).Children(func() {
			Card(func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(60), s.Background(s.Hex("#ff0000")))
			}, CardFlush(true), CardRadiusDIP(20), CardAriaLabel("flush 卡片"), CardOnClick(func() {}))
		})
	}
	tt := ui.NewTester(view, 260, 140)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleButton, "flush 卡片")
	if !ok {
		t.Fatal("找不到 flush 卡片")
	}
	img := tt.Image()
	if img == nil {
		t.Fatal("无渲染帧")
	}
	b := info.Bounds
	// 圆角外（卡片左上角外 2px 内）以及卡片底边外侧都不应出现红色。
	// 旧实现未裁剪时，通栏子元素会涂到圆角外侧 / 卡片 bounds 边缘。
	for _, pt := range []struct{ x, y int }{
		{int(b.X + 1), int(b.Y + 1)},
		{int(b.X + 1), int(b.Y + 5)},
		{int(b.X + 5), int(b.Y + 1)},
	} {
		if pt.x < 0 || pt.y < 0 || pt.x >= img.Bounds().Dx() || pt.y >= img.Bounds().Dy() {
			continue
		}
		px := img.RGBAAt(pt.x, pt.y)
		if px.R > 200 && px.G < 80 && px.B < 80 {
			t.Errorf("圆角外像素 (%d,%d) = %v 是子元素红色（未裁剪到卡片内）", pt.x, pt.y, px)
		}
	}
}

// 自定义底色的可点击 Card 按下时必须压暗该底色，而不是闪成默认 tok.Box 灰。
func TestCardCustomBackgroundPressedDoesNotFlashGray(t *testing.T) {
	hits := 0
	view := func() {
		ui.Column().Style(s.Padding(20), s.Width(220)).Children(func() {
			Card(func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(60))
			}, CardBackground(s.Hex("#ff0000")), CardRadiusDIP(8), CardAriaLabel("红色卡片"),
				CardOnClick(func() { hits++ }))
		})
	}
	tt := ui.NewTester(view, 260, 140)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleButton, "红色卡片")
	if !ok {
		t.Fatal("红色卡片应按 aria 定位")
	}
	b := info.Bounds
	center := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	tt.Press(center, 0)
	tt.Frame()
	img := tt.Image()
	if img == nil {
		t.Fatal("无渲染帧")
	}
	px := img.RGBAAt(int(center.X), int(center.Y))
	tt.Release(center)
	tt.Frame()
	if px.R < 180 || px.G > 100 || px.B > 100 {
		t.Errorf("按压态中心像素 = %v，期望红色底被压暗而不是变灰（旧实现为 tok.Box 灰）", px)
	}
	if hits != 1 {
		t.Errorf("点击回调次数 = %d, want 1", hits)
	}
}

// ButtonContent 且未设 ButtonAriaLabel 时，label 参数应作为可访问名回退。
func TestButtonContentLabelFallback(t *testing.T) {
	clicked := 0
	view := func() {
		Button("删除条目", ButtonContent(func() { Icon(IconDeleteOutline) }),
			ButtonFill(FillNone), ButtonOnClick(func() { clicked++ }))
	}
	tt := ui.NewTester(view, 200, 100)
	tt.Frame()
	if err := tt.Click("删除条目"); err != nil {
		t.Fatalf("未设 ButtonAriaLabel 时 label 参数应作为可访问名: %v", err)
	}
	if clicked != 1 {
		t.Errorf("点击次数 = %d, want 1", clicked)
	}
}

// ColorSwatchPicker：radiogroup + 每项 radio checked；重复点击当前项不触发 onChange；
// gap=0 应被接受；整组有可访问名。
func TestColorSwatchPickerSemantics(t *testing.T) {
	selected := ui.NewSignal(1)
	var got []int
	view := func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			ColorSwatchPicker(selected, []ColorSwatch{
				{Color: s.Hex("#ec4899"), Label: "主题颜色：粉色"},
				{Color: s.Hex("#06b6d4"), Label: "主题颜色：青色"},
			}, ColorSwatchGapDIP(0), ColorSwatchPickerAriaLabel("主题颜色"),
				ColorSwatchOnChange(func(i int) { got = append(got, i) }))
		})
	}
	tt := ui.NewTester(view, 390, 100)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleRadioGroup, "主题颜色"); !ok {
		t.Error("ColorSwatchPicker 应暴露带名字的 RoleRadioGroup")
	}
	info, ok := tt.AccessByRole(ui.RoleRadio, "主题颜色：青色")
	if !ok || !info.Checked {
		t.Fatalf("青色应为 checked radio: ok=%v info=%+v", ok, info)
	}
	// 点击已选中的青色：不触发 onChange。
	if err := tt.Click("主题颜色：青色"); err != nil {
		t.Fatalf("点击青色失败: %v", err)
	}
	tt.Frame()
	if len(got) != 0 {
		t.Errorf("重复点击已选项不应触发 onChange，得到 %v", got)
	}
	// 改选粉色：触发一次 [0]。
	if err := tt.Click("主题颜色：粉色"); err != nil {
		t.Fatalf("点击粉色失败: %v", err)
	}
	tt.Frame()
	if len(got) != 1 || got[0] != 0 || selected.Peek() != 0 {
		t.Errorf("点击粉色后 onChange=%v selected=%d, want [0] / 0", got, selected.Peek())
	}
}

// 长数值 / 长单位不能在 Grid 统计格里溢出到相邻格或竖排成多行。
func TestStatisticLongTextStaysInsideTile(t *testing.T) {
	longValue := "123456789012345678901"
	longUnit := "分钟长时间单位"
	view := func() {
		ui.Column().Style(s.Padding(12), s.Width(390)).Children(func() {
			Grid(3, func(i int) {
				if i == 0 {
					Statistic("累计", longValue, longUnit)
				} else {
					Statistic("打卡", "3", "次")
				}
			}, 3, GridGap(2))
		})
	}
	tt := ui.NewTester(view, 390, 160)
	tt.Frame()
	vr, ok := tt.Find(longValue)
	if !ok {
		t.Fatal("长数值文本应存在于渲染树")
	}
	ur, ok := tt.Find(longUnit)
	if !ok {
		t.Fatal("长单位文本应存在于渲染树")
	}
	// 第一格：x=12, 宽 = (390-24-16)/3 ≈ 116.7 -> 右边界约 128.7。
	if vr.X+vr.W > 130 {
		t.Errorf("长数值文本 X+W = %.1f，越过第一统计格右边界（约 128.7），会压到相邻格", vr.X+vr.W)
	}
	if vr.H > 28 {
		t.Errorf("长数值文本高度 = %.1f，应保持单行（<= 28）", vr.H)
	}
	if ur.H > 28 {
		t.Errorf("长单位文本高度 = %.1f，应保持单行（<= 28），不能竖排成多行", ur.H)
	}
}

// CalendarToday 覆盖今天；零值回退真实今天；PickerView 的默认范围随之固定。
func TestCalendarTodayOption(t *testing.T) {
	wantDay := time.Date(2026, 12, 20, 0, 0, 0, 0, time.Local)
	cfg := parseCalendarOptions([]CalendarOption{CalendarToday(wantDay)})
	if got := calendarTodayOf(cfg); !got.Equal(wantDay) {
		t.Errorf("calendarTodayOf = %v, want %v", got, wantDay)
	}
	zero := parseCalendarOptions(nil)
	if got := calendarTodayOf(zero); got.IsZero() || got.Hour() != 0 {
		t.Errorf("零值 CalendarToday 应回退真实今天（按天归零），得到 %v", got)
	}
	// Calendar 用 CalendarToday(2026-12-20) 渲染时，2026-12-20 应出现，且可被选中。
	day := ui.NewSignal(time.Date(2026, 12, 20, 0, 0, 0, 0, time.Local))
	view := func() {
		Column := ui.Column().Style(s.Padding(12), s.Width(390))
		Column.Children(func() {
			Calendar(day, CalendarToday(wantDay))
		})
	}
	tt := ui.NewTester(view, 390, 600)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "2026-12-20"); !ok {
		t.Errorf("CalendarToday 指定的日期格 2026-12-20 应存在")
	}
}

// CalendarRenderLabel 的超长内容必须被裁剪在固定高度格内，不能涂到下一行。
func TestCalendarRenderLabelClippedToCell(t *testing.T) {
	day := ui.NewSignal(time.Date(2026, 12, 20, 0, 0, 0, 0, time.Local))
	view := func() {
		ui.Column().Style(s.Padding(12), s.Width(390)).Children(func() {
			Calendar(day,
				CalendarCellHeightDIP(64),
				CalendarDayAriaLabel(func(d time.Time) string {
					return fmt.Sprintf("cell-%d-%d", int(d.Month()), d.Day())
				}),
				CalendarRenderLabel(func(d time.Time) ui.Element {
					if d.Day() != 20 {
						return ui.Element{}
					}
					return ui.Box().Style(s.Width(48), s.Height(90), s.Background(s.Hex("#ff0000")))
				}),
			)
		})
	}
	tt := ui.NewTester(view, 390, 620)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleButton, "cell-12-20")
	if !ok {
		t.Fatal("找不到 12-20 日期格")
	}
	b := info.Bounds
	img := tt.Image()
	if img == nil {
		t.Fatal("无渲染帧")
	}
	// 格底下方一行内不应出现红色（90px 高标签若未裁剪会流到下一行）。
	red := 0
	for y := int(b.Y + b.H - 1); y < int(b.Y+b.H+18); y++ {
		for x := int(b.X); x < int(b.X+b.W); x++ {
			if y < 0 || y >= img.Bounds().Dy() || x < 0 || x >= img.Bounds().Dx() {
				continue
			}
			px := img.RGBAAt(x, y)
			if px.R > 200 && px.G < 80 && px.B < 80 {
				red++
			}
		}
	}
	if red > 0 {
		t.Errorf("超长 CalendarRenderLabel 有 %d 个红色像素溢出到日期格下方（未裁剪）", red)
	}
}
