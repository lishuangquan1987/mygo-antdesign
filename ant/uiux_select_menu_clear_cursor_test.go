package ant_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXSelectMenuClearCursor：antd 6.7.2 Select 家族两个明确光标端点。
//   - select/style/dropdown.js:86 `.ant-select-item { cursor:pointer }`，组标题
//     :93 是 default，disabled option :126 是 not-allowed。v1 Select 家族
//     的 options 是 []string，没有逐项禁用 API，所以本轮只补所有选项 →
//     CursorPointer；SelectGrouped 的组标题保持 default（不把面板设 pointer）。
//     dropdown.js:79 的滚动条未在本轮处理（留 §3，本测不另断）。
//   - select/style/index.js:70 `.ant-select-clear { cursor:pointer }`（无
//     disabled 变体；clear 只在未禁用且 hover/focus/触屏时出现）。v1
//     Select/SelectMulti/SelectSearch/Combobox/Autocomplete/Cascader/
//     TreeSelect 七组 kind 的 clear 按钮此前未设 Cursor（5 个创建点，
//     共覆盖 9 个公开构造入口，含 SelectGrouped/SelectOf），探针全部落回 default。
//
// 未在本轮：Select 根 trigger 的 pointer（antd select-input.js:107）与
// show-search 的 text（:280-282）、disabled 根 not-allowed（:178-185）、
// multi 标签 remove 的 pointer（select-input-multiple.js:97）仍列 §3。
func TestUIUXSelectMenuClearCursor(t *testing.T) {
	settle := func(tt *ui.Tester) {
		for i := 0; i < 3; i++ {
			tt.Frame()
		}
		tt.Move(2, 2)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
	}
	menuKinds := []string{"select", "multi", "search", "combobox", "autocomplete"}
	for _, kind := range menuKinds {
		t.Run("menu_"+kind, func(t *testing.T) {
			city := ""
			var tags []string
			tt := ui.NewTester(func(c *ui.Context) {
				ant.Apply(c, ant.Light())
				ui.Column(c).Padding(24).Children(func() {
					aria := ant.AriaLabel("菜单触发器")
					switch kind {
					case "select":
						ant.Select(c, &city, []string{"北京", "上海"}, aria)
					case "multi":
						ant.SelectMulti(c, &tags, []string{"北京", "上海"}, aria)
					case "search":
						ant.SelectSearch(c, &city, []string{"北京", "上海"}, aria)
					case "combobox":
						ant.Combobox(c, &city, []string{"北京", "上海"}, aria)
					case "autocomplete":
						ant.Autocomplete(c, &city, []string{"北京", "上海"}, aria)
					}
				})
			}, 420, 280)
			settle(tt)
			info, ok := tt.Access("菜单触发器")
			if !ok {
				t.Fatalf("%s 找不到触发器", kind)
			}
			tt.ClickAt(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
			tt.Frame()
			for _, label := range []string{"北京", "上海"} {
				r, ok := tt.Find(label)
				if !ok {
					t.Fatalf("%s 打开后找不到选项 %q", kind, label)
				}
				tt.Move(r.X+r.W/2, r.Y+r.H/2)
				tt.Frame()
				if got := tt.Cursor(); got != ui.CursorPointer {
					t.Fatalf("%s 选项 %q hover cursor = %v，want CursorPointer（antd .ant-select-item）", kind, label, got)
				}
			}
		})
	}

	t.Run("menu_multi_max_count", func(t *testing.T) {
		tags := []string{"北京"}
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.SelectMulti(c, &tags, []string{"北京", "上海"},
					ant.SelectMultiMaxCount(1), ant.AriaLabel("限流多选"))
			})
		}, 420, 280)
		settle(tt)
		info, ok := tt.Access("限流多选")
		if !ok {
			t.Fatal("找不到 maxCount SelectMulti 触发器")
		}
		tt.ClickAt(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
		tt.Frame()
		beijing, ok := tt.AccessByRole(ui.RoleButton, "北京")
		if !ok {
			t.Fatal("maxCount SelectMulti 打开后找不到已选项「北京」")
		}
		tt.Move(beijing.Bounds.X+beijing.Bounds.W/2, beijing.Bounds.Y+beijing.Bounds.H/2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("SelectMulti 满额已选项 hover cursor = %v，want CursorPointer（可点移除）", got)
		}
		shanghai, ok := tt.AccessByRole(ui.RoleButton, "上海")
		if !ok {
			t.Fatal("maxCount SelectMulti 打开后找不到未选项「上海」")
		}
		tt.Move(shanghai.Bounds.X+shanghai.Bounds.W/2, shanghai.Bounds.Y+shanghai.Bounds.H/2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorNotAllowed {
			t.Fatalf("SelectMulti 满额未选项 hover cursor = %v，want CursorNotAllowed（rc-select overMaxCount disabled）", got)
		}
		tt.ClickAt(shanghai.Bounds.X+shanghai.Bounds.W/2, shanghai.Bounds.Y+shanghai.Bounds.H/2)
		tt.Frame()
		if len(tags) != 1 || tags[0] != "北京" {
			t.Fatalf("点击满额未选项后 tags = %v，want [北京]（disabled 不得新增）", tags)
		}
	})

	t.Run("menu_grouped_header_default", func(t *testing.T) {
		city := ""
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.SelectGrouped(c, &city, []ant.SelectGroup{{
					Label:   "华东",
					Options: []string{"上海"},
				}}, ant.AriaLabel("分组触发器"))
			})
		}, 420, 240)
		settle(tt)
		info, ok := tt.Access("分组触发器")
		if !ok {
			t.Fatal("找不到分组 Select 触发器")
		}
		tt.ClickAt(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
		tt.Frame()
		r, ok := tt.Find("上海")
		if !ok {
			t.Fatal("分组 Select 打开后找不到选项「上海」")
		}
		tt.Move(r.X+r.W/2, r.Y+r.H/2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("分组 Select 选项 hover cursor = %v，want CursorPointer", got)
		}
		head, ok := tt.Find("华东")
		if !ok {
			t.Fatal("分组 Select 打开后找不到组标题「华东」")
		}
		tt.Move(head.X+head.W/2, head.Y+head.H/2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorDefault {
			t.Fatalf("SelectGrouped 组标题 hover cursor = %v，want CursorDefault（antd :93）", got)
		}
	})

	clearKinds := []string{"select", "multi", "search", "combobox", "autocomplete", "cascader", "treeselect"}
	for _, kind := range clearKinds {
		t.Run("clear_"+kind, func(t *testing.T) {
			f := newSelectClearFixture()
			tt := newSelectClearTester(kind, f)
			tt.Frame()
			tt.Move(2, 2)
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			info, ok := tt.Access(f.aria)
			if !ok {
				t.Fatalf("%s 找不到触发器 %q", kind, f.aria)
			}
			tt.Move(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
			tt.Frame()
			tt.Advance(400 * time.Millisecond)
			tt.Frame()
			clearLabel := selectClearLabel(kind)
			r, ok := tt.Find(clearLabel)
			if !ok {
				t.Fatalf("%s 悬停触发器后应显示 clear %q", kind, clearLabel)
			}
			tt.Move(r.X+r.W/2, r.Y+r.H/2)
			tt.Frame()
			if got := tt.Cursor(); got != ui.CursorPointer {
				t.Fatalf("%s clear hover cursor = %v，want CursorPointer（select/style/index.js:70）", kind, got)
			}
		})
	}
}
