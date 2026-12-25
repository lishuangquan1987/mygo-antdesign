package antmobile

import (
	"bytes"
	"image"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func toastMotionCopy(img *image.RGBA) *image.RGBA {
	dst := image.NewRGBA(img.Bounds())
	copy(dst.Pix, img.Pix)
	return dst
}

func toastMotionShade(c color.RGBA) int { return int(c.R) + int(c.G) + int(c.B) }

// TestToastSpringFade：antd-mobile 5.43.0 Toast 经 Mask 的 react-spring opacity
// （mass1 / tension250 / friction30 / precision .01）淡入淡出，rest 后才销毁；
// 本库此前一帧硬切。校验入场首帧、80ms 中间态、spring 自然稳定，以及清空
// 时的退场 ghost 仍保留、有中间态、结束后文案与背景像素均无残留。Toast
// 只改 opacity，不产生位移（上游 Toast 没有位移）。
func TestToastSpringFade(t *testing.T) {
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style().Children(func() {
			Button("显示提示", ButtonOnClick(func() { Toast("提示文案", ToastDuration(0)) }))
			Button("清空提示", ButtonOnClick(ToastClear))
		})
	}, 390, 300)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	baseline := toastMotionCopy(tt.Image())

	if err := tt.Click("显示提示"); err != nil {
		t.Fatalf("点击显示提示失败: %v", err)
	}
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("Toast 显示后未开始透明度入场动画")
	}
	enter0 := toastMotionCopy(tt.Image())
	text, ok := tt.Find("提示文案")
	if !ok {
		t.Fatal("Toast 入场首帧找不到文案")
	}
	if text.W < 24 || text.H < 24 {
		t.Fatalf("Toast 可访问根尺寸异常: W=%.1f H=%.1f", text.W, text.H)
	}
	// text 是 Toast 根（RoleStatus 的 Label）的矩形；左内边距 12 DIP，取左
	// 内边距内 6DIP 的纯背景处，避免采到白色文案。
	px, py := int(text.X)+6, int(text.Y+text.H/2)
	if px < 0 || py < 0 || px >= 390 || py >= 300 {
		t.Fatalf("Toast 背景采样越界: (%d,%d)", px, py)
	}
	basePx := baseline.RGBAAt(px, py)
	enter0Px := enter0.RGBAAt(px, py)

	// 100ms 时弹簧仍在路上：提示背景应比底色暗、比终态亮，且还在 Animating。
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("Toast 入场 100ms 已停止，未走 spring 过渡")
	}
	midPx := tt.Image().RGBAAt(px, py)
	if bytes.Equal(tt.Image().Pix, enter0.Pix) {
		t.Fatal("Toast 入场 100ms 没有任何像素变化")
	}
	// 等 spring rest（最长 1.2s）。帧递进，不假设具体稳定时刻。
	for waited := 0; waited < 1200 && tt.Animating(); waited += 50 {
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
	}
	if tt.Animating() {
		t.Fatal("Toast 入场 spring 1.3s 内未稳定")
	}
	if !tt.HasText("提示文案") {
		t.Fatal("Toast 入场稳定后文案丢失")
	}
	openedRect, _ := tt.Find("提示文案")
	t.Logf("Toast stable rect: X=%.1f Y=%.1f W=%.1f H=%.1f", openedRect.X, openedRect.Y, openedRect.W, openedRect.H)
	if centerY := openedRect.Y + openedRect.H/2; centerY < 148 || centerY > 152 {
		t.Errorf("默认 Toast 应垂直居中(centerY≈150)，实际 %.1f", centerY)
	}
	openPx := tt.Image().RGBAAt(px, py)
	baseShade, enter0Shade := toastMotionShade(basePx), toastMotionShade(enter0Px)
	midShade, openShade := toastMotionShade(midPx), toastMotionShade(openPx)
	t.Logf("Toast enter shade: base=%d enter0=%d mid=%d open=%d", baseShade, enter0Shade, midShade, openShade)
	enterOrder := baseShade > enter0Shade && enter0Shade > midShade && midShade > openShade
	if !enterOrder {
		t.Errorf("Toast 入场未按底色→首帧→100ms→终态递减: base=%d enter0=%d mid=%d open=%d",
			baseShade, enter0Shade, midShade, openShade)
	}
	// 清空：退场同样由 spring 驱动，ui.For 的 Exit 保留 ghost。
	if err := tt.Click("清空提示"); err != nil {
		t.Fatalf("点击清空提示失败: %v", err)
	}
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("ToastClear 后立即消失，未走退场动画")
	}
	exit0 := toastMotionCopy(tt.Image())
	if got := toastMotionShade(exit0.RGBAAt(px, py)); got >= baseShade {
		t.Errorf("ToastClear 后首帧 ghost 应仍可见（比底色暗），实际 shade=%d base=%d", got, baseShade)
	}
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("Toast 退场 100ms 已停止，未走 spring 过渡")
	}
	exitMidPx := tt.Image().RGBAAt(px, py)
	exitMid := toastMotionCopy(tt.Image())
	if bytes.Equal(exitMid.Pix, exit0.Pix) {
		t.Fatal("Toast 退场 100ms 没有任何像素变化")
	}
	for waited := 0; waited < 1200 && tt.Animating(); waited += 50 {
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
	}
	if tt.Animating() {
		t.Fatal("Toast 退场 spring 1.3s 内未稳定")
	}
	if tt.HasText("提示文案") {
		t.Error("Toast 退场 spring 稳定后 ghost 仍未卸载")
	}
	exitMidShade := toastMotionShade(exitMidPx)
	t.Logf("Toast exit shade: open=%d mid=%d base=%d", openShade, exitMidShade, baseShade)
	exitOrder := openShade < exitMidShade && exitMidShade < baseShade
	if !exitOrder {
		t.Errorf("Toast 退场 100ms 非中间态: open=%d mid=%d base=%d", openShade, exitMidShade, baseShade)
	}
	if got := tt.Image().RGBAAt(px, py); got != basePx {
		t.Errorf("Toast 退场结束背景有残留像素: %v want %v", got, basePx)
	}
	tt.Close()
}

// TestToastViewportPositions：Toast 视口需真正铺满窗口才能让 Align/Justify
// Center 生效，root 的 Top 偏移再按 antd top 20% / center 50% / bottom 80%
// 减半高定位（原视口缺 Height(Fill)，默认 Toast 实际贴在 Y=0）。三种 position
// 稳定后中心应分别为 300px 高的 60 / 150 / 240，且切换位置不影响动画。
func TestToastViewportPositions(t *testing.T) {
	for _, tc := range []struct {
		name string
		pos  ToastPosition
		want float32
	}{
		{"top", ToastPositionTop, 60},
		{"center", ToastPositionCenter, 150},
		{"bottom", ToastPositionBottom, 240},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pos := tc.pos
			tt := ui.NewTester(func() {
				Apply(Light())
				Button("显示提示", ButtonOnClick(func() {
					Toast("定位提示", ToastDuration(0), ToastPositionOf(pos))
				}))
			}, 390, 300)
			tt.SetLocale("zh-Hans")
			tt.Frame()
			tt.Frame()
			if err := tt.Click("显示提示"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !tt.Animating() {
				t.Fatal("Toast 位置测试未进入 spring 入场")
			}
			for waited := 0; waited < 1200 && tt.Animating(); waited += 50 {
				tt.Advance(50 * time.Millisecond)
				tt.Frame()
			}
			if tt.Animating() {
				t.Fatal("Toast spring 1.3s 内未稳定")
			}
			rect, ok := tt.Find("定位提示")
			if !ok {
				t.Fatal("稳定后找不到 Toast 文案")
			}
			got := rect.Y + rect.H/2
			t.Logf("Toast %s box Y=%.1f H=%.1f centerY=%.1f want %.1f", tc.name, rect.Y, rect.H, got, tc.want)
			if got < tc.want-1.5 || got > tc.want+1.5 {
				t.Errorf("Toast %s centerY=%.1f，want %.1f", tc.name, got, tc.want)
			}
			tt.Close()
		})
	}
}

// TestToastMaskClickablePassesPointer：antd-mobile Toast 默认 maskClickable=true
// 意味着整张提示 pointer-events:none，点提示所在位置仍应命中背后控件。视口
// 铺满窗口后仅 PassThrough 视口自身不够，Toast 卡片子树还必须 IgnoreInput；
// 这不是装饰性细节——habit-mobile 的「主题已更新」Toast 居中后会正好盖住
// 「新建主题」按钮，回归必须证明 pointers 穿透且读屏仍能读出提示。
func TestToastMaskClickablePassesPointer(t *testing.T) {
	clicks := 0
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			// 非 Block 的 Button 默认 AlignSelf(Start)，显式居中才能让第二个
			// 按钮的中心确实落在居中 Toast 的矩形内。
			Button("显示提示", ButtonOnClick(func() { Toast("提示文案", ToastDuration(0)) })).
				Style(s.AlignSelf(s.Center))
			Button("背后按钮", ButtonOnClick(func() { clicks++ })).
				Style(s.AlignSelf(s.Center))
		})
	}, 390, 300)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if err := tt.Click("显示提示"); err != nil {
		t.Fatalf("点击显示提示失败: %v", err)
	}
	tt.Frame()
	for waited := 0; waited < 1200 && tt.Animating(); waited += 50 {
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
	}
	if tt.Animating() {
		t.Fatal("Toast spring 1.3s 内未稳定")
	}
	toastRect, ok := tt.Find("提示文案")
	if !ok {
		t.Fatal("稳定后未找到 Toast 文案")
	}
	behind, ok := tt.Find("背后按钮")
	if !ok {
		t.Fatal("未找到背后按钮")
	}
	center := behind.Center()
	if center.X < toastRect.X || center.X > toastRect.X+toastRect.W ||
		center.Y < toastRect.Y || center.Y > toastRect.Y+toastRect.H {
		t.Fatalf("测试布局不成立: 背后按钮中心 %+v 不在 Toast 矩形 %+v 内", center, toastRect)
	}
	if err := tt.Click("背后按钮"); err != nil {
		t.Fatalf("Toast 覆盖时应仍可点击背后按钮（默认 maskClickable=true）: %v", err)
	}
	tt.Frame()
	if clicks != 1 {
		t.Errorf("背后按钮点击次数=%d，want 1", clicks)
	}
	if !tt.HasText("提示文案") {
		t.Error("IgnoreInput 不应把 Toast 从读屏/文本树中移除")
	}
	tt.Close()
}
