package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mobile "github.com/egoist/mygo/ui/mobile"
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
	// Children 子级（nil = 叶子）。
	Children []CascaderOptionData
}

// CascadeOption 定制级联选择器。
type CascadeOption func(*cascadeConfig)

type cascadeConfig struct {
	onSelect func(path []string)
	onClose  func()
	title    string
}

// CascadeOnSelect 确定回调（参数为各层 label 路径）。
func CascadeOnSelect(fn func(path []string)) CascadeOption {
	return func(c *cascadeConfig) { c.onSelect = fn }
}

// CascadeOnClose 关闭回调。
func CascadeOnClose(fn func()) CascadeOption { return func(c *cascadeConfig) { c.onClose = fn } }

// CascadeTitle 弹层标题。
func CascadeTitle(text string) CascadeOption { return func(c *cascadeConfig) { c.title = text } }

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
func cascadeColumns(data []CascaderOptionData, sigs []*ui.Signal[int], tok *MobileToken, sp float32) ui.Element {
	row := ui.Row().Style(s.AlignSelf(s.Stretch), s.Shrink(0))
	row.Children(func() {
		for level := range sigs {
			lvl := level
			cell := ui.Box().Style(s.Grow(1), s.Shrink(1), s.AlignSelf(s.Stretch))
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
					mobile.Wheel(sigs[lvl], labels)
				})
			})
			// 中间选中行的上下分割线（与 PickerView 同一选中标记）。
			cell.DrawOver(func(p *ui.Painter, r ui.Rect) {
				band := r.H / 5
				if band <= 0 {
					return
				}
				y := r.Y + band*2
				p.Fill(ui.Rect{X: r.X + sp, Y: y, W: r.W - sp*2, H: 1}, tok.Border, 0)
				p.Fill(ui.Rect{X: r.X + sp, Y: y + band, W: r.W - sp*2, H: 1}, tok.Border, 0)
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
	if selected == nil {
		panic("antmobile.CascadePickerView: selected signal must not be nil")
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	return cascadeColumns(data, cascadeSignals(selected, data), tok, tok.Spacing)
}

// CascaderView 内嵌级联滚轮（CascadePickerView 的别名，与 antd-mobile 命名一致）。
func CascaderView(selected *ui.Signal[int], data []CascaderOptionData) ui.Element {
	if selected == nil {
		panic("antmobile.CascaderView: selected signal must not be nil")
	}
	return CascadePickerView(selected, data)
}

// cascadePopup 弹层主体：标题 + 级联列 + 取消/确定按钮行。
func cascadePopup(data []CascaderOptionData, sigs []*ui.Signal[int], cfg cascadeConfig, tok *MobileToken, sp float32) ui.Element {
	col := ui.Column().Style(s.AlignSelf(s.Stretch))
	col.Children(func() {
		if cfg.title != "" {
			ui.Text(cfg.title).Style(
				s.TextColor(tok.Text),
				s.FontSize(tok.FontSize(10)),
				s.FontWeight(600),
				s.Padding(sp*3),
				s.AlignSelf(s.Center),
			)
		}
		cascadeColumns(data, sigs, tok, sp)
		btnRow := ui.Row().Style(s.Padding(sp*3), s.Gap(sp*3), s.AlignSelf(s.Stretch))
		btnRow.Children(func() {
			cancel := Button(loc().Cancel, ButtonFill(FillNone), ButtonSize(SizeLarge), ButtonBlock(), ButtonOnClick(func() {
				if cfg.onClose != nil {
					cfg.onClose()
				}
			}))
			cancel.Style(s.Grow(1))
			ok := Button(loc().ConfirmPicker, ButtonColor(ColorPrimary), ButtonSize(SizeLarge), ButtonBlock(), ButtonOnClick(func() {
				if cfg.onSelect != nil {
					cfg.onSelect(cascadePath(data, sigs))
				}
				if cfg.onClose != nil {
					cfg.onClose()
				}
			}))
			ok.Style(s.Grow(1))
		})
	})
	return col
}

// Cascader 受控级联选择弹层（open 由 bool 信号绑定；内部各层选中索引由
// 控件持有，确定时回调完整 label 路径）：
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
	sp := tok.Spacing
	sigs := cascadeSignals(ui.NewSignal(0), data)
	return Popup(open, func() {
		cascadePopup(data, sigs, cfg, tok, sp)
	}, PopupPositionOf(PopupBottom))
}

// CascadePicker 受控级联选择弹层（选中索引由 selected 绑定第一列，其余
// 列内部持有；与 Cascader 的差别是值由信号持有）：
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
	sp := tok.Spacing
	sigs := cascadeSignals(selected, data)
	return Popup(open, func() {
		cascadePopup(data, sigs, cfg, tok, sp)
	}, PopupPositionOf(PopupBottom))
}

// FloatingPanelOption 定制浮动面板。
type FloatingPanelOption func(*panelConfig)

type panelConfig struct {
	anchors  []float32 // detents（窗口高度比例）
	onAnchor func(index int)
}

// FloatingPanelAnchers 锚点（窗口高度比例，如 0.3/0.6）。
func FloatingPanelAnchers(a []float32) FloatingPanelOption {
	return func(c *panelConfig) { c.anchors = a }
}

// FloatingPanelOnAnchor 停靠回调。
func FloatingPanelOnAnchor(fn func(index int)) FloatingPanelOption {
	return func(c *panelConfig) { c.onAnchor = fn }
}

// FloatingPanel 受控浮动面板（展开高度档位由信号绑定；拖拽手势走真机测试，
// 信号驱动的档位切换立即可用）：
//
//	anchor := ui.NewSignal(0)
//	antmobile.FloatingPanel(anchor, func() { /* 内容 */ },
//	    antmobile.FloatingPanelAnchers([]float32{0.3, 0.6}))
func FloatingPanel(anchor *ui.Signal[int], content func(), opts ...FloatingPanelOption) ui.Element {
	if anchor == nil {
		panic("antmobile.FloatingPanel: anchor signal must not be nil")
	}
	cfg := panelConfig{anchors: []float32{0.3, 0.6}}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	if len(cfg.anchors) == 0 {
		cfg.anchors = []float32{0.3, 0.6}
	}
	anchors := cfg.anchors
	pickAnchor := func(v float32) int {
		best := 0
		for i := range anchors {
			if absf(anchors[i]-v) < absf(anchors[best]-v) {
				best = i
			}
		}
		return best
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	sp := tok.Spacing

	// 拖拽状态：面板高度按宿主高度的百分比表达（anchor 档位 + 拖拽增量）；
	// 松手吸附到最近档位并回写 anchor 信号。
	dragging := ui.NewSignal(false)
	dragPct := ui.NewSignal(float32(0))
	var startY, basePct float32

	host := ui.Box().Style(s.Position(s.Relative), s.AlignSelf(s.Stretch), s.Grow(1), s.Shrink(1))
	onPtr := func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			idx := anchor.Get()
			if idx < 0 || idx >= len(anchors) {
				idx = 0
			}
			basePct = anchors[idx] * 100
			startY = ev.Window.Y
			dragging.Set(true)
		case ui.PointerMove:
			if !dragging.Peek() {
				return
			}
			h := host.Bounds().H
			if h <= 0 {
				return
			}
			pct := basePct - (ev.Window.Y-startY)/h*100
			if pct < 0 {
				pct = 0
			}
			if pct > 100 {
				pct = 100
			}
			dragPct.Set(pct - basePct)
		case ui.PointerRelease, ui.PointerCancel:
			if !dragging.Peek() {
				return
			}
			pct := basePct
			if ev.Kind == ui.PointerRelease {
				pct += dragPct.Peek()
			}
			idx := pickAnchor(pct / 100)
			dragging.Set(false)
			dragPct.Set(0)
			anchor.Set(idx)
			if cfg.onAnchor != nil {
				cfg.onAnchor(idx)
			}
		}
	}

	host.Children(func() {
		panel := ui.Column().Style(
			s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0),
			s.Background(tok.Background),
			s.Radius(tok.RadiusL, tok.RadiusL, 0, 0),
			s.AlignSelf(s.Stretch),
		)
		panel.Style(s.Dynamic(func() s.Attr {
			idx := anchor.Get()
			if idx < 0 || idx >= len(anchors) {
				idx = 0
			}
			pct := anchors[idx] * 100
			if dragging.Get() {
				pct += dragPct.Get()
			}
			return s.Height(s.Percent(pct))
		}))
		panel.Children(func() {
			// 把手行：可上下拖拽切换档位。
			handle := ui.Row().Style(
				s.AlignSelf(s.Stretch),
				s.Justify(s.Center),
				s.Padding(sp*1.5),
				s.Shrink(0),
			)
			handle.DragAxis(s.Vertical).OnPointer(onPtr)
			handle.Children(func() {
				ui.Box().Style(
					s.Width(sp*10), s.Height(sp), s.Radius(sp),
					s.Background(tok.Light),
				)
			})
			sheet := ui.Box().Style(s.Grow(1), s.Shrink(1), s.AlignSelf(s.Stretch))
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
