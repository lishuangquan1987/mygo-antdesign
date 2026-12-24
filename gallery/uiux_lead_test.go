package main

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// Round 2 G2-P1-01：侧栏「大」尺寸封顶 280 后，首页不能把卡片压到 4 列
// （约 214px）而截断中英文名称。1280 宽应保持 3 列，单卡 ≥ 240px。
func TestGalleryOverviewLargeKeepsReadableCardWidth(t *testing.T) {
	ensureDesktopDemosForFixes(t)
	g := NewGallery()
	g.size.Set(sizeLarge)
	tt := ui.NewTester(g.View, 1280, 800)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	type card struct{ x, y, w float32 }
	var cards []card
	for _, a := range tt.AccessAll() {
		// 总览卡是 ButtonBase（可访问名「按钮 Button」这类），宽度远大于
		// 工具条分段项；侧栏按钮都在 x<280，按 X 排除。
		if a.Role == ui.RoleButton && a.Bounds.W >= 150 && a.Bounds.X >= 280 {
			cards = append(cards, card{a.Bounds.X, a.Bounds.Y, a.Bounds.W})
		}
	}
	if len(cards) == 0 {
		t.Fatal("未找到总览卡片")
	}
	firstRowY := cards[0].y
	for _, c := range cards {
		if c.y < firstRowY {
			firstRowY = c.y
		}
	}
	cols, minW := 0, float32(1<<20)
	for _, c := range cards {
		if c.w < minW {
			minW = c.w
		}
		if c.y == firstRowY {
			cols++
		}
	}
	if cols != 3 {
		t.Errorf("1280 大尺寸首页首行列数 = %d，期望 3（4 列会把长名称截断）", cols)
	}
	if minW < 240 {
		t.Errorf("大尺寸总览卡最小宽度 = %.1f，期望 ≥ 240", minW)
	}
}

// Round 2 P1-04 残留：Locale 示例把进程级文案切到英文后离开页面，新页面的
// 首次构建仍看到旧 Locale（旧页 OnCleanup 晚于新子树构建）。切页前复位后，
// Popconfirm 页面首次打开必须是「确定 / 取消」而不是「OK / Cancel」。
func TestGalleryLeavingLocaleDemoDoesNotLeakIntoNextPage(t *testing.T) {
	ensureDesktopDemosForFixes(t)
	t.Cleanup(func() { ant.SetLocale(ant.DefaultLocale()) })
	ant.SetLocale(ant.DefaultLocale())

	g := NewGallery()
	g.selected.Set("Theme")
	// 用高视口一次性显示 Theme 页全部示例（Locale 示例在页面下方，其余示例
	// 高度会把它推到可视区之外；AccessAll 只列出可见节点）。
	tt := ui.NewTester(g.View, 1280, 5000)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// Theme 页只有 Locale 示例里有一个 Switch。
	var sw ui.AccessInfo
	found := false
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleSwitch && a.Bounds.W > 0 && a.Bounds.H > 0 {
			sw, found = a, true
			break
		}
	}
	if !found {
		t.Fatal("Theme 页未找到 Locale 示例的开关")
	}
	tt.ClickAt(ui.Point{X: sw.Bounds.X + sw.Bounds.W/2, Y: sw.Bounds.Y + sw.Bounds.H/2})
	tt.Frame()
	tt.Frame()
	if got := ant.CurrentLocale().Ok; got != "OK" {
		t.Fatalf("前置失败：打开 Locale 开关后 Ok = %q，期望 OK", got)
	}

	// 直接进入 Popconfirm 页：它首次构建就创建默认按钮文案。
	g.selected.Set("Popconfirm")
	tt.Frame()
	tt.Frame()
	tt.Frame()
	if err := tt.Click("删除"); err != nil {
		t.Fatalf("Popconfirm 页点击默认触发器「删除」失败：%v", err)
	}
	tt.Frame()
	tt.Frame()
	if !tt.HasText("确定删除这一项？") {
		t.Fatal("Popconfirm 未打开（未找到确认标题）")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "OK"); ok {
		t.Error("切页后新页首屏仍沿用 Locale 示例的 OK（进程级文案泄漏）")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Cancel"); ok {
		t.Error("切页后新页首屏仍沿用 Locale 示例的 Cancel（进程级文案泄漏）")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "确定"); !ok {
		t.Error("Popconfirm 默认确认按钮应为「确定」")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "取消"); !ok {
		t.Error("Popconfirm 默认取消按钮应为「取消」")
	}
}
