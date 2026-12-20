package antmobile

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Tag 选项矩阵构建冒烟（5 色 × 2 填充 × 圆角）。
func TestTagMatrix(t *testing.T) {
	view := func() {
		for _, co := range []ColorKind{ColorDefault, ColorPrimary, ColorSuccess, ColorWarning, ColorDanger} {
			for _, f := range []FillKind{FillSolid, FillOutline} {
				Tag("标签", TagColor(co), TagFill(f))
				Tag("标签", TagColor(co), TagFill(f), TagRound(true))
			}
		}
	}
	ui.NewTester(view, 390, 300).Frame()
}

// Tag 点击回调。
func TestTagClick(t *testing.T) {
	clicked := false
	view := func() {
		Tag("点我", TagOnClick(func() { clicked = true }))
	}
	tt := ui.NewTester(view, 200, 100)
	tt.Frame()
	if err := tt.Click("点我"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	if !clicked {
		t.Error("点击应触发 TagOnClick")
	}
}

// Badge 独立与钉在锚上。
func TestBadge(t *testing.T) {
	view := func() {
		Badge("5")
		Badge("") // 圆点
		BadgeCountOn(3, func() { Icon(IconAppOutline) })
	}
	ui.NewTester(view, 200, 200).Frame()
}

// Badge 徽标文字可用于定位（朗读与测试）。
func TestBadgeLocatable(t *testing.T) {
	view := func() {
		ui.Box().Style(s.Padding(16)).Children(func() {
			BadgeCountOn(7, func() { Icon(IconAppOutline) })
		})
	}
	tt := ui.NewTester(view, 200, 100)
	tt.Frame()
	if err := tt.Click("7"); err != nil {
		t.Errorf("徽标数字应可定位: %v", err)
	}
}

// Avatar 三种内容形态构建。
func TestAvatar(t *testing.T) {
	view := func() {
		AvatarText("李")
		AvatarText("W", AvatarSizeDIP(32))
		AvatarIcon(Icon(IconUserOutline))
	}
	ui.NewTester(view, 200, 200).Frame()
}

// AvatarIcon 内联传入的图标必须真正落在头像框内：ui.Element 在调用方求值
// 参数时就已挂到外层容器，若只 Style 不重新挂载，会出现「裸图标 + 空灰块」。
// 通过截图像素断言灰色头像框内部存在深色图标像素，防止该回归。
func TestAvatarIconInsideFrame(t *testing.T) {
	view := func() {
		AvatarIcon(Icon(IconUserOutline), AvatarAriaLabel("图标头像"))
	}
	tt := ui.NewTester(view, 100, 100)
	tt.Frame()
	r, ok := tt.Find("图标头像")
	if !ok {
		t.Fatal("AvatarIcon 应按无障碍名可定位")
	}
	img := tt.Image()
	if img == nil {
		t.Fatal("无渲染帧")
	}
	dark := 0
	for y := int(r.Y + 5); y < int(r.Y+r.H-5); y++ {
		for x := int(r.X + 5); x < int(r.X+r.W-5); x++ {
			if x < 0 || y < 0 || x >= img.Bounds().Dx() || y >= img.Bounds().Dy() {
				continue
			}
			px := img.RGBAAt(x, y)
			if px.R < 120 && px.G < 120 && px.B < 120 {
				dark++
			}
		}
	}
	if dark < 20 {
		t.Errorf("头像框内部深色图标像素 = %d（应 >= 20）；图标可能被渲染在头像框外", dark)
	}
}

// Image 接受内联 SVG（<svg ...>）时本地直接解析渲染，无需网络；尺寸 / 圆角
// 选项与 aria label 仍生效。样例色 #1677ff 的中心像素应呈蓝色。
func TestImageInlineSVGOffline(t *testing.T) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40" viewBox="0 0 80 40"><rect width="80" height="40" fill="#1677ff"/></svg>`
	view := func() {
		ui.Column().Style(s.Padding(10)).Children(func() {
			Image(svg,
				ImageWidthDIP(120), ImageHeightDIP(60), ImageRadiusDIP(8),
				ImageAriaLabel("本地插画"),
			)
		})
	}
	tt := ui.NewTester(view, 160, 100)
	tt.Frame()
	tt.Frame()
	r, ok := tt.Find("本地插画")
	if !ok {
		t.Fatal("内联 SVG Image 应按无障碍名可定位")
	}
	if r.W != 120 || r.H != 60 {
		t.Errorf("内联 SVG Image 尺寸 = %.1fx%.1f，want 120x60", r.W, r.H)
	}
	img := tt.Image()
	if img == nil {
		t.Fatal("无渲染帧")
	}
	px := img.RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2))
	if px.B < 200 || px.R > 90 || px.G < 70 || px.G > 170 {
		t.Fatalf("内联 SVG 中心像素 = %+v，期望 #1677ff 蓝色", px)
	}
}
