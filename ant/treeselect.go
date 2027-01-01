package ant

import (
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// TreeSelect 树形下拉选择（antd TreeSelect）：触发器显示当前选中
// 节点，点击展开含树形结构的浮层，选中节点后浮层收起；选中变化经共享选项
// OnChange 回调，读取 *selected 即可：
//
//	ant.TreeSelect(c, &app.org, []ant.TreeNode{
//	    {Label: "研发部", Key: "rd", Children: []ant.TreeNode{
//	        {Label: "前端组", Key: "fe"},
//	    }},
//	}, ant.OnChange(func() { app.setOrg(app.org) }))
//
// 共享选项 Size / Disabled / OnChange / Placeholder / AllowClear / AriaLabel /
// Invalid（含 Warning）可用；Loading / OnClick 不生效。
//
// 点击分支节点只展开 / 折叠、不选中也不关闭浮层（展开箭头与标题同属一行，
// 无法像 antd 那样分开命中）；只有叶子节点会被选中。要选中父节点请改用
// 无子节点的平铺数据。
func TreeSelect(c *ui.Context, selected *string, nodes []TreeNode, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := c.Theme()

	host := ui.Row(c)
	open := ui.Local(host, "ant.extra.treeselect.open", func() bool { return false })

	// 触发器本身作为浮层的 anchor（保证浮层紧贴触发器下方）。
	trigger := triggerBox(c, t, triggerSelectedText(*selected, nodes, cfg.placeholder()), *selected == "", cfg, func() {
		*selected = ""
		if cfg.onChg != nil {
			cfg.onChg()
		}
	}, func() bool { return *open })
	if trigger.Clicked() && !cfg.disabled {
		// 与 SelectMulti / Popconfirm / ColorPicker 同款 toggle：再点触发器收起
		// 浮层（此前只置开、只能靠选中叶子 / Esc / 点外关闭）。
		*open = !*open
	}
	ui.PopoverBase(c, trigger, open, func(panel ui.Element) {
		internal.PopupPanel(t, panel)
		// 与 Select / Cascader 一致：下拉最小宽度对齐触发器（antd
		// popupMatchSelectWidth 默认开启）。
		if w := trigger.Bounds().W; w > 0 {
			panel.MinWidth(w)
		}
		box := ui.Column(c).
			Width(t.Space(56)).
			MaxHeight(t.Space(40)).
			Padding(t.Space(1))
		box.Children(func() {
			// TreeSelected 让预设值在浮层里高亮（antd selectedKeys）。高亮用
			// 内部状态而非 *selected：Tree 在回调前就会把被点的节点写进绑定值，
			// 分支节点的点击只应切换展开，不选中、不关闭浮层——否则用户无法
			// 下钻到子节点。
			treeSel := ui.Local(box, "ant.extra.treeselect.sel", func() string { return *selected })
			*treeSel = *selected
			Tree(c, nodes, TreeSelected(treeSel), TreeOnSelect(func(key string) {
				if n, ok := findTreeNode(nodes, key); ok && len(n.Children) > 0 {
					*treeSel = *selected
					return
				}
				*selected = key
				*open = false
				if cfg.onChg != nil {
					cfg.onChg()
				}
			}))
		})
	})
	return host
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
