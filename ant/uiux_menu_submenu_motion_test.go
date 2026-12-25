package ant_test

import (
	"bytes"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func menuSubmenuY(t *testing.T, tt *ui.Tester, label string) float64 {
	t.Helper()
	n, ok := tt.AccessByRole(ui.RoleMenuItem, label)
	if !ok {
		t.Fatalf("未找到菜单项 %q", label)
	}
	return float64(n.Bounds.Y)
}

// TestUIUXSidebarSubmenuArrowFlipMotion：antd SubMenu arrow 的两条笔画
// transform 是 300ms motionEaseInOut，合拢成横线再张成反向箭头（外观同
// ScaleY 1→-1）。这里空子项、程序改 open、无指针 hover，只观察标题箭头：
// 96ms 中段必须不等于收起/展开终态，300ms 后精确等于原 Up/Down 图标终态。
func TestUIUXSidebarSubmenuArrowFlipMotion(t *testing.T) {
	sel := ui.NewSignal("")
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Sidebar(sel, func() {
			ant.SidebarSection("高级设置", func() {}, ant.SidebarSectionOpen(open))
		})
	}, 240, 160)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	closed := uiuxCopy(tt.Image())
	if tt.Animating() {
		t.Fatal("初始收起状态不应有箭头动画")
	}
	open.Set(true)
	if !tt.Animating() {
		t.Fatal("展开未启动箭头纵向翻转")
	}
	for i := 0; i < 5; i++ {
		tt.Frame()
	}
	openMid := uiuxCopy(tt.Image())
	if !menuSubmenuWaitUntil(tt, 24, func() bool { return !tt.Animating() }) {
		t.Fatal("箭头展开翻转未在24帧内停稳")
	}
	opened := uiuxCopy(tt.Image())
	if bytes.Equal(openMid.Pix, closed.Pix) || bytes.Equal(openMid.Pix, opened.Pix) {
		t.Error("展开96ms时箭头应在纵向翻转中段，不能等于收起或展开终态")
	}
	if bytes.Equal(closed.Pix, opened.Pix) {
		t.Error("展开终态箭头应与收起态不同")
	}

	open.Set(false)
	if !tt.Animating() {
		t.Fatal("收起未启动箭头纵向翻转")
	}
	for i := 0; i < 5; i++ {
		tt.Frame()
	}
	closeMid := uiuxCopy(tt.Image())
	if !menuSubmenuWaitUntil(tt, 24, func() bool { return !tt.Animating() }) {
		t.Fatal("箭头收起翻转未在24帧内停稳")
	}
	closedAgain := uiuxCopy(tt.Image())
	if bytes.Equal(closeMid.Pix, opened.Pix) || bytes.Equal(closeMid.Pix, closedAgain.Pix) {
		t.Error("收起96ms时箭头应在翻转中段")
	}
	if !bytes.Equal(closedAgain.Pix, closed.Pix) {
		t.Error("收起终态箭头应逐像素回到初始 Down 图标位置（旋转回到恒等）")
	}
}

// menuSubmenuWaitUntil 推进帧直到 ok 为真；超时返回 false。
func menuSubmenuWaitUntil(tt *ui.Tester, frames int, ok func() bool) bool {
	for i := 0; i < frames; i++ {
		if ok() {
			return true
		}
		tt.Frame()
	}
	return ok()
}

func menuSubmenuMids(ys []float64, from, to float64) int {
	n := 0
	for _, y := range ys {
		if y > from+0.5 && y < to-0.5 {
			n++
		}
	}
	return n
}

func menuSubmenuMaxStep(ys []float64) float64 {
	peak := 0.0
	for i := 1; i < len(ys); i++ {
		if d := math.Abs(ys[i] - ys[i-1]); d > peak {
			peak = d
		}
	}
	return peak
}

func menuSubmenuFirstStep(ys []float64) float64 {
	for i := 1; i < len(ys); i++ {
		if d := math.Abs(ys[i] - ys[i-1]); d > 0.01 {
			return d
		}
	}
	return 0
}

// TestUIUXSidebarSubmenuExpandCollapseMotion：antd 6.7.2 inline SubMenu 的
// 展开区使用 motion-collapse：height 与 opacity 同走
// motionDurationMid(200ms) motionEaseInOut。旧实现 Hidden 硬切；本轮外层用
// MyGo Height/Opacity Transition、测量内层自然高度，先渐显展开、收起后再
// hidden。测试用其后固定条目 Y 的位移记录完整帧序列：必须有多个中间位置、
// 不是线性（首帧位移明显小于峰值），最终恰好下移两个条目 80px；收起在
// 200ms 级别完成后文本才消失，最后回到原位且不再 Animating。
func TestUIUXSidebarSubmenuExpandCollapseMotion(t *testing.T) {
	sel := ui.NewSignal("")
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Sidebar(sel, func() {
			ant.SidebarSection("高级设置", func() {
				ant.SidebarItem("inbox", "收件箱")
				ant.SidebarItem("sent", "已发送")
			}, ant.SidebarSectionOpen(open))
			ant.SidebarItem("footer", "底部条目")
		})
	}, 320, 400)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	baseY := menuSubmenuY(t, tt, "底部条目")
	if tt.HasText("收件箱") || tt.Animating() {
		t.Fatalf("初始收起：不应显示子项或动画；texts=%q anim=%v", tt.Texts(), tt.Animating())
	}
	if err := tt.Click("高级设置"); err != nil {
		t.Fatal(err)
	}
	if !open.Get() || !tt.Animating() || !tt.HasText("收件箱") {
		t.Fatalf("点开应写 open/启动过渡并让子项出现在树中：open=%v anim=%v has=%v", open.Get(), tt.Animating(), tt.HasText("收件箱"))
	}
	openYs := []float64{baseY}
	for i := 0; i < 24; i++ {
		openYs = append(openYs, menuSubmenuY(t, tt, "底部条目"))
		if !tt.Animating() {
			break
		}
		tt.Frame()
	}
	if tt.Animating() {
		t.Fatal("子菜单展开超过24帧仍在动画")
	}
	finalY := openYs[len(openYs)-1]
	if math.Abs(finalY-baseY-80) > 0.6 {
		t.Errorf("展开后底部条目应下移两条40px=80，base=%.2f final=%.2f", baseY, finalY)
	}
	if got := menuSubmenuMids(openYs, baseY, finalY); got < 4 {
		t.Errorf("展开应有多个中间高度，实测中间帧=%d ys=%v", got, openYs)
	}
	first, peak := menuSubmenuFirstStep(openYs), menuSubmenuMaxStep(openYs)
	if peak <= 2*first {
		t.Errorf("展开应 use antd motionEaseInOut（S形）：首步=%.2f 峰值=%.2f", first, peak)
	}
	t.Logf("submenu open ys=%v", openYs)

	if err := tt.Click("高级设置"); err != nil {
		t.Fatal(err)
	}
	if open.Get() || !tt.Animating() || !tt.HasText("收件箱") {
		t.Fatalf("收起开始应仍保留子项供退场且动画进行：open=%v anim=%v has=%v", open.Get(), tt.Animating(), tt.HasText("收件箱"))
	}
	closeYs := []float64{finalY}
	for i := 0; i < 24 && tt.HasText("收件箱"); i++ {
		closeYs = append(closeYs, menuSubmenuY(t, tt, "底部条目"))
		tt.Frame()
	}
	if tt.HasText("收件箱") {
		t.Fatal("收起动画结束后子项应 Hidden 离开文本树")
	}
	if endY := menuSubmenuY(t, tt, "底部条目"); math.Abs(endY-baseY) > 0.6 {
		t.Errorf("收起结束后底部条目应回原位 %.2f，实测 %.2f", baseY, endY)
	}
	if got := menuSubmenuMids(closeYs, baseY, finalY); got < 4 {
		t.Errorf("收起应有多个中间高度，实测=%d ys=%v", got, closeYs)
	}
	if peak := menuSubmenuMaxStep(closeYs); peak <= 2*menuSubmenuFirstStep(closeYs) {
		t.Errorf("收起应是 ease-in-out 的 S 形：首步=%.2f 峰值=%.2f", menuSubmenuFirstStep(closeYs), peak)
	}
	if !menuSubmenuWaitUntil(tt, 12, func() bool { return !tt.Animating() }) {
		t.Error("收起后300ms箭头旋转未在12帧内停稳")
	}
	t.Logf("submenu close ys=%v", closeYs)
}

// TestUIUXSidebarSubmenuMotionKeepsNestedState：展开区必须像旧实现一样
// 一直挂载（不能换成 ui.Show 重建子树），嵌套可折叠分区的展开状态在父级
// 收起再展开后仍保留。
func TestUIUXSidebarSubmenuMotionKeepsNestedState(t *testing.T) {
	sel := ui.NewSignal("")
	outer := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Sidebar(sel, func() {
			ant.SidebarSection("外层", func() {
				ant.SidebarSection("内层", func() {
					ant.SidebarItem("deep", "深层条目")
				}, ant.SidebarSectionCollapsible())
			}, ant.SidebarSectionOpen(outer))
		})
	}, 320, 460)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	if err := tt.Click("外层"); err != nil {
		t.Fatal(err)
	}
	if !menuSubmenuWaitUntil(tt, 24, func() bool { return !tt.Animating() && tt.HasText("内层") }) {
		t.Fatalf("外层未能展开：texts=%q anim=%v", tt.Texts(), tt.Animating())
	}
	if err := tt.Click("内层"); err != nil {
		t.Fatal(err)
	}
	if !menuSubmenuWaitUntil(tt, 24, func() bool { return !tt.Animating() && tt.HasText("深层条目") }) {
		t.Fatalf("内层未能展开：texts=%q anim=%v", tt.Texts(), tt.Animating())
	}
	if err := tt.Click("外层"); err != nil {
		t.Fatal(err)
	}
	if !menuSubmenuWaitUntil(tt, 24, func() bool { return !tt.HasText("深层条目") }) {
		t.Fatal("父级收起后深层条目应随 Hidden 离开文本树")
	}
	tt.Frame()
	if err := tt.Click("外层"); err != nil {
		t.Fatal(err)
	}
	if !menuSubmenuWaitUntil(tt, 24, func() bool { return !tt.Animating() && tt.HasText("深层条目") }) {
		t.Fatalf("父级重新展开后应保留内层展开状态：texts=%q anim=%v", tt.Texts(), tt.Animating())
	}
}

// TestUIUXSidebarSubmenuMotionReduceMotion：ReduceMotion 时展开/收起不建立
// 过渡，直接到终态；隐藏不得等待 200ms 过渡时长。
func TestUIUXSidebarSubmenuMotionReduceMotion(t *testing.T) {
	sel := ui.NewSignal("")
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Sidebar(sel, func() {
			ant.SidebarSection("高级设置", func() {
				ant.SidebarItem("inbox", "收件箱")
			}, ant.SidebarSectionOpen(open))
			ant.SidebarItem("footer", "底部条目")
		})
	}, 320, 300)
	defer tt.Close()
	tt.SetReduceMotion(true)
	tt.Frame()
	tt.Frame()
	baseY := menuSubmenuY(t, tt, "底部条目")
	// 先把指针悬停到标题并等 antd 的 300ms 颜色过渡走完：MyGo 引擎在
	// ReduceMotion 下对颜色属性的既有边界不属于本轮的高度动画，避免把
	// 它误记成高度过渡仍在跑。点击后只观察几何是否瞬间到位。
	head, ok := tt.AccessByRole(ui.RoleMenuItem, "高级设置")
	if !ok {
		t.Fatal("未找到高级设置标题")
	}
	tt.MoveTo(head.Bounds.Center())
	if !menuSubmenuWaitUntil(tt, 40, func() bool { return !tt.Animating() }) {
		t.Fatal("预悬停颜色过渡未停稳")
	}
	if err := tt.Click("高级设置"); err != nil {
		t.Fatal(err)
	}
	openYs := []float64{baseY}
	for i := 0; i < 4; i++ {
		openYs = append(openYs, menuSubmenuY(t, tt, "底部条目"))
		tt.Frame()
	}
	finalY := baseY + 40 // 一个 SidebarItem 高40
	if math.Abs(openYs[len(openYs)-1]-finalY) > 0.6 || !tt.HasText("收件箱") {
		t.Errorf("ReduceMotion 展开应直接到终态：ys=%v final=%.2f texts=%q", openYs, finalY, tt.Texts())
	}
	if menuSubmenuMids(openYs, baseY, finalY) != 0 {
		t.Errorf("ReduceMotion 展开不应出现中间高度：ys=%v", openYs)
	}
	if err := tt.Click("高级设置"); err != nil {
		t.Fatal(err)
	}
	closeYs := []float64{menuSubmenuY(t, tt, "底部条目")}
	for i := 0; i < 3; i++ {
		tt.Frame()
		closeYs = append(closeYs, menuSubmenuY(t, tt, "底部条目"))
	}
	if got := menuSubmenuY(t, tt, "底部条目"); math.Abs(got-baseY) > 0.6 {
		t.Errorf("ReduceMotion 收起后底部条目应立刻回原位：base=%.2f got=%.2f ys=%v", baseY, got, closeYs)
	}
	if tt.HasText("收件箱") {
		t.Error("ReduceMotion 收起后应立刻隐藏，不等待200ms")
	}
}

// TestUIUXSidebarSubmenuMotionQuickReopenCancelsHide：收起后的 Hidden 由
// 200ms 定时器延迟；期间重新展开必须取消旧定时器，否则会把已展开内容隐藏。
func TestUIUXSidebarSubmenuMotionQuickReopenCancelsHide(t *testing.T) {
	sel := ui.NewSignal("")
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Sidebar(sel, func() {
			ant.SidebarSection("高级设置", func() {
				ant.SidebarItem("inbox", "收件箱")
			}, ant.SidebarSectionOpen(open))
			ant.SidebarItem("footer", "底部条目")
		})
	}, 320, 300)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	if err := tt.Click("高级设置"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 4; i++ {
		tt.Frame()
	}
	if err := tt.Click("高级设置"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if err := tt.Click("高级设置"); err != nil {
		t.Fatal(err)
	}
	if !menuSubmenuWaitUntil(tt, 30, func() bool { return !tt.Animating() }) {
		t.Fatal("快速重新展开未停稳")
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if !open.Get() || !tt.HasText("收件箱") {
		t.Errorf("快速重新展开后旧的 Hidden 定时器不应生效：open=%v texts=%q", open.Get(), tt.Texts())
	}
}
