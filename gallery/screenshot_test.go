package main

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
	samples "github.com/lishuangquan1987/mygo-antdesign/samples"
)

// docsScale 是 docs/images 截图的像素密度（每 DIP 的设备像素数）：1280×800
// 的窗口输出 2560×1600 的 PNG。README 按内容列宽缩放显示，高分屏上文字
// 仍然清晰；1 倍密度在视网膜屏上会被放大而发虚。可用 WRITE_DOCS_SCALE
// 覆盖（如 1 用于比对旧图）。
const docsScale = 2

// savePNG 用无窗口 Tester 渲染一帧并写 PNG（像素密度见 docsScale）。
func savePNG(t *testing.T, path string, view func(), w, h int) {
	t.Helper()
	scale := float32(docsScale)
	if v := os.Getenv("WRITE_DOCS_SCALE"); v != "" {
		f, err := strconv.ParseFloat(v, 32)
		if err != nil || f <= 0 {
			t.Fatalf("WRITE_DOCS_SCALE=%q 不是正数", v)
		}
		scale = float32(f)
	}
	tt := ui.NewTester(view, w, h)
	// 与真实 Gallery（main.go 的 mygo.App.SetLocale）一致：原生控件文案为中文。
	tt.SetLocale("zh-Hans")
	tt.SetScale(scale)
	tt.Frame()
	tt.Frame() // 第二帧：滚动容器内的首帧布局在第二帧才稳定，与真实应用一致
	img := tt.Image()
	if img == nil {
		t.Fatalf("%s: 无渲染帧", path)
	}
	var buf bytes.Buffer
	// BestCompression：2 倍密度的 PNG 体积约为 1 倍的 4 倍，默认压缩级别
	// 下单张超过 300 KB；最高级别可再减一成以上，像素完全相同。
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&buf, img); err != nil {
		t.Fatalf("%s: 编码 PNG 失败: %v", path, err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("%s: %dx%d", filepath.Base(path), img.Bounds().Dx(), img.Bounds().Dy())
}

// docsPage 新建一个停在指定控件页的 Gallery（亮 / 暗）。
func docsPage(page string, dark bool) *Gallery {
	g := NewGallery()
	g.selected = page
	g.dark = dark
	return g
}

// TestWriteDocsScreenshots 生成 README 用的截图（仓库内提交，便于审阅视觉回归）。
// 默认跳过；需要更新时运行：
//
//	WRITE_DOCS_SCREENSHOTS=1 go test ./gallery -run TestWriteDocsScreenshots
//
// 每张截图都用独立的 Gallery：侧栏选中项、滚动位置、已展开的代码等状态
// 不会从上一张带到下一张（曾经因此出现「内容是 Alert、侧栏却高亮 Button」
// 的错位截图）。注册清单与 main.go 一致（registerAllDemos），总览页的
// 控件计数与侧栏目录才是当前版本。
func TestWriteDocsScreenshots(t *testing.T) {
	if os.Getenv("WRITE_DOCS_SCREENSHOTS") != "1" {
		t.Skip("设置 WRITE_DOCS_SCREENSHOTS=1 生成 docs/images 截图")
	}
	registerAllDemos()

	dir := filepath.Join("..", "docs", "images")

	// 组件总览（亮色）：标题 + 工具条 + 按类别分组的控件卡片栅格。
	home := NewGallery()
	savePNG(t, filepath.Join(dir, "home.png"), home.View, 1280, 800)

	// 亮色控件页（Button）：展开第一张卡片的代码，一屏同时展示
	// 实时预览与带语法高亮的真实示例代码。
	light := docsPage("Button", false)
	for _, p := range samples.Pages() {
		if p.Name == "Button" && len(p.Samples) > 0 {
			light.expanded = map[string]bool{"Button|" + p.Samples[0].Title: true}
			break
		}
	}
	savePNG(t, filepath.Join(dir, "gallery.png"), light.View, 1280, 800)

	// 暗色控件页（Alert，反馈类）：同一套目录与卡片在暗色主题下的样子。
	savePNG(t, filepath.Join(dir, "gallery-dark.png"), docsPage("Alert", true).View, 1280, 800)

	// 最小示例（README 快速开始，与 quickstart.go 逐字同步的代码）。
	// 画布按内容高度收紧（内容到登录按钮约 190 DIP），不留大片空白。
	name := ""
	remember := false
	quickstart := func() {
		c := ui.Current()
		ant.Apply(ant.Light(ant.WithPrimary(s.RGB(0x16, 0x77, 0xff))))
		t := c.Theme()
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		col := ui.Column().Style(s.Gap(t.Space(3)), s.Padding(t.Space(6)), s.Width(s.Fill))
		col.Children(func() {
			ant.Title("登录", ant.H2)
			ant.TextInput(&name, ant.Placeholder("用户名"))
			ant.Checkbox(&remember, "记住我")
			ant.Button("登录", ant.Primary())
		})
	}
	savePNG(t, filepath.Join(dir, "quickstart.png"), quickstart, 640, 240)
}
