package antmobile

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// PasscodeInput 输入同步（键盘输入走真机测试；这里验证构建与信号）。
func TestPasscodeInput(t *testing.T) {
	code := ui.NewSignal("")
	view := func() {
		PasscodeInput(code, PasscodePassword(true), PasscodeLength(6))
	}
	ui.NewTester(view, 390, 80).Frame()
	code.Set("123456")
	tt := ui.NewTester(view, 390, 80)
	tt.Frame()
}

func TestPasscodeNilSignal(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nil 信号应 panic")
		}
	}()
	view := func() {
		PasscodeInput(nil)
	}
	ui.NewTester(view, 200, 60).Frame()
}

// JumboTabs 受控选中。
func TestJumboTabs(t *testing.T) {
	cur := ui.NewSignal(0)
	view := func() {
		JumboTabs(cur, []JumboTab{
			{Title: "月付", Description: "每月自动续费"},
			{Title: "年付", Description: "立省两个月"},
		}, JumboTabsOnChange(func(i int) {}))
	}
	tt := ui.NewTester(view, 390, 120)
	tt.Frame()
	if err := tt.Click("年付"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	if cur.Get() != 1 {
		t.Errorf("selected = %d, want 1", cur.Get())
	}
}

// SideBar 受控选中。
func TestSideBarSelect(t *testing.T) {
	cur := ui.NewSignal(0)
	view := func() {
		SideBar(cur, []string{"分类一", "分类二", "分类三"}, SideBarOnChange(func(i int) {}))
	}
	tt := ui.NewTester(view, 200, 250)
	tt.Frame()
	if err := tt.Click("分类二"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	if cur.Get() != 1 {
		t.Errorf("selected = %d, want 1", cur.Get())
	}
}

// Footer 链接点击。
func TestFooterLinks(t *testing.T) {
	clicked := -1
	view := func() {
		Footer(FooterLinks([]string{"官网", "隐私政策"}), FooterOnLink(func(i int) { clicked = i }))
	}
	tt := ui.NewTester(view, 390, 120)
	tt.Frame()
	if err := tt.Click("隐私政策"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	if clicked != 1 {
		t.Errorf("clicked = %d, want 1", clicked)
	}
}
