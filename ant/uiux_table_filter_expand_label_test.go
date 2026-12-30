package ant_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXTableFilteredExpandLabelFollowsSet 过滤后只剩已展开父行时，外层
// ui.Dynamic 不再为隐藏子行订阅 expandSet.Has(parent)；展开按钮的名称必须
// 自己订阅集合并随收起变为「展开行」，否则读屏/可访问名停留在旧状态。
func TestUIUXTableFilteredExpandLabelFollowsSet(t *testing.T) {
	rows := [][]string{{"src", "研发"}, {"main.go", "测试"}}
	children := func(row int) []int {
		if row == 0 {
			return []int{1}
		}
		return nil
	}
	expanded := ui.NewSet(0)
	cols := []ant.TableColumn{
		{Title: "名称", Width: 180},
		{Title: "部门", ID: "dept", Filters: []ant.TableFilterItem{
			{Label: "研发", Value: "研发"},
			{Label: "测试", Value: "测试"},
		}},
	}
	tt := tfNewTester(func() {
		ant.Table(cols, rows, ant.TableExpandable(children, expanded))
	}, 720, 460)
	defer tt.Close()
	tfOpenFilter(t, tt, tfFilterLabel("部门"))
	tfClick(t, tt, "研发")
	tt.Frame()
	tfClickConfirm(t, tt)

	collapseLabel, expandLabel := ant.DefaultLocale().TableCollapse, ant.DefaultLocale().TableExpand
	if _, ok := tt.AccessByRole(ui.RoleButton, collapseLabel); !ok {
		t.Fatalf("前置条件：过滤到只剩已展开父行后应有 %q 按钮", collapseLabel)
	}
	if err := tt.Click(collapseLabel); err != nil {
		t.Fatalf("点击收起失败: %v", err)
	}
	tt.Frame()
	tt.Advance(350 * time.Millisecond)
	tt.Frame()
	if expanded.Has(0) {
		t.Fatal("点击后 expanded 仍含 0")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, expandLabel); !ok {
		t.Fatalf("已折叠但展开按钮 %q 未出现", expandLabel)
	}
}
