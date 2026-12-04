package ant

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// SelectSearch 可搜索下拉（antd Select showSearch）：键入关键字过滤候选，
// 只能选中候选之一（与 Combobox 的差别是值受限）：
//
//	var city string
//	ant.SelectSearch(c, &city, []string{"北京", "上海", "广州"})
func SelectSearch(c *ui.Context, selected *string, options []string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()

	host := ui.Row(c)
	query := ui.Local(host, "ant.selectsearch.query", func() string { return *selected })
	before := *selected

	cb := ui.ComboboxBase(c, query)
	label := Loc().SelectSearchLabel
	if cfg.label != "" {
		label = cfg.label
	}
	cb.Input.
		Placeholder(cfg.placeholder()).
		Label(label).
		Height(internal.ControlHeight(t, cfg.controlSize())).
		Padding(0, internal.InputPaddingX(t, cfg.controlSize())).
		Radius(t.Radius).
		Border(1, controlBorder(t, cfg)).
		Background(t.Surface).
		FontSize(internal.ControlFont(t, cfg.controlSize()))
	if cfg.disabled {
		cb.Input.Disabled(true)
	}

	q := strings.ToLower(strings.TrimSpace(*query))
	var matched []string
	for _, opt := range options {
		if q == "" || strings.Contains(strings.ToLower(opt), q) {
			matched = append(matched, opt)
		}
	}

	cb.Popup(func(panel ui.Element) {
		panel.Padding(t.Space(1)).
			Radius(t.Radius+t.Space(0.5)).
			Background(t.Surface).
			Border(1, t.Border).
			Shadow(0, 6, 16, 0, internal.PanelShadow(t))
		for _, opt := range matched {
			opt := opt
			item := cb.Item(opt).
				Height(internal.ControlHeight(t, internal.SizeSmall)).
				Padding(0, t.Space(2)).
				Radius(t.Radius * 0.67).
				AlignItems(ui.Center)
			if opt == *selected {
				item.Background(SelectionBg(t))
			} else if item.Highlighted() {
				item.Background(t.SurfaceHover)
			}
			item.Children(func() {
				ui.Text(c, opt).TextColor(t.Text).
					FontSize(internal.ControlFont(t, cfg.controlSize())).SingleLine()
			})
		}
		if len(matched) == 0 {
			ui.Text(c, Loc().NoMatches).TextColor(t.TextMuted).
				FontSize(internal.FontText(t, 0.86)).Padding(t.Space(2))
		}
	})

	if chosen, ok := cb.Chosen(); ok {
		*selected = chosen
		*query = chosen
		if chosen != before && cfg.onChg != nil {
			cfg.onChg()
		}
	}
	return cb.Input
}
