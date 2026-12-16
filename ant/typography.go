package ant

import (
	"runtime"

	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// TitleLevel 标题级别，对齐 antd Typography.Title 的 level 1–5。
type TitleLevel int

const (
	H1 TitleLevel = iota + 1
	H2
	H3
	H4
	H5
)

// titleSize 各级标题字号（相对基准字号的倍数，对齐 antd fontSizeHeading1–5：
// 38 / 30 / 24 / 20 / 16 px ÷ 14px）。
func titleSize(level TitleLevel) float32 {
	switch level {
	case H2:
		return 2.14
	case H3:
		return 1.71
	case H4:
		return 1.43
	case H5:
		return 1.14
	default:
		return 2.71
	}
}

// titleLineHeight 各级标题行高（antd lineHeightHeading1–4 = 1.4，H5 = 1.5）。
func titleLineHeight(level TitleLevel) float32 {
	if level == H5 {
		return 1.5
	}
	return 1.4
}

// bodyLineHeight 正文行高（antd lineHeight = 1.5715，14px 字号对应 22px）。
const bodyLineHeight = 1.5715

// Title 标题（antd Typography.Title）。字重 600（fontWeightStrong），颜色为主文本；
// 下间距 0.5em 由调用方的布局间距决定。文本属性与 Paragraph 共用
// TypographyOption（语义色 / 复制 / 省略等，antd 的 Title 同样继承 Text 的属性）：
//
//	ant.Title(c, "表单配置", ant.H3)
//	ant.Title(c, "发布说明", ant.H4, ant.TextCopyable())
//	ant.Title(c, "很长的一级标题…", ant.H1, ant.TextEllipsis(1))
func Title(s string, level TitleLevel, opts ...TypographyOption) ui.Element {
	c := ui.Current()
	cfg := &paraConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	return typographyBox(s, cfg, internal.Rem(t, titleSize(level)), titleLineHeight(level), 600)
}

// TypographyOption 定制文本样式（antd Typography.Text 的属性）：Paragraph 与
// Title 共用（Title 只额外固定字号 / 行高 / 600 字重）。
type TypographyOption func(*paraConfig)

type paraConfig struct {
	typ       TextKind
	delete    bool
	strong    bool
	underline bool
	italic    bool
	marked    bool
	copyable  bool
	copyText  string // 复制到剪贴板的内容；空则复制文案本身
	ellipsis  int    // 省略行数：0 不省略，1 单行，≥2 多行截断
}

// TextKind 文本类型（antd Typography type）。
type TextKind string

const (
	TextKindDefault   TextKind = ""
	TextKindSecondary TextKind = "secondary"
	TextKindSuccess   TextKind = "success"
	TextKindWarning   TextKind = "warning"
	TextKindDanger    TextKind = "danger"
	TextKindDisabled  TextKind = "disabled"
)

// TextSecondary 次要文本色（antd type="secondary"，colorTextDescription 0.45）。
// 注意与 AntToken 的同名字段不同：token.TextSecondary 是 colorTextSecondary
// （0.65），本选项是更浅的 description 色（与 TextMuted 控件同色）。
func TextSecondary() TypographyOption { return func(c *paraConfig) { c.typ = TextKindSecondary } }

// TextType 设置文本类型：secondary / success / warning / danger / disabled。
func TextType(typ TextKind) TypographyOption { return func(c *paraConfig) { c.typ = typ } }

// TextSuccess 成功色文本（antd type="success"）。
func TextSuccess() TypographyOption { return TextType(TextKindSuccess) }

// TextWarning 警告色文本（antd type="warning"）。
func TextWarning() TypographyOption { return TextType(TextKindWarning) }

// TextDanger 危险色文本（antd type="danger"）。
func TextDanger() TypographyOption { return TextType(TextKindDanger) }

// TextDisabled 禁用文本（antd disabled，colorTextDisabled 0.25）。
func TextDisabled() TypographyOption { return func(c *paraConfig) { c.typ = TextKindDisabled } }

// TextDelete 删除线（antd delete）。
func TextDelete() TypographyOption { return func(c *paraConfig) { c.delete = true } }

// TextStrong 加粗（antd strong，字重 600）。
func TextStrong() TypographyOption { return func(c *paraConfig) { c.strong = true } }

// TextUnderline 下划线（antd underline）。
func TextUnderline() TypographyOption { return func(c *paraConfig) { c.underline = true } }

// TextItalic 斜体（antd italic）。
func TextItalic() TypographyOption { return func(c *paraConfig) { c.italic = true } }

// TextMarked 高亮背景（antd mark，底色 gold-2）。
func TextMarked() TypographyOption { return func(c *paraConfig) { c.marked = true } }

// TextCopyable 在文本末尾显示复制按钮（常显的次要色图标，悬停加深），点击把
// 文案（或 TextCopyContent 指定的内容）写入剪贴板，3 秒内图标变为对勾并以提示
// 「复制成功」反馈（antd copyable）。
func TextCopyable() TypographyOption { return func(c *paraConfig) { c.copyable = true } }

// TextCopyContent 指定复制到剪贴板的内容（默认复制文案本身，antd copyable.text）。
func TextCopyContent(s string) TypographyOption { return func(c *paraConfig) { c.copyText = s } }

// TextEllipsis 文本溢出省略（antd ellipsis.rows）：1 为单行省略，≥2 为最多显示
// rows 行后以「…」结尾。
func TextEllipsis(rows int) TypographyOption { return func(c *paraConfig) { c.ellipsis = rows } }

// Paragraph 正文段落 / 行内文本（antd Typography.Paragraph 与 Typography.Text 共用
// 同一组文本属性）：
//
//	ant.Paragraph(c, "说明文字", ant.TextSecondary())
//	ant.Paragraph(c, "订单号", ant.TextCopyable(), ant.TextCopyContent("202411260001"))
func Paragraph(s string, opts ...TypographyOption) ui.Element {
	cfg := &paraConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	return typographyBox(s, cfg, 0, bodyLineHeight, 0)
}

// typographyBox 按 antd Typography 的文本属性绘制 s。size / lineHeight / weight
// 为 0 时沿用主题默认（Paragraph）；Title 传入各级标题的字号、行高与 600 字重。
// 复制与 mark 需要外层容器，其余情况直接返回文本。
func typographyBox(s string, cfg *paraConfig, size, lineHeight float32, weight int) ui.Element {
	build := func() ui.Element { return typographyText(s, cfg, size, lineHeight, weight) }
	// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	switch {
	case cfg.copyable:
		return withCopyAction(build, cfg, s)
	case cfg.marked:
		// mark 高亮只包裹文字（antd <mark> 行内样式）：块级 Text 会撑满
		// 交叉轴，背景随之拉满整行，用 Row 收敛到内容宽度。
		row := ui.Row()
		row.Children(func() { build() })
		return row
	}
	return build()
}

func typographyText(s string, cfg *paraConfig, size, lineHeight float32, weight int) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .TextColor(textColorOf(t, cfg.typ)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	el := ui.Text(s).Style(style.TextColor(textColorOf(t, cfg.typ)), style.LineHeight(lineHeight))
	if size > 0 {
		// TODO(mygo 1.0): .FontSize is an attribute now: put s.FontSize(…) in the element's Style, given a signal or a function of the state
		el.FontSize(size)
	}
	if weight > 0 {
		// TODO(mygo 1.0): .FontWeight is an attribute now: put s.FontWeight(…) in the element's Style, given a signal or a function of the state
		el.FontWeight(weight)
	}
	if cfg.strong {
		// TODO(mygo 1.0): .FontWeight is an attribute now: put s.FontWeight(…) in the element's Style, given a signal or a function of the state
		el.FontWeight(600)
	}
	if cfg.underline {
		// TODO(mygo 1.0): .Underline is an attribute now: put s.Underline(true) in the element's Style, given a signal or a function of the state
		el.Underline()
	}
	if cfg.italic {
		// TODO(mygo 1.0): .Italic is an attribute now: put s.Italic(true) in the element's Style, given a signal or a function of the state
		el.Italic()
	}
	if cfg.delete {
		// TODO(mygo 1.0): .Strikethrough is an attribute now: put s.Strikethrough(true) in the element's Style, given a signal or a function of the state
		el.Strikethrough()
	}
	if cfg.marked {
		// antd <mark> 底色是色板 gold-2（亮色 #ffe58f），暗色取 colorWarningBgHover。
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		el.Background(BgHoverColor(t, style.Palette.Warning))
	}
	switch {
	case cfg.ellipsis == 1:
		// TODO(mygo 1.0): .SingleLine is an attribute now: put s.SingleLine(true) in the element's Style, given a signal or a function of the state
		el.SingleLine()
	case cfg.ellipsis >= 2:
		// TODO(mygo 1.0): .MaxLines is an attribute now: put s.MaxLines(…) in the element's Style, given a signal or a function of the state
		el.MaxLines(cfg.ellipsis)
	}
	return el
}

// textColorOf 文本类型到主题色的映射：success / warning / danger 取语义色基色
// （antd colorXxxText = 色板 6），secondary 取 colorTextDescription，disabled 取
// colorTextDisabled。
func textColorOf(t *ui.Theme, typ TextKind) style.Color {
	switch typ {
	case TextKindSecondary:
		return internal.TextTertiary(t)
	case TextKindSuccess:
		return t.Success
	case TextKindWarning:
		return t.Warning
	case TextKindDanger:
		return t.Danger
	case TextKindDisabled:
		return internal.TextDisabled(t)
	}
	return t.Text
}

// withCopyAction 在文本后挂复制按钮（antd 的操作区：默认隐藏、悬停文本时出现，
// 占位保持布局稳定）。复制内容取 cfg.copyText，为空时复制文案本身。
// build 必须是构建闭包而非已建好的元素：MyGo 元素在创建时即挂到当前父节点，
// 在 row 之外创建文本会让文本与按钮成为兄弟节点（按钮掉到下一行行首）；
// 闭包保证文本在 row.Children 内创建、与按钮同行且在末尾。
func withCopyAction(build func() ui.Element, cfg *paraConfig, s string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(style.Gap(t.Space(1)), style.Align(style.Center))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	copied := ui.Local(row, "ant.paragraph.copied", func() bool { return false })
	until := ui.Local(row, "ant.paragraph.copiedUntil", func() time.Time { return time.Time{} })
	if *copied && !c.Now().Before(*until) {
		*copied = false
	}
	if *copied {
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(time.Until(*until))
	}
	row.Children(func() {
		// 文本不 Grow：antd 的复制图标是行内操作，紧跟文本末尾（margin-inline-start
		// 4px），撑满会把图标推到容器最右端、与文本相隔大半行。
		build()
		tip := loc().Copy
		svg, color := Copy, internal.TextTertiary(t)
		if *copied {
			tip, svg, color = loc().CopySuccess, Check, style.Palette.Success
		}
		Tooltip(tip, func() {
			// TODO(mygo 1.0): .Size(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			btn := ui.ButtonBase().Style(style.Width(t.Space(4)), style.Height(t.Space(4)), style.Radius(t.Radius), style.Align(style.Center), style.Justify(style.Center)).
				Label(tip)
			// 图标常显、颜色 colorIcon（.45，已由 TextTertiary 给出）；悬停加深为
			// colorTextHeading。不再叠加 Opacity（.45 × .45 ≈ .2，几乎看不见）。
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if btn.Hovered() {
				color = style.Palette.Text
			}
			btn.Children(func() { Icon(svg, IconSizeDIP(t.Space(3.5)), IconColor(color)) })
			// TODO(mygo 1.0): this handler changes *copied, *until, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			btn.OnClick(func() {
				if cfg.copyText != "" {
					c.WriteClipboard(cfg.copyText)
				} else {
					c.WriteClipboard(s)
				}
				*copied = true
				*until = c.Now().Add(3 * time.Second)
			})
		})
	})
	return row
}

// Keyboard 键盘按键样式（antd Text keyboard）：等宽小字、浅灰底、灰描边、
// 底边加粗一档。
//
//	ant.Paragraph(c, "按"), ant.Keyboard(c, "Esc"), ant.Paragraph(c, "退出")
func Keyboard(s string) ui.Element {
	return kbdStyle(s)
}

// Code 行内代码（antd Typography.Text code）：等宽 85% 字号、浅灰底、灰描边、
// 3px 圆角；纵向内边距与横向对称，避免字形降部压到下描边。
func Code(s string) ui.Element {
	return codeStyle(s)
}

// CodeBlock 代码块（antd Typography 的 pre 样式）：等宽多行文本、浅灰底、
// 灰描边、3px 圆角，自动换行。
//
//	ant.CodeBlock(c, "ant.Apply(c, ant.Light())\nant.Button(c, \"保存\")")
func CodeBlock(src string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Radius(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Text(src).
		Style(style.FontSize(t.FontSize), style.Font(codeFont), style.TextColor(style.Palette.
			Text), style.LineHeight(1.5), style.Background(internal.CodeBg), style.BorderWidth(1), style.BorderColor(internal.CodeBorder), style.Radius(t.Space(0.75)), style.Padding(t.Space(1), t.Space(1.5)), style.Width(style.Fill))
}

// codeFont 等宽字族（antd fontFamilyCode）：Windows 优先 Consolas；
// macOS 优先 Menlo / SF Mono（Windows 清单在 macOS 上会直接落到
// monospace 默认，见 docs/09 字体栈说明）。
var codeFont = func() string {
	if runtime.GOOS == "darwin" {
		return "Menlo, 'SF Mono', Consolas, monospace"
	}
	return "Consolas, 'Courier New', monospace"
}()

// codeStyle / kbdStyle 是 antd typography 的重置样式（mixins.js getResetStyles），
// 数值为 antd 字面量：code 底 rgba(150,150,150,0.1)、kbd 底 rgba(150,150,150,0.06)，
// 描边 rgba(100,100,100,0.2)（kbd 底边 2px），圆角 3。
func codeStyle(s string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Radius(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Text(s).
		Style(style.FontSize(internal.FontText(t, 0.85)), style.Font(codeFont), style.TextColor(style.Palette.
			Text), style.Background(internal.CodeBg), style.BorderWidth(1), style.BorderColor(internal.CodeBorder), style.Radius(t.Space(0.75)), style.Padding(t.Space(0.5), t.Space(1)))
}

func kbdStyle(s string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Radius(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Text(s).
		Style(style.FontSize(internal.FontText(t, 0.9)), style.Font(codeFont), style.TextColor(style.Palette.
			Text), style.Background(internal.KeyboardBg), style.BorderWidth(1), style.BorderColor(internal.CodeBorder), style.Radius(t.Space(0.75)), style.Padding(t.Space(0.5), t.Space(1)))
}

// TextMuted 次要说明文本的便捷别名（等价 Paragraph + TextSecondary）。
func TextMuted(s string) ui.Element {
	return Paragraph(s, TextSecondary())
}
