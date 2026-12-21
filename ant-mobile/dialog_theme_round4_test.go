package antmobile

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var redColorForTest = s.RGB(255, 0, 0)

// 窗口级的命令式 Dialog/Modal 不能在调用时冻结旧窗口主题：主题换代重放后
// 内容必须按新窗口主题重建（Dark=true 且颜色来自新主题）；Sub 局部主题才固定。
func TestImperativeDialogReplayUsesCurrentWindowTheme(t *testing.T) {
	dark := ui.NewSignal(false)
	rev := ui.NewSignal(0)
	bodyCalls := 0
	gotDark := false
	gotPrimary := Light().build().Accent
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
			Button("打开主题弹窗", ButtonOnClick(func() {
				DialogAlert("提示", "窗口主题弹窗", DialogBody(func(body ui.Element) {
					bodyCalls++
					c := ui.Current()
					th := c.Theme()
					gotDark = th.Dark
					if tok := tokenOf(c); tok != nil {
						gotPrimary = tok.Primary
					}
				}))
			}))
		})
	}
	tt := ui.NewTester(view, 390, 500)
	tt.Frame()
	tt.Frame()
	if err := tt.Click("打开主题弹窗"); err != nil {
		t.Fatalf("打开主题弹窗: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Find("窗口主题弹窗"); !ok {
		t.Fatalf("Dialog 未显示: %v", tt.Texts())
	}
	if bodyCalls != 1 || gotDark {
		t.Fatalf("初始主题：bodyCalls=%d dark=%v，want 1/false", bodyCalls, gotDark)
	}

	dark.Set(true)
	tt.Frame()
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Find("窗口主题弹窗"); !ok {
		t.Fatalf("主题换代后 Dialog 丢失: %v", tt.Texts())
	}
	if bodyCalls != 2 || !gotDark {
		t.Fatalf("重放未按新窗口主题重建：bodyCalls=%d dark=%v，want 2/true", bodyCalls, gotDark)
	}
	wantDark := Dark().build().Accent
	if gotPrimary != wantDark {
		t.Fatalf("重放主题 Primary=%v，want Dark Accent=%v", gotPrimary, wantDark)
	}
	if err := tt.Click(loc().Ok); err != nil {
		t.Fatalf("确认关闭: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("窗口主题弹窗"); ok {
		t.Fatal("确认后 Dialog 仍显示")
	}
}

// Sub 局部主题传递的请求在窗口主题换代后仍固定为该局部主题，不被窗口新主题覆盖。
func TestSubImperativeDialogKeepsLocalThemeAcrossWindowSwitch(t *testing.T) {
	dark := ui.NewSignal(false)
	rev := ui.NewSignal(0)
	var gotPrimary, wantRed = Light().build().Accent, Light(WithPrimary(redColorForTest)).build().Accent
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
			Sub(Light(WithPrimary(redColorForTest))).Children(func() {
				Button("红主题窗口", ButtonOnClick(func() {
					DialogAlert("提示", "局部主题重放", DialogBody(func(body ui.Element) {
						if tok := tokenOf(ui.Current()); tok != nil {
							gotPrimary = tok.Primary
						}
					}))
				}))
			})
		})
	}
	tt := ui.NewTester(view, 390, 500)
	tt.Frame()
	tt.Frame()
	if err := tt.Click("红主题窗口"); err != nil {
		t.Fatalf("打开红主题窗口: %v", err)
	}
	tt.Frame()
	tt.Frame()
	dark.Set(true)
	tt.Frame()
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Find("局部主题重放"); !ok {
		t.Fatalf("子主题里的 Dialog 在窗口切换后丢失: %v", tt.Texts())
	}
	if gotPrimary != wantRed {
		t.Fatalf("Sub 局部主题被窗口覆盖：got=%v want=%v", gotPrimary, wantRed)
	}
	if err := tt.Click(loc().Ok); err != nil {
		t.Fatalf("确认关闭: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("局部主题重放"); ok {
		t.Fatal("确认后仍显示")
	}
}
