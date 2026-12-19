package antmobile

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Calendar / CalendarPicker / CalendarPickerView
// （antd-mobile v5.43.0 Experimental，docs/design/16 §6.8）。
//
// Experimental — 对齐 antd-mobile v5.43.0 实验性接口，后续可能随上游调整。
// 月视图复用 ui.Calendar（换肤：antd-mobile 圆角卡片、主色选中）；
// CalendarPicker 是弹层形态；区间选择（range）随上游接口再扩展。

// CalendarOption 定制日历。
type CalendarOption func(*calendarConfig)

type calendarConfig struct {
	onChoose func(day time.Time)
	title    string
}

// CalendarOnChoose 选择日期回调。
func CalendarOnChoose(fn func(day time.Time)) CalendarOption {
	return func(c *calendarConfig) { c.onChoose = fn }
}

// CalendarTitle 弹层标题。
func CalendarTitle(text string) CalendarOption { return func(c *calendarConfig) { c.title = text } }

// Calendar 独立月视图（值由 time.Time 信号绑定；不弹层、不带按钮行）：
//
//	day := ui.NewSignal(time.Now())
//	antmobile.Calendar(day,
//	    antmobile.CalendarOnChoose(func(d time.Time) { /* 选中某天 */ }))
func Calendar(day *ui.Signal[time.Time], opts ...CalendarOption) ui.Element {
	if day == nil {
		panic("antmobile.Calendar: day signal must not be nil")
	}
	cfg := calendarConfig{}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	card := ui.Box().Style(
		s.Background(tok.Background),
		s.Radius(tok.RadiusM),
		s.AlignSelf(s.Stretch),
		s.Shrink(1),
	)
	card.Children(func() {
		cal := ui.Calendar(day)
		if cfg.onChoose != nil {
			cal.OnChoose(cfg.onChoose)
		}
		cal.Style(s.AlignSelf(s.Stretch), s.Shrink(1))
	})
	return card
}

// CalendarPickerView 内嵌月视图（Calendar 的别名形态，值由 time.Time 信号绑定）：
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
	cfg := calendarConfig{}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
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
	return out
}
