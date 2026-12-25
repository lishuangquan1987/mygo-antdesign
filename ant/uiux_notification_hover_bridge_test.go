package ant_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXNotificationHoverBridgePausesTimer：antd 的
// notification/style/notification.js:62-68 给 notice 加 ::after，top:-margin、
// height:margin，透明但接收指针，连接卡片上方空隙。标准档 margin=16：
// 卡片 top=t.Space(6)=24，桥覆盖 y∈[8,24)。指针停在 y=16 的桥内要与卡片内
// 一样暂停（移入桥不触发卡片 OnHover(false)）；移到桥上方 y=4 才恢复剩余
// 时长。单卡也走默认 stack=true 的列表悬停暂停。
func TestUIUXNotificationHoverBridgePausesTimer(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Notification(open, "部署完成",
			ant.NotificationDescription("v2 已上线"),
			ant.NotificationDuration(2*time.Second))
	}, 700, 420)
	defer tt.Close()
	tt.Frame()
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	if !open.Peek() {
		t.Fatal("800ms 时 2s 通知不应提前关闭")
	}
	// 卡片顶 y=24；悬停桥占上方16px：y=8..24。取桥中心 (350,16)，卡片内文字
	// 不在这个位置。
	tt.MoveTo(ui.Point{X: 350, Y: 16})
	tt.Frame()
	tt.Advance(3 * time.Second)
	tt.Frame()
	if !open.Peek() {
		t.Fatal("悬停桥内未暂停计时：指针在卡片上方16px空隙里但计满已越过2s")
	}
	// 桥上方（y=4）不属于卡片或桥：恢复计时，剩余约1.2s。
	tt.MoveTo(ui.Point{X: 350, Y: 4})
	tt.Frame()
	tt.Frame()
	tt.Advance(700 * time.Millisecond)
	tt.Frame()
	if !open.Peek() {
		t.Fatal("离开悬停桥后剩余约1.2s，700ms 时不应关闭")
	}
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	if open.Peek() {
		t.Fatal("离开悬停桥恢复后未按剩余时长关闭")
	}
}

// notificationStackHoverPaused 返回标准尺寸下每页计时在悬停后再等1300ms后
// 是否保留。两卡同时创建、各2s：在 800ms 时把指针放入较新卡片标题，随后
// 再等1300ms；未暂停的计时器已过期。stack=true 时任一打开的卡被悬停会作为整个列表的
// listHovering 暂停每张卡（rc NotificationList 把它作为 forcedHovering 传给
// 所有 Notification）；各卡自己的 NotificationPauseOnHover 仍决定它是否
// 响应这一暂停。
func notificationStackHoverPaused(t *testing.T, oldPause, newPause bool) (oldOpen, newOpen bool) {
	t.Helper()
	older, newer := ui.NewSignal(true), ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Notification(older, "列表旧通知",
			ant.NotificationDuration(2*time.Second),
			ant.NotificationPauseOnHover(oldPause))
		ant.Notification(newer, "列表新通知",
			ant.NotificationDuration(2*time.Second),
			ant.NotificationPauseOnHover(newPause))
	}, 700, 500)
	defer tt.Close()
	tt.Frame()
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	title, ok := tt.Find("列表新通知")
	if !ok {
		t.Fatal("找不到新通知标题")
	}
	tt.MoveTo(ui.Point{X: title.X + title.W/2, Y: title.Y + title.H/2})
	tt.Frame()
	tt.Advance(1300 * time.Millisecond)
	tt.Frame()
	return older.Peek(), newer.Peek()
}

// TestUIUXNotificationStackHoverPausesAllTimers：默认 stack 下悬停一张卡会
// 暂停全部启用 pauseOnHover 的计时器；旧卡不能因为指针只在最新卡上而到期。
// 移出列表后两卡按各自剩余约1.2s继续并关闭。
func TestUIUXNotificationStackHoverPausesAllTimers(t *testing.T) {
	older, newer := ui.NewSignal(true), ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Notification(older, "列表旧通知", ant.NotificationDuration(3*time.Second))
		ant.Notification(newer, "列表新通知", ant.NotificationDuration(3*time.Second))
	}, 700, 500)
	defer tt.Close()
	tt.Frame()
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	title, ok := tt.Find("列表新通知")
	if !ok {
		t.Fatal("找不到新通知标题")
	}
	tt.MoveTo(ui.Point{X: title.X + title.W/2, Y: title.Y + title.H/2})
	tt.Frame()
	tt.Advance(3 * time.Second)
	tt.Frame()
	if !older.Peek() || !newer.Peek() {
		t.Fatalf("列表级悬停暂停未生效：旧=%v 新=%v（悬停最新卡3s 后两张都应保留）", older.Peek(), newer.Peek())
	}
	tt.MoveTo(ui.Point{X: 8, Y: 460})
	tt.Frame()
	tt.Frame()
	tt.Advance(1500 * time.Millisecond)
	tt.Frame()
	if !older.Peek() || !newer.Peek() {
		t.Fatalf("移出列表剩余约2.2s，1.5s 时不应关闭：旧=%v 新=%v", older.Peek(), newer.Peek())
	}
	tt.Advance(1000 * time.Millisecond)
	tt.Frame()
	if older.Peek() || newer.Peek() {
		t.Fatalf("移出后按剩余时长计满未关闭：旧=%v 新=%v", older.Peek(), newer.Peek())
	}
}

// TestUIUXNotificationStackHoverRespectsPauseOnHover：列表级悬停对每张卡只
// 停住 NotificationPauseOnHover(true) 的计时器，false 的仍按原期限关闭；
// 悬停某卡本身 pauseOnHover=false 时仍会把列表 listHovering 置真，所以别
// 的 true 卡被暂停，而它自己照常走。
func TestUIUXNotificationStackHoverRespectsPauseOnHover(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		oldPause, newPause   bool
		wantOld, wantNewOpen bool
	}{
		{"旧卡关闭选项/新卡默认", false, true, false, true},
		{"旧卡默认/新卡关闭选项", true, false, true, false},
		{"两卡都关闭选项", false, false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			oldOpen, newOpen := notificationStackHoverPaused(t, tc.oldPause, tc.newPause)
			if oldOpen != tc.wantOld || newOpen != tc.wantNewOpen {
				t.Errorf("悬停最新卡等1.3s 后旧=%v 新=%v，want 旧=%v 新=%v（PauseOnHover 旧=%v 新=%v）",
					oldOpen, newOpen, tc.wantOld, tc.wantNewOpen, tc.oldPause, tc.newPause)
			}
		})
	}
}

// TestUIUXNotificationStackDisabledHoverPausesOnlyHovered：NotificationStack(false)
// 关闭列表悬停：只有指针所在卡自己的 pauseOnHover 暂停另一张计时器不受影响。
// 旧卡 2s 到期关闭，最新卡仍受悬停保护。
func TestUIUXNotificationStackDisabledHoverPausesOnlyHovered(t *testing.T) {
	older, newer := ui.NewSignal(true), ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Notification(older, "平坦旧通知",
			ant.NotificationDuration(2*time.Second), ant.NotificationStack(false))
		ant.Notification(newer, "平坦新通知",
			ant.NotificationDuration(2*time.Second), ant.NotificationStack(false))
	}, 700, 500)
	defer tt.Close()
	tt.Frame()
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	title, ok := tt.Find("平坦新通知")
	if !ok {
		t.Fatal("找不到新通知标题")
	}
	tt.MoveTo(ui.Point{X: title.X + title.W/2, Y: title.Y + title.H/2})
	tt.Frame()
	tt.Advance(1500 * time.Millisecond)
	tt.Frame()
	if older.Peek() || !newer.Peek() {
		t.Fatalf("stack=false 悬停只应暂停所在卡：旧=%v 新=%v，want false/true", older.Peek(), newer.Peek())
	}
	tt.MoveTo(ui.Point{X: 8, Y: 460})
	tt.Frame()
	tt.Frame()
	tt.Advance(1300 * time.Millisecond)
	tt.Frame()
	if newer.Peek() {
		t.Fatal("stack=false 移出后新卡未按剩余时长关闭")
	}
}
