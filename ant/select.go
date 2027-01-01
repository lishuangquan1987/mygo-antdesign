package ant

import (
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
func Select(c *ui.Context, selected *string, options []string, opts ...ControlOption) ui.Element {
	return selectCore(c, selected, []SelectGroup{{Options: options}}, opts...)
}

// SelectGrouped 带分组标题的下拉（antd 分组选择）。共享选项的生效范围同
// Select（Loading / OnClick 不生效）。
func SelectGrouped(c *ui.Context, selected *string, groups []SelectGroup, opts ...ControlOption) ui.Element {
	return selectCore(c, selected, groups, opts...)
}

// selectTriggerCursor 是 antd 6.7.2 select-input.js 的触发器根 cursor：
// :107 基础 pointer；:280-282 show-search 非 disabled 为 text；:178-185
// disabled 根与 input 都是 not-allowed（disabled 优先于 show-search 的 text）。
// Select 用 pointer；SelectMulti（mode="multiple" 默认 showSearch=true：
// rc-select useSearchConfig.js:24 在 multiple && showSearch===undefined 时
// 返回 true，BaseSelect/index.js:457 加 -show-search 类）与 SelectSearch/
// Combobox/Autocomplete 的 show-search 形态用 text。Clear 子节点仍以自身
// pointer 覆盖。
func selectTriggerCursor(cfg *controlConfig, searchable bool) ui.Cursor {
	if cfg.disabled {
		return ui.CursorNotAllowed
	}
	if searchable {
		return ui.CursorText
	}
	return ui.CursorPointer
}

func selectCore(c *ui.Context, selected *string, groups []SelectGroup, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := c.Theme()

	before := *selected
	sel := ui.SelectBase(c, selected)

	// 触发器：与 Input 同高的 antd Select 外框；内边距 11（paddingSM - lineWidth）。
	border := controlBorder(t, cfg)
	if !cfg.disabled && sel.Trigger.Hovered() {
		border = inputStatusColor(t, controlStatus(cfg))
	}
	sel.Trigger.
		Height(internal.ControlHeight(t, cfg.controlSize())).
		Padding(0, internal.InputPaddingX(t, cfg.controlSize())).
		Radius(t.Radius).
		Border(1, border).
		Background(t.Surface).
		AlignItems(ui.Center).
		Justify(ui.SpaceBetween).
		Gap(t.Space(1))
	sel.Trigger.Cursor(selectTriggerCursor(cfg, false))
	joinRadius(sel.Trigger, t.Radius)
	// antd 6.7.2 `.ant-select` 根 `transition: all 300ms`（select-input.js:104；
	// 未写 timing-function → CSS 默认 ease）：hover/focus 描边与焦点阴影补间。
	triggerMotion := internal.MotionSelectTrigger()
	sel.Trigger.Transition(ui.ElementTransition{
		Duration: triggerMotion.Duration,
		Ease:     triggerMotion.Ease,
		Colors:   true,
		Shadows:  true,
	})
	// 聚焦（含展开中）：主色描边 + 2px 10% 光环（antd activeOutlineColor）。
	if !cfg.disabled && sel.Trigger.Focused() {
		col := inputStatusBase(t, controlStatus(cfg))
		sel.Trigger.Border(1, col).Shadow(0, 0, 0, 2, col.Alpha(0.1))
	}
	if cfg.disabled {
		sel.Trigger.Disabled(true).DimDisabled(false)
		sel.Trigger.Background(internal.FillDisabled(t))
	}
	if cfg.label != "" {
		sel.Trigger.Label(cfg.label)
	}
	sel.Trigger.Children(func() {
		label := *selected
		color := t.Text
		if label == "" {
			label, color = cfg.placeholder(), internal.PlaceholderColor(t)
		}
		if cfg.disabled {
			color = internal.TextDisabled(t)
		} else if *selected != "" && sel.Open() {
			// antd 6 select-input.js：打开时 single 已选文案 opacity .25
			// （v2 select.go 同）；占位 / 禁用分支优先。
			color = t.Text.Alpha(0.25)
		}
		// 文字占满剩余宽度，箭头才能稳定贴在右端（否则 SingleLine 文本
		// 会把箭头挤出触发器可视区）。
		ui.Text(c, label).TextColor(color).
			FontSize(internal.ControlFont(t, cfg.controlSize())).SingleLine().Grow(1)
		if cfg.allowClear {
			showClear := *selected != "" && !cfg.disabled && selectClearVisible(c, sel.Trigger)
			var x ui.Element
			if showClear {
				// 清除图标（antd allowClear 的默认 CloseCircleFilled）：colorTextQuaternary，
				// 悬停或 focus-visible 为 colorIcon，切换走 200ms CSS ease color 补间。
				// 有选中项且悬停 / 聚焦 / 触屏上出现（与 SelectMulti / Cascader 的门控一致）。
				x = ui.ButtonBase(c).Size(t.Space(4), t.Space(4)).Radius(t.Space(2)).
					Center().Label(loc().ClearSelect).KeepFocus().Cursor(ui.CursorPointer)
			}
			iconColor := selectClearIconColor(t, sel.Trigger, showClear && (x.Hovered() || x.FocusVisible()))
			if showClear {
				x.Children(func() { clearIcon(c, iconColor) })
				if x.Clicked() {
					// 只清值：泛型值同步与 OnChange 统一交给函数末尾的「值变化」
					// 块（与 SelectMulti / Cascader 的清除路径一致），这里不再单独
					// 触发，否则同一帧会回调两次。
					*selected = ""
					sel.Trigger.Focus()
				}
				// antd select/style/index.js：clear 可见时 `suffix:not(:last-child)`
				// opacity 0（v2 用 ui.Show(clear, arrow)）；同槽互斥，clear return。
				return
			}
		}
		// 箭头（antd .ant-select-suffix）：启用恒 colorTextQuaternary，无
		// hover/focus 变色；禁用 colorTextDisabled。
		arrowColor := internal.TextQuaternary(t)
		if cfg.disabled {
			arrowColor = internal.TextDisabled(t)
		}
		Icon(c, Down, IconSizeDIP(t.Space(3)), IconColor(arrowColor))
	})

	// 下拉面板：4px 内边距、8px 圆角、32px 选项高、选项内边距 0 12。
	sel.Popup(func(panel ui.Element) {
		panel.Padding(t.Space(1)).
			Radius(t.Radius+t.Space(0.5)).
			Background(t.Surface).
			Border(1, t.Border).
			Shadow(0, 6, 16, 0, internal.PanelShadow(t))
		for _, grp := range groups {
			if grp.Label != "" {
				head := ui.Row(c).FillWidth().Padding(t.Space(1), t.Space(3))
				head.Children(func() {
					ui.Text(c, grp.Label).TextColor(internal.TextTertiary(t)).
						FontSize(internal.FontText(t, 0.86))
				})
			}
			for _, opt := range grp.Options {
				item := sel.Item(opt).Cursor(ui.CursorPointer).
					Height(internal.ControlHeight(t, internal.SizeMiddle)).
					Padding(0, t.Space(3)).
					Radius(internal.ControlRadius(t, Small)).
					AlignItems(ui.Center)
				chosen := opt == *selected
				if chosen {
					item.Background(SelectionBg(t))
				} else if item.Highlighted() {
					item.Background(internal.FillTertiary(t))
				}
				item.Children(func() {
					txt := ui.Text(c, opt).TextColor(t.Text).
						FontSize(internal.ControlFont(t, cfg.controlSize())).SingleLine()
					if chosen {
						// antd 选中项：colorText + 600 字重。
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
func SelectOf[T comparable](c *ui.Context, selected *T, items []SelectItem[T], opts ...ControlOption) ui.Element {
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
	return Select(c, &cur, labels, opts...)
}
