package ant_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

func uiuxMotionRGB(c color.RGBA, r, g, b uint8) bool {
	return c.R == r && c.G == g && c.B == b && c.A == 255
}

func uiuxMotionNearRGB(c color.RGBA, r, g, b uint8, tol int) bool {
	diff := func(a, b uint8) int {
		if a > b {
			return int(a - b)
		}
		return int(b - a)
	}
	return c.A == 255 && diff(c.R, r) <= tol && diff(c.G, g) <= tol && diff(c.B, b) <= tol
}

func uiuxMotionButton(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleButton, name)
	if !ok {
		t.Fatalf("找不到按钮 %q", name)
	}
	return a.Bounds
}

// TestUIUXMotionButtonHoverTransition：antd 6.7.2 Button 根节点
// color / background / border 为 200ms motionEaseInOut。v1 的 Hovered/Pressed
// 是逐帧取色，必须显式过渡；中间帧既不能停在基色，也不能瞬间到达目标色。
func TestUIUXMotionButtonHoverTransition(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(24).Children(func() {
			ant.Button(c, "动效按钮", ant.Primary())
		})
	}, 320, 140)
	tt.Frame()
	tt.Move(2, 2)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()

	b := uiuxMotionButton(t, tt, "动效按钮")
	x, y := int(b.X)+5, int(b.Y+b.H/2)
	px := func() color.RGBA { return tt.Image().RGBAAt(x, y) }
	if got := px(); !uiuxMotionRGB(got, 22, 119, 255) {
		t.Fatalf("hover 前底色 = %v，want #1677ff", got)
	}
	tt.Move(b.X+b.W/2, b.Y+b.H/2)
	if got := px(); !uiuxMotionRGB(got, 22, 119, 255) {
		t.Fatalf("hover 首帧从基色起跳，实际 %v", got)
	}
	tt.Advance(80 * time.Millisecond)
	mid := px()
	if uiuxMotionRGB(mid, 22, 119, 255) || uiuxMotionRGB(mid, 64, 150, 255) {
		t.Fatalf("hover 80ms 仍为端点色 %v（无补间中间帧）", mid)
	}
	tt.Advance(200 * time.Millisecond)
	if got := px(); !uiuxMotionRGB(got, 64, 150, 255) {
		t.Fatalf("hover 280ms 底色 = %v，want #4096ff", got)
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("hover 过渡结束后仍请求帧")
	}
}

// TestUIUXMotionButtonTextHoverTransition：v0.11.1 的 ElementTransition 只
// 补间背景 / 描边 / 阴影，文字前景色要由 AnimateColor 提供同样的 200ms
// motionEaseInOut（antd :hover 的 color 过渡）。默认描边按钮 hover 文字从
// colorText 变 colorPrimaryHover。
func TestUIUXMotionButtonTextHoverTransition(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(24).Children(func() {
			ant.Button(c, "默认动效")
		})
	}, 320, 140)
	tt.Frame()
	tt.Move(2, 2)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	b := uiuxMotionButton(t, tt, "默认动效")
	r, ok := tt.Find("默认动效")
	if !ok {
		t.Fatal("找不到按钮文字")
	}
	// 取静止时文字包围盒里最深的抗锯齿内部像素，并跟踪同一坐标。
	bx, by, sum := 0, 0, 999
	img := tt.Image()
	for yy := int(r.Y); yy < int(r.Y+r.H); yy++ {
		for xx := int(r.X); xx < int(r.X+r.W); xx++ {
			p := img.RGBAAt(xx, yy)
			if v := int(p.R) + int(p.G) + int(p.B); v < sum {
				sum, bx, by = v, xx, yy
			}
		}
	}
	if got := img.RGBAAt(bx, by); !uiuxMotionRGB(got, 31, 31, 31) {
		t.Fatalf("hover 前文字最深像素 = %v，want #1f1f1f", got)
	}
	tt.Move(b.X+b.W/2, b.Y+b.H/2)
	tt.Advance(80 * time.Millisecond)
	mid := tt.Image().RGBAAt(bx, by)
	if mid == (color.RGBA{R: 64, G: 150, B: 255, A: 255}) {
		t.Fatal("hover 80ms 文字已瞬到目标色，AnimateColor 未补间")
	}
	if uiuxMotionRGB(mid, 31, 31, 31) {
		t.Fatal("hover 80ms 文字仍是基色，未开始过渡")
	}
	tt.Advance(200 * time.Millisecond)
	if got := tt.Image().RGBAAt(bx, by); !uiuxMotionRGB(got, 64, 150, 255) {
		t.Fatalf("hover 280ms 文字色 = %v，want #4096ff", got)
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("文字 hover 过渡结束后仍请求帧")
	}
}

// TestUIUXMotionInputHoverBorderTransition：antd 6 Input 声明
// `transition: all .2s`（CSS ease）；悬停描边从 colorBorder 过渡到
// colorPrimaryHover，并带 80ms 中间色。TextArea 的 300ms 规则由下一用例覆盖。
func TestUIUXMotionInputHoverBorderTransition(t *testing.T) {
	value := ""
	tt := ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(24).Children(func() {
			ant.TextInput(c, &value, ant.Placeholder("请输入"), ant.AriaLabel("动效输入"))
		})
	}, 320, 100)
	tt.Frame()
	tt.Move(2, 2)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	field, ok := tt.AccessByRole(ui.RoleTextField, "动效输入")
	if !ok {
		t.Fatal("找不到 TextInput")
	}
	// 外框在 Column Padding(24) 的顶边，x 取内层 TextField 的水平中心。
	x, y := int(field.Bounds.X+field.Bounds.W/2), int(field.Bounds.Y)-6
	px := func() color.RGBA { return tt.Image().RGBAAt(x, y) }
	if got := px(); !uiuxMotionRGB(got, 217, 217, 217) {
		t.Fatalf("hover 前输入框描边 = %v，want #d9d9d9", got)
	}
	tt.Move(field.Bounds.X+field.Bounds.W/2, field.Bounds.Y+field.Bounds.H/2)
	if got := px(); !uiuxMotionRGB(got, 217, 217, 217) {
		t.Fatalf("输入框 hover 首帧从基色起跳，实际 %v", got)
	}
	tt.Advance(80 * time.Millisecond)
	mid := px()
	if uiuxMotionRGB(mid, 217, 217, 217) || uiuxMotionRGB(mid, 64, 150, 255) {
		t.Fatalf("输入框 hover 80ms 仍为端点色 %v", mid)
	}
	tt.Advance(240 * time.Millisecond)
	if got := px(); !uiuxMotionRGB(got, 64, 150, 255) {
		t.Fatalf("输入框 hover 320ms 描边 = %v，want #4096ff", got)
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("输入框 hover 过渡结束后仍请求帧")
	}
}

// TestUIUXMotionTextAreaHoverTransition：antd textarea 沿用 `transition: all
// 300ms`（CSS ease）；TextArea 外框的描边也应 300ms 渐变到 hover 色。
func TestUIUXMotionTextAreaHoverTransition(t *testing.T) {
	value := ""
	tt := ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(24).Children(func() {
			ant.TextArea(c, &value, ant.TextAreaRows(2), ant.Placeholder("请输入"), ant.AriaLabel("动效文本域"))
		})
	}, 360, 140)
	tt.Frame()
	tt.Move(2, 2)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	field, ok := tt.AccessByRole(ui.RoleTextField, "动效文本域")
	if !ok {
		t.Fatal("找不到 TextArea")
	}
	x, y := int(field.Bounds.X+field.Bounds.W/2), 24
	px := func() color.RGBA { return tt.Image().RGBAAt(x, y) }
	if got := px(); !uiuxMotionRGB(got, 217, 217, 217) {
		t.Fatalf("hover 前 TextArea 描边 = %v，want #d9d9d9", got)
	}
	tt.Move(field.Bounds.X+field.Bounds.W/2, field.Bounds.Y+field.Bounds.H/2)
	if got := px(); !uiuxMotionRGB(got, 217, 217, 217) {
		t.Fatalf("TextArea hover 首帧从基色起跳，实际 %v", got)
	}
	tt.Advance(80 * time.Millisecond)
	mid := px()
	if uiuxMotionRGB(mid, 217, 217, 217) || uiuxMotionRGB(mid, 64, 150, 255) {
		t.Fatalf("TextArea hover 80ms 仍为端点色 %v", mid)
	}
	tt.Advance(240 * time.Millisecond)
	if got := px(); !uiuxMotionRGB(got, 64, 150, 255) {
		t.Fatalf("TextArea hover 320ms 描边 = %v，want #4096ff", got)
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("TextArea hover 过渡结束后仍请求帧")
	}
}

// TestUIUXMotionTextAreaBufferHoverTransition：TextAreaBuffer 不是 antd
// 的控件（大文本性能变体），但外观与交互复用 TextArea；同样接 300ms CSS
// ease 的描边/阴影过渡，避免漏掉此入口。
func TestUIUXMotionTextAreaBufferHoverTransition(t *testing.T) {
	value := ui.NewTextBuffer("")
	tt := ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(24).Children(func() {
			ant.TextAreaBuffer(c, value, ant.TextAreaRows(2), ant.Placeholder("请输入"), ant.AriaLabel("动效缓冲文本域"))
		})
	}, 360, 140)
	tt.Frame()
	tt.Move(2, 2)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	field, ok := tt.AccessByRole(ui.RoleTextField, "动效缓冲文本域")
	if !ok {
		t.Fatal("找不到 TextAreaBuffer")
	}
	x, y := int(field.Bounds.X+field.Bounds.W/2), 24
	px := func() color.RGBA { return tt.Image().RGBAAt(x, y) }
	if got := px(); !uiuxMotionRGB(got, 217, 217, 217) {
		t.Fatalf("hover 前 TextAreaBuffer 描边 = %v，want #d9d9d9", got)
	}
	tt.Move(field.Bounds.X+field.Bounds.W/2, field.Bounds.Y+field.Bounds.H/2)
	if got := px(); !uiuxMotionRGB(got, 217, 217, 217) {
		t.Fatalf("TextAreaBuffer hover 首帧从基色起跳，实际 %v", got)
	}
	tt.Advance(80 * time.Millisecond)
	mid := px()
	if uiuxMotionRGB(mid, 217, 217, 217) || uiuxMotionRGB(mid, 64, 150, 255) {
		t.Fatalf("TextAreaBuffer hover 80ms 仍为端点色 %v", mid)
	}
	tt.Advance(240 * time.Millisecond)
	if got := px(); !uiuxMotionRGB(got, 64, 150, 255) {
		t.Fatalf("TextAreaBuffer hover 320ms 描边 = %v，want #4096ff", got)
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("TextAreaBuffer hover 过渡结束后仍请求帧")
	}
}

// TestUIUXMotionNumberInputHoverTransition：InputNumber 继承 Input 的 200ms
// CSS ease 描边过渡（而非 Button 的 easeInOut）。
func TestUIUXMotionNumberInputHoverTransition(t *testing.T) {
	n := 12.0
	tt := ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(24).Children(func() {
			ant.NumberInput(c, &n, ant.AriaLabel("动效数字"))
		})
	}, 360, 120)
	tt.Frame()
	tt.Move(2, 2)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	field, ok := tt.AccessByRole(ui.RoleTextField, "动效数字")
	if !ok {
		t.Fatal("找不到 NumberInput")
	}
	x, y := int(field.Bounds.X+field.Bounds.W/2), 24
	px := func() color.RGBA { return tt.Image().RGBAAt(x, y) }
	if got := px(); !uiuxMotionRGB(got, 217, 217, 217) {
		t.Fatalf("hover 前 NumberInput 描边 = %v，want #d9d9d9", got)
	}
	tt.Move(field.Bounds.X+field.Bounds.W/2, field.Bounds.Y+field.Bounds.H/2)
	if got := px(); !uiuxMotionRGB(got, 217, 217, 217) {
		t.Fatalf("NumberInput hover 首帧从基色起跳，实际 %v", got)
	}
	tt.Advance(80 * time.Millisecond)
	mid := px()
	if uiuxMotionRGB(mid, 217, 217, 217) || uiuxMotionRGB(mid, 64, 150, 255) {
		t.Fatalf("NumberInput hover 80ms 仍为端点色 %v", mid)
	}
	tt.Advance(160 * time.Millisecond)
	if got := px(); !uiuxMotionRGB(got, 64, 150, 255) {
		t.Fatalf("NumberInput hover 240ms 描边 = %v，want #4096ff", got)
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("NumberInput hover 过渡结束后仍请求帧")
	}
}

// TestUIUXMotionSearchInputButtonTransition：SearchInput 右侧的实底搜索按钮
// 与 Button 一样使用 200ms motionEaseInOut 的状态色过渡。
func TestUIUXMotionSearchInputButtonTransition(t *testing.T) {
	query := ""
	tt := ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(24).Children(func() {
			ant.SearchInput(c, &query, ant.AriaLabel("动效搜索")).FillWidth()
		})
	}, 360, 100)
	tt.Frame()
	tt.Move(2, 2)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	btn, ok := tt.AccessByRole(ui.RoleButton, ant.DefaultLocale().Search)
	if !ok {
		t.Fatal("找不到 SearchInput 搜索按钮")
	}
	x, y := int(btn.Bounds.X)+4, int(btn.Bounds.Y+btn.Bounds.H/2)
	px := func() color.RGBA { return tt.Image().RGBAAt(x, y) }
	if got := px(); !uiuxMotionRGB(got, 22, 119, 255) {
		t.Fatalf("hover 前搜索按钮底色 = %v，want #1677ff", got)
	}
	tt.Move(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
	if got := px(); !uiuxMotionRGB(got, 22, 119, 255) {
		t.Fatalf("搜索按钮 hover 首帧从基色起跳，实际 %v", got)
	}
	tt.Advance(80 * time.Millisecond)
	mid := px()
	if uiuxMotionRGB(mid, 22, 119, 255) || uiuxMotionRGB(mid, 64, 150, 255) {
		t.Fatalf("搜索按钮 hover 80ms 仍为端点色 %v", mid)
	}
	tt.Advance(240 * time.Millisecond)
	if got := px(); !uiuxMotionRGB(got, 64, 150, 255) {
		t.Fatalf("搜索按钮 hover 320ms 底色 = %v，want #4096ff", got)
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("搜索按钮 hover 过渡结束后仍请求帧")
	}
}

// TestUIUXMotionSearchInputButtonIconTransition：SearchInput 的手绘按钮不是
// ant Button 本身，它的搜索图标前景色也要像 Button 那样用 AnimateColor 补间。
// 用 disabled 切换让图标从 hover 后的亮色过渡到 colorTextDisabled（实底
// primary 启用态的 fg 恒白，hover 自身看不出图标色差）。
func TestUIUXMotionSearchInputButtonIconTransition(t *testing.T) {
	disabled := false
	query := ""
	tt := ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(24).Children(func() {
			ant.SearchInput(c, &query, ant.AriaLabel("图标动效"), ant.Disabled(disabled)).FillWidth()
		})
	}, 360, 100)
	tt.Frame()
	tt.Move(2, 2)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	btn, ok := tt.AccessByRole(ui.RoleButton, ant.DefaultLocale().Search)
	if !ok {
		t.Fatal("找不到 SearchInput 搜索按钮")
	}
	// 图标是按钮内最亮的像素；从静态帧找出它的坐标后跟踪同一像素。
	bx, by, best := 0, 0, -1
	for y := int(btn.Bounds.Y) + 2; y < int(btn.Bounds.Y+btn.Bounds.H)-2; y++ {
		for x := int(btn.Bounds.X) + 2; x < int(btn.Bounds.X+btn.Bounds.W)-2; x++ {
			p := tt.Image().RGBAAt(x, y)
			if sum := int(p.R) + int(p.G) + int(p.B); sum > best {
				best, bx, by = sum, x, y
			}
		}
	}
	rest := tt.Image().RGBAAt(bx, by)
	if rest.R < 200 || rest.G < 200 || rest.B < 200 {
		t.Fatalf("未找到搜索按钮的亮色图标内部像素: %v", rest)
	}
	disabled = true
	tt.Frame()
	if got := tt.Image().RGBAAt(bx, by); got != rest {
		t.Fatalf("禁用切换首帧图标颜色跳变: %v -> %v", rest, got)
	}
	tt.Advance(80 * time.Millisecond)
	mid := tt.Image().RGBAAt(bx, by)
	if mid == rest || mid == (color.RGBA{R: 185, G: 185, B: 185, A: 255}) {
		t.Fatalf("禁用切换 80ms 图标仍为端点色 %v", mid)
	}
	tt.Advance(160 * time.Millisecond)
	if got := tt.Image().RGBAAt(bx, by); got != (color.RGBA{R: 185, G: 185, B: 185, A: 255}) {
		t.Fatalf("禁用切换 240ms 图标颜色 = %v，want #b9b9b9", got)
	}
	if tt.FramePending() {
		t.Fatal("搜索按钮图标过渡结束后仍请求帧")
	}
}

// Round 2 用例的 “Advance(80ms) 中间色” 是 Tester 推进后的末帧（默认 60Hz
// 约 66.7ms），不是 80ms 的理论进度；断言固定该帧的实测颜色。
//
// TestUIUXMotionCheckboxStateColorTransition：antd Checkbox 方块的状态色
// 过渡 300ms CSS ease；v1 选中/取消与 hover 都直接改 box 背景/描边，需要
// 补间。取方块左上内部像素，避开居中白勾。
func TestUIUXMotionCheckboxStateColorTransition(t *testing.T) {
	checked := false
	tt := ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(24).Children(func() {
			ant.Checkbox(c, &checked, "同意协议")
		})
	}, 320, 120)
	tt.Frame()
	tt.Move(2, 2)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	px := func() color.RGBA { return tt.Image().RGBAAt(28, 26) }
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	accent := color.RGBA{R: 22, G: 119, B: 255, A: 255}
	if got := px(); got != white {
		t.Fatalf("未选 Checkbox 方块内部 = %v，want #ffffff", got)
	}
	checked = true
	tt.Frame()
	if got := px(); got != white {
		t.Fatalf("选中首帧方格已跳到目标色: %v", got)
	}
	tt.Advance(80 * time.Millisecond)
	mid := px()
	if !uiuxMotionNearRGB(mid, 174, 208, 255, 2) {
		t.Fatalf("Checkbox 选中 Advance(80ms) 中间色 = %v，want ≈ rgb(174 208 255)（EaseCSS 曲线）", mid)
	}
	tt.Advance(300 * time.Millisecond)
	if got := px(); got != accent {
		t.Fatalf("Checkbox 选中 380ms 方块 = %v，want #1677ff", got)
	}
	if tt.FramePending() {
		t.Fatal("Checkbox 方块过渡结束后仍请求帧")
	}
}

// TestUIUXMotionRadioStateColorTransition：antd Radio 外环状态色 200ms
// CSS ease（内点几何另属后续）；选中时环体/底色从白变主色应有中间帧。
func TestUIUXMotionRadioStateColorTransition(t *testing.T) {
	selected := "b"
	tt := ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(24).Children(func() {
			ant.Radio(c, &selected, "a", "选项")
		})
	}, 320, 120)
	tt.Frame()
	tt.Move(2, 2)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	px := func() color.RGBA { return tt.Image().RGBAAt(29, 27) }
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	accent := color.RGBA{R: 22, G: 119, B: 255, A: 255}
	if got := px(); got != white {
		t.Fatalf("未选 Radio 环内底色 = %v，want #ffffff", got)
	}
	selected = "a"
	tt.Frame()
	if got := px(); got != white {
		t.Fatalf("Radio 选中首帧外环已跳到目标色: %v", got)
	}
	tt.Advance(80 * time.Millisecond)
	mid := px()
	if !uiuxMotionNearRGB(mid, 121, 177, 255, 2) {
		t.Fatalf("Radio 选中 Advance(80ms) 中间色 = %v，want ≈ rgb(121 177 255)（EaseCSS 曲线）", mid)
	}
	tt.Advance(200 * time.Millisecond)
	if got := px(); got != accent {
		t.Fatalf("Radio 选中 280ms 外环 = %v，want #1677ff", got)
	}
	if tt.FramePending() {
		t.Fatal("Radio 外环过渡结束后仍请求帧")
	}
}

// TestUIUXMotionSwitchStateColorTransition：antd Switch 轨道底色 200ms
// CSS ease（根 transition 未指定 timing-function；200ms 时选中主色）。取打开前被白色滑块盖住、打开后露出的
// 轨道像素；打开首帧先显示旧关闭色，再经中间色到主色。
func TestUIUXMotionSwitchStateColorTransition(t *testing.T) {
	on := false
	tt := ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(24).Children(func() {
			ant.Switch(c, &on, ant.AriaLabel("动效开关"))
		})
	}, 320, 120)
	tt.Frame()
	tt.Move(2, 2)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	track, ok := tt.AccessByRole(ui.RoleSwitch, "动效开关")
	if !ok {
		t.Fatal("找不到 Switch")
	}
	x, y := int(track.Bounds.X)+16, int(track.Bounds.Y+track.Bounds.H/2)
	px := func() color.RGBA { return tt.Image().RGBAAt(x, y) }
	on = true
	tt.Frame()
	first := px()
	if !uiuxMotionRGB(first, 191, 191, 191) {
		t.Fatalf("Switch 打开首帧轨道 = %v，want 关闭色 #bfbfbf", first)
	}
	tt.Advance(80 * time.Millisecond)
	mid := px()
	if !uiuxMotionNearRGB(mid, 94, 149, 228, 2) {
		t.Fatalf("Switch 打开 Advance(80ms) 中间色 = %v，want ≈ rgb(94 149 228)（EaseCSS 曲线）", mid)
	}
	tt.Advance(200 * time.Millisecond)
	if got := px(); !uiuxMotionRGB(got, 22, 119, 255) {
		t.Fatalf("Switch 打开 280ms 轨道 = %v，want #1677ff", got)
	}
	if tt.FramePending() {
		t.Fatal("Switch 轨道过渡结束后仍请求帧")
	}
}
