package main

import (
	"fmt"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
)

// trendPage 是「趋势」页签：主题 Tabs + 天/月/年范围 Segmented + 曲线图卡片。
func (a *HabitApp) trendPage(tok *antmobile.MobileToken) {
	_ = a.dataRev.Get()
	dark := a.dark.Peek()
	themes := a.data.Themes()
	idxs := clampInt(a.trendTheme.Get(), 0, len(themes)-1)
	th := themes[idxs]
	mode := TrendMode(clampInt(a.trendMode.Get(), 0, 2))
	series := BuildSeries(&a.data, th.ID, a.now(), mode)
	accent := themeAccent(dark, th)

	names := make([]string, len(themes))
	for i, t := range themes {
		names[i] = t.Name
	}

	page := pageColumn()
	page.Children(func() {
		a.noticeView(tok)

		antmobile.SectionHeader("打卡趋势", antmobile.SectionHeaderSubtitle("把每一次小小的坚持，连成一条向上的曲线"))

		// 主题横向页签（Tabs）+ 时间范围（Segmented）。
		themeTabs := antmobile.Tabs(a.trendTheme, names, antmobile.TabsOnChange(func(i int) {
			a.chartSel.Set(-1)
			a.bumpData()
		}))
		themeTabs.Style(s.Width(s.Fill))

		rangeSeg := antmobile.Segmented(a.trendMode, []string{"天", "月", "年"},
			antmobile.SegmentedBlock(true),
			antmobile.SegmentedAriaLabel("统计范围"),
			antmobile.SegmentedOnChange(func(i int) {
				a.chartSel.Set(-1)
				a.bumpData()
			}),
		)
		rangeSeg.Style(s.Width(s.Fill))

		habitCard(func() {
			head := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10))
			head.Children(func() {
				themeAvatar(dark, th, 42)
				title := ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(2))
				title.Children(func() {
					ui.Text(fmt.Sprintf("%s · %s", th.Name, mode.RangeLabel())).Style(
						s.FontSize(17), s.FontWeight(700), s.TextColor(tok.Text), s.LineHeight(1.3),
					).Role(ui.RoleHeading)
					ui.Text(fmt.Sprintf("%s · 目标 %s %s / 天", th.Desc, formatValue(th.Target), th.Unit)).Style(
						s.FontSize(11), s.TextColor(tok.TextSecondary), s.SingleLine(true),
					)
				})
			})

			// 三个统计格：累计 / 打卡次数 / 日均（年视图为月均）。
			antmobile.Grid(3, func(i int) {
				labels := []string{"累计", "打卡", mode.AvgLabel()}
				values := []string{formatValue(series.Total), strconv.Itoa(series.Count), formatValue(series.Average)}
				units := []string{th.Unit, "次", th.Unit}
				antmobile.Statistic(labels[i], values[i], units[i])
			}, 3, antmobile.GridGap(2))

			if !series.HasData {
				antmobile.Empty(antmobile.EmptyDescription(fmt.Sprintf("%s还没有%s打卡记录，去打个卡吧", mode.RangeLabel(), th.Name)))
			} else {
				a.seriesChart(tok, dark, series, accent)
				a.selectedPointView(tok, series, accent)
			}

			// 口径与峰值说明。
			footer := ui.Column().Style(s.Width(s.Fill), s.Gap(3))
			footer.Children(func() {
				ui.Text(mode.Caption()).Style(s.FontSize(11), s.TextColor(tok.TextSecondary))
				if series.HasData && series.Max > 0 {
					ui.Text(fmt.Sprintf("峰值 %s %s · %s", formatValue(series.Max), th.Unit, series.MaxLabel)).Style(
						s.FontSize(11), s.TextColor(accent), s.FontWeight(600),
					)
				}
				if series.HasData {
					ui.Text("点按曲线上的数据点，或用 Tab 聚焦图表后按 ← → / Home / End 逐点读数，Esc 清除选择。").Style(
						s.FontSize(11), s.TextColor(tok.TextSecondary), s.LineHeight(1.5),
					)
				}
			})
		})

		// 读图提示卡片。
		habitCard(func() {
			ui.Text("三种视角").Style(s.FontSize(14), s.FontWeight(700), s.TextColor(tok.Text))
			for _, line := range []string{
				"天：最近 7 天，每天一个点，看清这一周的节奏。",
				"月：最近 30 天，适合观察习惯是否稳定成形。",
				"年：最近 12 个月，看看长期坚持带来的变化。",
			} {
				row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(8))
				row.Children(func() {
					ui.Box().Style(s.Width(5), s.Height(5), s.Radius(3), s.Background(accent), s.MarginTop(6), s.Shrink(0))
					ui.Text(line).Style(s.FontSize(12), s.TextColor(tok.TextSecondary), s.LineHeight(1.5))
				})
			}
		})
	})
}

// seriesChart 把趋势区间数据交给 ant-mobile 的 LineChart（曲线图能力已从
// 应用层上收到 ant-mobile）：只负责把业务桶映射为通用数据点与读屏文案。
func (a *HabitApp) seriesChart(tok *antmobile.MobileToken, dark bool, series TrendSeries, accent s.Color) ui.Element {
	n := len(series.Buckets)
	points := make([]antmobile.LineChartPoint, n)
	for i, b := range series.Buckets {
		name := b.FullLabel
		if name == "" {
			name = b.Label
		}
		points[i] = antmobile.LineChartPoint{
			Label:     b.Label,
			FullLabel: name,
			Value:     b.Value,
			Count:     b.Count,
		}
	}
	pointDesc := func(i int) string {
		b := series.Buckets[i]
		name := b.FullLabel
		if name == "" {
			name = b.Label
		}
		if b.Count == 0 {
			return fmt.Sprintf("%s：无打卡记录", name)
		}
		return fmt.Sprintf("%s：%s %s，打卡 %d 次", name, formatValue(b.Value), series.Theme.Unit, b.Count)
	}
	overview := fmt.Sprintf("%s%s趋势图：累计 %s %s，打卡 %d 次，%s %s %s，峰值 %s %s（%s）。",
		series.Theme.Name, series.Mode.RangeLabel(), formatValue(series.Total), series.Theme.Unit,
		series.Count, series.Mode.AvgLabel(), formatValue(series.Average), series.Theme.Unit,
		formatValue(series.Max), series.Theme.Unit, series.MaxLabel)
	var tickIdx []int
	switch n {
	case 7:
		tickIdx = []int{0, 1, 2, 3, 4, 5, 6}
	case 30:
		tickIdx = []int{0, 5, 10, 15, 20, 25, 29}
	default:
		tickIdx = []int{0, 2, 4, 6, 8, 10}
	}
	return antmobile.LineChart(a.chartSel, points,
		antmobile.LineChartColor(accent),
		antmobile.LineChartAriaLabel(series.Theme.Name+"趋势图"),
		antmobile.LineChartOverview(overview),
		antmobile.LineChartXTicks(tickIdx),
		antmobile.LineChartDescribePoint(func(i int, _ antmobile.LineChartPoint) string { return pointDesc(i) }),
		antmobile.LineChartDescription(func(selected int) string {
			if selected >= 0 && selected < n {
				return overview + " 当前选中：" + pointDesc(selected) + "。"
			}
			return overview
		}),
	)
}

// selectedPointView 是曲线图下方的选点读数条：未选点时给出触摸 / 键盘提示；
// 选中时显示该桶的标签、数值与打卡次数，并提供「清除」。
func (a *HabitApp) selectedPointView(tok *antmobile.MobileToken, series TrendSeries, accent s.Color) ui.Element {
	n := len(series.Buckets)
	holder := ui.Column().Style(s.Width(s.Fill), s.Gap(6))
	holder.Children(func() {
		ui.Dynamic(func() {
			i := a.chartSel.Get()
			if i < 0 || i >= n {
				hint := ui.Row().Style(
					s.Width(s.Fill), s.Align(s.Center), s.Gap(6), s.Padding(8, 10),
					s.Radius(10), s.Background(tok.Background), s.BorderWidth(1), s.BorderColor(tok.Border),
				)
				hint.Children(func() {
					antmobile.Icon(antmobile.IconCalendarOutline, antmobile.IconColor(tok.TextSecondary), antmobile.IconSizeDIP(14))
					ui.Text("点按曲线，或聚焦图表后按 ← → 查看每个点的数据").Style(
						s.FontSize(12), s.TextColor(tok.TextSecondary),
					)
				})
				return
			}
			b := series.Buckets[i]
			row := ui.Row().Style(
				s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(8, 10),
				s.Radius(10), s.Background(accent.Alpha(0.10)),
			)
			row.Children(func() {
				name := b.FullLabel
				if name == "" {
					name = b.Label
				}
				antmobile.Tag(name, antmobile.TagAccent(accent, accent.Alpha(0.16)), antmobile.TagRound(true))
				summary := "无打卡记录"
				if b.Count > 0 {
					summary = fmt.Sprintf("%s %s · 打卡 %d 次", formatValue(b.Value), series.Theme.Unit, b.Count)
				}
				ui.Text(summary).Style(
					s.FontSize(13), s.FontWeight(600), s.TextColor(tok.Text),
				)
				ui.Box().Style(s.Grow(1))
				antmobile.Button("清除", antmobile.ButtonFill(antmobile.FillNone), antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonAriaLabel("清除选点"), antmobile.ButtonOnClick(func() { a.chartSel.Set(-1) }))
			})
		})
	})
	return holder
}
