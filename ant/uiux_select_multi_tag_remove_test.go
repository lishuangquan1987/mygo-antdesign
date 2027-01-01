package ant_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXSelectMultiTagRemove：antd 6.7.2 Select mode="multiple" 的标签
// 移除按钮。select-input-multiple.js:89-97 的
// `.ant-select-selection-item-remove { cursor:pointer }`；rc-select
// MultipleContent.js:109 `closable = !disabled && !itemDisabled`，:77-83
// 只在 closable 时渲染 remove。v1 此前探针：启用/禁用时 `移除 北京`
// 的 14×14 按钮中心 cursor=0（父 trigger 的 CursorText 因 clickable 自身
// cursor 0 而断链）；禁用时仍渲染移除按钮，只靠点击回调 guard 阻止删除。
// 本轮启用按钮设 CursorPointer；禁用只保留标签文字，不渲染移除按钮。
// 点击移除仍更新 selected 且不打开浮层。未改 Dropdown 滚动条（仍留 §3）。
func TestUIUXSelectMultiTagRemove(t *testing.T) {
	settle := func(tt *ui.Tester) {
		for i := 0; i < 3; i++ {
			tt.Frame()
		}
		tt.Move(2, 2)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
	}
	newTester := func(disabled *bool, selected *[]string) *ui.Tester {
		return ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.SelectMulti(c, selected, []string{"北京", "上海", "广州"},
					ant.AriaLabel("多选触发器"), ant.Disabled(*disabled))
			})
		}, 420, 160)
	}
	removeRect := func(t *testing.T, tt *ui.Tester, v string) ui.Rect {
		t.Helper()
		r, ok := tt.Find("移除 " + v)
		if !ok {
			t.Fatalf("找不到 %q 的移除按钮", v)
		}
		if r.W <= 0 || r.H <= 0 {
			t.Fatalf("%q 的移除按钮不可见 bounds=%+v", v, r)
		}
		return r
	}

	t.Run("enabled_pointer", func(t *testing.T) {
		disabled := false
		selected := []string{"北京", "上海"}
		tt := newTester(&disabled, &selected)
		settle(tt)
		for _, v := range []string{"北京", "上海"} {
			r := removeRect(t, tt, v)
			tt.Move(r.X+r.W/2, r.Y+r.H/2)
			tt.Frame()
			if got := tt.Cursor(); got != ui.CursorPointer {
				t.Fatalf("%q 移除按钮中心 cursor = %v，want CursorPointer", v, got)
			}
			tt.Move(r.X+1, r.Y+r.H/2)
			tt.Frame()
			if got := tt.Cursor(); got != ui.CursorPointer {
				t.Fatalf("%q 移除按钮左侧 cursor = %v，want CursorPointer", v, got)
			}
		}
		tt.Move(2, 2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorDefault {
			t.Fatalf("离开控件 cursor = %v，want CursorDefault", got)
		}
		info, ok := tt.Access("多选触发器")
		if !ok {
			t.Fatal("找不到多选触发器")
		}
		b := info.Bounds
		tt.Move(b.X+b.W-4, b.Y+b.H/2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorText {
			t.Fatalf("移除按钮外的 trigger 根 cursor = %v，want CursorText（Round27 根继承不能变）", got)
		}
	})

	t.Run("disabled_remove_absent", func(t *testing.T) {
		disabled := true
		selected := []string{"北京", "上海"}
		tt := newTester(&disabled, &selected)
		settle(tt)
		for _, v := range []string{"北京", "上海"} {
			if _, ok := tt.Find("移除 " + v); ok {
				t.Fatalf("disabled 仍渲染 %q 的移除按钮（antd closable=false）", v)
			}
			if _, ok := tt.Find(v); !ok {
				t.Fatalf("disabled 应保留标签 %q", v)
			}
		}
		if tt.HasText("移除") {
			t.Fatalf("disabled 仍有移除标签文案：%q", tt.Texts())
		}
		if !slices.Equal(selected, []string{"北京", "上海"}) {
			t.Fatalf("disabled 标签被修改：%v", selected)
		}
	})

	t.Run("toggle_disabled", func(t *testing.T) {
		disabled := false
		selected := []string{"北京", "上海"}
		tt := newTester(&disabled, &selected)
		settle(tt)
		r := removeRect(t, tt, "北京")
		tt.Move(r.X+r.W/2, r.Y+r.H/2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("启用移除按钮 cursor = %v，want CursorPointer", got)
		}
		disabled = true
		tt.Frame()
		if _, ok := tt.Find("移除 北京"); ok {
			t.Fatal("启用→disabled 后仍能找到移除按钮")
		}
		if _, ok := tt.Find("北京"); !ok {
			t.Fatal("启用→disabled 后标签北京消失")
		}
		disabled = false
		tt.Frame()
		r = removeRect(t, tt, "北京")
		tt.Move(r.X+r.W/2, r.Y+r.H/2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("disabled→启用移除按钮 cursor = %v，want CursorPointer", got)
		}
	})

	t.Run("click_remove_enabled", func(t *testing.T) {
		disabled := false
		selected := []string{"北京", "上海"}
		tt := newTester(&disabled, &selected)
		settle(tt)
		r := removeRect(t, tt, "北京")
		tt.Move(r.X+r.W/2, r.Y+r.H/2)
		tt.Frame()
		if err := tt.Click("移除 北京"); err != nil {
			t.Fatalf("点击移除按钮失败：%v", err)
		}
		tt.Frame()
		if !slices.Equal(selected, []string{"上海"}) {
			t.Fatalf("点击移除后 selected = %v，want [上海]", selected)
		}
		if _, ok := tt.Find("移除 北京"); ok {
			t.Fatal("点击移除后北京标签仍在")
		}
		if _, ok := tt.Find("移除 上海"); !ok {
			t.Fatal("点击移除北京后上海标签的移除按钮应仍在")
		}
		info, ok := tt.Access("多选触发器")
		if !ok {
			t.Fatal("点击移除后找不到多选触发器")
		}
		if info.Expanded {
			t.Fatal("点击标签移除按钮不应打开多选浮层")
		}
	})
}
