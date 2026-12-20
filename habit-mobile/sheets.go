package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
)

// 底部编辑面板：打卡记录（数值 + 时间 + 备注）与提醒规则（每天 / 每周 / 每月）。

func sheetHandle(tok *antmobile.MobileToken) ui.Element {
	row := ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Shrink(0))
	row.Children(func() {
		ui.Box().Style(s.Width(36), s.Height(4), s.Radius(2), s.Background(tok.Border))
	})
	return row
}

func fieldLabel(tok *antmobile.MobileToken, text string) ui.Element {
	return ui.Text(text).Style(s.FontSize(12), s.FontWeight(600), s.TextColor(tok.TextSecondary))
}

// fieldBlock 是「标签 + 控件」的表单块。
func fieldBlock(tok *antmobile.MobileToken, label string, control func()) ui.Element {
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(6))
	col.Children(func() {
		fieldLabel(tok, label)
		control()
	})
	return col
}

// checkinDateText 面板里显示的打卡日期文案（随 ciDate 信号动态更新）。
func (a *HabitApp) checkinDateText() string {
	date := dayStart(a.ciDate.Peek().In(a.loc))
	if sameDay(date, a.now()) {
		return "今天 · " + formatCN(date)
	}
	return "补记 · " + formatCN(date)
}

// checkinSheet 是「记录一次打卡」的底部面板。
func (a *HabitApp) checkinSheet(tok *antmobile.MobileToken) {
	dark := a.dark.Peek()
	antmobile.Popup(a.ciOpen, func() {
		th, ok := a.data.Theme(a.ciThemeID)
		if !ok {
			return
		}
		accent := themeAccent(dark, th)
		editing := a.ciEditID != ""
		title := "记录一次「" + th.Name + "」"
		if editing {
			title = "编辑「" + th.Name + "」打卡"
		}
		sheet := ui.Column().Style(
			s.Width(s.Fill),
			s.Padding(14, 16, 20, 16),
			s.Gap(12),
			s.Background(tok.Background),
			s.Radius(20, 20, 0, 0),
		)
		sheet.Children(func() {
			sheetHandle(tok)

			// 头部：主题徽标 + 标题 + 关闭。
			head := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10))
			head.Children(func() {
				themeAvatar(dark, th, 40)
				info := ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(2))
				info.Children(func() {
					ui.Text(title).Style(
						s.FontSize(18), s.FontWeight(700), s.TextColor(tok.Text), s.LineHeight(1.3),
					).Role(ui.RoleHeading)
					ui.Text(fmt.Sprintf("%s · 目标 %s %s", th.Desc, formatValue(th.Target), th.Unit)).Style(
						s.FontSize(12), s.TextColor(tok.TextSecondary), s.SingleLine(true),
					)
				})
				antmobile.Button("", antmobile.ButtonFill(antmobile.FillNone), antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonAriaLabel("关闭打卡面板"), antmobile.ButtonContent(func() {
					antmobile.Icon(antmobile.IconCloseOutline, antmobile.IconColor(tok.Weak), antmobile.IconSizeDIP(20))
				}), antmobile.ButtonOnClick(a.CloseCheckin))
			})

			antmobile.Divider("", antmobile.DividerMarginDIP(0))

			// 打卡时间：日期（动态文案）+ 时 / 分步进器。
			timeBlock := ui.Column().Style(s.Width(s.Fill), s.Gap(7))
			timeBlock.Children(func() {
				timeHead := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8))
				timeHead.Children(func() {
					fieldLabel(tok, "打卡时间")
					ui.Show(func() bool { return !sameDay(a.ciDate.Get(), a.now()) }, func() {
						antmobile.Button("改为今天", antmobile.ButtonFill(antmobile.FillNone), antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonAriaLabel("改为今天"), antmobile.ButtonOnClick(func() {
							a.ciDate.Set(dayStart(a.now()))
							a.ciErr.Set("")
						}))
					})
				})
				// 日期条：前一天 / 日期文案 / 后一天（不能移到未来）。整行随
				// ciDate 信号重建，保证「后一天」按钮的禁用态及时更新。
				ui.Dynamic(func() {
					_ = a.ciDate.Get()
					timeRow := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(2))
					timeRow.Children(func() {
						antmobile.Button("", antmobile.ButtonFill(antmobile.FillNone), antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonAriaLabel("前一天"), antmobile.ButtonContent(func() {
							antmobile.Icon(antmobile.IconLeftOutline, antmobile.IconColor(tok.Text), antmobile.IconSizeDIP(18))
						}), antmobile.ButtonOnClick(func() {
							a.shiftCheckinDate(-1)
						}))
						ui.Text(a.checkinDateText()).Style(
							s.Grow(1), s.Shrink(1), s.MinWidth(0),
							s.FontSize(14), s.FontWeight(600), s.TextColor(tok.Text),
							s.TextAlign(s.Center), s.SingleLine(true),
						)
						antmobile.Button("", antmobile.ButtonFill(antmobile.FillNone), antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonDisabled(!a.canShiftCheckinForward()), antmobile.ButtonAriaLabel("后一天"), antmobile.ButtonContent(func() {
							antmobile.Icon(antmobile.IconRightOutline, antmobile.IconColor(tok.Text), antmobile.IconSizeDIP(18))
						}), antmobile.ButtonOnClick(func() {
							a.shiftCheckinDate(1)
						}))
					})
				})
				clockRow := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6))
				clockRow.Children(func() {
					antmobile.Stepper(a.ciHour,
						antmobile.StepperRange(0, 23), antmobile.StepperStep(1),
						antmobile.StepperAriaLabel("打卡小时"),
						antmobile.StepperOnChange(func() { a.ciErr.Set("") }),
					)
					ui.Text("时").Style(s.FontSize(13), s.TextColor(tok.TextSecondary))
					antmobile.Stepper(a.ciMinute,
						antmobile.StepperRange(0, 59), antmobile.StepperStep(1),
						antmobile.StepperAriaLabel("打卡分钟"),
						antmobile.StepperOnChange(func() { a.ciErr.Set("") }),
					)
					ui.Text("分").Style(s.FontSize(13), s.TextColor(tok.TextSecondary))
				})
			})

			// 数值：大号当前值 + Stepper + 目标提示。
			valueBlock := ui.Column().Style(s.Width(s.Fill), s.Gap(7))
			valueBlock.Children(func() {
				valueHead := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8))
				valueHead.Children(func() {
					fieldLabel(tok, "本次数值")
					ui.Text(fmt.Sprintf("目标 %s %s", formatValue(th.Target), th.Unit)).Style(
						s.FontSize(11), s.TextColor(tok.TextSecondary),
					)
				})
				valueRow := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8))
				valueRow.Children(func() {
					ui.Text(func() string { return formatValue(a.ciValue.Get()) }).Style(
						s.FontSize(26), s.FontWeight(700), s.TextColor(accent), s.LineHeight(1.2),
					)
					ui.Text(th.Unit).Style(s.FontSize(13), s.TextColor(tok.TextSecondary), s.Padding(0, 0, 0, 4), s.AlignSelf(s.End))
					ui.Box().Style(s.Grow(1))
					antmobile.Stepper(a.ciValue,
						antmobile.StepperRange(0, 9999), antmobile.StepperStep(1),
						antmobile.StepperAriaLabel("打卡数值"),
						antmobile.StepperOnChange(func() { a.ciErr.Set("") }),
					)
				})
				ui.Text(func() string {
					cur := a.ciValue.Get()
					switch {
					case cur <= 0:
						return "数值需大于 0 才能保存"
					case cur >= th.Target:
						return fmt.Sprintf("已达到今天的 %s 目标", th.Name)
					default:
						return fmt.Sprintf("距离目标还差 %s %s", formatValue(th.Target-cur), th.Unit)
					}
				}).Style(s.FontSize(11), s.TextColor(tok.TextSecondary))
			})

			// 备注。
			noteBlock := ui.Column().Style(s.Width(s.Fill), s.Gap(6))
			noteBlock.Children(func() {
				fieldLabel(tok, "备注（可选）")
				antmobile.Input(a.ciNote,
					antmobile.InputPlaceholder("记下此刻的感受或收获"),
					antmobile.InputMaxLength(60),
					antmobile.InputAllowClear(true),
					antmobile.InputAriaLabel("打卡备注"),
				)
			})

			// 校验错误。
			ui.Show(func() bool { return a.ciErr.Get() != "" }, func() {
				errBox := ui.Row().Style(s.Width(s.Fill), s.Padding(8, 10), s.Radius(8), s.Background(tok.Danger.Alpha(0.1)), s.Align(s.Center), s.Gap(6))
				errBox.Children(func() {
					antmobile.Icon(antmobile.IconExclamationCircleFill, antmobile.IconColor(tok.Danger), antmobile.IconSizeDIP(15))
					ui.Text(func() string { return a.ciErr.Get() }).Style(s.FontSize(12), s.TextColor(tok.Danger))
				})
			})

			// 操作按钮。
			actions := ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Stretch), s.MarginTop(2))
			actions.Children(func() {
				cancel := antmobile.Button("取消", antmobile.ButtonFill(antmobile.FillOutline), antmobile.ButtonAriaLabel("取消打卡"), antmobile.ButtonOnClick(a.CloseCheckin))
				cancel.Style(s.Grow(1))
				saveText, saveAria := "保存打卡", "保存打卡"
				if editing {
					saveText, saveAria = "保存修改", "保存修改"
				}
				save := antmobile.Button(saveText, antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonAriaLabel(saveAria), antmobile.ButtonOnClick(a.SaveCheckin))
				save.Style(s.Grow(1))
			})
			antmobile.SafeArea(antmobile.SafeAreaBottom)
		})
	},
		antmobile.PopupPositionOf(antmobile.PopupBottom),
		antmobile.PopupCloseOnMaskClick(true),
	)
}

// reminderSheet 是「添加 / 编辑提醒」的底部面板。
func (a *HabitApp) reminderSheet(tok *antmobile.MobileToken) {
	dark := a.dark.Peek()
	antmobile.Popup(a.remOpen, func() {
		th, ok := a.data.Theme(a.remThemeID)
		if !ok {
			return
		}
		accent := themeAccent(dark, th)
		editing := a.remEditID != ""
		title := "添加提醒"
		if editing {
			title = "编辑提醒"
		}
		sheet := ui.Column().Style(
			s.Width(s.Fill),
			s.Padding(14, 16, 20, 16),
			s.Gap(11),
			s.Background(tok.Background),
			s.Radius(20, 20, 0, 0),
		)
		sheet.Children(func() {
			sheetHandle(tok)

			head := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10))
			head.Children(func() {
				themeAvatar(dark, th, 40)
				info := ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(2))
				info.Children(func() {
					ui.Text(title+" · "+th.Name).Style(
						s.FontSize(18), s.FontWeight(700), s.TextColor(tok.Text), s.LineHeight(1.3),
					).Role(ui.RoleHeading)
					ui.Text(fmt.Sprintf("目标 %s %s · 到点提醒你打卡", formatValue(th.Target), th.Unit)).Style(
						s.FontSize(12), s.TextColor(tok.TextSecondary), s.SingleLine(true),
					)
				})
				antmobile.Button("", antmobile.ButtonFill(antmobile.FillNone), antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonAriaLabel("关闭提醒面板"), antmobile.ButtonContent(func() {
					antmobile.Icon(antmobile.IconCloseOutline, antmobile.IconColor(tok.Weak), antmobile.IconSizeDIP(20))
				}), antmobile.ButtonOnClick(a.CloseReminder))
			})

			antmobile.Divider("", antmobile.DividerMarginDIP(0))

			// 重复方式：每天 / 每周 / 每月。
			kindBlock := ui.Column().Style(s.Width(s.Fill), s.Gap(6))
			kindBlock.Children(func() {
				fieldLabel(tok, "重复方式")
				antmobile.Segmented(a.remKind, []string{"每天", "每周", "每月"},
					antmobile.SegmentedBlock(true),
					antmobile.SegmentedAriaLabel("提醒重复方式"),
				)
			})
			// 规则条件区随 remKind 信号重建。
			ui.Dynamic(func() {
				switch a.remKind.Get() {
				case 1:
					week := ui.Column().Style(s.Width(s.Fill), s.Gap(6))
					week.Children(func() {
						fieldLabel(tok, "每周几")
						antmobile.Selector(a.remWeekday, []string{"周一", "周二", "周三", "周四", "周五", "周六", "周日"},
							antmobile.SelectorColumns(4),
						)
					})
				case 2:
					day := ui.Column().Style(s.Width(s.Fill), s.Gap(6))
					day.Children(func() {
						fieldLabel(tok, "每月几号")
						row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8))
						row.Children(func() {
							antmobile.Stepper(a.remDay,
								antmobile.StepperRange(1, 31), antmobile.StepperStep(1),
								antmobile.StepperAriaLabel("每月几号"),
							)
							ui.Text("日").Style(s.FontSize(13), s.TextColor(tok.TextSecondary))
							ui.Text(func() string {
								if int(a.remDay.Get()) >= 29 {
									return "当月没有这一天时，在月末最后一天提醒"
								}
								return "在每月的这一天提醒"
							}).Style(s.FontSize(11), s.TextColor(tok.TextSecondary))
						})
					})
				}
			})

			// 提醒时间。
			clockBlock := ui.Column().Style(s.Width(s.Fill), s.Gap(6))
			clockBlock.Children(func() {
				fieldLabel(tok, "提醒时间")
				row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6))
				row.Children(func() {
					antmobile.Stepper(a.remHour,
						antmobile.StepperRange(0, 23), antmobile.StepperStep(1),
						antmobile.StepperAriaLabel("提醒小时"),
					)
					ui.Text("时").Style(s.FontSize(13), s.TextColor(tok.TextSecondary))
					antmobile.Stepper(a.remMinute,
						antmobile.StepperRange(0, 59), antmobile.StepperStep(1),
						antmobile.StepperAriaLabel("提醒分钟"),
					)
					ui.Text("分").Style(s.FontSize(13), s.TextColor(tok.TextSecondary))
				})
				ui.Text(func() string {
					return "将在「" + ReminderSummary(a.editorReminder()) + "」提醒你"
				}).Style(s.FontSize(11), s.TextColor(accent), s.SingleLine(true))
			})

			// 启用开关。
			onRow := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(10, 10), s.Radius(12), s.Background(tok.FillContent))
			onRow.Children(func() {
				info := ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(2))
				info.Children(func() {
					ui.Text("启用这条提醒").Style(s.FontSize(13), s.FontWeight(600), s.TextColor(tok.Text))
					ui.Text("暂停后保留规则，不会提醒").Style(s.FontSize(11), s.TextColor(tok.TextSecondary))
				})
				antmobile.Switch(a.remOn, antmobile.SwitchAriaLabel("启用这条提醒"))
			})

			// 发送测试提醒。
			testRow := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6))
			testRow.Children(func() {
				antmobile.Button("发送测试提醒", antmobile.ButtonFill(antmobile.FillNone), antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonAriaLabel("发送测试提醒"), antmobile.ButtonOnClick(func() {
					a.TestReminder(a.editorReminder())
				}))
				ui.Text("立即验证通知与提示条").Style(s.FontSize(11), s.TextColor(tok.TextSecondary))
			})

			actions := ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Stretch), s.MarginTop(2))
			actions.Children(func() {
				cancel := antmobile.Button("取消", antmobile.ButtonFill(antmobile.FillOutline), antmobile.ButtonAriaLabel("取消编辑提醒"), antmobile.ButtonOnClick(a.CloseReminder))
				cancel.Style(s.Grow(1))
				save := antmobile.Button("保存提醒", antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonAriaLabel("保存提醒"), antmobile.ButtonOnClick(a.SaveReminder))
				save.Style(s.Grow(1))
			})
			antmobile.SafeArea(antmobile.SafeAreaBottom)
		})
	},
		antmobile.PopupPositionOf(antmobile.PopupBottom),
		antmobile.PopupCloseOnMaskClick(true),
	)
}

// themeSheet 是「新建自定义主题」的底部面板：名称 / 说明 / 单位 / 目标 /
// 图标 Selector / 颜色圆点；头部徽标实时预览所选图标与颜色。
func (a *HabitApp) themeSheet(tok *antmobile.MobileToken) {
	dark := a.dark.Peek()
	antmobile.Popup(a.themeOpen, func() {
		sheet := ui.Column().Style(
			s.Width(s.Fill),
			s.Padding(14, 16, 20, 16),
			s.Gap(10),
			s.Background(tok.Background),
			s.Radius(20, 20, 0, 0),
		)
		sheet.Children(func() {
			sheetHandle(tok)

			head := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10))
			head.Children(func() {
				ui.Dynamic(func() {
					icon := themeIconChoices[clampInt(a.thIcon.Get(), 0, len(themeIconChoices)-1)]
					color := themeColorChoices[clampInt(a.thColor.Get(), 0, len(themeColorChoices)-1)]
					themeAvatar(dark, Theme{IconKey: icon.Key, ColorKey: color.Key}, 44)
				})
				ui.Dynamic(func() {
					title, subtitle := "新建主题", "选个喜欢的图标和颜色，实时预览"
					if a.thEditing.Get() {
						title, subtitle = "编辑主题", "修改后立即生效，记录与提醒保持不变"
					}
					info := ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(2))
					info.Children(func() {
						ui.Text(title).Style(
							s.FontSize(18), s.FontWeight(700), s.TextColor(tok.Text), s.LineHeight(1.3),
						).Role(ui.RoleHeading)
						ui.Text(subtitle).Style(
							s.FontSize(12), s.TextColor(tok.TextSecondary), s.SingleLine(true),
						)
					})
				})
				antmobile.Button("", antmobile.ButtonFill(antmobile.FillNone), antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonAriaLabel("关闭主题面板"), antmobile.ButtonContent(func() {
					antmobile.Icon(antmobile.IconCloseOutline, antmobile.IconColor(tok.Weak), antmobile.IconSizeDIP(20))
				}), antmobile.ButtonOnClick(a.CloseTheme))
			})
			antmobile.Divider("", antmobile.DividerMarginDIP(0))

			fieldBlock(tok, "主题名称", func() {
				antmobile.Input(a.thName,
					antmobile.InputPlaceholder("例如：练字"),
					antmobile.InputMaxLength(8),
					antmobile.InputAllowClear(true),
					antmobile.InputAriaLabel("输入主题名称"),
				)
			})
			fieldBlock(tok, "一句话说明（可选）", func() {
				antmobile.Input(a.thDesc,
					antmobile.InputPlaceholder("例如：每天练字 20 分钟"),
					antmobile.InputMaxLength(24),
					antmobile.InputAllowClear(true),
					antmobile.InputAriaLabel("输入主题说明"),
				)
			})

			// 指标单位 + 每日目标并排。
			unitTarget := ui.Row().Style(s.Width(s.Fill), s.Align(s.End), s.Gap(10))
			unitTarget.Children(func() {
				unitCol := ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(6))
				unitCol.Children(func() {
					fieldLabel(tok, "指标单位")
					antmobile.Input(a.thUnit,
						antmobile.InputPlaceholder("分钟 / 页 / 杯"),
						antmobile.InputMaxLength(4),
						antmobile.InputAllowClear(true),
						antmobile.InputAriaLabel("输入指标单位"),
					)
				})
				targetCol := ui.Column().Style(s.Shrink(0), s.Gap(6))
				targetCol.Children(func() {
					fieldLabel(tok, "每日目标")
					antmobile.Stepper(a.thTarget,
						antmobile.StepperRange(1, 9999), antmobile.StepperStep(1),
						antmobile.StepperAriaLabel("自定义主题每日目标"),
						antmobile.StepperOnChange(func() { a.thErr.Set("") }),
					)
				})
			})

			fieldBlock(tok, "主题图标", func() {
				labels := make([]string, len(themeIconChoices))
				for i, c := range themeIconChoices {
					labels[i] = c.Label
				}
				antmobile.Selector(a.thIcon, labels,
					antmobile.SelectorColumns(4),
					antmobile.SelectorOnChange(func(index int) { a.thErr.Set("") }),
				)
			})

			fieldBlock(tok, "主题颜色", func() {
				swatches := make([]antmobile.ColorSwatch, len(themeColorChoices))
				for i, col := range themeColorChoices {
					swatches[i] = antmobile.ColorSwatch{
						Color: accentColor(dark, col.Key),
						Label: "主题颜色：" + col.Label,
					}
				}
				antmobile.ColorSwatchPicker(a.thColor, swatches, antmobile.ColorSwatchOnChange(func(int) { a.thErr.Set("") }))
			})

			ui.Show(func() bool { return a.thErr.Get() != "" }, func() {
				errBox := ui.Row().Style(s.Width(s.Fill), s.Padding(8, 10), s.Radius(8), s.Background(tok.Danger.Alpha(0.1)), s.Align(s.Center), s.Gap(6))
				errBox.Children(func() {
					antmobile.Icon(antmobile.IconExclamationCircleFill, antmobile.IconColor(tok.Danger), antmobile.IconSizeDIP(15))
					ui.Text(func() string { return a.thErr.Get() }).Style(s.FontSize(12), s.TextColor(tok.Danger))
				})
			})

			actions := ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Stretch), s.MarginTop(2))
			actions.Children(func() {
				ui.Dynamic(func() {
					editing := a.thEditing.Get()
					cancelAria, primaryLabel := "取消新建主题", "创建主题"
					if editing {
						cancelAria, primaryLabel = "取消编辑主题", "保存修改"
					}
					cancel := antmobile.Button("取消", antmobile.ButtonFill(antmobile.FillOutline), antmobile.ButtonAriaLabel(cancelAria), antmobile.ButtonOnClick(a.CloseTheme))
					cancel.Style(s.Grow(1))
					save := antmobile.Button(primaryLabel, antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonAriaLabel(primaryLabel), antmobile.ButtonOnClick(a.SaveNewTheme))
					save.Style(s.Grow(1))
				})
			})
			antmobile.SafeArea(antmobile.SafeAreaBottom)
		})
	},
		antmobile.PopupPositionOf(antmobile.PopupBottom),
		antmobile.PopupCloseOnMaskClick(true),
	)
}
