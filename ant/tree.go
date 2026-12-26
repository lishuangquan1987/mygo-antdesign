package ant

import (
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

// treeSize 由 TreeSelect 把它收到的 Size 档传给内部的 Tree（Tree 本身不收
// ControlOption，这是包内的尺寸传递，不新增导出 API）。
func treeSize(s internal.SizeKind) TreeOption { return func(c *treeConfig) { c.size = s } }

// treeOnActivate 由 TreeSelect 用来在 Enter / 双击（ui.TreeBase 的 OnActivate）
// 提交当前高亮的行；不新增导出 API。
func treeOnActivate(fn func(key string)) TreeOption {
	return func(c *treeConfig) { c.activate = fn }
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

	host = ui.TreeBase(nodes, key, children, func(n TreeNode, r ui.TreeRow) {
		k := key(n)
		hovered := ui.NewSignal(false)
		// 行是普通 Row：点击选择、焦点、方向键与 aria-selected 都由 TreeBase 的
		// List（.Select）负责；行内只有分支 switcher 自己处理点击（只展开）。
		row := ui.Row().Style(
			s.Width(s.Fill),
			s.Height(treeRowHeight(t, cfg.size)),
			s.Padding(0, internal.InputPaddingX(t, Small)),
			s.PaddingStart(t.Space(6)*float32(r.Depth())),
			s.Radius(t.Radius),
			s.Justify(s.Start),
			s.Gap(t.Space(1)),
			s.Align(s.Center),
			ui.Animate(&ui.Transition{Animation: treeNodeColorMotion, Colors: true}),
		)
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
			})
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
			).OnHover(func(in bool) { hovered.Set(in) }).Children(func() {
				ui.Text(n.Label).Style(s.TextColor(t.Text), s.FontSize(internal.ControlFont(t, cfg.size)), s.SingleLine(true))
			})
			titleWraps[k] = titleWrap
		})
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
		// Enter / 双击：分支切换展开（受控模式不单独切换），并交给 TreeSelect
		// 提交当前行（treeOnActivate）；普通 Tree 不设置后者。
		if cfg.controlled == nil && len(children(n)) > 0 {
			expanded.Toggle(key(n))
		}
		if cfg.activate != nil {
			cfg.activate(key(n))
		}
	})
	return host.Element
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
