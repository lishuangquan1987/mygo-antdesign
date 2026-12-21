package main

import (
	"sync"
	"testing"

	"github.com/egoist/mygo/ui"

	sample "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/alldemos"
)

var registerMobileOnce sync.Once

// ensureMobileSamples 在当前测试进程内只注册一次移动端示例：sample.Register
// 对重复分组直接 panic，多个测试共用同一注册表。
func ensureMobileSamples() {
	registerMobileOnce.Do(func() {
		alldemos.RegisterMobile()
	})
}

// newTestGallery 构造注册了全部移动端示例的 Gallery 并交给 Tester 渲染。
func newTestGallery(t *testing.T) (*MobileGallery, *ui.Tester) {
	t.Helper()
	ensureMobileSamples()
	g := NewMobileGallery()
	tt := ui.NewTester(g.View, phoneW, phoneH)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	return g, tt
}

// scrollToLabel 向下滚动总览直到目标行完整落在 TabBar 之上，供需要点击
// 首屏以下控件（如数据展示分组里的 List）的导航测试使用。
func scrollToLabel(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	for i := 0; i < 30; i++ {
		tt.Frame()
		if r, ok := tt.Find(label); ok && r.Y >= 56 && r.Y+r.H <= phoneH-60 {
			return
		}
		tt.Scroll(ui.Point{X: phoneW / 2, Y: phoneH / 2}, 0, 300)
	}
	t.Fatalf("滚动后仍未能定位 %q", label)
}

// TestGalleryInitialView 验证默认入口是总览、手机导航与底部页签都已渲染。
func TestGalleryInitialView(t *testing.T) {
	_, tt := newTestGallery(t)
	for _, want := range []string{"总览", "状态矩阵", "通用", "数据展示", "数据录入", "反馈"} {
		if !tt.HasText(want) {
			t.Errorf("总览未渲染 %q", want)
		}
	}
	if tt.FrameRequested() {
		t.Error("初始页面不应持续请求重绘")
	}
}

// TestGalleryTabNavigation 验证底部页签 → 分类页 → 控件页 → 返回上级，
// 每一步的页面键与页签高亮保持一致。
func TestGalleryTabNavigation(t *testing.T) {
	g, tt := newTestGallery(t)
	// 总览 → 状态矩阵：页签高亮「状态」。
	if err := tt.Click("状态矩阵"); err != nil {
		t.Fatalf("点击状态矩阵失败: %v", err)
	}
	tt.Frame()
	if g.page.Get() != "states" || g.tab.Get() != 1 {
		t.Fatalf("进入状态矩阵后 page=%q tab=%d，期望 states / 1", g.page.Get(), g.tab.Get())
	}
	// 返回：页面回到总览、页签回到「总览」，不能停在状态。
	if err := tt.Click("返回"); err != nil {
		t.Fatalf("点击返回失败: %v", err)
	}
	tt.Frame()
	if g.page.Get() != "home" || g.tab.Get() != 0 {
		t.Fatalf("状态矩阵返回后 page=%q tab=%d，期望 home / 0", g.page.Get(), g.tab.Get())
	}
	// 底部页签「展示」→ 数据展示分类页，高亮「展示」。
	if err := tt.Click("展示"); err != nil {
		t.Fatalf("点击展示页签失败: %v", err)
	}
	tt.Frame()
	if g.page.Get() != "cat:数据展示" || g.tab.Get() != 2 {
		t.Fatalf("展示页签进入后 page=%q tab=%d，期望 cat:数据展示 / 2", g.page.Get(), g.tab.Get())
	}
	// 分类页 → 控件页，页签保持「展示」。
	if err := tt.Click("List"); err != nil {
		t.Fatalf("点击 List 控件失败: %v", err)
	}
	tt.Frame()
	if g.page.Get() != "comp:M-List" || g.tab.Get() != 2 {
		t.Fatalf("进入控件页后 page=%q tab=%d，期望 comp:M-List / 2", g.page.Get(), g.tab.Get())
	}
	// 控件页 → 所属分类页，页签保持「展示」。
	if err := tt.Click("返回"); err != nil {
		t.Fatalf("控件页返回失败: %v", err)
	}
	tt.Frame()
	if g.page.Get() != "cat:数据展示" || g.tab.Get() != 2 {
		t.Fatalf("控件页返回后 page=%q tab=%d，期望 cat:数据展示 / 2", g.page.Get(), g.tab.Get())
	}
	// 分类页 → 总览，页签回到「总览」。
	if err := tt.Click("返回"); err != nil {
		t.Fatalf("分类页返回失败: %v", err)
	}
	tt.Frame()
	if g.page.Get() != "home" || g.tab.Get() != 0 {
		t.Fatalf("分类页返回后 page=%q tab=%d，期望 home / 0", g.page.Get(), g.tab.Get())
	}
}

// TestGalleryComponentFromHomeSyncsTab 验证从总览直接点进「数据展示」类的
// 控件页时，底部页签同步到「展示」；控件页返回分类页后仍保持该页签。
func TestGalleryComponentFromHomeSyncsTab(t *testing.T) {
	g, tt := newTestGallery(t)
	// 总览中「数据展示」分组下有 List；点击后应进入 M-List 并高亮「展示」。
	scrollToLabel(t, tt, "List")
	if err := tt.Click("List"); err != nil {
		t.Fatalf("点击总览中的 List 失败: %v", err)
	}
	tt.Frame()
	if g.page.Get() != "comp:M-List" || g.tab.Get() != 2 {
		t.Fatalf("从总览进入 List 后 page=%q tab=%d，期望 comp:M-List / 2", g.page.Get(), g.tab.Get())
	}
	// 通用类控件没有独立页签，保持「总览」。
	g.openComponent("M-Button")
	tt.Frame()
	if g.tab.Get() != 0 {
		t.Fatalf("Button 属于通用分类，页签应保持总览，得到 %d", g.tab.Get())
	}
}

// TestGalleryThemeToggle 验证导航栏右侧的深浅主题切换会重建根视图，
// 文字从「暗」翻转为「亮」，页面状态不丢失。
func TestGalleryThemeToggle(t *testing.T) {
	g, tt := newTestGallery(t)
	if g.dark.Get() {
		t.Fatal("初始主题应为亮色")
	}
	if err := tt.Click("暗"); err != nil {
		t.Fatalf("点击暗色切换失败: %v", err)
	}
	tt.Frame()
	if !g.dark.Get() || !tt.HasText("亮") {
		t.Fatalf("切换暗色后 dark=%v，导航栏应显示「亮」", g.dark.Get())
	}
	if err := tt.Click("亮"); err != nil {
		t.Fatalf("点击亮色切换失败: %v", err)
	}
	tt.Frame()
	if g.dark.Get() || !tt.HasText("暗") {
		t.Fatalf("切回亮色后 dark=%v，导航栏应显示「暗」", g.dark.Get())
	}
}

// TestGalleryRespectsSafeAreaInsets 验证真机刘海 / 手势条 inset：顶部导航
// 内容整体下移，底部 TabBar 文案整体上移，不被系统区域遮挡。
func TestGalleryRespectsSafeAreaInsets(t *testing.T) {
	_, tt := newTestGallery(t)
	tt.SetInsets(44, 0, 34, 0)
	tt.Frame()
	tt.Frame()
	title, ok := tt.Find("总览")
	if !ok {
		t.Fatal("导航栏标题应可定位")
	}
	if title.Y < 44 {
		t.Errorf("顶部安全区未生效：导航标题 Y=%.1f，应 >= 44", title.Y)
	}
	tab, ok := tt.Find("状态")
	if !ok {
		t.Fatal("底部页签应可定位")
	}
	if tab.Y+tab.H > phoneH-34+1 {
		t.Errorf("底部安全区未生效：页签文案底部 %.1f，应 <= %.1f", tab.Y+tab.H, float32(phoneH-34))
	}
}

// TestGalleryCodeActions 验证控件页的「展开代码 / 收起代码 / 复制代码」
// 状态机与剪贴板；复制提示走 antmobile.Toast 宿主。
func TestGalleryCodeActions(t *testing.T) {
	g, tt := newTestGallery(t)
	// 用示例最少的控件页，展开代码后操作条仍在首屏内；Button 页矩阵较高，
	// 展开后操作条会被推到视口外（由滚动浏览处理，不是状态机问题）。
	g.openComponent("M-Avatar")
	tt.Frame()
	if !tt.HasText("展开代码") {
		t.Fatal("控件页未渲染展开代码按钮")
	}
	if err := tt.Click("展开代码"); err != nil {
		t.Fatalf("点击展开代码失败: %v", err)
	}
	tt.Frame()
	if !tt.HasText("收起代码") {
		t.Error("展开后未出现收起代码按钮")
	}
	if err := tt.Click("复制代码"); err != nil {
		t.Fatalf("点击复制代码失败: %v", err)
	}
	tt.Frame()
	if got := tt.Clipboard(); got == "" {
		t.Error("复制代码后剪贴板为空")
	}
	if err := tt.Click("收起代码"); err != nil {
		t.Fatalf("点击收起代码失败: %v", err)
	}
	tt.Frame()
	if tt.HasText("收起代码") || !tt.HasText("展开代码") {
		t.Error("收起代码后按钮未恢复为展开代码")
	}
}

// TestGallerySearch 验证总览搜索：输入即筛选（控件名 / 示例文案）、空结果
// 提示、取消恢复完整分类总览。使用真实输入路径而非直接改信号。
func TestGallerySearch(t *testing.T) {
	g, tt := newTestGallery(t)
	if err := tt.Click("搜索控件或示例"); err != nil {
		t.Fatalf("聚焦搜索栏失败: %v", err)
	}
	tt.Type("Grid")
	tt.Frame()
	tt.Frame()
	if g.query.Get() != "Grid" {
		t.Fatalf("输入未写入 query 信号: %q", g.query.Get())
	}
	if !tt.HasText("Grid") || !tt.HasText("找到 1 个控件") {
		t.Errorf("搜索 Grid 未展示精确结果: %q", tt.Texts())
	}
	if tt.HasText("状态矩阵") || tt.HasText("导航") {
		t.Error("搜索模式不应继续展示状态入口或无关分类")
	}
	// 换一个不存在的关键词：出现空态而非空白页。
	g.query.Set("zzzz")
	tt.Frame()
	tt.Frame()
	if !tt.HasText("没有找到匹配的控件") {
		t.Errorf("无结果时应展示空态: %q", tt.Texts())
	}
	// 点取消：回调清空 query，回到完整分类总览。
	if err := tt.Click("取消"); err != nil {
		t.Fatalf("点击搜索取消失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if g.query.Get() != "" || !tt.HasText("状态矩阵") || !tt.HasText("通用") {
		t.Fatalf("取消后未恢复完整总览: query=%q", g.query.Get())
	}
}

// TestGallerySearchBackReturnsToResults 回归：从搜索结果进入控件页后点
// NavBar 返回，应回到搜索命中列表并保留关键词，而不是掉进该控件的分类页。
func TestGallerySearchBackReturnsToResults(t *testing.T) {
	g, tt := newTestGallery(t)
	g.query.Set("Grid")
	tt.Frame()
	tt.Frame()
	if !tt.HasText("找到 1 个控件") {
		t.Fatalf("搜索 Grid 未显示命中结果：%q", tt.Texts())
	}
	if err := tt.Click("Grid"); err != nil {
		t.Fatalf("点击搜索结果 Grid 失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if g.page.Get() != "comp:M-Grid" {
		t.Fatalf("点击搜索结果后 page=%q，期望 comp:M-Grid", g.page.Get())
	}
	if err := tt.Click("返回"); err != nil {
		t.Fatalf("点击返回失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if g.page.Get() != "home" || g.query.Get() != "Grid" || g.tab.Get() != 0 {
		t.Fatalf("搜索返回后 page=%q query=%q tab=%d，期望 home / Grid / 0",
			g.page.Get(), g.query.Get(), g.tab.Get())
	}
	if !tt.HasText("找到 1 个控件") || !tt.HasText("Grid") {
		t.Fatalf("搜索返回后未恢复命中结果：%q", tt.Texts())
	}
	// 普通分类层级仍应返回分类页，不能因新标记破坏既有返回路径。
	g.openCategory(sample.CatDisplay)
	tt.Frame()
	g.openComponent("M-List")
	tt.Frame()
	g.back()
	tt.Frame()
	if g.page.Get() != "cat:数据展示" || g.tab.Get() != 2 {
		t.Fatalf("分类进入的控件返回后 page=%q tab=%d，期望 cat:数据展示 / 2", g.page.Get(), g.tab.Get())
	}
}

// TestGalleryOfficialCategories 验证移动端分类对齐 antd-mobile 官网 9 组，
// 以及跨组控件（Badge / NoticeBar / Segmented / Calendar）按控件而非按
// 原示例分组归类。
func TestGalleryOfficialCategories(t *testing.T) {
	ensureMobileSamples()
	if len(catOrder) != 9 {
		t.Fatalf("官方分类应为 9 组，得到 %d", len(catOrder))
	}
	if catOrder[6] != sample.CatGuide || catOrder[7] != sample.CatOther || catOrder[8] != sample.CatExperimental {
		t.Fatalf("分类顺序应为 …反馈、引导、其他、实验性，得到 %v", catOrder)
	}
	hasPage := func(cat sample.Category, page string) bool {
		for _, e := range catComponents(cat) {
			if e.page == page {
				return true
			}
		}
		return false
	}
	for _, want := range []struct {
		cat  sample.Category
		page string
	}{
		{sample.CatGeneral, "M-Button"},
		{sample.CatDisplay, "M-Segmented"},
		{sample.CatDisplay, "M-Tag"},
		{sample.CatGuide, "M-Badge"},
		{sample.CatGuide, "M-NoticeBar"},
		{sample.CatExperimental, "M-Calendar"},
		{sample.CatExperimental, "M-NumberKeyboard"},
		{sample.CatExperimental, "M-Dropdown"},
		{sample.CatInput, "M-Radio"},
	} {
		if !hasPage(want.cat, want.page) {
			t.Errorf("%s 应归入「%s」分类", want.page, want.cat)
		}
	}
	if got, ok := compCategory("M-Segmented"); !ok || got != sample.CatDisplay {
		t.Errorf("M-Segmented 分类应覆写为数据展示，得到 %q/%v", got, ok)
	}
	if got, ok := compCategory("M-Badge"); !ok || got != sample.CatGuide {
		t.Errorf("M-Badge 分类应覆写为引导，得到 %q/%v", got, ok)
	}
}

// TestGalleryDarkThemePages 验证暗色主题下关键控件页（文本 / 表单 / 日历 /
// 键盘 / 图片上传）可重建并渲染，不 panic、不丢标题；配合
// GALLERY_MOBILE_SHOTS_DARK 的 93 页暗色截图人工目检（1 总览 + 1 状态 + 9 分类
// + 82 控件页；Round 6 加入 5 个本地扩展页后由 87 → 93）。
func TestGalleryDarkThemePages(t *testing.T) {
	g, tt := newTestGallery(t)
	if err := tt.Click("暗"); err != nil {
		t.Fatalf("切换暗色失败: %v", err)
	}
	tt.Frame()
	if !g.dark.Get() {
		t.Fatal("点击后 dark 信号应为 true")
	}
	for _, page := range []string{"M-Button", "M-Form", "M-Calendar", "M-NumberKeyboard", "M-ImageUploader"} {
		g.openComponent(page)
		tt.Frame()
		tt.Frame()
		title := compDisplayName(page)
		if !tt.HasText(title) {
			t.Errorf("暗色下控件页 %s 未渲染标题 %q", page, title)
		}
		if tt.Image() == nil {
			t.Errorf("暗色下控件页 %s 无渲染帧", page)
		}
	}
}
