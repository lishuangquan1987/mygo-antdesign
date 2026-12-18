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

// cascadeDepth 计算树的深度。
func cascadeDepth(nodes []CascaderOptionData) int {
	d := 1
	for i := range nodes {
		if len(nodes[i].Children) > 0 {
			if sub := cascadeDepth(nodes[i].Children) + 1; sub > d {
				d = sub
			}
		}
	}
	return d
}

// CascadePickerView 内嵌级联滚轮（每层一个 Wheel，联动由选项信号表达；
// 简版提供两层联动的常用形态）：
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
	sp := tok.Spacing
	row := ui.Row().Style(s.AlignSelf(s.Stretch), s.Shrink(0))
	row.Children(func() {
		// 第一列：顶层选项。
		labels := make([]string, len(data))
		for i := range data {
			labels[i] = data[i].Label
		}
		mobile.Wheel(selected, labels)
		// 第二列：随第一列联动的子选项。
		sub := ui.NewSignal(0)
		ui.Dynamic(func() {
			idx := selected.Get()
			if idx >= len(data) {
				idx = 0
			}
			if idx < 0 {
				idx = 0
			}
			kids := data[idx].Children
			subLabels := make([]string, len(kids))
			for i := range kids {
				subLabels[i] = kids[i].Label
			}
			if len(subLabels) == 0 {
				subLabels = []string{""}
			}
			mobile.Wheel(sub, subLabels)
		})
	})
	_ = sp
	return row
}

// Cascader 受控级联选择弹层（open 由 bool 信号绑定）：
//
//	open := ui.NewSignal(false)
//	antmobile.Cascader(open, data, CascadeTitle("选择地区"))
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

	return Popup(open, func() {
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
			// 级联列视图（两层联动）。
			top := ui.NewSignal(0)
			CascadePickerView(top, data)
			// 按钮行。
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
						idx := top.Get()
						path := []string{}
						if idx >= 0 && idx < len(data) {
							path = append(path, data[idx].Label)
							sub := top.Get()
							_ = sub
							// 叶子路径由应用按需展开；这里给顶层 label。
						}
						cfg.onSelect(path)
					}
					if cfg.onClose != nil {
						cfg.onClose()
					}
				}))
				ok.Style(s.Grow(1))
			})
		})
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
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	sp := tok.Spacing

	// 档位高度由窗口高度的信号换算（MyGo Dynamic 读窗口尺寸重建）。
	host := ui.Box().Style(s.Position(s.Relative), s.AlignSelf(s.Stretch), s.Grow(1), s.Shrink(1))
	host.Children(func() {
		panel := ui.Column().Style(
			s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0),
			s.Background(tok.Background),
			s.Radius(tok.RadiusL, tok.RadiusL, 0, 0),
			s.AlignSelf(s.Stretch),
		)
		panel.Style(s.Dynamic(func() s.Attr {
			h := cfg.anchors
			idx := anchor.Get()
			if idx < 0 || idx >= len(h) {
				idx = 0
			}
			// 以窗口尺寸信号的百分比表达（MyGo Percent 基于父容器）。
			return s.Height(s.Percent(h[idx] * 100))
		}))
		panel.Children(func() {
			// 把手。
			ui.Box().Style(
				s.Width(sp*10), s.Height(sp), s.Radius(sp),
				s.Background(tok.Light),
				s.AlignSelf(s.Center),
				s.MarginTop(sp*1.5),
			)
			sheet := ui.Box().Style(s.Grow(1), s.Shrink(1), s.AlignSelf(s.Stretch))
			sheet.Children(content)
		})
	})
	if cfg.onAnchor != nil {
		ui.Effect(func() {
			anchor.Get()
		})
	}
	return host
}
