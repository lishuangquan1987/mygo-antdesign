package ant_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

func uiuxToggleDarkest(tt *ui.Tester, r ui.Rect) (int, int) {
	bx, by, sum := 0, 0, 999
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			p := tt.Image().RGBAAt(x, y)
			if v := int(p.R) + int(p.G) + int(p.B); v < sum {
				sum, bx, by = v, x, y
			}
		}
	}
	return bx, by
}

// TestUIUXMotionToggleStateColorTransition：antd 6.7.2 Radio.Button wrapper
// 的 color / background-color / box-shadow 为 200ms（未写 timing-function →
// CSS 默认 ease），border-color 不在 transition-property（直接取目标色）。
// Toggle 是 v2 同口径的 solid 选中态：选中主色实底、hover 取
// colorPrimaryHover、按下取 colorPrimaryActive，取消按下回 hover；未选中
// hover 只把文字变主色（描边仍 colorBorder），文字色由 AnimateColor 补间。
// 子测都紧接 NewTester 的首帧直接操作，没有额外 idle Frame。
func TestUIUXMotionToggleStateColorTransition(t *testing.T) {
	t.Run("selected hover and pressed", func(t *testing.T) {
		on := true
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.Toggle(c, &on, "B")
			})
		}, 240, 120)
		r, ok := tt.Find("B")
		if !ok {
			t.Fatal("找不到 Toggle 文字")
		}
		probe := ui.Point{X: r.X - 6, Y: r.Y + r.H/2}
		px := func() color.RGBA {
			return tt.Image().RGBAAt(int(probe.X), int(probe.Y))
		}
		if got := px(); !uiuxMotionRGB(got, 22, 119, 255) {
			t.Fatalf("Toggle 选中初始底 = %v，want 主色 #1677ff", got)
		}
		if tt.FramePending() {
			t.Fatal("Toggle 启动首帧后不应有残留帧请求")
		}
		tt.Move(probe.X, probe.Y)
		if !tt.FramePending() {
			t.Fatal("Toggle 启动首帧后直接 hover 未启动 200ms 过渡")
		}
		if got := px(); !uiuxMotionRGB(got, 22, 119, 255) {
			t.Fatalf("Toggle hover 首帧已起跳：%v", got)
		}
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		if got := px(); !uiuxMotionNearRGB(got, 51, 140, 255, 2) {
			t.Fatalf("Toggle hover 80ms 底 = %v，want ≈ rgb(51 140 255)（CSS ease）", got)
		}
		if !tt.FramePending() {
			t.Fatal("Toggle hover 过渡中应继续请求帧")
		}
		tt.Advance(240 * time.Millisecond)
		tt.Frame()
		if got := px(); !uiuxMotionRGB(got, 64, 150, 255) {
			t.Fatalf("Toggle hover 320ms 底 = %v，want colorPrimaryHover #4096ff", got)
		}
		if tt.FramePending() {
			t.Fatal("Toggle hover 结束后仍请求帧")
		}
		tt.Press(probe.X, probe.Y)
		tt.Frame()
		if got := px(); !uiuxMotionRGB(got, 64, 150, 255) {
			t.Fatalf("Toggle 按下首帧已起跳：%v", got)
		}
		if !tt.FramePending() {
			t.Fatal("Toggle 按下未启动到 colorPrimaryActive 的过渡")
		}
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		if got := px(); !uiuxMotionNearRGB(got, 26, 108, 229, 2) {
			t.Fatalf("Toggle 按下 80ms 底 = %v，want ≈ rgb(26 108 229)（CSS ease）", got)
		}
		tt.Advance(160 * time.Millisecond)
		tt.Frame()
		if got := px(); !uiuxMotionRGB(got, 9, 88, 217) {
			t.Fatalf("Toggle 按下 240ms 底 = %v，want colorPrimaryActive #0958d9", got)
		}
		if tt.FramePending() {
			t.Fatal("Toggle 按下过渡结束后仍请求帧")
		}
		tt.CancelPress()
		tt.Frame()
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		if got := px(); !uiuxMotionNearRGB(got, 47, 130, 243, 2) {
			t.Fatalf("Toggle 取消按下 80ms 底 = %v，want ≈ rgb(47 130 243)（补回 hover）", got)
		}
		tt.Advance(240 * time.Millisecond)
		tt.Frame()
		if got := px(); !uiuxMotionRGB(got, 64, 150, 255) {
			t.Fatalf("Toggle 取消按下后底 = %v，want 回到 hover #4096ff", got)
		}
		if tt.FramePending() {
			t.Fatal("Toggle 取消按下过渡结束后仍请求帧")
		}
		if !on {
			t.Fatal("取消按下不应改变 Toggle 选中值")
		}
	})

	t.Run("unselected hover text", func(t *testing.T) {
		on := false
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.Toggle(c, &on, "关闭")
			})
		}, 240, 120)
		r, ok := tt.Find("关闭")
		if !ok {
			t.Fatal("找不到 Toggle 文字")
		}
		bx, by := uiuxToggleDarkest(tt, r)
		text := func() color.RGBA { return tt.Image().RGBAAt(bx, by) }
		probe := ui.Point{X: r.X - 6, Y: r.Y + r.H/2}
		if got := tt.Image().RGBAAt(int(probe.X), int(probe.Y)); !uiuxMotionRGB(got, 255, 255, 255) {
			t.Fatalf("Toggle 未选中底 = %v，want colorBgContainer 白", got)
		}
		if got := text(); !uiuxMotionRGB(got, 31, 31, 31) {
			t.Fatalf("Toggle 未选中文字最深像素 = %v，want #1f1f1f", got)
		}
		tt.Move(probe.X, probe.Y)
		if !tt.FramePending() {
			t.Fatal("Toggle 未选中 hover 未启动文字色过渡")
		}
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		if got := text(); !uiuxMotionNearRGB(got, 25, 91, 184, 2) {
			t.Fatalf("Toggle 未选中 hover 80ms 文字 = %v，want ≈ rgb(25 91 184)（CSS ease）", got)
		}
		tt.Advance(240 * time.Millisecond)
		tt.Frame()
		if got := text(); !uiuxMotionRGB(got, 22, 119, 255) {
			t.Fatalf("Toggle 未选中 hover 320ms 文字 = %v，want #1677ff", got)
		}
		if got := tt.Image().RGBAAt(int(probe.X), int(probe.Y)); !uiuxMotionRGB(got, 255, 255, 255) {
			t.Fatalf("Toggle 未选中 hover 时底不应改变：%v", got)
		}
		if got := tt.Image().RGBAAt(int(r.X-13), int(r.Y+r.H/2)); !uiuxMotionRGB(got, 217, 217, 217) {
			t.Fatalf("Toggle 未选中 hover 时描边 = %v，want 保持 colorBorder #d9d9d9", got)
		}
		if tt.FramePending() {
			t.Fatal("Toggle 文字 hover 过渡结束后仍请求帧")
		}
	})

	t.Run("click toggles with transition", func(t *testing.T) {
		on := false
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.Toggle(c, &on, "关闭")
			})
		}, 240, 120)
		r, ok := tt.Find("关闭")
		if !ok {
			t.Fatal("找不到 Toggle 文字")
		}
		probe := ui.Point{X: r.X - 6, Y: r.Y + r.H/2}
		px := func() color.RGBA {
			return tt.Image().RGBAAt(int(probe.X), int(probe.Y))
		}
		if err := tt.Click("关闭"); err != nil {
			t.Fatalf("点击 Toggle 失败：%v", err)
		}
		if !on {
			t.Fatal("点击后 Toggle 未切换为选中")
		}
		if !tt.FramePending() {
			t.Fatal("点击切换后未启动颜色过渡（首帧应保持旧色）")
		}
		if got := px(); !uiuxMotionRGB(got, 255, 255, 255) {
			t.Fatalf("点击切换 t=0 已跳成目标色：%v", got)
		}
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		// 指针仍在按钮上，solid 选中目标为 colorPrimaryHover；255→64/150/255
		// 的 CSS ease(0.4)=0.6825 在 80ms 得到约 125,183,255。
		if got := px(); !uiuxMotionNearRGB(got, 125, 183, 255, 2) {
			t.Fatalf("点击切换 80ms 底 = %v，want ≈ rgb(125 183 255)（CSS ease）", got)
		}
		if !tt.FramePending() {
			t.Fatal("点击切换过渡中应继续请求帧")
		}
		tt.Advance(240 * time.Millisecond)
		tt.Frame()
		if got := px(); !uiuxMotionRGB(got, 64, 150, 255) {
			t.Fatalf("点击切换 320ms 底 = %v，want 悬停选中色 colorPrimaryHover", got)
		}
		if tt.FramePending() {
			t.Fatal("点击切换过渡结束后仍请求帧")
		}
		if err := tt.Click("关闭"); err != nil {
			t.Fatalf("再次点击 Toggle 失败：%v", err)
		}
		if on {
			t.Fatal("再次点击后 Toggle 未切回未选中")
		}
		if !tt.FramePending() {
			t.Fatal("点击关→开→关后未启动回白底的过渡")
		}
		if got := px(); !uiuxMotionRGB(got, 64, 150, 255) {
			t.Fatalf("关→开→关 t=0 已跳成白底：%v", got)
		}
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		if got := px(); !uiuxMotionNearRGB(got, 194, 222, 255, 2) {
			t.Fatalf("关→开→关 80ms 底 = %v，want ≈ rgb(194 222 255)", got)
		}
		tt.Advance(240 * time.Millisecond)
		tt.Frame()
		if got := px(); !uiuxMotionRGB(got, 255, 255, 255) {
			t.Fatalf("关→开→关 320ms 底 = %v，want 白底", got)
		}
		if tt.FramePending() {
			t.Fatal("关→开→关过渡结束后仍请求帧")
		}
	})
}

// TestUIUXMotionToggleGroupStateColorTransition：antd Radio.Button outline
// （ToggleGroup 当前唯一形态）wrapper 的 color / background / box-shadow
// 200ms CSS ease，border-color 不在 transition-property。未选中 hover/pressed
// 只改文字为主色；选中项文字走主色 → colorPrimaryHover →
// colorPrimaryActive，描边与非首项左侧 1px 接缝按 antd 直接切到目标色
// （::before 无自身 transition）；选中/未选中底色都保持 colorBgContainer。
func TestUIUXMotionToggleGroupStateColorTransition(t *testing.T) {
	t.Run("unselected hover text", func(t *testing.T) {
		selected := 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.ToggleGroup(c, &selected, []string{"左", "中", "右"})
			})
		}, 420, 140)
		r, ok := tt.Find("中")
		if !ok {
			t.Fatal("找不到未选中按钮文字")
		}
		bx, by := uiuxToggleDarkest(tt, r)
		text := func() color.RGBA { return tt.Image().RGBAAt(bx, by) }
		probe := ui.Point{X: r.X - 8, Y: r.Y + r.H/2}
		if got := text(); !uiuxMotionRGB(got, 31, 31, 31) {
			t.Fatalf("ToggleGroup 未选中文字最深像素 = %v，want #1f1f1f", got)
		}
		tt.Move(probe.X, probe.Y)
		if !tt.FramePending() {
			t.Fatal("ToggleGroup 启动首帧后直接 hover 未启动过渡")
		}
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		if got := text(); !uiuxMotionNearRGB(got, 25, 91, 184, 2) {
			t.Fatalf("ToggleGroup 未选中 hover 80ms 文字 = %v，want ≈ rgb(25 91 184)", got)
		}
		if !tt.FramePending() {
			t.Fatal("ToggleGroup hover 过渡中应继续请求帧")
		}
		tt.Advance(240 * time.Millisecond)
		tt.Frame()
		if got := text(); !uiuxMotionRGB(got, 22, 119, 255) {
			t.Fatalf("ToggleGroup 未选中 hover 文字 = %v，want 主色 #1677ff", got)
		}
		if got := tt.Image().RGBAAt(int(probe.X), int(probe.Y)); !uiuxMotionRGB(got, 255, 255, 255) {
			t.Fatalf("ToggleGroup 未选中 hover 时底不应改变：%v", got)
		}
		if tt.FramePending() {
			t.Fatal("ToggleGroup hover 结束后仍请求帧")
		}
	})

	t.Run("selected hover and pressed", func(t *testing.T) {
		selected := 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.ToggleGroup(c, &selected, []string{"左", "中", "右"})
			})
		}, 420, 140)
		r, ok := tt.Find("左")
		if !ok {
			t.Fatal("找不到选中按钮文字")
		}
		bx, by := uiuxToggleDarkest(tt, r)
		border := ui.Point{X: r.X - 17, Y: r.Y + r.H/2}
		probe := ui.Point{X: r.X - 8, Y: r.Y + r.H/2}
		text := func() color.RGBA { return tt.Image().RGBAAt(bx, by) }
		borderPx := func() color.RGBA {
			return tt.Image().RGBAAt(int(border.X), int(border.Y))
		}
		if got := text(); !uiuxMotionRGB(got, 22, 119, 255) {
			t.Fatalf("ToggleGroup 选中文字 = %v，want 主色 #1677ff", got)
		}
		if got := borderPx(); !uiuxMotionRGB(got, 22, 119, 255) {
			t.Fatalf("ToggleGroup 选中描边 = %v，want 主色 #1677ff", got)
		}
		if got := tt.Image().RGBAAt(int(probe.X), int(probe.Y)); !uiuxMotionRGB(got, 255, 255, 255) {
			t.Fatalf("ToggleGroup 选中底 = %v，want 容器白", got)
		}
		tt.Move(probe.X, probe.Y)
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		if got := text(); !uiuxMotionNearRGB(got, 51, 140, 255, 2) {
			t.Fatalf("ToggleGroup 选中 hover 80ms 文字 = %v，want ≈ rgb(51 140 255)", got)
		}
		if got := borderPx(); !uiuxMotionRGB(got, 64, 150, 255) {
			t.Fatalf("ToggleGroup 选中 hover 80ms 描边 = %v，want 直接 colorPrimaryHover #4096ff（antd transition 不含 border-color）", got)
		}
		tt.Advance(240 * time.Millisecond)
		tt.Frame()
		if got := text(); !uiuxMotionRGB(got, 64, 150, 255) {
			t.Fatalf("ToggleGroup 选中 hover 文字 = %v，want colorPrimaryHover #4096ff", got)
		}
		if got := borderPx(); !uiuxMotionRGB(got, 64, 150, 255) {
			t.Fatalf("ToggleGroup 选中 hover 描边 = %v，want colorPrimaryHover #4096ff", got)
		}
		tt.Press(probe.X, probe.Y)
		tt.Frame()
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		if got := text(); !uiuxMotionNearRGB(got, 26, 108, 229, 2) {
			t.Fatalf("ToggleGroup 选中按下 80ms 文字 = %v，want ≈ rgb(26 108 229)", got)
		}
		if got := borderPx(); !uiuxMotionRGB(got, 9, 88, 217) {
			t.Fatalf("ToggleGroup 选中按下 80ms 描边 = %v，want 直接 colorPrimaryActive #0958d9", got)
		}
		tt.Advance(160 * time.Millisecond)
		tt.Frame()
		if got := text(); !uiuxMotionRGB(got, 9, 88, 217) {
			t.Fatalf("ToggleGroup 选中按下文字 = %v，want colorPrimaryActive #0958d9", got)
		}
		if got := borderPx(); !uiuxMotionRGB(got, 9, 88, 217) {
			t.Fatalf("ToggleGroup 选中按下描边 = %v，want colorPrimaryActive #0958d9", got)
		}
		if tt.FramePending() {
			t.Fatal("ToggleGroup 按下过渡结束后仍请求帧")
		}
		tt.CancelPress()
		tt.Frame()
		if got := borderPx(); !uiuxMotionRGB(got, 64, 150, 255) {
			t.Fatalf("ToggleGroup 取消按下描边 = %v，want 立即回 colorPrimaryHover #4096ff", got)
		}
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		if got := text(); !uiuxMotionNearRGB(got, 47, 130, 243, 2) {
			t.Fatalf("ToggleGroup 取消按下 80ms 文字 = %v，want ≈ rgb(47 130 243)", got)
		}
		tt.Advance(240 * time.Millisecond)
		tt.Frame()
		if got := text(); !uiuxMotionRGB(got, 64, 150, 255) {
			t.Fatalf("ToggleGroup 取消按下文字 = %v，want 回 colorPrimaryHover #4096ff", got)
		}
		if tt.FramePending() {
			t.Fatal("ToggleGroup 取消按下过渡结束后仍请求帧")
		}
	})

	t.Run("unselected pressed text", func(t *testing.T) {
		selected := 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.ToggleGroup(c, &selected, []string{"左", "中", "右"})
			})
		}, 420, 140)
		r, ok := tt.Find("中")
		if !ok {
			t.Fatal("找不到未选中按钮文字")
		}
		bx, by := uiuxToggleDarkest(tt, r)
		text := func() color.RGBA { return tt.Image().RGBAAt(bx, by) }
		probe := ui.Point{X: r.X - 8, Y: r.Y + r.H/2}
		tt.Press(probe.X, probe.Y)
		tt.Frame()
		if !tt.FramePending() {
			t.Fatal("ToggleGroup 未选中项直接按下未启动文字色过渡")
		}
		if got := text(); !uiuxMotionRGB(got, 31, 31, 31) {
			t.Fatalf("ToggleGroup 未选中项按下 t=0 文字已起跳：%v", got)
		}
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		if got := text(); !uiuxMotionNearRGB(got, 25, 91, 184, 2) {
			t.Fatalf("ToggleGroup 未选中项按下 80ms 文字 = %v，want ≈ rgb(25 91 184)", got)
		}
		tt.Advance(240 * time.Millisecond)
		tt.Frame()
		if got := text(); !uiuxMotionRGB(got, 22, 119, 255) {
			t.Fatalf("ToggleGroup 未选中项按下文字 = %v，want 主色 #1677ff", got)
		}
		if tt.FramePending() {
			t.Fatal("ToggleGroup 未选中项按下过渡结束后仍请求帧")
		}
		if selected != 0 {
			t.Fatalf("未选中项按下（未松开）不应改变选中值，got %d", selected)
		}
		tt.CancelPress()
		tt.Frame()
	})

	t.Run("selected seam shadow", func(t *testing.T) {
		selected := 1
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.ToggleGroup(c, &selected, []string{"左", "中", "右"})
			})
		}, 420, 140)
		r, ok := tt.Find("中")
		if !ok {
			t.Fatal("找不到选中按钮文字")
		}
		seam := ui.Point{X: r.X - 17, Y: r.Y + r.H/2}
		probe := ui.Point{X: r.X + 8, Y: r.Y + r.H/2}
		seamPx := func() color.RGBA {
			return tt.Image().RGBAAt(int(seam.X), int(seam.Y))
		}
		if got := seamPx(); !uiuxMotionRGB(got, 22, 119, 255) {
			t.Fatalf("ToggleGroup 选中中间项左侧接缝 = %v，want 主色 #1677ff", got)
		}
		tt.Move(probe.X, probe.Y)
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		if got := seamPx(); !uiuxMotionRGB(got, 64, 150, 255) {
			t.Fatalf("ToggleGroup 接缝 hover = %v，want 直接 colorPrimaryHover #4096ff（::before 无自身过渡）", got)
		}
		tt.Advance(240 * time.Millisecond)
		tt.Frame()
		if got := seamPx(); !uiuxMotionRGB(got, 64, 150, 255) {
			t.Fatalf("ToggleGroup 接缝 hover = %v，want colorPrimaryHover #4096ff", got)
		}
		tt.Press(probe.X, probe.Y)
		tt.Frame()
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		if got := seamPx(); !uiuxMotionRGB(got, 9, 88, 217) {
			t.Fatalf("ToggleGroup 接缝按下 = %v，want 直接 colorPrimaryActive #0958d9", got)
		}
		tt.Advance(160 * time.Millisecond)
		tt.Frame()
		if got := seamPx(); !uiuxMotionRGB(got, 9, 88, 217) {
			t.Fatalf("ToggleGroup 接缝按下 = %v，want colorPrimaryActive #0958d9", got)
		}
		if tt.FramePending() {
			t.Fatal("ToggleGroup 接缝过渡结束后仍请求帧")
		}
		tt.CancelPress()
		tt.Frame()
		if got := seamPx(); !uiuxMotionRGB(got, 64, 150, 255) {
			t.Fatalf("ToggleGroup 接缝取消按下 = %v，want 立即回 colorPrimaryHover #4096ff", got)
		}
	})

	t.Run("selected change transitions", func(t *testing.T) {
		selected := 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.ToggleGroup(c, &selected, []string{"左", "中", "右"})
			})
		}, 420, 140)
		r0, ok0 := tt.Find("左")
		r1, ok1 := tt.Find("中")
		if !ok0 || !ok1 {
			t.Fatal("找不到 ToggleGroup 按钮文字")
		}
		cy := r0.Y + r0.H/2
		oldBorder := ui.Point{X: r0.X - 17, Y: cy}
		newBorder := ui.Point{X: r1.X + 2, Y: r1.Y - 6}
		bx, by := uiuxToggleDarkest(tt, r1)
		newText := ui.Point{X: float32(bx), Y: float32(by)}
		at := func(p ui.Point) color.RGBA {
			return tt.Image().RGBAAt(int(p.X), int(p.Y))
		}
		if got := at(oldBorder); !uiuxMotionRGB(got, 22, 119, 255) {
			t.Fatalf("切换前旧选中描边 = %v，want 主色 #1677ff", got)
		}
		if got := at(newBorder); !uiuxMotionRGB(got, 217, 217, 217) {
			t.Fatalf("切换前新选中顶部描边 = %v，want colorBorder #d9d9d9", got)
		}
		if got := at(newText); !uiuxMotionRGB(got, 31, 31, 31) {
			t.Fatalf("切换前新选中文字 = %v，want #1f1f1f", got)
		}
		if err := tt.Click("中"); err != nil {
			t.Fatalf("点击 ToggleGroup 最近项失败：%v", err)
		}
		if selected != 1 {
			t.Fatalf("点击后 ToggleGroup 选中 = %d，want 1", selected)
		}
		tt.Move(2, 2)
		tt.Frame()
		if !tt.FramePending() {
			t.Fatal("ToggleGroup 切换选中未启动过渡")
		}
		if got := at(oldBorder); !uiuxMotionRGB(got, 217, 217, 217) {
			t.Fatalf("切换 t=0 旧描边 = %v，want 直接 colorBorder #d9d9d9", got)
		}
		if got := at(newBorder); !uiuxMotionRGB(got, 22, 119, 255) {
			t.Fatalf("切换 t=0 新描边 = %v，want 直接主色 #1677ff", got)
		}
		if got := at(newText); !uiuxMotionRGB(got, 31, 31, 31) {
			t.Fatalf("切换 t=0 新文字已起跳：%v", got)
		}
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		if got := at(oldBorder); !uiuxMotionRGB(got, 217, 217, 217) {
			t.Fatalf("ToggleGroup 切换 80ms 旧描边 = %v，want colorBorder #d9d9d9（不补间）", got)
		}
		if got := at(newBorder); !uiuxMotionRGB(got, 22, 119, 255) {
			t.Fatalf("ToggleGroup 切换 80ms 新描边 = %v，want 主色 #1677ff（不补间）", got)
		}
		if got := at(newText); !uiuxMotionNearRGB(got, 25, 91, 184, 2) {
			t.Fatalf("ToggleGroup 切换 80ms 新文字 = %v，want ≈ rgb(25 91 184)", got)
		}
		tt.Advance(240 * time.Millisecond)
		tt.Frame()
		if got := at(oldBorder); !uiuxMotionRGB(got, 217, 217, 217) {
			t.Fatalf("切换后旧选中描边 = %v，want colorBorder #d9d9d9", got)
		}
		if got := at(newBorder); !uiuxMotionRGB(got, 22, 119, 255) {
			t.Fatalf("切换后新选中描边 = %v，want 主色 #1677ff", got)
		}
		if got := at(newText); !uiuxMotionRGB(got, 22, 119, 255) {
			t.Fatalf("切换后新选中文字 = %v，want 主色 #1677ff", got)
		}
		if tt.FramePending() {
			t.Fatal("ToggleGroup 切换选中过渡结束后仍请求帧")
		}
	})
}
