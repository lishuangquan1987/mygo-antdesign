package ant

import (
	"runtime"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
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

// titleLineHeight 各级标题行高，对齐 antd 6.7.2 的 lineHeightHeading1–5：
// 46 / 38 / 32 / 28 / 24px ÷ 对应字号 38 / 30 / 24 / 20 / 16px，即
// 1.21053 / 1.26667 / 1.33333 / 1.4 / 1.5。antd 的值来自
// (fontSizeHeadingN + 8) / fontSizeHeadingN（theme/themes/shared/genFontSizes.js），
// 不是 1.4 一档到底；H2 的行盒是 38px（字号 30），不是 30×1.4=42。
func titleLineHeight(level TitleLevel) float32 {
	switch level {
	case H1:
		return 46.0 / 38.0
	case H2:
		return 38.0 / 30.0
	case H3:
		return 32.0 / 24.0
	case H4:
		return 28.0 / 20.0
	default: // H5
		return 24.0 / 16.0
	}
}

// bodyLineHeight 正文行高（antd lineHeight = 1.5715，14px 字号对应 22px）。
const bodyLineHeight = 1.5715

// Title 标题（antd Typography.Title）。字重 600（fontWeightStrong），颜色为主文本；
// 下间距 0.5em 由调用方的布局间距决定。文本属性与 Paragraph 共用
// TypographyOption（语义色 / 复制 / 省略等，antd 的 Title 同样继承 Text 的属性）：
//
//	ant.Title("表单配置", ant.H3)
//	ant.Title("发布说明", ant.H4, ant.TextCopyable())
//	ant.Title("很长的一级标题…", ant.H1, ant.TextEllipsis(1))
func Title(text string, level TitleLevel, opts ...TypographyOption) ui.Element {
	c := ui.Current()
	cfg := &paraConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	return typographyBox(text, cfg, internal.Rem(t, titleSize(level)), titleLineHeight(level), 600)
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

// TextMarked 高亮背景（antd mark：@ant-design/colors 的 gold[2] = #ffe58f；
// 暗色下沿用 colorWarningBgHover 保证与浅色正文的对比度，见 markBackground）。
func TextMarked() TypographyOption { return func(c *paraConfig) { c.marked = true } }

// TextCopyable 在文本末尾显示复制按钮（antd operationUnit 的链接色：常显
// colorLink、悬停 colorLinkHover、按下 colorLinkActive），点击把文案（或
// TextCopyContent 指定的内容）写入剪贴板，3 秒内图标变为对勾并以提示
// 「复制成功」反馈（antd copyable）。
func TextCopyable() TypographyOption { return func(c *paraConfig) { c.copyable = true } }

// TextCopyContent 指定复制到剪贴板的内容（默认复制文案本身，antd copyable.text）。
func TextCopyContent(text string) TypographyOption { return func(c *paraConfig) { c.copyText = text } }

// TextEllipsis 文本溢出省略（antd ellipsis.rows）：1 为单行省略，≥2 为最多显示
// rows 行后以「…」结尾。被实际截断时，悬停或键盘聚焦会以 Tooltip 显示完整
// 原文（antd ellipsis 默认的溢出提示；由 MyGo 的 TooltipTruncated 按布局是否
// 真的截断判断，未截断的短文本不会弹）。
func TextEllipsis(rows int) TypographyOption { return func(c *paraConfig) { c.ellipsis = rows } }

// Paragraph 正文段落 / 行内文本（antd Typography.Paragraph 与 Typography.Text 共用
// 同一组文本属性）：
//
//	ant.Paragraph("说明文字", ant.TextSecondary())
//	ant.Paragraph("订单号", ant.TextCopyable(), ant.TextCopyContent("202411260001"))
func Paragraph(text string, opts ...TypographyOption) ui.Element {
	cfg := &paraConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	return typographyBox(text, cfg, 0, bodyLineHeight, 0)
}

// typographyBox 按 antd Typography 的文本属性绘制 text。size / lineHeight / weight
// 为 0 时沿用主题默认（Paragraph）；Title 传入各级标题的字号、行高与 600 字重。
// 复制与 mark 需要外层容器，其余情况直接返回文本。
func typographyBox(text string, cfg *paraConfig, size, lineHeight float32, weight int) ui.Element {
	build := func() ui.Element { return typographyText(text, cfg, size, lineHeight, weight) }
	// cfg 在构建期已固定，这些分支只做一次选择（不随信号变化）。
	switch {
	case cfg.copyable:
		return withCopyAction(build, cfg, text)
	case cfg.marked:
		// mark 高亮只包裹文字（antd <mark> 行内样式）：块级 Text 会撑满
		// 交叉轴，背景随之拉满整行，用 Row 收敛到内容宽度。
		row := ui.Row()
		row.Children(func() { build() })
		return row
	}
	return build()
}

func typographyText(text string, cfg *paraConfig, size, lineHeight float32, weight int) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	attrs := []s.Attr{s.TextColor(textColorOf(t, cfg.typ))}
	// Title 用固定行高（DIP）：MyGo 的 LineHeight 不会低于字体的自然行高，
	// H1/H2 按 antd 的 1.2105 / 1.2667 比例会被钳到约 50.15 / 39.59px，达不到
	// antd 的 46 / 38px（固定行高可精确落到 46 / 38 / 32 / 28 / 24）。
	// Paragraph 仍用比例行高（正文 14px → 22px）。
	if size > 0 && lineHeight > 0 {
		attrs = append(attrs, s.FixedLineHeight(size*lineHeight))
	} else {
		attrs = append(attrs, s.LineHeight(lineHeight))
	}
	if size > 0 {
		attrs = append(attrs, s.FontSize(size))
	}
	if weight > 0 {
		attrs = append(attrs, s.FontWeight(weight))
	}
	if cfg.strong {
		attrs = append(attrs, s.FontWeight(600))
	}
	if cfg.underline {
		attrs = append(attrs, s.Underline(true))
	}
	if cfg.italic {
		attrs = append(attrs, s.Italic(true))
	}
	if cfg.delete {
		attrs = append(attrs, s.Strikethrough(true))
	}
	if cfg.marked {
		attrs = append(attrs, s.Background(markBackground(t)))
	}
	switch {
	case cfg.ellipsis == 1:
		attrs = append(attrs, s.SingleLine(true))
	case cfg.ellipsis >= 2:
		attrs = append(attrs, s.MaxLines(cfg.ellipsis))
	}
	el := ui.Text(text).Style(attrs...)
	if cfg.ellipsis > 0 {
		// 只挂 TooltipTruncated（不要再叠无条件的 Tooltip：那会让未截断文本
		// 也弹）。MyGo 仅在布局真的截断（单行超宽或 MaxLines 出「…」）时显示
		// 元素全文；文本节点本身始终保留全文，读屏无碍。
		el = el.TooltipTruncated()
	}
	return el
}

// markBackground 返回 antd <mark> 的高亮底色。antd 6.7.2 的 reset 样式硬编码
// @ant-design/colors 的 gold[2]（#ffe58f），亮暗同值；亮色取 warning 色板第三阶
// （BorderColor，#ffe58f）。暗色下若照搬 #ffe58f，0.85 的白色正文对比不足
// 1.5:1，故沿用 colorWarningBgHover（#443111，与正文约 9.4:1）：这是有意的
// 可读性偏差，由 TestMarkBackground 固化。
func markBackground(t *ui.Theme) s.Color {
	if t.Dark {
		return BgHoverColor(t, t.Warning)
	}
	return BorderColor(t, t.Warning)
}

// textColorOf 文本类型到主题色的映射：success / warning / danger 取语义色基色
// （antd colorXxxText = 色板 6），secondary 取 colorTextDescription，disabled 取
// colorTextDisabled。
func textColorOf(t *ui.Theme, typ TextKind) s.Color {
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

// withCopyAction 在文本后挂复制按钮（antd 的操作区：链接色三态，复制后 3 秒内
// 显示对勾与「复制成功」提示）。复制内容取 cfg.copyText，为空时复制文案本身。
// build 必须是构建闭包而非已建好的元素：MyGo 元素在创建时即挂到当前父节点，
// 在 row 之外创建文本会让文本与按钮成为兄弟节点（按钮掉到下一行行首）；闭包
// 保证文本在 row.Children 内创建、与按钮同行且在末尾。
//
// 颜色按 antd 6.7.2 的 operationUnit（colorLink / colorLinkHover / colorLinkActive）
// 与 getCopyableStyles（copy-success 常显及 hover 均 colorSuccess）映射。
func copyActionColors(t *ui.Theme, success bool) (base, hover, pressed s.Color) {
	if success {
		return t.Success, t.Success, t.Success
	}
	return t.Accent, HoverLightColor(t, t.Accent), ActiveColor(t, t.Accent)
}

// typographyActionMotion 对齐 antd 6.7.2 style/index.js:145-165 的 operationUnit：
// 复制/展开/编辑等 Typography 操作单元声明 `transition: all 300ms`
// （motionDurationSlow，未写 timing-function → CSS 默认 ease）。本库已实现的
// 操作单元是复制按钮（Copy / Check），hover 的 colorLink→colorLinkHover 需要
// 补间；copy-success 态三色均为 colorSuccess，hover 不改变颜色。
var typographyActionMotion = ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}

func withCopyAction(build func() ui.Element, cfg *paraConfig, text string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	row := ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center))
	// copied 驱动图标 / 提示在「复制」与「复制成功」两态间切换；until 记录本次
	// 反馈的截止时刻（普通局部变量，只在处理器与定时回调里读写）。
	copied := ui.NewSignal(false)
	var until time.Time
	var cancel func()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
	})
	row.Children(func() {
		// 文本不 Grow：antd 的复制图标是行内操作，紧跟文本末尾（margin-inline-start
		// 4px），撑满会把图标推到容器最右端、与文本相隔大半行。
		build()
		copyBtn := func(tip, svg string, base, hover, pressed s.Color) {
			Tooltip(tip, func() {
				btn := ui.ButtonBase().Style(
					s.Width(t.Space(4)),
					s.Height(t.Space(4)),
					s.Radius(t.Radius),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.TextColor(base),
					s.Hover(s.TextColor(hover)),
					s.Pressed(s.TextColor(pressed)),
					ui.Animate(&ui.Transition{Animation: typographyActionMotion, Colors: true}),
				).Label(tip)
				btn.Children(func() { Icon(svg, IconSizeDIP(t.Space(3.5))) })
				// 写入剪贴板并进入「复制成功」态；3 秒后恢复（期间再次点击会顺延）。
				btn.OnClick(func() {
					if cfg.copyText != "" {
						c.Clipboard().SetText(cfg.copyText)
					} else {
						c.Clipboard().SetText(text)
					}
					until = c.Now().Add(3 * time.Second)
					copied.Set(true)
					if cancel != nil {
						cancel()
					}
					cancel = c.After(3*time.Second, func() {
						if !c.Now().Before(until) {
							copied.Set(false)
						}
					})
				})
			})
		}
		ui.Show(copied, func() {
			base, hover, pressed := copyActionColors(t, true)
			copyBtn(loc().CopySuccess, Check, base, hover, pressed)
		}, func() {
			base, hover, pressed := copyActionColors(t, false)
			copyBtn(loc().Copy, Copy, base, hover, pressed)
		})
	})
	return row
}

// Keyboard 键盘按键样式（antd Text keyboard）：等宽小字、浅灰底、灰描边、
// 底边加粗一档。
//
//	ant.Paragraph("按"), ant.Keyboard("Esc"), ant.Paragraph("退出")
func Keyboard(text string) ui.Element {
	return kbdStyle(text)
}

// Code 行内代码（antd Typography.Text code）：等宽 85% 字号、浅灰底、灰描边、
// 3px 圆角；纵向内边距与横向对称，避免字形降部压到下描边。
func Code(text string) ui.Element {
	return codeStyle(text)
}

// CodeBlock 代码块（antd Typography 的 pre 样式）：等宽多行文本、浅灰底、
// 灰描边、3px 圆角，自动换行。行高沿用正文 1.5715，内边距 0.4em / 0.6em
// （14px 基准 ≈ 6 / 8px，经 t.Space 随密度缩放；antd pre 的 padding 是
// `0.4em 0.6em`，行高 token.lineHeight）。
//
//	ant.CodeBlock("ant.Apply(ant.Light())\nant.Button(\"保存\")")
func CodeBlock(src string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Text(src).Style(
		s.FontSize(t.FontSize),
		s.Font(codeFont),
		s.TextColor(s.Palette.Text),
		s.LineHeight(bodyLineHeight),
		s.Background(internal.CodeBg),
		s.BorderWidth(1),
		s.BorderColor(internal.CodeBorder),
		s.Radius(t.Space(0.75)),
		s.Padding(t.Space(1.5), t.Space(2)),
		s.Width(s.Fill),
	)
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
func codeStyle(text string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Text(text).Style(
		s.FontSize(internal.FontText(t, 0.85)),
		s.Font(codeFont),
		s.TextColor(s.Palette.Text),
		s.Background(internal.CodeBg),
		s.BorderWidth(1),
		s.BorderColor(internal.CodeBorder),
		s.Radius(t.Space(0.75)),
		s.Padding(t.Space(0.5), t.Space(1)),
	)
}

func kbdStyle(text string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Text(text).Style(
		s.FontSize(internal.FontText(t, 0.9)),
		s.Font(codeFont),
		s.TextColor(s.Palette.Text),
		s.Background(internal.KeyboardBg),
		// antd kbd: borderBottomWidth 2（四边 1px + 底边 2px）——键帽的低边更重。
		s.BorderWidth(1, 1, 2, 1),
		s.BorderColor(internal.CodeBorder),
		s.Radius(t.Space(0.75)),
		s.Padding(t.Space(0.5), t.Space(1)),
	)
}

// TextMuted 次要说明文本的便捷别名（等价 Paragraph + TextSecondary）。
func TextMuted(text string) ui.Element {
	return Paragraph(text, TextSecondary())
}
