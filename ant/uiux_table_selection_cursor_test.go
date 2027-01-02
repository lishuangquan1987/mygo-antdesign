package ant_test

import (
	"sort"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXTableSelectionCursor：antd 6.7.2 checkbox/style/index.js:29-33、
// 47-52、88-96 的 checkbox wrapper/方块/input 都 cursor:pointer（禁用
// wrapper/checkbox 为 not-allowed，:179-190）；antd table/style 的 cursor
// 只有 sorter/filter/selection-extra/virtual scrollbar（:sorter13、filter53、
// selection61 的 selection-extra 自定义触发、virtual17），rowSelection 的
// tr 本身不设 pointer。v1 ant/table.go 的 TableSelection/TableSelectionOf
// 自绘 checkboxFace（不是 Checkbox 控件），表头全选与行首复选框挂在
// ButtonBase 上，改前所有 cursor default(0)。本轮给非空表头/行首的 16×16
// checkbox 面设 CursorPointer；选择列空白、行数据格、整行保持 default。
// 命中区边界：antd 无文字 Checkbox wrapper 因 checkbox/style/index.js:29-40
// 的 ::after NBSP 行高，dist/antd.css + 无头 Chrome 实测标准主题 wrapper
// 为 16×22、内部 span/input 16×16 居中（面上下各3px也 pointer）；v1 仍
// 只有 16×16 面 pointer、上下各3px default，不改几何，不称 wrapper 区域
// 对齐（本测锁 v1 当前面，不把 exact 16×16 当 antd wrapper）。空表时 antd
// table/hooks/useSelection.js:393-404 把表头全选 disabled，按
// checkbox/style/index.js:179-190 其面应为 CursorNotAllowed（v1 点击仍无
// 数据可选，行为不变）。未改选择逻辑、TableOnSort、TableRender、Role/
// 焦点/Checked、几何/颜色/动画/API/token/golden/v2。边界：TableSelection
// 无调用方 Disabled API（仅空表自动禁用表头全选）；既有 a11y 缺口（选择
// checkbox Access 仍 RoleButton/Checked=false）未改；整行 ButtonBase 的
// 点击选择、页内全选所有数据行的 v1 旧语义未改。
func TestUIUXTableSelectionCursor(t *testing.T) {
	near := func(a, b float32) bool {
		return a-b < 0.01 && b-a < 0.01
	}
	checkPoint := func(t *testing.T, tt *ui.Tester, x, y float32, want ui.Cursor, what string) {
		t.Helper()
		tt.Move(x, y)
		tt.Frame()
		if got := tt.Cursor(); got != want {
			t.Fatalf("%s (%.1f,%.1f) cursor = %v，want %v", what, x, y, got, want)
		}
	}
	type parts struct {
		header ui.Rect
		rows   []ui.Rect
	}
	itoa := func(n int) string { return string(rune('0' + n)) }
	// getParts 用表头全选 Access（8*unit 宽、4*unit 高）与全宽数据行
	// RoleButton（宽度远大于表头）定位；数据行首的 checkbox 在 v1 不单独
	// 暴露 Access，仍由整行 RoleButton 承载。
	getParts := func(t *testing.T, tt *ui.Tester, unit float32, wantRows int, what string) parts {
		t.Helper()
		hi, ok := tt.Access("全选")
		if !ok {
			t.Fatalf("%s 找不到表头全选 Access", what)
		}
		if hi.Role != ui.RoleButton || hi.Disabled {
			t.Fatalf("%s 表头全选 Role=%v Disabled=%v，want RoleButton/false", what, hi.Role, hi.Disabled)
		}
		hb := hi.Bounds
		if hb.W <= 0 || hb.H <= 0 || !near(hb.W, 8*unit) || !near(hb.H, 4*unit) {
			t.Fatalf("%s 表头全选 bounds=%+v，want %v×%v", what, hb, 8*unit, 4*unit)
		}
		var rows []ui.Rect
		for _, a := range tt.AccessAll() {
			if a.Role != ui.RoleButton {
				continue
			}
			b := a.Bounds
			if b.Y >= hb.Y+hb.H-0.01 && b.W > 4*hb.W {
				rows = append(rows, b)
			}
		}
		sort.Slice(rows, func(i, j int) bool { return rows[i].Y < rows[j].Y })
		if len(rows) != wantRows {
			t.Fatalf("%s 全宽数据行 RoleButton=%d，want %d（%v）", what, len(rows), wantRows, rows)
		}
		return parts{header: hb, rows: rows}
	}
	// checkFace 对一个选择按钮（表头 Access bounds 或整行 bounds）扫其
	// 8*unit 宽的选择列中心线：只有中心 4*unit×4*unit 的 checkbox 面是
	// pointer。再在面中心竖扫，必须恰为连续的 4*unit 高且中心对齐该行；
	// 面外左/右余白（含选择列 8*unit 区右端）、行右缘均 default。
	checkFace := func(t *testing.T, tt *ui.Tester, region ui.Rect, unit float32, want ui.Cursor, what string) ui.Rect {
		t.Helper()
		if region.W < 8*unit-0.01 || region.H < 4*unit-0.01 {
			t.Fatalf("%s region=%+v 小于选择控件 8*unit×4*unit", what, region)
		}
		cy := region.Y + region.H/2
		faceL := region.X + 2*unit
		faceR := faceL + 4*unit - 1
		// 从预期面中心出发向左右逐像素找连续 pointer 边界，再对照
		// checkbox 面精确 4*unit 宽、两侧是 default；比全段扫描快。
		cx := region.X + 4*unit
		tt.Move(cx, cy)
		tt.Frame()
		if tt.Cursor() != want {
			t.Fatalf("%s checkbox 面中心 (%.1f,%.1f) cursor=%v，want %v", what, cx, cy, tt.Cursor(), want)
		}
		left, right := cx, cx
		for x := cx - 1; x >= region.X; x-- {
			tt.Move(x, cy)
			tt.Frame()
			if tt.Cursor() != want {
				break
			}
			left = x
		}
		for x := cx + 1; x <= region.X+8*unit-1; x++ {
			tt.Move(x, cy)
			tt.Frame()
			if tt.Cursor() != want {
				break
			}
			right = x
		}
		if !near(left, faceL) || !near(right, faceR) {
			t.Fatalf("%s cursor=%v 水平 span=[%.1f..%.1f]，want 仅中心 checkbox 面 [%.1f..%.1f]（4*unit=%v宽）", what, want, left, right, faceL, faceR, 4*unit)
		}
		vx := faceL + 2*unit
		vy := region.Y + region.H/2
		tt.Move(vx, vy)
		tt.Frame()
		if tt.Cursor() != want {
			t.Fatalf("%s checkbox 面垂直中心 (%.1f,%.1f) cursor=%v，want %v", what, vx, vy, tt.Cursor(), want)
		}
		top, bottom := vy, vy
		for y := vy - 1; y >= region.Y; y-- {
			tt.Move(vx, y)
			tt.Frame()
			if tt.Cursor() != want {
				break
			}
			top = y
		}
		for y := vy + 1; y <= region.Y+region.H-1; y++ {
			tt.Move(vx, y)
			tt.Frame()
			if tt.Cursor() != want {
				break
			}
			bottom = y
		}
		if !near(bottom-top+1, 4*unit) {
			t.Fatalf("%s cursor=%v 垂直 span=[%.2f..%.2f] 高 %.2f，want 4*unit=%v", what, want, top, bottom, bottom-top+1, 4*unit)
		}
		mid := (top + bottom) / 2
		center := region.Y + region.H/2
		if d := mid - center; d < -0.75 || d > 0.75 {
			t.Fatalf("%s checkbox 面垂直中心 %.2f 偏离 region 中心 %.2f（want ≤0.75）", what, mid, center)
		}
		checkPoint(t, tt, region.X, cy, ui.CursorDefault, what+" 选择区左缘")
		checkPoint(t, tt, faceL-1, cy, ui.CursorDefault, what+" checkbox 左余白")
		checkPoint(t, tt, faceR+1, cy, ui.CursorDefault, what+" checkbox 右余白")
		checkPoint(t, tt, region.X+8*unit-1, cy, ui.CursorDefault, what+" 选择列 8*unit 区右端")
		if region.W > 8*unit {
			checkPoint(t, tt, region.X+region.W-1, cy, ui.CursorDefault, what+" 行最右缘")
		}
		return ui.Rect{X: faceL, Y: top, W: 4 * unit, H: 4 * unit}
	}
	// verify 扫整张选择表：表头全选 + wantRows 个数据行的 checkbox 面；
	// 并验每行数据文字中心 default（行数据格不是 pointer）。
	verify := func(t *testing.T, tt *ui.Tester, unit float32, wantRows int, texts []string, what string) (ui.Rect, []ui.Rect) {
		t.Helper()
		p := getParts(t, tt, unit, wantRows, what)
		hf := checkFace(t, tt, p.header, unit, ui.CursorPointer, what+" 表头全选")
		rf := make([]ui.Rect, len(p.rows))
		for i, b := range p.rows {
			rf[i] = checkFace(t, tt, b, unit, ui.CursorPointer, what+" 第"+itoa(i+1)+"行")
			matched := false
			for _, s := range texts {
				r, ok := tt.Find(s)
				if !ok {
					continue
				}
				if r.Y >= b.Y && r.Y+r.H <= b.Y+b.H+0.01 {
					matched = true
					checkPoint(t, tt, r.X+r.W/2, r.Y+r.H/2, ui.CursorDefault, what+" 行数据文字 "+s)
				}
			}
			if !matched {
				t.Fatalf("%s 第%d行找不到可验证的数据文字（%v）", what, i+1, texts)
			}
		}
		return hf, rf
	}
	checkHeaderTitle := func(t *testing.T, tt *ui.Tester, title string, want ui.Cursor, what string) {
		t.Helper()
		info, ok := tt.Access(title)
		if !ok {
			t.Fatalf("%s 找不到表头 %q", what, title)
		}
		b := info.Bounds
		checkPoint(t, tt, b.X+b.W/2, b.Y+b.H/2, want, what+" 表头 "+title)
	}

	t.Run("int_selection_states_and_click", func(t *testing.T) {
		cols := []ant.TableColumn{{Title: "编号", Sortable: true}, {Title: "名称"}}
		rows := [][]string{{"1", "甲"}, {"2", "乙"}, {"3", "丙"}}
		var chosen ui.Selection[int]
		chosen.Add(1)
		sorts := 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.Table(c, cols, rows, ant.TableSelection(&chosen),
					ant.TableOnSort(func(string, bool) { sorts++ })).FillWidth()
			})
		}, 640, 320)
		tt.Frame()
		checkHeaderTitle(t, tt, "编号", ui.CursorPointer, "初始 可排序表头")
		checkHeaderTitle(t, tt, "名称", ui.CursorDefault, "初始 非排序表头")
		hf, rf := verify(t, tt, 4, 3, []string{"1", "甲", "2", "乙", "3", "丙"}, "初始(选中乙/半选)")
		if chosen.Len() != 1 || !chosen.Has(1) {
			t.Fatalf("初始 chosen=%v，want 仅 1", chosen)
		}
		checkPoint(t, tt, 8, 30, ui.CursorDefault, "Table 左侧外 padding")

		// Pressed 仍 pointer；CancelPress 不选择、不触发排序。
		tt.Press(hf.X+hf.W/2, hf.Y+hf.H/2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("按下表头全选时 cursor=%v，want pointer", got)
		}
		tt.CancelPress()
		tt.Frame()
		if chosen.Len() != 1 || sorts != 0 {
			t.Fatalf("取消按下表头全选后 chosen.Len=%d sorts=%d，want 1/0", chosen.Len(), sorts)
		}
		tt.Press(rf[0].X+rf[0].W/2, rf[0].Y+rf[0].H/2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("按下行首 checkbox 时 cursor=%v，want pointer", got)
		}
		tt.CancelPress()
		tt.Frame()
		if chosen.Len() != 1 || sorts != 0 {
			t.Fatalf("取消按下行首 checkbox 后 chosen.Len=%d sorts=%d，want 1/0", chosen.Len(), sorts)
		}

		// 点表头全选（半选→全选）：全 3 行仍 pointer。
		tt.ClickAt(hf.X+hf.W/2, hf.Y+hf.H/2)
		tt.Frame()
		if chosen.Len() != 3 {
			t.Fatalf("点表头全选后 chosen.Len=%d，want 3", chosen.Len())
		}
		verify(t, tt, 4, 3, []string{"甲", "乙", "丙"}, "全选后")
		// 点第一行 checkbox 只移除该行（不被整行 replace 覆盖）。
		tt.ClickAt(rf[0].X+rf[0].W/2, rf[0].Y+rf[0].H/2)
		tt.Frame()
		if chosen.Len() != 2 || chosen.Has(0) || !chosen.Has(1) || !chosen.Has(2) {
			t.Fatalf("点行首 checkbox 后 chosen=%v，want 仅 1,2", chosen)
		}
		// 点第三行数据文字（非 checkbox）仍可整行替换选择；该处 default。
		r, ok := tt.Find("丙")
		if !ok {
			t.Fatal("找不到数据文字 丙")
		}
		checkPoint(t, tt, r.X+r.W/2, r.Y+r.H/2, ui.CursorDefault, "填为选中前 丙 数据格")
		tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
		tt.Frame()
		if chosen.Len() != 1 || !chosen.Has(2) {
			t.Fatalf("点丙数据格后 chosen=%v，want 仅 2", chosen)
		}
		// 半选→全选→全选（全选时点击清空）：空/全/半选都 pointer。
		tt.ClickAt(hf.X+hf.W/2, hf.Y+hf.H/2)
		tt.Frame()
		if chosen.Len() != 3 {
			t.Fatalf("再次点表头全选后 chosen.Len=%d，want 3", chosen.Len())
		}
		tt.ClickAt(hf.X+hf.W/2, hf.Y+hf.H/2)
		tt.Frame()
		if chosen.Len() != 0 {
			t.Fatalf("全选状态下点表头后 chosen.Len=%d，want 0", chosen.Len())
		}
		verify(t, tt, 4, 3, []string{"甲", "乙", "丙"}, "全部取消后")
		tt.ClickAt(rf[0].X+rf[0].W/2, rf[0].Y+rf[0].H/2)
		tt.Frame()
		if chosen.Len() != 1 || !chosen.Has(0) {
			t.Fatalf("取消全选后点行首 checkbox chosen=%v，want 仅 0", chosen)
		}
		verify(t, tt, 4, 3, []string{"甲", "乙", "丙"}, "仅选首行后")
		checkHeaderTitle(t, tt, "编号", ui.CursorPointer, "选择点击后 可排序表头")
		checkHeaderTitle(t, tt, "名称", ui.CursorDefault, "选择点击后 非排序表头")
		if sorts != 0 {
			t.Fatalf("选择点击期间 TableOnSort 次数=%d，want 0", sorts)
		}
	})

	t.Run("table_of_key_selection", func(t *testing.T) {
		type rowData struct{ label string }
		rows := []ant.TableRow[rowData]{
			{Key: "r1", Cells: []string{"甲", "1"}, Value: rowData{"甲"}},
			{Key: "r2", Cells: []string{"乙", "2"}, Value: rowData{"乙"}},
			{Key: "r3", Cells: []string{"丙", "3"}, Value: rowData{"丙"}},
		}
		cols := []ant.TableColumn{{Title: "名称"}, {Title: "编号"}}
		var chosen ui.Selection[string]
		chosen.Add("r2")
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.TableOf(c, cols, rows, ant.TableSelectionOf(&chosen),
					ant.TableRender(func(c *ui.Context, row, col int) ui.Element {
						return ui.Text(c, rows[row].Value.label)
					})).FillWidth()
			})
		}, 640, 320)
		tt.Frame()
		hf, rf := verify(t, tt, 4, 3, []string{"甲", "乙", "丙"}, "TableOf key 初始")
		tt.ClickAt(rf[0].X+rf[0].W/2, rf[0].Y+rf[0].H/2)
		tt.Frame()
		if chosen.Len() != 2 || !chosen.Has("r1") || !chosen.Has("r2") || chosen.Has("r3") {
			t.Fatalf("点首行 checkbox 后 key selection=%v，want r1,r2", chosen)
		}
		r, ok := tt.Find("丙")
		if !ok {
			t.Fatal("找不到 TableRender 的 丙")
		}
		tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
		tt.Frame()
		if chosen.Len() != 1 || !chosen.Has("r3") {
			t.Fatalf("点丙数据格后 key selection=%v，want 仅 r3", chosen)
		}
		verify(t, tt, 4, 3, []string{"甲", "乙", "丙"}, "TableOf key 整选后")
		// key 选择也覆盖 none/all 表头状态（不只 half）。
		tt.ClickAt(hf.X+hf.W/2, hf.Y+hf.H/2)
		tt.Frame()
		if chosen.Len() != 3 || !chosen.Has("r1") || !chosen.Has("r2") || !chosen.Has("r3") {
			t.Fatalf("TableOf key 点全选后 chosen=%v，want r1,r2,r3", chosen)
		}
		pk := getParts(t, tt, 4, 3, "TableOf key 全选后")
		checkFace(t, tt, pk.header, 4, ui.CursorPointer, "TableOf key 全选后表头")
		tt.ClickAt(hf.X+hf.W/2, hf.Y+hf.H/2)
		tt.Frame()
		if chosen.Len() != 0 {
			t.Fatalf("TableOf key 全选状态再点表头后 chosen.Len=%d，want 0", chosen.Len())
		}
		pk = getParts(t, tt, 4, 3, "TableOf key 全清后")
		checkFace(t, tt, pk.header, 4, ui.CursorPointer, "TableOf key 全清后表头")
	})

	t.Run("empty_and_pagination", func(t *testing.T) {
		themes := []struct {
			name  string
			apply func(*ui.Context)
		}{
			{"light_standard", func(c *ui.Context) { ant.Apply(c, ant.Light()) }},
			{"light_compact", func(c *ui.Context) { ant.Apply(c, ant.Light(ant.WithDensity(ant.Compact))) }},
			{"dark_standard", func(c *ui.Context) { ant.Apply(c, ant.Dark()) }},
			{"dark_compact", func(c *ui.Context) { ant.Apply(c, ant.Dark(ant.WithDensity(ant.Compact))) }},
		}
		for _, tc := range themes {
			var emptyChosen ui.Selection[int]
			unit := float32(0)
			tt := ui.NewTester(func(c *ui.Context) {
				tc.apply(c)
				unit = c.Theme().Space(1)
				ui.Column(c).Padding(20).FillWidth().Children(func() {
					ant.Table(c, []ant.TableColumn{{Title: "名称"}}, nil,
						ant.TableSelection(&emptyChosen)).FillWidth()
				})
			}, 600, 200)
			tt.Frame()
			p := getParts(t, tt, unit, 0, "空表仍渲染全选 "+tc.name)
			ef := checkFace(t, tt, p.header, unit, ui.CursorNotAllowed, "空表 "+tc.name+" 表头全选")
			if emptyChosen.Len() != 0 {
				t.Fatalf("空表 %s chosen.Len=%d，want 0", tc.name, emptyChosen.Len())
			}
			tt.ClickAt(ef.X+ef.W/2, ef.Y+ef.H/2)
			tt.Frame()
			if emptyChosen.Len() != 0 {
				t.Fatalf("空表 %s 点全选框后 chosen.Len=%d，want 0", tc.name, emptyChosen.Len())
			}
			checkPoint(t, tt, ef.X+ef.W/2, ef.Y+ef.H/2, ui.CursorNotAllowed, "空表 "+tc.name+" 点后表头 checkbox 仍 not-allowed")
		}
		var emptyKey ui.Selection[string]
		ttk := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.TableOf(c, []ant.TableColumn{{Title: "名称"}}, []ant.TableRow[struct{}]{},
					ant.TableSelectionOf(&emptyKey)).FillWidth()
			})
		}, 600, 200)
		ttk.Frame()
		pk := getParts(t, ttk, 4, 0, "空 TableOf key 仍渲染全选")
		ekf := checkFace(t, ttk, pk.header, 4, ui.CursorNotAllowed, "空 TableOf key 表头全选")
		if emptyKey.Len() != 0 {
			t.Fatalf("空 TableOf key chosen.Len=%d，want 0", emptyKey.Len())
		}
		ttk.ClickAt(ekf.X+ekf.W/2, ekf.Y+ekf.H/2)
		ttk.Frame()
		if emptyKey.Len() != 0 {
			t.Fatalf("空 TableOf key 点全选框后 chosen.Len=%d，want 0", emptyKey.Len())
		}
		checkPoint(t, ttk, ekf.X+ekf.W/2, ekf.Y+ekf.H/2, ui.CursorNotAllowed, "空 TableOf key 点后表头 checkbox 仍 not-allowed")

		rows := [][]string{{"1", "甲"}, {"2", "乙"}, {"3", "丙"}, {"4", "丁"}, {"5", "戊"}}
		cols := []ant.TableColumn{{Title: "编号"}, {Title: "名称"}}
		var chosen ui.Selection[int]
		chosen.Add(0)
		cur := 1
		tt2 := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.Table(c, cols, rows, ant.TableSelection(&chosen),
					ant.TablePageSize(2), ant.TableCurrent(&cur)).FillWidth()
			})
		}, 600, 420)
		tt2.Frame()
		hf, _ := verify(t, tt2, 4, 2, []string{"甲", "乙"}, "分页第1页")
		cur = 2
		tt2.Frame()
		_, pf := verify(t, tt2, 4, 2, []string{"丙", "丁"}, "分页第2页")
		tt2.ClickAt(pf[0].X+pf[0].W/2, pf[0].Y+pf[0].H/2)
		tt2.Frame()
		if chosen.Len() != 2 || !chosen.Has(0) || !chosen.Has(2) {
			t.Fatalf("第2页点首行 checkbox 后 chosen=%v，want 0,2", chosen)
		}
		cur = 1
		tt2.Frame()
		if chosen.Len() != 2 || !chosen.Has(0) || !chosen.Has(2) {
			t.Fatalf("返回分页第1页后 chosen=%v，want 0,2", chosen)
		}
		// 分页表也要覆盖 none（之前只覆盖 some）：全选→再点清空，表头仍 pointer。
		tt2.ClickAt(hf.X+hf.W/2, hf.Y+hf.H/2)
		tt2.Frame()
		if chosen.Len() != 5 {
			t.Fatalf("分页表点半选表头后 chosen.Len=%d，want 5", chosen.Len())
		}
		pa := getParts(t, tt2, 4, 2, "分页全选后")
		checkFace(t, tt2, pa.header, 4, ui.CursorPointer, "分页全选后表头")
		tt2.ClickAt(hf.X+hf.W/2, hf.Y+hf.H/2)
		tt2.Frame()
		if chosen.Len() != 0 {
			t.Fatalf("分页表全选再点表头后 chosen.Len=%d，want 0", chosen.Len())
		}
		pe := getParts(t, tt2, 4, 2, "分页全清后")
		checkFace(t, tt2, pe.header, 4, ui.CursorPointer, "分页全清后表头")
	})

	t.Run("size_bordered_render_matrix", func(t *testing.T) {
		sizes := []struct {
			name string
			s    ant.SizeKind
		}{
			{"small", ant.Small}, {"middle", ant.Middle}, {"large", ant.Large},
		}
		rows := [][]string{{"1", "甲"}, {"2", "乙"}}
		cols := []ant.TableColumn{{Title: "编号", Sortable: true}, {Title: "名称"}}
		for _, sc := range sizes {
			for _, bordered := range []bool{false, true} {
				name := sc.name
				if bordered {
					name += "_bordered"
				} else {
					name += "_plain"
				}
				t.Run(name, func(t *testing.T) {
					var chosen ui.Selection[int]
					chosen.Add(1)
					tt := ui.NewTester(func(c *ui.Context) {
						ant.Apply(c, ant.Light())
						ui.Column(c).Padding(20).FillWidth().Children(func() {
							opts := []ant.TableOption{ant.TableSelection(&chosen),
								ant.TableSize(sc.s), ant.TableRender(func(c *ui.Context, row, col int) ui.Element {
									return ui.Text(c, rows[row][col])
								})}
							if bordered {
								opts = append(opts, ant.TableBordered())
							}
							ant.Table(c, cols, rows, opts...).FillWidth()
						})
					}, 600, 420)
					tt.Frame()
					checkHeaderTitle(t, tt, "编号", ui.CursorPointer, name+" 可排序表头")
					checkHeaderTitle(t, tt, "名称", ui.CursorDefault, name+" 非排序表头")
					// 点首行 checkbox：TableSize/边框/TableRender 组合下仍切换选择。
					hf, rf := verify(t, tt, 4, 2, []string{"1", "甲", "2", "乙"}, name+" 点前")
					tt.ClickAt(rf[0].X+rf[0].W/2, rf[0].Y+rf[0].H/2)
					tt.Frame()
					if chosen.Len() != 2 || !chosen.Has(0) || !chosen.Has(1) {
						t.Fatalf("%s 点首行 checkbox 后 chosen=%v，want 0,1", name, chosen)
					}
					checkPoint(t, tt, rf[0].X+rf[0].W/2, rf[0].Y+rf[0].H/2, ui.CursorPointer, name+" 点后首行 checkbox")
					checkPoint(t, tt, rf[1].X+rf[1].W/2, rf[1].Y+rf[1].H/2, ui.CursorPointer, name+" 点后次行 checkbox")
					pa := getParts(t, tt, 4, 2, name+" 全选后")
					checkFace(t, tt, pa.header, 4, ui.CursorPointer, name+" 全选后表头")
					// 全选后点表头清空到 none：bordered/render/size 组合下表头与行仍 pointer。
					tt.ClickAt(hf.X+hf.W/2, hf.Y+hf.H/2)
					tt.Frame()
					if chosen.Len() != 0 {
						t.Fatalf("%s 全选后点表头 chosen.Len=%d，want 0", name, chosen.Len())
					}
					pn := getParts(t, tt, 4, 2, name+" 清空后")
					checkFace(t, tt, pn.header, 4, ui.CursorPointer, name+" 清空后表头")
					for i, b := range pn.rows {
						checkPoint(t, tt, b.X+4*4, b.Y+b.H/2, ui.CursorPointer, name+" 清空后行"+itoa(i+1)+" checkbox")
					}
				})
			}
		}
	})

	t.Run("extra_options_selection", func(t *testing.T) {
		rows := [][]string{{"1", "甲"}, {"2", "乙"}, {"3", "丙"}}
		cols := []ant.TableColumn{{Title: "编号", Sortable: true}, {Title: "名称"}}
		var chosen ui.Selection[int]
		chosen.Add(1)
		pageEvents := 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.Table(c, cols, rows, ant.TableSelection(&chosen),
					ant.TableOnPageChange(func(int) { pageEvents++ }),
					ant.TableVirtualHeightDIP(120),
					ant.TableSummary(func() { ui.Text(c, "合计") }),
					ant.TableEmpty("自定义空态")).FillWidth()
			})
		}, 640, 420)
		tt.Frame()
		checkHeaderTitle(t, tt, "编号", ui.CursorPointer, "extra options 可排序表头")
		checkHeaderTitle(t, tt, "名称", ui.CursorDefault, "extra options 非排序表头")
		hf, _ := verify(t, tt, 4, 3, []string{"1", "甲", "2", "乙", "3", "丙"}, "extra options 初始")
		tt.ClickAt(hf.X+hf.W/2, hf.Y+hf.H/2)
		tt.Frame()
		if chosen.Len() != 3 || pageEvents != 0 {
			t.Fatalf("extra options 点表头全选后 chosen.Len=%d pageEvents=%d，want 3/0", chosen.Len(), pageEvents)
		}
		p := getParts(t, tt, 4, 3, "extra options 全选后")
		checkFace(t, tt, p.header, 4, ui.CursorPointer, "extra options 全选后表头")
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
		rows := [][]string{{"1", "甲"}, {"2", "乙"}}
		cols := []ant.TableColumn{{Title: "编号", Sortable: true}, {Title: "名称"}}
		for _, tc := range themes {
			t.Run(tc.name, func(t *testing.T) {
				var chosen ui.Selection[int]
				chosen.Add(1)
				unit := float32(0)
				tt := ui.NewTester(func(c *ui.Context) {
					tc.apply(c)
					unit = c.Theme().Space(1)
					ui.Column(c).Padding(20).FillWidth().Children(func() {
						ant.Table(c, cols, rows, ant.TableSelection(&chosen)).FillWidth()
					})
				}, 600, 360)
				tt.Frame()
				checkHeaderTitle(t, tt, "编号", ui.CursorPointer, tc.name+" 可排序表头")
				checkHeaderTitle(t, tt, "名称", ui.CursorDefault, tc.name+" 非排序表头")
				hf, _ := verify(t, tt, unit, 2, []string{"1", "甲", "2", "乙"}, tc.name)
				tt.ClickAt(hf.X+hf.W/2, hf.Y+hf.H/2)
				tt.Frame()
				if chosen.Len() != 2 {
					t.Fatalf("%s 点表头全选后 chosen.Len=%d，want 2", tc.name, chosen.Len())
				}
				pa := getParts(t, tt, unit, 2, tc.name+" 全选后")
				checkFace(t, tt, pa.header, unit, ui.CursorPointer, tc.name+" 全选后表头")
				tt.ClickAt(hf.X+hf.W/2, hf.Y+hf.H/2)
				tt.Frame()
				if chosen.Len() != 0 {
					t.Fatalf("%s 全选后再点表头 chosen.Len=%d，want 0", tc.name, chosen.Len())
				}
				pn := getParts(t, tt, unit, 2, tc.name+" 清空后")
				checkFace(t, tt, pn.header, unit, ui.CursorPointer, tc.name+" 清空后表头")
			})
		}
	})
}
