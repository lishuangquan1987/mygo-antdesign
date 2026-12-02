// Package display 提供数据展示类控件的示例。
package display

import (
	_ "embed"
	"fmt"

	"github.com/egoist/mygo/ui"

	samples "github.com/lishuangquan1987/mygo-antdesign/samples"
	widgets "github.com/lishuangquan1987/mygo-antdesign/widgets"
)

//go:embed demo.go
var demoSrc string

// Demo 返回数据展示控件的示例集合。
func Demo() samples.WidgetDemo {
	return samples.WidgetDemo{
		Name:     "数据展示",
		Package:  "widgets",
		Category: samples.CatDisplay,
		Summary:  "Tag/Badge/Avatar/Card、Empty/Result/Skeleton、Statistic/Descriptions/Timeline 等数据展示控件。",
		Samples: []samples.Sample{
			{
				Title:       "标签",
				Description: "七种预设色系（从主题语义色派生），支持关闭。",
				Code:        samples.Extract(demoSrc, "tags"),
				View:        Tags,
			},
			{
				Title:       "徽标",
				Description: "数字徽标（超过 99 显示 99+）与红点徽标。",
				Code:        samples.Extract(demoSrc, "badge"),
				View:        BadgeDemo,
			},
			{
				Title:       "状态徽标",
				Description: "BadgeStatus 彩点 + 文字表达行状态。",
				Code:        samples.Extract(demoSrc, "badgestatus"),
				View:        BadgeStatusDemo,
				Page:        "Badge",
			},
			{
				Title:       "头像",
				Description: "文字头像，尺寸随密度缩放。",
				Code:        samples.Extract(demoSrc, "avatar"),
				View:        AvatarDemo,
			}, {
				Title:       "卡片",
				Description: "标题 + 内容 + 头部附加 + 底部操作区。",
				Code:        samples.Extract(demoSrc, "card"),
				View:        CardDemo,
			},
			{
				Title:       "空状态与结果页",
				Description: "Empty 插画 + 描述 + 操作区；Result 四种状态图标 + 标题 + 副标题。",
				Code:        samples.Extract(demoSrc, "emptyresult"),
				View:        EmptyResultDemo,
			},
			{
				Title:       "骨架屏与统计数值",
				Description: "Skeleton 静态占位（头像/标题/段落）；Statistic 大字号数值 + 前缀后缀 + 涨跌趋势。",
				Code:        samples.Extract(demoSrc, "skeletonstat"),
				View:        SkeletonStatDemo,
			},
			{
				Title:       "描述列表与时间轴",
				Description: "Descriptions 标签/值成对布局（可带外框）；Timeline 节点与连接线。",
				Code:        samples.Extract(demoSrc, "desctimeline"),
				View:        DescTimelineDemo,
			},
			{
				Title:       "时间轴待办节点",
				Description: "末尾追加空心灰点，表示尚未发生的步骤。",
				Code:        samples.Extract(demoSrc, "timelinepending"),
				View:        TimelinePendingNodeDemo,
				Page:        "Timeline",
			},
			{
				Title:       "数值格式化",
				Description: "StatisticFormatter 接管数值渲染（字节单位）。",
				Code:        samples.Extract(demoSrc, "statisticformat"),
				View:        StatisticFormatDemo,
				Page:        "Statistic",
			},
			{
				Title:       "折叠面板",
				Description: "Collapse 头部点击展开/收起，支持手风琴模式与默认展开。",
				Code:        samples.Extract(demoSrc, "collapse"),
				View:        CollapseDemo,
			},
			{
				Title:       "列表",
				Description: "List 虚拟滚动列表，行选中态由调用方持有。",
				Code:        samples.Extract(demoSrc, "list"),
				View:        ListDemo,
			},
			{
				Title:       "图片",
				Description: "ImageEl 可指定宽度，点击后在模态框中放大预览。",
				Code:        samples.Extract(demoSrc, "image"),
				View:        ImageDemo,
			},
			{
				Title:       "折叠块与电平条",
				Description: "Collapsible / Accordion 原生折叠动画；Meter 按阈值变色。",
				Code:        samples.Extract(demoSrc, "accordion"),
				View:        AccordionDemo,
			},
			{
				Title:       "锚点、瀑布流与边框流光",
				Description: "Anchor 目录高亮、Masonry 多列瀑布流、BorderBeam 渐变流光边框。",
				Code:        samples.Extract(demoSrc, "masonry"),
				View:        MasonryDemo,
			},
			{
				Title:       "额外操作与操作栏",
				Description: "CardExtra 放右上角操作，CardActions 放底部按钮栏。",
				Code:        samples.Extract(demoSrc, "cardextra"),
				View:        CardExtraDemo,
				Page:        "Card",
			},
			{
				Title:       "前缀后缀与趋势",
				Description: "Statistic 支持前缀后缀、精度与升降趋势。",
				Code:        samples.Extract(demoSrc, "statisticrich"),
				View:        StatisticRichDemo,
				Page:        "Statistic",
			},
			{
				Title:       "带边框描述列表",
				Description: "DescriptionsBordered 加边框，Columns 控制每行列数。",
				Code:        samples.Extract(demoSrc, "descbordered"),
				View:        DescBorderedDemo,
				Page:        "Descriptions",
			},
			{
				Title:       "进行中节点",
				Description: "TimelinePending 追加进行中节点。",
				Code:        samples.Extract(demoSrc, "timelinepending"),
				View:        TimelinePendingNodeDemo,
				Page:        "Timeline",
			},
			{
				Title:       "自定义空状态",
				Description: "EmptyDescription 与 EmptyFooter 自定义文案与操作。",
				Code:        samples.Extract(demoSrc, "emptycustom"),
				View:        EmptyCustomDemo,
				Page:        "Empty",
			},
			{
				Title:       "四种结果页",
				Description: "Result 的成功 / 警告 / 失败等状态。",
				Code:        samples.Extract(demoSrc, "resulttypes"),
				View:        ResultTypesDemo,
				Page:        "Result",
			},
			{
				Title:       "骨架屏组合",
				Description: "骨架屏可组合头像、标题与多行段落。",
				Code:        samples.Extract(demoSrc, "skeletoncombo"),
				View:        SkeletonComboDemo,
				Page:        "Skeleton",
			},
			{
				Title:       "圆点徽标",
				Description: "BadgeDot 只显示小红点，适合有新内容提示。",
				Code:        samples.Extract(demoSrc, "badgedot"),
				View:        BadgeDotDemo,
				Page:        "Badge",
			},
			{
				Title:       "浮动按钮偏移",
				Description: "FloatButtonOffset 控制右下角偏移量。",
				Code:        samples.Extract(demoSrc, "floatoffset"),
				View:        FloatOffsetDemo,
				Page:        "FloatButton",
			},
			{
				Title:       "手风琴折叠",
				Description: "CollapseAccordion 同时只展开一项。",
				Code:        samples.Extract(demoSrc, "collapseaccordion"),
				View:        CollapseAccordionDemo,
				Page:        "Collapse",
			},
			{
				Title:       "图片预览开关",
				Description: "ImagePreview 关闭点击放大，ImageMaxWidth 限制最大宽度。",
				Code:        samples.Extract(demoSrc, "imagepreview"),
				View:        ImagePreviewDemo,
				Page:        "Image",
			},
			{
				Title:       "纯展示列表",
				Description: "List 不带选中态，仅按行渲染内容。",
				Code:        samples.Extract(demoSrc, "listplain"),
				View:        ListPlainDemo,
				Page:        "List",
			},
			{
				Title:       "千分位格式",
				Description: "StatisticFormatter 自定义数字格式（如千分位）。",
				Code:        samples.Extract(demoSrc, "statfmt"),
				View:        StatFormatterDemo,
				Page:        "Statistic",
			},
			{
				Title:       "可关闭标签",
				Description: "TagClosable 点击 × 移除标签。",
				Code:        samples.Extract(demoSrc, "tagclosable"),
				View:        TagClosableDemo,
				Page:        "Tag",
			},
			{
				Title:       "超长计数",
				Description: "Badge 超过上限显示 99+。",
				Code:        samples.Extract(demoSrc, "badgeoverflow"),
				View:        BadgeOverflowDemo,
				Page:        "Badge",
			},
			{
				Title:       "单列描述",
				Description: "DescriptionsColumns(1) 纵向排列字段。",
				Code:        samples.Extract(demoSrc, "desc1"),
				View:        DescSingleDemo,
				Page:        "Descriptions",
			},
			{
				Title:       "默认展开折叠",
				Description: "CollapseDefaultOpen 指定默认展开的面板。",
				Code:        samples.Extract(demoSrc, "collapsedefault"),
				View:        CollapseDefaultDemo,
				Page:        "Collapse",
			},
			{
				Title:       "关闭彩色标签",
				Description: "TagClosable 配合语义色的可关闭标签。",
				Code:        samples.Extract(demoSrc, "tagclosemagenta"),
				View:        TagCloseMagentaDemo,
				Page:        "Tag",
			},
			{
				Title:       "两位精度",
				Description: "StatisticPrecision 控制小数位。",
				Code:        samples.Extract(demoSrc, "statprec"),
				View:        StatPrecisionDemo,
				Page:        "Statistic",
			},
			{
				Title:       "带标题描述",
				Description: "DescriptionsTitle 加列表标题。",
				Code:        samples.Extract(demoSrc, "desctitle"),
				View:        DescTitleDemo,
				Page:        "Descriptions",
			},
			{
				Title:       "骨架屏行数",
				Description: "SkeletonRows 控制段落行数。",
				Code:        samples.Extract(demoSrc, "skeletonrows"),
				View:        SkeletonRowsDemo,
				Page:        "Skeleton",
			},
			{
				Title:       "金色与青色标签",
				Description: "TagGold / TagCyan 扩展色系。",
				Code:        samples.Extract(demoSrc, "taggold"),
				View:        TagGoldDemo,
				Page:        "Tag",
			},
			{
				Title:       "仅标题骨架",
				Description: "SkeletonTitle 只占一行标题占位。",
				Code:        samples.Extract(demoSrc, "skeltitle"),
				View:        SkelTitleDemo,
				Page:        "Skeleton",
			},
			{
				Title:       "外链文本",
				Description: "Hyperlink 渲染可点击外链样式。",
				Code:        samples.Extract(demoSrc, "hyperlink"),
				View:        HyperlinkDemo,
				Page:        "Hyperlink",
			},
			{
				Title:       "三列描述",
				Description: "DescriptionsColumns(3) 三列排布。",
				Code:        samples.Extract(demoSrc, "desc3"),
				View:        Desc3Demo,
				Page:        "Descriptions",
			},
			{
				Title:       "四列描述",
				Description: "DescriptionsColumns(4) 四列字段。",
				Code:        samples.Extract(demoSrc, "desc4"),
				View:        Desc4Demo,
				Page:        "Descriptions",
			},
			{
				Title:       "默认空状态",
				Description: "Empty 不传任何选项的默认形态。",
				Code:        samples.Extract(demoSrc, "emptydefault"),
				View:        EmptyDefaultDemo,
				Page:        "Empty",
			},
			{
				Title:       "无边框卡片",
				Description: "CardBordered(false) 去边框，用阴影分层。",
				Code:        samples.Extract(demoSrc, "cardnoborder"),
				View:        CardNoBorderDemo,
				Page:        "Card",
			},
			{
				Title:       "悬浮抬升",
				Description: "CardHoverable 悬停加深阴影。",
				Code:        samples.Extract(demoSrc, "cardhover"),
				View:        CardHoverDemo,
				Page:        "Card",
			},
			{
				Title:       "透明折叠",
				Description: "CollapseGhost 去背景与边框，嵌在卡片内更轻。",
				Code:        samples.Extract(demoSrc, "collapseghost"),
				View:        CollapseGhostDemo,
				Page:        "Collapse",
			},
			{
				Title:       "列表多选",
				Description: "ListSelection 记录多选集合，配合计数展示。",
				Code:        samples.Extract(demoSrc, "listmulti"),
				View:        ListMultiDemo,
				Page:        "List",
			},
			{
				Title:       "锚点宽度",
				Description: "AnchorWidth 收窄目录宽度，适合窄侧栏。",
				Code:        samples.Extract(demoSrc, "anchorwidth"),
				View:        AnchorWidthDemo,
				Page:        "Anchor",
			},
			{
				Title:       "紧凑卡片",
				Description: "CardSmall 收紧头尾与内容区留白，适合列表里的信息卡。",
				Code:        samples.Extract(demoSrc, "cardsmall"),
				View:        CardSmallDemo,
				Page:        "Card",
			},
			{
				Title:       "彩色时间轴",
				Description: "TimelineItem.Color 用语义色标记节点状态。",
				Code:        samples.Extract(demoSrc, "timelinecolors"),
				View:        TimelineColorsDemo,
				Page:        "Timeline",
			},
			{
				Title:       "标题带边框",
				Description: "DescriptionsTitle 与 Bordered 组合的完整信息卡。",
				Code:        samples.Extract(demoSrc, "desccombo"),
				View:        DescComboDemo,
				Page:        "Descriptions",
			},
			{
				Title:       "纯内容卡片",
				Description: "Card 不传标题时只渲染内容区，适合嵌套在栅格里。",
				Code:        samples.Extract(demoSrc, "cardbodyonly"),
				View:        CardBodyOnlyDemo,
				Page:        "Card",
			},
		},
	}
}

// sample:tags
func Tags(c *ui.Context) {
	row := ui.Row(c).Gap(8).Wrap()
	row.Children(func() {
		widgets.Tag(c, "默认")
		widgets.Tag(c, "成功", widgets.TagSuccess())
		widgets.Tag(c, "警告", widgets.TagWarning())
		widgets.Tag(c, "错误", widgets.TagError())
		widgets.Tag(c, "品牌", widgets.TagPrimary())
		widgets.Tag(c, "洋红", widgets.TagMagenta())
		widgets.Tag(c, "青色", widgets.TagCyan())
		widgets.Tag(c, "金色", widgets.TagGold())
	})
}

// /sample

// sample:badge
func BadgeDemo(c *ui.Context) {
	// 顶部留出徽标一半高度的空隙：徽标是 Overlay 骑角绘制，
	// 不留空隙会溢出卡片、叠到页头文字上。
	row := ui.Row(c).Gap(24).AlignItems(ui.Center).PaddingY(c.Theme().Space(3))
	row.Children(func() {
		widgets.Badge(c, 5, func() { widgets.Button(c, "消息") })
		widgets.Badge(c, 120, func() { widgets.Button(c, "通知") })
		widgets.BadgeDot(c, func() { widgets.AvatarEl(c, "李") })
	})
}

// /sample

// sample:badgestatus
func BadgeStatusDemo(c *ui.Context) {
	col := ui.Column(c).Gap(c.Theme().Space(2))
	col.Children(func() {
		widgets.BadgeStatus(c, widgets.BadgeStatusSuccess, "运行中")
		widgets.BadgeStatus(c, widgets.BadgeStatusProcessing, "部署中")
		widgets.BadgeStatus(c, widgets.BadgeStatusWarning, "待审核")
		widgets.BadgeStatus(c, widgets.BadgeStatusError, "已失败")
		widgets.BadgeStatus(c, widgets.BadgeStatusDefault, "已下线")
	})
}

// /sample

// sample:avatar
func AvatarDemo(c *ui.Context) {
	row := ui.Row(c).Gap(12).AlignItems(ui.Center)
	row.Children(func() {
		widgets.AvatarEl(c, "李")
		widgets.AvatarEl(c, "王")
		widgets.AvatarEl(c, "Chen")
	})
}

// /sample

// sample:card
func CardDemo(c *ui.Context) {
	widgets.Card(c, "卡片标题",
		func() {
			widgets.Paragraph(c, "这是卡片的内容区，可以放任意控件。")
			widgets.Paragraph(c, "支持头部附加与底部操作区。", widgets.Secondary())
		},
		widgets.CardExtra(func(c *ui.Context) {
			widgets.Button(c, "更多", widgets.Text())
		}),
		widgets.CardActions(func(c *ui.Context) {
			widgets.Button(c, "取消")
			widgets.Button(c, "确定", widgets.Primary())
		}))
}

// /sample

// sample:emptyresult
func EmptyResultDemo(c *ui.Context) {
	t := c.Theme()
	// 纵向堆叠：Row 内百分比宽度子元素会被压缩，标题被迫截断；
	// 堆叠后每个 Result 占满整行宽度。
	col := ui.Column(c).FillWidth().Gap(t.Space(4))
	col.Children(func() {
		widgets.Empty(c, widgets.EmptyFooter(func(c *ui.Context) {
			widgets.Button(c, "新建", widgets.Primary())
		}))
		widgets.Result(c, widgets.ResultSuccess, "操作成功",
			widgets.ResultSubTitle("订单已提交"))
		widgets.Result(c, widgets.ResultError, "提交失败",
			widgets.ResultExtra(func(c *ui.Context) {
				widgets.Button(c, "重试", widgets.Primary())
			}))
	})
}

// /sample

// sample:skeletonstat
func SkeletonStatDemo(c *ui.Context) {
	t := c.Theme()
	col := ui.Column(c).Gap(t.Space(4))
	col.Children(func() {
		widgets.Skeleton(c, widgets.SkeletonAvatar(true), widgets.SkeletonRows(3))
		row := ui.Row(c).Gap(t.Space(6))
		row.Children(func() {
			widgets.Statistic(c, "销售额", 126560,
				widgets.StatisticPrefix("¥"), widgets.StatisticTrendUp())
			widgets.Statistic(c, "转化率", 12.3,
				widgets.StatisticSuffix("%"), widgets.StatisticPrecision(1),
				widgets.StatisticTrendDown())
		})
	})
}

// /sample

// sample:desctimeline
func DescTimelineDemo(c *ui.Context) {
	t := c.Theme()
	// 紧凑间距：Descriptions + Timeline 合计高度需在预览面板内完整
	// 展示（含末项），不留被底边截断的半行。描述 3 列压成单行，
	// 时间轴 3 项，保证 800px 视口下完整收尾。
	col := ui.Column(c).FillWidth().Gap(t.Space(1))
	col.Children(func() {
		widgets.Descriptions(c, []widgets.DescriptionItem{
			{Label: "用户名", Value: "张三"},
			{Label: "手机号", Value: "13800000000"},
			{Label: "状态", Value: "已启用"},
		}, widgets.DescriptionsColumns(3),
			widgets.DescriptionsBordered(true))
		widgets.Timeline(c, []widgets.TimelineItem{
			{Title: "创建订单", Description: "2026-11-27 09:00"},
			{Title: "已支付", Description: "2026-11-27 09:05", Color: widgets.TimelineGreen},
			{Title: "已完成", Color: widgets.TimelineGray},
		})
	})
}

// /sample

// sample:timelinepending
func TimelinePendingDemo(c *ui.Context) {
	widgets.Timeline(c, []widgets.TimelineItem{
		{Title: "提交订单", Description: "09:00"},
		{Title: "支付完成", Description: "09:05", Color: widgets.TimelineGreen},
		{Title: "仓库拣货", Description: "10:20", Color: widgets.TimelineBlue},
	}, widgets.TimelinePending("待收货"))
}

// /sample

// sample:statisticformat
func StatisticFormatDemo(c *ui.Context) {
	t := c.Theme()
	// 自定义格式化：字节数按 1024 进位，保留一位小数。
	humanBytes := func(v float64) string {
		units := []string{"B", "KB", "MB", "GB"}
		i := 0
		for v >= 1024 && i < len(units)-1 {
			v /= 1024
			i++
		}
		return fmt.Sprintf("%.1f %s", v, units[i])
	}
	row := ui.Row(c).Gap(t.Space(6))
	row.Children(func() {
		widgets.Statistic(c, "磁盘占用", 3565158.4, widgets.StatisticFormatter(humanBytes))
		widgets.Statistic(c, "订单数", 126560, widgets.StatisticTrendUp())
	})
}

// /sample

// sample:collapse
func CollapseDemo(c *ui.Context) {
	widgets.Collapse(c, []widgets.CollapseItem{
		{Header: "基础设置", Content: func() {
			widgets.Paragraph(c, "这里是基础设置的内容。")
		}},
		{Header: "高级设置", Content: func() {
			widgets.Paragraph(c, "这里是高级设置的内容。")
		}},
	}, widgets.CollapseAccordion(true), widgets.CollapseDefaultOpen("基础设置"))
}

// /sample

// sample:list
func ListDemo(c *ui.Context) {
	items := []string{"苹果", "香蕉", "橙子", "葡萄"}
	host := ui.Column(c).FillWidth()
	state := ui.Local(host, "ant.sample.display.list", func() ui.ListState { return ui.ListState{} })
	chosen := ui.Local(host, "ant.sample.display.chosen", func() int { return -1 })
	host.Children(func() {
		widgets.List(c, state, len(items), func(i int) {
			widgets.Paragraph(c, items[i])
		}, widgets.ListSelected(chosen))
	})
}

// /sample

// pictureSVG 是 Image 示例用的风景占位图（蓝天、太阳与山丘）。
const pictureSVG = `<?xml version="1.0" encoding="utf-8"?><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 160 120"><rect width="160" height="120" fill="#e6f4ff"/><circle cx="118" cy="34" r="16" fill="#ffd666"/><path d="M0 96 L44 50 L84 96 Z" fill="#95de64"/><path d="M50 96 L100 38 L160 96 Z" fill="#52c41a"/><rect y="96" width="160" height="24" fill="#d9f7be"/></svg>`

// sample:image
func ImageDemo(c *ui.Context) {
	svg, err := ui.ParseSVG([]byte(pictureSVG))
	if err != nil {
		return
	}
	row := ui.Row(c).Gap(c.Theme().Space(4)).AlignItems(ui.Center)
	row.Children(func() {
		widgets.ImageEl(c, svg, widgets.ImageWidth(14))
		widgets.ImageEl(c, svg, widgets.ImageWidth(22), widgets.ImagePreview(false))
	})
}

// /sample

// sample:accordion
func AccordionDemo(c *ui.Context) {
	host := ui.Column(c).FillWidth().Gap(c.Theme().Space(3))
	open := ui.Local(host, "ant.sample.display.collapsible", func() bool { return true })
	general := ui.Local(host, "ant.sample.display.accordion", func() bool { return false })
	host.Children(func() {
		widgets.Collapsible(c, "高级设置（单个折叠块）", open, func() {
			widgets.Paragraph(c, "带展开/收起动画，状态由调用方持有。")
		})
		widgets.Accordion(c, func() {
			widgets.AccordionItem(c, "常规", general, func() {
				widgets.Paragraph(c, "常规设置内容")
			})
			widgets.AccordionItem(c, "隐私", new(bool), func() {
				widgets.Paragraph(c, "隐私设置内容")
			})
		})
		// 电平条加与折叠面板一致的水平内边距，避免比上方面板更宽。
		meterRow := ui.Column(c).FillWidth().PaddingX(c.Theme().Space(2))
		meterRow.Children(func() {
			widgets.Meter(c, 72, widgets.MeterLevels(&ui.MeterLevels{Warning: 60, Critical: 85}))
		})
	})
}

// /sample

// sample:masonry
func MasonryDemo(c *ui.Context) {
	host := ui.Column(c).FillWidth().Gap(c.Theme().Space(3))
	active := ui.Local(host, "ant.sample.display.anchor", func() int { return 0 })
	host.Children(func() {
		row := ui.Row(c).FillWidth().Gap(c.Theme().Space(4)).AlignItems(ui.Start)
		row.Children(func() {
			widgets.Anchor(c, []widgets.AnchorItem{
				{ID: "intro", Label: "介绍"},
				{ID: "usage", Label: "用法"},
				{ID: "api", Label: "API"},
			}, active, func(id string) {})
			widgets.BorderBeam(c, func() {
				widgets.Masonry(c, 2, []func(*ui.Context){
					func(c *ui.Context) { widgets.Card(c, "卡片一", func() { widgets.Paragraph(c, "瀑布流内容") }) },
					func(c *ui.Context) { widgets.Card(c, "卡片二", func() { widgets.Paragraph(c, "瀑布流内容") }) },
					func(c *ui.Context) { widgets.Card(c, "卡片三", func() { widgets.Paragraph(c, "瀑布流内容") }) },
				})
			}).Grow(1)
		})
	})
}

// /sample

// sample:cardextra
func CardExtraDemo(c *ui.Context) {
	host := ui.Column(c).FillWidth()
	host.Children(func() {
		widgets.Card(c, "项目概况", func() {
			widgets.Paragraph(c, "本周提交 42 次，合并 7 个 PR。")
		}, widgets.CardExtra(func(c *ui.Context) {
			widgets.Button(c, "更多", widgets.Size(widgets.Small), widgets.Text())
		}), widgets.CardActions(func(c *ui.Context) {
			row := ui.Row(c).Gap(c.Theme().Space(4))
			row.Children(func() {
				widgets.Button(c, "编辑", widgets.Size(widgets.Small), widgets.Text())
				widgets.Button(c, "分享", widgets.Size(widgets.Small), widgets.Text())
			})
		}))
	})
}

// /sample

// sample:statisticrich
func StatisticRichDemo(c *ui.Context) {
	row := ui.Row(c).Gap(c.Theme().Space(10)).Wrap()
	row.Children(func() {
		widgets.Statistic(c, "销售额", 126560, widgets.StatisticPrefix("¥"), widgets.StatisticPrecision(0))
		widgets.Statistic(c, "环比", 12.3, widgets.StatisticSuffix("%"), widgets.StatisticTrendUp())
		widgets.Statistic(c, "同比", 3.2, widgets.StatisticSuffix("%"), widgets.StatisticTrendDown())
	})
}

// /sample

// sample:descbordered
func DescBorderedDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		widgets.Descriptions(c, []widgets.DescriptionItem{
			{Label: "用户名", Value: "李双全"},
			{Label: "手机号", Value: "138 0000 0000"},
			{Label: "部门", Value: "平台研发"},
			{Label: "状态", Value: "在职"},
		}, widgets.DescriptionsBordered(true), widgets.DescriptionsColumns(2))
	})
}

// /sample

// sample:timelinepending
func TimelinePendingNodeDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		widgets.Timeline(c, []widgets.TimelineItem{
			{Title: "创建订单", Description: "2026-11-27 09:00"},
			{Title: "支付完成", Description: "2026-11-27 09:05"},
		}, widgets.TimelinePending("等待发货"))
	})
}

// /sample

// sample:emptycustom
func EmptyCustomDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().AlignItems(ui.Center)
	col.Children(func() {
		widgets.Empty(c,
			widgets.EmptyDescription("还没有任何项目，先创建第一个吧"),
			widgets.EmptyFooter(func(c *ui.Context) {
				widgets.Button(c, "新建项目", widgets.Primary())
			}),
		)
	})
}

// /sample

// sample:resulttypes
func ResultTypesDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(4))
	col.Children(func() {
		widgets.Result(c, widgets.ResultSuccess, "提交成功", widgets.ResultSubTitle("审批已通过"))
		widgets.Result(c, widgets.ResultWarning, "存在风险", widgets.ResultSubTitle("请复核后再提交"))
		widgets.Result(c, widgets.ResultError, "提交失败", widgets.ResultSubTitle("网络异常，请重试"))
	})
}

// /sample

// sample:skeletoncombo
func SkeletonComboDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(6))
	col.Children(func() {
		widgets.Skeleton(c, widgets.SkeletonAvatar(true), widgets.SkeletonTitle(true), widgets.SkeletonRows(2))
		widgets.Skeleton(c, widgets.SkeletonRows(4))
	})
}

// /sample

// sample:badgedot
func BadgeDotDemo(c *ui.Context) {
	// 红点同为 Overlay 骑角绘制，顶部留出空隙避免溢出卡片。
	row := ui.Row(c).Gap(c.Theme().Space(6)).AlignItems(ui.Center).PaddingY(c.Theme().Space(3))
	row.Children(func() {
		widgets.BadgeDot(c, func() { widgets.Button(c, "消息") })
		widgets.BadgeDot(c, func() { widgets.Tag(c, "新版本") })
	})
}

// /sample

// sample:floatoffset
func FloatOffsetDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Height(c.Theme().Space(40))
	col.Children(func() {
		// 按钮固定在窗口右下角，卡片里只放说明：两个示例的偏移不同，
		// 才不会在同一角落互相遮挡（默认 6，本示例上移到 20）。
		widgets.Paragraph(c, "按钮固定在窗口右下角；本示例距底边上移到 80px。", widgets.Secondary())
		widgets.FloatButton(c, "帮助", func() {}, widgets.FloatButtonOffset(6, 20))
	})
}

// /sample

// sample:collapseaccordion
func CollapseAccordionDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		widgets.Collapse(c, []widgets.CollapseItem{
			{Header: "账号设置", Content: func() { widgets.Paragraph(c, "修改邮箱与密码。") }},
			{Header: "通知设置", Content: func() { widgets.Paragraph(c, "选择接收哪些通知。") }},
			{Header: "隐私设置", Content: func() { widgets.Paragraph(c, "管理数据与授权。") }},
		}, widgets.CollapseAccordion(true))
	})
}

// /sample

// sample:imagepreview
func ImagePreviewDemo(c *ui.Context) {
	svg, err := ui.ParseSVG([]byte(pictureSVG))
	if err != nil {
		return
	}
	row := ui.Row(c).Gap(c.Theme().Space(4)).AlignItems(ui.Center)
	row.Children(func() {
		widgets.ImageEl(c, svg, widgets.ImageWidth(16), widgets.ImageMaxWidth(16))
		widgets.ImageEl(c, svg, widgets.ImageWidth(16), widgets.ImagePreview(false))
	})
}

// /sample

// sample:listplain
func ListPlainDemo(c *ui.Context) {
	items := []string{"设计评审", "接口联调", "回归测试"}
	host := ui.Column(c).FillWidth()
	state := ui.Local(host, "ant.sample.display.listplain", func() ui.ListState { return ui.ListState{} })
	host.Children(func() {
		widgets.List(c, state, len(items), func(i int) {
			widgets.Paragraph(c, items[i])
		})
	})
}

// /sample

// sample:statfmt
func StatFormatterDemo(c *ui.Context) {
	row := ui.Row(c).Gap(c.Theme().Space(10)).Wrap()
	row.Children(func() {
		formatter := func(v float64) string { return fmt.Sprintf("%.0f 万", v/10000) }
		widgets.Statistic(c, "访问量", 1265600, widgets.StatisticFormatter(formatter))
	})
}

// /sample

// sample:tagclosable
func TagClosableDemo(c *ui.Context) {
	col := ui.Column(c)
	tags := ui.Local(col, "ant.sample.display.tagclose", func() []string { return []string{"北京", "上海", "广州"} })
	col.Children(func() {
		row := ui.Row(c).Gap(c.Theme().Space(2)).Wrap()
		row.Children(func() {
			for i := len(*tags) - 1; i >= 0; i-- {
				idx := i
				widgets.Tag(c, (*tags)[idx], widgets.TagPrimary(), widgets.TagClosable(func() {
					*tags = append((*tags)[:idx], (*tags)[idx+1:]...)
				}))
			}
		})
	})
}

// /sample

// sample:badgeoverflow
func BadgeOverflowDemo(c *ui.Context) {
	// 顶部留出徽标一半高度的空隙，避免 99+ 徽标溢出卡片。
	row := ui.Row(c).Gap(c.Theme().Space(6)).AlignItems(ui.Center).PaddingY(c.Theme().Space(3))
	row.Children(func() {
		widgets.Badge(c, 128, func() { widgets.Button(c, "评论") })
		widgets.Badge(c, 9, func() { widgets.Button(c, "更新") })
	})
}

// /sample

// sample:desc1
func DescSingleDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		widgets.Descriptions(c, []widgets.DescriptionItem{
			{Label: "项目名", Value: "mygo-antdesign"},
			{Label: "维护者", Value: "李双全"},
			{Label: "许可", Value: "MIT"},
		}, widgets.DescriptionsColumns(1))
	})
}

// /sample

// sample:collapsedefault
func CollapseDefaultDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		widgets.Collapse(c, []widgets.CollapseItem{
			{Key: "a", Header: "默认展开项", Content: func() { widgets.Paragraph(c, "这一项默认展开。") }},
			{Key: "b", Header: "默认收起项", Content: func() { widgets.Paragraph(c, "这一项默认收起。") }},
		}, widgets.CollapseDefaultOpen("a"))
	})
}

// /sample

// sample:tagclosemagenta
func TagCloseMagentaDemo(c *ui.Context) {
	col := ui.Column(c)
	items := ui.Local(col, "ant.sample.display.tagm", func() []string { return []string{"紧急", "待评审", "已上线"} })
	col.Children(func() {
		row := ui.Row(c).Gap(c.Theme().Space(2)).Wrap()
		row.Children(func() {
			for i := len(*items) - 1; i >= 0; i-- {
				idx := i
				label := (*items)[idx]
				opt := widgets.TagMagenta()
				if idx == len(*items)-1 {
					opt = widgets.TagSuccess()
				}
				widgets.Tag(c, label, opt, widgets.TagClosable(func() {
					*items = append((*items)[:idx], (*items)[idx+1:]...)
				}))
			}
		})
	})
}

// /sample

// sample:statprec
func StatPrecisionDemo(c *ui.Context) {
	row := ui.Row(c).Gap(c.Theme().Space(10)).Wrap()
	row.Children(func() {
		widgets.Statistic(c, "转化率", 12.3456, widgets.StatisticSuffix("%"), widgets.StatisticPrecision(2))
		widgets.Statistic(c, "客单价", 128.5, widgets.StatisticPrefix("¥"), widgets.StatisticPrecision(2))
	})
}

// /sample

// sample:desctitle
func DescTitleDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		widgets.Descriptions(c, []widgets.DescriptionItem{
			{Label: "订单号", Value: "SO-20261129-001"},
			{Label: "金额", Value: "¥ 1,280.00"},
		}, widgets.DescriptionsTitle("订单信息"))
	})
}

// /sample

// sample:skeletonrows
func SkeletonRowsDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(4))
	col.Children(func() {
		widgets.Skeleton(c, widgets.SkeletonRows(3))
	})
}

// /sample

// sample:taggold
func TagGoldDemo(c *ui.Context) {
	row := ui.Row(c).Gap(c.Theme().Space(2)).Wrap()
	row.Children(func() {
		widgets.Tag(c, "待审核", widgets.TagGold())
		widgets.Tag(c, "进行中", widgets.TagCyan())
		widgets.Tag(c, "已归档", widgets.TagMagenta())
	})
}

// /sample

// sample:skeltitle
func SkelTitleDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		// 只留标题占位：不显式给 rows 时 Skeleton 默认 3 行段落，
		// 会和「骨架屏行数」示例渲染成同一个东西。
		widgets.Skeleton(c, widgets.SkeletonTitle(true), widgets.SkeletonRows(0))
	})
}

// /sample

// sample:hyperlink
func HyperlinkDemo(c *ui.Context) {
	col := ui.Column(c).Gap(c.Theme().Space(1))
	col.Children(func() {
		widgets.Hyperlink(c, "Ant Design 官网", "https://ant.design")
		widgets.TextMuted(c, "外链点击后由系统浏览器打开")
	})
}

// /sample

// sample:desc3
func Desc3Demo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		widgets.Descriptions(c, []widgets.DescriptionItem{
			{Label: "主机", Value: "web-01"},
			{Label: "区域", Value: "华东"},
			{Label: "状态", Value: "运行中"},
		}, widgets.DescriptionsColumns(3))
	})
}

// /sample

// sample:desc4
func Desc4Demo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		widgets.Descriptions(c, []widgets.DescriptionItem{
			{Label: "型号", Value: "M2"},
			{Label: "内存", Value: "16 GB"},
			{Label: "硬盘", Value: "512 GB"},
			{Label: "系统", Value: "macOS"},
		}, widgets.DescriptionsColumns(4))
	})
}

// /sample

// sample:emptydefault
func EmptyDefaultDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().AlignItems(ui.Center)
	col.Children(func() {
		widgets.Empty(c)
	})
}

// /sample

// sample:cardnoborder
func CardNoBorderDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		widgets.Card(c, "无边框卡片", func() {
			widgets.Paragraph(c, "去掉描边，仅靠阴影与底色分层。", widgets.Secondary())
		}, widgets.CardBordered(false))
	})
}

// /sample

// sample:cardhover
func CardHoverDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		widgets.Card(c, "悬停查看", func() {
			widgets.Paragraph(c, "鼠标移入时阴影加深。", widgets.Secondary())
		}, widgets.CardHoverable())
	})
}

// /sample

// sample:collapseghost
func CollapseGhostDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		widgets.Collapse(c, []widgets.CollapseItem{
			{Key: "g1", Header: "为什么没有描边？", Content: func() { widgets.Paragraph(c, "ghost 模式下背景与边框透明。") }},
			{Key: "g2", Header: "适合什么场景？", Content: func() { widgets.Paragraph(c, "嵌在卡片或设置面板里时更轻。") }},
		}, widgets.CollapseGhost())
	})
}

// /sample

// sample:listmulti
func ListMultiDemo(c *ui.Context) {
	items := []string{"设计稿评审", "接口联调", "回归测试", "发布上线"}
	host := ui.Column(c).FillWidth().Gap(c.Theme().Space(1))
	state := ui.Local(host, "ant.sample.display.listmulti.state", func() ui.ListState { return ui.ListState{} })
	sel := ui.Local(host, "ant.sample.display.listmulti.sel", func() ui.Selection[int] { return ui.Selection[int]{} })
	host.Children(func() {
		widgets.List(c, state, len(items), func(i int) {
			widgets.Paragraph(c, items[i])
		}, widgets.ListSelection(sel))
		ui.Textf(c, "已选 %d 项", sel.Len()).TextColor(c.Theme().TextMuted)
	})
}

// /sample

// sample:anchorwidth
func AnchorWidthDemo(c *ui.Context) {
	row := ui.Row(c).FillWidth().Gap(c.Theme().Space(4)).AlignItems(ui.Start)
	active := ui.Local(row, "ant.sample.display.anchorw", func() int { return 0 })
	row.Children(func() {
		widgets.Anchor(c, []widgets.AnchorItem{
			{ID: "a1", Label: "概览"},
			{ID: "a2", Label: "明细"},
			{ID: "a3", Label: "设置"},
		}, active, nil, widgets.AnchorWidth(20))
		box := ui.Column(c).Grow(1).Gap(c.Theme().Space(2))
		box.Children(func() {
			ui.Text(c, "右侧内容区").TextColor(c.Theme().Text)
			widgets.Paragraph(c, "锚点宽度由 AnchorWidth 控制。", widgets.Secondary())
		})
	})
}

// /sample

// sample:cardsmall
func CardSmallDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(2))
	col.Children(func() {
		widgets.Card(c, "紧凑卡片", func() {
			widgets.Paragraph(c, "内边距收紧后，一屏能放下更多信息。", widgets.Secondary())
		}, widgets.CardSmall())
		widgets.Card(c, "默认卡片", func() {
			widgets.Paragraph(c, "对比默认留白。", widgets.Secondary())
		})
	})
}

// /sample

// sample:timelinecolors
func TimelineColorsDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		widgets.Timeline(c, []widgets.TimelineItem{
			{Title: "构建通过", Description: "2026-11-29 10:02", Color: widgets.TimelineGreen},
			{Title: "灰度发布", Description: "2026-11-29 10:20", Color: widgets.TimelineBlue},
			{Title: "监控告警", Description: "2026-11-29 10:41", Color: widgets.TimelineRed},
		})
	})
}

// /sample

// sample:desccombo
func DescComboDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		widgets.Descriptions(c, []widgets.DescriptionItem{
			{Label: "订单号", Value: "SO-20261129-001"},
			{Label: "金额", Value: "¥ 1,280.00"},
			{Label: "状态", Value: "已支付"},
			{Label: "下单人", Value: "李双全"},
		}, widgets.DescriptionsTitle("订单详情"), widgets.DescriptionsBordered(true), widgets.DescriptionsColumns(2))
	})
}

// /sample

// sample:cardbodyonly
func CardBodyOnlyDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(2))
	col.Children(func() {
		g := widgets.Grid(c, 2)
		g.Children(func() {
			widgets.Card(c, "", func() { widgets.Paragraph(c, "无标题卡片一") })
			widgets.Card(c, "", func() { widgets.Paragraph(c, "无标题卡片二") })
		})
	})
}

// /sample
