package ant_test

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func stepsCurrentItemBounds(tt *ui.Tester, name string) ui.Rect {
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton && strings.Contains(a.Name, name) {
			return ui.Rect{X: float32(a.Bounds.X), Y: float32(a.Bounds.Y), W: float32(a.Bounds.W), H: float32(a.Bounds.H)}
		}
	}
	return ui.Rect{}
}

func stepsCurrentHasMidInt(seq []int, a, b int) bool {
	for _, v := range seq {
		if v != a && v != b {
			return true
		}
	}
	return false
}

// TestUIUXStepsCurrentColorTransitions：antd 6.7.2 steps/style/index.js:82-85
// 的 item-title / subtitle / content / rail 与 icon.js:31-35 的 item-icon
// 都声明 300ms transition（未写 timing-function → CSS ease）。本库 Steps 在
// ui.Dynamic 内按 current 重建；为关闭状态切换硬切，给每个 StepItem 预建
// 持久 stepMotion（bg/border/fg/numFg/title/content/rail/dot AnimatedColor，
// hover 也并入 target），Dynamic 的新节点只读 .Get()，补间跨重建延续。
func TestUIUXStepsCurrentColorTransitions(t *testing.T) {
	cur := ui.NewSignal(0)
	items := []ant.StepItem{
		{Title: "第一步", Content: "说明一"},
		{Title: "第二步", Content: "说明二"},
		{Title: "第三步", Content: "说明三"},
	}
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(680)).Children(func() {
			ant.Steps(cur, items, ant.StepsClickable())
		})
	}, 720, 240)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	b1 := stepsCurrentItemBounds(tt, "第一步")
	b2 := stepsCurrentItemBounds(tt, "第二步")
	if b1.W == 0 || b2.W == 0 {
		t.Fatal("找不到可点击的 step 按钮 bounds")
	}
	title2, ok1 := tt.Find("第二步")
	content2, ok2 := tt.Find("说明二")
	if !ok1 || !ok2 {
		t.Fatal("找不到第二步 title/content")
	}
	iconPt := ui.Point{X: b2.X + 9, Y: b2.Y + 16}
	iconRect := ui.Rect{X: b2.X + 4, Y: b2.Y + 4, W: 24, H: 24}
	railPt := ui.Point{X: b1.X + 176, Y: b1.Y + 16}
	titleMin := func() int { return uploadMinRGBSum(tt.Image(), title2) }
	contentMin := func() int { return uploadMinRGBSum(tt.Image(), content2) }
	iconMin := func() int { return uploadMinRGBSum(tt.Image(), iconRect) }
	bg := func() uint32 { return uiuxPx(tt.Image(), iconPt.X, iconPt.Y) }
	rail := func() uint32 { return uiuxPx(tt.Image(), railPt.X, railPt.Y) }
	beforeTitle, beforeContent, beforeIcon := titleMin(), contentMin(), iconMin()
	beforeBg, beforeRail := bg(), rail()
	if beforeTitle < 410 || beforeTitle > 430 || beforeContent < 410 || beforeContent > 430 {
		t.Fatalf("Step2 wait title/content minSum=%d/%d，want TextTertiary 附近 410–430", beforeTitle, beforeContent)
	}
	if beforeIcon < 245 || beforeIcon > 270 {
		t.Fatalf("Step2 wait icon minSum=%d，want 245–270", beforeIcon)
	}
	if beforeBg != 0xf5f5f5 || beforeRail != 0xbfbfbf {
		t.Fatalf("Step2 wait bg=%06x rail=%06x，want f5f5f5/bfbfbf", beforeBg, beforeRail)
	}
	if tt.FrameRequested() {
		t.Fatal("静止 Steps 不应请求帧")
	}
	cur.Set(1)
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Steps current 切换应启动 300ms 颜色过渡")
	}
	titleSeq := []int{titleMin()}
	contentSeq := []int{contentMin()}
	iconSeq := []int{iconMin()}
	bgSeq := []uint32{bg()}
	railSeq := []uint32{rail()}
	for i := 0; i < 30 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		titleSeq = append(titleSeq, titleMin())
		contentSeq = append(contentSeq, contentMin())
		iconSeq = append(iconSeq, iconMin())
		bgSeq = append(bgSeq, bg())
		railSeq = append(railSeq, rail())
	}
	if tt.FrameRequested() {
		t.Fatal("Steps current 过渡超过预期帧仍未停稳")
	}
	afterTitle, afterContent, afterIcon := titleMin(), contentMin(), iconMin()
	if afterTitle < 85 || afterTitle > 100 || afterContent < 85 || afterContent > 100 {
		t.Fatalf("Step2 process title/content minSum=%d/%d，want Text 附近 85–100", afterTitle, afterContent)
	}
	if afterIcon < 385 || afterIcon > 405 {
		t.Fatalf("Step2 process icon minSum=%d，want 385–405", afterIcon)
	}
	afterBg, afterRail := bg(), rail()
	if afterBg != 0xe6f4ff || afterRail != 0x1677ff {
		t.Fatalf("Step2 process bg=%06x rail=%06x，want e6f4ff/1677ff", afterBg, afterRail)
	}
	if !stepsCurrentHasMidInt(titleSeq, beforeTitle, afterTitle) ||
		!stepsCurrentHasMidInt(contentSeq, beforeContent, afterContent) ||
		!stepsCurrentHasMidInt(iconSeq, beforeIcon, afterIcon) ||
		!containsOtherThan(bgSeq, beforeBg, 0xe6f4ff) ||
		!containsOtherThan(railSeq, beforeRail, 0x1677ff) {
		t.Fatalf("Steps current 过渡缺少中间色：title=%v content=%v icon=%v bg=%06x rail=%06x", titleSeq, contentSeq, iconSeq, bgSeq, railSeq)
	}
	// 切回 current=0：所有颜色平滑回 wait 的初始色。
	cur.Set(0)
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Steps current 回程应启动 300ms 颜色过渡")
	}
	backTitle := []int{titleMin()}
	backContent := []int{contentMin()}
	backIcon := []int{iconMin()}
	backBg := []uint32{bg()}
	backRail := []uint32{rail()}
	for i := 0; i < 30 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		backTitle = append(backTitle, titleMin())
		backContent = append(backContent, contentMin())
		backIcon = append(backIcon, iconMin())
		backBg = append(backBg, bg())
		backRail = append(backRail, rail())
	}
	if tt.FrameRequested() {
		t.Fatal("Steps current 回程超过预期帧仍未停稳")
	}
	if titleMin() != beforeTitle || contentMin() != beforeContent || iconMin() != beforeIcon {
		t.Errorf("Steps current 回程终态 title/content/icon=%d/%d/%d，want 初始 %d/%d/%d",
			titleMin(), contentMin(), iconMin(), beforeTitle, beforeContent, beforeIcon)
	}
	if bg() != beforeBg || rail() != beforeRail {
		t.Errorf("Steps current 回程终态 bg=%06x rail=%06x，want 初始 %06x/%06x", bg(), rail(), beforeBg, beforeRail)
	}
	if !stepsCurrentHasMidInt(backTitle, afterTitle, beforeTitle) ||
		!stepsCurrentHasMidInt(backContent, afterContent, beforeContent) ||
		!stepsCurrentHasMidInt(backIcon, afterIcon, beforeIcon) ||
		!containsOtherThan(backBg, afterBg, beforeBg) ||
		!containsOtherThan(backRail, afterRail, beforeRail) {
		t.Fatalf("Steps current 回程缺少中间色：title=%v content=%v icon=%v bg=%06x rail=%06x",
			backTitle, backContent, backIcon, backBg, backRail)
	}
}

// TestUIUXStepsOutlinedCurrentColorTransition：outlined 变体的图标 border
// （Accent 描边）和编号/对勾 fg 同样走 stepMotion 的 border/fg；
// 这里用图标区最深像素 minSum 验证 current wait→process 渐变（图标白底描边
// 与数字由 TextDisabled 的约 573 过渡到 Accent 的 396）。
func TestUIUXStepsOutlinedCurrentColorTransition(t *testing.T) {
	cur := ui.NewSignal(0)
	items := []ant.StepItem{
		{Title: "第一步", Content: "说明一"},
		{Title: "第二步", Content: "说明二"},
		{Title: "第三步", Content: "说明三"},
	}
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(680)).Children(func() {
			ant.Steps(cur, items, ant.StepsOutlined(), ant.StepsClickable())
		})
	}, 720, 240)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	b2 := stepsCurrentItemBounds(tt, "第二步")
	if b2.W == 0 {
		t.Fatal("找不到 outlined 第二步按钮")
	}
	iconRect := ui.Rect{X: b2.X + 4, Y: b2.Y + 4, W: 24, H: 24}
	iconMin := func() int { return uploadMinRGBSum(tt.Image(), iconRect) }
	before := iconMin()
	if before < 555 || before > 590 {
		t.Fatalf("outlined wait 图标 minSum=%d，want TextDisabled 描边/数字附近 555–590", before)
	}
	cur.Set(1)
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("outlined Steps current 切换应启动 300ms 颜色过渡")
	}
	seq := []int{iconMin()}
	for i := 0; i < 30 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		seq = append(seq, iconMin())
	}
	if tt.FrameRequested() {
		t.Fatal("outlined Steps 过渡超过预期帧仍未停稳")
	}
	after := iconMin()
	if after < 385 || after > 405 {
		t.Fatalf("outlined process 图标 minSum=%d，want Accent 附近 385–405", after)
	}
	if !stepsCurrentHasMidInt(seq, before, after) {
		t.Fatalf("outlined Steps current 过渡应经过中间色：%v", seq)
	}
	if before == after {
		t.Fatal("outlined Steps current 切换后图标颜色未改变")
	}
}

// TestUIUXStepsTitleBelowRailColorTransition：titleBelow 的横向 rail 不用
// stepsRail Box，而是在行级 overlay.Draw 里绘制（dot 也走这条路径）。
// Draw 不在样式绑定内：此前只在 current 重建时用静态状态色，所以 rail 从
// wait #bfbfbf 一帧硬跳 Accent #1677ff。Round 77 让 Draw 读持久
// stepMotions[i].rail.Get()，并用 ui.Effect 订阅这些 AnimatedColor 后
// overlay.Repaint()，于是与其它状态色同走 300ms EaseCSS 补间。
func TestUIUXStepsTitleBelowRailColorTransition(t *testing.T) {
	cur := ui.NewSignal(0)
	items := []ant.StepItem{
		{Title: "第一步", Content: "说明一"},
		{Title: "第二步", Content: "说明二"},
		{Title: "第三步", Content: "说明三"},
	}
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(s.Fill)).Children(func() {
			ant.Steps(cur, items, ant.StepsTitleVertical())
		})
	}, 720, 240)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	var icon ui.Rect
	for _, a := range tt.AccessAll() {
		if a.Name == ant.DefaultLocale().StepProcess {
			icon = ui.Rect{X: float32(a.Bounds.X), Y: float32(a.Bounds.Y), W: float32(a.Bounds.W), H: float32(a.Bounds.H)}
			break
		}
	}
	if icon.W == 0 {
		t.Fatal("找不到 StepsTitleVertical 当前步图标")
	}
	cy := int(icon.Y + icon.H/2)
	img := tt.Image()
	// 在图标中线行找最长的 #bfbfbf 段（第一步之后到第二步之前的等待 rail）。
	runX, runLen, start := 0, 0, 0
	for x := 1; x <= 720; x++ {
		same := x < 720 && uiuxPx(img, float32(x), float32(cy)) == 0xbfbfbf
		if !same {
			if x-start > runLen {
				runX, runLen = start, x-start
			}
			start = x
		}
	}
	if runLen < 8 {
		t.Fatalf("titleBelow overlay 找不到 rail（灰色段长 %d）", runLen)
	}
	railPt := ui.Point{X: float32(runX + runLen/2), Y: float32(cy)}
	rail := func() uint32 { return uiuxPx(tt.Image(), railPt.X, railPt.Y) }
	before := rail()
	if before != 0xbfbfbf {
		t.Fatalf("titleBelow wait rail=%06x，want bfbfbf", before)
	}
	if tt.FrameRequested() {
		t.Fatal("静止 titleBelow Steps 不应请求帧")
	}
	cur.Set(1)
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("titleBelow Steps current 切换应启动 rail 颜色过渡")
	}
	seq := []uint32{rail()}
	for i := 0; i < 30 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		seq = append(seq, rail())
	}
	if tt.FrameRequested() {
		t.Fatal("titleBelow overlay rail 过渡超过预期帧仍未停稳")
	}
	if got := rail(); got != 0x1677ff {
		t.Errorf("titleBelow process rail=%06x，want Accent 1677ff", got)
	}
	if !containsOtherThan(seq, before, 0x1677ff) {
		t.Fatalf("titleBelow overlay rail 应经过中间色（不能一帧硬跳）：%06x", seq)
	}
	cur.Set(0)
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("titleBelow rail 回程应启动颜色过渡")
	}
	back := []uint32{rail()}
	for i := 0; i < 30 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		back = append(back, rail())
	}
	if tt.FrameRequested() {
		t.Fatal("titleBelow overlay rail 回程超过预期帧仍未停稳")
	}
	if got := rail(); got != before {
		t.Errorf("titleBelow rail 回程终态=%06x，want 初始 %06x", got, before)
	}
	if !containsOtherThan(back, 0x1677ff, before) {
		t.Fatalf("titleBelow overlay rail 回程应经过中间色：%06x", back)
	}
}
