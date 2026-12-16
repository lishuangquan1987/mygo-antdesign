package ant

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// Combobox 可输入下拉（antd Combobox）：点击触发器展开全部候选，候选按原顺序
// 列出、不过滤；键入的自由文本保留在 *selected，值不限于候选之一。与原生
// ui.Combobox 的差异：原生按输入前缀过滤候选并在失焦时回退到已选项，ant 不过滤、
// 不回退；需要按输入过滤候选请用 Autocomplete。三个可键入的下拉的分工：
// SelectSearch 值限于候选、按输入过滤；Combobox 值不限、不过滤；Autocomplete
// 值不限、按输入过滤。三者的 OnChange 都只在候选被选中（点选或回车）时触发，
// 键入自由文本不触发。
//
//	var q string
//	ant.Combobox(c, &q, []string{"重启服务", "重启网关"}, ant.OnChange(app.picked))
//
// 共享选项 Size / Disabled / OnChange / OnSubmit / Placeholder / AllowClear /
// AriaLabel / Invalid（含 Warning）可用；Loading / OnClick 不生效。
// OnSubmit 只在 Enter 未命中候选时触发（选中候选走 OnChange）。
func Combobox(selected *string, options []string, opts ...ControlOption) ui.Element {
	return comboboxCore(selected, options, opts)
}

// comboboxCore Combobox 的自绘实现：ui.ComboboxBase 触发器输入框 +
// 候选面板（Select 同款观感），键入文本保留在 *selected。
func comboboxCore(selected *string, options []string, opts []ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := c.Theme()

	before := *selected
	var cb ui.ComboboxParts
	// 触发器外框与 Select / TextInput 同款：内层输入在闭包内创建并去掉自带的
	// 边框 / 内边距 / 圆角，外框统一描边（与 SelectSearch 同一结构），
	// 右端可放 allowClear 的清除按钮。
	// TODO(mygo 1.0): .Height(internal.ControlHeight(t, cfg.controlSize())) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(internal.InputPaddingX(t, cfg.controlSize())) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	frame := ui.Row().Style(style.Width(style.Fill), style.Height(internal.ControlHeight(t, cfg.controlSize())), style.Padding(0, internal.InputPaddingX(t, cfg.controlSize())), style.Radius(t.Radius), style.Background(style.Palette.
		Surface), style.Align(style.Center), style.Gap(t.Space(1)))
	joinRadius(frame, t.Radius)
	frame.Children(func() {
		// 包一层 Box：避免与上一页同位置的 TextArea 节点复用编辑器状态（同 TextInput）。
		ui.Box().Style(style.Grow(1)).Children(func() {
			// ComboboxBase 必须在闭包内创建：构造时即把输入节点挂到当前父容器。
			cb = ui.ComboboxBase(selected)
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .FontSize is an attribute now: put s.FontSize(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .PlaceholderColor is an attribute now: put s.PlaceholderColor(…) in the element's Style, given a signal or a function of the state
			cb.Input.
				Placeholder(cfg.placeholder()).
				PlaceholderColor(internal.PlaceholderColor(t)).
				FontSize(internal.ControlFont(t, cfg.controlSize())).
				Border(0, style.Transparent).Padding(0).Radius(0).Grow(1).
				Background(style.Palette.Surface)
			if cfg.label != "" {
				cb.Input.Label(cfg.label)
			}
			if cfg.disabled {
				// 关闭 MyGo 的 50% 自动淡出：antd 禁用态靠 colorBgContainerDisabled /
				// colorTextDisabled / colorBorder 表达，不整体变淡（此前 #F5F5F5 /
				// #D9D9D9 被洗成 #FAFAFA / #EAEAEA，与并排的禁用 Select 不一致）。
				cb.Input.Disabled(true).DimDisabled(false)
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				cb.Input.Background(internal.FillDisabled(t)).TextColor(internal.TextDisabled(t))
			}
		})
		if cfg.disabled {
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			frame.Background(internal.FillDisabled(t))
		}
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
		}
		// 清除按钮（antd allowClear）：有内容且悬停 / 聚焦 / 触屏上出现（与 Select 一致），
		// 点击清空输入并触发 OnChange。
		if cfg.allowClear && *selected != "" && !cfg.disabled && selectClearVisible(frame) {
			clearControl(t, func() {
				*selected = ""
				if cfg.onChg != nil {
					cfg.onChg()
				}
			})
		}
	})

	// 候选面板与 Select 相同：8px 圆角、32px 选项、选中/悬停浅底。
	cb.Popup(func(panel ui.Element) {
		// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(s.BoxShadow{X, Y, Blur, Spread, Color}) in the element's Style, given a signal or a function of the state; an element's shadows, outer and inset, are one s.Shadow(first, more…), in their order
		// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		panel.Padding(t.Space(1)).
			Radius(t.Radius+t.Space(0.5)).
			Background(style.Palette.Surface).
			Border(1, style.Palette.Border).
			Shadow(0, 6, 16, 0, internal.PanelShadow(t))
		for _, opt := range options {
			item := cb.Item(opt).
				Height(internal.ControlHeight(t, cfg.controlSize())).
				Padding(0, t.Space(2)).
				Radius(t.Radius * 0.67).
				AlignItems(style.Center)
			if opt == *selected {
				item.Background(SelectionBg(t))
			} else if item.Highlighted() {
				item.Background(style.Palette.SurfaceHover)
			}
			item.Children(func() {
				// TODO(mygo 1.0): .FontSize(internal.ControlFont(t, cfg.controlSize())) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(opt).Style(style.TextColor(style.Palette.Text), style.FontSize(internal.ControlFont(t, cfg.controlSize())), style.SingleLine(true))
			})
		}
	})

	// ComboboxBase 只报告 Chosen，需由调用方写回输入文本。Enter 未命中任何
	// 候选时 Input 的 Submitted 仍为真（choose 路径会把它清零，二者互斥），
	// 这里接通 OnSubmit（antd onPressEnter）——此前传给三个可键入下拉会被
	// 静默忽略且无标注。
	// TODO(mygo 1.0): Submitted() is gone: run the code in .OnSubmit(func() { … })
	if chosen, ok := cb.Chosen(); ok {
		*selected = chosen
		if chosen != before && cfg.onChg != nil {
			cfg.onChg()
		}
	} else if cfg.onSub != nil && cb.Input.Submitted() {
		cfg.onSub()
	}
	return frame
}

// Autocomplete 自动补全（antd Autocomplete）：保留用户键入内容，同时给出
// 候选建议；与 ant.Combobox 的差别是候选按输入过滤（包含即命中，不区分大小写）：
//
//	ant.Autocomplete(c, &app.city, []string{"北京", "上海", "广州"})
//
// 基于自绘的 Combobox 触发器与候选面板（与 Select 同款观感）；键入的
// 自由文本保留在 *value，不限于候选之一。OnChange 只在候选被选中时触发，
// 键入自由文本不触发；需要按输入动态给建议，请在每帧按 *value 重新计算
// suggestions 切片。共享选项生效范围同 Combobox（含 Placeholder / AllowClear）。
func Autocomplete(value *string, suggestions []string, opts ...ControlOption) ui.Element {
	q := strings.ToLower(strings.TrimSpace(*value))
	filtered := suggestions
	if q != "" {
		filtered = make([]string, 0, len(suggestions))
		for _, s := range suggestions {
			if strings.Contains(strings.ToLower(s), q) {
				filtered = append(filtered, s)
			}
		}
	}
	return comboboxCore(value, filtered, opts)
}
