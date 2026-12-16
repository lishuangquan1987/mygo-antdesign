package ant

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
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
// 读取 *path 即可：
//
//	ant.Cascader(c, &app.region, []ant.CascaderNode{
//	    {Label: "浙江", Children: []ant.CascaderNode{
//	        {Label: "杭州"},
//	        {Label: "宁波"},
//	    }},
//	    {Label: "广东", Children: []ant.CascaderNode{{Label: "广州"}}},
//	}, ant.OnChange(func() { app.load(app.region) }))
//
// 共享选项 Size / Disabled / OnChange / Placeholder / AllowClear / AriaLabel /
// Invalid（含 Warning）可用；Loading / OnClick 不生效。
func Cascader(path *[]string, nodes []CascaderNode, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := c.Theme()

	host := ui.Row()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(host, "ant.extra.cascader.open", func() bool { return false })
	// 下钻下标路径：跨帧持有，让浮层在多次开关间保持浏览进度。
	idx := ui.Local(host, "ant.extra.cascader.idx", func() []int { return nil })

	// 触发器本身作为浮层的 anchor（保证浮层紧贴触发器下方）。
	trigger := triggerBox(t, triggerPathText(*path, nodes, cfg.placeholder()), len(*path) == 0, cfg, func() {
		*path = nil
		*idx = nil
		if cfg.onChg != nil {
			cfg.onChg()
		}
	})
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	if trigger.Clicked() && !cfg.disabled {
		// 与 SelectMulti / Popconfirm / ColorPicker 同款 toggle：再点触发器收起
		// 浮层（此前只置开、只能靠选中叶子 / Esc / 点外关闭）。
		*open = !*open
	}
	ui.PopoverBase(trigger, open, func(panel ui.Element) {
		internal.PopupPanel(t, panel)
		// 面板最小宽度对齐触发器（antd popupMatchSelectWidth 默认开启）：
		// 否则单列时比触发器窄一截，看起来像缩水的菜单。
		if w := trigger.Bounds().W; w > 0 {
			// TODO(mygo 1.0): .MinWidth is an attribute now: put s.MinWidth(…) in the element's Style, given a signal or a function of the state
			panel.MinWidth(w)
		}
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		box := ui.Row().Style(s.Padding(t.Space(1)))
		box.Children(func() {
			renderCascaderColumns(t, nodes, idx, open, path, cfg)
		})
	})
	return host
}

// renderCascaderColumns 按 idx 下钻深度逐级渲染选项列。
func renderCascaderColumns(t *ui.Theme, nodes []CascaderNode, idx *[]int, open *bool, path *[]string, cfg *controlConfig) {
	cur := nodes
	for level := 0; ; level++ {
		// TODO(mygo 1.0): .MinHeight(t.Space(16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .MinWidth(t.Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		column := ui.Column().Style(s.MinHeight(t.Space(16)), s.MinWidth(t.Space(24)))
		column.Children(func() {
			for i, n := range cur {
				hasChild := len(n.Children) > 0
				// ButtonBase 让每个选项可聚焦：Tab 移动、Enter/Space 选择
				// （纯 Row 只有鼠标命中区，键盘无法操作）。
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				item := ui.ButtonBase().
					Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(2)), s.Gap(t.Space(2)), s.Align(s.Center)).
					Label(n.Label)
				item.Children(func() {
					// TODO(mygo 1.0): .TextColor(t.Text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(n.Label).Style(s.TextColor(t.Text), s.FontSize(internal.ControlFont(t, internal.SizeMiddle)), s.Grow(1))
					if hasChild {
						Icon(Right, IconSizeDIP(t.Space(2.5)), IconColor(t.TextMuted))
					}
				})
				// 悬停高亮：antd menu-item-hover。
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				if item.Hovered() && !cfg.disabled {
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					item.Background(t.SurfaceHover)
				}
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if item.Clicked() && !cfg.disabled {
					// 更新下钻路径到本层（截断更深层的旧选择）。
					next := append(append([]int{}, (*idx)[:min(level, len(*idx))]...), i)
					*idx = next
					if !hasChild {
						// 叶子：写入选中路径并收起浮层。
						*path = cascadeValues(nodes, next)
						*idx = nil
						*open = false
						if cfg.onChg != nil {
							cfg.onChg()
						}
					}
				}
			}
		})
		// 下钻到下一级：cur 为选中节点的 children；无则结束。
		if level >= len(*idx) {
			break
		}
		next := (*idx)[level]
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
