package ant_test

import (
	"errors"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

var errReservedSpace = errors.New("空格键保留给播放器")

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

// TestEditableTextFollowsExternalValue 外部改写绑定信号时，展示态文本与
// 可访问名要跟随；beta.19 的 mygo vet 指出原实现只在构建时 value.Get()
// 一次，故展示改为响应式 Text（不改编辑 / 回调语义）。
func TestEditableTextFollowsExternalValue(t *testing.T) {
	value := ui.NewSignal("旧名字")
	tt := ui.NewTester(editableView(value, nil), 360, 120)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	value.Set("新名字")
	tt.Frame()
	if !tt.HasText("新名字") || tt.HasText("旧名字") {
		t.Fatalf("外部改值后展示文本未跟随: texts=%v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "新名字"); !ok {
		t.Fatalf("外部改值后可访问名未跟随: access=%v", tt.AccessAll())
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

// TestEditableTextUnchangedEnterClosesEditing: antd Editable confirms on
// Enter even without changes; the field must close, and a later keystroke
// must not land in the editor. Clicking again can reopen it.
func TestEditableTextUnchangedEnterClosesEditing(t *testing.T) {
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
	// Editor must be closed now: typing does nothing.
	tt.Type("中")
	tt.Frame()
	if got := value.Get(); got != "保持" {
		t.Fatalf("未改动按 Enter 未退出编辑：value=%q", got)
	}
	// Reopen and test that a changed draft is still saved on Enter.
	if err := tt.Click("保持"); err != nil {
		t.Fatalf("重新单击文字失败: %v", err)
	}
	tt.Frame()
	tt.Type("中")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if got := value.Get(); got != "保持中" {
		t.Fatalf("重新编辑后 value=%q，want 保持中", got)
	}
}

// TestEditableTextAriaLabel: AriaLabel names the focusable display button,
// and the edit-mode TextField keeps the same name.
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
	btn, ok := tt.AccessByRole(ui.RoleButton, "编辑名称")
	if !ok || !btn.Focusable {
		t.Fatalf("AriaLabel 未命名可聚焦展示按钮: ok=%v info=%+v", ok, btn)
	}
	tt.ClickAt(ui.Point{X: btn.Bounds.Center().X, Y: btn.Bounds.Center().Y})
	tt.Frame()
	if got := value.Get(); got != "改名" {
		// 单击只应进入编辑，不应改值。
		t.Fatalf("单击后 value=%q，want 改名", got)
	}
	field, ok := tt.AccessByRole(ui.RoleTextField, "编辑名称")
	if !ok {
		t.Fatal("编辑态 TextField 未继承 AriaLabel 名称")
	}
	if !field.Focusable {
		t.Errorf("编辑态 TextField 不可聚焦: %+v", field)
	}
}

// TestShortcutRecorderAriaLabelNamesFocusable: the ant-drawn recorder names
// its focusable ButtonBase with AriaLabel (no longer only the outer group),
// localizes clear/cancel, records a valid combination, refuses an invalid
// one through Validate and keeps recording, and clears through the localized
// button.
func TestShortcutRecorderAriaLabelNamesFocusable(t *testing.T) {
	keys := ui.NewSignal(ui.KeyShortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyK})
	recording := ui.NewSignal(false)
	loc := ant.DefaultLocale()
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Padding(8)).Children(func() {
			ant.ShortcutRecorder(keys,
				ant.ShortcutRecorderPlaceholder("点击后按下快捷键"),
				ant.ShortcutRecorderAriaLabel("显示启动器快捷键"),
				ant.ShortcutRecorderValidate(func(k ui.KeyShortcut) error {
					if k.Key == ui.KeySpace {
						return errReservedSpace
					}
					return nil
				}),
				ant.ShortcutRecorderOnRecording(func(on bool) { recording.Set(on) }),
			)
		})
	}
	tt := ui.NewTester(view, 360, 100)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleButton, "显示启动器快捷键")
	if !ok {
		t.Fatal("AriaLabel 未命名可聚焦录制按钮")
	}
	if !info.Focusable {
		t.Errorf("按 AriaLabel 命名的按钮不可聚焦: %+v", info)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, loc.Clear); !ok {
		t.Errorf("清空按钮未使用 Locale.Clear（%q）作为朗读名", loc.Clear)
	}

	// Click starts recording; the same button's name remains the AriaLabel.
	tt.ClickAt(ui.Point{X: info.Bounds.Center().X, Y: info.Bounds.Center().Y})
	tt.Frame()
	if !recording.Get() {
		t.Fatal("单击录制框未进入录制态")
	}

	// Ctrl+Space is recordable but Validate refuses it: error shown, still recording.
	tt.Key(ui.Cmd, ui.KeySpace)
	tt.Frame()
	if !keys.Get().IsZero() && keys.Get().Key != ui.KeyK {
		t.Fatalf("被拒绝的组合键改写了 value: %+v", keys.Get())
	}
	if !tt.HasText(errReservedSpace.Error()) {
		t.Errorf("Validate 错误未显示在录制框: texts=%v", tt.Texts())
	}
	if !recording.Get() {
		t.Error("拒绝后应保持录制态")
	}

	// A valid combination is stored and ends recording.
	tt.Key(ui.Cmd|ui.Shift, ui.KeyJ)
	tt.Frame()
	if keys.Get().Key != ui.KeyJ || keys.Get().Mods != (ui.Cmd|ui.Shift) {
		t.Errorf("录制结果 = %+v，want Cmd+Shift+J", keys.Get())
	}
	if recording.Get() {
		t.Error("录制有效快捷键后应结束录制")
	}

	// Clearing via the localized button resets the signal.
	if err := tt.Click(loc.Clear); err != nil {
		t.Fatalf("点击清空按钮失败: %v", err)
	}
	tt.Frame()
	if !keys.Get().IsZero() {
		t.Errorf("清空按钮未清空 value: %+v", keys.Get())
	}
	if !tt.HasText("点击后按下快捷键") {
		t.Errorf("清空后未显示 Placeholder: texts=%v", tt.Texts())
	}

	// Esc cancels recording without changing value.
	tt.ClickAt(ui.Point{X: info.Bounds.Center().X, Y: info.Bounds.Center().Y})
	tt.Frame()
	if !recording.Get() {
		t.Fatal("再次单击未进入录制态")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if recording.Get() || !keys.Get().IsZero() {
		t.Errorf("Esc 未取消录制: recording=%v value=%+v", recording.Get(), keys.Get())
	}
}

// TestMeterAccessibleName: Meter gets a RoleMeter name from MeterLabel; when
// omitted it still has a numeric value/limit name instead of being anonymous.
func TestMeterAccessibleName(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Padding(8)).Children(func() {
			ant.Meter(160, ant.MeterRange(0, 200), ant.MeterLabel("电平 160 / 200，警告"))
			ant.Meter(72)
		})
	}
	tt := ui.NewTester(view, 360, 160)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleMeter, "电平 160 / 200，警告"); !ok {
		t.Fatal("MeterLabel 未成为 RoleMeter 的朗读名")
	}
	if _, ok := tt.AccessByRole(ui.RoleMeter, "72 / 100"); !ok {
		t.Fatal("未传 MeterLabel 时没有缺省的「值 / 上限」朗读名")
	}
}

// TestLinkDisabledNotFocusable: a disabled Link keeps its disabled colour/cursor
// but leaves the Tab order; an enabled Link is still focusable.
func TestLinkDisabledNotFocusable(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Padding(8), s.Gap(8)).Children(func() {
			ant.Link("可点击链接", "https://example.com")
			ant.Link("禁用链接", "/x", ant.Disabled(true))
		})
	}
	tt := ui.NewTester(view, 360, 120)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if err := tt.Focus("可点击链接"); err != nil {
		t.Errorf("可点击 Link 应可聚焦: %v", err)
	}
	if err := tt.Focus("禁用链接"); err == nil {
		t.Error("禁用 Link 不应进入 Tab 聚焦（否则焦点落在看似不可点的文字上）")
	}
	if info, ok := tt.AccessNamed("禁用链接"); !ok || !info.Disabled {
		t.Errorf("禁用 Link 的无障碍 Disabled 状态缺失: ok=%v info=%+v", ok, info)
	}
}
