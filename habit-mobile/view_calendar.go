package main

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
)

// calendarPage 是「日历」页签：ant-mobile Calendar 月历（周一起始 + 自定义
// 每日主题标记）+ 所选日期明细。日期格的读屏名与主题标记由应用提供，网格、
// 选择与键盘导航由 ant-mobile Calendar 负责。
func (a *HabitApp) calendarPage(tok *antmobile.MobileToken) {
	dark := a.dark.Peek()
	// dataRev 仍由页面根订阅：跨午夜（CheckReminders bumpData）与跨月 / 清空等
	// 数据变化时重建页面，CalendarToday(now) 的「今天」高亮才能刷新。
	_ = a.dataRev.Get()
	now := a.now()

	page := pageColumn()
	page.Children(func() {
		a.noticeView(tok)

		habitCard(func() {
			// 月份导航行只订阅 calMonth，不把整页（以及 Calendar 实例）拖进
			// 重建：跨月方向键只改可见月份时，Calendar 实例保持存活，才能把
			// 焦点移到新月份的日期格；月份统计随 dataRev 更新。
			ui.Dynamic(func() {
				_ = a.dataRev.Get()
				month := monthStart(a.calMonth.Get())
				now := a.now()
				isThisMonth := sameMonth(month, now)
				var monthCount int
				monthThemes := map[string]bool{}
				monthKey := month.Format("2006-01")
				for _, c := range a.data.Checkins {
					if strings.HasPrefix(checkinDayKey(c), monthKey) {
						monthCount++
						monthThemes[c.ThemeID] = true
					}
				}
				statText := fmt.Sprintf("本月 %d 次打卡 · %d 个主题", monthCount, len(monthThemes))
				if monthCount == 0 {
					statText = "本月还没有打卡记录"
				}
				bar := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6))
				bar.Children(func() {
					antmobile.Button("", antmobile.ButtonFill(antmobile.FillNone), antmobile.ButtonAriaLabel("上个月"), antmobile.ButtonContent(func() {
						antmobile.Icon(antmobile.IconLeftOutline, antmobile.IconColor(tok.Text), antmobile.IconSizeDIP(20))
					}), antmobile.ButtonOnClick(func() { a.shiftMonth(-1) }))
					center := ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Align(s.Center), s.Gap(1))
					center.Children(func() {
						ui.Text(fmt.Sprintf("%d年%d月", month.Year(), int(month.Month()))).Style(
							s.FontSize(17), s.FontWeight(700), s.TextColor(tok.Text), s.LineHeight(1.25),
						).Role(ui.RoleHeading)
						ui.Text(statText).Style(s.FontSize(11), s.TextColor(tok.TextSecondary), s.AlignSelf(s.Center))
					})
					antmobile.Button("", antmobile.ButtonFill(antmobile.FillNone), antmobile.ButtonAriaLabel("下个月"), antmobile.ButtonContent(func() {
						antmobile.Icon(antmobile.IconRightOutline, antmobile.IconColor(tok.Text), antmobile.IconSizeDIP(20))
					}), antmobile.ButtonOnClick(func() { a.shiftMonth(1) }))
				})
				if !isThisMonth {
					backRow := ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center))
					backRow.Children(func() {
						antmobile.Button("回到本月", antmobile.ButtonFill(antmobile.FillNone), antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonAriaLabel("回到本月"), antmobile.ButtonOnClick(func() { a.goThisMonth() }))
					})
				}
			})
			antmobile.Divider("", antmobile.DividerMarginDIP(0))

			// ant-mobile Calendar：周一开头、外置月份信号（配合上面的导航）、
			// 隐藏内置头部、每天由 CalendarRenderLabel 画出主题标记，并用应用
			// 自定义朗读名（含已打卡主题与条数）。allowClear=false 保证始终有选中日。
			antmobile.Calendar(a.selDay,
				antmobile.CalendarAllowClear(false),
				antmobile.CalendarWeekStart(time.Monday),
				antmobile.CalendarToday(now),
				antmobile.CalendarMonth(a.calMonth),
				antmobile.CalendarHideHeader(true),
				antmobile.CalendarCellHeightDIP(64),
				antmobile.CalendarRenderLabel(func(day time.Time) ui.Element {
					return a.calendarDayLabel(tok, dark, day)
				}),
				antmobile.CalendarDayAriaLabel(func(day time.Time) string {
					return a.calendarDayAria(day)
				}),
			)
		})

		// 所选日期明细放在独立 Dynamic 里：只改 selDay 时不重建上方 Calendar 实例
		// （选中日不再 bumpData），否则 Enter/Space 选中相邻月日期时整页重建会丢掉
		// ant-mobile Calendar 切月后按 pendingTarget 恢复到新日期格的焦点；数据变化
		// 仍经 dataRev 刷新明细。
		ui.Dynamic(func() {
			_ = a.dataRev.Get()
			sel := dayStart(a.selDay.Get())
			now := a.now()
			today := dayStart(now)
			future := dayStart(sel).After(today)
			records := a.data.CheckinsOn(sel)
			habitCard(func() {
				head := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8))
				head.Children(func() {
					info := ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(2))
					info.Children(func() {
						title := formatCN(sel)
						if sameDay(sel, today) {
							title += " · 今天"
						}
						ui.Text(title).Style(s.FontSize(16), s.FontWeight(700), s.TextColor(tok.Text))
						ui.Text(fmt.Sprintf("共 %d 条打卡记录", len(records))).Style(s.FontSize(12), s.TextColor(tok.TextSecondary))
					})
					if future {
						antmobile.Tag("未来日期", antmobile.TagAccent(tok.TextSecondary, tok.FillContent), antmobile.TagRound(true))
					} else {
						antmobile.Button("＋ 补记", antmobile.ButtonFill(antmobile.FillOutline), antmobile.ButtonAriaLabel("补记："+formatCN(sel)), antmobile.ButtonOnClick(func() { a.askPickThemeForDate(sel) }))
					}
				})

				if len(records) == 0 {
					if future {
						antmobile.Empty(antmobile.EmptyDescription("这一天还没有到来"))
					} else {
						antmobile.Empty(antmobile.EmptyDescription("这一天还没有打卡记录，点右上角补记一下吧"))
					}
					return
				}
				for i, c := range records {
					ci := c
					if i > 0 {
						antmobile.Divider("", antmobile.DividerMarginDIP(0))
					}
					row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6))
					row.Children(func() {
						th, _ := a.data.Theme(ci.ThemeID)
						accent := themeAccent(dark, th)
						themeAvatar(dark, th, 34)
						info := ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(1))
						info.Children(func() {
							line := ui.Row().Style(s.Align(s.Center), s.Gap(6))
							line.Children(func() {
								ui.Text(th.Name).Style(s.FontSize(14), s.FontWeight(600), s.TextColor(tok.Text), s.SingleLine(true))
								ui.Text(ci.At.Format("15:04")).Style(s.FontSize(11), s.TextColor(tok.Weak))
							})
							if ci.Note != "" {
								ui.Text(ci.Note).Style(s.FontSize(12), s.TextColor(tok.TextSecondary), s.SingleLine(true))
							}
						})
						ui.Text(fmt.Sprintf("%s %s", formatValue(ci.Value), th.Unit)).Style(
							s.FontSize(14), s.FontWeight(700), s.TextColor(accent), s.SingleLine(true),
						)
						antmobile.Button("", antmobile.ButtonFill(antmobile.FillNone), antmobile.ButtonAriaLabel("编辑打卡："+th.Name+" "+ci.At.Format("15:04")), antmobile.ButtonContent(func() {
							antmobile.Icon(antmobile.IconEditSOutline, antmobile.IconColor(tok.Weak), antmobile.IconSizeDIP(18))
						}), antmobile.ButtonOnClick(func() { a.OpenEditCheckin(ci) }))
						antmobile.Button("", antmobile.ButtonFill(antmobile.FillNone), antmobile.ButtonAriaLabel("删除打卡："+th.Name+" "+formatValue(ci.Value)+th.Unit), antmobile.ButtonContent(func() {
							antmobile.Icon(antmobile.IconDeleteOutline, antmobile.IconColor(tok.Weak), antmobile.IconSizeDIP(18))
						}), antmobile.ButtonOnClick(func() { a.askDeleteCheckin(ci) }))
					})
				}
			})
		})
	})
}

// noticeView 在通知条文案非空时显示它，并随 notice 信号更新 / 关闭。
func (a *HabitApp) noticeView(tok *antmobile.MobileToken) {
	ui.Dynamic(func() {
		msg := a.notice.Get()
		if msg == "" {
			return
		}
		a.noticeBar(tok, msg)
	})
}

// noticeBar 是各页共用的应用内提醒条（可换行、可关闭）。
func (a *HabitApp) noticeBar(tok *antmobile.MobileToken, msg string) {
	antmobile.NoticeBar(msg,
		antmobile.NoticeBarWrap(true),
		antmobile.NoticeBarScroll(false),
		antmobile.NoticeBarClosable(true),
		antmobile.NoticeBarColor(tok.Warning),
		antmobile.NoticeBarOnClose(a.clearNotice),
	)
}

// dayBadges 是某天用于日历格与读屏的主题汇总：按内置顺序去重、显示前三个，
// 其余以 +N 表示；完整名单用于读屏。
type dayBadges struct {
	names    []string
	shown    []Theme
	overflow int
	count    int
}

func (a *HabitApp) calendarBadges(day time.Time) dayBadges {
	records := a.data.CheckinsOn(day)
	seen := map[string]bool{}
	out := dayBadges{count: len(records), names: make([]string, 0, 3), shown: make([]Theme, 0, 3)}
	for _, th := range a.data.Themes() {
		for _, c := range records {
			if c.ThemeID == th.ID && !seen[th.ID] {
				seen[th.ID] = true
				out.names = append(out.names, th.Name)
				if len(out.shown) < 3 {
					out.shown = append(out.shown, th)
				}
			}
		}
	}
	out.overflow = len(out.names) - len(out.shown)
	return out
}

// calendarDayAria 生成日期格的朗读名，例："12月18日 周五，已打卡：阅读，共 1 条"。
func (a *HabitApp) calendarDayAria(day time.Time) string {
	day = dayStart(day)
	b := a.calendarBadges(day)
	label := fmt.Sprintf("%d月%d日 %s", int(day.Month()), day.Day(), weekdayIndexName(day))
	if len(b.names) == 0 {
		return label + "，无打卡"
	}
	return label + "，已打卡：" + strings.Join(b.names, "、") + fmt.Sprintf("，共 %d 条", b.count)
}

// calendarDayLabel 是 CalendarRenderLabel：日期数字下方最多两行主题标记（前三个，
// 其余 +N）。选中日期格是主色实底，标记改用浅色文字保证可读。
func (a *HabitApp) calendarDayLabel(tok *antmobile.MobileToken, dark bool, day time.Time) ui.Element {
	_ = a.dataRev.Get()
	day = dayStart(day)
	month := monthStart(a.calMonth.Peek())
	inMonth := sameMonth(day, month)
	// 只有可见月份内的选中日会拿到 Calendar 的主色实底；相邻月里的旧选中日
	// 是灰格，不能用白字（否则白字透明底不可见），继续用主题强调色 + 55% 透明。
	selected := inMonth && sameDay(day, a.selDay.Peek())
	b := a.calendarBadges(day)
	col := ui.Column().Style(
		s.Width(s.Fill), s.Height(26), s.Gap(1), s.MinWidth(0),
		s.Align(s.Center), s.Justify(s.Center), s.Overflow(s.Clip),
	)
	col.Children(func() {
		if len(b.shown) == 0 {
			return
		}
		tagRow := func(ths []Theme, extra int) {
			row := ui.Row().Style(
				s.Width(s.Fill), s.Height(12), s.Gap(2), s.MinWidth(0),
				s.Align(s.Center), s.Justify(s.Center), s.Overflow(s.Clip),
			)
			row.Children(func() {
				for _, th := range ths {
					textCol := themeAccent(dark, th)
					if selected {
						textCol = tok.TextLightSolid
					}
					alpha := float32(1)
					if !inMonth {
						alpha = 0.55
					}
					ui.Text(th.Name).Style(
						s.FontSize(9), s.TextColor(textCol), s.NoWrap(true), s.Opacity(alpha),
					)
				}
				if extra > 0 {
					textCol := tok.Weak
					if selected {
						textCol = tok.TextLightSolid.Alpha(0.8)
					}
					ui.Text(fmt.Sprintf("+%d", extra)).Style(s.FontSize(9), s.TextColor(textCol), s.NoWrap(true))
				}
			})
		}
		first := b.shown
		if len(first) > 2 {
			first = first[:2]
		}
		tagRow(first, 0)
		if len(b.shown) > 2 || b.overflow > 0 {
			var second []Theme
			if len(b.shown) > 2 {
				second = b.shown[2:]
			}
			tagRow(second, b.overflow)
		}
	})
	return col
}

// shiftMonth 切换到上 / 下个月，并把所选日期置为今天（本月）或该月 1 日。
func (a *HabitApp) shiftMonth(delta int) {
	m := monthStart(a.calMonth.Peek().AddDate(0, delta, 0))
	a.calMonth.Set(m)
	now := a.now()
	if sameMonth(m, now) {
		a.selDay.Set(dayStart(now))
	} else {
		a.selDay.Set(m)
	}
	a.bumpData()
}

// goThisMonth 回到当前月并选中今天。
func (a *HabitApp) goThisMonth() {
	now := a.now()
	a.calMonth.Set(monthStart(now))
	a.selDay.Set(dayStart(now))
	a.bumpData()
}

// askPickThemeForDate 打开主题选择面板，为某天补记打卡。
func (a *HabitApp) askPickThemeForDate(day time.Time) {
	d := dayStart(day.In(a.loc))
	if d.After(dayStart(a.now())) {
		return
	}
	a.pickDate.Set(d)
	a.pickOpen.Set(true)
}

// pickThemeSheet 是补记时选择主题的 ActionSheet（关闭后打开打卡面板）。
func (a *HabitApp) pickThemeSheet() {
	ui.Dynamic(func() {
		// 主题列表随 dataRev 变化；补记面板若只读 pickDate，关闭后增删主题再对
		// 同一天打开不会重建（pickDate 值相同），会显示旧主题或点到已删主题。
		_ = a.dataRev.Get()
		date := a.pickDate.Get()
		themes := a.data.Themes()
		actions := make([]antmobile.ActionSheetAction, 0, len(themes))
		for _, th := range themes {
			theme := th
			actions = append(actions, antmobile.ActionSheetAction{
				Text:        theme.Name,
				Description: fmt.Sprintf("目标 %s %s · %s", formatValue(theme.Target), theme.Unit, theme.Desc),
				Key:         func() { a.OpenCheckin(theme.ID, date) },
			})
		}
		antmobile.ActionSheet(a.pickOpen, actions,
			antmobile.ActionSheetExtra("补记打卡 · "+formatCN(date)),
			antmobile.ActionSheetCancelText("取消"),
			antmobile.ActionSheetCloseOnAction(true),
			antmobile.ActionSheetSafeArea(true),
		)
	})
}
