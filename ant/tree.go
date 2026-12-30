package ant

import (
	"math"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// antd tree/style/index.js 的 CSS transition：node-content-wrapper 声明
// all 200ms（hover/selected 背景），switcher 声明 all 300ms（hover 底）。
// 两处都没写 timing-function → CSS 默认 ease；本库对应外层 Row 悬停、内层
// 选中胶囊和 switcher 的 GroupHover/When 状态变化。
var (
	treeNodeColorMotion     = ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}
	treeSwitcherColorMotion = ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}
	// 展开箭头：antd tree/style/index.js:18-24 对 switcher-icon svg 声明
	// transition: transform 300ms（缺省 CSS ease）；折叠时 rotate(-90deg)。
	treeSwitcherArrowMotion = ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}
)

// TreeNode 树节点（antd Tree 的 treeData 项）。
type TreeNode struct {
	// Label 节点文字。
	Label string
	// Key 节点标识（TreeOnSelect 回调的参数、TreeSelected 绑定的值），留空时
	// 用 Label。同一棵树内须唯一：展开状态按 Key 记忆，重复的 Key 会共享展开状态。
	Key string
	// Children 子节点；非空时渲染为可展开分支，空时为叶子。
	Children []TreeNode
	// Disabled 禁用该节点的复选框（antd TreeNode.disabled 的勾选语义）：复选框
	// 显示禁用灰态，鼠标点击、复选框自身按键与树上 Space 都不会切换它；复选框
	// 元素另绑定 RoleCheckBox / Checked / AccessMixed / Disabled / Label；但 MyGo
	// 自 v1.0.0-beta.14 起把 RoleTreeItem 的子节点视为 presentational（beta.19 复核仍存在），这些节点
	// 不进入无障碍树（见 TreeCheckable 说明）。它不参与父/子勾选传导：父勾选/取消
	// 只作用于经未禁用节点可达的后代（遇到禁用节点即停止，不进入其子树）；由未
	// 禁用子节点推导父节点全选/半选时忽略禁用子节点；禁用节点自身只能由
	// TreeChecked 的 Set 显式勾选，之后父操作不会清掉它（除非显式移除），也不会
	// 自动把它带为全选/半选。
	// 本库只禁用勾选：节点标题仍按 TreeBase 既有行为可选中、可展开/折叠（antd
	// 的 node.disabled 还会禁止选中，本库未改既有选择模型）。未开启
	// TreeCheckable 时该字段不产生任何影响。
	Disabled bool
	// Icon 节点标题前的自定义图标（SVG 源码，如 Star / Heart / Folder 等图标
	// 常量）。只在该节点有非空且能解析的 SVG 时显示：图标占 24px 槽（随主题
	// Spacing 缩放）居中，位于展开箭头、复选框之后，标题文字之前，选中/悬停
	// 胶囊会连同图标一起罩住；空字符串或解析失败时不占位且不显示占位符（回落
	// 到旧外观）。它对应 antd showIcon + 节点 icon 的逐节点形态：与 antd 不同，
	// 本库没有全局 showIcon 开关，写了 Icon 即显示；装饰图标不增加可见文案或
	// 新的无障碍角色。未开启 TreeCheckable 时顺序仍是箭头 → 图标 → 标题。
	Icon string
}

// TreeOption 定制 Tree。
type TreeOption func(*treeConfig)

type treeConfig struct {
	onSelect      func(key string)
	selected      *ui.Signal[string] // 当前选中节点（antd selectedKeys）
	defaultExpand bool
	size          internal.SizeKind // 仅由 TreeSelect 按自己的 Size 档传入；Tree 默认 Middle
	// controlled 非 nil 时由调用方用一个信号统一控制全部分支的展开状态
	// （「全部展开 / 全部折叠」开关；antd 的 expandedKeys 是逐节点 Key 列表，
	// 这里是简化形态）。
	controlled *ui.Signal[bool]
	// expanded 逐节点展开集合（MyGo 1.0 的 *ui.Set[string]）；nil 时由控件自管。
	expanded *ui.Set[string]
	// activate 仅由 TreeSelect 传入：TreeBase 的 OnActivate（Enter / 双击）触发时
	// 调用，用来提交键盘高亮的行并收起浮层（普通 Tree 不用）。
	activate func(key string)
	// checkRowClick 仅 TreeSelectChecked 通过私有 treeCheckRowClick 传入（须
	// 同时开 checkable）：点击整行（复选框与 switcher 自己的命中区除外）或
	// Enter 切换该行勾选，不展开、不触发 TreeOnSelect 的提交；Tree 默认路径
	// 与旧 TreeSelect 不受影响（默认 false）。
	checkRowClick bool
	// checkable 开启三态复选框（默认关，TreeSelect 不传）。
	checkable bool
	// checkStrictly 父子勾选完全解耦（默认 false，父子全选/半选传导）。
	checkStrictly bool
	// checked 受控的「全选节点」集合（antd checkedKeys）；nil 时控件自管。
	checked *ui.Set[string]
	// onCheck 用户经复选框或 Space 改选后的回调；程序写 Set 不触发。
	onCheck func(checked, halfChecked []string)
	// showLine 显示 antd showLine 的树连接线（默认关）。
	showLine bool
	// switcherIcon 自定义分支节点的展开/折叠图标（叶子不调用）。
	switcherIcon func(expanded bool) ui.Element
	// blockNode 让标题胶囊填满行剩余宽度（antd blockNode，默认关）。
	blockNode bool
	// titleRender 替换节点标题内容（antd Tree / rc-tree titleRender）；nil 时
	// 走旧 ui.Text(n.Label) 路径。
	titleRender func(n TreeNode) ui.Element
	// leafIcon 在 showLine 下替换叶子短横线的自定义 SVG。
	leafIcon string
}

// TreeOnSelect 节点选中回调：用户点击行、方向键移动选中（TreeBase.Select）时
// 触发；触发前选中绑定已写成被选节点的 Key。程序化写 TreeSelected 不会触发。
// 分支的切换展开由独立 switcher 命中区 / Enter 触发，不改变选中。
func TreeOnSelect(fn func(key string)) TreeOption {
	return func(c *treeConfig) { c.onSelect = fn }
}

// TreeSelected 绑定当前选中节点的 Key（antd selectedKeys），选中项为主色浅底 + 正文色文字。
// v2 起绑定为 *ui.Signal[string]（v1 为 *string）。
func TreeSelected(key *ui.Signal[string]) TreeOption { return func(c *treeConfig) { c.selected = key } }

// TreeDefaultExpand 分支默认展开（antd Tree 的 defaultExpandAll）。
// 首帧即展示层级关系；用户折叠后仍以用户操作为准。仅在未传 TreeExpanded 时
// 生效（控件用分支 Key 直接构造初始展开集合）；与 TreeAllExpanded 同传时以
// 后者为准。
func TreeDefaultExpand() TreeOption {
	return func(c *treeConfig) { c.defaultExpand = true }
}

// TreeAllExpanded 受控的「全部展开 / 折叠」开关：由调用方持有一个布尔信号
// 统一控制全部分支的展开状态，用户点击分支不再单独切换，适合「展开全部 /
// 折叠全部」工具按钮场景。注意它是单一布尔（antd 的 expandedKeys 是逐节点 Key
// 列表，这里做了简化）；与 TreeDefaultExpand 同传时以本选项为准。
// v2 起绑定为 *ui.Signal[bool]（v1 为 *bool）。
func TreeAllExpanded(open *ui.Signal[bool]) TreeOption {
	return func(c *treeConfig) { c.controlled = open }
}

// TreeExpanded 逐节点展开集合（antd Tree 的 expandedKeys）：传入
// `ui.NewSet[string]()` 后，应用可读取或修改哪些分支展开，用户点击分支也会
// 写回该集合；此时 TreeDefaultExpand 不再生效（以传入集合的初始内容为准）。
// 未传时展开状态由控件内部持有。与 TreeAllExpanded 同传时，由该布尔信号统一
// 驱动本集合（true = 全部分支展开）。
func TreeExpanded(set *ui.Set[string]) TreeOption {
	return func(c *treeConfig) { c.expanded = set }
}

// TreeCheckable 在每个节点标题左侧显示三态复选框（antd Tree checkable），默认
// 关闭；不传时整棵树的渲染、交互、无障碍与旧版完全一致。开启后节点内容顺序为
// 展开箭头 → 复选框 → 标题（标题左移 16px 方块 + 4px 间距，共 +20px）。复选框是
// 独立命中区，点击只切换勾选，不改变 Tree 选中、不展开、不触发 TreeOnSelect；
// 点击标题/行仍只按既有行为选择/展开，不改勾选。
//
// 非严格模式（默认）下勾选一个节点会连带勾选其下所有可勾选后代；取消会连带
// 取消；叶子变化向上重算父分支的全选/半选/未选。半选节点点击（或树聚焦时按
// Space）变为全选；再点已全选节点则取消。TreeNode.Disabled 的节点不参与传导，
// 也不能被用户切换。
//
// 复选框元素设置 RoleCheckBox + Checked / AccessMixed / Disabled + Label（节点
// Label），不增加 Tab 停靠点（Tab 仍只把树作为一个焦点站）：鼠标点击复选框会把
// 键盘焦点移到该复选框，Space / Enter 切换它；树自身聚焦时 Space 切换当前 active
// 节点（带修饰键不处理）。
//
// 无障碍边界：MyGo v1.0.0-beta.14 引入（beta.19 复核仍在）的 presentational(RoleTreeItem)=true 将树节点的
// 子元素视为 presentational，因此上述复选框的角色/Checked/Mixed/Disabled 当前
// 不会出现在 Tester.AccessAll / AccessByRole 或平台无障碍树里（只暴露 RoleTree /
// RoleTreeItem 的 Selected / Expanded / 焦点）；待 MyGo 允许 TreeItem 子节点后
// 这些绑定即可生效。树原有 RoleTree / RoleTreeItem / Selected / Expanded / 焦点环 /
// 键盘说明保持不变。
func TreeCheckable() TreeOption {
	return func(c *treeConfig) { c.checkable = true }
}

// TreeCheckStrictly 设置父子勾选是否完全解耦（antd Tree checkStrictly，默认
// false）。true 时勾选/取消只改当前节点：父勾选不带后代、子勾选不影响父，也不
// 产生半选；OnCheck 的 halfChecked 恒为空切片，checked 即 Set 的实际成员。
// Disabled 仍只禁止用户切换该节点的复选框（Set 仍可显式包含它）。
func TreeCheckStrictly(strict bool) TreeOption {
	return func(c *treeConfig) { c.checkStrictly = strict }
}

// TreeChecked 受控的「全选节点」集合（对齐 antd checkedKeys 的数组形态：叶子与
// 完全选中的父分支；半选父分支不写入，由树结构实时推导）。传入后用户勾选/取消
// 会把规范化后的完整 checked 集合写回该 Set；外部修改 Set 立即刷新复选框/半选，
// 但不触发 TreeOnCheck。未传或传 nil 时控件内部管理一个初始为空的 Set（与
// TreeExpanded 一样随视图重建重置），用户操作后仍会调用 TreeOnCheck。
//
// 非严格模式的初始/外部写入：显示状态由 Set 成员加树结构按与 antd conductCheck
// 相同的规则归一化——Set 含父分支 Key 时其所有可勾选后代也显示全选；全部可勾选
// 子节点已选（或被父带选）时父分支自动显示全选；部分子节点已选/半选时父分支
// 显示半选。控件不会在程序写 Set 时就改写它；第一次用户改选后写回的是包含所有
// 全选后代的完整集合。严格模式不归一化，Set 成员就是实际勾选。
//
// Set 中不存在于当前树的 Key 会被忽略（不显示、不出现在回调里，并在下一次用户
// 写回时剔除）。TreeNode.Disabled 规则见 TreeNode.Disabled 的说明。
func TreeChecked(set *ui.Set[string]) TreeOption {
	return func(c *treeConfig) { c.checked = set }
}

// TreeOnCheck 用户经复选框或 Space 改选后的回调，每次改选触发一次（改选前已把
// 新集合同步写回 TreeChecked 的 Set）。checked 为全选节点 Key（叶子与完全选中的
// 父分支，含被传导选中的后代），halfChecked 为半选父分支 Key；两者都是按树前序
// （先父后子、兄弟按 Children 顺序）排列的独立切片副本，空时是非 nil 的空切片。
// 严格模式（TreeCheckStrictly(true)）下 halfChecked 恒为空，checked 为 Set 成员。
// 程序化修改 TreeChecked 的 Set 不触发；Disabled 节点被用户点击也不触发。
// 未传时安全（不回传）。
func TreeOnCheck(fn func(checked, halfChecked []string)) TreeOption {
	return func(c *treeConfig) { c.onCheck = fn }
}

// TreeShowLine 显示 antd showLine 的树连接线（默认关；不传时渲染与旧版完全
// 一致）。开启后按当前可见行绘制：
//   - 每个祖先缩进层级画一条 1px 竖线，位置在所有行 switcher 槽的中心
//     （标准档 24px 槽的中心；与缩进、switcher 对齐，紧凑档随 t.Space(6) 缩放）；
//     该祖先在兄弟中是最后一个时，其竖线按 antd indent-unit-end 规则隐藏。
//   - 叶子节点在自身 switcher 槽画短竖线 + 向右（RTL 为向左）的短横线；叶子是
//     最后一个兄弟时短竖线只到行中线，否则贯穿整行，与下一行接续。分支不画
//     叶子线，而在 switcher 槽显示 antd 的 ± 方框（展开为减号，折叠为加号）；
//     提供 TreeSwitcherIcon 时由自定义图标取代 ± 方框。
//   - 子节点折叠后其行不构建，连接线随行消失，不会残留；线画在行背景之后、
//     行内子元素之前（主题 Border token，亮色 #d9d9d9 / 暗色 #424242），
//     不遮标题胶囊的悬停/选中底、复选框和焦点环，也不进入无障碍树（纯绘制，
//     不多出节点）。RTL 下按 MyGo 的逻辑起始边镜像到右侧；线只画在行内，并与
//     绘制时的可见区（p.Visible：滚动容器/裁剪区）求交，固定高度容器滚动时不
//     越出树视口。
//   - TreeLeafIcon 提供可解析 SVG 时，叶子槽显示该图标并取代叶子线；空串或
//     解析失败回落叶子线。
//
// 与 antd 的差异：本库只画连接线与叶子线（默认相当于 showLeafIcon:false），
// 不提供 showLeafIcon:true 的内置文件图标；未实现 draggable 与 loadData 的
// loading 图标。showLine 的父行本身不画贯穿其中心的线（与 antd 一致，父行是
// ± 方框），竖线只出现在子行的缩进层级与叶子槽中。
func TreeShowLine() TreeOption {
	return func(c *treeConfig) { c.showLine = true }
}

// TreeSwitcherIcon 为有子节点的分支节点替换默认展开/折叠图标视觉（antd
// switcherIcon 的渲染函数形态；默认 nil 时保持当前配置的默认视觉）。fn 收到该
// 分支当前是否展开，并在展开状态变化时重新调用以重建节点（可在展开/折叠返回
// 不同图标）；叶子节点不调用 fn，仍保留原 switcher 占位。fn 为 nil 或返回零值
// ui.Element 时回落到默认视觉：未开 TreeShowLine 是 12px Right 旋转箭头，开启
// TreeShowLine 是 ± 方框（始终响应展开状态）。自定义视觉不自动旋转、不强制
// 尺寸；请传纯视觉节点（含自身命中块的节点会先截获指针，可能挡住 switcher 的
// 展开切换）。
//
// 外层 switcher 的 24px 槽（紧凑档随主题缩放）、悬停底、独立命中区（点击只
// 切换展开、不选中）、展开集合/受控展开、禁用节点照常可展开、键盘与无障碍
// 语义全部保持不变；读屏不会多出节点。
func TreeSwitcherIcon(fn func(expanded bool) ui.Element) TreeOption {
	return func(c *treeConfig) { c.switcherIcon = fn }
}

// TreeBlockNode 开启 antd blockNode 的整块节点外观（默认关；不传时保持旧标题
// 胶囊）。开启后每行标题胶囊（悬停底、选中底、键盘焦点环所罩的节点内容区）
// 从标题起点向右填满该行剩余宽度（RTL 下向左填满），行高、缩进、switcher 与
// 复选框位置不变；文本仍单行并在宽度不足时以省略号收尾，不溢出到行外。开启
// TreeCheckable 时胶囊从复选框（switcher → 复选框 → 标题）之后开始，复选框
// 仍只切换勾选；switcher 独立命中、行点击选择与键盘行为不变；焦点环随整块
// 胶囊外沿绘制。未开启可选内容（图标等）时标题文本与旧版一致。
func TreeBlockNode() TreeOption {
	return func(c *treeConfig) { c.blockNode = true }
}

// TreeTitleRender 自定义节点标题内容的渲染（antd Tree / rc-tree titleRender
// 的 Go 形态）：fn 收到原始 TreeNode（值拷贝），返回有效 ui.Element 时作为该
// 节点标题内容显示；fn 为 nil 或返回零值 ui.Element 时回落到旧的
// ui.Text(n.Label)。不传时走旧路径，像素/行为逐字节不变（旧 hash 不改）。
//
// 只替换“标题内容”节点：TreeNode.Icon（treeNodeIcon）仍在标题之前，不被替换；
// switcher、TreeShowLine 连线/叶子图标、TreeCheckable 复选框、缩进、行高、标题
// 胶囊（内边距/圆角/悬停底/选中底/键盘焦点环）、TreeBlockNode 撑满、RTL 镜像、
// 紧凑/暗色主题仍由原 Tree 容器负责，自定义标题被同一胶囊包住。自定义 Element
// 的颜色、字号、宽度/省略与行内布局由调用方负责；本库不自动套用旧标题的
// TextColor / ControlFont / SingleLine，也不额外加占位或间距。这里仅替换视觉，
// 不改变行点击选择、TreeOnSelect、Tab/键盘、展开/折叠与 switcher 独立命中语义。
//
// fn 调用时机：每次某行被构建/重建时在构建期调用（按行或按节点，可能重复；
// Dynamic、主题切换、数据变化等重建会再次调用；折叠后不可见的节点不调用）。
// 不要把 fn 当作只调一次，也不要依赖或缓存返回 Element 的身份；不要在 option
// 期间预先构造 Element——应在 fn 内用当前主题/上下文创建并返回。fn 返回值若为
// 零值 ui.Element，仍会回退旧文字。
//
// 交互边界：自定义标题内若是 Tag、彩色 Text 等纯视觉节点（自身没有命中块），
// 点击会落回 Tree 行完成选择，分支标题选中、switcher 独立展开的旧语义不变。
// 若放入 Button / Link 等会截获指针的交互块，MyGo 将命中交给最内层命中块，行
// 选择不会同时触发；不要放会截获行点击的交互块，除非接受该语义。
//
// 无障碍：树行 RoleTreeItem 的 RowLabel / 读屏名仍来自 n.Label（复选框 Label
// 同为 n.Label）；自定义标题里的文字不会成为新的读屏名，也不新增角色节点。
// 这是 MyGo v1.0.0-beta.14 引入、beta.19 复核仍存在的 RoleTreeItem 子树 presentational 边界，
// 上游 titleRender 返回的可达文本在本库不进入无障碍树；不承诺与上游完整读屏
// 等价。
func TreeTitleRender(fn func(n TreeNode) ui.Element) TreeOption {
	return func(c *treeConfig) { c.titleRender = fn }
}

// TreeLeafIcon 在 TreeShowLine 开启时用 svg（SVG 源码，即包内图标常量值，如
// File / Folder）替换叶子的短横线（相当于 antd showLine 的 showLeafIcon 自定义
// 节点）。图标在叶子 switcher 槽居中，标准档 16px、跟随 t.Space(4) 缩放，颜色
// 为主题 Text；此时该叶子不再画短横线/短竖线，祖先缩进竖线与分支 ± 方框不变。
// svg 为空或无法解析时回落到默认叶子短横线；未开启 TreeShowLine 时本选项不起
// 作用（叶子仍留空占位）。分支节点仍显示默认 ± 或 TreeSwitcherIcon，不受影响。
func TreeLeafIcon(svg string) TreeOption {
	return func(c *treeConfig) { c.leafIcon = svg }
}

// treeSize 由 TreeSelect 把它收到的 Size 档传给内部的 Tree（Tree 本身不收
// ControlOption，这是包内的尺寸传递，不新增导出 API）。
func treeSize(s internal.SizeKind) TreeOption { return func(c *treeConfig) { c.size = s } }

// treeOnActivate 由 TreeSelect 用来在 Enter / 双击（ui.TreeBase 的 OnActivate）
// 提交当前高亮的行；不新增导出 API。
func treeOnActivate(fn func(key string)) TreeOption {
	return func(c *treeConfig) { c.activate = fn }
}

// treeCheckRowClick 由 TreeSelectChecked 传入：checkable 模式下整行（标题 /
// 行空白）点击与树聚焦时的 Enter 切换当前行勾选，不展开分支、不提交单个
// 选择。普通 Tree 与旧 TreeSelect 不传，默认行为不变。
func treeCheckRowClick() TreeOption {
	return func(c *treeConfig) { c.checkRowClick = true }
}

// treeRowHeight 树行的尺寸档高度：中档 28（既有基线），小 / 大档按档缩放。
func treeRowHeight(t *ui.Theme, s internal.SizeKind) float32 {
	switch s {
	case internal.SizeSmall:
		return t.Space(6)
	case internal.SizeLarge:
		return t.Space(8)
	}
	return t.Space(7)
}

// Tree 树形控件（antd Tree）。与 v1 相同，以 []TreeNode 数据驱动；v2 起基于
// MyGo 1.0 的数据驱动 ui.TreeBase（内部仍是虚拟化列表），保留 antd 外观：
// 节点高 28、每层缩进 24、分支带 12px 展开箭头、标题胶囊最小高 24 内边距
// 0 8px 圆角 6；悬停 nodeHoverBg=controlItemBgHover=colorFillTertiary（t.SurfaceHover），
// 选中 colorPrimaryBg + colorText。
// 选中绑定、展开集合均改为信号/集合（见 TreeSelected / TreeExpanded /
// TreeAllExpanded）。选择与键盘交给 MyGo 的 ui.TreeBase（.Select）：单击行或
// ↑↓/Home/End 选中并移动高亮（带 aria-selected），→/←/Enter 展开/收起分支，
// Tab 只把树作为一个焦点站；点击分支标题只选中、点独立 switcher 只展开。
//
//	chosen := ui.NewSignal("")
//	open := ui.NewSet[string]()
//	ant.Tree([]ant.TreeNode{
//	    {Label: "src", Children: []ant.TreeNode{{Label: "main.go"}}},
//	}, ant.TreeSelected(chosen), ant.TreeExpanded(open),
//	    ant.TreeOnSelect(func(key string) { app.open(key) }))
//
// 可选外观扩展（默认全关，不传时像素/交互与旧版完全一致）：TreeShowLine 画
// antd showLine 的缩进/叶子连接线与 ± 方框；TreeSwitcherIcon 替换分支展开图标；
// TreeBlockNode 让标题胶囊填满行剩余宽度；TreeTitleRender 替换节点标题内容
// （图标仍保留在标题前）；TreeLeafIcon / TreeNode.Icon 显示节点图标。逐项语义、
// 默认值及与 antd 的差异见各自 godoc。
func Tree(nodes []TreeNode, opts ...TreeOption) ui.Element {
	c := ui.Current()
	cfg := &treeConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	selected := cfg.selected
	if selected == nil {
		selected = ui.NewSignal("")
	}
	key := func(n TreeNode) string {
		if n.Key != "" {
			return n.Key
		}
		return n.Label
	}
	children := func(n TreeNode) []TreeNode {
		if len(n.Children) == 0 {
			return nil
		}
		return n.Children
	}
	// 展开集合：优先用调用方的（可观察/可控制）；否则控件自管。
	// TreeDefaultExpand 只在控件自管集合时生效（初始集合直接由分支 Key 构造，
	// 不在视图主体里写信号）；调用方传了 TreeExpanded 时以该集合为准。
	expanded := cfg.expanded
	if expanded == nil {
		if cfg.defaultExpand && cfg.controlled == nil {
			expanded = ui.NewSet(treeBranchKeys(nodes, key)...)
		} else {
			expanded = ui.NewSet[string]()
		}
	}
	if cfg.controlled != nil {
		// 受控：全部分支的展开状态由调用方的布尔信号统一驱动，同步写入集合。
		open := cfg.controlled
		branches := treeBranchKeys(nodes, key)
		ui.Watch(func() bool { return open.Get() }, func(on, _ bool) {
			if on {
				expanded.Replace(branches...)
			} else {
				expanded.Clear()
			}
		})
	}

	// 勾选状态：仅在 TreeCheckable 开启时建立索引/推导 memo，关闭时这段不参与，
	// 原路径（渲染、按键、无障碍）零变化。checkedSet 是显示的真源：非严格模式
	// 下 TreeChecked 的 Set 只提供成员种子，显示状态由 treeCheckFill 按树结构
	// 归一化（含半选）；用户改选后写回完整全选集合并回调。
	var (
		checkInfo   *treeCheckInfo
		checkState  *ui.Memo[treeCheckView]
		checkedSet  *ui.Set[string]
		toggleCheck func(key string)
	)
	if cfg.checkable {
		checkInfo = treeCheckIndex(nodes, key)
		checkedSet = cfg.checked
		if checkedSet == nil {
			checkedSet = ui.NewSet[string]()
		}
		checkState = ui.NewMemoFunc(func() treeCheckView {
			raw := make(map[string]bool, len(checkInfo.keys))
			for _, k := range checkInfo.keys {
				if checkedSet.Has(k) {
					raw[k] = true
				}
			}
			if cfg.checkStrictly {
				return treeCheckStrictView(checkInfo, raw)
			}
			return treeCheckFill(checkInfo, raw)
		}, func(a, b treeCheckView) bool {
			return slices.Equal(a.checkedKeys, b.checkedKeys) && slices.Equal(a.halfKeys, b.halfKeys)
		})
		toggleCheck = func(k string) {
			ent := checkInfo.nodes[k]
			if ent == nil || ent.disabled {
				return
			}
			next := treeCheckToggle(checkInfo, checkState.Peek(), cfg.checkStrictly, k)
			checkedSet.Replace(next.checkedKeys...)
			if cfg.onCheck != nil {
				cfg.onCheck(append([]string{}, next.checkedKeys...), append([]string{}, next.halfKeys...))
			}
		}
	}

	// ui.TreeBase 的 List 自己持有选择：单击行 / 方向键移动选中，并给
	// TreeItem 暴露 aria-selected（TreeRow.Selected）。公开的 TreeSelected 仍是
	// 调用方的真源：把 List 的选择镜像过去，只在用户改动时调用 TreeOnSelect；
	// 程序写 TreeSelected 时反向同步 List 的选择，不触发 TreeOnSelect。
	lastSel := selected.Peek()
	listSel := ui.NewSignal(lastSel)
	suppress := ""
	switcherPick := false
	var switcherTimer func()
	ui.Watch(selected.Get, func(v, _ string) {
		if listSel.Peek() != v {
			suppress = v
			listSel.Set(v)
		}
	})
	first := true
	ui.Watch(listSel.Get, func(v, _ string) {
		if first {
			first = false
			return
		}
		if switcherPick {
			// 点箭头只切换展开：TreeBase 的行点击也会选中该分支，这里把这一次
			// 选择还原回上一值（不触发 TreeOnSelect）。switcherPick 由箭头命中区
			// 自己的 OnPointer 标记（先于 TreeBase 的指针处理器运行）。
			switcherPick = false
			if switcherTimer != nil {
				switcherTimer()
				switcherTimer = nil
			}
			if v != lastSel {
				suppress = lastSel
				listSel.Set(lastSel)
			}
			return
		}
		if suppress == v {
			suppress = ""
			lastSel = v
			return
		}
		lastSel = v
		selected.Set(v)
		if cfg.onSelect != nil {
			cfg.onSelect(v)
		}
	})

	// antd tree/style/index.js:79-85 的键盘焦点只画在
	// `.ant-tree-treenode-active .ant-tree-node-content-wrapper`（标题胶囊），
	// 不包含缩进和独立 switcher。@rc-component/tree 的 onFocus（Tree.js:824-844）
	// 在聚焦时把 activeKey 设为可见的已选行，否则第一可见行；键盘移动时随之
	// 更新。本地 MyGo List 的焦点在整个树上，默认会画整盒环；这里记下每行
	// 标题胶囊元素，在列表 DrawOver 里只围 active 胶囊。
	titleWraps := map[string]ui.Element{}
	var host *ui.TreeElement[TreeNode, string]
	keyVisible := func(target string) bool {
		var visit func([]TreeNode) bool
		visit = func(ns []TreeNode) bool {
			for _, n := range ns {
				nk := key(n)
				if nk == target {
					return true
				}
				// expanded.Has(nk) 只订阅该分支的展开状态（reactive.Set 按 key 通知）。
				if expanded.Has(nk) && visit(children(n)) {
					return true
				}
			}
			return false
		}
		return visit(nodes)
	}
	activeTreeKey := func() string {
		sel := listSel.Get()
		if sel != "" && keyVisible(sel) {
			return sel
		}
		if len(nodes) > 0 {
			return key(nodes[0])
		}
		return ""
	}

	switcherSize := t.Space(6)
	var (
		linePaths  map[string][]bool
		leafSVG    *ui.SVG
		leafIconOK bool
	)
	if cfg.showLine {
		linePaths = treeLinePaths(nodes, key)
		if cfg.leafIcon != "" {
			leafSVG, leafIconOK = parseSVG(cfg.leafIcon)
		}
	}

	host = ui.TreeBase(nodes, key, children, func(n TreeNode, r ui.TreeRow) {
		k := key(n)
		depth := r.Depth()
		rowH := treeRowHeight(t, cfg.size)
		hovered := ui.NewSignal(false)
		// 行是普通 Row：点击选择、焦点、方向键与 aria-selected 都由 TreeBase 的
		// List（.Select）负责；行内只有分支 switcher 自己处理点击（只展开）。
		row := ui.Row().Style(
			s.Width(s.Fill),
			s.Height(rowH),
			s.Padding(0, internal.InputPaddingX(t, Small)),
			s.PaddingStart(switcherSize*float32(depth)),
			s.Radius(t.Radius),
			s.Justify(s.Start),
			s.Gap(t.Space(1)),
			s.Align(s.Center),
			ui.Animate(&ui.Transition{Animation: treeNodeColorMotion, Colors: true}),
		)
		if cfg.blockNode {
			// antd block-node：node-content-wrapper flex:auto；去掉行尾内边距，
			// 标题胶囊才能一直填到行右沿（RTL 为行左沿）。
			row = row.Style(s.PaddingEnd(0))
		}
		if cfg.showLine {
			path := linePaths[k]
			leaf := !r.HasChildren()
			hasLeafIcon := leaf && leafIconOK
			row = row.Draw(func(p *ui.Painter, rect ui.Rect) {
				// 方向在绘制时读取：MyGo 的 SetDirection 改变布局/重绘而不重建
				// 视图，构建期缓存 bool 会来不及镜像（RTL 线跑到行左侧）。
				view := p.Visible()
				if view.W <= 0 || view.H <= 0 {
					return
				}
				treeShowLineDraw(p, rect, depth, leaf, hasLeafIcon, path, t,
					c.Direction() == ui.RightToLeft, switcherSize, view)
			})
		}
		row.Children(func() {
			// 展开箭头：分支有，叶子留空占位对齐。switcher 占位 24px
			// （antd switcherSize = controlHeightSM），根节点标题因此从
			// 24 + 4（间距）+ 8（标题内边距）= 36px 起，与 antd 一致。
			// 分支的 switcher 是独立命中区：只切换展开，不触发整行选中
			// （antd Tree 的 .ant-tree-switcher 与 node-content-wrapper 分离；
			// 整行 ButtonBase 里再放一个命中块时，MyGo 只把点击交给最内层
			// 命中块，外层 OnClick 不会运行）。叶子不挂 OnClick，保留占位区
			// 作为整行选中命中区。
			switcher := ui.Box().Style(
				s.Width(t.Space(6)), s.Height(t.Space(6)),
				s.Radius(t.Radius),
				s.Align(s.Center), s.Justify(s.Center),
				ui.Animate(&ui.Transition{Animation: treeSwitcherColorMotion, Colors: true}),
			)
			if r.HasChildren() && cfg.controlled == nil {
				// antd switcher:hover:before 用 colorBgTextHover = colorFillSecondary
				// （#f0f0f0），比节点的 nodeHoverBg（#f5f5f5）更深。
				switcher = switcher.Style(s.Hover(s.Background(internal.FillSecondary(t)))).
					OnClick(func() {
						r.Toggle()
						// 若该分支本来就被选中，List 的这次点击不改变选择信号（不会触发
						// 上面的 watcher）；立刻清掉标记，避免下一次普通点行被误当成箭头。
						if listSel.Peek() == k && lastSel == k {
							switcherPick = false
							if switcherTimer != nil {
								switcherTimer()
								switcherTimer = nil
							}
						}
					}).
					OnPointer(func(ev ui.PointerEvent) {
						if ev.Button != 0 || (ev.Kind != ui.PointerPress && ev.Kind != ui.PointerRelease) {
							return
						}
						switcherPick = true
						if switcherTimer != nil {
							switcherTimer()
						}
						switcherTimer = c.After(80*time.Millisecond, func() {
							switcherTimer = nil
							switcherPick = false
						})
					})
			}
			switcher.Children(func() {
				if r.HasChildren() {
					switch {
					case cfg.switcherIcon != nil:
						// 自定义视觉：展开状态变化时重建节点（同一元素上换图标做不到
						// 任意 fn 的展开响应，Dynamic 每次读 Expanded 后重新调用 fn）。
						ui.Dynamic(func() {
							if custom := cfg.switcherIcon(r.Expanded()); custom.Valid() {
								return
							}
							treeBranchSwitcherDefault(t, cfg.showLine, r)
						})
					case cfg.showLine:
						// antd showLine 的默认分支 switcher：展开减号 / 折叠加号方框。
						ui.Dynamic(func() {
							treeLineSwitcher(t, r.Expanded())
						})
					default:
						// 始终同一枚 Right 图标，展开转 90°（朝下）；折叠回 0°。
						// 与 Collapse 的箭头一致（antd Tree 的 svg transform 300ms，
						// 缺省 CSS ease）；保留同一元素，旋转才能从当前角度继续。
						angle := func() float32 {
							if r.Expanded() {
								return 90
							}
							return 0
						}
						Icon(Right, IconSizeDIP(t.Space(3)), IconColor(internal.TextTertiary(t))).Style(
							s.Rotate(angle),
							ui.Animate(&ui.Transition{Animation: treeSwitcherArrowMotion, Pose: true}),
						)
					}
				} else if leafIconOK {
					// TreeShowLine + 自定义叶子图标：取代叶子线（此时行 Draw 不画
					// 短竖线/短横线，祖先缩进竖线保持不变）。
					ui.Image(leafSVG).Style(
						s.Width(t.Space(4)), s.Height(t.Space(4)),
						s.TextColor(t.Text),
					)
				}
			})
			if cfg.checkable {
				// antd 节点 DOM 顺序：switcher → checkbox → node-content-wrapper。
				// 复选框是独立命中区：ButtonBase 自己取走指针命中，TreeBase 的行
				// 选择/展开不会触发；TabStop(false) 不新增 Tab 停靠点（键盘用 Space
				// 通过树焦点切换；点击后焦点移到复选框，Space/Enter 切换它自己）。
				// RoleCheckBox + Checked/AccessMixed/Disabled/Label 已绑定；当前
				// MyGo 的 presentational(RoleTreeItem) 会把它们挡在无障碍树外，见
				// TreeCheckable godoc 的无障碍边界。16px 方块沿用同包 checkboxFace
				// 的 antd 三态绘制与主题 token。
				cb := ui.ButtonBase().Style(
					s.Width(t.Space(4)), s.Height(t.Space(4)),
					s.Radius(internal.ControlRadius(t, Small)),
					s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
				).Role(ui.RoleCheckBox).TabStop(false).FocusRing(false).Label(n.Label)
				cb.Checked(func() bool { return checkState.Get().checked[k] })
				cb.AccessMixed(func() bool {
					v := checkState.Get()
					return !v.checked[k] && v.half[k]
				})
				cb.Children(func() {
					checkboxFace(t, &controlConfig{disabled: n.Disabled}, func() ui.CheckState {
						v := checkState.Get()
						switch {
						case v.checked[k]:
							return ui.CheckOn
						case v.half[k]:
							return ui.CheckMixed
						default:
							return ui.CheckOff
						}
					})
				})
				cb.DrawOver(func(p *ui.Painter, rect ui.Rect) {
					if cb.FocusVisible() {
						p.FocusRing(rect, internal.ControlRadius(t, Small))
					}
				})
				if n.Disabled {
					// 显式禁用配色（checkboxFace）已画出，关掉 MyGo 默认的 50% 淡化。
					cb.Disabled(true).DimDisabled(false)
				} else {
					cb.OnClick(func() { toggleCheck(k) })
					cb.OnKey(func(ev ui.KeyEvent) bool {
						// 焦点落在复选框上时（点击/读屏聚焦后）Space、Enter 切换它；
						// 带修饰键不处理，也不让父级 Enter/Space 行为误触。
						if ev.Mods != 0 || (ev.Key != ui.KeySpace && ev.Key != ui.KeyEnter) {
							return false
						}
						toggleCheck(k)
						return true
					})
				}
			}
			// antd 默认（非 blockNode）：选中底色只包住标题（padding 0 8px、圆角 6 的
			// 胶囊），整行只做悬停提亮。选中文字为 colorText（nodeSelectedColor），
			// 不是主色——主色文字 + 浅底是 antd 4 的样式。
			titleWrap := ui.Row().Style(
				s.MinHeight(t.Space(6)),
				s.Padding(0, t.Space(2)),
				s.Radius(t.Radius),
				s.Align(s.Center),
				// antd nodeHoverBg = controlItemBgHover = colorFillTertiary（#f5f5f5），
				// 不是 colorFillSecondary（那是 switcher 的 colorBgTextHover）。
				// 选中底色与 `.treenode-active .node-content-wrapper` 的
				// controlItemBgHover 也都只落在标题胶囊，不染整行；选中优先。
				s.Background(func() s.Color {
					if selected.Get() == k {
						return SelectionBg(t)
					}
					if host.Element.FocusVisible() && activeTreeKey() == k {
						return t.SurfaceHover
					}
					if hovered.Get() {
						return t.SurfaceHover
					}
					return s.Transparent
				}),
				ui.Animate(&ui.Transition{Animation: treeNodeColorMotion, Colors: true}),
			)
			if cfg.blockNode {
				// antd block-node：node-content-wrapper flex:auto，整行剩余宽度都
				// 属于标题胶囊（悬停/选中/焦点底随之铺满），文本在不足时省略。
				titleWrap = titleWrap.Style(s.Grow(1), s.MinWidth(0))
			}
			titleWrap = titleWrap.OnHover(func(in bool) { hovered.Set(in) }).Children(func() {
				treeNodeIcon(n.Icon, t)
				if cfg.titleRender != nil {
					if custom := cfg.titleRender(n); custom.Valid() {
						return
					}
				}
				ui.Text(n.Label).Style(s.TextColor(t.Text), s.FontSize(internal.ControlFont(t, cfg.size)), s.SingleLine(true))
			})
			titleWraps[k] = titleWrap
		})
		if cfg.checkRowClick && cfg.checkable {
			// 仅 TreeSelectChecked：整行（标题胶囊及其右侧空白）是勾选命中区，
			// 但内层 switcher / 复选框各有自己的按钮命中块，MyGo 只把点击交给最
			// 内层命中块，所以箭头仍只展开、复选框仍只切勾选。行点击同时把该行
			// 设为键盘当前行（与 Tree 的键盘高亮一致），不提交单值选择。
			row.OnClick(func() {
				if toggleCheck != nil {
					toggleCheck(k)
				}
				if listSel.Peek() != k {
					listSel.Set(k)
				}
				host.Focus()
			})
		}
	}).
		Expanded(expanded).
		RowHeight(treeRowHeight(t, cfg.size)).
		RowLabel(func(n TreeNode) string { return n.Label }).
		Select(listSel).
		Style(s.Width(s.Fill))
	// MyGo List choosing a row paints the whole chosen row with Accent
	// (and AccentText). antd Tree 的选中底只在 node-content-wrapper 胶囊
	// （nodeSelectedBg = colorPrimaryBg #e6f4ff）；整行保持中立。置透明，
	// 由下方 capsule 的 SelectionBg 自绘，避免选中后整行亮蓝。
	host.SelectionColor(s.Transparent)
	host.FocusRing(false).DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !host.FocusVisible() {
			return
		}
		wrap, ok := titleWraps[activeTreeKey()]
		if !ok {
			return
		}
		b := wrap.Bounds()
		if b.W <= 0 || b.H <= 0 {
			return
		}
		// antd 的 genFocusOutline 默认 3px、offset 1；胶囊自身圆角6。
		p.FocusRing(b, t.Radius)
	})
	host.OnActivate(func(n TreeNode) {
		if cfg.checkRowClick && cfg.checkable {
			// TreeSelectChecked：Enter / 双击切换当前行勾选而不提交、不展开；
			// Enter 通常已由下面的 OnKey 先处理（保持 active 行为一致）。
			if toggleCheck != nil {
				toggleCheck(key(n))
			}
			return
		}
		// Enter / 双击：分支切换展开（受控模式不单独切换），并交给 TreeSelect
		// 提交当前行（treeOnActivate）；普通 Tree 不设置后者。
		if cfg.controlled == nil && len(children(n)) > 0 {
			expanded.Toggle(key(n))
		}
		if cfg.activate != nil {
			cfg.activate(key(n))
		}
	})
	if cfg.checkable {
		// 树本身持有焦点时：Space 切换当前 active（可见的已选行，否则首可见行）。
		// 不移动选中、不展开（返回 true 吞掉，避免 Space 变成列表翻页滚动）。
		// 焦点在复选框上时由复选框自己的 OnKey 处理，这里不重复触发。
		host.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 || !host.Focused() {
				return false
			}
			if k.Key == ui.KeyEnter && cfg.checkRowClick {
				// TreeSelectChecked：Enter 与 Space 一样切换当前 active 行勾选，
				// 不展开分支、不关闭浮层、不提交单值（对齐 rc-tree-select 的
				// OptionList 在 multiple/checkable 下 Enter 走 onInternalSelect）。
				active := activeTreeKey()
				if active == "" {
					return false
				}
				ent := checkInfo.nodes[active]
				if ent == nil {
					return false
				}
				if ent.disabled {
					return true
				}
				toggleCheck(active)
				return true
			}
			if k.Key != ui.KeySpace {
				return false
			}
			active := activeTreeKey()
			if active == "" {
				return false
			}
			ent := checkInfo.nodes[active]
			if ent == nil {
				return false
			}
			if ent.disabled {
				return true
			}
			toggleCheck(active)
			return true
		})
	}
	return host.Element
}

// treeLinePaths 为 showLine 记录每个节点的祖先/自身「是否最后一个兄弟」路径：
// path[d] 为 true 表示该节点在深度 d 的祖先（d=len-1 时是它自己）是其父级
// Children 的最后一个。对应 rc-tree flattenTreeData 的 isEnd，供 indent 竖线
// （祖先为末子则隐藏）与叶子线（自身为末子则短竖线只到中线）使用。
func treeLinePaths(nodes []TreeNode, key func(TreeNode) string) map[string][]bool {
	paths := map[string][]bool{}
	var walk func([]TreeNode, []bool)
	walk = func(ns []TreeNode, parent []bool) {
		for i, n := range ns {
			path := make([]bool, len(parent)+1)
			copy(path, parent)
			path[len(parent)] = i == len(ns)-1
			k := key(n)
			if _, dup := paths[k]; !dup {
				paths[k] = path
			}
			if len(n.Children) > 0 {
				walk(n.Children, path)
			}
		}
	}
	walk(nodes, nil)
	return paths
}

// treeShowLineDraw 在行的 Draw 阶段（背景之后、子元素之前）画 antd showLine
// 的连接线，坐标以行框为基准：
//   - 祖先缩进竖线在每层 switcher 槽的中心（LTR 从行左起、RTL 从行右起）；
//     祖先是末子时隐藏（indent-unit-end）。
//   - 叶子短竖线在自身 switcher 槽中心；非末子贯穿整行，末子只到行中线。短横线
//     从竖线向标题方向伸出约 switcher 宽度的 0.4 倍（antd leaf-line :after 宽
//     switcherSize/2*0.8），落在 switcher 槽内，不会碰到复选框/标题胶囊。
//   - 线宽 1px（视觉基准），颜色取主题 Border（antd colorBorder）；线全部画在
//     行框内，并与列表可见视口 view 求交后绘制（MyGo 的行级 Draw 不自动被滚动
//     容器裁切，固定高度/卷动时若不做这一步线会溢出树 bounds）。
func treeShowLineDraw(p *ui.Painter, rect ui.Rect, depth int, leaf, leafIcon bool, path []bool, t *ui.Theme, rtl bool, sw float32, view ui.Rect) {
	if rect.W <= 0 || rect.H <= 0 {
		return
	}
	line := t.Border
	fill := func(r ui.Rect) {
		x0 := max(r.X, view.X)
		x1 := min(r.X+r.W, view.X+view.W)
		y0 := max(r.Y, view.Y)
		y1 := min(r.Y+r.H, view.Y+view.H)
		if x1 <= x0 || y1 <= y0 {
			return
		}
		p.Fill(ui.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}, line, 0)
	}
	half := sw / 2
	center := func(level int) float32 {
		if rtl {
			return rect.X + rect.W - float32(level)*sw - half
		}
		return rect.X + float32(level)*sw + half
	}
	vx := func(cx float32) float32 {
		// LTR 的 1px 线占槽中心的左侧像素 [cx-1,cx]；RTL 镜像到 [cx,cx+1]。
		if rtl {
			return cx
		}
		return cx - 1
	}
	for i := 0; i < depth; i++ {
		if i < len(path) && path[i] {
			continue
		}
		fill(ui.Rect{X: vx(center(i)), Y: rect.Y, W: 1, H: rect.H})
	}
	if !leaf || leafIcon {
		return
	}
	cx := center(depth)
	end := rect.H
	if depth < len(path) && path[depth] {
		end = rect.H / 2
	}
	fill(ui.Rect{X: vx(cx), Y: rect.Y, W: 1, H: end})
	// 横线对齐到像素网格（奇数行高的紧凑档 21 的中线 10.5 落在两行像素间）；
	// 标准档 28 的中线 14 得到像素行 13（与 antd titleHeight/2 的 1px border 一致）。
	ly := float32(math.Floor(float64(rect.Y + rect.H/2 - 0.5)))
	tick := sw * 0.4
	if rtl {
		fill(ui.Rect{X: cx + 1 - tick, Y: ly, W: tick, H: 1})
	} else {
		fill(ui.Rect{X: cx - 1, Y: ly, W: tick, H: 1})
	}
}

// treeBranchSwitcherDefault 在自定义 TreeSwitcherIcon 返回零值（或回调为 nil）
// 时回落到当前配置下的默认分支视觉：showLine 为 ± 方框，否则为 Right 旋转箭头。
func treeBranchSwitcherDefault(t *ui.Theme, showLine bool, r ui.TreeRow) {
	if showLine {
		treeLineSwitcher(t, r.Expanded())
		return
	}
	angle := func() float32 {
		if r.Expanded() {
			return 90
		}
		return 0
	}
	Icon(Right, IconSizeDIP(t.Space(3)), IconColor(internal.TextTertiary(t))).Style(
		s.Rotate(angle),
		ui.Animate(&ui.Transition{Animation: treeSwitcherArrowMotion, Pose: true}),
	)
}

// treeLineSwitcher 画 antd showLine 的默认分支 switcher 图标：与
// PlusSquareOutlined / MinusSquareOutlined 等价的方形描边 + 加/减号（currentColor
// 取主题 Text），折叠加号、展开减号。方框随主题 Spacing 缩放（标准 16px）。
func treeLineSwitcher(t *ui.Theme, expanded bool) {
	glyph := Plus
	if expanded {
		glyph = Minus
	}
	ui.Box().Style(
		s.Width(t.Space(4)), s.Height(t.Space(4)),
		s.Radius(t.Space(0.5)),
		s.BorderWidth(1), s.BorderColor(t.Text),
		s.Align(s.Center), s.Justify(s.Center),
	).Children(func() {
		Icon(glyph, IconSizeDIP(t.Space(3)), IconColor(t.Text))
	})
}

// treeNodeIcon 在当前 Children 内构造 TreeNode.Icon 的标题前图标槽：24px
// （t.Space(6)）宽、居中、不收缩，图标 16px（t.Space(4)）取主题 Text。空串或
// 无法解析的 SVG 不造元素（不占位、不画 "?" 占位符），保持旧外观。
func treeNodeIcon(svgData string, t *ui.Theme) {
	if svgData == "" {
		return
	}
	svg, ok := parseSVG(svgData)
	if !ok {
		return
	}
	slot := t.Space(6)
	ui.Box().Style(
		s.Width(slot), s.Height(slot),
		s.Align(s.Center), s.Justify(s.Center),
		s.NoShrink(true),
	).Children(func() {
		ui.Image(svg).Style(
			s.Width(t.Space(4)), s.Height(t.Space(4)),
			s.TextColor(t.Text),
		)
	})
}

// treeCheckNode 是勾选传导用的一棵静态节点信息；children 保留全部直接子节点
// Key（含禁用子节点，传导时按 TreeNode.Disabled 规则过滤）。
type treeCheckNode struct {
	key      string
	disabled bool
	parent   string
	children []string
}

// treeCheckInfo 是 TreeCheckable 开启时对整棵树（含折叠/未显示子树）的静态索引；
// keys 为前序 Key（先父后子、兄弟按 Children 顺序），用于回调/显示顺序的确定性。
type treeCheckInfo struct {
	keys  []string
	nodes map[string]*treeCheckNode
}

// treeCheckIndex 收集勾选传导所需的父/子关系与禁用标记。重复 Key 沿用 Tree 的
// 既有约定（同一棵树内唯一）；重复项只取第一次出现，避免输出重复 Key。
func treeCheckIndex(nodes []TreeNode, key func(TreeNode) string) *treeCheckInfo {
	info := &treeCheckInfo{nodes: map[string]*treeCheckNode{}}
	var walk func([]TreeNode, string)
	walk = func(ns []TreeNode, parent string) {
		for _, n := range ns {
			k := key(n)
			if _, dup := info.nodes[k]; dup {
				continue
			}
			info.keys = append(info.keys, k)
			ent := &treeCheckNode{key: k, disabled: n.Disabled, parent: parent}
			info.nodes[k] = ent
			for _, c := range n.Children {
				ent.children = append(ent.children, key(c))
			}
			if len(n.Children) > 0 {
				walk(n.Children, k)
			}
		}
	}
	walk(nodes, "")
	return info
}

// treeCheckView 是一次归一化后的勾选显示状态：checked 为全选节点（对齐 antd
// checkedKeys：叶子与完全选中的父分支），half 为半选父分支；两者按树前序列出。
type treeCheckView struct {
	checked     map[string]bool
	half        map[string]bool
	checkedKeys []string
	halfKeys    []string
}

// treeCheckStrictView 是 checkStrictly=true 的状态：Set 成员即实际勾选，不去重
// 传导也不产生半选；只保留当前树中存在的 Key，按前序输出。
func treeCheckStrictView(info *treeCheckInfo, raw map[string]bool) treeCheckView {
	v := treeCheckView{checked: map[string]bool{}, half: map[string]bool{}}
	for _, k := range info.keys {
		if raw[k] {
			v.checked[k] = true
			v.checkedKeys = append(v.checkedKeys, k)
		}
	}
	return v
}

// treeCheckFill 按 antd @rc-component/tree conductCheck 的规则把「已选 Key」归一化
// 为显示状态（checkStrictly=false）：
//   - 自上而下：未禁用的已选节点把它所有未禁用后代补为已选；遇到禁用节点即停在
//     该分支（不进入其子树），禁用节点自身是否已选只看 Set 的显式成员。
//   - 自下而上：每个未禁用且至少有一个未禁用子节点的节点重算——未禁用子节点全部
//     已选则全选；否则只要有一个未禁用子节点已选或半选就半选；否则未选。禁用
//     子节点不参与父状态，禁用节点自身也不由子节点推导。
//   - 没有任何未禁用子节点的未禁用节点（叶子，或子节点全禁用）不推导，只保留
//     显式成员；因此禁用节点可以经 Set 显式显示为全选，但不会出现半选。
func treeCheckFill(info *treeCheckInfo, raw map[string]bool) treeCheckView {
	checked := make(map[string]bool, len(info.keys))
	for _, k := range info.keys {
		if raw[k] {
			checked[k] = true
		}
	}
	for _, k := range info.keys {
		ent := info.nodes[k]
		if !checked[k] || ent.disabled {
			continue
		}
		for _, ck := range ent.children {
			ce := info.nodes[ck]
			if ce == nil || ce.disabled {
				continue
			}
			checked[ck] = true
		}
	}
	half := make(map[string]bool, len(info.keys))
	for i := len(info.keys) - 1; i >= 0; i-- {
		k := info.keys[i]
		ent := info.nodes[k]
		if ent.disabled || len(ent.children) == 0 {
			continue
		}
		eligible, all, partial := 0, true, false
		for _, ck := range ent.children {
			ce := info.nodes[ck]
			if ce == nil || ce.disabled {
				continue
			}
			eligible++
			if !checked[ck] {
				all = false
			}
			if checked[ck] || half[ck] {
				partial = true
			}
		}
		if eligible == 0 {
			continue
		}
		if all {
			checked[k] = true
			half[k] = false
		} else {
			delete(checked, k)
			if partial {
				half[k] = true
			}
		}
	}
	v := treeCheckView{checked: checked, half: half}
	for _, k := range info.keys {
		if checked[k] {
			v.checkedKeys = append(v.checkedKeys, k)
		} else if half[k] {
			v.halfKeys = append(v.halfKeys, k)
		}
	}
	return v
}

// treeCheckUncheck 是用户取消一个全选节点的传导：先移除它和所有经未禁用路径可达
// 的后代（禁用节点及其子树保持不动），再由下而上清理祖先里不再全选的成员，最后
// 用 treeCheckFill 重算半选。结果与 antd onNodeCheck 中「先 fill 再删除目标并
// clean」一致：禁用后代的成员关系保留，祖先只按未禁用子节点重算。
func treeCheckUncheck(info *treeCheckInfo, raw map[string]bool, target string) treeCheckView {
	var remove func(string)
	remove = func(k string) {
		delete(raw, k)
		ent := info.nodes[k]
		if ent == nil {
			return
		}
		for _, ck := range ent.children {
			ce := info.nodes[ck]
			if ce == nil || ce.disabled {
				continue
			}
			remove(ck)
		}
	}
	remove(target)
	if ent := info.nodes[target]; ent != nil {
		for p := ent.parent; p != ""; {
			pe := info.nodes[p]
			if pe == nil || pe.disabled {
				break
			}
			eligible, all := 0, true
			for _, ck := range pe.children {
				ce := info.nodes[ck]
				if ce == nil || ce.disabled {
					continue
				}
				eligible++
				if !raw[ck] {
					all = false
				}
			}
			if eligible > 0 && all {
				raw[p] = true
			} else {
				delete(raw, p)
			}
			p = pe.parent
		}
	}
	return treeCheckFill(info, raw)
}

// treeCheckToggle 计算一次用户改选后的新状态：当前已全选（含半选不算）则取消
// 并传导，否则（未选或半选，半选点击=全选）勾选当前节点并传导。严格模式只切换
// 该 Key。禁用节点不应传入（调用方先过滤）。
func treeCheckToggle(info *treeCheckInfo, cur treeCheckView, strict bool, key string) treeCheckView {
	raw := make(map[string]bool, len(cur.checkedKeys)+1)
	for _, k := range cur.checkedKeys {
		raw[k] = true
	}
	if strict {
		if raw[key] {
			delete(raw, key)
		} else {
			raw[key] = true
		}
		return treeCheckStrictView(info, raw)
	}
	if raw[key] {
		return treeCheckUncheck(info, raw, key)
	}
	raw[key] = true
	return treeCheckFill(info, raw)
}

// treeBranchKeys 收集树中全部分支（有子节点）的 Key，用于默认展开与受控全展开。
func treeBranchKeys(nodes []TreeNode, key func(TreeNode) string) []string {
	var out []string
	var walk func([]TreeNode)
	walk = func(ns []TreeNode) {
		for _, n := range ns {
			if len(n.Children) > 0 {
				out = append(out, key(n))
				walk(n.Children)
			}
		}
	}
	walk(nodes)
	return out
}
