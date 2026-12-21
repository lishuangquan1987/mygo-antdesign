package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Checkbox / Radio（antd-mobile v5.43.0 换肤，docs/design/16 §6.5）。
//
// 视觉规格（checkbox.css / radio.css）：图标 22px 圆（box-sizing border-box）、
// 1px Light 描边；选中主色底 + 白色 CheckIcon（40×40 对勾，Radio 同形）；
// indeterminate 为白底 + 主色 IndeterminateIcon（实心圆）；文字 17px、左间距
// 8px；禁用文字 40%，图标变 Light 色 + FillContent 底；容器 inline-flex 居中，
// block 模式撑满。CheckIcon / IndeterminateIcon 对齐 antd-mobile 原生 SVG。

const checkboxSize = float32(22)

// antd-mobile checkbox/check-icon.js 与 indeterminate-icon.js 的原生 SVG。
const (
	checkIconSVG         = `<svg viewBox="0 0 40 40" xmlns="http://www.w3.org/2000/svg"><path d="M31.5541766,15 L28.0892433,15 L28.0892434,15 C27.971052,15 27.8576674,15.044522 27.7740471,15.1239792 L18.2724722,24.1625319 L13.2248725,19.3630279 L13.2248725,19.3630279 C13.1417074,19.2834412 13.0287551,19.2384807 12.9107898,19.2380079 L9.44474455,19.2380079 L9.44474454,19.2380079 C9.19869815,19.2384085 8.99957935,19.4284738 9,19.66253 C9,19.7747587 9.04719253,19.8823283 9.13066188,19.9616418 L17.0907466,27.5338228 C17.4170809,27.8442545 17.8447695,28 18.2713393,28 L18.2980697,28 C18.7168464,27.993643 19.133396,27.8378975 19.4530492,27.5338228 L31.8693384,15.7236361 L31.8693384,15.7236361 C32.0434167,15.5582251 32.0435739,15.2898919 31.8696892,15.1242941 C31.7860402,15.0446329 31.6725052,15 31.5541421,15 L31.5541766,15 Z" fill="currentColor"/></svg>`
	indeterminateIconSVG = `<svg viewBox="0 0 40 40" xmlns="http://www.w3.org/2000/svg"><path d="M20,9 C26.0752953,9 31,13.9247047 31,20 C31,26.0752953 26.0752953,31 20,31 C13.9247047,31 9,26.0752953 9,20 C9,13.9247047 13.9247047,9 20,9 Z" fill="currentColor"/></svg>`
)

// checkIconBox 构造 22px 勾选/单选图标（状态经 Dynamic 订阅）。
func checkIconBox(tok *MobileToken, state func() (checked, indeterminate bool), disabled func() bool) ui.Element {
	box := ui.Box().Style(
		s.Width(checkboxSize), s.Height(checkboxSize),
		s.Shrink(0),
		s.Radius(checkboxSize),
		s.BorderWidth(1),
		s.Align(s.Center),
		s.Justify(s.Center),
	)
	box.Style(s.Dynamic(func() s.Attr {
		checked, ind := state()
		if disabled() {
			return s.Of(s.BorderColor(tok.Light), s.Background(tok.FillContent))
		}
		if ind {
			// antd 规则：indeterminate 覆盖背景/图标色，但不覆盖 checked 的边框色。
			border := tok.Light
			if checked {
				border = tok.Primary
			}
			return s.Of(s.BorderColor(border), s.Background(tok.Background))
		}
		if checked {
			return s.Of(s.BorderColor(tok.Primary), s.Background(tok.Primary))
		}
		return s.Of(s.BorderColor(tok.Light), s.Background(s.Transparent))
	}))
	box.Children(func() {
		ui.Dynamic(func() {
			checked, ind := state()
			color := tok.TextLightSolid
			if disabled() {
				color = tok.Light
			}
			if ind {
				if !disabled() {
					color = tok.Primary
				}
				Icon(indeterminateIconSVG, IconColor(color), IconSizeDIP(checkboxSize-2))
				return
			}
			if checked {
				Icon(checkIconSVG, IconColor(color), IconSizeDIP(checkboxSize-2))
			}
		})
	})
	return box
}

// checkRow 构造勾选/单选行（图标 + 文字）。row 本身是可聚焦的复选框 / 单选
// 按钮语义（Role + Checked + 键盘 Enter/Space 激活），不只靠父容器代理点击；
// 读屏名称默认取子文本，显式 AriaLabel 时覆盖。
func checkRow(tok *MobileToken, label, ariaLabel string, role ui.AccessRole, checked func() bool, disabled, block bool, iconFn func() ui.Element, onClick func()) ui.Element {
	row := ui.Row().Style(
		s.Align(s.Center),
		s.AlignSelf(s.Start),
		s.Shrink(0),
	)
	if block {
		row.Style(s.AlignSelf(s.Stretch))
	}
	row.Focusable().Role(role)
	if checked != nil {
		row.Checked(checked)
	}
	row.Children(func() {
		iconFn()
		if label != "" {
			text := ui.Text(label).Style(
				s.TextColor(tok.Text),
				s.FontSize(tok.FontSize9),
				s.LineHeight(25.0/17.0),
				s.PaddingStart(dip8),
				s.SingleLine(true),
			)
			if disabled {
				text.Style(s.Opacity(0.4))
			}
		}
	})
	row.Disabled(disabled).DimDisabled(false)
	if ariaLabel != "" {
		row.Label(ariaLabel)
	}
	if !disabled && onClick != nil {
		row.OnClick(onClick)
		row.OnKey(func(k ui.KeyEvent) bool {
			switch k.Key {
			case ui.KeyEnter, ui.KeySpace:
				onClick()
				return true
			}
			return false
		})
	}
	return row
}

// CheckboxOption 定制复选项。
type CheckboxOption func(*checkConfig)

type checkConfig struct {
	disabled      bool
	onChange      func()
	label         string
	indeterminate bool
	block         bool
}

// CheckboxDisabled 禁用。
func CheckboxDisabled(b bool) CheckboxOption { return func(c *checkConfig) { c.disabled = b } }

// CheckboxOnChange 状态切换回调。
func CheckboxOnChange(fn func()) CheckboxOption { return func(c *checkConfig) { c.onChange = fn } }

// CheckboxIndeterminate 半选态（部分子项选中的父项）。
func CheckboxIndeterminate(b bool) CheckboxOption {
	return func(c *checkConfig) { c.indeterminate = b }
}

// CheckboxBlock 块级显示（撑满行宽）。
func CheckboxBlock(b bool) CheckboxOption { return func(c *checkConfig) { c.block = b } }

// CheckboxAriaLabel 无障碍朗读名。
func CheckboxAriaLabel(label string) CheckboxOption { return func(c *checkConfig) { c.label = label } }

// Checkbox 受控复选项（状态由信号绑定）：
//
//	checked := ui.NewSignal(false)
//	antmobile.Checkbox(checked, "选项文字", antmobile.CheckboxOnChange(...))
func Checkbox(checked *ui.Signal[bool], label string, opts ...CheckboxOption) ui.Element {
	if checked == nil {
		panic("antmobile.Checkbox: checked signal must not be nil")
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
	el := checkRow(tok, label, cfg.label, ui.RoleCheckBox,
		func() bool { return checked.Get() }, cfg.disabled, cfg.block, func() ui.Element {
			return checkIconBox(tok,
				func() (bool, bool) { return checked.Get(), cfg.indeterminate },
				func() bool { return cfg.disabled },
			)
		}, func() {
			checked.Set(!checked.Get())
			if cfg.onChange != nil {
				cfg.onChange()
			}
		})
	// 半选是独立于 checked 的读屏状态：仅画成短横线而 Access 仍报未选，
	// 会让读屏用户误解父项状态。
	return el.AccessMixed(cfg.indeterminate)
}

// CheckboxGroupOption 定制复选组。
type CheckboxGroupOption func(*checkboxGroupConfig)

type checkboxGroupConfig struct {
	vertical bool
	disabled []bool
	onChange func(index int)
	label    string
}

// CheckboxGroupVertical 纵向排列（默认横向流式换行）。
func CheckboxGroupVertical(b bool) CheckboxGroupOption {
	return func(c *checkboxGroupConfig) { c.vertical = b }
}

// CheckboxGroupDisabled 逐项禁用（按索引）。
func CheckboxGroupDisabled(disabled []bool) CheckboxGroupOption {
	return func(c *checkboxGroupConfig) { c.disabled = disabled }
}

// CheckboxGroupOnChange 勾选变化回调（参数为索引）。
func CheckboxGroupOnChange(fn func(index int)) CheckboxGroupOption {
	return func(c *checkboxGroupConfig) { c.onChange = fn }
}

// CheckboxGroupAriaLabel 无障碍朗读名。
func CheckboxGroupAriaLabel(label string) CheckboxGroupOption {
	return func(c *checkboxGroupConfig) { c.label = label }
}

// CheckboxGroup 受控复选框组（选中集合由 ui.Set 绑定；横向 wrap 或纵向列）：
//
//	sel := ui.NewSet[int]()
//	antmobile.CheckboxGroup(sel, []string{"选项甲", "选项乙"},
//	    antmobile.CheckboxGroupOnChange(func(i int) {}))
func CheckboxGroup(selected *ui.Set[int], items []string, opts ...CheckboxGroupOption) ui.Element {
	if selected == nil {
		panic("antmobile.CheckboxGroup: selected set must not be nil (ui.Set)")
	}
	cfg := checkboxGroupConfig{}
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

	var root ui.Element
	if cfg.vertical {
		root = ui.Column().Style(s.AlignSelf(s.Start), s.Gap(sp*2))
	} else {
		root = ui.Row().Style(s.AlignSelf(s.Stretch), s.Gap(sp*2), s.Wrap(true), s.Align(s.Center))
	}
	root.Children(func() {
		for i := range items {
			idx := i
			disabled := idx < len(cfg.disabled) && cfg.disabled[idx]
			checkRow(tok, items[idx], "", ui.RoleCheckBox,
				func() bool { return selected.Has(idx) }, disabled, false, func() ui.Element {
					return checkIconBox(tok,
						func() (bool, bool) { return selected.Has(idx), false },
						func() bool { return disabled },
					)
				}, func() {
					selected.Toggle(idx)
					if cfg.onChange != nil {
						cfg.onChange(idx)
					}
				})
		}
	})
	if cfg.label != "" {
		root.Label(cfg.label)
	}
	return root
}
