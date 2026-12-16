package ant

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// SelectSearch 可搜索下拉（antd Select showSearch）：键入关键字过滤候选，
// 只能选中候选之一（与 Combobox 的差别是值受限）。*selected 是唯一真源：调用方
// 程序化改值会同步到触发器与过滤关键字。共享选项 Size / Disabled / OnChange /
// OnSubmit / Placeholder / AllowClear / AriaLabel / Invalid（含 Warning）可用
// （OnSubmit 只在 Enter 未命中候选时触发）；Loading / OnClick 不生效：
//
//	var city string
//	ant.SelectSearch(c, &city, []string{"北京", "上海", "广州"})
func SelectSearch(selected *string, options []string, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := c.Theme()

	host := ui.Row()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	query := ui.Local(host, "ant.selectsearch.query", func() string { return *selected })
	// *selected 是唯一真源：调用方程序化改值（与上一帧记录不同）时同步到
	// 输入框，否则首帧之后再也不会读取 *selected。
	lastSel := ui.Local(host, "ant.selectsearch.last", func() string { return *selected })
	if *selected != *lastSel {
		*query = *selected
		*lastSel = *selected
	}
	before := *selected

	label := loc().SelectSearchLabel
	if cfg.label != "" {
		label = cfg.label
	}
	// 触发器外框与 TextInput 同款：内层原语在闭包内创建并去掉自带的边框 /
	// 内边距 / 圆角，外框统一描边，右端带下拉箭头（antd Select showSearch
	// 仍是 Select，保留箭头）。
	// TODO(mygo 1.0): .Height(internal.ControlHeight(t, cfg.controlSize())) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(internal.InputPaddingX(t, cfg.controlSize())) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	frame := ui.Row().Style(s.Width(s.Fill), s.Height(internal.ControlHeight(t, cfg.controlSize())), s.Padding(0, internal.InputPaddingX(t, cfg.controlSize())), s.Radius(t.Radius), s.Background(s.Palette.
		Surface), s.Align(s.Center), s.Gap(t.Space(1)))
	joinRadius(frame, t.Radius)
	if cfg.disabled {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		frame.Background(internal.FillDisabled(t))
	}
	var cb ui.ComboboxParts
	arrowColor := internal.TextQuaternary(t)
	frame.Children(func() {
		// 包一层 Box：避免与上一页同位置的 TextArea 节点复用编辑器状态（同 TextInput）。
		ui.Box().Style(s.Grow(1)).Children(func() {
			cb = ui.ComboboxBase(query)
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .FontSize is an attribute now: put s.FontSize(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .PlaceholderColor is an attribute now: put s.PlaceholderColor(…) in the element's Style, given a signal or a function of the state
			cb.Input.
				Placeholder(cfg.placeholder()).
				PlaceholderColor(internal.PlaceholderColor(t)). // antd 占位 colorTextPlaceholder（此前落到原生默认的 65% 灰，像已输入的值）
				Label(label).
				FontSize(internal.ControlFont(t, cfg.controlSize())).
				Border(0, s.Transparent).Padding(0).Radius(0).Grow(1).
				Background(s.Palette.Surface)
			if cfg.disabled {
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				cb.Input.Disabled(true).DimDisabled(false).TextColor(internal.TextDisabled(t)) // 关闭自动淡出（同 Combobox）
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				cb.Input.Background(internal.FillDisabled(t))
			}
		})
		// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
		frame.Border(1, controlBorder(t, cfg))
		if !cfg.disabled {
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			switch {
			case cb.Input.Focused():
				inputFocusRing(frame, t, cfg)
			case cb.Input.Hovered():
				// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
				frame.Border(1, inputStatusColor(t, controlStatus(cfg)))
			case inputEffectiveStatus(cfg.inputStatus()) != "":
				// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
				frame.Border(1, inputStatusBase(t, cfg.inputStatus()))
			}
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if frame.Hovered() {
				arrowColor = internal.TextTertiary(t)
			}
		} else {
			arrowColor = internal.TextDisabled(t)
		}
		// 清除按钮（antd allowClear）：有选中项且悬停 / 聚焦 / 触屏上出现，替代下拉箭头。
		if cfg.allowClear && *selected != "" && !cfg.disabled && selectClearVisible(frame) {
			clearControl(t, func() {
				*selected = ""
				*query = ""
				*lastSel = ""
				if cfg.onChg != nil {
					cfg.onChg()
				}
			})
			return
		}
		Icon(Down, IconSizeDIP(t.Space(3)), IconColor(arrowColor))
	})

	q := strings.ToLower(strings.TrimSpace(*query))
	var matched []string
	for _, opt := range options {
		if q == "" || strings.Contains(strings.ToLower(opt), q) {
			matched = append(matched, opt)
		}
	}

	cb.Popup(func(panel ui.Element) {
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
		for _, opt := range matched {
			item := cb.Item(opt).
				Height(internal.ControlHeight(t, cfg.controlSize())).
				Padding(0, t.Space(2)).
				Radius(t.Radius * 0.67).
				AlignItems(s.Center)
			if opt == *selected {
				item.Background(SelectionBg(t))
			} else if item.Highlighted() {
				item.Background(s.Palette.SurfaceHover)
			}
			item.Children(func() {
				// TODO(mygo 1.0): .FontSize(internal.ControlFont(t, cfg.controlSize())) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(opt).Style(s.TextColor(s.Palette.Text), s.FontSize(internal.ControlFont(t, cfg.controlSize())), s.SingleLine(true))
			})
		}
		if len(matched) == 0 {
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(loc().NoMatches).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(internal.FontText(t, 0.86)), s.Padding(t.Space(2)))
		}
	})

	// TODO(mygo 1.0): Submitted() is gone: run the code in .OnSubmit(func() { … })
	if chosen, ok := cb.Chosen(); ok {
		*selected = chosen
		*query = chosen
		*lastSel = chosen
		if chosen != before && cfg.onChg != nil {
			cfg.onChg()
		}
	} else if cfg.onSub != nil && cb.Input.Submitted() {
		// Enter 未命中候选时的纯提交（OnSubmit / antd onPressEnter；与
		// Combobox 一致，choose 路径的 Submitted 已被原生清零）。
		cfg.onSub()
	}
	return frame
}
