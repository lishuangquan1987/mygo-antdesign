package ant_test

import (
	"fmt"
	"image/color"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// dataFillView wraps a sample in a full-width column so Table's Width(Fill)
// gets the Tester width (as in the Gallery).
func dataFillView(build func()) func() {
	return func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill)).Children(build)
	}
}

func dataAbs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// TestTableSizePaddingMapping checks the antd 6.7.2 table size mapping:
// no TableSize = default/large 16/16; explicit Middle = medium 12/8;
// Small 8/8; Large = 16/16 (table/style/size.js). Horizontal padding is read
// from the first header cell's x (the table outer border is 1px); vertical
// padding is inferred from the header-text to first-row-text distance.
func TestTableSizePaddingMapping(t *testing.T) {
	view := dataFillView(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(0)).Children(func() {
			ant.Table([]ant.TableColumn{{Title: "默认"}}, [][]string{{"默认行"}})
			ant.Table([]ant.TableColumn{{Title: "中档"}}, [][]string{{"中档行"}}, ant.TableSize(ant.Middle))
			ant.Table([]ant.TableColumn{{Title: "小档"}}, [][]string{{"小档行"}}, ant.TableSize(ant.Small))
			ant.Table([]ant.TableColumn{{Title: "大档"}}, [][]string{{"大档行"}}, ant.TableSize(ant.Large))
		})
	})
	tt := ui.NewTester(view, 600, 620)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	type metric struct{ x, delta float32 }
	got := map[string]metric{}
	for _, c := range []struct{ header, row string }{
		{"默认", "默认行"}, {"中档", "中档行"}, {"小档", "小档行"}, {"大档", "大档行"},
	} {
		h, ok := tt.Find(c.header)
		if !ok {
			t.Fatalf("未找到表头 %q", c.header)
		}
		r, ok := tt.Find(c.row)
		if !ok {
			t.Fatalf("未找到数据行 %q", c.row)
		}
		got[c.header] = metric{x: h.X - 1, delta: r.Y - h.Y}
	}
	base := got["默认"]
	wantX := map[string]float32{"默认": 16, "中档": 8, "小档": 8, "大档": 16}
	wantDelta := map[string]float32{"默认": 0, "中档": -8, "小档": -16, "大档": 0}
	for k, m := range got {
		if dataAbs32(m.x-wantX[k]) > 0.51 {
			t.Errorf("%s 横向内边距 = %.1f，期望 %.1f（antd cellPaddingInline）", k, m.x, wantX[k])
		}
		if d := m.delta - base.delta; dataAbs32(d-wantDelta[k]) > 1.6 {
			t.Errorf("%s 纵向内边距较默认变化 %.1f，期望 %.1f（antd cellPaddingBlock）", k, d, wantDelta[k])
		}
	}
}

// TestTableRowHoverMatchesHeaderFill: antd 6.7.2 rowHoverBg is
// colorFillAlterSolid, the same fill as the table header (FillAlter).
func TestTableRowHoverMatchesHeaderFill(t *testing.T) {
	view := dataFillView(func() {
		ant.Table(
			[]ant.TableColumn{{Title: "部门"}, {Title: "人数", Width: 100}},
			[][]string{{"平台研发", "32"}, {"产品设计", "12"}})
	})
	tt := ui.NewTester(view, 800, 340)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	hdr, ok := tt.Find("部门")
	if !ok {
		t.Fatal("未找到表头 部门")
	}
	row, ok := tt.Find("平台研发")
	if !ok {
		t.Fatal("未找到数据行 平台研发")
	}
	const x = 500 // inside the wide first column, clear of text and separators
	y := int(row.Center().Y)
	before := tt.Image().RGBAAt(x, y)
	headerBg := tt.Image().RGBAAt(x, int(hdr.Center().Y))
	if before == headerBg {
		t.Fatalf("行 hover 前底色已等于表头底色；无法测到变化")
	}
	if err := tt.Hover("平台研发"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	// 行 hover 底色按 antd td 的 background-color 200ms 过渡，等停稳后再比终态。
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	after := tt.Image().RGBAAt(x, y)
	if after != headerBg {
		t.Errorf("行 hover 底色 = %v，期望与表头相同（antd rowHoverBg=colorFillAlterSolid / FillAlter）", after)
	}
}

// TestTableSelectedRowHover: antd rowSelectedHoverBg is
// controlItemBgActiveHover, deeper than the selected-row base color. The
// selected-row fill must also win over the sorted-column background.
func TestTableSelectedRowHover(t *testing.T) {
	chosen := ui.NewSet(0)
	view := dataFillView(func() {
		ant.Table(
			[]ant.TableColumn{{Title: "姓名", Sortable: true}, {Title: "部门"}},
			[][]string{{"张三", "研发部"}, {"李四", "产品部"}},
			ant.TableSelection(chosen))
	})
	tt := ui.NewTester(view, 800, 340)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	// 启用按「姓名」排序，让已排序列的数据格也有底色；选中行的底色必须压过
	// bodySortBg（antd selection 规则优先级更高）。点击后仍选中 row 0（张三）。
	if err := tt.Click("姓名"); err != nil {
		t.Fatalf("点击表头失败: %v", err)
	}
	tt.Frame()

	row, ok := tt.Find("张三")
	if !ok {
		t.Fatal("未找到已选中行 张三")
	}
	other, ok := tt.Find("李四")
	if !ok {
		t.Fatal("未找到未选中行 李四")
	}
	const x = 200 // inside the sorted first column (姓名), not the 部门 column
	y := int(row.Center().Y)
	before := tt.Image().RGBAAt(x, y)
	otherBg := tt.Image().RGBAAt(x, int(other.Center().Y))
	if before == otherBg {
		t.Fatalf("第 1 行选中底色与未选中行相同（选中底色未压过排序列底色）")
	}
	if err := tt.Hover("张三"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	after := tt.Image().RGBAAt(x, y)
	if after == before {
		t.Errorf("选中行 hover 后底色未变（仍为 %v）；antd 用 rowSelectedHoverBg=controlItemBgActiveHover", after)
	}
}

// TestTableSummaryBackground: antd Table.Summary uses tableBg (the container
// color), not the header's FillAlter; its row has a bottom border.
func TestTableSummaryBackground(t *testing.T) {
	view := dataFillView(func() {
		ant.Table(
			[]ant.TableColumn{{Title: "项目"}, {Title: "金额", Width: 100}},
			[][]string{{"服务器", "12800"}, {"带宽", "3600"}},
			ant.TableSummary(func() { ui.Text("合计") }))
	})
	tt := ui.NewTester(view, 800, 380)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	sum, ok := tt.Find("合计")
	if !ok {
		t.Fatal("未找到汇总行 合计")
	}
	row, ok := tt.Find("服务器")
	if !ok {
		t.Fatal("未找到数据行 服务器")
	}
	const x = 500
	bg := tt.Image().RGBAAt(x, int(sum.Center().Y))
	rowBg := tt.Image().RGBAAt(x, int(row.Center().Y))
	if bg != rowBg {
		t.Errorf("汇总行底色 = %v，期望与容器底色相同（%v）；antd summary 用 token.tableBg", bg, rowBg)
	}
}

// TestTableHeaderBorderMatchesRowSeparator: antd 6.7.2 tableBorderColor is
// colorBorderSecondary for both the header's bottom border and body row
// separators. Check the light theme, where both helper colors are equal.
func TestTableHeaderBorderMatchesRowSeparator(t *testing.T) {
	view := dataFillView(func() {
		ant.Table(
			[]ant.TableColumn{{Title: "部门"}, {Title: "人数", Width: 100}},
			[][]string{{"平台研发", "32"}, {"产品设计", "12"}})
	})
	tt := ui.NewTester(view, 800, 340)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	hdr, ok := tt.Find("部门")
	if !ok {
		t.Fatal("未找到表头 部门")
	}
	r1, ok := tt.Find("平台研发")
	if !ok {
		t.Fatal("未找到第 1 行")
	}
	r2, ok := tt.Find("产品设计")
	if !ok {
		t.Fatal("未找到第 2 行")
	}
	img := tt.Image()
	darkest := func(y0, y1 int) color.RGBA {
		best := color.RGBA{R: 255, G: 255, B: 255, A: 255}
		sum := 3 * 255
		for y := y0; y < y1; y++ {
			c := img.RGBAAt(500, y)
			if v := int(c.R) + int(c.G) + int(c.B); v < sum {
				sum, best = v, c
			}
		}
		return best
	}
	headerLine := darkest(int(hdr.Center().Y)+2, int(r1.Center().Y)-2)
	rowLine := darkest(int(r1.Center().Y)+2, int(r2.Center().Y)-2)
	if headerLine != rowLine {
		t.Errorf("表头底线 = %v，数据行分隔线 = %v；antd 两者均为 colorBorderSecondary", headerLine, rowLine)
	}
}

// TestTableSortableHeaderA11y: a sortable header is a column header to
// assistive tech and exposes aria-sort (ascending/descending) that follows
// clicks, like antd's useSorter onHeaderCell. AccessStates values are not
// exported by ui, so the test asserts the role and that the state changes.
func TestTableSortableHeaderA11y(t *testing.T) {
	view := dataFillView(func() {
		ant.Table(
			[]ant.TableColumn{{Title: "部门", Sortable: true}, {Title: "人数", Width: 100}},
			[][]string{{"平台研发", "32"}, {"产品设计", "12"}})
	})
	tt := ui.NewTester(view, 760, 320)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	find := func() (role, states int, ok bool) {
		for _, n := range tt.Access().Nodes {
			if n.Label == "部门" {
				return int(n.Role), int(n.States), true
			}
		}
		return 0, 0, false
	}
	role, states, ok := find()
	if !ok {
		t.Fatal("无障碍树中未找到 部门 表头")
	}
	if role != int(ui.RoleColumnHeader) {
		t.Fatalf("可排序表头 role = %d，期望 RoleColumnHeader(%d)", role, int(ui.RoleColumnHeader))
	}
	if err := tt.Click("部门"); err != nil {
		t.Fatalf("点击表头失败: %v", err)
	}
	tt.Frame()
	role2, states2, ok := find()
	if !ok {
		t.Fatal("排序后无障碍树中未找到 部门 表头")
	}
	if role2 != int(ui.RoleColumnHeader) {
		t.Fatalf("排序后可排序表头 role = %d，期望 RoleColumnHeader", role2)
	}
	if states2 == states {
		t.Errorf("排序后无障碍 states 未变（%d）；期望 aria-sort=ascending 被设置", states2)
	}
}

// TestPaginationDisabledSemantics: buttons in a disabled Pagination must
// report disabled to assistive tech (antd renders disabled controls); the
// library used to only skip OnClick. AccessStates is not exported, so compare
// the same page button in the enabled and disabled paginations.
func TestPaginationDisabledSemantics(t *testing.T) {
	stateOf := func(disabled bool) (role, states int) {
		view := func() {
			ant.Apply(ant.Light())
			page := ui.NewSignal(1)
			if disabled {
				ant.Pagination(page, 8, ant.PaginationDisabled())
			} else {
				ant.Pagination(page, 8)
			}
		}
		tt := ui.NewTester(view, 600, 120)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		for _, n := range tt.Access().Nodes {
			if n.Label == "2" {
				return int(n.Role), int(n.States)
			}
		}
		t.Fatalf("无障碍树中未找到页码 2（disabled=%v）", disabled)
		return 0, 0
	}
	r1, s1 := stateOf(false)
	r2, s2 := stateOf(true)
	if r1 != r2 {
		t.Errorf("启用 / 禁用分页页码 role 不一致: %d vs %d", r1, r2)
	}
	if s1 == s2 {
		t.Errorf("禁用分页页码 states 与启用时相同（%d）；期望带 disabled 状态", s2)
	}
}

// TestUploadNameOnlyInitialFiles: seeded files that carry only Name (the
// antd defaultFileList shape, Path == "") must all render, use a unique key,
// and remove the clicked item by Name rather than dropping the first row.
func TestUploadNameOnlyInitialFiles(t *testing.T) {
	for _, picture := range []bool{false, true} {
		name := "list"
		if picture {
			name = "picture"
		}
		t.Run(name, func(t *testing.T) {
			files := ui.NewSignalFunc([]ant.UploadFile{{Name: "报告.pdf"}, {Name: "封面.png"}}, slices.Equal)
			view := func() {
				ant.Apply(ant.Light())
				if picture {
					ant.Upload(files, ant.UploadPictureCard())
				} else {
					ant.Upload(files)
				}
			}
			tt := ui.NewTester(view, 800, 420)
			tt.SetLocale("zh-Hans")
			tt.Frame()

			for _, want := range []string{"报告.pdf", "封面.png"} {
				if !tt.HasExactText(want) {
					t.Errorf("预置文件 %q 未渲染（空 Path 的键冲突）", want)
				}
			}
			if err := tt.Hover("封面.png"); err != nil {
				t.Fatalf("悬停第二个文件失败: %v", err)
			}
			if err := tt.Click("移除 封面.png"); err != nil {
				t.Fatalf("点击移除 封面.png 失败: %v", err)
			}
			tt.Frame()
			if !tt.HasExactText("报告.pdf") {
				t.Error("移除 封面.png 后，另一项 报告.pdf 应保留")
			}
			if tt.HasExactText("封面.png") {
				t.Error("移除 封面.png 后该项仍在")
			}
			fs := files.Peek()
			if len(fs) != 1 || fs[0].Name != "报告.pdf" {
				t.Errorf("移除后文件列表 = %+v，期望仅剩 报告.pdf（按 Name 删除正确项）", fs)
			}
		})
	}
}

// TestTableSortThirdClickCancels: antd 的排序循环是 升序 → 降序 → 取消；
// 第三次点击恢复原始行序，TableOnSort 不应把取消误报成升序，而由新增的
// TableOnSortClear 报告。aria-sort 状态也回到初始值。
func TestTableSortThirdClickCancels(t *testing.T) {
	var events []string
	cols := []ant.TableColumn{{Title: "编号", Sortable: true}, {Title: "字母"}}
	rows := [][]string{{"3", "c"}, {"1", "a"}, {"2", "b"}}
	view := dataFillView(func() {
		ant.Table(cols, rows,
			ant.TableOnSort(func(col string, descending bool) {
				events = append(events, fmt.Sprintf("sort:%s:%v", col, descending))
			}),
			ant.TableOnSortClear(func(col string) {
				events = append(events, "clear:"+col)
			}),
		)
	})
	tt := ui.NewTester(view, 600, 240)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	order := func() string {
		ya, _ := tt.Find("a")
		yb, _ := tt.Find("b")
		yc, _ := tt.Find("c")
		switch {
		case ya.Y < yb.Y && yb.Y < yc.Y:
			return "abc"
		case yc.Y < ya.Y && ya.Y < yb.Y:
			return "cab" // 原始顺序 3,1,2
		case yc.Y < yb.Y && yb.Y < ya.Y:
			return "cba"
		}
		return "?"
	}
	headerStates := func() int {
		for _, n := range tt.Access().Nodes {
			if n.Label == "编号" {
				return int(n.States)
			}
		}
		t.Fatal("无障碍树中未找到 编号 表头")
		return 0
	}
	if got := order(); got != "cab" {
		t.Fatalf("初始行序 = %s，期望 cab", got)
	}
	initialStates := headerStates()
	for i, want := range []string{"abc", "cba", "cab"} {
		if err := tt.Click("编号"); err != nil {
			t.Fatalf("第 %d 次点击表头失败: %v", i+1, err)
		}
		tt.Frame()
		if got := order(); got != want {
			t.Errorf("第 %d 次点击后行序 = %s，期望 %s（升→降→取消）", i+1, got, want)
		}
		gotState := headerStates()
		if i == 2 {
			if gotState != initialStates {
				t.Errorf("取消排序后 aria-sort states = %d，期望回到初始 %d", gotState, initialStates)
			}
		} else if gotState == initialStates {
			t.Errorf("第 %d 次点击后 aria-sort states 未变化（%d）", i+1, gotState)
		}
	}
	wantEvents := []string{"sort:编号:false", "sort:编号:true", "clear:编号"}
	if !slices.Equal(events, wantEvents) {
		t.Errorf("回调序列 = %v，期望 %v（取消不应触发 TableOnSort）", events, wantEvents)
	}
}

// TestTableExpandable: TableExpandable 的树形数据初始全部收起，点展开行箭头
// 显示直接子行；再次点击收起；受控 expandSet 可预置 / 程序切换展开态。
func TestTableExpandable(t *testing.T) {
	dl := ant.DefaultLocale()
	children := func(row int) []int {
		switch row {
		case 0:
			return []int{1, 2}
		case 3:
			return []int{4}
		}
		return nil
	}
	cols := []ant.TableColumn{{Title: "名称"}, {Title: "大小", Width: 90}}
	rows := [][]string{
		{"src", ""}, {"main.go", "4.2 KB"}, {"ant.go", "1.8 KB"},
		{"docs", ""}, {"README.md", "2.1 KB"},
	}
	view := dataFillView(func() {
		ant.Table(cols, rows, ant.TableExpandable(children, nil))
	})
	tt := ui.NewTester(view, 600, 380)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	for _, hidden := range []string{"main.go", "ant.go", "README.md"} {
		if tt.HasExactText(hidden) {
			t.Errorf("初始收起时不应显示子行 %q", hidden)
		}
	}
	for _, shown := range []string{"src", "docs"} {
		if !tt.HasExactText(shown) {
			t.Errorf("初始应显示根行 %q", shown)
		}
	}
	if err := tt.Click(dl.TableExpand); err != nil {
		t.Fatalf("点击展开行失败: %v", err)
	}
	tt.Frame()
	for _, shown := range []string{"main.go", "ant.go"} {
		if !tt.HasExactText(shown) {
			t.Errorf("展开 src 后应显示子行 %q", shown)
		}
	}
	if tt.HasExactText("README.md") {
		t.Error("只展开 src 时不应显示 docs 的子行 README.md")
	}
	if err := tt.Click(dl.TableCollapse); err != nil {
		t.Fatalf("点击收起行失败: %v", err)
	}
	tt.Frame()
	if tt.HasExactText("main.go") || tt.HasExactText("ant.go") {
		t.Error("收起 src 后子行应隐藏")
	}

	expanded := ui.NewSet(3)
	view2 := dataFillView(func() {
		ant.Table(cols, rows, ant.TableExpandable(children, expanded))
	})
	tt2 := ui.NewTester(view2, 600, 380)
	tt2.SetLocale("zh-Hans")
	tt2.Frame()
	if !tt2.HasExactText("README.md") {
		t.Error("受控 expandSet 预置 3 时应显示 README.md")
	}
	if tt2.HasExactText("main.go") {
		t.Error("受控 expandSet 没有 0 时不应显示 main.go")
	}
	expanded.Toggle(3)
	tt2.Frame()
	if tt2.HasExactText("README.md") {
		t.Error("程序 Toggle(3) 收起后 README.md 应隐藏")
	}
}

// TestTableExpandableWithPagination：树形表格与 TablePageSize 组合对齐
// antd 的 pageData 语义：按顶层行分页，每页包含该页顶层行的全部可见后代。
// 8 条原始行只有 3 个顶层行（src/docs/assets），pageSize=2 应只有 2 页；
// 第1页包含 src 的孙级 util.go 与 docs 子行，assets 及 logo.svg 在第2页；
// 收起 src 只隐藏其后代、不改变页数，越界页码钳到末页且不写回信号。
func TestTableExpandableWithPagination(t *testing.T) {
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
		}
		return nil
	}
	rows := [][]string{
		{"src", ""}, {"main.go", "4.2 KB"}, {"ant.go", "1.8 KB"}, {"util.go", "1.0 KB"},
		{"docs", ""}, {"README.md", "2.1 KB"}, {"assets", ""}, {"logo.svg", "0.8 KB"},
	}
	cols := []ant.TableColumn{{Title: "名称"}, {Title: "大小", Width: 90}}
	page := ui.NewSignal(1)
	expanded := ui.NewSet(0, 1, 4, 6)
	tt := ui.NewTester(dataFillView(func() {
		ant.Table(cols, rows,
			ant.TableExpandable(children, expanded),
			ant.TablePageSize(2),
			ant.TableCurrent(page))
	}), 700, 460)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	present := func(names []string, want bool) {
		t.Helper()
		for _, name := range names {
			if got := tt.HasExactText(name); got != want {
				t.Errorf("第%d页 %q visible=%v，want %v", page.Peek(), name, got, want)
			}
		}
	}
	present([]string{"src", "main.go", "util.go", "ant.go", "docs", "README.md"}, true)
	present([]string{"assets", "logo.svg"}, false)
	if _, ok := tt.Find("2"); !ok {
		t.Error("3 个顶层行、每页 2 条应显示第 2 页页码（不应按 8 条原始行算成 4 页）")
	}
	if _, ok := tt.Find("3"); ok {
		t.Error("树形分页按顶层行计只应有 2 页，却出现页码 3")
	}

	page.Set(2)
	tt.Frame()
	present([]string{"assets", "logo.svg"}, true)
	present([]string{"src", "main.go", "util.go", "ant.go", "docs", "README.md"}, false)

	// 回到第1页并收起 src：其子/孙行隐藏，但页数和第2页归属不变。
	page.Set(1)
	tt.Frame()
	expanded.Toggle(0)
	tt.Frame()
	present([]string{"src", "docs", "README.md"}, true)
	present([]string{"main.go", "util.go", "ant.go"}, false)
	if _, ok := tt.Find("2"); !ok {
		t.Error("收起 src 后仍应有 2 页（展开态不改变顶层行数与页数）")
	}

	// 页码越界按末页显示；调用方信号保留原值，不写回。
	page.Set(99)
	tt.Frame()
	present([]string{"assets", "logo.svg"}, true)
	present([]string{"src", "docs", "README.md"}, false)
	if got := page.Peek(); got != 99 {
		t.Errorf("越界页码被写回为 %d，want 99（控件只按有效页渲染）", got)
	}
}

// TestTableEmptyPlaceholder: Table 空态使用 ant.Empty 的插画 + 描述，而不是
// 一行灰字；TableEmpty 的自定义文案仍是描述。
func TestTableEmptyPlaceholder(t *testing.T) {
	view := dataFillView(func() {
		ant.Table([]ant.TableColumn{{Title: "名称"}}, nil, ant.TableEmpty("没有匹配的记录"))
	})
	tt := ui.NewTester(view, 600, 320)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.HasExactText("没有匹配的记录") {
		t.Fatal("空态自定义描述未渲染")
	}
	hdr, ok := tt.Find("名称")
	if !ok {
		t.Fatal("未找到表头 名称")
	}
	desc, ok := tt.Find("没有匹配的记录")
	if !ok {
		t.Fatal("未找到空态描述")
	}
	if desc.Y-hdr.Y < 90 {
		t.Errorf("空态描述距表头仅 %.1fpx；期望 Empty 插画（64px）+ 内边距使描述在下方", desc.Y-hdr.Y)
	}
}

// TestTableSelectAllHitSlop: 多选表头全选按钮可见框仍是 32×16，但上下各
// 8px 的 HitSlop 让物理命中区达到 32×32（与行内选择格同大），且不撑高
// 表头（表头行高与其他表格一致）。
func TestTableSelectAllHitSlop(t *testing.T) {
	sel := ui.NewSet[int]()
	view := dataFillView(func() {
		ant.Table([]ant.TableColumn{{Title: "名称"}}, [][]string{{"甲"}, {"乙"}},
			ant.TableSelection(sel))
	})
	tt := ui.NewTester(view, 600, 260)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	label := ant.DefaultLocale().SelectAll
	var box ui.Rect
	found := false
	for _, n := range tt.Access().Nodes {
		if n.Label == label {
			box = ui.Rect{
				X: float32(n.Bounds.X), Y: float32(n.Bounds.Y),
				W: float32(n.Bounds.W), H: float32(n.Bounds.H),
			}
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("无障碍树中未找到全选按钮 %q", label)
	}
	if box.H > 20 {
		t.Errorf("全选按钮可见高度 = %.1f，期望 16（用 HitSlop 扩命中区，不撑高表头）", box.H)
	}
	center := box.Center()
	// 距可见框中心 14px：已在 16px 可见框之外、32px 物理命中区之内。
	tt.ClickAt(ui.Point{X: center.X, Y: center.Y - 14})
	tt.Frame()
	if sel.Len() != 2 {
		t.Errorf("点击全选框上方扩区后选中 %d 行，期望 2（HitSlop 未生效）", sel.Len())
	}
	tt.ClickAt(ui.Point{X: center.X, Y: center.Y + 14})
	tt.Frame()
	if sel.Len() != 0 {
		t.Errorf("再次点击全选框下方扩区后选中 %d 行，期望 0", sel.Len())
	}
}

// TestPaginationEllipsisHoverAndJump: 页码窗省略号悬停显示双箭头、点击按
// antd jump-prev/next 跳 5 页；当前页向读屏报告 selected。
func TestPaginationEllipsisHoverAndJump(t *testing.T) {
	page := ui.NewSignal(1)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Pagination(page, 42)
	}, 800, 120)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	dl := ant.DefaultLocale()
	stateOf := func(label string) int {
		for _, n := range tt.Access().Nodes {
			if n.Label == label {
				return int(n.States)
			}
		}
		t.Fatalf("无障碍树中未找到 %q", label)
		return 0
	}
	if stateOf("1") == stateOf("2") {
		t.Error("当前页 1 与普通页 2 的读屏 states 相同；期望当前页带 selected")
	}
	if !tt.HasText("•••") {
		t.Fatal("初始应显示省略号")
	}
	ellipsis := func(label string, last bool) (ui.Point, bool) {
		var found []ui.Point
		for _, n := range tt.Access().Nodes {
			if n.Label == label {
				found = append(found, ui.Point{
					X: float32(n.Bounds.X + n.Bounds.W/2),
					Y: float32(n.Bounds.Y + n.Bounds.H/2),
				})
			}
		}
		if len(found) == 0 {
			return ui.Point{}, false
		}
		if last {
			return found[len(found)-1], true
		}
		return found[0], true
	}
	pt, ok := ellipsis(dl.PaginationNext, false)
	if !ok {
		t.Fatal("未找到下一页省略号（label 与下一页箭头共用读屏名）")
	}
	tt.MoveTo(pt)
	tt.Frame()
	// antd 的 jump 省略号与双箭头是常驻两层、200ms opacity 交叉过渡；文字
	// 节点 hover 后仍在树中（只透明度为 0），所以这里改看双箭头的 accent
	// 像素是否出现，而不是要求 ••• 文本从 DOM 消失。
	tt.Advance(200 * time.Millisecond)
	img := tt.Image()
	accent := 0
	for y := int(pt.Y - 16); y < int(pt.Y+16); y++ {
		for x := int(pt.X - 16); x < int(pt.X+16); x++ {
			p := img.RGBAAt(x, y)
			if int(p.B) > int(p.R)+30 {
				accent++
			}
		}
	}
	if accent < 20 {
		t.Errorf("悬停省略号 200ms 后双箭头 accent 像素=%d，期望显示主色双箭头", accent)
	}
	tt.ClickAt(pt)
	tt.Frame()
	if page.Peek() != 6 {
		t.Fatalf("点击后向省略号后页码 = %d，期望 6（1 + 5 页）", page.Peek())
	}
	if !tt.HasExactText("7") {
		t.Error("跳到第 6 页后窗口应包含 7")
	}
	page.Set(30)
	tt.Frame()
	pt, ok = ellipsis(dl.PaginationPrev, true)
	if !ok {
		t.Fatal("30 页时未找到上一页省略号（label 与上一页箭头共用读屏名）")
	}
	tt.ClickAt(pt)
	tt.Frame()
	if page.Peek() != 25 {
		t.Errorf("点击前向省略号后页码 = %d，期望 25（30 - 5 页）", page.Peek())
	}
}

// TestCarouselDotsAndProgress: 非当前指示点 16×3、当前 24×3；自动播放时当前
// 点宽度从 16 进度到 24；指示点覆盖在页面底部，不再另占一行行高。
func TestCarouselDotsAndProgress(t *testing.T) {
	pageOf := func(title string) func() {
		return func() { ant.Title(title, ant.H3) }
	}
	dotW := func(tt *ui.Tester, label string) float32 {
		for _, n := range tt.Access().Nodes {
			if n.Label == label {
				return float32(n.Bounds.W)
			}
		}
		t.Fatalf("无障碍树中未找到指示点 %q", label)
		return 0
	}
	view := func() {
		ant.Apply(ant.Light())
		ant.Carousel([]func(){pageOf("第一页"), pageOf("第二页"), pageOf("第三页")})
	}
	tt := ui.NewTester(view, 600, 300)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if w := dotW(tt, "第 1 页"); dataAbs32(w-24) > 1.5 {
		t.Errorf("当前指示点宽度 = %.1f，期望 24（antd active dot 24px）", w)
	}
	if w := dotW(tt, "第 2 页"); dataAbs32(w-16) > 1.5 {
		t.Errorf("非当前指示点宽度 = %.1f，期望 16", w)
	}

	autoplayView := func() {
		ant.Apply(ant.Light())
		ant.Carousel([]func(){pageOf("甲"), pageOf("乙")}, ant.CarouselAutoplay(2*time.Second))
	}
	at := ui.NewTester(autoplayView, 600, 300)
	at.SetLocale("zh-Hans")
	at.Frame()
	w0 := dotW(at, "第 1 页")
	if w0 > 18 {
		t.Errorf("自动播放初始当前点宽度 = %.1f，期望从 16 开始", w0)
	}
	at.Advance(500 * time.Millisecond)
	at.Frame()
	w1 := dotW(at, "第 1 页")
	if w1 <= w0+0.5 {
		t.Errorf("自动播放 500ms 后当前点宽度 %.1f 未大于初始 %.1f（无进度）", w1, w0)
	}
	at.Advance(1700 * time.Millisecond)
	at.Frame()
	if !at.HasText("乙") {
		t.Error("2.2s 后应自动播放到第二页")
	}

	below := func(dots bool) float32 {
		card := func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				ant.Carousel([]func(){pageOf("一"), pageOf("二")}, ant.CarouselHeight(16), ant.CarouselDots(dots))
				ant.Title("下方内容", ant.H3)
			})
		}
		t2 := ui.NewTester(card, 600, 300)
		t2.SetLocale("zh-Hans")
		t2.Frame()
		r, ok := t2.Find("下方内容")
		if !ok {
			t.Fatal("未找到 下方内容")
		}
		return r.Y
	}
	if yOn, yOff := below(true), below(false); dataAbs32(yOn-yOff) > 0.51 {
		t.Errorf("显示指示点后下方内容 Y = %.1f，无指示点 Y = %.1f；指示点仍占据行高", yOn, yOff)
	}
}

// TestUploadStatusRendering: UploadFile.Status 的 uploading（进度条/百分比）
// 与 error（自定义或默认错误文案）在列表与图片卡片都可见。
func TestUploadStatusRendering(t *testing.T) {
	for _, picture := range []bool{false, true} {
		name := "list"
		if picture {
			name = "picture"
		}
		t.Run(name, func(t *testing.T) {
			files := ui.NewSignalFunc([]ant.UploadFile{
				{Name: "完成.pdf", Path: "/tmp/done.pdf"},
				{Name: "上传中.zip", Path: "/tmp/up.zip", Status: ant.UploadUploading, Percent: 45},
				{Name: "失败.zip", Path: "/tmp/bad.zip", Status: ant.UploadError, Error: "网络中断"},
				{Name: "默认错误.zip", Path: "/tmp/bad2.zip", Status: ant.UploadError},
			}, slices.Equal)
			view := func() {
				ant.Apply(ant.Light())
				if picture {
					ant.Upload(files, ant.UploadPictureCard())
				} else {
					ant.Upload(files)
				}
			}
			tt := ui.NewTester(view, 900, 460)
			tt.SetLocale("zh-Hans")
			tt.Frame()
			for _, want := range []string{"45%", "网络中断", ant.DefaultLocale().UploadError} {
				if !tt.HasText(want) {
					t.Errorf("状态 %q 未显示", want)
				}
			}
			if !tt.HasExactText("完成.pdf") {
				t.Error("完成文件 完成.pdf 未显示")
			}
		})
	}
}

// TestUploadDisabledAndReject: UploadDisabled 阻断点击选文件且不生成移除
// 按钮；UploadOnReject 收到被扩展名过滤掉的路径，合法文件仍进入列表。
func TestUploadDisabledAndReject(t *testing.T) {
	dl := ant.DefaultLocale()
	picks := 0
	files := ui.NewSignalFunc([]ant.UploadFile{{Name: "a.png", Path: "/tmp/a.png"}}, slices.Equal)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Upload(files,
			ant.UploadDisabled(),
			ant.UploadOpenDialog(func() []string { picks++; return []string{"/tmp/b.png"} }),
		)
	}, 800, 420)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if r, ok := tt.Find(dl.UploadHint); ok {
		tt.ClickAt(r.Center())
		tt.Frame()
	} else {
		t.Fatal("未找到上传拖放区提示")
	}
	if picks != 0 {
		t.Errorf("禁用时仍触发了文件选择 %d 次", picks)
	}
	if fs := files.Peek(); len(fs) != 1 || fs[0].Name != "a.png" {
		t.Errorf("禁用时文件列表被改动: %+v", fs)
	}
	for _, n := range tt.Access().Nodes {
		if n.Label == "移除 a.png" {
			t.Error("禁用时不应生成移除按钮")
		}
	}

	var rejected []ant.UploadFile
	files2 := ui.NewSignalFunc([]ant.UploadFile{}, slices.Equal)
	tt2 := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Upload(files2,
			ant.UploadExtensions([]string{"PNG", ".jpg"}),
			ant.UploadOnReject(func(fs []ant.UploadFile) { rejected = append(rejected, fs...) }),
			ant.UploadOpenDialog(func() []string { return []string{"/tmp/a.png", "/tmp/b.txt", "/tmp/c.JPG"} }),
		)
	}, 800, 420)
	tt2.SetLocale("zh-Hans")
	tt2.Frame()
	if err := tt2.Click(dl.UploadHint); err != nil {
		t.Fatalf("点击上传拖放区失败: %v", err)
	}
	tt2.Frame()
	fs := files2.Peek()
	var gotNames []string
	for _, f := range fs {
		gotNames = append(gotNames, f.Name)
	}
	if !slices.Equal(gotNames, []string{"a.png", "c.JPG"}) {
		t.Errorf("扩展名过滤后文件 = %v，期望 [a.png c.JPG]", gotNames)
	}
	if len(rejected) != 1 || rejected[0].Name != "b.txt" {
		t.Errorf("UploadOnReject 收到 %+v，期望仅 b.txt", rejected)
	}
}

// TestUploadPictureCardHoverDoesNotShiftName: 图片卡片悬停显示「移除」时
// 第三行预留固定高度，文件名位置不再跳动（P2 布局抖动）。
func TestUploadPictureCardHoverDoesNotShiftName(t *testing.T) {
	files := ui.NewSignalFunc([]ant.UploadFile{{Name: "封面.png"}, {Name: "封底.png"}}, slices.Equal)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Upload(files, ant.UploadPictureCard())
	}, 800, 420)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	before, ok := tt.Find("封面.png")
	if !ok {
		t.Fatal("未找到 封面.png")
	}
	if err := tt.Hover("封面.png"); err != nil {
		t.Fatalf("悬停图片卡片失败: %v", err)
	}
	tt.Frame()
	after, ok := tt.Find("封面.png")
	if !ok {
		t.Fatal("悬停后未找到 封面.png")
	}
	if dataAbs32(before.Y-after.Y) > 0.51 || dataAbs32(before.H-after.H) > 0.51 {
		t.Errorf("悬停后文件名位置/高度变化: before %.1f/%.1f, after %.1f/%.1f", before.Y, before.H, after.Y, after.H)
	}
}

// TestUploadMaxCountDisablesZone: 达到 maxCount 后拖放区对读屏报告 disabled。
func TestUploadMaxCountDisablesZone(t *testing.T) {
	stateOf := func(preload int) int {
		var seed []ant.UploadFile
		for i := 0; i < preload; i++ {
			seed = append(seed, ant.UploadFile{Name: "a.png", Path: fmt.Sprintf("/tmp/a%d.png", i)})
		}
		files := ui.NewSignalFunc(seed, nil)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ant.Upload(files, ant.UploadMaxCount(1))
		}, 800, 320)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		for _, n := range tt.Access().Nodes {
			if n.Label == ant.DefaultLocale().UploadHint {
				return int(n.States)
			}
		}
		t.Fatalf("未找到上传拖放区（preload=%d）", preload)
		return 0
	}
	s0, s1 := stateOf(0), stateOf(1)
	if s0 == s1 {
		t.Error("达到 maxCount 后拖放区 states 与未满时相同；期望带 disabled")
	}
}

// TestQRCodeStatusOverlay: loading / expired / scanned 覆盖层；expired /
// scanned 传 QRCodeOnRefresh 时显示「点击刷新」并触发回调；无回调时不显示。
func TestQRCodeStatusOverlay(t *testing.T) {
	dl := ant.DefaultLocale()
	refresh := 0
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.QRCode("https://example.com/a", ant.QRCodeStatus(ant.QRCodeExpired), ant.QRCodeOnRefresh(func() { refresh++ }))
	}, 360, 300)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.HasText(dl.QRCodeExpired) {
		t.Error("expired 状态未显示二维码过期文案")
	}
	if !tt.HasText(dl.QRCodeRefresh) {
		t.Error("expired + OnRefresh 未显示点击刷新")
	}
	if err := tt.Click(dl.QRCodeRefresh); err != nil {
		t.Fatalf("点击刷新失败: %v", err)
	}
	tt.Frame()
	if refresh != 1 {
		t.Errorf("QRCodeOnRefresh 触发 %d 次，期望 1", refresh)
	}

	ttScanned := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.QRCode("https://example.com/b", ant.QRCodeStatus(ant.QRCodeScanned))
	}, 360, 300)
	ttScanned.SetLocale("zh-Hans")
	ttScanned.Frame()
	if !ttScanned.HasText(dl.QRCodeScanned) {
		t.Error("scanned 状态未显示已扫描文案")
	}
	if ttScanned.HasText(dl.QRCodeExpired) || ttScanned.HasText(dl.QRCodeRefresh) {
		t.Error("scanned 无 OnRefresh 时不应显示过期文案或点击刷新")
	}

	ttLoading := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.QRCode("https://example.com/c", ant.QRCodeStatus(ant.QRCodeLoading))
	}, 360, 300)
	ttLoading.SetLocale("zh-Hans")
	ttLoading.Frame()
	if ttLoading.HasText(dl.QRCodeExpired) || ttLoading.HasText(dl.QRCodeScanned) {
		t.Error("loading 状态不应显示过期或已扫描文案")
	}
}

// TestQRCodeCustomColors: QRCodeColor / QRCodeBgColor 真正作用到码图像素
// （默认黑/白不随主题；自定义红码 / 蓝底可被采样到）。
func TestQRCodeCustomColors(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.QRCode("https://example.com/qr",
			ant.QRCodeSizeDIP(96),
			ant.QRCodeColor(s.RGB(210, 40, 40)),
			ant.QRCodeBgColor(s.RGB(30, 50, 190)),
		)
	}, 400, 300)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	img := tt.Image()
	var red, blue int
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			r, g, b, _ := img.RGBAAt(x, y).RGBA()
			r, g, b = r>>8, g>>8, b>>8
			if r > 170 && g < 90 && b < 90 {
				red++
			}
			if b > 150 && r < 90 && g < 100 {
				blue++
			}
		}
	}
	if red < 50 {
		t.Errorf("自定义码色（红）像素数 = %d，期望 > 50（QRCodeColor 未生效）", red)
	}
	if blue < 50 {
		t.Errorf("自定义底色（蓝）像素数 = %d，期望 > 50（QRCodeBgColor 未生效）", blue)
	}
}
