package antmobile

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// PasscodeInput 可聚焦并键盘输入，信号与 OnChange 同步。
func TestPasscodeInput(t *testing.T) {
	code := ui.NewSignal("")
	changed := 0
	view := func() {
		PasscodeInput(code, PasscodeLength(6), PasscodeAriaLabel("验证码输入"),
			PasscodeOnChange(func() { changed++ }))
	}
	tt := ui.NewTester(view, 390, 80)
	tt.Frame()
	if err := tt.Focus("验证码输入"); err != nil {
		t.Fatalf("验证码输入格应可聚焦: %v", err)
	}
	tt.Type("123456")
	tt.Frame()
	if code.Get() != "123456" {
		t.Errorf("键入后 code = %q, want 123456", code.Get())
	}
	if changed == 0 {
		t.Error("键入应触发 PasscodeOnChange")
	}
	// 外部写信号同步（密码点模式也不应出错）。
	code.Set("654321")
	tt.Frame()
}

// PasscodeInput 密码模式可聚焦输入。
func TestPasscodePasswordInput(t *testing.T) {
	code := ui.NewSignal("")
	view := func() {
		PasscodeInput(code, PasscodePassword(true), PasscodeLength(4), PasscodeAriaLabel("密码"))
	}
	tt := ui.NewTester(view, 390, 80)
	tt.Frame()
	if err := tt.Focus("密码"); err != nil {
		t.Fatalf("密码格应可聚焦: %v", err)
	}
	tt.Type("1234")
	tt.Frame()
	if code.Get() != "1234" {
		t.Errorf("密码模式键入后 code = %q, want 1234", code.Get())
	}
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
