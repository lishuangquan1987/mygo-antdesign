// Package display 提供数据展示类控件的示例。
package display

import (
	_ "embed"
	"fmt"
	"image"
	"image/color"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
	samples "github.com/lishuangquan1987/mygo-antdesign/samples"
)

//go:embed demo.go
var demoSrc string

// Demo 返回数据展示控件的示例集合。
func Demo() samples.WidgetDemo {
	return samples.WidgetDemo{
		Name:     "数据展示",
		Package:  "ant",
		Category: samples.CatDisplay,
		Summary:  "Tag/Badge/Avatar/Card、Empty/Result/Skeleton、Statistic/Descriptions/Timeline 等数据展示控件。",
		Samples: []samples.Sample{
			{
				Title:       "标签",
				Description: "语义色系从主题派生；TagPreset 取色板预设色，TagColor 传任意色值。",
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
				Description: "Empty 插画 + 描述 + 操作区；Result 成功 / 错误两种状态 + 标题 + 副标题。",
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
				Description: "Descriptions 标签/值成对布局（默认无边框，边框见「带边框描述列表」）；Timeline 节点与连接线。",
				Code:        samples.Extract(demoSrc, "desctimeline"),
				View:        DescTimelineDemo,
			},
			{
				Title:       "时间轴待办节点",
				Description: "末尾追加空心灰点，表示尚未发生的步骤。",
				Code:        samples.Extract(demoSrc, "timelinependingnode"),
				View:        TimelinePendingNodeDemo,
				Page:        "Timeline",
			},
			{
				Title:       "数值格式化",
				Description: "字节单位与千分位格式，趋势箭头。",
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
				Description: "Image 可指定宽度，点击后在模态框中放大预览。",
				Code:        samples.Extract(demoSrc, "image"),
				View:        ImageDemo,
			},
			{
				Title:       "折叠块与电平条",
				Description: "Collapsible 单个折叠块带展开 / 收起动画；Accordion 各项独立开合；Meter 按阈值变色。",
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
				Title:       "自定义空状态",
				Description: "EmptyDescription 与 EmptyFooter 自定义文案与操作。",
				Code:        samples.Extract(demoSrc, "emptycustom"),
				View:        EmptyCustomDemo,
				Page:        "Empty",
			},
			{
				Title:       "四种结果页",
				Description: "Result 的成功 / 警告 / 失败 / 信息四种状态。",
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
				Description: "BadgeDot 显示小红点，颜色可用 BadgeColor 覆盖（第三个为成功色）。",
				Code:        samples.Extract(demoSrc, "badgedot"),
				View:        BadgeDotDemo,
				Page:        "Badge",
			},
			{
				Title:       "回到顶部",
				Description: "BackTop 是 Up 图标的圆形悬浮按钮；通常在滚动超过一屏后渲染，点击回到顶部。",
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
				Description: "ImagePreview 关闭点击放大；ImageMaxWidth 限制预览大图的最大宽度（点击第一张查看）。",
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
				Title:       "自定义单位（万）",
				Description: "StatisticFormatter 自定义数字格式（此处把数值换算为「万」）。",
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
				Description: "TagGold / TagCyan / TagMagenta 扩展色系；TagPreset 取色板预设色，TagColor 传任意色值。",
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
				Description: "Link 渲染可点击外链样式。",
				Code:        samples.Extract(demoSrc, "hyperlink"),
				View:        HyperlinkDemo,
				Page:        "Link",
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
				Title:       "空状态",
				Description: "默认形态；EmptyImage 可自定义插画（此处用 Folder 图标）。",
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
				Description: "CardSize(Small) 收紧头尾与内容区留白，适合列表里的信息卡。",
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
			{
				Title:       "头像图片",
				Description: "AvatarImage 传入 *ui.Bitmap 显示图片头像（示例用 image.Image 现生成一张），不传时显示姓名首字母。",
				Code:        samples.Extract(demoSrc, "avatarimage"),
				View:        AvatarImageDemo,
				Page:        "Avatar",
			},
			{
				Title:       "徽标颜色与封顶",
				Description: "BadgeColor 自定义徽标底色（取主题语义色），BadgeOverflow 设置超过多少显示「N+」。",
				Code:        samples.Extract(demoSrc, "badgecolor"),
				View:        BadgeColorDemo,
				Page:        "Badge",
			},
			{
				Title:       "骨架动画",
				Description: "SkeletonActive 开启呼吸动画（系统「减少动态效果」时自动保持静态）。",
				Code:        samples.Extract(demoSrc, "skeletonactive"),
				View:        SkeletonActiveDemo,
				Page:        "Skeleton",
			},
			{
				Title:       "折叠面板受控展开",
				Description: "CollapseActiveKeys 把展开项绑定到调用方的 Key 列表（可做「全部展开 / 收起」），CollapseOnChange 报告变化。",
				Code:        samples.Extract(demoSrc, "collapseactive"),
				View:        CollapseActiveKeysDemo,
				Page:        "Collapse",
			},
		},
	}
}

// sample:tags
func Tags() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Gap(c.Theme().Space(2)), s.Wrap(true))
	row.Children(func() {
		ant.Tag("默认")
		ant.Tag("成功", ant.TagSuccess())
		ant.Tag("警告", ant.TagWarning())
		ant.Tag("错误", ant.TagError())
		ant.Tag("品牌", ant.TagPrimary())
		ant.Tag("洋红", ant.TagMagenta())
		ant.Tag("青色", ant.TagCyan())
		ant.Tag("金色", ant.TagGold())
		ant.Tag("紫色", ant.TagPreset(ant.PresetPurple), ant.TagClosable())
		ant.Tag("自定义色", ant.TagColor(s.Hex("#87d068")))
	})
}

// /sample

// sample:badge
func BadgeDemo() {
	// 顶部留出徽标一半高度的空隙：徽标是 Overlay 骑角绘制，
	// 不留空隙会溢出卡片、叠到页头文字上。
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .PaddingY(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Gap(c.Theme().Space(6)), s.Align(s.Center), s.Padding(c.Theme().Space(3), 0, c.Theme().Space(3), 0))
	row.Children(func() {
		ant.Badge(5, func() { ant.Button("消息") })
		ant.Badge(120, func() { ant.Button("通知") })
		ant.BadgeDot(func() { ant.Avatar("李") })
	})
}

// /sample

// sample:badgestatus
func BadgeStatusDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Gap(c.Theme().Space(2)))
	col.Children(func() {
		ant.BadgeStatus(ant.BadgeStatusSuccess, "运行中")
		ant.BadgeStatus(ant.BadgeStatusProcessing, "部署中")
		ant.BadgeStatus(ant.BadgeStatusWarning, "待审核")
		ant.BadgeStatus(ant.BadgeStatusError, "已失败")
		ant.BadgeStatus(ant.BadgeStatusDefault, "已下线")
	})
}

// /sample

// sample:avatar
func AvatarDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Gap(c.Theme().Space(3)), s.Align(s.Center))
	row.Children(func() {
		// 三档尺寸（24 / 32 / 40）与圆 / 方形；默认灰底白字。
		ant.Avatar("李", ant.AvatarSize(ant.Small))
		ant.Avatar("王")
		ant.Avatar("Chen", ant.AvatarSize(ant.Large))
		ant.Avatar("方", ant.AvatarSquare())
		ant.Avatar("彩", ant.AvatarColor(ant.PresetColor(c.Theme(), ant.PresetGeekblue)))
	})
}

// /sample

// sample:card
func CardDemo() {
	ant.Card("卡片标题",
		func() {
			ant.Paragraph("这是卡片的内容区，可以放任意控件。")
			ant.Paragraph("支持头部附加与底部操作区。", ant.TextSecondary())
		},
		ant.CardExtra(func() {
			ant.Button("更多", ant.ButtonText())
		}),
		ant.CardActions(func() {
			// 底部操作区对齐 antd：两个小号文字按钮（取消 / 确定）。
			ant.Button("取消", ant.ButtonText(), ant.Size(ant.Small))
			ant.Button("确定", ant.ButtonText(), ant.Size(ant.Small))
		}))
}

// /sample

// sample:emptyresult
func EmptyResultDemo() {
	c := ui.Current()
	t := c.Theme()
	// 纵向堆叠：Row 内百分比宽度子元素会被压缩，标题被迫截断；
	// 堆叠后每个 Result 占满整行宽度。
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4)))
	col.Children(func() {
		ant.Empty(ant.EmptyFooter(func() {
			ant.Button("新建", ant.Primary())
		}))
		ant.Result(ant.StatusSuccess, "操作成功",
			ant.ResultSubTitle("订单已提交"))
		ant.Result(ant.StatusError, "提交失败",
			ant.ResultExtra(func() {
				ant.Button("重试", ant.Primary())
			}))
	})
}

// /sample

// sample:skeletonstat
func SkeletonStatDemo() {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Gap(t.Space(4)))
	col.Children(func() {
		ant.Skeleton(ant.SkeletonAvatar(), ant.SkeletonRows(3))
		// TODO(mygo 1.0): .Gap(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.Row().Style(s.Gap(t.Space(6)))
		row.Children(func() {
			ant.Statistic("销售额", 126560,
				ant.StatisticPrefix("¥"), ant.StatisticTrendUp())
			ant.Statistic("转化率", 12.3,
				ant.StatisticSuffix("%"), ant.StatisticPrecision(1),
				ant.StatisticTrendDown())
		})
	})
}

// /sample

// sample:desctimeline
func DescTimelineDemo() {
	c := ui.Current()
	t := c.Theme()
	// 紧凑间距：Descriptions + Timeline 合计高度需在预览面板内完整
	// 展示（含末项），不留被底边截断的半行。描述 3 列压成单行，
	// 时间轴 3 项，保证 800px 视口下完整收尾。
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	col.Children(func() {
		ant.Descriptions([]ant.DescriptionItem{
			{Label: "用户名", Value: "张三"},
			{Label: "手机号", Value: "13800000000"},
			{Label: "状态", Value: "已启用"},
		}, ant.DescriptionsColumns(3))
		ant.Timeline([]ant.TimelineItem{
			{Title: "创建订单", Description: "2026-11-27 09:00"},
			{Title: "已支付", Description: "2026-11-27 09:05", Color: ant.TimelineGreen},
			{Title: "已完成", Color: ant.TimelineGray},
		})
	})
}

// /sample

// sample:statisticformat
func StatisticFormatDemo() {
	c := ui.Current()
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
	// TODO(mygo 1.0): .Gap(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Gap(t.Space(6)))
	row.Children(func() {
		ant.Statistic("磁盘占用", 3565158.4, ant.StatisticFormatter(humanBytes))
		ant.Statistic("订单数", 126560, ant.StatisticTrendUp())
	})
}

// /sample

// sample:collapse
func CollapseDemo() {
	ant.Collapse([]ant.CollapseItem{
		{Header: "基础设置", Content: func() {
			ant.Paragraph("这里是基础设置的内容。")
		}},
		{Header: "高级设置", Content: func() {
			ant.Paragraph("这里是高级设置的内容。")
		}},
	}, ant.CollapseAccordion(), ant.CollapseDefaultOpen([]string{"基础设置"}))
}

// /sample

// sample:list
func ListDemo() {
	items := []string{"苹果", "香蕉", "橙子", "葡萄"}
	host := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
	state := ui.Local(host, "ant.sample.display.list", func() ui.ListState { return ui.ListState{} })
	chosen := ui.Local(host, "ant.sample.display.chosen", func() int { return -1 })
	host.Children(func() {
		ant.List(state, len(items), func(i int) {
			ant.Paragraph(items[i])
		}, ant.ListSelected(chosen))
	})
}

// /sample

// pictureSVG 是 Image 示例用的风景占位图（蓝天、太阳与山丘）。
const pictureSVG = `<?xml version="1.0" encoding="utf-8"?><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 160 120"><rect width="160" height="120" fill="#e6f4ff"/><circle cx="118" cy="34" r="16" fill="#ffd666"/><path d="M0 96 L44 50 L84 96 Z" fill="#95de64"/><path d="M50 96 L100 38 L160 96 Z" fill="#52c41a"/><rect y="96" width="160" height="24" fill="#d9f7be"/></svg>`

// sample:image
func ImageDemo() {
	c := ui.Current()
	svg, err := ui.ParseSVG([]byte(pictureSVG))
	if err != nil {
		return
	}
	// TODO(mygo 1.0): .Gap(c.Theme().Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Gap(c.Theme().Space(4)), s.Align(s.Center))
	row.Children(func() {
		ant.Image(svg, ant.ImageWidth(14))
		ant.Image(svg, ant.ImageWidth(22), ant.ImagePreview(false))
	})
}

// /sample

// sample:accordion
func AccordionDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	host := ui.Column().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(3)))
	// 展开状态默认由控件自己保存，调用方不必声明。需要程序控制（如「全部
	// 展开」按钮）时用 CollapsibleOpen 绑定自己的状态；只要初始展开，用
	// CollapsibleDefaultOpen 即可。
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	appAdvanced := ui.Local(host, "ant.sample.display.collapsible", func() bool { return true })
	host.Children(func() {
		ant.Collapsible("高级设置（单个折叠块）", func() {
			ant.Paragraph("带展开/收起动画，展开状态用 CollapsibleOpen 绑定后可由程序控制。")
		}, ant.CollapsibleOpen(appAdvanced))
		ant.Accordion(func() {
			// 第一项默认展开：折叠态看不出展开后的内容区样式。
			ant.AccordionItem("常规", func() {
				ant.Paragraph("常规设置内容")
			}, ant.CollapsibleDefaultOpen())
			// 不传选项：展开状态由控件自己保存（初始收起）。
			ant.AccordionItem("隐私", func() {
				ant.Paragraph("隐私设置内容")
			})
		})
		// 电平条不加水平内边距：左右边缘与上方折叠面板的边线对齐。本示例经
		// pages.go 的「折叠块与电平条」映射同时作为 Meter 页的示例，不能移除。
		meterRow := ui.Column().Style(s.Width(s.Fill))
		meterRow.Children(func() {
			ant.Meter(72, ant.MeterLevels(&ui.MeterLevels{Warning: 60, Critical: 85}))
		})
	})
}

// /sample

// sample:masonry
func MasonryDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	host := ui.Column().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(3)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	active := ui.Local(host, "ant.sample.display.anchor", func() string { return "intro" })
	picked := ui.Local(host, "ant.sample.display.anchor.picked", func() string { return "" })
	host.Children(func() {
		// TODO(mygo 1.0): .Gap(c.Theme().Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.Row().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(4)), s.Align(s.Start))
		row.Children(func() {
			ant.Anchor(active, []ant.AnchorItem{
				{ID: "intro", Label: "介绍"},
				{ID: "usage", Label: "用法"},
				{ID: "api", Label: "API"},
			}, ant.AnchorOnSelect(func(id string) { *picked = id }))
			ant.BorderBeam(func() {
				// 卡片高度各不相同，才能看出瀑布流「按列均衡分配」的效果。
				ant.Masonry(2, []func(){
					func() {
						ant.Card("介绍", func() {
							ant.Paragraph("瀑布流把高度不一的卡片按列轮流分配，短卡片不会在下方留出大块空白。")
						})
					},
					func() {
						ant.Card("用法", func() {
							ant.Paragraph("传入列数与卡片闭包切片。")
							ant.Paragraph("每个闭包就是一张卡片，内容高度由自己决定。", ant.TextSecondary())
							ant.Paragraph("列数改变时重新分配，不需要额外状态。", ant.TextSecondary())
						})
					},
					func() {
						ant.Card("API", func() {
							ant.Paragraph("Masonry(c, cols, items)")
						})
					},
				})
			}).Grow(1)
		})
		if *picked != "" {
			ant.TextMuted("已点击锚点：" + *picked)
		}
	})
}

// /sample

// sample:cardextra
func CardExtraDemo() {
	host := ui.Column().Style(s.Width(s.Fill))
	host.Children(func() {
		ant.Card("项目概况", func() {
			ant.Paragraph("本周提交 42 次，合并 7 个 PR。")
		}, ant.CardExtra(func() {
			ant.Button("更多", ant.Size(ant.Small), ant.ButtonText())
		}), ant.CardActions(func() {
			// 直接把按钮作为操作栏子项：CardActions 会均分宽度并在相邻项之间画分隔线。
			ant.Button("编辑", ant.Size(ant.Small), ant.ButtonText())
			ant.Button("分享", ant.Size(ant.Small), ant.ButtonText())
		}))
	})
}

// /sample

// sample:statisticrich
func StatisticRichDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Gap(c.Theme().Space(10)), s.Wrap(true))
	row.Children(func() {
		ant.Statistic("销售额", 126560, ant.StatisticPrefix("¥"), ant.StatisticPrecision(0))
		ant.Statistic("环比", 12.3, ant.StatisticSuffix("%"), ant.StatisticTrendUp())
		ant.Statistic("同比", 3.2, ant.StatisticSuffix("%"), ant.StatisticTrendDown())
	})
}

// /sample

// sample:descbordered
func DescBorderedDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		ant.Descriptions([]ant.DescriptionItem{
			{Label: "用户名", Value: "李双全"},
			{Label: "手机号", Value: "138 0000 0000"},
			{Label: "部门", Value: "平台研发"},
			{Label: "状态", Value: "在职"},
		}, ant.DescriptionsBordered(), ant.DescriptionsColumns(2))
	})
}

// /sample

// sample:timelinependingnode
func TimelinePendingNodeDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		ant.Timeline([]ant.TimelineItem{
			{Title: "创建订单", Description: "2026-11-27 09:00"},
			{Title: "支付完成", Description: "2026-11-27 09:05"},
		}, ant.TimelinePending("等待发货"))
	})
}

// /sample

// sample:emptycustom
func EmptyCustomDemo() {
	col := ui.Column().Style(s.Width(s.Fill), s.Align(s.Center))
	col.Children(func() {
		ant.Empty(
			ant.EmptyDescription("还没有任何项目，先创建第一个吧"),
			ant.EmptyFooter(func() {
				ant.Button("新建项目", ant.Primary())
			}),
		)
	})
}

// /sample

// sample:resulttypes
func ResultTypesDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(4)))
	col.Children(func() {
		ant.Result(ant.StatusSuccess, "提交成功", ant.ResultSubTitle("审批已通过"))
		ant.Result(ant.StatusWarning, "存在风险", ant.ResultSubTitle("请复核后再提交"))
		ant.Result(ant.StatusError, "提交失败", ant.ResultSubTitle("网络异常，请重试"))
		ant.Result(ant.StatusInfo, "信息提示", ant.ResultSubTitle("这是一条用于说明的提示信息"))
	})
}

// /sample

// sample:skeletoncombo
func SkeletonComboDemo() {
	// 宿主限宽（80 单位 = 320px）：骨架条铺满整卡（约 900px）时会变成几道
	// 横贯页面的灰杠，看不出「头像 + 标题 + 段落」的组合形态。
	c := ui.Current()
	// TODO(mygo 1.0): .Width(c.Theme().Space(80)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(c.Theme().Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(c.Theme().Space(80)), s.Gap(c.Theme().Space(6)))
	col.Children(func() {
		ant.Skeleton(ant.SkeletonAvatar(), ant.SkeletonTitle(true), ant.SkeletonRows(2))
		ant.Skeleton(ant.SkeletonRows(4))
	})
}

// /sample

// sample:badgedot
func BadgeDotDemo() {
	// 红点同为 Overlay 骑角绘制，顶部留出空隙避免溢出卡片。
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .PaddingY(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Gap(c.Theme().Space(6)), s.Align(s.Center), s.Padding(c.Theme().Space(3), 0, c.Theme().Space(3), 0))
	row.Children(func() {
		ant.BadgeDot(func() { ant.Button("消息") })
		ant.BadgeDot(func() { ant.Tag("新版本") })
		// BadgeColor：红点默认危险色，可用主题色覆盖（如「在线」用成功色）。
		ant.BadgeDot(func() { ant.Avatar("王") }, ant.BadgeColor(s.Palette.Success))
	})
}

// /sample

// sample:floatoffset
func FloatOffsetDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Height(c.Theme().Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Height(c.Theme().Space(40)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	scrolled := ui.Local(col, "ant.sample.float.backtop", func() bool { return true })
	col.Children(func() {
		ant.Paragraph("页面滚动超过一屏后显示回到顶部按钮；这里用一个开关模拟「已滚动」状态。", ant.TextSecondary())
		ant.SwitchWithLabel(scrolled, "已滚动")
		if *scrolled {
			// 默认位置右 24 / 下 48；这里右移 18 单位，给同页反馈组悬浮按钮
			// （右 6 单位）让出位置，避免两枚按钮叠在同一角。点击行为经 FloatOnClick
			// 由调用方滚回顶部。
			ant.BackTop(ant.FloatOffset(18, 12), ant.FloatOnClick(func() { *scrolled = false }))
		}
	})
}

// /sample

// sample:collapseaccordion
func CollapseAccordionDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		ant.Collapse([]ant.CollapseItem{
			{Header: "账号设置", Content: func() { ant.Paragraph("修改邮箱与密码。") }},
			{Header: "通知设置", Content: func() { ant.Paragraph("选择接收哪些通知。") }},
			{Header: "隐私设置", Content: func() { ant.Paragraph("管理数据与授权。") }},
		}, ant.CollapseAccordion())
	})
}

// /sample

// sample:imagepreview
func ImagePreviewDemo() {
	c := ui.Current()
	svg, err := ui.ParseSVG([]byte(pictureSVG))
	if err != nil {
		return
	}
	// TODO(mygo 1.0): .Gap(c.Theme().Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Gap(c.Theme().Space(4)), s.Align(s.Center))
	row.Children(func() {
		// ImageMaxWidth 限制的是点击后「预览大图」的最大宽度（主题单位），不是缩略图：
		// 第一张预览时大图被压到 12 单位宽，比 16 单位宽的缩略图还小，限宽效果一目了然。
		ant.Image(svg, ant.ImageWidth(16), ant.ImageMaxWidth(12))
		// ImagePreview(false)：点击不再放大预览。
		ant.Image(svg, ant.ImageWidth(24), ant.ImagePreview(false))
	})
}

// /sample

// sample:listplain
func ListPlainDemo() {
	items := []string{"设计评审", "接口联调", "回归测试"}
	host := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
	state := ui.Local(host, "ant.sample.display.listplain", func() ui.ListState { return ui.ListState{} })
	host.Children(func() {
		ant.List(state, len(items), func(i int) {
			ant.Paragraph(items[i])
		})
	})
}

// /sample

// sample:statfmt
func StatFormatterDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Gap(c.Theme().Space(10)), s.Wrap(true))
	row.Children(func() {
		formatter := func(v float64) string { return fmt.Sprintf("%.0f 万", v/10000) }
		ant.Statistic("访问量", 1265600, ant.StatisticFormatter(formatter))
	})
}

// /sample

// sample:tagclosable
func TagClosableDemo() {
	c := ui.Current()
	col := ui.Column()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	tags := ui.Local(col, "ant.sample.display.tagclose", func() []string { return []string{"北京", "上海", "广州"} })
	col.Children(func() {
		// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.Row().Style(s.Gap(c.Theme().Space(2)), s.Wrap(true))
		row.Children(func() {
			for i := len(*tags) - 1; i >= 0; i-- {
				idx := i
				ant.Tag((*tags)[idx], ant.TagPrimary(), ant.TagClosable(), ant.TagOnClose(func() {
					*tags = append((*tags)[:idx], (*tags)[idx+1:]...)
				}))
			}
		})
	})
}

// /sample

// sample:badgeoverflow
func BadgeOverflowDemo() {
	// 顶部留出徽标一半高度的空隙，避免 99+ 徽标溢出卡片。
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .PaddingY(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Gap(c.Theme().Space(6)), s.Align(s.Center), s.Padding(c.Theme().Space(3), 0, c.Theme().Space(3), 0))
	row.Children(func() {
		ant.Badge(128, func() { ant.Button("评论") })
		ant.Badge(9, func() { ant.Button("更新") })
	})
}

// /sample

// sample:desc1
func DescSingleDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		ant.Descriptions([]ant.DescriptionItem{
			{Label: "项目名", Value: "mygo-antdesign"},
			{Label: "维护者", Value: "李双全"},
			{Label: "许可", Value: "MIT"},
		}, ant.DescriptionsColumns(1))
	})
}

// /sample

// sample:collapsedefault
func CollapseDefaultDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		ant.Collapse([]ant.CollapseItem{
			{Key: "a", Header: "默认展开项", Content: func() { ant.Paragraph("这一项默认展开。") }},
			{Key: "b", Header: "默认收起项", Content: func() { ant.Paragraph("这一项默认收起。") }},
		}, ant.CollapseDefaultOpen([]string{"a"}))
	})
}

// /sample

// sample:tagclosemagenta
func TagCloseMagentaDemo() {
	c := ui.Current()
	col := ui.Column()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	items := ui.Local(col, "ant.sample.display.tagm", func() []string { return []string{"紧急", "待评审", "已上线"} })
	col.Children(func() {
		// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.Row().Style(s.Gap(c.Theme().Space(2)), s.Wrap(true))
		row.Children(func() {
			for i := len(*items) - 1; i >= 0; i-- {
				idx := i
				label := (*items)[idx]
				opt := ant.TagMagenta()
				if idx == len(*items)-1 {
					opt = ant.TagSuccess()
				}
				ant.Tag(label, opt, ant.TagClosable(), ant.TagOnClose(func() {
					*items = append((*items)[:idx], (*items)[idx+1:]...)
				}))
			}
		})
	})
}

// /sample

// sample:statprec
func StatPrecisionDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Gap(c.Theme().Space(10)), s.Wrap(true))
	row.Children(func() {
		ant.Statistic("转化率", 12.3456, ant.StatisticSuffix("%"), ant.StatisticPrecision(2))
		ant.Statistic("客单价", 128.5, ant.StatisticPrefix("¥"), ant.StatisticPrecision(2))
	})
}

// /sample

// sample:desctitle
func DescTitleDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		ant.Descriptions([]ant.DescriptionItem{
			{Label: "订单号", Value: "SO-20261129-001"},
			{Label: "金额", Value: "¥ 1,280.00"},
		}, ant.DescriptionsTitle("订单信息"))
	})
}

// /sample

// sample:skeletonrows
func SkeletonRowsDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(4)))
	col.Children(func() {
		ant.Skeleton(ant.SkeletonRows(3))
	})
}

// /sample

// sample:taggold
func TagGoldDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Gap(c.Theme().Space(2)), s.Wrap(true))
	row.Children(func() {
		ant.Tag("待审核", ant.TagGold())
		ant.Tag("进行中", ant.TagCyan())
		ant.Tag("已归档", ant.TagMagenta())
	})
}

// /sample

// sample:skeltitle
func SkelTitleDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		// 只留标题占位：不显式给 rows 时 Skeleton 默认 3 行段落，
		// 会和「骨架屏行数」示例渲染成同一个东西。
		ant.Skeleton(ant.SkeletonTitle(true), ant.SkeletonRows(0))
	})
}

// /sample

// sample:hyperlink
func HyperlinkDemo() {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Gap(t.Space(1)))
	col.Children(func() {
		ant.Link("Ant Design 官网", "https://ant.design")
		ant.TextMuted("外链点击后由系统浏览器打开；不带 scheme 的路径在应用内路由跳转")
		// 行内链接与垂直分割线：悬停提亮、按下加深，禁用链接为 25% 文字色。
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center))
		row.Children(func() {
			ant.Paragraph("文本")
			ant.VerticalDivider()
			ant.Link("链接一", "https://ant.design")
			ant.VerticalDivider()
			ant.Link("链接二（禁用）", "https://ant.design", ant.Disabled(true))
		})
	})
}

// /sample

// sample:desc3
func Desc3Demo() {
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		ant.Descriptions([]ant.DescriptionItem{
			{Label: "主机", Value: "web-01"},
			{Label: "区域", Value: "华东"},
			{Label: "状态", Value: "运行中"},
		}, ant.DescriptionsColumns(3))
	})
}

// /sample

// sample:desc4
func Desc4Demo() {
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		ant.Descriptions([]ant.DescriptionItem{
			{Label: "型号", Value: "M2"},
			{Label: "内存", Value: "16 GB"},
			{Label: "硬盘", Value: "512 GB"},
			{Label: "系统", Value: "macOS"},
		}, ant.DescriptionsColumns(4))
	})
}

// /sample

// sample:emptydefault
func EmptyDefaultDemo() {
	// 左：默认插画；右：EmptyImage 自定义插画（此处用 Folder 图标代替）。
	// 两者并排才能看出「默认形态」与「自定义」的差别。
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(4))).Children(func() {
		ui.Column().Style(s.Grow(1)).Children(func() { ant.Empty() })
		ui.Column().Style(s.Grow(1)).Children(func() {
			ant.Empty(ant.EmptyImage(func() {
				ant.Icon(ant.Folder, ant.IconSizeDIP(48), ant.IconColor(s.Palette.TextMuted))
			}))
		})
	})
}

// /sample

// sample:cardnoborder
func CardNoBorderDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		ant.Card("无边框卡片", func() {
			ant.Paragraph("去掉描边，仅靠阴影与底色分层。", ant.TextSecondary())
		}, ant.CardBordered(false))
	})
}

// /sample

// sample:cardhover
func CardHoverDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		ant.Card("悬停查看", func() {
			ant.Paragraph("鼠标移入时阴影加深。", ant.TextSecondary())
		}, ant.CardHoverable())
	})
}

// /sample

// sample:collapseghost
func CollapseGhostDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		ant.Collapse([]ant.CollapseItem{
			{Key: "g1", Header: "为什么没有描边？", Content: func() { ant.Paragraph("ghost 模式下背景与边框透明。") }},
			{Key: "g2", Header: "适合什么场景？", Content: func() { ant.Paragraph("嵌在卡片或设置面板里时更轻。") }},
		}, ant.CollapseGhost())
	})
}

// /sample

// sample:listmulti
func ListMultiDemo() {
	c := ui.Current()
	items := []string{"设计稿评审", "接口联调", "回归测试", "发布上线"}
	// TODO(mygo 1.0): .Gap(c.Theme().Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	host := ui.Column().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(1)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
	state := ui.Local(host, "ant.sample.display.listmulti.state", func() ui.ListState { return ui.ListState{} })
	// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
	sel := ui.Local(host, "ant.sample.display.listmulti.sel", func() ui.Selection[int] { return ui.Selection[int]{} })
	host.Children(func() {
		ant.List(state, len(items), func(i int) {
			ant.Paragraph(items[i])
		}, ant.ListSelection(sel))
		ui.Textf("已选 %d 项", sel.Len()).Style(s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:anchorwidth
func AnchorWidthDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(4)), s.Align(s.Start))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	active := ui.Local(row, "ant.sample.display.anchorw", func() string { return "a1" })
	row.Children(func() {
		ant.Anchor(active, []ant.AnchorItem{
			{ID: "a1", Label: "概览"},
			{ID: "a2", Label: "明细"},
			{ID: "a3", Label: "设置"},
		}, ant.AnchorWidth(20))
		// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		box := ui.Column().Style(s.Grow(1), s.Gap(c.Theme().Space(2)))
		box.Children(func() {
			ui.Text("右侧内容区").Style(s.TextColor(s.Palette.Text))
			ant.Paragraph("锚点宽度由 AnchorWidth 控制。", ant.TextSecondary())
		})
	})
}

// /sample

// sample:cardsmall
func CardSmallDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(2)))
	col.Children(func() {
		ant.Card("紧凑卡片", func() {
			ant.Paragraph("内边距收紧后，一屏能放下更多信息。", ant.TextSecondary())
		}, ant.CardSize(ant.Small))
		ant.Card("默认卡片", func() {
			ant.Paragraph("对比默认留白。", ant.TextSecondary())
		})
	})
}

// /sample

// sample:timelinecolors
func TimelineColorsDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		ant.Timeline([]ant.TimelineItem{
			{Title: "构建通过", Description: "2026-11-29 10:02", Color: ant.TimelineGreen},
			{Title: "灰度发布", Description: "2026-11-29 10:20", Color: ant.TimelineBlue},
			{Title: "监控告警", Description: "2026-11-29 10:41", Color: ant.TimelineRed},
		})
	})
}

// /sample

// sample:desccombo
func DescComboDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		ant.Descriptions([]ant.DescriptionItem{
			{Label: "订单号", Value: "SO-20261129-001"},
			{Label: "金额", Value: "¥ 1,280.00"},
			{Label: "状态", Value: "已支付"},
			{Label: "下单人", Value: "李双全"},
		}, ant.DescriptionsTitle("订单详情"), ant.DescriptionsBordered(), ant.DescriptionsColumns(2))
	})
}

// /sample

// sample:cardbodyonly
func CardBodyOnlyDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(2)))
	col.Children(func() {
		g := ant.Grid(ant.GridColumns(2))
		g.Children(func() {
			ant.Card("", func() { ant.Paragraph("无标题卡片一") })
			ant.Card("", func() { ant.Paragraph("无标题卡片二") })
		})
	})
}

// /sample

// sample:avatarimage
func AvatarImageDemo() {
	// 头像位图来自 *ui.Bitmap；示例用标准库现生成一张渐变图，真实应用中
	// 图片来自文件 / 网络（见 ui.DecodeImage）。
	c := ui.Current()
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			img.Set(x, y, color.RGBA{R: 255, G: uint8(x * 4), B: uint8(y * 4), A: 255})
		}
	}
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	avatar := ui.Local(ui.Column(), "ant.sample.display.avatarbitmap", func() *ui.Bitmap {
		return ui.NewBitmap(img)
	})
	// TODO(mygo 1.0): .Gap(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Gap(c.Theme().Space(3))).Children(func() {
		ant.Avatar("图", ant.AvatarImage(*avatar))
		ant.Avatar("李双全")
	})
}

// /sample

// sample:badgecolor
func BadgeColorDemo() {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Gap(t.Space(4))).Children(func() {
		ant.Badge(5, func() { ant.Button("消息") }, ant.BadgeColor(s.Palette.Success))
		ant.Badge(120, func() { ant.Button("通知") }, ant.BadgeOverflow(999))
	})
}

// /sample

// sample:skeletonactive
func SkeletonActiveDemo() {
	ant.Skeleton(ant.SkeletonAvatar(), ant.SkeletonRows(3), ant.SkeletonActive())
}

// /sample

// sample:collapseactive
func CollapseActiveKeysDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(2))) // 按钮组与折叠面板之间留 8px
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	keys := ui.Local(col, "ant.sample.display.collapse", func() []string { return []string{"basic"} })
	items := []ant.CollapseItem{
		{Key: "basic", Header: "基础设置", Content: func() { ant.Paragraph("名称、描述等基础信息。") }},
		{Key: "advanced", Header: "高级设置", Content: func() { ant.Paragraph("阈值、告警等高级选项。") }},
	}
	col.Children(func() {
		// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(c.Theme().Space(2))).Children(func() {
			ant.Button("全部展开", ant.OnClick(func() { *keys = []string{"basic", "advanced"} }))
			ant.Button("全部收起", ant.OnClick(func() { *keys = nil }))
		})
		ant.Collapse(items, ant.CollapseActiveKeys(keys), ant.CollapseOnChange(func(open []string) {
			ant.Message(fmt.Sprintf("当前展开 %d 项", len(open)))
		}))
	})
}

// /sample
