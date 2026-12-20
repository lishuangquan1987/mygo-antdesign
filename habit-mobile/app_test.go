package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// habitHasSubstring 在 Tester 当前可见的文本里做子串查找（长文案断言用）。
func habitHasSubstring(tt *ui.Tester, sub string) bool {
	for _, s := range tt.Texts() {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

// scrollHabitTo 向下滚动直到 label 完整落在 NavBar 与 TabBar 之间。
func scrollHabitTo(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	for i := 0; i < 50; i++ {
		tt.Frame()
		if r, ok := tt.Find(label); ok && r.Y >= 56 && r.Y+r.H <= habitPhoneH-60 {
			return
		}
		tt.Scroll(ui.Point{X: habitPhoneW / 2, Y: habitPhoneH / 2}, 0, 260)
	}
	t.Fatalf("滚动后仍未能定位 %q", label)
}

// scrollHabitTop 回到滚动区顶部。
func scrollHabitTop(t *testing.T, tt *ui.Tester) {
	t.Helper()
	for i := 0; i < 12; i++ {
		tt.Scroll(ui.Point{X: habitPhoneW / 2, Y: habitPhoneH / 2}, 0, -700)
		tt.Frame()
	}
}

// clickHabitAt 读取当前可访问元素的可见区域中心并点击（用于 Switch 等）。
func clickHabitAt(t *testing.T, tt *ui.Tester, info ui.AccessInfo) {
	t.Helper()
	b := info.Bounds
	if b.W <= 0 || b.H <= 0 {
		t.Fatalf("元素 %q 不可见: %+v", info.Name, b)
	}
	tt.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
}

func TestHabitInitialView(t *testing.T) {
	app, tt, _ := newHabitTestApp(t, false, nil)
	if app.tab.Get() != 0 {
		t.Errorf("初始 tab = %d，期望 0（今日）", app.tab.Get())
	}
	for _, want := range []string{
		"小步打卡", "下午好，小步", "12月20日 周日", "今日主题", "今日记录",
		"学习", "减肥", "跑步", "阅读", "喝水", "冥想", "连续打卡", "已达标",
	} {
		if !tt.HasText(want) {
			t.Errorf("首屏未渲染 %q", want)
		}
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, "今日"); !ok || !info.Selected {
		t.Errorf("底部「今日」应为 selected button：ok=%v info=%+v", ok, info)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "切换深浅主题"); !ok {
		t.Error("NavBar 主题切换按钮缺少朗读名")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "打卡：学习"); !ok {
		t.Error("学习卡片的打卡按钮缺少带主题名的朗读名")
	}
}

func TestHabitTodayCheckinFlow(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	app := newHabitAppWithData(NewEmptyState(), path, shotNow, nil)
	app.autoRem = false
	tt := ui.NewTester(app.View, habitPhoneW, habitPhoneH)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	if !tt.HasText("今天还没有打卡，从上面的主题开始吧") {
		t.Error("空数据时应显示今日空状态")
	}
	if err := tt.Click("打卡：学习"); err != nil {
		t.Fatalf("点击学习打卡按钮失败: %v", err)
	}
	settleHabit(tt)
	if !app.ciOpen.Get() {
		t.Fatal("点击打卡后面板应打开")
	}
	if !habitHasSubstring(tt, "记录一次「学习」") {
		t.Error("打卡面板标题未渲染")
	}
	if app.ciValue.Peek() != 60 {
		t.Errorf("无历史记录时数值应默认为目标 60，得到 %v", app.ciValue.Peek())
	}
	if app.ciHour.Peek() != 15 || app.ciMinute.Peek() != 30 {
		t.Errorf("默认时间应为当前 15:30，得到 %.0f:%.0f", app.ciHour.Peek(), app.ciMinute.Peek())
	}

	// 通过 Stepper 的输入框键盘步进：60 → 61。
	if err := tt.Focus("打卡数值"); err != nil {
		t.Fatalf("聚焦打卡数值输入框失败: %v", err)
	}
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if app.ciValue.Peek() != 61 {
		t.Fatalf("Stepper 键盘 Up 后数值 = %v，期望 61", app.ciValue.Peek())
	}
	app.ciValue.Set(75)
	if err := tt.Focus("打卡备注"); err != nil {
		t.Fatalf("聚焦打卡备注失败: %v", err)
	}
	tt.Type("完成英语阅读")
	tt.Frame()
	if app.ciNote.Peek() != "完成英语阅读" {
		t.Fatalf("备注输入后 ciNote = %q", app.ciNote.Peek())
	}

	if err := tt.Click("保存打卡"); err != nil {
		t.Fatalf("点击保存打卡失败: %v", err)
	}
	settleHabit(tt)
	if app.ciOpen.Get() {
		t.Error("保存成功后打卡面板应关闭")
	}
	if len(app.data.Checkins) != 1 {
		t.Fatalf("保存后记录数 = %d，期望 1", len(app.data.Checkins))
	}
	got := app.data.Checkins[0]
	wantAt := time.Date(2026, 12, 20, 15, 30, 0, 0, testLoc)
	if got.ThemeID != "study" || got.Value != 75 || got.Note != "完成英语阅读" || !got.At.Equal(wantAt) {
		t.Errorf("保存的记录不对: %+v（期望 2026-12-20 15:30）", got)
	}
	if !strings.HasPrefix(got.ID, "c-") {
		t.Errorf("记录 ID = %q，期望 c- 前缀", got.ID)
	}
	// 落盘验证。
	loaded, found, err := LoadState(path)
	if err != nil || !found || len(loaded.Checkins) != 1 || loaded.Checkins[0].Value != 75 || loaded.Checkins[0].Note != "完成英语阅读" {
		t.Errorf("保存后落盘内容不对: found=%v err=%v checkins=%+v", found, err, loaded.Checkins)
	}
	tt.Frame()
	for _, want := range []string{"今日记录", "今天已打卡 1 次", "完成英语阅读", "已达标"} {
		if !tt.HasText(want) {
			t.Errorf("保存后今日页未显示 %q", want)
		}
	}

	// 再次打开：默认数值应沿用最近一次（75）；改为 0 保存被拦截。
	if err := tt.Click("打卡：学习"); err != nil {
		t.Fatalf("再次点击打卡失败: %v", err)
	}
	settleHabit(tt)
	if app.ciValue.Peek() != 75 {
		t.Errorf("再次打开应沿用最近数值 75，得到 %v", app.ciValue.Peek())
	}
	app.ciValue.Set(0)
	tt.Frame()
	if err := tt.Click("保存打卡"); err != nil {
		t.Fatalf("点击保存打卡（非法值）失败: %v", err)
	}
	settleHabit(tt)
	if !app.ciOpen.Get() {
		t.Error("数值为 0 时面板不应关闭")
	}
	if !tt.HasText("数值需大于 0 且不超过 9999") {
		t.Error("数值为 0 时应显示校验错误")
	}
	if len(app.data.Checkins) != 1 {
		t.Errorf("非法保存不应写入记录，当前 %d 条", len(app.data.Checkins))
	}
	app.ciValue.Set(30)
	tt.Frame()
	if err := tt.Click("取消打卡"); err != nil {
		t.Fatalf("点击取消打卡失败: %v", err)
	}
	settleHabit(tt)
	if app.ciOpen.Get() || len(app.data.Checkins) != 1 {
		t.Errorf("取消后 ciOpen=%v 记录数=%d，期望 false/1", app.ciOpen.Get(), len(app.data.Checkins))
	}
}

func TestHabitCalendarFlow(t *testing.T) {
	d := NewEmptyState()
	add := func(id, theme string, at time.Time, v float64, note string) {
		t.Helper()
		if err := d.AddCheckin(Checkin{ID: id, ThemeID: theme, At: at, Value: v, Note: note}); err != nil {
			t.Fatal(err)
		}
	}
	add("c-study-20", "study", time.Date(2026, 12, 20, 9, 0, 0, 0, testLoc), 45, "完成英语阅读")
	add("c-water-20", "water", time.Date(2026, 12, 20, 10, 0, 0, 0, testLoc), 4, "")
	add("c-read-18", "reading", time.Date(2026, 12, 18, 21, 0, 0, 0, testLoc), 20, "睡前读完一章")
	add("c-run-28", "running", time.Date(2026, 11, 28, 7, 0, 0, 0, testLoc), 3, "")
	add("c-study-28", "study", time.Date(2026, 11, 28, 20, 0, 0, 0, testLoc), 60, "")

	app, tt, _ := newHabitTestApp(t, false, &d)
	if err := tt.Click("日历"); err != nil {
		t.Fatalf("点击日历页签失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if app.tab.Get() != 1 {
		t.Fatalf("tab = %d，期望 1", app.tab.Get())
	}
	for _, want := range []string{"打卡日历", "2026年12月", "本月 3 次打卡 · 3 个主题", "12月20日 周日 · 今天", "共 2 条打卡记录"} {
		if !tt.HasText(want) {
			t.Errorf("日历页未显示 %q", want)
		}
	}
	// 日历格直接标出当天打了什么卡（读屏名 + 视觉主题名）。
	for _, label := range []string{
		"12月20日 周日，已打卡：学习、喝水，共 2 条",
		"12月18日 周五，已打卡：阅读，共 1 条",
		"12月19日 周六，无打卡",
		"11月30日 周一，无打卡",
	} {
		if _, ok := tt.AccessByRole(ui.RoleButton, label); !ok {
			t.Errorf("日历缺少日期格的朗读名 %q", label)
		}
	}
	// 今日明细：笔记、数值、删除入口。
	for _, want := range []string{"完成英语阅读", "45 分钟", "4 杯", "删除打卡：学习 45分钟"} {
		if strings.HasPrefix(want, "删除") {
			if _, ok := tt.AccessByRole(ui.RoleButton, want); !ok {
				t.Errorf("缺少删除按钮 %q", want)
			}
			continue
		}
		if !tt.HasText(want) {
			t.Errorf("今日明细未显示 %q", want)
		}
	}

	// 删除今日的学习打卡：弹出确认 → 确认删除。
	scrollHabitTo(t, tt, "删除打卡：学习 45分钟")
	if err := tt.Click("删除打卡：学习 45分钟"); err != nil {
		t.Fatalf("点击删除打卡失败: %v", err)
	}
	settleHabit(tt)
	if !app.confirmOpen.Get() {
		t.Fatal("删除前应弹出确认对话框")
	}
	for _, want := range []string{"请确认", "确定删除这条「学习」打卡（45 分钟）吗？删除后不可恢复。"} {
		if !tt.HasText(want) {
			t.Errorf("确认框缺少 %q", want)
		}
	}
	if err := tt.Click("确认"); err != nil {
		t.Fatalf("点击确认删除失败: %v", err)
	}
	settleHabit(tt)
	if app.confirmOpen.Get() || len(app.data.Checkins) != 4 || len(app.data.CheckinsOn(shotNow())) != 1 {
		t.Errorf("删除后 confirmOpen=%v 记录数=%d 今日=%d，期望 false/4/1", app.confirmOpen.Get(), len(app.data.Checkins), len(app.data.CheckinsOn(shotNow())))
	}
	for _, c := range app.data.Checkins {
		if c.ID == "c-study-20" {
			t.Error("c-study-20 应已删除")
		}
	}
	tt.Frame()
	if !tt.HasText("共 1 条打卡记录") {
		t.Error("删除后明细计数应更新为 1")
	}

	// 选择 12 月 18 日：明细切换到当天记录。
	if err := tt.Click("12月18日 周五，已打卡：阅读，共 1 条"); err != nil {
		t.Fatalf("点击 12/18 日期格失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !sameDay(app.selDay.Get(), time.Date(2026, 12, 18, 0, 0, 0, 0, testLoc)) {
		t.Errorf("点击后 selDay = %v，期望 12/18", app.selDay.Get())
	}
	if !tt.HasText("12月18日 周五") || !tt.HasText("共 1 条打卡记录") || !tt.HasText("睡前读完一章") || !tt.HasText("20 页") {
		t.Error("12/18 明细未正确显示")
	}

	// 从所选日期「补记」：ActionSheet 选主题 → 打卡面板（日期默认所选日）。
	if err := tt.Click("补记：12月18日 周五"); err != nil {
		t.Fatalf("点击补记按钮失败: %v", err)
	}
	settleHabit(tt)
	if !app.pickOpen.Get() {
		t.Fatal("补记应打开主题选择 ActionSheet")
	}
	if !habitHasSubstring(tt, "补记打卡 · 12月18日 周五") {
		t.Error("ActionSheet 标题应显示补记日期")
	}
	if err := tt.Click("喝水"); err != nil {
		t.Fatalf("在 ActionSheet 中选择喝水失败: %v", err)
	}
	settleHabit(tt)
	if app.pickOpen.Get() || !app.ciOpen.Get() {
		t.Fatalf("选择主题后 pickOpen=%v ciOpen=%v，期望 ActionSheet 关闭、打卡面板打开", app.pickOpen.Get(), app.ciOpen.Get())
	}
	if !sameDay(app.ciDate.Peek(), time.Date(2026, 12, 18, 0, 0, 0, 0, testLoc)) {
		t.Errorf("补记面板日期 = %v，期望 12/18", app.ciDate.Peek())
	}
	if !habitHasSubstring(tt, "补记 · 12月18日 周五") {
		t.Error("补记面板应显示「补记 · 12月18日 周五」")
	}
	if app.ciHour.Peek() != 9 || app.ciMinute.Peek() != 0 {
		t.Errorf("补记默认时间应为 09:00，得到 %.0f:%.0f", app.ciHour.Peek(), app.ciMinute.Peek())
	}
	app.ciValue.Set(2)
	app.ciNote.Set("下午喝了 2 杯")
	app.ciHour.Set(15)
	app.ciMinute.Set(0)
	tt.Frame()
	if err := tt.Click("保存打卡"); err != nil {
		t.Fatalf("保存补记失败: %v", err)
	}
	settleHabit(tt)
	if app.ciOpen.Get() || len(app.data.Checkins) != 5 {
		t.Fatalf("补记保存后 ciOpen=%v 记录数=%d，期望 false/5", app.ciOpen.Get(), len(app.data.Checkins))
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "12月18日 周五，已打卡：阅读、喝水，共 2 条"); !ok {
		t.Error("补记后日历格应显示「阅读、喝水，共 2 条」")
	}
	if !tt.HasText("下午喝了 2 杯") || !tt.HasText("共 2 条打卡记录") {
		t.Error("补记后所选日期明细未刷新")
	}

	// 上个月 / 下个月 / 回到本月。
	scrollHabitTop(t, tt)
	if err := tt.Click("上个月"); err != nil {
		t.Fatalf("点击上个月失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !sameMonth(app.calMonth.Get(), time.Date(2026, 11, 1, 0, 0, 0, 0, testLoc)) {
		t.Errorf("上个月后 calMonth = %v", app.calMonth.Get())
	}
	for _, want := range []string{"2026年11月", "本月 2 次打卡 · 2 个主题", "11月1日 周日", "回到本月", "这一天还没有打卡记录，点右上角补记一下吧"} {
		if want == "这一天还没有打卡记录，点右上角补记一下吧" {
			if !habitHasSubstring(tt, want) {
				t.Errorf("11/1 空状态未显示 %q", want)
			}
			continue
		}
		if !tt.HasText(want) {
			t.Errorf("11 月视图未显示 %q", want)
		}
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "11月28日 周六，已打卡：学习、跑步，共 2 条"); !ok {
		t.Error("11 月 28 日应显示学习、跑步")
	}
	if err := tt.Click("11月28日 周六，已打卡：学习、跑步，共 2 条"); err != nil {
		t.Fatalf("点击 11/28 失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !tt.HasText("11月28日 周六") || !tt.HasText("共 2 条打卡记录") || !tt.HasText("60 分钟") || !tt.HasText("3 公里") {
		t.Error("11/28 明细未正确显示")
	}
	if err := tt.Click("回到本月"); err != nil {
		t.Fatalf("点击回到本月失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !sameMonth(app.calMonth.Get(), shotNow()) || !sameDay(app.selDay.Get(), shotNow()) {
		t.Error("回到本月后应选中今天")
	}
	if !tt.HasText("2026年12月") || !tt.HasText("12月20日 周日 · 今天") {
		t.Error("回到本月后未显示 12 月与今天")
	}
	scrollHabitTop(t, tt)
	if err := tt.Click("下个月"); err != nil {
		t.Fatalf("点击下个月失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !sameMonth(app.calMonth.Get(), time.Date(2027, 1, 1, 0, 0, 0, 0, testLoc)) {
		t.Errorf("下个月后 calMonth = %v", app.calMonth.Get())
	}
	if !tt.HasText("2027年1月") || !tt.HasText("本月还没有打卡记录") {
		t.Error("2027 年 1 月空月份显示不对")
	}
}

func TestHabitTrendViews(t *testing.T) {
	d := NewEmptyState()
	add := func(id, theme string, at time.Time, v float64) {
		t.Helper()
		if err := d.AddCheckin(Checkin{ID: id, ThemeID: theme, At: at, Value: v}); err != nil {
			t.Fatal(err)
		}
	}
	add("s-today", "study", time.Date(2026, 12, 20, 9, 0, 0, 0, testLoc), 45)
	add("s-18", "study", time.Date(2026, 12, 18, 20, 0, 0, 0, testLoc), 60)
	add("s-14", "study", time.Date(2026, 12, 14, 19, 0, 0, 0, testLoc), 30)
	add("s-nov25", "study", time.Date(2026, 11, 25, 20, 30, 0, 0, testLoc), 90)
	add("s-jan10", "study", time.Date(2026, 1, 10, 10, 0, 0, 0, testLoc), 120)
	add("w-today", "water", time.Date(2026, 12, 20, 10, 0, 0, 0, testLoc), 8)
	add("w-nov20", "water", time.Date(2026, 11, 20, 10, 0, 0, 0, testLoc), 4)

	app, tt, _ := newHabitTestApp(t, false, &d)
	if err := tt.Click("趋势"); err != nil {
		t.Fatalf("点击趋势页签失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if app.tab.Get() != 2 {
		t.Fatalf("tab = %d，期望 2", app.tab.Get())
	}
	for _, want := range []string{"打卡趋势", "学习 · 最近 7 天", "累计", "打卡", "日均", "按天汇总 · 最近 7 天每日合计"} {
		if !tt.HasText(want) {
			t.Errorf("趋势页未显示 %q", want)
		}
	}
	if info, ok := tt.AccessByRole(ui.RoleImage, "学习趋势图"); !ok {
		t.Fatal("缺少学习趋势图的读屏描述")
	} else {
		want := "学习最近 7 天趋势图：累计 135 分钟，打卡 3 次，日均 19.29 分钟，峰值 60 分钟（12月18日 周五）。"
		if info.Description != want {
			t.Errorf("天视图读屏描述不对:\n got %q\nwant %q", info.Description, want)
		}
	}
	if info, ok := tt.AccessByRole(ui.RoleTab, "学习"); !ok || !info.Selected {
		t.Errorf("主题 Tabs 的「学习」应为 selected tab：ok=%v info=%+v", ok, info)
	}
	if info, ok := tt.AccessByRole(ui.RoleTab, "天"); !ok || !info.Selected {
		t.Errorf("范围 Segmented 的「天」应为 selected tab：ok=%v info=%+v", ok, info)
	}

	// 月视图：近 30 天（11/21–12/20），含 11/25 的 90。
	if err := tt.Click("月"); err != nil {
		t.Fatalf("点击「月」失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if app.trendMode.Get() != 1 || !tt.HasText("学习 · 最近 30 天") {
		t.Fatalf("切到月视图失败: mode=%d", app.trendMode.Get())
	}
	if !tt.HasText("按天汇总 · 最近 30 天每日合计") {
		t.Error("月视图口径说明未显示")
	}
	if info, ok := tt.AccessByRole(ui.RoleImage, "学习趋势图"); !ok {
		t.Error("月视图缺少趋势图")
	} else {
		want := "学习最近 30 天趋势图：累计 225 分钟，打卡 4 次，日均 7.5 分钟，峰值 90 分钟（11月25日 周三）。"
		if info.Description != want {
			t.Errorf("月视图读屏描述不对:\n got %q\nwant %q", info.Description, want)
		}
	}

	// 年视图：近 12 个月（2026-01..2026-12），含 1/10 的 120。
	if err := tt.Click("年"); err != nil {
		t.Fatalf("点击「年」失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if app.trendMode.Get() != 2 || !tt.HasText("学习 · 最近 12 个月") {
		t.Fatalf("切到年视图失败: mode=%d", app.trendMode.Get())
	}
	for _, want := range []string{"月均", "按月汇总 · 最近 12 个月每月合计", "峰值 135 分钟 · 2026年12月"} {
		if !tt.HasText(want) {
			t.Errorf("年视图未显示 %q", want)
		}
	}
	if info, ok := tt.AccessByRole(ui.RoleImage, "学习趋势图"); !ok {
		t.Error("年视图缺少趋势图")
	} else {
		want := "学习最近 12 个月趋势图：累计 345 分钟，打卡 5 次，月均 28.75 分钟，峰值 135 分钟（2026年12月）。"
		if info.Description != want {
			t.Errorf("年视图读屏描述不对:\n got %q\nwant %q", info.Description, want)
		}
	}

	// 切换主题：喝水（有数据）→ 冥想（无数据空状态）。
	if err := tt.Click("喝水"); err != nil {
		t.Fatalf("点击喝水主题页签失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if app.trendTheme.Get() != 4 || !tt.HasText("喝水 · 最近 12 个月") {
		t.Fatalf("切换主题到喝水失败: idx=%d", app.trendTheme.Get())
	}
	if _, ok := tt.AccessByRole(ui.RoleImage, "喝水趋势图"); !ok {
		t.Error("喝水年视图应有趋势图")
	}
	if err := tt.Click("冥想"); err != nil {
		t.Fatalf("点击冥想主题页签失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if app.trendTheme.Get() != 5 || !tt.HasText("冥想 · 最近 12 个月") {
		t.Fatalf("切换主题到冥想失败: idx=%d", app.trendTheme.Get())
	}
	if !habitHasSubstring(tt, "最近 12 个月还没有冥想打卡记录，去打个卡吧") {
		t.Error("冥想空数据应显示空状态")
	}
	if _, ok := tt.AccessByRole(ui.RoleImage, "冥想趋势图"); ok {
		t.Error("空数据时不应渲染趋势图")
	}
	// 切回天范围仍为空（沿用冥想主题）。
	if err := tt.Click("天"); err != nil {
		t.Fatalf("点击「天」失败: %v", err)
	}
	tt.Frame()
	if !tt.HasText("冥想 · 最近 7 天") || !habitHasSubstring(tt, "最近 7 天还没有冥想打卡记录，去打个卡吧") {
		t.Error("冥想天视图空状态不对")
	}
}

func TestHabitReminderFlow(t *testing.T) {
	d := NewEmptyState()
	app, tt, notified := newHabitTestApp(t, false, &d)
	if err := tt.Click("主题"); err != nil {
		t.Fatalf("点击主题页签失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if app.tab.Get() != 3 {
		t.Fatalf("tab = %d，期望 3", app.tab.Get())
	}
	for _, want := range []string{"主题与提醒", "6 个主题 · 0 条提醒已开启 · 到点提醒你打卡", "提醒（0）", "还没有提醒，添加一个，到点提醒你打卡。"} {
		if !tt.HasText(want) {
			t.Errorf("主题页未显示 %q", want)
		}
	}

	// 添加每天 07:30 的提醒（默认下一个整点 16:00，先在 Stepper 上按 Down）。
	if err := tt.Click("添加提醒：学习"); err != nil {
		t.Fatalf("点击添加提醒失败: %v", err)
	}
	settleHabit(tt)
	if !app.remOpen.Get() || app.remEditID != "" || app.remKind.Get() != 0 {
		t.Fatalf("新建提醒面板状态不对: open=%v id=%q kind=%d", app.remOpen.Get(), app.remEditID, app.remKind.Get())
	}
	if app.remHour.Peek() != 16 || app.remMinute.Peek() != 0 {
		t.Errorf("新提醒默认时间 = %.0f:%.0f，期望 16:00", app.remHour.Peek(), app.remMinute.Peek())
	}
	if !habitHasSubstring(tt, "添加提醒 · 学习") {
		t.Error("提醒面板标题未显示")
	}
	if err := tt.Focus("提醒小时"); err != nil {
		t.Fatalf("聚焦提醒小时失败: %v", err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if app.remHour.Peek() != 15 {
		t.Fatalf("提醒小时 Stepper Down 后 = %v，期望 15", app.remHour.Peek())
	}
	app.remHour.Set(7)
	app.remMinute.Set(30)
	tt.Frame()
	if err := tt.Click("保存提醒"); err != nil {
		t.Fatalf("保存每天提醒失败: %v", err)
	}
	settleHabit(tt)
	if app.remOpen.Get() || len(app.data.Reminders) != 1 {
		t.Fatalf("保存后 remOpen=%v reminders=%d，期望 false/1", app.remOpen.Get(), len(app.data.Reminders))
	}
	r1 := app.data.Reminders[0]
	if r1.ThemeID != "study" || r1.Kind != ReminderDaily || r1.Hour != 7 || r1.Minute != 30 || !r1.Enabled || !strings.HasPrefix(r1.ID, "r-") {
		t.Errorf("每天提醒保存不对: %+v", r1)
	}
	if !tt.HasText("每天 07:30") || !tt.HasText("提醒（1）") {
		t.Error("保存后主题卡片未显示每天 07:30 提醒")
	}
	if !tt.HasText("下次：明天 07:30") {
		t.Error("每天 07:30 的提醒应显示「下次：明天 07:30」（今天是周日 15:30）")
	}

	// 添加每周五 18:00 的提醒（Segmented 切每周 + Selector 选周五）。
	if err := tt.Click("添加提醒：学习"); err != nil {
		t.Fatalf("再次点击添加提醒失败: %v", err)
	}
	settleHabit(tt)
	if err := tt.Click("每周"); err != nil {
		t.Fatalf("点击「每周」失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if app.remKind.Get() != 1 {
		t.Fatalf("切换每周后 remKind=%d，期望 1", app.remKind.Get())
	}
	if !tt.HasText("每周几") || !tt.HasText("周五") {
		t.Error("每周规则区未显示")
	}
	if err := tt.Click("周五"); err != nil {
		t.Fatalf("在 Selector 中选择周五失败: %v", err)
	}
	tt.Frame()
	if app.remWeekday.Get() != 4 {
		t.Fatalf("选择周五后 remWeekday=%d，期望 4", app.remWeekday.Get())
	}
	app.remHour.Set(18)
	app.remMinute.Set(0)
	tt.Frame()
	if !habitHasSubstring(tt, "将在「每周五 18:00」提醒你") {
		t.Error("提醒时间预览未随星期 / 时间更新")
	}
	if err := tt.Click("保存提醒"); err != nil {
		t.Fatalf("保存每周提醒失败: %v", err)
	}
	settleHabit(tt)
	if len(app.data.Reminders) != 2 {
		t.Fatalf("保存每周提醒后 reminders=%d，期望 2", len(app.data.Reminders))
	}
	r2 := app.data.Reminders[1]
	if r2.Kind != ReminderWeekly || r2.Weekday != 4 || r2.Hour != 18 || r2.Minute != 0 || !r2.Enabled {
		t.Errorf("每周提醒保存不对: %+v", r2)
	}
	if !tt.HasText("每周五 18:00") {
		t.Error("保存后主题卡片未显示每周五 18:00")
	}
	if !tt.HasText("下次：12月25日 18:00") {
		t.Error("每周五 18:00 的提醒应显示下一次 12 月 25 日")
	}

	// 添加每月 31 日 08:00 的提醒，并检查月末说明。
	if err := tt.Click("添加提醒：学习"); err != nil {
		t.Fatalf("第三次点击添加提醒失败: %v", err)
	}
	settleHabit(tt)
	if err := tt.Click("每月"); err != nil {
		t.Fatalf("点击「每月」失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if app.remKind.Get() != 2 {
		t.Fatalf("切换每月后 remKind=%d，期望 2", app.remKind.Get())
	}
	app.remDay.Set(31)
	app.remHour.Set(8)
	app.remMinute.Set(0)
	tt.Frame()
	if !tt.HasText("每月几号") || !habitHasSubstring(tt, "当月没有这一天时，在月末最后一天提醒") {
		t.Error("每月 31 日的月末说明未显示")
	}
	if err := tt.Click("保存提醒"); err != nil {
		t.Fatalf("保存每月提醒失败: %v", err)
	}
	settleHabit(tt)
	if len(app.data.Reminders) != 3 {
		t.Fatalf("保存每月提醒后 reminders=%d，期望 3", len(app.data.Reminders))
	}
	r3 := app.data.Reminders[2]
	if r3.Kind != ReminderMonthly || r3.Day != 31 || r3.Hour != 8 || r3.Minute != 0 {
		t.Errorf("每月提醒保存不对: %+v", r3)
	}
	if !tt.HasText("每月 31 日 08:00") || !habitHasSubstring(tt, "每月 29–31 日的提醒：当月没有该日时，会在月末最后一天提醒。") {
		t.Error("保存后未显示每月 31 日提醒或月末说明")
	}
	if !tt.HasText("下次：12月31日 08:00") {
		t.Error("每月 31 日 08:00 的提醒应显示下一次 12 月 31 日")
	}

	// 编辑「每周五 18:00」为「每月 15 日 06:45」：同 ID 更新，不新增。
	scrollHabitTo(t, tt, "编辑提醒：每周五 18:00")
	if err := tt.Click("编辑提醒：每周五 18:00"); err != nil {
		t.Fatalf("点击编辑每周五提醒失败: %v", err)
	}
	settleHabit(tt)
	if app.remEditID != r2.ID || !habitHasSubstring(tt, "编辑提醒 · 学习") {
		t.Errorf("编辑面板状态不对: remEditID=%q", app.remEditID)
	}
	if err := tt.Click("每月"); err != nil {
		t.Fatalf("编辑时切到每月失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	app.remDay.Set(15)
	app.remHour.Set(6)
	app.remMinute.Set(45)
	tt.Frame()
	if err := tt.Click("保存提醒"); err != nil {
		t.Fatalf("保存编辑后的提醒失败: %v", err)
	}
	settleHabit(tt)
	if len(app.data.Reminders) != 3 {
		t.Fatalf("编辑后 reminders=%d，期望仍为 3", len(app.data.Reminders))
	}
	updated := app.data.Reminders[1]
	if updated.ID != r2.ID || updated.Kind != ReminderMonthly || updated.Day != 15 || updated.Hour != 6 || updated.Minute != 45 {
		t.Errorf("编辑后的提醒不对: %+v", updated)
	}
	if !tt.HasText("每月 15 日 06:45") {
		t.Error("编辑后主题卡片未显示每月 15 日 06:45")
	}
	if !tt.HasText("下次：2027年1月15日 06:45") {
		t.Error("每月 15 日 06:45 的提醒应显示下一次 2027 年 1 月 15 日")
	}
	if tt.HasText("每周五 18:00") {
		t.Error("编辑后旧的每周五 18:00 不应再显示")
	}

	// 暂停 / 恢复「每天 07:30」的提醒（真实 Switch 点击）。
	scrollHabitTop(t, tt)
	scrollHabitTo(t, tt, "提醒开关：每天 07:30")
	info, ok := tt.AccessByRole(ui.RoleSwitch, "提醒开关：每天 07:30")
	if !ok || !info.Checked {
		t.Fatalf("每天 07:30 开关应为 checked：ok=%v info=%+v", ok, info)
	}
	clickHabitAt(t, tt, info)
	settleHabit(tt)
	if app.data.Reminders[0].Enabled {
		t.Error("点击开关后每天 07:30 应暂停")
	}
	if !tt.HasText("已暂停") {
		t.Error("暂停提醒后应显示「已暂停」")
	}
	if info, ok := tt.AccessByRole(ui.RoleSwitch, "提醒开关：每天 07:30"); !ok || info.Checked {
		t.Errorf("暂停后开关应 unchecked：ok=%v checked=%v", ok, info.Checked)
	}
	// 再点一次恢复。
	scrollHabitTop(t, tt)
	scrollHabitTo(t, tt, "提醒开关：每天 07:30")
	info, ok = tt.AccessByRole(ui.RoleSwitch, "提醒开关：每天 07:30")
	if !ok {
		t.Fatal("恢复前找不到开关")
	}
	clickHabitAt(t, tt, info)
	settleHabit(tt)
	if !app.data.Reminders[0].Enabled {
		t.Error("再次点击开关后每天 07:30 应恢复开启")
	}
	if !tt.HasText("下次：明天 07:30") {
		t.Error("恢复开启后应恢复显示下次时间")
	}

	// 发送测试提醒（应用内提示 + 注入的通知回调）。
	scrollHabitTo(t, tt, "编辑提醒：每天 07:30")
	if err := tt.Click("编辑提醒：每天 07:30"); err != nil {
		t.Fatalf("打开编辑提醒失败: %v", err)
	}
	settleHabit(tt)
	if err := tt.Click("发送测试提醒"); err != nil {
		t.Fatalf("点击发送测试提醒失败: %v", err)
	}
	settleHabit(tt)
	if len(*notified) != 1 {
		t.Fatalf("测试提醒应调用通知回调 1 次，得到 %d 次", len(*notified))
	}
	if !strings.HasPrefix((*notified)[0], "小步打卡 · 测试提醒|") || !strings.Contains((*notified)[0], "每天 07:30") {
		t.Errorf("测试提醒内容不对: %q", (*notified)[0])
	}
	if !strings.Contains(app.notice.Get(), "测试提醒") {
		t.Errorf("测试提醒应设置应用内提示条: %q", app.notice.Get())
	}
	if err := tt.Click("取消编辑提醒"); err != nil {
		t.Fatalf("关闭提醒面板失败: %v", err)
	}
	settleHabit(tt)
	if app.remOpen.Get() {
		t.Error("取消后提醒面板应关闭")
	}
	// 测试提醒留下的应用内提示条包含「每天 07:30」；先关掉再验证删除后的界面。
	app.clearNotice()
	tt.Frame()
	tt.Frame()

	// 删除「每天 07:30」：确认框 → 确认。
	scrollHabitTo(t, tt, "删除提醒：每天 07:30")
	if err := tt.Click("删除提醒：每天 07:30"); err != nil {
		t.Fatalf("点击删除提醒失败: %v", err)
	}
	settleHabit(tt)
	if !tt.HasText("请确认") || !tt.HasText("确定删除提醒「每天 07:30」吗？") {
		t.Error("删除提醒确认框未显示正确文案")
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatalf("取消删除提醒失败: %v", err)
	}
	settleHabit(tt)
	if len(app.data.Reminders) != 3 {
		t.Errorf("取消删除后 reminders=%d，期望 3", len(app.data.Reminders))
	}
	scrollHabitTo(t, tt, "删除提醒：每天 07:30")
	if err := tt.Click("删除提醒：每天 07:30"); err != nil {
		t.Fatalf("再次点击删除提醒失败: %v", err)
	}
	settleHabit(tt)
	if err := tt.Click("确认"); err != nil {
		t.Fatalf("确认删除提醒失败: %v", err)
	}
	settleHabit(tt)
	if len(app.data.Reminders) != 2 || len(app.data.RemindersForTheme("study")) != 2 {
		t.Errorf("删除后 reminders=%d / study=%d，期望 2/2", len(app.data.Reminders), len(app.data.RemindersForTheme("study")))
	}
	if tt.HasText("每天 07:30") {
		t.Error("删除后不应再显示每天 07:30")
	}
}

func TestHabitReminderFiringAndNotice(t *testing.T) {
	d := NewEmptyState()
	_ = d.AddReminder(Reminder{ID: "r-due", ThemeID: "study", Kind: ReminderDaily, Hour: 15, Minute: 30, Enabled: true})
	_ = d.AddReminder(Reminder{ID: "r-off", ThemeID: "water", Kind: ReminderDaily, Hour: 15, Minute: 30, Enabled: false})
	_ = d.AddReminder(Reminder{ID: "r-other", ThemeID: "running", Kind: ReminderDaily, Hour: 15, Minute: 31, Enabled: true})
	app, tt, notified := newHabitTestApp(t, false, &d)

	fired := app.CheckReminders(shotNow())
	if len(fired) != 1 || fired[0].ID != "r-due" {
		t.Fatalf("到点提醒 = %+v，期望仅 r-due", fired)
	}
	if len(*notified) != 1 || (*notified)[0] != "小步打卡 · 学习|到点啦！今天的「学习」目标 60 分钟，去打个卡吧。" {
		t.Errorf("到点通知内容不对: %v", *notified)
	}
	if app.data.LastFired["r-due"] != "2026-12-20" {
		t.Errorf("LastFired[r-due] = %q，期望 2026-12-20", app.data.LastFired["r-due"])
	}
	if _, ok := app.data.LastFired["r-off"]; ok {
		t.Error("已暂停的提醒不应触发")
	}
	if !strings.Contains(app.notice.Get(), "学习 每天 15:30") {
		t.Errorf("到点后应用内提示条文案不对: %q", app.notice.Get())
	}
	tt.Frame()
	tt.Frame()
	if !habitHasSubstring(tt, "到点提醒：学习 每天 15:30") {
		t.Errorf("今日页应显示应用内提醒条，texts=%v", tt.Texts())
	}
	// 同一分钟不重复触发；下一分钟 r-other 触发。
	if again := app.CheckReminders(shotNow()); len(again) != 0 || len(*notified) != 1 {
		t.Errorf("同一分钟重复触发: %+v notified=%d", again, len(*notified))
	}
	nextMinute := shotNow().Add(time.Minute)
	if fired := app.CheckReminders(nextMinute); len(fired) != 1 || fired[0].ID != "r-other" {
		t.Errorf("下一分钟到点提醒 = %+v，期望 r-other", fired)
	}
	if !strings.Contains(app.notice.Get(), "跑步 每天 15:31") || !strings.Contains(app.notice.Get(), "现在就去打卡吧") {
		t.Errorf("第二轮到点后应用内提示条应更新为跑步：%q", app.notice.Get())
	}
	settleHabit(tt)
	if !habitHasSubstring(tt, "到点提醒：跑步 每天 15:31") {
		t.Errorf("提示条内容应随新到点提醒更新，texts=%v", tt.Texts())
	}
	// 关闭提示条。
	if err := tt.Click("关闭"); err != nil {
		// NoticeBar 关闭按钮朗读名为 Locale.Close（关闭）。
		t.Fatalf("关闭提醒条失败: %v", err)
	}
	tt.Frame()
	if app.notice.Get() != "" {
		t.Error("关闭后 notice 应清空")
	}
}

func TestHabitThemeToggleAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	data := DemoState(shotNow())
	app := newHabitAppWithData(data, path, shotNow, nil)
	app.autoRem = false
	tt := ui.NewTester(app.View, habitPhoneW, habitPhoneH)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if app.dark.Get() {
		t.Fatal("初始应为亮色")
	}
	if err := tt.Click("切换深浅主题"); err != nil {
		t.Fatalf("点击主题切换失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !app.dark.Get() || !app.data.Dark {
		t.Errorf("点击切换后 dark=%v data.Dark=%v，期望 true/true", app.dark.Get(), app.data.Dark)
	}
	if !tt.HasText("亮") {
		t.Error("暗色模式下切换按钮应显示「亮」")
	}
	loaded, found, err := LoadState(path)
	if err != nil || !found || !loaded.Dark {
		t.Errorf("切换暗色应落盘：found=%v err=%v dark=%v", found, err, loaded.Dark)
	}
	if err := tt.Click("切换深浅主题"); err != nil {
		t.Fatalf("再次点击主题切换失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if app.dark.Get() || app.data.Dark {
		t.Error("再次切换后应回到亮色")
	}
	loaded, _, _ = LoadState(path)
	if loaded.Dark {
		t.Error("切回亮色应落盘 dark=false")
	}
}

func TestHabitDataManagement(t *testing.T) {
	app, tt, _ := newHabitTestApp(t, false, nil)
	if err := tt.Click("主题"); err != nil {
		t.Fatalf("点击主题页签失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	scrollHabitTo(t, tt, "清空全部打卡记录")
	if err := tt.Click("清空全部打卡记录"); err != nil {
		t.Fatalf("点击清空打卡失败: %v", err)
	}
	settleHabit(tt)
	if !app.confirmOpen.Get() || !habitHasSubstring(tt, "确定清空全部打卡记录吗？提醒设置会保留") {
		t.Error("清空确认框未显示")
	}
	if err := tt.Click("确认"); err != nil {
		t.Fatalf("确认清空失败: %v", err)
	}
	settleHabit(tt)
	if len(app.data.Checkins) != 0 || len(app.data.Reminders) != 6 {
		t.Fatalf("清空后 checkins=%d reminders=%d，期望 0/6", len(app.data.Checkins), len(app.data.Reminders))
	}
	tt.Frame()
	if !habitHasSubstring(tt, "当前共 0 条打卡记录、6 条提醒。") {
		t.Error("清空后数据管理文案未更新")
	}

	// 清空后日历与今日都是空状态。
	scrollHabitTop(t, tt)
	if err := tt.Click("日历"); err != nil {
		t.Fatalf("切到日历失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	for _, want := range []string{"本月还没有打卡记录", "共 0 条打卡记录"} {
		if !tt.HasText(want) {
			t.Errorf("清空后日历未显示 %q", want)
		}
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, "12月20日 周日，无打卡"); !ok {
		t.Error("清空后日期格应读作无打卡")
	} else if info.Name != "12月20日 周日，无打卡" {
		t.Errorf("无打卡日期格朗读名 = %q", info.Name)
	}

	// 恢复演示数据：确认后记录回来，提醒与演示内容恢复。
	if err := tt.Click("主题"); err != nil {
		t.Fatalf("切回主题失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	scrollHabitTo(t, tt, "恢复演示数据")
	if err := tt.Click("恢复演示数据"); err != nil {
		t.Fatalf("点击恢复演示数据失败: %v", err)
	}
	settleHabit(tt)
	if !habitHasSubstring(tt, "确定恢复演示数据吗？") {
		t.Error("恢复演示数据的确认框未显示")
	}
	if err := tt.Click("确认"); err != nil {
		t.Fatalf("确认恢复演示数据失败: %v", err)
	}
	settleHabit(tt)
	if len(app.data.Checkins) < 100 || len(app.data.Reminders) != 6 {
		t.Errorf("恢复后 checkins=%d reminders=%d，期望演示数据", len(app.data.Checkins), len(app.data.Reminders))
	}
	if actual := app.data.TodaySum("study", shotNow()); actual != 45 {
		t.Errorf("恢复后今日学习合计 = %v，期望 45", actual)
	}

	// 取消路径：弹确认框后取消，不应清空。
	countBefore := len(app.data.Checkins)
	tt.Frame()
	scrollHabitTo(t, tt, "清空全部打卡记录")
	if err := tt.Click("清空全部打卡记录"); err != nil {
		t.Fatalf("再次点击清空失败: %v", err)
	}
	settleHabit(tt)
	if err := tt.Click("取消"); err != nil {
		t.Fatalf("取消清空失败: %v", err)
	}
	settleHabit(tt)
	if len(app.data.Checkins) != countBefore {
		t.Errorf("取消清空后记录数 = %d，期望保持 %d", len(app.data.Checkins), countBefore)
	}
}

func TestHabitEditCheckinFromCalendarAndToday(t *testing.T) {
	d := NewEmptyState()
	if err := d.AddCheckin(Checkin{ID: "c-study", ThemeID: "study", At: time.Date(2026, 12, 20, 9, 0, 0, 0, testLoc), Value: 45, Note: "旧备注"}); err != nil {
		t.Fatal(err)
	}
	if err := d.AddCheckin(Checkin{ID: "c-water", ThemeID: "water", At: time.Date(2026, 12, 20, 10, 0, 0, 0, testLoc), Value: 4}); err != nil {
		t.Fatal(err)
	}
	app, tt, _ := newHabitTestApp(t, false, &d)

	// 从日历明细进入编辑：标题、默认字段来自所选记录。
	if err := tt.Click("日历"); err != nil {
		t.Fatalf("点击日历失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	scrollHabitTo(t, tt, "编辑打卡：学习 09:00")
	if err := tt.Click("编辑打卡：学习 09:00"); err != nil {
		t.Fatalf("点击编辑打卡失败: %v", err)
	}
	settleHabit(tt)
	if app.ciEditID != "c-study" || !habitHasSubstring(tt, "编辑「学习」打卡") {
		t.Fatalf("编辑面板状态不对: ciEditID=%q open=%v", app.ciEditID, app.ciOpen.Get())
	}
	if app.ciValue.Peek() != 45 || app.ciHour.Peek() != 9 || app.ciMinute.Peek() != 0 || app.ciNote.Peek() != "旧备注" || !sameDay(app.ciDate.Peek(), shotNow()) {
		t.Errorf("编辑面板未带出原记录字段: value=%v time=%.0f:%.0f note=%q date=%v", app.ciValue.Peek(), app.ciHour.Peek(), app.ciMinute.Peek(), app.ciNote.Peek(), app.ciDate.Peek())
	}
	if !tt.HasText("保存修改") || tt.HasText("保存打卡") {
		t.Error("编辑模式应只显示「保存修改」按钮")
	}
	app.ciValue.Set(75)
	app.ciHour.Set(8)
	app.ciMinute.Set(15)
	app.ciNote.Set("更新后的学习记录")
	tt.Frame()
	if err := tt.Click("保存修改"); err != nil {
		t.Fatalf("点击保存修改失败: %v", err)
	}
	settleHabit(tt)
	if app.ciOpen.Get() || app.ciEditID != "" {
		t.Errorf("保存修改后 ciOpen=%v ciEditID=%q", app.ciOpen.Get(), app.ciEditID)
	}
	if len(app.data.Checkins) != 2 {
		t.Fatalf("编辑不应新增记录: %d", len(app.data.Checkins))
	}
	var study, water *Checkin
	for i := range app.data.Checkins {
		switch app.data.Checkins[i].ID {
		case "c-study":
			study = &app.data.Checkins[i]
		case "c-water":
			water = &app.data.Checkins[i]
		}
	}
	if study == nil || study.Value != 75 || study.Note != "更新后的学习记录" || !study.At.Equal(time.Date(2026, 12, 20, 8, 15, 0, 0, testLoc)) {
		t.Errorf("编辑后的学习记录不对: %+v", study)
	}
	if water == nil || water.Value != 4 || !water.At.Equal(time.Date(2026, 12, 20, 10, 0, 0, 0, testLoc)) {
		t.Errorf("另一条记录不应被改动: %+v", water)
	}
	tt.Frame()
	for _, want := range []string{"75 分钟", "08:15", "更新后的学习记录"} {
		if !tt.HasText(want) {
			t.Errorf("编辑后日历明细未显示 %q", want)
		}
	}
	if tt.HasText("旧备注") {
		t.Error("编辑后旧备注不应再显示")
	}

	// 从今日页记录进入编辑，再到删除：全流程在今日页完成。
	if err := tt.Click("今日"); err != nil {
		t.Fatalf("点击今日失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	scrollHabitTo(t, tt, "编辑打卡：学习 08:15")
	if err := tt.Click("编辑打卡：学习 08:15"); err != nil {
		t.Fatalf("今日页点击编辑打卡失败: %v", err)
	}
	settleHabit(tt)
	if app.ciEditID != "c-study" || app.ciValue.Peek() != 75 || app.ciHour.Peek() != 8 || app.ciMinute.Peek() != 15 {
		t.Fatalf("今日页编辑默认值不对: id=%q value=%v time=%.0f:%.0f", app.ciEditID, app.ciValue.Peek(), app.ciHour.Peek(), app.ciMinute.Peek())
	}
	app.ciValue.Set(80)
	tt.Frame()
	if err := tt.Click("保存修改"); err != nil {
		t.Fatalf("今日页保存修改失败: %v", err)
	}
	settleHabit(tt)
	for _, c := range app.data.Checkins {
		if c.ID == "c-study" && c.Value != 80 {
			t.Errorf("今日页保存后学习数值 = %v，期望 80", c.Value)
		}
	}
	scrollHabitTo(t, tt, "删除打卡：学习 80分钟")
	if err := tt.Click("删除打卡：学习 80分钟"); err != nil {
		t.Fatalf("今日页点击删除打卡失败: %v", err)
	}
	settleHabit(tt)
	if !tt.HasText("确定删除这条「学习」打卡（80 分钟）吗？删除后不可恢复。") {
		t.Error("今日页删除确认正文未显示")
	}
	if err := tt.Click("确认"); err != nil {
		t.Fatalf("今日页确认删除失败: %v", err)
	}
	settleHabit(tt)
	if len(app.data.Checkins) != 1 || app.data.Checkins[0].ID != "c-water" {
		t.Errorf("今日页删除后记录不对: %+v", app.data.Checkins)
	}
	scrollHabitTop(t, tt)
	if !tt.HasText("今天已打卡 1 次") || !tt.HasText("4 杯") {
		t.Error("今日删除后记录计数 / 剩余记录未刷新")
	}
}

func TestHabitCheckinDateNavigationAndFutureGuard(t *testing.T) {
	d := NewEmptyState()
	app, tt, _ := newHabitTestApp(t, false, &d)

	if err := tt.Click("打卡：学习"); err != nil {
		t.Fatalf("点击学习打卡失败: %v", err)
	}
	settleHabit(tt)
	// 今天打开：前一天可用，后一天（去未来）禁用。
	prev, ok := tt.AccessByRole(ui.RoleButton, "前一天")
	if !ok || prev.Disabled {
		t.Errorf("今天的「前一天」应可用：ok=%v info=%+v", ok, prev)
	}
	next, ok := tt.AccessByRole(ui.RoleButton, "后一天")
	if !ok || !next.Disabled {
		t.Errorf("今天打开时「后一天」应禁用：ok=%v info=%+v", ok, next)
	}
	if err := tt.Click("前一天"); err != nil {
		t.Fatalf("点击前一天失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !sameDay(app.ciDate.Peek(), time.Date(2026, 12, 19, 0, 0, 0, 0, testLoc)) {
		t.Fatalf("前一天后 ciDate=%v，期望 12/19", app.ciDate.Peek())
	}
	if !habitHasSubstring(tt, "补记 · 12月19日 周六") {
		t.Errorf("前一天后日期文案应为「补记 · 12月19日 周六」，texts=%v", tt.Texts())
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, "后一天"); !ok || info.Disabled {
		t.Errorf("回到过去后「后一天」应可用：ok=%v info=%+v", ok, info)
	}
	if err := tt.Click("后一天"); err != nil {
		t.Fatalf("点击后一天失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !sameDay(app.ciDate.Peek(), shotNow()) || !habitHasSubstring(tt, "今天 · 12月20日 周日") {
		t.Errorf("后一天应回到今天：date=%v", app.ciDate.Peek())
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, "后一天"); !ok || !info.Disabled {
		t.Errorf("回到今天后「后一天」应再次禁用：ok=%v info=%+v", ok, info)
	}
	// 给昨天补一条：记录时间应为昨天 15:30，今日统计仍为 0。
	if err := tt.Click("前一天"); err != nil {
		t.Fatalf("再次点击前一天失败: %v", err)
	}
	tt.Frame()
	app.ciValue.Set(30)
	tt.Frame()
	if err := tt.Click("保存打卡"); err != nil {
		t.Fatalf("保存昨日补记失败: %v", err)
	}
	settleHabit(tt)
	if app.ciOpen.Get() || len(app.data.Checkins) != 1 {
		t.Fatalf("补记保存后 open=%v checkins=%d", app.ciOpen.Get(), len(app.data.Checkins))
	}
	got := app.data.Checkins[0]
	if !got.At.Equal(time.Date(2026, 12, 19, 15, 30, 0, 0, testLoc)) || got.Value != 30 {
		t.Errorf("补记记录 = %+v，期望 2026-12-19 15:30 / 30", got)
	}
	if len(app.data.CheckinsOn(shotNow())) != 0 || app.data.TodaySum("study", shotNow()) != 0 {
		t.Error("昨天的补记不应计入今日")
	}
	// 今天打开并改成将来时间：拒绝保存并保留面板。
	if err := tt.Click("打卡：学习"); err != nil {
		t.Fatalf("再次打开打卡失败: %v", err)
	}
	settleHabit(tt)
	app.ciHour.Set(23)
	app.ciMinute.Set(59)
	app.ciValue.Set(40)
	tt.Frame()
	if err := tt.Click("保存打卡"); err != nil {
		t.Fatalf("保存未来时间失败: %v", err)
	}
	settleHabit(tt)
	if !app.ciOpen.Get() {
		t.Fatal("未来时间校验失败时面板应保持打开")
	}
	if len(app.data.Checkins) != 1 {
		t.Errorf("未来时间不应写入记录，当前 %d 条", len(app.data.Checkins))
	}
	if !tt.HasText("打卡时间不能晚于当前时间") {
		t.Error("未来时间应显示校验文案")
	}
	if err := tt.Click("取消打卡"); err != nil {
		t.Fatalf("取消失败: %v", err)
	}
	settleHabit(tt)
	if app.ciOpen.Get() || len(app.data.Checkins) != 1 {
		t.Error("取消后应保持仅 1 条昨日记录")
	}

	// 日历上的未来日期：显示「未来日期」，不提供补记入口。
	if err := tt.Click("日历"); err != nil {
		t.Fatalf("点击日历失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	scrollHabitTop(t, tt)
	if err := tt.Click("下个月"); err != nil {
		t.Fatalf("点击下个月失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !sameMonth(app.calMonth.Get(), time.Date(2027, 1, 1, 0, 0, 0, 0, testLoc)) {
		t.Fatalf("下个月后 calMonth=%v", app.calMonth.Get())
	}
	if err := tt.Click("1月2日 周六，无打卡"); err != nil {
		t.Fatalf("点击未来日期 1/2 失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !sameDay(app.selDay.Get(), time.Date(2027, 1, 2, 0, 0, 0, 0, testLoc)) {
		t.Errorf("selDay = %v，期望 2027-01-02", app.selDay.Get())
	}
	for _, want := range []string{"未来日期", "这一天还没有到来"} {
		if !tt.HasText(want) {
			t.Errorf("未来日期应显示 %q", want)
		}
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "补记：1月2日 周六"); ok {
		t.Error("未来日期不应提供补记按钮")
	}
}

func TestHabitCustomThemeFlow(t *testing.T) {
	d := NewEmptyState()
	app, tt, _ := newHabitTestApp(t, false, &d)
	if err := tt.Click("主题"); err != nil {
		t.Fatalf("点击主题页签失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !tt.HasText("内置 6 个主题 · 自定义 0 / 12 个") {
		t.Error("初始自定义主题计数未显示")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "新建主题"); !ok {
		t.Error("缺少「新建主题」入口")
	}
	if err := tt.Click("新建主题"); err != nil {
		t.Fatalf("点击新建主题失败: %v", err)
	}
	settleHabit(tt)
	if !app.themeOpen.Get() {
		t.Fatal("点击新建主题后应打开主题面板")
	}
	for _, want := range []string{"新建主题", "选个喜欢的图标和颜色，实时预览", "主题名称"} {
		if !tt.HasText(want) {
			t.Errorf("主题面板未显示 %q", want)
		}
	}

	// 空名称点击创建：留在面板并提示。
	if err := tt.Click("创建主题"); err != nil {
		t.Fatalf("点击创建主题（空名称）失败: %v", err)
	}
	tt.Frame()
	if !app.themeOpen.Get() || len(app.data.CustomThemes) != 0 {
		t.Errorf("空名称不应创建成功: open=%v custom=%d", app.themeOpen.Get(), len(app.data.CustomThemes))
	}
	if !tt.HasText("请填写主题名称") {
		t.Error("空名称应显示校验提示")
	}

	// 通过真实输入填写名称 / 说明 / 单位；Stepper 键盘调整目标。
	if err := tt.Focus("输入主题名称"); err != nil {
		t.Fatalf("聚焦主题名称失败: %v", err)
	}
	tt.Type("练字")
	if err := tt.Focus("输入主题说明"); err != nil {
		t.Fatalf("聚焦主题说明失败: %v", err)
	}
	tt.Type("每天练字 20 分钟")
	if err := tt.Focus("输入指标单位"); err != nil {
		t.Fatalf("聚焦指标单位失败: %v", err)
	}
	tt.Type("页")
	tt.Frame()
	if app.thName.Peek() != "练字" || app.thDesc.Peek() != "每天练字 20 分钟" || app.thUnit.Peek() != "页" {
		t.Fatalf("主题表单输入未同步: name=%q desc=%q unit=%q", app.thName.Peek(), app.thDesc.Peek(), app.thUnit.Peek())
	}
	if app.thTarget.Peek() != 20 {
		t.Fatalf("每日目标默认值 = %v，期望 20", app.thTarget.Peek())
	}
	if err := tt.Focus("自定义主题每日目标"); err != nil {
		t.Fatalf("聚焦每日目标失败: %v", err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if app.thTarget.Peek() != 18 {
		t.Fatalf("目标 Stepper Down×2 后 = %v，期望 18", app.thTarget.Peek())
	}
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if app.thTarget.Peek() != 20 {
		t.Fatalf("目标 Stepper Up×2 后 = %v，期望 20", app.thTarget.Peek())
	}
	// 选图标「星星」（index 6）与颜色「粉色」（index 7）。
	if err := tt.Click("星星"); err != nil {
		t.Fatalf("点击图标星星失败: %v", err)
	}
	tt.Frame()
	if app.thIcon.Get() != 6 {
		t.Fatalf("选择星星后 thIcon=%d，期望 6", app.thIcon.Get())
	}
	if err := tt.Click("主题颜色：粉色"); err != nil {
		t.Fatalf("点击粉色色块失败: %v", err)
	}
	tt.Frame()
	if app.thColor.Get() != 7 {
		t.Fatalf("选择粉色后 thColor=%d，期望 7", app.thColor.Get())
	}
	if err := tt.Click("创建主题"); err != nil {
		t.Fatalf("点击创建主题失败: %v", err)
	}
	settleHabit(tt)
	if app.themeOpen.Get() || len(app.data.CustomThemes) != 1 {
		t.Fatalf("创建后 open=%v custom=%d，期望 false/1", app.themeOpen.Get(), len(app.data.CustomThemes))
	}
	created := app.data.CustomThemes[0]
	if !strings.HasPrefix(created.ID, "theme-") || created.Name != "练字" || created.Desc != "每天练字 20 分钟" || created.Unit != "页" ||
		created.Target != 20 || created.IconKey != "star" || created.ColorKey != "pink" {
		t.Errorf("创建后的主题字段不对: %+v", created)
	}
	tt.Frame()
	for _, want := range []string{"练字", "自定义", "内置 6 个主题 · 自定义 1 / 12 个"} {
		if !tt.HasText(want) {
			t.Errorf("创建后主题页未显示 %q", want)
		}
	}

	// 给自定义主题加一条提醒：每天 21:00。
	scrollHabitTo(t, tt, "添加提醒：练字")
	if err := tt.Click("添加提醒：练字"); err != nil {
		t.Fatalf("点击自定义主题添加提醒失败: %v", err)
	}
	settleHabit(tt)
	if !app.remOpen.Get() || app.remThemeID != created.ID {
		t.Fatalf("自定义主题提醒面板状态不对: open=%v theme=%q", app.remOpen.Get(), app.remThemeID)
	}
	if !habitHasSubstring(tt, "添加提醒 · 练字") {
		t.Error("提醒面板标题应显示自定义主题名")
	}
	app.remHour.Set(21)
	app.remMinute.Set(0)
	tt.Frame()
	if err := tt.Click("保存提醒"); err != nil {
		t.Fatalf("保存自定义主题提醒失败: %v", err)
	}
	settleHabit(tt)
	if app.remOpen.Get() || len(app.data.Reminders) != 1 || app.data.Reminders[0].ThemeID != created.ID {
		t.Fatalf("自定义主题提醒保存不对: open=%v reminders=%+v", app.remOpen.Get(), app.data.Reminders)
	}
	if !tt.HasText("每天 21:00") || !tt.HasText("下次：今天 21:00") {
		t.Error("自定义主题提醒未显示摘要 / 下次时间")
	}

	// 今日页为自定义主题打卡。
	if err := tt.Click("今日"); err != nil {
		t.Fatalf("点击今日失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	scrollHabitTo(t, tt, "打卡：练字")
	if err := tt.Click("打卡：练字"); err != nil {
		t.Fatalf("点击自定义主题打卡失败: %v", err)
	}
	settleHabit(tt)
	if app.ciThemeID != created.ID || !habitHasSubstring(tt, "记录一次「练字」") || !habitHasSubstring(tt, "目标 20 页") {
		t.Fatalf("自定义主题打卡面板不对: theme=%q", app.ciThemeID)
	}
	if app.ciValue.Peek() != 20 {
		t.Errorf("自定义主题默认数值 = %v，期望目标 20", app.ciValue.Peek())
	}
	if err := tt.Click("保存打卡"); err != nil {
		t.Fatalf("保存自定义主题打卡失败: %v", err)
	}
	settleHabit(tt)
	if len(app.data.Checkins) != 1 || app.data.Checkins[0].ThemeID != created.ID || app.data.Checkins[0].Value != 20 {
		t.Fatalf("自定义主题打卡记录不对: %+v", app.data.Checkins)
	}
	tt.Frame()
	if !tt.HasText("今日 20 / 20 页") || !tt.HasText("已达标") {
		t.Error("今日页未显示自定义主题进度 / 达标")
	}

	// 日历：日期格与明细都能显示自定义主题。
	if err := tt.Click("日历"); err != nil {
		t.Fatalf("点击日历失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "12月20日 周日，已打卡：练字，共 1 条"); !ok {
		t.Error("日历日期格未显示自定义主题")
	}
	for _, want := range []string{"共 1 条打卡记录", "20 页"} {
		if !tt.HasText(want) {
			t.Errorf("日历明细未显示 %q", want)
		}
	}

	// 趋势：主题 Tabs 增加自定义主题，并能绘制曲线。
	if err := tt.Click("趋势"); err != nil {
		t.Fatalf("点击趋势失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !tt.HasText("练字") {
		t.Error("趋势主题 Tabs 未包含自定义主题")
	}
	// 第 7 个主题页签在横向滚动的 Tabs 末端：先横向滚动到可见位置再点击。
	tt.Scroll(ui.Point{X: habitPhoneW / 2, Y: 128}, 600, 0)
	tt.Frame()
	if err := tt.Click("练字"); err != nil {
		t.Fatalf("点击趋势里的练字页签失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if app.trendTheme.Get() != 6 || !tt.HasText("练字 · 最近 7 天") {
		t.Fatalf("趋势切到自定义主题失败: idx=%d", app.trendTheme.Get())
	}
	if info, ok := tt.AccessByRole(ui.RoleImage, "练字趋势图"); !ok {
		t.Error("自定义主题缺少趋势图")
	} else if !strings.Contains(info.Description, "累计 20 页，打卡 1 次") {
		t.Errorf("自定义主题趋势描述不对: %q", info.Description)
	}

	// 删除自定义主题：先取消保留，再确认级联删除记录 / 提醒，趋势回退到第一个主题。
	if err := tt.Click("主题"); err != nil {
		t.Fatalf("点击主题失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	scrollHabitTo(t, tt, "删除主题：练字")
	if err := tt.Click("删除主题：练字"); err != nil {
		t.Fatalf("点击删除主题失败: %v", err)
	}
	settleHabit(tt)
	wantBody := "确定删除自定义主题「练字」吗？它的 1 条打卡记录和 1 条提醒也会一并删除，且不可恢复。"
	if !tt.HasText("请确认") || !tt.HasText(wantBody) {
		t.Errorf("删除主题确认正文不对，期望 %q", wantBody)
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatalf("取消删除主题失败: %v", err)
	}
	settleHabit(tt)
	if len(app.data.CustomThemes) != 1 || len(app.data.Checkins) != 1 || len(app.data.Reminders) != 1 {
		t.Error("取消删除后主题 / 记录 / 提醒都应保留")
	}
	scrollHabitTo(t, tt, "删除主题：练字")
	if err := tt.Click("删除主题：练字"); err != nil {
		t.Fatalf("再次点击删除主题失败: %v", err)
	}
	settleHabit(tt)
	if err := tt.Click("确认"); err != nil {
		t.Fatalf("确认删除主题失败: %v", err)
	}
	settleHabit(tt)
	if len(app.data.CustomThemes) != 0 || len(app.data.Checkins) != 0 || len(app.data.Reminders) != 0 || len(app.data.Themes()) != 6 {
		t.Fatalf("删除主题后数据未级联清理: custom=%d checkins=%d reminders=%d all=%d",
			len(app.data.CustomThemes), len(app.data.Checkins), len(app.data.Reminders), len(app.data.Themes()))
	}
	if app.trendTheme.Get() != 0 {
		t.Errorf("删除当前趋势主题后应回退到第一个主题，trendTheme=%d", app.trendTheme.Get())
	}
	tt.Frame()
	if !tt.HasText("内置 6 个主题 · 自定义 0 / 12 个") {
		t.Error("删除后自定义主题计数未更新")
	}
	if tt.HasText("练字") {
		t.Errorf("删除后界面仍出现「练字」，texts=%v", tt.Texts())
	}
	// 趋势页回到默认主题，不应因删除越界 / 崩溃。
	if err := tt.Click("趋势"); err != nil {
		t.Fatalf("删除后切到趋势失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !tt.HasText("学习 · 最近 7 天") {
		t.Error("删除自定义主题后趋势应回退到学习")
	}
}

func TestHabitCustomThemeValidationUI(t *testing.T) {
	d := NewEmptyState()
	app, tt, _ := newHabitTestApp(t, false, &d)
	if err := tt.Click("主题"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if err := tt.Click("新建主题"); err != nil {
		t.Fatalf("点击新建主题失败: %v", err)
	}
	settleHabit(tt)
	// 与内置主题同名：被拦截并保留面板。
	if err := tt.Focus("输入主题名称"); err != nil {
		t.Fatalf("聚焦主题名称失败: %v", err)
	}
	tt.Type("学习")
	if err := tt.Focus("输入指标单位"); err != nil {
		t.Fatalf("聚焦指标单位失败: %v", err)
	}
	tt.Type("分钟")
	tt.Frame()
	if err := tt.Click("创建主题"); err != nil {
		t.Fatalf("点击创建主题（重名）失败: %v", err)
	}
	tt.Frame()
	if !app.themeOpen.Get() || len(app.data.CustomThemes) != 0 {
		t.Errorf("重名不应创建成功: open=%v custom=%d", app.themeOpen.Get(), len(app.data.CustomThemes))
	}
	if !tt.HasText("已有同名主题，请换一个名字") {
		t.Error("重名应显示校验提示")
	}
	// 取消关闭；再次打开时表单与错误都被重置。
	if err := tt.Click("取消新建主题"); err != nil {
		t.Fatalf("取消新建主题失败: %v", err)
	}
	settleHabit(tt)
	if app.themeOpen.Get() {
		t.Error("取消后主题面板应关闭")
	}
	if err := tt.Click("新建主题"); err != nil {
		t.Fatalf("再次打开新建主题失败: %v", err)
	}
	settleHabit(tt)
	if app.thName.Peek() != "" || app.thDesc.Peek() != "" || app.thUnit.Peek() != "" || app.thTarget.Peek() != 20 ||
		app.thIcon.Peek() != 0 || app.thColor.Peek() != 0 || app.thErr.Peek() != "" {
		t.Errorf("重新打开后主题表单未重置: name=%q desc=%q unit=%q target=%v icon=%d color=%d err=%q",
			app.thName.Peek(), app.thDesc.Peek(), app.thUnit.Peek(), app.thTarget.Peek(), app.thIcon.Peek(), app.thColor.Peek(), app.thErr.Peek())
	}
	if tt.HasText("已有同名主题，请换一个名字") {
		t.Error("重新打开后不应保留旧错误")
	}
}
