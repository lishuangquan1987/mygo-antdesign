package main

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
)

// calendarPage 是「日历」页签：月历（每天显示打卡主题名）+ 所选日期明细。
func (a *HabitApp) calendarPage(tok *antmobile.MobileToken) {
	_ = a.dataRev.Get()
	month := monthStart(a.calMonth.Get())
	sel := dayStart(a.selDay.Get())
	now := a.now()
	today := dayStart(now)
	dark := a.dark.Peek()
	isThisMonth := sameMonth(month, now)
	future := dayStart(sel).After(today)

	// 本月汇总文案。
	var monthCount int
	monthThemes := map[string]bool{}
	for _, c := range a.data.Checkins {
		at := c.At.In(a.loc)
		if sameMonth(at, month) {
			monthCount++
			monthThemes[c.ThemeID] = true
		}
	}
	statText := fmt.Sprintf("本月 %d 次打卡 · %d 个主题", monthCount, len(monthThemes))
	if monthCount == 0 {
		statText = "本月还没有打卡记录"
	}

	page := pageColumn()
	page.Children(func() {
		a.noticeView(tok)

		calCard := cardColumn(tok)
		calCard.Style(s.Padding(8), s.Gap(8))
		calCard.Children(func() {
			// 月份导航行。
			bar := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6))
			bar.Children(func() {
				iconButton(antmobile.IconLeftOutline, "上个月", tok.Text, 20, func() { a.shiftMonth(-1) })
				center := ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Align(s.Center), s.Gap(1))
				center.Children(func() {
					ui.Text(fmt.Sprintf("%d年%d月", month.Year(), int(month.Month()))).Style(
						s.FontSize(17), s.FontWeight(700), s.TextColor(tok.Text), s.LineHeight(1.25),
					).Role(ui.RoleHeading)
					ui.Text(statText).Style(s.FontSize(11), s.TextColor(tok.TextSecondary), s.AlignSelf(s.Center))
				})
				iconButton(antmobile.IconRightOutline, "下个月", tok.Text, 20, func() { a.shiftMonth(1) })
			})
			if !isThisMonth {
				backRow := ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center))
				backRow.Children(func() {
					textButton("回到本月", "回到本月", tok.Primary, func() { a.goThisMonth() })
				})
			}
			hairline(tok)

			// 星期表头（周一起始）。
			weekHead := ui.Row().Style(s.Width(s.Fill), s.Gap(2))
			weekHead.Children(func() {
				for i := 0; i < 7; i++ {
					ui.Text(weekdayCN(i)).Style(
						s.Grow(1), s.Shrink(1), s.Basis(0),
						s.FontSize(11), s.TextColor(tok.TextSecondary), s.TextAlign(s.Center),
					)
				}
			})

			grid := ui.Column().Style(s.Width(s.Fill), s.Gap(2))
			grid.Children(func() {
				cells := monthCells(month)
				for w := 0; w < 6; w++ {
					row := ui.Row().Style(s.Width(s.Fill), s.Gap(2), s.Align(s.Stretch))
					row.Children(func() {
						for d := 0; d < 7; d++ {
							day := cells[w*7+d]
							a.calendarCell(tok, dark, day, month, sel, today)
						}
					})
				}
			})
		})

		// 所选日期明细。
		records := a.data.CheckinsOn(sel)
		dayCard := cardColumn(tok)
		dayCard.Children(func() {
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
					pill("未来日期", tok.TextSecondary, tok.FillContent)
				} else {
					outlineButton("＋ 补记", "补记："+formatCN(sel), tok, func() { a.askPickThemeForDate(sel) })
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
					hairline(tok)
				}
				row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6))
				row.Children(func() {
					th, _ := a.data.Theme(ci.ThemeID)
					accent := themeAccent(dark, th)
					themeBadge(dark, th, 34)
					info := ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(1))
					info.Children(func() {
						line := ui.Row().Style(s.Align(s.Center), s.Gap(6))
						line.Children(func() {
							ui.Text(th.Name).Style(s.FontSize(14), s.FontWeight(600), s.TextColor(tok.Text), s.SingleLine(true))
							ui.Text(ci.At.In(a.loc).Format("15:04")).Style(s.FontSize(11), s.TextColor(tok.Weak))
						})
						if ci.Note != "" {
							ui.Text(ci.Note).Style(s.FontSize(12), s.TextColor(tok.TextSecondary), s.SingleLine(true))
						}
					})
					ui.Text(fmt.Sprintf("%s %s", formatValue(ci.Value), th.Unit)).Style(
						s.FontSize(14), s.FontWeight(700), s.TextColor(accent), s.SingleLine(true),
					)
					iconButton(antmobile.IconEditSOutline, "编辑打卡："+th.Name+" "+ci.At.In(a.loc).Format("15:04"), tok.Weak, 18, func() {
						a.OpenEditCheckin(ci)
					})
					iconButton(antmobile.IconDeleteOutline, "删除打卡："+th.Name+" "+formatValue(ci.Value)+th.Unit, tok.Weak, 18, func() {
						a.askDeleteCheckin(ci)
					})
				})
			}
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

// monthCells 返回 42 个日期格（周一起始，包含前后月补齐日期）。
func monthCells(month time.Time) [42]time.Time {
	var cells [42]time.Time
	first := monthStart(month)
	start := first.AddDate(0, 0, -weekdayIndex(first.Weekday()))
	for i := range cells {
		cells[i] = start.AddDate(0, 0, i)
	}
	return cells
}

// calendarCell 绘制一个日期格：日期数字 + 最多两个主题名（更多显示 +N）。
func (a *HabitApp) calendarCell(tok *antmobile.MobileToken, dark bool, day, month, sel, today time.Time) {
	day = dayStart(day)
	inMonth := sameMonth(day, month)
	selected := sameDay(day, sel)
	isToday := sameDay(day, today)
	records := a.data.CheckinsOn(day)

	// 去重后的主题（按内置顺序），用于显示 "学习 喝水" 与朗读文案。
	seen := map[string]bool{}
	names := make([]string, 0, 3)
	shownThemes := make([]Theme, 0, 3)
	for _, th := range a.data.Themes() {
		for _, c := range records {
			if c.ThemeID == th.ID && !seen[th.ID] {
				seen[th.ID] = true
				names = append(names, th.Name)
				if len(shownThemes) < 3 {
					shownThemes = append(shownThemes, th)
				}
			}
		}
	}
	// 日期格很窄：最多分两行显示前三个主题名（第一行两个、第二行一个），
	// 其余以 +N 表示；完整列表在所选日期的明细里（读屏文案始终读全部主题）。
	overflow := len(names) - len(shownThemes)
	label := fmt.Sprintf("%d月%d日 %s", int(day.Month()), day.Day(), weekdayIndexName(day))
	if len(names) == 0 {
		label += "，无打卡"
	} else {
		label += "，已打卡：" + strings.Join(names, "、") + fmt.Sprintf("，共 %d 条", len(records))
	}

	attrs := []s.Attr{
		s.Grow(1), s.Shrink(1), s.Basis(0),
		s.MinWidth(0),
		s.Height(64),
		s.Radius(10),
		s.AlignSelf(s.Stretch),
		s.Overflow(s.Clip),
		s.Background(s.Transparent),
		s.Align(s.Center), s.Justify(s.Center),
	}
	if selected {
		attrs = append(attrs, s.Background(tok.Primary.Alpha(0.12)), s.BorderWidth(1), s.BorderColor(tok.Primary.Alpha(0.55)))
	} else if isToday {
		attrs = append(attrs, s.BorderWidth(1), s.BorderColor(tok.Primary.Alpha(0.35)))
	}
	cell := ui.ButtonBase().Style(attrs...)
	cell.Label(label)
	cell.Children(func() {
		col := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(1), s.Padding(1, 1))
		col.Children(func() {
			numColor := tok.Text
			switch {
			case !inMonth:
				numColor = tok.Light
			case selected || isToday:
				numColor = tok.Primary
			}
			ui.Text(fmt.Sprintf("%d", day.Day())).Style(
				s.FontSize(13), s.FontWeight(600), s.TextColor(numColor), s.LineHeight(1.2),
			)
			tagCol := ui.Column().Style(
				s.Width(s.Fill), s.Height(26), s.Gap(1), s.MinWidth(0),
				s.Align(s.Center), s.Justify(s.Center), s.Overflow(s.Clip),
			)
			tagCol.Children(func() {
				tagRow := func(ths []Theme, extra int) {
					row := ui.Row().Style(
						s.Width(s.Fill), s.Height(12), s.Gap(2), s.MinWidth(0),
						s.Align(s.Center), s.Justify(s.Center), s.Overflow(s.Clip),
					)
					row.Children(func() {
						for _, th := range ths {
							alpha := float32(1)
							if !inMonth {
								alpha = 0.55
							}
							ui.Text(th.Name).Style(
								s.FontSize(9), s.TextColor(themeAccent(dark, th)), s.NoWrap(true), s.Opacity(alpha),
							)
						}
						if extra > 0 {
							ui.Text(fmt.Sprintf("+%d", extra)).Style(s.FontSize(9), s.TextColor(tok.Weak), s.NoWrap(true))
						}
					})
				}
				first := shownThemes
				if len(first) > 2 {
					first = first[:2]
				}
				tagRow(first, 0)
				if len(shownThemes) > 2 || overflow > 0 {
					var second []Theme
					if len(shownThemes) > 2 {
						second = shownThemes[2:]
					}
					tagRow(second, overflow)
				}
			})
		})
	})
	cell.OnClick(func() {
		a.selDay.Set(day)
		if !sameMonth(day, a.calMonth.Peek()) {
			a.calMonth.Set(monthStart(day))
		}
		a.bumpData()
	})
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
