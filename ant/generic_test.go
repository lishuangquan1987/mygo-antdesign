package ant_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestSelectOfRoundTrip SelectOf 选中后把泛型值写回；回调触发时值已是新值。
func TestSelectOfRoundTrip(t *testing.T) {
	type env struct{ name string }
	got := ""
	changed := 0
	view := func() {
		ant.Apply(ant.Light())
		sel := env{"test"}
		selPtr := &sel
		ant.SelectOf(selPtr, []ant.SelectItem[env]{
			{Label: "测试", Value: env{"test"}},
			{Label: "生产", Value: env{"prod"}},
		}, ant.OnChange(func() {
			changed++
			got = selPtr.name // 回调时泛型值应已同步
		}))
	}
	tt := ui.NewTester(view, 320, 240)
	tt.Frame()
	// 点击触发器展开候选面板，再 ↓ 高亮首个候选、Enter 确认。
	rect, ok := tt.Find("测试")
	if !ok {
		t.Fatal("未找到 Select 触发器")
	}
	tt.ClickAt(rect.X+rect.W/2, rect.Y+rect.H/2)
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if changed != 1 {
		t.Fatalf("OnChange 触发次数 = %d, want 1", changed)
	}
	if got != "prod" {
		t.Fatalf("回调里读到的值 = %q, want prod（回调前应完成同步）", got)
	}
}

// TestTableOfKeySelection TableOf 的 Key 选中集：按 Key 增删，行数变化不错位。
func TestTableOfKeySelection(t *testing.T) {
	// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
	var chosen ui.Selection[string]
	clicked := false
	rows := []ant.TableRow[struct{ name string }]{
		{Key: "r1", Cells: []string{"张三"}, Value: struct{ name string }{"张三"}},
		{Key: "r2", Cells: []string{"李四"}, Value: struct{ name string }{"李四"}},
	}
	view := func() {
		ant.Apply(ant.Light())
		ant.TableOf([]ant.TableColumn{{Title: "姓名"}}, rows,
			ant.TableSelectionOf(&chosen),
			ant.TableRender(func(row, col int) ui.Element {
				// 回调闭包可直接按原始行下标取回整行数据（渲染取数）。
				return ant.Paragraph(rows[row].Value.name)
			}))
	}
	tt := ui.NewTester(view, 480, 320)
	tt.Frame()
	if err := tt.Click("张三"); err != nil {
		t.Fatalf("点击行失败: %v", err)
	}
	tt.Frame()
	if !chosen.Has("r1") || chosen.Has("r2") {
		t.Fatalf("选中集应只含 r1，实际 Has(r1)=%v Has(r2)=%v len=%d",
			chosen.Has("r1"), chosen.Has("r2"), chosen.Len())
	}
	_ = clicked
}
