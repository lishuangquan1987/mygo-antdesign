package ant_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXCarouselCursor：antd 6.7.2 carousel/style/index.js:97-110 的
// .slick-prev/.slick-next cursor:pointer；:203-217 的 slick-dots li::after
// 与 :218-230 的 li button 都是 pointer（裸 li 本身没有）。v1 Carousel 的
// arrows 是 ButtonBase（两个各 32×32），dots 是外层 16×12 命中区 ButtonBase
// （内层视觉 16×3 胶囊）；此前 cursor 全 default(0)。本轮只给已有点击节点
// 根加 pointer，未改动画、点击、样式或 API。
// 边界：v1 Carousel 没有 disabled API；arrows/dots 仅 len(pages)>1 时存在
// （既有逻辑，未改）；antd slick-disabled 节点 v1 无对应。dots 的 gap 在
// v1 是不可点的本地命中几何（antd button::after 负 inset 会扩进 gap 并
// 继承 pointer），gap Default 断言只防 v1 行/根被整体误设，不声称与 antd
// 的 gap 严格同构。
func TestUIUXCarouselCursor(t *testing.T) {
	settle := func(tt *ui.Tester) {
		for i := 0; i < 3; i++ {
			tt.Frame()
		}
	}
	checkBounds := func(t *testing.T, tt *ui.Tester, label string, b ui.Rect, want ui.Cursor) {
		t.Helper()
		if b.W <= 0 || b.H <= 0 {
			t.Fatalf("%s bounds 不可见 =%+v", label, b)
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
			if got := tt.Cursor(); got != want {
				t.Fatalf("%s (%.1f,%.1f) cursor = %v，want %v", label, p.X, p.Y, got, want)
			}
		}
	}
	checkControl := func(t *testing.T, tt *ui.Tester, name string) ui.Rect {
		t.Helper()
		info, ok := tt.Access(name)
		if !ok {
			t.Fatalf("找不到 Carousel 点击节点 %q", name)
		}
		if info.Disabled || !info.Focusable {
			t.Fatalf("%q Disabled=%v Focusable=%v，want false/true", name, info.Disabled, info.Focusable)
		}
		checkBounds(t, tt, name, info.Bounds, ui.CursorPointer)
		return info.Bounds
	}
	pageList := func(c *ui.Context) []func() {
		return []func(){
			func() { ant.Paragraph(c, "页一内容") },
			func() { ant.Paragraph(c, "页二内容") },
			func() { ant.Paragraph(c, "页三内容") },
		}
	}

	t.Run("arrows_and_dots", func(t *testing.T) {
		index := 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.Carousel(c, pageList(c), ant.CarouselHeight(20),
					ant.CarouselArrows(), ant.CarouselCurrent(&index))
			})
		}, 520, 320)
		settle(tt)

		all := []string{"上一页", "下一页", "第 1 页", "第 2 页", "第 3 页"}
		checkAll := func() {
			t.Helper()
			for _, name := range all {
				checkControl(t, tt, name)
			}
		}
		checkAll()
		// dots 之间是 Row 的背景（v1 本地 geometry），不应被整体设成 pointer。
		b0 := checkControl(t, tt, "第 1 页")
		b1 := checkControl(t, tt, "第 2 页")
		tt.Move((b0.X+b0.W+b1.X)/2, b0.Y+b0.H/2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorDefault {
			t.Fatalf("dots 间隙 cursor = %v，want CursorDefault", got)
		}
		// page 内容区不是控件：cursor 应保持 default，防把 pointer 铺满整个 page；
		// 同时采样文字 bounds 中心，防只给文字/内容包裹设 pointer。
		content, ok := tt.Access("页一内容")
		if !ok {
			t.Fatal("找不到页一内容")
		}
		for _, p := range []ui.Point{
			{X: content.Bounds.X - 20, Y: content.Bounds.Y + content.Bounds.H/2},
			{X: content.Bounds.X + content.Bounds.W/2, Y: content.Bounds.Y + content.Bounds.H/2},
		} {
			tt.Move(p.X, p.Y)
			tt.Frame()
			if got := tt.Cursor(); got != ui.CursorDefault {
				t.Fatalf("Carousel page 内容区 (%.1f,%.1f) cursor = %v，want CursorDefault", p.X, p.Y, got)
			}
		}

		if err := tt.Click("下一页"); err != nil {
			t.Fatalf("点击下一页失败: %v", err)
		}
		tt.Frame()
		if index != 1 || !tt.HasText("页二内容") {
			t.Fatalf("下一页后 index=%d HasText(页二内容)=%v，want 1/true", index, tt.HasText("页二内容"))
		}
		checkAll()
		if err := tt.Click("第 3 页"); err != nil {
			t.Fatalf("点击第 3 页失败: %v", err)
		}
		tt.Frame()
		if index != 2 || !tt.HasText("页三内容") {
			t.Fatalf("点第 3 页后 index=%d HasText(页三内容)=%v，want 2/true", index, tt.HasText("页三内容"))
		}
		checkAll()
		if err := tt.Click("上一页"); err != nil {
			t.Fatalf("点击上一页失败: %v", err)
		}
		tt.Frame()
		if index != 1 {
			t.Fatalf("上一页后 index=%d，want 1", index)
		}
		checkAll()
	})

	t.Run("dots_only", func(t *testing.T) {
		index := 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.Carousel(c, pageList(c), ant.CarouselHeight(16), ant.CarouselCurrent(&index))
			})
		}, 520, 280)
		settle(tt)
		for _, name := range []string{"第 1 页", "第 2 页", "第 3 页"} {
			checkControl(t, tt, name)
		}
		if _, ok := tt.Access("上一页"); ok {
			t.Fatal("未传 CarouselArrows 却出现上一页节点")
		}
		if _, ok := tt.Access("下一页"); ok {
			t.Fatal("未传 CarouselArrows 却出现下一页节点")
		}
	})

	t.Run("arrows_only", func(t *testing.T) {
		index := 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.Carousel(c, pageList(c), ant.CarouselHeight(16),
					ant.CarouselArrows(), ant.CarouselDots(false), ant.CarouselCurrent(&index))
			})
		}, 520, 280)
		settle(tt)
		for _, name := range []string{"上一页", "下一页"} {
			checkControl(t, tt, name)
		}
		if _, ok := tt.Access("第 1 页"); ok {
			t.Fatal("CarouselDots(false) 却出现第 1 页节点")
		}
	})
}
