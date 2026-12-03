package ant

import (
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// Select 下拉选择（antd Select）。selected 与 options 由调用方持有；自绘
// antd 规格的触发器（32px 高、11px 水平内边距、6px 圆角、右侧箭头）与
// 下拉面板（32px 选项、选中/悬停浅底），键盘导航由 SelectBase 提供：
//
//	var city string
//	ant.Select(c, &city, []string{"北京", "上海", "广州"}, ant.OnChange(app.reload))
//
// SelectGroup 下拉分组（antd OptGroup）：组标题 + 一组选项。
type SelectGroup struct {
	Label   string
	Options []string
}

func Select(c *ui.Context, selected *string, options []string, opts ...ControlOption) ui.Element {
	return selectCore(c, selected, []SelectGroup{{Options: options}}, opts...)
}

// SelectGrouped 带分组标题的下拉（antd 分组选择）。
func SelectGrouped(c *ui.Context, selected *string, groups []SelectGroup, opts ...ControlOption) ui.Element {
	return selectCore(c, selected, groups, opts...)
}

func selectCore(c *ui.Context, selected *string, groups []SelectGroup, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		o(cfg)
	}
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
	// 聚焦（含展开中）：主色描边 + 2px 10% 光环（antd activeOutlineColor）。
	if !cfg.disabled && sel.Trigger.Focused() {
		col := inputStatusColor(t, controlStatus(cfg))
		sel.Trigger.Border(1, col).Shadow(0, 0, 0, 2, col.Alpha(0.1))
	}
	if cfg.disabled {
		sel.Trigger.Disabled(true).DimDisabled(false)
		sel.Trigger.Background(internal.FillDisabled(t))
	}
	sel.Trigger.Children(func() {
		label := *selected
		color := t.Text
		if label == "" {
			label, color = cfg.placeholder(), internal.PlaceholderColor(t)
		}
		if cfg.disabled {
			color = internal.TextDisabled(t)
		}
		// 文字占满剩余宽度，箭头才能稳定贴在右端（否则 SingleLine 文本
		// 会把箭头挤出触发器可视区）。
		ui.Text(c, label).TextColor(color).
			FontSize(internal.ControlFont(t, cfg.controlSize())).SingleLine().Grow(1)
		if cfg.allowClear && *selected != "" && !cfg.disabled {
			// 清除图标（antd allowClear）：colorTextQuaternary，悬停 colorIcon。
			x := ui.ButtonBase(c).Size(t.Space(4), t.Space(4)).Radius(t.Space(2)).
				Center().Label("清空选择")
			iconColor := internal.TextQuaternary(t)
			if x.Hovered() {
				iconColor = internal.TextTertiary(t)
			}
			x.Children(func() {
				Icon(c, Close, t.Space(2.5), WithColor(iconColor))
			})
			if x.Clicked() {
				*selected = ""
				if cfg.onChg != nil {
					cfg.onChg()
				}
			}
		}
		// 箭头（antd .ant-select-arrow）：colorTextQuaternary，悬停 colorTextTertiary。
		arrowColor := internal.TextQuaternary(t)
		if cfg.disabled {
			arrowColor = internal.TextDisabled(t)
		} else if sel.Trigger.Hovered() {
			arrowColor = internal.TextTertiary(t)
		}
		Icon(c, Down, t.Space(3), WithColor(arrowColor))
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
				opt := opt
				item := sel.Item(opt).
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

	if *selected != before && cfg.onChg != nil {
		cfg.onChg()
	}
	return sel.Trigger
}
