package antmobile

import (
	"bytes"
	"fmt"
	"image"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ===== M1: Tabs / CapsuleTabs / Segmented arrow keys start from the focused tab =====

func TestTabsArrowStartsFromFocusedTab(t *testing.T) {
	cur := ui.NewSignal(0)
	changed := -1
	view := func() {
		Tabs(cur, []string{"一", "二", "三", "四"}, TabsOnChange(func(i int) { changed = i }))
	}
	tt := ui.NewTester(view, 390, 120)
	tt.Frame()
	if err := tt.Focus("三"); err != nil {
		t.Fatalf("聚焦三失败: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if cur.Get() != 3 || changed != 3 {
		t.Fatalf("焦点在「三」按 Right 应选「四」(3)：cur=%d changed=%d", cur.Get(), changed)
	}
	if !tt.Focused("四") {
		t.Errorf("向右移动后焦点应在「四」：focused 三=%v 四=%v", tt.Focused("三"), tt.Focused("四"))
	}
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if cur.Get() != 2 || changed != 2 || !tt.Focused("三") {
		t.Fatalf("再 Left 应回「三」(2) 且聚焦三：cur=%d changed=%d focused三=%v", cur.Get(), changed, tt.Focused("三"))
	}
}

func TestCapsuleTabsArrowStartsFromFocusedTab(t *testing.T) {
	cur := ui.NewSignal(0)
	changed := -1
	view := func() {
		CapsuleTabs(cur, []string{"一", "二", "三", "四"}, CapsuleTabsOnChange(func(i int) { changed = i }))
	}
	tt := ui.NewTester(view, 390, 100)
	tt.Frame()
	if err := tt.Focus("三"); err != nil {
		t.Fatalf("聚焦三失败: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if cur.Get() != 3 || changed != 3 || !tt.Focused("四") {
		t.Fatalf("焦点在「三」按 Right 应选/聚焦「四」：cur=%d changed=%d focused四=%v", cur.Get(), changed, tt.Focused("四"))
	}
}

func TestSegmentedArrowStartsFromFocusedTab(t *testing.T) {
	cur := ui.NewSignal(0)
	changed := -1
	view := func() {
		Segmented(cur, []string{"一", "二", "三", "四"}, SegmentedOnChange(func(i int) { changed = i }))
	}
	tt := ui.NewTester(view, 390, 100)
	tt.Frame()
	if err := tt.Focus("三"); err != nil {
		t.Fatalf("聚焦三失败: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if cur.Get() != 3 || changed != 3 || !tt.Focused("四") {
		t.Fatalf("焦点在「三」按 Right 应选/聚焦「四」：cur=%d changed=%d focused四=%v", cur.Get(), changed, tt.Focused("四"))
	}
	// 重置到一，焦点在三，按 Left 应到二而不是绕回末尾。
	cur.Set(0)
	changed = -1
	tt.Frame()
	if err := tt.Focus("三"); err != nil {
		t.Fatalf("再次聚焦三失败: %v", err)
	}
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if cur.Get() != 1 || changed != 1 || !tt.Focused("二") {
		t.Fatalf("焦点在「三」按 Left 应选/聚焦「二」：cur=%d changed=%d focused二=%v", cur.Get(), changed, tt.Focused("二"))
	}
	// Home/End 从焦点项跳到首尾；即使焦点已在首项而选中在别处也要更新选中。
	cur.Set(2)
	changed = -1
	tt.Frame()
	if err := tt.Focus("一"); err != nil {
		t.Fatalf("聚焦一失败: %v", err)
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if cur.Get() != 0 || changed != 0 {
		t.Fatalf("焦点在一按 Home 应选中一：cur=%d changed=%d", cur.Get(), changed)
	}
	if err := tt.Focus("一"); err != nil {
		t.Fatalf("聚焦一失败: %v", err)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if cur.Get() != 3 || changed != 3 || !tt.Focused("四") {
		t.Fatalf("End 应选中并聚焦四：cur=%d changed=%d focused四=%v", cur.Get(), changed, tt.Focused("四"))
	}
}

// ===== M2: TreeSelect popup dismissible =====

func TestTreeSelectDismissible(t *testing.T) {
	data := []CascaderOptionData{
		{Label: "华东", Children: []CascaderOptionData{{Label: "上海"}, {Label: "杭州"}}},
		{Label: "华北", Children: []CascaderOptionData{{Label: "北京"}}},
	}
	// 多选：漏点叶子不关闭，但关闭图标与遮罩都必须能退出弹层。
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		TreeSelect(open, data, TreeSelectMultiple(true))
	}, 390, 500)
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleButton, loc().Close); !ok || !info.Focusable {
		t.Fatalf("多选 TreeSelect 应暴露可聚焦的关闭按钮（%q）：%+v", loc().Close, tt.AccessAll())
	}
	tt.ClickAt(ui.Point{X: 195, Y: 20})
	tt.Frame()
	if open.Get() {
		t.Fatal("多选 TreeSelect 点击遮罩应关闭弹层")
	}
	open.Set(true)
	tt.Frame()
	if err := tt.Click(loc().Close); err != nil {
		t.Fatalf("点击关闭按钮失败: %v", err)
	}
	tt.Frame()
	if open.Get() {
		t.Fatal("多选 TreeSelect 点击关闭按钮应关闭弹层")
	}
	// 单选：遮罩点击 / 关闭图标均可退出。
	single := ui.NewSignal(true)
	tt2 := ui.NewTester(func() {
		TreeSelect(single, data)
	}, 390, 500)
	tt2.Frame()
	tt2.ClickAt(ui.Point{X: 195, Y: 20})
	tt2.Frame()
	if single.Get() {
		t.Fatal("单选 TreeSelect 点击遮罩应关闭弹层")
	}
	single.Set(true)
	tt2.Frame()
	if err := tt2.Click(loc().Close); err != nil {
		t.Fatalf("单选点击关闭按钮失败: %v", err)
	}
	tt2.Frame()
	if single.Get() {
		t.Fatal("单选 TreeSelect 点击关闭按钮应关闭弹层")
	}
}

// ===== M3: WaterMark non-positive / non-finite gaps never hang =====

func TestWaterMarkInvalidGapsDoNotHang(t *testing.T) {
	nan, inf := float32(math.NaN()), float32(math.Inf(1))
	cases := []struct {
		name string
		opts []WaterMarkOption
	}{
		{"gapX makes step zero", []WaterMarkOption{WaterMarkGap(-waterMarkTileW, 0)}},
		{"gapY makes step zero", []WaterMarkOption{WaterMarkGap(0, -waterMarkTileH)}},
		{"gap makes step negative", []WaterMarkOption{WaterMarkGap(-200, -200)}},
		{"NaN gaps", []WaterMarkOption{WaterMarkGap(nan, nan)}},
		{"+Inf gaps", []WaterMarkOption{WaterMarkGap(inf, inf)}},
		{"-Inf gaps", []WaterMarkOption{WaterMarkGap(-inf, 0)}},
		// 有限正步距也可能极小（-tile+0.02），不设下限会让平铺次数暴涨卡死。
		{"tiny positive steps", []WaterMarkOption{WaterMarkGap(-waterMarkTileW+0.02, -waterMarkTileH+0.02)}},
		{"NaN rotation/opacity", []WaterMarkOption{WaterMarkRotation(nan), WaterMarkOpacity(nan)}},
		{"Inf rotation/opacity", []WaterMarkOption{WaterMarkRotation(inf), WaterMarkOpacity(inf)}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			done := make(chan struct{})
			go func() {
				defer close(done)
				opts := append([]WaterMarkOption{}, tc.opts...)
				tt := ui.NewTester(func() {
					WaterMark(func() { ui.Box().Style(s.Height(160)) }, "机密", opts...)
				}, 240, 160)
				tt.Frame()
				tt.Frame()
			}()
			select {
			case <-done:
			case <-time.After(5 * time.Second):
				t.Fatalf("WaterMark(%s) 的 Frame 5 秒内未返回（平铺循环不前进）", tc.name)
			}
		})
	}
}

// ===== M4: ImageViewer modal / Esc / accessible close & page info =====

func TestImageViewerModalA11yAndEscape(t *testing.T) {
	open := ui.NewSignal(false)
	page := ui.NewSignal(0)
	closed := 0
	view := func() {
		ui.Column().Children(func() {
			Button("背景按钮", ButtonOnClick(func() {}))
			ImageViewer(open, page, 3, func(i int) { ui.Textf("图%d", i+1) },
				ImageViewerOnClose(func() { closed++ }))
		})
	}
	tt := ui.NewTester(view, 390, 400)
	tt.Frame()
	if err := tt.Focus("背景按钮"); err != nil {
		t.Fatalf("聚焦背景按钮失败: %v", err)
	}
	open.Set(true)
	tt.Frame()
	tt.Frame()
	// 模态：背景按钮不再出现在读屏树 / 不能被定位聚焦。
	for _, a := range tt.AccessAll() {
		if a.Name == "背景按钮" {
			t.Fatalf("模态 ImageViewer 打开时背景按钮仍暴露给读屏：%+v", tt.AccessAll())
		}
	}
	// 关闭动作有明确的可访问名，页码是独立的 status（1/3）。
	closeInfo, ok := tt.AccessByRole(ui.RoleButton, loc().Close)
	if !ok || !closeInfo.Focusable {
		t.Fatalf("ImageViewer 应暴露可聚焦的关闭按钮（%q）：%+v", loc().Close, tt.AccessAll())
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, "1/3"); !ok {
		t.Errorf("页码应以 status 暴露（1/3）：%+v", tt.AccessAll())
	}
	if !tt.HasText("1/3") {
		t.Errorf("页码文字 1/3 应可见：%q", tt.Texts())
	}
	if !tt.Focused(loc().Close) {
		t.Errorf("打开模态查看层后焦点应进入层内（关闭按钮）：%+v", tt.AccessAll())
	}
	// Tab / Shift+Tab 焦点循环必须留在模态层内，不能走到遮罩后的背景按钮。
	for i := 0; i < 6; i++ {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		for _, a := range tt.AccessAll() {
			if a.Focused && a.Name == "背景按钮" {
				t.Fatalf("Tab 第 %d 次把焦点移到了背景按钮（模态层未拦住焦点）", i+1)
			}
		}
	}
	for i := 0; i < 3; i++ {
		tt.Key(ui.Shift, ui.KeyTab)
		tt.Frame()
		for _, a := range tt.AccessAll() {
			if a.Focused && a.Name == "背景按钮" {
				t.Fatalf("Shift+Tab 第 %d 次把焦点移到了背景按钮（模态层未拦住焦点）", i+1)
			}
		}
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	if open.Get() || closed != 1 {
		t.Fatalf("Esc 应关闭 ImageViewer 并触发 OnClose 一次：open=%v closed=%d", open.Get(), closed)
	}
	// 重新打开：点击关闭按钮关闭并回调。
	open.Set(true)
	page.Set(1)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("2/3") {
		t.Errorf("切页后页码应更新为 2/3：%q", tt.Texts())
	}
	if err := tt.Click(loc().Close); err != nil {
		t.Fatalf("关闭按钮应可点击: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if open.Get() || closed != 2 {
		t.Fatalf("点击关闭按钮应关闭并回调一次：open=%v closed=%d", open.Get(), closed)
	}
}

// ===== L1: zero / unknown enum values behave like documented defaults =====

func renderOnRed(build func()) *image.RGBA {
	tt := ui.NewTester(func() {
		ui.Column().Style(
			s.Background(s.RGB(200, 30, 30)),
			s.Width(s.Fill), s.Height(s.Fill),
			s.Padding(20),
		).Children(build)
	}, 300, 120)
	tt.Frame()
	tt.Frame()
	return tt.Image()
}

func assertSameImage(t *testing.T, name string, a, b *image.RGBA) {
	t.Helper()
	if a.Bounds() != b.Bounds() || !bytes.Equal(a.Pix, b.Pix) {
		t.Errorf("%s：渲染结果应与默认档逐像素一致（零值/未知枚举未归一）", name)
	}
}

func TestZeroEnumValuesMatchDocumentedDefaults(t *testing.T) {
	zeroColor := ColorKind("")
	unknownColor := ColorKind("not-a-color")
	zeroFill := FillKind("")
	unknownFill := FillKind("not-a-fill")
	zeroShape := ShapeKind("")
	zeroSize := SizeKind("")

	assertSameImage(t, "ButtonColor(zero) vs default",
		renderOnRed(func() { Button("主要按钮") }),
		renderOnRed(func() { Button("主要按钮", ButtonColor(zeroColor)) }))
	assertSameImage(t, "ButtonColor(unknown) vs default",
		renderOnRed(func() { Button("主要按钮") }),
		renderOnRed(func() { Button("主要按钮", ButtonColor(unknownColor)) }))
	assertSameImage(t, "ButtonColor(Primary)+ButtonFill(zero) vs FillSolid",
		renderOnRed(func() { Button("主要按钮", ButtonColor(ColorPrimary), ButtonFill(FillSolid)) }),
		renderOnRed(func() {
			Button("主要按钮", ButtonColor(ColorPrimary), ButtonFill(zeroFill))
		}))
	assertSameImage(t, "ButtonColor(Primary)+ButtonFill(unknown) vs FillSolid",
		renderOnRed(func() { Button("主要按钮", ButtonColor(ColorPrimary), ButtonFill(FillSolid)) }),
		renderOnRed(func() {
			Button("主要按钮", ButtonColor(ColorPrimary), ButtonFill(unknownFill))
		}))
	assertSameImage(t, "zero shape/size vs defaults",
		renderOnRed(func() { Button("主要按钮", ButtonColor(ColorPrimary)) }),
		renderOnRed(func() {
			Button("主要按钮", ButtonColor(ColorPrimary), ButtonShape(zeroShape), ButtonSize(zeroSize))
		}))
	assertSameImage(t, "TagColor(zero) vs default",
		renderOnRed(func() { Tag("标签") }),
		renderOnRed(func() { Tag("标签", TagColor(zeroColor)) }))
	assertSameImage(t, "TagColor(Primary)+TagFill(zero) vs FillSolid",
		renderOnRed(func() { Tag("标签", TagColor(ColorPrimary), TagFill(FillSolid)) }),
		renderOnRed(func() { Tag("标签", TagColor(ColorPrimary), TagFill(zeroFill)) }))
}

// ===== L2: DatePickerView zero signal is not written on initial build =====

func TestDatePickerViewZeroSignalNotWrittenOnBuild(t *testing.T) {
	value := ui.NewSignal(time.Time{})
	calls := 0
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			DatePickerView(value, DatePickerOnSelect(func() { calls++ }))
		})
	}, 390, 260)
	tt.Frame()
	tt.Frame()
	if !value.Peek().IsZero() {
		t.Fatalf("DatePickerView 构建期不应写回零值信号：got %v", value.Peek())
	}
	if calls != 0 {
		t.Fatalf("构建期不应触发 DatePickerOnSelect：calls=%d", calls)
	}
	// 用户首次滚动年列：才写回选定日期。
	if err := tt.Focus(loc().WheelYear); err != nil {
		t.Fatalf("聚焦年列失败: %v", err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Frame()
	got := value.Peek()
	if got.IsZero() {
		t.Fatal("用户滚动滚轮后应写回选定日期")
	}
	if calls != 1 {
		t.Fatalf("日期值变化后 DatePickerOnSelect 应触发一次：calls=%d", calls)
	}
}

// ===== L3: Rate int signal + AllowHalf does not fire OnChange without value change =====

func TestRateIntAllowHalfNoPhantomOnChange(t *testing.T) {
	v := ui.NewSignal(2)
	calls := 0
	tt := ui.NewTester(func() {
		Rate(v, RateAllowHalf(true), RateOnChange(func() { calls++ }))
	}, 320, 120)
	tt.Frame()
	// x=70 落第三颗星左半区（原始值≈2.24 → 半星档 2.5）；int 信号截断后仍为 2。
	tt.ClickAt(ui.Point{X: 70, Y: 15})
	tt.Frame()
	tt.ClickAt(ui.Point{X: 70, Y: 15})
	tt.Frame()
	if v.Get() != 2 || calls != 0 {
		t.Fatalf("int Rate 点半星格不应改变值或触发 OnChange：v=%d calls=%d", v.Get(), calls)
	}
	// 键盘 +0.5（半星步长）对 int 信号同样不应虚报变化。
	if err := tt.Focus(fmt.Sprintf(loc().RatingStarsFormat, 5)); err != nil {
		t.Fatalf("聚焦 Rate 默认名失败: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if v.Get() != 2 || calls != 0 {
		t.Fatalf("int Rate 键盘 Right(+0.5) 不应虚报变化：v=%d calls=%d", v.Get(), calls)
	}
	// End 跳到 5 星是真实变化，应触发一次。
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if v.Get() != 5 || calls != 1 {
		t.Fatalf("End 应改到 5 并触发一次 OnChange：v=%d calls=%d", v.Get(), calls)
	}
	// RateFloat 半星仍正常工作。
	half := ui.NewSignal(2.0)
	halfCalls := 0
	tt2 := ui.NewTester(func() {
		RateFloat(half, RateAllowHalf(true), RateAriaLabel("半星"), RateOnChange(func() { halfCalls++ }))
	}, 320, 120)
	tt2.Frame()
	tt2.ClickAt(ui.Point{X: 70, Y: 15})
	tt2.Frame()
	if half.Get() != 2.5 || halfCalls != 1 {
		t.Fatalf("RateFloat 点半星应得 2.5 并回调一次：half=%v calls=%d", half.Get(), halfCalls)
	}
}

// ===== L4: Result status constants, waiting semantics and example =====

func TestResultStatusSemanticsAndDocs(t *testing.T) {
	tok := Light()
	cases := []struct {
		name     string
		status   ErrorBlockStatus
		wantIcon string
		wantCol  func(*MobileToken) s.Color
	}{
		{"ResultSuccess", ResultSuccess, IconCheckCircleFill, func(t *MobileToken) s.Color { return t.Primary }},
		{"ErrorBlockDefault", ErrorBlockDefault, IconCheckCircleFill, func(t *MobileToken) s.Color { return t.Primary }},
		{"ResultError", ResultError, IconCloseCircleFill, func(t *MobileToken) s.Color { return t.Danger }},
		{"ErrorBlockDisconnected", ErrorBlockDisconnected, IconCloseCircleFill, func(t *MobileToken) s.Color { return t.Danger }},
		{"ResultInfo", ResultInfo, IconInformationCircleFill, func(t *MobileToken) s.Color { return t.Primary }},
		{"ErrorBlockEmpty", ErrorBlockEmpty, IconInformationCircleFill, func(t *MobileToken) s.Color { return t.Primary }},
		{"ResultWaiting", ResultWaiting, IconClockCircleFill, func(t *MobileToken) s.Color { return t.Warning }},
		{"ErrorBlockBusy", ErrorBlockBusy, IconClockCircleFill, func(t *MobileToken) s.Color { return t.Warning }},
	}
	for _, tc := range cases {
		cfg := resultConfig{}
		ResultStatus(tc.status)(&cfg)
		if cfg.icon != tc.wantIcon {
			t.Errorf("%s: icon=%q, want %q", tc.name, cfg.icon, tc.wantIcon)
		}
		if cfg.statusColor == nil {
			t.Errorf("%s: statusColor 未设置", tc.name)
			continue
		}
		if got, want := cfg.statusColor(tok), tc.wantCol(tok); got != want {
			t.Errorf("%s: color=%v, want %v", tc.name, got, want)
		}
	}
	// 等待态不能与成功态同色（旧实现 busy→Success 绿）。
	if semanticWarning(tok) == tok.Success {
		t.Fatal("Warning 与 Success 不应同色")
	}
	// godoc 示例中的 ResultSuccess 必须可用。
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			Result("提交成功", ResultStatus(ResultSuccess))
			Result("处理中", ResultStatus(ResultWaiting))
			Result("支付失败", ResultStatus(ResultError))
		})
	}, 320, 600)
	tt.Frame()
}

// ===== L5: wired Locale fields (CollapseExpand/Fold, RatingStarsFormat) =====

func TestCollapseExpandCollapseLocaleDescription(t *testing.T) {
	active := ui.NewSignal(-1)
	tt := ui.NewTester(func() {
		Collapse(active, []CollapseItem{{Title: "面板一", Content: func() { ui.Text("内容一") }}})
	}, 360, 220)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleButton, "面板一")
	if !ok {
		t.Fatalf("折叠标题应为可访问 button：%+v", tt.AccessAll())
	}
	if info.Description != loc().CollapseExpand {
		t.Errorf("收起时朗读描述=%q, want %q", info.Description, loc().CollapseExpand)
	}
	if err := tt.Click("面板一"); err != nil {
		t.Fatalf("展开点击失败: %v", err)
	}
	tt.Frame()
	info, ok = tt.AccessByRole(ui.RoleButton, "面板一")
	if !ok || info.Description != loc().CollapseFold {
		t.Errorf("展开后朗读描述=%q, want %q (ok=%v)", info.Description, loc().CollapseFold, ok)
	}
}

func TestRateDefaultAriaLabelFromLocale(t *testing.T) {
	want := fmt.Sprintf(loc().RatingStarsFormat, 5)
	tt := ui.NewTester(func() { Rate(ui.NewSignal(0)) }, 200, 80)
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleSlider, want); !ok || !info.Focusable {
		t.Errorf("未传 RateAriaLabel 时应用 Locale.RatingStarsFormat 提供默认名 %q：%+v", want, tt.AccessAll())
	}
}

// ===== C1: finite sanitization for ProgressBar / ProgressCircle / FloatingBubble / FloatingPanel =====

func TestProgressNonFiniteValuesSanitized(t *testing.T) {
	p := ui.NewSignal(float32(math.NaN()))
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			ProgressBar(p, ProgressBarText(true))
			ProgressCircle(p)
		})
	}, 260, 160)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("0%") {
		t.Fatalf("NaN 初始值应显示 0%%：%q", tt.Texts())
	}
	for _, tc := range []struct {
		v    float32
		want string
	}{
		{float32(math.Inf(1)), "100%"},
		{float32(math.Inf(-1)), "0%"},
		{150, "100%"},
		{-5, "0%"},
		{float32(math.NaN()), "0%"},
		{42, "42%"},
	} {
		p.Set(tc.v)
		tt.Frame()
		tt.Frame()
		if !tt.HasText(tc.want) {
			t.Errorf("percent=%v 应显示 %s：%q", tc.v, tc.want, tt.Texts())
		}
	}
}

func TestFloatingBubbleNonFiniteOffsetsSanitized(t *testing.T) {
	for _, tc := range []struct {
		name string
		x, y float32
	}{
		{"NaN/Inf initial", float32(math.NaN()), float32(math.Inf(1))},
		{"-Inf/NaN initial", float32(math.Inf(-1)), float32(math.NaN())},
	} {
		var gotX, gotY float32
		got := false
		tt := ui.NewTester(func() {
			FloatingBubble(
				FloatingBubbleAxis("xy"),
				FloatingBubbleOffset(tc.x, tc.y),
				FloatingBubbleOnClick(func() {}),
				FloatingBubbleOnOffsetChange(func(x, y float32) { gotX, gotY, got = x, y, true }),
			)
		}, 200, 100)
		tt.Frame()
		tt.Frame()
		tt.FingerDown(ui.Point{X: 24, Y: 24})
		tt.FingerMove(ui.Point{X: 70, Y: 40})
		tt.FingerUp(ui.Point{X: 70, Y: 40})
		tt.Frame()
		if !got {
			t.Errorf("%s: 拖拽后应触发 OnOffsetChange", tc.name)
			continue
		}
		if math.IsNaN(float64(gotX)) || math.IsInf(float64(gotX), 0) ||
			math.IsNaN(float64(gotY)) || math.IsInf(float64(gotY), 0) {
			t.Errorf("%s: 回调偏移必须有限，got (%v,%v)", tc.name, gotX, gotY)
		}
	}
}

func TestFloatingPanelNonFiniteAnchorsAndInertiaSanitized(t *testing.T) {
	// 初始 anchor=0 → 无效项原位占位后升序 [150,220,300,300,300]，面板高 150。
	anchor := ui.NewSignal(0)
	onAnchor := -2
	tt := ui.NewTester(func() {
		FloatingPanel(anchor, func() { ui.Text("面板内容") },
			FloatingPanelAnchors([]float32{float32(math.NaN()), 300, float32(math.Inf(1)), 150, 220}),
			FloatingPanelInertiaFactor(float32(math.NaN())),
			FloatingPanelOnAnchor(func(i int) { onAnchor = i }),
		)
	}, 390, 500)
	tt.Frame()
	tt.Frame()
	r, ok := tt.Find("面板内容")
	if !ok {
		t.Fatal("面板内容应可定位")
	}
	handleY := r.Y - 14
	tt.FingerDown(ui.Point{X: 195, Y: handleY})
	tt.FingerMove(ui.Point{X: 195, Y: handleY - 140})
	tt.FingerUp(ui.Point{X: 195, Y: handleY - 140})
	tt.Frame()
	if onAnchor < 0 {
		t.Fatalf("拖拽应吸附到有效锚点，onAnchor=%d", onAnchor)
	}
	anchor.Set(2)
	tt.Frame()
	tt.Frame()
	// 全部锚点非有限 → 回退默认 {120,300}，不能 panic / 不产生非有限高度。
	anchor2 := ui.NewSignal(0)
	tt2 := ui.NewTester(func() {
		FloatingPanel(anchor2, func() { ui.Text("回退面板") },
			FloatingPanelAnchors([]float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))}),
			FloatingPanelInertiaFactor(float32(math.Inf(1))),
		)
	}, 390, 500)
	tt2.Frame()
	tt2.Frame()
	if _, ok := tt2.Find("回退面板"); !ok {
		t.Fatal("全部锚点无效时应回退默认档位并显示内容")
	}

	// 保留原下标：中间锚点非有限时用相邻有效档占位，[150, NaN, 320] 的
	// anchor=2 必须仍映射到最高档 320（约 320 高的面板贴近宿主顶部），而不是
	// 清洗成 [150,320] 后错落到 0 档的 150。
	anchor3 := ui.NewSignal(2)
	tt3 := ui.NewTester(func() {
		FloatingPanel(anchor3, func() { ui.Text("映射面板") },
			FloatingPanelAnchors([]float32{150, float32(math.NaN()), 320}),
		)
	}, 390, 500)
	tt3.Frame()
	tt3.Frame()
	rm, ok := tt3.Find("映射面板")
	if !ok {
		t.Fatal("下标映射面板应显示内容")
	}
	if rm.Y > 260 {
		t.Fatalf("anchor=2 应映射最高锚点 320（面板顶部约 180），got Y=%.1f（疑似错落到 150）", rm.Y)
	}
	// 中间无效锚点以下标 1 访问时沿用前一个有效档 150（面板靠底）。
	anchor3.Set(1)
	tt3.Advance(1500 * time.Millisecond)
	tt3.Frame()
	tt3.Frame()
	if rm, ok = tt3.Find("映射面板"); !ok || rm.Y < 280 {
		t.Fatalf("anchor=1 应映射占位后的 150 档（面板靠底），got %+v ok=%v", rm, ok)
	}
	// 越界下标夹到最高档，而不是错落到最低档。
	anchor3.Set(9)
	tt3.Advance(1500 * time.Millisecond)
	tt3.Frame()
	tt3.Frame()
	if rm, ok = tt3.Find("映射面板"); !ok || rm.Y > 260 {
		t.Fatalf("越界 anchor=9 应夹到最高档 320，got %+v ok=%v", rm, ok)
	}
}

// ===== C2: Locale copy semantics =====

func TestLocaleSetAndCurrentDoNotAliasCaller(t *testing.T) {
	defer SetLocale(DefaultLocale())
	l := DefaultLocale()
	l.Ok = "OK-ONE"
	l.Cancel = "CANCEL-ONE"
	SetLocale(l)
	// 调用方之后修改自己的对象 / 切片，不影响已安装文案。
	l.Ok = "MUTATED"
	l.CalendarWeekdays[0] = "改"
	installed := CurrentLocale()
	if installed.Ok != "OK-ONE" || installed.Cancel != "CANCEL-ONE" {
		t.Fatalf("SetLocale 后调用方修改原对象影响了已安装文案：%+v", installed)
	}
	if installed.CalendarWeekdays[0] != "日" {
		t.Fatalf("SetLocale 未深拷贝 CalendarWeekdays：%v", installed.CalendarWeekdays)
	}
	if installed == l {
		t.Error("CurrentLocale 不应返回调用方传入的同一指针")
	}
	// 修改 CurrentLocale 返回值（含切片）不影响全局文案。
	installed.Ok = "MUTATED-RETURN"
	installed.CalendarWeekdays[0] = "改"
	again := CurrentLocale()
	if again.Ok != "OK-ONE" || again.CalendarWeekdays[0] != "日" {
		t.Fatalf("修改 CurrentLocale 返回值影响了全局文案：%+v weekdays=%v", again, again.CalendarWeekdays)
	}
	// 每次返回独立副本（切片地址不共享）。
	c1, c2 := CurrentLocale(), CurrentLocale()
	c1.CalendarWeekdays[1] = "改"
	if c2.CalendarWeekdays[1] != "一" {
		t.Fatalf("CurrentLocale 多次返回共享了 CalendarWeekdays 切片：%v", c2.CalendarWeekdays)
	}
	// 控件内部读取安装后的深拷贝值。
	tt := ui.NewTester(func() {
		Collapse(ui.NewSignal(-1), []CollapseItem{{Title: "面板"}})
	}, 240, 160)
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleButton, "面板"); !ok || info.Description != "展开" {
		t.Fatalf("控件应读取已安装文案：ok=%v info=%+v", ok, info)
	}
	// nil 恢复默认。
	SetLocale(nil)
	if got := CurrentLocale(); got.Ok != "确定" || got.CalendarWeekdays[0] != "日" {
		t.Errorf("SetLocale(nil) 应恢复默认文案：%+v", got)
	}
}

// ===== H5: Calendar Enter/Space on adjacent-month cell keeps focus =====

func TestCalendarEnterSpaceAdjacentMonthKeepsFocus(t *testing.T) {
	day := ui.NewSignal(time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC))
	tt := ui.NewTester(func() { Calendar(day) }, 390, 520)
	tt.Frame()
	tt.Frame()
	// 2026-12 的尾随相邻月格 2027-01-01：Enter 应切到 2027 年 1 月并保持焦点。
	if err := tt.Focus("2027-01-01"); err != nil {
		t.Fatalf("聚焦相邻月格 2027-01-01 失败: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()
	if y, m, d := day.Get().Date(); y != 2027 || m != 1 || d != 1 {
		t.Fatalf("Enter 应选中 2027-01-01：day=%v", day.Get())
	}
	if !tt.HasText("2027年1月") {
		t.Errorf("Enter 相邻月格后应切到 2027年1月：%q", tt.Texts())
	}
	info, ok := tt.AccessByRole(ui.RoleButton, "2027-01-01")
	if !ok || !info.Focused || !info.Selected {
		t.Fatalf("Enter 选中相邻月格后焦点/选中应留在 2027-01-01：ok=%v info=%+v", ok, info)
	}
	// 回到 2026-12，测试前导相邻月格 2026-11-29 的 Space。
	day.Set(time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC))
	tt.Frame()
	tt.Frame()
	if err := tt.Focus("2026-11-29"); err != nil {
		t.Fatalf("聚焦相邻月格 2026-11-29 失败: %v", err)
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	tt.Frame()
	if y, m, d := day.Get().Date(); y != 2026 || m != 11 || d != 29 {
		t.Fatalf("Space 应选中 2026-11-29：day=%v", day.Get())
	}
	if !tt.HasText("2026年11月") {
		t.Errorf("Space 相邻月格后应切到 2026年11月：%q", tt.Texts())
	}
	info, ok = tt.AccessByRole(ui.RoleButton, "2026-11-29")
	if !ok || !info.Focused || !info.Selected {
		t.Fatalf("Space 选中相邻月格后焦点/选中应留在 2026-11-29：ok=%v info=%+v", ok, info)
	}
}
