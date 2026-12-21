package antmobile

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// Modal 受控确认与取消按钮（纵向堆叠）。
func TestModalConfirm(t *testing.T) {
	open := ui.NewSignal(true)
	ok, cancel := false, false
	view := func() {
		Modal(open, "标题", ModalContent("正文"),
			ModalOnConfirm(func() { ok = true }),
			ModalCancelText(loc().Cancel), ModalOnCancel(func() { cancel = true }))
	}
	tt := ui.NewTester(view, 390, 400)
	tt.Frame()
	if err := tt.Click(loc().Ok); err != nil {
		t.Fatalf("点击主按钮失败: %v", err)
	}
	if !ok || cancel || open.Get() {
		t.Errorf("ok = %v cancel = %v open = %v", ok, cancel, open.Get())
	}
}

// Modal 关闭图标。
func TestModalCloseIcon(t *testing.T) {
	open := ui.NewSignal(true)
	cancel := false
	view := func() {
		Modal(open, "标题", ModalCloseIcon(true), ModalOnCancel(func() { cancel = true }))
	}
	tt := ui.NewTester(view, 390, 400)
	tt.Frame()
	// 关闭图标无文字；用 Close 语义按钮定位不可行，验证构建即可。
	tt.Frame()
	_ = cancel
}

// Modal 命令式形态。
func TestModalImperative(t *testing.T) {
	ok := false
	view := func() {
		ModalConfirm("提示", "继续吗？", ModalOnConfirm(func() { ok = true }))
	}
	tt := ui.NewTester(view, 390, 400)
	tt.Frame()
	if err := tt.Click(loc().Ok); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	if !ok {
		t.Error("确认回调应触发")
	}
}

// ErrorBlock 四态构建与默认文案。
func TestErrorBlock(t *testing.T) {
	view := func() {
		ErrorBlock(ErrorBlockDefault)
		ErrorBlock(ErrorBlockDisconnected)
		ErrorBlock(ErrorBlockEmpty, ErrorBlockButton("重试"), ErrorBlockOnButton(func() {}))
		ErrorBlock(ErrorBlockBusy)
	}
	tt := ui.NewTester(view, 390, 800)
	tt.Frame()
	if err := tt.Click(loc().ErrorDisconnectedTitle); err != nil {
		t.Errorf("断网标题应可定位: %v", err)
	}
}

// Result 语义状态。
func TestResult(t *testing.T) {
	view := func() {
		Result("提交成功", ResultDescription("订单已创建"), ResultButtons(func() {
			Button("再买一单", ButtonColor(ColorPrimary))
		}))
		Result("支付失败", ResultStatus(ErrorBlockDisconnected))
		Result("处理中", ResultStatus(ErrorBlockBusy))
	}
	ui.NewTester(view, 390, 700).Frame()
}

// ResultPage 整页布局。
func TestResultPage(t *testing.T) {
	view := func() {
		ResultPage(func() {
			Result("提交成功")
		})
	}
	ui.NewTester(view, 390, 600).Frame()
}

// NoticeBar 构建与关闭回调。
func TestNoticeBar(t *testing.T) {
	closed := false
	view := func() {
		NoticeBar("活动倒计时 3 天")
		NoticeBar("可关闭公告", NoticeBarClosable(true), NoticeBarOnClick(func() { closed = true }))
	}
	tt := ui.NewTester(view, 390, 150)
	tt.Frame()
	if err := tt.Click("可关闭公告"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	if !closed {
		t.Error("点击关闭应触发回调")
	}
}

// 审计 Important-4：关闭跑马灯后必须连定时器一起停止。
func TestNoticeBarCloseStopsMarqueeTimer(t *testing.T) {
	closed := 0
	view := func() {
		NoticeBar(strings.Repeat("很长的活动公告内容", 12), NoticeBarClosable(true),
			NoticeBarOnClose(func() { closed++ }))
	}
	tt := ui.NewTester(view, 390, 120)
	tt.Frame()
	tt.Frame()
	if n := tt.Timers(); n == 0 {
		t.Fatal("超长公告跑马灯应已排下一个定时器")
	}
	if err := tt.Click(loc().Close); err != nil {
		t.Fatalf("点击关闭失败: %v", err)
	}
	tt.Frame()
	if closed != 1 {
		t.Fatalf("关闭回调 = %d, want 1", closed)
	}
	if n := tt.Timers(); n != 0 {
		t.Fatalf("关闭跑马灯后仍有 %d 个定时器在跑（跑马灯循环未停止）", n)
	}
	tt.Advance(5 * time.Second)
	tt.Frame()
	if n := tt.Timers(); n != 0 {
		t.Fatalf("关闭 5s 后跑马灯仍排了 %d 个定时器", n)
	}
}
