package ant

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// ListOption 定制 List。
type ListOption func(*listConfig)

// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
type listConfig struct {
	selected  *int
	selection *ui.Selection[int]
}

// ListSelected 绑定选中行（antd List 的选中态；-1 表示未选）。等价于直接设置
// 位置参数 state.Selected——选项只是便捷入口。
func ListSelected(p *int) ListOption { return func(c *listConfig) { c.selected = p } }

// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
// ListSelection 启用多选（按行下标记录；Ctrl/Cmd-click 加选，Shift-click 连选）。
// 等价于直接设置 state.Selection；不要与 state.Key 同用（原生要求 Selection
// 的元素类型与行 Key 一致）。
func ListSelection(sel *ui.Selection[int]) ListOption {
	return func(c *listConfig) { c.selection = sel }
}

// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
// List 列表（antd List）：虚拟滚动由 MyGo 的 ui.List 提供，行内容由
// row 构建，统一加 antd 风格的行内边距（垂直 12px、水平 0，行分隔线与
// 文字同缘——antd List.Item 同为 padding: 12px 0）。与原生 ui.List 的映射：
// row 变参收敛为单个 func(int)：
//
//	ant.List(c, &app.list, len(rows), func(i int) {
//	    ant.Paragraph(c, rows[i])
//	}, ant.ListSelected(&app.chosen))
func List(state *ui.ListState, n int, row func(int), opts ...ListOption) ui.Element {
	c := ui.Current()
	cfg := &listConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	if cfg.selected != nil {
		state.Selected = cfg.selected
	}
	if cfg.selection != nil {
		state.Selection = cfg.selection
	}
	t := c.Theme()

	return ui.List(state, n, func(i int) {
		// 只有垂直内边距：行分隔线画在 padding 之外，加水平内边距会让分隔线/
		// 摘要行比条目文字向左悬出 16px（antd List.Item 也是 padding: 12px 0）。
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		el := ui.Row().Style(s.Width(s.Fill), s.Padding(t.Space(3), 0), s.Align(s.Center), s.BorderWidth(1), s.BorderColor(internal.SplitColor(t))) // antd List 分隔线 = colorSplit
		// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
		el.BorderWidth(0, 0, 1, 0) // 行分隔线
		// antd List.Item：选中/悬停时给整行浅底。
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if cfg.selected != nil && *cfg.selected == i {
			// MyGo 的 ListState.Selected 会用主色实底画整行（文字仍是正文色，
			// 黑字压主色蓝不可读）；这里用 antd 的浅主色底覆盖，正文色保持可读。
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			el.Background(SelectionBg(t))
		} else if cfg.selection != nil && cfg.selection.Has(i) {
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			el.Background(SelectionBg(t))
		} else if el.Hovered() {
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			el.Background(internal.FillAlter(t))
		}
		el.Children(func() { row(i) })
	}).Style(s.Width(s.Fill))
}
