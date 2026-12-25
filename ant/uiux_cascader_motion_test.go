package ant_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXCascaderOptionHoverColorTransition：antd cascader/style/columns.js
// :56-68 的 menu-item 声明 transition: all 200ms（CSS 默认 ease）；本库此前
// 选项悬停背景（SurfaceHover）由状态样式硬切。现在候选项带 200ms EaseCSS 的
// Colors 过渡：移入时 白→hover 灰逐帧变化，移出时灰→白也平滑回来，之后停稳。
//
// 注意：键盘移动当前路径 active 时会由 ui.Dynamic 重建整列节点，该路径的
// active 背景仍即时切换（见 docs/20 §54.4 边界）。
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
	option, ok := uiuxSelAccessItem(tt, ui.RoleButton, "广东")
	if !ok {
		t.Fatal("展开后找不到「广东」选项")
	}
	// 行内 x≈55%、y 居中：避开左侧标签与右侧箭头，取纯背景像素。
	pt := ui.Point{
		X: float32(option.Bounds.X + option.Bounds.W*0.55),
		Y: float32(option.Bounds.Y + option.Bounds.H/2),
	}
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
