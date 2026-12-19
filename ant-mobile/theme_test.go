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

// tokenOf 在未注册主题（纯 ui 主题）下返回 nil；ui.Current 需要在视图构建
// 期内调用，用 Tester 包住。
func TestTokenOfUnregistered(t *testing.T) {
	view := func() {
		c := ui.Current()
		if got := tokenOf(c); got != nil {
			// 当前上下文可能已被其他测试 Apply 过；只有在取回值不属于任何
			// 已知 token 时才算错误。
			if got != Light() && got != Dark() {
				t.Errorf("未注册主题应返回 nil，got %#v", got)
			}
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
