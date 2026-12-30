package ant

import (
	"math"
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
// 展开图标 `&::before, &::after` 两条方框线各自声明
// `transition: transform 300ms ease-out`（CSS ease-out）。折叠时 before
// 旋转-180°（水平）、after 旋转0°（竖直），合成 +；展开时 before 回到0°、
// after 转90°，两线都水平合成 −。tbody 在 ui.Dynamic 中随展开集合重建，
// 因此每行两线角度用 Dynamic 外的持久 ui.AnimateTo，新图标只读取角度。
var tableExpandArrowMotion = ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseOutCSS}

// tableExpandIconColorMotion 对齐 antd 6.7.2 table/style/expand.js:48 的
// row-expand-icon 经 style/index.js operationUnit(token) 获得的
// `transition: all motionDurationSlow`（300ms，缺省 CSS 默认 ease）：idle
// 描边取 tableBorderColor（colorBorderSecondary）、方框内两线继承文本色，
// hover/focus/active 时 currentcolor 切到 colorLinkHover/colorLinkActive，
// 因而描边与两线同步变色。背景始终是 tableExpandIconBg（colorBgContainer），
// operationUnit 的 hover 不改底色。与两线 transform 的 300ms ease-out 各司其职。
var tableExpandIconColorMotion = ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}

// tableExpandLines 是一行分支展开按钮 ::before / ::after 两条线的持久角度。
type tableExpandLines struct {
	before *ui.Animated
	after  *ui.Animated
}

// tablePagerColorMotion 对齐 antd 6.7.2 pagination/style/index.js:431-434：
// 非当前页 `.ant-pagination-item:not(.ant-pagination-item-active):hover`
// 声明 transition: all motionDurationMid（200ms CSS 默认 ease），hover 背景转
// colorBgTextHover；与独立 Pagination 的页码/箭头按钮同一 200ms EaseCSS，
// 但跟随颜色变化而非布局（本库 Table 内嵌 pager 此前完全无过渡）。
var tablePagerColorMotion = ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}

// tableFixedZIndex 是固定列（Sticky）相对普通滚动内容 / 表头分隔线的层级：
// 固定格（及其自绘阴影若挂在其上）盖过滚动中的普通格，同时低于浮层。
const tableFixedZIndex = 2

// TableFilterItem 是表头筛选面板中的一个选项（antd ColumnFilterItem 的字符串
// 轻量版）。默认多选复选；所属列 FilterSingle=true 时面板按单选 Radio 渲染；
// 所属列 FilterMode=TableFilterModeTree 且满足受限激活条件时按 Children 组成
// 树形多选面板（见 TableColumn.FilterMode）。选中态以 Value 为键。
type TableFilterItem struct {
	// Label 是面板中显示（并作为选项朗读名）的文案；留空时回退到 Value。
	Label string
	// Value 是传给 OnFilter 的筛选值，也是选中态的比较键。同一列的多个
	// 选中值之间为 OR（FilterSingle=true 时最多一个选中值）；不同列之间为 AND。
	// 树形面板（TableColumn.FilterMode=TableFilterModeTree）中空 Value 表示纯
	// 分组节点：自身不进入选中值集，其后代仍可选。
	Value string
	// Children 子筛选项（antd ColumnFilterItem.children）：仅在所属列
	// FilterMode=TableFilterModeTree 且 len(Filters)>0、!FilterSingle、
	// !FilterSearch 时生效；其余情况完全忽略（含 FilterSingle/FilterSearch 为
	// true 或未知/零值 mode），保持旧扁平面板。树形多选下先序前展；同一列树内
	// Value 须唯一，重复按先序保留首次出现（后续重复节点自身值忽略，其子节点
	// 仍各自有效）。树内严格单选、搜索、远程、虚拟滚动本轮不支持。
	Children []TableFilterItem
}

// TableFilterModeKind 列筛选面板模式（antd column.filterMode）：默认扁平菜单
// 列表；仅 TableFilterModeTree 在表列满足受限激活条件时把 Filters/Children
// 渲染为树形多选面板。零值、未知/非法字符串均归一为 TableFilterModeMenu。
type TableFilterModeKind string

const (
	// TableFilterModeMenu 默认扁平筛选菜单（antd 'menu'；零值）。
	TableFilterModeMenu TableFilterModeKind = ""
	// TableFilterModeTree 树形筛选（antd 'tree'）：仅当列同时满足
	// FilterMode==TableFilterModeTree、len(Filters)>0、FilterSingle==false、
	// FilterSearch==false 时生效；否则忽略 Children 完整走旧扁平面板。
	TableFilterModeTree TableFilterModeKind = "tree"
)

// TableFixedKind 表格列的固定方向（antd column.fixed）。
type TableFixedKind string

const (
	// TableFixedNone 不固定（零值，等价于未传 Fixed）。
	TableFixedNone TableFixedKind = ""
	// TableFixedLeft 固定在横向滚动视口的逻辑起点（LTR 左侧 / RTL 右侧；
	// 需要固定列/TableScrollXDIP 建立内容宽模型时生效；见 Table 的固定列
	// 说明）。
	TableFixedLeft TableFixedKind = "left"
	// TableFixedRight 固定在横向滚动视口的逻辑终点（LTR 右侧 / RTL 左侧）。
	TableFixedRight TableFixedKind = "right"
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
	// Filters 该列的筛选项（antd column.filters）。非空时表头在标题右侧
	// 显示漏斗按钮并可打开筛选面板；为空时该列表头保持原有结构、几何与
	// 行为不变。Value 相同视为同一选项：FilterSingle=true 时单选面板按 Value
	// 去重，只保留声明顺序首个条目（Label 取首条）；默认多选面板仍逐条显示
	// 重复条目（旧行为）。默认面板为多选复选；设 FilterSingle 为 true 时改为
	// 单选 Radio（见 FilterSingle）。FilterSearch=true 时面板顶部有搜索输入，
	// 只过滤面板可见选项（见 FilterSearch / FilterSearchFn）。FilterMode=
	// TableFilterModeTree 且满足受限条件时按 Children 组成树形多选（见
	// FilterMode）；否则 Children 被忽略。
	Filters []TableFilterItem
	// OnFilter 判断一行是否命中某个筛选值（antd column.onFilter）：value 为
	// 已选中的 TableFilterItem.Value，row 为原始行数据（对 TableOf 即 Cells，
	// 不随排序 / 筛选 / 分页改变，也不做副本，勿修改）。同一列命中的多个
	// value 之间为 OR；多列同时有筛选时逐列求值后再 AND。nil 时默认取该行
	// 对应列（该 TableColumn 在 columns 中的下标）的单元格字符串与 value
	// 精确比较；行缺列按空串比较。FilterSingle=true 时仍沿用同一 OnFilter：
	// 该列当前至多一个选中值，即精确命中该值。
	OnFilter func(value string, row []string) bool
	// FilteredValues 可选受控读取当前已应用的筛选值：非 nil 时每次筛选求值、
	// 打开面板与判断漏斗激活态都会调用它取当前值，nil 或空切片表示该列未
	// 筛选。若函数内部读取信号，信号变化会驱动行区、分页、空态与漏斗激活
	// 态刷新（v2 视图只构建一次，无需重建）。用户点「确定」不会直接改写它，
	// 而是以新的选中值调用 OnFilterChange，由应用更新 FilteredValues 读取的
	// 状态；nil 时由控件内部信号保存已应用值。受控函数返回的切片按只读处理。
	//
	// FilterSingle=true 时受控多值统一规范化：先按 Filters 声明顺序/去重得到
	// 规范化列表，再只保留首个值（有声明命中时取声明顺序首个；全部未命中时
	// 沿用既有「未匹配值保留在末尾」策略，取输入顺序首个未匹配值）。过滤求值、
	// 面板初值/勾选、提交与 OnFilterChange 全部按这个单值进行（与上游受控
	// filteredValue 可保留多个、由面板/过滤各自处理的可能行为不同）。
	FilteredValues func() []string
	// OnFilterChange 用户点「确定」使某列已应用筛选值发生变化时调用一次
	// （antd onFilterChange 的轻量版）：columnID 为列标识（ID，留空用 Title），
	// values 是按 Filters 声明顺序规范化后的值副本（清空后为非 nil 空切片；
	// FilterSingle=false 时受控 FilteredValues 中不在 Filters 里的值保留在
	// 末尾；FilterSingle=true 时长度恒 ≤1，受控多值按 FilteredValues 的规则
	// 折算为首个）。Esc、点击外部、
	// 开合面板、只改草稿而不确认都不调用；受控模式下控件不写内部应用状态，
	// 由应用在回调里更新 FilteredValues 的信号。应用筛选导致当前页归 1 时
	// 只写 TableCurrent 绑定的信号，不触发 TableOnPageChange。
	OnFilterChange func(columnID string, values []string)
	// Ellipsis 该列正文的默认文本单元格（未使用 TableRender 时）单行省略
	// （antd column.ellipsis）：超出列宽时以「…」截断而不换行、不撑开列宽，
	// 行高保持单行；与 Width 或既有均分 / 剩余列宽算法配合。表头不省略，
	// 始终保留标题与排序 / 筛选图标；使用 TableRender 的单元格不自动裁剪，
	// 由自定义内容自行处理溢出。未开启时单元格仍按原样换行。
	Ellipsis bool
	// Fixed 固定列方向（antd column.fixed，逻辑方向）：TableFixedLeft 固定在
	// 横向滚动视口的逻辑起点（LTR 物理左侧 / RTL 物理右侧），TableFixedRight
	// 固定在逻辑终点（LTR 物理右侧 / RTL 物理左侧），TableFixedNone（零值）
	// 不固定，其余非法字符串按不固定处理。仅非虚拟表格生效：与
	// TableVirtualHeightDIP（>0）同用时忽略固定与 TableScrollXDIP，回退旧
	// 虚拟路径（不启用固定/横向滚动、不 panic）；但 TableVirtualHeightDIP +
	// 仅 TableScrollXDIP（无任何 Fixed）支持虚拟横向滚动（见 TableScrollXDIP）。
	// 树形 TableExpandable 支持固定与横向滚动（见下）。
	//
	// 方向：LTR 与 RTL（无论是构建时为 RightToLeft，还是运行时
	// SetDirection 切换）都完整支持，无需重建。固定格使用逻辑 Sticky inset
	// （InsetStart/InsetEnd）：起点列贴起点固定区、终点列贴终点固定区，中间
	// 列横向滚动；RTL 下列视觉顺序反排（首列最靠右），选择列随起点固定并
	// 位于 RTL 视觉最右。边缘阴影按当前方向每帧映射到物理内侧与渐变方向；
	// 焦点补偿的可见带在 RTL 下也相应镜像（见 Table 的说明）。
	//
	// 行多选：有任一起点固定列（TableFixedLeft）时选择列随起点固定；只有
	// 终点固定列时不改选择列（随内容滚动）。固定单元格使用不透明底色与按
	// 滚动位置显隐的自绘边缘阴影。
	//
	// 树形展开列（TableExpandable，宽 t.Space(8)）：有任一起点固定列时展开列
	// 也随起点固定，逻辑顺序在选择列之后、起点固定数据列之前（无多选时在
	// 偏移 0，有多选时在选择列之后）；表头占位格与正文展开格使用不透明底/
	// GroupHover/选中底并与整行等高，数据首列起点偏移含展开列宽。仅有终点
	// 固定列或仅 TableScrollXDIP 时展开列不 Sticky、随内容滚动。RTL 下展开列
	// 随行反排（选择列视觉最右、展开列其次）并由逻辑 InsetStart/Row 反排支持。
	Fixed TableFixedKind
	// FilterSingle 该列的筛选面板使用单选模式（对应 antd column.filterMultiple=false）：
	// 仅在 len(Filters)>0 时生效；为 true 时面板选项为 RoleRadio（RadioGroup
	// 容器带筛选按钮同名朗读名、不新增 Tab 停靠），点击未选项把草稿替换为
	// [value]，点击已选项保持不变（Radio 不反选），Space/Enter 同样；Reset 清空
	// 草稿；↑↓/Home/End 沿用；「确定」提交 0 或 1 个值。筛选语义仍是列内 OR、
	// 列间 AND（单值时即精确命中该值）。受控 FilteredValues 返回多个值时统一
	// 规范化取 Filters 声明顺序首个（无声明命中则取输入顺序首个未匹配值），
	// 过滤/面板/提交一致；清空后漏斗激活状态仍按已应用值 len>0。单选面板按
	// Value 去重，Filters 中同 Value 的重复条目只保留声明顺序首个（Label 取
	// 首条），确保同一 RoleRadioGroup 内至多一个 Checked；重复条目不影响提交/
	// 过滤值。默认 false 保持旧多选复选行为、Role 与像素完全不变（多选列重复
	// 条目仍逐条显示）；Filters 为空时本字段被忽略。
	FilterSingle bool
	// FilterSearch 该列筛选面板内搜索（对应 antd column.filterSearch=true）：
	// 仅在 len(Filters)>0 时生效；默认 false 保持旧面板节点、几何、Role 与行为
	// 完全不变。true 时面板顶部显示带搜索图标的输入框（占位 Locale.Search；
	// 读屏名为 Locale.Search + 列标题，列标题为空时仅 Locale.Search；不新增
	// Locale），输入只过滤面板可见选项，不修改已选草稿、不影响筛选结果、不触发
	// OnFilterChange；被当前查询隐藏的已选项仍保留在草稿中，重查/清空查询后
	// 恢复显示选中，确定仍提交全部已选值。默认匹配（FilterSearchFn=nil）对
	// 选项 Label（为空回退 Value）做忽略大小写子串匹配；查询先去除首尾空白，
	// 空查询直接显示全部选项。无匹配时显示 Locale.NoMatches（清空查询即恢复）。
	// 搜索状态仅存在于面板打开期间：确定 / Esc / 点击外部关闭后重开查询为空；
	// Reset 同时清空查询与草稿（只清草稿，仍需确定才应用/回调；与既有重置一致，
	// 草稿为空时重置禁用，仅查询非空时用输入框清空）。启用搜索时
	// 面板打开初始焦点在搜索框，Tab 顺序为搜索框 → 可见选项 → 重置 → 确定；
	// 搜索框 ↓/↑ 跳到首个/最后一个可见选项（无可见项时留在搜索框），可见选项
	// ↓/↑ 在可见项内循环且在首/末项回到搜索框，Home/End 在可见项内到首/末项；
	// 隐藏项不可聚焦。搜索仅针对扁平 Filters（树形子项不在支持范围）。
	FilterSearch bool
	// FilterSearchFn 自定义筛选面板搜索匹配（antd column.filterSearch 的函数
	// 形式）：仅 FilterSearch=true 且查询去除首尾空白后非空时调用；input 为去
	// 空白后的查询，item 为候选筛选项（单选列已按 Value 去重后的首条），返回
	// true 保留该选项。nil 使用 FilterSearch 的默认 Label/Value 匹配；空查询
	// 不调用本函数、全部显示。仅影响面板可见性，不改变草稿、过滤结果或
	// OnFilterChange。
	FilterSearchFn func(input string, item TableFilterItem) bool
	// FilterMode 筛选面板模式（antd column.filterMode）：默认零值
	// TableFilterModeMenu（包括未知/非法字符串）走既有扁平菜单/列表。仅
	// TableFilterModeTree 且 len(Filters)>0、!FilterSingle、!FilterSearch 时
	// 启用树形多选：按 Filters 树先序前展 Children，顶部显示 Locale.SelectAll
	// 的三态全选行（RoleCheckBox + Checked/AccessMixed），节点用 TreeCheckable
	// 三态传导；任一条件不满足（含 FilterSingle/FilterSearch 为 true）则忽略
	// Children，旧扁平面板节点/行为/像素不变。树内搜索、严格树单选、远程搜索、
	// 树虚拟滚动、filterOnClose 本轮不支持。默认 false 旧路径零变化。
	//
	// 值域与归一化：空 Value 节点为纯分组（自身不入选中值集，后代仍可选）；
	// Label 留空回退 Value；树内 Value 须唯一，同列重复按先序保留首次出现
	// （后续重复节点自身值/可勾选性忽略，其子节点仍各自有效；无任何可选后代
	// 的重复/空分组叶被折叠，不可选树整体显示 Locale.NoMatches 空态）。父节点
	// 自身有 Value 时勾选父=选中父自身 Value+全部可勾选后代；取消父清整棵
	// 子树；叶→父全选/半选回推；半选父自身 Value 不入完整 checked 集。
	// 草稿/确定/受控值都是完整树值集：已知值按树先序补齐全选父与后代（受控
	// 父键展开为自身+全部可勾选后代，完全选中的父自动包含其 Value），去重；
	// 不在树值域的未知/未匹配值保留在末尾（输入顺序、去重、面板不显示勾选，
	// 仍传给 OnFilter/OnFilterChange）。全选行只切换全部可选树值（含可选父/
	// 后代 Value，不含纯分组/未知尾值）；未知尾值保留到 Reset 或确定。确定
	// 提交完整归一集一次并回调 OnFilterChange；Reset 只清草稿（含未知尾值）
	// 不关闭/不回调；Esc/外部/重开丢弃草稿。OnFilter 仍对每个选中 Value 调用
	// 列内 OR、列间 AND；默认精确比较；父/分组 Value 可能不匹配行，需调用方
	// 用 OnFilter 自定义处理。
	//
	// 键盘/焦点：初始焦点在顶部全选行；Tab 顺序 全选 → 树（单焦点站）→ 重置
	// （草稿非空时）→ 确定。全选行 Space/Enter 切换、↓ 进入树；树内 ↑↓/Home/
	// End 移动可见行，Space/Enter 切换当前行勾选（整行点击同 toggle，展开箭头
	// 只展收，沿用 TreeCheckable/treeCheckRowClick），←/→ 折叠/展开，折叠后
	// 隐藏行不可聚焦；Tree 初始默认全展开。Esc 关闭并回焦漏斗；确定关闭回焦
	// 漏斗；Reset 后焦点回全选行（无树可选项时回确定）。树区限高内部滚动。
	//
	// 无障碍边界：全选行是可达 RoleCheckBox（Checked/Mixed）；树沿用 Tree /
	// TreeCheckable 的 RoleTree / RoleTreeItem 与子节点 RoleCheckBox，但 MyGo
	// v1.0.0-beta.14 引入（beta.19 复核仍在）的 RoleTreeItem 子节点 presentational 限制使树内复选框
	// 的 RoleCheckBox/Checked/AccessMixed/Disabled/Label 不进入平台无障碍树
	// （只暴露 RoleTree / RoleTreeItem 的 Selected/Expanded/焦点）——这是既有
	// 登记边界，本轮不修改 Tree、不发明替代 a11y 模型，也不宣称完整读屏复选
	// 语义；节点视觉状态与回调/提交值仍需测试锁定。
	FilterMode TableFilterModeKind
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
	// scrollX 是 TableScrollXDIP 传入的合法内容区目标宽度（>0；<=0/NaN
	// 已在 Option 中丢弃，视为未传）。
	scrollX float32
}

// tableVirtualRowProbe 是虚拟横向滚动路径最近构建的一行元素：sel 为行首
// 选择框（若启用多选），cells 按列序对应各数据格。MyGo 的 RowWidth/ScrollWith
// 只让表头随行横滚，表头内的 Tab 焦点不在 List 子树里，无法触发 List 自带的
// revealX；因此表头控件获得焦点时，用这些当前在视口内的行格作为代理调用
// ScrollIntoView，让 List 把对应列横向滚入可见区（同列格与表头格同宽）。
// 只保留最近少量构建行，按几何是否仍落在 List 垂直视口内挑选有效代理。
type tableVirtualRowProbe struct {
	sel   ui.Element
	cells []ui.Element
}

const tableVirtualRowProbeKeep = 32

// TableSummary 汇总行（antd Table.Summary）：在数据行之后渲染一条容器底色、
// 底边的行，内容由回调自绘，常用于合计/平均值。与固定列/TableScrollXDIP
// 同用时汇总行随横向内容一起滚动，不固定在视口（不 sticky）；列宽模型中
// 汇总行随内容流：非虚拟占满内容区宽；虚拟+仅 ScrollX 时在 List 外常驻、
// 不随 List 纵向滚动，并以「视口宽裁切外框 + 内容宽内层 Row（max(List 视口宽,
// 内容流宽)）」承载回调（借 List.ScrollWith 随行横移），因此 Width(Fill) /
// Justify(SpaceBetween) / Justify(End) 等以内容宽为基准（与非虚拟一致），
// 未滚动时右侧内容被外框裁切、MaxX 时落在视口右缘（RTL 同理）。固定 Summary
// 仍 defer。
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
// 最大高度（裸 DIP，常用 `c.Theme().Space(n)` 换算），超出后滚动；只约束
// 表格主体高度，表头静态。启用行多选（TableSelection / TableSelectionOf）也
// 进入虚拟路径：只构建可见行，行首复选框、整行点击（Cmd/Shift 切换）、选中/
// hover 底色与普通多选一致；选择集仍是调用方 Set，按完整 rows 的原始行下标
// （或 TableOf Key）记录，行滚出可见区后选中保留；表头全选/半选/取消仍基于
// 完整 rows（有过滤时为全部过滤命中集，非仅当前可见行）。排序/筛选/分页/
// 空态/TableRender/Ellipsis 与 LTR/RTL（构建期与运行时 SetDirection）沿用现有
// 虚拟列表行语义。
//
// 虚拟模式用 MyGo 1.0 原生 ui.List 实现。虚拟滚动可单独搭配 TableScrollXDIP
// （不配任何 Fixed）：仍只构建可见行、只约束主体高度，并接入 TableScrollXDIP
// 的内容宽模型——List.RowWidth 设内容流宽（列区 + 选择列 + 展开列），表头与
// TableSummary 经 List.ScrollWith 随行横滚，横向滚轮/Shift 滚轮可滚、超过 MaxX
// 夹住；无固定列/固定阴影/Sticky。表头（排序/筛选/全选）的 Tab 焦点用当前可见
// 行同列格代理 ScrollIntoView 横向 reveal，行内控件由 List 原生 revealX/reveal
// 处理；排序/筛选/分页/空态/TableRender/Ellipsis/多选/RTL 沿用虚拟行能力。
//
// 虚拟滚动与任一合法 TableColumn.Fixed 同用（含同时传 ScrollX）仍忽略固定与
// ScrollX、回退旧虚拟路径（不 panic；虚拟固定列因 MyGo 无公开 pin API 仍 defer）。
// TableExpandable 与 TableVirtualHeightDIP 同用保留现有树形虚拟行构建，与仅
// ScrollX 同用也支持（展开列计入内容流）；树形+虚拟+Fixed 仍回退。固定 Summary、
// 嵌套纵向滚动中的固定列仍 defer。
func TableVirtualHeightDIP(dip float32) TableOption {
	return func(c *tableConfig) { c.virtualH = dip }
}

// TableScrollXDIP 横向滚动的内容区目标宽度（裸 DIP，主题 DIP 数值；<=0、
// NaN 或 +Inf 视为未传，回到旧布局）。树形 TableExpandable 支持本选项与固定列
// （展开列另计，见下）。LTR 与 RTL（构建期或运行时 SetDirection）都生效；
// RTL 下非虚拟 TrackScroll 的 X / 虚拟 List.ScrollX 的偏移均是从逻辑起点
// （物理右侧）算起的量，X 增大时内容向右移动（逻辑起点侧列从右侧滚出，逻辑
// 终点侧列从左侧进入）。
//
// 非虚拟表：单独传本选项或配合 Fixed 启用内容宽模型与单个横向滚动容器；
// 虚拟表（TableVirtualHeightDIP>0）：
//   - 不配任何 Fixed 时支持「虚拟 + 仅 ScrollX 横向滚动」：仍走 ui.List 只构建
//     可见行，List.RowWidth 设内容流宽（列区 + 选择列 + 展开列），表头与可选
//     TableSummary 经 List.ScrollWith 随行横滚（表头自身 Overflow(Clip)）。
//     横向滚轮/Shift 滚轮滚动，超过 MaxX 夹住；无固定列/固定阴影/Sticky。
//     列宽模型与下方相同（显式 Width 保留、0 宽列分内容宽剩余、默认最小宽
//     t.Space(30)）；表头（排序/筛选/全选）Tab 焦点借可见行同列格代理
//     ScrollIntoView 让 List 横向 reveal，行内 checkbox/展开/TableRender 后代
//     由 List 原生 revealX/reveal 露出。空态仍按视口居中。
//   - 与任一合法 Fixed（含 Fixed + ScrollX + 虚拟）同用时仍忽略固定与 ScrollX，
//     回退旧虚拟路径（无横向滚动、不 panic；固定列 pin API 未公开，虚拟固定列
//     仍 defer）。
//
// 单独传 TableScrollXDIP（不配 Fixed）也会建立横向内容宽模型：表格内容
// 至少为 dip 宽，超出视口时横向可滚（非虚拟表容器边缘按滚动位置显示轻阴影；
// 虚拟+仅 ScrollX 无固定列阴影），空态仍按视口居中；不是仅搭建而无行为的空底座。
//
// 传了任一合法 Fixed 或合法 TableScrollXDIP 时（非虚拟 fixedMode，或虚拟+仅
// ScrollX 的 contentWidthMode），列宽模型变为：
// 显式 Width > 0 的列保持该宽；Width <= 0 的列不再 Grow 填视口，而是获得
// 确定的内容宽。默认单列最小宽为 t.Space(30)（标准密度约 120 DIP，随主题
// 密度缩放）。列区内容宽 contentW := max(dip, sumExplicit + zeroCount*默认最小宽)；
// 当 dip > 0 且有 0 宽列时，0 宽列平分 max(dip, sumExplicit+zeroCount*默认最小宽) - sumExplicit
// 的剩余宽（不低于默认最小宽，必要时 contentW 提升为 sumExplicit +
// zeroCount*默认最小宽）；没有 0 宽列时 contentW = max(dip, sumExplicit)
// （可保留逻辑终点侧空白底，LTR 右 / RTL 左）。表头与正文每格使用同一确定
// 宽度（不再 Grow）；
// 未传 Fixed/TableScrollXDIP 的旧表保持原 Grow 算法与旧像素。启用行多选时
// 选择列（宽 t.Space(8)）计入可滚动内容总宽；树形 TableExpandable 的展开列
// （宽 t.Space(8)）同样计入行/内容总宽；dip 仍只约束列区域。有任一起点固定列
// 时展开列随起点固定，仅终点固定或仅本选项时展开列随内容滚。
//
// 上述列宽模型对虚拟+仅 ScrollX 同样适用；其横向可滚量 = 内容流宽 - List
// 视口宽（RowWidth 只设下限：内容不足视口时按视口宽铺满且不横滚）。
//
// 以下固定列 Sticky/阴影/固定区焦点补偿仅适用于非虚拟 fixedMode；虚拟+仅
// ScrollX 无固定列。起点/终点固定区总宽由各自列宽累加：起点固定（TableFixedLeft，含随起点
// 固定的选择列与树形展开列）贴视口逻辑起点（LTR 左 / RTL 右），终点固定
// （TableFixedRight）贴视口逻辑终点（LTR 右 / RTL 左），中间列滚动。若两侧
// 固定总宽接近或超过视口宽，固定格仍按各自偏移贴边显示、不会 panic，但可能相互覆盖或压住中间列，此挤压情形
// 不承诺与 antd 完全一致（应避免把超过视口的列全部设为固定）。固定格不
// 新增 Tab 停靠或读屏节点；固定列模式下焦点进入非固定列先由 MyGo 自动滚入
// 视口，再由本控件按固定列之间的可见带（RTL 下为
// [endTotal, 视口宽-startTotal]）补偿横向偏移（见 Table 的焦点说明）；
// 筛选浮层走 overlay 不被横向 scroller 裁切。Empty（含筛选后空态）渲染在
// 横向 scroller 之外，始终按视口宽居中。
func TableScrollXDIP(dip float32) TableOption {
	return func(c *tableConfig) {
		if dip > 0 && !math.IsInf(float64(dip), 1) {
			c.scrollX = dip
		} else {
			c.scrollX = 0
		}
	}
}

// TableSelection 启用行多选（antd rowSelection），选中集为调用方持有的
// `*ui.Set[int]`（`ui.NewSet[int]()` 创建），按行下标记录：普通单击替换选择
// （只选中该行），Cmd / Shift + 单击切换该行。与 TableSelectionOf 同传时以
// 后者为准。与 TableVirtualHeightDIP 同用时只构建可见行，选中仍按原始行下标
// 保存在 Set 中，纵向与虚拟横向滚动都不丢；表头全选/半选基于完整 rows（过滤
// 时为命中集）：
//
//	chosen := ui.NewSet[int]()
//	ant.Table(cols, rows, ant.TableSelection(chosen))
func TableSelection(sel *ui.Set[int]) TableOption {
	return func(c *tableConfig) { c.selection = sel }
}

// TableSelectionOf 启用行多选，选中集为 `*ui.Set[string]`，以行 Key 标识
// （antd rowSelection + rowKey 语义）：数据行数变化时选中集不会错位。
// **仅限 TableOf**（由它注入每行的 Key）；误配到 Table 时构建期 panic。
// 与 TableSelection 同传时以本选项为准（TableSelection 被忽略）。与
// TableVirtualHeightDIP 同用时同样只构建可见行；Key 稳定，纵向/虚拟横向滚动、
// 过滤/排序/分页不丢已选，外部 Set 跨滚动保留。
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
// 随根分页（排序不会重置当前页或把后代拆到下一页）。与 TableColumn.Fixed /
// TableScrollXDIP 同用也支持固定列/横向滚动（固定列仅非虚拟表；与
// TableVirtualHeightDIP>0 同用时：仅 ScrollX 无 Fixed 支持虚拟横向滚动，展开
// 列宽计入内容流并随行横滚；含任一 Fixed 仍回退旧树形虚拟路径）：有任一起点
// 固定列时展开列随逻辑起点固定（逻辑顺序：选择列 → 展开列 → 起点固定数据列），
// 表头占位格与正文展开格使用不透明底并跟整行 hover/选中；仅终点固定列或仅
// ScrollX 时展开列随内容滚动。展开箭头在非固定展开列内获得焦点时走固定区
// 焦点补偿（虚拟+仅 ScrollX 时由 List 原生 reveal 处理）。树缩进仍在首数据
// 列内。RTL（构建期/运行时 SetDirection）完整支持，列序与展开列由 Row 反排镜像。
func TableExpandable(children func(row int) []int, expanded *ui.Set[int]) TableOption {
	return func(c *tableConfig) { c.expand = children; c.expandSet = expanded }
}

// Table 数据表格（antd Table）。rows 为字符串单元格（行为主序）。
// 与原生 ui.Table 的差异：原生是 List 虚拟化 + cell 回调构建（ui.Table(items,
// key, columns, cell)），ant.Table 直接接收字符串二维切片并自绘 antd 样式；
// 列定义 TableColumn 比 ui.TableColumn 多 Comparator（排序），暂无 MinWidth /
// MaxWidth；Fixed 固定列自 v2 阶段 A 起支持（见下）；需要数十万行虚拟化时用
// TableVirtualHeightDIP（内部走原生 ui.List）或原生 ui.Table。
// 列筛选：Filters 非空的列在表头显示漏斗按钮。筛选在行序派生阶段先于排序与
// 分页执行（列内选中值 OR、列间 AND），分页总数 / 空态随之更新。面板草稿只有
// 「确定」才应用并调用 OnFilterChange，且把当前页归 1；「重置」只清空草稿；
// Esc / 点击外部取消草稿、不改结果并把焦点还给漏斗。未传 FilteredValues 时
// 由控件内部信号保存已应用值；传了则由应用读取它，并在 OnFilterChange 中更新
// 其读取的信号（函数内读取信号即可驱动刷新，无需重建 Table）。默认列筛选为
// 多选复选（RoleCheckBox，点击切换、可提交多值）；列 FilterSingle=true（对应
// antd filterMultiple=false，仅 len(Filters)>0 生效）时该列面板为单选 RoleRadio
// （RadioGroup 容器带筛选按钮同名朗读名、不新增 Tab 停靠）：点击未选项把草稿
// 替换为 [value]，点击已选项保持不变（不反选），Space/Enter 同义；Reset 清空
// 草稿；确定提交 0/1 个值，OnFilterChange values 长度 ≤1 且按 Filters 声明顺序。
// 过滤语义仍为列内 OR、列间 AND；受控 FilteredValues 返回多值时单选列统一规范化
// 取 Filters 声明顺序首个（无声明命中则取输入顺序首个未匹配值），过滤求值、
// 面板初值/勾选与提交一致；漏斗激活态仍按已应用值 len>0。混合列各自独立。
// TableExpandable 下逐层求值：自身及全部祖先都命中的行才保留，失败的父行连同
// 子树丢弃；分页
// 按过滤后的顶层行计。列 FilterSearch=true（对应 antd column.filterSearch，
// 仅 len(Filters)>0 生效）时面板顶部显示搜索框：输入只过滤面板可见选项，不改
// 草稿/过滤结果、不触发 OnFilterChange；默认按 Label（空回退 Value）做忽略
// 大小写子串匹配，FilterSearchFn 可自定义（去首尾空白后的查询作为 input，空
// 查询不调用）；无匹配显示 Locale.NoMatches；已选隐藏项仍保留并随确定提交；
// 关闭/重开清空查询，Reset 同时清空查询与草稿；键盘/焦点/Tab 语义见
// TableColumn.FilterSearch。列 FilterMode=TableFilterModeTree 且 len(Filters)>0、
// !FilterSingle、!FilterSearch 时按 Filters/Children 渲染受限树形多选筛选：
// 先序前展、空 Value 纯分组、父选全子树、半选回推、顶部 SelectAll 三态全选、
// 草稿/受控/确定提交完整树值集（未知尾值保留），仅 OnFilter 管线/列内 OR 列间
// AND 不变；详细值域、重复值、未知值与键盘/焦点/无障碍边界见 TableColumn.FilterMode。
// TableColumn 的新字段都追加在尾部，未键名字面量按
// 新字段数补零值。Ellipsis 仅作用于默认文本正文（单行省略，表头与 TableRender 自绘
// 内容不裁剪）。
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
// 固定列（阶段 A/B1/C1，仅非虚拟表；树形 TableExpandable 已支持）：传 TableColumn.Fixed
// （TableFixedLeft / TableFixedRight）时启用横向内容宽模型与单个横向滚动容器；
// 非虚拟表仅传 TableScrollXDIP 也启用同一内容宽模型/横向容器（无固定列），表头、
// 正文与 TableSummary 共用同一横向偏移。虚拟表仅传 TableScrollXDIP 走下方
// “虚拟滚动+仅 ScrollX”路径（无固定列/固定阴影）。
// 方向是逻辑语义：TableFixedLeft 固定在逻辑起点（LTR 左 / RTL 右），
// TableFixedRight 固定在逻辑终点（LTR 右 / RTL 左），中间列横向滚动；固定列
// 只听合法 left/right（其余字符串按不固定）。LTR 与 RTL 构建期都生效，运行时
// SetDirection 切向也无需重建：固定列用逻辑 Sticky inset（InsetStart /
// InsetEnd），RTL 下每行（表头/正文/汇总）按 Row 反排（首列视觉最靠右），选择
// 列随起点固定（表头全选 + 行复选框，宽 t.Space(8)，位于逻辑偏移 0），RTL 下
// 即视觉最右；仅有终点固定列时不改选择列（随内容滚动）。TrackScroll 的 X 是
// 逻辑量（从起点算，RTL 起点在物理右侧），切换方向时自动归 0 / 重算 MaxX；
// 列偏移仍按列序累加（起点含选择列宽、终点从末尾向前），命中、排序、筛选
// （浮层不被裁切、确认/清除/回焦）、分页、Ellipsis 与选择都跟随当前方向。
// 树形展开列（antd tree data 的行首展开列，宽 t.Space(8)）：有任一起点固定列
// 时展开列随起点固定，逻辑顺序在选择列之后、起点固定数据列之前（无多选时
// 偏移 0，有多选时偏移 t.Space(8)）；数据首列起点偏移累加展开列宽，固定区
// 总宽/行内容宽/横滚容量及焦点可见带均包含展开列。表头展开占位格与正文展开
// 格使用不透明主题底色（表头 internal.FillAlter(t)，正文 Palette.Surface，
// GroupHover FillAlter 与选中行 SelectionBg/BgHoverColor），并与整行等高；
// 展开箭头仍在展开格内。仅有终点固定列或仅 TableScrollXDIP 时展开列不
// Sticky、随内容滚，非固定展开格内的 toggle 获得焦点时走固定区焦点补偿。
// RTL 下选择列/展开列映射到逻辑起点（物理右侧，选择列最右、展开列其次），
// 展开列与数据列的固定/滚动/阴影/焦点补偿同上述逻辑语义。树缩进仍在首数据
// 列内（TableRender 首列同样在内容前加缩进）；展开/收起、排序/筛选/分页/
// 空态与选择语义不变；TableSummary 仍随内容横滚且不改列几何（固定 Summary
// 仍 defer）。
// 固定行头/正文格使用不透明主题底色（表头 internal.FillAlter(t)，正文
// Palette.Surface，叠行 hover/选中/已排序列的既有优先级与过渡动画），
// 边缘阴影由控件自绘、按横向滚动位置仅在可滚方向显示（端点隐藏）：起点阴影
// 于 X>0.5 时从起点固定区内侧铺向滚动内容（LTR 左固定右缘向右 / RTL 右固定
// 左缘向左），终点阴影于 MaxX-X>0.5 时从终点固定区内侧铺向滚动内容（LTR 右
// 固定左缘向左 / RTL 左固定右缘向右）；颜色取 internal.SplitColor、宽
// t.Space(7)，每帧读取当前方向映射物理边与渐变方向，纯绘制，不新增 Tab 停靠
// 或读屏节点。TableSummary 随内容滚动不 sticky；Empty（含筛选动态空态）在
// 横向滚动容器之外按视口宽居中。焦点横向补偿：MyGo 的 ScrollIntoView / 焦点 reveal 只按 scroller
// 视口算 dx、不扣 Sticky 覆盖区，所以 fixedMode 下以下非固定列焦点入口在
// 获得焦点后（同帧 MyGo 滚入之后）再帧末按该格 Bounds 与可见带
// （LTR [fixedStartTotal, 视口宽-fixedEndTotal]，RTL
// [fixedEndTotal, 视口宽-fixedStartTotal]）做一次横向 ScrollTo，预留主题
// FocusRingWidth/FocusRingOffset 焦点环与少量主题间距；RTL 下 ScrollTo 调用
// 仍传逻辑 X（maxX-物理目标）。入口包括可排序表头按钮、表头筛选漏斗（含
// 面板关闭回焦）、无起点固定而仅有终点固定时随内容滚的选择 checkbox、非固定
// 展开列内的树形展开/收起 toggle（按整格补偿；固定展开列自身不补偿），以及
// TableRender 自绘格内任意可聚焦后代（FocusWithin 响应式触发，按整格补偿）。
// 不新增 Tab 停靠/读屏节点，不改 Sticky，未传 Fixed/TableScrollXDIP 的旧路径
// 不注册任何焦点回调；Tab/Shift+Tab 在固定列间来回时焦点格完整落在固定列
// 之间的可见带内（逻辑起点缘的列名开头与焦点环可见）。显式
// Width 不变，Width <= 0 的列获得确定内容宽（默认最小 t.Space(30)）而不
// Grow，表头/正文每格同宽；TableScrollXDIP 可单独使用（内容宽 + 横向滚动，
// 不依赖 Fixed）。内容宽不超过视口时不出现横向滚动、不显示阴影，表头/行底
// 仍铺满视口，固定列就位、视觉等同普通列。未传 Fixed 且未传 TableScrollXDIP
// 时旧布局/像素完全不变。
//
// 虚拟滚动（TableVirtualHeightDIP>0，独立于 fixedMode）：只约束表格主体高度，
// 用原生 ui.List 只构建可见行；支持 TableSelection / TableSelectionOf 多选：
// 行首 checkbox（Role/ARIA/Tab）、整行点击替换、Cmd/Shift 切换、选中/悬停底色
// 与普通多选一致；选中集由调用方 Set 按原始行下标/TableOf Key 保存，行滚出
// 可见区后选中仍在 Set；表头全选/半选/取消仍基于完整 rows（有过滤时为全部
// 过滤命中集，非仅当前可见行）。排序/筛选/分页/空态/TableRender/Ellipsis 与
// RTL（构建期/运行时 SetDirection）沿用现有虚拟列表行语义。
//
// 虚拟 + 仅 TableScrollXDIP（不配任何 Fixed）：仍只构建可见行，另接入内容宽
// 模型——List.RowWidth 设内容流宽（列区 + 选择列 + 展开列），表头/可选 Summary
// 经 List.ScrollWith 随行横滚；横向滚轮/Shift 滚轮可滚、超过 MaxX 夹住，无固定
// 列/固定阴影/Sticky。表头（排序/筛选/全选）的 Tab 焦点用当前可见行同列格代理
// ScrollIntoView 触发 List 的横向 reveal；行列内控件由 List 原生 reveal 露出。
// 列宽模型/排序/筛选/分页/空态/TableRender/Ellipsis/多选/展开/RTL 均沿用。
// 虚拟高度与任一合法 Fixed 同用（含同时 ScrollX）仍回退旧虚拟路径（虚拟固定列
// defer）；TableExpandable 与 virtual 同用保留现有树形虚拟行构建；固定 Summary、
// 嵌套纵向滚动固定列 defer。
//
// 边界：TableVirtualHeightDIP > 0 与任一合法 Fixed 同用（含同时 ScrollX）时仍
// 回退旧虚拟路径（不启用固定/横向滚动、不 panic；RTL 下同样回退；虚拟固定列
// 仍 defer）；仅 ScrollX（无 Fixed）的虚拟横向滚动已支持。TableExpandable 已不再
// 回退：非虚拟树形固定列/展开列/横向滚动由上述模型支持（RTL 树形同样支持）；树形+
// 虚拟+仅 ScrollX 走虚拟横向滚动，树形+虚拟+Fixed 仍回退旧路径。起点/终点
// 固定区总宽接近或超过视口时固定格仍按各自偏移贴边、不 panic，但可能相互
// 覆盖或压住中间列，不承诺与 antd 的挤压表现一致。焦点补偿的边界：
// TableRender 只按整格补偿，格宽超过可见带时只对齐逻辑起点缘（LTR 左 /
// RTL 右），不保证格内靠逻辑终点侧的控件完全可见；格紧贴固定区且横向已到
// 0 / MaxX 端点时无法再让出间距，焦点环外扩的几像素仍可能被固定格压住；
// 格宽占满可见带（无余量）时同理，只保证整个格 Bounds 落在带内（列名开头
// 可见），焦点环外侧可能被压住。格宽小于
// 可见带且横向仍在可滚范围内时，会连同焦点环完整露出。只在焦点事件/响应式
// 焦点变化时补偿，不拦截用户手动横向滚动或未进入焦点的内容；TableSummary
// 由回调自绘、拿不到子元素句柄，其中的可聚焦控件不参与该补偿（只走 MyGo 的
// 视口 reveal）。
// 固定列阴影与粘性依赖 MyGo 的 Sticky + Overflow(ScrollX)，不支持嵌套纵向
// 滚动（虚拟路径）中的固定列；TableSummary 固定层、虚拟行固定、虚拟高度+
// Fixed（含树形+虚拟+Fixed）均未实现（仍延后）。树形展开列随起点固定已在本轮
// （C1）支持，不再延后。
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
	// 列筛选状态：仅 Filters 非空的列需要（无筛选时完全不建信号 / 不读筛选
	// 函数，旧表零额外开销）。受控列以 FilteredValues 为准，非受控列用内部
	// 信号保存已应用值。open 信号按列保存，供表头漏斗与 PopoverBase 共用。
	filterConfigured := false
	for i := range columns {
		if len(columns[i].Filters) > 0 {
			filterConfigured = true
			break
		}
	}
	var filterSignals []*ui.Signal[[]string]
	var filterOpen []*ui.Signal[bool]
	if filterConfigured {
		filterSignals = make([]*ui.Signal[[]string], len(columns))
		filterOpen = make([]*ui.Signal[bool], len(columns))
		for i := range columns {
			if len(columns[i].Filters) > 0 {
				filterSignals[i] = ui.NewSignalFunc([]string(nil), slices.Equal)
				filterOpen[i] = ui.NewSignal(false)
			}
		}
	}
	// appliedFilter 读取某列当前已应用的筛选值；在 memo / 绑定里调用时，
	// 内部信号或受控 FilteredValues 内部的信号读取都会被订阅。
	appliedFilter := func(colIdx int) []string {
		var vals []string
		if columns[colIdx].FilteredValues != nil {
			vals = columns[colIdx].FilteredValues()
		} else if filterSignals == nil || filterSignals[colIdx] == nil {
			return nil
		} else {
			vals = filterSignals[colIdx].Get()
		}
		if tableFilterIsSingle(columns[colIdx]) || tableFilterIsTree(columns[colIdx]) {
			// 单选列把受控多值统一折算为单值；树形列把值/受控父键归一为完整
			// 树值集（先序、父键展开、未知尾值保留）。过滤求值、面板初值/
			// 勾选、提交与 OnFilterChange 都以这里的结果为准。
			return tableNormalizeFilterValues(columns[colIdx], vals)
		}
		return vals
	}
	// 行多选（TableSelection / TableSelectionOf）：选择列 + 行点击共用同一套选择集操作。
	multi := cfg.selection != nil || cfg.keySel != nil
	frame := style.Palette.Border
	if cfg.bordered {
		frame = internal.BorderSecondary(t)
	}
	// 固定列（阶段 A/B1/C1，见 Table godoc）：仅非虚拟表；非虚拟表传任一合法
	// Fixed 或 TableScrollXDIP 触发 fixedMode 内容宽模型；虚拟+仅 ScrollX（无
	// Fixed）走 contentWidthMode（无固定列/Sticky/阴影）；virtualH>0 且含任一
	// Fixed 仍回退旧虚拟路径。树形 TableExpandable 已纳入固定/横向内容宽模型
	//（展开列随起点固定或随内容滚）。RTL（构建期与运行时 Direction 切换）由
	// MyGo 的逻辑 Sticky / Row 重排 / TrackScroll 方向语义原生支持。
	hasFixed, hasStartFixed := false, false
	for i := range columns {
		switch columns[i].Fixed {
		case TableFixedLeft:
			hasFixed, hasStartFixed = true, true
		case TableFixedRight:
			hasFixed = true
		}
	}
	fixedMode := (hasFixed || cfg.scrollX > 0) && cfg.virtualH <= 0
	// virtualScrollX：虚拟行 + 仅 TableScrollXDIP（无任何 Fixed）。此时仍走
	// 虚拟 ui.List，但借用其 RowWidth/ScrollWith 实现横向滚动；Fixed 存在时
	// （即使同时传了 ScrollX）继续回退旧虚拟路径（固定列仍 defer）。
	virtualScrollX := cfg.virtualH > 0 && !hasFixed && cfg.scrollX > 0
	// contentWidthMode：所有横向内容宽模型（非虚拟 Fixed/ScrollX，以及本轮
	// 虚拟+仅 ScrollX）。固定列相关的偏移/Sticky/阴影仍只在 fixedMode 下建。
	contentWidthMode := fixedMode || virtualScrollX
	selW := float32(0)
	if multi {
		selW = t.Space(8)
	}
	// 树形展开列宽（与旧树形路径的 t.Space(8) 一致）：内容不足视口时参与
	// 行/内容列宽；仅 hasStartFixed 时随逻辑起点 Sticky。
	expW := float32(0)
	if cfg.expand != nil {
		expW = t.Space(8)
	}
	var (
		fixedColW       []float32 // contentWidthMode 下每列确定宽度
		fixedStartOff   []float32 // fixedMode 下起点固定列的 Sticky InsetStart；-1 未固定
		fixedEndOff     []float32 // 同上，Sticky InsetEnd
		fixedStartTotal float32   // 起点固定区总宽（含随起点固定的选择列/展开列）
		fixedEndTotal   float32   // 终点固定区总宽
		fixedContentW   float32   // 列区内容宽（不含选择列/展开列）
		fixedFlowW      float32   // 内容容器 / 行宽（列区 + 选择列 + 展开列）
		selFixed        bool      // 选择列随起点固定
		expFixed        bool      // 树形展开列随起点固定
		expStartOff     float32   // 起点固定时展开列的 Sticky InsetStart
		fixedScroll     *ui.ScrollState
		shadowStartOn   bool // 起点阴影（X>0：有被起点固定区盖住的内容）
		shadowEndOn     bool // 终点阴影（MaxX-X>0：还有内容可向终点方向滚）
	)
	if contentWidthMode {
		fixedScroll = ui.NewScrollState()
		fixedColW = make([]float32, len(columns))
		fixedStartOff = make([]float32, len(columns))
		fixedEndOff = make([]float32, len(columns))
		for i := range columns {
			fixedStartOff[i] = -1
			fixedEndOff[i] = -1
		}
		// 默认单列最小宽（主题单位；标准密度约 120 DIP，随密度缩放）。
		defaultMin := t.Space(30)
		var sumExplicit float32
		zeroCount := 0
		for i := range columns {
			if columns[i].Width > 0 {
				sumExplicit += columns[i].Width
			} else {
				zeroCount++
			}
		}
		fixedContentW = max(cfg.scrollX, sumExplicit+float32(zeroCount)*defaultMin)
		if zeroCount > 0 {
			share := (fixedContentW - sumExplicit) / float32(zeroCount)
			if share < defaultMin {
				share = defaultMin
				fixedContentW = sumExplicit + float32(zeroCount)*defaultMin
			}
			for i := range columns {
				if columns[i].Width > 0 {
					fixedColW[i] = columns[i].Width
				} else {
					fixedColW[i] = share
				}
			}
		} else {
			for i := range columns {
				fixedColW[i] = columns[i].Width
			}
		}
		// 起点固定（TableFixedLeft）：有任一起点固定列时，逻辑起点侧依次为
		// 选择列（若启用，偏移 0）→ 树形展开列（若启用）→ 起点固定数据列，
		// 按列序累加；LTR 在左、RTL 在右（RTL 视觉列序由 Row 反排，选择列
		// 最右、展开列其次，数据首列仍最靠近选择/展开列，所以累加对两种
		// 方向都成立）。没有起点固定列时选择列/展开列都随内容滚。
		cur := float32(0)
		if multi && hasStartFixed {
			selFixed = true
			cur = selW
		}
		if cfg.expand != nil && hasStartFixed {
			expFixed = true
			expStartOff = cur
			cur += expW
		}
		for i := range columns {
			if columns[i].Fixed == TableFixedLeft {
				fixedStartOff[i] = cur
				cur += fixedColW[i]
			}
		}
		fixedStartTotal = cur
		// 终点固定（TableFixedRight）：从最后一列向前累加，Sticky InsetEnd
		// 偏移从 0 起（LTR 在右、RTL 在左）。
		cur = 0
		for i := len(columns) - 1; i >= 0; i-- {
			if columns[i].Fixed == TableFixedRight {
				fixedEndOff[i] = cur
				cur += fixedColW[i]
			}
		}
		fixedEndTotal = cur
		fixedFlowW = fixedContentW + selW + expW
	}
	// 固定列焦点横向补偿（仅 fixedMode；AfterFrame 在下方 scroller 建好后挂上）：
	// MyGo 的焦点 reveal（ScrollIntoView / Tab 自动滚入）只按 scroller 视口算
	// dx，不扣除 Sticky 固定列的覆盖区，导致中间列焦点落入固定列下面。这里
	// 在非固定列的可聚焦元素获得焦点时记下它（或所在格），帧末按实际 Bounds
	// 与可见带（LTR [fixedStartTotal, 视口宽-fixedEndTotal]；RTL
	// [fixedEndTotal, 视口宽-fixedStartTotal]）再补偿一次横向 ScrollTo。
	// 不新增 Tab 停靠/读屏节点，不动 Sticky 与旧路径（fixedMode 为 false 时
	// 所有注册都是空操作）。
	var fixedScRef, fixedContentRef ui.Element
	var fixedRevealPending ui.Element
	revealFocus := func(target ui.Element) {
		if !fixedMode || !target.Valid() {
			return
		}
		fixedRevealPending = target
	}
	// revealOnFocus 挂到已知可聚焦入口（排序表头按钮、表头筛选漏斗、无起点
	// 固定而只有终点固定时随内容滚的选择 checkbox）；target 是希望整格可见的
	// 表头格/按钮。除 OnFocus 外另用 FocusWithin 响应式 Effect 订阅当前方向：
	// 运行时 SetDirection 把焦点格镜像到另一侧后，无需等到下一次 Tab 就按新
	// 可见带重新补偿，避免已聚焦的普通列被固定列盖住。
	revealOnFocus := func(el, target ui.Element) {
		if !fixedMode || !el.Valid() || !target.Valid() {
			return
		}
		el.OnFocus(func(in bool) {
			if in {
				revealFocus(target)
			}
		})
		ui.Effect(func() {
			_ = ui.Current().Direction()
			if el.FocusWithin() {
				revealFocus(target)
			}
		})
	}
	// revealOnFocusWithin 用于任意自绘 TableRender 格：焦点进入格内任意可聚焦
	// 后代（调用方自己的按钮/链接/输入等）时补偿整格可见。FocusWithin 是响应
	// 式读取，只在焦点进出该格时重跑，不是每帧轮询；格宽不超过可见带时整格内
	// 的焦点元素自然完整可见（格比可见带更宽时只对齐逻辑起点缘，见 AfterFrame）。
	revealOnFocusWithin := func(el ui.Element) {
		if !fixedMode || !el.Valid() {
			return
		}
		ui.Effect(func() {
			_ = ui.Current().Direction()
			if el.FocusWithin() {
				revealFocus(el)
			}
		})
	}

	// 虚拟横向滚动（仅 ScrollX）专用的表头焦点可见性：header 是 List 的
	// 兄弟节点，Tab 进入其内部 Sortable 表头/筛选漏斗时 MyGo 不会把 List 的
	// 横滚一起 reveal；用当前可见行的同列格作代理 ScrollIntoView（List 自带
	// revealX 会横向滚到该列），再靠 ScrollWith 带 header。表头自身不加 Tab
	// 停靠、不改 selection。行列内控件（checkbox/展开/TableRender 后代）仍由
	// List 原生 revealX/reveal 自动处理。
	var (
		virtualScrollHeader ui.Element
		virtualScrollList   ui.Element
		virtualRowProbes    []tableVirtualRowProbe
		virtualRowProbeNext int
	)
	virtualCellProxy := func(sel bool, col int) ui.Element {
		lb := virtualScrollList.Bounds()
		if lb.W <= 0 || lb.H <= 0 {
			return ui.Element{}
		}
		pick := func(p tableVirtualRowProbe) ui.Element {
			if sel {
				return p.sel
			}
			if col >= 0 && col < len(p.cells) {
				return p.cells[col]
			}
			return ui.Element{}
		}
		// 优先选完整落在 List 垂直视口内的行格，避免仅为了横向 reveal 而
		// 顺带把半截行纵向滚动；没有完整行时才接受与视口相交的行。
		for pass := 0; pass < 2; pass++ {
			for _, p := range virtualRowProbes {
				el := pick(p)
				if !el.Valid() {
					continue
				}
				b := el.Bounds()
				if b.W <= 0 || b.H <= 0 {
					continue
				}
				if pass == 0 {
					if b.Y < lb.Y-0.5 || b.Y+b.H > lb.Y+lb.H+0.5 {
						continue
					}
				} else if b.Y+b.H <= lb.Y || b.Y >= lb.Y+lb.H {
					continue
				}
				return el
			}
		}
		return ui.Element{}
	}
	revealHeaderOnFocus := func(el ui.Element, col int) {
		if !virtualScrollX || !el.Valid() {
			return
		}
		reveal := func() {
			if proxy := virtualCellProxy(col < 0, col); proxy.Valid() {
				proxy.ScrollIntoView(ui.ScrollIntoViewOptions{})
			}
		}
		el.OnFocus(func(in bool) {
			if in {
				reveal()
			}
		})
		// 运行时 SetDirection 后焦点仍在表头时按新方向重新露出（Effect 只在
		// 方向信号或 FocusWithin 变化时重跑，不做每帧轮询）。
		ui.Effect(func() {
			_ = ui.Current().Direction()
			if el.FocusWithin() {
				reveal()
			}
		})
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
	var expandLines []*tableExpandLines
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
		expandLines = make([]*tableExpandLines, len(rows))
		for i := range rows {
			if hasChild[i] {
				idx := i
				expandLines[i] = &tableExpandLines{
					before: ui.AnimateTo(func() float32 {
						if expandSet.Has(idx) {
							return 0
						}
						return -180
					}, tableExpandArrowMotion),
					after: ui.AnimateTo(func() float32 {
						if expandSet.Has(idx) {
							return 90
						}
						return 0
					}, tableExpandArrowMotion),
				}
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
	// 有筛选时先按「列内 OR、列间 AND」过滤（树形要求自身及祖先全部命中），
	// 再在命中的行上排序；filter → sort → 树形/分页的顺序由该 memo 与下方
	// 可见行 / 分页派生共同保证。
	order := ui.NewMemoFunc(func() []int {
		so := sortOrder.Get()
		if !filterConfigured {
			if cfg.expand != nil {
				return sortTreeIndexes(columns, rows, so, expandParent)
			}
			return sortIndexes(columns, rows, so)
		}
		keep := tableFilterKeep(columns, rows, expandParent, appliedFilter)
		if cfg.expand != nil {
			return sortTreeIndexesKept(columns, rows, so, expandParent, keep)
		}
		return sortIndexesKept(columns, rows, so, keep)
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
	pageCountStatic := 1
	if cfg.pageSize > 0 {
		total := len(rows)
		if cfg.expand != nil {
			total = rootCount
		}
		pageCountStatic = (total + cfg.pageSize - 1) / cfg.pageSize
		if pageCountStatic < 1 {
			pageCountStatic = 1
		}
	}
	// filteredTotal 是过滤后的分页总行数：平面表为命中行数，树形表为命中的
	// 顶层行数（与既有「按顶层行分页」一致）。无筛选时不会被读取。
	filteredTotal := func() int {
		ord := order.Get()
		if cfg.expand == nil {
			return len(ord)
		}
		n := 0
		for _, idx := range ord {
			if expandParent[idx] < 0 {
				n++
			}
		}
		return n
	}
	// pageCountNow 无筛选时返回静态值；有筛选时由过滤后的总行数响应式推导。
	pageCountNow := func() int {
		if !filterConfigured || cfg.pageSize <= 0 {
			return pageCountStatic
		}
		total := filteredTotal()
		n := (total + cfg.pageSize - 1) / cfg.pageSize
		if n < 1 {
			n = 1
		}
		return n
	}
	// effPage 把页码钳在 [1, pageCountNow()]；只读，不写回调用方信号。
	effPage := func() int {
		p := page.Get()
		if p < 1 {
			return 1
		}
		if pc := pageCountNow(); p > pc {
			return pc
		}
		return p
	}
	// commitFilter 在用户确认草稿时应用一列的筛选值：只在实际变化时写内部
	// 状态 / 回调，并把当前页归 1。受控列不写内部状态；受控但没有回调时无法
	// 应用，直接忽略。values 会按 Filters 顺序规范化并复制后交给回调。
	commitFilter := func(ci int, values []string) {
		col := columns[ci]
		next := tableNormalizeFilterValues(col, values)
		prev := tableNormalizeFilterValues(col, appliedFilter(ci))
		if slices.Equal(next, prev) {
			return
		}
		if col.FilteredValues != nil {
			if col.OnFilterChange == nil {
				return
			}
		} else {
			filterSignals[ci].Set(tableCloneFilterValues(next))
		}
		if page.Peek() != 1 {
			page.Set(1)
		}
		if col.OnFilterChange != nil {
			col.OnFilterChange(tableColumnID(col), tableCloneFilterValues(next))
		}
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
		if filterConfigured {
			// 有筛选时「全选」只作用于命中筛选的行（对齐 antd 只选当前
			// 数据源）；过滤掉的行留在原选择集里不被动写。
			ord := order.Peek()
			if cfg.keySel != nil {
				if on {
					keys := make([]string, 0, len(ord))
					for _, i := range ord {
						if i < len(cfg.keys) {
							keys = append(keys, cfg.keys[i])
						}
					}
					cfg.keySel.Replace(keys...)
				} else {
					cfg.keySel.Clear()
				}
				return
			}
			if cfg.selection != nil {
				if on {
					cfg.selection.Replace(ord...)
				} else {
					cfg.selection.Clear()
				}
			}
			return
		}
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
		if filterConfigured {
			ord := order.Get()
			if len(ord) == 0 {
				return false
			}
			for _, i := range ord {
				if !selHas(i) {
					return false
				}
			}
			return true
		}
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
		if filterConfigured {
			for _, i := range order.Get() {
				if selHas(i) {
					return true
				}
			}
			return false
		}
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
	buildCells := func(idx int, rowEl ui.Element, sortedCol int, selProbe ui.Element) {
		var rowCells []ui.Element
		if virtualScrollX {
			rowCells = make([]ui.Element, len(columns))
		}
		rowEl.Children(func() {
			if cfg.expand != nil {
				// 展开列（antd tree data 的行首 expand icon 列）：只有分支行放
				// 箭头，子行留空以保持列对齐。起点固定时整格 Sticky + 不透明
				// 底（Surface / GroupHover / 选中底），与固定数据格跟随行
				// hover、选中与过渡；未固定（仅终点固定/仅 ScrollX）保持旧
				// 透明底并随内容滚。
				expStyle := []style.Attr{
					style.Width(expW),
					style.NoShrink(true),
					style.Align(style.Center),
					style.Justify(style.Center),
				}
				if expFixed {
					expStyle = append(expStyle,
						style.AlignSelf(style.Stretch),
						style.Position(style.Sticky),
						style.InsetStart(expStartOff),
						style.ZIndex(tableFixedZIndex),
						style.Background(style.Palette.Surface),
						style.GroupHover(style.Background(internal.FillAlter(t))),
						ui.Animate(&ui.Transition{Animation: tableColorMotion, Colors: true}),
					)
					if multi {
						expStyle = append(expStyle,
							style.When(func() bool { return selHas(idx) },
								style.Background(SelectionBg(t)),
								style.GroupHover(style.Background(BgHoverColor(t, t.Accent)))),
						)
					}
					if cfg.bordered {
						// 与固定数据格一致：逻辑终点缘竖线（LTR 物理右 / RTL
						// 物理左），即展开列与首数据列之间的边界。
						expStyle = append(expStyle,
							style.BorderWidth(style.Pad(0, 1, 0, 0).Logical()),
							style.BorderColor(frame),
						)
					}
				} else {
					expStyle = append(expStyle, style.Height(internal.ControlHeight(t, cfg.size)))
				}
				exp := ui.Row().Style(expStyle...)
				if hasChild[idx] {
					exp.Children(func() {
						// antd 6.7.2 ExpandIcon.js 只渲染空的 button，
						// table/style/expand.js:47-90 用 border + ::before/::after
						// 画出方框加减线。逻辑框 expandIconSize = 2*halfInner +
						// 3*lineWidth（标准17），再用 scale(controlInteractiveSize/
						// expandIconSize) 缩到标准16；紧凑档随本库 Spacing=3 同步缩。
						lw := internal.LineWidth
						interactive := t.Space(4)
						halfInner := interactive/2 - lw
						iconSize := halfInner*2 + lw*3
						lineOffset := t.Space(1) - lw
						hover := ui.NewSignal(false)
						press := ui.NewSignal(false)
						focus := ui.NewSignal(false)
						inkTarget := func() style.Color {
							if press.Get() {
								return ActiveColor(t, t.Accent)
							}
							if hover.Get() || focus.Get() {
								return HoverLightColor(t, t.Accent)
							}
							return style.Palette.Text
						}
						inkAnim := ui.AnimateColorTo(inkTarget, tableExpandIconColorMotion)
						edgeAnim := ui.AnimateColorTo(func() style.Color {
							if press.Get() || hover.Get() || focus.Get() {
								return inkTarget()
							}
							return internal.BorderSecondary(t)
						}, tableExpandIconColorMotion)
						lines := expandLines[idx]
						toggle := ui.ButtonBase().Style(
							style.Width(iconSize),
							style.Height(iconSize),
							style.Padding(0),
							style.Radius(t.Radius),
							style.Background(style.Palette.Surface),
							style.BorderWidth(lw),
							style.BorderColor(func() style.Color { return edgeAnim.Get() }),
							style.Scale(interactive/iconSize),
							style.Align(style.Center),
							style.Justify(style.Center),
							// Label 用响应式函数：过滤后仅剩已展开父行时，外层 Dynamic
							// 不一定对 expandSet.Has(idx) 订阅（其可见性计算只追踪仍存在
							// 的子行祖先），因此名称必须自己跟随集合变化，不能构建时
							// 捕获一次（PeekHas）。
						).Label(func() string {
							if expandSet.Has(idx) {
								return loc().TableCollapse
							}
							return loc().TableExpand
						})
						toggle.OnHover(func(in bool) { hover.Set(in) })
						toggle.OnPress(func(down bool) { press.Set(down) })
						toggle.OnFocus(func(in bool) { focus.Set(in) })
						toggle.Children(func() {
							// antd 的 ::before / ::after 是相对 button 的绝对
							// 定位线：背景 currentcolor；两线各自旋转300ms
							// ease-out（style.Rotate 的绑定同时负责驱动帧）。
							ink := func() style.Color { return inkAnim.Get() }
							inner := iconSize - 2*lw
							// ::before：水平线，top=halfInner、左右各让
							// lineOffset；折叠-180°、展开0°。
							ui.Box().Style(
								style.Position(style.Absolute),
								style.Left(lineOffset),
								style.Top(halfInner),
								style.Width(inner-2*lineOffset),
								style.Height(lw),
								style.Background(ink),
								style.Rotate(func() float32 { return lines.before.Get() }),
							)
							// ::after：竖线，左右居中、上下各让 lineOffset；
							// 折叠0°、展开90°。
							ui.Box().Style(
								style.Position(style.Absolute),
								style.Left(halfInner),
								style.Top(lineOffset),
								style.Width(lw),
								style.Height(inner-2*lineOffset),
								style.Background(ink),
								style.Rotate(func() float32 { return lines.after.Get() }),
							)
						})
						toggle.OnClick(func() { expandSet.Toggle(idx) })
						if fixedMode && !expFixed {
							// 非固定展开列随内容滚（仅终点固定或仅 ScrollX）：
							// Tab 到 toggle 时按展开格整格做固定区补偿；固定
							// 展开列本身始终贴起点，不注册补偿。
							revealOnFocus(toggle, exp)
						}
					})
				}
			}
			for col := range columns {
				sticky := fixedMode && (fixedStartOff[col] >= 0 || fixedEndOff[col] >= 0)
				cellStyle := []style.Attr{
					style.Padding(padV, padH),
					style.Align(style.Center),
					cellJustify(columns[col].Align),
				}
				if sticky {
					// 固定格必须自带不透明底：正文底取容器色（tableBg），行 hover /
					// 选中 / 已排序列的优先级在下面按旧行级规则叠加。AlignSelf
					// Stretch 让固定格与整行等高，避免行高由别的列撑高时露出下方
					// 滚动内容。
					cellStyle = append(cellStyle,
						style.Background(style.Palette.Surface),
						style.AlignSelf(style.Stretch),
						style.ZIndex(tableFixedZIndex),
					)
					if fixedStartOff[col] >= 0 {
						cellStyle = append(cellStyle, style.Position(style.Sticky), style.InsetStart(fixedStartOff[col]))
					} else {
						cellStyle = append(cellStyle, style.Position(style.Sticky), style.InsetEnd(fixedEndOff[col]))
					}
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
				if cfg.bordered {
					if contentWidthMode {
						// 固定列表格用逻辑终点缘竖线（border-inline-end）：LTR 在
						// 物理右缘、RTL 在物理左缘，方向由 MyGo 逻辑边解析（运行时
						// SetDirection 自动换边）；末逻辑列不画，外框由 table 承担。
						if col < len(columns)-1 {
							cellStyle = append(cellStyle, style.BorderWidth(style.Pad(0, 1, 0, 0).Logical()), style.BorderColor(frame))
						}
					} else if col > 0 {
						// 旧路径逐字节保持：物理左竖线。
						cellStyle = append(cellStyle, style.BorderWidth(0, 0, 0, 1), style.BorderColor(frame))
					}
				}
				if contentWidthMode {
					// 横向内容宽模式（固定列 / 仅 ScrollX；含虚拟+仅 ScrollX）
					// 下表头/正文每格同一确定宽度；不再 Grow 分摊。
					cellStyle = append(cellStyle, style.Width(fixedColW[col]), style.NoShrink(true))
				} else if columns[col].Width > 0 {
					cellStyle = append(cellStyle, style.Width(columns[col].Width))
				} else {
					cellStyle = append(cellStyle, style.Grow(1))
				}
				if columns[col].Ellipsis && cfg.render == nil {
					// 默认文本正文的单行省略：单元格裁掉溢出，最小宽允许收缩到
					// 内边距，配合 SingleLine 文本让列宽不被长文撑破。TableRender
					// 的自绘内容不自动裁剪。
					cellStyle = append(cellStyle, style.Overflow(style.Clip), style.MinWidth(0))
				}
				if sticky {
					// 行级 Hover 的底色不会透过固定格自有背景，需在固定格自身挂
					// 同样的 hover。固定格无法只靠自身 Hover 跟随整行（指针常
					// 落在其它列），因此行在 fixedMode 下作为 hover Group，这
					// 里用 GroupHover；多选时再按旧行级顺序叠 SelectionBg /
					// BgHoverColor（已排序列的多选未选中底已在上面铺好）。
					cellStyle = append(cellStyle, style.GroupHover(style.Background(internal.FillAlter(t))))
					if multi {
						cellStyle = append(cellStyle,
							style.When(func() bool { return selHas(idx) },
								style.Background(SelectionBg(t)),
								style.GroupHover(style.Background(BgHoverColor(t, t.Accent))),
							))
					}
					cellStyle = append(cellStyle, ui.Animate(&ui.Transition{Animation: tableColorMotion, Colors: true}))
				}
				cell := ui.Row().Style(cellStyle...)
				if rowCells != nil {
					rowCells[col] = cell
				}
				// 树形缩进：首列内容前按深度加空白（每级 6 个主题单位 = 24px）。
				indent := float32(0)
				if cfg.expand != nil && col == 0 && expandDepth[idx] > 0 {
					indent = float32(expandDepth[idx]) * t.Space(6)
				}
				if cfg.render != nil {
					if fixedMode && !sticky {
						// TableRender 自绘格内任意可聚焦后代：焦点进入时按整格
						// 做固定区补偿（仅非固定列；固定列本身始终可见）。
						revealOnFocusWithin(cell)
					}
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
					if columns[col].Ellipsis {
						// 仅正文省略；表头保持标题 / 排序 / 筛选图标完整可见。
						ui.Text(value).Style(
							style.TextColor(style.Palette.Text),
							style.FontSize(t.FontSize),
							style.SingleLine(true),
						)
						return
					}
					ui.Text(value).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize))
				})
			}
		})
		if rowCells != nil {
			probe := tableVirtualRowProbe{sel: selProbe, cells: rowCells}
			if len(virtualRowProbes) < tableVirtualRowProbeKeep {
				virtualRowProbes = append(virtualRowProbes, probe)
			}
			virtualRowProbes[virtualRowProbeNext] = probe
			virtualRowProbeNext = (virtualRowProbeNext + 1) % tableVirtualRowProbeKeep
		}
	}

	// buildMultiRow 给一行挂多选行首复选框（仅切本行、不冒泡到行）与整行点击
	// （普通单击替换、Cmd/Shift 切换）。普通行与虚拟 ui.List 行共用同一套
	// selHas/selToggle/selReplace 与读屏节点，保证非虚拟/虚拟多选行为一致。
	// 虚拟路径 fixedMode 恒为 false（fixedMode 排除 virtualH>0），因此 selFixed
	// 分支只会出现在非虚拟固定列路径。
	buildMultiRow := func(idx int, rowEl ui.Element) ui.Element {
		var rowCheckbox ui.Element
		buildRowCheckbox := func() {
			// 行首复选框（antd rowSelection 列）：点击只切换本行，
			// 不触发行点击（MyGo 只把点击派发给最内层可点元素）。
			cb := ui.ButtonBase().Style(
				style.Width(t.Space(8)),
				style.Height(internal.ControlHeight(t, cfg.size)),
				style.Align(style.Center),
				style.Justify(style.Center),
			).Group().Label(sprintf(loc().SelectRowFormat, idx+1))
			rowCheckbox = cb
			// 行复选框同样是 checkbox 角色并绑定本行选中态；朗读名带
			// 行号，不能再与表头的「全选」同名。
			cb.Role(ui.RoleCheckBox).
				Checked(func() bool { return selHas(idx) })
			cb.Children(func() {
				tableCheckboxFace(t, func() bool { return selHas(idx) }, func() bool { return false })
			})
			cb.OnClick(func() { selToggle(idx) })
			if fixedMode && !selFixed {
				// 无起点固定（只有终点固定或不固定）时选择列
				// 随内容滚：获得焦点后仍要避开终点固定区；
				// 起点固定时该列自身 sticky 随起点，不能按
				// “带内”去滚。
				revealOnFocus(cb, cb)
			}
		}
		if selFixed {
			// 选择列随起点固定（LTR 左 / RTL 右）：整格
			// Sticky InsetStart(0)，不透明底 +
			// 行 hover / 选中底（优先级与旧行级规则一致）。
			// 内部仍是原来的行复选框（读屏名带行号、只切本行）。
			rowEl.Children(func() {
				selCell := ui.Row().Style(
					style.Width(selW),
					style.NoShrink(true),
					style.AlignSelf(style.Stretch),
					style.Align(style.Center),
					style.Justify(style.Center),
					style.Position(style.Sticky),
					style.InsetStart(0),
					style.ZIndex(tableFixedZIndex),
					style.Background(style.Palette.Surface),
					style.GroupHover(style.Background(internal.FillAlter(t))),
					style.When(func() bool { return selHas(idx) },
						style.Background(SelectionBg(t)),
						style.GroupHover(style.Background(BgHoverColor(t, t.Accent)))),
					ui.Animate(&ui.Transition{Animation: tableColorMotion, Colors: true}),
				)
				if cfg.bordered {
					selCell.Style(
						style.BorderWidth(style.Pad(0, 1, 0, 0).Logical()),
						style.BorderColor(frame),
					)
				}
				selCell.Children(buildRowCheckbox)
			})
		} else {
			rowEl.Children(buildRowCheckbox)
		}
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
		return rowCheckbox
	}

	host := ui.Column().Style(style.Width(style.Fill))
	// 当前方向（逻辑左/右）：构建期取 c.Direction()，随后由 host 子树内的
	// Effect 响应式读取 ui.Current().Direction() 更新。Effect 在表的子树
	// 上下文里运行，因此既跟随窗口级 SetDirection，也尊重外层显式 Direction
	// 的 RTL/LTR；DrawOver / AfterFrame 等没有构建上下文的回调不能直接调用
	// ui.Current().Direction()（拿不到祖先元素的方向），统一读这个变量。
	tableRTL := ui.Untrack(func() bool { return c.Direction() == ui.RightToLeft })

	host.Children(func() {
		ui.Effect(func() {
			tableRTL = ui.Current().Direction() == ui.RightToLeft
		})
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
			buildHeader := func() {
				headerStyle := []style.Attr{
					style.Width(style.Fill),
					style.Background(internal.FillAlter(t)),
					style.BorderWidth(0, 0, 1, 0),
					// antd 6.7.2 tableBorderColor = colorBorderSecondary（表头
					// 底线与数据行线同色）；外框的 colorBorder 见 table 样式。
					style.BorderColor(internal.BorderSecondary(t)),
				}
				if cfg.bordered {
					if contentWidthMode {
						// fixedMode 的表头在横向 scroller 内：四边外框由 table 承担，
						// 表头若再自画 1px 全边，自身内容会内缩 1px，而 Sticky 偏移
						// 按滚动容器起点计，会让表头固定格相对正文错位 1px（滚动前
						// 与滚动后不一致）。这里只保留顶部圆角与已有的底边线；
						// 虚拟+仅 ScrollX 同理（表头由 ScrollWith 横移，1px 自边会
						// 让列与行差 1px）。
						headerStyle = append(headerStyle, style.Radius(t.Radius, t.Radius, 0, 0))
					} else {
						headerStyle = append(headerStyle, style.Radius(t.Radius, t.Radius, 0, 0), style.BorderWidth(1, 1, 1, 1))
					}
				}
				header := ui.Row().Style(headerStyle...)
				if virtualScrollX {
					// ScrollWith 只横移表头内容：表头自身保持视口宽，Overflow Clip
					// 裁掉移出视口的列，滚动量由 List 的 sideScroll 同步写入。
					header.Style(style.Overflow(style.Clip))
					virtualScrollHeader = header
				}
				header.Children(func() {
					if multi {
						buildSelectAll := func() {
							// 选择列（antd rowSelection 表头全选框）：全选 / 半选 / 未选。
							hc := ui.ButtonBase().Style(
								style.Width(t.Space(8)),
								// 可见按钮 32×16 与 antd 全选框一致；HitSlop 上下各扩 8px，
								// 物理点击区达到 32×32（与行内选择格同大）而不撑高表头。
								style.HitSlop(t.Space(2)),
								style.Align(style.Center),
								style.Justify(style.Center),
							).Group().Label(loc().SelectAll)
							if virtualScrollX {
								// 表头宽为视口、子项总宽为内容宽；全选按钮不能参与
								// flex 收缩，否则与同宽行首选择格的列对齐会漂移。
								hc.Style(style.NoShrink(true))
							}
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
							revealHeaderOnFocus(hc, -1)
						}
						if selFixed {
							// 选择列随起点固定（LTR 左 / RTL 右）：整格 Sticky 在
							// InsetStart(0)，不透明表头底
							// 铺满整行高；按钮本身（标签 / 读屏 / 命中）仍是原来的
							// 全选框，不额外新增节点或 Tab 停靠。
							selCell := ui.Row().Style(
								style.Width(selW),
								style.NoShrink(true),
								style.AlignSelf(style.Stretch),
								style.Align(style.Center),
								style.Justify(style.Center),
								style.Position(style.Sticky),
								style.InsetStart(0),
								style.ZIndex(tableFixedZIndex),
								style.Background(internal.FillAlter(t)),
							)
							if cfg.bordered {
								// 固定选择列表头与相邻首数据列/展开列之间补逻辑终点缘
								// 竖线（LTR 物理右 / RTL 物理左）；旧非固定路径不变。
								selCell.Style(
									style.BorderWidth(style.Pad(0, 1, 0, 0).Logical()),
									style.BorderColor(frame),
								)
							}
							selCell.Children(buildSelectAll)
						} else {
							buildSelectAll()
						}
					}
					if cfg.expand != nil {
						// 树形数据的展开列头：空白格，与行首展开列等宽。起点固定
						// 时整格 Sticky + FillAlter + Stretch（与固定数据表头一致）；
						// 未固定时保持旧空白占位（不 Sticky）。
						if expFixed {
							es := []style.Attr{
								style.Width(expW),
								style.NoShrink(true),
								style.AlignSelf(style.Stretch),
								style.Align(style.Center),
								style.Justify(style.Center),
								style.Position(style.Sticky),
								style.InsetStart(expStartOff),
								style.ZIndex(tableFixedZIndex),
								style.Background(internal.FillAlter(t)),
							}
							if cfg.bordered {
								es = append(es,
									style.BorderWidth(style.Pad(0, 1, 0, 0).Logical()),
									style.BorderColor(frame),
								)
							}
							ui.Row().Style(es...).Children(func() {})
						} else {
							ui.Row().Style(
								style.Width(t.Space(8)),
								style.Height(internal.ControlHeight(t, cfg.size)),
								style.NoShrink(true),
							).Children(func() {})
						}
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
						sticky := fixedMode && (fixedStartOff[ci] >= 0 || fixedEndOff[ci] >= 0)
						if sticky {
							// 固定表头格 opaque 底：FillAlter 为底，可排序的已排序 /
							// hover 底色（FillSecondary / FillContent）仍按原规则
							// 叠在上面并保持 300ms 过渡；整格 Sticky、与行等高。
							cellStyle = append(cellStyle,
								style.Background(internal.FillAlter(t)),
								style.AlignSelf(style.Stretch),
								style.ZIndex(tableFixedZIndex),
							)
							if fixedStartOff[ci] >= 0 {
								cellStyle = append(cellStyle, style.Position(style.Sticky), style.InsetStart(fixedStartOff[ci]))
							} else {
								cellStyle = append(cellStyle, style.Position(style.Sticky), style.InsetEnd(fixedEndOff[ci]))
							}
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
						if cfg.bordered {
							if contentWidthMode {
								// 与表体一致：逻辑终点缘竖线，方向由 MyGo 逻辑边解析；
								// 末逻辑列由 table 外框承担。旧路径仍用物理左竖线。
								if ci < len(columns)-1 {
									cellStyle = append(cellStyle, style.BorderWidth(style.Pad(0, 1, 0, 0).Logical()), style.BorderColor(frame))
								}
							} else if ci > 0 {
								cellStyle = append(cellStyle, style.BorderWidth(0, 0, 0, 1), style.BorderColor(frame))
							}
						}
						if contentWidthMode {
							// fixedMode 下表头每格同一确定宽度（不再 Grow 分摊）。
							cellStyle = append(cellStyle, style.Width(fixedColW[ci]))
						} else if col.Width > 0 {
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
							if !sticky {
								// 非固定可排序表头是整格 ButtonBase：获得焦点时补偿
								// 固定列覆盖（固定列表头本身 sticky，始终可见）。
								revealOnFocus(cell, cell)
							}
							revealHeaderOnFocus(cell, ci)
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
								// th::before 在逻辑终点缘（LTR 单元格右缘 / RTL 左缘）；
								// 方向每次绘制读取，运行时 SetDirection 后无需重建。
								x := r.X + r.W - 1
								if tableRTL {
									x = r.X
								}
								p.Fill(ui.Rect{X: x, Y: r.Y + (r.H-h)/2, W: 1, H: h}, sepColor(), 0)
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
							filterable := len(col.Filters) > 0
							if col.Sortable {
								// 名称已由可排序列头自身（Label）朗读；隐藏可见标题文本
								// 的读屏节点，避免读两遍（同 MyGo 原生 Table 的做法）。
								// antd .column-title { flex:1; min-width:0 }：可排序
								// 标题占满剩余宽度，把 sorter 推到列右缘；标题文字
								// 仍在自己的弹性区内按 column.align 对齐，对应 th 的
								// text-align 继承（居中/右对齐的列表头样式不丢失）。
								// 有筛选时标题区再拆出标题弹性区 + 漏斗按钮（antd
								// filter-column：标题占剩余宽、trigger 贴右缘），
								// 排序箭头仍留在 titleBox 之后、整格右缘。
								if filterable {
									titleBox := ui.Row().Style(style.Grow(1), style.Gap(t.Space(1)))
									titleBox.Children(func() {
										titleArea := ui.Row().Style(style.Grow(1), cellJustify(col.Align))
										titleArea.Children(func() { titleStyle(col.Title).AccessHidden(true) })
										fb := tableFilterTrigger(t, col, ci, filterOpen[ci],
											func() []string { return appliedFilter(ci) }, commitFilter)
										if !sticky {
											// 漏斗获得焦点（含面板关闭回焦）时让整个
											// 表头格落在固定列之间的可见带内。
											revealOnFocus(fb, cell)
										}
										revealHeaderOnFocus(fb, ci)
									})
								} else {
									titleBox := ui.Row().Style(style.Grow(1), cellJustify(col.Align))
									titleBox.Children(func() { titleStyle(col.Title).AccessHidden(true) })
								}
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
							} else if filterable {
								titleBox := ui.Row().Style(style.Grow(1), style.Gap(t.Space(1)))
								titleBox.Children(func() {
									titleArea := ui.Row().Style(style.Grow(1), cellJustify(col.Align))
									titleArea.Children(func() { titleStyle(col.Title) })
									fb := tableFilterTrigger(t, col, ci, filterOpen[ci],
										func() []string { return appliedFilter(ci) }, commitFilter)
									if !sticky {
										revealOnFocus(fb, cell)
									}
									revealHeaderOnFocus(fb, ci)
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
			}

			// 表格主体：跟随排序（order memo）与当前页（page 信号）重建；行选择
			// 底色用响应式样式，点击行只更新选择集、不重建行（保留焦点）。
			buildBody := func() {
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
					if filterConfigured {
						// 过滤后的 ord 只含命中行（以及祖先全部命中的树形行）；
						// 仍需按展开态 / 顶层分页取可见子集。
						for _, idx := range ord {
							if !rowVisible(idx) || (selectedRoot != nil && !selectedRoot[expandRoot[idx]]) {
								continue
							}
							view = append(view, idx)
						}
					} else {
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

					if virtualScrollX {
						// Dynamic 重跑会重建 List；上一轮的行代理节点已失效，清掉
						// 以免焦点 reveal 选中旧节点（新行会在构建时重新填满）。
						virtualRowProbes = virtualRowProbes[:0]
						virtualRowProbeNext = 0
					}
					var virtualList *ui.ListElement[int, int]
					if cfg.virtualH > 0 {
						// 限高滚动：用 MyGo 1.0 原生 ui.List 虚拟化（只有可见行被构建）。
						// 多选/TableSelectionOf 也进入本路径：行首 checkbox、整行点击、
						// 选中/hover 底色与普通多选行走同一套 buildMultiRow + 选择集；
						// 未多选时样式序列与旧虚拟路径逐项一致（整图 hash 不变）。
						// virtualScrollX（仅 ScrollX、无 Fixed）额外把内容宽模型接入
						// List.RowWidth，并让表头 ScrollWith 跟随 List 的横向偏移。
						list := ui.List(view, func(idx int) int { return idx }, func(idx int, r ui.ListRow) {
							var rowEl ui.Element
							rowStyle := []style.Attr{style.Width(style.Fill)}
							if multi {
								rowEl = ui.Row().Role(ui.RoleNone)
								rowStyle = append(rowStyle, style.Justify(style.Start))
							} else {
								rowEl = ui.Row()
							}
							rowStyle = append(rowStyle,
								style.BorderWidth(0, 0, 1, 0),
								style.BorderColor(internal.SplitColor(t)),
								ui.Animate(&ui.Transition{Animation: tableColorMotion, Colors: true}),
								// antd rowHoverBg = colorFillAlterSolid（= colorFillAlter
								// 叠容器，亮 #fafafa / 暗色同表头底），不是 0.06 的
								// colorBgTextHover。
								style.Hover(style.Background(internal.FillAlter(t))),
							)
							if multi {
								// 选中行：浅主色底；悬停取 antd rowSelectedHoverBg。
								rowStyle = append(rowStyle, style.When(
									func() bool { return selHas(idx) },
									style.Background(SelectionBg(t)),
									style.Hover(style.Background(BgHoverColor(t, t.Accent))),
								))
							}
							// 最后一行不画分隔线（r.Index() 响应式：虚拟行复用时跟随位置）。
							rowStyle = append(rowStyle, style.When(func() bool { return r.Index() == len(view)-1 }, style.BorderWidth(0)))
							rowEl.Style(rowStyle...)
							var selProbe ui.Element
							if multi {
								selProbe = buildMultiRow(idx, rowEl)
							}
							buildCells(idx, rowEl, sortedCol, selProbe)
						}).Style(style.Height(cfg.virtualH), style.Width(style.Fill))
						if virtualScrollX {
							list.RowWidth(fixedFlowW)
							if virtualScrollHeader.Valid() {
								list.ScrollWith(virtualScrollHeader)
							}
							virtualScrollList = list.Element
							virtualList = list
						}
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
							if fixedMode {
								// row 作为 hover Group：固定格自身有 opaque 底，需用
								// GroupHover 跟随整行 hover（指针落在任意列都生效）。
								rowEl.Group()
							}
							if multi {
								buildMultiRow(idx, rowEl)
							}
							buildCells(idx, rowEl, sortedCol, ui.Element{})
						}
					}

					if cfg.summary != nil {
						if virtualScrollX {
							// 汇总行在虚拟 List 之外、位于表格底部。ScrollWith 只平移
							// 目标元素的内容、不改其布局宽度，因此拆两层：外层视口宽
							// + Overflow(Clip) 作为 ScrollWith 目标（背景/底边铺满视口），
							// 内层 Row 宽 = max(List 视口宽, fixedFlowW)，把 cfg.summary()
							// 放内层，使 Width(Fill)/Justify(SpaceBetween)/End 等以内容
							// 宽为基准（与非虚拟 fixedMode 的 Summary 内容宽语义一致）；
							// 未滚动时右侧内容被外框裁切而不向右溢出表格，MaxX 时右项
							// 恰落在视口右缘（RTL 同理镜像）。
							outer := ui.Row().Style(
								style.Width(style.Fill),
								// antd Summary：容器底色（tableBg）+ 单元格底边
								// （tableBorderColor = colorBorderSecondary）。
								style.BorderWidth(0, 0, 1, 0),
								style.BorderColor(internal.BorderSecondary(t)),
								style.Background(style.Palette.Surface),
								style.Overflow(style.Clip),
							)
							outer.Children(func() {
								inner := ui.Row().Style(
									style.Width(func() float32 {
										w := fixedFlowW
										if v := virtualScrollList.Size().Get().Width; v > w {
											w = v
										}
										return w
									}),
									style.NoShrink(true),
									style.Padding(padV, padH),
									style.Align(style.Center),
								)
								inner.Children(cfg.summary)
							})
							if virtualList != nil {
								virtualList.ScrollWith(outer)
							}
						} else {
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
					}
				})
			}

			if fixedMode {
				// 单个横向滚动容器包住表头、正文与汇总行：三者共享同一横向
				// 偏移；固定列在其内 Sticky。外框 table 仍负责圆角/边框，空态
				// 在 scroller 之外按视口居中。仅 fixedMode 才建立该结构，未传
				// Fixed / TableScrollXDIP 的旧路径保持逐字节不变。
				// 用横向 Row 作为滚动容器：内容列 Grow(1) 在内容不足视口时
				// 撑满视口，MinWidth(fixedFlowW) 在内容超出时把列抬到内容总宽
				// 以产生横向滚动（Column 子项在 Overflow(ScrollX) 里不会自动
				// 铺满视口，会留下半截表头底）。
				sc := ui.Row().Style(
					style.Width(style.Fill),
					style.Overflow(style.ScrollX),
				).TrackScroll(fixedScroll)
				// 边缘阴影自绘：按 TrackScroll 的 X 仅在可滚方向显示，端点
				// 隐藏；起点阴影从起点固定区内侧铺向滚动内容（LTR 左固定右缘
				// 向右；RTL 右固定左缘向左），终点阴影从终点固定区内侧铺向滚动
				// 内容（LTR 右固定左缘向左；RTL 左固定右缘向右），未固定侧落在
				// 视口边沿。方向每次绘制读取，运行时 SetDirection 后自然映射到
				// 物理边与渐变方向。颜色取主题 colorSplit 派生（不写裸色），宽
				// t.Space(7)（标准约 28 DIP，6–30 范围）。
				sc.DrawOver(func(p *ui.Painter, r ui.Rect) {
					shadowW := t.Space(7)
					shadowColor := internal.SplitColor(t)
					rtl := tableRTL
					if shadowStartOn {
						var edge float32
						if rtl {
							edge = r.X + r.W - fixedStartTotal
						} else {
							edge = r.X + fixedStartTotal
						}
						x, from, to := edge, shadowColor, style.Transparent
						if rtl {
							x = edge - shadowW
							from, to = style.Transparent, shadowColor
						}
						p.FillGradient(ui.Rect{X: x, Y: r.Y, W: shadowW, H: r.H}, ui.LinearGradient{
							From: from, To: to, Angle: 90,
						}, 0)
					}
					if shadowEndOn {
						var edge float32
						if rtl {
							edge = r.X + fixedEndTotal
						} else {
							edge = r.X + r.W - fixedEndTotal
						}
						x, from, to := edge, shadowColor, style.Transparent
						if !rtl {
							x = edge - shadowW
							from, to = style.Transparent, shadowColor
						}
						p.FillGradient(ui.Rect{X: x, Y: r.Y, W: shadowW, H: r.H}, ui.LinearGradient{
							From: from, To: to, Angle: 90,
						}, 0)
					}
				})
				sc.Children(func() {
					// 内容列宽 = max(视口宽, fixedFlowW)：滚动容器里 flex 主轴无界
					// （Overflow(ScrollX) 会把主轴内容宽当 inf），Grow/Fill 不会
					// 自动铺满视口，所以用 MyGo 的 Element.Size() 响应式读 scroller
					// 视口宽（随窗口尺寸更新）取最大值。内容不足视口时表头/汇总/
					// 行底铺满视口（固定列未溢出时视觉等同普通列）；内容超出时列宽
					// 为 fixedFlowW 以产生横向滚动。
					content := ui.Column().Style(
						style.Width(func() float32 {
							if w := sc.Size().Get().Width; w > fixedFlowW {
								return w
							}
							return fixedFlowW
						}),
						style.NoShrink(true),
					)
					fixedScRef, fixedContentRef = sc, content
					content.Children(func() {
						buildHeader()
						buildBody()
					})
				})
				ui.Effect(func() {
					// 订阅当前方向：SetDirection 可能把 TrackScroll.X 重置为 0
					// 而不单独触发下面的 X 订阅；切向时重新计算阴影开关并重绘。
					_ = ui.Current().Direction()
					start := fixedScroll.X() > 0.5
					end := fixedScroll.MaxX()-fixedScroll.X() > 0.5
					if start != shadowStartOn || end != shadowEndOn {
						shadowStartOn, shadowEndOn = start, end
						sc.Repaint()
					}
				})
				// 焦点补偿（见上方 revealFocus）：AfterFrame 在每帧布局/呈现后
				// 运行，此时 MyGo 自己的 Tab/ScrollIntoView 已完成，能读到焦点
				// 元素与 scroller 的最终 Bounds。按可见带重新 ScrollTo；下一帧
				// TrackScroll 应用新偏移，若随后还有 MyGo 的 revealFocus，它看到
				// 焦点已在视口内便不再移动，不会互相覆盖。只在有待补偿焦点时
				// 工作，空闲帧只做一次空值判断，不请求新帧。
				ui.AfterFrame(func() {
					el := fixedRevealPending
					if !el.Valid() {
						fixedRevealPending = ui.Element{}
						return
					}
					fixedRevealPending = ui.Element{}
					vp := fixedScRef.Bounds()
					ct := fixedContentRef.Bounds()
					if vp.W <= 0 || ct.W <= 0 {
						// 尚未布局：留到下一帧再试一次。
						fixedRevealPending = el
						return
					}
					r := el.Bounds()
					if r.W <= 0 || r.H <= 0 {
						return
					}
					rtl := tableRTL
					bandL := vp.X + fixedStartTotal
					bandR := vp.X + vp.W - fixedEndTotal
					if rtl {
						// RTL 镜像：起点固定区在物理右侧、终点固定区在物理左侧。
						bandL = vp.X + fixedEndTotal
						bandR = vp.X + vp.W - fixedStartTotal
					}
					if bandR <= bandL {
						return
					}
					// 留出焦点环（主题 FocusRingWidth/Offset）与少量主题间距；
					// 可见带放不下时让位，先把整个格 Bounds 放进带内（例如中间
					// 列宽恰好等于可见带）。
					ring := t.FocusRingWidth
					if ring <= 0 {
						ring = 2
					}
					pad := t.FocusRingOffset + ring
					if pad < 0 {
						pad = 0
					}
					pad += t.Space(1)
					if slack := (bandR - bandL - r.W) / 2; pad > slack {
						pad = max(slack, 0)
					}
					maxX := max(ct.W-vp.W, 0)
					// 物理滚动量（从内容左缘算）；RTL 起点在右，ScrollState.X
					// 是逻辑量（从起点算），两者在下面互相换算。
					cur := min(max(vp.X-ct.X, 0), maxX)
					target := cur
					switch {
					case r.W >= bandR-bandL:
						// 格比可见带还宽：先对齐逻辑起点缘（LTR 左 / RTL 右，列名
						// 开头/焦点环），余下由用户横向滚动；不承诺整格可见。
						if rtl {
							target += r.X + r.W - bandR
						} else {
							target += r.X - bandL
						}
					case r.X-pad < bandL:
						target += r.X - pad - bandL
					case r.X+r.W+pad > bandR:
						target += r.X + r.W + pad - bandR
					}
					target = max(0, min(target, maxX))
					if d := target - cur; d > 0.5 || d < -0.5 {
						logical := target
						if rtl {
							logical = maxX - target
						}
						fixedScroll.ScrollTo(logical, 0)
					}
				})
			} else {
				buildHeader()
				buildBody()
			}

			empty := cfg.emptyText
			if empty == "" {
				empty = loc().Empty
			}
			// antd Table 空态：Empty 的 simple 插画 + 描述（而非一行灰字）；
			// TableEmpty 的自定义文案仍是 Empty 的描述。
			tableEmpty := func() {
				ui.Column().Style(style.Width(style.Fill)).Children(func() {
					Empty(EmptyDescription(empty))
				})
			}
			if filterConfigured {
				// 无筛选时保持旧的静态构建（零变化）；有筛选时空态随过滤后
				// 行数出现 / 消失（无匹配行也显示空态）。
				ui.DynamicOn(func() bool { return len(order.Get()) == 0 }, func(none bool) {
					if none {
						tableEmpty()
					}
				})
			} else if len(rows) == 0 {
				tableEmpty()
			}
		})

		// 分页器：表格外框下方（antd Table pagination 位置）。
		if filterConfigured {
			// 分页器只在过滤后总行数多于每页行数时出现，并随总数重建页码按钮；
			// DynamicOn 只跟随总行数，翻页（page 信号）不会重建分页器、不丢焦点。
			ui.DynamicOn(func() int {
				if cfg.pageSize <= 0 {
					return 0
				}
				return filteredTotal()
			}, func(total int) {
				if cfg.pageSize <= 0 || total <= cfg.pageSize {
					return
				}
				pc := (total + cfg.pageSize - 1) / cfg.pageSize
				ui.Row().Style(style.Width(style.Fill), style.Justify(style.End), style.Padding(t.Space(3), 0, 0, 0)).
					Children(func() {
						tablePager(t, page, pc, cfg.onPageChange)
					})
			})
		} else {
			pagerRows := len(rows)
			if cfg.expand != nil {
				pagerRows = rootCount
			}
			if cfg.pageSize > 0 && pagerRows > cfg.pageSize {
				ui.Row().Style(style.Width(style.Fill), style.Justify(style.End), style.Padding(t.Space(3), 0, 0, 0)).
					Children(func() {
						tablePager(t, page, pageCountStatic, cfg.onPageChange)
					})
			}
		}
	})
	return host
}

// tableFilterText 读取列筛选用到的文案，并让新增字段留空时回退到
// DefaultLocale（旧字段的语义不变，这里只处理 Table 筛选新增的六项）。
type tableFilterTextValue struct {
	button       string
	buttonFormat string
	title        string
	reset        string
	confirm      string
	empty        string
	search       string
	noMatches    string
	selectAll    string
}

func tableFilterText() tableFilterTextValue {
	l, d := loc(), DefaultLocale()
	pick := func(v, fallback string) string {
		if v != "" {
			return v
		}
		return fallback
	}
	return tableFilterTextValue{
		button:       pick(l.TableFilterButton, d.TableFilterButton),
		buttonFormat: pick(l.TableFilterButtonFormat, d.TableFilterButtonFormat),
		title:        pick(l.TableFilterTitle, d.TableFilterTitle),
		reset:        pick(l.TableFilterReset, d.TableFilterReset),
		confirm:      pick(l.TableFilterConfirm, d.TableFilterConfirm),
		empty:        pick(l.TableFilterEmpty, d.TableFilterEmpty),
		search:       pick(l.Search, d.Search),
		noMatches:    pick(l.NoMatches, d.NoMatches),
		selectAll:    pick(l.SelectAll, d.SelectAll),
	}
}

// tableFilterItemLabel 返回筛选项的显示 / 朗读文案：Label 留空时用 Value。
func tableFilterItemLabel(it TableFilterItem) string {
	if it.Label != "" {
		return it.Label
	}
	return it.Value
}

// tableFilterSearchKeep 报告筛选项在面板查询下是否可见：查询先去除首尾空白，
// 空查询全部可见且不调用 FilterSearchFn；非空时优先调用自定义 FilterSearchFn
// （input 为去空白后的查询），否则按 Label（空回退 Value）做忽略大小写子串
// 匹配。只决定面板可见项，不改草稿 draft、过滤结果或 OnFilterChange。
func tableFilterSearchKeep(col TableColumn, input string, it TableFilterItem) bool {
	q := strings.TrimSpace(input)
	if q == "" {
		return true
	}
	if col.FilterSearchFn != nil {
		return col.FilterSearchFn(q, it)
	}
	return strings.Contains(strings.ToLower(tableFilterItemLabel(it)), strings.ToLower(q))
}

// tableCloneFilterValues 返回独立副本（空结果也是非 nil 空切片），供内部信号
// 与 OnFilterChange 使用，调用方随后修改传入切片不会影响已应用值。
func tableCloneFilterValues(vals []string) []string {
	out := make([]string, len(vals))
	copy(out, vals)
	return out
}

// tableFilterIsSingle 返回该列是否启用单选筛选：仅当 FilterSingle=true 且
// 列配置了 Filters 时生效；Filters 为空时完全忽略（保持旧路径/无漏斗）。
func tableFilterIsSingle(col TableColumn) bool {
	return col.FilterSingle && len(col.Filters) > 0
}

// tableFilterSingleItems 返回单选面板要显示的筛选项：按 Value 去重并保留
// Filters 声明顺序首个条目（Label 取首条）。多选面板不调用本函数，重复条目
// 逐条显示、toggle 的旧行为不变。
func tableFilterSingleItems(filters []TableFilterItem) []TableFilterItem {
	out := make([]TableFilterItem, 0, len(filters))
	seen := make(map[string]bool, len(filters))
	for _, it := range filters {
		if seen[it.Value] {
			continue
		}
		seen[it.Value] = true
		out = append(out, it)
	}
	return out
}

// tableFilterIsTree 报告该列是否启用树形多选筛选。受限激活：必须
// FilterMode==TableFilterModeTree 且 Filters 非空，并且未启用 FilterSingle /
// FilterSearch；任一不满足（含未知/零值 mode）都走旧扁平面板并忽略 Children。
func tableFilterIsTree(col TableColumn) bool {
	return col.FilterMode == TableFilterModeTree && len(col.Filters) > 0 && !col.FilterSingle && !col.FilterSearch
}

// tableFilterTreeModel 是树形筛选面板/归一化共用的静态模型：nodes 为喂给
// 现有 TreeCheckable 的内部树（Key 为合成唯一键，不使用 Value 作 Key，这样
// 重复 Value 的子节点仍各有独立 Key）；info 是勾选传导索引；valueKey/keyValue
// 只收录先序首次出现且 Value 非空的「可勾选节点」；selectableValues/Keys 为
// 前序可选值域；branchKeys 用于首次默认全展开。
type tableFilterTreeModel struct {
	nodes            []TreeNode
	info             *treeCheckInfo
	valueKey         map[string]string
	keyValue         map[string]string
	selectableValues []string
	selectableKeys   []string
	branchKeys       []string
}

// tableFilterTreeBuild 把 Filters/Children 前序构造成内部树模型：空 Value 为
// 纯分组；重复 Value 的后续节点自身不进入值域（其子节点仍按各自首次出现
// 判定）；Leaf 若自身不可选且无任何可选后代则剪枝（纯空分组/重复叶不显示，
// 无可选树整体空态）；Label 留空沿用 tableFilterItemLabel 回退 Value。
func tableFilterTreeBuild(filters []TableFilterItem) *tableFilterTreeModel {
	m := &tableFilterTreeModel{
		valueKey: map[string]string{},
		keyValue: map[string]string{},
	}
	seen := map[string]bool{}
	seq := 0
	var walk func(items []TableFilterItem) []TreeNode
	walk = func(items []TableFilterItem) []TreeNode {
		out := make([]TreeNode, 0, len(items))
		for _, it := range items {
			key := "\x00ft" + strconv.Itoa(seq)
			seq++
			label := tableFilterItemLabel(it)
			value := it.Value
			selectable := false
			if value != "" && !seen[value] {
				seen[value] = true
				selectable = true
				m.valueKey[value] = key
				m.keyValue[key] = value
				m.selectableValues = append(m.selectableValues, value)
				m.selectableKeys = append(m.selectableKeys, key)
			}
			kids := walk(it.Children)
			if !selectable && len(kids) == 0 {
				// 纯分组叶或无任何可选后代的重复节点：不贡献值也不可勾选，不显示。
				continue
			}
			out = append(out, TreeNode{Label: label, Key: key, Children: kids})
			if len(kids) > 0 {
				m.branchKeys = append(m.branchKeys, key)
			}
		}
		return out
	}
	m.nodes = walk(filters)
	m.info = treeCheckIndex(m.nodes, func(n TreeNode) string { return n.Key })
	return m
}

// tableFilterTreeUnknownValues 返回 vals 中不属于树可选值域的未知/未匹配值
// （按输入顺序、去重）。这些值保留在草稿/提交/回调尾部，不显示树勾选，也不
// 参与全选行三态。
func tableFilterTreeUnknownValues(m *tableFilterTreeModel, vals []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, v := range vals {
		if _, known := m.valueKey[v]; known || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}

// tableFilterTreeValuesFromChecked 把 TreeChecked/传导得到的全选内部 Key 按
// 前序（传入的 checkedKeys 已是前序）折算成可勾选值，忽略纯分组/重复节点 Key。
func tableFilterTreeValuesFromChecked(m *tableFilterTreeModel, checkedKeys []string) []string {
	out := make([]string, 0, len(checkedKeys))
	for _, k := range checkedKeys {
		if v, ok := m.keyValue[k]; ok {
			out = append(out, v)
		}
	}
	return out
}

// tableFilterTreeCheckedValues 把一组值种子按现有 TreeCheckable 非严格传导
// 归一化为完整树值集：先序遍历全选节点（完全选中的父含自身 Value、半选父
// 不含），父键自动展开后代，重复去重。未知值不在此函数处理。
func tableFilterTreeCheckedValues(m *tableFilterTreeModel, vals []string) []string {
	raw := make(map[string]bool, len(vals))
	for _, v := range vals {
		if k, ok := m.valueKey[v]; ok {
			raw[k] = true
		}
	}
	view := treeCheckFill(m.info, raw)
	return tableFilterTreeValuesFromChecked(m, view.checkedKeys)
}

// tableFilterTreeNormalize 返回树形筛选的完整归一集：已知树可勾选值按先序
// 补齐（父键→自身+全部可选后代；完全选中父自动入集；半选父不入集），未知
// 尾值按输入顺序去重接在后面。
func tableFilterTreeNormalize(m *tableFilterTreeModel, vals []string) []string {
	out := tableFilterTreeCheckedValues(m, vals)
	out = append(out, tableFilterTreeUnknownValues(m, vals)...)
	return out
}

// tableFilterTreeSyncChecked 将 set（TreeChecked 的内部 Key 集合）同步为 vals
// 归一化后的全选内部 Key，用于面板初始/受控外部同步。
func tableFilterTreeSyncChecked(m *tableFilterTreeModel, set *ui.Set[string], vals []string) {
	known := tableFilterTreeCheckedValues(m, vals)
	keys := make([]string, 0, len(known))
	for _, v := range known {
		if k, ok := m.valueKey[v]; ok {
			keys = append(keys, k)
		}
	}
	set.Replace(keys...)
}

// tableFilterTreeAllState 由内部 Key 集合推导顶部全选行三态：全部可选树值
// 已选→checked；部分已选→mixed；未选→均 false。纯分组/重复节点与未知尾值
// 不计入状态（后者不显示勾选）。
func tableFilterTreeAllState(m *tableFilterTreeModel, set *ui.Set[string]) (checked, mixed bool) {
	if len(m.selectableValues) == 0 {
		return false, false
	}
	raw := make(map[string]bool, len(m.info.keys))
	for _, k := range m.info.keys {
		if set.Has(k) {
			raw[k] = true
		}
	}
	view := treeCheckFill(m.info, raw)
	n := 0
	for _, k := range view.checkedKeys {
		if _, ok := m.keyValue[k]; ok {
			n++
		}
	}
	if n == 0 {
		return false, false
	}
	if n >= len(m.selectableValues) {
		return true, false
	}
	return false, true
}

// tableFilterTreeVisibleIndex 返回 target 在当前展开集合下的可见行下标（0 起，
// 只统计可见节点，与 Tree 的前序展示顺序一致）。target 为空或被折叠隐藏时
// 返回 false；调用方回退到首可见行，对齐 Tree 的 activeKey 回退规则。
func tableFilterTreeVisibleIndex(m *tableFilterTreeModel, expanded *ui.Set[string], target string) (int, bool) {
	idx := 0
	var walk func([]TreeNode) (int, bool)
	walk = func(ns []TreeNode) (int, bool) {
		for _, n := range ns {
			if target != "" && n.Key == target {
				return idx, true
			}
			idx++
			if len(n.Children) > 0 && expanded.Has(n.Key) {
				if got, ok := walk(n.Children); ok {
					return got, true
				}
			}
		}
		return 0, false
	}
	return walk(m.nodes)
}

// tableNormalizeFilterValues 把一组筛选值规范化为：去重、按 Filters 声明顺序
// 排列；不在 Filters 中的值（来自受控 FilteredValues）保留在末尾，顺序沿用
// 输入。这样 OnFilterChange 的 values 稳定可比较，受控值也不会被丢弃。
// FilterSingle=true 的列入在此基础上只保留首个值：有声明命中时即 Filters 声明
// 顺序首个；全部未命中时即输入顺序首个未匹配值（保留既有未匹配值不丢弃策略，
// 同时满足单选长度 ≤1）。过滤求值、面板草稿、提交与 OnFilterChange 共用本函数。
func tableNormalizeFilterValues(col TableColumn, vals []string) []string {
	if tableFilterIsTree(col) {
		// 树形列：完整树值集（先序、父键展开/全选父补齐）+ 未知尾值。
		return tableFilterTreeNormalize(tableFilterTreeBuild(col.Filters), vals)
	}
	out := make([]string, 0, len(vals))
	seen := make(map[string]bool, len(vals))
	for _, it := range col.Filters {
		if seen[it.Value] || !slices.Contains(vals, it.Value) {
			continue
		}
		out = append(out, it.Value)
		seen[it.Value] = true
	}
	for _, v := range vals {
		if seen[v] {
			continue
		}
		out = append(out, v)
		seen[v] = true
	}
	if tableFilterIsSingle(col) && len(out) > 1 {
		out = out[:1]
	}
	return out
}

// tableToggleFilterValue 在草稿中切换一项筛选值并返回规范化后的新切片。
// 多选沿用原切换语义（已选则移除、未选则追加）；单选列按 Radio 语义：点击
// 未选项把草稿替换为单值 [value]，点击已选项保持不变（不反选）。
func tableToggleFilterValue(col TableColumn, cur []string, value string) []string {
	if tableFilterIsSingle(col) {
		if slices.Contains(cur, value) {
			return tableNormalizeFilterValues(col, cur)
		}
		return tableNormalizeFilterValues(col, []string{value})
	}
	next := make([]string, 0, len(cur)+1)
	found := false
	for _, v := range cur {
		if v == value {
			found = true
			continue
		}
		next = append(next, v)
	}
	if !found {
		next = append(next, value)
	}
	return tableNormalizeFilterValues(col, next)
}

// tableFilterClause 是一列已激活筛选的快照：values 为该列当前已应用值（列内
// OR），pred 为 OnFilter（nil 用默认的对应列精确比较）。
type tableFilterClause struct {
	col    int
	values []string
	pred   func(value string, row []string) bool
}

// tableFilterKeep 按列筛选返回每行是否命中（长度同 rows）：先逐列（列内
// OR），再列间 AND；parent 非 nil（树形）时还要求全部祖先命中，父行失败则
// 子树整体丢弃（对齐 antd getFilterData 对每层数据的递归过滤结果）。read 会
// 对每个有 Filters 的列调用一次（即使返回空）以便 memo 订阅受控信号变化。
func tableFilterKeep(columns []TableColumn, rows [][]string, parent []int, read func(col int) []string) []bool {
	keep := make([]bool, len(rows))
	clauses := make([]tableFilterClause, 0, len(columns))
	for col := range columns {
		if len(columns[col].Filters) == 0 {
			continue
		}
		values := read(col)
		if len(values) == 0 {
			continue
		}
		clauses = append(clauses, tableFilterClause{
			col: col, values: values, pred: columns[col].OnFilter,
		})
	}
	if len(clauses) == 0 {
		for i := range keep {
			keep[i] = true
		}
		return keep
	}
	for ri := range rows {
		ok := true
		for _, cl := range clauses {
			hit := false
			for _, val := range cl.values {
				if cl.pred != nil {
					if cl.pred(val, rows[ri]) {
						hit = true
						break
					}
				} else if cellAt(rows, ri, cl.col) == val {
					hit = true
					break
				}
			}
			if !hit {
				ok = false
				break
			}
		}
		keep[ri] = ok
	}
	if parent != nil {
		for i := range keep {
			if !keep[i] {
				continue
			}
			for p, n := parent[i], 0; p >= 0 && n <= len(rows); p, n = parent[p], n+1 {
				if !keep[p] {
					keep[i] = false
					break
				}
			}
		}
	}
	return keep
}

// sortIndexesKept 返回命中的行下标按 sortOrder 稳定排序的结果；无排序或无效
// 排序列时保持原行序。与 sortIndexes 同一比较器。
func sortIndexesKept(columns []TableColumn, rows [][]string, sortOrder ui.SortOrder, keep []bool) []int {
	order := make([]int, 0, len(rows))
	for i := range rows {
		if i < len(keep) && keep[i] {
			order = append(order, i)
		}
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

// sortTreeIndexesKept 是 sortTreeIndexes 的过滤版：只在 keep 命中的行里按
// 同层兄弟排序并深度优先前序输出；父与子不互相比较，失败父行的子树已由
// tableFilterKeep 剔除。无排序时保持命中行的原序（与 sortTreeIndexes 一致）。
func sortTreeIndexesKept(columns []TableColumn, rows [][]string, sortOrder ui.SortOrder, parent []int, keep []bool) []int {
	order := make([]int, 0, len(rows))
	for i := range rows {
		if i < len(keep) && keep[i] {
			order = append(order, i)
		}
	}
	less := tableSortLess(columns, rows, sortOrder)
	if less == nil {
		return order
	}
	kids := make([][]int, len(rows))
	roots := make([]int, 0, len(rows))
	for i := range rows {
		if i >= len(keep) || !keep[i] {
			continue
		}
		if p := parent[i]; p >= 0 && p < len(rows) && p < len(keep) && keep[p] {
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
	out := make([]int, 0, len(order))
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
	for _, i := range order {
		if !visited[i] {
			out = append(out, i)
		}
	}
	return out
}

// tableFilterTrigger 构建单列表头的漏斗按钮与锚定在其上的筛选面板（经
// PopoverBase 管理开合 / 外部点击 / Esc / 回焦）。只在 Filters 非空的列调用；
// applied 读取当前已应用值，commit 负责把确认后的草稿值写回 / 回调 / 归页。
func tableFilterTrigger(t *ui.Theme, col TableColumn, colIdx int, open *ui.Signal[bool],
	applied func() []string, commit func(colIdx int, values []string)) ui.Element {
	lc := tableFilterText()
	label := lc.button
	if col.Title != "" {
		label = sprintf(lc.buttonFormat, col.Title)
	}
	active := func() bool { return len(applied()) > 0 }
	btn := ui.ButtonBase().Style(
		style.Width(t.Space(5.5)),
		style.Height(t.Space(5.5)),
		style.Padding(0),
		style.Radius(t.Radius),
		style.NoShrink(true),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Hover(style.Background(internal.FillSecondary(t))),
		style.Pressed(style.Background(internal.FillTertiary(t))),
	).Label(label).HasPopup(ui.PopupMenu)
	btn.OnClick(func() {
		if open.Peek() {
			open.Set(false)
			return
		}
		// 打开前把焦点放到漏斗：PopoverBase 以打开时的焦点作为关闭回焦目标，
		// 这样鼠标点击打开后，Esc / 外部点击 / 确定关闭也能回到漏斗按钮。
		btn.Focus()
		open.Set(true)
	})
	btn.Children(func() {
		Icon(Filter, IconSizeDIP(t.Space(3))).Style(
			style.TextColor(func() style.Color {
				if active() {
					return style.Palette.Accent
				}
				return internal.TextTertiary(t).Alpha(0.65)
			}),
		)
	})
	ui.PopoverBase(btn, open, func(panel ui.Element) {
		tableFilterPanel(t, col, colIdx, open, applied, commit, panel)
	}, ui.Placement{Side: ui.SideBottom, Align: style.End, Offset: t.Space(1)})
	// PopoverBase 在关闭时已把焦点还给打开时的焦点（漏斗），但点击面板外的
	// 空白处会在同一次按下里继续把焦点清成 0。帧末仅在焦点没有被合法接管时
	// 补回漏斗，保证「点击外部空白关闭并回焦按钮」，同时不抢走用户刚点的
	// 排序表头 / 分页按钮 / 面板外其他控件焦点。MyGo 没有公开「当前焦点节点」
	// 的读取接口，这里用公开的焦点判定保守排除：
	//   - btn.Focused()：焦点仍在漏斗；
	//   - ctx.Root().FocusWithin()：焦点在窗口内容里的某个存活元素（排序表头、
	//     分页按钮、其它普通可聚焦控件都算，不依赖文本 / overlay 类型反推）；
	//   - FocusTakesText / FocusSelectsText / FocusInOverlay：文本控件与浮层
	//     （本面板尚在关闭过渡或另一列面板已打开时，焦点在其首项）。
	// 只有以上皆否（焦点确实为 0）才补回漏斗。放到 AfterFrame 而不是 Post：
	// 翻页时 MyGo Dynamic 会在帧内重建页码并在 beforeLayout 恢复焦点，Post 早
	// 于布局会把这段暂时为 0 的焦点误判成「被清空」并抢在前面；帧末布局与
	// Dynamic 回焦都已结束，此时再判定才看得到焦点是否真正无主。
	ctx := ui.Current()
	root := ctx.Root()
	refocus := false
	ui.AfterFrame(func() {
		if !refocus {
			return
		}
		refocus = false
		if open.Peek() || btn.Focused() || ctx.FocusTakesText() || ctx.FocusSelectsText() || ctx.FocusInOverlay() || root.FocusWithin() {
			return
		}
		btn.Focus()
	})
	ui.Watch(open.Get, func(on, prev bool) {
		if on || !prev {
			return
		}
		refocus = true
	})
	return btn
}

// tableFilterPanel 构建筛选浮层内容：默认多选复选列表，FilterSingle=true 的列
// 改为 RoleRadio（容器 RoleRadioGroup 带同名筛选按钮朗读名、不是 Tab 停靠）
// （草稿信号，仅面板打开期间存在；关闭即丢弃，所以 Esc / 外部点击天然回到已
// 应用值）、底部重置（只清草稿）/ 确定（提交草稿 -> commit -> 关闭）。键盘
// ↑↓ / Home / End 移焦点；多选 Space 由复选按钮默认激活、Enter 由本面板显式
// 切换（RoleCheckBox 的 Enter 默认留给窗口）；单选 Space/Enter 均按 Radio 语义
// 选择（已选项不变），Tab 走焦点顺序，Esc 由 PopoverBase 关闭并回焦漏斗。
func tableFilterPanel(t *ui.Theme, col TableColumn, colIdx int, open *ui.Signal[bool],
	applied func() []string, commit func(colIdx int, values []string), panel ui.Element) {
	lc := tableFilterText()
	single := tableFilterIsSingle(col)
	items := col.Filters
	if single {
		// 单选面板按 Value 折叠重复条目（保留首条 Label），避免同一
		// RoleRadioGroup 内多个 RoleRadio 同时 Checked；多选仍走原条目列表。
		items = tableFilterSingleItems(items)
	}
	search := col.FilterSearch && len(col.Filters) > 0
	treeMode := tableFilterIsTree(col)
	var treeModel *tableFilterTreeModel
	var treeChecked, treeExpanded *ui.Set[string]
	var treeSel *ui.Signal[string]
	if treeMode {
		treeModel = tableFilterTreeBuild(col.Filters)
		treeChecked = ui.NewSet[string]()
		// 对齐上游 FilterDropdown tree 的 defaultExpandAll：每次打开默认全展开。
		treeExpanded = ui.NewSet[string](treeModel.branchKeys...)
		// 活动行观察信号：Tree 的键盘/点击选择会写回 TreeSelected；监听它把
		// 当前活动行滚入树视口（与勾选是两套独立状态）。
		treeSel = ui.NewSignal("")
	}
	var query *ui.Signal[string]
	if search {
		// 查询信号与面板同生命周期：每次打开新建为空，关闭/重开不残留。
		query = ui.NewSignal("")
	}
	groupLabel := lc.button
	if col.Title != "" {
		groupLabel = sprintf(lc.buttonFormat, col.Title)
	}
	panel = internal.PopupPanel(t, panel)
	panel.Label(lc.title)
	minW := t.Space(30)
	if treeMode {
		// 树形多选需要容纳层级缩进：沿用扁平面板的 120 会在第 4 层把复选框/标题
		// 裁到面板右缘之外（320 窄窗更明显）。树模式最小宽度 224（标准档），
		// 面板仍由 PopoverBase 在窄窗内钳位/贴边，不越窗；扁平/单选取旧 120。
		minW = t.Space(56)
	}
	panel.Style(style.MinWidth(minW), style.Overflow(style.Clip))
	// 打开面板时从当前已应用值初始化草稿（受控读 / 内部信号）。
	draft := ui.NewSignalFunc(tableNormalizeFilterValues(col, applied()), slices.Equal)
	if treeMode {
		tableFilterTreeSyncChecked(treeModel, treeChecked, draft.Peek())
	}
	if col.FilteredValues != nil {
		// 受控值在面板打开期间被外部改写时，把草稿同步回当前已应用值（未确认
		// 的临时勾选丢弃），使勾选态始终来自 FilteredValues（对齐 antd 的
		// useEffect([propFilteredKeys, mergedVisible])）。
		ui.WatchFunc(func() []string {
			return tableNormalizeFilterValues(col, applied())
		}, func(v, _ []string) {
			if treeMode {
				tableFilterTreeSyncChecked(treeModel, treeChecked, v)
			}
			draft.Set(tableCloneFilterValues(v))
		}, slices.Equal)
	}
	var searchField, searchInput ui.Element
	var rowEls []ui.Element
	var treeAllRow, treeHost, confirmBtn ui.Element
	toggleTreeAll := func() {
		all, _ := tableFilterTreeAllState(treeModel, treeChecked)
		unknown := tableFilterTreeUnknownValues(treeModel, draft.Peek())
		if all {
			// 全选→全不选：清全部内部 Key；未知尾值保留在草稿中（不显示树勾选）。
			treeChecked.Clear()
			draft.Set(append([]string{}, unknown...))
			return
		}
		// 未全选/半选→全选所有可选树值；纯分组/重复节点不作为 Value，未知尾值保留。
		treeChecked.Replace(treeModel.selectableKeys...)
		vals := make([]string, 0, len(treeModel.selectableValues)+len(unknown))
		vals = append(vals, treeModel.selectableValues...)
		vals = append(vals, unknown...)
		draft.Set(vals)
	}
	treeOnCheck := func(checkedKeys, _ []string) {
		if !treeMode {
			return
		}
		vals := tableFilterTreeValuesFromChecked(treeModel, checkedKeys)
		vals = append(vals, tableFilterTreeUnknownValues(treeModel, draft.Peek())...)
		draft.Set(vals)
	}
	if query != nil {
		// 关闭（确定/Esc/外部点击）也把查询清空，避免关闭过渡期间极快重开时
		// 复用旧查询；打开期间查询只由输入框/Reset 修改。
		ui.Watch(open.Get, func(on, _ bool) {
			if !on && query.Peek() != "" {
				query.Set("")
			}
		})
	}
	// buildRows 把给定可见选项构建为面板行并接到草稿：值始终来自可见项自身的
	// Value（不按 items 下标反查），单选去重/搜索子集下点击与键盘映射都正确。
	buildRows := func(visible []TableFilterItem) []ui.Element {
		rows := make([]ui.Element, 0, len(visible))
		for _, it := range visible {
			item := it
			label := tableFilterItemLabel(item)
			value := item.Value
			rowRole := ui.RoleCheckBox
			if single {
				rowRole = ui.RoleRadio
			}
			row := ui.ButtonBase().Style(
				style.Width(style.Fill),
				style.MinHeight(t.Space(8)),
				style.Padding(t.Space(1.25), t.Space(3)),
				style.Radius(internal.ControlRadius(t, Small)),
				style.Gap(t.Space(2)),
				style.Align(style.Center),
				style.Justify(style.Start),
				style.Hover(style.Background(internal.FillTertiary(t))),
			).Role(rowRole).Label(label).Group().Checked(func() bool {
				return slices.Contains(draft.Get(), value)
			})
			row.Children(func() {
				if single {
					tableRadioFace(t, func() bool {
						return slices.Contains(draft.Get(), value)
					})
				} else {
					tableCheckboxFace(t, func() bool {
						return slices.Contains(draft.Get(), value)
					}, func() bool { return false })
				}
				ui.Text(label).Style(
					style.TextColor(style.Palette.Text),
					style.FontSize(t.FontSize),
					style.SingleLine(true),
					style.Grow(1),
				).AccessHidden(true)
			})
			rows = append(rows, row)
		}
		rowEls = rows
		for i := range rows {
			value := visible[i].Value
			rows[i].OnClick(func() {
				draft.Set(tableToggleFilterValue(col, draft.Peek(), value))
			})
			rows[i].OnKey(func(k ui.KeyEvent) bool {
				if k.Mods != 0 {
					return false
				}
				move := func(to int) { rows[to].Focus() }
				switch k.Key {
				case ui.KeyDown:
					if search && i == len(rows)-1 {
						// 搜索面板里搜索框与可见项组成一个循环：末项 ↓ 回搜索框。
						searchInput.Focus()
						return true
					}
					move((i + 1) % len(rows))
					return true
				case ui.KeyUp:
					if search && i == 0 {
						searchInput.Focus()
						return true
					}
					move((i + len(rows) - 1) % len(rows))
					return true
				case ui.KeyHome:
					move(0)
					return true
				case ui.KeyEnd:
					move(len(rows) - 1)
					return true
				case ui.KeySpace:
					if !single {
						// 旧多选保持由复选按钮默认 Space 激活，零变化。
						return false
					}
					if !k.Repeat {
						draft.Set(tableToggleFilterValue(col, draft.Peek(), value))
					}
					return true
				case ui.KeyEnter:
					if !k.Repeat {
						draft.Set(tableToggleFilterValue(col, draft.Peek(), value))
					}
					return true
				}
				return false
			})
		}
		if !search && len(rows) > 0 {
			rows[0].AutoFocus()
		}
		return rows
	}
	panel.Children(func() {
		if treeMode {
			if len(treeModel.selectableValues) == 0 {
				// 整棵树没有任何可选 Value（空树/全空分组/重复叶）：显示现有
				// Locale.NoMatches 空态；没有全选行/树节点。
				ui.Text(lc.noMatches).Style(
					style.Padding(t.Space(3)),
					style.TextColor(internal.TextTertiary(t)),
					style.FontSize(t.FontSize),
					style.SingleLine(true),
				)
			} else {
				list := ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(1)))
				list.Children(func() {
					// 顶部全选行：可达三态 RoleCheckBox（树内子复选框受 MyGo
					// RoleTreeItem presentational 边界不在无障碍树中，见
					// TableColumn.FilterMode 与 TreeCheckable 说明）。
					treeAllRow = ui.ButtonBase().Style(
						style.Width(style.Fill),
						style.MinHeight(t.Space(8)),
						style.Padding(t.Space(1.25), t.Space(3)),
						style.Radius(internal.ControlRadius(t, Small)),
						style.Gap(t.Space(2)),
						style.Align(style.Center),
						style.Justify(style.Start),
						style.Hover(style.Background(internal.FillTertiary(t))),
					).Role(ui.RoleCheckBox).Label(lc.selectAll).
						Checked(func() bool {
							all, _ := tableFilterTreeAllState(treeModel, treeChecked)
							return all
						}).
						AccessMixed(func() bool {
							_, mixed := tableFilterTreeAllState(treeModel, treeChecked)
							return mixed
						})
					treeAllRow.Children(func() {
						tableCheckboxFace(t, func() bool {
							all, _ := tableFilterTreeAllState(treeModel, treeChecked)
							return all
						}, func() bool {
							_, mixed := tableFilterTreeAllState(treeModel, treeChecked)
							return mixed
						})
						ui.Text(lc.selectAll).Style(
							style.TextColor(style.Palette.Text),
							style.FontSize(t.FontSize),
							style.SingleLine(true),
							style.Grow(1),
						).AccessHidden(true)
					})
					treeAllRow.OnClick(func() { toggleTreeAll() })
					treeAllRow.OnKey(func(k ui.KeyEvent) bool {
						if k.Mods != 0 {
							return false
						}
						switch k.Key {
						case ui.KeySpace, ui.KeyEnter:
							if !k.Repeat {
								toggleTreeAll()
							}
							return true
						case ui.KeyDown:
							if treeHost.Valid() {
								treeHost.Focus()
							}
							return true
						}
						return false
					})
					treeAllRow.AutoFocus()
					// 树区固定高度视口，长树/深层缩进在内部滚动，不撑出面板；
					// 使用 ScrollView（与扁平面板一致）承载滚动语义。
					treeBox := ui.ScrollView().Style(
						style.Width(style.Fill),
						style.MaxHeight(t.Space(66)),
					)
					treeBox.Children(func() {
						treeHost = Tree(treeModel.nodes,
							TreeCheckable(),
							TreeChecked(treeChecked),
							TreeExpanded(treeExpanded),
							TreeOnCheck(treeOnCheck),
							TreeSelected(treeSel),
							treeCheckRowClick(),
						)
						// 键盘 ↑↓/Home/End 只移动 List 的活动/选中行，不会让外层
						// ScrollView 自动滚动。TreeSelected 写回后按当前展开集合
						// 计算可见行下标（固定行高），用公开 Element.Reveal 把该
						// 行矩形滚入最近树视口；折叠隐藏旧活动行时回退首可见行。
						ui.Watch(treeSel.Get, func(v, _ string) {
							if !treeHost.Valid() {
								return
							}
							b := treeHost.Bounds()
							if b.W <= 0 || b.H <= 0 {
								return
							}
							idx, ok := tableFilterTreeVisibleIndex(treeModel, treeExpanded, v)
							if !ok {
								idx = 0
							}
							rowH := treeRowHeight(t, internal.SizeMiddle)
							treeHost.Reveal(ui.Rect{X: 0, Y: float32(idx) * rowH, W: b.W, H: rowH})
						})
					})
				})
			}
		} else if len(col.Filters) == 0 {
			ui.Text(lc.empty).Style(
				style.Padding(t.Space(3)),
				style.TextColor(internal.TextTertiary(t)),
				style.FontSize(t.FontSize),
				style.SingleLine(true),
			)
		} else {
			if search {
				// 搜索输入框（antd FilterSearch）：面板顶部、占位 Locale.Search、
				// 前缀搜索图标（colorTextDisabled）、下边框分隔；宽度遵循上游
				// search 输入 min-width 140（外层 paddingXS 8，面板随之变宽）。
				searchLabel := lc.search
				if col.Title != "" {
					searchLabel = sprintf("%s %s", lc.search, col.Title)
				}
				searchRow := ui.Row().Style(
					style.Width(style.Fill),
					style.Padding(t.Space(2)),
					style.BorderWidth(0, 0, 1, 0),
					style.BorderColor(internal.BorderSecondary(t)),
					style.Align(style.Center),
				)
				searchRow.Children(func() {
					searchField = TextInput(query,
						Placeholder(lc.search),
						AriaLabel(searchLabel),
						InputPrefix(func() {
							Icon(Search, IconSizeDIP(t.Space(4)), IconColor(internal.TextDisabled(t)))
						}),
						captureTextInput(&searchInput),
					)
					searchField.Style(style.Width(style.Fill), style.MinWidth(t.Space(35)))
					searchField.OnKey(func(k ui.KeyEvent) bool {
						if k.Mods != 0 {
							return false
						}
						switch k.Key {
						case ui.KeyDown:
							if len(rowEls) > 0 {
								rowEls[0].Focus()
								return true
							}
						case ui.KeyUp:
							if len(rowEls) > 0 {
								rowEls[len(rowEls)-1].Focus()
								return true
							}
						}
						return false
					})
					searchInput.AutoFocus()
				})
			}
			// antd tableFilterDropdownHeight=264（t.Space(66)）：选项多时列表内
			// 滚动，底部按钮固定；窄窗 / 矮窗由 PopoverBase 的 layer 自动翻转、
			// 贴边与限高，面板本身裁掉溢出。
			scroll := ui.ScrollView().Style(style.Width(style.Fill), style.MaxHeight(t.Space(66)))
			scroll.Children(func() {
				list := ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(1)))
				if single {
					// 仅单选列加 RadioGroup 命名容器；本身不可聚焦，不新增 Tab
					// 停靠，也不是 FocusGroup（↑↓/Home/End 仍由下方行显式处理，
					// 保持与旧多选面板相同的键盘/Tab 行为）。
					list.Role(ui.RoleRadioGroup).Label(groupLabel)
				}
				list.Children(func() {
					if !search {
						// 未启用搜索：旧静态行列表路径，节点/键盘/焦点逐字节不变。
						buildRows(items)
						return
					}
					// 启用搜索：仅可见项存在并进入焦点顺序；查询只驱动这个列表，
					// 不改 draft（隐藏已选项仍保留），也不改表格过滤/回调。
					ui.Dynamic(func() {
						q := query.Get()
						visible := make([]TableFilterItem, 0, len(items))
						for _, it := range items {
							if tableFilterSearchKeep(col, q, it) {
								visible = append(visible, it)
							}
						}
						if len(visible) == 0 {
							rowEls = nil
							ui.Text(lc.noMatches).Style(
								style.Padding(t.Space(3)),
								style.TextColor(internal.TextTertiary(t)),
								style.FontSize(t.FontSize),
								style.SingleLine(true),
							)
							return
						}
						buildRows(visible)
					})
				})
			})
		}
		footer := ui.Row().Style(
			style.Width(style.Fill),
			style.Justify(style.SpaceBetween),
			style.Align(style.Center),
			style.Padding(t.Space(1.75), t.Space(2)),
			style.BorderWidth(1, 0, 0, 0),
			style.BorderColor(internal.BorderSecondary(t)),
		)
		footer.Children(func() {
			// 重置：清空草稿但不应用（上游 reset 也只 setFilteredKeys([])，
			// 仍需点确定才触发过滤）；草稿为空时禁用。启用搜索时同时清空
			// 查询（仍只清草稿、不回调），焦点交给稳定的搜索框，避免查询
			// 过滤后旧首项已不在可见列表里。
			reset := ui.ButtonBase().Style(
				style.Height(t.Space(6)),
				style.Padding(0, t.Space(2)),
				style.Radius(t.Radius),
				style.Align(style.Center),
				style.Justify(style.Center),
				style.TextColor(func() style.Color {
					if len(draft.Get()) == 0 {
						return internal.TextDisabled(t)
					}
					return style.Palette.Accent
				}),
				style.When(func() bool { return len(draft.Get()) > 0 },
					style.Hover(style.TextColor(HoverColor(t, t.Accent))),
					style.Pressed(style.TextColor(ActiveColor(t, t.Accent))),
				),
			).Label(lc.reset).Disabled(func() bool { return len(draft.Get()) == 0 })
			reset.OnClick(func() {
				if len(draft.Peek()) > 0 {
					draft.Set([]string{})
				}
				if treeMode {
					// 树形草稿：清空内部 Key 集合与未知尾值（draft 已置空），
					// 全选行回到未选；不回调、不关闭，仍需确定才应用。
					treeChecked.Clear()
				}
				if query != nil && query.Peek() != "" {
					query.Set("")
				}
				// 清空后重置按钮会变为禁用并失去焦点；搜索面板把焦点交给
				// 搜索框（查询已清空，可立即重输），旧路径仍交给首项，键盘
				// 用户可以继续 Tab / ↑↓ 操作，不至于掉出面板。
				if search {
					searchInput.Focus()
				} else if treeMode {
					if treeAllRow.Valid() {
						treeAllRow.Focus()
					} else if confirmBtn.Valid() {
						confirmBtn.Focus()
					}
				} else if len(rowEls) > 0 {
					rowEls[0].Focus()
				}
			})
			reset.Children(func() {
				ui.Text(lc.reset).Style(style.FontSize(internal.ControlFont(t, Small)), style.SingleLine(true))
			})
			confirmBtn = Button(lc.confirm, Primary(), Size(Small), OnClick(func() {
				next := tableNormalizeFilterValues(col, draft.Peek())
				commit(colIdx, next)
				open.Set(false)
			}))
		})
		if treeMode && len(treeModel.selectableValues) == 0 && confirmBtn.Valid() {
			// 空树没有全选行/树焦点站，初始焦点落确定的可用按钮，保持 Esc/
			// Tab/关闭回焦稳定（Reset 可能因未知尾值草稿而启用，但确定始终可用）。
			confirmBtn.AutoFocus()
		}
	})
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

// tableRadioFace 绘制筛选面板单选列的 antd 风格 16px 单选圆圈：未选为容器
// 色底 + 常规描边（悬停/组悬停描边转主色）；已选为主色实圆 + 白色内点
// （悬停转 colorPrimaryHover）。只用于 FilterSingle=true 的面板项；旧多选仍走
// tableCheckboxFace，像素/节点完全不变。
func tableRadioFace(t *ui.Theme, checked func() bool) ui.Element {
	unchecked := func() bool { return !checked() }
	ring := ui.Box().Style(
		style.Width(t.Space(4)),
		style.Height(t.Space(4)),
		style.Radius(t.Space(2)),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.NoShrink(true),
		style.BorderWidth(1),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true}),
		style.When(unchecked,
			style.Background(t.Surface),
			style.BorderColor(t.Border),
			style.Hover(style.Background(t.Surface), style.BorderColor(t.Accent)),
			style.GroupHover(style.BorderColor(t.Accent)),
		),
		style.When(checked,
			style.Background(t.Accent),
			style.BorderColor(t.Accent),
			style.Hover(style.Background(HoverColor(t, t.Accent)), style.BorderColor(style.Transparent)),
			style.GroupHover(style.Background(HoverColor(t, t.Accent)), style.BorderColor(style.Transparent)),
		),
	)
	ring.Children(func() {
		ui.Dynamic(func() {
			if checked() {
				ui.Box().Style(
					style.Width(t.Space(1.5)),
					style.Height(t.Space(1.5)),
					style.Radius(t.Space(0.75)),
					style.Background(white),
				).Children(func() {})
			}
		})
	})
	return ring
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
