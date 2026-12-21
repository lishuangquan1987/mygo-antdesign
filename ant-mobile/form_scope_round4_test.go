package antmobile

import (
	"image/color"
	"runtime"
	"testing"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func reviewFillOf(t *testing.T, tt *ui.Tester, label string) color.RGBA {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("no element %q", label)
	}
	c := tt.Image().RGBAAt(int(r.X+4), int(r.Y+r.H/2))
	return c
}

func reviewFillBounds(t *testing.T, tt *ui.Tester, el ui.Element) color.RGBA {
	t.Helper()
	b := el.Bounds()
	c := tt.Image().RGBAAt(int(b.X+4), int(b.Y+b.H/2))
	return c
}

// 非活动窗口里动态新建的 ant-mobile 主按钮，激活后必须回到激活色（不能把
// 灰度烘焙进构造期求值的样式）；淡化必须由 MyGo 的绘制期 InactiveAccent 完成。
func TestFormItemScopeInactiveBuiltButtonRestoresActiveColor(t *testing.T) {
	show := ui.NewSignal(true)
	view := func() {
		Apply(Light())
		ui.Dynamic(func() {
			if !show.Get() {
				return
			}
			Form([]FormItemConfig{{
				Label: "主题",
				Child: func() {
					Button("内主", ButtonColor(ColorPrimary))
				},
			}})
		})
	}
	tt := ui.NewTester(view, 360, 260)
	tt.Frame()
	active := reviewFillOf(t, tt, "内主")

	show.Set(false)
	tt.Frame()
	tt.SetWindowActive(false)
	tt.Frame()
	show.Set(true)
	tt.Frame()
	inactive := reviewFillOf(t, tt, "内主")
	_ = inactive // ant-mobile 控件的具体色值不走 MyGo 的 drawnScoped 淡化，只要求激活后正确。

	tt.SetWindowActive(true)
	tt.Frame()
	if restored := reviewFillOf(t, tt, "内主"); restored != active {
		t.Fatalf("active built button restored to %v, want %v (inactive %v)", restored, active, inactive)
	}
}

// FormItem 作用域内嵌的 MyGo 原生 PrimaryButton 在非活动窗口必须与作用域外
// 一样进入 plain (accentFaded) 外观，不能因为 marker 清掉 InactiveAccent 而
// 仍画成实底灰。
func TestFormItemScopeNativePrimaryButtonKeepsInactivePlainLook(t *testing.T) {
	var outPB, inPB ui.Element
	view := func() {
		Apply(Light())
		ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
			outPB = ui.PrimaryButton("外面主按钮")
			Form([]FormItemConfig{{
				Label: "原生",
				Child: func() {
					inPB = ui.PrimaryButton("里面主按钮")
				},
			}})
		})
	}
	tt := ui.NewTester(view, 420, 360)
	tt.Frame()
	activeOut := reviewFillBounds(t, tt, outPB)
	activeIn := reviewFillBounds(t, tt, inPB)
	if activeOut != activeIn {
		t.Fatalf("active native PrimaryButton out=%v in=%v", activeOut, activeIn)
	}

	tt.SetWindowActive(false)
	tt.Frame()
	inactiveOut := reviewFillBounds(t, tt, outPB)
	inactiveIn := reviewFillBounds(t, tt, inPB)
	if inactiveOut == activeOut {
		t.Fatalf("outside native PrimaryButton did not fade in inactive window: %v", inactiveOut)
	}
	if inactiveIn != inactiveOut {
		t.Fatalf("inside native PrimaryButton=%v, want outside plain look=%v", inactiveIn, inactiveOut)
	}
}

// 顶层 FormItem 作用域跟随窗口主题，即使应用从未调用 Apply、只直接 SetTheme。
func TestFormItemScopeFollowsSetThemeWithoutApply(t *testing.T) {
	var ctx *ui.Context
	view := func() {
		ctx = ui.Current()
		ui.Column().Style(s.Padding(20), s.Gap(16)).Children(func() {
			ui.Box().Label("外").Style(s.Width(24), s.Height(24), s.Background(s.Palette.Accent))
			Form([]FormItemConfig{{
				Label: "主题",
				Child: func() {
					ui.Box().Label("内").Style(s.Width(24), s.Height(24), s.Background(s.Palette.Accent))
				},
			}})
		})
	}
	tt := ui.NewTester(view, 360, 260)
	tt.Frame()
	out1, in1 := reviewPixelAt(t, tt, "外"), reviewPixelAt(t, tt, "内")
	if out1 != in1 {
		t.Fatalf("initial outer=%v inner=%v, want equal", out1, in1)
	}

	ctx.SetTheme(ui.DarkTheme())
	tt.Frame()
	out2, in2 := reviewPixelAt(t, tt, "外"), reviewPixelAt(t, tt, "内")
	if out2 == out1 {
		t.Fatal("SetTheme(Dark) did not change outer")
	}
	if in2 != out2 {
		t.Fatalf("FormItem inner=%v did not follow window theme outer=%v without Apply", in2, out2)
	}
	tt.Close()
}

// Form 在窗口主题变化时处于隐藏/未挂载状态，之后才挂载：作用域仍必须跟随
// 当前窗口主题，不能把挂载那一刻的主题当成固定局部主题。
func TestFormItemScopeThemeFollowsAfterHiddenMount(t *testing.T) {
	var ctx *ui.Context
	show := ui.NewSignal(false)
	view := func() {
		ctx = ui.Current()
		Apply(Light())
		ui.Column().Style(s.Padding(20), s.Gap(16)).Children(func() {
			ui.Box().Label("外").Style(s.Width(24), s.Height(24), s.Background(s.Palette.Accent))
			ui.Show(show, func() {
				Form([]FormItemConfig{{
					Label: "隐藏主题",
					Child: func() {
						ui.Box().Label("内").Style(s.Width(24), s.Height(24), s.Background(s.Palette.Accent))
					},
				}})
			})
		})
	}
	tt := ui.NewTester(view, 360, 260)
	tt.Frame()
	ctx.SetTheme(ui.DarkTheme())
	tt.Frame()
	show.Set(true)
	tt.Frame()
	outDark, inDark := reviewPixelAt(t, tt, "外"), reviewPixelAt(t, tt, "内")
	if inDark != outDark {
		t.Fatalf("mounted under Dark: inner=%v outer=%v", inDark, outDark)
	}

	ctx.SetTheme(ui.LightTheme())
	tt.Frame()
	outLight, inLight := reviewPixelAt(t, tt, "外"), reviewPixelAt(t, tt, "内")
	if outLight == outDark {
		t.Fatal("SetTheme(Light) did not change outer")
	}
	if inLight != outLight {
		t.Fatalf("after hidden mount, FormItem froze %v instead of following window theme %v", inLight, outLight)
	}
	tt.Close()
}

// 局部主题请用 antmobile.Sub：固定 base 不跟随窗口 SetTheme，作用域内 FormItem
// 也必须保持局部主题；裸 ui.Themed 不提供可追踪的局部主题来源，已文档化为不支持。
func TestFormItemScopeSubStaysLocalAcrossWindowSetTheme(t *testing.T) {
	var ctx *ui.Context
	view := func() {
		ctx = ui.Current()
		Apply(Light())
		ui.Column().Style(s.Padding(20), s.Gap(16)).Children(func() {
			ui.Box().Label("外").Style(s.Width(24), s.Height(24), s.Background(s.Palette.Accent))
			Sub(Dark()).Children(func() {
				Form([]FormItemConfig{{
					Label: "局部",
					Child: func() {
						ui.Box().Label("内").Style(s.Width(24), s.Height(24), s.Background(s.Palette.Accent))
					},
				}})
			})
		})
	}
	tt := ui.NewTester(view, 360, 260)
	tt.Frame()
	inDark := reviewPixelAt(t, tt, "内")
	if inDark == reviewPixelAt(t, tt, "外") {
		t.Fatalf("precondition failed: Sub(Dark) FormItem inner equals window light outer %v", inDark)
	}

	ctx.SetTheme(ui.LightTheme())
	tt.Frame()
	if got := reviewPixelAt(t, tt, "内"); got != inDark {
		t.Fatalf("Sub local FormItem theme jumped to window theme: %v -> %v", inDark, got)
	}
	tt.Close()
}

// antmobile.Sub 自身也必须经 marker 复用池，非活动窗口下反复 Dynamic 重建
// 不应让 MyGo engine.dims 随新主题指针增长。
func TestSubThemeInactiveDynamicDoesNotGrowDimsCache(t *testing.T) {
	show := ui.NewSignal(true)
	view := func() {
		Apply(Light())
		ui.Dynamic(func() {
			if !show.Get() {
				return
			}
			Sub(Light()).Children(func() {
				ui.Box().Label("sub盒").Style(s.Width(24), s.Height(24), s.Background(s.Palette.Accent))
			})
		})
	}
	tt := ui.NewTester(view, 320, 220)
	tt.Frame()
	tt.SetWindowActive(false)
	tt.Frame()
	tt.Frame()
	base := reviewDimsLen(t, tt)
	for i := 0; i < 100; i++ {
		show.Set(!show.Get())
		tt.Frame()
		tt.Frame()
	}
	if got := reviewDimsLen(t, tt); got > base+1 {
		t.Fatalf("inactive Sub dynamic rebuilds grew engine.dims cache %d -> %d", base, got)
	}
	tt.SetWindowActive(true)
	tt.Frame()
}

// marker 复用池的 key 必须是弱引用窗口 Context：关闭窗口并释放后，池不能
// 把 Context/engine 强引用住。
func TestFormScopeMarkerPoolDoesNotRetainClosedWindow(t *testing.T) {
	var key weak.Pointer[ui.Context]
	func() {
		var ctx *ui.Context
		tt := ui.NewTester(func() {
			ctx = ui.Current()
			Apply(Light())
			Form([]FormItemConfig{{
				Label: "窗口",
				Child: func() { ui.Text("内容") },
			}})
		}, 220, 160)
		tt.Frame()
		key = weak.Make(ctx)
		if _, ok := formScopeMarkerPools.Load(key); !ok {
			t.Fatal("FormItem scope 未登记 marker 池")
		}
		tt.Close()
		ctx = nil
	}()
	for i := 0; i < 30 && key.Value() != nil; i++ {
		runtime.GC()
		runtime.Gosched()
		time.Sleep(10 * time.Millisecond)
	}
	if key.Value() != nil {
		t.Fatal("关闭窗口后 formScopeMarkerPools 的弱键仍存活：池强引用了 *ui.Context")
	}
}

// 不同主题值反复 SetTheme 时，空闲 marker 池走 LIFO 覆盖复用，不按主题值
// 无限累积旧 marker。
func TestFormScopeMarkerPoolBoundedAcrossThemes(t *testing.T) {
	var ctx *ui.Context
	items := make([]FormItemConfig, 10)
	for i := range items {
		items[i] = FormItemConfig{Label: "字段", Child: func() { ui.Text("内容") }}
	}
	tt := ui.NewTester(func() {
		ctx = ui.Current()
		Apply(Light())
		Form(items)
	}, 360, 620)
	tt.Frame()
	p := formScopeMarkerPoolOf(ctx)
	for i := 0; i < 30; i++ {
		ctx.SetTheme(Light(WithPrimary(s.RGB(uint8(40+i*5), 80, 180))).build())
		tt.Frame()
		p.mu.Lock()
		free, peak := p.freeCount, p.peak
		p.mu.Unlock()
		if free > 2*peak {
			t.Fatalf("after %d theme switches pool free=%d exceeds 2*peak=%d", i+1, free, 2*peak)
		}
	}
	tt.Close()
}

// marker 分桶按可见字段比较：WithPreferences 每次生成不同的隐藏 followed
// 指针（ui.Theme 值不相等）时，同可见主题仍命中同桶；可见字段不同则不命中。
func TestFormScopeMarkerThemesEqualIgnoresFollowedPointer(t *testing.T) {
	base := ui.LightTheme()
	a := base.WithPreferences(ui.Preferences{})
	b := base.WithPreferences(ui.Preferences{})
	if *a == *b {
		t.Fatal("precondition: WithPreferences should create distinct hidden followed pointers")
	}
	if !markerThemesEqual(a, b) {
		t.Fatal("same visible theme with different followed pointers should compare equal for marker pooling")
	}
	c := *b
	c.Background = s.RGB(1, 2, 3)
	if markerThemesEqual(a, &c) {
		t.Fatal("themes with different visible Background must not share a marker bucket")
	}
}

// 非活动窗口中同一 FormItem 反复明暗切换：两个主题的 marker 指针都必须长期
// 复用，engine.dims 不能每次切换新增一条旧主题淡化副本。
func TestFormItemScopeInactiveAlternatingThemesDimsBounded(t *testing.T) {
	var ctx *ui.Context
	view := func() {
		ctx = ui.Current()
		Apply(Light())
		Form([]FormItemConfig{{
			Label: "主题",
			Child: func() {
				ui.Box().Style(s.Width(24), s.Height(24), s.Background(s.Palette.Background))
			},
		}})
	}
	tt := ui.NewTester(view, 360, 260)
	tt.Frame()
	tt.SetWindowActive(false)
	tt.Frame()
	ctx.SetTheme(ui.DarkTheme())
	tt.Frame()
	ctx.SetTheme(ui.LightTheme())
	tt.Frame()
	ctx.SetTheme(ui.DarkTheme())
	tt.Frame()
	base := reviewDimsLen(t, tt)
	for i := 0; i < 12; i++ {
		if i%2 == 0 {
			ctx.SetTheme(ui.LightTheme())
		} else {
			ctx.SetTheme(ui.DarkTheme())
		}
		tt.Frame()
		if got := reviewDimsLen(t, tt); got > base {
			t.Fatalf("inactive alternating theme switch %d grew dims %d -> %d", i+1, base, got)
		}
	}
	tt.SetWindowActive(true)
	tt.Frame()
	tt.Close()
}

// 非活动窗口下切主题：marker 不能跨可见主题复用旧指针（engine.dims 会命中旧
// 淡化副本）；FormItem 内背景必须跟到新主题。
func TestFormItemScopeInactiveSetThemeRebuildsMarker(t *testing.T) {
	var ctx *ui.Context
	view := func() {
		ctx = ui.Current()
		Apply(Light())
		ui.Column().Style(s.Padding(20), s.Gap(16)).Children(func() {
			ui.Box().Label("外").Style(s.Width(24), s.Height(24), s.Background(s.Palette.Background))
			Form([]FormItemConfig{{
				Label: "主题",
				Child: func() {
					ui.Box().Label("内").Style(s.Width(24), s.Height(24), s.Background(s.Palette.Background))
				},
			}})
		})
	}
	tt := ui.NewTester(view, 360, 260)
	tt.Frame()
	beforeOut, beforeIn := reviewPixelAt(t, tt, "外"), reviewPixelAt(t, tt, "内")
	if beforeOut != beforeIn {
		t.Fatalf("initial outer=%v inner=%v", beforeOut, beforeIn)
	}
	tt.SetWindowActive(false)
	tt.Frame()
	ctx.SetTheme(ui.DarkTheme())
	tt.Frame()
	afterOut, afterIn := reviewPixelAt(t, tt, "外"), reviewPixelAt(t, tt, "内")
	if afterOut == beforeOut {
		t.Fatal("SetTheme(Dark) in inactive window did not change outer")
	}
	if afterIn != afterOut {
		t.Fatalf("inactive SetTheme: FormItem inner=%v stayed on stale dim cache, outer=%v", afterIn, afterOut)
	}
	tt.SetWindowActive(true)
	tt.Frame()
	tt.Close()
}

// >64 个 FormItem 的大表单在非活动窗口下反复重建，marker 复用时 dims 不增长。
func TestFormItemScopeInactiveLargeFormDimsBounded(t *testing.T) {
	show := ui.NewSignal(true)
	items := make([]FormItemConfig, 70)
	for i := range items {
		items[i] = FormItemConfig{Label: "字段", Child: func() { ui.Text("内容") }}
	}
	view := func() {
		Apply(Light())
		ui.Dynamic(func() {
			if !show.Get() {
				return
			}
			Form(items)
		})
	}
	tt := ui.NewTester(view, 360, 760)
	tt.Frame()
	tt.SetWindowActive(false)
	tt.Frame()
	// 先做一轮完整卸载/重建让 MyGo 完成该视图的首次 inactive 绘制缓存；
	// 之后循环必须复用同一批 marker 指针，dims 不再增长。
	show.Set(false)
	tt.Frame()
	show.Set(true)
	tt.Frame()
	base := reviewDimsLen(t, tt)
	for i := 0; i < 8; i++ {
		show.Set(!show.Get())
		tt.Frame()
		if got := reviewDimsLen(t, tt); got > base {
			t.Fatalf("inactive large form rebuild %d grew dims %d -> %d", i+1, base, got)
		}
	}
	tt.SetWindowActive(true)
	tt.Frame()
	tt.Close()
}

// 非活动窗口下动态 Sub 在三个不同主题间切换：每次更换可见背景都必须使用新
// marker 指针，不能命中两步之前旧主题的 engine.dims 淡化副本。
func TestSubThemeInactiveThreeThemesNoStaleDims(t *testing.T) {
	mode := ui.NewSignal(0)
	tokOf := func(m int) *MobileToken {
		switch m {
		case 1:
			return Dark()
		case 2:
			tok := Light()
			tok.Background = s.RGB(10, 100, 160)
			return tok
		default:
			return Light()
		}
	}
	want := [](color.RGBA){
		{R: tokOf(0).Background.R, G: tokOf(0).Background.G, B: tokOf(0).Background.B, A: 255},
		{R: tokOf(1).Background.R, G: tokOf(1).Background.G, B: tokOf(1).Background.B, A: 255},
		{R: 10, G: 100, B: 160, A: 255},
	}
	view := func() {
		Apply(Light())
		ui.Dynamic(func() {
			Sub(tokOf(mode.Get())).Children(func() {
				ui.Box().Label("子主题盒").Style(s.Width(24), s.Height(24), s.Background(s.Palette.Background))
			})
		})
	}
	tt := ui.NewTester(view, 320, 220)
	tt.Frame()
	tt.SetWindowActive(false)
	tt.Frame()
	settled := 0
	for step := 1; step <= 9; step++ {
		m := step % 3
		mode.Set(m)
		tt.Frame()
		if got := reviewPixelAt(t, tt, "子主题盒"); got != want[m] {
			t.Fatalf("step %d mode %d: came=%v want=%v (stale dims cache?)", step, m, got, want[m])
		}
		if step == 3 {
			settled = reviewDimsLen(t, tt)
		} else if step > 3 {
			if got := reviewDimsLen(t, tt); got > settled {
				t.Fatalf("inactive Sub three-theme cycle step %d grew dims %d -> %d", step, settled, got)
			}
		}
	}
	tt.SetWindowActive(true)
	tt.Frame()
	tt.Close()
}

// 非活动窗口里工作集大于旧 LRU 预算（单 FormItem 6 主题 / 10 FormItem 4 主题）
// 也必须保留所有出现过的可见主题桶：首次各分配一个指针后，重复轮转 dims 稳定。
func TestFormItemScopeInactiveThemeWorkingSetCyclesBounded(t *testing.T) {
	for _, tc := range []struct {
		name   string
		items  int
		themes int
	}{
		{"single-6themes", 1, 6},
		{"ten-4themes", 10, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var ctx *ui.Context
			items := make([]FormItemConfig, tc.items)
			for i := range items {
				items[i] = FormItemConfig{
					Label: "字段",
					Child: func() {
						ui.Box().Style(s.Width(24), s.Height(24), s.Background(s.Palette.Background))
					},
				}
			}
			view := func() {
				ctx = ui.Current()
				Apply(Light())
				Form(items)
			}
			tt := ui.NewTester(view, 360, 760)
			tt.Frame()
			tt.SetWindowActive(false)
			tt.Frame()
			themes := make([]ui.Theme, tc.themes)
			for i := range themes {
				th := *ui.LightTheme()
				th.Background = s.RGB(uint8(20+i*20), 40, 60)
				th.Accent = s.RGB(uint8(30+i*20), 80, 180)
				themes[i] = th
			}
			for i := range themes {
				ctx.SetTheme(&themes[i])
				tt.Frame()
			}
			base := reviewDimsLen(t, tt)
			for pass := 0; pass < 2; pass++ {
				for i := range themes {
					ctx.SetTheme(&themes[i])
					tt.Frame()
					if got := reviewDimsLen(t, tt); got > base {
						t.Fatalf("pass %d theme %d grew dims %d -> %d", pass+1, i, base, got)
					}
				}
			}
			tt.SetWindowActive(true)
			tt.Frame()
			tt.Close()
		})
	}
}
