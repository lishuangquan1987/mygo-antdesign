package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXBreadcrumbLinkColorTransition：antd 6.7.2
// breadcrumb/style/index.js:25-36 的链接声明 `transition: color 200ms`
// （未写 timing-function → CSS 默认 ease）且 hover 从 linkColor 转
// linkHoverColor，同时背景 colorBgTextHover 是即时的（只 transition color）。
// 本库此前用 link 上 `s.Hover(TextColor, Background)` 硬切；现在 link 只
// Hover(Background)（即时），文字色移到 content Row 用 GroupHover(TextColor)
// + 200ms EaseCSS Colors。用矩形最深像素 RGB 和量文字色，并同时断言纯
// 背景像素 hover 首帧即到终态、不随文字色一起补间。
func TestUIUXBreadcrumbLinkColorTransition(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(s.Fill)).Children(func() {
			ant.Breadcrumbs([]ant.BreadcrumbItem{
				{Title: "首页", OnClick: func() {}},
				{Title: "组件", OnClick: func() {}},
				{Title: "按钮"},
			})
		})
	}, 480, 100)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("静止 Breadcrumbs 不应请求帧")
	}
	rect, ok := tt.Find("首页")
	if !ok {
		t.Fatal("找不到 Breadcrumb 链接「首页」")
	}
	var btn ui.AccessInfo
	for _, a := range tt.AccessAll() {
		if a.Name == "首页" && a.Role == ui.RoleButton {
			btn = a
			break
		}
	}
	if btn.Bounds.W == 0 {
		t.Fatal("找不到 Breadcrumb「首页」链接按钮")
	}
	minSum := func() int { return uploadMinRGBSum(tt.Image(), rect) }
	before := minSum()
	if before < 410 || before > 430 {
		t.Errorf("Breadcrumb 链接初始 minSum=%d，want colorTextTertiary≈420", before)
	}
	// 链接内、文字之外的纯背景点必须在 hover 首帧立即变成 FillSecondary
	// #f0f0f0 —— antd 只 transition color，background 是即时的。
	bx := int(btn.Bounds.X) + 2
	by := int(btn.Bounds.Y) + 2
	bgPx := func() uint32 { return uiuxPx(tt.Image(), float32(bx), float32(by)) }
	if got := bgPx(); got != 0xffffff {
		t.Fatalf("Breadcrumb 链接初始纯背景=%06x，want 白", got)
	}
	tt.MoveTo(rect.Center())
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Breadcrumb 链接 hover 应启动 200ms 文字色过渡并请求帧")
	}
	if got := bgPx(); got != 0xf0f0f0 {
		t.Errorf("Breadcrumb 链接背景应立即变 FillSecondary #f0f0f0，不该参与 Colors：got=%06x", got)
	}
	first := minSum()
	if first == before || first == 87 {
		t.Errorf("Breadcrumb 链接 hover 首帧应处于文字色插值中：got=%d", first)
	}
	hoverSamples := []int{first}
	for i := 0; i < 24 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		if got := bgPx(); got != 0xf0f0f0 {
			t.Errorf("Breadcrumb 链接 hover 过渡第 %d 帧背景变了（应即时保持 #f0f0f0）：%06x", i, got)
		}
		hoverSamples = append(hoverSamples, minSum())
	}
	if tt.FrameRequested() {
		t.Fatal("Breadcrumb 链接 hover 过渡超过预期帧仍未停稳")
	}
	final := hoverSamples[len(hoverSamples)-1]
	if final < 75 || final > 105 {
		t.Errorf("Breadcrumb 链接 hover 终态 minSum=%d，want colorText≈87", final)
	}
	hasMiddle := false
	for _, v := range hoverSamples {
		if v != before && v != final {
			hasMiddle = true
			break
		}
	}
	if !hasMiddle {
		t.Errorf("Breadcrumb 链接 hover 应经过中间文字色：before=%d samples=%v", before, hoverSamples)
	}
	// 指针移出：背景立即回白，文字色平滑回 TextTertiary。
	tt.MoveTo(ui.Point{X: 4, Y: 4})
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Breadcrumb 链接 hover 移出应启动文字色回程过渡")
	}
	if got := bgPx(); got != 0xffffff {
		t.Errorf("Breadcrumb 链接移出后背景应立即回白：got=%06x", got)
	}
	leaveSamples := []int{minSum()}
	for i := 0; i < 24 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		if got := bgPx(); got != 0xffffff {
			t.Errorf("Breadcrumb 链接移出过渡第 %d 帧背景变了（应即时回白）：%06x", i, got)
		}
		leaveSamples = append(leaveSamples, minSum())
	}
	if tt.FrameRequested() {
		t.Fatal("Breadcrumb 链接移出过渡超过预期帧仍未停稳")
	}
	if got := leaveSamples[len(leaveSamples)-1]; got != before {
		t.Errorf("Breadcrumb 链接移出终态 minSum=%d，want 初始 %d", got, before)
	}
	hasMiddle = false
	for _, v := range leaveSamples {
		if v != final && v != before {
			hasMiddle = true
			break
		}
	}
	if !hasMiddle {
		t.Errorf("Breadcrumb 链接移出应经过中间文字色：final=%d samples=%v", final, leaveSamples)
	}
}
