package ant

import (
	"slices"
	"strconv"
	"strings"
	"time"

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
		open.Get,
	)
	trigger.Role(ui.RolePopUpButton).Focusable().FocusRing(false)
	if cfg.label == "" {
		// 显式给触发器一个干净的可访问名（= 当前路径 / 占位），不再由子元素
		// 文本 + 清除按钮的「清空选择」拼成「浙江 / 杭州 清空选择」。
		trigger.Label(func() string { return triggerPathText(path.Get(), nodes, cfg.placeholder()) })
	}
	var commitAt func([]int)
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
		// 键盘导航（SEL-12）：触发器和浮层都通过 idx（当前下钻 / 高亮下标路径）
		// 工作。↓/↑：未打开时打开并高亮首/末项，已打开时在当前列上下移动；到达
		// 当前列首项再 ↑ 回到上一列。→：进入高亮分支的下一列；←：回到上一列。
		// Enter/Space：未打开时打开；已打开时分支下钻、叶子提交并收起。Esc 收起。
		// 鼠标点击 / 悬停仍按原来的下钻语义工作。
		commitAt = func(next []int) {
			nextPath := cascadeValues(nodes, next)
			changed := !slices.Equal(nextPath, path.Peek())
			open.Set(false)
			// 同 ant.Select / TreeSelect：beta.19 浮层退场会先清掉面板内
			// 焦点再归还锚点；在退场刷新前把焦点交回触发器，避免 Form 的
			// OnFocusLeave 在瞬态空焦点上误触发失焦校验。
			trigger.Focus()
			if changed {
				path.Set(nextPath)
			}
			// OnChange 只在值真正变化时回调（重选同一个叶子不重复触发）。
			if changed && cfg.onChg != nil {
				cfg.onChg()
			}
		}
		navKey := func(k ui.KeyEvent) bool {
			if k.Mods != 0 {
				return false
			}
			switch k.Key {
			case ui.KeyDown, ui.KeyUp:
				if !open.Peek() {
					openFromValue()
					if len(idx.Peek()) == 0 && len(nodes) > 0 {
						if k.Key == ui.KeyDown {
							idx.Set([]int{0})
						} else {
							idx.Set([]int{len(nodes) - 1})
						}
					}
					return true
				}
				delta := 1
				if k.Key == ui.KeyUp {
					delta = -1
				}
				idx.Set(cascadeMove(nodes, idx.Peek(), delta))
				return true
			case ui.KeyRight:
				if !open.Peek() {
					return false
				}
				idx.Set(cascadeDrill(nodes, idx.Peek()))
				return true
			case ui.KeyLeft:
				if !open.Peek() {
					return false
				}
				idx.Set(cascadeParent(idx.Peek()))
				return true
			case ui.KeyEnter, ui.KeySpace:
				if open.Peek() {
					curIdx := idx.Peek()
					if len(curIdx) == 0 {
						if len(nodes) > 0 {
							idx.Set([]int{0})
						}
						return true
					}
					node, ok := cascadeNodeAt(nodes, curIdx)
					if !ok {
						return true
					}
					if len(node.Children) > 0 {
						idx.Set(cascadeDrill(nodes, curIdx))
						return true
					}
					commitAt(curIdx)
				} else {
					openFromValue()
				}
				return true
			case ui.KeyEscape:
				if open.Peek() {
					open.Set(false)
					return true
				}
			}
			return false
		}
		trigger.OnKey(navKey)
	}
	ui.PopoverBase(trigger, open, func(panel ui.Element) {
		// 焦点在列项 / 分支项上时 Esc 直接关闭也会先清内部焦点；在面板的
		// Escape 路径上先归回触发器，覆盖不经过 commitAt 的取消关闭。
		panel.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 || k.Key != ui.KeyEscape || !open.Peek() {
				return false
			}
			trigger.Focus()
			open.Set(false)
			return true
		})
		internal.PopupPanelSlide(t, panel)
		// 面板最小宽度对齐触发器（antd popupMatchSelectWidth 默认开启）：
		// 否则单列时比触发器窄一截，看起来像缩水的菜单。
		if w := trigger.Bounds().W; w > 0 {
			panel.Style(s.MinWidth(w))
		}
		// 列自带 padding 4（antd .ant-cascader-menu padding: menuPadding），面板本身
		// 不再加 padding，否则首列条目会比 antd 多缩进 4px。
		box := ui.Row()
		box.Children(func() {
			// 列按「层级 + 父级下标前缀」作 key 保留：同列内 active 移动只更新
			// 动态样式（选中底可走 200ms 过渡），只有前缀变化/下钻才换列。
			ui.For(
				func() []cascadeColumn { return cascadeColumns(nodes, idx.Get()) },
				func(c cascadeColumn) string { return strconv.Itoa(c.level) + ":" + c.prefix },
				func(c cascadeColumn) { renderCascadeColumn(t, nodes, c, idx, open, path, cfg, commitAt) },
			)
		})
	})
	return trigger
}

// cascadeNodeAt 返回下标路径末端的节点。
func cascadeNodeAt(nodes []CascaderNode, idx []int) (CascaderNode, bool) {
	if len(idx) == 0 {
		return CascaderNode{}, false
	}
	cur := nodes
	for l, at := range idx {
		if at < 0 || at >= len(cur) {
			return CascaderNode{}, false
		}
		n := cur[at]
		if l == len(idx)-1 {
			return n, true
		}
		cur = n.Children
	}
	return CascaderNode{}, false
}

// cascadeMove 在当前列（idx 末级）上下移动高亮；↑ 到本列首项再上移到父列。
func cascadeMove(nodes []CascaderNode, idx []int, delta int) []int {
	if len(nodes) == 0 {
		return idx
	}
	if len(idx) == 0 {
		if delta > 0 {
			return []int{0}
		}
		return []int{len(nodes) - 1}
	}
	cur := nodes
	for l := 0; l < len(idx)-1; l++ {
		if idx[l] < 0 || idx[l] >= len(cur) {
			return idx
		}
		cur = cur[idx[l]].Children
		if len(cur) == 0 {
			return idx
		}
	}
	level := len(idx) - 1
	at := idx[level]
	if at < 0 || at >= len(cur) {
		return idx
	}
	next := at + delta
	if next < 0 {
		if level == 0 {
			return idx
		}
		return append([]int{}, idx[:level]...)
	}
	if next >= len(cur) {
		return idx
	}
	out := append([]int{}, idx...)
	out[level] = next
	return out
}

// cascadeParent 把高亮 / 下钻路径退回上一列（根列保持不变）。
func cascadeParent(idx []int) []int {
	if len(idx) <= 1 {
		return idx
	}
	return append([]int{}, idx[:len(idx)-1]...)
}

// cascadeDrill 进入当前高亮分支的第一列；叶子或空路径保持不变。
func cascadeDrill(nodes []CascaderNode, idx []int) []int {
	n, ok := cascadeNodeAt(nodes, idx)
	if !ok || len(n.Children) == 0 {
		return idx
	}
	out := append([]int{}, idx...)
	return append(out, 0)
}

// cascadeColumn 是一列选项及决定它的下标前缀。同一层的列以 level+prefix 作
// key：键盘在同列内移动 active 时 key 不变，节点可保留做颜色过渡；换分支/
// 下钻时前缀变化，For 才换成新列重建。
type cascadeColumn struct {
	level  int
	prefix string
	cur    []CascaderNode
}

// cascadeColumns 按 idx 下钻深度列出要显示的列（与原来逐列循环的语义一致）。
func cascadeColumns(nodes []CascaderNode, pathIdx []int) []cascadeColumn {
	cols := make([]cascadeColumn, 0, len(pathIdx)+1)
	cur, prefix := nodes, ""
	for level := 0; ; level++ {
		cols = append(cols, cascadeColumn{level, prefix, cur})
		nextIdx := -1
		if level < len(pathIdx) && pathIdx[level] >= 0 && pathIdx[level] < len(cur) &&
			len(cur[pathIdx[level]].Children) > 0 {
			nextIdx = pathIdx[level]
		}
		if nextIdx < 0 {
			break
		}
		if prefix == "" {
			prefix = strconv.Itoa(nextIdx)
		} else {
			prefix += "/" + strconv.Itoa(nextIdx)
		}
		cur = cur[nextIdx].Children
	}
	return cols
}

// renderCascadeColumn 渲染一列：列右侧分隔线、选项 active 底色/字重都从 idx
// 动态读取，因此列内键盘移动高亮时列节点与选项节点保留，Transition.Colors
// 能把选中底从旧项淡出、新项淡入（antd columns.js:64 的 transition: all 200ms）。
func renderCascadeColumn(t *ui.Theme, nodes []CascaderNode, col cascadeColumn, idx *ui.Signal[[]int], open *ui.Signal[bool], path *ui.Signal[[]string], cfg *controlConfig, commitAt func([]int)) {
	cur, level := col.cur, col.level
	// antd 6.7.2 cascader/style：列 minWidth 111（controlItemWidth）、固定高
	// 180（dropdownHeight）、padding 4、overflow auto，非末列有 1px colorSplit
	// 竖分隔线。此前列最小宽 96 / 最小高 64 / 无分隔线，列会随条目数忽高忽低。
	colAttrs := []s.Attr{
		s.MinWidth(t.Space(27.75)),
		s.Height(t.Space(45)),
		s.Padding(t.Space(1)),
		s.Overflow(s.Scroll),
		// 下一列是否存在取决于当前 active 节点有没有 children；用动态样式让
		// 列节点保留时也能随同列高亮移动切换右分隔线。
		s.Dynamic(func() s.Attr {
			p := idx.Get()
			if level < len(p) && p[level] >= 0 && p[level] < len(cur) && len(cur[p[level]].Children) > 0 {
				return s.Of(s.BorderWidth(0, 1, 0, 0), s.BorderColor(internal.SplitColor(t)))
			}
			return s.Of(s.BorderWidth(0))
		}),
	}
	column := ui.Column().Style(colAttrs...)
	column.Children(func() {
		for i, n := range cur {
			lvl, at, node := level, i, n
			hasChild := len(node.Children) > 0
			// ButtonBase 让每个选项可聚焦：Tab 移动、Enter/Space 选择
			// （纯 Row 只有鼠标命中区，键盘无法操作）。
			attrs := []s.Attr{
				s.Width(s.Fill), s.Height(internal.ControlHeight(t, cfg.controlSize())),
				s.Padding(0, t.Space(3)),
				s.Radius(t.Radius * 0.67),
				s.Gap(t.Space(2)), s.Align(s.Center), s.Justify(s.Start),
				// antd cascader/style/columns.js:56-68 的 menu-item：
				// transition: all 200ms（CSS ease）。Colors 覆盖背景色：hover
				// 与当前路径 active（同列移动时不重建）都走这条 200ms 过渡。
				ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true}),
				s.Dynamic(func() s.Attr {
					p := idx.Get()
					active := lvl < len(p) && p[lvl] == at
					var out []s.Attr
					if !cfg.disabled {
						// antd Cascader 的「当前路径」active 项：optionSelectedBg +
						// 600 字重，hover 也保持选中底色（columns.js :active:not(disabled)）。
						hoverBg := t.SurfaceHover
						if active {
							hoverBg = SelectionBg(t)
						}
						out = append(out, s.Hover(s.Background(hoverBg)))
					}
					if active {
						out = append(out, s.Background(SelectionBg(t)))
					}
					return s.Of(out...)
				}),
			}
			item := ui.ButtonBase().Style(attrs...).Label(node.Label)
			item.Children(func() {
				ui.Text(node.Label).Style(
					s.TextColor(t.Text), s.FontSize(internal.ControlFont(t, cfg.controlSize())), s.Grow(1),
					s.FontWeight(func() s.Weight {
						p := idx.Get()
						if lvl < len(p) && p[lvl] == at {
							return s.Semibold
						}
						return s.Regular
					}),
				)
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
					// 保留 next 作为选中路径的 active 下标；重开时 openFromValue 会
					// 再按 path 重算，下钻列保持有 active 项而不退回第一列空白态。
					commitAt(next)
				}
			})
		}
	})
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
