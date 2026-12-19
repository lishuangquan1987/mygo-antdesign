package antmobile

import (
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Calendar / CalendarRange / CalendarPicker / CalendarPickerView
// （antd-mobile v5.43.0 Experimental，docs/design/16 §6.8）。
//
// Experimental — 对齐 antd-mobile v5.43.0 实验性接口，后续可能随上游调整。
// 月视图自建：周日起始的 7 列网格、顶部月份切换、min/max 可选范围与
// 单日（Calendar）/ 区间（CalendarRange）两种选择模式；CalendarPicker
// 为居中弹层形态（弹层关闭由选择回调驱动）。

// 月视图尺寸（组件基准）。
const (
	calendarCellDIP = 36 // 日期格（及上下月按钮）边长
	calendarWeekRow = 24 // 周标题行高
)

// CalendarOption 定制日历。
type CalendarOption func(*calendarConfig)

type calendarConfig struct {
	onChoose func(day time.Time)
	onRange  func(start, end time.Time)
	title    string
	minDate  time.Time
	maxDate  time.Time
}

// CalendarOnChoose 选择日期回调（单日模式）。
func CalendarOnChoose(fn func(day time.Time)) CalendarOption {
	return func(c *calendarConfig) { c.onChoose = fn }
}

// CalendarOnRange 区间选择完成回调（区间模式第二次点击后触发，
// 已按先后排序并按天归零）。
func CalendarOnRange(fn func(start, end time.Time)) CalendarOption {
	return func(c *calendarConfig) { c.onRange = fn }
}

// CalendarTitle 弹层标题。
func CalendarTitle(text string) CalendarOption { return func(c *calendarConfig) { c.title = text } }

// CalendarMinDate 可选最小日期（含当天；零值不限制）。
func CalendarMinDate(d time.Time) CalendarOption {
	return func(c *calendarConfig) { c.minDate = d }
}

// CalendarMaxDate 可选最大日期（含当天；零值不限制）。
func CalendarMaxDate(d time.Time) CalendarOption {
	return func(c *calendarConfig) { c.maxDate = d }
}

func parseCalendarOptions(opts []CalendarOption) calendarConfig {
	cfg := calendarConfig{}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	return cfg
}

// Calendar 独立月视图（单日选择；值为 time.Time 信号）：
//
//	day := ui.NewSignal(time.Now())
//	antmobile.Calendar(day,
//	    antmobile.CalendarOnChoose(func(d time.Time) { /* 选中某天 */ }))
func Calendar(day *ui.Signal[time.Time], opts ...CalendarOption) ui.Element {
	if day == nil {
		panic("antmobile.Calendar: day signal must not be nil")
	}
	cfg := parseCalendarOptions(opts)
	return calendarView(day, nil, cfg)
}

// CalendarRange 区间月视图（起止各一个 time.Time 信号）：
// 第一次点击设定起点（暂停在单日高亮，不触发回调），第二次点击设定
// 终点并按先后排序后触发 CalendarOnRange；完成后再点击则开启新一轮
// 选择。初始信号可传入已有区间（相同时视为未完成的新选择起点）。
//
//	start, end := ui.NewSignal(time.Now()), ui.NewSignal(time.Now())
//	antmobile.CalendarRange(start, end,
//	    antmobile.CalendarOnRange(func(s, e time.Time) { /* 完整区间 */ }))
func CalendarRange(start, end *ui.Signal[time.Time], opts ...CalendarOption) ui.Element {
	if start == nil {
		panic("antmobile.CalendarRange: start signal must not be nil")
	}
	if end == nil {
		panic("antmobile.CalendarRange: end signal must not be nil")
	}
	cfg := parseCalendarOptions(opts)
	return calendarView(start, end, cfg)
}

// calendarView 月视图主体；end 非 nil 时进入区间选择模式。
func calendarView(day, end *ui.Signal[time.Time], cfg calendarConfig) ui.Element {
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	sp := tok.Spacing
	l := loc()

	seed := day.Peek()
	if seed.IsZero() && end != nil {
		seed = end.Peek()
	}
	if seed.IsZero() {
		seed = time.Now()
	}
	cursor := ui.NewSignal(monthStartOf(seed))
	// 外部把值改到其它月份时，视图跟随（翻月浏览本身不写值，不受影响）。
	ui.Watch(day.Get, func(v, _ time.Time) {
		if v.IsZero() {
			return
		}
		if ms := monthStartOf(v); ms != cursor.Peek() {
			cursor.Set(ms)
		}
	})

	minD, maxD := dateOnlyOf(cfg.minDate), dateOnlyOf(cfg.maxDate)
	disabled := func(d time.Time) bool {
		if !minD.IsZero() && d.Before(minD) {
			return true
		}
		if !maxD.IsZero() && d.After(maxD) {
			return true
		}
		return false
	}

	// 区间选择进行中状态（首次点起点 → 第二次点终点；闭包只在点击回调中读写）。
	picking := false
	var lastStart time.Time
	pick := func(d time.Time) {
		if end == nil {
			day.Set(d)
			if cfg.onChoose != nil {
				cfg.onChoose(d)
			}
			return
		}
		// 起点被外部改写时放弃进行中的选择，按新一轮处理。
		if picking && !dateOnlyOf(day.Peek()).Equal(lastStart) {
			picking = false
		}
		if !picking {
			picking = true
			lastStart = d
			day.Set(d)
			end.Set(d)
			return
		}
		st, en := dateOnlyOf(day.Peek()), d
		if en.Before(st) {
			st, en = en, st
		}
		picking = false
		day.Set(st)
		end.Set(en)
		if cfg.onRange != nil {
			cfg.onRange(st, en)
		}
	}

	card := ui.Column().Style(
		s.Background(tok.Background),
		s.Radius(tok.RadiusM),
		s.AlignSelf(s.Stretch),
		s.Padding(sp*2),
		s.Gap(sp),
		s.Shrink(1),
	)
	card.Children(func() {
		ui.Dynamic(func() {
			cur := cursor.Get()
			start := dateOnlyOf(day.Get())
			var endD time.Time
			if end != nil {
				endD = dateOnlyOf(end.Get())
			}

			// 头部：上月 / 月标题 / 下月。
			monthFmt := l.CalendarMonthFormat
			if monthFmt == "" {
				monthFmt = DefaultLocale().CalendarMonthFormat
			}
			header := ui.Row().Style(
				s.AlignSelf(s.Stretch),
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
			)
			header.Children(func() {
				prev := ui.ButtonBase().Style(
					s.Width(calendarCellDIP), s.Height(calendarCellDIP),
					s.Background(s.Transparent), s.Radius(tok.RadiusS),
					s.Align(s.Center), s.Justify(s.Center),
					s.Pressed(s.Background(tok.Box)),
				)
				prev.Label(l.CalendarPrevMonth)
				prev.Children(func() {
					Icon(IconLeftOutline, IconColor(tok.Text), IconSizeDIP(tok.FontSize(8)))
				})
				prev.OnClick(func() {
					cursor.Set(cursor.Peek().AddDate(0, -1, 0))
				})
				ui.Text(cur.Format(monthFmt)).Style(
					s.TextColor(tok.Text),
					s.FontSize(tok.FontSize(10)),
					s.FontWeight(600),
				)
				next := ui.ButtonBase().Style(
					s.Width(calendarCellDIP), s.Height(calendarCellDIP),
					s.Background(s.Transparent), s.Radius(tok.RadiusS),
					s.Align(s.Center), s.Justify(s.Center),
					s.Pressed(s.Background(tok.Box)),
				)
				next.Label(l.CalendarNextMonth)
				next.Children(func() {
					Icon(IconRightOutline, IconColor(tok.Text), IconSizeDIP(tok.FontSize(8)))
				})
				next.OnClick(func() {
					cursor.Set(cursor.Peek().AddDate(0, 1, 0))
				})
			})

			// 周标题（周日起始）。
			weekdays := l.CalendarWeekdays
			if len(weekdays) < 7 {
				weekdays = DefaultLocale().CalendarWeekdays
			}
			week := ui.Row().Style(s.AlignSelf(s.Stretch))
			week.Children(func() {
				for i := 0; i < 7; i++ {
					label := weekdays[i]
					cell := ui.Box().Style(
						s.Grow(1), s.Height(calendarWeekRow),
						s.Align(s.Center), s.Justify(s.Center),
					)
					cell.Children(func() {
						ui.Text(label).Style(
							s.TextColor(tok.Weak),
							s.FontSize(tok.FontSize(8)),
						)
					})
				}
			})

			// 日期网格：只渲染本月日期，前后补位留空（保持 7 列对齐）。
			year, month := cur.Year(), cur.Month()
			firstWeekday := int(time.Date(year, month, 1, 0, 0, 0, 0, cur.Location()).Weekday())
			days := time.Date(year, month+1, 0, 0, 0, 0, 0, cur.Location()).Day()
			rows := (firstWeekday + days + 6) / 7
			grid := ui.Column().Style(s.AlignSelf(s.Stretch))
			grid.Children(func() {
				for w := 0; w < rows; w++ {
					line := ui.Row().Style(s.AlignSelf(s.Stretch))
					line.Children(func() {
						for col := 0; col < 7; col++ {
							idx := w*7 + col - firstWeekday
							cell := ui.Box().Style(
								s.Grow(1), s.Height(calendarCellDIP),
								s.Align(s.Center), s.Justify(s.Center),
							)
							if idx < 0 || idx >= days {
								continue
							}
							d := time.Date(year, month, idx+1, 0, 0, 0, 0, cur.Location())
							isStart := d.Equal(start) && !start.IsZero()
							isEnd := !endD.IsZero() && d.Equal(endD)
							inRange := end != nil && !start.IsZero() && !endD.IsZero() &&
								!endD.Equal(start) && d.After(start) && d.Before(endD)
							cell.Children(func() {
								btn := ui.ButtonBase().Style(
									s.Width(calendarCellDIP), s.Height(calendarCellDIP),
									s.Radius(calendarCellDIP/2),
									s.Background(s.Transparent),
									s.Align(s.Center), s.Justify(s.Center),
								)
								color := tok.Text
								switch {
								case isStart || isEnd:
									btn.Style(
										s.Background(tok.Primary),
										s.Pressed(s.Background(tok.Primary)),
									)
									color = tok.TextLightSolid
								case inRange:
									btn.Style(
										s.Background(tok.Primary.Alpha(0.12)),
										s.Pressed(s.Background(tok.Primary.Alpha(0.2))),
									)
									color = tok.Primary
								default:
									btn.Style(s.Pressed(s.Background(tok.Box)))
								}
								disabledDay := disabled(d)
								if disabledDay {
									btn.Style(s.Opacity(0.4))
								}
								btn.Children(func() {
									ui.Text(strconv.Itoa(d.Day())).Style(
										s.TextColor(color),
										s.FontSize(tok.FontSizeMain),
									)
								})
								if !disabledDay {
									dd := d
									btn.OnClick(func() { pick(dd) })
								}
							})
						}
					})
				}
			})
		})
	})
	return card
}

// CalendarPickerView 内嵌月视图（值由 time.Time 信号绑定）：
//
//	day := ui.NewSignal(time.Now())
//	antmobile.CalendarPickerView(day)
func CalendarPickerView(day *ui.Signal[time.Time], opts ...CalendarOption) ui.Element {
	if day == nil {
		panic("antmobile.CalendarPickerView: day signal must not be nil")
	}
	return Calendar(day, opts...)
}

// CalendarPicker 日历选择弹层（open 由 bool 信号绑定；选择即关闭）：
//
//	open := ui.NewSignal(false)
//	day := ui.NewSignal(time.Now())
//	antmobile.CalendarPicker(open, day)
func CalendarPicker(open *ui.Signal[bool], day *ui.Signal[time.Time], opts ...CalendarOption) ui.Element {
	if open == nil {
		panic("antmobile.CalendarPicker: open signal must not be nil")
	}
	if day == nil {
		panic("antmobile.CalendarPicker: day signal must not be nil")
	}
	cfg := parseCalendarOptions(opts)
	onChoose := cfg.onChoose
	cfg.onChoose = func(t time.Time) {
		open.Set(false)
		if onChoose != nil {
			onChoose(t)
		}
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	title := cfg.title
	return Popup(open, func() {
		if title == "" {
			CalendarPickerView(day, withCalendar(cfg)...)
			return
		}
		col := ui.Column().Style(
			s.Background(tok.Background),
			s.Radius(tok.RadiusM),
			s.AlignSelf(s.Stretch),
			s.Shrink(1),
		)
		col.Children(func() {
			ui.Text(title).Style(
				s.TextColor(tok.Text),
				s.FontSize(tok.FontSize(10)),
				s.FontWeight(600),
				s.Padding(tok.Spacing*3),
				s.AlignSelf(s.Center),
			)
			CalendarPickerView(day, withCalendar(cfg)...)
		})
	}, PopupPositionOf(PopupCenter))
}

// withCalendar 把 cfg 转为 CalendarPickerView 的选项切片。
func withCalendar(cfg calendarConfig) []CalendarOption {
	var out []CalendarOption
	if cfg.onChoose != nil {
		out = append(out, CalendarOnChoose(cfg.onChoose))
	}
	if cfg.onRange != nil {
		out = append(out, CalendarOnRange(cfg.onRange))
	}
	if !cfg.minDate.IsZero() {
		out = append(out, CalendarMinDate(cfg.minDate))
	}
	if !cfg.maxDate.IsZero() {
		out = append(out, CalendarMaxDate(cfg.maxDate))
	}
	return out
}

// monthStartOf 返回 t 所在月份的 1 日零点（保留时区）。
func monthStartOf(t time.Time) time.Time {
	y, m, _ := t.Date()
	return time.Date(y, m, 1, 0, 0, 0, 0, t.Location())
}

// dateOnlyOf 按天归零（零值保持零值）。
func dateOnlyOf(t time.Time) time.Time {
	if t.IsZero() {
		return time.Time{}
	}
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}
