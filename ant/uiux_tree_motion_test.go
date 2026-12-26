package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func treeColorTestView(sel *ui.Signal[string]) func() {
	nodes := []ant.TreeNode{
		{Label: "研发中心", Key: "rd", Children: []ant.TreeNode{
			{Label: "前端组", Key: "fe"},
			{Label: "后端组", Key: "be"},
		}},
		{Label: "产品部", Key: "pm"},
	}
	return func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(380)).Children(func() {
			ant.Tree(nodes, ant.TreeDefaultExpand(), ant.TreeSelected(sel), ant.TreeOnSelect(func(string) {}))
		})
	}
}

// TestUIUXTreeHighlightColorTransitions：antd tree/style/index.js:285-301 的
// node-content-wrapper 声明 transition: all 200ms（hover 与 selected 背景）。
// Round54 起选中胶囊带 200ms EaseCSS Colors；Round129 把悬停底也从整行
// 收窄到标题胶囊（nodeHoverBg=colorFillTertiary=SurfaceHover #f5f5f5），
// 整行其余保持白。程序改选中（TreeSelected）旧/新胶囊背景同时淡出淡入。
func TestUIUXTreeHighlightColorTransitions(t *testing.T) {
	sel := ui.NewSignal("fe")
	tt := ui.NewTester(treeColorTestView(sel), 440, 260)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	item, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "后端组")
	if !ok {
		t.Fatal("找不到 后端组 TreeItem")
	}
	rowY := int(item.Bounds.Y + item.Bounds.H/2)
	rowPt := ui.Point{X: float32(item.Bounds.X) + 56, Y: float32(rowY)}
	farPt := ui.Point{X: float32(item.Bounds.X+item.Bounds.W) - 8, Y: float32(rowY)}
	pix := func(p ui.Point) uint32 { return uiuxPx(tt.Image(), p.X, p.Y) }
	before := pix(rowPt)
	if before == 0xf5f5f5 {
		t.Fatal("Tree 胶囊 hover 前已是 nodeHoverBg 底色")
	}
	if tt.FrameRequested() {
		t.Fatal("Tree 静止时不应请求帧")
	}

	// 标题胶囊 hover：白底→SurfaceHover 200ms；整行其他位置（胶囊外）保持白。
	tt.MoveTo(rowPt)
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Tree 胶囊悬停应启动 200ms 背景过渡并请求帧")
	}
	hover0 := pix(rowPt)
	if hover0 == before {
		t.Errorf("Tree 行悬停首帧应开始离开白色：before=%06x got=%06x", before, hover0)
	}
	var hs []uint32
	for i := 0; i < 12 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		hs = append(hs, pix(rowPt))
	}
	if tt.FrameRequested() {
		t.Fatal("Tree 行 hover 过渡超过预期帧仍未停稳")
	}
	hEnd := hs[len(hs)-1]
	if hEnd == before {
		t.Fatal("Tree 行 hover 终态应与初始白不同")
	}
	if hEnd != 0xf5f5f5 {
		t.Errorf("Tree 胶囊 hover 终态=%06x，want nodeHoverBg=controlItemBgHover #f5f5f5", hEnd)
	}
	if got := pix(farPt); got != 0xffffff {
		t.Errorf("Tree 胶囊 hover 终态把胶囊外整行染底：far=%06x，want 白底", got)
	}
	sawHoverMid := false
	for _, c := range append([]uint32{hover0}, hs...) {
		if c != before && c != hEnd {
			sawHoverMid = true
		}
	}
	if !sawHoverMid {
		t.Errorf("Tree 胶囊 hover 应经过中间色：before=%06x end=%06x samples=%06x", before, hEnd, hs)
	}
	// 指针移开并等回白。
	tt.MoveTo(ui.Point{X: 4, Y: 250})
	tt.Advance(400 * time.Millisecond)
	tt.Frame()

	// 选中胶囊：程序切 TreeSelected(fe→be)，旧/新胶囊同时走 200ms Colors。
	feText, ok := tt.Find("前端组")
	if !ok {
		t.Fatal("找不到前端组")
	}
	feCap := ui.Point{X: float32(item.Bounds.X) + 56, Y: float32(feText.Y + feText.H/2)}
	beCap := ui.Point{X: float32(item.Bounds.X) + 56, Y: float32(rowY)}
	oldSel, oldPlain := pix(feCap), pix(beCap)
	if oldSel == oldPlain {
		t.Fatalf("选中胶囊底应与未选中不同：selected=%06x plain=%06x", oldSel, oldPlain)
	}
	sel.Set("be")
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Tree 选中切换应启动 200ms 背景过渡并请求帧")
	}
	s0, p0 := pix(feCap), pix(beCap)
	if s0 == oldSel || s0 == oldPlain {
		t.Errorf("选中切换首帧旧胶囊应在选中底→透明之间：old=%06x got=%06x plain=%06x", oldSel, s0, oldPlain)
	}
	if p0 == oldPlain || p0 == oldSel {
		t.Errorf("选中切换首帧新胶囊应在透明→选中底之间：plain=%06x got=%06x selected=%06x", oldPlain, p0, oldSel)
	}
	var fs, bs []uint32
	for i := 0; i < 12 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		fs = append(fs, pix(feCap))
		bs = append(bs, pix(beCap))
	}
	if tt.FrameRequested() {
		t.Fatal("Tree 选中切换过渡超过预期帧仍未停稳")
	}
	if fs[len(fs)-1] != oldPlain {
		t.Errorf("旧选中胶囊应回到透明：got=%06x want=%06x", fs[len(fs)-1], oldPlain)
	}
	if bs[len(bs)-1] != oldSel {
		t.Errorf("新选中胶囊应到 SelectionBg：got=%06x want=%06x", bs[len(bs)-1], oldSel)
	}
	sawSelMid := false
	for i := range fs {
		if fs[i] != oldSel && fs[i] != oldPlain && bs[i] != oldSel && bs[i] != oldPlain {
			sawSelMid = true
		}
	}
	if !sawSelMid {
		t.Errorf("Tree 选中切换应经过中间色：old=%06x new=%06x fs=%06x bs=%06x", oldSel, oldPlain, fs, bs)
	}
}

// TestUIUXTreeSwitcherHoverColorTransition：antd tree/style/index.js:231 的
// switcher 声明 transition: all 300ms（其 hover:before 底 colorBgTextHover=
// colorFillSecondary #f0f0f0，与节点 nodeHoverBg=colorFillTertiary #f5f5f5
// 不同）。本库 switcher 的 hover 底色也在 Round 54 更正为 FillSecondary；其
// 基础 Style 挂 300ms EaseCSS Colors，进入/离开逐帧插值。
func TestUIUXTreeSwitcherHoverColorTransition(t *testing.T) {
	sel := ui.NewSignal("fe")
	tt := ui.NewTester(treeColorTestView(sel), 440, 260)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	root, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "研发中心")
	if !ok {
		t.Fatal("找不到 研发中心 TreeItem")
	}
	ry := int(root.Bounds.Y + root.Bounds.H/2)
	swPt := ui.Point{X: float32(root.Bounds.X) + 2, Y: float32(ry)}
	pix := func() uint32 { return uiuxPx(tt.Image(), swPt.X, swPt.Y) }
	before := pix()
	if tt.FrameRequested() {
		t.Fatal("Tree 静止时不应请求帧")
	}
	tt.MoveTo(swPt)
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Tree switcher 悬停应启动 300ms 背景过渡并请求帧")
	}
	var samples []uint32
	for i := 0; i < 16 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		samples = append(samples, pix())
	}
	if tt.FrameRequested() {
		t.Fatal("Tree switcher hover 过渡超过预期帧仍未停稳")
	}
	end := samples[len(samples)-1]
	if end == before {
		t.Fatal("Tree switcher hover 终态应改变背景")
	}
	if end != 0xf0f0f0 {
		t.Errorf("Tree switcher hover 终态=%06x，want colorBgTextHover #f0f0f0", end)
	}
	sawMid := false
	for _, c := range samples {
		if c != before && c != end {
			sawMid = true
		}
	}
	if !sawMid {
		t.Errorf("Tree switcher hover 应经过中间色：before=%06x end=%06x samples=%06x", before, end, samples)
	}
	// 移出：switcher 与整行 hover 都回白。
	tt.MoveTo(ui.Point{X: 4, Y: 250})
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if got := pix(); got != before {
		t.Errorf("指针移开后 switcher 应回到白色：got=%06x want=%06x", got, before)
	}
	if tt.FrameRequested() {
		t.Error("Tree switcher 过渡结束后仍请求帧")
	}
}
