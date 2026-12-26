package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXTabsVerticalHoverColorCSSEase：antd 6.7.2 tabs/style/index.js:544-546
// 的 `.ant-tabs-tab-btn { transition: all 300ms }`（motionDurationSlow，缺省
// CSS 默认 ease）是横向/竖向共用基础规则；左侧/右侧布局只额外覆盖 padding
// 等几何。本地 tabsVertical 是独立实现，只给右侧 2px 指示条挂了 300ms
// Animate，页签本体的文字/底色 Colors 之前硬切。本轮按同一基础规则补
// tabsLineColorMotion 300ms EaseCSS Colors，验证 hover 的文字与底色两条
// 路径及移出回程；不改变几何/选中切换/aria/键盘。
func TestUIUXTabsVerticalHoverColorCSSEase(t *testing.T) {
	tab := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.Tabs(tab, []ant.TabItem{ant.Tab("概览"), ant.Tab("明细")}, ant.TabsVertical())
		})
	}, 420, 180)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	b, ok := tt.AccessByRole(ui.RoleTab, "明细")
	if !ok {
		t.Fatal("未找到竖向页签 明细")
	}
	// 页签横向填满 371px，右侧 2px 指示条只对当前页着色；未选中的明细右侧
	// 内 8px 是纯 hover 底色采样点（避开居中文字）。
	x, y := int(b.Bounds.X+b.Bounds.W)-8, int(b.Bounds.Y+b.Bounds.H/2)
	bg := func() uint32 { return uiuxPx(tt.Image(), float32(x), float32(y)) }
	textSum := func() int { return int(uploadMinRGBSum(tt.Image(), b.Bounds)) }
	const white, hoverGray = 0xffffff, 0xf5f5f5
	if got := bg(); got != white {
		t.Fatalf("竖向未选中页签初始底=%06x，want 白", got)
	}
	baseText := textSum()
	if baseText < 80 || baseText > 115 {
		t.Fatalf("竖向未选中页签初始最深文字 RGB 和=%d，want 正文色约 93", baseText)
	}
	tt.MoveTo(ui.Point{X: b.Bounds.X + b.Bounds.W/2, Y: b.Bounds.Y + b.Bounds.H/2})
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("竖向页签 hover 应启动共享 tab-btn 的 300ms CSS ease Colors 过渡")
	}
	firstBG, firstText := bg(), textSum()
	if firstBG == hoverGray {
		t.Errorf("竖向页签 hover 首帧底=%06x，不应已到终态（应在 300ms 过渡起点）", firstBG)
	}
	if firstText == baseText || firstText == 468 {
		t.Errorf("竖向页签 hover 首帧文字 RGB 和=%d，应为正文→HoverColor 中间色", firstText)
	}
	tt.Advance(96 * time.Millisecond)
	midBG, midText := bg(), textSum()
	if midBG == white || midBG == hoverGray {
		t.Errorf("竖向页签 hover 96ms 底=%06x，应为中间色", midBG)
	}
	if midText <= firstText || midText >= 468 {
		t.Errorf("竖向页签 hover 96ms 文字 RGB 和=%d（首帧 %d），应继续向 HoverColor 过渡", midText, firstText)
	}
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("竖向页签 hover 96ms 时应仍在 300ms 过渡中")
	}
	tt.Advance(104 * time.Millisecond)
	// 到约 200ms（普通行/Tab 的 200ms 窗口）仍须在动画中，不能误用 200ms。
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("竖向页签 hover 约 200ms 时应仍在 300ms 过渡中（不是 200ms 色变）")
	}
	tt.Advance(104 * time.Millisecond)
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("竖向页签 hover 300ms 后应停稳")
	}
	if got := bg(); got != hoverGray {
		t.Errorf("竖向页签 hover 终态底=%06x，want 悬停浅底 #f5f5f5", got)
	}
	if got := textSum(); got < 450 || got > 485 {
		t.Errorf("竖向页签 hover 终态文字 RGB 和=%d，want colorPrimaryHover 约 468", got)
	}

	// 移出：300ms 回程到白底/正文色并停帧。
	tt.MoveTo(ui.Point{X: 4, Y: 170})
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("竖向页签 hover 移出应启动 300ms 回程过渡")
	}
	tt.Advance(96 * time.Millisecond)
	if got := bg(); got == white || got == hoverGray {
		t.Errorf("竖向页签移出 96ms 底=%06x，应为回程中间色", got)
	}
	tt.Advance(104 * time.Millisecond)
	tt.Advance(104 * time.Millisecond)
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("竖向页签移出 300ms 后应停稳")
	}
	if got := bg(); got != white {
		t.Errorf("竖向页签移出终态底=%06x，want 白", got)
	}
	if got := textSum(); got < 80 || got > 115 {
		t.Errorf("竖向页签移出终态文字 RGB 和=%d，want 正文色约 93", got)
	}
}
