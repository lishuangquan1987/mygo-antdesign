package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// treeFocusRingView 渲染 4 个默认尺寸节点（根→两个子→下一个根）。
// expanded=false 时全部折叠，用来验证已选子节点不可见时的 activeKey 回退。
func treeFocusRingView(sel *ui.Signal[string], expanded bool) func() {
	nodes := []ant.TreeNode{
		{Label: "研发中心", Key: "rd", Children: []ant.TreeNode{
			{Label: "前端组", Key: "fe"},
			{Label: "后端组", Key: "be"},
		}},
		{Label: "产品部", Key: "pm"},
	}
	return func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(380)).Children(func() {
			opts := []ant.TreeOption{
				ant.TreeSelected(sel),
				ant.TreeOnSelect(func(string) {}),
			}
			if expanded {
				opts = append(opts, ant.TreeDefaultExpand())
			}
			ant.Tree(nodes, opts...)
		})
	}
}

func treeFocusRingSettle(tt *ui.Tester) {
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	tt.Frame()
}

// TestUIUXTreeFocusRingOnActiveCapsule：antd tree/style/index.js:79-85 的
// 键盘焦点只画在 `.ant-tree-treenode-active .ant-tree-node-content-wrapper`
// （标题胶囊）上；rc-tree Tree.js:824-844 在 focus 时把 activeKey 设为
// 可见的已选行、否则第一可见行。修复前 MyGo List 的 Focusable 自动外环
// 围整棵树（440×260 探针中 332×112，bbox x20..359/y20..139），且 List 默认
// chosenFocus 把选中行整个染成 Accent。修后：
//   - 首行 active 的胶囊 {52,26,72,24} 外 3px 环、内 #f5f5f5，整行其余白；
//   - ↓ 选中根行后胶囊 #e6f4ff 且环保留；再 ↓ 环和选中移到子行胶囊
//     {76,54,58,24}，根行恢复白，旧整树环位置均白；
//   - 初始可见已选子行直接 active；已选子行折叠隐藏则回退首行 active。
func TestUIUXTreeFocusRingOnActiveCapsule(t *testing.T) {
	const (
		ring       = uint32(0x91caff)
		hoverBg    = uint32(0xf5f5f5)
		selectedBg = uint32(0xe6f4ff)
		white      = uint32(0xffffff)
	)
	rootCap := ui.Rect{X: 52, Y: 26, W: 72, H: 24}
	childCap := ui.Rect{X: 76, Y: 54, W: 58, H: 24}
	px := func(tt *ui.Tester, x, y int) uint32 {
		return uiuxPx(tt.Image(), float32(x), float32(y))
	}
	assertCapsule := func(t *testing.T, tt *ui.Tester, r ui.Rect, fill uint32, label string) {
		t.Helper()
		cx, cy := int(r.X+r.W/2), int(r.Y+r.H/2)
		// 上/下边各向外5px：只在外侧4..2的三个像素有环。
		for _, off := range []int{-4, -3, -2} {
			if got := px(tt, cx, int(r.Y)+off); got != ring {
				t.Errorf("%s 顶部环 y%+d=%06x，want 91caff", label, off, got)
			}
		}
		for _, off := range []int{1, 2, 3} {
			if got := px(tt, cx, int(r.Y+r.H)+off); got != ring {
				t.Errorf("%s 底部环 y%+d=%06x，want 91caff", label, off, got)
			}
		}
		// 左/右边各向外5px：只在外侧4..2（左）与 +1..+3（右）有环。
		for _, off := range []int{-4, -3, -2} {
			if got := px(tt, int(r.X)+off, cy); got != ring {
				t.Errorf("%s 左侧环 x%+d=%06x，want 91caff", label, off, got)
			}
		}
		for _, off := range []int{1, 2, 3} {
			if got := px(tt, int(r.X+r.W)+off, cy); got != ring {
				t.Errorf("%s 右侧环 x+%d=%06x，want 91caff", label, off, got)
			}
		}
		// 环与胶囊之间的 1px 间隔和环外一格都保持底色（标题胶囊的圆角不
		// 影响四边中点；用相邻的单个点确认没有扩成整行/整树）。
		for _, q := range []ui.Point{
			{X: float32(cx), Y: float32(int(r.Y) - 5)},
			{X: float32(cx), Y: float32(int(r.Y) - 1)},
			{X: float32(cx), Y: float32(int(r.Y+r.H) + 4)},
			{X: float32(int(r.X) - 5), Y: float32(cy)},
			{X: float32(int(r.X) - 1), Y: float32(cy)},
			{X: float32(int(r.X+r.W) + 4), Y: float32(cy)},
		} {
			if got := uiuxPx(tt.Image(), q.X, q.Y); got != white {
				t.Errorf("%s 环外/间隔点 (%.0f,%.0f)=%06x，want white", label, q.X, q.Y, got)
			}
		}
		if got := px(tt, int(r.X)+3, cy); got != fill {
			t.Errorf("%s 胶囊内底色 (%d,%d)=%06x，want %06x", label, int(r.X)+3, cy, got, fill)
		}
	}
	assertNoTreeBox := func(t *testing.T, tt *ui.Tester, list ui.Rect) {
		t.Helper()
		for _, q := range []ui.Point{
			{X: list.X + list.W/2, Y: list.Y - 4},
			{X: list.X + list.W/2, Y: list.Y - 3},
			{X: list.X + list.W/2, Y: list.Y - 2},
			{X: list.X - 4, Y: list.Y + list.H/2},
			{X: list.X - 3, Y: list.Y + list.H/2},
			{X: list.X - 2, Y: list.Y + list.H/2},
			{X: list.X + list.W + 1, Y: list.Y + list.H/2},
			{X: list.X + list.W + 2, Y: list.Y + list.H/2},
			{X: list.X + list.W + 3, Y: list.Y + list.H/2},
			{X: list.X + list.W/2, Y: list.Y + list.H + 1},
			{X: list.X + list.W/2, Y: list.Y + list.H + 2},
			{X: list.X + list.W/2, Y: list.Y + list.H + 3},
		} {
			if got := uiuxPx(tt.Image(), q.X, q.Y); got == ring {
				t.Errorf("整棵树 %v 外沿仍出现旧自动焦点环 (%0.f,%.0f)=%06x", list, q.X, q.Y, got)
			}
		}
	}

	t.Run("tab-first-then-arrow", func(t *testing.T) {
		sel := ui.NewSignal("")
		tt := ui.NewTester(treeFocusRingView(sel, true), 440, 260)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		treeFocusRingSettle(tt)
		treeAccess, ok := uiuxSelAccessItem(tt, ui.RoleTree, "")
		if !ok || !treeAccess.Focused {
			t.Fatalf("Tab 后未找到聚焦的 Tree：%+v ok=%v", treeAccess, ok)
		}
		list := treeAccess.Bounds
		if list != (ui.Rect{X: 24, Y: 24, W: 332, H: 112}) {
			t.Fatalf("树 bounds=%+v，want 24,24,332,112", list)
		}
		assertNoTreeBox(t, tt, list)
		assertCapsule(t, tt, rootCap, hoverBg, "Tab 首行")
		// active 灰底只染标题胶囊：整行右侧、根行下方都仍是白底。
		for _, q := range []ui.Point{{X: 300, Y: 38}, {X: 300, Y: 66}, {X: 88, Y: 58}} {
			if got := uiuxPx(tt.Image(), q.X, q.Y); got != white {
				t.Errorf("Tab 首行 active 不应把胶囊外(%0.f,%.0f)染底：%06x", q.X, q.Y, got)
			}
		}

		// MyGo TreeBase 的第一次 ↓ 选中根行（与 rc-tree 的 active 初值语义
		// 不同但为既有键盘行为）：选中胶囊变 colorPrimaryBg，环仍围根胶囊。
		tt.Key(0, ui.KeyDown)
		treeFocusRingSettle(tt)
		root, _ := uiuxSelAccessItem(tt, ui.RoleTreeItem, "研发中心")
		if !root.Selected {
			t.Fatal("第一次 ↓ 后根行未选中")
		}
		assertCapsule(t, tt, rootCap, selectedBg, "选中根")
		if got := px(tt, 300, 38); got != white {
			t.Errorf("选中根行后胶囊外仍被整行染色 (%d,38)=%06x，want white", 300, got)
		}

		// 再 ↓ 选中可见子行：环/剪影从 72×24 根胶囊迁到缩进后的58×24子胶囊。
		tt.Key(0, ui.KeyDown)
		treeFocusRingSettle(tt)
		root, _ = uiuxSelAccessItem(tt, ui.RoleTreeItem, "研发中心")
		child, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "前端组")
		if !ok || !child.Selected || root.Selected {
			t.Fatalf("第二次 ↓ 后应有且仅有前端组选中：child=%+v rootSelected=%v", child, root.Selected)
		}
		assertCapsule(t, tt, childCap, selectedBg, "选中子行")
		if got := px(tt, 300, 66); got != white {
			t.Errorf("选中子行后胶囊外仍被整行染色 (%d,66)=%06x，want white", 300, got)
		}
		// 根行不再 active/selected：根环旧位置和根胶囊内都应回白。
		for _, q := range []ui.Point{{X: 48, Y: 38}, {X: 49, Y: 38}, {X: 50, Y: 38}, {X: 55, Y: 38}} {
			if got := uiuxPx(tt.Image(), q.X, q.Y); got != white {
				t.Errorf("子行 active 后根胶囊旧位置 (%0.f,%0.f)=%06x，want white", q.X, q.Y, got)
			}
		}
		assertNoTreeBox(t, tt, list)
	})

	t.Run("visible-selected-child", func(t *testing.T) {
		sel := ui.NewSignal("fe")
		tt := ui.NewTester(treeFocusRingView(sel, true), 440, 260)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		treeFocusRingSettle(tt)
		assertCapsule(t, tt, childCap, selectedBg, "可见已选子行")
		if got := px(tt, 55, 38); got != white {
			t.Errorf("可见已选子行 active 时未选根行不应有 active 底色：%06x", got)
		}
		if got := px(tt, 300, 66); got != white {
			t.Errorf("可见已选子行 active 时胶囊外仍被染色：%06x", got)
		}
	})

	t.Run("hidden-selected-falls-back", func(t *testing.T) {
		sel := ui.NewSignal("fe")
		tt := ui.NewTester(treeFocusRingView(sel, false), 440, 260)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		treeFocusRingSettle(tt)
		treeAccess, ok := uiuxSelAccessItem(tt, ui.RoleTree, "")
		if !ok || !treeAccess.Focused {
			t.Fatalf("折叠态 Tab 后未聚焦 Tree：%+v", treeAccess)
		}
		assertNoTreeBox(t, tt, treeAccess.Bounds)
		// 已选的 fe 已折叠不可见，rc-tree 回退第一可见行 rd 作为 active。
		assertCapsule(t, tt, rootCap, hoverBg, "隐藏已选回退首行")
		if got := px(tt, 300, 38); got != white {
			t.Errorf("折叠树 active 灰底溢到胶囊外：%06x", got)
		}
	})
}
