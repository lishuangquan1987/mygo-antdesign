package widgets

import (
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
	"github.com/lishuangquan1987/mygo-antdesign/internal/icon"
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

	// 触发器：与 Input 同高的 antd Select 外框。
	sel.Trigger.
		Height(internal.ControlHeight(t, cfg.controlSize())).
		Padding(0, t.Space(3)).
		Radius(t.Radius).
		Border(1, controlBorder(t, cfg)).
		Background(t.Surface).
		AlignItems(ui.Center).
		Justify(ui.SpaceBetween).
		Gap(t.Space(1))
	if cfg.disabled {
		sel.Trigger.Disabled(true)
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
			x := ui.ButtonBase(c).Size(t.Space(4), t.Space(4)).Radius(t.Space(2)).
				Center().Label("清空选择")
			x.Children(func() {
				icon.Icon(c, icon.Close, t.Space(2.5), icon.WithColor(t.TextMuted))
			})
			if x.Hovered() {
				x.Background(t.SurfaceHover)
			}
			if x.Clicked() {
				*selected = ""
				if cfg.onChg != nil {
					cfg.onChg()
				}
			}
		}
		icon.Icon(c, icon.Down, t.Space(3), icon.WithColor(map[bool]ui.Color{true: internal.TextDisabled(t), false: t.TextMuted}[cfg.disabled]))
	})

	// 下拉面板：8px 内边距、6px 圆角、32px 选项高。
	sel.Popup(func(panel ui.Element) {
		panel.Padding(t.Space(1)).
			Radius(t.Radius+t.Space(0.5)).
			Background(t.Surface).
			Border(1, t.Border).
			Shadow(0, 6, 16, 0, internal.PanelShadow(t))
		for _, grp := range groups {
			if grp.Label != "" {
				head := ui.Row(c).FillWidth().Padding(t.Space(1), t.Space(2))
				head.Children(func() {
					ui.Text(c, grp.Label).TextColor(t.TextMuted).
						FontSize(internal.FontText(t, 0.86))
				})
			}
			for _, opt := range grp.Options {
				opt := opt
				item := sel.Item(opt).
					Height(internal.ControlHeight(t, internal.SizeSmall)).
					Padding(0, t.Space(2)).
					Radius(t.Radius * 0.67).
					AlignItems(ui.Center)
				if opt == *selected {
					item.Background(internal.SelectionBg(t))
				} else if item.Highlighted() {
					item.Background(t.SurfaceHover)
				}
				item.Children(func() {
					ui.Text(c, opt).TextColor(t.Text).
						FontSize(internal.ControlFont(t, cfg.controlSize())).SingleLine()
				})
			}
		}
	})

	if *selected != before && cfg.onChg != nil {
		cfg.onChg()
	}
	return sel.Trigger
}
