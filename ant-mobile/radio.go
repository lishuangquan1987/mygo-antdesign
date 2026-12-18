package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Radio（antd-mobile v5.43.0 Radio 换肤，docs/design/16 §6.5）。
//
// 视觉规格：与 Checkbox 同尺寸图标（22px 圆），选中为白底主色环 + 主色
// 实心圆点。组用 selected 信号绑定（单值），条目切片驱动（1.0 公约第 5 条）。

// RadioOption 定制单选项。
type RadioOption func(*checkConfig)

// RadioDisabled 禁用。
func RadioDisabled(b bool) RadioOption { return func(c *checkConfig) { c.disabled = b } }

// RadioOnChange 选中变化回调（切换后的选中项由信号持有）。
func RadioOnChange(fn func()) RadioOption { return func(c *checkConfig) { c.onChange = fn } }

// RadioAriaLabel 无障碍朗读名。
func RadioAriaLabel(label string) RadioOption { return func(c *checkConfig) { c.label = label } }

// Radio 受控单选项（与 Checkbox 同形态；选中值由 int 信号给出，本项是否
// 选中由 checked 参数判断）：
//
//	val := ui.NewSignal(1)
//	antmobile.Radio(val, 1, "选项甲") // val == 1 时选中
func Radio(selected *ui.Signal[int], value int, label string, opts ...RadioOption) ui.Element {
	if selected == nil {
		panic("antmobile.Radio: selected signal must not be nil")
	}
	cfg := checkConfig{}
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
	row := ui.Row().Style(s.Align(s.Center), s.AlignSelf(s.Start), s.Shrink(0))
	row.Children(func() {
		ui.Dynamic(func() {
			drawCheckIcon(checkGlyph{checked: selected.Get() == value, radio: true}, tok)
		})
		if label != "" {
			ui.Text(label).Style(
				s.TextColor(tok.Text),
				s.FontSize(tok.FontSize(9)),
				s.PaddingStart(sp*2),
				s.SingleLine(true),
			)
		}
	})
	row.Disabled(cfg.disabled).DimDisabled(false)
	if cfg.label != "" {
		row.Label(cfg.label)
	}
	row.OnClick(func() {
		if cfg.disabled || selected.Get() == value {
			return
		}
		selected.Set(value)
		if cfg.onChange != nil {
			cfg.onChange()
		}
	})
	return row
}

// RadioGroup 一组单选项（竖排默认，横排用 RadioGroupHorizontal）：
//
//	val := ui.NewSignal(0)
//	antmobile.RadioGroup(val, []string{"甲", "乙", "丙"})
func RadioGroup(selected *ui.Signal[int], items []string, opts ...RadioOption) ui.Element {
	return radioGroup(selected, items, false, opts)
}

// RadioGroupHorizontal 横排单选组。
func RadioGroupHorizontal(selected *ui.Signal[int], items []string, opts ...RadioOption) ui.Element {
	return radioGroup(selected, items, true, opts)
}

func radioGroup(selected *ui.Signal[int], items []string, horizontal bool, opts []RadioOption) ui.Element {
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	gap := tok.Space(2) // checkbox.less --gap: 8px = Token 2 倍
	var make func() ui.Element
	if horizontal {
		make = func() ui.Element { return ui.Row().Style(s.Gap(gap), s.AlignSelf(s.Start)) }
	} else {
		make = func() ui.Element { return ui.Column().Style(s.Gap(gap), s.AlignSelf(s.Start)) }
	}
	el := make()
	el.Children(func() {
		for i, label := range items {
			Radio(selected, i, label, opts...)
		}
	})
	return el
}
