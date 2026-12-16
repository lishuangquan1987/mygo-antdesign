package ant_test

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestWatermarkClipsToHost 守护水印的绘制范围：水印只在包裹内容的矩形内
// 平铺，不铺满整个窗口（早前用整窗矩形导致侧栏与工具条也被铺上水印）。
//
// 断言的是几何裁剪，与水印文字内容无关：这里用 ASCII 文案，避免 CI 镜像
// 缺中文字体时「字形画不出来」导致两帧完全一致（那是字体环境问题，不是
// 控件问题）。
func TestWatermarkClipsToHost(t *testing.T) {
	img := func(withWatermark bool) *image.RGBA {
		tt := ui.NewTester(func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(40)).Children(func() {
				if withWatermark {
					ant.Watermark("INTERNAL", func() {
						ui.Column().Style(s.Width(200), s.Height(80)).Children(func() {})
					})
					return
				}
				ui.Column().Style(s.Width(200), s.Height(80)).Children(func() {})
			})
		}, 400, 300)
		tt.Frame()
		return tt.Image()
	}

	plain := img(false)
	marked := img(true)

	minX, minY, maxX, maxY := 1<<30, 1<<30, -1, -1
	b := marked.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if plain.RGBAAt(x, y) != marked.RGBAAt(x, y) {
				if x < minX {
					minX = x
				}
				if y < minY {
					minY = y
				}
				if x > maxX {
					maxX = x
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if maxX < 0 {
		t.Fatal("水印未绘制：两帧完全一致")
	}
	// 水印宿主是 FillWidth 的列，宽度撑满内边距内的可用区，但高度只到内容
	// 底部（40+80）。关键约束是纵向不铺满整窗（此前的 bug 会画到窗口底边）。
	if minY < 38 || maxY > 122 {
		t.Errorf("水印纵向越出宿主：y 范围 %d~%d，期望落在 40~120 内", minY, maxY)
	}
	if minX < 38 {
		t.Errorf("水印横向越出宿主：x 起点 %d，期望不小于 40", minX)
	}
	// 行末最后一个字块也不得越出宿主右缘（400-40）：此前按 r.X+r.W 起排、
	// 字块自身宽度会探出宿主 20~60px；现由显式 Clip 保证。
	if maxX > 362 {
		t.Errorf("水印横向越出宿主右缘：x 终点 %d，期望不大于 360", maxX)
	}
}

// TestWatermarkClipsInScroll 守护 Gallery 里的真实场景：多张卡片排在滚动容器里，
// 每张卡片内的水印只能铺在自己的宿主矩形内。此前 DrawOver 的画笔在首个绘制
// 调用前没有同步到宿主位置，字块会按上一张卡片的位置继续平铺到卡片之外。
func TestWatermarkClipsInScroll(t *testing.T) {
	view := func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			sc := ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill))
			sc.Children(func() {
				col := ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(16), s.Gap(16))
				col.Children(func() {
					for i := 0; i < 2; i++ {
						card := ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Background(s.RGB(255, 255, 255)), s.Padding(16))
						card.Children(func() {
							ant.Watermark("INTERNAL", func() {
								ui.Column().Style(s.Width(s.Fill), s.Height(60)).Children(func() { ui.Text("body") })
							})
						})
					}
				})
			})
		})
	}
	tt := ui.NewTester(view, 600, 400)
	tt.Frame()
	tt.Frame()
	img := tt.Image()
	if img == nil {
		t.Fatal("无渲染帧")
	}
	// 两张卡片之间与第二张卡片下方都是白底（无水印）：检查卡片间隙带
	// （第一张卡片底部到第二张卡片顶部之间）没有任何水印像素。
	// 卡片 1：y 16~(16+16+60+16)=108；间隙 108~124；卡片 2：124~216。
	for y := 110; y < 122; y++ {
		for x := 20; x < 580; x++ {
			px := img.RGBAAt(x, y)
			if px.R < 250 || px.G < 250 || px.B < 250 {
				t.Fatalf("水印越出卡片铺到了卡片间隙 (%d,%d)：rgba=%v", x, y, px)
			}
		}
	}
}
