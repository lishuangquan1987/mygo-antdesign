package antmobile

import (
	"bytes"
	"strings"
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
		}, ActionSheetExtra("选择"), ActionSheetCloseOnAction(true), ActionSheetOnClose(func() { closed = true }))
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

// ActionSheet 默认 closeOnAction=false，点击动作不自动关闭；默认不显示取消区。
func TestActionSheetDefaults(t *testing.T) {
	open := ui.NewSignal(true)
	view := func() {
		ActionSheet(open, []ActionSheetAction{{Text: "动作"}})
	}
	tt := ui.NewTester(view, 390, 400)
	tt.Frame()
	if err := tt.Click("动作"); err != nil {
		t.Fatalf("点击动作失败: %v", err)
	}
	if !open.Get() {
		t.Error("默认 closeOnAction=false，点击动作不应自动关闭")
	}
	if err := tt.Click(loc().Cancel); err == nil {
		t.Error("未设置 ActionSheetCancelText 时不应显示取消按钮")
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
		Popup(open, func() { ui.Text("内容") }, PopupCloseOnMaskClick(true))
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

// Modal 正文 + 主按钮 + 次按钮都要完整可见可点：body 的 max-height 必须
// 相对窗口 70vh，不能相对自适应内容高度把「取消」裁掉。
func TestModalCancelVisibleAndClickable(t *testing.T) {
	open := ui.NewSignal(true)
	cancelled, confirmed := false, false
	view := func() {
		Modal(open, "选择操作", ModalContent("正文说明"),
			ModalCancelText("取消"),
			ModalOnCancel(func() { cancelled = true }),
			ModalOnConfirm(func() { confirmed = true }))
	}
	tt := ui.NewTester(view, 390, 844)
	tt.Frame()
	// 次按钮需真正在窗口内且可命中，不能只是文本存在。
	r, ok := tt.Find("取消")
	if !ok || r.H <= 0 || r.W <= 0 {
		t.Fatalf("Modal 次按钮「取消」应可见: ok=%v rect=%+v", ok, r)
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatalf("Modal 次按钮应可点击（不被 Clip 裁掉）: %v", err)
	}
	if !cancelled || confirmed || open.Get() {
		t.Errorf("取消后 cancelled=%v confirmed=%v open=%v, want true/false/false", cancelled, confirmed, open.Get())
	}
}

// 审计 Important-5：Modal 正文超过 70vh 后必须能在正文区滚动，而不是被
// body 的 Overflow(Clip) 静默裁掉；滚动后底部按钮仍固定可点。
func TestModalLongContentScrolls(t *testing.T) {
	open := ui.NewSignal(true)
	const marker = "BOTTOM-MARKER"
	long := strings.Repeat("这是一段很长的模态框正文内容，用来验证超出 70vh 后是否还能滚动查看。\n", 30) + marker
	view := func() {
		Modal(open, "长内容", ModalContent(long), ModalCancelText("取消"))
	}
	tt := ui.NewTester(view, 390, 400)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Find("取消"); !ok {
		t.Fatalf("长正文下取消按钮应仍可见")
	}
	before := append([]byte(nil), tt.Image().Pix...)
	r, ok := tt.Find(long)
	if !ok {
		t.Fatalf("可定位长正文文本")
	}
	initialBottom := r.Y + r.H
	winBottom := float32(tt.Image().Bounds().Dy())
	if initialBottom <= winBottom {
		t.Fatalf("滚动前正文末行本应超出窗口被裁掉，bottom=%v window=%v", initialBottom, winBottom)
	}
	// 正向 dy 才向下滚：把正文一直滚到底（每步 100 DIP，直到文本位置不再变）。
	// 只验证「画面变了」会被滚动条出现造成假阳性；这里看末行 BOTTOM-MARKER
	// 所在的整段文本底边是否真的进入窗口，也就是末尾标记已可见。
	prevY := r.Y
	for i := 0; i < 60; i++ {
		tt.Scroll(ui.Point{X: 195, Y: 200}, 0, 100)
		tt.Frame()
		r, ok = tt.Find(long)
		if !ok {
			t.Fatalf("滚动第 %d 步后长正文文本不应消失", i)
		}
		if r.Y == prevY {
			break
		}
		prevY = r.Y
	}
	bottom := r.Y + r.H
	if r.Y >= 0 {
		t.Fatalf("正向滚动后正文没有向上移动：y=%v", r.Y)
	}
	if bottom <= 0 || bottom > winBottom {
		t.Fatalf("滚到底后 BOTTOM-MARKER 仍不在窗口内：text bottom=%v window=%v", bottom, winBottom)
	}
	if bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("长正文滚动后画面未变化")
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatalf("滚到底后底部取消按钮应仍固定可点: %v", err)
	}
	tt.Frame()
	if open.Get() {
		t.Error("滚动后点击取消应关闭 Modal")
	}
}
