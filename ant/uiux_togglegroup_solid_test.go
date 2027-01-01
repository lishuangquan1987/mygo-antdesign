package ant_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

func uiuxToggleLightest(tt *ui.Tester, r ui.Rect) color.RGBA {
	best := color.RGBA{}
	bestSum := -1
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			p := tt.Image().RGBAAt(x, y)
			if s := int(p.R) + int(p.G) + int(p.B); s > bestSum {
				best, bestSum = p, s
			}
		}
	}
	return best
}

// TestUIUXMotionToggleGroupSolid：antd 6.7.2 Radio.Group
// buttonStyle="solid"（v2 ToggleGroupSolid）：选中项实底 colorPrimary
// + colorTextLightSolid（v1 AccentText），hover 取 colorPrimaryHover，
// active 取 colorPrimaryActive；背景与文字颜色走 200ms CSS ease，
// border-color 不在 transition-property（立即取目标色）。未选中态仍为
// colorBgContainer / colorBorder，hover/pressed 仅文字主色。
func TestUIUXMotionToggleGroupSolid(t *testing.T) {
	t.Run("selected_hover_pressed", func(t *testing.T) {
		selected := 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.ToggleGroup(c, &selected, []string{"左", "中", "右"}, ant.ToggleGroupSolid())
			})
		}, 420, 140)
		r, ok := tt.Find("左")
		if !ok {
			t.Fatal("找不到已选中的 ToggleGroup 文字")
		}
		probe := ui.Point{X: r.X - 8, Y: r.Y + r.H/2}
		border := ui.Point{X: r.X - 17, Y: r.Y + r.H/2}
		bg := func() color.RGBA { return tt.Image().RGBAAt(int(probe.X), int(probe.Y)) }
		bdr := func() color.RGBA { return tt.Image().RGBAAt(int(border.X), int(border.Y)) }
		if got := bg(); !uiuxMotionRGB(got, 22, 119, 255) {
			t.Fatalf("ToggleGroupSolid 选中底 = %v，want colorPrimary #1677ff", got)
		}
		if got := bdr(); !uiuxMotionRGB(got, 22, 119, 255) {
			t.Fatalf("ToggleGroupSolid 选中描边 = %v，want colorPrimary #1677ff", got)
		}
		if got := uiuxToggleLightest(tt, r); !uiuxMotionRGB(got, 255, 255, 255) {
			t.Fatalf("ToggleGroupSolid 选中文字最亮像素 = %v，want AccentText 白", got)
		}
		if tt.FramePending() {
			t.Fatal("ToggleGroupSolid 初始静止帧不应请求帧")
		}
		tt.Move(probe.X, probe.Y)
		if !tt.FramePending() {
			t.Fatal("ToggleGroupSolid 选中 hover 未启动背景过渡")
		}
		if got := bg(); !uiuxMotionRGB(got, 22, 119, 255) {
			t.Fatalf("ToggleGroupSolid hover 首帧已跳色：%v", got)
		}
		if got := bdr(); !uiuxMotionRGB(got, 64, 150, 255) {
			t.Fatalf("ToggleGroupSolid hover 描边 = %v，want 立即 colorPrimaryHover #4096ff", got)
		}
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		if got := bg(); !uiuxMotionNearRGB(got, 51, 140, 255, 2) {
			t.Fatalf("ToggleGroupSolid hover 80ms 底 = %v，want ≈ rgb(51 140 255)（CSS ease）", got)
		}
		if !tt.FramePending() {
			t.Fatal("ToggleGroupSolid hover 过渡中应继续请求帧")
		}
		tt.Advance(240 * time.Millisecond)
		tt.Frame()
		if got := bg(); !uiuxMotionRGB(got, 64, 150, 255) {
			t.Fatalf("ToggleGroupSolid hover 320ms 底 = %v，want colorPrimaryHover #4096ff", got)
		}
		if got := uiuxToggleLightest(tt, r); !uiuxMotionRGB(got, 255, 255, 255) {
			t.Fatalf("ToggleGroupSolid hover 文字应保持 AccentText 白，got %v", got)
		}
		if tt.FramePending() {
			t.Fatal("ToggleGroupSolid hover 过渡结束后仍请求帧")
		}
		tt.Press(probe.X, probe.Y)
		tt.Frame()
		if got := bg(); !uiuxMotionRGB(got, 64, 150, 255) {
			t.Fatalf("ToggleGroupSolid 按下首帧已跳色：%v", got)
		}
		if got := bdr(); !uiuxMotionRGB(got, 9, 88, 217) {
			t.Fatalf("ToggleGroupSolid 按下描边 = %v，want 立即 colorPrimaryActive #0958d9", got)
		}
		if !tt.FramePending() {
			t.Fatal("ToggleGroupSolid 按下未启动背景过渡")
		}
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		if got := bg(); !uiuxMotionNearRGB(got, 26, 108, 229, 2) {
			t.Fatalf("ToggleGroupSolid 按下 80ms 底 = %v，want ≈ rgb(26 108 229)", got)
		}
		tt.Advance(160 * time.Millisecond)
		tt.Frame()
		if got := bg(); !uiuxMotionRGB(got, 9, 88, 217) {
			t.Fatalf("ToggleGroupSolid 按下 240ms 底 = %v，want colorPrimaryActive #0958d9", got)
		}
		if got := uiuxToggleLightest(tt, r); !uiuxMotionRGB(got, 255, 255, 255) {
			t.Fatalf("ToggleGroupSolid 按下文字应保持 AccentText 白，got %v", got)
		}
		if tt.FramePending() {
			t.Fatal("ToggleGroupSolid 按下过渡结束后仍请求帧")
		}
		tt.CancelPress()
		tt.Frame()
		if got := bdr(); !uiuxMotionRGB(got, 64, 150, 255) {
			t.Fatalf("ToggleGroupSolid 取消按下描边 = %v，want 立即回 hover", got)
		}
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		if got := bg(); !uiuxMotionNearRGB(got, 47, 130, 243, 2) {
			t.Fatalf("ToggleGroupSolid 取消按下 80ms 底 = %v，want ≈ rgb(47 130 243)", got)
		}
		tt.Advance(240 * time.Millisecond)
		tt.Frame()
		if got := bg(); !uiuxMotionRGB(got, 64, 150, 255) {
			t.Fatalf("ToggleGroupSolid 取消按下后底 = %v，want 回 hover #4096ff", got)
		}
		if got := uiuxToggleLightest(tt, r); !uiuxMotionRGB(got, 255, 255, 255) {
			t.Fatalf("ToggleGroupSolid 取消按下后文字应保持 AccentText 白，got %v", got)
		}
		if tt.FramePending() {
			t.Fatal("ToggleGroupSolid 取消按下过渡结束后仍请求帧")
		}
	})

	t.Run("selection_change_transitions", func(t *testing.T) {
		selected := 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.ToggleGroup(c, &selected, []string{"左", "中", "右"}, ant.ToggleGroupSolid())
			})
		}, 420, 140)
		tt.Move(2, 2)
		tt.Frame()
		r0, ok0 := tt.Find("左")
		r1, ok1 := tt.Find("中")
		if !ok0 || !ok1 {
			t.Fatal("找不到 ToggleGroupSolid 按钮文字")
		}
		p0 := ui.Point{X: r0.X - 8, Y: r0.Y + r0.H/2}
		p1 := ui.Point{X: r1.X - 8, Y: r1.Y + r1.H/2}
		at := func(p ui.Point) color.RGBA {
			return tt.Image().RGBAAt(int(p.X), int(p.Y))
		}
		if got := at(p0); !uiuxMotionRGB(got, 22, 119, 255) {
			t.Fatalf("切换前旧选中底 = %v，want 主色 #1677ff", got)
		}
		if got := at(p1); !uiuxMotionRGB(got, 255, 255, 255) {
			t.Fatalf("切换前新选中底 = %v，want 白底", got)
		}
		if err := tt.Click("中"); err != nil {
			t.Fatalf("点击 ToggleGroup 中项失败：%v", err)
		}
		if selected != 1 {
			t.Fatalf("点击后 ToggleGroup 选中 = %d，want 1", selected)
		}
		tt.Move(2, 2)
		tt.Frame()
		if !tt.FramePending() {
			t.Fatal("ToggleGroupSolid 切换选中未启动背景过渡")
		}
		if got := at(p0); !uiuxMotionRGB(got, 22, 119, 255) {
			t.Fatalf("切换 t=0 旧选中底已跳色：%v", got)
		}
		if got := at(p1); !uiuxMotionRGB(got, 255, 255, 255) {
			t.Fatalf("切换 t=0 新选中底已跳色：%v", got)
		}
		if got := tt.Image().RGBAAt(int(r0.X-17), int(r0.Y+r0.H/2)); !uiuxMotionRGB(got, 217, 217, 217) {
			t.Fatalf("切换 t=0 旧选中描边 = %v，want 立即 colorBorder #d9d9d9", got)
		}
		if got := tt.Image().RGBAAt(int(r1.X-17), int(r1.Y+r1.H/2)); !uiuxMotionRGB(got, 22, 119, 255) {
			t.Fatalf("切换 t=0 新选中描边 = %v，want 立即主色 #1677ff", got)
		}
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		if got := at(p0); !uiuxMotionNearRGB(got, 181, 212, 255, 2) {
			t.Fatalf("切换 80ms 旧选中底 = %v，want ≈ rgb(181 212 255)（CSS ease）", got)
		}
		if got := at(p1); !uiuxMotionNearRGB(got, 96, 162, 255, 2) {
			t.Fatalf("切换 80ms 新选中底 = %v，want ≈ rgb(96 162 255)（CSS ease）", got)
		}
		// 新选中文字也要从 #1f1f1f 补间到 AccentText，不能在选中瞬间直接
		// 变白。用“最亮像素未到纯白”而不是固定 AA 混色值：该像素是字形
		// 覆盖度与底色的混合，跨平台字体栅格化不宜锁死精确 RGB。
		if got := uiuxToggleLightest(tt, r1); uiuxMotionRGB(got, 255, 255, 255) {
			t.Fatalf("切换 80ms 新选中文字最亮像素已到纯白 %v，文字未走 200ms 补间", got)
		}
		tt.Advance(240 * time.Millisecond)
		tt.Frame()
		if got := at(p0); !uiuxMotionRGB(got, 255, 255, 255) {
			t.Fatalf("切换后旧选中底 = %v，want 白底", got)
		}
		if got := at(p1); !uiuxMotionRGB(got, 22, 119, 255) {
			t.Fatalf("切换后新选中底 = %v，want 主色 #1677ff", got)
		}
		if got := uiuxToggleLightest(tt, r1); !uiuxMotionRGB(got, 255, 255, 255) {
			t.Fatalf("切换后新选中文字应最终为 AccentText 白，got %v", got)
		}
		if tt.FramePending() {
			t.Fatal("ToggleGroupSolid 切换选中过渡结束后仍请求帧")
		}
	})

	t.Run("unselected_hover_keeps_surface", func(t *testing.T) {
		selected := 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.ToggleGroup(c, &selected, []string{"左", "中", "右"}, ant.ToggleGroupSolid())
			})
		}, 420, 140)
		r, ok := tt.Find("中")
		if !ok {
			t.Fatal("找不到未选中的 ToggleGroup 文字")
		}
		bx, by := uiuxToggleDarkest(tt, r)
		text := func() color.RGBA { return tt.Image().RGBAAt(bx, by) }
		probe := ui.Point{X: r.X - 8, Y: r.Y + r.H/2}
		if got := tt.Image().RGBAAt(int(probe.X), int(probe.Y)); !uiuxMotionRGB(got, 255, 255, 255) {
			t.Fatalf("ToggleGroupSolid 未选中底 = %v，want colorBgContainer 白", got)
		}
		if got := text(); !uiuxMotionRGB(got, 31, 31, 31) {
			t.Fatalf("ToggleGroupSolid 未选中文字最深像素 = %v，want #1f1f1f", got)
		}
		tt.Move(probe.X, probe.Y)
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		if got := text(); !uiuxMotionNearRGB(got, 25, 91, 184, 2) {
			t.Fatalf("ToggleGroupSolid 未选中 hover 80ms 文字 = %v，want ≈ rgb(25 91 184)", got)
		}
		tt.Advance(240 * time.Millisecond)
		tt.Frame()
		if got := text(); !uiuxMotionRGB(got, 22, 119, 255) {
			t.Fatalf("ToggleGroupSolid 未选中 hover 文字 = %v，want 主色 #1677ff", got)
		}
		if got := tt.Image().RGBAAt(int(probe.X), int(probe.Y)); !uiuxMotionRGB(got, 255, 255, 255) {
			t.Fatalf("ToggleGroupSolid 未选中 hover 时底不应变：%v", got)
		}
		// 中项左接缝被已选中的左项主色覆盖；用其中项顶部自己的描边测未选中色。
		if got := tt.Image().RGBAAt(int(r.X+2), int(r.Y-6)); !uiuxMotionRGB(got, 217, 217, 217) {
			t.Fatalf("ToggleGroupSolid 未选中 hover 描边 = %v，want 保持 colorBorder #d9d9d9", got)
		}
	})

	t.Run("unrelated_shared_options_do_not_enable_solid", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			opt  ant.ControlOption
		}{
			{"primary", ant.Primary()},
			{"button_variant_solid", ant.ButtonVariant(ant.VariantSolid)},
		} {
			t.Run(tc.name, func(t *testing.T) {
				selected := 0
				tt := ui.NewTester(func(c *ui.Context) {
					ant.Apply(c, ant.Light())
					ui.Column(c).Padding(24).Children(func() {
						ant.ToggleGroup(c, &selected, []string{"左", "中", "右"}, tc.opt)
					})
				}, 420, 140)
				r, ok := tt.Find("左")
				if !ok {
					t.Fatal("找不到 ToggleGroup 文字")
				}
				probe := ui.Point{X: r.X - 8, Y: r.Y + r.H/2}
				if got := tt.Image().RGBAAt(int(probe.X), int(probe.Y)); !uiuxMotionRGB(got, 255, 255, 255) {
					t.Fatalf("ToggleGroup 传 %s 后选中底 = %v，want 仍为默认 outline 白底（该共享选项仍不生效）", tc.name, got)
				}
			})
		}
	})
}
