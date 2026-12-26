package ant_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXTransferActionHoverColorTransition：antd 6.7.2
// transfer/style/index.js:267-277 的 actions 直接使用 antd Button（small
// primary）；button/style/index.js:34 对 color/background-color/border-color/
// opacity 声明 `motionDurationMid motionEaseInOut`（200ms）。本库 Transfer
// 自绘的中间左右移动 ButtonBase（24×24）具备相同 active/inactive hover、
// pressed 色目标，却无 ui.Animate：从 Accent #1677ff hover 到 primaryHover
// #4096ff 是硬切。本轮按 antd Button 的 200ms EaseAntdInOut 补 Colors，
// 覆盖 hover 与回程；操作列/两方向共用同一个 arrow 构造。
func TestUIUXTransferActionHoverColorTransition(t *testing.T) {
	right := ui.NewSignalFunc([]string(nil), slices.Equal)
	items := []ant.TransferItem{
		{Key: "a", Label: "候选 A"},
		{Key: "b", Label: "候选 B"},
		{Key: "c", Label: "候选 C"},
	}
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Transfer(right, items)
	}, 560, 340)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	dl := ant.DefaultLocale()
	// 勾选一条使「移到右侧」从禁用灰底变为 active 主色实底（Then active
	// When 的 hover 分支 target HoverColor(Accent)）。
	if err := tt.Click("候选 A"); err != nil {
		t.Fatalf("勾选候选 A 失败：%v", err)
	}
	// 先把指针移到外面并等选中行 300ms 的颜色过渡完全结束，避免把行 hover
	// 的回程误认成按钮的过渡（旧探针中曾出现 frame/anim 的残余干扰）。
	tt.MoveTo(ui.Point{X: 4, Y: 330})
	tt.Advance(600 * time.Millisecond)
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("选中行 settle 后应停帧")
	}
	btn, ok := tt.AccessByRole(ui.RoleButton, dl.TransferMoveRight)
	if !ok {
		t.Fatal("找不到 Transfer 的移到右侧按钮")
	}
	b := btn.Bounds
	if b.W != 24 || b.H != 24 {
		t.Fatalf("Transfer 移动按钮 bounds=%+v，want 24×24（small）", b)
	}
	x, y := int(b.X)+4, int(b.Y+b.H/2)
	px := func() uint32 { return uiuxPx(tt.Image(), float32(x), float32(y)) }
	const accent, hover = 0x1677ff, 0x4096ff
	if got := px(); got != accent {
		t.Fatalf("active 移动按钮初始底=%06x，want colorPrimary %06x", got, accent)
	}
	tt.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("active 移动按钮 hover 应启动 antd Button 的 200ms Colors 过渡")
	}
	if got := px(); got == hover {
		t.Errorf("移动按钮 hover 首帧即 %06x，应尚在 primary→primaryHover 之间", got)
	}
	tt.Advance(96 * time.Millisecond)
	mid := px()
	if mid == accent || mid == hover {
		t.Errorf("移动按钮 hover 96ms=%06x，应为 Accent→primaryHover 的中间色", mid)
	}
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("移动按钮 hover 96ms 时应仍在 200ms 过渡中")
	}
	tt.Advance(104 * time.Millisecond)
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("移动按钮 hover 200ms 后应停稳")
	}
	if got := px(); got != hover {
		t.Errorf("移动按钮 hover 终态=%06x，want colorPrimaryHover %06x", got, hover)
	}
	// 移出到空白：同一个按钮颜色 200ms 回到 Accent 并停帧。
	tt.MoveTo(ui.Point{X: 4, Y: 330})
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("移动按钮 hover 移出应启动 200ms 回程过渡")
	}
	tt.Advance(96 * time.Millisecond)
	back := px()
	if back == accent || back == hover {
		t.Errorf("移动按钮移出 96ms=%06x，应为 primaryHover→primary 的中间色", back)
	}
	tt.Advance(104 * time.Millisecond)
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("移动按钮移出 200ms 后应停稳")
	}
	if got := px(); got != accent {
		t.Errorf("移动按钮移出终态=%06x，want colorPrimary %06x", got, accent)
	}
}
