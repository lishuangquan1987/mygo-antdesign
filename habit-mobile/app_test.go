package main

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/permissionflow"
	"github.com/egoist/mygo/ui"

	habitreminder "github.com/lishuangquan1987/mygo-antdesign/v2/habit-mobile/reminderplugin"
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

func TestHabitCustomThemeEditAndSortUI(t *testing.T) {
	d := NewEmptyState()
	if err := d.AddCustomTheme(Theme{ID: "theme-1", Name: "练字", Desc: "每天练字 20 分钟", IconKey: "star", ColorKey: "pink", Unit: "页", Target: 20}); err != nil {
		t.Fatal(err)
	}
	if err := d.AddCustomTheme(Theme{ID: "theme-2", Name: "背单词", Desc: "背 20 个单词", IconKey: "book", ColorKey: "cyan", Unit: "个", Target: 20}); err != nil {
		t.Fatal(err)
	}
	if err := d.AddCheckin(Checkin{ID: "cc1", ThemeID: "theme-1", At: testNow(), Value: 6}); err != nil {
		t.Fatal(err)
	}
	app, tt, _ := newHabitTestApp(t, false, &d)
	if err := tt.Click("主题"); err != nil {
		t.Fatalf("点击主题页签失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	scrollHabitTo(t, tt, "编辑主题：练字")
	if err := tt.Click("编辑主题：练字"); err != nil {
		t.Fatalf("点击编辑主题失败: %v", err)
	}
	settleHabit(tt)
	if !app.themeOpen.Get() || app.thEditID != "theme-1" {
		t.Fatalf("编辑面板未打开或主题 ID 不对: open=%v id=%q", app.themeOpen.Get(), app.thEditID)
	}
	for _, want := range []string{"编辑主题", "修改后立即生效，记录与提醒保持不变", "保存修改"} {
		if !tt.HasText(want) {
			t.Errorf("编辑面板未显示 %q", want)
		}
	}
	if app.thName.Peek() != "练字" || app.thDesc.Peek() != "每天练字 20 分钟" || app.thUnit.Peek() != "页" ||
		app.thTarget.Peek() != 20 || app.thIcon.Peek() != 6 || app.thColor.Peek() != 7 {
		t.Errorf("编辑面板未带入原值: name=%q desc=%q unit=%q target=%v icon=%d color=%d",
			app.thName.Peek(), app.thDesc.Peek(), app.thUnit.Peek(), app.thTarget.Peek(), app.thIcon.Peek(), app.thColor.Peek())
	}
	// 改成另一个自定义主题的名字：被拦截并保留面板。
	if err := tt.Focus("输入主题名称"); err != nil {
		t.Fatalf("聚焦输入主题名称失败: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("背单词")
	tt.Frame()
	if app.thName.Peek() != "背单词" {
		t.Fatalf("编辑时输入名称未同步: %q", app.thName.Peek())
	}
	if err := tt.Click("保存修改"); err != nil {
		t.Fatalf("点击保存修改（重名）失败: %v", err)
	}
	tt.Frame()
	if !app.themeOpen.Get() || !tt.HasText("已有同名主题，请换一个名字") {
		t.Error("编辑重名应留在面板并提示")
	}
	if app.data.CustomThemes[0].Name != "练字" {
		t.Errorf("重名保存不应改数据: %+v", app.data.CustomThemes[0])
	}
	// 改成合法的新名称，并调整目标 / 图标 / 颜色。
	if err := tt.Focus("输入主题名称"); err != nil {
		t.Fatalf("重试聚焦输入主题名称失败: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("练字进阶")
	tt.Frame()
	if app.thName.Peek() != "练字进阶" {
		t.Fatalf("重试输入名称未同步: %q", app.thName.Peek())
	}
	if err := tt.Focus("自定义主题每日目标"); err != nil {
		t.Fatalf("聚焦主题目标失败: %v", err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if app.thTarget.Peek() != 18 {
		t.Fatalf("编辑目标 Down×2 后 = %v，期望 18", app.thTarget.Peek())
	}
	if err := tt.Click("心愿"); err != nil {
		t.Fatalf("点击图标心愿失败: %v", err)
	}
	tt.Frame()
	if err := tt.Click("主题颜色：青色"); err != nil {
		t.Fatalf("点击青色失败: %v", err)
	}
	tt.Frame()
	if app.thIcon.Get() != 7 || app.thColor.Get() != 4 {
		t.Fatalf("编辑时图标 / 颜色选择不对: icon=%d color=%d", app.thIcon.Get(), app.thColor.Get())
	}
	if err := tt.Click("保存修改"); err != nil {
		t.Fatalf("点击保存修改失败: %v", err)
	}
	settleHabit(tt)
	if app.themeOpen.Get() || app.thEditID != "" {
		t.Fatalf("保存后编辑面板应关闭: open=%v id=%q", app.themeOpen.Get(), app.thEditID)
	}
	if len(app.data.CustomThemes) != 2 {
		t.Fatalf("编辑不应改变主题数量: %d", len(app.data.CustomThemes))
	}
	got := app.data.CustomThemes[0]
	if got.ID != "theme-1" || got.Name != "练字进阶" || got.Desc != "每天练字 20 分钟" || got.Unit != "页" ||
		got.Target != 18 || got.IconKey != "heart" || got.ColorKey != "cyan" {
		t.Errorf("编辑后的字段不对: %+v", got)
	}
	if len(app.data.Checkins) != 1 || app.data.Checkins[0].ThemeID != "theme-1" || app.data.Checkins[0].Value != 6 || app.data.Checkins[0].ID != "cc1" {
		t.Errorf("编辑主题不应影响打卡记录: %+v", app.data.Checkins)
	}
	tt.Frame()
	if !tt.HasText("练字进阶") {
		t.Error("编辑后主题页未显示新名字")
	}

	// 排序：下移 → [背单词, 练字进阶]；上移 → [练字进阶, 背单词]。
	scrollHabitTo(t, tt, "下移主题：练字进阶")
	if err := tt.Click("下移主题：练字进阶"); err != nil {
		t.Fatalf("点击下移主题失败: %v", err)
	}
	settleHabit(tt)
	if app.data.CustomThemes[0].ID != "theme-2" || app.data.CustomThemes[1].ID != "theme-1" {
		t.Fatalf("下移后顺序不对: %+v", app.data.CustomThemes)
	}
	scrollHabitTo(t, tt, "上移主题：练字进阶")
	if err := tt.Click("上移主题：练字进阶"); err != nil {
		t.Fatalf("点击上移主题失败: %v", err)
	}
	settleHabit(tt)
	if app.data.CustomThemes[0].ID != "theme-1" || app.data.CustomThemes[1].ID != "theme-2" {
		t.Fatalf("上移后顺序不对: %+v", app.data.CustomThemes)
	}
	// 边界按钮为 disabled：第一个不能上移、最后一个不能下移。
	scrollHabitTo(t, tt, "上移主题：练字进阶")
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleButton, "上移主题：练字进阶"); !ok || !info.Disabled {
		t.Errorf("第一个自定义主题的上移应禁用: ok=%v disabled=%v", ok, info.Disabled)
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, "下移主题：练字进阶"); !ok || info.Disabled {
		t.Errorf("第一个自定义主题的下移应可用: ok=%v disabled=%v", ok, info.Disabled)
	}
	scrollHabitTo(t, tt, "上移主题：背单词")
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleButton, "下移主题：背单词"); !ok || !info.Disabled {
		t.Errorf("最后一个自定义主题的下移应禁用: ok=%v disabled=%v", ok, info.Disabled)
	}
	if got := app.data.Themes(); len(got) != 8 || got[6].ID != "theme-1" || got[7].ID != "theme-2" {
		t.Errorf("Themes() 顺序应与自定义排序一致: %+v", got[6:])
	}
	// 编辑不改变「新建主题」时的初始状态。
	scrollHabitTop(t, tt)
	if err := tt.Click("新建主题"); err != nil {
		t.Fatalf("编辑后再次打开新建主题失败: %v", err)
	}
	settleHabit(tt)
	if !tt.HasText("新建主题") || !tt.HasText("创建主题") || app.thName.Peek() != "" || app.thEditID != "" {
		t.Errorf("新建主题面板未恢复初始状态: editID=%q name=%q", app.thEditID, app.thName.Peek())
	}
	if err := tt.Click("取消新建主题"); err != nil {
		t.Fatalf("取消新建主题失败: %v", err)
	}
	settleHabit(tt)
}

func TestHabitTrendChartSelection(t *testing.T) {
	app, tt, _ := newHabitTestApp(t, false, nil)
	if err := tt.Click("趋势"); err != nil {
		t.Fatalf("点击趋势页签失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if app.chartSel.Peek() != -1 {
		t.Fatalf("初始选点应为 -1，得到 %d", app.chartSel.Peek())
	}
	if !tt.HasText("点按曲线，或聚焦图表后按 ← → 查看每个点的数据") {
		t.Error("缺少图表交互提示")
	}
	series := BuildSeries(&app.data, "study", app.now(), TrendDay)
	if len(series.Buckets) != 7 || !series.HasData {
		t.Fatalf("演示学习日序列异常: %+v", series)
	}
	zeroIdx, dataIdx := -1, -1
	for i, b := range series.Buckets {
		if b.Count == 0 && zeroIdx < 0 {
			zeroIdx = i
		}
		if b.Count > 0 && b.Value > 0 {
			dataIdx = i
		}
	}
	if zeroIdx < 0 || dataIdx < 0 {
		t.Fatalf("演示数据应同时有有记录与无记录的点: %+v", series.Buckets)
	}
	chartInfo := func() (ui.AccessInfo, bool) {
		return tt.AccessByRole(ui.RoleImage, "学习趋势图")
	}
	clickBucket := func(i int) {
		t.Helper()
		info, ok := chartInfo()
		if !ok || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
			t.Fatalf("找不到图表可点击区域: ok=%v bounds=%+v", ok, info.Bounds)
		}
		fx := float32(0.055) + float32(0.9)*float32(i)/float32(len(series.Buckets)-1)
		tt.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W*fx, Y: info.Bounds.Y + info.Bounds.H/2})
		tt.Frame()
	}

	// 点按一个无记录的桶：也能读数（显示「无打卡记录」）。
	clickBucket(zeroIdx)
	if app.chartSel.Peek() != zeroIdx {
		t.Fatalf("点按无记录点后选点 = %d，期望 %d", app.chartSel.Peek(), zeroIdx)
	}
	if !tt.HasText("无打卡记录") {
		t.Error("点按无记录桶应显示「无打卡记录」")
	}
	// 点按一个有记录的桶：读数条显示日期、数值与次数；读屏描述包含当前选中。
	clickBucket(dataIdx)
	if app.chartSel.Peek() != dataIdx {
		t.Fatalf("点按有记录点后选点 = %d，期望 %d", app.chartSel.Peek(), dataIdx)
	}
	b := series.Buckets[dataIdx]
	summary := fmt.Sprintf("%s %s · 打卡 %d 次", formatValue(b.Value), series.Theme.Unit, b.Count)
	pointName := b.FullLabel
	if pointName == "" {
		pointName = b.Label
	}
	if !tt.HasText(summary) || !tt.HasText(pointName) {
		t.Errorf("读数条未显示 %q / %q", pointName, summary)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "清除选点"); !ok {
		t.Error("选中点后应显示「清除选点」按钮")
	}
	if info, ok := chartInfo(); !ok {
		t.Error("选中后趋势图读屏角色丢失")
	} else if !strings.Contains(info.Description, fmt.Sprintf("当前选中：%s：%s %s，打卡 %d 次。", pointName, formatValue(b.Value), series.Theme.Unit, b.Count)) {
		t.Errorf("选中后图表描述未包含当前点: %q", info.Description)
	}

	// 键盘读数：Tab 聚焦图表后 ← → / Home / End / Esc / Enter。
	if err := tt.Focus("学习趋势图"); err != nil {
		t.Fatalf("聚焦趋势图失败: %v", err)
	}
	if !tt.Focused("学习趋势图") {
		t.Fatal("趋势图应可键盘聚焦")
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if app.chartSel.Peek() != 0 {
		t.Errorf("Home 后选点 = %d，期望 0", app.chartSel.Peek())
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if app.chartSel.Peek() != 1 {
		t.Errorf("Right 后选点 = %d，期望 1", app.chartSel.Peek())
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if app.chartSel.Peek() != len(series.Buckets)-1 {
		t.Errorf("End 后选点 = %d，期望 %d", app.chartSel.Peek(), len(series.Buckets)-1)
	}
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if app.chartSel.Peek() != len(series.Buckets)-2 {
		t.Errorf("Left 后选点 = %d，期望 %d", app.chartSel.Peek(), len(series.Buckets)-2)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if app.chartSel.Peek() != -1 {
		t.Errorf("Esc 后选点 = %d，期望 -1", app.chartSel.Peek())
	}
	if !tt.HasText("点按曲线，或聚焦图表后按 ← → 查看每个点的数据") {
		t.Error("清除后应回到交互提示")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if app.chartSel.Peek() != 0 {
		t.Errorf("Enter 从无选点开始应选 0，得到 %d", app.chartSel.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	// 清除按钮。
	clickBucket(dataIdx)
	if err := tt.Click("清除选点"); err != nil {
		t.Fatalf("点击清除选点失败: %v", err)
	}
	tt.Frame()
	if app.chartSel.Peek() != -1 {
		t.Errorf("清除按钮后选点 = %d，期望 -1", app.chartSel.Peek())
	}

	// 切换范围 / 主题会清除旧选点，避免把旧坐标读到新序列。
	clickBucket(dataIdx)
	if err := tt.Click("月"); err != nil {
		t.Fatalf("点击月范围失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if app.trendMode.Get() != 1 || app.chartSel.Peek() != -1 {
		t.Errorf("切换月范围应清除选点: mode=%d sel=%d", app.trendMode.Get(), app.chartSel.Peek())
	}
	if !tt.HasText("点按曲线，或聚焦图表后按 ← → 查看每个点的数据") {
		t.Error("切换范围后应显示交互提示")
	}
	if err := tt.Click("天"); err != nil {
		t.Fatalf("点击天范围失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	clickBucket(dataIdx)
	if err := tt.Click("喝水"); err != nil {
		t.Fatalf("点击喝水主题失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if app.trendTheme.Get() != 4 || app.chartSel.Peek() != -1 {
		t.Errorf("切换主题应清除选点: theme=%d sel=%d", app.trendTheme.Get(), app.chartSel.Peek())
	}
	if _, ok := tt.AccessByRole(ui.RoleImage, "喝水趋势图"); !ok {
		t.Error("切换主题后喝水趋势图缺失")
	}
}

// fakeSystemHooks 模拟手机原生提醒插件与 permissionflow，让系统的异步授权 /
// 同步结果可被桌面 ui.Tester 驱动和断言。
type fakeSystemHooks struct {
	mu             sync.Mutex
	notif          permissionflow.Status
	exact          bool
	requestResult  permissionflow.Status
	requestErr     error
	syncErr        error
	syncDrop       int
	syncIncomplete bool
	permGate       chan struct{}
	syncGate       chan struct{}
	rules          [][]habitreminder.Rule
	requests       int
	notifOpens     int
	exactOpens     int
}

func (f *fakeSystemHooks) state() *systemReminderState {
	f.mu.Lock()
	ns, ex := f.notif, f.exact
	f.mu.Unlock()
	exactKey := "denied"
	if ex {
		exactKey = "allowed"
	}
	return &systemReminderState{
		supported:   true,
		exactNeeded: true,
		notifPerm:   ui.NewSignal(permissionStatusKey(ns)),
		exactPerm:   ui.NewSignal(exactKey),
		busy:        ui.NewSignal(false),
		note:        ui.NewSignal(""),
		probeStuck:  ui.NewSignal(false),
		syncWait:    habitreminder.SyncTimeout,
		permCheck: func(p permissionflow.Permission) (permissionflow.Status, error) {
			f.mu.Lock()
			defer f.mu.Unlock()
			return f.notif, nil
		},
		permRequest: func(ctx context.Context, p permissionflow.Permission) (permissionflow.Status, error) {
			f.mu.Lock()
			f.requests++
			gate, result, err := f.permGate, f.requestResult, f.requestErr
			f.mu.Unlock()
			if gate != nil {
				select {
				case <-gate:
				case <-ctx.Done():
					return permissionflow.Unknown, ctx.Err()
				}
			}
			if err != nil {
				return permissionflow.Unknown, err
			}
			f.mu.Lock()
			f.notif = result
			f.mu.Unlock()
			return result, nil
		},
		permOpen: func(p permissionflow.Permission) error {
			f.mu.Lock()
			f.notifOpens++
			f.mu.Unlock()
			return nil
		},
		exactAllowedFn: func(ctx context.Context) (bool, error) {
			f.mu.Lock()
			defer f.mu.Unlock()
			return f.exact, nil
		},
		exactOpenFn: func(ctx context.Context) error {
			f.mu.Lock()
			f.exactOpens++
			f.mu.Unlock()
			return nil
		},
		syncFn: func(ctx context.Context, rules []habitreminder.Rule) (habitreminder.SyncResult, error) {
			f.mu.Lock()
			cp := append([]habitreminder.Rule(nil), rules...)
			f.rules = append(f.rules, cp)
			err := f.syncErr
			drop := f.syncDrop
			incomplete := f.syncIncomplete
			gate := f.syncGate
			f.mu.Unlock()
			if gate != nil {
				<-gate
			}
			if err != nil {
				return habitreminder.SyncResult{}, err
			}
			scheduled := len(rules) - drop
			if scheduled < 0 {
				scheduled = 0
			}
			return habitreminder.SyncResult{
				Requests:       scheduled,
				RulesScheduled: scheduled,
				Complete:       scheduled == len(rules) && !incomplete,
			}, nil
		},
	}
}

func (f *fakeSystemHooks) setNotif(st permissionflow.Status) {
	f.mu.Lock()
	f.notif = st
	f.mu.Unlock()
}

func (f *fakeSystemHooks) setExact(v bool) {
	f.mu.Lock()
	f.exact = v
	f.mu.Unlock()
}

func (f *fakeSystemHooks) setSyncErr(err error) {
	f.mu.Lock()
	f.syncErr = err
	f.mu.Unlock()
}

func (f *fakeSystemHooks) setSyncDrop(n int) {
	f.mu.Lock()
	f.syncDrop = n
	f.mu.Unlock()
}

func (f *fakeSystemHooks) setSyncIncomplete(incomplete bool) {
	f.mu.Lock()
	f.syncIncomplete = incomplete
	f.mu.Unlock()
}

func (f *fakeSystemHooks) setGate(ch chan struct{}) {
	f.mu.Lock()
	f.permGate = ch
	f.mu.Unlock()
}

func (f *fakeSystemHooks) setSyncGate(ch chan struct{}) {
	f.mu.Lock()
	f.syncGate = ch
	f.mu.Unlock()
}

func (f *fakeSystemHooks) setRequestErr(err error) {
	f.mu.Lock()
	f.requestErr = err
	f.mu.Unlock()
}

func (f *fakeSystemHooks) ruleSets() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.rules)
}

func (f *fakeSystemHooks) lastRules() []habitreminder.Rule {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.rules) == 0 {
		return nil
	}
	return append([]habitreminder.Rule(nil), f.rules[len(f.rules)-1]...)
}

func (f *fakeSystemHooks) stats() (requests, notifOpens, exactOpens int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.requests, f.notifOpens, f.exactOpens
}

func waitSystemUntil(t *testing.T, app *HabitApp, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	for i := 0; i < 300; i++ {
		app.systemTimerTick()
		tt.Frame()
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("等待超时：%s（note=%q notif=%q exact=%q busy=%v）", what,
		app.sys.note.Peek(), app.sys.notifPerm.Peek(), app.sys.exactPerm.Peek(), app.sys.busy.Peek())
}

func TestHabitSystemReminderUnsupportedView(t *testing.T) {
	app, tt, _ := newHabitTestApp(t, false, nil)
	if app.sys == nil || app.sys.supported {
		t.Fatalf("桌面测试环境不应启用系统后台提醒: %+v", app.sys)
	}
	if err := tt.Click("主题"); err != nil {
		t.Fatalf("点击主题页签失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	scrollHabitTop(t, tt)
	for _, want := range []string{"系统后台提醒", "仅应用内", "当前平台不支持系统级后台提醒（Android / iOS 可用）"} {
		if !habitHasSubstring(tt, want) {
			t.Errorf("桌面端权限卡缺少说明 %q", want)
		}
	}
	for _, absent := range []string{"允许通知", "开启精确闹钟权限", "打开通知设置"} {
		if _, ok := tt.AccessByRole(ui.RoleButton, absent); ok {
			t.Errorf("桌面端不应出现手机权限按钮 %q", absent)
		}
	}
}

func TestHabitSystemReminderSyncAndPermissionFlow(t *testing.T) {
	d := NewEmptyState()
	if err := d.AddReminder(Reminder{ID: "r1", ThemeID: "study", Kind: ReminderDaily, Hour: 20, Minute: 0, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	app, tt, _ := newHabitTestApp(t, false, &d)
	if err := tt.Click("主题"); err != nil {
		t.Fatalf("点击主题页签失败: %v", err)
	}
	tt.Frame()
	tt.Frame()

	// 换成假手机环境：未授权通知、未开启精确闹钟。
	hooks := &fakeSystemHooks{notif: permissionflow.NotDetermined, exact: false, requestResult: permissionflow.Granted}
	app.sys = hooks.state()
	app.bootSystemReminders()
	app.bumpData()
	tt.Frame()
	tt.Frame()
	scrollHabitTop(t, tt)
	for _, want := range []string{"系统后台提醒", "系统调度", "通知权限", "精确闹钟", "未授权", "未开启", "已开启的提醒会交给系统调度"} {
		if !habitHasSubstring(tt, want) {
			t.Errorf("权限卡未显示 %q", want)
		}
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "允许通知"); !ok {
		t.Error("未授权时应提供「允许通知」按钮")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "开启精确闹钟权限"); !ok {
		t.Error("未开启精确闹钟时应提供「去开启」按钮")
	}
	waitSystemUntil(t, app, tt, "首次同步 1 条提醒", func() bool {
		return hooks.ruleSets() == 1 && app.sys.note.Peek() == "已同步 1 条系统提醒"
	})
	rules := hooks.lastRules()
	if len(rules) != 1 || rules[0].ID != "r1" || rules[0].Title != "小步打卡 · 学习" || rules[0].Kind != ReminderDaily ||
		rules[0].Hour != 20 || rules[0].Minute != 0 || !rules[0].Enabled {
		t.Errorf("同步给系统的规则不对: %+v", rules)
	}
	if !strings.Contains(rules[0].Body, "目标 60 分钟") || !strings.Contains(rules[0].Body, "学习") {
		t.Errorf("同步给系统的通知正文不对: %q", rules[0].Body)
	}
	tt.Frame()
	if !tt.HasText("已同步 1 条系统提醒") {
		t.Error("权限卡应显示同步结果")
	}

	// 点击「允许通知」：出现等待授权态；用户在系统弹窗允许后自动变为已允许。
	gate := make(chan struct{})
	hooks.setGate(gate)
	if err := tt.Click("允许通知"); err != nil {
		t.Fatalf("点击允许通知失败: %v", err)
	}
	tt.Frame()
	if !app.sys.busy.Peek() || app.sys.notifPerm.Peek() != "pending" {
		t.Fatalf("请求中应为 pending: busy=%v state=%q", app.sys.busy.Peek(), app.sys.notifPerm.Peek())
	}
	if !tt.HasText("等待授权…") || !habitHasSubstring(tt, "已向系统请求通知权限，请在系统弹窗中允许") {
		t.Error("等待授权时的界面提示不对")
	}
	close(gate)
	hooks.setGate(nil)
	waitSystemUntil(t, app, tt, "通知权限变为已允许", func() bool {
		return !app.sys.busy.Peek() && app.sys.notifPerm.Peek() == "granted"
	})
	requests, _, exactOpens := hooks.stats()
	if requests != 1 || exactOpens != 0 {
		t.Errorf("权限请求计数不对: requests=%d exactOpens=%d", requests, exactOpens)
	}
	tt.Frame()
	if !tt.HasText("已允许") {
		t.Error("授权后应显示已允许")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "允许通知"); ok {
		t.Error("已允许后不应再显示允许通知按钮")
	}

	// 打开精确闹钟设置 → 返回后变为已允许 → 自动重新同步（把非精确换成精确闹钟）。
	beforeSyncs := hooks.ruleSets()
	scrollHabitTop(t, tt)
	if err := tt.Click("开启精确闹钟权限"); err != nil {
		t.Fatalf("点击开启精确闹钟失败: %v", err)
	}
	tt.Frame()
	waitSystemUntil(t, app, tt, "打开精确闹钟设置", func() bool {
		_, _, opens := hooks.stats()
		return opens == 1 && habitHasSubstring(tt, "已打开「闹钟和提醒」设置；允许后返回应用会自动重新同步")
	})
	hooks.setExact(true)
	waitSystemUntil(t, app, tt, "精确闹钟开启后自动重新同步", func() bool {
		return app.sys.exactPerm.Peek() == "allowed" && hooks.ruleSets() > beforeSyncs && app.sys.note.Peek() == "已同步 1 条系统提醒"
	})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "开启精确闹钟权限"); ok {
		t.Error("精确闹钟已允许后不应再显示去开启按钮")
	}
	if len(hooks.lastRules()) != 1 {
		t.Error("精确闹钟重新同步后仍应有 1 条提醒")
	}

	// 暂停提醒：同步为空（取消系统闹钟）；恢复：重新同步 1 条。
	scrollHabitTo(t, tt, "提醒开关：每天 20:00")
	beforeSyncs = hooks.ruleSets()
	info, ok := tt.AccessByRole(ui.RoleSwitch, "提醒开关：每天 20:00")
	if !ok || !info.Checked {
		t.Fatalf("提醒开关初始应为开启: ok=%v %+v", ok, info)
	}
	clickHabitAt(t, tt, info)
	waitSystemUntil(t, app, tt, "暂停后同步空规则", func() bool {
		return hooks.ruleSets() > beforeSyncs && len(hooks.lastRules()) == 0 && app.sys.note.Peek() == "已同步：当前没有已开启的提醒"
	})
	scrollHabitTo(t, tt, "提醒开关：每天 20:00")
	beforeSyncs = hooks.ruleSets()
	info, ok = tt.AccessByRole(ui.RoleSwitch, "提醒开关：每天 20:00")
	if !ok || info.Checked {
		t.Fatalf("暂停后提醒开关应为关闭: ok=%v %+v", ok, info)
	}
	clickHabitAt(t, tt, info)
	waitSystemUntil(t, app, tt, "恢复后重新同步 1 条", func() bool {
		return hooks.ruleSets() > beforeSyncs && len(hooks.lastRules()) == 1 && app.sys.note.Peek() == "已同步 1 条系统提醒"
	})

	// 已拒绝：显示「已拒绝」+「打开设置」；打开系统设置后返回应用，权限变为已允许。
	scrollHabitTop(t, tt)
	hooks.setNotif(permissionflow.Denied)
	waitSystemUntil(t, app, tt, "探测到已拒绝", func() bool {
		return app.sys.notifPerm.Peek() == "denied"
	})
	tt.Frame()
	if app.sys.notifPerm.Peek() != "denied" || !tt.HasText("已拒绝") {
		t.Fatalf("应显示已拒绝: state=%q", app.sys.notifPerm.Peek())
	}
	scrollHabitTop(t, tt)
	if err := tt.Click("打开通知设置"); err != nil {
		t.Fatalf("点击打开通知设置失败: %v", err)
	}
	waitSystemUntil(t, app, tt, "打开通知设置并回显提示", func() bool {
		_, opens, _ := hooks.stats()
		return opens == 1 && habitHasSubstring(tt, "已打开系统通知设置；开启后返回应用会自动刷新")
	})
	_, notifOpens, _ := hooks.stats()
	if notifOpens != 1 {
		t.Errorf("应打开通知设置一次，得到 %d", notifOpens)
	}
	if !habitHasSubstring(tt, "已打开系统通知设置；开启后返回应用会自动刷新") {
		t.Error("打开通知设置后应有提示")
	}
	hooks.setNotif(permissionflow.Granted)
	waitSystemUntil(t, app, tt, "从设置返回后通知权限变为已允许", func() bool {
		return app.sys.notifPerm.Peek() == "granted"
	})

	// 同步失败：显示失败与重试；重试成功后恢复。
	hooks.setSyncErr(errors.New("boom"))
	beforeSyncs = hooks.ruleSets()
	app.retrySystemSync()
	waitSystemUntil(t, app, tt, "同步失败提示", func() bool {
		return hooks.ruleSets() > beforeSyncs && strings.Contains(app.sys.note.Peek(), "系统提醒同步失败：boom")
	})
	tt.Frame()
	if !habitHasSubstring(tt, "系统提醒同步失败：boom") {
		t.Error("同步失败应显示错误文案")
	}
	hooks.setSyncErr(nil)
	scrollHabitTop(t, tt)
	if err := tt.Click("重新同步系统提醒"); err != nil {
		t.Fatalf("点击重试同步失败: %v", err)
	}
	waitSystemUntil(t, app, tt, "重试后同步成功", func() bool {
		return app.sys.note.Peek() == "已同步 1 条系统提醒" && len(hooks.lastRules()) == 1
	})
	tt.Frame()
	if !tt.HasText("已同步 1 条系统提醒") {
		t.Error("重试成功后应显示已同步")
	}

	// 手机环境已交给系统调度：应用内到点时不再重复调用本地即时通知，只更新提示条。
	notifies := 0
	app.notify = func(title, body string) { notifies++ }
	now := app.now()
	app.data.Reminders[0].Hour = now.Hour()
	app.data.Reminders[0].Minute = now.Minute()
	app.data.LastFired = map[string]string{}
	fired := app.CheckReminders(now)
	if len(fired) != 1 {
		t.Fatalf("到点应触发 1 条提醒: %+v", fired)
	}
	if notifies != 0 {
		t.Errorf("系统后台提醒启用时不应重复发本地通知: notifies=%d", notifies)
	}
	if !habitHasSubstring(tt, "到点提醒：学习 每天") {
		t.Errorf("应用内提示条未更新: %v", tt.Texts())
	}
}
