package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// TestUIUXTourCloseColorAndGeometry：antd 6.7.2 tour/style/index.js:65-87
// 的 `.ant-tour-close` 与普通 Button 的 text 变体不同：尺寸 closeBtnSize =
// fontSize × lineHeight（14×1.5715≈22，非 Small 按钮的 24）；初始
// colorIcon、hover colorIconHover + colorBgTextHover（#f0f0f0）、active
// colorBgTextActive（#d9d9d9）；color/background-color 为 200ms，未写
// timing-function → CSS 默认 ease。此前本库直接复用 ButtonText()/Size(Small)：
// 24×24、初始正文深色、hover 背景仅 FillTertiary #f5f5f5、200ms easeInOut。
func TestUIUXTourCloseColorAndGeometry(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.Button("背景按钮", ant.OnClick(func() {}))
			ant.Tour(open, []ant.TourStep{{Title: "欢迎", Description: "第一步"}})
		})
	}, 800, 500)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	open.Set(true)
	tt.Frame()
	for i := 0; i < 80 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
	if tt.FrameRequested() {
		t.Fatal("Tour 入场超过预期帧仍未停稳")
	}
	btn, ok := tt.AccessByRole(ui.RoleButton, ant.DefaultLocale().Close)
	if !ok {
		t.Fatal("找不到 Tour 关闭按钮")
	}
	b := btn.Bounds
	if b.W < 21.9 || b.W > 22.11 || b.H < 21.9 || b.H > 22.11 {
		t.Fatalf("Tour 关闭按钮 bounds=%+v，want antd closeBtnSize 14×1.5715≈22×22", b)
	}
	center := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	bgPoint := ui.Point{X: b.X + 3, Y: b.Y + b.H/2}
	bg := func() uint32 { return uiuxPx(tt.Image(), bgPoint.X, bgPoint.Y) }
	minSum := func() int { return uploadMinRGBSum(tt.Image(), b) }
	redAt := func() uint8 { return tt.Image().RGBAAt(int(bgPoint.X), int(bgPoint.Y)).R }
	beforeBg, beforeMin, beforeR := bg(), minSum(), redAt()
	if beforeBg != 0xffffff {
		t.Fatalf("Tour 关闭按钮初始背景=%06x，want ffffff", beforeBg)
	}
	if beforeMin < 395 || beforeMin > 445 {
		t.Fatalf("Tour 关闭按钮初始最深色 minSum=%d，want colorIcon/TextTertiary（旧 ButtonText 正文色约 123）", beforeMin)
	}
	if tt.FrameRequested() {
		t.Fatal("静止 Tour 关闭按钮不应请求帧")
	}
	tt.MoveTo(center)
	if !tt.FrameRequested() {
		t.Fatal("Tour 关闭按钮 hover 应启动 200ms 颜色过渡")
	}
	tt.Advance(96 * time.Millisecond)
	midBg, midMin, midR := bg(), minSum(), redAt()
	if !tt.FrameRequested() {
		t.Fatal("Tour 关闭按钮 hover 96ms 时应仍在 200ms 过渡中")
	}
	tt.Advance(204 * time.Millisecond)
	finalBg, finalMin, finalR := bg(), minSum(), redAt()
	if tt.FrameRequested() {
		t.Fatal("Tour 关闭按钮 hover 300ms 后仍请求帧")
	}
	if finalBg != 0xf0f0f0 {
		t.Errorf("Tour 关闭按钮 hover 背景=%06x，want colorBgTextHover f0f0f0（旧 FillTertiary f5f5f5）", finalBg)
	}
	if finalMin >= beforeMin || finalMin > 160 {
		t.Errorf("Tour 关闭按钮 hover 最深色 minSum=%d（初始 %d），want colorIconHover 附近约 117", finalMin, beforeMin)
	}
	if midBg == beforeBg || midBg == 0xf0f0f0 || midMin == beforeMin || midMin == finalMin {
		t.Fatalf("Tour 关闭按钮 hover 应走中间色：bg %06x→%06x→%06x minSum %d→%d→%d",
			beforeBg, midBg, finalBg, beforeMin, midMin, finalMin)
	}
	got := inputMotionProgress(beforeR, midR, finalR)
	want := float64(internal.EaseCSS(0.64))
	t.Logf("Tour close 96ms R: before=%d mid=%d final=%d progress=%.3f want CSS ease=%.3f",
		beforeR, midR, finalR, got, want)
	if inputMotionAbs(got-want) > 0.04 {
		t.Errorf("Tour 关闭按钮 96ms 进度=%.3f，want CSS ease %.3f（旧 EaseAntdInOut 约 .80）", got, want)
	}
	// antd &:active 只改背景 colorBgTextActive（色不变）；按下与取消按下
	// 都走同一条 200ms CSS ease，取消后指针仍在按钮上 → 回 hover 色。
	tt.Press(center, 0)
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Tour 关闭按钮按下应启动 colorBgTextActive 背景过渡")
	}
	pressBg := []uint32{bg()}
	for i := 0; i < 24 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		pressBg = append(pressBg, bg())
	}
	if tt.FrameRequested() {
		t.Fatal("Tour 关闭按钮按下过渡超过预期帧仍未停稳")
	}
	if got := pressBg[len(pressBg)-1]; got != 0xd9d9d9 {
		t.Errorf("Tour 关闭按钮按下背景=%06x，want colorBgTextActive / Fill d9d9d9", got)
	}
	if !containsOtherThan(pressBg, 0xf0f0f0, 0xd9d9d9) {
		t.Fatalf("Tour 关闭按钮按下应经过中间背景色：%06x", pressBg)
	}
	tt.CancelPress()
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Tour 关闭按钮取消按下应启动回 hover 背景色的过渡")
	}
	releaseBg := []uint32{bg()}
	for i := 0; i < 24 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		releaseBg = append(releaseBg, bg())
	}
	if tt.FrameRequested() {
		t.Fatal("Tour 关闭按钮取消按下过渡超过预期帧仍未停稳")
	}
	if got := releaseBg[len(releaseBg)-1]; got != 0xf0f0f0 {
		t.Errorf("Tour 关闭按钮取消按下后背景=%06x，want 回 hover f0f0f0", got)
	}
	if !containsOtherThan(releaseBg, 0xd9d9d9, 0xf0f0f0) {
		t.Fatalf("Tour 关闭按钮取消按下应经过中间背景色：%06x", releaseBg)
	}
	tt.Advance(16 * time.Millisecond)
	if tt.FrameRequested() {
		t.Fatal("Tour 关闭按钮 hover 停稳后不应再请求帧")
	}
}

// TestUIUXTourCloseAbsolutePositionAndHeaderWidth：antd 6.7.2
// tour/style/index.js:65-79 的 `.ant-tour-close` 是 panel 直接子级且
// position:absolute（top/insetInlineEnd=padding），不占 header 高度；
// header:96-102 的 width:calc(100%-closeBtnSize)，标题可用宽因此是
// panel 内宽减去 closeBtnSize。此前本库把按钮放在 header Row 的流式布局里：
// 标题宽 448（subtract close22 + gap8）而不是 antd 的 456，按钮也参与
// header/卡片的高度计算。本测试锁住 absolute 几何与 header 宽度。
func TestUIUXTourCloseAbsolutePositionAndHeaderWidth(t *testing.T) {
	cases := []struct {
		name  string
		title string
	}{
		{"short", "欢迎"},
		{"long", "这是一段很长很长需要折行的引导标题文本示例用于观察关闭按钮位置"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Padding(24)).Children(func() {
					ant.Button("背景按钮", ant.OnClick(func() {}))
					ant.Tour(open, []ant.TourStep{{Title: tc.title, Description: "第一步"}})
				})
			}, 800, 500)
			defer tt.Close()
			tt.SetLocale("zh-Hans")
			tt.Frame()
			tt.Frame()
			open.Set(true)
			tt.Frame()
			for i := 0; i < 80 && tt.FrameRequested(); i++ {
				tt.Advance(16 * time.Millisecond)
				tt.Frame()
			}
			if tt.FrameRequested() {
				t.Fatal("Tour 入场超过预期帧仍未停稳")
			}
			var pane ui.Rect
			foundPane := false
			for _, a := range tt.AccessAll() {
				if a.Role == ui.RoleDialog {
					pane = ui.Rect{X: float32(a.Bounds.X), Y: float32(a.Bounds.Y), W: float32(a.Bounds.W), H: float32(a.Bounds.H)}
					foundPane = true
					break
				}
			}
			if !foundPane {
				t.Fatal("找不到 Tour RoleDialog panel")
			}
			btn, ok := tt.AccessByRole(ui.RoleButton, ant.DefaultLocale().Close)
			if !ok {
				t.Fatal("找不到 Tour 关闭按钮")
			}
			top := float64(btn.Bounds.Y) - float64(pane.Y)
			right := float64(pane.X+pane.W) - float64(btn.Bounds.X+btn.Bounds.W)
			if inputMotionAbs(top-21) > 0.1 || inputMotionAbs(right-21) > 0.1 {
				t.Errorf("Tour 关闭按钮距 panel 上/右=%.3f/%.3f，want border1+padding20=21/21（absolute top/right=padding）", top, right)
			}
			title, ok := tt.Find(tc.title)
			if !ok {
				t.Fatalf("找不到 Tour 标题 %q", tc.title)
			}
			wantTitleW := float64(pane.W) - 42 - float64(btn.Bounds.W)
			if inputMotionAbs(float64(title.W)-wantTitleW) > 0.25 {
				t.Errorf("Tour 标题宽=%.3f，want panel内宽−closeBtnSize=%.3f（旧含 Gap8 的 flow 约 448）", title.W, wantTitleW)
			}
			if title.W < 455 || title.W > 457 {
				t.Errorf("Tour 标题宽=%.3f，want 456（header calc(100%%−closeBtnSize)）", title.W)
			}
			// 长标题换行时按钮仍贴 top=padding（不是垂直居中）：antd absolute
			// 不随 header 高度移动。短标题时 title 顶与按钮差在 1px 内。
			if tc.name == "long" {
				if title.H < 40 {
					t.Fatalf("长标题探针未换行（高=%.3f）", title.H)
				}
				if inputMotionAbs(float64(title.Y)-float64(btn.Bounds.Y)) > 0.2 {
					t.Errorf("长标题换行后关闭按钮 Y=%.3f 不等于标题顶 %.3f（应 absolute 固定 top=padding）", btn.Bounds.Y, title.Y)
				}
			}
		})
	}
}
