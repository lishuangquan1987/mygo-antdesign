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
