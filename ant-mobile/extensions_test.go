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

// AvatarBackground 构建冒烟：仍能按 aria 名定位。
func TestAvatarBackground(t *testing.T) {
	view := func() {
		AvatarIcon(Icon(IconHeartOutline, IconColor(s.Hex("#1677ff"))), AvatarSizeDIP(42),
			AvatarRadiusDIP(14), AvatarBackground(s.Hex("#e6f4ff")), AvatarAriaLabel("主题头像"))
	}
	tt := ui.NewTester(view, 100, 100)
	tt.Frame()
	if _, ok := tt.Find("主题头像"); !ok {
		t.Fatal("AvatarBackground 头像应按 aria 名可定位")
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
