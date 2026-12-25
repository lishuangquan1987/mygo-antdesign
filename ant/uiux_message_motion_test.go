package ant_test

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXMessageMotion：antd 6.7.2 的 Message 复用 rc-notification 的 top
// 布局（PureList.js 的 placement="top"），入场从 translateY(-64px)+opacity 0
// 到原位，退场反向；antd 共享 notice 样式给 transform/opacity 200ms
// motionEaseInOut。本库 Message/Notify 走 MyGo Toast，根节点此前硬切。
// 现在 Toast For 的 Exit 保留 ghost 到 200ms 退场完成后卸载。
func TestUIUXMessageMotion(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style().Children(func() {
			ant.Button("显示消息", ant.OnClick(func() {
				ant.Message("动画消息", ant.MessageDuration(0))
			}))
			ant.Button("关闭消息", ant.OnClick(ant.MessageDismissAll))
		})
	}, 720, 420)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	baseline := uiuxCopy(tt.Image())
	if err := tt.Click("显示消息"); err != nil {
		t.Fatalf("点击显示消息失败: %v", err)
	}
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("Message 打开后未开始入场动画")
	}
	enter0 := uiuxCopy(tt.Image())
	r0, ok := tt.Find("动画消息")
	if !ok {
		t.Fatal("Message 入场首帧找不到文案")
	}
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	enterMid := uiuxCopy(tt.Image())
	rMid, _ := tt.Find("动画消息")
	if uiuxDiff(enter0, enterMid) == 0 {
		t.Fatal("Message 入场 100ms 无中间帧")
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	opened := uiuxCopy(tt.Image())
	rOpen, _ := tt.Find("动画消息")
	t.Logf("Message enter y: initial=%.1f mid100=%.1f settled=%.1f", r0.Y, rMid.Y, rOpen.Y)
	if uiuxDiff(enterMid, opened) == 0 {
		t.Fatal("Message 入场 100ms 已到终态（应仍在 200ms 过渡中）")
	}
	if r0.Y >= rOpen.Y-10 {
		t.Errorf("Message 入场应从上方落下: initial.y=%.1f settled.y=%.1f", r0.Y, rOpen.Y)
	}
	if tt.Animating() {
		t.Error("Message 入场 300ms 后仍在动画")
	}
	if !tt.HasText("动画消息") {
		t.Fatal("Message 入场后文案丢失")
	}

	tt.Advance(2 * time.Second)
	tt.Frame()
	if !tt.HasText("动画消息") {
		t.Fatal("默认 3s 的 Message 在累计约 2.1s 时不应提前消失")
	}
	if err := tt.Click("关闭消息"); err != nil {
		t.Fatalf("点击关闭消息失败: %v", err)
	}
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("MessageDismissAll 后立即消失（未走退场 Motion）")
	}
	exit0 := uiuxCopy(tt.Image())
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	exitMid := uiuxCopy(tt.Image())
	if uiuxDiff(exit0, exitMid) == 0 {
		t.Error("Message 退场 100ms 无中间帧")
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if tt.HasText("动画消息") {
		t.Error("Message 退场 200ms 后 ghost 仍未卸载")
	}
	// 点击关闭按钮会让按钮进入 hover/focus 态，因此只比较居中的提示区域
	// （不含左侧两枚按钮）与进入动画前的画面，确认 Toast ghost 无残留。
	if motionDiffRect(tt.Image(), baseline, image.Rect(180, 0, 540, 160)) != 0 {
		t.Error("Message 退场结束后提示区域有残留像素")
	}
	tt.Close()
}

// TestUIUXNotifyMotion：Notify 与 Message 共用同一 Toast 根，因此也走
// antd top placement 的 200ms 落/收 Motion（描述与操作区域不参与动画样式，
// 由同一个 Root 带动）。验证完整入场、描述仍在、关闭退场和无残留。
func TestUIUXNotifyMotion(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style().Children(func() {
			ant.Button("显示通知", ant.OnClick(func() {
				ant.Notify("通知动画", ant.NotifyDescription("附带说明"), ant.NotifyDuration(0))
			}))
			ant.Button("关闭通知", ant.OnClick(ant.MessageDismissAll))
		})
	}, 720, 420)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	baseline := uiuxCopy(tt.Image())
	if err := tt.Click("显示通知"); err != nil {
		t.Fatalf("点击显示通知失败: %v", err)
	}
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("Notify 打开后未开始入场动画")
	}
	enter0 := uiuxCopy(tt.Image())
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	enterMid := uiuxCopy(tt.Image())
	if uiuxDiff(enter0, enterMid) == 0 {
		t.Fatal("Notify 入场 100ms 无中间帧")
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	opened := uiuxCopy(tt.Image())
	if uiuxDiff(enterMid, opened) == 0 {
		t.Fatal("Notify 入场在中间帧即到终态")
	}
	if !tt.HasText("通知动画") || !tt.HasText("附带说明") {
		t.Fatal("Notify 入场结束后标题或描述丢失")
	}
	if tt.Animating() {
		t.Error("Notify 入场 300ms 后仍在动画")
	}
	if err := tt.Click("关闭通知"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("Notify 关闭后立即消失（无退场 Motion）")
	}
	exit0 := uiuxCopy(tt.Image())
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	if uiuxDiff(exit0, uiuxCopy(tt.Image())) == 0 {
		t.Error("Notify 退场 100ms 无中间帧")
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if tt.HasText("通知动画") || tt.HasText("附带说明") {
		t.Error("Notify 退场 200ms 后 ghost 仍未卸载")
	}
	if motionDiffRect(tt.Image(), baseline, image.Rect(180, 0, 540, 180)) != 0 {
		t.Error("Notify 退场结束后提示区域有残留像素")
	}
	tt.Close()
}
