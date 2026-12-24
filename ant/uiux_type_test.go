package ant

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// TestTitleLineHeightsMatchAntd672 固化 antd 6.7.2 的 lineHeightHeading1–5：
// 行盒 46 / 38 / 32 / 28 / 24px，对应字号 38 / 30 / 24 / 20 / 16px，即
// (fontSize + 8) / fontSize（theme/themes/shared/genFontSizes.js）。
// 特别注意 H2 是 38/30 = 1.2667（行盒 38px），不是 1.4（42px）；H3 是
// 32/24 = 1.3333（32px），不是 1.4（33.6px）。
//
// 实测必须走 Tester：MyGo 的 s.LineHeight 不会低于字体自然行高，H1/H2 的
// 1.2105/1.2667 会被钳到约 50.15/39.59px；Title 改走 s.FixedLineHeight 才能
// 精确落到 antd 的 46/38px。
func TestTitleLineHeightsMatchAntd672(t *testing.T) {
	cases := []struct {
		level TitleLevel
		text  string
		size  float32
		ratio float32
		box   float32
	}{
		{H1, "一级标题", 38, 46.0 / 38.0, 46},
		{H2, "二级标题", 30, 38.0 / 30.0, 38},
		{H3, "三级标题", 24, 32.0 / 24.0, 32},
		{H4, "四级标题", 20, 28.0 / 20.0, 28},
		{H5, "五级标题", 16, 24.0 / 16.0, 24},
	}
	light := Light().toTheme()
	for _, c := range cases {
		if got := titleLineHeight(c.level); math.Abs(float64(got-c.ratio)) > 1e-5 {
			t.Errorf("titleLineHeight(%v) = %v, want %v", c.level, got, c.ratio)
		}
		if got := internal.Rem(light, titleSize(c.level)); got != c.size {
			t.Errorf("titleSize(%v) at fontSize 14 = %v px, want antd %v px", c.level, got, c.size)
		}
	}

	view := func() {
		Apply(Light())
		col := ui.Column().Style(s.Width(s.Fill))
		col.Children(func() {
			for _, c := range cases {
				Title(c.text, c.level)
			}
		})
	}
	tt := ui.NewTester(view, 600, 500)
	tt.Frame()
	for _, c := range cases {
		r, ok := tt.Find(c.text)
		if !ok {
			t.Fatalf("%s: 未找到标题文本", c.text)
		}
		if math.Abs(float64(r.H-c.box)) > 0.05 {
			t.Errorf("Title(%s) 行盒高度 = %.2fpx, want antd %.0fpx（字号 %.0f × %.5f）",
				c.text, r.H, c.box, c.size, c.ratio)
		}
	}
}

// TestMarkBackgroundMatchesAntdGold2 固化 <mark> 底色：antd 6.7.2 的 reset
// 样式硬编码 @ant-design/colors 的 gold[2] = #ffe58f（不是 gold-2 命名里的
// #fff1b8）。暗色保留我们自己的 #443111（warning-bg-hover），避免 #ffe58f
// 上 0.85 白字对比不足；这是有意的可读性偏差。
func TestMarkBackgroundMatchesAntdGold2(t *testing.T) {
	if got := markBackground(Light().toTheme()); got != s.Hex("#ffe58f") {
		t.Errorf("mark 亮色底 = %v, want #ffe58f（@ant-design/colors gold[2]）", got)
	}
	if got := markBackground(Dark().toTheme()); got != s.Hex("#443111") {
		t.Errorf("mark 暗色底 = %v, want #443111（有意保留的暗色可读性适配）", got)
	}
}

// TestCopyActionColorsFollowOperationUnit 固化 antd 6.7.2 的复制按钮色阶：
// operationUnit → colorLink / colorLinkHover / colorLinkActive（亮色
// #1677ff / #69b1ff / #0958d9）；copy-success 态按 getCopyableStyles 保持
// colorSuccess（含 hover）。与 ant.Link 的三态取同一组 helper。
func TestCopyActionColorsFollowOperationUnit(t *testing.T) {
	light := Light().toTheme()
	base, hover, pressed := copyActionColors(light, false)
	if base != s.Hex("#1677ff") || hover != s.Hex("#69b1ff") || pressed != s.Hex("#0958d9") {
		t.Errorf("复制按钮亮色三态 = %v/%v/%v, want #1677ff/#69b1ff/#0958d9", base, hover, pressed)
	}
	if b, h, p := copyActionColors(light, true); b != light.Success || h != light.Success || p != light.Success {
		t.Errorf("复制成功态三态 = %v/%v/%v, want 均 colorSuccess %v", b, h, p, light.Success)
	}

	dark := Dark().toTheme()
	db, dh, dp := copyActionColors(dark, false)
	wantHover, wantPressed := HoverLightColor(dark, dark.Accent), ActiveColor(dark, dark.Accent)
	if db != dark.Accent || dh != wantHover || dp != wantPressed {
		t.Errorf("复制按钮暗色三态 = %v/%v/%v, want %v/%v/%v（与 Link 同源）",
			db, dh, dp, dark.Accent, wantHover, wantPressed)
	}
}

// TestKeyboardBottomBorderIsTwoPixels 用渲染帧核对 kbd 的底边：antd 6.7.2 的
// reset 样式是四边 1px、底边 2px（mixins.js kbd borderBottomWidth: 2）。在
// 键帽右侧 padding 内取一列（避开字形），沿竖向数边框色的连续行：上边 1 行、
// 下边 2 行。若底边回到 1px，这里会得到 [1 1] 并失败。
func TestKeyboardBottomBorderIsTwoPixels(t *testing.T) {
	view := func() {
		Apply(Light())
		ui.Row().Style(s.Padding(16)).Children(func() {
			Keyboard("Esc")
		})
	}
	tt := ui.NewTester(view, 200, 80)
	tt.Frame()
	r, ok := tt.Find("Esc")
	if !ok {
		t.Fatal("未找到 kbd 文本 Esc")
	}
	img := tt.Image()
	if img == nil {
		t.Fatal("无渲染帧")
	}
	// 右侧 padding 为 4px；取距右边 6px 的列，不会碰到字形。
	x := int(r.X + r.W - 6)
	var runs []int
	cur := 0
	for y := int(r.Y); y <= int(r.Y+r.H); y++ {
		border := false
		if y < int(r.Y+r.H) {
			cr, cg, cb, _ := img.At(x, y).RGBA()
			rr, gg, bb := int(cr>>8), int(cg>>8), int(cb>>8)
			// 边框灰（约 219）明显深于键帽底（约 249），且为中性灰。
			border = rr == gg && gg == bb && rr < 240 && rr > 180
		}
		if border {
			cur++
		} else if cur > 0 {
			runs = append(runs, cur)
			cur = 0
		}
	}
	if len(runs) != 2 || runs[0] != 1 || runs[1] != 2 {
		t.Errorf("kbd 竖列边框像素行数 = %v, want [1 2]（上边 1px、下边 2px，antd borderBottomWidth: 2）", runs)
	}
}

// contrastRatio 计算两色（前景可能带 alpha，按不透明背景合成）的 WCAG 对比度。
func contrastRatio(fg, bg s.Color) float64 {
	a := float64(fg.A) / 255
	mix := func(f, b uint8) uint8 {
		return uint8(math.Round(float64(f)*a + float64(b)*(1-a)))
	}
	composite := s.RGB(mix(fg.R, bg.R), mix(fg.G, bg.G), mix(fg.B, bg.B))
	lin := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	lum := func(c s.Color) float64 {
		return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
	}
	l1, l2 := lum(composite), lum(bg)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

// TestHighContrastDerivedTextIsReadable 固化 HighContrast 预设对派生文字的
// 提升，同时确保 Light/Dark 的默认值保持不变：
//   - Typography 的 secondary（= TextTertiary）在 HighContrast 下取预设的
//     次要文字 #4d4d4d（8.45:1），而不是 0.45 黑的 3.36:1；
//   - 占位/禁用（TextQuaternary / PlaceholderColor / TextDisabled）从
//     0.25 黑（1.84:1）提到 ≥4.5:1。
//
// 边界：焦点环由 bridge.go 的 BorderColor(Accent) 派生（#91caff, 1.74:1），
// bridge 不在本轮改动范围——见 HighContrast 注释与 R1 报告 P1-02。
func TestHighContrastDerivedTextIsReadable(t *testing.T) {
	themeOf := func(tk *AntToken) *ui.Theme {
		var th *ui.Theme
		ui.NewTester(func() { Apply(tk); th = ui.Current().Theme() }, 20, 20).Frame()
		return th
	}
	hc := themeOf(HighContrast())
	if hc.Text != black {
		t.Fatalf("HighContrast 正文 = %v, want 不透明纯黑", hc.Text)
	}
	if got := textColorOf(hc, TextKindSecondary); got != s.Hex("#4d4d4d") {
		t.Errorf("HighContrast Typography secondary = %v, want #4d4d4d（预设次要文字）", got)
	}
	for _, c := range []struct {
		name string
		got  s.Color
	}{
		{"TextTertiary", internal.TextTertiary(hc)},
		{"TextQuaternary", internal.TextQuaternary(hc)},
		{"TextDisabled", internal.TextDisabled(hc)},
		{"PlaceholderColor", internal.PlaceholderColor(hc)},
	} {
		if r := contrastRatio(c.got, hc.Background); r < 4.5 {
			t.Errorf("HighContrast %s 对白底对比 %.2f:1 < 4.5:1（颜色 %v）", c.name, r, c.got)
		}
	}

	// 默认亮色不得被高对比分支影响（仍是 antd 的 0.45 / 0.25）。
	light := themeOf(Light())
	if got := internal.TextTertiary(light); got != s.RGB(0, 0, 0).Alpha(0.45) {
		t.Errorf("Light TextTertiary = %v, want 0.45 黑（默认值不应变化）", got)
	}
	if got := internal.TextQuaternary(light); got != s.RGB(0, 0, 0).Alpha(0.25) {
		t.Errorf("Light TextQuaternary = %v, want 0.25 黑（默认值不应变化）", got)
	}
	if got := internal.PlaceholderColor(light); got != s.RGB(0, 0, 0).Alpha(0.25) {
		t.Errorf("Light PlaceholderColor = %v, want 0.25 黑（默认值不应变化）", got)
	}

	// 暗色（白色叠层）也不得被误判为高对比。
	dark := themeOf(Dark())
	if got := internal.TextTertiary(dark); got != s.RGB(255, 255, 255).Alpha(0.45) {
		t.Errorf("Dark TextTertiary = %v, want 0.45 白（默认值不应变化）", got)
	}
	if got := internal.PlaceholderColor(dark); got != s.RGB(255, 255, 255).Alpha(0.25) {
		t.Errorf("Dark PlaceholderColor = %v, want 0.25 白（默认值不应变化）", got)
	}
}
