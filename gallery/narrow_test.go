package main

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	samples "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/extrademo"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/table"
)

// tableFirstTitle 返回 Table 页首张示例的卡片标题（"01. <Title>"）。不写死
// 示例标题：GALLERY_CAPTURE=1 时审计测试会先注册全部示例，首卡是「基础表格」；
// 只注册 table.Demo() 时用当前真实首卡，避免过期标题定位（原 "可排序表格"）。
func tableFirstTitle(t *testing.T) string {
	t.Helper()
	for _, p := range samples.Pages() {
		if p.Name == "Table" && len(p.Samples) > 0 {
			return fmt.Sprintf("01. %s", p.Samples[0].Title)
		}
	}
	t.Fatal("找不到 Table 页")
	return ""
}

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
// 改由顶栏汉堡按钮承载导航；亮暗切换收进顶栏。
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
	if g.selected.Peek() != "Button" {
		t.Errorf("导航未切页: selected=%q", g.selected.Peek())
	}
	if g.navOpen.Peek() {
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
		tt := ui.NewTester(g.View, float32(tc.w), 800)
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
	g.selected.Set("Transfer")
	tt := ui.NewTester(g.View, 390, 780)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	tt.Frame()
	st := g.previewScrollFor("Transfer", 0)
	if st == nil || st.MaxX() <= 0 {
		t.Fatalf("Transfer 预览应有横向滚动范围，MaxX=%v", st.MaxX())
	}
	item, ok := tt.Find("候选项 X")
	if !ok {
		t.Fatal("找不到预览内容「候选项 X」")
	}
	x, y := item.X+item.W/2, item.Y+item.H/2

	// 手指左右拖动：预览横向滚动。
	tt.FingerDown(ui.Point{X: x, Y: y})
	tt.Advance(16 * time.Millisecond)
	for dx := float32(4); dx <= 72; dx += 8 {
		tt.FingerMove(ui.Point{X: x - dx, Y: y})
		tt.Advance(16 * time.Millisecond)
	}
	tt.FingerUp(ui.Point{X: x - 72, Y: y})
	if st.X() <= 0 {
		t.Fatalf("横向拖动后预览未滚动：X=%v", st.X())
	}
	tt.Advance(3 * time.Second)
	tt.Frame()

	// 手指上下拖动：预览没有竖向滚动范围，页面滚动。
	page := g.scrollFor("Transfer")
	before := page.Y()
	tt.FingerDown(ui.Point{X: x, Y: y})
	tt.Advance(16 * time.Millisecond)
	for dy := float32(5); dy <= 90; dy += 10 {
		tt.FingerMove(ui.Point{X: x, Y: y - dy})
		tt.Advance(16 * time.Millisecond)
	}
	tt.FingerUp(ui.Point{X: x, Y: y - 90})
	if page.Y() <= before {
		t.Errorf("竖向拖动后页面未滚动：Y=%v（此前 %v）", page.Y(), before)
	}
}

// TestNarrowPreviewKeepsFullWidth 预览容器里靠 Grow 分配宽度的示例（表格）
// 仍按视口宽度排布，不因滚动容器的无界横轴被压窄。
func TestNarrowPreviewKeepsFullWidth(t *testing.T) {
	ensureDemoGroup("Table", table.Demo())
	g := newTestGallery()
	g.selected.Set("Table")
	tt := ui.NewTester(g.View, 390, 780)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	tt.Frame()
	// Table 页会因先注册了哪些分组而不同：extrademo 先注册时首卡是
	// 「可排序表格」（部门/人数两列）；table.Demo 也注册后首卡是「基础表格」
	// （姓名/部门/年龄三列）。两种形态都检查前两列表头是否被压窄。
	var first, second ui.Rect
	minGap := float32(0)
	have := false
	if a, okA := tt.Find("姓名"); okA {
		if b, okB := tt.Find("部门"); okB {
			first, second, minGap = a, b, 95 // 三列平分约 324px：相邻约 105px
			have = true
		}
	}
	if !have {
		if a, okA := tt.Find("部门"); okA {
			if b, okB := tt.Find("人数"); okB {
				first, second, minGap = a, b, 140 // 两列平分约 292px：相邻约 180px
				have = true
			}
		}
	}
	if !have {
		t.Fatal("找不到首张 Table 卡片的前两列表头")
	}
	if gap := second.X - first.X; gap < minGap {
		t.Errorf("表格在预览容器里被压窄：前两列表头间距 %.0fpx（应 ≥%.0f）", gap, minGap)
	}
}

// TestNarrowTouchTargets 窄屏触控目标尺寸（Apple HIG / Material 的 44px 标准，
// antd mobile 文档控件 36–44px）：
//   - 汉堡按钮 ≥44px；
//   - 工具条分段项（Large 档）≥36px；
//   - 品牌色色板 ≥36px；
//   - 卡片操作按钮（Middle 档）≥32px。
func TestNarrowTouchTargets(t *testing.T) {
	ensureDemoGroup("Table", table.Demo())
	g := newTestGallery()
	g.selected.Set("Table")
	tt := ui.NewTester(g.View, 390, 844)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	targets := map[string]float32{ // 朗读名 -> 最低高度
		"打开导航": 44,
		"小":    36,
		"中":    36,
		"大":    36,
		"复制代码": 32,
		"展开代码": 32,
	}
	seen := map[string]bool{}
	for _, a := range tt.AccessAll() {
		if min, ok := targets[a.Name]; ok && a.Bounds.H > 0 {
			seen[a.Name] = true
			if a.Bounds.H < min {
				t.Errorf("触控目标 %q 高度 %.0fpx，低于 %.0fpx", a.Name, a.Bounds.H, min)
			}
		}
	}
	for name := range targets {
		if !seen[name] {
			t.Errorf("触控目标 %q 未渲染", name)
		}
	}
	// 品牌色色板（朗读名含「品牌色」前缀）36px± 浮点容差。
	for _, a := range tt.AccessAll() {
		if strings.HasPrefix(a.Name, "品牌色·") && a.Bounds.H > 0 && a.Bounds.H < 35.5 {
			t.Errorf("品牌色色板 %q 高度 %.1fpx，低于 36px", a.Name, a.Bounds.H)
		}
	}
}

// TestNarrowTopBarThemeToggle 顶栏的亮暗切换（收进顶栏的分段控件）可用。
func TestNarrowTopBarThemeToggle(t *testing.T) {
	g := newTestGallery()
	tt := ui.NewTester(g.View, 390, 844)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if g.dark.Peek() {
		t.Fatal("初始应为亮色")
	}
	if err := tt.Click("暗"); err != nil {
		t.Fatalf("点击顶栏「暗」失败: %v", err)
	}
	tt.Frame()
	if !g.dark.Peek() {
		t.Error("顶栏亮暗切换未生效")
	}
	if err := tt.Click("亮"); err != nil {
		t.Fatalf("点击顶栏「亮」失败: %v", err)
	}
	tt.Frame()
	if g.dark.Peek() {
		t.Error("顶栏亮暗切换回亮色未生效")
	}
}

// TestNarrowToolsCompact 窄屏工具条为两行（尺寸+对比 / 品牌色），比原先的
// 每组一行少约 2 行；首张示例卡片比此前提前至少 40px 进入视野。
func TestNarrowToolsCompact(t *testing.T) {
	ensureDemoGroup("Table", table.Demo())
	g := newTestGallery()
	g.selected.Set("Table")
	tt := ui.NewTester(g.View, 390, 844)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	// 工具条标签的 y：尺寸与对比同一行（y 差 < 30），品牌色在下一行。
	size, ok1 := tt.Find("尺寸")
	compare, ok2 := tt.Find("对比")
	brand, ok3 := tt.Find("品牌色")
	if !ok1 || !ok2 || !ok3 {
		t.Fatal("找不到工具条标签")
	}
	if d := compare.Y - size.Y; d > 30 {
		t.Errorf("尺寸与对比应在同一行：y 差 %.0fpx", d)
	}
	if brand.Y <= compare.Y {
		t.Errorf("品牌色应在下一行：品牌色 y=%.0f 对比 y=%.0f", brand.Y, compare.Y)
	}
	// 首张卡片的标题 y 应早于工具条优化前（此前实测约 446px）。
	if title, ok := tt.Find(tableFirstTitle(t)); ok && title.Y > 420 {
		t.Errorf("首张卡片进入视野过晚：y=%.0fpx（应 <420）", title.Y)
	}
}

// TestNarrowPreviewMargins 窄屏收紧卡片内边距：标题区与预览区水平各 16px
// （桌面 32px）。以卡片标题文字起点为准（表格首列文字还带自身的单元格
// 内边距，不是 Gallery 的边距）。
func TestNarrowPreviewMargins(t *testing.T) {
	ensureDemoGroup("Table", table.Demo())
	g := newTestGallery()
	g.selected.Set("Table")
	tt := ui.NewTester(g.View, 390, 844)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	title, ok := tt.Find(tableFirstTitle(t))
	if !ok {
		t.Fatal("找不到首张卡片标题")
	}
	// 页面内边距 16 + 卡片边框 1 + 标题区内边距 16 ≈ 33px。
	if start := title.X; start > 34 {
		t.Errorf("卡片标题起点距左缘 %.0fpx，内边距未收紧（应 ≤34）", start)
	}
}

// TestApplyHashPage wasm 深链 / 浏览器返回键走的页名解析：合法页名生效、
// 未知页名回退总览、与当前页相同时不触发重绘（避免 hashchange 自触发死循环）。
func TestApplyHashPage(t *testing.T) {
	ensureDemoGroup("Table", table.Demo())
	g := newTestGallery()
	if g.selected.Peek() != homeName {
		t.Fatalf("初始应为总览，实际 %q", g.selected.Peek())
	}
	if changed := g.applyHashPage("Table"); !changed || g.selected.Peek() != "Table" {
		t.Fatalf("合法页名应生效：changed=%v selected=%q", changed, g.selected.Peek())
	}
	// 同一个页面再次应用：不重绘。
	if changed := g.applyHashPage("Table"); changed {
		t.Error("页面未变化时应返回 false（否则 hashchange 会自触发重绘）")
	}
	// 未知页名回退总览。
	if changed := g.applyHashPage("不存在的控件"); !changed || g.selected.Peek() != homeName {
		t.Errorf("未知页名应回退总览：changed=%v selected=%q", changed, g.selected.Peek())
	}
	// 空 hash 即总览。
	g.selected.Set("Table")
	if changed := g.applyHashPage(""); !changed || g.selected.Peek() != homeName {
		t.Errorf("空 hash 应回到总览：changed=%v selected=%q", changed, g.selected.Peek())
	}
}

// TestNarrowCompareTabsWrap 窄屏对比模式的示例页签：一行放不下时换行，
// 末尾页签不被卡片右缘裁切，仍可点选切换到对应示例。
func TestNarrowCompareTabsWrap(t *testing.T) {
	g := newTestGallery()
	g.selected.Set("Button")
	g.compare.Set(compareTheme)
	tt := ui.NewTester(g.View, 390, 780)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if err := tt.Click("自动插入空格"); err != nil {
		t.Fatalf("窄屏对比模式末尾页签不可点击（页签未换行）：%v", err)
	}
	tt.Frame()
	if !tt.HasText("12. 自动插入空格") {
		t.Errorf("点击末尾页签后未切换到对应示例（codeTab=%d）", g.codeTab.Peek())
	}
}
