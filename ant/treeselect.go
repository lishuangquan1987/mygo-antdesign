package ant

import (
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
// OnClick 不生效。
//
// 与 antd TreeSelect 一致：点击分支/叶子的标题行即选中并收起浮层（父分支也可
// 选）；点击节点前的展开箭头（switcher）只展开 / 折叠、不选中、不收起。键盘：
// Tab 进树后 ↑/↓/Home/End 移动高亮、→/← 展开收起或进出子节点、Enter 提交当前
// 高亮并收起、Esc 取消高亮并还原。方向键移动高亮时不提交（等 Enter 或点击）。
// 浮层展开集是控件内部 *ui.Set 信号，跨开关保留浏览进度。
func TreeSelect(selected *ui.Signal[string], nodes []TreeNode, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)

	open := ui.NewSignal(false)
	// treeSel 是浮层里的高亮 / 键盘当前行；只有点击行或 Enter/双击才提交到
	// selected。方向键只移动高亮（Maintain treeSel），Esc/收起时还原。
	treeSel := ui.NewSignal(selected.Peek())
	// 逐节点展开集合（控件自管，跨浮层开关保留展开进度）。
	expanded := ui.NewSet[string]()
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
	trigger := triggerBox(t,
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
		internal.PopupPanelSlide(t, panel, false)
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
				tree := Tree(nodes,
					TreeSelected(treeSel),
					TreeExpanded(expanded),
					treeSize(cfg.controlSize()),
					// Enter / 双击（ui.TreeBase 的 OnActivate）提交当前高亮行并收起。
					treeOnActivate(commit),
				)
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
