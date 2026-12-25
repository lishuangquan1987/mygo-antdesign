package main

import (
	"bytes"
	"image"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	s "github.com/egoist/mygo/style"
	samples "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/alldemos"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/button"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/display"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/extrademo"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/ide"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/table"
)

// Round 1 修复的回归测试：壳层（搜索空态 / 对比度 / 工具条 / 对比 / 键盘 /
// 色板 a11y / 导航语义 / 折叠搜索 / 卡片 GC-01/03/07）。仅测试，不联网。

func r1Find(tt *ui.Tester, name string) (ui.AccessInfo, bool) {
	for _, a := range tt.AccessAll() {
		if a.Name == name && a.Bounds.W > 0 && a.Bounds.H > 0 {
			return a, true
		}
	}
	return ui.AccessInfo{}, false
}

func r1AllVisible(tt *ui.Tester, name string) []ui.AccessInfo {
	var out []ui.AccessInfo
	for _, a := range tt.AccessAll() {
		if a.Name == name && a.Bounds.W > 0 && a.Bounds.H > 0 {
			out = append(out, a)
		}
	}
	return out
}

func r1Focused(tt *ui.Tester) (ui.AccessInfo, bool) {
	for _, a := range tt.AccessAll() {
		if a.Focused {
			return a, true
		}
	}
	return ui.AccessInfo{}, false
}

func r1HasAny(tt *ui.Tester, sub string) bool {
	for _, a := range tt.AccessAll() {
		if a.Bounds.W > 0 && a.Bounds.H > 0 && strings.Contains(a.Name, sub) {
			return true
		}
	}
	return false
}

func r1RectOverlap(a, b ui.AccessInfo) bool {
	ax2, ay2 := a.Bounds.X+a.Bounds.W, a.Bounds.Y+a.Bounds.H
	bx2, by2 := b.Bounds.X+b.Bounds.W, b.Bounds.Y+b.Bounds.H
	return a.Bounds.X < bx2 && b.Bounds.X < ax2 && a.Bounds.Y < by2 && b.Bounds.Y < ay2
}

func r1New(t *testing.T, w, h float32) (*Gallery, *ui.Tester) {
	t.Helper()
	ensureDemoGroup("Button", button.Demo())
	g := newTestGallery()
	g.selected.Set("Button")
	tt := ui.NewTester(g.View, w, h)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	return g, tt
}

// ---------- SH-P1-01 / T-03：搜索无结果的页头 ----------

func TestR1SearchEmptyNeutralHeader(t *testing.T) {
	ensureDemoGroup("Button", button.Demo())
	for _, tc := range []struct {
		w, h   float32
		narrow bool
	}{{1280, 800, false}, {390, 780, true}} {
		g, tt := r1New(t, tc.w, tc.h)
		tt.Frame()
		g.query.Set("zzzz-no-such")
		tt.Frame()
		tt.Frame()
		for _, bad := range []string{"Gallery", "gallery/main.go", "samples.Register", "组件总览 / /"} {
			if r1HasAny(tt, bad) {
				t.Errorf("%dx%d 搜索空态仍出现开发者占位 %q", int(tc.w), int(tc.h), bad)
			}
		}
		if !tt.HasText("搜索结果") {
			t.Errorf("%dx%d 搜索空态缺少中性标题「搜索结果」", int(tc.w), int(tc.h))
		}
		if !tt.HasText("搜索") || !tt.HasText("组件总览") {
			t.Errorf("%dx%d 搜索空态面包屑应含「组件总览」与末级「搜索」", int(tc.w), int(tc.h))
		}
		if !tt.HasText("未找到匹配的控件，试试其他关键词") {
			t.Errorf("%dx%d 搜索空态缺少 Empty 提示", int(tc.w), int(tc.h))
		}
		if tc.narrow {
			// 顶栏 + 页头标题都应是「搜索结果」（≥2 个可见节点），旧页名不再出现。
			if n := len(r1AllVisible(tt, "搜索结果")); n < 2 {
				t.Errorf("390 搜索空态可见「搜索结果」节点=%d，顶栏/页头未保持一致", n)
			}
			for _, a := range tt.AccessAll() {
				if a.Name == "按钮" && a.Bounds.Y < 48 && a.Bounds.W > 0 {
					t.Errorf("390 搜索空态顶栏仍显示旧页名「按钮」")
				}
			}
		}
		// 空态的「清空搜索条件」按钮：可点并返回原页。
		if err := tt.Click("清空搜索条件"); err != nil {
			t.Fatalf("%dx%d 点击清空搜索条件失败: %v", int(tc.w), int(tc.h), err)
		}
		tt.Frame()
		tt.Frame()
		if g.query.Peek() != "" {
			t.Errorf("%dx%d 清空搜索条件后 query=%q", int(tc.w), int(tc.h), g.query.Peek())
		}
		if !tt.HasText("基础用法") {
			t.Errorf("%dx%d 清空搜索后未回到 Button 页", int(tc.w), int(tc.h))
		}
	}
}

// ---------- SH-P1-02：选中项文字对比度 ----------

func TestR1SelectionTextContrast(t *testing.T) {
	brands := []string{"#1677ff", "#7c3aed", "#13c2c2", "#eb2f96"}
	for _, dark := range []bool{false, true} {
		for _, hx := range brands {
			accent := s.Hex(hx)
			bg := accent.Mix(s.RGB(255, 255, 255), 0.9)
			if dark {
				bg = accent.Mix(s.RGB(0, 0, 0), 0.88)
			}
			out := boostContrast(accent, bg, dark)
			if got := contrastRatio(out, bg); got < 4.5 {
				t.Errorf("dark=%v brand=%s 选中文字对比度 %.2f < 4.5（bg=%v text=%v）", dark, hx, got, bg, out)
			}
		}
	}
	// antd 默认主色的实际起点：亮 Active #0958d9 on #e6f4ff、暗 Hover #3c89e8 on #15325b。
	if got := contrastRatio(boostContrast(s.Hex("#0958d9"), s.Hex("#e6f4ff"), false), s.Hex("#e6f4ff")); got < 4.5 {
		t.Errorf("默认蓝亮色选中文字对比度 %.2f < 4.5", got)
	}
	if got := contrastRatio(boostContrast(s.Hex("#3c89e8"), s.Hex("#15325b"), true), s.Hex("#15325b")); got < 4.5 {
		t.Errorf("默认蓝暗色选中文字对比度 %.2f < 4.5", got)
	}
	// 暗色结果应仍是蓝色系（不是纯白）：色相保持的粗检（B > R）。
	if out := boostContrast(s.Hex("#3c89e8"), s.Hex("#15325b"), true); out.B <= out.R {
		t.Errorf("暗色提阶丢掉了主色色相: %v", out)
	}
}

// ---------- T-01：769–960 / 大尺寸工具条不截断 ----------

func TestR1ToolbarLabelsVisibleAtNarrowOrLarge(t *testing.T) {
	ensureDemoGroup("Button", button.Demo())
	for _, tc := range []struct {
		w, h float32
		sz   gallerySize
	}{{769, 800, sizeMedium}, {769, 800, sizeLarge}, {840, 800, sizeLarge}, {900, 600, sizeLarge}, {960, 800, sizeLarge}, {960, 640, sizeMedium}} {
		g := newTestGallery()
		g.selected.Set("Button")
		g.size.Set(tc.sz)
		tt := ui.NewTester(g.View, tc.w, tc.h)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		for _, label := range []string{"主题", "尺寸", "对比", "品牌色"} {
			found := false
			for _, a := range tt.AccessAll() {
				if a.Name == label && a.Bounds.W > 0 && a.Bounds.H > 0 {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("%dx%d size=%d 工具条标签 %q 不可见/被省略", int(tc.w), int(tc.h), tc.sz, label)
			}
		}
		if tc.w == 960 && tc.sz == sizeLarge {
			// 大尺寸侧栏封顶 280（原 320），内容区可多留 40px；标题 x=280+20。
			var title ui.AccessInfo
			ok := false
			for _, a := range tt.AccessAll() {
				if a.Name == "Button" && a.Bounds.W > 0 && a.Bounds.H >= 24 {
					title, ok = a, true
					break
				}
			}
			if !ok {
				t.Fatal("960 大尺寸找不到页标题 Button")
			}
			if title.Bounds.X > 320 {
				t.Errorf("960 大尺寸侧栏仍过宽（标题 x=%.0f，应 ≤320）", title.Bounds.X)
			}
		}
	}
}

// ---------- T-02：密度对比在尺寸小/大时仍真 standard/compact ----------

func TestR1DensityCompareTruthfulForAllSizes(t *testing.T) {
	ensureDemoGroup("Button", button.Demo())
	for _, sz := range []gallerySize{sizeSmall, sizeMedium, sizeLarge} {
		g := newTestGallery()
		g.selected.Set("Button")
		g.compare.Set(compareDensity)
		g.size.Set(sz)
		tt := ui.NewTester(g.View, 1280, 1000)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		tt.Frame()
		for _, label := range []string{"标准密度", "紧凑密度"} {
			if _, ok := r1Find(tt, label); !ok {
				t.Errorf("size=%d 缺少对比栏目标签 %q", sz, label)
			}
		}
		saves := r1AllVisible(tt, "保存")
		if len(saves) < 2 {
			t.Fatalf("size=%d 两栏的「保存」按钮数量=%d（应 ≥2）", sz, len(saves))
		}
		a, b := saves[0], saves[1]
		if a.Bounds.Y > b.Bounds.Y {
			a, b = b, a
		}
		if !(a.Bounds.H > b.Bounds.H) {
			t.Errorf("size=%d 标准/紧凑两栏按钮高度相同或颠倒: standard=%.1f compact=%.1f（密度对比失真）", sz, a.Bounds.H, b.Bounds.H)
		}
		// 真正 standard=32 / compact=24，不受全局尺寸影响。
		if a.Bounds.H < 30 || a.Bounds.H > 34 || b.Bounds.H < 22 || b.Bounds.H > 26 {
			t.Errorf("size=%d 两栏高度应约为 standard 32 / compact 24，实际 %.1f / %.1f", sz, a.Bounds.H, b.Bounds.H)
		}
	}
}

// ---------- T-04：skip link 到示例内容 ----------

func TestR1SkipLinkReachesFirstContentAction(t *testing.T) {
	_, tt := r1New(t, 1280, 800)
	tt.Frame()
	tt.ClickAt(ui.Point{X: 10, Y: 10}) // 清焦点（点击空白）
	tt.Frame()
	// 先移除任何已有焦点：点击页面空白；然后 Tab 一次应落在 skip link。
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	f, ok := r1Focused(tt)
	if !ok {
		t.Fatal("Tab 1 后没有焦点")
	}
	if f.Name != "跳到示例内容" {
		t.Fatalf("第一个 Tab 站应是「跳到示例内容」，实际 %q（x=%.0f y=%.0f）", f.Name, f.Bounds.X, f.Bounds.Y)
	}
	if err := tt.Click("跳到示例内容"); err != nil {
		// 可见文字即「跳到示例内容」；若 Find 走坐标，直接点聚焦元素中心。
		tt.ClickAt(ui.Point{X: f.Bounds.X + f.Bounds.W/2, Y: f.Bounds.Y + f.Bounds.H/2})
	}
	tt.Frame()
	tt.Frame()
	f, ok = r1Focused(tt)
	if !ok {
		t.Fatal("激活跳到示例内容后没有焦点")
	}
	if f.Name != "复制代码" {
		t.Errorf("跳到示例内容后焦点应在首卡「复制代码」，实际 %q", f.Name)
	}
	if f.Bounds.X < 256 || f.Bounds.Y < 185 {
		t.Errorf("焦点仍在侧栏/页头（x=%.0f y=%.0f），未到内容区", f.Bounds.X, f.Bounds.Y)
	}
	// 再 Tab 进下一步操作（展开代码），确认为正常的前向 Tab 顺序。
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if f2, ok := r1Focused(tt); !ok || f2.Name != "展开代码" {
		t.Errorf("跳转后 Tab 应到「展开代码」，实际 %q (focused=%v)", f2.Name, ok)
	}
}

// ---------- T-05：品牌色色板 a11y / 白勾对比度 / hover ----------

func TestR1BrandSwatchSemanticsInkAndHover(t *testing.T) {
	_, tt := r1New(t, 1280, 800)
	tt.Frame()
	active, ok := r1Find(tt, "品牌色·拂晓蓝")
	if !ok {
		t.Fatal("找不到默认选中的品牌色色块")
	}
	if !active.Checked {
		t.Error("默认选中的品牌色「拂晓蓝」未暴露 Checked 状态")
	}
	if other, ok := r1Find(tt, "品牌色·酱紫"); ok && other.Checked {
		t.Error("未选中的品牌色「酱紫」不应 Checked")
	}
	// 亮色块的勾用深色；蓝 / 紫 / 洋红保持白勾；所有组合 ≥3:1。
	for _, hx := range []string{"#1677ff", "#7c3aed", "#13c2c2", "#eb2f96"} {
		if got := contrastRatio(swatchInk(s.Hex(hx)), s.Hex(hx)); got < 3 {
			t.Errorf("%s 上的对勾对比度 %.2f < 3", hx, got)
		}
	}
	if swatchInk(s.Hex("#13c2c2")).R > 100 {
		t.Error("青柠 #13c2c2 应使用深色对勾，而不是白勾")
	}
	// 点击青柠（坐标点击：色块没有可见文字）。
	cyanNode, ok := r1Find(tt, "品牌色·青柠")
	if !ok {
		t.Fatal("找不到品牌色·青柠")
	}
	tt.ClickAt(ui.Point{X: cyanNode.Bounds.X + cyanNode.Bounds.W/2, Y: cyanNode.Bounds.Y + cyanNode.Bounds.H/2})
	tt.Frame()
	tt.Frame()
	cyan, ok := r1Find(tt, "品牌色·青柠")
	if !ok || !cyan.Checked {
		t.Error("点击青柠后其 Checked 状态未更新")
	}
	if a, ok := r1Find(tt, "品牌色·拂晓蓝"); ok && a.Checked {
		t.Error("点击青柠后拂晓蓝仍为 Checked")
	}
	// hover 反馈：指针从刚点的青柠移到酱紫后，帧字节应发生变化。
	before := encodeFrame(t, tt)
	purple, ok := r1Find(tt, "品牌色·酱紫")
	if !ok {
		t.Fatal("找不到品牌色·酱紫")
	}
	tt.MoveTo(ui.Point{X: purple.Bounds.X + purple.Bounds.W/2, Y: purple.Bounds.Y + purple.Bounds.H/2})
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	after := encodeFrame(t, tt)
	if bytes.Equal(before, after) {
		t.Error("品牌色 hover 后画面无变化（无 hover 反馈）")
	}
}

// ---------- T-09：当前页 / 分类展开语义 ----------

func TestR1NavCurrentAndCategoryExpandedSemantics(t *testing.T) {
	_, tt := r1New(t, 1280, 800)
	tt.Frame()
	tt.Frame()
	// 当前页 Button 的侧栏项带 aria-current；其它项没有。
	sel := false
	for _, a := range tt.AccessAll() {
		if a.Bounds.X >= 256 || a.Bounds.W <= 0 {
			continue
		}
		if a.Name == "按钮 Button" {
			if a.Current != ui.CurrentPage {
				t.Errorf("当前页「按钮 Button」Current=%v，应为 CurrentPage", a.Current)
			}
			sel = true
		}
		if a.Name == "组件总览" && a.Current == ui.CurrentPage {
			t.Error("非当前页「组件总览」不应带 CurrentPage")
		}
	}
	if !sel {
		t.Fatal("找不到侧栏当前页项")
	}
	// 分类头 Expanded：默认展开=true；点击折叠后=false；再点恢复 true。
	var cat ui.AccessInfo
	for _, a := range tt.AccessAll() {
		if a.Bounds.X < 256 && a.Bounds.W > 0 && strings.HasPrefix(a.Name, "通用 ") {
			cat = a
			break
		}
	}
	if cat.Name == "" {
		t.Fatal("找不到「通用 N」分类头")
	}
	if !cat.Expanded {
		t.Error("默认展开的分类头应 Expanded=true")
	}
	tt.ClickAt(ui.Point{X: cat.Bounds.X + cat.Bounds.W/2, Y: cat.Bounds.Y + cat.Bounds.H/2})
	tt.Frame()
	tt.Frame()
	cat2 := ui.AccessInfo{}
	for _, a := range tt.AccessAll() {
		if a.Bounds.X < 256 && a.Bounds.W > 0 && strings.HasPrefix(a.Name, "通用 ") {
			cat2 = a
			break
		}
	}
	if cat2.Name == "" || cat2.Expanded {
		t.Errorf("点击折叠后分类头应 Expanded=false（name=%q）", cat2.Name)
	}
	tt.ClickAt(ui.Point{X: cat2.Bounds.X + cat2.Bounds.W/2, Y: cat2.Bounds.Y + cat2.Bounds.H/2})
	tt.Frame()
	tt.Frame()
	expanded := false
	for _, a := range tt.AccessAll() {
		if a.Bounds.X < 256 && a.Bounds.W > 0 && strings.HasPrefix(a.Name, "通用 ") {
			expanded = a.Expanded
		}
	}
	if !expanded {
		t.Error("再次点击后分类头应恢复 Expanded=true")
	}
}

// ---------- SH-P2-01 / T-08：折叠后搜索仍显示命中 ----------

func TestR1FoldedCategorySearchStillShowsHits(t *testing.T) {
	g, tt := r1New(t, 1280, 800)
	tt.Frame()
	g.collapsed.Add(samples.CatGeneral)
	tt.Frame()
	tt.Frame()
	if _, ok := r1Find(tt, "按钮 Button"); ok {
		// 仍可能是其它页的搜索结果，但此处初始 query=""，Button 必须被折叠隐藏。
		// 只检查侧栏（x<256）。
		if a, ok2 := r1Find(tt, "按钮 Button"); ok2 && a.Bounds.X < 256 {
			t.Error("折叠「通用」后初始应隐藏按钮 Button")
		}
	}
	g.query.Set("Button")
	tt.Frame()
	tt.Frame()
	sideFound := false
	for _, a := range tt.AccessAll() {
		if a.Name == "按钮 Button" && a.Bounds.X < 256 && a.Bounds.W > 0 && a.Bounds.H > 0 {
			sideFound = true
		}
	}
	if !sideFound {
		t.Error("搜索 Button 时，折叠分类中的命中项仍被隐藏")
	}
	// 搜索期间分类头应显示为展开（箭头向下/语义 expanded）。
	for _, a := range tt.AccessAll() {
		if a.Bounds.X < 256 && a.Bounds.W > 0 && strings.HasPrefix(a.Name, "通用 ") && !a.Expanded {
			t.Errorf("搜索结果中「%s」仍显示折叠（Expanded=false）", a.Name)
		}
	}
	// 清空后恢复用户原来的折叠集合与隐藏状态。
	g.query.Set("")
	tt.Frame()
	tt.Frame()
	for _, a := range tt.AccessAll() {
		if a.Name == "按钮 Button" && a.Bounds.X < 256 && a.Bounds.W > 0 && a.Bounds.H > 0 {
			t.Error("清空搜索后折叠状态未恢复，按钮 Button 仍显示")
		}
	}
	for _, a := range tt.AccessAll() {
		if a.Bounds.X < 256 && a.Bounds.W > 0 && strings.HasPrefix(a.Name, "通用 ") && a.Expanded {
			t.Errorf("清空搜索后「%s」应恢复折叠（Expanded=false）", a.Name)
		}
	}
}

// ---------- GC-01：FloatButton 页 footer 右侧避让 ----------

func TestR1FooterAvoidsFixedFloatButton(t *testing.T) {
	// FloatButton 页聚合了多个分组：固定 BackTop 的「回到顶部」示例来自 display 组。
	// ensureDemoGroup 在 page 已存在时会跳过，这里按示例标题补注册，保证固定浮钮
	// 真的在这页（layout 组的内联 FloatButton 不产生固定浮层）。
	hasBackTop := func() bool {
		for _, p := range samples.Pages() {
			if p.Name != "FloatButton" {
				continue
			}
			for _, smp := range p.Samples {
				if smp.Title == "回到顶部" {
					return true
				}
			}
		}
		return false
	}
	if !hasBackTop() {
		samples.Register(display.Demo())
	}
	if !hasBackTop() {
		t.Fatal("前置失败：FloatButton 页没有「回到顶部」固定浮钮示例")
	}
	g := newTestGallery()
	g.selected.Set("FloatButton")
	tt := ui.NewTester(g.View, 1280, 800)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if !pageHasOverlay("FloatButton") {
		t.Fatal("前置失败：pageHasOverlay(FloatButton) 应为 true")
	}
	st := g.scrollFor("FloatButton")
	if st == nil {
		t.Fatal("FloatButton 页无滚动状态")
	}
	// 审计探针在 scroll=200 时测得旧 footer 的「展开代码」与固定浮钮相交。
	st.ScrollTo(0, 200)
	tt.Frame()
	tt.Frame()
	back, ok := r1Find(tt, "回到顶部")
	if !ok {
		// 兜底：固定浮钮可能以其它朗读名出现，找最靠右下且尺寸 ~40 的按钮。
		for _, a := range tt.AccessAll() {
			if a.Bounds.W >= 36 && a.Bounds.W <= 48 && a.Bounds.H >= 36 && a.Bounds.H <= 48 && a.Bounds.X > 1100 && a.Bounds.Y > 650 {
				back, ok = a, true
				break
			}
		}
	}
	if !ok {
		t.Fatal("找不到固定「回到顶部」浮钮")
	}
	checked := 0
	for _, a := range tt.AccessAll() {
		if a.Name != "展开代码" && a.Name != "复制代码" {
			continue
		}
		if a.Bounds.W <= 0 || a.Bounds.H <= 0 {
			continue
		}
		checked++
		if r1RectOverlap(back, a) {
			t.Errorf("footer 操作 %q 与固定浮钮相交：action=(%.0f,%.0f,%.0f,%.0f) back=(%.0f,%.0f,%.0f,%.0f)",
				a.Name, a.Bounds.X, a.Bounds.Y, a.Bounds.W, a.Bounds.H, back.Bounds.X, back.Bounds.Y, back.Bounds.W, back.Bounds.H)
		}
	}
	if checked == 0 {
		t.Fatal("scroll=200 时没有可见的 footer 操作可检查")
	}
}

// ---------- GC-03：展开长代码后「收起代码」仍在首屏 ----------

func TestR1ExpandedCodeCollapseReachable(t *testing.T) {
	ensureDemoGroup("Button", button.Demo())
	ensureDemoGroup("IDE 风格", ide.Demo())
	for _, page := range []string{"Button", "IDE 风格"} {
		g := newTestGallery()
		g.selected.Set(page)
		g.expanded.Add(sampleKey(page, 0))
		tt := ui.NewTester(g.View, 1280, 800)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		tt.Frame()
		btn, ok := r1Find(tt, "收起代码")
		if !ok {
			t.Fatalf("%s：展开后找不到「收起代码」", page)
		}
		if btn.Bounds.Y+btn.Bounds.H > 800 {
			t.Errorf("%s：展开后「收起代码」落在首屏外 y=%.0f..%.0f（应 ≤800）", page, btn.Bounds.Y, btn.Bounds.Y+btn.Bounds.H)
		}
		if n := len(r1AllVisible(tt, "收起代码")); n != 1 {
			t.Errorf("%s：展开后可见「收起代码」应有且仅有 1 个，实际 %d", page, n)
		}
		if err := tt.Click("收起代码"); err != nil {
			t.Fatalf("%s：点击收起代码失败: %v", page, err)
		}
		tt.Frame()
		tt.Frame()
		if tt.HasText("收起代码") {
			t.Errorf("%s：点击后「收起代码」仍存在", page)
		}
		if !tt.HasText("展开代码") {
			t.Errorf("%s：收起后未恢复「展开代码」", page)
		}
		if g.expanded.Has(sampleKey(page, 0)) {
			t.Errorf("%s：点击收起后 expanded 集合未删除首卡 key", page)
		}
	}
}

// ---------- GC-07：暗色代码区外框与编辑器同底色 ----------

func r1RGB(im image.Image, x, y int) [3]uint8 {
	r, g, b, _ := im.At(x, y).RGBA()
	return [3]uint8{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8)}
}

func TestR1DarkCodePanelBackgroundMatchesEditor(t *testing.T) {
	ensureDemoGroup("Button", button.Demo())
	g := newTestGallery()
	g.dark.Set(true)
	g.selected.Set("Button")
	g.expanded.Add(sampleKey("Button", 0))
	tt := ui.NewTester(g.View, 1280, 800)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	tt.Frame()
	btn, ok := r1Find(tt, "收起代码")
	if !ok {
		t.Fatal("暗色展开后找不到「收起代码」")
	}
	im := tt.Image()
	if im == nil {
		t.Fatal("无渲染帧")
	}
	// 代码区外框（左侧 24px 内边距的空白）应 = 编辑器底色（暗色 #141414 = 20,20,20）。
	outer := r1RGB(im, 290, int(btn.Bounds.Y+btn.Bounds.H/2))
	// 编辑器内取一列主导色（避开文字）：x=1200 的 120 行。
	counts := map[[3]uint8]int{}
	y0 := int(btn.Bounds.Y+btn.Bounds.H) + 24
	for y := y0; y < y0+120 && y < 800; y++ {
		counts[r1RGB(im, 1200, y)]++
	}
	var dom [3]uint8
	best := -1
	for c, n := range counts {
		if n > best {
			best = n
			dom = c
		}
	}
	if dom != outer {
		t.Errorf("暗色代码区外框色 %v 与编辑器底色主导色 %v 不一致（应有同一 #141414）", outer, dom)
	}
	if outer[0] < 15 || outer[1] < 15 || outer[2] < 15 {
		t.Errorf("暗色代码区外框仍是纯黑 %v（应为容器色 #141414）", outer)
	}
}

// ---------- Round 3 P2 清零回归 ----------

func r3Find(tt *ui.Tester, pred func(ui.AccessInfo) bool) (ui.AccessInfo, bool) {
	for _, a := range tt.AccessAll() {
		if a.Bounds.W > 0 && a.Bounds.H > 0 && pred(a) {
			return a, true
		}
	}
	return ui.AccessInfo{}, false
}

// r3EnsureAllDemos 把尚未注册的示例分组补齐。测试进程里前面的用例可能
// 只注册了 Button/Table，而 registerAllDemos() 见已有注册就提前返回。
func r3EnsureAllDemos() {
	have := map[string]bool{}
	for _, d := range samples.All() {
		have[d.Name] = true
	}
	for _, d := range alldemos.All() {
		if !have[d.Name] {
			samples.Register(d)
		}
	}
}

// T-06 / T-07：390 顶栏亮/暗 Large 36 高并垂直居中（容器约 40、中心 24）；
// 清空搜索 ≥36（抽屉）/ ≥24（桌面）；色板 ≥36；卡片操作 ≥32。
func TestR3TopbarTouchTargetsAndSearchClear(t *testing.T) {
	ensureDemoGroup("Button", button.Demo())
	g := newTestGallery()
	g.selected.Set("Button")
	tt := ui.NewTester(g.View, 390, 844)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	for _, label := range []string{"亮", "暗"} {
		item, ok := r3Find(tt, func(a ui.AccessInfo) bool { return a.Name == label && a.Bounds.Y < 60 })
		if !ok {
			t.Fatalf("顶栏找不到 %q 分段项", label)
		}
		if item.Bounds.H < 36 {
			t.Errorf("顶栏 %q 项高 %.1f < 36（触控目标）", label, item.Bounds.H)
		}
		if cy := item.Bounds.Y + item.Bounds.H/2; math.Abs(float64(cy-24)) > 1.5 {
			t.Errorf("顶栏 %q 中心 y=%.1f，应约 24（48 高顶栏居中）", label, cy)
		}
	}
	containerOK := false
	for _, a := range tt.AccessAll() {
		if a.Bounds.Y < 20 && a.Bounds.W >= 60 && a.Bounds.W <= 160 && a.Bounds.H >= 38 && a.Bounds.H <= 42 {
			if math.Abs(float64(a.Bounds.Y+a.Bounds.H/2-24)) <= 1.5 {
				containerOK = true
			}
		}
	}
	if !containerOK {
		t.Error("顶栏亮/暗分段容器应约 40 高并垂直居中（中心 y≈24）")
	}
	for _, name := range []string{"品牌色·拂晓蓝", "品牌色·酱紫", "品牌色·青柠", "品牌色·洋红"} {
		a, ok := r1Find(tt, name)
		if !ok {
			t.Fatalf("390 找不到色块 %q", name)
		}
		if a.Bounds.W < 35.95 || a.Bounds.H < 35.95 {
			t.Errorf("390 色块 %q %.2f×%.2f < 36", name, a.Bounds.W, a.Bounds.H)
		}
	}
	for _, name := range []string{"复制代码", "展开代码"} {
		a, ok := r1Find(tt, name)
		if !ok {
			t.Fatalf("390 找不到首个卡片操作 %q", name)
		}
		if a.Bounds.H < 32 {
			t.Errorf("390 卡片操作 %q 高 %.1f < 32", name, a.Bounds.H)
		}
	}
	// 打开抽屉并输入：清空搜索命中区 ≥36。
	g.query.Set("Button")
	g.navOpen.Set(true)
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	clr, ok := r1Find(tt, "清空搜索")
	if !ok {
		t.Fatal("390 抽屉找不到清空搜索")
	}
	if clr.Bounds.W < 36 || clr.Bounds.H < 36 {
		t.Errorf("390 清空搜索命中区 %.1f×%.1f < 36", clr.Bounds.W, clr.Bounds.H)
	}
	// 桌面 24×24。
	g2 := newTestGallery()
	g2.selected.Set("Button")
	g2.query.Set("Button")
	t2 := ui.NewTester(g2.View, 1280, 800)
	t2.SetLocale("zh-Hans")
	t2.Frame()
	t2.Frame()
	clr2, ok := r1Find(t2, "清空搜索")
	if !ok {
		t.Fatal("1280 找不到清空搜索")
	}
	if clr2.Bounds.W < 24 || clr2.Bounds.H < 24 {
		t.Errorf("1280 清空搜索命中区 %.1f×%.1f < 24", clr2.Bounds.W, clr2.Bounds.H)
	}
}

// T-01/T-11 的 769×800 中尺寸工具条：所有控件在内容盒
// [sidebar+gutter, window-gutter] 内（旧实现「密度」x=728..778 越界）；
// 主题 / 尺寸 / 对比每组三段 y 相同（整组换行，不拆组）。
func TestR3ToolbarFitsContentBoxAt769Medium(t *testing.T) {
	_, tt := r1New(t, 769, 800)
	tt.Frame()
	tt.Frame()
	const side, gutter, winW = float32(256), float32(24), float32(769)
	lo, hi := side+gutter-0.5, winW-gutter+0.5
	groups := map[string][]string{
		"主题": {"亮", "暗"},
		"尺寸": {"小", "中", "大"},
		"对比": {"单栏", "亮暗", "密度"},
	}
	all := []string{"亮", "暗", "小", "中", "大", "单栏", "亮暗", "密度",
		"品牌色·拂晓蓝", "品牌色·酱紫", "品牌色·青柠", "品牌色·洋红"}
	found := map[string]ui.AccessInfo{}
	for _, name := range all {
		a, ok := r3Find(tt, func(a ui.AccessInfo) bool { return a.Name == name && a.Bounds.X >= 200 && a.Bounds.Y < 320 })
		if !ok {
			t.Fatalf("769×800 工具条找不到 %q", name)
		}
		found[name] = a
		if a.Bounds.X < lo {
			t.Errorf("769×800 %q 左缘 x=%.1f < 内容左缘 %.1f", name, a.Bounds.X, lo)
		}
		if r := a.Bounds.X + a.Bounds.W; r > hi {
			t.Errorf("769×800 %q 右缘 x=%.1f > 内容右缘 %.1f（越界 %.1f）", name, r, hi, r-hi)
		}
	}
	for gn, items := range groups {
		y := found[items[0]].Bounds.Y
		for _, it := range items[1:] {
			if dy := found[it].Bounds.Y - y; dy < -0.5 || dy > 0.5 {
				t.Errorf("769×800 %s 组被拆行：%q y=%.1f vs %q y=%.1f", gn, items[0], y, it, found[it].Bounds.Y)
			}
		}
	}
	// 四色色块与品牌色标签同一行、均在盒内（上面已逐项查边界）。
	if by := found["品牌色·拂晓蓝"].Bounds.Y; by < found["亮"].Bounds.Y {
		t.Errorf("769×800 品牌色行 y=%.1f 不应在主题行 y=%.1f 之上", by, found["亮"].Bounds.Y)
	}
}

// SH-P2-04：抽屉从深页打开时品牌与搜索仍在首屏；选中项在目录内可见。
func TestR3DrawerDeepPageKeepsBrandAndSearch(t *testing.T) {
	ensureDemoGroup("Table", table.Demo())
	g := newTestGallery()
	g.selected.Set("Table")
	tt := ui.NewTester(g.View, 390, 780)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	g.navOpen.Set(true)
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	for _, name := range []string{"Ant Design · MyGo 原生 UI", "搜索控件 / 分类", "搜索控件"} {
		if _, ok := r1Find(tt, name); !ok {
			t.Errorf("390 深页抽屉首屏看不到 %q（品牌/搜索被滚走）", name)
		}
	}
}

// SH-P2-05/06 + SH-P2-09：gutter 统一（首页/控件页 24）；面包屑祖先可点、末级正文色；
// 非 ASCII 页名（IDE 风格）只显示一个中文名。
func TestR3BreadcrumbLinksGutterAndIDEName(t *testing.T) {
	r3EnsureAllDemos()
	g, tt := r1New(t, 1280, 800)
	tt.Frame()
	tt.Frame()
	heading, ok := r3Find(tt, func(a ui.AccessInfo) bool { return a.Name == "Button" && a.Bounds.X >= 256 && a.Bounds.H >= 24 })
	if !ok {
		t.Fatal("找不到页标题 Button")
	}
	cardTitle, ok := r1Find(tt, "01. 基础用法")
	if !ok {
		t.Fatal("找不到首卡标题")
	}
	// 卡片外框 = 标题 - 1px 边框 - 32px 内边距；页头与卡片左缘应对齐。
	if gap := heading.Bounds.X - (cardTitle.Bounds.X - 33); math.Abs(float64(gap)) > 1 {
		t.Errorf("页头 x=%.1f 与卡片外框左缘 x=%.1f 未对齐（差 %.1f）", heading.Bounds.X, cardTitle.Bounds.X-33, gap)
	}
	// 面包屑祖先「组件总览」可点 → 回总览。
	homeCrumb, ok := r3Find(tt, func(a ui.AccessInfo) bool { return a.Name == homeName && a.Bounds.X >= 256 && a.Bounds.Y < 40 })
	if !ok {
		t.Fatal("找不到可点的面包屑「组件总览」")
	}
	tt.ClickAt(ui.Point{X: homeCrumb.Bounds.X + homeCrumb.Bounds.W/2, Y: homeCrumb.Bounds.Y + homeCrumb.Bounds.H/2})
	tt.Frame()
	tt.Frame()
	if g.selected.Peek() != homeName {
		t.Fatalf("点面包屑组件总览后 selected=%q，应回总览", g.selected.Peek())
	}
	// 总览与控件页 gutter 统一：总览标题 x 与首张卡片 x 一致。
	homeTitle, ok := r3Find(tt, func(a ui.AccessInfo) bool { return a.Name == homeName && a.Bounds.X >= 256 && a.Bounds.H >= 24 })
	if !ok {
		t.Fatal("回到总览后找不到标题")
	}
	homeCard, ok := r3Find(tt, func(a ui.AccessInfo) bool {
		return a.Role == ui.RoleButton && a.Bounds.X >= 256 && a.Bounds.W >= 150 && a.Bounds.H >= 72
	})
	if !ok {
		t.Fatal("总览找不到首张卡片按钮 Button")
	}
	if math.Abs(float64(homeTitle.Bounds.X-homeCard.Bounds.X)) > 1 {
		t.Errorf("总览标题 x=%.1f 与卡片 x=%.1f 不一致", homeTitle.Bounds.X, homeCard.Bounds.X)
	}
	// 回到 Button 页点分类面包屑「通用」→ 总览按该分类过滤。
	g.selected.Set("Button")
	tt.Frame()
	tt.Frame()
	catCrumb, ok := r3Find(tt, func(a ui.AccessInfo) bool { return a.Name == "通用" && a.Bounds.X >= 256 && a.Bounds.Y < 40 })
	if !ok {
		t.Fatal("找不到可点的面包屑「通用」")
	}
	tt.ClickAt(ui.Point{X: catCrumb.Bounds.X + catCrumb.Bounds.W/2, Y: catCrumb.Bounds.Y + catCrumb.Bounds.H/2})
	tt.Frame()
	tt.Frame()
	if g.selected.Peek() != homeName || g.query.Peek() != "通用" {
		t.Errorf("点分类面包屑后 selected=%q query=%q，应为 home/通用", g.selected.Peek(), g.query.Peek())
	}
	// SH-P2-09：非 ASCII 页名（IDE 风格→IDE 布局示例）只显示一个中文名：
	// 侧栏导航与总览卡片都不再拼「IDE 布局示例 IDE 风格」。
	// （IDE 示例页本身由 samples 域负责，当前其 demo 有动态 Hover panic，
	// 故这里只验证总览/侧栏的显示名；标题在同一 pageHeading 路径上。）
	ensureDemoGroup("IDE 风格", ide.Demo())
	if isASCIIPageName("IDE 风格") || pageHeading("IDE 风格") != "IDE 布局示例" {
		t.Errorf("pageHeading(IDE 风格)=%q（应只显示中文名「IDE 布局示例」）", pageHeading("IDE 风格"))
	}
	g.selected.Set(homeName)
	g.query.Set("")
	tt.Frame()
	tt.Frame()
	// IDE 卡片在「其他」分类靠下：滚到总览底部再找（AccessAll 只含可视节点；
	// 全量注册时首页很长，初始 MaxY 可能尚未算好，故直接滚到出现为止）。
	// 卡片可访问名带「MyGo」角标后缀（「IDE 布局示例 MyGo」），用包含匹配。
	ideCard := func() bool {
		_, ok := r3Find(tt, func(a ui.AccessInfo) bool {
			return strings.Contains(a.Name, "IDE 布局示例") && a.Bounds.W > 0 && a.Bounds.H > 0
		})
		return ok
	}
	for i := 0; i < 120 && !ideCard(); i++ {
		tt.Scroll(ui.Point{X: 700, Y: 400}, 0, 2000)
		tt.Frame()
	}
	if r1HasAny(tt, "IDE 风格") {
		t.Error("总览/侧栏仍出现近义重复的「IDE 风格」副标题")
	}
	if !ideCard() {
		t.Error("滚到总览底部后仍未找到「IDE 布局示例」卡片")
	}
	// 真正渲染 IDE 页：页头应只显示单一标题「IDE 布局示例」，不拼接中文页名。
	g.selected.Set("IDE 风格")
	tt.Frame()
	tt.Frame()
	if r1HasAny(tt, "IDE 风格 IDE 布局示例") {
		t.Error("IDE 页头仍是「IDE 风格 IDE 布局示例」双语近义重复")
	}
	if h, ok := r3Find(tt, func(a ui.AccessInfo) bool {
		return a.Name == "IDE 布局示例" && a.Bounds.X >= 256 && a.Bounds.H >= 24
	}); !ok || h.Bounds.Y > 100 {
		t.Errorf("IDE 页头未以单一标题「IDE 布局示例」渲染（ok=%v）", ok)
	}
}

// SH-P2-02：搜索自动跳页后清空搜索应回到原页；主动点选（含导航）后不回跳。
func TestR3SearchClearRestoresOriginUnlessManuallyPicked(t *testing.T) {
	ensureDemoGroup("Table", table.Demo())
	g, tt := r1New(t, 1280, 800)
	tt.Frame()
	g.query.Set("列定义")
	tt.Frame()
	tt.Frame()
	if g.selected.Peek() != "Table" {
		t.Fatalf("搜索 列定义 应跳到 Table，实际 %q", g.selected.Peek())
	}
	g.query.Set("")
	tt.Frame()
	tt.Frame()
	if g.selected.Peek() != "Button" {
		t.Errorf("清空搜索应回到搜索前的 Button 页，实际 %q", g.selected.Peek())
	}
	// 主动点选：搜索 Button 保持本页 → 点侧栏「组件总览」→ 清空后停在新页。
	g.query.Set("Button")
	tt.Frame()
	tt.Frame()
	homeNav, ok := r3Find(tt, func(a ui.AccessInfo) bool { return a.Name == homeName && a.Bounds.X < 256 })
	if !ok {
		t.Fatal("找不到侧栏组件总览")
	}
	tt.ClickAt(ui.Point{X: homeNav.Bounds.X + homeNav.Bounds.W/2, Y: homeNav.Bounds.Y + homeNav.Bounds.H/2})
	tt.Frame()
	tt.Frame()
	if g.selected.Peek() != homeName {
		t.Fatalf("点侧栏组件总览后 selected=%q", g.selected.Peek())
	}
	g.query.Set("")
	tt.Frame()
	tt.Frame()
	if g.selected.Peek() != homeName {
		t.Errorf("主动导航后清空搜索不应回跳，实际 %q", g.selected.Peek())
	}
}

// 侧栏翻页滚动：已可见的相邻页不移动目录；深页才最小滚动并保持选中项可见。
func TestR3NavScrollIsMinimalForVisibleItems(t *testing.T) {
	r3EnsureAllDemos() // 目录够长，Table 才会落在首屏之外
	g, tt := r1New(t, 1280, 800)
	tt.Frame()
	tt.Frame()
	if y := g.navScroll.Y(); y != 0 {
		t.Fatalf("初始目录滚动 Y=%.1f，应为 0", y)
	}
	g.selected.Set("Theme")
	tt.Frame()
	tt.Frame()
	if y := g.navScroll.Y(); y != 0 {
		t.Errorf("切到已可见的 Theme 时目录被移动：Y=%.1f（旧 Center 行为）", y)
	}
	g.selected.Set("Table")
	tt.Frame()
	tt.Frame()
	if y := g.navScroll.Y(); y <= 0 {
		t.Errorf("切到深页 Table 后目录应滚动到选中项，Y=%.1f", y)
	}
	if _, ok := r3Find(tt, func(a ui.AccessInfo) bool { return a.Name == "表格 Table" && a.Bounds.X < 256 && a.Bounds.H >= 30 }); !ok {
		t.Error("切到 Table 后侧栏选中项不可见")
	}
}

// T-05b：桌面 hover 每个色块 ≥600ms 出现「名称 #HEX」且不裁切；390 当前色常显名称/HEX。
func TestR3BrandTooltipAndMobileVisibleName(t *testing.T) {
	_, tt := r1New(t, 1280, 800)
	tt.Frame()
	tt.Frame()
	for _, bc := range brandColors {
		sw, ok := r1Find(tt, "品牌色·"+bc.name)
		if !ok {
			t.Fatalf("找不到色块 %q", bc.name)
		}
		tt.MoveTo(ui.Point{X: sw.Bounds.X + sw.Bounds.W/2, Y: sw.Bounds.Y + sw.Bounds.H/2})
		tt.Advance(750 * time.Millisecond)
		tt.Frame()
		want := bc.name + " " + bc.hex
		if !tt.HasText(want) {
			t.Errorf("hover %q ≥750ms 未出现 Tooltip %q", bc.name, want)
			continue
		}
		r, ok := tt.Find(want)
		if !ok {
			t.Errorf("Tooltip %q 找不到文本边界", want)
			continue
		}
		if r.X < 0 || r.Y < 0 || r.X+r.W > 1280 || r.Y+r.H > 800 {
			t.Errorf("Tooltip %q 被窗口裁切：x=%.0f y=%.0f w=%.0f h=%.0f", want, r.X, r.Y, r.W, r.H)
		}
	}
	// 390：无 hover，当前色名称/HEX 常显；切到青柠后更新且 Checked 保留。
	ensureDemoGroup("Button", button.Demo())
	g := newTestGallery()
	g.selected.Set("Button")
	tt2 := ui.NewTester(g.View, 390, 844)
	tt2.SetLocale("zh-Hans")
	tt2.Frame()
	tt2.Frame()
	if !tt2.HasText("拂晓蓝 #1677ff") {
		t.Error("390 当前品牌色名称/HEX 未常显（初始拂晓蓝 #1677ff）")
	}
	cyan, ok := r1Find(tt2, "品牌色·青柠")
	if !ok {
		t.Fatal("390 找不到青柠色块")
	}
	tt2.ClickAt(ui.Point{X: cyan.Bounds.X + cyan.Bounds.W/2, Y: cyan.Bounds.Y + cyan.Bounds.H/2})
	tt2.Frame()
	tt2.Frame()
	if !tt2.HasText("青柠 #13c2c2") {
		t.Error("390 切到青柠后名称/HEX 未更新为「青柠 #13c2c2」")
	}
	if c, ok := r1Find(tt2, "品牌色·青柠"); !ok || !c.Checked {
		t.Error("390 切到青柠后 Checked 状态丢失")
	}
}

// T-11：1280×800 对比模式两栏标签在首屏、两 pane 同高且 ≥150、第二栏内可滚且
// 页面滚动不移动；390 下页面仍可滚。
func TestR3ComparePanesBoundedAndInnerScroll(t *testing.T) {
	ensureDemoGroup("Table", table.Demo())
	ensureDemoGroup("Upload", extrademo.Demo())
	for _, page := range []string{"Table", "Upload"} {
		g := newTestGallery()
		g.selected.Set(page)
		g.compare.Set(compareTheme)
		tt := ui.NewTester(g.View, 1280, 800)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		tt.Frame()
		light, ok1 := r1Find(tt, "亮色")
		dark, ok2 := r1Find(tt, "暗色")
		if !ok1 || !ok2 {
			t.Fatalf("%s 对比模式缺少亮色/暗色标签（ok=%v/%v）", page, ok1, ok2)
		}
		if dark.Bounds.Y+dark.Bounds.H > 800 {
			t.Errorf("%s 暗色栏标签落在首屏外：y=%.0f..%.0f", page, dark.Bounds.Y, dark.Bounds.Y+dark.Bounds.H)
		}
		// 1）两个 pane 的滚动区（AccessAll 中无名的可见区域，高度 150–350）同高。
		var panes []ui.AccessInfo
		for _, a := range tt.AccessAll() {
			if a.Name == "" && a.Bounds.X >= 250 && a.Bounds.W > 300 && a.Bounds.H >= 150 && a.Bounds.H <= 350 && a.Bounds.Y > light.Bounds.Y {
				panes = append(panes, a)
			}
		}
		if len(panes) < 2 {
			t.Fatalf("%s 对比模式找不到两个有界 pane（找到 %d 个）", page, len(panes))
		}
		panes = panes[:2]
		if d := panes[0].Bounds.H - panes[1].Bounds.H; d < -1 || d > 1 {
			t.Errorf("%s 两 pane 高度不等：%.1f vs %.1f", page, panes[0].Bounds.H, panes[1].Bounds.H)
		}
		if panes[0].Bounds.H < 150 {
			t.Errorf("%s pane 可见高度 %.1f < 150", page, panes[0].Bounds.H)
		}
		if panes[1].Bounds.Y+panes[1].Bounds.H > 800+0.5 {
			t.Errorf("%s 暗色 pane 底部落在首屏外：y=%.0f..%.0f", page, panes[1].Bounds.Y, panes[1].Bounds.Y+panes[1].Bounds.H)
		}
		// 2）在暗色 pane 左侧内边距处滚轮（避开样例自身的内部滚动区）：页面
		// 滚动 Y 不变，但画面变化（内容在 pane 内滚）。
		st := g.scrollFor(page)
		if st == nil {
			t.Fatalf("%s 无滚动状态", page)
		}
		beforeY := st.Y()
		before := encodeFrame(t, tt)
		px, py := panes[1].Bounds.X+8, panes[1].Bounds.Y+panes[1].Bounds.H/2
		tt.Scroll(ui.Point{X: px, Y: py}, 0, 2000)
		tt.Frame()
		tt.Frame()
		if st.Y() != beforeY {
			t.Errorf("%s 在暗色 pane 内滚动牵动了页面滚动：Y %.1f→%.1f（应 pane 内滚动）", page, beforeY, st.Y())
		}
		if bytes.Equal(before, encodeFrame(t, tt)) {
			t.Errorf("%s 暗色 pane 内滚动无变化（不可在 pane 内滚）", page)
		}
	}
	// 390：对比模式页面本身仍可滚动。
	ensureDemoGroup("Table", table.Demo())
	g := newTestGallery()
	g.selected.Set("Table")
	g.compare.Set(compareTheme)
	tt := ui.NewTester(g.View, 390, 844)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	st := g.scrollFor("Table")
	if st == nil || st.MaxY() <= 0 {
		t.Fatal("390 对比模式 Table 页面不可滚动")
	}
}

// GC-08：亮色代码注释对比度 ≥4.5、暗色不回归；GC-03 残余：外层滚动时 sticky
// 「收起代码」仍在视口内。
// 用 Button「颜色与变体」样例（内含注释）验证；不渲染 IDE 页——其 demo 目前
// 有 samples 域引入的动态 Hover panic（已报 Lead）。
func TestR3CodeCommentContrastAndStickyCollapse(t *testing.T) {
	ensureDemoGroup("Button", button.Demo())
	lightBG, darkBG := s.Hex("#f5f5f5"), s.Hex("#141414")
	if c := contrastRatio(codeCommentColor(false), lightBG); c < 4.5 {
		t.Errorf("亮色代码注释对比度 %.2f < 4.5", c)
	}
	if c := contrastRatio(codeCommentColor(true), darkBG); c < 4.5 {
		t.Errorf("暗色代码注释对比度 %.2f < 4.5", c)
	}
	g := newTestGallery()
	g.selected.Set("Button")
	g.expanded.Add(sampleKey("Button", 2))
	tt := ui.NewTester(g.View, 1280, 800)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	tt.Frame()
	st := g.scrollFor("Button")
	if st == nil {
		t.Fatal("Button 页无滚动状态")
	}
	// 收起条在首屏下方，先滚 200px 让它进入视口取得自然位置。
	st.ScrollTo(0, 200)
	tt.Frame()
	tt.Frame()
	natural, ok := r1Find(tt, "收起代码")
	if !ok {
		t.Fatal("滚 200px 后仍找不到收起代码条")
	}
	naturalY := natural.Bounds.Y + 200
	// 滚到自然位置会贴到内容视口顶部 165px（比 sticky 落点 185 高 20px）：
	// 若 sticky 不生效，条会停在 165（<170）；生效则被压回 185。此时代码前几行
	// 仍在视口内，可同时验证注释颜色。
	target := naturalY - 165
	if target > st.MaxY() {
		target = st.MaxY()
	}
	if naturalY-target >= 170 {
		t.Fatalf("滚动位不足：naturalY=%.0f maxY=%.1f（无法验证 sticky）", naturalY, st.MaxY())
	}
	st.ScrollTo(0, target)
	tt.Frame()
	tt.Frame()
	btn, ok := r1Find(tt, "收起代码")
	if !ok {
		t.Fatalf("外层滚动 %.0fpx 后 sticky「收起代码」不在视口中", target)
	}
	if btn.Bounds.Y < 170 || btn.Bounds.Y >= 260 {
		t.Errorf("sticky 收起代码未贴在内容视口顶部：y=%.0f..%.0f（滚动 %.0f）", btn.Bounds.Y, btn.Bounds.Y+btn.Bounds.H, target)
	}
	im := tt.Image()
	if im == nil {
		t.Fatal("无渲染帧")
	}
	want, old := [3]uint8{87, 96, 106}, [3]uint8{110, 119, 129} // #57606a / 旧 #6e7781
	nw, no := 0, 0
	for y := 0; y < 800; y++ {
		for x := 0; x < 1280; x++ {
			c := r1RGB(im, x, y)
			near := func(t [3]uint8) bool {
				return math.Abs(float64(int(c[0])-int(t[0]))) <= 3 && math.Abs(float64(int(c[1])-int(t[1]))) <= 3 && math.Abs(float64(int(c[2])-int(t[2]))) <= 3
			}
			if near(want) {
				nw++
			}
			if near(old) {
				no++
			}
		}
	}
	if nw == 0 {
		t.Error("亮色代码区未渲染新注释色 #57606a")
	}
	if no > 0 {
		t.Errorf("亮色代码区仍出现旧注释色 #6e7781 像素 %d 个", no)
	}
	// sticky 条上的收起按钮仍可点。
	if err := tt.Click("收起代码"); err != nil {
		t.Fatalf("sticky 收起代码不可点: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if tt.HasText("收起代码") {
		t.Error("点击 sticky 收起代码后仍存在")
	}
}
