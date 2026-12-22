package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
)

// HabitApp 是「小步打卡」的完整状态与视图入口。
//
// 视图结构（v2：视图 = 状态函数）：
//
//	root（主题重建）→ NavBar（页签联动）+ ScrollView（内容 Dynamic）
//	→ TabBar；对话框与两个底部编辑面板挂在 root 上，跨内容重建保持打开。
type HabitApp struct {
	data AppData
	path string
	loc  *time.Location

	nowFn   func() time.Time
	notify  func(title, body string)
	autoRem bool // 是否启用真实计时器（测试 / 截图渲染关闭，直接调用 CheckReminders）

	themeRev *ui.Signal[int] // 深浅主题变化 → 整棵 root 按新 Token 重建
	dataRev  *ui.Signal[int] // 数据 / 当前页内状态变化 → 只重建滚动内容
	tab      *ui.Signal[int] // 0 今日 · 1 日历 · 2 趋势 · 3 主题
	dark     *ui.Signal[bool]
	scroll   *ui.ScrollState

	calMonth *ui.Signal[time.Time]
	selDay   *ui.Signal[time.Time]

	trendTheme *ui.Signal[int]
	trendMode  *ui.Signal[int]
	chartSel   *ui.Signal[int]
	sys        *systemReminderState // 系统级后台提醒与权限状态

	// 打卡编辑面板
	ciOpen    *ui.Signal[bool]
	ciThemeID string
	ciEditID  string // 非空 = 正在编辑已有记录；空 = 新建打卡
	ciDate    *ui.Signal[time.Time]
	ciHour    *ui.Signal[float64]
	ciMinute  *ui.Signal[float64]
	ciValue   *ui.Signal[float64]
	ciNote    *ui.Signal[string]
	ciErr     *ui.Signal[string]
	ciAtLoc   *time.Location // 新记录用当前时区；编辑旧记录保留它原来的 UTC 偏移

	// 提醒编辑面板
	remOpen    *ui.Signal[bool]
	remThemeID string
	remEditID  string
	remKind    *ui.Signal[int] // 0 每天 · 1 每周 · 2 每月
	remHour    *ui.Signal[float64]
	remMinute  *ui.Signal[float64]
	remWeekday *ui.Signal[int]
	remDay     *ui.Signal[float64]
	remOn      *ui.Signal[bool]

	// 通用确认对话框
	confirmOpen   *ui.Signal[bool]
	confirmBody   *ui.Signal[string]
	confirmAction func()

	// 日历「补记」时选择主题的 ActionSheet
	pickOpen *ui.Signal[bool]
	pickDate *ui.Signal[time.Time]

	// 新建自定义主题面板
	themeOpen *ui.Signal[bool]
	thEditing *ui.Signal[bool]
	thEditID  string
	thName    *ui.Signal[string]
	thDesc    *ui.Signal[string]
	thUnit    *ui.Signal[string]
	thTarget  *ui.Signal[float64]
	thIcon    *ui.Signal[int]
	thColor   *ui.Signal[int]
	thErr     *ui.Signal[string]

	notice *ui.Signal[string]

	seq            int
	uiDay          string // 当前界面日期（跨午夜时触发内容重建）
	timerCancel    func()
	corruptBackup  string // 损坏状态文件的备份路径（若已成功备份）
	persistBlocked string // 原文件无法备份时禁止自动保存，避免覆盖仍可恢复的原内容
}

// NewHabitApp 从 path 加载状态；文件不存在时写入演示数据，解析失败时回退到
// 演示数据并在日志中说明。path 为空表示仅内存运行（不落盘）。
func NewHabitApp(path string, nowFn func() time.Time, notify func(title, body string)) *HabitApp {
	if nowFn == nil {
		nowFn = time.Now
	}
	now := nowFn()
	data := DemoState(now)
	appPath := path
	var startupNotice string
	var backupPath string
	var persistBlocked string
	if path != "" {
		loaded, found, err := loadStateAt(path, now)
		switch {
		case err != nil:
			log.Printf("读取状态失败，使用演示数据: %v", err)
			backup, backupErr := backupCorruptState(path, now)
			if backupErr != nil {
				// 不能覆盖无法解析的原文件：保留 path 但阻止所有写盘，让保存操作
				// 明确失败并回滚，而不是把 path="" 当成测试用的仅内存模式。
				persistBlocked = "无法备份损坏的状态文件，已停止自动保存以免覆盖原文件：" + backupErr.Error()
				startupNotice = fmt.Sprintf("读取状态文件失败，且无法备份原文件（%v）；本次使用演示数据且不会自动保存，以免覆盖原文件。原因：%v", backupErr, err)
				log.Printf("备份损坏状态文件失败，本次不写入状态: %v", backupErr)
			} else {
				backupPath = backup
				startupNotice = fmt.Sprintf("读取状态文件失败，已将原文件备份为 %s，并使用演示数据。原因：%v", filepath.Base(backup), err)
				if saveErr := SaveState(path, data); saveErr != nil {
					log.Printf("初始化状态文件失败: %v", saveErr)
					startupNotice += " 初始化新状态文件失败：" + saveErr.Error()
				}
			}
		case found:
			data = loaded
		default:
			if saveErr := SaveState(path, data); saveErr != nil {
				log.Printf("写入演示数据失败: %v", saveErr)
				startupNotice = "无法写入状态文件，本次更改可能不会保存：" + saveErr.Error()
			}
		}
	}
	a := newHabitAppWithData(data, appPath, nowFn, notify)
	a.corruptBackup = backupPath
	a.persistBlocked = persistBlocked
	if startupNotice != "" {
		a.notice.Set(startupNotice)
	}
	return a
}

// backupCorruptState 把无法解析的状态文件复制为同目录的 .corrupt-<时间> 备份，
// 原路径保留到调用方用 SaveState 的原子替换覆盖，避免 rename 后崩溃留下无文件窗口。
// 返回备份路径；失败时调用方不得覆盖原路径。
func backupCorruptState(path string, now time.Time) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	base := path + ".corrupt-" + now.Format("20060102-150405")
	for i := 0; i < 100; i++ {
		candidate := base
		if i > 0 {
			candidate = fmt.Sprintf("%s-%d", base, i)
		}
		if _, err := os.Lstat(candidate); err == nil {
			continue
		} else if !os.IsNotExist(err) {
			return "", err
		}
		f, err := os.OpenFile(candidate, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			if os.IsExist(err) {
				continue
			}
			return "", err
		}
		_, writeErr := f.Write(raw)
		closeErr := f.Close()
		if writeErr != nil {
			_ = os.Remove(candidate)
			return "", writeErr
		}
		if closeErr != nil {
			_ = os.Remove(candidate)
			return "", closeErr
		}
		return candidate, nil
	}
	return "", fmt.Errorf("损坏状态备份路径已被占用")
}

// newHabitAppWithData 用给定状态构造应用（测试与截图使用）。
func newHabitAppWithData(data AppData, path string, nowFn func() time.Time, notify func(title, body string)) *HabitApp {
	if nowFn == nil {
		nowFn = time.Now
	}
	if data.LastFired == nil {
		data.LastFired = map[string]string{}
	}
	for i := range data.Checkins {
		if data.Checkins[i].Date == "" && !data.Checkins[i].At.IsZero() {
			data.Checkins[i].Date = dayKey(data.Checkins[i].At)
		}
	}
	now := nowFn()
	a := &HabitApp{
		data:     data,
		path:     path,
		loc:      now.Location(),
		nowFn:    nowFn,
		notify:   notify,
		autoRem:  true,
		sys:      newSystemReminderState(),
		seq:      maxIDSeq(&data),
		uiDay:    now.Format("2006-01-02"),
		tab:      ui.NewSignal(0),
		dark:     ui.NewSignal(data.Dark),
		themeRev: ui.NewSignal(0),
		dataRev:  ui.NewSignal(0),
		scroll:   ui.NewScrollState(),
		calMonth: ui.NewSignal(monthStart(now)),
		selDay:   ui.NewSignal(dayStart(now)),
	}
	a.trendTheme = ui.NewSignal(0)
	a.trendMode = ui.NewSignal(0)
	a.chartSel = ui.NewSignal(-1)
	a.ciOpen = ui.NewSignal(false)
	a.ciDate = ui.NewSignal(dayStart(now))
	a.ciHour = ui.NewSignal(float64(now.Hour()))
	a.ciMinute = ui.NewSignal(float64(now.Minute()))
	a.ciValue = ui.NewSignal(float64(0))
	a.ciNote = ui.NewSignal("")
	a.ciErr = ui.NewSignal("")
	a.remOpen = ui.NewSignal(false)
	a.remKind = ui.NewSignal(0)
	a.remHour = ui.NewSignal(float64(8))
	a.remMinute = ui.NewSignal(float64(0))
	a.remWeekday = ui.NewSignal(0)
	a.remDay = ui.NewSignal(float64(1))
	a.remOn = ui.NewSignal(true)
	a.confirmOpen = ui.NewSignal(false)
	a.confirmBody = ui.NewSignal("")
	a.pickOpen = ui.NewSignal(false)
	a.pickDate = ui.NewSignal(dayStart(now))
	a.themeOpen = ui.NewSignal(false)
	a.thEditing = ui.NewSignal(false)
	a.thName = ui.NewSignal("")
	a.thDesc = ui.NewSignal("")
	a.thUnit = ui.NewSignal("")
	a.thTarget = ui.NewSignal(float64(20))
	a.thIcon = ui.NewSignal(0)
	a.thColor = ui.NewSignal(0)
	a.thErr = ui.NewSignal("")
	a.notice = ui.NewSignal("")
	return a
}

func (a *HabitApp) now() time.Time { return a.nowFn() }

func (a *HabitApp) token() *antmobile.MobileToken { return appToken(a.dark.Peek()) }

func (a *HabitApp) bumpData() {
	a.dataRev.Update(func(n int) int { return n + 1 })
}

func (a *HabitApp) bumpTheme() {
	a.themeRev.Update(func(n int) int { return n + 1 })
}

func (a *HabitApp) persist() error {
	if a.path == "" {
		return nil
	}
	if a.persistBlocked != "" {
		log.Printf("保存打卡数据失败: %s", a.persistBlocked)
		return errors.New(a.persistBlocked)
	}
	if err := SaveState(a.path, a.data); err != nil {
		log.Printf("保存打卡数据失败: %v", err)
		return err
	}
	return nil
}

// commit 保存并通知内容区重建。
func (a *HabitApp) commit() error {
	if err := a.persist(); err != nil {
		return err
	}
	a.bumpData()
	return nil
}

func (a *HabitApp) newID(prefix string) string {
	for {
		a.seq++
		id := fmt.Sprintf("%s-%d", prefix, a.seq)
		if !a.idInUse(id) {
			return id
		}
	}
}

// idInUse 报告 ID 是否已出现在任一实体集合中（含不遵循 seq 规则的导入 / 旧数据）。
func (a *HabitApp) idInUse(id string) bool {
	for _, c := range a.data.Checkins {
		if c.ID == id {
			return true
		}
	}
	for _, r := range a.data.Reminders {
		if r.ID == id {
			return true
		}
	}
	for _, th := range a.data.CustomThemes {
		if th.ID == id {
			return true
		}
	}
	return false
}

func (a *HabitApp) applyTheme() {
	if a.dark.Peek() {
		antmobile.Apply(antmobile.Dark())
	} else {
		antmobile.Apply(antmobile.Light())
	}
}

// View 是 MyGo 窗口内容入口。
func (a *HabitApp) View() {
	a.applyTheme()
	ui.Watch(a.dark.Get, func(dark bool, _ bool) {
		if dark == a.data.Dark {
			// 含回滚 a.dark 触发的回调或初始回调：只同步主题，不再写盘，避免失败循环。
			a.applyTheme()
			return
		}
		prev := a.data.Dark
		a.data.Dark = dark
		a.applyTheme()
		if err := a.persist(); err != nil {
			a.data.Dark = prev
			a.applyTheme()
			a.notice.Set("保存深浅主题失败，已恢复原设置：" + err.Error())
			a.dark.Set(prev)
			a.bumpTheme()
			return
		}
		a.bumpTheme()
	})
	ui.DynamicOn(a.themeRev.Get, func(int) {
		a.root()
	})
	if a.autoRem {
		a.armReminders(ui.Current())
		a.bootSystemReminders()
	}
}

// armReminders 在应用运行期间每 2 秒检查一次到点提醒（窗口关闭时清理）。
func (a *HabitApp) armReminders(c *ui.Context) {
	var tick func()
	tick = func() {
		a.CheckReminders(a.now())
		a.systemTimerTick()
		a.timerCancel = c.After(2*time.Second, tick)
	}
	a.timerCancel = c.After(1*time.Second, tick)
	ui.OnCleanup(func() {
		if a.timerCancel != nil {
			a.timerCancel()
			a.timerCancel = nil
		}
	})
}

// tabTitles 底部页签对应的顶部标题。
func (a *HabitApp) navTitle() string {
	titles := []string{"小步打卡", "打卡日历", "趋势", "主题与提醒"}
	return titles[clampInt(a.tab.Get(), 0, len(titles)-1)]
}

func (a *HabitApp) tabItems() []antmobile.TabBarItem {
	defs := []struct {
		title string
		icon  string
	}{
		{"今日", antmobile.IconCheckCircleOutline},
		{"日历", antmobile.IconCalendarOutline},
		{"趋势", antmobile.IconHistogramOutline},
		{"主题", antmobile.IconAppstoreOutline},
	}
	items := make([]antmobile.TabBarItem, len(defs))
	for i, d := range defs {
		svg := d.icon
		items[i] = antmobile.TabBarItem{
			Title: d.title,
			Icon:  func() { antmobile.Icon(svg, antmobile.IconSizeDIP(22)) },
		}
	}
	return items
}

func (a *HabitApp) onTabChange(i int) {
	a.scroll.ScrollTo(0, 0)
}

// root 构建手机形态根布局（在主题上下文中调用一次；深色切换时重建）。
func (a *HabitApp) root() {
	tok := a.token()
	root := ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Background(tok.Box),
	)
	root.Children(func() {
		ui.Dynamic(func() { a.navBar() })

		scroll := ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Grow(1))
		scroll.TrackScroll(a.scroll)
		scroll.Children(func() {
			ui.Dynamic(func() {
				switch a.tab.Get() {
				case 1:
					a.calendarPage(tok)
				case 2:
					a.trendPage(tok)
				case 3:
					a.themesPage(tok)
				default:
					a.todayPage(tok)
				}
			})
		})

		antmobile.TabBar(a.tab, a.tabItems(),
			antmobile.TabBarOnChange(a.onTabChange),
			antmobile.TabBarSafeAreaBottom(true),
		)

		a.confirmDialog(tok)
		a.checkinSheet(tok)
		a.reminderSheet(tok)
		a.themeSheet(tok)
		a.pickThemeSheet()
	})
}

func (a *HabitApp) navBar() {
	antmobile.NavBar(a.navTitle(),
		antmobile.NavBarSafeAreaTop(true),
		antmobile.NavBarRight(func() {
			label := "暗"
			if a.dark.Get() {
				label = "亮"
			}
			toggle := antmobile.Button(label, antmobile.ButtonFill(antmobile.FillNone), antmobile.ButtonAriaLabel("切换深浅主题"), antmobile.ButtonOnClick(func() { a.dark.Set(!a.dark.Peek()) }))
			// NavBar 动作区沿用 44px 高触控目标（antd-mobile Button middle 约 38px）。
			toggle.Style(s.Height(44))
		}),
	)
}

// ---------- 打卡面板 ----------

// OpenCheckin 打开某个主题的打卡面板。date 为零值时用今天；从日历补记时传
// 所选日期。默认数值取该主题最近一次记录（没有则取目标值）。
func (a *HabitApp) OpenCheckin(themeID string, date time.Time) {
	th, ok := a.data.Theme(themeID)
	if !ok {
		return
	}
	now := a.now()
	if date.IsZero() {
		date = dayStart(now)
	}
	date = dayStart(date.In(a.loc))
	a.ciEditID = ""
	a.ciThemeID = themeID
	a.ciAtLoc = a.loc
	a.ciDate.Set(date)
	if sameDay(date, now) {
		a.ciHour.Set(float64(now.Hour()))
		a.ciMinute.Set(float64(now.Minute()))
	} else {
		a.ciHour.Set(9)
		a.ciMinute.Set(0)
	}
	a.ciValue.Set(a.lastValue(themeID, th.Target))
	a.ciNote.Set("")
	a.ciErr.Set("")
	a.ciOpen.Set(true)
}

// OpenEditCheckin 打开已有记录的编辑面板（主题固定，可改日期 / 时分 / 数值 / 备注）。
func (a *HabitApp) OpenEditCheckin(ci Checkin) {
	if _, ok := a.data.Theme(ci.ThemeID); !ok {
		return
	}
	date, err := time.ParseInLocation("2006-01-02", checkinDayKey(ci), a.loc)
	if err != nil {
		date = dayStart(ci.At.In(a.loc))
	}
	a.ciEditID = ci.ID
	a.ciThemeID = ci.ThemeID
	a.ciAtLoc = ci.At.Location()
	a.ciDate.Set(date)
	// 编辑时保持记录创建时区的钟点，不随当前设备时区重新换算。
	a.ciHour.Set(float64(ci.At.Hour()))
	a.ciMinute.Set(float64(ci.At.Minute()))
	a.ciValue.Set(ci.Value)
	a.ciNote.Set(ci.Note)
	a.ciErr.Set("")
	a.ciOpen.Set(true)
}

// lastValue 返回主题最近一次打卡的数值；没有记录时用 fallback。
func (a *HabitApp) lastValue(themeID string, fallback float64) float64 {
	var last time.Time
	val := fallback
	for _, c := range a.data.Checkins {
		if c.ThemeID == themeID && c.At.After(last) {
			last = c.At
			val = c.Value
		}
	}
	return val
}

// CloseCheckin 关闭打卡面板并清理错误提示。
func (a *HabitApp) CloseCheckin() {
	a.ciOpen.Set(false)
	a.ciEditID = ""
	a.ciAtLoc = nil
	a.ciErr.Set("")
}

// shiftCheckinDate 把打卡面板里的日期前 / 后移动一天；不允许移到今天之后。
func (a *HabitApp) shiftCheckinDate(delta int) {
	cur := dayStart(a.ciDate.Peek())
	next := cur.AddDate(0, 0, delta)
	today := dayStart(a.now().In(a.loc))
	if delta > 0 && next.After(today) {
		return
	}
	a.ciDate.Set(next)
	a.ciErr.Set("")
}

// canShiftCheckinForward 当前所选打卡日期是否还能往后移一天（不能超过今天）。
func (a *HabitApp) canShiftCheckinForward() bool {
	cur := dayStart(a.ciDate.Peek())
	return cur.Before(dayStart(a.now().In(a.loc)))
}

// useTodayForCheckin 把面板日期改为当前时区的今天，新时间使用当前时区。
func (a *HabitApp) useTodayForCheckin() {
	a.ciAtLoc = a.loc
	a.ciDate.Set(dayStart(a.now().In(a.loc)))
	a.ciErr.Set("")
}

// checkinAt 用面板里的日期与时分构造记录时间；第二个返回值报告本地墙上时间
// 是否存在（夏令时春跳的不存在时刻会被 time.Date 规范化成别的钟点，不能静默保存）。
func (a *HabitApp) checkinAt() (time.Time, bool) {
	date := a.ciDate.Peek()
	h := int(clampFloat(a.ciHour.Peek(), 0, 23))
	m := int(clampFloat(a.ciMinute.Peek(), 0, 59))
	loc := a.ciAtLoc
	if loc == nil {
		loc = a.loc
	}
	at := time.Date(date.Year(), date.Month(), date.Day(), h, m, 0, 0, loc)
	wallOK := at.Year() == date.Year() && at.Month() == date.Month() && at.Day() == date.Day() &&
		at.Hour() == h && at.Minute() == m
	return at, wallOK
}

// SaveCheckin 校验并写入打卡；失败时保持面板打开并显示错误文案。
func (a *HabitApp) SaveCheckin() {
	if _, ok := a.data.Theme(a.ciThemeID); !ok {
		a.CloseCheckin()
		return
	}
	at, wallOK := a.checkinAt()
	if !wallOK {
		a.ciErr.Set("这个时间在本地时区不存在（可能处于夏令时切换），请调整打卡时间")
		return
	}
	if at.After(a.now()) {
		a.ciErr.Set("打卡时间不能晚于当前时间")
		return
	}
	ci := Checkin{
		ThemeID: a.ciThemeID,
		Date:    dayKey(at),
		At:      at,
		Value:   a.ciValue.Peek(),
		Note:    a.ciNote.Peek(),
	}
	if a.ciEditID != "" {
		prev := cloneAppData(a.data)
		ci.ID = a.ciEditID
		updated, err := a.data.UpdateCheckin(ci)
		if err != nil {
			if errors.Is(err, errBadValue) {
				a.ciErr.Set("数值需大于 0 且不超过 9999")
			} else {
				a.ciErr.Set(err.Error())
			}
			return
		}
		if !updated {
			a.ciErr.Set("这条打卡记录已不存在，可能已被删除")
			return
		}
		if err := a.commit(); err != nil {
			a.data = prev
			a.bumpData()
			a.ciErr.Set("保存失败，请重试：" + err.Error())
			return
		}
		a.ciEditID = ""
		a.ciErr.Set("")
		a.ciOpen.Set(false)
		antmobile.Toast("打卡已更新")
		return
	}
	prev := cloneAppData(a.data)
	ci.ID = a.newID("c")
	if err := a.data.AddCheckin(ci); err != nil {
		if errors.Is(err, errBadValue) {
			a.ciErr.Set("数值需大于 0 且不超过 9999")
		} else {
			a.ciErr.Set(err.Error())
		}
		return
	}
	if err := a.commit(); err != nil {
		a.data = prev
		a.bumpData()
		a.ciErr.Set("保存失败，请重试：" + err.Error())
		return
	}
	a.ciErr.Set("")
	a.ciOpen.Set(false)
	antmobile.Toast("打卡成功")
}

// ---------- 提醒 ----------

func reminderKindIndex(kind string) int {
	switch kind {
	case ReminderWeekly:
		return 1
	case ReminderMonthly:
		return 2
	default:
		return 0
	}
}

func reminderKindAt(i int) string {
	switch clampInt(i, 0, 2) {
	case 1:
		return ReminderWeekly
	case 2:
		return ReminderMonthly
	default:
		return ReminderDaily
	}
}

// reminders 当前编辑器里的提醒规则（发送测试 / 保存时使用）。
func (a *HabitApp) editorReminder() Reminder {
	r := Reminder{
		ID:      a.remEditID,
		ThemeID: a.remThemeID,
		Kind:    reminderKindAt(a.remKind.Get()),
		Hour:    int(clampFloat(a.remHour.Get(), 0, 23)),
		Minute:  int(clampFloat(a.remMinute.Get(), 0, 59)),
		Enabled: a.remOn.Get(),
	}
	if r.Kind == ReminderWeekly {
		r.Weekday = clampInt(a.remWeekday.Get(), 0, 6)
	}
	if r.Kind == ReminderMonthly {
		r.Day = clampInt(int(a.remDay.Get()), 1, 31)
	}
	return r
}

// OpenNewReminder 打开「添加提醒」面板：默认下一个整点、每天、开启。
func (a *HabitApp) OpenNewReminder(themeID string) {
	if _, ok := a.data.Theme(themeID); !ok {
		return
	}
	now := a.now()
	a.remThemeID = themeID
	a.remEditID = ""
	a.remKind.Set(0)
	a.remHour.Set(float64((now.Hour() + 1) % 24))
	a.remMinute.Set(0)
	a.remWeekday.Set(weekdayIndex(now.Weekday()))
	a.remDay.Set(float64(now.Day()))
	a.remOn.Set(true)
	a.remOpen.Set(true)
}

// OpenEditReminder 打开编辑提醒面板。
func (a *HabitApp) OpenEditReminder(r Reminder) {
	now := a.now()
	a.remThemeID = r.ThemeID
	a.remEditID = r.ID
	a.remKind.Set(reminderKindIndex(r.Kind))
	a.remHour.Set(float64(clampInt(r.Hour, 0, 23)))
	a.remMinute.Set(float64(clampInt(r.Minute, 0, 59)))
	wd := r.Weekday
	if r.Kind != ReminderWeekly {
		wd = weekdayIndex(now.Weekday())
	}
	a.remWeekday.Set(clampInt(wd, 0, 6))
	day := r.Day
	if r.Kind != ReminderMonthly {
		day = now.Day()
	}
	a.remDay.Set(float64(clampInt(day, 1, 31)))
	a.remOn.Set(r.Enabled)
	a.remOpen.Set(true)
}

func (a *HabitApp) CloseReminder() {
	a.remOpen.Set(false)
}

// SaveReminder 新增或更新当前编辑器里的提醒。
func (a *HabitApp) SaveReminder() {
	r := a.editorReminder()
	prev := cloneAppData(a.data)
	if r.ID == "" {
		r.ID = a.newID("r")
		if err := a.data.AddReminder(r); err != nil {
			antmobile.Toast("保存失败：" + err.Error())
			return
		}
	} else if !a.data.UpdateReminder(r) {
		antmobile.Toast("提醒已不存在，请重新打开")
		a.remOpen.Set(false)
		a.bumpData()
		return
	}
	if err := a.commit(); err != nil {
		a.data = prev
		a.bumpData()
		antmobile.Toast("保存失败：" + err.Error())
		return
	}
	a.remOpen.Set(false)
	a.systemScheduleSync()
	antmobile.Toast("提醒已保存")
}

// ToggleReminder 开启 / 暂停提醒（Switch 回调）。
func (a *HabitApp) ToggleReminder(id string, on bool) {
	prev := cloneAppData(a.data)
	if a.data.SetReminderEnabled(id, on) {
		if err := a.commit(); err != nil {
			a.data = prev
			a.bumpData()
			antmobile.Toast("保存失败：" + err.Error())
			return
		}
		a.systemScheduleSync()
		if on {
			antmobile.Toast("已开启提醒")
		} else {
			antmobile.Toast("已暂停提醒")
		}
	}
}

// askDeleteReminder 弹出删除提醒的确认框。
func (a *HabitApp) askDeleteReminder(r Reminder) {
	a.confirmBody.Set(fmt.Sprintf("确定删除提醒「%s」吗？", ReminderSummary(r)))
	id := r.ID
	a.confirmAction = func() {
		prev := cloneAppData(a.data)
		if a.data.DeleteReminder(id) {
			if err := a.commit(); err != nil {
				a.data = prev
				a.bumpData()
				antmobile.Toast("删除失败：" + err.Error())
				return
			}
			a.systemScheduleSync()
			antmobile.Toast("已删除提醒")
		}
	}
	a.confirmOpen.Set(true)
}

// TestReminder 立即发送一条测试提醒（系统通知 + 应用内提示条）。
func (a *HabitApp) TestReminder(r Reminder) {
	th, ok := a.data.Theme(r.ThemeID)
	if !ok {
		return
	}
	title := "小步打卡 · 测试提醒"
	body := fmt.Sprintf("「%s」%s：今天的 %s 目标 %s %s，别忘了记录。",
		th.Name, ReminderSummary(r), th.Name, formatValue(th.Target), th.Unit)
	if a.notify != nil {
		a.notify(title, body)
	}
	a.notice.Set("测试提醒：" + body)
	a.bumpData()
	antmobile.Toast("已发送测试提醒")
}

// CheckReminders 检查并触发当前分钟到点的提醒；返回本轮触发的规则。
// 应用运行期由 armReminders 定时调用；测试可直接传入 now 验证。
func (a *HabitApp) CheckReminders(now time.Time) []Reminder {
	// 应用整夜打开时，跨过午夜要让今日 / 日历 / 下次提醒的日期文案自动重建。
	if dk := now.Format("2006-01-02"); a.uiDay != "" && a.uiDay != dk {
		a.uiDay = dk
		a.bumpData()
	}
	fired := a.data.DueReminders(now)
	if len(fired) == 0 {
		return nil
	}
	var parts []string
	for _, r := range fired {
		title, body := a.data.ReminderNotification(r)
		// 手机上系统已按同一规则在后台发通知；前台只更新应用内提示条，
		// 避免同一分钟收到两条系统通知。桌面 / 不支持插件的平台仍走系统通知。
		if a.notify != nil && (a.sys == nil || !a.sys.supported) {
			a.notify(title, body)
		}
		if th, ok := a.data.Theme(r.ThemeID); ok {
			parts = append(parts, fmt.Sprintf("%s %s", th.Name, ReminderSummary(r)))
		}
	}
	noticeText := "到点提醒：" + strings.Join(parts, "、") + "。现在就去打卡吧！"
	a.notice.Set(noticeText)
	if err := a.commit(); err != nil {
		// 策略：保留内存中的 LastFired，不回滚。否则每 2 秒的 tick 会在同一分钟
		// 反复触发同一提醒；这里明确提示去重状态未落盘，后续任一成功写入会把它
		// 一并持久化（退出前仍未成功则重启后可能再次提醒，属于存储故障下的降级）。
		a.notice.Set("保存提醒触发状态失败：" + err.Error() + "。" + noticeText)
	}
	return fired
}

// ---------- 删除与数据管理 ----------

// askDeleteCheckin 弹出删除打卡记录的确认框。
func (a *HabitApp) askDeleteCheckin(ci Checkin) {
	th, ok := a.data.Theme(ci.ThemeID)
	if !ok {
		return
	}
	a.confirmBody.Set(fmt.Sprintf("确定删除这条「%s」打卡（%s %s）吗？删除后不可恢复。",
		th.Name, formatValue(ci.Value), th.Unit))
	id := ci.ID
	a.confirmAction = func() {
		prev := cloneAppData(a.data)
		if a.data.DeleteCheckin(id) {
			if err := a.commit(); err != nil {
				a.data = prev
				a.bumpData()
				antmobile.Toast("删除失败：" + err.Error())
				return
			}
			antmobile.Toast("已删除打卡")
		}
	}
	a.confirmOpen.Set(true)
}

// askClearCheckins 清空全部打卡记录（保留提醒与主题）。
func (a *HabitApp) askClearCheckins() {
	a.confirmBody.Set("确定清空全部打卡记录吗？提醒设置会保留，记录清空后不可恢复。")
	a.confirmAction = func() {
		prev := cloneAppData(a.data)
		a.data.Checkins = nil
		if err := a.commit(); err != nil {
			a.data = prev
			a.bumpData()
			antmobile.Toast("清空失败：" + err.Error())
			return
		}
		a.chartSel.Set(-1)
		antmobile.Toast("已清空打卡记录")
	}
	a.confirmOpen.Set(true)
}

// askResetDemo 恢复演示数据（保留当前深浅主题）。
func (a *HabitApp) askResetDemo() {
	a.confirmBody.Set("确定恢复演示数据吗？当前的打卡记录、自定义主题与提醒设置会被演示内容覆盖。")
	a.confirmAction = func() {
		prev := cloneAppData(a.data)
		prevSeq := a.seq
		dark := a.data.Dark
		a.data = DemoState(a.now())
		a.data.Dark = dark
		a.data.LastFired = map[string]string{}
		a.seq = maxIDSeq(&a.data)
		if err := a.commit(); err != nil {
			a.data = prev
			a.seq = prevSeq
			a.bumpData()
			antmobile.Toast("恢复失败：" + err.Error())
			return
		}
		a.trendTheme.Set(0)
		a.chartSel.Set(-1)
		a.systemScheduleSync()
		antmobile.Toast("已恢复演示数据")
	}
	a.confirmOpen.Set(true)
}

// ---------- 自定义主题 ----------

// OpenNewTheme 打开新建主题面板并重置表单。
func (a *HabitApp) OpenNewTheme() {
	a.thEditID = ""
	a.thEditing.Set(false)
	a.thName.Set("")
	a.thDesc.Set("")
	a.thUnit.Set("")
	a.thTarget.Set(20)
	a.thIcon.Set(0)
	a.thColor.Set(0)
	a.thErr.Set("")
	a.themeOpen.Set(true)
}

// OpenEditTheme 打开编辑面板并带入自定义主题的当前值（内置主题不可编辑）。
func (a *HabitApp) OpenEditTheme(th Theme) {
	if _, builtin := builtinTheme(th.ID); builtin {
		return
	}
	if _, ok := a.data.Theme(th.ID); !ok {
		return
	}
	a.thEditID = th.ID
	a.thEditing.Set(true)
	a.thName.Set(th.Name)
	a.thDesc.Set(th.Desc)
	a.thUnit.Set(th.Unit)
	a.thTarget.Set(th.Target)
	iconIdx := 0
	for i, c := range themeIconChoices {
		if c.Key == th.IconKey {
			iconIdx = i
			break
		}
	}
	colorIdx := 0
	for i, c := range themeColorChoices {
		if c.Key == th.ColorKey {
			colorIdx = i
			break
		}
	}
	a.thIcon.Set(iconIdx)
	a.thColor.Set(colorIdx)
	a.thErr.Set("")
	a.themeOpen.Set(true)
}

func (a *HabitApp) CloseTheme() {
	a.themeOpen.Set(false)
	a.thEditID = ""
	a.thEditing.Set(false)
	a.thErr.Set("")
}

// SaveNewTheme 校验并创建自定义主题（图标 / 颜色取当前选择，名称 / 单位 / 目标
// 由编辑器信号给出）。
func (a *HabitApp) SaveNewTheme() {
	icons := themeIconChoices
	colors := themeColorChoices
	icon := icons[clampInt(a.thIcon.Peek(), 0, len(icons)-1)]
	color := colors[clampInt(a.thColor.Peek(), 0, len(colors)-1)]
	th := Theme{
		Name:     strings.TrimSpace(a.thName.Peek()),
		Desc:     strings.TrimSpace(a.thDesc.Peek()),
		IconKey:  icon.Key,
		ColorKey: color.Key,
		Unit:     strings.TrimSpace(a.thUnit.Peek()),
		Target:   a.thTarget.Peek(),
	}
	// 描述留空时给一个不抢眼的默认说明；校验仍用去空白后的名称 / 单位。
	if th.Desc == "" {
		th.Desc = "每天进步一点点"
	}
	if a.thEditID != "" {
		prev := cloneAppData(a.data)
		if err := a.data.UpdateCustomTheme(a.thEditID, th); err != nil {
			a.thErr.Set(err.Error())
			return
		}
		if err := a.commit(); err != nil {
			a.data = prev
			a.bumpData()
			a.thErr.Set("保存失败，请重试：" + err.Error())
			return
		}
		a.thEditID = ""
		a.thEditing.Set(false)
		a.themeOpen.Set(false)
		a.thErr.Set("")
		// 系统通知标题 / 正文包含主题名、目标与单位，编辑后必须重新同步，
		// 否则已排好的 Android / iOS 提醒仍展示旧文案。
		a.systemScheduleSync()
		antmobile.Toast("主题已更新")
		return
	}
	prev := cloneAppData(a.data)
	th.ID = a.newID("theme")
	if err := a.data.AddCustomTheme(th); err != nil {
		a.thErr.Set(err.Error())
		return
	}
	if err := a.commit(); err != nil {
		a.data = prev
		a.bumpData()
		a.thErr.Set("保存失败，请重试：" + err.Error())
		return
	}
	a.themeOpen.Set(false)
	a.thEditing.Set(false)
	a.thErr.Set("")
	antmobile.Toast("主题已创建")
}

// MoveCustomTheme 上移 / 下移一个自定义主题（delta=-1 / +1）并落盘。
func (a *HabitApp) MoveCustomTheme(id string, delta int) {
	// 记住趋势页当前选中的主题；交换后按 ID 找回新索引，避免索引 6 静默变成
	// 相邻主题。选点索引依附旧序列，主题位置变化后一并清除。
	prev := cloneAppData(a.data)
	oldTrend := a.trendTheme.Peek()
	oldChart := a.chartSel.Peek()
	themesBefore := a.data.Themes()
	beforeIdx := clampInt(a.trendTheme.Peek(), 0, len(themesBefore)-1)
	selectedID := themesBefore[beforeIdx].ID
	if !a.data.MoveCustomTheme(id, delta) {
		return
	}
	themesAfter := a.data.Themes()
	afterIdx := 0
	for i, th := range themesAfter {
		if th.ID == selectedID {
			afterIdx = i
			break
		}
	}
	if afterIdx != beforeIdx {
		a.trendTheme.Set(afterIdx)
		a.chartSel.Set(-1)
	}
	if err := a.commit(); err != nil {
		a.data = prev
		a.trendTheme.Set(oldTrend)
		a.chartSel.Set(oldChart)
		a.bumpData()
		antmobile.Toast("保存失败：" + err.Error())
		return
	}
	if delta < 0 {
		antmobile.Toast("已上移主题")
	} else {
		antmobile.Toast("已下移主题")
	}
}

// askDeleteTheme 弹出删除自定义主题的确认框（说明级联删除的记录 / 提醒数量）。
func (a *HabitApp) askDeleteTheme(th Theme) {
	if _, builtin := builtinTheme(th.ID); builtin {
		return
	}
	var nci, nrem int
	for _, c := range a.data.Checkins {
		if c.ThemeID == th.ID {
			nci++
		}
	}
	for _, r := range a.data.Reminders {
		if r.ThemeID == th.ID {
			nrem++
		}
	}
	a.confirmBody.Set(fmt.Sprintf("确定删除自定义主题「%s」吗？它的 %d 条打卡记录和 %d 条提醒也会一并删除，且不可恢复。",
		th.Name, nci, nrem))
	id := th.ID
	// 记录删除前的趋势选中项，删除后保持指向同一个主题（若被删则回到第一个）。
	themesBefore := a.data.Themes()
	selectedIdx := clampInt(a.trendTheme.Peek(), 0, len(themesBefore)-1)
	selectedID := themesBefore[selectedIdx].ID
	a.confirmAction = func() {
		prev := cloneAppData(a.data)
		oldTrend := a.trendTheme.Peek()
		oldChart := a.chartSel.Peek()
		if !a.data.DeleteTheme(id) {
			return
		}
		newThemes := a.data.Themes()
		nextIdx := 0
		for i, t := range newThemes {
			if t.ID == selectedID {
				nextIdx = i
				break
			}
		}
		a.trendTheme.Set(nextIdx)
		a.chartSel.Set(-1)
		if err := a.commit(); err != nil {
			a.data = prev
			a.trendTheme.Set(oldTrend)
			a.chartSel.Set(oldChart)
			a.bumpData()
			antmobile.Toast("删除失败：" + err.Error())
			return
		}
		a.systemScheduleSync()
		antmobile.Toast("已删除主题")
	}
	a.confirmOpen.Set(true)
}

// confirmDialog 通用确认对话框（标题「请确认」，正文由 confirmBody 信号驱动）。
func (a *HabitApp) confirmDialog(tok *antmobile.MobileToken) {
	antmobile.Dialog(a.confirmOpen, "请确认",
		antmobile.DialogBody(func(body ui.Element) {
			body.Children(func() {
				ui.Text(func() string { return a.confirmBody.Get() }).Style(
					s.TextColor(tok.Text),
					s.FontSize(14),
					s.LineHeight(1.5),
					s.TextAlign(s.Center),
				)
			})
		}),
		antmobile.DialogOkText("确认"),
		antmobile.DialogCancelText("取消"),
		antmobile.DialogOnConfirm(func() {
			action := a.confirmAction
			a.confirmAction = nil
			if action != nil {
				action()
			}
		}),
		antmobile.DialogOnCancel(func() { a.confirmAction = nil }),
	)
}

// clearNotice 关闭应用内提醒提示条。
func (a *HabitApp) clearNotice() {
	a.notice.Set("")
	a.bumpData()
}
