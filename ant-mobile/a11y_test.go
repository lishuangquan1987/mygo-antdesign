package antmobile

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// Checkbox 暴露 checkbox 角色、checked 状态与键盘 Space/Enter 切换。
func TestA11yCheckboxStateAndKeyboard(t *testing.T) {
	agree := ui.NewSignal(false)
	view := func() { Checkbox(agree, "同意协议") }
	tt := ui.NewTester(view, 300, 80)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleCheckBox, "同意协议")
	if !ok {
		t.Fatalf("应存在名为「同意协议」的 checkbox；AccessAll=%+v", tt.AccessAll())
	}
	if info.Checked || !info.Focusable {
		t.Errorf("初始 checkbox checked=%v focusable=%v, want false/true", info.Checked, info.Focusable)
	}
	if err := tt.Focus("同意协议"); err != nil {
		t.Fatalf("应可聚焦: %v", err)
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if !agree.Get() {
		t.Fatal("Space 应切换 Checkbox 为选中")
	}
	info, _ = tt.AccessByRole(ui.RoleCheckBox, "同意协议")
	if !info.Checked {
		t.Error("切换后 Access 树应暴露 checked=true")
	}
}

// Radio 暴露 radio 角色与实时 checked；同一组只能选中一项。
func TestA11yRadioStateAndKeyboard(t *testing.T) {
	val := ui.NewSignal(0)
	view := func() {
		RadioGroup(val, []string{"甲", "乙", "丙"})
	}
	tt := ui.NewTester(view, 300, 150)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleRadioGroup, ""); !ok {
		t.Error("RadioGroup 应暴露 radiogroup 角色")
	}
	info, ok := tt.AccessByRole(ui.RoleRadio, "甲")
	if !ok || !info.Checked {
		t.Fatalf("甲应为 checked radio: ok=%v info=%+v", ok, info)
	}
	if err := tt.Focus("乙"); err != nil {
		t.Fatalf("乙应可聚焦: %v", err)
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if val.Get() != 1 {
		t.Fatalf("Space 后 val=%d, want 1", val.Get())
	}
	yi, _ := tt.AccessByRole(ui.RoleRadio, "乙")
	if !yi.Checked {
		t.Error("乙的 Access checked 应为 true")
	}
	if jia, _ := tt.AccessByRole(ui.RoleRadio, "甲"); jia.Checked {
		t.Error("单选组中甲不应仍为 checked")
	}
}

// Switch 暴露 switch 角色与 checked；默认名随状态切换为「已开启/已关闭」。
func TestA11ySwitchState(t *testing.T) {
	on := ui.NewSignal(false)
	view := func() { Switch(on) }
	tt := ui.NewTester(view, 150, 80)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleSwitch, "已关闭")
	if !ok {
		t.Fatalf("初始应有名为「已关闭」的 switch；AccessAll=%+v", tt.AccessAll())
	}
	if info.Checked || !info.Focusable {
		t.Errorf("初始 switch checked=%v focusable=%v, want false/true", info.Checked, info.Focusable)
	}
	if err := tt.Focus("已关闭"); err != nil {
		t.Fatalf("应可聚焦: %v", err)
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if !on.Get() {
		t.Fatal("Space 应开启 Switch")
	}
	info, ok = tt.AccessByRole(ui.RoleSwitch, "已开启")
	if !ok || !info.Checked {
		t.Errorf("开启后应有 checked 的「已开启」switch: ok=%v info=%+v", ok, info)
	}
}

// CheckList 行暴露 checkbox 角色、checked 与键盘切换。
func TestA11yCheckListStateAndKeyboard(t *testing.T) {
	sel := ui.NewSet(0)
	view := func() {
		CheckList(sel, []string{"甲", "乙"})
	}
	tt := ui.NewTester(view, 300, 150)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleCheckBox, "甲")
	if !ok || !info.Checked {
		t.Fatalf("甲应为 checked checkbox: ok=%v info=%+v", ok, info)
	}
	if err := tt.Focus("甲"); err != nil {
		t.Fatalf("甲应可聚焦: %v", err)
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if sel.Len() != 0 {
		t.Fatalf("Space 应取消选中甲，sel=%v", sel.Keys())
	}
	yi, _ := tt.AccessByRole(ui.RoleCheckBox, "甲")
	if yi.Checked {
		t.Error("取消后甲 Access checked 应为 false")
	}
}

// Selector 暴露 list/listitem 与实时 selected；点击新项后选中状态迁移。
func TestA11ySelectorSelectedState(t *testing.T) {
	cur := ui.NewSignal(0)
	view := func() {
		Selector(cur, []string{"甲", "乙"})
	}
	tt := ui.NewTester(view, 300, 120)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleList, ""); !ok {
		t.Error("Selector 应暴露 list 角色")
	}
	jia, ok := tt.AccessByRole(ui.RoleListItem, "甲")
	if !ok || !jia.Selected || !jia.Focusable {
		t.Fatalf("甲应为 selected listitem: ok=%v info=%+v", ok, jia)
	}
	if err := tt.Click("乙"); err != nil {
		t.Fatalf("点击乙失败: %v", err)
	}
	tt.Frame()
	yi, _ := tt.AccessByRole(ui.RoleListItem, "乙")
	jia2, _ := tt.AccessByRole(ui.RoleListItem, "甲")
	if !yi.Selected || jia2.Selected {
		t.Errorf("点击乙后 selected 应迁移: 甲=%v 乙=%v", jia2.Selected, yi.Selected)
	}
}

// SelectorMulti 默认即多选（不再依赖调用方记得传 SelectorMultiple(true)）。
func TestSelectorMultiDefaultsMultiple(t *testing.T) {
	sel := ui.NewSet[int]()
	view := func() {
		SelectorMulti(sel, []string{"A", "B", "C"})
	}
	tt := ui.NewTester(view, 300, 120)
	tt.Frame()
	for _, s := range []string{"A", "B"} {
		if err := tt.Click(s); err != nil {
			t.Fatalf("点击 %s 失败: %v", s, err)
		}
	}
	if sel.Len() != 2 || !sel.Has(0) || !sel.Has(1) {
		t.Errorf("SelectorMulti 默认应保留 {0,1}，得到 %v", sel.Keys())
	}
}

// 可点击 List 行暴露 button 语义并支持 Enter / Space 激活。
func TestA11yListRowKeyboard(t *testing.T) {
	clicks := 0
	view := func() {
		List([]ListItem{
			{Title: "订单详情", Extra: "查看", OnClick: func() { clicks++ }},
			{Title: "禁用行", Disabled: true, OnClick: func() { clicks += 10 }},
		})
	}
	tt := ui.NewTester(view, 360, 150)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleButton, "订单详情")
	if !ok || !info.Focusable {
		t.Fatalf("可点击行应为可聚焦 button: ok=%v info=%+v", ok, info)
	}
	if err := tt.Focus("订单详情"); err != nil {
		t.Fatalf("聚焦行失败: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if clicks != 2 {
		t.Errorf("Enter/Space 应各触发一次 OnClick: clicks=%d", clicks)
	}
}

// NavBar 返回区具备 button 语义并支持键盘激活。
func TestA11yNavBarBackKeyboard(t *testing.T) {
	backed := 0
	view := func() {
		NavBar("订单详情", NavBarBack(true), NavBarBackText("返回"), NavBarOnBack(func() { backed++ }))
	}
	tt := ui.NewTester(view, 360, 100)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleButton, "返回")
	if !ok || !info.Focusable {
		t.Fatalf("返回区应为可聚焦 button: ok=%v info=%+v", ok, info)
	}
	if err := tt.Focus("返回"); err != nil {
		t.Fatalf("聚焦返回失败: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	if backed != 1 {
		t.Errorf("Enter 应触发 NavBarOnBack 一次: backed=%d", backed)
	}
}

// 可点击 Card 暴露 button 语义并支持键盘 Enter / Space。
func TestA11yCardKeyboard(t *testing.T) {
	clicks := 0
	view := func() {
		Card(func() { ui.Text("卡片正文") },
			CardTitle("订单卡片"),
			CardOnClick(func() { clicks++ }),
		)
	}
	tt := ui.NewTester(view, 320, 180)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleButton, "订单卡片")
	if !ok || !info.Focusable {
		t.Fatalf("可点击卡片应为可聚焦 button: ok=%v info=%+v", ok, info)
	}
	if err := tt.Focus("订单卡片"); err != nil {
		t.Fatalf("聚焦卡片失败: %v", err)
	}
	tt.Key(0, ui.KeySpace)
	if clicks != 1 {
		t.Errorf("Space 应触发 CardOnClick 一次: clicks=%d", clicks)
	}
}

// StepsOnChange 此前是死 API：配置被保存但从未调用。提供回调时步骤应可
// 点击 / 键盘激活，横纵两种布局都生效（受控 current 由调用方在回调里更新）。
func TestA11yStepsOnChange(t *testing.T) {
	cur := ui.NewSignal(0)
	var got []int
	onChange := func(i int) {
		got = append(got, i)
		cur.Set(i)
	}
	view := func() {
		ui.Column().Children(func() {
			Steps(cur, []Step{{Title: "填写"}, {Title: "确认"}, {Title: "完成"}}, StepsOnChange(onChange))
			Steps(cur, []Step{{Title: "纵向甲"}, {Title: "纵向乙"}}, StepsVertical(true), StepsOnChange(onChange))
		})
	}
	tt := ui.NewTester(view, 320, 240)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleButton, "完成")
	if !ok || !info.Focusable {
		t.Fatalf("可点击步骤应为可聚焦 button: ok=%v info=%+v", ok, info)
	}
	if err := tt.Click("完成"); err != nil {
		t.Fatalf("点击步骤失败: %v", err)
	}
	if cur.Get() != 2 || len(got) == 0 || got[len(got)-1] != 2 {
		t.Fatalf("点击步骤未触发 StepsOnChange / 更新 current: cur=%d got=%v", cur.Get(), got)
	}
	if err := tt.Focus("纵向乙"); err != nil {
		t.Fatalf("聚焦纵向步骤失败: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	if cur.Get() != 1 || len(got) < 2 || got[len(got)-1] != 1 {
		t.Fatalf("纵向步骤 Enter 未触发 onChange: cur=%d got=%v", cur.Get(), got)
	}
}
