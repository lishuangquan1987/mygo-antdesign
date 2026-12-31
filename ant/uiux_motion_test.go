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

// uiuxMotionKnobRun 返回 Switch 轨道中心上方 1px 行里最长的近白连续段。
// AccessByRole 只给整条轨道的 bounds；中心行在带 checked/unchecked children
// 的反向 80ms 会与“关”字白笔画合并（41..62），上移 1px 的该行是干净滑块圆
// （同一时刻 41..57），可作滑块左右缘。
func uiuxMotionKnobRun(tt *ui.Tester, r ui.Rect) (int, int) {
	y := int(r.Y+r.H/2) - 1
	img := tt.Image()
	bestStart, bestLen, start := -1, 0, -1
	for x := int(r.X) + 2; x < int(r.X+r.W)-2; x++ {
		c := img.RGBAAt(x, y)
		if c.R >= 250 && c.G >= 250 && c.B >= 250 {
			if start < 0 {
				start = x
			}
		} else if start >= 0 {
			if x-start > bestLen {
				bestStart, bestLen = start, x-start
			}
			start = -1
		}
	}
	if start >= 0 && int(r.X+r.W)-2-start > bestLen {
		bestStart, bestLen = start, int(r.X+r.W)-2-start
	}
	return bestStart, bestStart + bestLen - 1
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
	// 外环 200ms 已到位，但 300ms 内点几何仍在走；再到 380ms 才真正 settle。
	tt.Advance(100 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("Radio 外环与内点过渡结束后仍请求帧")
	}
}

// TestUIUXMotionSwitchStateColorTransition：antd Switch 轨道底色 200ms
// CSS ease（根 transition 未指定 timing-function；200ms 时选中主色）。取轨道
// 顶边内沿（y+1）：滑块上下各有 2px 内边距，运动中也不遮这一行，能稳定读到底色。
// 打开首帧先显示旧关闭色，再经中间色到主色。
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
	x, y := int(track.Bounds.X+track.Bounds.W/2), int(track.Bounds.Y)+1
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

// TestUIUXMotionCheckboxCheckTransition：antd Checkbox 勾入场 200ms
// EaseOutBack、延迟 100ms；退场 scale 100ms EaseInBack、opacity 100ms
// CSS 默认 ease。v1 用常驻勾 + AnimateTo→Scale / AnimateTo→Opacity
// （Element.Opacity 钳制 0..1），隐藏态 scale(0)。采样点用 AccessByRole 的
// Checkbox 行左缘 (x,y)；方块 16px，勾在 x+9,y+8，不受勾影响的底色内部点
// 取 x+6,y+8。
func TestUIUXMotionCheckboxCheckTransition(t *testing.T) {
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
	row, ok := tt.AccessByRole(ui.RoleCheckBox, "同意协议")
	if !ok {
		t.Fatal("找不到 Checkbox")
	}
	x, y := int(row.Bounds.X), int(row.Bounds.Y)
	px := func(dx int) color.RGBA { return tt.Image().RGBAAt(x+dx, y+8) }
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	accent := color.RGBA{R: 22, G: 119, B: 255, A: 255}
	if px(9) != white || px(6) != white {
		t.Fatalf("未选中基线 = mark %v / bg %v，want 双白", px(9), px(6))
	}
	checked = true
	tt.Frame()
	if px(9) != white || px(6) != white {
		t.Fatalf("选中首帧不该立即出现勾: mark %v / bg %v", px(9), px(6))
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	if mark, bg := px(9), px(6); mark != bg {
		t.Fatalf("勾在 100ms 延迟前已出现: mark %v / bg %v", mark, bg)
	}
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	if got := px(9); !uiuxMotionNearRGB(got, 116, 174, 255, 2) {
		t.Fatalf("Checkbox 勾进场 130ms = %v，want ≈ rgb(116 174 255) 中间色", got)
	}
	tt.Advance(150 * time.Millisecond)
	tt.Frame()
	if px(9) == px(6) {
		t.Fatalf("Checkbox 勾进场 280ms 仍与背景同色 %v", px(9))
	}
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	if got := px(9); !uiuxMotionNearRGB(got, 208, 228, 255, 2) {
		t.Fatalf("Checkbox 勾进场 380ms = %v，want ≈ rgb(208 228 255)", got)
	}
	if got := px(6); got != accent {
		t.Fatalf("Checkbox 选中底色 380ms = %v，want #1677ff", got)
	}
	if tt.FramePending() {
		t.Fatal("Checkbox 勾进场结束后仍请求帧")
	}

	// 退场 100ms EaseInBack，不沿用入场的 100ms 延迟。
	checked = false
	tt.Frame()
	if px(9) == px(6) {
		t.Fatalf("Checkbox 勾退场首帧已消失: mark %v / bg %v", px(9), px(6))
	}
	tt.Advance(20 * time.Millisecond)
	tt.Frame()
	if got := px(9); !uiuxMotionNearRGB(got, 140, 188, 255, 2) {
		t.Fatalf("Checkbox 勾退场 20ms = %v，want ≈ rgb(140 188 255)", got)
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	if mark, bg := px(9), px(6); mark != bg {
		t.Fatalf("Checkbox 勾退场 100ms 后仍可见: mark %v / bg %v", mark, bg)
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if px(9) != white || px(6) != white {
		t.Fatalf("Checkbox 勾退场 settle = %v / %v，want 双白", px(9), px(6))
	}
	if tt.FramePending() {
		t.Fatal("Checkbox 勾退场结束后仍请求帧")
	}
}

// TestUIUXMotionCheckboxMixedTransition：Checkbox 半选中心 8×8 点在
// 100ms EaseInBack 中缩放淡入/淡出；底色一直是 Surface，所以中心像素能
// 直接分辨点。常驻点放在覆盖内容盒的绝对层里，不挤偏同框的勾。
func TestUIUXMotionCheckboxMixedTransition(t *testing.T) {
	state := ui.CheckOff
	tt := ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(24).Children(func() {
			ant.CheckboxState(c, &state, "全选")
		})
	}, 320, 120)
	tt.Frame()
	tt.Move(2, 2)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	row, ok := tt.AccessByRole(ui.RoleCheckBox, "全选")
	if !ok {
		t.Fatal("找不到 CheckboxState")
	}
	x, y := int(row.Bounds.X), int(row.Bounds.Y)
	px := func() color.RGBA { return tt.Image().RGBAAt(x+8, y+8) }
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	accent := color.RGBA{R: 22, G: 119, B: 255, A: 255}
	if px() != white {
		t.Fatalf("未选 CheckboxState 中心 = %v，want 白", px())
	}
	state = ui.CheckMixed
	tt.Frame()
	if px() != white {
		t.Fatalf("半选首帧不该立即出现 8×8 点: %v", px())
	}
	for i := 0; i < 7; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if got := px(); !uiuxMotionNearRGB(got, 228, 239, 255, 2) {
		t.Fatalf("Checkbox 半选点 70ms = %v，want ≈ rgb(228 239 255)", got)
	}
	tt.Advance(30 * time.Millisecond)
	tt.Frame()
	if px() != accent {
		t.Fatalf("Checkbox 半选点 100ms = %v，want #1677ff", px())
	}
	if tt.FramePending() {
		t.Fatal("Checkbox 半选点入场结束后仍请求帧")
	}

	state = ui.CheckOff
	tt.Frame()
	if px() != accent {
		t.Fatalf("半选点退场首帧 = %v，want 仍为 #1677ff", px())
	}
	for i := 0; i < 5; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if got := px(); !uiuxMotionNearRGB(got, 209, 228, 255, 2) {
		t.Fatalf("Checkbox 半选点退场 50ms = %v，want ≈ rgb(209 228 255)", got)
	}
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	if px() != white {
		t.Fatalf("Checkbox 半选点退场 100ms = %v，want 白", px())
	}
	if tt.FramePending() {
		t.Fatal("Checkbox 半选点退场结束后仍请求帧")
	}
}

// TestUIUXMotionRadioDotTransition：Radio 内点 300ms EaseInOutCirc 缩放淡入/
// 淡出。中心取圆环左上缘 (x+8,y+8)，外环底色对照取 (x+5,y+5)，避开内点。
// 内点在 140ms 仍是中间半径/透明度，320ms 才 settle。
func TestUIUXMotionRadioDotTransition(t *testing.T) {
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
	row, ok := tt.AccessByRole(ui.RoleRadio, "选项")
	if !ok {
		t.Fatal("找不到 Radio")
	}
	x, y := int(row.Bounds.X), int(row.Bounds.Y)
	pxCenter := func() color.RGBA { return tt.Image().RGBAAt(x+8, y+8) }
	pxRing := func() color.RGBA { return tt.Image().RGBAAt(x+5, y+5) }
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	accent := color.RGBA{R: 22, G: 119, B: 255, A: 255}
	if pxCenter() != white || pxRing() != white {
		t.Fatalf("未选 Radio 基线 = %v / %v，want 双白", pxCenter(), pxRing())
	}
	selected = "a"
	tt.Frame()
	for i := 0; i < 7; i++ {
		tt.Advance(20 * time.Millisecond)
		tt.Frame()
	}
	if got := pxCenter(); !uiuxMotionNearRGB(got, 138, 187, 255, 2) {
		t.Fatalf("Radio 内点 140ms 中心 = %v，want ≈ rgb(138 187 255)", got)
	}
	if got := pxRing(); !uiuxMotionNearRGB(got, 36, 127, 255, 2) {
		t.Fatalf("Radio 外环 140ms = %v，want ≈ rgb(36 127 255)", got)
	}
	if pxCenter() == pxRing() {
		t.Fatalf("Radio 内点 140ms 仍与环底同色: %v", pxCenter())
	}
	tt.Advance(180 * time.Millisecond)
	tt.Frame()
	if pxCenter() != white || pxRing() != accent {
		t.Fatalf("Radio 内点 320ms = 中心 %v / 环 %v，want 白 / #1677ff", pxCenter(), pxRing())
	}
	if tt.FramePending() {
		t.Fatal("Radio 内点入场结束后仍请求帧")
	}

	// 改选 b：内点同样 300ms 退出；外环只做 200ms 颜色过渡。
	selected = "b"
	tt.Frame()
	for i := 0; i < 4; i++ {
		tt.Advance(20 * time.Millisecond)
		tt.Frame()
	}
	if got := pxCenter(); !uiuxMotionNearRGB(got, 248, 251, 255, 2) {
		t.Fatalf("Radio 内点退场 80ms 中心 = %v，want ≈ rgb(248 251 255)", got)
	}
	if got := pxRing(); !uiuxMotionNearRGB(got, 181, 212, 255, 2) {
		t.Fatalf("Radio 外环退场 80ms = %v，want ≈ rgb(181 212 255)", got)
	}
	if pxCenter() == pxRing() {
		t.Fatalf("Radio 内点退场 80ms 已消失（与环底同色 %v）", pxCenter())
	}
	tt.Advance(240 * time.Millisecond)
	tt.Frame()
	if pxCenter() != white || pxRing() != white {
		t.Fatalf("Radio 内点退场 320ms = %v / %v，want 双白", pxCenter(), pxRing())
	}
	if tt.FramePending() {
		t.Fatal("Radio 内点退场结束后仍请求帧")
	}
}

// TestUIUXMotionCheckboxGroupStartupSettled：CheckboxGroup 的主力状态从
// 上一帧子项列表推导，首帧 items 还为空、第二帧才拿到初始 true/false。这个
// “同步”不是用户切换，必须立即落位；否则固定时钟首帧会停在 off，且持续请求帧。
func TestUIUXMotionCheckboxGroupStartupSettled(t *testing.T) {
	run := func(t *testing.T, a, b bool, dx, dy int) {
		t.Helper()
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.CheckboxGroup(c, "通知方式", func() {
					ant.Checkbox(c, &a, "邮件")
					ant.Checkbox(c, &b, "短信")
				})
			})
		}, 360, 200)
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("CheckboxGroup 首次同步仍在请求帧（初始状态不该发起补间）")
		}
		row, ok := tt.AccessByRole(ui.RoleCheckBox, "通知方式")
		if !ok {
			t.Fatal("找不到 CheckboxGroup 主框")
		}
		got := tt.Image().RGBAAt(int(row.Bounds.X)+dx, int(row.Bounds.Y)+dy)
		if !uiuxMotionRGB(got, 22, 119, 255) {
			t.Fatalf("CheckboxGroup 首次同步主框采样 = %v，want 立即落位主色 #1677ff", got)
		}
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("CheckboxGroup 静置后仍在请求帧")
		}
	}
	// a=true,b=false → 半选：中心采样半选点；a=true,b=true → 全选：取底色内部点，
	// 验证 Round 2 的方块颜色 Transition 同样没有被首次同步误触发。
	t.Run("mixed initial", func(t *testing.T) { run(t, true, false, 8, 8) })
	t.Run("all selected initial", func(t *testing.T) { run(t, true, true, 4, 2) })
	t.Run("first change after sync animates", func(t *testing.T) {
		a, b := true, false
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.CheckboxGroup(c, "通知方式", func() {
					ant.Checkbox(c, &a, "邮件")
					ant.Checkbox(c, &b, "短信")
				})
			})
		}, 360, 200)
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("CheckboxGroup 首次同步仍在请求帧")
		}
		row, ok := tt.AccessByRole(ui.RoleCheckBox, "通知方式")
		if !ok {
			t.Fatal("找不到 CheckboxGroup 主框")
		}
		// 同步后不插入任何无变化的 Frame，立刻把 b 从 false 改为 true（mixed→on）。
		// 同步帧的 box.Transition 必须以 Duration -1 注册过，否则 v0.11.1 把这
		// 次 Transition 当 fresh，底色会直接跳到 #1677ff，跳过 300ms 补间。
		b = true
		tt.Frame()
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		got := tt.Image().RGBAAt(int(row.Bounds.X)+4, int(row.Bounds.Y)+2)
		if uiuxMotionRGB(got, 255, 255, 255) || uiuxMotionRGB(got, 22, 119, 255) {
			t.Fatalf("CheckboxGroup 同步后首次变色直接到端点色 %v（缺 300ms 补间）", got)
		}
	})
}

// TestUIUXMotionCheckboxRetoggleDuringExit：勾退场 60ms（仍在 100ms 退场中）
// 重新勾选。antd transition-delay 会冻结切换瞬间的中间值 100ms 再往 1 补；
// v0.11.1 AnimateTo 的 Delay 则会让旧退场继续跑完，造成“先消失再入场”的闪烁。
// checkboxMarkMotion 在目标带 Delay 且刚变化时先 Jump 到当前值再挂 Delay。
func TestUIUXMotionCheckboxRetoggleDuringExit(t *testing.T) {
	checked := true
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
	row, ok := tt.AccessByRole(ui.RoleCheckBox, "同意协议")
	if !ok {
		t.Fatal("找不到 Checkbox")
	}
	x, y := int(row.Bounds.X), int(row.Bounds.Y)
	px := func(dx int) color.RGBA { return tt.Image().RGBAAt(x+dx, y+8) }
	accent := color.RGBA{R: 22, G: 119, B: 255, A: 255}

	checked = false
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	tt.Frame()
	if px(9) == px(6) {
		t.Fatalf("退场 60ms 勾已不可见（测试前置失败）: mark %v bg %v", px(9), px(6))
	}
	checked = true
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	if px(9) == px(6) {
		t.Fatalf("重新勾选 50ms 后勾已消失（旧退场走完，Delay 未冻结）: mark %v bg %v", px(9), px(6))
	}
	tt.Advance(350 * time.Millisecond)
	tt.Frame()
	if got := px(9); !uiuxMotionNearRGB(got, 208, 228, 255, 2) {
		t.Fatalf("重新勾选 settle 后勾 = %v，want ≈ rgb(208 228 255)", got)
	}
	if got := px(6); got != accent {
		t.Fatalf("重新勾选 settle 后底色 = %v，want #1677ff", got)
	}
	if tt.FramePending() {
		t.Fatal("重新勾选退场重定向结束后仍请求帧")
	}
}

// TestUIUXMotionSwitchHandleTransition：antd Switch handle 的 `all 200ms
// ease-in-out`。轨道中心上方 1px 行最长的近白连续段是滑块；Key 让它在 checked/
// unchecked children 顺序互换后仍是同一个节点。取轨道顶边内沿读底色可避开
// 滑块；Position 与 Shadows 都由运动自己的 Transition 驱动（根底色仍是
// Round 2 的 200ms CSS ease）。
func TestUIUXMotionSwitchHandleTransition(t *testing.T) {
	run := func(t *testing.T, label string, opts ...ant.ControlOption) {
		t.Helper()
		on := false
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				swOpts := append([]ant.ControlOption{ant.AriaLabel(label)}, opts...)
				ant.Switch(c, &on, swOpts...)
			})
		}, 320, 120)
		tt.Frame()
		tt.Move(2, 2)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		track, ok := tt.AccessByRole(ui.RoleSwitch, label)
		if !ok {
			t.Fatal("找不到 Switch")
		}
		startL, startR := uiuxMotionKnobRun(tt, track.Bounds)
		if startL < 0 {
			t.Fatal("找不到滑块白色核心")
		}
		knobW := startR - startL + 1
		if knobW < 12 || knobW > 22 {
			t.Fatalf("滑块白色核心宽 = %d，不符合 18px（小号 12px）量级", knobW)
		}
		finalL := int(track.Bounds.X+track.Bounds.W) - 2 - knobW
		if finalL <= startL {
			t.Fatalf("滑块终点 %d 不应在起点 %d 左侧", finalL, startL)
		}
		on = true
		tt.Frame()
		if got, _ := uiuxMotionKnobRun(tt, track.Bounds); got != startL {
			t.Fatalf("打开首帧滑块就跳到 %d（起点 %d），Position 未补间", got, startL)
		}
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		midL, _ := uiuxMotionKnobRun(tt, track.Bounds)
		if midL <= startL || midL >= finalL {
			t.Fatalf("打开 80ms 滑块左缘 = %d，不处于 %d→%d 中间", midL, startL, finalL)
		}
		tt.Advance(120 * time.Millisecond)
		tt.Frame()
		if got, _ := uiuxMotionKnobRun(tt, track.Bounds); got != finalL {
			t.Fatalf("打开 200ms 滑块左缘 = %d，want %d", got, finalL)
		}
		if tt.FramePending() {
			t.Fatal("Switch 滑块打开 200ms 后仍请求帧")
		}
		// 反向关闭也走同一路径。
		on = false
		tt.Frame()
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
		midL, _ = uiuxMotionKnobRun(tt, track.Bounds)
		if midL <= startL || midL >= finalL {
			t.Fatalf("关闭 80ms 滑块左缘 = %d，不处于 %d→%d 中间", midL, finalL, startL)
		}
		tt.Advance(120 * time.Millisecond)
		tt.Frame()
		if got, _ := uiuxMotionKnobRun(tt, track.Bounds); got != startL {
			t.Fatalf("关闭 200ms 滑块左缘 = %d，want %d", got, startL)
		}
		if tt.FramePending() {
			t.Fatal("Switch 滑块关闭 200ms 后仍请求帧")
		}
	}
	t.Run("default", func(t *testing.T) { run(t, "动效滑块") })
	t.Run("with children", func(t *testing.T) {
		run(t, "文字动效滑块",
			ant.SwitchCheckedChildren("开"), ant.SwitchUncheckedChildren("关"))
	})
	t.Run("small", func(t *testing.T) { run(t, "小号动效滑块", ant.Size(ant.Small)) })
}

// TestUIUXMotionSwitchDisabledTransition：antd 6.7.2 的 disabled/loading
// 规则是 `.ant-switch-disabled * { box-shadow:none }`（不命中 handle 的
// ::before），所以 handle 阴影始终存在；真正变化的是 root opacity 从 1
// 补到 0.65（root `transition: all 200ms`，CSS ease）。同时断言：
//   - 顶边内沿（y+1）读出 root opacity 的 191→209→213 中间渐变；
//   - 阴影点（x+10,y+21）在禁用 settle 后是 200（阴影仍在），而不是去掉阴影
//     后的 213；重新启用再平滑回 170，且没有挂起帧。
func TestUIUXMotionSwitchDisabledTransition(t *testing.T) {
	disabled, on := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(24).Children(func() {
			ant.Switch(c, &on, ant.AriaLabel("阴影开关"), ant.Disabled(disabled))
		})
	}, 320, 160)
	tt.Frame()
	tt.Move(2, 2)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	track, ok := tt.AccessByRole(ui.RoleSwitch, "阴影开关")
	if !ok {
		t.Fatal("找不到 Switch")
	}
	pxShadow := func() color.RGBA {
		return tt.Image().RGBAAt(int(track.Bounds.X)+10, int(track.Bounds.Y)+21)
	}
	pxTop := func() color.RGBA {
		return tt.Image().RGBAAt(int(track.Bounds.X+track.Bounds.W/2), int(track.Bounds.Y)+1)
	}
	enabled := pxShadow()
	disabled = true
	tt.Frame()
	if pxTop() != (color.RGBA{R: 191, G: 191, B: 191, A: 255}) {
		t.Fatalf("禁用首帧 root opacity 已跳: top %v", pxTop())
	}
	for i := 0; i < 4; i++ {
		tt.Advance(25 * time.Millisecond)
		tt.Frame()
	}
	if got := pxTop(); !uiuxMotionNearRGB(got, 209, 209, 209, 2) {
		t.Fatalf("禁用 100ms root opacity 底色 = %v，want ≈ rgb(209 209 209) 中间态", got)
	}
	if got := pxShadow(); !uiuxMotionNearRGB(got, 194, 197, 195, 2) {
		t.Fatalf("禁用 100ms 阴影点 = %v，want ≈ rgb(194 197 195) 中间态", got)
	}
	for i := 0; i < 4; i++ {
		tt.Advance(25 * time.Millisecond)
		tt.Frame()
	}
	if got := pxTop(); !uiuxMotionNearRGB(got, 213, 213, 213, 2) {
		t.Fatalf("禁用 200ms root opacity 底色 = %v，want ≈ rgb(213 213 213)", got)
	}
	if got := pxShadow(); !uiuxMotionNearRGB(got, 200, 202, 200, 2) {
		t.Fatalf("禁用 200ms 阴影点 = %v，want ≈ rgb(200 202 200)（阴影仍在）", got)
	}
	if tt.FramePending() {
		t.Fatal("Switch 禁用 opacity 过渡结束后仍请求帧")
	}
	disabled = false
	tt.Frame()
	for i := 0; i < 4; i++ {
		tt.Advance(25 * time.Millisecond)
		tt.Frame()
	}
	if got := pxTop(); !uiuxMotionNearRGB(got, 195, 195, 195, 2) {
		t.Fatalf("重新启用 100ms root opacity 底色 = %v，want ≈ rgb(195 195 195) 中间态", got)
	}
	if got := pxShadow(); !uiuxMotionNearRGB(got, 176, 180, 177, 2) {
		t.Fatalf("重新启用 100ms 阴影点 = %v，want ≈ rgb(176 180 177) 中间态", got)
	}
	for i := 0; i < 4; i++ {
		tt.Advance(25 * time.Millisecond)
		tt.Frame()
	}
	if got := pxTop(); !uiuxMotionRGB(got, 191, 191, 191) {
		t.Fatalf("重新启用 200ms root opacity 底色 = %v，want #bfbfbf", got)
	}
	if got := pxShadow(); !uiuxMotionNearRGB(got, enabled.R, enabled.G, enabled.B, 2) {
		t.Fatalf("重新启用 200ms 阴影像素 = %v，want 回到启用态 %v", got, enabled)
	}
	if tt.FramePending() {
		t.Fatal("Switch 重新启用 opacity 过渡结束后仍请求帧")
	}
}
