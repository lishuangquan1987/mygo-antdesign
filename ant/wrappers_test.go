package ant_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func TestListRendersAndSelects(t *testing.T) {
	// v2：List 改为数据驱动（items + key + row），选中绑定改为 *ui.Signal[K]。
	type listItem struct {
		id   int
		name string
	}
	rows := []listItem{{0, "苹果"}, {1, "香蕉"}, {2, "橙子"}}
	chosen := ui.NewSignal(-1)
	view := func() {
		ant.Apply(ant.Light())
		ant.List(rows, func(it listItem) int { return it.id }, func(it listItem, _ ui.ListRow) {
			ant.Paragraph(it.name)
		}, ant.ListSelected(chosen))
	}
	tt := ui.NewTester(view, 400, 220)
	tt.Frame()
	for _, want := range rows {
		if !tt.HasText(want.name) {
			t.Errorf("列表行 %q 未渲染", want.name)
		}
	}
	if err := tt.Click("香蕉"); err != nil {
		t.Fatalf("点击列表行失败: %v", err)
	}
	tt.Frame()
	if got := chosen.Get(); got != 1 {
		t.Errorf("选中行 = %d, want 1", got)
	}
}

func TestSidebarChooses(t *testing.T) {
	chosen := ui.NewSignal("inbox")
	view := func() {
		ant.Apply(ant.Light())
		ant.Sidebar(chosen, func() {
			ant.SidebarSection("邮件", func() {
				ant.SidebarItem("inbox", "收件箱")
				ant.SidebarItem("sent", "已发送")
			})
		})
	}
	tt := ui.NewTester(view, 640, 260)
	tt.Frame()
	if !tt.HasText("收件箱") || !tt.HasText("已发送") {
		t.Fatal("侧栏条目未渲染")
	}
	if err := tt.Click("已发送"); err != nil {
		t.Fatalf("点击侧栏条目失败: %v", err)
	}
	tt.Frame()
	if got := chosen.Get(); got != "sent" {
		t.Errorf("选中项 = %q, want sent", got)
	}
}

func TestSplitterRendersBothPanes(t *testing.T) {
	left := ui.NewSignal(float32(160))
	view := func() {
		ant.Apply(ant.Light())
		ant.Split(func() {
			ant.Paragraph("左栏内容")
		}, func() {
			ant.Paragraph("右栏内容")
		}, ant.SplitSizeDIP(left))
	}
	tt := ui.NewTester(view, 640, 320)
	tt.Frame()
	if !tt.HasText("左栏内容") || !tt.HasText("右栏内容") {
		t.Error("分隔面板两栏未渲染")
	}
}

// 不传 SplitSizeDIP / SplitRatio 时，分隔条位置由控件自己保存：调用方不必声明
// 状态，拖动后下一帧仍停留在拖到的位置（状态没有随帧重置）。
func TestSplitterKeepsOwnState(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		ant.Split(func() {
			ant.Paragraph("左栏内容")
		}, func() {
			ant.Paragraph("右栏内容")
		})
	}
	tt := ui.NewTester(view, 640, 320)
	tt.Frame()
	if !tt.HasText("左栏内容") || !tt.HasText("右栏内容") {
		t.Fatal("分隔面板两栏未渲染")
	}
	before, ok := tt.Find("右栏内容")
	if !ok {
		t.Fatal("未找到右栏")
	}
	// 默认左栏 200 DIP：右栏内容起点应在其右侧（而不是从窗口左边开始）。
	if before.X < 180 {
		t.Errorf("默认左栏宽度下右栏起点 x=%v, want ≥180", before.X)
	}
	// 拖动分隔条（默认在左栏 200 DIP 处）：按住并向右移动 120px。
	tt.MoveTo(ui.Point{X: 200, Y: before.Y})
	tt.Press(ui.Point{X: 200, Y: before.Y}, 0)
	for x := 200; x <= 320; x += 8 {
		tt.MoveTo(ui.Point{X: float32(x), Y: before.Y})
	}
	tt.Release(ui.Point{X: 320, Y: before.Y})
	tt.Frame()
	tt.Frame()
	after, _ := tt.Find("右栏内容")
	if after.X < before.X+80 {
		t.Errorf("拖动后右栏起点 x=%v, want ≥%v（库内状态应记住分隔条位置）", after.X, before.X+80)
	}
}

func TestAutoCompleteSuggests(t *testing.T) {
	city := ui.NewSignal("")
	view := func() {
		ant.Apply(ant.Light())
		ant.Autocomplete(city, []string{"北京", "上海", "广州"})
	}
	tt := ui.NewTester(view, 360, 240)
	tt.Frame()
	tt.ClickAt(ui.Point{X: 100, Y: 16})
	tt.Type("北")
	tt.Frame()
	if !tt.HasText("北京") {
		t.Error("自动补全建议未显示")
	}
	if got := city.Get(); got != "北" {
		t.Errorf("键入值 = %q, want 北", got)
	}
}

func TestWrappersFollowThemeAndDensity(t *testing.T) {
	for _, tk := range []*ant.AntToken{
		ant.Light(),
		ant.Dark(),
		ant.Light(ant.WithDensity(ant.Compact)),
		ant.Dark(ant.WithDensity(ant.Compact), ant.WithPrimary(s.Hex("#7c3aed"))),
	} {
		token := tk
		rows := []int{1, 2, 3}
		chosen := ui.NewSignal("a")
		city := ui.NewSignal("")
		view := func() {
			ant.Apply(token)
			col := ui.Column().Style(s.Gap(8), s.Width(s.Fill))
			col.Children(func() {
				ant.List(rows, func(v int) int { return v }, func(v int, _ ui.ListRow) {
					ui.Textf("第 %d 行", v)
				})
				ant.Sidebar(chosen, func() {
					ant.SidebarSection("分组", func() {
						ant.SidebarItem("a", "条目 A")
						ant.SidebarItem("b", "条目 B")
					})
				})
				ant.Autocomplete(city, []string{"候选一"})
				ant.SplitPercent(func() {
					ant.Paragraph("上")
				}, func() {
					ant.Paragraph("下")
				}).Style(s.Height(120))
			})
		}
		tt := ui.NewTester(view, 560, 520)
		tt.Frame()
		if tt.FrameRequested() {
			t.Errorf("密度 %v 下包装控件持续请求帧", token.Density)
		}
	}
}

// 不传任何选项的控件必须直接可用，并给出合理默认值：Slider 的区间默认
// 0–100、Rating 的满分默认 5、折叠类默认由控件自己保存展开状态。
// 调用方不必为了达到示例效果去声明状态或重复填默认值。
func TestSliderDefaultsAndOptions(t *testing.T) {
	v := ui.NewSignal(0.0)
	narrow := false
	steps := false
	view := func() {
		ant.Apply(ant.Light())
		// 固定内边距，滑轨从 x=40 延伸到 x=280，中心 y≈50。
		ui.Column().Style(s.Padding(40)).Children(func() {
			opts := []ant.ControlOption{}
			if narrow {
				opts = append(opts, ant.NumberRange(0, 10))
			}
			if steps {
				opts = append(opts, ant.NumberRange(0, 100), ant.NumberStep(4))
			}
			ant.Slider(v, opts...).Style(s.Width(s.Fill))
		})
	}
	clickMiddle := func() {
		v.Set(0)
		tt := ui.NewTester(view, 320, 100)
		tt.Frame()
		tt.ClickAt(ui.Point{X: 160, Y: 50}) // 滑轨中点
		tt.Frame()
	}
	clickMiddle()
	if got := v.Get(); got < 40 || got > 60 {
		t.Errorf("Slider 默认区间的中点取值 = %v, want ≈50（默认区间应为 0–100）", got)
	}
	narrow = true
	clickMiddle()
	if got := v.Get(); got < 4 || got > 6 {
		t.Errorf("NumberRange(0, 10) 的中点取值 = %v, want ≈5", got)
	}
	steps = true
	clickMiddle()
	if got := v.Get(); math.Abs(got-math.Round(got/4)*4) > 1e-6 {
		t.Errorf("NumberStep(4) 后取值 = %v, 应为 4 的整数倍（此前该选项被静默忽略）", got)
	}
}

func TestRatingDefaultMax(t *testing.T) {
	score := ui.NewSignal(0)
	limited := false
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(40)).Children(func() {
			if limited {
				ant.Rating(score, ant.RatingMax(3))
			} else {
				ant.Rating(score)
			}
		})
	}
	// 星标 20px 见方、间距 8px：第 n 颗星的中心在 x = 40 + (n-1)×28 + 10。
	tt := ui.NewTester(view, 360, 120)
	tt.Frame()
	tt.ClickAt(ui.Point{X: 162, Y: 50}) // 第 5 颗
	tt.Frame()
	if got := score.Get(); got != 5 {
		t.Errorf("默认满分下点第 5 颗星 = %d, want 5", got)
	}
	// 保留模式下视图只运行一次，不会再因普通变量变化而重建；改满分后用新的
	// Tester 重新挂载视图（信号仍由调用方持有，跨 Tester 复用）。
	score.Set(0)
	limited = true
	tt2 := ui.NewTester(view, 360, 120)
	tt2.Frame()
	tt2.ClickAt(ui.Point{X: 162, Y: 50}) // 第 4 颗的位置：满分 3 颗时这里没有星
	tt2.Frame()
	if got := score.Get(); got != 0 {
		t.Errorf("RatingMax(3) 时点第 4 颗的位置 = %d, want 0（不应超出满分）", got)
	}
}

func TestCollapsibleOwnState(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		ant.Collapsible("高级设置", func() {
			ant.Paragraph("库内状态内容")
		})
	}
	tt := ui.NewTester(view, 320, 240)
	tt.Frame()
	if tt.HasText("库内状态内容") {
		t.Fatal("不传选项时应初始收起")
	}
	if err := tt.Click("高级设置"); err != nil {
		t.Fatalf("点击头部失败: %v", err)
	}
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("库内状态内容") {
		t.Fatal("点击后未展开（展开状态没有由控件自己保存）")
	}
	if err := tt.Click("高级设置"); err != nil {
		t.Fatalf("再次点击头部失败: %v", err)
	}
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	if tt.HasText("库内状态内容") {
		t.Error("再次点击后未收起")
	}
}

func TestAccordionItemsOwnState(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		ant.Accordion(func() {
			ant.AccordionItem("甲", func() {
				ant.Paragraph("甲内容")
			}, ant.CollapsibleDefaultOpen())
			ant.AccordionItem("乙", func() {
				ant.Paragraph("乙内容")
			})
		})
	}
	tt := ui.NewTester(view, 320, 240)
	tt.Frame()
	if !tt.HasText("甲内容") {
		t.Error("CollapsibleDefaultOpen 的项首帧应展开")
	}
	if tt.HasText("乙内容") {
		t.Error("不传选项的项应初始收起")
	}
	if err := tt.Click("乙"); err != nil {
		t.Fatalf("点击「乙」失败: %v", err)
	}
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	// 各项的状态各自独立：展开「乙」不应影响「甲」，两项的内容同时可见。
	if !tt.HasText("甲内容") || !tt.HasText("乙内容") {
		t.Errorf("展开「乙」后甲=%v 乙=%v, want 两者都可见", tt.HasText("甲内容"), tt.HasText("乙内容"))
	}
}

func TestSidebarSectionCollapsible(t *testing.T) {
	sel := ui.NewSignal("")
	view := func() {
		ant.Apply(ant.Light())
		ant.Sidebar(sel, func() {
			ant.SidebarSection("归档", func() {
				ant.SidebarItem("a1", "归档条目")
			}, ant.SidebarSectionCollapsible())
			ant.SidebarSection("邮件", func() {
				ant.SidebarItem("inbox", "收件箱")
			})
		})
	}
	tt := ui.NewTester(view, 320, 260)
	tt.Frame()
	if tt.HasText("归档条目") {
		t.Fatal("SidebarSectionCollapsible 应初始收起")
	}
	if !tt.HasText("收件箱") {
		t.Fatal("不传选项的分区应始终展开")
	}
	if err := tt.Click("归档"); err != nil {
		t.Fatalf("点击分区标题失败: %v", err)
	}
	tt.Frame()
	if !tt.HasText("归档条目") {
		t.Error("点击后分区未展开")
	}
}
