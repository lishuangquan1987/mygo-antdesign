// Package feedback 提供反馈类控件的示例。
package feedback

import (
	_ "embed"
	"time"

	"github.com/egoist/mygo/ui"

	samples "github.com/lishuangquan1987/mygo-antdesign/samples"
	widgets "github.com/lishuangquan1987/mygo-antdesign/widgets"
)

//go:embed demo.go
var demoSrc string

// Demo 返回反馈控件的示例集合。
func Demo() samples.WidgetDemo {
	return samples.WidgetDemo{
		Name:     "反馈",
		Package:  "widgets",
		Category: samples.CatFeedback,
		Summary:  "Alert 提示条、Modal 模态框、Message 轻提示、Progress 进度条、Spin 加载中。",
		Samples: []samples.Sample{
			{
				Title:       "提示条",
				Description: "四种级别（信息/成功/警告/错误），淡底配色随主题派生。",
				Code:        samples.Extract(demoSrc, "alert"),
				View:        AlertDemo,
			},
			{
				Title:       "模态对话框",
				Description: "点击「打开」弹出确认框，确定 / 取消均有关闭反馈。",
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
				Description: "线形与环形进度条，百分比文本；环形演示默认 / 成功 / 异常三态。",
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
				Description: "AlertTypeOpt 切换成功 / 警告 / 错误提示。",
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
				Title:       "抽屉宽度",
				Description: "DrawerWidth 按间距单位控制抽屉宽度。",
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
				Description: "TourOkText / TourSkipText 自定义引导按钮文案。",
				Code:        samples.Extract(demoSrc, "tourtexts"),
				View:        TourTextsDemo,
				Page:        "Tour",
			},
			{
				Title:       "确认文案",
				Description: "PopconfirmTitle / OkText / CancelText 自定义气泡确认。",
				Code:        samples.Extract(demoSrc, "popconfirmtexts"),
				View:        PopconfirmTextsDemo,
				Page:        "Popconfirm",
			},
			{
				Title:       "加载中",
				Description: "Spin 旋转指示器 + 提示文字，可选容器内居中。",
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
				Title:       "抽屉",
				Description: "Drawer 从右侧滑入的面板，带遮罩、标题栏与滚动内容区。",
				Code:        samples.Extract(demoSrc, "drawer"),
				View:        DrawerDemo,
			},
			{
				Title:       "气泡与右键菜单",
				Description: "Popover 锚定气泡；ContextMenu 右键/菜单键弹出菜单。",
				Code:        samples.Extract(demoSrc, "popover"),
				View:        PopoverDemo,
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
				Description: "HideCancel 隐藏取消按钮，只保留确认。",
				Code:        samples.Extract(demoSrc, "modalonlyok"),
				View:        ModalOnlyOkDemo,
				Page:        "Modal",
			},
			{
				Title:       "轻提示类型",
				Description: "MessageType 切换成功/警告/错误样式。",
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
				Description: "TooltipMaxWidth 限制气泡宽度并自动换行。",
				Code:        samples.Extract(demoSrc, "tooltiplong"),
				View:        TooltipLongDemo,
				Page:        "Tooltip",
			},
			{
				Title:       "居中加载",
				Description: "SpinCenter + SpinTip 在容器内居中显示加载态。",
				Code:        samples.Extract(demoSrc, "spincenter"),
				View:        SpinCenterDemo,
				Page:        "Spin",
			},
			{
				Title:       "确认回调",
				Description: "OnOk / OnCancel 分别处理确认与取消。",
				Code:        samples.Extract(demoSrc, "modalcallbacks"),
				View:        ModalCallbacksDemo,
				Page:        "Modal",
			},
			{
				Title:       "隐藏百分比",
				Description: "ProgressHideText 只显示进度条不显示数字。",
				Code:        samples.Extract(demoSrc, "progresshidetext"),
				View:        ProgressHideTextDemo,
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
				Title:       "通知类型",
				Description: "NotifyType 切换成功/警告/错误样式。",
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
		},
	}
}

// sample:alert
func AlertDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(8)
	col.Children(func() {
		widgets.Alert(c, "信息提示", widgets.AlertTypeOpt(widgets.AlertInfo),
			widgets.AlertDescription("这是一条补充说明文字。"))
		widgets.Alert(c, "保存成功", widgets.AlertTypeOpt(widgets.AlertSuccess))
		widgets.Alert(c, "磁盘空间不足", widgets.AlertTypeOpt(widgets.AlertWarning))
		widgets.Alert(c, "网络连接失败", widgets.AlertTypeOpt(widgets.AlertError))
	})
}

// /sample

// sample:modal
func ModalDemo(c *ui.Context) {
	row := ui.Row(c).Gap(8).AlignItems(ui.Center)
	open := ui.Local(row, "ant.sample.modal.open", func() bool { return false })
	result := ui.Local(row, "ant.sample.modal.result", func() string { return "" })
	row.Children(func() {
		widgets.Button(c, "打开对话框", widgets.Primary(), widgets.OnClick(func() { *open = true }))
		if *result != "" {
			widgets.Tag(c, *result)
		}
		widgets.Modal(c, open, "确认操作",
			func() {
				widgets.Paragraph(c, "此操作不可撤销，是否继续？")
			},
			widgets.OnOk(func() { *result = "已确认" }),
			widgets.OnCancel(func() { *result = "已取消" }))
	})
}

// /sample

// sample:message
func MessageDemo(c *ui.Context) {
	// FillWidth：与同页「轻提示类型」示例同为左对齐基准（Row 内按钮不拉伸）。
	row := ui.Row(c).FillWidth().Gap(8).Wrap()
	row.Children(func() {
		widgets.Button(c, "普通消息", widgets.OnClick(func() {
			widgets.Message(c, "已保存")
		}))
		widgets.Button(c, "成功消息", widgets.OnClick(func() {
			widgets.Message(c, "操作成功", widgets.MessageType("success"))
		}))
		widgets.Button(c, "错误消息", widgets.OnClick(func() {
			widgets.Message(c, "操作失败", widgets.MessageType("error"), widgets.MessageDuration(6*time.Second))
		}))
		widgets.Button(c, "通知", widgets.OnClick(func() {
			widgets.Notify(c, "部署完成", "v0.3.1 已上线", widgets.NotifyAction("查看日志", func() {}))
		}))
	})
}

// /sample

// sample:progress
func ProgressDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(8)
	value := ui.Local(col, "ant.sample.progress.value", func() float64 { return 68 })
	col.Children(func() {
		widgets.ProgressLine(c, *value).FillWidth()
		widgets.Slider(c, value, 0, 100).FillWidth()
		widgets.ProgressLine(c, 100, widgets.ProgressHideText()).FillWidth()
		widgets.ProgressLine(c, 0).FillWidth()
		row := ui.Row(c).Gap(c.Theme().Space(4)).AlignItems(ui.Center)
		row.Children(func() {
			widgets.ProgressCircle(c, *value)
			widgets.ProgressCircle(c, 100, widgets.ProgressStatusOpt(widgets.ProgressSuccess))
			widgets.ProgressCircle(c, 30, widgets.ProgressStatusOpt(widgets.ProgressError))
		})
	})
}

// /sample

// sample:spin
func SpinDemo(c *ui.Context) {
	t := c.Theme()
	col := ui.Column(c).FillWidth().Gap(t.Space(4))
	col.Children(func() {
		widgets.Spin(c, widgets.SpinCenter(), widgets.SpinTip("加载中…"))
		// 容器显式居中：SpinCenter 让图标+文字在容器内水平居中，
		// Box.Center() 补垂直居中（此前内容顶置在容器上缘）。
		box := ui.Box(c).FillWidth().Height(t.Space(20)).
			Radius(t.Radius).Background(t.SurfaceHover).Center()
		box.Children(func() {
			widgets.Spin(c, widgets.SpinCenter(), widgets.SpinTip("正在保存"))
		})
	})
}

// /sample

// sample:overlay
func OverlayDemo(c *ui.Context) {
	t := c.Theme()
	row := ui.Row(c).Gap(t.Space(3)).AlignItems(ui.Center).Wrap()
	removed := ui.Local(row, "ant.sample.feedback.removed", func() bool { return false })
	row.Children(func() {
		widgets.Tooltip(c, "删除后不可恢复", func(c *ui.Context) {
			widgets.Button(c, "悬停提示")
		})
		widgets.Tooltip(c, "这是一段较长的提示文案，超过最大宽度后会自动换行展示。",
			func(c *ui.Context) {
				widgets.Button(c, "长文案提示")
			}, widgets.TooltipMaxWidth(160))
		widgets.Tooltip(c, "自定义底色", func(c *ui.Context) {
			widgets.Button(c, "主色气泡")
		}, widgets.TooltipColor(t.Accent))
		widgets.Popconfirm(c, func(c *ui.Context) ui.Element {
			return widgets.Button(c, "删除", widgets.Danger())
		}, "确定删除这一项？", func() { *removed = true },
			widgets.PopconfirmTitle("删除确认"))
		if *removed {
			widgets.Tag(c, "已删除", widgets.TagError())
		}
	})
}

// /sample

// sample:drawer
func DrawerDemo(c *ui.Context) {
	host := ui.Column(c).FillWidth()
	open := ui.Local(host, "ant.sample.feedback.drawer", func() bool { return false })
	host.Children(func() {
		row := ui.Row(c).Gap(8)
		row.Children(func() {
			widgets.Button(c, "打开抽屉", widgets.Primary(), widgets.OnClick(func() { *open = true }))
		})
		widgets.Drawer(c, open, "设置", func() {
			widgets.Paragraph(c, "抽屉内容：可以放任意控件。")
			widgets.Paragraph(c, "点遮罩、Esc 或右上角 ✕ 关闭。", widgets.Secondary())
		}, widgets.DrawerWidth(80))
	})
}

// /sample

// sample:popover
func PopoverDemo(c *ui.Context) {
	host := ui.Column(c).FillWidth().Gap(c.Theme().Space(3))
	open := ui.Local(host, "ant.sample.feedback.popover", func() bool { return false })
	chosen := ui.Local(host, "ant.sample.feedback.menu", func() string { return "" })
	host.Children(func() {
		widgets.Popover(c, func(c *ui.Context) {
			if widgets.Button(c, "显示气泡").Clicked() {
				*open = true
			}
		}, open, func() {
			widgets.Paragraph(c, "这是 Popover 的气泡内容。")
		})
		widgets.ContextMenu(c, func(c *ui.Context) {
			box := ui.Box(c).Padding(c.Theme().Space(3)).Radius(c.Theme().Radius).
				Background(c.Theme().SurfaceHover)
			box.Children(func() { ui.Text(c, "右键这一行打开菜单") })
		}, []widgets.ContextMenuItem{
			{ID: "rename", Label: "重命名"},
			{ID: "delete", Label: "删除", Danger: true},
		}, func(id string) { *chosen = id })
		if *chosen != "" {
			widgets.Tag(c, "菜单选择："+*chosen, widgets.TagPrimary())
		}
	})
}

// /sample

// sample:guide
func GuideDemo(c *ui.Context) {
	host := ui.Column(c).FillWidth().Gap(c.Theme().Space(3))
	open := ui.Local(host, "ant.sample.feedback.tour", func() bool { return false })
	step := ui.Local(host, "ant.sample.feedback.tour.step", func() int { return 0 })
	notice := ui.Local(host, "ant.sample.feedback.notice", func() bool { return false })
	host.Children(func() {
		row := ui.Row(c).Gap(c.Theme().Space(2))
		row.Children(func() {
			widgets.Button(c, "开始引导", widgets.Primary(), widgets.OnClick(func() { *open = true }))
			widgets.Button(c, "显示通知", widgets.OnClick(func() { *notice = true }))
		})
		widgets.Watermark(c, "内部资料", func() {
			// 固定高度宿主：水印按宿主矩形平铺，只包一行文字时面积太小、
			// 看不出「平铺」效果（22px 高只能落一行字）。
			host := ui.Column(c).FillWidth().Height(c.Theme().Space(20)).Padding(c.Theme().Space(2))
			host.Children(func() {
				widgets.Paragraph(c, "这段文字上会平铺半透明水印，且不拦截输入。")
			})
		})
		widgets.Tour(c, open, []widgets.TourStep{
			{Title: "欢迎", Description: "这是漫游引导的第一步。"},
			{Title: "继续", Description: "点「下一步」继续。"},
		}, step)
		widgets.Notification(c, notice, "部署完成", "v0.3.0 已上线")
	})
}

// /sample

// sample:notificationtype
func NotificationTypeDemo(c *ui.Context) {
	host := ui.Column(c).FillWidth().Gap(c.Theme().Space(3))
	open := ui.Local(host, "ant.sample.feedback.ntopen", func() bool { return false })
	kind := ui.Local(host, "ant.sample.feedback.ntkind", func() widgets.AlertType { return widgets.AlertSuccess })
	kinds := []widgets.AlertType{
		widgets.AlertSuccess, widgets.AlertInfo, widgets.AlertWarning, widgets.AlertError,
	}
	titles := map[widgets.AlertType]string{
		widgets.AlertSuccess: "部署完成",
		widgets.AlertInfo:    "有可用更新",
		widgets.AlertWarning: "磁盘空间不足",
		widgets.AlertError:   "构建失败",
	}
	host.Children(func() {
		row := ui.Row(c).Gap(c.Theme().Space(2)).Wrap()
		row.Children(func() {
			for _, k := range kinds {
				k := k
				widgets.Button(c, titles[k], widgets.OnClick(func() {
					*kind = k
					*open = true
				}))
			}
		})
		widgets.Notification(c, open, titles[*kind], "点击上方不同按钮查看图标与色调变化。",
			widgets.NotificationType(*kind))
	})
}

// /sample

// sample:confirm
func ConfirmDemo(c *ui.Context) {
	host := ui.Column(c).FillWidth()
	open := ui.Local(host, "ant.sample.feedback.confirmopen", func() bool { return false })
	result := ui.Local(host, "ant.sample.feedback.confirmresult", func() string { return "" })
	host.Children(func() {
		row := ui.Row(c).Gap(8)
		row.Children(func() {
			widgets.Button(c, "删除项目", widgets.Danger(), widgets.OnClick(func() { *open = true }))
			if *result != "" {
				widgets.Tag(c, *result)
			}
		})
		widgets.Confirm(c, open, "删除项目", "此操作不可撤销，是否继续？",
			widgets.OnOk(func() { *result = "已删除" }))
		if *result != "" {
			widgets.Alert(c, *result, widgets.AlertTypeOpt(widgets.AlertSuccess))
		}
	})
}

// /sample

// sample:progressstatus
func ProgressStatusDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(3))
	col.Children(func() {
		widgets.ProgressLine(c, 45, widgets.ProgressShowText()).FillWidth()
		widgets.ProgressLine(c, 100, widgets.ProgressShowText(), widgets.ProgressStatusOpt(widgets.ProgressSuccess)).FillWidth()
		widgets.ProgressLine(c, 68, widgets.ProgressShowText(), widgets.ProgressStatusOpt(widgets.ProgressError)).FillWidth()
		row := ui.Row(c).Gap(c.Theme().Space(4)).AlignItems(ui.Center)
		row.Children(func() {
			widgets.ProgressCircle(c, 68, widgets.ProgressShowText())
			widgets.ProgressCircle(c, 100, widgets.ProgressShowText(), widgets.ProgressStatusOpt(widgets.ProgressSuccess))
			widgets.ProgressCircle(c, 45, widgets.ProgressShowText(), widgets.ProgressStatusOpt(widgets.ProgressError))
		})
	})
}

// /sample

// sample:alertdesc
func AlertDescDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(3))
	hidden := ui.Local(col, "ant.sample.feedback.alerthidden", func() bool { return false })
	col.Children(func() {
		if *hidden {
			ui.Text(c, "提示已关闭").TextColor(c.Theme().TextMuted)
			return
		}
		widgets.Alert(c, "部署已完成",
			widgets.AlertTypeOpt(widgets.AlertSuccess),
			widgets.AlertDescription("v0.3.0 已上线到生产环境，回滚请使用上一版本号。"),
			widgets.AlertClosable(func() { *hidden = true }),
		)
	})
}

// /sample

// sample:alerttypes
func AlertTypesDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(2))
	col.Children(func() {
		widgets.Alert(c, "这是一条信息提示", widgets.AlertTypeOpt(widgets.AlertInfo))
		widgets.Alert(c, "操作成功", widgets.AlertTypeOpt(widgets.AlertSuccess))
		widgets.Alert(c, "注意网络抖动", widgets.AlertTypeOpt(widgets.AlertWarning))
		widgets.Alert(c, "提交失败，请重试", widgets.AlertTypeOpt(widgets.AlertError))
	})
}

// /sample

// sample:modaltexts
func ModalTextsDemo(c *ui.Context) {
	// 不 FillWidth：Column 会把直接子级的按钮横向拉满整卡。
	col := ui.Column(c).Gap(c.Theme().Space(2))
	open := ui.Local(col, "ant.sample.feedback.modaltexts", func() bool { return false })
	col.Children(func() {
		widgets.Button(c, "打开对话框", widgets.Primary(), widgets.OnClick(func() { *open = true }))
		widgets.Modal(c, open, "删除确认", func() {
			ui.Text(c, "删除后不可恢复，确定继续吗？").TextColor(c.Theme().Text)
		}, widgets.OkText("确定删除"), widgets.CancelText("再想想"))
	})
}

// /sample

// sample:drawerwidth
func DrawerWidthDemo(c *ui.Context) {
	// FillWidth + Row 包裹：与首个抽屉示例一致（按钮左对齐、自然宽度），
	// 否则 Column 直接子级按钮会被拉满整卡或整块居中。
	col := ui.Column(c).FillWidth()
	open := ui.Local(col, "ant.sample.feedback.drawerwidth", func() bool { return false })
	col.Children(func() {
		row := ui.Row(c)
		row.Children(func() {
			widgets.Button(c, "打开抽屉", widgets.Primary(), widgets.OnClick(func() { *open = true }))
		})
		widgets.Drawer(c, open, "详情", func() {
			ui.Text(c, "宽抽屉内容区").TextColor(c.Theme().Text)
		}, widgets.DrawerWidth(80))
	})
}

// /sample

// sample:drawerclose
func DrawerCloseDemo(c *ui.Context) {
	// FillWidth + Row 包裹：与首个抽屉示例一致（按钮左对齐、自然宽度）。
	col := ui.Column(c).FillWidth()
	open := ui.Local(col, "ant.sample.feedback.drawerclose", func() bool { return false })
	col.Children(func() {
		row := ui.Row(c)
		row.Children(func() {
			widgets.Button(c, "打开可关闭抽屉", widgets.Primary(), widgets.OnClick(func() { *open = true }))
		})
		widgets.Drawer(c, open, "设置", func() {
			ui.Text(c, "右上角带关闭按钮").TextColor(c.Theme().Text)
		}, widgets.DrawerClosable(true))
	})
}

// /sample

// sample:tourtexts
func TourTextsDemo(c *ui.Context) {
	// FillWidth + AlignItems(Start)：按钮保持自然宽度，同时与同页其它示例
	// 共用左对齐基准（否则这一卡居中、隔壁左对齐，整页左基线跳动）。
	col := ui.Column(c).FillWidth().AlignItems(ui.Start)
	open := ui.Local(col, "ant.sample.feedback.tourtexts", func() bool { return false })
	step := ui.Local(col, "ant.sample.feedback.tourstep", func() int { return 0 })
	col.Children(func() {
		widgets.Button(c, "开始引导", widgets.Primary(), widgets.OnClick(func() { *open = true }))
		widgets.Tour(c, open, []widgets.TourStep{
			{Title: "第一步", Description: "这是引导的第一步。"},
			{Title: "第二步", Description: "点「我知道了」结束。"},
		}, step, widgets.TourOkText("我知道了"), widgets.TourSkipText("跳过"))
	})
}

// /sample

// sample:popconfirmtexts
func PopconfirmTextsDemo(c *ui.Context) {
	// 不 FillWidth：触发按钮保持自然宽度，与其他 Popconfirm 示例一致。
	col := ui.Column(c)
	col.Children(func() {
		widgets.Popconfirm(c, func(c *ui.Context) ui.Element {
			return widgets.Button(c, "删除记录")
		}, "删除后不可恢复", func() {},
			widgets.PopconfirmTitle("确认删除？"),
			widgets.PopconfirmOkText("删除"),
			widgets.PopconfirmCancelText("取消"),
		)
	})
}

// /sample

// sample:modalonlyok
func ModalOnlyOkDemo(c *ui.Context) {
	// 不 FillWidth：Column 会把直接子级的按钮横向拉满整卡。
	col := ui.Column(c)
	open := ui.Local(col, "ant.sample.feedback.onlyok", func() bool { return false })
	col.Children(func() {
		widgets.Button(c, "打开提示框", widgets.Primary(), widgets.OnClick(func() { *open = true }))
		widgets.Modal(c, open, "提示", func() {
			ui.Text(c, "只有一个确认按钮。").TextColor(c.Theme().Text)
		}, widgets.HideCancel(), widgets.OkText("知道了"))
	})
}

// /sample

// sample:msgtypes
func MsgTypesDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	kind := ui.Local(col, "ant.sample.feedback.msgkind", func() string { return "" })
	show := ui.Local(col, "ant.sample.feedback.msgshow", func() bool { return false })
	col.Children(func() {
		row := ui.Row(c).Gap(c.Theme().Space(2))
		row.Children(func() {
			// 类型标签用中文、尺寸与同页首个示例一致（都取默认 32px）。
			for _, k := range []struct{ typ, label string }{
				{"success", "成功"},
				{"warning", "警告"},
				{"error", "错误"},
			} {
				kk := k
				if widgets.Button(c, kk.label).Clicked() {
					*kind, *show = kk.typ, true
				}
			}
		})
		if *show {
			widgets.Message(c, "这是一条 "+*kind+" 提示", widgets.MessageType(*kind))
			*show = false
		}
	})
}

// /sample

// sample:notifydur
func NotifyDurDemo(c *ui.Context) {
	// FillWidth + AlignItems(Start)：与同页其它示例的左对齐基准一致
	// （只 FillWidth 会被 Column 的交叉轴拉伸，把按钮拉满整卡）。
	col := ui.Column(c).FillWidth().AlignItems(ui.Start)
	show := ui.Local(col, "ant.sample.feedback.notifydur", func() bool { return false })
	col.Children(func() {
		if widgets.Button(c, "短时通知", widgets.Size(widgets.Small)).Clicked() {
			*show = true
		}
		if *show {
			widgets.Notify(c, "已保存", "两秒后自动消失。", widgets.NotifyDuration(2*time.Second))
			*show = false
		}
	})
}

// /sample

// sample:tooltiplong
func TooltipLongDemo(c *ui.Context) {
	row := ui.Row(c).Gap(c.Theme().Space(3)).AlignItems(ui.Center)
	row.Children(func() {
		widgets.Tooltip(c, "这是一段较长的提示文案，超过最大宽度后会自动换行显示，避免气泡变得过宽遮挡内容。",
			func(c *ui.Context) { widgets.Button(c, "悬停查看", widgets.Size(widgets.Small)) },
			widgets.TooltipMaxWidth(48))
	})
}

// /sample

// sample:spincenter
func SpinCenterDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Height(c.Theme().Space(30)).
		AlignItems(ui.Center).Justify(ui.Center)
	col.Children(func() {
		widgets.Spin(c, widgets.SpinCenter(), widgets.SpinTip("加载中…"))
	})
}

// /sample

// sample:modalcallbacks
func ModalCallbacksDemo(c *ui.Context) {
	// 不 FillWidth：Column 会把直接子级的按钮横向拉满整卡。
	col := ui.Column(c).Gap(c.Theme().Space(1))
	open := ui.Local(col, "ant.sample.feedback.mcb", func() bool { return false })
	last := ui.Local(col, "ant.sample.feedback.mcb.last", func() string { return "尚未操作" })
	col.Children(func() {
		widgets.Button(c, "打开", widgets.Primary(), widgets.OnClick(func() { *open = true }))
		ui.Text(c, *last).TextColor(c.Theme().TextMuted)
		widgets.Modal(c, open, "确认操作", func() {
			ui.Text(c, "点击后观察下方状态。").TextColor(c.Theme().Text)
		},
			widgets.OnOk(func() { *last = "已确认" }),
			widgets.OnCancel(func() { *last = "已取消" }),
		)
	})
}

// /sample

// sample:progresshidetext
func ProgressHideTextDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(2))
	col.Children(func() {
		widgets.ProgressLine(c, 62, widgets.ProgressHideText()).FillWidth()
	})
}

// /sample

// sample:tooltipcolor
func TooltipColorDemo(c *ui.Context) {
	row := ui.Row(c).Gap(c.Theme().Space(3)).AlignItems(ui.Center)
	row.Children(func() {
		widgets.Tooltip(c, "自定义配色的提示", func(c *ui.Context) {
			widgets.Button(c, "彩色气泡", widgets.Size(widgets.Small))
		}, widgets.TooltipColor(c.Theme().Accent))
	})
}

// /sample

// sample:circlehidetext
func CircleHideTextDemo(c *ui.Context) {
	row := ui.Row(c).Gap(c.Theme().Space(4)).AlignItems(ui.Center)
	row.Children(func() {
		widgets.ProgressCircle(c, 72, widgets.ProgressHideText())
		widgets.ProgressCircle(c, 72, widgets.ProgressShowText())
	})
}

// /sample

// sample:alertnoicon
func AlertNoIconDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(2))
	col.Children(func() {
		widgets.Alert(c, "本周五 18:00 系统维护", widgets.AlertShowIcon(false))
		widgets.Alert(c, "密码将在 7 天后过期", widgets.AlertTypeOpt(widgets.AlertWarning), widgets.AlertShowIcon(false))
	})
}

// /sample

// sample:alertnoiconclose
func AlertNoIconCloseDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	hidden := ui.Local(col, "ant.sample.feedback.anic", func() bool { return false })
	col.Children(func() {
		if *hidden {
			ui.Text(c, "提示已关闭").TextColor(c.Theme().TextMuted)
			return
		}
		widgets.Alert(c, "新版本可用",
			widgets.AlertShowIcon(false),
			widgets.AlertDescription("点击右侧关闭后不再提示。"),
			widgets.AlertClosable(func() { *hidden = true }),
		)
	})
}

// /sample

// sample:notifytypes
func NotifyTypesDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	kind := ui.Local(col, "ant.sample.feedback.ntype", func() string { return "" })
	show := ui.Local(col, "ant.sample.feedback.nshow", func() bool { return false })
	col.Children(func() {
		row := ui.Row(c).Gap(c.Theme().Space(2))
		row.Children(func() {
			for _, k := range []string{"success", "warning", "error"} {
				kk := k
				if widgets.Button(c, kk, widgets.Size(widgets.Small)).Clicked() {
					*kind, *show = kk, true
				}
			}
		})
		if *show {
			widgets.Notify(c, "任务状态", "当前类型："+*kind, widgets.NotifyType(*kind))
			*show = false
		}
	})
}

// /sample

// sample:alertbanner
func AlertBannerDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(2))
	col.Children(func() {
		widgets.Alert(c, "系统将于 22:00 进行维护，预计 30 分钟", widgets.AlertBanner())
		widgets.Alert(c, "你的账号存在异地登录", widgets.AlertTypeOpt(widgets.AlertWarning), widgets.AlertBanner())
	})
}

// /sample

// sample:popoverrich
func PopoverRichDemo(c *ui.Context) {
	host := ui.Column(c).FillWidth()
	open := ui.Local(host, "ant.sample.feedback.poprich", func() bool { return false })
	host.Children(func() {
		widgets.Popover(c, func(c *ui.Context) {
			if widgets.Button(c, "查看负责人", widgets.Primary()).Clicked() {
				*open = true
			}
		}, open, func() {
			body := ui.Column(c).Gap(c.Theme().Space(2))
			body.Children(func() {
				row := ui.Row(c).Gap(c.Theme().Space(2)).AlignItems(ui.Center)
				row.Children(func() {
					widgets.Avatar(c, "李双全")
					col := ui.Column(c)
					col.Children(func() {
						ui.Text(c, "李双全").TextColor(c.Theme().Text).FontWeight(600)
						ui.Text(c, "平台研发 · 负责人").TextColor(c.Theme().TextMuted)
					})
				})
				widgets.Paragraph(c, "负责本项目的前端与控件库维护。", widgets.Secondary())
				widgets.Button(c, "发消息", widgets.Size(widgets.Small), widgets.Primary())
			})
		})
	})
}

// /sample
