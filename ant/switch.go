package ant

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// Switch 开关（antd Switch）。开为品牌色：
//
//	ant.Switch(c, &app.enabled, ant.OnChange(app.toggle))
//
// 尺寸对齐 antd：44×22 轨道、18px 圆形滑块、2px 内边距；选中为主色。
// 共享选项中 Size / Disabled / Loading / OnChange / AriaLabel 生效（Size 只
// 区分 Small 与其余两档）；Placeholder / AllowClear / Invalid / OnClick 不生效。
func Switch(on *bool, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	return switchControl(on, cfg)
}

// switchControl 自绘 antd Switch 轨道与滑块（原生 Switch 尺寸固定 40×22）。
// 默认高 22（字号 × 行高）、滑块 18、最小宽 44；小号高 16、滑块 12、最小宽 28。
func switchControl(on *bool, cfg *controlConfig) ui.Element {
	c := ui.Current()
	t := c.Theme()
	h, knob, minW := t.Space(5.5), t.Space(4.5), t.Space(11)
	if cfg.controlSize() == internal.SizeSmall {
		h, knob, minW = t.Space(4), t.Space(3), t.Space(7)
	}
	// TODO(mygo 1.0): .MinWidth(minW) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Height(h) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(h / 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	track := ui.ButtonBase().
		Style(style.MinWidth(minW), style.AlignSelf(style.Start), style.Height(h), style.Padding(0, t.Space(0.5)), style.Radius(h/2), style.Align(style.Center), style.Gap(t.Space(2))).
		Role(ui.RoleSwitch)
	if cfg.label != "" {
		track.Label(cfg.label)
	} else {
		track.Label(loc().SwitchLabel)
	}
	inkOff := internal.TextQuaternary(t) // antd 关闭态 = colorTextQuaternary
	switch {
	case cfg.loading:
		// antd loading：整体 65% 不透明度，滑块内显示旋转指示。
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		track.Background(inkOff)
		if *on {
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			track.Background(style.Palette.Accent)
		}
	case *on:
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		track.Background(style.Palette.Accent)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if !cfg.disabled && track.Hovered() {
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			track.Background(HoverColor(t, style.Palette.Accent))
		}
	default:
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		track.Background(inkOff)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if !cfg.disabled && track.Hovered() {
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			track.Background(internal.TextTertiary(t))
		}
	}
	if cfg.disabled || cfg.loading {
		track.Disabled(true)
		// antd 禁用 / 加载：整体 opacity 0.65，而非 MyGo 的 50% 置灰。
		// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
		track.DimDisabled(false).Style(ui.LiveOpacity(0.65))
	}
	text := func(s string) {
		if s == "" {
			return
		}
		ui.Text(s).Style(style.TextColor(style.Palette.AccentText), style.FontSize(internal.FontText(t, 0.86)), style.SingleLine(true))
	}
	knobEl := func() {
		// 把手固定为白色（antd switch.handleBg 默认 #fff，不随主题取 colorBgContainer），
		// 暗色下才不会与深色轨道融为「镂空」。
		// TODO(mygo 1.0): .Size(knob) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Radius(knob / 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		k := ui.Box().Style(style.Width(knob), style.Height(knob), style.Radius(knob/2), style.Align(style.Center), style.Justify(style.Center), style.Background(white))
		if !cfg.disabled && !cfg.loading {
			// antd：禁用 / 加载态把手不带阴影（box-shadow: none）。
			// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(s.BoxShadow{X, Y, Blur, Spread, Color}) in the element's Style, given a signal or a function of the state; an element's shadows, outer and inset, are one s.Shadow(first, more…), in their order
			k.Shadow(0, t.Space(0.5), t.Space(1), 0, internal.HandleShadow(t))
		}
		if cfg.loading {
			// 滑块里的旋转指示：Spinner 的布局尺寸是字号的 1.25 倍，
			// 用 Scale 缩到滑块内部，布局仍占一个滑块宽。
			k.Children(func() {
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				ui.Spinner().Style(style.TextColor(style.Palette.Accent)).Scale(0.62, 0.62)
			})
		}
	}
	track.Children(func() {
		// 关：滑块在左、文字在右；开：文字在左、滑块在右（antd inner 布局）。
		if *on {
			// TODO(mygo 1.0): .Justify is an attribute now: put s.Justify(…) in the element's Style, given a signal or a function of the state
			track.Justify(style.End)
			text(cfg.checkedText)
			knobEl()
		} else {
			// TODO(mygo 1.0): .Justify is an attribute now: put s.Justify(…) in the element's Style, given a signal or a function of the state
			track.Justify(style.Start)
			knobEl()
			text(cfg.uncheckedText)
		}
	})
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	if !cfg.disabled && !cfg.loading && track.Clicked() {
		*on = !*on
		if cfg.onChg != nil {
			cfg.onChg()
		}
	}
	return track
}

// SwitchWithLabel 带旁边文字的开关（组合 Switch + 标签文本）：点击文字与点击
// 轨道等效。共享选项中 Size / Disabled / Loading / OnChange / AriaLabel 生效
// （Loading 与 Disabled 时文字同样不可点）；Size 只区分 Small 与其余两档。
func SwitchWithLabel(on *bool, label string, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(style.Gap(t.Space(2)), style.Align(style.Center))
	row.Children(func() {
		switchControl(on, cfg)
		// antd：禁用控件的标签为 colorTextDisabled。
		lblColor := checkboxLabelColor(t, cfg)
		lbl := ui.Text(label).Style(style.TextColor(lblColor), style.FontSize(t.FontSize))
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		if !cfg.disabled && !cfg.loading && lbl.Clicked() {
			*on = !*on
			if cfg.onChg != nil {
				cfg.onChg()
			}
		}
	})
	return row
}
