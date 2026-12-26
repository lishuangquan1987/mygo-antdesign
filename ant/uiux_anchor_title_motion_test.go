package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func anchorTitleHasMid(seq []int, a, b int) bool {
	for _, v := range seq {
		if v != a && v != b {
			return true
		}
	}
	return false
}

// TestUIUXAnchorTitleColorTransitions：antd 6.7.2
// anchor/style/index.js:29-42 的 .ant-anchor-link-title 声明
// `transition: all ${motionDurationSlow}`（300ms，未写 timing-function → CSS
// 默认 ease），激活项的 title 从 colorText 转 colorPrimary。本库 Anchor 条目
// 在 ui.Dynamic 中随 active 重建；改用条目循环持久作用域的 AnimatedColor 驱动
// 子 Text，重建前后仍延续同一条补间。点击切换后旧/新两项应同时渐变色。
func TestUIUXAnchorTitleColorTransitions(t *testing.T) {
	active := ui.NewSignal("a1")
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(16)).Children(func() {
			ant.Anchor(active, []ant.AnchorItem{
				{ID: "a1", Label: "概览"},
				{ID: "a2", Label: "明细"},
				{ID: "a3", Label: "设置"},
			})
		})
	}, 500, 240)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	overview, ok1 := tt.Find("概览")
	settings, ok2 := tt.Find("设置")
	if !ok1 || !ok2 {
		t.Fatal("找不到 Anchor 文案")
	}
	minOf := func(r ui.Rect) int { return uploadMinRGBSum(tt.Image(), r) }
	beforeActive, beforeInactive := minOf(overview), minOf(settings)
	if beforeActive < 385 || beforeActive > 410 {
		t.Fatalf("Anchor 激活项初始 minSum=%d，want colorPrimary 附近 385–410", beforeActive)
	}
	if beforeInactive < 85 || beforeInactive > 105 {
		t.Fatalf("Anchor 未激活项初始 minSum=%d，want colorText 附近 85–105", beforeInactive)
	}
	if tt.FrameRequested() {
		t.Fatal("静止 Anchor 不应请求帧")
	}
	if err := tt.Click("设置"); err != nil {
		t.Fatalf("点击 Anchor 设置失败：%v", err)
	}
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Anchor 切换 active 应启动 300ms 标题色过渡")
	}
	overviewDown := []int{minOf(overview)}
	settingsUp := []int{minOf(settings)}
	for i := 0; i < 24 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		overviewDown = append(overviewDown, minOf(overview))
		settingsUp = append(settingsUp, minOf(settings))
	}
	if tt.FrameRequested() {
		t.Fatal("Anchor 标题色过渡超过预期帧仍未停稳")
	}
	if got := overviewDown[len(overviewDown)-1]; got != beforeInactive {
		t.Errorf("Anchor 旧激活项终态 minSum=%d，want 未激活首值 %d", got, beforeInactive)
	}
	if got := settingsUp[len(settingsUp)-1]; got != beforeActive {
		t.Errorf("Anchor 新激活项终态 minSum=%d，want 激活首值 %d", got, beforeActive)
	}
	if !anchorTitleHasMid(overviewDown, beforeActive, beforeInactive) {
		t.Fatalf("Anchor 旧激活项应经过中间色：%v", overviewDown)
	}
	if !anchorTitleHasMid(settingsUp, beforeInactive, beforeActive) {
		t.Fatalf("Anchor 新激活项应经过中间色：%v", settingsUp)
	}
	// 再切回「概览」：反向也应该平滑（同一 AnimatedColor 目标切回）。
	if err := tt.Click("概览"); err != nil {
		t.Fatalf("点击 Anchor 概览失败：%v", err)
	}
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Anchor 切回上一项应启动标题色回程过渡")
	}
	overviewUp := []int{minOf(overview)}
	settingsDown := []int{minOf(settings)}
	for i := 0; i < 24 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		overviewUp = append(overviewUp, minOf(overview))
		settingsDown = append(settingsDown, minOf(settings))
	}
	if tt.FrameRequested() {
		t.Fatal("Anchor 标题色回程超过预期帧仍未停稳")
	}
	if got := overviewUp[len(overviewUp)-1]; got != beforeActive {
		t.Errorf("Anchor 回程概览终态 minSum=%d，want 初始激活 %d", got, beforeActive)
	}
	if got := settingsDown[len(settingsDown)-1]; got != beforeInactive {
		t.Errorf("Anchor 回程设置终态 minSum=%d，want 初始未激活 %d", got, beforeInactive)
	}
	if !anchorTitleHasMid(overviewUp, beforeInactive, beforeActive) {
		t.Fatalf("Anchor 回程概览应经过中间色：%v", overviewUp)
	}
	if !anchorTitleHasMid(settingsDown, beforeActive, beforeInactive) {
		t.Fatalf("Anchor 回程设置应经过中间色：%v", settingsDown)
	}
	if tt.FrameRequested() {
		t.Fatal("Anchor 回程停稳后不应继续请求帧")
	}
}
