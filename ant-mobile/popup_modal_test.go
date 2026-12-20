package antmobile

import (
	"testing"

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
