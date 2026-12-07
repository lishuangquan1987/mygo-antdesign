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

	label := loc().SelectSearchLabel
	if cfg.label != "" {
		label = cfg.label
	}
	// 触发器外框与 TextInput 同款：内层原语在闭包内创建并去掉自带的边框 /
	// 内边距 / 圆角，外框统一描边，右端带下拉箭头（antd Select showSearch
	// 仍是 Select，保留箭头）。
	frame := ui.Row(c).FillWidth().
		Height(internal.ControlHeight(t, cfg.controlSize())).
		Padding(0, internal.InputPaddingX(t, cfg.controlSize())).
		Radius(t.Radius).
		Background(t.Surface).
		AlignItems(ui.Center).
		Gap(t.Space(1))
	joinRadius(frame, t.Radius)
	if cfg.disabled {
		frame.Background(internal.FillDisabled(t))
	}
	var cb ui.ComboboxParts
	arrowColor := internal.TextQuaternary(t)
	frame.Children(func() {
		// 包一层 Box：避免与上一页同位置的 TextArea 节点复用编辑器状态（同 TextInput）。
		ui.Box(c).Grow(1).Children(func() {
			cb = ui.ComboboxBase(c, query)
			cb.Input.
				Placeholder(cfg.placeholder()).
				Label(label).
				FontSize(internal.ControlFont(t, cfg.controlSize())).
				Border(0, ui.Transparent).Padding(0).Radius(0).Grow(1).
				Background(t.Surface)
			if cfg.disabled {
				cb.Input.Disabled(true).TextColor(internal.TextDisabled(t))
				cb.Input.Background(internal.FillDisabled(t))
			}
		})
		frame.Border(1, controlBorder(t, cfg))
		if !cfg.disabled {
			switch {
			case cb.Input.Focused():
				inputFocusRing(frame, t, cfg)
			case cb.Input.Hovered():
				frame.Border(1, inputStatusColor(t, controlStatus(cfg)))
			case inputEffectiveStatus(cfg.inputStatus()) != "":
				frame.Border(1, inputStatusBase(t, cfg.inputStatus()))
			}
			if frame.Hovered() {
				arrowColor = internal.TextTertiary(t)
			}
		} else {
			arrowColor = internal.TextDisabled(t)
		}
		Icon(c, Down, IconSizeDIP(t.Space(3)), IconColor(arrowColor))
	})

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
			ui.Text(c, loc().NoMatches).TextColor(t.TextMuted).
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
	return frame
}
