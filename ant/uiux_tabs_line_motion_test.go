package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// TestUIUXTabsLineItemHoverCSSEase：antd 6.7.2 tabs/style/index.js:544-546
// 的线型 `.ant-tabs-tab-btn` 声明 `transition: all 300ms`（motionDurationSlow，
// 未写 timing-function → CSS 默认 ease）；本地 tabsLineTab 原用
// internal.MotionSlow()（300ms EaseAntdInOut）。卡片 tabs 则由 line799 明确
// motionEaseInOut，仍保留 MotionSlow；竖向 tab 是另一实现，不受本改动影响。
func TestUIUXTabsLineItemHoverCSSEase(t *testing.T) {
	tab := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.Tabs(tab, []ant.TabItem{ant.Tab("概览"), ant.Tab("明细"), ant.Tab("设置")})
		})
	}, 560, 120)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	r, ok := tt.Find("明细")
	if !ok {
		t.Fatal("找不到未选中的线型页签「明细」")
	}
	before := uiuxCopy(tt.Image())
	pt := stepsDarkestPixel(before, r)
	c0 := before.RGBAAt(int(pt.X), int(pt.Y))
	if tt.FrameRequested() {
		t.Fatal("静止 Tabs 不应请求帧")
	}
	if err := tt.Hover("明细"); err != nil {
		t.Fatalf("悬停页签「明细」失败：%v", err)
	}
	if !tt.FrameRequested() {
		t.Fatal("Tabs 线型 hover 应启动 300ms 颜色过渡")
	}
	tt.Advance(96 * time.Millisecond)
	m := tt.Image().RGBAAt(int(pt.X), int(pt.Y))
	if !tt.FrameRequested() {
		t.Fatal("Tabs 线型 hover 96ms 时应仍在 300ms 过渡中")
	}
	tt.Advance(204 * time.Millisecond)
	f := tt.Image().RGBAAt(int(pt.X), int(pt.Y))
	if tt.FrameRequested() {
		t.Fatal("Tabs 线型 hover 300ms 后仍请求帧")
	}
	got := inputMotionProgress(c0.B, m.B, f.B)
	want := float64(internal.EaseCSS(128.0 / 300.0))
	t.Logf("Tabs line darkest pixel (%d,%d) B: before=%d mid=%d final=%d progress=%.3f want CSS ease=%.3f",
		int(pt.X), int(pt.Y), c0.B, m.B, f.B, got, want)
	if f.B <= f.R || f.B <= c0.B {
		t.Fatalf("Tabs 线型 hover 终态应为 accent 色相：before=%v final=%v", c0, f)
	}
	if m.B == c0.B || m.B == f.B {
		t.Fatalf("Tabs 线型 hover 应走中间色：before=%v mid=%v final=%v", c0, m, f)
	}
	if inputMotionAbs(got-want) > 0.04 {
		t.Errorf("Tabs 线型 hover 96ms 进度=%.3f，want CSS ease %.3f（旧 EaseAntdInOut 约 .329）", got, want)
	}
	tt.Advance(16 * time.Millisecond)
	if tt.FrameRequested() {
		t.Fatal("Tabs 线型 hover 停稳后不应再请求帧")
	}
}
