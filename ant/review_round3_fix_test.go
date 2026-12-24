package ant_test

import (
	"image"
	"reflect"
	"testing"
	"time"
	"unsafe"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

type rgb struct{ r, g, b uint8 }

func colorAtPoint(img *image.RGBA, p ui.Point) rgb {
	c := img.RGBAAt(int(p.X), int(p.Y))
	return rgb{c.R, c.G, c.B}
}

func TestFormThemeFollowsSetTheme(t *testing.T) {
	var ctx *ui.Context
	view := func() {
		ctx = ui.Current()
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20), s.Gap(16)).Children(func() {
			ui.Box().Label("外盒").Style(s.Width(24), s.Height(24), s.Background(s.Palette.Accent))
			ant.Form(func() {
				ant.FormItem("主题", func() {
					ui.Box().Label("内盒").Style(s.Width(24), s.Height(24), s.Background(s.Palette.Accent))
				})
			})
		})
	}
	tt := ui.NewTester(view, 360, 260)
	tt.Frame()
	img := tt.Image()
	out1 := colorAtPoint(img, rectOrFail(t, tt, "外盒").Center())
	in1 := colorAtPoint(img, rectOrFail(t, tt, "内盒").Center())
	if out1 != in1 {
		t.Fatalf("初始外盒 %v 与 Form 内盒 %v 不一致", out1, in1)
	}
	ctx.SetTheme(ui.DarkTheme())
	tt.Frame()
	img = tt.Image()
	out2 := colorAtPoint(img, rectOrFail(t, tt, "外盒").Center())
	in2 := colorAtPoint(img, rectOrFail(t, tt, "内盒").Center())
	if out2 == out1 {
		t.Fatalf("SetTheme(Dark) 后外盒颜色没变: %v", out2)
	}
	if in2 != out2 {
		t.Fatalf("SetTheme 后 Form 内盒颜色 %v 未跟随外部 %v", in2, out2)
	}
}

func TestFormThemeFollowsSetThemeInsideContent(t *testing.T) {
	var ctx *ui.Context
	view := func() {
		ctx = ui.Current()
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20), s.Gap(16)).Children(func() {
			ui.Box().Label("外盒").Style(s.Width(24), s.Height(24), s.Background(s.Palette.Accent))
			ant.Form(func() {
				ant.FormItem("主题", func() {
					ctx.SetTheme(ui.DarkTheme())
					ui.Box().Label("内盒").Style(s.Width(24), s.Height(24), s.Background(s.Palette.Accent))
				})
			})
		})
	}
	tt := ui.NewTester(view, 360, 260)
	tt.Frame()
	img := tt.Image()
	out := colorAtPoint(img, rectOrFail(t, tt, "外盒").Center())
	in := colorAtPoint(img, rectOrFail(t, tt, "内盒").Center())
	if in != out {
		t.Fatalf("在 FormItem 内容里 SetTheme(Dark) 后内盒 %v 与外盒 %v 不一致", in, out)
	}
}

// TestSubThemeStaysFixedAcrossWindowSetTheme ant.Sub 是 MyGo 语义下的固定
// 局部主题（窗口 SetTheme 不改变它）；它下面的 Form 作用域也必须跟随这层
// Sub 的固定主题，而不是把窗口新主题带进来。
func TestSubThemeStaysFixedAcrossWindowSetTheme(t *testing.T) {
	var ctx *ui.Context
	view := func() {
		ctx = ui.Current()
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20), s.Gap(16)).Children(func() {
			ui.Box().Label("外盒").Style(s.Width(24), s.Height(24), s.Background(s.Palette.Accent))
			ant.Sub(ant.Dark()).Children(func() {
				ant.Form(func() {
					ant.FormItem("子主题", func() {
						ui.Box().Label("子主题盒").Style(s.Width(24), s.Height(24), s.Background(s.Palette.Accent))
					})
				})
			})
		})
	}
	tt := ui.NewTester(view, 360, 300)
	tt.Frame()
	img := tt.Image()
	outBefore := colorAtPoint(img, rectOrFail(t, tt, "外盒").Center())
	subBefore := colorAtPoint(img, rectOrFail(t, tt, "子主题盒").Center())
	if outBefore == subBefore {
		t.Fatalf("前置失败：ant.Sub(ant.Dark()) 内 Form 的盒子与外部亮色盒同色 %v", subBefore)
	}
	ctx.SetTheme(ui.DarkTheme())
	tt.Frame()
	img = tt.Image()
	outAfter := colorAtPoint(img, rectOrFail(t, tt, "外盒").Center())
	subAfter := colorAtPoint(img, rectOrFail(t, tt, "子主题盒").Center())
	if outAfter == outBefore {
		t.Fatal("窗口 SetTheme 后外层盒子颜色未变")
	}
	if subAfter != subBefore {
		t.Fatalf("窗口 SetTheme 改掉了 ant.Sub 下 Form 的主题: %v -> %v", subBefore, subAfter)
	}
}

// TestCheckboxGroupAndSidebarThemeFollowSetTheme 具有同样主题作用域包装的
// CheckboxGroup / Sidebar 也必须跟随窗口 SetTheme，不能只修 Form。
func TestCheckboxGroupAndSidebarThemeFollowSetTheme(t *testing.T) {
	var ctx *ui.Context
	chosen := ui.NewSignal("")
	view := func() {
		ctx = ui.Current()
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20), s.Gap(10)).Children(func() {
			ui.Box().Label("外盒").Style(s.Width(20), s.Height(20), s.Background(s.Palette.Accent))
			ant.CheckboxGroup("主题组", func() {
				ui.Box().Label("组内盒").Style(s.Width(20), s.Height(20), s.Background(s.Palette.Accent))
			})
			ant.Sidebar(chosen, func() {
				ui.Box().Label("侧栏内盒").Style(s.Width(20), s.Height(20), s.Background(s.Palette.Accent))
			})
		})
	}
	tt := ui.NewTester(view, 420, 420)
	tt.Frame()
	img := tt.Image()
	out1 := colorAtPoint(img, rectOrFail(t, tt, "外盒").Center())
	group1 := colorAtPoint(img, rectOrFail(t, tt, "组内盒").Center())
	side1 := colorAtPoint(img, rectOrFail(t, tt, "侧栏内盒").Center())
	if out1 != group1 || out1 != side1 {
		t.Fatalf("初始颜色不同: 外 %v 组内 %v 侧栏内 %v", out1, group1, side1)
	}
	ctx.SetTheme(ui.DarkTheme())
	tt.Frame()
	img = tt.Image()
	out2 := colorAtPoint(img, rectOrFail(t, tt, "外盒").Center())
	group2 := colorAtPoint(img, rectOrFail(t, tt, "组内盒").Center())
	side2 := colorAtPoint(img, rectOrFail(t, tt, "侧栏内盒").Center())
	if out2 == out1 {
		t.Fatal("SetTheme 后外盒颜色未变")
	}
	if group2 != out2 || side2 != out2 {
		t.Fatalf("SetTheme 后未跟随: 外 %v 组内 %v 侧栏内 %v", out2, group2, side2)
	}
}

// testerDimsLen 通过反射读 MyGo 未导出的 engine.dims 长度：这是「非活动窗口
// 动态重建不长期留下 MyGo 的淡化主题副本」这一回归唯一直接可观测的计数。
func testerDimsLen(t *testing.T, tt *ui.Tester) int {
	t.Helper()
	v := reflect.ValueOf(tt).Elem().FieldByName("e")
	ev := reflect.NewAt(v.Type(), unsafe.Pointer(v.UnsafeAddr())).Elem()
	d := ev.Elem().FieldByName("dims")
	if !d.IsValid() {
		t.Fatal("MyGo Tester 内部没有 engine.dims 字段")
	}
	return d.Len()
}

func TestFormInactiveDimmingDoesNotGrowDimsCache(t *testing.T) {
	show := ui.NewSignal(true)
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
			ui.Box().Label("外盒").Style(s.Width(24), s.Height(24), s.Background(s.Palette.Accent))
			ui.Dynamic(func() {
				if !show.Get() {
					return
				}
				ant.Form(func() {
					ant.FormItem("主题", func() {
						ui.Box().Label("内盒").Style(s.Width(24), s.Height(24), s.Background(s.Palette.Accent))
					})
				})
			})
		})
	}
	tt := ui.NewTester(view, 360, 300)
	tt.Frame()
	img := tt.Image()
	activeOut := colorAtPoint(img, rectOrFail(t, tt, "外盒").Center())
	activeIn := colorAtPoint(img, rectOrFail(t, tt, "内盒").Center())
	if activeOut != activeIn {
		t.Fatalf("激活时内外盒颜色不同: %v vs %v", activeOut, activeIn)
	}
	tt.SetWindowActive(false)
	tt.Frame()
	img = tt.Image()
	inactiveOut := colorAtPoint(img, rectOrFail(t, tt, "外盒").Center())
	inactiveIn := colorAtPoint(img, rectOrFail(t, tt, "内盒").Center())
	if inactiveIn != inactiveOut {
		t.Fatalf("非活动时 Form 内盒未淡化到和外面一致: 内 %v 外 %v", inactiveIn, inactiveOut)
	}
	if inactiveIn == activeIn {
		t.Fatalf("SetWindowActive(false) 后 Form 内盒没有淡化: %v", inactiveIn)
	}
	base := testerDimsLen(t, tt)
	for i := 0; i < 100; i++ {
		show.Set(!show.Get())
		tt.Frame()
	}
	got := testerDimsLen(t, tt)
	if got != base {
		t.Fatalf("非活动窗口下 100 次动态重建后 MyGo 主题淡化缓存增长: %d -> %d", base, got)
	}
	tt.SetWindowActive(true)
	tt.Frame()
	img = tt.Image()
	activeIn2 := colorAtPoint(img, rectOrFail(t, tt, "内盒").Center())
	if activeIn2 != activeIn {
		t.Fatalf("恢复活动后 Form 内盒颜色 %v 没回到原来 %v", activeIn2, activeIn)
	}
}

// textLeft 返回 label 在它矩形内第一个非背景像素的 x：SidebarItem 的缩进是在
// ButtonBase 的内边距里，tt.Find 拿到的是整条按钮外框（各条都同 X），所以
// 深度只能这样量。
func textLeft(t *testing.T, tt *ui.Tester, r ui.Rect) int {
	t.Helper()
	img := tt.Image()
	y := int(r.Y + r.H/2)
	bg := img.RGBAAt(int(r.X)+1, y)
	for x := int(r.X) + 1; x < int(r.X+r.W); x++ {
		if img.RGBAAt(x, y) != bg {
			return x
		}
	}
	t.Fatalf("在 %q 的矩形里找不到文字像素", "sidebar item")
	return 0
}

func TestSubPreservesFormContextSynchronously(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		ant.Form(func() {
			ant.FormItem("普通标签", func() {
				ant.TextInput(ui.NewSignal(""), ant.AriaLabel("普通输入"))
			})
			ant.Sub(ant.Light()).Children(func() {
				ant.FormItem("子主题标签", func() {
					ant.TextInput(ui.NewSignal(""), ant.AriaLabel("子主题输入"))
				})
			})
		}, ant.FormLayout(ant.FormLayoutHorizontal), ant.FormLabelWidth(10))
	}
	tt := ui.NewTester(view, 480, 240)
	tt.Frame()
	lbl := rectOrFail(t, tt, "子主题标签")
	inp := rectOrFail(t, tt, "子主题输入")
	baseInp := rectOrFail(t, tt, "普通输入")
	// 横向同一行时标签文字在 32px 标签行内居中，文字节点顶边可能比输入框
	// 顶边低几像素（Linux CJK 行高更大）；只有输入框掉到标签底边以下才算退回纵向。
	if inp.Y < lbl.Y-1 || inp.Y-lbl.Y >= lbl.H {
		t.Fatalf("ant.Sub 内 FormItem 退回纵向布局: 标签 y=%.2f 输入 y=%.2f", lbl.Y, inp.Y)
	}
	if inp.X < baseInp.X-0.5 || inp.X > baseInp.X+0.5 {
		t.Fatalf("ant.Sub 内 FormItem 横向上控件起点 x=%.2f，普通 FormItem x=%.2f（布局上下文丢失）", inp.X, baseInp.X)
	}
}

func TestSubPreservesFormContextWhenBuiltLater(t *testing.T) {
	for _, mode := range []string{"ShowThenSub", "SubThenShow"} {
		t.Run(mode, func(t *testing.T) {
			show := ui.NewSignal(false)
			item := func() {
				ant.FormItem("子主题标签", func() {
					ant.TextInput(ui.NewSignal(""), ant.AriaLabel("子主题输入"))
				})
			}
			view := func() {
				ant.Apply(ant.Light())
				ant.Form(func() {
					ant.FormItem("普通标签", func() {
						ant.TextInput(ui.NewSignal(""), ant.AriaLabel("普通输入"))
					})
					if mode == "ShowThenSub" {
						ui.Show(show.Get, func() {
							ant.Sub(ant.Light()).Children(item)
						})
					} else {
						ant.Sub(ant.Light()).Children(func() {
							ui.Show(show.Get, item)
						})
					}
				}, ant.FormLayout(ant.FormLayoutHorizontal), ant.FormLabelWidth(10))
			}
			tt := ui.NewTester(view, 480, 260)
			tt.Frame()
			show.Set(true)
			tt.Frame()
			lbl := rectOrFail(t, tt, "子主题标签")
			inp := rectOrFail(t, tt, "子主题输入")
			baseInp := rectOrFail(t, tt, "普通输入")
			if inp.Y < lbl.Y-1 || inp.Y-lbl.Y >= lbl.H {
				t.Fatalf("延迟 + ant.Sub 的 FormItem 退回纵向布局: 标签 y=%.2f 输入 y=%.2f", lbl.Y, inp.Y)
			}
			if inp.X < baseInp.X-0.5 || inp.X > baseInp.X+0.5 {
				t.Fatalf("延迟 + ant.Sub 的 FormItem 控件起点 x=%.2f，want %.2f", inp.X, baseInp.X)
			}
		})
	}
}

func TestSubPreservesFormItemInvalidState(t *testing.T) {
	for _, mode := range []string{"Sync", "Late"} {
		t.Run(mode, func(t *testing.T) {
			show := ui.NewSignal(mode == "Sync")
			val := ui.NewSignal("")
			view := func() {
				ant.Apply(ant.Light())
				ant.Form(func() {
					ant.FormItem("子主题校验", func() {
						ui.Show(show.Get, func() {
							ant.Sub(ant.Light()).Children(func() {
								ant.TextInput(val, ant.AriaLabel("子主题校验输入"))
							})
						})
					}, ant.FormItemValue(val.Get), ant.FormItemRules(ant.FormRule{Required: true, Message: "不能为空"}))
				})
			}
			tt := ui.NewTester(view, 480, 200)
			tt.Frame()
			if mode == "Late" {
				show.Set(true)
				tt.Frame()
			}
			found, invalid := fieldInvalidState(t, tt, "子主题校验输入")
			if !found {
				t.Fatal("ant.Sub 内的校验输入框不在无障碍树")
			}
			if invalid {
				t.Fatal("未触碰的空字段不应带 live Invalid 状态（antd 默认 onChange 校验）")
			}
			// 首次值变化 → touched；清空后 live 校验失败，ant.Sub 内的子控件应继承 Invalid。
			val.Set("x")
			tt.Frame()
			if _, invalid := fieldInvalidState(t, tt, "子主题校验输入"); invalid {
				t.Fatal("合法值不应为 AccessInvalid")
			}
			val.Set("")
			tt.Frame()
			if _, invalid := fieldInvalidState(t, tt, "子主题校验输入"); !invalid {
				t.Fatal("ant.Sub 内的 FormItem 子控件没有拿到 live Invalid 状态")
			}
			val.Set("x")
			tt.Frame()
			if _, invalid := fieldInvalidState(t, tt, "子主题校验输入"); invalid {
				t.Fatal("校验通过后 ant.Sub 内的输入框仍为 AccessInvalid")
			}
		})
	}
}

func fieldInvalidState(t *testing.T, tt *ui.Tester, label string) (bool, bool) {
	t.Helper()
	tree := tt.Access()
	for i := range tree.Nodes {
		n := &tree.Nodes[i]
		if n.Role == ui.RoleTextField && n.Label == label {
			return true, n.States&(1<<14) != 0 // platform.AccessInvalid
		}
	}
	return false, false
}

func TestSubPreservesCheckboxGroupSynchronously(t *testing.T) {
	a, b := ui.NewSignal(false), ui.NewSignal(false)
	view := func() {
		ant.Apply(ant.Light())
		ant.CheckboxGroup("子主题全选", func() {
			ant.Sub(ant.Light()).Children(func() {
				ant.Checkbox(a, "子主题邮件")
				ant.Checkbox(b, "子主题短信")
			})
		})
	}
	tt := ui.NewTester(view, 420, 240)
	tt.Frame()
	if err := tt.Click("子主题全选"); err != nil {
		t.Fatalf("点 ant.Sub 内的组主框失败: %v", err)
	}
	tt.Frame()
	if !a.Peek() || !b.Peek() {
		t.Fatalf("ant.Sub 内同步子项未登记进 CheckboxGroup: a=%v b=%v", a.Peek(), b.Peek())
	}

	c := ui.NewSignal(false)
	viewDisabled := func() {
		ant.Apply(ant.Light())
		ant.CheckboxGroup("子主题禁用组", func() {
			ant.Sub(ant.Light()).Children(func() {
				ant.Checkbox(c, "子主题禁选项")
			})
		}, ant.Disabled(true))
	}
	tt2 := ui.NewTester(viewDisabled, 420, 180)
	tt2.Frame()
	_ = tt2.Click("子主题禁选项")
	tt2.Frame()
	if c.Peek() {
		t.Fatal("ant.Sub 内同步子项没有继承 CheckboxGroup 的 Disabled")
	}
}

func TestSubPreservesCheckboxGroupWhenBuiltLater(t *testing.T) {
	for _, mode := range []string{"ShowThenSub", "SubThenShow"} {
		t.Run(mode, func(t *testing.T) {
			show := ui.NewSignal(false)
			base, late := ui.NewSignal(false), ui.NewSignal(false)
			view := func() {
				ant.Apply(ant.Light())
				ant.CheckboxGroup("延迟子主题全选", func() {
					if mode == "ShowThenSub" {
						ant.Checkbox(base, "子主题静态项")
						ui.Show(show.Get, func() {
							ant.Sub(ant.Light()).Children(func() {
								ant.Checkbox(late, "子主题延迟项")
							})
						})
					} else {
						ant.Sub(ant.Light()).Children(func() {
							ant.Checkbox(base, "子主题静态项")
							ui.Show(show.Get, func() {
								ant.Checkbox(late, "子主题延迟项")
							})
						})
					}
				})
			}
			tt := ui.NewTester(view, 440, 260)
			tt.Frame()
			show.Set(true)
			tt.Frame()
			if !tt.HasText("子主题延迟项") {
				t.Fatal("延迟 + ant.Sub 子复选框未渲染")
			}
			if err := tt.Click("延迟子主题全选"); err != nil {
				t.Fatalf("点主框失败: %v", err)
			}
			tt.Frame()
			if !base.Peek() || !late.Peek() {
				t.Fatalf("延迟 + ant.Sub 子项未登记进组: base=%v late=%v", base.Peek(), late.Peek())
			}
		})
	}

	show := ui.NewSignal(false)
	late := ui.NewSignal(false)
	viewDisabled := func() {
		ant.Apply(ant.Light())
		ant.CheckboxGroup("延迟禁用组", func() {
			ui.Show(show.Get, func() {
				ant.Sub(ant.Light()).Children(func() {
					ant.Checkbox(late, "延迟禁用项")
				})
			})
		}, ant.Disabled(true))
	}
	tt := ui.NewTester(viewDisabled, 420, 200)
	tt.Frame()
	show.Set(true)
	tt.Frame()
	_ = tt.Click("延迟禁用项")
	tt.Frame()
	if late.Peek() {
		t.Fatal("延迟 + ant.Sub 子项没有继承 CheckboxGroup 的 Disabled")
	}
}

// TestRawThemedKeepsCheckboxGroupSyncFallback 裸 ui.Themed 会换掉主题指针（无法
// 拦截），但同步构建期间旧的全局栈应仍是后备：子项要登记、组禁用也要生效。
func TestRawThemedKeepsCheckboxGroupSyncFallback(t *testing.T) {
	a, b := ui.NewSignal(false), ui.NewSignal(false)
	view := func() {
		ant.Apply(ant.Light())
		ant.CheckboxGroup("原始主题全选", func() {
			ui.Themed(ui.LightTheme()).Children(func() {
				ant.Checkbox(a, "原始主题甲")
				ant.Checkbox(b, "原始主题乙")
			})
		})
	}
	tt := ui.NewTester(view, 420, 240)
	tt.Frame()
	if err := tt.Click("原始主题全选"); err != nil {
		t.Fatalf("点主框失败: %v", err)
	}
	tt.Frame()
	if !a.Peek() || !b.Peek() {
		t.Fatalf("裸 ui.Themed 内同步子项未登记进 CheckboxGroup: a=%v b=%v", a.Peek(), b.Peek())
	}

	c := ui.NewSignal(false)
	viewDisabled := func() {
		ant.Apply(ant.Light())
		ant.CheckboxGroup("原始主题禁用组", func() {
			ui.Themed(ui.LightTheme()).Children(func() {
				ant.Checkbox(c, "原始主题禁用项")
			})
		}, ant.Disabled(true))
	}
	tt2 := ui.NewTester(viewDisabled, 420, 180)
	tt2.Frame()
	_ = tt2.Click("原始主题禁用项")
	tt2.Frame()
	if c.Peek() {
		t.Fatal("裸 ui.Themed 内同步子项没有继承 CheckboxGroup 的 Disabled")
	}
}

func TestSubPreservesSidebarContextSynchronously(t *testing.T) {
	chosen := ui.NewSignal("")
	view := func() {
		ant.Apply(ant.Light())
		ant.Sidebar(chosen, func() {
			ant.SidebarItem("top", "顶层导航")
			ant.SidebarSection("静态分区", func() {
				ant.SidebarItem("static", "静态分区项")
			})
			ant.Sub(ant.Light()).Children(func() {
				ant.SidebarSection("子主题分区", func() {
					ant.SidebarItem("sub", "子主题分区项")
				})
			})
		})
	}
	tt := ui.NewTester(view, 360, 420)
	tt.Frame()
	topLeft := textLeft(t, tt, rectOrFail(t, tt, "顶层导航"))
	subLeft := textLeft(t, tt, rectOrFail(t, tt, "子主题分区项"))
	staticLeft := textLeft(t, tt, rectOrFail(t, tt, "静态分区项"))
	if subLeft <= topLeft+4 {
		t.Errorf("ant.Sub 内分区条目的缩进未生效: textLeft=%d，顶层条目 textLeft=%d", subLeft, topLeft)
	}
	if staticLeft <= topLeft+4 {
		t.Errorf("静态分区条目缩进基准无效: textLeft=%d，顶层条目 textLeft=%d", staticLeft, topLeft)
	}
	if err := tt.Click("子主题分区项"); err != nil {
		t.Fatalf("点 ant.Sub 内条目失败: %v", err)
	}
	tt.Frame()
	if got := chosen.Peek(); got != "sub" {
		t.Fatalf("点 ant.Sub 内 SidebarItem 后 selected=%q，want sub", got)
	}
}

func TestSubPreservesSidebarContextWhenBuiltLater(t *testing.T) {
	for _, mode := range []string{"ShowThenSub", "SubThenShow"} {
		t.Run(mode, func(t *testing.T) {
			show := ui.NewSignal(false)
			chosen := ui.NewSignal("")
			view := func() {
				ant.Apply(ant.Light())
				ant.Sidebar(chosen, func() {
					ant.SidebarItem("top", "顶层导航")
					ant.SidebarSection("静态分区", func() {
						ant.SidebarItem("static", "静态分区项")
					})
					if mode == "ShowThenSub" {
						ui.Show(show.Get, func() {
							ant.Sub(ant.Light()).Children(func() {
								ant.SidebarSection("子主题分区", func() {
									ant.SidebarItem("sub", "子主题分区项")
								})
							})
						})
					} else {
						ant.Sub(ant.Light()).Children(func() {
							ui.Show(show.Get, func() {
								ant.SidebarSection("子主题分区", func() {
									ant.SidebarItem("sub", "子主题分区项")
								})
							})
						})
					}
				})
			}
			tt := ui.NewTester(view, 360, 440)
			tt.Frame()
			show.Set(true)
			tt.Frame()
			topLeft := textLeft(t, tt, rectOrFail(t, tt, "顶层导航"))
			subLeft := textLeft(t, tt, rectOrFail(t, tt, "子主题分区项"))
			if subLeft <= topLeft+4 {
				t.Errorf("延迟 + ant.Sub 的分区条目缩进未生效: textLeft=%d，顶层 textLeft=%d", subLeft, topLeft)
			}
			if err := tt.Click("子主题分区项"); err != nil {
				t.Fatalf("点延迟 ant.Sub 内条目失败: %v", err)
			}
			tt.Frame()
			if got := chosen.Peek(); got != "sub" {
				t.Fatalf("点延迟 ant.Sub 内 SidebarItem 后 selected=%q，want sub", got)
			}
		})
	}
}

// TestTableMultiSelectRowIsNotAnUnnamedPressableGroup 多选行用 Row 承载整行点击，
// MyGo 会给 OnClick 的 Row 默认一个无名的 RoleGroup；它必须被 RoleNone 去掉，
// 否则读屏会先读到一个没有名字的可按节点。
func TestTableMultiSelectRowIsNotAnUnnamedPressableGroup(t *testing.T) {
	sel := ui.NewSet[int]()
	view := func() {
		ant.Apply(ant.Light())
		ant.Table([]ant.TableColumn{{Title: "名称"}}, [][]string{{"甲"}, {"乙"}}, ant.TableSelection(sel))
	}
	tt := ui.NewTester(view, 420, 280)
	tt.Frame()
	tree := tt.Access()
	for i := range tree.Nodes {
		n := &tree.Nodes[i]
		if n.Role == ui.RoleGroup && n.Label == "" {
			t.Errorf("多选行仍暴露无名可按的 RoleGroup 节点: id=%d actions=%d bounds=%+v", n.ID, n.Actions, n.Bounds)
		}
		if n.Role == ui.RoleGroup {
			t.Logf("group node: label=%q actions=%d states=%d", n.Label, n.Actions, n.States)
		}
	}
	// 行点击（不是点 checkbox）仍必须切换选择。
	r := rectOrFail(t, tt, "甲")
	tt.ClickAt(r.Center())
	tt.Frame()
	if sel.Len() != 1 {
		t.Fatalf("点多选行文字后选择未切换: len=%d", sel.Len())
	}
}

// TestFormItemContentKeepsGapBetweenChildren FormItem 的 fn 里放多项内容时，
// 原父列子的 Gap(t.Space(1)) 必须还在（Themed 容器不能吞掉它）。
func TestFormItemContentKeepsGapBetweenChildren(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		ant.Form(func() {
			ant.FormItem("多内容", func() {
				ui.Text("内容一")
				ui.Text("内容二")
			})
		})
	}
	tt := ui.NewTester(view, 420, 240)
	tt.Frame()
	r1 := rectOrFail(t, tt, "内容一")
	r2 := rectOrFail(t, tt, "内容二")
	gap := r2.Y - (r1.Y + r1.H)
	if gap < 3.5 || gap > 4.5 {
		t.Fatalf("FormItem 内两项内容的间距 = %.2f，want t.Space(1)=4", gap)
	}
}

// TestCascaderOptionHeightFollowsSize Cascader 的选项行高必须按 ControlHeight
// 的三档变化（此前只改了字号，Small / Middle 同为一行高）。
func TestCascaderOptionHeightFollowsSize(t *testing.T) {
	heights := map[string]float32{}
	for name, opt := range map[string]ant.ControlOption{
		"Small":  ant.Size(ant.Small),
		"Middle": ant.Size(ant.Middle),
		"Large":  ant.Size(ant.Large),
	} {
		path := ui.NewSignalFunc([]string(nil), nil)
		nodes := []ant.CascaderNode{{Label: "浙江", Children: []ant.CascaderNode{{Label: "杭州"}}}}
		view := func() {
			ant.Apply(ant.Light())
			ant.Cascader(path, nodes, opt)
		}
		tt := ui.NewTester(view, 400, 320)
		tt.Frame()
		if err := tt.Click("请选择"); err != nil {
			t.Fatalf("%s: 点 Cascader 触发器失败: %v", name, err)
		}
		tt.Frame()
		heights[name] = rectOrFail(t, tt, "浙江").H
	}
	t.Logf("Cascader option heights: %v", heights)
	if !(heights["Small"] < heights["Middle"]-1 && heights["Middle"] < heights["Large"]-1) {
		t.Errorf("Cascader 选项行高未随 Size 三档变化: Small=%.2f Middle=%.2f Large=%.2f",
			heights["Small"], heights["Middle"], heights["Large"])
	}
}

// TestButtonOutlinedHoverAndPressedChangeForeground 默认描边按钮不是 link：
// 悬停要把文字切到 FgHover，按下要切到 FgPressed（此前只接了背景 / 描边）。
func TestButtonOutlinedHoverAndPressedChangeForeground(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		ui.Row().Style(s.Padding(30)).Children(func() {
			ant.Button("描边按钮")
		})
	}
	tt := ui.NewTester(view, 320, 120)
	tt.Frame()
	before := imageCopy(tt.Image())
	p := rectOrFail(t, tt, "描边按钮").Center()
	tt.MoveTo(p)
	tt.Frame()
	tt.Advance(320 * time.Millisecond)
	tt.Frame()
	hover := imageCopy(tt.Image())
	if diffPixels(before, hover) <= 0 {
		t.Fatal("悬停默认描边按钮后整图中没有像素变化")
	}
	tt.PressButton(p, 0, 1)
	pressed := imageCopy(tt.Image())
	if diffPixels(hover, pressed) <= 0 {
		t.Fatal("按下默认描边按钮后没有前景 / 背景状态变化（Pressed 未生效）")
	}
	tt.ReleaseButton(p, 0)
}
