package main

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
)

// greeting 按当前小时返回问候语。
func greeting(now time.Time) string {
	switch h := now.Hour(); {
	case h < 5:
		return "夜深了，小步"
	case h < 9:
		return "早上好，小步"
	case h < 12:
		return "上午好，小步"
	case h < 14:
		return "中午好，小步"
	case h < 18:
		return "下午好，小步"
	default:
		return "晚上好，小步"
	}
}

// todayPage 是「今日」页签：概览 hero、六个主题的今日进度与今日记录。
func (a *HabitApp) todayPage(tok *antmobile.MobileToken) {
	_ = a.dataRev.Get()
	now := a.now()
	today := dayStart(now)
	themes := a.data.TodayThemes(today)
	summary := a.data.TodaySummary(today)
	dark := a.dark.Peek()

	page := pageColumn()
	page.Children(func() {
		// 到点 / 测试提醒的应用内提示条（可关闭）。
		a.noticeView(tok)

		a.todayHero(tok, now, summary)

		sectionHeader(tok, "今日主题", "轻点打卡，记录今天的一小步")
		for _, t := range themes {
			a.themeTodayCard(tok, dark, t)
		}

		records := a.data.CheckinsOn(today)
		sectionHeader(tok, "今日记录", fmt.Sprintf("今天已打卡 %d 次", len(records)))
		if len(records) == 0 {
			card := cardColumn(tok)
			card.Children(func() {
				antmobile.Empty(antmobile.EmptyDescription("今天还没有打卡，从上面的主题开始吧"))
			})
		} else {
			a.todayRecordCard(tok, dark, records)
		}
	})
}

// todayHero 是顶部主色概览卡：问候、日期、连续天数与三个摘要数字。
func (a *HabitApp) todayHero(tok *antmobile.MobileToken, now time.Time, summary TodaySummary) {
	white := tok.TextLightSolid
	soft := white.Alpha(0.84)
	hero := ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(16),
		s.Gap(14),
		s.Radius(20),
		s.Background(tok.Primary),
	)
	hero.Children(func() {
		top := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(10))
		top.Children(func() {
			left := ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(3))
			left.Children(func() {
				ui.Text(greeting(now)).Style(
					s.FontSize(22), s.FontWeight(700), s.TextColor(white), s.LineHeight(1.25),
				).Role(ui.RoleHeading)
				ui.Text(formatCN(now)).Style(s.FontSize(12), s.TextColor(soft))
			})
			badge := ui.Box().Style(
				s.Width(42), s.Height(42), s.Shrink(0),
				s.Radius(14), s.Background(white.Alpha(0.16)),
				s.Align(s.Center), s.Justify(s.Center),
			)
			badge.Children(func() {
				antmobile.Icon(antmobile.IconCheckCircleOutline, antmobile.IconColor(white), antmobile.IconSizeDIP(24))
			})
		})

		stats := ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Stretch))
		stats.Children(func() {
			tile := func(label, value string) ui.Element {
				t := ui.Column().Style(
					s.Grow(1), s.Shrink(1), s.Basis(0),
					s.Padding(9, 8),
					s.Radius(12),
					s.Background(white.Alpha(0.14)),
					s.Gap(2),
					s.Align(s.Center),
				)
				t.Children(func() {
					ui.Text(value).Style(s.FontSize(20), s.FontWeight(700), s.TextColor(white), s.LineHeight(1.2))
					ui.Text(label).Style(s.FontSize(11), s.TextColor(soft))
				})
				return t
			}
			tile("今日打卡", fmt.Sprintf("%d 次", summary.CheckinCount))
			tile("完成主题", fmt.Sprintf("%d / %d", summary.ThemesDone, summary.ThemeCount))
			tile("连续打卡", fmt.Sprintf("%d 天", summary.Streak))
		})
	})
}

// themeTodayCard 是「今日主题」里某个主题的进度卡。
func (a *HabitApp) themeTodayCard(tok *antmobile.MobileToken, dark bool, t TodayTheme) {
	th := t.Theme
	accent := themeAccent(dark, th)
	card := cardColumn(tok)
	card.Children(func() {
		top := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10))
		top.Children(func() {
			themeBadge(dark, th, 42)
			info := ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(2))
			info.Children(func() {
				nameRow := ui.Row().Style(s.Align(s.Center), s.Gap(6))
				nameRow.Children(func() {
					ui.Text(th.Name).Style(s.FontSize(16), s.FontWeight(700), s.TextColor(tok.Text), s.SingleLine(true))
					if t.Done {
						pill("已达标", tok.Success, tok.Success.Alpha(0.14))
					}
				})
				ui.Text(th.Desc).Style(s.FontSize(11), s.TextColor(tok.TextSecondary), s.SingleLine(true))
			})
			filledButton("打卡", "打卡："+th.Name, tok, func() {
				a.OpenCheckin(th.ID, time.Time{})
			})
		})

		progressRow := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8))
		progressRow.Children(func() {
			ui.Text(fmt.Sprintf("今日 %s / %s %s", formatValue(t.Sum), formatValue(th.Target), th.Unit)).Style(
				s.FontSize(12), s.TextColor(tok.TextSecondary),
			)
			ui.Text(percentText(t.Progress)).Style(s.FontSize(12), s.FontWeight(700), s.TextColor(accent))
		})
		pct := ui.NewSignal(todayPercent(t.Progress))
		antmobile.ProgressBar(pct, antmobile.ProgressBarColor(accent))

		footer := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8))
		footer.Children(func() {
			hint := "今天还没打卡"
			if t.Done {
				hint = "已达标，继续保持"
			} else if t.Count > 0 {
				hint = fmt.Sprintf("还差 %s %s 达标", formatValue(maxFloat(th.Target-t.Sum, 0)), th.Unit)
			}
			ui.Text(hint).Style(s.FontSize(11), s.TextColor(accent))
			if t.Streak > 0 {
				ui.Text(fmt.Sprintf("连续 %d 天", t.Streak)).Style(s.FontSize(11), s.TextColor(tok.TextSecondary))
			}
		})
	})
}

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

// todayRecordCard 把今日记录按时间从新到旧列在一张卡片里。
func (a *HabitApp) todayRecordCard(tok *antmobile.MobileToken, dark bool, records []Checkin) {
	card := cardColumn(tok)
	card.Children(func() {
		for i, c := range records {
			ci := c
			if i > 0 {
				hairline(tok)
			}
			row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6))
			row.Children(func() {
				th, _ := a.data.Theme(ci.ThemeID)
				accent := themeAccent(dark, th)
				themeBadge(dark, th, 32)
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
				value := fmt.Sprintf("%s %s", formatValue(ci.Value), th.Unit)
				ui.Text(value).Style(s.FontSize(14), s.FontWeight(700), s.TextColor(accent), s.SingleLine(true))
				iconButton(antmobile.IconEditSOutline, "编辑打卡："+th.Name+" "+ci.At.In(a.loc).Format("15:04"), tok.Weak, 17, func() {
					a.OpenEditCheckin(ci)
				})
				iconButton(antmobile.IconDeleteOutline, "删除打卡："+th.Name+" "+formatValue(ci.Value)+th.Unit, tok.Weak, 17, func() {
					a.askDeleteCheckin(ci)
				})
			})
		}
	})
}
