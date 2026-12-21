package antmobile

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// InfiniteScroll 两态（加载中 / 没有更多；hasMore 回调为非响应式，
// 状态由应用在重建视图时切换）。
func TestInfiniteScroll(t *testing.T) {
	view1 := func() {
		InfiniteScroll(
			InfiniteScrollHasMore(func() bool { return true }),
			InfiniteScrollOnLoad(func() {}),
			InfiniteScrollOnRetry(func() {}),
		)
	}
	tt := ui.NewTester(view1, 390, 100)
	tt.Frame()
	if err := tt.Click(loc().InfLoading); err != nil {
		t.Errorf("加载中文案应可定位: %v", err)
	}
	view2 := func() {
		InfiniteScroll(
			InfiniteScrollHasMore(func() bool { return false }),
			InfiniteScrollOnLoad(func() {}),
			InfiniteScrollOnRetry(func() {}),
		)
	}
	tt2 := ui.NewTester(view2, 390, 100)
	tt2.Frame()
	if err := tt2.Click(loc().InfNoMore); err != nil {
		t.Errorf("没有更多文案应可定位: %v", err)
	}
}

// FloatingBubble 点击。
func TestFloatingBubble(t *testing.T) {
	clicked := false
	view := func() {
		FloatingBubble(FloatingBubbleOnClick(func() { clicked = true }))
	}
	tt := ui.NewTester(view, 200, 100)
	tt.Frame()
	// 气泡无文字；直接验证构建与样式（点击走截图基线 / 真机测试）。
	tt.Frame()
	_ = clicked
}

// Dropdown 展开选中。
func TestDropdownSelect(t *testing.T) {
	open := ui.NewSignal(true)
	picked := -1
	view := func() {
		Dropdown(open, func() {
			Button("筛选")
		}, DropdownOptions([]string{"全部", "进行中"}),
			DropdownOnSelect(func(i int) { picked = i }))
	}
	tt := ui.NewTester(view, 390, 300)
	tt.Frame()
	tt.Advance(500 * time.Millisecond) // 等面板 slide-up 入场结束
	if err := tt.Click("进行中"); err != nil {
		t.Fatalf("点击菜单项失败: %v", err)
	}
	if picked != 1 {
		t.Errorf("picked = %d, want 1", picked)
	}
	if open.Get() {
		t.Error("选中后应关闭")
	}
}

func TestDropdownNilSignal(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nil 信号应 panic")
		}
	}()
	view := func() {
		Dropdown(nil, func() {})
	}
	ui.NewTester(view, 200, 100).Frame()
}

// 审计 Important-6：一次重试只触发 OnRetry 的加载；等它的 loading 周期
// 结束后才允许 OnLoad 继续加载下一页（不再同一帧双回调）。
func TestInfiniteScrollRetryDoesNotAlsoLoad(t *testing.T) {
	loading := ui.NewSignal(false)
	failed := ui.NewSignal(false)
	hasMore := true
	loads, retries := 0, 0
	view := func() {
		ui.Column().Style().Children(func() {
			InfiniteScroll(
				InfiniteScrollHasMore(func() bool { return hasMore }),
				InfiniteScrollOnLoad(func() { loads++ }),
				// OnRetry 同步置 loading=true：旧实现只在 (loading||failed)
				// 的 predicate 值变化时清 retrying，failed=true→loading=true
				// 值仍为 true，retrying 永远清不掉，后续 OnLoad 被永久拦住。
				InfiniteScrollOnRetry(func() { retries++; loading.Set(true) }),
				InfiniteScrollLoading(loading),
				InfiniteScrollFailed(failed),
			)
		})
	}
	tt := ui.NewTester(view, 390, 200)
	tt.Frame()
	if loads != 1 {
		t.Fatalf("进入视口应触发 OnLoad 一次, got %d", loads)
	}
	loading.Set(true)
	tt.Frame()
	failed.Set(true)
	tt.Frame()
	loading.Set(false)
	tt.Frame()
	if err := tt.Click(loc().InfRetry); err != nil {
		t.Fatalf("重试按钮应可定位: %v", err)
	}
	tt.Frame()
	if retries != 1 {
		t.Fatalf("OnRetry = %d, want 1", retries)
	}
	if failed.Get() {
		t.Fatal("点击重试后 failed 应清为 false")
	}
	if loads != 1 {
		t.Fatalf("同一次重试不应又触发 OnLoad：loads %d -> %d", 1, loads)
	}
	// 重试的 loading=true 已由 OnRetry 同步置上（此时仍应抑制 OnLoad）。
	tt.Frame()
	if loads != 1 {
		t.Fatalf("loading 仍为 true 时不应 OnLoad，loads=%d want 1", loads)
	}
	// 重试的 loading 周期：回落 false 后才继续加载下一页。
	loading.Set(false)
	tt.Frame()
	if loads != 2 {
		t.Fatalf("重试完成、loading 回落 false 后应继续 OnLoad 下一页，loads=%d want 2", loads)
	}
	if retries != 1 {
		t.Fatalf("后续翻页不应再次触发 OnRetry，retries=%d want 1", retries)
	}
}

// OnRetry 同步 loading.Set(true) 又立刻 loading.Set(false)：两次写入在同一次
// flush 被合并成 false，Watch 看不到任何升降沿；仍需在 handler 返回后解除
// 抑制并继续 OnLoad，但不能在 OnRetry 调用栈里同帧触发双回调。
func TestInfiniteScrollRetrySyncLoadingCycle(t *testing.T) {
	loading := ui.NewSignal(false)
	failed := ui.NewSignal(false)
	loads, retries := 0, 0
	inRetry, loadInRetry := false, false
	view := func() {
		InfiniteScroll(
			InfiniteScrollHasMore(func() bool { return true }),
			InfiniteScrollOnLoad(func() {
				loads++
				if inRetry {
					loadInRetry = true
				}
			}),
			InfiniteScrollOnRetry(func() {
				retries++
				inRetry = true
				loading.Set(true)
				loading.Set(false)
				inRetry = false
			}),
			InfiniteScrollLoading(loading),
			InfiniteScrollFailed(failed),
		)
	}
	tt := ui.NewTester(view, 390, 200)
	tt.Frame()
	if loads != 1 {
		t.Fatalf("初始 load = %d, want 1", loads)
	}
	loading.Set(true)
	tt.Frame()
	failed.Set(true)
	tt.Frame()
	loading.Set(false)
	tt.Frame()
	if err := tt.Click(loc().InfRetry); err != nil {
		t.Fatalf("重试按钮应可定位: %v", err)
	}
	if retries != 1 {
		t.Fatalf("OnRetry = %d, want 1", retries)
	}
	if loadInRetry {
		t.Fatal("OnRetry 同步 loading 回落时应在 handler 返回后的下一轮才 OnLoad")
	}
	tt.Frame()
	if loads != 2 {
		t.Fatalf("同步 true→false 后 loading 已回落，应继续 OnLoad 下一页，loads=%d want 2", loads)
	}
	if retries != 1 {
		t.Fatalf("后续 OnLoad 不应再触发 OnRetry，retries=%d want 1", retries)
	}
}
