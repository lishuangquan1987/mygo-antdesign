package antmobile

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// List 构建、行点击与禁用。
func TestListItems(t *testing.T) {
	clicked := false
	view := func() {
		List([]ListItem{
			{Title: "标题一", Extra: "说明", Arrow: true, OnClick: func() { clicked = true }},
			{Title: "标题二", Description: "描述", Disabled: true, OnClick: func() { clicked = true }},
			{Title: "标题三", Prefix: func() { Icon(IconAppOutline) }},
		}, ListHeader("分组"), ListCard(true))
	}
	tt := ui.NewTester(view, 390, 300)
	tt.Frame()
	if err := tt.Click("标题一"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	if !clicked {
		t.Error("点击行应触发 OnClick")
	}
}

// NavBar 返回按钮。
func TestNavBarBack(t *testing.T) {
	backed := false
	view := func() {
		NavBar("详情", NavBarBack(true), NavBarBackText("返回"), NavBarOnBack(func() { backed = true }))
	}
	tt := ui.NewTester(view, 390, 100)
	tt.Frame()
	if err := tt.Click("返回"); err != nil {
		t.Fatalf("点击返回失败: %v", err)
	}
	if !backed {
		t.Error("点击返回应触发 NavBarOnBack")
	}
}

// TabBar 受控选中。
func TestTabBarSelect(t *testing.T) {
	cur := ui.NewSignal(0)
	changed := -1
	view := func() {
		TabBar(cur, []TabBarItem{
			{Title: "首页", Icon: func() { Icon(IconAppOutline) }},
			{Title: "我的", Icon: func() { Icon(IconUserOutline) }, Badge: "3"},
			{Title: "设置"},
		}, TabBarOnChange(func(i int) { changed = i }))
	}
	tt := ui.NewTester(view, 390, 100)
	tt.Frame()
	if err := tt.Click("我的"); err != nil {
		t.Fatalf("点击页签失败: %v", err)
	}
	if cur.Get() != 1 {
		t.Errorf("选中索引 = %d, want 1", cur.Get())
	}
	if changed != 1 {
		t.Errorf("onChange 索引 = %d, want 1", changed)
	}
}

// TabBar nil 信号 panic（nil 契约）。
func TestTabBarNilSignal(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nil 信号应 panic")
		}
	}()
	view := func() {
		TabBar(nil, nil)
	}
	ui.NewTester(view, 390, 100).Frame()
}

// 重复点击当前已选中的 TabBar 项不触发 TabBarOnChange（与 antd-mobile 的
// usePropsValue 同值不改写、以及 Tabs / CapsuleTabs 的早退保持一致）。
func TestTabBarReclickActiveNoOnChange(t *testing.T) {
	cur := ui.NewSignal(0)
	changed := -1
	view := func() {
		TabBar(cur, []TabBarItem{{Title: "首页"}, {Title: "我的"}},
			TabBarOnChange(func(i int) { changed = i }))
	}
	tt := ui.NewTester(view, 390, 100)
	tt.Frame()
	if err := tt.Click("首页"); err != nil {
		t.Fatalf("点击当前项失败: %v", err)
	}
	if cur.Get() != 0 || changed != -1 {
		t.Errorf("重复点击当前项不应改值/回调：cur=%d changed=%d", cur.Get(), changed)
	}
	if err := tt.Click("我的"); err != nil {
		t.Fatalf("点击我的失败: %v", err)
	}
	if cur.Get() != 1 || changed != 1 {
		t.Errorf("点击未选项应改值/回调：cur=%d changed=%d", cur.Get(), changed)
	}
	if err := tt.Click("我的"); err != nil {
		t.Fatalf("再次点击已选中的我的失败: %v", err)
	}
	if cur.Get() != 1 || changed != 1 {
		t.Errorf("再次点击已选中项不应重复回调：cur=%d changed=%d", cur.Get(), changed)
	}
}
