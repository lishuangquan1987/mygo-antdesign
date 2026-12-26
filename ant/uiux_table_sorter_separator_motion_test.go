package ant_test

import (
	"testing"
	"time"

	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXTableSortableSeparatorHoverFade：antd 6.7.2 table/style/index.js:
// 95-104 的 th::before 短竖线声明 background-color motionDurationMid（200ms，
// 缺省 CSS 默认 ease）；table/style/sorter.js:17-21 又在可排序表头 hover 时
// 把 ::before.backgroundColor 设为 transparent !important。CSS transition 在
// 过渡期间覆盖 !important，因此线自身应从 colorBorderSecondary 淡到透明。
// 本地原本用静态 DrawOver 永远画 internal.BorderSecondary(t)（#f0f0f0）：
// 只因为 sorter 表头 hover 底色也最终到 #f0f0f0 才看似重合，实际线没有淡。
// 现仅在 sortable cell 用 hover 信号驱动 AnimateColorTo(transparent,200ms)。
func TestUIUXTableSortableSeparatorHoverFade(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(style.Width(style.Fill), style.Padding(24)).Children(func() {
			ui.Column().Style(style.Width(style.Fill)).Children(func() {
				ant.Table([]ant.TableColumn{{Title: "部门", Sortable: true}, {Title: "人数", Sortable: true}, {Title: "备注"}},
					[][]string{{"平台研发", "32", "第一行"}, {"产品设计", "12", "第二行"}})
			})
		})
	}, 760, 260)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	var header ui.AccessInfo
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleColumnHeader && a.Name == "部门" {
			header = a
			break
		}
	}
	if header.Bounds.W == 0 {
		t.Fatal("找不到可排序表头「部门」")
	}
	b := header.Bounds
	y := int(b.Y + b.H/2)
	px := func(x int) uint32 { return uiuxPx(tt.Image(), float32(x), float32(y)) }
	// 分隔线位于表头右缘内侧 1px：在边缘附近寻唯一 #f0f0f0 纯色列。
	sepX := -1
	for x := int(b.X+b.W) - 3; x <= int(b.X+b.W)+1; x++ {
		if px(x) == 0xf0f0f0 {
			sepX = x
			break
		}
	}
	if sepX < 0 {
		t.Fatalf("表头右缘附近找不到 #f0f0f0 分隔线：%+v", b)
	}
	bgX := sepX - 1
	const lineRest, headerRest, hoverFinal = uint32(0xf0f0f0), uint32(0xfafafa), uint32(0xf0f0f0)
	if got := px(sepX); got != lineRest {
		t.Fatalf("分隔线初态=%06x，want colorBorderSecondary f0f0f0", got)
	}
	if got := px(bgX); got != headerRest {
		t.Fatalf("表头初态底=%06x，want fafafa", got)
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("Table 静止时不应请求帧")
	}

	tt.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.Frame()
	if !tt.FrameRequested() || !tt.Animating() {
		t.Fatal("可排序表头 hover 应启动过渡并请求帧")
	}
	firstLine, firstBg := px(sepX), px(bgX)
	// 旧实现线始终 f0f0f0；修复后首帧线已离开初态（探针 f2，邻居底 f9），
	// 证明是线自身在淡出而非仅父背景 300ms 逼近到同色。
	if firstLine == lineRest {
		t.Errorf("hover 首帧分隔线仍为静态 %06x，未启动 sorter hover 淡出", lineRest)
	}
	if firstLine == firstBg {
		t.Errorf("hover 首帧分隔线已完全透明/消失，应处于 200ms 淡出中间而仍有色差：line=%06x bg=%06x", firstLine, firstBg)
	}
	lineSamples := []uint32{firstLine}
	for i := 0; i < 30 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		lineSamples = append(lineSamples, px(sepX))
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("可排序表头 hover 过渡超过预期仍未停稳")
	}
	if got := px(sepX); got != hoverFinal {
		t.Errorf("hover 停稳后分隔线=%06x，want 与 hover 底同色 %06x（线已透明）", got, hoverFinal)
	}
	if got := px(bgX); got != hoverFinal {
		t.Errorf("hover 停稳后表头底=%06x，want f0f0f0", got)
	}
	if !containsOtherThan(lineSamples, lineRest, hoverFinal) {
		t.Errorf("hover 过程中分隔线应经过中间色：samples=%06x", lineSamples)
	}

	// 指针移出：线从透明淡回 #f0f0f0，同时父背景从 #f0f0f0 回 #fafafa。
	// 移出首帧旧静态线仍会是 f0（此时底已变 f1），修复后透明线首帧跟底 f1。
	tt.MoveTo(ui.Point{X: 4, Y: 4})
	tt.Frame()
	if !tt.FrameRequested() || !tt.Animating() {
		t.Fatal("表头 hover 移出应启动回程过渡")
	}
	leaveLine, leaveBg := px(sepX), px(bgX)
	if leaveLine != leaveBg {
		t.Errorf("移出首帧分隔线应仍透明而跟底同色：line=%06x bg=%06x（旧静态线不会如此）", leaveLine, leaveBg)
	}
	for i := 0; i < 30 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("可排序表头移出过渡超过预期仍未停稳")
	}
	if got := px(sepX); got != lineRest {
		t.Errorf("移出停稳后分隔线=%06x，want 回到 %06x", got, lineRest)
	}
	if got := px(bgX); got != headerRest {
		t.Errorf("移出停稳后表头底=%06x，want 回到 %06x", got, headerRest)
	}
}
