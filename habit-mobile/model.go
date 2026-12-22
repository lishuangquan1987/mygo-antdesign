package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// 小步打卡的数据模型：主题（内置）、打卡记录、提醒与本地持久化。
// 所有时间都按创建时所在时区保存为 RFC3339；日期键取记录自身的年月日。

const stateVersion = 2

// 提醒重复方式。
const (
	ReminderDaily   = "daily"
	ReminderWeekly  = "weekly"  // Weekday: 0=周一 … 6=周日
	ReminderMonthly = "monthly" // Day: 1..31；当月没有该日时在月末触发
)

// Theme 是一个打卡主题的静态定义（内置主题见 BuiltinThemes）。
type Theme struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Desc     string  `json:"desc"`
	IconKey  string  `json:"iconKey"`
	ColorKey string  `json:"colorKey"`
	Unit     string  `json:"unit"`
	Target   float64 `json:"target"`
}

// Checkin 是一条打卡记录。
type Checkin struct {
	ID      string `json:"id"`
	ThemeID string `json:"themeId"`
	// Date 是打卡发生时的日历日（YYYY-MM-DD），跨时区后仍用它归属日期。
	Date  string    `json:"date,omitempty"`
	At    time.Time `json:"at"`
	Value float64   `json:"value"`
	Note  string    `json:"note,omitempty"`
}

// Reminder 是某个主题的一条提醒规则。
type Reminder struct {
	ID      string `json:"id"`
	ThemeID string `json:"themeId"`
	Kind    string `json:"kind"`
	Hour    int    `json:"hour"`
	Minute  int    `json:"minute"`
	Weekday int    `json:"weekday,omitempty"`
	Day     int    `json:"day,omitempty"`
	Enabled bool   `json:"enabled"`
}

// AppData 是持久化的全部应用状态。
type AppData struct {
	Version int  `json:"version"`
	Dark    bool `json:"dark"`
	// CustomThemes 是用户创建的主题；内置六个主题始终可用。
	CustomThemes []Theme           `json:"customThemes,omitempty"`
	Checkins     []Checkin         `json:"checkins"`
	Reminders    []Reminder        `json:"reminders"`
	LastFired    map[string]string `json:"lastFired,omitempty"` // 提醒 ID → 最近触发日期（2006-01-02）
}

// maxCustomThemes 自定义主题数量上限（避免手机上主题过多、界面失衡）。
const maxCustomThemes = 12

// maxLastFiredAheadDays 是 LastFired 相对当前日期的最大可信超前天数：
// 时钟回拨 / 跨时区最多让已触发日期领先本地日历日约 2 天；更远的未来值
// 视为损坏，不能再永久压制提醒。
const maxLastFiredAheadDays = 2

// BuiltinThemes 返回内置的六个主题（每次调用返回副本，调用方可自由修改）。
func BuiltinThemes() []Theme {
	return []Theme{
		{ID: "study", Name: "学习", Desc: "每天专注学习一小时", IconKey: "edit", ColorKey: "blue", Unit: "分钟", Target: 60},
		{ID: "fitness", Name: "减肥", Desc: "管住嘴，迈开腿", IconKey: "fire", ColorKey: "orange", Unit: "千卡", Target: 300},
		{ID: "running", Name: "跑步", Desc: "每周跑三次，呼吸更轻盈", IconKey: "run", ColorKey: "red", Unit: "公里", Target: 5},
		{ID: "reading", Name: "阅读", Desc: "翻几页书，给大脑充电", IconKey: "book", ColorKey: "green", Unit: "页", Target: 20},
		{ID: "water", Name: "喝水", Desc: "给身体补足水分", IconKey: "drop", ColorKey: "cyan", Unit: "杯", Target: 8},
		{ID: "meditation", Name: "冥想", Desc: "静下来，和自己待一会儿", IconKey: "calm", ColorKey: "violet", Unit: "分钟", Target: 15},
	}
}

// builtinTheme 按 ID 找到内置主题。
func builtinTheme(id string) (Theme, bool) {
	for _, t := range BuiltinThemes() {
		if t.ID == id {
			return t, true
		}
	}
	return Theme{}, false
}

// Themes 返回内置主题 + 当前用户自定义主题（每次调用返回新副本）。
func (d *AppData) Themes() []Theme {
	out := BuiltinThemes()
	out = append(out, d.CustomThemes...)
	return out
}

// Theme 按 ID 查找内置或自定义主题。
func (d *AppData) Theme(id string) (Theme, bool) {
	if th, ok := builtinTheme(id); ok {
		return th, true
	}
	for _, th := range d.CustomThemes {
		if th.ID == id {
			return th, true
		}
	}
	return Theme{}, false
}

// validateCustomTheme 校验一个自定义主题（不改写传入值；调用方先 trim 文本）。
// existing 是当前已存在的主题（内置 + 其它自定义），用于 ID / 同名检查。
func validateCustomTheme(th Theme, existing []Theme) error {
	if strings.TrimSpace(th.ID) == "" {
		return errors.New("主题 ID 不可为空")
	}
	for _, old := range existing {
		if old.ID == th.ID {
			return errors.New("主题 ID 重复")
		}
	}
	if th.Name == "" {
		return errors.New("请填写主题名称")
	}
	if utf8.RuneCountInString(th.Name) > 8 {
		return errors.New("主题名称最多 8 个字")
	}
	if utf8.RuneCountInString(th.Desc) > 24 {
		return errors.New("主题说明最多 24 个字")
	}
	for _, old := range existing {
		if old.Name == th.Name {
			return errors.New("已有同名主题，请换一个名字")
		}
	}
	if th.Unit == "" {
		return errors.New("请填写指标单位（如 分钟 / 页 / 杯）")
	}
	if utf8.RuneCountInString(th.Unit) > 4 {
		return errors.New("指标单位最多 4 个字")
	}
	if math.IsNaN(th.Target) || math.IsInf(th.Target, 0) || th.Target < 1 || th.Target > 9999 {
		return errors.New("每日目标需在 1–9999 之间")
	}
	if !isThemeIconKey(th.IconKey) {
		return errors.New("请选择主题图标")
	}
	if !isThemeColorKey(th.ColorKey) {
		return errors.New("请选择主题颜色")
	}
	return nil
}

// AddCustomTheme 校验并追加一个自定义主题。
func (d *AppData) AddCustomTheme(th Theme) error {
	th.Name = strings.TrimSpace(th.Name)
	th.Desc = strings.TrimSpace(th.Desc)
	th.Unit = strings.TrimSpace(th.Unit)
	if len(d.CustomThemes) >= maxCustomThemes {
		return fmt.Errorf("最多创建 %d 个自定义主题", maxCustomThemes)
	}
	if err := validateCustomTheme(th, d.Themes()); err != nil {
		return err
	}
	d.CustomThemes = append(d.CustomThemes, th)
	return nil
}

// UpdateCustomTheme 原地修改一个自定义主题（保留 ID 与位置）；内置主题不可改。
// 同名检查排除自身；其余规则与新建一致。
func (d *AppData) UpdateCustomTheme(id string, th Theme) error {
	idx := -1
	for i, old := range d.CustomThemes {
		if old.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		if _, ok := builtinTheme(id); ok {
			return errors.New("内置主题不可修改")
		}
		return errors.New("主题不存在")
	}
	th.ID = id
	th.Name = strings.TrimSpace(th.Name)
	th.Desc = strings.TrimSpace(th.Desc)
	th.Unit = strings.TrimSpace(th.Unit)
	existing := make([]Theme, 0, len(d.Themes())-1)
	for _, t := range d.Themes() {
		if t.ID != id {
			existing = append(existing, t)
		}
	}
	if err := validateCustomTheme(th, existing); err != nil {
		return err
	}
	d.CustomThemes[idx] = th
	return nil
}

// MoveCustomTheme 在自定义主题之间上移（delta=-1）或下移（delta=+1）一个位置。
// 到边界或找不到时返回 false；内置主题不参与排序。
func (d *AppData) MoveCustomTheme(id string, delta int) bool {
	if delta != -1 && delta != 1 {
		return false
	}
	idx := -1
	for i, th := range d.CustomThemes {
		if th.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return false
	}
	next := idx + delta
	if next < 0 || next >= len(d.CustomThemes) {
		return false
	}
	d.CustomThemes[idx], d.CustomThemes[next] = d.CustomThemes[next], d.CustomThemes[idx]
	return true
}

// DeleteTheme 删除一个自定义主题，并级联清理它的打卡记录、提醒与触发记录。
// 内置主题不可删除（返回 false）。
func (d *AppData) DeleteTheme(id string) bool {
	idx := -1
	for i, th := range d.CustomThemes {
		if th.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return false
	}
	for _, r := range d.Reminders {
		if r.ThemeID == id {
			delete(d.LastFired, r.ID)
		}
	}
	d.CustomThemes = append(d.CustomThemes[:idx], d.CustomThemes[idx+1:]...)
	checkins := d.Checkins[:0]
	for _, c := range d.Checkins {
		if c.ThemeID != id {
			checkins = append(checkins, c)
		}
	}
	d.Checkins = checkins
	reminders := d.Reminders[:0]
	for _, r := range d.Reminders {
		if r.ThemeID != id {
			reminders = append(reminders, r)
		}
	}
	d.Reminders = reminders
	return true
}

// NewEmptyState 返回一份没有任何记录与提醒的空状态。
func NewEmptyState() AppData {
	return AppData{Version: stateVersion, LastFired: map[string]string{}}
}

// DemoState 生成相对 now 的演示数据（最近约 10 个月），让首次打开就能看到
// 日历标记、趋势曲线与提醒示例。所有内容都是确定性的，不依赖随机数。
func DemoState(now time.Time) AppData {
	d := AppData{Version: stateVersion, LastFired: map[string]string{}}
	today := dayStart(now)
	seq := 0
	add := func(themeID string, at time.Time, value float64, note string) {
		seq++
		d.Checkins = append(d.Checkins, Checkin{
			ID:      fmt.Sprintf("seed-c-%d", seq),
			ThemeID: themeID,
			Date:    dayKey(at),
			At:      at,
			Value:   value,
			Note:    note,
		})
	}
	todayAt := func(minutes int) time.Time {
		t := today.Add(time.Duration(minutes) * time.Minute)
		if t.After(now) {
			t = now.Add(-time.Duration(seq%9+1) * time.Minute)
		}
		if t.Before(today) {
			t = now
		}
		return t
	}
	studyNotes := []string{"背了 30 个单词", "整理错题本", "看完一节公开课", "完成阅读笔记", ""}
	fitnessNotes := []string{"跳绳 20 分钟", "跟着视频练了力量", "少吃了一顿夜宵", ""}
	runningNotes := []string{"滨河公园慢跑", "配速比上周快了", "跑后拉伸 10 分钟", ""}
	readingNotes := []string{"读完《置身事内》第二章", "做了几页读书摘抄", "睡前读了 20 页", ""}
	meditationNotes := []string{"睡前呼吸练习", "午间放空十分钟", "跟着音频做了冥想", ""}
	noteAt := func(list []string, off int) string {
		if off%3 != 0 && off > 3 {
			return ""
		}
		return list[off%len(list)]
	}
	at := func(off, minOfDay int) time.Time {
		return today.AddDate(0, 0, -off).Add(time.Duration(minOfDay) * time.Minute)
	}

	// 今天：四个主题已有记录（阅读与跑步达标，学习、喝水待完成）。
	add("study", todayAt(8*60+35), 45, "完成英语阅读 1 篇")
	add("water", todayAt(10*60+15), 4, "上午已喝 4 杯")
	add("running", todayAt(14*60+5), 5, "滨河公园慢跑 5 公里")
	add("reading", todayAt(14*60+40), 20, "读完《置身事内》第二章")

	// 最近 90 天：有节奏的每日 / 隔日记录。
	for off := 1; off <= 90; off++ {
		// 留出几天"休息日"，让连续天数与曲线更接近真实使用（不是天天满勤）。
		if off == 17 || off == 46 || off == 83 {
			continue
		}
		if off%6 != 0 || off%11 == 0 {
			add("study", at(off, 19*60+10+off%35), float64(30+15*(off%5)), noteAt(studyNotes, off))
		}
		if off%2 == 0 || off%9 == 0 {
			add("fitness", at(off, 7*60+20+off%20), float64(220+40*(off%5)), noteAt(fitnessNotes, off))
		}
		if off%3 == 0 || off%11 == 0 {
			add("running", at(off, 6*60+40+off%25), float64(3+off%5), noteAt(runningNotes, off))
		}
		if off%2 == 1 || off%7 == 0 {
			add("reading", at(off, 21*60+off%30), float64(15+10*(off%4)), noteAt(readingNotes, off))
		}
		if off <= 60 || off%2 == 0 {
			add("water", at(off, 9*60+off%45), float64(4+off%5), "")
		}
		if off%3 == 1 {
			add("meditation", at(off, 22*60+off%20), float64(10+5*(off%4)), noteAt(meditationNotes, off))
		}
	}
	// 更早的月份：稀疏记录，让「年」视图的 12 个月都有数据。
	for off := 91; off <= 320; off++ {
		switch {
		case off%7 == 0:
			add("study", at(off, 20*60+off%25), float64(30+15*(off%4)), "")
		case off%9 == 0:
			add("water", at(off, 12*60+off%35), float64(5+off%3), "")
		case off%10 == 0:
			add("reading", at(off, 21*60+off%20), float64(20+10*(off%3)), "")
		case off%14 == 0:
			add("running", at(off, 7*60+off%20), float64(4+off%3), "")
		case off%15 == 0:
			add("meditation", at(off, 22*60+off%15), float64(10+off%10), "")
		case off%12 == 0:
			add("fitness", at(off, 8*60+off%20), 300, "")
		}
	}

	d.Reminders = []Reminder{
		{ID: "seed-r-study", ThemeID: "study", Kind: ReminderDaily, Hour: 20, Minute: 0, Enabled: true},
		{ID: "seed-r-water-am", ThemeID: "water", Kind: ReminderDaily, Hour: 9, Minute: 0, Enabled: true},
		{ID: "seed-r-water-pm", ThemeID: "water", Kind: ReminderDaily, Hour: 15, Minute: 0, Enabled: true},
		{ID: "seed-r-fitness-mon", ThemeID: "fitness", Kind: ReminderWeekly, Hour: 7, Minute: 30, Weekday: 0, Enabled: true},
		{ID: "seed-r-running-first", ThemeID: "running", Kind: ReminderMonthly, Hour: 8, Minute: 0, Day: 1, Enabled: true},
		{ID: "seed-r-reading-sun", ThemeID: "reading", Kind: ReminderWeekly, Hour: 21, Minute: 0, Weekday: 6, Enabled: false},
	}
	return d
}

// ---------- 基础日期工具 ----------

func dayStart(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

func monthStart(t time.Time) time.Time {
	y, m, _ := t.Date()
	return time.Date(y, m, 1, 0, 0, 0, 0, t.Location())
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

func sameMonth(a, b time.Time) bool {
	ay, am, _ := a.Date()
	by, bm, _ := b.Date()
	return ay == by && am == bm
}

func dayKey(t time.Time) string { return t.Format("2006-01-02") }

func monthKey(t time.Time) string { return t.Format("2006-01") }

// weekdayIndex 返回周一起算的星期序号：0=周一 … 6=周日。
func weekdayIndex(w time.Weekday) int {
	return (int(w) + 6) % 7
}

func weekdayCN(i int) string {
	names := []string{"周一", "周二", "周三", "周四", "周五", "周六", "周日"}
	if i < 0 || i >= len(names) {
		return ""
	}
	return names[i]
}

func formatCN(t time.Time) string {
	return fmt.Sprintf("%d月%d日 %s", int(t.Month()), t.Day(), weekdayIndexName(t))
}

func weekdayIndexName(t time.Time) string {
	return weekdayCN(weekdayIndex(t.Weekday()))
}

// formatValue 数值去掉多余的 .0（本应用的全部指标都是整数）。
func formatValue(v float64) string {
	if math.Abs(v-math.Round(v)) < 1e-9 {
		return fmt.Sprintf("%.0f", v)
	}
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", v), "0"), ".")
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// ---------- 打卡记录 ----------

var (
	errNoTheme  = errors.New("主题不存在")
	errBadValue = errors.New("数值需大于 0 且不超过 9999")
	errBadTime  = errors.New("记录时间无效")
	errBadDate  = errors.New("记录日期无效")
)

// validateCheckin 校验记录的主题（内置或自定义）、数值、时间与日历日，
// 并返回规范化（补齐日期、去除备注首尾空白）后的副本。
func (d *AppData) validateCheckin(ci Checkin) (Checkin, error) {
	if _, ok := d.Theme(ci.ThemeID); !ok {
		return Checkin{}, errNoTheme
	}
	if math.IsNaN(ci.Value) || math.IsInf(ci.Value, 0) || ci.Value < 0 || ci.Value > 9999 {
		return Checkin{}, errBadValue
	}
	if ci.Value <= 0 {
		return Checkin{}, errBadValue
	}
	if ci.At.IsZero() {
		return Checkin{}, errBadTime
	}
	if ci.Date == "" {
		ci.Date = dayKey(ci.At)
	}
	if _, err := time.Parse("2006-01-02", ci.Date); err != nil || ci.Date != dayKey(ci.At) {
		return Checkin{}, errBadDate
	}
	ci.Note = strings.TrimSpace(ci.Note)
	return ci, nil
}

// AddCheckin 校验并追加一条记录。
func (d *AppData) AddCheckin(ci Checkin) error {
	ci, err := d.validateCheckin(ci)
	if err != nil {
		return err
	}
	if strings.TrimSpace(ci.ID) == "" {
		return errors.New("打卡缺少 ID")
	}
	for _, old := range d.Checkins {
		if old.ID == ci.ID {
			return errors.New("打卡 ID 重复")
		}
	}
	d.Checkins = append(d.Checkins, ci)
	return nil
}

// UpdateCheckin 按 ID 原地更新一条记录（主题、时间、数值、备注；保留原位置与 ID）。
// 找不到对应 ID 时返回 updated=false；校验失败时返回 error。
func (d *AppData) UpdateCheckin(ci Checkin) (updated bool, err error) {
	ci, err = d.validateCheckin(ci)
	if err != nil {
		return false, err
	}
	if ci.ID == "" {
		return false, nil
	}
	for i := range d.Checkins {
		if d.Checkins[i].ID == ci.ID {
			d.Checkins[i] = ci
			return true, nil
		}
	}
	return false, nil
}

// checkinDayKey 取记录的日历日；Date 缺省时从创建时区的 At 推导，兼容 v1 数据。
func checkinDayKey(c Checkin) string {
	if c.Date != "" {
		return c.Date
	}
	if c.At.IsZero() {
		return ""
	}
	return dayKey(c.At)
}

func checkinMonthKey(c Checkin) string {
	k := checkinDayKey(c)
	if len(k) < 7 {
		return ""
	}
	return k[:7]
}

// repairLoadedCheckin 处理旧文件里 Date 与 At 的偏移不一致：Date 是用户认可的
// 日历日，优先信任它，并把 At 的日期字段修到同一天（保留原时区钟点）。
func repairLoadedCheckin(c Checkin) (Checkin, error) {
	if c.At.IsZero() {
		return c, errBadTime
	}
	if c.Date == "" {
		c.Date = dayKey(c.At)
		return c, nil
	}
	parsed, err := time.Parse("2006-01-02", c.Date)
	if err != nil {
		return c, errBadDate
	}
	if c.Date != dayKey(c.At) {
		c.At = time.Date(parsed.Year(), parsed.Month(), parsed.Day(),
			c.At.Hour(), c.At.Minute(), c.At.Second(), c.At.Nanosecond(), c.At.Location())
	}
	return c, nil
}

// DeleteCheckin 删除一条记录；不存在时返回 false。
func (d *AppData) DeleteCheckin(id string) bool {
	for i := range d.Checkins {
		if d.Checkins[i].ID == id {
			d.Checkins = append(d.Checkins[:i], d.Checkins[i+1:]...)
			return true
		}
	}
	return false
}

// CheckinsOn 返回某一天的记录（按时间从新到旧）。
func (d *AppData) CheckinsOn(day time.Time) []Checkin {
	var out []Checkin
	want := dayKey(day)
	for _, c := range d.Checkins {
		if checkinDayKey(c) == want {
			out = append(out, c)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.After(out[j].At) })
	return out
}

// TodaySum 某主题在 day 当天的合计值。
func (d *AppData) TodaySum(themeID string, day time.Time) float64 {
	var sum float64
	want := dayKey(day)
	for _, c := range d.Checkins {
		if c.ThemeID == themeID && checkinDayKey(c) == want {
			sum += c.Value
		}
	}
	return sum
}

// todayCount 某主题在 day 当天的打卡次数。
func (d *AppData) todayCount(themeID string, day time.Time) int {
	n := 0
	want := dayKey(day)
	for _, c := range d.Checkins {
		if c.ThemeID == themeID && checkinDayKey(c) == want {
			n++
		}
	}
	return n
}

// ThemeStreak 某主题截至 today 的连续打卡天数。若今天尚未打卡，则从昨天起算，
// 保留"进行中"的连续记录；昨天也没有则为 0。
func (d *AppData) ThemeStreak(themeID string, today time.Time) int {
	start := dayStart(today)
	if d.todayCount(themeID, start) == 0 {
		start = start.AddDate(0, 0, -1)
	}
	streak := 0
	for i := 0; i < 3660; i++ {
		if d.todayCount(themeID, start) == 0 {
			break
		}
		streak++
		start = start.AddDate(0, 0, -1)
	}
	return streak
}

// OverallStreak 任意主题有打卡的连续天数（同样允许今天尚未打卡）。
func (d *AppData) OverallStreak(today time.Time) int {
	start := dayStart(today)
	has := func(day time.Time) bool { return len(d.CheckinsOn(day)) > 0 }
	if !has(start) {
		start = start.AddDate(0, 0, -1)
	}
	streak := 0
	for i := 0; i < 3660; i++ {
		if !has(start) {
			break
		}
		streak++
		start = start.AddDate(0, 0, -1)
	}
	return streak
}

// TodayTheme 是「今日」页每个主题的汇总。
type TodayTheme struct {
	Theme    Theme
	Sum      float64
	Progress float64 // 0..100（按目标值钳制）
	Count    int
	Streak   int
	Done     bool
}

// TodayThemes 按内置顺序返回各主题的今日汇总。
func (d *AppData) TodayThemes(today time.Time) []TodayTheme {
	themes := d.Themes()
	out := make([]TodayTheme, 0, len(themes))
	for _, t := range themes {
		sum := d.TodaySum(t.ID, today)
		pct := 0.0
		if t.Target > 0 {
			pct = clampFloat(sum/t.Target*100, 0, 100)
		}
		out = append(out, TodayTheme{
			Theme:    t,
			Sum:      sum,
			Progress: pct,
			Count:    d.todayCount(t.ID, today),
			Streak:   d.ThemeStreak(t.ID, today),
			Done:     sum >= t.Target && t.Target > 0,
		})
	}
	return out
}

// TodaySummary 是首页概览的三个数字。
type TodaySummary struct {
	CheckinCount int
	ThemesDone   int
	ThemeCount   int
	Streak       int
}

func (d *AppData) TodaySummary(today time.Time) TodaySummary {
	var s TodaySummary
	s.ThemeCount = len(d.Themes())
	for _, v := range d.TodayThemes(today) {
		s.CheckinCount += v.Count
		if v.Done {
			s.ThemesDone++
		}
	}
	s.Streak = d.OverallStreak(today)
	return s
}

// ---------- 提醒 ----------

var (
	errBadKind  = errors.New("提醒重复方式无效")
	errBadClock = errors.New("提醒时间无效")
	errBadRule  = errors.New("提醒重复规则无效")
)

func validReminderKind(kind string) bool {
	return kind == ReminderDaily || kind == ReminderWeekly || kind == ReminderMonthly
}

// validateReminderRule 校验提醒的重复规则与时分（不看主题）。
func validateReminderRule(r Reminder) error {
	if !validReminderKind(r.Kind) {
		return errBadKind
	}
	if r.Hour < 0 || r.Hour > 23 || r.Minute < 0 || r.Minute > 59 {
		return errBadClock
	}
	if r.Kind == ReminderWeekly && (r.Weekday < 0 || r.Weekday > 6) {
		return errBadRule
	}
	if r.Kind == ReminderMonthly && (r.Day < 1 || r.Day > 31) {
		return errBadRule
	}
	return nil
}

// ValidateReminder 校验提醒规则与内置主题引用（不修改接收者）；用于演示数据与
// 上层对外校验。带自定义主题的校验走 AppData.validateReminder。
func ValidateReminder(r Reminder) error {
	if _, ok := builtinTheme(r.ThemeID); !ok {
		return errNoTheme
	}
	return validateReminderRule(r)
}

func (d *AppData) validateReminder(r Reminder) error {
	if _, ok := d.Theme(r.ThemeID); !ok {
		return errNoTheme
	}
	return validateReminderRule(r)
}

// AddReminder 校验并追加一条提醒。
func (d *AppData) AddReminder(r Reminder) error {
	if err := d.validateReminder(r); err != nil {
		return err
	}
	if r.ID == "" {
		return errors.New("提醒缺少 ID")
	}
	for _, old := range d.Reminders {
		if old.ID == r.ID {
			return errors.New("提醒 ID 重复")
		}
	}
	if r.Kind != ReminderWeekly {
		r.Weekday = 0
	}
	if r.Kind != ReminderMonthly {
		r.Day = 0
	}
	// 同一个 ID 若在损坏 / 旧数据里残留过 LastFired，新提醒会继承该键而被
	// 静默抑制；创建时明确清理（LoadState 也会清理孤儿键，这里是双保险）。
	delete(d.LastFired, r.ID)
	d.Reminders = append(d.Reminders, r)
	return nil
}

// UpdateReminder 按 ID 替换提醒规则（保留位置）；找不到返回 false。
func (d *AppData) UpdateReminder(r Reminder) bool {
	if err := d.validateReminder(r); err != nil {
		return false
	}
	for i := range d.Reminders {
		if d.Reminders[i].ID == r.ID {
			if r.Kind != ReminderWeekly {
				r.Weekday = 0
			}
			if r.Kind != ReminderMonthly {
				r.Day = 0
			}
			d.Reminders[i] = r
			delete(d.LastFired, r.ID)
			return true
		}
	}
	return false
}

// DeleteReminder 删除提醒及它最近触发的记录。
func (d *AppData) DeleteReminder(id string) bool {
	for i := range d.Reminders {
		if d.Reminders[i].ID == id {
			d.Reminders = append(d.Reminders[:i], d.Reminders[i+1:]...)
			delete(d.LastFired, id)
			return true
		}
	}
	return false
}

// SetReminderEnabled 开启 / 暂停提醒。
func (d *AppData) SetReminderEnabled(id string, on bool) bool {
	for i := range d.Reminders {
		if d.Reminders[i].ID == id {
			d.Reminders[i].Enabled = on
			return true
		}
	}
	return false
}

// RemindersForTheme 返回某主题的提醒（保持添加顺序）。
func (d *AppData) RemindersForTheme(themeID string) []Reminder {
	var out []Reminder
	for _, r := range d.Reminders {
		if r.ThemeID == themeID {
			out = append(out, r)
		}
	}
	return out
}

// reminderRuleText 规则文字：每天 / 每周一 / 每月 15 日。
func reminderRuleText(r Reminder) string {
	switch r.Kind {
	case ReminderDaily:
		return "每天"
	case ReminderWeekly:
		return "每" + weekdayCN(r.Weekday)
	case ReminderMonthly:
		return fmt.Sprintf("每月 %d 日", r.Day)
	}
	return "每天"
}

// ReminderSummary 提醒的完整一行文案：每天 20:00 / 每周一 07:30 / 每月 1 日 08:00。
func ReminderSummary(r Reminder) string {
	return fmt.Sprintf("%s %02d:%02d", reminderRuleText(r), r.Hour, r.Minute)
}

// reminderMatchesDate 只看重复规则（不看时分与启用状态）：某一天是否属于
// 这条提醒的日程。每周按周一起 0..6；每月把超出当月天数的日期钳到月末。
func reminderMatchesDate(r Reminder, date time.Time) bool {
	switch r.Kind {
	case ReminderDaily:
		return true
	case ReminderWeekly:
		return weekdayIndex(date.Weekday()) == r.Weekday
	case ReminderMonthly:
		want := clampInt(r.Day, 1, 31)
		if last := daysInMonthIn(date); want > last {
			want = last
		}
		return date.Day() == want
	}
	return false
}

// reminderDue 判断提醒是否恰在当前分钟到点（不检查是否已触发过）。
func reminderDue(r Reminder, now time.Time) bool {
	if !r.Enabled {
		return false
	}
	if now.Hour() != r.Hour || now.Minute() != r.Minute {
		return false
	}
	return reminderMatchesDate(r, now)
}

// daysInMonthIn 返回 now 所在月的天数（用 now 的 Location）。
func daysInMonthIn(t time.Time) int {
	return time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, t.Location()).Day()
}

// DueReminders 找出当前分钟应响的提醒并记下触发日期；同一提醒同一天只触发一次。
// LastFired 的键为「提醒 ID」，值为触发当天的 2006-01-02（按 now 的时区）。
// 只信任不超过 maxLastFiredAheadDays 个日历日的超前值（时钟回拨 / 跨时区时
// 仍防重复）；更远的未来日期或损坏值不再压制触发，会被本次触发覆盖。
func (d *AppData) DueReminders(now time.Time) []Reminder {
	var fired []Reminder
	key := dayKey(now)
	aheadLimit := dayKey(now.AddDate(0, 0, maxLastFiredAheadDays))
	for i := range d.Reminders {
		r := &d.Reminders[i]
		if !reminderDue(*r, now) {
			continue
		}
		// 已经在这个日期（或更晚的日期，时钟回拨时）触发过就跳过。
		if last := d.LastFired[r.ID]; last != "" && last >= key {
			parsed, perr := time.Parse("2006-01-02", last)
			if perr == nil && parsed.Format("2006-01-02") == last && last <= aheadLimit {
				continue
			}
		}
		if d.LastFired == nil {
			d.LastFired = map[string]string{}
		}
		d.LastFired[r.ID] = key
		fired = append(fired, *r)
	}
	return fired
}

// reminderNotification 用给定主题构造提醒通知的标题与正文。
func reminderNotification(theme Theme, r Reminder) (title, body string) {
	title = "小步打卡 · " + theme.Name
	body = fmt.Sprintf("到点啦！今天的「%s」目标 %s %s，去打个卡吧。",
		theme.Name, formatValue(theme.Target), theme.Unit)
	return
}

// ReminderNotification 用内置主题构造提醒通知（自定义主题请用 AppData 方法）。
func ReminderNotification(r Reminder) (title, body string) {
	theme, _ := builtinTheme(r.ThemeID)
	return reminderNotification(theme, r)
}

// ReminderNotification 构造到点通知的标题与正文（支持内置与自定义主题）。
func (d *AppData) ReminderNotification(r Reminder) (title, body string) {
	theme, _ := d.Theme(r.ThemeID)
	return reminderNotification(theme, r)
}

// idSeqOf 取 ID 末尾「-<数字>」的序号（seed-c-399 → 399）；不是该形式返回 0。
func idSeqOf(id string) int {
	i := strings.LastIndexByte(id, '-')
	if i < 0 || i == len(id)-1 {
		return 0
	}
	n, err := strconv.Atoi(id[i+1:])
	if err != nil || n < 1 {
		return 0
	}
	return n
}

// maxIDSeq 扫描全部打卡 / 提醒 / 自定义主题 ID 的最大数字尾号。
// 新 ID 必须从这里继续递增，不能按当前条数重算——删除记录或重启后复用旧 ID
// 会造成主题 / 提醒保存失败，打卡甚至静默重号。
func maxIDSeq(d *AppData) int {
	max := 0
	if d == nil {
		return max
	}
	for _, c := range d.Checkins {
		if n := idSeqOf(c.ID); n > max {
			max = n
		}
	}
	for _, r := range d.Reminders {
		if n := idSeqOf(r.ID); n > max {
			max = n
		}
	}
	for _, th := range d.CustomThemes {
		if n := idSeqOf(th.ID); n > max {
			max = n
		}
	}
	for id := range d.LastFired {
		if n := idSeqOf(id); n > max {
			max = n
		}
	}
	return max
}

// NextReminderAt 返回不早于 now 的下一次触发时间（秒 / 纳秒归零的整分钟）：
// 当前分钟尚未到秒 0 时包含当前分钟，否则跳到下一个匹配日；只看重复规则与
// 时 / 分，不看 Enabled（暂停的提醒仍可预览下次时间）。规则无效时返回零值。
// 夏令时春跳当天不存在的墙上时间（如 America/New_York 02:30）跳过该日，
// 不能把 time.Date 规范化后的 01:30 当成本次提醒；秋回重复小时取较早一次
// （夏令时偏移），应用内以墙上时间 + LastFired 去重，同一天只触发一次。
// Android 原生侧在到点重排时用严格晚于 now 的同一规则（避免同一分钟重复触发）。
func NextReminderAt(r Reminder, now time.Time) time.Time {
	if !validReminderKind(r.Kind) || r.Hour < 0 || r.Hour > 23 || r.Minute < 0 || r.Minute > 59 {
		return time.Time{}
	}
	loc := now.Location()
	base := dayStart(now)
	for i := 0; i <= 400; i++ {
		d := base.AddDate(0, 0, i)
		if !reminderMatchesDate(r, d) {
			continue
		}
		cand := time.Date(d.Year(), d.Month(), d.Day(), r.Hour, r.Minute, 0, 0, loc)
		// 春跳不存在的本地时间会被 time.Date 规范化成别的钟点（例如 02:30 → 01:30）；
		// 这种时刻不能当作「下次提醒」：跳过该日，否则预览钟点错误，且应用内
		// 按 Hour/Minute 匹配的到点判断当天永远不会命中。
		if cand.Year() != d.Year() || cand.Month() != d.Month() || cand.Day() != d.Day() ||
			cand.Hour() != r.Hour || cand.Minute() != r.Minute {
			continue
		}
		if cand.Before(now) {
			continue
		}
		return cand
	}
	return time.Time{}
}

// ReminderNextLabel 把下一次触发时间格式化为界面文案：今天 20:00 / 明天 07:30 /
// 12月31日 08:00 / 2027年1月1日 08:00；规则无效时返回空串。
func ReminderNextLabel(r Reminder, now time.Time) string {
	next := NextReminderAt(r, now)
	if next.IsZero() {
		return ""
	}
	clock := fmt.Sprintf("%02d:%02d", next.Hour(), next.Minute())
	today := dayStart(now)
	switch {
	case sameDay(next, now):
		return "今天 " + clock
	case sameDay(next, today.AddDate(0, 0, 1)):
		return "明天 " + clock
	case next.Year() == now.Year():
		return fmt.Sprintf("%d月%d日 %s", int(next.Month()), next.Day(), clock)
	default:
		return fmt.Sprintf("%d年%d月%d日 %s", next.Year(), int(next.Month()), next.Day(), clock)
	}
}

// ---------- 趋势 ----------

// TrendMode 是趋势图的三个时间范围：天（近 7 天按天）、月（近 30 天按天）、
// 年（近 12 个月按月）。
type TrendMode int

const (
	TrendDay TrendMode = iota
	TrendMonth
	TrendYear
)

// RangeLabel 当前范围「最近 7 天 / 最近 30 天 / 最近 12 个月」。
func (m TrendMode) RangeLabel() string {
	switch m {
	case TrendMonth:
		return "最近 30 天"
	case TrendYear:
		return "最近 12 个月"
	default:
		return "最近 7 天"
	}
}

// AvgLabel 平均值的单位：日均 / 月均。
func (m TrendMode) AvgLabel() string {
	if m == TrendYear {
		return "月均"
	}
	return "日均"
}

// Caption 用于图表卡片底部的口径说明。
func (m TrendMode) Caption() string {
	switch m {
	case TrendMonth:
		return "按天汇总 · 最近 30 天每日合计"
	case TrendYear:
		return "按月汇总 · 最近 12 个月每月合计"
	default:
		return "按天汇总 · 最近 7 天每日合计"
	}
}

// TrendBucket 是一个时间桶（一天或一个月）的合计。
type TrendBucket struct {
	Label     string    `json:"label"`
	FullLabel string    `json:"fullLabel"`
	Start     time.Time `json:"start"`
	Value     float64   `json:"value"`
	Count     int       `json:"count"`
}

// TrendSeries 是某个主题在某个范围下的曲线数据与统计。
type TrendSeries struct {
	Mode     TrendMode     `json:"mode"`
	Theme    Theme         `json:"theme"`
	Buckets  []TrendBucket `json:"buckets"`
	Total    float64       `json:"total"`
	Count    int           `json:"count"`
	Average  float64       `json:"average"`
	Max      float64       `json:"max"`
	MaxLabel string        `json:"maxLabel"`
	HasData  bool          `json:"hasData"`
}

// BuildSeries 汇总 themeID 在 mode 范围下的数据。
func BuildSeries(d *AppData, themeID string, now time.Time, mode TrendMode) TrendSeries {
	theme, _ := d.Theme(themeID)
	s := TrendSeries{Mode: mode, Theme: theme}
	today := dayStart(now)
	index := map[string]int{}
	switch mode {
	case TrendYear:
		base := monthStart(now)
		for i := 11; i >= 0; i-- {
			m := base.AddDate(0, -i, 0)
			label := fmt.Sprintf("%d月", int(m.Month()))
			full := fmt.Sprintf("%d年%d月", m.Year(), int(m.Month()))
			index[monthKey(m)] = len(s.Buckets)
			s.Buckets = append(s.Buckets, TrendBucket{Label: label, FullLabel: full, Start: m})
		}
	case TrendMonth:
		for i := 29; i >= 0; i-- {
			day := today.AddDate(0, 0, -i)
			label := fmt.Sprintf("%d/%d", int(day.Month()), day.Day())
			index[dayKey(day)] = len(s.Buckets)
			s.Buckets = append(s.Buckets, TrendBucket{Label: label, FullLabel: formatCN(day), Start: day})
		}
	default:
		for i := 6; i >= 0; i-- {
			day := today.AddDate(0, 0, -i)
			index[dayKey(day)] = len(s.Buckets)
			s.Buckets = append(s.Buckets, TrendBucket{Label: weekdayIndexName(day), FullLabel: formatCN(day), Start: day})
		}
	}
	for _, c := range d.Checkins {
		if c.ThemeID != themeID {
			continue
		}
		var key string
		if mode == TrendYear {
			key = checkinMonthKey(c)
		} else {
			key = checkinDayKey(c)
		}
		i, ok := index[key]
		if !ok {
			continue
		}
		s.Buckets[i].Value += c.Value
		s.Buckets[i].Count++
		s.Total += c.Value
		s.Count++
	}
	if len(s.Buckets) > 0 {
		s.Average = s.Total / float64(len(s.Buckets))
	}
	for _, b := range s.Buckets {
		if b.Value > s.Max {
			s.Max = b.Value
			s.MaxLabel = b.FullLabel
		}
	}
	s.HasData = s.Count > 0
	return s
}

// ---------- 持久化 ----------

// LoadState 读取状态文件。found=false 表示文件不存在（不视为错误）。
// 以当前本地时钟校验 LastFired：超前超过 maxLastFiredAheadDays 个日历日的
// 未来值按语义损坏处理；测试可调用 loadStateAt 注入固定 now。
func LoadState(path string) (data AppData, found bool, err error) {
	return loadStateAt(path, time.Now())
}

// loadStateAt 与 LoadState 相同；now 非零时额外要求 LastFired 不得比 now
// 超前超过 maxLastFiredAheadDays 个日历日（损坏的远未来值会永久压制提醒）。
func loadStateAt(path string, now time.Time) (data AppData, found bool, err error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return AppData{}, false, nil
		}
		return AppData{}, false, err
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		return AppData{}, true, fmt.Errorf("解析状态文件: %w", err)
	}
	if data.Version < stateVersion {
		data.Version = stateVersion
	}
	if data.LastFired == nil {
		data.LastFired = map[string]string{}
	}
	// 语义坏数据不能在加载时悄悄丢掉：只要发现无法安全保留 / 自动修复的数据，
	// 就让 LoadState 返回 error，由 NewHabitApp 先备份原文件再回退演示状态。
	semanticProblems := 0
	validCustom := make([]Theme, 0, len(data.CustomThemes))
	for _, th := range data.CustomThemes {
		th.Name = strings.TrimSpace(th.Name)
		th.Desc = strings.TrimSpace(th.Desc)
		th.Unit = strings.TrimSpace(th.Unit)
		if len(validCustom) >= maxCustomThemes {
			semanticProblems++
			continue
		}
		existing := append(BuiltinThemes(), validCustom...)
		if validateCustomTheme(th, existing) != nil {
			semanticProblems++
			continue
		}
		validCustom = append(validCustom, th)
	}
	data.CustomThemes = validCustom
	// v1 没有 date 时从 At 补齐；Date 与 At 不一致时信任 Date 并修复 At。
	checkins := make([]Checkin, 0, len(data.Checkins))
	seenCheckinIDs := make(map[string]bool, len(data.Checkins))
	for _, c := range data.Checkins {
		if strings.TrimSpace(c.ID) == "" || seenCheckinIDs[c.ID] {
			semanticProblems++
			continue
		}
		repaired, err := repairLoadedCheckin(c)
		if err != nil {
			semanticProblems++
			continue
		}
		normalized, err := data.validateCheckin(repaired)
		if err != nil {
			semanticProblems++
			continue
		}
		seenCheckinIDs[c.ID] = true
		checkins = append(checkins, normalized)
	}
	data.Checkins = checkins
	reminders := make([]Reminder, 0, len(data.Reminders))
	seenReminderIDs := make(map[string]bool, len(data.Reminders))
	for _, r := range data.Reminders {
		if strings.TrimSpace(r.ID) == "" || seenReminderIDs[r.ID] {
			semanticProblems++
			continue
		}
		if data.validateReminder(r) != nil {
			semanticProblems++
			continue
		}
		if r.Kind != ReminderWeekly {
			r.Weekday = 0
		}
		if r.Kind != ReminderMonthly {
			r.Day = 0
		}
		seenReminderIDs[r.ID] = true
		reminders = append(reminders, r)
	}
	data.Reminders = reminders
	// LastFired 必须指向现存提醒且值为真实日历日：孤儿键清理掉（避免 ID 复用时
	// 污染新提醒），格式坏值按语义损坏处理（备份 → 回退演示数据）。
	fired := make(map[string]string, len(data.LastFired))
	reminderIDs := make(map[string]bool, len(reminders))
	for _, r := range reminders {
		reminderIDs[r.ID] = true
	}
	aheadLimit := ""
	if !now.IsZero() {
		aheadLimit = dayKey(now.AddDate(0, 0, maxLastFiredAheadDays))
	}
	for id, val := range data.LastFired {
		if !reminderIDs[id] {
			continue
		}
		parsed, perr := time.Parse("2006-01-02", val)
		if perr != nil || parsed.Format("2006-01-02") != val || (aheadLimit != "" && val > aheadLimit) {
			semanticProblems++
			continue
		}
		fired[id] = val
	}
	data.LastFired = fired
	if semanticProblems > 0 {
		return AppData{}, true, fmt.Errorf("状态文件包含 %d 项无法安全保留或自动修复的数据", semanticProblems)
	}
	return data, true, nil
}

// cloneAppData 做写入前快照，供 SaveState 失败时回滚内存状态。
func cloneAppData(d AppData) AppData {
	out := d
	out.CustomThemes = append([]Theme(nil), d.CustomThemes...)
	out.Checkins = append([]Checkin(nil), d.Checkins...)
	out.Reminders = append([]Reminder(nil), d.Reminders...)
	if d.LastFired != nil {
		out.LastFired = make(map[string]string, len(d.LastFired))
		for k, v := range d.LastFired {
			out.LastFired[k] = v
		}
	}
	return out
}

// SaveState 原子写入状态文件（同目录临时文件 + rename）。
func SaveState(path string, data AppData) error {
	if path == "" {
		return nil
	}
	if data.Version == 0 {
		data.Version = stateVersion
	}
	raw, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
