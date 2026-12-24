package ant

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// DateInput 日期选择框（antd DatePicker）。date 由调用方以信号持有（v2）：
// 选项复用 ControlOption（Size / Disabled / OnChange / AriaLabel / Invalid 与
// Warning 生效；Loading / Placeholder / AllowClear / OnSubmit 不生效）。
// InputReadOnly 半生效：原生外框进入只读（键盘不可改值），但点击仍会弹出的
// 原生选择层不受 ReadOnly 拦截（Enter 不产生 Submitted，占位文字由原生按
// 日期格式绘制）：
//
//	birthday := ui.NewSignal(time.Time{})
//	ant.DateInput(birthday, ant.OnChange(app.validate))
func DateInput(date *ui.Signal[time.Time], opts ...ControlOption) ui.Element {
	return wrapPicker(func() ui.Element { return ui.DateInput(date) }, opts)
}

// TimeInput 时间选择框（antd TimePicker）。tm 由调用方以信号持有；共享选项的
// 生效范围同 DateInput（Size / Disabled / OnChange / AriaLabel / Invalid 与 Warning）：
//
//	start := ui.NewSignal(time.Time{})
//	ant.TimeInput(start, ant.Disabled(true))
func TimeInput(tm *ui.Signal[time.Time], opts ...ControlOption) ui.Element {
	return wrapPicker(func() ui.Element { return ui.TimeInput(tm) }, opts)
}

// DateRangeInput 日期范围输入（MyGo 1.0 新增原生控件 ui.DateRangeInput）：单输入框
// + 双月范围日历弹层，点击框展开日历，依次点两天完成选择，选中区间自动写入 r
// （*ui.Signal[ui.DateRange]）。选项与 DateInput 一致（Size / Disabled / OnChange /
// AriaLabel / Invalid 与 Warning 生效；Placeholder 由 MyGo 按区域文案绘制）：
//
//	range := ui.NewSignal(ui.DateRange{Start: from, End: to})
//	ant.DateRangeInput(range, ant.AriaLabel("订单日期"))
func DateRangeInput(r *ui.Signal[ui.DateRange], opts ...ControlOption) ui.Element {
	return wrapPickerWidth(func() ui.Element { return ui.DateRangeInput(r) }, opts, 76)
}

// RangeCalendar 日期范围日历（MyGo 1.0 新增原生控件 ui.RangeCalendar）：常驻展示
// 月历并选择起止两天，写出 r；可选显示月份数（RangeCalendarMonths）与选完回调：
//
//	range := ui.NewSignal(ui.DateRange{})
//	ant.RangeCalendar(range, ant.RangeCalendarMonths(2))
func RangeCalendar(r *ui.Signal[ui.DateRange], opts ...RangeCalendarOption) ui.Element {
	cfg := &rangeCalendarConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	// 与 Calendar 一致：用内容宽度的 Row 收拢原生 RangeCalendar。原生的
	// 翻月箭头是 Left:0 / Right:0 的绝对定位行，直接放进 Fill 父容器会把
	// 下一月箭头撑到卡片最右（远离两个月网格）。Row 不设 Fill 时宽度回到内容宽。
	row := ui.Row()
	row.Children(func() {
		el := ui.RangeCalendar(r)
		if cfg.months > 0 {
			el = el.Months(cfg.months)
		}
		if cfg.onChoose != nil {
			el.OnChoose(cfg.onChoose)
		}
	})
	return row
}

// RangeCalendarOption 定制 RangeCalendar。
type RangeCalendarOption func(*rangeCalendarConfig)

type rangeCalendarConfig struct {
	months   int
	onChoose func(ui.DateRange)
}

// RangeCalendarMonths 并排显示的月份数（1–3，默认 1）。
func RangeCalendarMonths(n int) RangeCalendarOption {
	return func(c *rangeCalendarConfig) { c.months = n }
}

// RangeCalendarOnChoose 选完一个完整区间后的回调（收到刚写入 r 的范围）。
func RangeCalendarOnChoose(fn func(ui.DateRange)) RangeCalendarOption {
	return func(c *rangeCalendarConfig) { c.onChoose = fn }
}

// DateRangePicker 日期范围选择（antd RangePicker 的轻量实现）：两个日期
// 输入框并排、中缝箭头分隔，start > end 时自动交换起止。opts 同时作用于两端
// （AriaLabel / Size / Disabled / OnChange / Invalid 与 Warning 两端相同，任一端
// 变化都触发 OnChange；Placeholder 暂不生效）：
//
//	from, to := ui.NewSignal(time.Time{}), ui.NewSignal(time.Time{})
//	ant.DateRangePicker(from, to, ant.OnChange(app.query))
//
// 任一端为零值表示尚未选完，调用方用 time.Time.IsZero() 判断；两端都
// 非零时 OnChange 回调里即可拿到完整范围（回调前已完成起止交换）。
func DateRangePicker(start, end *ui.Signal[time.Time], opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{size: internal.SizeMiddle}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)
	row := ui.Row().Style(s.Align(s.Center), s.Gap(t.Space(1)), s.Height(internal.ControlHeight(t, cfg.size)))
	// 任一端由用户改动后：先保证起止有序，再把（用户传入的）OnChange 包进去。
	// 这里给两端共同追加最后一个选项，覆盖 cc.onChg 为「排序 + 原回调」。
	rangeOpts := make([]ControlOption, 0, len(opts)+1)
	rangeOpts = append(rangeOpts, opts...)
	rangeOpts = append(rangeOpts, func(cc *controlConfig) {
		cc.onChg = func() {
			if cfg.disabled {
				return
			}
			if a, b := start.Peek(), end.Peek(); !a.IsZero() && !b.IsZero() && a.After(b) {
				start.Set(b)
				end.Set(a)
			}
			if cfg.onChg != nil {
				cfg.onChg()
			}
		}
	})
	row.Children(func() {
		wrapPicker(func() ui.Element { return ui.DateInput(start) }, rangeOpts)
		ui.Text("→").Style(s.TextColor(s.Palette.TextMuted), s.FontSize(internal.ControlFont(t, cfg.size)))
		wrapPicker(func() ui.Element { return ui.DateInput(end) }, rangeOpts)
	})
	// 程序写入（含初始值）倒挂时也自动交换：Watch 的 apply 允许写信号；
	// 交换后下一次计算已有序，自然停止。
	ui.Watch(func() [2]time.Time {
		return [2]time.Time{start.Get(), end.Get()}
	}, func(cur, _ [2]time.Time) {
		if !cur[0].IsZero() && !cur[1].IsZero() && cur[0].After(cur[1]) {
			start.Set(cur[1])
			end.Set(cur[0])
		}
	})
	return row
}

// wrapPicker 统一的日期/时间包装：原语自带边框与弹出交互，这里对齐
// antd 的控件高度、字号与圆角，并接上通用选项。
func wrapPicker(build func() ui.Element, opts []ControlOption) ui.Element {
	return wrapPickerWidth(build, opts, 56)
}

// wrapPickerWidth 同 wrapPicker，widthUnits 为自然宽度（主题单位数；默认 56 即
// 224px，日期范围单框更长故用 76 即 304px）。
func wrapPickerWidth(build func() ui.Element, opts []ControlOption, widthUnits float32) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{size: internal.SizeMiddle}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)
	// 日期/时间选择器给一个 antd 常用的自然宽度（224px），不再被父容器
	// 拉满整卡；需要满宽时调用方再 .Style(s.Width(s.Fill)) 覆盖。
	// 行内 Form（FormLayoutInline）的控件列固定为 40 单位（160px）：picker 的
	// 224px 自然宽会溢出该列，被后面的按钮盖住。行内布局里改为填满自己的列；
	// 其余布局保留 antd 常见的自然宽度（DateInput/TimeInput 224px）。
	widthAttr := s.Width(t.Space(widthUnits))
	if sc := buildScopeOf(t); sc != nil && sc.form != nil && sc.form.layout == FormLayoutInline {
		widthAttr = s.Width(s.Fill)
	}
	attrs := []s.Attr{
		widthAttr,
		s.Height(internal.ControlHeight(t, cfg.size)),
		s.FontSize(internal.ControlFont(t, cfg.size)),
		s.Radius(t.Radius),
	}
	// 校验态（antd status="error" / "warning"）：静态描边取语义色，与
	// TextInput 一致；所在 FormItem 校验失败时同样变红（实时校验走 Invalid 绑定）。
	inv := formItemInvalidSnapshot()
	invalid := inv.staticForStyle()
	if st := inputEffectiveStatusWith(cfg.inputStatus(), invalid); st != "" && !cfg.disabled {
		attrs = append(attrs, s.BorderWidth(1), s.BorderColor(inputStatusBaseWith(t, cfg.inputStatus(), invalid)))
	}
	if cfg.disabled {
		// antd 禁用：浅灰底（colorBgContainerDisabled）+ colorTextDisabled，与 TextInput 一致。
		attrs = append(attrs, s.Background(internal.FillDisabled(t)), s.TextColor(internal.TextDisabled(t)))
	}
	el := build().Style(attrs...)
	el = bindFormInvalidInput(el, t, cfg, inv)
	if cfg.label != "" {
		el.Label(cfg.label)
	}
	if cfg.disabled {
		// 关闭 MyGo 的 50% 自动淡化：禁用配色已在上面按 antd token 显式绘制。
		el = el.Disabled(true).DimDisabled(false)
	}
	if cfg.readonly {
		el = el.ReadOnly(true)
	}
	// 日期 / 时间原语在用户改动后触发 OnChange（userChanged）；guard 后调 cfg.onChg。
	fireInputEvents(el, cfg)
	return el
}
