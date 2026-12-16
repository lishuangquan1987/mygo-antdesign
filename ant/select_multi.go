package ant

import (
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// SelectMulti 多选下拉（antd Select mode="multiple"）。selected 由调用方
// 持有，点击选项切换选中，触发器内以标签展示已选：
//
//	var tags []string
//	ant.SelectMulti(c, &tags, []string{"前端", "后端", "设计"}, ant.OnChange(app.save))
//
// 共享选项 Size / Disabled / OnChange / Placeholder / AllowClear / AriaLabel /
// Invalid（含 Warning）可用；Loading / OnClick 不生效。专属选项
// SelectMultiMaxCount 限定最多可选几项。
func SelectMulti(selected *[]string, options []string, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := c.Theme()
	before := slices.Clone(*selected)

	host := ui.Row()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(host, "ant.selectmulti.open", func() bool { return false })
	has := func(v string) bool { return slices.Contains(*selected, v) }

	// TODO(mygo 1.0): .MinHeight(internal.ControlHeight(t, cfg.controlSize()) - 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	trigger := ui.ButtonBase().
		// MinHeight 不含描边（单选 Select 的 Height 含描边）：减去上下 1px 描边，
		// 两者的总高才一致（中档 32、小档 24）。
		Style(style.MinHeight(internal.ControlHeight(t, cfg.controlSize())-2), style.Padding(t.Space(1), t.Space(2)), style.Radius(t.Radius), style.BorderWidth(1), style.BorderColor(controlBorder(t, cfg)), style.Background(style.Palette.
			Surface), style.Align(style.Center), style.Gap(t.Space(1)))
	if cfg.label != "" {
		trigger.Label(cfg.label)
	} else {
		trigger.Label(loc().SelectMultiLabel)
	}
	if cfg.disabled {
		trigger.Disabled(true)
	}
	trigger.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		chips := ui.Row().Style(style.Gap(t.Space(1)), style.Align(style.Center), style.Grow(1))
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if trigger.Hovered() && !cfg.disabled {
			// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
			trigger.Border(1, inputStatusColor(t, cfg.inputStatus())) // antd hoverBorderColor
		}
		chips.Children(func() {
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if len(*selected) == 0 {
				// TODO(mygo 1.0): .TextColor(map[bool]style.Color{true: internal.TextDisabled(t), false: internal.PlaceholderColor(t)}[cfg.disabled]) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .FontSize(internal.ControlFont(t, cfg.controlSize())) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(cfg.placeholder()).Style(style.TextColor(map[bool]style.Color{true: internal.TextDisabled(t), false: internal.PlaceholderColor(t)}[cfg.disabled]), style.FontSize(internal.ControlFont(t, cfg.controlSize())))
				return
			}
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for _, v := range *selected {
				// antd 标签高度 multipleItemHeight：small 16 / middle 24 / large 32，
				// 文字继承 14px；内边距 inline-start 8 / inline-end 4，移除图标 colorTextQuaternary。
				chipH := t.Space(6)
				switch cfg.controlSize() {
				case internal.SizeSmall:
					chipH = t.Space(4)
				case internal.SizeLarge:
					chipH = t.Space(8)
				}
				// TODO(mygo 1.0): .Height(chipH) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				chip := ui.Row().Style(style.Height(chipH), style.Padding(0, t.Space(1)), style.Radius(t.Radius*0.67), style.Background(internal.FillSecondary(t)), style.Align(style.Center), style.Gap(t.Space(1)))
				chip.Children(func() {
					// 小档标签 16px 高，文字用 12px（antd small 标签字号）；其余档继承 14px。
					tagFont := t.FontSize
					if cfg.controlSize() == internal.SizeSmall {
						tagFont = internal.FontText(t, 0.86)
					}
					// TODO(mygo 1.0): .PaddingStart(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.PaddingStart(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(v).Style(style.TextColor(style.Palette.Text), style.FontSize(tagFont), style.PaddingStart(t.Space(1)), style.SingleLine(true))
					// TODO(mygo 1.0): .Size(t.Space(3.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Radius(t.Space(1.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					x := ui.ButtonBase().Style(style.Width(t.Space(3.5)), style.Height(t.Space(3.5)), style.Radius(t.Space(1.75)), style.Align(style.Center), style.Justify(style.Center)).Label(sprintf(loc().RemoveTagFormat, v))
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					if x.Hovered() {
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						x.Background(style.Palette.Text.Alpha(0.08))
					}
					x.Children(func() {
						Icon(Close, IconSizeDIP(t.Space(2)), IconColor(internal.TextQuaternary(t)))
					})
					// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
					if x.Clicked() && !cfg.disabled {
						*selected = slices.DeleteFunc(*selected, func(s string) bool { return s == v })
					}
				})
			}
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if cfg.allowClear && len(*selected) > 0 && !cfg.disabled && selectClearVisible(trigger) {
			// 清除图标（antd allowClear）：有选中项且悬停 / 聚焦 / 触屏上出现，替代下拉箭头。
			// TODO(mygo 1.0): .Size(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Radius(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			x := ui.ButtonBase().Style(style.Width(t.Space(4)), style.Height(t.Space(4)), style.Radius(t.Space(2)), style.Align(style.Center), style.Justify(style.Center)).Label(loc().ClearSelect)
			x.Children(func() {
				Icon(Close, IconSizeDIP(t.Space(2.5)), IconColor(internal.TextQuaternary(t)))
			})
			// TODO(mygo 1.0): this handler changes *selected, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			x.OnClick(func() {
				*selected = nil
			})
		} else {
			Icon(Down, IconSizeDIP(t.Space(3)), IconColor(internal.TextQuaternary(t))) // antd 箭头 colorTextQuaternary（与单选 Select 一致）
		}
	})
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	if trigger.Clicked() && !cfg.disabled {
		*open = !*open
	}

	ui.PopoverBase(trigger, open, func(panel ui.Element) {
		internal.PopupPanel(t, panel)
		// 下拉宽度对齐触发器：antd 的 Select 下拉最小宽度等于选择框宽度（多选
		// 全宽时尤其明显，此前固定 224 会缩成一条窄菜单）。触发器已在上一帧
		// 完成布局，取它的宽度扣掉面板内边距与描边即为内容宽度。
		w := trigger.Bounds().W
		if w > 0 {
			w -= 2*t.Space(1) + 2
		}
		// TODO(mygo 1.0): .Width(t.Space(56)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		box := ui.Column().Style(style.Width(t.Space(56)), style.Gap(t.Space(1)), style.Padding(t.Space(1)))
		if w > t.Space(56) {
			// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
			box.Width(w)
		}
		box.Children(func() {
			for _, opt := range options {
				// TODO(mygo 1.0): .Height(internal.ControlHeight(t, cfg.controlSize())) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				item := ui.ButtonBase().Style(style.Width(style.Fill), style.Height(internal.ControlHeight(t, cfg.controlSize())), style.Padding(0, t.Space(2)), style.Radius(t.Radius*0.67), style.Justify(style.Start), style.Align(style.Center), style.Gap(t.Space(2)))
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				if item.Hovered() {
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					item.Background(style.Palette.SurfaceHover)
				}
				item.Children(func() {
					// TODO(mygo 1.0): .Size(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Radius(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					box := ui.Box().Style(style.Width(t.Space(4)), style.Height(t.Space(4)), style.Radius(t.Space(0.5)), style.BorderWidth(1), style.BorderColor(style.Palette.
						Border), style.Align(style.Center), style.Justify(style.Center))
					if has(opt) {
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						box.Background(style.Palette.Accent)
						// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
						box.Border(1, style.Palette.Accent)
						box.Children(func() {
							Icon(Check, IconSizeDIP(t.Space(2.5)), IconColor(style.Palette.AccentText))
						})
					} else {
						box.Children(func() {})
					}
					// TODO(mygo 1.0): .FontSize(internal.ControlFont(t, cfg.controlSize())) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(opt).Style(style.TextColor(style.Palette.Text), style.FontSize(internal.ControlFont(t, cfg.controlSize())), style.SingleLine(true))
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … }) (left as it is: the if has an init, an else, or leaves the function)
				if item.Clicked() {
					if has(opt) {
						*selected = slices.DeleteFunc(*selected, func(s string) bool { return s == opt })
					} else {
						if cfg.maxCount > 0 && len(*selected) >= cfg.maxCount {
							continue
						}
						*selected = append(*selected, opt)
					}
				}
			}
		})
	})

	if !slices.Equal(before, *selected) && cfg.onChg != nil {
		cfg.onChg()
	}
	return host
}
