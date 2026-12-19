package antmobile

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// Input 输入同步信号、回调触发、清除按钮。
func TestInput(t *testing.T) {
	changed := false
	value := ui.NewSignal("")
	view := func() {
		Input(value, InputPlaceholder("输入"), InputOnChange(func() { changed = true }))
		Input(ui.NewSignal("清我"), InputAllowClear(true))
	}
	tt := ui.NewTester(view, 300, 100)
	tt.Frame()
	if err := tt.Focus("输入"); err != nil {
		t.Fatalf("聚焦失败: %v", err)
	}
	tt.Type("你好")
	if value.Get() != "你好" {
		t.Errorf("value = %q, want 你好", value.Get())
	}
	if !changed {
		t.Error("输入应触发 onChange")
	}
}

// Input 密码模式与禁用。
func TestInputPasswordDisabled(t *testing.T) {
	value := ui.NewSignal("")
	view := func() {
		Input(value, InputPassword(true))
		Input(ui.NewSignal(""), InputDisabled(true))
	}
	tt := ui.NewTester(view, 300, 100)
	tt.Frame()
}

// TextArea 输入与字数统计。
func TestTextArea(t *testing.T) {
	value := ui.NewSignal("")
	view := func() {
		TextArea(value, TextAreaPlaceholder("描述"), TextAreaRows(3), TextAreaShowCount(true), TextAreaMaxLength(20))
	}
	tt := ui.NewTester(view, 300, 150)
	tt.Frame()
	if err := tt.Focus("描述"); err != nil {
		t.Fatalf("聚焦失败: %v", err)
	}
	tt.Type("内容")
	if value.Get() != "内容" {
		t.Errorf("value = %q, want 内容", value.Get())
	}
}

// SearchBar 输入、清除、取消。
func TestSearchBar(t *testing.T) {
	query := ui.NewSignal("")
	cancelled := false
	view := func() {
		SearchBar(query, SearchBarPlaceholder("搜"), SearchBarShowCancel(true), SearchBarOnCancel(func() { cancelled = true }))
	}
	tt := ui.NewTester(view, 390, 80)
	tt.Frame()
	if err := tt.Focus("搜"); err != nil {
		t.Fatalf("聚焦失败: %v", err)
	}
	tt.Type("词")
	if query.Get() != "词" {
		t.Errorf("query = %q, want 词", query.Get())
	}
	tt.Frame()
	if err := tt.Click(loc().CancelSearch); err != nil {
		t.Fatalf("点击取消失败: %v", err)
	}
	if !cancelled || query.Get() != "" {
		t.Errorf("cancelled = %v query = %q, want true/空", cancelled, query.Get())
	}
}

// Segmented 受控选中与禁用。
func TestSegmented(t *testing.T) {
	cur := ui.NewSignal(0)
	changed := -1
	view := func() {
		Segmented(cur, []string{"日", "周", "月"}, SegmentedOnChange(func(i int) { changed = i }))
		Segmented(ui.NewSignal(0), []string{"A", "B"}, SegmentedDisabled(true), SegmentedBlock(true))
	}
	tt := ui.NewTester(view, 390, 120)
	tt.Frame()
	if err := tt.Click("周"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	if cur.Get() != 1 {
		t.Errorf("selected = %d, want 1", cur.Get())
	}
	if changed != 1 {
		t.Errorf("onChange = %d, want 1", changed)
	}
}

// Segmented nil 信号 panic。
func TestSegmentedNilSignal(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nil 信号应 panic")
		}
	}()
	view := func() {
		Segmented(nil, nil)
	}
	ui.NewTester(view, 200, 60).Frame()
}

// Locale 替换冒烟（SearchBar 的取消文案随 Locale 变化）。
func TestLocaleReplace(t *testing.T) {
	old := CurrentLocale()
	l := DefaultLocale()
	l.CancelSearch = "Back"
	SetLocale(l)
	defer SetLocale(old)
	if !slices.Contains([]string{"Back"}, CurrentLocale().CancelSearch) {
		t.Fatal("SetLocale 应整体替换")
	}
	view := func() {
		SearchBar(ui.NewSignal(""), SearchBarShowCancel(true))
	}
	tt := ui.NewTester(view, 390, 80)
	tt.Frame()
	if err := tt.Focus(loc().Search); err != nil {
		t.Fatalf("聚焦失败: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Back"); err != nil {
		t.Errorf("替换后的取消文案应可定位: %v", err)
	}
}
