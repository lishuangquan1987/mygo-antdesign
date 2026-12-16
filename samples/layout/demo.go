// Package layout 提供 Space / Flex / Grid 布局控件的示例。
package layout

import (
	_ "embed"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
	samples "github.com/lishuangquan1987/mygo-antdesign/samples"
)

//go:embed demo.go
var demoSrc string

// Demo 返回布局控件的示例集合。
func Demo() samples.WidgetDemo {
	return samples.WidgetDemo{
		Name:     "布局",
		Package:  "ant",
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
				Description: "SpaceBetween 页头 + 带间距的筛选行。",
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
				Description: "Split 左右两栏，中间分隔条可拖拽调整宽度。",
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
				Description: "SplitPercent 百分比分栏；SplitVerticalPercent 上下按比例分栏。",
				Code:        samples.Extract(demoSrc, "splitterpercent"),
				View:        SplitterDemo2,
			},
			{
				Title:       "垂直分隔",
				Description: "SplitVertical 上下分栏，尺寸由调用方持有。",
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
				Description: "FlexVertical 切换主轴为纵向，FlexGrow 控制占比。",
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
				Description: "DividerDashed 虚线样式，用于弱分隔。",
				Code:        samples.Extract(demoSrc, "dasheddivider"),
				View:        DashedDividerDemo,
				Page:        "Divider",
			},
			{
				Title:       "撑满间距",
				Description: "SpaceFillWidth 让间距容器占满可用宽度（子项默认靠左）。",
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
				Description: "SplitPercent 嵌套组合，划分左、中、右三栏。",
				Code:        samples.Extract(demoSrc, "splitter3"),
				View:        Splitter3Demo,
				Page:        "Split",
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
				Description: "SpaceGap(4) 拉开元素间距。",
				Code:        samples.Extract(demoSrc, "spacegap4"),
				View:        SpaceGap4Demo,
				Page:        "Space",
			},
			{
				Title:       "垂直虚线",
				Description: "VerticalDivider + DividerDashed 竖向虚线分隔。",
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
			{
				Title:       "基础间距",
				Description: "Space 三档间距（small 8 / middle 16 / large 24，默认 middle）。",
				Code:        samples.Extract(demoSrc, "spacebasic"),
				View:        SpaceBasicDemo,
				Page:        "Space",
			},
			{
				Title:       "自动换行",
				Description: "SpaceWrap 在宽度不足时自动换行（antd wrap）。",
				Code:        samples.Extract(demoSrc, "spacewrap"),
				View:        SpaceWrapDemo,
				Page:        "Space",
			},
			{
				Title:       "紧密组合",
				Description: "SpaceCompact（antd Space.Compact）把按钮 / 输入框首尾相接成一组。",
				Code:        samples.Extract(demoSrc, "compact"),
				View:        CompactDemo,
				Page:        "Space",
			},
			{
				Title:       "基础栅格",
				Description: "Row + Col 按 24 栅格划分：12+12、8+8+8、6×4。",
				Code:        samples.Extract(demoSrc, "rowcol"),
				View:        RowColDemo,
				Page:        "Grid",
			},
			{
				Title:       "区块间隔",
				Description: "RowGutter 设置栅格间距（左右各分一半）。",
				Code:        samples.Extract(demoSrc, "rowgutter"),
				View:        RowGutterDemo,
				Page:        "Grid",
			},
			{
				Title:       "左右偏移",
				Description: "ColOffset 让列向右偏移指定格数。",
				Code:        samples.Extract(demoSrc, "coloffset"),
				View:        ColOffsetDemo,
				Page:        "Grid",
			},
			{
				Title:       "固定底部",
				Description: "AffixBottomDIP 把操作栏钉在滚动容器底部（antd offsetBottom）。",
				Code:        samples.Extract(demoSrc, "affixbottom"),
				View:        AffixBottomDemo,
				Page:        "Affix",
			},
			{
				Title:       "Row 对齐与换行",
				Description: "RowJustify 主轴对齐、RowAlign 交叉轴对齐、RowWrap 超出换行（antd Flex 对齐属性）。",
				Code:        samples.Extract(demoSrc, "rowalign"),
				View:        RowAlignDemo,
				Page:        "Flex",
			},
			{
				Title:       "FlexGrow 与 GridGap",
				Description: "FlexGrow 选项让子项占满剩余宽度（原生 .Grow 的 Option 形式）；GridGap 设置 Grid 的列 / 行间距。",
				Code:        samples.Extract(demoSrc, "flexgrowopt"),
				View:        FlexGrowOptionDemo,
				Page:        "Flex",
			},
		},
	}
}

// sample:space
func SpaceDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(style.Width(style.Fill), style.Gap(c.Theme().Space(3)))
	col.Children(func() {
		ant.Space().Children(func() {
			ant.Button("取消")
			ant.Button("默认")
			ant.Button("确定", ant.Primary())
		})
		small := ant.Space(ant.SpaceSize(ant.Small), ant.SpaceVertical(),
			ant.SpaceAlign(style.Start), ant.SpaceFillWidth())
		small.Children(func() {
			ant.Paragraph("纵向小间距一")
			ant.Paragraph("纵向小间距二")
		})
	})
}

// /sample

// sample:flex
func FlexDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(style.Width(style.Fill), style.Gap(c.Theme().Space(3)))
	col.Children(func() {
		head := ant.Flex(ant.FlexJustify(style.SpaceBetween), ant.FlexAlign(style.Center), ant.FlexFill())
		head.Children(func() {
			ant.Title("用户管理", ant.H4)
			ant.Space(ant.SpaceGap(1)).Children(func() {
				ant.Button("刷新", ant.ButtonText())
				ant.Button("新建", ant.Primary())
			})
		})
		wrap := ant.Flex(ant.FlexWrap(), ant.FlexGap(2), ant.FlexFill())
		wrap.Children(func() {
			ant.Button("筛选条件一", ant.ButtonText())
			ant.Button("筛选条件二", ant.ButtonText())
			ant.Button("筛选条件三", ant.ButtonText())
		})
	})
}

// /sample

// sample:grid
func GridDemo() {
	c := ui.Current()
	t := c.Theme()
	grid := ant.Grid(ant.GridColumns(3))
	grid.Children(func() {
		for _, name := range []string{"概览", "明细", "统计"} {
			// 每格加浅底色块：Grid 自身不画边框，只有三段标题时看不出三等分的格子。
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			cell := ui.Box().Style(style.Width(style.Fill), style.Padding(t.Space(3)), style.Radius(t.Radius), style.Background(style.Palette.
				SurfaceHover), style.Align(style.Center), style.Justify(style.Center))
			cell.Children(func() { ant.Title(name, ant.H5) })
		}
	})
}

// /sample

// sample:splitter
func SplitterDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Height(c.Theme().Space(32)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	host := ui.Column().Style(style.Width(style.Fill), style.Height(c.Theme().Space(32)))
	// 窗格放白底描边面板并撑满，分栏线才看得清。
	pane := func(text string) ui.Element {
		t := c.Theme()
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		p := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(t.Space(3)), style.Radius(t.Radius), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Align(style.Center), style.Justify(style.Center))
		p.Children(func() { ui.Text(text).Style(style.TextColor(style.Palette.Text)) })
		return p
	}
	host.Children(func() {
		// 分隔条位置默认由控件自己保存（初始左栏 200 DIP），调用方不必声明状态。
		ant.Split(func() {
			pane("左侧面板")
		}, func() {
			pane("右侧面板")
		}).Fill()
	})
}

// /sample

// sample:floatbutton
func FloatButtonDemo() {
	c := ui.Current()
	host := ui.Column().Style(style.Width(style.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	count := ui.Local(host, "ant.sample.layout.float", func() int { return 0 })
	host.Children(func() {
		ant.Paragraph("悬浮按钮默认固定在窗口右下角（右 24 / 下 48），白底描边 + File 图标；演示里用 FloatInline() 让按钮就地显示。")
		ant.Paragraph("点击次数："+strconv.Itoa(*count), ant.TextSecondary())
		// FloatInline：按钮在父容器内渲染（文档 / Gallery 演示用）；实际应用去掉
		// 这个选项即为窗口级固定定位，FloatOffset 调整距右下角的距离。
		// TODO(mygo 1.0): .Gap(c.Theme().Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.Row().Style(style.Gap(c.Theme().Space(4)), style.Align(style.Center))
		row.Children(func() {
			// 基本：默认类型 + 气泡提示；点击计数。
			ant.FloatButton(ant.FloatInline(), ant.FloatOnClick(func() { *count++ }), ant.FloatTooltip("帮助"))
			// 类型：primary 主色实底。
			ant.FloatButton(ant.FloatInline(), ant.FloatPrimary(), ant.FloatIcon(ant.QuestionCircle),
				ant.FloatOnClick(func() { *count++ }))
			// 形状：square + 按钮内文字（仅 square 支持 description）。
			ant.FloatButton(ant.FloatInline(), ant.FloatShape(ant.FloatShapeSquare), ant.FloatDescription("HELP"),
				ant.FloatOnClick(func() { *count++ }))
		})
	})
}

// /sample

// sample:affix
func AffixDemo() {
	c := ui.Current()
	t := c.Theme()
	host := ui.Column().Style(style.Width(style.Fill))
	// 滚动位置跨帧保存；容器定高，固钉在其中吸顶。
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
	st := ui.Local(host, "ant.sample.layout.affix.scroll", func() ui.ScrollState {
		return ui.ScrollState{}
	})
	host.Children(func() {
		// TODO(mygo 1.0): .Height(t.Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		sc := ui.ScrollView().Style(style.Width(style.Fill), style.Height(t.Space(40))).TrackScroll(st).
			KeepScrollbars(true)
		sc.Children(func() {
			col := ui.Column().Style(style.Width(style.Fill))
			col.Children(func() {
				ant.Affix(func() {
					// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					box := ui.Box().Style(style.Width(style.Fill), style.Padding(t.Space(2)), style.Background(style.Palette.
						Surface), style.BorderWidth(1), style.BorderColor(style.Palette.
						Border))
					box.Children(func() { ui.Text("吸顶工具条（滚动时保持顶部）") })
				})
				for i := 0; i < 12; i++ {
					ant.Paragraph("可滚动内容行")
				}
			})
		})
	})
}

// /sample

// sample:splitterpercent
func SplitterDemo2() {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Height(t.Space(56)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	host := ui.Column().Style(style.Width(style.Fill), style.Height(t.Space(56)), style.Gap(t.Space(2)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	percent := ui.Local(host, "ant.sample.layout.splitpercent", func() float32 { return 30 })
	// 窗格面板：容器白底 + 描边 + 圆角，撑满分栏区域，让分隔线贯穿整个面板高度。
	pane := func(text string) ui.Element {
		// TODO(mygo 1.0): .Padding(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Radius(c.Theme().Radius) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		p := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(c.Theme().Space(3)), style.Radius(c.Theme().Radius), style.Background(style.Palette.
			Surface), style.BorderWidth(1), style.BorderColor(style.Palette.
			Border), style.Align(style.Center), style.Justify(style.Center))
		p.Children(func() {
			// TODO(mygo 1.0): .FontSize(c.Theme().FontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(text).Style(style.TextColor(style.Palette.Text), style.FontSize(c.Theme().FontSize))
		})
		return p
	}
	host.Children(func() {
		// 横向分栏占上部（Grow 撑满剩余高度），竖向分栏固定高度且不低于
		// 两个最小窗格（每格 40 DIP）加分隔条，否则分隔条没有可拖区间。
		row := ui.Row().Style(style.Width(style.Fill), style.Grow(1), style.Align(style.Stretch))
		row.Children(func() {
			// SplitRatio 绑定分隔条位置（受控）：需要程序移动分隔条时用。
			ant.SplitPercent(func() {
				// 窗格放面板（容器白底 + 描边）并撑满：分栏线贯穿整个面板高度，左右两栏一目了然。
				pane("左栏 30%")
			}, func() {
				pane("右栏：拖动中间分隔条调整比例")
			}, ant.SplitRatio(percent)).Fill()
		})
		ant.SplitVerticalPercent(func() {
			pane("上栏（50%）")
		}, func() {
			pane("下栏")
		}).FillWidth().Height(t.Space(32))
	})
}

// /sample

// sample:verticalsplit
func VerticalSplitDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Height(c.Theme().Space(38)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	host := ui.Column().Style(style.Width(style.Fill), style.Height(c.Theme().Space(38)))
	// 分隔条位置默认由控件自己保存（初始上栏 100 DIP）；需要程序移动分隔条
	// 时用 SplitSizeDIP 绑定自己的状态。
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	size := ui.Local(host, "ant.sample.layout.splitvertical", func() float32 { return 100 })
	pane := func(text string) ui.Element {
		t := c.Theme()
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		p := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(t.Space(3)), style.Radius(t.Radius), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Align(style.Center), style.Justify(style.Center))
		p.Children(func() { ui.Text(text).Style(style.TextColor(style.Palette.Text)) })
		return p
	}
	host.Children(func() {
		ant.SplitVertical(func() {
			pane("上栏（固定 100 DIP）")
		}, func() {
			pane("下栏")
		}, ant.SplitSizeDIP(size)).Fill()
	})
}

// /sample

// sample:flexalign
func FlexAlignDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(style.Width(style.Fill), style.Gap(c.Theme().Space(4)))
	col.Children(func() {
		// 容器限定宽度（440px）：预览区约 900px 宽，10 个小按钮一行放得下，
		// 限定宽度后才能看到 FlexWrap 换行效果。
		row := ant.Flex(ant.FlexWrap(), ant.FlexGap(2), ant.FlexAlign(style.Center)).Width(c.Theme().Space(110))
		row.Children(func() {
			for _, s := range []string{"标签一", "标签二", "标签三", "标签四", "标签五",
				"标签六", "标签七", "标签八", "标签九", "标签十"} {
				ant.Button(s, ant.Size(ant.Small))
			}
		})
		between := ant.Flex(ant.FlexJustify(style.SpaceBetween), ant.FlexAlign(style.Center), ant.FlexFill())
		between.Children(func() {
			ui.Text("两端对齐").Style(style.TextColor(style.Palette.TextMuted))
			ant.Button("操作", ant.Size(ant.Small), ant.Primary())
		})
	})
}

// /sample

// sample:spacevertical
func SpaceVerticalDemo() {
	col := ui.Column().Style(style.Width(style.Fill))
	col.Children(func() {
		sp := ant.Space(ant.SpaceVertical(), ant.SpaceGap(2))
		sp.Children(func() {
			ui.Text("第一行").Style(style.TextColor(style.Palette.Text))
			ui.Text("第二行").Style(style.TextColor(style.Palette.TextMuted))
			ui.Text("第三行").Style(style.TextColor(style.Palette.TextMuted))
		})
	})
}

// /sample

// sample:spacealign
func SpaceAlignDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(style.Width(style.Fill), style.Gap(c.Theme().Space(2)))
	col.Children(func() {
		sp := ant.Space(ant.SpaceGap(2), ant.SpaceAlign(style.Center))
		sp.Children(func() {
			ant.Button("按钮", ant.Size(ant.Small))
			ui.Text("居中标签").Style(style.TextColor(style.Palette.Text))
			ant.Tag("标签")
		})
	})
}

// /sample

// sample:flexcolumn
func FlexColumnDemo() {
	c := ui.Current()
	t := c.Theme()
	col := ui.Column().Style(style.Width(style.Fill))
	col.Children(func() {
		// 容器定高：FlexGrow(1) 的子项才有「剩余高度」可占。
		f := ant.Flex(ant.FlexVertical(), ant.FlexGap(2), ant.FlexAlign(style.Start)).Height(t.Space(30))
		f.Children(func() {
			ant.Button("顶部", ant.Size(ant.Small))
			ant.Button("中间", ant.Size(ant.Small), ant.Primary())
			// FlexGrow(1)：占满纵向剩余高度。
			grow := ant.Flex(ant.FlexGrow(1), ant.FlexJustify(style.Center), ant.FlexAlign(style.Center)).
				Padding(0, t.Space(2)).Radius(t.Radius).Background(style.Palette.SurfaceHover)
			grow.Children(func() { ui.Text("FlexGrow(1)") })
			ant.Button("底部", ant.Size(ant.Small))
		})
	})
}

// /sample

// sample:gridcols
func GridColsDemo() {
	col := ui.Column().Style(style.Width(style.Fill))
	col.Children(func() {
		g := ant.Grid(ant.GridColumns(3))
		g.Children(func() {
			for _, s := range []string{"卡片一", "卡片二", "卡片三", "卡片四", "卡片五"} {
				ant.Card(s, func() {
					ant.Paragraph("栅格卡片内容", ant.TextSecondary())
				})
			}
		})
	})
}

// /sample

// sample:dasheddivider
func DashedDividerDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(style.Width(style.Fill), style.Gap(c.Theme().Space(3)))
	col.Children(func() {
		ui.Text("上半区").Style(style.TextColor(style.Palette.Text))
		ant.Divider(ant.DividerDashed())
		ui.Text("下半区").Style(style.TextColor(style.Palette.TextMuted))
	})
}

// /sample

// sample:spacefill
func SpaceFillDemo() {
	col := ui.Column().Style(style.Width(style.Fill))
	col.Children(func() {
		sp := ant.Space(ant.SpaceGap(2), ant.SpaceFillWidth(), ant.SpaceAlign(style.Center))
		sp.Children(func() {
			ui.Text("占满宽度的行").Style(style.TextColor(style.Palette.Text))
			ant.Button("操作", ant.Size(ant.Small), ant.Primary())
		})
	})
}

// /sample

// sample:affixoffset
func AffixOffsetDemo() {
	c := ui.Current()
	col := ui.Column().Style(style.Width(style.Fill))
	col.Children(func() {
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
		scroll := ui.Local(col, "ant.sample.layout.affixscroll", func() ui.ScrollState { return ui.ScrollState{} })
		// TODO(mygo 1.0): .Height(c.Theme().Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		box := ui.ScrollView().Style(style.Width(style.Fill), style.Height(c.Theme().Space(40))).TrackScroll(scroll)
		box.Children(func() {
			// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			inner := ui.Column().Style(style.Width(style.Fill), style.Gap(c.Theme().Space(2)))
			inner.Children(func() {
				ant.Affix(func() {
					ant.Button("已固钉的标题", ant.Size(ant.Small), ant.Primary())
				}, ant.AffixTopDIP(2))
				for _, s := range []string{"内容一", "内容二", "内容三", "内容四", "内容五", "内容六"} {
					ui.Text(s).Style(style.TextColor(style.Palette.TextMuted))
				}
			})
		})
	})
}

// /sample

// sample:splitter3
func Splitter3Demo() {
	c := ui.Current()
	col := ui.Column().Style(style.Width(style.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	p := ui.Local(col, "ant.sample.layout.split3", func() float32 { return 30 })
	pane := func(text string) ui.Element {
		t := c.Theme()
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		p := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(t.Space(3)), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Align(style.Center), style.Justify(style.Center))
		p.Children(func() { ui.Text(text).Style(style.TextColor(style.Palette.Text)) })
		return p
	}
	col.Children(func() {
		// TODO(mygo 1.0): .Height(c.Theme().Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		box := ui.Column().Style(style.Width(style.Fill), style.Height(c.Theme().Space(24)))
		box.Children(func() {
			// 外层划出左栏，内层在剩余空间再分中/右栏，组成三栏。
			// 外层必须 .Fill()：否则分栏整体只取一行文字高度、分隔条在外框里
			// 变成一截悬空的残桩，外框下方留下大片空白。
			ant.SplitPercent(func() {
				pane("左栏")
			}, func() {
				ant.SplitPercent(func() {
					pane("中栏")
				}, func() {
					pane("右栏")
				}).Fill()
			}, ant.SplitRatio(p)).Fill()
		})
	})
}

// /sample

// sample:flexgrow
func FlexGrowDemo() {
	c := ui.Current()
	col := ui.Column().Style(style.Width(style.Fill))
	col.Children(func() {
		f := ant.Flex(ant.FlexGap(2), ant.FlexAlign(style.Center))
		f.Children(func() {
			ant.Button("固定", ant.Size(ant.Small))
			// Basis(0) + Grow 才能按 1:2 分配剩余宽度（FillWidth 会
			// 让两者都取满宽，比例失效）。
			// TODO(mygo 1.0): .Height(c.Theme().Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			a := ui.Column().Style(style.Basis(0), style.Grow(1), style.Height(c.Theme().Space(6)), style.Padding(0, c.Theme().Space(2)), style.Background(style.Palette.
				SurfaceHover))
			a.Children(func() { ui.Text("占比 1") })
			// TODO(mygo 1.0): .Height(c.Theme().Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := ui.Column().Style(style.Basis(0), style.Grow(2), style.Height(c.Theme().Space(6)), style.Padding(0, c.Theme().Space(2)), style.Background(style.Palette.
				SurfaceHover))
			b.Children(func() { ui.Text("占比 2") })
		})
	})
}

// /sample

// sample:grid2
func Grid2Demo() {
	col := ui.Column().Style(style.Width(style.Fill))
	col.Children(func() {
		g := ant.Grid(ant.GridColumns(2))
		g.Children(func() {
			for _, s := range []string{"统计", "报表", "日志", "配置"} {
				ant.Card(s, func() { ant.Paragraph("两列栅格内容", ant.TextSecondary()) })
			}
		})
	})
}

// /sample

// sample:spacegap4
func SpaceGap4Demo() {
	col := ui.Column().Style(style.Width(style.Fill))
	col.Children(func() {
		sp := ant.Space(ant.SpaceGap(4), ant.SpaceAlign(style.Center))
		sp.Children(func() {
			ant.Button("一")
			ant.Button("二")
			ant.Button("三")
		})
	})
}

// /sample

// sample:dashedvert
func DashedVertDemo() {
	c := ui.Current()
	col := ui.Column().Style(style.Width(style.Fill))
	col.Children(func() {
		// TODO(mygo 1.0): .Gap(c.Theme().Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.Row().Style(style.Gap(c.Theme().Space(4)), style.Align(style.Center))
		row.Children(func() {
			ui.Text("左区").Style(style.TextColor(style.Palette.Text))
			ant.VerticalDivider(ant.DividerDashed())
			ui.Text("右区").Style(style.TextColor(style.Palette.TextMuted))
		})
	})
}

// /sample

// sample:grid4
func Grid4Demo() {
	col := ui.Column().Style(style.Width(style.Fill))
	col.Children(func() {
		g := ant.Grid(ant.GridColumns(4))
		g.Children(func() {
			for _, s := range []string{"CPU", "内存", "磁盘", "网络"} {
				ant.Card(s, func() { ant.Paragraph("指标", ant.TextSecondary()) })
			}
		})
	})
}

// /sample

// sample:flexcenter
func FlexCenterDemo() {
	col := ui.Column().Style(style.Width(style.Fill))
	col.Children(func() {
		f := ant.Flex(ant.FlexJustify(style.Center), ant.FlexAlign(style.Center), ant.FlexFill(), ant.FlexGap(2))
		f.Children(func() {
			ant.Button("居中一", ant.Size(ant.Small))
			ant.Button("居中二", ant.Size(ant.Small), ant.Primary())
		})
	})
}

// /sample

// sample:spacebasic
func SpaceBasicDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(style.Width(style.Fill), style.Gap(c.Theme().Space(4)))
	col.Children(func() {
		for _, size := range []ant.SizeKind{ant.Small, ant.Middle, ant.Large} {
			ant.Space(ant.SpaceSize(size)).Children(func() {
				ant.Button("按钮")
				ant.Button("按钮")
				ant.Button("按钮")
			})
		}
	})
}

// /sample

// sample:spacewrap
func SpaceWrapDemo() {
	sp := ant.Space(ant.SpaceWrap(), ant.SpaceFillWidth())
	sp.Children(func() {
		for _, s := range []string{"标签一", "标签二", "标签三", "标签四", "标签五", "标签六"} {
			ant.Button(s)
		}
	})
}

// /sample

// sample:compact
func CompactDemo() {
	c := ui.Current()
	v := ""
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(style.Width(style.Fill), style.Gap(c.Theme().Space(2)))
	col.Children(func() {
		// 按钮 + 图标按钮：操作 + 更多。
		ant.SpaceCompact(
			func() { ant.Button("操作") },
			func() { ant.Button("", ant.ButtonIcon(ant.Down)) },
		)
		// 输入框 + 按钮：搜索。
		ant.SpaceCompact(
			func() { ant.TextInput(&v, ant.Placeholder("请输入关键词")) },
			func() { ant.Button("搜索", ant.Primary()) },
		)
	})
}

// /sample

// gridBox 栅格演示块（antd .col-demo：主色底、白字、上下 16 内边距、4 圆角）。
func gridBox(text string) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	box := ui.Box().Style(style.Width(style.Fill), style.Padding(t.Space(4), 0), style.Radius(t.Radius*0.5), style.Background(style.Palette.
		Accent), style.Align(style.Center), style.Justify(style.Center))
	box.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.93)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(text).Style(style.TextColor(style.Palette.AccentText), style.FontSize(t.Rem(0.93)))
	})
}

// sample:rowcol
func RowColDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(style.Width(style.Fill), style.Gap(c.Theme().Space(2)))
	col.Children(func() {
		ant.Row(ant.RowGutter(2)).Children(func() {
			ant.Col(12).Children(func() { gridBox("col-12") })
			ant.Col(12).Children(func() { gridBox("col-12") })
		})
		ant.Row(ant.RowGutter(2)).Children(func() {
			for range 3 {
				ant.Col(8).Children(func() { gridBox("col-8") })
			}
		})
		ant.Row(ant.RowGutter(2)).Children(func() {
			for range 4 {
				ant.Col(6).Children(func() { gridBox("col-6") })
			}
		})
	})
}

// /sample

// sample:rowgutter
func RowGutterDemo() {
	col := ui.Column().Style(style.Width(style.Fill))
	col.Children(func() {
		ant.Row(ant.RowGutter(4)).Children(func() {
			for _, span := range []int{6, 6, 6, 6} {
				ant.Col(span).Children(func() { gridBox("col-6") })
			}
		})
	})
}

// /sample

// sample:coloffset
func ColOffsetDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(style.Width(style.Fill), style.Gap(c.Theme().Space(2)))
	col.Children(func() {
		ant.Row(ant.RowGutter(2)).Children(func() {
			ant.Col(8).Children(func() { gridBox("col-8") })
			ant.Col(8, ant.ColOffset(8)).Children(func() { gridBox("col-8 offset-8") })
		})
		ant.Row(ant.RowGutter(2)).Children(func() {
			ant.Col(6, ant.ColOffset(6)).Children(func() { gridBox("col-6 offset-6") })
			ant.Col(6, ant.ColOffset(6)).Children(func() { gridBox("col-6 offset-6") })
		})
	})
}

// /sample

// sample:affixbottom
func AffixBottomDemo() {
	c := ui.Current()
	t := c.Theme()
	host := ui.Column().Style(style.Width(style.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
	st := ui.Local(host, "ant.sample.layout.affixbottom", func() ui.ScrollState { return ui.ScrollState{} })
	host.Children(func() {
		// TODO(mygo 1.0): .Height(t.Space(30)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		sc := ui.ScrollView().Style(style.Width(style.Fill), style.Height(t.Space(30))).TrackScroll(st)
		sc.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			col := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)))
			col.Children(func() {
				for _, s := range []string{"条目一", "条目二", "条目三", "条目四", "条目五", "条目六", "条目七", "条目八"} {
					ui.Text(s).Style(style.TextColor(style.Palette.TextMuted))
				}
				// 底部操作栏吸底：滚到底前始终可见。
				ant.Affix(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					bar := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Justify(style.End), style.Padding(t.Space(2), 0), style.Background(style.Palette.
						Surface))
					bar.Children(func() {
						ant.Button("取消")
						ant.Button("保存", ant.Primary())
					})
				}, ant.AffixBottomDIP(0))
			})
		})
	})
}

// /sample

// sample:rowalign
func RowAlignDemo() {
	c := ui.Current()
	t := c.Theme()
	box := func(text string) {
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(style.Padding(t.Space(2), t.Space(4)), style.Radius(t.Radius), style.Background(style.Palette.SurfaceHover)).
			Children(func() { ui.Text(text) })
	}
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(3)))
	col.Children(func() {
		ant.Row(ant.RowJustify(style.SpaceBetween), ant.RowAlign(style.Center)).FillWidth().Children(func() {
			box("左")
			box("中")
			box("右")
		})
		ant.Row(ant.RowWrap(), ant.RowGutter(2)).FillWidth().Children(func() {
			for i := 0; i < 6; i++ {
				box("项 " + strconv.Itoa(i+1))
			}
		})
	})
}

// /sample

// sample:flexgrowopt
func FlexGrowOptionDemo() {
	c := ui.Current()
	t := c.Theme()
	cell := func(text string, grow bool) {
		opts := []ant.FlexOption{ant.FlexAlign(style.Center)}
		if grow {
			opts = append(opts, ant.FlexGrow(1))
		}
		ant.Flex(opts...).Height(t.Space(8)).Radius(t.Radius).Background(style.Palette.SurfaceHover).
			Children(func() { ui.Text(text) })
	}
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(3)))
	col.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
			cell("固定", false)
			cell("占满剩余宽度（FlexGrow）", true)
		})
		ant.Grid(ant.GridColumns(3), ant.GridGap(1)).Children(func() {
			for i := 0; i < 3; i++ {
				cell("网格 "+strconv.Itoa(i+1), false)
			}
		})
	})
}

// /sample
