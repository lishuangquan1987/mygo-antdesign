package antmobile

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestUIUXButtonPressColorTransitionCSSEase：antd-mobile 5.43.0
// es/components/button/button.css:23 给 `.adm-button` 声明
// `transition: opacity ease 0.15s`，:40-45 的空 ::before 在 :active 时从
// opacity 0 → .08。本库用 Pressed Background 模拟该按压层（主色实底
// darken 8%，透明底叠黑 8%），实际变化的属性是背景色；原 ui.Animate
// 只带 Opacity:true，没有 Colors，按下从 #1677ff 当帧硬切 #146deb。
// 现同一 150ms CSS ease 过渡带 Colors:true，验证按下与松开回程。
func TestUIUXButtonPressColorTransitionCSSEase(t *testing.T) {
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(s.Padding(16)).Children(func() {
			Button("确定", ButtonColor(ColorPrimary))
		})
	}, 390, 160)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleButton, "确定")
	if !ok {
		t.Fatal("找不到移动端 Button「确定」")
	}
	b := info.Bounds
	if b.W <= 0 || b.H <= 0 {
		t.Fatalf("Button bounds 无效：%+v", b)
	}
	// 左侧内边距区域是纯底色，避开文字与圆角。
	x, y := int(b.X)+6, int(b.Y+b.H/2)
	px := func() uint32 {
		c := tt.Image().RGBAAt(x, y)
		return uint32(c.R)<<16 | uint32(c.G)<<8 | uint32(c.B)
	}
	const (
		rest    = uint32(0x1677ff) // --adm-color-primary 亮色
		pressed = uint32(0x146deb) // darken(primary, 0.08) 的本地按压叠层
	)
	if got := px(); got != rest {
		t.Fatalf("Button 初始底色=%06x，want %06x", got, rest)
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("Button 静止时不应请求帧")
	}
	center := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	tt.Press(center, 0)
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("Button 按下应启动 150ms CSS ease Colors 过渡")
	}
	start := px()
	if start == pressed {
		t.Fatalf("Button 按下首帧已是终态 %06x，按压层应立即启动而非硬切", start)
	}
	samples := []uint32{rest, start}
	for i := 0; i < 30 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		samples = append(samples, px())
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("Button 按下过渡超过 30 帧仍未停稳")
	}
	final := samples[len(samples)-1]
	if final != pressed {
		t.Errorf("Button 按下终态=%06x，want %06x", final, pressed)
	}
	hasMid := false
	for _, got := range samples {
		if got != rest && got != pressed {
			hasMid = true
			break
		}
	}
	if !hasMid {
		t.Errorf("Button 按下应经过中间底色：%06x", samples)
	}

	tt.CancelPress()
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("Button 松开应启动 150ms 回程过渡")
	}
	back := px()
	if back == rest || back == pressed {
		t.Fatalf("Button 松开首帧=%06x，应为按压色→主色的中间值", back)
	}
	backSamples := []uint32{back}
	for i := 0; i < 30 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		backSamples = append(backSamples, px())
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("Button 松开过渡超过 30 帧仍未停稳")
	}
	if got := backSamples[len(backSamples)-1]; got != rest {
		t.Errorf("Button 松开终态=%06x，want 主色 %06x", got, rest)
	}
	hasMid = false
	for _, got := range backSamples {
		if got != rest && got != pressed {
			hasMid = true
			break
		}
	}
	if !hasMid {
		t.Errorf("Button 松开应经过中间底色：%06x", backSamples)
	}
}
