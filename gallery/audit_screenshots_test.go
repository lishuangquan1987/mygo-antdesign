package main

import (
	"bytes"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	samples "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
)

// TestGalleryAuditExtra 补充审查截图：
//  1. 每页滚到底部的状态（检查最后一张卡片是否完整显示）
//  2. 窄窗口 900x600（检查溢出/折行/遮挡）
//
// 用法：
//
//	GALLERY_CAPTURE=1 GALLERY_CAPTURE_DIR=/tmp/out go test ./gallery -run TestGalleryAuditExtra
func TestGalleryAuditExtra(t *testing.T) {
	if os.Getenv("GALLERY_CAPTURE") == "" {
		t.Skip("设置 GALLERY_CAPTURE=1 以生成审查截图")
	}
	registerAllDemos()

	out := os.Getenv("GALLERY_CAPTURE_DIR")
	if out == "" {
		out = filepath.Join("..", "images", "gallery")
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		t.Fatal(err)
	}

	type combo struct {
		suffix string
		dark   bool
		w, h   int
		scroll bool
	}
	combos := []combo{
		{"bottom-light", false, 1280, 800, true},
		{"bottom-dark", true, 1280, 800, true},
		{"narrow-light", false, 900, 600, true},
		{"narrow-dark", true, 900, 600, true},
	}

	for _, cb := range combos {
		// 首页滚到底（首页 Scroll 未绑定 TrackScroll，用滚轮事件驱动）。
		g := NewGallery()
		g.dark.Set(cb.dark)
		tt := ui.NewTester(g.View, float32(cb.w), float32(cb.h))
		tt.SetLocale("zh-Hans") // 与 main.go / samples 基线一致，原生控件文案为中文
		tt.Frame()
		for i := 0; i < 40; i++ {
			tt.Scroll(ui.Point{X: float32(cb.w) / 2, Y: float32(cb.h) / 2}, 0, 2000)
			tt.Frame()
		}
		tt.Advance(time.Second)
		tt.Frame()
		saveImg(t, tt, "gallery-home-"+cb.suffix, out)

		for _, d := range samples.Pages() {
			if filter := os.Getenv("GALLERY_CAPTURE_PAGES"); filter != "" {
				match := false
				for _, name := range strings.Split(filter, ",") {
					if strings.TrimSpace(name) == d.Name {
						match = true
						break
					}
				}
				if !match {
					continue
				}
			}
			g := NewGallery()
			g.dark.Set(cb.dark)
			g.selected.Set(d.Name)
			captureScroll(t, g, d.Name, "gallery-"+d.Name+"-"+cb.suffix, out, cb.w, cb.h, cb.scroll)
		}
	}
}

func saveImg(t *testing.T, tt *ui.Tester, name, out string) {
	t.Helper()
	img := tt.Image()
	if img == nil {
		t.Fatalf("%s: 无渲染帧", name)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("%s: 编码 PNG 失败: %v", name, err)
	}
	if err := os.WriteFile(filepath.Join(out, name+".png"), buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func captureScroll(t *testing.T, g *Gallery, page, name, out string, w, h int, scroll bool) int {
	t.Helper()
	tt := ui.NewTester(g.View, float32(w), float32(h))
	tt.SetLocale("zh-Hans") // 与 main.go / samples 基线一致，原生控件文案为中文
	tt.Frame()
	if scroll {
		if st := g.scrollFor(page); st != nil {
			st.ScrollTo(0, math.MaxFloat32) // 夹到上限
			tt.Frame()
		}
	}
	img := tt.Image()
	if img == nil {
		t.Fatalf("%s: 无渲染帧", name)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("%s: 编码 PNG 失败: %v", name, err)
	}
	path := filepath.Join(out, name+".png")
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return 1
}
