package antmobile

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// SafeArea 桌面 / Tester 下 inset 恒为 0：组件构建不 panic、占据零高度。
func TestSafeAreaZeroOnDesktop(t *testing.T) {
	view := func() {
		SafeArea(SafeAreaTop)
		SafeArea(SafeAreaBottom)
	}
	ui.NewTester(view, 200, 200).Frame()
}

// SafeAreaInset 返回当前 inset 数值；桌面为 0。
func TestSafeAreaInsetZero(t *testing.T) {
	view := func() {
		if got := SafeAreaInset(SafeAreaTop); got != 0 {
			t.Errorf("桌面 SafeAreaInset(Top) = %v, want 0", got)
		}
	}
	ui.NewTester(view, 200, 200).Frame()
}

// Mask 可构建；点击遮罩触发回调。
func TestMaskClick(t *testing.T) {
	clicked := false
	var open bool
	view := func() {
		open = true
		ui.Overlay(func() {
			Mask(MaskOnClick(func() { clicked = true }))
		})
	}
	tt := ui.NewTester(view, 200, 200)
	tt.Frame()
	tt.Press(ui.Point{X: 10, Y: 10}, 0)
	tt.ReleaseButton(ui.Point{X: 10, Y: 10}, 0)
	tt.Frame()
	if !clicked {
		t.Error("点击遮罩应触发 MaskOnClick")
	}
	_ = open
}

// MaskOpacity 覆盖不透明度（构建不 panic 即可，视觉断言走截图基线）。
func TestMaskOpacity(t *testing.T) {
	view := func() {
		ui.Overlay(func() { Mask(MaskOpacity(0.2)) })
	}
	ui.NewTester(view, 200, 200).Frame()
}
