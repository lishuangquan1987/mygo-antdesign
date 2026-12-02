package widgets

import (
	"github.com/egoist/mygo/ui"
)

// Checkbox 复选框（antd Checkbox）。选中色为品牌色（来自主题 Accent）：
//
//	var agree bool
//	ant.Checkbox(c, &agree, "同意协议", ant.OnChange(app.validate))
func Checkbox(c *ui.Context, checked *bool, label string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		o(cfg)
	}
	t := c.Theme()

	// antd 的复选框与文字间距 8px（原生控件内部间距不可调，这里自绘一行）。
	row := ui.Row(c).Gap(t.Space(2)).AlignItems(ui.Center)
	var box ui.Element
	row.Children(func() {
		box = ui.Checkbox(c, checked, "")
		if cfg.disabled {
			box.Disabled(true)
		}
		// antd：禁用控件的标签降为次要色。
		lblColor := t.Text
		if cfg.disabled {
			lblColor = t.TextMuted
		}
		lbl := ui.Text(c, label).TextColor(lblColor).FontSize(t.FontSize)
		if !cfg.disabled && lbl.Clicked() {
			*checked = !*checked
			if cfg.onChg != nil {
				cfg.onChg()
			}
		}
	})
	if cfg.onChg != nil && box.Changed() {
		cfg.onChg()
	}
	return row
}

// RadioGroupItem 供 RadioGroup 内使用的单项。泛型对齐 antd 的受控值。
//
//	ant.RadioGroup(c, func() {
//	    ant.Radio(c, &size, "small", "小")
//	    ant.Radio(c, &size, "large", "大")
//	})
func RadioGroup(c *ui.Context, fn func()) ui.Element {
	return ui.RadioGroup(c, fn)
}

// Radio 单选项（antd Radio）。自绘圆环与内点：MyGo 原语的「禁用自动
// 变淡」会把选中内点一起洗掉，「禁用选中」与「禁用未选」看起来完全相同；
// 这里在禁用态关闭自动变淡，显式给出 antd 的禁用色（灰环 + 灰点 +
// 次要色文字），可交互性仍由 Disabled 保证。
func Radio[T comparable](c *ui.Context, selected *T, value T, label string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		o(cfg)
	}
	t := c.Theme()

	build := func() ui.Element {
		on := *selected == value
		row := ui.RadioBase(c, selected, value).Gap(t.Space(2)).AlignItems(ui.Center)
		row.Children(func() {
			dot := ui.Box(c).Size(t.Space(4), t.Space(4)).Radius(t.Space(2)).Shrink(0)
			inner := t.AccentText
			switch {
			case cfg.disabled && on:
				dot.Background(t.Surface.Mix(t.Text, 0.04)).Border(1, t.Border)
				inner = t.Text.Alpha(0.30)
			case cfg.disabled:
				dot.Background(t.Surface).Border(1, t.Border)
			case on:
				dot.Background(t.Accent)
			default:
				dot.Background(t.Surface).Border(1, t.Border.Mix(t.Text, 0.25))
				if row.Hovered() {
					dot.Border(1, t.Accent)
				}
			}
			dot.DrawOver(func(p *ui.Painter, r ui.Rect) {
				if on {
					d := t.Space(1.5)
					p.Fill(ui.Rect{X: r.X + (r.W-d)/2, Y: r.Y + (r.H-d)/2, W: d, H: d}, inner, d/2)
				}
			})
			lbl := t.Text
			if cfg.disabled {
				lbl = t.TextMuted
			}
			ui.Text(c, label).TextColor(lbl).FontSize(t.FontSize)
		})
		if cfg.disabled {
			row.Disabled(true)
			// MyGo 的禁用默认把整体按 50% 变淡；这里已显式给出 antd 禁用配色，
			// 再叠一次变淡会让「禁用选中」的圆环/内点与「禁用未选」糊成一样浅，
			// 所以关掉自动变淡（只影响这一个单选项）。
			row.DimDisabled(false)
		}
		if cfg.onChg != nil && row.Changed() {
			cfg.onChg()
		}
		return row
	}
	return build()
}

// CheckboxAll 三态复选框（全选框：全选/半选/未选），antd 表格表头场景：
//
//	var all ui.CheckState
//	ant.CheckboxAll(c, &all, "全选")
func CheckboxAll(c *ui.Context, state *ui.CheckState, label string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		o(cfg)
	}
	el := ui.CheckboxState(c, state, label)
	applyControl(el, cfg)
	return el
}
