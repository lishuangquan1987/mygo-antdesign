// Package layout 提供 Space / Flex / Grid 布局控件的示例。
package layout

import (
	_ "embed"
	"strconv"

	"github.com/egoist/mygo/ui"

	samples "github.com/lishuangquan1987/mygo-antdesign/samples"
	widgets "github.com/lishuangquan1987/mygo-antdesign/widgets"
)

//go:embed demo.go
var demoSrc string

// Demo 返回布局控件的示例集合。
func Demo() samples.WidgetDemo {
	return samples.WidgetDemo{
		Name:     "布局",
		Package:  "widgets",
		Category: samples.CatLayout,
		Summary:  "布局：Space 间距容器、Flex 弹性布局、Grid 网格。",
		Samples: []samples.Sample{
			{
				Title:       "Space 间距容器",
				Description: "给一组子元素统一加间距，支持三档尺寸与纵向排列。",
				Code:        samples.Extract(demoSrc, "space"),
				View:        SpaceDemo,
			},
			{
				Title:       "Flex 弹性布局",
				Description: "主轴对齐、交叉轴对齐、间距与换行。",
				Code:        samples.Extract(demoSrc, "flex"),
				View:        FlexDemo,
			},
			{
				Title:       "Grid 网格",
				Description: "等宽网格，间距随密度缩放。",
				Code:        samples.Extract(demoSrc, "grid"),
				View:        GridDemo,
			},
			{
				Title:       "分隔面板",
				Description: "Splitter 左右两栏，中间分隔条可拖拽调整宽度。",
				Code:        samples.Extract(demoSrc, "splitter"),
				View:        SplitterDemo,
			},
			{
				Title:       "悬浮按钮",
				Description: "FloatButton 固定在窗口右下角的悬浮按钮。",
				Code:        samples.Extract(demoSrc, "floatbutton"),
				View:        FloatButtonDemo,
			},
			{
				Title:       "固钉",
				Description: "Affix 把内容固定在滚动容器顶部。",
				Code:        samples.Extract(demoSrc, "affix"),
				View:        AffixDemo,
			},
			{
				Title:       "百分比与垂直分隔",
				Description: "SplitterPercent 百分比分栏；SplitterVerticalPercent 上下按比例分栏。",
				Code:        samples.Extract(demoSrc, "splitterpercent"),
				View:        SplitterDemo2,
			},
			{
				Title:       "垂直分隔",
				Description: "SplitterVertical 上下分栏，尺寸由调用方持有。",
				Code:        samples.Extract(demoSrc, "verticalsplit"),
				View:        VerticalSplitDemo,
			},
			{
				Title:       "对齐与换行",
				Description: "FlexJustify / FlexAlign 控制主轴与交叉轴，FlexWrap 自动换行。",
				Code:        samples.Extract(demoSrc, "flexalign"),
				View:        FlexAlignDemo,
				Page:        "Flex",
			},
			{
				Title:       "垂直间距",
				Description: "SpaceVertical 按纵向排列子元素。",
				Code:        samples.Extract(demoSrc, "spacevertical"),
				View:        SpaceVerticalDemo,
				Page:        "Space",
			},
			{
				Title:       "间距对齐",
				Description: "SpaceAlign 控制交叉轴对齐方式。",
				Code:        samples.Extract(demoSrc, "spacealign"),
				View:        SpaceAlignDemo,
				Page:        "Space",
			},
			{
				Title:       "弹性列方向",
				Description: "FlexColumn 切换主轴为纵向，FlexGrow 控制占比。",
				Code:        samples.Extract(demoSrc, "flexcolumn"),
				View:        FlexColumnDemo,
				Page:        "Flex",
			},
			{
				Title:       "多列栅格",
				Description: "Grid 固定列数，卡片自动换行排布。",
				Code:        samples.Extract(demoSrc, "gridcols"),
				View:        GridColsDemo,
				Page:        "Grid",
			},
			{
				Title:       "虚线分割",
				Description: "DashedDivider 虚线样式，用于弱分隔。",
				Code:        samples.Extract(demoSrc, "dasheddivider"),
				View:        DashedDividerDemo,
				Page:        "Divider",
			},
			{
				Title:       "撑满间距",
				Description: "SpaceFillWidth 让间距容器占满可用宽度。",
				Code:        samples.Extract(demoSrc, "spacefill"),
				View:        SpaceFillDemo,
				Page:        "Space",
			},
			{
				Title:       "固钉偏移",
				Description: "Affix 按 top 偏移把内容钉在滚动容器顶部。",
				Code:        samples.Extract(demoSrc, "affixoffset"),
				View:        AffixOffsetDemo,
				Page:        "Affix",
			},
			{
				Title:       "三栏分割",
				Description: "SplitterPercent 嵌套组合，划分左、中、右三栏。",
				Code:        samples.Extract(demoSrc, "splitter3"),
				View:        Splitter3Demo,
				Page:        "Splitter",
			},
			{
				Title:       "占比分配",
				Description: "FlexGrow 让子项按比例瓜分剩余宽度。",
				Code:        samples.Extract(demoSrc, "flexgrow"),
				View:        FlexGrowDemo,
				Page:        "Flex",
			},
			{
				Title:       "两列栅格",
				Description: "Grid 固定两列排布卡片。",
				Code:        samples.Extract(demoSrc, "grid2"),
				View:        Grid2Demo,
				Page:        "Grid",
			},
			{
				Title:       "大间距",
				Description: "GapUnits(4) 拉开元素间距。",
				Code:        samples.Extract(demoSrc, "spacegap4"),
				View:        SpaceGap4Demo,
				Page:        "Space",
			},
			{
				Title:       "垂直虚线",
				Description: "DashedVerticalDivider 竖向虚线分隔。",
				Code:        samples.Extract(demoSrc, "dashedvert"),
				View:        DashedVertDemo,
				Page:        "Divider",
			},
			{
				Title:       "四列栅格",
				Description: "Grid 四列紧凑排布。",
				Code:        samples.Extract(demoSrc, "grid4"),
				View:        Grid4Demo,
				Page:        "Grid",
			},
			{
				Title:       "居中排布",
				Description: "FlexJustify(Center) 主轴居中。",
				Code:        samples.Extract(demoSrc, "flexcenter"),
				View:        FlexCenterDemo,
				Page:        "Flex",
			},
		},
	}
}

// sample:space
func SpaceDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(12)
	col.Children(func() {
		widgets.Space(c).Children(func() {
			widgets.Button(c, "取消")
			widgets.Button(c, "默认")
			widgets.Button(c, "确定", widgets.Primary())
		})
		small := widgets.Space(c, widgets.Gap(widgets.SpaceSmall), widgets.SpaceVertical(),
			widgets.SpaceAlign(ui.Start), widgets.SpaceFillWidth())
		small.Children(func() {
			widgets.Paragraph(c, "纵向小间距一")
			widgets.Paragraph(c, "纵向小间距二")
		})
	})
}

// /sample

// sample:flex
func FlexDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(12)
	col.Children(func() {
		head := widgets.Flex(c, widgets.FlexJustify(ui.SpaceBetween), widgets.FlexAlign(ui.Center), widgets.FlexFill())
		head.Children(func() {
			widgets.Title(c, "用户管理", widgets.H4)
			widgets.Space(c, widgets.GapUnits(1)).Children(func() {
				widgets.Button(c, "刷新", widgets.Text())
				widgets.Button(c, "新建", widgets.Primary())
			})
		})
		wrap := widgets.Flex(c, widgets.FlexWrap(), widgets.FlexGap(2), widgets.FlexFill())
		wrap.Children(func() {
			widgets.Button(c, "筛选条件一", widgets.Text())
			widgets.Button(c, "筛选条件二", widgets.Text())
			widgets.Button(c, "筛选条件三", widgets.Text())
		})
	})
}

// /sample

// sample:grid
func GridDemo(c *ui.Context) {
	grid := widgets.Grid(c, 3)
	grid.Children(func() {
		for _, name := range []string{"概览", "明细", "统计"} {
			widgets.Title(c, name, widgets.H5)
		}
	})
}

// /sample

// sample:splitter
func SplitterDemo(c *ui.Context) {
	host := ui.Column(c).FillWidth().Height(c.Theme().Space(32))
	size := ui.Local(host, "ant.sample.layout.split", func() float32 { return 200 })
	host.Children(func() {
		widgets.Splitter(c, size, func() {
			widgets.Paragraph(c, "左侧面板")
		}, func() {
			widgets.Paragraph(c, "右侧面板")
		}).Fill()
	})
}

// /sample

// sample:floatbutton
func FloatButtonDemo(c *ui.Context) {
	host := ui.Column(c).FillWidth()
	count := ui.Local(host, "ant.sample.layout.float", func() int { return 0 })
	host.Children(func() {
		widgets.Paragraph(c, "右下角悬浮按钮固定在窗口上。")
		widgets.Paragraph(c, "点击次数："+strconv.Itoa(*count), widgets.Secondary())
		widgets.FloatButton(c, "↑", func() { *count++ })
	})
}

// /sample

// sample:affix
func AffixDemo(c *ui.Context) {
	t := c.Theme()
	host := ui.Column(c).FillWidth()
	// 滚动位置跨帧保存；容器定高，固钉在其中吸顶。
	st := ui.Local(host, "ant.sample.layout.affix.scroll", func() ui.ScrollState {
		return ui.ScrollState{}
	})
	host.Children(func() {
		sc := ui.Scroll(c).FillWidth().Height(t.Space(40)).TrackScroll(st).
			KeepScrollbars(true)
		sc.Children(func() {
			col := ui.Column(c).FillWidth()
			col.Children(func() {
				widgets.Affix(c, 0, func() {
					box := ui.Box(c).FillWidth().Padding(t.Space(2)).
						Background(t.Surface).Border(1, t.Border)
					box.Children(func() { ui.Text(c, "吸顶工具条（滚动时保持顶部）") })
				})
				for i := 0; i < 12; i++ {
					widgets.Paragraph(c, "可滚动内容行")
				}
			})
		})
	})
}

// /sample

// sample:splitterpercent
func SplitterDemo2(c *ui.Context) {
	t := c.Theme()
	host := ui.Column(c).FillWidth().Height(t.Space(56)).Gap(t.Space(2))
	percent := ui.Local(host, "ant.sample.layout.splitpercent", func() float32 { return 30 })
	verticalPercent := ui.Local(host, "ant.sample.layout.splitverticalpercent", func() float32 { return 50 })
	host.Children(func() {
		// 横向分栏占上部（Grow 撑满剩余高度），竖向分栏固定高度且不低于
		// 两个最小窗格（每格 40 DIP）加分隔条，否则分隔条没有可拖区间。
		row := ui.Row(c).FillWidth().Grow(1).AlignItems(ui.Stretch)
		row.Children(func() {
			widgets.SplitterPercent(c, percent, func() {
				widgets.Paragraph(c, "左栏 30%")
			}, func() {
				widgets.Paragraph(c, "右栏")
			}).Fill()
		})
		widgets.SplitterVerticalPercent(c, verticalPercent, func() {
			widgets.Paragraph(c, "上栏（50%）")
		}, func() {
			widgets.Paragraph(c, "下栏")
		}).FillWidth().Height(t.Space(32))
	})
}

// /sample

// sample:verticalsplit
func VerticalSplitDemo(c *ui.Context) {
	host := ui.Column(c).FillWidth().Height(c.Theme().Space(38))
	size := ui.Local(host, "ant.sample.layout.splitvertical", func() float32 { return 100 })
	host.Children(func() {
		widgets.SplitterVertical(c, size, func() {
			widgets.Paragraph(c, "上栏（固定 100 DIP）")
		}, func() {
			widgets.Paragraph(c, "下栏")
		}).Fill()
	})
}

// /sample

// sample:flexalign
func FlexAlignDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(4))
	col.Children(func() {
		row := widgets.Flex(c, widgets.FlexWrap(), widgets.FlexGap(2), widgets.FlexAlign(ui.Center))
		row.Children(func() {
			for _, s := range []string{"标签一", "标签二", "标签三", "标签四", "标签五"} {
				widgets.Button(c, s, widgets.Size(widgets.Small))
			}
		})
		between := widgets.Flex(c, widgets.FlexJustify(ui.SpaceBetween), widgets.FlexAlign(ui.Center), widgets.FlexFill())
		between.Children(func() {
			ui.Text(c, "两端对齐").TextColor(c.Theme().TextMuted)
			widgets.Button(c, "操作", widgets.Size(widgets.Small), widgets.Primary())
		})
	})
}

// /sample

// sample:spacevertical
func SpaceVerticalDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		sp := widgets.Space(c, widgets.SpaceVertical(), widgets.GapUnits(2))
		sp.Children(func() {
			ui.Text(c, "第一行").TextColor(c.Theme().Text)
			ui.Text(c, "第二行").TextColor(c.Theme().TextMuted)
			ui.Text(c, "第三行").TextColor(c.Theme().TextMuted)
		})
	})
}

// /sample

// sample:spacealign
func SpaceAlignDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(2))
	col.Children(func() {
		sp := widgets.Space(c, widgets.GapUnits(2), widgets.SpaceAlign(ui.Center))
		sp.Children(func() {
			widgets.Button(c, "按钮", widgets.Size(widgets.Small))
			ui.Text(c, "居中标签").TextColor(c.Theme().Text)
			widgets.Tag(c, "标签")
		})
	})
}

// /sample

// sample:flexcolumn
func FlexColumnDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		f := widgets.Flex(c, widgets.FlexColumn(), widgets.FlexGap(2), widgets.FlexAlign(ui.Start))
		f.Children(func() {
			widgets.Button(c, "顶部", widgets.Size(widgets.Small))
			widgets.Button(c, "中间", widgets.Size(widgets.Small), widgets.Primary())
			widgets.Button(c, "底部", widgets.Size(widgets.Small))
		})
	})
}

// /sample

// sample:gridcols
func GridColsDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		g := widgets.Grid(c, 3)
		g.Children(func() {
			for _, s := range []string{"卡片一", "卡片二", "卡片三", "卡片四", "卡片五"} {
				widgets.Card(c, s, func() {
					widgets.Paragraph(c, "栅格卡片内容", widgets.Secondary())
				})
			}
		})
	})
}

// /sample

// sample:dasheddivider
func DashedDividerDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(3))
	col.Children(func() {
		ui.Text(c, "上半区").TextColor(c.Theme().Text)
		widgets.Divider(c, widgets.DashedDivider())
		ui.Text(c, "下半区").TextColor(c.Theme().TextMuted)
	})
}

// /sample

// sample:spacefill
func SpaceFillDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		sp := widgets.Space(c, widgets.GapUnits(2), widgets.SpaceFillWidth(), widgets.SpaceAlign(ui.Center))
		sp.Children(func() {
			ui.Text(c, "占满宽度的行").TextColor(c.Theme().Text)
			widgets.Button(c, "操作", widgets.Size(widgets.Small), widgets.Primary())
		})
	})
}

// /sample

// sample:affixoffset
func AffixOffsetDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		scroll := ui.Local(col, "ant.sample.layout.affixscroll", func() ui.ScrollState { return ui.ScrollState{} })
		box := ui.Scroll(c).FillWidth().Height(c.Theme().Space(40)).TrackScroll(scroll)
		box.Children(func() {
			inner := ui.Column(c).FillWidth().Gap(c.Theme().Space(2))
			inner.Children(func() {
				widgets.Affix(c, 2, func() {
					widgets.Button(c, "已固钉的标题", widgets.Size(widgets.Small), widgets.Primary())
				})
				for _, s := range []string{"内容一", "内容二", "内容三", "内容四", "内容五", "内容六"} {
					ui.Text(c, s).TextColor(c.Theme().TextMuted)
				}
			})
		})
	})
}

// /sample

// sample:splitter3
func Splitter3Demo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	p := ui.Local(col, "ant.sample.layout.split3", func() float32 { return 30 })
	p2 := ui.Local(col, "ant.sample.layout.split3b", func() float32 { return 50 })
	col.Children(func() {
		box := ui.Column(c).FillWidth().Height(c.Theme().Space(24)).Border(1, c.Theme().Border)
		box.Children(func() {
			// 外层划出左栏，内层在剩余空间再分中/右栏，组成三栏。
			// 外层必须 .Fill()：否则分栏整体只取一行文字高度、分隔条在外框里
			// 变成一截悬空的残桩，外框下方留下大片空白。
			widgets.SplitterPercent(c, p, func() {
				ui.Text(c, "左栏").TextColor(c.Theme().Text)
			}, func() {
				widgets.SplitterPercent(c, p2, func() {
					ui.Text(c, "中栏").TextColor(c.Theme().Text)
				}, func() {
					ui.Text(c, "右栏").TextColor(c.Theme().TextMuted)
				}).Fill()
			}).Fill()
		})
	})
}

// /sample

// sample:flexgrow
func FlexGrowDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		f := widgets.Flex(c, widgets.FlexGap(2), widgets.FlexAlign(ui.Center))
		f.Children(func() {
			widgets.Button(c, "固定", widgets.Size(widgets.Small))
			// Basis(0) + Grow 才能按 1:2 分配剩余宽度（FillWidth 会
			// 让两者都取满宽，比例失效）。
			a := ui.Column(c).Basis(0).Grow(1).Height(c.Theme().Space(6)).
				Padding(0, c.Theme().Space(2)).Background(c.Theme().SurfaceHover)
			a.Children(func() { ui.Text(c, "占比 1") })
			b := ui.Column(c).Basis(0).Grow(2).Height(c.Theme().Space(6)).
				Padding(0, c.Theme().Space(2)).Background(c.Theme().SurfaceHover)
			b.Children(func() { ui.Text(c, "占比 2") })
		})
	})
}

// /sample

// sample:grid2
func Grid2Demo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		g := widgets.Grid(c, 2)
		g.Children(func() {
			for _, s := range []string{"统计", "报表", "日志", "配置"} {
				widgets.Card(c, s, func() { widgets.Paragraph(c, "两列栅格内容", widgets.Secondary()) })
			}
		})
	})
}

// /sample

// sample:spacegap4
func SpaceGap4Demo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		sp := widgets.Space(c, widgets.GapUnits(4), widgets.SpaceAlign(ui.Center))
		sp.Children(func() {
			widgets.Button(c, "一")
			widgets.Button(c, "二")
			widgets.Button(c, "三")
		})
	})
}

// /sample

// sample:dashedvert
func DashedVertDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		row := ui.Row(c).Gap(c.Theme().Space(4)).AlignItems(ui.Center)
		row.Children(func() {
			ui.Text(c, "左区").TextColor(c.Theme().Text)
			widgets.DashedVerticalDivider(c)
			ui.Text(c, "右区").TextColor(c.Theme().TextMuted)
		})
	})
}

// /sample

// sample:grid4
func Grid4Demo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		g := widgets.Grid(c, 4)
		g.Children(func() {
			for _, s := range []string{"CPU", "内存", "磁盘", "网络"} {
				widgets.Card(c, s, func() { widgets.Paragraph(c, "指标", widgets.Secondary()) })
			}
		})
	})
}

// /sample

// sample:flexcenter
func FlexCenterDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		f := widgets.Flex(c, widgets.FlexJustify(ui.Center), widgets.FlexAlign(ui.Center), widgets.FlexFill(), widgets.FlexGap(2))
		f.Children(func() {
			widgets.Button(c, "居中一", widgets.Size(widgets.Small))
			widgets.Button(c, "居中二", widgets.Size(widgets.Small), widgets.Primary())
		})
	})
}

// /sample
