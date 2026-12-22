package ant

import (
	"image/color"
	"reflect"
	"runtime"
	"testing"
	"time"
	"unsafe"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func round4ScopeFillBounds(t *testing.T, tt *ui.Tester, el ui.Element) color.RGBA {
	t.Helper()
	b := el.Bounds()
	return tt.Image().RGBAAt(int(b.X+4), int(b.Y+b.H/2))
}

// markerPool 以弱引用窗口 Context 为 key，窗口关闭后不得强引用 Context/engine。
func TestRound4MarkerPoolDoesNotRetainClosedWindow(t *testing.T) {
	var key weak.Pointer[ui.Context]
	func() {
		var ctx *ui.Context
		tt := ui.NewTester(func() {
			ctx = ui.Current()
			Apply(Light())
			Form(func() {
				FormItem("窗口", func() { ui.Text("内容") })
			})
		}, 240, 160)
		tt.Frame()
		key = weak.Make(ctx)
		if _, ok := markerPools.Load(key); !ok {
			t.Fatal("ant buildScope 未登记 marker 池")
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
		t.Fatal("关闭窗口后 markerPools 的弱键仍存活：池强引用了 *ui.Context")
	}
}

// round4ScopeDimsLen 经 reflect + unsafe 读 MyGo 未导出的 Tester.e → engine.dims
// 长度，是 scope 池「不随重建增长」的断言依据。
//
// 与 MyGo 内部结构强耦合（本仓库锁定 v1.0.0-beta.14）：升级 MyGo 后若字段被
// 重命名 / 移除，本文件依赖它的用例会以「MyGo Tester engine has no dims field」
// 集体失败——这是提示重新核对该结构，而不是产品回归；届时改用公开度量或
// 同步字段名。集中改这一处即可。
func round4ScopeDimsLen(t *testing.T, tt *ui.Tester) int {
	t.Helper()
	v := reflect.ValueOf(tt).Elem().FieldByName("e")
	ev := reflect.NewAt(v.Type(), unsafe.Pointer(v.UnsafeAddr())).Elem()
	d := ev.Elem().FieldByName("dims")
	if !d.IsValid() {
		t.Fatal("MyGo Tester engine has no dims field（与 MyGo 内部结构耦合的测试 helper，升级 MyGo 后需同步，见 round4ScopeDimsLen 注释）")
	}
	return d.Len()
}

// 不同主题值反复 SetTheme 时，空闲 marker 池走 LIFO 覆盖复用，不按主题值
// 无限累积旧 marker（旧实现 30 轮会留下数百个）。
func TestRound4MarkerPoolBoundedAcrossThemes(t *testing.T) {
	var ctx *ui.Context
	tt := ui.NewTester(func() {
		ctx = ui.Current()
		Apply(Light())
		Form(func() {
			for i := 0; i < 10; i++ {
				FormItem("字段", func() { ui.Text("内容") })
			}
		})
	}, 360, 620)
	tt.Frame()
	p := markerPoolOf(ctx)
	for i := 0; i < 30; i++ {
		th := *ui.LightTheme()
		th.Accent = s.RGB(uint8(40+i*5), 80, 180)
		ctx.SetTheme(&th)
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

// 非活动窗口中同一 Form 反复明暗切换：两个主题的 marker 指针都必须长期复用，
// engine.dims 不能每次切换新增一条旧主题淡化副本。
func TestRound4InactiveAlternatingThemesDimsBounded(t *testing.T) {
	var ctx *ui.Context
	view := func() {
		ctx = ui.Current()
		Apply(Light())
		Form(func() {
			FormItem("主题", func() {
				ui.Box().Style(s.Width(24), s.Height(24), s.Background(s.Palette.Background))
			})
		})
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
	base := round4ScopeDimsLen(t, tt)
	for i := 0; i < 12; i++ {
		if i%2 == 0 {
			ctx.SetTheme(ui.LightTheme())
		} else {
			ctx.SetTheme(ui.DarkTheme())
		}
		tt.Frame()
		if got := round4ScopeDimsLen(t, tt); got > base {
			t.Fatalf("inactive alternating theme switch %d grew dims %d -> %d", i+1, base, got)
		}
	}
	tt.SetWindowActive(true)
	tt.Frame()
	tt.Close()
}

// 非活动窗口下切主题：不同可见主题必须用新 marker 指针，否则 MyGo engine.dims
// 仍命中旧主题的淡化副本；FormItem 内必须跟到新主题。
func TestRound4InactiveSetThemeFormItemFollows(t *testing.T) {
	var ctx *ui.Context
	var out, in ui.Element
	view := func() {
		ctx = ui.Current()
		Apply(Light())
		ui.Column().Style(s.Padding(20), s.Gap(16)).Children(func() {
			out = ui.Box().Style(s.Width(24), s.Height(24), s.Background(s.Palette.Background))
			Form(func() {
				FormItem("主题", func() {
					in = ui.Box().Style(s.Width(24), s.Height(24), s.Background(s.Palette.Background))
				})
			})
		})
	}
	tt := ui.NewTester(view, 420, 300)
	tt.Frame()
	beforeOut := round4ScopeFillBounds(t, tt, out)
	beforeIn := round4ScopeFillBounds(t, tt, in)
	if beforeOut != beforeIn {
		t.Fatalf("initial outer=%v inner=%v", beforeOut, beforeIn)
	}
	tt.SetWindowActive(false)
	tt.Frame()
	ctx.SetTheme(ui.DarkTheme())
	tt.Frame()
	afterOut := round4ScopeFillBounds(t, tt, out)
	afterIn := round4ScopeFillBounds(t, tt, in)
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

// 字段数超过旧 64 cap 的大表单，在非活动窗口下反复重建不能重新累积 dims。
func TestRound4InactiveLargeFormDimsBounded(t *testing.T) {
	show := ui.NewSignal(true)
	view := func() {
		Apply(Light())
		ui.Dynamic(func() {
			if !show.Get() {
				return
			}
			Form(func() {
				for i := 0; i < 70; i++ {
					FormItem("字段", func() { ui.Text("内容") })
				}
			})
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
	base := round4ScopeDimsLen(t, tt)
	for i := 0; i < 8; i++ {
		show.Set(!show.Get())
		tt.Frame()
		if got := round4ScopeDimsLen(t, tt); got > base {
			t.Fatalf("inactive large form rebuild %d grew dims %d -> %d", i+1, base, got)
		}
	}
	tt.SetWindowActive(true)
	tt.Frame()
	tt.Close()
}

// 非活动窗口里工作集大于 LRU 预算（单 FormItem 6 主题 / 10 FormItem 4 主题）
// 也必须保留所有出现过的可见主题桶：首次各分配一个指针后，重复轮转 dims 稳定。
func TestRound4InactiveThemeWorkingSetCyclesBounded(t *testing.T) {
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
			view := func() {
				ctx = ui.Current()
				Apply(Light())
				Form(func() {
					for i := 0; i < tc.items; i++ {
						FormItem("字段", func() {
							ui.Box().Style(s.Width(24), s.Height(24), s.Background(s.Palette.Background))
						})
					}
				})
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
			base := round4ScopeDimsLen(t, tt)
			for pass := 0; pass < 2; pass++ {
				for i := range themes {
					ctx.SetTheme(&themes[i])
					tt.Frame()
					if got := round4ScopeDimsLen(t, tt); got > base {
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

// WithFollowSystem 每次 build 都会产生新的隐藏偏好指针，ui.Theme 值不相等；
// marker 池按可见字段比较（跳过隐藏 followed 指针），非活动窗口下动态重建仍
// 复用同一指针，engine.dims 不随重建增长。
func TestRound4FollowSystemMarkerReuseBoundsDimsGrowth(t *testing.T) {
	show := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		Apply(Light(WithFollowSystem()))
		ui.Dynamic(func() {
			if !show.Get() {
				return
			}
			Sub(Light(WithFollowSystem())).Children(func() {
				ui.Box().Style(s.Width(24), s.Height(24))
			})
		})
	}, 320, 220)
	tt.Frame()
	tt.SetWindowActive(false)
	tt.Frame()
	base := round4ScopeDimsLen(t, tt)
	for i := 0; i < 50; i++ {
		show.Set(!show.Get())
		tt.Frame()
	}
	if got := round4ScopeDimsLen(t, tt); got > base+1 {
		t.Fatalf("WithFollowSystem inactive Sub rebuilds grew engine.dims %d -> %d", base, got)
	}
	tt.SetWindowActive(true)
	tt.Frame()
	tt.Close()
}
