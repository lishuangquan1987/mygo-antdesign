package ant_test

import (
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXTreeSwitcherArrowRotation：antd tree/style/index.js:18-24 的
// switcher-icon svg 声明 transition: transform 300ms（缺省 CSS ease）；折叠时
// :252-254 把同一枚向下图标 rotate(-90deg)。本库此前用 ui.Dynamic 在 Right/
// Down 两个图标间硬换。现改为常驻 Right 图标：折叠 0°、展开 90°，Pose 300ms
// EaseCSS；保留静态字形（折叠与旧 Right 一致，展开为 Right 旋转 90°）。
func TestUIUXTreeSwitcherArrowRotation(t *testing.T) {
	open := ui.NewSet("rd")
	sel := ui.NewSignal("fe")
	nodes := []ant.TreeNode{
		{Label: "研发中心", Key: "rd", Children: []ant.TreeNode{
			{Label: "前端组", Key: "fe"},
			{Label: "后端组", Key: "be"},
		}},
		{Label: "产品部", Key: "pm"},
	}
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(380)).Children(func() {
			ant.Tree(nodes,
				ant.TreeExpanded(open),
				ant.TreeSelected(sel),
				ant.TreeOnSelect(func(string) {}))
		})
	}, 440, 260)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	root, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "研发中心")
	if !ok {
		t.Fatal("找不到 研发中心 TreeItem")
	}
	// 整个 switcher 槽（行最左 24px），避开标题与行底。
	rect := image.Rect(int(root.Bounds.X), int(root.Bounds.Y),
		int(root.Bounds.X)+24, int(root.Bounds.Y+root.Bounds.H))
	initial := uiuxCopy(tt.Image())
	if tt.FrameRequested() {
		t.Fatal("Tree 静止时不应请求帧")
	}

	// 展开 → 折叠：旋转 90° → 0°，300ms。
	open.Toggle("rd")
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Tree 点 switcher 折叠应启动箭头旋转 300ms 过渡并请求帧")
	}
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	mid := uiuxCopy(tt.Image())
	if !tt.FrameRequested() {
		t.Fatal("折叠 100ms 后箭头旋转应尚未结束")
	}
	if motionDiffRect(initial, mid, rect) == 0 {
		t.Error("折叠中途箭头区域仍与初始相同（旋转未开始）")
	}
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	collapsed := uiuxCopy(tt.Image())
	if tt.FrameRequested() {
		t.Fatal("Tree 箭头折叠旋转超过 300ms 仍未停稳")
	}
	if motionDiffRect(mid, collapsed, rect) == 0 {
		t.Error("折叠中途箭头已与最终帧相同（箭头没有 300ms 旋转过渡）")
	}
	if motionDiffRect(initial, collapsed, rect) == 0 {
		t.Error("折叠完成后箭头区域与初始展开态相同（未旋转到 0°）")
	}

	// 折叠 → 展开：0° → 90°，同样 300ms，最终像素回到初始。
	open.Toggle("rd")
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Tree 点 switcher 展开应启动箭头旋转 300ms 过渡并请求帧")
	}
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	expandMid := uiuxCopy(tt.Image())
	if !tt.FrameRequested() {
		t.Fatal("展开 100ms 后箭头旋转应尚未结束")
	}
	if motionDiffRect(collapsed, expandMid, rect) == 0 {
		t.Error("展开中途箭头区域仍与折叠终态相同（旋转未开始）")
	}
	if motionDiffRect(initial, expandMid, rect) == 0 {
		t.Error("展开中途箭头区域已与初始展开态相同（没有 300ms 旋转过渡）")
	}
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("Tree 箭头展开旋转超过 300ms 仍未停稳")
	}
	if motionDiffRect(initial, tt.Image(), rect) != 0 {
		t.Error("展开完成后箭头没有逐像素回到初始 90° 状态")
	}
}
