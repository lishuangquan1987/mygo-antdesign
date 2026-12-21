package mobiledemo

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestInfiniteScrollDemoLoadsAndReloads 回归：InfiniteScroll 的 loading 信号
// 要真实驱动加载态，完成一批后显示「没有更多」，重新加载要继续可用。
func TestInfiniteScrollDemoLoadsAndReloads(t *testing.T) {
	tt := newDemoTester(InfiniteScrollDemo)
	tt.Frame()
	if !tt.HasText("加载中：正在加载下一批") {
		t.Fatalf("首次进入视口后未显示加载态：%q", tt.Texts())
	}
	tt.Advance(900 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("没有更多了，已加载 1 批") {
		t.Fatalf("加载完成一批后未显示无更多与批次数：%q", tt.Texts())
	}
	if tt.HasText("加载中：正在加载下一批") {
		t.Errorf("加载完成后仍显示自定义加载文案：%q", tt.Texts())
	}
	clickLabel(t, tt, "重新加载")
	tt.Frame()
	if !tt.HasText("加载中：正在加载下一批") {
		t.Fatalf("重新加载未再次进入加载态：%q", tt.Texts())
	}
	tt.Advance(900 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("没有更多了，已加载 2 批") {
		t.Fatalf("重新加载未完成第二批：%q", tt.Texts())
	}
}

// TestInfiniteScrollDemoCancelsTimerOnUnmount 回归：加载计时器由视图清理取消，
// 切换主题 / 离页卸载后不应留下仍在等待的 timer。
func TestInfiniteScrollDemoCancelsTimerOnUnmount(t *testing.T) {
	show := ui.NewSignal(true)
	tt := newDemoTester(func() { ui.Show(show, InfiniteScrollDemo) })
	tt.Frame()
	if !tt.HasText("加载中：正在加载下一批") {
		t.Fatalf("前置失败：首次加载未排上定时器：%q", tt.Texts())
	}
	if tt.Timers() == 0 {
		t.Fatal("前置失败：加载中应有等待中的 800ms 定时器")
	}
	show.Set(false)
	tt.Frame()
	tt.Frame()
	if got := tt.Timers(); got != 0 {
		t.Fatalf("离页卸载后仍残留 %d 个定时器（OnCleanup 未取消 c.After）", got)
	}
	tt.Advance(900 * time.Millisecond)
	tt.Frame()
}

// TestPopoverDemoReopensWithCurrentStatus 回归：Esc 关闭后再次打开，文案
// 必须重新显示已打开，而不是残留上一次的「气泡已关闭」。
func TestPopoverDemoReopensWithCurrentStatus(t *testing.T) {
	tt := newDemoTester(PopoverDemo)
	tt.Frame()
	clickLabel(t, tt, "更多")
	tt.Frame()
	if !tt.HasText("气泡已打开，点击外部或按 Esc 关闭") {
		t.Fatalf("首次打开 Popover 未显示打开文案：%q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("气泡已关闭") || tt.HasText("气泡内容") {
		t.Fatalf("Esc 后 Popover 未关闭或状态文案错误：%q", tt.Texts())
	}
	clickLabel(t, tt, "更多")
	tt.Frame()
	tt.Frame()
	if !tt.HasText("气泡已打开，点击外部或按 Esc 关闭") || tt.HasText("气泡已关闭") {
		t.Fatalf("重新打开 Popover 后仍残留关闭文案：%q", tt.Texts())
	}
}

// TestSideTabsDemoLinksSideBarAndTabs 回归：SideBar 与 Tabs 双向同步，
// 点侧栏切换右侧内容，点 Tabs 也迁移侧栏选中态。
func TestSideTabsDemoLinksSideBarAndTabs(t *testing.T) {
	tt := newDemoTester(SideTabsDemo)
	tt.Frame()
	clickLabel(t, tt, "待付款订单")
	tt.Frame()
	if !tt.HasText("待付款：订单 #1002") {
		t.Fatalf("点 SideBar 未联动 TabsContent：%q", tt.Texts())
	}
	info, ok := tt.AccessByRole(ui.RoleListItem, "待付款订单")
	if !ok || !info.Selected {
		t.Fatalf("SideBar 的「待付款订单」未处于选中态：%+v ok=%v", info, ok)
	}
	clickLabel(t, tt, "已完成")
	tt.Frame()
	if !tt.HasText("已完成：订单 #1001") {
		t.Fatalf("点 Tabs 未切换内容：%q", tt.Texts())
	}
	info, ok = tt.AccessByRole(ui.RoleListItem, "已完成订单")
	if !ok || !info.Selected {
		t.Fatalf("点 Tabs 后 SideBar 的「已完成订单」未同步选中：%+v ok=%v", info, ok)
	}
}
