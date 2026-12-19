package antmobile

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mobile "github.com/egoist/mygo/ui/mobile"
)

// Picker / PickerView / DatePicker / DatePickerView
// （antd-mobile v5.43.0 封装，docs/design/16 §6.5）。
//
// Picker：底部弹层（Popup bottom）内嵌滚轮 + 取消 / 确定按钮；
// PickerView：内嵌滚轮（无弹层）。DatePicker / DatePickerView 同理。
// 底层交互（滚轮惯性、触感）复用 mobile.Wheel / mobile.DatePicker。

// PickerColumn 一列滚轮的选项。
type PickerColumn struct {
	// Options 本列选项（按序）。
	Options []string
}

// PickerOption 定制选择器。
type PickerOption func(*pickerConfig)

type pickerConfig struct {
	title    string
	columns  [][]string
	onSelect func(values []int)
	onClose  func()
}

// PickerColumns 设置多列滚轮（每列的选项；设置后 options 参数被忽略，
// 第一列绑定 selected、其余列内部持有，确定回调返回各列选中索引）。
func PickerColumns(cols []PickerColumn) PickerOption {
	return func(c *pickerConfig) { c.columns = columnsOf(cols) }
}

// PickerTitle 弹层标题。
func PickerTitle(text string) PickerOption { return func(c *pickerConfig) { c.title = text } }

// PickerOnSelect 确定回调（参数为各列选中索引）。
func PickerOnSelect(fn func(values []int)) PickerOption {
	return func(c *pickerConfig) { c.onSelect = fn }
}

// PickerOnClose 关闭回调（取消 / 确定都触发）。
func PickerOnClose(fn func()) PickerOption { return func(c *pickerConfig) { c.onClose = fn } }

func columnsOf(cols []PickerColumn) [][]string {
	out := make([][]string, len(cols))
	for i := range cols {
		out[i] = cols[i].Options
	}
	return out
}

// Picker 滚轮选择弹层（选中索引由信号绑定；确认触发 OnSelect）：
//
//	val := ui.NewSignal(0)
//	antmobile.Picker(val, []string{"周一", "周二"}, PickerTitle("选择"))
//
// 说明：antd-mobile 的 Picker 是「点开弹层选完即关」的命令式组件；
// 这里为受控信号形态——弹层开合由应用控制（open 信号交给 Popup），
// Picker 内部始终渲染滚轮行与按钮行，适合嵌在受控 Popup 中使用。
// 命令式开箱形态见 PickerShow。
func Picker(selected *ui.Signal[int], options []string, opts ...PickerOption) ui.Element {
	if selected == nil {
		panic("antmobile.Picker: selected signal must not be nil")
	}
	cfg := pickerConfig{}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	return pickerBody(selected, options, cfg, false)
}

// pickerBody 渲染主体（单列或多列滚轮 + 按钮行；embedded 时只有滚轮）。
// options 非空时为单列；cfg.columns 非空时按列渲染（第一列由 selected 绑定，
// 其余列由内部信号持有，确定回调返回各列索引）。
func pickerBody(selected *ui.Signal[int], options []string, cfg pickerConfig, embedded bool) ui.Element {
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	sp := tok.Spacing
	font18 := tok.FontSize(10)

	cols := cfg.columns
	if len(cols) == 0 {
		cols = [][]string{options}
	}
	sigs := make([]*ui.Signal[int], len(cols))
	sigs[0] = selected
	for i := 1; i < len(cols); i++ {
		sigs[i] = ui.NewSignal(0)
	}
	picked := func() []int {
		out := make([]int, len(sigs))
		for i := range sigs {
			out[i] = sigs[i].Get()
		}
		return out
	}

	col := ui.Column().Style(s.AlignSelf(s.Stretch))
	col.Children(func() {
		if cfg.title != "" {
			ui.Text(cfg.title).Style(
				s.TextColor(tok.Text),
				s.FontSize(font18),
				s.FontWeight(600),
				s.Padding(sp*3),
				s.AlignSelf(s.Center),
			)
		}
		wheelRow := ui.Row().Style(s.AlignSelf(s.Stretch), s.Shrink(0))
		wheelRow.Children(func() {
			for i := range cols {
				cell := ui.Box().Style(
					s.Grow(1), s.Shrink(1),
					s.AlignSelf(s.Stretch),
				)
				cell.Children(func() {
					mobile.Wheel(sigs[i], cols[i])
				})
				// 中间选中行的上下分割线（antd-mobile PickerView 的选中标记；
				// mobile.Wheel 的行高为高度的 1/5，选中行为第 3 行）。
				cell.DrawOver(func(p *ui.Painter, r ui.Rect) {
					band := r.H / 5
					if band <= 0 {
						return
					}
					y := r.Y + band*2
					p.Fill(ui.Rect{X: r.X + sp, Y: y, W: r.W - sp*2, H: 1}, tok.Border, 0)
					p.Fill(ui.Rect{X: r.X + sp, Y: y + band, W: r.W - sp*2, H: 1}, tok.Border, 0)
				})
			}
		})
		if !embedded {
			btnRow := ui.Row().Style(
				s.Padding(sp*3),
				s.Gap(sp*3),
				s.AlignSelf(s.Stretch),
			)
			btnRow.Children(func() {
				cancel := Button(loc().Cancel, ButtonFill(FillNone), ButtonSize(SizeLarge), ButtonBlock(), ButtonOnClick(func() {
					if cfg.onClose != nil {
						cfg.onClose()
					}
				}))
				cancel.Style(s.Grow(1))
				ok := Button(loc().ConfirmPicker, ButtonColor(ColorPrimary), ButtonSize(SizeLarge), ButtonBlock(), ButtonOnClick(func() {
					if cfg.onSelect != nil {
						cfg.onSelect(picked())
					}
					if cfg.onClose != nil {
						cfg.onClose()
					}
				}))
				ok.Style(s.Grow(1))
			})
		}
	})
	return col
}

// PickerView 内嵌滚轮（无弹层、无按钮行）：
//
//	val := ui.NewSignal(0)
//	antmobile.PickerView(val, []string{"选项甲", "选项乙"})
func PickerView(selected *ui.Signal[int], options []string, opts ...PickerOption) ui.Element {
	if selected == nil {
		panic("antmobile.PickerView: selected signal must not be nil")
	}
	cfg := pickerConfig{}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	return pickerBody(selected, options, cfg, true)
}

// DatePickerOption 定制日期选择弹层。
type DatePickerOption func(*datePickerConfig)

type datePickerConfig struct {
	title    string
	onSelect func()
	onClose  func()
}

// DatePickerTitle 弹层标题。
func DatePickerTitle(text string) DatePickerOption {
	return func(c *datePickerConfig) { c.title = text }
}

// DatePickerOnSelect 确定回调（值由信号持有）。
func DatePickerOnSelect(fn func()) DatePickerOption {
	return func(c *datePickerConfig) { c.onSelect = fn }
}

// DatePickerOnClose 关闭回调。
func DatePickerOnClose(fn func()) DatePickerOption {
	return func(c *datePickerConfig) { c.onClose = fn }
}

// DatePicker 受控日期滚轮 + 确定按钮行（值由 time.Time 信号绑定）：
//
//	date := ui.NewSignal(time.Now())
//	antmobile.DatePicker(date, DatePickerTitle("选择日期"))
func DatePicker(value *ui.Signal[time.Time], opts ...DatePickerOption) ui.Element {
	if value == nil {
		panic("antmobile.DatePicker: value signal must not be nil")
	}
	cfg := datePickerConfig{}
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
	sp := tok.Spacing
	col := ui.Column().Style(s.AlignSelf(s.Stretch))
	col.Children(func() {
		if cfg.title != "" {
			ui.Text(cfg.title).Style(
				s.TextColor(tok.Text),
				s.FontSize(tok.FontSize(10)),
				s.FontWeight(600),
				s.Padding(sp*3),
				s.AlignSelf(s.Center),
			)
		}
		mobile.DatePicker(value)
		btnRow := ui.Row().Style(s.Padding(sp*3), s.Gap(sp*3), s.AlignSelf(s.Stretch))
		btnRow.Children(func() {
			cancel := Button(loc().Cancel, ButtonFill(FillNone), ButtonSize(SizeLarge), ButtonBlock(), ButtonOnClick(func() {
				if cfg.onClose != nil {
					cfg.onClose()
				}
			}))
			cancel.Style(s.Grow(1))
			ok := Button(loc().ConfirmPicker, ButtonColor(ColorPrimary), ButtonSize(SizeLarge), ButtonBlock(), ButtonOnClick(func() {
				if cfg.onSelect != nil {
					cfg.onSelect()
				}
				if cfg.onClose != nil {
					cfg.onClose()
				}
			}))
			ok.Style(s.Grow(1))
		})
	})
	return col
}

// DatePickerView 内嵌日期滚轮（无弹层）。
func DatePickerView(value *ui.Signal[time.Time], opts ...DatePickerOption) ui.Element {
	if value == nil {
		panic("antmobile.DatePickerView: value signal must not be nil")
	}
	return mobile.DatePicker(value)
}
