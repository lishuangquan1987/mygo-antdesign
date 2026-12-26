package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXRadioCheckedHoverTransparentBorder：antd 6.7.2 radio/style/index.js:188-193
// 的 hover 目标分两支：未选中圆环 border→colorPrimary；选中项 hover 则是
// backgroundColor: colorPrimaryHover、borderColor: transparent。本库选中
// 分支此前 hover 把 border 也设为 HoverColor，和 antd 的 border transparent
// 不符（透明 border 下露出的是自身 hover 背景，只有外缘抗锯齿略不同）。
func TestUIUXRadioCheckedHoverTransparentBorder(t *testing.T) {
	val := ui.NewSignal("b")
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.RadioGroup(func() {
				ant.Radio(val, "a", "甲")
				ant.Radio(val, "b", "乙")
				ant.Radio(val, "c", "丙")
			})
		})
	}, 360, 140)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleRadio, "乙")
	if !ok {
		t.Fatal("找不到选中的 Radio「乙」")
	}
	if err := tt.Hover("乙"); err != nil {
		t.Fatalf("悬停选中的 Radio 乙失败：%v", err)
	}
	tt.Advance(96 * time.Millisecond)
	tt.Advance(204 * time.Millisecond)
	img := uiuxCopy(tt.Image())
	// 只扫 Radio 面（wrapper bounds 的左边 16px），排除右侧 label 的 accent 像素。
	x0, x1 := int(info.Bounds.X), int(info.Bounds.X)+16
	cy0, cy1 := 1000, -1
	minX := 10000
	for y := int(info.Bounds.Y) - 2; y < int(info.Bounds.Y+info.Bounds.H)+2; y++ {
		for x := x0; x < x1; x++ {
			p := img.RGBAAt(x, y)
			if int(p.B) > int(p.R)+30 {
				if x < minX {
					minX = x
				}
				if y < cy0 {
					cy0 = y
				}
				if y > cy1 {
					cy1 = y
				}
			}
		}
	}
	if minX == 10000 || cy1 < cy0 {
		t.Fatal("选中 Radio hover 后未找到 accent 面")
	}
	cy := (cy0 + cy1) / 2
	edge := img.RGBAAt(minX, cy)
	fill := img.RGBAAt(minX+3, cy)
	t.Logf("Radio checked hover face: minX=%d cy=%d edge=%v fill=%v", minX, cy, edge, fill)
	if fill.R > 80 || fill.G < 140 || fill.B < 245 {
		t.Errorf("选中 Radio hover 内部填充=%v，want colorPrimaryHover 约 (64,150,255)", fill)
	}
	if edge.R <= fill.R {
		t.Errorf("选中 Radio hover 最外缘=%v 与填充=%v 同色；antd borderColor 应为 transparent（旧代码会把 border 设为 HoverColor）", edge, fill)
	}
}
