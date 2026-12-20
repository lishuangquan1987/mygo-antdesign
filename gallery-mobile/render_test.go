package main

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
	sample "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
)

// TestRenderPages 逐页渲染 gallery-mobile 的总览 / 状态矩阵 / 分类页 /
// 控件详情页到输出目录，供人工目检真实使用效果（不作为基线比对）。
// 调试：GALLERY_MOBILE_SHOTS 为空时跳过；设为输出目录时执行。
func TestRenderPages(t *testing.T) {
	dir := os.Getenv("GALLERY_MOBILE_SHOTS")
	if dir == "" {
		t.Skip("GALLERY_MOBILE_SHOTS 未设置")
	}
	renderGalleryPages(t, dir, false)
}

// TestRenderDarkPages 以暗色主题渲染同一套页面（GALLERY_MOBILE_SHOTS_DARK
// 指定输出目录；为空时跳过），用于逐页核对亮暗主题样式是否都正确覆写。
func TestRenderDarkPages(t *testing.T) {
	dir := os.Getenv("GALLERY_MOBILE_SHOTS_DARK")
	if dir == "" {
		t.Skip("GALLERY_MOBILE_SHOTS_DARK 未设置")
	}
	renderGalleryPages(t, dir, true)
}

type renderPage struct {
	name string
	tab  int
	key  string
}

// galleryRenderPages 总览 / 状态矩阵 / 分类页 / 各控件详情页的完整渲染清单。
func galleryRenderPages(t *testing.T) []renderPage {
	t.Helper()
	ensureMobileSamples()
	pages := []renderPage{
		{"home", 0, "home"},
		{"states", 1, "states"},
	}
	// 每个分类一张清单页 + 每个控件页一张详情页（页名转文件名安全形式）。
	for _, cat := range catOrder {
		if len(catComponents(cat)) == 0 {
			continue
		}
		pages = append(pages, renderPage{"cat-" + catSlug(cat), tabOfCat(cat), "cat:" + string(cat)})
	}
	for _, cat := range catOrder {
		for _, e := range catComponents(cat) {
			name := "comp-" + strings.TrimPrefix(e.page, "M-")
			pages = append(pages, renderPage{name, tabOfCat(cat), "comp:" + e.page})
		}
	}
	return pages
}

// renderGalleryPages 渲染清单到 dir；dark=true 时设置暗色信号并 Apply(Dark)。
func renderGalleryPages(t *testing.T, dir string, dark bool) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	pages := galleryRenderPages(t)
	for _, p := range pages {
		t.Run(p.name, func(t *testing.T) {
			g := NewMobileGallery()
			if dark {
				g.dark.Set(true)
			}
			g.tab.Set(p.tab)
			g.page.Set(p.key)
			frame := renderApp(t, func() {
				if dark {
					antmobile.Apply(antmobile.Dark())
				} else {
					antmobile.Apply(antmobile.Light())
				}
				g.root()
			})
			out := filepath.Join(dir, sanitize(p.name)+".png")
			if err := os.WriteFile(out, frame, 0o644); err != nil {
				t.Fatal(err)
			}
			t.Logf("已输出 %s", out)
		})
	}
}

// tabOfCat 分类的默认页签下标（与 selectTab 的映射一致；无对应页签回总览）。
func tabOfCat(cat sample.Category) int {
	switch cat {
	case sample.CatDisplay:
		return 2
	case sample.CatInput:
		return 3
	case sample.CatFeedback:
		return 4
	default:
		return 0
	}
}

// catSlug 分类的 ASCII 文件名 slug（internal/check 要求仓库内路径 ASCII）。
func catSlug(cat sample.Category) string {
	switch cat {
	case sample.CatGeneral:
		return "general"
	case sample.CatLayout:
		return "layout"
	case sample.CatNav:
		return "nav"
	case sample.CatDisplay:
		return "display"
	case sample.CatInput:
		return "input"
	case sample.CatFeedback:
		return "feedback"
	case sample.CatGuide:
		return "guide"
	case sample.CatExperimental:
		return "experimental"
	case sample.CatOther:
		return "other"
	}
	return "misc"
}

// sanitize 文件名安全化（替换路径分隔符与空白）。
func sanitize(name string) string {
	r := strings.NewReplacer(" ", "_", "/", "-", "\\", "-", ":", "-")
	return r.Replace(name)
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
