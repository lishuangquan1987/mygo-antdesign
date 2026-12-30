package ant_test

import (
	"bytes"
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// ---------- helpers (t12 prefix: TimeInput hideDisabledOptions / use12Hours) ----------

// t12Build 建与 mtiBuild 相同的标准窗口（浅色、24 边距、AriaLabel「开始时间」）。
func t12Build(t *testing.T, tm *ui.Signal[time.Time], opts ...ant.ControlOption) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(600), s.Height(500)).Children(func() {
			ant.TimeInput(tm, append([]ant.ControlOption{ant.AriaLabel("开始时间")}, opts...)...)
		})
	}, 640, 580)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	return tt
}

// t12Col 按可访问名取时间列 listbox（空列的 Bounds 为 0 也仍存在于可访问树，
// 与 tixCol 的可见性筛选不同）。
func t12Col(t *testing.T, tt *ui.Tester, colName string) ui.AccessInfo {
	t.Helper()
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleList && a.Name == colName {
			return a
		}
	}
	t.Fatalf("未找到时间列 %q（面板未打开或列缺失）", colName)
	return ui.AccessInfo{}
}

// t12ColOptions 取某列按 Y 排序的全部 option（含滚出视口、Bounds 为 0 的项；
// 按列 X 范围筛选）。
func t12ColOptions(t *testing.T, tt *ui.Tester, colName string) []ui.AccessInfo {
	t.Helper()
	col := t12Col(t, tt, colName)
	var out []ui.AccessInfo
	for _, a := range tt.AccessAll() {
		if a.Role != ui.RoleListItem {
			continue
		}
		if a.Bounds.X >= col.Bounds.X-0.5 && a.Bounds.X < col.Bounds.X+col.Bounds.W-0.5 {
			out = append(out, a)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Bounds.Y < out[j].Bounds.Y })
	return out
}

// t12Names 返回某列可见 option 的名字顺序。
func t12Names(t *testing.T, tt *ui.Tester, colName string) []string {
	t.Helper()
	opts := t12ColOptions(t, tt, colName)
	out := make([]string, 0, len(opts))
	for _, o := range opts {
		out = append(out, o.Name)
	}
	return out
}

// t12Opt 按列与名字取 option（含滚出视口的项）。
func t12Opt(t *testing.T, tt *ui.Tester, colName, name string) ui.AccessInfo {
	t.Helper()
	for _, o := range t12ColOptions(t, tt, colName) {
		if o.Name == name {
			return o
		}
	}
	t.Fatalf("%s 列找不到选项 %q（全部：%v）", colName, name, t12Names(t, tt, colName))
	return ui.AccessInfo{}
}

// t12Selected 返回某列当前选中的 option 名（没有选中行返回空串）。
func t12Selected(t *testing.T, tt *ui.Tester, colName string) string {
	t.Helper()
	for _, o := range t12ColOptions(t, tt, colName) {
		if o.Selected {
			return o.Name
		}
	}
	return ""
}

// t12Focused 返回某列持有 ActiveDescendant 焦点的 option 名（无返回空串）。
func t12Focused(t *testing.T, tt *ui.Tester, colName string) string {
	t.Helper()
	for _, o := range t12ColOptions(t, tt, colName) {
		if o.Focused {
			return o.Name
		}
	}
	return ""
}

// t12Has 断言某列存在 / 不存在名为 name 的 option。
func t12Has(t *testing.T, tt *ui.Tester, colName, name string, want bool) {
	t.Helper()
	_, ok := tixOpt(tt, t12Col(t, tt, colName), name)
	if !ok {
		for _, o := range t12ColOptions(t, tt, colName) {
			if o.Name == name {
				ok = true
				break
			}
		}
	}
	if ok != want {
		if want {
			t.Errorf("%s 列应出现选项 %q（实际可见：%v）", colName, name, t12Names(t, tt, colName))
		} else {
			t.Errorf("%s 列不应出现选项 %q（实际可见：%v）", colName, name, t12Names(t, tt, colName))
		}
	}
}

// t12DisabledAll 生成 0..max 中除 keep 外的全部值。
func t12DisabledAll(max int, keep ...int) []int {
	allowed := map[int]bool{}
	for _, k := range keep {
		allowed[k] = true
	}
	out := make([]int, 0, max+1)
	for v := 0; v <= max; v++ {
		if !allowed[v] {
			out = append(out, v)
		}
	}
	return out
}

// t12InView 断言 option 中心在当前列滚动视口内（reveal 生效）。
func t12InView(t *testing.T, tt *ui.Tester, colName, name string) {
	t.Helper()
	col := tixCol(t, tt, colName)
	o := mtiOpt(t, tt, colName, name)
	if o.Bounds.Y < col.Bounds.Y-1 || o.Bounds.Y+o.Bounds.H > col.Bounds.Y+col.Bounds.H+1 {
		t.Errorf("%s 列 %q 未滚入视口：option=%+v col=%+v", colName, name, o.Bounds, col.Bounds)
	}
}

// t12FieldSeg 取 12 小时制自绘字段的某分段 RoleStepper（Name 含 hours / minutes /
// seconds / AM/PM）。
func t12FieldSeg(t *testing.T, tt *ui.Tester, part string) ui.AccessInfo {
	t.Helper()
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleStepper && strings.Contains(a.Name, part) && a.Bounds.W > 0 {
			return a
		}
	}
	t.Fatalf("未找到 12h 字段分段 %q", part)
	return ui.AccessInfo{}
}

// t12FieldText 返回 12h 字段分段的朗读名（含当前显示值）。
func t12FieldText(t *testing.T, tt *ui.Tester, part string) string {
	t.Helper()
	return t12FieldSeg(t, tt, part).Name
}

// t12ClickSeg 点 12h 字段某分段并跑一帧。
func t12ClickSeg(t *testing.T, tt *ui.Tester, part string) {
	t.Helper()
	tt.ClickAt(fxCenterOf(t12FieldSeg(t, tt, part)))
	tt.Frame()
}

// t12HasFieldSeg 判断 12h 字段是否有某分段（不 fatal，用于 ShowSecond 关闭的断言）。
func t12HasFieldSeg(tt *ui.Tester, part string) bool {
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleStepper && strings.Contains(a.Name, part) && a.Bounds.W > 0 {
			return true
		}
	}
	return false
}

// t12Key 发一个无修饰键并跑一帧。
func t12Key(tt *ui.Tester, k ui.Key) {
	tt.Key(0, k)
	tt.Frame()
}

// t12PanelHas 面板是否出现某可访问名（任意角色）。
func t12PanelHas(tt *ui.Tester, name string) bool {
	for _, a := range tt.AccessAll() {
		if a.Name == name && a.Bounds.W > 0 {
			return true
		}
	}
	return false
}

// ---------- 1. 默认像素 / 显式不启用的等价 ----------

// TestUIUXTimeInput12HDefaultPixelHashes：默认（不传新选项）的整图 CRC32 与
// Round 267 基线逐字节一致；TimeInputHideDisabledOptions() 在没有生效禁用回调时
// （未传 / 回调 nil / 回调返回空）不改变任何像素；12h 默认关不出现 AM/PM。
func TestUIUXTimeInput12HDefaultPixelHashes(t *testing.T) {
	std := ant.Light()
	cmp := ant.Light(ant.WithDensity(ant.Compact))

	t.Run("closed", func(t *testing.T) {
		if h, _ := mtiCapture(t, std, false); h != 0xa8ecad11 {
			t.Errorf("标准字段关闭整图 hash=%08x，want a8ecad11", h)
		}
		if h, _ := mtiCapture(t, cmp, false); h != 0xd436e59d {
			t.Errorf("紧凑字段关闭整图 hash=%08x，want d436e59d", h)
		}
	})
	t.Run("open-default", func(t *testing.T) {
		if h, _ := mtiCapture(t, std, true); h != 0x2398f4e5 {
			t.Errorf("标准默认面板整图 hash=%08x，want 2398f4e5", h)
		}
		if h, _ := mtiCapture(t, cmp, true); h != 0xb28b5a58 {
			t.Errorf("紧凑默认面板整图 hash=%08x，want b28b5a58", h)
		}
	})
	t.Run("open-now", func(t *testing.T) {
		if h, _ := mtiCapture(t, std, true, ant.TimeInputShowNow()); h != 0xe579b057 {
			t.Errorf("标准 ShowNow 面板整图 hash=%08x，want e579b057", h)
		}
		if h, _ := mtiCapture(t, cmp, true, ant.TimeInputShowNow()); h != 0x6b6c70c3 {
			t.Errorf("紧凑 ShowNow 面板整图 hash=%08x，want 6b6c70c3", h)
		}
	})
	t.Run("hide-without-callbacks-identical", func(t *testing.T) {
		_, def := mtiCapture(t, std, true)
		_, hid := mtiCapture(t, std, true, ant.TimeInputHideDisabledOptions())
		if !bytes.Equal(def, hid) {
			t.Error("无禁用回调时 HideDisabledOptions 应等价未传：面板整图逐字节不一致")
		}
		_, nilCallbacks := mtiCapture(t, std, true, ant.TimeInputHideDisabledOptions(),
			ant.TimeInputDisabledHours(nil), ant.TimeInputDisabledMinutes(nil),
			ant.TimeInputDisabledSeconds(nil))
		if !bytes.Equal(def, nilCallbacks) {
			t.Error("HideDisabledOptions + nil 禁用回调应等价未传：面板整图逐字节不一致")
		}
		_, emptyCallbacks := mtiCapture(t, std, true, ant.TimeInputHideDisabledOptions(),
			ant.TimeInputDisabledHours(func() []int { return nil }),
			ant.TimeInputDisabledMinutes(func(int) []int { return nil }),
			ant.TimeInputDisabledSeconds(func(int, int) []int { return nil }))
		if !bytes.Equal(def, emptyCallbacks) {
			t.Error("HideDisabledOptions + 返回空的禁用回调（无值可隐藏）应等价未传：面板整图逐字节不一致")
		}
	})
	t.Run("closed-24h-still-native", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
		tt := t12Build(t, tm)
		defer tt.Close()
		// 24h 字段仍显示 14:30，没有 12h 的 AM/PM 段与上午 / 下午文案。
		if _, ok := tt.AccessByRole(ui.RoleStepper, "开始时间 hours"); !ok {
			t.Error("默认 24h 字段应保留原生 hours 段")
		}
		if t12PanelHas(tt, "开始时间 AM/PM 下午") || t12PanelHas(tt, "开始时间 AM/PM 上午") {
			t.Error("默认 24h 字段不应出现 AM/PM 段")
		}
		if !tt.HasText("14") || !tt.HasText("30") {
			t.Error("默认 24h 字段应显示 14 与 30")
		}
	})
}

// ---------- 2. 新选项只被 TimeInput 读取 ----------

// TestUIUXTimeInput12HOptionsScopedToTimeInput：hideDisabledOptions / use12Hours
// 传给 Button / DateInput 不生效；同视图里未传新选项的 TimeInput 仍是 24h。
func TestUIUXTimeInput12HOptionsScopedToTimeInput(t *testing.T) {
	tmOn := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
	tmOff := ui.NewSignal(time.Date(2026, 11, 27, 9, 5, 0, 0, time.Local))
	date := ui.NewSignal(time.Date(2026, 11, 27, 0, 0, 0, 0, time.Local))
	clicked := 0
	opts := []ant.ControlOption{
		ant.TimeInputHideDisabledOptions(), ant.TimeInputUse12Hours(),
		ant.TimeInputDisabledHours(func() []int { return []int{14} }),
	}
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Gap(8)).Children(func() {
			ant.Button("保存", append(append([]ant.ControlOption{}, opts...), ant.OnClick(func() { clicked++ }))...)
			ant.DateInput(date, append([]ant.ControlOption{ant.AriaLabel("日期")}, opts...)...)
			ant.TimeInput(tmOn, append([]ant.ControlOption{ant.AriaLabel("甲")}, opts...)...)
			ant.TimeInput(tmOff, ant.AriaLabel("乙"))
		})
	}, 440, 280)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	defer tt.Close()
	if err := tt.Click("保存"); err != nil {
		t.Fatalf("点保存失败：%v", err)
	}
	if clicked != 1 {
		t.Errorf("Button 应忽略 TimeInput 专属选项：clicked=%d", clicked)
	}
	// 甲（12h）：字段有 AM/PM 段；乙（默认 24h）：没有 AM/PM 段。
	if name := t12FieldText(t, tt, "hours"); !strings.HasPrefix(name, "甲 ") {
		t.Errorf("甲的 12h 字段 hours 段应以控件标签为前缀，got %q", name)
	}
	if _, ok := tt.AccessByRole(ui.RoleStepper, "乙 hours"); !ok {
		t.Error("乙 的默认 24h 字段应保留原生 hours 段")
	}
	// 打开乙（未传新选项）：没有 AM/PM 列，小时列是完整 0..23。
	tixOpenPanel(t, tt, "乙")
	if _, ok := fxNamedVisible(tt, "AM/PM"); ok {
		t.Error("未传 Use12Hours 的 TimeInput 不应有 AM/PM 列")
	}
	t12Has(t, tt, "HH", "00", true)
	t12Has(t, tt, "HH", "23", true)
	if t12PanelHas(tt, "上午") || t12PanelHas(tt, "下午") {
		t.Error("未传 Use12Hours 的 TimeInput 不应显示上午 / 下午")
	}
}

// ---------- 3. HideDisabledOptions：小时列、键盘、ARIA、reveal ----------

// TestUIUXTimeInputHideDisabledHoursAndKeyboard：禁 0–6 与 14；隐藏后小时列只剩
// 合法组合，禁用项无 option 节点 / 无 AccessDisabled；当前禁用值无选中行、活动项
// 落最近可用（13）；↑↓ / Home / End 在可见列表上跳过并循环；reveal 按可见数量
// 定位；默认（不传隐藏）仍全量可见并置灰。
func TestUIUXTimeInputHideDisabledHoursAndKeyboard(t *testing.T) {
	base := time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local)
	disabled := func() []int { return []int{0, 1, 2, 3, 4, 5, 6, 14} }

	t.Run("candidates-and-aria", func(t *testing.T) {
		tm := ui.NewSignal(base)
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputHideDisabledOptions(),
			ant.TimeInputDisabledHours(disabled), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		for _, gone := range []string{"00", "01", "06", "14"} {
			t12Has(t, tt, "HH", gone, false)
		}
		want := []string{"07", "08", "09", "10", "11", "12", "13", "15", "16", "17", "18", "19", "20", "21", "22", "23"}
		if got := t12Names(t, tt, "HH"); len(got) != len(want) {
			t.Errorf("隐藏后小时列应有 %d 项，got %d：%v", len(want), len(got), got)
		} else {
			for i := range want {
				if got[i] != want[i] {
					t.Errorf("小时列第 %d 项=%q，want %q（全部：%v）", i, got[i], want[i], got)
				}
			}
		}
		for _, o := range t12ColOptions(t, tt, "HH") {
			if o.Disabled {
				t.Errorf("隐藏后小时列不应再暴露 AccessDisabled 项：%+v", o)
			}
		}
		if sel := t12Selected(t, tt, "HH"); sel != "" {
			t.Errorf("当前小时 14 已被隐藏，小时列不应有选中行，got %q", sel)
		}
		if f := t12Focused(t, tt, "HH"); f != "13" {
			t.Errorf("当前 14 禁用时活动项应落不大于它的最大可见候选 13，got %q", f)
		}
		// 分钟列不受影响，仍选中 30。
		if sel := t12Selected(t, tt, "MM"); sel != "30" {
			t.Errorf("分钟列应选中 30，got %q", sel)
		}
		if t12Focused(t, tt, "MM") != "" {
			t.Errorf("未聚焦的分钟列不应有 Focused 选项，got %q", t12Focused(t, tt, "MM"))
		}
		if fired != 0 || tm.Peek().Hour() != 14 {
			t.Errorf("仅打开不应改值：tm=%v fired=%d", tm.Peek(), fired)
		}
	})

	t.Run("keyboard-skips-and-wraps", func(t *testing.T) {
		tm := ui.NewSignal(base)
		tt := t12Build(t, tm, ant.TimeInputHideDisabledOptions(), ant.TimeInputDisabledHours(disabled))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		// 草稿当前 14（禁用）；↓ 应到 15（跳过 14 本身不写），TM 立即写 15。
		t12Key(tt, ui.KeyDown)
		if got := tm.Peek(); got.Hour() != 15 || got.Minute() != 30 {
			t.Fatalf("↓ 从禁用 14 应到 15：tm=%v", got)
		}
		// ↑ 从 15 应跳回 13；再 ↑ 12；Home 07；End 23；↓ 从 23 循环到 07。
		t12Key(tt, ui.KeyUp)
		if tm.Peek().Hour() != 13 {
			t.Fatalf("↑ 从 15 应跳过 14 到 13：tm=%v", tm.Peek())
		}
		t12Key(tt, ui.KeyUp)
		if tm.Peek().Hour() != 12 {
			t.Fatalf("↑ 应到 12：tm=%v", tm.Peek())
		}
		t12Key(tt, ui.KeyHome)
		if tm.Peek().Hour() != 7 {
			t.Fatalf("Home 应到首个可见候选 07：tm=%v", tm.Peek())
		}
		t12Key(tt, ui.KeyEnd)
		if tm.Peek().Hour() != 23 {
			t.Fatalf("End 应到末个可见候选 23：tm=%v", tm.Peek())
		}
		t12Key(tt, ui.KeyDown)
		if tm.Peek().Hour() != 7 {
			t.Fatalf("↓ 从 23 应循环到 07（跳过 00–06）：tm=%v", tm.Peek())
		}
		if !mtiExpanded(tt, "开始时间") {
			t.Error("键盘改值应保持面板打开")
		}
		// ↑ 从 07 循环到 23（跳过 14、0–6）。
		t12Key(tt, ui.KeyUp)
		if tm.Peek().Hour() != 23 {
			t.Errorf("↑ 从 07 应循环到 23：tm=%v", tm.Peek())
		}
	})

	t.Run("reveal-uses-visible-count", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 23, 30, 0, 0, time.Local))
		tt := t12Build(t, tm, ant.TimeInputHideDisabledOptions(), ant.TimeInputDisabledHours(disabled))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		if sel := t12Selected(t, tt, "HH"); sel != "23" {
			t.Fatalf("小时列应选中 23，got %q", sel)
		}
		if f := t12Focused(t, tt, "HH"); f != "23" {
			t.Errorf("活动项应为 23，got %q", f)
		}
		t12InView(t, tt, "HH", "23")
	})

	t.Run("not-hidden-default-grey", func(t *testing.T) {
		tm := ui.NewSignal(base)
		tt := t12Build(t, tm, ant.TimeInputDisabledHours(disabled))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		t12Has(t, tt, "HH", "00", true)
		t12Has(t, tt, "HH", "14", true)
		if got := len(t12Names(t, tt, "HH")); got != 24 {
			t.Errorf("不传 HideDisabledOptions 时小时列应保留 24 项，got %d", got)
		}
		if o := t12Opt(t, tt, "HH", "00"); !o.Disabled {
			t.Errorf("不隐藏时 00 应保留并列 AccessDisabled：%+v", o)
		}
		if o := t12Opt(t, tt, "HH", "14"); !o.Selected || !o.Disabled {
			t.Errorf("不隐藏时当前 14 应选中且 Disabled：%+v", o)
		}
	})
}

// ---------- 4. HideDisabledOptions + Steps + ShowSecond ----------

// TestUIUXTimeInputHideDisabledMinutesSecondsSteps：Steps 候选先生成再隐藏禁用
// 项；步进空缺保持缺席；分钟 / 秒禁用集随草稿小时 / 分钟重读；未开秒列时秒回
// 调完全不参与（隐藏无效果）。
func TestUIUXTimeInputHideDisabledMinutesSecondsSteps(t *testing.T) {
	base := time.Date(2026, 11, 27, 14, 30, 45, 0, time.Local)

	t.Run("steps-and-hide", func(t *testing.T) {
		tm := ui.NewSignal(base)
		tt := t12Build(t, tm, ant.TimeInputHideDisabledOptions(),
			ant.TimeInputSteps(5, 15, 10), ant.TimeInputShowSecond(),
			ant.TimeInputDisabledHours(func() []int { return []int{0, 5} }),
			ant.TimeInputDisabledMinutes(func(h int) []int {
				if h == 10 {
					return []int{0, 30}
				}
				return []int{30}
			}),
			ant.TimeInputDisabledSeconds(func(h, m int) []int {
				if h == 10 {
					return []int{0, 20}
				}
				return []int{0}
			}))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		// 小时候选 0,5,10,15,20 → 隐藏 0,5 → 10,15,20；当前 14 对齐到 10 选中。
		if got := t12Names(t, tt, "HH"); strings.Join(got, ",") != "10,15,20" {
			t.Errorf("小时候选应为 10,15,20，got %v", got)
		}
		if sel := t12Selected(t, tt, "HH"); sel != "10" {
			t.Errorf("当前 14 对齐到 10 应选中，got %q", sel)
		}
		// 分钟候选 0,15,30,45 → 隐藏 0,30 → 15,45；当前 30 被隐藏 → 无选中。
		if got := t12Names(t, tt, "MM"); strings.Join(got, ",") != "15,45" {
			t.Errorf("分钟候选应为 15,45，got %v", got)
		}
		if sel := t12Selected(t, tt, "MM"); sel != "" {
			t.Errorf("当前对齐分钟 30 被隐藏，不应有选中行，got %q", sel)
		}
		// 步进空缺 01 / 02 / 12 / 32 等仍不在（只隐藏禁用值）。
		for _, gap := range []string{"01", "02", "12", "32"} {
			t12Has(t, tt, "MM", gap, false)
		}
		// 秒候选 0,10,20,30,40,50 → 隐藏 0,20 → 10,30,40,50；当前 45 对齐到 40。
		if got := t12Names(t, tt, "SS"); strings.Join(got, ",") != "10,30,40,50" {
			t.Errorf("秒候选应为 10,30,40,50，got %v", got)
		}
		if sel := t12Selected(t, tt, "SS"); sel != "40" {
			t.Errorf("当前 45 对齐到 40 应选中，got %q", sel)
		}
		for _, gap := range []string{"01", "15", "25"} {
			t12Has(t, tt, "SS", gap, false)
		}
	})

	t.Run("minute-change-rebuilds-seconds", func(t *testing.T) {
		tm := ui.NewSignal(base)
		tt := t12Build(t, tm, ant.TimeInputHideDisabledOptions(),
			ant.TimeInputSteps(1, 15, 10), ant.TimeInputShowSecond(),
			ant.TimeInputDisabledMinutes(func(h int) []int { return []int{30} }),
			ant.TimeInputDisabledSeconds(func(h, m int) []int {
				if m == 45 {
					return []int{0, 20}
				}
				return []int{0, 10}
			}))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		// 初始 14:30:45 → 分钟 30 被隐藏（无选中），秒候选为当前分钟 30 的
		// 禁用 {0,10} 过滤：10,20,30,40,50（step 10 的 0,10,20,30,40,50 去掉
		// 0 与 10）。当前秒 45 对齐 40。
		if got := t12Names(t, tt, "MM"); strings.Join(got, ",") != "00,15,45" {
			t.Errorf("分钟候选应为 00,15,45，got %v", got)
		}
		if got := t12Names(t, tt, "SS"); strings.Join(got, ",") != "20,30,40,50" {
			t.Errorf("初始秒候选应为 20,30,40,50，got %v", got)
		}
		// 点分钟 45：秒禁用集随新分钟重读为 {0,20} → 秒候选 10,30,40,50。
		mtiClick(t, tt, "MM", "45")
		if got := t12Names(t, tt, "SS"); strings.Join(got, ",") != "10,30,40,50" {
			t.Errorf("改分钟 45 后秒候选应为 10,30,40,50，got %v", got)
		}
		if got := tm.Peek(); got.Minute() != 45 || got.Second() != 40 {
			t.Errorf("点分钟 45 应把秒对齐到 40：tm=%v", got)
		}
		if !mtiExpanded(tt, "开始时间") {
			t.Error("有秒列时点分钟应保持打开")
		}
	})

	t.Run("seconds-ignored-without-show-second", func(t *testing.T) {
		tm := ui.NewSignal(base)
		secCalls := 0
		tt := t12Build(t, tm, ant.TimeInputHideDisabledOptions(),
			ant.TimeInputDisabledHours(func() []int { return []int{0} }),
			ant.TimeInputDisabledMinutes(func(int) []int { return []int{0} }),
			ant.TimeInputDisabledSeconds(func(int, int) []int {
				secCalls++
				return t12DisabledAll(59)
			}))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		if len(t12Names(t, tt, "HH")) != 23 {
			t.Errorf("小时应只剩 23 项（0 被隐藏），got %d", len(t12Names(t, tt, "HH")))
		}
		if len(t12Names(t, tt, "MM")) != 59 {
			t.Errorf("分钟应只剩 59 项（0 被隐藏），got %d", len(t12Names(t, tt, "MM")))
		}
		if _, ok := fxNamedVisible(tt, "SS"); ok {
			t.Error("未开 ShowSecond 不应出现 SS 列")
		}
		if secCalls != 0 {
			t.Errorf("未开 ShowSecond 时秒回调不应被调用，calls=%d", secCalls)
		}
	})
}

// ---------- 5. 当前禁用值 / 对齐 / 外部同步 ----------

// TestUIUXTimeInputHideDisabledCurrentValueAndNormalize：当前值落在被隐藏的禁用
// 小时时保留原值、无选中行、活动项向下对齐；点可用分钟先把小时向下对齐到合法
// 组合再写；外部改 tm 后隐藏列表与选中 / 活动项同步。
func TestUIUXTimeInputHideDisabledCurrentValueAndNormalize(t *testing.T) {
	base := time.Date(2026, 11, 27, 3, 30, 0, 0, time.Local)

	t.Run("click-minute-aligns-hidden-hour", func(t *testing.T) {
		tm := ui.NewSignal(base)
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputHideDisabledOptions(),
			ant.TimeInputDisabledHours(func() []int { return t12DisabledAll(6) }),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		if sel := t12Selected(t, tt, "HH"); sel != "" {
			t.Errorf("当前 03 被隐藏，小时列不应有选中行，got %q", sel)
		}
		if f := t12Focused(t, tt, "HH"); f != "07" {
			t.Errorf("可见小时均 > 03 时应回绕到首个可见候选 07，got %q", f)
		}
		mtiClick(t, tt, "MM", "31")
		// 点分钟 31：小时 03 禁用 → 向下对齐无 ≤03 的可用候选 → 回绕到首个 07；
		// 分钟 31；提交关闭并回调一次。
		if got := tm.Peek(); got.Hour() != 7 || got.Minute() != 31 || fired != 1 {
			t.Fatalf("点分钟应把隐藏的 03 对齐到 07:31 并提交：tm=%v fired=%d", got, fired)
		}
		if mtiExpanded(tt, "开始时间") {
			t.Error("点分钟应关闭面板")
		}
		// 重新打开：07 选中，活动项 07；03 仍不出现。
		tixOpenPanel(t, tt, "开始时间")
		if t12Selected(t, tt, "HH") != "07" || t12Focused(t, tt, "HH") != "07" {
			t.Errorf("重开后应选中 / 聚焦 07：sel=%q focused=%q", t12Selected(t, tt, "HH"), t12Focused(t, tt, "HH"))
		}
		t12Has(t, tt, "HH", "03", false)
	})

	t.Run("keyboard-from-hidden-hour", func(t *testing.T) {
		tm := ui.NewSignal(base)
		tt := t12Build(t, tm, ant.TimeInputHideDisabledOptions(),
			ant.TimeInputDisabledHours(func() []int { return t12DisabledAll(6) }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		// ↑ 从 03（被隐藏）应在可见列表里取严格小于 03 的项（无 → 回绕 23），
		// 但 normalize 后 23 可用 → 写 23:30；验证键盘只走可见候选。
		t12Key(tt, ui.KeyUp)
		if got := tm.Peek(); got.Hour() != 23 {
			t.Errorf("↑ 从隐藏的 03 应回绕到可见的 23：tm=%v", got)
		}
	})

	t.Run("external-sync", func(t *testing.T) {
		tm := ui.NewSignal(base)
		tt := t12Build(t, tm, ant.TimeInputHideDisabledOptions(),
			ant.TimeInputDisabledHours(func() []int { return t12DisabledAll(6) }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		tm.Set(time.Date(2026, 11, 27, 15, 45, 0, 0, time.Local))
		tt.Frame()
		// 外部改到 15:45：小时列选中 15，分钟列选中 45，活动项跟随。
		if t12Selected(t, tt, "HH") != "15" || t12Focused(t, tt, "HH") != "15" {
			t.Errorf("外部改 tm 后应选中 / 聚焦 15：sel=%q focused=%q", t12Selected(t, tt, "HH"), t12Focused(t, tt, "HH"))
		}
		if t12Selected(t, tt, "MM") != "45" {
			t.Errorf("外部改 tm 后分钟应选中 45，got %q", t12Selected(t, tt, "MM"))
		}
	})
}

// ---------- 6. 全列禁用 / 空列 ----------

// TestUIUXTimeInputHideDisabledAllColumnsEmpty：整列被隐藏后列空：仍可聚焦的
// listbox、无 option、↑↓ / Home / End 无目标不 panic；点别的列 / Now / NeedConfirm
// 确定按旧规则 no-op / Disabled；点击空列不产生写入。
func TestUIUXTimeInputHideDisabledAllColumnsEmpty(t *testing.T) {
	base := time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local)

	t.Run("all-hours-empty-nonconfirm", func(t *testing.T) {
		tm := ui.NewSignal(base)
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputHideDisabledOptions(), ant.TimeInputShowNow(),
			ant.TimeInputDisabledHours(func() []int { return t12DisabledAll(23) }),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		if got := len(t12Names(t, tt, "HH")); got != 0 {
			t.Fatalf("小时全禁用并隐藏后列应为空，got %d 项：%v", got, t12Names(t, tt, "HH"))
		}
		col := t12Col(t, tt, "HH")
		if !col.Focused {
			t.Errorf("空的小时 listbox 仍应持有打开时的初始焦点：%+v", col)
		}
		// 空列上的 ↑↓ / Home / End / 点击都不应改值、不应 panic。
		for _, k := range []ui.Key{ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd} {
			t12Key(tt, k)
			if tm.Peek().Hour() != 14 {
				t.Fatalf("空小时列的 %v 不应改值：tm=%v", k, tm.Peek())
			}
		}
		tt.ClickAt(fxCenterOf(col))
		tt.Frame()
		if tm.Peek().Hour() != 14 || fired != 0 || !mtiExpanded(tt, "开始时间") {
			t.Errorf("点击空列不应写值 / 回调 / 关闭：tm=%v fired=%d open=%v", tm.Peek(), fired, mtiExpanded(tt, "开始时间"))
		}
		// 分钟列仍可用：点 31 → 小时对齐失败 → 不写、不回调、不关闭。
		mtiClick(t, tt, "MM", "31")
		if tm.Peek().Minute() != 30 || fired != 0 || !mtiExpanded(tt, "开始时间") {
			t.Errorf("小时整列无可用候选时点分钟应 no-op 且保持打开：tm=%v fired=%d open=%v", tm.Peek(), fired, mtiExpanded(tt, "开始时间"))
		}
		// Now：小时整列无可用候选 → 不写、不回调、不关闭。
		mtiClickButton(t, tt, "此刻")
		if tm.Peek().Hour() != 14 || fired != 0 || !mtiExpanded(tt, "开始时间") {
			t.Errorf("Now 在小时整列禁用时应 no-op 不关面板：tm=%v fired=%d open=%v", tm.Peek(), fired, mtiExpanded(tt, "开始时间"))
		}
	})

	t.Run("all-hours-empty-needconfirm", func(t *testing.T) {
		tm := ui.NewSignal(base)
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputHideDisabledOptions(), ant.TimeInputNeedConfirm(), ant.TimeInputShowNow(),
			ant.TimeInputDisabledHours(func() []int { return t12DisabledAll(23) }),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		if got := len(t12Names(t, tt, "HH")); got != 0 {
			t.Fatalf("小时全禁用并隐藏后列应为空，got %d", got)
		}
		// OK 保持 Disabled（草稿小时禁用）；点击空列 / 键盘无目标都不写。
		if ok := mtiButton(t, tt, "确定"); !ok.Disabled {
			t.Errorf("草稿小时整列禁用时「确定」应 Disabled：%+v", ok)
		}
		t12Key(tt, ui.KeyDown)
		t12Key(tt, ui.KeyHome)
		if tm.Peek().Hour() != 14 || fired != 0 {
			t.Errorf("空列键盘不应改值：tm=%v fired=%d", tm.Peek(), fired)
		}
		// 点分钟 31：草稿变为 [14,31]（小时仍禁用）→ OK 仍 Disabled，不写不关。
		mtiClick(t, tt, "MM", "31")
		if !mtiExpanded(tt, "开始时间") || tm.Peek().Minute() != 30 || fired != 0 {
			t.Errorf("NeedConfirm 点分钟应只改草稿不改 tm / 不关闭：tm=%v fired=%d open=%v", tm.Peek(), fired, mtiExpanded(tt, "开始时间"))
		}
		if ok := mtiButton(t, tt, "确定"); !ok.Disabled {
			t.Error("草稿小时仍禁用时「确定」应保持 Disabled")
		}
		// Now 在 NeedConfirm 下仍立即提交：小时整列禁用 → no-op 不关。
		mtiClickButton(t, tt, "此刻")
		if tm.Peek().Hour() != 14 || fired != 0 || !mtiExpanded(tt, "开始时间") {
			t.Errorf("NeedConfirm + Now 在小时整列禁用时应 no-op：tm=%v fired=%d open=%v", tm.Peek(), fired, mtiExpanded(tt, "开始时间"))
		}
	})

	t.Run("all-minutes-empty", func(t *testing.T) {
		tm := ui.NewSignal(base)
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputHideDisabledOptions(),
			ant.TimeInputDisabledMinutes(func(int) []int { return t12DisabledAll(59) }),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		if got := len(t12Names(t, tt, "MM")); got != 0 {
			t.Fatalf("分钟全禁用并隐藏后列应为空，got %d", got)
		}
		// 小时列仍可用：点 15 → 分钟对齐失败 → 不写、不回调、不关闭。
		mtiClick(t, tt, "HH", "15")
		if tm.Peek().Hour() != 14 || fired != 0 || !mtiExpanded(tt, "开始时间") {
			t.Errorf("分钟整列无可用候选时点小时应 no-op：tm=%v fired=%d open=%v", tm.Peek(), fired, mtiExpanded(tt, "开始时间"))
		}
	})

	t.Run("all-seconds-empty", func(t *testing.T) {
		tm := ui.NewSignal(base)
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputHideDisabledOptions(), ant.TimeInputShowSecond(),
			ant.TimeInputDisabledSeconds(func(int, int) []int { return t12DisabledAll(59) }),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		if got := len(t12Names(t, tt, "SS")); got != 0 {
			t.Fatalf("秒全禁用并隐藏后列应为空，got %d", got)
		}
		// 点分钟 31：秒对齐失败 → 不写、不回调、不关闭。
		mtiClick(t, tt, "MM", "31")
		if tm.Peek().Minute() != 30 || fired != 0 || !mtiExpanded(tt, "开始时间") {
			t.Errorf("秒整列无可用候选时点分钟应 no-op：tm=%v fired=%d open=%v", tm.Peek(), fired, mtiExpanded(tt, "开始时间"))
		}
	})
}

// ---------- 7. NeedConfirm / Now / 草稿动态重建 ----------

// TestUIUXTimeInputHideDisabledNeedConfirmAndNow：NeedConfirm 下隐藏列表随草稿
// 动态重建；当前禁用值 OK Disabled；键盘跳过并改草稿；OK 提交 / 取消丢弃；Now
// 立即写入且整列禁用时 no-op；外部改 tm 后草稿重新初始化并同步隐藏列表。
func TestUIUXTimeInputHideDisabledNeedConfirmAndNow(t *testing.T) {
	base := time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local)

	t.Run("draft-then-ok", func(t *testing.T) {
		tm := ui.NewSignal(base)
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputNeedConfirm(), ant.TimeInputHideDisabledOptions(),
			ant.TimeInputDisabledHours(func() []int { return []int{14} }),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		if ok := mtiButton(t, tt, "确定"); !ok.Disabled {
			t.Error("当前 14 被隐藏禁用时「确定」应 Disabled")
		}
		t12Has(t, tt, "HH", "14", false)
		if sel := t12Selected(t, tt, "HH"); sel != "" {
			t.Errorf("当前 14 隐藏时不应有选中行，got %q", sel)
		}
		if f := t12Focused(t, tt, "HH"); f != "13" {
			t.Errorf("活动项应为 13，got %q", f)
		}
		// ↓ 从 14（禁用）到 15：只改草稿，不写 tm、不回调、不关闭。
		t12Key(tt, ui.KeyDown)
		if tm.Peek().Hour() != 14 || fired != 0 || !mtiExpanded(tt, "开始时间") {
			t.Fatalf("NeedConfirm 键盘只应改草稿：tm=%v fired=%d open=%v", tm.Peek(), fired, mtiExpanded(tt, "开始时间"))
		}
		if sel := t12Selected(t, tt, "HH"); sel != "15" {
			t.Errorf("草稿应选中 15，got %q", sel)
		}
		if ok := mtiButton(t, tt, "确定"); ok.Disabled {
			t.Error("草稿 15:30 合法时「确定」应可用")
		}
		mtiClickButton(t, tt, "确定")
		tixWait(tt)
		if got := tm.Peek(); got.Hour() != 15 || got.Minute() != 30 || fired != 1 || mtiExpanded(tt, "开始时间") {
			t.Errorf("确定应提交 15:30 / fired 1 / 关闭：tm=%v fired=%d open=%v", got, fired, mtiExpanded(tt, "开始时间"))
		}
	})

	t.Run("cancel-discards-draft", func(t *testing.T) {
		tm := ui.NewSignal(base)
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputNeedConfirm(), ant.TimeInputHideDisabledOptions(),
			ant.TimeInputDisabledHours(func() []int { return []int{14} }),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		t12Key(tt, ui.KeyDown) // draft 15:30
		if t12Selected(t, tt, "HH") != "15" {
			t.Fatal("键盘后草稿应选中 15")
		}
		mtiClickButton(t, tt, "取消")
		tixWait(tt)
		if tm.Peek().Hour() != 14 || fired != 0 || mtiExpanded(tt, "开始时间") {
			t.Errorf("取消应丢弃草稿、不写不回调并关闭：tm=%v fired=%d open=%v", tm.Peek(), fired, mtiExpanded(tt, "开始时间"))
		}
		if !tt.HasText("14") || !tt.HasText("30") {
			t.Errorf("取消后字段仍应显示 14:30（24h 原生字段）")
		}
	})

	t.Run("now-immediate-and-noop", func(t *testing.T) {
		tm := ui.NewSignal(base)
		fired := 0
		// 先测整列禁用：Now no-op。
		allDisabled := true
		tt := t12Build(t, tm, ant.TimeInputNeedConfirm(), ant.TimeInputShowNow(),
			ant.TimeInputHideDisabledOptions(),
			ant.TimeInputDisabledHours(func() []int {
				if allDisabled {
					return t12DisabledAll(23)
				}
				return nil
			}),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		mtiClickButton(t, tt, "此刻")
		if tm.Peek().Hour() != 14 || fired != 0 || !mtiExpanded(tt, "开始时间") {
			t.Errorf("小时间全禁用时 Now 应 no-op：tm=%v fired=%d open=%v", tm.Peek(), fired, mtiExpanded(tt, "开始时间"))
		}
		// 放开禁用：NeedConfirm 下 Now 仍立即写入并关闭（草稿被丢弃）。
		allDisabled = false
		tt.Frame()
		before := time.Now()
		mtiClickButton(t, tt, "此刻")
		after := time.Now()
		tixWait(tt)
		got := tm.Peek()
		ok := got.Hour() == before.Hour() || got.Hour() == after.Hour()
		if !ok || got.Minute() != before.Minute() && got.Minute() != after.Minute() {
			t.Errorf("NeedConfirm + Now 应立即写入当前时刻：tm=%v before=%v after=%v", got, before, after)
		}
		if fired != 1 || mtiExpanded(tt, "开始时间") {
			t.Errorf("Now 应回调一次并关闭：fired=%d open=%v", fired, mtiExpanded(tt, "开始时间"))
		}
	})

	t.Run("external-tm-syncs-draft-and-hidden-list", func(t *testing.T) {
		tm := ui.NewSignal(base)
		tt := t12Build(t, tm, ant.TimeInputNeedConfirm(), ant.TimeInputHideDisabledOptions(),
			ant.TimeInputDisabledHours(func() []int { return []int{14} }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		tm.Set(time.Date(2026, 11, 27, 9, 5, 0, 0, time.Local))
		tt.Frame()
		if sel := t12Selected(t, tt, "HH"); sel != "09" {
			t.Errorf("外部改 tm 到 09:05 后草稿应重新初始化为 09，got %q", sel)
		}
		if t12Selected(t, tt, "MM") != "05" {
			t.Errorf("外部改 tm 后分钟应选中 05，got %q", t12Selected(t, tt, "MM"))
		}
		if ok := mtiButton(t, tt, "确定"); ok.Disabled {
			t.Error("外部改到合法 09:05 后「确定」应可用")
		}
		// 草稿有效：确定写回 09:05。
		mtiClickButton(t, tt, "确定")
		tixWait(tt)
		if got := tm.Peek(); got.Hour() != 9 || got.Minute() != 5 {
			t.Errorf("确定应提交 09:05，got %v", got)
		}
	})

	t.Run("combine-showsecond-steps", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputNeedConfirm(), ant.TimeInputHideDisabledOptions(),
			ant.TimeInputShowSecond(), ant.TimeInputSteps(1, 15, 10),
			ant.TimeInputDisabledHours(func() []int { return []int{14} }),
			ant.TimeInputDisabledMinutes(func(h int) []int {
				if h == 15 {
					return []int{30}
				}
				return nil
			}),
			ant.TimeInputDisabledSeconds(func(h, m int) []int {
				if h == 15 && m == 45 {
					return []int{0}
				}
				return nil
			}),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		if ok := mtiButton(t, tt, "确定"); !ok.Disabled {
			t.Error("初始 14:30:00（小时禁用、秒 00 禁用）时「确定」应 Disabled")
		}
		// ↓ 小时 14→15；分钟 30 在 15 点被禁用 → normalize 对齐 15；秒 00 在
		// 15:15? 注意 normalize 先分钟对齐为 15，再按 (15,15) 查秒：无禁用 → 秒
		// 00 保留。草稿 15:15:00 有效。
		t12Key(tt, ui.KeyDown)
		if sel := t12Selected(t, tt, "HH"); sel != "15" {
			t.Errorf("草稿小时应为 15，got %q", sel)
		}
		if got := tm.Peek(); got.Hour() != 14 {
			t.Errorf("NeedConfirm 下改小时不应写 tm，got %v", got)
		}
		if ok := mtiButton(t, tt, "确定"); ok.Disabled {
			t.Error("草稿 15:15:00 应对齐后有效，「确定」应可用")
		}
		mtiClickButton(t, tt, "确定")
		tixWait(tt)
		if got := tm.Peek(); got.Hour() != 15 || got.Minute() != 15 || got.Second() != 0 || fired != 1 {
			t.Errorf("确定应提交对齐后的 15:15:00：tm=%v fired=%d", got, fired)
		}
	})
}

// ---------- 8. reveal / ActiveDescendant 用可见列表 ----------

// TestUIUXTimeInputHideDisabledRevealAndActiveDescendant：隐藏分钟 0–44 后，可见
// 列表 45..59；当前 59 选中并滚入视口；↑↓ / Home / End 只在 45..59 循环；活动项
// 指向可见列表下标（不是原候选下标），读屏不再看到被隐藏项。
func TestUIUXTimeInputHideDisabledRevealAndActiveDescendant(t *testing.T) {
	tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 59, 0, 0, time.Local))
	tt := t12Build(t, tm, ant.TimeInputHideDisabledOptions(),
		ant.TimeInputDisabledMinutes(func(int) []int { return t12DisabledAll(44) }))
	defer tt.Close()
	tixOpenPanel(t, tt, "开始时间")
	if got := t12Names(t, tt, "MM"); strings.Join(got, ",") != "45,46,47,48,49,50,51,52,53,54,55,56,57,58,59" {
		t.Fatalf("分钟应只剩 45..59，got %v", got)
	}
	if sel := t12Selected(t, tt, "MM"); sel != "59" {
		t.Errorf("当前 59 应选中，got %q", sel)
	}
	if f := t12Focused(t, tt, "HH"); f != "14" {
		t.Errorf("初始焦点在小时列，活动项应 14，got %q", f)
	}
	// → 进分钟列：活动项应指向可见列表里的 59（若误用原候选下标会指向错误项）。
	t12Key(tt, ui.KeyRight)
	if f := t12Focused(t, tt, "MM"); f != "59" {
		t.Errorf("聚焦分钟列后 ActiveDescendant 应指向 59，got %q", f)
	}
	t12InView(t, tt, "MM", "59")
	// ↑ 从 59 → 58；↓ 回 59；Home → 45；End → 59；↓ 从 59 循环到 45。
	t12Key(tt, ui.KeyUp)
	if tm.Peek().Minute() != 58 {
		t.Fatalf("↑ 应到 58：tm=%v", tm.Peek())
	}
	t12Key(tt, ui.KeyDown)
	if tm.Peek().Minute() != 59 {
		t.Fatalf("↓ 应回 59：tm=%v", tm.Peek())
	}
	t12Key(tt, ui.KeyHome)
	if tm.Peek().Minute() != 45 {
		t.Fatalf("Home 应到 45：tm=%v", tm.Peek())
	}
	t12Key(tt, ui.KeyEnd)
	if tm.Peek().Minute() != 59 {
		t.Fatalf("End 应到 59：tm=%v", tm.Peek())
	}
	t12Key(tt, ui.KeyDown)
	if tm.Peek().Minute() != 45 {
		t.Fatalf("↓ 从 59 应循环到 45：tm=%v", tm.Peek())
	}
	if f := t12Focused(t, tt, "MM"); f != "45" {
		t.Errorf("循环后活动项应为 45，got %q", f)
	}
	for _, o := range t12ColOptions(t, tt, "MM") {
		if o.Disabled {
			t.Errorf("隐藏后分钟列不应暴露 AccessDisabled：%+v", o)
		}
	}
}

// ---------- 9. 12 小时制：面板列、顺序、标签映射、AM/PM 选择 ----------

// TestUIUXTimeInputUse12HoursPanelColumnsAndLabels：开启 12h 后面板为 HH(1–12)
// → MM → [SS] → AM/PM（AM/PM 最后）；小时列只含当前草稿半天、标签 h%12||12 补
// 零；0 点 / 12 点 / 23 点映射为 12 上午 / 12 下午 / 11 下午；Steps 候选按 0–23
// 生成再按半天过滤；AM/PM 文案默认取 Locale（上午 / 下午）；几何按列递增。
func TestUIUXTimeInputUse12HoursPanelColumnsAndLabels(t *testing.T) {
	t.Run("columns-order-and-labels", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 45, 0, time.Local))
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputShowSecond())
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		hh, mm, ss, ap := t12Col(t, tt, "HH"), t12Col(t, tt, "MM"), t12Col(t, tt, "SS"), t12Col(t, tt, "AM/PM")
		if !(hh.Bounds.X < mm.Bounds.X && mm.Bounds.X < ss.Bounds.X && ss.Bounds.X < ap.Bounds.X) {
			t.Errorf("列顺序应 HH < MM < SS < AM/PM：%+v %+v %+v %+v", hh.Bounds, mm.Bounds, ss.Bounds, ap.Bounds)
		}
		for _, c := range []ui.AccessInfo{hh, mm, ss, ap} {
			if c.Bounds.W <= 0 {
				t.Errorf("列宽应为正：%+v", c)
			}
			if c.Role != ui.RoleList {
				t.Errorf("列角色应为 listbox（平台 list）：%+v", c)
			}
		}
		if want := "12,01,02,03,04,05,06,07,08,09,10,11"; strings.Join(t12Names(t, tt, "HH"), ",") != want {
			t.Errorf("PM 半天小时列标签应为 %s，got %v", want, t12Names(t, tt, "HH"))
		}
		if len(t12Names(t, tt, "HH")) != 12 {
			t.Errorf("12h 小时列只应展示当前半天 12 项，got %d", len(t12Names(t, tt, "HH")))
		}
		if sel := t12Selected(t, tt, "HH"); sel != "02" {
			t.Errorf("14 点应映射为标签 02 并选中，got %q", sel)
		}
		if f := t12Focused(t, tt, "HH"); f != "02" {
			t.Errorf("活动项应为 02，got %q", f)
		}
		if names := t12Names(t, tt, "AM/PM"); strings.Join(names, ",") != "上午,下午" {
			t.Errorf("AM/PM 列文案应为 上午,下午，got %v", names)
		}
		if sel := t12Selected(t, tt, "AM/PM"); sel != "下午" {
			t.Errorf("14 点应选中 下午，got %q", sel)
		}
		if t12Selected(t, tt, "MM") != "30" {
			t.Errorf("分钟应选中 30，got %q", t12Selected(t, tt, "MM"))
		}
		if t12Selected(t, tt, "SS") != "45" {
			t.Errorf("秒应选中 45，got %q", t12Selected(t, tt, "SS"))
		}
		// AM/PM 列之后不应再有列（面板在窗口内）。
		if ap.Bounds.X+ap.Bounds.W > 640 {
			t.Errorf("AM/PM 列超出窗口：%+v", ap.Bounds)
		}
	})

	t.Run("midnight-noon-and-23", func(t *testing.T) {
		for _, c := range []struct {
			name   string
			h, m   int
			hour   string
			period string
		}{
			{"midnight", 0, 5, "12", "上午"},
			{"noon", 12, 5, "12", "下午"},
			{"23", 23, 5, "11", "下午"},
		} {
			tt := t12Build(t, ui.NewSignal(time.Date(2026, 11, 27, c.h, c.m, 0, 0, time.Local)), ant.TimeInputUse12Hours())
			tixOpenPanel(t, tt, "开始时间")
			if sel := t12Selected(t, tt, "HH"); sel != c.hour {
				t.Errorf("[%s] 小时选中=%q，want %q", c.name, sel, c.hour)
			}
			if sel := t12Selected(t, tt, "AM/PM"); sel != c.period {
				t.Errorf("[%s] AM/PM 选中=%q，want %q", c.name, sel, c.period)
			}
			tt.Close()
		}
	})

	t.Run("steps-filter-and-align", func(t *testing.T) {
		// 15:30 是小时步进候选（0,5,10,15,20）：PM 只剩 15/20 → 03/08。
		tm := ui.NewSignal(time.Date(2026, 11, 27, 15, 30, 0, 0, time.Local))
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputSteps(5, 5, 5))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		if got := t12Names(t, tt, "HH"); strings.Join(got, ",") != "03,08" {
			t.Errorf("Steps(5) + 15 点：PM 小时标签应为 03,08，got %v", got)
		}
		if sel := t12Selected(t, tt, "HH"); sel != "03" {
			t.Errorf("15 点应选中 03，got %q", sel)
		}
		if sel := t12Selected(t, tt, "AM/PM"); sel != "下午" {
			t.Errorf("应为 下午，got %q", sel)
		}
		if got := t12Names(t, tt, "MM"); strings.Join(got, ",") != "00,05,10,15,20,25,30,35,40,45,50,55" {
			t.Errorf("分钟步进 5 候选不符：%v", got)
		}
	})

	t.Run("steps-align-current-value-keeps-pm", func(t *testing.T) {
		// R13-01：14:30 + Steps(5,1,1) 当前是 PM；初始草稿先按当前值半天筛候选
		// （PM 15/20），向下不足则取该半天最小 15 → 面板显示 下午 并选中 03；
		// 字段仍显示原始 14 点 → 2 下午。点分钟 31 → 写 15:31（绝不写 10:31）。
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputSteps(5, 1, 1), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 2 下午") {
			t.Errorf("字段应显示原始 14 点的 12h 形式（2 下午），got %q", name)
		}
		tixOpenPanel(t, tt, "开始时间")
		if got := t12Names(t, tt, "HH"); strings.Join(got, ",") != "03,08" {
			t.Errorf("保持 PM 半天后小时列应为 03,08（15/20），got %v", got)
		}
		if sel := t12Selected(t, tt, "HH"); sel != "03" {
			t.Errorf("小时列应选中 03（15），got %q", sel)
		}
		if sel := t12Selected(t, tt, "AM/PM"); sel != "下午" {
			t.Errorf("AM/PM 应选中 下午（保持当前半天），got %q", sel)
		}
		mtiClick(t, tt, "MM", "31")
		if got := tm.Peek(); got.Hour() != 15 || got.Minute() != 31 || fired != 1 {
			t.Errorf("点分钟 31 应写 15:31（不能静默翻成 10:31）：tm=%v fired=%d", got, fired)
		}
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 3 下午") {
			t.Errorf("写 15:31 后字段应显示 3 下午（与面板同半天），got %q", name)
		}
		// 12h 下末列是 AM/PM，点分钟只更新不关闭；点已选中的 下午 才关闭。
		if !mtiExpanded(tt, "开始时间") {
			t.Error("12h 下点分钟应保持打开")
		}
		mtiClick(t, tt, "AM/PM", "下午")
		tixWait(tt)
		if mtiExpanded(tt, "开始时间") {
			t.Error("点 AM/PM（12h 末列）应提交关闭")
		}
	})
}

// ---------- 10. 12 小时制：AM/PM 点击 / 键盘 ----------

// TestUIUXTimeInputUse12HoursMeridiemClicksAndKeyboard：点击 AM/PM 按 ±12 切换
// 小时并保持分 / 秒，非 NeedConfirm 下作为最后一列提交关闭（同半天点击不改值
// 也关闭、不回调）；键盘 →→ 进入 AM/PM 列后 ↑↓ 切换、Home/End 首末可用半天、
// Enter 关闭、← 返回前一列；小时列 ↑↓ 只在本半天内循环。
func TestUIUXTimeInputUse12HoursMeridiemClicksAndKeyboard(t *testing.T) {
	t.Run("click-switch-and-close", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		mtiClick(t, tt, "AM/PM", "上午")
		if got := tm.Peek(); got.Hour() != 2 || got.Minute() != 30 || fired != 1 {
			t.Fatalf("点击 上午 应把 14:30 切成 02:30 并回调一次：tm=%v fired=%d", got, fired)
		}
		if mtiExpanded(tt, "开始时间") {
			t.Error("非 NeedConfirm 下点 AM/PM（最后一列）应提交并关闭")
		}
		tixOpenPanel(t, tt, "开始时间")
		if sel := t12Selected(t, tt, "AM/PM"); sel != "上午" {
			t.Errorf("重开应选中 上午，got %q", sel)
		}
		mtiClick(t, tt, "AM/PM", "下午")
		if got := tm.Peek(); got.Hour() != 14 || got.Minute() != 30 || fired != 2 {
			t.Errorf("再点 下午 应回到 14:30：tm=%v fired=%d", got, fired)
		}
		// 点已选中的半天：不改值、不回调，仍关闭。
		tixOpenPanel(t, tt, "开始时间")
		mtiClick(t, tt, "AM/PM", "下午")
		if got := tm.Peek(); got.Hour() != 14 || fired != 2 {
			t.Errorf("点已选中半天不应改值 / 回调：tm=%v fired=%d", got, fired)
		}
		if mtiExpanded(tt, "开始时间") {
			t.Error("点已选中半天仍应关闭面板")
		}
	})

	t.Run("23-to-11-am", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 23, 40, 0, 0, time.Local))
		tt := t12Build(t, tm, ant.TimeInputUse12Hours())
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		mtiClick(t, tt, "AM/PM", "上午")
		if got := tm.Peek(); got.Hour() != 11 || got.Minute() != 40 {
			t.Errorf("23:40 点 上午 应得 11:40：tm=%v", got)
		}
	})

	t.Run("keyboard-toggle-and-edges", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
		tt := t12Build(t, tm, ant.TimeInputUse12Hours())
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		// 初始焦点 HH（选中 02）；→ MM；→ AM/PM（选中 下午）。
		t12Key(tt, ui.KeyRight)
		if f := t12Focused(t, tt, "MM"); f != "30" {
			t.Fatalf("→ 应进入 MM 并聚焦 30，got %q", f)
		}
		t12Key(tt, ui.KeyRight)
		if f := t12Focused(t, tt, "AM/PM"); f != "下午" {
			t.Fatalf("→ 应进入 AM/PM 并聚焦 下午，got %q", f)
		}
		// ↑ 切到 AM：tm 02:30，保持打开；小时列改为 AM 半天并选中 02。
		t12Key(tt, ui.KeyUp)
		if got := tm.Peek(); got.Hour() != 2 || got.Minute() != 30 {
			t.Fatalf("↑ 应把 14:30 切到 02:30：tm=%v", got)
		}
		if !mtiExpanded(tt, "开始时间") {
			t.Error("键盘切 AM/PM 应保持面板打开")
		}
		if sel := t12Selected(t, tt, "AM/PM"); sel != "上午" {
			t.Errorf("AM/PM 应选中 上午，got %q", sel)
		}
		if got := t12Names(t, tt, "HH"); strings.Join(got, ",") != "12,01,02,03,04,05,06,07,08,09,10,11" || t12Selected(t, tt, "HH") != "02" {
			t.Errorf("切到 AM 后小时列应显示 AM 半天并选中 02：%v sel=%q", got, t12Selected(t, tt, "HH"))
		}
		// ↓ 回 PM 14:30；Home 到 AM 02:30；End 到 PM 14:30。
		t12Key(tt, ui.KeyDown)
		if tm.Peek().Hour() != 14 {
			t.Fatalf("↓ 应回 14:30：tm=%v", tm.Peek())
		}
		t12Key(tt, ui.KeyHome)
		if tm.Peek().Hour() != 2 {
			t.Fatalf("Home 应到首个（唯一）半天 AM → 02:30：tm=%v", tm.Peek())
		}
		t12Key(tt, ui.KeyEnd)
		if tm.Peek().Hour() != 14 {
			t.Fatalf("End 应到末个半天 PM → 14:30：tm=%v", tm.Peek())
		}
		// ← 从 AM/PM 回 MM；→ 回 AM/PM；Enter 在最后一列关闭。
		t12Key(tt, ui.KeyLeft)
		if f := t12Focused(t, tt, "MM"); f != "30" {
			t.Fatalf("← 应从 AM/PM 回 MM，got %q", f)
		}
		t12Key(tt, ui.KeyRight)
		if f := t12Focused(t, tt, "AM/PM"); f != "下午" {
			t.Fatalf("→ 应回到 AM/PM，got %q", f)
		}
		t12Key(tt, ui.KeyEnter)
		if mtiExpanded(tt, "开始时间") {
			t.Error("Enter 在最后一列（AM/PM）应关闭面板")
		}
	})

	t.Run("hour-column-steps-within-half", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 7, 30, 0, 0, time.Local))
		tt := t12Build(t, tm, ant.TimeInputUse12Hours())
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		// 面板小时列是 listbox：↓ 取下一项（7→8→9→10→11），↑ 取上一项且首尾
		// 循环（12 AM ↑ → 11 AM）；不跨半天。
		for i := 0; i < 4; i++ {
			t12Key(tt, ui.KeyDown) // 8, 9, 10, 11
		}
		if tm.Peek().Hour() != 11 {
			t.Fatalf("应为 11 AM：tm=%v", tm.Peek())
		}
		if got := t12Selected(t, tt, "HH"); got != "11" {
			t.Errorf("11 AM 应选中 11，got %q", got)
		}
		t12Key(tt, ui.KeyDown)
		if got := tm.Peek(); got.Hour() != 0 || got.Minute() != 30 {
			t.Fatalf("11 AM ↓ 应在半天内回到 12 AM（0 点）：tm=%v", got)
		}
		if sel := t12Selected(t, tt, "HH"); sel != "12" || t12Selected(t, tt, "AM/PM") != "上午" {
			t.Errorf("回绕到 0 点应选中 12 / 上午：hour=%q ap=%q", sel, t12Selected(t, tt, "AM/PM"))
		}
		t12Key(tt, ui.KeyUp)
		if tm.Peek().Hour() != 11 {
			t.Errorf("12 AM ↑ 应循环到 11 AM：tm=%v", tm.Peek())
		}
		t12Key(tt, ui.KeyDown)
		t12Key(tt, ui.KeyDown)
		if tm.Peek().Hour() != 1 {
			t.Errorf("12 AM ↓ 应到 1 AM：tm=%v", tm.Peek())
		}
	})
}

// ---------- 11. 12 小时制：禁用时段 / AM/PM Disabled / 24h 回调参数 ----------

// TestUIUXTimeInputUse12HoursDisabledHoursAndMeridiemDisabled：disabledHours 返
// 回 0..23；某半天无可用小时时该 AM/PM 选项 Disabled、仍在列中（隐藏选项也不
// 隐藏它），点击无效、键盘跳过；disabledMinutes(hour) / disabledSeconds(hour,
// minute) 收到真实 24 小时值而不是显示小时；隐藏只移除小时列里的禁用项。
func TestUIUXTimeInputUse12HoursDisabledHoursAndMeridiemDisabled(t *testing.T) {
	base := time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local)

	t.Run("am-half-disabled-grey-and-blocked", func(t *testing.T) {
		tm := ui.NewSignal(base)
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(),
			ant.TimeInputDisabledHours(func() []int { return t12DisabledAll(11) }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		if sel := t12Selected(t, tt, "HH"); sel != "02" {
			t.Errorf("当前 14 点应选中 02，got %q", sel)
		}
		if o := t12Opt(t, tt, "AM/PM", "上午"); !o.Disabled {
			t.Errorf("AM 半天全部小时禁用时 上午 应 Disabled：%+v", o)
		}
		if o := t12Opt(t, tt, "AM/PM", "下午"); o.Disabled {
			t.Errorf("PM 仍有可用小时，下午 不应 Disabled：%+v", o)
		}
		if o := t12Opt(t, tt, "AM/PM", "上午"); o.Selected || o.Bounds.W <= 0 {
			t.Errorf("上午 应仍在列中且不选中：%+v", o)
		}
		// 点 上午：禁用无效，不改值、不回调、不关闭。
		fired := 0
		_ = fired
		mtiClick(t, tt, "AM/PM", "上午")
		if tm.Peek().Hour() != 14 || !mtiExpanded(tt, "开始时间") {
			t.Errorf("点禁用的 上午 应无效且不关闭：tm=%v open=%v", tm.Peek(), mtiExpanded(tt, "开始时间"))
		}
		// 键盘：→→ 到 AM/PM；Home/↑/↓ 都不能落到禁用的 AM 上。
		t12Key(tt, ui.KeyRight)
		t12Key(tt, ui.KeyRight)
		if f := t12Focused(t, tt, "AM/PM"); f != "下午" {
			t.Fatalf("应聚焦 下午，got %q", f)
		}
		for _, k := range []ui.Key{ui.KeyHome, ui.KeyUp, ui.KeyDown} {
			t12Key(tt, k)
			if tm.Peek().Hour() != 14 {
				t.Fatalf("AM 禁用时 %v 不应切到 AM：tm=%v", k, tm.Peek())
			}
		}
		// End 取末个可用半天（PM，已选中）→ 不变。
		t12Key(tt, ui.KeyEnd)
		if tm.Peek().Hour() != 14 {
			t.Errorf("End 到已选中的 PM 不应改值：tm=%v", tm.Peek())
		}
	})

	t.Run("disabled-minutes-seconds-get-24h-hour", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 45, 0, time.Local))
		var seenMin, seenSecH, seenSecM []int
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputShowSecond(),
			ant.TimeInputDisabledMinutes(func(h int) []int {
				seenMin = append(seenMin, h)
				return nil
			}),
			ant.TimeInputDisabledSeconds(func(h, m int) []int {
				seenSecH = append(seenSecH, h)
				seenSecM = append(seenSecM, m)
				return nil
			}))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		has := func(xs []int, v int) bool {
			for _, x := range xs {
				if x == v {
					return true
				}
			}
			return false
		}
		if len(seenMin) == 0 || !has(seenMin, 14) {
			t.Errorf("disabledMinutes 应收到真实 24h 小时 14，got %v", seenMin)
		}
		for _, h := range seenMin {
			if h < 0 || h > 23 {
				t.Errorf("disabledMinutes 小时参数越界：%d", h)
			}
		}
		if len(seenSecH) == 0 || !has(seenSecH, 14) || !has(seenSecM, 30) {
			t.Errorf("disabledSeconds 应收到 (14,30)，got h=%v m=%v", seenSecH, seenSecM)
		}
		// 点小时 03（PM 15）：级联重读应传 15。
		mtiClick(t, tt, "HH", "03")
		if got := tm.Peek(); got.Hour() != 15 {
			t.Fatalf("点 03（PM）应写 15 点：tm=%v", got)
		}
		if !has(seenMin, 15) {
			t.Errorf("点 03 后 disabledMinutes 应收到 15（不是显示 03），got %v", seenMin)
		}
		for _, h := range seenMin {
			if h == 3 {
				t.Errorf("disabledMinutes 不应收到显示小时 3：%v", seenMin)
			}
		}
	})

	t.Run("hide-keeps-am-pm-visible", func(t *testing.T) {
		tm := ui.NewSignal(base)
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputHideDisabledOptions(),
			ant.TimeInputDisabledHours(func() []int { return append(t12DisabledAll(11), 14) }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		// 只隐藏小时列里的禁用项：PM 的 14（标签 02）消失，剩 11 项；AM 半天
		// 本来就不展示（小时列只含当前 PM 半天）。
		want := "12,01,03,04,05,06,07,08,09,10,11"
		if got := t12Names(t, tt, "HH"); strings.Join(got, ",") != want {
			t.Errorf("hide + 12h 小时列应为 %s，got %v", want, got)
		}
		if sel := t12Selected(t, tt, "HH"); sel != "" {
			t.Errorf("当前 14 被隐藏后小时列不应有选中行，got %q", sel)
		}
		if f := t12Focused(t, tt, "HH"); f != "01" {
			t.Errorf("活动项应向下落到 13 的标签 01，got %q", f)
		}
		if names := t12Names(t, tt, "AM/PM"); strings.Join(names, ",") != "上午,下午" {
			t.Errorf("hide 不应隐藏 AM/PM 列：%v", names)
		}
		if o := t12Opt(t, tt, "AM/PM", "上午"); !o.Disabled {
			t.Errorf("AM 半天无可用小时时 上午 应仍可见并 Disabled：%+v", o)
		}
		if o := t12Opt(t, tt, "AM/PM", "下午"); o.Disabled || !o.Selected {
			t.Errorf("下午 应选中且可用：%+v", o)
		}
	})

	t.Run("empty-current-half-switch-by-meridiem", func(t *testing.T) {
		// PM 全部禁用、AM 可用；当前 14:30（PM）→ 小时列为空，PM 置灰，AM
		// 可点；点 AM 把 14:30 切成 02:30（AM 合法）并关闭。
		tm := ui.NewSignal(base)
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputHideDisabledOptions(),
			ant.TimeInputDisabledHours(func() []int { return t12DisabledAll(23, 0, 1, 2, 3) }),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		if got := t12Names(t, tt, "HH"); len(got) != 0 {
			t.Errorf("当前 PM 半天全禁用并隐藏后小时列应为空，got %v", got)
		}
		if o := t12Opt(t, tt, "AM/PM", "下午"); !o.Disabled || !o.Selected {
			t.Errorf("下午 应选中且 Disabled：%+v", o)
		}
		if o := t12Opt(t, tt, "AM/PM", "上午"); o.Disabled {
			t.Errorf("上午（0..3 可用）不应 Disabled：%+v", o)
		}
		mtiClick(t, tt, "AM/PM", "上午")
		if got := tm.Peek(); got.Hour() != 2 || got.Minute() != 30 || fired != 1 {
			t.Errorf("点 上午 应写 02:30：tm=%v fired=%d", got, fired)
		}
		if mtiExpanded(tt, "开始时间") {
			t.Error("点 AM/PM 应提交关闭")
		}
	})
}

// ---------- 12. 12 小时制：Steps / ShowSecond 全组合 ----------

// TestUIUXTimeInputUse12HoursStepsAndShowSecond：四列（HH / MM / SS / AM/PM）下
// 各列步进候选、对齐、点击流程（小时 / 分钟 / AM/PM 保持打开或按末列规则，秒
// 提交关闭）；当前值不在步进候选时按旧规则向下对齐，12h 标签与半天同对齐值。
func TestUIUXTimeInputUse12HoursStepsAndShowSecond(t *testing.T) {
	tm := ui.NewSignal(time.Date(2026, 11, 27, 15, 30, 45, 0, time.Local))
	fired := 0
	tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputShowSecond(), ant.TimeInputSteps(5, 15, 10),
		ant.OnChange(func() { fired++ }))
	defer tt.Close()
	tixOpenPanel(t, tt, "开始时间")
	if got := t12Names(t, tt, "HH"); strings.Join(got, ",") != "03,08" {
		t.Errorf("PM 步进 5 小时标签应为 03,08，got %v", got)
	}
	if sel := t12Selected(t, tt, "HH"); sel != "03" {
		t.Errorf("15 点应选中 03，got %q", sel)
	}
	if sel := t12Selected(t, tt, "AM/PM"); sel != "下午" {
		t.Errorf("应为 下午，got %q", sel)
	}
	if got := t12Names(t, tt, "MM"); strings.Join(got, ",") != "00,15,30,45" {
		t.Errorf("分钟步进 15 候选不符：%v", got)
	}
	if got := t12Names(t, tt, "SS"); strings.Join(got, ",") != "00,10,20,30,40,50" {
		t.Errorf("秒步进 10 候选不符：%v", got)
	}
	if sel := t12Selected(t, tt, "SS"); sel != "40" {
		t.Errorf("当前 45 秒应向下对齐并选中 40，got %q", sel)
	}
	// 几何：四列 X 递增，AM/PM 最后。
	hh, mm, ss, ap := t12Col(t, tt, "HH"), t12Col(t, tt, "MM"), t12Col(t, tt, "SS"), t12Col(t, tt, "AM/PM")
	if !(hh.Bounds.X < mm.Bounds.X && mm.Bounds.X < ss.Bounds.X && ss.Bounds.X < ap.Bounds.X) {
		t.Errorf("四列应 HH<MM<SS<AM/PM：%+v %+v %+v %+v", hh.Bounds, mm.Bounds, ss.Bounds, ap.Bounds)
	}
	// 点小时 08（PM 20）：秒仍对齐 40 → 20:30:40，保持打开。
	mtiClick(t, tt, "HH", "08")
	if got := tm.Peek(); got.Hour() != 20 || got.Minute() != 30 || got.Second() != 40 || fired != 1 {
		t.Fatalf("点 08 应写 20:30:40：tm=%v fired=%d", got, fired)
	}
	if !mtiExpanded(tt, "开始时间") {
		t.Error("四列下点小时应保持打开")
	}
	if sel := t12Selected(t, tt, "HH"); sel != "08" {
		t.Errorf("点 08 后小时列应选中 08，got %q", sel)
	}
	// 点分钟 45：秒保持 40 → 20:45:40，保持打开。
	mtiClick(t, tt, "MM", "45")
	if got := tm.Peek(); got.Hour() != 20 || got.Minute() != 45 || got.Second() != 40 || fired != 2 {
		t.Fatalf("点分钟 45 应写 20:45:40：tm=%v fired=%d", got, fired)
	}
	if !mtiExpanded(tt, "开始时间") {
		t.Error("四列下点分钟应保持打开")
	}
	// 点秒 30：12h 的末列是 AM/PM，秒列只更新不关闭 → 20:45:30，面板保持打开。
	mtiClick(t, tt, "SS", "30")
	if got := tm.Peek(); got.Hour() != 20 || got.Minute() != 45 || got.Second() != 30 || fired != 3 {
		t.Errorf("点秒 30 应提交 20:45:30：tm=%v fired=%d", got, fired)
	}
	if !mtiExpanded(tt, "开始时间") {
		t.Error("12h 下点秒（非末列）应保持打开")
	}
	if sel := t12Selected(t, tt, "SS"); sel != "30" {
		t.Errorf("点秒后应选中 30，got %q", sel)
	}
	// 点 AM/PM（12h 真正的末列，已选中的 下午）：不改值、不回调，提交并关闭。
	mtiClick(t, tt, "AM/PM", "下午")
	tixWait(tt)
	if got := tm.Peek(); got.Hour() != 20 || got.Minute() != 45 || got.Second() != 30 || fired != 3 {
		t.Errorf("点已选中 AM/PM 不应改值：tm=%v fired=%d", got, fired)
	}
	if mtiExpanded(tt, "开始时间") {
		t.Error("点 AM/PM（12h 末列）应关闭")
	}
}

// ---------- 13. 12 小时制 + NeedConfirm 草稿 ----------

// TestUIUXTimeInputUse12HoursNeedConfirmDraft：AM/PM 点击 / 键盘只改草稿（tm 不
// 写、不回调、不关闭），OK 才按草稿写回；取消 / Esc 丢弃；Enter 在 AM/PM 列
// 聚焦 OK；草稿小时切半天后小时列过滤随之重建；外部 tm 变化重新初始化草稿；
// 半天禁用的选项不可选；OK 提交后字段按 12h 显示新值。
func TestUIUXTimeInputUse12HoursNeedConfirmDraft(t *testing.T) {
	t.Run("click-switch-draft-then-ok", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputNeedConfirm(), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		mtiClick(t, tt, "AM/PM", "上午")
		if tm.Peek().Hour() != 14 || fired != 0 || !mtiExpanded(tt, "开始时间") {
			t.Fatalf("NeedConfirm 点 上午 只应改草稿：tm=%v fired=%d open=%v", tm.Peek(), fired, mtiExpanded(tt, "开始时间"))
		}
		if sel := t12Selected(t, tt, "AM/PM"); sel != "上午" {
			t.Errorf("草稿应选中 上午，got %q", sel)
		}
		// 草稿小时 2（AM）：小时列应重建为 AM 半天并选中 02。
		if got := t12Names(t, tt, "HH"); strings.Join(got, ",") != "12,01,02,03,04,05,06,07,08,09,10,11" || t12Selected(t, tt, "HH") != "02" {
			t.Errorf("草稿切到 AM 后小时列应为 AM 并选中 02：%v sel=%q", got, t12Selected(t, tt, "HH"))
		}
		if ok := mtiButton(t, tt, "确定"); ok.Disabled {
			t.Error("草稿 02:30 合法时「确定」应可用")
		}
		mtiClickButton(t, tt, "确定")
		tixWait(tt)
		if got := tm.Peek(); got.Hour() != 2 || got.Minute() != 30 || fired != 1 || mtiExpanded(tt, "开始时间") {
			t.Errorf("确定应提交 02:30 / fired 1 / 关闭：tm=%v fired=%d open=%v", got, fired, mtiExpanded(tt, "开始时间"))
		}
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 2 上午") {
			t.Errorf("提交后 12h 字段应显示 2 上午，got %q", name)
		}
	})

	t.Run("cancel-discards-meridiem-draft", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 2, 30, 0, 0, time.Local))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputNeedConfirm(), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		mtiClick(t, tt, "AM/PM", "下午")
		if tm.Peek().Hour() != 2 || t12Selected(t, tt, "AM/PM") != "下午" {
			t.Fatalf("点 下午 后草稿应为 14:30、tm 仍 02:30：tm=%v sel=%q", tm.Peek().Hour(), t12Selected(t, tt, "AM/PM"))
		}
		mtiClickButton(t, tt, "取消")
		tixWait(tt)
		if tm.Peek().Hour() != 2 || fired != 0 || mtiExpanded(tt, "开始时间") {
			t.Errorf("取消应丢弃草稿：tm=%v fired=%d open=%v", tm.Peek(), fired, mtiExpanded(tt, "开始时间"))
		}
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 2 上午") {
			t.Errorf("取消后字段应仍显示 2 上午，got %q", name)
		}
	})

	t.Run("keyboard-enter-focuses-ok", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputNeedConfirm(), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		t12Key(tt, ui.KeyRight)
		t12Key(tt, ui.KeyRight)
		if f := t12Focused(t, tt, "AM/PM"); f != "下午" {
			t.Fatalf("应聚焦 下午，got %q", f)
		}
		t12Key(tt, ui.KeyUp) // 草稿 02:30
		if tm.Peek().Hour() != 14 || fired != 0 {
			t.Fatalf("↑ 只应改草稿：tm=%v fired=%d", tm.Peek(), fired)
		}
		t12Key(tt, ui.KeyEnter)
		if ok := mtiButton(t, tt, "确定"); !ok.Focused {
			t.Errorf("AM/PM 列 Enter 应把焦点移到「确定」：%+v", ok)
		}
		if tm.Peek().Hour() != 14 || !mtiExpanded(tt, "开始时间") {
			t.Errorf("聚焦确定不应提交或关闭：tm=%v open=%v", tm.Peek(), mtiExpanded(tt, "开始时间"))
		}
		tt.Key(0, ui.KeyEnter)
		tixWait(tt)
		if got := tm.Peek(); got.Hour() != 2 || got.Minute() != 30 || fired != 1 || mtiExpanded(tt, "开始时间") {
			t.Errorf("Enter 激活确定应提交草稿 02:30：tm=%v fired=%d open=%v", got, fired, mtiExpanded(tt, "开始时间"))
		}
	})

	t.Run("disabled-half-noop-and-ok-commit", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputNeedConfirm(),
			ant.TimeInputDisabledHours(func() []int { return t12DisabledAll(11) }),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		if ok := mtiButton(t, tt, "确定"); ok.Disabled {
			t.Error("初始 14:30 合法时「确定」应可用")
		}
		mtiClick(t, tt, "AM/PM", "上午")
		if tm.Peek().Hour() != 14 || t12Selected(t, tt, "AM/PM") != "下午" || !mtiExpanded(tt, "开始时间") {
			t.Errorf("点禁用的 上午 不应改草稿：tm=%v sel=%q open=%v", tm.Peek(), t12Selected(t, tt, "AM/PM"), mtiExpanded(tt, "开始时间"))
		}
		mtiClickButton(t, tt, "确定")
		tixWait(tt)
		if got := tm.Peek(); got.Hour() != 14 || fired != 0 || mtiExpanded(tt, "开始时间") {
			t.Errorf("确定提交未变值应关闭且不回调：tm=%v fired=%d open=%v", got, fired, mtiExpanded(tt, "开始时间"))
		}
	})

	t.Run("external-sync-draft-and-visible", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputNeedConfirm())
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		tm.Set(time.Date(2026, 11, 27, 9, 5, 0, 0, time.Local))
		tt.Frame()
		if t12Selected(t, tt, "HH") != "09" || t12Selected(t, tt, "AM/PM") != "上午" || t12Selected(t, tt, "MM") != "05" {
			t.Errorf("外部 09:05 后草稿应选中 09 / 上午 / 05：%q/%q/%q", t12Selected(t, tt, "HH"), t12Selected(t, tt, "AM/PM"), t12Selected(t, tt, "MM"))
		}
		mtiClickButton(t, tt, "确定")
		tixWait(tt)
		if got := tm.Peek(); got.Hour() != 9 || got.Minute() != 5 {
			t.Errorf("确定应提交外部值 09:05：tm=%v", got)
		}
	})
}

// ---------- 14. 12 小时制 + Now / ShowNow ----------

// TestUIUXTimeInputUse12HoursNowAndShowNow：ShowNow 页脚在 12h 面板中仍显示
// 「此刻」；Now 按真实当前时刻（location）写 24h 值、纳秒 0，12h 字段随即显示
// 对应 12h 文案；NeedConfirm 下仍立即写并关闭；Steps + ShowSecond 下按候选对齐；
// 小时间全禁用的极端情况按旧规则 no-op 不关闭。
func TestUIUXTimeInputUse12HoursNowAndShowNow(t *testing.T) {
	base := time.Date(2026, 11, 27, 14, 30, 45, 123456789, time.Local)

	t.Run("now-basic-and-field", func(t *testing.T) {
		tm := ui.NewSignal(base)
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputShowNow(), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		var before, after time.Time
		before = time.Now()
		mtiClickButton(t, tt, "此刻")
		after = time.Now()
		tixWait(tt)
		got := tm.Peek()
		if got.Nanosecond() != 0 {
			t.Errorf("Now 纳秒应归零，got %d", got.Nanosecond())
		}
		if got.Year() != base.Year() || got.Month() != base.Month() || got.Day() != base.Day() {
			t.Errorf("Now 应保留原日期：%v", got)
		}
		if got.Location() != base.Location() {
			t.Errorf("Now 应保留原 location：%v", got.Location())
		}
		ok := false
		for _, ref := range []time.Time{before, after} {
			if got.Hour() == ref.Hour() && got.Minute() == ref.Minute() && got.Second() == ref.Second() {
				ok = true
			}
		}
		if !ok {
			t.Errorf("Now 应写当前时刻（窗 [%v, %v]），got %v", before, after, got)
		}
		if fired != 1 || mtiExpanded(tt, "开始时间") {
			t.Errorf("Now 应回调一次并关闭：fired=%d open=%v", fired, mtiExpanded(tt, "开始时间"))
		}
		// 12h 字段应显示 got 对应的上午 / 下午与小时。
		h12 := (got.Hour()+11)%12 + 1
		wantPeriod := "上午"
		if got.Hour() >= 12 {
			wantPeriod = "下午"
		}
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, fmt.Sprintf("hours %d %s", h12, wantPeriod)) {
			t.Errorf("Now 后字段小时朗读名应含 %d %s，got %q", h12, wantPeriod, name)
		}
	})

	t.Run("needconfirm-now-immediate", func(t *testing.T) {
		tm := ui.NewSignal(base)
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputShowNow(), ant.TimeInputNeedConfirm(),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		mtiClickButton(t, tt, "此刻")
		tixWait(tt)
		if fired != 1 || mtiExpanded(tt, "开始时间") {
			t.Errorf("NeedConfirm + Now 应立即写、回调一次并关闭：fired=%d open=%v", fired, mtiExpanded(tt, "开始时间"))
		}
		if got := tm.Peek(); got.Nanosecond() != 0 {
			t.Errorf("Now 纳秒应为 0：%v", got)
		}
	})

	t.Run("steps-showsecond-align", func(t *testing.T) {
		tm := ui.NewSignal(base)
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputShowNow(), ant.TimeInputShowSecond(),
			ant.TimeInputSteps(5, 15, 10), ant.TimeInputNeedConfirm())
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		mtiClickButton(t, tt, "此刻")
		tixWait(tt)
		got := tm.Peek()
		if got.Minute()%15 != 0 || got.Second()%10 != 0 || got.Hour()%5 != 0 {
			t.Errorf("Now + Steps(5,15,10) 应按候选对齐：%v", got)
		}
		if got.Nanosecond() != 0 || got.Year() != base.Year() || got.Month() != base.Month() || got.Day() != base.Day() {
			t.Errorf("Now 应保留日期并清纳秒：%v", got)
		}
	})

	t.Run("all-hours-disabled-noop", func(t *testing.T) {
		tm := ui.NewSignal(base)
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputShowNow(), ant.TimeInputHideDisabledOptions(),
			ant.TimeInputDisabledHours(func() []int { return t12DisabledAll(23) }),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		if o := t12Opt(t, tt, "AM/PM", "上午"); !o.Disabled {
			t.Errorf("全部小时禁用时 上午 应 Disabled：%+v", o)
		}
		if o := t12Opt(t, tt, "AM/PM", "下午"); !o.Disabled {
			t.Errorf("全部小时禁用时 下午 应 Disabled：%+v", o)
		}
		mtiClickButton(t, tt, "此刻")
		if got := tm.Peek(); got.Hour() != 14 || fired != 0 || !mtiExpanded(tt, "开始时间") {
			t.Errorf("全部小时禁用时 Now 应 no-op 不关闭：tm=%v fired=%d open=%v", got, fired, mtiExpanded(tt, "开始时间"))
		}
	})
}

// ---------- 15. 12 小时制 + 隐藏禁用项 + NeedConfirm + Steps 全组合 ----------

// TestUIUXTimeInputUse12HoursHideDisabledCombined：12h + ShowSecond + Steps +
// HideDisabledOptions + NeedConfirm 全开：小时列过滤当前半天且移除禁用项（当前
// 禁用值无选中行、活动项向下对齐），AM/PM 仍两选项（禁用半天置灰不隐藏），OK
// 因草稿小时禁用而 Disabled；↓ 改草稿跳过禁用小时并级联对齐分钟 / 秒；OK 提交
// 后 tm 写回 24h 值、字段显示 12h。
func TestUIUXTimeInputUse12HoursHideDisabledCombined(t *testing.T) {
	tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 45, 0, time.Local))
	fired := 0
	tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputShowSecond(),
		ant.TimeInputSteps(1, 15, 10), ant.TimeInputHideDisabledOptions(), ant.TimeInputNeedConfirm(),
		ant.TimeInputDisabledHours(func() []int { return append(t12DisabledAll(11), 14) }),
		ant.TimeInputDisabledMinutes(func(h int) []int {
			if h == 15 {
				return []int{30}
			}
			return nil
		}),
		ant.TimeInputDisabledSeconds(func(h, m int) []int {
			if h == 15 && m == 45 {
				return []int{0}
			}
			return nil
		}),
		ant.OnChange(func() { fired++ }))
	defer tt.Close()
	tixOpenPanel(t, tt, "开始时间")
	// 小时列：PM 半天，14（标签 02）被隐藏 → 12,01,03..11 共 11 项；无选中行；
	// 活动项向下对齐到 13（标签 01）。AM/PM 列保持两项，上午 Disabled、下午选中。
	wantHH := "12,01,03,04,05,06,07,08,09,10,11"
	if got := t12Names(t, tt, "HH"); strings.Join(got, ",") != wantHH {
		t.Errorf("全组合小时列应为 %s，got %v", wantHH, got)
	}
	if sel := t12Selected(t, tt, "HH"); sel != "" {
		t.Errorf("当前 14 被隐藏后小时列不应有选中行，got %q", sel)
	}
	if f := t12Focused(t, tt, "HH"); f != "01" {
		t.Errorf("活动项应为 13 的标签 01，got %q", f)
	}
	if names := t12Names(t, tt, "AM/PM"); strings.Join(names, ",") != "上午,下午" {
		t.Errorf("AM/PM 应保持两项：%v", names)
	}
	if o := t12Opt(t, tt, "AM/PM", "上午"); !o.Disabled {
		t.Errorf("上午 应 Disabled：%+v", o)
	}
	if o := t12Opt(t, tt, "AM/PM", "下午"); o.Disabled || !o.Selected {
		t.Errorf("下午 应选中且可用：%+v", o)
	}
	// 分钟 / 秒候选与选中：分钟步进 15 → 00,15,30,45；当前草稿 30（未禁用）；
	// 秒步进 10，禁用 (15,45) 不影响当前 (14,30)：00..50，对齐 45→40 选中。
	if got := t12Names(t, tt, "MM"); strings.Join(got, ",") != "00,15,30,45" {
		t.Errorf("分钟候选不符：%v", got)
	}
	if sel := t12Selected(t, tt, "SS"); sel != "40" {
		t.Errorf("秒应选中 40，got %q", sel)
	}
	// 草稿小时 14 禁用 → OK Disabled。
	if ok := mtiButton(t, tt, "确定"); !ok.Disabled {
		t.Error("当前小时 14 被隐藏禁用时「确定」应 Disabled")
	}
	// ↓ 小时：14 → 15（跳过禁用 14 后的下一个 PM 候选）；15:30:40 中分钟 30
	// 在 15 点被禁用 → 对齐 15；秒 (15,15) 不禁用 → 保持 40。草稿 15:15:40。
	t12Key(tt, ui.KeyDown)
	if got := tm.Peek(); got.Hour() != 14 || fired != 0 || !mtiExpanded(tt, "开始时间") {
		t.Fatalf("NeedConfirm 下 ↓ 只应改草稿：tm=%v fired=%d open=%v", got, fired, mtiExpanded(tt, "开始时间"))
	}
	if sel := t12Selected(t, tt, "HH"); sel != "03" {
		t.Errorf("草稿 15 点应选中标签 03，got %q", sel)
	}
	if sel := t12Selected(t, tt, "MM"); sel != "15" {
		t.Errorf("草稿分钟应级联对齐到 15，got %q", sel)
	}
	// 活动项 / 选中：草稿 15:15:40，秒候选 (15,15) 无禁用 → 40 仍在候选并选中。
	if ok := mtiButton(t, tt, "确定"); ok.Disabled {
		t.Error("草稿 15:15:40 合法，「确定」应可用")
	}
	mtiClickButton(t, tt, "确定")
	tixWait(tt)
	if got := tm.Peek(); got.Hour() != 15 || got.Minute() != 15 || got.Second() != 40 || fired != 1 || mtiExpanded(tt, "开始时间") {
		t.Errorf("确定应提交 15:15:40 / fired 1 / 关闭：tm=%v fired=%d open=%v", got, fired, mtiExpanded(tt, "开始时间"))
	}
	if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 3 下午") {
		t.Errorf("提交后字段应显示 3 下午，got %q", name)
	}
}

// ---------- 16. 12 小时字段：显示映射、ShowSecond、几何与 ARIA ----------

// TestUIUXTimeInputUse12HoursFieldDisplayAndMapping：12h 字段显示 h:mm[:ss]
// 后接 AM/PM（h 1–12 不补零、分秒两位补零；0→12 上午、12→12 下午、23→11 下
// 午）；ShowSecond 决定是否显示秒段；默认 24h 仍是原生字段（无 AM/PM 段）；
// 分段从左到右排列、在控件内且不与时钟按钮重叠；读屏为 RoleStepper 并带当前
// 值与半天；控件外层 RoleGroup 带标签。
func TestUIUXTimeInputUse12HoursFieldDisplayAndMapping(t *testing.T) {
	t.Run("mapping-0-12-23", func(t *testing.T) {
		cases := []struct {
			name string
			h, m int
			want string
		}{
			{"midnight", 0, 5, "hours 12 上午"},
			{"noon", 12, 5, "hours 12 下午"},
			{"23", 23, 5, "hours 11 下午"},
		}
		for _, c := range cases {
			tm := ui.NewSignal(time.Date(2026, 11, 27, c.h, c.m, 9, 0, time.Local))
			tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputShowSecond())
			if got := t12FieldText(t, tt, "hours"); !strings.Contains(got, c.want) {
				t.Errorf("[%s] 小时朗读名应含 %q，got %q", c.name, c.want, got)
			}
			if got := t12FieldText(t, tt, "minutes"); !strings.Contains(got, "minutes 05") {
				t.Errorf("[%s] 分钟应为 05，got %q", c.name, got)
			}
			if got := t12FieldText(t, tt, "seconds"); !strings.Contains(got, "seconds 09") {
				t.Errorf("[%s] 秒应为 09，got %q", c.name, got)
			}
			period := "上午"
			if c.h >= 12 {
				period = "下午"
			}
			if got := t12FieldText(t, tt, "AM/PM"); !strings.Contains(got, "AM/PM "+period) {
				t.Errorf("[%s] AM/PM 分段应含 %q，got %q", c.name, period, got)
			}
			// 字段文本：小时不补零（"5" / "12"），分秒两位；不该出现 24h 文本。
			if c.h == 23 && (tt.HasText("23") || tt.HasText("下午") == false) {
				t.Errorf("[23] 字段应显示 11 与 下午，而不是 23")
			}
			tt.Close()
		}
	})

	t.Run("without-seconds-and-default-24h", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 45, 0, time.Local))
		tt := t12Build(t, tm, ant.TimeInputUse12Hours())
		if t12HasFieldSeg(tt, "seconds") {
			t.Error("未开 ShowSecond 时 12h 字段不应有秒段")
		}
		if !t12HasFieldSeg(tt, "hours") || !t12HasFieldSeg(tt, "minutes") || !t12HasFieldSeg(tt, "AM/PM") {
			t.Error("12h 字段应有 hours / minutes / AM/PM 三段")
		}
		if got := t12FieldText(t, tt, "hours"); !strings.Contains(got, "hours 2 下午") {
			t.Errorf("14:30 字段应显示 2 下午，got %q", got)
		}
		if !tt.HasText("30") || !tt.HasText("下午") {
			t.Error("字段应显示分钟 30 与 下午")
		}
		tt.Close()
		// 默认 24h：原生字段，无 AM/PM 段，不显示下午。
		tt24 := t12Build(t, ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local)))
		defer tt24.Close()
		if t12HasFieldSeg(tt24, "AM/PM") {
			t.Error("默认 24h 字段不应有 AM/PM 段")
		}
		if !tt24.HasText("14") || !tt24.HasText("30") || tt24.HasText("下午") {
			t.Error("默认 24h 字段应显示 14 与 30，且无下午文案")
		}
	})

	t.Run("geometry-and-aria", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 45, 0, time.Local))
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputShowSecond())
		defer tt.Close()
		hours, minutes, seconds, ampm := t12FieldSeg(t, tt, "hours"), t12FieldSeg(t, tt, "minutes"), t12FieldSeg(t, tt, "seconds"), t12FieldSeg(t, tt, "AM/PM")
		clock := mtiButton(t, tt, "开始时间")
		if !(hours.Bounds.X < minutes.Bounds.X && minutes.Bounds.X < seconds.Bounds.X && seconds.Bounds.X < ampm.Bounds.X) {
			t.Errorf("字段分段应从左到右 hours < minutes < seconds < AM/PM：%+v %+v %+v %+v", hours.Bounds, minutes.Bounds, seconds.Bounds, ampm.Bounds)
		}
		if ampm.Bounds.X+ampm.Bounds.W > clock.Bounds.X-1 {
			t.Errorf("AM/PM 段不应与时钟按钮重叠：apRight=%v clockX=%v", ampm.Bounds.X+ampm.Bounds.W, clock.Bounds.X)
		}
		// 外层 RoleGroup「开始时间」包含所有分段。
		grp, ok := tt.AccessByRole(ui.RoleGroup, "开始时间")
		if !ok || grp.Bounds.W <= 0 {
			t.Fatalf("字段外层应为 RoleGroup「开始时间」：%+v ok=%v", grp, ok)
		}
		for _, seg := range []ui.AccessInfo{hours, minutes, seconds, ampm} {
			if seg.Bounds.X < grp.Bounds.X || seg.Bounds.X+seg.Bounds.W > grp.Bounds.X+grp.Bounds.W {
				t.Errorf("分段 %q 超出字段外层：seg=%+v group=%+v", seg.Name, seg.Bounds, grp.Bounds)
			}
			if seg.Role != ui.RoleStepper {
				t.Errorf("分段 %q 应为 stepper：%+v", seg.Name, seg)
			}
			if seg.Bounds.H <= 0 || seg.Bounds.H >= grp.Bounds.H {
				t.Errorf("分段 %q 高度应小于外框且 >0：seg=%+v group=%+v", seg.Name, seg.Bounds, grp.Bounds)
			}
		}
	})
}

// ---------- 17. 12 小时字段：键入 / ↑↓ / 秒 / 零值 / 日期与纳秒 ----------

// TestUIUXTimeInputUse12HoursFieldEditing：键入小时（1–12，PM 加 12）、分钟 /
// 秒两位数字与自动换段；↑↓ 小时在当前半天 12→1…11 循环、分 / 秒按 60 循环；
// 保留日期 / location / 未展示的秒 / 纳秒；零值首次编辑以当天日期承载；字段不
// 套用 Steps / 禁用；无变化不回调。
func TestUIUXTimeInputUse12HoursFieldEditing(t *testing.T) {
	zone := time.FixedZone("UTC+8", 8*3600)

	t.Run("type-hours-minutes-preserve", func(t *testing.T) {
		base := time.Date(2030, 5, 6, 14, 30, 45, 123456789, zone)
		tm := ui.NewSignal(base)
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		t12ClickSeg(t, tt, "hours")
		t12Key(tt, ui.Key1) // 13:30:45 PM
		t12Key(tt, ui.Key1) // 23:30:45 PM，两位 → 自动去分钟
		got := tm.Peek()
		if got.Hour() != 23 || got.Minute() != 30 || got.Second() != 45 || got.Nanosecond() != 123456789 || fired != 2 {
			t.Fatalf("键入 11 在 PM 应得 23:30:45 并保留纳秒 / 两次回调：tm=%v nsec=%d fired=%d", got, got.Nanosecond(), fired)
		}
		if got.Year() != 2030 || got.Month() != 5 || got.Day() != 6 || got.Location() != zone {
			t.Errorf("字段编辑应保留日期与 location：%v loc=%v", got, got.Location())
		}
		if !t12FieldSeg(t, tt, "minutes").Focused {
			t.Error("键入两位小时后焦点应自动移到分钟段")
		}
		t12Key(tt, ui.Key4) // 23:04:45
		t12Key(tt, ui.Key5) // 23:45:45
		if got := tm.Peek(); got.Hour() != 23 || got.Minute() != 45 || got.Second() != 45 || fired != 4 {
			t.Errorf("键入 45 分钟应得 23:45:45：tm=%v fired=%d", got, fired)
		}
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 11 下午") {
			t.Errorf("字段小时应显示 11 下午，got %q", name)
		}
		// 未开秒列：分钟两位后不自动跳 AM/PM（无秒段），保持分钟。
		if !t12FieldSeg(t, tt, "minutes").Focused {
			t.Error("未开秒列时分钟两位后应保持分钟焦点")
		}
	})

	t.Run("hour-step-wrap-within-half", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 7, 30, 0, 0, time.Local))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		t12ClickSeg(t, tt, "hours")
		// ↑ 递增（字段语义）：7→8→...→11→12 AM→1 AM；↓ 递减并回绕。
		for i := 0; i < 3; i++ {
			t12Key(tt, ui.KeyUp) // 8, 9, 10
		}
		t12Key(tt, ui.KeyUp) // 11
		if tm.Peek().Hour() != 11 {
			t.Fatalf("↑ 应到 11 AM：tm=%v", tm.Peek())
		}
		t12Key(tt, ui.KeyUp) // 0（12 AM，半天内回绕）
		if tm.Peek().Hour() != 0 {
			t.Fatalf("11 AM ↑ 应在半天内回到 12 AM：tm=%v", tm.Peek())
		}
		t12Key(tt, ui.KeyUp) // 1 AM
		if tm.Peek().Hour() != 1 {
			t.Fatalf("12 AM ↑ 应到 1 AM：tm=%v", tm.Peek())
		}
		t12Key(tt, ui.KeyDown) // 0
		t12Key(tt, ui.KeyDown) // 11 AM
		if tm.Peek().Hour() != 11 {
			t.Fatalf("1 AM ↓ 应回 12 AM 再 ↓ 到 11 AM：tm=%v", tm.Peek())
		}
		if sel := t12FieldText(t, tt, "hours"); !strings.Contains(sel, "hours 11 上午") {
			t.Errorf("字段应显示 11 上午，got %q", sel)
		}
		if fired != 8 {
			t.Errorf("每次真实步进应回调一次（共 8 次），got %d", fired)
		}
	})

	t.Run("minutes-seconds-auto-advance", func(t *testing.T) {
		base := time.Date(2026, 11, 27, 14, 30, 45, 987654321, time.Local)
		tm := ui.NewSignal(base)
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputShowSecond(), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		t12ClickSeg(t, tt, "minutes")
		t12Key(tt, ui.Key0) // 分钟 0
		t12Key(tt, ui.Key7) // 分钟 07，两位 → 自动去秒
		if got := tm.Peek(); got.Minute() != 7 || got.Second() != 45 || got.Nanosecond() != 987654321 || fired != 2 {
			t.Fatalf("键入 07 分钟：tm=%v nsec=%d fired=%d", got, got.Nanosecond(), fired)
		}
		if !t12FieldSeg(t, tt, "seconds").Focused {
			t.Error("开启秒列时分钟两位后应自动移到秒段")
		}
		t12Key(tt, ui.Key3) // 秒 3
		t12Key(tt, ui.Key0) // 秒 30，两位 → 自动去 AM/PM
		if got := tm.Peek(); got.Second() != 30 || got.Minute() != 7 || got.Nanosecond() != 987654321 || fired != 4 {
			t.Fatalf("键入 30 秒应保留纳秒并两次回调：tm=%v nsec=%d fired=%d", got, got.Nanosecond(), fired)
		}
		if !t12FieldSeg(t, tt, "AM/PM").Focused {
			t.Error("秒两位后焦点应自动移到 AM/PM 段")
		}
		if name := t12FieldText(t, tt, "seconds"); !strings.Contains(name, "seconds 30") {
			t.Errorf("秒段应显示 30，got %q", name)
		}
	})

	t.Run("zero-value-carries-today", func(t *testing.T) {
		tm := ui.NewSignal(time.Time{})
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		if got := t12FieldText(t, tt, "hours"); !strings.Contains(got, "hours 12 上午") {
			t.Errorf("零值 12h 字段应显示 12 上午，got %q", got)
		}
		t12ClickSeg(t, tt, "hours")
		t12Key(tt, ui.Key1) // 01:00 今天
		t12Key(tt, ui.Key2) // 键入 "12" 在 AM → 0 点；自动去分钟
		t12Key(tt, ui.Key0) // 分钟 0（同值不回调）
		t12Key(tt, ui.Key5) // 分钟 05
		got := tm.Peek()
		now := time.Now()
		if got.Year() != now.Year() || got.Month() != now.Month() || got.Day() != now.Day() {
			t.Errorf("零值首次编辑应以当天日期承载：tm=%v today=%v", got, now)
		}
		if got.Hour() != 0 || got.Minute() != 5 || got.Second() != 0 || got.Nanosecond() != 0 {
			t.Errorf("应写为 00:05:00（秒 / 纳秒 0）：tm=%v nsec=%d", got, got.Nanosecond())
		}
		if got.Location() != time.Local {
			t.Errorf("零值字段编辑 location 应为 Local：%v", got.Location())
		}
		if fired != 3 {
			t.Errorf("真实变化 3 次（01:00、00:00、00:05），同值分钟 0 不回调：fired=%d", fired)
		}
	})

	t.Run("steps-and-disabled-do-not-block-field", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputSteps(5, 15, 10), ant.TimeInputShowSecond(),
			ant.TimeInputDisabledHours(func() []int { return t12DisabledAll(23) }))
		defer tt.Close()
		t12ClickSeg(t, tt, "hours")
		t12Key(tt, ui.KeyUp) // 15（候选）
		t12Key(tt, ui.KeyUp) // 16（不在 5 步进候选里，字段仍允许）
		if tm.Peek().Hour() != 16 {
			t.Fatalf("字段小时 ↑ 应忽略 Steps：tm=%v", tm.Peek())
		}
		t12ClickSeg(t, tt, "minutes")
		t12Key(tt, ui.KeyUp) // 31（不在 15 步进候选里）
		if got := tm.Peek(); got.Minute() != 31 || got.Hour() != 16 {
			t.Fatalf("字段分钟 ↑ 应忽略 Steps：tm=%v", got)
		}
	})

	t.Run("show-second-off-preserves-sec-nsec", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 45, 987654321, time.Local))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		t12ClickSeg(t, tt, "hours")
		t12Key(tt, ui.KeyUp) // 15:30:45.987...
		t12ClickSeg(t, tt, "minutes")
		t12Key(tt, ui.KeyUp) // 15:31:45.987...
		got := tm.Peek()
		if got.Hour() != 15 || got.Minute() != 31 || got.Second() != 45 || got.Nanosecond() != 987654321 || fired != 2 {
			t.Errorf("未开秒列字段编辑应保留原秒与纳秒：tm=%v nsec=%d fired=%d", got, got.Nanosecond(), fired)
		}
	})

	t.Run("no-change-no-callback", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		// 14 点是 PM 的 2 点：键入 02 结果仍是 14:30 → 不回调。
		t12ClickSeg(t, tt, "hours")
		t12Key(tt, ui.Key0)
		t12Key(tt, ui.Key2)
		if got := tm.Peek(); got.Hour() != 14 || fired != 0 {
			t.Errorf("键入与当前相同的 02（PM）不应改值 / 回调：tm=%v fired=%d", got, fired)
		}
		// 焦点已自动到分钟：↑/↓ 真实变化各回调一次。
		t12Key(tt, ui.KeyUp)   // 31
		t12Key(tt, ui.KeyDown) // 30
		if got := tm.Peek(); got.Minute() != 30 || fired != 2 {
			t.Errorf("↑/↓ 真实变化各应回调一次：tm=%v fired=%d", got, fired)
		}
	})
}

// ---------- 18. 12 小时字段：AM/PM 切换 / 字母 / ←→ / Tab ----------

// TestUIUXTimeInputUse12HoursFieldMeridiemAndKeyboard：点击 AM/PM 段即切换半天
// （±12、保持分 / 秒）；↑↓ / A / P 也可切换；←→ 在小时 → 分钟 →[秒 →] AM/PM
// 间移动（首尾不再移动）；Tab 依次经过各分段再到时钟按钮，可 Enter 打开面板。
func TestUIUXTimeInputUse12HoursFieldMeridiemAndKeyboard(t *testing.T) {
	t.Run("click-toggle", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 7, 30, 0, 0, time.Local))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		t12ClickSeg(t, tt, "AM/PM")
		if got := tm.Peek(); got.Hour() != 19 || got.Minute() != 30 || fired != 1 {
			t.Fatalf("点 AM/PM 应把 07:30 切到 19:30 并回调一次：tm=%v fired=%d", got, fired)
		}
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 7 下午") {
			t.Errorf("切换后字段应显示 7 下午，got %q", name)
		}
		if name := t12FieldText(t, tt, "AM/PM"); !strings.Contains(name, "AM/PM 下午") {
			t.Errorf("AM/PM 段应显示 下午，got %q", name)
		}
		t12ClickSeg(t, tt, "AM/PM")
		if got := tm.Peek(); got.Hour() != 7 || fired != 2 {
			t.Errorf("再点应回 07:30：tm=%v fired=%d", got, fired)
		}
	})

	t.Run("letters-and-arrows", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 7, 30, 0, 0, time.Local))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		t12ClickSeg(t, tt, "hours")
		t12Key(tt, ui.KeyRight) // 分钟
		if !t12FieldSeg(t, tt, "minutes").Focused {
			t.Fatal("→ 应从小时到分钟")
		}
		t12Key(tt, ui.KeyRight) // AM/PM
		if !t12FieldSeg(t, tt, "AM/PM").Focused {
			t.Fatal("→ 应从分钟到 AM/PM")
		}
		t12Key(tt, ui.KeyRight) // 末段 → 不动
		if !t12FieldSeg(t, tt, "AM/PM").Focused {
			t.Fatal("AM/PM 段 → 应保持不动")
		}
		t12Key(tt, ui.KeyP) // PM
		if tm.Peek().Hour() != 19 {
			t.Fatalf("键入 P 应切到 PM（19:30）：tm=%v", tm.Peek())
		}
		t12Key(tt, ui.KeyA) // AM
		if tm.Peek().Hour() != 7 {
			t.Fatalf("键入 A 应切到 AM（07:30）：tm=%v", tm.Peek())
		}
		t12Key(tt, ui.KeyUp) // 切到 PM
		if tm.Peek().Hour() != 19 {
			t.Fatalf("↑ 应切到 PM：tm=%v", tm.Peek())
		}
		t12Key(tt, ui.KeyDown) // 切回 AM
		if tm.Peek().Hour() != 7 {
			t.Fatalf("↓ 应切回 AM：tm=%v", tm.Peek())
		}
		t12Key(tt, ui.KeyLeft)
		if !t12FieldSeg(t, tt, "minutes").Focused {
			t.Fatal("← 应从 AM/PM 回分钟")
		}
		t12Key(tt, ui.KeyLeft)
		if !t12FieldSeg(t, tt, "hours").Focused {
			t.Fatal("← 应从分钟到小时")
		}
		t12Key(tt, ui.KeyLeft) // 首段 → 不动
		if !t12FieldSeg(t, tt, "hours").Focused {
			t.Fatal("小时段 ← 应保持不动")
		}
		if fired != 4 {
			t.Errorf("P、A、↑、↓ 各真实变化一次：fired=%d", fired)
		}
	})

	t.Run("tab-order-and-clock-enter", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputShowSecond())
		defer tt.Close()
		t12ClickSeg(t, tt, "hours")
		for _, part := range []string{"minutes", "seconds", "AM/PM"} {
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			if !t12FieldSeg(t, tt, part).Focused {
				t.Errorf("Tab 后焦点应在 %s 段，got hours=%v minutes=%v", part, t12FieldSeg(t, tt, "hours").Focused, t12FieldSeg(t, tt, "minutes").Focused)
			}
		}
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		clock := mtiButton(t, tt, "开始时间")
		if !clock.Focused {
			t.Errorf("Tab 从 AM/PM 应到时钟按钮，got %+v", clock)
		}
		if mtiExpanded(tt, "开始时间") {
			t.Error("仅聚焦时钟按钮不应打开面板")
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		tixWait(tt)
		if !mtiExpanded(tt, "开始时间") {
			t.Error("时钟按钮 Enter 应打开 12h 面板")
		}
		if t12Col(t, tt, "AM/PM").Bounds.W <= 0 {
			t.Error("打开后应出现 AM/PM 列")
		}
	})
}

// ---------- 19. 12 小时字段：外部同步 / 回调次数 / Disabled / ReadOnly / NeedConfirm ----------

// TestUIUXTimeInputUse12HoursFieldCallbacksAndLimits：外部 tm 变化实时更新字段
// 文本与朗读名；每次真实变化恰一次 OnChange；Disabled / InputReadOnly 不可编
// 辑、无时钟按钮且不回调；NeedConfirm 只约束面板，字段编辑仍直接写 tm 并回调。
func TestUIUXTimeInputUse12HoursFieldCallbacksAndLimits(t *testing.T) {
	t.Run("external-sync", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
		tt := t12Build(t, tm, ant.TimeInputUse12Hours())
		defer tt.Close()
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 2 下午") {
			t.Fatalf("初始应显示 2 下午，got %q", name)
		}
		tm.Set(time.Date(2026, 11, 27, 9, 5, 0, 0, time.Local))
		tt.Frame()
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 9 上午") {
			t.Errorf("外部 09:05 后小时应显示 9 上午，got %q", name)
		}
		if name := t12FieldText(t, tt, "minutes"); !strings.Contains(name, "minutes 05") {
			t.Errorf("外部 09:05 后分钟应显示 05，got %q", name)
		}
		if name := t12FieldText(t, tt, "AM/PM"); !strings.Contains(name, "AM/PM 上午") {
			t.Errorf("外部 09:05 后 AM/PM 应显示 上午，got %q", name)
		}
		tm.Set(time.Date(2026, 11, 27, 12, 0, 0, 0, time.Local))
		tt.Frame()
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 12 下午") {
			t.Errorf("外部 12:00 后应显示 12 下午，got %q", name)
		}
	})

	t.Run("exact-onchange-count", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		t12ClickSeg(t, tt, "minutes")
		t12Key(tt, ui.KeyUp)   // 31
		t12Key(tt, ui.KeyDown) // 30
		t12Key(tt, ui.KeyDown) // 29
		if got := tm.Peek(); got.Minute() != 29 || fired != 3 {
			t.Errorf("三次真实变化应回调三次：tm=%v fired=%d", got, fired)
		}
		t12ClickSeg(t, tt, "AM/PM") // 切到 AM → 2:29
		if got := tm.Peek(); got.Hour() != 2 || fired != 4 {
			t.Errorf("点击 AM/PM 应再回调一次：tm=%v fired=%d", got, fired)
		}
	})

	t.Run("disabled", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.Disabled(true), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		if _, ok := tt.AccessByRole(ui.RoleButton, "开始时间"); ok {
			t.Error("Disabled 的 12h TimeInput 不应有时钟按钮")
		}
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 2 下午") {
			t.Errorf("Disabled 仍应显示 12h 值，got %q", name)
		}
		t12ClickSeg(t, tt, "hours")
		t12Key(tt, ui.KeyUp)
		t12ClickSeg(t, tt, "AM/PM")
		if got := tm.Peek(); got.Hour() != 14 || got.Minute() != 30 || fired != 0 {
			t.Errorf("Disabled 字段不应可编辑：tm=%v fired=%d", got, fired)
		}
	})

	t.Run("readonly", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.InputReadOnly(), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		if _, ok := tt.AccessByRole(ui.RoleButton, "开始时间"); ok {
			t.Error("InputReadOnly 的 12h TimeInput 不应有时钟按钮")
		}
		t12ClickSeg(t, tt, "hours")
		t12Key(tt, ui.KeyUp)
		t12ClickSeg(t, tt, "AM/PM")
		if got := tm.Peek(); got.Hour() != 14 || got.Minute() != 30 || fired != 0 {
			t.Errorf("InputReadOnly 字段不应可编辑：tm=%v fired=%d", got, fired)
		}
	})

	t.Run("needconfirm-field-edits-directly", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputNeedConfirm(), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		t12ClickSeg(t, tt, "hours")
		t12Key(tt, ui.KeyUp) // 15:30 直接写 tm
		if got := tm.Peek(); got.Hour() != 15 || fired != 1 {
			t.Fatalf("NeedConfirm 下字段编辑应直接写 tm 并回调：tm=%v fired=%d", got, fired)
		}
		t12ClickSeg(t, tt, "AM/PM") // 15 → 3 AM
		if got := tm.Peek(); got.Hour() != 3 || fired != 2 {
			t.Errorf("字段 AM/PM 切换应直接写 tm（15→3）：tm=%v fired=%d", got, fired)
		}
		if mtiExpanded(tt, "开始时间") {
			t.Error("字段编辑不应打开面板")
		}
	})
}

// ---------- 20. Locale：默认 / 自定义 / 空回退 ----------

// TestUIUXTimeInput12HLocaleCustomAndEmptyFallback：DefaultLocale().TimeAM / PM
// 为 antd zh_CN 12 小时制的「上午 / 下午」；自定义 Locale 同时作用于面板
// AM/PM 列与字段分段；空串逐字段回退 DefaultLocale；24 小时制不受影响。
func TestUIUXTimeInput12HLocaleCustomAndEmptyFallback(t *testing.T) {
	prev := ant.CurrentLocale()
	defer ant.SetLocale(prev)

	def := ant.DefaultLocale()
	if def.TimeAM != "上午" || def.TimePM != "下午" {
		t.Fatalf("DefaultLocale TimeAM/TimePM 应为 上午/下午，got %q/%q", def.TimeAM, def.TimePM)
	}
	if cur := ant.CurrentLocale(); cur.TimeAM != "上午" || cur.TimePM != "下午" {
		t.Fatalf("默认 CurrentLocale 的 TimeAM/TimePM 应为 上午/下午，got %q/%q", cur.TimeAM, cur.TimePM)
	}

	t.Run("custom-ascii", func(t *testing.T) {
		l := ant.DefaultLocale()
		l.TimeAM, l.TimePM = "AM", "PM"
		ant.SetLocale(l)
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 45, 0, time.Local))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputShowSecond(), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 2 PM") {
			t.Errorf("自定义 Locale 字段小时应显示 2 PM，got %q", name)
		}
		if name := t12FieldText(t, tt, "AM/PM"); !strings.Contains(name, "AM/PM PM") {
			t.Errorf("自定义 Locale AM/PM 段应显示 PM，got %q", name)
		}
		if !tt.HasText("PM") || tt.HasText("下午") || tt.HasText("上午") {
			t.Error("自定义 Locale 下字段应显示 AM/PM 英文，不应再出现上午 / 下午")
		}
		tixOpenPanel(t, tt, "开始时间")
		if names := t12Names(t, tt, "AM/PM"); strings.Join(names, ",") != "AM,PM" {
			t.Errorf("自定义 Locale 面板 AM/PM 列应为 AM,PM，got %v", names)
		}
		if sel := t12Selected(t, tt, "AM/PM"); sel != "PM" {
			t.Errorf("应选中 PM，got %q", sel)
		}
		mtiClick(t, tt, "AM/PM", "AM")
		if got := tm.Peek(); got.Hour() != 2 || got.Minute() != 30 || got.Second() != 45 || fired != 1 {
			t.Errorf("点 AM 应写 02:30:45：tm=%v fired=%d", got, fired)
		}
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 2 AM") {
			t.Errorf("切换后字段应显示 2 AM，got %q", name)
		}
	})

	t.Run("empty-falls-back", func(t *testing.T) {
		l := ant.DefaultLocale()
		l.TimeAM, l.TimePM = "", ""
		ant.SetLocale(l)
		tm := ui.NewSignal(time.Date(2026, 11, 27, 20, 0, 0, 0, time.Local))
		tt := t12Build(t, tm, ant.TimeInputUse12Hours())
		defer tt.Close()
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 8 下午") {
			t.Errorf("空串应回退默认 下午，got %q", name)
		}
		tixOpenPanel(t, tt, "开始时间")
		if names := t12Names(t, tt, "AM/PM"); strings.Join(names, ",") != "上午,下午" {
			t.Errorf("空串面板应回退 上午,下午，got %v", names)
		}
	})

	t.Run("partial-empty-falls-back-per-field", func(t *testing.T) {
		l := ant.DefaultLocale()
		l.TimeAM, l.TimePM = "", "PM"
		ant.SetLocale(l)
		tm := ui.NewSignal(time.Date(2026, 11, 27, 20, 0, 0, 0, time.Local))
		tt := t12Build(t, tm, ant.TimeInputUse12Hours())
		defer tt.Close()
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 8 PM") {
			t.Errorf("TimePM 自定义时小时应显示 8 PM，got %q", name)
		}
		tixOpenPanel(t, tt, "开始时间")
		if names := t12Names(t, tt, "AM/PM"); strings.Join(names, ",") != "上午,PM" {
			t.Errorf("只空 TimeAM 时 AM/PM 列应为 上午,PM，got %v", names)
		}
	})

	t.Run("24h-ignores-time-am-pm", func(t *testing.T) {
		l := ant.DefaultLocale()
		l.TimeAM, l.TimePM = "ZZAM", "ZZPM"
		ant.SetLocale(l)
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
		tt := t12Build(t, tm)
		defer tt.Close()
		if tt.HasText("ZZAM") || tt.HasText("ZZPM") || tt.HasText("上午") || tt.HasText("下午") {
			t.Error("24 小时制不应显示 Locale.TimeAM / TimePM")
		}
		if t12HasFieldSeg(tt, "AM/PM") {
			t.Error("24 小时制不应有 AM/PM 分段")
		}
		tixOpenPanel(t, tt, "开始时间")
		if t12PanelHas(tt, "ZZAM") || t12PanelHas(tt, "ZZPM") || t12PanelHas(tt, "上午") || t12PanelHas(tt, "下午") {
			t.Error("24 小时制面板不应出现 AM/PM 文案")
		}
	})
}

// ---------- 21. 紧凑主题几何 ----------

// TestUIUXTimeInput12HCompactGeometry：紧凑主题下 12h 字段与四列面板的几何仍成
// 立：分段从左到右且不与时钟按钮重叠；四列（含 ShowSecond）X 递增、列宽 /
// 行高为正且紧凑行高小于标准 32；带页脚（ShowNow + NeedConfirm）时按钮在面板
// 内、窗口内且位于列下方。
func TestUIUXTimeInput12HCompactGeometry(t *testing.T) {
	tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 45, 0, time.Local))
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light(ant.WithDensity(ant.Compact)))
		ui.Column().Style(s.Padding(24), s.Width(600), s.Height(500)).Children(func() {
			ant.TimeInput(tm, ant.AriaLabel("开始时间"), ant.TimeInputUse12Hours(), ant.TimeInputShowSecond())
		})
	}, 640, 580)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	defer tt.Close()
	hours, minutes, seconds, ampm := t12FieldSeg(t, tt, "hours"), t12FieldSeg(t, tt, "minutes"), t12FieldSeg(t, tt, "seconds"), t12FieldSeg(t, tt, "AM/PM")
	clock := mtiButton(t, tt, "开始时间")
	if !(hours.Bounds.X < minutes.Bounds.X && minutes.Bounds.X < seconds.Bounds.X && seconds.Bounds.X < ampm.Bounds.X) {
		t.Errorf("紧凑字段分段顺序不符：%+v %+v %+v %+v", hours.Bounds, minutes.Bounds, seconds.Bounds, ampm.Bounds)
	}
	if ampm.Bounds.X+ampm.Bounds.W > clock.Bounds.X-1 {
		t.Errorf("紧凑字段 AM/PM 与时钟按钮重叠：%+v clock=%+v", ampm.Bounds, clock.Bounds)
	}
	tixOpenPanel(t, tt, "开始时间")
	hh, mm, ss, ap := t12Col(t, tt, "HH"), t12Col(t, tt, "MM"), t12Col(t, tt, "SS"), t12Col(t, tt, "AM/PM")
	if !(hh.Bounds.X < mm.Bounds.X && mm.Bounds.X < ss.Bounds.X && ss.Bounds.X < ap.Bounds.X) {
		t.Errorf("紧凑四列顺序不符：%+v %+v %+v %+v", hh.Bounds, mm.Bounds, ss.Bounds, ap.Bounds)
	}
	for _, c := range []ui.AccessInfo{hh, mm, ss, ap} {
		if c.Bounds.W <= 0 || c.Bounds.H <= 0 || c.Bounds.X+c.Bounds.W > 640 || c.Bounds.Y+c.Bounds.H > 580 {
			t.Errorf("紧凑列几何异常：%+v", c)
		}
	}
	// 紧凑 option 行高应小于标准 32（实际 24）。
	if o := t12Opt(t, tt, "HH", "02"); o.Bounds.H <= 0 || o.Bounds.H >= 32 {
		t.Errorf("紧凑 option 行高应 >0 且 <32：%+v", o.Bounds)
	}
	tt.Close()

	// 带页脚的紧凑 12h 四列面板：按钮在列下方、面板内、窗口内。
	tm2 := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
	tt2 := ui.NewTester(func() {
		ant.Apply(ant.Light(ant.WithDensity(ant.Compact)))
		ui.Column().Style(s.Padding(24), s.Width(600), s.Height(500)).Children(func() {
			ant.TimeInput(tm2, ant.AriaLabel("开始时间"), ant.TimeInputUse12Hours(), ant.TimeInputShowSecond(),
				ant.TimeInputShowNow(), ant.TimeInputNeedConfirm())
		})
	}, 640, 580)
	tt2.SetLocale("zh-Hans")
	tt2.Frame()
	defer tt2.Close()
	tixOpenPanel(t, tt2, "开始时间")
	ap2 := t12Col(t, tt2, "AM/PM")
	for _, name := range []string{"此刻", "取消", "确定"} {
		b := mtiButton(t, tt2, name)
		if b.Bounds.Y < ap2.Bounds.Y+ap2.Bounds.H-1 {
			t.Errorf("%q 应在列下方：btn=%+v ampm=%+v", name, b.Bounds, ap2.Bounds)
		}
		if b.Bounds.X < 0 || b.Bounds.X+b.Bounds.W > 640 || b.Bounds.Y+b.Bounds.H > 580 {
			t.Errorf("%q 超出窗口：%+v", name, b.Bounds)
		}
	}
	// 按钮都在面板内（AM/PM 列右缘 + 面板内边距之内）。
	if ok := mtiButton(t, tt2, "确定"); ok.Bounds.X+ok.Bounds.W > ap2.Bounds.X+ap2.Bounds.W+10 {
		t.Errorf("确认按钮超出四列面板右缘：btn=%+v ap=%+v", ok.Bounds, ap2.Bounds)
	}
}

// ---------- 22. R12-01：12h + Steps 下 AM/PM 三条跨半天路径必须对齐候选 ----------

// TestUIUXTimeInputUse12HoursStepsMeridiemAlign：R12-01 + R13-01。12 小时制下
// 初始快照先按当前值的半天筛候选（AM 08:30 + Steps(5) → 05；PM 14:30 → 15，
// 见 steps-align-current-value-keeps-pm）；点 AM/PM 或在其列 ↑↓ / Home/End 跨
// 半天后，小时是 h%12+12×half，不再天然落在 Steps 候选里：三条路径都无条件在
// **目标半天**的 Step 候选内按 findValidateTime 向下 / 不足取最小对齐，并级联
// 对齐 minuteCands / secondCands（Steps + 生效禁用都参与），不会跨回另一半天：
//   - 08:30（AM，初始 05）+ Steps(5,1,1) 点 下午：17 → PM 候选 15/20 → 15，
//     写 15:30；字段 3 下午；重开选中 03，再点分钟不变。
//   - ShowSecond + Steps(5,15,10)：点 下午 后分 / 秒仍落 15 / 10 步格。
//   - 键盘 ↓/↑/End/Home 在目标半天内对齐（12 AM 点 End/下午取 PM 最小 15，
//     不是全 24h 向下取到的 10 AM）；默认步长 1 旧行为由既有 12h 测试锁住。
//   - NeedConfirm 点 下午 / 键盘跨半天后草稿是候选（小时列有选中、确定 Enabled），
//     可提交；tm 不变。
//   - 禁用 + Steps 组合仍先对齐 Steps 再跳过禁用并级联分 / 秒（保持目标半天）；
//     目标半天禁用 / 整列禁用时仍 no-op。
func TestUIUXTimeInputUse12HoursStepsMeridiemAlign(t *testing.T) {
	t.Run("click-pm-steps-5-1-1", func(t *testing.T) {
		// R13：初始按当前半天筛候选，08:30（AM）→ AM 候选 0/5/10 → 05（上午）；
		// 点 下午：5%12+12=17 → 目标 PM 半天候选 15/20 → 15 → 15:30（不是 17:30，
		// 也不是全 24h 的 10:30）；字段 3 下午；重开选中 03；再点分钟不变。
		tm := ui.NewSignal(time.Date(2026, 11, 27, 8, 30, 0, 0, time.Local))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputSteps(5, 1, 1), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		if got := t12Names(t, tt, "HH"); strings.Join(got, ",") != "12,05,10" {
			t.Fatalf("打开时 AM 小时列应为 12,05,10，got %v", got)
		}
		if sel := t12Selected(t, tt, "HH"); sel != "05" {
			t.Fatalf("打开时小时应选中 05（AM 候选向下取 5），got %q", sel)
		}
		if sel := t12Selected(t, tt, "AM/PM"); sel != "上午" {
			t.Fatalf("打开时应选中 上午，got %q", sel)
		}
		mtiClick(t, tt, "AM/PM", "下午")
		if got := tm.Peek(); got.Hour() != 15 || got.Minute() != 30 || fired != 1 {
			t.Fatalf("点 下午 应把 17 在目标 PM 半天内对齐到 15 并写 15:30：tm=%v fired=%d", got, fired)
		}
		if mtiExpanded(tt, "开始时间") {
			t.Error("点 AM/PM 应提交并关闭")
		}
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 3 下午") {
			t.Errorf("写 15:30 后字段应显示 3 下午（面板同值），got %q", name)
		}
		if strings.Contains(t12FieldText(t, tt, "hours"), "hours 10 下午") {
			t.Error("字段不应显示全 24h 对齐结果 10 下午")
		}
		// 重开：小时列只剩 PM 候选 03/08，选中 / 活动项 03（15）。
		tixOpenPanel(t, tt, "开始时间")
		if got := t12Names(t, tt, "HH"); strings.Join(got, ",") != "03,08" {
			t.Errorf("重开 PM 小时列应为 03,08，got %v", got)
		}
		if sel := t12Selected(t, tt, "HH"); sel != "03" {
			t.Errorf("重开小时列应选中 03（15），got %q", sel)
		}
		if f := t12Focused(t, tt, "HH"); f != "03" {
			t.Errorf("重开活动项应为 03，got %q", f)
		}
		if sel := t12Selected(t, tt, "AM/PM"); sel != "下午" {
			t.Errorf("重开 AM/PM 应选中 下午，got %q", sel)
		}
		// 再点分钟 30：小时不得被静默改成别的值；同值不回调、保持打开（12h 末列
		// 是 AM/PM），随后点已选中的 下午 关闭且不回调。
		mtiClick(t, tt, "MM", "30")
		if got := tm.Peek(); got.Hour() != 15 || got.Minute() != 30 || fired != 1 {
			t.Errorf("重开后点分钟 30 不应再改小时 / 回调：tm=%v fired=%d", got, fired)
		}
		if !mtiExpanded(tt, "开始时间") {
			t.Error("12h 下点分钟应保持打开")
		}
		mtiClick(t, tt, "AM/PM", "下午")
		tixWait(tt)
		if got := tm.Peek(); got.Hour() != 15 || got.Minute() != 30 || fired != 1 || mtiExpanded(tt, "开始时间") {
			t.Errorf("点已选中 下午 应关闭且不改值 / 不回调：tm=%v fired=%d open=%v", got, fired, mtiExpanded(tt, "开始时间"))
		}
	})

	t.Run("click-steps-showsecond-steps", func(t *testing.T) {
		// 原始 08:32:47 不在任何步格：初始在 AM 半天内对齐为 05:30:40；点 下午 →
		// 5%12+12=17 → 目标 PM 候选 15/20 → 15，分 30 / 秒 40 仍在 15 / 10 步格
		// → 15:30:40。
		tm := ui.NewSignal(time.Date(2026, 11, 27, 8, 32, 47, 0, time.Local))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputShowSecond(), ant.TimeInputSteps(5, 15, 10),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		if sel := t12Selected(t, tt, "HH"); sel != "05" {
			t.Fatalf("打开时小时应在 AM 半天内对齐并选中 05，got %q", sel)
		}
		if sel := t12Selected(t, tt, "SS"); sel != "40" {
			t.Fatalf("打开时秒应向下对齐并选中 40，got %q", sel)
		}
		mtiClick(t, tt, "AM/PM", "下午")
		if got := tm.Peek(); got.Hour() != 15 || got.Minute() != 30 || got.Second() != 40 || fired != 1 {
			t.Fatalf("点 下午 应得 15:30:40（小时 Steps(5)、分 15 / 秒 10 步格）：tm=%v fired=%d", got, fired)
		}
		if mtiExpanded(tt, "开始时间") {
			t.Error("点 AM/PM 应提交关闭")
		}
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 3 下午") {
			t.Errorf("字段小时应显示 3 下午，got %q", name)
		}
		if name := t12FieldText(t, tt, "seconds"); !strings.Contains(name, "seconds 40") {
			t.Errorf("字段秒应显示 40，got %q", name)
		}
		// 重开：小时 / 分钟 / 秒选中都与写入值一致（字段 / 面板一致）。
		tixOpenPanel(t, tt, "开始时间")
		if t12Selected(t, tt, "HH") != "03" || t12Selected(t, tt, "MM") != "30" || t12Selected(t, tt, "SS") != "40" || t12Selected(t, tt, "AM/PM") != "下午" {
			t.Errorf("重开选中应为 03 / 30 / 40 / 下午，got %q/%q/%q/%q",
				t12Selected(t, tt, "HH"), t12Selected(t, tt, "MM"), t12Selected(t, tt, "SS"), t12Selected(t, tt, "AM/PM"))
		}
	})

	t.Run("keyboard-updown-home-end-steps", func(t *testing.T) {
		// 08:30（AM）+ Steps(5,1,1)：初始 05（AM）。AM/PM 列跨半天都在**目标
		// 半天**候选内对齐：
		//   ↓ 5%12+12=17 → PM 候选 15/20 → 15（15:30，03 下午）
		//   ↑ 15%12=3 → AM 候选 0/5/10 → 0（00:30，12 上午）
		//   End 0%12+12=12 → PM 候选 15/20 → 最小 15（15:30，03 下午；不是全 24h
		//       向下取到的 10 AM）
		//   Home 15%12=3 → AM 候选 → 0（00:30，12 上午）
		tm := ui.NewSignal(time.Date(2026, 11, 27, 8, 30, 0, 0, time.Local))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputSteps(5, 1, 1), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		t12Key(tt, ui.KeyRight)
		t12Key(tt, ui.KeyRight)
		if f := t12Focused(t, tt, "AM/PM"); f != "上午" {
			t.Fatalf("应聚焦 AM/PM 的 上午，got %q", f)
		}
		// ↓：5 AM → PM，17 在 PM 半天内对齐到 15 → 15:30；字段 3 下午；选中 03。
		t12Key(tt, ui.KeyDown)
		if got := tm.Peek(); got.Hour() != 15 || got.Minute() != 30 || fired != 1 {
			t.Fatalf("↓ 跨半天应写 15:30（目标 PM 半天对齐）：tm=%v fired=%d", got, fired)
		}
		if !mtiExpanded(tt, "开始时间") {
			t.Error("键盘改值应保持面板打开")
		}
		if sel := t12Selected(t, tt, "HH"); sel != "03" {
			t.Errorf("↓ 后小时应选中 03，got %q", sel)
		}
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 3 下午") {
			t.Errorf("↓ 后字段应显示 3 下午，got %q", name)
		}
		// ↑：15 PM → AM：15%12=3 在 AM 半天内对齐到 0 → 00:30；选中 12；字段 12 上午。
		t12Key(tt, ui.KeyUp)
		if got := tm.Peek(); got.Hour() != 0 || got.Minute() != 30 || fired != 2 {
			t.Fatalf("↑ 跨半天应把 3 在 AM 半天内对齐到 0 并写 00:30：tm=%v fired=%d", got, fired)
		}
		if sel := t12Selected(t, tt, "HH"); sel != "12" {
			t.Errorf("↑ 后小时应选中 12，got %q", sel)
		}
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 12 上午") {
			t.Errorf("↑ 后字段应显示 12 上午，got %q", name)
		}
		// End：0 AM → PM：0%12+12=12 在 PM 半天候选 15/20 内不足则取最小 15
		// → 15:30；选中 03；字段 3 下午。
		t12Key(tt, ui.KeyEnd)
		if got := tm.Peek(); got.Hour() != 15 || got.Minute() != 30 || fired != 3 {
			t.Fatalf("End 跨半天应在 PM 半天内取最小候选 15 并写 15:30：tm=%v fired=%d", got, fired)
		}
		if sel := t12Selected(t, tt, "HH"); sel != "03" {
			t.Errorf("End 后小时应选中 03，got %q", sel)
		}
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 3 下午") {
			t.Errorf("End 后字段应显示 3 下午，got %q", name)
		}
		// Home：15 PM → AM：15%12=3 在 AM 候选内对齐到 0 → 00:30（12 AM）；选中 12；字段 12 上午。
		t12Key(tt, ui.KeyHome)
		if got := tm.Peek(); got.Hour() != 0 || got.Minute() != 30 || fired != 4 {
			t.Fatalf("Home 跨半天应把 3 对齐到 0 并写 00:30：tm=%v fired=%d", got, fired)
		}
		if sel := t12Selected(t, tt, "HH"); sel != "12" {
			t.Errorf("Home 后小时应选中 12，got %q", sel)
		}
		if sel := t12Selected(t, tt, "AM/PM"); sel != "上午" {
			t.Errorf("Home 后 AM/PM 应选中 上午，got %q", sel)
		}
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 12 上午") {
			t.Errorf("Home 后字段应显示 12 上午，got %q", name)
		}
		if !mtiExpanded(tt, "开始时间") {
			t.Error("↑↓ / Home / End 改值都应保持面板打开")
		}
	})

	t.Run("needconfirm-click-pm", func(t *testing.T) {
		// 08:30（AM）+ Steps(5,1,1)：初始草稿按 AM 候选对齐为 05:30（05/上午，
		// 确定可用）；点 下午：5%12+12=17 → 目标 PM 候选 15/20 → 草稿 15:30
		// （选中 03/下午，确定仍可用），tm 不变；确定提交 15:30。
		tm := ui.NewSignal(time.Date(2026, 11, 27, 8, 30, 0, 0, time.Local))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputSteps(5, 1, 1), ant.TimeInputNeedConfirm(),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		if ok := mtiButton(t, tt, "确定"); ok.Disabled {
			t.Fatal("初始草稿 05:30（AM）是候选，「确定」应可用")
		}
		if sel := t12Selected(t, tt, "HH"); sel != "05" {
			t.Fatalf("初始草稿应按当前 AM 半天选中 05，got %q", sel)
		}
		if sel := t12Selected(t, tt, "AM/PM"); sel != "上午" {
			t.Fatalf("初始 AM/PM 应选中 上午，got %q", sel)
		}
		mtiClick(t, tt, "AM/PM", "下午")
		// 草稿：5%12+12=17 → 目标 PM 候选 15/20 → 15 → 15:30（不是 17:30）；只改草稿。
		if got := tm.Peek(); got.Hour() != 8 || got.Minute() != 30 || fired != 0 || !mtiExpanded(tt, "开始时间") {
			t.Fatalf("NeedConfirm 点 下午 只应改草稿：tm=%v fired=%d open=%v", got, fired, mtiExpanded(tt, "开始时间"))
		}
		if sel := t12Selected(t, tt, "HH"); sel != "03" {
			t.Errorf("草稿对齐到 15 后小时列应选中 03（若仍 17 则无选中行），got %q", sel)
		}
		if sel := t12Selected(t, tt, "AM/PM"); sel != "下午" {
			t.Errorf("草稿 AM/PM 应选中 下午，got %q", sel)
		}
		// 点 AM/PM 后焦点在该列；←← 回小时列确认其 ActiveDescendant 指向 03。
		t12Key(tt, ui.KeyLeft)
		t12Key(tt, ui.KeyLeft)
		if f := t12Focused(t, tt, "HH"); f != "03" {
			t.Errorf("草稿对齐后活动项应为 03，got %q", f)
		}
		if ok := mtiButton(t, tt, "确定"); ok.Disabled {
			t.Error("草稿对齐为候选 15:30 后「确定」应可用（旧缺陷为 Disabled）")
		}
		mtiClickButton(t, tt, "确定")
		tixWait(tt)
		if got := tm.Peek(); got.Hour() != 15 || got.Minute() != 30 || fired != 1 || mtiExpanded(tt, "开始时间") {
			t.Errorf("确定应提交对齐后的 15:30 / fired 1 / 关闭：tm=%v fired=%d open=%v", got, fired, mtiExpanded(tt, "开始时间"))
		}
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 3 下午") {
			t.Errorf("提交后字段应显示 3 下午，got %q", name)
		}
	})

	t.Run("needconfirm-keyboard", func(t *testing.T) {
		// 08:30（AM）+ Steps(5,1,1)：初始草稿 05:30（AM）。AM/PM 列键盘跨半天在
		// 目标半天内对齐：↓ → 15:30（03 下午）、↑ → 00:30（12 上午）、End 从
		// 12 AM → PM 取最小 15 → 15:30（03 下午）、Home → 00:30（12 上午）；全程
		// 只改草稿、不动 tm、确定始终可用；最后提交 00:30。
		tm := ui.NewSignal(time.Date(2026, 11, 27, 8, 30, 0, 0, time.Local))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputSteps(5, 1, 1), ant.TimeInputNeedConfirm(),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		t12Key(tt, ui.KeyRight)
		t12Key(tt, ui.KeyRight)
		// ↓：草稿 5 AM → PM，17 在 PM 半天内对齐 15 → 15:30；tm 不变、确定可用。
		t12Key(tt, ui.KeyDown)
		if tm.Peek().Hour() != 8 || fired != 0 || !mtiExpanded(tt, "开始时间") {
			t.Fatalf("NeedConfirm 键盘只应改草稿：tm=%v fired=%d open=%v", tm.Peek(), fired, mtiExpanded(tt, "开始时间"))
		}
		if sel := t12Selected(t, tt, "HH"); sel != "03" {
			t.Errorf("↓ 后草稿应选中 03，got %q", sel)
		}
		if ok := mtiButton(t, tt, "确定"); ok.Disabled {
			t.Error("草稿 15:30 是候选，「确定」应可用")
		}
		// ↑：草稿 15 PM → AM，3 在 AM 半天内对齐 0 → 00:30；选中 12。
		t12Key(tt, ui.KeyUp)
		if sel := t12Selected(t, tt, "HH"); sel != "12" {
			t.Errorf("↑ 后草稿应选中 12，got %q", sel)
		}
		// End：草稿 0 AM → PM，12 在 PM 半天候选内不足取最小 15 → 15:30；选中 03。
		t12Key(tt, ui.KeyEnd)
		if sel := t12Selected(t, tt, "HH"); sel != "03" {
			t.Errorf("End 后草稿应选中 03，got %q", sel)
		}
		// Home：草稿 15 PM → AM，3 对齐 0 → 00:30；选中 12，AM。
		t12Key(tt, ui.KeyHome)
		if sel := t12Selected(t, tt, "HH"); sel != "12" {
			t.Errorf("Home 后草稿应选中 12，got %q", sel)
		}
		if sel := t12Selected(t, tt, "AM/PM"); sel != "上午" {
			t.Errorf("Home 后草稿 AM/PM 应选中 上午，got %q", sel)
		}
		if ok := mtiButton(t, tt, "确定"); ok.Disabled {
			t.Error("草稿 00:30 是候选，「确定」应可用")
		}
		if tm.Peek().Hour() != 8 || fired != 0 {
			t.Fatalf("键盘全程不应写 tm / 回调：tm=%v fired=%d", tm.Peek(), fired)
		}
		mtiClickButton(t, tt, "确定")
		tixWait(tt)
		if got := tm.Peek(); got.Hour() != 0 || got.Minute() != 30 || fired != 1 || mtiExpanded(tt, "开始时间") {
			t.Errorf("确定应提交对齐后的 00:30：tm=%v fired=%d open=%v", got, fired, mtiExpanded(tt, "开始时间"))
		}
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 12 上午") {
			t.Errorf("提交后字段应显示 12 上午，got %q", name)
		}
	})

	t.Run("disabled-steps-cascade-with-seconds", func(t *testing.T) {
		// 分钟只允许 0（+Steps 15 候选中的 0）、秒只允许 10（+Steps 10 候选中的
		// 10）：08:30:45（AM，初始在 AM 半天内对齐 05:30:40）；点 下午 → 17 在
		// PM 半天内对齐 15、分钟 30→0、秒 40→10 级联对齐到 15:00:10（保持
		// PM），且 disabledMinutes 收到真实 24h 小时 15。
		tm := ui.NewSignal(time.Date(2026, 11, 27, 8, 30, 45, 0, time.Local))
		fired := 0
		var seenMinHours []int
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputShowSecond(), ant.TimeInputSteps(5, 15, 10),
			ant.TimeInputDisabledMinutes(func(h int) []int {
				seenMinHours = append(seenMinHours, h)
				return t12DisabledAll(59, 0)
			}),
			ant.TimeInputDisabledSeconds(func(int, int) []int { return t12DisabledAll(59, 10) }),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		mtiClick(t, tt, "AM/PM", "下午")
		if got := tm.Peek(); got.Hour() != 15 || got.Minute() != 0 || got.Second() != 10 || fired != 1 {
			t.Fatalf("禁用 + Steps 下点 下午 应级联对齐到 15:00:10：tm=%v fired=%d", got, fired)
		}
		hasHour := false
		for _, h := range seenMinHours {
			if h == 15 {
				hasHour = true
			}
		}
		if !hasHour {
			t.Errorf("对齐后 disabledMinutes 应收到真实 24h 小时 15，got %v", seenMinHours)
		}
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 3 下午") {
			t.Errorf("字段小时应为 3 下午，got %q", name)
		}
		if name := t12FieldText(t, tt, "minutes"); !strings.Contains(name, "minutes 00") {
			t.Errorf("字段分钟应为 00，got %q", name)
		}
		if name := t12FieldText(t, tt, "seconds"); !strings.Contains(name, "seconds 10") {
			t.Errorf("字段秒应为 10，got %q", name)
		}
		// 重开：选中 03 / 00 / 10 / 下午，且 00、10 为可用项。
		tixOpenPanel(t, tt, "开始时间")
		if t12Selected(t, tt, "HH") != "03" || t12Selected(t, tt, "MM") != "00" || t12Selected(t, tt, "SS") != "10" || t12Selected(t, tt, "AM/PM") != "下午" {
			t.Errorf("重开选中应为 03/00/10/下午，got %q/%q/%q/%q",
				t12Selected(t, tt, "HH"), t12Selected(t, tt, "MM"), t12Selected(t, tt, "SS"), t12Selected(t, tt, "AM/PM"))
		}
		if o := t12Opt(t, tt, "MM", "00"); o.Disabled {
			t.Errorf("对齐后的分钟 00 应可用：%+v", o)
		}
		if o := t12Opt(t, tt, "SS", "10"); o.Disabled {
			t.Errorf("对齐后的秒 10 应可用：%+v", o)
		}
	})

	t.Run("disabled-steps-align-to-enabled-with-hide", func(t *testing.T) {
		// Steps(5,15,10) + 12h + ShowSecond + hide + 禁用：只允许 0 与 15 两个
		// 小时（AM 只有 0、PM 只有 15）。当前 10:30:45（草稿 10:30:40，AM）；点
		// 下午：22 先按 Steps 候选走，但候选 20 被禁用、15 可用 → 对齐 15
		// （15:30:40），不是 20 / 22；hide 下 PM 小时列只有 03 并选中。
		tm := ui.NewSignal(time.Date(2026, 11, 27, 10, 30, 45, 0, time.Local))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputShowSecond(), ant.TimeInputSteps(5, 15, 10),
			ant.TimeInputHideDisabledOptions(),
			ant.TimeInputDisabledHours(func() []int { return t12DisabledAll(23, 0, 15) }),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		// AM 半天小时只有 0 可用（5/10 被隐藏）；当前草稿小时 10 被隐藏 → 无选中。
		if got := t12Names(t, tt, "HH"); strings.Join(got, ",") != "12" {
			t.Fatalf("hide + 禁用下 AM 小时列应只剩 12（0 点），got %v", got)
		}
		if sel := t12Selected(t, tt, "HH"); sel != "" {
			t.Errorf("当前 10 被隐藏后小时列不应有选中行，got %q", sel)
		}
		mtiClick(t, tt, "AM/PM", "下午")
		if got := tm.Peek(); got.Hour() != 15 || got.Minute() != 30 || got.Second() != 40 || fired != 1 {
			t.Fatalf("禁用 + Steps + hide 下点 下午 应对齐到可用候选 15:30:40：tm=%v fired=%d", got, fired)
		}
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 3 下午") {
			t.Errorf("字段应显示 3 下午，got %q", name)
		}
		tixOpenPanel(t, tt, "开始时间")
		if got := t12Names(t, tt, "HH"); strings.Join(got, ",") != "03" {
			t.Errorf("重开 PM 小时列（hide 后）应只剩 03，got %v", got)
		}
		if sel := t12Selected(t, tt, "HH"); sel != "03" {
			t.Errorf("重开应选中 03（15），got %q", sel)
		}
		if sel := t12Selected(t, tt, "AM/PM"); sel != "下午" {
			t.Errorf("重开 AM/PM 应选中 下午，got %q", sel)
		}
	})

	t.Run("disabled-target-half-noop-with-steps", func(t *testing.T) {
		// Steps(5,1,1) + AM 全禁用、PM 可用；当前 15:30（PM）。点禁用的 上午、
		// Home/↑/↓/End 都不能跨到禁用的 AM，也不能写非候选值。
		tm := ui.NewSignal(time.Date(2026, 11, 27, 15, 30, 0, 0, time.Local))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputSteps(5, 1, 1),
			ant.TimeInputDisabledHours(func() []int { return t12DisabledAll(11) }),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		if o := t12Opt(t, tt, "AM/PM", "上午"); !o.Disabled {
			t.Fatalf("AM 全禁用时 上午 应 Disabled：%+v", o)
		}
		mtiClick(t, tt, "AM/PM", "上午")
		if tm.Peek().Hour() != 15 || fired != 0 || !mtiExpanded(tt, "开始时间") {
			t.Errorf("点禁用的 上午 应 no-op：tm=%v fired=%d open=%v", tm.Peek(), fired, mtiExpanded(tt, "开始时间"))
		}
		t12Key(tt, ui.KeyRight)
		t12Key(tt, ui.KeyRight)
		for _, k := range []ui.Key{ui.KeyHome, ui.KeyUp, ui.KeyDown, ui.KeyEnd} {
			t12Key(tt, k)
			if got := tm.Peek(); got.Hour() != 15 || got.Minute() != 30 || fired != 0 {
				t.Fatalf("AM 禁用时 %v 不应跨半天 / 改值：tm=%v fired=%d", k, got, fired)
			}
		}
		if !mtiExpanded(tt, "开始时间") {
			t.Error("禁用的 AM 方向 no-op 后应保持面板打开")
		}
		// 点已选中的 下午：15%12+12=15（仍候选）→ 同值关闭且不回调。
		mtiClick(t, tt, "AM/PM", "下午")
		tixWait(tt)
		if tm.Peek().Hour() != 15 || fired != 0 || mtiExpanded(tt, "开始时间") {
			t.Errorf("点已选中 下午 应关闭且不改值 / 不回调：tm=%v fired=%d open=%v", tm.Peek(), fired, mtiExpanded(tt, "开始时间"))
		}
	})
}

// ---------- 23. R13-01：12h + Steps 初始快照 / Now / 隐藏 / 禁用级联保持半天 ----------

// TestUIUXTimeInputUse12HoursInitialHalfAndSteps：修复 R13-01。12 小时制下初始
// 草稿 / 打开快照先按当前值的半天 halfOf(cur.Hour()) 筛选 hourCands，再在该
// 半天候选中按既有规则向下对齐（不足则取该半天最小候选）；半天由当前值决定，
// 不由全 24h 向下对齐结果决定：
//   - 14:30 + Steps(5,1,1)：PM 候选 15/20 → 初始草稿 15（面板选中 03/下午；
//     字段仍显示原值 2 下午）；只改分钟 31 → 15:31（不能 10:31）；重开 03。
//   - 08:30 + Steps(5)：AM 候选 0/5/10 → 初始 05（05/上午）；改分钟 → 05:31。
//   - NeedConfirm 初始草稿 15:30（选中 03/下午、确定可用，可直接提交）；上午
//     初始 05:30 同理。
//   - Now：把"此刻"固定在本地 14 点（固定偏移时区，整小时平移）：Now 取 PM
//     候选 15（不是全 24h 的 10 AM）；带 hide + disabled 分钟 / 秒时也先在
//     当前/目标半天内对齐（15:00:10）。
//   - hide + Steps：当前 PM 候选 15 被隐藏而 20 仍可用 → 初始仍 PM（无选中、
//     活动项 08），点分钟 31 → 20:31 PM（不落到 AM 10:31）。
//   - 禁用分钟级联：初始 PM 15:30 的分钟被禁用 → 点分钟 31 先把分钟对齐到
//     可用 0 → 15:00（保持 PM）。
//
// 默认 24h 与 12h 步长 1 的旧行为由既有 hash / 12h 测试锁定。
func TestUIUXTimeInputUse12HoursInitialHalfAndSteps(t *testing.T) {
	t.Run("open-pm-14-30-keeps-pm", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputSteps(5, 1, 1), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 2 下午") {
			t.Fatalf("字段应显示原始 14 点 → 2 下午，got %q", name)
		}
		tixOpenPanel(t, tt, "开始时间")
		// PM 候选 15/20；14 向下不足 → 取 PM 最小 15（03），半天仍 PM。
		if got := t12Names(t, tt, "HH"); strings.Join(got, ",") != "03,08" {
			t.Fatalf("初始 PM 小时列应为 03,08，got %v", got)
		}
		if sel := t12Selected(t, tt, "HH"); sel != "03" {
			t.Errorf("初始小时应选中 03（15），got %q", sel)
		}
		if f := t12Focused(t, tt, "HH"); f != "03" {
			t.Errorf("初始活动项应为 03，got %q", f)
		}
		if sel := t12Selected(t, tt, "AM/PM"); sel != "下午" {
			t.Errorf("初始 AM/PM 应选中 下午（不能翻成上午），got %q", sel)
		}
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 2 下午") {
			t.Errorf("打开后字段仍应读原值 2 下午，got %q", name)
		}
		// 只改分钟 31 → 15:31（PM）；绝不能写 10:31。
		mtiClick(t, tt, "MM", "31")
		if got := tm.Peek(); got.Hour() != 15 || got.Minute() != 31 || got.Second() != 0 || fired != 1 {
			t.Fatalf("只改分钟 31 应写 15:31（不能 10:31）：tm=%v fired=%d", got, fired)
		}
		if !mtiExpanded(tt, "开始时间") {
			t.Error("12h 下点分钟应保持打开")
		}
		if sel := t12Selected(t, tt, "AM/PM"); sel != "下午" {
			t.Errorf("改分钟后 AM/PM 应仍为 下午，got %q", sel)
		}
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 3 下午") {
			t.Errorf("写 15:31 后字段应显示 3 下午，got %q", name)
		}
		// 先关闭（点已选中的 下午，不改值 / 不回调），再重开：小时选中 03（15）、
		// 分钟 31，字段 / 面板同半天。
		mtiClick(t, tt, "AM/PM", "下午")
		tixWait(tt)
		if mtiExpanded(tt, "开始时间") {
			t.Error("点 AM/PM（12h 末列）应关闭")
		}
		if got := tm.Peek(); got.Hour() != 15 || got.Minute() != 31 || fired != 1 {
			t.Errorf("关闭不应改值 / 再回调：tm=%v fired=%d", got, fired)
		}
		tixOpenPanel(t, tt, "开始时间")
		if t12Selected(t, tt, "HH") != "03" || t12Selected(t, tt, "MM") != "31" || t12Selected(t, tt, "AM/PM") != "下午" {
			t.Errorf("重开应选中 03 / 31 / 下午，got %q/%q/%q",
				t12Selected(t, tt, "HH"), t12Selected(t, tt, "MM"), t12Selected(t, tt, "AM/PM"))
		}
	})

	t.Run("open-am-08-30-keeps-am", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 8, 30, 0, 0, time.Local))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputSteps(5, 1, 1), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		// AM 候选 0/5/10；8 向下 → 5（05），半天仍 AM。
		if got := t12Names(t, tt, "HH"); strings.Join(got, ",") != "12,05,10" {
			t.Fatalf("初始 AM 小时列应为 12,05,10，got %v", got)
		}
		if sel := t12Selected(t, tt, "HH"); sel != "05" {
			t.Errorf("初始小时应选中 05（5），got %q", sel)
		}
		if sel := t12Selected(t, tt, "AM/PM"); sel != "上午" {
			t.Errorf("初始 AM/PM 应选中 上午，got %q", sel)
		}
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 8 上午") {
			t.Errorf("字段应读原值 8 上午，got %q", name)
		}
		mtiClick(t, tt, "MM", "31")
		if got := tm.Peek(); got.Hour() != 5 || got.Minute() != 31 || fired != 1 {
			t.Fatalf("08:30 + Steps(5) 改分钟 31 应写 05:31：tm=%v fired=%d", got, fired)
		}
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 5 上午") {
			t.Errorf("写 05:31 后字段应显示 5 上午，got %q", name)
		}
		if sel := t12Selected(t, tt, "AM/PM"); sel != "上午" {
			t.Errorf("改分钟后 AM/PM 应仍为 上午，got %q", sel)
		}
	})

	t.Run("needconfirm-initial-pm-draft-and-submit", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputSteps(5, 1, 1), ant.TimeInputNeedConfirm(),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		// 初始草稿应是 PM 候选 15:30（选中 03/下午、确定可用），不是 AM 10:30。
		if sel := t12Selected(t, tt, "HH"); sel != "03" {
			t.Fatalf("NeedConfirm 初始草稿应选中 03（15），got %q", sel)
		}
		if sel := t12Selected(t, tt, "AM/PM"); sel != "下午" {
			t.Errorf("初始草稿 AM/PM 应选中 下午，got %q", sel)
		}
		if ok := mtiButton(t, tt, "确定"); ok.Disabled {
			t.Fatal("初始草稿 15:30 是候选，「确定」应可用")
		}
		// 点分钟 31：草稿 15:31（tm 不变）。
		mtiClick(t, tt, "MM", "31")
		if tm.Peek().Hour() != 14 || tm.Peek().Minute() != 30 || fired != 0 || !mtiExpanded(tt, "开始时间") {
			t.Fatalf("NeedConfirm 点分钟应只改草稿：tm=%v fired=%d open=%v", tm.Peek(), fired, mtiExpanded(tt, "开始时间"))
		}
		if t12Selected(t, tt, "HH") != "03" || t12Selected(t, tt, "MM") != "31" || t12Selected(t, tt, "AM/PM") != "下午" {
			t.Errorf("草稿应选中 03 / 31 / 下午，got %q/%q/%q",
				t12Selected(t, tt, "HH"), t12Selected(t, tt, "MM"), t12Selected(t, tt, "AM/PM"))
		}
		if ok := mtiButton(t, tt, "确定"); ok.Disabled {
			t.Error("草稿 15:31 是候选，「确定」应可用")
		}
		mtiClickButton(t, tt, "确定")
		tixWait(tt)
		if got := tm.Peek(); got.Hour() != 15 || got.Minute() != 31 || fired != 1 || mtiExpanded(tt, "开始时间") {
			t.Errorf("确定应提交 15:31 / fired 1 / 关闭：tm=%v fired=%d open=%v", got, fired, mtiExpanded(tt, "开始时间"))
		}
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 3 下午") {
			t.Errorf("提交后字段应显示 3 下午，got %q", name)
		}
	})

	t.Run("needconfirm-initial-am", func(t *testing.T) {
		tm := ui.NewSignal(time.Date(2026, 11, 27, 8, 30, 0, 0, time.Local))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputSteps(5, 1, 1), ant.TimeInputNeedConfirm(),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		if sel := t12Selected(t, tt, "HH"); sel != "05" {
			t.Fatalf("NeedConfirm 初始 AM 草稿应选中 05，got %q", sel)
		}
		if sel := t12Selected(t, tt, "AM/PM"); sel != "上午" {
			t.Errorf("初始草稿应选中 上午，got %q", sel)
		}
		if ok := mtiButton(t, tt, "确定"); ok.Disabled {
			t.Fatal("初始草稿 05:30 是候选，「确定」应可用")
		}
		mtiClickButton(t, tt, "确定")
		tixWait(tt)
		if got := tm.Peek(); got.Hour() != 5 || got.Minute() != 30 || fired != 1 || mtiExpanded(tt, "开始时间") {
			t.Errorf("确定应提交对齐后的 05:30：tm=%v fired=%d open=%v", got, fired, mtiExpanded(tt, "开始时间"))
		}
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 5 上午") {
			t.Errorf("提交后字段应显示 5 上午，got %q", name)
		}
	})

	t.Run("now-steps-keeps-now-half", func(t *testing.T) {
		// 用固定偏移时区把"此刻"的本地小时稳定落到 14 点（PM；Step(5) 的 PM
		// 候选是 15/20，全 24h 向下会错误落到 10/AM）。偏移按当前 UTC 小时整
		// 小时平移，分钟 / 秒不变；若点击跨小时边界本地至多变 15 点，仍是 PM。
		probe := time.Now().UTC()
		loc := time.FixedZone("R13NowPM", (14-probe.Hour())*3600)
		tm := ui.NewSignal(time.Date(2026, 11, 27, 8, 30, 0, 0, loc))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputSteps(5, 1, 1), ant.TimeInputShowNow(),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 8 上午") {
			t.Fatalf("字段应显示原值 8 上午，got %q", name)
		}
		tixOpenPanel(t, tt, "开始时间")
		mtiClickButton(t, tt, "此刻")
		tixWait(tt)
		got := tm.Peek()
		// 本地 14 点（PM）→ PM 候选 15；不能是全 24h 的 10（AM）。
		if got.Hour() != 15 {
			t.Fatalf("Now（本地 14 点，PM）应保持 PM 半天并取候选 15，不能写 AM 10：tm=%v", got)
		}
		if got.Year() != 2026 || got.Month() != 11 || got.Day() != 27 || got.Location() != loc {
			t.Errorf("Now 应保留原日期与 location：%v loc=%v", got, got.Location())
		}
		if got.Nanosecond() != 0 {
			t.Errorf("Now 纳秒应归零，got %d", got.Nanosecond())
		}
		if fired != 1 || mtiExpanded(tt, "开始时间") {
			t.Errorf("Now 应回调一次并关闭：fired=%d open=%v", fired, mtiExpanded(tt, "开始时间"))
		}
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 3 下午") {
			t.Errorf("Now 写 15 点后字段应显示 3 下午，got %q", name)
		}
	})

	t.Run("now-steps-hide-disabled-cascade-keeps-half", func(t *testing.T) {
		// 本地"此刻"=14/15 点（PM）固定偏移；Steps(5,15,10)+ShowSecond+hide，PM
		// 候选只留 15（20 被禁用并隐藏），分钟只允许 0、秒只允许 10：Now 应先在
		// PM 半天内对齐到 15，再级联 0 / 10 → 15:00:10（不翻到 AM）。
		probe := time.Now().UTC()
		loc := time.FixedZone("R13NowCascade", (14-probe.Hour())*3600)
		tm := ui.NewSignal(time.Date(2026, 11, 27, 8, 30, 45, 0, loc))
		fired := 0
		var seenMinHours []int
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputShowSecond(), ant.TimeInputShowNow(),
			ant.TimeInputSteps(5, 15, 10), ant.TimeInputHideDisabledOptions(),
			ant.TimeInputDisabledHours(func() []int { return []int{20} }),
			ant.TimeInputDisabledMinutes(func(h int) []int {
				seenMinHours = append(seenMinHours, h)
				return t12DisabledAll(59, 0)
			}),
			ant.TimeInputDisabledSeconds(func(int, int) []int { return t12DisabledAll(59, 10) }),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		mtiClickButton(t, tt, "此刻")
		tixWait(tt)
		got := tm.Peek()
		if got.Hour() != 15 || got.Minute() != 0 || got.Second() != 10 {
			t.Fatalf("Now + Steps + hide + 禁用应保持 PM 并级联到 15:00:10：tm=%v", got)
		}
		hasHour := false
		for _, h := range seenMinHours {
			if h == 15 {
				hasHour = true
			}
		}
		if !hasHour {
			t.Errorf("Now 对齐后 disabledMinutes 应收到真实 24h 小时 15，got %v", seenMinHours)
		}
		if fired != 1 || mtiExpanded(tt, "开始时间") || got.Nanosecond() != 0 {
			t.Errorf("Now 应回调一次 / 关闭 / 纳秒 0：fired=%d open=%v nsec=%d", fired, mtiExpanded(tt, "开始时间"), got.Nanosecond())
		}
		if got.Location() != loc || got.Day() != 27 {
			t.Errorf("Now 应保留原日期 / location：%v loc=%v", got, got.Location())
		}
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 3 下午") {
			t.Errorf("字段小时应显示 3 下午，got %q", name)
		}
		if name := t12FieldText(t, tt, "minutes"); !strings.Contains(name, "minutes 00") {
			t.Errorf("字段分钟应显示 00，got %q", name)
		}
		if name := t12FieldText(t, tt, "seconds"); !strings.Contains(name, "seconds 10") {
			t.Errorf("字段秒应显示 10，got %q", name)
		}
	})

	t.Run("hide-steps-initial-and-minute-keeps-pm", func(t *testing.T) {
		// 14:30 + Steps(5,1,1) + hide，禁用 15（PM 候选只剩 20）：初始仍是 PM
		// 草稿 15（被隐藏 → 无选中行、活动项落 08/20），不是 AM；点分钟 31 在
		// 当前 PM 半天内对齐到可用 20 → 20:31（不能落到 AM 10:31）。
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputHideDisabledOptions(),
			ant.TimeInputSteps(5, 1, 1),
			ant.TimeInputDisabledHours(func() []int { return []int{15} }),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		if got := t12Names(t, tt, "HH"); strings.Join(got, ",") != "08" {
			t.Fatalf("隐藏 15 后 PM 小时列应只剩 08（20），got %v", got)
		}
		if sel := t12Selected(t, tt, "HH"); sel != "" {
			t.Errorf("当前 15 被隐藏时不应有选中行，got %q", sel)
		}
		if f := t12Focused(t, tt, "HH"); f != "08" {
			t.Errorf("活动项应落在可见的 08（20），got %q", f)
		}
		if sel := t12Selected(t, tt, "AM/PM"); sel != "下午" {
			t.Errorf("初始 AM/PM 应保持 下午，got %q", sel)
		}
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 2 下午") {
			t.Errorf("初始字段应读原值 2 下午，got %q", name)
		}
		mtiClick(t, tt, "MM", "31")
		if got := tm.Peek(); got.Hour() != 20 || got.Minute() != 31 || fired != 1 {
			t.Fatalf("隐藏 15 后点分钟 31 应在 PM 半天内对齐到 20:31（不能 10:31）：tm=%v fired=%d", got, fired)
		}
		if sel := t12Selected(t, tt, "HH"); sel != "08" {
			t.Errorf("对齐到 20 后小时列应选中 08，got %q", sel)
		}
		if sel := t12Selected(t, tt, "AM/PM"); sel != "下午" {
			t.Errorf("对齐后 AM/PM 应仍为 下午，got %q", sel)
		}
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 8 下午") {
			t.Errorf("写 20:31 后字段应显示 8 下午，got %q", name)
		}
	})

	t.Run("disabled-minute-cascade-initial-pm", func(t *testing.T) {
		// 14:30 + Steps(5,1,1)，disabledMinutes 在 15 / 20 点只允许 0：初始草稿
		// 15:30（PM；分钟 30 被禁用但保留选中，不翻 AM）；点小时 08（20）→ 当前
		// PM 半天内小时 20，分钟按新小时重读禁用集合并级联对齐到 0 → 20:00
		// （保持 PM，不翻 AM 10）。
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputSteps(5, 1, 1),
			ant.TimeInputDisabledMinutes(func(h int) []int {
				if h == 15 || h == 20 {
					return t12DisabledAll(59, 0)
				}
				return nil
			}),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		if sel := t12Selected(t, tt, "HH"); sel != "03" {
			t.Fatalf("初始 PM 小时应选中 03（15），got %q", sel)
		}
		if o := t12Opt(t, tt, "MM", "30"); !o.Selected || !o.Disabled {
			t.Errorf("初始分钟 30 应选中且 Disabled（当前禁用值策略）：%+v", o)
		}
		if sel := t12Selected(t, tt, "AM/PM"); sel != "下午" {
			t.Errorf("初始 AM/PM 应选中 下午，got %q", sel)
		}
		mtiClick(t, tt, "HH", "08")
		if got := tm.Peek(); got.Hour() != 20 || got.Minute() != 0 || fired != 1 {
			t.Fatalf("改小时 08（20）后禁用分钟应级联对齐到 20:00（保持 PM）：tm=%v fired=%d", got, fired)
		}
		if sel := t12Selected(t, tt, "HH"); sel != "08" {
			t.Errorf("级联后小时应选中 08，got %q", sel)
		}
		if sel := t12Selected(t, tt, "MM"); sel != "00" {
			t.Errorf("级联后分钟应选中 00，got %q", sel)
		}
		if sel := t12Selected(t, tt, "AM/PM"); sel != "下午" {
			t.Errorf("级联后 AM/PM 应仍为 下午，got %q", sel)
		}
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 8 下午") {
			t.Errorf("字段应显示 8 下午，got %q", name)
		}
		if name := t12FieldText(t, tt, "minutes"); !strings.Contains(name, "minutes 00") {
			t.Errorf("字段分钟应显示 00，got %q", name)
		}
	})

	t.Run("needconfirm-hide-steps-initial-pm", func(t *testing.T) {
		// NeedConfirm + hide + Steps(5,1,1)：14:30 → 初始草稿 15:30（PM；15 被
		// 隐藏禁用 → 无选中行、活动项 08/20，确定 Disabled），不会翻 AM 10；
		// 点可见小时 08（20）→ 草稿 20:30（选中 08、确定 Enabled）→ 提交 20:30。
		tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
		fired := 0
		tt := t12Build(t, tm, ant.TimeInputUse12Hours(), ant.TimeInputSteps(5, 1, 1),
			ant.TimeInputHideDisabledOptions(), ant.TimeInputNeedConfirm(),
			ant.TimeInputDisabledHours(func() []int { return []int{15} }),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tixOpenPanel(t, tt, "开始时间")
		if got := t12Names(t, tt, "HH"); strings.Join(got, ",") != "08" {
			t.Fatalf("hide 15 后 PM 小时列应只剩 08（20），got %v", got)
		}
		if sel := t12Selected(t, tt, "HH"); sel != "" {
			t.Errorf("初始草稿 15 被隐藏时不应有选中行，got %q", sel)
		}
		if sel := t12Selected(t, tt, "AM/PM"); sel != "下午" {
			t.Errorf("初始草稿 AM/PM 应保持 下午，got %q", sel)
		}
		if ok := mtiButton(t, tt, "确定"); !ok.Disabled {
			t.Error("草稿小时 15 被禁用时「确定」应 Disabled")
		}
		if tm.Peek().Hour() != 14 || fired != 0 || !mtiExpanded(tt, "开始时间") {
			t.Fatalf("打开只初始化草稿，不应改 tm：tm=%v fired=%d open=%v", tm.Peek(), fired, mtiExpanded(tt, "开始时间"))
		}
		mtiClick(t, tt, "HH", "08")
		if sel := t12Selected(t, tt, "HH"); sel != "08" {
			t.Errorf("点 08（20）后草稿应选中 08，got %q", sel)
		}
		if sel := t12Selected(t, tt, "AM/PM"); sel != "下午" {
			t.Errorf("草稿应保持 下午，got %q", sel)
		}
		if ok := mtiButton(t, tt, "确定"); ok.Disabled {
			t.Error("草稿 20:30 合法，「确定」应可用")
		}
		mtiClickButton(t, tt, "确定")
		tixWait(tt)
		if got := tm.Peek(); got.Hour() != 20 || got.Minute() != 30 || fired != 1 || mtiExpanded(tt, "开始时间") {
			t.Errorf("确定应提交 20:30 / fired 1 / 关闭：tm=%v fired=%d open=%v", got, fired, mtiExpanded(tt, "开始时间"))
		}
		if name := t12FieldText(t, tt, "hours"); !strings.Contains(name, "hours 8 下午") {
			t.Errorf("提交后字段应显示 8 下午，got %q", name)
		}
	})
}
