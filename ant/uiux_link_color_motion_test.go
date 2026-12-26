package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXLinkHoverColorTransitionCSSEase：antd 6.7.2
// typography/style/mixins.js:40-66 的 getLinkStyles 将 operationUnit(token)
// 应用到 Typography.Link；operationUnit（typography/style/index.js:145-165）
// 声明 transition: all motionDurationSlow（300ms，缺省 CSS 默认 ease），
// 覆盖 link 的 hover colorLinkHover / active colorLinkActive。本库 ant.Link
// （Typography.Link）此前有 Hover/Pressed 色目标但无 ui.Animate，颜色硬切；
// 现复用 typographyActionMotion 300ms EaseCSS Colors。验证 hover 入/出及
// 中间色、旧 200ms 窗口仍动画、300ms 停帧；不改文字/禁用/URL/API。
func TestUIUXLinkHoverColorTransitionCSSEase(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.Link("示例链接", "https://example.com")
		})
	}, 420, 120)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	link, ok := tt.AccessByRole(ui.RoleLink, "示例链接")
	if !ok {
		t.Fatal("找不到 Link「示例链接」")
	}
	if link.Bounds.W <= 0 || link.Bounds.H <= 0 {
		t.Fatalf("Link bounds 无效：%+v", link.Bounds)
	}
	minSum := func() int { return int(uploadMinRGBSum(tt.Image(), link.Bounds)) }
	const baseApprox, hoverApprox = 396, 537
	base := minSum()
	if base < 385 || base > 410 {
		t.Fatalf("Link 初始最深文字 RGB 和=%d，want colorLink 约 %d", base, baseApprox)
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("Link 静止时不应请求帧")
	}
	tt.MoveTo(ui.Point{X: link.Bounds.X + link.Bounds.W/2, Y: link.Bounds.Y + link.Bounds.H/2})
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("Link hover 应启动 operationUnit 的 300ms Colors 过渡")
	}
	first := minSum()
	if first <= base || first >= hoverApprox {
		t.Errorf("Link hover 首帧 RGB 和=%d，应为 colorLink→colorLinkHover 的中间色", first)
	}
	tt.Advance(96 * time.Millisecond)
	mid := minSum()
	if mid <= first || mid >= hoverApprox {
		t.Errorf("Link hover 96ms RGB 和=%d（首帧 %d），应继续向 colorLinkHover 过渡", mid, first)
	}
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("Link hover 96ms 时应仍在 300ms 过渡中")
	}
	tt.Advance(104 * time.Millisecond)
	// 约 200ms 仍 Animating，排除误用 200ms 的 motionDurationMid。
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("Link hover 约 200ms 时应仍在 300ms 过渡中（不是 200ms 色变）")
	}
	tt.Advance(104 * time.Millisecond)
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("Link hover 300ms 后应停稳")
	}
	final := minSum()
	if final < 525 || final > 550 {
		t.Errorf("Link hover 终态 RGB 和=%d，want colorLinkHover 约 %d", final, hoverApprox)
	}

	// 移出：300ms 回程到 colorLink 并停帧。
	tt.MoveTo(ui.Point{X: 2, Y: 110})
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("Link hover 移出应启动 300ms 回程过渡")
	}
	tt.Advance(96 * time.Millisecond)
	if got := minSum(); got <= base || got >= final {
		t.Errorf("Link 移出 96ms RGB 和=%d，应为 colorLinkHover→colorLink 的中间色", got)
	}
	tt.Advance(104 * time.Millisecond)
	tt.Advance(104 * time.Millisecond)
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("Link 移出 300ms 后应停稳")
	}
	if got := minSum(); got < 385 || got > 410 {
		t.Errorf("Link 移出终态 RGB 和=%d，want colorLink 约 %d", got, baseApprox)
	}
}
