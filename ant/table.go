package ant

import (
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// TableColumn 表格列定义（antd Table 的 columns）。
type TableColumn struct {
	// Title 表头文字。
	// ID 标识列：排序回调 TableOnSort 的参数与排序指示的匹配键，
	// 留空时用 Title。
	Title string
	ID    string
	// Width 列宽（DIP），0 表示与其他列分摊剩余空间。
	Width float32
	// Sortable 允许点击表头排序（antd sorter）。
	Sortable bool
	// Comparator 自定义比较器（antd sorter 的 compare）：返回负数/零/正数
	// 表示 a 排在 b 前/相同/后；设置后优先于默认的「数字优先、其余字符串
	// 比较」规则。升序按返回值，降序自动取反。
	Comparator func(a, b string) int
	// Align 单元格内容对齐。
	Align style.Alignment
}

// TableOption 定制 Table。
type TableOption func(*tableConfig)

// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
type tableConfig struct {
	selection *ui.Selection[int]
	// keySel 与 keys 搭配：选中集以行 Key（antd rowKey）标识，数据行数
	// 变化时不会错位（TableOf 注入 keys）。
	keySel       *ui.Selection[string]
	keys         []string
	onSort       func(col string, descending bool)
	render       func(row, col int) ui.Element
	pageSize     int
	current      *int
	onPageChange func(page int)
	virtualH     float32
	size         internal.SizeKind
	bordered     bool
	emptyText    string
	summary      func()
}

// TableSummary 汇总行（antd Table.Summary）：在数据行之后渲染一条加粗
// 顶边的行，内容由回调自绘，常用于合计/平均值。
func TableSummary(fn func()) TableOption {
	return func(c *tableConfig) { c.summary = fn }
}

// TableEmpty 无数据时的占位文案（antd locale.emptyText / custom-empty）；
// 传空串表示用默认「暂无数据」。
func TableEmpty(text string) TableOption {
	return func(c *tableConfig) { c.emptyText = text }
}

// TableSize 表格尺寸档（antd size）：小档收紧单元格内边距，大档放宽。
func TableSize(s SizeKind) TableOption { return func(c *tableConfig) { c.size = s } }

// TableBordered 带边框表格（antd bordered）：外框 + 单元格间竖线。
func TableBordered() TableOption { return func(c *tableConfig) { c.bordered = true } }

// cellPad 按尺寸档返回单元格纵向/横向内边距（antd：无 size 默认 16/16、
// small 8/8、large 16/24）。SizeKind 零值即 Middle（默认档），显式
// TableSize(Small) 走 small 分支。
func cellPad(t *ui.Theme, s internal.SizeKind) (float32, float32) {
	switch s {
	case internal.SizeLarge:
		return t.Space(4), t.Space(6)
	case internal.SizeSmall:
		return t.Space(2), t.Space(2)
	default: // 默认档与 antd 无 size 时一致：16px 内边距
		return t.Space(4), t.Space(4)
	}
}

// TableRender 自定义单元格内容（antd column.render）：传入原始行下标与
// 列下标，调用方在 cell 内构建任意元素（图标、标签、按钮等）：
//
//	ant.Table(c, cols, rows, ant.TableRender(func(c *ui.Context, row, col int) ui.Element {
//	    if col == 1 {
//	        return ant.Tag(c, rows[row][col], ant.TagSuccess())
//	    }
//	    return ui.Text(c, rows[row][col])
//	}))
func TableRender(fn func(row, col int) ui.Element) TableOption {
	return func(c *tableConfig) { c.render = fn }
}

// TablePageSize 每页行数（antd pagination.pageSize）。传入即分页：不传
// TableCurrent 时当前页由控件自己保存（初始第 1 页）；需要程序控制或记住
// 页码时再用 TableCurrent 绑定。
func TablePageSize(pageSize int) TableOption {
	return func(c *tableConfig) { c.pageSize = pageSize }
}

// TableCurrent 当前页（1 起，由调用方持有）。需同时传 TablePageSize 指定每页
// 行数；不传时页码为库内状态。
func TableCurrent(current *int) TableOption {
	return func(c *tableConfig) { c.current = current }
}

// TableOnPageChange 页码变化回调。
func TableOnPageChange(fn func(page int)) TableOption {
	return func(c *tableConfig) { c.onPageChange = fn }
}

// TableVirtualHeightDIP 虚拟滚动（行数多时只构建可见行）：dip 为表格主体
// 最大高度（裸 DIP，常用 `c.Theme().Space(n)` 换算），超出后滚动。启用行多选
// 时自动退回全量渲染（多选需要全部行的命中区）。
func TableVirtualHeightDIP(dip float32) TableOption {
	return func(c *tableConfig) { c.virtualH = dip }
}

// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
// TableSelection 启用行多选（antd rowSelection），选中集由调用方持有，
// 用 ui.Selection[int].Has(row) 查询：普通单击替换选择（只选中该行），
// Cmd / Shift + 单击切换该行。与 TableSelectionOf 同传时以后者为准：
//
//	var chosen ui.Selection[int]
//	ant.Table(c, cols, rows, ant.TableSelection(&chosen))
func TableSelection(sel *ui.Selection[int]) TableOption {
	return func(c *tableConfig) { c.selection = sel }
}

// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
// TableSelectionOf 启用行多选，选中集以行 Key 标识（antd rowSelection +
// rowKey 语义）：数据行数变化时选中集不会错位。**仅限 TableOf**（由它注入
// 每行的 Key）；误配到 Table 时构建期 panic。与 TableSelection 同传时以
// 本选项为准（TableSelection 被忽略）。
func TableSelectionOf(sel *ui.Selection[string]) TableOption {
	return func(c *tableConfig) { c.keySel = sel }
}

// TableOnSort 排序变化回调（点击表头切换升 / 降序时触发；首帧与行数变化
// 不触发）：col 为列标识（TableColumn.ID，留空时为 Title），descending 为
// 是否降序。排序状态由库内持久化，调用方无需回写。
func TableOnSort(fn func(col string, descending bool)) TableOption {
	return func(c *tableConfig) { c.onSort = fn }
}

// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
// tableSel 行多选的统一谓词与操作：TableSelection（按下标）与
// TableSelectionOf（按行 Key）双轨在此收拢，表头全选与行点击共用同一套，
// 避免同一语义散落成多个闭包。
type tableSel struct {
	selection *ui.Selection[int]
	keySel    *ui.Selection[string]
	keys      []string
}

func (s tableSel) has(idx int) bool {
	if s.keySel != nil {
		return idx < len(s.keys) && s.keySel.Has(s.keys[idx])
	}
	return s.selection.Has(idx)
}

func (s tableSel) clear() {
	if s.keySel != nil {
		s.keySel.Clear()
		return
	}
	s.selection.Clear()
}

func (s tableSel) add(idx int) {
	if s.keySel != nil {
		s.keySel.Add(s.keys[idx])
		return
	}
	s.selection.Add(idx)
}

func (s tableSel) remove(idx int) {
	if s.keySel != nil {
		s.keySel.Remove(s.keys[idx])
		return
	}
	s.selection.Remove(idx)
}

func (s tableSel) toggle(idx int) {
	if s.keySel != nil {
		if s.keySel.Has(s.keys[idx]) {
			s.keySel.Remove(s.keys[idx])
		} else {
			s.keySel.Add(s.keys[idx])
		}
		return
	}
	if s.selection.Has(idx) {
		s.selection.Remove(idx)
	} else {
		s.selection.Add(idx)
	}
}

func (s tableSel) replace(idx int) {
	s.clear()
	s.add(idx)
}

// Table 数据表格（antd Table）。rows 为字符串单元格（行为主序）。
// 与原生 ui.Table 的差异：原生是 List 虚拟化 + cell 回调构建（ui.Table(c, state,
// columns, n, cell)），ant.Table 直接接收字符串二维切片并自绘 antd 样式；列定义
// TableColumn 比 ui.TableColumn 多 Comparator（排序），暂无 MinWidth / MaxWidth /
// Fixed；需要数十万行虚拟化时用 TableVirtualHeightDIP 或原生 ui.Table。
// 分页：传入 TablePageSize(n) 即分页，页码默认由控件自己保存（初始第 1 页），
// 需要程序控制时再用 TableCurrent 绑定；翻页回调用 TableOnPageChange。
// 排序默认「数字列按数值比较（「9」排在「10」前），其余按字符串比较」；
// 需要自定义顺序时给 TableColumn.Comparator 传比较器（antd sorter 的
// compare）。排序状态由库内持久化，点击 Sortable 列表头升序/降序切换，
// 数据顺序自动重排。重排在「排序态变化」或「行数变化」时发生：行数不变
// 而内容更新的数据不会自动重排（需再点一次表头触发）。
//
// 样式对齐 antd 6.7.2 的默认表格：8px 圆角外框、#fafafa 表头（深色
// 主题自动派生）、16px 单元格内边距、1px 行分隔线；启用 TableSelection
// 时行可点击并显示选中/悬停底色。
func Table(columns []TableColumn, rows [][]string, opts ...TableOption) ui.Element {
	c := ui.Current()
	cfg := &tableConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	if cfg.keySel != nil && cfg.keys == nil {
		// TableOf 即使 0 行也注入非 nil 的 keys（make([]string, 0)），Table 永远
		// 不注入——用 keys 本身作判据，空表也能当场报错（此前 len 比较在空表
		// 时漏网，数据变为非空后才 panic，或静默失效）。
		panic("ant.Table: TableSelectionOf requires TableOf (which injects row keys); use TableSelection with ant.Table")
	}
	t := c.Theme()
	// 行多选（TableSelection / TableSelectionOf）：选择列 + 行点击共用的谓词与操作。
	multi := cfg.selection != nil || cfg.keySel != nil
	sel := tableSel{selection: cfg.selection, keySel: cfg.keySel, keys: cfg.keys}

	// 跨帧状态：排序方向与排序后的行下标，绑定在宿主元素上持久化。
	host := ui.Column().Style(style.Width(style.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	sortOrder := ui.Local(host, "ant.table.sort", func() ui.SortOrder { return ui.SortOrder{} })
	sortedFor := ui.Local(host, "ant.table.sortedFor", func() ui.SortOrder {
		return ui.SortOrder{Column: "\x00initial\x00"}
	})
	order := ui.Local(host, "ant.table.order", func() []int { return nil })
	// 分页页码：TableCurrent 绑定时用调用方的，否则由控件自己保存
	// （TablePageSize 单独传入即分页，不再要求成对传 TableCurrent）。
	page := cfg.current
	if page == nil {
		page = ui.Local(host, "ant.table.page", func() int { return 1 })
	}

	// 排序变化（点击表头）或行数变化时重排；onSort 只在排序态真正变化时
	// 触发，首帧（sortedFor 仍为初始哨兵）与行数变化不触发。
	sortChanged := *sortOrder != *sortedFor
	if sortChanged || len(*order) != len(rows) {
		*order = sortIndexes(columns, rows, sortOrder)
	}
	if sortChanged {
		if cfg.onSort != nil && sortedFor.Column != "\x00initial\x00" {
			cfg.onSort(sortOrder.Column, sortOrder.Descending)
		}
		*sortedFor = *sortOrder
	}

	host.Children(func() {
		// 外框：antd 表格默认圆角 8（主题 Radius 6 + 2）。带边框模式的外框与
		// 单元格线用 colorBorderSecondary（antd tableBorderColor）；默认模式
		// 的 1px colorBorder 外框是本库的有意外框（docs/design/09）。
		frame := style.Palette.Border
		if cfg.bordered {
			frame = internal.BorderSecondary(t)
		}
		// TODO(mygo 1.0): .Radius(t.Radius + t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		table := ui.Column().Style(style.Width(style.Fill), style.Background(style.Palette.
			Surface), style.Radius(t.Radius+t.Space(0.5)), style.BorderWidth(1), style.BorderColor(frame))
		table.Children(func() {
			// 表头：浅灰底 + 底部分隔线 + 600 字重。
			header := ui.Row().Style(style.Width(style.Fill), style.Background(internal.FillAlter(t)), style.BorderWidth(1), style.BorderWidth(0, 0, 1, 0), style.BorderColor(frame))
			if cfg.bordered {
				// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
				header.Radius(t.Radius, t.Radius, 0, 0).BorderWidth(1, 1, 1, 1)
			}
			header.Children(func() {
				if multi {
					// 选择列（antd rowSelection 表头全选框）：全选 / 半选 / 未选。
					all, some := len(rows) > 0, false
					for i := range rows {
						if sel.has(i) {
							some = true
						} else {
							all = false
						}
					}
					// TODO(mygo 1.0): .Width(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					hc := ui.ButtonBase().Style(style.Width(t.Space(8)), style.Align(style.Center), style.Justify(style.Center)).Label(loc().SelectAll)
					hc.Children(func() {
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						checkboxFace(t, &controlConfig{}, all, !all && some, hc.Hovered())
					})
					hc.OnClick(func() {
						if all {
							sel.clear()
						} else {
							sel.clear()
							for i := range rows {
								sel.add(i)
							}
						}
					})
				}
				for ci, col := range columns {
					id := col.ID
					if id == "" {
						id = col.Title
					}
					// TODO(mygo 1.0): .Padding(cellPad(t, cfg.size)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					cell := ui.ButtonBase().
						Style(style.Padding(cellPad(t, cfg.size)), style.Align(style.Center), style.Gap(t.Space(1)))
					if cfg.bordered && ci > 0 {
						// 表头单元格间的竖线与表体一致（antd bordered 表头格有
						// border-inline-end；此前仅表体画、表头与表体的列分隔断裂）。
						// 首列的左侧竖线由 header 外框提供。
						// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
						cell.Border(1, frame).BorderWidth(0, 0, 0, 1)
					}
					if col.Width > 0 {
						// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
						cell.Width(col.Width)
					} else {
						// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
						cell.Grow(1)
					}
					applyCellAlign(cell, col.Align)
					if !cfg.bordered && ci < len(columns)-1 {
						// antd 表头单元格分隔线（th::before）：1px × 1.6em 的短竖线、
						// 垂直居中、colorBorderSecondary；末列不画（此前表头连成一片）。
						cell.DrawOver(func(p *ui.Painter, r ui.Rect) {
							h := internal.Rem(t, 1.6)
							p.Fill(ui.Rect{X: r.X + r.W - 1, Y: r.Y + (r.H-h)/2, W: 1, H: h}, internal.BorderSecondary(t), 0)
						})
					}
					cell.Children(func() {
						ui.Text(col.Title).
							Style(style.TextColor(style.Palette.Text), style.FontWeight(600), style.FontSize(t.FontSize))
						if col.Sortable {
							// antd 排序指示：上下双箭头叠放，激活方向高亮（useSorter）。
							up, down := style.Palette.TextMuted, style.Palette.TextMuted
							if sortOrder.Column == id {
								if sortOrder.Descending {
									down = style.Palette.Accent
								} else {
									up = style.Palette.Accent
								}
							}
							col2 := ui.Column().Style(style.Align(style.Center), style.NoShrink(true))
							col2.Children(func() {
								Icon(Up, IconSizeDIP(internal.Rem(t, 0.79)), IconColor(up))
								Icon(Down, IconSizeDIP(internal.Rem(t, 0.79)), IconColor(down))
							})
						}
					})
					// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
					if col.Sortable && cell.Clicked() {
						if sortOrder.Column == id {
							sortOrder.Descending = !sortOrder.Descending
						} else {
							*sortOrder = ui.SortOrder{Column: id, Descending: false}
						}
					}
				}
			})

			// 可见行：排序后的原始行下标，按分页切片。
			view := make([]int, 0, len(rows))
			for r := range rows {
				idx := r
				if r < len(*order) {
					idx = (*order)[r]
				}
				view = append(view, idx)
			}
			if cfg.pageSize > 0 {
				pages := (len(rows) + cfg.pageSize - 1) / cfg.pageSize
				if pages < 1 {
					pages = 1
				}
				if *page < 1 {
					*page = 1
				}
				if *page > pages {
					*page = pages
				}
				start := (*page - 1) * cfg.pageSize
				end := start + cfg.pageSize
				if start > len(view) {
					start = len(view)
				}
				if end > len(view) {
					end = len(view)
				}
				view = view[start:end]
			}

			// 行内容：普通行与虚拟滚动行共用。
			buildCells := func(idx int, rowEl ui.Element) {
				rowEl.Children(func() {
					for col := range columns {
						if cfg.render != nil {
							// TODO(mygo 1.0): .Padding(cellPad(t, cfg.size)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							cell := ui.Row().
								Style(style.Padding(cellPad(t, cfg.size)), style.Align(style.Center))
							if columns[col].Width > 0 {
								// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
								cell.Width(columns[col].Width)
							} else {
								// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
								cell.Grow(1)
							}
							applyCellAlign(cell, columns[col].Align)
							// 单元格间竖线对自定义渲染同样生效（TableBordered 的承诺）。
							if cfg.bordered && col > 0 {
								// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
								// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
								cell.Border(1, frame).BorderWidth(0, 0, 0, 1)
							}
							cell.Children(func() { cfg.render(idx, col) })
							continue
						}
						value := ""
						if col < len(rows[idx]) {
							value = rows[idx][col]
						}
						// TODO(mygo 1.0): .Padding(cellPad(t, cfg.size)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						cell := ui.Row().
							Style(style.Padding(cellPad(t, cfg.size)), style.Align(style.Center))
						if cfg.bordered && col > 0 {
							// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
							// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
							cell.Border(1, frame).BorderWidth(0, 0, 0, 1)
						}
						if columns[col].Width > 0 {
							// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
							cell.Width(columns[col].Width)
						} else {
							// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
							cell.Grow(1)
						}
						applyCellAlign(cell, columns[col].Align)
						cell.Children(func() {
							ui.Text(value).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize))
						})
					}
				})
			}

			// 选中集谓词：TableSelection 按原始行下标，TableSelectionOf 按
			// 行 Key（数据行数变化时选中集不错位）——统一走 sel（tableSel）。

			// 限高滚动：设置了 TableVirtualHeightDIP 且未启用多选时只构建可见行
			// （antd scroll.y）。行数很少时同样走这条路——此时等价于给
			// 表格加一个固定高度的滚动区，不会带来额外开销。
			if cfg.virtualH > 0 && cfg.selection == nil && cfg.keySel == nil {
				// TODO(mygo 1.0): .Height(cfg.virtualH) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				lst := ui.List(nil, len(view), func(i int) {
					idx := view[i]
					rowEl := ui.Row().Style(style.Width(style.Fill), style.BorderWidth(1), style.BorderWidth(0, 0, 1, 0), style.BorderColor(internal.SplitColor(t))) // 行分隔线 colorSplit（与全量路径一致）
					if i == len(view)-1 {
						// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
						rowEl.BorderWidth(0, 0, 0, 0)
					}
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					if rowEl.Hovered() {
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						rowEl.Background(internal.FillSecondary(t))
					}
					buildCells(idx, rowEl)
				}).Style(style.Height(cfg.virtualH))
				// TODO(mygo 1.0): .FillWidth is an attribute now: put s.Width(s.Fill) in the element's Style, given a signal or a function of the state
				lst.FillWidth()
			} else {
				// 数据行：1px 底部分隔线（最后一行不画），可选选中/悬停底色。
				// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				for r, idx := range view {
					last := r == len(view)-1
					var rowEl ui.Element
					if cfg.selection != nil || cfg.keySel != nil {
						rowEl = ui.ButtonBase().Style(style.Width(style.Fill))
					} else {
						rowEl = ui.Row().Style(style.Width(style.Fill))
					}
					// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
					rowEl.Border(1, internal.SplitColor(t)).BorderWidth(0, 0, 1, 0) // 行分隔线 colorSplit
					multi := cfg.selection != nil || cfg.keySel != nil
					selected := multi && sel.has(idx)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					switch {
					case selected:
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						rowEl.Background(SelectionBg(t))
					case rowEl.Hovered():
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						rowEl.Background(internal.FillSecondary(t))
					}
					var cb ui.Element
					hasCB := false
					if multi {
						// 行首复选框（antd rowSelection 列）：在行内构建，点击只切换本行，
						// 不触发行点击。朗读名用行首单元格内容（此前与表头全选框共用
						// 「全选」，读屏无法区分行与表头，也无法区分不同的行）。
						rowEl.Children(func() {
							// TODO(mygo 1.0): .Width(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .Height(internal.ControlHeight(t, cfg.size)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							cb = ui.ButtonBase().Style(style.Width(t.Space(8)), style.Height(internal.ControlHeight(t, cfg.size)), style.Align(style.Center), style.Justify(style.Center)).Label(loc().SelectAll)
							cb.Children(func() {
								// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
								checkboxFace(t, &controlConfig{}, selected, false, cb.Hovered())
							})
						})
						// TODO(mygo 1.0): this handler changes hasCB, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
						cb.OnClick(func() {
							hasCB = true
							if selected {
								sel.remove(idx)
							} else {
								sel.add(idx)
							}
						})
					}
					buildCells(idx, rowEl)
					// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
					if multi && rowEl.Clicked() && !hasCB {
						// antd rowSelection：普通单击替换选择；Cmd/Shift 单击切换
						// 该行（web 网格习惯用 Shift，macOS 用 Cmd）。
						// TODO(mygo 1.0): ClickModifiers is gone: in the element's .OnClick, ui.Current().Modifiers() returns the keys its click was made with
						if rowEl.ClickModifiers()&(ui.Cmd|ui.Shift) != 0 {
							sel.toggle(idx)
						} else {
							sel.replace(idx)
						}
					}
					if last {
						// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
						rowEl.BorderWidth(0, 0, 0, 0)
					}
				}
			}
			if cfg.summary != nil {
				// TODO(mygo 1.0): .Padding(cellPad(t, cfg.size)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(style.Width(style.Fill), style.Padding(cellPad(t, cfg.size)), style.Align(style.Center), style.BorderWidth(1), style.BorderWidth(1, 0, 0, 0), style.BorderColor(frame), style.Background(internal.FillAlter(t)))
				row.Children(cfg.summary)
			}
			if len(rows) == 0 {
				empty := cfg.emptyText
				if empty == "" {
					empty = loc().Empty
				}
				// antd 占位行：文案居中、颜色 colorTextDisabled（此前靠左且为
				// 正文次要色，看起来像一行普通数据）。
				// TODO(mygo 1.0): .Padding(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center), style.Padding(t.Space(6), 0)).Children(func() {
					ui.Text(empty).Style(style.TextColor(internal.TextDisabled(t)), style.FontSize(t.FontSize))
				})
			}
		})

		// 分页器：表格外框下方（antd Table pagination 位置）。
		if cfg.pageSize > 0 && len(rows) > cfg.pageSize {
			pages := (len(rows) + cfg.pageSize - 1) / cfg.pageSize
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(style.Width(style.Fill), style.Justify(style.End), style.Padding(t.Space(3), 0, 0, 0)).
				Children(func() {
					Pagination(page, pages, PaginationOnChange(func(page int) {
						if cfg.onPageChange != nil {
							cfg.onPageChange(page)
						}
					}))
				})
		}
	})
	return host
}

// applyCellAlign 设置单元格内容对齐（antd column.align）。
func applyCellAlign(el ui.Element, align style.Alignment) {
	switch align {
	case style.Center:
		// TODO(mygo 1.0): .Justify is an attribute now: put s.Justify(…) in the element's Style, given a signal or a function of the state
		el.Justify(style.Center)
	case style.End:
		// TODO(mygo 1.0): .Justify is an attribute now: put s.Justify(…) in the element's Style, given a signal or a function of the state
		el.Justify(style.End)
	default:
		// TODO(mygo 1.0): .Justify is an attribute now: put s.Justify(…) in the element's Style, given a signal or a function of the state
		el.Justify(style.Start)
	}
}

// sortIndexes 返回按 sortOrder 排好的行下标；无有效排序列时保持原序。
func sortIndexes(columns []TableColumn, rows [][]string, sortOrder *ui.SortOrder) []int {
	order := make([]int, len(rows))
	for i := range order {
		order[i] = i
	}
	if sortOrder == nil || sortOrder.Column == "" || len(rows) == 0 {
		return order
	}
	col := slices.IndexFunc(columns, func(col TableColumn) bool {
		id := col.ID
		if id == "" {
			id = col.Title
		}
		return id == sortOrder.Column
	})
	if col < 0 {
		return order
	}
	cmp := columns[col].Comparator
	sort.SliceStable(order, func(a, b int) bool {
		ra, rb := order[a], order[b]
		cellA := cellAt(rows, ra, col)
		cellB := cellAt(rows, rb, col)
		if cmp != nil {
			r := cmp(cellA, cellB)
			if sortOrder.Descending {
				return r > 0
			}
			return r < 0
		}
		// 数字列按数值比较（「9」排在「10」前），其余按字符串比较。
		if na, okA := parseSortNumber(cellA); okA {
			if nb, okB := parseSortNumber(cellB); okB {
				if sortOrder.Descending {
					return nb < na
				}
				return na < nb
			}
		}
		if sortOrder.Descending {
			return cellB < cellA
		}
		return cellA < cellB
	})
	return order
}

// parseSortNumber 解析去掉千分位逗号与 % 后缀的数值；非数字返回 false。
func parseSortNumber(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	s = strings.TrimSuffix(s, "%")
	s = strings.ReplaceAll(s, ",", "")
	if s == "" {
		return 0, false
	}
	n, err := strconv.ParseFloat(s, 64)
	return n, err == nil
}

func cellAt(rows [][]string, row, col int) string {
	if row < len(rows) && col < len(rows[row]) {
		return rows[row][col]
	}
	return ""
}

// TableRow 泛型表格的一行数据。
type TableRow[T any] struct {
	// Key 稳定的行标识（antd rowKey）：TableSelectionOf 的选中集以它为准。
	Key string
	// Cells 字符串单元格（行为主序，与 Table 的 rows 同形）。
	Cells []string
	// Value 原始行数据：在 TableRender 的闭包里按行下标取回。
	Value T
}

// TableOf 泛型表格：Cells 是字符串单元格（供显示与排序，行为主序），
// Key 是稳定的行标识（antd rowKey，供 TableSelectionOf 使用），Value 保留
// 原始行数据——TableRender 的回调闭包可直接按下标取回整行：
//
//	type user struct{ name, city string }
//	rows := []ant.TableRow[user]{
//	    {Key: "u1", Cells: []string{"张三", "北京"}, Value: user{"张三", "北京"}},
//	}
//	ant.TableOf(c, cols, rows, ant.TableRender(func(c *ui.Context, row, col int) ui.Element {
//	    return ui.Text(c, rows[row].Value.city)
//	}), ant.TableSelectionOf(&chosen))
func TableOf[T any](columns []TableColumn, rows []TableRow[T], opts ...TableOption) ui.Element {
	strs := make([][]string, len(rows))
	keys := make([]string, len(rows))
	for i, r := range rows {
		strs[i], keys[i] = r.Cells, r.Key
	}
	return Table(columns, strs, append(opts, func(cfg *tableConfig) { cfg.keys = keys })...)
}
