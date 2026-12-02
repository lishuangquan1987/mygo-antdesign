package widgets

import (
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

// titleSize 各级标题字号（相对基准字号的倍数，对齐 antd 38/29/24/20/16px ÷ 14px）。
func titleSize(level TitleLevel) float32 {
	switch level {
	case H2:
		return 2.07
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

// Title 标题（antd Typography.Title）。字重 600，颜色为主文本：
//
//	ant.Title(c, "表单配置", ant.H3)
func Title(c *ui.Context, s string, level TitleLevel) ui.Element {
	t := c.Theme()
	return ui.Text(c, s).FontSize(internal.Rem(t, titleSize(level))).FontWeight(600).TextColor(t.Text)
}

// TextOption 定制 Paragraph 的文本样式。
type TextOption func(*paraConfig)

type paraConfig struct {
	secondary bool
	delete    bool
	strong    bool
	underline bool
	italic    bool
	marked    bool
}

// Secondary 次要文本色（antd type="secondary"）。
func Secondary() TextOption { return func(c *paraConfig) { c.secondary = true } }

// Delete 删除线（antd delete）。
func Delete() TextOption { return func(c *paraConfig) { c.delete = true } }

// Strong 加粗（antd strong）。
func Strong() TextOption { return func(c *paraConfig) { c.strong = true } }

// Underline 下划线（antd underline）。
func Underline() TextOption { return func(c *paraConfig) { c.underline = true } }

// Italic 斜体（antd italic）。
func Italic() TextOption { return func(c *paraConfig) { c.italic = true } }

// Marked 高亮背景（antd mark）。
func Marked() TextOption { return func(c *paraConfig) { c.marked = true } }

// Paragraph 正文段落（antd Typography.Paragraph）。默认主文本色：
//
//	ant.Paragraph(c, "说明文字", ant.Secondary())
func Paragraph(c *ui.Context, s string, opts ...TextOption) ui.Element {
	cfg := &paraConfig{}
	for _, o := range opts {
		o(cfg)
	}
	t := c.Theme()

	build := func() ui.Element {
		el := ui.Text(c, s).TextColor(t.Text)
		if cfg.secondary {
			el.TextColor(t.TextMuted)
		}
		if cfg.strong {
			el.FontWeight(600)
		}
		if cfg.underline {
			el.Underline()
		}
		if cfg.italic {
			el.Italic()
		}
		if cfg.delete {
			el.Strikethrough()
		}
		if cfg.marked {
			// antd <mark> 高亮是金黄色底（亮色近 #ffe58f，暗色为低透明度
			// 暗金）：用主题 Warning 色叠透明度，两个主题下都有足够对比度。
			el.Background(t.Warning.Alpha(0.24)).Padding(0, t.Space(1))
		}
		return el
	}
	if cfg.marked {
		// mark 高亮只包裹文字（antd <mark> 行内样式）：块级 Text 会撑满
		// 交叉轴，背景随之拉满整行，用 Row 收敛到内容宽度。
		row := ui.Row(c)
		row.Children(func() { build() })
		return row
	}
	return build()
}

// Code 行内代码（antd Typography.Text code）：容器底色调、描边、小字号。
// 纵向内边距与横向对称：不加纵向 padding 时字形降部（g/y/p）会压到 1px
// 下描边上，看起来像文字被裁掉一截。
func Code(c *ui.Context, s string) ui.Element {
	t := c.Theme()
	return ui.Text(c, s).
		FontSize(internal.FontText(t, 0.86)).
		TextColor(t.Text).
		Background(internal.LayoutBg(t).Mix(t.Text, 0.06)).
		Border(1, t.Border).
		Radius(t.Radius*0.6).
		Padding(t.Space(0.5), t.Space(1))
}

// TextMuted 次要说明文本的便捷别名（等价 Paragraph + Secondary）。
func TextMuted(c *ui.Context, s string) ui.Element {
	return Paragraph(c, s, Secondary())
}
