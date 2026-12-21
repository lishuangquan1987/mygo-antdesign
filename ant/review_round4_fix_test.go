package ant_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func round4FillBounds(t *testing.T, tt *ui.Tester, el ui.Element) rgb {
	t.Helper()
	b := el.Bounds()
	c := tt.Image().RGBAAt(int(b.X+4), int(b.Y+b.H/2))
	return rgb{c.R, c.G, c.B}
}

// 非活动窗口里动态新建的 ant 主按钮，激活后必须回到激活色；淡化由 MyGo
// 的绘制期 InactiveAccent 完成，不能在构造期把灰 Accent 烘焙进样式。
func TestRound4InactiveBuiltAntButtonRestoresActiveColor(t *testing.T) {
	show := ui.NewSignal(true)
	var inside ui.Element
	view := func() {
		ant.Apply(ant.Light())
		ui.Dynamic(func() {
			if !show.Get() {
				return
			}
			ant.Form(func() {
				ant.FormItem("标签", func() {
					inside = ant.Button("里面主按钮", ant.Primary())
				})
			})
		})
	}
	tt := ui.NewTester(view, 420, 360)
	tt.Frame()
	active := round4FillBounds(t, tt, inside)

	show.Set(false)
	tt.Frame()
	tt.SetWindowActive(false)
	tt.Frame()
	show.Set(true)
	tt.Frame()
	inactive := round4FillBounds(t, tt, inside)

	tt.SetWindowActive(true)
	tt.Frame()
	if restored := round4FillBounds(t, tt, inside); restored != active {
		t.Fatalf("active built ant button restored to %v, want %v (inactive %v)", restored, active, inactive)
	}
}

// FormItem 作用域内嵌的 MyGo 原生 PrimaryButton 在非活动窗口必须与作用域外
// 一样走 accentFaded plain 外观。
func TestRound4FormItemNativePrimaryButtonInactiveMatchesOutside(t *testing.T) {
	var outPB, inPB ui.Element
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
			outPB = ui.PrimaryButton("外面主按钮")
			ant.Form(func() {
				ant.FormItem("原生", func() {
					inPB = ui.PrimaryButton("里面主按钮")
				})
			})
		})
	}
	tt := ui.NewTester(view, 440, 400)
	tt.Frame()
	activeOut := round4FillBounds(t, tt, outPB)
	activeIn := round4FillBounds(t, tt, inPB)
	if activeOut != activeIn {
		t.Fatalf("active native PrimaryButton out=%v in=%v", activeOut, activeIn)
	}

	tt.SetWindowActive(false)
	tt.Frame()
	inactiveOut := round4FillBounds(t, tt, outPB)
	inactiveIn := round4FillBounds(t, tt, inPB)
	if inactiveOut == activeOut {
		t.Fatalf("outside native PrimaryButton did not fade in inactive window: %v", inactiveOut)
	}
	if inactiveIn != inactiveOut {
		t.Fatalf("inside native PrimaryButton=%v, want outside plain look=%v", inactiveIn, inactiveOut)
	}
}

// 顶层 Form 作用域跟随窗口主题：不经 Apply、只直接 SetTheme 时也要更新。
func TestRound4FormThemeFollowsSetThemeWithoutApply(t *testing.T) {
	var ctx *ui.Context
	var out, in ui.Element
	view := func() {
		ctx = ui.Current()
		ui.Column().Style(s.Padding(20), s.Gap(16)).Children(func() {
			out = ui.Box().Style(s.Width(24), s.Height(24), s.Background(s.Palette.Accent))
			ant.Form(func() {
				ant.FormItem("主题", func() {
					in = ui.Box().Style(s.Width(24), s.Height(24), s.Background(s.Palette.Accent))
				})
			})
		})
	}
	tt := ui.NewTester(view, 420, 300)
	tt.Frame()
	beforeOut := round4FillBounds(t, tt, out)
	beforeIn := round4FillBounds(t, tt, in)
	if beforeOut != beforeIn {
		t.Fatalf("initial outer=%v inner=%v, want equal", beforeOut, beforeIn)
	}

	ctx.SetTheme(ui.DarkTheme())
	tt.Frame()
	afterOut := round4FillBounds(t, tt, out)
	afterIn := round4FillBounds(t, tt, in)
	if afterOut == beforeOut {
		t.Fatal("SetTheme(Dark) did not change outer")
	}
	if afterIn != afterOut {
		t.Fatalf("Form inner=%v did not follow window theme=%v without Apply", afterIn, afterOut)
	}
	tt.Close()
}

// 隐藏中的 Form 在窗口主题变化后才挂载，之后还要继续跟随窗口 SetTheme，
// 不能把挂载那一刻的主题当成固定局部主题。
func TestRound4FormThemeFollowsAfterHiddenMount(t *testing.T) {
	var ctx *ui.Context
	show := ui.NewSignal(false)
	var out, in ui.Element
	view := func() {
		ctx = ui.Current()
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20), s.Gap(16)).Children(func() {
			out = ui.Box().Style(s.Width(24), s.Height(24), s.Background(s.Palette.Accent))
			ui.Show(show, func() {
				ant.Form(func() {
					ant.FormItem("隐藏主题", func() {
						in = ui.Box().Style(s.Width(24), s.Height(24), s.Background(s.Palette.Accent))
					})
				})
			})
		})
	}
	tt := ui.NewTester(view, 420, 320)
	tt.Frame()
	ctx.SetTheme(ui.DarkTheme())
	tt.Frame()
	show.Set(true)
	tt.Frame()
	darkOut, darkIn := round4FillBounds(t, tt, out), round4FillBounds(t, tt, in)
	if darkIn != darkOut {
		t.Fatalf("mounted under Dark: inner=%v outer=%v", darkIn, darkOut)
	}

	ctx.SetTheme(ui.LightTheme())
	tt.Frame()
	lightOut, lightIn := round4FillBounds(t, tt, out), round4FillBounds(t, tt, in)
	if lightOut == darkOut {
		t.Fatal("SetTheme(Light) did not change outer")
	}
	if lightIn != lightOut {
		t.Fatalf("after hidden mount Form froze %v instead of following %v", lightIn, lightOut)
	}
	tt.Close()
}

// ant.Sub 自身也走 marker 复用池：非活动窗口下反复 Dynamic 重建不应让
// MyGo engine.dims 随新主题指针持续增长。
func TestRound4SubInactiveDynamicDimsBounded(t *testing.T) {
	show := ui.NewSignal(true)
	view := func() {
		ant.Apply(ant.Light())
		ui.Dynamic(func() {
			if !show.Get() {
				return
			}
			ant.Sub(ant.Light()).Children(func() {
				ui.Box().Label("sub盒").Style(s.Width(24), s.Height(24), s.Background(s.Palette.Accent))
			})
		})
	}
	tt := ui.NewTester(view, 320, 220)
	tt.Frame()
	tt.SetWindowActive(false)
	tt.Frame()
	base := testerDimsLen(t, tt)
	for i := 0; i < 100; i++ {
		show.Set(!show.Get())
		tt.Frame()
	}
	if got := testerDimsLen(t, tt); got > base+1 {
		t.Fatalf("inactive Sub dynamic rebuilds grew engine.dims cache %d -> %d", base, got)
	}
	tt.SetWindowActive(true)
	tt.Frame()
}
