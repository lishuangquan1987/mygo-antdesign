package ant_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXSelectTriggerCursor：antd 6.7.2 select-input.js 的触发器根 cursor。
// :107 基础 .ant-select pointer；:280-282 show-search（非 disabled）text；
// :178-185 disabled 根/input 均 not-allowed；:154 input[readonly] inherit。
// 但 antd Select mode="multiple" 默认 showSearch=true：antd select/index.js:183
// mergedShowSearch=showSearch??contextShowSearch；rc-select useSearchConfig.js
// 在 mode==='multiple' && showSearch===undefined 时返回 true，BaseSelect/
// index.js:457 据此加 -show-search 类 → SelectMulti 根也应 cursor:text。
// v1 探针此前 Select/SelectMulti 触发器所有位置 cursor=0（启用/禁用都错）；
// SelectSearch/Combobox/Autocomplete 的输入区即使 disabled 仍由 MyGo 输入
// 运行期设 CursorText=2，frame 左内边距/右尾又为 0（应 text / disabled
// not-allowed）。实现用 selectTriggerCursor(cfg, searchable) 设置：
//   - Select/SelectGrouped/SelectOf 共用 selectCore 的 sel.Trigger →
//     pointer（disabled not-allowed）；
//   - SelectMulti trigger root → text（默认 showSearch；disabled not-allowed）；
//   - SelectSearch 与 Combobox/Autocomplete 的 frame root 和可编辑 cb.Input →
//     text（disabled not-allowed）。
//   - Cascader/TreeSelect 的 triggerBox root（antd 两者 useSelectStyle 同样
//     复用 .ant-select 根；v1 无 show-search 选项）→ pointer（disabled
//     not-allowed）。
//
// Clear 子按钮的 pointer 由 Round26 已断，仍比继承的根 cursor 优先。
func TestUIUXSelectTriggerCursor(t *testing.T) {
	kinds := []string{"select", "multi", "search", "combobox", "autocomplete", "cascader", "treeselect"}
	newTester := func(kind string, disabled *bool) *ui.Tester {
		city := "北京"
		tags := []string{"北京"}
		path := []string{"zj", "hz"}
		dept := "hz"
		nodes := []ant.CascaderNode{{
			Label: "浙江", Value: "zj",
			Children: []ant.CascaderNode{{Label: "杭州", Value: "hz"}},
		}}
		tree := []ant.TreeNode{{
			Label: "浙江", Key: "zj",
			Children: []ant.TreeNode{{Label: "杭州", Key: "hz"}},
		}}
		return ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				opts := []ant.ControlOption{ant.AriaLabel("触发器"), ant.Disabled(*disabled)}
				switch kind {
				case "select":
					ant.Select(c, &city, []string{"北京", "上海"}, opts...)
				case "multi":
					ant.SelectMulti(c, &tags, []string{"北京", "上海"}, opts...)
				case "search":
					ant.SelectSearch(c, &city, []string{"北京", "上海"}, opts...)
				case "combobox":
					ant.Combobox(c, &city, []string{"北京", "上海"}, opts...)
				case "autocomplete":
					ant.Autocomplete(c, &city, []string{"北京", "上海"}, opts...)
				case "cascader":
					ant.Cascader(c, &path, nodes, opts...)
				case "treeselect":
					ant.TreeSelect(c, &dept, tree, opts...)
				}
			})
		}, 420, 160)
	}
	settle := func(tt *ui.Tester) {
		for i := 0; i < 3; i++ {
			tt.Frame()
		}
		tt.Move(2, 2)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
	}
	enabledCursor := func(kind string) ui.Cursor {
		if kind == "multi" || kind == "search" || kind == "combobox" || kind == "autocomplete" {
			return ui.CursorText
		}
		return ui.CursorPointer
	}
	checkPoints := func(t *testing.T, tt *ui.Tester, kind string, want ui.Cursor) {
		t.Helper()
		info, ok := tt.Access("触发器")
		if !ok {
			t.Fatalf("%s 找不到触发器", kind)
		}
		b := info.Bounds
		cy := b.Y + b.H/2
		points := []struct {
			name string
			p    ui.Point
		}{{"center", ui.Point{X: b.X + b.W/2, Y: cy}}}
		if kind != "search" && kind != "combobox" && kind != "autocomplete" {
			// 非 search 的 Access 是整个 trigger root：左 padding 与右尾
			// 内边距都应继承 root cursor（pointer 或 multi 的 text）；suffix
			// 继承同理，本测不单独命名断言箭头。
			points = append(points,
				struct {
					name string
					p    ui.Point
				}{"leftPadding", ui.Point{X: b.X + 4, Y: cy}},
				struct {
					name string
					p    ui.Point
				}{"rightTail", ui.Point{X: b.X + b.W - 4, Y: cy}},
			)
		} else {
			// show-search 的 Access 是中间 input（Grow(1)）；左右两侧属于
			// frame root 本身，必须同样得到 CursorText/NotAllowed。
			points = append(points,
				struct {
					name string
					p    ui.Point
				}{"leftPadding", ui.Point{X: b.X - 4, Y: cy}},
				struct {
					name string
					p    ui.Point
				}{"rightTail", ui.Point{X: b.X + b.W + 4, Y: cy}},
			)
		}
		for _, pt := range points {
			tt.Move(pt.p.X, pt.p.Y)
			tt.Frame()
			if got := tt.Cursor(); got != want {
				t.Fatalf("%s %s cursor = %v，want %v", kind, pt.name, got, want)
			}
		}
	}

	for _, kind := range kinds {
		for _, state := range []struct {
			name     string
			disabled bool
			want     ui.Cursor
		}{
			{"enabled", false, enabledCursor(kind)},
			{"disabled", true, ui.CursorNotAllowed},
		} {
			t.Run("trigger_"+kind+"_"+state.name, func(t *testing.T) {
				disabled := state.disabled
				tt := newTester(kind, &disabled)
				settle(tt)
				checkPoints(t, tt, kind, state.want)
			})
		}
	}

	for _, kind := range kinds {
		t.Run("toggle_"+kind, func(t *testing.T) {
			disabled := false
			tt := newTester(kind, &disabled)
			settle(tt)
			info, ok := tt.Access("触发器")
			if !ok {
				t.Fatalf("%s 找不到触发器", kind)
			}
			cx := info.Bounds.X + info.Bounds.W/2
			cy := info.Bounds.Y + info.Bounds.H/2
			tt.Move(cx, cy)
			tt.Frame()
			wantEnabled := enabledCursor(kind)
			if got := tt.Cursor(); got != wantEnabled {
				t.Fatalf("%s 启用 center cursor = %v，want %v", kind, got, wantEnabled)
			}
			disabled = true
			tt.Frame()
			if got := tt.Cursor(); got != ui.CursorNotAllowed {
				t.Fatalf("%s 启用→disabled cursor = %v，want CursorNotAllowed（当帧）", kind, got)
			}
			disabled = false
			tt.Frame()
			if got := tt.Cursor(); got != wantEnabled {
				t.Fatalf("%s disabled→启用 cursor = %v，want %v（不能残留）", kind, got, wantEnabled)
			}
		})
	}
}
