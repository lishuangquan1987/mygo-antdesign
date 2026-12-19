package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PasscodeInput / JumboTabs / SideBar / Footer
// （antd-mobile v5.43.0 M2–M3，docs/design/16 §6.3 / 6.5 / 6.8）。

// PasscodeOption 定制验证码输入格。
type PasscodeOption func(*passcodeConfig)

type passcodeConfig struct {
	length   int
	password bool
	disabled bool
	onChange func()
	label    string
}

// PasscodeLength 位数（默认 6）。
func PasscodeLength(n int) PasscodeOption { return func(c *passcodeConfig) { c.length = n } }

// PasscodePassword 密码点显示（已输入格显示 •）。
func PasscodePassword(b bool) PasscodeOption { return func(c *passcodeConfig) { c.password = b } }

// PasscodeDisabled 禁用。
func PasscodeDisabled(b bool) PasscodeOption { return func(c *passcodeConfig) { c.disabled = b } }

// PasscodeOnChange 输入变化回调。
func PasscodeOnChange(fn func()) PasscodeOption { return func(c *passcodeConfig) { c.onChange = fn } }

// PasscodeAriaLabel 无障碍朗读名。
func PasscodeAriaLabel(label string) PasscodeOption {
	return func(c *passcodeConfig) { c.label = label }
}

// PasscodeInput 受控验证码输入格（值由字符串信号绑定，格式随位数）：
//
//	code := ui.NewSignal("")
//	antmobile.PasscodeInput(code, antmobile.PasscodePassword(true))
func PasscodeInput(code *ui.Signal[string], opts ...PasscodeOption) ui.Element {
	if code == nil {
		panic("antmobile.PasscodeInput: code signal must not be nil")
	}
	cfg := passcodeConfig{length: 6}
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
	const cell = float32(40) // 验证码格边长（组件基准）

	row := ui.Row().Style(
		s.Gap(sp*1.5),
		s.AlignSelf(s.Start),
		s.Shrink(0),
	)
	row.Children(func() {
		for i := 0; i < cfg.length; i++ {
			cellBox := ui.Box().Style(
				s.Width(cell), s.Height(cell),
				s.Radius(tok.RadiusS),
				s.Background(tok.Box),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Shrink(0),
			)
			cellBox.Children(func() {
				// 每格显示第 i 个字符（密码模式显示圆点），随输入信号刷新。
				ui.Text(func() string {
					rs := []rune(code.Get())
					if i >= len(rs) {
						return ""
					}
					if cfg.password {
						return "•"
					}
					return string(rs[i])
				}).Style(s.TextColor(tok.Text), s.FontSize(tok.FontSize(9)))
			})
		}
	})
	// 真实输入域：透明覆盖在格上（简化为下方透明输入，桌面/测试可用键盘）。
	field := ui.TextInput(code).
		MaxLength(cfg.length).
		Style(s.Position(s.Absolute), s.Left(-9000), s.Height(cell), s.Width(cell))
	_ = field
	if cfg.onChange != nil {
		field.OnChange(cfg.onChange)
	}
	row.Disabled(cfg.disabled).DimDisabled(false)
	if cfg.label != "" {
		row.Label(cfg.label)
	}
	return row
}

// JumboTabsOption 定制大号页签。
type JumboTabsOption func(*jumboConfig)

type jumboConfig struct {
	onChange func(index int)
}

// JumboTabsOnChange 选中变化回调。
func JumboTabsOnChange(fn func(index int)) JumboTabsOption {
	return func(c *jumboConfig) { c.onChange = fn }
}

// JumboTab 一个大号页签（标题 + 描述）。
type JumboTab struct {
	Title       string
	Description string
}

// JumboTabs 受控大号页签（选中索引由信号绑定）：
//
//	cur := ui.NewSignal(0)
//	antmobile.JumboTabs(cur, []antmobile.JumboTab{
//	    {Title: "月付", Description: "每月自动续费"},
//	})
func JumboTabs(selected *ui.Signal[int], items []JumboTab, opts ...JumboTabsOption) ui.Element {
	if selected == nil {
		panic("antmobile.JumboTabs: selected signal must not be nil")
	}
	cfg := jumboConfig{}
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

	root := ui.Row().Style(s.Gap(sp), s.Align(s.Stretch), s.AlignSelf(s.Stretch))
	root.Children(func() {
		for i := range items {
			idx := i
			card := ui.ButtonBase().Style(
				s.Grow(1), s.Shrink(1),
				s.Padding(sp*3),
				s.Radius(tok.RadiusM),
				s.Align(s.Center),
			)
			card.Style(s.Dynamic(func() s.Attr {
				if selected.Get() == idx {
					return s.Of(s.Background(tok.Wathet), s.BorderWidth(1), s.BorderColor(tok.Primary))
				}
				return s.Of(s.Background(tok.Box), s.BorderWidth(1), s.BorderColor(tok.Border))
			}))
			card.Children(func() {
				col := ui.Column().Style(s.Align(s.Center), s.Gap(sp*0.5))
				col.Children(func() {
					ui.Text(items[i].Title).Style(
						s.TextColor(tok.Text),
						s.FontSize(tok.FontSize(9)),
						s.FontWeight(600),
						s.SingleLine(true),
					)
					if items[i].Description != "" {
						ui.Text(items[i].Description).Style(
							s.TextColor(tok.Weak),
							s.FontSize(tok.FontSizeMain),
							s.SingleLine(true),
						)
					}
				})
			})
			card.OnClick(func() {
				selected.Set(idx)
				if cfg.onChange != nil {
					cfg.onChange(idx)
				}
			})
		}
	})
	return root
}

// SideBarOption 定制侧栏。
type SideBarOption func(*sidebarConfig)

type sidebarConfig struct {
	onChange func(index int)
}

// SideBarOnChange 选中变化回调。
func SideBarOnChange(fn func(index int)) SideBarOption {
	return func(c *sidebarConfig) { c.onChange = fn }
}

// SideBar 受控垂直侧栏（选中索引由信号绑定）：
//
//	cur := ui.NewSignal(0)
//	antmobile.SideBar(cur, []string{"分类一", "分类二"})
func SideBar(selected *ui.Signal[int], items []string, opts ...SideBarOption) ui.Element {
	if selected == nil {
		panic("antmobile.SideBar: selected signal must not be nil")
	}
	cfg := sidebarConfig{}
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

	col := ui.Column().Style(
		s.Background(tok.Box),
		s.AlignSelf(s.Start),
		s.Shrink(0),
	)
	col.Children(func() {
		for i, label := range items {
			idx := i
			btn := ui.ButtonBase().Style(
				s.Padding(sp*3.5, sp*4),
				s.Background(s.Transparent),
				s.AlignSelf(s.Stretch),
				s.Shrink(0),
			)
			// 选中底色随信号刷新；文字色也随信号（MyGo 的 Text 不继承容器文字色，
			// 动态色必须放在 Text 自身的 Style 上）。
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
							return s.TextColor(tok.Primary)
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
	return col
}

// FooterOption 定制页脚。
type FooterOption func(*footerConfig)

type footerConfig struct {
	links  []string
	onLink func(index int)
	label  string
}

// FooterLinks 链接文案列表。
func FooterLinks(items []string) FooterOption { return func(c *footerConfig) { c.links = items } }

// FooterOnLink 链接点击回调。
func FooterOnLink(fn func(index int)) FooterOption { return func(c *footerConfig) { c.onLink = fn } }

// FooterLabel 无障碍朗读名。
func FooterLabel(label string) FooterOption { return func(c *footerConfig) { c.label = label } }

// Footer 页脚（链接行 + 版权说明由调用方内容闭包外的 Label 表达）：
//
//	antmobile.Footer(antmobile.FooterLinks([]string{"官网", "隐私政策"}))
func Footer(opts ...FooterOption) ui.Element {
	cfg := footerConfig{}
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

	col := ui.Column().Style(
		s.Align(s.Center),
		s.Gap(sp*2),
		s.Padding(sp*5, sp*3, sp*8),
		s.AlignSelf(s.Stretch),
	)
	col.Children(func() {
		if len(cfg.links) > 0 {
			row := ui.Row().Style(s.Align(s.Center), s.Justify(s.Center))
			row.Children(func() {
				for i, link := range cfg.links {
					idx := i
					if i > 0 {
						ui.Box().Style(s.Width(1), s.Height(sp*3), s.Background(tok.Light), s.Margin(0, sp*2))
					}
					btn := ui.ButtonBase().Style(s.Background(s.Transparent), s.Shrink(0))
					btn.Children(func() {
						ui.Text(link).Style(s.TextColor(tok.Primary), s.FontSize(tok.FontSizeMain), s.SingleLine(true))
					})
					btn.OnClick(func() {
						if cfg.onLink != nil {
							cfg.onLink(idx)
						}
					})
				}
			})
		}
	})
	if cfg.label != "" {
		col.Label(cfg.label)
	}
	return col
}
