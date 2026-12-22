package main

import (
	"errors"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/permissionflow"
	"github.com/egoist/mygo/ui"
)

// TestIDSequenceSurvivesReloadAndDeletes 覆盖代码审查发现的 ID 回退缺陷：
// seq 过去按条数重算，重启 / 删除后新主题会撞已有 theme-1 等 ID；打卡可能重号。
func TestIDSequenceSurvivesReloadAndDeletes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	if err := SaveState(path, NewEmptyState()); err != nil {
		t.Fatal(err)
	}
	createTheme := func(app *HabitApp, tt *ui.Tester, name string) {
		t.Helper()
		if err := tt.Click("主题"); err != nil {
			t.Fatalf("点击主题页签失败: %v", err)
		}
		tt.Frame()
		tt.Frame()
		if err := tt.Click("新建主题"); err != nil {
			t.Fatalf("点击新建主题失败: %v", err)
		}
		settleHabit(tt)
		app.thName.Set(name)
		app.thDesc.Set("Daily practice")
		app.thUnit.Set("min")
		app.thTarget.Set(15)
		tt.Frame()
		tt.Frame()
		if err := tt.Click("创建主题"); err != nil {
			t.Fatalf("点击创建主题失败: %v", err)
		}
		settleHabit(tt)
		tt.Frame()
	}
	newPersistent := func(path string) (*HabitApp, *ui.Tester) {
		t.Helper()
		app := NewHabitApp(path, testNow, nil)
		app.autoRem = false
		tt := ui.NewTester(app.View, habitPhoneW, habitPhoneH)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		return app, tt
	}

	first, tt1 := newPersistent(path)
	createTheme(first, tt1, "Yoga")
	if len(first.data.CustomThemes) != 1 {
		t.Fatalf("首次创建主题失败: err=%q themes=%+v", first.thErr.Peek(), first.data.CustomThemes)
	}
	firstID := first.data.CustomThemes[0].ID

	// 重启后（Checkins / Reminders 为空）再建主题，不能复用 firstID。
	second, tt2 := newPersistent(path)
	if len(second.data.CustomThemes) != 1 {
		t.Fatalf("重载后自定义主题数 = %d", len(second.data.CustomThemes))
	}
	createTheme(second, tt2, "Read2")
	if len(second.data.CustomThemes) != 2 || second.thErr.Peek() != "" {
		t.Fatalf("重启后创建第二个主题失败: err=%q themes=%+v", second.thErr.Peek(), second.data.CustomThemes)
	}
	secondID := second.data.CustomThemes[1].ID
	if secondID == firstID {
		t.Fatalf("重启后新主题复用了旧 ID: %q", secondID)
	}

	// 删除旧主题 → 重启 → 再建，也不能复用曾用过的 ID。
	if !second.data.DeleteTheme(second.data.CustomThemes[0].ID) {
		t.Fatal("删除旧主题失败")
	}
	if err := second.persist(); err != nil {
		t.Fatal(err)
	}
	third, tt3 := newPersistent(path)
	createTheme(third, tt3, "Read3")
	seen := map[string]bool{}
	if len(third.data.CustomThemes) != 2 {
		t.Fatalf("删除后重启再建失败: err=%q themes=%+v", third.thErr.Peek(), third.data.CustomThemes)
	}
	for _, th := range third.data.CustomThemes {
		if th.ID == "" || seen[th.ID] {
			t.Fatalf("自定义主题 ID 重复或为空: %+v", third.data.CustomThemes)
		}
		seen[th.ID] = true
	}

	// 打卡 / 提醒的序号也必须扫描所有已有 ID（含不按条数连续的历史 ID）。
	d := NewEmptyState()
	d.Checkins = append(d.Checkins, Checkin{ID: "c-7", ThemeID: "study", At: testNow(), Value: 10})
	d.Reminders = append(d.Reminders, Reminder{ID: "r-9", ThemeID: "study", Kind: ReminderDaily, Hour: 9, Minute: 0, Enabled: true})
	d.CustomThemes = append(d.CustomThemes, Theme{ID: "theme-4", Name: "练字", Desc: "练字", IconKey: "star", ColorKey: "pink", Unit: "页", Target: 20})
	app := newHabitAppWithData(d, "", testNow, nil)
	if app.seq != 9 {
		t.Fatalf("初始 seq = %d，期望扫描到最大尾号 9", app.seq)
	}
	if got := app.newID("c"); idSeqOf(got) != 10 || app.idInUse(got) {
		t.Fatalf("新打卡 ID = %q（seq 应已推进到 10）", got)
	}
	if got := app.newID("theme"); idSeqOf(got) != 11 {
		t.Fatalf("新主题 ID = %q，期望尾号 11", got)
	}
}

// TestHabitSystemReminderSyncCoalescesLatestRules 覆盖同步在途时丢更新的缺陷：
// 首轮同步被阻塞期间暂停提醒，解锁后必须用最新规则再同步一次。
func TestHabitSystemReminderSyncCoalescesLatestRules(t *testing.T) {
	d := NewEmptyState()
	if err := d.AddReminder(Reminder{ID: "r1", ThemeID: "study", Kind: ReminderDaily, Hour: 20, Minute: 0, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if err := d.AddReminder(Reminder{ID: "r2", ThemeID: "water", Kind: ReminderDaily, Hour: 9, Minute: 0, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	app, tt, _ := newHabitTestApp(t, false, &d)
	if err := tt.Click("主题"); err != nil {
		t.Fatalf("点击主题页签失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	hooks := &fakeSystemHooks{notif: permissionflow.Granted, exact: true}
	gate := make(chan struct{})
	hooks.setSyncGate(gate)
	app.sys = hooks.state()
	app.bootSystemReminders()
	app.bumpData()
	tt.Frame()
	tt.Frame()

	waitSystemUntil(t, app, tt, "首轮同步已发起并记录 2 条规则", func() bool {
		return hooks.ruleSets() == 1 && len(hooks.lastRules()) == 2
	})
	app.sys.mu.Lock()
	pending := app.sys.syncPending
	app.sys.mu.Unlock()
	if !pending {
		t.Fatal("首轮同步应处于在途状态（gate 未释放）")
	}

	// 在途期间暂停 water：界面与数据立即更新；系统规则此时仍是旧快照。
	scrollHabitTo(t, tt, "提醒开关：每天 09:00")
	info, ok := tt.AccessByRole(ui.RoleSwitch, "提醒开关：每天 09:00")
	if !ok || !info.Checked {
		t.Fatalf("water 提醒开关初始应为开启: ok=%v %+v", ok, info)
	}
	clickHabitAt(t, tt, info)
	settleHabit(tt)
	tt.Frame()
	if got := len(app.data.Reminders); got != 2 || app.data.Reminders[1].Enabled {
		t.Fatalf("暂停后数据不对: %+v", app.data.Reminders)
	}
	if got := hooks.ruleSets(); got != 1 {
		t.Fatalf("在途期间不应并发发起第二次同步，ruleSets=%d", got)
	}
	close(gate)
	hooks.setSyncGate(nil)

	waitSystemUntil(t, app, tt, "首轮完成后用最新规则重同步", func() bool {
		rules := hooks.lastRules()
		return hooks.ruleSets() == 2 && len(rules) == 1 && rules[0].ID == "r1" &&
			app.sys.note.Peek() == "已同步 1 条系统提醒"
	})
	if app.sys.syncDirty {
		t.Error("补跑完成后 syncDirty 应已清除")
	}
}

// TestHabitSystemReminderExactRevokedResync 覆盖精确闹钟从允许→拒绝时不重排的缺陷：
// Android 撤销精确权限会取消已排的精确闹钟，必须按新权限重新同步（退化为非精确）。
func TestHabitSystemReminderExactRevokedResync(t *testing.T) {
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
	hooks := &fakeSystemHooks{notif: permissionflow.Granted, exact: false}
	app.sys = hooks.state()
	app.bootSystemReminders()
	app.bumpData()
	tt.Frame()
	tt.Frame()

	waitSystemUntil(t, app, tt, "初始同步并探测到精确闹钟未开启", func() bool {
		return hooks.ruleSets() == 1 && app.sys.exactPerm.Peek() == "denied" &&
			app.sys.note.Peek() == "已同步 1 条系统提醒"
	})
	hooks.setExact(true)
	waitSystemUntil(t, app, tt, "允许精确闹钟后自动重同步", func() bool {
		return app.sys.exactPerm.Peek() == "allowed" && hooks.ruleSets() >= 2 &&
			app.sys.note.Peek() == "已同步 1 条系统提醒"
	})
	afterAllow := hooks.ruleSets()
	hooks.setExact(false)
	waitSystemUntil(t, app, tt, "撤销精确闹钟后重新按非精确重排", func() bool {
		return app.sys.exactPerm.Peek() == "denied" && hooks.ruleSets() > afterAllow &&
			app.sys.note.Peek() == "已同步 1 条系统提醒"
	})
}

// TestHabitThemeEditResyncsSystemRules 覆盖编辑自定义主题不重新同步的缺陷：
// 系统通知标题 / 正文缓存了主题名与目标，编辑保存后必须刷新系统规则。
func TestHabitThemeEditResyncsSystemRules(t *testing.T) {
	d := NewEmptyState()
	if err := d.AddCustomTheme(Theme{ID: "theme-1", Name: "Yoga", Desc: "Daily yoga", IconKey: "heart", ColorKey: "pink", Unit: "min", Target: 15}); err != nil {
		t.Fatal(err)
	}
	if err := d.AddReminder(Reminder{ID: "r1", ThemeID: "theme-1", Kind: ReminderDaily, Hour: 21, Minute: 30, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	app, tt, _ := newHabitTestApp(t, false, &d)
	if err := tt.Click("主题"); err != nil {
		t.Fatalf("点击主题页签失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	hooks := &fakeSystemHooks{notif: permissionflow.Granted, exact: true}
	app.sys = hooks.state()
	app.bootSystemReminders()
	app.bumpData()
	tt.Frame()
	tt.Frame()
	waitSystemUntil(t, app, tt, "初始同步保存 Yoga 文案", func() bool {
		rules := hooks.lastRules()
		return hooks.ruleSets() == 1 && len(rules) == 1 && rules[0].Title == "小步打卡 · Yoga" &&
			strings.Contains(rules[0].Body, "目标 15 min")
	})

	scrollHabitTo(t, tt, "编辑主题：Yoga")
	if err := tt.Click("编辑主题：Yoga"); err != nil {
		t.Fatalf("点击编辑主题失败: %v", err)
	}
	settleHabit(tt)
	if !app.themeOpen.Get() || app.thEditID != "theme-1" {
		t.Fatalf("编辑面板未打开或主题 ID 不对: open=%v id=%q", app.themeOpen.Get(), app.thEditID)
	}
	app.thName.Set("Yoga Pro")
	app.thTarget.Set(16)
	tt.Frame()
	if err := tt.Click("保存修改"); err != nil {
		t.Fatalf("点击保存修改失败: %v", err)
	}
	settleHabit(tt)
	tt.Frame()
	if got := app.data.CustomThemes[0]; got.Name != "Yoga Pro" || got.Target != 16 || got.ID != "theme-1" {
		t.Fatalf("编辑结果不对: %+v", got)
	}
	waitSystemUntil(t, app, tt, "编辑主题后重新同步系统通知文案", func() bool {
		rules := hooks.lastRules()
		return hooks.ruleSets() >= 2 && len(rules) == 1 &&
			rules[0].Title == "小步打卡 · Yoga Pro" && strings.Contains(rules[0].Body, "目标 16 min")
	})
}

// TestHabitTrendStateAfterThemeMutation 覆盖排序 / 删除 / 恢复演示 / 清空打卡后
// trendTheme 与 chartSel 未同步重置的缺陷。
func TestHabitTrendStateAfterThemeMutation(t *testing.T) {
	d := NewEmptyState()
	if err := d.AddCustomTheme(Theme{ID: "theme-1", Name: "练字", Desc: "每天练字 20 分钟", IconKey: "star", ColorKey: "pink", Unit: "页", Target: 20}); err != nil {
		t.Fatal(err)
	}
	if err := d.AddCustomTheme(Theme{ID: "theme-2", Name: "背单词", Desc: "背 20 个单词", IconKey: "book", ColorKey: "cyan", Unit: "个", Target: 20}); err != nil {
		t.Fatal(err)
	}
	if err := d.AddCheckin(Checkin{ID: "c1", ThemeID: "theme-2", At: testNow(), Value: 6}); err != nil {
		t.Fatal(err)
	}
	app, tt, _ := newHabitTestApp(t, false, &d)
	if err := tt.Click("趋势"); err != nil {
		t.Fatalf("点击趋势页签失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	// 8 个主题时最后一个横向页签可能不在可见区；直接选中自定义主题验证后续状态。
	app.trendTheme.Set(7)
	app.bumpData()
	tt.Frame()
	tt.Frame()
	if app.trendTheme.Peek() != 7 {
		t.Fatalf("初始应选中索引 7 的背单词，得到 %d", app.trendTheme.Peek())
	}
	if _, ok := tt.AccessByRole(ui.RoleImage, "背单词趋势图"); !ok {
		t.Fatal("背单词趋势图缺失")
	}
	app.chartSel.Set(0)
	tt.Frame()
	tt.Frame()

	// 把排在它前面的练字下移 → 背单词从索引 7 变为 6，选中项必须仍是背单词。
	if err := tt.Click("主题"); err != nil {
		t.Fatalf("点击主题页签失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	scrollHabitTo(t, tt, "下移主题：练字")
	if err := tt.Click("下移主题：练字"); err != nil {
		t.Fatalf("点击下移主题失败: %v", err)
	}
	settleHabit(tt)
	tt.Frame()
	tt.Frame()
	if app.trendTheme.Peek() != 6 {
		t.Fatalf("排序后 trendTheme = %d，期望仍指向背单词的新索引 6", app.trendTheme.Peek())
	}
	if app.chartSel.Peek() != -1 {
		t.Errorf("排序后应清除旧选点，得到 %d", app.chartSel.Peek())
	}
	if err := tt.Click("趋势"); err != nil {
		t.Fatalf("点击趋势页签失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !habitHasSubstring(tt, "背单词 · 最近 7 天") {
		t.Errorf("排序后趋势页标题应仍为背单词: %v", tt.Texts())
	}

	// 删除当前趋势主题：回退到第一个主题，并清除残留选点。
	app.chartSel.Set(0)
	tt.Frame()
	if err := tt.Click("主题"); err != nil {
		t.Fatalf("点击主题页签失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	scrollHabitTo(t, tt, "删除主题：背单词")
	if err := tt.Click("删除主题：背单词"); err != nil {
		t.Fatalf("点击删除主题失败: %v", err)
	}
	settleHabit(tt)
	if err := tt.Click("确认"); err != nil {
		t.Fatalf("点击删除确认失败: %v", err)
	}
	settleHabit(tt)
	tt.Frame()
	tt.Frame()
	if app.trendTheme.Peek() != 0 || app.chartSel.Peek() != -1 {
		t.Errorf("删除选中主题后状态不对: theme=%d sel=%d", app.trendTheme.Peek(), app.chartSel.Peek())
	}

	// 恢复演示数据 / 清空打卡：也要清掉旧选点。
	app.chartSel.Set(2)
	scrollHabitTo(t, tt, "恢复演示数据")
	if err := tt.Click("恢复演示数据"); err != nil {
		t.Fatalf("点击恢复演示数据失败: %v", err)
	}
	settleHabit(tt)
	if err := tt.Click("确认"); err != nil {
		t.Fatalf("确认恢复演示数据失败: %v", err)
	}
	settleHabit(tt)
	tt.Frame()
	tt.Frame()
	if app.trendTheme.Peek() != 0 || app.chartSel.Peek() != -1 {
		t.Errorf("恢复演示数据后应重置趋势状态: theme=%d sel=%d", app.trendTheme.Peek(), app.chartSel.Peek())
	}
	app.chartSel.Set(3)
	scrollHabitTo(t, tt, "清空打卡")
	if err := tt.Click("清空打卡"); err != nil {
		t.Fatalf("点击清空打卡失败: %v", err)
	}
	settleHabit(tt)
	if err := tt.Click("确认"); err != nil {
		t.Fatalf("确认清空打卡失败: %v", err)
	}
	settleHabit(tt)
	tt.Frame()
	tt.Frame()
	if app.chartSel.Peek() != -1 {
		t.Errorf("清空打卡后应清除选点，得到 %d", app.chartSel.Peek())
	}
}

// TestHabitPickThemeSheetRefreshesAfterThemeChanges 覆盖补记主题选择面板缺少
// dataRev 依赖：关闭后增删主题，再对同一天打开仍显示旧列表。
func TestHabitPickThemeSheetRefreshesAfterThemeChanges(t *testing.T) {
	app, tt, _ := newHabitTestApp(t, false, nil)
	if err := tt.Click("日历"); err != nil {
		t.Fatalf("点击日历页签失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	app.askPickThemeForDate(testNow())
	tt.Frame()
	tt.Frame()
	if !habitHasSubstring(tt, "补记打卡 · 12月20日 周日") {
		t.Fatalf("补记 ActionSheet 未打开: %v", tt.Texts())
	}
	if tt.HasText("练字") {
		t.Fatal("未创建主题时不应出现练字")
	}
	app.pickOpen.Set(false)
	tt.Frame()
	tt.Frame()

	if err := app.data.AddCustomTheme(Theme{ID: "theme-9", Name: "练字", Desc: "每天练字 20 分钟", IconKey: "star", ColorKey: "pink", Unit: "页", Target: 20}); err != nil {
		t.Fatal(err)
	}
	app.bumpData()
	tt.Frame()
	tt.Frame()
	// 同一日期再次打开：pickDate 值未变，必须仍能看到新增的主题。
	app.askPickThemeForDate(testNow())
	tt.Frame()
	tt.Frame()
	if !tt.HasText("练字") {
		t.Fatalf("新增主题后，同一天补记面板仍是旧列表: %v", tt.Texts())
	}
	app.pickOpen.Set(false)
	tt.Frame()
	tt.Frame()

	if !app.data.DeleteTheme("theme-9") {
		t.Fatal("删除练习主题失败")
	}
	app.bumpData()
	tt.Frame()
	tt.Frame()
	app.askPickThemeForDate(testNow())
	tt.Frame()
	tt.Frame()
	if tt.HasText("练字") {
		t.Fatalf("删除主题后，补记面板仍显示已删除主题: %v", tt.Texts())
	}
}

// TestHabitSystemReminderRequestFailureRestoresRetry 覆盖请求授权失败后 notifPerm
// 永久停在 pending、没有「允许通知」入口的缺陷。
func TestHabitSystemReminderRequestFailureRestoresRetry(t *testing.T) {
	d := NewEmptyState()
	app, tt, _ := newHabitTestApp(t, false, &d)
	if err := tt.Click("主题"); err != nil {
		t.Fatalf("点击主题页签失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	hooks := &fakeSystemHooks{notif: permissionflow.NotDetermined, exact: true, requestResult: permissionflow.Granted}
	app.sys = hooks.state()
	app.bootSystemReminders()
	app.bumpData()
	tt.Frame()
	tt.Frame()
	scrollHabitTop(t, tt)
	waitSystemUntil(t, app, tt, "初始同步并探测到未授权", func() bool {
		return hooks.ruleSets() == 1 && app.sys.notifPerm.Peek() == "notdetermined" && !app.sys.busy.Peek()
	})

	hooks.setRequestErr(errors.New("bridge down"))
	scrollHabitTop(t, tt)
	if err := tt.Click("允许通知"); err != nil {
		t.Fatalf("点击允许通知失败: %v", err)
	}
	tt.Frame()
	waitSystemUntil(t, app, tt, "请求失败后恢复按钮", func() bool {
		return !app.sys.busy.Peek() && app.sys.note.Peek() == "请求授权失败：bridge down"
	})
	tt.Frame()
	if got := app.sys.notifPerm.Peek(); got == "pending" {
		t.Fatal("请求失败后 notifPerm 仍停在 pending")
	}
	scrollHabitTop(t, tt)
	if _, ok := tt.AccessByRole(ui.RoleButton, "允许通知"); !ok {
		t.Fatalf("请求失败后应重新提供「允许通知」按钮: %v", tt.Texts())
	}

	hooks.setRequestErr(nil)
	scrollHabitTop(t, tt)
	if err := tt.Click("允许通知"); err != nil {
		t.Fatalf("重试点击允许通知失败: %v", err)
	}
	waitSystemUntil(t, app, tt, "重试后授权成功", func() bool {
		requests, _, _ := hooks.stats()
		return requests == 2 && app.sys.notifPerm.Peek() == "granted" && !app.sys.busy.Peek()
	})
}

// TestHabitSystemReminderProbeTimeoutRecovers 覆盖探测原生调用阻塞 / 超时后
// 状态能恢复、且阻塞期间只保留一个在途 worker，不再每次退避叠起新调用。
func TestHabitSystemReminderProbeTimeoutRecovers(t *testing.T) {
	d := NewEmptyState()
	app, tt, _ := newHabitTestApp(t, false, &d)
	if err := tt.Click("主题"); err != nil {
		t.Fatalf("点击主题页签失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	hooks := &fakeSystemHooks{notif: permissionflow.NotDetermined, exact: true}
	st := hooks.state()
	st.probeTimeout = 60 * time.Millisecond
	st.probeBackoff = 10 * time.Second
	block := make(chan struct{})
	var calls atomic.Int32
	st.permCheck = func(permissionflow.Permission) (permissionflow.Status, error) {
		calls.Add(1)
		<-block
		return permissionflow.Granted, nil
	}
	app.sys = st
	app.bootSystemReminders()
	app.bumpData()
	tt.Frame()
	tt.Frame()
	scrollHabitTop(t, tt)
	waitSystemUntil(t, app, tt, "阻塞探测超时并发布错误状态", func() bool {
		st.mu.Lock()
		defer st.mu.Unlock()
		// probeStuck 信号由 systemTimerTick 在读取 probeTimedOut 后发布，比
		// 定时器回调写入 probeNotifErr 晚一轮；只等字段会在信号发布前返回。
		return st.probePending && st.probeNotifErr == "权限检查超时" && st.probeStuck.Peek()
	})
	if !app.sys.probeStuck.Peek() {
		t.Fatal("超时后应进入 probeStuck 可见状态")
	}
	if !habitHasSubstring(tt, "权限检查超时：上一次系统权限查询仍未返回，暂时无法重新检查。") {
		t.Fatalf("超时状态未在权限卡显示: %v", tt.Texts())
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, "重新检查系统提醒权限"); !ok || !info.Disabled {
		t.Fatalf("阻塞期间重新检查应禁用: ok=%v info=%+v", ok, info)
	}
	app.recheckSystemPermissions()
	if calls.Load() != 1 {
		t.Fatalf("阻塞期间重新检查仍发起了原生探测: calls=%d", calls.Load())
	}
	if !strings.Contains(app.sys.note.Peek(), "权限检查仍在等待系统权限查询返回") {
		t.Fatalf("阻塞期间重新检查未给出可见说明: %q", app.sys.note.Peek())
	}
	// 即使绕过退避、仍在主题页触发 tick，也不能在旧原生调用未返回时再发起一个。
	st.mu.Lock()
	st.probeNext = time.Time{}
	st.probeBackoff = 0
	st.mu.Unlock()
	app.systemTimerTick()
	app.systemTimerTick()
	time.Sleep(30 * time.Millisecond)
	if got := calls.Load(); got != 1 {
		t.Fatalf("阻塞调用期间原生探测次数 = %d，期望始终为 1（不得叠起新 goroutine）", got)
	}
	// 切离主题页，等阻塞调用返回后不再自动开启下一轮探测，便于断言 worker 的回收。
	app.tab.Set(0)
	close(block)

	waitSystemUntil(t, app, tt, "阻塞调用返回后回收唯一 worker", func() bool {
		st.mu.Lock()
		pending, probeErr := st.probePending, st.probeNotifErr
		st.mu.Unlock()
		return !pending && probeErr == "" && !app.sys.probeStuck.Peek() && app.sys.notifPerm.Peek() == "granted" && calls.Load() == 1
	})
	// 手动「重新检查」在 worker 回收后应能立即发起下一次探测。
	app.recheckSystemPermissions()
	waitSystemUntil(t, app, tt, "重新检查发起下一轮探测", func() bool {
		st.mu.Lock()
		defer st.mu.Unlock()
		return calls.Load() == 2 && !st.probePending && st.probeNotifErr == ""
	})
}

// TestHabitMidnightRefresh 覆盖应用跨过午夜后今日日期不刷新的存量问题。
func TestHabitMidnightRefresh(t *testing.T) {
	app, tt, _ := newHabitTestApp(t, false, nil)
	nextDay := time.Date(2026, 12, 21, 9, 0, 0, 0, testLoc)
	app.nowFn = func() time.Time { return nextDay }
	app.CheckReminders(nextDay)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("12月21日 周一") {
		t.Fatalf("跨午夜后今日页日期未刷新: %v", tt.Texts())
	}
	if tt.HasText("12月20日 周日") {
		t.Errorf("跨午夜后仍残留旧日期 12月20日 周日")
	}
}
