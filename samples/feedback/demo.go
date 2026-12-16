// Package feedback 提供反馈类控件的示例。
package feedback

import (
	_ "embed"
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
	samples "github.com/lishuangquan1987/mygo-antdesign/samples"
)

//go:embed demo.go
var demoSrc string

// Demo 返回反馈控件的示例集合。
func Demo() samples.WidgetDemo {
	return samples.WidgetDemo{
		Name:     "反馈",
		Package:  "ant",
		Category: samples.CatFeedback,
		Summary:  "Alert 提示条、Modal 模态框、Message 轻提示、Progress 进度条、Spinner 加载中。",
		Samples: []samples.Sample{
			{
				Title:       "提示条",
				Description: "四种级别（信息/成功/警告/错误），淡底配色随主题派生。",
				Code:        samples.Extract(demoSrc, "alert"),
				View:        AlertDemo,
			},
			{
				Title:       "模态对话框",
				Description: "点击「打开对话框」弹出确认框，确定 / 取消均有关闭反馈。",
				Code:        samples.Extract(demoSrc, "modal"),
				View:        ModalDemo,
			},
			{
				Title:       "轻提示与通知",
				Description: "Message 短消息与带操作按钮的 Notify 通知。",
				Code:        samples.Extract(demoSrc, "message"),
				View:        MessageDemo,
			},
			{
				Title:       "进度条",
				Description: "线形与环形进度条，百分比文本；拖动滑块联动进度，环形演示默认 / 成功 / 异常三态。",
				Code:        samples.Extract(demoSrc, "progress"),
				View:        ProgressDemo,
			},
			{
				Title:       "线形与环形",
				Description: "线形与环形均支持默认 / 成功 / 异常三态与百分比文本。",
				Code:        samples.Extract(demoSrc, "progressstatus"),
				View:        ProgressStatusDemo,
				Page:        "Progress",
			},
			{
				Title:       "带描述与可关闭",
				Description: "AlertDescription 补充说明，AlertClosable 提供关闭按钮。",
				Code:        samples.Extract(demoSrc, "alertdesc"),
				View:        AlertDescDemo,
				Page:        "Alert",
			},
			{
				Title:       "四种类型",
				Description: "AlertType 切换成功 / 警告 / 错误 / 信息四种提示。",
				Code:        samples.Extract(demoSrc, "alerttypes"),
				View:        AlertTypesDemo,
				Page:        "Alert",
			},
			{
				Title:       "按钮文案",
				Description: "Modal 可自定义确认/取消文案，或隐藏取消按钮。",
				Code:        samples.Extract(demoSrc, "modaltexts"),
				View:        ModalTextsDemo,
				Page:        "Modal",
			},
			{
				Title:       "抽屉",
				Description: "Drawer 从右侧滑入的面板，带遮罩、标题栏与滚动内容区。",
				Code:        samples.Extract(demoSrc, "drawer"),
				View:        DrawerDemo,
				Page:        "Drawer",
			},
			{
				Title:       "抽屉宽度",
				Description: "DrawerWidth 按间距单位控制抽屉宽度：20 单位的窄抽屉与默认宽度对比。",
				Code:        samples.Extract(demoSrc, "drawerwidth"),
				View:        DrawerWidthDemo,
				Page:        "Drawer",
			},
			{
				Title:       "可关闭抽屉",
				Description: "DrawerClosable 显示关闭按钮。",
				Code:        samples.Extract(demoSrc, "drawerclose"),
				View:        DrawerCloseDemo,
				Page:        "Drawer",
			},
			{
				Title:       "引导文案",
				Description: "TourFinishText / TourSkipText 自定义引导按钮文案。",
				Code:        samples.Extract(demoSrc, "tourtexts"),
				View:        TourTextsDemo,
				Page:        "Tour",
			},
			{
				Title:       "确认文案",
				Description: "PopconfirmTitle / PopconfirmOkText / PopconfirmCancelText 自定义气泡确认。",
				Code:        samples.Extract(demoSrc, "popconfirmtexts"),
				View:        PopconfirmTextsDemo,
				Page:        "Popconfirm",
			},
			{
				Title:       "加载中",
				Description: "Spinner 旋转指示器 + 提示文字，可选容器内居中。",
				Code:        samples.Extract(demoSrc, "spin"),
				View:        SpinDemo,
			},
			{
				Title:       "文字提示与气泡确认",
				Description: "Tooltip 悬停显示反色提示；Popconfirm 点击弹出确认气泡。",
				Code:        samples.Extract(demoSrc, "overlay"),
				View:        OverlayDemo,
			},
			{
				Title:       "气泡卡片",
				Description: "Popover 点击触发按钮弹出气泡，点击外部或按 Esc 关闭。",
				Code:        samples.Extract(demoSrc, "popover"),
				View:        PopoverDemo,
				Page:        "Popover",
			},
			{
				Title:       "水印、引导与通知",
				Description: "Watermark 平铺水印、Tour 漫游引导、Notification 右上角通知卡片。",
				Code:        samples.Extract(demoSrc, "guide"),
				View:        GuideDemo,
			},
			{
				Title:       "通知类型",
				Description: "NotificationType 给通知配上语义色图标。",
				Code:        samples.Extract(demoSrc, "notificationtype"),
				View:        NotificationTypeDemo,
				Page:        "Notification",
			},
			{
				Title:       "确认对话",
				Description: "Confirm 的危险操作二次确认（删除）。",
				Code:        samples.Extract(demoSrc, "confirm"),
				View:        ConfirmDemo,
			},
			{
				Title:       "单按钮对话框",
				Description: "ModalShowCancel(false) 隐藏取消按钮，只保留确认。",
				Code:        samples.Extract(demoSrc, "modalonlyok"),
				View:        ModalOnlyOkDemo,
				Page:        "Modal",
			},
			{
				Title:       "轻提示类型",
				Description: "MessageType 切换成功 / 警告 / 错误 / 信息四种样式。",
				Code:        samples.Extract(demoSrc, "msgtypes"),
				View:        MsgTypesDemo,
				Page:        "Message",
			},
			{
				Title:       "通知时长",
				Description: "NotifyDuration 控制通知停留时间。",
				Code:        samples.Extract(demoSrc, "notifydur"),
				View:        NotifyDurDemo,
				Page:        "Notification",
			},
			{
				Title:       "长文提示",
				Description: "TooltipMaxWidthDIP(160) 把气泡最大宽度限制为 160 DIP，超出后自动换行。",
				Code:        samples.Extract(demoSrc, "tooltiplong"),
				View:        TooltipLongDemo,
				Page:        "Tooltip",
			},
			{
				Title:       "居中加载",
				Description: "SpinnerCenter + SpinnerTip 在高面板正中显示加载态，适合整块内容区加载。",
				Code:        samples.Extract(demoSrc, "spincenter"),
				View:        SpinCenterDemo,
				Page:        "Spinner",
			},
			{
				Title:       "确认回调",
				Description: "ModalOnOk / ModalOnCancel 分别处理确认与取消。",
				Code:        samples.Extract(demoSrc, "modalcallbacks"),
				View:        ModalCallbacksDemo,
				Page:        "Modal",
			},
			{
				Title:       "隐藏百分比",
				Description: "ProgressShowText(false) 只显示进度条不显示数字。",
				Code:        samples.Extract(demoSrc, "progresshidetext"),
				View:        ProgressShowTextDemo,
				Page:        "Progress",
			},
			{
				Title:       "彩色提示",
				Description: "TooltipColor 自定义气泡底色。",
				Code:        samples.Extract(demoSrc, "tooltipcolor"),
				View:        TooltipColorDemo,
				Page:        "Tooltip",
			},
			{
				Title:       "环形隐藏文本",
				Description: "ProgressCircle 可隐藏中心百分比。",
				Code:        samples.Extract(demoSrc, "circlehidetext"),
				View:        CircleHideTextDemo,
				Page:        "Progress",
			},
			{
				Title:       "无图标提示",
				Description: "AlertShowIcon(false) 仅文字，适合密集列表。",
				Code:        samples.Extract(demoSrc, "alertnoicon"),
				View:        AlertNoIconDemo,
				Page:        "Alert",
			},
			{
				Title:       "可关闭无图标",
				Description: "无图标 + 关闭按钮的组合形态。",
				Code:        samples.Extract(demoSrc, "alertnoiconclose"),
				View:        AlertNoIconCloseDemo,
				Page:        "Alert",
			},
			{
				Title:       "Notify 通知样式",
				Description: "NotifyType 切换成功 / 警告 / 错误 / 信息四种样式。",
				Code:        samples.Extract(demoSrc, "notifytypes"),
				View:        NotifyTypesDemo,
				Page:        "Notification",
			},
			{
				Title:       "横幅提示",
				Description: "AlertBanner 去圆角贴顶，常用作页面级公告。",
				Code:        samples.Extract(demoSrc, "alertbanner"),
				View:        AlertBannerDemo,
				Page:        "Alert",
			},
			{
				Title:       "富内容气泡",
				Description: "Popover 内可放标题、说明与操作按钮，做成信息卡。",
				Code:        samples.Extract(demoSrc, "popoverrich"),
				View:        PopoverRichDemo,
				Page:        "Popover",
			},
			{
				Title:       "消息 key 与手动关闭",
				Description: "相同 MessageKey 的提示就地更新（上传中 → 完成），负时长常驻；MessageDismiss 按 key 关闭，MessageDismissAll 关闭全部。",
				Code:        samples.Extract(demoSrc, "messagekey"),
				View:        MessageKeyDemo,
				Page:        "Message",
			},
			{
				Title:       "通知 key",
				Description: "相同 NotifyKey 的通知在原位刷新，而不是堆叠多条。",
				Code:        samples.Extract(demoSrc, "notifykey"),
				View:        NotifyKeyDemo,
				Page:        "Notification",
			},
			{
				Title:       "悬浮按钮类型与禁用",
				Description: "FloatType 切换默认 / 主色实底；FloatDisabled 禁用；FloatOffset 调整距窗口角落的距离。默认图标为 File。",
				Code:        samples.Extract(demoSrc, "floattype"),
				View:        FloatTypeDemo,
				Page:        "FloatButton",
			},
			{
				Title:       "右键菜单",
				Description: "ContextMenu 在右键 / 菜单键处弹出菜单，选中后回调菜单项 ID。",
				Code:        samples.Extract(demoSrc, "contextmenu"),
				View:        ContextMenuDemo,
				Page:        "ContextMenu",
			},
			{
				Title:       "基础水印",
				Description: "Watermark 在内容之上平铺半透明文字，不拦截点击与输入。",
				Code:        samples.Extract(demoSrc, "watermarkbasic"),
				View:        WatermarkBasicDemo,
				Page:        "Watermark",
			},
		},
	}
}

// sample:alert
func AlertDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(2)))
	col.Children(func() {
		ant.Alert("信息提示", ant.AlertType(ant.StatusInfo),
			ant.AlertDescription("这是一条补充说明文字。"))
		ant.Alert("保存成功", ant.AlertType(ant.StatusSuccess))
		ant.Alert("磁盘空间不足", ant.AlertType(ant.StatusWarning))
		ant.Alert("网络连接失败", ant.AlertType(ant.StatusError))
	})
}

// /sample

// sample:modal
func ModalDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Gap(c.Theme().Space(2)), s.Align(s.Center))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(row, "ant.sample.modal.open", func() bool { return false })
	wide := ui.Local(row, "ant.sample.modal.wide", func() bool { return false })
	result := ui.Local(row, "ant.sample.modal.result", func() string { return "" })
	row.Children(func() {
		ant.Button("打开对话框", ant.Primary(), ant.OnClick(func() { *open = true }))
		ant.Button("宽对话框", ant.OnClick(func() { *wide = true }))
		if *result != "" {
			ant.Tag(*result)
		}
		ant.Modal(open, "确认操作",
			func() {
				ant.Paragraph("此操作不可撤销，是否继续？")
			},
			ant.ModalOnOk(func() { *result = "已确认" }),
			ant.ModalOnCancel(func() { *result = "已取消" }))
		// ModalWidth：面板宽度可调（默认 130 单位 = antd 520px）。
		ant.Modal(wide, "宽对话框（ModalWidth 180）",
			func() {
				ant.Paragraph("面板宽度由 ModalWidth 控制，适合表单、详情等更宽的内容。")
			},
			ant.ModalWidth(180), ant.ModalShowCancel(false))
	})
}

// /sample

// sample:message
func MessageDemo() {
	// FillWidth：与同页「轻提示类型」示例同为左对齐基准（Row 内按钮不拉伸）。
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(2)), s.Wrap(true))
	row.Children(func() {
		ant.Button("普通消息", ant.OnClick(func() {
			ant.Message("已保存")
		}))
		ant.Button("成功消息", ant.OnClick(func() {
			ant.Message("操作成功", ant.MessageType(ant.StatusSuccess))
		}))
		ant.Button("错误消息", ant.OnClick(func() {
			ant.Message("操作失败", ant.MessageType(ant.StatusError), ant.MessageDuration(6*time.Second))
		}))
		ant.Button("通知", ant.OnClick(func() {
			ant.Notify("部署完成", ant.NotifyDescription("v0.3.1 已上线"), ant.NotifyAction("查看日志", func() {
				ant.Message("正在打开部署日志…")
			}))
		}))
	})
}

// /sample

// sample:progress
func ProgressDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(2)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	value := ui.Local(col, "ant.sample.progress.value", func() float64 { return 68 })
	col.Children(func() {
		ant.Progress(*value).FillWidth()
		ant.Slider(value).FillWidth()
		ant.Progress(100, ant.ProgressShowText(false)).FillWidth()
		// TODO(mygo 1.0): .Gap(c.Theme().Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.Row().Style(s.Gap(c.Theme().Space(4)), s.Align(s.Center))
		row.Children(func() {
			ant.ProgressCircle(*value)
			ant.ProgressCircle(100, ant.ProgressStatus(ant.StatusSuccess))
			ant.ProgressCircle(30, ant.ProgressStatus(ant.StatusError))
		})
	})
}

// /sample

// sample:spin
func SpinDemo() {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4)))
	col.Children(func() {
		ant.Spinner(ant.SpinnerCenter(), ant.SpinnerTip("加载中…"))
		// 容器显式居中：SpinnerCenter 让图标+文字在容器内水平居中，
		// Box.Center() 补垂直居中（此前内容顶置在容器上缘）。
		// TODO(mygo 1.0): .Height(t.Space(20)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		box := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(20)), s.Radius(t.Radius), s.Background(s.Palette.
			SurfaceHover), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border), s.Align(s.Center), s.Justify(s.Center))
		box.Children(func() {
			ant.Spinner(ant.SpinnerCenter(), ant.SpinnerTip("正在保存"))
		})
	})
}

// /sample

// sample:overlay
func OverlayDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Gap(c.Theme().Space(3)), s.Align(s.Center), s.Wrap(true))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	removed := ui.Local(row, "ant.sample.feedback.removed", func() bool { return false })
	// 只放一个最基本的 Tooltip：长文案换行与自定义底色各有专属示例
	// （「长文提示」「彩色提示」），混在这里会让本示例焦点从 Popconfirm 偏移。
	row.Children(func() {
		ant.Tooltip("删除后不可恢复", func() {
			ant.Button("悬停提示")
		})
		ant.Popconfirm("确定删除这一项？", func() ui.Element {
			return ant.Button("删除", ant.Danger())
		},
			ant.PopconfirmOnConfirm(func() { *removed = true }),
			ant.PopconfirmTitle("删除确认"), ant.PopconfirmDanger())
		if *removed {
			ant.Tag("已删除", ant.TagError())
		}
	})
}

// /sample

// sample:drawer
func DrawerDemo() {
	c := ui.Current()
	host := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(host, "ant.sample.feedback.drawer", func() bool { return false })
	host.Children(func() {
		// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.Row().Style(s.Gap(c.Theme().Space(2)))
		row.Children(func() {
			ant.Button("打开抽屉", ant.Primary(), ant.OnClick(func() { *open = true }))
		})
		ant.Drawer(open, "设置", func() {
			ant.Paragraph("抽屉内容：可以放任意控件。")
			ant.Paragraph("点遮罩、Esc 或右上角 ✕ 关闭。", ant.TextSecondary())
		}, ant.DrawerWidth(80))
	})
}

// /sample

// sample:popover
func PopoverDemo() {
	host := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(host, "ant.sample.feedback.popover", func() bool { return false })
	host.Children(func() {
		ant.Popover(func() {
			if ant.Button("显示气泡").Clicked() {
				*open = true
			}
		}, open, func() {
			ant.Paragraph("这是 Popover 的气泡内容。")
			ant.Paragraph("点击气泡外部或按 Esc 关闭。", ant.TextSecondary())
		}, ant.PopoverTitle("气泡标题"))
	})
}

// /sample

// sample:contextmenu
func ContextMenuDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	host := ui.Column().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(3)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	chosen := ui.Local(host, "ant.sample.feedback.menu", func() string { return "" })
	host.Children(func() {
		// 右键（或菜单键）目标行：铺满宽度，整行都可触发。
		ant.ContextMenu(func() {
			// TODO(mygo 1.0): .Padding(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Radius(c.Theme().Radius) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			box := ui.Box().Style(s.Width(s.Fill), s.Padding(c.Theme().Space(3)), s.Radius(c.Theme().Radius), s.Background(s.Palette.
				SurfaceHover))
			box.Children(func() { ui.Text("右键这一行打开菜单") })
		}, []ant.ContextMenuItem{
			{ID: "rename", Label: "重命名"},
			{ID: "delete", Label: "删除", Danger: true},
		}, ant.ContextMenuOnSelect(func(id string) { *chosen = id }))
		if *chosen != "" {
			ant.Tag("菜单选择："+*chosen, ant.TagPrimary())
		}
	})
}

// /sample

// sample:guide
func GuideDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	host := ui.Column().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(3)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(host, "ant.sample.feedback.tour", func() bool { return false })
	step := ui.Local(host, "ant.sample.feedback.tour.step", func() int { return 0 })
	notice := ui.Local(host, "ant.sample.feedback.notice", func() bool { return false })
	host.Children(func() {
		// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.Row().Style(s.Gap(c.Theme().Space(2)))
		row.Children(func() {
			ant.Button("开始引导", ant.Primary(), ant.OnClick(func() { *open = true }))
			ant.Button("显示通知", ant.OnClick(func() { *notice = true }))
		})
		ant.Watermark("内部资料", func() {
			// 固定高度宿主：水印按宿主矩形平铺，只包一行文字时面积太小、
			// 看不出「平铺」效果（22px 高只能落一行字）。
			// TODO(mygo 1.0): .Height(c.Theme().Space(20)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			host := ui.Column().Style(s.Width(s.Fill), s.Height(c.Theme().Space(20)), s.Padding(c.Theme().Space(2)))
			host.Children(func() {
				ant.Paragraph("这段文字上会平铺半透明水印，且不拦截输入。")
			})
		})
		ant.Tour(open, []ant.TourStep{
			{Title: "欢迎", Description: "这是漫游引导的第一步。"},
			{Title: "继续", Description: "点「下一步」继续。"},
		}, ant.TourCurrent(step))
		ant.Notification(notice, "部署完成", ant.NotificationDescription("v0.3.0 已上线"))
	})
}

// /sample

// sample:notificationtype
func NotificationTypeDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	host := ui.Column().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(3)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(host, "ant.sample.feedback.ntopen", func() bool { return false })
	kind := ui.Local(host, "ant.sample.feedback.ntkind", func() ant.Status { return ant.StatusSuccess })
	kinds := []ant.Status{
		ant.StatusSuccess, ant.StatusInfo, ant.StatusWarning, ant.StatusError,
	}
	titles := map[ant.Status]string{
		ant.StatusSuccess: "部署完成",
		ant.StatusInfo:    "有可用更新",
		ant.StatusWarning: "磁盘空间不足",
		ant.StatusError:   "构建失败",
	}
	host.Children(func() {
		// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.Row().Style(s.Gap(c.Theme().Space(2)), s.Wrap(true))
		row.Children(func() {
			for _, k := range kinds {
				ant.Button(titles[k], ant.OnClick(func() {
					*kind = k
					*open = true
				}))
			}
		})
		ant.Notification(open, titles[*kind], ant.NotificationDescription("点击上方不同按钮查看图标与色调变化。"),
			ant.NotificationType(*kind))
	})
}

// /sample

// sample:confirm
func ConfirmDemo() {
	c := ui.Current()
	host := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(host, "ant.sample.feedback.confirmopen", func() bool { return false })
	result := ui.Local(host, "ant.sample.feedback.confirmresult", func() string { return "" })
	host.Children(func() {
		// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.Row().Style(s.Gap(c.Theme().Space(2)))
		row.Children(func() {
			ant.Button("删除项目", ant.Danger(), ant.OnClick(func() { *open = true }))
			if *result != "" {
				ant.Tag(*result)
			}
		})
		ant.Confirm(open, "删除项目", ant.ConfirmContent("此操作不可撤销，是否继续？"),
			ant.ConfirmDanger(), ant.ModalOnOk(func() { *result = "已删除" }))
		if *result != "" {
			ant.Alert(*result, ant.AlertType(ant.StatusSuccess))
		}
	})
}

// /sample

// sample:progressstatus
func ProgressStatusDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(3)))
	col.Children(func() {
		ant.Progress(45).FillWidth()
		ant.Progress(100, ant.ProgressStatus(ant.StatusSuccess)).FillWidth()
		ant.Progress(68, ant.ProgressStatus(ant.StatusError)).FillWidth()
		// TODO(mygo 1.0): .Gap(c.Theme().Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.Row().Style(s.Gap(c.Theme().Space(4)), s.Align(s.Center))
		row.Children(func() {
			ant.ProgressCircle(68)
			ant.ProgressCircle(100, ant.ProgressStatus(ant.StatusSuccess))
			ant.ProgressCircle(45, ant.ProgressStatus(ant.StatusError))
		})
	})
}

// /sample

// sample:alertdesc
func AlertDescDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(3)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	hidden := ui.Local(col, "ant.sample.feedback.alerthidden", func() bool { return false })
	col.Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if *hidden {
			ui.Text("提示已关闭").Style(s.TextColor(s.Palette.TextMuted))
			return
		}
		ant.Alert("部署已完成",
			ant.AlertType(ant.StatusSuccess),
			ant.AlertDescription("v0.3.0 已上线到生产环境，回滚请使用上一版本号。"),
			ant.AlertClosable(), ant.AlertOnClose(func() { *hidden = true }),
		)
	})
}

// /sample

// sample:alerttypes
func AlertTypesDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(2)))
	col.Children(func() {
		ant.Alert("这是一条信息提示", ant.AlertType(ant.StatusInfo))
		ant.Alert("操作成功", ant.AlertType(ant.StatusSuccess))
		ant.Alert("注意网络抖动", ant.AlertType(ant.StatusWarning))
		ant.Alert("提交失败，请重试", ant.AlertType(ant.StatusError))
	})
}

// /sample

// sample:modaltexts
func ModalTextsDemo() {
	// 不 FillWidth：Column 会把直接子级的按钮横向拉满整卡。
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Gap(c.Theme().Space(2)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(col, "ant.sample.feedback.modaltexts", func() bool { return false })
	col.Children(func() {
		ant.Button("打开对话框", ant.Primary(), ant.OnClick(func() { *open = true }))
		ant.Modal(open, "删除确认", func() {
			ui.Text("删除后不可恢复，确定继续吗？").Style(s.TextColor(s.Palette.Text))
		}, ant.ModalOkText("确定删除"), ant.ModalCancelText("再想想"))
	})
}

// /sample

// sample:drawerwidth
func DrawerWidthDemo() {
	// FillWidth + Row 包裹：与首个抽屉示例一致（按钮左对齐、自然宽度），
	// 否则 Column 直接子级按钮会被拉满整卡或整块居中。
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	narrow := ui.Local(col, "ant.sample.feedback.drawernarrow", func() bool { return false })
	wide := ui.Local(col, "ant.sample.feedback.drawerwide", func() bool { return false })
	col.Children(func() {
		// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.Row().Style(s.Gap(c.Theme().Space(2)))
		row.Children(func() {
			ant.Button("窄抽屉（20）", ant.Primary(), ant.OnClick(func() { *narrow = true }))
			ant.Button("默认宽度", ant.OnClick(func() { *wide = true }))
		})
		// DrawerWidth 以间距单位计：20 单位（80px）的窄抽屉；不传则取默认宽度（约 378px）。
		ant.Drawer(narrow, "窄抽屉", func() {
			ui.Text("DrawerWidth(20)：适合放筛选条件或简要信息。").Style(s.TextColor(s.Palette.Text))
		}, ant.DrawerWidth(20))
		ant.Drawer(wide, "默认宽度", func() {
			ui.Text("未传 DrawerWidth 时使用默认宽度。").Style(s.TextColor(s.Palette.Text))
		})
	})
}

// /sample

// sample:drawerclose
func DrawerCloseDemo() {
	// FillWidth + Row 包裹：与首个抽屉示例一致（按钮左对齐、自然宽度）。
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(col, "ant.sample.feedback.drawerclose", func() bool { return false })
	col.Children(func() {
		row := ui.Row()
		row.Children(func() {
			ant.Button("打开可关闭抽屉", ant.Primary(), ant.OnClick(func() { *open = true }))
		})
		ant.Drawer(open, "设置", func() {
			ui.Text("右上角带关闭按钮").Style(s.TextColor(s.Palette.Text))
		}, ant.DrawerClosable(true))
	})
}

// /sample

// sample:tourtexts
func TourTextsDemo() {
	// FillWidth + AlignItems(Start)：按钮保持自然宽度，同时与同页其它示例
	// 共用左对齐基准（否则这一卡居中、隔壁左对齐，整页左基线跳动）。
	col := ui.Column().Style(s.Width(s.Fill), s.Align(s.Start))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(col, "ant.sample.feedback.tourtexts", func() bool { return false })
	step := ui.Local(col, "ant.sample.feedback.tourstep", func() int { return 0 })
	col.Children(func() {
		ant.Button("开始引导", ant.Primary(), ant.OnClick(func() { *open = true }))
		ant.Tour(open, []ant.TourStep{
			{Title: "第一步", Description: "这是引导的第一步。"},
			{Title: "第二步", Description: "点「我知道了」结束。"},
		}, ant.TourCurrent(step), ant.TourFinishText("我知道了"), ant.TourSkipText("跳过"))
	})
}

// /sample

// sample:popconfirmtexts
func PopconfirmTextsDemo() {
	// 不 FillWidth：触发按钮保持自然宽度，与其他 Popconfirm 示例一致。
	col := ui.Column()
	col.Children(func() {
		ant.Popconfirm("删除后不可恢复", func() ui.Element {
			return ant.Button("删除记录")
		},
			ant.PopconfirmOnConfirm(func() {
				ant.Message("记录已删除", ant.MessageType(ant.StatusSuccess))
			}),
			ant.PopconfirmTitle("确认删除？"),
			ant.PopconfirmOkText("删除"),
			ant.PopconfirmCancelText("取消"),
		)
	})
}

// /sample

// sample:modalonlyok
func ModalOnlyOkDemo() {
	// 不 FillWidth：Column 会把直接子级的按钮横向拉满整卡。
	col := ui.Column()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(col, "ant.sample.feedback.onlyok", func() bool { return false })
	col.Children(func() {
		ant.Button("打开提示框", ant.Primary(), ant.OnClick(func() { *open = true }))
		ant.Modal(open, "提示", func() {
			ui.Text("只有一个确认按钮。").Style(s.TextColor(s.Palette.Text))
		}, ant.ModalShowCancel(false), ant.ModalOkText("知道了"))
	})
}

// /sample

// sample:msgtypes
func MsgTypesDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	kind := ui.Local(col, "ant.sample.feedback.msgkind", func() ant.Status { return "" })
	label := ui.Local(col, "ant.sample.feedback.msgkindlabel", func() string { return "" })
	show := ui.Local(col, "ant.sample.feedback.msgshow", func() bool { return false })
	// {label, status} 映射：按钮与正文都用中文类型名，不直接打印枚举值 success / warning …
	types := []struct {
		status ant.Status
		label  string
	}{
		{ant.StatusSuccess, "成功"},
		{ant.StatusWarning, "警告"},
		{ant.StatusError, "错误"},
		{ant.StatusInfo, "信息"},
	}
	col.Children(func() {
		// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.Row().Style(s.Gap(c.Theme().Space(2)))
		row.Children(func() {
			// 类型标签用中文、尺寸与同页首个示例一致（都取默认 32px）。
			for _, k := range types {
				kk := k
				if ant.Button(kk.label).Clicked() {
					*kind, *label, *show = kk.status, kk.label, true
				}
			}
		})
		if *show {
			ant.Message("这是一条"+*label+"提示", ant.MessageType(*kind))
			*show = false
		}
	})
}

// /sample

// sample:notifydur
func NotifyDurDemo() {
	// FillWidth + AlignItems(Start)：与同页其它示例的左对齐基准一致
	// （只 FillWidth 会被 Column 的交叉轴拉伸，把按钮拉满整卡）。
	col := ui.Column().Style(s.Width(s.Fill), s.Align(s.Start))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	show := ui.Local(col, "ant.sample.feedback.notifydur", func() bool { return false })
	col.Children(func() {
		if ant.Button("短时通知", ant.Size(ant.Small)).Clicked() {
			*show = true
		}
		if *show {
			ant.Notify("已保存", ant.NotifyDescription("两秒后自动消失。"), ant.NotifyDuration(2*time.Second))
			*show = false
		}
	})
}

// /sample

// sample:tooltiplong
func TooltipLongDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Gap(c.Theme().Space(3)), s.Align(s.Center))
	row.Children(func() {
		ant.Tooltip("这是一段较长的提示文案，超过最大宽度后会自动换行显示，避免气泡变得过宽遮挡内容。",
			func() { ant.Button("悬停查看", ant.Size(ant.Small)) },
			ant.TooltipMaxWidthDIP(160))
	})
}

// /sample

// sample:spincenter
func SpinCenterDemo() {
	c := ui.Current()
	t := c.Theme()
	// 与「加载中」的矮容器拉开差异：这里是一块占满预览区大半高度的面板，
	// 模拟整块内容区（表格 / 列表）加载时的居中加载态。
	// TODO(mygo 1.0): .Height(t.Space(50)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	panel := ui.Column().Style(s.Width(s.Fill), s.Height(t.Space(50)), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(s.Palette.
		SurfaceHover), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border))
	panel.Children(func() {
		ant.Spinner(ant.SpinnerCenter(), ant.SpinnerTip("加载中…"))
	})
}

// /sample

// sample:modalcallbacks
func ModalCallbacksDemo() {
	// 不 FillWidth：Column 会把直接子级的按钮横向拉满整卡。
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Gap(c.Theme().Space(1)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(col, "ant.sample.feedback.mcb", func() bool { return false })
	last := ui.Local(col, "ant.sample.feedback.mcb.last", func() string { return "尚未操作" })
	col.Children(func() {
		ant.Button("打开", ant.Primary(), ant.OnClick(func() { *open = true }))
		ui.Text(*last).Style(s.TextColor(s.Palette.TextMuted))
		ant.Modal(open, "确认操作", func() {
			ui.Text("点击后观察下方状态。").Style(s.TextColor(s.Palette.Text))
		},
			ant.ModalOnOk(func() { *last = "已确认" }),
			ant.ModalOnCancel(func() { *last = "已取消" }),
		)
	})
}

// /sample

// sample:progresshidetext
func ProgressShowTextDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(2)))
	col.Children(func() {
		ant.Progress(62, ant.ProgressShowText(false)).FillWidth()
	})
}

// /sample

// sample:tooltipcolor
func TooltipColorDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Gap(c.Theme().Space(3)), s.Align(s.Center))
	row.Children(func() {
		ant.Tooltip("自定义配色的提示", func() {
			ant.Button("彩色气泡", ant.Size(ant.Small))
		}, ant.TooltipColor(s.Palette.Accent))
	})
}

// /sample

// sample:circlehidetext
func CircleHideTextDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Gap(c.Theme().Space(4)), s.Align(s.Center))
	row.Children(func() {
		ant.ProgressCircle(72, ant.ProgressShowText(false))
		ant.ProgressCircle(72)
	})
}

// /sample

// sample:alertnoicon
func AlertNoIconDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(2)))
	col.Children(func() {
		ant.Alert("本周五 18:00 系统维护", ant.AlertShowIcon(false))
		ant.Alert("密码将在 7 天后过期", ant.AlertType(ant.StatusWarning), ant.AlertShowIcon(false))
	})
}

// /sample

// sample:alertnoiconclose
func AlertNoIconCloseDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	hidden := ui.Local(col, "ant.sample.feedback.anic", func() bool { return false })
	col.Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if *hidden {
			ui.Text("提示已关闭").Style(s.TextColor(s.Palette.TextMuted))
			return
		}
		ant.Alert("新版本可用",
			ant.AlertShowIcon(false),
			ant.AlertDescription("点击右侧关闭后不再提示。"),
			ant.AlertClosable(), ant.AlertOnClose(func() { *hidden = true }),
		)
	})
}

// /sample

// sample:notifytypes
func NotifyTypesDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	kind := ui.Local(col, "ant.sample.feedback.ntype", func() ant.Status { return "" })
	label := ui.Local(col, "ant.sample.feedback.ntypelabel", func() string { return "" })
	show := ui.Local(col, "ant.sample.feedback.nshow", func() bool { return false })
	// {label, status} 映射：按钮与正文都用中文类型名，不直接打印枚举值 success / warning …
	types := []struct {
		status ant.Status
		label  string
	}{
		{ant.StatusSuccess, "成功"},
		{ant.StatusWarning, "警告"},
		{ant.StatusError, "错误"},
		{ant.StatusInfo, "信息"},
	}
	col.Children(func() {
		// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.Row().Style(s.Gap(c.Theme().Space(2)))
		row.Children(func() {
			for _, k := range types {
				kk := k
				if ant.Button(kk.label, ant.Size(ant.Small)).Clicked() {
					*kind, *label, *show = kk.status, kk.label, true
				}
			}
		})
		if *show {
			ant.Notify("任务状态", ant.NotifyDescription("当前类型："+*label), ant.NotifyType(*kind))
			*show = false
		}
	})
}

// /sample

// sample:alertbanner
func AlertBannerDemo() {
	// Gap(0)：antd banner 之间无缝堆叠。
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(0))
	col.Children(func() {
		ant.Alert("系统将于 22:00 进行维护，预计 30 分钟", ant.AlertBanner())
		ant.Alert("你的账号存在异地登录", ant.AlertType(ant.StatusWarning), ant.AlertBanner())
	})
}

// /sample

// sample:popoverrich
func PopoverRichDemo() {
	c := ui.Current()
	host := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(host, "ant.sample.feedback.poprich", func() bool { return false })
	host.Children(func() {
		ant.Popover(func() {
			if ant.Button("查看负责人", ant.Primary()).Clicked() {
				*open = true
			}
		}, open, func() {
			// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			body := ui.Column().Style(s.Gap(c.Theme().Space(2)))
			body.Children(func() {
				// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Gap(c.Theme().Space(2)), s.Align(s.Center))
				row.Children(func() {
					ant.Avatar("李双全")
					col := ui.Column()
					col.Children(func() {
						ui.Text("李双全").Style(s.TextColor(s.Palette.Text), s.FontWeight(600))
						ui.Text("平台研发 · 负责人").Style(s.TextColor(s.Palette.TextMuted))
					})
				})
				ant.Paragraph("负责本项目的前端与控件库维护。", ant.TextSecondary())
				ant.Button("发消息", ant.Size(ant.Small), ant.Primary())
			})
		})
	})
}

// /sample

// sample:messagekey
func MessageKeyDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	step := ui.Local(col, "ant.sample.feedback.msgkey", func() int { return 0 })
	col.Children(func() {
		// 两个按钮横排：与同页其它示例的左对齐行一致，上下堆叠会让这一卡显得散。
		// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.Row().Style(s.Gap(c.Theme().Space(2)))
		row.Children(func() {
			// 相同 key 的提示就地更新（上传进度），完成后用 MessageDismiss 按 key 关闭。
			ant.Button("推进上传状态", ant.OnClick(func() {
				switch *step {
				case 0:
					*step = 1
					ant.Message("上传中…", ant.MessageKey("upload"), ant.MessageDuration(-1))
				case 1:
					*step = 2
					ant.Message("上传完成", ant.MessageKey("upload"), ant.MessageType(ant.StatusSuccess))
				default:
					*step = 0
					ant.MessageDismiss("upload")
				}
			}))
			ant.Button("关闭全部提示", ant.OnClick(func() { ant.MessageDismissAll() }))
		})
	})
}

// /sample

// sample:notifykey
func NotifyKeyDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	n := ui.Local(col, "ant.sample.feedback.notifykey", func() int { return 0 })
	col.Children(func() {
		ant.Button("刷新同步状态", ant.OnClick(func() {
			*n++
			ant.Notify("同步状态", ant.NotifyDescription(fmt.Sprintf("已刷新 %d 次", *n)), ant.NotifyKey("sync"))
		}))
	})
}

// /sample

// sample:floattype
func FloatTypeDemo() {
	// FloatInline 让两枚按钮在演示区域内并排显示；实际应用去掉它即为窗口右下角的固定定位。
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Gap(c.Theme().Space(4)), s.Align(s.Center))
	row.Children(func() {
		ant.FloatButton(ant.FloatInline(), ant.FloatType(ant.FloatTypePrimary), ant.FloatIcon(ant.QuestionCircle),
			ant.FloatTooltip("主色实底"))
		ant.FloatButton(ant.FloatInline(), ant.FloatDisabled(), ant.FloatTooltip("禁用状态"))
	})
}

// /sample

// sample:watermarkbasic
func WatermarkBasicDemo() {
	// 水印只覆盖内容自身的矩形：内容区给定最小高度（24 单位）并留内边距，
	// 才能看到多行交错平铺；用 MinHeight 而非 Height，内容（卡片）更高时
	// 宿主随之撑开，水印才能盖住全部内容而不是只盖住顶部一截。
	c := ui.Current()
	ant.Watermark("内部资料", func() {
		// TODO(mygo 1.0): .MinHeight(c.Theme().Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		host := ui.Column().Style(s.Width(s.Fill), s.MinHeight(c.Theme().Space(24)), s.Padding(c.Theme().Space(2)), s.Justify(s.Center))
		host.Children(func() {
			ant.Card("季度报告", func() {
				ant.Paragraph("水印平铺在内容上方，不拦截点击与输入。", ant.TextSecondary())
				ant.Button("下载报告", ant.Primary(), ant.Size(ant.Small))
			})
		})
	})
}

// /sample
