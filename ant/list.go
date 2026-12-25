package ant

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// ListOption 定制 List。
type ListOption func(*listConfig)

type listConfig struct {
	// selected / selection 以 any 保存调用方的泛型绑定，构建 List 时按 K 断言。
	selected  any // *ui.Signal[K]
	selection any // *ui.Set[K]
}

// ListSelected 绑定选中行（antd List 的选中态）。K 为 key 函数的返回值类型，
// 信号值为选中行的键（设为列表中不存在的键表示未选）。等价于对返回的列表调用
// .Select(sig)。
func ListSelected[K comparable](p *ui.Signal[K]) ListOption {
	return func(c *listConfig) { c.selected = p }
}

// ListSelection 启用多选（按 key 函数的返回值记录；Ctrl/Cmd-click 加选，
// Shift-click 连选）。等价于对返回的列表调用 .SelectMany(set)。
func ListSelection[K comparable](sel *ui.Set[K]) ListOption {
	return func(c *listConfig) { c.selection = sel }
}

// List 列表（antd List）。与原生 ui.List 相同的数据驱动签名：items 是切片，
// 或返回切片的函数 / 信号 / 记忆值；key 为条目返回唯一可比较键；row 为每个
// 条目构建内容（拿到条目与 ui.ListRow）。返回原生 *ui.ListElement[T, K]，
// 可继续调用 .Select / .SelectMany / .RowLabel / .OnActivate 等方法。
//
// 外观沿用 antd List：每行垂直内边距 12px（t.Space(3)）、行底 1px 分隔线
// （colorSplit）、悬停浅灰底；选中行用浅主色底 + 正文色（SelectionBg）。
// 行内内容包在居中的横向 Row 里，再多子项也不会竖排。
//
//	chosen := ui.NewSignal(0)
//	ant.List(files, func(f File) int { return f.ID }, func(f File, r ui.ListRow) {
//	    ant.Paragraph(f.Name)
//	}, ant.ListSelected(chosen))
//
// 与 v1 的差异：原 `List(state *ui.ListState, n int, row func(int))` 由
// ui.Selection / ListState 驱动的签名已移除，改用 MyGo 1.0 的 items + key + row；
// ListSelected / ListSelection 改为泛型选项，绑定分别为 *ui.Signal[K] 与
// *ui.Set[K]（不再支持按行下标选择）。
func List[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, row func(T, ui.ListRow), opts ...ListOption) *ui.ListElement[T, K] {
	c := ui.Current()
	cfg := &listConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	// 行样式合并到原生 List 的默认行样式之上：去掉原生圆角、加 antd 的行内边距
	// 与悬停浅灰底。分隔线不放在这里：最后一行不该有底线（antd `.ant-list-item`
	// 末行 `border-block-end: none`），改为在行回调里给非首行画 1px 顶线。
	rowStyle := s.Of(
		s.Radius(0),
		s.Padding(t.Space(3), 0),
		s.Hover(s.Background(internal.FillAlter(t))),
	)
	lst := ui.List(items, key, func(it T, r ui.ListRow) {
		// 行内容横向居中排列（antd List.Item 的默认 flex 行）；v1 同样用 Row 包裹。
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			row(it, r)
		})
		if r.Index() > 0 {
			// 每行顶部 1px 分隔线（colorSplit）；最后一行保持干净，无多余底线。
			r.Element().Style(s.BorderWidth(1, 0, 0, 0), s.BorderColor(internal.SplitColor(t)))
		}
	}).SelectionColor(SelectionBg(t)).
		SelectionTextColor(t.Text).
		// 选中态：浅主色底 + 正文色（antd 的浅底，而不是原生强调色实底）。
		// 注意顺序：MyGo 1.0 的 SelectionColor/SelectionTextColor 会以基础行样式重置
		// 行样式（不会保留先前的 RowStyle），所以自定义 RowStyle 必须放在最后。
		RowStyle(rowStyle)
	if sig, ok := cfg.selected.(*ui.Signal[K]); ok {
		lst.Select(sig)
	}
	if set, ok := cfg.selection.(*ui.Set[K]); ok {
		lst.SelectMany(set)
	}
	return lst
}
