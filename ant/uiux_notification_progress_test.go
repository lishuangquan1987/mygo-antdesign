package ant_test

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// notifCountdownBounds 找卡片底部倒计时条的蓝色渐变像素包围盒。两端的
// theme.HoverColor(Accent)→Accent 都满足“蓝明显高于红绿”，抗锯齿混白后
// 仍在阈值内；页面其余部分（标题/关闭图标/白底）不满足。
func notifCountdownBounds(img *image.RGBA) (image.Rectangle, int) {
	var box image.Rectangle
	n, found := 0, false
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			r8, g8, b8 := int(r>>8), int(g>>8), int(b>>8)
			// 只取渐变饱和核心，避开文字亚像素抗锯齿的蓝色边缘。
			if b8 < 240 || b8-r8 < 120 || b8-g8 < 70 {
				continue
			}
			n++
			if !found {
				box = image.Rect(x, y, x+1, y+1)
				found = true
			} else {
				box = box.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return box, n
}

// TestUIUXNotificationShowProgressCountdown：antd notification showProgress
// 仅对正 duration 显示底部 2px 倒计时条，剩余比例随时间从满宽向右收缩；
// 悬停暂停时条同步冻结，移出恢复；结束时随卡片退场清除。默认没传该选项
// 时不得画条；常驻（duration=0/负数）也没有可倒计时的条。
func TestUIUXNotificationShowProgressCountdown(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Notification(open, "倒计时通知",
			ant.NotificationDuration(1200*time.Millisecond),
			ant.NotificationShowProgress(),
		)
	}, 900, 600)
	tt.Frame()
	tt.Frame()
	open.Set(true)
	tt.Frame()
	// 等入场稳定并让倒计时已走过一段。
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	img := uiuxCopy(tt.Image())
	b1, n1 := notifCountdownBounds(img)
	if n1 == 0 {
		t.Fatal("NotificationShowProgress 未绘制底部倒计时条")
	}
	title, ok := tt.Find("倒计时通知")
	if !ok {
		t.Fatal("倒计时通知标题缺失")
	}
	t.Logf("countdown at +400ms: bounds=%v pixels=%d title={X:%.1f Y:%.1f W:%.1f H:%.1f}", b1, n1, title.X, title.Y, title.W, title.H)
	if b1.Dy() < 1 || b1.Dy() > 3 {
		t.Errorf("倒计时条纯色高=%d，want≈2px", b1.Dy())
	}
	if b1.Min.Y < int(title.Y+title.H) {
		t.Errorf("倒计时条应在卡片内容下方: bar=%v title=%+v", b1, title)
	}
	if b1.Dx() < 100 || b1.Dx() > 300 {
		t.Errorf("+400ms 倒计时条宽=%d，应在约三分之二宽附近", b1.Dx())
	}
	if !tt.FrameRequested() {
		t.Fatal("倒计时运行中未请求下一帧（bar 不逐帧收缩）")
	}

	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	b2, _ := notifCountdownBounds(uiuxCopy(tt.Image()))
	t.Logf("countdown at +700ms: bounds=%v width=%d", b2, b2.Dx())
	if b2.Dx() <= 0 || b2.Dx() >= b1.Dx()-20 {
		t.Errorf("倒计时条未随时间收缩: +400=%d +700=%d", b1.Dx(), b2.Dx())
	}
	if b2.Max.X >= b1.Max.X-10 {
		t.Errorf("倒计时应从右缘向左退: +400.maxX=%d +700.maxX=%d", b1.Max.X, b2.Max.X)
	}

	// 悬停标题：计时器暂停，倒计时条保持不动，且不再请求帧。
	tt.MoveTo(title.Center())
	tt.Frame()
	paused, _ := notifCountdownBounds(uiuxCopy(tt.Image()))
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	pausedLater, _ := notifCountdownBounds(uiuxCopy(tt.Image()))
	t.Logf("countdown paused width=%d after +400=%d", paused.Dx(), pausedLater.Dx())
	if paused.Dx() != pausedLater.Dx() {
		t.Errorf("悬停暂停期间倒计时条仍变化: %d → %d", paused.Dx(), pausedLater.Dx())
	}
	if tt.FrameRequested() {
		t.Error("悬停暂停后倒计时条仍在请求动画帧")
	}
	if !tt.HasText("倒计时通知") {
		t.Fatal("悬停暂停 400ms 后通知已提前关闭（1.2s 时长不应到期）")
	}

	// 移出恢复计时：继续收缩，并在到期后随通知退场清除。
	tt.MoveTo(ui.Point{X: 8, Y: 380})
	tt.Frame()
	t.Logf("after hover-out frame: requested=%v animating=%v", tt.FrameRequested(), tt.Animating())
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	reqB, nB := notifCountdownBounds(uiuxCopy(tt.Image()))
	t.Logf("after resume advance: bounds=%v pixels=%d requested=%v animating=%v", reqB, nB, tt.FrameRequested(), tt.Animating())
	resumed, _ := notifCountdownBounds(uiuxCopy(tt.Image()))
	t.Logf("countdown resumed: %d → %d", pausedLater.Dx(), resumed.Dx())
	if resumed.Dx() == 0 || resumed.Dx() >= pausedLater.Dx()-10 {
		t.Errorf("移出后倒计时未恢复收缩: paused=%d resumed=%d", pausedLater.Dx(), resumed.Dx())
	}
	tt.Advance(1200 * time.Millisecond)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if tt.HasText("倒计时通知") {
		t.Error("倒计时到期后通知仍未关闭")
	}
	if after, n := notifCountdownBounds(uiuxCopy(tt.Image())); n != 0 {
		t.Errorf("通知退场后倒计时条残留: bounds=%v pixels=%d", after, n)
	}
	tt.Close()
}

// TestUIUXNotificationShowProgressDefaultsAndPauseOff：默认不显示条；
// Duration(0) 常驻无条；pauseOnHover=false 时悬停不暂停，倒计时继续收缩。
func TestUIUXNotificationShowProgressDefaultsAndPauseOff(t *testing.T) {
	// 默认不显示条。
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Notification(open, "默认通知", ant.NotificationDuration(1200*time.Millisecond))
	}, 900, 600)
	tt.Frame()
	tt.Frame()
	if _, n := notifCountdownBounds(uiuxCopy(tt.Image())); n != 0 {
		t.Error("未传 NotificationShowProgress 时不应显示倒计时条")
	}
	tt.Close()

	// 常驻通知即使传 ShowProgress 也没有条（无正 duration 可倒计）。
	open = ui.NewSignal(true)
	tt = ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Notification(open, "常驻通知",
			ant.NotificationDuration(0),
			ant.NotificationShowProgress(),
		)
	}, 900, 600)
	tt.Frame()
	tt.Frame()
	if _, n := notifCountdownBounds(uiuxCopy(tt.Image())); n != 0 {
		t.Error("NotificationDuration(0) 常驻通知不应显示倒计时条")
	}
	tt.Close()

	// pauseOnHover=false：悬停时计时/条仍继续，并且指针停在卡上也会到期关闭。
	open = ui.NewSignal(false)
	tt = ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Notification(open, "悬停不暂停",
			ant.NotificationDuration(900*time.Millisecond),
			ant.NotificationShowProgress(),
			ant.NotificationPauseOnHover(false),
		)
	}, 900, 600)
	tt.Frame()
	tt.Frame()
	open.Set(true)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	title, ok := tt.Find("悬停不暂停")
	if !ok {
		t.Fatal("悬停不暂停通知标题缺失")
	}
	before, _ := notifCountdownBounds(uiuxCopy(tt.Image()))
	tt.MoveTo(title.Center())
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	after, _ := notifCountdownBounds(uiuxCopy(tt.Image()))
	t.Logf("pauseOnHover=false hover countdown: %d → %d", before.Dx(), after.Dx())
	if after.Dx() <= 0 || after.Dx() >= before.Dx()-10 {
		t.Errorf("pauseOnHover=false 时悬停后倒计时仍应收缩: before=%d after=%d", before.Dx(), after.Dx())
	}
	tt.Advance(900 * time.Millisecond)
	tt.Frame()
	if open.Get() {
		t.Error("pauseOnHover=false 时指针悬停也应到期关闭通知")
	}
	tt.Close()
}
