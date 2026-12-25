package ant_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// tableTreeOrder 从 Tester 的可见文本顺序中筛出树形表格行名；tt.Texts() 已按
// 屏幕从上到下返回，用作“父→子树→下一兄弟”前序的可见证据。
func tableTreeOrder(tt *ui.Tester, names []string) []string {
	known := make(map[string]bool, len(names))
	for _, n := range names {
		known[n] = true
	}
	got := make([]string, 0, len(names))
	for _, text := range tt.Texts() {
		if known[text] {
			got = append(got, text)
		}
	}
	return got
}

func tableTreeWant(t *testing.T, tt *ui.Tester, stage string, want []string) {
	t.Helper()
	if got := tableTreeOrder(tt, want); !slices.Equal(got, want) {
		t.Errorf("%s 树形行序 = %v，want %v", stage, got, want)
	}
}

// tableTreeSortFixture 返回 3 层、4 根、10 行的森林：
//
//	src ─ main.go ─ util.go
//	    └ ant.go
//	docs ─ README.md
//	assets ─ logo.svg
//	tests ─ smoke_test.go
//
// 原始行序是前序；排序必须让每个根的整棵子树连续，不能把子/孙按全局键值
// 插到别的根之间或父之前。
func tableTreeSortFixture() ([][]string, func(int) []int) {
	rows := [][]string{
		{"src", ""}, {"main.go", "4.2 KB"}, {"ant.go", "1.8 KB"}, {"util.go", "1.0 KB"},
		{"docs", ""}, {"README.md", "2.1 KB"}, {"assets", ""}, {"logo.svg", "0.8 KB"},
		{"tests", ""}, {"smoke_test.go", "1.2 KB"},
	}
	children := func(row int) []int {
		switch row {
		case 0:
			return []int{1, 2}
		case 1:
			return []int{3}
		case 4:
			return []int{5}
		case 6:
			return []int{7}
		case 8:
			return []int{9}
		}
		return nil
	}
	return rows, children
}

// TestUIUXTableExpandableRecursiveSort：TableExpandable 与排序组合对齐 antd
// getSortData：每个父节点的直接 children 独立按当前排序键稳定排序，再递归
// children 输出父→子树前序；父子不互比。升序/降序/第三次取消（恢复原始
// 行序）都验证；原始行下标、展开与层级缩进沿用既有语义。
func TestUIUXTableExpandableRecursiveSort(t *testing.T) {
	rows, children := tableTreeSortFixture()
	cols := []ant.TableColumn{{Title: "名称", Sortable: true}, {Title: "大小", Width: 100}}
	expanded := ui.NewSet(0, 1, 4, 6, 8)
	tt := ui.NewTester(dataFillView(func() {
		ant.Table(cols, rows, ant.TableExpandable(children, expanded))
	}), 900, 760)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	original := []string{"src", "main.go", "ant.go", "util.go", "docs", "README.md", "assets", "logo.svg", "tests", "smoke_test.go"}
	ascending := []string{"assets", "logo.svg", "docs", "README.md", "src", "ant.go", "main.go", "util.go", "tests", "smoke_test.go"}
	descending := []string{"tests", "smoke_test.go", "src", "main.go", "util.go", "ant.go", "docs", "README.md", "assets", "logo.svg"}
	tableTreeWant(t, tt, "初始", original)
	for i, want := range [][]string{ascending, descending, original} {
		if err := tt.Click("名称"); err != nil {
			t.Fatalf("第%d次点击名称表头失败: %v", i+1, err)
		}
		tt.Frame()
		labels := []string{"升序", "降序", "取消排序"}
		tableTreeWant(t, tt, labels[i], want)
	}
	tt.Close()
}

// TestUIUXTableExpandableRecursiveSortStable：排序键相同时兄弟/根保持原始
// 行序（asc 与 desc 都稳定）；nil children 与显式空 []int 均为叶子；排序
// 往返后第三次点击取消恢复原始前序。按“次序”列排序（根2,2,3；子1,1,1）。
func TestUIUXTableExpandableRecursiveSortStable(t *testing.T) {
	rows := [][]string{
		{"rootB", "2"}, {"childB", "1"},
		{"rootA", "2"}, {"childA1", "1"}, {"childA2", "1"},
		{"rootC", "3"},
	}
	children := func(row int) []int {
		switch row {
		case 0:
			return []int{1}
		case 2:
			return []int{3, 4}
		case 5:
			return []int{} // 显式空 children 也应是叶子，不丢行
		}
		return nil
	}
	cols := []ant.TableColumn{{Title: "名称"}, {Title: "次序", Sortable: true, Width: 100}}
	tt := ui.NewTester(dataFillView(func() {
		ant.Table(cols, rows, ant.TableExpandable(children, ui.NewSet(0, 2)))
	}), 700, 520)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	original := []string{"rootB", "childB", "rootA", "childA1", "childA2", "rootC"}
	ascending := []string{"rootB", "childB", "rootA", "childA1", "childA2", "rootC"}
	descending := []string{"rootC", "rootB", "childB", "rootA", "childA1", "childA2"}
	tableTreeWant(t, tt, "初始", original)
	for i, want := range [][]string{ascending, descending, original} {
		if err := tt.Click("次序"); err != nil {
			t.Fatalf("第%d次点击次序表头失败: %v", i+1, err)
		}
		tt.Frame()
		tableTreeWant(t, tt, []string{"升序（稳定）", "降序（稳定）", "取消排序"}[i], want)
	}
	tt.Close()
}

// TestUIUXTableExpandableRecursiveSortPagination：排序先于树形分页；根按
// 当前排序键排列，一页包含该页根的完整可见子树，页数仍按顶层行计。升序
// 页1=assets/docs，页2=src/tests；第2页切降序根序变 tests/src/docs/assets，
// 页2为 docs/assets；第三次取消排序恢复原根序 src/docs/assets/tests，页2为
// assets/tests。当前页在排序变化时保留。
func TestUIUXTableExpandableRecursiveSortPagination(t *testing.T) {
	rows, children := tableTreeSortFixture()
	cols := []ant.TableColumn{{Title: "名称", Sortable: true}, {Title: "大小", Width: 100}}
	expanded := ui.NewSet(0, 1, 4, 6, 8)
	page := ui.NewSignal(1)
	tt := ui.NewTester(dataFillView(func() {
		ant.Table(cols, rows,
			ant.TableExpandable(children, expanded),
			ant.TablePageSize(2),
			ant.TableCurrent(page),
		)
	}), 900, 680)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if err := tt.Click("名称"); err != nil {
		t.Fatalf("点击名称表头失败: %v", err)
	}
	tt.Frame()
	tableTreeWant(t, tt, "升序第1页", []string{"assets", "logo.svg", "docs", "README.md"})
	page.Set(2)
	tt.Frame()
	tableTreeWant(t, tt, "升序第2页", []string{"src", "ant.go", "main.go", "util.go", "tests", "smoke_test.go"})
	if err := tt.Click("名称"); err != nil {
		t.Fatalf("再次点击名称表头失败: %v", err)
	}
	tt.Frame()
	if page.Peek() != 2 {
		t.Errorf("排序变化重置了当前页: page=%d，want 2", page.Peek())
	}
	tableTreeWant(t, tt, "降序第2页", []string{"docs", "README.md", "assets", "logo.svg"})
	if err := tt.Click("名称"); err != nil {
		t.Fatalf("第三次点击名称表头失败: %v", err)
	}
	tt.Frame()
	tableTreeWant(t, tt, "取消排序第2页", []string{"assets", "logo.svg", "tests", "smoke_test.go"})
	tt.Close()
}
