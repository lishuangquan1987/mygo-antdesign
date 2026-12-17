package ant_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestParallelFormBuildContract 锁定构建期全局状态（Form 布局栈、CheckboxGroup
// 栈、校验态等）的并发契约：与 MyGo 的 UI / 信号图一样，它们是进程级单线程
// 模型——MyGo 在非窗口线程构建元素会直接 panic（ui.Current），并行测试必须
// 先通过 ui.TakeTurn 申领回合。该测试用 t.Parallel + TakeTurn 让两个 Form
// 视图在并行的子测试里构建，确认彼此的分组选项与校验态不串位；配合 -race
// 也覆盖包内互斥锁。
func TestParallelFormBuildContract(t *testing.T) {
	for _, name := range []string{"甲", "乙"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ui.TakeTurn(t)

			text := ui.NewSignal("")
			checked := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				ant.Apply(ant.Light())
				ant.Form(func() {
					ant.FormItem("名称", func() {
						ant.TextInput(text, ant.AriaLabel(name+"-input"))
					})
					ant.FormItem("开关", func() {
						ant.CheckboxGroup("分组", func() {
							ant.Checkbox(checked, name+"-选项")
						})
					})
				})
			}, 420, 240)
			tt.Frame()
			if !tt.HasText(name + "-选项") {
				t.Errorf("%s: 未渲染自身分组的选项", name)
			}
			other := "乙"
			if name == "乙" {
				other = "甲"
			}
			if tt.HasText(other + "-选项") {
				t.Errorf("%s: 渲染了另一个视图的选项 %s-选项（构建期状态串位）", name, other)
			}
			if err := tt.Click(name + "-选项"); err != nil {
				t.Fatalf("%s: 点击自身选项失败: %v", name, err)
			}
			tt.Frame()
			if !checked.Peek() {
				t.Errorf("%s: 点击后本视图信号未更新", name)
			}
		})
	}
}
