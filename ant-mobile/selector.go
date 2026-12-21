package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CheckList（antd-mobile v5.43.0 CheckList 换肤，docs/design/16 §6.5）。
//
// 视觉规格（check-list.css + list.css）：复用 List 行结构（左 12px、content
// 右 12px、main 上下 12px、行间 1px 线、默认 body 上下 1px 边）；选中行
// extra 位置显示 18px 主色 CheckOutline（行文字不变色）；禁用仅内容 40%；
// 可点击行按压底色 Border。

// CheckListOption 定制复选列表。
type CheckListOption func(*checkListConfig)

type checkListConfig struct {
	multiple bool
	disabled []bool
	onChange func(index int)
	header   string
}

// CheckListMultiple 多选模式（antd-mobile CheckList multiple；默认关闭＝
// 单选，一次只保留一个选中项）。
func CheckListMultiple(b bool) CheckListOption { return func(c *checkListConfig) { c.multiple = b } }

// CheckListSingle 单选模式。antd-mobile v5.43 的 CheckList 默认就是单选
// （multiple=false），新代码无需调用；保留此选项兼容 v2 早期 API：
// CheckListSingle(true) 等同默认，CheckListSingle(false) 等同
// CheckListMultiple(true)。
func CheckListSingle(b bool) CheckListOption { return func(c *checkListConfig) { c.multiple = !b } }

// CheckListDisabled 逐项禁用。
func CheckListDisabled(disabled []bool) CheckListOption {
	return func(c *checkListConfig) { c.disabled = disabled }
}

// CheckListOnChange 选中变化回调（参数为索引）。
func CheckListOnChange(fn func(index int)) CheckListOption {
	return func(c *checkListConfig) { c.onChange = fn }
}

// CheckListHeader 列表头文案。
func CheckListHeader(text string) CheckListOption {
	return func(c *checkListConfig) { c.header = text }
}

// CheckList 受控复选列表（选中集合由 ui.Set 绑定）。对齐 antd-mobile v5.43：
// 默认单选（multiple=false，一次只保留一个选中项，再次点击已选项取消）；
// 多选传 CheckListMultiple(true)：
//
//	sel := ui.NewSet[int]()
//	antmobile.CheckList(sel, []string{"选项甲", "选项乙"})
func CheckList(sel *ui.Set[int], items []string, opts ...CheckListOption) ui.Element {
	if sel == nil {
		panic("antmobile.CheckList: sel signal must not be nil (ui.Set)")
	}
	cfg := checkListConfig{}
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
	font18 := tok.FontSize10

	root := ui.Column().Style(s.AlignSelf(s.Stretch))
	root.Children(func() {
		if cfg.header != "" {
			ui.Text(cfg.header).Style(
				s.TextColor(tok.Weak),
				s.FontSize(tok.FontSize7),
				s.Padding(dip8, dip12),
				s.AlignSelf(s.Stretch),
			)
		}
		body := ui.Column().Style(
			s.Background(tok.Background),
			s.Overflow(s.Clip),
			s.BorderWidth(1, 0, 1, 0),
			s.BorderColor(tok.Border),
			s.AlignSelf(s.Stretch),
		)
		body.Children(func() {
			for i := range items {
				idx := i
				disabled := idx < len(cfg.disabled) && cfg.disabled[idx]
				row := ui.Box().Style(
					s.PaddingStart(dip12),
					s.Background(tok.Background),
					s.LineHeight(1.5),
					s.Position(s.Relative),
					s.AlignSelf(s.Stretch),
				)
				row.Focusable().Role(ui.RoleCheckBox).Checked(func() bool { return sel.Has(idx) })
				row.Children(func() {
					content := ui.Row().Style(
						s.Align(s.Center),
						s.PaddingEnd(dip12),
						s.BorderColor(tok.Border),
					)
					if idx > 0 {
						content.Style(s.BorderWidth(1, 0, 0, 0))
					}
					content.Children(func() {
						// antd CheckList：主区 + 右侧 extra（始终占 12px 左间距，
						// 选中时显示 18px 主色对勾）；禁用只淡化 content 的直接子项。
						main := ui.Row().Style(s.Grow(1), s.Shrink(1), s.Padding(dip12, 0))
						if disabled {
							main.Style(s.Opacity(0.4))
						}
						main.Children(func() {
							ui.Text(items[idx]).Style(
								s.TextColor(tok.Text),
								s.FontSize(tok.FontSize9),
								s.SingleLine(true),
							)
						})
						extra := ui.Row().Style(
							s.Shrink(0),
							s.PaddingStart(dip12),
							s.Align(s.Center),
						)
						if disabled {
							extra.Style(s.Opacity(0.4))
						}
						extra.Children(func() {
							ui.Dynamic(func() {
								if sel.Has(idx) {
									Icon(IconCheckOutline, IconColor(tok.Primary), IconSizeDIP(font18))
								}
							})
						})
					})
					if !disabled {
						row.Style(s.Pressed(
							s.Background(tok.Border),
							s.BorderWidth(0, 0, 1, 0),
							s.BorderColor(tok.Border),
						))
					}
				})
				row.Disabled(disabled).DimDisabled(false)
				if !disabled {
					toggle := func() {
						active := sel.Has(idx)
						if !cfg.multiple {
							// 单选（antd-mobile 默认）：只保留当前项，再点已选中的取消。
							for _, k := range sel.Keys() {
								sel.Delete(k)
							}
							if !active {
								sel.Add(idx)
							}
						} else if active {
							sel.Delete(idx)
						} else {
							sel.Add(idx)
						}
						if cfg.onChange != nil {
							cfg.onChange(idx)
						}
					}
					row.OnClick(toggle)
					row.OnKey(func(k ui.KeyEvent) bool {
						if k.Key != ui.KeyEnter && k.Key != ui.KeySpace {
							return false
						}
						toggle()
						return true
					})
				}
			}
		})
	})
	return root
}

// SelectorOption 定制选择卡片组。
type SelectorOption func(*selectorConfig)

type selectorConfig struct {
	multiple bool
	columns  int
	onChange func(index int)
	disabled []bool
}

// SelectorMultiple 多选模式。SelectorMulti 默认已开启多选；仅在需要把
// SelectorMulti 显式降为单选时传 SelectorMultiple(false)。
func SelectorMultiple(b bool) SelectorOption { return func(c *selectorConfig) { c.multiple = b } }

// SelectorColumns 列数（>0 时按等宽网格排列，列间距 8px；未设置时按
// antd-mobile 默认的横向流式换行排列，间距 12px）。
func SelectorColumns(n int) SelectorOption { return func(c *selectorConfig) { c.columns = n } }

// SelectorOnChange 选中变化回调：换到新索引时传新索引；单选态取消选中时
// 传 -1。SelectorMulti 的多选模式传入被切换项的索引（选中与取消均是该项）。
func SelectorOnChange(fn func(index int)) SelectorOption {
	return func(c *selectorConfig) { c.onChange = fn }
}

// SelectorDisabled 逐项禁用。
func SelectorDisabled(disabled []bool) SelectorOption {
	return func(c *selectorConfig) { c.disabled = disabled }
}

// Selector 受控单选选择器（antd-mobile Selector 形态：FillContent 小卡片
// padding 8px 16px、圆角 2px、字号 15px；选中 Wathet 底 + 主色字 + 右下角
// 20×16 主色勾选三角；默认横向流式换行间距 12px，SelectorColumns 指定列数
// 时按 8px 间距等宽网格；再次点击当前项取消选中，信号置 -1）：
//
//	cur := ui.NewSignal(0)
//	antmobile.Selector(cur, []string{"选项甲", "选项乙", "选项丙"})
func Selector(selected *ui.Signal[int], items []string, opts ...SelectorOption) ui.Element {
	if selected == nil {
		panic("antmobile.Selector: selected must not be nil")
	}
	return selectorOf(selected, nil, items, opts)
}

// SelectorMulti 受控多选选择器（选中集合由 ui.Set 绑定；默认多选，可叠加
// SelectorMultiple(false) 改为单选）。
func SelectorMulti(selected *ui.Set[int], items []string, opts ...SelectorOption) ui.Element {
	if selected == nil {
		panic("antmobile.Selector: selected must not be nil")
	}
	all := append([]SelectorOption{SelectorMultiple(true)}, opts...)
	return selectorOf(nil, selected, items, all)
}

func selectorOf(sig *ui.Signal[int], set *ui.Set[int], items []string, opts []SelectorOption) ui.Element {
	cfg := selectorConfig{}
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
	isActive := func(idx int) bool {
		if sig != nil {
			return sig.Get() == idx
		}
		return set.Has(idx)
	}
	click := func(idx int) {
		if sig != nil {
			if sig.Get() == idx {
				sig.Set(-1)
				if cfg.onChange != nil {
					cfg.onChange(-1)
				}
				return
			}
			sig.Set(idx)
			if cfg.onChange != nil {
				cfg.onChange(idx)
			}
			return
		}
		if cfg.multiple {
			if set.Has(idx) {
				set.Delete(idx)
			} else {
				set.Add(idx)
			}
			if cfg.onChange != nil {
				cfg.onChange(idx)
			}
			return
		}
		// 单选态：已有选中时再点它表示取消；否则清掉旧的并选中新项。
		if set.Has(idx) {
			for _, k := range set.Keys() {
				set.Delete(k)
			}
			if cfg.onChange != nil {
				cfg.onChange(-1)
			}
			return
		}
		for _, k := range set.Keys() {
			set.Delete(k)
		}
		set.Add(idx)
		if cfg.onChange != nil {
			cfg.onChange(idx)
		}
	}
	makeItem := func(idx int, grow bool) ui.Element {
		disabled := idx < len(cfg.disabled) && cfg.disabled[idx]
		item := ui.ButtonBase().Style(
			s.Height(dip37),
			s.Padding(0, dip16),
			s.Position(s.Relative),
			s.Radius(dip2),
			s.Overflow(s.Clip),
			s.Shrink(0),
			s.Align(s.Center),
			s.Justify(s.Center),
		)
		if grow {
			item.Style(s.Grow(1), s.Shrink(1), s.Basis(0), s.MinWidth(0))
		}
		// 选择卡片的可访问语义：列表项 + 实时 selected（antd-mobile 选项卡片
		// 读作可选项而非普通按钮）；ButtonBase 的键盘 Enter/Space 激活保留。
		item.Role(ui.RoleListItem).AccessSelected(func() bool { return isActive(idx) })
		item.Style(s.Dynamic(func() s.Attr {
			if isActive(idx) {
				return s.Background(tok.Wathet)
			}
			return s.Background(tok.FillContent)
		}))
		if disabled {
			item.Style(s.Opacity(0.4))
		}
		item.Children(func() {
			ui.Text(items[idx]).Style(
				s.FontSize(tok.FontSize7),
				s.LineHeight(1.4),
				s.Dynamic(func() s.Attr {
					if isActive(idx) {
						return s.TextColor(tok.Primary)
					}
					return s.TextColor(tok.Text)
				}),
				s.SingleLine(true),
			)
		})
		// 右下角主色勾选三角 + 白色对勾（selector.css check-mark）。
		item.Draw(func(p *ui.Painter, r ui.Rect) {
			if !isActive(idx) {
				return
			}
			var tri ui.Path
			tri.MoveTo(r.X+r.W, r.Y+r.H-16)
			tri.LineTo(r.X+r.W, r.Y+r.H)
			tri.LineTo(r.X+r.W-20, r.Y+r.H)
			tri.Close()
			p.FillPath(&tri, tok.Primary)
			ox, oy := r.X+r.W-10, r.Y+r.H-8
			var mark ui.Path
			mark.MoveTo(ox+7.2, oy+0.8)
			mark.LineTo(ox+2.8, oy+5.15)
			mark.LineTo(ox+1.05, oy+3.40)
			mark.Cap(ui.RoundCap)
			mark.Join(ui.RoundJoin)
			p.StrokePath(&mark, 1.38, tok.TextLightSolid)
		})
		ui.Effect(func() {
			isActive(idx)
			item.Repaint()
		})
		item.Disabled(disabled).DimDisabled(false)
		if !disabled {
			item.OnClick(func() { click(idx) })
		}
		return item
	}

	var root ui.Element
	if cfg.columns > 0 {
		// Grid 模式：列间距 / 行间距 8px、等宽列、行内等高。
		root = ui.Column().Style(
			s.AlignSelf(s.Stretch),
			s.Overflow(s.Clip),
			s.LineHeight(1.4),
			s.Gap(dip8),
		)
		root.Role(ui.RoleList)
		root.Children(func() {
			for start := 0; start < len(items); start += cfg.columns {
				end := start + cfg.columns
				if end > len(items) {
					end = len(items)
				}
				row := ui.Row().Style(
					s.AlignSelf(s.Stretch),
					s.Align(s.Stretch),
					s.Gap(dip8),
				)
				row.Children(func() {
					for idx := start; idx < end; idx++ {
						makeItem(idx, true)
					}
					// CSS Grid 的列宽固定为 1/列数：末行不满时用占位项补齐，
					// 避免 flex 把末行剩余项拉宽。
					for i := end - start; i < cfg.columns; i++ {
						ui.Box().Style(s.Grow(1), s.Shrink(1), s.Basis(0), s.MinWidth(0))
					}
				})
			}
		})
	} else {
		// Space 模式：横向流式换行，间距 12px。
		root = ui.Row().Style(
			s.AlignSelf(s.Stretch),
			s.Overflow(s.Clip),
			s.LineHeight(1.4),
			s.Gap(dip12),
			s.Wrap(true),
			s.Align(s.Start),
		)
		root.Role(ui.RoleList)
		root.Children(func() {
			for idx := range items {
				makeItem(idx, false)
			}
		})
	}
	return root
}
