package ant_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

var tableCols = []ant.TableColumn{
	{Title: "名称", Sortable: true},
	{Title: "年龄", Sortable: true},
}

var tableRows = [][]string{
	{"张三", "34"},
	{"李四", "28"},
	{"王五", "42"},
}

func TestTableRendersHeadersAndCells(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		ant.Table(tableCols, tableRows)
	}
	tt := ui.NewTester(view, 400, 200)
	tt.Frame()
	for _, want := range []string{"名称", "年龄", "张三", "李四", "王五"} {
		if !tt.HasText(want) {
			t.Errorf("表格 %q 未渲染", want)
		}
	}
}

func TestTableSortByHeader(t *testing.T) {
	rows := [][]string{{"3", "c"}, {"1", "a"}, {"2", "b"}}
	cols := []ant.TableColumn{{Title: "编号", Sortable: true}, {Title: "字母"}}
	view := func() {
		ant.Apply(ant.Light())
		ant.Table(cols, rows)
	}
	tt := ui.NewTester(view, 320, 220)
	tt.Frame()
	// 初始顺序 3 1 2；点击表头按「编号」升序 → 1 2 3。
	if err := tt.Click("编号"); err != nil {
		t.Fatalf("点击表头失败: %v", err)
	}
	tt.Frame()
	texts := tt.Texts()
	pos := func(s string) int {
		for i, x := range texts {
			if x == s {
				return i
			}
		}
		return -1
	}
	if pos("1") > pos("2") || pos("2") > pos("3") {
		t.Errorf("升序排序错误，texts=%v", texts)
	}
	// 再次点击切换降序 → 3 2 1。
	if err := tt.Click("编号"); err != nil {
		t.Fatalf("再次点击表头失败: %v", err)
	}
	tt.Frame()
	texts = tt.Texts()
	if pos("3") > pos("2") || pos("2") > pos("1") {
		t.Errorf("降序排序错误，texts=%v", texts)
	}
}

// TestTableNumericSort 验证数字列按数值排序（"9" 排在 "10" 前）。
func TestTableNumericSort(t *testing.T) {
	rows := [][]string{{"10", "x"}, {"9", "y"}, {"2", "z"}}
	cols := []ant.TableColumn{{Title: "数量", Sortable: true}, {Title: "备注"}}
	view := func() {
		ant.Apply(ant.Light())
		ant.Table(cols, rows)
	}
	tt := ui.NewTester(view, 320, 220)
	tt.Frame()
	if err := tt.Click("数量"); err != nil {
		t.Fatalf("点击表头失败: %v", err)
	}
	tt.Frame()
	texts := tt.Texts()
	pos := func(s string) int {
		for i, x := range texts {
			if x == s {
				return i
			}
		}
		return -1
	}
	// 数值升序：2 9 10（字符串比较会得到 10 2 9）。
	if pos("2") > pos("9") || pos("9") > pos("10") {
		t.Errorf("数值升序错误，texts=%v", texts)
	}
}

func TestTableSelection(t *testing.T) {
	// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
	var chosen ui.Selection[int]
	view := func() {
		ant.Apply(ant.Light())
		ant.Table(tableCols, tableRows, ant.TableSelection(&chosen))
	}
	tt := ui.NewTester(view, 400, 200)
	tt.Frame()
	if err := tt.Click("李四"); err != nil {
		t.Fatalf("点击行失败: %v", err)
	}
	tt.Frame()
	if !chosen.Has(1) {
		t.Error("点击行后未选中 row 1")
	}
	// 单击替换选择；Cmd-click（Linux 为 Ctrl-click）添加/移除。
	if err := tt.Click("王五"); err != nil {
		t.Fatalf("点击第二行失败: %v", err)
	}
	tt.Frame()
	if !chosen.Has(2) || chosen.Has(1) {
		t.Error("单击应替换选择为 row 2")
	}
	if err := tt.ClickWith(ui.Cmd, "李四"); err != nil {
		t.Fatalf("Cmd 点击失败: %v", err)
	}
	tt.Frame()
	if !chosen.Has(1) || !chosen.Has(2) || chosen.Len() != 2 {
		t.Errorf("Cmd-click 未添加 row 1，len=%d", chosen.Len())
	}
	if err := tt.ClickWith(ui.Cmd, "李四"); err != nil {
		t.Fatalf("Cmd 再次点击失败: %v", err)
	}
	tt.Frame()
	if chosen.Has(1) || chosen.Len() != 1 {
		t.Errorf("Cmd-click 未取消 row 1，len=%d", chosen.Len())
	}
}

func TestTableFollowsThemeAndDensity(t *testing.T) {
	for _, tk := range []*ant.AntToken{
		ant.Light(),
		ant.Dark(),
		ant.Light(ant.WithDensity(ant.Compact)),
		ant.Dark(ant.WithDensity(ant.Compact), ant.WithPrimary(style.Hex("#7c3aed"))),
	} {
		token := tk
		// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
		var chosen ui.Selection[int]
		view := func() {
			ant.Apply(token)
			ant.Table(tableCols, tableRows, ant.TableSelection(&chosen))
		}
		tt := ui.NewTester(view, 360, 200)
		tt.Frame()
		if tt.FramePending() {
			t.Errorf("密度 %v 下表格持续请求帧", token.Density)
		}
		if !tt.HasText("张三") {
			t.Errorf("密度 %v 下表格未渲染完整", token.Density)
		}
	}
}

func TestTableComparatorSort(t *testing.T) {
	// 「3 km」不是纯数字，默认字符串比较会得到 1 20 3；
	// 自定义比较器按前缀数值排，应得到 1 3 20。
	rows := [][]string{{"20 km"}, {"3 km"}, {"1 km"}}
	cols := []ant.TableColumn{{
		Title: "里程", Sortable: true,
		Comparator: func(a, b string) int {
			pa := a
			pb := b
			if i := strings.IndexByte(pa, ' '); i >= 0 {
				pa = pa[:i]
			}
			if i := strings.IndexByte(pb, ' '); i >= 0 {
				pb = pb[:i]
			}
			na, _ := strconv.Atoi(pa)
			nb, _ := strconv.Atoi(pb)
			return na - nb
		},
	}}
	view := func() {
		ant.Apply(ant.Light())
		ant.Table(cols, rows)
	}
	tt := ui.NewTester(view, 320, 220)
	tt.Frame()
	if err := tt.Click("里程"); err != nil {
		t.Fatalf("点击表头失败: %v", err)
	}
	tt.Frame()
	texts := tt.Texts()
	pos := func(s string) int {
		for i, x := range texts {
			if x == s {
				return i
			}
		}
		return -1
	}
	if pos("1 km") > pos("3 km") || pos("3 km") > pos("20 km") {
		t.Errorf("自定义比较器升序错误，texts=%v", texts)
	}
}
