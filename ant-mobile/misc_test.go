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

// 审计 Minor-7：Tab 键可以把焦点放到非 selected 的 page tab 上，方向键
// 必须从“当前焦点所在 tab”出发，而不是从 selected 出发。
func TestJumboTabsArrowStartsFromFocusedTab(t *testing.T) {
	cur := ui.NewSignal(2)
	view := func() {
		JumboTabs(cur, []JumboTab{{Title: "一"}, {Title: "二"}, {Title: "三"}, {Title: "四"}})
	}
	tt := ui.NewTester(view, 390, 120)
	tt.Frame()
	if err := tt.Focus("一"); err != nil {
		t.Fatalf("聚焦第一个页签失败: %v", err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if cur.Get() != 1 {
		t.Fatalf("焦点在「一」按 Right 应选中「二」=1（从 selected=2 出发会错到 3），got %d", cur.Get())
	}
	if !tt.Focused("二") {
		t.Errorf("向右移动后焦点应在「二」: %v", tt.Focused("二"))
	}
}

// 审计 Minor-9：PasscodeInput 不得再在外框画一层按“已输入长度”定位的
// 重复光标；光标由 OneTimeCodeInput 按真实 caret 自己画。
func TestPasscodeInputNoStrayCaretAfterArrow(t *testing.T) {
	code := ui.NewSignal("")
	var el ui.Element
	view := func() {
		el = PasscodeInput(code, PasscodeAriaLabel("验证码"))
	}
	tt := ui.NewTester(view, 360, 100)
	tt.Frame()
	tt.Frame()
	if err := tt.Focus("验证码"); err != nil {
		t.Fatalf("聚焦验证码失败: %v", err)
	}
	tt.Type("12")
	tt.Frame()
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	tt.Frame()
	if code.Get() != "12" {
		t.Fatalf("code = %q, want 12", code.Get())
	}
	b := el.Bounds()
	// 正向：按 Left 后原生 caret 必须真的落在第 2 格（索引 1）内。
	if cr, ok := tt.TextCaret(); !ok || cr.X < b.X+1+40 || cr.X >= b.X+1+80 {
		t.Fatalf("按 Left 后原生 caret 应在第 2 格内，rect=%+v bounds=%+v ok=%v", cr, b, ok)
	}
	// 第 3 格（索引 2）为空：光标应随 caret 回到第 2 格，这里应是背景色，
	// 而不是旧实现外层 DrawOver 留下的主色竖条（{22,119,255}）。
	px := tt.Image().RGBAAt(int(b.X)+1+20+40*2, int(b.Y)+int(b.H)/2)
	if px.R < 100 && px.B > 180 {
		t.Fatalf("按 Left 后第 3 格仍有旧光标主色像素 %+v（外层光标按 len(runes) 停在错格）", px)
	}
	// 第 2 格应有主色 caret 像素（正向断言，而不只是“旧位置没有”）。
	hasPrimary := false
	for x := int(b.X) + 1 + 40; x < int(b.X)+1+80 && !hasPrimary; x++ {
		for y := int(b.Y) + 2; y < int(b.Y)+int(b.H)-2; y++ {
			c := tt.Image().RGBAAt(x, y)
			if c.R < 100 && c.B > 180 {
				hasPrimary = true
				break
			}
		}
	}
	if !hasPrimary {
		t.Fatal("按 Left 后第 2 格没有原生 caret 的主色像素")
	}
}
