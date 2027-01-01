package ant_test

import (
	"bytes"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// uiuxSegmentedThumbWidth 在轨道范围内逐行找最长近白连续段（不把页面白底
// 算进 thumb）；thumb 顶/底圆角行较短，取最宽行即其核心宽度。左右边界用
// label 文字 bounds 与 11px 项内边距 + 容器 2px padding 推导。
func uiuxSegmentedThumbWidth(tt *ui.Tester, left, right int) int {
	img := tt.Image()
	best := 0
	for y := 0; y < img.Bounds().Dy(); y++ {
		allWhite := true
		for x := left; x < right; x++ {
			c := img.RGBAAt(x, y)
			if c.R < 250 || c.G < 250 || c.B < 250 {
				allWhite = false
				break
			}
		}
		if allWhite {
			continue // 轨道外的页面白底
		}
		start := -1
		for x := left; x < right; x++ {
			c := img.RGBAAt(x, y)
			if c.R >= 250 && c.G >= 250 && c.B >= 250 {
				if start < 0 {
					start = x
				}
			} else if start >= 0 {
				if x-start > best {
					best = x - start
				}
				start = -1
			}
		}
		if start >= 0 && right-start > best {
			best = right - start
		}
	}
	return best
}

// TestUIUXMotionSegmentedHoverPressedTransition：antd 6.7.2 segmented/style
// `::after` 的 opacity/background-color 为 200ms（未写 timing-function →
// CSS 默认 ease）。未选中项 hover 时底变为 colorFillSecondary，按下为
// colorFill；松开补回 hover，移出再回轨道色。选中项不参与 hover/pressed
// 底色（antd 的 :not(.ant-segmented-item-selected) 限定）。文字另有
// `transition: color 200ms`：未选中默认 colorTextLabel（TextMuted 0.65），
// hover / pressed / 选中为 colorText（Text 0.88）。
func TestUIUXMotionSegmentedHoverPressedTransition(t *testing.T) {
	selected := 1
	tt := ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(24).Children(func() {
			ant.Segmented(c, &selected, []string{"一", "二零", "三百三"})
		})
	}, 420, 180)
	for i := 0; i < 3; i++ {
		tt.Frame()
	}
	tt.Move(2, 2)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("静止 Segmented 不应请求帧")
	}
	r, ok := tt.Find("一")
	if !ok {
		t.Fatal("找不到未选中分段「一」")
	}
	probe := ui.Point{X: r.X - 6, Y: r.Y + r.H/2}
	px := func() color.RGBA {
		return tt.Image().RGBAAt(int(probe.X), int(probe.Y))
	}
	if got := px(); !uiuxMotionRGB(got, 245, 245, 245) {
		t.Fatalf("Segmented 未选中项底色 = %v，want 轨道 #f5f5f5", got)
	}
	// 取静止时文字包围盒里最深的抗锯齿内部像素，跟踪同一坐标看 text color 补间。
	bx, by, lum := 0, 0, 999
	for yy := int(r.Y); yy < int(r.Y+r.H); yy++ {
		for xx := int(r.X); xx < int(r.X+r.W); xx++ {
			p := tt.Image().RGBAAt(xx, yy)
			if v := int(p.R) + int(p.G) + int(p.B); v < lum {
				lum, bx, by = v, xx, yy
			}
		}
	}
	if got := tt.Image().RGBAAt(bx, by); !uiuxMotionNearRGB(got, 86, 86, 86, 2) {
		t.Fatalf("未选中分段默认文字最深像素 = %v，want ≈ rgb(86 86 86)（TextMuted 0.65；旧实现误用 Text 0.88）", got)
	}

	tt.Move(probe.X, probe.Y)
	if got := tt.Cursor(); got != ui.CursorPointer {
		t.Fatalf("Segmented 启用未选 item hover cursor = %v，want CursorPointer（antd item 基础规则）", got)
	}
	if got := px(); !uiuxMotionRGB(got, 245, 245, 245) {
		t.Fatalf("Segmented hover 首帧已从轨道色起跳：%v", got)
	}
	if got := tt.Image().RGBAAt(bx, by); !uiuxMotionNearRGB(got, 86, 86, 86, 2) {
		t.Fatalf("Segmented hover 首帧文字已跳到目标色：%v", got)
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	mid := px()
	if uiuxMotionRGB(mid, 245, 245, 245) || uiuxMotionRGB(mid, 240, 240, 240) {
		t.Fatalf("Segmented hover 80ms 仍为端点色 %v（未补间）", mid)
	}
	midText := tt.Image().RGBAAt(bx, by)
	if uiuxMotionNearRGB(midText, 86, 86, 86, 2) || uiuxMotionNearRGB(midText, 29, 29, 29, 2) {
		t.Fatalf("Segmented hover 80ms 文字仍为端点色 %v（color 未补间）", midText)
	}
	if !tt.FramePending() {
		t.Fatal("Segmented hover 200ms 过渡期间应继续请求帧")
	}
	tt.Advance(240 * time.Millisecond)
	tt.Frame()
	if got := px(); !uiuxMotionRGB(got, 240, 240, 240) {
		t.Fatalf("Segmented hover 320ms 底 = %v，want colorFillSecondary #f0f0f0", got)
	}
	if got := tt.Image().RGBAAt(bx, by); !uiuxMotionNearRGB(got, 29, 29, 29, 2) {
		t.Fatalf("Segmented hover 320ms 文字最深像素 = %v，want ≈ rgb(29 29 29)（Text 0.88）", got)
	}
	if tt.FramePending() {
		t.Fatal("Segmented hover 过渡结束后仍请求帧")
	}

	tt.Press(probe.X, probe.Y)
	tt.Frame()
	if got := px(); !uiuxMotionRGB(got, 240, 240, 240) {
		t.Fatalf("Segmented 按下首帧已从 hover 色起跳：%v", got)
	}
	if !tt.FramePending() {
		t.Fatal("Segmented 按下应启动到 colorFill 的 200ms 过渡")
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	// 240→217 的 CSS ease(0.4) = 0.6825，期望 R ≈ 224；若误用
	// motionEaseInOut(0.4)=0.274 则会停在约 234。
	if got := px(); !uiuxMotionNearRGB(got, 224, 224, 224, 2) {
		t.Fatalf("Segmented 按下 80ms 底 = %v，want ≈ rgb(224 224 224)（CSS ease）", got)
	}
	tt.Advance(160 * time.Millisecond)
	tt.Frame()
	if got := px(); !uiuxMotionRGB(got, 217, 217, 217) {
		t.Fatalf("Segmented 按下 240ms 底 = %v，want colorFill #d9d9d9", got)
	}
	if tt.FramePending() {
		t.Fatal("Segmented 按下过渡结束后仍请求帧")
	}
	if selected != 1 {
		t.Fatalf("按下不应改变选中值：got=%d want=1", selected)
	}

	tt.CancelPress()
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	released := px()
	if uiuxMotionRGB(released, 217, 217, 217) || uiuxMotionRGB(released, 240, 240, 240) {
		t.Fatalf("Segmented 取消按下 80ms 仍为端点色 %v（应补回 hover）", released)
	}
	tt.Advance(240 * time.Millisecond)
	tt.Frame()
	if got := px(); !uiuxMotionRGB(got, 240, 240, 240) {
		t.Fatalf("Segmented 取消按下后底 = %v，want 回到 hover #f0f0f0", got)
	}
	if tt.FramePending() {
		t.Fatal("Segmented 取消按下过渡结束后仍请求帧")
	}
	if selected != 1 {
		t.Fatalf("取消按下不应改变选中值：got=%d want=1", selected)
	}

	tt.Move(2, 2)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	r2, ok := tt.Find("二零")
	if !ok {
		t.Fatal("找不到选中分段「二零」")
	}
	selPt := ui.Point{X: r2.X - 6, Y: r2.Y + r2.H/2}
	if got := tt.Image().RGBAAt(int(selPt.X), int(selPt.Y)); !uiuxMotionRGB(got, 255, 255, 255) {
		t.Fatalf("悬停前选中 thumb 应为白色，得到 %v", got)
	}
	tt.Move(selPt.X, selPt.Y)
	tt.Frame()
	if got := tt.Cursor(); got != ui.CursorPointer {
		t.Fatalf("Segmented 启用选中项 hover cursor = %v，want CursorPointer", got)
	}
	if got := tt.Image().RGBAAt(int(selPt.X), int(selPt.Y)); !uiuxMotionRGB(got, 255, 255, 255) {
		t.Fatalf("Segmented 选中项 hover 时不应变灰，thumb 色 = %v", got)
	}
	if tt.FramePending() {
		t.Fatal("Segmented 选中项 hover 不应启动背景过渡")
	}
}

// TestUIUXMotionSegmentedThumbTransition：antd segmented thumb-motion 的
// transform/width 为 300ms motionEaseInOut（显式曲线）。选中从「二零」改到
// 较宽的「三百三」时，t=0 旧 thumb 还在原处，150ms 正在中间，300ms 才到
// 新段且旧段已清空；反向选中更短段同样滑动。标签宽度不同，因此同时校验
// 位置与宽度都在过渡。
func TestUIUXMotionSegmentedThumbTransition(t *testing.T) {
	selected := 1
	tt := ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(24).Children(func() {
			ant.Segmented(c, &selected, []string{"一", "二零", "三百三"})
		})
	}, 420, 180)
	for i := 0; i < 3; i++ {
		tt.Frame()
	}
	r1, ok1 := tt.Find("一")
	r2, ok2 := tt.Find("二零")
	r3, ok3 := tt.Find("三百三")
	if !ok1 || !ok2 || !ok3 {
		t.Fatal("找不到选中或目标分段文字")
	}
	left, right := int(r1.X)-13, int(r3.X+r3.W)+13
	initialWidth := uiuxSegmentedThumbWidth(tt, left, right)
	if initialWidth < 30 || initialWidth > 60 {
		t.Fatalf("初始选中 thumb 宽度 = %d，want 约 50", initialWidth)
	}
	cy := r2.Y + r2.H/2
	oldPt := ui.Point{X: r2.X - 6, Y: cy}
	edgePt := ui.Point{X: r3.X + r3.W + 5, Y: cy}
	nearWhite := func(p ui.Point) bool {
		return uiuxMotionNearRGB(tt.Image().RGBAAt(int(p.X), int(p.Y)), 255, 255, 255, 2)
	}
	if !nearWhite(oldPt) {
		t.Fatal("初始选中 thumb 不在「二零」")
	}
	if nearWhite(edgePt) {
		t.Fatal("初始未选中的「三百三」右缘不应是白色")
	}
	if tt.FramePending() {
		t.Fatal("初始静止的 Segmented 仍在请求帧")
	}

	selected = 2
	tt.Frame()
	if !nearWhite(oldPt) {
		t.Error("切换后 thumb 立即离开旧段（应 300ms 滑动，t=0 仍在旧段）")
	}
	if nearWhite(edgePt) {
		t.Error("t=0 时 thumb 已到达新段（无动画）")
	}
	if !tt.FramePending() {
		t.Fatal("Segmented 切换选中应启动 300ms thumb 过渡")
	}
	if got := uiuxSegmentedThumbWidth(tt, left, right); got != initialWidth {
		t.Fatalf("切换选中 t=0 thumb 宽度立即从 %d 变成 %d（应 300ms 才变）", initialWidth, got)
	}
	tt.Advance(150 * time.Millisecond)
	tt.Frame()
	if nearWhite(oldPt) {
		t.Error("150ms 时 thumb 仍完全留在旧段（应已开始移动）")
	}
	if nearWhite(edgePt) {
		t.Error("150ms 时 thumb 已到新段右缘（应 300ms 才到；动画过短或瞬移）")
	}
	if !tt.FramePending() {
		t.Fatal("Segmented 切换 150ms 时应仍在过渡中")
	}
	midWidth := uiuxSegmentedThumbWidth(tt, left, right)
	tt.Advance(150 * time.Millisecond)
	tt.Frame()
	if nearWhite(oldPt) {
		t.Error("300ms 后旧段仍留着 thumb")
	}
	if !nearWhite(edgePt) {
		t.Error("300ms 后 thumb 未落到新段（宽度或位置未更新）")
	}
	if tt.FramePending() {
		t.Fatal("Segmented thumb 过渡结束后仍请求帧")
	}
	finalWidth := uiuxSegmentedThumbWidth(tt, left, right)
	// 位置与宽度是两条 AnimateTo 通道：150ms 的宽度应是中间值（实测
	// 50→57→64）。若 width 错成 100ms / 直接到位，midWidth 会是 64。
	if midWidth <= initialWidth+2 || midWidth >= finalWidth-2 {
		t.Fatalf("Segmented 150ms thumb 宽 = %d，旧 %d / 终态 %d，未处于宽度中间态", midWidth, initialWidth, finalWidth)
	}

	firstPt := ui.Point{X: r1.X - 6, Y: cy}
	if nearWhite(firstPt) {
		t.Fatal("反向切换前「一」项内应是轨道色")
	}
	selected = 0
	tt.Frame()
	if !nearWhite(edgePt) {
		t.Error("反向切换 t=0 新/旧 thumb 应仍在「三百三」")
	}
	if nearWhite(firstPt) {
		t.Error("反向切换 t=0 thumb 已到「一」")
	}
	if !tt.FramePending() {
		t.Fatal("Segmented 反向切换应启动 300ms thumb 过渡")
	}
	if got := uiuxSegmentedThumbWidth(tt, left, right); got != finalWidth {
		t.Fatalf("反向 t=0 thumb 宽度立即从 %d 变成 %d", finalWidth, got)
	}
	tt.Advance(150 * time.Millisecond)
	tt.Frame()
	if nearWhite(edgePt) {
		t.Error("反向 150ms 时 thumb 已完全离开旧段（应仍在途中）")
	}
	if nearWhite(firstPt) {
		t.Error("反向 150ms 时 thumb 已到更短的新段（应 300ms 才到）")
	}
	revMidWidth := uiuxSegmentedThumbWidth(tt, left, right)
	tt.Advance(150 * time.Millisecond)
	tt.Frame()
	if nearWhite(edgePt) {
		t.Error("反向 300ms 后旧段仍留着 thumb")
	}
	if !nearWhite(firstPt) {
		t.Error("反向 300ms 后 thumb 未落到「一」")
	}
	if tt.FramePending() {
		t.Fatal("Segmented 反向 thumb 过渡结束后仍请求帧")
	}
	revFinalWidth := uiuxSegmentedThumbWidth(tt, left, right)
	if revMidWidth >= finalWidth-2 || revMidWidth <= revFinalWidth+2 {
		t.Fatalf("Segmented 反向 150ms thumb 宽 = %d，旧 %d / 终态 %d，未处于宽度中间态", revMidWidth, finalWidth, revFinalWidth)
	}
}

// TestUIUXMotionSegmentedStartupInteraction：真实窗口只在启动时 build/paint
// 一帧。首次交互不能因为 Transition 尚未注册、thumb AnimateTo 尚未创建而
// 直接跳到目标色/目标位置。三条子测都在 NewTester 后只 tt.Frame() 一次，
// 没有任何 idle Frame 预热。
func TestUIUXMotionSegmentedStartupInteraction(t *testing.T) {
	newSegmented := func(selected *int) *ui.Tester {
		return ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.Segmented(c, selected, []string{"一", "二零", "三百三"})
			})
		}, 420, 180)
	}

	t.Run("first frames identical", func(t *testing.T) {
		selected := 1
		tt := newSegmented(&selected)
		// NewTester 构造时已 build 并 paint 首帧；这里不再 tt.Frame() 预热。
		first := append([]byte(nil), tt.Image().Pix...)
		if tt.FramePending() {
			t.Fatal("首帧后不应有残留补间（fallback 不应让颜色 Transition 误动）")
		}
		tt.Frame()
		if !bytes.Equal(first, tt.Image().Pix) {
			t.Fatal("首帧的 item 选中底回退与第 2 帧 group.Draw thumb 不逐像素一致（会闪烁）")
		}
		if tt.FramePending() {
			t.Fatal("第 2 帧接管 thumb 后仍请求帧")
		}
	})

	t.Run("immediate hover", func(t *testing.T) {
		selected := 1
		tt := newSegmented(&selected)
		r, ok := tt.Find("一")
		if !ok {
			t.Fatal("找不到未选中分段「一」")
		}
		probe := ui.Point{X: r.X - 6, Y: r.Y + r.H/2}
		px := func() color.RGBA {
			return tt.Image().RGBAAt(int(probe.X), int(probe.Y))
		}
		if got := px(); !uiuxMotionRGB(got, 245, 245, 245) {
			t.Fatalf("首帧未选中项底色 = %v，want #f5f5f5", got)
		}
		tt.Move(probe.X, probe.Y)
		if !tt.FramePending() {
			t.Fatal("启动仅 1 帧后首次 hover 未启动 200ms 过渡（Transition 注册太晚）")
		}
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		mid := px()
		if uiuxMotionRGB(mid, 245, 245, 245) || uiuxMotionRGB(mid, 240, 240, 240) {
			t.Fatalf("启动后首次 hover 80ms 已到端点色 %v，未补间", mid)
		}
		if !tt.FramePending() {
			t.Fatal("启动后首次 hover 应持续请求帧到 200ms")
		}
		tt.Advance(240 * time.Millisecond)
		tt.Frame()
		if got := px(); !uiuxMotionRGB(got, 240, 240, 240) {
			t.Fatalf("启动后首次 hover 320ms 底 = %v，want #f0f0f0", got)
		}
		if tt.FramePending() {
			t.Fatal("启动后首次 hover 过渡结束后仍请求帧")
		}
	})

	t.Run("immediate selected change", func(t *testing.T) {
		selected := 0
		tt := newSegmented(&selected)
		r1, ok1 := tt.Find("一")
		r3, ok3 := tt.Find("三百三")
		if !ok1 || !ok3 {
			t.Fatal("找不到分段文字")
		}
		left, right := int(r1.X)-13, int(r3.X+r3.W)+13
		oldWidth := uiuxSegmentedThumbWidth(tt, left, right)
		cy := r1.Y + r1.H/2
		oldPt := ui.Point{X: r1.X - 6, Y: cy}
		newPt := ui.Point{X: r3.X + r3.W + 5, Y: cy}
		nearWhite := func(p ui.Point) bool {
			return uiuxMotionNearRGB(tt.Image().RGBAAt(int(p.X), int(p.Y)), 255, 255, 255, 2)
		}
		if !nearWhite(oldPt) || nearWhite(newPt) {
			t.Fatal("首帧选中 thumb 不在「一」")
		}
		selected = 2
		tt.Frame()
		if !nearWhite(oldPt) || nearWhite(newPt) {
			t.Fatal("启动仅 1 帧后首次切换选中，thumb 直接跳到新段（应 300ms 滑动）")
		}
		if !tt.FramePending() {
			t.Fatal("启动仅 1 帧后首次切换选中未请求 300ms thumb 帧")
		}
		if got := uiuxSegmentedThumbWidth(tt, left, right); got != oldWidth {
			t.Fatalf("首次切换 t=0 thumb 宽 = %d，want 仍 %d", got, oldWidth)
		}
		tt.Advance(150 * time.Millisecond)
		tt.Frame()
		if nearWhite(oldPt) || nearWhite(newPt) {
			t.Fatal("启动后首次切换 150ms 未处于新/旧段中间（位置或时长不对）")
		}
		if !tt.FramePending() {
			t.Fatal("启动后首次切换 150ms 时应仍在过渡中")
		}
		midWidth := uiuxSegmentedThumbWidth(tt, left, right)
		tt.Advance(150 * time.Millisecond)
		tt.Frame()
		if nearWhite(oldPt) || !nearWhite(newPt) {
			t.Fatal("启动后首次切换 300ms 后 thumb 未落到新段")
		}
		if tt.FramePending() {
			t.Fatal("启动后首次切换 thumb 过渡结束后仍请求帧")
		}
		finalWidth := uiuxSegmentedThumbWidth(tt, left, right)
		if midWidth <= oldWidth+2 || midWidth >= finalWidth-2 {
			t.Fatalf("启动后首次切换 150ms thumb 宽 = %d，旧 %d / 终态 %d，宽度未处于中间态", midWidth, oldWidth, finalWidth)
		}
	})
}

// TestUIUXMotionSegmentedLayoutReflow：选中值不变而 Size / 密度 / labels
// 宽度改变时，thumb 必须在下一次 rebuild 就按新布局几何重排（Jump），不能
// 停在旧 bounds 等无关事件，也不能误播 300ms 选中切换动画。
func TestUIUXMotionSegmentedLayoutReflow(t *testing.T) {
	t.Run("size", func(t *testing.T) {
		selected, large := 1, false
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				opts := []ant.ControlOption{}
				if large {
					opts = append(opts, ant.Size(ant.Large))
				}
				ant.Segmented(c, &selected, []string{"一", "二零", "三百三"}, opts...)
			})
		}, 520, 180)
		for i := 0; i < 3; i++ {
			tt.Frame()
		}
		width := func() int {
			first, _ := tt.Find("一")
			last, _ := tt.Find("三百三")
			return uiuxSegmentedThumbWidth(tt, int(first.X)-13, int(last.X+last.W)+13)
		}
		oldW := width()
		large = true
		tt.Frame()
		newW := width()
		if newW <= oldW+2 {
			t.Fatalf("Size 变大后单次 rebuild 的 thumb 宽 = %d，仍为旧 %d（未重排）", newW, oldW)
		}
		if tt.FramePending() {
			t.Fatal("同选中 Size 变化应即时 Jump 到新几何，不应挂起 300ms thumb 补间")
		}
	})

	t.Run("density", func(t *testing.T) {
		selected := 1
		token := ant.Light()
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, token)
			ui.Column(c).Padding(24).Children(func() {
				ant.Segmented(c, &selected, []string{"一", "二零", "三百三"})
			})
		}, 520, 180)
		for i := 0; i < 3; i++ {
			tt.Frame()
		}
		width := func() int {
			first, _ := tt.Find("一")
			last, _ := tt.Find("三百三")
			return uiuxSegmentedThumbWidth(tt, int(first.X)-13, int(last.X+last.W)+13)
		}
		oldW := width()
		token = ant.Light(ant.WithDensity(ant.Compact))
		tt.Frame()
		newW := width()
		if newW >= oldW-2 {
			t.Fatalf("切 Compact 后单次 rebuild 的 thumb 宽 = %d，仍为旧 %d（未重排）", newW, oldW)
		}
		if tt.FramePending() {
			t.Fatal("同选中密度变化应即时 Jump，不应挂起 300ms thumb 补间")
		}
	})

	t.Run("label width", func(t *testing.T) {
		selected := 1
		labels := []string{"一", "二零", "三百三"}
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.Segmented(c, &selected, labels)
			})
		}, 520, 180)
		for i := 0; i < 3; i++ {
			tt.Frame()
		}
		width := func(lastLabel string) int {
			first, _ := tt.Find("一")
			last, _ := tt.Find(lastLabel)
			return uiuxSegmentedThumbWidth(tt, int(first.X)-13, int(last.X+last.W)+13)
		}
		oldW := width("三百三")
		labels = []string{"一", "二零二五", "三百三四五六"}
		tt.Frame()
		newW := width("三百三四五六")
		if newW <= oldW+2 {
			t.Fatalf("labels 变宽后单次 rebuild 的 thumb 宽 = %d，仍为旧 %d（未重排）", newW, oldW)
		}
		if tt.FramePending() {
			t.Fatal("同选中仅 labels 宽度变化应即时 Jump，不应挂起 300ms thumb 补间")
		}
	})
}
