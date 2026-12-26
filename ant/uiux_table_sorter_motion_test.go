package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// TestUIUXTableSorterColorCSSEase：antd 6.7.2 table/style/sorter.js:67-88
// 的 `.ant-table-column-sorter` 为 `transition: color 300ms`
// （motionDurationSlow，未写 timing-function → CSS 默认 ease）；两枚 caret
// idle→hover→active 的颜色变化都走它。本地 table.go 的两枚 CaretUp/Down
// 原用 internal.MotionSlow()（300ms antd EaseAntdInOut），96ms 采样进度
// ~.384 而非 CSS ease 在 t=128/300 的 .719。
func TestUIUXTableSorterColorCSSEase(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				ant.Table([]ant.TableColumn{{Title: "部门", Sortable: true}, {Title: "人数", Sortable: true}, {Title: "备注"}},
					[][]string{{"平台研发", "32", "第一行"}, {"产品设计", "12", "第二行"}})
			})
		})
	}, 760, 260)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	header, ok := tt.Find("部门")
	if !ok {
		t.Fatal("找不到可排序的部门表头")
	}
	x0 := int(header.X + header.W/2)
	x1 := int(header.X + header.W - 4)
	y0, y1 := int(header.Y), int(header.Y+header.H)
	idle := uiuxCaretStatIn(tt.Image(), x0, x1, y0, y1)
	if tt.FrameRequested() {
		t.Fatal("静止 Table 不应请求帧")
	}
	tt.MoveTo(header.Center())
	if !tt.FrameRequested() {
		t.Fatal("Table 可排序表头 hover 应启动 300ms arrow color 过渡")
	}
	tt.Advance(96 * time.Millisecond)
	mid := uiuxCaretStatIn(tt.Image(), x0, x1, y0, y1)
	if !tt.FrameRequested() {
		t.Fatal("Table sorter hover 96ms 时应仍在 300ms 过渡中")
	}
	tt.Advance(204 * time.Millisecond)
	final := uiuxCaretStatIn(tt.Image(), x0, x1, y0, y1)
	if tt.FrameRequested() {
		t.Fatal("Table sorter hover 300ms 后仍请求帧")
	}
	if final.darkestGray < 85 || final.darkestGray > 120 {
		t.Fatalf("Table sorter hover 终态 darkestGray=%d，want 约 103（colorText×.65）", final.darkestGray)
	}
	if mid.darkestGray == idle.darkestGray || mid.darkestGray == final.darkestGray {
		t.Fatalf("Table sorter hover 应走中间灰度：idle=%d mid=%d final=%d", idle.darkestGray, mid.darkestGray, final.darkestGray)
	}
	got := inputMotionProgress(uint8(idle.darkestGray), uint8(mid.darkestGray), uint8(final.darkestGray))
	want := float64(internal.EaseCSS(128.0 / 300.0))
	t.Logf("Table sorter darkestGray: idle=%d mid=%d final=%d progress=%.3f want CSS ease=%.3f",
		idle.darkestGray, mid.darkestGray, final.darkestGray, got, want)
	if inputMotionAbs(got-want) > 0.04 {
		t.Errorf("Table sorter hover 96ms 进度=%.3f，want CSS ease %.3f（旧 EaseAntdInOut 约 .329，实测 .384）", got, want)
	}
	tt.Advance(16 * time.Millisecond)
	if tt.FrameRequested() {
		t.Fatal("Table sorter hover 停稳后不应再请求帧")
	}
}
