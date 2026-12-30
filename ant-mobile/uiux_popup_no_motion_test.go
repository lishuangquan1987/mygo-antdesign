package antmobile

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 本文件守护 Popup / CenterPopup / Dialog 的无动效收尾路径：
//   - 系统 ReduceMotion + PopupShowMask(false)（bottom/top/left/right）：目标帧
//     不再产生 Transitioning true→false，afterShow / afterClose 仍须各一次，
//     隐藏后背景可达可点、焦点归还、无残留 timer/帧；
//   - 关闭处理器内 ui.Current().DisableAnimations() + open.Set(false)（Center+
//     mask 与 bottom）：不依赖下一次脏重绘即可完成收尾与 Modal 解除；
//   - 初始 open=true 不调 afterShow、close before shown 不调 afterClose、无动效
//     快速开合/退场中重开取消 pending、卸载取消 pending；
//   - forceRender / destroyOnClose 在无动效下的保活/销毁语义不变；
//   - Dialog Esc / 关闭图标 / OnClose / 程序化关闭与 instant 关闭同样收尾；
//   - 有动效路径仍由 Watch(moving) 在停稳帧收尾，每轮 afterShow/afterClose
//     恰一次，不因无动效复核而重复或提前。
//
// 实现上目标帧看到 moving()==false 时只安排一次 After(0) 复核（见 popup.go
// checkSettled）。复核不请求新帧、不轮询：下一处理拍若仍静止则直接收尾；
// 若动画其实已启动，则由 moving Watch 接管并取消复核。
// MyGo beta.19 在 instant 退场 / 初始 open=true 的无动效退场目标帧可能还会
// 因焦点/可见状态的更新请求一次后续绘制：这里不断言目标帧 FrameRequested
// 必为 false，但 afterClose 与下一帧后仍必须无动画、无 timer、无帧请求，避免
// 把一次收束绘制误判成死循环。

// uiuxNoMotionPump 手动跑 n 帧（Tester 时钟随 Frame 前进 16ms）。
func uiuxNoMotionPump(tt *ui.Tester, n int) {
	for i := 0; i < n; i++ {
		tt.Frame()
	}
}

// uiuxNoMotionWaitFor 逐帧推进直到 done 成立或超过 max 帧，返回推进的帧数。
func uiuxNoMotionWaitFor(t *testing.T, tt *ui.Tester, what string, max int, done func() bool) int {
	t.Helper()
	for i := 0; i <= max; i++ {
		if done() {
			return i
		}
		if i < max {
			tt.Frame()
		}
	}
	t.Fatalf("%s: %d 帧内未完成", what, max)
	return max + 1
}

// uiuxNoMotionContent 返回带文本与按钮的弹层内容（按钮可点击、可进入读屏）。
func uiuxNoMotionContent(text, button string, onClick func()) func() {
	if onClick == nil {
		onClick = func() {}
	}
	return func() {
		ui.Column().Style(s.Width(s.Fill), s.AlignSelf(s.Stretch)).Children(func() {
			ui.Text(text)
			Button(button, ButtonOnClick(onClick))
		})
	}
}

// uiuxNoMotionAssertHidden 断言内容已隐藏：文本/按钮不可见不可查找、不进读屏、
// 不可点击。调用方随后还应断言背景恢复可达可点与焦点归还。
func uiuxNoMotionAssertHidden(t *testing.T, tt *ui.Tester, texts, buttons []string) {
	t.Helper()
	for _, x := range append(append([]string(nil), texts...), buttons...) {
		if tt.HasText(x) {
			t.Fatalf("隐藏后不应命中文本 %q: texts=%v", x, tt.Texts())
		}
		if _, ok := tt.Find(x); ok {
			t.Fatalf("隐藏后不应可查找 %q", x)
		}
	}
	for _, b := range buttons {
		if _, ok := tt.AccessNamed(b); ok {
			t.Fatalf("隐藏后按钮 %q 不应进入读屏树", b)
		}
		if err := tt.Click(b); err == nil {
			t.Fatalf("隐藏后按钮 %q 不应可点击", b)
		}
	}
}

// uiuxNoMotionAssertBackground 断言背景按钮在读屏树中且可点，并核对点击次数。
func uiuxNoMotionAssertBackground(t *testing.T, tt *ui.Tester, clicks *int, want int) {
	t.Helper()
	if _, ok := tt.AccessByRole(ui.RoleButton, "背景按钮"); !ok {
		t.Fatalf("关闭后背景按钮应恢复可达: access=%v", tt.AccessAll())
	}
	if err := tt.Click("背景按钮"); err != nil {
		t.Fatalf("关闭后背景按钮应可点击: %v", err)
	}
	if *clicks != want {
		t.Fatalf("背景按钮点击次数 = %d，want %d", *clicks, want)
	}
}

// uiuxNoMotionAssertFocusReturned 断言焦点已归还触发按钮「打开弹层」。
func uiuxNoMotionAssertFocusReturned(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	if !tt.Focused("打开弹层") {
		t.Fatalf("%s: 焦点应归还触发按钮，实际焦点=%v", what, uiuxKeepaliveFocusedNames(tt))
	}
}

// TestUIUXMobilePopupNoMotionReduceMotionNoMask 覆盖系统 ReduceMotion 且
// PopupShowMask(false) 的四个方向：打开后 afterShow 恰一次，关闭后 afterClose
// 恰一次；目标帧只安排一次 After(0) 复核、不请求重绘；收尾内容隐藏、背景恢复
// 可点/读屏、焦点归还，推进多帧与 600ms 后无 timer/帧残留。
func TestUIUXMobilePopupNoMotionReduceMotionNoMask(t *testing.T) {
	for _, tc := range []struct {
		name string
		pos  PopupPosition
	}{
		{"bottom", PopupBottom},
		{"top", PopupTop},
		{"left", PopupLeft},
		{"right", PopupRight},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			var (
				tt                  *ui.Tester
				shows, closes       int
				bgClicks            int
				showAnimating       bool
				closeAnimating      bool
				showOpen, closeOpen bool
				showTimers          int
				showFrameRequested  bool
				openAt, closeAt     time.Time
				showAt, closeCbAt   time.Time
			)
			firstWatch := true
			tt = uiuxKeepaliveShell(open, func() {
				ui.Watch(open.Get, func(on, _ bool) {
					if firstWatch {
						firstWatch = false
						return
					}
					if on {
						openAt = ui.Current().Now()
					} else {
						closeAt = ui.Current().Now()
					}
				})
				Popup(open, uiuxNoMotionContent("无动效内容", "弹层按钮", nil),
					PopupPositionOf(tc.pos),
					PopupShowMask(false),
					PopupAfterShow(func() {
						shows++
						showAt = ui.Current().Now()
						showOpen = open.Get()
						showAnimating = tt.Animating()
						showTimers = tt.Timers()
						showFrameRequested = tt.FrameRequested()
					}),
					PopupAfterClose(func() {
						closes++
						closeCbAt = ui.Current().Now()
						closeOpen = open.Get()
						closeAnimating = tt.Animating()
					}),
				)
			}, &bgClicks)
			defer tt.Close()

			// 系统 ReduceMotion 从打开前启用并走两帧，让偏好重绘落地。
			tt.SetReduceMotion(true)
			tt.Frame()
			tt.Frame()
			if shows != 0 || closes != 0 || tt.HasText("无动效内容") {
				t.Fatalf("初始状态异常: shows=%d closes=%d has=%v", shows, closes, tt.HasText("无动效内容"))
			}
			uiuxLifecycleIdle(t, tt, tc.name+" 初始")

			if err := tt.Click("打开弹层"); err != nil {
				t.Fatalf("打开弹层失败: %v", err)
			}
			if !open.Get() || shows != 0 {
				t.Fatalf("打开首帧: open=%v shows=%d", open.Get(), shows)
			}
			// Click 自带一帧（Enter 布局）；下一帧是 Shown 目标帧：无 Transitioning
			// 跃迁，目标帧只安排一次 After(0) 复核，不请求重绘。
			tt.Frame()
			if shows != 0 {
				t.Fatalf("Shown 目标帧不应提前 afterShow: %d", shows)
			}
			if tt.Animating() || tt.FrameRequested() {
				t.Fatalf("无动效目标帧不应有动画/请求重绘: anim=%v frame=%v", tt.Animating(), tt.FrameRequested())
			}
			if n := tt.Timers(); n != 1 {
				t.Fatalf("无动效目标帧应只有一次复核 timer: %d", n)
			}
			// 下一处理拍（下一帧开头运行 timer）复核仍静止 → afterShow。
			tt.Frame()
			if shows != 1 || !tt.HasText("无动效内容") {
				t.Fatalf("复核后 afterShow 应恰一次且内容可见: shows=%d texts=%v", shows, tt.Texts())
			}
			if showAnimating || !showOpen || showTimers != 0 || showFrameRequested {
				t.Fatalf("afterShow 回调时状态不符: anim=%v open=%v timers=%d frame=%v",
					showAnimating, showOpen, showTimers, showFrameRequested)
			}
			uiuxLifecycleIdle(t, tt, tc.name+" 入场后")

			// 再次推进多帧不得重复 afterShow。
			uiuxNoMotionPump(tt, 6)
			if shows != 1 || closes != 0 {
				t.Fatalf("入场静止后计数漂移: shows=%d closes=%d", shows, closes)
			}

			// 关闭：退场目标帧（下一帧）只安排复核，不提前 afterClose、不再请求重绘。
			open.Set(false)
			tt.Frame()
			if closes != 0 {
				t.Fatalf("退场目标帧不应提前 afterClose: %d", closes)
			}
			if tt.Animating() || tt.FrameRequested() {
				t.Fatalf("无动效退场目标帧不应有动画/请求重绘: anim=%v frame=%v", tt.Animating(), tt.FrameRequested())
			}
			if n := tt.Timers(); n != 1 {
				t.Fatalf("无动效退场目标帧应只有一次复核 timer: %d", n)
			}
			tt.Frame()
			if closes != 1 || open.Get() {
				t.Fatalf("复核后 afterClose 应恰一次: closes=%d open=%v", closes, open.Get())
			}
			if closeAnimating || closeOpen || tt.Animating() || tt.Timers() != 0 || tt.FrameRequested() {
				t.Fatalf("afterClose 回调时状态不符: anim=%v open=%v timers=%d frame=%v",
					closeAnimating, closeOpen, tt.Timers(), tt.FrameRequested())
			}
			uiuxNoMotionAssertHidden(t, tt, []string{"无动效内容"}, []string{"弹层按钮"})
			uiuxNoMotionAssertFocusReturned(t, tt, tc.name+" 关闭")
			uiuxNoMotionAssertBackground(t, tt, &bgClicks, 1)
			uiuxLifecycleIdle(t, tt, tc.name+" 关闭后")
			t.Logf("%s no-motion: open→afterShow=%v (Shown target frame + 1 After(0) tick), close→afterClose=%v (exit target frame + 1 After(0) tick); showTimers=%d showFrameRequested=%v; closeTimers=0 bgClickable=true focusReturned=true",
				tc.name, showAt.Sub(openAt), closeCbAt.Sub(closeAt), showTimers, showFrameRequested)

			// 数十帧 + 600ms 后计数不变、无 timer/帧残留。
			uiuxNoMotionPump(tt, 32)
			tt.Advance(600 * time.Millisecond)
			tt.Frame()
			if shows != 1 || closes != 1 {
				t.Fatalf("长静止后回调计数漂移: shows=%d closes=%d", shows, closes)
			}
			uiuxLifecycleIdle(t, tt, tc.name+" 长静止后")
		})
	}
}

// TestUIUXMobilePopupNoMotionInstantClose 覆盖关闭处理器内
// ui.Current().DisableAnimations() 后 open.Set(false)：Center+mask 与 bottom
// 均在无 Transitioning 跃迁、无后续脏重绘时收尾；退场目标帧不请求重绘、只有
// 单次复核 timer，下一处理拍 afterClose 一次，Modal 解除、内容隐藏、背景可点、
// 焦点归还。
func TestUIUXMobilePopupNoMotionInstantClose(t *testing.T) {
	for _, tc := range []struct {
		name   string
		center bool
	}{
		{"center-mask", true},
		{"bottom-mask", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			var (
				tt                  *ui.Tester
				shows, closes       int
				bgClicks            int
				showAnimating       bool
				closeAnimating      bool
				showOpen, closeOpen bool
				showTimers          int
				showFrameRequested  bool
				openAt, closeAt     time.Time
				showAt, closeCbAt   time.Time
			)
			firstWatch := true
			tt = uiuxKeepaliveShell(open, func() {
				ui.Watch(open.Get, func(on, _ bool) {
					if firstWatch {
						firstWatch = false
						return
					}
					if on {
						openAt = ui.Current().Now()
					} else {
						closeAt = ui.Current().Now()
					}
				})
				content := uiuxNoMotionContent("即时关闭内容", "即时关闭", func() {
					ui.Current().DisableAnimations()
					open.Set(false)
				})
				opts := []PopupOption{
					PopupShowMask(true),
					PopupAfterShow(func() {
						shows++
						showAt = ui.Current().Now()
						showOpen = open.Get()
						showAnimating = tt.Animating()
						showTimers = tt.Timers()
						showFrameRequested = tt.FrameRequested()
					}),
					PopupAfterClose(func() {
						closes++
						closeCbAt = ui.Current().Now()
						closeOpen = open.Get()
						closeAnimating = tt.Animating()
					}),
				}
				if tc.center {
					CenterPopup(open, content, opts...)
				} else {
					all := append([]PopupOption{PopupPositionOf(PopupBottom)}, opts...)
					Popup(open, content, all...)
				}
			}, &bgClicks)
			defer tt.Close()

			// 正常有动效入场并停稳，确保 instant 关闭时之前动效已结束（复现 F1 第二路径）。
			if err := tt.Click("打开弹层"); err != nil {
				t.Fatalf("打开弹层失败: %v", err)
			}
			if shows != 0 || !tt.Animating() {
				t.Fatalf("打开首帧应仍在动画且未 afterShow: shows=%d anim=%v", shows, tt.Animating())
			}
			uiuxLifecycleSettle(t, tt)
			if shows != 1 || closes != 0 {
				t.Fatalf("入场停稳: shows=%d closes=%d", shows, closes)
			}
			if showAnimating || !showOpen || showTimers != 0 || showFrameRequested {
				t.Fatalf("afterShow 回调状态不符: anim=%v open=%v timers=%d frame=%v",
					showAnimating, showOpen, showTimers, showFrameRequested)
			}

			// instant 关闭：Click 自带退场目标帧（e.instant 下直接跳终点），之后
			// 没有 Transitioning 跃迁，也不应有任何脏重绘请求。
			if err := tt.Click("即时关闭"); err != nil {
				t.Fatalf("点击即时关闭失败: %v", err)
			}
			if open.Get() || closes != 0 {
				t.Fatalf("instant 关闭后应立即 open=false 且尚未 afterClose: open=%v closes=%d", open.Get(), closes)
			}
			if tt.Animating() {
				t.Fatalf("instant 退场目标帧不应有动画: anim=%v", tt.Animating())
			}
			if n := tt.Timers(); n != 1 {
				t.Fatalf("instant 退场目标帧应只有一次复核 timer: %d", n)
			}
			tt.Frame()
			if closes != 1 || shows != 1 {
				t.Fatalf("instant 收尾 afterClose 应恰一次: closes=%d shows=%d", closes, shows)
			}
			if closeAnimating || closeOpen || tt.Animating() || tt.Timers() != 0 || tt.FrameRequested() {
				t.Fatalf("afterClose 回调时状态不符: anim=%v open=%v timers=%d frame=%v",
					closeAnimating, closeOpen, tt.Timers(), tt.FrameRequested())
			}
			uiuxNoMotionAssertHidden(t, tt, []string{"即时关闭内容"}, []string{"即时关闭"})
			uiuxNoMotionAssertFocusReturned(t, tt, tc.name+" instant 关闭")
			uiuxNoMotionAssertBackground(t, tt, &bgClicks, 1)
			uiuxLifecycleIdle(t, tt, tc.name+" instant 关闭后")
			t.Logf("%s instant-close: open→afterShow=%v (animated), click→afterClose=%v (exit target frame + 1 After(0) tick; one settling repaint allowed by beta.19); afterClose timers=0; bgClickable=true focusReturned=true",
				tc.name, showAt.Sub(openAt), closeCbAt.Sub(closeAt))

			uiuxNoMotionPump(tt, 24)
			tt.Advance(600 * time.Millisecond)
			tt.Frame()
			if shows != 1 || closes != 1 {
				t.Fatalf("长静止后计数漂移: shows=%d closes=%d", shows, closes)
			}
			uiuxLifecycleIdle(t, tt, tc.name+" instant 长静止后")
		})
	}
}

// TestUIUXMobilePopupNoMotionInitialOpen 覆盖初始 open=true + 系统 ReduceMotion：
// 直接显示终态、不调用 afterShow、无动画/timer/请求帧；无动效关闭仍 afterClose
// 一次并释放背景。
func TestUIUXMobilePopupNoMotionInitialOpen(t *testing.T) {
	open := ui.NewSignal(true)
	var (
		tt             *ui.Tester
		shows, closes  int
		bgClicks       int
		closeAnimating bool
	)
	tt = ui.NewTesterWith(func() {
		Apply(Light())
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Hex("#ffffff")),
		).Children(func() {
			Button("背景按钮", ButtonOnClick(func() { bgClicks++ }))
			Popup(open, uiuxNoMotionContent("初始无动效内容", "初始内容按钮", nil),
				PopupPositionOf(PopupBottom),
				PopupShowMask(false),
				PopupAfterShow(func() {
					shows++
				}),
				PopupAfterClose(func() {
					closes++
					closeAnimating = tt.Animating()
				}),
			)
			ui.Text("页脚标记")
		})
	}, 390, 480, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	if shows != 0 || closes != 0 {
		t.Fatalf("初始 open=true 不应调用 afterShow/afterClose: shows=%d closes=%d", shows, closes)
	}
	if !tt.HasText("初始无动效内容") || !tt.HasText("初始内容按钮") {
		t.Fatalf("初始 open=true 应直接显示内容: %v", tt.Texts())
	}
	if tt.Animating() || tt.Timers() != 0 || tt.FrameRequested() {
		t.Fatalf("初始 open=true 无动效应为直接终态: anim=%v timers=%d frame=%v",
			tt.Animating(), tt.Timers(), tt.FrameRequested())
	}
	uiuxLifecycleIdle(t, tt, "初始 open=true 无动效")

	// 关闭：退场目标帧不调 afterClose，下一处理拍恰一次并隐藏。
	open.Set(false)
	tt.Frame()
	if closes != 0 || tt.Animating() {
		t.Fatalf("初始关闭退场目标帧: closes=%d anim=%v", closes, tt.Animating())
	}
	if n := tt.Timers(); n != 1 {
		t.Fatalf("初始关闭退场目标帧应只有一次复核 timer: %d", n)
	}
	tt.Frame()
	if closes != 1 || closeAnimating || tt.Animating() || tt.Timers() != 0 || tt.FrameRequested() {
		t.Fatalf("初始 open=true 无动效关闭: closes=%d anim=%v timers=%d frame=%v",
			closes, tt.Animating(), tt.Timers(), tt.FrameRequested())
	}
	uiuxNoMotionAssertHidden(t, tt, []string{"初始无动效内容"}, []string{"初始内容按钮"})
	uiuxNoMotionAssertBackground(t, tt, &bgClicks, 1)
	uiuxLifecycleIdle(t, tt, "初始 open=true 无动效关闭后")
	uiuxNoMotionPump(tt, 32)
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	if shows != 0 || closes != 1 {
		t.Fatalf("初始 open=true 长静止后计数漂移: shows=%d closes=%d", shows, closes)
	}
	uiuxLifecycleIdle(t, tt, "初始 open=true 长静止后")
}

// TestUIUXMobilePopupNoMotionRapidToggle 覆盖无动效快速开合：
//   - close before shown：同 tick 开→关不调 afterShow/afterClose，也不留下内容/timer；
//   - 退场目标帧后重开（复核 timer 尚 pending）：取消旧 afterClose/复核，重开只调
//     afterShow，最终关闭只调一次 afterClose；
//   - 同 tick 开→关→开：重开取消未投递的 pending，afterShow 恰一次。
func TestUIUXMobilePopupNoMotionRapidToggle(t *testing.T) {
	mk := func() (*ui.Tester, *ui.Signal[bool], *int, *int, *int) {
		open := ui.NewSignal(false)
		shows, closes := 0, 0
		bgClicks := 0
		tt := uiuxKeepaliveShell(open, func() {
			Popup(open, uiuxNoMotionContent("快速无动效内容", "快速内容按钮", nil),
				PopupPositionOf(PopupBottom),
				PopupShowMask(false),
				PopupAfterShow(func() { shows++ }),
				PopupAfterClose(func() { closes++ }),
			)
		}, &bgClicks)
		tt.SetReduceMotion(true)
		tt.Frame()
		tt.Frame()
		return tt, open, &shows, &closes, &bgClicks
	}

	t.Run("close-before-shown", func(t *testing.T) {
		tt, open, shows, closes, _ := mk()
		defer tt.Close()
		open.Set(true)
		open.Set(false)
		uiuxNoMotionPump(tt, 12)
		if *shows != 0 || *closes != 0 || tt.HasText("快速无动效内容") {
			t.Fatalf("close before shown 不应回调/留下内容: shows=%d closes=%d has=%v",
				*shows, *closes, tt.HasText("快速无动效内容"))
		}
		uiuxLifecycleIdle(t, tt, "无动效 close before shown")

		// 恢复：正常显示后只 afterShow 一次，关闭只 afterClose 一次。
		open.Set(true)
		uiuxNoMotionWaitFor(t, tt, "恢复打开 afterShow", 8, func() bool { return *shows == 1 })
		if *shows != 1 || *closes != 0 {
			t.Fatalf("恢复打开计数: shows=%d closes=%d", *shows, *closes)
		}
		uiuxLifecycleIdle(t, tt, "无动效恢复打开后")
		open.Set(false)
		uiuxNoMotionWaitFor(t, tt, "恢复关闭 afterClose", 8, func() bool { return *closes == 1 })
		if *shows != 1 || *closes != 1 {
			t.Fatalf("恢复关闭计数: shows=%d closes=%d", *shows, *closes)
		}
		uiuxLifecycleIdle(t, tt, "无动效恢复关闭后")
	})

	t.Run("reopen-cancels-pending-close", func(t *testing.T) {
		tt, open, shows, closes, _ := mk()
		defer tt.Close()
		open.Set(true)
		uiuxNoMotionWaitFor(t, tt, "首次 afterShow", 8, func() bool { return *shows == 1 })
		if *shows != 1 || *closes != 0 {
			t.Fatalf("首次打开计数: shows=%d closes=%d", *shows, *closes)
		}

		// 关闭目标帧后仅有单次复核 timer，afterClose 尚未投递；此时重开应取消
		// pending 的收尾（既不隐藏/卸载，也不迟到 afterClose）。
		open.Set(false)
		tt.Frame()
		if *closes != 0 || tt.Animating() || tt.FrameRequested() || tt.Timers() != 1 {
			t.Fatalf("退场目标帧 pending 状态: closes=%d anim=%v frame=%v timers=%d",
				*closes, tt.Animating(), tt.FrameRequested(), tt.Timers())
		}
		open.Set(true)
		uiuxNoMotionWaitFor(t, tt, "退场中重开 afterShow", 8, func() bool { return *shows == 2 })
		if *shows != 2 || *closes != 0 {
			t.Fatalf("退场中重开应取消旧 afterClose 并再次 afterShow: shows=%d closes=%d", *shows, *closes)
		}
		if !tt.HasText("快速无动效内容") {
			t.Fatalf("退场中重开内容应保留: %v", tt.Texts())
		}
		uiuxLifecycleIdle(t, tt, "无动效退场中重开后")

		// 最终关闭只投递这次 afterClose。
		open.Set(false)
		tt.Frame()
		if *closes != 0 {
			t.Fatalf("最终退场目标帧不应提前 afterClose: %d", *closes)
		}
		uiuxNoMotionWaitFor(t, tt, "最终 afterClose", 8, func() bool { return *closes == 1 })
		if *shows != 2 || *closes != 1 {
			t.Fatalf("最终关闭计数: shows=%d closes=%d", *shows, *closes)
		}
		uiuxNoMotionAssertHidden(t, tt, []string{"快速无动效内容"}, []string{"快速内容按钮"})
		uiuxLifecycleIdle(t, tt, "无动效最终关闭后")
	})

	t.Run("open-close-open-same-tick", func(t *testing.T) {
		tt, open, shows, closes, _ := mk()
		defer tt.Close()
		open.Set(true)
		open.Set(false)
		open.Set(true)
		uiuxNoMotionWaitFor(t, tt, "同 tick 开→关→开 afterShow", 8, func() bool { return *shows == 1 })
		uiuxNoMotionPump(tt, 8)
		if *shows != 1 || *closes != 0 {
			t.Fatalf("同 tick 开→关→开应只 afterShow 一次且无 afterClose: shows=%d closes=%d", *shows, *closes)
		}
		if !tt.HasText("快速无动效内容") {
			t.Fatalf("同 tick 开→关→开内容应显示: %v", tt.Texts())
		}
		uiuxLifecycleIdle(t, tt, "无动效同 tick 开→关→开后")
		open.Set(false)
		uiuxNoMotionWaitFor(t, tt, "同 tick 后最终关闭", 8, func() bool { return *closes == 1 })
		if *shows != 1 || *closes != 1 {
			t.Fatalf("同 tick 最终关闭计数: shows=%d closes=%d", *shows, *closes)
		}
		uiuxLifecycleIdle(t, tt, "无动效同 tick 最终关闭后")
	})
}

// TestUIUXMobilePopupNoMotionKeepAliveOptions 覆盖无动效下 forceRender /
// destroyOnClose：前者首帧预建隐藏内容、重开复用不重建；后者退场后卸载、
// 重开重建；两者 afterShow/afterClose 每轮恰一次且无残留 timer/帧。
func TestUIUXMobilePopupNoMotionKeepAliveOptions(t *testing.T) {
	t.Run("forceRender", func(t *testing.T) {
		open := ui.NewSignal(false)
		built, shows, closes := 0, 0, 0
		tt := uiuxKeepaliveShell(open, func() {
			Popup(open, func() {
				built++
				uiuxNoMotionContent("预建无动效内容", "预建无动效按钮", nil)()
			},
				PopupPositionOf(PopupBottom),
				PopupShowMask(false),
				PopupForceRender(true),
				PopupAfterShow(func() { shows++ }),
				PopupAfterClose(func() { closes++ }),
			)
		}, nil)
		defer tt.Close()
		tt.SetReduceMotion(true)
		tt.Frame()
		tt.Frame()
		if built != 1 || tt.HasText("预建无动效内容") {
			t.Fatalf("forceRender 首帧应预建且隐藏: built=%d has=%v", built, tt.HasText("预建无动效内容"))
		}
		uiuxLifecycleIdle(t, tt, "无动效 forceRender 初始隐藏")
		if err := tt.Click("打开弹层"); err != nil {
			t.Fatalf("打开失败: %v", err)
		}
		uiuxNoMotionWaitFor(t, tt, "forceRender afterShow", 8, func() bool { return shows == 1 })
		if built != 1 || shows != 1 || !tt.HasText("预建无动效内容") {
			t.Fatalf("forceRender 首次打开应复用预建内容: built=%d shows=%d", built, shows)
		}
		open.Set(false)
		uiuxNoMotionWaitFor(t, tt, "forceRender afterClose", 8, func() bool { return closes == 1 })
		if built != 1 || closes != 1 || tt.HasText("预建无动效内容") {
			t.Fatalf("forceRender 关闭应保持隐藏不销毁: built=%d closes=%d", built, closes)
		}
		uiuxNoMotionAssertHidden(t, tt, []string{"预建无动效内容"}, []string{"预建无动效按钮"})
		uiuxLifecycleIdle(t, tt, "无动效 forceRender 关闭后")
		if err := tt.Click("打开弹层"); err != nil {
			t.Fatalf("重开失败: %v", err)
		}
		uiuxNoMotionWaitFor(t, tt, "forceRender 重开 afterShow", 8, func() bool { return shows == 2 })
		if built != 1 || shows != 2 || !tt.HasText("预建无动效内容") {
			t.Fatalf("forceRender 重开应复用: built=%d shows=%d", built, shows)
		}
		uiuxLifecycleIdle(t, tt, "无动效 forceRender 重开后")
	})

	t.Run("destroyOnClose", func(t *testing.T) {
		open := ui.NewSignal(false)
		built, shows, closes := 0, 0, 0
		tt := uiuxKeepaliveShell(open, func() {
			Popup(open, func() {
				built++
				uiuxNoMotionContent("销毁无动效内容", "销毁无动效按钮", nil)()
			},
				PopupPositionOf(PopupBottom),
				PopupShowMask(false),
				PopupDestroyOnClose(true),
				PopupAfterShow(func() { shows++ }),
				PopupAfterClose(func() { closes++ }),
			)
		}, nil)
		defer tt.Close()
		tt.SetReduceMotion(true)
		tt.Frame()
		tt.Frame()
		if built != 0 || tt.HasText("销毁无动效内容") {
			t.Fatalf("destroyOnClose 初始不应构建: built=%d", built)
		}
		if err := tt.Click("打开弹层"); err != nil {
			t.Fatalf("打开失败: %v", err)
		}
		uiuxNoMotionWaitFor(t, tt, "destroyOnClose afterShow", 8, func() bool { return shows == 1 })
		if built != 1 || shows != 1 {
			t.Fatalf("destroyOnClose 首次打开: built=%d shows=%d", built, shows)
		}
		open.Set(false)
		uiuxNoMotionWaitFor(t, tt, "destroyOnClose afterClose", 8, func() bool { return closes == 1 })
		if built != 1 || closes != 1 || tt.HasText("销毁无动效内容") {
			t.Fatalf("destroyOnClose 关闭后应隐藏/卸载: built=%d closes=%d", built, closes)
		}
		uiuxNoMotionAssertHidden(t, tt, []string{"销毁无动效内容"}, []string{"销毁无动效按钮"})
		uiuxLifecycleIdle(t, tt, "无动效 destroyOnClose 关闭后")
		if err := tt.Click("打开弹层"); err != nil {
			t.Fatalf("重开失败: %v", err)
		}
		uiuxNoMotionWaitFor(t, tt, "destroyOnClose 重开 afterShow", 8, func() bool { return shows == 2 })
		if built != 2 || shows != 2 || !tt.HasText("销毁无动效内容") {
			t.Fatalf("destroyOnClose 重开应重建: built=%d shows=%d", built, shows)
		}
		uiuxLifecycleIdle(t, tt, "无动效 destroyOnClose 重开后")
	})
}

// TestUIUXMobilePopupNoMotionClosePaths 覆盖无动效下的其它关闭路径：
//   - CloseIcon + OnClose（showMask=false + ReduceMotion）：立即 OnClose、一次
//     afterClose、隐藏与焦点归还；
//   - Dialog + ReduceMotion + Esc：取消/OnClose 立即触发，退场收尾一次 afterClose，
//     Dialog 离开读屏树、焦点归还、背景可点；
//   - Dialog + DisableAnimations 关闭处理器：无 Transitioning 跃迁也能释放 Modal
//     并投递 afterClose。
func TestUIUXMobilePopupNoMotionClosePaths(t *testing.T) {
	t.Run("close-icon-onclose", func(t *testing.T) {
		open := ui.NewSignal(false)
		var (
			tt             *ui.Tester
			shows, closes  int
			onCloses       int
			bgClicks       int
			closeAnimating bool
			closeOpen      bool
			closeTimers    int
		)
		tt = uiuxKeepaliveShell(open, func() {
			Popup(open, uiuxNoMotionContent("关闭图标内容", "关闭图标内按钮", nil),
				PopupPositionOf(PopupBottom),
				PopupShowMask(false),
				PopupShowCloseIcon(true),
				PopupOnClose(func() { onCloses++ }),
				PopupAfterShow(func() { shows++ }),
				PopupAfterClose(func() {
					closes++
					closeOpen = open.Get()
					closeAnimating = tt.Animating()
					closeTimers = tt.Timers()
				}),
			)
		}, &bgClicks)
		defer tt.Close()
		tt.SetReduceMotion(true)
		tt.Frame()
		tt.Frame()
		if err := tt.Click("打开弹层"); err != nil {
			t.Fatalf("打开失败: %v", err)
		}
		uiuxNoMotionWaitFor(t, tt, "关闭图标前 afterShow", 8, func() bool { return shows == 1 })
		if shows != 1 || onCloses != 0 || closes != 0 {
			t.Fatalf("打开阶段计数: shows=%d onClose=%d closes=%d", shows, onCloses, closes)
		}

		if err := tt.Click(loc().Close); err != nil {
			t.Fatalf("点击关闭图标失败: %v", err)
		}
		if open.Get() || onCloses != 1 || closes != 0 {
			t.Fatalf("CloseIcon 应立即 OnClose 且先不 afterClose: open=%v onClose=%d closes=%d",
				open.Get(), onCloses, closes)
		}
		if tt.Animating() || tt.FrameRequested() {
			t.Fatalf("无动效 CloseIcon 退场目标帧不应有动画/请求重绘: anim=%v frame=%v",
				tt.Animating(), tt.FrameRequested())
		}
		if n := tt.Timers(); n != 1 {
			t.Fatalf("无动效 CloseIcon 退场目标帧应只有一次复核 timer: %d", n)
		}
		tt.Frame()
		if closes != 1 || shows != 1 || onCloses != 1 {
			t.Fatalf("CloseIcon 退场收尾计数: shows=%d closes=%d onClose=%d", shows, closes, onCloses)
		}
		if closeOpen || closeAnimating || closeTimers != 0 {
			t.Fatalf("CloseIcon afterClose 回调状态不符: open=%v anim=%v timers=%d",
				closeOpen, closeAnimating, closeTimers)
		}
		uiuxNoMotionAssertHidden(t, tt, []string{"关闭图标内容"}, []string{"关闭图标内按钮"})
		uiuxNoMotionAssertFocusReturned(t, tt, "CloseIcon 关闭")
		uiuxNoMotionAssertBackground(t, tt, &bgClicks, 1)
		uiuxLifecycleIdle(t, tt, "无动效 CloseIcon 关闭后")
	})

	t.Run("dialog-escape-reduce-motion", func(t *testing.T) {
		open := ui.NewSignal(false)
		var (
			tt                        *ui.Tester
			shows, closes             int
			onCloses, cancels         int
			bgClicks                  int
			closeAnimating, closeOpen bool
		)
		tt = uiuxKeepaliveShell(open, func() {
			Dialog(open, "无动效对话框标题", DialogContent("无动效对话框正文"),
				DialogOnCancel(func() { cancels++ }),
				DialogOnClose(func() { onCloses++ }),
				DialogAfterShow(func() { shows++ }),
				DialogAfterClose(func() {
					closes++
					closeOpen = open.Get()
					closeAnimating = tt.Animating()
				}),
			)
		}, &bgClicks)
		defer tt.Close()
		tt.SetReduceMotion(true)
		tt.Frame()
		tt.Frame()
		if err := tt.Click("打开弹层"); err != nil {
			t.Fatalf("打开 Dialog 失败: %v", err)
		}
		uiuxLifecycleSettle(t, tt)
		if shows != 1 || closes != 0 {
			t.Fatalf("Dialog ReduceMotion 入场: shows=%d closes=%d", shows, closes)
		}
		uiuxLifecycleIdle(t, tt, "Dialog ReduceMotion 入场后")
		tt.Key(0, ui.KeyEscape)
		if open.Get() || onCloses != 1 || cancels != 1 || closes != 0 {
			t.Fatalf("Dialog Esc 应立即关闭并先不 afterClose: open=%v onClose=%d cancel=%d afterClose=%d",
				open.Get(), onCloses, cancels, closes)
		}
		uiuxLifecycleSettle(t, tt)
		if closes != 1 {
			// 与有动效退场同样的下一处理拍投递。
			tt.Frame()
		}
		if closes != 1 || shows != 1 || closeOpen || closeAnimating {
			t.Fatalf("Dialog Esc 退场收尾: shows=%d closes=%d open=%v anim=%v",
				shows, closes, closeOpen, closeAnimating)
		}
		if _, ok := tt.AccessByRole(ui.RoleDialog, "无动效对话框标题"); ok || tt.HasText("无动效对话框正文") {
			t.Fatalf("Dialog Esc 关闭后仍可见/可读: %v", tt.Texts())
		}
		uiuxNoMotionAssertFocusReturned(t, tt, "Dialog Esc 关闭")
		uiuxNoMotionAssertBackground(t, tt, &bgClicks, 1)
		uiuxLifecycleIdle(t, tt, "Dialog Esc 关闭后")
	})

	t.Run("dialog-escape-instant", func(t *testing.T) {
		open := ui.NewSignal(false)
		var (
			tt                *ui.Tester
			shows, closes     int
			onCloses, cancels int
			bgClicks          int
			closeAnimating    bool
			closeOpen         bool
		)
		tt = uiuxKeepaliveShell(open, func() {
			// 让 Esc 触发的 open=false 在同一处理批里进入 instant 退场：
			// Watch 先于 Dialog 内部 Popup 的 open Watch 运行（同一 flush 顺序）。
			first := true
			ui.Watch(open.Get, func(on, _ bool) {
				if first {
					first = false
					return
				}
				if !on {
					ui.Current().DisableAnimations()
				}
			})
			Dialog(open, "即时 Esc 标题", DialogContent("即时 Esc 正文"),
				DialogOnCancel(func() { cancels++ }),
				DialogOnClose(func() { onCloses++ }),
				DialogAfterShow(func() { shows++ }),
				DialogAfterClose(func() {
					closes++
					closeOpen = open.Get()
					closeAnimating = tt.Animating()
				}),
			)
		}, &bgClicks)
		defer tt.Close()
		if err := tt.Click("打开弹层"); err != nil {
			t.Fatalf("打开 Dialog 失败: %v", err)
		}
		uiuxLifecycleSettle(t, tt)
		if shows != 1 || closes != 0 {
			t.Fatalf("Dialog 入场: shows=%d closes=%d", shows, closes)
		}
		tt.Key(0, ui.KeyEscape)
		if open.Get() || onCloses != 1 || cancels != 1 || closes != 0 {
			t.Fatalf("Dialog Esc 应立即关闭并先不 afterClose: open=%v onClose=%d cancel=%d closes=%d",
				open.Get(), onCloses, cancels, closes)
		}
		if tt.Animating() || tt.FrameRequested() {
			t.Fatalf("instant Esc 退场目标帧不应有动画/请求重绘: anim=%v frame=%v",
				tt.Animating(), tt.FrameRequested())
		}
		if n := tt.Timers(); n != 1 {
			t.Fatalf("instant Esc 退场目标帧应只有一次复核 timer: %d", n)
		}
		tt.Frame()
		if closes != 1 || shows != 1 || closeOpen || closeAnimating {
			t.Fatalf("instant Esc 收尾: shows=%d closes=%d open=%v anim=%v",
				shows, closes, closeOpen, closeAnimating)
		}
		if _, ok := tt.AccessByRole(ui.RoleDialog, "即时 Esc 标题"); ok || tt.HasText("即时 Esc 正文") {
			t.Fatalf("instant Esc 关闭后仍可见/可读: %v", tt.Texts())
		}
		uiuxNoMotionAssertFocusReturned(t, tt, "Dialog instant Esc 关闭")
		uiuxNoMotionAssertBackground(t, tt, &bgClicks, 1)
		uiuxLifecycleIdle(t, tt, "Dialog instant Esc 关闭后")
	})

	t.Run("dialog-instant-close", func(t *testing.T) {
		open := ui.NewSignal(false)
		var (
			tt             *ui.Tester
			shows, closes  int
			bgClicks       int
			closeAnimating bool
			closeOpen      bool
		)
		tt = uiuxKeepaliveShell(open, func() {
			Dialog(open, "即时对话框标题", DialogContent("即时对话框正文"),
				DialogBody(func(body ui.Element) {
					body.Children(func() {
						Button("对话框即时关闭", ButtonOnClick(func() {
							ui.Current().DisableAnimations()
							open.Set(false)
						}))
					})
				}),
				DialogAfterShow(func() { shows++ }),
				DialogAfterClose(func() {
					closes++
					closeOpen = open.Get()
					closeAnimating = tt.Animating()
				}),
			)
		}, &bgClicks)
		defer tt.Close()
		if err := tt.Click("打开弹层"); err != nil {
			t.Fatalf("打开 Dialog 失败: %v", err)
		}
		uiuxLifecycleSettle(t, tt)
		if shows != 1 || closes != 0 {
			t.Fatalf("Dialog 正常入场: shows=%d closes=%d", shows, closes)
		}
		// instant 关闭：Click 自带退场目标帧；之后不请求重绘，只有一次 After(0)。
		if err := tt.Click("对话框即时关闭"); err != nil {
			t.Fatalf("点击对话框即时关闭失败: %v", err)
		}
		if open.Get() || closes != 0 {
			t.Fatalf("Dialog instant 关闭应立即 open=false 且先不 afterClose: open=%v closes=%d", open.Get(), closes)
		}
		if tt.Animating() || tt.FrameRequested() {
			t.Fatalf("Dialog instant 退场目标帧不应有动画/请求重绘: anim=%v frame=%v",
				tt.Animating(), tt.FrameRequested())
		}
		if n := tt.Timers(); n != 1 {
			t.Fatalf("Dialog instant 退场目标帧应只有一次复核 timer: %d", n)
		}
		tt.Frame()
		if closes != 1 || shows != 1 || closeOpen || closeAnimating {
			t.Fatalf("Dialog instant 收尾: shows=%d closes=%d open=%v anim=%v",
				shows, closes, closeOpen, closeAnimating)
		}
		if _, ok := tt.AccessByRole(ui.RoleDialog, "即时对话框标题"); ok || tt.HasText("即时对话框正文") || tt.HasText("对话框即时关闭") {
			t.Fatalf("Dialog instant 关闭后仍可见/可读: %v", tt.Texts())
		}
		if _, ok := tt.AccessNamed("对话框即时关闭"); ok {
			t.Fatalf("Dialog instant 关闭后内按钮仍在读屏树")
		}
		uiuxNoMotionAssertFocusReturned(t, tt, "Dialog instant 关闭")
		uiuxNoMotionAssertBackground(t, tt, &bgClicks, 1)
		uiuxLifecycleIdle(t, tt, "Dialog instant 关闭后")
	})
}

// TestUIUXMobilePopupNoMotionUnmount 覆盖无动效下组件卸载：打开着卸载不迟到
// afterClose；入场复核前卸载不迟到 afterShow；退场目标帧复核 pending 时卸载
// 取消该复核 timer/afterClose，静止后无 timer/帧。
func TestUIUXMobilePopupNoMotionUnmount(t *testing.T) {
	mk := func() (*ui.Tester, *ui.Signal[bool], *ui.Signal[bool], *int, *int) {
		open := ui.NewSignal(false)
		mounted := ui.NewSignal(true)
		shows, closes := 0, 0
		tt := ui.NewTester(func() {
			Apply(Light())
			ui.Column().Style(
				s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Hex("#ffffff")),
			).Children(func() {
				Button("打开弹层", ButtonOnClick(func() { open.Set(true) }))
				ui.Show(mounted, func() {
					Popup(open, uiuxNoMotionContent("卸载无动效内容", "卸载无动效按钮", nil),
						PopupPositionOf(PopupBottom),
						PopupShowMask(false),
						PopupAfterShow(func() { shows++ }),
						PopupAfterClose(func() { closes++ }),
					)
				})
			})
		}, 390, 300)
		tt.Frame()
		tt.Frame()
		tt.SetLocale("zh-Hans")
		tt.SetReduceMotion(true)
		tt.Frame()
		tt.Frame()
		return tt, open, mounted, &shows, &closes
	}

	t.Run("unmount-while-open", func(t *testing.T) {
		tt, _, mounted, shows, closes := mk()
		defer tt.Close()
		if err := tt.Click("打开弹层"); err != nil {
			t.Fatal(err)
		}
		uiuxNoMotionWaitFor(t, tt, "打开 afterShow", 8, func() bool { return *shows == 1 })
		mounted.Set(false)
		uiuxNoMotionPump(tt, 4)
		tt.Advance(100 * time.Millisecond)
		tt.Frame()
		if *shows != 1 || *closes != 0 {
			t.Fatalf("打开着卸载不应迟到回调: shows=%d closes=%d", *shows, *closes)
		}
		if tt.HasText("卸载无动效内容") {
			t.Fatalf("卸载后内容应消失: %v", tt.Texts())
		}
		uiuxLifecycleIdle(t, tt, "无动效打开着卸载后")
	})

	t.Run("unmount-during-enter-review", func(t *testing.T) {
		tt, _, mounted, shows, closes := mk()
		defer tt.Close()
		if err := tt.Click("打开弹层"); err != nil {
			t.Fatal(err)
		}
		// Click 自带 Enter 帧；下一帧是 Shown 目标帧（已排单次复核）。
		tt.Frame()
		if *shows != 0 || tt.Timers() != 1 {
			t.Fatalf("入场复核 pending 状态: shows=%d timers=%d", *shows, tt.Timers())
		}
		mounted.Set(false)
		uiuxNoMotionPump(tt, 4)
		tt.Advance(100 * time.Millisecond)
		tt.Frame()
		if *shows != 0 || *closes != 0 {
			t.Fatalf("入场复核前卸载不应迟到回调: shows=%d closes=%d", *shows, *closes)
		}
		if tt.HasText("卸载无动效内容") {
			t.Fatalf("入场卸载后内容应消失: %v", tt.Texts())
		}
		uiuxLifecycleIdle(t, tt, "无动效入场复核前卸载后")
	})

	t.Run("unmount-during-exit-review", func(t *testing.T) {
		tt, open, mounted, shows, closes := mk()
		defer tt.Close()
		if err := tt.Click("打开弹层"); err != nil {
			t.Fatal(err)
		}
		uiuxNoMotionWaitFor(t, tt, "打开 afterShow", 8, func() bool { return *shows == 1 })
		open.Set(false)
		tt.Frame()
		if *closes != 0 || tt.Timers() != 1 {
			t.Fatalf("退场复核 pending 状态: closes=%d timers=%d", *closes, tt.Timers())
		}
		mounted.Set(false)
		uiuxNoMotionPump(tt, 4)
		tt.Advance(600 * time.Millisecond)
		tt.Frame()
		if *shows != 1 || *closes != 0 {
			t.Fatalf("退场复核 pending 时卸载不应迟到回调: shows=%d closes=%d", *shows, *closes)
		}
		if tt.HasText("卸载无动效内容") {
			t.Fatalf("退场卸载后内容应消失: %v", tt.Texts())
		}
		uiuxLifecycleIdle(t, tt, "无动效退场复核时卸载后")
	})
}

// TestUIUXMobilePopupNoMotionNoLeak 重复多轮无动效开→关，并在每次回调后与
// 数十帧 + 600ms 静止后断言：回调每轮恰一次、无动画/timer/帧请求，且空闲帧
// 不产生任何布局/绘制（Stats.Frames 不再增长）。
func TestUIUXMobilePopupNoMotionNoLeak(t *testing.T) {
	open := ui.NewSignal(false)
	var tt *ui.Tester
	shows, closes := 0, 0
	bgClicks := 0
	tt = uiuxKeepaliveShell(open, func() {
		Popup(open, uiuxNoMotionContent("泄漏检查内容", "泄漏检查按钮", nil),
			PopupPositionOf(PopupBottom),
			PopupShowMask(false),
			PopupAfterShow(func() { shows++ }),
			PopupAfterClose(func() { closes++ }),
		)
	}, &bgClicks)
	defer tt.Close()
	tt.SetReduceMotion(true)
	tt.Frame()
	tt.Frame()

	for round := 1; round <= 3; round++ {
		if err := tt.Click("打开弹层"); err != nil {
			t.Fatalf("第 %d 轮打开失败: %v", round, err)
		}
		uiuxNoMotionWaitFor(t, tt, fmt.Sprintf("第 %d 轮 afterShow", round), 8, func() bool { return shows == round })
		uiuxLifecycleIdle(t, tt, "无动效泄漏检查打开后")
		open.Set(false)
		tt.Frame()
		if closes != round-1 {
			t.Fatalf("第 %d 轮退场目标帧提前 afterClose: %d", round, closes)
		}
		uiuxNoMotionWaitFor(t, tt, fmt.Sprintf("第 %d 轮 afterClose", round), 8, func() bool { return closes == round })
		if shows != round {
			t.Fatalf("第 %d 轮 afterShow 计数漂移: %d", round, shows)
		}
		uiuxNoMotionAssertHidden(t, tt, []string{"泄漏检查内容"}, []string{"泄漏检查按钮"})
		uiuxLifecycleIdle(t, tt, "无动效泄漏检查关闭后")
	}

	// 回调后静止数十帧与 600ms：不得再布局/绘制，也不得残留 timer/请求帧。
	before := tt.Stats().Frames
	uiuxNoMotionPump(tt, 40)
	tt.Advance(600 * time.Millisecond)
	uiuxNoMotionPump(tt, 4)
	if shows != 3 || closes != 3 {
		t.Fatalf("长静止后回调计数漂移: shows=%d closes=%d", shows, closes)
	}
	if after := tt.Stats().Frames; after != before {
		t.Fatalf("无动效空闲后仍在重绘: Stats.Frames %d → %d", before, after)
	}
	uiuxLifecycleIdle(t, tt, "无动效泄漏检查长静止后")
}

// TestUIUXMobilePopupNoMotionAnimatedPathUnchanged 回归有动效路径：标准弹簧
// 入场/退场仍由 Watch(moving) 在停稳帧收尾，每轮 afterShow/afterClose 恰一次；
// 无动效复核 timer 不会让回调提前或在动画中重复。
func TestUIUXMobilePopupNoMotionAnimatedPathUnchanged(t *testing.T) {
	open := ui.NewSignal(false)
	var (
		tt             *ui.Tester
		shows, closes  int
		showAnimating  bool
		showTimers     int
		showFrameReq   bool
		closeAnimating bool
		closeOpen      bool
	)
	tt = uiuxKeepaliveShell(open, func() {
		Popup(open, uiuxNoMotionContent("有动效回归内容", "有动效回归按钮", nil),
			PopupPositionOf(PopupBottom),
			PopupAfterShow(func() {
				shows++
				showAnimating = tt.Animating()
				showTimers = tt.Timers()
				showFrameReq = tt.FrameRequested()
			}),
			PopupAfterClose(func() {
				closes++
				closeAnimating = tt.Animating()
				closeOpen = open.Get()
			}),
		)
	}, nil)
	defer tt.Close()

	for round := 1; round <= 2; round++ {
		if err := tt.Click("打开弹层"); err != nil {
			t.Fatalf("第 %d 轮打开失败: %v", round, err)
		}
		if shows != round-1 || !tt.Animating() {
			t.Fatalf("第 %d 轮入场首帧应仍在动画且未 afterShow: shows=%d anim=%v", round, shows, tt.Animating())
		}
		uiuxLifecycleSettle(t, tt)
		if shows != round || closes != round-1 {
			t.Fatalf("第 %d 轮入场停稳计数: shows=%d closes=%d", round, shows, closes)
		}
		if showAnimating || showTimers != 0 || showFrameReq {
			t.Fatalf("第 %d 轮 afterShow 回调状态不符: anim=%v timers=%d frame=%v",
				round, showAnimating, showTimers, showFrameReq)
		}
		uiuxLifecycleIdle(t, tt, "有动效入场停稳")
		uiuxNoMotionPump(tt, 8)
		if shows != round || closes != round-1 {
			t.Fatalf("第 %d 轮入场静止后计数漂移: shows=%d closes=%d", round, shows, closes)
		}

		open.Set(false)
		tt.Frame()
		if closes != round-1 || !tt.Animating() {
			t.Fatalf("第 %d 轮退场首帧不应 afterClose 且应仍在动画: closes=%d anim=%v", round, closes, tt.Animating())
		}
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		if closes != round || shows != round {
			t.Fatalf("第 %d 轮退场停稳计数: shows=%d closes=%d", round, shows, closes)
		}
		if closeAnimating || closeOpen || tt.Animating() || tt.Timers() != 0 || tt.FrameRequested() {
			t.Fatalf("第 %d 轮 afterClose 回调状态不符: callbackAnim=%v currentAnim=%v open=%v timers=%d frame=%v",
				round, closeAnimating, tt.Animating(), closeOpen, tt.Timers(), tt.FrameRequested())
		}
		uiuxNoMotionAssertHidden(t, tt, []string{"有动效回归内容"}, []string{"有动效回归按钮"})
		uiuxLifecycleIdle(t, tt, "有动效退场停稳")
	}
}

// TestUIUXMobilePopupAnimatedAfterFrameHookOrder 守护 AfterFrame 钩子顺序：
// 其它组件若更早注册了 ui.AfterFrame，本 Popup 自己的 AfterFrame 会排在
// Transitioning 检查之前，当帧读到的 moving() 可能还是上一帧的 false。此时
// 只排一次 After(0) 复核；动画随即被 Watch(on=true) 确认并取消复核，不能在
// 入场/退场动画中途提前调用 afterShow/afterClose。
func TestUIUXMobilePopupAnimatedAfterFrameHookOrder(t *testing.T) {
	open := ui.NewSignal(false)
	shows, closes := 0, 0
	tt := uiuxKeepaliveShell(open, func() {
		// 先注册外部 AfterFrame（迫使 frameHooks.run 早于 Popup 的
		// Transitioning 检查），再构建 Popup。
		ui.AfterFrame(func() {})
		Popup(open, uiuxNoMotionContent("钩子顺序内容", "钩子顺序按钮", nil),
			PopupPositionOf(PopupBottom),
			PopupAfterShow(func() { shows++ }),
			PopupAfterClose(func() { closes++ }),
		)
	}, nil)
	defer tt.Close()

	if err := tt.Click("打开弹层"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if shows != 0 || !tt.Animating() {
		t.Fatalf("钩子顺序下入场中途不应提前 afterShow: shows=%d anim=%v", shows, tt.Animating())
	}
	uiuxLifecycleSettle(t, tt)
	if shows != 1 || closes != 0 {
		t.Fatalf("钩子顺序下入场停稳: shows=%d closes=%d", shows, closes)
	}
	uiuxLifecycleIdle(t, tt, "钩子顺序入场停稳后")

	open.Set(false)
	tt.Frame()
	tt.Frame()
	if closes != 0 || !tt.Animating() {
		t.Fatalf("钩子顺序下退场中途不应提前 afterClose: closes=%d anim=%v", closes, tt.Animating())
	}
	uiuxLifecycleSettle(t, tt)
	tt.Frame()
	if closes != 1 || shows != 1 {
		t.Fatalf("钩子顺序下退场停稳: shows=%d closes=%d", shows, closes)
	}
	uiuxLifecycleIdle(t, tt, "钩子顺序退场停稳后")
}
