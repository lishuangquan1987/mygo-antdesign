package ant_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXCollapseCursor：antd 6.7.2 collapse/style/index.js:62-73 的
// `> .ant-collapse-item > .ant-collapse-header` 启用 cursor:pointer
// （展开/折叠/ghost/accordion 共用同一 header 根）。v1 的 head 是整块
// ButtonBase（标题 + 展开箭头都在其中），此前 cursor 全 default(0)；
// v1 的单项 Collapsible 与 Accordion/AccordionItem 走 native.go 的共享
// collapsibleHead，也属同一 header 根，本轮一起覆盖。
// 边界：v1 CollapseItem 没有 Disabled 属性，v1 没有 antd 的 collapsible
// 选项（Collapsible/Accordion 是 v1 的单项/手风琴折叠块，不是该选项）；
// antd :114-129 collapsible-header（header default，title/expand-icon
// pointer）与 :179-183 item-disabled header not-allowed 无对应节点，本轮不做。
func TestUIUXCollapseCursor(t *testing.T) {
	settle := func(tt *ui.Tester) {
		for i := 0; i < 3; i++ {
			tt.Frame()
		}
	}
	checkHeader := func(t *testing.T, tt *ui.Tester, name string) ui.Rect {
		t.Helper()
		info, ok := tt.Access(name)
		if !ok {
			t.Fatalf("找不到 Collapse header %q", name)
		}
		if info.Disabled || !info.Focusable {
			t.Fatalf("%q Disabled=%v Focusable=%v，want false/true", name, info.Disabled, info.Focusable)
		}
		b := info.Bounds
		if b.W <= 0 || b.H <= 0 {
			t.Fatalf("%s bounds 不可见 =%+v", name, b)
		}
		for _, p := range []ui.Point{
			{X: b.X + b.W/2, Y: b.Y + b.H/2},
			{X: b.X + 1, Y: b.Y + b.H/2},
			{X: b.X + b.W - 1, Y: b.Y + b.H/2},
			{X: b.X + b.W/2, Y: b.Y + 1},
			{X: b.X + b.W/2, Y: b.Y + b.H - 1},
		} {
			tt.Move(p.X, p.Y)
			tt.Frame()
			if got := tt.Cursor(); got != ui.CursorPointer {
				t.Fatalf("%s (%.1f,%.1f) cursor = %v，want CursorPointer", name, p.X, p.Y, got)
			}
		}
		return b
	}
	checkContentDefault := func(t *testing.T, tt *ui.Tester, name string) {
		t.Helper()
		info, ok := tt.Access(name)
		if !ok {
			t.Fatalf("找不到 Collapse 内容 %q", name)
		}
		b := info.Bounds
		for _, p := range []ui.Point{
			{X: b.X + b.W/2, Y: b.Y + b.H/2},
			{X: b.X - 10, Y: b.Y + b.H/2},
		} {
			tt.Move(p.X, p.Y)
			tt.Frame()
			if got := tt.Cursor(); got != ui.CursorDefault {
				t.Fatalf("Collapse 内容 %s (%.1f,%.1f) cursor = %v，want CursorDefault", name, p.X, p.Y, got)
			}
		}
	}

	t.Run("normal_toggle_and_content", func(t *testing.T) {
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.Collapse(c, []ant.CollapseItem{
					{Header: "基础设置", Content: func() { ant.Paragraph(c, "基础内容") }},
					{Header: "高级设置", Content: func() { ant.Paragraph(c, "高级内容") }},
				}, ant.CollapseDefaultOpen([]string{"基础设置"}))
			})
		}, 520, 420)
		settle(tt)
		checkHeader(t, tt, "基础设置")
		checkHeader(t, tt, "高级设置")
		checkContentDefault(t, tt, "基础内容")
		if tt.HasText("高级内容") {
			t.Fatal("高级设置未点击前内容不应显示")
		}

		if err := tt.Click("基础设置"); err != nil {
			t.Fatalf("点击基础设置失败: %v", err)
		}
		tt.Frame()
		if tt.HasText("基础内容") {
			t.Fatal("点击基础设置后内容未收起")
		}
		checkHeader(t, tt, "基础设置")

		if err := tt.Click("高级设置"); err != nil {
			t.Fatalf("点击高级设置失败: %v", err)
		}
		tt.Frame()
		if !tt.HasText("高级内容") {
			t.Fatal("点击高级设置后内容未展开")
		}
		checkHeader(t, tt, "高级设置")
		checkContentDefault(t, tt, "高级内容")
	})

	t.Run("ghost", func(t *testing.T) {
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.Collapse(c, []ant.CollapseItem{
					{Header: "基础设置", Content: func() { ant.Paragraph(c, "基础内容") }},
					{Header: "高级设置", Content: func() { ant.Paragraph(c, "高级内容") }},
				}, ant.CollapseDefaultOpen([]string{"基础设置"}), ant.CollapseGhost())
			})
		}, 520, 420)
		settle(tt)
		checkHeader(t, tt, "基础设置")
		checkHeader(t, tt, "高级设置")
		checkContentDefault(t, tt, "基础内容")
	})

	t.Run("accordion", func(t *testing.T) {
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.Collapse(c, []ant.CollapseItem{
					{Header: "第一项", Content: func() { ant.Paragraph(c, "内容一") }},
					{Header: "第二项", Content: func() { ant.Paragraph(c, "内容二") }},
				}, ant.CollapseAccordion(), ant.CollapseDefaultOpen([]string{"第一项"}))
			})
		}, 520, 420)
		settle(tt)
		checkHeader(t, tt, "第一项")
		checkHeader(t, tt, "第二项")
		checkContentDefault(t, tt, "内容一")

		if err := tt.Click("第二项"); err != nil {
			t.Fatalf("点击第二项失败: %v", err)
		}
		for i := 0; i < 40; i++ {
			tt.Frame()
			if !tt.FramePending() {
				break
			}
		}
		if !tt.HasText("内容二") || tt.HasText("内容一") {
			t.Fatalf("手风琴切换后内容二=%v 内容一=%v，want true/false", tt.HasText("内容二"), tt.HasText("内容一"))
		}
		checkHeader(t, tt, "第一项")
		checkHeader(t, tt, "第二项")
		checkContentDefault(t, tt, "内容二")
	})

	t.Run("collapsible_native", func(t *testing.T) {
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.Collapsible(c, "高级设置", func() {
					ant.Paragraph(c, "折叠内容")
				}, ant.CollapsibleDefaultOpen())
			})
		}, 520, 320)
		settle(tt)
		checkHeader(t, tt, "高级设置")
		checkContentDefault(t, tt, "折叠内容")

		if err := tt.Click("高级设置"); err != nil {
			t.Fatalf("点击 Collapsible 高级设置失败: %v", err)
		}
		tt.Advance(600 * time.Millisecond)
		tt.Frame()
		if tt.HasText("折叠内容") {
			t.Fatal("点击 Collapsible 后内容未收起")
		}
		checkHeader(t, tt, "高级设置")
		if err := tt.Click("高级设置"); err != nil {
			t.Fatalf("再次点击 Collapsible 高级设置失败: %v", err)
		}
		tt.Advance(600 * time.Millisecond)
		tt.Frame()
		if !tt.HasText("折叠内容") {
			t.Fatal("再次点击 Collapsible 后内容未展开")
		}
		checkContentDefault(t, tt, "折叠内容")
	})

	t.Run("accordion_native", func(t *testing.T) {
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.Accordion(c, func() {
					ant.AccordionItem(c, "甲", func() {
						ant.Paragraph(c, "甲内容")
					}, ant.CollapsibleDefaultOpen())
					ant.AccordionItem(c, "乙", func() {
						ant.Paragraph(c, "乙内容")
					})
				})
			})
		}, 520, 420)
		settle(tt)
		checkHeader(t, tt, "甲")
		checkHeader(t, tt, "乙")
		checkContentDefault(t, tt, "甲内容")
		if tt.HasText("乙内容") {
			t.Fatal("Accordion 乙初始不应展开")
		}
		if err := tt.Click("乙"); err != nil {
			t.Fatalf("点击 Accordion 乙失败: %v", err)
		}
		tt.Advance(600 * time.Millisecond)
		tt.Frame()
		if !tt.HasText("乙内容") || !tt.HasText("甲内容") {
			t.Fatalf("点击 Accordion 乙后 甲=%v 乙=%v，want 两者都可见", tt.HasText("甲内容"), tt.HasText("乙内容"))
		}
		checkHeader(t, tt, "甲")
		checkHeader(t, tt, "乙")
		checkContentDefault(t, tt, "乙内容")
	})

	t.Run("controlled_and_nil_content", func(t *testing.T) {
		keys := []string{"基础设置"}
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.Collapse(c, []ant.CollapseItem{
					{Header: "基础设置", Content: func() { ant.Paragraph(c, "基础内容") }},
					{Header: "无内容项"},
				}, ant.CollapseActiveKeys(&keys))
			})
		}, 520, 420)
		settle(tt)
		checkHeader(t, tt, "基础设置")
		checkHeader(t, tt, "无内容项")
		checkContentDefault(t, tt, "基础内容")

		if err := tt.Click("无内容项"); err != nil {
			t.Fatalf("点击受控无内容项失败: %v", err)
		}
		tt.Frame()
		checkHeader(t, tt, "无内容项")
		found := false
		for _, k := range keys {
			if k == "无内容项" {
				found = true
			}
		}
		if !found {
			t.Fatalf("点击后 CollapseActiveKeys=%v 未包含无内容项", keys)
		}
	})
}
