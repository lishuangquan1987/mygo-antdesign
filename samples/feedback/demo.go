// Package feedback 提供反馈类控件的示例。
package feedback

import (
	_ "embed"
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	samples "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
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
				Title:       "可交互进度条",
				Description: "拖动滑块联动线形与环形进度；线形带 ProgressActive 2.4s 扫光，第三个圆环展示 ProgressSteps(8) 分段与 ProgressStepsGapDIP(4) 自定义间隔、300ms 逐段点亮过渡。下方展示 ProgressPercentPosition 的条下居中与外层/内嵌对齐、ProgressFormat 单参文案与 ProgressFormatWithSuccess(percent, successPercent) 双参文案、ProgressStrokeColor/ProgressRailColor 自定义色，以及 ProgressSuccess 的线形成功段（antd 嵌套比例，ProgressSuccessColor 自定义深绿）与环形成功弧（绝对分段）。接着展示 ProgressSize(Small)：线形6px高、Steps每段2×8、Circle直径60及对应小字号，并用 ProgressStrokeColors 数组给五段 Steps 逐段上色；随后展示 ProgressStrokeGradient 的紫→青线形/圆环渐变（线形 Angle 90 按填充宽度铺色；圆环按整圈 conic 取色并切换 butt 线帽）；末行展示数值/数组尺寸：ProgressSizeDIP(96) 的小圆环、ProgressSizePairDIP(220,12) 的线形与 ProgressSizeDIP(12) 六段 Steps，直径/线宽/中心字号按 antd 公式随尺寸缩放。静态默认 / 成功 / 异常三态见「线形与环形」示例。",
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
				Description: "DrawerWidth 按间距单位控制抽屉宽度：55 单位（约 220px）的窄抽屉与默认宽度对比。",
				Code:        samples.Extract(demoSrc, "drawerwidth"),
				View:        DrawerWidthDemo,
				Page:        "Drawer",
			},
			{
				Title:       "无关闭按钮抽屉",
				Description: "DrawerClosable(false) 隐藏关闭按钮，仍可用 Esc 或点遮罩关闭。",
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
				Description: "Watermark 平铺水印、Tour 漫游引导、Notification 右上角通知卡片（NotificationShowProgress 底部倒计时条随剩余时长收缩）。",
				Code:        samples.Extract(demoSrc, "guide"),
				View:        GuideDemo,
			},
			{
				Title:       "通知类型",
				Description: "NotificationType 给通知配上语义色图标；下方 4 条常驻通知演示 NotificationStack 开关与 NotificationStackThreshold(2)（默认堆叠只露最新 2 条，悬停展开，关闭堆叠后始终线性全宽）。",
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
				Title:       "顶部通知时长",
				Description: "NotifyDuration 控制顶部 Notify 轻提示停留时间（非右上角 Notification 卡片）。",
				Code:        samples.Extract(demoSrc, "notifydur"),
				View:        NotifyDurDemo,
				Page:        "Message",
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
				Title:       "顶部通知样式",
				Description: "NotifyType 切换成功 / 警告 / 错误 / 信息四种顶部 Notify 样式（通知卡片见 Notification 页）。",
				Code:        samples.Extract(demoSrc, "notifytypes"),
				View:        NotifyTypesDemo,
				Page:        "Message",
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
				Title:       "顶部通知 key",
				Description: "相同 NotifyKey 的顶部 Notify 在原位刷新，而不是堆叠多条。",
				Code:        samples.Extract(demoSrc, "notifykey"),
				View:        NotifyKeyDemo,
				Page:        "Message",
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
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(2)))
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
	row := ui.Row().Style(s.Gap(ui.Untrack(c.Theme).Space(2)), s.Align(s.Center))
	open := ui.NewSignal(false)
	wide := ui.NewSignal(false)
	result := ui.NewSignal("")
	row.Children(func() {
		ant.Button("打开对话框", ant.Primary(), ant.OnClick(func() { open.Set(true) }))
		ant.Button("宽对话框", ant.OnClick(func() { wide.Set(true) }))
		ui.Dynamic(func() {
			if r := result.Get(); r != "" {
				ant.Tag(r)
			}
		})
		ant.Modal(open, "确认操作",
			func() {
				ant.Paragraph("此操作不可撤销，是否继续？")
			},
			ant.ModalOnOk(func() { result.Set("已确认") }),
			ant.ModalOnCancel(func() { result.Set("已取消") }))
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
	row := ui.Row().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(2)), s.Wrap(true))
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
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(2)))
	value := ui.NewSignal(float64(68))
	col.Children(func() {
		// ProgressValue 把信号直接绑定到进度控件：拖动滑块时填充按 antd 的
		// 300ms 过渡移动，不再用 ui.Dynamic 整块重建（重建会把过渡截断）。
		ant.Progress(0, ant.ProgressValue(value), ant.ProgressActive()).Style(s.Width(s.Fill))
		ant.Slider(value).Style(s.Width(s.Fill))
		row := ui.Row().Style(s.Gap(ui.Untrack(c.Theme).Space(4)), s.Align(s.Center))
		row.Children(func() {
			ant.ProgressCircle(0, ant.ProgressValue(value))
			ant.ProgressCircle(0, ant.ProgressValue(value), ant.ProgressSuccess(30))
			ant.ProgressCircle(0, ant.ProgressValue(value), ant.ProgressSteps(8), ant.ProgressStepsGapDIP(4))
		})
		// percentPosition：center + outer 把数值放在轨道下方居中；
		// inner + start 把白色百分比放进填充轨道左对齐（需足够高的轨道）。
		ant.Progress(60, ant.ProgressPercentPosition(ant.ProgressAlignCenter, ant.ProgressPositionOuter)).Style(s.Width(s.Fill))
		ant.Progress(60,
			ant.ProgressPercentPosition(ant.ProgressAlignStart, ant.ProgressPositionInner),
			ant.ProgressHeight(5),
			ant.ProgressStrokeColor(s.Hex("#B7EB8F")),
			ant.ProgressRailColor(s.Hex("#E6F4FF")),
		).Style(s.Width(s.Fill))
		ant.Progress(68, ant.ProgressFormat(func(p int) string { return fmt.Sprintf("%d / 100", p) })).Style(s.Width(s.Fill))
		ant.Progress(60, ant.ProgressSuccess(30), ant.ProgressSuccessColor(s.Hex("#389e0d"))).Style(s.Width(s.Fill))
		ant.Progress(60, ant.ProgressSuccess(30),
			ant.ProgressFormatWithSuccess(func(percent, successPercent int) string {
				return fmt.Sprintf("%d%% · 成功 %d%%", percent, successPercent)
			})).Style(s.Width(s.Fill))
		sized := ui.Row().Style(s.Gap(ui.Untrack(c.Theme).Space(4)), s.Align(s.Center))
		sized.Children(func() {
			ant.ProgressCircle(42, ant.ProgressSize(ant.Small))
			sc := ui.Column().Style(s.Grow(1), s.Gap(ui.Untrack(c.Theme).Space(2)))
			sc.Children(func() {
				ant.Progress(42, ant.ProgressSize(ant.Small)).Style(s.Width(s.Fill))
				ant.Progress(60, ant.ProgressSteps(5), ant.ProgressSize(ant.Small))
			})
		})
		ant.Progress(60, ant.ProgressSteps(5), ant.ProgressStrokeColors([]s.Color{
			s.Hex("#1677ff"), s.Hex("#13c2c2"), s.Hex("#52c41a"), s.Hex("#faad14"), s.Hex("#f5222d"),
		})).Style(s.Width(s.Fill))
		gradient := ui.LinearGradient{
			From: s.Hex("#722ed1"), To: s.Hex("#13c2c2"), Angle: 90,
		}
		gradRow := ui.Row().Style(s.Gap(ui.Untrack(c.Theme).Space(4)), s.Align(s.Center))
		gradRow.Children(func() {
			ant.ProgressCircle(68, ant.ProgressStrokeGradient(gradient))
			gc := ui.Column().Style(s.Grow(1), s.Gap(ui.Untrack(c.Theme).Space(2)))
			gc.Children(func() {
				ant.Progress(68, ant.ProgressStrokeGradient(gradient)).Style(s.Width(s.Fill))
				ui.Text("线形 / 圆环共用同一组渐变色").Style(
					s.FontSize(12), s.TextColor(s.Palette.TextMuted),
				)
			})
		})
		ui.Text("自定义尺寸：ProgressSizeDIP / ProgressSizePairDIP").Style(
			s.FontSize(12), s.TextColor(s.Palette.TextMuted),
		)
		custom := ui.Row().Style(s.Gap(ui.Untrack(c.Theme).Space(4)), s.Align(s.Center))
		custom.Children(func() {
			ant.ProgressCircle(64, ant.ProgressSizeDIP(96))
			cc := ui.Column().Style(s.Grow(1), s.Gap(ui.Untrack(c.Theme).Space(2)))
			cc.Children(func() {
				ant.Progress(56, ant.ProgressSizePairDIP(220, 12))
				ant.Progress(60, ant.ProgressSteps(6), ant.ProgressSizeDIP(12))
			})
		})
	})
}

// /sample

// sample:spin
func SpinDemo() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4)))
	col.Children(func() {
		ant.Spinner(ant.SpinnerCenter(), ant.SpinnerTip("加载中…"))
		// 容器显式居中：SpinnerCenter 让图标+文字在容器内水平居中，
		// Box.Center() 补垂直居中（此前内容顶置在容器上缘）。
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
	row := ui.Row().Style(s.Gap(ui.Untrack(c.Theme).Space(3)), s.Align(s.Center), s.Wrap(true))
	removed := ui.NewSignal(false)
	// 只放一个最基本的 Tooltip：长文案换行与自定义底色各有专属示例
	// （「长文提示」「彩色提示」），混在这里会让本示例焦点从 Popconfirm 偏移。
	row.Children(func() {
		ant.Tooltip("删除后不可恢复", func() {
			ant.Button("悬停提示")
		})
		ant.Popconfirm("确定删除这一项？", func() ui.Element {
			return ant.Button("删除", ant.Danger())
		},
			ant.PopconfirmOnConfirm(func() { removed.Set(true) }),
			ant.PopconfirmOnTriggerClick(func() { c.Announce("已点击删除按钮") }),
			ant.PopconfirmTitle("删除确认"), ant.PopconfirmDanger())
		ui.Show(removed, func() {
			ant.Tag("已删除", ant.TagError())
		})
	})
}

// /sample

// sample:drawer
func DrawerDemo() {
	c := ui.Current()
	host := ui.Column().Style(s.Width(s.Fill))
	open := ui.NewSignal(false)
	host.Children(func() {
		row := ui.Row().Style(s.Gap(ui.Untrack(c.Theme).Space(2)))
		row.Children(func() {
			ant.Button("打开抽屉", ant.Primary(), ant.OnClick(func() { open.Set(true) }))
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
	open := ui.NewSignal(false)
	host.Children(func() {
		ant.Popover(func() {
			ant.Button("显示气泡", ant.OnClick(func() { open.Set(true) }))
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
	host := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(3)))
	chosen := ui.NewSignal("")
	host.Children(func() {
		// 右键（或菜单键）目标行：铺满宽度，整行都可触发。
		ant.ContextMenu(func() {
			box := ui.Box().Style(s.Width(s.Fill), s.Padding(c.Theme().Space(3)), s.Radius(c.Theme().Radius), s.Background(s.Palette.
				SurfaceHover))
			box.Children(func() { ui.Text("右键这一行打开菜单") })
		}, []ant.ContextMenuItem{
			{ID: "rename", Label: "重命名"},
			{ID: "delete", Label: "删除", Danger: true},
		}, ant.ContextMenuOnSelect(func(id string) { chosen.Set(id) }))
		ui.Dynamic(func() {
			if id := chosen.Get(); id != "" {
				ant.Tag("菜单选择："+id, ant.TagPrimary())
			}
		})
	})
}

// /sample

// sample:guide
func GuideDemo() {
	c := ui.Current()
	host := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(3)))
	open := ui.NewSignal(false)
	step := ui.NewSignal(0)
	notice := ui.NewSignal(false)
	acted := ui.NewSignal(false)
	host.Children(func() {
		row := ui.Row().Style(s.Gap(ui.Untrack(c.Theme).Space(2)))
		row.Children(func() {
			ant.Button("开始引导", ant.Primary(), ant.OnClick(func() { open.Set(true) }))
			ant.Button("显示通知", ant.OnClick(func() { notice.Set(true) }))
		})
		ant.Watermark("内部资料", func() {
			// 固定高度宿主：水印按宿主矩形平铺，只包一行文字时面积太小、
			// 看不出「平铺」效果（22px 高只能落一行字）。
			host := ui.Column().Style(s.Width(s.Fill), s.Height(c.Theme().Space(20)), s.Padding(c.Theme().Space(2)))
			host.Children(func() {
				ant.Paragraph("这段文字上会平铺半透明水印，且不拦截输入。")
			})
		})
		ant.Tour(open, []ant.TourStep{
			{Title: "欢迎", Description: "这是漫游引导的第一步。"},
			{Title: "继续", Description: "点「下一步」继续。"},
		}, ant.TourCurrent(step))
		// 通知卡片支持定时自动关闭、showProgress 倒计时条与底部操作按钮。
		ant.Notification(notice, "部署完成", ant.NotificationDescription("v0.3.0 已上线"),
			ant.NotificationDuration(5*time.Second),
			ant.NotificationPauseOnHover(true),
			ant.NotificationShowProgress(),
			ant.NotificationAction("知道了", func() { acted.Set(true) }))
		ui.Dynamic(func() {
			if acted.Get() {
				ant.Tag("通知操作已触发", ant.TagSuccess())
			}
		})
	})
}

// /sample

// sample:notificationtype
func NotificationTypeDemo() {
	c := ui.Current()
	host := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(3)))
	open := ui.NewSignal(false)
	kind := ui.NewSignal(ant.StatusSuccess)
	stacked := ui.NewSignal(true)
	var listed [4]*ui.Signal[bool]
	for i := range listed {
		listed[i] = ui.NewSignal(false)
	}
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
		row := ui.Row().Style(s.Gap(ui.Untrack(c.Theme).Space(2)), s.Wrap(true))
		row.Children(func() {
			for _, k := range kinds {
				ant.Button(titles[k], ant.OnClick(func() {
					kind.Set(k)
					open.Set(true)
				}))
			}
		})
		stackRow := ui.Row().Style(s.Gap(ui.Untrack(c.Theme).Space(2)), s.Wrap(true))
		stackRow.Children(func() {
			ant.Button("显示 4 条通知", ant.OnClick(func() {
				for i := range listed {
					listed[i].Set(true)
				}
			}))
			ant.Button("关闭全部", ant.OnClick(func() {
				for i := range listed {
					listed[i].Set(false)
				}
			}))
			ant.Button("关闭堆叠", ant.OnClick(func() { stacked.Set(false) }))
			ant.Button("恢复阈值 2", ant.OnClick(func() { stacked.Set(true) }))
		})
		// Notification 的标题与类型是创建时的静态参数：按当前类型重建通知卡片。
		ui.Dynamic(func() {
			k := kind.Get()
			ant.Notification(open, titles[k], ant.NotificationDescription("点击上方不同按钮查看图标与色调变化。"),
				ant.NotificationType(k))
		})
		// 多条常驻通知演示列表级 stack 配置：threshold=2 时折叠只露最新两条，
		// 悬停展开全部；stack=false 后无论指针在哪都保持线性全宽。
		for i := range listed {
			ui.Dynamic(func() {
				opts := []ant.NotificationOption{
					ant.NotificationDescription("列表级堆叠配置（threshold=2）"),
					ant.NotificationDuration(0),
					ant.NotificationStackThreshold(2),
				}
				if stacked.Get() {
					opts = append(opts, ant.NotificationStack(true))
				} else {
					opts = append(opts, ant.NotificationStack(false))
				}
				ant.Notification(listed[i], fmt.Sprintf("列表通知 %d", i+1), opts...)
			})
		}
	})
}

// /sample

// sample:confirm
func ConfirmDemo() {
	c := ui.Current()
	host := ui.Column().Style(s.Width(s.Fill))
	open := ui.NewSignal(false)
	result := ui.NewSignal("")
	host.Children(func() {
		row := ui.Row().Style(s.Gap(ui.Untrack(c.Theme).Space(2)))
		row.Children(func() {
			ant.Button("删除项目", ant.Danger(), ant.OnClick(func() { open.Set(true) }))
			ui.Dynamic(func() {
				if r := result.Get(); r != "" {
					ant.Tag(r)
				}
			})
		})
		ant.Confirm(open, "删除项目", ant.ConfirmContent("此操作不可撤销，是否继续？"),
			ant.ConfirmDanger(), ant.ModalOnOk(func() { result.Set("已删除") }))
		ui.Dynamic(func() {
			if r := result.Get(); r != "" {
				ant.Alert(r, ant.AlertType(ant.StatusSuccess))
			}
		})
	})
}

// /sample

// sample:progressstatus
func ProgressStatusDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(3)))
	col.Children(func() {
		ant.Progress(45).Style(s.Width(s.Fill))
		ant.Progress(60, ant.ProgressSteps(7))
		ant.Progress(100, ant.ProgressStatus(ant.StatusSuccess)).Style(s.Width(s.Fill))
		ant.Progress(68, ant.ProgressStatus(ant.StatusError)).Style(s.Width(s.Fill))
		row := ui.Row().Style(s.Gap(ui.Untrack(c.Theme).Space(4)), s.Align(s.Center))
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
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(3)))
	hidden := ui.NewSignal(false)
	col.Children(func() {
		ui.Show(hidden, func() {
			ui.Text("提示已关闭").Style(s.TextColor(s.Palette.TextMuted))
		}, func() {
			ant.Alert("部署已完成",
				ant.AlertType(ant.StatusSuccess),
				ant.AlertDescription("v0.3.0 已上线到生产环境，回滚请使用上一版本号。"),
				ant.AlertClosable(), ant.AlertOnClose(func() {
					// 等 Alert 自己的 300ms 退场（高度/透明度/上下内边距）播完，
					// 再换成关闭后的占位文案；立即 Set 会从外层把退场截断。
					c.After(300*time.Millisecond, func() { hidden.Set(true) })
				}),
			)
		})
	})
}

// /sample

// sample:alerttypes
func AlertTypesDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(2)))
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
	col := ui.Column().Style(s.Gap(ui.Untrack(c.Theme).Space(2)))
	open := ui.NewSignal(false)
	col.Children(func() {
		ant.Button("打开对话框", ant.Primary(), ant.OnClick(func() { open.Set(true) }))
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
	narrow := ui.NewSignal(false)
	wide := ui.NewSignal(false)
	col.Children(func() {
		row := ui.Row().Style(s.Gap(ui.Untrack(c.Theme).Space(2)))
		row.Children(func() {
			ant.Button("窄抽屉（55）", ant.Primary(), ant.OnClick(func() { narrow.Set(true) }))
			ant.Button("默认宽度", ant.OnClick(func() { wide.Set(true) }))
		})
		// DrawerWidth 以间距单位计：55 单位（220px）的窄抽屉；20 单位（80px）连
		// 标题一行都放不下，不是合理示例。不传则取默认宽度（约 378px）。
		ant.Drawer(narrow, "窄抽屉", func() {
			ui.Text("DrawerWidth(55)：约 220px，适合放筛选条件或简要信息。").Style(s.TextColor(s.Palette.Text))
		}, ant.DrawerWidth(55))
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
	open := ui.NewSignal(false)
	col.Children(func() {
		row := ui.Row()
		row.Children(func() {
			ant.Button("打开无关闭按钮抽屉", ant.Primary(), ant.OnClick(func() { open.Set(true) }))
		})
		ant.Drawer(open, "设置", func() {
			ui.Text("DrawerClosable(false)：关闭按钮已隐藏，仍可按 Esc 或点遮罩关闭。").Style(s.TextColor(s.Palette.Text))
		}, ant.DrawerClosable(false))
	})
}

// /sample

// sample:tourtexts
func TourTextsDemo() {
	// FillWidth + AlignItems(Start)：按钮保持自然宽度，同时与同页其它示例
	// 共用左对齐基准（否则这一卡居中、隔壁左对齐，整页左基线跳动）。
	col := ui.Column().Style(s.Width(s.Fill), s.Align(s.Start))
	open := ui.NewSignal(false)
	step := ui.NewSignal(0)
	col.Children(func() {
		ant.Button("开始引导", ant.Primary(), ant.OnClick(func() { open.Set(true) }))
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
	open := ui.NewSignal(false)
	col.Children(func() {
		ant.Button("打开提示框", ant.Primary(), ant.OnClick(func() { open.Set(true) }))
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
		row := ui.Row().Style(s.Gap(ui.Untrack(c.Theme).Space(2)))
		row.Children(func() {
			// 类型标签用中文、尺寸与同页首个示例一致（都取默认 32px）。
			for _, k := range types {
				kk := k
				ant.Button(kk.label, ant.OnClick(func() {
					ant.Message("这是一条"+kk.label+"提示", ant.MessageType(kk.status))
				}))
			}
		})
	})
}

// /sample

// sample:notifydur
func NotifyDurDemo() {
	// FillWidth + AlignItems(Start)：与同页其它示例的左对齐基准一致
	// （只 FillWidth 会被 Column 的交叉轴拉伸，把按钮拉满整卡）。
	col := ui.Column().Style(s.Width(s.Fill), s.Align(s.Start))
	col.Children(func() {
		ant.Button("短时通知", ant.Size(ant.Small), ant.OnClick(func() {
			ant.Notify("已保存", ant.NotifyDescription("两秒后自动消失。"), ant.NotifyDuration(2*time.Second))
		}))
	})
}

// /sample

// sample:tooltiplong
func TooltipLongDemo() {
	c := ui.Current()
	row := ui.Row().Style(s.Gap(ui.Untrack(c.Theme).Space(3)), s.Align(s.Center))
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
	t := ui.Untrack(c.Theme)
	// 与「加载中」的矮容器拉开差异：这里是一块占满预览区大半高度的面板，
	// 模拟整块内容区（表格 / 列表）加载时的居中加载态。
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
	col := ui.Column().Style(s.Gap(ui.Untrack(c.Theme).Space(1)))
	open := ui.NewSignal(false)
	last := ui.NewSignal("尚未操作")
	col.Children(func() {
		ant.Button("打开", ant.Primary(), ant.OnClick(func() { open.Set(true) }))
		ui.Text(last).Style(s.TextColor(s.Palette.TextMuted))
		ant.Modal(open, "确认操作", func() {
			ui.Text("点击后观察下方状态。").Style(s.TextColor(s.Palette.Text))
		},
			ant.ModalOnOk(func() { last.Set("已确认") }),
			ant.ModalOnCancel(func() { last.Set("已取消") }),
		)
	})
}

// /sample

// sample:progresshidetext
func ProgressShowTextDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(2)))
	col.Children(func() {
		ant.Progress(62, ant.ProgressShowText(false)).Style(s.Width(s.Fill))
	})
}

// /sample

// sample:tooltipcolor
func TooltipColorDemo() {
	c := ui.Current()
	row := ui.Row().Style(s.Gap(ui.Untrack(c.Theme).Space(3)), s.Align(s.Center))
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
	row := ui.Row().Style(s.Gap(ui.Untrack(c.Theme).Space(4)), s.Align(s.Center))
	row.Children(func() {
		ant.ProgressCircle(72, ant.ProgressShowText(false))
		ant.ProgressCircle(72)
	})
}

// /sample

// sample:alertnoicon
func AlertNoIconDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(2)))
	col.Children(func() {
		ant.Alert("本周五 18:00 系统维护", ant.AlertShowIcon(false))
		ant.Alert("密码将在 7 天后过期", ant.AlertType(ant.StatusWarning), ant.AlertShowIcon(false))
	})
}

// /sample

// sample:alertnoiconclose
func AlertNoIconCloseDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill))
	hidden := ui.NewSignal(false)
	col.Children(func() {
		ui.Show(hidden, func() {
			ui.Text("提示已关闭").Style(s.TextColor(s.Palette.TextMuted))
		}, func() {
			ant.Alert("新版本可用",
				ant.AlertShowIcon(false),
				ant.AlertDescription("点击右侧关闭后不再提示。"),
				ant.AlertClosable(), ant.AlertOnClose(func() {
					c.After(300*time.Millisecond, func() { hidden.Set(true) })
				}),
			)
		})
	})
}

// /sample

// sample:notifytypes
func NotifyTypesDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill))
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
		row := ui.Row().Style(s.Gap(ui.Untrack(c.Theme).Space(2)))
		row.Children(func() {
			for _, k := range types {
				kk := k
				ant.Button(kk.label, ant.Size(ant.Small), ant.OnClick(func() {
					ant.Notify("任务状态", ant.NotifyDescription("当前类型："+kk.label), ant.NotifyType(kk.status))
				}))
			}
		})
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
	open := ui.NewSignal(false)
	host.Children(func() {
		ant.Popover(func() {
			ant.Button("查看负责人", ant.Primary(), ant.OnClick(func() { open.Set(true) }))
		}, open, func() {
			body := ui.Column().Style(s.Gap(c.Theme().Space(2)))
			body.Children(func() {
				row := ui.Row().Style(s.Gap(ui.Untrack(c.Theme).Space(2)), s.Align(s.Center))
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
	step := ui.NewSignal(0)
	col.Children(func() {
		// 两个按钮横排：与同页其它示例的左对齐行一致，上下堆叠会让这一卡显得散。
		row := ui.Row().Style(s.Gap(ui.Untrack(c.Theme).Space(2)))
		row.Children(func() {
			// 相同 key 的提示就地更新（上传进度），完成后用 MessageDismiss 按 key 关闭。
			ant.Button("推进上传状态", ant.OnClick(func() {
				switch step.Peek() {
				case 0:
					step.Set(1)
					ant.Message("上传中…", ant.MessageKey("upload"), ant.MessageDuration(-1))
				case 1:
					step.Set(2)
					ant.Message("上传完成", ant.MessageKey("upload"), ant.MessageType(ant.StatusSuccess))
				default:
					step.Set(0)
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
	n := ui.NewSignal(0)
	col.Children(func() {
		ant.Button("刷新同步状态", ant.OnClick(func() {
			n.Update(func(v int) int { return v + 1 })
			ant.Notify("同步状态", ant.NotifyDescription(fmt.Sprintf("已刷新 %d 次", n.Peek())), ant.NotifyKey("sync"))
		}))
	})
}

// /sample

// sample:floattype
func FloatTypeDemo() {
	// FloatInline 让两枚按钮在演示区域内并排显示；实际应用去掉它即为窗口右下角的固定定位。
	c := ui.Current()
	row := ui.Row().Style(s.Gap(ui.Untrack(c.Theme).Space(4)), s.Align(s.Center))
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
