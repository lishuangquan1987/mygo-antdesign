package main

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
	samples "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
	mobiledemo "github.com/lishuangquan1987/mygo-antdesign/v2/samples/mobile"
)

// TestRenderPages 逐页渲染 gallery-mobile 的总览 / 状态矩阵 / 分组页到
// images/gallery-mobile/，供人工目检真实使用效果（不作为基线比对）。
// 调试：GALLERY_MOBILE_SHOTS 为空时跳过；设为输出目录时执行。
func TestRenderPages(t *testing.T) {
	dir := os.Getenv("GALLERY_MOBILE_SHOTS")
	if dir == "" {
		t.Skip("GALLERY_MOBILE_SHOTS 未设置")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	for _, d := range mobiledemo.MobileDemos() {
		samples.Register(d)
	}

	g := NewMobileGallery()
	g.dark.Set(false) // 亮色

	type page struct {
		name string
		tab  int
		idx  int
	}
	pages := []page{
		{"overview", 0, -2},
		{"states", 1, -1},
	}
	demos := samples.All()
	for i, d := range demos {
		pages = append(pages, page{name: "group-" + d.Name, tab: i + 2, idx: i})
	}

	for _, p := range pages {
		t.Run(p.name, func(t *testing.T) {
			g.tab.Set(p.tab)
			g.page.Set(p.idx)
			rev := g.themeRev.Peek()
			frame := renderApp(t, func() {
				if g.themeRev.Peek() == rev {
					// 模拟根视图构建：Apply + root 与真机同一套代码路径。
					antmobile.Apply(antmobile.Light())
					g.root()
				}
			})
			out := filepath.Join(dir, p.name+".png")
			if err := os.WriteFile(out, frame, 0o644); err != nil {
				t.Fatal(err)
			}
			t.Logf("已输出 %s", out)
		})
	}
}

// renderApp 在 Tester 中渲染 gallery-mobile 根视图一帧并编码 PNG。
func renderApp(t *testing.T, view func()) []byte {
	t.Helper()
	tt := ui.NewTester(view, phoneW, phoneH)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	img := tt.Image()
	if img == nil {
		t.Fatal("无渲染帧")
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("编码 PNG 失败: %v", err)
	}
	return buf.Bytes()
}
