package ant_test

import (
	"bytes"
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// uiuxSelAccessItem 在 AccessAll 里找第一个 role+name 匹配的节点。
func uiuxSelAccessItem(tt *ui.Tester, role ui.AccessRole, name string) (ui.AccessInfo, bool) {
	for _, a := range tt.AccessAll() {
		if a.Role == role && (name == "" || a.Name == name) {
			return a, true
		}
	}
	return ui.AccessInfo{}, false
}

// uiuxSelSettle 让入场动画结束后再读布局 / 截图。
func uiuxSelSettle(tt *ui.Tester) {
	tt.Frame()
	tt.Advance(450 * time.Millisecond)
	tt.Frame()
	tt.Frame()
}

// TestUIUXSelectFocusRingCascaderTreeSelect 回归 SEL-03：Cascader / TreeSelect
// 触发器只支持键盘 Tab 聚焦时必须有可见焦点态（与 Select 同款：状态色描边 +
// 2px 10% 光环）。修复前 Access 报 Focused=true 但图像与默认态像素完全相同。
func TestUIUXSelectFocusRingCascaderTreeSelect(t *testing.T) {
	reg := ui.NewSignalFunc([]string{"浙江", "杭州"}, slices.Equal)
	org := ui.NewSignal("fe")
	cases := []struct {
		name string
		view func()
	}{
		{"Cascader", func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(360)).Children(func() {
				ant.Cascader(reg, []ant.CascaderNode{
					{Label: "浙江", Children: []ant.CascaderNode{{Label: "杭州"}}},
				}, ant.AllowClear())
			})
		}},
		{"TreeSelect", func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(360)).Children(func() {
				ant.TreeSelect(org, []ant.TreeNode{
					{Label: "研发部", Key: "rd", Children: []ant.TreeNode{{Label: "前端组", Key: "fe"}}},
				}, ant.AllowClear())
			})
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tt := ui.NewTester(c.view, 400, 100)
			tt.SetLocale("zh-Hans")
			tt.Frame()
			tt.Frame()
			before := append([]byte(nil), tt.Image().Pix...)
			tt.Key(0, ui.KeyTab)
			tt.Advance(500 * time.Millisecond)
			tt.Frame()
			tt.Frame()
			if after := tt.Image().Pix; bytes.Equal(before, after) {
				t.Errorf("%s 键盘 Tab 聚焦后画面零变化：Access Focused 与视觉不一致", c.name)
			}
			focused := false
			for _, a := range tt.AccessAll() {
				if a.Focused && a.Role == ui.RolePopUpButton {
					focused = true
				}
			}
			if !focused {
				t.Errorf("%s Tab 后触发器未成为可访问焦点", c.name)
			}
		})
	}
}

// TestUIUXSelectMultiWrapAndHeight 回归 SEL-02 / SEL-17：
//   - 2 个标签时触发器高 32（与单选 Select 一致，原先 34）；
//   - 8 个标签时换行、触发器增高（原先不换行，8 个标签文字被压成「…」）。
func TestUIUXSelectMultiWrapAndHeight(t *testing.T) {
	cities := []string{"北京", "上海", "广州", "深圳", "杭州", "成都", "西安", "重庆"}
	mk := func(tags []string) (*ui.Signal[[]string], func()) {
		sig := ui.NewSignalFunc(append([]string(nil), tags...), slices.Equal)
		return sig, func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(380)).Children(func() {
				ant.SelectMulti(sig, cities, ant.AllowClear())
			})
		}
	}
	// 两标签：高 32。
	_, v2 := mk([]string{"北京", "上海"})
	tt2 := ui.NewTester(v2, 440, 140)
	tt2.SetLocale("zh-Hans")
	tt2.Frame()
	tt2.Frame()
	a2, ok := uiuxSelAccessItem(tt2, ui.RolePopUpButton, "")
	if !ok {
		t.Fatal("未找到 SelectMulti 触发器")
	}
	if a2.Bounds.H != 32 {
		t.Errorf("SelectMulti 两标签触发器高 = %.0f, want 32（含描边，与单选 Select 同高）", a2.Bounds.H)
	}

	// 八标签：必须换行增高（> 1 行：32 + 24）；且最后一个标签文字仍有可见宽度。
	_, v8 := mk(cities)
	tt8 := ui.NewTester(v8, 440, 200)
	tt8.SetLocale("zh-Hans")
	tt8.Frame()
	tt8.Frame()
	a8, ok := uiuxSelAccessItem(tt8, ui.RolePopUpButton, "")
	if !ok {
		t.Fatal("未找到 SelectMulti 触发器")
	}
	if a8.Bounds.H < 44 {
		t.Errorf("8 个标签时触发器高 = %.0f，未换行增高（期望约 56）", a8.Bounds.H)
	}
	// 最后一个标签「重庆」的文本仍要被布局（修复前被压成省略号 / 只剩 ×）。
	// Find 返回 paint 可见区域，宽度过小说明标签坍缩。
	r, ok := tt8.Find("重庆")
	if !ok || r.W < 14 {
		t.Errorf("第 8 个标签「重庆」文本不可读：rect=%+v ok=%v（应≥14px 宽）", r, ok)
	}
}

// TestUIUXSelectMultiDisabledFill 回归 SEL-15：禁用多选的触发器底色应为
// colorBgContainerDisabled（亮色 ≈ #f5f5f5），不再是白底。取触发器空白色块的
// 中心偏右像素做采样（标签在左侧，右侧无文字）。
func TestUIUXSelectMultiDisabledFill(t *testing.T) {
	tags := ui.NewSignalFunc([]string{"北京", "上海"}, slices.Equal)
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(380)).Children(func() {
			ant.SelectMulti(tags, []string{"北京", "上海", "广州"}, ant.Disabled(true))
		})
	}
	tt := ui.NewTester(view, 440, 130)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	a, ok := uiuxSelAccessItem(tt, ui.RolePopUpButton, "")
	if !ok {
		t.Fatal("未找到 SelectMulti 触发器")
	}
	if !a.Disabled {
		t.Fatal("SelectMulti Disabled(true) 后 Access 未报 disabled")
	}
	// 采样点：触发器内部、标签右侧、箭头左侧的空白背景。
	x := int(a.Bounds.X + a.Bounds.W*0.72)
	y := int(a.Bounds.Y + a.Bounds.H/2)
	img := tt.Image()
	r, _, _, _ := img.At(x, y).RGBA()
	if r>>8 >= 252 {
		t.Errorf("禁用多选触发器底色 = #%02x（近白），应为 colorBgContainerDisabled 灰底（≈#f5f5f5）", r>>8)
	}
	// 与同页单选禁用控件一致的灰底（#f5f5f5 = 245）应低于 252。
	if r>>8 < 235 {
		t.Errorf("禁用多选触发器底色 = #%02x，偏暗（期望 ≈#f5f5f5 245）", r>>8)
	}
}

// TestUIUXCascaderReopenShowsSelectedPath 回归 SEL-04：选中叶子后重新打开，
// 浮层应展开到已选路径（第二列可见）；预设 value 时打开亦然。
func TestUIUXCascaderReopenShowsSelectedPath(t *testing.T) {
	nodes := []ant.CascaderNode{
		{Label: "浙江", Children: []ant.CascaderNode{{Label: "杭州"}, {Label: "宁波"}}},
		{Label: "广东", Children: []ant.CascaderNode{{Label: "广州"}}},
	}
	// 1) 交互选中后重开。
	region := ui.NewSignalFunc([]string(nil), slices.Equal)
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(380)).Children(func() {
			ant.Cascader(region, nodes, ant.Placeholder("请选择地区"))
		})
	}
	tt := ui.NewTester(view, 440, 440)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	trigger, ok := uiuxSelAccessItem(tt, ui.RolePopUpButton, "")
	if !ok {
		t.Fatal("未找到 Cascader 触发器")
	}
	tt.ClickAt(trigger.Bounds.Center())
	uiuxSelSettle(tt)
	if err := tt.Click("浙江"); err != nil {
		t.Fatalf("点击浙江失败: %v", err)
	}
	uiuxSelSettle(tt)
	if err := tt.Click("杭州"); err != nil {
		t.Fatalf("点击杭州失败: %v", err)
	}
	uiuxSelSettle(tt)
	if got := region.Get(); !slices.Equal(got, []string{"浙江", "杭州"}) {
		t.Fatalf("选择后 path = %v, want [浙江 杭州]", got)
	}
	if tt.HasText("宁波") {
		t.Fatal("选中叶子后浮层应已关闭（宁波不应可见）")
	}
	// 重新打开：必须显示第二列（宁波是只在第二列出现的条目）。
	trigger, ok = uiuxSelAccessItem(tt, ui.RolePopUpButton, "")
	if !ok {
		t.Fatal("重开后未找到 Cascader 触发器")
	}
	tt.ClickAt(trigger.Bounds.Center())
	uiuxSelSettle(tt)
	if !tt.HasText("宁波") {
		t.Error("重新打开后未展开到已选路径：第二列（宁波）不可见")
	}
	if _, ok := uiuxSelAccessItem(tt, ui.RoleButton, "宁波"); !ok {
		t.Error("重新打开后第二列「宁波」不在可访问树中")
	}

	// 2) 预设 value、首次打开就应展开到已选路径。
	pre := ui.NewSignalFunc([]string{"浙江", "杭州"}, slices.Equal)
	viewPre := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(380)).Children(func() {
			ant.Cascader(pre, nodes, ant.Placeholder("请选择地区"))
		})
	}
	tt2 := ui.NewTester(viewPre, 440, 440)
	tt2.SetLocale("zh-Hans")
	tt2.Frame()
	tt2.Frame()
	tr2, _ := uiuxSelAccessItem(tt2, ui.RolePopUpButton, "")
	tt2.ClickAt(tr2.Bounds.Center())
	uiuxSelSettle(tt2)
	if !tt2.HasText("宁波") {
		t.Error("预设 value 时打开未展开到已选路径：第二列（宁波）不可见")
	}
}

// TestUIUXTreeSelectPopupScrollsInsidePanel 回归 SEL-01：TreeSelect 条目多于
// 面板高度时，可见行必须被面板裁剪（bounds 不越出 Popup）且能用滚轮在面板内
// 滚动到后面的条目（修复前 部门-07/08 直接画到面板外，且无法滚动）。
func TestUIUXTreeSelectPopupScrollsInsidePanel(t *testing.T) {
	var many []ant.TreeNode
	for i := 0; i < 14; i++ {
		many = append(many, ant.TreeNode{Label: fmt.Sprintf("D%02d", i+1), Key: fmt.Sprintf("d%d", i)})
	}
	org := ui.NewSignal("")
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(380)).Children(func() {
			ant.TreeSelect(org, many, ant.Placeholder("选择部门"))
		})
	}
	tt := ui.NewTester(view, 440, 420)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	tr, ok := uiuxSelAccessItem(tt, ui.RolePopUpButton, "")
	if !ok {
		t.Fatal("未找到 TreeSelect 触发器")
	}
	tt.ClickAt(tr.Bounds.Center())
	uiuxSelSettle(tt)

	popup, ok := uiuxSelAccessItem(tt, ui.RolePopup, "")
	if !ok {
		t.Fatal("TreeSelect 打开后未找到 Popup 角色")
	}
	visible := func() map[string]ui.AccessInfo {
		out := map[string]ui.AccessInfo{}
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleTreeItem && a.Bounds.W > 0 && a.Bounds.H > 0 {
				out[a.Name] = a
			}
		}
		return out
	}
	vis := visible()
	if len(vis) == 0 {
		t.Fatal("TreeSelect 打开后没有可见 TreeItem")
	}
	for name, a := range vis {
		r := a.Bounds
		// 允许 1px 取整误差；可见条目必须在 Popup 面板范围内（修复前 D07/D08 越出）。
		if r.X < popup.Bounds.X-1 || r.Y < popup.Bounds.Y-1 ||
			r.X+r.W > popup.Bounds.X+popup.Bounds.W+1 || r.Y+r.H > popup.Bounds.Y+popup.Bounds.H+1 {
			t.Errorf("TreeItem %q bounds=%+v 越出 Popup bounds=%+v（条目画到面板外）", name, r, popup.Bounds)
		}
	}
	first := vis["D01"]
	// 在面板内向下滚轮 160px：首项应移出可见，后面的条目（D07+）应进入可见区。
	tt.Scroll(ui.Point{X: popup.Bounds.X + popup.Bounds.W/2, Y: popup.Bounds.Y + popup.Bounds.H/2}, 0, 160)
	tt.Frame()
	tt.Frame()
	after := visible()
	if a, ok := after["D01"]; ok && a.Bounds.H > 0 && a.Bounds.Y == first.Bounds.Y {
		t.Errorf("面板内滚动后 D01 仍停在原位 y=%.0f：TreeSelect 浮层不能滚动", a.Bounds.Y)
	}
	later := false
	for _, name := range []string{"D07", "D08", "D09", "D10", "D11"} {
		if a, ok := after[name]; ok && a.Bounds.H > 0 {
			later = true
			break
		}
	}
	if !later {
		t.Error("面板内滚动后仍看不到 D07 之后的条目：长列表不可达")
	}
}

// TestUIUXTreeSwitcherDoesNotSelect 回归 SEL-10：点击展开箭头（switcher）只
// 切换展开，不应改动选中绑定 / OnSelect；整行其余区域的点击仍正常选中。
func TestUIUXTreeSwitcherDoesNotSelect(t *testing.T) {
	sel := ui.NewSignal("fe")
	picked := ui.NewSignal("")
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(380)).Children(func() {
			ant.Tree([]ant.TreeNode{
				{Label: "研发中心", Key: "rd", Children: []ant.TreeNode{
					{Label: "前端组", Key: "fe"},
					{Label: "后端组", Key: "be"},
				}},
				{Label: "产品部", Key: "pm"},
			}, ant.TreeDefaultExpand(), ant.TreeSelected(sel), ant.TreeOnSelect(func(k string) { picked.Set(k) }))
		})
	}
	tt := ui.NewTester(view, 440, 220)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	row, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "研发中心")
	if !ok {
		t.Fatal("未找到研发中心 TreeItem")
	}
	// 点击箭头命中区：行左端 switcher 24px 的中点（x=+12）。
	tt.ClickAt(ui.Point{X: row.Bounds.X + 12, Y: row.Bounds.Y + row.Bounds.H/2})
	tt.Frame()
	tt.Frame()
	if sel.Get() != "fe" {
		t.Errorf("点击展开箭头后选中变了: sel=%q, want fe（arrow 只应切换展开）", sel.Get())
	}
	if picked.Get() != "" {
		t.Errorf("点击展开箭头触发了 TreeOnSelect(%q)", picked.Get())
	}
	if tt.HasText("前端组") {
		t.Error("点击研发中心箭头后分支未折叠（前端组仍可见）")
	}
	// 行主体点击（产品部是叶子，行中心在标题 / 空白命中区）仍应选中。
	leaf, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "产品部")
	if !ok {
		t.Fatal("未找到产品部 TreeItem")
	}
	tt.ClickAt(leaf.Bounds.Center())
	tt.Frame()
	tt.Frame()
	if sel.Get() != "pm" || picked.Get() != "pm" {
		t.Errorf("点击 Tree 行主体后 sel=%q picked=%q, want pm/pm", sel.Get(), picked.Get())
	}
}

// TestUIUXDropdownMenuRolesAndHeight 回归 SEL-07 / SEL-09：
//   - 菜单项高 32（antd 6.7.2 controlHeight；原先 24）；
//   - 菜单与项具有 RoleMenu / RoleMenuItem 语义；
//   - 禁用项 Access disabled=true 且不可聚焦（原先 disabled=false、focusable=true）。
func TestUIUXDropdownMenuRolesAndHeight(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(380)).Children(func() {
			ant.Dropdown("更多操作", []ant.MenuItem{
				{Label: "编辑"},
				{Label: "复制"},
				{Separator: true},
				{Label: "归档", Disabled: true},
				{Label: "删除", Danger: true},
			})
		})
	}
	tt := ui.NewTester(view, 440, 420)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	btn, ok := uiuxSelAccessItem(tt, ui.RoleButton, "更多操作")
	if !ok {
		t.Fatal("未找到 Dropdown 触发器")
	}
	tt.MoveTo(btn.Bounds.Center()) // 默认 hover 触发
	uiuxSelSettle(tt)

	if _, ok := uiuxSelAccessItem(tt, ui.RoleMenu, ""); !ok {
		t.Error("打开后的菜单容器缺少 RoleMenu 语义")
	}
	edit, ok := uiuxSelAccessItem(tt, ui.RoleMenuItem, "编辑")
	if !ok {
		t.Fatal("菜单项「编辑」不是 RoleMenuItem")
	}
	if edit.Bounds.H != 32 {
		t.Errorf("Dropdown 菜单项高 = %.0f, want 32（antd 6.7.2）", edit.Bounds.H)
	}
	disabled, ok := uiuxSelAccessItem(tt, ui.RoleMenuItem, "归档")
	if !ok {
		t.Fatal("禁用项「归档」不是 RoleMenuItem")
	}
	if !disabled.Disabled {
		t.Error("禁用菜单项 Access disabled=false，应暴露 disabled 语义")
	}
	if disabled.Focusable {
		t.Error("禁用菜单项仍可聚焦（应 focusable=false）")
	}
	if _, ok := uiuxSelAccessItem(tt, ui.RoleMenuItem, "删除"); !ok {
		t.Error("危险项「删除」缺少 RoleMenuItem")
	}
}

// TestUIUXTreeAriaSelectedAndKeyboard 回归 SEL-11 / SEL-12：Tree 的选中项要暴露
// aria-selected，方向键（TreeBase.List.Select）要能展开、移动、收起。
func TestUIUXTreeAriaSelectedAndKeyboard(t *testing.T) {
	sel := ui.NewSignal("rd")
	picked := ui.NewSignal("")
	nodes := []ant.TreeNode{
		{Label: "研发中心", Key: "rd", Children: []ant.TreeNode{
			{Label: "前端组", Key: "fe"},
			{Label: "后端组", Key: "be"},
		}},
		{Label: "产品部", Key: "pm"},
	}
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(380)).Children(func() {
			ant.Tree(nodes, ant.TreeSelected(sel), ant.TreeOnSelect(func(k string) { picked.Set(k) }))
		})
	}
	tt := ui.NewTester(view, 440, 240)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	chosen, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "研发中心")
	if !ok {
		t.Fatal("未找到研发中心 TreeItem")
	}
	if !chosen.Selected {
		t.Error("SEL-11: TreeItem 研发中心 Selected=false，选中态未暴露给无障碍树")
	}
	if other, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "前端组"); ok && other.Selected {
		t.Error("未选中的前端组被暴露为 Selected")
	}

	// 键盘：Tab 进入树（一个焦点站）→ Right 展开 → Right 进首个子节点 →
	// Down 到兄弟节点 → Left 回到父级 → Left 折叠。
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("前端组") {
		t.Fatal("SEL-12: 树聚焦后 Right 未展开所选分支")
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	tt.Frame()
	if got := sel.Get(); got != "fe" {
		t.Errorf("Right 进入子节点后 selected=%q, want fe", got)
	}
	if picked.Get() != "fe" {
		t.Errorf("键盘移动选中后 TreeOnSelect 得到 %q, want fe", picked.Get())
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Frame()
	if got := sel.Get(); got != "be" {
		t.Errorf("Down 后 selected=%q, want be", got)
	}
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	tt.Frame()
	if got := sel.Get(); got != "rd" {
		t.Errorf("Left 从子节点回父级后 selected=%q, want rd", got)
	}
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	tt.Frame()
	if tt.HasText("前端组") {
		t.Error("对已选分支再次 Left 未折叠（前端组仍可见）")
	}
	// 点击行仍能选中，并把 Selected 移到新行。
	leaf, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "产品部")
	if !ok {
		t.Fatal("未找到产品部 TreeItem")
	}
	tt.ClickAt(leaf.Bounds.Center())
	tt.Frame()
	tt.Frame()
	if sel.Get() != "pm" || picked.Get() != "pm" {
		t.Errorf("点击行后 sel=%q picked=%q, want pm/pm", sel.Get(), picked.Get())
	}
	if pm, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "产品部"); !ok || !pm.Selected {
		t.Errorf("点击后产品部 TreeItem Selected=%v ok=%v, want true", pm.Selected, ok)
	}
}

// TestUIUXTreeSelectKeyboardAndParentSelect 回归 SEL-12 / SEL-21：TreeSelect 的
// 父分支可点击选中；键盘 Tab 进树后 ↑↓ 只移动高亮、Enter 提交并收起；switcher
// 只展开、不改选中。
func TestUIUXTreeSelectKeyboardAndParentSelect(t *testing.T) {
	nodes := []ant.TreeNode{
		{Label: "研发部", Key: "rd", Children: []ant.TreeNode{
			{Label: "前端组", Key: "fe"},
			{Label: "后端组", Key: "be"},
		}},
		{Label: "产品部", Key: "pm"},
	}
	newTester := func(org *ui.Signal[string], fired *int) *ui.Tester {
		view := func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(380)).Children(func() {
				ant.TreeSelect(org, nodes, ant.Placeholder("选择部门"), ant.OnChange(func() { *fired++ }))
			})
		}
		tt := ui.NewTester(view, 440, 380)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		tr, ok := uiuxSelAccessItem(tt, ui.RolePopUpButton, "")
		if !ok {
			t.Fatal("未找到 TreeSelect 触发器")
		}
		tt.ClickAt(tr.Bounds.Center())
		uiuxSelSettle(tt)
		return tt
	}
	// A. 键盘：Tab 进树，↓ 只移动高亮（selected 不变、浮层不关），Enter 提交并关闭。
	org, fired := ui.NewSignal(""), 0
	tt := newTester(org, &fired)
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Frame()
	if org.Get() != "" {
		t.Errorf("SEL-12: 方向键移动高亮不应立即提交 selected（got %q）", org.Get())
	}
	if _, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "研发部"); !ok {
		t.Fatal("方向键移动后浮层不应收起")
	}
	if hl, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "研发部"); !ok || !hl.Selected {
		t.Errorf("↓ 后高亮行研发部 TreeItem Selected=%v ok=%v, want true", hl.Selected, ok)
	}
	tt.Key(0, ui.KeyEnter)
	uiuxSelSettle(tt)
	if org.Get() != "rd" {
		t.Errorf("Enter 后提交 selected=%q, want rd", org.Get())
	}
	if fired != 1 {
		t.Errorf("Enter 提交后 OnChange 触发 %d 次, want 1", fired)
	}
	if _, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "研发部"); ok {
		t.Error("Enter 提交后浮层未收起")
	}

	// B. 点击父分支标题行 = 选中并收起（antd 默认父分支可选）。
	org2, fired2 := ui.NewSignal(""), 0
	tt2 := newTester(org2, &fired2)
	branch, ok := uiuxSelAccessItem(tt2, ui.RoleTreeItem, "研发部")
	if !ok {
		t.Fatal("未找到分支行研发部")
	}
	tt2.ClickAt(branch.Bounds.Center())
	uiuxSelSettle(tt2)
	if org2.Get() != "rd" || fired2 != 1 {
		t.Errorf("SEL-21: 点击父分支后 selected=%q fired=%d, want rd/1", org2.Get(), fired2)
	}
	if _, ok := uiuxSelAccessItem(tt2, ui.RoleTreeItem, "研发部"); ok {
		t.Error("点击父分支选中后浮层未收起")
	}

	// C. 点 switcher 箭头只展开、不改选中、不收起；随后点叶子提交。
	org3, fired3 := ui.NewSignal(""), 0
	tt3 := newTester(org3, &fired3)
	row, ok := uiuxSelAccessItem(tt3, ui.RoleTreeItem, "研发部")
	if !ok {
		t.Fatal("未找到分支行研发部")
	}
	tt3.ClickAt(ui.Point{X: row.Bounds.X + 12, Y: row.Bounds.Y + row.Bounds.H/2})
	uiuxSelSettle(tt3)
	if !tt3.HasText("前端组") {
		t.Fatal("点击 switcher 箭头未展开子节点")
	}
	if org3.Get() != "" || fired3 != 0 {
		t.Errorf("点 switcher 不应改选中：selected=%q fired=%d", org3.Get(), fired3)
	}
	leaf, ok := uiuxSelAccessItem(tt3, ui.RoleTreeItem, "前端组")
	if !ok {
		t.Fatal("展开后未找到叶子行前端组")
	}
	tt3.ClickAt(leaf.Bounds.Center())
	uiuxSelSettle(tt3)
	if org3.Get() != "fe" || fired3 != 1 {
		t.Errorf("展开后点叶子 selected=%q fired=%d, want fe/1", org3.Get(), fired3)
	}
	if tt3.HasText("后端组") {
		t.Error("点叶子选中后浮层未收起")
	}
}

// TestUIUXCascaderColumnMetrics 回归 SEL-19：antd 6.7.2 Cascader 的列最小宽 111、
// 固定高 180、面板 2 列 224 宽；第二列相对第一列右移 111（含 1px 分隔线）。
func TestUIUXCascaderColumnMetrics(t *testing.T) {
	region := ui.NewSignalFunc([]string(nil), slices.Equal)
	nodes := []ant.CascaderNode{
		{Label: "浙江", Children: []ant.CascaderNode{{Label: "杭州"}, {Label: "宁波"}}},
		{Label: "广东", Children: []ant.CascaderNode{{Label: "广州"}}},
	}
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(380)).Children(func() {
			ant.Cascader(region, nodes, ant.Placeholder("请选择地区"))
		})
	}
	tt := ui.NewTester(view, 440, 440)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	tr, ok := uiuxSelAccessItem(tt, ui.RolePopUpButton, "")
	if !ok {
		t.Fatal("未找到 Cascader 触发器")
	}
	tt.ClickAt(tr.Bounds.Center())
	uiuxSelSettle(tt)
	popup, ok := uiuxSelAccessItem(tt, ui.RolePopup, "")
	if !ok {
		t.Fatal("未找到 Cascader Popup")
	}
	if popup.Bounds.H < 180 || popup.Bounds.H > 186 {
		t.Errorf("Cascader 拆开一列时面板高 = %.0f, want ≈182（列固定高 180 + 2px 边框）", popup.Bounds.H)
	}
	first, ok := uiuxSelAccessItem(tt, ui.RoleButton, "浙江")
	if !ok {
		t.Fatal("未找到第一列条目浙江")
	}
	if first.Bounds.W < 100 || first.Bounds.W > 106 {
		t.Errorf("Cascader 列宽 = %.0f（条目宽）, want ≈103（列 111 - 2×4 padding）", first.Bounds.W)
	}
	tt.ClickAt(first.Bounds.Center())
	uiuxSelSettle(tt)
	second, ok := uiuxSelAccessItem(tt, ui.RoleButton, "杭州")
	if !ok {
		t.Fatal("下钻后未找到第二列条目杭州")
	}
	if dx := second.Bounds.X - first.Bounds.X; dx < 110 || dx > 112 {
		t.Errorf("第二列条目相对第一列右移 %.0f, want 111（列宽 111）", dx)
	}
	if popup2, ok := uiuxSelAccessItem(tt, ui.RolePopup, ""); ok {
		if popup2.Bounds.W < 224 || popup2.Bounds.W > 230 {
			t.Errorf("两列面板宽 = %.0f, want ≈224（2×111 + 2px 边框）", popup2.Bounds.W)
		}
	}
}

// TestUIUXCascaderKeyboardNavigation 回归 SEL-12：Cascader 触发器聚焦后
// ↓ 打开并高亮首项，→ 下钻分支、↑↓ 在当前列移动、← 回上一列，Enter 提交叶子。
func TestUIUXCascaderKeyboardNavigation(t *testing.T) {
	path := ui.NewSignalFunc([]string(nil), slices.Equal)
	nodes := []ant.CascaderNode{
		{Label: "浙江", Children: []ant.CascaderNode{{Label: "杭州"}, {Label: "宁波"}}},
		{Label: "广东", Children: []ant.CascaderNode{{Label: "广州"}}},
		{Label: "四川", Children: []ant.CascaderNode{{Label: "成都"}}},
	}
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(380)).Children(func() {
			ant.Cascader(path, nodes, ant.Placeholder("请选择地区"))
		})
	}
	tt := ui.NewTester(view, 440, 440)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	// 触发器是唯一焦点站：Tab 聚焦它。
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	// ↓ 打开浮层并高亮第一列首项（浙江）；→ 进入浙江的下一列（杭州）；
	// ↓ 到宁波；Enter 提交 浙江 / 宁波 并收起。
	tt.Key(0, ui.KeyDown)
	uiuxSelSettle(tt)
	if !tt.HasText("浙江") {
		t.Fatal("↓ 未打开 Cascader 浮层")
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("杭州") {
		t.Fatal("→ 未下钻高亮分支浙江")
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	uiuxSelSettle(tt)
	if got := path.Peek(); !slices.Equal(got, []string{"浙江", "宁波"}) {
		t.Errorf("键盘选中 path = %v, want [浙江 宁波]", got)
	}
	if _, ok := uiuxSelAccessItem(tt, ui.RolePopup, ""); ok {
		t.Error("Enter 提交叶子后浮层未收起")
	}
	// 再次 ↓（重开并恢复已选路径）→ ← 回浙江列 → ↓ 到广东 → → 进广州 → Enter。
	tt.Key(0, ui.KeyDown)
	uiuxSelSettle(tt)
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	uiuxSelSettle(tt)
	if got := path.Peek(); !slices.Equal(got, []string{"广东", "广州"}) {
		t.Errorf("第二次键盘选择 path = %v, want [广东 广州]", got)
	}
	if _, ok := uiuxSelAccessItem(tt, ui.RolePopup, ""); ok {
		t.Error("第二次 Enter 提交后浮层未收起")
	}
}

// TestUIUXAccessibleNamesClean 回归 SEL-23：AllowClear 的选中值触发器，其可访问名
// 只应是当前值（显式 AriaLabel 时仍用 AriaLabel），不再拼上子元素清除按钮的
// 「清空选择」。
func TestUIUXAccessibleNamesClean(t *testing.T) {
	// Select
	city := ui.NewSignal("上海")
	t1 := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(360)).Children(func() {
			ant.Select(city, []string{"北京", "上海"}, ant.AllowClear())
		})
	}, 400, 100)
	t1.SetLocale("zh-Hans")
	t1.Frame()
	t1.Frame()
	if a, ok := uiuxSelAccessItem(t1, ui.RolePopUpButton, ""); !ok || a.Name != "上海" {
		t.Errorf("Select 可访问名 = %q ok=%v, want 上海（不应含清空选择）", a.Name, ok)
	}
	// 显式 AriaLabel 仍生效
	city2 := ui.NewSignal("上海")
	t2 := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(360)).Children(func() {
			ant.Select(city2, []string{"北京", "上海"}, ant.AllowClear(), ant.AriaLabel("城市"))
		})
	}, 400, 100)
	t2.SetLocale("zh-Hans")
	t2.Frame()
	t2.Frame()
	if a, ok := uiuxSelAccessItem(t2, ui.RolePopUpButton, ""); !ok || a.Name != "城市" {
		t.Errorf("Select AriaLabel 后可访问名 = %q ok=%v, want 城市", a.Name, ok)
	}
	// Cascader
	reg := ui.NewSignalFunc([]string{"浙江", "杭州"}, slices.Equal)
	t3 := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(360)).Children(func() {
			ant.Cascader(reg, []ant.CascaderNode{{Label: "浙江", Children: []ant.CascaderNode{{Label: "杭州"}}}}, ant.AllowClear())
		})
	}, 400, 100)
	t3.SetLocale("zh-Hans")
	t3.Frame()
	t3.Frame()
	if a, ok := uiuxSelAccessItem(t3, ui.RolePopUpButton, ""); !ok || a.Name != "浙江 / 杭州" {
		t.Errorf("Cascader 可访问名 = %q ok=%v, want 浙江 / 杭州", a.Name, ok)
	}
	// TreeSelect
	org := ui.NewSignal("fe")
	t4 := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(360)).Children(func() {
			ant.TreeSelect(org, []ant.TreeNode{{Label: "研发部", Key: "rd", Children: []ant.TreeNode{{Label: "前端组", Key: "fe"}}}}, ant.AllowClear())
		})
	}, 400, 100)
	t4.SetLocale("zh-Hans")
	t4.Frame()
	t4.Frame()
	if a, ok := uiuxSelAccessItem(t4, ui.RolePopUpButton, ""); !ok || a.Name != "前端组" {
		t.Errorf("TreeSelect 可访问名 = %q ok=%v, want 前端组", a.Name, ok)
	}
}
