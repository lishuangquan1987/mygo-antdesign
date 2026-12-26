package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// TestUIUXAnchorInkCSSEaseInOut：antd 6.7.2 anchor/style/index.js:59-64
// 的 `.ant-anchor-ink` 声明 `transition: top ${motionDurationSlow} ease-in-out`
// （300ms，CSS ease-in-out 关键字 = cubic-bezier(.42,0,.58,1)）。本库
// feedback_more.go::Anchor 的 inkY 原用 MyGo 的三次方 ui.EaseInOut，
// 96ms 在 t=128/300=.4267 给 .311，而 CSS ease-in-out 应 .375。
func TestUIUXAnchorInkCSSEaseInOut(t *testing.T) {
	active := ui.NewSignal("a1")
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(16)).Children(func() {
			ant.Anchor(active, []ant.AnchorItem{{ID: "a1", Label: "概览"}, {ID: "a2", Label: "明细"}, {ID: "a3", Label: "设置"}})
		})
	}, 500, 240)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	inkTop := func() int {
		img := tt.Image()
		top := -1
		for y := 0; y < 240; y++ {
			for x := 15; x <= 19; x++ {
				p := img.RGBAAt(x, y)
				// 强调色蓝（#1677ff）：B 明显高于 R；灰色轨道 R≈G≈B。
				if int(p.B) > int(p.R)+40 && top < 0 {
					top = y
				}
			}
		}
		return top
	}
	oldTop := inkTop()
	if oldTop < 0 {
		t.Fatal("初始未找到蓝色墨条")
	}
	if tt.FrameRequested() {
		t.Fatal("静止 Anchor 不应请求帧")
	}
	if err := tt.Click("设置"); err != nil {
		t.Fatalf("点击 Anchor 设置失败：%v", err)
	}
	if !tt.FrameRequested() {
		t.Fatal("Anchor 切换 active 应启动 300ms 墨条 top 过渡")
	}
	tt.Advance(96 * time.Millisecond)
	mid := inkTop()
	if !tt.FrameRequested() {
		t.Fatal("Anchor 墨条 96ms 时应仍在 300ms 过渡中")
	}
	tt.Advance(204 * time.Millisecond)
	final := inkTop()
	if tt.FrameRequested() {
		t.Fatal("Anchor 墨条 300ms 后应停帧")
	}
	if final <= oldTop+40 {
		t.Fatalf("点击末项后墨条未到达新位置：old=%d final=%d", oldTop, final)
	}
	if mid <= oldTop || mid >= final {
		t.Fatalf("Anchor 墨条 96ms 应在旧/新位置之间：old=%d mid=%d final=%d", oldTop, mid, final)
	}
	got := inputMotionProgress(uint8(oldTop), uint8(mid), uint8(final))
	want := float64(internal.EaseInOutCSS(128.0 / 300.0))
	t.Logf("Anchor ink top old=%d mid=%d final=%d progress=%.3f want CSS ease-in-out=%.3f (old cubic ~.311)",
		oldTop, mid, final, got, want)
	if inputMotionAbs(got-want) > 0.04 {
		t.Errorf("Anchor 墨条 top 96ms 进度=%.3f，want CSS ease-in-out %.3f（旧 ui.EaseInOut .311）", got, want)
	}
	tt.Advance(16 * time.Millisecond)
	if tt.FrameRequested() {
		t.Fatal("Anchor 墨条停稳后不应再请求帧")
	}
}
