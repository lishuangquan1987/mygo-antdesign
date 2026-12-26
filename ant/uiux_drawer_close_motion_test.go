package ant_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXDrawerCloseHoverColorTransitions：antd 6.7.2
// drawer/style/index.js:145-183 的 .ant-drawer-close 声明 `transition: all
// 200ms`（motionDurationMid，未写 timing-function → CSS 默认 ease）：color
// colorIcon→colorIconHover，hover 背景 colorBgTextHover（白底合成 #f0f0f0），
// active 背景 colorBgTextActive（#d9d9d9，active 只改背景）。本库 Drawer 关闭
// 按钮此前只有 Hover Background 的硬切、图标固定 TextTertiary；本轮改为按钮
// TextColor 由子 Icon 继承，并补 Hover / Pressed 与 200ms EaseCSS Colors。
func TestUIUXDrawerCloseHoverColorTransitions(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Drawer(open, "关闭按钮动效", func() { ant.Paragraph("抽屉内容") })
	}, 720, 400)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	open.Set(true)
	tt.Frame()
	for i := 0; i < 100 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
	if tt.FrameRequested() {
		t.Fatal("Drawer 入场超过预期帧仍未停稳")
	}
	btn, ok := tt.AccessByRole(ui.RoleButton, ant.DefaultLocale().Close)
	if !ok {
		t.Fatal("找不到 Drawer 关闭按钮")
	}
	b := btn.Bounds
	cx, cy := b.X+b.W/2, b.Y+b.H/2
	// 按钮左侧中点（避开居中 16px Close 图标）取背景；整个按钮矩形的最深
	// RGB 和则随 Close 图标颜色变化。
	bg := func() uint32 { return uiuxPx(tt.Image(), b.X+3, cy) }
	minSum := func() int { return uploadMinRGBSum(tt.Image(), b) }
	beforeMin, beforeBg := minSum(), bg()
	if beforeBg != 0xffffff {
		t.Fatalf("Drawer 关闭按钮初始背景=%06x，want ffffff", beforeBg)
	}
	if beforeMin < 395 || beforeMin > 440 {
		t.Fatalf("Drawer 关闭按钮初始最深色 minSum=%d，want TextTertiary 附近 395–440", beforeMin)
	}
	center := ui.Point{X: cx, Y: cy}
	tt.MoveTo(center)
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Drawer 关闭按钮 hover 应启动 200ms 颜色过渡")
	}
	hoverMin := []int{minSum()}
	hoverBg := []uint32{bg()}
	for i := 0; i < 24 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		hoverMin = append(hoverMin, minSum())
		hoverBg = append(hoverBg, bg())
	}
	if tt.FrameRequested() {
		t.Fatal("Drawer 关闭按钮 hover 过渡超过预期帧仍未停稳")
	}
	hoveredMin := hoverMin[len(hoverMin)-1]
	if hoveredMin < 75 || hoveredMin > 120 {
		t.Fatalf("Drawer 关闭按钮 hover 最深色 minSum=%d，want Text / colorIconHover 附近 75–120", hoveredMin)
	}
	if hoveredMin == beforeMin {
		t.Fatal("Drawer 关闭按钮 hover 图标颜色未改变")
	}
	if got := hoverBg[len(hoverBg)-1]; got != 0xf0f0f0 {
		t.Errorf("Drawer 关闭按钮 hover 背景=%06x，want f0f0f0", got)
	}
	foundMin, foundBg := false, false
	for _, v := range hoverMin {
		if v != beforeMin && v != hoveredMin {
			foundMin = true
		}
	}
	for _, v := range hoverBg {
		if v != 0xffffff && v != 0xf0f0f0 {
			foundBg = true
		}
	}
	if !foundMin || !foundBg {
		t.Fatalf("Drawer 关闭按钮 hover 应经过中间图标/背景色：min=%v bg=%06x", hoverMin, hoverBg)
	}
	// antd drawer/style/index.js:179-181 的 :active 背景 colorBgTextActive
	// （本地 internal.Fill(t)），仍走同一条 200ms Colors；取消按下（指针仍在
	// 按钮上 → 回 hover）也要补间。
	tt.Press(center, 0)
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Drawer 关闭按钮按下应启动 colorBgTextActive 背景过渡")
	}
	pressBg := []uint32{bg()}
	for i := 0; i < 24 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		pressBg = append(pressBg, bg())
	}
	if tt.FrameRequested() {
		t.Fatal("Drawer 关闭按钮按下逗留过渡超过预期帧仍未停稳")
	}
	if got := pressBg[len(pressBg)-1]; got != 0xd9d9d9 {
		t.Errorf("Drawer 关闭按钮按下背景=%06x，want colorBgTextActive / Fill ≈ d9d9d9", got)
	}
	foundBg = false
	for _, v := range pressBg {
		if v != 0xf0f0f0 && v != 0xd9d9d9 {
			foundBg = true
		}
	}
	if !foundBg {
		t.Fatalf("Drawer 关闭按钮按下应经过中间背景色：%06x", pressBg)
	}
	tt.CancelPress()
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Drawer 关闭按钮取消按下应启动回到 hover 颜色的过渡")
	}
	releaseBg := []uint32{bg()}
	for i := 0; i < 24 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		releaseBg = append(releaseBg, bg())
	}
	if tt.FrameRequested() {
		t.Fatal("Drawer 关闭按钮取消按下过渡超过预期帧仍未停稳")
	}
	if got := releaseBg[len(releaseBg)-1]; got != 0xf0f0f0 {
		t.Errorf("Drawer 关闭按钮取消按下后背景=%06x，want 回 hover f0f0f0", got)
	}
	foundBg = false
	for _, v := range releaseBg {
		if v != 0xd9d9d9 && v != 0xf0f0f0 {
			foundBg = true
		}
	}
	if !foundBg {
		t.Fatalf("Drawer 关闭按钮取消按下应经过中间背景色：%06x", releaseBg)
	}
	if !tt.HasText("抽屉内容") {
		t.Fatal("Drawer 关闭按钮取消按下不应关闭抽屉")
	}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Drawer 关闭按钮移出应启动颜色回程过渡")
	}
	leaveMin := []int{minSum()}
	leaveBg := []uint32{bg()}
	for i := 0; i < 24 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		leaveMin = append(leaveMin, minSum())
		leaveBg = append(leaveBg, bg())
	}
	if tt.FrameRequested() {
		t.Fatal("Drawer 关闭按钮移出过渡超过预期帧仍未停稳")
	}
	if got := leaveMin[len(leaveMin)-1]; got != beforeMin {
		t.Errorf("Drawer 关闭按钮移出最深色 minSum=%d，want 初始 %d", got, beforeMin)
	}
	if got := leaveBg[len(leaveBg)-1]; got != beforeBg {
		t.Errorf("Drawer 关闭按钮移出背景=%06x，want 初始 %06x", got, beforeBg)
	}
	foundMin, foundBg = false, false
	for _, v := range leaveMin {
		if v != beforeMin && v != hoveredMin {
			foundMin = true
		}
	}
	for _, v := range leaveBg {
		if v != beforeBg && v != 0xf0f0f0 {
			foundBg = true
		}
	}
	if !foundMin || !foundBg {
		t.Fatalf("Drawer 关闭按钮移出应经过中间图标/背景色：min=%v bg=%06x", leaveMin, leaveBg)
	}
}
