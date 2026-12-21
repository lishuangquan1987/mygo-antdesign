package antmobile

import (
	"image/color"
	"reflect"
	"testing"
	"unsafe"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func reviewPixelAt(t *testing.T, tt *ui.Tester, label string) color.RGBA {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("no element %q", label)
	}
	return tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2))
}

// 测试专用：读 MyGo 未导出的 engine.dims 长度，看动态表单在非活动窗口下
// 是否每次重建都留下一个被缓存的淡化主题副本。
func reviewDimsLen(t *testing.T, tt *ui.Tester) int {
	t.Helper()
	v := reflect.ValueOf(tt).Elem().FieldByName("e")
	ev := reflect.NewAt(v.Type(), unsafe.Pointer(v.UnsafeAddr())).Elem()
	d := ev.Elem().FieldByName("dims")
	if !d.IsValid() {
		t.Fatal("MyGo Tester engine has no dims field")
	}
	return d.Len()
}

// FormItem 的 scope 用主题函数而不是静态 Themed 快照：窗口 SetTheme 换一个
// 基准主题后，内部 Palette 颜色必须跟到新主题（与外层一致）。
func TestFormItemScopeThemeFollowsSetTheme(t *testing.T) {
	var ctx *ui.Context
	light, dark := Light(), Dark()
	view := func() {
		ctx = ui.Current()
		Apply(light)
		ui.Column().Style(s.Padding(20), s.Gap(16)).Children(func() {
			ui.Box().Label("外盒").Style(s.Width(24), s.Height(24), s.Background(s.Palette.Accent))
			Form([]FormItemConfig{{
				Label: "主题",
				Child: func() {
					ui.Box().Label("内盒").Style(s.Width(24), s.Height(24), s.Background(s.Palette.Accent))
				},
			}})
		})
	}
	tt := ui.NewTester(view, 360, 260)
	tt.Frame()
	out1, in1 := reviewPixelAt(t, tt, "外盒"), reviewPixelAt(t, tt, "内盒")
	if out1 != in1 {
		t.Fatalf("initial outer=%v inner=%v, want equal", out1, in1)
	}

	ctx.SetTheme(dark.build())
	tt.Frame()
	out2, in2 := reviewPixelAt(t, tt, "外盒"), reviewPixelAt(t, tt, "内盒")
	if out2 == out1 {
		t.Fatal("SetTheme(Dark) did not change the outer box color")
	}
	if in2 != out2 {
		t.Fatalf("FormItem inner color %v did not follow outer %v after SetTheme", in2, out2)
	}
}

// FormItem → ui.Show → antmobile.Sub → Input：Sub 换了 Theme 指针，但它新建
// 的主题必须继承 FormItem scope，延迟分支仍拿到 Label/Invalid/Description。
func TestFormItemScopeThroughSubDelayed(t *testing.T) {
	for _, mode := range []string{"ShowThenSub", "SubThenShow"} {
		t.Run(mode, func(t *testing.T) {
			show := ui.NewSignal(false)
			value := ui.NewSignal("")
			view := func() {
				Apply(Light())
				Form([]FormItemConfig{{
					Label: "子主题校验", Invalid: true, InvalidText: "子主题必填", Help: "子主题帮助",
					Child: func() {
						switch mode {
						case "ShowThenSub":
							ui.Show(show, func() {
								Sub(Light()).Children(func() {
									Input(value, InputPlaceholder("子主题输入"))
								})
							})
						case "SubThenShow":
							Sub(Light()).Children(func() {
								ui.Show(show, func() {
									Input(value, InputPlaceholder("子主题输入"))
								})
							})
						}
					},
				}})
			}
			tt := ui.NewTester(view, 420, 260)
			tt.Frame()
			show.Set(true)
			tt.Frame()
			info, ok := tt.AccessByRole(ui.RoleTextField, "子主题校验")
			if !ok {
				t.Fatalf("Sub inside FormItem delayed branch lost Label: %+v", tt.AccessAll())
			}
			if !info.Invalid || info.Description != "子主题必填" {
				t.Fatalf("Sub delayed field access=%+v, want Invalid + invalid description", info)
			}
		})
	}
}

// 非活动窗口下，marker 保留 InactiveAccent 交由 MyGo 绘制期淡化（与外层一致）；
// 动态重建归还并复用同一 marker 进程，engine.dims 的淡化缓存不随重建增长。
func TestFormItemScopeInactiveDimmingDoesNotGrowDimsCache(t *testing.T) {
	show := ui.NewSignal(true)
	view := func() {
		Apply(Light())
		ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
			ui.Box().Label("外盒").Style(s.Width(24), s.Height(24), s.Background(s.Palette.Accent))
			ui.Dynamic(func() {
				if !show.Get() {
					return
				}
				Form([]FormItemConfig{{
					Label: "主题",
					Child: func() {
						ui.Box().Label("内盒").Style(s.Width(24), s.Height(24), s.Background(s.Palette.Accent))
					},
				}})
			})
		})
	}
	tt := ui.NewTester(view, 360, 300)
	tt.Frame()
	activeOut, activeIn := reviewPixelAt(t, tt, "外盒"), reviewPixelAt(t, tt, "内盒")
	if activeOut != activeIn {
		t.Fatalf("active outer=%v inner=%v, want equal", activeOut, activeIn)
	}

	tt.SetWindowActive(false)
	tt.Frame()
	inactiveOut, inactiveIn := reviewPixelAt(t, tt, "外盒"), reviewPixelAt(t, tt, "内盒")
	if inactiveIn != inactiveOut {
		t.Fatalf("inactive FormItem inner=%v did not dim to outer=%v", inactiveIn, inactiveOut)
	}
	if inactiveIn == activeIn {
		t.Fatalf("SetWindowActive(false) did not dim the FormItem inner box: still %v", inactiveIn)
	}

	base := reviewDimsLen(t, tt)
	for i := 0; i < 100; i++ {
		show.Set(!show.Peek())
		tt.Frame()
	}
	if got := reviewDimsLen(t, tt); got != base {
		t.Fatalf("inactive window: 100 dynamic rebuilds grew engine.dims cache %d -> %d", base, got)
	}

	tt.SetWindowActive(true)
	tt.Frame()
	if restored := reviewPixelAt(t, tt, "内盒"); restored != activeIn {
		t.Fatalf("reactivated FormItem inner color=%v, want original %v", restored, activeIn)
	}
}
