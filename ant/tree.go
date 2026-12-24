package ant

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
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
}

// TreeOnSelect 节点选中回调（叶子或分支被点击时触发；触发前选中绑定已写成
// 被点节点的 Key）。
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
// 0 8px 圆角 6；悬停 colorFillSecondary，选中 colorPrimaryBg + colorText。
// 选中绑定、展开集合均改为信号/集合（见 TreeSelected / TreeExpanded /
// TreeAllExpanded）；点击分支先切换展开（TreeAllExpanded 受控时不切换），随后
// 写入选中绑定并调用 TreeOnSelect。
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

	host := ui.TreeBase(nodes, key, children, func(n TreeNode, r ui.TreeRow) {
		k := key(n)
		// 整行是一个 ButtonBase：点击 / Enter / Space 选中并切换分支展开。
		row := ui.ButtonBase().Style(
			s.Width(s.Fill),
			s.Height(treeRowHeight(t, cfg.size)),
			s.Padding(0, internal.InputPaddingX(t, Small)),
			s.PaddingStart(t.Space(6)*float32(r.Depth())),
			s.Radius(t.Radius),
			s.Justify(s.Start),
			s.Gap(t.Space(1)),
			s.Align(s.Center),
			s.Hover(s.Background(internal.FillSecondary(t))),
		).Label(n.Label)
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
			)
			if r.HasChildren() && cfg.controlled == nil {
				switcher = switcher.Style(s.Hover(s.Background(t.SurfaceHover))).OnClick(func() {
					r.Toggle()
				})
			}
			switcher.Children(func() {
				if r.HasChildren() {
					ui.Dynamic(func() {
						arrow := Right // 折叠时朝右，展开时朝下（antd switcher）
						if r.Expanded() {
							arrow = Down
						}
						Icon(arrow, IconSizeDIP(t.Space(3)), IconColor(internal.TextTertiary(t)))
					})
				}
			})
			// antd 默认（非 blockNode）：选中底色只包住标题（padding 0 8px、圆角 6 的
			// 胶囊），整行只做悬停提亮。选中文字为 colorText（nodeSelectedColor），
			// 不是主色——主色文字 + 浅底是 antd 4 的样式。
			ui.Row().Style(
				s.MinHeight(t.Space(6)),
				s.Padding(0, t.Space(2)),
				s.Radius(t.Radius),
				s.Align(s.Center),
				s.When(func() bool { return selected.Get() == k }, s.Background(SelectionBg(t))),
			).Children(func() {
				ui.Text(n.Label).Style(s.TextColor(t.Text), s.FontSize(internal.ControlFont(t, cfg.size)), s.SingleLine(true))
			})
		})
		// 点击：分支切换展开（受控模式除外），写入选中绑定，并触发选中回调。
		// 先写绑定再调 onSelect，调用方可在回调内把绑定改回旧值（TreeSelect 回滚分支选中）。
		row.OnClick(func() {
			if r.HasChildren() && cfg.controlled == nil {
				r.Toggle()
			}
			selected.Set(k)
			if cfg.onSelect != nil {
				cfg.onSelect(k)
			}
		})
	}).
		Expanded(expanded).
		RowHeight(treeRowHeight(t, cfg.size)).
		Style(s.Width(s.Fill))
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
