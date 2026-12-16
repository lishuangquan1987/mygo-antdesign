package ant

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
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
	selected      *string // 当前选中节点（antd selectedKeys）
	defaultExpand bool
	// controlled 非 nil 时由调用方用一个布尔值统一控制全部分支的展开状态
	// （「全部展开 / 全部折叠」开关；antd 的 expandedKeys 是逐节点 Key 列表，
	// 这里是简化形态）。
	controlled *bool
}

// TreeOnSelect 节点选中回调（叶子或分支被点击时触发）。
func TreeOnSelect(fn func(key string)) TreeOption {
	return func(c *treeConfig) { c.onSelect = fn }
}

// TreeSelected 绑定当前选中节点的 Key（antd selectedKeys），选中项为主色浅底 + 正文色文字。
func TreeSelected(key *string) TreeOption { return func(c *treeConfig) { c.selected = key } }

// TreeDefaultExpand 分支默认展开（antd Tree 的 defaultExpandAll）。
// 首帧即展示层级关系；用户折叠后仍以用户操作为准。
func TreeDefaultExpand() TreeOption {
	return func(c *treeConfig) { c.defaultExpand = true }
}

// TreeAllExpanded 受控的「全部展开 / 折叠」开关：由调用方持有一个布尔值统一
// 控制全部分支的展开状态，用户点击分支不再单独切换，适合「展开全部 / 折叠
// 全部」工具按钮场景。注意它是单一布尔（antd 的 expandedKeys 是逐节点 Key
// 列表，这里做了简化）；与 TreeDefaultExpand 同传时以本选项为准。
func TreeAllExpanded(open *bool) TreeOption {
	return func(c *treeConfig) { c.controlled = open }
}

// Tree 树形控件（antd Tree，自绘）。与原生 ui.Tree(c, func()) + TreeItem(label,
// open, children) 的闭包构建方式不同：ant 以 []TreeNode 数据驱动，展开状态按
// Key 记忆，选中经 TreeSelected 绑定。节点高 28、每层缩进 24、分支带 12px 展开
// 箭头、标题胶囊最小高 24 内边距 0 8px 圆角 6；悬停 colorBgTextHover，选中 colorPrimaryBg + colorText：
//
//	ant.Tree(c, []ant.TreeNode{
//	    {Label: "src", Children: []ant.TreeNode{{Label: "main.go"}}},
//	}, ant.TreeSelected(&app.key), ant.TreeOnSelect(func(key string) { app.open(key) }))
func Tree(nodes []TreeNode, opts ...TreeOption) ui.Element {
	cfg := &treeConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	host := ui.Column().Style(s.Width(s.Fill))
	// 分支展开状态跨帧持久（Key → 展开指针）。
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	opens := ui.Local(host, "ant.tree.opens", func() map[string]*bool {
		return map[string]*bool{}
	})
	if cfg.selected == nil {
		cfg.selected = ui.Local(host, "ant.tree.selected", func() string { return "" })
	}
	host.Children(func() {
		buildTreeNodes(nodes, cfg, *opens, 0)
	})
	return host
}

// buildTreeNodes 递归构建节点：分支展开状态由 opens 跨帧持有。
func buildTreeNodes(nodes []TreeNode, cfg *treeConfig, opens map[string]*bool, depth int) {
	c := ui.Current()
	t := c.Theme()
	for _, n := range nodes {
		key := n.Key
		if key == "" {
			key = n.Label
		}
		branch := len(n.Children) > 0
		// TODO(mygo 1.0): .Height(t.Space(7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .PaddingStart(t.Space(6) * float32(depth)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.PaddingStart(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.ButtonBase().Style(s.Width(s.Fill), s.Height(t.Space(7)), s.Padding(0, internal.InputPaddingX(t, Small)), s.PaddingStart(t.Space(6)*float32(depth)), s.Radius(t.Radius), s.Justify(s.Start), s.Gap(t.Space(1)), s.Align(s.Center)).
			Label(n.Label)
		chosen := *cfg.selected == key
		fg := s.Palette.Text
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if row.Hovered() && !chosen {
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			row.Background(internal.FillSecondary(t))
		}
		if chosen {
			// antd 6.7.2：选中节点文字为 colorText（nodeSelectedColor），不是主色；
			// 主色文字 + 浅底是 antd 4 的样式。
			fg = s.Palette.Text
		}
		row.Children(func() {
			// 展开箭头：分支有，叶子留空占位对齐。
			if branch {
				arrow := Right // 折叠时朝右，展开时朝下（antd switcher）
				if *branchOpen(opens, key, cfg.defaultExpand, cfg.controlled) {
					arrow = Down
				}
				// switcher 占位 24px（antd switcherSize = controlHeightSM），根节点标题因此
				// 从 24 + 4（间距）+ 8（标题内边距）= 36px 起，与 antd 一致。
				// TODO(mygo 1.0): .Width(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(s.Width(t.Space(6))).Children(func() {
					Icon(arrow, IconSizeDIP(t.Space(3)), IconColor(internal.TextTertiary(t)))
				})
			} else {
				// TODO(mygo 1.0): .Width(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(s.Width(t.Space(6))) // 叶子的 switcher 占位，与分支同宽
			}
			// antd 默认（非 blockNode）：选中底色只包住标题（padding 0 4px、圆角 6 的胶囊），
			// 整行只做悬停提亮。
			// TODO(mygo 1.0): .MinHeight(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			title := ui.Row().Style(s.MinHeight(t.Space(6)), s.Padding(0, t.Space(2)), s.Radius(t.Radius), s.Align(s.Center)).Children(func() {
				// antd node-content-wrapper：minHeight 24、paddingInline 8（此前胶囊只有
				// 文字高、内边距 4，又瘦又贴字）。
				ui.Text(n.Label).Style(s.TextColor(fg), s.FontSize(t.FontSize), s.SingleLine(true))
			})
			if chosen {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				title.Background(SelectionBg(t))
			}
		})
		// 点击：分支切换展开（受控模式除外），并触发选中回调。
		// TODO(mygo 1.0): this handler changes *cfg.selected, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		row.OnClick(func() {
			if branch && cfg.controlled == nil {
				p := branchOpen(opens, key, cfg.defaultExpand, nil)
				*p = !*p
			}
			*cfg.selected = key
			if cfg.onSelect != nil {
				cfg.onSelect(key)
			}
		})
		if branch && *branchOpen(opens, key, cfg.defaultExpand, cfg.controlled) {
			buildTreeNodes(n.Children, cfg, opens, depth+1)
		}
	}
}

// branchOpen 取分支的跨帧展开状态指针。受控模式下所有分支共用调用方
// 持有的同一个布尔值（点击分支不改变该值）。
func branchOpen(opens map[string]*bool, key string, dft bool, controlled *bool) *bool {
	if controlled != nil {
		return controlled
	}
	if p, ok := opens[key]; ok {
		return p
	}
	v := dft
	opens[key] = &v
	return &v
}
