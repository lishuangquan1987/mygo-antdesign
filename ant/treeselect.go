package ant

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// TreeSelect 树形下拉选择（antd TreeSelect）：触发器显示当前选中
// 节点，点击展开含树形结构的浮层，选中节点后浮层收起；选中变化经共享选项
// OnChange 回调，读取 selected.Peek() 即可：
//
//	ant.TreeSelect(org, []ant.TreeNode{
//	    {Label: "研发部", Key: "rd", Children: []ant.TreeNode{
//	        {Label: "前端组", Key: "fe"},
//	    }},
//	}, ant.OnChange(func() { app.setOrg(org.Peek()) }))
//
// 状态绑定为 *ui.Signal[string]（节点 Key）。共享选项 Size / Disabled / OnChange /
// Placeholder / AllowClear / AriaLabel / Invalid（含 Warning）可用；Loading /
// OnClick 不生效。TreeSelectTreeLine / TreeSelectTreeBlockNode /
// TreeSelectTreeDefaultExpandAll / TreeSelectTreeSwitcherIcon /
// TreeSelectTreeTitleRender 透传给浮层内的 Tree（默认关/无标题渲染，不传时外观/
// 行为不变；标题渲染只替换树行标题视觉，触发器摘要与搜索过滤仍用 n.Label）；
// TreeSelectShowCheckedStrategy 与 TreeSelectCheckStrictly 只用于可勾选入口
// TreeSelectChecked，旧单值入口忽略。
//
// 与 antd TreeSelect 一致：点击分支/叶子的标题行即选中并收起浮层（父分支也可
// 选）；点击节点前的展开箭头（switcher）只展开 / 折叠、不选中、不收起。键盘：
// Tab 进树后 ↑/↓/Home/End 移动高亮、→/← 展开收起或进出子节点、Enter 提交当前
// 高亮并收起、Esc 取消高亮并还原。方向键移动高亮时不提交（等 Enter 或点击）。
// 浮层展开集是控件内部 *ui.Set 信号，跨开关保留浏览进度。
//
// 传入 TreeSelectShowSearch() 后触发器变为可输入搜索框（默认关；ShowSearch 的
// 第一片，细节/键盘/过滤/空态/清除契约见 TreeSelectShowSearch 的 godoc）：
// TreeSelectTreeNodeFilterProp 选择默认匹配字段（label/key），
// TreeSelectFilterTreeNode 提供自定义过滤；三者只作用于本单值入口，
// TreeSelectChecked 忽略它们。ShowSearch 分支同样透传上述 Tree 外观选项。
func TreeSelect(selected *ui.Signal[string], nodes []TreeNode, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)
	if cfg.treeSelectShowSearch {
		return treeSelectSearch(selected, nodes, cfg, t)
	}

	open := ui.NewSignal(false)
	// treeSel 是浮层里的高亮 / 键盘当前行；只有点击行或 Enter/双击才提交到
	// selected。方向键只移动高亮（Maintain treeSel），Esc/收起时还原。
	treeSel := ui.NewSignal(selected.Peek())
	// 逐节点展开集合（控件自管，跨浮层开关保留展开进度）。TreeDefaultExpandAll
	// 只在此初始化全部有子节点的 key；之后的用户折叠/开关都保持该集合内容。
	expanded := treeSelectExpandedSet(cfg, nodes)
	suppress := ""
	// keyNav 标记“接下来 40ms 内的 treeSel 变化来自树上的按键（↑↓/Home/End 或
	// typeahead）”：键盘只移动高亮，等 Enter（treeOnActivate）或鼠标点击才提交。
	// 鼠标点击没有这个标记，所以点击行立即提交并收起（antd TreeSelect 语义）。
	keyNav := false
	var keyTimer func()
	ui.Watch(selected.Get, func(v, _ string) {
		if treeSel.Peek() != v {
			// 程序写 selected（或清空）：同步高亮但不提交、不触发 OnChange。
			suppress = v
			treeSel.Set(v)
		}
	})
	// 浮层收起（Esc / 再次点触发器 / 外部收起）时撤销未提交的键盘高亮，回到
	// 真正已选的值；点击行 / Enter 提交时 treeSel 已等于 selected，不会改变。
	ui.Watch(open.Get, func(on, prev bool) {
		if on || !prev {
			return
		}
		keyNav = false
		if keyTimer != nil {
			keyTimer()
			keyTimer = nil
		}
		if treeSel.Peek() != selected.Peek() {
			suppress = selected.Peek()
			treeSel.Set(selected.Peek())
		}
	})
	var trigger ui.Element
	commit := func(key string) {
		keyNav = false
		if keyTimer != nil {
			keyTimer()
			keyTimer = nil
		}
		changed := selected.Peek() != key
		if changed {
			selected.Set(key)
		}
		open.Set(false)
		// 同 ant.Select：浮层退场开始时 MyGo 会先清掉内部焦点再归还锚点；
		// 选完后先把焦点交回触发器，避免 Form onBlur 在瞬态空焦点上误校验。
		trigger.Focus()
		// OnChange 只在值真正变化时回调（重选同一个节点不重复触发）。
		if changed && cfg.onChg != nil {
			cfg.onChg()
		}
	}
	treeFirst := true
	ui.Watch(treeSel.Get, func(v, _ string) {
		if treeFirst {
			treeFirst = false
			return
		}
		if suppress == v {
			suppress = ""
			return
		}
		if !keyNav {
			// 鼠标点击行：TreeBase List 改 treeSel 时没有按键标记 → 提交并收起。
			commit(v)
		}
		keyNav = false
		if keyTimer != nil {
			keyTimer()
			keyTimer = nil
		}
		// 键盘（↑↓/Home/End/typeahead）只改高亮不提交；等 Enter（treeOnActivate）或点击。
	})

	// 触发器本身作为浮层的 anchor（保证浮层紧贴触发器下方）。
	trigger = triggerBox(t,
		func() string { return triggerSelectedText(selected.Get(), nodes, cfg.placeholder()) },
		func() bool { return selected.Get() == "" },
		cfg,
		func() {
			if selected.Peek() == "" {
				return
			}
			selected.Set("")
			if cfg.onChg != nil {
				cfg.onChg()
			}
		},
		open.Get,
	)
	trigger.Role(ui.RolePopUpButton).Focusable().FocusRing(false)
	if cfg.label == "" {
		// 显式给触发器一个干净的可访问名（当前节点 Label / 占位），不再由子元素
		// 文本与清除按钮的「清空选择」拼成「前端组 清空选择」。
		trigger.Label(func() string { return triggerSelectedText(selected.Get(), nodes, cfg.placeholder()) })
	}
	if cfg.disabled {
		trigger.Disabled(true).DimDisabled(false)
	} else {
		trigger.OnClick(func() {
			// 与 SelectMulti / Popconfirm / ColorPicker 同款 toggle：再点触发器收起浮层。
			open.Set(!open.Peek())
		})
		trigger.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 {
				return false
			}
			switch k.Key {
			case ui.KeyEnter, ui.KeySpace:
				open.Set(!open.Peek())
				return true
			case ui.KeyDown:
				if !open.Peek() {
					open.Set(true)
				}
				return true
			}
			return false
		})
	}
	ui.PopoverBase(trigger, open, func(panel ui.Element) {
		// 焦点在树内时 Esc 不经过 commit：同样先把焦点交回触发器再关闭，
		// 避免 beta.19 退场清内部焦点的瞬态误触 Form onBlur 校验。
		panel.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 || k.Key != ui.KeyEscape || !open.Peek() {
				return false
			}
			trigger.Focus()
			open.Set(false)
			return true
		})
		internal.PopupPanelSlide(t, panel)
		// 与 Select / Cascader 一致：下拉最小宽度对齐触发器（antd
		// popupMatchSelectWidth 默认开启）。
		if w := trigger.Bounds().W; w > 0 {
			panel.Style(s.MinWidth(w))
		}
		box := ui.Column().
			Style(s.Width(t.Space(56)), s.MaxHeight(t.Space(40)), s.Padding(t.Space(1)))
		box.Children(func() {
			// antd TreeSelect 下拉在固定高度内滚动（rc-tree-select 的虚拟列表）：
			// 之前只给 Column 加 MaxHeight，TreeBase 仍按全部条目高度向下布局，
			// 超出的行会直接画到面板外（W260 open：部门-06 半裁切、07/08 溢出）。
			// 这里把 Tree 放进带 MaxHeight 的纵向滚动容器，面板高度保持不变
			// （4 + 152 + 4 = 160 = MaxHeight(t.Space(40))）。
			ui.Box().Style(
				s.Width(s.Fill),
				s.MaxHeight(t.Space(38)),
				s.Overflow(s.Scroll),
			).Children(func() {
				treeOpts := []TreeOption{
					TreeSelected(treeSel),
					TreeExpanded(expanded),
					treeSize(cfg.controlSize()),
					// Enter / 双击（ui.TreeBase 的 OnActivate）提交当前高亮行并收起。
					treeOnActivate(commit),
				}
				treeOpts = append(treeOpts, treeSelectTreeAppearance(cfg)...)
				tree := Tree(nodes, treeOpts...)
				// 树上任何按键先打上 keyNav 标记（先于 TreeBase List 自己的按键处理），
				// 这样 ↑↓/Home/End/typeahead 改 treeSel 时不会被误当成鼠标点击提交。
				tree.OnKey(func(k ui.KeyEvent) bool {
					keyNav = true
					if keyTimer != nil {
						keyTimer()
					}
					keyTimer = c.After(40*time.Millisecond, func() {
						keyTimer = nil
						keyNav = false
					})
					return false // 不吞键：继续交给 TreeBase List 做方向键 / typeahead / Enter
				})
			})
		})
	})
	return trigger
}

// triggerSelectedText 触发器文字：selected 为 key，翻译成节点 Label。
func triggerSelectedText(selected string, nodes []TreeNode, placeholder string) string {
	if selected == "" {
		return placeholder
	}
	if label, ok := findTreeNodeLabel(nodes, selected); ok {
		return label
	}
	return selected
}

// findTreeNodeLabel 递归查 key 对应的 Label。
func findTreeNodeLabel(nodes []TreeNode, key string) (string, bool) {
	if n, ok := findTreeNode(nodes, key); ok {
		return n.Label, true
	}
	return "", false
}

// findTreeNode 递归查 key 对应的节点。
func findTreeNode(nodes []TreeNode, key string) (TreeNode, bool) {
	for _, n := range nodes {
		k := n.Key
		if k == "" {
			k = n.Label
		}
		if k == key {
			return n, true
		}
		if len(n.Children) > 0 {
			if c, ok := findTreeNode(n.Children, key); ok {
				return c, true
			}
		}
	}
	return TreeNode{}, false
}

// TreeSelectStrategyKind 是 TreeSelectChecked 触发器摘要的勾选回显策略
// （antd TreeSelect 的 showCheckedStrategy）。零值、空串与非法值一律回落
// TreeSelectShowChild（默认）。
type TreeSelectStrategyKind string

const (
	// TreeSelectShowChild 默认策略（SHOW_CHILD）：摘要只保留“全选叶子”的代表。
	// 一个已选父节点若有子节点被选中、且所有未禁用子节点都已全选（或子节点本身
	// 被禁用），则摘要隐藏该父节点、只显示其全选后代；普通父全选时显示全部叶子，
	// 半选父不显示。显式已选、被禁用且没有任何已选子项的分支保留自身 Label。
	TreeSelectShowChild TreeSelectStrategyKind = "SHOW_CHILD"
	// TreeSelectShowParent 只保留被选中父分支代表的节点（SHOW_PARENT）：子节点
	// 的父 Key 也在过滤视图中、并且父与子都未被 Disabled 时隐藏该子；禁用父或
	// 禁用子保留自身。半选父本身不在过滤视图中，因此只显示被选中的叶子。
	TreeSelectShowParent TreeSelectStrategyKind = "SHOW_PARENT"
	// TreeSelectShowAll 原样显示过滤视图中的全部已选节点（SHOW_ALL）：非严格模式
	// 为全选叶子 + 完全选中的父分支；严格模式为 Set 的全部树内成员。
	TreeSelectShowAll TreeSelectStrategyKind = "SHOW_ALL"
)

// TreeSelectShowCheckedStrategy 设置 TreeSelectChecked 的勾选回显策略
// （antd TreeSelect 的 showCheckedStrategy）；默认 TreeSelectShowChild，传零值、
// 空串或未知策略同样回落 TreeSelectShowChild。
//
// 策略只影响触发器摘要，以及由摘要派生的显示状态：Placeholder（过滤后没有可显示
// 项时）、读屏名/AriaLabel、AllowClear 清除按钮显隐（有可显示摘要才显示清除）。
// 它不改写 checked Set，不改变 OnChange 的“无参数、调用方读 Set 全集”契约，
// 也不改变 Tree 内的勾选/半选/传导和展开状态。过滤后若摘要为空即使 Set 非空，
// 触发器显示 Placeholder、不提供清除入口；只要显示清除，点击仍清空整个 Set 并
// 恰调用一次 OnChange。
//
// 严格（TreeSelectCheckStrictly(true)）与非严格模式都套用同一策略：
//   - TreeSelectShowChild：按上游 SHOW_CHILD 规则隐藏被全选父代表的父节点
//     （至少一个子被选中，且全部子节点都已选中或被禁用，即未禁用子全选）；
//     父下有未选子时保留父。
//   - TreeSelectShowParent：父在过滤视图中且父子都未被 TreeNode.Disabled 时隐藏
//     子；禁用父/禁用子保留自身。严格模式下父子同时被 Set 选中即可被父代表。
//   - TreeSelectShowAll：不过滤，显示过滤视图中的全部已选节点。
//
// 非严格模式先按 Tree 的三态规范化（全选叶子 + 完全选中父；半选父不入选），
// 严格模式过滤视图就是 Set 的树内成员。TreeNode.Disabled 规则如各策略所述。
// 未知 Key 先按 TreeChecked 既有规则忽略（不参与任何策略）；空 Label 回退 Key，
// Key/Label 都空则跳过；输出固定树前序、以 ", " 连接。
//
// 仅 TreeSelectChecked 读取；旧单值 TreeSelect 与其它控件忽略本选项。与上游
// 差异：上游 SHOW_CHILD/SHOW_PARENT 对无实体的 Key 保留原样，本地统一忽略未知
// Key；本地 Set 是 Tree 规范全集，上游回调/显示可能给过滤后 keys。
func TreeSelectShowCheckedStrategy(k TreeSelectStrategyKind) ControlOption {
	k = treeSelectStrategyOf(k)
	return func(c *controlConfig) { c.treeSelectStrategy = k }
}

// TreeSelectTreeLine 在 TreeSelect / TreeSelectChecked 浮层内开启 TreeShowLine
// （antd TreeSelect 的 treeLine，默认关）：按当前可见行绘制缩进竖线、叶子短线
// 与分支 ± 方框；不增加无障碍节点，RTL 镜像。仅浮层树受影响，触发器外观不变；
// 不传时旧像素/行为不变。旧单值 TreeSelect 与 TreeSelectChecked 都支持。
func TreeSelectTreeLine() ControlOption {
	return func(c *controlConfig) { c.treeSelectShowLine = true }
}

// TreeSelectTreeBlockNode 在 TreeSelect / TreeSelectChecked 浮层内开启
// TreeBlockNode（antd Tree 的 blockNode，默认关）：标题胶囊/悬停/选中/焦点底
// 填满标题起点到行尾（RTL 镜像），文本不足时单行省略；switcher、复选框和行点击
// 语义不变。不传时旧像素/行为不变。旧单值 TreeSelect 与 TreeSelectChecked 都支持。
func TreeSelectTreeBlockNode() ControlOption {
	return func(c *controlConfig) { c.treeSelectBlockNode = true }
}

// TreeSelectTreeDefaultExpandAll 让 TreeSelect / TreeSelectChecked 的内部树在
// 控件构建时默认展开全部有子节点的分支（对应 TreeDefaultExpandAll，默认关）。
// 只把控件内部展开集合初始化为全部分支 Key；之后用户手动折叠/展开的结果保持，
// 浮层关闭再打开、程序写 Set 都不会重置它。重建整个控件会重新按本选项初始化；
// 本地 TreeSelect 不暴露逐节点 Expanded 选项。旧单值 TreeSelect 与
// TreeSelectChecked 都支持；不传时初始仍全部折叠（旧行为）。
func TreeSelectTreeDefaultExpandAll() ControlOption {
	return func(c *controlConfig) { c.treeSelectDefaultExpandAll = true }
}

// TreeSelectTreeSwitcherIcon 为 TreeSelect / TreeSelectChecked 浮层内的分支节点
// 替换默认展开/折叠图标视觉（对应 TreeSwitcherIcon，默认 nil）。fn 收到分支当前
// 是否展开，展开状态变化时重新调用；叶子不调用并保留原占位。fn 为 nil 或返回
// 零值 ui.Element 时回落当前默认视觉（箭头或 TreeSelectTreeLine 的 ± 方框）。
// 自定义视觉不自动旋转、不强制尺寸，请传纯视觉节点；含自身命中块的节点会先截获
// 指针、可能挡住 switcher 的展开切换。switcher 命中区、只展开不勾选、展开集合、
// 键盘与无障碍语义不变。旧单值 TreeSelect 与 TreeSelectChecked 都支持。
func TreeSelectTreeSwitcherIcon(fn func(expanded bool) ui.Element) ControlOption {
	return func(c *controlConfig) { c.treeSelectSwitcherIcon = fn }
}

// TreeSelectTreeTitleRender 自定义 TreeSelect / TreeSelectChecked 浮层内树行
// 节点标题内容的渲染（对应 TreeTitleRender，antd TreeSelect 的 treeTitleRender
// 经内部 Tree 的 titleRender 实现；默认不传时旧路径/旧 hash 不变）。fn 收到原始
// TreeNode，返回有效 ui.Element 作为标题内容；fn 为 nil（忽略本选项）或返回
// 零值 ui.Element 时回落旧 ui.Text(n.Label)。旧单值 TreeSelect（含
// TreeSelectShowSearch 分支）与 TreeSelectChecked 都透传；其他控件忽略。
//
// 仅替换浮层树行的“标题内容”节点：TreeNode.Icon 仍在标题前，switcher、复选框、
// 连线、缩进、标题胶囊的悬停/选中/焦点底、TreeSelectTreeBlockNode 撑满、RTL、
// 紧凑/暗色主题及行点击/键盘/展开语义均由既有 Tree 负责。自定义标题的尺寸、
// 颜色、字号与省略由调用方负责。fn 在行构建/重建时调用（可能按行多次；浮层
// 重开、Dynamic、主题/数据重建会再次调用），不要依赖单次调用或 Element 身份，
// 也不要在传选项期间预先构造 Element（应在 fn 内按当前主题/上下文创建）。
//
// 交互边界与 TreeTitleRender 相同：Tag/彩色 Text 等纯视觉标题的点击落回行
// （旧单值选中并关闭、Checked 按既有行规则切换勾选并更新高亮）；Button/Link
// 等自带命中块的交互元素会被 MyGo 最内层命中截获，不保证同时触发行选择/勾选，
// 除非接受该语义。读屏名（RoleTreeItem RowLabel、Checked 复选框 Label）仍来自
// n.Label；触发器摘要（单值当前 Label；Checked 按策略生成的全选/父/全量 Label
// 摘要）、内部树选中/键盘/hover 与读屏仍只读 n.Label / Key，不读取自定义标题
// 文字；ShowSearch 的过滤仍用 n.Label / Key / 自定义谓词，不会因自定义标题而
// 改匹配文本。上游 titleRender 文本可达性受本地 RoleTreeItem presentational
// 既有边界限制，见 TreeTitleRender godoc。
func TreeSelectTreeTitleRender(fn func(n TreeNode) ui.Element) ControlOption {
	return func(c *controlConfig) {
		if fn != nil {
			c.treeSelectTitleRender = fn
		}
	}
}

// TreeSelectShowSearch 为旧单值 TreeSelect 开启可编辑搜索触发器（antd
// TreeSelect showSearch 的第一片；默认关，不传时旧动画/像素/键盘行为逐字节
// 不变）。开启后触发器变为输入框（RoleComboBox；读屏名取 AriaLabel，缺省复用
// Locale.SelectSearchLabel「搜索选择」；Placeholder 取 Placeholder），外观/尺寸
// 跟随 Size，Invalid/Warning/Disabled/聚焦环/AllowClear 与输入族一致。本选项只
// 作用于 TreeSelect(selected *ui.Signal[string], …)；TreeSelectChecked 暂不支持
// 搜索并忽略本选项。
//
// 状态与过滤：
//   - query 是控件内部输入文本；浮层关闭时输入显示当前选中节点 Label（选中为空
//     时由 Placeholder 兜底；已知节点 Label 空回退有效 Key，未知 Key 显示原文
//     key）。打开浮层浏览时仍显示当前真值并全选文本（直接键入会替换它，不追加），
//     未输入前不启用过滤、显示当前展开下的整棵树；当前选中路径的祖先会临时展开
//     并高亮当前项。关闭后输入仍聚焦时再次直接键入同样会替换恢复显示的真值。
//   - 键入查询只改输入文本、过滤视图与高亮：不改写 selected，不触发 OnChange，
//     不把任意输入写回值。默认过滤为去首尾空白后的大小写不敏感子串匹配：
//     TreeSelectTreeNodeFilterProp("label")（默认）匹配节点 Label，Label 为空回退
//     有效 Key；"key" 匹配有效 Key（Key 为空回退 Label）；非法 prop 回落 label。
//     TreeSelectFilterTreeNode 非 nil 时优先于 prop（input 为去空白后的查询文本，
//     node 为原始 TreeNode；返回 true 保留节点）；空查询不调用函数、直接全树。
//   - 过滤递归保留命中节点及其全部祖先；父节点命中时带其全部子树（不再过滤
//     后代）；子节点命中只保留命中后代。命中路径上的分支会自动临时展开，原有用
//     户展开状态保留；用户折叠自动展开分支后立即视为用户展开状态，该归属让渡
//     给用户：之后再展开的分支清空查询/关闭时不会作为自动展开收起。未被用户
//     折叠的自动展开在清除查询/关闭后收起（命中/选中路径仍需的除外）。清除
//     查询后可见键按“过滤结果 + 当前 expanded”计算，用户折叠立即生效；若当前
//     高亮被折叠隐藏，先立即清空高亮。若指针仍在浮层内（刚点过 switcher），
//     保持空高亮、抑制已选回退重定位——这样点击任意行（含已选/已高亮行）都会
//     改变 List 选择并正常提交/关闭；待指针离开浮层（或回到输入框）后，才回退
//     到已选且仍可见的节点（否则保持空高亮）。不会自动挑一个祖先/首行提交；
//     指针留在浮层内期间按 Enter 仍可提交“已选且仍可见”的节点（见下）。
//     过滤无命中时浮层显示 Locale.NoMatches「无匹配项」，不静默空白；输入查询
//     后自动高亮树前序第一个命中节点，无命中时无高亮。
//   - 清空查询文本（退格/删除）只恢复完整树与可导航高亮，不改变 selected；关闭
//     浮层时输入恢复显示当前真值、高亮回到选中项、查询过滤状态复位。再次打开
//     （或程序 selected.Set 后）恢复完整树与选中路径。程序 selected.Set 在关闭
//     或浏览态同步输入显示；若当时有活动搜索文本，则以新真值复位显示并恢复
//     完整树（不遗留旧查询）。
//
// 键盘与提交（输入框聚焦时）：
//   - ↑/↓/Home/End 在当前过滤视图的**可见**树行（过滤结果 + 当前 expanded）间
//     移动高亮（↑↓ 到端不环绕；无命中时无操作）；高亮被手工折叠清空后按 ↓/Home
//     落到首个可见行、↑/End 落到末个可见行，再次展开后导航照常。关闭态按
//     ↓/↑/Home/End 会打开浮层并定位首/末可见行；关闭态
//     Enter 打开浮层浏览；打开态 Enter 提交当前可见高亮并关闭。若当前没有
//     可见高亮（例如鼠标折叠分支后指针仍停在浮层内、保持空高亮），但已选值
//     仍在当前可见键（过滤结果 + 当前 expanded）内，Enter 只提交这个仍可见的
//     已选值并关闭，不重设高亮、不提交隐藏节点/祖先/首行；无可见高亮且已选
//     不可见/未选/无选中时不提交、不关闭、不把输入文本写回。Enter/点击提交
//     的 key 已选时只关闭、不回调；不同则写 selected 并恰一次 OnChange。
//     点击行提交并关闭（包括点击
//     已高亮/已选行）；点击 switcher 只展开折叠、不提交；Esc、点击外部、再次点
//     击触发器/输入框都关闭并恢复真值，不改值不回调（从树内点回输入框时该次
//     点击只归还焦点以继续输入并保持浮层打开，输入已聚焦后再点一次才关闭）。
//     焦点在树内时沿用 Tree 的
//     ↑↓/Home/End/←→/Enter 键盘模型（Enter 经 OnActivate 提交当前行）。
//   - 输入框聚焦时 Tab 仍可把焦点移进浮层树（沿用旧 TreeSelect 的树键盘）；
//     浮层对读屏暴露 RoleComboBox（Expanded 随开合/只读文本）/RolePopup/RoleTree/
//     RoleTreeItem；不新增 ActiveDescendant。RTL 下触发器与浮层按现有布局镜像。
//   - AllowClear 仅在 selected 非空且 !Disabled 时显示：点击清空 selected 与
//     query/过滤、恢复完整树（若浮层打开保持打开），值真正变化时恰一次
//     OnChange；仅输入了查询但未选值时无清除按钮（清空靠退格）。Disabled 时
//     输入框禁用、不可聚焦/开合/过滤/清除，也不清空已有 selected；程序 Set 仍
//     更新显示。
//   - ShowSearch 分支复用 TreeSelectTreeLine / BlockNode / DefaultExpandAll /
//     SwitcherIcon / TitleRender 外观透传，以及 Size / Placeholder / AriaLabel /
//     Invalid / Warning / AllowClear / Disabled / OnChange；Loading / OnClick
//     不生效。过滤仍按 n.Label / Key / 自定义谓词，不读取自定义标题文字。
//     不提供 Checked 搜索、maxCount、tags、labelInValue、无复选框 multiple、
//     draggable/loadData 等（另有静态树键盘/滚动/焦点行为不回归）。
func TreeSelectShowSearch() ControlOption {
	return func(c *controlConfig) { c.treeSelectShowSearch = true }
}

// TreeSelectTreeNodeFilterProp 设置 ShowSearch 的默认匹配字段（antd
// treeNodeFilterProp）：传 "key" 按节点有效 Key（Key 为空回退 Label）匹配；传
// "label" 或任何非法值回落 "label"（默认），按节点 Label 匹配、Label 为空回退
// 有效 Key。上游默认 "value"，本地 TreeNode 没有 value 字段（Key 即标识），故
// 默认 label，这是与上游的显式差异。TreeSelectFilterTreeNode 非 nil 时函数优先
// 于本选项。仅 TreeSelectShowSearch 开启的旧单值 TreeSelect 读取；其它入口/未
// 开搜索忽略。
func TreeSelectTreeNodeFilterProp(p string) ControlOption {
	return func(c *controlConfig) {
		if p == "key" {
			c.treeSelectFilterProp = "key"
		} else {
			c.treeSelectFilterProp = "label"
		}
	}
}

// TreeSelectFilterTreeNode 设置 ShowSearch 的自定义节点过滤（antd
// filterTreeNode）：fn(input, node) 返回 true 表示节点命中；input 为去首尾空白
// 后的当前查询文本（空查询不调用、直接显示全树），node 为原始 TreeNode。函数
// 非 nil 时优先于 TreeSelectTreeNodeFilterProp；传 nil 忽略（回落 prop）。命中
// 节点保留其全部祖先；父节点命中则保留其全部子树（不再过滤后代）；匹配为
// 大小写敏感等语义完全由 fn 决定。仅 TreeSelectShowSearch 开启的旧单值
// TreeSelect 读取；TreeSelectChecked/未开搜索忽略。
func TreeSelectFilterTreeNode(fn func(input string, node TreeNode) bool) ControlOption {
	return func(c *controlConfig) { c.treeSelectFilterTreeNode = fn }
}

// treeSelectStrategyOf 归一化策略：零值、空串与未知值回落 TreeSelectShowChild。
func treeSelectStrategyOf(k TreeSelectStrategyKind) TreeSelectStrategyKind {
	switch k {
	case TreeSelectShowParent, TreeSelectShowAll:
		return k
	default:
		return TreeSelectShowChild
	}
}

// treeSelectExpandedSet 返回控件自持的初始展开集合：TreeSelectTreeDefaultExpandAll
// 开启时包含全部有子节点的节点 Key，否则为空。之后用户操作直接改该集合。
func treeSelectExpandedSet(cfg *controlConfig, nodes []TreeNode) *ui.Set[string] {
	if cfg.treeSelectDefaultExpandAll {
		return ui.NewSet(treeBranchKeys(nodes, treeSelectNodeKey)...)
	}
	return ui.NewSet[string]()
}

// treeSelectTreeAppearance 把 TreeSelect 外观透传选项映射为内部 TreeOption。
// 默认全关时返回 nil，Tree 的调用参数与旧版逐项一致。
func treeSelectTreeAppearance(cfg *controlConfig) []TreeOption {
	var opts []TreeOption
	if cfg.treeSelectShowLine {
		opts = append(opts, TreeShowLine())
	}
	if cfg.treeSelectBlockNode {
		opts = append(opts, TreeBlockNode())
	}
	if cfg.treeSelectTitleRender != nil {
		opts = append(opts, TreeTitleRender(cfg.treeSelectTitleRender))
	}
	if cfg.treeSelectSwitcherIcon != nil {
		opts = append(opts, TreeSwitcherIcon(cfg.treeSelectSwitcherIcon))
	}
	return opts
}

// TreeSelectCheckStrictly 设置 TreeSelectChecked 的父子勾选是否完全解耦
// （antd TreeSelect 的 treeCheckStrictly，默认 false）。
//
// true 时父子勾选互不传导、不产生半选：checked 集合的成员即实际勾选，勾选/取消
// 只改当前节点；触发器按 TreeSelectShowCheckedStrategy 过滤 Set 的树内成员后
// 显示（默认 SHOW_CHILD：父子同选时隐藏被全选子项代表的父；SHOW_PARENT 可由父
// 代表隐藏子；SHOW_ALL 显示全部）。false 时沿用 Tree 的三态传导（父子全选/半选
// 联动），触发器套用同一策略，默认 SHOW_CHILD 只显示全选叶子。
// 本选项仅 TreeSelectChecked 读取；旧单值 TreeSelect 与其它控件忽略它。
func TreeSelectCheckStrictly(b bool) ControlOption {
	return func(c *controlConfig) { c.treeCheckStrictly = b }
}

// TreeSelectChecked 可勾选的树形下拉多选（antd TreeSelect 的 treeCheckable
// 入口）；旧单值 TreeSelect(selected *ui.Signal[string], …) 的签名、交互、外观
// 与测试全部保持不变，二者互不影响。
//
// checked 是勾选状态的真源（*ui.Set[string]，不可为 nil；传 nil 按包 nil 契约
// 在构建期 panic）。非严格模式（默认）下它使用 TreeChecked 的规范 checkedKeys：
// 全选叶子 + 完全选中的父分支，半选父分支不写入、由树结构实时推导；严格模式
// （TreeSelectCheckStrictly(true)）下 Set 成员就是实际勾选，父子解耦且无半选。
// 用户勾选/取消会把规范化后的新集合写回 checked，然后调用一次共享 OnChange
// （无参数，读取 checked.Peek()/PeekKeys()）；程序写 checked 只刷新界面/摘要，
// 不触发 OnChange。Set 中不存在于树的未知 Key 被忽略（下次用户写回时剔除）。
//
// 触发器摘要由 TreeSelectShowCheckedStrategy 决定（默认 TreeSelectShowChild，
// 零值/未知策略同样回落 SHOW_CHILD）：非严格默认只显示全选叶子的 Label（含完全
// 选中父分支下的叶子），按树前序以 ", " 连接，不显示仅半选或已被叶子代表的父
// 节点；SHOW_PARENT 只显示被选中父分支代表的节点；SHOW_ALL 显示规范视图中的
// 全部已选节点。严格模式 Set 即过滤视图，同一策略照样应用（默认 SHOW_CHILD 会
// 隐藏被全选子项代表的父；SHOW_ALL 显示全部）；禁用父/禁用子与半选规则见
// TreeSelectShowCheckedStrategy 的 godoc。摘要取节点 Label，Label 为空回退 Key
// （空 Key 回退 Label），两者都空跳过；全部节点被过滤或没有可显示文字时按无选中
// 显示 Placeholder。未知 Key 始终忽略、不参与任何策略（与 TreeChecked 一致）。
// 文字单行省略、不引入 tag/换行，不增高触发器；旧单值触发器不变。
//
// 共享选项 Size / Disabled / OnChange / Placeholder / AllowClear / AriaLabel /
// Invalid / Warning 生效（Loading / OnClick 不生效，与旧 TreeSelect 一致）。
// TreeSelectCheckStrictly 与 TreeSelectShowCheckedStrategy 仅本入口读取；
// TreeSelectTreeLine / TreeSelectTreeBlockNode / TreeSelectTreeDefaultExpandAll /
// TreeSelectTreeSwitcherIcon / TreeSelectTreeTitleRender 透传给内部 Tree（默认
// 全关/无标题渲染，不传时像素/行为不变）。TreeSelectTreeTitleRender 只替换树行
// 标题视觉，本入口的触发器摘要仍只取节点 Label（不读取自定义标题文字），
// 勾选/策略/展开/键盘/Disabled 语义不变。
// TreeSelectShowSearch / TreeSelectTreeNodeFilterProp / TreeSelectFilterTreeNode
// 仅旧单值 TreeSelect 读取，本入口忽略（可勾选入口暂不支持搜索）。
// 无选中（或策略/空 Label 导致摘要为空）时 AllowClear 按钮隐藏；有可显示选中项
// 时显示清除按钮，点击清空整个 checked 并恰调用一次 OnChange（Set 本来为空时
// 不清空、不回调）。策略只影响摘要及其派生的 Placeholder / 读屏名 / Clear 显隐，
// 不改写 Set、不改 Tree 勾选/半选/传导，也不改变 OnChange 读全集的契约。
// Disabled(true) 只禁止打开/触发与清除，不清空已有 Set。
//
// 浮层复用 Tree 的三态复选框（TreeCheckable / TreeChecked / TreeCheckStrictly /
// TreeExpanded / TreeSelected / TreeOnCheck），并做 TreeSelect 专属交互：
//   - 点击节点标题 / 整行（复选框与展开箭头自身的命中区除外）切换该行勾选，
//     浮层保持打开；该行同时成为键盘当前行/高亮（控件内部状态，不提交单值
//     selected 语义）。TreeNode.Disabled 的节点不可由用户勾选（标题/整行点击
//     也不切换），程序 Set 仍可显式包含它。
//   - 点击复选框只切换勾选，不改当前行高亮，不展开、不收起。
//   - 点击 switcher 只展开/折叠，不勾选、不高亮、不收起；折叠分支上的勾选仍
//     包含隐藏后代（Tree 的三态传导语义）。
//   - 键盘：Tab 把树作为一个焦点站；↑/↓/Home/End 移动当前行，→/← 展开折叠或
//     进出子节点；Space 与 Enter 都切换当前行勾选且**不关闭浮层、不展开分支**
//     （对齐 rc-tree-select：checkable 等价 multiple，Enter 走勾选而不是提交；
//     本库 Space 同样切勾选）。带修饰键的 Space/Enter 不处理。方向键移动当前
//     行不触发 OnChange；禁用当前行上 Space/Enter 无操作（吞掉）。
//   - Esc、点击外部、再次点击触发器都会收起浮层，不改 checked、不回调；展开
//     集合由控件内部持有，跨开关保留（程序 Set 刷新也不重置）；
//     TreeSelectTreeDefaultExpandAll 在构建时把集合初始化为全部分支（用户折叠后
//     保持）；重建整个控件时内部展开与当前行重新开始（不暴露 Expanded 选项）。
//
// 无障碍：触发器是 RolePopUpButton，读屏名为 AriaLabel（显式给出时）否则为
// 当前摘要 / 占位文字；浮层是 RoleTree + RoleTreeItem，Tab 仍只停在触发器和树
// （复选框不新增 Tab 站）。与 TreeCheckable 相同的已知 MyGo 边界：当前
// RoleTreeItem 的 presentational 语义使树内复选框的 RoleCheckBox / Checked /
// AccessMixed / Disabled / Label 不进入无障碍树，仅暴露树行本身的 Selected /
// Expanded / 焦点；不宣称完整读屏复选语义。
//
// 与上游差异：Set 是 Tree 的规范全集（非严格含被叶子代表的父分支），而上游
// SHOW_CHILD/SHOW_PARENT 对外回传/显示过滤后 keys；本地 OnChange 无参数，调用方
// 读 Set 全集。策略过滤只作用于摘要，不改写 Set。未知 Key 在所有策略中忽略
// （上游对无实体 Key 保留原文）；非严格 SHOW_CHILD 对被禁用且无已选子项的显式
// 已选分支保留自身 Label。不提供搜索（TreeSelectShowSearch 仅旧单值入口）/
// labelInValue / tags / maxCount / 无复选框的 multiple、draggable、loadData
// 等（节点标题渲染用 TreeSelectTreeTitleRender）；旧 TreeSelect 的 OnActivate
// 单值提交语义不用于本入口。勾选并由 Tree 既有实现承担三态/Disabled/单 mark
// 绘制与读屏边界。
func TreeSelectChecked(checked *ui.Set[string], nodes []TreeNode, opts ...ControlOption) ui.Element {
	if checked == nil {
		panic("ant.TreeSelectChecked: checked is nil")
	}
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)
	strict := cfg.treeCheckStrictly

	checkInfo := treeCheckIndex(nodes, treeSelectNodeKey)
	labels := treeSelectNodeLabels(nodes)

	open := ui.NewSignal(false)
	// treeSel 只维护浮层里的当前行/键盘高亮（与旧 TreeSelect 的内部高亮类似），
	// 不是对外状态；本入口没有单值 selected 信号。由 Tree 的 listSel 同步写入。
	treeSel := ui.NewSignal("")
	// 控件自持展开集，跨浮层开关与程序 Set 刷新保留；不暴露。
	// TreeSelectTreeDefaultExpandAll 只在构建时初始化全部分支 Key。
	expanded := treeSelectExpandedSet(cfg, nodes)

	summary := func() string {
		return treeSelectCheckedSummary(checkInfo, labels, checked, strict, cfg.treeSelectStrategy)
	}
	// TreeOnCheck 只在用户经复选框、整行点击、Space/Enter（或双击激活）改选后
	// 调用一次，此时 Tree 已把新集合写回 checked 并必然改变了集合；程序写 Set
	// 不进入这里。回调无参数，调用方读 checked.Peek()。
	onTreeCheck := func(_, _ []string) {
		if cfg.onChg != nil {
			cfg.onChg()
		}
	}

	trigger := triggerBox(t,
		summary,
		func() bool { return summary() == "" },
		cfg,
		func() {
			if checked.PeekLen() == 0 {
				return
			}
			if checked.Clear() && cfg.onChg != nil {
				cfg.onChg()
			}
		},
		open.Get,
	)
	trigger.Role(ui.RolePopUpButton).Focusable().FocusRing(false)
	if cfg.label == "" {
		// 显式 AriaLabel 由 triggerBox 设置；否则读屏名为当前摘要（空则占位），
		// 不让子元素（清除按钮「清空选择」等）拼进名字。
		trigger.Label(func() string {
			if s := summary(); s != "" {
				return s
			}
			return cfg.placeholder()
		})
	}
	if cfg.disabled {
		// 只禁触发/开合/清除；不清空已选 Set，程序写 Set 仍刷新摘要。
		trigger.Disabled(true).DimDisabled(false)
	} else {
		trigger.OnClick(func() {
			// 与旧 TreeSelect 相同的 toggle：再次点触发器收起浮层，不改值。
			open.Set(!open.Peek())
		})
		trigger.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 {
				return false
			}
			switch k.Key {
			case ui.KeyEnter, ui.KeySpace:
				open.Set(!open.Peek())
				return true
			case ui.KeyDown:
				if !open.Peek() {
					open.Set(true)
				}
				return true
			}
			return false
		})
	}
	ui.PopoverBase(trigger, open, func(panel ui.Element) {
		// 同 TreeSelect：树内 / 面板内的 Esc 也要先归回触发器再关闭。
		panel.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 || k.Key != ui.KeyEscape || !open.Peek() {
				return false
			}
			trigger.Focus()
			open.Set(false)
			return true
		})
		internal.PopupPanelSlide(t, panel)
		// 与旧 TreeSelect / Select / Cascader 一致：下拉最小宽度对齐触发器。
		if w := trigger.Bounds().W; w > 0 {
			panel.Style(s.MinWidth(w))
		}
		box := ui.Column().
			Style(s.Width(t.Space(56)), s.MaxHeight(t.Space(40)), s.Padding(t.Space(1)))
		box.Children(func() {
			// 与旧 TreeSelect 相同的固定高度滚动视口（Tree 超出行不溢出面板）。
			ui.Box().Style(
				s.Width(s.Fill),
				s.MaxHeight(t.Space(38)),
				s.Overflow(s.Scroll),
			).Children(func() {
				treeOpts := []TreeOption{
					TreeCheckable(),
					TreeChecked(checked),
					TreeCheckStrictly(strict),
					TreeExpanded(expanded),
					TreeSelected(treeSel),
					TreeOnCheck(onTreeCheck),
					treeSize(cfg.controlSize()),
					// 私有：整行/标题点击与 Enter 切勾选且不关闭、不展开、不提交
					// 单值；复选框与 switcher 的独立命中区保持原语义。
					treeCheckRowClick(),
				}
				treeOpts = append(treeOpts, treeSelectTreeAppearance(cfg)...)
				Tree(nodes, treeOpts...)
			})
		})
	})
	return trigger
}

// treeSelectNodeKey 与 Tree 的节点 Key 回退规则一致：Key 留空时用 Label。
func treeSelectNodeKey(n TreeNode) string {
	if n.Key != "" {
		return n.Key
	}
	return n.Label
}

// treeSelectNodeLabels 按与 treeCheckIndex 相同的前序（重复 Key 只取首项并跳过
// 其子树）收集 Key → Label，供触发器摘要按树前序取 Label。
func treeSelectNodeLabels(nodes []TreeNode) map[string]string {
	labels := make(map[string]string, len(nodes))
	var walk func([]TreeNode)
	walk = func(ns []TreeNode) {
		for _, n := range ns {
			k := treeSelectNodeKey(n)
			if _, seen := labels[k]; seen {
				continue
			}
			labels[k] = n.Label
			if len(n.Children) > 0 {
				walk(n.Children)
			}
		}
	}
	walk(nodes)
	return labels
}

// treeSelectStrategyKeys 把过滤视图（非严格：Tree 三态规范视图的全选节点；
// 严格：Set 的树内成员）按 TreeSelectShowCheckedStrategy 过滤成摘要 Key 列表。
// keys 已按树前序排列，返回保持该顺序。规则对齐上游 strategyUtil：
//   - SHOW_ALL：原样（视图中的全部已选节点）；
//   - SHOW_PARENT：父在视图集合中、且父与当前节点都未 Disabled 时隐藏当前子；
//     禁用父/禁用子保留自身；
//   - SHOW_CHILD：节点有子节点、至少一个子在视图集合中，且全部子节点都已选中
//     或 Disabled 时隐藏该父；被禁用且无已选子项的显式已选分支保留自身。
//
// 未知 Key 不在 keys 中（由 TreeChecked 既有规则排除，不参与任何策略）。
func treeSelectStrategyKeys(info *treeCheckInfo, keys []string, strategy TreeSelectStrategyKind) []string {
	strategy = treeSelectStrategyOf(strategy)
	if strategy == TreeSelectShowAll || len(keys) == 0 {
		return keys
	}
	selected := make(map[string]bool, len(keys))
	for _, k := range keys {
		selected[k] = true
	}
	out := make([]string, 0, len(keys))
	switch strategy {
	case TreeSelectShowParent:
		for _, k := range keys {
			ent := info.nodes[k]
			if ent != nil && ent.parent != "" {
				if pe := info.nodes[ent.parent]; pe != nil && !pe.disabled && !ent.disabled && selected[ent.parent] {
					continue
				}
			}
			out = append(out, k)
		}
	default: // TreeSelectShowChild
		for _, k := range keys {
			ent := info.nodes[k]
			if ent != nil && len(ent.children) > 0 {
				some, every := false, true
				for _, ck := range ent.children {
					ce := info.nodes[ck]
					disabled := ce != nil && ce.disabled
					if selected[ck] {
						some = true
					}
					if !disabled && !selected[ck] {
						every = false
					}
				}
				// 上游 SHOW_CHILD：子项里已有被选中的，且每个子项都已全选或
				// 禁用（被父分支的选中代表），则摘要省去父分支。
				if some && every {
					continue
				}
			}
			out = append(out, k)
		}
	}
	return out
}

// treeSelectCheckedSummary 生成 TreeSelectChecked 的触发器摘要：
//   - 先按 strict 得到过滤视图的已选 Key：非严格（strict=false）用 Tree 的三态
//     规范化视图（全选叶子 + 完全选中父；半选父不入选），严格（strict=true）用
//     Set 的树内成员；
//   - 再按 TreeSelectShowCheckedStrategy（默认/非法值回落 SHOW_CHILD）过滤：
//     SHOW_ALL 全部视图成员；SHOW_PARENT 父代表隐藏未禁用子；SHOW_CHILD 全选
//     父由全选叶子代表，被禁用且无已选子项的显式已选分支保留自身。
//
// 顺序固定为树前序；Label 空回退 Key，两者都空跳过。未知 Key 不显示。开头用
// checked.Len() 订阅整个 Set，使程序写 Set / 用户勾选都即时刷新文字；PeekHas
// 只读不额外订阅。无任何可显示项时返回 ""（触发器按 Placeholder 渲染，Clear
// 隐藏）；策略只读 Set，绝不改写它。
func treeSelectCheckedSummary(info *treeCheckInfo, labels map[string]string, checked *ui.Set[string], strict bool, strategy TreeSelectStrategyKind) string {
	if checked.Len() == 0 {
		return ""
	}
	raw := make(map[string]bool, len(info.keys))
	for _, k := range info.keys {
		if checked.PeekHas(k) {
			raw[k] = true
		}
	}
	var view treeCheckView
	if strict {
		view = treeCheckStrictView(info, raw)
	} else {
		view = treeCheckFill(info, raw)
	}
	keys := treeSelectStrategyKeys(info, view.checkedKeys, strategy)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		label := labels[k]
		if label == "" {
			label = k
		}
		if label != "" {
			parts = append(parts, label)
		}
	}
	return strings.Join(parts, ", ")
}

// treeSelectNodeMatches 判断节点是否命中 ShowSearch 查询（input 已去首尾空白且
// 非空）：fn 非 nil 时完全按 fn；否则默认大小写不敏感子串匹配。prop=="key" 匹配
// 有效 Key（Key 空回退 Label）；label（默认/非法回落）匹配 Label，Label 空回退
// 有效 Key。TreeNode 没有 value 字段，故默认 label 而非上游 value。
func treeSelectNodeMatches(n TreeNode, input, prop string, fn func(input string, node TreeNode) bool) bool {
	if fn != nil {
		return fn(input, n)
	}
	target := n.Label
	if prop == "key" {
		target = treeSelectNodeKey(n)
	} else if target == "" {
		target = treeSelectNodeKey(n)
	}
	return strings.Contains(strings.ToLower(target), strings.ToLower(input))
}

// treeSelectFilterNodes 递归过滤 ShowSearch 的树，返回过滤后的树、树前序第一个
// 命中 Key、以及过滤结果里所有带子节点的分支 Key（用于临时自动展开命中路径）。
// 命中节点保留其全部祖先并原样带全部子树（不再过滤后代）；未命中的节点只有
// 在至少一个子节点命中时才保留（Children 换成本次过滤后的子节点）。无命中时
// filtered 为空、first 为空、branches 为空。input 必须已去空白且非空。
func treeSelectFilterNodes(nodes []TreeNode, input, prop string, fn func(input string, node TreeNode) bool) (filtered []TreeNode, first string, branches []string) {
	var walk func([]TreeNode) ([]TreeNode, string)
	walk = func(ns []TreeNode) (out []TreeNode, hit string) {
		for _, n := range ns {
			k := treeSelectNodeKey(n)
			if treeSelectNodeMatches(n, input, prop, fn) {
				out = append(out, n)
				if hit == "" {
					hit = k
				}
				continue
			}
			if len(n.Children) == 0 {
				continue
			}
			kids, childHit := walk(n.Children)
			if len(kids) == 0 {
				continue
			}
			nn := n
			nn.Children = kids
			out = append(out, nn)
			if hit == "" {
				hit = childHit
			}
		}
		return out, hit
	}
	filtered, first = walk(nodes)
	var collect func([]TreeNode)
	collect = func(ns []TreeNode) {
		for _, n := range ns {
			if len(n.Children) > 0 {
				branches = append(branches, treeSelectNodeKey(n))
				collect(n.Children)
			}
		}
	}
	collect(filtered)
	return filtered, first, branches
}

// treeSelectAncestorKeys 返回 key 节点的全部祖先 Key（不含自身），树前序路径；
// 未知 key 返回 nil。
func treeSelectAncestorKeys(nodes []TreeNode, key string) []string {
	var find func([]TreeNode, []string) []string
	find = func(ns []TreeNode, path []string) []string {
		for _, n := range ns {
			k := treeSelectNodeKey(n)
			if k == key {
				return append([]string(nil), path...)
			}
			if len(n.Children) > 0 {
				next := make([]string, 0, len(path)+1)
				next = append(next, path...)
				next = append(next, k)
				if p := find(n.Children, next); p != nil {
					return p
				}
			}
		}
		return nil
	}
	return find(nodes, nil)
}

// treeSelectVisibleKeys 返回当前展开集合下可见的树行 Key（树前序）。
func treeSelectVisibleKeys(nodes []TreeNode, expanded *ui.Set[string]) []string {
	var out []string
	var walk func([]TreeNode)
	walk = func(ns []TreeNode) {
		for _, n := range ns {
			k := treeSelectNodeKey(n)
			out = append(out, k)
			if len(n.Children) > 0 && expanded.PeekHas(k) {
				walk(n.Children)
			}
		}
	}
	walk(nodes)
	return out
}

func treeSelectKeysContain(keys []string, key string) bool {
	for _, k := range keys {
		if k == key {
			return true
		}
	}
	return false
}

// treeSelectSearch 实现 TreeSelect 的 ShowSearch 第一片（旧单值入口专属）。
// 触发器是 inputFrame 风格的可编辑 RoleComboBox 输入框；query 只影响过滤视图/
// 高亮，selected 是唯一真源。收起时输入显示 selected 的 Label/Key（空则占位），
// 打开浏览显示真值并全选文本（键入替换），未输入前不启用过滤；键入后按选项
// 过滤树（保留祖先/父命中带子树）、临时展开命中路径并高亮首命中；关闭/清空
// query/重开恢复完整树与选中路径。键盘/点击提交与旧 TreeSelect 一样写 selected
// 并关闭；无命中/无高亮 Enter 不提交。Disabled 渲染禁用输入且不进入搜索。
func treeSelectSearch(selected *ui.Signal[string], nodes []TreeNode, cfg *controlConfig, t *ui.Theme) ui.Element {
	c := ui.Current()
	prop := cfg.treeSelectFilterProp
	if prop != "key" {
		prop = "label"
	}
	fn := cfg.treeSelectFilterTreeNode
	// selectedDisplay 显示当前真值：空显示空（由 Placeholder 兜底）；已知节点取
	// Label，Label 空回退有效 Key；未知 Key 保留原文。旧 TreeSelect 的
	// triggerSelectedText 不在此分支内，行为不变。
	selectedDisplay := func(v string) string {
		if v == "" {
			return ""
		}
		if n, ok := findTreeNode(nodes, v); ok {
			if n.Label != "" {
				return n.Label
			}
			if k := treeSelectNodeKey(n); k != "" {
				return k
			}
		}
		return v
	}

	query := ui.NewSignal(selectedDisplay(selected.Peek()))
	open := ui.NewSignal(false)
	typed := ui.NewSignal(false)
	treeSel := ui.NewSignal(selected.Peek())
	expanded := treeSelectExpandedSet(cfg, nodes)

	pathAuto := map[string]bool{}
	searchAuto := map[string]bool{}
	suppressSet, suppressVal := false, ""
	internalSel, internalSelVal := false, ""
	querySync := false
	queryFirst, selectedFirst, treeFirst := true, true, true
	expandedFirst := true
	keyNav := false
	justFocused := false
	var keyTimer func()
	var relocateTimer func()
	hoverStash := ""
	pointerInPopup := false
	relocatePending := false
	var inp *ui.TextInputElement
	label := loc().SelectSearchLabel
	if cfg.label != "" {
		label = cfg.label
	}

	setQuerySilent := func(v string) {
		if query.Peek() == v {
			return
		}
		querySync = true
		query.Set(v)
	}
	setTreeSelSilent := func(k string) {
		if treeSel.Peek() == k {
			return
		}
		suppressSet, suppressVal = true, k
		treeSel.Set(k)
	}
	// selectAllInput 全选输入框当前文本：打开浏览/关闭恢复真值/程序 Set 后，
	// 直接键入会替换文本而不是把新字符追加到 Label 中。
	selectAllInput := func() {
		if inp == nil {
			return
		}
		if n := len([]rune(query.Peek())); n > 0 {
			inp.SetTextSelection(0, n)
		}
	}
	// selectAllInputSoon 在程序同步文本后下一事件循环再全选：TextInput 的文本
	// 由值信号经 effect 载入编辑器，同步调用 SetTextSelection 时编辑器还是旧
	// 文本，选区会被旧长度截短；延后一拍再按新文本长度全选。
	selectAllInputSoon := func() { c.After(0, selectAllInput) }
	cancelKeyNav := func() {
		keyNav = false
		if keyTimer != nil {
			keyTimer()
			keyTimer = nil
		}
	}
	cancelRelocate := func() {
		if relocateTimer != nil {
			relocateTimer()
			relocateTimer = nil
		}
	}
	clearPathAuto := func() {
		for k := range pathAuto {
			if !searchAuto[k] {
				expanded.Delete(k)
			}
			delete(pathAuto, k)
		}
	}
	clearSearchAuto := func() {
		for k := range searchAuto {
			// 先让渡归属再改集合：expanded 的 watcher 可能被这次删除唤醒，只有
			// searchAuto 中已不存在的键才表示用户手工折叠。
			delete(searchAuto, k)
			if !pathAuto[k] {
				expanded.Delete(k)
			}
		}
	}
	clearAllAuto := func() {
		clearSearchAuto()
		clearPathAuto()
	}
	// syncPathAuto 临时展开当前选中项的祖先路径；它只记下自己新增的 Key，用户
	// 原本展开的分支不记、不收起。
	syncPathAuto := func() {
		clearPathAuto()
		sel := selected.Peek()
		if sel == "" {
			return
		}
		for _, k := range treeSelectAncestorKeys(nodes, sel) {
			if searchAuto[k] {
				delete(searchAuto, k)
				pathAuto[k] = true
			} else if !expanded.PeekHas(k) {
				expanded.Add(k)
				pathAuto[k] = true
			}
		}
	}
	// syncSearchAuto 临时展开过滤结果中所有带子节点的分支（命中路径 + 父命中
	// 的全子树）。只记下自己新增的 Key；用户原展开/选中路径展开的不记。用户
	// 之后手工折叠会用 expanded watcher 把这枚 Key 从 searchAuto 让渡出去，之后
	// 即使再展开也算用户自己的展开，清空查询/关闭不收起。
	syncSearchAuto := func(branches []string) {
		clearSearchAuto()
		for _, k := range branches {
			if pathAuto[k] {
				continue
			}
			if !expanded.PeekHas(k) {
				searchAuto[k] = true
				expanded.Add(k)
			}
		}
	}
	activeQPeek := func() string {
		if !typed.Peek() {
			return ""
		}
		return strings.TrimSpace(query.Peek())
	}
	// currentVisibleKeys 给出当前过滤/展开语境下可导航/可提交的 Key：活动查询
	// 非空时为“过滤结果中当前展开可见”的行（初始 syncSearchAuto 会自动展开全部
	// 命中分支，但用户之后手工折叠立即生效）；否则为整棵当前展开下可见行。
	currentVisibleKeys := func() []string {
		if q := activeQPeek(); q != "" {
			filtered, _, _ := treeSelectFilterNodes(nodes, q, prop, fn)
			return treeSelectVisibleKeys(filtered, expanded)
		}
		return treeSelectVisibleKeys(nodes, expanded)
	}
	highlightForBrowse := func() {
		keys := currentVisibleKeys()
		sel := selected.Peek()
		if sel != "" && treeSelectKeysContain(keys, sel) {
			setTreeSelSilent(sel)
		} else if len(keys) > 0 {
			setTreeSelSilent(keys[0])
		} else {
			setTreeSelSilent("")
		}
	}
	// scheduleRelocate 在指针不在浮层内时，100ms 后把被折叠隐藏的高亮重定位到
	// 已选且仍可见的项。100ms 是为了过 Tree switcherPick 的 80ms 还原窗口；
	// 期间若指针进入浮层，hover 会 cancelRelocate 并把进入前的 hover 清空逻辑
	// 保留下来——指针一直在浮层内时绝不把 treeSel 重设成已选行，否则随后点击该
	// 已选/已高亮行不改变 List 选择，无法 commit/close（R16-01）。待重定位在
	// 指针离开浮层后由 OnHover(false) 再调度；Esc/关闭/程序 Set/新查询会取消。
	scheduleRelocate := func() {
		cancelRelocate()
		relocateTimer = c.After(100*time.Millisecond, func() {
			relocateTimer = nil
			if !open.Peek() {
				relocatePending = false
				return
			}
			if pointerInPopup {
				// 指针仍在浮层里：保持空高亮，让点击任意行（含已选行）都会改变
				// List 选择并提交/关闭；离开浮层后 hover(false) 会再调度。
				return
			}
			keys := currentVisibleKeys()
			if cur := treeSel.Peek(); cur != "" && treeSelectKeysContain(keys, cur) {
				relocatePending = false
				return
			}
			if s := selected.Peek(); s != "" && treeSelectKeysContain(keys, s) {
				setTreeSelSilent(s)
			}
			relocatePending = false
		})
	}
	// expanded：Tree 的展开集合由本控件持有但由 Tree 直接切换（switcher 点击、
	// 树内 ←/→）。每次集合变化：
	//   - 把用户手工折叠掉的自动展开键从 searchAuto 让渡出去（见 clearSearchAuto/
	//     syncSearchAuto 的归属约定）；
	//   - 浮层打开时若当前高亮已落在隐藏键或不在新可见行中，立即清空；若有已选
	//     且仍可见的项，稍后重定位到它（不自动挑祖先/首行，避免折叠后按 Enter
	//     误提交一个用户没点过的祖先；↓/Home/End 会从空高亮移到当前可见行）。
	//     已选也不可见时保持无高亮，Enter 因只提交可见高亮而不生效。
	//     “稍后”是因为 Tree 的 switcher 点击先用 switcherPick 把 List 的同一次
	//     选择还原回旧值（80ms 窗口），当场写高亮会被它撤销；100ms 后（等窗口
	//     过去）再按当前可见键/已选值重定位并重新同步 List，保证高亮真的可见、
	//     不出现“信号有高亮但无 Selected 行”。重定位前的空高亮期间 Enter 安全
	//     不提交。若此刻指针在浮层内（刚点过 switcher），100ms 回调不重设高亮，
	//     保持空高亮让点击任何行都改变 List 选择→commit/close；离开浮层后才
	//     恢复已选可见项的回退重定位（见 pointerInPopup/scheduleRelocate）。
	ui.WatchFunc(func() []string { return expanded.Keys() }, func(_, _ []string) {
		if expandedFirst {
			expandedFirst = false
			return
		}
		cancelRelocate()
		relocatePending = false
		for k := range searchAuto {
			if !expanded.PeekHas(k) {
				delete(searchAuto, k)
			}
		}
		if !open.Peek() {
			return
		}
		keys := currentVisibleKeys()
		if cur := treeSel.Peek(); cur != "" && treeSelectKeysContain(keys, cur) {
			return
		}
		setTreeSelSilent("")
		if sel := selected.Peek(); sel != "" && treeSelectKeysContain(keys, sel) {
			relocatePending = true
			if !pointerInPopup {
				scheduleRelocate()
			}
			return
		}
	}, nil)
	onUserQuery := func(v string) {
		cancelRelocate()
		relocatePending = false
		clearSearchAuto()
		q := strings.TrimSpace(v)
		if q == "" {
			highlightForBrowse()
			return
		}
		_, first, branches := treeSelectFilterNodes(nodes, q, prop, fn)
		syncSearchAuto(branches)
		if first != "" {
			setTreeSelSilent(first)
		} else {
			setTreeSelSilent("")
		}
	}
	commit := func(k string) {
		if k == "" {
			return
		}
		cancelKeyNav()
		changed := selected.Peek() != k
		if changed {
			internalSel, internalSelVal = true, k
			selected.Set(k)
		}
		open.Set(false)
		// 与基础 TreeSelect 同一焦点契约：beta.19 浮层退场会先清掉面板内
		// 焦点再归还锚点；先把焦点交回 ShowSearch 输入框，避免 Form onBlur
		// 在瞬态空焦点上误校验。
		if inp != nil {
			inp.Focus()
		}
		if changed && cfg.onChg != nil {
			cfg.onChg()
		}
	}
	clearValue := func() {
		if selected.Peek() == "" {
			return
		}
		cancelKeyNav()
		internalSel, internalSelVal = true, ""
		selected.Set("")
		typed.Set(false)
		clearAllAuto()
		setQuerySilent("")
		if open.Peek() {
			highlightForBrowse()
		} else {
			setTreeSelSilent("")
		}
		if cfg.onChg != nil {
			cfg.onChg()
		}
	}
	openBrowse := func(mode string) {
		if cfg.disabled || open.Peek() {
			return
		}
		justFocused = false
		clearAllAuto()
		typed.Set(false)
		syncPathAuto()
		setQuerySilent(selectedDisplay(selected.Peek()))
		selectAllInput()
		open.Set(true)
		keys := currentVisibleKeys()
		target := ""
		switch mode {
		case "first":
			if len(keys) > 0 {
				target = keys[0]
			}
		case "last":
			if len(keys) > 0 {
				target = keys[len(keys)-1]
			}
		default:
			target = selected.Peek()
			if target == "" || !treeSelectKeysContain(keys, target) {
				target = ""
				if len(keys) > 0 {
					target = keys[0]
				}
			}
		}
		setTreeSelSilent(target)
	}
	moveSearchHighlight := func(key ui.Key) {
		keys := currentVisibleKeys()
		if len(keys) == 0 {
			setTreeSelSilent("")
			return
		}
		cur := treeSel.Peek()
		idx := -1
		for i, k := range keys {
			if k == cur {
				idx = i
				break
			}
		}
		switch key {
		case ui.KeyDown:
			if idx < 0 {
				idx = 0
			} else if idx+1 < len(keys) {
				idx++
			}
		case ui.KeyUp:
			if idx < 0 {
				idx = len(keys) - 1
			} else if idx > 0 {
				idx--
			}
		case ui.KeyHome:
			idx = 0
		case ui.KeyEnd:
			idx = len(keys) - 1
		}
		setTreeSelSilent(keys[idx])
	}

	// query：用户键入（非程序同步）打开浮层、按查询过滤并高亮首命中；清空 query
	// 恢复完整树/可导航高亮但不动 selected。
	ui.Watch(query.Get, func(v, _ string) {
		if queryFirst {
			queryFirst = false
			return
		}
		if querySync {
			querySync = false
			return
		}
		justFocused = false
		typed.Set(true)
		if !open.Peek() {
			syncPathAuto()
			open.Set(true)
		}
		onUserQuery(v)
	})
	// open：收起时撤销临时展开与搜索高亮，输入恢复显示当前真值。
	ui.Watch(open.Get, func(on, prev bool) {
		if on {
			// 新一轮打开：上一轮遗留的指针悬停/待重定位标记作废；指针位置由
			// 随后的 hover 事件重新告知。
			pointerInPopup = false
			relocatePending = false
			cancelRelocate()
			return
		}
		if !prev {
			return
		}
		cancelKeyNav()
		cancelRelocate()
		relocatePending = false
		pointerInPopup = false
		clearAllAuto()
		typed.Set(false)
		hoverStash = ""
		setTreeSelSilent(selected.Peek())
		setQuerySilent(selectedDisplay(selected.Peek()))
		selectAllInputSoon()
	})
	// selected：程序写值（非 commit/clear 内部写）时复位搜索显示/过滤，让输入
	// 显示、浮层过滤与真值一致；关闭态同时把高亮同步到新值。
	ui.Watch(selected.Get, func(v, _ string) {
		if selectedFirst {
			selectedFirst = false
			return
		}
		// 任何程序/内部写入 selected 都作废旧一轮的延迟高亮重定位，避免稍后
		// 定时器按旧状态重设 treeSel；内部提交/清值路径也在此取消。
		cancelRelocate()
		relocatePending = false
		if internalSel && v == internalSelVal {
			internalSel, internalSelVal = false, ""
			return
		}
		cancelKeyNav()
		typed.Set(false)
		if open.Peek() {
			clearSearchAuto()
			syncPathAuto()
			setQuerySilent(selectedDisplay(v))
			selectAllInputSoon()
			highlightForBrowse()
		} else {
			clearAllAuto()
			setQuerySilent(selectedDisplay(v))
			selectAllInputSoon()
			setTreeSelSilent(v)
		}
	})
	// treeSel：Tree 内部选中的镜像。程序/输入驱动的静默高亮由 suppress 忽略；
	// Tree 聚焦时的方向键/typeahead 由 keyNav 忽略提交（等 Enter/OnActivate）；
	// 鼠标点击行（含已高亮/已选行）与 Enter 提交走 commit。
	ui.Watch(treeSel.Get, func(v, _ string) {
		if treeFirst {
			treeFirst = false
			return
		}
		if suppressSet && suppressVal == v {
			suppressSet, suppressVal = false, ""
			return
		}
		if !keyNav {
			commit(v)
		}
		keyNav = false
		if keyTimer != nil {
			keyTimer()
			keyTimer = nil
		}
	})

	size := cfg.controlSize()
	frame := inputFrame(t, cfg)
	frame.Style(ui.Animate(&ui.Transition{Animation: selectTriggerMotion, Colors: true, Shadow: true}))
	if !cfg.disabled {
		inputFocusRing(frame, t, cfg)
		focusCol := inputStatusBaseWith(t, cfg.inputStatus(), formItemInvalidSnapshot().staticForStyle())
		frame.Style(s.When(open.Get,
			s.BorderColor(focusCol),
			s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 2, Color: focusCol.Alpha(0.1)}),
		))
	}
	frame.Style(s.Padding(0), s.Gap(0), s.Position(s.Relative))
	if cfg.disabled {
		frame.Style(s.TextColor(internal.TextDisabled(t)))
	} else {
		frame.Style(s.TextColor(internal.TextQuaternary(t)))
	}
	h := internal.ControlHeight(t, size)
	padX := internal.InputPaddingX(t, size)
	padY := (h - internal.ControlFont(t, size)*1.32) / 2
	frame.Children(func() {
		ui.Box().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			inp = ui.TextInputBase(query)
			inp.Role(ui.RoleComboBox).Label(label).Placeholder(cfg.placeholder())
			if cfg.disabled {
				inp.Disabled(true).DimDisabled(false)
			}
			// 打开浏览/重新聚焦输入时全选当前真值：直接键入即可替换成查询，
			// 不会把新字符追加到已选 Label 后面。
			inp.OnFocus(func(on bool) {
				if !on {
					justFocused = false
					return
				}
				if cfg.disabled || inp == nil {
					return
				}
				justFocused = true
				if n := len([]rune(query.Peek())); n > 0 {
					inp.SetTextSelection(0, n)
				}
			})
			if !cfg.disabled {
				inp.OnClick(func() {
					if open.Peek() {
						// 焦点刚从树回到输入：这次点击只是把焦点交给输入框继续
						// 输入，保持浮层打开；输入已聚焦时再次点击才关闭。
						if justFocused {
							justFocused = false
							return
						}
						open.Set(false)
						return
					}
					justFocused = false
					openBrowse("selected")
				})
				inp.OnTextKey(func(k ui.TextKey) bool {
					if k.Mods != 0 {
						return false
					}
					switch k.Key {
					case ui.KeyDown, ui.KeyUp, ui.KeyHome, ui.KeyEnd:
						if !open.Peek() {
							switch k.Key {
							case ui.KeyUp, ui.KeyEnd:
								openBrowse("last")
							default:
								openBrowse("first")
							}
							return true
						}
						moveSearchHighlight(k.Key)
						return true
					case ui.KeyEnter:
						if !open.Peek() {
							openBrowse("selected")
							return true
						}
						keys := currentVisibleKeys()
						if cur := treeSel.Peek(); cur != "" {
							if treeSelectKeysContain(keys, cur) {
								commit(cur)
							}
							return true
						}
						// 指针一直停在浮层内时，为保持点击任意行都能改变 List 选择并
						// 提交/关闭，折叠隐藏高亮后会保持空高亮且不做已选回退重定位
						// （R16-01）。Enter 不能因此无限期失效：没有可见高亮时，若
						// 已选仍在当前可见键内，只提交这个仍可见的已选值并关闭；
						// 不重设 treeSel、不提交隐藏节点/祖先/首行。已选不可见、未选
						// 或无选中时保持原 no-op（不关闭、不回调）。
						if s := selected.Peek(); s != "" && treeSelectKeysContain(keys, s) {
							commit(s)
						}
						return true
					case ui.KeyEscape:
						if open.Peek() {
							open.Set(false)
							return true
						}
						return false
					}
					return false
				})
			}
			attrs := []s.Attr{
				s.Grow(1), s.Width(s.Fill), s.Height(h), s.MinHeight(0), s.MinWidth(0),
				s.Padding(padY, 0, padY, 0),
				s.PaddingStart(padX), s.PaddingEnd(padX + t.Space(7)),
				s.Radius(0), s.BorderWidth(0),
				s.Background(s.Palette.Surface),
				s.FontSize(internal.ControlFont(t, size)),
				s.PlaceholderColor(inputPlaceholderColor(t, cfg)),
				s.TextColor(s.Palette.Text),
			}
			if cfg.disabled {
				attrs = append(attrs,
					s.Background(internal.FillDisabled(t)),
					s.TextColor(internal.TextDisabled(t)),
				)
			}
			inp.Style(attrs...)
		})
	})
	// 右端叠加层：清除按钮（AllowClear，有值且非禁用时显示）或下拉箭头；
	// 逻辑 InsetEnd 让 RTL 镜像到起点侧，不参与输入宽度计算（锚点=输入框）。
	frame.Children(func() {
		overlay := ui.Row().Style(
			s.Position(s.Absolute), s.InsetEnd(0), s.Top(0), s.Bottom(0), s.Width(t.Space(7)),
			s.Align(s.Center), s.Justify(s.Center), s.Gap(0),
		)
		overlay.Children(func() {
			arrow := func() {
				Icon(Down, IconSizeDIP(t.Space(3))).Style(
					s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
					ui.Animate(selectClearVisibilityTransition()),
				)
			}
			if cfg.allowClear {
				ui.Show(func() bool {
					return selected.Get() != "" && !cfg.disabled
				}, func() {
					x := ui.ButtonBase().Style(
						s.Width(t.Space(4)), s.Height(t.Space(4)), s.Radius(t.Space(2)),
						s.Align(s.Center), s.Justify(s.Center),
						s.TextColor(internal.TextQuaternary(t)),
						s.Hover(s.TextColor(internal.TextTertiary(t))),
						s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
						ui.Animate(selectClearVisibilityTransition()),
					).Label(loc().ClearSelect)
					x.Children(func() {
						Icon(Close, IconSizeDIP(t.Space(2.5)))
					})
					x.OnClick(func() { clearValue() })
				}, arrow)
			} else {
				arrow()
			}
		})
	})

	ui.PopoverBase(inp.Element, open, func(panel ui.Element) {
		// Tab 进树或焦点在面板内任何位置时按 Esc 都不经过 commit：先把焦点
		// 交回搜索输入框再关闭，避免 beta.19 退场清焦点的瞬态误触 Form onBlur。
		panel.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 || k.Key != ui.KeyEscape || !open.Peek() {
				return false
			}
			if inp != nil {
				inp.Focus()
			}
			open.Set(false)
			return true
		})
		internal.PopupPanelSlide(t, panel)
		if w := inp.Bounds().W; w > 0 {
			panel.Style(s.MinWidth(w))
		}
		box := ui.Column().
			Style(s.Width(t.Space(56)), s.MaxHeight(t.Space(40)), s.Padding(t.Space(1)))
		box.Children(func() {
			scroll := ui.Box().Style(
				s.Width(s.Fill),
				s.MaxHeight(t.Space(38)),
				s.Overflow(s.Scroll),
			)
			scroll.OnHover(func(in bool) {
				if in {
					pointerInPopup = true
					// 指针进入浮层后取消待执行的已选回退重定位：保持空高亮才能
					// 让点击任意行（包括已选/已高亮行）改变 List 选择并触发
					// commit/close；否则会重现“点已选行没反应”（R16-01）。
					cancelRelocate()
					if !open.Peek() {
						return
					}
					hoverStash = treeSel.Peek()
					if hoverStash != "" {
						// 指针进入浮层时先撤销 Tree 的选中镜像：点击任意行（包括
						// 已高亮/已选/首命中行）都会改变 List 选择并触发 treeSel
						// watcher 提交，避免“再点当前高亮行不改变信号→不关闭”。
						setTreeSelSilent("")
					}
					return
				}
				pointerInPopup = false
				if open.Peek() && treeSel.Peek() == "" && hoverStash != "" {
					if treeSelectKeysContain(currentVisibleKeys(), hoverStash) {
						setTreeSelSilent(hoverStash)
					}
				}
				hoverStash = ""
				if open.Peek() && relocatePending {
					// 指针离开浮层（如回到输入框/移到别处）后，才恢复已选可见项
					// 的延迟重定位；定时器回调自身会再校验高亮仍为空且已选可见。
					scheduleRelocate()
				}
			})
			scroll.Children(func() {
				ui.DynamicOn(func() string {
					if !typed.Get() {
						return ""
					}
					return strings.TrimSpace(query.Get())
				}, func(q string) {
					filtered := nodes
					if q != "" {
						filtered, _, _ = treeSelectFilterNodes(nodes, q, prop, fn)
						if len(filtered) == 0 {
							ui.Text(loc().NoMatches).Style(
								s.TextColor(t.TextMuted),
								s.FontSize(internal.FontText(t, 0.86)),
								s.Padding(t.Space(2)),
							)
							return
						}
					}
					treeOpts := []TreeOption{
						TreeSelected(treeSel),
						TreeExpanded(expanded),
						treeSize(size),
						treeOnActivate(commit),
					}
					treeOpts = append(treeOpts, treeSelectTreeAppearance(cfg)...)
					tree := Tree(filtered, treeOpts...)
					tree.OnKey(func(k ui.KeyEvent) bool {
						keyNav = true
						if keyTimer != nil {
							keyTimer()
						}
						keyTimer = c.After(40*time.Millisecond, func() {
							keyTimer = nil
							keyNav = false
						})
						return false
					})
				})
			})
		})
	})
	return frame
}
