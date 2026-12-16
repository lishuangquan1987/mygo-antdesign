package main

import (
	"bytes"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	samples "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
)

// TestGalleryAuditFull 全覆盖审查截图（visual-audit 工作流 C-2 的完整模式）。
// 既有的 TestGalleryAuditScreenshots / TestGalleryAuditExtra 只截「顶部」与
// 「滚到底」，长页面中间的示例卡片看不到；本测试按视口逐屏滚动（相邻屏重叠
// 120px），亮色与暗色各自覆盖页面全部卡片，另补紧凑（「小」档）、展开首个
// 示例的代码区、窄窗口 900×600 的顶部与底部：
//
//	gallery-<页名>-light-s<k>.png          亮色第 k 屏（k 从 0 起）
//	gallery-<页名>-dark-s<k>.png           暗色第 k 屏
//	gallery-<页名>-compact.png             「小」档（紧凑密度 + 12 号字）顶部
//	gallery-<页名>-code.png                展开第一个示例的代码区
//	gallery-<页名>-narrowtop-light.png     900×600 顶部
//	gallery-<页名>-narrowbottom-light.png  900×600 滚到底
//
// 用法：
//
//	GALLERY_CAPTURE=1 GALLERY_CAPTURE_DIR=images/gallery go test ./gallery -run TestGalleryAuditFull
//
// 可用 GALLERY_CAPTURE_PAGES="Button,Table" 只截指定页（页名，不是分组名）。
func TestGalleryAuditFull(t *testing.T) {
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

	pages := []string{homeName}
	for _, d := range samples.Pages() {
		pages = append(pages, d.Name)
	}

	const w, h = 1280, 800
	// 相邻屏重叠 40px，并扣掉粘性页头（约 183px）：步进若大于「视口高 − 页头」，
	// 每屏交界处会有一条带被页头遮住、不出现在任何一张图里。
	const step = float32(h-183) - 40
	const topOnly = float32(h) // step 不小于页高时只截顶部一屏
	n := 0
	for _, page := range pages {
		if !auditPageWanted(page) {
			continue
		}
		// 亮色 / 暗色：逐屏覆盖全部卡片。
		for _, cb := range []struct {
			name string
			dark bool
		}{{"light", false}, {"dark", true}} {
			g := NewGallery()
			g.dark.Set(cb.dark)
			g.brand.Set("")
			g.selected.Set(page)
			n += captureStepped(t, g, page, "gallery-"+page+"-"+cb.name, out, w, h, step)
		}
		// 紧凑（「小」档）：顶部一屏。
		g := NewGallery()
		g.brand.Set("")
		g.selected.Set(page)
		g.size.Set(sizeSmall)
		n += captureStepped(t, g, page, "gallery-"+page+"-compact", out, w, h, topOnly)

		// 展开第一个示例的代码区（代码视图懒构建，多给一帧）。
		if d := auditPageDemo(page); d != nil && len(d.Samples) > 0 {
			g := NewGallery()
			g.brand.Set("")
			g.selected.Set(page)
			g.expanded.Add(page + "|" + d.Samples[0].Title)
			n += captureStepped(t, g, page, "gallery-"+page+"-code", out, w, h, topOnly)
			// 再滚到代码区：预览区高的页面（如 Result）展开后代码区与操作条都在
			// 首屏之下，顶部一张看不到。把「收起代码」操作条滚到视口底部之上。
			g2 := NewGallery()
			g2.brand.Set("")
			g2.selected.Set(page)
			g2.expanded.Add(page + "|" + d.Samples[0].Title)
			tt := ui.NewTester(g2.View, float32(w), float32(h))
			tt.SetLocale("zh-Hans")
			tt.Frame()
			tt.Frame()
			tt.Frame()
			if st := g2.scrollFor(page); st != nil {
				if r, ok := tt.Find("收起代码"); ok {
					if target := r.Y + r.H - float32(h) + 24; target > 0 {
						st.ScrollTo(0, target)
					}
					tt.Frame()
				}
			}
			saveFrame(t, tt, filepath.Join(out, "gallery-"+page+"-code-view.png"))
			n++
		}

		// 窄窗口 900×600：顶部与滚到底（溢出 / 折行 / 遮挡）。
		g = NewGallery()
		g.brand.Set("")
		g.selected.Set(page)
		n += captureStepped(t, g, page, "gallery-"+page+"-narrowtop-light", out, 900, 600, topOnly)
		g = NewGallery()
		g.brand.Set("")
		g.selected.Set(page)
		tt := ui.NewTester(g.View, 900, 600)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		if page != homeName {
			if st := g.scrollFor(page); st != nil {
				st.ScrollTo(0, math.MaxFloat32)
				tt.Frame()
			}
		} else {
			for i := 0; i < 40; i++ {
				tt.Scroll(ui.Point{X: 450, Y: 300}, 0, 2000)
				tt.Frame()
			}
		}
		saveFrame(t, tt, filepath.Join(out, "gallery-"+page+"-narrowbottom-light.png"))
		n++
	}
	t.Logf("已输出 %d 张全覆盖审查截图到 %s", n, out)
}

// auditPageWanted 按 GALLERY_CAPTURE_PAGES（逗号分隔的页名）过滤；未设置时全量。
func auditPageWanted(page string) bool {
	filter := os.Getenv("GALLERY_CAPTURE_PAGES")
	if filter == "" {
		return true
	}
	for _, name := range strings.Split(filter, ",") {
		if strings.TrimSpace(name) == page {
			return true
		}
	}
	return false
}

// auditPageDemo 按页名找到控件页（找不到返回 nil）。
func auditPageDemo(page string) *samples.ControlPage {
	pages := samples.Pages()
	for i := range pages {
		if pages[i].Name == page {
			return &pages[i]
		}
	}
	return nil
}

// captureStepped 逐屏滚动截图：第 k 屏的滚动位置为 k*step（末屏夹到上限）；
// step 不小于页高时只截顶部一屏。控件页的滚动位置经 TrackScroll 状态直接
// 设置；首页的滚动未绑定状态，改用滚轮驱动，连续两帧相同即视为到底。
// 返回截图张数。
func captureStepped(t *testing.T, g *Gallery, page, prefix, out string, w, h int, step float32) int {
	t.Helper()
	tt := ui.NewTester(g.View, float32(w), float32(h))
	// 与真实 Gallery（main.go 的 SetLocale）及 samples 基线一致：原生控件文案为中文。
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame() // 滚动容器内的首帧布局（如 Watermark 宿主高度）第二帧才稳定
	tt.Frame() // 展开的代码视图按需构建，再给一帧
	topOnly := step >= float32(h)
	// 只截顶部时文件名不带屏号（gallery-X-compact.png），逐屏时带 -s<k>。
	path := func(k int) string {
		if topOnly {
			return filepath.Join(out, prefix+".png")
		}
		return steppedPath(out, prefix, k)
	}
	n := 0
	if page != homeName {
		st := g.scrollFor(page)
		if st == nil {
			t.Fatalf("%s: 无滚动状态", page)
		}
		st.ScrollTo(0, math.MaxFloat32)
		tt.Frame()
		maxY := st.MaxY()
		st.ScrollTo(0, 0)
		tt.Frame()
		saveFrame(t, tt, path(n))
		n++
		if topOnly {
			return n
		}
		for y := step; ; y += step {
			if y >= maxY {
				y = maxY
			}
			st.ScrollTo(0, y)
			tt.Frame()
			saveFrame(t, tt, path(n))
			n++
			if y >= maxY || n >= 60 {
				return n
			}
		}
	}
	var prev []byte
	for i := 0; i < 60; i++ {
		buf := encodeFrame(t, tt)
		if prev != nil && bytes.Equal(prev, buf) {
			return n
		}
		prev = buf
		if err := os.WriteFile(path(n), buf, 0o644); err != nil {
			t.Fatal(err)
		}
		n++
		if topOnly {
			return n
		}
		tt.Scroll(ui.Point{X: float32(w) / 2, Y: float32(h) / 2}, 0, step)
		tt.Frame()
	}
	return n
}

func steppedPath(out, prefix string, k int) string {
	return filepath.Join(out, prefix+"-s"+strconv.Itoa(k)+".png")
}

func encodeFrame(t *testing.T, tt *ui.Tester) []byte {
	t.Helper()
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

func saveFrame(t *testing.T, tt *ui.Tester, path string) {
	t.Helper()
	if err := os.WriteFile(path, encodeFrame(t, tt), 0o644); err != nil {
		t.Fatal(err)
	}
}
