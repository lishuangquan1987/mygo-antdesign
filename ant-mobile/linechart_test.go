package antmobile

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// lineChartWeeklyPoints 返回 7 个点：前 6 个有记录，最后一天无记录（Count==0），
// 峰值在 Thursday（40）。
func lineChartWeeklyPoints() []LineChartPoint {
	return []LineChartPoint{
		{Label: "Mon", FullLabel: "Monday", Value: 10, Count: 1},
		{Label: "Tue", FullLabel: "Tuesday", Value: 25, Count: 2},
		{Label: "Wed", FullLabel: "Wednesday", Value: 15, Count: 1},
		{Label: "Thu", FullLabel: "Thursday", Value: 40, Count: 3},
		{Label: "Fri", FullLabel: "Friday", Value: 30, Count: 2},
		{Label: "Sat", FullLabel: "Saturday", Value: 20, Count: 1},
		{Label: "Sun", FullLabel: "Sunday", Value: 0, Count: 0},
	}
}

// lineChartSeqPoints 生成 n 个带唯一 ASCII 标签的点，值递增。
func lineChartSeqPoints(n int) []LineChartPoint {
	pts := make([]LineChartPoint, n)
	for i := range pts {
		pts[i] = LineChartPoint{
			Label:     fmt.Sprintf("L%02d", i),
			FullLabel: fmt.Sprintf("Label %02d", i),
			Value:     float64(i + 1),
			Count:     1,
		}
	}
	return pts
}

func lineChartTexts(tt *ui.Tester) map[string]bool {
	got := map[string]bool{}
	for _, text := range tt.Texts() {
		got[text] = true
	}
	return got
}

// nil selected 必须以 ASCII 消息 panic。
func TestLineChartNilSignalPanics(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("LineChart(nil, ...) 应 panic")
		}
		msg := fmt.Sprint(r)
		if !strings.Contains(msg, "selected signal must not be nil") {
			t.Errorf("panic 消息应说明 selected signal must not be nil，得到 %q", msg)
		}
		for _, ru := range msg {
			if ru > unicode.MaxASCII {
				t.Errorf("panic 消息应为 ASCII，发现 %q（%q）", ru, msg)
				break
			}
		}
	}()
	ui.NewTester(func() {
		LineChart(nil, lineChartWeeklyPoints(), LineChartAriaLabel("Line chart"))
	}, 360, 260)
}

// 空数据返回空的 ui.Box()，不渲染绘图区、文字，也不改动 selected。
func TestLineChartEmptyPoints(t *testing.T) {
	sel := ui.NewSignal(3)
	tt := ui.NewTester(func() {
		LineChart(sel, nil, LineChartAriaLabel("Empty chart"))
	}, 360, 260)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleImage, "Empty chart"); ok {
		t.Error("空数据不应渲染带朗读名的绘图区")
	}
	if texts := tt.Texts(); len(texts) != 0 {
		t.Errorf("空数据不应渲染文字: %v", texts)
	}
	if sel.Peek() != 3 {
		t.Errorf("空数据不应改动 selected: %d", sel.Peek())
	}
}

// 7 点图：默认朗读名可定位、可聚焦；键盘 ←/→/Home/End/Enter/Space/Esc
// 正确选点并同步 Description；Mods 修饰键被忽略；仅键盘选点会 Announce。
func TestLineChartKeyboardSelectionAndDescription(t *testing.T) {
	sel := ui.NewSignal(-1)
	pts := lineChartWeeklyPoints()
	tt := ui.NewTester(func() {
		LineChart(sel, pts, LineChartOverview("Weekly minutes"), LineChartUnit(" min"))
	}, 360, 280)

	info, ok := tt.AccessByRole(ui.RoleImage, "折线图")
	if !ok {
		t.Fatalf("默认朗读名应为折线图；AccessAll=%+v", tt.AccessAll())
	}
	if !info.Focusable {
		t.Errorf("绘图区应可聚焦: %+v", info)
	}
	if info.Description != "Weekly minutes" {
		t.Fatalf("未选点时 description = %q，want %q", info.Description, "Weekly minutes")
	}
	desc := func() string {
		t.Helper()
		info, ok := tt.AccessByRole(ui.RoleImage, "折线图")
		if !ok {
			t.Fatal("找不到朗读名为折线图的绘图区")
		}
		return info.Description
	}
	if err := tt.Focus("折线图"); err != nil {
		t.Fatalf("聚焦图表失败: %v", err)
	}
	if !tt.Focused("折线图") {
		t.Fatal("图表应获得键盘焦点")
	}

	// 带修饰键时不响应。
	tt.Key(ui.Shift, ui.KeyRight)
	tt.Key(ui.Ctrl, ui.KeyHome)
	tt.Key(ui.Alt, ui.KeyEnd)
	if sel.Peek() != -1 {
		t.Fatalf("Mods 非零的键不应选点，selected=%d", sel.Peek())
	}

	tt.Key(0, ui.KeyRight)
	if sel.Peek() != 0 {
		t.Fatalf("Right 从未选中应选首点，selected=%d", sel.Peek())
	}
	if got, want := desc(), "Weekly minutes，已选 Monday：10 min"; got != want {
		t.Errorf("选点 0 后 description = %q，want %q", got, want)
	}

	tt.Key(0, ui.KeyRight)
	if sel.Peek() != 1 {
		t.Fatalf("Right 应到索引 1，selected=%d", sel.Peek())
	}
	if got, want := desc(), "Weekly minutes，已选 Tuesday：25 min"; got != want {
		t.Errorf("选点 1 后 description = %q，want %q", got, want)
	}

	tt.Key(0, ui.KeyLeft)
	if sel.Peek() != 0 {
		t.Fatalf("Left 应回索引 0，selected=%d", sel.Peek())
	}
	tt.Key(0, ui.KeyLeft) // 已在首点，不越界
	if sel.Peek() != 0 {
		t.Fatalf("首点继续 Left 不应越界，selected=%d", sel.Peek())
	}

	tt.Key(0, ui.KeyEnd)
	if sel.Peek() != 6 {
		t.Fatalf("End 应到末点，selected=%d", sel.Peek())
	}
	if got, want := desc(), "Weekly minutes，已选 Sunday：0 min（0）"; got != want {
		t.Errorf("Count==0 的点仍可选且描述带（0）：%q，want %q", got, want)
	}
	tt.Key(0, ui.KeyRight) // 已在末点，不越界
	if sel.Peek() != 6 {
		t.Fatalf("末点继续 Right 不应越界，selected=%d", sel.Peek())
	}

	tt.Key(0, ui.KeyHome)
	if sel.Peek() != 0 {
		t.Fatalf("Home 应到首点，selected=%d", sel.Peek())
	}

	tt.Key(0, ui.KeyEscape)
	if sel.Peek() != -1 {
		t.Fatalf("Esc 应清除选择，selected=%d", sel.Peek())
	}
	if got := desc(); got != "Weekly minutes" {
		t.Errorf("Esc 后 description 应回到概览 %q，得到 %q", "Weekly minutes", got)
	}
	tt.Key(0, ui.KeyEscape) // 未选中时 Esc 不消费
	if sel.Peek() != -1 {
		t.Fatalf("未选中时 Esc 不应改动 selected: %d", sel.Peek())
	}

	tt.Key(0, ui.KeyEnter)
	if sel.Peek() != 0 {
		t.Fatalf("Enter 未选中时应选首点，selected=%d", sel.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeySpace)
	if sel.Peek() != 0 {
		t.Fatalf("Space 未选中时应选首点，selected=%d", sel.Peek())
	}
	tt.Key(0, ui.KeyEscape)

	// 读屏器：只有键盘选点 Announce；指针选点不 Announce。
	tt.UseScreenReader()
	tt.Announcements() // 丢弃之前的内容
	tt.Key(0, ui.KeyRight)
	if got, want := tt.Announcements(), []string{"Monday：10 min"}; !slices.Equal(got, want) {
		t.Errorf("Right 选点 0 的 Announce = %q，want %q", got, want)
	}
	tt.Key(0, ui.KeyRight)
	if got, want := tt.Announcements(), []string{"Tuesday：25 min"}; !slices.Equal(got, want) {
		t.Errorf("Right 选点 1 的 Announce = %q，want %q", got, want)
	}
	tt.Key(0, ui.KeyEnd)
	if got, want := tt.Announcements(), []string{"Sunday：0 min（0）"}; !slices.Equal(got, want) {
		t.Errorf("End 选末点的 Announce = %q，want %q", got, want)
	}
	tt.Key(0, ui.KeyEnd) // 已在末点：不重复朗读
	if got := tt.Announcements(); len(got) != 0 {
		t.Errorf("已在末点时 End 不应重复 Announce，得到 %q", got)
	}
	tt.Key(0, ui.KeyHome)
	if got, want := tt.Announcements(), []string{"Monday：10 min"}; !slices.Equal(got, want) {
		t.Errorf("Home 的 Announce = %q，want %q", got, want)
	}

	r, ok := tt.Find("折线图")
	if !ok {
		t.Fatal("找不到绘图区 bounds")
	}
	tt.MoveTo(ui.Point{X: r.X + r.W*0.805, Y: r.Center().Y})
	if sel.Peek() != 5 {
		t.Fatalf("划过绘图区应选到最近点 5，selected=%d", sel.Peek())
	}
	if got := tt.Announcements(); len(got) != 0 {
		t.Errorf("指针选点不应 Announce，得到 %q", got)
	}
}

// LineChartDescription 设定后直接作为根 Description（原样保留业务措辞），
// 同时 LineChartDescribePoint 仍用于键盘 Announce。
func TestLineChartDescriptionOption(t *testing.T) {
	sel := ui.NewSignal(-1)
	pts := []LineChartPoint{
		{Label: "Mon", FullLabel: "Monday", Value: 10, Count: 1},
		{Label: "Tue", FullLabel: "Tuesday", Value: 0, Count: 0},
		{Label: "Wed", FullLabel: "Wednesday", Value: 5, Count: 2},
	}
	tt := ui.NewTester(func() {
		LineChart(sel, pts,
			LineChartAriaLabel("Weekly trend"),
			LineChartOverview("overview ignored"),
			LineChartDescribePoint(func(i int, p LineChartPoint) string {
				return fmt.Sprintf("P%d %s", i, p.FullLabel)
			}),
			LineChartDescription(func(selected int) string {
				if selected < 0 {
					return "no selection"
				}
				return fmt.Sprintf("selected %d", selected)
			}),
		)
	}, 340, 260)

	desc := func() string {
		t.Helper()
		info, ok := tt.AccessByRole(ui.RoleImage, "Weekly trend")
		if !ok {
			t.Fatalf("找不到 Weekly trend：AccessAll=%+v", tt.AccessAll())
		}
		return info.Description
	}
	if got := desc(); got != "no selection" {
		t.Fatalf("未选点时自定义 description = %q，want %q", got, "no selection")
	}
	if err := tt.Focus("Weekly trend"); err != nil {
		t.Fatalf("聚焦 Weekly trend 失败: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	if got := desc(); got != "selected 0" {
		t.Errorf("选点 0 时自定义 description = %q，want %q", got, "selected 0")
	}
	tt.Key(0, ui.KeyRight)
	if got := desc(); got != "selected 1" {
		t.Errorf("选点 1 时自定义 description = %q，want %q", got, "selected 1")
	}
	// 直接写信号，描述也应跟随。
	sel.Set(2)
	tt.Frame()
	if got := desc(); got != "selected 2" {
		t.Errorf("外部 Set(2) 后 description = %q，want %q", got, "selected 2")
	}
	sel.Set(-1)
	tt.Frame()
	if got := desc(); got != "no selection" {
		t.Errorf("外部 Set(-1) 后 description = %q，want %q", got, "no selection")
	}

	// Announce 走 LineChartDescribePoint，而不是 LineChartDescription。
	tt.UseScreenReader()
	tt.Announcements()
	tt.Key(0, ui.KeyRight)
	if got, want := tt.Announcements(), []string{"P0 Monday"}; !slices.Equal(got, want) {
		t.Errorf("自定义 DescribePoint 的 Announce = %q，want %q", got, want)
	}
	tt.Key(0, ui.KeyRight)
	if got, want := tt.Announcements(), []string{"P1 Tuesday"}; !slices.Equal(got, want) {
		t.Errorf("自定义 DescribePoint 的 Announce = %q，want %q", got, want)
	}
	tt.Key(0, ui.KeyRight)
	if got, want := tt.Announcements(), []string{"P2 Wednesday"}; !slices.Equal(got, want) {
		t.Errorf("自定义 DescribePoint 的 Announce = %q，want %q", got, want)
	}
}

// 默认点描述：FullLabel（缺省回退 Label）+ 格式化 Value + Unit，Count==0 追加 (0)；
// 未传 Overview 时描述就是点文案；LineChartValueFormat 生效。
func TestLineChartDefaultDescribePoint(t *testing.T) {
	sel := ui.NewSignal(-1)
	pts := []LineChartPoint{
		{Label: "A", Value: 1.23456, Count: 2},
		{Label: "B", FullLabel: "Bee", Value: 3.14159, Count: 0},
	}
	tt := ui.NewTester(func() {
		LineChart(sel, pts,
			LineChartAriaLabel("Formatted"),
			LineChartUnit(" pts"),
			LineChartValueFormat(func(v float64) string {
				return strconv.FormatFloat(v, 'f', 1, 64)
			}),
		)
	}, 340, 240)

	desc := func() string {
		t.Helper()
		info, ok := tt.AccessByRole(ui.RoleImage, "Formatted")
		if !ok {
			t.Fatalf("找不到 Formatted：AccessAll=%+v", tt.AccessAll())
		}
		return info.Description
	}
	if got := desc(); got != "" {
		t.Errorf("未传 Overview 且未选点时 description 应为空，得到 %q", got)
	}
	if err := tt.Focus("Formatted"); err != nil {
		t.Fatalf("聚焦 Formatted 失败: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	if got, want := desc(), "A：1.2 pts"; got != want {
		t.Errorf("FullLabel 缺省回退 Label 的描述 = %q，want %q", got, want)
	}
	tt.Key(0, ui.KeyRight)
	if got, want := desc(), "Bee：3.1 pts（0）"; got != want {
		t.Errorf("Count==0 的描述 = %q，want %q", got, want)
	}

	// 默认 ValueFormat：strconv.FormatFloat(v, 'f', -1, 64)，不加 Unit。
	sel2 := ui.NewSignal(-1)
	tt2 := ui.NewTester(func() {
		LineChart(sel2, []LineChartPoint{{Label: "Half", Value: 2.5, Count: 1}}, LineChartOverview("Overview"))
	}, 300, 200)
	if err := tt2.Focus("折线图"); err != nil {
		t.Fatalf("聚焦默认图表失败: %v", err)
	}
	tt2.Key(0, ui.KeyRight)
	info, ok := tt2.AccessByRole(ui.RoleImage, "折线图")
	if !ok {
		t.Fatal("找不到默认图表")
	}
	if want := "Overview，已选 Half：2.5"; info.Description != want {
		t.Errorf("默认 ValueFormat 描述 = %q，want %q", info.Description, want)
	}
}

// 点按 / 拖动 / 鼠标划过都按最近点选点；离开图表后保留选择；Description 随点击更新。
func TestLineChartPointerSelection(t *testing.T) {
	sel := ui.NewSignal(-1)
	pts := lineChartWeeklyPoints()
	tt := ui.NewTester(func() {
		LineChart(sel, pts, LineChartAriaLabel("Weekly trend"), LineChartOverview("Weekly minutes"), LineChartUnit(" min"))
	}, 360, 280)

	r, ok := tt.Find("Weekly trend")
	if !ok || r.W <= 0 || r.H <= 0 {
		t.Fatalf("找不到绘图区或尺寸无效: ok=%v r=%+v", ok, r)
	}
	cy := r.Center().Y

	// 点按绘图区正中：7 点图第 4 个点 x=0.505 最近。
	tt.ClickAt(ui.Point{X: r.X + r.W*0.5, Y: cy})
	if sel.Peek() != 3 {
		t.Fatalf("点按正中应选最近点 3，selected=%d", sel.Peek())
	}
	if info, ok := tt.AccessByRole(ui.RoleImage, "Weekly trend"); !ok || info.Description != "Weekly minutes，已选 Thursday：40 min" {
		t.Errorf("点按后 description 未同步：ok=%v info=%+v", ok, info)
	}

	// 点按最右 / 最左：吸附到首尾点。
	tt.ClickAt(ui.Point{X: r.X + r.W*0.98, Y: cy})
	if sel.Peek() != 6 {
		t.Fatalf("点按最右应选末点 6，selected=%d", sel.Peek())
	}
	tt.ClickAt(ui.Point{X: r.X + r.W*0.02, Y: cy})
	if sel.Peek() != 0 {
		t.Fatalf("点按最左应选首点 0，selected=%d", sel.Peek())
	}

	// 鼠标划过：x=0.36 最近的刻度是 Wed（0.355）。
	tt.MoveTo(ui.Point{X: r.X + r.W*0.36, Y: cy})
	if sel.Peek() != 2 {
		t.Fatalf("划过 x=0.36 应选最近点 2，selected=%d", sel.Peek())
	}

	// 指针离开图表后保留选择。
	tt.MoveTo(ui.Point{X: 2, Y: r.Y + r.H + 40})
	if sel.Peek() != 2 {
		t.Fatalf("指针离开后应保留选择 2，selected=%d", sel.Peek())
	}

	// 拖动：从第 2 点（x=0.205）拖到第 6 点（x=0.805），拖动过程中随最近点更新。
	tt.PressButton(ui.Point{X: r.X + r.W*0.205, Y: cy}, 0, 1)
	if sel.Peek() != 1 {
		t.Fatalf("按下第 2 点位置应选 1，selected=%d", sel.Peek())
	}
	tt.MoveTo(ui.Point{X: r.X + r.W*0.355, Y: cy})
	if sel.Peek() != 2 {
		t.Fatalf("拖动到第 3 点位置应选 2，selected=%d", sel.Peek())
	}
	tt.MoveTo(ui.Point{X: r.X + r.W*0.805, Y: cy})
	if sel.Peek() != 5 {
		t.Fatalf("拖动到第 6 点位置应选 5，selected=%d", sel.Peek())
	}
	tt.ReleaseButton(ui.Point{X: r.X + r.W*0.805, Y: cy}, 0)
	if sel.Peek() != 5 {
		t.Fatalf("松开后应保持选择 5，selected=%d", sel.Peek())
	}
}

// 自动 x 刻度：7 点全部；30 点 {0,5,10,15,20,25,29}；12 点 {0,2,4,6,8,10}；
// 其余长度不足 7 点全部，否则至多 7 个均匀索引。
func TestLineChartAutoXTicks(t *testing.T) {
	cases := []struct {
		n       int
		want    []int
		notWant []int
	}{
		{7, []int{0, 1, 2, 3, 4, 5, 6}, nil},
		{30, []int{0, 5, 10, 15, 20, 25, 29}, []int{1, 4, 28}},
		{12, []int{0, 2, 4, 6, 8, 10}, []int{1, 11}},
		{10, []int{0, 2, 3, 5, 6, 8, 9}, []int{1, 4, 7}},
		{3, []int{0, 1, 2}, nil},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("n=%d", tc.n), func(t *testing.T) {
			sel := ui.NewSignal(-1)
			pts := lineChartSeqPoints(tc.n)
			tt := ui.NewTester(func() {
				LineChart(sel, pts, LineChartAriaLabel("Ticks"))
			}, 360, 260)
			tt.Frame()
			got := lineChartTexts(tt)
			for _, i := range tc.want {
				if label := fmt.Sprintf("L%02d", i); !got[label] {
					t.Errorf("%d 点图自动刻度应包含索引 %d（%s），得到文本 %v", tc.n, i, label, tt.Texts())
				}
			}
			for _, i := range tc.notWant {
				if label := fmt.Sprintf("L%02d", i); got[label] {
					t.Errorf("%d 点图自动刻度不应包含索引 %d（%s）", tc.n, i, label)
				}
			}
		})
	}
}

// 显式 LineChartXTicks 只标注给定索引，越界索引忽略。
func TestLineChartExplicitXTicks(t *testing.T) {
	sel := ui.NewSignal(-1)
	pts := lineChartSeqPoints(7)
	tt := ui.NewTester(func() {
		LineChart(sel, pts,
			LineChartAriaLabel("Ticks"),
			LineChartXTicks([]int{1, 3, 99, -2, 6}),
		)
	}, 360, 260)
	tt.Frame()
	got := lineChartTexts(tt)
	for _, i := range []int{0, 2, 4, 5} {
		if label := fmt.Sprintf("L%02d", i); got[label] {
			t.Errorf("显式刻度不应显示未指定索引 %d（%s）", i, label)
		}
	}
	for _, i := range []int{1, 3, 6} {
		if label := fmt.Sprintf("L%02d", i); !got[label] {
			t.Errorf("显式刻度应显示指定索引 %d（%s），得到文本 %v", i, label, tt.Texts())
		}
	}
	// 显式传给 LineChartXTicks 的切片之后被调用方修改，不应影响已构建的图。
	ticks := []int{0}
	tt2 := ui.NewTester(func() {
		LineChart(ui.NewSignal(-1), pts, LineChartAriaLabel("Ticks"), LineChartXTicks(ticks))
	}, 360, 260)
	ticks[0] = 5
	tt2.Frame()
	got2 := lineChartTexts(tt2)
	if !got2["L00"] || got2["L05"] {
		t.Errorf("LineChartXTicks 应保留调用时的切片副本：texts=%v", tt2.Texts())
	}
}

// Height / Color / ShowPeak / nil 选项：默认高度 214、自定义高度生效，其余选项可构建。
func TestLineChartHeightAndOptions(t *testing.T) {
	sel := ui.NewSignal(-1)
	pts := lineChartWeeklyPoints()
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			ui.Box().Label("default-height").Children(func() {
				LineChart(sel, pts, LineChartAriaLabel("Default chart"))
			})
			ui.Box().Label("custom-height").Children(func() {
				LineChart(sel, pts,
					LineChartAriaLabel("Custom chart"),
					LineChartHeightDIP(140),
					LineChartColor(s.Hex("#ff6600")),
					LineChartShowPeak(false),
					LineChartOverview("Custom overview"),
					LineChartDescription(nil),
					LineChartDescribePoint(nil),
					LineChartValueFormat(nil),
				)
			})
		})
	}, 360, 420)
	tt.Frame()
	def, ok := tt.Find("default-height")
	if !ok {
		t.Fatal("找不到 default-height 外层")
	}
	if math.Abs(float64(def.H-214)) > 0.5 {
		t.Errorf("默认整图高度 = %v，want 214", def.H)
	}
	custom, ok := tt.Find("custom-height")
	if !ok {
		t.Fatal("找不到 custom-height 外层")
	}
	if math.Abs(float64(custom.H-140)) > 0.5 {
		t.Errorf("LineChartHeightDIP(140) 整图高度 = %v，want 140", custom.H)
	}
	if _, ok := tt.AccessByRole(ui.RoleImage, "Custom chart"); !ok {
		t.Errorf("自定义高度图表应可定位：AccessAll=%+v", tt.AccessAll())
	}
	if info, ok := tt.AccessByRole(ui.RoleImage, "Custom chart"); ok && info.Description != "Custom overview" {
		t.Errorf("nil Description 应回退默认描述，得到 %q", info.Description)
	}
}

// 默认朗读名及点描述/选中拼接格式都应来自 Locale，可被 SetLocale 整体替换。
func TestLineChartLocaleDefaults(t *testing.T) {
	old := CurrentLocale()
	defer SetLocale(old)
	l := DefaultLocale()
	l.LineChartAria = "趋势图"
	l.LineChartPointFormat = "%s=%s%s"
	l.LineChartZeroCountFormat = "%s (零)"
	l.LineChartSelectedFormat = "%s；选中 %s"
	SetLocale(l)

	sel := ui.NewSignal(-1)
	pts := []LineChartPoint{
		{Label: "Mon", Value: 10, Count: 1},
		{Label: "Tue", Value: 0, Count: 0},
	}
	tt := ui.NewTester(func() {
		LineChart(sel, pts, LineChartOverview("概览"))
	}, 360, 280)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleImage, "趋势图")
	if !ok {
		t.Fatalf("默认朗读名应取 Locale.LineChartAria：AccessAll=%+v", tt.AccessAll())
	}
	if info.Description != "概览" {
		t.Errorf("未选点时 Description = %q, want 概览", info.Description)
	}
	if err := tt.Focus("趋势图"); err != nil {
		t.Fatalf("聚焦趋势图失败: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	info, _ = tt.AccessByRole(ui.RoleImage, "趋势图")
	if want := "概览；选中 Mon=10"; info.Description != want {
		t.Errorf("选点 0 Description = %q, want %q", info.Description, want)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	info, _ = tt.AccessByRole(ui.RoleImage, "趋势图")
	if want := "概览；选中 Tue=0 (零)"; info.Description != want {
		t.Errorf("选点 1 Description = %q, want %q", info.Description, want)
	}
}

// DefaultLocale 的 LineChart 默认文案应为简体中文，且不传函数选项的通用
// 场景直接得到中文读屏文案。
func TestLineChartDefaultLocaleIsChinese(t *testing.T) {
	def := DefaultLocale()
	if def.LineChartAria != "折线图" ||
		def.LineChartPointFormat != "%s：%s%s" ||
		def.LineChartZeroCountFormat != "%s（0）" ||
		def.LineChartSelectedFormat != "%s，已选 %s" {
		t.Fatalf("DefaultLocale 的 LineChart 默认文案应为简体中文：aria=%q point=%q zero=%q selected=%q",
			def.LineChartAria, def.LineChartPointFormat, def.LineChartZeroCountFormat, def.LineChartSelectedFormat)
	}
	old := CurrentLocale()
	defer SetLocale(old)
	SetLocale(DefaultLocale())

	sel := ui.NewSignal(-1)
	pts := []LineChartPoint{
		{Label: "Mon", Value: 10, Count: 1},
		{Label: "Tue", Value: 0, Count: 0},
	}
	tt := ui.NewTester(func() {
		LineChart(sel, pts)
	}, 360, 280)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleImage, "折线图"); !ok {
		t.Fatalf("默认绘图区朗读名应为折线图：AccessAll=%+v", tt.AccessAll())
	}
	if err := tt.Focus("折线图"); err != nil {
		t.Fatalf("聚焦折线图失败: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	info, _ := tt.AccessByRole(ui.RoleImage, "折线图")
	if info.Description != "Mon：10" {
		t.Errorf("默认点描述 = %q, want 中文格式 %q", info.Description, "Mon：10")
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	info, _ = tt.AccessByRole(ui.RoleImage, "折线图")
	if info.Description != "Tue：0（0）" {
		t.Errorf("默认 Count==0 描述 = %q, want 中文格式 %q", info.Description, "Tue：0（0）")
	}
}
