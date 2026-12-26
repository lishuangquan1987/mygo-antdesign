package ant_test

import (
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXCheckboxCheckedHoverTransparentBorder：antd 6.7.2
// checkbox/style/index.js:121-124,142-145 规定选中项 hover（wrapper hover 与
// 自身 :hover 两条）背景为 colorPrimaryHover、borderColor: transparent。
// 本库 checkboxFace 选中分支此前 hover 把 border 也设为 HoverColor。
// 16px 方框直边中心在 background 覆盖 border-box 后新旧相同；差异在 1px
// 外缘（圆角/边缘共 28 像素）：旧顶边 (26,25)=82,160,255；新=123,182,255，
// 填充仍 64,150,255。中心不变量不能用来判回归。
func TestUIUXCheckboxCheckedHoverTransparentBorder(t *testing.T) {
	agree := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.Checkbox(agree, "同意协议")
		})
	}, 360, 140)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleCheckBox, "同意协议")
	if !ok {
		t.Fatal("找不到选中的 Checkbox「同意协议」")
	}
	// 扫 16px 面求 accent bbox，返回顶边偏内侧 (minX+2, cy0) 与中心填充
	// (minX+3, cy)。旧边框和填充同色时顶边 R 低（82）；透明后边框抗锯齿
	// 与页面白底混合变浅（R=123）而填充仍 64。
	scan := func(tag string) (border, fill color.RGBA) {
		img := uiuxCopy(tt.Image())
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
			t.Fatalf("%s 未找到 accent 面", tag)
		}
		cy := (cy0 + cy1) / 2
		border = img.RGBAAt(minX+2, cy0)
		fill = img.RGBAAt(minX+3, cy)
		t.Logf("%s minX=%d cy0=%d cy=%d border=%v fill=%v", tag, minX, cy0, cy, border, fill)
		return border, fill
	}
	checkHover := func(tag string) {
		border, fill := scan(tag)
		if fill.R > 80 || fill.G < 140 || fill.B < 245 {
			t.Errorf("%s 内部填充=%v，want colorPrimaryHover 约 (64,150,255)", tag, fill)
		}
		if border.R < 100 || int(border.R)-int(fill.R) < 40 {
			t.Errorf("%s 顶边=%v 与填充=%v 太接近；antd borderColor: transparent 应让边框抗锯齿像素明显更浅（旧实现 R=82、差 18）", tag, border, fill)
		}
	}
	if _, initFill := scan("initial"); initFill != (color.RGBA{R: 22, G: 119, B: 255, A: 255}) {
		t.Errorf("初始选中填充=%v，want colorPrimary 22,119,255", initFill)
	}
	// wrapper/label hover 走 GroupHover。
	if err := tt.Hover("同意协议"); err != nil {
		t.Fatalf("悬停 Checkbox「同意协议」失败：%v", err)
	}
	tt.Advance(96 * time.Millisecond)
	tt.Advance(204 * time.Millisecond)
	checkHover("hover label")

	// 移出 300ms 回到未 hover 的 colorPrimary。
	tt.MoveTo(ui.Point{X: 2, Y: 130})
	tt.Advance(96 * time.Millisecond)
	tt.Advance(204 * time.Millisecond)
	if _, reset := scan("reset"); reset != (color.RGBA{R: 22, G: 119, B: 255, A: 255}) {
		t.Errorf("移出后填充=%v，应回初始 colorPrimary 22,119,255", reset)
	}
	// 指针直接落在 16px 方块上，另走自身 Hover。
	tt.MoveTo(ui.Point{X: info.Bounds.X + 8, Y: info.Bounds.Y + info.Bounds.H/2})
	tt.Advance(96 * time.Millisecond)
	tt.Advance(204 * time.Millisecond)
	checkHover("hover face")
}
