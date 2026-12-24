package main

import (
	"bytes"
	"image"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	s "github.com/egoist/mygo/style"
	samples "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/button"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/display"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/ide"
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
		if !tt.HasText("组件总览 / 搜索") {
			t.Errorf("%dx%d 搜索空态面包屑应为“组件总览 / 搜索”", int(tc.w), int(tc.h))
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
			title, ok := r1Find(tt, "Button")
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
	outer := r1RGB(im, 280, int(btn.Bounds.Y+btn.Bounds.H/2))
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
