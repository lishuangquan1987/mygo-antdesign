package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Radio（antd-mobile v5.43.0 Radio 换肤，docs/design/16 §6.5）。
//
// 视觉规格（radio.css）：与 Checkbox 同尺寸图标（22px 圆、1px Light 描边），
// 选中为主色底 + 白色 CheckIcon（antd-mobile Radio 同样用对勾，不是圆点）；
// 文字 17px、左间距 8px；禁用文字 40%、图标 Light 色 + FillContent 底。
// 组用 selected 信号绑定（单值），条目切片驱动（1.0 公约第 5 条）。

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
	return checkRow(tok, label, cfg.label, ui.RoleRadio,
		func() bool { return selected.Get() == value }, cfg.disabled, false, func() ui.Element {
			return checkIconBox(tok,
				func() (bool, bool) { return selected.Get() == value, false },
				func() bool { return cfg.disabled },
			)
		}, func() {
			if selected.Get() == value {
				return
			}
			selected.Set(value)
			if cfg.onChange != nil {
				cfg.onChange()
			}
		})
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
	if selected == nil {
		panic("antmobile.RadioGroup: selected signal must not be nil")
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	gap := tok.Space(2) // 8px（组件基准）
	var makeEl func() ui.Element
	if horizontal {
		makeEl = func() ui.Element { return ui.Row().Style(s.Gap(gap), s.AlignSelf(s.Start)) }
	} else {
		makeEl = func() ui.Element { return ui.Column().Style(s.Gap(gap), s.AlignSelf(s.Start)) }
	}
	el := makeEl()
	el.Role(ui.RoleRadioGroup)
	el.Children(func() {
		for i, label := range items {
			Radio(selected, i, label, opts...)
		}
	})
	return el
}
