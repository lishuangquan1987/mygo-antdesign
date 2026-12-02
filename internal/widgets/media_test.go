package widgets_test

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal/icon"
	"github.com/lishuangquan1987/mygo-antdesign/internal/theme"
	widgets "github.com/lishuangquan1987/mygo-antdesign/internal/widgets"
)

func TestDrawerOpensAndCloses(t *testing.T) {
	open := false
	view := func(c *ui.Context) {
		theme.Apply(c, theme.Light())
		widgets.Button(c, "打开抽屉", widgets.Primary(),
			widgets.OnClick(func() { open = true }))
		widgets.Drawer(c, &open, "设置", func() {
			widgets.Paragraph(c, "抽屉内容")
		})
	}
	tt := ui.NewTester(view, 640, 400)
	tt.Frame()
	if tt.HasText("抽屉内容") {
		t.Fatal("未打开时抽屉内容不应渲染")
	}
	if err := tt.Click("打开抽屉"); err != nil {
		t.Fatalf("点击打开失败: %v", err)
	}
	tt.Frame()
	if !tt.HasText("设置") || !tt.HasText("抽屉内容") {
		t.Fatal("抽屉未打开")
	}
	// 等滑入动画结束再点关闭按钮（动画期间面板仍在窗口右缘外）。
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if err := tt.Click("关闭"); err != nil {
		t.Fatalf("点击关闭失败: %v", err)
	}
	tt.Frame()
	if open {
		t.Error("点击关闭后 open 仍为 true")
	}
}

func TestProgressCircle(t *testing.T) {
	view := func(c *ui.Context) {
		theme.Apply(c, theme.Light())
		row := ui.Row(c).Gap(16).AlignItems(ui.Center)
		row.Children(func() {
			widgets.ProgressCircle(c, 68)
			widgets.ProgressCircle(c, 100, widgets.ProgressStatusOpt(widgets.ProgressSuccess))
			widgets.ProgressCircle(c, 30, widgets.ProgressStatusOpt(widgets.ProgressError))
		})
	}
	tt := ui.NewTester(view, 420, 180)
	tt.Frame()
	for _, want := range []string{"68%", "100%", "30%"} {
		if !tt.HasText(want) {
			t.Errorf("环形进度未渲染 %q", want)
		}
	}
}

func TestImageAndColorPickerRender(t *testing.T) {
	img := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 8, 8)))
	color := ui.Hex("#1677ff")
	view := func(c *ui.Context) {
		theme.Apply(c, theme.Light())
		row := ui.Row(c).Gap(16).AlignItems(ui.Center)
		row.Children(func() {
			widgets.ImageEl(c, img, widgets.ImageWidth(8))
			widgets.ColorPicker(c, &color)
			widgets.ColorPanel(c, &color)
			widgets.Toggle(c, new(bool), "B")
			widgets.Affix(c, 4, func() {
				widgets.Paragraph(c, "固钉内容")
			})
		})
	}
	tt := ui.NewTester(view, 640, 320)
	tt.Frame()
	if !tt.HasText("固钉内容") {
		t.Error("Affix 内容未渲染")
	}
	if tt.FramePending() {
		t.Error("图片/取色器持续请求帧")
	}
}

func TestIconImageSourcePreview(t *testing.T) {
	svg, err := ui.ParseSVG([]byte(icon.Search))
	if err != nil {
		t.Fatal(err)
	}
	view := func(c *ui.Context) {
		theme.Apply(c, theme.Light())
		widgets.ImageEl(c, svg, widgets.ImageWidth(6))
	}
	tt := ui.NewTester(view, 320, 200)
	tt.Frame()
	if tt.FramePending() {
		t.Error("SVG 图片持续请求帧")
	}
}

func TestImagePreviewToolbar(t *testing.T) {
	// 打开预览后应出现工具条（缩小/放大/旋转/重置），点击工具不 panic。
	src := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 64, 64)))
	view := func(c *ui.Context) {
		theme.Apply(c, theme.Light())
		widgets.ImageEl(c, src, widgets.ImagePreview(true))
	}
	tt := ui.NewTester(view, 480, 360)
	tt.Frame()
	// 若预览未打开则点击图片打开（预览默认关闭）。
	if !tt.HasText("重置") {
		tt.ClickAt(32, 32)
		tt.Frame()
	}
	for _, want := range []string{"缩小", "放大", "旋转", "重置"} {
		if !tt.HasText(want) {
			t.Errorf("预览工具条按钮 %q 未渲染", want)
		}
	}
	for _, btn := range []string{"放大", "旋转", "重置", "缩小"} {
		if err := tt.Click(btn); err != nil {
			t.Fatalf("点击 %q 失败: %v", btn, err)
		}
		tt.Frame()
	}
}
