package main

import (
	"fmt"
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	uichart "github.com/egoist/mygo/ui/chart"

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

		sectionHeader(tok, "打卡趋势", "把每一次小小的坚持，连成一条向上的曲线")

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

		card := cardColumn(tok)
		card.Children(func() {
			head := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10))
			head.Children(func() {
				themeBadge(dark, th, 42)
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
			stats := ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Stretch))
			stats.Children(func() {
				statTile(tok, "累计", formatValue(series.Total), th.Unit)
				statTile(tok, "打卡", strconv.Itoa(series.Count), "次")
				statTile(tok, mode.AvgLabel(), formatValue(series.Average), th.Unit)
			})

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
		tips := cardColumn(tok)
		tips.Children(func() {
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

// seriesChart 用 MyGo ui/chart 的 headless 比例尺 + 自绘 Painter 画一条平滑曲线：
// 横向网格、面积淡填、圆润折线、数据点、峰值强调。
func (a *HabitApp) seriesChart(tok *antmobile.MobileToken, dark bool, series TrendSeries, accent s.Color) ui.Element {
	c := ui.Current()
	n := len(series.Buckets)
	if n == 0 {
		return ui.Box()
	}
	hi := math.Max(series.Max, 1)
	y := uichart.NewLinear(0, hi).Nice(4)
	yTicks := y.Ticks(4)
	sel := a.chartSel

	const (
		leftPad  float32 = 0.055
		rightPad float32 = 0.045
	)
	xAt := func(i int) float32 {
		if n <= 1 {
			return 0.5
		}
		return leftPad + (1-leftPad-rightPad)*float32(i)/float32(n-1)
	}
	fracs := make([]float32, n)
	for i := range fracs {
		fracs[i] = xAt(i)
	}
	// pointDesc 是一条数据点的读屏 / 提示文案。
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
	// selectPoint 选择某一点并在键盘操作时让读屏朗读。
	selectPoint := func(i int, announce bool) {
		if i < 0 || i >= n {
			return
		}
		if sel.Peek() == i {
			return
		}
		sel.Set(i)
		if announce {
			c.Announce(pointDesc(i))
		}
	}
	var tickIdx []int
	switch n {
	case 7:
		tickIdx = []int{0, 1, 2, 3, 4, 5, 6}
	case 30:
		tickIdx = []int{0, 5, 10, 15, 20, 25, 29}
	default:
		// 12 个月：隔月标注，避开终点与前一标签的拥挤。
		tickIdx = []int{0, 2, 4, 6, 8, 10}
	}
	xTicks := make([]uichart.Tick, 0, len(tickIdx))
	for _, i := range tickIdx {
		if i >= 0 && i < n {
			xTicks = append(xTicks, uichart.Tick{At: xAt(i), Value: float64(i), Label: series.Buckets[i].Label})
		}
	}

	// 供无障碍朗读的概览。
	overview := fmt.Sprintf("%s%s趋势图：累计 %s %s，打卡 %d 次，%s %s %s，峰值 %s %s（%s）。",
		series.Theme.Name, series.Mode.RangeLabel(), formatValue(series.Total), series.Theme.Unit,
		series.Count, series.Mode.AvgLabel(), formatValue(series.Average), series.Theme.Unit,
		formatValue(series.Max), series.Theme.Unit, series.MaxLabel)

	axes := uichart.Axes{
		Left:   yTicks,
		Bottom: xTicks,
		Gap:    8,
		Label: func(side uichart.Side, t uichart.Tick) {
			ui.Text(t.Label).Style(s.FontSize(10), s.TextColor(tok.Weak), s.NoWrap(true))
		},
	}
	plot := uichart.Plot(axes, func(area ui.Element) {
		area.Draw(func(p *ui.Painter, r ui.Rect) {
			// 横向网格线（每个 y 刻度）。
			for _, tick := range yTicks {
				gy := uichart.Y(r, tick.At)
				p.Line(r.X, gy, r.X+r.W, gy, 1, tok.Border)
			}
			// 峰值辅助竖线（很淡），帮助对齐最高点与横轴。
			maxIdx := -1
			for i, b := range series.Buckets {
				if b.Value == series.Max && series.Max > 0 {
					maxIdx = i
					break
				}
			}
			if maxIdx >= 0 {
				mx := uichart.X(r, xAt(maxIdx))
				p.Line(mx, r.Y, mx, r.Y+r.H, 1, accent.Alpha(0.18))
			}
			xs := make([]float32, n)
			ys := make([]float32, n)
			for i, b := range series.Buckets {
				xs[i] = xAt(i)
				ys[i] = y.At(b.Value)
			}
			// 面积淡填 + 平滑折线。
			p.FillPath(uichart.Area(r, xs, nil, ys, uichart.CurveMonotone), accent.Alpha(0.13))
			p.StrokePath(uichart.Line(r, xs, ys, uichart.CurveMonotone), 2.5, accent)
			// 数据点：有记录的桶才画实心点；最高点稍大并加白 / 卡片底描边。
			for i, b := range series.Buckets {
				if b.Count == 0 {
					continue
				}
				cx, cy := uichart.X(r, xs[i]), uichart.Y(r, ys[i])
				if i == maxIdx {
					p.Fill(ui.Rect{X: cx - 5, Y: cy - 5, W: 10, H: 10}, tok.Background, 5)
					p.Fill(ui.Rect{X: cx - 3.5, Y: cy - 3.5, W: 7, H: 7}, accent, 3.5)
				} else {
					p.Fill(ui.Rect{X: cx - 3.5, Y: cy - 3.5, W: 7, H: 7}, tok.Background, 3.5)
					p.Fill(ui.Rect{X: cx - 2.3, Y: cy - 2.3, W: 4.6, H: 4.6}, accent, 2.3)
				}
			}
		})

		// 选点叠加层：竖向指示线 + 加大的圆点（随 chartSel 重建）。
		area.Children(func() {
			ui.Dynamic(func() {
				i := sel.Get()
				if i < 0 || i >= n {
					return
				}
				fx := xAt(i)
				fy := y.At(series.Buckets[i].Value)
				ui.Box().Style(
					s.Position(s.Absolute),
					s.Left(s.Percent(100*fx)), s.Top(0), s.Bottom(0), s.Width(1),
					s.Background(accent.Alpha(0.4)),
				)
				ui.Box().Style(
					s.Position(s.Absolute),
					s.Width(16), s.Height(16), s.Radius(8),
					s.Left(s.Percent(100*fx)), s.Top(s.Percent(100*(1-fy))),
					s.MarginLeft(-8), s.MarginTop(-8),
					s.Background(tok.Background), s.BorderWidth(3), s.BorderColor(accent),
				)
			})
		})

		// 点按 / 拖动 / 鼠标划过：选最近的桶；离开后保留选择，方便读数和截图。
		area.OnPointer(func(ev ui.PointerEvent) {
			if ev.Button != 0 || (ev.Kind != ui.PointerPress && ev.Kind != ui.PointerMove) {
				return
			}
			if w := area.Bounds().W; w > 0 {
				if i := uichart.Nearest(fracs, ev.X/w); i >= 0 {
					selectPoint(i, false)
				}
			}
		})
		// 键盘读数：← → 逐点移动，Home / End 到首尾，Esc 清除，Enter / Space 开始选点。
		area.Focusable().OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 {
				return false
			}
			cur := sel.Peek()
			switch k.Key {
			case ui.KeyRight:
				if cur < 0 {
					selectPoint(0, true)
				} else if cur < n-1 {
					selectPoint(cur+1, true)
				}
				return true
			case ui.KeyLeft:
				if cur < 0 {
					selectPoint(n-1, true)
				} else if cur > 0 {
					selectPoint(cur-1, true)
				}
				return true
			case ui.KeyHome:
				selectPoint(0, true)
				return true
			case ui.KeyEnd:
				selectPoint(n-1, true)
				return true
			case ui.KeyEnter, ui.KeySpace:
				if cur < 0 {
					selectPoint(0, true)
				}
				return true
			case ui.KeyEscape:
				if cur < 0 {
					return false
				}
				sel.Set(-1)
				return true
			}
			return false
		})
		area.Role(ui.RoleImage).Label(series.Theme.Name + "趋势图")
		area.Description(func() string {
			i := sel.Get()
			if i >= 0 && i < n {
				return overview + " 当前选中：" + pointDesc(i) + "。"
			}
			return overview
		})
	})
	plot.Style(s.Width(s.Fill), s.Height(214))
	return plot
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
				pill(name, accent, accent.Alpha(0.16))
				summary := "无打卡记录"
				if b.Count > 0 {
					summary = fmt.Sprintf("%s %s · 打卡 %d 次", formatValue(b.Value), series.Theme.Unit, b.Count)
				}
				ui.Text(summary).Style(
					s.FontSize(13), s.FontWeight(600), s.TextColor(tok.Text),
				)
				ui.Box().Style(s.Grow(1))
				textButton("清除", "清除选点", tok.TextSecondary, func() { a.chartSel.Set(-1) })
			})
		})
	})
	return holder
}
