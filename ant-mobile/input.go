package antmobile

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Input / TextArea / SearchBar（antd-mobile v5.43.0 Input 换肤，
// docs/design/16 §6.5）。
//
// 视觉规格（input.less）：透明底、文字第 9 档（17px）行高 1.5、min-height
// 24px；占位 Light 色；清除按钮 Light 色（第 7 档图标）、左间距 8px、
// 按压变 Weak；禁用整体 40%。输入域外框由 List.Item 或调用方提供
// （antd-mobile 的 Input 常嵌在 List 行内，本组件只画输入域本体）。

// InputOption 定制输入框。
type InputOption func(*inputConfig)

type inputConfig struct {
	placeholder string
	disabled    bool
	onChange    func()
	onSubmit    func()
	clear       bool
	password    bool
	readonly    bool
	maxLen      int
	label       string
}

// InputPlaceholder 占位文案。
func InputPlaceholder(text string) InputOption { return func(c *inputConfig) { c.placeholder = text } }

// InputDisabled 禁用。
func InputDisabled(b bool) InputOption { return func(c *inputConfig) { c.disabled = b } }

// InputOnChange 输入变化回调（每次输入边沿）。
func InputOnChange(fn func()) InputOption { return func(c *inputConfig) { c.onChange = fn } }

// InputOnSubmit 键盘确认（Enter）。
func InputOnSubmit(fn func()) InputOption { return func(c *inputConfig) { c.onSubmit = fn } }

// InputAllowClear 显示清除按钮（有内容且聚焦时）。
func InputAllowClear(b bool) InputOption { return func(c *inputConfig) { c.clear = b } }

// InputPassword 密码模式。
func InputPassword(b bool) InputOption { return func(c *inputConfig) { c.password = b } }

// InputReadOnly 只读。
func InputReadOnly(b bool) InputOption { return func(c *inputConfig) { c.readonly = b } }

// InputMaxLength 最大长度。
func InputMaxLength(n int) InputOption { return func(c *inputConfig) { c.maxLen = n } }

// InputAriaLabel 无障碍朗读名。
func InputAriaLabel(label string) InputOption { return func(c *inputConfig) { c.label = label } }

// Input 受控单行输入框（值由信号绑定）：
//
//	text := ui.NewSignal("")
//	antmobile.Input(text, antmobile.InputPlaceholder("请输入"))
func Input(value *ui.Signal[string], opts ...InputOption) ui.Element {
	if value == nil {
		panic("antmobile.Input: value signal must not be nil")
	}
	cfg := inputConfig{}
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
	formScope, hasFormScope := activeFormItemScope(c)
	font17 := tok.FontSize(9)

	row := ui.Row().Style(
		s.Width(s.Fill),
		s.AlignSelf(s.Stretch),
		s.MinHeight(dip24),
		s.Align(s.Center),
	)
	row.Children(func() {
		field := ui.TextInputBase(value)
		field.Placeholder(cfg.placeholder)
		if cfg.password {
			field.Password(true)
		}
		if cfg.readonly {
			field.ReadOnly(true)
		}
		if cfg.maxLen > 0 {
			field.MaxLength(cfg.maxLen)
		}
		if cfg.onChange != nil {
			field.OnChange(cfg.onChange)
		}
		if cfg.onSubmit != nil {
			field.OnSubmit(cfg.onSubmit)
		}
		field.Style(
			s.Padding(0),
			s.MinWidth(0),
			s.MinHeight(dip24),
			s.Height(font17*1.5),
			s.Background(s.Transparent),
			s.BorderWidth(0),
			s.Radius(0),
			s.FontSize(font17),
			s.TextColor(tok.Text),
			s.LineHeight(1.5),
			s.PlaceholderColor(tok.Light),
			s.Grow(1),
			s.Shrink(1),
		)
		if cfg.label != "" {
			field.Label(cfg.label)
		}
		if hasFormScope {
			if cfg.label == "" {
				// 用 LabelledBy 关联可见 label，而不是覆盖 Label：保留
				// Tester/placeholder 仍可定位于未显式命名的输入框。
				field.LabelledBy(formScope.labelElement)
			}
			if formScope.description != nil {
				field.Description(formScope.description)
			}
			if formScope.invalid != nil {
				field.Invalid(formScope.invalid)
			}
		}
		if cfg.disabled {
			field.Disabled(true).DimDisabled(false)
		}
		if cfg.clear {
			focus := ui.NewSignal(false)
			field.OnFocus(func(in bool) {
				focus.Set(in)
			})
			row.Children(func() {
				ui.Dynamic(func() {
					if value.Get() == "" || !focus.Get() || cfg.readonly {
						return
					}
					clear := ui.Box().Style(
						s.Shrink(0),
						s.MarginStart(dip8),
						s.Padding(dip4),
						s.TextColor(tok.Light),
						s.Pressed(s.TextColor(tok.Weak)),
					).Role(ui.RoleButton).KeepFocus()
					// KeepFocus：按下清除按钮不抢走输入框焦点（antd 用
					// mousedown preventDefault）。否则按下瞬间 field.OnFocus(false)
					// 会让 Dynamic 把清除按钮从树上移除，释放时点击落空、值清不掉。
					clear.Label(loc().Clear)
					clear.Children(func() {
						Icon(IconCloseCircleFill, IconSizeDIP(tok.FontSize(7)))
					})
					clear.OnClick(func() {
						value.Set("")
						if cfg.onChange != nil {
							cfg.onChange()
						}
						field.Focus() // antd mousedown preventDefault：清除后保持输入焦点
					})
				})
			})
		}
	})
	if cfg.disabled {
		row.Style(s.Opacity(0.4))
	}
	return row
}

// TextAreaOption 定制多行输入。
type TextAreaOption func(*textAreaConfig)

type textAreaConfig struct {
	placeholder string
	disabled    bool
	onChange    func()
	rows        int
	maxLen      int
	showCount   bool
	label       string
}

// TextAreaPlaceholder 占位文案。
func TextAreaPlaceholder(text string) TextAreaOption {
	return func(c *textAreaConfig) { c.placeholder = text }
}

// TextAreaDisabled 禁用。
func TextAreaDisabled(b bool) TextAreaOption { return func(c *textAreaConfig) { c.disabled = b } }

// TextAreaOnChange 输入变化回调。
func TextAreaOnChange(fn func()) TextAreaOption { return func(c *textAreaConfig) { c.onChange = fn } }

// TextAreaRows 最小行数（默认 2，与 antd-mobile 一致）。
func TextAreaRows(n int) TextAreaOption { return func(c *textAreaConfig) { c.rows = n } }

// TextAreaMaxLength 最大长度。
func TextAreaMaxLength(n int) TextAreaOption { return func(c *textAreaConfig) { c.maxLen = n } }

// TextAreaShowCount 右下角字数统计。
func TextAreaShowCount(b bool) TextAreaOption { return func(c *textAreaConfig) { c.showCount = b } }

// TextAreaAriaLabel 无障碍朗读名。
func TextAreaAriaLabel(label string) TextAreaOption {
	return func(c *textAreaConfig) { c.label = label }
}

// TextArea 受控多行输入框：
//
//	text := ui.NewSignal("")
//	antmobile.TextArea(text, antmobile.TextAreaPlaceholder("请输入描述"))
func TextArea(value *ui.Signal[string], opts ...TextAreaOption) ui.Element {
	if value == nil {
		panic("antmobile.TextArea: value signal must not be nil")
	}
	cfg := textAreaConfig{rows: 2}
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
	formScope, hasFormScope := activeFormItemScope(c)
	font17 := tok.FontSize(9)

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.AlignSelf(s.Stretch),
	)
	root.Children(func() {
		field := ui.TextAreaBase(value)
		field.Placeholder(cfg.placeholder)
		if cfg.rows > 0 {
			field.Lines(cfg.rows, 0)
		}
		if cfg.maxLen > 0 {
			field.MaxLength(cfg.maxLen)
		}
		if cfg.onChange != nil {
			field.OnChange(cfg.onChange)
		}
		field.Style(
			s.Padding(0),
			s.MinWidth(0),
			s.MinHeight(font17*1.5),
			s.Background(s.Transparent),
			s.BorderWidth(0),
			s.Radius(0),
			s.FontSize(font17),
			s.TextColor(tok.Text),
			s.LineHeight(1.5),
			s.PlaceholderColor(tok.Light),
			s.Width(s.Fill),
			s.AlignSelf(s.Stretch),
		)
		if cfg.label != "" {
			field.Label(cfg.label)
		}
		if hasFormScope {
			if cfg.label == "" {
				field.LabelledBy(formScope.labelElement)
			}
			if formScope.description != nil {
				field.Description(formScope.description)
			}
			if formScope.invalid != nil {
				field.Invalid(formScope.invalid)
			}
		}
		if cfg.disabled {
			field.Disabled(true).DimDisabled(false)
			field.Style(s.TextColor(tok.Weak))
		}
		if cfg.showCount {
			ui.Dynamic(func() {
				n := len([]rune(value.Get()))
				text := ui.Textf("%d", n)
				if cfg.maxLen > 0 {
					text = ui.Textf("%d/%d", n, cfg.maxLen)
				}
				text.Style(
					s.TextColor(tok.Weak),
					s.FontSize(font17),
					s.PaddingTop(dip8),
					s.TextAlign(s.End),
					s.AlignSelf(s.Stretch),
				)
			})
		}
	})
	return root
}

// SearchBarOption 定制搜索栏。
type SearchBarOption func(*searchBarConfig)

type searchBarConfig struct {
	placeholder      string
	onChange         func()
	onSubmit         func()
	onCancel         func()
	showCancel       bool
	clearable        bool
	showClearOnFocus bool
}

// SearchBarPlaceholder 占位文案。
func SearchBarPlaceholder(text string) SearchBarOption {
	return func(c *searchBarConfig) { c.placeholder = text }
}

// SearchBarOnChange 输入变化回调。
func SearchBarOnChange(fn func()) SearchBarOption {
	return func(c *searchBarConfig) { c.onChange = fn }
}

// SearchBarOnSubmit 提交（Enter）。
func SearchBarOnSubmit(fn func()) SearchBarOption {
	return func(c *searchBarConfig) { c.onSubmit = fn }
}

// SearchBarOnCancel 取消按钮回调（点击后由应用清空/退栈）。
func SearchBarOnCancel(fn func()) SearchBarOption {
	return func(c *searchBarConfig) { c.onCancel = fn }
}

// SearchBarShowCancel 显示取消按钮。
func SearchBarShowCancel(b bool) SearchBarOption {
	return func(c *searchBarConfig) { c.showCancel = b }
}

// SearchBarClearable 显示清除按钮（默认开，与 antd-mobile SearchBar 的
// clearable 默认值一致）。
func SearchBarClearable(b bool) SearchBarOption {
	return func(c *searchBarConfig) { c.clearable = b }
}

// SearchBarOnlyShowClearWhenFocus 仅在聚焦时显示清除按钮（antd-mobile
// SearchBar 默认 false：有内容即显示；底层 Input 的默认才是 true）。
func SearchBarOnlyShowClearWhenFocus(b bool) SearchBarOption {
	return func(c *searchBarConfig) { c.showClearOnFocus = b }
}

// loc 返回当前文案（Locale 的短名）。
func loc() *Locale { return installedLocale() }

// SearchBar 搜索栏（灰底圆角输入域 + 搜索图标 + 聚焦时显示取消按钮）。
//
//	query := ui.NewSignal("")
//	antmobile.SearchBar(query, antmobile.SearchBarPlaceholder("搜索"))
func SearchBar(query *ui.Signal[string], opts ...SearchBarOption) ui.Element {
	if query == nil {
		panic("antmobile.SearchBar: query signal must not be nil")
	}
	cfg := searchBarConfig{clearable: true}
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
	formScope, hasFormScope := activeFormItemScope(c)
	focus := ui.NewSignal(false)

	root := ui.Row().Style(
		s.Width(s.Fill),
		s.Height(dip32),
		s.AlignSelf(s.Stretch),
		s.Align(s.Center),
		s.Justify(s.Center),
	)
	root.Children(func() {
		box := ui.Row().Style(
			s.Grow(1),
			s.Shrink(1),
			s.Height(dip32),
			s.Align(s.Center),
			s.PaddingLeft(dip8),
			s.Radius(dip6),
			s.BorderWidth(1),
			s.Background(func() s.Color {
				if focus.Get() {
					return tok.Background
				}
				return tok.FillContent
			}),
			s.BorderColor(func() s.Color {
				if focus.Get() {
					return tok.Primary
				}
				return s.Transparent
			}),
		)
		box.Children(func() {
			Icon(IconSearchOutline, IconColor(tok.Light), IconSizeDIP(tok.FontSize(8)))
			field := ui.TextInputBase(query)
			field.Placeholder(loc().Search)
			if cfg.placeholder != "" {
				field.Placeholder(cfg.placeholder)
			}
			if hasFormScope {
				field.LabelledBy(formScope.labelElement)
				if formScope.description != nil {
					field.Description(formScope.description)
				}
				if formScope.invalid != nil {
					field.Invalid(formScope.invalid)
				}
			}
			if cfg.onChange != nil {
				field.OnChange(cfg.onChange)
			}
			field.OnSubmit(func() {
				if cfg.onSubmit != nil {
					cfg.onSubmit()
				}
			})
			var focusOff func()
			field.OnFocus(func(in bool) {
				if in {
					if focusOff != nil {
						focusOff()
						focusOff = nil
					}
					focus.Set(true)
					return
				}
				// 延迟隐藏取消 / 清除按钮，避免按下按钮时输入框先失焦
				// 把按钮从树上移除而吞掉点击（antd 用 mousedown 阻止
				// 默认行为达到同样效果）。
				focusOff = c.After(time.Millisecond, func() {
					focusOff = nil
					focus.Set(false)
				})
			})
			field.Style(
				s.Grow(1), s.Shrink(1),
				s.Height(dip30),
				s.Padding(dip4, dip8, dip4, dip4),
				s.MinHeight(dip30),
				s.MinWidth(0),
				s.Background(s.Transparent),
				s.BorderWidth(0),
				s.Radius(0),
				s.FontSize(tok.FontSize(7)),
				s.TextColor(tok.Text),
				s.LineHeight(19.0/15.0),
				s.PlaceholderColor(func() s.Color {
					if focus.Get() {
						return tok.Light
					}
					return tok.Weak
				}),
			)
			ui.Dynamic(func() {
				// antd-mobile SearchBar 默认 clearable=true、onlyShowClearWhenFocus=false：
				// 有内容即显示清除按钮；只有显式开启聚焦限制时才随焦点显隐。
				if !cfg.clearable || query.Get() == "" || (cfg.showClearOnFocus && !focus.Get()) {
					return
				}
				clear := ui.Box().Style(
					s.Shrink(0), s.Padding(dip4),
					s.TextColor(tok.Light),
					s.Pressed(s.TextColor(tok.Weak)),
				).Role(ui.RoleButton).KeepFocus()
				clear.Label(loc().Clear)
				clear.Children(func() {
					Icon(IconCloseCircleFill, IconSizeDIP(tok.FontSize(7)))
				})
				// 按下时记住输入框是否聚焦：已聚焦则清除后回焦（antd 用
				// mousedown preventDefault 保持焦点），未聚焦时清除不抢焦点。
				wasFocused := false
				clear.OnPointer(func(ev ui.PointerEvent) {
					if ev.Kind == ui.PointerPress {
						wasFocused = focus.Peek()
					}
				})
				clear.OnClick(func() {
					query.Set("")
					if cfg.onChange != nil {
						cfg.onChange()
					}
					if wasFocused {
						field.Focus()
					}
				})
			})
		})
		ui.Dynamic(func() {
			if !cfg.showCancel || !focus.Get() {
				return
			}
			suffix := ui.Row().Style(s.Shrink(0), s.MarginStart(dip4), s.Align(s.Center))
			suffix.Children(func() {
				cancel := ui.ButtonBase().Style(
					s.Padding(dip3, dip12),
					s.Shrink(0),
					s.Background(s.Transparent),
					s.Pressed(s.Background(overlayBlack(0.08))),
				).KeepFocus()
				// KeepFocus：按下取消按钮时不让输入框失焦，否则 focusOff 计时器
				// 在按下与释放之间把取消按钮卸载，点击回调不会触发。
				cancel.Children(func() {
					ui.Text(loc().CancelSearch).Style(
						s.TextColor(tok.Text),
						s.FontSize(tok.FontSize9),
						s.LineHeight(1.4),
						s.SingleLine(true),
					)
				})
				cancel.OnClick(func() {
					cleared := query.Peek() != ""
					query.Set("")
					if cleared && cfg.onChange != nil {
						cfg.onChange()
					}
					focus.Set(false)
					if cfg.onCancel != nil {
						cfg.onCancel()
					}
				})
			})
		})
	})
	return root
}
