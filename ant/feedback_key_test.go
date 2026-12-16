package ant_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// 1.0 契约：Message / Notify 返回该条提示的 key，可用于 MessageDismiss 精确关闭；
// 指定 MessageKey / NotifyKey 时原样返回；未指定时自动分配的 key 非空且互不相同。
func TestMessageNotifyReturnKey(t *testing.T) {
	var a, b, keyed, notify string
	view := func() {
		ant.Apply(ant.Light())
		a = ant.Message("一", ant.MessageDuration(0))
		b = ant.Message("二", ant.MessageDuration(0))
		keyed = ant.Message("三", ant.MessageKey("upload"), ant.MessageDuration(0))
		notify = ant.Notify("标题", ant.NotifyDescription("描述"), ant.NotifyKey("deploy"), ant.NotifyDuration(0))

		ant.MessageDismiss(a)
		ant.MessageDismiss("no-such-key") // 不存在的 key 不应 panic
		ant.MessageDismiss("")            // 空串 = 关闭全部
		ant.MessageDismissAll()
	}
	tt := ui.NewTester(view, 720, 480)
	tt.Frame()
	tt.Frame() // 关闭后再渲染一帧，确认无残留引用导致的崩溃

	if a == "" || b == "" {
		t.Fatalf("未指定 key 时应自动分配非空 key：a=%q b=%q", a, b)
	}
	if a == b {
		t.Fatalf("两条提示的自动 key 不应相同：%q", a)
	}
	if keyed != "upload" {
		t.Errorf("MessageKey 指定后应原样返回：got %q", keyed)
	}
	if notify != "deploy" {
		t.Errorf("NotifyKey 指定后应原样返回：got %q", notify)
	}
}

// Notify 的描述与操作按钮必须真的渲染出来：antToastViewport 覆盖了 MyGo 默认的
// toast 外观，若只画 Title，ant.Notify(c, title, NotifyDescription(...), NotifyAction(...))
// 的 description / action 会被静默丢弃。
func TestNotifyRendersDescriptionAndAction(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		ant.Notify("部署完成", ant.NotifyDescription("v1.0.0 已上线"), ant.NotifyAction("查看日志", func() {}), ant.NotifyDuration(0))
	}
	tt := ui.NewTester(view, 720, 480)
	tt.Frame()
	tt.Frame()
	for _, want := range []string{"部署完成", "v1.0.0 已上线", "查看日志"} {
		if _, ok := tt.Find(want); !ok {
			t.Errorf("Notify 渲染树中找不到 %q", want)
		}
	}
}

// Tour 不设置 TourCurrent 时用组件内部状态（内部 ui.Signal），上一步/下一步修改
// 的是内部状态；连续两帧不应崩溃且步骤下标在范围内。
func TestTourInternalCurrent(t *testing.T) {
	open := ui.NewSignal(true)
	steps := []ant.TourStep{
		{Title: "一", Description: "d1"},
		{Title: "二", Description: "d2"},
	}
	view := func() {
		ant.Apply(ant.Light())
		ant.Tour(open, steps)
	}
	tt := ui.NewTester(view, 720, 480)
	tt.Frame()
	tt.Frame()
	if !open.Get() {
		t.Fatal("内部状态不应影响 open")
	}
	// 点「下一步」只推进组件内部信号：卡片切到第二步，open 保持 true。
	if err := tt.Click(ant.CurrentLocale().TourNext); err != nil {
		t.Fatalf("点击下一步失败: %v", err)
	}
	tt.Frame()
	if !tt.HasText("二") || !tt.HasText("2 / 2") {
		t.Fatalf("下一步未推进内部步骤：texts=%v", tt.Texts())
	}
	if !open.Get() {
		t.Fatal("内部步骤推进不应改变 open")
	}
}
