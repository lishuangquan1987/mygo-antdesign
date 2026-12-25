package ant_test

import (
	"image"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXNotificationDefaultStackCollapse：antd 6.7.2 默认启用 Notification
// stack（offset 8、threshold 3）。超过 3 条且未悬停时最新卡在顶部、旧卡依次
// 上叠并缩到 .94/.88、上半裁切，第 4 条以后隐藏；悬停任一可见卡后全部展开。
func TestUIUXNotificationDefaultStackCollapse(t *testing.T) {
	open := [5]*ui.Signal[bool]{}
	titles := []string{"栈一最旧", "栈二被隐藏", "栈三", "栈四", "栈五最新"}
	for i := range open {
		open[i] = ui.NewSignal(true)
	}
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		for i := range open {
			ant.Notification(open[i], titles[i], ant.NotificationDescription("默认 stack 回归"), ant.NotificationDuration(0))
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
	collapsedTitle := rect(titles[4])
	for i, title := range titles {
		r := rect(title)
		t.Logf("collapsed %s: y=%.1f w=%.2f bounds=%+v", title, r.Y, r.W, r)
		if i == len(titles)-1 {
			continue
		}
		if r.Y <= collapsedTitle.Y {
			t.Errorf("折叠 stack 中 %q 应在最新卡下方", title)
		}
	}
	if got := rect(titles[3]).W / collapsedTitle.W; math.Abs(float64(got-0.94)) > 0.002 {
		t.Errorf("index 1 缩放=%.4f，want .94", got)
	}
	if got := rect(titles[2]).W / collapsedTitle.W; math.Abs(float64(got-0.88)) > 0.002 {
		t.Errorf("index 2 缩放=%.4f，want .88", got)
	}
	if got := rect(titles[1]).W / collapsedTitle.W; math.Abs(float64(got-0.88)) > 0.002 {
		t.Errorf("超过 threshold 的 index 3 也应为 .88，实际 %.4f", got)
	}
	collapsed := uiuxCopy(tt.Image())
	if tt.FrameRequested() {
		t.Fatal("折叠态稳定后仍在请求动画帧")
	}
	// 超过 threshold 的最旧两条 opacity 0：关掉最旧一条后仍是 4 条折叠态，
	// 可见三条的位置/缩放不变，截图必须与关闭前完全一致。
	open[0].Set(false)
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if tt.HasText(titles[0]) {
		t.Fatal("隐藏的最旧通知关闭 400ms 后仍在文本树")
	}
	afterHiddenClose := uiuxCopy(tt.Image())
	if !uiuxSameRGBA(afterHiddenClose, collapsed) {
		t.Fatal("隐藏通知参与了绘制（关闭后折叠态截图改变了）")
	}
	newest := rect(titles[4])
	tt.MoveTo(newest.Center())
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	mid := uiuxCopy(tt.Image())
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	width := collapsedTitle.W
	prevY := float32(-1)
	for i := len(titles) - 1; i >= 1; i-- {
		r := rect(titles[i])
		t.Logf("expanded %s: y=%.1f w=%.2f bounds=%+v", titles[i], r.Y, r.W, r)
		if math.Abs(float64(r.W-width)) > 0.1 {
			t.Errorf("展开后 %q 宽度=%.2f，want %.2f（应去掉缩放）", titles[i], r.W, width)
		}
		if i != len(titles)-1 && r.Y <= prevY {
			t.Errorf("展开态 %q 应排在较新通知下方: prevY=%.1f y=%.1f", titles[i], prevY, r.Y)
		}
		prevY = r.Y
	}
	expanded := uiuxCopy(tt.Image())
	if uiuxSameRGBA(collapsed, expanded) {
		t.Error("悬停可见卡后 stack 未展开")
	}
	if uiuxSameRGBA(mid, collapsed) || uiuxSameRGBA(mid, expanded) {
		t.Error("悬停展开在 100ms 应处于 300ms 过渡途中，而不是硬切")
	}
	if tt.Animating() {
		t.Error("展开 500ms 后仍在动画")
	}
	t.Logf("stack transitions: 100ms frame is distinct from both endpoints; expandedTop=%.1f", collapsedTitle.Y)
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	leaving := uiuxCopy(tt.Image())
	if uiuxSameRGBA(leaving, expanded) || uiuxSameRGBA(leaving, afterHiddenClose) {
		t.Error("指针移出后 100ms 应处于收拢途中")
	}
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	re := uiuxCopy(tt.Image())
	if !uiuxSameRGBA(afterHiddenClose, re) {
		t.Error("指针移出后列表未收拢回原折叠态")
	}
	tt.Close()
}

func uiuxSameRGBA(a, b *image.RGBA) bool {
	if len(a.Pix) != len(b.Pix) {
		return false
	}
	for i := range a.Pix {
		if a.Pix[i] != b.Pix[i] {
			return false
		}
	}
	return true
}
