package ant_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXPaginationEllipsisHoverCrossfade：antd 6.7.2
// pagination/style/index.js:264-301 的 jump-prev/jump-next 省略号为常驻双层：
// `.ant-pagination-item-link-icon`（双箭头，opacity 0）与
// `.ant-pagination-item-ellipsis`（•••，opacity 1）都带 `transition: all 200ms`
// （未写 timing-function → CSS 默认 ease），hover 时图标 0→1、省略号 1→0。
// 本库 pagerEllipsis 原用 ui.Dynamic 硬切；改为双层 Opacity 交叉过渡后，按钮
// rect 内的 accent 蓝墨量应按 200ms 渐进（旧硬切在 MoveTo 首帧就达终态）。
func TestUIUXPaginationEllipsisHoverCrossfade(t *testing.T) {
	page := ui.NewSignal(1)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Pagination(page, 42)
	}, 800, 120)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	dl := ant.DefaultLocale()
	var rect ui.Rect
	found := false
	for _, n := range tt.Access().Nodes {
		if n.Label == dl.PaginationNext {
			rect = ui.Rect{X: float32(n.Bounds.X), Y: float32(n.Bounds.Y), W: float32(n.Bounds.W), H: float32(n.Bounds.H)}
			found = true
			break
		}
	}
	if !found {
		t.Fatal("未找到省略号（与下一页箭头共用读屏名）")
	}
	ink := func() int {
		img := uiuxCopy(tt.Image())
		sum := 0
		for y := int(rect.Y); y < int(rect.Y+rect.H); y++ {
			for x := int(rect.X); x < int(rect.X+rect.W); x++ {
				p := img.RGBAAt(x, y)
				if int(p.B) > int(p.R)+30 {
					sum += int(p.B) - int(p.R)
				}
			}
		}
		return sum
	}
	base := ink()
	full := 3028
	if tt.FrameRequested() {
		t.Fatal("静止 Pagination 不应请求帧")
	}
	tt.MoveTo(ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2})
	// MoveTo 结束会 Frame(+16ms)，但 hover 后的样式在下一帧才出现；此处仍应是
	// 初始省略号墨量（旧 ui.Dynamic 硬切在此已直接变成满蓝双箭头）。
	if got := ink(); got > base+60 {
		t.Errorf("MoveTo 结束时应仍为省略号墨量 %d，got %d（硬切？）", base, got)
	}
	if !tt.FrameRequested() {
		t.Fatal("省略号 hover 应启动 200ms opacity 过渡")
	}
	tt.Frame()
	early := ink()
	if early <= base+30 || early >= 1500 {
		t.Errorf("hover 后一帧 accent 墨量=%d，应在 %d 与 1500 之间（200ms 过渡中）", early, base)
	}
	tt.Advance(96 * time.Millisecond)
	mid := ink()
	if mid <= 2000 || mid >= full-100 {
		t.Errorf("hover 96ms 后 accent 墨量=%d，应已过半程但未到终态 %d", mid, full)
	}
	tt.Advance(104 * time.Millisecond)
	last := ink()
	if last < full-50 || last > full+50 {
		t.Errorf("hover 200ms 后 accent 墨量=%d，want 终态约 %d", last, full)
	}
	if tt.FrameRequested() {
		t.Fatal("省略号 hover 交叉过渡 200ms 后应停帧")
	}
	// 移出后反方向 1→0 也应平滑淡回省略号。
	tt.MoveTo(ui.Point{X: 2, Y: 100})
	tt.Advance(240 * time.Millisecond)
	if got := ink(); got > base+60 {
		t.Errorf("移出后蓝墨量=%d，应回到省略号基线 %d", got, base)
	}
	if tt.FrameRequested() {
		t.Fatal("省略号淡回完成后不应再请求帧")
	}
	t.Logf("Pagination ellipsis accent ink: base=%d early=%d mid=%d last=%d", base, early, mid, last)
}
