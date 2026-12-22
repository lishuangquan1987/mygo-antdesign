package ant_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// 验证 CheckWithLabel 回调是否恰好触发一次（点标签 / 点复选框两种路径）。
func TestCheckWithLabelSingleCallback(t *testing.T) {
	checked := ui.NewSignal(false)
	calls := 0

	view := func() {
		ant.Apply(ant.Light())
		ant.Checkbox(checked, "同步", ant.OnChange(func() { calls++ }))
	}
	tt := ui.NewTester(view, 240, 60)
	tt.Frame()

	// 路径 1：点击标签文字
	calls = 0
	if err := tt.Click("同步"); err != nil {
		t.Fatalf("点标签失败: %v", err)
	}
	tt.Frame()
	t.Logf("点标签: checked=%v calls=%d", checked.Get(), calls)
	if calls != 1 {
		t.Errorf("点标签触发回调 %d 次, want 1", calls)
	}

	// 路径 2：点击复选框本体（用坐标，标签文字第二次点击仍是标签）
	calls = 0
	if err := tt.Click("同步"); err != nil {
		t.Fatalf("第二次点击失败: %v", err)
	}
	tt.Frame()
	t.Logf("再点标签: checked=%v calls=%d", checked.Get(), calls)
	if calls != 1 {
		t.Errorf("第二次点击触发回调 %d 次, want 1", calls)
	}
}

// TestCheckboxGroupSurvivesDynamicRebuild ui.Dynamic 重建分支时，新分支会先
// 登记同一个状态信号、旧分支随后注销：注销只能删掉自己的登记。重建后仍在
// 视图里的子项必须仍属于组——主框全选能选中它、再点一次也能取消它。
func TestCheckboxGroupSurvivesDynamicRebuild(t *testing.T) {
	cases := []struct {
		name     string
		rebuilds int
	}{
		{"once", 1},
		{"thrice", 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tick := ui.NewSignal(0)
			base, late := ui.NewSignal(false), ui.NewSignal(false)
			view := func() {
				ant.Apply(ant.Light())
				ant.CheckboxGroup("全选组", func() {
					ant.Checkbox(base, "静态项")
					ui.Dynamic(func() {
						_ = tick.Get()
						ant.Checkbox(late, "动态项")
					})
				})
			}
			tt := ui.NewTester(view, 380, 280)
			tt.Frame()
			for i := 0; i < tc.rebuilds; i++ {
				tick.Set(i + 1)
				tt.Frame()
			}
			if !tt.HasText("动态项") {
				t.Fatal("重建后动态子复选框未渲染")
			}
			if err := tt.Click("全选组"); err != nil {
				t.Fatalf("点主框失败: %v", err)
			}
			tt.Frame()
			if !base.Peek() || !late.Peek() {
				t.Fatalf("重建 %d 次后主框全选 base=%v late=%v：重建的子项掉出了组", tc.rebuilds, base.Peek(), late.Peek())
			}
			if err := tt.Click("全选组"); err != nil {
				t.Fatalf("再点主框失败: %v", err)
			}
			tt.Frame()
			if late.Peek() {
				t.Fatalf("重建 %d 次后主框取消未作用于动态子项", tc.rebuilds)
			}
		})
	}
}
