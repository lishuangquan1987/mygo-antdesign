package main

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
)

// states.go 状态矩阵页：把 ant-mobile 控件的每个交互状态并排展示——
// 默认 / 按压（说明）/ 禁用 / 加载 / 选中 / 半选 / 错误 / 边界值等，
// 供模拟器 / 真机上逐控件目检实际使用效果。

// stateRow 一个状态行：控件名 + 状态说明 + 控件实例。
type stateRow struct {
	control string // 控件名
	state   string // 状态说明
	build   func() // 控件构建闭包
}

// stateSection 一组状态行（按控件分节）。
type stateSection struct {
	title string
	rows  []stateRow
}

// statesPage 状态矩阵的全部节与行。
func statesPage() []stateSection {
	return []stateSection{
		{title: "Button（按钮）", rows: []stateRow{
			{"Button", "默认", func() { antmobile.Button("默认") }},
			{"Button", "五色 primary/success/warning/danger/default", func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					antmobile.Button("主要", antmobile.ButtonColor(antmobile.ColorPrimary))
					antmobile.Button("成功", antmobile.ButtonColor(antmobile.ColorSuccess))
					antmobile.Button("警告", antmobile.ButtonColor(antmobile.ColorWarning))
				})
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					antmobile.Button("危险", antmobile.ButtonColor(antmobile.ColorDanger))
					antmobile.Button("默认色", antmobile.ButtonColor(antmobile.ColorDefault))
				})
			}},
			{"Button", "三种填充 solid / outline / none", func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					antmobile.Button("实底", antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonFill(antmobile.FillSolid))
					antmobile.Button("描边", antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonFill(antmobile.FillOutline))
					antmobile.Button("朴素", antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonFill(antmobile.FillNone))
				})
			}},
			{"Button", "四档尺寸 mini/small/middle/large", func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					antmobile.Button("Mini", antmobile.ButtonSize(antmobile.SizeMini))
					antmobile.Button("Small", antmobile.ButtonSize(antmobile.SizeSmall))
					antmobile.Button("Middle", antmobile.ButtonSize(antmobile.SizeMiddle))
					antmobile.Button("Large", antmobile.ButtonSize(antmobile.SizeLarge))
				})
			}},
			{"Button", "形状 默认 / 胶囊 / 直角", func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					antmobile.Button("默认", antmobile.ButtonColor(antmobile.ColorPrimary))
					antmobile.Button("胶囊", antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonShape(antmobile.ShapeRounded))
					antmobile.Button("直角", antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonShape(antmobile.ShapeRectangular))
				})
			}},
			{"Button", "禁用（40% 不透明度，点击拦截）", func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					antmobile.Button("禁用实底", antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonDisabled(true))
					antmobile.Button("禁用描边", antmobile.ButtonFill(antmobile.FillOutline), antmobile.ButtonDisabled(true))
					antmobile.Button("禁用朴素", antmobile.ButtonFill(antmobile.FillNone), antmobile.ButtonDisabled(true))
				})
			}},
			{"Button", "加载中（点击拦截 + Loading 文案）", func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					antmobile.Button("加载中", antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonLoading(true))
					antmobile.Button("提交中", antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonLoading(true), antmobile.ButtonLoadingText("提交中"))
				})
			}},
			{"Button", "按压态（按住看 8% 底色）+ 块级", func() {
				antmobile.Button("块级按钮（Block，按住看按压态）", antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonBlock())
			}},
		}},
		{title: "Tag / Badge / Avatar", rows: []stateRow{
			{"Tag", "五色 × 实底 / 描边 / 朴素 / 胶囊", func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					antmobile.Tag("主要", antmobile.TagColor(antmobile.ColorPrimary))
					antmobile.Tag("成功", antmobile.TagColor(antmobile.ColorSuccess))
					antmobile.Tag("警告", antmobile.TagColor(antmobile.ColorWarning))
				})
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					antmobile.Tag("危险", antmobile.TagColor(antmobile.ColorDanger))
					antmobile.Tag("默认", antmobile.TagColor(antmobile.ColorDefault))
					antmobile.Tag("描边", antmobile.TagColor(antmobile.ColorPrimary), antmobile.TagFill(antmobile.FillOutline))
					antmobile.Tag("朴素", antmobile.TagColor(antmobile.ColorPrimary), antmobile.TagFill(antmobile.FillNone))
					antmobile.Tag("胶囊", antmobile.TagColor(antmobile.ColorSuccess), antmobile.TagRound(true))
				})
			}},
			{"Badge", "数字 / 圆点 / 无内容红点 / 自定义文本", func() {
				ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
					antmobile.BadgeCountOn(5, func() { antmobile.Icon(antmobile.IconUserOutline) })
					antmobile.BadgeOn("", func() { antmobile.Icon(antmobile.IconUserOutline) })
					antmobile.BadgeOn("NEW", func() { antmobile.Icon(antmobile.IconUserOutline) })
					antmobile.Badge("")   // 独立无内容圆点
					antmobile.Badge("99") // 独立数字 / 文本
				})
			}},
			{"Avatar", "文字头像 / 图标头像 / 尺寸", func() {
				ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
					antmobile.AvatarText("李")
					antmobile.AvatarText("王", antmobile.AvatarSizeDIP(40))
					antmobile.AvatarIcon(antmobile.Icon(antmobile.IconUserOutline, antmobile.IconSizeDIP(20)))
				})
			}},
		}},
		{title: "开关 / 复选 / 单选", rows: []stateRow{
			{"Switch", "开 / 关 / 禁用开 / 禁用关 / 加载", func() {
				ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
					antmobile.Switch(ui.NewSignal(true))
					antmobile.Switch(ui.NewSignal(false))
					antmobile.Switch(ui.NewSignal(true), antmobile.SwitchDisabled(true))
					antmobile.Switch(ui.NewSignal(false), antmobile.SwitchDisabled(true))
					antmobile.Switch(ui.NewSignal(false), antmobile.SwitchLoading(true))
				})
			}},
			{"Switch", "轨道文字（开 / 关文案）", func() {
				ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
					antmobile.Switch(ui.NewSignal(true), antmobile.SwitchCheckedText("开"), antmobile.SwitchUncheckedText("关"))
				})
			}},
			{"Checkbox", "未选 / 选中 / 半选 / 禁用选中 / 禁用未选", func() {
				ui.Column().Style(s.Gap(8)).Children(func() {
					antmobile.Checkbox(ui.NewSignal(false), "未选中")
					antmobile.Checkbox(ui.NewSignal(true), "选中")
					antmobile.Checkbox(ui.NewSignal(true), "半选", antmobile.CheckboxIndeterminate(true))
					antmobile.Checkbox(ui.NewSignal(true), "禁用选中", antmobile.CheckboxDisabled(true))
					antmobile.Checkbox(ui.NewSignal(false), "禁用未选", antmobile.CheckboxDisabled(true))
				})
			}},
			{"CheckboxGroup", "多选组（含禁用项）", func() {
				sel := ui.NewSet(0, 2)
				antmobile.CheckboxGroup(sel, []string{"选项甲", "选项乙", "选项丙", "选项丁"},
					antmobile.CheckboxGroupDisabled([]bool{false, false, false, true}))
			}},
			{"Radio", "单选组（横排 / 竖排 / 整组禁用）", func() {
				ui.Column().Style(s.Gap(8)).Children(func() {
					antmobile.RadioGroupHorizontal(ui.NewSignal(0), []string{"横排甲", "横排乙"})
					antmobile.RadioGroup(ui.NewSignal(1), []string{"甲", "乙", "丙"})
					antmobile.RadioGroup(ui.NewSignal(0), []string{"禁用甲", "禁用乙"}, antmobile.RadioDisabled(true))
				})
			}},
		}},
		{title: "输入与表单", rows: []stateRow{
			{"Input", "占位 / 有值 / 禁用 / 只读 / 密码", func() {
				ui.Column().Style(s.Gap(8)).Children(func() {
					antmobile.Input(ui.NewSignal(""), antmobile.InputPlaceholder("请输入"))
					antmobile.Input(ui.NewSignal("已有内容"), antmobile.InputAllowClear(true))
					antmobile.Input(ui.NewSignal("禁用"), antmobile.InputDisabled(true))
					antmobile.Input(ui.NewSignal("只读"), antmobile.InputReadOnly(true))
					antmobile.Input(ui.NewSignal("123456"), antmobile.InputPassword(true))
				})
			}},
			{"TextArea", "多行 / 计数 / 禁用", func() {
				ui.Column().Style(s.Gap(8)).Children(func() {
					antmobile.TextArea(ui.NewSignal(""), antmobile.TextAreaPlaceholder("多行描述"), antmobile.TextAreaRows(2), antmobile.TextAreaShowCount(true))
					antmobile.TextArea(ui.NewSignal("禁用文本域"), antmobile.TextAreaDisabled(true), antmobile.TextAreaRows(2))
				})
			}},
			{"SearchBar", "默认 / 有内容（清除按钮）", func() {
				ui.Column().Style(s.Gap(8)).Children(func() {
					antmobile.SearchBar(ui.NewSignal(""), antmobile.SearchBarPlaceholder("搜索商品"), antmobile.SearchBarShowCancel(true))
					antmobile.SearchBar(ui.NewSignal("关键词"), antmobile.SearchBarPlaceholder("搜索商品"))
				})
			}},
			{"PasscodeInput", "空 / 已输入部分 / 密码点 / 错误态", func() {
				ui.Column().Style(s.Gap(8)).Children(func() {
					antmobile.PasscodeInput(ui.NewSignal(""))
					antmobile.PasscodeInput(ui.NewSignal("123"))
					antmobile.PasscodeInput(ui.NewSignal("1234"), antmobile.PasscodePassword(true), antmobile.PasscodeError(true))
				})
			}},
			{"Form", "必填星号 / 错误提示 / 帮助文案", func() {
				antmobile.Form([]antmobile.FormItemConfig{
					{Label: "姓名", Required: true, Help: "请输入真实姓名", Child: func() { antmobile.Input(ui.NewSignal(""), antmobile.InputPlaceholder("请输入姓名")) }},
					{Label: "手机号", Invalid: true, InvalidText: "手机号格式不正确", Child: func() { antmobile.Input(ui.NewSignal("138"), antmobile.InputPlaceholder("请输入手机号")) }},
				})
			}},
			{"Stepper", "默认 / 到下界 / 禁用", func() {
				ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
					antmobile.Stepper(ui.NewSignal(5.0), antmobile.StepperRange(0, 10))
					antmobile.Stepper(ui.NewSignal(0.0), antmobile.StepperRange(0, 10))
					antmobile.Stepper(ui.NewSignal(3.0), antmobile.StepperDisabled(true))
				})
			}},
		}},
		{title: "滑动 / 评分 / 选择", rows: []stateRow{
			{"Slider", "默认 / 拖到末端 / 禁用", func() {
				ui.Column().Style(s.Gap(8), s.AlignSelf(s.Stretch)).Children(func() {
					antmobile.Slider(ui.NewSignal(40.0), antmobile.SliderRange(0, 100))
					antmobile.Slider(ui.NewSignal(100.0), antmobile.SliderRange(0, 100))
					antmobile.Slider(ui.NewSignal(60.0), antmobile.SliderDisabled(true))
				})
			}},
			{"Rate", "0 星 / 3 星 / 禁用", func() {
				ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
					antmobile.Rate(ui.NewSignal(0))
					antmobile.Rate(ui.NewSignal(3))
					antmobile.Rate(ui.NewSignal(2), antmobile.RateDisabled(true))
				})
			}},
			{"Selector", "单选（可取消）/ 多选 / 网格 / 禁用项", func() {
				ui.Column().Style(s.Gap(8), s.AlignSelf(s.Stretch)).Children(func() {
					antmobile.Selector(ui.NewSignal(0), []string{"卡片甲", "卡片乙", "卡片丙"})
					antmobile.SelectorMulti(ui.NewSet(0, 1), []string{"多选甲", "多选乙"}, antmobile.SelectorColumns(2))
					antmobile.Selector(ui.NewSignal(0), []string{"可选", "禁选"},
						antmobile.SelectorDisabled([]bool{false, true}))
				})
			}},
			{"CheckList", "多选（行尾对勾）/ 默认单选 / 禁用项", func() {
				ui.Column().Style(s.Gap(8), s.AlignSelf(s.Stretch)).Children(func() {
					antmobile.CheckList(ui.NewSet(0), []string{"选项甲", "选项乙", "选项丙"}, antmobile.CheckListMultiple(true))
					antmobile.CheckList(ui.NewSet(1), []string{"单选甲", "单选乙"})
					antmobile.CheckList(ui.NewSet(0), []string{"可选", "禁选"}, antmobile.CheckListDisabled([]bool{false, true}))
				})
			}},
			{"Segmented", "选中 / 禁用整组", func() {
				ui.Column().Style(s.Gap(8), s.AlignSelf(s.Stretch)).Children(func() {
					antmobile.Segmented(ui.NewSignal(0), []string{"日", "周", "月"}, antmobile.SegmentedBlock(true))
					antmobile.Segmented(ui.NewSignal(1), []string{"禁用甲", "禁用乙"}, antmobile.SegmentedDisabled(true))
				})
			}},
		}},
		{title: "进度 / 反馈静态", rows: []stateRow{
			{"ProgressBar", "0% / 72% / 100% / 危险色", func() {
				ui.Column().Style(s.Gap(8), s.AlignSelf(s.Stretch)).Children(func() {
					antmobile.ProgressBar(ui.NewSignal[float32](0))
					antmobile.ProgressBar(ui.NewSignal[float32](72), antmobile.ProgressBarText(true))
					antmobile.ProgressBar(ui.NewSignal[float32](100))
					antmobile.ProgressBar(ui.NewSignal[float32](30), antmobile.ProgressBarColor(s.Palette.Danger))
				})
			}},
			{"ProgressCircle", "0% / 72% / 100%", func() {
				ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
					antmobile.ProgressCircle(ui.NewSignal[float32](0))
					antmobile.ProgressCircle(ui.NewSignal[float32](72))
					antmobile.ProgressCircle(ui.NewSignal[float32](100))
				})
			}},
			{"Loading", "SpinLoading / DotLoading / 带文字", func() {
				ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
					antmobile.SpinLoading()
					antmobile.DotLoading()
					antmobile.SpinLoading(antmobile.LoadingText("加载中"))
				})
			}},
			{"Result / Empty / ErrorBlock", "结果页 / 空态 / 错误块", func() {
				ui.Column().Style(s.Gap(8), s.AlignSelf(s.Stretch)).Children(func() {
					antmobile.Result("提交成功", antmobile.ResultDescription("订单已创建"))
					antmobile.Result("提示信息", antmobile.ResultStatus(antmobile.ErrorBlockEmpty))
					antmobile.Empty(antmobile.EmptyDescription("没有订单"))
					antmobile.ErrorBlock(antmobile.ErrorBlockDefault,
						antmobile.ErrorBlockTitle("加载失败"),
						antmobile.ErrorBlockDescription("请检查网络后重试"),
						antmobile.ErrorBlockButton("重试"))
				})
			}},
			{"Skeleton", "标题 + 三行 / 无动画", func() {
				ui.Column().Style(s.Gap(8), s.AlignSelf(s.Stretch)).Children(func() {
					antmobile.Skeleton(antmobile.SkeletonAvatar(true), antmobile.SkeletonRows(3))
					antmobile.Skeleton(antmobile.SkeletonRows(2), antmobile.SkeletonAnimated(false))
				})
			}},
			{"Steps", "第一步 / 中间步 / 全部完成", func() {
				ui.Column().Style(s.Gap(8), s.AlignSelf(s.Stretch)).Children(func() {
					antmobile.Steps(ui.NewSignal(0), []antmobile.Step{{Title: "填写"}, {Title: "确认"}, {Title: "完成"}})
					antmobile.Steps(ui.NewSignal(1), []antmobile.Step{{Title: "填写"}, {Title: "确认"}, {Title: "完成"}})
					antmobile.Steps(ui.NewSignal(2), []antmobile.Step{{Title: "填写"}, {Title: "确认"}, {Title: "完成"}})
				})
			}},
		}},
		{title: "导航 / 列表 / 展示", rows: []stateRow{
			{"NavBar", "返回箭头 + 标题 + 右侧内容", func() {
				antmobile.NavBar("订单详情", antmobile.NavBarBack(true), antmobile.NavBarBackText("返回"),
					antmobile.NavBarRight(func() { antmobile.Icon(antmobile.IconSearchOutline) }))
			}},
			{"TabBar", "选中第 1 项（含徽标）", func() {
				antmobile.TabBar(ui.NewSignal(0), []antmobile.TabBarItem{
					{Title: "首页", Icon: func() { antmobile.Icon(antmobile.IconAppOutline, antmobile.IconSizeDIP(22)) }},
					{Title: "消息", Icon: func() { antmobile.Icon(antmobile.IconMessageOutline, antmobile.IconSizeDIP(22)) }, Badge: "3"},
					{Title: "我的", Icon: func() { antmobile.Icon(antmobile.IconUserOutline, antmobile.IconSizeDIP(22)) }},
				})
			}},
			{"Tabs / CapsuleTabs", "选中态 + 指示条 + 禁用项", func() {
				ui.Column().Style(s.Gap(8), s.AlignSelf(s.Stretch)).Children(func() {
					antmobile.Tabs(ui.NewSignal(1), []string{"全部", "待付款", "已完成"},
						antmobile.TabsDisabled([]bool{false, false, true}))
					antmobile.CapsuleTabs(ui.NewSignal(0), []string{"甲", "乙", "丙"},
						antmobile.CapsuleTabsDisabled([]bool{false, true, false}))
				})
			}},
			{"SideBar", "选中项（白底主色 + 指示条）/ 禁用项", func() {
				ui.Row().Style(s.Gap(16), s.Align(s.Start)).Children(func() {
					antmobile.SideBar(ui.NewSignal(0), []string{"推荐", "热销", "新品"},
						antmobile.SideBarDisabled([]bool{false, false, true}))
					antmobile.SideBar(ui.NewSignal(1), []string{"美食", "数码"})
				})
			}},
			{"List", "箭头行 / extra / 可点击行 / 卡片形态", func() {
				ui.Column().Style(s.Gap(8), s.AlignSelf(s.Stretch)).Children(func() {
					antmobile.List([]antmobile.ListItem{
						{Title: "订单详情", Extra: "查看", Arrow: true},
						{Title: "收货地址", Extra: "修改", Arrow: true},
						{Title: "客服中心"},
					}, antmobile.ListHeader("我的"))
					antmobile.List([]antmobile.ListItem{
						{Title: "卡片列表一", Description: "带描述的行", Extra: "更多", Arrow: true},
					}, antmobile.ListCard(true))
				})
			}},
			{"Collapse", "展开 / 收起 / 手风琴切换", func() {
				antmobile.Collapse(ui.NewSignal(0), []antmobile.CollapseItem{
					{Title: "第一项（展开）", Content: func() { ui.Text("内容一") }},
					{Title: "第二项（收起）", Content: func() { ui.Text("内容二") }},
				})
			}},
			{"SwipeAction", "左滑露出操作按钮（置顶 / 删除）", func() {
				antmobile.SwipeAction(func() {
					antmobile.List([]antmobile.ListItem{{Title: "可左滑的列表行", Extra: "拖动", Arrow: true}})
				}, antmobile.SwipeActionRight(
					antmobile.SwipeActionAction{Text: "置顶"},
					antmobile.SwipeActionAction{Text: "删除", Background: s.Palette.Danger},
				))
			}},
			{"Card", "标题 / 副标题 / extra / 页脚", func() {
				antmobile.Card(func() {
					ui.Text("卡片正文内容")
				},
					antmobile.CardTitle("订单卡片"),
					antmobile.CardSubtitle("副标题"),
					antmobile.CardExtra("查看"),
					antmobile.CardFooter("更新时间 12:00"),
					antmobile.CardOnClick(func() {}),
				)
			}},
			{"NoticeBar / Steps / Divider", "公告栏 / 分割线（带文字）", func() {
				ui.Column().Style(s.Gap(8), s.AlignSelf(s.Stretch)).Children(func() {
					antmobile.NoticeBar("活动倒计时 3 天，先到先得", antmobile.NoticeBarClosable(true))
					antmobile.Divider("分割文字", antmobile.DividerTextPosition("center"))
				})
			}},
		}},
		{title: "弹层与命令式反馈", rows: []stateRow{
			{"Dialog / Modal / ActionSheet / Popover / Popup", "点按各按钮查看弹层实际效果", func() {
				dialogOpen := ui.NewSignal(false)
				modalOpen := ui.NewSignal(false)
				actionOpen := ui.NewSignal(false)
				popupOpen := ui.NewSignal(false)
				popOpen := ui.NewSignal(false)
				ui.Column().Style(s.Gap(8)).Children(func() {
					antmobile.Button("打开对话框", antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonBlock(), antmobile.ButtonOnClick(func() {
						dialogOpen.Set(true)
					}))
					antmobile.Dialog(dialogOpen, "提示",
						antmobile.DialogContent("这是一个受控对话框"),
						antmobile.DialogOnConfirm(func() {}))
					antmobile.Button("打开模态框", antmobile.ButtonBlock(), antmobile.ButtonOnClick(func() {
						modalOpen.Set(true)
					}))
					antmobile.Modal(modalOpen, "选择操作", antmobile.ModalContent("正文说明"),
						antmobile.ModalCancelText("取消"),
						antmobile.ModalCloseOnMaskClick(true),
						antmobile.ModalOnCancel(func() {}),
						antmobile.ModalOnConfirm(func() {}))
					antmobile.Button("打开动作面板", antmobile.ButtonBlock(), antmobile.ButtonOnClick(func() {
						actionOpen.Set(true)
					}))
					antmobile.ActionSheet(actionOpen, []antmobile.ActionSheetAction{
						{Text: "拍照"},
						{Text: "从相册选择"},
						{Text: "删除", Danger: true},
					}, antmobile.ActionSheetExtra("请选择操作"), antmobile.ActionSheetCancelText("取消"), antmobile.ActionSheetCloseOnAction(true), antmobile.ActionSheetSafeArea(true))
					antmobile.Button("底部弹出 Popup", antmobile.ButtonBlock(), antmobile.ButtonOnClick(func() {
						popupOpen.Set(true)
					}))
					antmobile.Popup(popupOpen, func() {
						ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
							ui.Text("弹出内容")
							antmobile.Button("关闭", antmobile.ButtonBlock(), antmobile.ButtonOnClick(func() { popupOpen.Set(false) }))
						})
					}, antmobile.PopupPositionOf(antmobile.PopupBottom), antmobile.PopupShowCloseIcon(true), antmobile.PopupCloseOnMaskClick(true))
					row := ui.Row().Style(s.Gap(24), s.Align(s.Center))
					row.Children(func() {
						btn := antmobile.Button("气泡", antmobile.ButtonOnClick(func() { popOpen.Set(!popOpen.Peek()) }))
						antmobile.Popover(btn, popOpen, antmobile.PopoverContent(func() {
							ui.Text("气泡内容")
						}))
					})
				})
			}},
			{"Toast / Mask / ImageViewer / TreeSelect", "命令式与全屏交互（遮罩点按关闭）", func() {
				maskOpen := ui.NewSignal(false)
				viewerOpen := ui.NewSignal(false)
				treeOpen := ui.NewSignal(false)
				ui.Column().Style(s.Gap(8)).Children(func() {
					antmobile.Button("成功 Toast", antmobile.ButtonColor(antmobile.ColorSuccess), antmobile.ButtonBlock(), antmobile.ButtonOnClick(func() {
						antmobile.Toast("已保存", antmobile.ToastIcon(antmobile.ToastSuccess))
					}))
					antmobile.Button("加载 Toast", antmobile.ButtonBlock(), antmobile.ButtonOnClick(func() {
						antmobile.Toast("加载中…", antmobile.ToastIcon(antmobile.ToastLoading))
					}))
					antmobile.Button("打开遮罩", antmobile.ButtonBlock(), antmobile.ButtonOnClick(func() { maskOpen.Set(true) }))
					ui.Show(maskOpen.Get, func() {
						antmobile.Mask(antmobile.MaskOnClick(func() { maskOpen.Set(false) }))
					})
					antmobile.Button("打开图片查看器", antmobile.ButtonBlock(), antmobile.ButtonOnClick(func() { viewerOpen.Set(true) }))
					antmobile.ImageViewer(viewerOpen, ui.NewSignal(0), 2, func(i int) {
						antmobile.Image("https://dummyimage.com/390x300/1677ff/ffffff",
							antmobile.ImageWidthDIP(390), antmobile.ImageHeightDIP(300))
					})
					antmobile.Button("打开树形选择", antmobile.ButtonBlock(), antmobile.ButtonOnClick(func() { treeOpen.Set(true) }))
					antmobile.TreeSelect(treeOpen, []antmobile.CascaderOptionData{
						{Label: "华东", Children: []antmobile.CascaderOptionData{{Label: "上海"}, {Label: "杭州"}}},
						{Label: "华北", Children: []antmobile.CascaderOptionData{{Label: "北京"}}},
					})
				})
			}},
		}},
		{title: "选择器 / 日历 / 实验性", rows: []stateRow{
			{"PickerView", "滚轮多列", func() {
				antmobile.PickerView(ui.NewSignal(0), []string{"周一", "周二", "周三"})
			}},
			{"CascadePickerView", "级联滚轮联动", func() {
				antmobile.CascadePickerView(ui.NewSignal(0), []antmobile.CascaderOptionData{
					{Label: "浙江", Children: []antmobile.CascaderOptionData{{Label: "杭州"}, {Label: "宁波"}}},
					{Label: "江苏", Children: []antmobile.CascaderOptionData{{Label: "南京"}}},
				})
			}},
			{"DatePickerView", "内嵌年月日滚轮", func() {
				antmobile.DatePickerView(ui.NewSignal(nowDate()))
			}},
			{"Calendar", "单日选择（选中主色圆）", func() {
				antmobile.Calendar(ui.NewSignal(nowDate()), antmobile.CalendarAllowClear(true))
			}},
			{"NumberKeyboard", "默认 4×3 / 带确认列（NumberKeyboardConfirmText）", func() {
				ui.Column().Style(s.Gap(12), s.AlignSelf(s.Stretch)).Children(func() {
					antmobile.NumberKeyboard(antmobile.NumberKeyboardExtra("X"), antmobile.NumberKeyboardOnKey(func(string) {}))
					antmobile.NumberKeyboard(
						antmobile.NumberKeyboardConfirmText("确定"),
						antmobile.NumberKeyboardExtra("."),
						antmobile.NumberKeyboardOnKey(func(string) {}),
					)
				})
			}},
			{"Swiper / PageIndicator", "横滑翻页 + 页码指示", func() {
				page := ui.NewSignal(0)
				ui.Column().Style(s.Gap(8), s.AlignSelf(s.Stretch)).Children(func() {
					antmobile.Swiper(page, 3, func(i int) {
						ui.Box().Style(s.Height(90), s.AlignSelf(s.Stretch), s.Background(s.Palette.Accent.Alpha(float32(12+15*i)/100))).Children(func() {
							ui.Text("第 " + string(rune('A'+i)) + " 页").Style(s.TextColor(s.Palette.Text))
						})
					}, antmobile.SwiperIndicator(true), antmobile.SwiperHeightDIP(90))
				})
			}},
			{"ImageUploader", "上传格（点 + 触发）", func() {
				antmobile.ImageUploader(ui.NewSignalFunc([]antmobile.ImageUploadItem{}, nil), antmobile.ImageUploaderMaxCount(4))
			}},
		}},
	}
}

// renderStatesPage 状态矩阵页：逐节逐行渲染并标注控件与状态。
func renderStatesPage() {
	page := ui.Column().Style(s.Padding(16), s.Gap(16), s.AlignSelf(s.Stretch), s.Width(s.Fill))
	page.Children(func() {
		ui.Text("每个控件的每个状态，并排对照实际效果").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		for _, sec := range statesPage() {
			section := ui.Column().Style(
				s.Background(s.Palette.Background),
				s.Radius(12),
				s.Padding(12),
				s.Gap(10),
				s.AlignSelf(s.Stretch),
				s.Width(s.Fill),
			)
			section.Children(func() {
				ui.Text(sec.title).Style(s.FontWeight(700), s.FontSize(16), s.TextColor(s.Palette.Text)).Role(ui.RoleHeading)
				for _, row := range sec.rows {
					item := ui.Column().Style(s.Gap(6), s.AlignSelf(s.Stretch), s.Width(s.Fill))
					item.Children(func() {
						ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
							ui.Text(row.control).Style(s.FontWeight(600), s.FontSize(14), s.TextColor(s.Palette.Text))
							ui.Text(row.state).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
						})
						body := ui.Box().Style(s.AlignSelf(s.Stretch), s.Width(s.Fill))
						body.Children(row.build)
					})
				}
			})
		}
	})
}

// nowDate 状态示例用的当前日期（包级只算一次，避免重复调用）。
var stateNow = time.Now()

func nowDate() time.Time { return stateNow }
