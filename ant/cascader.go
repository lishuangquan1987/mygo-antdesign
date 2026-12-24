package ant

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// CascaderNode 级联选项节点（antd Cascader options 项）。叶子为
// Children 为空的节点。
type CascaderNode struct {
	// Label 选项文字。
	Label string
	// Value 选中后写入路径的值（antd value）；留空时用 Label。需要本地化
	// 或以编码标识选项时设置，路径与显示文字由此分离。
	Value string
	// Children 下一级选项；为空时本节点是叶子。
	Children []CascaderNode
}

// cascaderValue 节点写入路径的值。
func (n CascaderNode) cascaderValue() string {
	if n.Value != "" {
		return n.Value
	}
	return n.Label
}

// Cascader 级联选择（antd Cascader）。点击触发器展开浮层，浮层按
// 下钻深度逐级显示选项列，点击叶子项完成选择并把路径（各级节点的
// Value，未设置时为 Label）写入 path；选中变化经共享选项 OnChange 回调，
// 读取 path.Peek() 即可：
//
//	ant.Cascader(region, []ant.CascaderNode{
//	    {Label: "浙江", Children: []ant.CascaderNode{
//	        {Label: "杭州"},
//	        {Label: "宁波"},
//	    }},
//	    {Label: "广东", Children: []ant.CascaderNode{{Label: "广州"}}},
//	}, ant.OnChange(func() { app.load(region.Peek()) }))
//
// 状态绑定为 *ui.Signal[[]string]（路径切片，调用方用 ui.NewSignalFunc 配
// slices.Equal 创建）。共享选项 Size / Disabled / OnChange / Placeholder / AllowClear /
// AriaLabel / Invalid（含 Warning）可用；Loading / OnClick 不生效。
// 浮层下钻进度与开关状态是控件内部信号。
func Cascader(path *ui.Signal[[]string], nodes []CascaderNode, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)

	open := ui.NewSignal(false)
	// 下钻下标路径：控件自管信号（切片比较用 slices.Equal），让浮层在多次开关间
	// 保持浏览进度。
	idx := ui.NewSignalFunc([]int(nil), slices.Equal)

	// 触发器本身作为浮层的 anchor（保证浮层紧贴触发器下方）。
	trigger := triggerBox(t,
		func() string { return triggerPathText(path.Get(), nodes, cfg.placeholder()) },
		func() bool { return len(path.Get()) == 0 },
		cfg,
		func() {
			if len(path.Peek()) == 0 {
				return
			}
			path.Set(nil)
			idx.Set(nil)
			if cfg.onChg != nil {
				cfg.onChg()
			}
		},
	)
	trigger.Role(ui.RolePopUpButton).Focusable().FocusRing(false)
	if cfg.disabled {
		trigger.Disabled(true).DimDisabled(false)
	} else {
		// openFromValue 按已选 path 恢复下钻下标（antd 重开时展开到已选路径所在的各列）；
		// path 为空或与当前 options 不匹配时回到第一列。
		openFromValue := func() {
			idx.Set(cascadeIndexPath(nodes, path.Peek()))
			open.Set(true)
		}
		trigger.OnClick(func() {
			// 与 SelectMulti / Popconfirm / ColorPicker 同款 toggle：再点触发器收起浮层。
			if open.Peek() {
				open.Set(false)
				return
			}
			openFromValue()
		})
		trigger.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 {
				return false
			}
			switch k.Key {
			case ui.KeyEnter, ui.KeySpace:
				if open.Peek() {
					open.Set(false)
				} else {
					openFromValue()
				}
				return true
			case ui.KeyDown:
				if !open.Peek() {
					openFromValue()
				}
				return true
			}
			return false
		})
	}
	ui.PopoverBase(trigger, open, func(panel ui.Element) {
		internal.PopupPanelSlide(t, panel, false)
		// 面板最小宽度对齐触发器（antd popupMatchSelectWidth 默认开启）：
		// 否则单列时比触发器窄一截，看起来像缩水的菜单。
		if w := trigger.Bounds().W; w > 0 {
			panel.Style(s.MinWidth(w))
		}
		box := ui.Row().Style(s.Padding(t.Space(1)))
		box.Children(func() {
			// 下钻信号变化时整列重建（一级 → 下一级列）。
			ui.Dynamic(func() {
				renderCascaderColumns(t, nodes, idx, open, path, cfg)
			})
		})
	})
	return trigger
}

// renderCascaderColumns 按 idx 下钻深度逐级渲染选项列（在 ui.Dynamic 中调用：
// idx.Get() 的读取让列随下钻信号重建）。
func renderCascaderColumns(t *ui.Theme, nodes []CascaderNode, idx *ui.Signal[[]int], open *ui.Signal[bool], path *ui.Signal[[]string], cfg *controlConfig) {
	pathIdx := idx.Get()
	cur := nodes
	for level := 0; ; level++ {
		column := ui.Column().Style(s.MinHeight(t.Space(16)), s.MinWidth(t.Space(24)))
		column.Children(func() {
			for i, n := range cur {
				lvl, at, node := level, i, n
				hasChild := len(node.Children) > 0
				// antd Cascader 的「当前路径」active 项：optionSelectedBg + 600 字重，
				// hover 也保持选中底色（cascader/style/columns.js :active:not(disabled)）。
				active := lvl < len(pathIdx) && pathIdx[lvl] == at
				// ButtonBase 让每个选项可聚焦：Tab 移动、Enter/Space 选择
				// （纯 Row 只有鼠标命中区，键盘无法操作）。
				attrs := []s.Attr{
					s.Width(s.Fill), s.Height(internal.ControlHeight(t, cfg.controlSize())),
					s.Padding(0, t.Space(2)),
					s.Gap(t.Space(2)), s.Align(s.Center), s.Justify(s.Start),
				}
				if !cfg.disabled {
					// 悬停高亮：antd menu-item-hover。
					hoverBg := t.SurfaceHover
					if active {
						hoverBg = SelectionBg(t)
					}
					attrs = append(attrs, s.Hover(s.Background(hoverBg)))
				}
				if active {
					attrs = append(attrs, s.Background(SelectionBg(t)))
				}
				item := ui.ButtonBase().Style(attrs...).Label(node.Label)
				textAttrs := []s.Attr{
					s.TextColor(t.Text), s.FontSize(internal.ControlFont(t, cfg.controlSize())), s.Grow(1),
				}
				if active {
					textAttrs = append(textAttrs, s.FontWeight(s.Semibold))
				}
				item.Children(func() {
					ui.Text(node.Label).Style(textAttrs...)
					if hasChild {
						Icon(Right, IconSizeDIP(t.Space(2.5)), IconColor(t.TextMuted))
					}
				})
				item.OnClick(func() {
					if cfg.disabled {
						return
					}
					// 更新下钻路径到本层（截断更深层的旧选择）。
					prev := idx.Peek()
					keep := min(lvl, len(prev))
					next := append(append([]int{}, prev[:keep]...), at)
					idx.Set(next)
					if !hasChild {
						// 叶子：写入选中路径并收起浮层。
						nextPath := cascadeValues(nodes, next)
						changed := !slices.Equal(nextPath, path.Peek())
						// 保留 next 作为选中路径的 active 下标；重开时 openFromValue 会
						// 再按 path 重算，下钻列保持有 active 项而不退回第一列空白态。
						open.Set(false)
						if changed {
							path.Set(nextPath)
						}
						// OnChange 只在值真正变化时回调（重选同一个叶子不重复触发）。
						if changed && cfg.onChg != nil {
							cfg.onChg()
						}
					}
				})
			}
		})
		// 下钻到下一级：cur 为选中节点的 children；无则结束。
		if level >= len(pathIdx) {
			break
		}
		next := pathIdx[level]
		if next >= len(cur) || len(cur[next].Children) == 0 {
			break
		}
		cur = cur[next].Children
	}
}

// cascadeValues 按下标路径取各级的 Value（未设置时为 Label）。
func cascadeValues(nodes []CascaderNode, idx []int) []string {
	values := make([]string, 0, len(idx))
	cur := nodes
	for _, i := range idx {
		if i >= len(cur) {
			break
		}
		values = append(values, cur[i].cascaderValue())
		cur = cur[i].Children
	}
	return values
}

// cascadeIndexPath 把路径值逐级翻译成各层下标：每级先按 Value 匹配、再按
// Label 匹配（与 cascadeLabelPath 一致）；任一层匹配不到或 path 为空时返回 nil。
func cascadeIndexPath(nodes []CascaderNode, path []string) []int {
	if len(path) == 0 {
		return nil
	}
	idx := make([]int, 0, len(path))
	cur := nodes
	for _, v := range path {
		found := -1
		for i, n := range cur {
			if n.cascaderValue() == v || n.Label == v {
				found = i
				break
			}
		}
		if found < 0 {
			return nil
		}
		idx = append(idx, found)
		cur = cur[found].Children
	}
	return idx
}

// cascadeLabelPath 把路径值逐级翻译回显示文字：每级先按 Value 匹配，
// 再按 Label 匹配；找不到时原样显示。
func cascadeLabelPath(nodes []CascaderNode, path []string) []string {
	labels := make([]string, 0, len(path))
	cur := nodes
	for _, v := range path {
		found := false
		for _, n := range cur {
			if n.cascaderValue() == v || n.Label == v {
				labels = append(labels, n.Label)
				cur = n.Children
				found = true
				break
			}
		}
		if !found {
			labels = append(labels, v)
			break
		}
	}
	return labels
}

// triggerPathText 触发器文字：选中路径的显示文字用 " / " 连接，未选中用占位。
func triggerPathText(path []string, nodes []CascaderNode, placeholder string) string {
	if len(path) == 0 {
		return placeholder
	}
	return strings.Join(cascadeLabelPath(nodes, path), " / ")
}
