package ant_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func TestWatermarkAndMasonryRender(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		ant.Watermark("内部资料", func() {
			ant.Masonry(2, []func(){
				func() { ant.Card("A", func() { ant.Paragraph("卡片 A") }) },
				func() { ant.Card("B", func() { ant.Paragraph("卡片 B") }) },
				func() { ant.Card("C", func() { ant.Paragraph("卡片 C") }) },
			})
		})
	}
	tt := ui.NewTester(view, 640, 420)
	tt.Frame()
	for _, want := range []string{"卡片 A", "卡片 B", "卡片 C"} {
		if !tt.HasText(want) {
			t.Errorf("瀑布流未渲染 %q", want)
		}
	}
	if tt.FrameRequested() {
		t.Error("水印/瀑布流持续请求帧")
	}
}

func TestMentionsInserts(t *testing.T) {
	reply := ui.NewSignal("")
	view := func() {
		ant.Apply(ant.Light())
		ant.Mentions(reply, []string{"张三", "李四"})
	}
	tt := ui.NewTester(view, 480, 260)
	tt.Frame()
	tt.ClickAt(ui.Point{X: 120, Y: 16})
	tt.Type("@张")
	tt.Frame()
	if !tt.HasText("张三") {
		t.Fatal("提及候选未显示")
	}
	if err := tt.Click("张三"); err != nil {
		t.Fatalf("点击候选失败: %v", err)
	}
	tt.Frame()
	if reply.Peek() != "@张三 " {
		t.Errorf("插入结果 = %q, want \"@张三 \"", reply.Peek())
	}
}

func TestTourSteps(t *testing.T) {
	open := ui.NewSignal(true)
	current := ui.NewSignal(0)
	steps := []ant.TourStep{
		{Title: "第一步", Description: "欢迎使用"},
		{Title: "第二步", Description: "继续"},
	}
	view := func() {
		ant.Apply(ant.Light())
		ant.Tour(open, steps, ant.TourCurrent(current))
	}
	tt := ui.NewTester(view, 640, 480)
	tt.Frame()
	if !tt.HasText("第一步") {
		t.Fatal("引导卡片未显示")
	}
	if err := tt.Click("下一步"); err != nil {
		t.Fatalf("点击下一步失败: %v", err)
	}
	tt.Frame()
	if current.Peek() != 1 || !tt.HasText("第二步") {
		t.Error("未进入第二步")
	}
	if err := tt.Click("完成"); err != nil {
		t.Fatalf("点击完成失败: %v", err)
	}
	tt.Frame()
	if open.Peek() {
		t.Error("完成后应关闭引导")
	}
}

func TestNotificationAndFloatButton(t *testing.T) {
	open := ui.NewSignal(true)
	clicked := 0
	view := func() {
		ant.Apply(ant.Light())
		ant.Notification(open, "部署完成", ant.NotificationDescription("v0.3.0 已上线"))
		ant.FloatButton(ant.FloatOnClick(func() { clicked++ }),
			ant.FloatShape(ant.FloatShapeSquare), ant.FloatDescription("↑"), ant.FloatTooltip("回到顶部"))
	}
	tt := ui.NewTester(view, 640, 400)
	tt.Frame()
	if !tt.HasText("部署完成") || !tt.HasText("v0.3.0 已上线") {
		t.Fatal("通知卡片未显示")
	}
	if err := tt.Click("↑"); err != nil {
		t.Fatalf("点击悬浮按钮失败: %v", err)
	}
	if clicked != 1 {
		t.Errorf("悬浮按钮回调 %d 次, want 1", clicked)
	}
}

func TestAnchorSelects(t *testing.T) {
	active := ui.NewSignal("intro")
	selected := ""
	view := func() {
		ant.Apply(ant.Light())
		ant.Anchor(active, []ant.AnchorItem{
			{ID: "intro", Label: "介绍"},
			{ID: "usage", Label: "用法"},
		}, ant.AnchorOnSelect(func(id string) { selected = id }))
	}
	tt := ui.NewTester(view, 320, 240)
	tt.Frame()
	if err := tt.Click("用法"); err != nil {
		t.Fatalf("点击锚点失败: %v", err)
	}
	tt.Frame()
	if active.Peek() != "usage" || selected != "usage" {
		t.Errorf("active=%q selected=%q, want usage/usage", active.Peek(), selected)
	}
}

func TestBorderBeamRenders(t *testing.T) {
	view := func() {
		ant.Apply(ant.Dark())
		ant.BorderBeam(func() {
			ant.Paragraph("流光边框内容")
		})
	}
	tt := ui.NewTester(view, 420, 240)
	tt.Frame()
	if !tt.HasText("流光边框内容") {
		t.Error("BorderBeam 内容未渲染")
	}
	if !tt.FrameRequested() {
		t.Error("BorderBeam 应持续请求帧旋转 conic 渐变")
	}
	start := uiuxCopy(tt.Image())
	tt.Advance(750 * time.Millisecond)
	tt.Frame()
	moved := uiuxCopy(tt.Image())
	if uiuxSameRGBA(start, moved) {
		t.Error("BorderBeam 在 750ms 后渐变像素应变化（旋转四分之一圈）")
	}
	tt.Advance(2250 * time.Millisecond)
	tt.Frame()
	if !tt.FrameRequested() {
		t.Error("BorderBeam 一圈后应继续请求帧（无限循环）")
	}

	// ReduceMotion：不建立 ui.Loop，保持原静态渐变且不请求帧。
	tt2 := ui.NewTester(view, 420, 240)
	defer tt2.Close()
	tt2.SetReduceMotion(true)
	tt2.Frame()
	if tt2.FrameRequested() {
		t.Error("ReduceMotion 下 BorderBeam 不应请求动画帧")
	}
	still := uiuxCopy(tt2.Image())
	tt2.Advance(750 * time.Millisecond)
	tt2.Frame()
	if !uiuxSameRGBA(still, tt2.Image()) {
		t.Error("ReduceMotion 下 BorderBeam 应保持静态渐变")
	}
}

// TestNotificationDurationAndAction Notification 的自动关闭与操作按钮：
// NotificationDuration 到点把 open 写回 false；NotificationAction 点击后先关闭
// 再调用回调。
func TestNotificationDurationAndAction(t *testing.T) {
	t.Run("duration", func(t *testing.T) {
		open := ui.NewSignal(true)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ant.Notification(open, "已保存", ant.NotificationDuration(3*time.Second))
		}, 640, 360)
		tt.Frame()
		if !tt.HasText("已保存") || !open.Peek() {
			t.Fatal("通知未按初始状态显示")
		}
		tt.Advance(4 * time.Second)
		tt.Frame()
		if open.Peek() {
			t.Error("到达 duration 后 open 应被写回 false")
		}
		if tt.HasText("已保存") {
			t.Error("自动关闭后卡片仍然可见")
		}
	})

	t.Run("action", func(t *testing.T) {
		open := ui.NewSignal(true)
		clicked := 0
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ant.Notification(open, "部署完成",
				ant.NotificationDescription("v2.0.0 已上线"),
				ant.NotificationAction("查看日志", func() { clicked++ }))
		}, 640, 360)
		tt.Frame()
		if err := tt.Click("查看日志"); err != nil {
			t.Fatalf("点击操作按钮失败: %v", err)
		}
		tt.Frame()
		if clicked != 1 {
			t.Errorf("操作回调调用 %d 次, want 1", clicked)
		}
		if open.Peek() {
			t.Error("点击操作按钮后通知应关闭")
		}
	})
}

// Notification 的动作回调把 open 写回 true 时，一次旧计时不能把重开的卡片
// 提前关掉；新的一轮完整 duration 从重开时起算。
func TestNotificationActionReopenRestartsDuration(t *testing.T) {
	open := ui.NewSignal(true)
	clicked := 0
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Notification(open, "部署完成",
			ant.NotificationDuration(2*time.Second),
			ant.NotificationAction("重试", func() {
				clicked++
				open.Set(true)
			}))
	}, 640, 360)
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if err := tt.Click("重试"); err != nil {
		t.Fatalf("点击操作按钮失败: %v", err)
	}
	tt.Frame()
	if clicked != 1 || !open.Peek() {
		t.Fatalf("回调重开后 clicked=%d open=%v, want 1/true", clicked, open.Peek())
	}
	// 已经越过原计时器的到期时刻，但尚未到重开后的新期限。
	tt.Advance(1600 * time.Millisecond)
	tt.Frame()
	if !open.Peek() {
		t.Fatal("动作回调重开后，旧定时器提前关闭了通知")
	}
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	if open.Peek() {
		t.Fatal("重开后的完整 duration 到期时通知未关闭")
	}
}
