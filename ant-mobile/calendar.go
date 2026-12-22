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
// 两套月视图均按 antd-mobile 源码与样式精确实现：
//   - Calendar / CalendarRange：calendar.css（顶部年月切换、星期行 45px、
//     6×7 网格含相邻月灰字、格高 48、选中整格主色、开始/结束 4px 圆角）；
//   - CalendarPickerView / Range：calendar-picker-view.css（顶部标题 12px
//     内边距 + 45px 星期行 + 64vh 滚动月列表、吸顶月标题 8×20 灰底、格高
//     55、区间内浅主色 rgba(primary,.1)、两端主色 + 4px 圆角、顶部「今日 /
//     开始 / 结束 / 开始/结束」9px 标签）；
//   - CalendarPicker / Range：底部弹层（圆角 8、关闭按钮、确认页脚）。

// 月视图尺寸（组件基准）。
const (
	calendarCellDIP        = float32(48) // 旧 Calendar 日期格高
	calendarWeekMarkDIP    = float32(45) // 星期标题行高
	calendarPickerCellDIP  = float32(55) // CalendarPickerView 日期格高
	calendarPickerBodyRate = float32(0.64)
	calendarPickerMinRate  = float32(0.8)
)

// 月切换箭头（取自 antd-mobile calendar/arrow-left(-double).js 的 SVG 路径）。
const (
	calendarArrowLeftSVG   = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 44 44"><g transform="translate(12,4)" fill="currentColor" fill-rule="nonzero"><path d="M19.4833058,2.71985611 L3.53051139,17.0699744 C3.0173831,17.5315665 2.97522952,18.3220903 3.43630803,18.8357433 L3.43630796,18.8357432 C3.46601289,18.8688164 3.49745845,18.9002801 3.53051133,18.9300007 L19.4833057,33.2801611 C20.1234001,33.8559077 20.1759552,34.8420707 19.6007967,35.4827774 C19.0256382,36.1235263 18.0404824,36.1761351 17.400388,35.6003885 L1.44759367,21.2502703 L1.4475933,21.25027 C1.33208743,21.1463692 1.22220259,21.036372 1.11840792,20.920748 C-0.49302969,19.1256817 -0.345639536,16.3628317 1.4475933,14.7497465 L17.4003877,0.399628282 C18.0404821,-0.176160428 19.0256378,-0.123509422 19.6007963,0.517239417 C20.1759548,1.1579461 20.1233997,2.14410915 19.4833053,2.7198557 L19.4833058,2.71985611 Z"/></g></svg>`
	calendarArrowDoubleSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 44 44"><g transform="translate(7,4)" fill="currentColor" fill-rule="nonzero"><path d="M19.4833058,2.71985611 L3.53051139,17.0699744 C3.0173831,17.5315665 2.97522952,18.3220903 3.43630803,18.8357433 L3.43630796,18.8357432 C3.46601289,18.8688164 3.49745845,18.9002801 3.53051133,18.9300007 L19.4833057,33.2801611 C20.1234001,33.8559077 20.1759552,34.8420707 19.6007967,35.4827774 C19.0256382,36.1235263 18.0404824,36.1761351 17.400388,35.6003885 L1.44759367,21.2502703 L1.4475933,21.25027 C1.33208743,21.1463692 1.22220259,21.036372 1.11840792,20.920748 C-0.49302969,19.1256817 -0.345639536,16.3628317 1.4475933,14.7497465 L17.4003877,0.399628282 C18.0404821,-0.176160428 19.0256378,-0.123509422 19.6007963,0.517239417 C20.1759548,1.1579461 20.1233997,2.14410915 19.4833053,2.7198557 L19.4833058,2.71985611 Z"/><path d="M19.5305114,17.0699744 C19.0173831,17.5315665 18.9752295,18.3220903 19.436308,18.8357433 C19.4660129,18.8688164 19.4974585,18.9002801 19.5305113,18.9300007 L29.4833057,27.2801611 C30.1234001,27.8559077 30.1759552,28.8420707 29.6007967,29.4827774 C29.0256382,30.1235263 28.0404824,30.1761351 27.400388,29.6003885 L17.4475937,21.2502703 C17.3320874,21.1463692 17.2222026,21.036372 17.1184079,20.920748 C15.5069703,19.1256817 15.6543605,16.3628317 17.4475933,14.7497465 L27.4003877,6.39962828 C28.0404821,5.82383957 29.0256378,5.87649058 29.6007963,6.51723942 C30.1759548,7.1579461 30.1233997,8.14410915 29.4833053,8.7198557 L19.5305114,17.0699744 Z"/></g></svg>`
)

// CalendarOption 定制日历。
type CalendarOption func(*calendarConfig)

type calendarConfig struct {
	onChoose   func(day time.Time)
	onRange    func(start, end time.Time)
	title      string
	minDate    time.Time
	maxDate    time.Time
	allowClear bool

	weekStart     time.Weekday
	cellHeightDIP float32
	renderLabel   func(day time.Time) ui.Element
	hideHeader    bool
	dayAriaLabel  func(day time.Time) string
	month         *ui.Signal[time.Time]
	onMonthChange func(month time.Time)
	today         time.Time
}

// CalendarOnChoose 单日选择回调（Calendar 即时回调；CalendarPicker 在
// 点击确认时回调，清空时传零值 time.Time{}）。
func CalendarOnChoose(fn func(day time.Time)) CalendarOption {
	return func(c *calendarConfig) { c.onChoose = fn }
}

// CalendarOnRange 区间选择完成回调（区间模式第二次点击后触发，已按先后
// 排序并按天归零；清空时回调两个零值）。
func CalendarOnRange(fn func(start, end time.Time)) CalendarOption {
	return func(c *calendarConfig) { c.onRange = fn }
}

// CalendarTitle 弹层 / CalendarPickerView 顶部标题。
func CalendarTitle(text string) CalendarOption { return func(c *calendarConfig) { c.title = text } }

// CalendarMinDate 可选最小日期（含当天；零值不限制）。
func CalendarMinDate(d time.Time) CalendarOption {
	return func(c *calendarConfig) { c.minDate = d }
}

// CalendarMaxDate 可选最大日期（含当天；零值不限制）。
func CalendarMaxDate(d time.Time) CalendarOption {
	return func(c *calendarConfig) { c.maxDate = d }
}

// CalendarAllowClear 再次点击已选日期是否清空（默认开，与 antd-mobile 一致）。
func CalendarAllowClear(b bool) CalendarOption {
	return func(c *calendarConfig) { c.allowClear = b }
}

// CalendarWeekStart 每周起始日（默认 time.Sunday；越界值按周日处理）。
// 旋转星期标题行并调整网格列偏移，作用于 Calendar / CalendarRange 月视图
// 以及 CalendarPickerView（含 CalendarPicker 弹层内的月列表）。
func CalendarWeekStart(day time.Weekday) CalendarOption {
	return func(c *calendarConfig) { c.weekStart = day }
}

// CalendarCellHeightDIP 覆盖 Calendar / CalendarRange 月视图日期格的固定高度
// （DIP，默认 48；<=0 使用默认值）。搭配 CalendarRenderLabel 展示多行标签
// 时可增高（如 64）。不作用于 CalendarPickerView 列表视图（固定 55）。
func CalendarCellHeightDIP(dip float32) CalendarOption {
	return func(c *calendarConfig) { c.cellHeightDIP = dip }
}

// CalendarRenderLabel 自定义 Calendar / CalendarRange 月视图日期数字下方的
// 标签（类似 antd-mobile renderLabel）。对月视图全部 42 个日期格（含相邻月
// 日期、禁用日期）调用，返回的元素成为该日期格的子元素，取代默认的 12DIP
// 空占位行；返回零值 ui.Element 时保留空占位。调用发生在日期格列内，返回
// 元素应在回调内创建。标签与日期数字一起被裁剪在固定高度的日期格内；需要
// 更多行请同时调大 CalendarCellHeightDIP。不作用于 CalendarPickerView 列表视图。
func CalendarRenderLabel(fn func(day time.Time) ui.Element) CalendarOption {
	return func(c *calendarConfig) { c.renderLabel = fn }
}

// CalendarHideHeader 隐藏 Calendar / CalendarRange 月视图内置头部（上一年 /
// 上月 / 年月标题 / 下月 / 下一年），默认 false。星期标题行与日期网格仍渲染。
// 不作用于 CalendarPickerView 列表视图。隐藏后组件不再提供月份标题，调用方
// 需要在外部提供月份标题（可见文本或可访问名），否则读屏用户会失去月份上下文。
func CalendarHideHeader(b bool) CalendarOption {
	return func(c *calendarConfig) { c.hideHeader = b }
}

// CalendarDayAriaLabel 自定义 Calendar / CalendarRange 月视图日期格的朗读名
// （aria-label）；默认 nil 保持 ISO 日期 "2006-01-02"。回调返回空串时回退到
// 默认 ISO 日期。日期格仍为 button 角色并保留选中 / 禁用语义；不作用于
// CalendarPickerView 列表视图。
func CalendarDayAriaLabel(fn func(day time.Time) string) CalendarOption {
	return func(c *calendarConfig) { c.dayAriaLabel = fn }
}

// CalendarMonth 把 Calendar / CalendarRange 月视图的可见月份绑定到外部信号
// （值按 monthStartOf 归一为当月 1 日零点）。默认 nil：组件自管可见月份，并
// 继续跟随 day 信号自动翻月。非 nil 时以该信号为游标，不再自动跟随 day；
// 信号初始为零值会按 day（区间取 start，为零再取 end，仍为零取当前时间）
// 所在月份初始化，非零初值保留。内置头部翻页、点击相邻月日期与跨月方向键
// 会 Set 该信号；外部直接 Set 也会刷新可见月份。
// 不要把该信号与 day（或区间的 start / end）设为同一个信号：跨月方向键与
// 相邻月点击写回可见月份时会同时改写被复用的选中值。零值只在初始化时按
// day / 当前日播种；运行中被重置为零时仍显示初始播种月份。
func CalendarMonth(month *ui.Signal[time.Time]) CalendarOption {
	return func(c *calendarConfig) { c.month = month }
}

// CalendarOnMonthChange 可见月份因内置交互变化时的回调（上一年 / 上月 /
// 下月 / 下一年、点击相邻月日期、跨月方向键），参数为变化后月份的 1 日零点。
// 外部直接改写 CalendarMonth（或 day 外部变更触发自动翻月）不触发；组件
// 自管可见月份时同样触发。默认 nil。
func CalendarOnMonthChange(fn func(month time.Time)) CalendarOption {
	return func(c *calendarConfig) { c.onMonthChange = fn }
}

// CalendarToday 指定「今天」的日期（裸 time.Time，按天归零；零值 = 真实
// time.Now）。用于固定测试 / 截图时钟或应用自有 now 来源，使日期格的今日
// 高亮与 CalendarPickerView 的默认可见月份（当月 .. +6 月）都可确定复现。
func CalendarToday(day time.Time) CalendarOption {
	return func(c *calendarConfig) { c.today = day }
}

// calendarTodayOf 返回配置的今天；未配置时回退真实 time.Now。
func calendarTodayOf(cfg calendarConfig) time.Time {
	if cfg.today.IsZero() {
		return dateOnlyOf(time.Now())
	}
	return dateOnlyOf(cfg.today)
}

func parseCalendarOptions(opts []CalendarOption) calendarConfig {
	cfg := calendarConfig{allowClear: true}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	return cfg
}

// calendarSelector 封装单日 / 区间选择的点击状态机（两种月视图共用）。
type calendarSelector struct {
	start, end *ui.Signal[time.Time] // end == nil 为单日模式
	cfg        *calendarConfig
	picking    bool
	lastStart  time.Time
}

func (sc *calendarSelector) single() bool { return sc.end == nil }

// click 处理点击某天（d 已按天归零）。
func (sc *calendarSelector) click(d time.Time) {
	if sc.single() {
		cur := dateOnlyOf(sc.start.Peek())
		if sc.cfg.allowClear && !cur.IsZero() && sameCalendarDay(cur, d) {
			sc.start.Set(time.Time{})
			if sc.cfg.onChoose != nil {
				sc.cfg.onChoose(time.Time{})
			}
			return
		}
		sc.start.Set(d)
		if sc.cfg.onChoose != nil {
			sc.cfg.onChoose(d)
		}
		return
	}
	start, end := dateOnlyOf(sc.start.Peek()), dateOnlyOf(sc.end.Peek())
	// 外部改写起点时放弃进行中的选择。
	if sc.picking && !sameCalendarDay(start, sc.lastStart) {
		sc.picking = false
	}
	hasRange := !start.IsZero() && !end.IsZero()
	if sc.cfg.allowClear && hasRange && sameCalendarDay(start, end) && sameCalendarDay(start, d) {
		sc.picking = false
		sc.start.Set(time.Time{})
		sc.end.Set(time.Time{})
		if sc.cfg.onRange != nil {
			sc.cfg.onRange(time.Time{}, time.Time{})
		}
		return
	}
	if !hasRange || !sc.picking {
		sc.picking = true
		sc.lastStart = d
		sc.start.Set(d)
		sc.end.Set(d)
		return
	}
	a, b := start, d
	if calendarDayBefore(b, a) {
		a, b = b, a
	}
	sc.picking = false
	sc.start.Set(a)
	sc.end.Set(b)
	if sc.cfg.onRange != nil {
		sc.cfg.onRange(a, b)
	}
}

// monthDisabled 报告日期是否在 min/max 之外（按日历字段比较，不比较具体时刻）。
func monthDisabled(d, minD, maxD time.Time) bool {
	if !minD.IsZero() && calendarDayBefore(d, minD) {
		return true
	}
	if !maxD.IsZero() && calendarDayAfter(d, maxD) {
		return true
	}
	return false
}

// sameCalendarDay reports whether a and b name the same civil day, ignoring
// their Location and time of day. min/max bounds and selected values may come
// from UTC-parsed timestamps while the grid is built in a local zone; comparing
// the calendar fields keeps "含当天" true across locations.
func sameCalendarDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

// calendarDayBefore reports whether a is an earlier civil day than b.
func calendarDayBefore(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	if ay != by {
		return ay < by
	}
	if am != bm {
		return am < bm
	}
	return ad < bd
}

// calendarDayAfter reports whether a is a later civil day than b.
func calendarDayAfter(a, b time.Time) bool { return calendarDayBefore(b, a) }

func calendarWeekdays() []string {
	wd := loc().CalendarWeekdays
	if len(wd) < 7 {
		wd = DefaultLocale().CalendarWeekdays
	}
	return wd
}

// calendarWeekStartOf 归一每周起始日：零值即周日，越界值回退到周日。
func calendarWeekStartOf(day time.Weekday) time.Weekday {
	if day < time.Sunday || day > time.Saturday {
		return time.Sunday
	}
	return day
}

// Calendar 独立月视图（单日选择；值由 time.Time 信号绑定）：
//
//	day := ui.NewSignal(time.Now())
//	antmobile.Calendar(day,
//	    antmobile.CalendarOnChoose(func(d time.Time) { /* 选中某天 */ }))
func Calendar(day *ui.Signal[time.Time], opts ...CalendarOption) ui.Element {
	if day == nil {
		panic("antmobile.Calendar: day signal must not be nil")
	}
	cfg := parseCalendarOptions(opts)
	return legacyCalendar(day, nil, cfg)
}

// CalendarRange 区间月视图（起止各一个 time.Time 信号）：两次点击成区间，
// 完成后再次点击开启新一轮选择（与 antd-mobile Calendar range 一致）。
func CalendarRange(start, end *ui.Signal[time.Time], opts ...CalendarOption) ui.Element {
	if start == nil {
		panic("antmobile.CalendarRange: start signal must not be nil")
	}
	if end == nil {
		panic("antmobile.CalendarRange: end signal must not be nil")
	}
	cfg := parseCalendarOptions(opts)
	return legacyCalendar(start, end, cfg)
}

// legacyCalendar 实现 antd-mobile Calendar（calendar.css）：6×7 网格含
// 相邻月日期（灰字、可点切换月份），顶部上一年 / 上月 / 标题 / 下月 / 下一年。
func legacyCalendar(day, end *ui.Signal[time.Time], cfg calendarConfig) ui.Element {
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	sel := &calendarSelector{start: day, end: end, cfg: &cfg}
	l := loc()

	seed := day.Peek()
	if seed.IsZero() && end != nil {
		seed = end.Peek()
	}
	if seed.IsZero() {
		seed = calendarTodayOf(cfg)
	}
	seedMonth := monthStartOf(seed)
	var cursor *ui.Signal[time.Time]
	if cfg.month != nil {
		// 外部绑定可见月份：零值初值按选中日（或当前时间）所在月份播种，
		// 非零初值保留；由该信号决定可见月份，因此不再让 day 自动翻月。
		cursor = cfg.month
		// 视图构建期不能直接写信号（mygo vet）。零值播种放在 Watch 的 apply 里；
		// Watch 会立即跑首次 apply，并在信号被外部重置为零值时重新播种。
		ui.Watch(cursor.Get, func(v, _ time.Time) {
			if v.IsZero() {
				cursor.Set(seedMonth)
			}
		})
	} else {
		cursor = ui.NewSignal(seedMonth)
		ui.Watch(day.Get, func(v, _ time.Time) {
			if v.IsZero() {
				return
			}
			if ms := monthStartOf(v); ms != cursor.Peek() {
				cursor.Set(ms)
			}
		})
	}
	// setMonth 是内置翻月（头部按钮 / 相邻月日期 / 跨月方向键）的统一入口：
	// 归一为月初写入 cursor，并在可见月实际变化时触发 CalendarOnMonthChange。
	// 外部直接改写 CalendarMonth 不经过这里，因此不会触发回调。
	setMonth := func(month time.Time) {
		ms := monthStartOf(month)
		prev := monthStartOf(cursor.Peek())
		cursor.Set(ms)
		if cfg.onMonthChange != nil && !prev.Equal(ms) {
			cfg.onMonthChange(ms)
		}
	}
	weekStart := calendarWeekStartOf(cfg.weekStart)
	cellH := calendarCellDIP
	if cfg.cellHeightDIP > 0 {
		cellH = cfg.cellHeightDIP
	}
	minD, maxD := dateOnlyOf(cfg.minDate), dateOnlyOf(cfg.maxDate)
	today := calendarTodayOf(cfg)
	// 键盘方向键跨月时先切换 cursor，再等 Dynamic 重建完网格后聚焦目标格。
	cellsByDate := map[time.Time]ui.Element{}
	var pendingTarget time.Time

	root := ui.Column().Style(
		s.AlignSelf(s.Stretch),
		s.Background(tok.Background),
	)
	root.Children(func() {
		ui.Dynamic(func() {
			cur := cursor.Get()
			if cur.IsZero() {
				// 外部把 CalendarMonth 写回零值时仍展示有效月份。
				cur = seedMonth
			}
			cur = monthStartOf(cur)
			start := dateOnlyOf(day.Get())
			var endD time.Time
			if end != nil {
				endD = dateOnlyOf(end.Get())
			}
			year, month := cur.Year(), cur.Month()
			cellsByDate = map[time.Time]ui.Element{}

			// 头部：padding-top 4；按钮 padding 4px 8px，箭头高 22。
			// CalendarHideHeader 为 true 时整个头部不构建（星期行与网格保留）。
			if !cfg.hideHeader {
				header := ui.Row().Style(
					s.AlignSelf(s.Stretch),
					s.Align(s.Center),
					s.Justify(s.SpaceBetween),
					s.PaddingTop(dip4),
				)
				arrowBtn := func(label, svg string, rotate bool, onClick func()) {
					btn := ui.ButtonBase().Style(
						s.Background(s.Transparent),
						s.Padding(dip4, dip8),
						s.Shrink(0),
					)
					btn.Label(label)
					btn.Children(func() {
						icon := Icon(svg, IconSizeDIP(22), IconColor(tok.Primary))
						if rotate {
							icon.Style(s.Rotate(180))
						}
					})
					btn.OnClick(onClick)
				}
				header.Children(func() {
					arrowBtn(l.CalendarPrevYear, calendarArrowDoubleSVG, false, func() {
						setMonth(cur.AddDate(-1, 0, 0))
					})
					arrowBtn(l.CalendarPrevMonth, calendarArrowLeftSVG, false, func() {
						setMonth(cur.AddDate(0, -1, 0))
					})
					monthFmt := l.CalendarMonthFormat
					if monthFmt == "" {
						monthFmt = DefaultLocale().CalendarMonthFormat
					}
					titleBox := ui.Box().Style(
						s.Grow(1), s.Shrink(1),
						s.Align(s.Center), s.Justify(s.Center),
					)
					titleBox.Children(func() {
						ui.Text(cur.Format(monthFmt)).Style(
							s.TextColor(tok.Text),
							s.FontSize(tok.FontSize(10)),
						)
					})
					arrowBtn(l.CalendarNextMonth, calendarArrowLeftSVG, true, func() {
						setMonth(cur.AddDate(0, 1, 0))
					})
					arrowBtn(l.CalendarNextYear, calendarArrowDoubleSVG, true, func() {
						setMonth(cur.AddDate(1, 0, 0))
					})
				})
			}

			// 星期行：高 45、底部 1px 线、字号 15、左右 8。
			weekdays := calendarWeekdays()
			mark := ui.Row().Style(
				s.AlignSelf(s.Stretch),
				s.Height(calendarWeekMarkDIP),
				s.Padding(0, dip8),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(tok.Border),
				s.Align(s.Center),
			)
			mark.Children(func() {
				for i := 0; i < 7; i++ {
					cell := ui.Box().Style(s.Grow(1), s.Shrink(1), s.Align(s.Center), s.Justify(s.Center))
					cell.Children(func() {
						ui.Text(weekdays[(int(weekStart)+i)%7]).Style(
							s.TextColor(tok.Text),
							s.FontSize(tok.FontSize(7)),
						)
					})
				}
			})

			// 日期网格：固定 6 行（42 格），含相邻月日期。
			first := time.Date(year, month, 1, 0, 0, 0, 0, cur.Location())
			// 表头从 weekStart（默认周日 = CalendarWeekdays[0]）开始：
			// offset = 1 号所在列（与 pickerCalendarView 同一套网格口径）。
			offset := (int(first.Weekday()) - int(weekStart) + 7) % 7
			gridStart := first.AddDate(0, 0, -offset)
			cells := ui.Column().Style(s.AlignSelf(s.Stretch), s.Padding(dip8, dip8, dip4))
			cells.Children(func() {
				for w := 0; w < 6; w++ {
					line := ui.Row().Style(s.AlignSelf(s.Stretch))
					line.Children(func() {
						for col := 0; col < 7; col++ {
							d := gridStart.AddDate(0, 0, w*7+col)
							inMonth := d.Month() == month && d.Year() == year
							disabledDay := monthDisabled(d, minD, maxD)
							isBegin := inMonth && !start.IsZero() && sameCalendarDay(d, start)
							isEnd := inMonth && !endD.IsZero() && sameCalendarDay(d, endD)
							isSelect := false
							if sel.single() {
								isSelect = isBegin || isEnd
							} else if inMonth && !start.IsZero() && !endD.IsZero() {
								isSelect = isBegin || isEnd || (calendarDayAfter(d, start) && calendarDayBefore(d, endD))
							}
							cell := ui.Box().Style(
								s.Grow(1), s.Shrink(1),
								s.Height(cellH),
								s.MarginBottom(dip4),
								s.Padding(dip2),
								s.AlignSelf(s.Stretch),
							)
							textColor := tok.Text
							if !inMonth || disabledDay {
								textColor = tok.Light
							}
							if inMonth && sameCalendarDay(d, today) && !isSelect {
								textColor = tok.Primary
							}
							// antd-mobile calendar.css：区间内所有选中日都是实底主色 +
							// 白字；仅 begin 左圆角、end 右圆角，中间日不加圆角
							// （浅主色 10% 是 CalendarPickerView 的样式，不用于 Calendar）。
							if isSelect {
								textColor = tok.TextLightSolid
								cell.Style(s.Background(tok.Primary))
								if isBegin && !isEnd {
									cell.Style(s.Radius(dip4, 0, 0, dip4))
								} else if isEnd && !isBegin {
									cell.Style(s.Radius(0, dip4, dip4, 0))
								} else if isBegin && isEnd {
									cell.Style(s.Radius(dip4))
								}
							}
							dd := dateOnlyOf(d)
							cell.Children(func() {
								col := ui.Column().Style(
									s.Width(s.Fill), s.Height(s.Fill),
									s.Align(s.Center),
									s.Justify(s.End),
									s.Overflow(s.Clip),
								)
								col.Children(func() {
									ui.Text(strconv.Itoa(d.Day())).Style(
										s.TextColor(textColor),
										s.FontSize(tok.FontSize(10)),
									)
									// 自定义标签（antd renderLabel）：在列内创建并取代
									// 默认 12DIP 空占位；零值 Element 回退到空占位。
									if cfg.renderLabel != nil {
										if label := cfg.renderLabel(dd); label.Valid() {
											return
										}
									}
									// 底部 12px 预留行（antd renderLabel 空）。
									ui.Box().Style(s.Height(dip12))
								})
							})
							ariaLabel := dd.Format("2006-01-02")
							if cfg.dayAriaLabel != nil {
								if custom := cfg.dayAriaLabel(dd); custom != "" {
									ariaLabel = custom
								}
							}
							cell.Role(ui.RoleButton).Label(ariaLabel).AccessSelected(isSelect)
							if disabledDay {
								cell.AccessDisabled(true)
							} else {
								cell.Focusable()
								inM := inMonth
								cell.OnClick(func() {
									if !inM {
										setMonth(dd)
									}
									sel.click(dd)
								})
								cell.OnKey(func(k ui.KeyEvent) bool {
									if k.Mods != 0 {
										return false
									}
									switch k.Key {
									case ui.KeyEnter, ui.KeySpace:
										if !inM {
											// 相邻月格：切月会重建整个 Dynamic，焦点
											// 按位置无法自动恢复；与跨月方向键共用
											// pendingTarget，重建后延后一帧聚焦该格。
											pendingTarget = dd
											setMonth(dd)
										}
										sel.click(dd)
										return true
									case ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown:
										delta := 0
										switch k.Key {
										case ui.KeyLeft:
											delta = -1
										case ui.KeyRight:
											delta = 1
										case ui.KeyUp:
											delta = -7
										case ui.KeyDown:
											delta = 7
										}
										target := dd.AddDate(0, 0, delta)
										if monthDisabled(target, minD, maxD) {
											return true
										}
										if target.Year() != year || target.Month() != month {
											pendingTarget = target
											setMonth(target)
										} else if el, ok := cellsByDate[target]; ok {
											el.Focus()
										}
										return true
									case ui.KeyHome, ui.KeyEnd:
										target := time.Date(year, month, 1, 0, 0, 0, 0, cur.Location())
										if k.Key == ui.KeyEnd {
											target = time.Date(year, month+1, 0, 0, 0, 0, 0, cur.Location())
										}
										if monthDisabled(target, minD, maxD) {
											return true
										}
										if el, ok := cellsByDate[target]; ok {
											el.Focus()
										}
										return true
									}
									return false
								})
								if inMonth {
									cellsByDate[dd] = cell
								}
							}
						}
					})
				}
			})
			// 跨月方向键：cursor 变化触发本 Dynamic 重建；重建完成后延后一帧
			// 聚焦目标格（此时新格已挂载；同月移动在 OnKey 里直接 Focus）。
			if !pendingTarget.IsZero() {
				f := pendingTarget
				if el, ok := cellsByDate[f]; ok {
					c.After(0, func() {
						pendingTarget = time.Time{}
						el.Focus()
					})
				}
			}
		})
	})
	return root
}

// CalendarPickerView 内嵌月列表（antd-mobile CalendarPickerView：顶部标题
// + 星期行 + 64vh 滚动月列表，默认从当月到未来 6 个月，含吸顶月标题与
// 「今日 / 开始 / 结束」标签）：
//
//	day := ui.NewSignal(time.Now())
//	antmobile.CalendarPickerView(day)
func CalendarPickerView(day *ui.Signal[time.Time], opts ...CalendarOption) ui.Element {
	if day == nil {
		panic("antmobile.CalendarPickerView: day signal must not be nil")
	}
	cfg := parseCalendarOptions(opts)
	return pickerCalendarView(day, nil, cfg)
}

// CalendarPickerViewRange 区间版 CalendarPickerView（起止两个信号）。
func CalendarPickerViewRange(start, end *ui.Signal[time.Time], opts ...CalendarOption) ui.Element {
	if start == nil {
		panic("antmobile.CalendarPickerViewRange: start signal must not be nil")
	}
	if end == nil {
		panic("antmobile.CalendarPickerViewRange: end signal must not be nil")
	}
	cfg := parseCalendarOptions(opts)
	return pickerCalendarView(start, end, cfg)
}

// pickerCalendarView 实现 antd-mobile CalendarPickerView：可滚动月列表。
func pickerCalendarView(start, end *ui.Signal[time.Time], cfg calendarConfig) ui.Element {
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	l := loc()
	weekStart := calendarWeekStartOf(cfg.weekStart)
	sel := &calendarSelector{start: start, end: end, cfg: &cfg}
	minD, maxD := dateOnlyOf(cfg.minDate), dateOnlyOf(cfg.maxDate)
	today := calendarTodayOf(cfg)
	// 可滚动月列表在单次 Dynamic 内渲染全部月份；方向键跨月时直接从
	// pickerCells 取目标格并 Focus（目标不在已渲染范围时由 OnKey 拦截）。
	pickerCells := map[time.Time]ui.Element{}
	title := cfg.title
	if title == "" {
		title = l.CalendarTitle
	}
	sizeH := c.Size().Peek().Height
	if sizeH <= 0 {
		sizeH = 640
	}
	bodyH := sizeH * calendarPickerBodyRate

	root := ui.Column().Style(
		s.AlignSelf(s.Stretch),
		s.Width(s.Fill),
		s.Background(tok.Background),
	)
	root.Children(func() {
		// 顶部标题：padding 12、底部 1px、字号 18 居中。
		header := ui.Row().Style(
			s.AlignSelf(s.Stretch),
			s.Padding(dip12, dip12),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(tok.Border),
			s.Align(s.Center),
			s.Justify(s.Center),
		)
		header.Children(func() {
			ui.Text(title).Style(
				s.TextColor(tok.Text),
				s.FontSize(tok.FontSize(10)),
				s.TextAlign(s.Center),
			)
		})
		// 星期行：高 45、字号 14（--adm-font-size-6）、左右 8、底部 1px。
		weekdays := calendarWeekdays()
		mark := ui.Row().Style(
			s.AlignSelf(s.Stretch),
			s.Height(calendarWeekMarkDIP),
			s.Padding(0, dip8),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(tok.Border),
			s.Align(s.Center),
		)
		mark.Children(func() {
			for i := 0; i < 7; i++ {
				cell := ui.Box().Style(s.Grow(1), s.Shrink(1), s.Align(s.Center), s.Justify(s.Center))
				cell.Children(func() {
					ui.Text(weekdays[(int(weekStart)+i)%7]).Style(
						s.TextColor(tok.Text),
						s.FontSize(tok.FontSize(6)),
					)
				})
			}
		})
		// 滚动月列表：高 64vh。
		scroll := ui.ScrollView().Style(
			s.Width(s.Fill),
			s.Height(bodyH),
			s.AlignSelf(s.Stretch),
		)
		scroll.Children(func() {
			ui.Dynamic(func() {
				pickerCells = map[time.Time]ui.Element{}
				sVal := dateOnlyOf(start.Get())
				var eVal time.Time
				if end != nil {
					eVal = dateOnlyOf(end.Get())
				}
				nowMonth := monthStartOf(today)
				minM := nowMonth
				maxM := nowMonth.AddDate(0, 6, 0)
				// 显式 min/max 直接决定可滚动月份范围（antd calendar-picker-view
				// 的 minDay/maxDay）；未设边界时才用「当前月..+6 月」默认并因
				// 外部选中值越界而扩展。
				if !cfg.minDate.IsZero() {
					minM = monthStartOf(cfg.minDate)
				} else {
					if !sVal.IsZero() && monthStartOf(sVal).Before(minM) {
						minM = monthStartOf(sVal)
					}
					if !eVal.IsZero() && monthStartOf(eVal).Before(minM) {
						minM = monthStartOf(eVal)
					}
				}
				if !cfg.maxDate.IsZero() {
					maxM = monthStartOf(cfg.maxDate)
				} else {
					if !sVal.IsZero() && monthStartOf(sVal).After(maxM) {
						maxM = monthStartOf(sVal)
					}
					if !eVal.IsZero() && monthStartOf(eVal).After(maxM) {
						maxM = monthStartOf(eVal)
					}
				}
				// 只给了远期的 minDate、未给 maxDate 时，默认上限（当前月 + 6）
				// 可能早于 minM；此时不能让后面的 minM=maxM 把范围塌缩到默认上限，
				// 否则整个面板只有一个月且全部日期被 minDate 禁用。展示 min 起 7 个月。
				if cfg.maxDate.IsZero() && !cfg.minDate.IsZero() && maxM.Before(minM) {
					maxM = minM.AddDate(0, 6, 0)
				}
				if minM.After(maxM) {
					minM = maxM
				}
				monthFmt := l.CalendarMonthFormat
				if monthFmt == "" {
					monthFmt = DefaultLocale().CalendarMonthFormat
				}
				for m := minM; !m.After(maxM); m = m.AddDate(0, 1, 0) {
					cursor := m
					block := ui.Column().Style(s.AlignSelf(s.Stretch))
					block.Children(func() {
						// 吸顶月标题：灰底 box、padding 8×20、字号 18 居中。
						mt := ui.Row().Style(
							s.Position(s.Sticky),
							s.Top(0),
							s.Background(tok.Box),
							s.Padding(dip8, dip20),
							s.AlignSelf(s.Stretch),
							s.Align(s.Center),
							s.Justify(s.Center),
						)
						mt.Children(func() {
							ui.Text(cursor.Format(monthFmt)).Style(
								s.TextColor(tok.Text),
								s.FontSize(tok.FontSize(10)),
								s.TextAlign(s.Center),
							)
						})
						// 日期网格：4×8 内边距、格宽 1/7、高 55、下边距 4、内边距 2。
						grid := ui.Column().Style(s.AlignSelf(s.Stretch), s.Padding(dip4, dip8))
						grid.Children(func() {
							year, month := cursor.Year(), cursor.Month()
							first := time.Date(year, month, 1, 0, 0, 0, 0, cursor.Location())
							offset := (int(first.Weekday()) - int(weekStart) + 7) % 7
							days := time.Date(year, month+1, 0, 0, 0, 0, 0, cursor.Location()).Day()
							rows := (offset + days + 6) / 7
							line := func(w int) {
								row := ui.Row().Style(s.AlignSelf(s.Stretch))
								row.Children(func() {
									for col := 0; col < 7; col++ {
										idx := w*7 + col - offset
										if idx < 0 || idx >= days {
											ui.Box().Style(
												s.Grow(1), s.Shrink(1),
												s.Height(calendarPickerCellDIP),
												s.MarginBottom(dip4),
											)
											continue
										}
										d := time.Date(year, month, idx+1, 0, 0, 0, 0, cursor.Location())
										disabledDay := monthDisabled(d, minD, maxD)
										isBegin := !sVal.IsZero() && sameCalendarDay(d, sVal)
										isEnd := !eVal.IsZero() && sameCalendarDay(d, eVal)
										isSelect := false
										if sel.single() {
											isSelect = isBegin || isEnd
										} else if !sVal.IsZero() && !eVal.IsZero() {
											isSelect = isBegin || isEnd || (calendarDayAfter(d, sVal) && calendarDayBefore(d, eVal))
										}
										cell := ui.Box().Style(
											s.Grow(1), s.Shrink(1),
											s.Height(calendarPickerCellDIP),
											s.MarginBottom(dip4),
											s.Padding(dip2),
											s.AlignSelf(s.Stretch),
										)
										// 选中底色与圆角（calendar-picker-view.css）。
										if isBegin || isEnd {
											cell.Style(s.Background(tok.Primary))
											if isBegin && !isEnd {
												cell.Style(s.Radius(dip4, 0, 0, dip4))
											} else if isEnd && !isBegin {
												cell.Style(s.Radius(0, dip4, dip4, 0))
											} else {
												cell.Style(s.Radius(dip4))
											}
										} else if isSelect {
											cell.Style(s.Background(tok.Primary.Alpha(0.1)))
										}
										dateColor := tok.Text
										if disabledDay {
											dateColor = tok.Light
										} else if isSelect {
											if isBegin || isEnd {
												dateColor = tok.TextLightSolid
											}
										} else if sameCalendarDay(d, today) {
											dateColor = tok.Primary
										}
										// 顶部标签：开始 / 结束 / 开始/结束 / 今日。
										topLabel := ""
										if !sel.single() {
											switch {
											case isBegin && isEnd:
												topLabel = l.CalendarStartAndEnd
											case isBegin:
												topLabel = l.CalendarStart
											case isEnd:
												topLabel = l.CalendarEnd
											}
										}
										if topLabel == "" && sameCalendarDay(d, today) && !isSelect {
											topLabel = l.CalendarToday
										}
										topColor := tok.Weak
										if isSelect {
											topColor = tok.TextLightSolid
										} else if disabledDay {
											topColor = tok.Light
										}
										cell.Children(func() {
											colB := ui.Column().Style(
												s.Width(s.Fill), s.Height(s.Fill),
												s.Align(s.Center),
												s.Justify(s.Center),
											)
											colB.Children(func() {
												top := ui.Box().Style(
													s.Height(dip14), s.Align(s.Center), s.Justify(s.Center),
													s.AlignSelf(s.Stretch),
												)
												top.Children(func() {
													ui.Text(topLabel).Style(
														s.TextColor(topColor),
														s.FontSize(tok.FontSize(1)),
													)
												})
												dt := ui.Row().Style(
													s.Height(dip22),
													s.Align(s.Center), s.Justify(s.Center),
													s.AlignSelf(s.Stretch),
												)
												dt.Children(func() {
													ui.Text(strconv.Itoa(d.Day())).Style(
														s.TextColor(dateColor),
														s.FontSize(tok.FontSize(8)),
														s.LineHeight(22.0/16.0),
													)
												})
												// 底部 14px 预留行（renderBottom 默认空）。
												ui.Box().Style(s.Height(dip14))
											})
										})
										dd := dateOnlyOf(d)
										cell.Role(ui.RoleButton).Label(dd.Format("2006-01-02")).AccessSelected(isSelect)
										if disabledDay {
											cell.AccessDisabled(true)
										} else {
											cell.Focusable()
											cell.OnClick(func() {
												sel.click(dd)
											})
											cell.OnKey(func(k ui.KeyEvent) bool {
												if k.Mods != 0 {
													return false
												}
												switch k.Key {
												case ui.KeyEnter, ui.KeySpace:
													sel.click(dd)
													return true
												case ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown:
													delta := 0
													switch k.Key {
													case ui.KeyLeft:
														delta = -1
													case ui.KeyRight:
														delta = 1
													case ui.KeyUp:
														delta = -7
													case ui.KeyDown:
														delta = 7
													}
													target := dd.AddDate(0, 0, delta)
													if monthDisabled(target, minD, maxD) {
														return true
													}
													tm := monthStartOf(target)
													if tm.Before(minM) || tm.After(maxM) {
														return true
													}
													if el, ok := pickerCells[target]; ok {
														el.Focus()
													}
													return true
												case ui.KeyHome, ui.KeyEnd:
													target := time.Date(year, month, 1, 0, 0, 0, 0, cursor.Location())
													if k.Key == ui.KeyEnd {
														target = time.Date(year, month+1, 0, 0, 0, 0, 0, cursor.Location())
													}
													if monthDisabled(target, minD, maxD) {
														return true
													}
													if el, ok := pickerCells[target]; ok {
														el.Focus()
													}
													return true
												}
												return false
											})
											pickerCells[dd] = cell
										}
									}
								})
							}
							for w := 0; w < rows; w++ {
								line(w)
							}
						})
					})
				}
			})
		})
	})
	return root
}

// CalendarPickerTitle / footer 共用：底部弹层内容（CalendarPickerView + 分隔线 + 确认按钮）。
func calendarPickerSheet(open *ui.Signal[bool], start, end *ui.Signal[time.Time], cfg calendarConfig) ui.Element {
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	sizeH := c.Size().Peek().Height
	if sizeH <= 0 {
		sizeH = 640
	}
	sheet := ui.Column().Style(
		s.Width(s.Fill),
		s.AlignSelf(s.Stretch),
		s.Background(tok.Background),
		s.Radius(tok.RadiusM, tok.RadiusM, 0, 0),
		s.MinHeight(sizeH*calendarPickerMinRate),
	)
	// 弹层内部先写草稿信号，确认时才回写外部值并触发 OnChoose / OnRange；
	// 这样取消 / 关闭不修改外部信号，也不会在点选当天 / 区间第二击就提前
	// 触发一次回调、确认时又触发第二次（对齐 antd CalendarPicker 的弹层语义）。
	draftStart := ui.NewSignal(dateOnlyOf(start.Peek()))
	var draftEnd *ui.Signal[time.Time]
	if end != nil {
		draftEnd = ui.NewSignal(dateOnlyOf(end.Peek()))
	}
	viewOpts := withCalendarViewOptions(cfg)
	sheet.Children(func() {
		if draftEnd == nil {
			CalendarPickerView(draftStart, viewOpts...)
		} else {
			CalendarPickerViewRange(draftStart, draftEnd, viewOpts...)
		}
		// 分隔线（divider 在页脚顶部 margin-top 0）。
		ui.Box().Style(
			s.Height(1),
			s.AlignSelf(s.Stretch),
			s.MarginBottom(dip16),
			s.Background(tok.Border),
		)
		footer := ui.Box().Style(
			s.AlignSelf(s.Stretch),
			s.Padding(0, dip20, dip16, dip20),
		)
		footer.Children(func() {
			Button(loc().CalendarConfirm,
				ButtonColor(ColorPrimary),
				ButtonBlock(),
				ButtonOnClick(func() {
					chosenStart := dateOnlyOf(draftStart.Peek())
					if !chosenStart.Equal(dateOnlyOf(start.Peek())) {
						start.Set(chosenStart)
					}
					if draftEnd == nil {
						if cfg.onChoose != nil {
							cfg.onChoose(chosenStart)
						}
					} else {
						chosenEnd := dateOnlyOf(draftEnd.Peek())
						if !chosenEnd.Equal(dateOnlyOf(end.Peek())) {
							end.Set(chosenEnd)
						}
						if cfg.onRange != nil {
							cfg.onRange(chosenStart, chosenEnd)
						}
					}
					open.Set(false)
				}),
			)
		})
	})
	return sheet
}

// withCalendarViewOptions 把配置转回日历视图选项（CalendarPickerView 使用）。
// 弹层用草稿信号渲染，因此不把 OnChoose / OnRange 透传给视图——回调只在
// 点击确认时由 calendarPickerSheet 触发一次。
func withCalendarViewOptions(cfg calendarConfig) []CalendarOption {
	out := []CalendarOption{
		CalendarAllowClear(cfg.allowClear),
		CalendarWeekStart(cfg.weekStart),
		CalendarToday(cfg.today),
	}
	if cfg.title != "" {
		out = append(out, CalendarTitle(cfg.title))
	}
	if !cfg.minDate.IsZero() {
		out = append(out, CalendarMinDate(cfg.minDate))
	}
	if !cfg.maxDate.IsZero() {
		out = append(out, CalendarMaxDate(cfg.maxDate))
	}
	return out
}

// CalendarPicker 日历选择弹层（open 由 bool 信号绑定；底部圆角弹层 +
// 关闭按钮 + 确认页脚；点击确认时触发 CalendarOnChoose 并关闭）：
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
	return Popup(open, func() {
		calendarPickerSheet(open, day, nil, cfg)
	}, PopupPositionOf(PopupBottom), PopupShowCloseIcon(true), popupTopRadius(8))
}

// CalendarPickerRange 区间版日历选择弹层（底部弹层 + 确认页脚）。
func CalendarPickerRange(open *ui.Signal[bool], start, end *ui.Signal[time.Time], opts ...CalendarOption) ui.Element {
	if open == nil {
		panic("antmobile.CalendarPickerRange: open signal must not be nil")
	}
	if start == nil || end == nil {
		panic("antmobile.CalendarPickerRange: start and end signals must not be nil")
	}
	cfg := parseCalendarOptions(opts)
	return Popup(open, func() {
		calendarPickerSheet(open, start, end, cfg)
	}, PopupPositionOf(PopupBottom), PopupShowCloseIcon(true), popupTopRadius(8))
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
