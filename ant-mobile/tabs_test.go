package antmobile

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// Tabs 受控选中、禁用项拦截。
func TestTabsSelect(t *testing.T) {
	cur := ui.NewSignal(0)
	changed := -1
	view := func() {
		Tabs(cur, []string{"首页", "订单", "我的"},
			TabsDisabled([]bool{false, false, true}),
			TabsOnChange(func(i int) { changed = i }))
	}
	tt := ui.NewTester(view, 390, 120)
	tt.Frame()
	if err := tt.Click("订单"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	if cur.Get() != 1 {
		t.Errorf("selected = %d, want 1", cur.Get())
	}
	if changed != 1 {
		t.Errorf("onChange = %d, want 1", changed)
	}
}

// Tabs nil 信号 panic。
func TestTabsNilSignal(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nil 信号应 panic")
		}
	}()
	view := func() {
		Tabs(nil, nil)
	}
	ui.NewTester(view, 200, 60).Frame()
}

// CapsuleTabs 受控选中。
func TestCapsuleTabs(t *testing.T) {
	cur := ui.NewSignal(0)
	view := func() {
		CapsuleTabs(cur, []string{"选项一", "选项二"}, CapsuleTabsOnChange(func(i int) {}))
	}
	tt := ui.NewTester(view, 390, 80)
	tt.Frame()
	if err := tt.Click("选项二"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	if cur.Get() != 1 {
		t.Errorf("selected = %d, want 1", cur.Get())
	}
}

// TabsContent 提供真实内容面板：切页时 Dynamic 换内容，且页签 / 面板暴露
// RoleTabList / RoleTab / RoleTabPanel 与 selected 语义。
func TestTabsContentPanels(t *testing.T) {
	cur := ui.NewSignal(0)
	contents := []string{"首页内容", "订单内容", "我的内容"}
	view := func() {
		Tabs(cur, []string{"首页", "订单", "我的"},
			TabsContent(func(i int) { ui.Text(contents[i]) }),
		)
	}
	tt := ui.NewTester(view, 390, 160)
	tt.Frame()
	if !tt.HasText("首页内容") || tt.HasText("订单内容") {
		t.Fatalf("首屏应只展示首页内容：%q", tt.Texts())
	}
	info, ok := tt.AccessByRole(ui.RoleTab, "首页")
	if !ok || !info.Selected || !info.Focusable {
		t.Fatalf("首页页签应为 selected tab：ok=%v info=%+v", ok, info)
	}
	if err := tt.Click("订单"); err != nil {
		t.Fatalf("点击订单页签失败: %v", err)
	}
	tt.Frame()
	if !tt.HasText("订单内容") || tt.HasText("首页内容") {
		t.Fatalf("切换后内容面板未更新：%q", tt.Texts())
	}
	info, ok = tt.AccessByRole(ui.RoleTab, "订单")
	if !ok || !info.Selected {
		t.Errorf("订单页签选中后 Selected 应为 true：ok=%v info=%+v", ok, info)
	}
	if info, ok := tt.AccessByRole(ui.RoleTab, "首页"); ok && info.Selected {
		t.Error("首页页签取消选中后 Selected 仍为 true")
	}
}

// CapsuleTabs：disabled 不可点、方向键跳过 + 内容面板动态切换。
func TestCapsuleTabsDisabledContentKeyboard(t *testing.T) {
	cur := ui.NewSignal(0)
	changed := -1
	contents := []string{"推荐内容", "新品内容", "热销内容", "折扣内容"}
	view := func() {
		CapsuleTabs(cur, []string{"推荐", "新品", "热销", "折扣"},
			CapsuleTabsDisabled([]bool{false, true, false, false}),
			CapsuleTabsOnChange(func(i int) { changed = i }),
			CapsuleTabsContent(func(i int) { ui.Text(contents[i]) }),
		)
	}
	tt := ui.NewTester(view, 390, 180)
	tt.Frame()
	if !tt.HasText("推荐内容") {
		t.Fatalf("初始内容缺失：%q", tt.Texts())
	}
	info, ok := tt.AccessByRole(ui.RoleTab, "推荐")
	if !ok || !info.Selected {
		t.Fatalf("推荐应为 selected tab：ok=%v info=%+v", ok, info)
	}
	if info, ok := tt.AccessByRole(ui.RoleTab, "新品"); !ok || !info.Disabled {
		t.Errorf("新品页签应暴露 disabled：ok=%v info=%+v", ok, info)
	}
	_ = tt.Click("新品") // 禁用项即使命中也不改变选中
	if cur.Get() != 0 {
		t.Fatalf("点击禁用胶囊页签不应改选中: %d", cur.Get())
	}
	if err := tt.Focus("推荐"); err != nil {
		t.Fatalf("聚焦推荐失败: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	if cur.Get() != 2 || changed != 2 || !tt.HasText("热销内容") {
		t.Fatalf("右方向键应跳过禁用项到热销: cur=%d changed=%d texts=%q", cur.Get(), changed, tt.Texts())
	}
	tt.Frame()
	tt.Key(0, ui.KeyLeft)
	if cur.Get() != 0 || changed != 0 || !tt.HasText("推荐内容") {
		t.Fatalf("左方向键应跳过禁用项回推荐: cur=%d changed=%d", cur.Get(), changed)
	}
}

// JumboTabs：disabled 不可点、方向键循环跳过 + 内容面板动态切换。
func TestJumboTabsDisabledContentKeyboard(t *testing.T) {
	cur := ui.NewSignal(0)
	changed := -1
	contents := []string{"月付内容", "季付内容", "年付内容"}
	view := func() {
		JumboTabs(cur, []JumboTab{
			{Title: "月付", Description: "每月自动续费"},
			{Title: "季付", Description: "每季自动续费"},
			{Title: "年付", Description: "每年自动续费"},
		},
			JumboTabsDisabled([]bool{false, false, true}),
			JumboTabsOnChange(func(i int) { changed = i }),
			JumboTabsContent(func(i int) { ui.Text(contents[i]) }),
		)
	}
	tt := ui.NewTester(view, 390, 190)
	tt.Frame()
	if !tt.HasText("月付内容") {
		t.Fatalf("初始内容缺失：%q", tt.Texts())
	}
	info, ok := tt.AccessByRole(ui.RoleTab, "月付")
	if !ok || !info.Selected {
		t.Fatalf("月付应为 selected tab：ok=%v info=%+v", ok, info)
	}
	if info, ok := tt.AccessByRole(ui.RoleTab, "年付"); !ok || !info.Disabled {
		t.Errorf("年付页签应暴露 disabled：ok=%v info=%+v", ok, info)
	}
	_ = tt.Click("年付")
	if cur.Get() != 0 {
		t.Fatalf("点击禁用大号页签不应改选中: %d", cur.Get())
	}
	if err := tt.Focus("月付"); err != nil {
		t.Fatalf("聚焦月付失败: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	if cur.Get() != 1 || changed != 1 || !tt.HasText("季付内容") {
		t.Fatalf("右方向键应切到季付: cur=%d changed=%d", cur.Get(), changed)
	}
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	if cur.Get() != 0 || !tt.HasText("月付内容") {
		t.Fatalf("从季付右移应跳过禁用的年付并循环回月付: cur=%d changed=%d", cur.Get(), changed)
	}
}

// SideBar：逐项禁用不改变选中；可选中项暴露 listitem selected 语义。
func TestSideBarDisabledA11y(t *testing.T) {
	cur := ui.NewSignal(0)
	changed := -1
	view := func() {
		SideBar(cur, []string{"推荐", "禁用", "热销"},
			SideBarDisabled([]bool{false, true, false}),
			SideBarOnChange(func(i int) { changed = i }))
	}
	tt := ui.NewTester(view, 240, 260)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleListItem, "推荐")
	if !ok || !info.Selected || !info.Focusable {
		t.Fatalf("推荐侧栏项应为 selected listitem：ok=%v info=%+v", ok, info)
	}
	if info, ok := tt.AccessByRole(ui.RoleListItem, "禁用"); !ok || !info.Disabled {
		t.Errorf("禁用侧栏项应暴露 disabled：ok=%v info=%+v", ok, info)
	}
	_ = tt.Click("禁用")
	if cur.Get() != 0 || changed != -1 {
		t.Fatalf("点击禁用侧栏项不应触发变化: cur=%d changed=%d", cur.Get(), changed)
	}
	if err := tt.Click("热销"); err != nil {
		t.Fatalf("点击热销失败: %v", err)
	}
	if cur.Get() != 2 || changed != 2 {
		t.Errorf("点击热销后 cur=%d changed=%d", cur.Get(), changed)
	}
	if info, ok := tt.AccessByRole(ui.RoleListItem, "热销"); !ok || !info.Selected {
		t.Errorf("热销应变为 selected：ok=%v info=%+v", ok, info)
	}
}
