package antmobile

import (
	"sort"
	"strconv"
	"strings"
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
	onSelect       func(path []string)
	onChange       func(path []string)
	onCancel       func()
	onClose        func()
	title          string
	ariaLabels     []string
	loading        bool
	loadingContent func() ui.Element
}

// CascadeOnSelect 确定回调（参数为各层 label 路径）。
func CascadeOnSelect(fn func(path []string)) CascadeOption {
	return func(c *cascadeConfig) { c.onSelect = fn }
}

// CascadeOnChange 选择变化回调（参数为当前已选各层 label 路径）。父列
// 变化后的路径已归一化：合法后代索引沿用，越界索引钳到新列末项。
func CascadeOnChange(fn func(path []string)) CascadeOption {
	return func(c *cascadeConfig) { c.onChange = fn }
}

// CascadeOnCancel 取消回调（取消按钮 / 点击遮罩）。
func CascadeOnCancel(fn func()) CascadeOption { return func(c *cascadeConfig) { c.onCancel = fn } }

// CascadeOnClose 关闭回调。
func CascadeOnClose(fn func()) CascadeOption { return func(c *cascadeConfig) { c.onClose = fn } }

// CascadeTitle 弹层标题。
func CascadeTitle(text string) CascadeOption { return func(c *cascadeConfig) { c.title = text } }

// CascadeLoading 设置级联选择器的加载状态（antd-mobile 默认 false）。
// 对滚轮形态的 CascadePicker / CascadePickerViewWith 继承 Picker / PickerView
// 的 loading：弹层保留取消/标题/确定，确定 40% 透明度并禁用、点击不提交
// 或关闭，头部下方由居中 32×32 SpinLoading 替换级联滚轮；内嵌视图为 240 高
// 主题背景居中 SpinLoading。对列表形态的 Cascader / CascaderViewWith 则
// 对齐 antd-mobile CascaderView 的 loading：Tabs 保留，当前列表区替换为
// 4 行动画 Skeleton（宽 80/80/90/60%、高 18px、上下 padding 16/12），
// Cascader 头部确认不像滚轮 Picker 那样自动禁用（上游也是直接可点）。
// 滚轮型的自定义 loadingContent 用 CascadeLoadingContent。
func CascadeLoading(b bool) CascadeOption {
	return func(c *cascadeConfig) { c.loading = b }
}

// CascadeLoadingContent 设置滚轮型级联选择器 loading 时的自定义居中内容
// （antd-mobile CascadePicker / CascadePickerView 继承的 loadingContent）：
// 仅在 CascadeLoading(true) 时于 loading 容器内调用内容闭包，取代默认
// SpinLoading；未传或 loading=false 不调用。Cascader / CascaderViewWith
// 的上游类型没有 loadingContent（loading 只切 Skeleton），这里同样忽略
// 该闭包。
func CascadeLoadingContent(content func() ui.Element) CascadeOption {
	return func(c *cascadeConfig) { c.loadingContent = content }
}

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

// cascadePathPeek 按各层选中索引取完整 label 路径，但不订阅信号（供 Watch/事件回调内部用）。
func cascadePathPeek(data []CascaderOptionData, sigs []*ui.Signal[int]) []string {
	return cascadePathRead(data, sigs, func(sig *ui.Signal[int]) int { return sig.Peek() })
}

func cascadePathRead(data []CascaderOptionData, sigs []*ui.Signal[int], read func(*ui.Signal[int]) int) []string {
	path := []string{}
	nodes := data
	for l := 0; l < len(sigs) && len(nodes) > 0; l++ {
		idx := read(sigs[l])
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

// signalIndicesKey 把多列索引编码成可比较的字符串，tracked=true 时读取
// 信号用于 Watch，false 时只 Peek 取当前值。
func signalIndicesKey(sigs []*ui.Signal[int], tracked bool) string {
	var b strings.Builder
	for i := range sigs {
		if i > 0 {
			b.WriteByte(',')
		}
		v := sigs[i].Peek()
		if tracked {
			v = sigs[i].Get()
		}
		b.WriteString(strconv.Itoa(v))
	}
	return b.String()
}

// firstCascadeDiff 返回前后索引串第一个不同的层级；无法比较时返回 -1。
func firstCascadeDiff(cur, prev string) int {
	if prev == "" {
		return -1
	}
	c, p := strings.Split(cur, ","), strings.Split(prev, ",")
	n := min(len(c), len(p))
	for i := 0; i < n; i++ {
		if c[i] != p[i] {
			return i
		}
	}
	return -1
}

// bindCascadeWheels 为多列轮盘建立父子联动：父列改变时，仍在新列选项
// 范围内的后代索引沿用；超出范围的索引钳到展示所见的有效项（末项，与
// cascadeNodes 的显示 clamp 一致）。归一化后的完整路径变化时调用 onChange。
//
// active 为 nil 表示持续生效（CascadePickerView）；弹层可传 open.Peek 的
// 判定，关闭/取消期间的草稿复位不触发应用回调。rollbackPending 非 nil 且
// 为 true 时表示下一轮变更是一次显式的整条路径回滚（不是用户改父列），
// 本次不再归一后代或触发回调，消费后清零。
func bindCascadeWheels(data []CascaderOptionData, sigs []*ui.Signal[int], active func() bool, onChange func([]string), rollbackPending *bool) {
	if len(sigs) == 0 {
		return
	}
	first := true
	last := signalIndicesKey(sigs, false)
	ui.Watch(func() string { return signalIndicesKey(sigs, true) }, func(v, prev string) {
		if first {
			first = false
			last = v
			return
		}
		if rollbackPending != nil && *rollbackPending {
			*rollbackPending = false
			last = signalIndicesKey(sigs, false)
			return
		}
		changed := firstCascadeDiff(v, prev)
		if changed >= 0 && changed < len(sigs)-1 {
			for i := changed + 1; i < len(sigs); i++ {
				nodes := cascadeNodes(data, sigs, i)
				target := sigs[i].Peek()
				switch {
				case len(nodes) == 0:
					target = 0
				case target < 0:
					target = 0
				case target >= len(nodes):
					target = len(nodes) - 1
				}
				if sigs[i].Peek() != target {
					sigs[i].Set(target)
				}
			}
		}
		normalized := signalIndicesKey(sigs, false)
		if normalized == last {
			return
		}
		last = normalized
		if active != nil && !active() {
			return
		}
		if onChange != nil {
			onChange(cascadePathPeek(data, sigs))
		}
	})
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
// 给各列滚轮设置朗读名（对齐轮盘型级联的读屏语义）；CascadeOnChange 在
// 归一化后的完整层级路径变化时回调。
//
// 父子联动语义：父列改变后，后代索引若仍落在新列的选项范围内则沿用
// （例如 江苏→苏州（索引 1）后切回浙江，城市仍取索引 1=宁波，区县联动为
// 海曙）；若超出新列长度则钳到末项。不会把仍合法的索引一律清零。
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
	if cfg.loading {
		c := ui.Current()
		tok := tokenOf(c)
		if tok == nil {
			tok = fallbackToken
		}
		return pickerLoadingView(tok, cfg.loadingContent)
	}
	sigs := cascadeSignals(selected, data)
	bindCascadeWheels(data, sigs, nil, cfg.onChange, nil)
	return cascadeColumns(data, sigs, false, cfg.ariaLabels)
}

// ---------------- CascaderView（antd-mobile：Tabs + CheckList） ----------------

// cascadeState 持有 CascaderView 各层的选中索引（-1 = 未选）与数据树。
type cascadeState struct {
	data      []CascaderOptionData
	sigs      []*ui.Signal[int]
	committed []int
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
	committed := make([]int, n)
	committed[0] = selected.Peek()
	for i := 1; i < n; i++ {
		committed[i] = -1
	}
	return &cascadeState{data: data, sigs: sigs, committed: committed}
}

// saveCommitted 记录一次确定的完整路径；取消时恢复到它。
func (st *cascadeState) saveCommitted() {
	for i := range st.sigs {
		st.committed[i] = st.sigs[i].Peek()
	}
}

// restoreCommitted 丢弃尚未确认的改动，恢复上次确定（或初始）的选择。
func (st *cascadeState) restoreCommitted() {
	for i := range st.sigs {
		if st.sigs[i].Peek() != st.committed[i] {
			st.sigs[i].Set(st.committed[i])
		}
	}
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
	firstTopChange := true
	ui.Watch(st.sigs[0].Get, func(v, _ int) {
		if firstTopChange {
			// 首次构建不要清掉重开弹层时恢复出的更深层路径。
			firstTopChange = false
			return
		}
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
			if cfg != nil && cfg.loading {
				// antd-mobile CascaderView loading：Tabs 头仍可见，当前 tab 的
				// .adm-cascader-view-content 内改画 4 行动画 Skeleton；样式按
				// cascader-view.css：padding 16px 12px、每行高18px/宽
				// 80%/80%/90%/60%、底部间距16、圆角2（skeletonBlock 共用）。
				sk := ui.Column().Style(
					s.Width(s.Fill),
					s.Padding(dip16, dip12),
				)
				sk.Children(func() {
					for _, width := range []float32{80, 80, 90, 60} {
						line := skeletonBlock(width, 18, true)
						line.Style(s.MarginBottom(dip16))
					}
				})
				return
			}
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
func cascadePopup(open *ui.Signal[bool], data []CascaderOptionData, sigs []*ui.Signal[int], cfg cascadeConfig, tok *MobileToken, onConfirm, onCancel func()) ui.Element {
	col := ui.Column().Style(
		s.Width(s.Fill),
		s.Height(dip300),
		s.Background(tok.Background),
		s.Overflow(s.Clip),
		s.AlignSelf(s.Stretch),
	)
	col.Children(func() {
		pickerHeader(cfg.title, loc().Cancel, loc().ConfirmPicker, func() {
			if onCancel != nil {
				onCancel()
			}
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
			if cfg.loading {
				return
			}
			if onConfirm != nil {
				onConfirm()
			}
			if cfg.onSelect != nil {
				cfg.onSelect(cascadePathPeek(data, sigs))
			}
			if open != nil {
				open.Set(false)
			}
			if cfg.onClose != nil {
				cfg.onClose()
			}
		}, tok, cfg.loading)
		if cfg.loading {
			pickerLoadingBody(cfg.loadingContent)
		} else {
			cascadeColumns(data, sigs, true, cfg.ariaLabels)
		}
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
	ui.Watch(open.Get, func(v, _ bool) {
		if !v {
			st.restoreCommitted()
		}
	})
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
					st.restoreCommitted()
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
					path := st.path()
					st.saveCommitted()
					if cfg.onSelect != nil {
						cfg.onSelect(path)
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
			st.restoreCommitted()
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
// 父列变化时合法后代索引沿用、越界索引钳到新列末项（同
// CascadePickerViewWith）；CascadeOnChange 报告归一化后的路径。
// CascadePicker 滚轮改草稿，确定才写 selected，取消回滚。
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
	rawInitial := selected.Peek()
	startTop := rawInitial
	if len(data) > 0 {
		startTop = clampPickerIndex(rawInitial, len(data))
	}
	draftTop := ui.NewSignal(startTop)
	sigs := cascadeSignals(draftTop, data)
	committed := make([]int, len(sigs))
	for i := range committed {
		committed[i] = sigs[i].Peek()
	}
	lastSelected := rawInitial
	rollbackPending := false
	resetDrafts := func() {
		changed := false
		top := rawInitial
		if len(data) > 0 {
			top = clampPickerIndex(selected.Peek(), len(data))
		}
		if sigs[0].Peek() != top {
			sigs[0].Set(top)
			changed = true
		}
		for i := 1; i < len(sigs); i++ {
			if sigs[i].Peek() != committed[i] {
				sigs[i].Set(committed[i])
				changed = true
			}
		}
		if changed {
			rollbackPending = true
		}
	}
	ui.Watch(selected.Get, func(v, _ int) {
		if v == lastSelected {
			return
		}
		lastSelected = v
		if len(data) == 0 {
			return
		}
		target := clampPickerIndex(v, len(data))
		if sigs[0].Peek() != target {
			sigs[0].Set(target)
		}
		// 外部改顶层也意味着路径切换：活草稿与 committed 的更深层都要
		// 回到新父列的默认选中项（0），否则重开/取消会拿旧子索引与
		// 新 committed 打架，导致同一次外部 Set 前后看到不同的子列。
		for i := 1; i < len(sigs); i++ {
			if sigs[i].Peek() != 0 {
				sigs[i].Set(0)
			}
			committed[i] = 0
		}
	})
	ui.Watch(open.Get, func(v, _ bool) {
		if !v {
			resetDrafts()
		}
	})
	bindCascadeWheels(data, sigs, func() bool { return open.Peek() }, cfg.onChange, &rollbackPending)
	commit := func() {
		for i := range sigs {
			committed[i] = sigs[i].Peek()
		}
		v := sigs[0].Peek()
		if v != selected.Peek() {
			lastSelected = v
			selected.Set(v)
		}
	}
	return Popup(open, func() {
		cascadePopup(open, data, sigs, cfg, tok, commit, resetDrafts)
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
// NaN / ±Inf 锚点原位用相邻有效锚点占位（优先前一个，开头无效用后一个），
// 负高度按 0 处理，因此 anchor 信号与 OnAnchor 下标始终对应原数组位置；
// 若全部锚点都非有限则回退默认 {120, 300}（避免非有限高度进入 MyGo 动画
// 触发 panic）。anchor 下标小于 0 取首档，越界（含大于等于清洗后档数）取末档。
func FloatingPanelAnchors(a []float32) FloatingPanelOption {
	return func(c *panelConfig) { c.anchors = a }
}

// FloatingPanelOnAnchor 停靠回调。
func FloatingPanelOnAnchor(fn func(index int)) FloatingPanelOption {
	return func(c *panelConfig) { c.onAnchor = fn }
}

// FloatingPanelInertiaFactor 松手惯性系数（antd-mobile inertiaFactor，默认 50）：
// 松手时按速度×系数预测下一档，再吸附到最近档位。非有限值回退默认 50。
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
	// 清洗锚点：NaN/±Inf 用相邻有效锚点占位（前项优先，开头无效用后项），
	// 负高度夹到 0，再升序；全部无效才回退默认档位 {120, 300}。占位而不删除
	// 保证调用方的 anchor 信号 / OnAnchor 下标仍对应原来的锚点位置
	// （例如 [150, NaN, 320] 的下标 2 仍是最高的 320，不会错落到 0 档）。
	anchors := make([]float32, len(cfg.anchors))
	lastValid := -1
	anyValid := false
	for i, a := range cfg.anchors {
		if !finiteFloat32(a) {
			if lastValid >= 0 {
				anchors[i] = anchors[lastValid]
			}
			continue
		}
		if a < 0 {
			a = 0
		}
		anchors[i] = a
		lastValid = i
		anyValid = true
	}
	if !anyValid {
		anchors = []float32{120, 300}
	} else {
		// 前导无效项：用其后最近的有效锚点填充。
		lead := 0
		for lead < len(anchors) && !finiteFloat32(cfg.anchors[lead]) {
			lead++
		}
		if lead > 0 && lead < len(anchors) {
			for i := 0; i < lead; i++ {
				anchors[i] = anchors[lead]
			}
		}
	}
	sort.Slice(anchors, func(i, j int) bool { return anchors[i] < anchors[j] })
	cfg.inertiaFactor = finiteOr(cfg.inertiaFactor, 50)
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
		idx = clampInt(idx, 0, len(anchors)-1)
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
			lastH = finiteOr(curHeight.Peek(), baseH)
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
			if !finiteFloat32(hNow) {
				hNow = finiteOr(lastH, baseH)
			}
			if dt := t - startT; dt > 0 {
				v := (hNow - lastH) / dt // DIP/毫秒
				lastH = hNow
				startT = t
				velocity = finiteOr(velocity*0.5+v*0.5, 0)
			}
			curHeight.Jump(hNow)
		case ui.PointerRelease, ui.PointerCancel:
			if !dragging {
				return
			}
			dragging = false
			target := finiteOr(curHeight.Peek(), anchorHeight(anchor.Get()))
			if ev.Kind == ui.PointerRelease {
				// 速度×惯性系数（antd inertiaFactor 默认 50）预测落点。
				if pred := target + velocity*cfg.inertiaFactor; finiteFloat32(pred) {
					target = pred
				}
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
				if !finiteFloat32(h) || h <= 0 {
					return anchorHeight(anchor.Get())
				}
				v := finiteOr(curHeight.Get(), anchorHeight(anchor.Get()))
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
