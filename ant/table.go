package ant

import (
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// tableColorMotion 对齐 antd table/style/index.js:116 对 tbody td/th 声明的
// background-color/border-color 200ms（默认 CSS ease）；行 hover、选中底色随
// 状态变化时平滑过渡，而不是硬切。普通 thead th 的 index.js:91 与此一致；
// 可排序 th 另有更具体的 300ms all 覆盖，见 tableSorterColorMotion。
var tableColorMotion = ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}

// tableSorterColorMotion 对齐 antd 6.7.2 table/style/sorter.js:16 与 :67-88：
// `.ant-table-wrapper .ant-table-thead th.ant-table-column-has-sorters` 的
// transition: all motionDurationSlow（300ms，未写 timing-function → CSS 默认
// ease）比通用 thead th 的 200ms 更具体：可排序表头 hover/已排序底色也须
// 300ms（两枚排序 caret 的 idle→hover 灰与激活 colorPrimary 同用本时机）。
var tableSorterColorMotion = ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}

// tableExpandArrowMotion 对齐 antd 6.7.2 table/style/expand.js:47-90：
// 展开图标 `&::before, &::after` 声明 `transition: transform 300ms ease-out`
// （CSS ease-out）。本库用同一枚 Right 图标近似 antd 的 +/− 方框线图标：
// 展开时旋转 90°（朝下）、折叠 0°（朝右）。tbody 在 ui.Dynamic 中随展开集合
// 重建，因此每行角度用 Dynamic 外的持久 ui.AnimateTo，新图标只绑定 Rotate。
var tableExpandArrowMotion = ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseOutCSS}

// tableExpandIconColorMotion 对齐 antd 6.7.2 table/style/expand.js:48 的
// row-expand-icon 经 style/index.js operationUnit(token) 获得的
// `transition: all motionDurationSlow`（300ms，缺省 CSS 默认 ease）：其
// hover/focus/active 变色及本地展开按钮的 hover 底色（SurfaceHover）均
// 按 Colors 300ms 补间，与箭头 transform 的 300ms ease-out 各司其职。
var tableExpandIconColorMotion = ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}

// tablePagerColorMotion 对齐 antd 6.7.2 pagination/style/index.js:431-434：
// 非当前页 `.ant-pagination-item:not(.ant-pagination-item-active):hover`
// 声明 transition: all motionDurationMid（200ms CSS 默认 ease），hover 背景转
// colorBgTextHover；与独立 Pagination 的页码/箭头按钮同一 200ms EaseCSS，
// 但跟随颜色变化而非布局（本库 Table 内嵌 pager 此前完全无过渡）。
var tablePagerColorMotion = ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}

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

type tableConfig struct {
	// selection 按行下标记录多选（TableSelection）；keySel 按行 Key 记录
	// （TableSelectionOf，由 TableOf 注入 keys）；两者为 *ui.Set 信号集合。
	selection    *ui.Set[int]
	keySel       *ui.Set[string]
	keys         []string
	onSort       func(col string, descending bool)
	onSortClear  func(col string)
	render       func(row, col int) ui.Element
	pageSize     int
	current      *ui.Signal[int]
	onPageChange func(page int)
	virtualH     float32
	size         internal.SizeKind
	sizeSet      bool
	bordered     bool
	emptyText    string
	summary      func()
	expand       func(row int) []int
	expandSet    *ui.Set[int]
}

// TableSummary 汇总行（antd Table.Summary）：在数据行之后渲染一条容器底色、
// 底边的行，内容由回调自绘，常用于合计/平均值。
func TableSummary(fn func()) TableOption {
	return func(c *tableConfig) { c.summary = fn }
}

// TableEmpty 无数据时的占位文案（antd locale.emptyText / custom-empty）；
// 传空串表示用默认「暂无数据」。
func TableEmpty(text string) TableOption {
	return func(c *tableConfig) { c.emptyText = text }
}

// TableSize 表格尺寸档（antd size）。不传时使用 antd 默认档（large）的
// 16/16 单元格内边距；显式传入时按 antd 6.7.2 table/style/size.js：
// Middle 为 medium（纵向 12、横向 8），Small 为 8/8，Large 与默认档
// 相同（16/16）。纵向 / 横向内边距都随主题密度经 t.Space 缩放。
func TableSize(s SizeKind) TableOption {
	return func(c *tableConfig) { c.size = s; c.sizeSet = true }
}

// TableBordered 带边框表格（antd bordered）：外框 + 单元格间竖线。
func TableBordered() TableOption { return func(c *tableConfig) { c.bordered = true } }

// cellPad 按尺寸档返回单元格纵向/横向内边距（antd 6.7.2：默认/large
// 16/16、medium 12/8、small 8/8；见 table/style/size.js 与
// prepareComponentToken 的 cellPadding*）。不传 TableSize 时保持默认
// 16/16；SizeKind 零值即 Middle，所以只有显式 TableSize(Middle) 才走
// medium 的 12/8，不能仅凭 s 的零值区分。
func cellPad(t *ui.Theme, s internal.SizeKind, explicit bool) (float32, float32) {
	if !explicit {
		return t.Space(4), t.Space(4)
	}
	switch s {
	case internal.SizeLarge:
		return t.Space(4), t.Space(4)
	case internal.SizeSmall:
		return t.Space(2), t.Space(2)
	default: // 显式 Middle = antd medium：纵向 12 / 横向 8
		return t.Space(3), t.Space(2)
	}
}

// TableRender 自定义单元格内容（antd column.render）：传入原始行下标与
// 列下标，调用方在 cell 内构建任意元素（图标、标签、按钮等）：
//
//	ant.Table(cols, rows, ant.TableRender(func(row, col int) ui.Element {
//	    if col == 1 {
//	        return ant.Tag(rows[row][col], ant.TagSuccess())
//	    }
//	    return ui.Text(rows[row][col])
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

// TableCurrent 当前页（1 起，由调用方持有；v2 起为 *ui.Signal[int]，v1 为
// *int）。需同时传 TablePageSize 指定每页行数；不传时页码为库内信号。
// 越界值按最近的有效页显示（不写回调用方信号）。
func TableCurrent(current *ui.Signal[int]) TableOption {
	return func(c *tableConfig) { c.current = current }
}

// TableOnPageChange 页码变化回调（用户点击分页器换页时触发）。
func TableOnPageChange(fn func(page int)) TableOption {
	return func(c *tableConfig) { c.onPageChange = fn }
}

// TableVirtualHeightDIP 虚拟滚动（行数多时只构建可见行）：dip 为表格主体
// 最大高度（裸 DIP，常用 `c.Theme().Space(n)` 换算），超出后滚动。启用行多选
// 时自动退回全量渲染（多选需要全部行的命中区）。虚拟模式用 MyGo 1.0 的
// 原生 ui.List 实现。
func TableVirtualHeightDIP(dip float32) TableOption {
	return func(c *tableConfig) { c.virtualH = dip }
}

// TableSelection 启用行多选（antd rowSelection），选中集为调用方持有的
// `*ui.Set[int]`（`ui.NewSet[int]()` 创建），按行下标记录：普通单击替换选择
// （只选中该行），Cmd / Shift + 单击切换该行。与 TableSelectionOf 同传时以
// 后者为准：
//
//	chosen := ui.NewSet[int]()
//	ant.Table(cols, rows, ant.TableSelection(chosen))
func TableSelection(sel *ui.Set[int]) TableOption {
	return func(c *tableConfig) { c.selection = sel }
}

// TableSelectionOf 启用行多选，选中集为 `*ui.Set[string]`，以行 Key 标识
// （antd rowSelection + rowKey 语义）：数据行数变化时选中集不会错位。
// **仅限 TableOf**（由它注入每行的 Key）；误配到 Table 时构建期 panic。
// 与 TableSelection 同传时以本选项为准（TableSelection 被忽略）。
func TableSelectionOf(sel *ui.Set[string]) TableOption {
	return func(c *tableConfig) { c.keySel = sel }
}

// TableOnSort 排序变化回调（点击表头切换升 / 降序时触发；首次显示与行数变化
// 不触发）：col 为列标识（TableColumn.ID，留空时为 Title），descending 为
// 是否降序。排序状态由库内信号持久化，调用方无需回写。
// 排序循环对齐 antd 6.7.2（useSorter 的 asc → desc → 取消）：第三次点击同一
// 表头会取消排序；取消不会以 (col,false) 误报成一次升序，而是由
// TableOnSortClear 报告（见下）。需要感知“取消排序”的调用方请同时传它。
func TableOnSort(fn func(col string, descending bool)) TableOption {
	return func(c *tableConfig) { c.onSort = fn }
}

// TableOnSortClear 取消排序回调：点击已降序的同一表头第三次时触发（antd
// table sortDirections 的第三态，恢复原始行序）。col 为被取消的列标识
// （TableColumn.ID，留空时为 Title）。该选项是 TableOnSort 的补充——原
// `(col, descending bool)` 签名无法表达“取消”，因此不改 TableOnSort 的
// 语义、只新增这个回调。
func TableOnSortClear(fn func(col string)) TableOption {
	return func(c *tableConfig) { c.onSortClear = fn }
}

// TableExpandable 树形数据表格（antd Table 的 tree data / expandable）：
// children 返回某一行（0 起行号）的直接子行下标；expanded 为展开中的父行
// 下标集合，传 nil 时由控件自管（初始全部收起）。有子行的行首显示展开 /
// 收起箭头（读屏名 TableExpand / TableCollapse），子行按层级缩进，被收起
// 父行的全部后代隐藏（过滤在行序派生阶段完成）。可与 TablePageSize 组合，
// 语义对齐 antd 树形分页：页数按顶层行计，每页包含该页顶层行的全部可见后代，
// 展开 / 收起不改变页数；后代跟随所属顶层行，不会被拆到下一页。需要默认
// 展开时把父行下标预置进 expanded，或先展开再观察。与排序同用时对齐 antd
// getSortData：每层兄弟独立按当前排序键稳定排列并递归 children，按父→子
// 深度优先前序显示；父与子不互相比较，父始终在自己的后代之前，子树整块
// 随根分页（排序不会重置当前页或把后代拆到下一页）。
func TableExpandable(children func(row int) []int, expanded *ui.Set[int]) TableOption {
	return func(c *tableConfig) { c.expand = children; c.expandSet = expanded }
}

// Table 数据表格（antd Table）。rows 为字符串单元格（行为主序）。
// 与原生 ui.Table 的差异：原生是 List 虚拟化 + cell 回调构建（ui.Table(items,
// key, columns, cell)），ant.Table 直接接收字符串二维切片并自绘 antd 样式；
// 列定义 TableColumn 比 ui.TableColumn 多 Comparator（排序），暂无 MinWidth /
// MaxWidth / Fixed；需要数十万行虚拟化时用 TableVirtualHeightDIP（内部走原生
// ui.List）或原生 ui.Table。
// 分页：传入 TablePageSize(n) 即分页，页码默认由控件自己的 ui.Signal 保存
// （初始第 1 页），需要程序控制时再用 TableCurrent(*ui.Signal[int]) 绑定；
// 翻页回调用 TableOnPageChange。
// 排序默认「数字列按数值比较（「9」排在「10」前），其余按字符串比较」；
// 需要自定义顺序时给 TableColumn.Comparator 传比较器（antd sorter 的
// compare）。排序状态由控件内部 ui.Signal 持久化，点击 Sortable 列表头
// 升序/降序切换，第三次点击取消排序（见 TableOnSortClear），数据顺序自动
// 重排（排序下标由 memo 派生，表格主体用 ui.Dynamic 跟随排序与页码重建）；
// TableExpandable 下每层兄弟递归排序并按前序输出，见 TableExpandable。
// 重排发生在排序态变化时：rows 是普通切片，调用方需重新构建 Table 才能更新
// 数据内容。树形数据用 TableExpandable。
//
// 样式对齐 antd 6.7.2 的默认表格：8px 圆角外框、#fafafa 表头（深色
// 主题自动派生）、16px 单元格内边距、1px 行分隔线；启用 TableSelection 时
// 行可点击并显示选中 / 悬停底色。
//
// 与 v1 的签名差异：TableSelection 由 *ui.Selection[int] 改为 *ui.Set[int]；
// TableSelectionOf 由 *ui.Selection[string] 改为 *ui.Set[string]；TableCurrent
// 由 *int 改为 *ui.Signal[int]。其余选项签名不变。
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
		// 不注入——用 keys 本身作判据，空表也能当场报错。
		panic("ant.Table: TableSelectionOf requires TableOf (which injects row keys); use TableSelection with ant.Table")
	}
	t := ui.Untrack(c.Theme)
	// 单元格内边距（按尺寸档；TableSize 显式传 Middle 才走 medium 12/8）。
	padV, padH := cellPad(t, cfg.size, cfg.sizeSet)
	// 行多选（TableSelection / TableSelectionOf）：选择列 + 行点击共用同一套选择集操作。
	multi := cfg.selection != nil || cfg.keySel != nil
	frame := style.Palette.Border
	if cfg.bordered {
		frame = internal.BorderSecondary(t)
	}

	// 控件自管状态（构造时创建一次）：排序态、派生排序下标、页码。
	// 分页页码：TableCurrent 绑定时用调用方的，否则由控件自己的信号保存
	// （TablePageSize 单独传入即分页，不再要求成对传 TableCurrent）。
	sortOrder := ui.NewSignal(ui.SortOrder{})
	// 树形数据（TableExpandable）：父子关系 / 深度 / 是否有子行；expanded
	// 集合传 nil 时由控件自管。expandSet.Has(i) 是响应式读取：展开 / 收起
	// 会重跑行区，隐藏被收起父行的全部后代。
	expandSet := cfg.expandSet
	var expandParent, expandDepth, expandRoot []int
	var hasChild []bool
	var expandAngles []*ui.Animated
	rootCount := len(rows)
	if cfg.expand != nil {
		if expandSet == nil {
			expandSet = ui.NewSet[int]()
		}
		expandParent = make([]int, len(rows))
		for i := range expandParent {
			expandParent[i] = -1
		}
		hasChild = make([]bool, len(rows))
		for i := range rows {
			kids := cfg.expand(i)
			if len(kids) > 0 {
				hasChild[i] = true
			}
			for _, kid := range kids {
				if kid >= 0 && kid < len(rows) {
					expandParent[kid] = i
				}
			}
		}
		expandAngles = make([]*ui.Animated, len(rows))
		for i := range rows {
			if hasChild[i] {
				idx := i
				expandAngles[i] = ui.AnimateTo(func() float32 {
					if expandSet.Has(idx) {
						return 90
					}
					return 0
				}, tableExpandArrowMotion)
			}
		}
		expandDepth = make([]int, len(rows))
		expandRoot = make([]int, len(rows))
		rootCount = 0
		for i := range rows {
			d := 0
			root := i
			for p := expandParent[i]; p >= 0 && d <= len(rows); p = expandParent[p] {
				d++
				root = p
			}
			expandDepth[i] = d
			expandRoot[i] = root
			if expandParent[i] < 0 {
				rootCount++
			}
		}
	}
	// 排序下标：平面表沿用 sortIndexes；TableExpandable 按 antd
	// getSortData 的语义先排每层兄弟、再递归 children，输出深度优先前序
	// （树形分页/展开/选择仍作用于原始行下标）。无排序保持原行序。
	order := ui.NewMemoFunc(func() []int {
		if cfg.expand != nil {
			return sortTreeIndexes(columns, rows, sortOrder.Get(), expandParent)
		}
		return sortIndexes(columns, rows, sortOrder.Get())
	}, nil)
	rowVisible := func(idx int) bool {
		if cfg.expand == nil {
			return true
		}
		for p, n := expandParent[idx], 0; p >= 0 && n <= len(rows); p, n = expandParent[p], n+1 {
			if !expandSet.Has(p) {
				return false
			}
		}
		return true
	}
	page := cfg.current
	if page == nil {
		page = ui.NewSignal(1)
	}
	pageCount := 1
	if cfg.pageSize > 0 {
		total := len(rows)
		if cfg.expand != nil {
			total = rootCount
		}
		pageCount = (total + cfg.pageSize - 1) / cfg.pageSize
		if pageCount < 1 {
			pageCount = 1
		}
	}
	// effPage 把页码钳在 [1, pageCount]；只读，不写回调用方信号。
	effPage := func() int {
		p := page.Get()
		if p < 1 {
			return 1
		}
		if p > pageCount {
			return pageCount
		}
		return p
	}

	// 选择集操作：TableSelection（行下标）与 TableSelectionOf（行 Key）双轨收拢在此。
	selHas := func(idx int) bool {
		if cfg.keySel != nil {
			return idx < len(cfg.keys) && cfg.keySel.Has(cfg.keys[idx])
		}
		if cfg.selection != nil {
			return cfg.selection.Has(idx)
		}
		return false
	}
	selAdd := func(idx int) {
		if cfg.keySel != nil {
			if idx < len(cfg.keys) {
				cfg.keySel.Add(cfg.keys[idx])
			}
			return
		}
		if cfg.selection != nil {
			cfg.selection.Add(idx)
		}
	}
	selToggle := func(idx int) {
		if cfg.keySel != nil {
			if idx < len(cfg.keys) {
				cfg.keySel.Toggle(cfg.keys[idx])
			}
			return
		}
		if cfg.selection != nil {
			cfg.selection.Toggle(idx)
		}
	}
	selClear := func() {
		if cfg.keySel != nil {
			cfg.keySel.Clear()
			return
		}
		if cfg.selection != nil {
			cfg.selection.Clear()
		}
	}
	selReplace := func(idx int) {
		selClear()
		selAdd(idx)
	}
	// selSetAll 全选 / 清空（表头全选框）。
	selSetAll := func(on bool) {
		if cfg.keySel != nil {
			if on {
				cfg.keySel.Replace(cfg.keys...)
			} else {
				cfg.keySel.Clear()
			}
			return
		}
		if cfg.selection != nil {
			if on {
				idxs := make([]int, len(rows))
				for i := range idxs {
					idxs[i] = i
				}
				cfg.selection.Replace(idxs...)
			} else {
				cfg.selection.Clear()
			}
		}
	}
	// 表头全选框：全选 / 半选 / 未选（依赖选择集，响应式）。
	allSelected := func() bool {
		if len(rows) == 0 {
			return false
		}
		for i := range rows {
			if !selHas(i) {
				return false
			}
		}
		return true
	}
	someSelected := func() bool {
		for i := range rows {
			if selHas(i) {
				return true
			}
		}
		return false
	}
	mixedSelected := func() bool { return !allSelected() && someSelected() }

	// buildCells 构建一行的单元格（表头共用的列定义、尺寸、边框与对齐）。
	// sortedCol 为当前排序列下标（-1 表示无）：antd 给已排序列的数据格铺
	// bodySortBg（colorFillAlterSolid），便于横向扫读。
	buildCells := func(idx int, rowEl ui.Element, sortedCol int) {
		rowEl.Children(func() {
			if cfg.expand != nil {
				// 展开列（antd tree data 的行首 expand icon 列）：只有分支行放
				// 箭头，子行留空以保持列对齐。
				exp := ui.Row().Style(
					style.Width(t.Space(8)),
					style.Height(internal.ControlHeight(t, cfg.size)),
					style.NoShrink(true),
					style.Align(style.Center),
					style.Justify(style.Center),
				)
				if hasChild[idx] {
					exp.Children(func() {
						expanded := expandSet.Has(idx)
						label := loc().TableExpand
						if expanded {
							label = loc().TableCollapse
						}
						toggle := ui.ButtonBase().Style(
							style.Width(t.Space(8)),
							style.Height(t.Space(8)),
							style.Padding(0),
							style.Radius(t.Radius),
							style.Align(style.Center),
							style.Justify(style.Center),
							style.Hover(style.Background(internal.FillSecondary(t))),
							ui.Animate(&ui.Transition{Animation: tableExpandIconColorMotion, Colors: true}),
						).Label(label)
						angle := expandAngles[idx]
						toggle.Children(func() {
							Icon(Right, IconSizeDIP(t.Space(3)), IconColor(style.Palette.TextMuted)).Style(
								style.Rotate(func() float32 { return angle.Get() }),
							)
						})
						toggle.OnClick(func() { expandSet.Toggle(idx) })
					})
				}
			}
			for col := range columns {
				cellStyle := []style.Attr{
					style.Padding(padV, padH),
					style.Align(style.Center),
					cellJustify(columns[col].Align),
				}
				if col == sortedCol {
					// 已排序列数据格：bodySortBg。选中行由行级 SelectionBg /
					// BgHoverColor 压过它（antd 的 selection 规则优先级更高），
					// 所以多选表格里只在未选中时铺这层底色，且用 When 随选择集
					// 变化（点击行不重建行）。
					if multi {
						cellStyle = append(cellStyle,
							style.When(func() bool { return !selHas(idx) }, style.Background(internal.FillAlter(t))))
					} else {
						cellStyle = append(cellStyle, style.Background(internal.FillAlter(t)))
					}
				}
				if cfg.bordered && col > 0 {
					cellStyle = append(cellStyle, style.BorderWidth(0, 0, 0, 1), style.BorderColor(frame))
				}
				if columns[col].Width > 0 {
					cellStyle = append(cellStyle, style.Width(columns[col].Width))
				} else {
					cellStyle = append(cellStyle, style.Grow(1))
				}
				cell := ui.Row().Style(cellStyle...)
				// 树形缩进：首列内容前按深度加空白（每级 6 个主题单位 = 24px）。
				indent := float32(0)
				if cfg.expand != nil && col == 0 && expandDepth[idx] > 0 {
					indent = float32(expandDepth[idx]) * t.Space(6)
				}
				if cfg.render != nil {
					cell.Children(func() {
						if indent > 0 {
							ui.Box().Style(style.Width(indent), style.Height(t.Space(0.5)), style.NoShrink(true)).Children(func() {})
						}
						cfg.render(idx, col)
					})
					continue
				}
				value := ""
				if col < len(rows[idx]) {
					value = rows[idx][col]
				}
				cell.Children(func() {
					if indent > 0 {
						ui.Box().Style(style.Width(indent), style.Height(t.Space(0.5)), style.NoShrink(true)).Children(func() {})
					}
					ui.Text(value).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize))
				})
			}
		})
	}

	host := ui.Column().Style(style.Width(style.Fill))

	host.Children(func() {
		// 外框：antd 表格默认圆角 8（主题 Radius 6 + 2）。带边框模式的外框与
		// 单元格线用 colorBorderSecondary（antd tableBorderColor）；默认模式
		// 的 1px colorBorder 外框是本库的有意外框（docs/design/09）。
		table := ui.Column().Style(
			style.Width(style.Fill),
			style.Background(style.Palette.Surface),
			style.Radius(t.Radius+t.Space(0.5)),
			style.BorderWidth(1),
			style.BorderColor(frame),
		)
		table.Children(func() {
			// 表头：浅灰底 + 底部分隔线 + 600 字重；静态构建，排序箭头与全选框
			// 各自用响应式绑定跟随信号。
			headerStyle := []style.Attr{
				style.Width(style.Fill),
				style.Background(internal.FillAlter(t)),
				style.BorderWidth(0, 0, 1, 0),
				// antd 6.7.2 tableBorderColor = colorBorderSecondary（表头
				// 底线与数据行线同色）；外框的 colorBorder 见 table 样式。
				style.BorderColor(internal.BorderSecondary(t)),
			}
			if cfg.bordered {
				headerStyle = append(headerStyle, style.Radius(t.Radius, t.Radius, 0, 0), style.BorderWidth(1, 1, 1, 1))
			}
			header := ui.Row().Style(headerStyle...)
			header.Children(func() {
				if multi {
					// 选择列（antd rowSelection 表头全选框）：全选 / 半选 / 未选。
					hc := ui.ButtonBase().Style(
						style.Width(t.Space(8)),
						// 可见按钮 32×16 与 antd 全选框一致；HitSlop 上下各扩 8px，
						// 物理点击区达到 32×32（与行内选择格同大）而不撑高表头。
						style.HitSlop(t.Space(2)),
						style.Align(style.Center),
						style.Justify(style.Center),
					).Group().Label(loc().SelectAll)
					// 读屏语义：checkbox 角色 + 全选 / 半选状态（ButtonBase 默认是
					// 普通按钮，Checked/AccessMixed 未绑定时读屏读不到选中态）。
					hc.Role(ui.RoleCheckBox).
						Checked(allSelected).
						AccessMixed(mixedSelected)
					hc.Children(func() {
						tableCheckboxFace(t, allSelected, mixedSelected)
					})
					hc.OnClick(func() {
						selSetAll(!allSelected())
					})
				}
				if cfg.expand != nil {
					// 树形数据的展开列头：空白格，与行首展开列等宽。
					ui.Row().Style(
						style.Width(t.Space(8)),
						style.Height(internal.ControlHeight(t, cfg.size)),
						style.NoShrink(true),
					).Children(func() {})
				}
				for ci, col := range columns {
					id := tableColumnID(col)
					cellStyle := []style.Attr{
						style.Padding(padV, padH),
						style.Align(style.Center),
						style.Gap(t.Space(1)),
						style.NoShrink(true),
						cellJustify(col.Align),
					}
					if col.Sortable {
						// antd 排序表头状态：已排序列 headerSortBg =
						// colorFillSecondarySolid；悬停 headerSortHoverBg =
						// colorFillContentSolid（sorter.js）。
						cellStyle = append(cellStyle,
							style.When(func() bool { return sortOrder.Get().Column == id },
								style.Background(internal.FillSecondary(t))),
							style.Hover(style.Background(internal.FillContent(t))),
							// sorter.js:16 的 transition: all 300ms 覆盖通用 thead
							// 的 200ms：悬停/排序背景都走同一 300ms CSS ease。
							ui.Animate(&ui.Transition{Animation: tableSorterColorMotion, Colors: true}),
						)
					}
					if cfg.bordered && ci > 0 {
						// 表头单元格间的竖线与表体一致（antd bordered 表头格有
						// border-inline-end；首列的左侧竖线由 header 外框提供）。
						cellStyle = append(cellStyle, style.BorderWidth(0, 0, 0, 1), style.BorderColor(frame))
					}
					if col.Width > 0 {
						cellStyle = append(cellStyle, style.Width(col.Width))
					} else {
						cellStyle = append(cellStyle, style.Grow(1))
					}
					var cell ui.Element
					var sortHover *ui.Signal[bool]
					if col.Sortable {
						// 仅可排序列用按钮底座：让列头可通过键盘聚焦/激活；
						// 不可排序列用普通行，避免每个表头都进入 Tab 顺序并被
						// 读屏误报为按钮。可排序列同时是列头（aria-sort 的载体）。
						// Group 让排序指示随整格（标题 + 箭头）悬停着色。
						sortHover = ui.NewSignal(false)
						cell = ui.ButtonBase().Style(cellStyle...).Role(ui.RoleColumnHeader).Label(col.Title).Group()
						cell.OnHover(func(in bool) { sortHover.Set(in) })
					} else {
						cell = ui.Row().Style(cellStyle...)
					}
					if !cfg.bordered && ci < len(columns)-1 {
						// antd 表头单元格分隔线（th::before）：1px × 1.6em 的短竖线、
						// 垂直居中、colorBorderSecondary；末列不画。sorter.js:17-21
						// 覆盖可排序表头 hover：::before 变 transparent（通用
						// thead::before 的 background-color 200ms，缺省 CSS ease）。
						// sorter.js:34-39 的 column-sort 还要求“已排序”表头即使
						// 不 hover 也保持 transparent。
						sepColor := func() style.Color { return internal.BorderSecondary(t) }
						if sortHover != nil {
							sepAnim := ui.AnimateColorTo(func() style.Color {
								if sortHover.Get() || sortOrder.Get().Column == id {
									return style.Transparent
								}
								return internal.BorderSecondary(t)
							}, ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS})
							sepColor = func() style.Color { return sepAnim.Peek() }
						}
						cell.DrawOver(func(p *ui.Painter, r ui.Rect) {
							h := internal.Rem(t, 1.6)
							p.Fill(ui.Rect{X: r.X + r.W - 1, Y: r.Y + (r.H-h)/2, W: 1, H: h}, sepColor(), 0)
						})
					}
					cell.Children(func() {
						titleStyle := func(text string) ui.Element {
							if col.Sortable {
								// antd table/style/sorter.js:23-25：
								// `th.column-has-sorters:focus-visible { color: colorPrimary }`，
								// 且该 th 的 transition: all 300ms 也补间这项颜色变化。
								// 标题文字当前显式 Text，需跟随可排序头的键盘焦点。
								return ui.Text(text).Style(
									style.TextColor(func() style.Color {
										if cell.FocusVisible() {
											return style.Palette.Accent
										}
										return style.Palette.Text
									}),
									style.FontWeight(600),
									style.FontSize(t.FontSize),
									ui.Animate(&ui.Transition{Animation: tableSorterColorMotion, Colors: true}),
								)
							}
							return ui.Text(text).Style(style.TextColor(style.Palette.Text), style.FontWeight(600), style.FontSize(t.FontSize))
						}
						if col.Sortable {
							// 名称已由可排序列头自身（Label）朗读；隐藏可见标题文本
							// 的读屏节点，避免读两遍（同 MyGo 原生 Table 的做法）。
							// antd .column-title { flex:1; min-width:0 }：可排序
							// 标题占满剩余宽度，把 sorter 推到列右缘；标题文字
							// 仍在自己的弹性区内按 column.align 对齐，对应 th 的
							// text-align 继承（居中/右对齐的列表头样式不丢失）。
							titleBox := ui.Row().Style(style.Grow(1), cellJustify(col.Align))
							titleBox.Children(func() { titleStyle(col.Title).AccessHidden(true) })
							// antd 6.7.2 useSorter 用实心 CaretUp/CaretDown：大小
							// fontSizeIcon=fontSizeSM(12px)，叠放时 down 上移
							// -0.3em；默认 headerIconColor=colorIcon×.65，
							// 表头悬停变 headerIconHoverColor=colorText×.65，
							// 激活方向 colorPrimary 且不被悬停覆盖；sorter color
							// 过渡 motionDurationSlow=300ms。
							ui.Dynamic(func() {
								so := sortOrder.Get()
								idle := internal.TextTertiary(t).Alpha(0.65)
								idleHover := style.Palette.Text.Alpha(0.65)
								up, down := idle, idle
								upHover, downHover := idleHover, idleHover
								if so.Column == id {
									if so.Descending {
										down = style.Palette.Accent
										downHover = style.Palette.Accent
									} else {
										up = style.Palette.Accent
										upHover = style.Palette.Accent
									}
								}
								col2 := ui.Column().Style(style.Align(style.Center), style.NoShrink(true))
								col2.Children(func() {
									size := internal.Rem(t, 0.86)
									Icon(CaretUp, IconSizeDIP(size)).Style(
										style.TextColor(up),
										style.GroupHover(style.TextColor(upHover)),
										ui.Animate(&ui.Transition{Animation: tableSorterColorMotion, Colors: true}))
									Icon(CaretDown, IconSizeDIP(size)).Style(
										style.TextColor(down),
										style.GroupHover(style.TextColor(downHover)),
										style.MarginTop(-size*0.3),
										ui.Animate(&ui.Transition{Animation: tableSorterColorMotion, Colors: true}))
								})
							})
						} else {
							titleStyle(col.Title)
						}
					})
					if col.Sortable {
						cell.OnClick(func() {
							prev := sortOrder.Peek()
							// antd useSorter.nextSortDirection：空 → 升序 → 降序 → 取消
							// （第三次点击同一列表头恢复原始行序，sortOrder 置空）。
							var next ui.SortOrder
							switch {
							case prev.Column != id:
								next = ui.SortOrder{Column: id}
							case !prev.Descending:
								next = ui.SortOrder{Column: id, Descending: true}
							default:
								next = ui.SortOrder{}
							}
							sortOrder.Set(next)
							if next.Column == "" {
								// 取消排序：不向 TableOnSort 误报为一次升序；
								// 需要感知取消的调用方用 TableOnSortClear。
								if cfg.onSortClear != nil {
									cfg.onSortClear(id)
								}
							} else if cfg.onSort != nil {
								cfg.onSort(id, next.Descending)
							}
						})
						// antd 用 th 的 aria-sort 报告当前排序（useSorter 的
						// onHeaderCell）。MyGo 的 Element.Sort 提供同一语义，
						// 用 Effect 随排序信号更新，不重建表头（保留焦点）。
						ui.Effect(func() {
							so := sortOrder.Get()
							dir := ui.SortNone
							if so.Column == id {
								if so.Descending {
									dir = ui.SortDescending
								} else {
									dir = ui.SortAscending
								}
							}
							cell.Sort(dir)
						})
					}
				}
			})

			// 表格主体：跟随排序（order memo）与当前页（page 信号）重建；行选择
			// 底色用响应式样式，点击行只更新选择集、不重建行（保留焦点）。
			ui.Dynamic(func() {
				ord := order.Get()
				sortedCol := -1
				if so := sortOrder.Get(); so.Column != "" {
					for i, col := range columns {
						if tableColumnID(col) == so.Column {
							sortedCol = i
							break
						}
					}
				}
				curPage := effPage()
				// 可见行：排序后的原始行下标。普通表格按行切片；树形表格对齐
				// antd pageData 语义：先按顶层行切片，再取其全部可见后代
				//（被收起的父级子孙仍隐藏），避免后代跨页或按扁平行数
				// 误算总页数。
				view := make([]int, 0, len(rows))
				var selectedRoot []bool
				if cfg.expand != nil && cfg.pageSize > 0 {
					roots := make([]int, 0, rootCount)
					seenRoot := make([]bool, len(rows))
					for _, idx := range ord {
						if expandParent[idx] < 0 && !seenRoot[idx] {
							seenRoot[idx] = true
							roots = append(roots, idx)
						}
					}
					start := (curPage - 1) * cfg.pageSize
					end := start + cfg.pageSize
					if start > len(roots) {
						start = len(roots)
					}
					if end > len(roots) {
						end = len(roots)
					}
					selectedRoot = make([]bool, len(rows))
					for _, root := range roots[start:end] {
						selectedRoot[root] = true
					}
				}
				for r := range rows {
					idx := r
					if r < len(ord) {
						idx = ord[r]
					}
					// 树形数据：被收起父行的后代不进入可见行（rowVisible 里的
					// expandSet.Has 是响应式的，点箭头会重跑本 Dynamic）。
					if !rowVisible(idx) || (selectedRoot != nil && !selectedRoot[expandRoot[idx]]) {
						continue
					}
					view = append(view, idx)
				}
				if cfg.pageSize > 0 && cfg.expand == nil {
					start := (curPage - 1) * cfg.pageSize
					end := start + cfg.pageSize
					if start > len(view) {
						start = len(view)
					}
					if end > len(view) {
						end = len(view)
					}
					view = view[start:end]
				}

				if cfg.virtualH > 0 && !multi {
					// 限高滚动：用 MyGo 1.0 原生 ui.List 虚拟化（只有可见行被构建）。
					ui.List(view, func(idx int) int { return idx }, func(idx int, r ui.ListRow) {
						rowEl := ui.Row().Style(
							style.Width(style.Fill),
							style.BorderWidth(0, 0, 1, 0),
							style.BorderColor(internal.SplitColor(t)),
							ui.Animate(&ui.Transition{Animation: tableColorMotion, Colors: true}),
							// antd rowHoverBg = colorFillAlterSolid（= colorFillAlter
							// 叠容器，亮 #fafafa / 暗色同表头底），不是 0.06 的
							// colorBgTextHover。
							style.Hover(style.Background(internal.FillAlter(t))),
							// 最后一行不画分隔线。
							style.When(func() bool { return r.Index() == len(view)-1 }, style.BorderWidth(0)),
						)
						buildCells(idx, rowEl, sortedCol)
					}).Style(style.Height(cfg.virtualH), style.Width(style.Fill))
				} else {
					// 数据行：1px 底部分隔线（最后一行不画），选中 / 悬停底色。
					for r, idx := range view {
						last := r == len(view)-1
						var rowEl ui.Element
						rowStyle := []style.Attr{style.Width(style.Fill)}
						if multi {
							// 多选行本身用 Row（不带 button 语义）：button 会把内部行首
							// 复选框的读屏节点吞并进按钮名称，读屏只看到一个按钮而读不到
							// checkbox 的选中状态。Row 的 OnClick 仍会生成默认的 RoleGroup
							// 节点（无名、可按），显式 RoleNone 把它从读屏树里去掉，子节点
							// （checkbox / 单元格文字）保留。鼠标点击整行仍可选；键盘走
							// 行首复选框。
							rowEl = ui.Row().Role(ui.RoleNone)
							rowStyle = append(rowStyle, style.Justify(style.Start))
						} else {
							rowEl = ui.Row()
						}
						if !last {
							rowStyle = append(rowStyle, style.BorderWidth(0, 0, 1, 0), style.BorderColor(internal.SplitColor(t)))
						}
						rowStyle = append(rowStyle, style.Hover(style.Background(internal.FillAlter(t))))
						if multi {
							// 选中行：浅主色底；悬停取 antd rowSelectedHoverBg
							// （= controlItemBgActiveHover / colorPrimaryBgHover）。
							rowStyle = append(rowStyle, style.When(
								func() bool { return selHas(idx) },
								style.Background(SelectionBg(t)),
								style.Hover(style.Background(BgHoverColor(t, t.Accent))),
							))
						}
						rowEl.Style(rowStyle...)
						rowEl.Style(ui.Animate(&ui.Transition{Animation: tableColorMotion, Colors: true}))
						if multi {
							idx := idx
							rowEl.Children(func() {
								// 行首复选框（antd rowSelection 列）：点击只切换本行，
								// 不触发行点击（MyGo 只把点击派发给最内层可点元素）。
								cb := ui.ButtonBase().Style(
									style.Width(t.Space(8)),
									style.Height(internal.ControlHeight(t, cfg.size)),
									style.Align(style.Center),
									style.Justify(style.Center),
								).Group().Label(sprintf(loc().SelectRowFormat, idx+1))
								// 行复选框同样是 checkbox 角色并绑定本行选中态；朗读名带
								// 行号，不能再与表头的「全选」同名。
								cb.Role(ui.RoleCheckBox).
									Checked(func() bool { return selHas(idx) })
								cb.Children(func() {
									tableCheckboxFace(t, func() bool { return selHas(idx) }, func() bool { return false })
								})
								cb.OnClick(func() { selToggle(idx) })
							})
							// antd rowSelection：普通单击替换选择；Cmd/Shift 单击切换
							// 该行（web 网格习惯用 Shift，macOS 用 Cmd）。
							rowEl.OnClick(func() {
								mods := ui.Current().Modifiers()
								if mods&(ui.Cmd|ui.Shift) != 0 {
									selToggle(idx)
								} else {
									selReplace(idx)
								}
							})
						}
						buildCells(idx, rowEl, sortedCol)
					}
				}

				if cfg.summary != nil {
					row := ui.Row().Style(
						style.Width(style.Fill),
						style.Padding(padV, padH),
						style.Align(style.Center),
						// antd Summary：容器底色（tableBg）+ 单元格底边
						// （tableBorderColor = colorBorderSecondary）。
						style.BorderWidth(0, 0, 1, 0),
						style.BorderColor(internal.BorderSecondary(t)),
						style.Background(style.Palette.Surface),
					)
					row.Children(cfg.summary)
				}
			})

			if len(rows) == 0 {
				empty := cfg.emptyText
				if empty == "" {
					empty = loc().Empty
				}
				// antd Table 空态：Empty 的 simple 插画 + 描述（而非一行灰字）；
				// TableEmpty 的自定义文案仍是 Empty 的描述。
				ui.Column().Style(style.Width(style.Fill)).Children(func() {
					Empty(EmptyDescription(empty))
				})
			}
		})

		// 分页器：表格外框下方（antd Table pagination 位置）。
		pagerRows := len(rows)
		if cfg.expand != nil {
			pagerRows = rootCount
		}
		if cfg.pageSize > 0 && pagerRows > cfg.pageSize {
			ui.Row().Style(style.Width(style.Fill), style.Justify(style.End), style.Padding(t.Space(3), 0, 0, 0)).
				Children(func() {
					tablePager(t, page, pageCount, cfg.onPageChange)
				})
		}
	})
	return host
}

// cellJustify 返回单元格内容对齐对应的 Justify 属性（antd column.align）。
func cellJustify(align style.Alignment) style.Attr {
	switch align {
	case style.Center:
		return style.Justify(style.Center)
	case style.End:
		return style.Justify(style.End)
	default:
		return style.Justify(style.Start)
	}
}

// tableCheckboxFace 绘制 antd 风格的 16px 复选方框（表头全选 / 半选与行首复选框）。
// checked / mixed 为响应式谓词（读取选择集），状态与图标随信号更新；不复用
// checkbox.go 的私有 helper，避免分组间签名互锁。
func tableCheckboxFace(t *ui.Theme, checked, mixed func() bool) ui.Element {
	unchecked := func() bool { return !checked() && !mixed() }
	box := ui.Box().Style(
		style.Width(t.Space(4)),
		style.Height(t.Space(4)),
		style.Radius(internal.ControlRadius(t, Small)),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.NoShrink(true),
		style.BorderWidth(1),
		// antd checkbox/style/index.js:66：方块 transition: all 300ms（默认 CSS ease）。
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true}),
		// 未选中：容器色底 + 常规描边，悬停（含所在行 / 按钮悬停）描边转主色。
		style.When(unchecked,
			style.Background(t.Surface),
			style.BorderColor(t.Border),
			style.Hover(style.BorderColor(t.Accent)),
			style.GroupHover(style.BorderColor(t.Accent)),
		),
		// 半选：容器色底 + 常规描边，中央主色方块（悬停描边转主色）。
		style.When(mixed,
			style.Background(t.Surface),
			style.BorderColor(t.Border),
			style.Hover(style.BorderColor(t.Accent)),
			style.GroupHover(style.BorderColor(t.Accent)),
		),
		// 全选 / 选中：主色实底 + 白勾；hover 时 background colorPrimaryHover、
		// border transparent（antd checkbox/style/index.js:121-124,142-145）。
		style.When(checked,
			style.Background(t.Accent),
			style.BorderColor(t.Accent),
			style.Hover(style.Background(HoverColor(t, t.Accent)), style.BorderColor(style.Transparent)),
			style.GroupHover(style.Background(HoverColor(t, t.Accent)), style.BorderColor(style.Transparent)),
		),
	)
	box.Children(func() {
		ui.Dynamic(func() {
			switch {
			case checked():
				Icon(Check, IconSizeDIP(t.Space(2.5)), IconColor(white))
			case mixed():
				ui.Box().Style(style.Width(t.Space(2)), style.Height(t.Space(2)), style.Background(t.Accent)).Children(func() {})
			}
		})
	})
	return box
}

// tablePageWindow 返回分页器显示的页码窗口；0 表示省略号（antd jump-prev/next）。
func tablePageWindow(cur, total int) []int {
	if total <= 7 {
		out := make([]int, 0, total)
		for i := 1; i <= total; i++ {
			out = append(out, i)
		}
		return out
	}
	var out []int
	add := func(p ...int) { out = append(out, p...) }
	switch {
	case cur <= 3:
		add(1, 2, 3, 4, 5, 0, total)
	case cur >= total-2:
		add(1, 0, total-4, total-3, total-2, total-1, total)
	default:
		add(1, 0, cur-1, cur, cur+1, 0, total)
	}
	return out
}

// tablePager 是表格内置的 antd 风格分页器（32×32 页码按钮、当前页主色描边与
// 600 字重、首尾箭头、省略号）。当前页由 page 信号驱动，样式用 s.When 响应式
// 跟随；点击页码写信号并调用 onChange。不依赖 nav.go 的 Pagination，避免跨
// 分组签名互锁。
func tablePager(t *ui.Theme, page *ui.Signal[int], pageCount int, onChange func(int)) ui.Element {
	row := ui.Row().Style(style.Gap(t.Space(2)), style.Align(style.Center))
	// eff 把页码钳在 [1, pageCount]；只读。
	eff := func() int {
		p := page.Get()
		if p < 1 {
			return 1
		}
		if p > pageCount {
			return pageCount
		}
		return p
	}
	goPage := func(p int) {
		if p < 1 || p > pageCount || eff() == p {
			return
		}
		page.Set(p)
		if onChange != nil {
			onChange(p)
		}
	}
	item := func(label string, p int, isCurrent func() bool) {
		btn := ui.ButtonBase().Style(
			style.Height(t.Space(8)),
			style.MinWidth(t.Space(8)),
			style.Padding(0, t.Space(1.5)),
			style.Radius(t.Radius),
			style.BorderWidth(1),
			style.BorderColor(style.Transparent),
			style.Background(style.Palette.Surface),
			style.Align(style.Center),
			style.Justify(style.Center),
			// 未选中：悬停浅灰底、按下更深；选中：主色描边 + 主色文字 + 600 字重，
			// 悬停描边 / 文字取主色 hover 阶（antd Pagination 项）。
			style.When(func() bool { return !isCurrent() },
				style.TextColor(style.Palette.Text),
				style.Hover(style.Background(internal.FillSecondary(t))),
				style.Pressed(style.Background(internal.Fill(t))),
			),
			style.When(isCurrent,
				style.BorderColor(style.Palette.Accent),
				style.TextColor(style.Palette.Accent),
				style.FontWeight(600),
				style.Hover(style.BorderColor(HoverColor(t, t.Accent)), style.TextColor(HoverColor(t, t.Accent))),
			),
			ui.Animate(&ui.Transition{Animation: tablePagerColorMotion, Colors: true}),
		)
		btn.Children(func() {
			ui.Text(label).Style(style.FontSize(t.FontSize), style.SingleLine(true))
		})
		btn.OnClick(func() { goPage(p) })
		btn.AccessSelected(isCurrent)
	}
	itemIcon := func(svg string, label string, disabled func() bool, onClick func()) {
		btn := ui.ButtonBase().Style(
			style.Width(t.Space(8)),
			style.Height(t.Space(8)),
			style.Padding(0),
			style.Radius(t.Radius),
			style.Align(style.Center),
			style.Justify(style.Center),
			style.When(func() bool { return !disabled() },
				style.Hover(style.Background(internal.FillSecondary(t))),
				style.Pressed(style.Background(internal.Fill(t))),
			),
			ui.Animate(&ui.Transition{Animation: tablePagerColorMotion, Colors: true}),
		).Label(label)
		btn.Children(func() {
			ui.Dynamic(func() {
				fg := style.Palette.Text
				if disabled() {
					fg = internal.TextDisabled(t)
				}
				Icon(svg, IconSizeDIP(t.Space(3)), IconColor(fg))
			})
		})
		btn.OnClick(func() {
			if !disabled() {
				onClick()
			}
		})
		// 禁用箭头：不进入焦点、不接受输入，并向读屏报告 disabled
		// （按钮颜色已由 IconColor 手动画成 TextDisabled，避免自动置灰再叠一层）。
		btn.Disabled(disabled).DimDisabled(false)
	}

	// 省略号悬停态（与 nav.Pagination 的 pagerEllipsis 共用）：两个信号，
	// 不放进 Dynamic 里重建。
	jumpHover := [2]*ui.Signal[bool]{ui.NewSignal(false), ui.NewSignal(false)}

	row.Children(func() {
		itemIcon(Left, loc().PaginationPrev, func() bool { return eff() <= 1 }, func() { goPage(eff() - 1) })
		// 页码窗口随当前页变化（ui.Dynamic 跟随 page 信号重建页码项）。
		ui.Dynamic(func() {
			ellipsis := 0
			seenCur := false
			for _, p := range tablePageWindow(eff(), pageCount) {
				if p == 0 {
					// 省略号：悬停双箭头、点击跳 5 页（antd jump-prev / jump-next）。
					hs := jumpHover[ellipsis%2]
					ellipsis++
					delta := -5
					label := loc().PaginationPrev
					if seenCur {
						delta = 5
						label = loc().PaginationNext
					}
					target := eff() + delta
					if target < 1 {
						target = 1
					}
					if target > pageCount {
						target = pageCount
					}
					hsig := hs
					pagerEllipsis(t, delta, false, hsig, label, t.Space(8), func() {
						hsig.Set(false)
						goPage(target)
					})
					continue
				}
				if p == eff() {
					seenCur = true
				}
				item(strconv.Itoa(p), p, func() bool { return eff() == p })
			}
		})
		itemIcon(Right, loc().PaginationNext, func() bool { return eff() >= pageCount }, func() { goPage(eff() + 1) })
	})
	return row
}

// tableColumnID 返回列的排序 / 样式标识：ID 优先，留空时用 Title（与
// TableOnSort 的 col 参数、排序指示的匹配键一致）。
func tableColumnID(col TableColumn) string {
	if col.ID != "" {
		return col.ID
	}
	return col.Title
}

// tableSortLess 返回当前 sortOrder 的行比较器；无排序列/无行/列不存在时为
// nil。平面与树形排序共用，避免 Comparator、数字优先与降序翻转规则漂移。
func tableSortLess(columns []TableColumn, rows [][]string, sortOrder ui.SortOrder) func(a, b int) bool {
	if sortOrder.Column == "" || len(rows) == 0 {
		return nil
	}
	col := slices.IndexFunc(columns, func(col TableColumn) bool {
		return tableColumnID(col) == sortOrder.Column
	})
	if col < 0 {
		return nil
	}
	cmp := columns[col].Comparator
	return func(a, b int) bool {
		cellA := cellAt(rows, a, col)
		cellB := cellAt(rows, b, col)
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
	}
}

// sortIndexes 返回按 sortOrder 排好的行下标；无有效排序列时保持原序。
func sortIndexes(columns []TableColumn, rows [][]string, sortOrder ui.SortOrder) []int {
	order := make([]int, len(rows))
	for i := range order {
		order[i] = i
	}
	less := tableSortLess(columns, rows, sortOrder)
	if less == nil {
		return order
	}
	sort.SliceStable(order, func(a, b int) bool {
		return less(order[a], order[b])
	})
	return order
}

// sortTreeIndexes 返回 TableExpandable 按 sortOrder 排好的前序行下标。
// antd useSorter.getSortData 只对同一父节点的直接 children 排序（顶层根是
// 一组），排好每个兄弟组后递归 children，渲染为父→子树→下一兄弟的前序。
// 因此父子不互相比较、父永远在自己的后代之前。排序为 nil 时保持原行序
// （取消排序即恢复初始扁平序）；parent 是 Table 已按 children 算出的父下标，
// -1 为根。兄弟同值时按原始行号稳定；异常环/不可达行按原序补回保证每行一次。
func sortTreeIndexes(columns []TableColumn, rows [][]string, sortOrder ui.SortOrder, parent []int) []int {
	order := make([]int, len(rows))
	for i := range order {
		order[i] = i
	}
	less := tableSortLess(columns, rows, sortOrder)
	if less == nil {
		return order
	}
	kids := make([][]int, len(rows))
	roots := make([]int, 0, len(rows))
	for i, p := range parent {
		if p >= 0 && p < len(rows) {
			kids[p] = append(kids[p], i)
		} else {
			roots = append(roots, i)
		}
	}
	sort.SliceStable(roots, func(a, b int) bool { return less(roots[a], roots[b]) })
	for _, ks := range kids {
		if len(ks) > 1 {
			sort.SliceStable(ks, func(a, b int) bool { return less(ks[a], ks[b]) })
		}
	}
	out := make([]int, 0, len(rows))
	visited := make([]bool, len(rows))
	var walk func(int)
	walk = func(i int) {
		if i < 0 || i >= len(rows) || visited[i] {
			return
		}
		visited[i] = true
		out = append(out, i)
		for _, k := range kids[i] {
			walk(k)
		}
	}
	for _, root := range roots {
		walk(root)
	}
	for i := range rows {
		if !visited[i] {
			out = append(out, i)
		}
	}
	return out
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
//	chosen := ui.NewSet[string]()
//	ant.TableOf(cols, rows, ant.TableRender(func(row, col int) ui.Element {
//	    return ui.Text(rows[row].Value.city)
//	}), ant.TableSelectionOf(chosen))
func TableOf[T any](columns []TableColumn, rows []TableRow[T], opts ...TableOption) ui.Element {
	strs := make([][]string, len(rows))
	keys := make([]string, len(rows))
	for i, r := range rows {
		strs[i], keys[i] = r.Cells, r.Key
	}
	all := append(append([]TableOption(nil), opts...), func(cfg *tableConfig) { cfg.keys = keys })
	return Table(columns, strs, all...)
}
