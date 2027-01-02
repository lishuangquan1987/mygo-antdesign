package ant_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXTableSorterCursor：antd 6.7.2 table/style/sorter.js:11-13 的
// `.ant-table-wrapper .ant-table-thead th.ant-table-column-has-sorters`
// cursor:pointer 覆盖整个可排序 th（标题、排序箭头与空白），且不区分当前
// 是否已激活该列排序。v1 ant/table.go 的列表头是 ui.ButtonBase（所有列都
// 是），改前 Sortable 与非排序表头 cursor 全 default(0)，但可排序表头点击
// 已能切换排序/触发 TableOnSort。本轮只对 col.Sortable 的表头 cell 设
// CursorPointer，非排序表头保持 default；未改排序逻辑/Comparator/OnSort/
// 表头 Role/焦点、几何、颜色、动画、API/token/golden/v2。
// 边界：v1 无 antd filter 下拉（sorter/filter 仅在 sorter.js 有 pointer，
// TableColumn 无 Filter 字段）、expand、selection-extra 自定义触发；Table
// 多选的表头全选/行首复选框/整行点击仍不在本切片（不改其 cursor）。
func TestUIUXTableSorterCursor(t *testing.T) {
	findText := func(t *testing.T, tt *ui.Tester, text string) ui.Rect {
		t.Helper()
		r, ok := tt.Find(text)
		if !ok {
			t.Fatalf("找不到文字 %q", text)
		}
		if r.W <= 0 || r.H <= 0 {
			t.Fatalf("文字 %q bounds 不可见 =%+v", text, r)
		}
		return r
	}
	checkPoint := func(t *testing.T, tt *ui.Tester, x, y float32, want ui.Cursor, what string) {
		t.Helper()
		tt.Move(x, y)
		tt.Frame()
		if got := tt.Cursor(); got != want {
			t.Fatalf("%s (%.1f,%.1f) cursor = %v，want %v", what, x, y, got, want)
		}
	}
	// checkHeader 验整个可排序 th：Access bounds 五点 + 标题中心 + 标题右侧
	// 8px（排序箭头/空白），反映 antd selector 作用于 th 整块而非仅标题。
	checkHeader := func(t *testing.T, tt *ui.Tester, title string, want ui.Cursor, what string) ui.Rect {
		t.Helper()
		info, ok := tt.Access(title)
		if !ok {
			t.Fatalf("%s 找不到表头 Access %q", what, title)
		}
		if info.Disabled {
			t.Fatalf("%s 表头 %q Disabled=true，want false", what, title)
		}
		b := info.Bounds
		if b.W <= 0 || b.H <= 0 {
			t.Fatalf("%s 表头 %q bounds 不可见 =%+v", what, title, b)
		}
		for _, p := range []ui.Point{
			{X: b.X + b.W/2, Y: b.Y + b.H/2},
			{X: b.X + 1, Y: b.Y + b.H/2},
			{X: b.X + b.W - 1, Y: b.Y + b.H/2},
			{X: b.X + b.W/2, Y: b.Y + 1},
			{X: b.X + b.W/2, Y: b.Y + b.H - 1},
		} {
			checkPoint(t, tt, p.X, p.Y, want, what+" "+title+" th")
		}
		r := findText(t, tt, title)
		checkPoint(t, tt, r.X+r.W/2, r.Y+r.H/2, want, what+" "+title+" 文本")
		checkPoint(t, tt, r.X+r.W+8, r.Y+r.H/2, want, what+" "+title+" 排序箭头区")
		return b
	}

	t.Run("mixed_headers_and_sort_click", func(t *testing.T) {
		type sortEvent struct {
			col  string
			desc bool
		}
		cols := []ant.TableColumn{
			{Title: "编号", Sortable: true},
			{Title: "字母"},
			{Title: "备注", Sortable: true, ID: "note", Width: 150, Align: ui.Center,
				Comparator: func(a, b string) int {
					if a < b {
						return -1
					}
					if a > b {
						return 1
					}
					return 0
				}},
		}
		rows := [][]string{{"3", "c", "丙"}, {"1", "a", "甲"}, {"2", "b", "乙"}}
		var events []sortEvent
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.Table(c, cols, rows, ant.TableOnSort(func(col string, desc bool) {
					events = append(events, sortEvent{col: col, desc: desc})
				})).FillWidth()
			})
		}, 600, 300)
		tt.Frame()
		checkPoint(t, tt, 8, 30, ui.CursorDefault, "Table 左内边距外")
		b0 := checkHeader(t, tt, "编号", ui.CursorPointer, "初始")
		checkHeader(t, tt, "字母", ui.CursorDefault, "初始非排序")
		checkHeader(t, tt, "备注", ui.CursorPointer, "初始")
		r := findText(t, tt, "3")
		checkPoint(t, tt, r.X+r.W/2, r.Y+r.H/2, ui.CursorDefault, "初始数据单元格")
		r = findText(t, tt, "c")
		checkPoint(t, tt, r.X+r.W/2, r.Y+r.H/2, ui.CursorDefault, "初始非排序数据单元格")

		pos := func(label string) int {
			for i, s := range tt.Texts() {
				if s == label {
					return i
				}
			}
			return -1
		}
		// 点击 th 左上内角（不在标题文字上）也能排序；再点标题中心降序。
		tt.ClickAt(b0.X+4, b0.Y+4)
		tt.Frame()
		if len(events) != 1 || events[0].col != "编号" || events[0].desc {
			t.Fatalf("首次点编号 th 左上内角 events=%+v，want [编号 false]", events)
		}
		if pos("1") >= pos("2") || pos("2") >= pos("3") {
			t.Fatalf("编号升序后 texts 顺序不对：pos1=%d pos2=%d pos3=%d", pos("1"), pos("2"), pos("3"))
		}
		r = findText(t, tt, "编号")
		tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
		tt.Frame()
		if len(events) != 2 || events[1].col != "编号" || !events[1].desc {
			t.Fatalf("再点编号标题中心 events=%+v，want 第2条 编号 true", events)
		}
		if pos("3") >= pos("2") || pos("2") >= pos("1") {
			t.Fatalf("编号降序后 texts 顺序不对：pos3=%d pos2=%d pos1=%d", pos("3"), pos("2"), pos("1"))
		}
		checkHeader(t, tt, "编号", ui.CursorPointer, "降序后")
		checkHeader(t, tt, "字母", ui.CursorDefault, "降序后非排序")
		checkHeader(t, tt, "备注", ui.CursorPointer, "降序后")

		// 非排序表头点击：cursor default、不产生 OnSort、不改排序/光标。
		r = findText(t, tt, "字母")
		tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
		tt.Frame()
		if len(events) != 2 {
			t.Fatalf("点非排序字母后 events=%+v，仍应只有2条", events)
		}
		if pos("3") >= pos("2") || pos("2") >= pos("1") {
			t.Fatalf("点非排序字母后排序被改：pos3=%d pos2=%d pos1=%d", pos("3"), pos("2"), pos("1"))
		}
		checkHeader(t, tt, "字母", ui.CursorDefault, "点击非排序后")
		checkHeader(t, tt, "编号", ui.CursorPointer, "点击非排序后")

		// 换排序列（custom ID=note）：所有 Sortable 列仍 pointer，非排序 default。
		r = findText(t, tt, "备注")
		tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
		tt.Frame()
		if len(events) != 3 || events[2].col != "note" || events[2].desc {
			t.Fatalf("点备注 events=%+v，want 第3条 note false", events)
		}
		rb := checkHeader(t, tt, "编号", ui.CursorPointer, "按备注排序后")
		checkHeader(t, tt, "字母", ui.CursorDefault, "按备注排序后")
		checkHeader(t, tt, "备注", ui.CursorPointer, "按备注排序后")
		// 点击 th 右缘（排序箭头/空白区）也能切换排序列。
		tt.ClickAt(rb.X+rb.W-4, rb.Y+rb.H/2)
		tt.Frame()
		if len(events) != 4 || events[3].col != "编号" || events[3].desc {
			t.Fatalf("点编号 th 右缘 events=%+v，want 第4条 编号 false", events)
		}
		checkHeader(t, tt, "编号", ui.CursorPointer, "点右缘排序后")
		checkHeader(t, tt, "字母", ui.CursorDefault, "点右缘排序后非排序")
		checkPoint(t, tt, 8, 30, ui.CursorDefault, "最终 Table 外")
	})

	t.Run("empty_title_sortable", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "", Sortable: true, Width: 120},
			{Title: "字母"},
		}
		rows := [][]string{{"2", "b"}, {"1", "a"}}
		sortCount := 0
		gotCol := "<unset>"
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.Table(c, cols, rows, ant.TableOnSort(func(col string, _ bool) {
					sortCount++
					gotCol = col
				})).FillWidth()
			})
		}, 600, 260)
		tt.Frame()
		info, ok := tt.AccessByRole(ui.RoleButton, "")
		if !ok {
			t.Fatal("找不到空标题 Sortable 表头（RoleButton 空名）")
		}
		b := info.Bounds
		if b.W <= 0 || b.H <= 0 || info.Disabled {
			t.Fatalf("空标题表头 Access=%+v disabled=%v", b, info.Disabled)
		}
		for _, p := range []ui.Point{
			{X: b.X + b.W/2, Y: b.Y + b.H/2},
			{X: b.X + 1, Y: b.Y + b.H/2},
			{X: b.X + b.W - 1, Y: b.Y + b.H/2},
			{X: b.X + b.W/2, Y: b.Y + 1},
			{X: b.X + b.W/2, Y: b.Y + b.H - 1},
		} {
			checkPoint(t, tt, p.X, p.Y, ui.CursorPointer, "空标题 Sortable th")
		}
		checkHeader(t, tt, "字母", ui.CursorDefault, "空标题非排序")
		tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
		tt.Frame()
		if sortCount != 1 || gotCol != "" {
			t.Fatalf("空标题+空ID Sortable 点击后 sortCount=%d col=%q，want 1/空", sortCount, gotCol)
		}
	})

	t.Run("empty_table_header", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "编号", Sortable: true},
			{Title: "字母"},
			{Title: "备注", Sortable: true},
		}
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.Table(c, cols, nil).FillWidth()
			})
		}, 600, 240)
		tt.Frame()
		checkHeader(t, tt, "编号", ui.CursorPointer, "空表")
		checkHeader(t, tt, "字母", ui.CursorDefault, "空表非排序")
		checkHeader(t, tt, "备注", ui.CursorPointer, "空表")
	})

	t.Run("extra_options_matrix", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "列甲", Sortable: true}, {Title: "列乙"}, {Title: "列丙", Sortable: true},
		}
		rows := [][]string{{"3", "c", "丙"}, {"1", "a", "甲"}, {"2", "b", "乙"}}

		t.Run("page_size", func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				ant.Apply(c, ant.Light())
				ui.Column(c).Padding(20).FillWidth().Children(func() {
					ant.Table(c, cols, rows, ant.TablePageSize(2)).FillWidth()
				})
			}, 600, 360)
			tt.Frame()
			checkHeader(t, tt, "列甲", ui.CursorPointer, "TablePageSize")
			checkHeader(t, tt, "列乙", ui.CursorDefault, "TablePageSize 非排序")
			checkHeader(t, tt, "列丙", ui.CursorPointer, "TablePageSize")
		})

		t.Run("render", func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				ant.Apply(c, ant.Light())
				ui.Column(c).Padding(20).FillWidth().Children(func() {
					ant.Table(c, cols, rows, ant.TableRender(func(c *ui.Context, row, col int) ui.Element {
						return ui.Text(c, rows[row][col])
					})).FillWidth()
				})
			}, 600, 300)
			tt.Frame()
			checkHeader(t, tt, "列甲", ui.CursorPointer, "TableRender")
			checkHeader(t, tt, "列乙", ui.CursorDefault, "TableRender 非排序")
			checkHeader(t, tt, "列丙", ui.CursorPointer, "TableRender")
			r := findText(t, tt, "c")
			checkPoint(t, tt, r.X+r.W/2, r.Y+r.H/2, ui.CursorDefault, "TableRender 非排序数据单元格")
			r = findText(t, tt, "3")
			checkPoint(t, tt, r.X+r.W/2, r.Y+r.H/2, ui.CursorDefault, "TableRender 排序数据单元格")
		})

		t.Run("summary", func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				ant.Apply(c, ant.Light())
				ui.Column(c).Padding(20).FillWidth().Children(func() {
					ant.Table(c, cols, rows, ant.TableSummary(func() { ui.Text(c, "合计") })).FillWidth()
				})
			}, 600, 340)
			tt.Frame()
			if !tt.HasText("合计") {
				t.Fatal("TableSummary 未渲染合计")
			}
			checkHeader(t, tt, "列甲", ui.CursorPointer, "TableSummary")
			checkHeader(t, tt, "列乙", ui.CursorDefault, "TableSummary 非排序")
			checkHeader(t, tt, "列丙", ui.CursorPointer, "TableSummary")
		})

		t.Run("empty_text", func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				ant.Apply(c, ant.Light())
				ui.Column(c).Padding(20).FillWidth().Children(func() {
					ant.Table(c, cols, nil, ant.TableEmpty("自定义空态")).FillWidth()
				})
			}, 600, 280)
			tt.Frame()
			if !tt.HasText("自定义空态") {
				t.Fatal("自定义 TableEmpty 未渲染")
			}
			checkHeader(t, tt, "列甲", ui.CursorPointer, "自定义 empty")
			checkHeader(t, tt, "列乙", ui.CursorDefault, "自定义 empty 非排序")
			checkHeader(t, tt, "列丙", ui.CursorPointer, "自定义 empty")
		})

		t.Run("int_selection", func(t *testing.T) {
			var chosen ui.Selection[int]
			tt := ui.NewTester(func(c *ui.Context) {
				ant.Apply(c, ant.Light())
				ui.Column(c).Padding(20).FillWidth().Children(func() {
					ant.Table(c, cols, rows, ant.TableSelection(&chosen)).FillWidth()
				})
			}, 600, 300)
			tt.Frame()
			checkHeader(t, tt, "列甲", ui.CursorPointer, "TableSelection 整型")
			checkHeader(t, tt, "列乙", ui.CursorDefault, "TableSelection 整型非排序")
			checkHeader(t, tt, "列丙", ui.CursorPointer, "TableSelection 整型")
			r := findText(t, tt, "列甲")
			tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
			tt.Frame()
			if chosen.Len() != 0 {
				t.Fatalf("整型 TableSelection 点排序表头后 chosen.Len()=%d，want 0", chosen.Len())
			}
		})
	})

	t.Run("theme_density_matrix", func(t *testing.T) {
		themes := []struct {
			name  string
			apply func(*ui.Context)
		}{
			{"light_standard", func(c *ui.Context) { ant.Apply(c, ant.Light()) }},
			{"light_compact", func(c *ui.Context) { ant.Apply(c, ant.Light(ant.WithDensity(ant.Compact))) }},
			{"dark_standard", func(c *ui.Context) { ant.Apply(c, ant.Dark()) }},
			{"dark_compact", func(c *ui.Context) { ant.Apply(c, ant.Dark(ant.WithDensity(ant.Compact))) }},
		}
		cols := []ant.TableColumn{
			{Title: "列甲", Sortable: true}, {Title: "列乙"}, {Title: "列丙", Sortable: true},
		}
		rows := [][]string{{"2", "b", "乙"}, {"1", "a", "甲"}}
		for _, tc := range themes {
			t.Run(tc.name, func(t *testing.T) {
				tt := ui.NewTester(func(c *ui.Context) {
					tc.apply(c)
					ui.Column(c).Padding(20).FillWidth().Children(func() {
						ant.Table(c, cols, rows).FillWidth()
					})
				}, 600, 300)
				tt.Frame()
				checkHeader(t, tt, "列甲", ui.CursorPointer, tc.name)
				checkHeader(t, tt, "列乙", ui.CursorDefault, tc.name+" 非排序")
				checkHeader(t, tt, "列丙", ui.CursorPointer, tc.name)
				r := findText(t, tt, "列甲")
				tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
				tt.Frame()
				checkHeader(t, tt, "列甲", ui.CursorPointer, tc.name+" 点击后")
				checkHeader(t, tt, "列乙", ui.CursorDefault, tc.name+" 点击后非排序")
			})
		}
	})

	t.Run("size_bordered_matrix", func(t *testing.T) {
		cases := []struct {
			name     string
			size     ant.SizeKind
			bordered bool
		}{
			{"middle", ant.Middle, false},
			{"small", ant.Small, false},
			{"large", ant.Large, false},
			{"bordered", ant.Middle, true},
			{"small_bordered", ant.Small, true},
			{"large_bordered", ant.Large, true},
		}
		cols := []ant.TableColumn{
			{Title: "列甲", Sortable: true}, {Title: "列乙"}, {Title: "列丙", Sortable: true},
		}
		rows := [][]string{{"2", "b", "乙"}, {"1", "a", "甲"}}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				opts := []ant.TableOption{ant.TableSize(tc.size)}
				if tc.bordered {
					opts = append(opts, ant.TableBordered())
				}
				tt := ui.NewTester(func(c *ui.Context) {
					ant.Apply(c, ant.Light())
					ui.Column(c).Padding(20).FillWidth().Children(func() {
						ant.Table(c, cols, rows, opts...).FillWidth()
					})
				}, 600, 300)
				tt.Frame()
				checkHeader(t, tt, "列甲", ui.CursorPointer, tc.name)
				checkHeader(t, tt, "列乙", ui.CursorDefault, tc.name+" 非排序")
				checkHeader(t, tt, "列丙", ui.CursorPointer, tc.name)
			})
		}
	})

	t.Run("table_of_with_selection", func(t *testing.T) {
		type rowData struct{ name string }
		rows := []ant.TableRow[rowData]{
			{Key: "r1", Cells: []string{"2", "b"}, Value: rowData{"乙"}},
			{Key: "r2", Cells: []string{"1", "a"}, Value: rowData{"甲"}},
		}
		cols := []ant.TableColumn{{Title: "编号", Sortable: true}, {Title: "字母"}}
		var chosen ui.Selection[string]
		events := 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.TableOf(c, cols, rows, ant.TableSelectionOf(&chosen),
					ant.TableOnSort(func(string, bool) { events++ })).FillWidth()
			})
		}, 600, 300)
		tt.Frame()
		checkHeader(t, tt, "编号", ui.CursorPointer, "TableOf+选择")
		checkHeader(t, tt, "字母", ui.CursorDefault, "TableOf+选择非排序")
		r := findText(t, tt, "编号")
		tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
		tt.Frame()
		if events != 1 {
			t.Fatalf("TableOf+选择点排序表头后 OnSort 次数=%d，want 1", events)
		}
		if chosen.Len() != 0 {
			t.Fatalf("点排序表头不应改变 TableSelectionOf，chosen.Len()=%d，want 0", chosen.Len())
		}
		checkHeader(t, tt, "编号", ui.CursorPointer, "TableOf+选择点击后")
		checkHeader(t, tt, "字母", ui.CursorDefault, "TableOf+选择点击后非排序")
	})

	t.Run("virtual_scroll", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "编号", Sortable: true}, {Title: "字母"}, {Title: "备注", Sortable: true},
		}
		rows := make([][]string, 12)
		for i := range rows {
			rows[i] = []string{string(rune('A' + i)), "x", "y"}
		}
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.Table(c, cols, rows, ant.TableVirtualHeightDIP(100)).FillWidth()
			})
		}, 600, 300)
		tt.Frame()
		checkHeader(t, tt, "编号", ui.CursorPointer, "virtual")
		checkHeader(t, tt, "字母", ui.CursorDefault, "virtual非排序")
		checkHeader(t, tt, "备注", ui.CursorPointer, "virtual")
		r := findText(t, tt, "编号")
		tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
		tt.Frame()
		checkHeader(t, tt, "编号", ui.CursorPointer, "virtual点击后")
		checkHeader(t, tt, "字母", ui.CursorDefault, "virtual点击后非排序")
	})
}
