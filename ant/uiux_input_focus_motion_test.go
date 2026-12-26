package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

func inputMotionProgress(base, mid, final uint8) float64 {
	return float64(int(base)-int(mid)) / float64(int(base)-int(final))
}

func inputMotionAbs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// TestUIUXInputFocusMotionCSSEase：antd 6.7.2 Input/InputNumber 的
// `transition: all .2s` 未写 timing-function，即 CSS ease
// cubic-bezier(.25,.1,.25,1)，不是 antd 的 motionEaseInOut。此前的
// inputFrame 用错缓动；NumberInput 的自建外框更是完全无 ui.Animate，点击
// 聚焦时 1px 主色边 + 2px 10% 光环在下一帧硬切。
//
// 计帧：Tester.Focus 自带一帧，之后每 Frame 推进 16ms。Focus 后 5 帧为
// 96ms（t=.48，CSS ease→.782）；再 6 帧到192ms 仍应 Animating，下一帧到
// 208ms 应稳定。只比较边框 R 通道的 base→mid→final 归一进度；旧
// EaseAntdInOut(.48)=.462 或硬切的 1 都明显不在 ±.035 内。
func TestUIUXInputFocusMotionCSSEase(t *testing.T) {
	cases := []struct {
		name  string
		label string
		make  func() ui.Element
	}{
		{"TextInput", "文本", func() ui.Element {
			v := ui.NewSignal("hello")
			return ant.TextInput(v, ant.AriaLabel("文本"))
		}},
		{"NumberInput", "数量", func() ui.Element {
			v := ui.NewSignal(12.0)
			return ant.NumberInput(v, ant.NumberRange(0, 99), ant.AriaLabel("数量"))
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Padding(24)).Children(func() { tc.make() })
			}, 360, 180)
			tt.SetLocale("zh-Hans")
			tt.Frame()
			tt.Frame()
			before := uiuxCopy(tt.Image())
			// 外框 (24,24) 90×32 的上描边中心；y=22 是其外的 2px 光环带。
			baseBorder := before.RGBAAt(69, 24)
			baseShadow := before.RGBAAt(69, 22)
			if err := tt.Focus(tc.label); err != nil {
				t.Fatalf("聚焦 %q 失败: %v", tc.label, err)
			}
			if !tt.Animating() {
				t.Fatal("聚焦后未开始边框/光环过渡")
			}
			for i := 0; i < 5; i++ {
				tt.Frame()
			}
			mid := uiuxCopy(tt.Image())
			midBorder := mid.RGBAAt(69, 24)
			midShadow := mid.RGBAAt(69, 22)
			for i := 0; i < 6; i++ {
				tt.Frame()
			}
			if !tt.Animating() {
				t.Error("聚焦 192ms 时尚应处于 200ms 过渡中（提前结束）")
			}
			tt.Frame()
			if tt.Animating() {
				t.Error("聚焦 208ms 后仍在动画（不应超过 200ms）")
			}
			fin := uiuxCopy(tt.Image())
			finalBorder := fin.RGBAAt(69, 24)
			finalShadow := fin.RGBAAt(69, 22)
			if baseBorder == finalBorder {
				t.Fatalf("聚焦没有改变边框颜色: %v", baseBorder)
			}
			got := inputMotionProgress(baseBorder.R, midBorder.R, finalBorder.R)
			want := float64(internal.EaseCSS(0.48))
			t.Logf("focus 96ms border R: base=%d mid=%d final=%d progress=%.3f want=%.3f",
				baseBorder.R, midBorder.R, finalBorder.R, got, want)
			if inputMotionAbs(got-want) > 0.035 {
				t.Errorf("聚焦 96ms 边框进度=%.3f，want CSS ease %.3f（旧 EaseInOut 或硬切会偏离）", got, want)
			}
			if baseShadow == finalShadow || midShadow == baseShadow || midShadow == finalShadow {
				t.Errorf("聚焦光环应走中间态: base=%v mid=%v final=%v", baseShadow, midShadow, finalShadow)
			}
			tt.Close()
		})
	}
}

// TestUIUXNumberInputHoverMotionCSSEase：悬停进入/离开 NumberInput 外框也走
// 同一 200ms CSS ease（与聚焦共用 inputFrame 过渡），且不是硬切；验证进入
// 96ms 的中间进度和移出后的反向回落、最终无残留。
func TestUIUXNumberInputHoverMotionCSSEase(t *testing.T) {
	v := ui.NewSignal(12.0)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.NumberInput(v, ant.NumberRange(0, 99), ant.AriaLabel("数量"))
		})
	}, 360, 180)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	base := uiuxCopy(tt.Image()).RGBAAt(69, 24)
	tt.MoveTo(ui.Point{X: 69, Y: 40}) // MoveTo 自带一帧
	if !tt.Animating() {
		t.Fatal("指针进入 NumberInput 后未开始边框过渡")
	}
	for i := 0; i < 5; i++ {
		tt.Frame()
	}
	midHover := tt.Image().RGBAAt(69, 24)
	for i := 0; i < 6; i++ {
		tt.Frame()
	}
	if !tt.Animating() {
		t.Error("悬停 192ms 时应仍在 200ms 过渡中")
	}
	tt.Frame()
	if tt.Animating() {
		t.Error("悬停 208ms 后仍在动画（不应超过 200ms）")
	}
	hover := tt.Image().RGBAAt(69, 24)
	if base == hover {
		t.Fatalf("悬停没有改变边框颜色: %v", base)
	}
	got := inputMotionProgress(base.R, midHover.R, hover.R)
	want := float64(internal.EaseCSS(0.48))
	t.Logf("hover 96ms border R: base=%d mid=%d final=%d progress=%.3f want=%.3f", base.R, midHover.R, hover.R, got, want)
	if inputMotionAbs(got-want) > 0.035 {
		t.Errorf("悬停 96ms 边框进度=%.3f，want CSS ease %.3f", got, want)
	}

	// 移出：反向 200ms 回到常规边框，最终像素等于初始。
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	if !tt.Animating() {
		t.Fatal("指针移出后未开始反向边框过渡")
	}
	for i := 0; i < 5; i++ {
		tt.Frame()
	}
	midOut := tt.Image().RGBAAt(69, 24)
	for i := 0; i < 7; i++ {
		tt.Frame()
	}
	if tt.Animating() {
		t.Error("指针移出 208ms 后仍在动画")
	}
	back := tt.Image().RGBAAt(69, 24)
	if midOut == hover || midOut == base {
		t.Errorf("移出 96ms 时应为 hover→base 的中间色: base=%v hover=%v mid=%v", base, hover, midOut)
	}
	if back != base {
		t.Errorf("移出过渡结束边框应回到初始 %v，实际 %v", base, back)
	}
	tt.Close()
}

// TestUIUXAllowClearIconHoverColorTransition：antd 6.7.2
// input/style/index.js:307-337 genAllowClearStyle 的清除图标声明
// `transition: color 300ms`（缺省 CSS ease），默认 colorTextQuaternary
// → hover colorIcon（→ active colorText）。本库 clearIcon 用圆底 Box 的
// Background 模拟 currentColor 的实心圆叉；给同一 Box 挂 300ms EaseCSS
// Colors，让 hover / pressed / 移出的背景色补间共享覆盖所有 clearControl
// 调用控件（TextInput / TextArea / NumberInput / Combobox / SelectSearch 等）。
func TestUIUXAllowClearIconHoverColorTransition(t *testing.T) {
	text := ui.NewSignal("abc")
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(240)).Children(func() {
			ant.TextInput(text, ant.AllowClear())
		})
	}, 360, 160)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("静止 AllowClear 输入框不应请求帧")
	}
	var btn ui.AccessInfo
	for _, a := range tt.AccessAll() {
		if a.Name == ant.CurrentLocale().Clear && a.Role == ui.RoleButton {
			btn = a
			break
		}
	}
	if btn.Bounds.W == 0 {
		t.Fatal("找不到 AllowClear 清除按钮")
	}
	// 按钮矩形内最深像素的 RGB 和（圆底颜色越深越小；白色 X 比圆底浅）。
	minSum := func() int { return uploadMinRGBSum(tt.Image(), btn.Bounds) }
	before := minSum()
	if before < 550 || before > 600 {
		t.Errorf("AllowClear 初始 minSum=%d，want colorTextQuaternary≈573", before)
	}
	tt.MoveTo(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("AllowClear 图标 hover 应启动 300ms 颜色过渡并请求帧")
	}
	first := minSum()
	if first == before {
		t.Errorf("AllowClear 图标 hover 首帧仍为初始色：minSum=%d", first)
	}
	hoverSamples := []int{first}
	for i := 0; i < 24 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		hoverSamples = append(hoverSamples, minSum())
	}
	if tt.FrameRequested() {
		t.Fatal("AllowClear 图标 hover 过渡超过预期帧仍未停稳")
	}
	final := hoverSamples[len(hoverSamples)-1]
	if final < 400 || final > 440 {
		t.Errorf("AllowClear 图标 hover 终态 minSum=%d，want colorIcon≈420", final)
	}
	hasMiddle := false
	for _, v := range hoverSamples {
		if v != before && v != final {
			hasMiddle = true
			break
		}
	}
	if !hasMiddle {
		t.Errorf("AllowClear 图标 hover 应经过中间色：before=%d samples=%v", before, hoverSamples)
	}
	// 指针移出：同样请求帧并平滑回到初始圆底颜色。
	tt.MoveTo(ui.Point{X: 4, Y: 4})
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("AllowClear 图标 hover 移出应启动回程过渡并请求帧")
	}
	leaveSamples := []int{minSum()}
	for i := 0; i < 24 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		leaveSamples = append(leaveSamples, minSum())
	}
	if tt.FrameRequested() {
		t.Fatal("AllowClear 图标移出过渡超过预期帧仍未停稳")
	}
	if got := leaveSamples[len(leaveSamples)-1]; got != before {
		t.Errorf("AllowClear 图标移出终态 minSum=%d，want 初始 %d", got, before)
	}
	hasMiddle = false
	for _, v := range leaveSamples {
		if v != final && v != before {
			hasMiddle = true
			break
		}
	}
	if !hasMiddle {
		t.Errorf("AllowClear 图标移出应经过中间色：final=%d samples=%v", final, leaveSamples)
	}
	if text.Peek() != "abc" {
		t.Errorf("仅 hover 不应改值：%q", text.Peek())
	}
}

// TestUIUXNumberInputStepMotionLinear：antd InputNumber 的 action 用
// `transition: all .2s linear`。Round27/80 已加 Colors 过渡，但旧目标仍是
// hover SurfaceHover 底 + Text 色；本轮对齐为 action 初始 colorIcon
// （TextTertiary）、hover 只把文字色转 handleHoverColor=colorPrimary 并去
// hover 底（input-number/style/index.js:146-166）。因此背景保持白色，用
// arrow 最暗像素 (101,33) 的 R 通道 177→96 验证 200ms linear（96ms 后
// MoveTo 一帧 + Advance96 = 128ms，期望 .64）。
func TestUIUXNumberInputStepMotionLinear(t *testing.T) {
	v := ui.NewSignal(12.0)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.NumberInput(v, ant.NumberRange(0, 99), ant.AriaLabel("数量"))
		})
	}, 360, 180)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	inc := ux3AllNamed(tt, ant.DefaultLocale().NumberIncrease)[0]
	b := inc.Bounds
	bgx, bgy := int(b.X)+4, int(b.Y+b.H/2) // 按钮左侧空背景，避开箭头
	bg := func() uint32 { return uiuxPx(tt.Image(), float32(bgx), float32(bgy)) }
	img := uiuxCopy(tt.Image())
	ix, iy, minSum := int(b.X), int(b.Y), 10000
	for y := int(b.Y); y < int(b.Y+b.H); y++ {
		for x := int(b.X); x < int(b.X+b.W); x++ {
			p := img.RGBAAt(x, y)
			if sum := int(p.R) + int(p.G) + int(p.B); sum < minSum {
				ix, iy, minSum = x, y, sum
			}
		}
	}
	inkAt := func() (r, g, b uint8) {
		v := uiuxPx(tt.Image(), float32(ix), float32(iy))
		return uint8(v >> 16), uint8(v >> 8), uint8(v)
	}
	baseR, baseG, baseB := inkAt()
	if baseR != baseG || baseG != baseB || baseR < 172 || baseR > 182 {
		t.Fatalf("初始 icon 最暗像素=%d,%d,%d，应为 colorIcon/TextTertiary 灰（约177）", baseR, baseG, baseB)
	}
	if got := bg(); got != 0xffffff {
		t.Fatalf("初始步进按钮背景=%06x，want ffffff", got)
	}
	tt.MoveTo(ux3Center(b)) // MoveTo 自带一帧
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("步进按钮 hover 未开始颜色过渡")
	}
	tt.Advance(96 * time.Millisecond)
	if !tt.FrameRequested() {
		t.Fatal("步进按钮 hover 96ms 时应仍在 200ms 过渡中")
	}
	midR, _, _ := inkAt()
	for i := 0; i < 40 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("步进按钮 hover 过渡超过预期帧仍未停稳")
	}
	finR, finG, finB := inkAt()
	if finR == baseR {
		t.Fatalf("步进按钮 hover 未改变 icon 色：%d,%d,%d", baseR, baseG, baseB)
	}
	if int(finB) <= int(finR)+80 {
		t.Errorf("步进按钮 hover icon 终色=%d,%d,%d，应为 colorPrimary 22,119,255", finR, finG, finB)
	}
	if got := bg(); got != 0xffffff {
		t.Errorf("antd hover 只改文字色，背景应保持 ffffff，实际 %06x", got)
	}
	got := inputMotionProgress(baseR, midR, finR)
	want := 0.64 // MoveTo 自带帧 + Advance96 = 128ms / 200ms linear
	t.Logf("step hover icon R: base=%d mid=%d final=%d progress=%.3f want linear %.3f", baseR, midR, finR, got, want)
	if inputMotionAbs(got-want) > 0.06 {
		t.Errorf("步进按钮 hover 96ms 进度=%.3f，want linear %.3f", got, want)
	}
	if v.Peek() != 12 {
		t.Errorf("仅 hover 不应改值: %v", v.Peek())
	}
}

// TestUIUXPasswordEyeHoverColorTransition：antd 6.7.2
// input/style/index.js:411-418 的 `.ant-input-password-icon` 声明
// `transition: all 300ms`（缺省 CSS ease），hover 由 colorIcon 转
// colorIconHover（colorText）。本库 PasswordInput 的眼睛 Icon 之前只在
// shown 时硬切 TextTertiary/Accent，也无 hover 色；现在用按钮 hover 信号
// 把 hover 色（Palette.Text）纳入同一 TextColor 绑定并挂 300ms EaseCSS
// Colors。保留显示态主色+斜线这一原有二态强化，不改点击语义。
func TestUIUXPasswordEyeHoverColorTransition(t *testing.T) {
	loc := ant.DefaultLocale()
	v := ui.NewSignal("secret")
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
			ant.PasswordInput(v, ant.AriaLabel("密码"))
		})
	}, 480, 100)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("静止 PasswordInput 不应请求帧")
	}
	show, ok := tt.AccessByRole(ui.RoleButton, loc.PasswordShow)
	if !ok {
		t.Fatal("找不到「显示密码」眼睛按钮")
	}
	minSum := func() int { return uploadMinRGBSum(tt.Image(), show.Bounds) }
	before := minSum()
	if before < 440 || before > 480 {
		t.Errorf("密码眼睛初始 minSum=%d，want colorIcon≈459", before)
	}
	center := ui.Point{X: show.Bounds.X + show.Bounds.W/2, Y: show.Bounds.Y + show.Bounds.H/2}
	tt.MoveTo(center)
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("密码眼睛 hover 应启动 300ms 颜色过渡并请求帧")
	}
	first := minSum()
	if first == before {
		t.Errorf("密码眼睛 hover 首帧仍为初始色：minSum=%d", first)
	}
	hoverSamples := []int{first}
	for i := 0; i < 24 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		hoverSamples = append(hoverSamples, minSum())
	}
	if tt.FrameRequested() {
		t.Fatal("密码眼睛 hover 过渡超过预期帧仍未停稳")
	}
	final := hoverSamples[len(hoverSamples)-1]
	if final < 150 || final > 190 {
		t.Errorf("密码眼睛 hover 终态 minSum=%d，want colorIconHover≈168", final)
	}
	hasMiddle := false
	for _, v := range hoverSamples {
		if v != before && v != final {
			hasMiddle = true
			break
		}
	}
	if !hasMiddle {
		t.Errorf("密码眼睛 hover 应经过中间色：before=%d samples=%v", before, hoverSamples)
	}
	// 指针移出：同样请求帧并平滑回到 colorIcon 初始色。
	tt.MoveTo(ui.Point{X: 4, Y: 4})
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("密码眼睛 hover 移出应启动回程过渡并请求帧")
	}
	leaveSamples := []int{minSum()}
	for i := 0; i < 24 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		leaveSamples = append(leaveSamples, minSum())
	}
	if tt.FrameRequested() {
		t.Fatal("密码眼睛移出过渡超过预期帧仍未停稳")
	}
	if got := leaveSamples[len(leaveSamples)-1]; got != before {
		t.Errorf("密码眼睛移出终态 minSum=%d，want 初始 %d", got, before)
	}
	hasMiddle = false
	for _, v := range leaveSamples {
		if v != final && v != before {
			hasMiddle = true
			break
		}
	}
	if !hasMiddle {
		t.Errorf("密码眼睛移出应经过中间色：final=%d samples=%v", final, leaveSamples)
	}
}
