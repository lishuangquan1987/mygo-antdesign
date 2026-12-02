// Package divider 提供 Divider 控件的示例。
package divider

import (
	_ "embed"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
	samples "github.com/lishuangquan1987/mygo-antdesign/samples"
	widgets "github.com/lishuangquan1987/mygo-antdesign/widgets"
)

//go:embed demo.go
var demoSrc string

// Demo 返回 Divider 的示例集合。
func Demo() samples.WidgetDemo {
	return samples.WidgetDemo{
		Name:     "Divider",
		Package:  "widgets",
		Category: samples.CatGeneral,
		Summary:  "分割线：水平/垂直、实线/虚线、带文字（左/中/右）。",
		Samples: []samples.Sample{
			{
				Title:       "水平分割线",
				Description: "实线与虚线，上下留白随密度缩放。",
				Code:        samples.Extract(demoSrc, "horizontal"),
				View:        Horizontal,
			},
			{
				Title:       "带文字的分割线",
				Description: "文字可左 / 中 / 右对齐。",
				Code:        samples.Extract(demoSrc, "text"),
				View:        WithTextDemo,
			},
			{
				Title:       "垂直分割线",
				Description: "用于行内分组。",
				Code:        samples.Extract(demoSrc, "vertical"),
				View:        Vertical,
			},
			{
				Title:       "虚线分隔",
				Description: "DashedVerticalDivider 虚竖线，视觉层级更轻。",
				Code:        samples.Extract(demoSrc, "dashed"),
				View:        DashedDemo,
			},
		},
	}
}

// sample:horizontal
func Horizontal(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		widgets.Paragraph(c, "上方内容")
		widgets.Divider(c)
		widgets.Paragraph(c, "虚线分割")
		widgets.Divider(c, widgets.DashedDivider())
		widgets.Paragraph(c, "下方内容")
	})
}

// /sample

// sample:text
func WithTextDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		widgets.Divider(c, widgets.WithText("分组一"), widgets.TextLeft())
		widgets.Paragraph(c, "内容一")
		widgets.Divider(c, widgets.WithText("分组二"), widgets.TextCenter())
		widgets.Paragraph(c, "内容二")
		widgets.Divider(c, widgets.WithText("分组三"), widgets.TextRight())
		widgets.Paragraph(c, "内容三")
	})
}

// /sample

// sample:vertical
func Vertical(c *ui.Context) {
	t := c.Theme()
	// 行高取中档控件高度（标准 32 / 紧凑 24 / 大 40），竖向分割线才能
	// 与两侧按钮等高；裸 32 在大尺寸下会比 40 高的按钮矮一截。
	row := ui.Row(c).Gap(t.Space(2)).AlignItems(ui.Center).
		Height(internal.ControlHeight(t, internal.SizeMiddle))
	row.Children(func() {
		widgets.Button(c, "新增")
		widgets.VerticalDivider(c)
		widgets.Button(c, "编辑")
		widgets.VerticalDivider(c)
		widgets.Button(c, "删除", widgets.Danger())
	})
}

// /sample

// sample:dashed
func DashedDemo(c *ui.Context) {
	host := ui.Row(c).Gap(c.Theme().Space(4)).Height(c.Theme().Space(10)).AlignItems(ui.Center)
	host.Children(func() {
		ui.Text(c, "左")
		widgets.DashedVerticalDivider(c)
		ui.Text(c, "右")
	})
}

// /sample
