package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXTypographyCopyHoverColorTransition：antd 6.7.2
// style/index.js:145-165 的 operationUnit 被 typography/style/index.js:51-76
// 的复制/展开/折叠/编辑操作按钮共用，声明 `transition: all 300ms`
// （motionDurationSlow，未写 timing-function → CSS 默认 ease）。本库已实现的
// 操作单元是复制按钮，Hover 色 colorLink→colorLinkHover 此前硬切。给 Copy /
// Check 按钮的 ButtonBase 挂 300ms EaseCSS Colors，测去程与移出回程。
func TestUIUXTypographyCopyHoverColorTransition(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Row().Style(s.Padding(20)).Children(func() {
			ant.Paragraph("订单号 202411260001", ant.TextCopyable())
		})
	}, 480, 120)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("静止 Typography 复制按钮不应请求帧")
	}
	btn, ok := tt.AccessByRole(ui.RoleButton, ant.DefaultLocale().Copy)
	if !ok {
		t.Fatal("找不到复制按钮")
	}
	minSum := func() int { return uploadMinRGBSum(tt.Image(), btn.Bounds) }
	before := minSum()
	if before < 395 || before > 410 {
		t.Fatalf("复制按钮初始 minSum=%d，want colorLink（#1677ff）附近 395–410", before)
	}
	center := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}
	tt.MoveTo(center)
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("复制按钮 hover 应启动 300ms 颜色过渡")
	}
	hover := []int{minSum()}
	for i := 0; i < 24 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		hover = append(hover, minSum())
	}
	if tt.FrameRequested() {
		t.Fatal("复制按钮 hover 过渡超过预期帧仍未停稳")
	}
	hovered := hover[len(hover)-1]
	if hovered < 530 || hovered > 550 {
		t.Fatalf("复制按钮 hover 终态 minSum=%d，want colorLinkHover（#69b1ff）附近 530–550", hovered)
	}
	if hovered == before {
		t.Fatal("复制按钮 hover 后颜色未改变")
	}
	hasMiddle := false
	for _, v := range hover {
		if v != before && v != hovered {
			hasMiddle = true
			break
		}
	}
	if !hasMiddle {
		t.Fatalf("复制按钮 hover 应经过中间色：samples=%v", hover)
	}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("复制按钮移出应启动颜色回程过渡")
	}
	leave := []int{minSum()}
	for i := 0; i < 24 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		leave = append(leave, minSum())
	}
	if tt.FrameRequested() {
		t.Fatal("复制按钮移出过渡超过预期帧仍未停稳")
	}
	if got := leave[len(leave)-1]; got != before {
		t.Errorf("复制按钮移出终态 minSum=%d，want 初始 %d", got, before)
	}
	hasMiddle = false
	for _, v := range leave {
		if v != before && v != hovered {
			hasMiddle = true
			break
		}
	}
	if !hasMiddle {
		t.Fatalf("复制按钮移出应经过中间色：samples=%v", leave)
	}
}
