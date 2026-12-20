package antmobile

import (
	"sort"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CascadePicker / Cascader（antd-mobile v5.43.0 M3，docs/design/16 §6.5）。
//
// CascadePickerView：多列联动滚轮（选中父列后子列选项联动）；
// Cascader：Popup 弹层内嵌级联列。数据形态 CascaderOption 树。

// CascaderOptionData 级联选项节点。
type CascaderOptionData struct {
	// Label 选项文字。
	Label string
	// Value 选项值（叶子节点的选中值）。
	Value string
	// Disabled 禁用该项（antd-mobile option.disabled，不可点击）。
	Disabled bool
	// Children 子级（nil = 叶子）。
	Children []CascaderOptionData
}

// CascadeOption 定制级联选择器。
type CascadeOption func(*cascadeConfig)

type cascadeConfig struct {
	onSelect   func(path []string)
	onChange   func(path []string)
	onCancel   func()
	onClose    func()
	title      string
	ariaLabels []string
}

// CascadeOnSelect 确定回调（参数为各层 label 路径）。
func CascadeOnSelect(fn func(path []string)) CascadeOption {
	return func(c *cascadeConfig) { c.onSelect = fn }
}

// CascadeOnChange 选择变化回调（参数为当前已选各层 label 路径）。
func CascadeOnChange(fn func(path []string)) CascadeOption {
	return func(c *cascadeConfig) { c.onChange = fn }
}

// CascadeOnCancel 取消回调（取消按钮 / 点击遮罩）。
func CascadeOnCancel(fn func()) CascadeOption { return func(c *cascadeConfig) { c.onCancel = fn } }

// CascadeOnClose 关闭回调。
func CascadeOnClose(fn func()) CascadeOption { return func(c *cascadeConfig) { c.onClose = fn } }

// CascadeTitle 弹层标题。
func CascadeTitle(text string) CascadeOption { return func(c *cascadeConfig) { c.title = text } }

// CascadeAriaLabels 各列滚轮的无障碍朗读名（按层级顺序，如 {"省份","城市","区县"}；
// 长度不足的列保持无名）。用于 CascadePicker / CascadePickerViewWith 的滚轮列。
func CascadeAriaLabels(labels []string) CascadeOption {
	return func(c *cascadeConfig) { c.ariaLabels = labels }
}

// cascadeDepth 返回数据树的最大层数（至少 1 层）。
func cascadeDepth(data []CascaderOptionData) int {
	d := 1
	for i := range data {
		if len(data[i].Children) > 0 {
			if sub := 1 + cascadeDepth(data[i].Children); sub > d {
				d = sub
			}
		}
	}
	return d
}

// cascadeNodes 取第 level 层可见节点（读上层选中索引，须在 Dynamic 或
// 事件回调中调用）：第 0 层为顶层，其后逐级进入已选节点的 Children。
func cascadeNodes(data []CascaderOptionData, sigs []*ui.Signal[int], level int) []CascaderOptionData {
	nodes := data
	for l := 0; l < level; l++ {
		if len(nodes) == 0 {
			return nil
		}
		idx := sigs[l].Get()
		if idx < 0 {
			idx = 0
		}
		if idx >= len(nodes) {
			idx = len(nodes) - 1
		}
		nodes = nodes[idx].Children
	}
	return nodes
}

// cascadePath 按各层选中索引取完整 label 路径（须在事件回调中调用）。
func cascadePath(data []CascaderOptionData, sigs []*ui.Signal[int]) []string {
	path := []string{}
	nodes := data
	for l := 0; l < len(sigs) && len(nodes) > 0; l++ {
		idx := sigs[l].Get()
		if idx < 0 {
			idx = 0
		}
		if idx >= len(nodes) {
			idx = len(nodes) - 1
		}
		path = append(path, nodes[idx].Label)
		nodes = nodes[idx].Children
	}
	return path
}

// cascadeSignals 创建各层选中索引信号：第 0 层用传入的 selected，
// 其余层内部持有（层数取数据树最大深度）。
func cascadeSignals(selected *ui.Signal[int], data []CascaderOptionData) []*ui.Signal[int] {
	sigs := make([]*ui.Signal[int], cascadeDepth(data))
	sigs[0] = selected
	for i := 1; i < len(sigs); i++ {
		sigs[i] = ui.NewSignal(0)
	}
	return sigs
}

// cascadeColumns 渲染多列联动滚轮（每层一列，随上层所选重建）。
// fill=true 时填满父容器高度（弹层 body）；否则固定 240（CascadePickerView）。
func cascadeColumns(data []CascaderOptionData, sigs []*ui.Signal[int], fill bool, ariaLabels []string) ui.Element {
	row := ui.Row().Style(s.AlignSelf(s.Stretch))
	if fill {
		row.Style(s.Grow(1), s.Shrink(1), s.Height(s.Fill))
	} else {
		row.Style(s.Height(pickerWheelHeightDIP))
	}
	row.Children(func() {
		for level := range sigs {
			lvl := level
			label := ""
			if lvl < len(ariaLabels) {
				label = ariaLabels[lvl]
			}
			cell := ui.Box().Style(s.Grow(1), s.Shrink(1), s.Height(s.Fill), s.Overflow(s.Clip))
			cell.Children(func() {
				ui.Dynamic(func() {
					nodes := cascadeNodes(data, sigs, lvl)
					labels := make([]string, len(nodes))
					for i := range nodes {
						labels[i] = nodes[i].Label
					}
					if len(labels) == 0 {
						labels = []string{""}
					}
					pickerWheelFillLabeled(sigs[lvl], labels, label)
				})
			})
		}
	})
	return row
}

// CascadePickerView 内嵌级联滚轮（按数据深度渲染多列，父列选中后子列
// 选项联动）：
//
//	val := ui.NewSignal(0)
//	antmobile.CascadePickerView(val, data)
func CascadePickerView(selected *ui.Signal[int], data []CascaderOptionData) ui.Element {
	return CascadePickerViewWith(selected, data)
}

// CascadePickerViewWith 带选项的 CascadePickerView：可用 CascadeAriaLabels
// 给各列滚轮设置朗读名（对齐轮盘型级联的读屏语义）。
func CascadePickerViewWith(selected *ui.Signal[int], data []CascaderOptionData, opts ...CascadeOption) ui.Element {
	if selected == nil {
		panic("antmobile.CascadePickerView: selected signal must not be nil")
	}
	cfg := cascadeConfig{}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	return cascadeColumns(data, cascadeSignals(selected, data), false, cfg.ariaLabels)
}

// ---------------- CascaderView（antd-mobile：Tabs + CheckList） ----------------

// cascadeState 持有 CascaderView 各层的选中索引（-1 = 未选）与数据树。
type cascadeState struct {
	data []CascaderOptionData
	sigs []*ui.Signal[int]
}

func newCascadeState(selected *ui.Signal[int], data []CascaderOptionData) *cascadeState {
	n := cascadeDepth(data)
	if n < 1 {
		n = 1
	}
	sigs := make([]*ui.Signal[int], n)
	sigs[0] = selected
	for i := 1; i < n; i++ {
		sigs[i] = ui.NewSignal(-1)
	}
	return &cascadeState{data: data, sigs: sigs}
}

// cascadeLevel 一层：可选选项、当前选中索引（-1 未选）与节点。
type cascadeLevel struct {
	options  []CascaderOptionData
	idx      int
	selected *CascaderOptionData
}

// levels 按当前各层选择构造可见层级（读信号，须在 Dynamic / 回调中调用）。
func (st *cascadeState) levels() []cascadeLevel {
	nodes := st.data
	out := make([]cascadeLevel, 0, len(st.sigs))
	for lvl := 0; lvl < len(st.sigs); lvl++ {
		idx := st.sigs[lvl].Get()
		if idx < 0 || idx >= len(nodes) {
			out = append(out, cascadeLevel{options: nodes, idx: -1})
			return out
		}
		node := nodes[idx]
		out = append(out, cascadeLevel{options: nodes, idx: idx, selected: &node})
		if len(node.Children) == 0 {
			return out
		}
		nodes = node.Children
	}
	return out
}

// path 当前已选各层 label 路径。
func (st *cascadeState) path() []string {
	path := []string{}
	for _, lv := range st.levels() {
		if lv.selected == nil {
			break
		}
		path = append(path, lv.selected.Label)
	}
	return path
}

// selectAt 选中 depth 层第 idx 项（-1 取消当前层），截断更深层。
func (st *cascadeState) selectAt(depth, idx int) {
	if depth < 0 || depth >= len(st.sigs) {
		return
	}
	if st.sigs[depth].Peek() != idx {
		st.sigs[depth].Set(idx)
	}
	for i := depth + 1; i < len(st.sigs); i++ {
		if st.sigs[i].Peek() != -1 {
			st.sigs[i].Set(-1)
		}
	}
}

// cascaderViewWith 渲染 antd-mobile CascaderView（Tabs 页签 + CheckList
// 列表）：页签显示各层已选 label（未选 = placeholder「请选择」，最大宽
// 84px 省略），页签文字 15px、padding 8/0/10、wrapper 左右 12、底部 1px
// 描边、选中项主色 + 底部 2px 主色指示条；列表项字号 15、上下 12px、
// 左右 12px、选中项文字主色 + 行尾 18px 主色对勾，无分隔线。
// height > 0 时内容区固定高度并可滚动（Cascader 弹层内为 310）。
func cascaderViewWith(st *cascadeState, cfg *cascadeConfig, height float32) ui.Element {
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	l := loc()
	placeholder := l.CascaderPlaceholder
	if placeholder == "" {
		placeholder = DefaultLocale().CascaderPlaceholder
	}
	activeTab := ui.NewSignal(lenOfLevels(st) - 1)
	ui.Watch(st.sigs[0].Get, func(v, _ int) {
		for i := 1; i < len(st.sigs); i++ {
			if st.sigs[i].Peek() != -1 {
				st.sigs[i].Set(-1)
			}
		}
		activeTab.Set(lenOfLevels(st) - 1)
	})

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.Background(tok.Background),
	)

	root.Children(func() {
		// 页签头：底部 1px 描边；页签项不换行。必须在 root.Children 内创建，
		// 否则 MyGo 会把 header 挂到 root 的父级、排到列表之后（页签头错位）。
		header := ui.Row().Style(
			s.Width(s.Fill),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(tok.Border),
			s.Align(s.Center),
			s.Overflow(s.Clip),
		).Role(ui.RoleTabList)
		header.Children(func() {
			ui.Dynamic(func() {
				levels := st.levels()
				for i := range levels {
					depth := i
					lv := levels[i]
					title := placeholder
					if lv.selected != nil {
						title = lv.selected.Label
					}
					btn := ui.ButtonBase().Style(
						s.Padding(0, dip12),
						s.Shrink(0),
						s.Background(s.Transparent),
					)
					// 列级朗读名（CascadeAriaLabels 提供）与可见的当前选项值组合，
					// 读屏可分辨「省份 浙江」「城市 待选」；同时暴露 tab 语义。
					accName := title
					if depth < len(cfg.ariaLabels) && cfg.ariaLabels[depth] != "" {
						accName = cfg.ariaLabels[depth] + " " + title
					}
					btn.Role(ui.RoleTab).Label(accName).AccessSelected(func() bool {
						return activeTab.Get() == depth
					})
					btn.Children(func() {
						inner := ui.Column().Style(
							s.Padding(dip8, 0, dip10, 0),
							s.Position(s.Relative),
							s.Align(s.Center),
						)
						inner.Children(func() {
							ui.Text(title).Style(
								s.FontSize(tok.FontSize6),
								s.SingleLine(true),
								s.MaxWidth(dip84),
								s.Dynamic(func() s.Attr {
									if activeTab.Get() == depth {
										return s.TextColor(tok.Primary)
									}
									return s.TextColor(tok.Text)
								}),
							)
							ui.Dynamic(func() {
								if activeTab.Get() == depth {
									ui.Box().Style(
										s.Position(s.Absolute),
										s.Left(0), s.Right(0), s.Bottom(0),
										s.Height(dip2), s.Radius(dip2),
										s.Background(tok.Primary),
									)
								}
							})
						})
					})
					btn.OnClick(func() {
						activeTab.Set(depth)
					})
				}
			})
		})

		renderList := func() {
			ui.Dynamic(func() {
				levels := st.levels()
				if len(levels) == 0 {
					return
				}
				active := clampInt(activeTab.Get(), 0, len(levels)-1)
				lv := levels[active]
				list := ui.Column().Style(
					s.Width(s.Fill),
					s.Background(tok.Background),
					s.Overflow(s.Clip),
				)
				list.Children(func() {
					for j := range lv.options {
						idx := j
						opt := lv.options[j]
						activeItem := lv.idx == idx
						item := ui.ButtonBase().Style(
							s.AlignSelf(s.Stretch),
							s.Padding(dip12, dip12),
							s.Background(tok.Background),
							s.Align(s.Center),
						)
						item.Label(opt.Label).AccessSelected(activeItem)
						if opt.Disabled {
							item.AccessDisabled(true)
						}
						if !opt.Disabled {
							item.Style(s.Pressed(s.Background(tok.Border)))
						}
						item.Children(func() {
							main := ui.Box().Style(s.Grow(1), s.Shrink(1))
							if opt.Disabled {
								main.Style(s.Opacity(0.4))
							}
							main.Children(func() {
								ui.Text(opt.Label).Style(
									s.FontSize(tok.FontSize6),
									s.SingleLine(true),
									s.Dynamic(func() s.Attr {
										if activeItem {
											return s.TextColor(tok.Primary)
										}
										return s.TextColor(tok.Text)
									}),
								)
							})
							if activeItem {
								extra := ui.Row().Style(s.Shrink(0), s.Padding(0, 0, 0, dip12), s.Align(s.Center))
								if opt.Disabled {
									extra.Style(s.Opacity(0.4))
								}
								extra.Children(func() {
									Icon(IconCheckOutline, IconColor(tok.Primary), IconSizeDIP(18))
								})
							}
						})
						if !opt.Disabled {
							item.OnClick(func() {
								if activeItem {
									st.selectAt(active, -1)
								} else {
									st.selectAt(active, idx)
								}
								activeTab.Set(lenOfLevels(st) - 1)
								if cfg != nil && cfg.onChange != nil {
									cfg.onChange(st.path())
								}
							})
						}
					}
				})
			})
		}

		if height > 0 {
			sc := ui.ScrollView().Style(
				s.Width(s.Fill),
				s.Height(height),
			)
			sc.Children(renderList)
			return
		}
		renderList()
	})
	return root
}

// lenOfLevels 当前可见层级数（读信号）。
func lenOfLevels(st *cascadeState) int {
	n := len(st.levels())
	if n < 1 {
		return 1
	}
	return n
}

// CascaderView 内嵌级联视图（antd-mobile CascaderView：Tabs + CheckList；
// 未选层页签显示「请选择」，点击某层列表项后进入下一层，再点已选项取消；
// selected 为第一层选中索引，-1 表示未选）：
//
//	sel := ui.NewSignal(-1)
//	antmobile.CascaderView(sel, data, antmobile.CascadeOnChange(func(path []string) {}))
func CascaderView(selected *ui.Signal[int], data []CascaderOptionData) ui.Element {
	return CascaderViewWith(selected, data)
}

// CascaderViewWith 带选项的 CascaderView（CascadeOnChange / CascadeOnCancel 等）。
func CascaderViewWith(selected *ui.Signal[int], data []CascaderOptionData, opts ...CascadeOption) ui.Element {
	if selected == nil {
		panic("antmobile.CascaderView: selected signal must not be nil")
	}
	cfg := &cascadeConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	return cascaderViewWith(newCascadeState(selected, data), cfg, 0)
}

// cascadePopup 弹层主体（Picker 形态：顶部 cancel / title / confirm 头部 +
// 级联滚轮列，整块高 300）。
func cascadePopup(open *ui.Signal[bool], data []CascaderOptionData, sigs []*ui.Signal[int], cfg cascadeConfig, tok *MobileToken) ui.Element {
	col := ui.Column().Style(
		s.Width(s.Fill),
		s.Height(dip300),
		s.Background(tok.Background),
		s.Overflow(s.Clip),
		s.AlignSelf(s.Stretch),
	)
	col.Children(func() {
		pickerHeader(cfg.title, loc().Cancel, loc().ConfirmPicker, func() {
			if cfg.onCancel != nil {
				cfg.onCancel()
			}
			if open != nil {
				open.Set(false)
			}
			if cfg.onClose != nil {
				cfg.onClose()
			}
		}, func() {
			if cfg.onSelect != nil {
				cfg.onSelect(cascadePath(data, sigs))
			}
			if open != nil {
				open.Set(false)
			}
			if cfg.onClose != nil {
				cfg.onClose()
			}
		}, tok)
		cascadeColumns(data, sigs, true, cfg.ariaLabels)
	})
	return col
}

// Cascader 受控级联选择弹层（antd-mobile Cascader：底部弹窗，顶部 cancel /
// title / confirm 头部 + CascaderView（高 310，Tabs + CheckList），底部
// 弹层顶部 8px 圆角；确定时回调完整 label 路径）：
//
//	open := ui.NewSignal(false)
//	antmobile.Cascader(open, data,
//	    antmobile.CascadeTitle("选择地区"),
//	    antmobile.CascadeOnSelect(func(path []string) { /* ["浙江","杭州"] */ }))
func Cascader(open *ui.Signal[bool], data []CascaderOptionData, opts ...CascadeOption) ui.Element {
	if open == nil {
		panic("antmobile.Cascader: open signal must not be nil")
	}
	cfg := cascadeConfig{}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	top := ui.NewSignal(-1)
	st := newCascadeState(top, data)
	return Popup(open, func() {
		root := ui.Column().Style(
			s.Width(s.Fill),
			s.Background(tok.Background),
			s.Overflow(s.Clip),
			s.AlignSelf(s.Stretch),
		)
		root.Children(func() {
			header := ui.Row().Style(
				s.AlignSelf(s.Stretch),
				s.Shrink(0),
				s.Justify(s.SpaceBetween),
				s.Align(s.Center),
				s.Padding(dip6, dip8),
			)
			header.Children(func() {
				cancel := ui.ButtonBase().Style(s.Padding(dip4, dip4), s.Shrink(0), s.Background(s.Transparent))
				cancel.Children(func() {
					ui.Text(loc().Cancel).Style(s.FontSize(tok.FontSize7), s.TextColor(tok.Primary))
				})
				cancel.OnClick(func() {
					if cfg.onCancel != nil {
						cfg.onCancel()
					}
					open.Set(false)
					if cfg.onClose != nil {
						cfg.onClose()
					}
				})
				titleBox := ui.Box().Style(
					s.Grow(1), s.Shrink(1), s.Padding(dip4, dip4),
					s.Align(s.Center), s.Justify(s.Center),
				)
				titleBox.Children(func() {
					ui.Text(cfg.title).Style(
						s.FontSize(tok.FontSize7), s.TextColor(tok.Text),
						s.TextAlign(s.Center), s.SingleLine(true),
					)
				})
				confirm := ui.ButtonBase().Style(s.Padding(dip4, dip4), s.Shrink(0), s.Background(s.Transparent))
				confirm.Children(func() {
					ui.Text(loc().ConfirmPicker).Style(s.FontSize(tok.FontSize7), s.TextColor(tok.Primary))
				})
				confirm.OnClick(func() {
					if cfg.onSelect != nil {
						cfg.onSelect(st.path())
					}
					open.Set(false)
					if cfg.onClose != nil {
						cfg.onClose()
					}
				})
			})
			// body 高度由 CascaderView 自身（tabs + 310px 列表区）决定，
			// 与 antd `.adm-cascader-body`（flex:auto）一致，不额外裁切。
			body := ui.Column().Style(
				s.Width(s.Fill),
				s.AlignSelf(s.Stretch),
			)
			body.Children(func() {
				cascaderViewWith(st, &cfg, 310)
			})
		})
	}, PopupPositionOf(PopupBottom), popupTopRadius(8),
		PopupCloseOnMaskClick(true),
		popupCloseMaskHook(func() {
			if cfg.onCancel != nil {
				cfg.onCancel()
			}
		}),
		PopupOnClose(func() {
			if cfg.onClose != nil {
				cfg.onClose()
			}
		}))
}

// CascadePicker 受控级联选择弹层（antd-mobile CascadePicker = Picker +
// 联动滚轮列；选中索引由 selected 绑定第一列，其余列内部持有）：
//
//	open := ui.NewSignal(false)
//	top := ui.NewSignal(0)
//	antmobile.CascadePicker(open, top, data, antmobile.CascadeTitle("选择地区"))
func CascadePicker(open *ui.Signal[bool], selected *ui.Signal[int], data []CascaderOptionData, opts ...CascadeOption) ui.Element {
	if open == nil {
		panic("antmobile.CascadePicker: open signal must not be nil")
	}
	if selected == nil {
		panic("antmobile.CascadePicker: selected signal must not be nil")
	}
	cfg := cascadeConfig{}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	sigs := cascadeSignals(selected, data)
	return Popup(open, func() {
		cascadePopup(open, data, sigs, cfg, tok)
	}, PopupPositionOf(PopupBottom), popupTopRadius(8), PopupCloseOnMaskClick(true),
		PopupOnClose(func() {
			if cfg.onClose != nil {
				cfg.onClose()
			}
		}), popupCloseMaskHook(func() {
			if cfg.onCancel != nil {
				cfg.onCancel()
			}
		}))
}

// FloatingPanelOption 定制浮动面板。
type FloatingPanelOption func(*panelConfig)

type panelConfig struct {
	anchors       []float32 // detents（裸 DIP 高度，从宿主底部算起；对齐 antd-mobile anchors:number[]）
	onAnchor      func(index int)
	inertiaFactor float32 // 松手惯性系数（antd-mobile 默认 50）
}

// FloatingPanelAnchors 锚点高度（裸 DIP，从宿主底边向上，如 150/320；对齐
// antd-mobile 的 anchors: number[]，按升序排列，最后一个即面板最大高度）。
// 与早期「宿主高度比例」语义不同：传 {0.3, 0.6} 会被当作 0.3px / 0.6px。
func FloatingPanelAnchors(a []float32) FloatingPanelOption {
	return func(c *panelConfig) { c.anchors = a }
}

// FloatingPanelOnAnchor 停靠回调。
func FloatingPanelOnAnchor(fn func(index int)) FloatingPanelOption {
	return func(c *panelConfig) { c.onAnchor = fn }
}

// FloatingPanelInertiaFactor 松手惯性系数（antd-mobile inertiaFactor，默认 50）：
// 松手时按速度×系数预测下一档，再吸附到最近档位。
func FloatingPanelInertiaFactor(f float32) FloatingPanelOption {
	return func(c *panelConfig) { c.inertiaFactor = f }
}

// FloatingPanel 受控浮动面板（展开高度档位由信号绑定；拖拽手势走真机测试，
// 信号驱动的档位切换立即可用）：
//
//	anchor := ui.NewSignal(0)
//	antmobile.FloatingPanel(anchor, func() { /* 内容 */ },
//	    antmobile.FloatingPanelAnchors([]float32{150, 320}))
func FloatingPanel(anchor *ui.Signal[int], content func(), opts ...FloatingPanelOption) ui.Element {
	if anchor == nil {
		panic("antmobile.FloatingPanel: anchor signal must not be nil")
	}
	cfg := panelConfig{anchors: []float32{120, 300}, inertiaFactor: 50}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	if len(cfg.anchors) == 0 {
		cfg.anchors = []float32{120, 300}
	}
	anchors := append([]float32(nil), cfg.anchors...)
	sort.Slice(anchors, func(i, j int) bool { return anchors[i] < anchors[j] })
	pickAnchor := func(v float32) int {
		best := 0
		for i := range anchors {
			if absf(anchors[i]-v) < absf(anchors[best]-v) {
				best = i
			}
		}
		return best
	}
	anchorHeight := func(idx int) float32 {
		if idx < 0 || idx >= len(anchors) {
			idx = 0
		}
		return anchors[idx]
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}

	// antd-mobile FloatingPanel：anchors 是像素高度；useSpring tension 300
	// （默认 friction 26），拖拽跟随手指、松手按速度×inertiaFactor 预测吸附
	// 最近档位。这里直接用 DIP 高度做动画，避免受宿主未知高度影响。
	spring := ui.Animation{Spring: ui.SpringOptions{Mass: 1, Stiffness: 300, Damping: 26}}
	curHeight := ui.NewAnimated(anchorHeight(anchor.Peek()), spring)
	ui.Watch(anchor.Get, func(idx, _ int) {
		curHeight.Set(anchorHeight(idx))
	})

	// 拖拽状态：高度按 DIP 表达（anchor 档位 + 拖拽增量）。
	dragging := false
	var startY, startT, baseH, lastH, velocity float32
	nowMS := func(ev ui.PointerEvent) float32 {
		if ev.Time > 0 {
			return float32(ev.Time)
		}
		return float32(time.Now().UnixMilli())
	}

	host := ui.Box().Style(s.Position(s.Relative), s.AlignSelf(s.Stretch), s.Grow(1), s.Shrink(1))
	hostSize := host.Size()
	onPtr := func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			dragging = true
			startY = ev.Window.Y
			startT = nowMS(ev)
			baseH = anchorHeight(anchor.Get())
			lastH = curHeight.Peek()
			velocity = 0
			curHeight.Jump(lastH)
		case ui.PointerMove:
			if !dragging {
				return
			}
			t := nowMS(ev)
			hNow := baseH - (ev.Window.Y - startY)
			// 限制在最小 / 最大档位之间；越界使用轻微阻尼（rubberband）。
			minA, maxA := anchors[0], anchors[len(anchors)-1]
			if hNow < minA {
				hNow = minA - (minA-hNow)*0.2
			}
			if hNow > maxA {
				hNow = maxA + (hNow-maxA)*0.2
			}
			if dt := t - startT; dt > 0 {
				v := (hNow - lastH) / dt // DIP/毫秒
				lastH = hNow
				startT = t
				velocity = velocity*0.5 + v*0.5
			}
			curHeight.Jump(hNow)
		case ui.PointerRelease, ui.PointerCancel:
			if !dragging {
				return
			}
			dragging = false
			target := curHeight.Peek()
			if ev.Kind == ui.PointerRelease {
				// 速度×惯性系数（antd inertiaFactor 默认 50）预测落点。
				target += velocity * cfg.inertiaFactor
				idx := pickAnchor(target)
				target = anchorHeight(idx)
				if anchor.Peek() != idx {
					anchor.Set(idx)
				}
				if cfg.onAnchor != nil {
					cfg.onAnchor(idx)
				}
			} else {
				idx := pickAnchor(target)
				target = anchorHeight(idx)
			}
			curHeight.Set(target)
		}
	}

	host.Children(func() {
		panel := ui.Column().Style(
			s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0),
			s.Background(tok.Background),
			s.Radius(tok.RadiusM, tok.RadiusM, 0, 0),
			s.AlignSelf(s.Stretch),
			s.Overflow(s.Clip),
			s.Height(func() float32 {
				h := hostSize.Get().Height
				if h <= 0 {
					return anchorHeight(anchor.Get())
				}
				v := curHeight.Get()
				if v < 0 {
					v = 0
				}
				if v > h {
					v = h
				}
				return v
			}),
		)
		panel.Children(func() {
			// 把手行：高 28px、可上下拖拽切换档位（floating-panel.css）。
			handle := ui.Row().Style(
				s.AlignSelf(s.Stretch),
				s.Height(dip28),
				s.Shrink(0),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Background(tok.Background),
			)
			handle.DragAxis(s.Vertical).OnPointer(onPtr)
			handle.Children(func() {
				ui.Box().Style(
					s.Width(dip20), s.Height(dip3), s.Radius(dip10),
					s.Background(tok.Light),
				)
			})
			sheet := ui.ScrollView().Style(
				s.Grow(1), s.Shrink(1),
				s.AlignSelf(s.Stretch),
				s.Background(tok.Background),
			)
			sheet.Children(content)
		})
	})
	return host
}

// absf 返回 float32 的绝对值。
func absf(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
