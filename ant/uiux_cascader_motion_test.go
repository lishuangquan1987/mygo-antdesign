package ant_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// cascaderOptionPoint 返回选项行内 x≈55%、y 居中的纯背景采样点：避开左侧
// 标签文字与右侧箭头。
func cascaderOptionPoint(t *testing.T, tt *ui.Tester, label string) ui.Point {
	t.Helper()
	item, ok := uiuxSelAccessItem(tt, ui.RoleButton, label)
	if !ok {
		t.Fatalf("找不到 Cascader 选项 %q 的整行 bounds", label)
	}
	return ui.Point{
		X: float32(item.Bounds.X + item.Bounds.W*0.55),
		Y: float32(item.Bounds.Y + item.Bounds.H/2),
	}
}

// TestUIUXCascaderOptionHoverColorTransition：antd cascader/style/columns.js
// :56-68 的 menu-item 声明 transition: all 200ms（CSS 默认 ease）；本库此前
// 选项悬停背景（SurfaceHover）由状态样式硬切。现在候选项带 200ms EaseCSS 的
// Colors 过渡：移入时 白→hover 灰逐帧变化，移出时灰→白也平滑回来，之后停稳。
func TestUIUXCascaderOptionHoverColorTransition(t *testing.T) {
	region := ui.NewSignalFunc([]string(nil), slices.Equal)
	nodes := []ant.CascaderNode{
		{Label: "浙江", Children: []ant.CascaderNode{{Label: "杭州"}, {Label: "宁波"}}},
		{Label: "广东", Children: []ant.CascaderNode{{Label: "广州"}}},
		{Label: "四川", Children: []ant.CascaderNode{{Label: "成都"}}},
	}
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(380)).Children(func() {
			ant.Cascader(region, nodes, ant.Placeholder("请选择地区"))
		})
	}
	tt := ui.NewTester(view, 440, 440)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	trigger, ok := uiuxSelAccessItem(tt, ui.RolePopUpButton, "")
	if !ok {
		t.Fatal("找不到 Cascader 触发器")
	}
	tt.ClickAt(trigger.Bounds.Center())
	uiuxSelSettle(tt)
	pt := cascaderOptionPoint(t, tt, "广东")
	sample := func() uint32 { return uiuxPx(tt.Image(), pt.X, pt.Y) }
	before := sample()
	if tt.FrameRequested() {
		t.Fatal("Cascader 展开入场停稳后仍请求帧")
	}

	if err := tt.Hover("广东"); err != nil {
		t.Fatalf("悬停 Cascader 选项失败：%v", err)
	}
	if !tt.FrameRequested() {
		t.Fatal("Cascader 选项悬停应启动 200ms 背景过渡并请求帧")
	}
	hover0 := sample()
	if hover0 == before {
		t.Errorf("悬停首帧背景应开始离开白色：before=%06x got=%06x", before, hover0)
	}
	tt.Advance(32 * time.Millisecond)
	mid := sample()
	if mid == before || mid == hover0 {
		t.Errorf("悬停 32ms 背景应在白与 hover 灰之间继续插值：before=%06x hover0=%06x mid=%06x", before, hover0, mid)
	}
	if !tt.FrameRequested() {
		t.Error("Cascader 悬停背景过渡中途应继续请求帧")
	}
	tt.Advance(200 * time.Millisecond)
	hovered := sample()
	if hovered == before || hovered == mid {
		t.Errorf("悬停过渡结束后应到达稳定 hover 底色：before=%06x mid=%06x end=%06x", before, mid, hovered)
	}
	if tt.FrameRequested() {
		t.Error("Cascader 悬停背景过渡结束后仍请求帧")
	}

	// 移出选项：背景从 hover 灰平滑回白，而不是瞬切。
	tt.MoveTo(ui.Point{X: 4, Y: 4})
	if !tt.FrameRequested() {
		t.Fatal("指针移出 Cascader 选项应启动回白过渡")
	}
	off0 := sample()
	tt.Advance(32 * time.Millisecond)
	offMid := sample()
	if offMid == hovered || offMid == off0 {
		t.Errorf("移出 32ms 的背景应在 hover 灰与白之间：hovered=%06x off0=%06x mid=%06x", hovered, off0, offMid)
	}
	tt.Advance(200 * time.Millisecond)
	if got := sample(); got != before {
		t.Errorf("移出过渡结束后背景应回到初始白：got=%06x want=%06x", got, before)
	}
	if tt.FrameRequested() {
		t.Error("Cascader 移出背景过渡结束后仍请求帧")
	}
}

// TestUIUXCascaderActivePathColorTransition：键盘在同一列移动 active 时，
// antd 的同一 transition: all 200ms 会把旧项选中底淡出、新项淡入。此前
// ui.Dynamic 会随 idx 整列重建，节点保留不下来；本轮列改由 ui.For 按
// 「层级 + 父级下标前缀」keyed 保留，同列 active 走动态样式，旧/新选中底
// 同时 200ms 插值；跨列/下钻仍按前缀换列。
func TestUIUXCascaderActivePathColorTransition(t *testing.T) {
	path := ui.NewSignalFunc([]string(nil), slices.Equal)
	nodes := []ant.CascaderNode{
		{Label: "浙江", Children: []ant.CascaderNode{{Label: "杭州"}, {Label: "宁波"}}},
		{Label: "广东", Children: []ant.CascaderNode{{Label: "广州"}}},
		{Label: "四川", Children: []ant.CascaderNode{{Label: "成都"}}},
	}
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(380)).Children(func() {
			ant.Cascader(path, nodes, ant.Placeholder("请选择地区"))
		})
	}
	tt := ui.NewTester(view, 440, 440)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.Key(0, ui.KeyDown) // 打开并高亮首项浙江
	uiuxSelSettle(tt)
	if tt.FrameRequested() {
		t.Fatal("Cascader 键盘打开入场停稳后仍请求帧")
	}
	zhe, guang := cascaderOptionPoint(t, tt, "浙江"), cascaderOptionPoint(t, tt, "广东")
	sample := func(p ui.Point) uint32 { return uiuxPx(tt.Image(), p.X, p.Y) }
	active, plain := sample(zhe), sample(guang)
	if active == plain {
		t.Fatalf("浙江高亮底与广东普通底应不同：active=%06x plain=%06x", active, plain)
	}

	// ↓：浙江→广东（同列 active 移动，列节点保留）。
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Cascader 键盘移动 active 应启动 200ms 背景过渡并请求帧")
	}
	z0, g0 := sample(zhe), sample(guang)
	if z0 == active || z0 == plain {
		t.Errorf("按键后旧项选中底应进入过渡中间态：start=%06x got=%06x end=%06x", active, z0, plain)
	}
	if g0 == plain || g0 == active {
		t.Errorf("按键后新项应有选中底但仍在过渡：start=%06x got=%06x end=%06x", plain, g0, active)
	}
	tt.Advance(32 * time.Millisecond)
	zm, gm := sample(zhe), sample(guang)
	if zm == active || zm == plain || zm == z0 {
		t.Errorf("再 32ms 后旧项应在选中底→普通底之间继续插值：active=%06x prev=%06x mid=%06x plain=%06x", active, z0, zm, plain)
	}
	if gm == plain || gm == active || gm == g0 {
		t.Errorf("再 32ms 后新项应在普通底→选中底之间继续插值：plain=%06x prev=%06x mid=%06x active=%06x", plain, g0, gm, active)
	}
	if !tt.FrameRequested() {
		t.Error("Cascader active 过渡中途应继续请求帧")
	}
	tt.Advance(200 * time.Millisecond)
	if got := sample(zhe); got != plain {
		t.Errorf("过渡结束旧项应完全回到普通底：got=%06x want=%06x", got, plain)
	}
	if got := sample(guang); got != active {
		t.Errorf("过渡结束新项应到达选中底：got=%06x want=%06x", got, active)
	}
	if tt.FrameRequested() {
		t.Error("Cascader active 过渡结束后仍请求帧")
	}
}
