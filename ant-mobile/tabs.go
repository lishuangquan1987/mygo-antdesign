package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Tabs（antd-mobile v5.43.0 Tabs 自建，docs/design/16 §6.3）。
//
// 视觉规格（tabs.less）：header 下 1px 描边；页签文字 17px、上下 8/10px、
// 左右 12px；选中主色 + 底部 2px 主色指示条（圆角同高）；禁用 50% 透明度；
// 内容区 padding 12px。可横滑页签（ScrollView）。
//
// 与 ui.Tabs / ant.Tabs 语义不同：antd-mobile 的指示条是底部细线、
// 内容面板可组合（Tabs 只渲染页签行，内容由应用配 PageView）。

// TabsOption 定制页签。
type TabsOption func(*tabsConfig)

type tabsConfig struct {
	disabled       []bool
	onChange       func(index int)
	contentPadding bool
}

// TabsDisabled 逐项禁用（长度不足时按 false）。
func TabsDisabled(disabled []bool) TabsOption { return func(c *tabsConfig) { c.disabled = disabled } }

// TabsOnChange 选中变化回调（参数为索引）。
func TabsOnChange(fn func(index int)) TabsOption { return func(c *tabsConfig) { c.onChange = fn } }

// TabsContentPadding 内容区带 12px 内边距（默认带；与 PageView 组合时可关）。
func TabsContentPadding(b bool) TabsOption { return func(c *tabsConfig) { c.contentPadding = b } }

// Tabs 受控页签（选中索引由信号绑定；条目切片驱动）：
//
//	cur := ui.NewSignal(0)
//	antmobile.Tabs(cur, []string{"首页", "订单", "我的"},
//	    antmobile.TabsOnChange(func(i int) {}))
func Tabs(selected *ui.Signal[int], items []string, opts ...TabsOption) ui.Element {
	if selected == nil {
		panic("antmobile.Tabs: selected signal must not be nil")
	}
	cfg := tabsConfig{contentPadding: true}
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
	font17 := tok.FontSize(9)
	const (
		lineH  = float32(2) // active-line-height: 2px（组件基准）
		padX   = float32(12)
		padTop = float32(8)
		padBot = float32(10)
	)

	root := ui.Column().Style(s.AlignSelf(s.Stretch))
	root.Children(func() {
		ui.Dynamic(func() {
			header := ui.Column().Style(
				s.AlignSelf(s.Stretch),
				s.BorderWidth(0, 0, 1, 0), s.BorderColor(tok.Border),
			)
			header.Children(func() {
				// 页签行：MyGo 的 Row 超宽时由父容器裁剪（滚动页签随内容
				// 自然出现横向滚动条；antd-mobile 的 overflow-x scroll 同义）。
				row := ui.Row().Style(s.Align(s.Center), s.AlignSelf(s.Stretch))
				row.Children(func() {
					for i, label := range items {
						idx := i
						disabled := idx < len(cfg.disabled) && cfg.disabled[idx]
						tab := ui.ButtonBase().Style(
							s.Direction(s.Vertical),
							s.Padding(padTop, padX, padBot, padX),
							s.Background(s.Transparent),
							s.Shrink(0),
						)
						tab.Style(s.Dynamic(func() s.Attr {
							if selected.Get() == idx {
								return s.TextColor(tok.Primary)
							}
							return s.TextColor(tok.Text)
						}))
						tab.Children(func() {
							// 选中主色 / 未选正文色随信号刷新（Text 不继承
							// 容器文字色，动态色放在 Text 自身的 Style 上）。
							ui.Text(label).Style(
								s.Dynamic(func() s.Attr {
									if disabled {
										return s.TextColor(tok.Weak)
									}
									if selected.Get() == idx {
										return s.TextColor(tok.Primary)
									}
									return s.TextColor(tok.Text)
								}),
								s.FontSize(font17),
								s.SingleLine(true),
							)
							// 指示条：选中项底部 2px 主色线。
							ui.Dynamic(func() {
								if selected.Get() == idx {
									ui.Box().Style(
										s.Height(lineH),
										s.Radius(lineH),
										s.Background(tok.Primary),
										s.AlignSelf(s.Stretch),
										s.MarginTop(sp),
									)
								}
							})
						})
						if disabled {
							tab.Disabled(true).DimDisabled(false)
							tab.Style(s.Opacity(0.5))
						} else {
							tab.OnClick(func() {
								selected.Set(idx)
								if cfg.onChange != nil {
									cfg.onChange(idx)
								}
							})
						}
					}
				})
			})
			if cfg.contentPadding {
				ui.Box().Style(s.Height(sp * 3))
			}
		})
	})
	return root
}

// CapsuleTabsOption 定制胶囊页签。
type CapsuleTabsOption func(*capsuleConfig)

type capsuleConfig struct {
	onChange func(index int)
}

// CapsuleTabsOnChange 选中变化回调。
func CapsuleTabsOnChange(fn func(index int)) CapsuleTabsOption {
	return func(c *capsuleConfig) { c.onChange = fn }
}

// CapsuleTabs 受控胶囊页签（灰底容器内滚动页签、选中白底圆角块）：
//
//	cur := ui.NewSignal(0)
//	antmobile.CapsuleTabs(cur, []string{"选项一", "选项二"})
func CapsuleTabs(selected *ui.Signal[int], items []string, opts ...CapsuleTabsOption) ui.Element {
	if selected == nil {
		panic("antmobile.CapsuleTabs: selected signal must not be nil")
	}
	cfg := capsuleConfig{}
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

	root := ui.Row().Style(
		s.Gap(sp),
		s.Background(tok.FillContent),
		s.Radius(tok.RadiusS),
		s.Padding(sp*0.5),
		s.AlignSelf(s.Start),
		s.Shrink(1),
	)
	root.Children(func() {
		for i, label := range items {
			idx := i
			btn := ui.ButtonBase().Style(
				s.Padding(sp*1.5, sp*3),
				s.Radius(tok.RadiusS),
				s.Shrink(0),
			)
			// 选中底色随信号刷新；文字色在 Text 上随信号（Text 不继承容器文字色）。
			btn.Style(s.Dynamic(func() s.Attr {
				if selected.Get() == idx {
					return s.Background(tok.Background)
				}
				return s.Background(s.Transparent)
			}))
			btn.Children(func() {
				ui.Text(label).Style(
					s.Dynamic(func() s.Attr {
						if selected.Get() == idx {
							return s.TextColor(tok.Text)
						}
						return s.TextColor(tok.TextSecondary)
					}),
					s.FontSize(tok.FontSizeMain),
					s.SingleLine(true),
				)
			})
			btn.OnClick(func() {
				selected.Set(idx)
				if cfg.onChange != nil {
					cfg.onChange(idx)
				}
			})
		}
	})
	return root
}
