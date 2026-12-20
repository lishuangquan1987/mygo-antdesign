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
		Summary:  "输入与搜索：Input / TextArea / SearchBar",
		Samples: []sample.Sample{
			{
				Title:       "输入框",
				Description: "占位、有值状态下的清除按钮与多行文本域",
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
				Description: "按钮唤起底部日期滚轮；取消不改值，确定才写回",
				Code:        sample.Extract(demosSrc, "datePickerDemo"),
				View:        DatePickerDemo,
				Page:        "M-DatePicker",
			},
			{
				Title:       "数字输入",
				Description: "Slider / Stepper / Rate / PasscodeInput",
				Code:        sample.Extract(demosMoreSrc, "numberInputs"),
				View:        NumberInputs,
				Page:        "M-Number",
			},
		},
	}
}

// sample:inputBasic
// InputBasicDemo 基础输入框与多行文本域。
func InputBasicDemo() {
	ui.Column().Style(s.Gap(12)).Children(func() {
		// 初始有值，聚焦后才显示清除按钮（Input 的默认 onlyShowClearWhenFocus）。
		antmobile.Input(ui.NewSignal("可清除内容"), antmobile.InputPlaceholder("请输入内容"), antmobile.InputAllowClear(true))
		antmobile.TextArea(ui.NewSignal(""), antmobile.TextAreaPlaceholder("多行描述"), antmobile.TextAreaRows(3), antmobile.TextAreaShowCount(true))
	})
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

// sample:numberInputs
// NumberInputs 滑动条 / 步进器 / 评分 / 验证码。
func NumberInputs() {
	v := ui.NewSignal(50.0)
	rate := ui.NewSignal(3)
	ui.Column().Style(s.Gap(12)).Children(func() {
		antmobile.Slider(v, antmobile.SliderRange(0, 100), antmobile.SliderStep(5))
		antmobile.Stepper(ui.NewSignal(1.0), antmobile.StepperRange(0, 10))
		antmobile.Rate(rate, antmobile.RateCount(5))
		antmobile.PasscodeInput(ui.NewSignal(""), antmobile.PasscodePassword(true))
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
				Title:       "骨架屏与空态",
				Description: "Skeleton 占位与 Empty 提示",
				Code:        sample.Extract(demosMoreSrc, "skeletonEmpty"),
				View:        SkeletonEmpty,
				Page:        "M-Skeleton",
			},
			{
				Title:       "公告与步骤条",
				Description: "NoticeBar 与 Steps",
				Code:        sample.Extract(demosMoreSrc, "noticeSteps"),
				View:        NoticeSteps,
				Page:        "M-NoticeBar",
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
				Description: "ScrollMask 边缘渐变与 Image 圆角填充",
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

// sample:skeletonEmpty
// SkeletonEmpty 骨架屏与空状态。
func SkeletonEmpty() {
	ui.Column().Style(s.Gap(16)).Children(func() {
		antmobile.Skeleton(antmobile.SkeletonRows(2))
		antmobile.Empty(antmobile.EmptyDescription("没有订单"))
	})
}

// /sample

// sample:noticeSteps
// NoticeSteps 公告栏与步骤条。
func NoticeSteps() {
	ui.Column().Style(s.Gap(16)).Children(func() {
		antmobile.NoticeBar("活动倒计时 3 天")
		antmobile.Steps(ui.NewSignal(1), []antmobile.Step{{Title: "填写"}, {Title: "确认"}, {Title: "完成"}})
	})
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
		antmobile.Image("https://dummyimage.com/240x120/1677ff/ffffff",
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
				Description: "Segmented 与 CapsuleTabs（各自独立信号）",
				Code:        sample.Extract(demosMoreSrc, "segmentedDemo"),
				View:        SegmentedDemo,
				Page:        "M-Segmented",
			},
			{
				Title:       "侧栏与页签行",
				Description: "SideBar 与 Tabs",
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
// SegmentedDemo 分段控制器与胶囊页签。
func SegmentedDemo() {
	cur := ui.NewSignal(0)
	tab := ui.NewSignal(0)
	ui.Column().Style(s.Gap(12)).Children(func() {
		antmobile.Segmented(cur, []string{"日", "周", "月"}, antmobile.SegmentedBlock(true))
		antmobile.CapsuleTabs(tab, []string{"甲", "乙", "丙"})
	})
}

// /sample

// sample:sideTabsDemo
// SideTabsDemo 侧栏与页签。
func SideTabsDemo() {
	side := ui.NewSignal(0)
	tab := ui.NewSignal(0)
	ui.Row().Style(s.Gap(12), s.Align(s.Start)).Children(func() {
		antmobile.SideBar(side, []string{"推荐", "热销", "新品"})
		antmobile.Tabs(tab, []string{"全部", "待付款", "已完成"})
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
				Title:       "复选列表与卡片选择",
				Description: "CheckList 多选（CheckListMultiple）与 Selector 单选",
				Code:        sample.Extract(demosMoreSrc, "checkSelector"),
				View:        CheckSelector,
				Page:        "M-CheckList",
			},
			{
				Title:       "滚轮选择",
				Description: "PickerView 与 CascadePickerView",
				Code:        sample.Extract(demosMoreSrc, "pickerViewDemo"),
				View:        PickerViewDemo,
				Page:        "M-Picker",
			},
			{
				Title:       "多列与级联弹层",
				Description: "多列 Picker、CascadePicker 与任意深度 CascaderView",
				Code:        sample.Extract(demosMoreSrc, "cascadeDemo"),
				View:        CascadeDemo,
				Page:        "M-CascadePicker",
			},
			{
				Title:       "复选组与树形选择",
				Description: "CheckboxGroup 与多选 TreeSelect",
				Code:        sample.Extract(demosMoreSrc, "treeSelectDemo"),
				View:        TreeSelectDemo,
				Page:        "M-TreeSelect",
			},
			{
				Title:       "日历",
				Description: "Calendar 单日 / CalendarRange 区间与月份切换",
				Code:        sample.Extract(demosMoreSrc, "calendarDemo"),
				View:        CalendarDemo,
				Page:        "M-Calendar",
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
// CheckSelector 复选列表与选择卡片。
func CheckSelector() {
	cur := ui.NewSignal(0)
	ui.Column().Style(s.Gap(16)).Children(func() {
		// 默认选中一项，展示行尾主色对勾；CheckList 默认单选，多选需显式开启。
		antmobile.CheckList(ui.NewSet(0), []string{"选项甲", "选项乙", "选项丙"}, antmobile.CheckListMultiple(true))
		antmobile.Selector(cur, []string{"卡片甲", "卡片乙"})
	})
}

// /sample

// sample:pickerViewDemo
// PickerViewDemo 内嵌滚轮与级联滚轮。
func PickerViewDemo() {
	top := ui.NewSignal(0)
	ui.Column().Style(s.Gap(16)).Children(func() {
		antmobile.PickerView(ui.NewSignal(0), []string{"周一", "周二", "周三"})
		antmobile.CascadePickerView(top, []antmobile.CascaderOptionData{
			{Label: "浙江", Children: []antmobile.CascaderOptionData{{Label: "杭州"}, {Label: "宁波"}}},
			{Label: "江苏", Children: []antmobile.CascaderOptionData{{Label: "南京"}}},
		})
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
		antmobile.CascadePicker(open, top, cascadeData(), antmobile.CascadeTitle("选择地区"))
		antmobile.CascaderView(cascaderTop, cascadeData())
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
			},
			{
				Title:       "浮动面板",
				Description: "上下拖拽把手，按惯性吸附到 150 / 320 DIP 锚点",
				Code:        sample.Extract(demosMoreSrc, "floatingPanelDemo"),
				View:        FloatingPanelDemo,
				Page:        "M-FloatingPanel",
			},
			{
				Title:       "水印",
				Description: "平铺旋转文字水印",
				Code:        sample.Extract(demosMoreSrc, "waterMarkDemo"),
				View:        WaterMarkDemo,
				Page:        "M-WaterMark",
			},
			{
				Title:       "悬浮气泡与加载",
				Description: "FloatingBubble 拖拽吸附与 SpinLoading / DotLoading",
				Code:        sample.Extract(demosMoreSrc, "bubbleLoading"),
				View:        BubbleLoading,
				Page:        "M-Loading",
			},
			{
				Title:       "气泡与索引条",
				Description: "Popover 气泡卡片与 IndexBar 触摸索引",
				Code:        sample.Extract(demosMoreSrc, "popoverIndex"),
				View:        PopoverIndex,
				Page:        "M-Popover",
			},
			{
				Title:       "无限滚动与图片查看",
				Description: "InfiniteScroll 触底加载与 ImageViewer 手势翻页",
				Code:        sample.Extract(demosMoreSrc, "infiniteViewer"),
				View:        InfiniteViewer,
				Page:        "M-InfiniteScroll",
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

// sample:bubbleLoading
// BubbleLoading 悬浮气泡与加载指示。
func BubbleLoading() {
	ui.Column().Style(s.Gap(16), s.Align(s.Start)).Children(func() {
		antmobile.SpinLoading(antmobile.LoadingText("加载中"))
		antmobile.DotLoading(antmobile.LoadingText("上传中"))
		antmobile.FloatingBubble(antmobile.FloatingBubbleOnClick(func() {}))
	})
}

// /sample

// sample:popoverIndex
// PopoverIndex 气泡卡片与索引条。
func PopoverIndex() {
	open := ui.NewSignal(false)
	cur := ui.NewSignal(0)
	ui.Row().Style(s.Gap(24), s.Align(s.Start)).Children(func() {
		btn := antmobile.Button("更多", antmobile.ButtonOnClick(func() { open.Set(!open.Peek()) }))
		antmobile.Popover(btn, open, antmobile.PopoverContent(func() {
			ui.Text("气泡内容")
		}))
		antmobile.IndexBar(cur, []string{"A", "B", "C", "D"})
	})
}

// /sample

// sample:infiniteViewer
// InfiniteViewer 无限滚动与图片查看器。
func InfiniteViewer() {
	loading := ui.NewSignal(false)
	more := ui.NewSignal(true)
	open := ui.NewSignal(false)
	page := ui.NewSignal(0)
	ui.Column().Style(s.Gap(12)).Children(func() {
		antmobile.Button("打开图片查看器", antmobile.ButtonOnClick(func() { open.Set(true) }))
		antmobile.Button("切换没有更多", antmobile.ButtonOnClick(func() { more.Set(!more.Peek()) }))
		antmobile.ImageViewer(open, page, 3, func(i int) {
			antmobile.Image("https://dummyimage.com/390x300/1677ff/ffffff",
				antmobile.ImageWidthDIP(390), antmobile.ImageHeightDIP(300))
		})
		antmobile.InfiniteScroll(
			antmobile.InfiniteScrollHasMoreSignal(more),
			antmobile.InfiniteScrollOnLoad(func() { more.Set(false) }),
			antmobile.InfiniteScrollLoading(loading),
		)
	})
}

// /sample
