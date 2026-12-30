package ant_test

import (
	"fmt"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// ---- TreeSelectChecked 测试辅助 ---------------------------------------

// tscTester 以 440×420、24px 边距、380px 宽的 Light 标准主题画布构建
// TreeSelectChecked，默认占位「选择部门」，可被 opts 覆盖。
func tscTester(t *testing.T, checked *ui.Set[string], nodes []ant.TreeNode, opts ...ant.ControlOption) *ui.Tester {
	t.Helper()
	all := append([]ant.ControlOption{ant.Placeholder("选择部门")}, opts...)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(380)).Children(func() {
			ant.TreeSelectChecked(checked, nodes, all...)
		})
	}, 440, 420)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	return tt
}

// tscTriggerName 返回触发器读屏名（摘要或 Placeholder / AriaLabel）。
func tscTriggerName(t *testing.T, tt *ui.Tester) string {
	t.Helper()
	a, ok := uiuxSelAccessItem(tt, ui.RolePopUpButton, "")
	if !ok {
		t.Fatal("未找到 TreeSelectChecked 触发器")
	}
	return a.Name
}

func tscAssertSummary(t *testing.T, tt *ui.Tester, want string) {
	t.Helper()
	if got := tscTriggerName(t, tt); got != want {
		t.Errorf("触发器摘要/读屏名 = %q，want %q", got, want)
	}
}

func tscOpen(t *testing.T, tt *ui.Tester) ui.Rect {
	t.Helper()
	a, ok := uiuxSelAccessItem(tt, ui.RolePopUpButton, "")
	if !ok {
		t.Fatal("未找到 TreeSelectChecked 触发器")
	}
	tcbClickAt(tt, a.Bounds.Center())
	uiuxSelSettle(tt)
	if _, ok := uiuxSelAccessItem(tt, ui.RoleTree, ""); !ok {
		t.Fatal("点击触发器后浮层未出现 RoleTree")
	}
	return a.Bounds
}

func tscPopupOpen(tt *ui.Tester) bool {
	_, ok := uiuxSelAccessItem(tt, ui.RoleTree, "")
	return ok
}

func tscClearVisible(tt *ui.Tester) bool {
	_, ok := tt.Find(ant.DefaultLocale().ClearSelect)
	return ok
}

func tscClickClear(t *testing.T, tt *ui.Tester) bool {
	t.Helper()
	r, ok := tt.Find(ant.DefaultLocale().ClearSelect)
	if !ok {
		return false
	}
	tcbClickAt(tt, r.Center())
	return true
}

// tscDoubleClick 用真实 Clicks=2 的按下/释放序列双击点 p（R13-05 补测）。
func tscDoubleClick(tt *ui.Tester, p ui.Point) {
	tt.PressButton(p, 0, 2)
	tt.ReleaseButton(p, 0)
	tcbReplay(tt)
}

// tscHasRow 判断浮层里当前是否有该节点的 RoleTreeItem（避免用 HasText，
// 因为触发器摘要也会显示未展开子节点的 Label）。
func tscHasRow(tt *ui.Tester, name string) bool {
	_, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, name)
	return ok
}

// tscTreeFocused 报告键盘焦点是否在树上（MyGo 的 popup 树在无障碍树里
// 可能把 Focused 报在 RoleTree 本身而不是 RoleTreeItem 上）。
func tscTreeFocused(tt *ui.Tester) bool {
	for _, a := range tt.AccessAll() {
		if a.Focused && (a.Role == ui.RoleTree || a.Role == ui.RoleTreeItem) {
			return true
		}
	}
	return false
}

// ---- 1. 旧单值 TreeSelect 整图 hash / 行为零变化 -------------------------

// TestUIUXTreeSelectCheckedOldSingleUnchanged 锁定旧 TreeSelect 的签名与输出
// 零变化：关闭态整图 FNV-64a 哈希仍等于 Round 13 改动前基线（空选择
// 76367f88af74a6f2；选中 fe 648149a23b015df4）；TreeSelectCheckStrictly 对旧
// 入口完全惰性；打开后无复选框、点行仍提交单值并收起。
func TestUIUXTreeSelectCheckedOldSingleUnchanged(t *testing.T) {
	render := func(sel *ui.Signal[string], opts ...ant.ControlOption) *ui.Tester {
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(380)).Children(func() {
				ant.TreeSelect(sel, tcbNodes(), append([]ant.ControlOption{ant.Placeholder("选择部门")}, opts...)...)
			})
		}, 440, 420)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		return tt
	}
	t.Run("image-hash", func(t *testing.T) {
		empty := render(ui.NewSignal(""))
		defer empty.Close()
		if got := tcbImageHash(empty.Image()); got != 0x76367f88af74a6f2 {
			t.Errorf("旧 TreeSelect 空选择整图哈希=%016x，want 76367f88af74a6f2", got)
		}
		selected := render(ui.NewSignal("fe"))
		defer selected.Close()
		if got := tcbImageHash(selected.Image()); got != 0x648149a23b015df4 {
			t.Errorf("旧 TreeSelect 选中 fe 整图哈希=%016x，want 648149a23b015df4", got)
		}
		// 新选项只属于 TreeSelectChecked；传进旧 TreeSelect 不得改变像素。
		strictIgnored := render(ui.NewSignal(""), ant.TreeSelectCheckStrictly(true))
		defer strictIgnored.Close()
		if got := tcbImageHash(strictIgnored.Image()); got != 0x76367f88af74a6f2 {
			t.Errorf("TreeSelectCheckStrictly 传旧 TreeSelect 后哈希=%016x，want 不变", got)
		}
	})
	t.Run("interaction", func(t *testing.T) {
		org := ui.NewSignal("")
		tt := render(org)
		defer tt.Close()
		tr, ok := uiuxSelAccessItem(tt, ui.RolePopUpButton, "")
		if !ok {
			t.Fatal("未找到旧 TreeSelect 触发器")
		}
		tcbClickAt(tt, tr.Bounds.Center())
		uiuxSelSettle(tt)
		if n := tcbRoleCount(tt.AccessAll(), ui.RoleCheckBox); n != 0 {
			t.Fatalf("旧 TreeSelect 出现 %d 个 RoleCheckBox（不应自动开启 checkable）", n)
		}
		row := tcbRow(t, tt, "研发中心")
		tcbClickAt(tt, row.Center())
		uiuxSelSettle(tt)
		if org.Get() != "rd" {
			t.Errorf("旧 TreeSelect 点父分支后 selected=%q，want rd", org.Get())
		}
		if tscPopupOpen(tt) {
			t.Error("旧 TreeSelect 点行提交后浮层未收起")
		}
	})
}

// ---- 2. 初值 / 空值 / 默认 SHOW_CHILD 摘要 ------------------------------

// TestUIUXTreeSelectCheckedInitialSummary 验证非严格默认 SHOW_CHILD 触发器：
// 空 Set → Placeholder；只写父 Key rd → 显示其全选叶子而非父本身；只写叶子
// fe → 仅该叶子；完整集合按树前序以 ", " 连接；渲染不改写 Set。
func TestUIUXTreeSelectCheckedInitialSummary(t *testing.T) {
	cases := []struct {
		name string
		keys []string
		want string
	}{
		{"empty", nil, "选择部门"},
		{"parent-only-expands-to-leaves", []string{"rd"}, "前端组, 后端组"},
		{"single-leaf", []string{"fe"}, "前端组"},
		{"parent-and-root-leaf", []string{"rd", "pm"}, "前端组, 后端组, 产品部"},
		{"leaf-and-root-leaf", []string{"be", "pm"}, "后端组, 产品部"},
		{"all", []string{"rd", "fe", "be", "pm"}, "前端组, 后端组, 产品部"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			set := ui.NewSet(c.keys...)
			tt := tscTester(t, set, tcbNodes())
			defer tt.Close()
			if set.PeekLen() != len(c.keys) {
				t.Errorf("构建/渲染改写了 checked Set：%v，want 原样 %v", set.PeekKeys(), c.keys)
			}
			tscAssertSummary(t, tt, c.want)
		})
	}
}

// TestUIUXTreeSelectCheckedShowChildPreorder 用两棵分支核对前序顺序：rd
// 下的 fe/be 先于 ops 下的 op1/op2；并验证只写 op2/be 时只显示这些叶子，
// 半选父（rd/ops）绝不进入摘要。
func TestUIUXTreeSelectCheckedShowChildPreorder(t *testing.T) {
	nodes := []ant.TreeNode{
		{Label: "研发中心", Key: "rd", Children: []ant.TreeNode{
			{Label: "前端组", Key: "fe"},
			{Label: "后端组", Key: "be"},
		}},
		{Label: "运营中心", Key: "ops", Children: []ant.TreeNode{
			{Label: "运营一组", Key: "op1"},
			{Label: "运营二组", Key: "op2"},
		}},
		{Label: "产品部", Key: "pm"},
	}
	check := func(keys []string, want string) {
		t.Helper()
		tt := tscTester(t, ui.NewSet(keys...), nodes)
		defer tt.Close()
		tscAssertSummary(t, tt, want)
	}
	// 传入顺序故意与树前序相反。
	check([]string{"ops", "rd"}, "前端组, 后端组, 运营一组, 运营二组")
	check([]string{"op2", "be"}, "后端组, 运营二组")
	check([]string{"pm", "rd", "op1"}, "前端组, 后端组, 运营一组, 产品部")
}

// ---- 3. 严格模式摘要（默认 SHOW_CHILD；三策略见 strategy_test） ------------

// TestUIUXTreeSelectCheckedStrictSummary 验证 TreeSelectCheckStrictly(true)：
// 默认 SHOW_CHILD 下父未与子同选时父自身保留；Set 插入顺序不影响摘要（树前序）；
// 未知 Key 忽略、空 Label 回退 Key。父子同选时的 SHOW_CHILD/PARENT/ALL 过滤见
// uiux_treeselect_strategy_test.go。
func TestUIUXTreeSelectCheckedStrictSummary(t *testing.T) {
	set := ui.NewSet("pm", "rd")
	tt := tscTester(t, set, tcbNodes(), ant.TreeSelectCheckStrictly(true))
	defer tt.Close()
	tscAssertSummary(t, tt, "研发中心, 产品部")

	set.Replace("be", "fe")
	tcbReplay(tt)
	tscAssertSummary(t, tt, "前端组, 后端组")

	set.Replace("rd")
	tcbReplay(tt)
	tscAssertSummary(t, tt, "研发中心")

	// 未知 Key 不显示；空 Label 回退 Key。
	edge := []ant.TreeNode{
		{Label: "", Key: "empty"},
		{Label: "产品部", Key: "pm"},
	}
	set2 := ui.NewSet("ghost", "pm", "empty")
	tt2 := tscTester(t, set2, edge, ant.TreeSelectCheckStrictly(true))
	defer tt2.Close()
	tscAssertSummary(t, tt2, "empty, 产品部")
}

// ---- 4. 空字符串 Label / 未知 Key / 重名 Label -----------------------------

// TestUIUXTreeSelectCheckedEmptyLabelsAndUnknownKeys 明确边界：
//   - 空 Label 回退节点 Key（空 Key 时本来就用 Label 作 Key）；
//   - 不同 Key 的重复 Label 按树前序各出现一次；
//   - Label 与 Key 都空（Key 回退后仍是 ""）的节点被跳过，全部不可显示时
//     回到 Placeholder；
//   - 未知 Key 忽略（即使 Set 非空，也不显示原文，不算可清除选中）。
func TestUIUXTreeSelectCheckedEmptyLabelsAndUnknownKeys(t *testing.T) {
	nodes := []ant.TreeNode{
		{Label: "研发中心", Key: "rd", Children: []ant.TreeNode{
			{Label: "", Key: "empty"},
			{Label: "重名", Key: "d1"},
			{Label: "重名", Key: "d2"},
		}},
		{Label: "", Key: "pm"},
	}
	t.Run("empty-label-falls-back-to-key", func(t *testing.T) {
		set := ui.NewSet("rd", "pm")
		tt := tscTester(t, set, nodes)
		defer tt.Close()
		tscAssertSummary(t, tt, "empty, 重名, 重名, pm")
	})
	t.Run("duplicate-labels-kept", func(t *testing.T) {
		set := ui.NewSet("d2", "d1")
		tt := tscTester(t, set, nodes)
		defer tt.Close()
		tscAssertSummary(t, tt, "重名, 重名")
	})
	t.Run("unknown-ignored-with-valid", func(t *testing.T) {
		set := ui.NewSet("ghost", "d1")
		tt := tscTester(t, set, nodes)
		defer tt.Close()
		tscAssertSummary(t, tt, "重名")
	})
	t.Run("unknown-only-placeholder", func(t *testing.T) {
		set := ui.NewSet("ghost")
		tt := tscTester(t, set, nodes, ant.AllowClear())
		defer tt.Close()
		tscAssertSummary(t, tt, "选择部门")
		if tscClearVisible(tt) {
			t.Error("仅未知 Key 时摘要为空，不应显示清除按钮")
		}
		if !set.PeekHas("ghost") || set.PeekLen() != 1 {
			t.Errorf("渲染改写了未知 Key：%v", set.PeekKeys())
		}
	})
	t.Run("empty-key-and-label-skipped", func(t *testing.T) {
		only := []ant.TreeNode{{Label: "", Key: ""}}
		set := ui.NewSet("")
		tt := tscTester(t, set, only)
		defer tt.Close()
		tscAssertSummary(t, tt, "选择部门")
	})
}

// ---- 5. 行标题 / 整行点击：切勾选、保持气泡打开、不提交单值 ----------------

// TestUIUXTreeSelectCheckedRowTitleClickToggles 验证关键差异：
//   - 点叶子行标题/整行：切勾选，浮层保持打开，OnChange 恰一次，触发器摘要刷新；
//   - 再点同一行取消；点折叠分支行标题连带隐藏后代（rd/fe/be），不展开分支；
//   - 行点击只更新内部当前行高亮，不关闭浮层、不提交单值 selected。
func TestUIUXTreeSelectCheckedRowTitleClickToggles(t *testing.T) {
	set := ui.NewSet[string]()
	fired := 0
	tt := tscTester(t, set, tcbNodes(), ant.OnChange(func() { fired++ }))
	defer tt.Close()
	tscOpen(t, tt)

	pm := tcbRow(t, tt, "产品部")
	tcbClickAt(tt, pm.Center())
	uiuxSelSettle(tt)
	if !set.PeekHas("pm") || set.PeekLen() != 1 {
		t.Fatalf("点行标题后 Set=%v，want {pm}", set.PeekKeys())
	}
	if fired != 1 {
		t.Errorf("点行标题后 OnChange 次数=%d，want 1", fired)
	}
	if !tscPopupOpen(tt) {
		t.Error("checkable 点行标题后浮层不应收起")
	}
	tscAssertSummary(t, tt, "产品部")
	if pmA, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "产品部"); !ok || !pmA.Selected {
		t.Errorf("点行标题后 产品部 当前行高亮 Selected=%v ok=%v，want true", pmA.Selected, ok)
	}

	// 再点同一行取消勾选；仍保持打开、仍回调一次、摘要回退占位。
	tcbClickAt(tt, tcbRow(t, tt, "产品部").Center())
	uiuxSelSettle(tt)
	if set.PeekLen() != 0 {
		t.Errorf("第二次点行标题后 Set=%v，want 空", set.PeekKeys())
	}
	if fired != 2 {
		t.Errorf("第二次点行标题后 OnChange 次数=%d，want 2", fired)
	}
	if !tscPopupOpen(tt) {
		t.Error("取消勾选后浮层不应收起")
	}
	tscAssertSummary(t, tt, "选择部门")

	// 折叠分支行标题：整支（含隐藏后代）勾选，分支保持折叠。
	tcbClickAt(tt, tcbRow(t, tt, "研发中心").Center())
	uiuxSelSettle(tt)
	tcbSetEqual(t, set, "rd", "fe", "be")
	if fired != 3 {
		t.Errorf("点折叠分支行标题后 OnChange 次数=%d，want 3", fired)
	}
	if !tscPopupOpen(tt) {
		t.Error("点折叠分支行标题后浮层不应收起")
	}
	if tscHasRow(tt, "前端组") || tscHasRow(tt, "后端组") {
		t.Error("点分支行标题不应展开分支")
	}
	tscAssertSummary(t, tt, "前端组, 后端组")

	// 行点击同时把该行设为键盘当前行：此时 Space 应切换刚点击的 rd（取消整支）。
	tt.Key(0, ui.KeySpace)
	tcbReplay(tt)
	tcbSetEqual(t, set)
	if fired != 4 {
		t.Errorf("点分支行后 Space 切当前行后 OnChange=%d，want 4", fired)
	}
	if !tscPopupOpen(tt) {
		t.Error("Space 切换当前行后浮层不应收起")
	}
}

// ---- 5b. 真实双击行（R13-05 补测）：切勾选恰一次、不展开、不关闭、不重复 ---

// TestUIUXTreeSelectCheckedDoubleClickRow 用 Tester.PressButton(..., clicks=2)
// + ReleaseButton 真正双击行，锁定 §355.2 所称“双击”行为：
//   - 双击叶子行切勾选恰好一次（不重复 toggle），气泡保持打开；
//   - 再双击一次取消也恰一次；双击折叠分支只切整支勾选、不误展开、不关闭；
//   - 双击禁用节点 no-op、无回调、不关气泡。
func TestUIUXTreeSelectCheckedDoubleClickRow(t *testing.T) {
	t.Run("leaf-once-and-stays-open", func(t *testing.T) {
		set := ui.NewSet[string]()
		fired := 0
		tt := tscTester(t, set, tcbNodes(), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tscOpen(t, tt)

		tscDoubleClick(tt, tcbRow(t, tt, "产品部").Center())
		tcbSetEqual(t, set, "pm")
		if fired != 1 {
			t.Fatalf("双击叶子后 OnChange=%d，want 1（不能重复 toggle）", fired)
		}
		if !tscPopupOpen(tt) {
			t.Error("双击叶子后浮层不应关闭")
		}
		tscAssertSummary(t, tt, "产品部")

		// 第二次真实双击：取消一次，仍未关闭。
		tscDoubleClick(tt, tcbRow(t, tt, "产品部").Center())
		tcbSetEqual(t, set)
		if fired != 2 {
			t.Errorf("第二次双击叶子后 OnChange=%d，want 2", fired)
		}
		if !tscPopupOpen(tt) {
			t.Error("第二次双击叶子后浮层不应关闭")
		}
		tscAssertSummary(t, tt, "选择部门")
	})

	t.Run("branch-toggles-hidden-descendants-without-expand", func(t *testing.T) {
		set := ui.NewSet[string]()
		fired := 0
		tt := tscTester(t, set, tcbNodes(), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tscOpen(t, tt)

		tscDoubleClick(tt, tcbRow(t, tt, "研发中心").Center())
		tcbSetEqual(t, set, "rd", "fe", "be")
		if fired != 1 {
			t.Errorf("双击折叠分支后 OnChange=%d，want 1", fired)
		}
		if !tscPopupOpen(tt) {
			t.Error("双击折叠分支后浮层不应关闭")
		}
		if tscHasRow(tt, "前端组") || tscHasRow(tt, "后端组") {
			t.Error("双击分支不应展开分支（展开由 switcher/→ 负责）")
		}
		tscAssertSummary(t, tt, "前端组, 后端组")

		// 再双击同一分支：取消整支一次，仍不展开、不关闭。
		tscDoubleClick(tt, tcbRow(t, tt, "研发中心").Center())
		tcbSetEqual(t, set)
		if fired != 2 {
			t.Errorf("第二次双击分支后 OnChange=%d，want 2", fired)
		}
		if !tscPopupOpen(tt) {
			t.Error("第二次双击分支后浮层不应关闭")
		}
		if tscHasRow(tt, "前端组") || tscHasRow(tt, "后端组") {
			t.Error("第二次双击分支后不应展开分支")
		}
	})

	t.Run("disabled-node-noop", func(t *testing.T) {
		set := ui.NewSet[string]()
		fired := 0
		tt := tscTester(t, set, tcbDisabledNodes(), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tscOpen(t, tt)
		rd := tcbRow(t, tt, "研发中心")
		tcbClickAt(tt, ui.Point{X: rd.X + 12, Y: rd.Y + rd.H/2})
		uiuxSelSettle(tt)
		if !tscHasRow(tt, "禁用叶") {
			t.Fatal("展开 rd 后未显示禁用叶")
		}
		tscDoubleClick(tt, tcbRow(t, tt, "禁用叶").Center())
		if set.PeekLen() != 0 || fired != 0 {
			t.Errorf("双击禁用节点改了 Set/回调：Set=%v fired=%d", set.PeekKeys(), fired)
		}
		if !tscPopupOpen(tt) {
			t.Error("双击禁用节点不应关闭浮层")
		}
	})
}

// ---- 6. 复选框只切勾选：不改当前行高亮、不展开、不收起 ----------------------

// TestUIUXTreeSelectCheckedCheckboxOnlyToggles 验证复选框是独立命中区：
// 点 fe 复选框只改勾选（rd 半选），当前行高亮仍停在上次点击的 pm，浮层保持
// 打开、不展开；再点半选 rd 复选框 → 整支全选但高亮仍不变；取消 fe 后 rd 半选。
func TestUIUXTreeSelectCheckedCheckboxOnlyToggles(t *testing.T) {
	set := ui.NewSet[string]()
	fired := 0
	tt := tscTester(t, set, tcbNodes(), ant.OnChange(func() { fired++ }))
	defer tt.Close()
	tscOpen(t, tt)

	// 先让 pm 成为当前行/高亮（行标题点击）。
	tcbClickAt(tt, tcbRow(t, tt, "产品部").Center())
	uiuxSelSettle(tt)
	tcbSetEqual(t, set, "pm")
	if fired != 1 {
		t.Fatalf("准备阶段 OnChange=%d，want 1", fired)
	}
	// 展开 rd（为定位 fe 复选框；switcher 只展开的独立断言见下一个测试）。
	rd := tcbRow(t, tt, "研发中心")
	tcbClickAt(tt, ui.Point{X: rd.X + 12, Y: rd.Y + rd.H/2})
	uiuxSelSettle(tt)
	if !tscHasRow(tt, "前端组") {
		t.Fatal("点 switcher 后 rd 未展开")
	}

	tcbClickCheckName(t, tt, "前端组", 1)
	uiuxSelSettle(tt)
	tcbSetEqual(t, set, "pm", "fe")
	if fired != 2 {
		t.Errorf("点 fe 复选框后 OnChange 次数=%d，want 2", fired)
	}
	if !tscPopupOpen(tt) {
		t.Error("点复选框后浮层不应收起")
	}
	if pmA, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "产品部"); !ok || !pmA.Selected {
		t.Errorf("点 fe 复选框改了当前行高亮：产品部 Selected=%v ok=%v，want true", pmA.Selected, ok)
	}
	if feA, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "前端组"); !ok || feA.Selected {
		t.Errorf("点 fe 复选框后 前端组 高亮 Selected=%v ok=%v，want false", feA.Selected, ok)
	}
	tscAssertSummary(t, tt, "前端组, 产品部")

	// 半选 rd 的复选框点击 → 整支全选；高亮仍为 pm。
	tcbClickCheckName(t, tt, "研发中心", 0)
	uiuxSelSettle(tt)
	tcbSetEqual(t, set, "rd", "fe", "be", "pm")
	if fired != 3 {
		t.Errorf("点半选 rd 复选框后 OnChange 次数=%d，want 3", fired)
	}
	if pmA, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "产品部"); !ok || !pmA.Selected {
		t.Errorf("点半选 rd 复选框改了当前行高亮：产品部 Selected=%v ok=%v", pmA.Selected, ok)
	}
	if rdA, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "研发中心"); !ok || rdA.Selected {
		t.Errorf("点 rd 复选框后 研发中心 高亮 Selected=%v ok=%v，want false", rdA.Selected, ok)
	}
	tscAssertSummary(t, tt, "前端组, 后端组, 产品部")

	// 取消 fe → rd 半选；高亮仍 pm。
	tcbClickCheckName(t, tt, "前端组", 1)
	uiuxSelSettle(tt)
	tcbSetEqual(t, set, "be", "pm")
	if fired != 4 {
		t.Errorf("再次点 fe 复选框后 OnChange 次数=%d，want 4", fired)
	}
	tscAssertSummary(t, tt, "后端组, 产品部")
}

// ---- 7. switcher 只展开 / 折叠：不勾选、不高亮、不回调、不收起 --------------

// TestUIUXTreeSelectCheckedSwitcherOnlyExpands 验证点击展开箭头只切换展开：
// 空 Set 保持空、OnChange 不触发、当前行不高亮、浮层保持打开；再点折叠回来。
func TestUIUXTreeSelectCheckedSwitcherOnlyExpands(t *testing.T) {
	set := ui.NewSet[string]()
	fired := 0
	tt := tscTester(t, set, tcbNodes(), ant.OnChange(func() { fired++ }))
	defer tt.Close()
	tscOpen(t, tt)

	rd := tcbRow(t, tt, "研发中心")
	tcbClickAt(tt, ui.Point{X: rd.X + 12, Y: rd.Y + rd.H/2})
	uiuxSelSettle(tt)
	if !tscHasRow(tt, "前端组") || !tscHasRow(tt, "后端组") {
		t.Fatal("点 switcher 后 rd 未展开")
	}
	if set.PeekLen() != 0 || fired != 0 {
		t.Errorf("点 switcher 改了勾选/回调：Set=%v fired=%d", set.PeekKeys(), fired)
	}
	if !tscPopupOpen(tt) {
		t.Error("点 switcher 后浮层不应收起")
	}
	if a, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "研发中心"); !ok || a.Selected {
		t.Errorf("点 switcher 后 rd 不应成为当前高亮：Selected=%v ok=%v", a.Selected, ok)
	}

	tcbClickAt(tt, ui.Point{X: rd.X + 12, Y: rd.Y + rd.H/2})
	uiuxSelSettle(tt)
	if tscHasRow(tt, "前端组") {
		t.Error("再次点 switcher 后 rd 未折叠")
	}
	if set.PeekLen() != 0 || fired != 0 {
		t.Errorf("折叠后 Set=%v fired=%d，want 空/0", set.PeekKeys(), fired)
	}
	tscAssertSummary(t, tt, "选择部门")
}

// ---- 8. 折叠分支勾选含隐藏后代；展开后仍是全集；取消隐藏后代 → 半选 ---------

// TestUIUXTreeSelectCheckedCollapsedBranchIncludesHidden 验证折叠时点分支行
// 标题（或复选框）会把隐藏后代一起写进规范 Set；展开后 fe/be 复选框均全选；
// 取消一个隐藏后代会取消父全选并使 rd 半选，摘要相应收缩。
func TestUIUXTreeSelectCheckedCollapsedBranchIncludesHidden(t *testing.T) {
	set := ui.NewSet[string]()
	fired := 0
	tt := tscTester(t, set, tcbNodes(), ant.OnChange(func() { fired++ }))
	defer tt.Close()
	tscOpen(t, tt)

	if tscHasRow(tt, "前端组") {
		t.Fatal("初始 rd 应折叠")
	}
	tcbClickAt(tt, tcbRow(t, tt, "研发中心").Center())
	uiuxSelSettle(tt)
	tcbSetEqual(t, set, "rd", "fe", "be")
	if fired != 1 {
		t.Errorf("折叠分支勾选后 OnChange=%d，want 1", fired)
	}
	if tscHasRow(tt, "前端组") {
		t.Error("勾选折叠分支不应展开它")
	}
	tscAssertSummary(t, tt, "前端组, 后端组")

	// switcher 展开后，隐藏后代确实已是全选（视觉三态由 Tree 既有实现承担）。
	rd := tcbRow(t, tt, "研发中心")
	tcbClickAt(tt, ui.Point{X: rd.X + 12, Y: rd.Y + rd.H/2})
	uiuxSelSettle(tt)
	if !tscHasRow(tt, "前端组") || !tscHasRow(tt, "后端组") {
		t.Fatal("展开后未显示隐藏后代")
	}
	tcbRest(tt)
	tcbAssertFace(t, tt, tcbCheckRect(tcbRow(t, tt, "前端组"), 1), "on")
	tcbAssertFace(t, tt, tcbCheckRect(tcbRow(t, tt, "后端组"), 1), "on")
	tcbAssertFace(t, tt, tcbCheckRect(tcbRow(t, tt, "研发中心"), 0), "on")
	if set.PeekLen() != 3 || fired != 1 {
		t.Errorf("展开是显示操作，不应改 Set/回调：Set=%v fired=%d", set.PeekKeys(), fired)
	}

	// 取消 fe：rd 由全选变半选，be 保留；摘要只剩后端组。
	tcbClickCheckName(t, tt, "前端组", 1)
	tcbRest(tt)
	tcbSetEqual(t, set, "be")
	if fired != 2 {
		t.Errorf("取消 fe 后 OnChange=%d，want 2", fired)
	}
	tcbAssertFace(t, tt, tcbCheckRect(tcbRow(t, tt, "研发中心"), 0), "half")
	tcbAssertFace(t, tt, tcbCheckRect(tcbRow(t, tt, "前端组"), 1), "off")
	tcbAssertFace(t, tt, tcbCheckRect(tcbRow(t, tt, "后端组"), 1), "on")
	tscAssertSummary(t, tt, "后端组")

	// 点半选 rd 标题：重新整支全选。
	tcbClickAt(tt, tcbRow(t, tt, "研发中心").Center())
	uiuxSelSettle(tt)
	tcbSetEqual(t, set, "rd", "fe", "be")
	if fired != 3 {
		t.Errorf("点半选父行标题后 OnChange=%d，want 3", fired)
	}
	tscAssertSummary(t, tt, "前端组, 后端组")
}

// ---- 9. 全选 / 取消 / 半选 三态传播（复选框命中 + 回调精确计数） -----------

// TestUIUXTreeSelectCheckedTriStatePropagation 复刻 Tree 三态语义到 TreeSelect：
// fe → half rd；be → 全选（含 rd）；点 rd（全选）→ 全清；空点 rd → 整支全选；
// fe 取消 → 只剩 be、rd half；点 half rd → 全选；再点 → 全清。每次恰一次回调。
func TestUIUXTreeSelectCheckedTriStatePropagation(t *testing.T) {
	set := ui.NewSet[string]()
	fired := 0
	tt := tscTester(t, set, tcbNodes(), ant.OnChange(func() { fired++ }))
	defer tt.Close()
	tscOpen(t, tt)
	// 展开 rd，便于点复选框；当前行高亮有意不设置。
	rd := tcbRow(t, tt, "研发中心")
	tcbClickAt(tt, ui.Point{X: rd.X + 12, Y: rd.Y + rd.H/2})
	uiuxSelSettle(tt)
	if !tscHasRow(tt, "前端组") {
		t.Fatal("点 switcher 后 rd 未展开")
	}

	steps := []struct {
		name  string
		depth int
		want  []string
	}{
		{"前端组", 1, []string{"fe"}},
		{"后端组", 1, []string{"rd", "fe", "be"}},
		{"研发中心", 0, nil},
		{"研发中心", 0, []string{"rd", "fe", "be"}},
		{"前端组", 1, []string{"be"}},
		{"研发中心", 0, []string{"rd", "fe", "be"}},
		{"研发中心", 0, nil},
	}
	for i, st := range steps {
		tcbClickCheckName(t, tt, st.name, st.depth)
		tcbReplay(tt)
		tcbSetEqual(t, set, st.want...)
		if fired != i+1 {
			t.Errorf("步骤 %d（%s）后 OnChange=%d，want %d", i+1, st.name, fired, i+1)
		}
	}
	// 三次往返后摘要为空。
	tscAssertSummary(t, tt, "选择部门")
}

// ---- 10. 严格模式交互：父子解耦、无半选、Set 即成员 ----------------------

// TestUIUXTreeSelectCheckedStrictInteraction 验证 TreeSelectCheckStrictly(true)：
// 勾父只加父（不带 fe/be）；取消子只删子；半选永不出现（rd 显示 off 而非 half）；
// 摘要按树前序显示 Set 全部成员；每次用户改选一次 OnChange。
func TestUIUXTreeSelectCheckedStrictInteraction(t *testing.T) {
	set := ui.NewSet("fe")
	fired := 0
	tt := tscTester(t, set, tcbNodes(), ant.TreeSelectCheckStrictly(true), ant.OnChange(func() { fired++ }))
	defer tt.Close()
	tscOpen(t, tt)
	rd := tcbRow(t, tt, "研发中心")
	tcbClickAt(tt, ui.Point{X: rd.X + 12, Y: rd.Y + rd.H/2})
	uiuxSelSettle(tt)
	if !tscHasRow(tt, "前端组") {
		t.Fatal("点 switcher 后 rd 未展开")
	}
	tscAssertSummary(t, tt, "前端组")
	tcbRest(tt)
	// 严格模式下只有 fe 全选；rd 是未选（不是半选）。
	tcbAssertFace(t, tt, tcbCheckRect(tcbRow(t, tt, "研发中心"), 0), "off")
	tcbAssertFace(t, tt, tcbCheckRect(tcbRow(t, tt, "前端组"), 1), "on")
	tcbAssertFace(t, tt, tcbCheckRect(tcbRow(t, tt, "后端组"), 1), "off")

	// 点父行标题：只加 rd，不带 fe/be；fe 保留。
	tcbClickAt(tt, tcbRow(t, tt, "研发中心").Center())
	uiuxSelSettle(tt)
	tcbSetEqual(t, set, "rd", "fe")
	if fired != 1 {
		t.Errorf("严格模式勾父后 OnChange=%d，want 1", fired)
	}
	tscAssertSummary(t, tt, "研发中心, 前端组")
	tcbRest(tt)
	tcbAssertFace(t, tt, tcbCheckRect(tcbRow(t, tt, "研发中心"), 0), "on")
	tcbAssertFace(t, tt, tcbCheckRect(tcbRow(t, tt, "前端组"), 1), "on")
	tcbAssertFace(t, tt, tcbCheckRect(tcbRow(t, tt, "后端组"), 1), "off")

	// 取消 fe：只删 fe，父 rd 仍全选。
	tcbClickCheckName(t, tt, "前端组", 1)
	uiuxSelSettle(tt)
	tcbSetEqual(t, set, "rd")
	if fired != 2 {
		t.Errorf("严格模式取消 fe 后 OnChange=%d，want 2", fired)
	}
	tscAssertSummary(t, tt, "研发中心")
	tcbRest(tt)
	tcbAssertFace(t, tt, tcbCheckRect(tcbRow(t, tt, "研发中心"), 0), "on")
	tcbAssertFace(t, tt, tcbCheckRect(tcbRow(t, tt, "前端组"), 1), "off")
	tcbAssertFace(t, tt, tcbCheckRect(tcbRow(t, tt, "后端组"), 1), "off")

	// 勾 be：只加 be，不传导父/子。
	tcbClickCheckName(t, tt, "后端组", 1)
	uiuxSelSettle(tt)
	tcbSetEqual(t, set, "rd", "be")
	if fired != 3 {
		t.Errorf("严格模式勾 be 后 OnChange=%d，want 3", fired)
	}
	tscAssertSummary(t, tt, "研发中心, 后端组")

	// 取消 rd：只删 rd；be 保留，rd 不出现半选。
	tcbClickCheckName(t, tt, "研发中心", 0)
	tcbRest(tt)
	tcbSetEqual(t, set, "be")
	if fired != 4 {
		t.Errorf("严格模式取消 rd 后 OnChange=%d，want 4", fired)
	}
	tcbAssertFace(t, tt, tcbCheckRect(tcbRow(t, tt, "研发中心"), 0), "off")
	tcbAssertFace(t, tt, tcbCheckRect(tcbRow(t, tt, "后端组"), 1), "on")
	tscAssertSummary(t, tt, "后端组")
}

// ---- 11. 禁用节点：标题 / 复选框都不可勾选，展开仍可用 --------------------

// TestUIUXTreeSelectCheckedDisabledNodes 验证 TreeNode.Disabled 在 checkable
// TreeSelect：禁用叶/禁用分支的复选框和行标题点击都不改 Set、不回调；标题
// 点击也不再像旧单值 TreeSelect 那样选中提交；启用节点照常；禁用分支内的未
// 禁用叶可单勾且不影响父；Disabled 只禁勾选，不禁展开。
func TestUIUXTreeSelectCheckedDisabledNodes(t *testing.T) {
	set := ui.NewSet[string]()
	fired := 0
	tt := tscTester(t, set, tcbDisabledNodes(), ant.OnChange(func() { fired++ }))
	defer tt.Close()
	tscOpen(t, tt)

	rd := tcbRow(t, tt, "研发中心")
	tcbClickAt(tt, ui.Point{X: rd.X + 12, Y: rd.Y + rd.H/2})
	uiuxSelSettle(tt)
	if !tscHasRow(tt, "禁用叶") || !tscHasRow(tt, "禁用支") {
		t.Fatal("展开 rd 后未显示禁用子节点")
	}

	// 禁用叶 / 禁用分支的复选框均无操作。
	tcbClickCheckName(t, tt, "禁用叶", 1)
	tcbClickCheckName(t, tt, "禁用支", 1)
	// 禁用叶 / 禁用分支的行标题也不可勾选（checkable 下不再有单值选中提交）。
	tcbClickAt(tt, tcbRow(t, tt, "禁用叶").Center())
	tcbClickAt(tt, tcbRow(t, tt, "禁用支").Center())
	uiuxSelSettle(tt)
	if set.PeekLen() != 0 || fired != 0 {
		t.Fatalf("点禁用节点改了 Set/回调：Set=%v fired=%d", set.PeekKeys(), fired)
	}
	if !tscPopupOpen(tt) {
		t.Error("禁用节点点击不应关闭浮层")
	}

	// 启用节点照常：fe → half rd；be → rd 全选（禁用子项不参与）。
	tcbClickCheckName(t, tt, "前端组", 1)
	uiuxSelSettle(tt)
	tcbSetEqual(t, set, "fe")
	if fired != 1 {
		t.Errorf("勾启用 fe 后 OnChange=%d，want 1", fired)
	}
	tcbClickCheckName(t, tt, "后端组", 1)
	uiuxSelSettle(tt)
	tcbSetEqual(t, set, "rd", "fe", "be")
	if fired != 2 {
		t.Errorf("勾启用 be 后 OnChange=%d，want 2", fired)
	}

	// 禁用分支仍可展开（Disabled 只禁勾选，不禁展开）；其内未禁用的子节点可
	// 单勾且不向上传导到禁用父。用短树避免浮层滚动裁剪干扰命中坐标。
	t.Run("child-inside-disabled-branch", func(t *testing.T) {
		nodes := []ant.TreeNode{
			{Label: "禁用支", Key: "db", Disabled: true, Children: []ant.TreeNode{
				{Label: "支内叶", Key: "g"},
			}},
			{Label: "产品部", Key: "pm"},
		}
		set2 := ui.NewSet[string]()
		fired2 := 0
		tt2 := tscTester(t, set2, nodes, ant.OnChange(func() { fired2++ }))
		defer tt2.Close()
		tscOpen(t, tt2)
		// 禁用分支标题点击不可勾选。
		tcbClickAt(tt2, tcbRow(t, tt2, "禁用支").Center())
		tcbReplay(tt2)
		if set2.PeekLen() != 0 || fired2 != 0 {
			t.Fatalf("禁用分支标题点击改了 Set/回调：Set=%v fired=%d", set2.PeekKeys(), fired2)
		}
		// switcher 仍可展开禁用分支。
		db := tcbRow(t, tt2, "禁用支")
		tcbClickAt(tt2, ui.Point{X: db.X + 12, Y: db.Y + db.H/2})
		uiuxSelSettle(tt2)
		if !tscHasRow(tt2, "支内叶") {
			t.Fatal("禁用分支不应禁止展开")
		}
		// 分支内未禁用的 g 可单勾；禁用父 db 不被带选、不进入 Set。
		tcbClickCheckName(t, tt2, "支内叶", 1)
		uiuxSelSettle(tt2)
		tcbSetEqual(t, set2, "g")
		if fired2 != 1 {
			t.Errorf("勾禁用分支内 g 后 OnChange=%d，want 1", fired2)
		}
		tscAssertSummary(t, tt2, "支内叶")
		tcbClickCheckName(t, tt2, "支内叶", 1)
		uiuxSelSettle(tt2)
		tcbSetEqual(t, set2)
		if fired2 != 2 {
			t.Errorf("取消 g 后 OnChange=%d，want 2", fired2)
		}
	})
}

// ---- 12. 键盘：Tab 单站、方向移动、Space/Enter 切勾选且不关闭/不展开 --------

// TestUIUXTreeSelectCheckedKeyboardToggles 验证 checkable 的键盘模型：
// Tab 进树后 Space 勾选当前行（rd），不展开、不关闭；Enter 同样切勾选当前行
// （取消 rd），不提交单值、不关闭、不展开（与上游 multiple/checkable 一致）；
// ↓ 移动当前行、→ 展开、↓ 到 fe、Space/Enter 切 fe；全程不关闭浮层。
func TestUIUXTreeSelectCheckedKeyboardToggles(t *testing.T) {
	set := ui.NewSet[string]()
	fired := 0
	tt := tscTester(t, set, tcbNodes(), ant.OnChange(func() { fired++ }))
	defer tt.Close()
	tscOpen(t, tt)
	tt.Key(0, ui.KeyTab)
	tcbReplay(tt)
	if !tscTreeFocused(tt) {
		t.Fatalf("Tab 后焦点不在树上：Access=%+v", tt.AccessAll())
	}

	// Space：当前 active（首可见行 rd）整支勾选；不展开、不关闭。
	tt.Key(0, ui.KeySpace)
	tcbReplay(tt)
	tcbSetEqual(t, set, "rd", "fe", "be")
	if fired != 1 {
		t.Errorf("Space 勾选 rd 后 OnChange=%d，want 1", fired)
	}
	if !tscPopupOpen(tt) {
		t.Error("Space 切勾选后浮层不应收起")
	}
	if tscHasRow(tt, "前端组") {
		t.Error("Space 勾选分支不应展开它")
	}
	tscAssertSummary(t, tt, "前端组, 后端组")

	// Enter：再切当前行 rd → 取消整支；不提交单值、不关闭、不展开。
	tt.Key(0, ui.KeyEnter)
	tcbReplay(tt)
	tcbSetEqual(t, set)
	if fired != 2 {
		t.Errorf("Enter 取消 rd 后 OnChange=%d，want 2", fired)
	}
	if !tscPopupOpen(tt) {
		t.Error("Enter 切勾选后浮层不应收起")
	}
	if tscHasRow(tt, "前端组") {
		t.Error("Enter 不应展开分支（展开由 →/← 负责）")
	}
	tscAssertSummary(t, tt, "选择部门")

	// ↓ 选 rd（移动当前行/高亮，不改勾选）→ 展开；↓ 到 fe；Space 勾 fe；
	// Enter 取消 fe。方向键不回调，Space/Enter 每次一次。
	tt.Key(0, ui.KeyDown)
	tcbReplay(tt)
	if a, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "研发中心"); !ok || !a.Selected {
		t.Errorf("↓ 后当前行 rd Selected=%v ok=%v，want true", a.Selected, ok)
	}
	if fired != 2 || set.PeekLen() != 0 {
		t.Errorf("↓ 移动当前行改值/回调：Set=%v fired=%d", set.PeekKeys(), fired)
	}
	tt.Key(0, ui.KeyRight)
	tcbReplay(tt)
	if !tscHasRow(tt, "前端组") {
		t.Fatal("→ 未展开 rd")
	}
	if fired != 2 || set.PeekLen() != 0 {
		t.Errorf("→ 展开改值/回调：Set=%v fired=%d", set.PeekKeys(), fired)
	}
	tt.Key(0, ui.KeyDown)
	tcbReplay(tt)
	if a, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "前端组"); !ok || !a.Selected {
		t.Errorf("↓ 后当前行 fe Selected=%v ok=%v，want true", a.Selected, ok)
	}
	tt.Key(0, ui.KeySpace)
	tcbReplay(tt)
	tcbSetEqual(t, set, "fe")
	if fired != 3 {
		t.Errorf("Space 勾 fe 后 OnChange=%d，want 3", fired)
	}
	if !tscPopupOpen(tt) || !tscHasRow(tt, "前端组") {
		t.Error("Space 勾 fe 不应关闭或折叠")
	}
	tt.Key(0, ui.KeyEnter)
	tcbReplay(tt)
	tcbSetEqual(t, set)
	if fired != 4 {
		t.Errorf("Enter 取消 fe 后 OnChange=%d，want 4", fired)
	}
	if !tscPopupOpen(tt) {
		t.Error("Enter 取消 fe 后浮层不应收起")
	}
}

// ---- 13. AllowClear：清空 Set、恰一次 OnChange、按钮显隐 -------------------

// TestUIUXTreeSelectCheckedAllowClear 验证 AllowClear 适配 Set：有可显示选中时
// 显示清除按钮；点击清空 Set 并恰一次 OnChange，摘要回占位、按钮消失；程序
// Set 重新有值后按钮/摘要刷新且不回调；空 Set 与仅未知 Key 不显示清除按钮；
// Disabled 时按钮隐藏（见下一个测试）。
func TestUIUXTreeSelectCheckedAllowClear(t *testing.T) {
	set := ui.NewSet("fe")
	fired := 0
	tt := tscTester(t, set, tcbNodes(), ant.AllowClear(), ant.OnChange(func() { fired++ }))
	defer tt.Close()
	tscAssertSummary(t, tt, "前端组")
	if !tscClearVisible(tt) {
		t.Fatal("有选中时 AllowClear 应显示清除按钮")
	}
	if !tscClickClear(t, tt) {
		t.Fatal("清除按钮命中失败")
	}
	uiuxSelSettle(tt)
	if set.PeekLen() != 0 {
		t.Errorf("点清除后 Set=%v，want 空", set.PeekKeys())
	}
	if fired != 1 {
		t.Errorf("点清除后 OnChange=%d，want 1", fired)
	}
	tscAssertSummary(t, tt, "选择部门")
	if tscClearVisible(tt) {
		t.Error("清空后清除按钮应隐藏")
	}
	if tscPopupOpen(tt) {
		t.Error("点清除不应打开浮层")
	}

	// 程序 Set 重新有值：摘要/按钮刷新，不回调。
	set.Add("pm")
	tcbReplay(tt)
	tscAssertSummary(t, tt, "产品部")
	if fired != 1 {
		t.Errorf("程序 Set 触发了 OnChange：次数=%d，want 1", fired)
	}
	if !tscClearVisible(tt) {
		t.Error("程序 Set 有值后清除按钮未重新显示")
	}
}

// ---- 14. Disabled 控件：不清空已选、不可打开/清除，程序 Set 仍刷新 --------

// TestUIUXTreeSelectCheckedDisabled 验证 Disabled(true)：初始 Set 保留且摘要
// 正常；清除按钮隐藏；点触发器不打开浮层；程序 Set 变化只刷新摘要不回调。
func TestUIUXTreeSelectCheckedDisabled(t *testing.T) {
	set := ui.NewSet("fe")
	fired := 0
	tt := tscTester(t, set, tcbNodes(), ant.Disabled(true), ant.AllowClear(), ant.OnChange(func() { fired++ }))
	defer tt.Close()
	tscAssertSummary(t, tt, "前端组")
	if set.PeekLen() != 1 || !set.PeekHas("fe") {
		t.Errorf("Disabled 构建改写了 Set：%v", set.PeekKeys())
	}
	tr, ok := uiuxSelAccessItem(tt, ui.RolePopUpButton, "")
	if !ok {
		t.Fatal("未找到 Disabled 触发器")
	}
	if !tr.Disabled {
		t.Error("Disabled(true) 触发器未上报 Disabled 状态")
	}
	if tscClearVisible(tt) {
		t.Error("Disabled 时 AllowClear 按钮不应显示")
	}
	tcbClickAt(tt, tr.Bounds.Center())
	if tscPopupOpen(tt) {
		t.Error("Disabled 触发器被点击后不应打开浮层")
	}
	if set.PeekLen() != 1 || !set.PeekHas("fe") || fired != 0 {
		t.Errorf("点 Disabled 触发器改值/回调：Set=%v fired=%d", set.PeekKeys(), fired)
	}
	// 程序 Set 仍可刷新触发文字，且不回调。
	set.Add("be")
	tcbReplay(tt)
	tscAssertSummary(t, tt, "前端组, 后端组")
	if fired != 0 {
		t.Errorf("Disabled 下程序 Set 触发了 OnChange=%d", fired)
	}
	if set.PeekLen() != 2 {
		t.Errorf("Disabled 程序 Set 后 Set=%v，want 保留 fe+be", set.PeekKeys())
	}
}

// ---- 15. 共享选项：AriaLabel / Invalid / Warning / Size -------------------

// TestUIUXTreeSelectCheckedSharedOptions 验证共享 ControlOption 在新入口生效：
// AriaLabel 覆盖摘要读屏名；Invalid / Warning 描边转语义色；Size 控制浮层
// 树行高（Small < Large）。
func TestUIUXTreeSelectCheckedSharedOptions(t *testing.T) {
	t.Run("placeholder", func(t *testing.T) {
		tt := tscTester(t, ui.NewSet[string](), tcbNodes(), ant.Placeholder("选部门"))
		defer tt.Close()
		tscAssertSummary(t, tt, "选部门")
	})
	t.Run("aria-label", func(t *testing.T) {
		set := ui.NewSet("fe")
		tt := tscTester(t, set, tcbNodes(), ant.AriaLabel("部门"))
		defer tt.Close()
		tscAssertSummary(t, tt, "部门")
	})
	t.Run("invalid-and-warning-border", func(t *testing.T) {
		probe := func(opts ...ant.ControlOption) (red, gold bool) {
			tt := ui.NewTester(func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Padding(20)).Children(func() {
					ant.TreeSelectChecked(ui.NewSet[string](), tcbNodes(), opts...)
				})
			}, 640, 80)
			tt.SetLocale("zh-Hans")
			tt.Frame()
			img := tt.Image()
			for dx := 0; dx < 5; dx++ {
				for dy := 14; dy < 20; dy++ {
					c := img.RGBAAt(20+dx, 20+dy)
					if reddish(c) {
						red = true
					}
					if goldish(c) {
						gold = true
					}
				}
			}
			tt.Close()
			return red, gold
		}
		if red, _ := probe(); red {
			t.Error("默认 TreeSelectChecked 描边不应是错误红")
		}
		if red, _ := probe(ant.Invalid(true)); !red {
			t.Error("Invalid(true) 应显示错误红描边")
		}
		if _, gold := probe(ant.Warning()); !gold {
			t.Error("Warning() 应显示警告黄描边")
		}
	})
	t.Run("size-row-height", func(t *testing.T) {
		heights := map[string]float32{}
		for name, opt := range map[string]ant.ControlOption{
			"Small": ant.Size(ant.Small),
			"Large": ant.Size(ant.Large),
		} {
			tt := tscTester(t, ui.NewSet[string](), tcbNodes(), opt)
			tscOpen(t, tt)
			heights[name] = tcbRow(t, tt, "研发中心").H
			tt.Close()
		}
		if !(heights["Small"] < heights["Large"]) {
			t.Errorf("TreeSelectChecked 树行高未随 Size 变化：Small=%.2f Large=%.2f", heights["Small"], heights["Large"])
		}
	})
}

// ---- 16. 程序 Set / close-reopen 展开集保留 -------------------------------

// TestUIUXTreeSelectCheckedProgramSetKeepsExpanded 验证程序写 Set 只刷新摘要/
// 复选框、不回调、不动展开；关闭再打开后展开集保留；重建整个控件才重置内部
// 展开（不暴露 Expanded 选项）。
func TestUIUXTreeSelectCheckedProgramSetKeepsExpanded(t *testing.T) {
	set := ui.NewSet[string]()
	fired := 0
	tt := tscTester(t, set, tcbNodes(), ant.OnChange(func() { fired++ }))
	defer tt.Close()
	tscOpen(t, tt)
	rd := tcbRow(t, tt, "研发中心")
	tcbClickAt(tt, ui.Point{X: rd.X + 12, Y: rd.Y + rd.H/2})
	uiuxSelSettle(tt)
	if !tscHasRow(tt, "前端组") {
		t.Fatal("点 switcher 后 rd 未展开")
	}

	set.Replace("fe", "pm")
	tcbReplay(tt)
	tscAssertSummary(t, tt, "前端组, 产品部")
	if fired != 0 {
		t.Errorf("程序 Set.Replace 触发 OnChange=%d，want 0", fired)
	}
	if !tscHasRow(tt, "前端组") {
		t.Error("程序 Set 刷新不应折叠已展开分支")
	}
	set.Add("be")
	tcbReplay(tt)
	tscAssertSummary(t, tt, "前端组, 后端组, 产品部")
	if fired != 0 {
		t.Errorf("程序 Set.Add 触发 OnChange=%d，want 0", fired)
	}

	// 再次点触发器收起；不改值/展开。
	tr, _ := uiuxSelAccessItem(tt, ui.RolePopUpButton, "")
	tcbClickAt(tt, tr.Bounds.Center())
	uiuxSelSettle(tt)
	if tscPopupOpen(tt) {
		t.Error("再次点触发器后浮层未收起")
	}
	if fired != 0 || set.PeekLen() != 3 {
		t.Errorf("收起改值/回调：Set=%v fired=%d", set.PeekKeys(), fired)
	}
	// 关闭期间程序删 be：摘要刷新，展开仍保留在控件内部。
	set.Delete("be")
	tcbReplay(tt)
	tscAssertSummary(t, tt, "前端组, 产品部")
	if fired != 0 {
		t.Errorf("关闭期间程序 Set 触发 OnChange=%d，want 0", fired)
	}

	// 重开：rd 仍展开（内部 expanded 跨开关保留）。
	tscOpen(t, tt)
	if !tscHasRow(tt, "前端组") || !tscHasRow(tt, "后端组") {
		t.Error("关闭再打开后 rd 的展开集未保留")
	}
	tscAssertSummary(t, tt, "前端组, 产品部")
	if fired != 0 {
		t.Errorf("开合触发 OnChange=%d，want 0", fired)
	}

	// 重建整个控件：新的 TreeSelectChecked 内部 expanded 归零（未暴露 Expanded）。
	set2 := ui.NewSet("fe")
	tt2 := tscTester(t, set2, tcbNodes())
	defer tt2.Close()
	tscOpen(t, tt2)
	if tscHasRow(tt2, "前端组") {
		t.Error("重建控件后不应沿用旧控件的内部展开集")
	}
}

// ---- 17. Esc / 外部点击 / 再次点触发器关闭：不改值、不回调 ------------------

// TestUIUXTreeSelectCheckedClosePaths 验证 Esc、点击外部、再次点击触发器都
// 只收起浮层：Set 保持、OnChange 不触发、摘要不变；之后可再次打开。
func TestUIUXTreeSelectCheckedClosePaths(t *testing.T) {
	set := ui.NewSet("fe")
	fired := 0
	tt := tscTester(t, set, tcbNodes(), ant.OnChange(func() { fired++ }))
	defer tt.Close()

	// Esc。
	tscOpen(t, tt)
	tt.Key(0, ui.KeyEscape)
	uiuxSelSettle(tt)
	if tscPopupOpen(tt) {
		t.Error("Esc 未关闭 TreeSelectChecked 浮层")
	}
	if set.PeekLen() != 1 || !set.PeekHas("fe") || fired != 0 {
		t.Errorf("Esc 改值/回调：Set=%v fired=%d", set.PeekKeys(), fired)
	}
	tscAssertSummary(t, tt, "前端组")

	// 点击外部（窗口右下空白）。
	tscOpen(t, tt)
	tcbClickAt(tt, ui.Point{X: 430, Y: 410})
	uiuxSelSettle(tt)
	if tscPopupOpen(tt) {
		t.Error("点击外部未关闭 TreeSelectChecked 浮层")
	}
	if set.PeekLen() != 1 || !set.PeekHas("fe") || fired != 0 {
		t.Errorf("点击外部改值/回调：Set=%v fired=%d", set.PeekKeys(), fired)
	}

	// 再次点击触发器。
	tscOpen(t, tt)
	tr, ok := uiuxSelAccessItem(tt, ui.RolePopUpButton, "前端组")
	if !ok {
		t.Fatal("重开后未找到触发器")
	}
	tcbClickAt(tt, tr.Bounds.Center())
	uiuxSelSettle(tt)
	if tscPopupOpen(tt) {
		t.Error("再次点击触发器未关闭浮层")
	}
	if set.PeekLen() != 1 || !set.PeekHas("fe") || fired != 0 {
		t.Errorf("再次点击触发器改值/回调：Set=%v fired=%d", set.PeekKeys(), fired)
	}
	tscAssertSummary(t, tt, "前端组")
}

// ---- 18. 读屏边界：RoleTree/RoleTreeItem 保留，树内复选框不进无障碍树 ------

// TestUIUXTreeSelectCheckedAriaBoundary 记录并验证 MyGo 已知边界：
// RoleTreeItem 的 presentational 语义使树内 RoleCheckBox 不进入 AccessAll
// （当前 MyGo 版本），但触发器和树行本身有合理名称/角色/焦点；Tab 仍只把树
// 作为一个焦点站，不会落到复选框。若未来 MyGo 暴露复选框则顺手校验 ARIA。
func TestUIUXTreeSelectCheckedAriaBoundary(t *testing.T) {
	set := ui.NewSet("fe")
	tt := tscTester(t, set, tcbNodes())
	defer tt.Close()
	tscOpen(t, tt)
	all := tt.AccessAll()
	if got := tcbRoleCount(all, ui.RoleTree); got != 1 {
		t.Errorf("RoleTree 数量=%d，want 1", got)
	}
	if got := tcbRoleCount(all, ui.RoleTreeItem); got != 2 {
		t.Errorf("初始折叠时可见 RoleTreeItem 数量=%d，want 2（研发中心、产品部）", got)
	}
	if got := tcbRoleCount(all, ui.RolePopUpButton); got != 1 {
		t.Errorf("RolePopUpButton 数量=%d，want 1", got)
	}
	if _, ok := tt.AccessByRole(ui.RoleCheckBox, "前端组"); !ok {
		t.Log("已知无障碍边界：MyGo v1.0.0-beta.14 引入、beta.19 复核仍存在的 presentational(RoleTreeItem)=true 使树内复选框不出现在 AccessAll/AccessByRole；RoleCheckBox/Checked/AccessMixed/Disabled/Label 绑定已由 Tree 设置，当前读屏树只暴露 Tree/TreeItem。")
	} else {
		t.Log("MyGo 现已暴露树内复选框，按 ARIA 语义校验状态。")
		if cb, ok := tt.AccessByRole(ui.RoleCheckBox, "前端组"); ok && !cb.Checked {
			t.Errorf("前端组复选框 ARIA Checked=%v，want true（checked Set 含 fe）", cb.Checked)
		}
	}
	if got := tcbRoleCount(all, ui.RoleCheckBox); got != 0 {
		t.Errorf("当前 MyGo 下树内 RoleCheckBox 应被 presentational 挡在无障碍树外，实际 %d", got)
	}

	// Tab 只到树行（RoleTreeItem），不会停在复选框；触发器本身仍可聚焦。
	tt.Key(0, ui.KeyTab)
	tcbReplay(tt)
	if !tscTreeFocused(tt) {
		t.Fatalf("Tab 后焦点不在树上：Access=%+v", tt.AccessAll())
	}
	for _, a := range tt.AccessAll() {
		if a.Focused && a.Role == ui.RoleTreeItem && strings.TrimSpace(a.Name) == "" {
			t.Error("Tab 聚焦的树行缺少可访问名")
		}
	}
	if _, isCB := uiuxSelAccessItem(tt, ui.RoleCheckBox, ""); isCB {
		t.Error("Tab 不应把焦点放到树内复选框")
	}
}

// ---- 19. 长摘要单行省略、不换行/不增高 -------------------------------------

// TestUIUXTreeSelectCheckedLongSummarySingleLine 验证多叶子长 Label 的摘要：
// 触发器高度与空选择相同、不换行、宽度不超出 380px 内容列（单行省略），
// 读屏名仍为完整 ", " 连接摘要。
func TestUIUXTreeSelectCheckedLongSummarySingleLine(t *testing.T) {
	nodes := []ant.TreeNode{
		{Label: "超长部门名称甲一二三四五六七八九十", Key: "a"},
		{Label: "超长部门名称乙一二三四五六七八九十", Key: "b"},
		{Label: "超长部门名称丙一二三四五六七八九十", Key: "c"},
		{Label: "超长部门名称丁一二三四五六七八九十", Key: "d"},
		{Label: "超长部门名称戊一二三四五六七八九十", Key: "e"},
	}
	longSet := ui.NewSet("a", "b", "c", "d", "e")
	tt := tscTester(t, longSet, nodes)
	defer tt.Close()
	empty := tscTester(t, ui.NewSet[string](), nodes)
	defer empty.Close()
	emptyA, ok := uiuxSelAccessItem(empty, ui.RolePopUpButton, "")
	if !ok {
		t.Fatal("未找到空选择触发器")
	}
	a, ok := uiuxSelAccessItem(tt, ui.RolePopUpButton, "")
	if !ok {
		t.Fatal("未找到长摘要触发器")
	}
	t.Logf("长摘要触发器 bounds=%+v 空选择 bounds=%+v", a.Bounds, emptyA.Bounds)
	if a.Bounds.H != emptyA.Bounds.H {
		t.Errorf("长摘要触发器高度=%.2f，空选择=%.2f，want 不增高", a.Bounds.H, emptyA.Bounds.H)
	}
	if a.Bounds.X+a.Bounds.W > 24+332+0.5 {
		t.Errorf("长摘要触发器右沿=%.2f，超出 380px 列内容右沿 356（应单行省略不撑开）", a.Bounds.X+a.Bounds.W)
	}
	if strings.Contains(a.Name, "\n") {
		t.Errorf("长摘要读屏名含换行：%q", a.Name)
	}
	want := strings.Join([]string{
		nodes[0].Label, nodes[1].Label, nodes[2].Label, nodes[3].Label, nodes[4].Label,
	}, ", ")
	if a.Name != want {
		t.Errorf("长摘要读屏名=%q，want 完整前序摘要", a.Name)
	}
}

// ---- 20. nil 契约：checked 为 nil 构建期 panic；nil option 跳过 -------------

// TestUIUXTreeSelectCheckedNilContract 按包 nil 契约：checked 状态 Set 不可为
// nil（构建期 panic，消息含 TreeSelectChecked）；nil ControlOption 跳过。
func TestUIUXTreeSelectCheckedNilContract(t *testing.T) {
	t.Run("nil-checked-panics", func(t *testing.T) {
		defer func() {
			r := recover()
			if r == nil {
				t.Fatal("TreeSelectChecked(nil, …) 未 panic")
			}
			if msg := fmt.Sprint(r); !strings.Contains(msg, "TreeSelectChecked") {
				t.Errorf("panic 消息=%q，want 含 TreeSelectChecked", msg)
			}
		}()
		ant.TreeSelectChecked(nil, tcbNodes())
	})
	t.Run("nil-options-skipped", func(t *testing.T) {
		set := ui.NewSet("fe")
		var nilOpt ant.ControlOption
		tt := tscTester(t, set, tcbNodes(), nilOpt, ant.Placeholder("自定义占位"))
		defer tt.Close()
		tscAssertSummary(t, tt, "前端组")
	})
}

// ---- 21. 空树 / 空 Set：不 panic，Placeholder 正常 -------------------------

// TestUIUXTreeSelectCheckedEmptyTree 验证 nodes 为空时构建、打开无 panic；空
// Set 显示 Placeholder；打开后无 RoleTreeItem，也没有复选框泄漏。
func TestUIUXTreeSelectCheckedEmptyTree(t *testing.T) {
	set := ui.NewSet[string]()
	tt := tscTester(t, set, nil)
	defer tt.Close()
	tscAssertSummary(t, tt, "选择部门")
	if tcbRoleCount(tt.AccessAll(), ui.RoleTreeItem) != 0 {
		t.Error("空树不应有 RoleTreeItem")
	}
	tr, ok := uiuxSelAccessItem(tt, ui.RolePopUpButton, "")
	if !ok {
		t.Fatal("空树时未找到触发器")
	}
	tcbClickAt(tt, tr.Bounds.Center())
	uiuxSelSettle(tt)
	if tscPopupOpen(tt) {
		if n := tcbRoleCount(tt.AccessAll(), ui.RoleTreeItem); n != 0 {
			t.Errorf("空树浮层内出现 %d 个 RoleTreeItem", n)
		}
	}
	if set.PeekLen() != 0 {
		t.Errorf("空树打开/渲染改写了 Set：%v", set.PeekKeys())
	}
}
