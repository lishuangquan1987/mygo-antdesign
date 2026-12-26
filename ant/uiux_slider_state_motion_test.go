package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

func newSliderMotionTester() (*ui.Tester, ui.Rect) {
	v := ui.NewSignal(50.0)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		c := ui.Current()
		ui.Column().Style(s.Padding(c.Theme().Space(6)), s.Width(s.Fill)).Children(func() {
			ant.Slider(v, ant.AriaLabel("音量")).Style(s.Width(360))
		})
	}, 480, 96)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r, _ := tt.Find("音量")
	return tt, r
}

// TestUIUXSliderHoverTrackColorCSSEase：antd 6.7.2 slider/style/index.js:49-57
// 的 rail/track `background-color 200ms` 未写 timing-function → CSS 默认 ease。
// 本地 hoverP 以 internal.MotionMid()（200ms EaseAntdInOut）驱动
// railBg/fill/ring 的 Mix 插值。测量 25% 滑轨 hover：假值 50、Width360、
// slider rect {24,24,360,20}；从 before / 96ms / 300ms 图里取变化最大像素。
func TestUIUXSliderHoverTrackColorCSSEase(t *testing.T) {
	tt, r := newSliderMotionTester()
	defer tt.Close()
	before := uiuxCopy(tt.Image())
	if tt.FrameRequested() {
		t.Fatal("静止 Slider 不应请求帧")
	}
	tt.MoveTo(ui.Point{X: r.X + r.W*0.25, Y: r.Y + r.H/2})
	if !tt.FrameRequested() {
		t.Fatal("Slider 滑轨 hover 应启动 200ms 过渡")
	}
	tt.Advance(96 * time.Millisecond)
	mid := uiuxCopy(tt.Image())
	if !tt.FrameRequested() {
		t.Fatal("Slider 滑轨 hover 96ms 时应仍在 200ms 过渡中")
	}
	tt.Advance(204 * time.Millisecond)
	final := uiuxCopy(tt.Image())
	if tt.FrameRequested() {
		t.Fatal("Slider 滑轨 hover 300ms 后仍请求帧")
	}
	best, bx, by := -1, 0, 0
	for y := int(r.Y); y < int(r.Y+r.H)+1; y++ {
		for x := int(r.X); x < int(r.X+r.W)+1; x++ {
			a := before.RGBAAt(x, y)
			f := final.RGBAAt(x, y)
			d := absInt(int(a.R)-int(f.R)) + absInt(int(a.G)-int(f.G)) + absInt(int(a.B)-int(f.B))
			if d > best {
				best, bx, by = d, x, y
			}
		}
	}
	if best <= 0 {
		t.Fatal("Slider 滑轨 hover 没有任何像素变化")
	}
	a := before.RGBAAt(bx, by)
	m := mid.RGBAAt(bx, by)
	f := final.RGBAAt(bx, by)
	got := inputMotionProgress(a.R, m.R, f.R)
	want := float64(internal.EaseCSS(0.64))
	t.Logf("Slider hover track (%d,%d) R: before=%d mid=%d final=%d progress=%.3f want CSS ease=%.3f",
		bx, by, a.R, m.R, f.R, got, want)
	if m.R == a.R || m.R == f.R {
		t.Fatalf("Slider hover 应经过中间色：before=%v mid=%v final=%v", a, m, f)
	}
	if inputMotionAbs(got-want) > 0.04 {
		t.Errorf("Slider 滑轨 hover 96ms 进度=%.3f，want CSS ease %.3f（旧 EaseAntdInOut 约 .825）", got, want)
	}
	tt.Advance(16 * time.Millisecond)
	if tt.FrameRequested() {
		t.Fatal("Slider hover 结束后不应再请求帧")
	}
}

// TestUIUXSliderHandleActiveHaloCSSEase：antd slider/style/index.js:85-133
// 的 handle `inset/width/height/box-shadow/outline 200ms` 也默认 CSS ease。
// 本地 activeP 同时驱动 handle 尺寸/描边/光环和 rail/track 的提亮。先让
// 25% 处滑轨 hover 停稳，再移到 50% 手柄中心，测 96ms 时手柄右侧 (+9,0)
// 的 halo 点（避开上方静态值气泡文字）的 R/G 进度。
func TestUIUXSliderHandleActiveHaloCSSEase(t *testing.T) {
	tt, r := newSliderMotionTester()
	defer tt.Close()
	tt.MoveTo(ui.Point{X: r.X + r.W*0.25, Y: r.Y + r.H/2})
	tt.Advance(300 * time.Millisecond)
	if tt.FrameRequested() {
		t.Fatal("滑轨 hover 300ms 后仍请求帧")
	}
	before := uiuxCopy(tt.Image())
	hc := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	tt.MoveTo(hc)
	if !tt.FrameRequested() {
		t.Fatal("移到 Slider 手柄应启动 handle-active 200ms 过渡")
	}
	tt.Advance(96 * time.Millisecond)
	mid := uiuxCopy(tt.Image())
	if !tt.FrameRequested() {
		t.Fatal("Slider 手柄活动 96ms 时应仍在 200ms 过渡中")
	}
	tt.Advance(204 * time.Millisecond)
	final := uiuxCopy(tt.Image())
	if tt.FrameRequested() {
		t.Fatal("Slider 手柄活动 300ms 后仍请求帧")
	}
	hx, hy := int(hc.X+9), int(hc.Y)
	a := before.RGBAAt(hx, hy)
	m := mid.RGBAAt(hx, hy)
	f := final.RGBAAt(hx, hy)
	got := inputMotionProgress(a.R, m.R, f.R)
	want := float64(internal.EaseCSS(0.64))
	t.Logf("Slider handle halo (%d,%d) R: before=%d mid=%d final=%d progress=%.3f want CSS ease=%.3f",
		hx, hy, a.R, m.R, f.R, got, want)
	if f.B <= f.R {
		t.Fatalf("手柄活动终态应出现主色 halo：before=%v final=%v", a, f)
	}
	if m.R == a.R || m.R == f.R {
		t.Fatalf("Slider 手柄活动应经过中间色：before=%v mid=%v final=%v", a, m, f)
	}
	if inputMotionAbs(got-want) > 0.04 {
		t.Errorf("Slider 手柄 active 96ms 进度=%.3f，want CSS ease %.3f（旧 EaseAntdInOut 约 .818）", got, want)
	}
	tt.Advance(16 * time.Millisecond)
	if tt.FrameRequested() {
		t.Fatal("Slider 手柄活动停稳后不应再请求帧")
	}
}

// TestUIUXSliderDotBorderCSSEase：antd slider/style/index.js:162-170 的
// `.ant-slider-dot` 为 `border-color 300ms`（默认 CSS ease）。本地 dotP
// 用 MotionSlow（300ms EaseAntdInOut）驱动未激活 dot 的边框 idle→Fill 插值。
// 96ms Advance 对 300ms 的归一化时点约为 128/300；旧 .348≈EaseAntdInOut
// (.4267)=.329，新应≈EaseCSS(.4267)=.719。
func TestUIUXSliderDotBorderCSSEase(t *testing.T) {
	v := ui.NewSignal(50.0)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		c := ui.Current()
		ui.Column().Style(s.Padding(c.Theme().Space(6)), s.Width(s.Fill)).Children(func() {
			ant.Slider(v, ant.AriaLabel("音量"), ant.SliderMarks(map[float64]string{0: "0", 50: "50", 100: "100"})).Style(s.Width(360))
		})
	}, 480, 130)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	r, ok := tt.Find("音量")
	if !ok {
		t.Fatal("找不到带 marks 的 Slider")
	}
	before := uiuxCopy(tt.Image())
	if tt.FrameRequested() {
		t.Fatal("静止带 marks 的 Slider 不应请求帧")
	}
	tt.MoveTo(ui.Point{X: r.X + r.W*0.25, Y: r.Y + r.H/2})
	if !tt.FrameRequested() {
		t.Fatal("Slider 根 hover 应启动 dot 300ms 过渡")
	}
	tt.Advance(96 * time.Millisecond)
	mid := uiuxCopy(tt.Image())
	if !tt.FrameRequested() {
		t.Fatal("带 marks Slider hover 96ms 时应仍在 dot 300ms 过渡中")
	}
	tt.Advance(204 * time.Millisecond)
	final := uiuxCopy(tt.Image())
	if tt.FrameRequested() {
		t.Fatal("带 marks Slider hover 300ms 后仍请求帧")
	}
	cx, cy := r.X+r.W-5, r.Y+r.H/2 // 100 mark 的 dot 中心：末位（非激活）
	best, bx, by := -1, 0, 0
	for y := int(cy) - 6; y < int(cy)+7; y++ {
		for x := int(cx) - 6; x < int(cx)+7; x++ {
			a := before.RGBAAt(x, y)
			f := final.RGBAAt(x, y)
			d := absInt(int(a.R)-int(f.R)) + absInt(int(a.G)-int(f.G)) + absInt(int(a.B)-int(f.B))
			if d > best {
				best, bx, by = d, x, y
			}
		}
	}
	if best <= 0 {
		t.Fatal("Slider hover 后未在 100 mark 的 dot 附近找到变化")
	}
	a := before.RGBAAt(bx, by)
	m := mid.RGBAAt(bx, by)
	f := final.RGBAAt(bx, by)
	got := inputMotionProgress(a.R, m.R, f.R)
	want := float64(internal.EaseCSS(128.0 / 300.0))
	t.Logf("Slider dot (%d,%d) R: before=%d mid=%d final=%d progress=%.3f want CSS ease=%.3f",
		bx, by, a.R, m.R, f.R, got, want)
	if m.R == a.R || m.R == f.R {
		t.Fatalf("Slider dot hover 应经过中间色：before=%v mid=%v final=%v", a, m, f)
	}
	if inputMotionAbs(got-want) > 0.04 {
		t.Errorf("Slider dot hover 96ms 进度=%.3f，want CSS ease %.3f（旧 EaseAntdInOut 约 .329）", got, want)
	}
	tt.Advance(16 * time.Millisecond)
	if tt.FrameRequested() {
		t.Fatal("Slider dot hover 停稳后不应再请求帧")
	}
}
