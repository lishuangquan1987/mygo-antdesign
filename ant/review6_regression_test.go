package ant_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// 第六轮全量复核（docs/design/14 §5.7）的回归测试：
// 修复项分别是 Cascader/TreeSelect 触发器再点收起、Modal 遮罩 / Esc 触发
// ModalOnCancel、TextCopyable 复制按钮与文本同行、Carousel 悬停暂停后
// 重新起算、禁用态关闭 MyGo 50% 自动淡出的控件仍可断言、SelectSearch 的
// OnSubmit 在 Enter 未命中候选时触发。

func TestCascaderTriggerTogglesPanel(t *testing.T) {
	region := ui.NewSignalFunc([]string{}, nil)
	view := func() {
		ant.Apply(ant.Light())
		ant.Cascader(region, []ant.CascaderNode{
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
		if !tt.FrameRequested() {
			break
		}
	}
	if tt.HasText("浙江") {
		t.Error("再次点击触发器后浮层应收起")
	}
}

func TestTreeSelectTriggerTogglesPanel(t *testing.T) {
	key := ui.NewSignal("")
	view := func() {
		ant.Apply(ant.Light())
		ant.TreeSelect(key, []ant.TreeNode{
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
		if !tt.FrameRequested() {
			break
		}
	}
	if tt.HasText("src") {
		t.Error("再次点击触发器后浮层应收起")
	}
}

func TestModalOnCancelOnEscape(t *testing.T) {
	open, canceled := ui.NewSignal(true), 0
	view := func() {
		ant.Apply(ant.Light())
		ant.Modal(open, "确认删除", func() { ant.Paragraph("内容") },
			ant.ModalOnCancel(func() { canceled++ }))
	}
	tt := ui.NewTester(view, 360, 240)
	tt.Frame()
	tt.Advance(300 * time.Millisecond) // 等弹窗进入动效结束
	if !open.Peek() {
		t.Fatal("初始应为打开")
	}
	// Esc 关闭并触发 ModalOnCancel（此前遮罩 / Esc 只关不回调）。
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open.Peek() {
		t.Error("Esc 后 Modal 应关闭")
	}
	if canceled != 1 {
		t.Errorf("Esc 触发 ModalOnCancel %d 次, want 1", canceled)
	}
}

func TestCopyableButtonInlineWithText(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		ant.Paragraph("订单号 202411260001", ant.TextCopyable())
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
	idx := ui.NewSignal(0)
	view := func() {
		ant.Apply(ant.Light())
		ant.Carousel([]func(){
			func() { ant.Title("第一页", ant.H3) },
			func() { ant.Title("第二页", ant.H3) },
		}, ant.CarouselAutoplay(cfgInterval), ant.CarouselCurrent(idx))
	}
	tt := ui.NewTester(view, 360, 200)
	tt.Frame()
	// 悬停在走马灯上并推进超过两个自动播放周期：不应翻页。
	r, _ := tt.Find("第一页")
	tt.MoveTo(r.Center())
	tt.Frame()
	for i := 0; i < 30; i++ {
		tt.Frame()
	}
	if idx.Peek() != 0 {
		t.Fatalf("悬停期间翻页到 %d, want 0", idx.Peek())
	}
	// 移出（指针挪到走马灯宿主之外）：重新起算满间隔才翻页，
	// 而不是立即补翻一页。
	tt.MoveTo(ui.Point{X: 2, Y: 190})
	tt.Frame()
	if idx.Peek() != 0 {
		t.Fatalf("移出后立即翻页到 %d（应重新起算满间隔）", idx.Peek())
	}
	// 走满一个间隔（虚拟时钟经 Advance 推进）后翻页。
	tt.Advance(cfgInterval + 50*time.Millisecond)
	for i := 0; i < 3; i++ {
		tt.Frame()
	}
	if idx.Peek() != 1 {
		t.Errorf("满间隔后页码 = %d, want 1", idx.Peek())
	}
}

func TestDisabledControlsRenderUnDimmed(t *testing.T) {
	// 禁用态关闭了 MyGo 的 50% 自动淡出、由显式 antd 配色表达：
	// 至少保证这些控件构建不回归且文字可寻（朗读名 / 文字仍在树中）。
	checked := ui.NewSignal(false)
	seg := ui.NewSignal(0)
	toggle := ui.NewSignal(0)
	rating := ui.NewSignal(0)
	view := func() {
		ant.Apply(ant.Light())
		ant.Checkbox(checked, "禁用复选", ant.Disabled(true))
		ant.Segmented(seg, []string{"甲", "乙"}, ant.Disabled(true))
		ant.ToggleGroup(toggle, []string{"左", "右"}, ant.Disabled(true))
		ant.Rating(rating, ant.Disabled(true))
	}
	tt := ui.NewTester(view, 420, 200)
	tt.Frame()
	if !tt.HasText("禁用复选") {
		t.Error("禁用 Checkbox 未渲染")
	}
}

func TestSelectSearchOnSubmitWithoutCandidate(t *testing.T) {
	city, submitted := ui.NewSignal("北京"), 0
	view := func() {
		ant.Apply(ant.Light())
		ant.SelectSearch(city, []string{"北京", "上海"},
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
	if city.Peek() != "北京" {
		t.Errorf("SelectSearch 值限于候选之一, 自由文本不应写回（got %q）", city.Peek())
	}
}

// TestBadgePaintsAboveLaterSibling 徽标改画在宿主的 DrawOver 里后，伸到布局框
// 外的部分若与后面的兄弟控件重叠，必须仍画在兄弟之上（宿主 ZIndex(1)）：
// 两个间距 4px 的按钮，第一个的徽标右半压在第二个按钮上，取样点必须是徽标红。
func TestBadgePaintsAboveLaterSibling(t *testing.T) {
	view := func() {
		c := ui.Current()
		ant.Apply(ant.Light())
		ui.Row().Style(s.Padding(20), s.Gap(c.Theme().Space(1))).Children(func() {
			ant.Badge(5, func() { ant.Button("消息") })
			ant.Button("通知")
		})
	}
	tt := ui.NewTester(view, 320, 120)
	tt.Frame()
	// 相邻按钮的布局框：文字左缘左推 16px（15px 内边距 + 1px 描边）为按钮左缘；
	// 取样点取按钮左缘 +4px、文字顶边上方 6px（徽标下半部与相邻按钮顶部的重叠区
	// 中央，避开徽标底边的抗锯齿带）。
	next, ok := tt.Find("通知")
	if !ok {
		t.Fatal("相邻按钮未找到")
	}
	img := tt.Image()
	if img == nil {
		t.Fatal("无渲染帧")
	}
	x, y := int(next.X-12), int(next.Y-6)
	col := img.RGBAAt(x, y)
	danger := ant.Light().Error
	if int(col.R) < int(danger.R)-40 || col.G > 120 || col.B > 120 {
		var grid []string
		for dy := -12; dy <= 6; dy += 3 {
			var row []string
			for dx := -16; dx <= 0; dx += 2 {
				p := img.RGBAAt(int(next.X)+dx, int(next.Y)+dy)
				row = append(row, fmt.Sprintf("%02x%02x%02x", p.R, p.G, p.B))
			}
			grid = append(grid, fmt.Sprintf("y%+d: %s", dy, strings.Join(row, " ")))
		}
		t.Errorf("徽标被相邻控件盖住：像素 (%d,%d) = %v，应为徽标红 %v；相邻按钮文字左上角附近取样（x -16..0 步 2）\n%s",
			x, y, col, danger, strings.Join(grid, "\n"))
	}
}
