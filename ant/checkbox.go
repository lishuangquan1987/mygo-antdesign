package ant

import (
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// Checkbox 复选框（antd Checkbox）。16px 方块、圆角 4，选中为主色实底 + 白勾，
// 悬停时未选中描边变主色、选中底色取 hover 阶；禁用为浅灰底 + 灰描边 + 25% 勾：
//
//	var agree bool
//	ant.Checkbox(c, &agree, "同意协议", ant.OnChange(app.validate))
func Checkbox(c *ui.Context, checked *bool, label string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()

	// 自绘方块 + 文字（间距 8px）；CheckboxBase 负责点击 / 空格切换与 Changed。
	row := ui.CheckboxBase(c, checked).Gap(t.Space(2)).AlignItems(ui.Center)
	row.Children(func() {
		checkboxFace(c, t, cfg, *checked, false, row.Hovered())
		ui.Text(c, label).TextColor(checkboxLabelColor(t, cfg)).FontSize(t.FontSize)
	})
	if cfg.disabled {
		row.Disabled(true)
	}
	if cfg.onChg != nil && row.Changed() {
		cfg.onChg()
	}
	return row
}

// checkboxLabelColor 复选框 / 单选框文字色：默认 colorText，禁用 colorTextDisabled。
func checkboxLabelColor(t *ui.Theme, cfg *controlConfig) ui.Color {
	if cfg.disabled {
		return internal.TextDisabled(t)
	}
	return t.Text
}

// checkboxFace 绘制 16px 复选方块（antd checkbox）：checked 实底 + 白勾；mixed 为
// 白底灰描边 + 8px 主色方块点；未选中白底灰描边，悬停描边主色；禁用浅灰底。
func checkboxFace(c *ui.Context, t *ui.Theme, cfg *controlConfig, checked, mixed, hovered bool) ui.Element {
	box := ui.Box(c).Size(t.Space(4), t.Space(4)).
		Radius(internal.ControlRadius(t, Small)).Center().Shrink(0)
	var fg ui.Color
	switch {
	case cfg.disabled:
		box.Background(internal.FillDisabled(t)).Border(1, t.Border)
		fg = internal.TextDisabled(t)
	case checked:
		bg := t.Accent
		if hovered {
			bg = HoverColor(t, t.Accent)
		}
		box.Background(bg).Border(1, bg)
		fg = white
	case mixed:
		box.Background(t.Surface).Border(1, t.Border)
		if hovered {
			box.Border(1, t.Accent)
		}
	default:
		box.Background(t.Surface).Border(1, t.Border)
		if hovered {
			box.Border(1, t.Accent)
		}
	}
	box.Children(func() {
		switch {
		case checked:
			Icon(c, Check, t.Space(2.5), WithColor(fg))
		case mixed:
			dot := t.Accent
			if cfg.disabled {
				dot = internal.TextDisabled(t)
			}
			ui.Box(c).Size(t.Space(2), t.Space(2)).Background(dot)
		}
	})
	return box
}

// CheckboxAll 三态复选框（全选框：全选 / 半选 / 未选），antd 表格表头场景：
//
//	var all ui.CheckState
//	ant.CheckboxAll(c, &all, "全选")
func CheckboxAll(c *ui.Context, state *ui.CheckState, label string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	row := ui.CheckboxStateBase(c, state).Gap(t.Space(2)).AlignItems(ui.Center)
	row.Children(func() {
		checkboxFace(c, t, cfg, *state == ui.CheckOn, *state == ui.CheckMixed, row.Hovered())
		ui.Text(c, label).TextColor(checkboxLabelColor(t, cfg)).FontSize(t.FontSize)
	})
	if cfg.disabled {
		row.Disabled(true)
	}
	if cfg.onChg != nil && row.Changed() {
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

// Radio 单选项（antd Radio）。自绘 16px 圆环与内点：MyGo 原语的「禁用自动
// 变淡」会把选中内点一起洗掉，「禁用选中」与「禁用未选」看起来完全相同；
// 这里在禁用态关闭自动变淡，显式给出 antd 的禁用色（灰环 + 灰点 +
// 禁用色文字），可交互性仍由 Disabled 保证。
func Radio[T comparable](c *ui.Context, selected *T, value T, label string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()

	on := *selected == value
	row := ui.RadioBase(c, selected, value).Gap(t.Space(2)).AlignItems(ui.Center)
	row.Children(func() {
		dot := ui.Box(c).Size(t.Space(4), t.Space(4)).Radius(t.Space(2)).Shrink(0)
		inner := white
		switch {
		case cfg.disabled && on:
			// antd：禁用选中为白底灰环 + 禁用色内点。
			dot.Background(t.Surface).Border(1, t.Border)
			inner = internal.TextDisabled(t)
		case cfg.disabled:
			dot.Background(internal.FillDisabled(t)).Border(1, t.Border)
		case on:
			bg := t.Accent
			if row.Hovered() {
				bg = HoverColor(t, t.Accent)
			}
			dot.Background(bg).Border(1, bg)
		default:
			dot.Background(t.Surface).Border(1, t.Border)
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
		ui.Text(c, label).TextColor(checkboxLabelColor(t, cfg)).FontSize(t.FontSize)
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
