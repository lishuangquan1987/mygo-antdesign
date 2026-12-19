package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Checkbox / Radio（antd-mobile v5.43.0 换肤，docs/design/16 §6.5）。
//
// 视觉规格（checkbox.less）：图标 22px 圆形、1px Light 描边；选中主色底 +
// 白色对勾；indeterminate 白底主色；文字第 9 档（17px）、左间距 8px；
// 禁用文字 40%、图标 FillContent 底。Radio 与 Checkbox 同尺寸，
// 选中为实心圆点（外环主色、内点主色）。

const checkboxSize = float32(22) // checkbox.less --icon-size: 22px（组件基准）

// checkGlyph 复选图标状态。
type checkGlyph struct {
	checked       bool
	indeterminate bool
	radio         bool
}

// drawCheckIcon 绘制复选 / 单选图标（状态由调用方的 Dynamic 子树重建驱动）。
func drawCheckIcon(g checkGlyph, tok *MobileToken) ui.Element {
	el := ui.Box().Style(
		s.Width(checkboxSize), s.Height(checkboxSize),
		s.Radius(checkboxSize),
		s.Shrink(0),
	)
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		switch {
		case g.checked && g.radio:
			// 单选选中：白底 + 主色圆点 + 主色环。
			p.Fill(r, tok.Background, checkboxSize/2)
			p.Border(r, tok.Primary, 1, checkboxSize/2)
			dot := r.W * 0.45
			p.Fill(ui.Rect{X: r.X + (r.W-dot)/2, Y: r.Y + (r.H-dot)/2, W: dot, H: dot}, tok.Primary, dot/2)
		case g.checked:
			// 复选选中：主色底 + 白色对勾。
			p.Fill(r, tok.Primary, checkboxSize/2)
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			var mark ui.Path
			mark.MoveTo(cx-5, cy)
			mark.LineTo(cx-1.5, cy+3.5)
			mark.LineTo(cx+5, cy-3.5)
			p.StrokePath(&mark, 2, tok.TextLightSolid)
		case g.indeterminate:
			// 半选：白底 + 主色短横。
			p.Fill(r, tok.Background, checkboxSize/2)
			p.Border(r, tok.Light, 1, checkboxSize/2)
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			p.Fill(ui.Rect{X: cx - 5, Y: cy - 1, W: 10, H: 2}, tok.Primary, 1)
		case g.radio:
			// 单选未选中：白底 + Light 环。
			p.Fill(r, tok.Background, checkboxSize/2)
			p.Border(r, tok.Light, 1, checkboxSize/2)
		default:
			// 复选未选中：透明底 + Light 环。
			p.Border(r, tok.Light, 1, checkboxSize/2)
		}
	})
	return el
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
	sp := tok.Spacing
	row := ui.Row().Style(
		s.Align(s.Center),
		s.AlignSelf(s.Start),
		s.Shrink(0),
	)
	if cfg.block {
		row.Style(s.AlignSelf(s.Stretch))
	}
	row.Children(func() {
		ui.Dynamic(func() {
			drawCheckIcon(checkGlyph{checked: checked.Get(), indeterminate: cfg.indeterminate}, tok)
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
	guard := cfg.disabled
	row.Disabled(guard).DimDisabled(false)
	if cfg.label != "" {
		row.Label(cfg.label)
	}
	row.OnClick(func() {
		if guard {
			return
		}
		checked.Set(!checked.Get())
		if cfg.onChange != nil {
			cfg.onChange()
		}
	})
	return row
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
		root = ui.Column().Style(s.AlignSelf(s.Start), s.Gap(sp*3))
	} else {
		root = ui.Row().Style(s.AlignSelf(s.Stretch), s.Gap(sp*3), s.Wrap(true), s.Align(s.Center))
	}
	root.Children(func() {
		for i := range items {
			idx := i
			disabled := idx < len(cfg.disabled) && cfg.disabled[idx]
			row := ui.Row().Style(
				s.Align(s.Center),
				s.Shrink(0),
				s.AlignSelf(s.Start),
			)
			row.Children(func() {
				ui.Dynamic(func() {
					drawCheckIcon(checkGlyph{checked: selected.Has(idx)}, tok)
				})
				ui.Text(items[idx]).Style(
					s.TextColor(tok.Text),
					s.FontSize(tok.FontSize(9)),
					s.PaddingStart(sp*2),
					s.SingleLine(true),
				)
			})
			row.Disabled(disabled).DimDisabled(false)
			if disabled {
				row.Style(s.Opacity(0.4))
				continue
			}
			row.OnClick(func() {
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
