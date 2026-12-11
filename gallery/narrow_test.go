package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	samples "github.com/lishuangquan1987/mygo-antdesign/samples"
	"github.com/lishuangquan1987/mygo-antdesign/samples/extrademo"
	"github.com/lishuangquan1987/mygo-antdesign/samples/table"
)

// ensureDemoGroup 注册示例分组 d，除非控件页 page 已经存在：其他 gallery
// 测试可能只注册了 button 分组，而 Register 对重复分组 panic。
func ensureDemoGroup(page string, d samples.WidgetDemo) {
	for _, p := range samples.Pages() {
		if p.Name == page {
			return
		}
	}
	samples.Register(d)
}

// TestNarrowLayout wasm 窄屏（手机 / 窄浏览器窗口）不渲染固定侧栏，
// 改由顶栏汉堡按钮承载导航。
func TestNarrowLayout(t *testing.T) {
	g := newTestGallery()
	tt := ui.NewTester(g.View, 390, 780)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.HasText("打开导航") {
		t.Fatal("窄屏未渲染汉堡导航按钮")
	}
	if tt.HasText("Ant Design · MyGo 原生 UI") {
		t.Fatal("窄屏不应渲染固定侧栏搜索框")
	}
	if !tt.HasText("组件总览") {
		t.Fatal("窄屏总览页标题丢失")
	}
}

// TestNarrowDrawerNavigation 点汉堡→抽屉渲染侧栏→点导航项切页→抽屉自动关闭。
func TestNarrowDrawerNavigation(t *testing.T) {
	g := newTestGallery()
	tt := ui.NewTester(g.View, 390, 780)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if err := tt.Click("打开导航"); err != nil {
		t.Fatalf("点击导航按钮失败: %v", err)
	}
	tt.Frame()
	// 等抽屉滑入动画结束（面板从右缘外进入）。
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("控件导航") || !tt.HasText("Ant Design · MyGo 原生 UI") {
		t.Fatal("抽屉未渲染复用侧栏内容")
	}
	if err := tt.Click("Button"); err != nil {
		t.Fatalf("点击抽屉导航项失败: %v", err)
	}
	tt.Frame()
	if g.selected != "Button" {
		t.Errorf("导航未切页: selected=%q", g.selected)
	}
	if g.navOpen {
		t.Error("点导航项后抽屉应自动关闭")
	}
	if tt.HasText("Ant Design · MyGo 原生 UI") {
		t.Error("抽屉关闭后侧栏内容不应残留")
	}
}

// TestWideLayoutUnchanged 桌面 / 宽窗口保持原固定侧栏布局（像素基线不变）。
func TestWideLayoutUnchanged(t *testing.T) {
	g := newTestGallery()
	tt := ui.NewTester(g.View, 1280, 800)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if tt.HasText("打开导航") {
		t.Error("宽屏不应渲染汉堡导航按钮")
	}
	if !tt.HasText("Ant Design · MyGo 原生 UI") {
		t.Error("宽屏固定侧栏搜索框丢失")
	}
}

// TestNarrowBreakpoint 断点边界：767 窄屏，768 宽屏（antd md）。
func TestNarrowBreakpoint(t *testing.T) {
	for _, tc := range []struct {
		w       int
		wantNav bool
	}{
		{767, true},
		{768, false},
	} {
		g := newTestGallery()
		tt := ui.NewTester(g.View, tc.w, 800)
		tt.Frame()
		if got := tt.HasText("打开导航"); got != tc.wantNav {
			t.Errorf("宽度 %d: 汉堡按钮=%v，期望 %v", tc.w, got, tc.wantNav)
		}
	}
}

// TestNarrowPreviewScrolls 窄屏下超出屏宽的示例（Transfer 双栏）放进双向
// 滚动容器：有横向滚动范围，手指左右拖动可看到被遮住的部分；竖向拖动不被
// 预览吃掉，仍滚动页面。
func TestNarrowPreviewScrolls(t *testing.T) {
	ensureDemoGroup("Transfer", extrademo.Demo())
	g := newTestGallery()
	g.selected = "Transfer"
	tt := ui.NewTester(g.View, 390, 780)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	tt.Frame()
	st := g.previewScrollFor("Transfer", 0)
	if st == nil || st.MaxX <= 0 {
		t.Fatalf("Transfer 预览应有横向滚动范围，MaxX=%v", st.MaxX)
	}
	item, ok := tt.Find("候选项 X")
	if !ok {
		t.Fatal("找不到预览内容「候选项 X」")
	}
	x, y := item.X+item.W/2, item.Y+item.H/2

	// 手指左右拖动：预览横向滚动。
	tt.FingerDown(x, y)
	tt.Advance(16 * time.Millisecond)
	for dx := float32(4); dx <= 72; dx += 8 {
		tt.FingerMove(x-dx, y)
		tt.Advance(16 * time.Millisecond)
	}
	tt.FingerUp(x-72, y)
	if st.X <= 0 {
		t.Fatalf("横向拖动后预览未滚动：X=%v", st.X)
	}
	tt.Advance(3 * time.Second)
	tt.Frame()

	// 手指上下拖动：预览没有竖向滚动范围，页面滚动。
	page := g.scrollFor("Transfer")
	before := page.Y
	tt.FingerDown(x, y)
	tt.Advance(16 * time.Millisecond)
	for dy := float32(5); dy <= 90; dy += 10 {
		tt.FingerMove(x, y-dy)
		tt.Advance(16 * time.Millisecond)
	}
	tt.FingerUp(x, y-90)
	if page.Y <= before {
		t.Errorf("竖向拖动后页面未滚动：Y=%v（此前 %v）", page.Y, before)
	}
}

// TestNarrowPreviewKeepsFullWidth 预览容器里靠 Grow 分配宽度的示例（表格）
// 仍按视口宽度排布，不因滚动容器的无界横轴被压窄。
func TestNarrowPreviewKeepsFullWidth(t *testing.T) {
	ensureDemoGroup("Table", table.Demo())
	g := newTestGallery()
	g.selected = "Table"
	tt := ui.NewTester(g.View, 390, 780)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	tt.Frame()
	name, ok1 := tt.Find("部门")
	dept, ok2 := tt.Find("人数")
	if !ok1 || !ok2 {
		t.Fatal("找不到表头「部门」「人数」")
	}
	// 两列平分约 292px 的预览宽度时相邻表头相距约 180px；被压成内容宽时只有约 78px。
	if gap := dept.X - name.X; gap < 140 {
		t.Errorf("表格在预览容器里被压窄：表头间距 %.0fpx", gap)
	}
}
