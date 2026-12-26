package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXTextAreaHoverFocusMotion：antd 6.7.2 input/style/textarea.js:16 的
// raw textarea 声明 transition: all motionDurationSlow = 300ms（未写
// timing-function → CSS 默认 ease），覆盖 outlined 的边框与 :focus-within
// 阴影。此前 TextArea 外框没有 ui.Animate，hover/focus 都是下一帧硬切；
// TextAreaBuffer 还残留 s.Hover(BorderColor)，悬停中聚焦时边框永久停在
// hover 色 64,150,255（与 Round110 修复的 inputFocusRing 同源问题）。
func TestUIUXTextAreaHoverFocusMotion(t *testing.T) {
	for _, name := range []string{"TextArea", "TextAreaBuffer"} {
		t.Run(name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Padding(24), s.Width(420)).Children(func() {
					if name == "TextArea" {
						ant.TextArea(ui.NewSignal("hello\nworld"), ant.AriaLabel("简介")).Style(s.Width(360))
					} else {
						ant.TextAreaBuffer(ui.NewTextBuffer("hello\nworld"), ant.AriaLabel("简介")).Style(s.Width(360))
					}
				})
			}, 420, 220)
			defer tt.Close()
			tt.SetLocale("zh-Hans")
			tt.Frame()
			tt.Frame()
			if _, ok := tt.Find("简介"); !ok {
				t.Fatal("tt.Find 找不到 TextArea 输入区")
			}
			const topY, midX = 24, 204
			px := func(x, y int) (uint8, uint8, uint8) {
				p := tt.Image().RGBAAt(x, y)
				return p.R, p.G, p.B
			}
			border := func() (uint8, uint8, uint8) { return px(midX, topY) }
			halo := func() (uint8, uint8, uint8) { return px(midX, topY-2) }
			settle := func() {
				for i := 0; i < 40 && tt.FrameRequested(); i++ {
					tt.Advance(16 * time.Millisecond)
					tt.Frame()
				}
			}
			r0, g0, b0 := border()
			sr0, sg0, sb0 := halo()
			if r0 != 217 || g0 != 217 || b0 != 217 {
				t.Fatalf("初始边框=%d,%d,%d，want 217,217,217", r0, g0, b0)
			}
			if sr0 != 255 || sg0 != 255 || sb0 != 255 {
				t.Fatalf("初始光环带=%d,%d,%d，want 白", sr0, sg0, sb0)
			}

			tt.MoveTo(ui.Point{X: 300, Y: 60})
			if !tt.Animating() {
				t.Fatal("悬停未启动 TextArea 的 300ms 边框色过渡")
			}
			tt.Advance(96 * time.Millisecond)
			mr, mg, mb := border()
			if mr == 217 || (mr == 64 && mg == 150 && mb == 255) {
				t.Fatalf("hover 96ms 边框=%d,%d,%d，应为中间态", mr, mg, mb)
			}
			if mr >= 217 || mr <= 64 {
				t.Errorf("hover 96ms 边框 R=%d，未处于 217→64 中间", mr)
			}
			settle()
			hr, hg, hb := border()
			if hr != 64 || hg != 150 || hb != 255 {
				t.Fatalf("hover 终态边框=%d,%d,%d，want 64,150,255", hr, hg, hb)
			}
			if sr, sg, sb := halo(); sr != 255 || sg != 255 || sb != 255 {
				t.Errorf("hover 不应出现光环：%d,%d,%d", sr, sg, sb)
			}

			// 指针仍在控件上时聚焦：border 必须由 hover 蓝过渡到 primary，
			// TextAreaBuffer 旧的 state Hover 会让它永久停在 64,150,255。
			if err := tt.Focus("简介"); err != nil {
				t.Fatalf("Focus 简介: %v", err)
			}
			tt.Frame()
			if !tt.Animating() || !tt.FrameRequested() {
				t.Fatal("聚焦未启动 TextArea 的 300ms 边框/阴影过渡")
			}
			tt.Advance(96 * time.Millisecond)
			fr, fg, fb := border()
			if fr <= 22 || fr >= 64 {
				t.Fatalf("聚焦 96ms 边框=%d,%d,%d，应为 hover→primary 的中间态", fr, fg, fb)
			}
			sr1, sg1, sb1 := halo()
			if sr1 == 255 && sg1 == 255 && sb1 == 255 {
				t.Error("聚焦 96ms 光环仍为白，未开始过渡")
			}
			if sr1 == 231 && sg1 == 241 && sb1 == 255 {
				t.Error("聚焦 96ms 光环已到终态，应为中间色")
			}
			settle()
			frr, fgg, fbb := border()
			if frr != 22 || fgg != 119 || fbb != 255 {
				t.Errorf("聚焦终态边框=%d,%d,%d，want 22,119,255（focus 应覆盖 hover）", frr, fgg, fbb)
			}
			ssr, ssg, ssb := halo()
			if ssr != 231 || ssg != 241 || ssb != 255 {
				t.Errorf("聚焦终态 2px 10%% 光环=%d,%d,%d，want 231,241,255", ssr, ssg, ssb)
			}

			// 指针移出但焦点保持，终态不回落；再点空白失焦，边色/光环回落。
			tt.MoveTo(ui.Point{X: 2, Y: 200})
			tt.Frame()
			settle()
			if r, g, b := border(); r != 22 || g != 119 || b != 255 {
				t.Errorf("指针移出后焦点仍在，边框=%d,%d,%d，want 22,119,255", r, g, b)
			}
			if r, g, b := halo(); r != 231 || g != 241 || b != 255 {
				t.Errorf("指针移出后焦点光环=%d,%d,%d，want 231,241,255", r, g, b)
			}
			tt.ClickAt(ui.Point{X: 2, Y: 200})
			if !tt.Animating() {
				t.Fatal("失焦未启动 300ms 边框/光环回落过渡")
			}
			tt.Advance(96 * time.Millisecond)
			rr, rg, rb := border()
			if rr <= 22 || rr >= 217 {
				t.Fatalf("失焦 96ms 边框=%d,%d,%d，应为 primary→217 的中间态", rr, rg, rb)
			}
			settle()
			if r, g, b := border(); r != 217 || g != 217 || b != 217 {
				t.Errorf("失焦终态边框=%d,%d,%d，want 217,217,217", r, g, b)
			}
			if r, g, b := halo(); r != 255 || g != 255 || b != 255 {
				t.Errorf("失焦终态光环=%d,%d,%d，want 白", r, g, b)
			}
		})
	}
}
