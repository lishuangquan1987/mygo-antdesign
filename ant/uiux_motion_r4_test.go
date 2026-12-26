package ant_test

import (
	"image"
	"slices"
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

// uploadAccentSpan scans the row just below the filename for exact Accent
// pixels (the progress fill) and returns its x span and y.
func uploadAccentSpan(img *image.RGBA, name ui.Rect, accent uint32) (x0, x1, y int, ok bool) {
	y0, y1 := int(name.Y+name.H), int(name.Y+name.H+14)
	for yy := y0; yy <= y1 && yy < img.Bounds().Dy(); yy++ {
		lo, hi := -1, -1
		for xx := int(name.X); xx < img.Bounds().Dx(); xx++ {
			if uiuxPx(img, float32(xx), float32(yy)) == accent {
				if lo < 0 {
					lo = xx
				}
				hi = xx
			}
		}
		if lo >= 0 && hi-lo >= 4 {
			return lo, hi, yy, true
		}
	}
	return 0, 0, 0, false
}

// TestUIUXMotionUploadProgress：Percent 更新不能让整行重新入场；行的
// Remove 节点 bounds 应稳定，同时进度条宽度按 antd Progress 轨道
// 300ms EaseInOutCirc 平滑推进。此前 ui.For 会在每次 Percent 变化时重建行。
func TestUIUXMotionUploadProgress(t *testing.T) {
	files := ui.NewSignalFunc([]ant.UploadFile{
		{Name: "a.zip", Path: "/a.zip", Status: ant.UploadUploading, Percent: 45},
	}, slices.Equal)
	var accent uint32
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		accent = uiuxColorRGB(ui.Current().Theme().Accent)
		ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
			ant.Upload(files)
		})
	}, 600, 260)
	tt.Frame()
	tt.Frame()
	remove := func() ui.Rect {
		for _, n := range tt.Access().Nodes {
			if n.Label == "移除 a.zip" {
				return ui.Rect{X: float32(n.Bounds.X), Y: float32(n.Bounds.Y), W: float32(n.Bounds.W), H: float32(n.Bounds.H)}
			}
		}
		t.Fatal("未找到 a.zip 的移除按钮")
		return ui.Rect{}
	}
	name, ok := tt.Find("a.zip")
	if !ok {
		t.Fatal("未找到 a.zip 文件名")
	}
	before := uiuxCopy(tt.Image())
	rx0, rx1, _, ok := uploadAccentSpan(before, name, accent)
	if !ok {
		t.Fatal("初始 45% 时未找到进度条填充")
	}
	w45 := rx1 - rx0 + 1
	rb := remove()

	files.Set([]ant.UploadFile{{Name: "a.zip", Path: "/a.zip", Status: ant.UploadUploading, Percent: 70}})
	tt.Frame()
	if !tt.HasText("70%") || tt.HasText("45%") {
		t.Fatal("Percent 更新后百分比文案未更新")
	}
	if got := remove(); got != rb {
		t.Errorf("Percent 更新后 Remove 按钮 bounds 从 %+v 变为 %+v（行被重建/重播 Enter）", rb, got)
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	mid := uiuxCopy(tt.Image())
	mx0, mx1, _, ok := uploadAccentSpan(mid, name, accent)
	if !ok {
		t.Fatal("Percent 更新 80ms 后未找到进度条填充")
	}
	wMid := mx1 - mx0 + 1
	if wMid <= w45 {
		t.Errorf("80ms 进度填充宽度=%d 未大于初始 45%% 的 %d", wMid, w45)
	}
	if !tt.Animating() {
		t.Error("Percent 更新 80ms 后宽度动画已静止（应 300ms）")
	}
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	final := uiuxCopy(tt.Image())
	fx0, fx1, _, ok := uploadAccentSpan(final, name, accent)
	if !ok {
		t.Fatal("Percent 更新结束后未找到进度条填充")
	}
	w70 := fx1 - fx0 + 1
	if w70 <= wMid {
		t.Errorf("最终 70%% 进度填充宽度=%d 未大于 80ms 中间值=%d", w70, wMid)
	}
	if tt.Animating() {
		t.Error("Percent 更新 480ms 后仍请求动画帧")
	}
	t.Logf("upload progress fill widths: 45%%=%d 80ms=%d 70%%=%d", w45, wMid, w70)
	tt.Close()
}

// TestUIUXMotionUploadPictureKeepsRow: 图片卡片同样改走 ForStore，Percent /
// Status 变化只刷新文字，不应重播卡片 300ms Enter。移除按钮是卡片本体，
// 其 bounds 和 Name 朗读标签都应保持不变。
func TestUIUXMotionUploadPictureKeepsRow(t *testing.T) {
	files := ui.NewSignalFunc([]ant.UploadFile{
		{Name: "a.zip", Path: "/a.zip", Status: ant.UploadUploading, Percent: 45},
	}, slices.Equal)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
			ant.Upload(files, ant.UploadPictureCard())
		})
	}, 500, 260)
	tt.Frame()
	tt.Frame()
	bound := func() ui.Rect {
		for _, n := range tt.Access().Nodes {
			if n.Label == "移除 a.zip" {
				return ui.Rect{X: float32(n.Bounds.X), Y: float32(n.Bounds.Y), W: float32(n.Bounds.W), H: float32(n.Bounds.H)}
			}
		}
		t.Fatal("未找到图片卡片 a.zip")
		return ui.Rect{}
	}
	before := bound()
	files.Set([]ant.UploadFile{{Name: "a.zip", Path: "/a.zip", Status: ant.UploadUploading, Percent: 70}})
	tt.Frame()
	if !tt.HasText("70%") {
		t.Fatal("图片卡片 Percent 更新后未显示 70%")
	}
	if tt.Animating() {
		t.Error("图片卡片 Percent 更新后仍在播动画（ForStore 行被重建）")
	}
	if got := bound(); got != before {
		t.Errorf("图片卡片 bounds 变化 %+v -> %+v（卡片被重建）", before, got)
	}
	files.Set([]ant.UploadFile{{Name: "a.zip", Path: "/a.zip", Status: ant.UploadError, Error: "网络中断"}})
	tt.Frame()
	if !tt.HasText("网络中断") {
		t.Fatal("图片卡片 Status→Error 后未显示错误文案")
	}
	if got := bound(); got != before {
		t.Errorf("图片卡片错误态 bounds 变化 %+v -> %+v", before, got)
	}
	// 状态切换现在合法地过渡描边色 300ms（antd picture.js:103 border-color）；
	// 这不是重播 Enter，bounds 在过渡前后都不变。等描边过渡完后必须停稳。
	if tt.Animating() {
		tt.Advance(400 * time.Millisecond)
		tt.Frame()
	}
	if tt.Animating() {
		t.Error("图片卡片切错误态描边过渡结束后仍有动画（不应重播 Enter）")
	}
	if got := bound(); got != before {
		t.Errorf("图片卡片错误态过渡后 bounds 变化 %+v -> %+v（卡片被重建）", before, got)
	}
	tt.Close()
}

// TestUIUXMotionNotificationEnterExit: 对照 @rc-component/notification@2.1.1
// assets/index.css（antd 6.7.2 依赖 ~2.1.1）：topRight notice 300ms
// translateX(64px)+opacity 0→1 / 1→0，曲线 cubic-bezier(.22,1,.36,1)。
// 关闭后卡片需在 ghost 层播完退场再卸载（此前 ui.Show 立即消失）。
func TestUIUXMotionNotificationEnterExit(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Notification(open, "部署完成",
			ant.NotificationDescription("v2 已上线"), ant.NotificationDuration(0))
	}, 700, 420)
	tt.Frame()
	tt.Frame()
	closed := uiuxCopy(tt.Image())

	open.Set(true)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("Notification 打开后未开始入场动画")
	}
	enter0 := uiuxCopy(tt.Image())
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	enterMid := uiuxCopy(tt.Image())
	if uiuxDiff(enter0, enterMid) == 0 {
		t.Error("Notification 入场 100ms 无中间帧（应为 300ms slide-in+fade）")
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	opened := uiuxCopy(tt.Image())
	if uiuxDiff(enterMid, opened) == 0 {
		t.Error("Notification 入场 100ms 已到终态（无 300ms 过渡）")
	}
	if !tt.HasText("部署完成") || !tt.HasText("v2 已上线") {
		t.Fatal("Notification 入场结束后标题或描述丢失")
	}
	if tt.Animating() {
		t.Error("Notification 入场 400ms 后仍在动画")
	}

	open.Set(false)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("Notification 关闭后立即消失（无退出 Motion）")
	}
	exit0 := uiuxCopy(tt.Image())
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	exitMid := uiuxCopy(tt.Image())
	if uiuxDiff(exit0, exitMid) == 0 {
		t.Error("Notification 退场 100ms 无中间帧")
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if tt.HasText("部署完成") {
		t.Error("Notification 退场 400ms 后卡片仍未卸载")
	}
	if uiuxDiff(tt.Image(), closed) != 0 {
		t.Error("Notification 退场结束后有残留像素")
	}
	tt.Close()
}

// TestUIUXMotionNotificationStackGlide: antd 默认 stack 下最新通知在顶部；
// 关闭最新的第二条后，旧的第一条上移也走 300ms EaseOutQuint Position 过渡。
func TestUIUXMotionNotificationStackGlide(t *testing.T) {
	a, b := ui.NewSignal(true), ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Children(func() {
			ant.Notification(a, "部署完成", ant.NotificationDescription("v0.3.0 已上线"), ant.NotificationDuration(0))
			ant.Notification(b, "构建失败", ant.NotificationDescription("请查看日志"), ant.NotificationDuration(0))
		})
	}, 900, 600)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	topA := func() float32 {
		r, ok := tt.Find("部署完成")
		if !ok {
			t.Fatal("未找到旧通知")
		}
		return r.Y
	}
	before := topA()
	b.Set(false)
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	mid := topA()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	after := topA()
	t.Logf("notification old top: before=%.1f mid80=%.1f final=%.1f", before, mid, after)
	if after >= before-10 {
		t.Fatal("最新通知关闭后旧通知未上移")
	}
	if mid >= before-1 || mid <= after+1 {
		t.Errorf("旧通知在 80ms 时应处于上移途中: before=%.1f mid=%.1f after=%.1f", before, mid, after)
	}
	tt.Close()
}
