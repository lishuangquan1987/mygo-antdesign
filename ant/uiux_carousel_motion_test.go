package ant_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// TestUIUXCarouselSlide500msCSSEase：antd 6.7.2 Carousel 使用
// @ant-design/react-slick 2.0.0，default-props 未覆盖的默认值 speed=500、
// cssEase="ease"；getTrackAnimateCSS 为 track 写
// `transition: transform 500ms ease`。本库 slide 原用 250ms ui.EaseOut。
// Tester 计时：Click 自身结束有 Frame（+16ms），Advance(d) 末尾也有 Frame
// （+16ms）；因此 Click 后为 t=16ms，Advance(96) 后 t=128ms，依此类推。
func TestUIUXCarouselSlide500msCSSEase(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Carousel([]func(){
			func() { ant.Title("第一页", ant.H3) },
			func() { ant.Title("第二页", ant.H3) },
		}, ant.CarouselHeight(20))
	}, 600, 300)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	first, ok := tt.Find("第一页")
	if !ok {
		t.Fatal("初始未找到第一页")
	}
	endX := first.X
	if tt.FrameRequested() {
		t.Fatal("静止 Carousel 不应请求帧")
	}
	if err := tt.Click("第 2 页"); err != nil {
		t.Fatalf("点击第 2 页失败：%v", err)
	}
	if !tt.FrameRequested() {
		t.Fatal("Carousel 切页应启动 500ms 滑入过渡")
	}
	const slideW = 600.0
	progress := func(x float32) float64 { return (float64(endX) + slideW - float64(x)) / slideW }
	early, ok := tt.Find("第二页")
	if !ok {
		t.Fatal("切页后未找到第二页")
	}
	got16 := progress(early.X)
	want16 := float64(internal.EaseCSS(16.0 / 500.0))
	if inputMotionAbs(got16-want16) > 0.02 {
		t.Errorf("Carousel slide 16ms progress=%.3f，want EaseCSS(.032)=%.3f", got16, want16)
	}
	tt.Advance(96 * time.Millisecond) // 累计 t=128ms
	mid, ok := tt.Find("第二页")
	if !ok {
		t.Fatal("96ms 时未找到第二页")
	}
	got128 := progress(mid.X)
	want128 := float64(internal.EaseCSS(128.0 / 500.0))
	t.Logf("Carousel slide X: end=%.2f t16=%.2f t128=%.2f; progress t128=%.3f want EaseCSS(.256)=%.3f",
		endX, early.X, mid.X, got128, want128)
	if inputMotionAbs(got128-want128) > 0.02 {
		t.Errorf("Carousel slide 128ms progress=%.3f，want EaseCSS(.256)=%.3f（旧 250ms EaseOut 约 .884）", got128, want128)
	}
	if !tt.FrameRequested() {
		t.Fatal("Carousel slide 128ms 时仍应请求帧")
	}
	tt.Advance(48 * time.Millisecond) // 累计 t=192ms
	mid2, ok := tt.Find("第二页")
	if !ok {
		t.Fatal("192ms 时未找到第二页")
	}
	got192 := progress(mid2.X)
	want192 := float64(internal.EaseCSS(192.0 / 500.0))
	t.Logf("Carousel slide X t192=%.2f progress=%.3f want EaseCSS(.384)=%.3f", mid2.X, got192, want192)
	if inputMotionAbs(got192-want192) > 0.02 {
		t.Errorf("Carousel slide 192ms progress=%.3f，want EaseCSS(.384)=%.3f", got192, want192)
	}
	// 之后每 Advance(48ms) 实际推进 48+16=64ms；旧 250ms 曲线会在 ~320ms
	// 停帧，新 500ms 曲线应持续到 ~512ms。
	elapsed := 192
	for tt.FrameRequested() && elapsed < 700 {
		tt.Advance(48 * time.Millisecond)
		elapsed += 64
	}
	if tt.FrameRequested() {
		t.Fatal("Carousel slide 累计超过 700ms 仍未停帧")
	}
	if elapsed < 448 || elapsed > 600 {
		t.Errorf("Carousel 500ms slide 停帧时累计 t=%dms，want 448..600（旧 250ms 曲线约 320ms 即停）", elapsed)
	}
	last, ok := tt.Find("第二页")
	if !ok {
		t.Fatal("停稳后未找到第二页")
	}
	if inputMotionAbs(float64(last.X-endX)) > 1 {
		t.Errorf("Carousel slide 终态 X=%.2f，want %.2f", last.X, endX)
	}
	tt.Advance(16 * time.Millisecond)
	if tt.FrameRequested() {
		t.Fatal("Carousel slide 停稳后不应再请求帧")
	}
}

// TestUIUXCarouselDotProgressCSSEaseOut：antd 6.7.2 carousel/style/index.js:160-166,
// 243-254 的 autoplay dotDuration 进度（伪元素 width 0→24）用
// `animationTimingFunction: 'ease-out'`（CSS ease-out 关键字）。本库
// 以 dotProgress 宽度 16→24 做等价进度，原 Ease 用 MyGo 三次方 ui.EaseOut。
// 观察到的宽度是 dotProgress 再叠加 dot 自身 300ms Size EaseCSS 过渡后的结果。
func TestUIUXCarouselDotProgressCSSEaseOut(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Carousel([]func(){
			func() { ant.Title("甲", ant.H3) },
			func() { ant.Title("乙", ant.H3) },
		}, ant.CarouselAutoplay(2*time.Second))
	}, 600, 300)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	dotW := func(label string) float32 {
		for _, n := range tt.Access().Nodes {
			if n.Label == label {
				return float32(n.Bounds.W)
			}
		}
		t.Fatalf("未找到指示点 %q", label)
		return 0
	}
	w0 := dotW("第 1 页")
	tt.Advance(96 * time.Millisecond) // 自开始约 t=128ms
	w128 := dotW("第 1 页")
	tt.Advance(404 * time.Millisecond) // 累计约 t=548ms
	w548 := dotW("第 1 页")
	t.Logf("Carousel dot progress widths: t0=%.3f t128=%.3f t548=%.3f (old cubic easeOut was ~16.406 / 18.521)",
		w0, w128, w548)
	if !(w128 > 16.02 && w128 < 16.32) {
		t.Errorf("Carousel autoplay dot 128ms width=%.3f，CSS ease-out 应约 16.23（旧 cubic .406）", w128)
	}
	if !(w548 > w128+0.8 && w548 < 18.0) {
		t.Errorf("Carousel autoplay dot 548ms width=%.3f，CSS ease-out 应约 17.60（旧 cubic 18.52）", w548)
	}
	if !tt.FrameRequested() {
		t.Fatal("Carousel autoplay 点进度尚未走完，应仍请求帧")
	}
}
