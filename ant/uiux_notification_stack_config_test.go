package ant_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXNotificationStackDisabled：NotificationStack(false) 对齐 antd
// stack=false。所有通知始终按最新在顶线性排开，不缩放、不裁切、不隐藏，
// 悬停不触发布局变化；旧卡仍可点击（动作按钮能命中并自动关闭）。
// 关闭较新的卡后下一张应上移到列表顶部。
func TestUIUXNotificationStackDisabled(t *testing.T) {
	opens := [5]*ui.Signal[bool]{}
	titles := []string{"平坦一最旧", "平坦二", "平坦三", "平坦四", "平坦五最新"}
	clicks := [5]int{}
	for i := range opens {
		opens[i] = ui.NewSignal(true)
	}
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		for i := range opens {
			ant.Notification(opens[i], titles[i],
				ant.NotificationDescription("stack=false 线性排列"),
				ant.NotificationDuration(0),
				ant.NotificationStack(false),
				ant.NotificationAction(fmt.Sprintf("查看日志%d", i+1), func() { clicks[i]++ }))
		}
	}, 900, 900)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	rect := func(title string) ui.Rect {
		r, ok := tt.Find(title)
		if !ok {
			t.Fatalf("缺通知 %q", title)
		}
		return r
	}
	newest := rect(titles[4])
	prevY := float32(-1)
	for i := len(titles) - 1; i >= 0; i-- {
		r := rect(titles[i])
		t.Logf("stack=false %s: y=%.1f w=%.2f bounds=%+v", titles[i], r.Y, r.W, r)
		if math.Abs(float64(r.W-newest.W)) > 0.1 {
			t.Errorf("stack=false 后 %q 宽度=%.2f，want 全宽 %.2f", titles[i], r.W, newest.W)
		}
		if i != len(titles)-1 && r.Y <= prevY {
			t.Errorf("stack=false 应按最新在顶、旧卡向下排: prevY=%.1f y=%.1f", prevY, r.Y)
		}
		prevY = r.Y
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Error("stack=false 静态布局稳定后不应请求帧或继续动画")
	}
	beforeHover := uiuxCopy(tt.Image())
	tt.MoveTo(newest.Center())
	tt.Frame()
	tt.Advance(120 * time.Millisecond)
	tt.Frame()
	if !uiuxSameRGBA(beforeHover, uiuxCopy(tt.Image())) {
		t.Error("stack=false 悬停最新卡不应展开或改变布局")
	}
	tt.MoveTo(ui.Point{X: 8, Y: 380})
	tt.Frame()
	tt.Advance(120 * time.Millisecond)
	tt.Frame()
	if err := tt.Click("查看日志1"); err != nil {
		t.Errorf("stack=false 最旧卡应可点击: %v", err)
	}
	if clicks[0] != 1 || clicks[1] != 0 {
		t.Errorf("旧行动作回调 clicks=%v，want [1 0 0 0 0]", clicks)
	}
	if opens[0].Peek() {
		t.Error("点击旧卡动作后应关闭该通知")
	}
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if tt.HasText(titles[0]) {
		t.Error("stack=false 关闭旧卡退场结束后仍残留")
	}
	topBefore := rect(titles[4]).Y
	opens[4].Set(false)
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if tt.HasText(titles[4]) {
		t.Fatal("关闭最新通知 400ms 后仍在文本树")
	}
	if got := rect(titles[3]).Y; math.Abs(float64(got-topBefore)) > 0.3 {
		t.Errorf("关闭最新通知后旧卡应上移到顶部: nextY=%.2f topY=%.2f", got, topBefore)
	}
	tt.Close()
}

// TestUIUXNotificationStackThresholdLower：stack.threshold=1 时，2 条起就折叠；
// 折叠态只有最新卡可悬停展开，其余条缩放 .94/.88/.88 并隐藏。悬停后全部恢复
// 全宽线性排列并带中间帧，移出恢复；关闭隐藏卡不影响折叠截图。
func TestUIUXNotificationStackThresholdLower(t *testing.T) {
	opens := [4]*ui.Signal[bool]{}
	titles := []string{"窄阈一最旧", "窄阈二", "窄阈三", "窄阈四最新"}
	for i := range opens {
		opens[i] = ui.NewSignal(true)
	}
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		for i := range opens {
			ant.Notification(opens[i], titles[i],
				ant.NotificationDescription("stack.threshold=1"),
				ant.NotificationDuration(0),
				ant.NotificationStackThreshold(1))
		}
	}, 900, 860)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	rect := func(title string) ui.Rect {
		r, ok := tt.Find(title)
		if !ok {
			t.Fatalf("缺通知 %q", title)
		}
		return r
	}
	newest := rect(titles[3])
	for i := len(titles) - 1; i >= 0; i-- {
		r := rect(titles[i])
		t.Logf("threshold=1 collapsed %s: y=%.1f w=%.2f", titles[i], r.Y, r.W)
		if i != len(titles)-1 && r.Y <= newest.Y {
			t.Errorf("阈值 1 折叠态 %q 应在最新卡下方", titles[i])
		}
	}
	if got := rect(titles[2]).W / newest.W; math.Abs(float64(got-0.94)) > 0.002 {
		t.Errorf("threshold=1 index1 缩放=%.4f，want .94", got)
	}
	for _, title := range titles[:2] {
		if got := rect(title).W / newest.W; math.Abs(float64(got-0.88)) > 0.002 {
			t.Errorf("threshold=1 %q 缩放=%.4f，want .88", title, got)
		}
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Error("threshold=1 折叠稳态后仍在请求帧或动画")
	}
	collapsed := uiuxCopy(tt.Image())
	tt.MoveTo(newest.Center())
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	mid := uiuxCopy(tt.Image())
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	width := newest.W
	prevY := float32(-1)
	for i := len(titles) - 1; i >= 0; i-- {
		r := rect(titles[i])
		t.Logf("threshold=1 expanded %s: y=%.1f w=%.2f", titles[i], r.Y, r.W)
		if math.Abs(float64(r.W-width)) > 0.1 {
			t.Errorf("阈值 1 悬停展开后 %q 宽度=%.2f，want %.2f", titles[i], r.W, width)
		}
		if i != len(titles)-1 && r.Y <= prevY {
			t.Errorf("阈值 1 展开态顺序错: prevY=%.1f y=%.1f", prevY, r.Y)
		}
		prevY = r.Y
	}
	expanded := uiuxCopy(tt.Image())
	if uiuxSameRGBA(collapsed, expanded) {
		t.Error("threshold=1 悬停最新卡未展开")
	}
	if uiuxSameRGBA(mid, collapsed) || uiuxSameRGBA(mid, expanded) {
		t.Error("threshold=1 悬停展开 100ms 应在 300ms 过渡途中")
	}
	if tt.Animating() {
		t.Error("threshold=1 展开 500ms 后仍在动画")
	}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	tt.Advance(450 * time.Millisecond)
	tt.Frame()
	if !uiuxSameRGBA(collapsed, uiuxCopy(tt.Image())) {
		t.Error("threshold=1 移出后未恢复折叠态")
	}
	for i := 0; i < 3; i++ {
		opens[i].Set(false)
	}
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if tt.HasText(titles[0]) || tt.HasText(titles[1]) || tt.HasText(titles[2]) {
		t.Error("threshold=1 关闭的隐藏旧卡 400ms 后仍在文本树")
	}
	if !uiuxSameRGBA(collapsed, uiuxCopy(tt.Image())) {
		t.Error("threshold=1 关闭隐藏旧卡后折叠画面发生变化")
	}
	tt.Close()
}

// TestUIUXNotificationStackThresholdRaised：stack.threshold=4 的边界。4 条
// 时完全展开（不缩放）；6 条时因超过 4 而折叠，但仍遵守 antd 折叠最多露出
// 最新 3 条的限制（外观与默认 threshold=3 的 6 条一致）。隐藏两条后剩 4 条，
// 自动恢复全宽线性排列。
func TestUIUXNotificationStackThresholdRaised(t *testing.T) {
	titles := []string{"宽阈一最旧", "宽阈二", "宽阈三", "宽阈四", "宽阈五", "宽阈六最新"}

	// 4 条且 threshold=4：active <= threshold，不折叠。
	four := [4]*ui.Signal[bool]{}
	for i := range four {
		four[i] = ui.NewSignal(true)
	}
	tt4 := ui.NewTester(func() {
		ant.Apply(ant.Light())
		for i := range four {
			ant.Notification(four[i], titles[i+2],
				ant.NotificationDescription("threshold=4"), ant.NotificationDuration(0),
				ant.NotificationStackThreshold(4))
		}
	}, 900, 860)
	tt4.Frame()
	tt4.Advance(400 * time.Millisecond)
	tt4.Frame()
	var width float32
	prevY := float32(-1)
	for i := len(four); i >= 1; i-- {
		r, ok := tt4.Find(titles[i+1])
		if !ok {
			t.Fatalf("threshold=4 缺通知 %q", titles[i+1])
		}
		t.Logf("threshold=4 expanded %s: y=%.1f w=%.2f", titles[i+1], r.Y, r.W)
		if i == len(four) {
			width = r.W
		} else {
			if math.Abs(float64(r.W-width)) > 0.1 {
				t.Errorf("threshold=4 且仅 4 条时 %q 应全宽: w=%.2f want %.2f", titles[i+1], r.W, width)
			}
			if r.Y <= prevY {
				t.Error("threshold=4 的 4 条通知应线性向下排列")
			}
		}
		prevY = r.Y
	}
	if tt4.FrameRequested() || tt4.Animating() {
		t.Error("threshold=4 的 4 条稳态后不应继续动画")
	}
	tt4.Close()

	// 6 条且 threshold=4：超过阈值而折叠，但折叠最多露最新 3 条。
	six := [6]*ui.Signal[bool]{}
	for i := range six {
		six[i] = ui.NewSignal(true)
	}
	tt6 := ui.NewTester(func() {
		ant.Apply(ant.Light())
		for i := range six {
			ant.Notification(six[i], titles[i],
				ant.NotificationDescription("threshold=4"), ant.NotificationDuration(0),
				ant.NotificationStackThreshold(4))
		}
	}, 900, 1000)
	tt6.Frame()
	tt6.Advance(400 * time.Millisecond)
	tt6.Frame()
	rect := func(title string) ui.Rect {
		r, ok := tt6.Find(title)
		if !ok {
			t.Fatalf("threshold=4 缺通知 %q", title)
		}
		return r
	}
	newest := rect(titles[5])
	if got := rect(titles[4]).W / newest.W; math.Abs(float64(got-0.94)) > 0.002 {
		t.Errorf("threshold=4 折叠 index1 缩放=%.4f，want .94", got)
	}
	if got := rect(titles[3]).W / newest.W; math.Abs(float64(got-0.88)) > 0.002 {
		t.Errorf("threshold=4 折叠 index2 缩放=%.4f，want .88", got)
	}
	capImage := uiuxCopy(tt6.Image())
	six[0].Set(false)
	six[1].Set(false)
	tt6.Advance(450 * time.Millisecond)
	tt6.Frame()
	prevY = -1
	for i := 5; i >= 2; i-- {
		r := rect(titles[i])
		t.Logf("threshold=4 after hidden-close %s: y=%.1f w=%.2f", titles[i], r.Y, r.W)
		if math.Abs(float64(r.W-newest.W)) > 0.1 {
			t.Errorf("threshold=4 剩 4 条后 %q 应自动全宽: w=%.2f want %.2f", titles[i], r.W, newest.W)
		}
		if i != 5 && r.Y <= prevY {
			t.Error("threshold=4 剩 4 条后应自动线性排列")
		}
		prevY = r.Y
	}
	if tt6.Animating() {
		t.Error("threshold=4 从 6 条降到 4 条 450ms 后仍在动画")
	}
	tt6.Close()

	// 同样的 6 条使用默认 threshold=3，折叠截图应与 threshold=4 完全一致，
	// 证明 threshold > 3 时仍被折叠可见数上限限制为最新 3 条。
	base := [6]*ui.Signal[bool]{}
	for i := range base {
		base[i] = ui.NewSignal(true)
	}
	ttBase := ui.NewTester(func() {
		ant.Apply(ant.Light())
		for i := range base {
			ant.Notification(base[i], titles[i],
				ant.NotificationDescription("threshold=4"), ant.NotificationDuration(0))
		}
	}, 900, 1000)
	ttBase.Frame()
	ttBase.Advance(400 * time.Millisecond)
	ttBase.Frame()
	if !uiuxSameRGBA(capImage, uiuxCopy(ttBase.Image())) {
		t.Error("threshold=4 的 6 条折叠外观应受最多 3 条限制，与默认 threshold=3 一致")
	}
	ttBase.Close()
}

// TestUIUXNotificationStackConfigDynamicToggle：示例里的配置由信号驱动，
// 通知卡位于 ui.Dynamic 中。运行时关闭堆叠应立即从折叠转为全宽线性；显式
// 切回 NotificationStack(true) 后恢复自定义 threshold=2 的折叠，不能粘在
// 上一次配置或依赖重新挂载。
func TestUIUXNotificationStackConfigDynamicToggle(t *testing.T) {
	opens := [4]*ui.Signal[bool]{}
	titles := []string{"切换一最旧", "切换二", "切换三", "切换四最新"}
	for i := range opens {
		opens[i] = ui.NewSignal(true)
	}
	stacked := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		for i := range opens {
			ui.Dynamic(func() {
				opts := []ant.NotificationOption{
					ant.NotificationDescription("动态堆叠配置"),
					ant.NotificationDuration(0),
					ant.NotificationStackThreshold(2),
				}
				if stacked.Get() {
					opts = append(opts, ant.NotificationStack(true))
				} else {
					opts = append(opts, ant.NotificationStack(false))
				}
				ant.Notification(opens[i], titles[i], opts...)
			})
		}
	}, 900, 860)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	rect := func(title string) ui.Rect {
		r, ok := tt.Find(title)
		if !ok {
			t.Fatalf("缺通知 %q", title)
		}
		return r
	}
	newest := rect(titles[3])
	if got := rect(titles[2]).W / newest.W; math.Abs(float64(got-0.94)) > 0.002 {
		t.Errorf("动态开启 threshold=2 index1 缩放=%.4f，want .94", got)
	}
	if tt.Animating() || tt.FrameRequested() {
		t.Error("动态折叠稳态后仍在动画")
	}
	stacked.Set(false)
	tt.Frame()
	tt.Advance(450 * time.Millisecond)
	tt.Frame()
	prevY := float32(-1)
	for i := len(titles) - 1; i >= 0; i-- {
		r := rect(titles[i])
		t.Logf("dynamic stack=false %s: y=%.1f w=%.2f", titles[i], r.Y, r.W)
		if math.Abs(float64(r.W-newest.W)) > 0.1 {
			t.Errorf("动态 stack=false 后 %q 应全宽: w=%.2f want %.2f", titles[i], r.W, newest.W)
		}
		if i != len(titles)-1 && r.Y <= prevY {
			t.Error("动态 stack=false 后应线性向下排列")
		}
		prevY = r.Y
	}
	if tt.Animating() || tt.FrameRequested() {
		t.Error("动态关闭堆叠 450ms 后仍在动画")
	}
	stacked.Set(true)
	tt.Frame()
	tt.Advance(450 * time.Millisecond)
	tt.Frame()
	newest = rect(titles[3])
	if got := rect(titles[2]).W / newest.W; math.Abs(float64(got-0.94)) > 0.002 {
		t.Errorf("动态切回 stack=true index1 缩放=%.4f，want .94", got)
	}
	if got := rect(titles[1]).W / newest.W; math.Abs(float64(got-0.88)) > 0.002 {
		t.Errorf("动态切回 stack=true index2 缩放=%.4f，want .88", got)
	}
	if tt.Animating() || tt.FrameRequested() {
		t.Error("动态恢复堆叠 450ms 后仍在动画")
	}
	tt.Close()
}
