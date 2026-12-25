package antmobile

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// popupSwipeFrame 构建一个 240×240 的 Popup，文本位于内容中心，供轻扫测试
// 定位起点。closeOnSwipe 选项仅在 set=true 时追加，以便测默认关闭。
func popupSwipeFrame(t *testing.T, pos PopupPosition, center bool, set, swipe bool) (*ui.Tester, *ui.Signal[bool], *int) {
	t.Helper()
	open := ui.NewSignal(true)
	closed := 0
	content := func() {
		ui.Column().Style(
			s.Width(240), s.Height(240),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			ui.Text("滑动手势内容")
		})
	}
	var view func()
	if center {
		opts := []PopupOption{PopupOnClose(func() { closed++ })}
		if set {
			opts = append(opts, PopupCloseOnSwipe(swipe))
		}
		view = func() { CenterPopup(open, content, opts...) }
	} else {
		opts := []PopupOption{PopupPositionOf(pos), PopupOnClose(func() { closed++ })}
		if set {
			opts = append(opts, PopupCloseOnSwipe(swipe))
		}
		view = func() { Popup(open, content, opts...) }
	}
	tt := ui.NewTester(view, 390, 500)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	tt.Advance(600 * time.Millisecond)
	return tt, open, &closed
}

// swipePopupText 从内容文本中心开始做一次快速纵/横向轻扫。Tester 的
// FingerMove 与 Advance 末尾都会各补一帧 16ms，拖动起点确认时也会落在下一
// 帧，因此按下后先一次移动到终点（触发拖动起点），再用 Advance(duration-48ms)
// 把松手时刻调到按压后 duration；duration <48ms 时松手落在 FingerMove
// 之后（实测 32ms）。
func swipePopupText(t *testing.T, tt *ui.Tester, dx, dy float32, duration time.Duration) {
	t.Helper()
	rect, ok := tt.Find("滑动手势内容")
	if !ok {
		t.Fatalf("找不到 Popup 内容文本：%v", tt.Texts())
	}
	from := ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}
	to := ui.Point{X: from.X + dx, Y: from.Y + dy}
	tt.FingerDown(from)
	tt.FingerMove(to)
	if duration > 48*time.Millisecond {
		tt.Advance(duration - 48*time.Millisecond)
	}
	tt.FingerUp(to)
	tt.Frame()
}

// TestUIUXPopupCloseOnSwipeDirections 对齐 antd-mobile 5.43.0 popup.js 的
// useDrag：axis:'y'，bottom 只认 swipeY=1（向下）、top 只认 swipeY=-1（向上）。
// 反向移动不关闭；左/右侧与 CenterPopup 的 enabled=false，不下发 closeOnSwipe
// 的关闭动作。
func TestUIUXPopupCloseOnSwipeDirections(t *testing.T) {
	cases := []struct {
		name       string
		pos        PopupPosition
		center     bool
		hasOption  bool
		swipeValue bool
		dx, dy     float32
		duration   time.Duration
		wantClosed bool
	}{
		{"bottom downward", PopupBottom, false, true, true, 0, 100, 80 * time.Millisecond, true},
		{"bottom upward no", PopupBottom, false, true, true, 0, -100, 80 * time.Millisecond, false},
		{"top upward", PopupTop, false, true, true, 0, -100, 80 * time.Millisecond, true},
		{"top downward no", PopupTop, false, true, true, 0, 100, 80 * time.Millisecond, false},
		{"bottom horizontal no", PopupBottom, false, true, true, 100, 0, 80 * time.Millisecond, false},
		{"bottom default false", PopupBottom, false, false, false, 0, 100, 80 * time.Millisecond, false},
		{"bottom explicit false", PopupBottom, false, true, false, 0, 100, 80 * time.Millisecond, false},
		{"left no", PopupLeft, false, true, true, 0, 100, 80 * time.Millisecond, false},
		{"right no", PopupRight, false, true, true, 0, 100, 80 * time.Millisecond, false},
		{"center no", PopupCenter, true, true, true, 0, 100, 80 * time.Millisecond, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tt, open, closed := popupSwipeFrame(t, tc.pos, tc.center, tc.hasOption, tc.swipeValue)
			defer tt.Close()
			swipePopupText(t, tt, tc.dx, tc.dy, tc.duration)
			gotClosed := !open.Peek()
			if gotClosed != tc.wantClosed {
				t.Errorf("open=%v wantClosed=%v（手势 dy=%v %v）", open.Peek(), tc.wantClosed, tc.dy, tc.duration)
			}
			wantCalls := 0
			if tc.wantClosed {
				wantCalls = 1
			}
			if *closed != wantCalls {
				t.Errorf("onClose 调用=%d want %d", *closed, wantCalls)
			}
		})
	}
}

// TestUIUXPopupCloseOnSwipeThresholds 探边界：默认 swipe 距离 50 DIP、时长
// 250ms、均速 0.5 DIP/ms 都是严格阈值；临界以下不关闭，达到只差 1ms 或 1 DIP
// 则可以关闭。松手取消（PointerCancel）不关闭。
func TestUIUXPopupCloseOnSwipeThresholds(t *testing.T) {
	cases := []struct {
		name       string
		dy         float32
		duration   time.Duration
		wantClosed bool
	}{
		{"distance exactly 50 rejected", 50, 40 * time.Millisecond, false},
		{"distance 51 accepted", 51, 40 * time.Millisecond, true},
		{"max duration exactly 250 rejected", 200, 250 * time.Millisecond, false},
		{"duration 249 accepted", 200, 249 * time.Millisecond, true},
		{"velocity exactly 0.5 rejected", 100, 200 * time.Millisecond, false},
		{"velocity above 0.5 accepted", 101, 200 * time.Millisecond, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tt, open, closed := popupSwipeFrame(t, PopupBottom, false, true, true)
			defer tt.Close()
			swipePopupText(t, tt, 0, tc.dy, tc.duration)
			if (!open.Peek()) != tc.wantClosed {
				t.Errorf("open=%v wantClosed=%v（dy=%v duration=%v）", open.Peek(), tc.wantClosed, tc.dy, tc.duration)
			}
			wantCalls := 0
			if tc.wantClosed {
				wantCalls = 1
			}
			if *closed != wantCalls {
				t.Errorf("onClose 调用=%d want %d", *closed, wantCalls)
			}
		})
	}

	t.Run("canceled swipe does not close", func(t *testing.T) {
		tt, open, closed := popupSwipeFrame(t, PopupBottom, false, true, true)
		defer tt.Close()
		rect, ok := tt.Find("滑动手势内容")
		if !ok {
			t.Fatal("找不到 Popup 内容文本")
		}
		from := rect.Center()
		tt.FingerDown(from)
		tt.Advance(40 * time.Millisecond)
		tt.FingerMove(ui.Point{X: from.X, Y: from.Y + 120})
		tt.FingerCancel()
		tt.Frame()
		if !open.Peek() {
			t.Error("PointerCancel 不应关闭 Popup")
		}
		if *closed != 0 {
			t.Errorf("PointerCancel onClose=%d want 0", *closed)
		}
	})
}

// TestUIUXPopupCloseOnSwipeMouse：use-gesture 的 pointer 绑定对鼠标拖动同样
// 生效，不只触屏 Finger。水平方向的非关闭仍由上面的方向表覆盖。
func TestUIUXPopupCloseOnSwipeMouse(t *testing.T) {
	tt, open, closed := popupSwipeFrame(t, PopupBottom, false, true, true)
	defer tt.Close()
	rect, ok := tt.Find("滑动手势内容")
	if !ok {
		t.Fatal("找不到 Popup 内容文本")
	}
	from := rect.Center()
	to := ui.Point{X: from.X, Y: from.Y + 100}
	tt.PressButton(from, 0, 1)
	tt.MoveTo(to)
	tt.Advance(20 * time.Millisecond)
	tt.ReleaseButton(to, 0)
	tt.Frame()
	if open.Peek() || *closed != 1 {
		t.Errorf("鼠标向下轻扫后 open=%v onClose=%d，want false/1", open.Peek(), *closed)
	}
}

// TestUIUXPopupCloseOnSwipeKeepsContentClicks：给遮罩+内容根节点挂垂直 DragAxis
// 后，普通点击仍要落到弹层内按钮，不会把整个 Popup 变成不可点。
func TestUIUXPopupCloseOnSwipeKeepsContentClicks(t *testing.T) {
	open := ui.NewSignal(true)
	closed, clicks := 0, 0
	tt := ui.NewTester(func() {
		Popup(open, func() {
			Button("弹层内部按钮", ButtonOnClick(func() { clicks++ }))
		}, PopupPositionOf(PopupBottom), PopupCloseOnSwipe(true), PopupOnClose(func() { closed++ }))
	}, 390, 500)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if err := tt.Click("弹层内部按钮"); err != nil {
		t.Fatalf("点击弹层内部按钮失败：%v", err)
	}
	tt.Frame()
	if clicks != 1 || closed != 0 || !open.Peek() {
		t.Errorf("普通点击后 clicks=%d closed=%d open=%v，want 1/0/true", clicks, closed, open.Peek())
	}
}
