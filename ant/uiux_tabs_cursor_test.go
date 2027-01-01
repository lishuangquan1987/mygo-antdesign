package ant_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXTabsCursor：antd 6.7.2 tabs/style/index.js:526-537 的 .ant-tabs-tab
// 启用 cursor:pointer，:596-598 的 &-disabled 为 cursor:not-allowed，三种 layout
// （line/card/vertical）共用同一个页签根。v1 三种 builder 都是 ButtonBase，
// 此前 cursor 全是 default(0)、Disabled 页签的 Access.Disabled=false；本轮对齐。
// 边界：v1 没有 antd 的 overflow dropdown / 可关闭页签 / 新增按钮，
// 因此 tabs/style 中属于这些节点的 cursor 规则不在本轮范围（详见 §2 Round 31）。
func TestUIUXTabsCursor(t *testing.T) {
	settle := func(tt *ui.Tester) {
		for i := 0; i < 3; i++ {
			tt.Frame()
		}
		tt.Move(2, 2)
		tt.Frame()
	}
	checkBounds := func(t *testing.T, tt *ui.Tester, label string, b ui.Rect, want ui.Cursor) {
		t.Helper()
		if b.W <= 0 || b.H <= 0 {
			t.Fatalf("%s bounds 不可见 =%+v", label, b)
		}
		for _, x := range []float32{b.X + b.W/2, b.X + 1} {
			tt.Move(x, b.Y+b.H/2)
			tt.Frame()
			if got := tt.Cursor(); got != want {
				t.Fatalf("%s x=%.1f cursor = %v，want %v", label, x, got, want)
			}
		}
	}
	checkAccess := func(t *testing.T, tt *ui.Tester, name string, want ui.Cursor, wantDisabled bool) ui.Rect {
		t.Helper()
		info, ok := tt.Access(name)
		if !ok {
			t.Fatalf("找不到可访问节点 %q", name)
		}
		if info.Disabled != wantDisabled {
			t.Fatalf("%q Disabled=%v，want %v", name, info.Disabled, wantDisabled)
		}
		// rc-tabs TabNode.js:75 禁用页签 tabIndex=null；MyGo 的对应语义是
		// Focusable=false（.AccessDisabled 只报 Disabled，不能替代 .Disabled）。
		if info.Focusable != !wantDisabled {
			t.Fatalf("%q Focusable=%v，want %v", name, info.Focusable, !wantDisabled)
		}
		checkBounds(t, tt, fmt.Sprintf("%q", name), info.Bounds, want)
		return info.Bounds
	}
	// 新增 Disabled 状态后必须像 Round29/30 那样关闭 MyGo 的 50% 自动淡化，
	// 保持 tabColor 手工的 colorTextDisabled(0.25 黑) 不被二次压淡。
	// 以禁用标签中央区域最暗的 R 通道作证：Light 下 full coverage 为 191
	//（card 的 FillAlter 底上为 187）；漏掉 DimDisabled(false) 会到 220–223。
	checkDisabledNotDimmed := func(t *testing.T, tt *ui.Tester, label string, b ui.Rect) {
		t.Helper()
		img := tt.Image()
		min := 255
		// 只扫中央 1/2×1/2：选中且禁用时 line/vertical 仍有主色墨条，
		// 不能把墨条颜色当成文字色。
		x0, x1 := int(b.X+b.W/4), int(b.X+3*b.W/4)
		y0, y1 := int(b.Y+b.H/4), int(b.Y+3*b.H/4)
		for y := y0; y <= y1; y++ {
			for x := x0; x <= x1; x++ {
				if p := img.RGBAAt(x, y); int(p.R) < min {
					min = int(p.R)
				}
			}
		}
		if min > 200 {
			t.Fatalf("%s 禁用标签最暗 R=%d，过淡；DimDisabled(false) 未生效", label, min)
		}
	}

	modes := []struct {
		name string
		opts []ant.TabsOption
	}{
		{name: "line"},
		{name: "card", opts: []ant.TabsOption{ant.TabsCard()}},
		{name: "vertical", opts: []ant.TabsOption{ant.TabsVertical()}},
	}
	for _, mode := range modes {
		t.Run(mode.name, func(t *testing.T) {
			selected := 1
			items := []ant.TabItem{
				{Label: "常规"},
				{Label: "日历", Icon: ant.IconCalendar},
				{Label: "禁用", Disabled: true},
			}
			tt := ui.NewTester(func(c *ui.Context) {
				ant.Apply(c, ant.Light())
				ui.Column(c).Padding(20).Children(func() {
					ant.Tabs(c, &selected, items, mode.opts...)
				})
			}, 640, 180)
			settle(tt)

			bounds := make([]ui.Rect, 3)
			for i, tc := range []struct {
				label    string
				disabled bool
			}{
				{label: "常规"},
				{label: "日历"},
				{label: "禁用", disabled: true},
			} {
				want := ui.CursorPointer
				if tc.disabled {
					want = ui.CursorNotAllowed
				}
				b := checkAccess(t, tt, tc.label, want, tc.disabled)
				bounds[i] = b
				// 右缘也给 pointer / not-allowed，避免只有文字中心命中。
				tt.Move(b.X+b.W-1, b.Y+b.H/2)
				tt.Frame()
				if got := tt.Cursor(); got != want {
					t.Fatalf("%s 右缘 x=%.1f cursor = %v，want %v", mode.name, b.X+b.W-1, got, want)
				}
				// line 的左右 padding 为 0，中心/X+1/右缘都会落在内容区；
				// 上下 padding 也必须命中页签根 cursor（card/vertical 同样补查）。
				for _, p := range []ui.Point{
					{X: b.X + b.W/2, Y: b.Y + 1},
					{X: b.X + b.W/2, Y: b.Y + b.H - 1},
				} {
					tt.Move(p.X, p.Y)
					tt.Frame()
					if got := tt.Cursor(); got != want {
						t.Fatalf("%s 上下 padding(%.1f,%.1f) cursor = %v，want %v", mode.name, p.X, p.Y, got, want)
					}
				}
				if tc.disabled {
					checkDisabledNotDimmed(t, tt, mode.name+" "+tc.label, b)
				}
			}

			// 页签之间的 nav 空隙是导航背景，不应变成 pointer；
			// 防把 cursor 误设在整个 nav Row/Column 上。
			var gap ui.Point
			if mode.name == "vertical" {
				gap = ui.Point{
					X: bounds[0].X + bounds[0].W/2,
					Y: (bounds[0].Y + bounds[0].H + bounds[1].Y) / 2,
				}
			} else {
				gap = ui.Point{
					X: (bounds[0].X + bounds[0].W + bounds[1].X) / 2,
					Y: bounds[0].Y + bounds[0].H/2,
				}
			}
			tt.Move(gap.X, gap.Y)
			tt.Frame()
			if got := tt.Cursor(); got != ui.CursorDefault {
				t.Fatalf("%s nav 空隙(%.1f,%.1f) cursor = %v，want CursorDefault", mode.name, gap.X, gap.Y, got)
			}

			// rc-tabs TabNode.js:75 禁用页签 tabIndex=null：Tab 序只走
			// 「常规」↔「日历」，跳过「禁用」。
			for _, wantName := range []string{"常规", "日历", "常规", "日历"} {
				tt.Key(0, ui.KeyTab)
				if !tt.Focused(wantName) {
					t.Fatalf("%s Tab 序未落在 %q", mode.name, wantName)
				}
			}

			// 选中项本身也 Disabled 时，active 不能盖掉禁用 cursor；
			// 也不能按 active 条件重新打开 DimDisabled 的 50% 淡化。
			selectedDisabled := 2
			ttd := ui.NewTester(func(c *ui.Context) {
				ant.Apply(c, ant.Light())
				ui.Column(c).Padding(20).Children(func() {
					ant.Tabs(c, &selectedDisabled, items, mode.opts...)
				})
			}, 640, 180)
			settle(ttd)
			bd := checkAccess(t, ttd, "禁用", ui.CursorNotAllowed, true)
			checkDisabledNotDimmed(t, ttd, mode.name+" 选中禁用", bd)
			ttd.ClickAt(bd.X+bd.W/2, bd.Y+bd.H/2)
			ttd.Frame()
			if selectedDisabled != 2 {
				t.Fatalf("%s 点选中的禁用页签后 selected=%d，want 2", mode.name, selectedDisabled)
			}
		})
	}

	t.Run("dynamic_and_click", func(t *testing.T) {
		selected, changes := 0, 0
		items := []ant.TabItem{ant.Tab("常规"), ant.Tab("待切换"), ant.Tab("禁用")}
		items[2].Disabled = true
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.Tabs(c, &selected, items, ant.TabsOnChange(func(i int) { changes++ }))
			})
		}, 640, 180)
		settle(tt)
		checkAccess(t, tt, "待切换", ui.CursorPointer, false)

		items[1].Disabled = true
		settle(tt)
		b := checkAccess(t, tt, "待切换", ui.CursorNotAllowed, true)
		tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
		tt.Frame()
		if selected != 0 || changes != 0 {
			t.Fatalf("点禁用待切换后 selected=%d changes=%d，want 0/0", selected, changes)
		}

		items[1].Disabled = false
		settle(tt)
		checkAccess(t, tt, "待切换", ui.CursorPointer, false)
		if err := tt.Click("待切换"); err != nil {
			t.Fatalf("点启用待切换失败: %v", err)
		}
		tt.Frame()
		if selected != 1 || changes != 1 {
			t.Fatalf("点启用待切换后 selected=%d changes=%d，want 1/1", selected, changes)
		}
		// 选中态仍 pointer；禁用项保持 not-allowed。
		checkAccess(t, tt, "待切换", ui.CursorPointer, false)
		b = checkAccess(t, tt, "禁用", ui.CursorNotAllowed, true)
		tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
		tt.Frame()
		if selected != 1 || changes != 1 {
			t.Fatalf("点静态禁用后 selected=%d changes=%d，want 1/1", selected, changes)
		}
	})
}
