// 主题与 Token：Ant Design Mobile 全局 CSS 变量 → MobileToken → ui.Theme。
//
// MobileToken 是 antd-mobile v5.43.0 全局变量（theme-default.less / theme-dark.less）
// 的 Go 语义子集，字段名对齐 --adm-color-* / --adm-font-size-* / --adm-radius-*；
// 控件构建期经 tokenOf(c) 取回当前子树对应的 MobileToken。Token 真源在 preset.go
// （色值与度量），本文件定义类型、工厂与 ThemeOption。
package antmobile

import s "github.com/egoist/mygo/style"

// MobileToken 是 antd-mobile 语义 Token（docs/design/16 §5.1）。零值不可用，
// 请用 Light / Dark 工厂创建。
type MobileToken struct {
	// Primary 品牌主色（--adm-color-primary，亮 #1677ff / 暗 #3086ff）。
	Primary s.Color
	// Success / Warning / Danger 语义色。
	Success s.Color
	Warning s.Color
	Danger  s.Color
	// Yellow / Orange / Wathet 辅助色（--adm-color-yellow / orange / wathet）。
	Yellow s.Color
	Orange s.Color
	Wathet s.Color

	// Text 主文本（#333 / 暗 #e6e6e6）；TextSecondary 次要文本（#666）。
	Text          s.Color
	TextSecondary s.Color
	// Weak 弱文本（#999）；Light 中性浅文本（#ccc）。
	Weak  s.Color
	Light s.Color
	// Border 描边（#eee / 暗 #2b2b2b）。
	Border s.Color
	// Background 页面背景（#fff / 暗 #1a1a1a）。
	Background s.Color
	// Box 灰底容器（#f5f5f5 / 暗 #0a0a0a）。
	Box s.Color
	// FillContent 填充色（--adm-color-fill-content，即 Box）。
	FillContent s.Color
	// TextLightSolid 深底上的浅色文字（#fff）；TextDarkSolid 浅底上的深色文字（#000）。
	TextLightSolid s.Color
	TextDarkSolid  s.Color
	// Highlight 强调色（--adm-color-highlight，默认即 Danger）。
	Highlight s.Color

	// 字号 10 档：FontSize1=9px … FontSize10=18px（--adm-font-size-1..10）。
	FontSize1  float32
	FontSize2  float32
	FontSize3  float32
	FontSize4  float32
	FontSize5  float32
	FontSize6  float32
	FontSize7  float32
	FontSize8  float32
	FontSize9  float32
	FontSize10 float32
	// FontSizeMain 主字号，默认取 FontSize5（13px）。
	FontSizeMain float32

	// 圆角 3 档：RadiusS=4 / RadiusM=8 / RadiusL=12。
	RadiusS float32
	RadiusM float32
	RadiusL float32

	// Font 字族；空串 = 系统字体（MyGo Theme.Font 同语义）。
	Font string
	// Spacing MyGo 留白单位。antd-mobile 无密度算法，固定 4（标准档），
	// 不提供紧凑密度（docs/design/16 §5.3）。
	Spacing float32

	// isDark 标记来自哪个工厂，桥接时选择 ui 基底主题。
	isDark bool
	// noFocusRing 静态渲染场景禁用焦点环（与 ant 同义）。
	noFocusRing bool
}

// ThemeOption 定制 MobileToken。命名沿用主题级选项约定（With* 前缀）。
type ThemeOption func(*MobileToken)

// WithPrimary 覆盖品牌主色。
func WithPrimary(c s.Color) ThemeOption { return func(t *MobileToken) { t.Primary = c } }

// WithFontSize 覆盖一档字号（1–10）。谨慎使用：antd-mobile 的控件高度
// 依赖字号档位（如 Button 由 17px 字号行高推出），整体改字号会破坏视觉。
func WithFontSize(k int, px float32) ThemeOption {
	return func(t *MobileToken) { t.setFontSize(k, px) }
}

// WithRadius 覆盖圆角档位（0=S、1=M、2=L）。
func WithRadius(level int, px float32) ThemeOption {
	return func(t *MobileToken) {
		switch level {
		case 0:
			t.RadiusS = px
		case 1:
			t.RadiusM = px
		case 2:
			t.RadiusL = px
		}
	}
}

// WithoutFocusRing 静态截图 / 录屏等无键盘交互场景禁用焦点环
// （antd-mobile 的焦点环只在键盘导航时出现）。
func WithoutFocusRing() ThemeOption { return func(t *MobileToken) { t.noFocusRing = true } }

// setFontSize 设置一档字号；FontSizeMain 恒等于第 5 档。
func (t *MobileToken) setFontSize(k int, px float32) {
	switch k {
	case 1:
		t.FontSize1 = px
	case 2:
		t.FontSize2 = px
	case 3:
		t.FontSize3 = px
	case 4:
		t.FontSize4 = px
	case 5:
		t.FontSize5 = px
		t.FontSizeMain = px
	case 6:
		t.FontSize6 = px
	case 7:
		t.FontSize7 = px
	case 8:
		t.FontSize8 = px
	case 9:
		t.FontSize9 = px
	case 10:
		t.FontSize10 = px
	}
}

// FontSize 返回第 k 档字号（1–10；0 或越界返回主字号）。
func (t *MobileToken) FontSize(k int) float32 {
	switch k {
	case 1:
		return t.FontSize1
	case 2:
		return t.FontSize2
	case 3:
		return t.FontSize3
	case 4:
		return t.FontSize4
	case 5:
		return t.FontSize5
	case 6:
		return t.FontSize6
	case 7:
		return t.FontSize7
	case 8:
		return t.FontSize8
	case 9:
		return t.FontSize9
	case 10:
		return t.FontSize10
	}
	return t.FontSizeMain
}

// Space 把留白倍数换算为 DIP（与 ui.Theme.Space 同语义）。
func (t *MobileToken) Space(n float32) float32 { return t.Spacing * n }

// Light 返回 antd-mobile 亮色主题（theme-default.less）。
func Light(opts ...ThemeOption) *MobileToken {
	t := &MobileToken{
		Primary:        s.Hex("#1677ff"),
		Success:        s.Hex("#00b578"),
		Warning:        s.Hex("#ff8f1f"),
		Danger:         s.Hex("#ff3141"),
		Yellow:         s.Hex("#ff9f18"),
		Orange:         s.Hex("#ff6430"),
		Wathet:         s.Hex("#e7f1ff"),
		Text:           s.Hex("#333333"),
		TextSecondary:  s.Hex("#666666"),
		Weak:           s.Hex("#999999"),
		Light:          s.Hex("#cccccc"),
		Border:         s.Hex("#eeeeee"),
		Background:     s.Hex("#ffffff"),
		Box:            s.Hex("#f5f5f5"),
		FillContent:    s.Hex("#f5f5f5"),
		TextLightSolid: s.Hex("#ffffff"),
		TextDarkSolid:  s.Hex("#000000"),
		Highlight:      s.Hex("#ff3141"),
		FontSize1:      9,
		FontSize2:      10,
		FontSize3:      11,
		FontSize4:      12,
		FontSize5:      13,
		FontSize6:      14,
		FontSize7:      15,
		FontSize8:      16,
		FontSize9:      17,
		FontSize10:     18,
		FontSizeMain:   13,
		RadiusS:        4,
		RadiusM:        8,
		RadiusL:        12,
		Spacing:        4,
	}
	applyTheme(t, opts)
	return t
}

// Dark 返回 antd-mobile 暗色主题（theme-dark.less）。antd-mobile 官方标注
// 深色模式为实验性。
func Dark(opts ...ThemeOption) *MobileToken {
	t := &MobileToken{
		Primary:        s.Hex("#3086ff"),
		Success:        s.Hex("#34b368"),
		Warning:        s.Hex("#ffa930"),
		Danger:         s.Hex("#ff4a58"),
		Yellow:         s.Hex("#ffa930"),
		Orange:         s.Hex("#e65a2b"),
		Wathet:         s.Hex("#0d2543"),
		Text:           s.Hex("#e6e6e6"),
		TextSecondary:  s.Hex("#b3b3b3"),
		Weak:           s.Hex("#808080"),
		Light:          s.Hex("#4d4d4d"),
		Border:         s.Hex("#2b2b2b"),
		Background:     s.Hex("#1a1a1a"),
		Box:            s.Hex("#0a0a0a"),
		FillContent:    s.Hex("#0a0a0a"),
		TextLightSolid: s.Hex("#ffffff"),
		TextDarkSolid:  s.Hex("#000000"),
		Highlight:      s.Hex("#ff4a58"),
		FontSize1:      9,
		FontSize2:      10,
		FontSize3:      11,
		FontSize4:      12,
		FontSize5:      13,
		FontSize6:      14,
		FontSize7:      15,
		FontSize8:      16,
		FontSize9:      17,
		FontSize10:     18,
		FontSizeMain:   13,
		RadiusS:        4,
		RadiusM:        8,
		RadiusL:        12,
		Spacing:        4,
		isDark:         true,
	}
	applyTheme(t, opts)
	return t
}

func applyTheme(t *MobileToken, opts []ThemeOption) {
	for _, o := range opts {
		if o != nil {
			o(t)
		}
	}
}
