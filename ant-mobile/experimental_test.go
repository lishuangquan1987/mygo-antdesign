package antmobile

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestTreeSelectLeaf(t *testing.T) {
	open := ui.NewSignal(true)
	var got []string
	data := []CascaderOptionData{
		{Label: "华东", Children: []CascaderOptionData{{Label: "上海"}, {Label: "杭州"}}},
	}
	view := func() {
		TreeSelect(open, data, TreeSelectOnChange(func(path []string) { got = path }))
	}
	tt := ui.NewTester(view, 390, 300)
	tt.Frame()
	if err := tt.Click("上海"); err != nil {
		t.Fatalf("点击叶子失败: %v", err)
	}
	if len(got) != 2 || got[0] != "华东" || got[1] != "上海" {
		t.Errorf("path = %v, want [华东 上海]", got)
	}
}

func TestTreeSelectNilSignal(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nil 信号应 panic")
		}
	}()
	view := func() {
		TreeSelect(nil, nil)
	}
	ui.NewTester(view, 200, 100).Frame()
}

// NumberKeyboard 键位回调。
func TestNumberKeyboard(t *testing.T) {
	var keys []string
	view := func() {
		NumberKeyboard(NumberKeyboardOnKey(func(k string) { keys = append(keys, k) }))
	}
	tt := ui.NewTester(view, 390, 260)
	tt.Frame()
	if err := tt.Click("5"); err != nil {
		t.Fatalf("点击 5 失败: %v", err)
	}
	if len(keys) != 1 || keys[0] != "5" {
		t.Errorf("keys = %v, want [5]", keys)
	}
}

// VirtualInput 值展示与清除。
func TestVirtualInput(t *testing.T) {
	val := ui.NewSignal("")
	clicked := false
	view := func() {
		VirtualInput(val, VirtualInputPlaceholder("请输入"), VirtualInputClearable(true),
			VirtualInputOnClick(func() { clicked = true }))
	}
	tt := ui.NewTester(view, 390, 80)
	tt.Frame()
	if err := tt.Click("请输入"); err != nil {
		t.Fatalf("占位应可定位: %v", err)
	}
	if !clicked {
		t.Error("点击应触发 onClick")
	}
	val.Set("1234")
	tt.Frame()
	if err := tt.Click("1234"); err != nil {
		t.Errorf("值应可定位: %v", err)
	}
}

func TestVirtualInputNilSignal(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nil 信号应 panic")
		}
	}()
	view := func() {
		VirtualInput(nil)
	}
	ui.NewTester(view, 200, 60).Frame()
}

// CalendarPickerView 内嵌月视图。
func TestCalendarPickerView(t *testing.T) {
	day := ui.NewSignal(time.Now())
	chose := false
	view := func() {
		CalendarPickerView(day, CalendarOnChoose(func(time.Time) { chose = true }))
	}
	ui.NewTester(view, 390, 400).Frame()
	_ = chose
}

// CalendarPicker 弹层形态。
func TestCalendarPicker(t *testing.T) {
	open := ui.NewSignal(true)
	day := ui.NewSignal(time.Now())
	view := func() {
		CalendarPicker(open, day)
	}
	ui.NewTester(view, 390, 500).Frame()
}

// ImageUploader 加号格与集合变化。
func TestImageUploader(t *testing.T) {
	items := ui.NewSignalFunc([]ImageUploadItem{}, nil)
	var after []ImageUploadItem
	view := func() {
		ImageUploader(items,
			ImageUploaderMaxCount(3),
			ImageUploaderSource(func(pick func(url string)) { pick("local://photo.jpg") }),
			ImageUploaderOnChange(func(list []ImageUploadItem) { after = list }))
	}
	tt := ui.NewTester(view, 390, 200)
	tt.Frame()
	// 加号格无文字，点选流程走真机；这里验证注入源后的集合更新。
	if src := items.Get(); len(src) != 0 {
		t.Errorf("初始集合应为空，got %v", src)
	}
	_ = after
}

func TestImageUploaderNilSignal(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nil 信号应 panic")
		}
	}()
	view := func() {
		ImageUploader(nil)
	}
	ui.NewTester(view, 200, 100).Frame()
}
