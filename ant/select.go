package ant

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// SelectGroup 下拉分组（antd OptGroup）：组标题 + 一组选项。
type SelectGroup struct {
	Label   string
	Options []string
}

// Select 下拉选择（antd Select）。selected 与 options 由调用方持有；自绘
// antd 规格的触发器（32px 高、11px 水平内边距、6px 圆角、右侧箭头）与
// 下拉面板（32px 选项、选中/悬停浅底），键盘导航由 SelectBase 提供：
//
//	var city string
//	ant.Select(c, &city, []string{"北京", "上海", "广州"}, ant.OnChange(app.reload))
//
// 共享选项 Size / Disabled / OnChange / Placeholder / AllowClear / AriaLabel /
// Invalid（含 Warning）可用；Loading / OnClick 不生效。多选上限 SelectMultiMaxCount
// 只对 SelectMulti 生效，传给本控件会被忽略。
func Select(selected *string, options []string, opts ...ControlOption) ui.Element {
	return selectCore(selected, []SelectGroup{{Options: options}}, opts...)
}

// SelectGrouped 带分组标题的下拉（antd 分组选择）。共享选项的生效范围同
// Select（Loading / OnClick 不生效）。
func SelectGrouped(selected *string, groups []SelectGroup, opts ...ControlOption) ui.Element {
	return selectCore(selected, groups, opts...)
}

func selectCore(selected *string, groups []SelectGroup, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := c.Theme()

	before := *selected
	sel := ui.SelectBase(selected)

	// 触发器：与 Input 同高的 antd Select 外框；内边距 11（paddingSM - lineWidth）。
	border := controlBorder(t, cfg)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if !cfg.disabled && sel.Trigger.Hovered() {
		border = inputStatusColor(t, controlStatus(cfg))
	}
	// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Justify is an attribute now: put s.Justify(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .AlignItems is an attribute now: put s.Align(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
	sel.Trigger.
		Height(internal.ControlHeight(t, cfg.controlSize())).
		Padding(0, internal.InputPaddingX(t, cfg.controlSize())).
		Radius(t.Radius).
		Border(1, border).
		Background(s.Palette.Surface).
		AlignItems(s.Center).
		Justify(s.SpaceBetween).
		Gap(t.Space(1))
	joinRadius(sel.Trigger, t.Radius)
	// 聚焦（含展开中）：主色描边 + 2px 10% 光环（antd activeOutlineColor）。
	if !cfg.disabled && sel.Trigger.Focused() {
		col := inputStatusColor(t, controlStatus(cfg))
		// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(s.BoxShadow{X, Y, Blur, Spread, Color}) in the element's Style, given a signal or a function of the state; an element's shadows, outer and inset, are one s.Shadow(first, more…), in their order
		// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
		sel.Trigger.Border(1, col).Shadow(0, 0, 0, 2, col.Alpha(0.1))
	}
	if cfg.disabled {
		sel.Trigger.Disabled(true).DimDisabled(false)
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		sel.Trigger.Background(internal.FillDisabled(t))
	}
	if cfg.label != "" {
		sel.Trigger.Label(cfg.label)
	}
	sel.Trigger.Children(func() {
		label := *selected
		color := s.Palette.Text
		if label == "" {
			label, color = cfg.placeholder(), internal.PlaceholderColor(t)
		}
		if cfg.disabled {
			color = internal.TextDisabled(t)
		}
		// 文字占满剩余宽度，箭头才能稳定贴在右端（否则 SingleLine 文本
		// 会把箭头挤出触发器可视区）。
		// TODO(mygo 1.0): .FontSize(internal.ControlFont(t, cfg.controlSize())) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(s.TextColor(color), s.FontSize(internal.ControlFont(t, cfg.controlSize())), s.SingleLine(true), s.Grow(1))
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if cfg.allowClear && *selected != "" && !cfg.disabled && selectClearVisible(sel.Trigger) {
			// 清除图标（antd allowClear）：colorTextQuaternary，悬停 colorIcon。
			// 有选中项且悬停 / 聚焦 / 触屏上出现（与 SelectMulti / Cascader 的门控一致）。
			// TODO(mygo 1.0): .Size(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Radius(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			x := ui.ButtonBase().Style(s.Width(t.Space(4)), s.Height(t.Space(4)), s.Radius(t.Space(2)), s.Align(s.Center), s.Justify(s.Center)).Label(loc().ClearSelect)
			iconColor := internal.TextQuaternary(t)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if x.Hovered() {
				iconColor = internal.TextTertiary(t)
			}
			x.Children(func() {
				Icon(Close, IconSizeDIP(t.Space(2.5)), IconColor(iconColor))
			})
			// TODO(mygo 1.0): this handler changes *selected, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			x.OnClick(func() {
				// 只清值：泛型值同步与 OnChange 统一交给函数末尾的「值变化」
				// 块（与 SelectMulti / Cascader 的清除路径一致），这里不再单独
				// 触发，否则同一帧会回调两次。
				*selected = ""
			})
		}
		// 箭头（antd .ant-select-arrow）：colorTextQuaternary，悬停 colorTextTertiary。
		arrowColor := internal.TextQuaternary(t)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if cfg.disabled {
			arrowColor = internal.TextDisabled(t)
		} else if sel.Trigger.Hovered() {
			arrowColor = internal.TextTertiary(t)
		}
		Icon(Down, IconSizeDIP(t.Space(3)), IconColor(arrowColor))
	})

	// 下拉面板：4px 内边距、8px 圆角、32px 选项高、选项内边距 0 12。
	sel.Popup(func(panel ui.Element) {
		// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(s.BoxShadow{X, Y, Blur, Spread, Color}) in the element's Style, given a signal or a function of the state; an element's shadows, outer and inset, are one s.Shadow(first, more…), in their order
		// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		panel.Padding(t.Space(1)).
			Radius(t.Radius+t.Space(0.5)).
			Background(s.Palette.Surface).
			Border(1, s.Palette.Border).
			Shadow(0, 6, 16, 0, internal.PanelShadow(t))
		for _, grp := range groups {
			if grp.Label != "" {
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				head := ui.Row().Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(3)))
				head.Children(func() {
					ui.Text(grp.Label).Style(s.TextColor(internal.TextTertiary(t)), s.FontSize(internal.FontText(t, 0.86)))
				})
			}
			for _, opt := range grp.Options {
				// TODO(mygo 1.0): .AlignItems is an attribute now: put s.Align(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
				item := sel.Item(opt).
					Height(internal.ControlHeight(t, internal.SizeMiddle)).
					Padding(0, t.Space(3)).
					Radius(internal.ControlRadius(t, Small)).
					AlignItems(s.Center)
				chosen := opt == *selected
				if chosen {
					item.Background(SelectionBg(t))
				} else if item.Highlighted() {
					item.Background(internal.FillTertiary(t))
				}
				item.Children(func() {
					// TODO(mygo 1.0): .FontSize(internal.ControlFont(t, cfg.controlSize())) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					txt := ui.Text(opt).Style(s.TextColor(s.Palette.Text), s.FontSize(internal.ControlFont(t, cfg.controlSize())), s.SingleLine(true))
					if chosen {
						// antd 选中项：colorText + 600 字重。
						// TODO(mygo 1.0): .FontWeight is an attribute now: put s.FontWeight(…) in the element's Style, given a signal or a function of the state
						txt.FontWeight(600)
					}
				})
			}
		}
	})

	if *selected != before {
		if cfg.syncFn != nil {
			cfg.syncFn()
		}
		if cfg.onChg != nil {
			cfg.onChg()
		}
	}
	return sel.Trigger
}

// SelectItem 泛型下拉的一个选项（antd options 的 label / value）。
type SelectItem[T any] struct {
	// Label 显示文案（选中后触发器上也显示它）。
	Label string
	// Value 选中后写回的值。
	Value T
}

// SelectOf 泛型下拉选择（antd Select 的 labelInValue / {label, value}）：
// 值与显示文案解耦，枚举等类型无需先转字符串。共享选项的生效范围同
// Select（Loading / OnClick 不生效）：
//
//	type env struct{ name string }
//	var sel env
//	ant.SelectOf(c, &sel, []ant.SelectItem[env]{
//	    {Label: "测试", Value: env{"test"}},
//	    {Label: "生产", Value: env{"prod"}},
//	}, ant.OnChange(app.reconnect))
//
// 同一 Label 不得出现两次（选中态按 Label 回查）。
func SelectOf[T comparable](selected *T, items []SelectItem[T], opts ...ControlOption) ui.Element {
	labels := make([]string, 0, len(items))
	byLabel := make(map[string]T, len(items))
	cur := ""
	for _, it := range items {
		labels = append(labels, it.Label)
		byLabel[it.Label] = it.Value
		if it.Value == *selected {
			cur = it.Label
		}
	}
	sync := func() {
		// 清除后 Label 为空：查不到对应项，此时须显式写回零值，否则泛型值
		// 停留在旧值、下一帧又由旧值反查出旧文案（AllowClear 失效）。
		if cur == "" {
			var zero T
			*selected = zero
			return
		}
		if v, ok := byLabel[cur]; ok {
			*selected = v
		}
	}
	// syncFn 选项放在最后：controlConfig 字段逐一被 Option 覆盖时，
	// onChg 保留调用方的，syncFn 由包装器注入（见 controlConfig.syncFn）。
	opts = append(opts, func(cfg *controlConfig) { cfg.syncFn = sync })
	return Select(&cur, labels, opts...)
}
