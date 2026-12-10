package ant

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// DateInput 日期选择框（antd DatePicker）。date 由调用方持有（即时模式），
// 选项复用 ControlOption（Size / Disabled / OnChange / AriaLabel / Invalid 与
// Warning 生效；Loading / Placeholder / AllowClear / InputReadOnly / OnSubmit
// 对原生自绘的日期框暂不生效——原生弹层不受 ReadOnly 拦截、Enter 不产生
// Submitted，占位文字由原生按日期格式绘制）：
//
//	var birthday time.Time
//	ant.DateInput(c, &birthday, ant.OnChange(app.validate))
func DateInput(c *ui.Context, date *time.Time, opts ...ControlOption) ui.Element {
	return wrapPicker(c, func() ui.Element { return ui.DateInput(c, date) }, opts)
}

// TimeInput 时间选择框（antd TimePicker）。tm 由调用方持有；共享选项的生效
// 范围同 DateInput（Size / Disabled / OnChange / AriaLabel / Invalid 与 Warning）：
//
//	var start time.Time
//	ant.TimeInput(c, &start, ant.Disabled(true))
func TimeInput(c *ui.Context, tm *time.Time, opts ...ControlOption) ui.Element {
	return wrapPicker(c, func() ui.Element { return ui.TimeInput(c, tm) }, opts)
}

// DateRangePicker 日期范围选择（antd RangePicker 的轻量实现）：两个日期
// 输入框并排、中缝箭头分隔，start > end 时自动交换起止。opts 同时作用于两端
// （AriaLabel / Size / Disabled / OnChange / Invalid 与 Warning 两端相同，任一端
// 变化都触发 OnChange；Placeholder 暂不生效）：
//
//	var from, to time.Time
//	ant.DateRangePicker(c, &from, &to, ant.OnChange(app.query))
//
// 任一端为零值表示尚未选完，调用方用 time.Time.IsZero() 判断；两端都
// 非零时 OnChange 回调里即可拿到完整范围。
func DateRangePicker(c *ui.Context, start, end *time.Time, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{size: internal.SizeMiddle}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	row := ui.Row(c).AlignItems(ui.Center).Gap(t.Space(1)).
		Height(internal.ControlHeight(t, cfg.size))
	row.Children(func() {
		wrapPicker(c, func() ui.Element { return ui.DateInput(c, start) }, opts)
		ui.Text(c, "→").TextColor(t.TextMuted).FontSize(internal.ControlFont(t, cfg.size))
		wrapPicker(c, func() ui.Element { return ui.DateInput(c, end) }, opts)
	})
	// 自动交换：任一帧发现起止倒挂就对调并请求重绘。
	if !start.IsZero() && !end.IsZero() && start.After(*end) {
		*start, *end = *end, *start
		c.Invalidate()
	}
	return row
}

// wrapPicker 统一的日期/时间包装：原语自带边框与弹出交互，这里对齐
// antd 的控件高度、字号与圆角，并接上通用选项。
func wrapPicker(c *ui.Context, build func() ui.Element, opts []ControlOption) ui.Element {
	cfg := &controlConfig{size: internal.SizeMiddle}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	// 日期/时间选择器给一个 antd 常用的自然宽度（224px），不再被父容器
	// 拉满整卡；需要满宽时调用方再 .FillWidth() 覆盖。
	el := build().
		Width(t.Space(56)).
		Height(internal.ControlHeight(t, cfg.size)).
		FontSize(internal.ControlFont(t, cfg.size)).
		Radius(t.Radius)
	// 校验态（antd status="error" / "warning"）：静态描边取语义色，与
	// TextInput 一致；所在 FormItem 校验失败时同样变红。
	if st := inputEffectiveStatus(cfg.inputStatus()); st != "" && !cfg.disabled {
		el.Border(1, inputStatusBase(t, st))
	}
	if cfg.label != "" {
		el.Label(cfg.label)
	}
	if cfg.disabled {
		// antd 禁用：浅灰底（colorBgContainerDisabled）+ colorTextDisabled，与 TextInput 一致。
		el.Disabled(true).Background(internal.FillDisabled(t)).TextColor(internal.TextDisabled(t))
	}
	if cfg.readonly {
		el.ReadOnly(true)
	}
	fireInputEvents(el, cfg)
	return el
}
