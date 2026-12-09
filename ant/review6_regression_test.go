package ant_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// 第六轮全量复核（docs/design/14 §5.7）的回归测试：
// 修复项分别是 Cascader/TreeSelect 触发器再点收起、Modal 遮罩 / Esc 触发
// ModalOnCancel、TextCopyable 复制按钮与文本同行、Carousel 悬停暂停后
// 重新起算、禁用态关闭 MyGo 50% 自动淡出的控件仍可断言、SelectSearch 的
// OnSubmit 在 Enter 未命中候选时触发。

func TestCascaderTriggerTogglesPanel(t *testing.T) {
	region := []string{}
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.Cascader(c, &region, []ant.CascaderNode{
			{Label: "浙江", Children: []ant.CascaderNode{{Label: "杭州"}}},
		}, ant.Placeholder("请选择地区"))
	}
	tt := ui.NewTester(view, 400, 240)
	tt.Frame()
	// 打开浮层（第一级选项可见）。
	if err := tt.Click("请选择地区"); err != nil {
		t.Fatalf("点击触发器失败: %v", err)
	}
	tt.Frame()
	if !tt.HasText("浙江") {
		t.Fatal("点击后浮层未展开")
	}
	// 再点触发器应收起（此前只置开、永远收不起）。
	if err := tt.Click("请选择地区"); err != nil {
		t.Fatalf("再次点击触发器失败: %v", err)
	}
	for i := 0; i < 10; i++ {
		tt.Frame()
		if !tt.FramePending() {
			break
		}
	}
	if tt.HasText("浙江") {
		t.Error("再次点击触发器后浮层应收起")
	}
}

func TestTreeSelectTriggerTogglesPanel(t *testing.T) {
	key := ""
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.TreeSelect(c, &key, []ant.TreeNode{
			{Label: "src", Children: []ant.TreeNode{{Label: "main.go"}}},
		}, ant.Placeholder("选择节点"))
	}
	tt := ui.NewTester(view, 400, 240)
	tt.Frame()
	if err := tt.Click("选择节点"); err != nil {
		t.Fatalf("点击触发器失败: %v", err)
	}
	tt.Frame()
	if !tt.HasText("src") {
		t.Fatal("点击后浮层未展开")
	}
	if err := tt.Click("选择节点"); err != nil {
		t.Fatalf("再次点击触发器失败: %v", err)
	}
	for i := 0; i < 10; i++ {
		tt.Frame()
		if !tt.FramePending() {
			break
		}
	}
	if tt.HasText("src") {
		t.Error("再次点击触发器后浮层应收起")
	}
}

func TestModalOnCancelOnEscape(t *testing.T) {
	open, canceled := true, 0
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.Modal(c, &open, "确认删除", func() { ant.Paragraph(c, "内容") },
			ant.ModalOnCancel(func() { canceled++ }))
	}
	tt := ui.NewTester(view, 360, 240)
	tt.Frame()
	if !open {
		t.Fatal("初始应为打开")
	}
	// Esc 关闭并触发 ModalOnCancel（此前遮罩 / Esc 只关不回调）。
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open {
		t.Error("Esc 后 Modal 应关闭")
	}
	if canceled != 1 {
		t.Errorf("Esc 触发 ModalOnCancel %d 次, want 1", canceled)
	}
}

func TestCopyableButtonInlineWithText(t *testing.T) {
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.Paragraph(c, "订单号 202411260001", ant.TextCopyable())
	}
	tt := ui.NewTester(view, 480, 160)
	tt.Frame()
	// 复制按钮（朗读名「复制」）必须与文本同一行：此前按钮掉到下一行行首。
	txt, ok1 := tt.Find("订单号 202411260001")
	btn, ok2 := tt.Find(ant.CurrentLocale().Copy)
	if !ok1 || !ok2 {
		t.Fatalf("文本 / 复制按钮未渲染（%v %v）", ok1, ok2)
	}
	if btn.Y > txt.Y+txt.H { // 允许同一矩形内的小偏差：按钮在文本行内
		t.Errorf("复制按钮在文本下一行（文本 y=%v h=%v, 按钮 y=%v），应同行", txt.Y, txt.H, btn.Y)
	}
}

func TestCarouselHoverPausesAutoplay(t *testing.T) {
	const cfgInterval = 200 * time.Millisecond
	idx := 0
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.Carousel(c, []func(){
			func() { ant.Title(c, "第一页", ant.H3) },
			func() { ant.Title(c, "第二页", ant.H3) },
		}, ant.CarouselAutoplay(cfgInterval), ant.CarouselCurrent(&idx))
	}
	tt := ui.NewTester(view, 360, 200)
	tt.Frame()
	// 悬停在走马灯上 3 个周期：不应翻页。
	r, _ := tt.Find("第一页")
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	for i := 0; i < 30; i++ {
		tt.Frame()
	}
	if idx != 0 {
		t.Fatalf("悬停期间翻页到 %d, want 0", idx)
	}
	// 移出（指针挪到走马灯宿主之外）：重新起算满间隔才翻页，
	// 而不是立即补翻一页。
	tt.Move(2, 190)
	tt.Frame()
	if idx != 0 {
		t.Fatalf("移出后立即翻页到 %d（应重新起算满间隔）", idx)
	}
	// 走满一个间隔（虚拟时钟经 Advance 推进）后翻页。
	tt.Advance(cfgInterval + 50*time.Millisecond)
	for i := 0; i < 3; i++ {
		tt.Frame()
	}
	if idx != 1 {
		t.Errorf("满间隔后页码 = %d, want 1", idx)
	}
}

func TestDisabledControlsRenderUnDimmed(t *testing.T) {
	// 禁用态关闭了 MyGo 的 50% 自动淡出、由显式 antd 配色表达：
	// 至少保证这些控件构建不回归且文字可寻（朗读名 / 文字仍在树中）。
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.Checkbox(c, new(bool), "禁用复选", ant.Disabled(true))
		ant.Segmented(c, new(int), []string{"甲", "乙"}, ant.Disabled(true))
		ant.ToggleGroup(c, new(int), []string{"左", "右"}, ant.Disabled(true))
		ant.Rating(c, new(int), 5, ant.Disabled(true))
	}
	tt := ui.NewTester(view, 420, 200)
	tt.Frame()
	if !tt.HasText("禁用复选") {
		t.Error("禁用 Checkbox 未渲染")
	}
}

func TestSelectSearchOnSubmitWithoutCandidate(t *testing.T) {
	city, submitted := "北京", 0
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.SelectSearch(c, &city, []string{"北京", "上海"},
			ant.OnSubmit(func() { submitted++ }))
	}
	tt := ui.NewTester(view, 360, 200)
	tt.Frame()
	// 聚焦输入框（经朗读名定位，与 TestSelectSearchFilters 同款）。
	if err := tt.Click(ant.CurrentLocale().SelectSearchLabel); err != nil {
		t.Fatalf("聚焦失败: %v", err)
	}
	tt.Type("杭州")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if submitted != 1 {
		t.Errorf("Enter 未命中候选时 OnSubmit 触发 %d 次, want 1", submitted)
	}
	if city != "北京" {
		t.Errorf("SelectSearch 值限于候选之一, 自由文本不应写回（got %q）", city)
	}
}
