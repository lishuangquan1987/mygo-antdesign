package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// TestUIUXRadioRingHoverCSSEase：antd 6.7.2 radio/style/index.js:143-158
// 把 `.ant-radio` 外环本体声明为 `transition: all 200ms`（未写
// timing-function → CSS 默认 ease）：未选 hover 的 borderColor 变 colorPrimary。
// 本库此前给外环挂 internal.MotionMid()（200ms antd EaseAntdInOut），96ms
// 采样 progress≈.82 而非 CSS ease .910。内点 300ms EaseInOutCirc 不受影响。
func TestUIUXRadioRingHoverCSSEase(t *testing.T) {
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
	info, ok := tt.AccessByRole(ui.RoleRadio, "甲")
	if !ok {
		t.Fatal("找不到未选中的 Radio「甲」")
	}
	before := uiuxCopy(tt.Image())
	if tt.FrameRequested() {
		t.Fatal("静止 Radio 不应请求帧")
	}
	if err := tt.Hover("甲"); err != nil {
		t.Fatalf("悬停 Radio 失败：%v", err)
	}
	if !tt.FrameRequested() {
		t.Fatal("Radio 外环 hover 应启动 200ms Colors 过渡")
	}
	tt.Advance(96 * time.Millisecond)
	mid := uiuxCopy(tt.Image())
	if !tt.FrameRequested() {
		t.Fatal("Radio 外环 hover 96ms 时应仍在 200ms 过渡中")
	}
	tt.Advance(204 * time.Millisecond)
	final := uiuxCopy(tt.Image())
	if tt.FrameRequested() {
		t.Fatal("Radio 外环 hover 300ms 后仍请求帧")
	}
	x0, y0 := int(info.Bounds.X), int(info.Bounds.Y)
	x1, y1 := x0+int(info.Bounds.W)+1, y0+int(info.Bounds.H)+1
	best, sx, sy := -1, 0, 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			b := before.RGBAAt(x, y)
			f := final.RGBAAt(x, y)
			d := absInt(int(b.R)-int(f.R)) + absInt(int(b.G)-int(f.G)) + absInt(int(b.B)-int(f.B))
			if d > best {
				best, sx, sy = d, x, y
			}
		}
	}
	if best <= 0 {
		t.Fatalf("Radio「甲」bounds=%+v 内未见到 hover 颜色变化", info.Bounds)
	}
	b := before.RGBAAt(sx, sy)
	m := mid.RGBAAt(sx, sy)
	f := final.RGBAAt(sx, sy)
	got := inputMotionProgress(b.R, m.R, f.R)
	want := float64(internal.EaseCSS(0.64))
	t.Logf("Radio ring 96ms R at (%d,%d): before=%d mid=%d final=%d progress=%.3f want CSS ease=%.3f",
		sx, sy, b.R, m.R, f.R, got, want)
	if f.B <= f.R || f.R == b.R {
		t.Fatalf("Radio hover 终态应为主色色相：before=%v final=%v", b, f)
	}
	if m.R == b.R || m.R == f.R {
		t.Fatalf("Radio 外环 hover 应走中间色：before=%v mid=%v final=%v", b, m, f)
	}
	if inputMotionAbs(got-want) > 0.04 {
		t.Errorf("Radio 外环 96ms 进度=%.3f，want CSS ease %.3f（旧 EaseAntdInOut 约 .821）", got, want)
	}
	tt.Advance(16 * time.Millisecond)
	if tt.FrameRequested() {
		t.Fatal("Radio 外环 hover 停稳后不应再请求帧")
	}
}
