package ant_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXR3LeadSelectSearchPopupAligned 回归 SEL-13 的 ant 层 workaround：
// 弹层锚到 SelectSearch 外框而不是窄的内层输入元素，不能盖住外框底边，宽度
// 与外框一致（此前 3px 重叠、宽 292 vs 332）。
func TestUIUXR3LeadSelectSearchPopupAligned(t *testing.T) {
	city := ui.NewSignal("")
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(332)).Children(func() {
			ant.SelectSearch(city, []string{"北京", "上海", "广州", "深圳"})
		})
	}, 420, 300)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if err := tt.Click("搜索选择"); err != nil {
		t.Fatalf("点击 SelectSearch 失败：%v", err)
	}
	tt.Frame()
	tt.Frame()

	var combo, list ui.AccessInfo
	var okCombo, okList bool
	for _, a := range tt.AccessAll() {
		switch a.Role {
		case ui.RoleComboBox:
			if a.Name == ant.CurrentLocale().SelectSearchLabel {
				combo, okCombo = a, true
			}
		case ui.RoleList:
			if !okList { // 只取弹层 List（下拉项列表）
				list, okList = a, true
			}
		}
	}
	if !okCombo || !okList {
		t.Fatalf("未找到 SelectSearch 输入框或弹层列表：combo=%v list=%v", okCombo, okList)
	}
	// 外框为纵向 Column 顶部 332×32；内层输入必须撑满外框，弹层顶边 = 外框底 + 4。
	if combo.Bounds.H < 30 {
		t.Errorf("SelectSearch 内层输入高 %.1f，未撑满 32px 外框；弹层锚点会偏上", combo.Bounds.H)
	}
	if list.Bounds.Y < 36 {
		t.Errorf("弹层顶边 y=%.2f，应 >= 外框底 32 + 4（此前 29.24 会压住底边框）", list.Bounds.Y)
	}
	if list.Bounds.W < 328 {
		t.Errorf("弹层宽 %.1f，应约等于 332 外框宽（此前 292）", list.Bounds.W)
	}
	if list.Bounds.Y+list.Bounds.H > 420 { // 仅为可读性防御；本页只有 4 项
		t.Errorf("弹层超出窗口：%v", list.Bounds)
	}
}

// TestUIUXR3LeadBreadcrumbLastItemInteractive 回归 NAV-P2-08：末项若带
// OnClick / Href / Menu 也必须可点击、可聚焦，而不是被当成纯文本丢掉回调。
func TestUIUXR3LeadBreadcrumbLastItemInteractive(t *testing.T) {
	clicked := 0
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.Breadcrumbs([]ant.BreadcrumbItem{
				{Title: "首页", OnClick: func() {}},
				{Title: "当前页", OnClick: func() { clicked++ }},
			})
		})
	}, 360, 100)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if err := tt.Click("当前页"); err != nil {
		t.Fatalf("末项带 OnClick 应可点击（此前为纯文本）：%v", err)
	}
	if clicked != 1 {
		t.Errorf("末项 OnClick 被调用 %d 次，want 1", clicked)
	}
}
