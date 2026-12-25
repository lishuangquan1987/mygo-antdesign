package mobiledemo

import (
	_ "embed"
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
	sample "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
)

// 输入 / 展示 / 导航 / 选择 / 其他示例分组。展示片段由 sample: 标记与
// embed 提取，二者同源（与本包 demos.go 同一约定）。

// inputDemo 输入类示例分组。
func inputDemo() sample.WidgetDemo {
	return sample.WidgetDemo{
		Name:     "M-Input",
		Package:  "ant-mobile",
		Category: sample.CatInput,
		Summary:  "输入与搜索：Input / SearchBar / Form / DatePicker",
		Samples: []sample.Sample{
			{
				Title:       "输入框",
				Description: "占位、有值状态下的清除按钮",
				Code:        sample.Extract(demosMoreSrc, "inputBasic"),
				View:        InputBasicDemo,
				Page:        "M-Input",
			},
			{
				Title:       "输入框状态",
				Description: "禁用、只读与密码输入",
				Code:        sample.Extract(demosMoreSrc, "inputStates"),
				View:        InputStates,
				Page:        "M-Input",
			},
			{
				Title:       "搜索栏",
				Description: "灰底圆角输入域与取消按钮",
				Code:        sample.Extract(demosMoreSrc, "searchBarDemo"),
				View:        SearchBarDemo,
				Page:        "M-SearchBar",
			},
			{
				Title:       "表单",
				Description: "label 行布局、必填标记、错误与帮助文案",
				Code:        sample.Extract(demosMoreSrc, "formDemo"),
				View:        FormDemo,
				Page:        "M-Form",
			},
			{
				Title:       "表单提交",
				Description: "垂直布局、显式 submit 按钮（含键盘 Enter）与结果反馈",
				Code:        sample.Extract(demosMoreSrc, "formSubmitDemo"),
				View:        FormSubmitDemo,
				Page:        "M-Form",
			},
			{
				Title:       "日期选择",
				Description: "按钮唤起底部日期滚轮；取消不改值，确定才写回；另展示 DatePickerLoading(true) 的标题/禁用确定/SpinLoading",
				Code:        sample.Extract(demosSrc, "datePickerDemo"),
				View:        DatePickerDemo,
				Page:        "M-DatePicker",
			},
		},
	}
}

// sample:inputBasic
// InputBasicDemo 基础输入框：有值清除按钮。
func InputBasicDemo() {
	// 初始有值，聚焦后才显示清除按钮（Input 的默认 onlyShowClearWhenFocus）。
	antmobile.Input(ui.NewSignal("可清除内容"), antmobile.InputPlaceholder("请输入内容"), antmobile.InputAllowClear(true))
}

// /sample

// sample:searchBarDemo
// SearchBarDemo 搜索栏：灰底圆角输入域与取消按钮。
func SearchBarDemo() {
	antmobile.SearchBar(ui.NewSignal(""), antmobile.SearchBarPlaceholder("搜索商品"), antmobile.SearchBarShowCancel(true))
}

// /sample

// sample:inputStates
// InputStates 禁用 / 只读 / 密码态。
func InputStates() {
	ui.Column().Style(s.Gap(8)).Children(func() {
		antmobile.Input(ui.NewSignal("禁用输入"), antmobile.InputDisabled(true))
		antmobile.Input(ui.NewSignal("只读内容"), antmobile.InputReadOnly(true))
		antmobile.Input(ui.NewSignal("123456"), antmobile.InputPassword(true))
	})
}

// /sample

// sample:formDemo
// FormDemo 必填、帮助与错误提示。
func FormDemo() {
	antmobile.Form([]antmobile.FormItemConfig{
		{Label: "姓名", Required: true, Help: "请输入真实姓名", Child: func() { antmobile.Input(ui.NewSignal(""), antmobile.InputPlaceholder("请输入姓名")) }},
		{Label: "手机号", Invalid: true, InvalidText: "手机号格式不正确", Child: func() { antmobile.Input(ui.NewSignal("138"), antmobile.InputPlaceholder("请输入手机号")) }},
	})
}

// /sample

// sample:formSubmitDemo
// FormSubmitDemo 垂直布局、显式提交按钮与结果反馈。
func FormSubmitDemo() {
	name := ui.NewSignal("")
	result := ui.NewSignal("")
	ui.Column().Style(s.Gap(12)).Children(func() {
		antmobile.Form([]antmobile.FormItemConfig{
			{Label: "姓名", Required: true, Help: "提交后显示结果", Child: func() {
				antmobile.Input(name, antmobile.InputPlaceholder("请输入姓名"), antmobile.InputAllowClear(true))
			}},
		}, antmobile.FormVertical(true),
			antmobile.FormFooterSubmit(func(submit func()) {
				ui.Column().Style(s.Gap(10), s.AlignSelf(s.Stretch)).Children(func() {
					antmobile.Button("重置", antmobile.ButtonFill(antmobile.FillOutline), antmobile.ButtonBlock(), antmobile.ButtonOnClick(func() {
						name.Set("")
						result.Set("已重置")
					}))
					antmobile.Button("提交", antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonBlock(), antmobile.ButtonOnClick(submit))
				})
			}),
			antmobile.FormOnSubmit(func() {
				if name.Get() == "" {
					result.Set("请先填写姓名")
					return
				}
				result.Set("已提交：" + name.Get())
			}),
		)
		ui.Text(func() string {
			if result.Get() == "" {
				return "尚未提交"
			}
			return result.Get()
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// displayDemo 展示类示例分组。
func displayDemo() sample.WidgetDemo {
	return sample.WidgetDemo{
		Name:     "M-Display",
		Package:  "ant-mobile",
		Category: sample.CatDisplay,
		Summary:  "列表与折叠：List / Avatar / Collapse / Skeleton",
		Samples: []sample.Sample{
			{
				Title:       "列表",
				Description: "header / extra / 箭头 / 可点击行与结果反馈",
				Code:        sample.Extract(demosMoreSrc, "listDemo"),
				View:        ListDemo,
				Page:        "M-List",
			},
			{
				Title:       "头像",
				Description: "文字 / 图标头像",
				Code:        sample.Extract(demosMoreSrc, "avatarDemo"),
				View:        AvatarDemo,
				Page:        "M-Avatar",
			},
			{
				Title:       "折叠面板",
				Description: "手风琴展开收起",
				Code:        sample.Extract(demosMoreSrc, "collapseDemo"),
				View:        CollapseDemo,
				Page:        "M-Collapse",
			},
			{
				Title:       "骨架屏",
				Description: "Skeleton 头像 / 多行占位与动画开关",
				Code:        sample.Extract(demosMoreSrc, "skeletonDemo"),
				View:        SkeletonDemo,
				Page:        "M-Skeleton",
				Category:    sample.CatFeedback,
			},
			{
				Title:       "公告栏",
				Description: "NoticeBar 超宽滚动公告与可关闭按钮",
				Code:        sample.Extract(demosMoreSrc, "noticeDemo"),
				View:        NoticeDemo,
				Page:        "M-NoticeBar",
				Category:    sample.CatGuide,
			},
			{
				Title:       "卡片",
				Description: "标题 / 副标题 / extra / 页脚与点击结果反馈",
				Code:        sample.Extract(demosMoreSrc, "cardDemo"),
				View:        CardDemo,
				Page:        "M-Card",
			},
			{
				Title:       "文本省略",
				Description: "单行 / 多行截断与展开收起",
				Code:        sample.Extract(demosMoreSrc, "ellipsisDemo"),
				View:        EllipsisDemo,
				Page:        "M-Ellipsis",
			},
			{
				Title:       "滚动遮罩与图片",
				Description: "ScrollMask 边缘渐变与 Image 内联 SVG（离线可用）",
				Code:        sample.Extract(demosMoreSrc, "scrollImage"),
				View:        ScrollImage,
				Page:        "M-Image",
			},
		},
	}
}

// sample:listDemo
// ListDemo 列表行形态。
func ListDemo() {
	clicked := ui.NewSignal("尚未点击")
	ui.Column().Style(s.Gap(8)).Children(func() {
		antmobile.List([]antmobile.ListItem{
			{Title: "订单详情", Extra: "查看", Arrow: true, OnClick: func() { clicked.Set("点击了：订单详情") }},
			{Title: "收货地址", Extra: "修改", Arrow: true, OnClick: func() { clicked.Set("点击了：收货地址") }},
			{Title: "客服中心", Disabled: true},
		}, antmobile.ListHeader("我的"))
		ui.Text(func() string { return clicked.Get() }).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:avatarDemo
// AvatarDemo 文字与图标头像。
func AvatarDemo() {
	ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
		antmobile.AvatarText("李")
		antmobile.AvatarIcon(antmobile.Icon(antmobile.IconUserOutline))
	})
}

// /sample

// sample:collapseDemo
// CollapseDemo 手风琴折叠。
func CollapseDemo() {
	active := ui.NewSignal(0)
	antmobile.Collapse(active, []antmobile.CollapseItem{
		{Title: "第一项", Content: func() { ui.Text("内容一") }},
		{Title: "第二项", Content: func() { ui.Text("内容二") }},
	})
}

// /sample

// sample:skeletonDemo
// SkeletonDemo 骨架屏占位。
func SkeletonDemo() {
	ui.Column().Style(s.Gap(16)).Children(func() {
		antmobile.Skeleton(antmobile.SkeletonAvatar(true), antmobile.SkeletonRows(2))
		antmobile.Skeleton(antmobile.SkeletonRows(3), antmobile.SkeletonAnimated(false))
	})
}

// /sample

// sample:noticeDemo
// NoticeDemo 公告栏。
func NoticeDemo() {
	antmobile.NoticeBar("活动倒计时 3 天，先到先得", antmobile.NoticeBarClosable(true))
}

// /sample

// sample:cardDemo
// CardDemo 卡片完整形态。
func CardDemo() {
	clicked := ui.NewSignal("尚未点击")
	antmobile.Card(func() {
		ui.Column().Style(s.Gap(6)).Children(func() {
			ui.Text("卡片正文内容，演示内边距与文字色。")
			ui.Text(func() string { return clicked.Get() }).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
	},
		antmobile.CardTitle("订单卡片"),
		antmobile.CardSubtitle("副标题说明"),
		antmobile.CardExtra("查看"),
		antmobile.CardFooter("更新时间 12:00"),
		antmobile.CardOnClick(func() { clicked.Set("点击了卡片") }),
	)
}

// /sample

// sample:ellipsisDemo
// EllipsisDemo 单行与多行省略。
func EllipsisDemo() {
	ui.Column().Style(s.Gap(12)).Children(func() {
		antmobile.Ellipsis("单行省略：这是一段很长很长的描述文字，超出宽度后以省略号截断。")
		antmobile.Ellipsis("多行省略：这是一段很长很长的描述文字，用于演示多行截断与展开收起交互。",
			antmobile.EllipsisRows(2), antmobile.EllipsisExpandable(true))
	})
}

// /sample

// sample:scrollImage
// ScrollImage 滚动遮罩与图片。
func ScrollImage() {
	ui.Column().Style(s.Gap(12)).Children(func() {
		antmobile.ScrollMask(func() {
			antmobile.List([]antmobile.ListItem{{Title: "可滚动内容一"}, {Title: "可滚动内容二"}})
		}, antmobile.ScrollMaskBottom(true))
		// 内联 SVG：Image 本地解析，无需网络（真实项目可换成自己的插画 / 资源）。
		antmobile.Image(`<svg xmlns="http://www.w3.org/2000/svg" width="240" height="120" viewBox="0 0 240 120"><rect width="240" height="120" fill="#1677ff"/><circle cx="188" cy="34" r="24" fill="#ffffff" fill-opacity="0.85"/><path d="M0 120 L66 66 L116 94 L168 54 L240 102 L240 120 Z" fill="#ffffff" fill-opacity="0.3"/></svg>`,
			antmobile.ImageFit(antmobile.ImageFitCover),
			antmobile.ImageWidthDIP(160), antmobile.ImageHeightDIP(80),
			antmobile.ImageRadiusDIP(8),
		)
	})
}

// /sample

// navDemo 导航类示例分组。
func navDemo() sample.WidgetDemo {
	return sample.WidgetDemo{
		Name:     "M-Nav",
		Package:  "ant-mobile",
		Category: sample.CatNav,
		Summary:  "导航：NavBar / TabBar / SideBar / Segmented / Tabs",
		Samples: []sample.Sample{
			{
				Title:       "导航栏",
				Description: "返回按钮 + 标题 + 右侧内容",
				Code:        sample.Extract(demosMoreSrc, "navBarDemo"),
				View:        NavBarDemo,
				Page:        "M-NavBar",
			},
			{
				Title:       "底部页签",
				Description: "受控 TabBar，图标 + 徽标",
				Code:        sample.Extract(demosMoreSrc, "tabBarDemo"),
				View:        TabBarDemo,
				Page:        "M-TabBar",
			},
			{
				Title:       "分段选择",
				Description: "Segmented 受控选中、块级与整组禁用",
				Code:        sample.Extract(demosMoreSrc, "segmentedDemo"),
				View:        SegmentedDemo,
				Page:        "M-Segmented",
				Category:    sample.CatDisplay,
			},
			{
				Title:       "侧栏与页签行",
				Description: "SideBar 禁用项与 TabsContent 内容联动",
				Code:        sample.Extract(demosMoreSrc, "sideTabsDemo"),
				View:        SideTabsDemo,
				Page:        "M-SideBar",
			},
		},
	}
}

// sample:navBarDemo
// NavBarDemo 导航栏。
func NavBarDemo() {
	antmobile.NavBar("订单详情", antmobile.NavBarBack(true), antmobile.NavBarBackText("返回"),
		antmobile.NavBarRight(func() {
			antmobile.Icon(antmobile.IconSearchOutline, antmobile.IconSizeDIP(22))
		}))
}

// /sample

// sample:tabBarDemo
// TabBarDemo 底部页签。
func TabBarDemo() {
	tab := ui.NewSignal(0)
	antmobile.TabBar(tab, []antmobile.TabBarItem{
		{Title: "首页", Icon: func() { antmobile.Icon(antmobile.IconAppOutline, antmobile.IconSizeDIP(24)) }},
		{Title: "我的", Icon: func() { antmobile.Icon(antmobile.IconUserOutline, antmobile.IconSizeDIP(24)) }, Badge: "3"},
		{Title: "设置"},
	})
}

// /sample

// sample:segmentedDemo
// SegmentedDemo 分段控制器。
func SegmentedDemo() {
	cur := ui.NewSignal(0)
	ui.Column().Style(s.Gap(12), s.AlignSelf(s.Stretch)).Children(func() {
		antmobile.Segmented(cur, []string{"日", "周", "月"}, antmobile.SegmentedBlock(true))
		antmobile.Segmented(ui.NewSignal(1), []string{"禁用甲", "禁用乙"}, antmobile.SegmentedDisabled(true))
	})
}

// /sample

// sample:sideTabsDemo
// SideTabsDemo 侧栏与页签内容。
func SideTabsDemo() {
	side := ui.NewSignal(0)
	tab := ui.NewSignal(0)
	contents := []string{"全部订单：订单 #1001、#1003", "待付款：订单 #1002", "已完成：订单 #1001"}
	sideItems := []string{"全部订单", "待付款订单", "已完成订单", "下架"}
	ui.Row().Style(s.Gap(12), s.Align(s.Start), s.AlignSelf(s.Stretch)).Children(func() {
		antmobile.SideBar(side, sideItems,
			antmobile.SideBarDisabled([]bool{false, false, false, true}),
			antmobile.SideBarOnChange(func(i int) {
				if i >= 0 && i < len(contents) {
					tab.Set(i)
				}
			}))
		ui.Box().Style(s.Grow(1), s.Shrink(1)).Children(func() {
			antmobile.Tabs(tab, []string{"全部", "待付款", "已完成"},
				antmobile.TabsOnChange(func(i int) {
					if i >= 0 && i < len(sideItems)-1 {
						side.Set(i)
					}
				}),
				antmobile.TabsContent(func(i int) {
					ui.Text(contents[i]).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
				}),
			)
		})
	})
}

// /sample

// selectDemo 选择类示例分组。
func selectDemo() sample.WidgetDemo {
	return sample.WidgetDemo{
		Name:     "M-Select",
		Package:  "ant-mobile",
		Category: sample.CatInput,
		Summary:  "选择：Checkbox / Radio / Switch / CheckList / Selector / Picker",
		Samples: []sample.Sample{
			{
				Title:       "开关与单复选",
				Description: "Switch / Checkbox / Radio",
				Code:        sample.Extract(demosMoreSrc, "switchCheck"),
				View:        SwitchCheck,
				Page:        "M-Switch",
			},
			{
				Title:       "复选列表",
				Description: "CheckList 多选（CheckListMultiple）、默认单选与禁用项",
				Code:        sample.Extract(demosMoreSrc, "checkSelector"),
				View:        CheckSelector,
				Page:        "M-CheckList",
			},
			{
				Title:       "滚轮选择",
				Description: "PickerView、CascadePickerView 与 PickerLoading/CascadeLoading(true) 的加载态（含自定义 loadingContent，隐藏滚轮）",
				Code:        sample.Extract(demosMoreSrc, "pickerViewDemo"),
				View:        PickerViewDemo,
				Page:        "M-Picker",
			},
			{
				Title:       "底部滚轮选择",
				Description: "Picker 弹层：取消回滚、确定写回并自动关闭",
				Code:        sample.Extract(demosMoreSrc, "pickerDemo"),
				View:        PickerDemo,
				Page:        "M-Picker",
			},
			{
				Title:       "多列与级联弹层",
				Description: "多列 Picker、CascadePicker、CascaderView 与 CascadeLoading(true) 的 Skeleton 加载态",
				Code:        sample.Extract(demosMoreSrc, "cascadeDemo"),
				View:        CascadeDemo,
				Page:        "M-CascadePicker",
				Category:    sample.CatInput,
			},
			{
				Title:       "复选组与树形选择",
				Description: "CheckboxGroup 与多选 TreeSelect",
				Code:        sample.Extract(demosMoreSrc, "treeSelectDemo"),
				View:        TreeSelectDemo,
				Page:        "M-TreeSelect",
				Category:    sample.CatExperimental,
			},
			{
				Title:       "日历",
				Description: "Calendar 单日 / CalendarRange 区间与月份切换",
				Code:        sample.Extract(demosMoreSrc, "calendarDemo"),
				View:        CalendarDemo,
				Page:        "M-Calendar",
				Category:    sample.CatExperimental,
			},
		},
	}
}

// sample:switchCheck
// SwitchCheck 开关 / 复选 / 单选。
func SwitchCheck() {
	checked := ui.NewSignal(false)
	cur := ui.NewSignal(0)
	ui.Column().Style(s.Gap(12)).Children(func() {
		antmobile.Switch(checked)
		antmobile.Checkbox(ui.NewSignal(false), "选项甲")
		antmobile.RadioGroup(cur, []string{"甲", "乙", "丙"})
	})
}

// /sample

// sample:checkSelector
// CheckSelector 复选列表。
func CheckSelector() {
	ui.Column().Style(s.Gap(16), s.AlignSelf(s.Stretch)).Children(func() {
		// 默认选中一项，展示行尾主色对勾；CheckList 默认单选，多选需显式开启。
		antmobile.CheckList(ui.NewSet(0), []string{"选项甲", "选项乙", "选项丙"}, antmobile.CheckListMultiple(true))
		antmobile.CheckList(ui.NewSet(1), []string{"单选甲", "单选乙"})
		antmobile.CheckList(ui.NewSet(0), []string{"可选", "禁选"}, antmobile.CheckListDisabled([]bool{false, true}))
	})
}

// /sample

// sample:pickerViewDemo
// PickerViewDemo 内嵌滚轮与级联滚轮。
func PickerViewDemo() {
	top := ui.NewSignal(0)
	ui.Column().Style(s.Gap(16)).Children(func() {
		antmobile.PickerView(ui.NewSignal(0), []string{"周一", "周二", "周三"}, antmobile.PickerAriaLabel("日期"))
		antmobile.CascadePickerView(top, []antmobile.CascaderOptionData{
			{Label: "浙江", Children: []antmobile.CascaderOptionData{{Label: "杭州"}, {Label: "宁波"}}},
			{Label: "江苏", Children: []antmobile.CascaderOptionData{{Label: "南京"}}},
		})
		ui.Text("加载状态：PickerLoading(true)").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		antmobile.PickerView(ui.NewSignal(0), []string{"选项甲", "选项乙"},
			antmobile.PickerAriaLabel("加载示例"), antmobile.PickerLoading(true),
			antmobile.PickerLoadingContent(func() ui.Element { return ui.Text("正在加载选项…") }))
		ui.Text("级联加载：CascadeLoading(true)").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		antmobile.CascadePickerViewWith(top, cascadeData(), antmobile.CascadeLoading(true),
			antmobile.CascadeLoadingContent(func() ui.Element { return ui.Text("正在加载地区…") }),
			antmobile.CascadeAriaLabels([]string{"省份", "城市", "区县"}))
	})
}

// /sample

// cascadeData 级联示例数据（省 → 市 → 区）。
func cascadeData() []antmobile.CascaderOptionData {
	return []antmobile.CascaderOptionData{
		{Label: "浙江", Children: []antmobile.CascaderOptionData{
			{Label: "杭州", Children: []antmobile.CascaderOptionData{{Label: "西湖"}, {Label: "滨江"}}},
			{Label: "宁波"},
		}},
		{Label: "江苏", Children: []antmobile.CascaderOptionData{{Label: "南京"}}},
	}
}

// sample:cascadeDemo
// CascadeDemo 多列 Picker 与级联弹层。
func CascadeDemo() {
	pickerOpen := ui.NewSignal(false)
	multi := ui.NewSignal(0)
	pickerText := ui.NewSignal("未选择")
	open := ui.NewSignal(false)
	top := ui.NewSignal(0)
	cascaderTop := ui.NewSignal(0)
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
			antmobile.Button("多列 Picker", antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonOnClick(func() { pickerOpen.Set(true) }))
			antmobile.Button("级联选择弹层", antmobile.ButtonOnClick(func() { open.Set(true) }))
		})
		ui.Text(func() string { return "Picker 已选：" + pickerText.Get() }).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		antmobile.Popup(pickerOpen, func() {
			antmobile.Picker(multi, nil, antmobile.PickerColumns([]antmobile.PickerColumn{
				{Options: []string{"周一", "周二"}},
				{Options: []string{"上午", "下午"}},
			}), antmobile.PickerTitle("选择时段"),
				antmobile.PickerOnSelect(func(values []int) {
					days := []string{"周一", "周二"}
					halves := []string{"上午", "下午"}
					pickerText.Set(fmt.Sprintf("%s %s", days[values[0]], halves[values[1]]))
				}),
				antmobile.PickerOnClose(func() { pickerOpen.Set(false) }),
			)
		}, antmobile.PopupPositionOf(antmobile.PopupBottom))
		antmobile.CascadePicker(open, top, cascadeData(), antmobile.CascadeTitle("选择地区"),
			antmobile.CascadeAriaLabels([]string{"省份", "城市", "区县"}))
		antmobile.CascaderView(cascaderTop, cascadeData())
		ui.Text("列表加载：CascadeLoading(true)（Skeleton）").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		antmobile.CascaderViewWith(ui.NewSignal(0), cascadeData(), antmobile.CascadeLoading(true))
	})
}

// /sample

// sample:treeSelectDemo
// TreeSelectDemo 多选树形选择弹层。
func TreeSelectDemo() {
	sel := ui.NewSet[int]()
	open := ui.NewSignal(false)
	antmobile.CheckboxGroup(sel, []string{"选项甲", "选项乙", "选项丙"},
		antmobile.CheckboxGroupVertical(true))
	antmobile.Button("打开树形选择", antmobile.ButtonOnClick(func() { open.Set(true) }))
	antmobile.TreeSelect(open, []antmobile.CascaderOptionData{
		{Label: "华东", Children: []antmobile.CascaderOptionData{{Label: "上海"}, {Label: "杭州"}}},
		{Label: "华北", Children: []antmobile.CascaderOptionData{{Label: "北京"}}},
	}, antmobile.TreeSelectMultiple(true),
		antmobile.TreeSelectOnCheck(func([]string, bool) {}))
}

// /sample

// sample:calendarDemo
// CalendarDemo 单日与区间日历。
func CalendarDemo() {
	day := ui.NewSignal(time.Now())
	start, end := ui.NewSignal(time.Now()), ui.NewSignal(time.Now())
	ui.Column().Style(s.Gap(12)).Children(func() {
		antmobile.Calendar(day, antmobile.CalendarOnChoose(func(time.Time) {}))
		antmobile.CalendarRange(start, end, antmobile.CalendarOnRange(func(time.Time, time.Time) {}))
	})
}

// /sample

// miscDemo 其他示例分组（页脚 / 悬浮气泡 / 浮动面板）。
func miscDemo() sample.WidgetDemo {
	return sample.WidgetDemo{
		Name:     "M-Misc",
		Package:  "ant-mobile",
		Category: sample.CatOther,
		Summary:  "页脚 / 悬浮气泡 / 浮动面板 / 水印",
		Samples: []sample.Sample{
			{
				Title:       "页脚",
				Description: "链接行",
				Code:        sample.Extract(demosMoreSrc, "footerDemo"),
				View:        FooterDemo,
				Page:        "M-Footer",
				Category:    sample.CatDisplay,
			},
			{
				Title:       "浮动面板",
				Description: "上下拖拽把手，按惯性吸附到 150 / 320 DIP 锚点",
				Code:        sample.Extract(demosMoreSrc, "floatingPanelDemo"),
				View:        FloatingPanelDemo,
				Page:        "M-FloatingPanel",
				Category:    sample.CatDisplay,
			},
			{
				Title:       "水印",
				Description: "平铺旋转文字水印",
				Code:        sample.Extract(demosMoreSrc, "waterMarkDemo"),
				View:        WaterMarkDemo,
				Page:        "M-WaterMark",
				Category:    sample.CatDisplay,
			},
			{
				Title:       "加载指示",
				Description: "SpinLoading / DotLoading 与并排加载文案",
				Code:        sample.Extract(demosMoreSrc, "loadingIndicators"),
				View:        LoadingIndicators,
				Page:        "M-Loading",
				Category:    sample.CatFeedback,
			},
			{
				Title:       "气泡卡片",
				Description: "Popover 浅色 / 深色气泡，点击外部或 Esc 关闭",
				Code:        sample.Extract(demosMoreSrc, "popoverDemo"),
				View:        PopoverDemo,
				Page:        "M-Popover",
				Category:    sample.CatFeedback,
			},
			{
				Title:       "无限滚动",
				Description: "InfiniteScroll 加载中 / 没有更多与重新加载",
				Code:        sample.Extract(demosMoreSrc, "infiniteScrollDemo"),
				View:        InfiniteScrollDemo,
				Page:        "M-InfiniteScroll",
				Category:    sample.CatDisplay,
			},
		},
	}
}

// sample:footerDemo
// FooterDemo 页脚链接行。
func FooterDemo() {
	antmobile.Footer(antmobile.FooterLinks([]string{"官网", "隐私政策", "联系我们"}))
}

// /sample

// sample:floatingPanelDemo
// FloatingPanelDemo 可拖拽浮动面板（宿主需明确高度）。
func FloatingPanelDemo() {
	anchor := ui.NewSignal(0)
	// 面板宿主需要明确高度（FloatingPanel 绝对定位在宿主底部；anchors 是
	// 从宿主底部向上的 DIP 高度，对齐 antd-mobile anchors:number[]）。
	host := ui.Box().Style(
		s.Height(360), s.AlignSelf(s.Stretch),
		s.Background(s.Palette.Background),
	)
	host.Children(func() {
		antmobile.FloatingPanel(anchor, func() {
			ui.Column().Style(s.Gap(8), s.Padding(12)).Children(func() {
				ui.Text("面板内容").Style(s.FontWeight(600), s.FontSize(15), s.TextColor(s.Palette.Text))
				ui.Text("上下拖拽把手，按惯性吸附到 150 / 320 DIP 档位。").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
		}, antmobile.FloatingPanelAnchors([]float32{150, 320}))
	})
}

// /sample

// sample:waterMarkDemo
// WaterMarkDemo 平铺水印（宿主需内容高度）。
func WaterMarkDemo() {
	antmobile.WaterMark(func() {
		// 宿主要有内容高度；水印铺满宿主矩形。
		ui.Box().Style(s.Height(140), s.AlignSelf(s.Stretch)).Children(func() {
			ui.Text("正文内容")
		})
	}, "机密文件", antmobile.WaterMarkRotation(30))
}

// /sample

// sample:loadingIndicators
// LoadingIndicators 加载指示。
func LoadingIndicators() {
	ui.Column().Style(s.Gap(16), s.Align(s.Start)).Children(func() {
		antmobile.SpinLoading(antmobile.LoadingText("加载中"))
		antmobile.DotLoading(antmobile.LoadingText("上传中"))
	})
}

// /sample

// sample:popoverDemo
// PopoverDemo 气泡卡片。
func PopoverDemo() {
	open := ui.NewSignal(false)
	closed := ui.NewSignal("")
	ui.Column().Style(s.Gap(10), s.AlignSelf(s.Stretch)).Children(func() {
		btn := antmobile.Button("更多", antmobile.ButtonOnClick(func() { open.Set(!open.Peek()) }))
		antmobile.Popover(btn, open, antmobile.PopoverContent(func() {
			ui.Text("气泡内容")
		}), antmobile.PopoverOnClose(func() { closed.Set("气泡已关闭") }))
		ui.Text(func() string {
			if open.Get() {
				return "气泡已打开，点击外部或按 Esc 关闭"
			}
			if closed.Get() != "" {
				return closed.Get()
			}
			return "点击「更多」打开气泡"
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:infiniteScrollDemo
// InfiniteScrollDemo 无限滚动加载状态。
func InfiniteScrollDemo() {
	c := ui.Current()
	loading := ui.NewSignal(false)
	more := ui.NewSignal(true)
	batches := ui.NewSignal(0)
	var cancel func()
	load := func() {
		if loading.Peek() {
			return
		}
		loading.Set(true)
		cancel = c.After(800*time.Millisecond, func() {
			cancel = nil
			batches.Set(batches.Peek() + 1)
			// 先收口 hasMore，再结束 loading：否则 loading 恢复为 false 的
			// 同一批更新里，处于视口内的 InfiniteScroll 会立刻再次触发 OnLoad。
			more.Set(false)
			loading.Set(false)
		})
	}
	// 主题切换 / 离页会重建视图；取消尚未触发的定时器，避免旧闭包在
	// 800ms 后仍写已卸载的信号。重新加载时 cancel 会换成最新一次定时器。
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	ui.Column().Style(s.Gap(12), s.AlignSelf(s.Stretch)).Children(func() {
		antmobile.InfiniteScroll(
			antmobile.InfiniteScrollHasMoreSignal(more),
			antmobile.InfiniteScrollOnLoad(load),
			antmobile.InfiniteScrollLoading(loading),
		)
		ui.Text(func() string {
			switch {
			case loading.Get():
				return "加载中：正在加载下一批"
			case !more.Get():
				return fmt.Sprintf("没有更多了，已加载 %d 批", batches.Get())
			default:
				return "触底自动加载下一批"
			}
		}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		antmobile.Button("重新加载", antmobile.ButtonOnClick(func() {
			if loading.Peek() {
				return
			}
			more.Set(true)
			load()
		}))
	})
}

// /sample

// sample:pickerDemo
// PickerDemo 底部滚轮选择弹层。
func PickerDemo() {
	open := ui.NewSignal(false)
	idx := ui.NewSignal(0)
	options := []string{"今天送达", "明天送达", "后天送达"}
	ui.Column().Style(s.Gap(10), s.AlignSelf(s.Stretch)).Children(func() {
		antmobile.Button("选择送达时段", antmobile.ButtonOnClick(func() { open.Set(true) }))
		ui.Text(func() string { return "当前选择：" + options[idx.Get()] }).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		antmobile.Popup(open, func() {
			antmobile.Picker(idx, options,
				antmobile.PickerTitle("配送时间"),
				antmobile.PickerOnClose(func() { open.Set(false) }))
		}, antmobile.PopupPositionOf(antmobile.PopupBottom))
	})
}

// /sample
