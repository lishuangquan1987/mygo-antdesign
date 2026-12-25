package mobiledemo

import (
	_ "embed"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
	sample "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
)

// 本文件是 Gallery 实时渲染的代码，也是用户复制粘贴的源码——展示片段由
// // sample: 标记与 go:embed 提取，二者同源（docs/design/07 第 6 节）。
// 示例清单对齐 antd-mobile v5.43 官网「代码演示」的组织方式。

//go:embed demos.go
var demosSrc string

//go:embed demos_more.go
var demosMoreSrc string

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
				Code:        sample.Extract(demosSrc, "btnColorFill"),
				View:        BtnColorFill,
				Page:        "M-Button",
			},
			{
				Title:       "尺寸与形状",
				Description: "mini/small/middle/large 与圆角胶囊",
				Code:        sample.Extract(demosSrc, "btnSizeShape"),
				View:        BtnSizeShape,
				Page:        "M-Button",
			},
			{
				Title:       "加载与禁用",
				Description: "loading 拦截点击；disabled 40% 不透明度",
				Code:        sample.Extract(demosSrc, "btnLoadDisable"),
				View:        BtnLoadDisable,
				Page:        "M-Button",
			},
			{
				Title:       "点击反馈",
				Description: "OnClick 回调 + ui.Show 提交状态提示",
				Code:        sample.Extract(demosSrc, "btnClick"),
				View:        BtnClick,
				Page:        "M-Button",
			},
			{
				Title:       "标签 Tag",
				Description: "五色语义标签、实底/描边/朴素、圆角胶囊",
				Code:        sample.Extract(demosSrc, "tagColors"),
				View:        TagColors,
				Page:        "M-Tag",
				Category:    sample.CatDisplay,
			},
			{
				Title:       "徽标 Badge",
				Description: "数字徽标、图标骑角与无内容红点",
				Code:        sample.Extract(demosSrc, "badgeCount"),
				View:        BadgeCount,
				Page:        "M-Badge",
				Category:    sample.CatGuide,
			},
		},
	}
}

// sample:btnColorFill
// BtnColorFill 五色与三种填充组合。
func BtnColorFill() {
	ui.Column().Style(s.Gap(8), s.Align(s.Start)).Children(func() {
		ui.Row().Style(s.Gap(8), s.Wrap(true), s.Align(s.Center)).Children(func() {
			antmobile.Button("主要", antmobile.ButtonColor(antmobile.ColorPrimary))
			antmobile.Button("成功", antmobile.ButtonColor(antmobile.ColorSuccess))
			antmobile.Button("警告", antmobile.ButtonColor(antmobile.ColorWarning))
			antmobile.Button("危险", antmobile.ButtonColor(antmobile.ColorDanger))
			antmobile.Button("默认", antmobile.ButtonColor(antmobile.ColorDefault))
		})
		ui.Row().Style(s.Gap(8), s.Wrap(true), s.Align(s.Center)).Children(func() {
			antmobile.Button("描边", antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonFill(antmobile.FillOutline))
			antmobile.Button("朴素", antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonFill(antmobile.FillNone))
			antmobile.Button("成功描边", antmobile.ButtonColor(antmobile.ColorSuccess), antmobile.ButtonFill(antmobile.FillOutline))
			antmobile.Button("危险朴素", antmobile.ButtonColor(antmobile.ColorDanger), antmobile.ButtonFill(antmobile.FillNone))
		})
		ui.Row().Style(s.Gap(8), s.Wrap(true), s.Align(s.Center)).Children(func() {
			antmobile.Button("警告描边", antmobile.ButtonColor(antmobile.ColorWarning), antmobile.ButtonFill(antmobile.FillOutline))
			antmobile.Button("默认描边", antmobile.ButtonColor(antmobile.ColorDefault), antmobile.ButtonFill(antmobile.FillOutline))
			antmobile.Button("默认朴素", antmobile.ButtonColor(antmobile.ColorDefault), antmobile.ButtonFill(antmobile.FillNone))
		})
	})
}

// /sample

// sample:btnSizeShape
// BtnSizeShape 四档尺寸与形状。
func BtnSizeShape() {
	ui.Column().Style(s.Gap(8), s.Align(s.Start)).Children(func() {
		ui.Row().Style(s.Gap(8), s.Wrap(true), s.Align(s.Center)).Children(func() {
			antmobile.Button("Mini", antmobile.ButtonSize(antmobile.SizeMini))
			antmobile.Button("Small", antmobile.ButtonSize(antmobile.SizeSmall))
			antmobile.Button("Middle", antmobile.ButtonSize(antmobile.SizeMiddle))
			antmobile.Button("Large", antmobile.ButtonSize(antmobile.SizeLarge))
		})
		ui.Row().Style(s.Gap(8), s.Wrap(true), s.Align(s.Center)).Children(func() {
			antmobile.Button("默认", antmobile.ButtonColor(antmobile.ColorPrimary))
			antmobile.Button("胶囊", antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonShape(antmobile.ShapeRounded))
			antmobile.Button("直角", antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonShape(antmobile.ShapeRectangular))
		})
	})
}

// /sample

// sample:btnLoadDisable
// BtnLoadDisable 加载与禁用态。
func BtnLoadDisable() {
	ui.Column().Style(s.Gap(8)).Children(func() {
		antmobile.Button("提交中…", antmobile.ButtonLoading(true), antmobile.ButtonLoadingText("提交中"), antmobile.ButtonBlock())
		antmobile.Button("禁用", antmobile.ButtonDisabled(true), antmobile.ButtonBlock())
	})
}

// /sample

// sample:btnClick
// BtnClick 点击回调与状态提示。
func BtnClick() {
	saved := ui.NewSignal(false)
	row := ui.Row().Style(s.Gap(8), s.Align(s.Center))
	row.Children(func() {
		antmobile.Button("保存", antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonOnClick(func() {
			saved.Set(true)
		}))
		ui.Show(saved, func() {
			ui.Text("已保存").Style(s.TextColor(s.Palette.Success))
		})
	})
}

// /sample

// sample:tagColors
// TagColors 标签五色与形态。
func TagColors() {
	ui.Row().Style(s.Gap(8), s.Wrap(true), s.Align(s.Center)).Children(func() {
		antmobile.Tag("主要", antmobile.TagColor(antmobile.ColorPrimary))
		antmobile.Tag("成功", antmobile.TagColor(antmobile.ColorSuccess))
		antmobile.Tag("警告", antmobile.TagColor(antmobile.ColorWarning))
		antmobile.Tag("危险", antmobile.TagColor(antmobile.ColorDanger))
		antmobile.Tag("默认", antmobile.TagColor(antmobile.ColorDefault))
	})
	ui.Row().Style(s.Gap(8), s.Wrap(true), s.Align(s.Center)).Children(func() {
		antmobile.Tag("描边", antmobile.TagColor(antmobile.ColorWarning), antmobile.TagFill(antmobile.FillOutline))
		antmobile.Tag("朴素", antmobile.TagColor(antmobile.ColorDanger), antmobile.TagFill(antmobile.FillNone))
		antmobile.Tag("胶囊", antmobile.TagColor(antmobile.ColorSuccess), antmobile.TagRound(true))
	})
}

// /sample

// sample:badgeCount
// BadgeCount 徽标数字与骑角。
func BadgeCount() {
	ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
		antmobile.Badge("5")
		antmobile.BadgeCountOn(3, func() { antmobile.Icon(antmobile.IconAppOutline) })
		antmobile.BadgeCountOn(0, func() { antmobile.Icon(antmobile.IconUserOutline) })
	})
}

// /sample

// feedbackDemo 反馈类示例分组。
func feedbackDemo() sample.WidgetDemo {
	return sample.WidgetDemo{
		Name:     "M-Feedback",
		Package:  "ant-mobile",
		Category: sample.CatFeedback,
		Summary:  "弹层与轻提示：Dialog / ActionSheet / Toast / 进度",
		Samples: []sample.Sample{
			{
				Title:       "对话框",
				Description: "受控 Dialog，确认与取消回调",
				Code:        sample.Extract(demosSrc, "dialogDemo"),
				View:        DialogDemo,
				Page:        "M-Dialog",
			},
			{
				Title:       "动作面板",
				Description: "底部弹出的动作列表，含危险项",
				Code:        sample.Extract(demosSrc, "actionSheetDemo"),
				View:        ActionSheetDemo,
				Page:        "M-ActionSheet",
			},
			{
				Title:       "轻提示",
				Description: "命令式 Toast（图标）",
				Code:        sample.Extract(demosSrc, "toastDemo"),
				View:        ToastDemo,
				Page:        "M-Toast",
			},
			{
				Title:       "进度条与环形进度",
				Description: "ProgressBar 百分比文案与 ProgressCircle 环宽",
				Code:        sample.Extract(demosSrc, "progressDemo"),
				View:        ProgressDemo,
				Page:        "M-Progress",
			},
			{
				Title:       "弹出层",
				Description: "Popup 底部弹出（含向下轻扫关闭）与 CenterPopup 居中弹出",
				Code:        sample.Extract(demosSrc, "popupDemo"),
				View:        PopupDemo,
				Page:        "M-Popup",
			},
		},
	}
}

// sample:dialogDemo
// DialogDemo 受控对话框：确认与取消回调。
func DialogDemo() {
	open := ui.NewSignal(false)
	result := ui.NewSignal("尚未操作")
	ui.Column().Style(s.Gap(12)).Children(func() {
		antmobile.Button("打开对话框", antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonOnClick(func() {
			open.Set(true)
		}))
		antmobile.Dialog(open, "提示",
			antmobile.DialogContent("确认提交当前内容吗？"),
			antmobile.DialogOnConfirm(func() { result.Set("已确认") }),
			antmobile.DialogOnCancel(func() { result.Set("已取消") }))
		ui.Text(func() string { return "结果：" + result.Get() }).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:actionSheetDemo
// ActionSheetDemo 受控动作面板：动作列表与危险项。
func ActionSheetDemo() {
	open := ui.NewSignal(false)
	result := ui.NewSignal("尚未选择")
	ui.Column().Style(s.Gap(12)).Children(func() {
		antmobile.Button("打开动作面板", antmobile.ButtonOnClick(func() {
			open.Set(true)
		}))
		antmobile.ActionSheet(open, []antmobile.ActionSheetAction{
			{Text: "拍照", Key: func() { result.Set("拍照") }},
			{Text: "从相册选择", Key: func() { result.Set("从相册选择") }},
			{Text: "删除", Danger: true, Key: func() { result.Set("删除") }},
		}, antmobile.ActionSheetExtra("请选择操作"), antmobile.ActionSheetCancelText("取消"), antmobile.ActionSheetCloseOnAction(true))
		ui.Text(func() string { return "结果：" + result.Get() }).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:toastDemo
// ToastDemo 命令式 Toast。
func ToastDemo() {
	ui.Row().Style(s.Gap(8)).Children(func() {
		antmobile.Button("成功提示", antmobile.ButtonColor(antmobile.ColorSuccess), antmobile.ButtonOnClick(func() {
			antmobile.Toast("已保存", antmobile.ToastIcon(antmobile.ToastSuccess))
		}))
		antmobile.Button("加载提示", antmobile.ButtonOnClick(func() {
			antmobile.Toast("加载中…", antmobile.ToastIcon(antmobile.ToastLoading))
		}))
	})
}

// /sample

// sample:progressDemo
// ProgressDemo 进度条与环形进度。
func ProgressDemo() {
	p := ui.NewSignal[float32](72)
	ui.Column().Style(s.Gap(12)).Children(func() {
		antmobile.ProgressBar(p, antmobile.ProgressBarText(true))
		antmobile.ProgressCircle(p)
	})
}

// /sample

// sample:datePickerDemo
// DatePickerDemo 受控日期滚轮。
func DatePickerDemo() {
	day := ui.NewSignal(time.Date(2026, 12, 20, 0, 0, 0, 0, time.Local))
	open := ui.NewSignal(false)
	ui.Column().Style(s.Gap(12)).Children(func() {
		antmobile.Button("打开日期选择", antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonOnClick(func() {
			open.Set(true)
		}))
		ui.Text(func() string { return "当前日期：" + day.Get().Format("2006-01-02") }).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		antmobile.Popup(open, func() {
			antmobile.DatePicker(day, antmobile.DatePickerTitle("选择日期"),
				antmobile.DatePickerOnClose(func() { open.Set(false) }))
		}, antmobile.PopupPositionOf(antmobile.PopupBottom))
		ui.Text("加载状态：DatePickerLoading(true)").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		antmobile.DatePicker(day, antmobile.DatePickerTitle("加载中的日期"), antmobile.DatePickerLoading(true))
	})
}

// /sample

// sample:popupDemo
// PopupDemo 底部与居中弹出层。
func PopupDemo() {
	popupOpen := ui.NewSignal(false)
	centerOpen := ui.NewSignal(false)
	ui.Column().Style(s.Gap(12)).Children(func() {
		antmobile.Button("底部弹出", antmobile.ButtonOnClick(func() { popupOpen.Set(true) }))
		antmobile.Popup(popupOpen, func() {
			ui.Column().Style(s.Padding(16)).Children(func() {
				ui.Text("弹出内容")
				ui.Text("向下轻扫可关闭")
			})
		}, antmobile.PopupPositionOf(antmobile.PopupBottom),
			antmobile.PopupShowCloseIcon(true), antmobile.PopupCloseOnMaskClick(true),
			antmobile.PopupCloseOnSwipe(true))
		antmobile.Button("居中弹出", antmobile.ButtonOnClick(func() { centerOpen.Set(true) }))
		antmobile.CenterPopup(centerOpen, func() {
			ui.Column().Style(s.Padding(16)).Children(func() {
				ui.Text("居中内容")
			})
		}, antmobile.PopupShowCloseIcon(true), antmobile.PopupCloseOnMaskClick(true))
	})
}

// /sample
