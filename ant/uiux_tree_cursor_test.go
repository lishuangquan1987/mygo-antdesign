package ant_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXTreeCursor：antd 6.7.2 tree/style/index.js:285-292 的
// `.ant-tree-node-content-wrapper` 恒 cursor:pointer（含选中/叶子），
// :222-234 的 `.ant-tree-switcher` pointer、leaf 的
// `.ant-tree-switcher-noop` cursor:unset/default；:137-151 disabled/
// unselectable 的 not-allowed、:177 起 draggable 的 grab 需要对应 API。
// v1 ant/tree.go 的节点整行是 ui.ButtonBase（row.Clicked 轮询），改前
// branch switcher、叶子占位、title wrapper、选中项全 default(0)。
// 本轮只在 branch switcher Box 与 title Row（node-content-wrapper）设
// CursorPointer：每行 pointer 只在 title wrapper（branch 另有 24px
// switcher），leaf 占位与行空白/缩进保持 default；不改 Tree 点击/选中/
// 展开/几何/动画/API/token/golden/v2。
// 边界：v1 TreeNode 无 Disabled/selectable=false/checkable/draggable，故
// not-allowed/grab 无对应节点；branch switcher 的 Box 几何是现有 24×12
// （仅图标高度），row 高 28/title 高 24；不为仿 antd switcher align-self
// stretch 改几何。整行 ButtonBase 仍可点击（空白也触发行点击），但 cursor
// 仍只按 antd selector 的 title/switcher 区域显示。
func TestUIUXTreeCursor(t *testing.T) {
	nodes := []ant.TreeNode{
		{Label: "项目", Key: "root", Children: []ant.TreeNode{
			{Label: "文档", Key: "doc"},
			{Label: "源码", Key: "src", Children: []ant.TreeNode{
				{Label: "main.go", Key: "main", Children: []ant.TreeNode{
					{Label: "go.mod", Key: "mod", Children: []ant.TreeNode{
						{Label: "go.sum", Key: "sum"},
					}},
				}},
			}},
		}},
		{Label: "叶根", Key: "leaf"},
	}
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
	type geom struct {
		row                    ui.Rect
		swL, swR               float32
		titleL, titleR, titleT float32
		titleB, cy             float32
	}
	// checkNode 逐像素扫该节点 row 的中心线，得到精确 pointer spans：
	// branch = branch switcher + title wrapper 两段；leaf = title 一段。
	checkNode := func(t *testing.T, tt *ui.Tester, label string, depth int, branch bool, unit float32, what string) geom {
		t.Helper()
		info, ok := tt.Access(label)
		if !ok {
			t.Fatalf("%s 找不到树节点 Access %q", what, label)
		}
		if info.Disabled {
			t.Fatalf("%s 树节点 %q Disabled=true，want false", what, label)
		}
		b := info.Bounds
		if b.W <= 0 || b.H <= 0 {
			t.Fatalf("%s 树节点 %q bounds 不可见 =%+v", what, label, b)
		}
		if !near(b.H, 7*unit) {
			t.Fatalf("%s %s row 高=%.1f，want 7*unit=%.1f", what, label, b.H, 7*unit)
		}
		swL := b.X + 6*unit*float32(depth)
		swR := swL + 6*unit - 1
		titleL := swL + 6*unit + unit
		titleT := b.Y + (b.H-6*unit)/2
		titleB := titleT + 6*unit - 1
		cy := b.Y + b.H/2
		var spans [][2]float32
		start := float32(-1)
		for i := 0; float32(i) < b.W; i++ {
			x := b.X + float32(i)
			tt.Move(x, cy)
			tt.Frame()
			if tt.Cursor() == ui.CursorPointer {
				if start < 0 {
					start = x
				}
			} else if start >= 0 {
				spans = append(spans, [2]float32{start, x - 1})
				start = -1
			}
		}
		if start >= 0 {
			spans = append(spans, [2]float32{start, b.X + b.W - 1})
		}
		if branch {
			if len(spans) != 2 {
				t.Fatalf("%s %s branch pointer spans=%v，want 2段（switcher+title）", what, label, spans)
			}
			if !near(spans[0][0], swL) || !near(spans[0][1], swR) {
				t.Fatalf("%s %s branch switcher span=%v，want [%.1f..%.1f]", what, label, spans[0], swL, swR)
			}
			if !near(spans[1][0], titleL) {
				t.Fatalf("%s %s title span=%v 起点 want %.1f", what, label, spans[1], titleL)
			}
		} else {
			if len(spans) != 1 {
				t.Fatalf("%s %s leaf pointer spans=%v，want 仅1段 title", what, label, spans)
			}
			if !near(spans[0][0], titleL) {
				t.Fatalf("%s %s leaf title span=%v 起点 want %.1f", what, label, spans[0], titleL)
			}
		}
		if branch {
			// branch switcher 的现有 Box 高 t.Space(3)=3*unit：垂直 pointer
			// span 必须正好覆盖它（不是整 row 的 align-self stretch 高度）。
			vx := swL + 3*unit
			var vspans [][2]float32
			startY := float32(-1)
			for i := 0; float32(i) < b.H; i++ {
				y := b.Y + float32(i)
				tt.Move(vx, y)
				tt.Frame()
				if tt.Cursor() == ui.CursorPointer {
					if startY < 0 {
						startY = y
					}
				} else if startY >= 0 {
					vspans = append(vspans, [2]float32{startY, y - 1})
					startY = -1
				}
			}
			if startY >= 0 {
				vspans = append(vspans, [2]float32{startY, b.Y + b.H - 1})
			}
			wantStartY := cy - 1.5*unit
			wantEndY := cy + 1.5*unit - 1
			if len(vspans) != 1 || !near(vspans[0][0], wantStartY) || !near(vspans[0][1], wantEndY) {
				t.Fatalf("%s %s branch switcher 垂直 pointer span=%v，want [%.1f..%.1f]（3*unit 高）", what, label, vspans, wantStartY, wantEndY)
			}
		}
		titleR := spans[len(spans)-1][1]
		if titleR >= b.X+b.W-1 {
			t.Fatalf("%s %s title pointer 延到 row 右缘 titleR=%.1f rowRight=%.1f", what, label, titleR, b.X+b.W-1)
		}
		if branch {
			checkPoint(t, tt, swL, cy, ui.CursorPointer, what+" "+label+" switcher 左缘")
			checkPoint(t, tt, swR, cy, ui.CursorPointer, what+" "+label+" switcher 右缘")
		} else {
			center := swL + 3*unit
			checkPoint(t, tt, center, cy, ui.CursorDefault, what+" "+label+" leaf switcher 占位")
		}
		checkPoint(t, tt, swR+1, cy, ui.CursorDefault, what+" "+label+" switcher 后 gap")
		checkPoint(t, tt, titleL, cy, ui.CursorPointer, what+" "+label+" title 左内边距")
		checkPoint(t, tt, titleR+1, cy, ui.CursorDefault, what+" "+label+" title 右侧空白")
		checkPoint(t, tt, b.X+b.W-1, cy, ui.CursorDefault, what+" "+label+" row 右缘空白")
		if depth > 0 {
			checkPoint(t, tt, b.X+1, cy, ui.CursorDefault, what+" "+label+" depth 缩进空白")
		}
		midX := titleL + (titleR-titleL)/2
		checkPoint(t, tt, midX, titleT, ui.CursorPointer, what+" "+label+" title 上缘")
		checkPoint(t, tt, midX, titleT+0.51, ui.CursorPointer, what+" "+label+" title 上内")
		checkPoint(t, tt, midX, titleB-0.51, ui.CursorPointer, what+" "+label+" title 下内")
		checkPoint(t, tt, midX, titleB, ui.CursorPointer, what+" "+label+" title 下缘")
		if titleT-0.51 >= b.Y {
			checkPoint(t, tt, midX, titleT-0.51, ui.CursorDefault, what+" "+label+" title 上外 1px")
		}
		if out := titleT + 6*unit + 0.51; out <= b.Y+b.H-1 {
			checkPoint(t, tt, midX, out, ui.CursorDefault, what+" "+label+" title 下外 1px")
		}
		return geom{row: b, swL: swL, swR: swR, titleL: titleL, titleR: titleR, titleT: titleT, titleB: titleB, cy: cy}
	}
	midX := func(g geom) float32 { return g.titleL + (g.titleR-g.titleL)/2 }

	t.Run("expanded_branch_leaf_and_click", func(t *testing.T) {
		sel := "src"
		var got string
		selects := 0
		unit := float32(0)
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			unit = c.Theme().Space(1)
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.Tree(c, nodes, ant.TreeDefaultExpand(), ant.TreeSelected(&sel),
					ant.TreeOnSelect(func(key string) { got = key; selects++ })).FillWidth()
			})
		}, 600, 380)
		tt.Frame()
		g0 := checkNode(t, tt, "项目", 0, true, unit, "初始")
		checkNode(t, tt, "文档", 1, false, unit, "初始")
		checkNode(t, tt, "源码", 1, true, unit, "初始选中")
		checkNode(t, tt, "main.go", 2, true, unit, "初始")
		checkNode(t, tt, "go.mod", 3, true, unit, "初始 depth3")
		checkNode(t, tt, "go.sum", 4, false, unit, "初始 depth4")
		checkNode(t, tt, "叶根", 0, false, unit, "初始")

		// Pressed 状态 pointer 仍须保持；CancelPress 不触发选择/展开。
		tt.Press(midX(g0), g0.cy)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("按下项目 title 时 cursor=%v，want CursorPointer", got)
		}
		tt.CancelPress()
		tt.Frame()
		if sel != "src" || selects != 0 {
			t.Fatalf("按下后取消项目 title 不应选择：sel=%q selects=%d", sel, selects)
		}
		tt.Press(g0.swL+3*unit, g0.cy)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("按下项目 switcher 时 cursor=%v，want CursorPointer", got)
		}
		tt.CancelPress()
		tt.Frame()
		if sel != "src" || selects != 0 {
			t.Fatalf("按下后取消项目 switcher 不应选择：sel=%q selects=%d", sel, selects)
		}

		tt.ClickAt(midX(g0), g0.cy)
		tt.Frame()
		if sel != "root" || got != "root" || selects != 1 {
			t.Fatalf("点项目 title 后 sel=%q got=%q selects=%d，want root/root/1", sel, got, selects)
		}
		if _, ok := tt.Access("文档"); ok {
			t.Fatal("点项目 title 后子树未折叠")
		}
		g0 = checkNode(t, tt, "项目", 0, true, unit, "折叠后")
		checkNode(t, tt, "叶根", 0, false, unit, "折叠后")
		tt.ClickAt(g0.swL+3*unit, g0.cy)
		tt.Frame()
		if sel != "root" || got != "root" || selects != 2 {
			t.Fatalf("点项目 switcher 后 sel=%q got=%q selects=%d，want root/root/2", sel, got, selects)
		}
		if _, ok := tt.Access("文档"); !ok {
			t.Fatal("点项目 switcher 后子树未展开")
		}
		gdoc := checkNode(t, tt, "文档", 1, false, unit, "再展开")
		checkNode(t, tt, "源码", 1, true, unit, "再展开")
		checkNode(t, tt, "main.go", 2, true, unit, "再展开")
		checkNode(t, tt, "go.mod", 3, true, unit, "再展开 depth3")
		checkNode(t, tt, "go.sum", 4, false, unit, "再展开 depth4")
		tt.ClickAt(midX(gdoc), gdoc.cy)
		tt.Frame()
		if sel != "doc" || got != "doc" || selects != 3 {
			t.Fatalf("点文档 title 后 sel=%q got=%q selects=%d，want doc/doc/3", sel, got, selects)
		}
		checkNode(t, tt, "文档", 1, false, unit, "选中文档")
		checkNode(t, tt, "源码", 1, true, unit, "改选文档后")
	})

	t.Run("collapsed_default", func(t *testing.T) {
		unit := float32(0)
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			unit = c.Theme().Space(1)
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.Tree(c, nodes).FillWidth()
			})
		}, 600, 380)
		tt.Frame()
		g0 := checkNode(t, tt, "项目", 0, true, unit, "默认折叠")
		checkNode(t, tt, "叶根", 0, false, unit, "默认折叠")
		if _, ok := tt.Access("文档"); ok {
			t.Fatal("Tree 默认不应展开项目")
		}
		tt.ClickAt(g0.swL+3*unit, g0.cy)
		tt.Frame()
		if _, ok := tt.Access("文档"); !ok {
			t.Fatal("无 options 的 Tree 点项目 switcher 后文档未展开")
		}
		checkNode(t, tt, "文档", 1, false, unit, "无 options 展开后")
		checkNode(t, tt, "源码", 1, true, unit, "无 options 展开后")
	})

	t.Run("all_expanded_controlled", func(t *testing.T) {
		open, sel := false, ""
		selects := 0
		unit := float32(0)
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			unit = c.Theme().Space(1)
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.Tree(c, nodes, ant.TreeAllExpanded(&open), ant.TreeSelected(&sel),
					ant.TreeOnSelect(func(key string) { sel = key; selects++ })).FillWidth()
			})
		}, 600, 380)
		tt.Frame()
		g0 := checkNode(t, tt, "项目", 0, true, unit, "受控折叠")
		checkNode(t, tt, "叶根", 0, false, unit, "受控折叠")
		if _, ok := tt.Access("文档"); ok {
			t.Fatal("open=false 时文档不应显示")
		}
		tt.ClickAt(midX(g0), g0.cy)
		tt.Frame()
		if open || sel != "root" || selects != 1 {
			t.Fatalf("受控折叠点项目后 open=%v sel=%q selects=%d，want false/root/1", open, sel, selects)
		}
		if _, ok := tt.Access("文档"); ok {
			t.Fatal("TreeAllExpanded 受控折叠时点击不应展开")
		}
		open = true
		tt.Frame()
		checkNode(t, tt, "文档", 1, false, unit, "受控展开")
		checkNode(t, tt, "源码", 1, true, unit, "受控展开")
		checkNode(t, tt, "main.go", 2, true, unit, "受控展开")
		checkNode(t, tt, "go.mod", 3, true, unit, "受控展开 depth3")
		checkNode(t, tt, "go.sum", 4, false, unit, "受控展开 depth4")
		g0 = checkNode(t, tt, "项目", 0, true, unit, "受控展开")
		tt.ClickAt(g0.swL+3*unit, g0.cy)
		tt.Frame()
		if !open || sel != "root" || selects != 2 {
			t.Fatalf("受控展开点 switcher 后 open=%v sel=%q selects=%d，want true/root/2", open, sel, selects)
		}
		if _, ok := tt.Access("文档"); !ok {
			t.Fatal("受控展开点 switcher 后文档不应隐藏")
		}
		open = false
		tt.Frame()
		if _, ok := tt.Access("文档"); ok {
			t.Fatal("open=false 后文档应隐藏")
		}
		checkNode(t, tt, "项目", 0, true, unit, "再次受控折叠")
	})

	t.Run("empty_label_and_key", func(t *testing.T) {
		selects := 0
		unit := float32(0)
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			unit = c.Theme().Space(1)
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.Tree(c, []ant.TreeNode{
					{Label: "", Key: ""},
					{Label: "keyless", Key: ""},
					{Label: "", Key: "explicit-key"},
				},
					ant.TreeOnSelect(func(string) { selects++ })).FillWidth()
			})
		}, 600, 160)
		tt.Frame()
		var rows []ui.Rect
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleButton {
				rows = append(rows, a.Bounds)
			}
		}
		if len(rows) != 3 {
			t.Fatalf("空 Label/空 Key 三组合的 RoleButton 行=%d，want 3", len(rows))
		}
		labels := []string{"空 Label+空 Key", "Label 非空+Key 空", "Label 空+Key 非空"}
		for i, b := range rows {
			what := labels[i] + " leaf"
			cy := b.Y + b.H/2
			titleL := b.X + 7*unit
			var spans [][2]float32
			start := float32(-1)
			for j := 0; float32(j) < b.W; j++ {
				x := b.X + float32(j)
				tt.Move(x, cy)
				tt.Frame()
				if tt.Cursor() == ui.CursorPointer {
					if start < 0 {
						start = x
					}
				} else if start >= 0 {
					spans = append(spans, [2]float32{start, x - 1})
					start = -1
				}
			}
			if start >= 0 {
				spans = append(spans, [2]float32{start, b.X + b.W - 1})
			}
			if len(spans) != 1 || !near(spans[0][0], titleL) {
				t.Fatalf("%s pointer spans=%v，want 单段起点 %.1f", what, spans, titleL)
			}
			checkPoint(t, tt, b.X+3*unit, cy, ui.CursorDefault, what+" switcher 占位")
			titleR := spans[0][1]
			checkPoint(t, tt, titleR+1, cy, ui.CursorDefault, what+" title 右侧空白")
			tt.ClickAt(titleL+(titleR-titleL)/2, cy)
			tt.Frame()
			if selects != i+1 {
				t.Fatalf("%s 点 title 后 selects=%d，want %d", what, selects, i+1)
			}
		}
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
		for _, tc := range themes {
			t.Run(tc.name, func(t *testing.T) {
				sel := "src"
				unit := float32(0)
				tt := ui.NewTester(func(c *ui.Context) {
					tc.apply(c)
					unit = c.Theme().Space(1)
					ui.Column(c).Padding(20).FillWidth().Children(func() {
						ant.Tree(c, nodes, ant.TreeDefaultExpand(), ant.TreeSelected(&sel)).FillWidth()
					})
				}, 600, 380)
				tt.Frame()
				checkNode(t, tt, "项目", 0, true, unit, tc.name)
				checkNode(t, tt, "文档", 1, false, unit, tc.name)
				checkNode(t, tt, "源码", 1, true, unit, tc.name+" 选中")
				checkNode(t, tt, "main.go", 2, true, unit, tc.name)
				checkNode(t, tt, "go.mod", 3, true, unit, tc.name+" depth3")
				checkNode(t, tt, "go.sum", 4, false, unit, tc.name+" depth4")
				checkNode(t, tt, "叶根", 0, false, unit, tc.name)
			})
		}
	})
}
