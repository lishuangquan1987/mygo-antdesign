package antmobile

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 本文件覆盖 Calendar 的可扩展选项：周起始日、自定义日期格高度 /
// 标签 / 朗读名、隐藏头部、外部可见月份绑定、月份变化回调，以及
// CalendarAllowClear(false) 下重复点击已选日期仍触发 OnChoose。

func calendarExtDate(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.Local)
}

func calendarExtSignal(y int, m time.Month, d int) *ui.Signal[time.Time] {
	return ui.NewSignal(calendarExtDate(y, m, d))
}

// calendarExtCell 按无障碍朗读名查找日期格及其布局框。
func calendarExtCell(t *testing.T, tt *ui.Tester, aria string) ui.AccessInfo {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleButton, aria)
	if !ok {
		t.Fatalf("未找到朗读名为 %q 的日期格；texts=%q", aria, tt.Texts())
	}
	return info
}

// calendarExtTextOrder 断言 want 中的文本按给定顺序依次出现在可见文本树中。
// 用于验证星期标题行的排列顺序。
func calendarExtTextOrder(t *testing.T, tt *ui.Tester, want []string) {
	t.Helper()
	texts := tt.Texts()
	last := -1
	for _, w := range want {
		idx := -1
		for i, s := range texts {
			if s == w {
				idx = i
				break
			}
		}
		if idx < 0 {
			t.Fatalf("未显示文本 %q；texts=%q", w, texts)
		}
		if idx <= last {
			t.Fatalf("文本 %q 出现顺序不符，want 依次为 %q；texts=%q", w, want, texts)
		}
		last = idx
	}
}

func calendarExtClose(a, b float32) bool {
	const eps = float32(0.75)
	return a-b < eps && b-a < eps
}

func calendarExtWithin(inner, outer ui.Rect) bool {
	const eps = float32(0.75)
	return inner.X >= outer.X-eps && inner.Y >= outer.Y-eps &&
		inner.X+inner.W <= outer.X+outer.W+eps &&
		inner.Y+inner.H <= outer.Y+outer.H+eps
}

// TestCalendarWeekStartDefaultSunday 默认（未传 CalendarWeekStart）保持
// 周日起始的星期行与列偏移（2026-12-01 周二位于 11-29 周日、11-30 周一
// 之后），默认格高仍为 48，CalendarCellHeightDIP(<=0) 回退默认。
func TestCalendarWeekStartDefaultSunday(t *testing.T) {
	day := calendarExtSignal(2026, time.December, 10)
	tt := ui.NewTester(func() { Calendar(day) }, 390, 620)
	tt.Frame()

	wd := calendarWeekdays()
	calendarExtTextOrder(t, tt, wd)

	sun := calendarExtCell(t, tt, "2026-11-29") // 周日
	mon := calendarExtCell(t, tt, "2026-11-30") // 周一
	tue := calendarExtCell(t, tt, "2026-12-01") // 周二
	sat := calendarExtCell(t, tt, "2026-12-05") // 周六，首行末列
	nextSun := calendarExtCell(t, tt, "2026-12-06")
	nextMon := calendarExtCell(t, tt, "2026-12-07")

	if !(sun.Bounds.X < mon.Bounds.X && mon.Bounds.X < tue.Bounds.X && tue.Bounds.X < sat.Bounds.X) {
		t.Errorf("默认周日起始：首行列顺序应为 11-29 / 11-30 / 12-01 / 12-05，X=%v/%v/%v/%v",
			sun.Bounds.X, mon.Bounds.X, tue.Bounds.X, sat.Bounds.X)
	}
	if !calendarExtClose(sun.Bounds.Y, tue.Bounds.Y) || !calendarExtClose(tue.Bounds.Y, sat.Bounds.Y) {
		t.Errorf("默认周日起始：11-29、12-01、12-05 应在同一行，Y=%v/%v/%v",
			sun.Bounds.Y, tue.Bounds.Y, sat.Bounds.Y)
	}
	if !(nextSun.Bounds.Y > sat.Bounds.Y) {
		t.Errorf("默认周日起始：12-06 应在下一行，Y=%v/%v", nextSun.Bounds.Y, sat.Bounds.Y)
	}
	if !calendarExtClose(nextSun.Bounds.X, sun.Bounds.X) || !calendarExtClose(nextMon.Bounds.X, mon.Bounds.X) {
		t.Errorf("默认周日起始：12-06 应与 11-29 同列、12-07 应与 11-30 同列，X=%v/%v/%v/%v",
			nextSun.Bounds.X, sun.Bounds.X, nextMon.Bounds.X, mon.Bounds.X)
	}
	if !calendarExtClose(tue.Bounds.H, 48) {
		t.Errorf("默认日期格高应为 48，got %v", tue.Bounds.H)
	}

	fallbackTT := ui.NewTester(func() {
		Calendar(day, CalendarCellHeightDIP(0), CalendarCellHeightDIP(-1))
	}, 390, 620)
	fallbackTT.Frame()
	if got := calendarExtCell(t, fallbackTT, "2026-12-01").Bounds.H; !calendarExtClose(got, 48) {
		t.Errorf("CalendarCellHeightDIP(<=0) 应回退默认 48，got %v", got)
	}
}

// TestCalendarWeekStartMonday Monday 起始时星期行旋转为 一..日，网格
// 列偏移同步调整：2026-12-01（周二）在 11-30（周一）右侧一列，
// 12-06（周日）落在首行末列，12-07（周一）换行回到首列。
func TestCalendarWeekStartMonday(t *testing.T) {
	day := calendarExtSignal(2026, time.December, 10)
	tt := ui.NewTester(func() {
		Calendar(day, CalendarWeekStart(time.Monday))
	}, 390, 620)
	tt.Frame()

	wd := calendarWeekdays()
	wantOrder := []string{wd[1], wd[2], wd[3], wd[4], wd[5], wd[6], wd[0]}
	calendarExtTextOrder(t, tt, wantOrder)

	mon := calendarExtCell(t, tt, "2026-11-30") // 周一，首行首列
	tue := calendarExtCell(t, tt, "2026-12-01") // 周二，首行第二列
	sun := calendarExtCell(t, tt, "2026-12-06") // 周日，首行末列
	nextMon := calendarExtCell(t, tt, "2026-12-07")
	nextTue := calendarExtCell(t, tt, "2026-12-08")

	if !(mon.Bounds.X < tue.Bounds.X && tue.Bounds.X < sun.Bounds.X) {
		t.Errorf("周一起始：首行列顺序应为 11-30 / 12-01 / 12-06，X=%v/%v/%v",
			mon.Bounds.X, tue.Bounds.X, sun.Bounds.X)
	}
	if !calendarExtClose(mon.Bounds.Y, tue.Bounds.Y) || !calendarExtClose(tue.Bounds.Y, sun.Bounds.Y) {
		t.Errorf("周一起始：11-30、12-01、12-06 应同一行，Y=%v/%v/%v",
			mon.Bounds.Y, tue.Bounds.Y, sun.Bounds.Y)
	}
	if !(nextMon.Bounds.Y > sun.Bounds.Y) {
		t.Errorf("周一起始：12-07 应在 12-06 下一行，Y=%v/%v", nextMon.Bounds.Y, sun.Bounds.Y)
	}
	if !calendarExtClose(nextMon.Bounds.X, mon.Bounds.X) {
		t.Errorf("周一起始：12-07 应与 11-30 同为周一列，X=%v/%v", nextMon.Bounds.X, mon.Bounds.X)
	}
	if !calendarExtClose(nextTue.Bounds.X, tue.Bounds.X) {
		t.Errorf("周一起始：12-08 应与 12-01 同为周二列，X=%v/%v", nextTue.Bounds.X, tue.Bounds.X)
	}
	if !calendarExtClose(nextMon.Bounds.Y, nextTue.Bounds.Y) {
		t.Errorf("周一起始：12-07 与 12-08 应同一行，Y=%v/%v", nextMon.Bounds.Y, nextTue.Bounds.Y)
	}
}

// TestCalendarRenderLabelAndAria 自定义标签对全部 42 格（含相邻月、返回
// 零值 Element 的格）生效并位于日期格列内；CalendarCellHeightDIP(64) 生效；
// CalendarDayAriaLabel 取代默认 ISO 朗读名且保留按钮 / 选中语义；点击可
// 回写信号并触发 OnChoose。
func TestCalendarRenderLabelAndAria(t *testing.T) {
	day := calendarExtSignal(2026, time.December, 10)
	var chosen []time.Time
	labels := map[string]string{
		"2026-11-30": "补签", // 相邻月日期同样调用 renderLabel
		"2026-12-01": "阅读",
		"2026-12-18": "+1",
	}
	seen := map[string]bool{}
	view := func() {
		Calendar(day,
			CalendarWeekStart(time.Monday),
			CalendarCellHeightDIP(64),
			CalendarRenderLabel(func(d time.Time) ui.Element {
				seen[d.Format("2006-01-02")] = true
				if text, ok := labels[d.Format("2006-01-02")]; ok {
					return ui.Text(text)
				}
				return ui.Element{}
			}),
			CalendarDayAriaLabel(func(d time.Time) string {
				return fmt.Sprintf("%d月%d日 已打卡", int(d.Month()), d.Day())
			}),
			CalendarOnChoose(func(d time.Time) { chosen = append(chosen, d) }),
		)
	}
	tt := ui.NewTester(view, 390, 680)
	tt.Frame()

	if len(seen) != 42 {
		t.Fatalf("CalendarRenderLabel 应对月视图 42 个日期格逐一调用，实际覆盖 %d 个日期", len(seen))
	}
	for _, key := range []string{"2026-11-30", "2026-12-01", "2026-12-18", "2027-01-10"} {
		if !seen[key] {
			t.Errorf("CalendarRenderLabel 未收到日期 %s", key)
		}
	}
	for _, text := range []string{"补签", "阅读", "+1"} {
		if !tt.HasExactText(text) {
			t.Errorf("自定义标签 %q 应显示；texts=%q", text, tt.Texts())
		}
	}

	cell := calendarExtCell(t, tt, "12月1日 已打卡")
	if !calendarExtClose(cell.Bounds.H, 64) {
		t.Errorf("CalendarCellHeightDIP(64) 后日期格高应为 64，got %v", cell.Bounds.H)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "2026-12-01"); ok {
		t.Error("设置 CalendarDayAriaLabel 后不应再暴露默认 ISO 朗读名 2026-12-01")
	}
	labelBox, ok := tt.Find("阅读")
	if !ok {
		t.Fatal("标签「阅读」应可定位")
	}
	if !calendarExtWithin(labelBox, cell.Bounds) {
		t.Errorf("标签「阅读」应位于 12-01 日期格内：label=%+v cell=%+v", labelBox, cell.Bounds)
	}
	if numBox, ok := tt.Find("1"); ok && labelBox.Y <= numBox.Y {
		t.Errorf("标签应在日期数字下方：label.Y=%v number.Y=%v", labelBox.Y, numBox.Y)
	}

	// 返回零值 Element 的日期格仍渲染并可点击。
	if err := tt.Click("12月2日 已打卡"); err != nil {
		t.Fatalf("点击 12-02 失败: %v", err)
	}
	tt.Frame()
	if len(chosen) != 1 || chosen[0].Day() != 2 || day.Get().Day() != 2 {
		t.Fatalf("点击零标签日期格后应选中 12-02：chosen=%v day=%v", chosen, day.Get())
	}

	// 点击带自定义标签的日期格：更新信号、触发 OnChoose、选中语义刷新。
	if err := tt.Click("12月18日 已打卡"); err != nil {
		t.Fatalf("点击 12-18 失败: %v", err)
	}
	tt.Frame()
	if len(chosen) != 2 || chosen[1].Day() != 18 || day.Get().Day() != 18 {
		t.Fatalf("点击 12-18 后应选中并回调：chosen=%v day=%v", chosen, day.Get())
	}
	selected, ok := tt.AccessByRole(ui.RoleButton, "12月18日 已打卡")
	if !ok || !selected.Selected {
		t.Errorf("12-18 应暴露 Selected 语义：ok=%v info=%+v", ok, selected)
	}
	prevSelected, ok := tt.AccessByRole(ui.RoleButton, "12月2日 已打卡")
	if !ok || prevSelected.Selected {
		t.Errorf("12-02 不应仍为 Selected：ok=%v info=%+v", ok, prevSelected)
	}
}

// TestCalendarHideHeader 默认显示内置头部五件套；CalendarHideHeader(true)
// 后头部按钮与年月标题不显示且不占高度，星期行 / 网格仍渲染并可点选。
func TestCalendarHideHeader(t *testing.T) {
	day := calendarExtSignal(2026, time.December, 10)
	headerLabels := []string{
		loc().CalendarPrevYear, loc().CalendarPrevMonth,
		loc().CalendarNextMonth, loc().CalendarNextYear,
	}

	shownTT := ui.NewTester(func() { Calendar(day) }, 390, 620)
	shownTT.Frame()
	for _, label := range headerLabels {
		if _, ok := shownTT.Find(label); !ok {
			t.Errorf("默认应显示头部按钮 %q", label)
		}
	}
	if !shownTT.HasExactText("2026年12月") {
		t.Errorf("默认应显示年月标题；texts=%q", shownTT.Texts())
	}
	shownCell := calendarExtCell(t, shownTT, "2026-12-10")

	hiddenDay := calendarExtSignal(2026, time.December, 10)
	hiddenTT := ui.NewTester(func() {
		Calendar(hiddenDay, CalendarHideHeader(true))
	}, 390, 620)
	hiddenTT.Frame()
	for _, label := range headerLabels {
		if _, ok := hiddenTT.Find(label); ok {
			t.Errorf("CalendarHideHeader(true) 后不应显示头部按钮 %q", label)
		}
	}
	if hiddenTT.HasText("2026年12月") {
		t.Errorf("CalendarHideHeader(true) 后不应显示年月标题；texts=%q", hiddenTT.Texts())
	}
	calendarExtTextOrder(t, hiddenTT, calendarWeekdays())
	hiddenCell := calendarExtCell(t, hiddenTT, "2026-12-10")
	if !(hiddenCell.Bounds.Y < shownCell.Bounds.Y) {
		t.Errorf("隐藏头部后日期网格应上移：hidden.Y=%v shown.Y=%v", hiddenCell.Bounds.Y, shownCell.Bounds.Y)
	}
	if err := hiddenTT.Click("2026-12-17"); err != nil {
		t.Fatalf("隐藏头部后日期格仍应可点击: %v", err)
	}
	hiddenTT.Frame()
	if hiddenDay.Get().Day() != 17 {
		t.Errorf("点击 12-17 后 day=%v，应为 17 日", hiddenDay.Get())
	}
}

// TestCalendarExternalMonthBinding 覆盖 CalendarMonth 外部绑定：
// 零值种子、非零初值保留、内置头部翻页写回、外部 Set 直接刷新网格、
// 相邻月日期点击写回、当月点击不改月份；CalendarOnMonthChange 只在
// 内置交互改月时触发，外部 Set 不触发。CalendarRange 共用同一套行为。
func TestCalendarExternalMonthBinding(t *testing.T) {
	t.Run("zero signal seeded, nav and adjacent click write back", func(t *testing.T) {
		day := calendarExtSignal(2026, time.December, 10)
		month := ui.NewSignal(time.Time{})
		var changes []time.Time
		tt := ui.NewTester(func() {
			Calendar(day,
				CalendarMonth(month),
				CalendarOnMonthChange(func(m time.Time) { changes = append(changes, m) }),
			)
		}, 390, 620)
		tt.Frame()

		wantDec := calendarExtDate(2026, time.December, 1)
		if got := month.Get(); !got.Equal(wantDec) {
			t.Fatalf("零值外部月份应按 day 所在月初始化为 2026-12-01，got %v", got)
		}
		if !tt.HasExactText("2026年12月") {
			t.Fatalf("初始应显示 2026年12月；texts=%q", tt.Texts())
		}

		// 内置头部「下个月」：写外部信号并回调 monthStartOf。
		if err := tt.Click(loc().CalendarNextMonth); err != nil {
			t.Fatalf("下一月按钮应可点: %v", err)
		}
		tt.Frame()
		wantJan := calendarExtDate(2027, time.January, 1)
		if got := month.Get(); !got.Equal(wantJan) {
			t.Errorf("点击下一月后外部月份应写为 2027-01-01，got %v", got)
		}
		if !tt.HasExactText("2027年1月") {
			t.Errorf("点击下一月后应显示 2027年1月；texts=%q", tt.Texts())
		}
		if len(changes) != 1 || !changes[0].Equal(wantJan) {
			t.Errorf("下一月变化应触发一次 OnMonthChange(2027-01-01)，got %v", changes)
		}

		// 外部直接 Set：刷新可见月份，但不触发 OnMonthChange，也不自动改 day。
		wantNov := calendarExtDate(2026, time.November, 1)
		month.Set(wantNov)
		tt.Frame()
		if !tt.HasExactText("2026年11月") {
			t.Errorf("外部 Set 后应显示 2026年11月；texts=%q", tt.Texts())
		}
		if len(changes) != 1 {
			t.Errorf("外部直接 Set CalendarMonth 不应触发 OnMonthChange，got %v", changes)
		}
		if y, m, d := day.Get().Date(); y != 2026 || m != time.December || d != 10 {
			t.Errorf("外部月份切换不应改动 day：got %v", day.Get())
		}
		if got := month.Get(); !got.Equal(wantNov) {
			t.Errorf("外部 Set 的月份不应被组件改写，got %v", got)
		}

		// 点击 11 月网格中的相邻月日期 2026-12-05：写回外部月份并选中该日。
		if err := tt.Click("2026-12-05"); err != nil {
			t.Fatalf("点击相邻月日期 2026-12-05 失败: %v", err)
		}
		tt.Frame()
		if got := month.Get(); !got.Equal(wantDec) {
			t.Errorf("点击相邻月日期后外部月份应写为 2026-12-01，got %v", got)
		}
		if y, m, d := day.Get().Date(); y != 2026 || m != time.December || d != 5 {
			t.Errorf("点击相邻月日期后 day 应为 2026-12-05，got %v", day.Get())
		}
		if !tt.HasExactText("2026年12月") {
			t.Errorf("点击相邻月日期后应显示 2026年12月；texts=%q", tt.Texts())
		}
		if len(changes) != 2 || !changes[1].Equal(wantDec) {
			t.Errorf("相邻月点击应触发 OnMonthChange(2026-12-01)，got %v", changes)
		}

		// 点击当月日期不改外部月份、不回调。
		if err := tt.Click("2026-12-20"); err != nil {
			t.Fatalf("点击 2026-12-20 失败: %v", err)
		}
		tt.Frame()
		if got := month.Get(); !got.Equal(wantDec) {
			t.Errorf("点击当月日期不应改动外部月份，got %v", got)
		}
		if len(changes) != 2 {
			t.Errorf("点击当月日期不应触发 OnMonthChange，got %v", changes)
		}
		if day.Get().Day() != 20 {
			t.Errorf("点击 2026-12-20 后 day=%v", day.Get())
		}
	})

	t.Run("non-zero initial month preserved", func(t *testing.T) {
		day := calendarExtSignal(2026, time.December, 10)
		wantOct := calendarExtDate(2026, time.October, 1)
		month := ui.NewSignal(wantOct)
		tt := ui.NewTester(func() { Calendar(day, CalendarMonth(month)) }, 390, 620)
		tt.Frame()
		if !tt.HasExactText("2026年10月") {
			t.Errorf("非零外部月份初值应决定可见月份（2026年10月）；texts=%q", tt.Texts())
		}
		if got := month.Get(); !got.Equal(wantOct) {
			t.Errorf("非零外部月份初值不应被 day 所在月覆盖，got %v", got)
		}
		if day.Get().Month() != time.December || day.Get().Day() != 10 {
			t.Errorf("外部月份初值不应改动 day，got %v", day.Get())
		}
	})

	t.Run("zero day and zero month seed current month", func(t *testing.T) {
		day := ui.NewSignal(time.Time{})
		month := ui.NewSignal(time.Time{})
		tt := ui.NewTester(func() { Calendar(day, CalendarMonth(month)) }, 390, 620)
		tt.Frame()
		want := monthStartOf(time.Now())
		if got := month.Get(); got.Year() != want.Year() || got.Month() != want.Month() {
			t.Errorf("day 与外部月份均为零值时应按当前月播种，got %v want %v", got, want)
		}
	})

	t.Run("range shares external month and render label", func(t *testing.T) {
		start := calendarExtSignal(2026, time.December, 1)
		end := calendarExtSignal(2026, time.December, 5)
		month := ui.NewSignal(time.Time{})
		tt := ui.NewTester(func() {
			CalendarRange(start, end,
				CalendarMonth(month),
				CalendarRenderLabel(func(time.Time) ui.Element { return ui.Text("区间标记") }),
			)
		}, 390, 680)
		tt.Frame()
		wantDec := calendarExtDate(2026, time.December, 1)
		if got := month.Get(); !got.Equal(wantDec) {
			t.Fatalf("CalendarRange 零值外部月份应按 start 所在月初始化为 2026-12-01，got %v", got)
		}
		if !tt.HasExactText("区间标记") {
			t.Errorf("CalendarRange 应应用 CalendarRenderLabel；texts=%q", tt.Texts())
		}
		if err := tt.Click(loc().CalendarNextMonth); err != nil {
			t.Fatalf("CalendarRange 下一月按钮应可点: %v", err)
		}
		tt.Frame()
		if got := month.Get(); !got.Equal(calendarExtDate(2027, time.January, 1)) {
			t.Errorf("CalendarRange 翻月应写回外部月份，got %v", got)
		}
	})
}

// TestCalendarOnMonthChangeDefaultCursor 默认自管月份时 OnMonthChange 在
// 内置翻月时触发，day 外部变更触发的自动跟随保持不变且不进入翻月回调。
func TestCalendarOnMonthChangeDefaultCursor(t *testing.T) {
	day := calendarExtSignal(2026, time.December, 10)
	var changes []time.Time
	tt := ui.NewTester(func() {
		Calendar(day, CalendarOnMonthChange(func(m time.Time) { changes = append(changes, m) }))
	}, 390, 620)
	tt.Frame()

	if err := tt.Click(loc().CalendarNextMonth); err != nil {
		t.Fatalf("下一月按钮应可点: %v", err)
	}
	tt.Frame()
	if len(changes) != 1 || !changes[0].Equal(calendarExtDate(2027, time.January, 1)) {
		t.Fatalf("下一月应触发 OnMonthChange(2027-01-01)，got %v", changes)
	}
	if err := tt.Click(loc().CalendarPrevMonth); err != nil {
		t.Fatalf("上一月按钮应可点: %v", err)
	}
	tt.Frame()
	if len(changes) != 2 || !changes[1].Equal(calendarExtDate(2026, time.December, 1)) {
		t.Fatalf("上一月应触发 OnMonthChange(2026-12-01)，got %v", changes)
	}
	// 默认的 day → 可见月份自动跟随仍保持。
	day.Set(calendarExtDate(2027, time.March, 15))
	tt.Frame()
	if !tt.HasExactText("2027年3月") {
		t.Errorf("外部改 day 后应自动跟随到 2027年3月；texts=%q", tt.Texts())
	}
	if len(changes) != 2 {
		t.Errorf("外部改 day 的自动翻月不应触发 OnMonthChange，got %v", changes)
	}
}

// TestCalendarSameDayClickAllowClearFalse 关闭清空后重复点击已选日期仍
// 触发 OnChoose（habit 用它刷新当天详情），且 day 保持该日、Selected 不变。
func TestCalendarSameDayClickAllowClearFalse(t *testing.T) {
	day := calendarExtSignal(2026, time.December, 10)
	var chosen []time.Time
	tt := ui.NewTester(func() {
		Calendar(day,
			CalendarAllowClear(false),
			CalendarOnChoose(func(d time.Time) { chosen = append(chosen, d) }),
		)
	}, 390, 620)
	tt.Frame()

	for i := 0; i < 2; i++ {
		if err := tt.Click("2026-12-10"); err != nil {
			t.Fatalf("第 %d 次点击已选日期 12-10 失败: %v", i+1, err)
		}
		tt.Frame()
	}
	if len(chosen) != 2 {
		t.Fatalf("CalendarAllowClear(false) 下重复点击已选日期应每次触发 OnChoose，got %d 次", len(chosen))
	}
	for i, c := range chosen {
		if y, m, d := c.Date(); y != 2026 || m != time.December || d != 10 {
			t.Errorf("第 %d 次 OnChoose 应收到 2026-12-10，got %v", i+1, c)
		}
	}
	if y, m, d := day.Get().Date(); y != 2026 || m != time.December || d != 10 {
		t.Errorf("CalendarAllowClear(false) 下重复点击后 day 应保持 2026-12-10，got %v", day.Get())
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, "2026-12-10"); !ok || !info.Selected {
		t.Errorf("重复点击后 12-10 仍应为 Selected：ok=%v info=%+v", ok, info)
	}
}

// TestCalendarSameDayClickAllowClearDefault 默认 allowClear 下重复点击已选
// 日期仍清空并回调零值，确保既有行为未变。
func TestCalendarSameDayClickAllowClearDefault(t *testing.T) {
	day := calendarExtSignal(2026, time.December, 10)
	var chosen []time.Time
	tt := ui.NewTester(func() {
		Calendar(day, CalendarOnChoose(func(d time.Time) { chosen = append(chosen, d) }))
	}, 390, 620)
	tt.Frame()

	if err := tt.Click("2026-12-10"); err != nil {
		t.Fatalf("点击已选日期 12-10 失败: %v", err)
	}
	tt.Frame()
	if !day.Get().IsZero() {
		t.Errorf("默认允许清空：再次点击已选日期应清空 day，got %v", day.Get())
	}
	if len(chosen) != 1 || !chosen[0].IsZero() {
		t.Errorf("清空应回调一次零值，got %v", chosen)
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, "2026-12-10"); !ok || info.Selected {
		t.Errorf("清空后 12-10 不应为 Selected：ok=%v info=%+v", ok, info)
	}
}

// TestCalendarPickerViewWeekStart CalendarWeekStart 同样作用于
// CalendarPickerView 的星期行与网格列偏移，且默认（周日）行为不变。
func TestCalendarPickerViewWeekStart(t *testing.T) {
	day := calendarExtSignal(2026, time.December, 10)
	wd := calendarWeekdays()
	mondayOrder := []string{wd[1], wd[2], wd[3], wd[4], wd[5], wd[6], wd[0]}

	t.Run("monday", func(t *testing.T) {
		tt := ui.NewTester(func() {
			CalendarPickerView(day, CalendarWeekStart(time.Monday))
		}, 390, 700)
		tt.Frame()
		calendarExtTextOrder(t, tt, mondayOrder)

		mon := calendarExtCell(t, tt, "2026-12-07") // 周一，第二行首列
		tue := calendarExtCell(t, tt, "2026-12-01") // 周二，首行第二列
		tueNext := calendarExtCell(t, tt, "2026-12-08")
		sun := calendarExtCell(t, tt, "2026-12-06") // 周日，首行末列
		if !(mon.Bounds.X < tue.Bounds.X) {
			t.Errorf("周一起始：12-07（周一）应在 12-01（周二）左侧，X=%v/%v", mon.Bounds.X, tue.Bounds.X)
		}
		if !(mon.Bounds.X < tueNext.Bounds.X) {
			t.Errorf("周一起始：第二行 12-07（周一）应在 12-08（周二）左侧，X=%v/%v", mon.Bounds.X, tueNext.Bounds.X)
		}
		if !(sun.Bounds.X > tue.Bounds.X) {
			t.Errorf("周一起始：12-06（周日）应在周二右侧，X=%v/%v", sun.Bounds.X, tue.Bounds.X)
		}
		if !(sun.Bounds.X > mon.Bounds.X) {
			t.Errorf("周一起始：12-06（周日，首行末列）应在 12-07（周一，次行首列）右侧，X=%v/%v", sun.Bounds.X, mon.Bounds.X)
		}
		if !calendarExtClose(tue.Bounds.Y, sun.Bounds.Y) || !(mon.Bounds.Y > sun.Bounds.Y) {
			t.Errorf("周一起始：12-01 与 12-06 应同行、12-07 应在下一行，Y=%v/%v/%v",
				tue.Bounds.Y, sun.Bounds.Y, mon.Bounds.Y)
		}
		if !calendarExtClose(mon.Bounds.Y, tueNext.Bounds.Y) {
			t.Errorf("周一起始：12-07 与 12-08 应同一行，Y=%v/%v", mon.Bounds.Y, tueNext.Bounds.Y)
		}
	})

	t.Run("default sunday", func(t *testing.T) {
		tt := ui.NewTester(func() { CalendarPickerView(day) }, 390, 700)
		tt.Frame()
		calendarExtTextOrder(t, tt, wd)

		tue := calendarExtCell(t, tt, "2026-12-01") // 周二，首行第三列
		sun := calendarExtCell(t, tt, "2026-12-06") // 周日，第二行首列
		mon := calendarExtCell(t, tt, "2026-12-07") // 周一，第二行第二列
		if !(sun.Bounds.Y > tue.Bounds.Y) {
			t.Errorf("默认周日起始：12-06（周日）应在 12-01（周二）下一行，Y=%v/%v", sun.Bounds.Y, tue.Bounds.Y)
		}
		if !(sun.Bounds.X < tue.Bounds.X) {
			t.Errorf("默认周日起始：12-06（周日，次行首列）应在 12-01（周二）左侧，X=%v/%v", sun.Bounds.X, tue.Bounds.X)
		}
		if !(sun.Bounds.X < mon.Bounds.X) || !calendarExtClose(sun.Bounds.Y, mon.Bounds.Y) {
			t.Errorf("默认周日起始：12-06 与 12-07 应同行且周日在左，X=%v/%v Y=%v/%v",
				sun.Bounds.X, mon.Bounds.X, sun.Bounds.Y, mon.Bounds.Y)
		}
	})

	t.Run("picker sheet passes week start", func(t *testing.T) {
		open := ui.NewSignal(true)
		tt := ui.NewTester(func() {
			CalendarPicker(open, day, CalendarWeekStart(time.Monday))
		}, 390, 760)
		tt.Frame()
		calendarExtTextOrder(t, tt, mondayOrder)
	})
}

// TestCalendarPickerHonorsCalendarToday 验证 CalendarToday 也透传到 CalendarPicker
// / CalendarPickerRange 内部的 CalendarPickerView：固定 today 后默认月范围
// 与「今日」标记都以它为准，而不是真实 time.Now。
func TestCalendarPickerHonorsCalendarToday(t *testing.T) {
	year := time.Now().Year() + 2
	today := time.Date(year, time.January, 15, 0, 0, 0, 0, time.Local)
	day := ui.NewSignal(time.Date(year, time.January, 10, 0, 0, 0, 0, time.Local))
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		CalendarPicker(open, day, CalendarToday(today))
	}, 390, 760)
	tt.Frame()
	first := fmt.Sprintf("%d年1月", year)
	last := fmt.Sprintf("%d年7月", year)
	if !tt.HasExactText(first) {
		t.Fatalf("CalendarPicker 应以 CalendarToday 所在月为首月 %q；texts 片段=%v", first, tt.Texts()[:min(12, len(tt.Texts()))])
	}
	if !tt.HasExactText(last) {
		t.Errorf("CalendarToday 固定后默认 7 个月应到 %q；texts 片段=%v", last, tt.Texts()[:min(12, len(tt.Texts()))])
	}
	if want := fmt.Sprintf("%d年8月", year); tt.HasExactText(want) {
		t.Errorf("默认范围不应超过 today 起 7 个月，却出现 %q", want)
	}
	todayMark, ok := tt.Find("今日")
	if !ok {
		t.Fatalf("应以 CalendarToday 指定日期显示「今日」")
	}
	cell, ok := tt.AccessByRole(ui.RoleButton, today.Format("2006-01-02"))
	if !ok {
		t.Fatalf("固定 today 日期格 %s 应存在", today.Format("2006-01-02"))
	}
	if !calendarExtWithin(todayMark, cell.Bounds) {
		t.Errorf("「今日」标记应落在 CalendarToday 的日期格内：mark=%+v cell=%+v", todayMark, cell.Bounds)
	}

	// 区间弹层共用 calendarPickerSheet/withCalendarViewOptions，同样要透传。
	rangeStart := ui.NewSignal(time.Date(year, time.January, 10, 0, 0, 0, 0, time.Local))
	rangeEnd := ui.NewSignal(time.Date(year, time.January, 12, 0, 0, 0, 0, time.Local))
	rangeOpen := ui.NewSignal(true)
	rangeTT := ui.NewTester(func() {
		CalendarPickerRange(rangeOpen, rangeStart, rangeEnd, CalendarToday(today))
	}, 390, 760)
	rangeTT.Frame()
	if !rangeTT.HasExactText(last) {
		t.Errorf("CalendarPickerRange 也应把 CalendarToday 透传到内层视图（缺 %q）", last)
	}
}

// TestCalendarMinMaxAcrossTimeZones 验证 minDate/maxDate 按日历字段比较：
// 即使边界用 UTC 时间、日期格在 +08:00 时区，含当天的边界日也不能被禁用。
func TestCalendarMinMaxAcrossTimeZones(t *testing.T) {
	loc := time.FixedZone("UTC+8", 8*3600)
	dayLocal := time.Date(2026, time.December, 10, 0, 0, 0, 0, loc)
	minUTC := time.Date(2026, time.December, 10, 0, 0, 0, 0, time.UTC)
	maxUTC := time.Date(2026, time.December, 20, 0, 0, 0, 0, time.UTC)

	day := ui.NewSignal(dayLocal)
	tt := ui.NewTester(func() {
		Calendar(day, CalendarMinDate(minUTC), CalendarMaxDate(maxUTC))
	}, 390, 620)
	tt.Frame()
	first, ok := tt.AccessByRole(ui.RoleButton, "2026-12-10")
	if !ok {
		t.Fatalf("应存在 2026-12-10 日期格")
	}
	if first.Disabled || !first.Focusable {
		t.Errorf("UTC minDate 的当天 2026-12-10（本地时区）不应被禁用：%+v", first)
	}
	if !first.Selected {
		t.Errorf("本地信号选中的 2026-12-10 应显示 Selected")
	}
	last, ok := tt.AccessByRole(ui.RoleButton, "2026-12-20")
	if !ok || last.Disabled {
		t.Errorf("UTC maxDate 的当天 2026-12-20 不应被禁用：ok=%v info=%+v", ok, last)
	}
	if before, ok := tt.AccessByRole(ui.RoleButton, "2026-12-09"); ok && !before.Disabled {
		t.Errorf("minDate 前一天 2026-12-09 应仍被禁用：%+v", before)
	}

	// 列表视图（CalendarPickerView）的网格可能按 minDate 的 Location 构建；
	// 选中日来自 +08:00 的 day 信号，也应能按日历字段匹配并高亮。
	pickDay := ui.NewSignal(dayLocal)
	vt := ui.NewTester(func() {
		CalendarPickerView(pickDay, CalendarMinDate(minUTC), CalendarMaxDate(maxUTC))
	}, 390, 700)
	vt.Frame()
	picked, ok := vt.AccessByRole(ui.RoleButton, "2026-12-10")
	if !ok {
		t.Fatalf("CalendarPickerView 应存在 2026-12-10")
	}
	if picked.Disabled || !picked.Selected {
		t.Errorf("跨时区选中日 2026-12-10 应可选且高亮：%+v", picked)
	}
}
