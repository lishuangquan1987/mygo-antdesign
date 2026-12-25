package ant_test

import (
	"fmt"
	"image"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// MyGo platform.AccessStates 的位值（ui 未再导出）：Focusable=1, Disabled=2,
// Checked=4, Mixed=8, Selected=16（internal/platform/access.go）。
const (
	navAccessChecked  = 4
	navAccessMixed    = 8
	navAccessSelected = 16
)

// navAccentNear 判断颜色是否接近 antd 亮色主色 #1677ff（含 hover #4096ff）：
// 文字 / 墨条 / rail 都取 Accent 色族，用通道范围而不是精确相等，避免抗锯齿误判。
func navAccentNear(img *image.RGBA, x, y int) bool {
	c := img.RGBAAt(x, y)
	return c.R < 110 && c.G > 80 && c.G < 180 && c.B > 190
}

func navAccentCount(img *image.RGBA, r ui.Rect) int {
	n := 0
	for y := int(r.Y) + 1; y < int(r.Y+r.H)-1; y++ {
		for x := int(r.X) + 1; x < int(r.X+r.W)-1; x++ {
			if navAccentNear(img, x, y) {
				n++
			}
		}
	}
	return n
}

// navRectDiff 统计两个帧在矩形内像素不同的个数（用于 hover 前后逐像素比对，
// 避免 ClearType 彩色亚像素边缘被误认成 Accent 文字）。
func navRectDiff(a, b *image.RGBA, r ui.Rect) int {
	n := 0
	for y := int(r.Y) + 1; y < int(r.Y+r.H)-1; y++ {
		for x := int(r.X) + 1; x < int(r.X+r.W)-1; x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				n++
			}
		}
	}
	return n
}

// navAccentSpan 返回矩形扫描区里 Accent 像素的 x 范围（用于墨条 / rail 几何）。
func navAccentSpan(img *image.RGBA, x0, x1, y0, y1 int) (int, int, bool) {
	minX, maxX, n := 0, 0, 0
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if navAccentNear(img, x, y) {
				if n == 0 || x < minX {
					minX = x
				}
				if n == 0 || x > maxX {
					maxX = x
				}
				n++
			}
		}
	}
	return minX, maxX, n > 0
}

// navNode 是测试关心的 AccessTree 节点字段快照（MyGo 的 platform.AccessNode
// 是 internal 类型，无法在包外命名，因此取出 Label/Role/States/Bounds）。
type navNode struct {
	Label  string
	Role   ui.AccessRole
	States uint32
	X, Y   float64
	W, H   float64
}

// navNodes 把当前 AccessTree 拷成测试可用的快照。
func navNodes(tt *ui.Tester) []navNode {
	tree := tt.Access()
	out := make([]navNode, 0, len(tree.Nodes))
	for i := range tree.Nodes {
		n := &tree.Nodes[i]
		out = append(out, navNode{
			Label: n.Label, Role: ui.AccessRole(n.Role), States: uint32(n.States),
			X: n.Bounds.X, Y: n.Bounds.Y, W: n.Bounds.W, H: n.Bounds.H,
		})
	}
	return out
}

// navFindAccess 返回 AccessTree 中满足条件的一个节点；找不到返回 nil。
func navFindAccess(tt *ui.Tester, label string, role ui.AccessRole) *navNode {
	for _, n := range navNodes(tt) {
		if n.Label == label && n.Role == role {
			nn := n
			return &nn
		}
	}
	return nil
}

// navAccessWithLabel 返回所有标签匹配的节点（不限定角色）。
func navAccessWithLabel(tt *ui.Tester, label string) []navNode {
	var out []navNode
	for _, n := range navNodes(tt) {
		if n.Label == label {
			out = append(out, n)
		}
	}
	return out
}

// navTextRect 返回标签对应的文字节点框（排除同名的 32px 图标节点）。
func navTextRect(tt *ui.Tester, label string) (ui.Rect, bool) {
	for _, n := range navAccessWithLabel(tt, label) {
		if n.H <= 26 && n.W >= 12 {
			return ui.Rect{X: float32(n.X), Y: float32(n.Y), W: float32(n.W), H: float32(n.H)}, true
		}
	}
	return ui.Rect{}, false
}

func navFrames(tt *ui.Tester) {
	for i := 0; i < 5; i++ {
		tt.Frame()
	}
}

// TestUIUXNavigationTabsCenteredInkUnderSelectedTab 复现并锁定 P1-01：
// 居中 Tabs 的选中下划线必须在「明细」下方，而不是导航最左侧。
func TestUIUXNavigationTabsCenteredInkUnderSelectedTab(t *testing.T) {
	tab := ui.NewSignal(1)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Tabs(tab, []ant.TabItem{ant.Tab("概览"), ant.Tab("明细"), ant.Tab("设置")}, ant.TabsCentered())
	}, 560, 120)
	navFrames(tt)
	sel, ok := tt.Find("明细")
	if !ok {
		t.Fatal("找不到选中的页签文字「明细」")
	}
	first, ok := tt.Find("概览")
	if !ok {
		t.Fatal("找不到第一个页签「概览」")
	}
	img := tt.Image()
	// 选中项文字下方（含行高底边到导航底线）应出现一条宽约等于文字的 Accent 横线。
	y0, y1 := int(sel.Y+sel.H-4), int(sel.Y+sel.H+12)
	bestLen, bestMin, bestMax, bestY := 0, 0, 0, 0
	for y := y0; y <= y1; y++ {
		runStart := -1
		for x := int(first.X) - 120; x < 600; x++ {
			on := x >= 0 && navAccentNear(img, x, y)
			if on && runStart < 0 {
				runStart = x
			}
			if !on && runStart >= 0 {
				if l := x - runStart; l > bestLen {
					bestLen, bestMin, bestMax, bestY = l, runStart, x-1, y
				}
				runStart = -1
			}
		}
	}
	if bestLen < int(sel.W)*6/10 {
		t.Fatalf("选中项「明细」下方找不到与文字同宽的 Accent 墨条：最长 Accent 横段=%dpx（文字宽 %.0f，y=%d）；截图观察：墨条落在导航最左", bestLen, sel.W, bestY)
	}
	if float32(bestMin) < sel.X-4 || float32(bestMax) > sel.X+sel.W+4 {
		t.Errorf("墨条 x=[%d,%d]，应位于选中文字 x=[%.0f,%.0f] 正下方（±4px）", bestMin, bestMax, sel.X, sel.X+sel.W)
	}
	// 旧 bug 的墨条在导航最左（第一个页签左侧）；这里不应再出现 Accent 像素。
	for y := y0; y <= y1; y++ {
		for x := 0; x < int(first.X)-6; x++ {
			if navAccentNear(img, x, y) {
				t.Fatalf("导航最左（x=%d, y=%d）仍有 Accent 墨条残留，应随选中项绘制", x, y)
			}
		}
	}
}

// TestUIUXNavigationTabsCenteredInkSlides 锁定 Round 3 P2：居中页签保留 antd 的
// 300ms 墨条滑动，同时几何仍贴着选中文字（不再退回 P1-01 的最左偏移）；窗口
// 变宽/变窄后重新对齐，动画结束后不持续请求帧。
func TestUIUXNavigationTabsCenteredInkSlides(t *testing.T) {
	tab := ui.NewSignal(1)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Tabs(tab, []ant.TabItem{ant.Tab("概览"), ant.Tab("明细"), ant.Tab("设置")}, ant.TabsCentered())
	}, 560, 120)
	tt.Advance(400 * time.Millisecond)

	old, ok := tt.Find("明细")
	if !ok {
		t.Fatal("找不到「明细」")
	}
	next, ok := tt.Find("设置")
	if !ok {
		t.Fatal("找不到「设置」")
	}
	span := func(r ui.Rect, x0, x1 int) (int, int, bool) {
		img := tt.Image()
		return navAccentSpan(img, x0, x1, int(r.Y+r.H-4), int(r.Y+r.H+12))
	}
	// 初始稳定帧：墨条与「明细」文字左右缘一致（按 ±4px 容差）。
	if minX, maxX, found := span(old, int(old.X)-12, int(old.X+old.W)+12); !found ||
		float32(minX) < old.X-4 || float32(maxX) > old.X+old.W+4 {
		t.Fatalf("初始居中墨条未对齐「明细」：span=%d..%d found=%v，文字 x=[%.0f,%.0f]", minX, maxX, found, old.X, old.X+old.W)
	}

	// 点击「设置」后 96ms：墨条应处于旧位置与新位置之间（证明有滑动，不是瞬移）。
	if err := tt.Click("设置"); err != nil {
		t.Fatalf("点击「设置」失败: %v", err)
	}
	tt.Advance(96 * time.Millisecond)
	midMin, midMax, found := span(next, int(old.X)-24, int(next.X+next.W)+24)
	if !found {
		t.Fatal("96ms 时找不到滑动中的 Accent 墨条")
	}
	if float32(midMin) <= old.X+2 || float32(midMin) >= next.X-3 {
		t.Errorf("96ms 时墨条应在旧/新文字之间滑动：minX=%d..%d，旧 x=%.0f，新 x=%.0f（若在 old.X 或 new.X 说明无动画/瞬移）",
			midMin, midMax, old.X, next.X)
	}
	tt.Advance(400 * time.Millisecond)
	if minX, maxX, found := span(next, int(next.X)-12, int(next.X+next.W)+12); !found ||
		float32(minX) < next.X-4 || float32(maxX) > next.X+next.W+4 {
		t.Fatalf("动画结束墨条未对齐「设置」：span=%d..%d found=%v，文字 x=[%.0f,%.0f]", minX, maxX, found, next.X, next.X+next.W)
	}
	if tt.FrameRequested() {
		t.Error("墨条稳定后仍持续请求帧：nav 宽度 Size().Get 订阅可能造成动画循环")
	}

	// 窗口变宽：居中位置改变，墨条必须重新贴到新的「设置」位置。
	tt.Resize(720, 120)
	tt.Advance(400 * time.Millisecond)
	wide, ok := tt.Find("设置")
	if !ok {
		t.Fatal("resize 后找不到「设置」")
	}
	if minX, maxX, found := span(wide, int(wide.X)-12, int(wide.X+wide.W)+12); !found ||
		float32(minX) < wide.X-4 || float32(maxX) > wide.X+wide.W+4 {
		t.Fatalf("resize 后居中墨条未对齐新位置：span=%d..%d found=%v，文字 x=[%.0f,%.0f]", minX, maxX, found, wide.X, wide.X+wide.W)
	}
}

// TestUIUXNavigationTabsRovingTabStop 锁定 Round 3 P2：整组页签只占一个 Tab
// 停靠点（进入组落在当前选中页签），Tab 不逐个停在其它页签。
func TestUIUXNavigationTabsRovingTabStop(t *testing.T) {
	tab := ui.NewSignal(1)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Gap(8)).Children(func() {
			ant.Button("之前")
			ant.Tabs(tab, []ant.TabItem{ant.Tab("常规"), ant.Tab("外观"), ant.Tab("高级")})
			ant.Button("之后")
		})
	}, 560, 180)
	navFrames(tt)
	if err := tt.Focus("之前"); err != nil {
		t.Fatalf("聚焦「之前」失败: %v", err)
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("外观") {
		t.Errorf("Tab 进入页签组应落在当前选中的「外观」；focus=%v", tt.Focused("外观"))
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("之后") {
		t.Error("Tab 应离开页签组直接到「之后」，而不是停在其它页签")
	}
	// 选中项改为「高级」后，Tab 再进入组应落在新的选中页签。
	tab.Set(2)
	tt.Frame()
	if err := tt.Focus("之前"); err != nil {
		t.Fatalf("聚焦「之前」失败: %v", err)
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("高级") {
		t.Error("选中项改变后 Tab 进入组应落在新的 Checked 页签「高级」")
	}
}

// TestUIUXNavigationTabsKeyboardAndAria 锁定 P2-05：tablist/tab 语义、aria-selected
// 与方向键 / Home / End（跳过禁用项、循环）。
func TestUIUXNavigationTabsKeyboardAndAria(t *testing.T) {
	tab := ui.NewSignal(0)
	items := []ant.TabItem{ant.Tab("常规"), {Label: "禁用", Disabled: true}, ant.Tab("高级")}
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Tabs(tab, items)
	}, 480, 140)
	navFrames(tt)

	// tablist + tab 角色、选中状态（AccessSelected）存在。
	var sawList bool
	selStates := map[string]bool{}
	for _, n := range navNodes(tt) {
		if n.Role == ui.RoleTabList {
			sawList = true
		}
		if n.Role == ui.RoleTab {
			if _, seen := selStates[n.Label]; !seen {
				selStates[n.Label] = n.States&navAccessSelected != 0
			}
		}
	}
	if !sawList {
		t.Error("缺少 RoleTabList 的导航容器")
	}
	if !selStates["常规"] {
		t.Errorf("初始选中的「常规」tab 未暴露 AccessSelected；nodes=%v", selStates)
	}
	if selStates["禁用"] || selStates["高级"] {
		t.Errorf("未选中的 tab 不应为 selected：%v", selStates)
	}

	// 聚焦「常规」后 Right：跳过禁用的「禁用」，直接到「高级」。
	if err := tt.Focus("常规"); err != nil {
		t.Fatalf("聚焦「常规」失败: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if tab.Peek() != 2 {
		t.Fatalf("Right 后 tab=%d，want 2（跳过禁用项；若无方向键支持仍为 0）", tab.Peek())
	}
	if !tt.Focused("高级") {
		t.Error("Right 后焦点应移到「高级」tab（roving 焦点）")
	}
	// 再 Right：从末尾绕回第一个可用项「常规」。
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if tab.Peek() != 0 {
		t.Errorf("末尾 Right 应绕回「常规」，got %d", tab.Peek())
	}
	// End / Home 跳到最后一个 / 第一个可用项。
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if tab.Peek() != 2 {
		t.Errorf("End 后 tab=%d，want 2", tab.Peek())
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if tab.Peek() != 0 {
		t.Errorf("Home 后 tab=%d，want 0", tab.Peek())
	}
	// 可访问性状态同步：现在 selected 是「常规」。
	if n := navFindAccess(tt, "常规", ui.RoleTab); n == nil || n.States&navAccessSelected == 0 {
		t.Errorf("键盘切换后「常规」tab 未更新 AccessSelected")
	}
	if n := navFindAccess(tt, "高级", ui.RoleTab); n == nil || n.States&navAccessSelected != 0 {
		t.Errorf("键盘切换后「高级」tab 仍为 AccessSelected")
	}
}

// TestUIUXNavigationStepsAllFinishedAtCurrentLen 锁定 P1-03：current==len(items)
// 是 antd 的合法「全部完成」态，不能夹成 len-1 让最后一步仍是进行中。
func TestUIUXNavigationStepsAllFinishedAtCurrentLen(t *testing.T) {
	cur := ui.NewSignal(3) // 3 项、current==3 → 全部 finish
	dl := ant.DefaultLocale()
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Steps(cur, []ant.StepItem{ant.Step("填写信息"), ant.Step("上传材料"), ant.Step("提交审核")})
	}, 760, 160)
	navFrames(tt)
	if cur.Peek() != 3 {
		t.Fatalf("current 被私自夹成 %d，antd 应保留 3（全部完成）", cur.Peek())
	}
	finish, process := 0, 0
	for _, n := range navAccessWithLabel(tt, dl.StepFinish) {
		if n.Role != ui.RoleTab { // 图标节点（Box.Label），不是 tab
			finish++
		}
	}
	for range navAccessWithLabel(tt, dl.StepProcess) {
		process++
	}
	if finish != 3 || process != 0 {
		t.Fatalf("current==len 时 3 步应全部 finish：finish=%d process=%d（卡片「全部完成」应显示 3 个对勾，而非最后一步编号 3）", finish, process)
	}
}

// TestUIUXNavigationStepsTitleBelowRailReachesNextIcon 锁定 P1-02：标题置底的
// rail 必须从本项图标右缘延伸到下一项图标左缘，而不是停在项边界。
func TestUIUXNavigationStepsTitleBelowRailReachesNextIcon(t *testing.T) {
	cur := ui.NewSignal(1)
	dl := ant.DefaultLocale()
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Steps(cur, []ant.StepItem{
			{Title: "已完成", Content: "这是描述信息。"},
			{Title: "进行中", Content: "这是描述信息。"},
			{Title: "等待中", Content: "这是描述信息。"},
		}, ant.StepsTitleVertical())
	}, 900, 230)
	navFrames(tt)

	iconBounds := func(label string) (ui.Rect, bool) {
		for _, n := range navAccessWithLabel(tt, label) {
			// 图标是 32px 见方、带状态 Label 的 Box；标题文字节点更宽/更矮。
			if n.W <= 44 && n.H <= 44 && n.W >= 20 {
				return ui.Rect{X: float32(n.X), Y: float32(n.Y), W: float32(n.W), H: float32(n.H)}, true
			}
		}
		return ui.Rect{}, false
	}
	fin, ok := iconBounds(dl.StepFinish)
	if !ok {
		t.Fatal("找不到第一步（已完成）图标节点")
	}
	proc, ok := iconBounds(dl.StepProcess)
	if !ok {
		t.Fatal("找不到第二步（进行中）图标节点")
	}
	img := tt.Image()
	y := int(fin.Y + fin.H/2)
	// 旧实现 rail 止于项边界（约 300px），下一图标左缘约 434px；取中间偏右的
	// 390–410px 作为「必须已连上」的采样带（antd rail 止于 下一图标左缘−4px）。
	checked := 0
	for x := 390; x <= 410; x++ {
		if x < int(proc.X)-2 && navAccentNear(img, x, y) {
			checked++
		}
	}
	if checked == 0 {
		// 再尝试 rail 的像素中线上下 1px（抗锯齿 / 1px 线）。
		for _, yy := range []int{y - 1, y, y + 1} {
			for x := 390; x <= 410; x++ {
				if x < int(proc.X)-2 && navAccentNear(img, x, yy) {
					checked++
				}
			}
		}
	}
	if checked == 0 {
		t.Fatalf("第一步到第二步的 Accent rail 在 x∈[390,410]、y≈%d 处缺失：rail 只画到项边界（上一图标 x≈%.0f..%.0f，下一图标 x≈%.0f..%.0f）",
			y, fin.X, fin.X+fin.W, proc.X, proc.X+proc.W)
	}
	// 线也不能越过下一图标（不应画到下一图标内部/右侧）。
	if x := int(proc.X+proc.W) + 6; x < 900 && navAccentNear(img, x, y) {
		// 第三段 rail 可能在第二图标右侧很远；只在紧邻右侧 6px 采样，应为空白。
		t.Errorf("rail 不应画进下一图标右侧（x=%d）", x)
	}
}

// TestUIUXNavigationStepsNarrowKeepsOneLine 锁定 P1-04：900×600 窗口下（卡片内容
// 宽约 580px）三列 Steps 不应把「进行中」/「剩余 00:00:08」折成两行。
func TestUIUXNavigationStepsNarrowKeepsOneLine(t *testing.T) {
	cur := ui.NewSignal(1)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Steps(cur, []ant.StepItem{
			{Title: "已完成", Content: "这是描述信息。"},
			{Title: "进行中", Content: "这是描述信息。", SubTitle: "剩余 00:00:08"},
			{Title: "等待中", Content: "这是描述信息。"},
		})
	}, 580, 200)
	navFrames(tt)
	title, ok := navTextRect(tt, "进行中")
	if !ok {
		t.Fatal("找不到标题「进行中」")
	}
	sub, ok := navTextRect(tt, "剩余 00:00:08")
	if !ok {
		t.Fatal("找不到副标题「剩余 00:00:08」")
	}
	if title.H > 26 {
		t.Errorf("580px 宽下「进行中」折行：文字框高 %.1f（单行约 22；旧等分布局会折成两行）", title.H)
	}
	if sub.H > 26 {
		t.Errorf("580px 宽下副标题「剩余 00:00:08」折行：文字框高 %.1f", sub.H)
	}
	last, _ := navTextRect(tt, "等待中")
	// 末项按内容宽（约 88）而不是整行 1/3，前两项才拿得到足够空间。
	if last.W > 80 {
		t.Errorf("末项文字框宽 %.1f 偏宽（应保持内容宽），前两项会被挤折行", last.W)
	}
}

// TestUIUXNavigationStepsClickableHover 锁定 P2-03：可点击步骤悬停非当前项时，
// 标题/描述/图标应出现 antd 的 PrimaryHover 反馈（GroupHover），无点击配置时不变。
func TestUIUXNavigationStepsClickableHover(t *testing.T) {
	cur := ui.NewSignal(0)
	items := []ant.StepItem{
		{Title: "第一步", Content: "这是描述信息。"},
		{Title: "第二步", Content: "这是描述信息。"},
		{Title: "第三步", Content: "这是描述信息。"},
	}
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Steps(cur, items, ant.StepsClickable())
	}, 680, 200)
	navFrames(tt)
	// 当前步（active）不参与 antd 的 hover 变色：`[role=button]:not(-active):hover`。
	// 可点击步骤整项是 RoleButton（按内容命名），标题不再单独成 Access 节点；
	// 用 Tester.Find 取标题文字框。
	first, ok := tt.Find("第一步")
	if !ok {
		t.Fatal("找不到当前步标题「第一步」")
	}
	beforeActive := tt.Image()
	tt.MoveTo(first.Center())
	navFrames(tt)
	if diff := navRectDiff(beforeActive, tt.Image(), first); diff > 0 {
		t.Errorf("悬停当前步「第一步」后标题区域有 %d 个像素变化：antd 只对非 active 的可点击步骤应用 hover 色", diff)
	}
	tt.MoveTo(ui.Point{X: 680, Y: 198})
	navFrames(tt)

	r, ok := tt.Find("第二步")
	if !ok {
		t.Fatal("找不到「第二步」")
	}
	before := navAccentCount(tt.Image(), r)
	tt.MoveTo(r.Center())
	navFrames(tt)
	after := navAccentCount(tt.Image(), r)
	if before != 0 {
		t.Fatalf("悬停前等待步骤标题已是 Accent 色（%d 像素），无法区分 hover 效果", before)
	}
	if after < 8 {
		t.Fatalf("悬停可点击步骤「第二步」后标题仍无 Accent 色（%d 像素）：缺少 antd 的 colorPrimaryHover 悬停反馈", after)
	}
	// 移开指针恢复等待色。
	tt.MoveTo(ui.Point{X: 680, Y: 198})
	navFrames(tt)
	if back := navAccentCount(tt.Image(), r); back > 1 {
		t.Errorf("指针移开后「第二步」未恢复等待色（仍有 %d Accent 像素）", back)
	}
}

// TestUIUXNavigationTransferFixedHeightAndScroll 锁定 P1-05：列表固定 200px 高
// （+ 头部 40px），条数多时在列表体内部滚动，不把页面撑高。
func TestUIUXNavigationTransferFixedHeightAndScroll(t *testing.T) {
	right := ui.NewSignalFunc([]string(nil), slices.Equal)
	items := make([]ant.TransferItem, 0, 16)
	for i := 0; i < 16; i++ {
		items = append(items, ant.TransferItem{Key: fmt.Sprintf("k%02d", i+1), Label: fmt.Sprintf("项目 %02d", i+1)})
	}
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Transfer(right, items)
	}, 540, 420)
	navFrames(tt)

	rowNode := func(label string) *navNode {
		for _, n := range navNodes(tt) {
			if n.Label == label && n.Role == ui.RoleButton {
				nn := n
				return &nn
			}
		}
		return nil
	}
	row1 := rowNode("项目 01")
	if row1 == nil {
		t.Fatal("找不到左侧列表第一行「项目 01」")
	}
	left := int(row1.X)
	top := int(row1.Y) - 40 // 头部 40px；面板顶
	img := tt.Image()
	borderX := left - 1
	if borderX < 0 {
		borderX = left
	}
	// 头部下 100px 处一定在面板边框上；面板顶 +250px 处若仍有边框，说明列表被撑高。
	cIn := img.RGBAAt(borderX, top+100)
	cOut := img.RGBAAt(borderX, top+250)
	if cOut == cIn {
		t.Fatalf("16 项列表下，面板边框在 y=顶+250 仍存在（颜色 %v）：列表未固定 200px，而是随条数撑高；无内部滚动", cOut)
	}

	// 第 6 行初始在 200px 可视区之外（应该被裁剪在滚动视图内）；滚动后应上移进入视口。
	row6 := rowNode("项目 06")
	if row6 == nil {
		t.Fatal("找不到第 6 行「项目 06」")
	}
	yBefore := row6.Y
	tt.Scroll(ui.Point{X: float32(row1.X + row1.W/2), Y: float32(row1.Y + row1.H/2)}, 0, 64)
	navFrames(tt)
	row6b := rowNode("项目 06")
	if row6b == nil {
		t.Fatal("滚动后找不到第 6 行「项目 06」")
	}
	if row6b.Y > yBefore-40 {
		t.Errorf("在列表区滚轮滚动 64px 后「项目 06」没有上移（y %.0f → %.0f）：列表体缺少内部滚动", yBefore, row6b.Y)
	}
	if _, ok := tt.Find("未选"); !ok {
		t.Error("列表内部滚动后，头部「未选」不应随内容滚走")
	}
}

// TestUIUXNavigationTransferSelectAllCountAndTitle 锁定 P1-06：头部三态全选、
// 已选/总数计数、右对齐标题位置。
func TestUIUXNavigationTransferSelectAllCountAndTitle(t *testing.T) {
	right := ui.NewSignalFunc([]string(nil), slices.Equal)
	items := []ant.TransferItem{{Key: "a", Label: "候选 A"}, {Key: "b", Label: "候选 B"}, {Key: "c", Label: "候选 C"}}
	dl := ant.DefaultLocale()
	leftAll := dl.SelectAll + " " + dl.TransferLeftTitle
	rightAll := dl.SelectAll + " " + dl.TransferRightTitle
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Transfer(right, items)
	}, 560, 320)
	navFrames(tt)

	// 头部顺序：计数在左、标题靠右（antd header-title marginInlineStart:auto）。
	count, ok := tt.Find("3 项")
	if !ok {
		t.Fatal("初始未显示总数「3 项」")
	}
	title, ok := tt.Find(dl.TransferLeftTitle)
	if !ok {
		t.Fatal("找不到列表标题「未选」")
	}
	if title.X <= count.X+count.W {
		t.Errorf("标题「未选」x=%.1f 应在计数「3 项」x=%.1f..%.1f 右侧（antd 6.7.2 标题右对齐），当前仍是旧版左标题右计数",
			title.X, count.X, count.X+count.W)
	}

	all := navFindAccess(tt, leftAll, ui.RoleCheckBox)
	if all == nil {
		t.Fatalf("列表头缺少三态全选复选框（RoleCheckBox, Label=%q）", leftAll)
	}
	if all.States&navAccessChecked != 0 || all.States&navAccessMixed != 0 {
		t.Errorf("初始未勾选时全选框不应 checked/mixed：states=%d", all.States)
	}

	// 全选：三行全勾，计数 3/3 项，全选框 checked。
	if err := tt.Click(leftAll); err != nil {
		t.Fatalf("点击全选复选框失败: %v", err)
	}
	navFrames(tt)
	if !tt.HasText("3/3 项") {
		t.Error("全选后计数应为「3/3 项」（antd getSelectAllLabel: selected/total 项）")
	}
	if n := navFindAccess(tt, leftAll, ui.RoleCheckBox); n == nil || n.States&navAccessChecked == 0 {
		t.Errorf("全选后全选框应为 checked：%+v", n)
	}

	// 取消一行 → 半选（mixed），计数 2/3。
	if err := tt.Click("候选 B"); err != nil {
		t.Fatalf("点击行「候选 B」失败: %v", err)
	}
	navFrames(tt)
	if !tt.HasText("2/3 项") {
		t.Error("取消一行后计数应为「2/3 项」")
	}
	if n := navFindAccess(tt, leftAll, ui.RoleCheckBox); n == nil || n.States&navAccessMixed == 0 || n.States&navAccessChecked != 0 {
		t.Errorf("部分选中时全选框应 mixed 且未 checked：%+v", n)
	}

	// 半选态点击全选框 → 补全为 3/3。
	if err := tt.Click(leftAll); err != nil {
		t.Fatalf("点击半选全选框失败: %v", err)
	}
	navFrames(tt)
	if !tt.HasText("3/3 项") {
		t.Error("半选态点击全选后计数应为「3/3 项」")
	}

	// 全选态再点击 → 全部取消，回到「3 项」，无 mixed/checked。
	if err := tt.Click(leftAll); err != nil {
		t.Fatalf("再次点击全选框失败: %v", err)
	}
	navFrames(tt)
	if !tt.HasText("3 项") || tt.HasText("3/3 项") {
		t.Error("全选态再次点击应取消全部，计数回到「3 项」")
	}
	if n := navFindAccess(tt, leftAll, ui.RoleCheckBox); n == nil || n.States&(navAccessChecked|navAccessMixed) != 0 {
		t.Errorf("取消全选后全选框应回到未选：%+v", n)
	}
	// 右侧空列表的全选框存在且禁用（没有可见项）。
	if rn := navFindAccess(tt, rightAll, ui.RoleCheckBox); rn == nil {
		t.Errorf("右侧空列表也应显示禁用的全选复选框（Label=%q）", rightAll)
	} else if rn.States&2 == 0 { // AccessDisabled=2
		t.Errorf("右侧空列表的全选框应禁用：states=%d", rn.States)
	}
}

// TestUIUXNavigationTransferDisabledSearchBackground 锁定 P2-11：禁用穿梭框的
// 搜索框必须与禁用面板同底（colorBgContainerDisabled），不能仍是白底。
func TestUIUXNavigationTransferDisabledSearchBackground(t *testing.T) {
	right := ui.NewSignalFunc([]string(nil), slices.Equal)
	items := []ant.TransferItem{{Key: "a", Label: "候选 A"}, {Key: "b", Label: "候选 B"}}
	dl := ant.DefaultLocale()
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Transfer(right, items, ant.TransferSearchable(), ant.Disabled(true))
	}, 540, 320)
	navFrames(tt)
	r, ok := tt.Find(dl.Search)
	if !ok {
		t.Fatal("找不到禁用态搜索框")
	}
	img := tt.Image()
	// 输入框内部右上角（避开 placeholder 字形）应与输入框下方 4px 的面板底色一致。
	in := img.RGBAAt(int(r.X+r.W)-8, int(r.Y)+6)
	panel := img.RGBAAt(int(r.X+r.W/2), int(r.Y+r.H)+4)
	if in != panel {
		t.Fatalf("禁用态搜索框内部颜色 %v 与禁用面板底色 %v 不一致（亮色下输入框仍是白底，看起来可编辑）", in, panel)
	}
	// 面板应为 colorBgContainerDisabled（亮色约 #f5f5f5），不是白。
	if in.R > 250 && in.G > 250 && in.B > 250 {
		t.Fatalf("禁用搜索框仍为纯白 %v，应铺 colorBgContainerDisabled", in)
	}
}

// TestUIUXNavigationSidebarMenuSemantics 锁定 P2-06（可行部分）：RoleMenu /
// RoleMenuItem + AccessSelected；禁用项不影响正常选择语义。
func TestUIUXNavigationSidebarMenuSemantics(t *testing.T) {
	sel := ui.NewSignal("inbox")
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Row().Style(s.Height(220)).Children(func() {
			ant.Sidebar(sel, func() {
				ant.SidebarSection("邮件", func() {
					ant.SidebarItem("inbox", "收件箱")
					ant.SidebarItem("sent", "已发送")
				})
			})
		})
	}, 320, 260)
	navFrames(tt)

	var sawMenu bool
	states := map[string]bool{}
	for _, n := range navNodes(tt) {
		if n.Role == ui.RoleMenu {
			sawMenu = true
		}
		if n.Role == ui.RoleMenuItem {
			if _, seen := states[n.Label]; !seen {
				states[n.Label] = n.States&navAccessSelected != 0
			}
		}
	}
	if !sawMenu {
		t.Error("Sidebar 缺少 RoleMenu 的菜单容器")
	}
	if !states["收件箱"] {
		t.Errorf("Sidebar 初始选中「收件箱」未暴露 RoleMenuItem + AccessSelected；items=%v", states)
	}
	if states["已发送"] {
		t.Errorf("未选中的「已发送」不应为 AccessSelected")
	}
	if err := tt.Click("已发送"); err != nil {
		t.Fatalf("点击「已发送」失败: %v", err)
	}
	navFrames(tt)
	if sel.Peek() != "sent" {
		t.Fatalf("点击后 Sidebar selected=%q，want sent", sel.Peek())
	}
	if n := navFindAccess(tt, "已发送", ui.RoleMenuItem); n == nil || n.States&navAccessSelected == 0 {
		t.Errorf("选择后「已发送」未暴露 AccessSelected")
	}
	if n := navFindAccess(tt, "收件箱", ui.RoleMenuItem); n == nil || n.States&navAccessSelected != 0 {
		t.Errorf("选择后「收件箱」仍为 AccessSelected")
	}
}

// TestUIUXNavigationSidebarArrowKeys 锁定 Round 3 P2：Sidebar 用 FocusGroup
// 占一个 Tab 停靠点；上下方向键 / Home / End 在条目间移动焦点（Enter 选择），
// 方向键本身不改变 selected（与 antd Menu 的「移动高亮、Enter 选中」一致）。
func TestUIUXNavigationSidebarArrowKeys(t *testing.T) {
	sel := ui.NewSignal("inbox")
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Row().Style(s.Height(220)).Children(func() {
			ant.Sidebar(sel, func() {
				ant.SidebarSection("邮件", func() {
					ant.SidebarItem("inbox", "收件箱")
					ant.SidebarItem("sent", "已发送")
					ant.SidebarItem("draft", "草稿箱")
				})
			})
		})
	}, 320, 260)
	navFrames(tt)
	if err := tt.Focus("收件箱"); err != nil {
		t.Fatalf("聚焦「收件箱」失败: %v", err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if !tt.Focused("已发送") {
		t.Error("Down 后焦点应在「已发送」")
	}
	if sel.Peek() != "inbox" {
		t.Errorf("仅移动焦点不应改变 selected（antd Menu 方向键只移动高亮），got %q", sel.Peek())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if sel.Peek() != "sent" {
		t.Errorf("在「已发送」上 Enter 应选中它，got %q", sel.Peek())
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if !tt.Focused("草稿箱") {
		t.Error("End 后焦点应在最后一个条目「草稿箱」")
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if !tt.Focused("收件箱") {
		t.Error("Home 后焦点应在第一个条目「收件箱」")
	}
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if !tt.Focused("草稿箱") {
		t.Error("Up 在第一个条目应循环到最后的「草稿箱」")
	}
	// Tab 离开后，组内只占一个 Tab 停靠点（从顶部重新进入不会停在其它条目上）。
	if err := tt.Focus("草稿箱"); err != nil {
		t.Fatalf("Focus 草稿箱 失败：%v", err)
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if tt.Focused("收件箱") || tt.Focused("已发送") {
		t.Error("Tab 不应逐个停在 Sidebar 其它条目上（FocusGroup 应使整组只占一个停靠点）")
	}
}

// TestUIUXNavigationTransferHeaderDropdown 锁定 Round 3 P2：列表头全选/反选
// 下拉（hover 唤出），菜单项随三态在「全选」/「取消全选」间切换，反选只作用于
// 当前可见项。
func TestUIUXNavigationTransferHeaderDropdown(t *testing.T) {
	right := ui.NewSignalFunc([]string(nil), slices.Equal)
	items := []ant.TransferItem{{Key: "a", Label: "候选 A"}, {Key: "b", Label: "候选 B"}, {Key: "c", Label: "候选 C"}}
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Transfer(right, items)
	}, 560, 340)
	navFrames(tt)
	dl := ant.DefaultLocale()
	anchor := dl.TransferSelectMenu + " " + dl.TransferLeftTitle

	// 先选 A（状态=部分），反选后应为 B、C 选中（A 取消）。
	if err := tt.Click("候选 A"); err != nil {
		t.Fatalf("点击「候选 A」失败: %v", err)
	}
	navFrames(tt)
	if !tt.HasText("1/3 项") {
		t.Fatal("勾选 A 后计数应为「1/3 项」")
	}
	if err := tt.Hover(anchor); err != nil {
		t.Fatalf("悬停全选下拉箭头 %q 失败: %v", anchor, err)
	}
	navFrames(tt)
	if err := tt.Click(dl.TransferSelectInvert); err != nil {
		t.Fatalf("点击下拉「%s」失败: %v", dl.TransferSelectInvert, err)
	}
	navFrames(tt)
	if !tt.HasText("2/3 项") {
		t.Errorf("反选后应为 B、C 选中（计数「2/3 项」）；当前未显示该计数")
	}

	// 部分选中 → 菜单首项是「全选」，点击后全选 3 项。
	if err := tt.Hover(anchor); err != nil {
		t.Fatalf("再次悬停下拉箭头失败: %v", err)
	}
	navFrames(tt)
	if err := tt.Click(dl.TransferSelectAll); err != nil {
		t.Fatalf("点击下拉「%s」失败: %v", dl.TransferSelectAll, err)
	}
	navFrames(tt)
	if !tt.HasText("3/3 项") {
		t.Error("部分选中时点「全选」后应显示「3/3 项」")
	}

	// 全选 → 菜单首项变为「取消全选」，点击后清空勾选（计数回「3 项」）。
	if err := tt.Hover(anchor); err != nil {
		t.Fatalf("全选后悬停下拉箭头失败: %v", err)
	}
	navFrames(tt)
	if err := tt.Click(dl.TransferDeselectAll); err != nil {
		t.Fatalf("点击下拉「%s」失败: %v", dl.TransferDeselectAll, err)
	}
	navFrames(tt)
	if !tt.HasText("3 项") || tt.HasText("3/3 项") {
		t.Error("全选态点「取消全选」应清空勾选，计数回「3 项」")
	}
}

// TestUIUXNavigationTransferDisabledRow 锁定 Round 3 P2：TransferItem.Disabled
// 行仍显示但不可勾选 / 不可被全选、反选选中 / 不可移动；计数与全选框三态跳过它。
func TestUIUXNavigationTransferDisabledRow(t *testing.T) {
	right := ui.NewSignalFunc([]string(nil), slices.Equal)
	items := []ant.TransferItem{
		{Key: "a", Label: "候选 A"},
		{Key: "b", Label: "候选 B", Disabled: true},
		{Key: "c", Label: "候选 C"},
	}
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Transfer(right, items)
	}, 560, 340)
	navFrames(tt)
	dl := ant.DefaultLocale()
	all := dl.SelectAll + " " + dl.TransferLeftTitle

	// 点击禁用行不勾选（计数不变）。
	if err := tt.Click("候选 B"); err != nil {
		t.Fatalf("点击禁用行失败: %v", err)
	}
	navFrames(tt)
	if !tt.HasText("3 项") || tt.HasText("1/3 项") {
		t.Error("点击单条禁用行不应勾选任何项")
	}
	if n := navFindAccess(tt, "候选 B", ui.RoleButton); n == nil || n.States&2 == 0 {
		t.Errorf("禁用行应暴露 AccessDisabled：%+v", n)
	}

	// 表头全选只选 A、C（2/3），B 不勾。
	if err := tt.Click(all); err != nil {
		t.Fatalf("点击表头全选失败: %v", err)
	}
	navFrames(tt)
	if !tt.HasText("2/3 项") {
		t.Errorf("全选应跳过禁用行，只勾 A、C，计数「2/3 项」")
	}
	// antd checkStatus：启用项全选即 'all'（disabled 项不勾也算 all，不是 mixed）。
	if n := navFindAccess(tt, all, ui.RoleCheckBox); n == nil || n.States&navAccessChecked == 0 || n.States&navAccessMixed != 0 {
		t.Errorf("启用项全部勾选后全选框应为全选（checked，而非 mixed）：%+v", n)
	}
	// 移到右侧：只移动 A、C。
	if err := tt.Click(dl.TransferMoveRight); err != nil {
		t.Fatalf("点击「%s」失败: %v", dl.TransferMoveRight, err)
	}
	navFrames(tt)
	if got := right.Peek(); !slices.Equal(got, []string{"a", "c"}) {
		t.Errorf("移动后 right=%v，want [a c]（禁用 B 不移动）", got)
	}
	// 左侧只剩禁用 B：计数「1 项」，表头全选框禁用；右侧 A、C 全选框可用。
	if !tt.HasText("1 项") || !tt.HasText("2 项") {
		t.Error("移动后左右计数应为「1 项」/「2 项」")
	}
	if n := navFindAccess(tt, all, ui.RoleCheckBox); n == nil || n.States&2 == 0 {
		t.Errorf("只剩禁用项时左侧全选框应禁用：%+v", n)
	}
	rightAll := dl.SelectAll + " " + dl.TransferRightTitle
	if n := navFindAccess(tt, rightAll, ui.RoleCheckBox); n == nil || n.States&2 != 0 {
		t.Errorf("右侧有 2 个可用项，全选框不应禁用：%+v", n)
	}
}
