// Package typography 提供 Typography 控件的示例。
// 示例清单对齐 antd 6.7.2 Typography 文档：基本 / 标题组件 / 文本与超链接组件 /
// 可复制 / 省略号。
package typography

import (
	_ "embed"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
	samples "github.com/lishuangquan1987/mygo-antdesign/samples"
)

//go:embed demo.go
var demoSrc string

// Demo 返回 Typography 的示例集合。
func Demo() samples.WidgetDemo {
	return samples.WidgetDemo{
		Name:     "Typography",
		Package:  "ant",
		Category: samples.CatGeneral,
		Summary:  "排版：五级标题、文本类型与装饰、行内代码 / 键盘样式、可复制、省略号。",
		Samples: []samples.Sample{
			{
				Title:       "基本",
				Description: "文档样例：标题、段落与键盘样式混排。",
				Code:        samples.Extract(demoSrc, "basic"),
				View:        Basic,
				Page:        "Paragraph",
			},
			{
				Title:       "标题组件",
				Description: "H1–H5 五级标题：字号 38 / 30 / 24 / 20 / 16，字重 600，随基准字号缩放。",
				Code:        samples.Extract(demoSrc, "titles"),
				View:        Titles,
				Page:        "Title",
			},
			{
				Title:       "文本与超链接组件",
				Description: "内置不同样式的文本（类型 / 标记 / 代码 / 键盘 / 装饰）以及超链接。",
				Code:        samples.Extract(demoSrc, "texts"),
				View:        Texts,
				Page:        "Paragraph",
			},
			{
				Title:       "可复制",
				Description: "TextCopyable 在文本末尾提供复制按钮：悬停出现，点击复制并提示「复制成功」；TextCopyContent 可替换复制内容。",
				Code:        samples.Extract(demoSrc, "copyable"),
				View:        Copyable,
				Page:        "Paragraph",
			},
			{
				Title:       "省略号",
				Description: "TextEllipsis 限制显示行数：单行或多行溢出以「…」结尾。",
				Code:        samples.Extract(demoSrc, "ellipsis"),
				View:        EllipsisDemo,
				Page:        "Paragraph",
			},
			{
				Title:       "行内代码与代码块",
				Description: "Code 行内代码与 CodeBlock 代码块：等宽字体、浅灰底、灰描边。",
				Code:        samples.Extract(demoSrc, "code"),
				View:        CodeDemo,
				Page:        "Code",
			},
		},
	}
}

// sample:basic
func Basic(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(4))
	col.Children(func() {
		ant.Title(c, "介绍", ant.H2)
		ant.Paragraph(c, "蚂蚁的企业级产品是一个庞大且复杂的体系，这类产品不仅量级巨大且功能复杂，而且变动和并发频繁。")
		ant.Paragraph(c, "我们提供设计资源文件（Sketch 与 Axure），来帮助业务快速设计出高质量的产品原型。", ant.TextStrong())
		row := ui.Row(c).Gap(c.Theme().Space(1)).AlignItems(ui.Center)
		row.Children(func() {
			ant.Paragraph(c, "按")
			ant.Keyboard(c, "Esc")
			ant.Paragraph(c, "键退出编辑……")
		})
	})
}

// /sample

// sample:titles
func Titles(c *ui.Context) {
	// Gap(3)：对齐 antd 标题的 0.5em 下边距（16px 字号 → 8px；38px → 19px），
	// 各级标题之间比默认 1 单位更接近 antd 文档的疏密。
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(3))
	col.Children(func() {
		ant.Title(c, "h1. Ant Design", ant.H1)
		ant.Title(c, "h2. Ant Design", ant.H2)
		ant.Title(c, "h3. Ant Design", ant.H3)
		ant.Title(c, "h4. Ant Design", ant.H4)
		ant.Title(c, "h5. Ant Design", ant.H5)
		// 标题与 Paragraph 共用文本属性：可复制、可单行省略（antd Title 同样支持）。
		ant.Title(c, "可复制的标题", ant.H4, ant.TextCopyable())
		// 省略需要容器限宽：放进 240px 宽的列，标题按单行截断并显示省略号。
		narrow := ui.Column(c).Width(c.Theme().Space(60))
		narrow.Children(func() {
			ant.Title(c, "超出容器宽度时单行省略的长标题，用于演示 TextEllipsis", ant.H4, ant.TextEllipsis(1))
		})
	})
}

// /sample

// sample:texts
func Texts(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(1))
	col.Children(func() {
		ant.Paragraph(c, "Ant Design（默认）")
		ant.Paragraph(c, "Ant Design（次要）", ant.TextSecondary())
		// TextType 直接指定类型（antd Typography type），与上面的便捷选项等价。
		ant.Paragraph(c, "Ant Design（次要，TextType）", ant.TextType(ant.TextKindSecondary))
		ant.Paragraph(c, "Ant Design（成功）", ant.TextSuccess())
		ant.Paragraph(c, "Ant Design（警告）", ant.TextWarning())
		ant.Paragraph(c, "Ant Design（危险）", ant.TextDanger())
		ant.Paragraph(c, "Ant Design（禁用）", ant.TextDisabled())
		ant.Paragraph(c, "Ant Design（标记）", ant.TextMarked())
		row := ui.Row(c).Gap(c.Theme().Space(0.5)).AlignItems(ui.Center)
		row.Children(func() {
			ant.Paragraph(c, "Ant Design")
			ant.Code(c, "code")
		})
		row2 := ui.Row(c).Gap(c.Theme().Space(0.5)).AlignItems(ui.Center)
		row2.Children(func() {
			ant.Paragraph(c, "Ant Design")
			ant.Keyboard(c, "keyboard")
		})
		ant.Paragraph(c, "Ant Design（下划线）", ant.TextUnderline())
		ant.Paragraph(c, "Ant Design（删除线）", ant.TextDelete())
		ant.Paragraph(c, "Ant Design（加粗）", ant.TextStrong())
		ant.Paragraph(c, "Ant Design（斜体）", ant.TextItalic())
		ant.Link(c, "Ant Design（链接）", "https://ant.design")
	})
}

// /sample

// sample:copyable
func Copyable(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(1))
	col.Children(func() {
		ant.Paragraph(c, "这是一段可复制的文本。", ant.TextCopyable())
		ant.Paragraph(c, "订单号", ant.TextCopyable(), ant.TextCopyContent("202411260001"))
	})
}

// /sample

// sample:ellipsis
func EllipsisDemo(c *ui.Context) {
	long := "Ant Design, a design language for background applications, is refined by Ant UED Team. " +
		"Ant Design, a design language for background applications, is refined by Ant UED Team."
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(2))
	col.Children(func() {
		ant.Paragraph(c, long, ant.TextEllipsis(1))
		ant.Paragraph(c, long, ant.TextEllipsis(2))
		ant.Paragraph(c, long)
	})
}

// /sample

// sample:code
func CodeDemo(c *ui.Context) {
	t := c.Theme()
	col := ui.Column(c).FillWidth().Gap(t.Space(2))
	col.Children(func() {
		row := ui.Row(c).Gap(t.Space(1)).AlignItems(ui.Center)
		row.Children(func() {
			ant.Paragraph(c, "安装命令：")
			ant.Code(c, "go get github.com/lishuangquan1987/mygo-antdesign")
		})
		ant.CodeBlock(c, "ant.Apply(c, ant.Light())\nant.Button(c, \"保存\", ant.Primary())")
	})
}

// /sample
