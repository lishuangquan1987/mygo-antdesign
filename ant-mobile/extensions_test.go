package antmobile

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ButtonContent 支持仅图标 / 任意子内容按钮，且仍受 aria 名与点击回调约束。
func TestButtonContentIconOnly(t *testing.T) {
	clicked := 0
	view := func() {
		Button("",
			ButtonFill(FillNone), ButtonSize(SizeSmall),
			ButtonAriaLabel("删除条目"),
			ButtonContent(func() { Icon(IconDeleteOutline) }),
			ButtonOnClick(func() { clicked++ }),
		)
	}
	tt := ui.NewTester(view, 200, 80)
	tt.Frame()
	if err := tt.Click("删除条目"); err != nil {
		t.Fatalf("仅图标按钮应按 aria 名可点: %v", err)
	}
	if clicked != 1 {
		t.Fatalf("点击回调次数 = %d, want 1", clicked)
	}
}

// ButtonContent 与禁用态：禁用时点击被拦截。
func TestButtonContentDisabled(t *testing.T) {
	clicked := 0
	view := func() {
		Button("",
			ButtonDisabled(true), ButtonAriaLabel("禁用图标按钮"),
			ButtonContent(func() { Icon(IconDeleteOutline) }),
			ButtonOnClick(func() { clicked++ }),
		)
	}
	tt := ui.NewTester(view, 200, 80)
	tt.Frame()
	_ = tt.Click("禁用图标按钮")
	if clicked != 0 {
		t.Fatalf("禁用按钮不应触发回调，得到 %d 次", clicked)
	}
}

// TagAccent 自定义前景 / 底色 + 圆角 + 点击。
func TestTagAccent(t *testing.T) {
	clicked := false
	view := func() {
		Tag("主题标签", TagAccent(s.Hex("#1677ff"), s.Hex("#e6f4ff")), TagRound(true),
			TagOnClick(func() { clicked = true }))
	}
	tt := ui.NewTester(view, 200, 80)
	tt.Frame()
	if !tt.HasText("主题标签") {
		t.Fatal("TagAccent 标签文字应显示")
	}
	if err := tt.Click("主题标签"); err != nil {
		t.Fatalf("TagAccent 标签应可点击: %v", err)
	}
	if !clicked {
		t.Fatal("点击 TagAccent 应触发 TagOnClick")
	}
}

// AvatarBackground 必须对图标头像与文字头像都实际生效（不能只按 aria 定位）。
func TestAvatarBackground(t *testing.T) {
	view := func() {
		ui.Row().Style(s.Gap(12), s.Padding(8)).Children(func() {
			AvatarIcon(Icon(IconHeartOutline, IconColor(s.Hex("#1677ff"))), AvatarSizeDIP(42),
				AvatarRadiusDIP(8), AvatarBackground(s.Hex("#ff0000")), AvatarAriaLabel("主题头像"))
			AvatarText("A", AvatarSizeDIP(42), AvatarRadiusDIP(8),
				AvatarBackground(s.Hex("#00ff00")), AvatarAriaLabel("文字头像"))
		})
	}
	tt := ui.NewTester(view, 160, 90)
	tt.Frame()
	img := tt.Image()
	if img == nil {
		t.Fatal("无渲染帧")
	}
	cases := []struct {
		label string
		wantR uint8
		wantG uint8
	}{
		{"主题头像", 255, 0},
		{"文字头像", 0, 255},
	}
	for _, tc := range cases {
		r, ok := tt.Find(tc.label)
		if !ok {
			t.Fatalf("%s 应按 aria 名可定位", tc.label)
		}
		// 取头像左上内侧（避开居中的图标 / 文字与圆角边缘）。
		px := img.RGBAAt(int(r.X+8), int(r.Y+8))
		if tc.wantR > 200 && (px.R <= 200 || px.G >= 80 || px.B >= 80) {
			t.Errorf("%s 背景像素 = %v，期望红色底（AvatarBackground 未生效）", tc.label, px)
		}
		if tc.wantG > 200 && (px.G <= 200 || px.R >= 80 || px.B >= 80) {
			t.Errorf("%s 背景像素 = %v，期望绿色底（AvatarBackground 未生效）", tc.label, px)
		}
	}
}

// Card 本地扩展选项：底色 / 圆角 / 描边 / flush，文本照常可见并可点。
func TestCardExtensions(t *testing.T) {
	clicked := false
	view := func() {
		Card(func() {
			ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
				ui.Text("主色概览卡")
			})
		}, CardBackground(s.Hex("#1677ff")), CardRadiusDIP(20), CardFlush(true),
			CardAriaLabel("概览卡"), CardOnClick(func() { clicked = true }))
		Card(func() { ui.Text("描边卡片") }, CardBordered(true), CardRadiusDIP(16))
	}
	tt := ui.NewTester(view, 390, 300)
	tt.Frame()
	if !tt.HasText("主色概览卡") || !tt.HasText("描边卡片") {
		t.Fatal("Card 扩展选项渲染后文本应可见")
	}
	if err := tt.Click("概览卡"); err != nil {
		t.Fatalf("可点击 Card 应按 aria 可点: %v", err)
	}
	if !clicked {
		t.Fatal("CardOnClick 应触发")
	}
}

// CardFlush 只去掉外层 / 正文默认内边距；带标题或页脚的卡片仍应保留左右 12px，
// 不能贴到卡片边缘。
func TestCardFlushKeepsHeaderFooterPadding(t *testing.T) {
	view := func() {
		ui.Column().Style(s.Padding(12), s.Width(200)).Children(func() {
			Card(func() {
				ui.Text("flush 正文").Style(s.Padding(0))
			}, CardFlush(true), CardTitle("flush 标题"), CardFooter("flush 页脚"))
		})
	}
	tt := ui.NewTester(view, 260, 200)
	tt.Frame()
	for _, label := range []string{"flush 标题", "flush 页脚"} {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("找不到 %q", label)
		}
		// 外层 Column 内边距 12 + 卡片标题 / 页脚左右内边距 12 = 至少 24。
		if r.X < 23 {
			t.Errorf("%q X = %.1f，应保留卡片标题 / 页脚左右 12px 内边距（期望 >= 24）", label, r.X)
		}
	}
}

// DividerMarginDIP(0) 仍渲染分隔线，不遮挡前后文本。
func TestDividerMarginDIP(t *testing.T) {
	view := func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			ui.Text("上")
			Divider("", DividerMarginDIP(0))
			ui.Text("下")
		})
	}
	tt := ui.NewTester(view, 200, 120)
	tt.Frame()
	if !tt.HasText("上") || !tt.HasText("下") {
		t.Fatal("紧凑分隔线前后文本应可见")
	}
}

// Statistic + SectionHeader 本地扩展：文字可见，标题为 RoleHeading。
func TestStatisticAndSectionHeader(t *testing.T) {
	view := func() {
		ui.Column().Style(s.Padding(12), s.Gap(10)).Children(func() {
			SectionHeader("今日主题", SectionHeaderSubtitle("轻点打卡，记录今天的一小步"))
			Grid(3, func(i int) {
				labels := []string{"累计", "打卡", "日均"}
				values := []string{"135", "3", "19.29"}
				units := []string{"分钟", "次", "分钟"}
				Statistic(labels[i], values[i], units[i],
					StatisticBackground(s.Hex("#1677ff")), StatisticColor(s.Hex("#ffffff")),
					StatisticSecondaryColor(s.Hex("#e6f4ff")))
			}, 3, GridGap(2))
		})
	}
	tt := ui.NewTester(view, 390, 240)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleHeading, "今日主题"); !ok {
		t.Fatal("SectionHeader 标题应暴露 RoleHeading")
	}
	for _, want := range []string{"轻点打卡，记录今天的一小步", "累计", "19.29", "分钟"} {
		if !tt.HasText(want) {
			t.Errorf("Statistic / SectionHeader 缺少文本 %q", want)
		}
	}
}

// ColorSwatchPicker：点击色块更新选中索引并触发回调。
func TestColorSwatchPicker(t *testing.T) {
	selected := ui.NewSignal(0)
	got := -1
	view := func() {
		ColorSwatchPicker(selected, []ColorSwatch{
			{Color: s.Hex("#ec4899"), Label: "主题颜色：粉色"},
			{Color: s.Hex("#06b6d4"), Label: "主题颜色：青色"},
			{Color: s.Hex("#22c55e"), Label: "主题颜色：绿色"},
		}, ColorSwatchOnChange(func(i int) { got = i }))
	}
	tt := ui.NewTester(view, 390, 100)
	tt.Frame()
	if err := tt.Click("主题颜色：青色"); err != nil {
		t.Fatalf("色块应按朗读名可点: %v", err)
	}
	if selected.Peek() != 1 || got != 1 {
		t.Fatalf("点击青色后 selected=%d onChange=%d, want 1/1", selected.Peek(), got)
	}
}

// ColorSwatchPicker nil 信号契约。
func TestColorSwatchPickerNilSignal(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nil 信号应 panic")
		}
	}()
	view := func() { ColorSwatchPicker(nil, []ColorSwatch{{Label: "x"}}) }
	ui.NewTester(view, 200, 60).Frame()
}
