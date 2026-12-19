package mobiledemo

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
	sample "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
)

// inputDemo 输入类示例分组。
func inputDemo() sample.WidgetDemo {
	text := ui.NewSignal("")
	search := ui.NewSignal("")
	return sample.WidgetDemo{
		Name:     "M-Input",
		Package:  "ant-mobile",
		Category: sample.CatInput,
		Summary:  "输入与搜索：Input / TextArea / SearchBar",
		Samples: []sample.Sample{
			{
				Title:       "输入框",
				Description: "占位、清除按钮",
				View: func() {
					ui.Column().Style(s.Gap(12)).Children(func() {
						antmobile.Input(text, antmobile.InputPlaceholder("请输入内容"), antmobile.InputAllowClear(true))
						antmobile.TextArea(ui.NewSignal(""), antmobile.TextAreaPlaceholder("多行描述"), antmobile.TextAreaRows(3), antmobile.TextAreaShowCount(true))
					})
				},
				Page: "M-Input",
			},
			{
				Title:       "搜索栏",
				Description: "灰底圆角输入域与取消按钮",
				View: func() {
					antmobile.SearchBar(search, antmobile.SearchBarPlaceholder("搜索商品"), antmobile.SearchBarShowCancel(true))
				},
				Page: "M-SearchBar",
			},
			{
				Title:       "表单",
				Description: "label 行布局、必填标记、错误与帮助文案",
				View: func() {
					antmobile.Form([]antmobile.FormItemConfig{
						{Label: "姓名", Required: true, Child: func() { antmobile.Input(ui.NewSignal("")) }},
						{Label: "手机号", Invalid: true, InvalidText: "手机号格式不正确", Child: func() { antmobile.Input(ui.NewSignal("")) }},
					})
				},
				Page: "M-Form",
			},
			{
				Title:       "数字输入",
				Description: "Slider / Stepper / Rate / PasscodeInput",
				View: func() {
					v := ui.NewSignal(50.0)
					rate := ui.NewSignal(3)
					ui.Column().Style(s.Gap(12)).Children(func() {
						antmobile.Slider(v, antmobile.SliderRange(0, 100), antmobile.SliderStep(5))
						antmobile.Stepper(ui.NewSignal(1.0), antmobile.StepperRange(0, 10))
						antmobile.Rate(rate, antmobile.RateCount(5))
						antmobile.PasscodeInput(ui.NewSignal(""), antmobile.PasscodePassword(true))
					})
				},
				Page: "M-Number",
			},
		},
	}
}

// displayDemo 展示类示例分组。
func displayDemo() sample.WidgetDemo {
	active := ui.NewSignal(-1)
	return sample.WidgetDemo{
		Name:     "M-Display",
		Package:  "ant-mobile",
		Category: sample.CatDisplay,
		Summary:  "列表与折叠：List / Avatar / Collapse / Skeleton",
		Samples: []sample.Sample{
			{
				Title:       "列表",
				Description: "header / extra / 箭头 / 点击态",
				View: func() {
					antmobile.List([]antmobile.ListItem{
						{Title: "订单详情", Extra: "查看", Arrow: true},
						{Title: "收货地址", Extra: "修改", Arrow: true},
						{Title: "客服中心"},
					}, antmobile.ListHeader("我的"))
				},
				Page: "M-List",
			},
			{
				Title:       "头像",
				Description: "文字 / 图标头像",
				View: func() {
					ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
						antmobile.AvatarText("李")
						antmobile.AvatarIcon(antmobile.Icon(antmobile.IconUserOutline))
					})
				},
				Page: "M-Avatar",
			},
			{
				Title:       "折叠面板",
				Description: "手风琴展开收起",
				View: func() {
					antmobile.Collapse(active, []antmobile.CollapseItem{
						{Title: "第一项", Content: func() { ui.Text("内容一") }},
						{Title: "第二项", Content: func() { ui.Text("内容二") }},
					})
				},
				Page: "M-Collapse",
			},
			{
				Title:       "骨架屏与空态",
				Description: "Skeleton 占位与 Empty 提示",
				View: func() {
					ui.Column().Style(s.Gap(16)).Children(func() {
						antmobile.Skeleton(antmobile.SkeletonRows(2))
						antmobile.Empty(antmobile.EmptyDescription("没有订单"))
					})
				},
				Page: "M-Skeleton",
			},
			{
				Title:       "公告与步骤条",
				Description: "NoticeBar 与 Steps",
				View: func() {
					ui.Column().Style(s.Gap(16)).Children(func() {
						antmobile.NoticeBar("活动倒计时 3 天")
						antmobile.Steps(ui.NewSignal(1), []antmobile.Step{{Title: "填写"}, {Title: "确认"}, {Title: "完成"}})
					})
				},
				Page: "M-NoticeBar",
			},
			{
				Title:       "卡片",
				Description: "标题 / 副标题 / extra / 页脚与点击态",
				View: func() {
					antmobile.Card(func() {
						ui.Text("卡片正文内容，演示内边距与文字色。")
					},
						antmobile.CardTitle("订单卡片"),
						antmobile.CardSubtitle("副标题说明"),
						antmobile.CardExtra("查看"),
						antmobile.CardFooter("更新时间 12:00"),
						antmobile.CardOnClick(func() {}),
					)
				},
				Page: "M-Card",
			},
			{
				Title:       "文本省略",
				Description: "单行 / 多行截断与展开收起",
				View: func() {
					ui.Column().Style(s.Gap(12)).Children(func() {
						antmobile.Ellipsis("单行省略：这是一段很长很长的描述文字，超出宽度后以省略号截断。")
						antmobile.Ellipsis("多行省略：这是一段很长很长的描述文字，用于演示多行截断与展开收起交互。",
							antmobile.EllipsisRows(2), antmobile.EllipsisExpandable(true))
					})
				},
				Page: "M-Ellipsis",
			},
			{
				Title:       "滚动遮罩与图片",
				Description: "ScrollMask 边缘渐变与 Image 圆角填充",
				View: func() {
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
				},
				Page: "M-Image",
			},
		},
	}
}

// navDemo 导航类示例分组。
func navDemo() sample.WidgetDemo {
	tab := ui.NewSignal(0)
	side := ui.NewSignal(0)
	return sample.WidgetDemo{
		Name:     "M-Nav",
		Package:  "ant-mobile",
		Category: sample.CatNav,
		Summary:  "导航：NavBar / TabBar / SideBar / Segmented / Tabs",
		Samples: []sample.Sample{
			{
				Title:       "导航栏",
				Description: "返回按钮 + 标题 + 右侧内容",
				View: func() {
					antmobile.NavBar("订单详情", antmobile.NavBarBack(true), antmobile.NavBarBackText("返回"))
				},
				Page: "M-NavBar",
			},
			{
				Title:       "底部页签",
				Description: "受控 TabBar，图标 + 徽标",
				View: func() {
					antmobile.TabBar(tab, []antmobile.TabBarItem{
						{Title: "首页", Icon: func() { antmobile.Icon(antmobile.IconAppOutline, antmobile.IconSizeDIP(24)) }},
						{Title: "我的", Icon: func() { antmobile.Icon(antmobile.IconUserOutline, antmobile.IconSizeDIP(24)) }, Badge: "3"},
						{Title: "设置"},
					})
				},
				Page: "M-TabBar",
			},
			{
				Title:       "分段选择",
				Description: "Segmented 与 CapsuleTabs",
				View: func() {
					cur := ui.NewSignal(0)
					ui.Column().Style(s.Gap(12)).Children(func() {
						antmobile.Segmented(cur, []string{"日", "周", "月"}, antmobile.SegmentedBlock(true))
						antmobile.CapsuleTabs(cur, []string{"甲", "乙", "丙"})
					})
				},
				Page: "M-Segmented",
			},
			{
				Title:       "侧栏与页签行",
				Description: "SideBar 与 Tabs",
				View: func() {
					ui.Row().Style(s.Gap(12), s.Align(s.Start)).Children(func() {
						antmobile.SideBar(side, []string{"推荐", "热销", "新品"})
						antmobile.Tabs(tab, []string{"全部", "待付款", "已完成"})
					})
				},
				Page: "M-SideBar",
			},
		},
	}
}

// selectDemo 选择类示例分组。
func selectDemo() sample.WidgetDemo {
	cur := ui.NewSignal(0)
	return sample.WidgetDemo{
		Name:     "M-Select",
		Package:  "ant-mobile",
		Category: sample.CatInput,
		Summary:  "选择：Checkbox / Radio / Switch / CheckList / Selector / Picker",
		Samples: []sample.Sample{
			{
				Title:       "开关与单复选",
				Description: "Switch / Checkbox / Radio",
				View: func() {
					checked := ui.NewSignal(false)
					ui.Column().Style(s.Gap(12)).Children(func() {
						antmobile.Switch(checked)
						antmobile.Checkbox(ui.NewSignal(false), "选项甲")
						antmobile.RadioGroup(cur, []string{"甲", "乙", "丙"})
					})
				},
				Page: "M-Switch",
			},
			{
				Title:       "复选列表与卡片选择",
				Description: "CheckList 多选与 Selector 单选",
				View: func() {
					ui.Column().Style(s.Gap(16)).Children(func() {
						// 默认选中一项，展示行尾主色对勾（antd-mobile 官网 demo 同）。
						antmobile.CheckList(ui.NewSet(0), []string{"选项甲", "选项乙", "选项丙"})
						antmobile.Selector(cur, []string{"卡片甲", "卡片乙"})
					})
				},
				Page: "M-CheckList",
			},
			{
				Title:       "滚轮选择",
				Description: "PickerView 与 CascadePickerView",
				View: func() {
					top := ui.NewSignal(0)
					ui.Column().Style(s.Gap(16)).Children(func() {
						antmobile.PickerView(ui.NewSignal(0), []string{"周一", "周二", "周三"})
						antmobile.CascadePickerView(top, []antmobile.CascaderOptionData{
							{Label: "浙江", Children: []antmobile.CascaderOptionData{{Label: "杭州"}, {Label: "宁波"}}},
							{Label: "江苏", Children: []antmobile.CascaderOptionData{{Label: "南京"}}},
						})
					})
				},
				Page: "M-Picker",
			},
			{
				Title:       "多列与级联弹层",
				Description: "多列 Picker、CascadePicker 与任意深度 CascaderView",
				View: func() {
					multi := ui.NewSignal(0)
					open := ui.NewSignal(false)
					top := ui.NewSignal(0)
					data := []antmobile.CascaderOptionData{
						{Label: "浙江", Children: []antmobile.CascaderOptionData{
							{Label: "杭州", Children: []antmobile.CascaderOptionData{{Label: "西湖"}, {Label: "滨江"}}},
							{Label: "宁波"},
						}},
						{Label: "江苏", Children: []antmobile.CascaderOptionData{{Label: "南京"}}},
					}
					antmobile.Button("打开级联弹层", antmobile.ButtonOnClick(func() { open.Set(true) }))
					antmobile.CascadePicker(open, top, data, antmobile.CascadeTitle("选择地区"))
					ui.Column().Style(s.Gap(12)).Children(func() {
						antmobile.Picker(multi, nil, antmobile.PickerColumns([]antmobile.PickerColumn{
							{Options: []string{"周一", "周二"}},
							{Options: []string{"上午", "下午"}},
						}))
						antmobile.CascaderView(top, data)
					})
				},
				Page: "M-CascadePicker",
			},
			{
				Title:       "复选组与树形选择",
				Description: "CheckboxGroup 与多选 TreeSelect",
				View: func() {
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
				},
				Page: "M-TreeSelect",
			},
			{
				Title:       "日历",
				Description: "Calendar 单日 / CalendarRange 区间与月份切换",
				View: func() {
					day := ui.NewSignal(time.Now())
					start, end := ui.NewSignal(time.Now()), ui.NewSignal(time.Now())
					ui.Column().Style(s.Gap(12)).Children(func() {
						antmobile.Calendar(day, antmobile.CalendarOnChoose(func(time.Time) {}))
						antmobile.CalendarRange(start, end, antmobile.CalendarOnRange(func(time.Time, time.Time) {}))
					})
				},
				Page: "M-Calendar",
			},
		},
	}
}

// miscDemo 其他示例分组（页脚 / 悬浮气泡 / 浮动面板）。
func miscDemo() sample.WidgetDemo {
	anchor := ui.NewSignal(0)
	return sample.WidgetDemo{
		Name:     "M-Misc",
		Package:  "ant-mobile",
		Category: sample.CatOther,
		Summary:  "页脚 / 悬浮气泡 / 浮动面板 / 水印",
		Samples: []sample.Sample{
			{
				Title:       "页脚",
				Description: "链接行",
				View: func() {
					antmobile.Footer(antmobile.FooterLinks([]string{"官网", "隐私政策", "联系我们"}))
				},
				Page: "M-Footer",
			},
			{
				Title:       "浮动面板",
				Description: "锚点档位切换",
				View: func() {
					// 面板宿主需要明确高度（FloatingPanel 绝对定位在宿主底部，
					// 高度档位按宿主百分比换算；无高度则只剩把手）。
					host := ui.Box().Style(
						s.Height(220), s.AlignSelf(s.Stretch),
						s.Background(s.Palette.Background),
					)
					host.Children(func() {
						antmobile.FloatingPanel(anchor, func() { ui.Text("面板内容") },
							antmobile.FloatingPanelAnchors([]float32{0.3, 0.6}))
					})
				},
				Page: "M-FloatingPanel",
			},
			{
				Title:       "水印",
				Description: "平铺旋转文字水印",
				View: func() {
					antmobile.WaterMark(func() {
						// 宿主要有内容高度；水印铺满宿主矩形。
						ui.Box().Style(s.Height(140), s.AlignSelf(s.Stretch)).Children(func() {
							ui.Text("正文内容")
						})
					}, "机密文件", antmobile.WaterMarkRotation(30))
				},
				Page: "M-WaterMark",
			},
			{
				Title:       "悬浮气泡与加载",
				Description: "FloatingBubble 拖拽吸附与 SpinLoading / DotLoading",
				View: func() {
					ui.Column().Style(s.Gap(16), s.Align(s.Start)).Children(func() {
						antmobile.SpinLoading(antmobile.LoadingText("加载中"))
						antmobile.DotLoading(antmobile.LoadingText("上传中"))
						antmobile.FloatingBubble(antmobile.FloatingBubbleOnClick(func() {}))
					})
				},
				Page: "M-Loading",
			},
			{
				Title:       "气泡与索引条",
				Description: "Popover 气泡卡片与 IndexBar 触摸索引",
				View: func() {
					open := ui.NewSignal(false)
					cur := ui.NewSignal(0)
					ui.Row().Style(s.Gap(24), s.Align(s.Start)).Children(func() {
						btn := antmobile.Button("更多", antmobile.ButtonOnClick(func() { open.Set(!open.Peek()) }))
						antmobile.Popover(btn, open, antmobile.PopoverContent(func() {
							ui.Text("气泡内容")
						}))
						antmobile.IndexBar(cur, []string{"A", "B", "C", "D"})
					})
				},
				Page: "M-Popover",
			},
			{
				Title:       "无限滚动与图片查看",
				Description: "InfiniteScroll 触底加载与 ImageViewer 手势翻页",
				View: func() {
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
				},
				Page: "M-InfiniteScroll",
			},
		},
	}
}
