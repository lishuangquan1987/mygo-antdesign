package mobiledemo

import (
	_ "embed"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
	sample "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
)

// 补充控件示例：布局 / 导航 / 展示 / 录入 / 反馈 / 其他中此前没有直接调用的
// 控件（AutoCenter、Divider、Grid、SafeArea、Space、JumboTabs、Tabs、
// PageIndicator、Swiper、Cascader、Radio、DatePickerView、ErrorBlock、
// Loading、Mask、Modal、PullToRefresh、SwipeAction、CalendarPicker、
// CalendarPickerView、Dropdown、ImageUploader、NumberKeyboard、ResultPage、
// VirtualInput）。示例片段同样由 // sample: 标记与 go:embed 同源提取。

//go:embed demos_extra.go
var demosExtraSrc string

// layoutExtraDemo 布局类补充示例分组。
func layoutExtraDemo() sample.WidgetDemo {
	return sample.WidgetDemo{
		Name:     "M-Layout",
		Package:  "ant-mobile",
		Category: sample.CatLayout,
		Summary:  "布局：Divider / Space / Grid / AutoCenter / SafeArea",
		Samples: []sample.Sample{
			{
				Title:       "分隔线与文字位置",
				Description: "纯线、文字居中 / 偏左 / 偏右，以及竖向分隔线",
				Code:        sample.Extract(demosExtraSrc, "dividerPositions"),
				View:        DividerPositions,
				Page:        "M-Divider",
			},
			{
				Title:       "点击分隔线",
				Description: "DividerOnClick 回调与点击次数回显",
				Code:        sample.Extract(demosExtraSrc, "dividerClick"),
				View:        DividerClick,
				Page:        "M-Divider",
			},
			{
				Title:       "横向与纵向间距",
				Description: "SpaceGap 控制间距，SpaceVertical 切换纵向",
				Code:        sample.Extract(demosExtraSrc, "spaceBasic"),
				View:        SpaceBasic,
				Page:        "M-Space",
			},
			{
				Title:       "对齐与点击回调",
				Description: "SpaceBlock 撑满、SpaceJustify 两端对齐与 SpaceOnClick",
				Code:        sample.Extract(demosExtraSrc, "spaceAlign"),
				View:        SpaceAlign,
				Page:        "M-Space",
			},
			{
				Title:       "三列按钮栅格",
				Description: "Grid(3, …) 自动换行，点按格子记录选中项",
				Code:        sample.Extract(demosExtraSrc, "gridButtons"),
				View:        GridButtons,
				Page:        "M-Grid",
			},
			{
				Title:       "四列统计栅格",
				Description: "自定义列数与 GridGap 间距",
				Code:        sample.Extract(demosExtraSrc, "gridTiles"),
				View:        GridTiles,
				Page:        "M-Grid",
			},
			{
				Title:       "水平居中容器",
				Description: "内容保持自身宽度并整体水平居中，不被拉伸",
				Code:        sample.Extract(demosExtraSrc, "autoCenterDemo"),
				View:        AutoCenterDemo,
				Page:        "M-AutoCenter",
			},
			{
				Title:       "上下安全区",
				Description: "顶部与底部 SafeArea 占位（桌面 inset 为 0，真机生效）",
				Code:        sample.Extract(demosExtraSrc, "safeAreaVertical"),
				View:        SafeAreaVertical,
				Page:        "M-SafeArea",
			},
			{
				Title:       "左右安全区",
				Description: "横屏场景的左侧与右侧 SafeArea 占位",
				Code:        sample.Extract(demosExtraSrc, "safeAreaHorizontal"),
				View:        SafeAreaHorizontal,
				Page:        "M-SafeArea",
			},
		},
	}
}

// navExtraDemo 导航类补充示例分组。
func navExtraDemo() sample.WidgetDemo {
	return sample.WidgetDemo{
		Name:     "M-NavExtra",
		Package:  "ant-mobile",
		Category: sample.CatNav,
		Summary:  "导航补充：JumboTabs / Tabs",
		Samples: []sample.Sample{
			{
				Title:       "大号页签",
				Description: "标题 + 描述胶囊，JumboTabsContent 联动方案详情与禁用项",
				Code:        sample.Extract(demosExtraSrc, "jumboTabsDemo"),
				View:        JumboTabsDemo,
				Page:        "M-JumboTabs",
			},
			{
				Title:       "页签行与内容联动",
				Description: "TabsContent 内容面板 + TabsDisabled 禁用项（方向键跳过）",
				Code:        sample.Extract(demosExtraSrc, "tabsDemo"),
				View:        TabsDemo,
				Page:        "M-Tabs",
			},
		},
	}
}

// displayExtraDemo 数据展示类补充示例分组。
func displayExtraDemo() sample.WidgetDemo {
	return sample.WidgetDemo{
		Name:     "M-DisplayExtra",
		Package:  "ant-mobile",
		Category: sample.CatDisplay,
		Summary:  "展示补充：PageIndicator / Swiper",
		Samples: []sample.Sample{
			{
				Title:       "页码指示器",
				Description: "受控当前页信号：上一页 / 下一页按钮切换，支持自定义颜色与直径",
				Code:        sample.Extract(demosExtraSrc, "pageIndicatorDemo"),
				View:        PageIndicatorDemo,
				Page:        "M-PageIndicator",
			},
			{
				Title:       "三页轮播",
				Description: "自动播放 + 循环 + 手势滑动，底部页码指示器；也可用按钮翻页",
				Code:        sample.Extract(demosExtraSrc, "swiperDemo"),
				View:        SwiperDemo,
				Page:        "M-Swiper",
			},
		},
	}
}

// inputExtraDemo 数据录入类补充示例分组。
func inputExtraDemo() sample.WidgetDemo {
	return sample.WidgetDemo{
		Name:     "M-InputExtra",
		Package:  "ant-mobile",
		Category: sample.CatInput,
		Summary:  "录入补充：Radio / DatePickerView / Cascader / CalendarPicker / NumberKeyboard / VirtualInput / ImageUploader",
		Samples: []sample.Sample{
			{
				Title:       "单选列表",
				Description: "直接调用 Radio：选中、禁用与 RadioOnChange 回调",
				Code:        sample.Extract(demosExtraSrc, "radioList"),
				View:        RadioList,
				Page:        "M-Radio",
			},
			{
				Title:       "横排单选",
				Description: "同一信号驱动横排 Radio 切换",
				Code:        sample.Extract(demosExtraSrc, "radioInline"),
				View:        RadioInline,
				Page:        "M-Radio",
			},
			{
				Title:       "内嵌日期滚轮",
				Description: "年月日三列联动，选择结果实时回显；另展示 DatePickerLoading(true) 与 DatePickerLoadingContent 自定义加载态",
				Code:        sample.Extract(demosExtraSrc, "datePickerViewDemo"),
				View:        DatePickerViewDemo,
				Page:        "M-DatePickerView",
			},
			{
				Title:       "级联选择弹层",
				Description: "省 → 市 → 区，确认后回显完整路径；另见级联列表 CascadeLoading(true) 的 Skeleton 加载态",
				Code:        sample.Extract(demosExtraSrc, "cascaderDemo"),
				View:        CascaderDemo,
				Page:        "M-Cascader",
			},
			{
				Title:       "日历选择弹层",
				Description: "底部弹层内滚动月列表，确认后回显日期",
				Code:        sample.Extract(demosExtraSrc, "calendarPickerDemo"),
				View:        CalendarPickerDemo,
				Page:        "M-CalendarPicker",
				Category:    sample.CatExperimental,
			},
			{
				Title:       "内嵌日历月列表",
				Description: "默认展示当月及未来 6 个月，点选日期实时回显",
				Code:        sample.Extract(demosExtraSrc, "calendarPickerViewDemo"),
				View:        CalendarPickerViewDemo,
				Page:        "M-CalendarPickerView",
				Category:    sample.CatExperimental,
			},
			{
				Title:       "数字键盘联动输入框",
				Description: "VirtualInput + NumberKeyboard：输入、退格、确认（数字与小键盘）",
				Code:        sample.Extract(demosExtraSrc, "numberKeyboardDemo"),
				View:        NumberKeyboardDemo,
				Page:        "M-NumberKeyboard",
				Category:    sample.CatExperimental,
			},
			{
				Title:       "虚拟输入框唤起键盘",
				Description: "点击输入框弹出 NumberKeyboard，确认后收起并回显",
				Code:        sample.Extract(demosExtraSrc, "virtualInputDemo"),
				View:        VirtualInputDemo,
				Page:        "M-VirtualInput",
				Category:    sample.CatExperimental,
			},
			{
				Title:       "图片上传与移除",
				Description: "选图桩追加图片、右上角移除、最多 4 张",
				Code:        sample.Extract(demosExtraSrc, "imageUploaderDemo"),
				View:        ImageUploaderDemo,
				Page:        "M-ImageUploader",
				Category:    sample.CatExperimental,
			},
			{
				Title:       "上传中与失败态",
				Description: "默认 ShowFailed(true) 显示 Uploading 遮罩与 Failed 红边；第二组 ShowFailed(false) 隐藏失败格、保留上传中格并仍可添加，失败项仍留在 items/OnChange 中",
				Code:        sample.Extract(demosExtraSrc, "imageUploaderStates"),
				View:        ImageUploaderStates,
				Page:        "M-ImageUploader",
				Category:    sample.CatExperimental,
			},
		},
	}
}

// feedbackExtraDemo 反馈类补充示例分组。
func feedbackExtraDemo() sample.WidgetDemo {
	return sample.WidgetDemo{
		Name:     "M-FeedbackExtra",
		Package:  "ant-mobile",
		Category: sample.CatFeedback,
		Summary:  "反馈补充：ErrorBlock / Loading / Mask / Modal / PullToRefresh / SwipeAction / ResultPage",
		Samples: []sample.Sample{
			{
				Title:       "四种内置状态",
				Description: "默认 / 断网 / 空态 / 繁忙切换，按钮回调计数",
				Code:        sample.Extract(demosExtraSrc, "errorBlockStatuses"),
				View:        ErrorBlockStatuses,
				Page:        "M-ErrorBlock",
			},
			{
				Title:       "自定义文案与按钮",
				Description: "ErrorBlockTitle / Description / Button 覆盖内置文案",
				Code:        sample.Extract(demosExtraSrc, "errorBlockCustom"),
				View:        ErrorBlockCustom,
				Page:        "M-ErrorBlock",
			},
			{
				Title:       "直接使用 Loading",
				Description: "Loading 别名：默认 / 自定义尺寸与颜色、文案与加载状态切换",
				Code:        sample.Extract(demosExtraSrc, "loadingDemo"),
				View:        LoadingDemo,
				Page:        "M-Loading",
			},
			{
				Title:       "全屏遮罩",
				Description: "ui.Overlay + Mask：点击遮罩空白处或按钮关闭",
				Code:        sample.Extract(demosExtraSrc, "maskDemo"),
				View:        MaskDemo,
				Page:        "M-Mask",
			},
			{
				Title:       "确认模态框",
				Description: "标题、正文、确认 / 取消回调、关闭图标与点击遮罩关闭",
				Code:        sample.Extract(demosExtraSrc, "modalDemo"),
				View:        ModalDemo,
				Page:        "M-Modal",
			},
			{
				Title:       "下拉刷新",
				Description: "240px 滚动宿主；顶部下拉或按钮模拟刷新状态",
				Code:        sample.Extract(demosExtraSrc, "pullToRefreshDemo"),
				View:        PullToRefreshDemo,
				Page:        "M-PullToRefresh",
			},
			{
				Title:       "滑动操作行",
				Description: "左滑露出置顶 / 删除按钮，操作后列表实时更新",
				Code:        sample.Extract(demosExtraSrc, "swipeActionDemo"),
				View:        SwipeActionDemo,
				Page:        "M-SwipeAction",
			},
			{
				Title:       "整页结果布局",
				Description: "限定 280px 宿主展示 ResultPage + Result，可模拟支付状态切换",
				Code:        sample.Extract(demosExtraSrc, "resultPageDemo"),
				View:        ResultPageDemo,
				Page:        "M-ResultPage",
				Category:    sample.CatExperimental,
			},
		},
	}
}

// otherExtraDemo 其他类补充示例分组（实验性 / 筛选弹层）。
func otherExtraDemo() sample.WidgetDemo {
	return sample.WidgetDemo{
		Name:     "M-OtherExtra",
		Package:  "ant-mobile",
		Category: sample.CatOther,
		Summary:  "其他补充：Dropdown",
		Samples: []sample.Sample{
			{
				Title:       "下拉筛选",
				Description: "按钮锚点 + 选项列表，选中后回显并收起",
				Code:        sample.Extract(demosExtraSrc, "dropdownDemo"),
				View:        DropdownDemo,
				Page:        "M-Dropdown",
				Category:    sample.CatExperimental,
			},
		},
	}
}

// sample:dividerPositions
// DividerPositions 横向分隔线文字位置与竖向分隔线。
func DividerPositions() {
	ui.Column().Style(s.Gap(4), s.AlignSelf(s.Stretch)).Children(func() {
		antmobile.Divider("")
		antmobile.Divider("文字居中")
		antmobile.Divider("文字偏左", antmobile.DividerTextPosition("left"))
		antmobile.Divider("文字偏右", antmobile.DividerTextPosition("right"))
		ui.Row().Style(s.Gap(0), s.Align(s.Center)).Children(func() {
			ui.Text("横向内容")
			antmobile.Divider("", antmobile.DividerVertical(true))
			ui.Text("竖向分隔")
		})
	})
}

// /sample

// sample:dividerClick
// DividerClick 可点击的分隔线，点击后回显次数。
func DividerClick() {
	hits := ui.NewSignal(0)
	ui.Column().Style(s.Gap(8), s.AlignSelf(s.Stretch)).Children(func() {
		antmobile.Divider("点按分隔线", antmobile.DividerOnClick(func() { hits.Set(hits.Peek() + 1) }))
		ui.Text(func() string {
			if hits.Get() == 0 {
				return "尚未点击"
			}
			return "已点击 " + strconv.Itoa(hits.Get()) + " 次"
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:spaceBasic
// SpaceBasic 横向 / 纵向间距容器与 gap 选项。
func SpaceBasic() {
	ui.Column().Style(s.Gap(12), s.AlignSelf(s.Stretch)).Children(func() {
		antmobile.Space(func() {
			antmobile.Tag("默认 8px")
			antmobile.Tag("甲", antmobile.TagColor(antmobile.ColorPrimary))
			antmobile.Tag("乙", antmobile.TagColor(antmobile.ColorSuccess))
		})
		antmobile.Space(func() {
			antmobile.Tag("gap=1", antmobile.TagColor(antmobile.ColorWarning))
			antmobile.Tag("间距 4px", antmobile.TagColor(antmobile.ColorWarning))
			antmobile.Tag("再一个", antmobile.TagColor(antmobile.ColorWarning))
		}, antmobile.SpaceGap(1), antmobile.SpaceWrap(false))
		ui.Box().Style(
			s.Background(s.Palette.Surface), s.Radius(8),
			s.Padding(12, 12), s.AlignSelf(s.Stretch),
		).Children(func() {
			antmobile.Space(func() {
				ui.Text("纵向第一行")
				ui.Text("纵向第二行")
				ui.Text("纵向第三行")
			}, antmobile.SpaceVertical(true), antmobile.SpaceGap(1.5))
		})
	})
}

// /sample

// sample:spaceAlign
// SpaceAlign 两端对齐、居中与点击回调。
func SpaceAlign() {
	hits := ui.NewSignal(0)
	ui.Column().Style(s.Gap(10), s.AlignSelf(s.Stretch)).Children(func() {
		antmobile.Space(func() {
			ui.Text("左侧说明")
			antmobile.Tag("右侧标签")
		}, antmobile.SpaceBlock(true), antmobile.SpaceJustify(s.End), antmobile.SpaceAlign(s.Center),
			antmobile.SpaceAriaLabel("左侧说明 右侧标签"),
			antmobile.SpaceOnClick(func() { hits.Set(hits.Peek() + 1) }))
		antmobile.Space(func() {
			antmobile.Tag("居中")
			antmobile.Tag("排列", antmobile.TagColor(antmobile.ColorPrimary))
		}, antmobile.SpaceBlock(true), antmobile.SpaceJustify(s.Center))
		ui.Text(func() string {
			return "整行点击次数：" + strconv.Itoa(hits.Get())
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:gridButtons
// GridButtons 三列按钮栅格：点按格子记录选中项。
func GridButtons() {
	clicked := ui.NewSignal(0)
	ui.Column().Style(s.Gap(10), s.AlignSelf(s.Stretch)).Children(func() {
		antmobile.Grid(3, func(i int) {
			idx := i
			antmobile.Button("格 "+strconv.Itoa(idx+1),
				antmobile.ButtonSize(antmobile.SizeSmall),
				antmobile.ButtonFill(antmobile.FillOutline),
				antmobile.ButtonBlock(),
				antmobile.ButtonOnClick(func() { clicked.Set(idx + 1) }),
			)
		}, 9)
		ui.Text(func() string {
			if clicked.Get() == 0 {
				return "点按格子查看选中项"
			}
			return "已选中：格 " + strconv.Itoa(clicked.Get())
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:gridTiles
// GridTiles 四列统计块与自定义列间距。
func GridTiles() {
	values := []string{"12", "48", "7", "99", "3", "26", "5", "60"}
	labels := []string{"订单", "收藏", "优惠券", "积分", "待付款", "运输中", "评价", "消息"}
	colors := []s.Color{
		s.Palette.Accent, s.Palette.Success, s.Palette.Danger, s.Palette.TextMuted,
		s.Palette.Accent, s.Palette.Success, s.Palette.Danger, s.Palette.TextMuted,
	}
	antmobile.Grid(4, func(i int) {
		ui.Column().Style(
			s.Width(s.Fill), s.AlignSelf(s.Stretch), s.Background(s.Palette.Surface),
			s.Radius(8), s.Padding(10, 4), s.Gap(2), s.Align(s.Center),
		).Children(func() {
			ui.Text(values[i]).Style(s.FontSize(18), s.FontWeight(700), s.TextColor(colors[i]))
			ui.Text(labels[i]).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		})
	}, 8, antmobile.GridGap(2))
}

// /sample

// sample:autoCenterDemo
// AutoCenterDemo 内容整体水平居中、不被拉伸。
func AutoCenterDemo() {
	ui.Column().Style(s.Gap(12), s.AlignSelf(s.Stretch)).Children(func() {
		ui.Box().Style(
			s.Background(s.Palette.Surface), s.Radius(8),
			s.Padding(14, 12), s.AlignSelf(s.Stretch),
		).Children(func() {
			antmobile.AutoCenter(func() {
				antmobile.Tag("居中标签", antmobile.TagColor(antmobile.ColorPrimary))
			})
		})
		ui.Box().Style(
			s.Background(s.Palette.Surface), s.Radius(8),
			s.Padding(16, 12), s.AlignSelf(s.Stretch),
		).Children(func() {
			antmobile.AutoCenter(func() {
				ui.Column().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					antmobile.Icon(antmobile.IconCheckCircleFill, antmobile.IconSizeDIP(30), antmobile.IconColor(s.Palette.Success))
					ui.Text("图标与说明整体居中").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
				})
			})
		})
	})
}

// /sample

// sample:safeAreaVertical
// SafeAreaVertical 上 / 下安全区占位：桌面 inset 为 0，真机自动垫高。
func SafeAreaVertical() {
	ui.Column().Style(s.Gap(8), s.AlignSelf(s.Stretch)).Children(func() {
		ui.Text("桌面预览 inset 为 0；真机刘海 / 手势条处由 SafeArea 自动占位。").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		host := ui.Column().Style(
			s.Height(220), s.AlignSelf(s.Stretch), s.Background(s.Palette.Surface),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(8), s.Overflow(s.Clip),
		)
		host.Children(func() {
			antmobile.SafeArea(antmobile.SafeAreaTop)
			ui.Row().Style(s.AlignSelf(s.Stretch), s.Padding(12, 12), s.Align(s.Center)).Children(func() {
				ui.Text("顶部 SafeArea 之下").Style(s.FontSize(13), s.TextColor(s.Palette.Text))
			})
			ui.Box().Style(s.Grow(1), s.AlignSelf(s.Stretch), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text("页面内容区").Style(s.TextColor(s.Palette.TextMuted))
			})
			antmobile.SafeArea(antmobile.SafeAreaBottom)
			ui.Row().Style(s.AlignSelf(s.Stretch), s.Padding(12, 12), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
				ui.Text("底部 SafeArea 之上").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
		})
	})
}

// /sample

// sample:safeAreaHorizontal
// SafeAreaHorizontal 左 / 右安全区占位（横屏刘海场景）。
func SafeAreaHorizontal() {
	host := ui.Row().Style(
		s.Height(96), s.AlignSelf(s.Stretch), s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(8), s.Overflow(s.Clip), s.Align(s.Center),
	)
	host.Children(func() {
		antmobile.SafeArea(antmobile.SafeAreaLeft)
		ui.Column().Style(s.Gap(4), s.Padding(0, 12)).Children(func() {
			ui.Text("左侧 SafeArea").Style(s.FontSize(13), s.TextColor(s.Palette.Text))
			ui.Text("横屏时可避开刘海区域").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
		ui.Box().Style(s.Grow(1), s.AlignSelf(s.Stretch), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text("内容").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		})
		ui.Text("右侧 SafeArea").Style(s.FontSize(13), s.TextColor(s.Palette.Text), s.Padding(0, 12))
		antmobile.SafeArea(antmobile.SafeAreaRight)
	})
}

// /sample

// sample:jumboTabsDemo
// JumboTabsDemo 大号页签：标题 + 描述，内容面板联动与禁用项。
func JumboTabsDemo() {
	cur := ui.NewSignal(0)
	names := []string{"月付", "季付", "年付"}
	antmobile.JumboTabs(cur, []antmobile.JumboTab{
		{Title: "月付", Description: "每月自动续费"},
		{Title: "季付", Description: "每季自动续费"},
		{Title: "年付", Description: "每年自动续费"},
	},
		antmobile.JumboTabsDisabled([]bool{false, false, true}),
		antmobile.JumboTabsOnChange(func(index int) {}),
		antmobile.JumboTabsForceRender(nil), antmobile.JumboTabsDestroyOnClose(nil),
		antmobile.JumboTabsTitleContent(nil),
		antmobile.JumboTabsContent(func(index int) {
			ui.Column().Style(s.Gap(6)).Children(func() {
				ui.Text("当前方案："+names[index]).Style(s.FontSize(15), s.FontWeight(600), s.TextColor(s.Palette.Text))
				ui.Text("年付当前不可选；可用左右方向键跳过禁用项。").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			})
		}),
	)
}

// /sample

// sample:tabsDemo
// TabsDemo Tabs 内容面板与禁用项，以及可切换的墨条宽度模式。
func TabsDemo() {
	cur := ui.NewSignal(0)
	lineMode := ui.NewSignal(0)
	lineTab := ui.NewSignal(0)
	ui.Column().Style(s.Gap(12), s.AlignSelf(s.Stretch)).Children(func() {
		antmobile.Tabs(cur, []string{"全部", "待付款", "已完成", "已取消"},
			antmobile.TabsDisabled([]bool{false, false, true, false}),
			antmobile.TabsStretch(true),
			antmobile.TabsDirection(antmobile.TabsDirectionLTR),
			antmobile.TabsAutoScroll(true),
			antmobile.TabsOnChange(func(index int) {}),
			antmobile.TabsTitleContent(nil),
			antmobile.TabsContent(func(index int) {
				switch index {
				case 1:
					antmobile.List([]antmobile.ListItem{{Title: "订单 #1002", Extra: "待付款", Arrow: true}})
				case 3:
					antmobile.List([]antmobile.ListItem{{Title: "订单 #0998", Extra: "已取消"}})
				default:
					antmobile.List([]antmobile.ListItem{
						{Title: "订单 #1001", Extra: "已完成"},
						{Title: "订单 #1003", Extra: "运输中"},
					})
				}
			}),
		)
		ui.Text("底部墨条模式（auto / full / fixed，上方切换；下方为紧凑 stretch=false 示例）").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		antmobile.Tabs(lineMode, []string{"auto", "full", "fixed"}, antmobile.TabsContentPadding(false))
		ui.Dynamic(func() {
			mode := []antmobile.TabsActiveLineModeKind{
				antmobile.TabsActiveLineAuto,
				antmobile.TabsActiveLineFull,
				antmobile.TabsActiveLineFixed,
			}[lineMode.Get()]
			antmobile.Tabs(lineTab, []string{"首页", "订单详情", "我的"},
				antmobile.TabsContentPadding(false),
				antmobile.TabsStretch(false),
				antmobile.TabsActiveLineMode(mode))
		})
	})
}

// /sample

// sample:pageIndicatorDemo
// PageIndicatorDemo 页码指示器：按钮切换当前页，支持自定义颜色与直径。
func PageIndicatorDemo() {
	page := ui.NewSignal(0)
	names := []string{"推荐", "热门", "新品", "活动", "精选"}
	ui.Column().Style(s.Gap(12), s.AlignSelf(s.Stretch)).Children(func() {
		antmobile.PageIndicator(page, len(names), antmobile.PageIndicatorVertical(false), antmobile.PageIndicatorWhite(false))
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			antmobile.Button("上一页", antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonFill(antmobile.FillOutline),
				antmobile.ButtonOnClick(func() {
					if page.Get() > 0 {
						page.Set(page.Get() - 1)
					}
				}))
			antmobile.Button("下一页", antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonFill(antmobile.FillOutline),
				antmobile.ButtonOnClick(func() {
					if page.Get() < len(names)-1 {
						page.Set(page.Get() + 1)
					}
				}))
			ui.Text(func() string {
				return "第 " + strconv.Itoa(page.Get()+1) + " / " + strconv.Itoa(len(names)) + " 页 · " + names[page.Get()]
			}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		})
		antmobile.PageIndicator(page, len(names),
			antmobile.PageIndicatorColor(s.Palette.Accent),
			antmobile.PageIndicatorDIP(4, 16))
	})
}

// /sample

// sample:swiperDemo
// SwiperDemo 三页轮播：自动播放、循环与手势翻页。
func SwiperDemo() {
	page := ui.NewSignal(0)
	colors := []s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Danger}
	titles := []string{"精选推荐", "限时活动", "新品上架"}
	ui.Column().Style(s.Gap(12), s.AlignSelf(s.Stretch)).Children(func() {
		antmobile.Swiper(page, 3, func(i int) {
			ui.Box().Style(
				s.Width(s.Fill), s.Height(s.Fill), s.AlignSelf(s.Stretch),
				s.Background(colors[i]), s.Align(s.Center), s.Justify(s.Center),
			).Children(func() {
				ui.Column().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Text(titles[i]).Style(s.FontSize(20), s.FontWeight(700), s.TextColor(s.Palette.AccentText))
					ui.Text("第 "+strconv.Itoa(i+1)+" / 3 页").Style(s.FontSize(12), s.TextColor(s.Palette.AccentText))
				})
			})
		}, antmobile.SwiperAutoplay(true), antmobile.SwiperAutoplayInterval(3*time.Second),
			antmobile.SwiperLoop(true),
			antmobile.SwiperHeightDIP(160), antmobile.SwiperIndicator(true), antmobile.SwiperIndicatorColor(s.Color{}), antmobile.SwiperIndicatorWhite(true))
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			antmobile.Button("上一页", antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonFill(antmobile.FillOutline),
				antmobile.ButtonOnClick(func() {
					if page.Get() > 0 {
						page.Set(page.Get() - 1)
					} else {
						page.Set(2)
					}
				}))
			antmobile.Button("下一页", antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonFill(antmobile.FillOutline),
				antmobile.ButtonOnClick(func() { page.Set((page.Get() + 1) % 3) }))
			ui.Text(func() string {
				return "当前：" + titles[page.Get()]
			}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		})
	})
}

// /sample

// sample:radioList
// RadioList 直接使用 Radio：选中、禁用与变化回调。
func RadioList() {
	cur := ui.NewSignal(0)
	names := []string{"标准配送", "次日达", "自提（暂不可选）", "匿名购买"}
	ui.Column().Style(s.Gap(10), s.AlignSelf(s.Stretch)).Children(func() {
		antmobile.Radio(cur, 0, "标准配送", antmobile.RadioLabelContent(nil))
		antmobile.Radio(cur, 1, "次日达")
		antmobile.Radio(cur, 2, "自提（暂不可选）", antmobile.RadioDisabled(true))
		antmobile.Radio(cur, 3, "匿名购买", antmobile.RadioOnChange(func() {}))
		ui.Text(func() string {
			return "当前选择：" + names[cur.Get()]
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:radioInline
// RadioInline 横排 Radio 与受控切换。
func RadioInline() {
	cur := ui.NewSignal(1)
	cups := []string{"小杯", "中杯", "大杯"}
	ui.Column().Style(s.Gap(10), s.AlignSelf(s.Stretch)).Children(func() {
		ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
			antmobile.Radio(cur, 0, "小杯")
			antmobile.Radio(cur, 1, "中杯")
			antmobile.Radio(cur, 2, "大杯")
		})
		ui.Text(func() string {
			return "已选规格：" + cups[cur.Get()]
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:datePickerViewDemo
// DatePickerViewDemo 内嵌年月日滚轮，选择后同步展示日期。
func DatePickerViewDemo() {
	day := ui.NewSignal(time.Now())
	ui.Column().Style(s.Gap(8), s.AlignSelf(s.Stretch)).Children(func() {
		ui.Text(func() string {
			return "当前日期：" + day.Get().Format("2006-01-02")
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		antmobile.DatePickerView(day,
			antmobile.DatePickerMin(time.Now().AddDate(-1, 0, 0)),
			antmobile.DatePickerMax(time.Now().AddDate(1, 0, 0)),
			antmobile.DatePickerPrecision(antmobile.DatePickerPrecisionDay))
		ui.Text("加载状态：DatePickerLoading(true)").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		antmobile.DatePickerView(ui.NewSignal(day.Peek()), antmobile.DatePickerLoading(true),
			antmobile.DatePickerLoadingContent(func() ui.Element { return ui.Text("正在加载日期…") }))
	})
}

// /sample

// sample:cascaderDemo
// CascaderDemo 级联选择弹层：省 → 市 → 区，确认后回显路径。
func CascaderDemo() {
	open := ui.NewSignal(false)
	picked := ui.NewSignal("尚未选择")
	ui.Column().Style(s.Gap(10), s.AlignSelf(s.Stretch)).Children(func() {
		antmobile.Button("打开级联选择", antmobile.ButtonColor(antmobile.ColorPrimary),
			antmobile.ButtonOnClick(func() { open.Set(true) }))
		ui.Text(func() string {
			return "当前选择：" + picked.Get()
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		antmobile.Cascader(open, []antmobile.CascaderOptionData{
			{Label: "浙江", Children: []antmobile.CascaderOptionData{
				{Label: "杭州", Children: []antmobile.CascaderOptionData{{Label: "西湖"}, {Label: "滨江"}}},
				{Label: "宁波", Children: []antmobile.CascaderOptionData{{Label: "海曙"}}},
			}},
			{Label: "江苏", Children: []antmobile.CascaderOptionData{
				{Label: "南京", Children: []antmobile.CascaderOptionData{{Label: "玄武"}, {Label: "鼓楼"}}},
				{Label: "苏州", Children: []antmobile.CascaderOptionData{{Label: "姑苏"}}},
			}},
		}, antmobile.CascadeTitle("选择地区"), antmobile.CascadeOnSelect(func(path []string) {
			if len(path) == 0 {
				picked.Set("尚未选择")
				return
			}
			picked.Set(strings.Join(path, " / "))
		}), antmobile.CascadeOnTabsChange(nil))
	})
}

// /sample

// sample:calendarPickerDemo
// CalendarPickerDemo 打开日历选择弹层，确认后回显所选日期。
func CalendarPickerDemo() {
	open := ui.NewSignal(false)
	day := ui.NewSignal(time.Now().AddDate(0, 0, 1))
	ui.Column().Style(s.Gap(10), s.AlignSelf(s.Stretch)).Children(func() {
		antmobile.Button("选择日期", antmobile.ButtonColor(antmobile.ColorPrimary),
			antmobile.ButtonOnClick(func() { open.Set(true) }))
		ui.Text(func() string {
			if day.Get().IsZero() {
				return "已选日期：未选择"
			}
			return "已选日期：" + day.Get().Format("2006-01-02")
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		antmobile.CalendarPicker(open, day,
			antmobile.CalendarTitle("选择日期"),
			antmobile.CalendarTitleContent(nil), antmobile.CalendarHideTitle(false),
			antmobile.CalendarRenderTop(nil), antmobile.CalendarRenderBottom(nil),
			antmobile.CalendarConfirmText(""),
			antmobile.CalendarOnChoose(func(d time.Time) {}))
	})
}

// /sample

// sample:calendarPickerViewDemo
// CalendarPickerViewDemo 内嵌月列表，滚动浏览并点选日期。
func CalendarPickerViewDemo() {
	day := ui.NewSignal(time.Now().AddDate(0, 0, 1))
	ui.Column().Style(s.Gap(8), s.AlignSelf(s.Stretch)).Children(func() {
		ui.Text(func() string {
			if day.Get().IsZero() {
				return "已选日期：未选择"
			}
			return "已选日期：" + day.Get().Format("2006-01-02")
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		antmobile.CalendarPickerView(day,
			antmobile.CalendarTitle("选择日期"),
			antmobile.CalendarTitleContent(nil), antmobile.CalendarHideTitle(false),
			antmobile.CalendarRenderTop(nil), antmobile.CalendarRenderBottom(nil),
			antmobile.CalendarOnChoose(func(d time.Time) {}))
	})
}

// /sample

// sample:numberKeyboardDemo
// NumberKeyboardDemo 数字键盘联动 VirtualInput：输入、退格、确认。
func NumberKeyboardDemo() {
	value := ui.NewSignal("")
	confirmed := ui.NewSignal("")
	ui.Column().Style(s.Gap(12), s.AlignSelf(s.Stretch)).Children(func() {
		antmobile.VirtualInput(value,
			antmobile.VirtualInputPlaceholder("请输入金额"),
			antmobile.VirtualInputAriaLabel("金额"),
		)
		ui.Text(func() string {
			if v := confirmed.Get(); v != "" {
				return "已确认金额：" + v
			}
			if v := value.Get(); v != "" {
				return "输入中：" + v
			}
			return "尚未输入"
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		antmobile.NumberKeyboard(
			antmobile.NumberKeyboardExtra("."),
			antmobile.NumberKeyboardConfirmText("确定"),
			antmobile.NumberKeyboardOnKey(func(k string) {
				value.Set(value.Get() + k)
				confirmed.Set("")
			}),
			antmobile.NumberKeyboardOnDelete(func() {
				v := value.Get()
				if v != "" {
					value.Set(v[:len(v)-1])
				}
				confirmed.Set("")
			}),
			antmobile.NumberKeyboardOnConfirm(func() {
				if value.Get() == "" {
					return
				}
				confirmed.Set(value.Get())
			}),
		)
	})
}

// /sample

// sample:virtualInputDemo
// VirtualInputDemo 点击输入框唤起数字键盘，确认后收起并回显。
func VirtualInputDemo() {
	value := ui.NewSignal("")
	show := ui.NewSignal(false)
	submitted := ui.NewSignal("")
	ui.Column().Style(s.Gap(12), s.AlignSelf(s.Stretch)).Children(func() {
		antmobile.VirtualInput(value,
			antmobile.VirtualInputPlaceholder("请输入取件码（6 位数字）"),
			antmobile.VirtualInputClearable(true),
			antmobile.VirtualInputAriaLabel("取件码"),
			antmobile.VirtualInputOnClick(func() { show.Set(true) }),
		)
		ui.Text(func() string {
			if show.Get() {
				if value.Get() == "" {
					return "请输入取件码"
				}
				return "输入中：" + value.Get()
			}
			if v := submitted.Get(); v != "" {
				return "已提交取件码：" + v
			}
			return "点击输入框唤起数字键盘"
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		ui.Show(show, func() {
			antmobile.NumberKeyboard(
				antmobile.NumberKeyboardConfirmText("确定"),
				antmobile.NumberKeyboardOnKey(func(k string) {
					value.Set(value.Get() + k)
				}),
				antmobile.NumberKeyboardOnDelete(func() {
					v := value.Get()
					if v != "" {
						value.Set(v[:len(v)-1])
					}
				}),
				antmobile.NumberKeyboardOnConfirm(func() {
					if value.Get() == "" {
						return
					}
					submitted.Set(value.Get())
					show.Set(false)
				}),
			)
		})
	})
}

// /sample

// sample:imageUploaderDemo
// ImageUploaderDemo 图片上传格：选图桩追加图片、角标移除、张数上限。
func ImageUploaderDemo() {
	// 内联 SVG 预览图（ImageUploader 缩略图走 Image，本地解析、离线可用）。
	picture := func(bg string) string {
		return `<svg xmlns="http://www.w3.org/2000/svg" width="240" height="240" viewBox="0 0 240 240"><rect width="240" height="240" fill="#` + bg + `"/><circle cx="172" cy="72" r="42" fill="#ffffff" fill-opacity="0.28"/><path d="M0 205 L74 142 L132 185 L178 148 L240 200 L240 240 L0 240 Z" fill="#ffffff" fill-opacity="0.32"/></svg>`
	}
	items := ui.NewSignalFunc([]antmobile.ImageUploadItem{
		{ID: "cover", URL: picture("1677ff")},
	}, nil)
	palette := []string{"52c41a", "faad14", "ff4d4f", "722ed1"}
	n := 0
	ui.Column().Style(s.Gap(10), s.AlignSelf(s.Stretch)).Children(func() {
		antmobile.ImageUploader(items,
			antmobile.ImageUploaderMaxCount(4),
			antmobile.ImageUploaderColumns(3),
			antmobile.ImageUploaderSource(func(pick func(url string)) {
				url := picture(palette[n%len(palette)])
				n++
				pick(url)
			}),
			antmobile.ImageUploaderOnRemove(func(item antmobile.ImageUploadItem) {
				next := make([]antmobile.ImageUploadItem, 0, len(items.Get()))
				for _, it := range items.Get() {
					if it.ID != item.ID {
						next = append(next, it)
					}
				}
				items.Set(next)
			}),
			antmobile.ImageUploaderOnChange(func(list []antmobile.ImageUploadItem) {}),
			antmobile.ImageUploaderImageFit(antmobile.ImageFitCover),
			antmobile.ImageUploaderDeletable(true),
			antmobile.ImageUploaderShowUpload(true),
			antmobile.ImageUploaderDeleteIcon(""),
			antmobile.ImageUploaderOnPreview(nil), antmobile.ImageUploaderOnRetry(nil),
			antmobile.ImageUploaderOnCountExceed(nil), antmobile.ImageUploaderDisableUpload(false),
			antmobile.ImageUploaderBeforeAdd(nil), antmobile.ImageUploaderOnDelete(nil),
			antmobile.ImageUploaderShowFailed(true),
			antmobile.ImageUploaderRenderItem(nil), antmobile.ImageUploaderUploadContent(nil),
		)
		ui.Text(func() string {
			return "已选 " + strconv.Itoa(len(items.Get())) + " / 4 张：点加号追加，点右上角移除"
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:imageUploaderStates
// ImageUploaderStates 上传中遮罩与失败描边；第二组用 ShowFailed(false) 隐藏失败格。
func ImageUploaderStates() {
	picture := func(bg string) string {
		return `<svg xmlns="http://www.w3.org/2000/svg" width="240" height="240" viewBox="0 0 240 240"><rect width="240" height="240" fill="#` + bg + `"/><circle cx="172" cy="72" r="42" fill="#ffffff" fill-opacity="0.28"/><path d="M0 205 L74 142 L132 185 L178 148 L240 200 L240 240 L0 240 Z" fill="#ffffff" fill-opacity="0.32"/></svg>`
	}
	items := ui.NewSignalFunc([]antmobile.ImageUploadItem{
		{ID: "uploading", URL: picture("1677ff"), Uploading: true},
		{ID: "failed", URL: picture("ff4d4f"), Failed: true},
	}, nil)
	hiddenItems := ui.NewSignalFunc([]antmobile.ImageUploadItem{
		{ID: "uploading", URL: picture("1677ff"), Uploading: true},
		{ID: "failed", URL: picture("ff4d4f"), Failed: true},
	}, nil)
	onChangeCount := ui.NewSignal(0)
	added := 0
	ui.Column().Style(s.Gap(10), s.AlignSelf(s.Stretch)).Children(func() {
		ui.Text("默认 ShowFailed(true)：上传中格 + 失败格（红色描边）。").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		antmobile.ImageUploader(items,
			antmobile.ImageUploaderMaxCount(2),
			antmobile.ImageUploaderColumns(3))
		ui.Text("ShowFailed(false)：隐藏失败格，保留上传中格与添加格。").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		antmobile.ImageUploader(hiddenItems,
			antmobile.ImageUploaderMaxCount(3),
			antmobile.ImageUploaderColumns(3),
			antmobile.ImageUploaderShowFailed(false),
			antmobile.ImageUploaderSource(func(pick func(url string)) {
				added++
				pick(picture([]string{"52c41a", "faad14", "722ed1"}[(added-1)%3]))
			}),
			antmobile.ImageUploaderOnChange(func(list []antmobile.ImageUploadItem) {
				onChangeCount.Set(len(list))
			}))
		ui.Text(func() string {
			list := hiddenItems.Get()
			failed := 0
			for _, it := range list {
				if it.Failed {
					failed++
				}
			}
			msg := "items 共 " + strconv.Itoa(len(list)) + " 项（失败 " + strconv.Itoa(failed) + " 项保留）；可见 " + strconv.Itoa(len(list)-failed) + " 项"
			if n := onChangeCount.Get(); n > 0 {
				msg += "，OnChange 收到 " + strconv.Itoa(n) + " 项（含隐藏失败项）"
			}
			return msg
		}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:errorBlockStatuses
// ErrorBlockStatuses 四种内置状态切换与按钮回调。
func ErrorBlockStatuses() {
	statuses := []antmobile.ErrorBlockStatus{
		antmobile.ErrorBlockDefault,
		antmobile.ErrorBlockDisconnected,
		antmobile.ErrorBlockEmpty,
		antmobile.ErrorBlockBusy,
	}
	labels := []string{"默认", "断网", "空态", "繁忙"}
	status := ui.NewSignal(0)
	retries := ui.NewSignal(0)
	ui.Column().Style(s.Gap(10), s.AlignSelf(s.Stretch)).Children(func() {
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			for i, label := range labels {
				idx := i
				antmobile.Button(label, antmobile.ButtonSize(antmobile.SizeMini),
					antmobile.ButtonFill(antmobile.FillOutline),
					antmobile.ButtonOnClick(func() { status.Set(idx) }))
			}
		})
		ui.Dynamic(func() {
			antmobile.ErrorBlock(statuses[status.Get()],
				antmobile.ErrorBlockButton("重新加载"),
				antmobile.ErrorBlockOnButton(func() { retries.Set(retries.Peek() + 1) }))
		})
		ui.Text(func() string {
			if retries.Get() == 0 {
				return "点击「重新加载」触发回调"
			}
			return "已触发重试回调 " + strconv.Itoa(retries.Get()) + " 次"
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:errorBlockCustom
// ErrorBlockCustom 自定义标题、描述与操作按钮。
func ErrorBlockCustom() {
	clicked := ui.NewSignal(0)
	ui.Column().Style(s.Gap(8), s.AlignSelf(s.Stretch)).Children(func() {
		antmobile.ErrorBlock(antmobile.ErrorBlockEmpty,
			antmobile.ErrorBlockTitle("还没有收藏"),
			antmobile.ErrorBlockDescription("收藏喜欢的商品，方便下次找到"),
			antmobile.ErrorBlockButton("去逛逛"),
			antmobile.ErrorBlockOnButton(func() { clicked.Set(clicked.Peek() + 1) }))
		ui.Text(func() string {
			if clicked.Get() == 0 {
				return "自定义标题 / 描述 / 按钮文案"
			}
			return "已点击「去逛逛」" + strconv.Itoa(clicked.Get()) + " 次"
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:loadingDemo
// LoadingDemo 直接使用 Loading 别名：尺寸、颜色、文案与状态切换。
func LoadingDemo() {
	busy := ui.NewSignal(true)
	ui.Column().Style(s.Gap(14), s.AlignSelf(s.Stretch)).Children(func() {
		ui.Row().Style(s.Gap(28), s.Align(s.Center)).Children(func() {
			antmobile.Loading()                                                                       //nolint:staticcheck // 有意展示已弃用的旧 Loading 别名（等同 DotLoading）
			antmobile.Loading(antmobile.LoadingSizeDIP(20))                                           //nolint:staticcheck // 同上：兼容旧入口示例
			antmobile.Loading(antmobile.LoadingColor(s.Palette.Accent), antmobile.LoadingSizeDIP(28)) //nolint:staticcheck // 同上：尺寸/颜色兼容
		})
		ui.Show(busy, func() {
			antmobile.Loading(antmobile.LoadingText("正在加载…"), antmobile.LoadingAriaLabel("加载中")) //nolint:staticcheck // 同上：文案/AriaLabel兼容
		}, func() {
			ui.Text("加载完成").Style(s.FontSize(13), s.TextColor(s.Palette.Success))
		})
		antmobile.Button("切换加载状态", antmobile.ButtonSize(antmobile.SizeSmall),
			antmobile.ButtonFill(antmobile.FillOutline),
			antmobile.ButtonOnClick(func() { busy.Set(!busy.Get()) }))
	})
}

// /sample

// sample:maskDemo
// MaskDemo 全屏遮罩：点击遮罩空白处或按钮关闭。
func MaskDemo() {
	open := ui.NewSignal(false)
	ui.Column().Style(s.Gap(12), s.Align(s.Start)).Children(func() {
		antmobile.Button("显示遮罩", antmobile.ButtonColor(antmobile.ColorPrimary),
			antmobile.ButtonOnClick(func() { open.Set(true) }))
		ui.Show(open, func() {
			ui.Overlay(func() {
				antmobile.Mask(antmobile.MaskColor(s.RGB(0, 0, 0)), antmobile.MaskOnClick(func() { open.Set(false) }))
				layer := ui.Column().Style(
					s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0),
					s.Align(s.Center), s.Justify(s.Center),
				).PassThrough(true)
				layer.Children(func() {
					card := ui.Column().Style(
						s.Width(240), s.Padding(18, 16), s.Gap(12), s.Align(s.Center),
						s.Background(s.Palette.Background), s.Radius(12),
					)
					card.Children(func() {
						ui.Text("遮罩已显示").Style(s.FontSize(16), s.FontWeight(600), s.TextColor(s.Palette.Text))
						ui.Text("点击遮罩空白处或下方按钮关闭").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
						antmobile.Button("关闭遮罩", antmobile.ButtonColor(antmobile.ColorPrimary),
							antmobile.ButtonSize(antmobile.SizeSmall),
							antmobile.ButtonOnClick(func() { open.Set(false) }))
					})
				})
			})
		})
	})
}

// /sample

// sample:modalDemo
// ModalDemo 受控模态框：确认 / 取消回调与关闭图标。
func ModalDemo() {
	open := ui.NewSignal(false)
	result := ui.NewSignal("尚未操作")
	ui.Column().Style(s.Gap(10), s.AlignSelf(s.Stretch)).Children(func() {
		antmobile.Button("打开模态框", antmobile.ButtonColor(antmobile.ColorPrimary),
			antmobile.ButtonOnClick(func() { open.Set(true) }))
		ui.Text(func() string {
			return "操作结果：" + result.Get()
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		antmobile.Modal(open, "确认删除",
			antmobile.ModalContent("删除后无法恢复，确定要继续吗？"),
			antmobile.ModalOkText("删除"),
			antmobile.ModalCancelText("取消"),
			antmobile.ModalCloseIcon(true),
			antmobile.ModalOnConfirm(func() { result.Set("已确认删除") }),
			antmobile.ModalOnCancel(func() { result.Set("已取消") }),
			antmobile.ModalCloseOnMaskClick(true),
		)
	})
}

// /sample

// sample:pullToRefreshDemo
// PullToRefreshDemo 限定 240px 高度的列表：下拉或按钮触发刷新。
func PullToRefreshDemo() {
	c := ui.Current()
	refreshing := ui.NewSignal(false)
	done := ui.NewSignal(0)
	startRefresh := func() {
		if refreshing.Get() {
			return
		}
		refreshing.Set(true)
		c.After(1200*time.Millisecond, func() {
			refreshing.Set(false)
			done.Set(done.Peek() + 1)
		})
	}
	ui.Column().Style(s.Gap(8), s.AlignSelf(s.Stretch)).Children(func() {
		ui.Text("限定 240px 高的滚动宿主：在列表顶部向下拉，松手触发刷新。").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		host := ui.Box().Style(
			s.Height(240), s.AlignSelf(s.Stretch), s.Overflow(s.Clip),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(8),
		)
		host.Children(func() {
			antmobile.PullToRefresh(refreshing, func() {
				antmobile.List([]antmobile.ListItem{
					{Title: "订单 #1001", Extra: "已完成"},
					{Title: "订单 #1002", Extra: "运输中"},
					{Title: "订单 #1003", Extra: "待付款"},
					{Title: "订单 #1004", Extra: "已完成"},
					{Title: "订单 #1005", Extra: "待发货"},
					{Title: "订单 #1006", Extra: "已完成"},
				}, antmobile.ListHeader("最近订单"))
			}, antmobile.PullToRefreshOnRefresh(startRefresh),
				antmobile.PullToRefreshCompleteDelay(500*time.Millisecond),
				antmobile.PullToRefreshRefreshingText("加载中..."),
				antmobile.PullToRefreshCompleteText("刷新成功"))
		})
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			antmobile.Button("模拟刷新", antmobile.ButtonSize(antmobile.SizeSmall),
				antmobile.ButtonFill(antmobile.FillOutline),
				antmobile.ButtonOnClick(startRefresh))
			ui.Text(func() string {
				if refreshing.Get() {
					return "刷新中…"
				}
				if n := done.Get(); n > 0 {
					return "已完成刷新 " + strconv.Itoa(n) + " 次"
				}
				return "尚未刷新"
			}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		})
	})
}

// /sample

// sample:swipeActionDemo
// SwipeActionDemo 左滑列表行露出操作：置顶与删除。
func SwipeActionDemo() {
	rows := ui.NewSignalFunc([]string{"整理需求文档", "评审接口设计", "补充单元测试"}, nil)
	last := ui.NewSignal("向左滑动列表行露出「置顶 / 删除」")
	ui.Column().Style(s.Gap(8), s.AlignSelf(s.Stretch)).Children(func() {
		ui.Text(func() string {
			return last.Get()
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		ui.Dynamic(func() {
			list := rows.Get()
			if len(list) == 0 {
				antmobile.Empty(antmobile.EmptyDescription("待办已全部删除"))
				return
			}
			for i := range list {
				idx := i
				title := list[i]
				antmobile.SwipeAction(func() {
					antmobile.List([]antmobile.ListItem{{Title: title, Arrow: true}})
				}, antmobile.SwipeActionRight(
					antmobile.SwipeActionAction{Text: "置顶", Background: s.Palette.Accent, OnTap: func() {
						cur := rows.Get()
						if idx == 0 || idx >= len(cur) {
							return
						}
						next := append([]string{cur[idx]}, append(append([]string{}, cur[:idx]...), cur[idx+1:]...)...)
						rows.Set(next)
						last.Set("已置顶：" + title)
					}},
					antmobile.SwipeActionAction{Text: "删除", Background: s.Palette.Danger, OnTap: func() {
						cur := rows.Get()
						if idx >= len(cur) {
							return
						}
						next := append(append([]string{}, cur[:idx]...), cur[idx+1:]...)
						rows.Set(next)
						last.Set("已删除：" + title)
					}},
				), antmobile.SwipeActionCloseOnAction(true), antmobile.SwipeActionOnActionsReveal(nil))
			}
		})
	})
}

// /sample

// sample:resultPageDemo
// ResultPageDemo 完整结果页（620px 宿主内展示头部、详情折叠、内容卡与底部按钮）。
func ResultPageDemo() {
	paid := ui.NewSignal(false)
	ui.Column().Style(s.Gap(8), s.AlignSelf(s.Stretch)).Children(func() {
		host := ui.Box().Style(
			s.Height(620), s.AlignSelf(s.Stretch), s.Overflow(s.Clip),
			s.Background(s.Palette.Background),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(8),
		)
		note := ui.NewSignal("")
		host.Children(func() {
			ui.Dynamic(func() {
				note.Get()
				if paid.Get() {
					antmobile.ResultPageWith(func() {
						antmobile.Card(func() {
							ui.Text(func() string {
								if v := note.Get(); v != "" {
									return v
								}
								return "订单已生成，可在订单页查看配送进度"
							})
						})
					},
						antmobile.ResultPageStatus(antmobile.ResultSuccess),
						antmobile.ResultPageTitle("支付成功"),
						antmobile.ResultPageDescription("预计明天送达，请留意配送通知"),
						antmobile.ResultPageDetails([]antmobile.ResultPageDetail{
							{Label: "订单号", Value: "A1024"},
							{Label: "金额", Value: "¥128.00", Bold: true},
							{Label: "支付方式", Value: "在线支付"},
						}),
						antmobile.ResultPageSecondaryButton("查看物流", func() { note.Set("已打开物流信息") }),
						antmobile.ResultPagePrimaryButton("再来一单", func() { paid.Set(false); note.Set("") }),
					)
					return
				}
				antmobile.ResultPageWith(func() {
					antmobile.Card(func() {
						ui.Text(func() string {
							if v := note.Get(); v != "" {
								return v
							}
							return "订单已创建，请在 30 分钟内完成支付"
						})
					})
				},
					antmobile.ResultPageStatus(antmobile.ResultWaiting),
					antmobile.ResultPageIcon(antmobile.IconClockCircleFill),
					antmobile.ResultPageBackgroundColor(s.Palette.Accent),
					antmobile.ResultPageTitle("等待支付"),
					antmobile.ResultPageDescription("订单已创建，请在 30 分钟内完成支付"),
					antmobile.ResultPageDetails([]antmobile.ResultPageDetail{
						{Label: "订单号", Value: "A1024"},
						{Label: "金额", Value: "¥128.00", Bold: true},
						{Label: "支付方式", Value: "在线支付"},
						{Label: "配送地址", Value: "示例路 1 号"},
					}),
					antmobile.ResultPageSecondaryButton("稍后支付", func() { note.Set("订单已保留，可稍后继续支付") }),
					antmobile.ResultPagePrimaryButton("模拟支付成功", func() { paid.Set(true); note.Set("") }),
				)
			})
		})
		ui.Box().Style(
			s.Height(200), s.AlignSelf(s.Stretch), s.Overflow(s.Clip),
			s.Background(s.Palette.Background),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(8),
		).Children(func() {
			antmobile.ResultPage(func() {
				antmobile.Result("旧版简化包装", antmobile.ResultDescription("兼容旧调用：仅 SafeArea + 居中内容"))
			})
		})
		ui.Text("ResultPage 旧版简化包装（仅兼容保留）；ResultPageWith 为完整形态（620px 宿主内展示）：状态图标/标题/描述、详情折叠、内容卡与底部主次按钮。").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:dropdownDemo
// DropdownDemo 受控下拉菜单：锚点按钮 + 选项回调。
func DropdownDemo() {
	open := ui.NewSignal(false)
	chosen := ui.NewSignal(0)
	options := []string{"全部订单", "进行中", "已完成", "已取消"}
	ui.Column().Style(s.Gap(10), s.AlignSelf(s.Stretch), s.Align(s.Start)).Children(func() {
		antmobile.Dropdown(open, func() {
			antmobile.Button("筛选", antmobile.ButtonSize(antmobile.SizeSmall),
				antmobile.ButtonFill(antmobile.FillOutline),
				antmobile.ButtonOnClick(func() { open.Set(!open.Get()) }))
		}, antmobile.DropdownOptions(options), antmobile.DropdownOnSelect(func(index int) {
			chosen.Set(index)
		}), antmobile.DropdownOnVisibleChange(nil))
		ui.Text(func() string {
			return "当前筛选：" + options[chosen.Get()]
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample
