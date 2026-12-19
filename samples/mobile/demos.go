package mobiledemo

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
	sample "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
)

// buttonDemo 按钮与标签示例分组。
func buttonDemo() sample.WidgetDemo {
	return sample.WidgetDemo{
		Name:     "M-Button",
		Package:  "ant-mobile",
		Category: sample.CatGeneral,
		Summary:  "移动端按钮：色板 × 填充 × 尺寸",
		Samples: []sample.Sample{
			{
				Title:       "颜色与填充",
				Description: "default/primary/success/warning/danger 五色与 solid/outline/none 填充",
				View: func() {
					ui.Column().Style(s.Gap(8)).Children(func() {
						antmobile.Button("主要按钮", antmobile.ButtonColor(antmobile.ColorPrimary))
						antmobile.Button("描边按钮", antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonFill(antmobile.FillOutline))
						antmobile.Button("危险", antmobile.ButtonColor(antmobile.ColorDanger))
						antmobile.Button("朴素", antmobile.ButtonFill(antmobile.FillNone))
					})
				},
				Page: "M-Button",
			},
			{
				Title:       "尺寸与形状",
				Description: "mini/small/middle/large 与圆角胶囊",
				View: func() {
					ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						antmobile.Button("Mini", antmobile.ButtonSize(antmobile.SizeMini))
						antmobile.Button("Small", antmobile.ButtonSize(antmobile.SizeSmall))
					})
					ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						antmobile.Button("胶囊", antmobile.ButtonShape(antmobile.ShapeRounded))
						antmobile.Button("直角", antmobile.ButtonShape(antmobile.ShapeRectangular))
					})
				},
				Page: "M-Button",
			},
			{
				Title:       "加载与禁用",
				Description: "loading 拦截点击；disabled 40% 不透明度",
				View: func() {
					ui.Column().Style(s.Gap(8)).Children(func() {
						antmobile.Button("提交中…", antmobile.ButtonLoading(true), antmobile.ButtonLoadingText("提交中"), antmobile.ButtonBlock())
						antmobile.Button("禁用", antmobile.ButtonDisabled(true), antmobile.ButtonBlock())
					})
				},
				Page: "M-Button",
			},
			{
				Title:       "标签与徽标",
				Description: "Tag 五色与 Badge 数字 / 圆点",
				View: func() {
					ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						antmobile.Tag("标签", antmobile.TagColor(antmobile.ColorPrimary))
						antmobile.Tag("成功", antmobile.TagColor(antmobile.ColorSuccess), antmobile.TagRound(true))
						antmobile.Badge("5")
					})
					ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						antmobile.BadgeCountOn(3, func() { antmobile.Icon(antmobile.IconAppOutline) })
					})
				},
				Page: "M-Tag",
			},
		},
	}
}

// feedbackDemo 反馈类示例分组。
func feedbackDemo() sample.WidgetDemo {
	dialogOpen := ui.NewSignal(false)
	actionOpen := ui.NewSignal(false)
	return sample.WidgetDemo{
		Name:     "M-Feedback",
		Package:  "ant-mobile",
		Category: sample.CatFeedback,
		Summary:  "弹层与轻提示：Dialog / ActionSheet / Toast / 进度",
		Samples: []sample.Sample{
			{
				Title:       "对话框",
				Description: "受控 Dialog，确认与取消回调",
				View: func() {
					antmobile.Button("打开对话框", antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonOnClick(func() {
						dialogOpen.Set(true)
					}))
					antmobile.Dialog(dialogOpen, "提示",
						antmobile.DialogContent("这是一个受控对话框"),
						antmobile.DialogOnConfirm(func() {}))
				},
				Page: "M-Dialog",
			},
			{
				Title:       "动作面板",
				Description: "底部弹出的动作列表，含危险项",
				View: func() {
					antmobile.Button("打开动作面板", antmobile.ButtonOnClick(func() {
						actionOpen.Set(true)
					}))
					antmobile.ActionSheet(actionOpen, []antmobile.ActionSheetAction{
						{Text: "拍照"},
						{Text: "从相册选择"},
						{Text: "删除", Danger: true},
					}, antmobile.ActionSheetExtra("请选择操作"), antmobile.ActionSheetCancelText("取消"), antmobile.ActionSheetCloseOnAction(true))
				},
				Page: "M-ActionSheet",
			},
			{
				Title:       "轻提示",
				Description: "命令式 Toast（图标）",
				View: func() {
					antmobile.Button("成功提示", antmobile.ButtonColor(antmobile.ColorSuccess), antmobile.ButtonOnClick(func() {
						antmobile.Toast("已保存", antmobile.ToastIcon(antmobile.ToastSuccess))
					}))
					antmobile.Button("加载提示", antmobile.ButtonOnClick(func() {
						antmobile.Toast("加载中…", antmobile.ToastIcon(antmobile.ToastLoading))
					}))
				},
				Page: "M-Toast",
			},
			{
				Title:       "进度与结果",
				Description: "ProgressBar / ProgressCircle / Result",
				View: func() {
					p := ui.NewSignal[float32](72)
					ui.Column().Style(s.Gap(12)).Children(func() {
						antmobile.ProgressBar(p, antmobile.ProgressBarText(true))
						antmobile.ProgressCircle(p)
						antmobile.Result("提交成功", antmobile.ResultDescription("订单已创建"))
					})
				},
				Page: "M-Progress",
			},
			{
				Title:       "日期选择",
				Description: "DatePicker（年月日滚轮）",
				View: func() {
					day := ui.NewSignal(time.Now())
					antmobile.DatePicker(day, antmobile.DatePickerTitle("选择日期"))
				},
				Page: "M-DatePicker",
			},
			{
				Title:       "弹出层",
				Description: "Popup 底部弹出与 CenterPopup 居中弹出",
				View: func() {
					popupOpen := ui.NewSignal(false)
					centerOpen := ui.NewSignal(false)
					ui.Column().Style(s.Gap(12)).Children(func() {
						antmobile.Button("底部弹出", antmobile.ButtonOnClick(func() { popupOpen.Set(true) }))
						antmobile.Popup(popupOpen, func() {
							ui.Column().Style(s.Padding(16)).Children(func() {
								ui.Text("弹出内容")
							})
						}, antmobile.PopupPositionOf(antmobile.PopupBottom))
						antmobile.Button("居中弹出", antmobile.ButtonOnClick(func() { centerOpen.Set(true) }))
						antmobile.CenterPopup(centerOpen, func() {
							ui.Column().Style(s.Padding(16)).Children(func() {
								ui.Text("居中内容")
							})
						})
					})
				},
				Page: "M-Popup",
			},
		},
	}
}
