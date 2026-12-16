// Package nav 提供导航类控件的示例。
package nav

import (
	_ "embed"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
	samples "github.com/lishuangquan1987/mygo-antdesign/samples"
)

//go:embed demo.go
var demoSrc string

// Demo 返回导航控件的示例集合。
func Demo() samples.WidgetDemo {
	return samples.WidgetDemo{
		Name:     "导航",
		Package:  "ant",
		Category: samples.CatNav,
		Summary:  "Breadcrumbs / Tabs / Dropdown / Pagination / Steps。",
		Samples: []samples.Sample{
			{
				Title:       "面包屑与页签",
				Description: "Breadcrumbs 层级导航（最后一项为当前页）；Tabs 页签切换。",
				Code:        samples.Extract(demoSrc, "breadcrumb"),
				View:        BreadcrumbDemo,
			},
			{
				Title:       "卡片式页签",
				Description: "TabsCard 卡片式页签，切换时回报索引。",
				Code:        samples.Extract(demoSrc, "tabscard"),
				View:        TabsCardDemo,
				Page:        "Tabs",
			},
			{
				Title:       "下拉菜单",
				Description: "Dropdown 菜单项、分隔线与危险项。",
				Code:        samples.Extract(demoSrc, "dropdown"),
				View:        DropdownDemo,
				Page:        "Dropdown",
			},
			{
				Title:       "下拉禁用",
				Description: "禁用的下拉触发器，菜单不可唤出。",
				Code:        samples.Extract(demoSrc, "dropdowndisabled"),
				View:        DropdownDisabledDemo,
				Page:        "Dropdown",
			},
			{
				Title:       "分页器",
				Description: "页码窗口折叠为 1 2 3 4 5 … N。",
				Code:        samples.Extract(demoSrc, "pagination"),
				View:        PaginationDemo,
			},
			{
				Title:       "分页器选项",
				Description: "每页条数 + 总数文案 + 禁用态。",
				Code:        samples.Extract(demoSrc, "paginationoptions"),
				View:        PaginationOptionsDemo,
				Page:        "Pagination",
			},
			{
				Title:       "基本",
				Description: "Breadcrumbs 显示层级位置：非末项为可点击链接，末项为当前页。",
				Code:        samples.Extract(demoSrc, "breadcrumbnav"),
				View:        BreadcrumbNavDemo,
				Page:        "Breadcrumbs",
			},
			{
				Title:       "侧栏宽度",
				Description: "SidebarWidth 调整侧栏宽度。",
				Code:        samples.Extract(demoSrc, "sidebarwidth"),
				View:        SidebarWidthDemo,
				Page:        "Sidebar",
			},
			{
				Title:       "分页禁用",
				Description: "PaginationDisabled 整体置灰不可点。",
				Code:        samples.Extract(demoSrc, "paginationdisabled"),
				View:        PaginationDisabledDemo,
				Page:        "Pagination",
			},
			{
				Title:       "基本用法",
				Description: "Steps 默认标题在图标右侧、详情在标题下方；filled / outlined 变体与两档尺寸。",
				Code:        samples.Extract(demoSrc, "steps"),
				View:        StepsDemo,
				Page:        "Steps",
			},
			{
				Title:       "侧栏导航",
				Description: "Sidebar 分区 + 条目 + 选中态，键盘可导航。",
				Code:        samples.Extract(demoSrc, "sidebar"),
				View:        SidebarDemo,
			},
			{
				Title:       "带图标的侧栏",
				Description: "SidebarIcon 在条目左侧显示图标。",
				Code:        samples.Extract(demoSrc, "sidebaricons"),
				View:        SidebarIconsDemo,
			},
			{
				Title:       "总数与页长",
				Description: "PaginationShowTotal 展示总数，PaginationPageSize 控制每页条数。",
				Code:        samples.Extract(demoSrc, "paginationtotal"),
				View:        PaginationTotalDemo,
				Page:        "Pagination",
			},
			{
				Title:       "禁用菜单项",
				Description: "MenuItem.Disabled 置灰单项，仍显示但不可选。",
				Code:        samples.Extract(demoSrc, "dropdowndisableditem"),
				View:        DropdownDisabledItemDemo,
				Page:        "Dropdown",
			},
			{
				Title:       "全部完成",
				Description: "Steps 当前步骤等于末位时全部高亮完成。",
				Code:        samples.Extract(demoSrc, "stepsdone"),
				View:        StepsDoneDemo,
				Page:        "Steps",
			},
			{
				Title:       "带有图标的",
				Description: "图标放在文字前面，与文字垂直居中并保持间距。",
				Code:        samples.Extract(demoSrc, "breadcrumb2"),
				View:        Breadcrumb2Demo,
				Page:        "Breadcrumbs",
			},
			{
				Title:       "多页签卡片",
				Description: "TabsCard 承载四个页签；卡片页签带描边与浅底，选中项白底。",
				Code:        samples.Extract(demoSrc, "tabscard4"),
				View:        TabsCard4Demo,
				Page:        "Tabs",
			},
			{
				Title:       "窄侧栏",
				Description: "SidebarWidth 收窄后的侧栏形态。",
				Code:        samples.Extract(demoSrc, "sidebarnarrow"),
				View:        SidebarNarrowDemo,
				Page:        "Sidebar",
			},
			{
				Title:       "可点击",
				Description: "设置 StepsOnChange 后步骤可点击切换（横向与竖向）。",
				Code:        samples.Extract(demoSrc, "steps2"),
				View:        Steps2Demo,
				Page:        "Steps",
			},
			{
				Title:       "大总数分页",
				Description: "Pagination 500 条数据的分页。",
				Code:        samples.Extract(demoSrc, "page500"),
				View:        Page500Demo,
				Page:        "Pagination",
			},
			{
				Title:       "分隔符与下拉菜单",
				Description: "BreadcrumbsSeparator 自定义分隔符；Menu 让某一项带下拉菜单（悬停弹出）。",
				Code:        samples.Extract(demoSrc, "breadcrumb1"),
				View:        Breadcrumb1Demo,
				Page:        "Breadcrumbs",
			},
			{
				Title:       "双分组侧栏",
				Description: "Sidebar 两个分组并列。",
				Code:        samples.Extract(demoSrc, "sidebartwo"),
				View:        SidebarTwoDemo,
				Page:        "Sidebar",
			},
			{
				Title:       "竖直方向",
				Description: "StepsVertical 纵向排布，图标在左、标题与详情在右。",
				Code:        samples.Extract(demoSrc, "stepsvertical"),
				View:        StepsVerticalDemo,
				Page:        "Steps",
			},
			{
				Title:       "步骤运行错误",
				Description: "StepsStatus(StepError) 把当前步骤标为错误态（红圈叉号、标题红色）。",
				Code:        samples.Extract(demoSrc, "stepsstatus"),
				View:        StepsStatusDemo,
				Page:        "Steps",
			},
			{
				Title:       "居中页签",
				Description: "TabsCentered 页签居中排列。",
				Code:        samples.Extract(demoSrc, "tabscenter"),
				View:        TabsCenterDemo,
				Page:        "Tabs",
			},
			{
				Title:       "小尺寸页签",
				Description: "TabsSize(Small) 收紧页签高度。",
				Code:        samples.Extract(demoSrc, "tabssmall"),
				View:        TabsSmallDemo,
				Page:        "Tabs",
			},
			{
				Title:       "点状步骤条",
				Description: "StepsDot 用小圆点代替编号圆圈，标题放圆点下方。",
				Code:        samples.Extract(demoSrc, "stepsdot"),
				View:        StepsDotDemo,
				Page:        "Steps",
			},
			{
				Title:       "带图标的步骤条",
				Description: "通过 StepItem.Icon 自定义每一步的图标。",
				Code:        samples.Extract(demoSrc, "stepssmall"),
				View:        StepsSmallDemo,
				Page:        "Steps",
			},
			{
				Title:       "标签放置位置与进度",
				Description: "StepsTitleVertical 把标题放到图标下方，StepsPercent 显示当前步骤进度。",
				Code:        samples.Extract(demoSrc, "stepsverror"),
				View:        StepsVErrorDemo,
				Page:        "Steps",
			},
			{
				Title:       "页码快跳",
				Description: "PaginationQuickJumper 在行尾显示页码输入框，按 Enter 跳转。",
				Code:        samples.Extract(demoSrc, "paginationjump"),
				View:        PaginationJumpDemo,
				Page:        "Pagination",
			},
			{
				Title:       "图标与禁用",
				Description: "TabsItems 为页签加图标，Disabled 禁用某一项（禁用项为 25% 文字色且不可切换）。",
				Code:        samples.Extract(demoSrc, "tabsitems"),
				View:        TabsItemsDemo,
				Page:        "Tabs",
			},
			{
				Title:       "竖向页签",
				Description: "TabsVertical 导航在左侧纵向排列（antd tabPosition=\"left\"），选中项右侧 2px 指示条。",
				Code:        samples.Extract(demoSrc, "tabsvertical"),
				View:        TabsVerticalDemo,
				Page:        "Tabs",
			},
			{
				Title:       "大尺寸页签",
				Description: "TabsSize(Large) 字号 16、内边距 16px。",
				Code:        samples.Extract(demoSrc, "tabslarge"),
				View:        TabsLargeDemo,
				Page:        "Tabs",
			},
			{
				Title:       "侧栏自定义 SVG 图标",
				Description: "SidebarIcon 收内置图标常量名，SidebarSVGIcon 收自定义 *ui.SVG。",
				Code:        samples.Extract(demoSrc, "sidebarsvg"),
				View:        SidebarSVGIconDemo,
				Page:        "Sidebar",
			},
			{
				Title:       "下拉关闭延迟",
				Description: "DropdownDelay 设置指针移开多久后关闭（antd mouseLeaveDelay）。",
				Code:        samples.Extract(demoSrc, "dropdowndelay"),
				View:        DropdownDelayDemo,
				Page:        "Dropdown",
			},
			{
				Title:       "指定出错步骤",
				Description: "StepItem 的 Status 字段把任意一步标为出错（不限于当前步）；当前步出错可用 StepsStatus(ant.StepError)",
				Code:        samples.Extract(demoSrc, "stepsitemstatus"),
				View:        StepsItemStatusDemo,
				Page:        "Steps",
			},
		},
	}
}

// sample:breadcrumb
func BreadcrumbDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(3)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	level := ui.Local(col, "ant.sample.nav.level", func() int { return -1 })
	tab := ui.Local(col, "ant.sample.nav.tab", func() int { return 0 })
	col.Children(func() {
		ant.Breadcrumbs([]ant.BreadcrumbItem{ant.Breadcrumb("首页"), ant.Breadcrumb("列表"), ant.Breadcrumb("详情")},
			ant.BreadcrumbsOnClick(func(i int) { *level = i }))
		ant.Tabs(tab, []ant.TabItem{ant.Tab("常规"), ant.Tab("外观"), ant.Tab("高级")})
	})
}

// /sample

// sample:tabscard
func TabsCardDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(3)))
	labels := []ant.TabItem{ant.Tab("常规"), ant.Tab("外观"), ant.Tab("高级")}
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	tab := ui.Local(col, "ant.sample.nav.cardtab", func() int { return 0 })
	last := ui.Local(col, "ant.sample.nav.cardlast", func() string { return labels[0].Label })
	col.Children(func() {
		ant.Tabs(tab, labels,
			ant.TabsCard(),
			ant.TabsOnChange(func(i int) {
				if i >= 0 && i < len(labels) {
					*last = labels[i].Label
				}
			}),
		)
		ant.Paragraph("当前页签："+*last, ant.TextSecondary())
	})
}

// /sample

// sample:dropdown
func DropdownDemo() {
	// FillWidth：触发器靠左起排（Row 不再按内容宽度被卡片居中）。
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(2)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	picked := ui.Local(row, "ant.sample.nav.picked", func() string { return "" })
	row.Children(func() {
		// 基本：默认悬停弹出；触发按钮为 default 型 + 下拉箭头；菜单项可带图标。
		ant.Dropdown("更多操作", []ant.MenuItem{
			{Label: "编辑", Icon: ant.Edit, OnSelect: func() { *picked = "已编辑" }},
			{Label: "复制", Icon: ant.Copy, OnSelect: func() { *picked = "已复制" }},
			{Separator: true},
			{Label: "删除", Icon: ant.IconDelete, Danger: true, OnSelect: func() { *picked = "已删除" }},
		})
		// 触发方式与按钮外观：点击弹出、文字按钮触发。
		ant.Dropdown("点击触发", []ant.MenuItem{
			{Label: "编辑", Icon: ant.Edit, OnSelect: func() { *picked = "已编辑" }},
			{Label: "删除", Icon: ant.IconDelete, Danger: true, OnSelect: func() { *picked = "已删除" }},
		}, ant.DropdownTrigger(ant.TriggerClick), ant.DropdownButtonStyle(ant.ButtonText()))
		if *picked != "" {
			ant.Tag(*picked, ant.TagSuccess())
		}
	})
}

// /sample

// sample:pagination
func PaginationDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	page := ui.Local(col, "ant.sample.nav.page", func() int { return 1 })
	col.Children(func() {
		// 回调带页码：翻页后给出可见反馈（而不是空函数）。
		ant.Pagination(page, 42, ant.PaginationOnChange(func(p int) {
			ant.Message("已切换到第 " + strconv.Itoa(p) + " 页")
		}))
	})
}

// /sample

// sample:paginationoptions
func PaginationOptionsDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(3)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	page := ui.Local(col, "ant.sample.nav.optpage", func() int { return 1 })
	col.Children(func() {
		// 三个分页器各演示一项能力，避免单行内容过宽被卡片裁切。
		ant.Pagination(page, 28, ant.PaginationShowTotal())
		// 每页条数给初始值即可，之后的切换由控件自己保存。
		ant.Pagination(page, 28, ant.PaginationPageSize(20))
		ant.Pagination(page, 8, ant.PaginationDisabled())
	})
}

// /sample

// sample:steps
func StepsDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(3)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	step := ui.Local(col, "ant.sample.nav.step", func() int { return 1 })
	col.Children(func() {
		// 基本用法：标题在图标右侧、详情在标题下方；filled（默认）与 outlined 变体、两档尺寸。
		items := []ant.StepItem{
			{Title: "已完成", Content: "这是描述信息。"},
			{Title: "进行中", Content: "这是描述信息。", SubTitle: "剩余 00:00:08"},
			{Title: "等待中", Content: "这是描述信息。"},
		}
		ant.Steps(step, items)
		ant.Steps(step, items, ant.StepsOutlined(), ant.StepsSize(ant.Small))
		ant.Space(ant.SpaceGap(1)).Children(func() {
			ant.Button("上一步", ant.OnClick(func() {
				if *step > 0 {
					*step--
				}
			}))
			ant.Button("下一步", ant.Primary(), ant.OnClick(func() {
				if *step < 2 {
					*step++
				}
			}))
		})
	})
}

// /sample

// sample:sidebar
func SidebarDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Height(c.Theme().Space(44)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	host := ui.Column().Style(s.Width(s.Fill), s.Height(c.Theme().Space(44)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	chosen := ui.Local(host, "ant.sample.nav.sidebar", func() string { return "inbox" })
	host.Children(func() {
		// 侧栏宽 192px，与本页其它示例一样靠左（下方「当前选择」文字也靠左，
		// 之前侧栏居中、文字靠左，同一卡片内两种对齐）。
		row := ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill))
		row.Children(func() {
			ant.Sidebar(chosen, func() {
				ant.SidebarSection("邮件", func() {
					ant.SidebarItem("inbox", "收件箱")
					ant.SidebarItem("sent", "已发送")
					ant.SidebarItem("draft", "草稿箱")
				})
			})
		})
	})
	ant.Paragraph("当前选择："+*chosen, ant.TextSecondary())
}

// /sample

// sample:sidebaricons
func SidebarIconsDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Height(c.Theme().Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	host := ui.Column().Style(s.Width(s.Fill), s.Height(c.Theme().Space(40)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	selected := ui.Local(host, "ant.sample.nav.sidebaricon", func() string { return "home" })
	openSection := ui.Local(host, "ant.sample.nav.sidebarsection", func() bool { return true })
	host.Children(func() {
		ant.Sidebar(selected, func() {
			ant.SidebarSection("导航", func() {
				ant.SidebarItem("home", "首页", ant.SidebarIcon(ant.Home))
				ant.SidebarItem("settings", "设置", ant.SidebarIcon(ant.Setting))
			}, ant.SidebarSectionOpen(openSection))
		})
	})
}

// /sample

// sample:dropdowndisabled
func DropdownDisabledDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(2)))
	row.Children(func() {
		ant.Dropdown("更多操作", []ant.MenuItem{
			{Label: "编辑"},
			{Label: "复制"},
		}, ant.DropdownDisabled())
	})
}

// /sample

// sample:paginationjump
func PaginationJumpDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	page := ui.Local(col, "ant.sample.nav.pagejump", func() int { return 1 })
	col.Children(func() {
		ant.Pagination(page, 42, ant.PaginationQuickJumper())
		ui.Textf("当前页：%d（在右侧输入页码按 Enter 跳转）", *page).
			Style(s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:paginationtotal
func PaginationTotalDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	page := ui.Local(col, "ant.sample.nav.pagetotal", func() int { return 1 })
	col.Children(func() {
		// total 是条目总数：240 条 + 每页 20 条 = 12 页。
		ant.Pagination(page, 240, ant.PaginationShowTotal(), ant.PaginationPageSize(20))
	})
}

// /sample

// sample:breadcrumbnav
func BreadcrumbNavDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	clicked := ui.Local(col, "ant.sample.nav.bcnav", func() int { return -1 })
	col.Children(func() {
		// 基本：带链接的层级，末项为当前页。
		ant.Breadcrumbs([]ant.BreadcrumbItem{
			{Title: "首页", Href: "/"},
			{Title: "应用中心", Href: "/apps"},
			{Title: "应用列表", Href: "/apps/list"},
			{Title: "某应用"},
		}, ant.BreadcrumbsOnClick(func(i int) { *clicked = i }))
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if *clicked >= 0 {
			ui.Textf("点击了第 %d 项", *clicked+1).Style(s.TextColor(s.Palette.TextMuted))
		}
	})
}

// /sample

// sample:sidebarwidth
func SidebarWidthDemo() {
	// 高度按内容给（分组头 + 两个条目 ≈ 100px）：写死 240px 会让侧栏只占
	// 上沿一小条、卡片下方留下整片空白，看起来像没渲染完。
	c := ui.Current()
	// TODO(mygo 1.0): .Height(c.Theme().Space(33)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Width(s.Fill), s.Height(c.Theme().Space(33))) // 分组头 40 + 两个条目 80 + 上下内边距 8 = 128px（Space(32)），再多留 4px
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	sel := ui.Local(row, "ant.sample.nav.sbw", func() string { return "inbox" })
	row.Children(func() {
		open := ui.Local(row, "ant.sample.nav.sbwopen", func() bool { return true })
		ant.Sidebar(sel, func() {
			ant.SidebarSection("收件箱", func() {
				ant.SidebarItem("inbox", "未读")
				ant.SidebarItem("done", "已处理")
			}, ant.SidebarSectionOpen(open))
		}, ant.SidebarWidth(42))
	})
}

// /sample

// sample:paginationdisabled
func PaginationDisabledDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	page := ui.Local(col, "ant.sample.nav.pgdis", func() int { return 2 })
	col.Children(func() {
		ant.Pagination(page, 100, ant.PaginationDisabled())
	})
}

// /sample

// sample:dropdowndisableditem
func DropdownDisabledItemDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(2)))
	row.Children(func() {
		ant.Dropdown("更多操作", []ant.MenuItem{
			{Label: "编辑"},
			{Label: "归档", Disabled: true},
			{Label: "删除", Danger: true},
		})
	})
}

// /sample

// sample:stepsdone
func StepsDoneDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// 初值 = len(items)：所有步骤均为 finish 态（i < current）。
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	cur := ui.Local(col, "ant.sample.nav.stepsdone", func() int { return 3 })
	col.Children(func() {
		ant.Steps(cur, []ant.StepItem{ant.Step("填写信息"), ant.Step("上传材料"), ant.Step("提交审核")})
	})
}

// /sample

// sample:breadcrumb2
func Breadcrumb2Demo() {
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		// 图标放在文字前面；下拉菜单项带箭头、悬停弹出。
		ant.Breadcrumbs([]ant.BreadcrumbItem{
			{Title: "", Icon: ant.Home, Href: "/"},
			{Title: "应用列表", Icon: ant.User, Href: "/apps"},
			{Title: "仪表盘", Icon: ant.Appstore},
		})
	})
}

// /sample

// sample:tabscard4
func TabsCard4Demo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	tab := ui.Local(col, "ant.sample.nav.tabs4", func() int { return 0 })
	col.Children(func() {
		ant.Tabs(tab, []ant.TabItem{ant.Tab("常规"), ant.Tab("外观"), ant.Tab("高级"), ant.Tab("权限")}, ant.TabsCard())
	})
}

// /sample

// sample:sidebarnarrow
func SidebarNarrowDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Height(c.Theme().Space(33)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Width(s.Fill), s.Height(c.Theme().Space(33))) // 分组头 40 + 两个条目 80 + 上下内边距 8 = 128px（Space(32)），再多留 4px
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	sel := ui.Local(row, "ant.sample.nav.sbnarrow", func() string { return "a" })
	open := ui.Local(row, "ant.sample.nav.sbnopen", func() bool { return true })
	row.Children(func() {
		ant.Sidebar(sel, func() {
			ant.SidebarSection("导航", func() {
				ant.SidebarItem("a", "概览")
				ant.SidebarItem("b", "明细")
			}, ant.SidebarSectionOpen(open))
		}, ant.SidebarWidth(32))
	})
}

// /sample

// sample:steps2
func Steps2Demo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	cur := ui.Local(col, "ant.sample.nav.steps2", func() int { return 0 })
	col.Children(func() {
		// 可点击：StepsClickable 开启点击切换（不关心回调），点击某一步即切换
		// current（横向与竖向）；下方文字给出当前步骤的反馈。
		items := []ant.StepItem{
			{Title: "第一步", Content: "这是描述信息。"},
			{Title: "第二步", Content: "这是描述信息。"},
			{Title: "第三步", Content: "这是描述信息。"},
		}
		ant.Steps(cur, items, ant.StepsClickable())
		ant.Divider()
		// StepsOnChange：点击某一步时回调（切换 current 的同时可做额外处理，如提示）。
		ant.Steps(cur, items, ant.StepsOnChange(func(i int) { ant.Message("切换到第 " + strconv.Itoa(i+1) + " 步") }), ant.StepsVertical())
		ant.TextMuted("当前：" + items[*cur].Title)
	})
}

// /sample

// sample:page500
func Page500Demo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	page := ui.Local(col, "ant.sample.nav.page500", func() int { return 3 })
	col.Children(func() {
		ant.Pagination(page, 500, ant.PaginationShowTotal())
	})
}

// /sample

// sample:breadcrumb1
func Breadcrumb1Demo() {
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		// 自定义分隔符（antd separator）。
		ant.Breadcrumbs([]ant.BreadcrumbItem{
			{Title: "首页", Href: "/"},
			{Title: "应用中心", Href: "/apps"},
			{Title: "应用列表", Href: "/apps/list"},
			{Title: "某应用"},
		}, ant.BreadcrumbsSeparator(">"))
		// 带下拉菜单的面包屑：菜单项悬停弹出。
		ant.Breadcrumbs([]ant.BreadcrumbItem{
			{Title: "Ant Design"},
			{Title: "组件", Href: "/components"},
			{Title: "通用", Menu: []ant.MenuItem{{Label: "按钮 Button"}, {Label: "图标 Icon"}, {Label: "排版 Typography"}}},
			{Title: "按钮 Button"},
		})
	})
}

// /sample

// sample:sidebartwo
func SidebarTwoDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Height(c.Theme().Space(52)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Width(s.Fill), s.Height(c.Theme().Space(52)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	sel := ui.Local(row, "ant.sample.nav.sbtwo", func() string { return "p1" })
	// openA 由调用方持有（SidebarSectionOpen 绑定，初始展开）；「归档」分区不
	// 绑定状态，由控件自己保存（SidebarSectionCollapsible，初始收起）。
	openA := ui.Local(row, "ant.sample.nav.sbta", func() bool { return true })
	row.Children(func() {
		ant.Sidebar(sel, func() {
			ant.SidebarSection("我的项目", func() {
				ant.SidebarItem("p1", "项目甲")
				ant.SidebarItem("p2", "项目乙")
			}, ant.SidebarSectionOpen(openA))
			ant.SidebarSection("归档", func() {
				ant.SidebarItem("a1", "2025 年")
			}, ant.SidebarSectionCollapsible())
		})
	})
}

// /sample

// sample:stepsvertical
func StepsVerticalDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(3)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	cur := ui.Local(col, "ant.sample.nav.stepsvert", func() int { return 1 })
	col.Children(func() {
		// 竖直方向：标准与小号两档。
		items := []ant.StepItem{
			{Title: "已完成", Content: "这是描述信息。"},
			{Title: "进行中", Content: "这是描述信息。"},
			{Title: "等待中", Content: "这是描述信息。"},
		}
		ant.Steps(cur, items, ant.StepsVertical())
		ant.Steps(cur, items, ant.StepsVertical(), ant.StepsSize(ant.Small))
	})
}

// /sample

// sample:stepsstatus
func StepsStatusDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	cur := ui.Local(col, "ant.sample.nav.stepsstatus", func() int { return 1 })
	col.Children(func() {
		// 步骤运行错误：当前步骤标红为失败态。
		ant.Steps(cur, []ant.StepItem{
			{Title: "已完成", Content: "这是描述信息。"},
			{Title: "进行中", Content: "这是描述信息。"},
			{Title: "等待中", Content: "这是描述信息。"},
		}, ant.StepsStatus(ant.StepError))
	})
}

// /sample

// sample:tabscenter
func TabsCenterDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	tab := ui.Local(col, "ant.sample.nav.tabscenter", func() int { return 1 })
	col.Children(func() {
		ant.Tabs(tab, []ant.TabItem{ant.Tab("概览"), ant.Tab("明细"), ant.Tab("设置")}, ant.TabsCentered())
	})
}

// /sample

// sample:tabssmall
func TabsSmallDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	tab := ui.Local(col, "ant.sample.nav.tabssmall", func() int { return 0 })
	col.Children(func() {
		ant.Tabs(tab, []ant.TabItem{ant.Tab("日"), ant.Tab("周"), ant.Tab("月")}, ant.TabsCard(), ant.TabsSize(ant.Small))
	})
}

// /sample

// sample:stepsdot
func StepsDotDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(3)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	cur := ui.Local(col, "ant.sample.nav.stepsdot", func() int { return 1 })
	col.Children(func() {
		// 点状步骤条：8px 圆点代替编号，标题放圆点下方；横向与竖向各一组。
		items := []ant.StepItem{
			{Title: "已完成", Content: "这是描述信息。"},
			{Title: "进行中", Content: "这是描述信息。"},
			{Title: "等待中", Content: "这是描述信息。"},
		}
		ant.Steps(cur, items, ant.StepsDot())
		ant.Steps(cur, items, ant.StepsDot(), ant.StepsOutlined())
		ant.Divider()
		ant.Steps(cur, items, ant.StepsDot(), ant.StepsVertical())
	})
}

// /sample

// sample:stepssmall
func StepsSmallDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	cur := ui.Local(col, "ant.sample.nav.stepssmall", func() int { return 2 })
	col.Children(func() {
		// 带图标：通过 StepItem.Icon 自定义每一步的图标。
		ant.Steps(cur, []ant.StepItem{
			{Title: "登录", Icon: ant.User, Status: ant.StepFinish},
			{Title: "验证", Icon: ant.Lock, Status: ant.StepFinish},
			{Title: "支付", Icon: ant.Star, Status: ant.StepProcess},
			{Title: "完成", Icon: ant.Check, Status: ant.StepWait},
		})
	})
}

// /sample

// sample:stepsverror
func StepsVErrorDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(3)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	cur := ui.Local(col, "ant.sample.nav.stepsverr", func() int { return 1 })
	col.Children(func() {
		// 标签放置位置与进度：StepsTitleVertical 把标题放到图标下方，StepsPercent 显示当前步骤进度。
		items := []ant.StepItem{
			{Title: "已完成", Content: "这是描述信息。"},
			{Title: "进行中", Content: "这是描述信息。"},
			{Title: "等待中", Content: "这是描述信息。"},
		}
		ant.Steps(cur, items, ant.StepsTitleVertical(), ant.StepsPercent(60))
		ant.Steps(cur, items, ant.StepsTitleVertical(), ant.StepsPercent(80), ant.StepsSize(ant.Small))
	})
}

// /sample

// sample:tabsitems
func TabsItemsDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	tab := ui.Local(col, "ant.sample.nav.tabsitems", func() int { return 0 })
	col.Children(func() {
		ant.Tabs(tab, []ant.TabItem{
			{Label: "日历", Icon: ant.IconCalendar},
			{Label: "邮件", Icon: ant.Mail},
			{Label: "禁用项", Disabled: true},
		})
	})
}

// /sample

// sample:tabsvertical
func TabsVerticalDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Height(c.Theme().Space(36)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	host := ui.Row().Style(s.Width(s.Fill), s.Height(c.Theme().Space(36)), s.Align(s.Start))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	tab := ui.Local(host, "ant.sample.nav.tabsvertical", func() int { return 0 })
	host.Children(func() {
		ant.Tabs(tab, []ant.TabItem{ant.Tab("概览"), ant.Tab("明细"), ant.Tab("设置")}, ant.TabsVertical())
		// TODO(mygo 1.0): .Padding(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		body := ui.Column().Style(s.Width(s.Fill), s.Padding(c.Theme().Space(2)))
		body.Children(func() {
			ant.Paragraph("左侧页签的内容区由调用方按选中项渲染。", ant.TextSecondary())
		})
	})
}

// /sample

// sample:tabslarge
func TabsLargeDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	tab := ui.Local(col, "ant.sample.nav.tabslarge", func() int { return 0 })
	col.Children(func() {
		ant.Tabs(tab, []ant.TabItem{ant.Tab("常规"), ant.Tab("外观"), ant.Tab("高级")}, ant.TabsSize(ant.Large))
	})
}

// /sample

// sample:sidebarsvg
func SidebarSVGIconDemo() {
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	sel := ui.Local(ui.Column(), "ant.sample.nav.sidebarsvg", func() string { return "home" })
	// 内置图标直接传常量名；自定义 SVG 字符串（这里以内置常量代替）经 SidebarSVGIcon。
	custom, _ := ui.ParseSVG([]byte(ant.Setting))
	ant.Sidebar(sel, func() {
		ant.SidebarItem("home", "首页", ant.SidebarIcon(ant.Home))
		ant.SidebarItem("settings", "设置", ant.SidebarSVGIcon(custom))
	}, ant.SidebarWidth(50))
}

// /sample

// sample:dropdowndelay
func DropdownDelayDemo() {
	// 指针移开 600ms 后才关闭（antd mouseLeaveDelay），跨过触发器与菜单
	// 之间的缝隙时不易误关。悬停是立即弹出的。
	// 根为 FillWidth 的 Row：与其它下拉示例一致，触发器靠左。
	row := ui.Row().Style(s.Width(s.Fill))
	row.Children(func() {
		ant.Dropdown("移开 600ms 后关闭", []ant.MenuItem{
			{Label: "编辑"}, {Separator: true}, {Label: "删除", Danger: true},
		}, ant.DropdownDelay(600*time.Millisecond))
	})
}

// /sample

// sample:stepsitemstatus
func StepsItemStatusDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	cur := ui.Local(col, "ant.sample.nav.stepsitemstatus", func() int { return 1 })
	col.Children(func() {
		// 任意一步的状态用 StepItem.Status 指定（不限于当前步）；当前步出错用
		// ant.StepsStatus(ant.StepError)。
		items := []ant.StepItem{{Title: "第一步"}, {Title: "第二步", Status: ant.StepError}, {Title: "第三步"}}
		ant.Steps(cur, items)
	})
}

// /sample
