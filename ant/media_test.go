package ant_test

import (
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func TestDrawerOpensAndCloses(t *testing.T) {
	open := ui.NewSignal(false)
	view := func() {
		ant.Apply(ant.Light())
		ant.Button("打开抽屉", ant.Primary(),
			ant.OnClick(func() { open.Set(true) }))
		ant.Drawer(open, "设置", func() {
			ant.Paragraph("抽屉内容")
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
	if open.Get() {
		t.Error("点击关闭后 open 仍为 true")
	}
}

func TestProgressCircle(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		row := ui.Row().Style(s.Gap(16), s.Align(s.Center))
		row.Children(func() {
			ant.ProgressCircle(68)
			ant.ProgressCircle(100, ant.ProgressStatus(ant.StatusSuccess))
			ant.ProgressCircle(30, ant.ProgressStatus(ant.StatusError))
		})
	}
	tt := ui.NewTester(view, 420, 180)
	tt.Frame()
	// success / error 态以图标代替百分比（antd）；只有 68% 仍显示百分比文字。
	for _, want := range []string{"68%"} {
		if !tt.HasText(want) {
			t.Errorf("环形进度未渲染 %q", want)
		}
	}
	if tt.HasText("100%") || tt.HasText("30%") {
		t.Error("success / error 态的环形进度应以图标代替百分比文字")
	}
}

func TestImageAndColorPickerRender(t *testing.T) {
	img := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 8, 8)))
	color := ui.NewSignal(s.Hex("#1677ff"))
	toggled := ui.NewSignal(false)
	view := func() {
		ant.Apply(ant.Light())
		row := ui.Row().Style(s.Gap(16), s.Align(s.Center))
		row.Children(func() {
			ant.Image(img, ant.ImageWidth(8))
			ant.ColorPicker(color)
			ant.ColorPanel(color)
			ant.Toggle(toggled, "B")
			ant.Affix(func() {
				ant.Paragraph("固钉内容")
			}, ant.AffixTopDIP(4))
		})
	}
	tt := ui.NewTester(view, 640, 320)
	tt.Frame()
	if !tt.HasText("固钉内容") {
		t.Error("Affix 内容未渲染")
	}
	if tt.FrameRequested() {
		t.Error("图片/取色器持续请求帧")
	}
}

func TestIconImageSourcePreview(t *testing.T) {
	svg, err := ui.ParseSVG([]byte(ant.Search))
	if err != nil {
		t.Fatal(err)
	}
	view := func() {
		ant.Apply(ant.Light())
		ant.Image(svg, ant.ImageWidth(6))
	}
	tt := ui.NewTester(view, 320, 200)
	tt.Frame()
	if tt.FrameRequested() {
		t.Error("SVG 图片持续请求帧")
	}
}

func TestImagePreviewToolbar(t *testing.T) {
	// 打开预览后应出现工具条（缩小/放大/旋转/重置），点击工具不 panic。
	src := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 64, 64)))
	view := func() {
		ant.Apply(ant.Light())
		ant.Image(src, ant.ImagePreview(true))
	}
	tt := ui.NewTester(view, 480, 360)
	tt.Frame()
	// 若预览未打开则点击图片打开（预览默认关闭）。
	if !tt.HasText("重置") {
		tt.ClickAt(ui.Point{X: 32, Y: 32})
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
