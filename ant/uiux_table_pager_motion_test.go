package ant_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXTablePagerHoverColorCSSEase：antd 6.7.2 pagination/style/index.js:431-434
// 的非当前页 `&:hover { transition: all motionDurationMid; background:
// colorBgTextHover }`（200ms，缺省 CSS 默认 ease）；独立 Pagination 的页码/
// 箭头早已有 200ms EaseCSS Colors，但 Table 内嵌 tablePager 的 ButtonBase
// 没有 ui.Animate：页码2/下一页从白底 hover 时直接硬切 #f0f0f0。
// 本轮给 tablePager 的页码与箭头按钮统一 200ms EaseCSS Colors，并验证
// 页码和箭头两条路径及移出回程。布局/页数/点击/当前项语义不变。
func TestUIUXTablePagerHoverColorCSSEase(t *testing.T) {
	rows := [][]string{{"A1", "v1"}, {"A2", "v2"}, {"A3", "v3"}, {"A4", "v4"}, {"A5", "v5"}}
	cols := []ant.TableColumn{{Title: "名称"}, {Title: "值"}}
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Table(cols, rows, ant.TablePageSize(2))
	}, 640, 520)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	dl := ant.DefaultLocale()
	page2, ok := tt.AccessByRole(ui.RoleButton, "2")
	if !ok {
		t.Fatal("找不到 Table 内嵌 pager 的页码 2")
	}
	next, ok := tt.AccessByRole(ui.RoleButton, dl.PaginationNext)
	if !ok {
		t.Fatal("找不到 Table 内嵌 pager 的下一页按钮")
	}
	if page2.Bounds.W != 32 || page2.Bounds.H != 32 || next.Bounds.W != 32 || next.Bounds.H != 32 {
		t.Fatalf("Table pager 按钮几何 page2=%+v next=%+v，want 32×32", page2.Bounds, next.Bounds)
	}
	const white, hoverGray = 0xffffff, 0xf0f0f0
	pxAt := func(b ui.Rect) uint32 {
		return uiuxPx(tt.Image(), b.X+4, b.Y+4)
	}
	if got := pxAt(page2.Bounds); got != white {
		t.Fatalf("Table pager 页码2 初始背景=%06x，want 白", got)
	}
	if got := pxAt(next.Bounds); got != white {
		t.Fatalf("Table pager 下一页 初始背景=%06x，want 白", got)
	}

	tt.MoveTo(ui.Point{X: page2.Bounds.X + page2.Bounds.W/2, Y: page2.Bounds.Y + page2.Bounds.H/2})
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("Table pager 页码 hover 应启动 200ms Colors 过渡")
	}
	first := pxAt(page2.Bounds)
	if first == white || first == hoverGray {
		t.Errorf("Table pager 页码 hover 首帧=%06x，应为白→#f0f0f0 中间色", first)
	}
	tt.Advance(96 * time.Millisecond)
	mid := pxAt(page2.Bounds)
	if mid == white || mid == hoverGray {
		t.Errorf("Table pager 页码 hover 96ms=%06x，应为中间色", mid)
	}
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("Table pager 页码 hover 96ms 时应仍在 200ms 过渡中")
	}
	tt.Advance(104 * time.Millisecond)
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("Table pager 页码 hover 200ms 后应停稳")
	}
	if got := pxAt(page2.Bounds); got != hoverGray {
		t.Errorf("Table pager 页码 hover 终态=%06x，want colorBgTextHover #f0f0f0", got)
	}

	// 同一次 hover 结束后移到下一页箭头：箭头路径也须 200ms，不能只修页码。
	tt.MoveTo(ui.Point{X: next.Bounds.X + next.Bounds.W/2, Y: next.Bounds.Y + next.Bounds.H/2})
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("Table pager 下一页箭头 hover 应启动 200ms Colors 过渡")
	}
	nextFirst := pxAt(next.Bounds)
	if nextFirst == white || nextFirst == hoverGray {
		t.Errorf("Table pager 下一页 hover 首帧=%06x，应为白→#f0f0f0 中间色", nextFirst)
	}
	tt.Advance(96 * time.Millisecond)
	nextMid := pxAt(next.Bounds)
	if nextMid == white || nextMid == hoverGray {
		t.Errorf("Table pager 下一页 hover 96ms=%06x，应为中间色", nextMid)
	}
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("Table pager 下一页 hover 96ms 时应仍在 200ms 过渡中")
	}
	tt.Advance(104 * time.Millisecond)
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("Table pager 下一页 hover 200ms 后应停稳")
	}
	if got := pxAt(next.Bounds); got != hoverGray {
		t.Errorf("Table pager 下一页 hover 终态=%06x，want #f0f0f0", got)
	}

	tt.MoveTo(ui.Point{X: 4, Y: 500})
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("Table pager 下一页移出应启动 200ms 回程过渡")
	}
	tt.Advance(96 * time.Millisecond)
	if got := pxAt(next.Bounds); got == white || got == hoverGray {
		t.Errorf("Table pager 下一页移出 96ms=%06x，应为回程中间色", got)
	}
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("Table pager 下一页移出 96ms 时应仍在 200ms 过渡中")
	}
	tt.Advance(104 * time.Millisecond)
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("Table pager 下一页移出 200ms 后应停稳")
	}
	if got := pxAt(next.Bounds); got != white {
		t.Errorf("Table pager 下一页移出终态=%06x，want 白", got)
	}
}
