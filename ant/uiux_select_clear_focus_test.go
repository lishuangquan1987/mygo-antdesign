package ant_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestUIUXMotionSelectFamilyClearFocus：antd 6.7.2 rc-select 1.12.0 的
// clear 按钮 onMouseDown preventDefault() 保持输入焦点，onClick 的
// onClearMouseDown 再调 containerRef.current?.focus()；所以指针点 7 个
// Select 家族的 clear 后，焦点应在清值后仍留在控件（原聚焦）或回到控件
// （从悬停态开始时本来未聚焦）。v1 之前 clear 按钮点击使自身获焦，清值
// 后按钮卸载、焦点落到 0。这里用 KeepFocus() 阻止 pointerDown 换焦，并在
// clear Clicked 时把焦点交回触发器/输入。键盘 Enter 激活 clear 也走
// Clicked，同样回到控件（只测 5 个 clear 可 Tab 的控件；v1 的 triggerBox
// 沿用既有 TabStop(false)，其 antd 默认 button 可 Tab 的差异属既有边界）。
func TestUIUXMotionSelectFamilyClearFocus(t *testing.T) {
	kinds := []string{"select", "multi", "search", "combobox", "autocomplete", "cascader", "treeselect"}

	t.Run("pointer_while_focused", func(t *testing.T) {
		for _, kind := range kinds {
			t.Run(kind, func(t *testing.T) {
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
				tt.ClickAt(info.Bounds.X+40, info.Bounds.Y+info.Bounds.H/2)
				tt.Frame()
				tt.Key(0, ui.KeyEscape)
				tt.Frame()
				info, ok = tt.Access(f.aria)
				if !ok || info.Expanded || !info.Focused {
					t.Fatalf("%s Esc 关闭后 ok=%v Expanded=%v Focused=%v，want true/false/true", kind, ok, info.Expanded, info.Focused)
				}
				if !tt.Focused(f.aria) {
					t.Fatalf("%s 清值前触发器未聚焦", kind)
				}
				clearLabel := selectClearLabel(kind)
				r, ok := tt.Find(clearLabel)
				if !ok {
					t.Fatalf("%s 聚焦后找不到 clear %q", kind, clearLabel)
				}
				tt.Move(r.X+r.W/2, r.Y+r.H/2)
				tt.Frame()
				// antd clear onMouseDown preventDefault：按住未释放时原焦点
				// 不能先跳到 clear；旧实现只保留 Focus() 也能让松开后最终
				// 聚焦，本条专门抓 KeepFocus 的 pointerDown 语义。
				tt.Press(r.X+r.W/2, r.Y+r.H/2)
				tt.Frame()
				if !tt.Focused(f.aria) {
					t.Fatalf("%s 按住 clear 未释放时焦点已离开 %q（KeepFocus 未生效）", kind, f.aria)
				}
				if !f.hasValue(kind) {
					t.Fatalf("%s 仅按住 clear 未释放就已清值，期望 Clicked 在松开后", kind)
				}
				tt.Release(r.X+r.W/2, r.Y+r.H/2)
				tt.Frame()
				tt.Frame()
				if f.hasValue(kind) || f.changed != 1 {
					t.Fatalf("%s 清值后 hasValue=%v changed=%d，want false/1", kind, f.hasValue(kind), f.changed)
				}
				if !tt.Focused(f.aria) {
					t.Fatalf("%s 指针点 clear 后焦点丢失（want %q 仍聚焦）", kind, f.aria)
				}
				info, ok = tt.Access(f.aria)
				if !ok || !info.Focused {
					t.Fatalf("%s 指针点 clear 后 Access Found=%v Focused=%v，want true/true", kind, ok, info.Focused)
				}
				if _, ok := tt.Find(clearLabel); ok {
					t.Fatalf("%s 清值后 clear %q 应消失", kind, clearLabel)
				}
			})
		}
	})

	t.Run("pointer_from_unfocused_hover", func(t *testing.T) {
		for _, kind := range kinds {
			t.Run(kind, func(t *testing.T) {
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
				if tt.Focused(f.aria) {
					t.Fatalf("%s 未点击时不应已聚焦", kind)
				}
				clearLabel := selectClearLabel(kind)
				r, ok := tt.Find(clearLabel)
				if !ok {
					t.Fatalf("%s 悬停后找不到 clear %q", kind, clearLabel)
				}
				tt.Move(r.X+r.W/2, r.Y+r.H/2)
				tt.Frame()
				tt.Press(r.X+r.W/2, r.Y+r.H/2)
				tt.Frame()
				if tt.Focused(clearLabel) {
					t.Fatalf("%s 未聚焦时按住 clear 把它抢成焦点（KeepFocus 未生效）", kind)
				}
				if !f.hasValue(kind) {
					t.Fatalf("%s 未聚焦时仅按住 clear 未释放就已清值", kind)
				}
				tt.Release(r.X+r.W/2, r.Y+r.H/2)
				tt.Frame()
				tt.Frame()
				if f.hasValue(kind) || f.changed != 1 {
					t.Fatalf("%s 悬停态清值后 hasValue=%v changed=%d，want false/1", kind, f.hasValue(kind), f.changed)
				}
				if !tt.Focused(f.aria) {
					t.Fatalf("%s 未聚焦时点 clear 后焦点未回到 %q", kind, f.aria)
				}
				info, ok = tt.Access(f.aria)
				if !ok || !info.Focused {
					t.Fatalf("%s 悬停态点 clear 后 Access Found=%v Focused=%v，want true/true", kind, ok, info.Focused)
				}
				if _, ok := tt.Find(clearLabel); ok {
					t.Fatalf("%s 悬停态清值后 clear %q 应消失", kind, clearLabel)
				}
			})
		}
	})

	for _, kind := range []string{"select", "multi", "search", "combobox", "autocomplete"} {
		t.Run("keyboard_enter_"+kind, func(t *testing.T) {
			f := newSelectClearFixture()
			tt := newSelectClearTester(kind, f)
			tt.Frame()
			tt.Move(2, 2)
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			clearLabel := selectClearLabel(kind)
			found := false
			for i := 0; i < 10; i++ {
				tt.Key(0, ui.KeyTab)
				tt.Frame()
				if _, ok := tt.Find(clearLabel); !ok {
					continue
				}
				// color 200ms CSS ease：焦点落到 clear 的当帧仍为191，
				// 等过渡到位后才出现 focus-visible 的140。
				tt.Advance(200 * time.Millisecond)
				tt.Frame()
				r, ok := tt.Find(clearLabel)
				if !ok {
					continue
				}
				if uiuxMotionRGB(selectClearDarkest(tt, r), 140, 140, 140) {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("%s 连续 Tab 后 clear %q 未获得键盘焦点", kind, clearLabel)
			}
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			tt.Frame()
			if f.hasValue(kind) || f.changed != 1 {
				t.Fatalf("%s 键盘 Enter 清值后 hasValue=%v changed=%d，want false/1", kind, f.hasValue(kind), f.changed)
			}
			if !tt.Focused(f.aria) {
				t.Fatalf("%s 键盘 Enter 清值后焦点未回到 %q", kind, f.aria)
			}
			info, ok := tt.Access(f.aria)
			if !ok || !info.Focused {
				t.Fatalf("%s 键盘 Enter 清值后 Access Found=%v Focused=%v，want true/true", kind, ok, info.Focused)
			}
			if _, ok := tt.Find(clearLabel); ok {
				t.Fatalf("%s 键盘清值后 clear %q 应消失", kind, clearLabel)
			}
		})
	}
}
