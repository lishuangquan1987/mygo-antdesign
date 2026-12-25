package ant_test

import (
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXMotionRatingColor: antd Rate 的星芯颜色是 200ms EaseCSS 过渡
// （rate/style/index.js: `transition: all motionDurationMid`），不是硬切。
// 从 2 星点第 3 星：第 3 星星芯由 colorFillContent 渐变为 yellow-6。
func TestUIUXMotionRatingColor(t *testing.T) {
	score := ui.NewSignal(2)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.Rating(score, ant.AriaLabel("评分"))
		})
	}, 320, 100)
	tt.Frame()
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleRadio, "评分 3")
	if !ok {
		t.Fatal("未找到第 3 颗星")
	}
	cx, cy := int(info.Bounds.X+info.Bounds.W/2), int(info.Bounds.Y+info.Bounds.H/2)
	pixel := func(img image.Image) (uint8, uint8, uint8) {
		r, g, b, _ := img.At(cx, cy).RGBA()
		return uint8(r >> 8), uint8(g >> 8), uint8(b >> 8)
	}
	// 不先悬停：初始未选中星芯是 colorFillContent；点击会同时触发 hover
	// 预览与 value=3，颜色应从初始灰渐变为 yellow-6。
	initial := uiuxCopy(tt.Image())
	ir, ig, ib := pixel(initial)

	tt.ClickAt(ui.Point{X: float32(cx), Y: float32(cy)})
	if score.Peek() != 3 {
		t.Fatalf("点击后 score=%d，want 3", score.Peek())
	}
	tt.Advance(80 * time.Millisecond)
	mid := uiuxCopy(tt.Image())
	mr, mg, mb := pixel(mid)
	tt.Advance(250 * time.Millisecond)
	final := uiuxCopy(tt.Image())
	fr, fg, fb := pixel(final)
	t.Logf("rating star3 center initial=(%d,%d,%d) mid=(%d,%d,%d) final=(%d,%d,%d)", ir, ig, ib, mr, mg, mb, fr, fg, fb)
	if ir == fr && ig == fg && ib == fb {
		t.Fatal("点击第 3 星后星芯颜色没有变化（未选中→选中）")
	}
	if mr == fr && mg == fg && mb == fb {
		t.Error("80ms 时星芯已是终态 yellow-6（颜色硬切，无 200ms 过渡）")
	}
	if mr == ir && mg == ig && mb == ib {
		t.Error("80ms 时星芯仍为旧色 fillContent（过渡未开始）")
	}
	if tt.FrameRequested() {
		t.Error("评分颜色 330ms 后仍请求动画帧（应 200ms 完成）")
	}
	tt.Close()
}

func motionRGB(img image.Image, x, y int) (uint8, uint8, uint8) {
	r, g, b, _ := img.At(x, y).RGBA()
	return uint8(r >> 8), uint8(g >> 8), uint8(b >> 8)
}

// TestUIUXMotionTabsCardUnderline：antd 卡片页签的底部线（active 时
// border-bottom-color 过渡到容器色）走 motionDurationSlow easeInOut 300ms。
// 取 tab 底边像素：旧选中项的遮线渐隐、新选中项渐显，80ms 必须在途中。
func TestUIUXMotionTabsCardUnderline(t *testing.T) {
	tab := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.Tabs(tab, []ant.TabItem{ant.Tab("概览"), ant.Tab("明细"), ant.Tab("设置")}, ant.TabsCard())
		})
	}, 360, 160)
	tt.Frame()
	tt.Frame()
	b, ok := tt.AccessByRole(ui.RoleTab, "明细")
	if !ok {
		t.Fatal("未找到页签 明细")
	}
	x := int(b.Bounds.X + b.Bounds.W/2)
	y := int(b.Bounds.Y + b.Bounds.H)
	initial := uiuxCopy(tt.Image())
	ir, ig, ib := motionRGB(initial, x, y)

	if err := tt.Click("明细"); err != nil {
		t.Fatalf("点击明细失败：%v", err)
	}
	tt.Advance(80 * time.Millisecond)
	mid := uiuxCopy(tt.Image())
	mr, mg, mb := motionRGB(mid, x, y)
	tt.Advance(300 * time.Millisecond)
	final := uiuxCopy(tt.Image())
	fr, fg, fb := motionRGB(final, x, y)
	t.Logf("card underline pixel (%d,%d) init=(%d,%d,%d) mid=(%d,%d,%d) final=(%d,%d,%d)", x, y, ir, ig, ib, mr, mg, mb, fr, fg, fb)
	if ir == fr && ig == fg && ib == fb {
		t.Fatal("切换卡片页签后底边像素没有变化")
	}
	if mr == fr && mg == fg && mb == fb {
		t.Error("80ms 时卡片页签底线已到终态（无 300ms 过渡）")
	}
	if mr == ir && mg == ig && mb == ib {
		t.Error("80ms 时卡片页签底线未开始过渡")
	}
	tt.Close()
}

// TestUIUXMotionTabsWrapUnderline：换行模式下逐页签下划线同样应有 300ms
// 过渡，避免旧字下划线直接消失、新字下划线硬切。
func TestUIUXMotionTabsWrapUnderline(t *testing.T) {
	tab := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.Tabs(tab, []ant.TabItem{ant.Tab("概览一"), ant.Tab("详细信息二"), ant.Tab("设置三"), ant.Tab("归档四")}, ant.TabsWrap())
		})
	}, 250, 220)
	tt.Frame()
	tt.Frame()
	a, ok := tt.AccessByRole(ui.RoleTab, "概览一")
	if !ok {
		t.Fatal("未找到页签 概览一")
	}
	b, ok := tt.AccessByRole(ui.RoleTab, "设置三")
	if !ok {
		t.Fatal("未找到页签 设置三")
	}
	if a.Bounds.Y == b.Bounds.Y {
		t.Fatalf("TabsWrap 未发生换行：概览一与设置三 y 均为 %.0f", a.Bounds.Y)
	}
	x := int(b.Bounds.X + b.Bounds.W/2)
	y := int(b.Bounds.Y + b.Bounds.H)
	initial := uiuxCopy(tt.Image())
	ir, ig, ib := motionRGB(initial, x, y)

	if err := tt.Click("设置三"); err != nil {
		t.Fatalf("点击设置三失败：%v", err)
	}
	tt.Advance(80 * time.Millisecond)
	mid := uiuxCopy(tt.Image())
	mr, mg, mb := motionRGB(mid, x, y)
	tt.Advance(300 * time.Millisecond)
	final := uiuxCopy(tt.Image())
	fr, fg, fb := motionRGB(final, x, y)
	t.Logf("wrap underline pixel (%d,%d) init=(%d,%d,%d) mid=(%d,%d,%d) final=(%d,%d,%d)", x, y, ir, ig, ib, mr, mg, mb, fr, fg, fb)
	if ir == fr && ig == fg && ib == fb {
		t.Fatal("切换换行页签后下划线像素没有变化")
	}
	if mr == fr && mg == fg && mb == fb {
		t.Error("80ms 时换行页签下划线已到终态（无 300ms 过渡）")
	}
	if mr == ir && mg == ig && mb == ib {
		t.Error("80ms 时换行页签下划线未开始过渡")
	}
	tt.Close()
}

// TestUIUXMotionTabsVerticalIndicator：竖向页签右侧 2px ink-bar 在 antd
// 为 height/top 300ms；本项目逐项常驻后，用同色 300ms 交叉淡出保持连续。
func TestUIUXMotionTabsVerticalIndicator(t *testing.T) {
	tab := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.Tabs(tab, []ant.TabItem{ant.Tab("概览"), ant.Tab("明细")}, ant.TabsVertical())
		})
	}, 420, 180)
	tt.Frame()
	tt.Frame()
	b, ok := tt.AccessByRole(ui.RoleTab, "明细")
	if !ok {
		t.Fatal("未找到竖向页签 明细")
	}
	x := int(b.Bounds.X + b.Bounds.W - 1)
	y := int(b.Bounds.Y + b.Bounds.H/2)
	initial := uiuxCopy(tt.Image())
	ir, ig, ib := motionRGB(initial, x, y)
	if err := tt.Click("明细"); err != nil {
		t.Fatalf("点击明细失败：%v", err)
	}
	tt.Advance(80 * time.Millisecond)
	mid := uiuxCopy(tt.Image())
	mr, mg, mb := motionRGB(mid, x, y)
	tt.Advance(300 * time.Millisecond)
	final := uiuxCopy(tt.Image())
	fr, fg, fb := motionRGB(final, x, y)
	t.Logf("vertical tab indicator (%d,%d) init=(%d,%d,%d) mid=(%d,%d,%d) final=(%d,%d,%d)", x, y, ir, ig, ib, mr, mg, mb, fr, fg, fb)
	if ir == fr && ig == fg && ib == fb {
		t.Fatal("切换竖向页签后右侧指示条像素没有变化")
	}
	if mr == fr && mg == fg && mb == fb {
		t.Error("80ms 时竖向页签指示条已到终态（无 300ms 过渡）")
	}
	if mr == ir && mg == ig && mb == ib {
		t.Error("80ms 时竖向页签指示条未开始过渡")
	}
	tt.Close()
}

// TestUIUXMotionCarouselDots: antd dots 的 `li` 宽度是 `transition: all 300ms`
// （CSS ease）；点击另一指示点时旧点 24→16、新点 16→24 都必须经过中间宽度。
func TestUIUXMotionCarouselDots(t *testing.T) {
	pageOf := func(title string) func() { return func() { ant.Title(title, ant.H3) } }
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Carousel([]func(){pageOf("第一页"), pageOf("第二页"), pageOf("第三页")})
	}, 600, 300)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	dotW := func(label string) float32 {
		t.Helper()
		for _, n := range tt.Access().Nodes {
			if n.Label == label {
				return float32(n.Bounds.W)
			}
		}
		t.Fatalf("未找到指示点 %q", label)
		return 0
	}
	if w := dotW("第 1 页"); w < 23 {
		t.Fatalf("初始当前点宽度=%.1f，want 24", w)
	}
	if err := tt.Click("第 2 页"); err != nil {
		t.Fatalf("点击第 2 页失败：%v", err)
	}
	tt.Advance(80 * time.Millisecond)
	w1, w2 := dotW("第 1 页"), dotW("第 2 页")
	t.Logf("carousel dots mid: old=%.1f new=%.1f", w1, w2)
	if !(w1 > 16.4 && w1 < 23.6) {
		t.Errorf("80ms 时旧指示点宽度=%.1f，不在 16→24 过渡中", w1)
	}
	if !(w2 > 16.4 && w2 < 23.6) {
		t.Errorf("80ms 时新指示点宽度=%.1f，不在 16→24 过渡中", w2)
	}
	tt.Advance(300 * time.Millisecond)
	if w1, w2 := dotW("第 1 页"), dotW("第 2 页"); w1 < 15.5 || w1 > 16.5 || w2 < 23.5 {
		t.Errorf("300ms 后指示点宽度 old=%.1f new=%.1f，want 16 / 24", w1, w2)
	}
	tt.Close()
}

// TestUIUXMotionCarouselArrow: antd 箭头 hover opacity .4→1 是
// motionDurationSlow 300ms（CSS ease）。
func TestUIUXMotionCarouselArrow(t *testing.T) {
	pageOf := func(title string) func() { return func() { ant.Title(title, ant.H3) } }
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Carousel([]func(){pageOf("第一页"), pageOf("第二页")}, ant.CarouselArrows())
	}, 600, 300)
	tt.Frame()
	tt.Frame()
	dl := ant.DefaultLocale()
	info, ok := tt.AccessByRole(ui.RoleButton, dl.PaginationNext)
	if !ok {
		t.Fatalf("未找到下一页箭头（可访问名 %q）", dl.PaginationNext)
	}
	b := info.Bounds
	center := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	rect := image.Rect(int(b.X-2), int(b.Y-2), int(b.X+b.W+2), int(b.Y+b.H+2))
	initial := uiuxCopy(tt.Image())
	tt.MoveTo(center)
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	mid := uiuxCopy(tt.Image())
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	final := uiuxCopy(tt.Image())
	if motionDiffRect(initial, mid, rect) == 0 {
		t.Error("箭头 hover 80ms 时还没有开始透明度过渡")
	}
	if motionDiffRect(mid, final, rect) == 0 {
		t.Error("箭头 hover 80ms 时已到终态（无 300ms 过渡）")
	}
	tt.Close()
}

// TestUIUXMotionTourEnterExit: antd Tour 面板由 Trigger 承载，走 zoom-big
// （200ms，scale .8→1 + opacity，入 EaseOutCirc / 出 EaseInOutCirc）；
// 遮罩按 @rc-component/tour Mask 直接出现，不应额外加淡变。退场必须保留
// ghost 到动画结束再消失。
func TestUIUXMotionTourEnterExit(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.Button("背景按钮", ant.OnClick(func() {}))
			ant.Tour(open, []ant.TourStep{{Title: "欢迎", Description: "第一步"}})
		})
	}, 800, 500)
	tt.Frame()
	tt.Frame()
	closed := uiuxCopy(tt.Image())

	open.Set(true)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("Tour 打开后未开始入场动画")
	}
	enter0 := uiuxCopy(tt.Image())
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	enterMid := uiuxCopy(tt.Image())
	if uiuxDiff(enter0, enterMid) == 0 {
		t.Error("Tour 入场 100ms 无中间帧（box fade/scale 未播）")
	}
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	opened := uiuxCopy(tt.Image())
	if uiuxDiff(enterMid, opened) == 0 {
		t.Error("Tour 入场 100ms 与结束帧相同（不是 200ms 过渡）")
	}
	if !tt.HasText("欢迎") {
		t.Fatal("Tour 入场结束后正文丢失")
	}

	open.Set(false)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("Tour 关闭后直接卸载（无退场动画）")
	}
	exit0 := uiuxCopy(tt.Image())
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	exitMid := uiuxCopy(tt.Image())
	if uiuxDiff(exit0, exitMid) == 0 {
		t.Error("Tour 退场 100ms 无中间帧")
	}
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	if tt.HasText("欢迎") {
		t.Error("Tour 退场 350ms 后正文仍存在（ghost 未清理）")
	}
	if uiuxDiff(tt.Image(), closed) != 0 {
		t.Error("Tour 退场结束后仍有残留像素")
	}
	tt.Close()
}
