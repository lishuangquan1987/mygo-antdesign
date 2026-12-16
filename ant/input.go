package ant

import (
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// Warning 校验警告态（antd status="warning"）：描边与焦点环为警告色。输入类
// （TextInput / TextArea / NumberInput …）与选择类（Select / Cascader /
// TreeSelect …）的触发器通用；错误态请用 Invalid(true)。
func Warning() ControlOption { return func(c *controlConfig) { c.status = StatusWarning } }

// InputAddonBefore 前置标签（antd addonBefore）：与输入框首尾相接的灰色标签块。
func InputAddonBefore(s string) ControlOption { return func(c *controlConfig) { c.addonB = s } }

// InputAddonAfter 后置标签（antd addonAfter）。
func InputAddonAfter(s string) ControlOption { return func(c *controlConfig) { c.addonA = s } }

// TextAreaShowCount TextArea 显示字数统计（antd showCount）：右下角「当前 / 上限」。
func TextAreaShowCount() ControlOption { return func(c *controlConfig) { c.showCount = true } }

// InputReadOnly 只读（antd readOnly，默认 false）：内容可选中不可编辑。
func InputReadOnly() ControlOption { return func(c *controlConfig) { c.readonly = true } }

// InputMaxLength 最大输入长度（antd maxlength）。
func InputMaxLength(n int) ControlOption { return func(c *controlConfig) { c.maxLen = n } }

// TextAreaRows TextArea 行数（antd rows，默认 3）。
func TextAreaRows(n int) ControlOption { return func(c *controlConfig) { c.rows = n } }

// InputPrefix 前缀（antd prefix）。
func InputPrefix(fn func()) ControlOption {
	return func(c *controlConfig) { c.prefix = fn }
}

// InputSuffix 后缀（antd suffix）。
func InputSuffix(fn func()) ControlOption {
	return func(c *controlConfig) { c.suffix = fn }
}

// OnSubmit 单行输入框内按 Enter 回调（antd onPressEnter）。
func OnSubmit(fn func()) ControlOption { return func(c *controlConfig) { c.onSub = fn } }

// inputPlaceholderColor 占位文字色：禁用态用 colorTextDisabled（antd），其余为
// colorTextPlaceholder。
func inputPlaceholderColor(t *ui.Theme, cfg *controlConfig) style.Color {
	if cfg.disabled {
		return internal.TextDisabled(t)
	}
	return internal.PlaceholderColor(t)
}

// inputFrame 统一的输入框容器：高度、底色、圆角、内边距与状态描边
// （默认 1px colorBorder；悬停 colorPrimaryHover；禁用灰底——对齐 antd）。
// 聚焦描边由各 Input 函数在内层原语 Focused() 后追加（容器不可聚焦）。
func inputFrame(t *ui.Theme, cfg *controlConfig) ui.Element {
	// TODO(mygo 1.0): .Height(internal.ControlHeight(t, cfg.size)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(internal.InputPaddingX(t, cfg.size)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(t.Radius) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(t.Surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	el := ui.Row().Style(style.Width(style.Fill), style.Height(internal.ControlHeight(t, cfg.size)), style.Padding(0, internal.InputPaddingX(t, cfg.size)), style.Radius(t.Radius), style.Background(t.Surface), style.Align(style.Center), style.Gap(t.Space(1)))
	joinRadius(el, t.Radius)
	if cfg.disabled {
		// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		el.Background(internal.FillDisabled(t)).Border(1, t.Border)
	} else {
		// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
		el.Border(1, t.Border)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if el.Hovered() {
			// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
			el.Border(1, inputStatusColor(t, cfg.inputStatus()))
		}
	}
	return el
}

// clearIcon antd allowClear 的清除图标：实心圆叉（CloseCircleFilled，12px），
// 底色随悬停加深（colorTextQuaternary → colorText）。
func clearIcon(color style.Color) {
	c := ui.Current()
	// TODO(mygo 1.0): .Size(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(c.Theme().Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(style.Width(c.Theme().Space(3)), style.Height(c.Theme().Space(3)), style.Radius(c.Theme().Space(1.5)), style.Background(color), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
		Icon(Close, IconSizeDIP(c.Theme().Space(1.5)), IconColor(style.Palette.Surface))
	})
}

// clearControl antd allowClear 的清除按钮（输入类 / 数值类控件共用）：外观
// 为 clearIcon 的圆形按钮，点击后执行 onClear（各控件决定清空动作：文本类
// 清空字符串，数值类归零并重置编辑缓冲）。
func clearControl(t *ui.Theme, onClear func()) {
	// TODO(mygo 1.0): .Size(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	x := ui.ButtonBase().Style(style.Width(t.Space(4)), style.Height(t.Space(4)), style.Radius(t.Space(2)), style.Align(style.Center), style.Justify(style.Center)).Label(loc().Clear)
	iconColor := internal.TextQuaternary(t) // antd colorTextQuaternary
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if x.Hovered() {
		iconColor = t.Text // antd colorIconHover
	}
	x.Children(func() {
		clearIcon(iconColor)
	})
	x.OnClick(func() {
		onClear()
	})
}

// inputStatusBase 返回 status 的本色（antd outlined 变体的静态描边与聚焦描边：
// error → colorError，warning → colorWarning；无 status 时为主色）。
func inputStatusBase(t *ui.Theme, status Status) style.Color {
	switch inputEffectiveStatus(status) {
	case StatusError:
		return t.Danger
	case StatusWarning:
		return t.Warning
	}
	return t.Accent
}

// inputStatusColor 返回 status 对应的悬停色阶（antd hoverBorderColor：error →
// colorErrorBorderHover、warning → colorWarningBorderHover、默认 colorPrimaryHover）。
// 仅用于悬停态；静态 / 聚焦描边用 inputStatusBase。
// 所在 FormItem 校验失败时视同 error（antd validateStatus 传递给控件）。
func inputStatusColor(t *ui.Theme, status Status) style.Color {
	switch inputEffectiveStatus(status) {
	case StatusError:
		return HoverColor(t, t.Danger)
	case StatusWarning:
		return HoverColor(t, t.Warning)
	}
	return HoverColor(t, t.Accent)
}

// inputStatus 输入类的校验态：Invalid(true) 为 error（antd status="error"），
// 否则取 Warning 设置的 status（可能为空）。
func (cfg *controlConfig) inputStatus() Status {
	if cfg.invalid {
		return StatusError
	}
	return cfg.status
}

// inputEffectiveStatus 把 FormItem 的校验失败映射为 error（控件自身的 status 优先）。
func inputEffectiveStatus(status Status) Status {
	if status != "" {
		return status
	}
	if formItemInvalidGet() {
		return StatusError
	}
	return status
}

// inputFocusRing 聚焦态：1px 状态色描边 + 2px 10% 同色光环（antd box-shadow
// controlOutline），不改变布局尺寸。
func inputFocusRing(el ui.Element, t *ui.Theme, cfg *controlConfig) {
	col := inputStatusBase(t, cfg.inputStatus())
	// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(s.BoxShadow{X, Y, Blur, Spread, Color}) in the element's Style, given a signal or a function of the state; an element's shadows, outer and inset, are one s.Shadow(first, more…), in their order
	// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
	el.Border(1, col).Shadow(0, 0, 0, 2, col.Alpha(0.1))
}

// addonBox 前置 / 后置标签块（antd addon）：colorFillAlter 底、colorBorder 描边、
// 与输入框同高同内边距。
func addonBox(t *ui.Theme, cfg *controlConfig, label string) ui.Element {
	// TODO(mygo 1.0): .Height(internal.ControlHeight(t, cfg.size)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(internal.InputPaddingX(t, cfg.size)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(t.Border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	box := ui.Box().Style(style.Height(internal.ControlHeight(t, cfg.size)), style.Padding(0, internal.InputPaddingX(t, cfg.size)), style.Background(internal.FillAlter(t)), style.BorderWidth(1), style.BorderColor(t.Border), style.Align(style.Center), style.Justify(style.Center))
	box.Children(func() {
		// TODO(mygo 1.0): .TextColor(t.Text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .FontSize(internal.ControlFont(t, cfg.size)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(style.TextColor(t.Text), style.FontSize(internal.ControlFont(t, cfg.size)), style.SingleLine(true))
	})
	return box
}

// withAddons 有前置 / 后置标签时把输入框包成紧凑组合（首尾圆角、相邻描边重叠）。
// build 在组合单元内部构建输入框，保证元素挂在正确的父节点下。
func withAddons(t *ui.Theme, cfg *controlConfig, build func() ui.Element) ui.Element {
	cells := []compactCell{{fn: func() { build() }, grow: true}}
	if cfg.addonA != "" {
		cells = append(cells, compactCell{fn: func() { addonBox(t, cfg, cfg.addonA) }})
	}
	if cfg.addonB != "" {
		cells = append([]compactCell{{fn: func() { addonBox(t, cfg, cfg.addonB) }}}, cells...)
	}
	return compactGroup(cells)
}

// fireInputEvents Changed/Submitted 的边沿回调（Changed 本身是「本帧是否
// 变化」语义，天然是边沿）。
func fireInputEvents(el ui.Element, cfg *controlConfig) {
	// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
	if cfg.onChg != nil && el.Changed() {
		cfg.onChg()
	}
	// TODO(mygo 1.0): Submitted() is gone: run the code in .OnSubmit(func() { … })
	if cfg.onSub != nil && el.Submitted() {
		cfg.onSub()
	}
}

// TextInput 单行文本输入框（antd Input）。value 由调用方持有（即时模式）：
//
//	var name string
//	ant.TextInput(c, &name, ant.Placeholder("请输入姓名"), ant.OnChange(app.save))
//
// 共享选项 Size / Disabled / OnChange / Placeholder / AllowClear / AriaLabel /
// Invalid 与 Warning 可用；Loading / OnClick 暂不支持。专属选项 InputPrefix /
// InputSuffix / InputAddonBefore / InputAddonAfter / InputMaxLength /
// InputReadOnly / OnSubmit 见本文件与 control.go。
func TextInput(value *string, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{size: internal.SizeMiddle}
	applyOptions(cfg, opts)
	t := c.Theme()

	build := func() ui.Element {
		el := inputFrame(t, cfg)
		var inp ui.Element
		el.Children(func() {
			if cfg.prefix != nil {
				cfg.prefix()
			}
			// 内层原语自带的边框/内边距与圆角由外层 inputFrame 统一负责，
			// 这里清空避免出现双边框与额外的右端圆角。
			// 包一层 Box：MyGo 按树位置复用节点状态，单行输入若与上一页同位置的
			// TextArea 节点匹配，会继承多行编辑器的纵向滚动偏移（文字上移一行）。
			wrap := ui.Box().Style(style.Grow(1))
			wrap.Children(func() {
				// TODO(mygo 1.0): .FontSize(internal.ControlFont(t, cfg.size)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				inp = ui.TextInput(value).Style(style.Width(style.Fill), style.FontSize(internal.ControlFont(t, cfg.size)), style.BorderWidth(0), style.BorderColor(style.Transparent), style.Padding(0), style.Radius(0), style.Background(style.Palette.
					Surface))
			})
			if cfg.disabled {
				// antd 禁用：文字 colorTextDisabled；外层关闭 MyGo 的半透明置灰，
				// 由配色本身表达禁用。
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				inp.Background(internal.FillDisabled(t)).TextColor(internal.TextDisabled(t))
			}
			if cfg.label != "" {
				inp.Label(cfg.label)
			}
			if cfg.ph != "" {
				// TODO(mygo 1.0): .PlaceholderColor is an attribute now: put s.PlaceholderColor(…) in the element's Style, given a signal or a function of the state
				inp.Placeholder(cfg.ph).PlaceholderColor(inputPlaceholderColor(t, cfg))
			}
			if cfg.password {
				inp.Password()
			}
			if cfg.maxLen > 0 {
				inp.MaxLength(cfg.maxLen)
			}
			if cfg.suffix != nil {
				cfg.suffix()
			}
			// 清除按钮（antd allowClear）：输入类有值即显示，不依赖悬停——对齐
			// antd 6.7.2 的 genAllowClearStyle（clear-icon 只在没有值时
			// visibility:hidden，没有悬停门控）。触屏没有悬停态，键盘 Tab 进来
			// 输入时鼠标也不在控件上，按悬停门控会让清除按钮无法用到。
			if cfg.allowClear && !cfg.disabled && !cfg.readonly && *value != "" {
				clearControl(t, func() {
					*value = ""
					if cfg.onChg != nil {
						cfg.onChg()
					}
				})
			}
		})
		el.Disabled(cfg.disabled).DimDisabled(false)
		if cfg.readonly {
			el.ReadOnly(true)
		}

		// 校验状态常驻描边；聚焦描边：1px 状态色 + 2px 10% 光环（antd box-shadow）。
		if !cfg.disabled {
			switch {
			case inp.Focused():
				inputFocusRing(el, t, cfg)
			case inputEffectiveStatus(cfg.inputStatus()) != "":
				// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
				el.Border(1, inputStatusBase(t, cfg.inputStatus()))
			}
		}
		fireInputEvents(inp, cfg)
		return el
	}
	if cfg.addonB != "" || cfg.addonA != "" {
		return withAddons(t, cfg, build)
	}
	return build()
}

// PasswordInput 密码输入框（antd Input.Password）：以圆点显示，右侧默认带
// 「显示 / 隐藏」眼睛按钮（点击切换明文）；其余选项与 TextInput 相同（若同时
// 传 InputSuffix，以后传入的为准）。共享选项的生效范围同 TextInput
// （Loading / OnClick 不生效）：
//
//	var pwd string
//	ant.PasswordInput(c, &pwd, ant.Placeholder("请输入密码"))
func PasswordInput(value *string, opts ...ControlOption) ui.Element {
	c := ui.Current()
	host := ui.Row().Style(style.Width(style.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	shown := ui.Local(host, "ant.password.shown", func() bool { return false })
	// 内置的眼睛按钮放在调用方选项之前：调用方若传 InputSuffix，按 godoc
	// 所述以后传入的为准（覆盖眼睛按钮）。
	all := make([]ControlOption, 0, len(opts)+2)
	all = append(all, func(cfg *controlConfig) { cfg.password = !*shown })
	all = append(all, InputSuffix(func() {
		// TODO(mygo 1.0): .Size(c.Theme().Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		eye := ui.ButtonBase().Style(style.Width(c.Theme().Space(4)), style.Height(c.Theme().Space(4)), style.Align(style.Center), style.Justify(style.Center))
		if *shown {
			eye.Label(loc().PasswordHide)
		} else {
			eye.Label(loc().PasswordShow)
		}
		eye.Children(func() {
			// 内置图标集只有 Eye：隐藏态用灰色眼睛，显示态用主色眼睛表示「明文已显示」。
			col := internal.TextTertiary(c.Theme())
			if *shown {
				col = style.Palette.Accent
			}
			Icon(Eye, IconSizeDIP(c.Theme().Space(3.5)), IconColor(col))
		})
		// TODO(mygo 1.0): this handler changes *shown, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		eye.OnClick(func() {
			*shown = !*shown
		})
	}))
	all = append(all, opts...)
	host.Children(func() { TextInput(value, all...) })
	return host
}

// TextArea 多行文本输入框（antd Input.TextArea）：共享选项的生效范围同
// TextInput（Size / Disabled / OnChange / OnSubmit / Placeholder / AllowClear /
// AriaLabel / Invalid 与 Warning 可用；Loading / OnClick 暂不支持）：
//
//	var bio string
//	ant.TextArea(c, &bio, ant.TextAreaRows(4), ant.Placeholder("介绍一下自己"))
func TextArea(value *string, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{size: internal.SizeMiddle, rows: 3}
	applyOptions(cfg, opts)
	t := c.Theme()

	rows := cfg.rows
	if rows < 2 {
		rows = 2
	}
	build := func() ui.Element {
		// TODO(mygo 1.0): .MinHeight(t.Space(2) + internal.Rem(t, 1.7)*float32(rows)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		el := ui.Row().
			Style(style.MinHeight(t.Space(2)+internal.Rem(t, 1.7)*float32(rows)), style.Padding(t.Space(1), internal.InputPaddingX(t, cfg.size)), style.Radius(t.Radius), style.Background(style.Palette.
				Surface), style.Align(style.Start))
		joinRadius(el, t.Radius)
		if cfg.disabled {
			// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			el.Background(internal.FillDisabled(t)).Border(1, style.Palette.Border)
		} else {
			// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
			el.Border(1, style.Palette.Border)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if inputEffectiveStatus(cfg.inputStatus()) != "" {
				// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
				el.Border(1, inputStatusBase(t, cfg.inputStatus()))
			} else if el.Hovered() {
				// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
				el.Border(1, inputStatusColor(t, cfg.inputStatus()))
			}
		}
		var inp ui.Element
		el.Children(func() {
			// 外层 TextArea 容器负责边框与内边距。
			// TODO(mygo 1.0): .FontSize(internal.ControlFont(t, cfg.size)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			inp = ui.TextArea(value).Style(style.Grow(1), style.Width(style.Fill), style.MinHeight(0), style.BorderWidth(0), style.BorderColor(style.Transparent), style.Padding(0), style.Radius(0), style.Background(style.Palette.
				Surface), style.FontSize(internal.ControlFont(t, cfg.size)))
			if cfg.disabled {
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				inp.Background(internal.FillDisabled(t)).TextColor(internal.TextDisabled(t))
			}
			if cfg.label != "" {
				inp.Label(cfg.label)
			}
			if cfg.ph != "" {
				// TODO(mygo 1.0): .PlaceholderColor is an attribute now: put s.PlaceholderColor(…) in the element's Style, given a signal or a function of the state
				inp.Placeholder(cfg.ph).PlaceholderColor(inputPlaceholderColor(t, cfg))
			}
			if cfg.maxLen > 0 {
				inp.MaxLength(cfg.maxLen)
			}
			// 清除按钮（antd allowClear）：TextArea 与 Input 同样支持。有值即
			// 显示，不依赖悬停（同 TextInput，见其注释）。
			if cfg.allowClear && !cfg.disabled && !cfg.readonly && *value != "" {
				clearControl(t, func() {
					*value = ""
					if cfg.onChg != nil {
						cfg.onChg()
					}
				})
			}
		})
		el.Disabled(cfg.disabled).DimDisabled(false)
		if cfg.readonly {
			el.ReadOnly(true)
		}

		// 聚焦描边：查询内层输入元素的焦点状态。
		if !cfg.disabled {
			switch {
			case inp.Focused():
				inputFocusRing(el, t, cfg)
			case inputEffectiveStatus(cfg.inputStatus()) != "":
				// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
				el.Border(1, inputStatusBase(t, cfg.inputStatus()))
			}
		}
		fireInputEvents(inp, cfg)
		return el
	}
	if cfg.showCount {
		// antd showCount：右下角「当前 / 上限」统计，45% 文字色。
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		col := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1)))
		col.Children(func() {
			build()
			limit := ""
			if cfg.maxLen > 0 {
				limit = " / " + strconv.Itoa(cfg.maxLen)
			}
			cnt := ui.Row().Style(style.Width(style.Fill), style.Justify(style.End))
			cnt.Children(func() {
				ui.Textf("%d%s", len([]rune(*value)), limit).Style(style.TextColor(internal.TextTertiary(t)), style.FontSize(t.FontSize), style.SingleLine(true))
			})
		})
		return col
	}
	return build()
}

// SearchInput 搜索框（antd Input.Search）：输入框 + 右侧附着的主色
// 搜索按钮（antd 的 .ant-input-search-button），Enter 提交触发 OnSubmit。
// 共享选项的生效范围同 TextInput（Loading / OnClick 暂不支持）：
//
//	var q string
//	ant.SearchInput(c, &q, ant.Placeholder("搜索…"), ant.OnSubmit(app.search))
func SearchInput(query *string, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{size: internal.SizeMiddle}
	applyOptions(cfg, opts)
	t := c.Theme()
	size := cfg.size

	// 与右侧主色按钮首尾相接（antd Input.Search + Space.Compact）：
	// 按钮复用 Button 的 solid 色板（悬停提亮、按下加深、禁用配色）。
	build := func() ui.Element {
		inp := TextInput(query, opts...)
		// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
		inp.Grow(1)
		return inp
	}
	search := func() {
		h := internal.ControlHeight(t, size)
		pal := buttonPalette2(t, "solid", "primary", false)
		if cfg.disabled {
			pal = buttonDisabled(t, "solid")
		}
		bg, fg, border := pal.Bg, pal.Fg, pal.Border
		// TODO(mygo 1.0): .Height(h) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .MinWidth(h + t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		btn := ui.ButtonBase().Style(style.Height(h), style.MinWidth(h+t.Space(2)), style.Align(style.Center), style.Justify(style.Center), style.Radius(0), style.Padding(0, t.Space(2))).Label(loc().Search)
		if !cfg.disabled {
			// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			switch {
			case btn.Pressed():
				bg, fg, border = pal.BgPressed, pal.FgPressed, pal.BorderPressed
			case btn.Hovered():
				bg, fg, border = pal.BgHover, pal.FgHover, pal.BorderHover
			}
		}
		// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		btn.Background(bg).Border(1, border)
		btn.Children(func() {
			Icon(Search, IconSizeDIP(internal.Rem(t, 1.0)), IconColor(fg))
		})
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		if cfg.disabled {
			// 禁用配色已由 buttonDisabled 显式给出，关闭 MyGo 的 50% 自动淡出
			// （否则 #F5F5F5 / #D9D9D9 被洗成 #FAFAFA / #EAEAEA，与紧邻的
			// 禁用输入框颜色不一致）。
			btn.Disabled(true).DimDisabled(false)
		} else if btn.Clicked() && cfg.onSub != nil {
			cfg.onSub()
		}
	}
	// antd Input.Search 默认 width:100%：输入框占满剩余宽度，按钮贴右端。
	return compactGroup([]compactCell{
		{fn: func() { build() }, grow: true},
		{fn: search},
	}).Style(style.Width(style.Fill))
}

// numberInputWidthUnits / numberInputWidthAffixUnits NumberInput 的默认宽度
// （主题单位）：antd InputNumber 默认 90px、带前后缀约 128px，按 4px 留白单位
// 折算为 22.5 / 32 单位。
const (
	numberInputWidthUnits      = 22.5
	numberInputWidthAffixUnits = 32
)

// NumberInput 数字输入（antd InputNumber）。值必须传 *float64；取值区间与
// 步长走 Option（不传 NumberRange 时不限制取值，步长默认 1）。共享选项的
// 生效范围同 TextInput（Size / Disabled / OnChange / OnSubmit / Placeholder /
// AllowClear / AriaLabel / Invalid 与 Warning 可用；Loading / OnClick
// 暂不支持）：
//
//	var port float64 = 8080
//	ant.NumberInput(c, &port,
//	    ant.NumberRange(1, 65535),
//	    ant.OnChange(app.restart))
//
// 自绘 antd 形态：一个输入框 + 右侧上下两个步进按钮共用外框。MyGo 原语
// 的 NumberInput 是「文本输入框 + 两个独立描边按钮」的组合，套进带边框的
// inputFrame 后会盖住外框上下边、行尾只剩一段圆角残片，所以这里改为
// 用 TextInput 与步进按钮自行拼装。
func NumberInput(value *float64, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{size: internal.SizeMiddle}
	applyOptions(cfg, opts)
	lo, hi, step := cfg.numberBounds()
	if !cfg.numRange {
		// antd InputNumber 没有默认上下限：未传 NumberRange 时不截断
		// （Slider 的 0–100 默认不在此处，它各自调用 numberBounds）。
		lo, hi = math.Inf(-1), math.Inf(1)
	}
	t := c.Theme()
	h := internal.ControlHeight(t, cfg.size)
	// 步进按钮列宽（antd 约 22px）。
	handlerW := t.Space(5.5)
	// 输入框与按钮列之间留 4px，避免数字贴住按钮。
	// antd InputNumber 默认宽度 90px（不随父容器拉满）；带前缀 / 后缀时按内容加宽，
	// 避免数值被截断。需要满宽时由调用方在返回值上 .FillWidth()。
	width := t.Space(numberInputWidthUnits)
	if cfg.prefix != nil || cfg.suffix != nil {
		width = t.Space(numberInputWidthAffixUnits)
	}
	// TODO(mygo 1.0): .Width(width) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Height(h) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	frame := ui.Row().Style(style.Width(width), style.Height(h), style.Padding(0, t.Space(1), 0, internal.InputPaddingX(t, cfg.size)), style.Radius(t.Radius), style.Background(style.Palette.
		Surface), style.Align(style.Center), style.Gap(t.Space(1)))
	joinRadius(frame, t.Radius)
	if cfg.disabled {
		// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		frame.Background(internal.FillDisabled(t)).Border(1, style.Palette.Border)
	} else {
		// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
		frame.Border(1, style.Palette.Border)
	}

	decimals := stepDecimals(step)
	clamp := func(v float64) float64 {
		v = math.Max(lo, math.Min(hi, v))
		if decimals > 0 {
			p := math.Pow(10, float64(decimals))
			v = math.Round(v*p) / p
		}
		return v
	}
	format := func(v float64) string { return strconv.FormatFloat(v, 'f', decimals, 64) }

	var inp ui.Element
	frame.Children(func() {
		if cfg.prefix != nil {
			cfg.prefix()
		}
		// 编辑缓冲：用户键入的原文保留到失焦，不做逐帧格式化（否则输入
		// “1.” 会被改写成 “1”）。
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		text := ui.Local(frame, "ant.number.text", func() string { return format(*value) })
		// 同 TextInput：包一层 Box，避免与上一页同位置的 TextArea 节点复用编辑器状态。
		numWrap := ui.Box().Style(style.Grow(1))
		numWrap.Children(func() {
			// TODO(mygo 1.0): .FontSize(internal.ControlFont(t, cfg.size)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			inp = ui.TextInput(text).Style(style.Width(style.Fill), style.BorderWidth(0), style.BorderColor(style.Transparent), style.Padding(0), style.Radius(0), style.Background(style.Palette.
				Surface), style.FontSize(internal.ControlFont(t, cfg.size)))
		})
		if cfg.disabled {
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			inp.Background(internal.FillDisabled(t)).TextColor(internal.TextDisabled(t))
		} else {
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			inp.Background(style.Palette.Surface)
		}
		if cfg.label != "" {
			inp.Label(cfg.label)
		}
		if cfg.ph != "" {
			phColor := internal.PlaceholderColor(t)
			if cfg.disabled {
				phColor = internal.TextDisabled(t)
			}
			// TODO(mygo 1.0): .PlaceholderColor is an attribute now: put s.PlaceholderColor(…) in the element's Style, given a signal or a function of the state
			inp.Placeholder(cfg.ph).PlaceholderColor(phColor)
		}
		if cfg.readonly {
			inp.ReadOnly(true)
		}
		stepBy := func(delta float64) {
			v := clamp(*value + delta)
			if v != *value {
				*value = v
				if cfg.onChg != nil {
					cfg.onChg()
				}
			}
			*text = format(*value)
		}
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if inp.Changed() {
			if v, err := strconv.ParseFloat(strings.TrimSpace(*text), 64); err == nil && v >= lo && v <= hi {
				v = clamp(v)
				if v != *value {
					*value = v
					if cfg.onChg != nil {
						cfg.onChg()
					}
				}
			}
		}
		// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
		if inp.Shortcut(0, ui.KeyUp) {
			stepBy(step)
		}
		if inp.Shortcut(0, ui.KeyDown) {
			stepBy(-step)
		}
		// OnSubmit（antd onPressEnter）：与 TextInput 一致。
		// TODO(mygo 1.0): Submitted() is gone: run the code in .OnSubmit(func() { … })
		if cfg.onSub != nil && inp.Submitted() {
			cfg.onSub()
		}
		if !inp.Focused() {
			*text = format(*value)
		}
		// 清除按钮（antd allowClear）：InputNumber 与 Input 同款（genAllowClearStyle），
		// 有值即显示，不依赖悬停；点击回到区间内的「零」（NumberRange 不含 0 时
		// 取最近的边界，否则会清出一个越界值）。
		if cfg.allowClear && !cfg.disabled && !cfg.readonly && *value != 0 {
			clearControl(t, func() {
				*value = math.Max(lo, math.Min(hi, 0))
				*text = format(*value)
				if cfg.onChg != nil {
					cfg.onChg()
				}
			})
		}
		// 后缀（单位/图标）：与 Input 一致，紧贴输入区右侧、步进列之前。
		if cfg.suffix != nil {
			cfg.suffix()
		}

		// antd InputNumber：禁用 / 只读时隐藏步进按钮列（display:none）；默认态也不显示
		// （handleOpacity 0），悬停或聚焦时才展开——此前步进箭头常驻显示。
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if showHandlers := !cfg.disabled && !cfg.readonly && (frame.Hovered() || inp.Focused()); showHandlers {
			// TODO(mygo 1.0): .Height(h - t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Width(handlerW) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			handlers := ui.Column().Style(style.Height(h-t.Space(0.5)), style.Width(handlerW), style.BorderWidth(1), style.BorderWidth(0, 0, 0, 1), style.BorderColor(style.Palette.Border)) // 与输入区之间的 1px 分隔线（antd action 的左边框）
			handlers.Children(func() {
				half := (h - t.Space(0.5)) / 2
				for _, ar := range []struct {
					icon string
					dir  float64
				}{
					{Up, step},
					{Down, -step},
				} {
					exhausted := ar.dir > 0 && *value >= hi || ar.dir < 0 && *value <= lo
					// TODO(mygo 1.0): .Height(half) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					btn := ui.ButtonBase().Style(style.Width(style.Fill), style.Height(half), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius*0.5))
					if ar.dir < 0 {
						// antd action-down 的上边框：上下两个步进按钮之间的分隔线。
						// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
						btn.Border(1, style.Palette.Border).BorderWidth(1, 0, 0, 0)
					}
					col := style.Palette.TextMuted
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					if !exhausted && btn.Hovered() {
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						btn.Background(style.Palette.SurfaceHover)
						col = style.Palette.Text
					}
					btn.Children(func() {
						Icon(ar.icon, IconSizeDIP(internal.Rem(t, 0.55)), IconColor(col))
					})
					// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
					if !cfg.disabled && !exhausted && btn.Clicked() {
						stepBy(ar.dir)
					}
				}
			})
		}
	})
	frame.Disabled(cfg.disabled).DimDisabled(false)
	if cfg.readonly {
		frame.ReadOnly(true)
	}
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if cfg.disabled {
		// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		frame.Background(internal.FillDisabled(t)).Border(1, style.Palette.Border)
	} else if frame.Hovered() {
		// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
		frame.Border(1, inputStatusColor(t, cfg.inputStatus()))
	} else if st := inputEffectiveStatus(cfg.inputStatus()); st != "" {
		// 校验态（Invalid / Warning / 所在 FormItem 校验失败）静态可见，
		// 与 TextInput 一致（此前只在悬停或聚焦时才变色）。
		// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
		frame.Border(1, inputStatusBase(t, st))
	}
	// 聚焦描边与 Input 一致：1px 状态色 + 2px 10% 光环（不改布局）。
	if !cfg.disabled && inp.Focused() {
		inputFocusRing(frame, t, cfg)
	}
	return frame
}

// stepDecimals 返回步长的小数位数（0.01 → 2）。
func stepDecimals(step float64) int {
	s := strconv.FormatFloat(step, 'f', -1, 64)
	if i := strings.IndexByte(s, '.'); i >= 0 {
		return len(s) - i - 1
	}
	return 0
}
