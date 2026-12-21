package antmobile

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func cascadeReviewData() []CascaderOptionData {
	return []CascaderOptionData{
		{Label: "A", Children: []CascaderOptionData{
			{Label: "A1", Children: []CascaderOptionData{{Label: "A1a"}}},
			{Label: "A2", Children: []CascaderOptionData{{Label: "A2a"}, {Label: "A2b"}}},
		}},
		{Label: "B", Children: []CascaderOptionData{
			{Label: "B1", Children: []CascaderOptionData{{Label: "B1a"}, {Label: "B1b"}}},
		}},
	}
}

// 外部把日期设到构造时年份范围之外：组件应扩展年份列，而不是把日期夹断
// 后写回调用方信号（DatePickerView 与 DatePicker 共用 datePickerWheels）。
func TestDatePickerExternalYearOutsideInitialRange(t *testing.T) {
	date := ui.NewSignal(time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC))
	tt := ui.NewTester(func() { DatePickerView(date) }, 390, 260)
	tt.Frame()
	for _, want := range []time.Time{
		time.Date(2060, 3, 4, 0, 0, 0, 0, time.UTC),
		time.Date(1990, 5, 6, 0, 0, 0, 0, time.UTC),
	} {
		date.Set(want)
		tt.Frame()
		tt.Frame()
		got := date.Get()
		if got.Year() != want.Year() || got.Month() != want.Month() || got.Day() != want.Day() {
			t.Fatalf("external date %v rewritten to %v", want, got)
		}
	}

	// 弹层形态（草稿信号）也不能在确认前改写受控值。
	date2 := ui.NewSignal(time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC))
	tt2 := ui.NewTester(func() { DatePicker(date2) }, 390, 320)
	tt2.Frame()
	date2.Set(time.Date(2060, 3, 4, 0, 0, 0, 0, time.UTC))
	tt2.Frame()
	tt2.Frame()
	if date2.Get().Year() != 2060 {
		t.Fatalf("DatePicker external value rewritten to %v", date2.Get())
	}
	if err := tt2.Click(loc().ConfirmPicker); err != nil {
		t.Fatalf("confirm: %v", err)
	}
	tt2.Frame()
	if date2.Get().Year() != 2060 {
		t.Errorf("DatePicker confirm wrote %v, want year 2060", date2.Get())
	}
}

// 既有官方示例的兼容契约：父列改变时，仍在新列选项范围内的后代索引应
// 沿用（江苏→苏州后切回浙江，城市仍为索引 1=宁波，区县联动为海曙）。
func TestCascadePickerViewParentChangePreservesValidDescendant(t *testing.T) {
	top := ui.NewSignal(0)
	data := []CascaderOptionData{
		{Label: "浙江", Children: []CascaderOptionData{
			{Label: "杭州", Children: []CascaderOptionData{{Label: "西湖"}, {Label: "滨江"}}},
			{Label: "宁波", Children: []CascaderOptionData{{Label: "海曙"}}},
		}},
		{Label: "江苏", Children: []CascaderOptionData{
			{Label: "南京", Children: []CascaderOptionData{{Label: "玄武"}, {Label: "鼓楼"}}},
			{Label: "苏州", Children: []CascaderOptionData{{Label: "姑苏"}}},
		}},
	}
	tt := ui.NewTester(func() {
		CascadePickerViewWith(top, data, CascadeAriaLabels([]string{"省", "市", "区"}))
	}, 390, 260)
	tt.Frame()
	if err := tt.Click("江苏"); err != nil {
		t.Fatalf("click 江苏: %v", err)
	}
	tt.Frame()
	if err := tt.Click("苏州"); err != nil {
		t.Fatalf("click 苏州: %v", err)
	}
	tt.Frame()
	if err := tt.Click("浙江"); err != nil {
		t.Fatalf("click 浙江: %v", err)
	}
	tt.Frame()
	tt.Frame()
	city, ok := tt.AccessByRole(ui.RoleSlider, "市")
	if !ok || city.Value != "宁波" {
		t.Fatalf("valid city index was not preserved: %+v (ok=%v), want 宁波", city, ok)
	}
	district, ok := tt.AccessByRole(ui.RoleSlider, "区")
	if !ok || district.Value != "海曙" {
		t.Errorf("district after parent change = %+v (ok=%v), want 海曙", district, ok)
	}
}

// 父列改到选项更少的列时，越界的后代索引必须按新列夹到有效项，而且之后
// 切回原父列不能复活已经被夹掉的旧索引。
func TestCascadePickerViewParentChangeClampsInvalidDescendant(t *testing.T) {
	top := ui.NewSignal(0)
	data := []CascaderOptionData{
		{Label: "A", Children: []CascaderOptionData{
			{Label: "A1", Children: []CascaderOptionData{{Label: "A1a"}}},
			{Label: "A2", Children: []CascaderOptionData{{Label: "A2a"}}},
			{Label: "A3", Children: []CascaderOptionData{{Label: "A3a"}}},
		}},
		{Label: "B", Children: []CascaderOptionData{
			{Label: "B1", Children: []CascaderOptionData{{Label: "B1a"}}},
		}},
	}
	tt := ui.NewTester(func() {
		CascadePickerViewWith(top, data, CascadeAriaLabels([]string{"省", "市", "区"}))
	}, 390, 260)
	tt.Frame()
	if err := tt.Click("A3"); err != nil {
		t.Fatalf("click A3: %v", err)
	}
	tt.Frame()
	if city, ok := tt.AccessByRole(ui.RoleSlider, "市"); !ok || city.Value != "A3" {
		t.Fatalf("city before parent change = %+v (ok=%v), want A3", city, ok)
	}
	if err := tt.Click("B"); err != nil {
		t.Fatalf("click B: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if city, ok := tt.AccessByRole(ui.RoleSlider, "市"); !ok || city.Value != "B1" || city.Max != 0 {
		t.Fatalf("invalid city index not clamped to B1: %+v (ok=%v)", city, ok)
	}
	if err := tt.Click("A"); err != nil {
		t.Fatalf("click A again: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if city, ok := tt.AccessByRole(ui.RoleSlider, "市"); !ok || city.Value != "A1" {
		t.Errorf("clamped child index resurrected after switching back: %+v (ok=%v), want A1", city, ok)
	}
	if district, ok := tt.AccessByRole(ui.RoleSlider, "区"); !ok || district.Value != "A1a" {
		t.Errorf("district after switching back = %+v (ok=%v), want A1a", district, ok)
	}
}

// CascadePickerViewWith 的 CascadeOnChange 必须随各列选择变化回调，并报告
// 父列变化按新列钳制非法后代后的完整路径。
func TestCascadePickerViewOnChangePath(t *testing.T) {
	top := ui.NewSignal(0)
	var got [][]string
	tt := ui.NewTester(func() {
		CascadePickerViewWith(top, cascadeReviewData(), CascadeAriaLabels([]string{"省", "市", "区"}),
			CascadeOnChange(func(path []string) { got = append(got, slices.Clone(path)) }))
	}, 390, 260)
	tt.Frame()
	if len(got) != 0 {
		t.Fatalf("CascadeOnChange fired on mount: %v", got)
	}
	if err := tt.Click("A2"); err != nil {
		t.Fatalf("click A2: %v", err)
	}
	tt.Frame()
	if len(got) != 1 || !slices.Equal(got[0], []string{"A", "A2", "A2a"}) {
		t.Fatalf("after A2 change got %v, want [[A A2 A2a]]", got)
	}
	if err := tt.Click("B"); err != nil {
		t.Fatalf("click B: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if len(got) != 2 || !slices.Equal(got[1], []string{"B", "B1", "B1a"}) {
		t.Fatalf("after parent change got %v, want last [B B1 B1a]", got)
	}
}

// CascadePicker 的滚轮只改草稿：确定前不改 selected，取消回滚到上次确定值。
func TestCascadePickerDraftCancelAndCommit(t *testing.T) {
	open := ui.NewSignal(true)
	top := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		CascadePicker(open, top, cascadeReviewData(), CascadeAriaLabels([]string{"省", "市", "区"}))
	}, 390, 500)
	tt.Frame()
	if err := tt.Click("B"); err != nil {
		t.Fatalf("click B: %v", err)
	}
	tt.Frame()
	if top.Get() != 0 {
		t.Fatalf("wheel changed controlled signal before confirm: %d", top.Get())
	}
	if err := tt.Click(loc().Cancel); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	tt.Frame()
	if top.Get() != 0 {
		t.Fatalf("cancel wrote selected = %d, want 0", top.Get())
	}
	// 重新打开应回到已确认路径 A/A1/A1a。
	open.Set(true)
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	for label, want := range map[string]string{"省": "A", "市": "A1", "区": "A1a"} {
		info, ok := tt.AccessByRole(ui.RoleSlider, label)
		if !ok || info.Value != want {
			t.Fatalf("after cancel+reopen %s = %+v (ok=%v), want %s", label, info, ok, want)
		}
	}

	// 这次只把城市改成 A2 后确认：第一层不变，但第二层应被记住。
	if err := tt.Click("A2"); err != nil {
		t.Fatalf("click A2: %v", err)
	}
	tt.Frame()
	if err := tt.Click(loc().ConfirmPicker); err != nil {
		t.Fatalf("confirm: %v", err)
	}
	tt.Frame()
	if top.Get() != 0 {
		t.Fatalf("confirm changed top to %d, want 0", top.Get())
	}
	open.Set(true)
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if city, ok := tt.AccessByRole(ui.RoleSlider, "市"); !ok || city.Value != "A2" {
		t.Fatalf("confirmed child A2 was not kept after reopen: %+v (ok=%v)", city, ok)
	}
	if district, ok := tt.AccessByRole(ui.RoleSlider, "区"); !ok || district.Value != "A2a" {
		t.Errorf("child parent change did not reset district to A2a: %+v (ok=%v)", district, ok)
	}

	// 再改父列并取消：应回到刚才确定的 A/A2/A2a，而不是 B。
	if err := tt.Click("B"); err != nil {
		t.Fatalf("click B after reopen: %v", err)
	}
	tt.Frame()
	if err := tt.Click(loc().Cancel); err != nil {
		t.Fatalf("cancel second time: %v", err)
	}
	tt.Frame()
	open.Set(true)
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleSlider, "省"); !ok || info.Value != "A" {
		t.Errorf("cancel did not restore committed province: %+v (ok=%v)", info, ok)
	}
	if info, ok := tt.AccessByRole(ui.RoleSlider, "市"); !ok || info.Value != "A2" {
		t.Errorf("cancel did not restore committed city: %+v (ok=%v)", info, ok)
	}
}

// CascadePicker 的 CascadeOnChange 在滚轮草稿变化时报告当前路径；父列变化
// 会按新列钳制非法后代，取消回滚不应再触发应用回调。
func TestCascadePickerOnChangeAndReset(t *testing.T) {
	open := ui.NewSignal(true)
	top := ui.NewSignal(0)
	var got [][]string
	tt := ui.NewTester(func() {
		CascadePicker(open, top, cascadeReviewData(),
			CascadeAriaLabels([]string{"省", "市", "区"}),
			CascadeOnChange(func(path []string) { got = append(got, slices.Clone(path)) }))
	}, 390, 500)
	tt.Frame()
	if len(got) != 0 {
		t.Fatalf("CascadeOnChange fired on mount: %v", got)
	}
	if err := tt.Click("A2"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(got) != 1 || !slices.Equal(got[0], []string{"A", "A2", "A2a"}) {
		t.Fatalf("after A2 change got %v", got)
	}
	if err := tt.Click("B"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if len(got) != 2 || !slices.Equal(got[1], []string{"B", "B1", "B1a"}) {
		t.Fatalf("after parent change got %v", got)
	}
	if err := tt.Click(loc().Cancel); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(got) != 2 {
		t.Errorf("cancel rollback fired CascadeOnChange: %v", got)
	}
}

// Cascader 取消应丢弃未确认路径；确定后的路径在重开时保留，取消后续尝试
// 也应回到该已确认路径。
func TestCascaderCancelRestoresCommittedPath(t *testing.T) {
	open := ui.NewSignal(true)
	var got [][]string
	data := []CascaderOptionData{
		{Label: "浙江", Children: []CascaderOptionData{{Label: "杭州"}, {Label: "宁波"}}},
		{Label: "江苏", Children: []CascaderOptionData{{Label: "南京"}}},
	}
	tt := ui.NewTester(func() {
		Cascader(open, data, CascadeOnSelect(func(path []string) { got = append(got, slices.Clone(path)) }))
	}, 390, 500)
	tt.Frame()
	if err := tt.Click("浙江"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("杭州"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click(loc().Cancel); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if open.Get() {
		t.Fatal("cancel did not close")
	}
	open.Set(true)
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if err := tt.Click(loc().ConfirmPicker); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(got) != 1 || len(got[0]) != 0 {
		t.Fatalf("cancelled path leaked into later confirm: %v, want one empty path", got)
	}

	// 确认完整路径，然后重开直接确认，验证 committed 路径被恢复。
	open.Set(true)
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if err := tt.Click("浙江"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("杭州"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click(loc().ConfirmPicker); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(got) != 2 || !slices.Equal(got[1], []string{"浙江", "杭州"}) {
		t.Fatalf("first confirm path = %v", got)
	}
	open.Set(true)
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if err := tt.Click(loc().ConfirmPicker); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(got) != 3 || !slices.Equal(got[2], []string{"浙江", "杭州"}) {
		t.Fatalf("reopen lost committed path: %v", got)
	}

	// 改动后点遮罩也属于取消，应回到已确认的浙江/杭州。
	open.Set(true)
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if err := tt.Click("宁波"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.ClickAt(ui.Point{X: 5, Y: 5})
	tt.Frame()
	if open.Get() {
		t.Fatal("mask click did not close Cascader")
	}
	open.Set(true)
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if err := tt.Click(loc().ConfirmPicker); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(got) != 4 || !slices.Equal(got[3], []string{"浙江", "杭州"}) {
		t.Fatalf("mask cancel did not restore committed path: %v", got)
	}
}

// 清空/取消改变了受控值，就必须触发 OnChange（与桌面 ant 的 allowClear 一致）。
func TestInputClearTriggersOnChange(t *testing.T) {
	value := ui.NewSignal("abc")
	changes := 0
	tt := ui.NewTester(func() {
		Input(value, InputPlaceholder("输入"), InputAllowClear(true),
			InputOnChange(func() { changes++ }))
	}, 300, 100)
	tt.Frame()
	if err := tt.Focus("输入"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !holdClick(tt, loc().Clear) {
		t.Fatal("clear button not found")
	}
	if value.Get() != "" {
		t.Fatalf("value=%q, want empty", value.Get())
	}
	if changes != 1 {
		t.Errorf("Input clear onChange count=%d, want 1", changes)
	}
	tt.Type("ok")
	if value.Get() != "ok" || changes != 2 {
		t.Errorf("typing after clear: value=%q changes=%d, want ok/2", value.Get(), changes)
	}
}

func TestSearchBarClearAndCancelTriggerOnChange(t *testing.T) {
	query := ui.NewSignal("abc")
	changes, cancels := 0, 0
	tt := ui.NewTester(func() {
		SearchBar(query, SearchBarPlaceholder("搜"), SearchBarShowCancel(true),
			SearchBarOnChange(func() { changes++ }),
			SearchBarOnCancel(func() { cancels++ }))
	}, 390, 80)
	tt.Frame()
	if err := tt.Focus("搜"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !holdClick(tt, loc().Clear) {
		t.Fatal("clear button not found")
	}
	if query.Get() != "" || changes != 1 {
		t.Errorf("after clear query=%q changes=%d, want \"\"/1", query.Get(), changes)
	}
	tt.Type("x")
	tt.Frame()
	if query.Get() != "x" || changes != 2 {
		t.Fatalf("after typing query=%q changes=%d", query.Get(), changes)
	}
	changes = 0
	if err := tt.Click(loc().CancelSearch); err != nil {
		t.Fatal(err)
	}
	if query.Get() != "" || changes != 1 || cancels != 1 {
		t.Errorf("after cancel query=%q changes=%d cancels=%d, want \"\"/1/1", query.Get(), changes, cancels)
	}
}

func TestStepperRejectsNonFiniteInput(t *testing.T) {
	v := ui.NewSignal(1.0)
	changes := 0
	tt := ui.NewTester(func() {
		Stepper(v, StepperRange(0, 10), StepperAriaLabel("数量"),
			StepperOnChange(func() { changes++ }))
	}, 320, 120)
	tt.Frame()
	if err := tt.Focus("数量"); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"NaN", "Inf"} {
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Type(bad)
		tt.Frame()
		if v.Get() != 1 || changes != 0 {
			t.Fatalf("typing %q: value=%v changes=%d, want 1/0", bad, v.Get(), changes)
		}
	}
}

func TestStepperLargeFiniteValueFormat(t *testing.T) {
	v := ui.NewSignal(1.0)
	tt := ui.NewTester(func() { Stepper(v, StepperAriaLabel("数量")) }, 320, 120)
	tt.Frame()
	if err := tt.Focus("数量"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("1e20")
	tt.Frame()
	tt.ClickAt(ui.Point{X: 300, Y: 100})
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleTextField, "数量")
	if !ok {
		t.Fatal("stepper field not found")
	}
	if v.Get() != 1e20 {
		t.Fatalf("value=%v, want 1e20", v.Get())
	}
	if strings.HasPrefix(info.Value, "-") {
		t.Errorf("large finite value displayed overflowed: %q", info.Value)
	}
	if info.Value != "1e+20" {
		t.Errorf("after blur display=%q, want compact 1e+20", info.Value)
	}
}

func TestCheckboxIndeterminateExposesMixed(t *testing.T) {
	checked := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		Checkbox(checked, "全选", CheckboxIndeterminate(true))
	}, 200, 80)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleCheckBox, "全选")
	if !ok || !info.Mixed {
		t.Fatalf("indeterminate checkbox ok=%v info=%+v, want Mixed=true", ok, info)
	}
}

func TestFormItemLabelAndErrorAssociateToField(t *testing.T) {
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		Form([]FormItemConfig{{
			Label: "姓名", Required: true, Invalid: true, InvalidText: "姓名必填",
			Child: func() { Input(value) },
		}})
	}, 390, 160)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleTextField, "姓名")
	if !ok {
		t.Fatalf("child field has no accessible name 姓名: %+v", tt.AccessAll())
	}
	if !info.Invalid {
		t.Errorf("field Invalid=%v, want true from FormItem", info.Invalid)
	}
	if info.Description != "姓名必填" {
		t.Errorf("field Description=%q, want invalid text", info.Description)
	}
}

func TestFormInvalidSignalUpdatesMessageAndField(t *testing.T) {
	invalid := ui.NewSignal(false)
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		Form([]FormItemConfig{{
			Label: "姓名", InvalidSignal: invalid, InvalidText: "姓名必填", Help: "请输入姓名",
			Child: func() { Input(value) },
		}})
	}, 390, 180)
	tt.Frame()
	if tt.HasText("姓名必填") {
		t.Fatal("invalid text shown before signal is true")
	}
	info, ok := tt.AccessByRole(ui.RoleTextField, "姓名")
	if !ok || info.Invalid {
		t.Fatalf("initial field access=%+v ok=%v, want valid", info, ok)
	}
	if info.Description != "请输入姓名" {
		t.Errorf("initial Description=%q, want help", info.Description)
	}

	invalid.Set(true)
	tt.Frame()
	if !tt.HasText("姓名必填") {
		t.Fatal("InvalidSignal=true did not render invalid text")
	}
	info, ok = tt.AccessByRole(ui.RoleTextField, "姓名")
	if !ok || !info.Invalid || info.Description != "姓名必填" {
		t.Fatalf("after InvalidSignal true access=%+v ok=%v", info, ok)
	}

	invalid.Set(false)
	tt.Frame()
	if tt.HasText("姓名必填") || !tt.HasText("请输入姓名") {
		t.Fatal("InvalidSignal=false did not restore help text")
	}
	info, ok = tt.AccessByRole(ui.RoleTextField, "姓名")
	if !ok || info.Invalid || info.Description != "请输入姓名" {
		t.Fatalf("after InvalidSignal false access=%+v ok=%v", info, ok)
	}
}

func TestImageUploaderButtonAccessibleNames(t *testing.T) {
	items := ui.NewSignalFunc([]ImageUploadItem{}, nil)
	tt := ui.NewTester(func() {
		ImageUploader(items, ImageUploaderSource(func(pick func(string)) {}))
	}, 390, 200)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, loc().ImageUploaderAdd); !ok {
		t.Errorf("add button has no accessible name %q: %+v", loc().ImageUploaderAdd, tt.AccessAll())
	}
	items.Set([]ImageUploadItem{{ID: "1", URL: "x"}})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, loc().ImageUploaderDelete); !ok {
		t.Errorf("remove button has no accessible name %q: %+v", loc().ImageUploaderDelete, tt.AccessAll())
	}
}

func TestImageUploaderLatePickCannotExceedMaxCount(t *testing.T) {
	items := ui.NewSignalFunc([]ImageUploadItem{}, nil)
	var picks []func(string)
	changes := 0
	tt := ui.NewTester(func() {
		ImageUploader(items, ImageUploaderMaxCount(1),
			ImageUploaderSource(func(pick func(string)) { picks = append(picks, pick) }),
			ImageUploaderOnChange(func([]ImageUploadItem) { changes++ }))
	}, 390, 200)
	tt.Frame()
	if err := tt.Click(loc().ImageUploaderAdd); err != nil {
		t.Fatalf("first add click: %v", err)
	}
	if err := tt.Click(loc().ImageUploaderAdd); err != nil {
		t.Fatalf("second add click: %v", err)
	}
	if len(picks) != 2 {
		t.Fatalf("source calls=%d, want 2", len(picks))
	}
	picks[0]("a.jpg")
	tt.Frame()
	picks[1]("b.jpg")
	tt.Frame()
	if got := items.Get(); len(got) != 1 || got[0].URL != "a.jpg" {
		t.Fatalf("items after two late picks = %+v, want only a.jpg", got)
	}
	if changes != 1 {
		t.Errorf("OnChange calls=%d, want 1", changes)
	}
}

func TestPickerClampsOutOfRangeSelectedIndex(t *testing.T) {
	for _, tc := range []struct {
		name string
		init int
		late int
	}{
		{name: "initial", init: 99},
		{name: "external", init: 0, late: 99},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sel := ui.NewSignal(tc.init)
			var got []int
			tt := ui.NewTester(func() {
				Picker(sel, []string{"甲", "乙", "丙"},
					PickerOnSelect(func(v []int) { got = slices.Clone(v) }))
			}, 390, 600)
			tt.Frame()
			if tc.late != 0 {
				sel.Set(tc.late)
				tt.Frame()
			}
			if err := tt.Click(loc().ConfirmPicker); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if len(got) != 1 || got[0] != 2 {
				t.Fatalf("onSelect=%v, want [2]", got)
			}
			if sel.Get() != 2 {
				t.Errorf("selected after confirm=%d, want clamped 2", sel.Get())
			}
		})
	}
}

func TestPickerViewOnSelectReportsColumnChanges(t *testing.T) {
	cur := ui.NewSignal(1)
	var calls [][]int
	tt := ui.NewTester(func() {
		PickerView(cur, []string{"周一", "周二", "周三"}, PickerAriaLabel("星期"),
			PickerOnSelect(func(v []int) { calls = append(calls, slices.Clone(v)) }))
	}, 300, 240)
	tt.Frame()
	if len(calls) != 0 {
		t.Fatalf("PickerOnSelect fired on mount: %v", calls)
	}
	if err := tt.Focus("星期"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if cur.Get() != 2 || len(calls) != 1 || !slices.Equal(calls[0], []int{2}) {
		t.Fatalf("after Down cur=%d calls=%v, want 2/[2]", cur.Get(), calls)
	}
	cur.Set(0)
	tt.Frame()
	if len(calls) != 2 || !slices.Equal(calls[1], []int{0}) {
		t.Errorf("external Set callback calls=%v, want last [0]", calls)
	}
}

func TestDatePickerViewOnSelectFiresOnValueChange(t *testing.T) {
	date := ui.NewSignal(time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC))
	calls := 0
	tt := ui.NewTester(func() {
		DatePickerView(date, DatePickerOnSelect(func() { calls++ }))
	}, 390, 260)
	tt.Frame()
	if calls != 0 {
		t.Fatalf("DatePickerOnSelect fired on mount: %d", calls)
	}
	date.Set(time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC))
	tt.Frame()
	if calls != 1 {
		t.Errorf("DatePickerView value change calls=%d, want 1", calls)
	}
}

func TestSelectorMultiSingleCancelReportsMinusOne(t *testing.T) {
	sel := ui.NewSet(0)
	changed := []int{}
	tt := ui.NewTester(func() {
		SelectorMulti(sel, []string{"甲", "乙"}, SelectorMultiple(false),
			SelectorOnChange(func(i int) { changed = append(changed, i) }))
	}, 300, 120)
	tt.Frame()
	if err := tt.Click("甲"); err != nil {
		t.Fatal(err)
	}
	if sel.Len() != 0 || len(changed) != 1 || changed[0] != -1 {
		t.Fatalf("after deselect sel=%v changed=%v, want empty/[-1]", sel.Keys(), changed)
	}
	if err := tt.Click("乙"); err != nil {
		t.Fatal(err)
	}
	if !sel.Has(1) || len(changed) != 2 || changed[1] != 1 {
		t.Errorf("after select sel=%v changed=%v, want {1}/[...,1]", sel.Keys(), changed)
	}
}

func TestRadioGroupNilSignalEvenWhenEmpty(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("RadioGroup(nil, nil) should panic by the nil signal contract")
		}
	}()
	ui.NewTester(func() { RadioGroup(nil, nil) }, 200, 80).Frame()
}

// 外部把顶层 selected 改到另一条父列后，活草稿与 committed 的更深层都必须
// 同步回到新父列默认项；否则“外部 Set→重开→取消→重开”会让子列跳动。
func TestCascadePickerExternalSelectedResyncsDraftAndCommitted(t *testing.T) {
	open := ui.NewSignal(true)
	top := ui.NewSignal(0)
	data := []CascaderOptionData{
		{Label: "A", Children: []CascaderOptionData{
			{Label: "A1", Children: []CascaderOptionData{{Label: "A1a"}}},
			{Label: "A2", Children: []CascaderOptionData{{Label: "A2a"}}},
		}},
		{Label: "B", Children: []CascaderOptionData{
			{Label: "B1", Children: []CascaderOptionData{{Label: "B1a"}}},
			{Label: "B2", Children: []CascaderOptionData{{Label: "B2a"}}},
		}},
	}
	tt := ui.NewTester(func() {
		CascadePicker(open, top, data, CascadeAriaLabels([]string{"省", "市", "区"}))
	}, 390, 500)
	tt.Frame()

	// 先确认一条子列索引 1 的路径；以后外部切到 B 时，B 也有索引 1，
	// 这正是旧实现会把旧子索引带过去、而 committed 却是 0 的场景。
	if err := tt.Click("A2"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click(loc().ConfirmPicker); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if top.Get() != 0 {
		t.Fatalf("confirm top=%d, want 0", top.Get())
	}

	top.Set(1)
	tt.Frame()
	open.Set(true)
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleSlider, "省"); !ok || info.Value != "B" {
		t.Fatalf("external selected top: %+v (ok=%v), want B", info, ok)
	}
	if city, ok := tt.AccessByRole(ui.RoleSlider, "市"); !ok || city.Value != "B1" {
		t.Fatalf("after external top set, active draft city=%+v (ok=%v), want default B1", city, ok)
	}
	if district, ok := tt.AccessByRole(ui.RoleSlider, "区"); !ok || district.Value != "B1a" {
		t.Fatalf("after external top set, active district=%+v (ok=%v), want default B1a", district, ok)
	}

	if err := tt.Click(loc().Cancel); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	open.Set(true)
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	for label, want := range map[string]string{"省": "B", "市": "B1", "区": "B1a"} {
		if info, ok := tt.AccessByRole(ui.RoleSlider, label); !ok || info.Value != want {
			t.Errorf("after reopen+cancel+reopen %s=%+v (ok=%v), want %s", label, info, ok, want)
		}
	}
}

// Stepper 的 step 归一化不能把极端有限输入（1e308 / Step 1e-300）溢出成 Inf。
func TestStepperNormalizeKeepsExtremeFiniteValue(t *testing.T) {
	v := ui.NewSignal(1.0)
	changes := 0
	tt := ui.NewTester(func() {
		Stepper(v, StepperStep(1e-300), StepperAriaLabel("数量"),
			StepperOnChange(func() { changes++ }))
	}, 320, 120)
	tt.Frame()
	if err := tt.Focus("数量"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("1e308")
	tt.Frame()
	got := v.Get()
	if math.IsInf(got, 0) || math.IsNaN(got) || got != 1e308 {
		t.Fatalf("after typing 1e308 with tiny step: value=%v, want finite 1e308", got)
	}
	if changes != 1 {
		t.Errorf("changes=%d, want 1", changes)
	}
	tt.ClickAt(ui.Point{X: 300, Y: 100})
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleTextField, "数量"); !ok || strings.HasPrefix(info.Value, "-") || math.IsInf(v.Get(), 0) {
		t.Errorf("after blur field=%+v (ok=%v), value=%v; want finite non-negative display", info, ok, v.Get())
	}
}

// FormItem 作用域要跟到延迟创建的分支：Show 打开后才建 Input、Dynamic
// 重建 Input 后，仍应拿到 Label / Invalid / Description 与同一 MobileToken。
func TestFormItemScopeSurvivesDelayedShowAndDynamic(t *testing.T) {
	show := ui.NewSignal(false)
	flip := ui.NewSignal(0)
	shownValue := ui.NewSignal("")
	dynValue := ui.NewSignal("")
	var outerTok, shownTok, dynTok *MobileToken
	view := func() {
		Sub(Light()).Children(func() {
			outerTok = tokenOf(ui.Current())
			Form([]FormItemConfig{
				{
					Label: "显示项", Invalid: true, InvalidText: "显示项必填", Help: "显示项帮助",
					Child: func() {
						ui.Show(show, func() {
							shownTok = tokenOf(ui.Current())
							Input(shownValue, InputPlaceholder("显示占位"))
						})
					},
				},
				{
					Label: "动态项", Help: "动态项帮助",
					Child: func() {
						ui.Dynamic(func() {
							_ = flip.Get()
							dynTok = tokenOf(ui.Current())
							Input(dynValue, InputPlaceholder("动态占位"))
						})
					},
				},
			})
		})
	}
	tt := ui.NewTester(view, 390, 260)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTextField, "显示项"); ok {
		t.Fatal("Show 关闭时就出现了 Input")
	}
	dyn, ok := tt.AccessByRole(ui.RoleTextField, "动态项")
	if !ok {
		t.Fatalf("Dynamic 初始 Input 缺少 FormItem 的 Name: %+v", tt.AccessAll())
	}
	if dyn.Description != "动态项帮助" || dyn.Invalid {
		t.Errorf("Dynamic initial access=%+v, want help description and valid", dyn)
	}

	show.Set(true)
	tt.Frame()
	shown, ok := tt.AccessByRole(ui.RoleTextField, "显示项")
	if !ok {
		t.Fatalf("Show 打开的 Input 缺少 FormItem 的 Name: %+v", tt.AccessAll())
	}
	if !shown.Invalid || shown.Description != "显示项必填" {
		t.Errorf("Show-delayed access=%+v, want Invalid/错误 Description", shown)
	}

	flip.Set(1)
	tt.Frame()
	dyn, ok = tt.AccessByRole(ui.RoleTextField, "动态项")
	if !ok {
		t.Fatalf("Dynamic 重建后的 Input 缺少 FormItem 的 Name: %+v", tt.AccessAll())
	}
	if dyn.Invalid || dyn.Description != "动态项帮助" {
		t.Errorf("rebuilt Dynamic access=%+v, want help description and valid", dyn)
	}
	if outerTok == nil || shownTok != outerTok || dynTok != outerTok {
		t.Errorf("FormItem scope lost MobileToken identity: outer=%p shown=%p dyn=%p", outerTok, shownTok, dynTok)
	}
}
