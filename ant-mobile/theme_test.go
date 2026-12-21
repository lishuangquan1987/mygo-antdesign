package antmobile

import (
	"testing"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Light / Dark / WithPrimary / WithFontSize / WithRadius 单元测试（M0 退出标准）。
func TestLightDefaults(t *testing.T) {
	tok := Light()
	if tok.Primary != s.Hex("#1677ff") {
		t.Errorf("Light Primary = %v, want antd-mobile 亮色主色 #1677ff", tok.Primary)
	}
	if tok.FontSizeMain != 13 || tok.FontSize5 != 13 {
		t.Errorf("Light 主字号 = %v/%v, want 13", tok.FontSizeMain, tok.FontSize5)
	}
	if tok.FontSize1 != 9 || tok.FontSize10 != 18 {
		t.Errorf("Light 字号档 = %v..%v, want 9..18", tok.FontSize1, tok.FontSize10)
	}
	if tok.RadiusS != 4 || tok.RadiusM != 8 || tok.RadiusL != 12 {
		t.Errorf("Light 圆角 = %v/%v/%v, want 4/8/12", tok.RadiusS, tok.RadiusM, tok.RadiusL)
	}
	if tok.isDark {
		t.Error("Light 不应标记 isDark")
	}
}

func TestDarkDefaults(t *testing.T) {
	tok := Dark()
	if tok.Primary != s.Hex("#3086ff") {
		t.Errorf("Dark Primary = %v, want #3086ff", tok.Primary)
	}
	if tok.Background != s.Hex("#1a1a1a") || tok.Box != s.Hex("#0a0a0a") {
		t.Errorf("Dark Background/Box = %v/%v, want #1a1a1a/#0a0a0a", tok.Background, tok.Box)
	}
	if !tok.isDark {
		t.Error("Dark 应标记 isDark")
	}
}

func TestThemeOptions(t *testing.T) {
	tok := Light(WithPrimary(s.Hex("#00b578")), WithFontSize(5, 15), WithRadius(1, 10), WithoutFocusRing())
	if tok.Primary != s.Hex("#00b578") {
		t.Errorf("WithPrimary 未生效: %v", tok.Primary)
	}
	if tok.FontSize5 != 15 || tok.FontSizeMain != 15 {
		t.Errorf("WithFontSize(5,15) 未同步 FontSizeMain: %v/%v", tok.FontSize5, tok.FontSizeMain)
	}
	if tok.RadiusM != 10 {
		t.Errorf("WithRadius(1,10) 未生效: %v", tok.RadiusM)
	}
	if !tok.noFocusRing {
		t.Error("WithoutFocusRing 未生效")
	}
	// FontSize 方法与档位一致。
	if got := tok.FontSize(5); got != 15 {
		t.Errorf("FontSize(5) = %v, want 15", got)
	}
	if got := tok.FontSize(0); got != tok.FontSizeMain {
		t.Errorf("FontSize(0) 应返回主字号，got %v", got)
	}
}

func TestNilThemeOptionsSkipped(t *testing.T) {
	tok := Light(nil)
	if tok.Primary != s.Hex("#1677ff") {
		t.Errorf("nil 选项应被跳过: %v", tok.Primary)
	}
}

func TestToThemeBridges(t *testing.T) {
	tok := Light()
	th := tok.toTheme()
	if th.Accent != tok.Primary {
		t.Errorf("Accent = %v, want Primary %v", th.Accent, tok.Primary)
	}
	if th.Danger != tok.Danger || th.Success != tok.Success || th.Warning != tok.Warning {
		t.Error("语义色未桥接")
	}
	if th.Text != tok.Text || th.TextMuted != tok.TextSecondary {
		t.Error("文本色未桥接")
	}
	if th.Background != tok.Background || th.Border != tok.Border {
		t.Error("背景 / 描边未桥接")
	}
	if th.Radius != tok.RadiusM || th.FontSize != tok.FontSizeMain || th.Spacing != tok.Spacing {
		t.Errorf("度量未桥接: %v/%v/%v", th.Radius, th.FontSize, th.Spacing)
	}
	// WithAccent 派生：hover / pressed 应与主色成套（非零）。
	if th.AccentHover == (s.Color{}) || th.AccentPressed == (s.Color{}) {
		t.Error("WithAccent 未派生交互色阶")
	}
	if tok.noFocusRing && th.Focus != s.Transparent {
		t.Error("noFocusRing 应把焦点环设为透明")
	}
}

func TestToThemeDark(t *testing.T) {
	tok := Dark()
	th := tok.toTheme()
	if !th.Dark {
		t.Error("暗色 token 应桥接为 Dark ui.Theme")
	}
	if th.Inverse != tok.TextLightSolid {
		t.Errorf("暗色 Inverse 应为 TextLightSolid，got %v", th.Inverse)
	}
}

// Token 注册表：build 后可按 ui.Theme 指针取回；不同 token 各自登记。
func TestTokenRegistry(t *testing.T) {
	tok := Light()
	th := tok.build()
	got := tokenOfTh[weak.Make(th)]
	if got != tok {
		t.Fatal("build 后未登记 Token")
	}
}

// tokenOf 在未注册主题（纯 ui 主题）下会由 ui.Theme 合成 MobileToken；
// 亮暗、主色与文本色都应跟随该主题，而不是返回 nil。
func TestTokenOfUnregistered(t *testing.T) {
	view := func() {
		c := ui.Current()
		th := themeOf(c)
		got := tokenOf(c)
		if got == nil {
			t.Fatal("未注册 ui.Theme 应由 ui.Theme 合成 MobileToken，不再返回 nil")
		}
		if got.isDark != th.Dark {
			t.Errorf("合成 Token 的 isDark=%v, want 跟随 ui.Theme %v", got.isDark, th.Dark)
		}
		if got.Primary != th.Accent || got.Text != th.Text {
			t.Errorf("合成 Token 的主色/文本色未跟随 ui.Theme: primary=%v text=%v", got.Primary, got.Text)
		}
	}
	ui.NewTester(view, 200, 80).Frame()
}

func TestSpace(t *testing.T) {
	tok := Light()
	if got := tok.Space(2); got != 8 {
		t.Errorf("Space(2) = %v, want 8", got)
	}
}

// TestTokenOfSynthesizesFromUITheme 验证未走 Apply/Sub 的纯 ui 主题也会合成
// MobileToken：亮 / 暗语义色和度量跟随 ui.Theme，而不是退化成亮色预设。
func TestTokenOfSynthesizesFromUITheme(t *testing.T) {
	var dark, light *MobileToken
	var darkTheme, lightTheme *ui.Theme
	tt := ui.NewTester(func() {
		darkTheme = ui.DarkTheme()
		ui.Themed(darkTheme).Children(func() {
			dark = tokenOf(ui.Current())
		})
		lightTheme = ui.LightTheme()
		ui.Themed(lightTheme).Children(func() {
			light = tokenOf(ui.Current())
		})
	}, 300, 160)
	tt.Frame()
	if dark == nil || light == nil {
		t.Fatalf("纯 ui.Theme 下 tokenOf 不应返回 nil：dark=%v light=%v", dark, light)
	}
	if !dark.isDark || dark.Background != darkTheme.Surface || dark.Primary != darkTheme.Accent || dark.Text != darkTheme.Text {
		t.Errorf("暗色 ui.Theme 兜底 Token 未跟随主题：isDark=%v bg=%v accent=%v text=%v", dark.isDark, dark.Background, dark.Primary, dark.Text)
	}
	if light.isDark || light.Background != lightTheme.Surface || light.Primary != lightTheme.Accent {
		t.Errorf("亮色 ui.Theme 兜底 Token 未跟随主题：%+v", light)
	}
	// 语义色与度量也应来自主题。
	if dark.Success != darkTheme.Success || dark.Danger != darkTheme.Danger || dark.Border != darkTheme.Border {
		t.Errorf("暗色兜底语义色/边框未取自 ui.Theme")
	}
	if dark.Spacing != darkTheme.Spacing && darkTheme.Spacing > 0 {
		t.Errorf("暗色兜底 Spacing=%v, want %v", dark.Spacing, darkTheme.Spacing)
	}
}

// TestControlUsesDarkUIThemeFallback 用像素验证纯 ui.Theme 嵌入时 Card 不再
// 被亮色 fallbackToken 画成白底（此前 78 处 tok = fallbackToken 的系统性症状）。
func TestControlUsesDarkUIThemeFallback(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Themed(ui.DarkTheme()).Children(func() {
			Card(func() { ui.Text("card body") }, CardTitle("title"))
		})
	}, 300, 150)
	tt.Frame()
	img := tt.Image()
	if img == nil {
		t.Fatal("无渲染帧")
	}
	body, ok := tt.Find("card body")
	if !ok {
		t.Fatal("找不到 card body 文本")
	}
	// 采样正文文字右侧的空白处：旧实现 Card 背景走亮色 fallbackToken 时这里是
	// 白/浅灰，修复后是暗色 ui.Theme.Surface（#27272a）。
	px := img.RGBAAt(int(body.X+body.W+20), int(body.Center().Y))
	if px.R > 150 || px.G > 150 || px.B > 150 {
		t.Errorf("暗色 ui.Theme 下 Card 背景像素 = %v，仍是亮色兜底", px)
	}
}

// TestToThemeFont 验证 MobileToken.Font 真正写入 ui.Theme.Font（而不是被
// Windows 平台默认字族无条件覆盖）。
func TestToThemeFont(t *testing.T) {
	tok := Light()
	tok.Font = "Example Sans"
	if got := tok.toTheme().Font; got != "Example Sans" {
		t.Errorf("toTheme Font = %q, want 显式 MobileToken.Font 生效", got)
	}
}

// ui.Theme.Radius == 0 是合法的直角主题；tokenForTheme 不得把它改写成 8。
func TestTokenForThemeKeepsZeroRadius(t *testing.T) {
	th := ui.LightTheme()
	th.Radius = 0
	tok := tokenForTheme(th)
	if tok == nil {
		t.Fatal("tokenForTheme 不应返回 nil")
	}
	if tok.RadiusS != 0 || tok.RadiusM != 0 || tok.RadiusL != 0 {
		t.Errorf("Theme.Radius=0 应保留为零圆角，got S/M/L = %v/%v/%v",
			tok.RadiusS, tok.RadiusM, tok.RadiusL)
	}
	// 非零值仍按比例派生。
	th.Radius = 8
	tok = tokenForTheme(th)
	if tok.RadiusM != 8 || tok.RadiusS != 4 || tok.RadiusL != 12 {
		t.Errorf("Theme.Radius=8 应派生 S/M/L=4/8/12，got %v/%v/%v",
			tok.RadiusS, tok.RadiusM, tok.RadiusL)
	}
}
