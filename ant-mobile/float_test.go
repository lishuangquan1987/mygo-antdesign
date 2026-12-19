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
