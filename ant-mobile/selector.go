package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CheckList / Selector（antd-mobile v5.43.0 自建，docs/design/16 §6.5）。
//
// CheckList：List 行形态的多选列表（选中行 extra 显示主色对勾；
// activeMode 单选）。Selector：卡片式可选项（圆角卡片、选中主色描边）。

// CheckListOption 定制复选列表。
type CheckListOption func(*checkListConfig)

type checkListConfig struct {
	single   bool
	disabled []bool
	onChange func(index int)
	header   string
}

// CheckListSingle 单选模式（选中即唯一）。
func CheckListSingle(b bool) CheckListOption { return func(c *checkListConfig) { c.single = b } }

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

// CheckList 受控复选列表（选中集合由 ui.Set 绑定）：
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
	sp := tok.Spacing
	font18 := tok.FontSize(10)

	root := ui.Column().Style(
		s.AlignSelf(s.Stretch),
		s.Background(tok.Background),
		s.BorderWidth(1), s.BorderColor(tok.Border),
	)
	root.Children(func() {
		if cfg.header != "" {
			ui.Text(cfg.header).Style(
				s.TextColor(tok.Weak),
				s.FontSize(tok.FontSize(7)),
				s.Padding(sp*2, sp*3),
				s.AlignSelf(s.Start),
			)
		}
		for i := range items {
			idx := i
			disabled := idx < len(cfg.disabled) && cfg.disabled[idx]
			row := ui.Row().Style(
				s.Padding(sp*3, sp*3),
				s.Align(s.Center),
				s.AlignSelf(s.Stretch),
				s.Background(tok.Background),
			)
			if idx > 0 {
				row.Style(s.BorderWidth(1, 0, 0, 0), s.BorderColor(tok.Border))
			}
			row.Children(func() {
				ui.Text(items[i]).Style(
					s.TextColor(tok.Text),
					s.FontSize(tok.FontSize(9)),
					s.Grow(1), s.Shrink(1),
					s.SingleLine(true),
				)
				// 选中标记：extra 位置的主色对勾（check-list.less extra 18px）。
				ui.Dynamic(func() {
					if sel.Has(idx) {
						Icon(IconCheckOutline, IconColor(tok.Primary), IconSizeDIP(font18))
					}
				})
			})
			row.Disabled(disabled).DimDisabled(false)
			if disabled {
				row.Style(s.Opacity(0.4))
			} else {
				row.OnClick(func() {
					if cfg.single {
						// 单选：只保留当前项（再点已选中的取消）。
						if sel.Has(idx) && sel.Len() == 1 {
							sel.Delete(idx)
						} else {
							for _, k := range sel.Keys() {
								sel.Delete(k)
							}
							sel.Add(idx)
						}
					} else {
						sel.Toggle(idx)
					}
					if cfg.onChange != nil {
						cfg.onChange(idx)
					}
				})
			}
		}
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

// SelectorMultiple 多选（配合 ui.Set；默认单选配合 ui.Signal）。
func SelectorMultiple(b bool) SelectorOption { return func(c *selectorConfig) { c.multiple = b } }

// SelectorColumns 列数（默认 1，1–5）。
func SelectorColumns(n int) SelectorOption { return func(c *selectorConfig) { c.columns = n } }

// SelectorOnChange 选中变化回调。
func SelectorOnChange(fn func(index int)) SelectorOption {
	return func(c *selectorConfig) { c.onChange = fn }
}

// SelectorDisabled 逐项禁用。
func SelectorDisabled(disabled []bool) SelectorOption {
	return func(c *selectorConfig) { c.disabled = disabled }
}

// selectorColumns 默认列数。
const selectorColumns = 1

// Selector 受控选择卡片组（单选：选中索引信号；多选：ui.Set）：
//
//	cur := ui.NewSignal(0)
//	antmobile.Selector(cur, []string{"选项甲", "选项乙", "选项丙"})
func Selector(selected *ui.Signal[int], items []string, opts ...SelectorOption) ui.Element {
	if selected == nil {
		panic("antmobile.Selector: selected signal must not be nil")
	}
	cfg := selectorConfig{columns: selectorColumns}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	if cfg.columns < 1 {
		cfg.columns = 1
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	sp := tok.Spacing

	root := ui.Column().Style(s.Gap(sp*1.5), s.AlignSelf(s.Stretch))
	root.Children(func() {
		for i := range items {
			idx := i
			disabled := idx < len(cfg.disabled) && cfg.disabled[idx]
			card := ui.ButtonBase().Style(
				s.Padding(sp*3, sp*3),
				s.Radius(tok.RadiusM),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.AlignSelf(s.Stretch),
			)
			card.Style(s.Dynamic(func() s.Attr {
				if selected.Get() == idx {
					return s.Of(
						s.Background(tok.Wathet),
						s.BorderWidth(1), s.BorderColor(tok.Primary),
					)
				}
				return s.Of(
					s.Background(tok.Box),
					s.BorderWidth(1), s.BorderColor(tok.Border),
				)
			}))
			card.Children(func() {
				row := ui.Row().Style(s.Gap(sp), s.Align(s.Center), s.Justify(s.Center))
				row.Children(func() {
					ui.Text(items[i]).Style(
						s.TextColor(tok.Text),
						s.FontSize(tok.FontSizeMain),
						s.SingleLine(true),
					)
					ui.Dynamic(func() {
						if selected.Get() == idx {
							Icon(IconCheckOutline, IconColor(tok.Primary), IconSizeDIP(tok.FontSizeMain))
						}
					})
				})
			})
			if disabled {
				card.Disabled(true).DimDisabled(false)
				card.Style(s.Opacity(0.4))
			} else {
				card.OnClick(func() {
					selected.Set(idx)
					if cfg.onChange != nil {
						cfg.onChange(idx)
					}
				})
			}
		}
	})
	return root
}
