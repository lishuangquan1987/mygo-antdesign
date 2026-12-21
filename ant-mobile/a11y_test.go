package antmobile

import (
	"testing"
	"time"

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

// Dialog / Modal / ActionSheet 的弹层内容应暴露 dialog 语义与标题朗读名，
// 正文作为 description；ActionSheet 动作项补朗读名 / 描述与禁用态。
func TestDialogModalActionSheetA11yRoles(t *testing.T) {
	t.Run("Dialog", func(t *testing.T) {
		open := ui.NewSignal(true)
		view := func() {
			Dialog(open, "确认", DialogContent("继续吗？"), DialogOnCancel(func() {}))
		}
		tt := ui.NewTester(view, 390, 400)
		tt.Frame()
		info, ok := tt.AccessByRole(ui.RoleDialog, "确认")
		if !ok {
			t.Fatalf("Dialog 应暴露名为标题的 dialog：AccessAll=%+v", tt.AccessAll())
		}
		if info.Description != "继续吗？" {
			t.Errorf("Dialog description = %q，期望正文「继续吗？」", info.Description)
		}
		if err := tt.Click(loc().Cancel); err != nil {
			t.Fatalf("点击取消失败: %v", err)
		}
		if open.Get() {
			t.Error("取消后 Dialog 应关闭")
		}
	})
	t.Run("Modal", func(t *testing.T) {
		open := ui.NewSignal(true)
		view := func() {
			Modal(open, "选择操作", ModalContent("正文说明"),
				ModalCancelText("取消"), ModalOnCancel(func() {}))
		}
		tt := ui.NewTester(view, 390, 500)
		tt.Frame()
		info, ok := tt.AccessByRole(ui.RoleDialog, "选择操作")
		if !ok {
			t.Fatalf("Modal 应暴露名为标题的 dialog：AccessAll=%+v", tt.AccessAll())
		}
		if info.Description != "正文说明" {
			t.Errorf("Modal description = %q，期望「正文说明」", info.Description)
		}
		if err := tt.Click("取消"); err != nil {
			t.Fatalf("点击取消失败: %v", err)
		}
		tt.Frame()
		if open.Get() {
			t.Error("取消后 Modal 应关闭")
		}
	})
	t.Run("ActionSheet", func(t *testing.T) {
		open := ui.NewSignal(true)
		view := func() {
			ActionSheet(open, []ActionSheetAction{
				{Text: "拍照", Description: "调用相机", Key: func() {}},
				{Text: "删除", Danger: true, Key: func() {}},
				{Text: "禁用项", Disabled: true, Key: func() {}},
			}, ActionSheetExtra("请选择操作"))
		}
		tt := ui.NewTester(view, 390, 500)
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleDialog, "请选择操作"); !ok {
			t.Fatalf("ActionSheet 应暴露名为 extra 的 dialog：AccessAll=%+v", tt.AccessAll())
		}
		camera, ok := tt.AccessByRole(ui.RoleButton, "拍照")
		if !ok {
			t.Fatalf("拍照动作应为带朗读名的 button：AccessAll=%+v", tt.AccessAll())
		}
		if camera.Description != "调用相机" {
			t.Errorf("拍照动作 description = %q，期望「调用相机」", camera.Description)
		}
		disabled, ok := tt.AccessByRole(ui.RoleButton, "禁用项")
		if !ok || !disabled.Disabled {
			t.Errorf("禁用动作应暴露 disabled：ok=%v info=%+v", ok, disabled)
		}
	})
}

// Esc 关闭 Dialog / Modal（走取消回调）与 ActionSheet（走 onClose），
// 不要求焦点先落在某个按钮上。
func TestOverlayEscapeClosesDialogs(t *testing.T) {
	t.Run("Dialog", func(t *testing.T) {
		open := ui.NewSignal(true)
		cancelled := 0
		view := func() {
			Dialog(open, "确认", DialogContent("继续吗？"), DialogOnCancel(func() { cancelled++ }))
		}
		tt := ui.NewTester(view, 390, 400)
		tt.Frame()
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if open.Get() || cancelled != 1 {
			t.Fatalf("Esc 应关闭 Dialog 并触发取消一次: open=%v cancelled=%d", open.Get(), cancelled)
		}
	})
	t.Run("Modal", func(t *testing.T) {
		open := ui.NewSignal(true)
		cancelled := 0
		view := func() {
			Modal(open, "选择操作", ModalContent("正文"), ModalCancelText("取消"),
				ModalOnCancel(func() { cancelled++ }))
		}
		tt := ui.NewTester(view, 390, 500)
		tt.Frame()
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if open.Get() || cancelled != 1 {
			t.Fatalf("Esc 应关闭 Modal 并触发取消一次: open=%v cancelled=%d", open.Get(), cancelled)
		}
	})
	t.Run("ActionSheet", func(t *testing.T) {
		open := ui.NewSignal(true)
		closed := 0
		view := func() {
			ActionSheet(open, []ActionSheetAction{{Text: "拍照", Key: func() {}}},
				ActionSheetExtra("请选择操作"), ActionSheetOnClose(func() { closed++ }))
		}
		tt := ui.NewTester(view, 390, 500)
		tt.Frame()
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if open.Get() || closed != 1 {
			t.Fatalf("Esc 应关闭 ActionSheet 并触发 OnClose 一次: open=%v closed=%d", open.Get(), closed)
		}
	})
}

// Segmented：组暴露 tablist + 朗读名；每项 tab 带 label / selected，方向键
// 循环切换（Home/End 首尾），切换后焦点跟随；点击路径不变。
func TestSegmentedA11yKeyboard(t *testing.T) {
	cur := ui.NewSignal(0)
	changed := -1
	view := func() {
		Segmented(cur, []string{"日", "周", "月"},
			SegmentedAriaLabel("周期"),
			SegmentedOnChange(func(i int) { changed = i }),
		)
	}
	tt := ui.NewTester(view, 320, 80)
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleTabList, "周期"); !ok {
		t.Errorf("Segmented 组应暴露带朗读名的 tablist：ok=%v info=%+v", ok, info)
	}
	info, ok := tt.AccessByRole(ui.RoleTab, "日")
	if !ok || !info.Selected || !info.Focusable {
		t.Fatalf("日应为 selected tab：ok=%v info=%+v", ok, info)
	}
	if err := tt.Focus("日"); err != nil {
		t.Fatalf("聚焦日失败: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if cur.Get() != 1 || changed != 1 {
		t.Fatalf("Right 应切到周：cur=%d changed=%d", cur.Get(), changed)
	}
	if info, ok := tt.AccessByRole(ui.RoleTab, "周"); !ok || !info.Selected {
		t.Errorf("周应变为 selected：ok=%v info=%+v", ok, info)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if cur.Get() != 2 {
		t.Fatalf("End 应到月：cur=%d", cur.Get())
	}
	tt.Key(0, ui.KeyRight) // 末尾右移循环回首个
	tt.Frame()
	if cur.Get() != 0 || !tt.HasText("日") {
		t.Fatalf("末尾 Right 应循环回日：cur=%d", cur.Get())
	}
	tt.Key(0, ui.KeyLeft) // 首个左移循环到末尾
	tt.Frame()
	if cur.Get() != 2 {
		t.Fatalf("首个 Left 应循环到月：cur=%d", cur.Get())
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if cur.Get() != 0 {
		t.Fatalf("Home 应回日：cur=%d", cur.Get())
	}
	if err := tt.Click("月"); err != nil {
		t.Fatalf("点击月失败: %v", err)
	}
	tt.Frame()
	if cur.Get() != 2 || changed != 2 {
		t.Errorf("点击月后 cur=%d changed=%d，期望 2/2", cur.Get(), changed)
	}
}

// TabBar：每个导航项以标题为朗读名并暴露 selected 语义；点击后选中态迁移。
func TestTabBarA11ySelection(t *testing.T) {
	cur := ui.NewSignal(0)
	changed := -1
	view := func() {
		TabBar(cur, []TabBarItem{
			{Title: "首页", Icon: func() { Icon(IconAppOutline, IconSizeDIP(22)) }},
			{Title: "我的", Icon: func() { Icon(IconUserOutline, IconSizeDIP(22)) }, Badge: "3"},
			{Title: "设置"},
		}, TabBarOnChange(func(i int) { changed = i }))
	}
	tt := ui.NewTester(view, 390, 90)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleButton, "首页")
	if !ok || !info.Selected || !info.Focusable {
		t.Fatalf("首页应为 selected button：ok=%v info=%+v", ok, info)
	}
	if err := tt.Click("我的"); err != nil {
		t.Fatalf("点击我的失败: %v", err)
	}
	tt.Frame()
	if cur.Get() != 1 || changed != 1 {
		t.Fatalf("点击我的应选中 1：cur=%d changed=%d", cur.Get(), changed)
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, "我的"); !ok || !info.Selected {
		t.Errorf("我的选中后应 Selected：ok=%v info=%+v", ok, info)
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, "首页"); ok && info.Selected {
		t.Error("首页取消选中后 Selected 仍为 true")
	}
}

// PageIndicator：作为 status live region 暴露当前页码朗读文案，随 page 信号更新。
func TestPageIndicatorA11yStatus(t *testing.T) {
	page := ui.NewSignal(2)
	view := func() { PageIndicator(page, 5) }
	tt := ui.NewTester(view, 160, 60)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleStatus, "第 3 / 5 页")
	if !ok {
		t.Fatalf("PageIndicator 应暴露当前页码 status：AccessAll=%+v", tt.AccessAll())
	}
	if info.Role != ui.RoleStatus {
		t.Errorf("PageIndicator role = %v，期望 RoleStatus", info.Role)
	}
	page.Set(4)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleStatus, "第 5 / 5 页"); !ok {
		t.Errorf("page 变化后 status 朗读文案未更新：AccessAll=%+v", tt.AccessAll())
	}
}

// Stepper：输入框暴露 textfield + 朗读名；加减按钮在边界暴露 disabled；
// 聚焦输入框时 Up/Down 步进、Home/End 跳边界，显示文本同步。
func TestStepperA11yKeyboard(t *testing.T) {
	v := ui.NewSignal(1.0)
	changed := 0
	view := func() {
		Stepper(v,
			StepperRange(1, 5),
			StepperStep(1),
			StepperAriaLabel("购买数量"),
			StepperOnChange(func() { changed++ }),
		)
	}
	tt := ui.NewTester(view, 320, 120)
	tt.Frame()
	fieldValue := func() string {
		info, ok := tt.AccessByRole(ui.RoleTextField, "购买数量")
		if !ok {
			t.Fatal("找不到带朗读名的 Stepper 输入框")
		}
		return info.Value
	}
	if info, ok := tt.AccessByRole(ui.RoleTextField, "购买数量"); !ok || !info.Focusable {
		t.Fatalf("Stepper 输入框应为带朗读名的 textfield：ok=%v info=%+v", ok, info)
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, "减少"); !ok || !info.Disabled {
		t.Errorf("到达下限时减少按钮应 disabled：ok=%v info=%+v", ok, info)
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, "增加"); !ok || info.Disabled {
		t.Errorf("未到上限时增加按钮不应 disabled：ok=%v info=%+v", ok, info)
	}
	if err := tt.Focus("购买数量"); err != nil {
		t.Fatalf("聚焦 Stepper 输入框失败: %v", err)
	}
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if v.Get() != 2 || changed != 1 || fieldValue() != "2" {
		t.Fatalf("Up 应步进到 2 并同步文本：v=%v changed=%d value=%q", v.Get(), changed, fieldValue())
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if v.Get() != 5 || fieldValue() != "5" {
		t.Fatalf("End 应跳到上限 5：v=%v value=%q", v.Get(), fieldValue())
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, "增加"); !ok || !info.Disabled {
		t.Errorf("到达上限时增加按钮应 disabled：ok=%v info=%+v", ok, info)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if v.Get() != 4 || fieldValue() != "4" {
		t.Fatalf("Down 应回退到 4：v=%v value=%q", v.Get(), fieldValue())
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if v.Get() != 1 || fieldValue() != "1" {
		t.Fatalf("Home 应跳到下限 1：v=%v value=%q", v.Get(), fieldValue())
	}
	// 下限处按钮 disabled，即使命中也不得继续减少。
	_ = tt.Click("减少")
	tt.Frame()
	if v.Get() != 1 {
		t.Errorf("下限处点击减少不应改值: %v", v.Get())
	}
	if err := tt.Click("增加"); err != nil {
		t.Fatalf("点击增加失败: %v", err)
	}
	if v.Get() != 2 || fieldValue() != "2" {
		t.Errorf("增加后应回到 2：v=%v value=%q", v.Get(), fieldValue())
	}
}

// Rate / RateFloat：评分暴露 slider 角色、Range / Value / Step；方向键按 1 星
// 或 0.5 星步进，Home / End 跳边界，Backspace 清零（clearable），并触发 onChange。
func TestRateA11yKeyboard(t *testing.T) {
	v := ui.NewSignal(0)
	half := ui.NewSignal(3.5)
	changes := 0
	view := func() {
		ui.Column().Children(func() {
			Rate(v, RateCount(5), RateAriaLabel("评分"), RateOnChange(func() { changes++ }))
			RateFloat(half, RateCount(5), RateAllowHalf(true), RateAriaLabel("半星评分"))
		})
	}
	tt := ui.NewTester(view, 320, 120)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleSlider, "评分")
	if !ok || !info.Focusable || info.Value != "0" || info.Now != 0 || info.Max != 5 || info.Step != 1 {
		t.Fatalf("Rate slider 语义/范围不对：ok=%v info=%+v", ok, info)
	}
	if err := tt.Focus("评分"); err != nil {
		t.Fatalf("聚焦评分失败: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if v.Get() != 1 || changes != 1 {
		t.Fatalf("Right 应加 1 星并触发 onChange：v=%d changes=%d", v.Get(), changes)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if v.Get() != 5 {
		t.Fatalf("End 应到 5 星：v=%d", v.Get())
	}
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if v.Get() != 4 {
		t.Fatalf("Left 应减 1 星：v=%d", v.Get())
	}
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	if v.Get() != 0 {
		t.Fatalf("Backspace 应在 clearable 时清零：v=%d", v.Get())
	}
	if info, ok := tt.AccessByRole(ui.RoleSlider, "评分"); !ok || info.Value != "0" || info.Now != 0 {
		t.Errorf("清零后读屏值应为 0：ok=%v info=%+v", ok, info)
	}
	// 半星评分：step 0.5，Right 加到 4，Down 回到 3.5，Home 清零。
	info, ok = tt.AccessByRole(ui.RoleSlider, "半星评分")
	if !ok || info.Value != "3.5" || info.Step != 0.5 || info.Now != 3.5 {
		t.Fatalf("RateFloat slider 语义不对：ok=%v info=%+v", ok, info)
	}
	if err := tt.Focus("半星评分"); err != nil {
		t.Fatalf("聚焦半星评分失败: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if half.Get() != 4 {
		t.Fatalf("Right 应加到 4 星：half=%v", half.Get())
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if half.Get() != 3.5 {
		t.Fatalf("Down 应回到 3.5 星：half=%v", half.Get())
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if half.Get() != 0 {
		t.Fatalf("Home 应清零：half=%v", half.Get())
	}
}

// Slider 包装 native SliderBase：应保留 slider 角色、朗读名、Range / Step
// 与方向键步进（回归保护，避免外层样式 / 标签覆盖破坏原生无障碍）。
func TestSliderA11yKeyboard(t *testing.T) {
	v := ui.NewSignal(40.0)
	view := func() {
		Slider(v, SliderRange(0, 100), SliderStep(5), SliderAriaLabel("音量"))
	}
	tt := ui.NewTester(view, 320, 80)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleSlider, "音量")
	if !ok || !info.Focusable || info.Now != 40 || info.Max != 100 || info.Step != 5 {
		t.Fatalf("Slider 应暴露可聚焦 slider 语义：ok=%v info=%+v", ok, info)
	}
	if err := tt.Focus("音量"); err != nil {
		t.Fatalf("聚焦滑杆失败: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if v.Get() != 45 {
		t.Fatalf("Right 应按 Step 5 增至 45：v=%v", v.Get())
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if v.Get() != 0 {
		t.Fatalf("Home 应回到 0：v=%v", v.Get())
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if v.Get() != 100 {
		t.Fatalf("End 应到 100：v=%v", v.Get())
	}
}

// IndexBar：索引项暴露 listitem + selected 语义；上下方向键逐项、Home/End
// 跳首尾，并与点击共用 selected / onSelect 通路。
func TestIndexBarA11yKeyboard(t *testing.T) {
	cur := ui.NewSignal(0)
	var changed []int
	view := func() {
		IndexBar(cur, []string{"A", "B", "C", "D"}, IndexBarOnSelect(func(i int) { changed = append(changed, i) }))
	}
	tt := ui.NewTester(view, 240, 180)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleListItem, "A")
	if !ok || !info.Selected || !info.Focusable {
		t.Fatalf("A 应为 selected listitem：ok=%v info=%+v", ok, info)
	}
	if err := tt.Focus("A"); err != nil {
		t.Fatalf("聚焦 A 失败: %v", err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if cur.Get() != 1 || len(changed) != 1 || changed[0] != 1 {
		t.Fatalf("Down 应选到 B：cur=%d changed=%v", cur.Get(), changed)
	}
	if info, ok := tt.AccessByRole(ui.RoleListItem, "B"); !ok || !info.Selected {
		t.Errorf("B 应变为 selected：ok=%v info=%+v", ok, info)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if cur.Get() != 3 {
		t.Fatalf("End 应跳到最后一项：cur=%d", cur.Get())
	}
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if cur.Get() != 2 {
		t.Fatalf("Up 应从 D 回到 C：cur=%d", cur.Get())
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if cur.Get() != 0 {
		t.Fatalf("Home 应回到 A：cur=%d", cur.Get())
	}
	if err := tt.Click("C"); err != nil {
		t.Fatalf("点击 C 失败: %v", err)
	}
	tt.Frame()
	if cur.Get() != 2 {
		t.Errorf("点击 C 应选中索引 2：cur=%d", cur.Get())
	}
}

// PickerView：滚轮暴露 slider 角色 + 朗读名 + 当前值/范围；Up/Down 与
// Home/End 可选到边界，Home/End 不再越界。
func TestPickerViewA11yKeyboard(t *testing.T) {
	cur := ui.NewSignal(1)
	view := func() {
		PickerView(cur, []string{"周一", "周二", "周三", "周四"}, PickerAriaLabel("星期"))
	}
	tt := ui.NewTester(view, 300, 240)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleSlider, "星期")
	if !ok || !info.Focusable {
		t.Fatalf("PickerView 滚轮应为带朗读名的 slider：ok=%v info=%+v", ok, info)
	}
	if info.Value != "周二" || info.Now != 1 || info.Max != 3 {
		t.Fatalf("初始 slider 值/范围不对：Value=%q Now=%v Max=%v", info.Value, info.Now, info.Max)
	}
	if err := tt.Focus("星期"); err != nil {
		t.Fatalf("聚焦滚轮失败: %v", err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if cur.Get() != 2 {
		t.Fatalf("Down 应选到周三：cur=%d", cur.Get())
	}
	if info, ok := tt.AccessByRole(ui.RoleSlider, "星期"); !ok || info.Value != "周三" || info.Now != 2 {
		t.Errorf("滚轮选后读屏值未同步：ok=%v info=%+v", ok, info)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if cur.Get() != 3 {
		t.Fatalf("End 应选到末项周四：cur=%d", cur.Get())
	}
	tt.Key(0, ui.KeyDown) // 已在末项，不应越界
	if cur.Get() != 3 {
		t.Errorf("末项继续 Down 不应越界：cur=%d", cur.Get())
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if cur.Get() != 0 {
		t.Fatalf("Home 应选到首项周一：cur=%d", cur.Get())
	}
	tt.Key(0, ui.KeyUp) // 已在首项，不应越界
	if cur.Get() != 0 {
		t.Errorf("首项继续 Up 不应越界：cur=%d", cur.Get())
	}
}

// DatePickerView 的年 / 月 / 日三列都带本地化朗读名，读屏可识别每列。
func TestDatePickerViewA11yLabels(t *testing.T) {
	day := ui.NewSignal(time.Date(2026, 12, 20, 0, 0, 0, 0, time.Local))
	tt := ui.NewTester(func() { DatePickerView(day) }, 360, 260)
	tt.Frame()
	for _, want := range []struct {
		label string
		value string
	}{
		{loc().WheelYear, "2026"},
		{loc().WheelMonth, "12"},
		{loc().WheelDay, "20"},
	} {
		info, ok := tt.AccessByRole(ui.RoleSlider, want.label)
		if !ok {
			t.Errorf("日期滚轮列缺少朗读名 %q：AccessAll=%+v", want.label, tt.AccessAll())
			continue
		}
		if info.Value != want.value {
			t.Errorf("%s 列当前值 = %q，期望 %q", want.label, info.Value, want.value)
		}
	}
}

// CascadePickerViewWith + CascadeAriaLabels：省 / 市 / 区三列滚轮各有朗读名
// 与当前值，切换城市列后子列选项与读屏值联动。
func TestCascadeAriaLabels(t *testing.T) {
	top := ui.NewSignal(0)
	data := []CascaderOptionData{
		{Label: "浙江", Children: []CascaderOptionData{
			{Label: "杭州", Children: []CascaderOptionData{{Label: "西湖"}}},
			{Label: "宁波", Children: []CascaderOptionData{{Label: "海曙"}}},
		}},
	}
	view := func() {
		CascadePickerViewWith(top, data, CascadeAriaLabels([]string{"省份", "城市", "区县"}))
	}
	tt := ui.NewTester(view, 360, 260)
	tt.Frame()
	for _, want := range []struct{ label, value string }{
		{"省份", "浙江"}, {"城市", "杭州"}, {"区县", "西湖"},
	} {
		info, ok := tt.AccessByRole(ui.RoleSlider, want.label)
		if !ok {
			t.Errorf("缺少带朗读名的滚轮列 %q：%+v", want.label, tt.AccessAll())
			continue
		}
		if info.Value != want.value {
			t.Errorf("%s 列当前值 = %q，期望 %q", want.label, info.Value, want.value)
		}
	}
	if err := tt.Focus("城市"); err != nil {
		t.Fatalf("聚焦城市列失败: %v", err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleSlider, "城市"); !ok || info.Value != "宁波" {
		t.Errorf("城市列下移后应为宁波：ok=%v info=%+v", ok, info)
	}
	if info, ok := tt.AccessByRole(ui.RoleSlider, "区县"); !ok || info.Value != "海曙" {
		t.Errorf("城市切换后区县列应联动为海曙：ok=%v info=%+v", ok, info)
	}
}

// CascadePicker 弹层内的滚轮列同样透传 CascadeAriaLabels。
func TestCascadePickerPopupAriaLabels(t *testing.T) {
	open := ui.NewSignal(true)
	top := ui.NewSignal(0)
	data := []CascaderOptionData{
		{Label: "浙江", Children: []CascaderOptionData{{Label: "杭州"}}},
	}
	view := func() {
		CascadePicker(open, top, data,
			CascadeTitle("选择地区"),
			CascadeAriaLabels([]string{"省份", "城市"}),
		)
	}
	tt := ui.NewTester(view, 390, 400)
	tt.Frame()
	for _, want := range []struct{ label, value string }{{"省份", "浙江"}, {"城市", "杭州"}} {
		info, ok := tt.AccessByRole(ui.RoleSlider, want.label)
		if !ok {
			t.Errorf("弹层内缺少滚轮列 %q", want.label)
			continue
		}
		if info.Value != want.value {
			t.Errorf("弹层 %s 列 = %q，期望 %q", want.label, info.Value, want.value)
		}
	}
}

// CascaderViewWith：页签头暴露 tablist / tab / selected 语义，列级朗读名
// 与当前值组合为「省份 浙江」；列表项带朗读名与选中态，点击后同步。
func TestCascaderViewA11yTabs(t *testing.T) {
	top := ui.NewSignal(0)
	data := []CascaderOptionData{
		{Label: "浙江", Children: []CascaderOptionData{{Label: "杭州"}, {Label: "宁波"}}},
		{Label: "江苏", Children: []CascaderOptionData{{Label: "南京"}}},
	}
	view := func() {
		CascaderViewWith(top, data, CascadeAriaLabels([]string{"省份", "城市"}))
	}
	tt := ui.NewTester(view, 390, 260)
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleTab, "省份 浙江"); !ok || !info.Focusable {
		t.Fatalf("省份页签应带朗读名「省份 浙江」：ok=%v info=%+v", ok, info)
	}
	if info, ok := tt.AccessByRole(ui.RoleTab, "城市 请选择"); !ok {
		t.Fatalf("未选子层页签应带朗读名「城市 请选择」：ok=%v info=%+v", ok, info)
	} else if !info.Selected {
		t.Errorf("初始应激活未选的城市层页签：info=%+v", info)
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, "杭州"); !ok || !info.Focusable {
		t.Fatalf("列表项「杭州」应为可聚焦 button：ok=%v info=%+v", ok, info)
	}
	if err := tt.Click("杭州"); err != nil {
		t.Fatalf("点击杭州失败: %v", err)
	}
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleButton, "杭州"); !ok || !info.Selected {
		t.Errorf("选中杭州后应暴露 Selected：ok=%v info=%+v", ok, info)
	}
	if err := tt.Click("省份 浙江"); err != nil {
		t.Fatalf("点击省份页签失败: %v", err)
	}
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleTab, "省份 浙江"); !ok || !info.Selected {
		t.Errorf("点击后省份页签应 Selected：ok=%v info=%+v", ok, info)
	}
}

// Calendar：日期格是带完整 ISO 日期朗读名的 button + selected 语义；方向键
// 移动焦点（不立即改值）、Enter/Space 选择；跨月移动自动翻月并聚焦目标格；
// min/max 边界不可越过。
func TestCalendarA11yKeyboard(t *testing.T) {
	day := ui.NewSignal(time.Date(2026, 12, 10, 0, 0, 0, 0, time.Local))
	minD := time.Date(2026, 12, 8, 0, 0, 0, 0, time.Local)
	maxD := time.Date(2027, 1, 10, 0, 0, 0, 0, time.Local)
	view := func() {
		Calendar(day, CalendarMinDate(minD), CalendarMaxDate(maxD))
	}
	tt := ui.NewTester(view, 390, 560)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleButton, "2026-12-10")
	if !ok || !info.Selected || !info.Focusable {
		t.Fatalf("选中日期应为 selected button：ok=%v info=%+v", ok, info)
	}
	if err := tt.Focus("2026-12-10"); err != nil {
		t.Fatalf("聚焦选中日期失败: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if day.Get().Day() != 10 {
		t.Fatalf("方向键只应移动焦点，不应立即改值：day=%d", day.Get().Day())
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, "2026-12-11"); !ok || !info.Focused {
		t.Fatalf("右移后焦点应在 2026-12-11：ok=%v info=%+v", ok, info)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if day.Get().Month() != 12 || day.Get().Day() != 11 {
		t.Fatalf("Enter 应选中焦点日 12-11：day=%v", day.Get())
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, "2026-12-11"); !ok || !info.Selected {
		t.Errorf("选中后 12-11 应暴露 Selected：ok=%v info=%+v", ok, info)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleButton, "2026-12-18"); !ok || !info.Focused {
		t.Fatalf("下移应聚焦 12-18：ok=%v info=%+v", ok, info)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleButton, "2026-12-31"); !ok || !info.Focused {
		t.Fatalf("End 应聚焦当月最后一天 12-31：ok=%v info=%+v", ok, info)
	}
	tt.Key(0, ui.KeyRight) // 跨月：2027-01-01
	tt.Frame()
	tt.Frame()
	if !tt.HasText("2027年1月") {
		t.Fatalf("右移跨月后日历应翻到 2027年1月：%q", tt.Texts())
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, "2027-01-01"); !ok || !info.Focused {
		t.Fatalf("跨月后焦点应在 2027-01-01：ok=%v info=%+v", ok, info)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if y, m, d := day.Get().Date(); y != 2027 || m != 1 || d != 1 {
		t.Fatalf("Enter 应选中 2027-01-01：day=%v", day.Get())
	}
	// 1 月 8 日在范围内；再下移 7 天到 1 月 15 日超出 maxDate，焦点应留在 1 月 8 日。
	tt.Key(0, ui.KeyDown) // 1/8
	tt.Frame()
	tt.Key(0, ui.KeyDown) // 1/15 被 max 阻止
	tt.Frame()
	info, ok = tt.AccessByRole(ui.RoleButton, "2027-01-08")
	if !ok || !info.Focused {
		t.Fatalf("超过 maxDate 的下移应被阻止并保持焦点在 2027-01-08：ok=%v info=%+v", ok, info)
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, "2026-12-05"); ok && info.Focusable {
		t.Errorf("早于 minDate 的日期不应可聚焦：info=%+v", info)
	}
}

// CalendarPickerView：日期格同样带 button / selected / 朗读名；方向键移动
// 焦点 + Enter 选择，跨月时在已渲染月列表中直接聚焦目标格。
func TestCalendarPickerViewA11yKeyboard(t *testing.T) {
	day := ui.NewSignal(time.Date(2026, 12, 10, 0, 0, 0, 0, time.Local))
	minD := time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local)
	maxD := time.Date(2027, 2, 28, 0, 0, 0, 0, time.Local)
	view := func() {
		CalendarPickerView(day, CalendarMinDate(minD), CalendarMaxDate(maxD))
	}
	tt := ui.NewTester(view, 390, 700)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleButton, "2026-12-10")
	if !ok || !info.Selected || !info.Focusable {
		t.Fatalf("PickerView 选中日期应为 selected button：ok=%v info=%+v", ok, info)
	}
	if err := tt.Focus("2026-12-10"); err != nil {
		t.Fatalf("聚焦日期失败: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleButton, "2026-12-11"); !ok || !info.Focused {
		t.Fatalf("右移后焦点应在 2026-12-11：ok=%v info=%+v", ok, info)
	}
	if day.Get().Day() != 10 {
		t.Fatalf("方向键只移动焦点，不应立即改值：day=%d", day.Get().Day())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if day.Get().Day() != 11 {
		t.Fatalf("Enter 应选中 2026-12-11：day=%v", day.Get())
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, "2026-12-11"); !ok || !info.Selected {
		t.Errorf("选中后 12-11 应暴露 Selected：ok=%v info=%+v", ok, info)
	}
	tt.Key(0, ui.KeyEnd) // 当前月最后一天 12-31
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleButton, "2026-12-31"); !ok || !info.Focused {
		t.Fatalf("End 应聚焦 2026-12-31：ok=%v info=%+v", ok, info)
	}
	tt.Key(0, ui.KeyRight) // 跨月到 2027-01-01
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleButton, "2027-01-01"); !ok || !info.Focused {
		t.Fatalf("跨月后焦点应在 2027-01-01：ok=%v info=%+v", ok, info)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if y, m, d := day.Get().Date(); y != 2027 || m != 1 || d != 1 {
		t.Fatalf("Enter 应选中 2027-01-01：day=%v", day.Get())
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, "2027-01-01"); !ok || !info.Selected {
		t.Errorf("跨月选中后 2027-01-01 应暴露 Selected：ok=%v info=%+v", ok, info)
	}
}

// Button 进入 loading 后可见文字被加载圈替换，但不能因此丢失可访问名。
func TestA11yButtonLoadingKeepsName(t *testing.T) {
	tt := ui.NewTester(func() {
		Button("保存", ButtonLoading(true), ButtonOnClick(func() {}))
	}, 220, 80)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleButton, "保存")
	if !ok {
		t.Fatalf("loading Button 应保留 name=保存：AccessAll=%+v", tt.AccessAll())
	}
	if !info.Disabled {
		t.Errorf("loading Button 应为 disabled 状态：%+v", info)
	}
}

// NavBarBack(true) 未传 NavBarBackText 时，返回按钮仍需有本地化的默认朗读名，
// 并可按 Enter / Space 触发 OnBack。
func TestA11yNavBarBackDefaultName(t *testing.T) {
	backed := 0
	tt := ui.NewTester(func() {
		NavBar("详情", NavBarBack(true), NavBarOnBack(func() { backed++ }))
	}, 390, 100)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleButton, loc().NavBarBack)
	if !ok || !info.Focusable {
		t.Fatalf("默认返回按钮应是有名、可聚焦的 button：ok=%v info=%+v AccessAll=%+v", ok, info, tt.AccessAll())
	}
	if err := tt.Focus(loc().NavBarBack); err != nil {
		t.Fatalf("聚焦默认返回按钮失败: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	if backed != 1 {
		t.Errorf("Enter 应触发 NavBarOnBack 一次，got %d", backed)
	}
}

// 带 OnClick 的展示型控件（Avatar / Tag / Divider / Space / Image / Ellipsis）
// 要暴露 button 角色并支持键盘 Enter 触发，而不是只响应鼠标。
func TestA11yClickableDisplayControls(t *testing.T) {
	hits := map[string]int{}
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20"><rect width="20" height="20" fill="#1677ff"/></svg>`
	view := func() {
		ui.Column().Children(func() {
			AvatarText("A", AvatarOnClick(func() { hits["A"]++ }))
			Tag("T", TagOnClick(func() { hits["T"]++ }))
			Divider("D", DividerOnClick(func() { hits["D"]++ }))
			Space(func() { ui.Text("S") }, SpaceAriaLabel("S"), SpaceOnClick(func() { hits["S"]++ }))
			Image(svg, ImageAriaLabel("I"), ImageOnClick(func() { hits["I"]++ }))
			Ellipsis("E", EllipsisOnClick(func() { hits["E"]++ }))
		})
	}
	tt := ui.NewTester(view, 390, 620)
	tt.Frame()
	for _, name := range []string{"A", "T", "D", "S", "I", "E"} {
		info, ok := tt.AccessByRole(ui.RoleButton, name)
		if !ok || !info.Focusable {
			t.Errorf("%s 应为可聚焦的 RoleButton：ok=%v info=%+v", name, ok, info)
			continue
		}
		if err := tt.Focus(name); err != nil {
			t.Errorf("聚焦 %s 失败: %v", name, err)
			continue
		}
		tt.Key(0, ui.KeyEnter)
		if hits[name] != 1 {
			t.Errorf("%s 按 Enter 应触发 OnClick 一次，got %d", name, hits[name])
		}
	}
}

// Space 的内容可能无文字或含独立交互子项，库不能安全地自动提升为单一
// RoleButton：必须显式传 SpaceAriaLabel；不传时仅保留指针 OnClick。
func TestA11ySpaceClickableRequiresExplicitLabel(t *testing.T) {
	hits := map[string]int{}
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			Space(func() { ui.Text("自动名") }, SpaceOnClick(func() { hits["text"]++ }))
			Space(func() { ui.Text("可见文案") }, SpaceAriaLabel("命名空间"),
				SpaceOnClick(func() { hits["text"]++ }))
			Space(func() { Icon(IconSearchOutline) }, SpaceAriaLabel("搜索"),
				SpaceOnClick(func() { hits["icon"]++ }))
		})
	}, 220, 180)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "自动名"); ok {
		t.Error("未传 SpaceAriaLabel 的 Space 不应自动提升为 RoleButton")
	}
	for _, tc := range []struct{ name, key string }{
		{"命名空间", "text"},
		{"搜索", "icon"},
	} {
		info, ok := tt.AccessByRole(ui.RoleButton, tc.name)
		if !ok || !info.Focusable {
			t.Errorf("%s 应为可聚焦的 RoleButton：ok=%v info=%+v", tc.name, ok, info)
			continue
		}
		if err := tt.Focus(tc.name); err != nil {
			t.Errorf("聚焦 %s 失败: %v", tc.name, err)
			continue
		}
		tt.Key(0, ui.KeyEnter)
		if hits[tc.key] != 1 {
			t.Errorf("%s 按 Enter 应触发 SpaceOnClick 一次，got %d", tc.name, hits[tc.key])
		}
	}
}

// 键盘激活走 MyGo 的标准 OnClick 路径：Space 在释放时点击一次，按住产生的
// repeat 不重复点击；Enter 在按下时点击（auto-repeat 与 MyGo 内置 ui.Button
// 的行为一致，本 helper 不再用 OnKey 拦截）。
func TestA11yClickableActivationKeys(t *testing.T) {
	hits := 0
	tt := ui.NewTester(func() {
		Tag("key target", TagOnClick(func() { hits++ }))
	}, 220, 80)
	tt.Frame()
	if err := tt.Focus("key target"); err != nil {
		t.Fatalf("聚焦 key target 失败: %v", err)
	}

	tt.KeyPress(0, ui.KeySpace)
	if hits != 0 {
		t.Errorf("Space 按下时不应点击（应在释放时点击一次），got %d", hits)
	}
	tt.KeyRepeat(0, ui.KeySpace)
	tt.KeyRepeat(0, ui.KeySpace)
	if hits != 0 {
		t.Errorf("Space 的 auto-repeat 不应点击，got %d", hits)
	}
	tt.KeyRelease(0, ui.KeySpace)
	if hits != 1 {
		t.Errorf("Space 释放应点击一次，got %d", hits)
	}

	hits = 0
	tt.KeyPress(0, ui.KeyEnter)
	if hits != 1 {
		t.Errorf("Enter 按下应点击一次，got %d", hits)
	}
	tt.KeyRelease(0, ui.KeyEnter)
	// 与 MyGo 内置 Button 的实测一致：Enter 的 keydown auto-repeat 也会激活。
	tt.KeyPress(0, ui.KeyEnter)
	tt.KeyRepeat(0, ui.KeyEnter)
	tt.KeyRelease(0, ui.KeyEnter)
	if hits != 3 {
		t.Errorf("Enter keydown + repeat 应与 MyGo Button 一样共 3 次，got %d", hits)
	}
}

// Divider 的垂直分支同样要收尾点击语义；DividerAriaLabel 给无文字分隔线命名。
func TestA11yDividerVerticalClickable(t *testing.T) {
	hits := map[string]int{}
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			Divider("", DividerVertical(true), DividerAriaLabel("垂直分隔"),
				DividerOnClick(func() { hits["vertical"]++ }))
			Divider("", DividerAriaLabel("横向分隔"),
				DividerOnClick(func() { hits["horizontal"]++ }))
		})
	}, 220, 160)
	tt.Frame()
	for _, tc := range []struct{ name, key string }{
		{"垂直分隔", "vertical"},
		{"横向分隔", "horizontal"},
	} {
		info, ok := tt.AccessByRole(ui.RoleButton, tc.name)
		if !ok || !info.Focusable {
			t.Errorf("%s 应为命名的可聚焦 RoleButton：ok=%v info=%+v", tc.name, ok, info)
			continue
		}
		if err := tt.Click(tc.name); err != nil {
			t.Errorf("鼠标点击 %s 失败: %v", tc.name, err)
		}
		if err := tt.Focus(tc.name); err != nil {
			t.Errorf("聚焦 %s 失败: %v", tc.name, err)
			continue
		}
		tt.Key(0, ui.KeyEnter)
	}
	if hits["vertical"] != 2 || hits["horizontal"] != 2 {
		t.Errorf("垂直/横向 Divider 都应响应鼠标与键盘：hits=%v", hits)
	}
}

// 只有显式提供可访问名（AvatarAriaLabel / ImageAriaLabel / DividerAriaLabel）
// 的 icon-only 点击项才会成为 RoleButton，并支持鼠标与键盘。
func TestA11yIconOnlyClickableNeedsName(t *testing.T) {
	hits := map[string]int{}
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20"><rect width="20" height="20" fill="#1677ff"/></svg>`
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			AvatarIcon(Icon(IconUserOutline), AvatarAriaLabel("用户头像"),
				AvatarOnClick(func() { hits["avatar"]++ }))
			Image(svg, ImageAriaLabel("操作图标"), ImageOnClick(func() { hits["image"]++ }))
		})
	}, 300, 200)
	tt.Frame()
	for _, tc := range []struct{ name, key string }{
		{"用户头像", "avatar"},
		{"操作图标", "image"},
	} {
		info, ok := tt.AccessByRole(ui.RoleButton, tc.name)
		if !ok || !info.Focusable {
			t.Errorf("%s 应为命名的可聚焦 RoleButton：ok=%v info=%+v", tc.name, ok, info)
			continue
		}
		if err := tt.Click(tc.name); err != nil {
			t.Errorf("点击 %s 失败: %v", tc.name, err)
		}
		if err := tt.Focus(tc.name); err != nil {
			t.Errorf("聚焦 %s 失败: %v", tc.name, err)
			continue
		}
		tt.Key(0, ui.KeyEnter)
	}
	if hits["avatar"] != 2 || hits["image"] != 2 {
		t.Errorf("icon-only 命名点击项应响应鼠标与键盘：hits=%v", hits)
	}
}

// 没有可访问名的可点击项（Divider("")、AvatarIcon(无 AriaLabel)、Image(svg)
// 无 AriaLabel、未传 SpaceAriaLabel 的 Space 等）不得暴露为无名的 RoleButton。
func TestA11yUnnamedClickableNotButton(t *testing.T) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20"><rect width="20" height="20" fill="#1677ff"/></svg>`
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			AvatarIcon(Icon(IconUserOutline), AvatarOnClick(func() {}))
			Image(svg, ImageOnClick(func() {}))
			Divider("", DividerVertical(true), DividerOnClick(func() {}))
			Divider("", DividerOnClick(func() {}))
			Space(func() { ui.Text("S") }, SpaceOnClick(func() {}))
			Space(func() { Icon(IconSearchOutline) }, SpaceOnClick(func() {}))
			Space(func() {}, SpaceOnClick(func() {}))
		})
	}, 390, 300)
	tt.Frame()
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton && a.Name == "" {
			t.Errorf("可点击无文字项不应暴露无名 RoleButton：bounds=%+v", a.Bounds)
		}
	}
}

// VirtualInput 的 textfield 应暴露当前值、占位名与可键盘操作的清除按钮。
func TestA11yVirtualInputNameValueAndClear(t *testing.T) {
	val := ui.NewSignal("1234")
	tt := ui.NewTester(func() {
		VirtualInput(val, VirtualInputPlaceholder("请输入验证码"), VirtualInputClearable(true))
	}, 390, 80)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleTextField, "请输入验证码")
	if !ok {
		t.Fatalf("VirtualInput 应以 placeholder 作为 textfield 可访问名：AccessAll=%+v", tt.AccessAll())
	}
	if info.Value != "1234" {
		t.Errorf("VirtualInput textfield Value = %q, want %q", info.Value, "1234")
	}
	if err := tt.Focus("请输入验证码"); err != nil {
		t.Fatalf("聚焦 VirtualInput 失败: %v", err)
	}
	tt.Frame()
	clear, ok := tt.AccessByRole(ui.RoleButton, loc().Clear)
	if !ok || !clear.Focusable {
		t.Fatalf("值非空且聚焦时应显示可聚焦的清除按钮：ok=%v info=%+v", ok, clear)
	}
	if err := tt.Focus(loc().Clear); err != nil {
		t.Fatalf("聚焦清除按钮失败: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if val.Get() != "" {
		t.Errorf("清除按钮 Enter 应清空值，got %q", val.Get())
	}
	if !tt.Focused("请输入验证码") {
		t.Errorf("清除后焦点应回到 VirtualInput 输入框")
	}
}

// TreeSelect 多选叶子：对勾状态必须同时暴露为 Checked；再按一次取消。
func TestA11yTreeSelectMultiChecked(t *testing.T) {
	open := ui.NewSignal(true)
	data := []CascaderOptionData{
		{Label: "华东", Children: []CascaderOptionData{{Label: "上海"}, {Label: "杭州"}}},
	}
	tt := ui.NewTester(func() {
		TreeSelect(open, data, TreeSelectMultiple(true))
	}, 390, 400)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleCheckBox, "上海")
	if !ok || info.Checked || !info.Focusable {
		t.Fatalf("多选叶子应为未选中的可聚焦 checkbox：ok=%v info=%+v", ok, info)
	}
	if err := tt.Click("上海"); err != nil {
		t.Fatalf("点击上海失败: %v", err)
	}
	tt.Frame()
	info, ok = tt.AccessByRole(ui.RoleCheckBox, "上海")
	if !ok || !info.Checked {
		t.Errorf("点击后叶子应暴露 Checked=true：ok=%v info=%+v", ok, info)
	}
	if err := tt.Focus("上海"); err != nil {
		t.Fatalf("聚焦上海失败: %v", err)
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	info, ok = tt.AccessByRole(ui.RoleCheckBox, "上海")
	if !ok || info.Checked {
		t.Errorf("Space 取消勾选后 Checked 应回 false：ok=%v info=%+v", ok, info)
	}
}
