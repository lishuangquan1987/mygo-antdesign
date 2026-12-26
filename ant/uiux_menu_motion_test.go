package ant_test

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// menuMotionProgress 用某通道的 base→mid→final 归一插值进度。颜色通道可以是
// 递增或递减，公式对两者一致。
func menuMotionProgress(base, mid, final uint8) float64 {
	return float64(int(mid)-int(base)) / float64(int(final)-int(base))
}

func menuMotionAbs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func menuMotionWant() float64 { return float64(internal.EaseCSS(0.32)) } // 96ms / 300ms

// menuTextMinGreen 返回文字区域内最深的 G 值（文字抗锯齿里最饱和的笔画）。
// 选中→未选中时文字从 Accent(偏蓝,G低) 过渡到正文色，最小值应随中间帧
// 单调变化；取最小值而非固定像素可避开汉字笔画差异。
func menuTextMinGreen(img *image.RGBA, r ui.Rect) int {
	min := 255
	for y := int(r.Y) + 8; y < int(r.Y+r.H)-8; y++ {
		for x := int(r.X) + 18; x < int(r.X)+90; x++ {
			if g := int(img.RGBAAt(x, y).G); g < min {
				min = g
			}
		}
	}
	return min
}

// TestUIUXSidebarMenuColorMotion：antd 6.7.2 menu item 的 border-color /
// background-color / 文字图标 color 是 300ms CSS ease（menu/style/index.js:
// 23-38,194-195）。此前本库 SidebarItem 的选中底色/文字与 hover 是硬切。
// 点击另一项后，新选中项与旧选中项同时向对方颜色 300ms 过渡。
//
// 帧计数：Tester.Click 自带一帧（16ms），之后每 Frame 再 16ms。点击后再
// 5 帧到96ms（t=.32，CSS ease→.552）；第18帧288ms仍 Animating，第19帧
// 304ms 应停。采样点是两条目左内边距内的纯背景，避开文字。
func TestUIUXSidebarMenuColorMotion(t *testing.T) {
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
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	inbox, okIn := tt.AccessByRole(ui.RoleMenuItem, "收件箱")
	sent, okSent := tt.AccessByRole(ui.RoleMenuItem, "已发送")
	if !okIn || !okSent {
		t.Fatal("未找到 Sidebar 两个菜单项")
	}
	newX, newY := int(sent.Bounds.X)+6, int(sent.Bounds.Y+sent.Bounds.H/2)
	oldX, oldY := int(inbox.Bounds.X)+6, int(inbox.Bounds.Y+inbox.Bounds.H/2)
	before := uiuxCopy(tt.Image())
	baseNew := before.RGBAAt(newX, newY)
	baseOld := before.RGBAAt(oldX, oldY)
	if baseNew == baseOld {
		t.Fatalf("初始选中/未选中项背景应不同: %v", baseNew)
	}
	if err := tt.Click("已发送"); err != nil {
		t.Fatalf("点击已发送失败: %v", err)
	}
	if !tt.Animating() {
		t.Fatal("切换 Sidebar 选中项后未开始颜色过渡")
	}
	for i := 0; i < 5; i++ {
		tt.Frame()
	}
	mid := uiuxCopy(tt.Image())
	midNew := mid.RGBAAt(newX, newY)
	midOld := mid.RGBAAt(oldX, oldY)
	for i := 0; i < 12; i++ {
		tt.Frame()
	}
	if !tt.Animating() {
		t.Error("Sidebar 切换 288ms 时应仍在 300ms 过渡中")
	}
	tt.Frame()
	if tt.Animating() {
		t.Error("Sidebar 切换 304ms 后仍在动画（不应超过 300ms）")
	}
	fin := uiuxCopy(tt.Image())
	finNew := fin.RGBAAt(newX, newY)
	finOld := fin.RGBAAt(oldX, oldY)
	want := menuMotionWant()
	gotNew := menuMotionProgress(baseNew.R, midNew.R, finNew.R)
	gotOld := menuMotionProgress(baseOld.R, midOld.R, finOld.R)
	t.Logf("Sidebar 96ms progress new=%.3f old=%.3f want CSS ease %.3f; new %v→%v→%v old %v→%v→%v",
		gotNew, gotOld, want, baseNew, midNew, finNew, baseOld, midOld, finOld)
	if menuMotionAbs(gotNew-want) > 0.05 || menuMotionAbs(gotOld-want) > 0.05 {
		t.Errorf("Sidebar 选中切换 96ms 进度 new=%.3f old=%.3f，want CSS ease %.3f（±.05）", gotNew, gotOld, want)
	}
	if finNew != baseOld || finOld != baseNew {
		t.Errorf("切换完成应互换视觉角色: new末=%v old初=%v; old末=%v new初=%v", finNew, baseOld, finOld, baseNew)
	}
	// 文字继承色也应随父级 300ms 过渡，而非只动画背景。
	g0, g1, g2 := menuTextMinGreen(before, inbox.Bounds), menuTextMinGreen(mid, inbox.Bounds), menuTextMinGreen(fin, inbox.Bounds)
	t.Logf("Sidebar 旧选中项文字 minG: base=%d mid=%d final=%d", g0, g1, g2)
	if g0 <= g1 || g1 <= g2 {
		t.Errorf("文字颜色未随选中切换平滑过渡: minG %d→%d→%d（应严格递减）", g0, g1, g2)
	}
	tt.Close()
}

// TestUIUXSidebarSectionHoverMotion：可折叠 SidebarSection 标题（antd SubMenu
// title）同样走 300ms CSS ease hover 浅底，并非只有叶子条目有动画。
func TestUIUXSidebarSectionHoverMotion(t *testing.T) {
	sel := ui.NewSignal("inbox")
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Row().Style(s.Height(220)).Children(func() {
			ant.Sidebar(sel, func() {
				ant.SidebarSection("高级设置", func() {
					ant.SidebarItem("inbox", "收件箱")
				}, ant.SidebarSectionCollapsible())
			})
		})
	}, 320, 260)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	head, ok := tt.AccessByRole(ui.RoleMenuItem, "高级设置")
	if !ok {
		t.Fatal("未找到可折叠 SidebarSection 标题")
	}
	px, py := int(head.Bounds.X)+6, int(head.Bounds.Y+head.Bounds.H/2)
	base := uiuxCopy(tt.Image()).RGBAAt(px, py)
	tt.MoveTo(head.Bounds.Center()) // 内含一帧
	if !tt.Animating() {
		t.Fatal("折叠分区标题 hover 未开始颜色过渡")
	}
	for i := 0; i < 5; i++ {
		tt.Frame()
	}
	mid := tt.Image().RGBAAt(px, py)
	for i := 0; i < 12; i++ {
		tt.Frame()
	}
	if !tt.Animating() {
		t.Error("折叠分区标题 hover 288ms 时应仍在过渡中")
	}
	tt.Frame()
	if tt.Animating() {
		t.Error("折叠分区标题 hover 304ms 后仍在动画")
	}
	fin := tt.Image().RGBAAt(px, py)
	if base == fin || mid == base || mid == fin {
		t.Errorf("折叠分区标题 hover 应有300ms中间色: base=%v mid=%v final=%v", base, mid, fin)
	}
	tt.Close()
}

// TestUIUXDropdownMenuColorMotion：Dropdown（及 BreadcrumbItem.Menu、Transfer
// 表头下拉共用的 dropdownMenu）的菜单项使用 antd dropdown/style/index.js:201-214
// 自己的 200ms CSS ease（Dropdown 把 Menu 的 prefixCls 换为 ant-dropdown-menu），
// 不是 antd Menu 的 300ms。验证普通项 hover 浅底、危险项 hover 实底红 + 白字
// 背景的中间帧；96ms 进度应精确到 CSS ease(.48)=.782。触发器打开浮层后先
// settle，再单独计 hover 的帧（200ms 过渡在 192ms 仍 Animating、208ms 停）。
func TestUIUXDropdownMenuColorMotion(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(380)).Children(func() {
			ant.Dropdown("更多操作", []ant.MenuItem{{Label: "编辑"}, {Label: "删除", Danger: true}})
		})
	}, 440, 360)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	btn, ok := uiuxSelAccessItem(tt, ui.RoleButton, "更多操作")
	if !ok {
		t.Fatal("未找到 Dropdown 触发器")
	}
	tt.MoveTo(btn.Bounds.Center())
	uiuxSelSettle(tt)
	if tt.Animating() || !tt.HasText("编辑") || !tt.HasText("删除") {
		t.Fatalf("Dropdown 浮层未稳定打开: animating=%v", tt.Animating())
	}
	edit, okEdit := uiuxSelAccessItem(tt, ui.RoleMenuItem, "编辑")
	del, okDel := uiuxSelAccessItem(tt, ui.RoleMenuItem, "删除")
	if !okEdit || !okDel {
		t.Fatal("未找到 Dropdown 菜单项")
	}
	ex, ey := int(edit.Bounds.X)+6, int(edit.Bounds.Y+edit.Bounds.H/2)
	dx, dy := int(del.Bounds.X)+6, int(del.Bounds.Y+del.Bounds.H/2)
	baseEdit := uiuxCopy(tt.Image()).RGBAAt(ex, ey)

	// 普通项：白底→colorFillTertiary 浅底。R 通道总差仅10，量化误差约±.05。
	tt.MoveTo(edit.Bounds.Center())
	if !tt.Animating() {
		t.Fatal("普通 Dropdown 项 hover 未开始颜色过渡")
	}
	for i := 0; i < 5; i++ {
		tt.Frame()
	}
	midEdit := tt.Image().RGBAAt(ex, ey)
	for i := 0; i < 6; i++ {
		tt.Frame()
	}
	if !tt.Animating() {
		t.Error("Dropdown 普通项 hover 192ms 时应仍在过渡中")
	}
	tt.Frame()
	if tt.Animating() {
		t.Error("Dropdown 普通项 hover 208ms 后仍在动画")
	}
	finEdit := tt.Image().RGBAAt(ex, ey)
	want := float64(internal.EaseCSS(96.0 / 200.0)) // 96ms / 200ms
	gotEdit := menuMotionProgress(baseEdit.R, midEdit.R, finEdit.R)
	t.Logf("Dropdown normal 96ms R progress=%.3f want %.3f; %v→%v→%v", gotEdit, want, baseEdit, midEdit, finEdit)
	if gotEdit < 0 || gotEdit > 1 || menuMotionAbs(gotEdit-want) > 0.09 {
		t.Errorf("Dropdown 普通项 96ms 进度=%.3f，want CSS ease %.3f（±.09，R 通道差仅10）", gotEdit, want)
	}

	// 危险项：白底→实心 Danger 红（文字变白）。用 G 通道（255→77），精度足够。
	baseDel := uiuxCopy(tt.Image()).RGBAAt(dx, dy)
	tt.MoveTo(del.Bounds.Center())
	if !tt.Animating() {
		t.Fatal("危险 Dropdown 项 hover 未开始颜色过渡")
	}
	for i := 0; i < 5; i++ {
		tt.Frame()
	}
	midDel := tt.Image().RGBAAt(dx, dy)
	for i := 0; i < 6; i++ {
		tt.Frame()
	}
	if !tt.Animating() {
		t.Error("Dropdown 危险项 hover 192ms 时应仍在过渡中")
	}
	tt.Frame()
	if tt.Animating() {
		t.Error("Dropdown 危险项 hover 208ms 后仍在动画")
	}
	finDel := tt.Image().RGBAAt(dx, dy)
	gotDel := menuMotionProgress(baseDel.G, midDel.G, finDel.G)
	t.Logf("Dropdown danger 96ms G progress=%.3f want %.3f; %v→%v→%v", gotDel, want, baseDel, midDel, finDel)
	if menuMotionAbs(gotDel-want) > 0.04 {
		t.Errorf("Dropdown 危险项 96ms G 通道进度=%.3f，want CSS ease %.3f（±.04）", gotDel, want)
	}

	// 按下态也使用同一 Colors Transition：危险项 hover 红→active 更深的红。
	tt.PressButton(del.Bounds.Center(), 0, 1)
	if !tt.Animating() {
		t.Fatal("Dropdown 危险项按下未开始颜色过渡")
	}
	for i := 0; i < 5; i++ {
		tt.Frame()
	}
	midPress := tt.Image().RGBAAt(dx, dy)
	for i := 0; i < 6; i++ {
		tt.Frame()
	}
	tt.Frame()
	if tt.Animating() {
		t.Error("Dropdown 危险项按下 208ms 后仍在动画")
	}
	press := tt.Image().RGBAAt(dx, dy)
	gotPress := menuMotionProgress(finDel.G, midPress.G, press.G)
	t.Logf("Dropdown danger pressed 96ms G progress=%.3f want %.3f; %v→%v→%v", gotPress, want, finDel, midPress, press)
	if finDel.G == press.G || menuMotionAbs(gotPress-want) > 0.09 {
		t.Errorf("Dropdown 危险项按下 96ms G 进度=%.3f，want CSS ease %.3f（±.09; hover=%v pressed=%v）", gotPress, want, finDel, press)
	}
	tt.ReleaseButton(del.Bounds.Center(), 0)
	tt.Frame()
	tt.Close()
}
