package ant_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXPaginationCursor：antd 6.7.2 Pagination 光标与整器 disabled 传播。
// pagination/style/index.js:326、333、421 的页码项 / prev、next / jump
// pointer；:12-56 的整器 -disabled 及 rc-pagination 给首末页单边箭头加的
// -disabled（Pagination.js:395-400、418-424）为 not-allowed。
// 只读探针此前 v1：页码、箭头启用/禁用/边界 cursor 全 default(0)；
// PaginationDisabled 只 guard 页码/箭头回调，未设 Disabled 状态，且
// pageSize Select 仍 pointer、quickJumper 输入仍可聚焦并真实改页（输入 3
// 会跳到 3 页）。本轮 v1 页码/箭头改用 paginationCursor(disabled)；
// 同时把 Disabled 传播到按钮、pageSize Select 与 quickJumper TextInput，
// 快跳 OnSubmit 加 disabled guard；TextInput 禁用时显式覆盖内层
// CursorNotAllowed（antd input/style/variants.js:7-16、159-162；MyGo
// editable 自动 CursorText 会盖过外层）。
//
// 边界：p==0 的「•••」是 v1 静态 Box，不是 antd 可点击 jump-prev/next，
// 本轮保持非交互 default、不硬设 pointer；普通 TextArea / NumberInput
// 及 InputNumber actions 的 cursor、PasswordInput 的眼睛按钮等不在本轮。
func TestUIUXPaginationCursor(t *testing.T) {
	settle := func(tt *ui.Tester) {
		for i := 0; i < 3; i++ {
			tt.Frame()
		}
		tt.Move(2, 2)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
	}
	newTester := func(current *int, total int, opts ...ant.PaginationOption) *ui.Tester {
		return ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.Pagination(c, current, total, opts...)
			})
		}, 760, 120)
	}
	check := func(t *testing.T, tt *ui.Tester, name string, want ui.Cursor, wantDisabled bool) {
		t.Helper()
		info, ok := tt.Access(name)
		if !ok {
			t.Fatalf("找不到可访问节点 %q", name)
		}
		if info.Disabled != wantDisabled {
			t.Fatalf("%q Disabled=%v，want %v", name, info.Disabled, wantDisabled)
		}
		if info.Bounds.W <= 0 || info.Bounds.H <= 0 {
			t.Fatalf("%q bounds 不可见 =%+v", name, info.Bounds)
		}
		b := info.Bounds
		for _, x := range []float32{b.X + b.W/2, b.X + 1} {
			tt.Move(x, b.Y+b.H/2)
			tt.Frame()
			if got := tt.Cursor(); got != want {
				t.Fatalf("%q x=%.1f cursor = %v，want %v", name, x, got, want)
			}
		}
	}

	t.Run("enabled_pages_and_arrows", func(t *testing.T) {
		current := 3
		tt := newTester(&current, 42)
		settle(tt)
		for _, name := range []string{"1", "2", "3", "4", "5", "42", "上一页", "下一页"} {
			check(t, tt, name, ui.CursorPointer, false)
		}
		if current != 3 {
			t.Fatalf("hover 不应改页：current=%d", current)
		}
	})

	t.Run("arrow_boundaries", func(t *testing.T) {
		current := 1
		tt := newTester(&current, 42)
		settle(tt)
		check(t, tt, "上一页", ui.CursorNotAllowed, true)
		check(t, tt, "下一页", ui.CursorPointer, false)
		current = 42
		tt.Frame()
		check(t, tt, "上一页", ui.CursorPointer, false)
		check(t, tt, "下一页", ui.CursorNotAllowed, true)
		check(t, tt, "42", ui.CursorPointer, false)
	})

	t.Run("options_enabled_disabled_toggle", func(t *testing.T) {
		current := 1
		disabled := false
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				opts := []ant.PaginationOption{
					ant.PaginationShowTotal(), ant.PaginationPageSize(10), ant.PaginationQuickJumper(),
				}
				if disabled {
					opts = append(opts, ant.PaginationDisabled())
				}
				ant.Pagination(c, &current, 100, opts...)
			})
		}, 760, 120)
		settle(tt)
		check(t, tt, "1", ui.CursorPointer, false)
		check(t, tt, "10 条/页", ui.CursorPointer, false)
		check(t, tt, "跳转到页", ui.CursorText, false)

		disabled = true
		tt.Frame()
		for _, name := range []string{"1", "2", "3", "4", "5", "10", "上一页", "下一页", "10 条/页"} {
			check(t, tt, name, ui.CursorNotAllowed, true)
		}
		check(t, tt, "跳转到页", ui.CursorNotAllowed, true)
		jumpInfo, ok := tt.Access("跳转到页")
		if !ok {
			t.Fatal("disabled 找不到快跳输入可访问节点")
		}
		jb := jumpInfo.Bounds
		// antd genDisabledStyle 的根（外框）也 not-allowed；TextInput 外框
		// 宽 50（t.Space(12.5)），Access 只返回中间 26×18 内层输入，左右
		// 各 6px 及上方 2px 仍是外框 padding，必须继承外框 cursor。
		for _, p := range []struct {
			name string
			x, y float32
		}{
			{"leftPadding", jb.X - 6, jb.Y + jb.H/2},
			{"rightPadding", jb.X + jb.W + 6, jb.Y + jb.H/2},
			{"topPadding", jb.X + jb.W/2, jb.Y - 2},
		} {
			tt.Move(p.x, p.y)
			tt.Frame()
			if got := tt.Cursor(); got != ui.CursorNotAllowed {
				t.Fatalf("disabled 快跳外框 %s cursor = %v，want CursorNotAllowed", p.name, got)
			}
		}
		ps, ok := tt.Access("10 条/页")
		if !ok {
			t.Fatal("disabled 找不到每页条数 Select")
		}
		tt.ClickAt(ps.Bounds.X+ps.Bounds.W/2, ps.Bounds.Y+ps.Bounds.H/2)
		tt.Frame()
		after, ok := tt.Access("10 条/页")
		if !ok {
			t.Fatal("disabled 点击每页条数 Select 后节点消失")
		}
		if after.Expanded {
			t.Fatal("disabled 每页条数 Select 不应打开")
		}
		jump, ok := tt.Find("跳转到页")
		if !ok {
			t.Fatal("disabled 找不到快跳输入框")
		}
		tt.ClickAt(jump.X+jump.W/2, jump.Y+jump.H/2)
		tt.Type("3")
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if current != 1 {
			t.Fatalf("disabled 快跳仍改页：current=%d，want 1", current)
		}

		disabled = false
		tt.Frame()
		check(t, tt, "1", ui.CursorPointer, false)
		check(t, tt, "10 条/页", ui.CursorPointer, false)
		check(t, tt, "跳转到页", ui.CursorText, false)
		check(t, tt, "上一页", ui.CursorNotAllowed, true)
		check(t, tt, "下一页", ui.CursorPointer, false)
	})
}
