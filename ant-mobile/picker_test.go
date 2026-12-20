package antmobile

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// CheckList 多选 / 单选模式。
func TestCheckListToggle(t *testing.T) {
	sel := ui.NewSet[int]()
	changed := -1
	view := func() {
		CheckList(sel, []string{"甲", "乙", "丙"},
			CheckListMultiple(true),
			CheckListHeader("分组"),
			CheckListDisabled([]bool{false, true, false}),
			CheckListOnChange(func(i int) { changed = i }))
	}
	tt := ui.NewTester(view, 390, 250)
	tt.Frame()
	if err := tt.Click("甲"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	if !sel.Has(0) {
		t.Error("点击应选中第 0 项")
	}
	if changed != 0 {
		t.Errorf("onChange = %d, want 0", changed)
	}
	// 禁用项不响应。
	if err := tt.Click("乙"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	if sel.Has(1) {
		t.Error("禁用项不应被选中")
	}
}

// CheckList 对齐 antd-mobile v5.43：默认 single（multiple=false），点另一项
// 只保留新项，再点已选项取消；CheckListMultiple(true) 才多选叠加。
func TestCheckListDefaultSingleAndMultiple(t *testing.T) {
	sel := ui.NewSet(0)
	view := func() {
		CheckList(sel, []string{"甲", "乙", "丙"})
	}
	tt := ui.NewTester(view, 390, 220)
	tt.Frame()
	if err := tt.Click("乙"); err != nil {
		t.Fatalf("点击乙失败: %v", err)
	}
	if sel.Has(0) || !sel.Has(1) || sel.Len() != 1 {
		t.Fatalf("默认单选点击乙后选中 = %v, want {1}", sel.Keys())
	}
	if err := tt.Click("乙"); err != nil {
		t.Fatalf("再次点击乙失败: %v", err)
	}
	if sel.Len() != 0 {
		t.Errorf("再次点击已选项应取消，选中 = %v", sel.Keys())
	}

	multi := ui.NewSet[int]()
	view2 := func() {
		CheckList(multi, []string{"A", "B"}, CheckListMultiple(true))
	}
	tt2 := ui.NewTester(view2, 390, 160)
	tt2.Frame()
	if err := tt2.Click("A"); err != nil {
		t.Fatalf("点击 A 失败: %v", err)
	}
	if err := tt2.Click("B"); err != nil {
		t.Fatalf("点击 B 失败: %v", err)
	}
	if !multi.Has(0) || !multi.Has(1) || multi.Len() != 2 {
		t.Errorf("多选应保留 {0,1}，得到 %v", multi.Keys())
	}
}

func TestCheckListNilSignal(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nil 信号应 panic")
		}
	}()
	view := func() {
		CheckList(nil, nil)
	}
	ui.NewTester(view, 200, 100).Frame()
}

// Selector 单选卡片组。
func TestSelectorSelect(t *testing.T) {
	cur := ui.NewSignal(0)
	changed := -1
	view := func() {
		Selector(cur, []string{"选项甲", "选项乙"}, SelectorOnChange(func(i int) { changed = i }))
	}
	tt := ui.NewTester(view, 390, 150)
	tt.Frame()
	if err := tt.Click("选项乙"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	if cur.Get() != 1 {
		t.Errorf("selected = %d, want 1", cur.Get())
	}
	if changed != 1 {
		t.Errorf("onChange = %d, want 1", changed)
	}
}

// Selector nil 信号 panic。
func TestSelectorNilSignal(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nil 信号应 panic")
		}
	}()
	view := func() {
		Selector(nil, nil)
	}
	ui.NewTester(view, 200, 60).Frame()
}

// PickerView 滚轮构建（值信号随滚轮变化的手势验证走真机测试）。
func TestPickerView(t *testing.T) {
	val := ui.NewSignal(0)
	view := func() {
		PickerView(val, []string{"选项甲", "选项乙", "选项丙"})
	}
	ui.NewTester(view, 390, 160).Frame()
}

// Picker 弹层主体（滚轮 + 按钮行）与确定回调。
func TestPickerConfirm(t *testing.T) {
	val := ui.NewSignal(0)
	closed := false
	view := func() {
		Picker(val, []string{"甲", "乙"}, PickerTitle("选择"),
			PickerOnSelect(func(values []int) { _ = values }),
			PickerOnClose(func() { closed = true }))
	}
	tt := ui.NewTester(view, 390, 600)
	tt.Frame()
	if err := tt.Click(loc().ConfirmPicker); err != nil {
		t.Fatalf("点击确定失败: %v", err)
	}
	if !closed {
		t.Error("确定应触发 onClose")
	}
}

// DatePicker 受控弹层构建。
func TestDatePicker(t *testing.T) {
	date := ui.NewSignal(time.Now())
	picked := false
	view := func() {
		DatePicker(date, DatePickerTitle("选择日期"), DatePickerOnSelect(func() { picked = true }))
	}
	tt := ui.NewTester(view, 390, 320)
	tt.Frame()
	if err := tt.Click(loc().ConfirmPicker); err != nil {
		t.Fatalf("点击确定失败: %v", err)
	}
	if !picked {
		t.Error("确定应触发 onSelect")
	}
}

func TestDatePickerNilSignal(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nil 信号应 panic")
		}
	}()
	view := func() {
		DatePicker(nil)
	}
	ui.NewTester(view, 200, 100).Frame()
}

// Picker：滚轮只改草稿；取消不写回 selected，确定才提交并回调。
func TestPickerCancelRollback(t *testing.T) {
	val := ui.NewSignal(0)
	var got []int
	closed := 0
	view := func() {
		Picker(val, []string{"甲", "乙", "丙"}, PickerTitle("选择"),
			PickerOnSelect(func(values []int) { got = values }),
			PickerOnClose(func() { closed++ }))
	}
	tt := ui.NewTester(view, 390, 600)
	tt.Frame()
	if err := tt.Click("乙"); err != nil {
		t.Fatalf("点击滚轮项乙失败: %v", err)
	}
	if val.Get() != 0 {
		t.Fatalf("滚动草稿不应改写 selected，取消前 val=%d", val.Get())
	}
	if err := tt.Click(loc().Cancel); err != nil {
		t.Fatalf("点击取消失败: %v", err)
	}
	if val.Get() != 0 {
		t.Errorf("取消后 val=%d, want 0（保持原值）", val.Get())
	}
	if closed != 1 || len(got) != 0 {
		t.Errorf("取消后 closed=%d got=%v, want 1/空", closed, got)
	}
	// 再次改草稿并确定：写回 selected 并回调确认值。
	if err := tt.Click("乙"); err != nil {
		t.Fatalf("再次点击乙失败: %v", err)
	}
	if val.Get() != 0 {
		t.Errorf("确定前 val=%d, want 0", val.Get())
	}
	if err := tt.Click(loc().ConfirmPicker); err != nil {
		t.Fatalf("点击确定失败: %v", err)
	}
	if val.Get() != 1 || len(got) != 1 || got[0] != 1 {
		t.Errorf("确定后 val=%d got=%v, want 1/[1]", val.Get(), got)
	}
	if closed != 2 {
		t.Errorf("确定后 closed=%d, want 2", closed)
	}
}

// DatePicker：滚轮草稿不写外部信号；取消保持原值，确定才提交并回调。
func TestDatePickerCancelRollback(t *testing.T) {
	date := ui.NewSignal(time.Date(2026, 12, 20, 0, 0, 0, 0, time.Local))
	picked := 0
	closed := 0
	view := func() {
		DatePicker(date, DatePickerTitle("选择日期"),
			DatePickerOnSelect(func() { picked++ }),
			DatePickerOnClose(func() { closed++ }))
	}
	tt := ui.NewTester(view, 390, 320)
	tt.Frame()
	if err := tt.Click("2027"); err != nil {
		t.Fatalf("点击年份 2027 失败: %v", err)
	}
	if date.Get().Year() != 2026 {
		t.Fatalf("滚动草稿不应改写外部信号，Year=%d", date.Get().Year())
	}
	if err := tt.Click(loc().Cancel); err != nil {
		t.Fatalf("点击取消失败: %v", err)
	}
	if date.Get().Year() != 2026 {
		t.Errorf("取消后 Year=%d, want 2026", date.Get().Year())
	}
	if picked != 0 || closed != 1 {
		t.Errorf("取消后 picked=%d closed=%d, want 0/1", picked, closed)
	}
	if err := tt.Click("2027"); err != nil {
		t.Fatalf("再次点击年份 2027 失败: %v", err)
	}
	if date.Get().Year() != 2026 {
		t.Errorf("确定前 Year=%d, want 2026", date.Get().Year())
	}
	if err := tt.Click(loc().ConfirmPicker); err != nil {
		t.Fatalf("点击确定失败: %v", err)
	}
	if date.Get().Year() != 2027 || picked != 1 || closed != 2 {
		t.Errorf("确定后 Year=%d picked=%d closed=%d, want 2027/1/2", date.Get().Year(), picked, closed)
	}
}
