package ant

import (
	"strings"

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
// 共享选项 Size / Disabled / OnChange / OnSubmit / Placeholder / AriaLabel /
// Invalid（含 Warning）可用；Loading / AllowClear / OnClick 不生效。
// OnSubmit 只在 Enter 未命中候选时触发（选中候选走 OnChange）。
func Combobox(c *ui.Context, selected *string, options []string, opts ...ControlOption) ui.Element {
	return comboboxCore(c, selected, options, opts)
}

// comboboxCore Combobox 的自绘实现：ui.ComboboxBase 触发器输入框 +
// 候选面板（Select 同款观感），键入文本保留在 *selected。
func comboboxCore(c *ui.Context, selected *string, options []string, opts []ControlOption) ui.Element {
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := c.Theme()

	before := *selected
	cb := ui.ComboboxBase(c, selected)
	// 输入框对齐 antd：32px 高、11px 水平内边距、6px 圆角、1px 描边。
	cb.Input.
		Height(internal.ControlHeight(t, cfg.controlSize())).
		Padding(0, internal.InputPaddingX(t, cfg.controlSize())).
		Radius(t.Radius).
		Border(1, controlBorder(t, cfg)).
		Background(t.Surface).
		Placeholder(cfg.placeholder()).
		PlaceholderColor(internal.PlaceholderColor(t)).
		FontSize(internal.ControlFont(t, cfg.controlSize()))
	if cfg.label != "" {
		cb.Input.Label(cfg.label)
	}
	if cfg.disabled {
		// 关闭 MyGo 的 50% 自动淡出：antd 禁用态靠 colorBgContainerDisabled / colorTextDisabled /
		// colorBorder 表达，不整体变淡（此前 #F5F5F5 / #D9D9D9 被洗成 #FAFAFA / #EAEAEA，
		// 与并排的禁用 Select 不一致）。
		cb.Input.Disabled(true).DimDisabled(false)
		cb.Input.Background(internal.FillDisabled(t)).TextColor(internal.TextDisabled(t))
	}

	// 候选面板与 Select 相同：8px 圆角、32px 选项、选中/悬停浅底。
	cb.Popup(func(panel ui.Element) {
		panel.Padding(t.Space(1)).
			Radius(t.Radius+t.Space(0.5)).
			Background(t.Surface).
			Border(1, t.Border).
			Shadow(0, 6, 16, 0, internal.PanelShadow(t))
		for _, opt := range options {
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
	})

	// ComboboxBase 只报告 Chosen，需由调用方写回输入文本。Enter 未命中任何
	// 候选时 Input 的 Submitted 仍为真（choose 路径会把它清零，二者互斥），
	// 这里接通 OnSubmit（antd onPressEnter）——此前传给三个可键入下拉会被
	// 静默忽略且无标注。
	if chosen, ok := cb.Chosen(); ok {
		*selected = chosen
		if chosen != before && cfg.onChg != nil {
			cfg.onChg()
		}
	} else if cfg.onSub != nil && cb.Input.Submitted() {
		cfg.onSub()
	}
	return cb.Input
}

// Autocomplete 自动补全（antd Autocomplete）：保留用户键入内容，同时给出
// 候选建议；与 ant.Combobox 的差别是候选按输入过滤（包含即命中，不区分大小写）：
//
//	ant.Autocomplete(c, &app.city, []string{"北京", "上海", "广州"})
//
// 基于自绘的 Combobox 触发器与候选面板（与 Select 同款观感）；键入的
// 自由文本保留在 *value，不限于候选之一。OnChange 只在候选被选中时触发，
// 键入自由文本不触发；需要按输入动态给建议，请在每帧按 *value 重新计算
// suggestions 切片。共享选项生效范围同 Combobox。
func Autocomplete(c *ui.Context, value *string, suggestions []string, opts ...ControlOption) ui.Element {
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
	return comboboxCore(c, value, filtered, opts)
}
