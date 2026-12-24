package ant

import (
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
// OnClick 不生效。
//
// 点击分支节点只展开 / 折叠、不选中也不关闭浮层（展开箭头与标题同属一行，
// 无法像 antd 那样分开命中）；只有叶子节点会被选中。要选中父节点请改用
// 无子节点的平铺数据。浮层展开集是控件内部 *ui.Set 信号，跨开关保留浏览进度。
func TreeSelect(selected *ui.Signal[string], nodes []TreeNode, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)

	open := ui.NewSignal(false)
	// 浮层高亮用独立信号：Tree 点击节点会先写 TreeSelected、再回调 TreeOnSelect；
	// 分支点击时在回调里把高亮回滚为当前选中值（分支只展开、不选中）。
	treeSel := ui.NewSignal(selected.Peek())
	ui.Watch(selected.Get, func(v, _ string) {
		if treeSel.Peek() != v {
			treeSel.Set(v)
		}
	})
	// 逐节点展开集合（控件自管，跨浮层开关保留展开进度）。
	expanded := ui.NewSet[string]()

	// 触发器本身作为浮层的 anchor（保证浮层紧贴触发器下方）。
	trigger := triggerBox(t,
		func() string { return triggerSelectedText(selected.Get(), nodes, cfg.placeholder()) },
		func() bool { return selected.Get() == "" },
		cfg,
		func() {
			if selected.Peek() == "" {
				return
			}
			selected.Set("")
			treeSel.Set("")
			if cfg.onChg != nil {
				cfg.onChg()
			}
		},
	)
	trigger.Role(ui.RolePopUpButton).Focusable().FocusRing(false)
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
		internal.PopupPanelSlide(t, panel, false)
		// 与 Select / Cascader 一致：下拉最小宽度对齐触发器（antd
		// popupMatchSelectWidth 默认开启）。
		if w := trigger.Bounds().W; w > 0 {
			panel.Style(s.MinWidth(w))
		}
		box := ui.Column().
			Style(s.Width(t.Space(56)), s.MaxHeight(t.Space(40)), s.Padding(t.Space(1)))
		box.Children(func() {
			// TreeSelected 让预设值在浮层里高亮（antd selectedKeys）。分支点击时，
			// Tree 先写入 treeSel 再回调；这里把它改回 selected 的当前值，避免分支
			// 被高亮成选中（否则用户无法区分下钻与选中）。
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
				Tree(nodes,
					TreeSelected(treeSel),
					TreeExpanded(expanded),
					treeSize(cfg.controlSize()),
					TreeOnSelect(func(key string) {
						if n, ok := findTreeNode(nodes, key); ok && len(n.Children) > 0 {
							treeSel.Set(selected.Peek())
							return
						}
						changed := selected.Peek() != key
						selected.Set(key)
						treeSel.Set(key)
						open.Set(false)
						// OnChange 只在值真正变化时回调（重选同一个叶子不重复触发）。
						if changed && cfg.onChg != nil {
							cfg.onChg()
						}
					}),
				)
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
