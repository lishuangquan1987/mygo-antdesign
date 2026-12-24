package ant_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// editableView builds a single EditableText with generous room so pointer
// targets are unambiguous.
func editableView(value *ui.Signal[string], changes *int, extra ...ant.ControlOption) func() {
	return func() {
		ant.Apply(ant.Light())
		opts := []ant.ControlOption{}
		if changes != nil {
			opts = append(opts, ant.OnChange(func() { *changes++ }))
		}
		opts = append(opts, extra...)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(8)).Children(func() {
			ant.EditableText(value, opts...)
		})
	}
}

// TestEditableTextSingleClickEntersEdit pins the IN-P1-03 fix: clicking the
// text once (not double-clicking, not pressing Enter first) opens the input,
// typing edits it, and Enter commits exactly once.
func TestEditableTextSingleClickEntersEdit(t *testing.T) {
	value := ui.NewSignal("旧名字")
	changes := 0
	tt := ui.NewTester(editableView(value, &changes), 360, 120)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// The resting text is exposed as a focusable button named by its text:
	// the whole row (text + pencil icon) is the click target.
	info, ok := tt.AccessByRole(ui.RoleButton, "旧名字")
	if !ok || !info.Focusable {
		t.Fatalf("EditableText 展示态应是可聚焦按钮（名称=当前文本），got ok=%v info=%+v", ok, info)
	}
	if err := tt.Click("旧名字"); err != nil {
		t.Fatalf("单击文字失败: %v", err)
	}
	tt.Frame()
	tt.Type("X")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if got := value.Get(); got != "旧名字X" {
		t.Fatalf("单击进入编辑后输入 X 回车，value=%q，want %q", got, "旧名字X")
	}
	if changes != 1 {
		t.Errorf("OnChange 触发 %d 次，want 1（一次编辑只回调一次）", changes)
	}
}

// TestEditableTextEnterOnFocusedButton: keyboard users tab to the text (it is
// a ButtonBase, so Enter/Space activates it) and can edit without a pointer.
func TestEditableTextEnterOnFocusedButton(t *testing.T) {
	value := ui.NewSignal("键盘")
	changes := 0
	tt := ui.NewTester(editableView(value, &changes), 360, 120)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if err := tt.Focus("键盘"); err != nil {
		t.Fatalf("聚焦 EditableText 展示态失败: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Type("!")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if got := value.Get(); got != "键盘!" {
		t.Fatalf("键盘 Enter 进入编辑后输入 !，value=%q，want %q", got, "键盘!")
	}
}

// TestEditableTextEscapeCancels: Esc drops the draft and leaves editing, so
// later typing cannot leak into value.
func TestEditableTextEscapeCancels(t *testing.T) {
	value := ui.NewSignal("原名")
	changes := 0
	tt := ui.NewTester(editableView(value, &changes), 360, 120)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if err := tt.Click("原名"); err != nil {
		t.Fatalf("单击文字失败: %v", err)
	}
	tt.Frame()
	tt.Type("改")
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if got := value.Get(); got != "原名" {
		t.Fatalf("Esc 取消后 value=%q，want 原名", got)
	}
	if changes != 0 {
		t.Errorf("Esc 取消也触发了 OnChange %d 次", changes)
	}
	// Still outside editing: typing must not change the signal.
	tt.Type("Z")
	tt.Frame()
	if got := value.Get(); got != "原名" {
		t.Errorf("Esc 退出后键入仍改值: %q", got)
	}
}

// TestEditableTextBlurSaves: focus leaving the edit frame commits the draft
// (sample: 失焦保存).
func TestEditableTextBlurSaves(t *testing.T) {
	value := ui.NewSignal("原名")
	changes := 0
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(8)).Children(func() {
			ant.EditableText(value, ant.OnChange(func() { changes++ }))
			ant.Button("旁边")
		})
	}
	tt := ui.NewTester(view, 360, 160)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if err := tt.Click("原名"); err != nil {
		t.Fatalf("单击文字失败: %v", err)
	}
	tt.Frame()
	tt.Type("新")
	tt.Frame()
	if err := tt.Click("旁边"); err != nil {
		t.Fatalf("点击旁边按钮失败: %v", err)
	}
	tt.Frame()
	if got := value.Get(); got != "原名新" {
		t.Fatalf("失焦后 value=%q，want 原名新", got)
	}
	if changes != 1 {
		t.Errorf("失焦保存后 OnChange=%d，want 1", changes)
	}
}

// TestEditableTextDisabledCannotEdit: a disabled control still renders its
// text and shows the affordance, but a click/typing cannot enter editing.
func TestEditableTextDisabledCannotEdit(t *testing.T) {
	value := ui.NewSignal("不可编辑的标题")
	changes := 0
	tt := ui.NewTester(editableView(value, &changes, ant.Disabled(true)), 360, 120)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if _, ok := tt.Find("不可编辑的标题"); !ok {
		t.Fatal("禁用态未渲染文本")
	}
	if r, ok := tt.Find("不可编辑的标题"); ok {
		tt.ClickAt(ui.Point{X: r.X + 4, Y: r.Y + r.H/2})
	}
	tt.Frame()
	tt.Type("x")
	tt.Frame()
	if got := value.Get(); got != "不可编辑的标题" {
		t.Errorf("禁用态输入改变了 value: %q", got)
	}
	if changes != 0 {
		t.Errorf("禁用态触发了 OnChange %d 次", changes)
	}
}

// TestEditableTextUnchangedEnterKeepsEditing: clicking enters editing with
// the draft equal to value; Enter without typing must not close the field
// (the next keystroke still belongs to the editor). This also keeps the
// native click→Enter→type→Enter flow in native_test.go working.
func TestEditableTextUnchangedEnterKeepsEditing(t *testing.T) {
	value := ui.NewSignal("保持")
	tt := ui.NewTester(editableView(value, nil), 360, 120)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if err := tt.Click("保持"); err != nil {
		t.Fatalf("单击文字失败: %v", err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Type("中")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if got := value.Get(); got != "保持中" {
		t.Fatalf("未改动时按 Enter 不应关闭编辑；随后输入后 value=%q，want 保持中", got)
	}
}

// TestEditableTextAriaLabel: AriaLabel still names the whole control (shared
// option contract / option matrix).
func TestEditableTextAriaLabel(t *testing.T) {
	value := ui.NewSignal("改名")
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Padding(8)).Children(func() {
			ant.EditableText(value, ant.AriaLabel("编辑名称"))
		})
	}
	tt := ui.NewTester(view, 320, 100)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if _, ok := tt.Find("编辑名称"); !ok {
		t.Fatal("AriaLabel 未挂到控件根元素")
	}
}

// TestShortcutRecorderAriaLabelNamesFocusable guards the upstream limitation
// documented on ant.ShortcutRecorderAriaLabel. MyGo v1.0.0-beta.14 labels the
// outer row (role=group) while the focusable field is an inner button, so the
// accessible name of the thing that takes focus is only the shortcut text.
// This test skips while the limitation holds and starts asserting as soon as
// MyGo passes Label to its focusable field.
func TestShortcutRecorderAriaLabelNamesFocusable(t *testing.T) {
	keys := ui.NewSignal(ui.KeyShortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyK})
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Padding(8)).Children(func() {
			ant.ShortcutRecorder(keys, ant.ShortcutRecorderPlaceholder("点击后按下快捷键"), ant.ShortcutRecorderAriaLabel("显示启动器快捷键"))
		})
	}
	tt := ui.NewTester(view, 360, 100)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleButton, "显示启动器快捷键")
	if !ok {
		t.Skip("上游 MyGo v1.0.0-beta.14：AriaLabel 只命名外层 group，可聚焦 field 的朗读名仍是快捷键值；见 ant.ShortcutRecorderAriaLabel 注释")
	}
	if !info.Focusable {
		t.Errorf("按 AriaLabel 命名的按钮不可聚焦: %+v", info)
	}
}
