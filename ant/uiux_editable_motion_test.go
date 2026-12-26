package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXEditableTextHoverColorTransition：antd 6.7.2
// typography/style/index.js:51-63 把 `.ant-typography-edit` 归入
// operationUnit(token)；operationUnit（es/style/index.js:145-169）声明
// transition: all motionDurationSlow（300ms，未写 timing-function → CSS
// 默认 ease）。本库 EditableText 展示态的整行 ButtonBase 是便于单击/键盘
// 进入编辑的既有适配（铅笔不再单独占命中区），其 hover FillTertiary
// 原先无 ui.Animate、立即硬切；现复用 typographyActionMotion
// （typography.go:297，300ms EaseCSS）给既有背景色补 Colors 过渡。
// 不改点击/编辑、焦点环、文字/图标色或 API。
func TestUIUXEditableTextHoverColorTransition(t *testing.T) {
	value := ui.NewSignal("旧名字")
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(420)).Children(func() {
			ant.EditableText(value)
		})
	}, 420, 180)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleButton, "旧名字")
	if !ok {
		t.Fatal("找不到 EditableText 展示态按钮")
	}
	b := info.Bounds
	if b.W <= 0 || b.H <= 0 {
		t.Fatalf("EditableText 展示态 bounds 无效：%+v", b)
	}
	// 横向中点远离左对齐的文字和其后的铅笔；纵向在顶部内 2px，是纯按钮底色。
	x, y := int(b.X+b.W/2), int(b.Y)+2
	px := func() uint32 { return uiuxPx(tt.Image(), float32(x), float32(y)) }
	white, hover := uint32(0xffffff), uint32(0xf5f5f5)
	if got := px(); got != white {
		t.Fatalf("EditableText 初始底色=%06x，want %06x", got, white)
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("EditableText 静止时不应请求帧")
	}
	tt.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("EditableText hover 应启动 operationUnit 的 300ms Colors 过渡")
	}
	tt.Advance(96 * time.Millisecond)
	mid := px()
	if mid == hover || mid == white {
		t.Errorf("EditableText hover 96ms 底色=%06x，应为白→FillTertiary 的中间色", mid)
	}
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("EditableText hover 96ms 时应仍在 300ms 过渡中")
	}
	tt.Advance(104 * time.Millisecond)
	// 约 200ms 仍 Animating，排除误用 200ms 的 motionDurationMid。
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("EditableText hover 约 200ms 时应仍在 300ms 过渡中（不是 200ms 色变）")
	}
	tt.Advance(104 * time.Millisecond)
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("EditableText hover 300ms 后应停稳")
	}
	if got := px(); got != hover {
		t.Errorf("EditableText hover 终态底色=%06x，want FillTertiary %06x", got, hover)
	}

	tt.MoveTo(ui.Point{X: 2, Y: 170})
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("EditableText hover 移出应启动 300ms 回程过渡")
	}
	tt.Advance(96 * time.Millisecond)
	back := px()
	if back == hover || back == white {
		t.Errorf("EditableText 移出 96ms 底色=%06x，应为 FillTertiary→白的中间色", back)
	}
	tt.Advance(104 * time.Millisecond)
	tt.Advance(104 * time.Millisecond)
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("EditableText 移出 300ms 后应停稳")
	}
	if got := px(); got != white {
		t.Errorf("EditableText 移出终态底色=%06x，want 白", got)
	}
}
