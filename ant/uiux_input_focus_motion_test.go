package ant_test

import (
	"testing"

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

// TestUIUXNumberInputStepMotionLinear：antd InputNumber 的 action 用
// `transition: all .2s linear`。此前步进按钮的 hover/边界禁用颜色是硬切；
// 现在加 Colors 过渡，hover 96ms 的背景应从 255→250→245（20 级色差）线性
// 走到 .48（CSS ease 会到 ~.78，硬切会到 1，都不在 ±.06 内）。
func TestUIUXNumberInputStepMotionLinear(t *testing.T) {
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
	inc := ux3AllNamed(tt, ant.DefaultLocale().NumberIncrease)[0]
	b := inc.Bounds
	px, py := int(b.X)+4, int(b.Y+b.H/2) // 按钮左侧空背景，避开箭头
	base := uiuxCopy(tt.Image()).RGBAAt(px, py)
	tt.MoveTo(ux3Center(b)) // MoveTo 自带一帧
	if !tt.Animating() {
		t.Fatal("步进按钮 hover 未开始颜色过渡")
	}
	for i := 0; i < 5; i++ {
		tt.Frame()
	}
	mid := tt.Image().RGBAAt(px, py)
	for i := 0; i < 6; i++ {
		tt.Frame()
	}
	if !tt.Animating() {
		t.Error("步进按钮 hover 192ms 时应仍在 200ms 过渡中")
	}
	tt.Frame()
	if tt.Animating() {
		t.Error("步进按钮 hover 208ms 后仍在动画")
	}
	fin := tt.Image().RGBAAt(px, py)
	if base == fin {
		t.Fatalf("步进按钮 hover 未改变背景色: %v", base)
	}
	got := inputMotionProgress(base.R, mid.R, fin.R)
	want := 0.48 // 96ms / 200ms，linear 的进度
	t.Logf("step hover 96ms bg: base=%v mid=%v final=%v progress=%.3f want linear %.3f", base, mid, fin, got, want)
	if inputMotionAbs(got-want) > 0.06 {
		t.Errorf("步进按钮 hover 96ms 进度=%.3f，want linear %.3f", got, want)
	}
	if v.Peek() != 12 {
		t.Errorf("仅 hover 不应改值: %v", v.Peek())
	}
	tt.Close()
}
