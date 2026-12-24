package ant_test

import (
	"image/color"
	"slices"
	"testing"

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
