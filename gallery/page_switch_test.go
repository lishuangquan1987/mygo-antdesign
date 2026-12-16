package main

import (
	"testing"

	"github.com/egoist/mygo/ui"

	samples "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/input"
)

// TestPageSwitchKeepsInputTextInFrame 回归：经由多行文本页再切回单行输入页后，
// 输入框文字必须仍在框内。MyGo 按树位置复用节点状态，单行输入若与上一页同位置的
// TextArea 节点匹配，会继承多行编辑器的纵向滚动偏移，文字被画到框外一行。
func TestPageSwitchKeepsInputTextInFrame(t *testing.T) {
	// 其他 gallery 测试可能只注册了 button 分组：按需补注册 input 分组（含 TextInput /
	// TextArea 两页），不重复注册已有分组。
	hasInput := false
	for _, p := range samples.Pages() {
		if p.Name == "TextInput" {
			hasInput = true
		}
	}
	if !hasInput {
		samples.Register(input.Demo())
	}
	g := newTestGallery()
	tt := ui.NewTester(g.View, 1264, 761)
	tt.SetLocale("zh-Hans")
	g.selected.Set("TextInput")
	tt.Frame()
	g.selected.Set("TextArea")
	tt.Frame()
	g.selected.Set("TextInput")
	tt.Frame()
	tt.Frame()
	desc, ok := tt.Find("InputReadOnly 只读态，内容可选中不可编辑。")
	if !ok {
		t.Fatal("未找到只读示例描述")
	}
	img := tt.Image()
	b := img.Bounds()
	// 文字墨迹：明显暗于卡片白底的像素。
	ink := func(y int) bool {
		for x := 318; x < 420 && x < b.Max.X; x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			if r>>8 < 160 && g>>8 < 160 && bl>>8 < 160 {
				return true
			}
		}
		return false
	}
	descBottom := int(desc.Y + desc.H)
	// 描述下方 2–10px 是卡片留白，不应有文字；描述下方 36–46px 是输入框内部，应有文字。
	for y := descBottom + 2; y < descBottom+10; y++ {
		if ink(y) {
			t.Fatalf("输入框文字溢出到框外（y=%v，描述底部 y=%v）", y, descBottom)
		}
	}
	hasInk := false
	for y := descBottom + 36; y < descBottom+46; y++ {
		if ink(y) {
			hasInk = true
			break
		}
	}
	if !hasInk {
		t.Fatal("输入框内部没有文字：占位 / 内容没有绘制在框内")
	}
}
