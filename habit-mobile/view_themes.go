package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
)

// themesPage 是「主题」页签：每个主题的提醒管理 + 数据管理。
func (a *HabitApp) themesPage(tok *antmobile.MobileToken) {
	_ = a.dataRev.Get()
	dark := a.dark.Peek()
	today := dayStart(a.now())
	themes := a.data.TodayThemes(today)
	enabled := 0
	for _, r := range a.data.Reminders {
		if r.Enabled {
			enabled++
		}
	}

	page := pageColumn()
	page.Children(func() {
		a.noticeView(tok)

		antmobile.SectionHeader("主题与提醒", antmobile.SectionHeaderSubtitle(
			fmt.Sprintf("%d 个主题 · %d 条提醒已开启 · 到点提醒你打卡", len(themes), enabled)))

		createRow := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(0, 2))
		createRow.Children(func() {
			ui.Text(fmt.Sprintf("内置 6 个主题 · 自定义 %d / %d 个", len(a.data.CustomThemes), maxCustomThemes)).Style(
				s.FontSize(12), s.TextColor(tok.TextSecondary),
			)
			ui.Box().Style(s.Grow(1))
			antmobile.Button("＋ 新建主题", antmobile.ButtonFill(antmobile.FillNone), antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonAriaLabel("新建主题"), antmobile.ButtonOnClick(func() { a.OpenNewTheme() }))
		})
		a.systemPermissionCard(tok)

		for _, t := range themes {
			a.themeManageCard(tok, dark, t)
		}

		a.dataManageCard(tok)
	})
}

// themeManageCard 是一个主题的今日进度 + 提醒列表 + 添加提醒入口。
func (a *HabitApp) themeManageCard(tok *antmobile.MobileToken, dark bool, t TodayTheme) {
	th := t.Theme
	accent := themeAccent(dark, th)
	rems := a.data.RemindersForTheme(th.ID)
	_, isBuiltin := builtinTheme(th.ID)

	habitCard(func() {
		// 主题概览行。
		top := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10))
		top.Children(func() {
			themeAvatar(dark, th, 42)
			info := ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(2))
			info.Children(func() {
				nameRow := ui.Row().Style(s.Align(s.Center), s.Gap(6))
				nameRow.Children(func() {
					ui.Text(th.Name).Style(s.FontSize(16), s.FontWeight(700), s.TextColor(tok.Text), s.SingleLine(true))
					if !isBuiltin {
						antmobile.Tag("自定义", antmobile.TagAccent(accent, accent.Alpha(0.12)), antmobile.TagRound(true))
					}
					if t.Done {
						antmobile.Tag("今日已达标", antmobile.TagAccent(tok.Success, tok.Success.Alpha(0.14)), antmobile.TagRound(true))
					}
				})
				ui.Text(fmt.Sprintf("%s · 目标 %s %s", th.Desc, formatValue(th.Target), th.Unit)).Style(
					s.FontSize(11), s.TextColor(tok.TextSecondary), s.SingleLine(true),
				)
			})
			right := ui.Column().Style(s.Align(s.End), s.Gap(1), s.Shrink(0))
			right.Children(func() {
				ui.Text(fmt.Sprintf("%s / %s %s", formatValue(t.Sum), formatValue(th.Target), th.Unit)).Style(
					s.FontSize(12), s.FontWeight(600), s.TextColor(accent), s.SingleLine(true),
				)
				ui.Text(fmt.Sprintf("连续 %d 天", t.Streak)).Style(s.FontSize(11), s.TextColor(tok.TextSecondary), s.SingleLine(true))
			})
		})

		pct := ui.NewSignal(todayPercent(t.Progress))
		antmobile.ProgressBar(pct, antmobile.ProgressBarColor(accent))
		antmobile.Divider("", antmobile.DividerMarginDIP(0))

		// 提醒区标题 + 添加入口。
		remHead := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6))
		remHead.Children(func() {
			antmobile.Icon(antmobile.IconBellOutline, antmobile.IconColor(accent), antmobile.IconSizeDIP(16))
			ui.Text(fmt.Sprintf("提醒（%d）", len(rems))).Style(s.FontSize(13), s.FontWeight(700), s.TextColor(tok.Text))
			ui.Box().Style(s.Grow(1))
			antmobile.Button("＋ 添加提醒", antmobile.ButtonFill(antmobile.FillNone), antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonAriaLabel("添加提醒："+th.Name), antmobile.ButtonOnClick(func() { a.OpenNewReminder(th.ID) }))
		})

		if len(rems) == 0 {
			ui.Text("还没有提醒，添加一个，到点提醒你打卡。").Style(
				s.FontSize(12), s.TextColor(tok.TextSecondary), s.Padding(2, 2, 4, 2),
			)
		} else {
			needMonthHint := false
			for i, r := range rems {
				rr := r
				if i > 0 {
					antmobile.Divider("", antmobile.DividerMarginDIP(0))
				}
				if rr.Kind == ReminderMonthly && rr.Day >= 29 {
					needMonthHint = true
				}
				a.reminderRow(tok, accent, rr)
			}
			if needMonthHint {
				ui.Text("每月 29–31 日的提醒：当月没有该日时，会在月末最后一天提醒。").Style(
					s.FontSize(11), s.TextColor(tok.TextSecondary), s.Padding(2, 2, 4, 2),
				)
			}
		}
		if !isBuiltin {
			antmobile.Divider("", antmobile.DividerMarginDIP(0))
			customIdx := -1
			for i, c := range a.data.CustomThemes {
				if c.ID == th.ID {
					customIdx = i
					break
				}
			}
			foot := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(2))
			foot.Children(func() {
				antmobile.Button("编辑主题", antmobile.ButtonFill(antmobile.FillNone), antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonAriaLabel("编辑主题："+th.Name), antmobile.ButtonOnClick(func() { a.OpenEditTheme(th) }))
				antmobile.Button("上移", antmobile.ButtonFill(antmobile.FillNone), antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonDisabled(customIdx <= 0), antmobile.ButtonAriaLabel("上移主题："+th.Name), antmobile.ButtonOnClick(func() {
					a.MoveCustomTheme(th.ID, -1)
				}))
				antmobile.Button("下移", antmobile.ButtonFill(antmobile.FillNone), antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonDisabled(customIdx < 0 || customIdx >= len(a.data.CustomThemes)-1), antmobile.ButtonAriaLabel("下移主题："+th.Name), antmobile.ButtonOnClick(func() {
					a.MoveCustomTheme(th.ID, 1)
				}))
				ui.Box().Style(s.Grow(1))
				antmobile.Button("删除主题", antmobile.ButtonFill(antmobile.FillNone), antmobile.ButtonColor(antmobile.ColorDanger), antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonAriaLabel("删除主题："+th.Name), antmobile.ButtonOnClick(func() { a.askDeleteTheme(th) }))
			})
		}
	})
}

// reminderRow 是一条提醒：图标、摘要、启用开关、编辑与删除。
func (a *HabitApp) reminderRow(tok *antmobile.MobileToken, accent s.Color, r Reminder) {
	row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(4))
	row.Children(func() {
		icon := antmobile.IconBellOutline
		iconColor := accent
		state := "已开启"
		if next := ReminderNextLabel(r, a.now()); next != "" {
			state = "下次：" + next
		}
		if !r.Enabled {
			icon = antmobile.IconBellMuteOutline
			iconColor = tok.Weak
			state = "已暂停"
		}
		iconBox := ui.Box().Style(s.Width(26), s.Height(34), s.Align(s.Center), s.Justify(s.Center), s.Shrink(0))
		iconBox.Children(func() {
			antmobile.Icon(icon, antmobile.IconColor(iconColor), antmobile.IconSizeDIP(18))
		})
		info := ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(1))
		info.Children(func() {
			ui.Text(ReminderSummary(r)).Style(
				s.FontSize(13), s.FontWeight(600), s.TextColor(tok.Text), s.SingleLine(true),
			)
			ui.Text(state).Style(s.FontSize(11), s.TextColor(tok.TextSecondary), s.SingleLine(true))
		})

		on := ui.NewSignal(r.Enabled)
		antmobile.Switch(on,
			antmobile.SwitchAriaLabel("提醒开关："+ReminderSummary(r)),
			antmobile.SwitchOnChange(func() {
				a.ToggleReminder(r.ID, on.Peek())
			}),
		)
		antmobile.Button("编辑", antmobile.ButtonFill(antmobile.FillNone), antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonAriaLabel("编辑提醒："+ReminderSummary(r)), antmobile.ButtonOnClick(func() { a.OpenEditReminder(r) }))
		antmobile.Button("", antmobile.ButtonFill(antmobile.FillNone), antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonAriaLabel("删除提醒："+ReminderSummary(r)), antmobile.ButtonContent(func() {
			antmobile.Icon(antmobile.IconDeleteOutline, antmobile.IconColor(tok.Weak), antmobile.IconSizeDIP(17))
		}), antmobile.ButtonOnClick(func() {
			a.askDeleteReminder(r)
		}))
	})
}

// dataManageCard 是底部数据管理卡：清空 / 恢复演示 / 说明持久化与提醒方式。
func (a *HabitApp) dataManageCard(tok *antmobile.MobileToken) {
	habitCard(func() {
		ui.Text("数据与提醒").Style(s.FontSize(14), s.FontWeight(700), s.TextColor(tok.Text))
		ui.Text(fmt.Sprintf("当前共 %d 条打卡记录、%d 条提醒。记录只保存在本机，重新打开应用仍在。",
			len(a.data.Checkins), len(a.data.Reminders))).Style(
			s.FontSize(12), s.TextColor(tok.TextSecondary), s.LineHeight(1.5),
		)
		ui.Text("桌面 / 未开启系统后台提醒时，提醒只在应用运行期间到点触发并显示应用内提示条；手机开启「系统后台提醒」权限后，关闭应用仍由系统通知。").Style(
			s.FontSize(12), s.TextColor(tok.TextSecondary), s.LineHeight(1.5),
		)
		actions := ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.MarginTop(2))
		actions.Children(func() {
			antmobile.Button("清空打卡", antmobile.ButtonFill(antmobile.FillOutline), antmobile.ButtonAriaLabel("清空全部打卡记录"), antmobile.ButtonOnClick(a.askClearCheckins))
			antmobile.Button("恢复演示数据", antmobile.ButtonFill(antmobile.FillOutline), antmobile.ButtonAriaLabel("恢复演示数据"), antmobile.ButtonOnClick(a.askResetDemo))
		})
	})
}
