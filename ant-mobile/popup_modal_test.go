package antmobile

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// focusedNames 返回当前辅助技术焦点所在的可见控件名（可能为空）。
func focusedNames(tt *ui.Tester) []string {
	var out []string
	for _, a := range tt.AccessAll() {
		if a.Focused {
			out = append(out, a.Name)
		}
	}
	return out
}

// TestPopupModalFocusTrapAndRestore 覆盖审查发现的「伪模态」缺陷：Popup 必须
// 把焦点移入弹层、Tab 只在弹层内循环、背景不可达，关闭后焦点回到触发按钮。
func TestPopupModalFocusTrapAndRestore(t *testing.T) {
	open := ui.NewSignal(false)
	view := func() {
		Button("打开弹层", ButtonOnClick(func() { open.Set(true) }))
		Button("背景按钮", ButtonOnClick(func() {}))
		Dialog(open, "确认", DialogContent("继续吗？"), DialogCancelText(loc().Cancel), DialogOnCancel(func() {}))
	}
	tt := ui.NewTester(view, 390, 500)
	tt.Frame()
	tt.Frame()
	if err := tt.Focus("打开弹层"); err != nil {
		t.Fatalf("聚焦打开弹层失败: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()
	if !open.Get() {
		t.Fatal("Enter 未打开 Dialog")
	}
	if tt.Focused("打开弹层") || tt.Focused("背景按钮") {
		t.Fatalf("打开后焦点仍在背景: %v", focusedNames(tt))
	}
	inside := func(name string) bool {
		return name == loc().Cancel || name == loc().Ok || name == "确认"
	}
	names := focusedNames(tt)
	if len(names) == 0 {
		t.Fatalf("打开 Dialog 后焦点未进入弹层: AccessAll=%+v", tt.AccessAll())
	}
	for _, n := range names {
		if !inside(n) {
			t.Fatalf("焦点应落在弹层内，实际 %q（all=%v）", n, names)
		}
	}

	// Tab 五轮只能停在弹层内，不能逃到「背景按钮」/ 触发按钮。
	seen := map[string]bool{}
	for i := 0; i < 5; i++ {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		fn := focusedNames(tt)
		if len(fn) == 0 {
			t.Fatalf("Tab #%d 后焦点丢失", i+1)
		}
		for _, n := range fn {
			if !inside(n) {
				t.Fatalf("Tab #%d 后焦点逃出弹层: %q（all=%v）", i+1, n, fn)
			}
			seen[n] = true
		}
	}
	if !seen[loc().Cancel] && !seen[loc().Ok] {
		t.Fatalf("Tab 未能在 Dialog 按钮间循环，访问过的焦点: %v", seen)
	}

	// Esc 关闭后焦点回到触发元素。
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	if open.Get() {
		t.Fatal("Esc 未关闭 Dialog")
	}
	if !tt.Focused("打开弹层") {
		t.Errorf("关闭后焦点未回到触发按钮: %v", focusedNames(tt))
	}
}

// 审计 Critical-1：Apply 安装窗口级宿主后，DialogAlert / DialogConfirm /
// ModalShow / ModalAlert / ModalConfirm 必须能从按钮回调里真正弹出（不是
// 只返回一个要嵌进视图的 Element，更不能 ui.Show outside a view panic）。
func TestImperativeDialogsFromEventHandlers(t *testing.T) {
	ok, cancel := 0, 0
	view := func() {
		Apply(Light())
		Button("弹一条", ButtonOnClick(func() {
			DialogAlert("提示", "动态弹窗内容", DialogOnConfirm(func() { ok++ }))
		}))
		Button("确认框", ButtonOnClick(func() {
			DialogConfirm("确认", "动态确认内容",
				DialogOnConfirm(func() { ok++ }), DialogOnCancel(func() { cancel++ }))
		}))
		Button("模态框", ButtonOnClick(func() {
			ModalShow("提示", "动态模态内容", ModalOnConfirm(func() { ok++ }))
		}))
		Button("模态确认", ButtonOnClick(func() {
			ModalConfirm("提示", "动态确认模态内容",
				ModalOnConfirm(func() { ok++ }), ModalOnCancel(func() { cancel++ }))
		}))
		Button("模态 alert", ButtonOnClick(func() {
			ModalAlert("提示", "动态模态Alert", ModalOnConfirm(func() { ok++ }))
		}))
	}
	tt := ui.NewTester(view, 390, 520)
	tt.Frame()
	tt.Frame()
	open := func(trigger, content string) {
		t.Helper()
		if err := tt.Click(trigger); err != nil {
			t.Fatalf("点击 %q: %v", trigger, err)
		}
		tt.Frame()
		tt.Frame()
		if _, found := tt.Find(content); !found {
			t.Fatalf("宿主对话框未显示 %q：texts=%v", content, tt.Texts())
		}
	}
	closed := func(content string) {
		t.Helper()
		tt.Frame()
		tt.Frame()
		if _, found := tt.Find(content); found {
			t.Fatalf("关闭后仍显示 %q：texts=%v", content, tt.Texts())
		}
	}
	dismiss := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("点击 %q: %v", label, err)
		}
	}

	open("弹一条", "动态弹窗内容")
	dismiss(loc().Ok)
	closed("动态弹窗内容")
	if ok != 1 {
		t.Fatalf("DialogAlert 确认回调 = %d, want 1", ok)
	}

	open("确认框", "动态确认内容")
	dismiss(loc().Cancel)
	closed("动态确认内容")
	if cancel != 1 || ok != 1 {
		t.Fatalf("DialogConfirm cancel=%d ok=%d, want 1/1", cancel, ok)
	}

	open("模态框", "动态模态内容")
	dismiss(loc().Ok)
	closed("动态模态内容")
	if ok != 2 {
		t.Fatalf("ModalShow 确认回调 = %d, want 2", ok)
	}

	open("模态确认", "动态确认模态内容")
	dismiss(loc().Cancel)
	closed("动态确认模态内容")
	if cancel != 2 || ok != 2 {
		t.Fatalf("ModalConfirm cancel=%d ok=%d, want 2/2", cancel, ok)
	}

	open("模态 alert", "动态模态Alert")
	dismiss(loc().Ok)
	closed("动态模态Alert")
	if ok != 3 {
		t.Fatalf("ModalAlert 确认回调 = %d, want 3", ok)
	}
}

// 真实应用（gallery）的 Apply 在 ui.Watch 的 apply 里、根由 DynamicOn 重建；
// 宿主必须活过这次重建，主题切换后仍能从按钮回调弹 DialogAlert。
func TestImperativeDialogAfterThemeRebuild(t *testing.T) {
	dark := ui.NewSignal(false)
	rev := ui.NewSignal(0)
	confirmed := 0
	view := func() {
		ui.Watch(dark.Get, func(d bool, _ bool) {
			if d {
				Apply(Dark())
			} else {
				Apply(Light())
			}
			rev.Update(func(n int) int { return n + 1 })
		})
		ui.DynamicOn(rev.Get, func(int) {
			Button("主题后弹窗", ButtonOnClick(func() {
				DialogAlert("提示", "主题切换后仍可弹", DialogOnConfirm(func() { confirmed++ }))
			}))
		})
	}
	tt := ui.NewTester(view, 390, 500)
	tt.Frame()
	tt.Frame()
	dark.Set(true)
	tt.Frame()
	tt.Frame()
	if err := tt.Click("主题后弹窗"); err != nil {
		t.Fatalf("主题重建后按钮应可点: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if _, found := tt.Find("主题切换后仍可弹"); !found {
		t.Fatalf("主题重建后宿主丢失，弹窗未显示：texts=%v", tt.Texts())
	}
	if err := tt.Click(loc().Ok); err != nil {
		t.Fatalf("点击确认: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if confirmed != 1 {
		t.Fatalf("确认回调 = %d, want 1", confirmed)
	}
}

// 审计 Important-2：PopupShowCloseIcon 的关闭按钮必须挂在 content 之后，
// 否则满宽 header / 按钮会盖住它，点击落不到图标上。
func TestPopupCloseIconAboveContent(t *testing.T) {
	for _, pos := range []PopupPosition{PopupBottom, PopupTop} {
		t.Run(string(pos), func(t *testing.T) {
			open := ui.NewSignal(true)
			closed, contentClicks := 0, 0
			view := func() {
				Popup(open, func() {
					ui.ButtonBase().Style(s.Width(s.Fill), s.Height(48)).
						Label("内容块").Children(func() { ui.Text("内容块") }).
						OnClick(func() { contentClicks++ })
				}, PopupPositionOf(pos), PopupShowCloseIcon(true), PopupOnClose(func() { closed++ }))
			}
			tt := ui.NewTester(view, 390, 500)
			tt.Frame()
			tt.Frame()
			if err := tt.Click(loc().Close); err != nil {
				t.Fatalf("关闭图标应可点（不被满宽内容盖住）: %v", err)
			}
			if open.Get() || closed != 1 || contentClicks != 0 {
				t.Errorf("点关闭后 open=%v closed=%d contentClicks=%d, want false/1/0", open.Get(), closed, contentClicks)
			}
		})
	}
}

// 审计 Important-3：DialogClear 清完后不能丢失仍存活的登记，且只影响当前
// 窗口；重新打开同一个 Dialog 再清仍要生效。
func TestDialogClearStaysEffectiveAndWindowScoped(t *testing.T) {
	makeWindow := func(open *ui.Signal[bool]) *ui.Tester {
		view := func() {
			Dialog(open, "窗口标题", DialogBody(func(body ui.Element) {
				Button("清空本窗口", ButtonOnClick(func() { DialogClear() }))
			}))
		}
		tt := ui.NewTester(view, 390, 500)
		tt.Frame()
		tt.Frame()
		return tt
	}
	one := ui.NewSignal(true)
	two := ui.NewSignal(true)
	t1 := makeWindow(one)
	t2 := makeWindow(two)

	if err := t1.Click("清空本窗口"); err != nil {
		t.Fatalf("窗口1 清空按钮应可点: %v", err)
	}
	t1.Frame()
	if one.Get() {
		t.Error("DialogClear 后窗口1 的 Dialog 应关闭")
	}
	if !two.Get() {
		t.Error("窗口1 的 DialogClear 不应关闭窗口2 的 Dialog（跨窗口误关）")
	}
	t2.Frame()
	if err := t2.Click("清空本窗口"); err != nil {
		t.Fatalf("窗口2 清空按钮应可点: %v", err)
	}
	t2.Frame()
	if two.Get() {
		t.Error("窗口2 的 DialogClear 应关闭窗口2 的 Dialog")
	}

	// 清过一次后，原先的 Dialog 仍登记着：重新打开再清必须仍有效。
	one.Set(true)
	t1.Frame()
	t1.Frame()
	if _, found := t1.Find("清空本窗口"); !found {
		t.Fatalf("重新打开后对话框未显示：texts=%v", t1.Texts())
	}
	if err := t1.Click("清空本窗口"); err != nil {
		t.Fatalf("第二次清空失败: %v", err)
	}
	t1.Frame()
	if one.Get() {
		t.Error("第二次 DialogClear 失效（旧实现清空了注册表）")
	}
}

// 审计 Minor-10：点遮罩的关闭路径必须和 Esc/取消按钮一致，触发 OnCancel
// 以及统一的 OnClose；Modal 同理。
func TestDialogAndModalMaskDismissCallbacks(t *testing.T) {
	t.Run("Dialog", func(t *testing.T) {
		open := ui.NewSignal(true)
		cancels, closes := 0, 0
		view := func() {
			Dialog(open, "标题", DialogContent("正文"), DialogCloseOnMaskClick(true),
				DialogOnCancel(func() { cancels++ }), DialogOnClose(func() { closes++ }))
		}
		tt := ui.NewTester(view, 390, 500)
		tt.Frame()
		tt.ClickAt(ui.Point{X: 10, Y: 10})
		tt.Frame()
		if open.Get() || cancels != 1 || closes != 1 {
			t.Errorf("遮罩关闭: open=%v cancels=%d closes=%d, want false/1/1", open.Get(), cancels, closes)
		}
	})
	t.Run("Modal", func(t *testing.T) {
		open := ui.NewSignal(true)
		cancels, closes := 0, 0
		view := func() {
			Modal(open, "标题", ModalContent("正文"), ModalCloseOnMaskClick(true),
				ModalOnCancel(func() { cancels++ }), ModalOnClose(func() { closes++ }))
		}
		tt := ui.NewTester(view, 390, 500)
		tt.Frame()
		tt.ClickAt(ui.Point{X: 10, Y: 10})
		tt.Frame()
		if open.Get() || cancels != 1 || closes != 1 {
			t.Errorf("遮罩关闭: open=%v cancels=%d closes=%d, want false/1/1", open.Get(), cancels, closes)
		}
	})
}
