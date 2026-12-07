package ant_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

func TestAlertVariantsAndClose(t *testing.T) {
	closed := 0
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		col := ui.Column(c).Gap(8).FillWidth()
		col.Children(func() {
			ant.Alert(c, "信息提示", ant.AlertType(ant.StatusInfo),
				ant.AlertDescription("这是一条信息"))
			ant.Alert(c, "保存成功", ant.AlertType(ant.StatusSuccess))
			ant.Alert(c, "磁盘空间不足", ant.AlertType(ant.StatusWarning))
			ant.Alert(c, "连接失败", ant.AlertType(ant.StatusError))
			ant.Alert(c, "可关闭的提示", ant.AlertClosable(), ant.AlertOnClose(func() { closed++ }))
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
	// 关闭后提示条消失。
	if tt.HasText("可关闭的提示") {
		t.Error("关闭后提示条仍显示")
	}
}

func TestModalOpenAndActions(t *testing.T) {
	open, okCount, cancelCount := true, 0, 0
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.Modal(c, &open, "确认操作",
			func() {
				ant.Paragraph(c, "此操作不可撤销，是否继续？")
			},
			ant.ModalOnOk(func() { okCount++ }),
			ant.ModalOnCancel(func() { cancelCount++ }))
	}
	tt := ui.NewTester(view, 640, 400)
	tt.Frame()
	if !tt.HasText("此操作不可撤销，是否继续？") {
		t.Fatal("弹窗内容未渲染")
	}
	if err := tt.Click("确定"); err != nil {
		t.Fatalf("点击确定失败: %v", err)
	}
	tt.Frame()
	if okCount != 1 || open {
		t.Errorf("OnOk=%d open=%v, want OnOk=1 open=false", okCount, open)
	}
}

func TestModalCancel(t *testing.T) {
	open, cancelCount := true, 0
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.Modal(c, &open, "取消测试", func() {}, ant.ModalOnCancel(func() { cancelCount++ }))
	}
	tt := ui.NewTester(view, 480, 320)
	tt.Frame()
	if err := tt.Click("取消"); err != nil {
		t.Fatalf("点击取消失败: %v", err)
	}
	tt.Frame()
	if cancelCount != 1 || open {
		t.Errorf("OnCancel=%d open=%v, want 1/false", cancelCount, open)
	}
}

func TestProgressLine(t *testing.T) {
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		col := ui.Column(c).Gap(8).FillWidth()
		col.Children(func() {
			ant.Progress(c, 0)
			ant.Progress(c, 68)
			ant.Progress(c, 100)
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
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		col := ui.Column(c).Gap(12).Padding(16)
		col.Children(func() {
			ant.Spinner(c, ant.SpinnerTip("加载中…"))
			ant.Spinner(c, ant.SpinnerCenter(), ant.SpinnerTip("正在保存"))
			ant.Spinner(c)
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
		ant.Dark(ant.WithDensity(ant.Compact), ant.WithPrimary(ui.Hex("#7c3aed"))),
	} {
		token := tk
		open := true
		view := func(c *ui.Context) {
			ant.Apply(c, token)
			col := ui.Column(c).Gap(8).FillWidth()
			col.Children(func() {
				ant.Alert(c, "提示", ant.AlertType(ant.StatusWarning))
				ant.Progress(c, 42)
				ant.Spinner(c, ant.SpinnerTip("加载中"))
				ant.Modal(c, &open, "弹窗", func() { ant.Paragraph(c, "内容") })
			})
		}
		tt := ui.NewTester(view, 400, 320)
		tt.Frame()
		// 等待 Modal 开场动画（200ms）结束，之后不应再持续请求帧。
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		if tt.FramePending() {
			t.Errorf("密度 %v 下反馈控件持续请求帧", token.Density)
		}
	}
}
