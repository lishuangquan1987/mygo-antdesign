package antmobile

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// PageIndicator 受控切换。
func TestPageIndicator(t *testing.T) {
	page := ui.NewSignal(0)
	view := func() {
		PageIndicator(page, 5)
	}
	ui.NewTester(view, 200, 40).Frame()
	page.Set(2)
}

func TestPageIndicatorNilSignal(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nil 信号应 panic")
		}
	}()
	view := func() {
		PageIndicator(nil, 3)
	}
	ui.NewTester(view, 100, 30).Frame()
}

// Swiper 受控翻页（页面按需构建）。
func TestSwiper(t *testing.T) {
	page := ui.NewSignal(0)
	view := func() {
		Swiper(page, 3, func(i int) {
			ui.Textf("第 %d 页", i+1)
		}, SwiperHeightDIP(120))
	}
	tt := ui.NewTester(view, 390, 160)
	tt.Frame()
	if err := tt.Click("第 1 页"); err != nil {
		t.Fatalf("第 1 页应可定位: %v", err)
	}
	page.Set(1)
	// PageView 用弹簧过渡把第 2 页滑入窗口。
	tt.Advance(600 * time.Millisecond)
	// 页面内容随信号重建。
	if err := tt.Click("第 2 页"); err != nil {
		t.Errorf("切页后第 2 页应可定位: %v", err)
	}
}

func TestSwiperNilSignal(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nil 信号应 panic")
		}
	}()
	view := func() {
		Swiper(nil, 2, func(int) {})
	}
	ui.NewTester(view, 200, 80).Frame()
}

// SwipeAction 构建（按钮组 + 内容）。
func TestSwipeAction(t *testing.T) {
	deleted := false
	view := func() {
		SwipeAction(func() {
			List([]ListItem{{Title: "左滑我"}})
		}, SwipeActionRight(SwipeActionAction{
			Text:       "删除",
			Background: Dark().Danger,
			OnTap:      func() { deleted = true },
		}))
	}
	tt := ui.NewTester(view, 390, 120)
	tt.Frame()
	// 未滑动时操作按钮收起，不可点击。
	if err := tt.Click("删除"); err == nil {
		t.Error("未滑动时不应露出操作按钮")
	}
	// 手指从右向左滑开内容区，松手吸附露出右侧按钮。
	tt.FingerDown(ui.Point{X: 320, Y: 30})
	tt.FingerMove(ui.Point{X: 250, Y: 30})
	tt.FingerMove(ui.Point{X: 180, Y: 30})
	tt.FingerUp(ui.Point{X: 180, Y: 30})
	tt.Advance(600 * time.Millisecond)
	if err := tt.Click("删除"); err != nil {
		t.Fatalf("操作按钮应可定位: %v", err)
	}
	if !deleted {
		t.Error("操作回调应触发")
	}
}

// PullToRefresh 状态行随信号出现。
func TestPullToRefresh(t *testing.T) {
	refreshing := ui.NewSignal(false)
	view := func() {
		PullToRefresh(refreshing, func() {
			List([]ListItem{{Title: "列表"}})
		}, PullToRefreshOnRefresh(func() {}))
	}
	tt := ui.NewTester(view, 390, 300)
	tt.Frame()
	if err := tt.Click(loc().PullLoading); err == nil {
		t.Error("未刷新时不应显示加载文案")
	}
	refreshing.Set(true)
	tt.Frame()
	if err := tt.Click(loc().PullLoading); err != nil {
		t.Errorf("刷新中应显示加载文案: %v", err)
	}
}

func TestPullToRefreshNilSignal(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nil 信号应 panic")
		}
	}()
	view := func() {
		PullToRefresh(nil, func() {})
	}
	ui.NewTester(view, 200, 100).Frame()
}
