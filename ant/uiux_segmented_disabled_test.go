package ant_test

import (
	"bytes"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXMotionSegmentedDisabledThumb：antd 6.7.2 / rc-segmented 1.4.0
// 在 disabled 时仍渲染选中 thumb（rc-segmented index.js:212-226 无条件
// 渲染 MotionThumb；antd segmented/style/index.js:195-197 的 disabled
// 规则只覆盖 item color=colorTextDisabled，不改变 itemSelectedBg /
// boxShadowTertiary，也不加边框）。v1 旧 disabled 分支把 item 自绘成
// 静态白底 + colorBorder 1px 边框 + 选中文字 Text.Alpha(.45) 深一档；
// 本轮并入统一 thumb 层：选中白底 + shadow、item transparent、文字统一
// TextDisabled，并保留首帧 thumb fallback 与统一 300ms 过渡。
func TestUIUXMotionSegmentedDisabledThumb(t *testing.T) {
	newDisabled := func(selected *int) *ui.Tester {
		return ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.Segmented(c, selected, []string{"全部", "进行中", "已完成"}, ant.Disabled(true))
			})
		}, 480, 360)
	}

	t.Run("first_frame_fallback", func(t *testing.T) {
		selected := 1
		tt := newDisabled(&selected)
		first := append([]byte(nil), tt.Image().Pix...)
		if tt.FramePending() {
			t.Fatal("禁用 Segmented 首帧 fallback 后不应请求帧")
		}
		tt.Frame()
		if !bytes.Equal(first, tt.Image().Pix) {
			t.Fatal("禁用 Segmented 首帧 fallback 与第 2 帧统一 thumb 不逐像素一致（会闪烁）")
		}
		if tt.FramePending() {
			t.Fatal("禁用 Segmented 第 2 帧 thumb 接管后仍请求帧")
		}
	})

	selected := 1
	tt := newDisabled(&selected)
	for i := 0; i < 3; i++ {
		tt.Frame()
	}
	rFirst, okFirst := tt.Find("全部")
	rMid, okMid := tt.Find("进行中")
	rLast, okLast := tt.Find("已完成")
	if !okFirst || !okMid || !okLast {
		t.Fatal("找不到禁用 Segmented 标签")
	}
	darkest := func(r ui.Rect) color.RGBA {
		x, y := uiuxToggleDarkest(tt, r)
		return tt.Image().RGBAAt(x, y)
	}
	px := func(x, y int) color.RGBA { return tt.Image().RGBAAt(x, y) }
	if tt.FramePending() {
		t.Fatal("禁用 Segmented 静止后不应请求帧")
	}
	left, right := int(rFirst.X)-13, int(rLast.X+rLast.W)+13
	if got := uiuxSegmentedThumbWidth(tt, left, right); got < 55 || got > 80 {
		t.Fatalf("禁用 Segmented 选中 thumb 宽 = %d，want 约 64", got)
	}
	cy := int(rMid.Y + rMid.H/2)
	if got := px(int(rMid.X)-8, cy); !uiuxMotionRGB(got, 255, 255, 255) {
		t.Fatalf("禁用选中项 thumb 底 = %v，want colorBgElevated 白", got)
	}
	if got := darkest(rMid); !uiuxMotionRGB(got, 191, 191, 191) {
		t.Fatalf("禁用选中文字最深像素 = %v，want colorTextDisabled 191（旧实现 154）", got)
	}
	if got := darkest(rFirst); !uiuxMotionRGB(got, 184, 184, 184) {
		t.Fatalf("禁用未选中文字最深像素 = %v，want #f5 轨底上的 colorTextDisabled 混色 184", got)
	}
	infoMid, okInfo := tt.AccessByRole(ui.RoleRadio, "进行中")
	if !okInfo {
		t.Fatal("找不到禁用选中 radio 进行中")
	}
	// 旧 disabled 分支给选中项加 1px colorBorder（217）；新 thumb 无边框，
	// 其顶边内沿是白底/轻阴影，不是 217 硬边。
	if got := px(int(infoMid.Bounds.X)+20, int(infoMid.Bounds.Y)); got.R <= 230 {
		t.Fatalf("禁用选中项顶部像素 = %v，仍像旧 colorBorder 硬边", got)
	}
	// thumb shadow 在左下缘压暗轨道：旧静态白块此处为 245；新 thumb 为 240。
	if got := px(int(rMid.X)-12, int(rMid.Y)+16); got.R >= 245 {
		t.Fatalf("禁用选中 thumb 下缘阴影像素 = %v，want <245（旧白块/无阴影为 245）", got)
	}

	// antd disabled item cursor:not-allowed；禁用也不应有 hover/pressed
	// 底色变化。鼠标停在选中「进行中」上，帧图像应与静止一致。
	hoverPt := ui.Point{X: rMid.X + rMid.W/2, Y: rMid.Y + rMid.H/2}
	still := append([]byte(nil), tt.Image().Pix...)
	tt.Move(hoverPt.X, hoverPt.Y)
	tt.Frame()
	if got := tt.Cursor(); got != ui.CursorNotAllowed {
		t.Fatalf("禁用 Segmented hover cursor = %v，want CursorNotAllowed", got)
	}
	if !bytes.Equal(still, tt.Image().Pix) {
		t.Fatal("禁用 Segmented hover 后像素发生变化")
	}
	if tt.FramePending() {
		t.Fatal("禁用 Segmented hover 不应请求帧")
	}
	tt.Press(hoverPt.X, hoverPt.Y)
	tt.Frame()
	if !bytes.Equal(still, tt.Image().Pix) {
		t.Fatal("禁用 Segmented pressed 后像素发生变化")
	}
	if tt.FramePending() || selected != 1 {
		t.Fatalf("禁用 Segmented pressed pending=%v selected=%d，want false/1", tt.FramePending(), selected)
	}
	tt.CancelPress()
	tt.Frame()
	if tt.Cursor() != ui.CursorNotAllowed || !bytes.Equal(still, tt.Image().Pix) {
		t.Fatal("禁用 Segmented 取消按下后 cursor 或像素未保持")
	}
	firstPt := ui.Point{X: rFirst.X + rFirst.W/2, Y: rFirst.Y + rFirst.H/2}
	tt.Move(firstPt.X, firstPt.Y)
	tt.Frame()
	if got := tt.Cursor(); got != ui.CursorNotAllowed {
		t.Fatalf("Disabled 未选分段 hover cursor = %v，want CursorNotAllowed（所有 item 都要）", got)
	}
	if !bytes.Equal(still, tt.Image().Pix) || tt.FramePending() {
		t.Fatal("禁用 Segmented 未选分段 hover 不应改变像素或请求帧")
	}

	// 禁用只是用户不能改选；程序改 selected 仍应走统一 thumb 的 300ms
	// 过渡（rc-segmented MotionThumb 不看 disabled；旧 v1 分支 thumbReady
	// 为 false，无任何位移）。「进行中」和「已完成」同宽，用位置采样即可。
	oldC := ui.Point{X: rMid.X - 6, Y: rMid.Y + rMid.H/2}
	newC := ui.Point{X: rLast.X - 6, Y: rLast.Y + rLast.H/2}
	at := func(p ui.Point) color.RGBA { return px(int(p.X), int(p.Y)) }
	notWhite := func(c color.RGBA) bool { return c.R < 250 || c.G < 250 || c.B < 250 }
	selected = 2
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("禁用 Segmented 程序改选中未启动统一 thumb 过渡")
	}
	if got := at(oldC); !uiuxMotionRGB(got, 255, 255, 255) {
		t.Fatalf("禁用改选 t=0 旧段 thumb 已经离开：%v", got)
	}
	if got := at(newC); !notWhite(got) {
		t.Fatalf("禁用改选 t=0 新段 thumb 已经到位：%v", got)
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("禁用 Segmented 改选 300ms 后仍请求帧")
	}
	if got := at(oldC); !notWhite(got) {
		t.Fatalf("禁用改选 300ms 后旧段仍白：%v", got)
	}
	if got := at(newC); !uiuxMotionRGB(got, 255, 255, 255) {
		t.Fatalf("禁用改选 300ms 后新段 thumb 未到：%v", got)
	}

	t.Run("disabled_color_transition", func(t *testing.T) {
		selected := 1
		disabled := true
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.Segmented(c, &selected, []string{"全部", "进行中", "已完成"}, ant.Disabled(disabled))
			})
		}, 480, 360)
		for i := 0; i < 3; i++ {
			tt.Frame()
		}
		tt.Move(2, 2)
		tt.Frame()
		r, ok := tt.Find("进行中")
		if !ok {
			t.Fatal("找不到禁用选中标签")
		}
		textAt := func() color.RGBA {
			x, y := uiuxToggleDarkest(tt, r)
			return tt.Image().RGBAAt(x, y)
		}
		if got := textAt(); !uiuxMotionRGB(got, 191, 191, 191) {
			t.Fatalf("禁用初始选中文字 = %v，want TextDisabled 191", got)
		}
		disabled = false
		tt.Frame()
		if !tt.FramePending() {
			t.Fatal("禁用→启用未启动文字 200ms 颜色过渡")
		}
		if got := textAt(); !uiuxMotionRGB(got, 191, 191, 191) {
			t.Fatalf("禁用→启用 t=0 文字已跳色：%v", got)
		}
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		mid := textAt()
		if !uiuxMotionNearRGB(mid, 82, 82, 82, 2) {
			t.Fatalf("禁用→启用 80ms 文字 = %v，want ≈82（191→31 的 CSS ease 0.4）", mid)
		}
		if !tt.FramePending() {
			t.Fatal("禁用→启用 80ms 应仍在文字过渡中")
		}
		tt.Advance(160 * time.Millisecond)
		tt.Frame()
		if got := textAt(); !uiuxMotionRGB(got, 31, 31, 31) {
			t.Fatalf("禁用→启用 240ms 文字 = %v，want Text #1f1f1f（若拖到 300ms 会抓）", got)
		}
		if tt.FramePending() {
			t.Fatal("禁用→启用过渡结束后仍请求帧")
		}
		disabled = true
		tt.Frame()
		if !tt.FramePending() {
			t.Fatal("启用→禁用未启动文字 200ms 颜色过渡")
		}
		if got := textAt(); !uiuxMotionRGB(got, 31, 31, 31) {
			t.Fatalf("启用→禁用 t=0 文字已跳色：%v", got)
		}
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		mid = textAt()
		if !uiuxMotionNearRGB(mid, 140, 140, 140, 2) {
			t.Fatalf("启用→禁用 80ms 文字 = %v，want ≈140（31→191 的 CSS ease 0.4）", mid)
		}
		tt.Advance(160 * time.Millisecond)
		tt.Frame()
		if got := textAt(); !uiuxMotionRGB(got, 191, 191, 191) {
			t.Fatalf("启用→禁用 240ms 文字 = %v，want TextDisabled 191", got)
		}
		if tt.FramePending() {
			t.Fatal("启用→禁用过渡结束后仍请求帧")
		}
	})

	t.Run("disabled_background_transition", func(t *testing.T) {
		selected := 1
		disabled := false
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.Segmented(c, &selected, []string{"全部", "进行中", "已完成"}, ant.Disabled(disabled))
			})
		}, 480, 360)
		for i := 0; i < 3; i++ {
			tt.Frame()
		}
		tt.Move(2, 2)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		r, ok := tt.Find("全部")
		if !ok {
			t.Fatal("找不到未选中标签")
		}
		probe := ui.Point{X: r.X - 6, Y: r.Y + r.H/2}
		px := func() color.RGBA { return tt.Image().RGBAAt(int(probe.X), int(probe.Y)) }
		if got := px(); !uiuxMotionRGB(got, 245, 245, 245) {
			t.Fatalf("未选中项静止 = %v，want 轨道 #f5f5f5", got)
		}
		tt.Move(probe.X, probe.Y)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("启用未选分段 hover cursor = %v，want CursorPointer", got)
		}
		tt.Advance(240 * time.Millisecond)
		tt.Frame()
		if got := px(); !uiuxMotionRGB(got, 240, 240, 240) {
			t.Fatalf("未选中项 hover 稳定 = %v，want colorFillSecondary #f0f0f0", got)
		}
		if tt.FramePending() {
			t.Fatal("未选中项 hover 稳定后仍请求帧")
		}
		// 禁用不只为文字设 Transition；element 背景（antd ::after）在
		// disabled 时也带 200ms，悬停中切 Disabled 背景应淡回轨道。
		disabled = true
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorNotAllowed {
			t.Fatalf("hover 中切 Disabled cursor = %v，want CursorNotAllowed", got)
		}
		if got := px(); !uiuxMotionRGB(got, 240, 240, 240) {
			t.Fatalf("hover→禁用 t=0 背景跳色：%v（Transition 未对 disabled 注册）", got)
		}
		if !tt.FramePending() {
			t.Fatal("hover→禁用未启动背景过渡")
		}
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		if mid := px(); mid.R <= 240 || mid.R >= 245 {
			t.Fatalf("hover→禁用 80ms 背景 = %v，want 240..245 中间色", mid)
		}
		if !tt.FramePending() {
			t.Fatal("hover→禁用 80ms 应仍在背景过渡中")
		}
		tt.Advance(160 * time.Millisecond)
		tt.Frame()
		if got := px(); !uiuxMotionRGB(got, 245, 245, 245) {
			t.Fatalf("hover→禁用 240ms 背景 = %v，want 轨道 #f5f5f5", got)
		}
		if tt.FramePending() {
			t.Fatal("hover→禁用背景过渡结束后仍请求帧")
		}

		disabled = false
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("回启用 cursor = %v，want CursorPointer（不能残留 not-allowed）", got)
		}
		if got := px(); !uiuxMotionRGB(got, 245, 245, 245) {
			t.Fatalf("禁用→hover t=0 背景跳色：%v（Transition 应在启用帧起补间）", got)
		}
		if !tt.FramePending() {
			t.Fatal("禁用→hover 未启动背景过渡")
		}
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		if mid := px(); mid.R <= 240 || mid.R >= 245 {
			t.Fatalf("禁用→hover 80ms 背景 = %v，want 240..245 中间色", mid)
		}
		if !tt.FramePending() {
			t.Fatal("禁用→hover 80ms 应仍在背景过渡中")
		}
		tt.Advance(160 * time.Millisecond)
		tt.Frame()
		if got := px(); !uiuxMotionRGB(got, 240, 240, 240) {
			t.Fatalf("禁用→hover 240ms 背景 = %v，want colorFillSecondary #f0f0f0", got)
		}
		if tt.FramePending() {
			t.Fatal("禁用→hover 背景过渡结束后仍请求帧")
		}
	})
}
