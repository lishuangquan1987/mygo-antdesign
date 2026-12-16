// Package divider 提供 Divider 控件的示例。
// 示例清单对齐 antd 6.7.2 Divider 文档：水平分割线 / 带文字的分割线 / 间距大小 /
// 分割文字使用正文样式 / 垂直分割线 / 变体。
package divider

import (
	_ "embed"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
	samples "github.com/lishuangquan1987/mygo-antdesign/samples"
)

//go:embed demo.go
var demoSrc string

// Demo 返回 Divider 的示例集合。
func Demo() samples.WidgetDemo {
	return samples.WidgetDemo{
		Name:     "Divider",
		Package:  "ant",
		Category: samples.CatGeneral,
		Summary:  "分割线：水平 / 垂直、实线 / 虚线 / 点线、带文字（左 / 中 / 右）、三档间距。",
		Samples: []samples.Sample{
			{
				Title:       "水平分割线",
				Description: "默认为水平实线分割线，上下留白 24px；DividerDashed 切换为虚线。",
				Code:        samples.Extract(demoSrc, "horizontal"),
				View:        Horizontal,
			},
			{
				Title:       "带文字的分割线",
				Description: "分割线中带有文字，DividerTextLeft / DividerTextCenter / DividerTextRight 指定文字位置（antd titlePlacement）。",
				Code:        samples.Extract(demoSrc, "text"),
				View:        WithTextDemo,
			},
			{
				Title:       "设置分割线的间距大小",
				Description: "DividerSize 设置上下留白：Small 8 / Middle 16 / Large 24。",
				Code:        samples.Extract(demoSrc, "size"),
				View:        SizeDemo,
			},
			{
				Title:       "分割文字使用正文样式",
				Description: "DividerPlain 使分割文字为 14px 常规字重正文色，视觉更轻。",
				Code:        samples.Extract(demoSrc, "plain"),
				View:        PlainDemo,
			},
			{
				Title:       "垂直分割线",
				Description: "行内的垂直分割线，高 0.9em、左右各留白 8px。",
				Code:        samples.Extract(demoSrc, "vertical"),
				View:        Vertical,
			},
			{
				Title:       "变体",
				Description: "分割线默认为实线，可切换为虚线（dashed）或点线（dotted）。",
				Code:        samples.Extract(demoSrc, "variant"),
				View:        Variant,
			},
		},
	}
}

// sample:horizontal
func Horizontal() {
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		ant.Paragraph("Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed nonne merninisti licere mihi ista probare, quae sunt a te dicta? Refert tamen, quo modo.")
		ant.Divider()
		ant.Paragraph("Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed nonne merninisti licere mihi ista probare, quae sunt a te dicta? Refert tamen, quo modo.")
		ant.Divider(ant.DividerDashed())
		ant.Paragraph("Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed nonne merninisti licere mihi ista probare, quae sunt a te dicta? Refert tamen, quo modo.")
	})
}

// /sample

// sample:text
func WithTextDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		ant.Divider(ant.DividerText("居中文字（默认）"), ant.DividerTextCenter())
		ant.Paragraph("Lorem ipsum dolor sit amet, consectetur adipiscing elit.")
		ant.Divider(ant.DividerText("靠左文字"), ant.DividerTextLeft())
		ant.Paragraph("Lorem ipsum dolor sit amet, consectetur adipiscing elit.")
		ant.Divider(ant.DividerText("靠右文字"), ant.DividerTextRight())
		ant.Paragraph("Lorem ipsum dolor sit amet, consectetur adipiscing elit.")
	})
}

// /sample

// sample:size
func SizeDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		ant.Paragraph("小间距（上）")
		ant.Divider(ant.DividerSize(ant.Small))
		ant.Paragraph("中间距（上）")
		ant.Divider(ant.DividerSize(ant.Middle))
		ant.Paragraph("大间距（上，默认）")
		ant.Divider()
		ant.Paragraph("Lorem ipsum dolor sit amet.")
	})
}

// /sample

// sample:plain
func PlainDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		ant.Divider(ant.DividerText("正文样式"), ant.DividerPlain())
		ant.Paragraph("Lorem ipsum dolor sit amet, consectetur adipiscing elit.")
		ant.Divider(ant.DividerText("靠左正文"), ant.DividerTextLeft(), ant.DividerPlain())
		ant.Paragraph("Lorem ipsum dolor sit amet, consectetur adipiscing elit.")
		ant.Divider(ant.DividerText("靠右正文"), ant.DividerTextRight(), ant.DividerPlain())
		ant.Paragraph("Lorem ipsum dolor sit amet, consectetur adipiscing elit.")
	})
}

// /sample

// sample:vertical
func Vertical() {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center))
	row.Children(func() {
		ant.Button("新增", ant.ButtonText())
		ant.VerticalDivider()
		ant.Button("编辑", ant.ButtonText())
		ant.VerticalDivider(ant.DividerDashed())
		ant.Button("删除", ant.ButtonText(), ant.Danger())
	})
}

// /sample

// sample:variant
func Variant() {
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		ant.Divider(ant.DividerText("实线 Solid"))
		ant.Divider(ant.DividerText("点线 Dotted"), ant.DividerDotted())
		ant.Divider(ant.DividerText("虚线 Dashed"), ant.DividerDashed())
	})
}

// /sample
