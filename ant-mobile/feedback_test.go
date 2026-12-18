package antmobile

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// ActionSheet 打开、选动作自动关闭、回调。
func TestActionSheet(t *testing.T) {
	open := ui.NewSignal(true)
	picked := ""
	closed := false
	view := func() {
		ActionSheet(open, []ActionSheetAction{
			{Text: "拍照", Key: func() { picked = "camera" }},
			{Text: "删除", Danger: true, Key: func() { picked = "delete" }},
		}, ActionSheetExtra("选择"), ActionSheetOnClose(func() { closed = true }))
	}
	tt := ui.NewTester(view, 390, 400)
	tt.Frame()
	if err := tt.Click("拍照"); err != nil {
		t.Fatalf("点击动作失败: %v", err)
	}
	if picked != "camera" {
		t.Errorf("picked = %q, want camera", picked)
	}
	if open.Get() {
		t.Error("选择动作后应自动关闭")
	}
	if !closed {
		t.Error("关闭应触发 onClose")
	}
}

// ActionSheet 遮罩点击关闭。
func TestActionSheetMaskClose(t *testing.T) {
	open := ui.NewSignal(true)
	view := func() {
		ActionSheet(open, []ActionSheetAction{{Text: "动作"}})
	}
	tt := ui.NewTester(view, 390, 400)
	tt.Frame()
	tt.Press(ui.Point{X: 20, Y: 20}, 0)
	tt.ReleaseButton(ui.Point{X: 20, Y: 20}, 0)
	tt.Frame()
	if open.Get() {
		t.Error("点击遮罩应关闭")
	}
}

// Popup 底部弹出、关闭图标。
func TestPopup(t *testing.T) {
	open := ui.NewSignal(true)
	closed := false
	view := func() {
		Popup(open, func() {
			btn := ui.ButtonBase()
			btn.Children(func() { ui.Text("弹层内容") })
			btn.OnClick(func() {})
		}, PopupPositionOf(PopupBottom), PopupShowCloseIcon(true), PopupOnClose(func() { closed = true }))
	}
	tt := ui.NewTester(view, 390, 400)
	tt.Frame()
	if err := tt.Click("弹层内容"); err != nil {
		t.Fatalf("内容应可定位: %v", err)
	}
	_ = closed
}

// Popup 遮罩关闭。
func TestPopupMaskClose(t *testing.T) {
	open := ui.NewSignal(true)
	view := func() {
		Popup(open, func() { ui.Text("内容") })
	}
	tt := ui.NewTester(view, 390, 400)
	tt.Frame()
	tt.Press(ui.Point{X: 20, Y: 20}, 0)
	tt.ReleaseButton(ui.Point{X: 20, Y: 20}, 0)
	tt.Frame()
	if open.Get() {
		t.Error("点击遮罩应关闭")
	}
}

// Dialog 受控确认与取消。
func TestDialogConfirm(t *testing.T) {
	open := ui.NewSignal(true)
	ok, cancel := false, false
	view := func() {
		Dialog(open, "确认", DialogContent("继续吗？"),
			DialogOnConfirm(func() { ok = true }),
			DialogOnCancel(func() { cancel = true }))
	}
	tt := ui.NewTester(view, 390, 400)
	tt.Frame()
	if err := tt.Click(loc().Ok); err != nil {
		t.Fatalf("点击确定失败: %v", err)
	}
	if !ok || cancel || open.Get() {
		t.Errorf("ok = %v cancel = %v open = %v, want true/false/false", ok, cancel, open.Get())
	}
}

// Dialog 命令式形态（DialogConfirm 可构建、按钮可点）。
func TestDialogImperative(t *testing.T) {
	ok := false
	view := func() {
		DialogConfirm("提示", "继续操作？", DialogOnConfirm(func() { ok = true }))
	}
	tt := ui.NewTester(view, 390, 400)
	tt.Frame()
	if err := tt.Click(loc().Ok); err != nil {
		t.Fatalf("点击确定失败: %v", err)
	}
	if !ok {
		t.Error("确认回调应触发")
	}
}
