package ant_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXButtonFocusVisibleRing：antd 6.7.2 button/style/index.js:63 对
// :not(:disabled) 展开 genFocusStyle(token)，即 style/index.js:60-66 的
// :focus-visible outline: 3px solid colorPrimaryBorder（Light #91caff），
// outlineOffset:1。本库 bridge.go:75-79 已把 MyGo FocusRing 映射为宽3、
// offset1、色 BorderColor(Primary)；ButtonBase 默认焦点环与 antd 一致。
// 本测试固化“外侧 1px 间隔 + 3px #91caff 环”的像素几何，防止通用焦点环
// 或 Button 高 32 的回归；只验证键盘 Tab（:focus-visible）的默认及主色按钮。
func TestUIUXButtonFocusVisibleRing(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.Button("默认按钮")
			ant.Button("主要按钮", ant.Primary())
		})
	}, 420, 180)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	px := func(x, y int) uint32 {
		return uiuxPx(tt.Image(), float32(x), float32(y))
	}
	info, ok := tt.AccessByRole(ui.RoleButton, "默认按钮")
	if !ok {
		t.Fatal("找不到默认按钮")
	}
	b := info.Bounds
	if b.W != 88 || b.H != 32 {
		t.Fatalf("默认 Button bounds=%+v，want 88×32", b)
	}
	cx := int(b.X + b.W/2)
	// 未聚焦：外侧 -5..-2 都应是页面白底（没有残留焦点环）。
	for _, off := range []int{-5, -4, -3, -2} {
		if got := px(cx, int(b.Y)+off); got != 0xffffff {
			t.Fatalf("未聚焦时 Button 上方 offset %d=%06x，want 白底", off, got)
		}
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("默认按钮") {
		t.Fatal("Tab 应聚焦默认按钮")
	}
	info, _ = tt.AccessByRole(ui.RoleButton, "默认按钮")
	b = info.Bounds
	cx, cy := int(b.X+b.W/2), int(b.Y+b.H/2)
	// 垂直中线：offset -5 白（环外），-4..-2 为3px环，-1为1px间隔。
	if got := px(cx, int(b.Y)-5); got != 0xffffff {
		t.Errorf("Button 焦点环外侧 offset -5=%06x，want 白底", got)
	}
	for _, off := range []int{-4, -3, -2} {
		if got := px(cx, int(b.Y)+off); got != 0x91caff {
			t.Errorf("Button 顶部焦点环 offset %d=%06x，want 3px colorPrimaryBorder 91caff", off, got)
		}
	}
	if got := px(cx, int(b.Y)-1); got != 0xffffff {
		t.Errorf("Button 顶部焦点环与边框之间 offset -1=%06x，want 1px 白色间隔", got)
	}
	// 水平中线同样验证，排除只画顶部的情况。
	if got := px(int(b.X)-5, cy); got != 0xffffff {
		t.Errorf("Button 焦点环左侧外 offset -5=%06x，want 白底", got)
	}
	for _, off := range []int{-4, -3, -2} {
		if got := px(int(b.X)+off, cy); got != 0x91caff {
			t.Errorf("Button 左侧焦点环 offset %d=%06x，want 91caff", off, got)
		}
	}
	if got := px(int(b.X)-1, cy); got != 0xffffff {
		t.Errorf("Button 左侧焦点环与边框之间 offset -1=%06x，want 白底间隔", got)
	}

	// 再 Tab 到 primary 实底按钮：antd focus outline 颜色仍不随按钮类型变，
	// 同样是外侧 3px #91caff，不是主色 #1677ff。
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("主要按钮") {
		t.Fatal("第二次 Tab 应聚焦主要按钮")
	}
	info2, _ := tt.AccessByRole(ui.RoleButton, "主要按钮")
	b2 := info2.Bounds
	cx2 := int(b2.X + b2.W/2)
	if got := px(cx2, int(b2.Y)-5); got != 0xffffff {
		t.Errorf("主色 Button 焦点环外侧 offset -5=%06x，want 白底", got)
	}
	for _, off := range []int{-4, -3, -2} {
		if got := px(cx2, int(b2.Y)+off); got != 0x91caff {
			t.Errorf("主色 Button 焦点环 offset %d=%06x，want colorPrimaryBorder 91caff", off, got)
		}
	}
}
