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
// 共享选项 Size / Disabled / Placeholder / AllowClear / AriaLabel / Invalid 均可用。
func TreeSelect(c *ui.Context, selected *string, nodes []TreeNode, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := c.Theme()

	host := ui.Row(c)
	open := ui.Local(host, "ant.extra.treeselect.open", func() bool { return false })

	// 触发器本身作为浮层的 anchor（保证浮层紧贴触发器下方）。
	trigger := triggerBox(c, t, triggerSelectedText(*selected, nodes, cfg.controlPlaceholder()), *selected == "", cfg, func() {
		*selected = ""
		if cfg.onChg != nil {
			cfg.onChg()
		}
	})
	if trigger.Clicked() && !cfg.disabled {
		*open = true
	}
	ui.PopoverBase(c, trigger, open, func(panel ui.Element) {
		internal.PopupPanel(t, panel)
		box := ui.Column(c).
			Width(t.Space(56)).
			MaxHeight(t.Space(40)).
			Padding(t.Space(1))
		box.Children(func() {
			// TreeSelected 让预设值在浮层里高亮（antd selectedKeys）。
			Tree(c, nodes, TreeSelected(selected), TreeOnSelect(func(key string) {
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
	for _, n := range nodes {
		k := n.Key
		if k == "" {
			k = n.Label
		}
		if k == key {
			return n.Label, true
		}
		if len(n.Children) > 0 {
			if label, ok := findTreeNodeLabel(n.Children, key); ok {
				return label, true
			}
		}
	}
	return "", false
}
