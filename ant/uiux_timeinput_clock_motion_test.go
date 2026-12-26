package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXTimeInputClockHoverColorTransition：antd 6.7.2
// date-picker/style/index.js:156-164 的 `.ant-picker-suffix` 声明
// transition: opacity/color motionDurationMid（200ms，缺省 CSS 默认 ease）。
// 本库 TimeInput 的时钟后缀是显式可点 ButtonBase（带 hover 背景
// FillSecondary 的本地可发现性适配），原先无 ui.Animate、hover 立即硬切。
// 本轮复用 pickerCellColorMotion（200ms EaseCSS）为该按钮 Colors 过渡，
// 验证 hover/移出的背景中间色与终点；不改按钮/面板交互或 aria。
func TestUIUXTimeInputClockHoverColorTransition(t *testing.T) {
	now := time.Date(2026, 12, 26, 14, 30, 0, 0, time.UTC)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(420)).Children(func() {
			ant.TimeInput(ui.NewSignal(now), ant.AriaLabel("开始时间"))
		})
	}, 420, 180)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	clock, ok := tt.AccessByRole(ui.RoleButton, "开始时间")
	if !ok {
		t.Fatal("找不到 TimeInput 时钟后缀按钮")
	}
	b := clock.Bounds
	if b.W != 28 || b.H != 28 {
		t.Fatalf("时钟按钮 bounds=%+v，want 28×28（命中区）", b)
	}
	// 顶内 2px 的中点位于图标（居中 16px）之外，是纯按钮背景采样。
	x, y := int(b.X+b.W/2), int(b.Y)+2
	px := func() uint32 { return uiuxPx(tt.Image(), float32(x), float32(y)) }
	const white, hoverGray = 0xffffff, 0xf0f0f0
	if got := px(); got != white {
		t.Fatalf("时钟按钮初始背景=%06x，want 白", got)
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("TimeInput 静止时不应请求帧")
	}
	tt.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("时钟按钮 hover 应启动 200ms CSS ease 背景过渡")
	}
	first := px()
	if first == white || first == hoverGray {
		t.Errorf("时钟按钮 hover 首帧=%06x，应为白→#f0f0f0 中间色", first)
	}
	tt.Advance(96 * time.Millisecond)
	mid := px()
	if mid == white || mid == hoverGray {
		t.Errorf("时钟按钮 hover 96ms=%06x，应为中间色", mid)
	}
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("时钟按钮 hover 96ms 时应仍在 200ms 过渡中")
	}
	tt.Advance(104 * time.Millisecond)
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("时钟按钮 hover 200ms 后应停稳")
	}
	if got := px(); got != hoverGray {
		t.Errorf("时钟按钮 hover 终态=%06x，want FillSecondary #f0f0f0", got)
	}
	// 移出：同一个按钮 200ms 回程到白并停帧。
	tt.MoveTo(ui.Point{X: 2, Y: 170})
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("时钟按钮 hover 移出应启动 200ms 回程过渡")
	}
	tt.Advance(96 * time.Millisecond)
	if got := px(); got == white || got == hoverGray {
		t.Errorf("时钟按钮移出 96ms=%06x，应为回程中间色", got)
	}
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("时钟按钮移出 96ms 时应仍在 200ms 过渡中")
	}
	tt.Advance(104 * time.Millisecond)
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("时钟按钮移出 200ms 后应停稳")
	}
	if got := px(); got != white {
		t.Errorf("时钟按钮移出终态=%06x，want 白", got)
	}
}
