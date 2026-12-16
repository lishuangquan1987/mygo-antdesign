package main

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestPreviewScrollReachesCardBottom 用户反馈：滚到底仍看不到最后一张
// 卡片的底部。这里直接断言：滚到上限后，内容区底部若干行必须是背景色
// （若内容被裁切，底部一行会残留卡片边框或文字像素）。
func TestPreviewScrollReachesCardBottom(t *testing.T) {
	for _, page := range []string{"Button", "Card", "Alert", "Table", "Descriptions"} {
		t.Run(page, func(t *testing.T) { scrollToBottomCase(t, page) })
	}
}

func scrollToBottomCase(t *testing.T, page string) {
	g := newTestGallery()
	g.selected.Set(page)
	tt := ui.NewTester(g.View, 1280, 800)
	tt.Frame()

	st := g.scrollFor(page)
	t.Logf("首帧 MaxY=%.1f", st.MaxY())
	if st.MaxY() <= 0 {
		return // 内容不足一屏，无需滚动
	}

	st.ScrollTo(0, math.MaxFloat32) // 夹到上限
	tt.Frame()
	t.Logf("滚到底 MaxY=%.1f Y=%.1f", st.MaxY(), st.Y())

	img := tt.Image()
	if img == nil {
		t.Fatal("无渲染帧")
	}
	b := img.Bounds()
	// 内容区横坐标从侧栏右侧开始（侧栏 240 宽）。
	startX := 260
	bg := img.At(b.Max.X-3, b.Max.Y-3)
	for y := b.Max.Y - 1; y >= b.Max.Y-6; y-- {
		nonBg := 0
		for x := startX; x < b.Max.X-6; x += 4 {
			r, g1, b1, _ := img.At(x, y).RGBA()
			r2, g2, b2, _ := bg.RGBA()
			if r != r2 || g1 != g2 || b1 != b2 {
				nonBg++
			}
		}
		if nonBg > 3 {
			t.Fatalf("滚到底后 y=%d 仍是非背景像素 %d 个：内容被裁切", y, nonBg)
		}
	}
}
