package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func TestAlertVariantsAndClose(t *testing.T) {
	closed := 0
	view := func() {
		ant.Apply(ant.Light())
		col := ui.Column().Style(s.Gap(8), s.Width(s.Fill))
		col.Children(func() {
			ant.Alert("信息提示", ant.AlertType(ant.StatusInfo),
				ant.AlertDescription("这是一条信息"))
			ant.Alert("保存成功", ant.AlertType(ant.StatusSuccess))
			ant.Alert("磁盘空间不足", ant.AlertType(ant.StatusWarning))
			ant.Alert("连接失败", ant.AlertType(ant.StatusError))
			ant.Alert("可关闭的提示", ant.AlertClosable(), ant.AlertOnClose(func() { closed++ }))
		})
	}
	tt := ui.NewTester(view, 480, 400)
	tt.Frame()
	for _, want := range []string{"信息提示", "保存成功", "磁盘空间不足", "连接失败", "可关闭的提示"} {
		if !tt.HasText(want) {
			t.Errorf("提示条 %q 未渲染", want)
		}
	}
	if err := tt.Click("关闭"); err != nil {
		t.Fatalf("点击关闭失败: %v", err)
	}
	tt.Frame()
	if closed != 1 {
		t.Errorf("AlertClosable 触发 %d 次, want 1", closed)
	}
	// 关闭先播 300ms 退场（详见 uiux_alert_exit_motion_test），结束后消失。
	if !tt.HasText("可关闭的提示") {
		t.Error("Alert 关闭动画中途不应提前移除")
	}
	tt.Advance(300 * time.Millisecond)
	if tt.HasText("可关闭的提示") {
		t.Error("Alert 关闭退场结束后仍显示")
	}
}

func TestModalOpenAndActions(t *testing.T) {
	open, okCount, cancelCount := ui.NewSignal(true), 0, 0
	view := func() {
		ant.Apply(ant.Light())
		ant.Modal(open, "确认操作",
			func() {
				ant.Paragraph("此操作不可撤销，是否继续？")
			},
			ant.ModalOnOk(func() { okCount++ }),
			ant.ModalOnCancel(func() { cancelCount++ }))
	}
	tt := ui.NewTester(view, 640, 400)
	tt.Frame()
	tt.Advance(300 * time.Millisecond) // 等弹窗进入动效结束，按钮就位后再点
	if !tt.HasText("此操作不可撤销，是否继续？") {
		t.Fatal("弹窗内容未渲染")
	}
	if err := tt.Click("确定"); err != nil {
		t.Fatalf("点击确定失败: %v", err)
	}
	tt.Frame()
	if okCount != 1 || open.Peek() {
		t.Errorf("OnOk=%d open=%v, want OnOk=1 open=false", okCount, open.Peek())
	}
}

func TestModalCancel(t *testing.T) {
	open, cancelCount := ui.NewSignal(true), 0
	view := func() {
		ant.Apply(ant.Light())
		ant.Modal(open, "取消测试", func() {}, ant.ModalOnCancel(func() { cancelCount++ }))
	}
	tt := ui.NewTester(view, 480, 320)
	tt.Frame()
	tt.Advance(300 * time.Millisecond) // 等弹窗进入动效结束，按钮就位后再点
	if err := tt.Click("取消"); err != nil {
		t.Fatalf("点击取消失败: %v", err)
	}
	tt.Frame()
	if cancelCount != 1 || open.Peek() {
		t.Errorf("OnCancel=%d open=%v, want 1/false", cancelCount, open.Peek())
	}
}

// 程序化 open.Set(false) 只是受控关闭，不应触发 ModalOnCancel；再次 open.Set(true)
// 仍能重新打开（内部代理信号与外部信号保持同步）。
func TestModalProgrammaticCloseNoCancel(t *testing.T) {
	open, cancelCount, okCount := ui.NewSignal(true), 0, 0
	view := func() {
		ant.Apply(ant.Light())
		ant.Modal(open, "程序化关闭",
			func() { ant.Paragraph("正文内容") },
			ant.ModalOnCancel(func() { cancelCount++ }),
			ant.ModalOnOk(func() { okCount++ }))
	}
	tt := ui.NewTester(view, 480, 320)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("正文内容") {
		t.Fatal("初始应打开")
	}
	open.Set(false)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if cancelCount != 0 || okCount != 0 {
		t.Errorf("程序化关闭触发 OnCancel=%d OnOk=%d, want 0/0", cancelCount, okCount)
	}
	if tt.HasText("正文内容") {
		t.Error("程序化关闭后对话框仍显示")
	}
	open.Set(true)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("正文内容") {
		t.Error("再次 open.Set(true) 后对话框未重新显示")
	}
	// 重新打开后用户点取消仍应触发回调。
	if err := tt.Click("取消"); err != nil {
		t.Fatalf("点击取消失败: %v", err)
	}
	tt.Frame()
	if cancelCount != 1 || open.Peek() {
		t.Errorf("OnCancel=%d open=%v, want 1/false", cancelCount, open.Peek())
	}
}

// ModalWidth 的参数是主题单位（须经 t.Space 换算），不能当成 DIP 直接用：
// 180 单位 = 720px，应比默认的 520px 更宽，居中面板的标题左移 100px。
// 回归：曾把 180 当成 180px，传了 ModalWidth 反而比默认更窄。
func TestModalWidthUsesThemeUnits(t *testing.T) {
	const title = "宽度换算测试"
	titleX := func(opts ...ant.ModalOption) float32 {
		open := ui.NewSignal(true)
		view := func() {
			ant.Apply(ant.Light())
			ant.Modal(open, title, func() {}, opts...)
		}
		tt := ui.NewTester(view, 1280, 800)
		tt.Frame()
		tt.Advance(600 * time.Millisecond)
		tt.Frame()
		r, ok := tt.Find(title)
		if !ok {
			t.Fatalf("未找到标题 %q", title)
		}
		return r.X
	}
	defX, wideX := titleX(), titleX(ant.ModalWidth(180))
	if d := defX - wideX; d < 95 || d > 105 {
		t.Errorf("ModalWidth(180) 标题左移 %.1fpx, want 100（180 单位应比默认 130 单位宽 200px）", d)
	}
}

// ConfirmContent 的正文必须真的渲染出来；ConfirmDanger 让确定按钮用危险色
// （默认是主色）。两者都是只给标题即可弹出的 Confirm 的定制项。
func TestConfirmContentAndDanger(t *testing.T) {
	const (
		title   = "删除项目"
		content = "此操作不可撤销"
	)
	render := func(opts ...ant.ModalOption) *ui.Tester {
		open := ui.NewSignal(true)
		view := func() {
			ant.Apply(ant.Light())
			ant.Confirm(open, title, opts...)
		}
		tt := ui.NewTester(view, 800, 480)
		tt.Frame()
		tt.Advance(600 * time.Millisecond)
		tt.Frame()
		return tt
	}
	okColor := func(tt *ui.Tester) (R, G, B uint8) {
		btn, ok := tt.Find(ant.CurrentLocale().Ok)
		if !ok {
			t.Fatalf("未找到确定按钮 %q", ant.CurrentLocale().Ok)
		}
		// Find 返回的是文字矩形：向左 10px 取按钮内边距处的底色（避开白色文字
		// 及其抗锯齿过渡）。
		col := tt.Image().RGBAAt(int(btn.X-10), int(btn.Y+btn.H/2))
		return col.R, col.G, col.B
	}

	plain := render()
	if plain.HasText(content) {
		t.Error("未传 ConfirmContent 却渲染了正文")
	}
	if R, G, B := okColor(plain); R > 120 || G > 120 {
		t.Errorf("默认确定按钮应为蓝色主色，实际 rgb(%d,%d,%d)", R, G, B)
	}

	withText := render(ant.ConfirmContent(content))
	if !withText.HasText(content) {
		t.Error("ConfirmContent 的正文未渲染")
	}
	if R, G, B := okColor(withText); R > 120 || G > 120 {
		t.Errorf("带正文时确定按钮应仍为主色，实际 rgb(%d,%d,%d)", R, G, B)
	}

	danger := render(ant.ConfirmDanger())
	want := ant.Light().Error
	if R, G, B := okColor(danger); int(R) < int(want.R)-40 || G > 120 || B > 120 {
		t.Errorf("ConfirmDanger 后确定按钮应为危险色，实际 rgb(%d,%d,%d)", R, G, B)
	}
}

func TestProgressLine(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		col := ui.Column().Style(s.Gap(8), s.Width(s.Fill))
		col.Children(func() {
			ant.Progress(0)
			ant.Progress(68)
			ant.Progress(100)
		})
	}
	tt := ui.NewTester(view, 400, 200)
	tt.Frame()
	// antd：percent ≥ 100 自动进入 success 态，以实心圆勾代替百分比文字。
	if !tt.HasText("0%") || !tt.HasText("68%") {
		t.Error("进度百分比文本未渲染完整")
	}
	if tt.HasText("100%") {
		t.Error("100% 应自动进入 success 态并以图标代替百分比")
	}
}

func TestSpinRenders(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		col := ui.Column().Style(s.Gap(12), s.Padding(16))
		col.Children(func() {
			ant.Spinner(ant.SpinnerTip("加载中…"))
			ant.Spinner(ant.SpinnerCenter(), ant.SpinnerTip("正在保存"))
			ant.Spinner()
		})
	}
	tt := ui.NewTester(view, 360, 220)
	tt.Frame()
	if !tt.HasText("加载中…") || !tt.HasText("正在保存") {
		t.Error("Spinner tip 未渲染")
	}
}

func TestFeedbackFollowsThemeAndDensity(t *testing.T) {
	for _, tk := range []*ant.AntToken{
		ant.Light(),
		ant.Dark(),
		ant.Light(ant.WithDensity(ant.Compact)),
		ant.Dark(ant.WithDensity(ant.Compact), ant.WithPrimary(s.Hex("#7c3aed"))),
	} {
		token := tk
		open := ui.NewSignal(true)
		view := func() {
			ant.Apply(token)
			col := ui.Column().Style(s.Gap(8), s.Width(s.Fill))
			col.Children(func() {
				ant.Alert("提示", ant.AlertType(ant.StatusWarning))
				ant.Progress(42)
				ant.Spinner(ant.SpinnerTip("加载中"))
				ant.Modal(open, "弹窗", func() { ant.Paragraph("内容") })
			})
		}
		tt := ui.NewTester(view, 400, 320)
		tt.Frame()
		// 等待 Modal 开场动画（200ms）结束，之后不应再持续请求帧。
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		if tt.FrameRequested() {
			t.Errorf("密度 %v 下反馈控件持续请求帧", token.Density)
		}
	}
}
