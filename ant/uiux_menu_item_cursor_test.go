package ant_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXMenuItemCursor：antd 6.7.2 menu/style/index.js:23-64 与
// dropdown/style/index.js:201-234 的 .ant-menu-item / .ant-dropdown-menu-item
// 启用 cursor:pointer、&-disabled 为 cursor:not-allowed（含悬停）。
// v1 此前 Dropdown 的 MenuItem 行（ButtonBase）与 ContextMenu 的 m.Item() 行
// cursor 全 default(0)，Dropdown 的 Disabled 项也未传播 Access.Disabled。
// Breadcrumbs 的 Menu 由 MyGo PopoverMenu 自绘；Item 回调拿到的
// Element.IsDisabled() 对普通/禁用项都为 false，需按回调顺序映射调用方
// 已知的非分隔 MenuItem.Disabled，才能逐行设 pointer/not-allowed。
// 边界：ContextMenuItem 无 Disabled API；Dropdown 没有 submenu，
// menu/style:191 cursor:initial 无对应节点。
func TestUIUXMenuItemCursor(t *testing.T) {
	checkBounds := func(t *testing.T, tt *ui.Tester, label string, b ui.Rect, want ui.Cursor) {
		t.Helper()
		if b.W <= 0 || b.H <= 0 {
			t.Fatalf("%s bounds 不可见 =%+v", label, b)
		}
		for _, p := range []ui.Point{
			{X: b.X + b.W/2, Y: b.Y + b.H/2},
			{X: b.X + 1, Y: b.Y + b.H/2},
			{X: b.X + b.W - 1, Y: b.Y + b.H/2},
			{X: b.X + b.W/2, Y: b.Y + 1},
			{X: b.X + b.W/2, Y: b.Y + b.H - 1},
		} {
			tt.Move(p.X, p.Y)
			tt.Frame()
			if got := tt.Cursor(); got != want {
				t.Fatalf("%s (%.1f,%.1f) cursor = %v，want %v", label, p.X, p.Y, got, want)
			}
		}
	}
	checkState := func(t *testing.T, tt *ui.Tester, name string, wantCursor ui.Cursor, wantDisabled, wantFocusable bool) ui.Rect {
		t.Helper()
		info, ok := tt.Access(name)
		if !ok {
			t.Fatalf("找不到菜单项 %q", name)
		}
		if info.Disabled != wantDisabled {
			t.Fatalf("%q Disabled=%v，want %v", name, info.Disabled, wantDisabled)
		}
		if info.Focusable != wantFocusable {
			t.Fatalf("%q Focusable=%v，want %v", name, info.Focusable, wantFocusable)
		}
		checkBounds(t, tt, name, info.Bounds, wantCursor)
		return info.Bounds
	}
	// 与 Tabs Round31 同理：新加 Disabled(true) 必须关闭 MyGo 的 50% 自动淡化，
	// 保留 Dropdown 手工 fg=colorTextDisabled。扫中央 1/2×1/2 的最暗 R：
	// Light 基线 191，允许 180–200；去掉 DimDisabled(false) 会到 223，
	// 删掉 case it.Disabled 的 fg 会变深（<180）——两端都要抓。
	checkDisabledNotDimmed := func(t *testing.T, tt *ui.Tester, label string, b ui.Rect) {
		t.Helper()
		img := tt.Image()
		min := 255
		x0, x1 := int(b.X+b.W/4), int(b.X+3*b.W/4)
		y0, y1 := int(b.Y+b.H/4), int(b.Y+3*b.H/4)
		for y := y0; y <= y1; y++ {
			for x := x0; x <= x1; x++ {
				if p := img.RGBAAt(x, y); int(p.R) < min {
					min = int(p.R)
				}
			}
		}
		if min < 180 || min > 200 {
			t.Fatalf("%s 禁用菜单项最暗 R=%d，want 180–200（基线 191）；过淡查 DimDisabled(false)，过深查禁用 fg", label, min)
		}
	}

	t.Run("dropdown_items", func(t *testing.T) {
		picked, calls := "", 0
		items := []ant.MenuItem{
			{Label: "编辑", OnSelect: func() { picked, calls = "编辑", calls+1 }},
			{Separator: true},
			{Label: "归档", Disabled: true, OnSelect: func() { picked, calls = "归档", calls+1 }},
			{Label: "删除", Danger: true, OnSelect: func() { picked, calls = "删除", calls+1 }},
		}
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.Dropdown(c, "操作", items, ant.DropdownTrigger(ant.TriggerClick))
			})
		}, 420, 320)
		tt.Frame()
		if err := tt.Click("操作"); err != nil {
			t.Fatalf("点击 Dropdown 触发器失败: %v", err)
		}
		for i := 0; i < 3; i++ {
			tt.Frame()
		}

		b0 := checkState(t, tt, "编辑", ui.CursorPointer, false, true)
		b1 := checkState(t, tt, "归档", ui.CursorNotAllowed, true, false)
		checkState(t, tt, "删除", ui.CursorPointer, false, true)
		checkDisabledNotDimmed(t, tt, "Dropdown 归档", b1)

		// Separator 与菜单背景仍 default，防把 cursor 设在整个菜单 Column 上。
		tt.Move(b0.X+b0.W/2, (b0.Y+b0.H+b1.Y)/2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorDefault {
			t.Fatalf("Dropdown separator 空隙 cursor = %v，want CursorDefault", got)
		}

		// 点禁用项不得触发 OnSelect，也不得关闭菜单。
		tt.ClickAt(b1.X+b1.W/2, b1.Y+b1.H/2)
		tt.Frame()
		if picked != "" || calls != 0 {
			t.Fatalf("点 Dropdown 禁用项后 picked=%q calls=%d，want \"\"/0", picked, calls)
		}
		if !tt.HasText("编辑") {
			t.Fatal("点 Dropdown 禁用项后菜单被关闭")
		}
	})

	t.Run("context_menu_items", func(t *testing.T) {
		chosen := ""
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ant.ContextMenu(c, func() {
				ant.Paragraph(c, "右键这一行")
			}, []ant.ContextMenuItem{
				{ID: "rename", Label: "重命名"},
				{ID: "delete", Label: "删除", Danger: true},
			}, ant.ContextMenuOnSelect(func(id string) { chosen = id }))
		}, 480, 320)
		tt.Frame()
		if err := tt.RightClick("右键这一行"); err != nil {
			t.Fatalf("右键打开 ContextMenu 失败: %v", err)
		}
		for i := 0; i < 3; i++ {
			tt.Frame()
		}
		b := checkState(t, tt, "重命名", ui.CursorPointer, false, false)
		checkState(t, tt, "删除", ui.CursorPointer, false, false)

		// 面板左边内边距不是菜单项：应保持 default，不随菜单项变 pointer。
		tt.Move(b.X-2, b.Y+b.H/2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorDefault {
			t.Fatalf("ContextMenu 面板 padding cursor = %v，want CursorDefault", got)
		}

		if err := tt.Click("重命名"); err != nil {
			t.Fatalf("点击 ContextMenu 项失败: %v", err)
		}
		tt.Frame()
		if chosen != "rename" {
			t.Fatalf("ContextMenu 选择 = %q，want rename", chosen)
		}
	})

	t.Run("breadcrumb_menu_items", func(t *testing.T) {
		picked := ""
		items := []ant.BreadcrumbItem{
			{Title: "首页"},
			{Title: "入口", Menu: []ant.MenuItem{
				{Label: "选项甲", OnSelect: func() { picked = "选项甲" }},
				{Separator: true},
				{Label: "选项乙", Disabled: true, OnSelect: func() { picked = "选项乙" }},
				{Label: "删除", Danger: true, OnSelect: func() { picked = "删除" }},
			}},
			{Title: "当前"},
		}
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.Breadcrumbs(c, items)
			})
		}, 480, 320)
		tt.Frame()
		if err := tt.RightClick("入口"); err != nil {
			t.Fatalf("右键打开 Breadcrumbs Menu 失败: %v", err)
		}
		for i := 0; i < 3; i++ {
			tt.Frame()
		}
		b0 := checkState(t, tt, "选项甲", ui.CursorPointer, false, false)
		b1 := checkState(t, tt, "选项乙", ui.CursorNotAllowed, true, false)
		checkState(t, tt, "删除", ui.CursorPointer, false, false)

		// 分隔项不是菜单行：保持 default，也验证顺序映射没有错位。
		tt.Move(b0.X+b0.W/2, (b0.Y+b0.H+b1.Y)/2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorDefault {
			t.Fatalf("Breadcrumbs Menu separator 空隙 cursor = %v，want CursorDefault", got)
		}

		tt.ClickAt(b1.X+b1.W/2, b1.Y+b1.H/2)
		tt.Frame()
		if picked != "" {
			t.Fatalf("点 Breadcrumbs 禁用菜单项后 picked=%q，want 空", picked)
		}
		if err := tt.Click("选项甲"); err != nil {
			t.Fatalf("点击 Breadcrumbs 启用菜单项失败: %v", err)
		}
		tt.Frame()
		if picked != "选项甲" {
			t.Fatalf("Breadcrumbs 选择 = %q，want 选项甲", picked)
		}
	})

	t.Run("dropdown_dynamic", func(t *testing.T) {
		picked, calls := "", 0
		items := []ant.MenuItem{
			{Label: "常规", OnSelect: func() { picked, calls = "常规", calls+1 }},
			{Label: "待切换", OnSelect: func() { picked, calls = "待切换", calls+1 }},
			{Label: "固定禁用", Disabled: true, OnSelect: func() { picked, calls = "固定禁用", calls+1 }},
		}
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.Dropdown(c, "操作", items, ant.DropdownTrigger(ant.TriggerClick))
			})
		}, 420, 280)
		tt.Frame()
		if err := tt.Click("操作"); err != nil {
			t.Fatalf("点击 Dropdown 触发器失败: %v", err)
		}
		for i := 0; i < 3; i++ {
			tt.Frame()
		}
		checkState(t, tt, "常规", ui.CursorPointer, false, true)
		checkState(t, tt, "待切换", ui.CursorPointer, false, true)
		checkState(t, tt, "固定禁用", ui.CursorNotAllowed, true, false)

		items[1].Disabled = true
		for i := 0; i < 2; i++ {
			tt.Frame()
		}
		b := checkState(t, tt, "待切换", ui.CursorNotAllowed, true, false)
		tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
		tt.Frame()
		if picked != "" || calls != 0 {
			t.Fatalf("点动态禁用项后 picked=%q calls=%d，want \"\"/0", picked, calls)
		}
		if !tt.HasText("常规") {
			t.Fatal("点动态禁用项后菜单被关闭")
		}

		items[1].Disabled = false
		for i := 0; i < 2; i++ {
			tt.Frame()
		}
		checkState(t, tt, "待切换", ui.CursorPointer, false, true)
		if err := tt.Click("待切换"); err != nil {
			t.Fatalf("点击重新启用的待切换项失败: %v", err)
		}
		tt.Frame()
		if picked != "待切换" || calls != 1 {
			t.Fatalf("点重新启用项后 picked=%q calls=%d，want 待切换/1", picked, calls)
		}
		if tt.HasText("常规") {
			t.Fatal("点启用菜单项后菜单未关闭")
		}
	})
}
