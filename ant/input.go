package ant

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf16"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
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

// TextAreaRows 可见行数（antd rows，默认 3）：TextArea / TextAreaBuffer 按此
// 固定可见高度，内容超出后滚动。0 或负数按默认 3 行处理；TextAreaRows(1) 有效
// （原生 TextArea 无 Lines 时至少 3 行，这里显式按 rows 收窄）。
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
func inputPlaceholderColor(t *ui.Theme, cfg *controlConfig) s.Color {
	if cfg.disabled {
		return internal.TextDisabled(t)
	}
	return internal.PlaceholderColor(t)
}

// inputFrameColors 输入框外框三态配色的单一来源（TextInput / TextArea /
// NumberInput 共用，避免状态色规则三处漂移）：返回底色、常规描边、悬停描边。
// 禁用态由 antd 配色显式绘制（灰底 + 常规描边），悬停描边不生效。
func inputFrameColors(t *ui.Theme, cfg *controlConfig, invalid bool) (bg, border, hover s.Color) {
	bg, border = t.Surface, t.Border
	hover = inputStatusColorWith(t, cfg.inputStatus(), invalid)
	if inputEffectiveStatusWith(cfg.inputStatus(), invalid) != "" {
		// 校验态常驻描边（Invalid / Warning / 所在 FormItem 校验失败）。
		border = inputStatusBaseWith(t, cfg.inputStatus(), invalid)
		hover = border
	}
	if cfg.disabled {
		bg = internal.FillDisabled(t)
		border, hover = t.Border, t.Border
	}
	return bg, border, hover
}

// inputFrame 统一的输入框容器：高度、底色、圆角、内边距与状态描边
// （默认 1px colorBorder；悬停 colorPrimaryHover；禁用灰底——对齐 antd）。
// 聚焦描边由各 Input 函数调用 inputFocusRing 追加（FocusWithin 状态样式，
// 容器本身不可聚焦，内层原语聚焦时生效）。
func inputFrame(t *ui.Theme, cfg *controlConfig) ui.Element {
	inv := formItemInvalidSnapshot()
	bg, border, hover := inputFrameColors(t, cfg, inv.staticForStyle())
	attrs := []s.Attr{
		s.Width(s.Fill),
		s.Height(internal.ControlHeight(t, cfg.size)),
		s.Padding(0, internal.InputPaddingX(t, cfg.size)),
		s.Radius(t.Radius),
		s.Background(bg),
		s.Align(s.Center),
		s.Gap(t.Space(1)),
		s.BorderWidth(1),
		s.BorderColor(border),
		// antd 6 Input：all 200ms 过渡（悬停 / 聚焦描边与聚焦光环）。
		ui.Animate(&ui.Transition{Animation: internal.MotionMid(), Colors: true, Shadow: true}),
	}
	if !cfg.disabled {
		attrs = append(attrs, s.Hover(s.BorderColor(hover)))
	}
	el := ui.Row().Style(attrs...)
	el = joinRadius(el, t.Radius)
	return bindFormInvalidInput(el, t, cfg, inv)
}

// clearIcon antd allowClear 的清除图标：实心圆叉（CloseCircleFilled，12px），
// 底色随悬停加深（colorTextQuaternary → colorText）。
func clearIcon() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Box().Style(
		s.Width(t.Space(3)),
		s.Height(t.Space(3)),
		s.Radius(t.Space(1.5)),
		s.Background(internal.TextQuaternary(t)),
		s.Hover(s.Background(t.Text)),
		s.Align(s.Center),
		s.Justify(s.Center),
	).Children(func() {
		Icon(Close, IconSizeDIP(t.Space(1.5)), IconColor(s.Palette.Surface))
	})
}

// clearControl antd allowClear 的清除按钮（输入类 / 数值类控件共用）：外观
// 为 clearIcon 的圆形按钮，点击后执行 onClear（各控件决定清空动作：文本类
// 清空字符串，数值类归零并重置编辑缓冲）。
func clearControl(t *ui.Theme, onClear func()) ui.Element {
	x := ui.ButtonBase().Style(
		s.Width(t.Space(4)),
		s.Height(t.Space(4)),
		s.Radius(t.Space(2)),
		s.Align(s.Center),
		s.Justify(s.Center),
	).Label(loc().Clear)
	x.Children(func() {
		clearIcon()
	})
	x.OnClick(func() {
		onClear()
	})
	return x
}

// inputStatusBase 返回 status 的本色（antd outlined 变体的静态描边与聚焦描边：
// error → colorError，warning → colorWarning；无 status 时为主色）。
func inputStatusBaseWith(t *ui.Theme, status Status, invalid bool) s.Color {
	switch inputEffectiveStatusWith(status, invalid) {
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
func inputStatusColor(t *ui.Theme, status Status) s.Color {
	return inputStatusColorWith(t, status, formItemInvalidGet())
}

func inputStatusColorWith(t *ui.Theme, status Status, invalid bool) s.Color {
	switch inputEffectiveStatusWith(status, invalid) {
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
func inputEffectiveStatusWith(status Status, invalid bool) Status {
	if status != "" {
		return status
	}
	if invalid {
		return StatusError
	}
	return status
}

// inputFocusRing 聚焦态：1px 状态色描边 + 2px 10% 同色光环（antd box-shadow
// controlOutline），不改变布局尺寸。v2 中作为 FocusWithin 状态样式追加到
// 容器上（内层原语聚焦时生效）；调用方应在构建期调用一次，不要放进
// `if inp.Focused()` 这类一次性判断里。
func inputFocusRing(el ui.Element, t *ui.Theme, cfg *controlConfig) {
	col := inputStatusBaseWith(t, cfg.inputStatus(), formItemInvalidSnapshot().staticForStyle())
	el.Style(s.FocusWithin(
		s.BorderColor(col),
		s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 2, Color: col.Alpha(0.1)}),
	))
}

// addonBox 前置 / 后置标签块（antd addon）：colorFillAlter 底、colorBorder 描边、
// 与输入框同高同内边距。
func addonBox(t *ui.Theme, cfg *controlConfig, label string) ui.Element {
	box := ui.Box().Style(
		s.Height(internal.ControlHeight(t, cfg.size)),
		s.Padding(0, internal.InputPaddingX(t, cfg.size)),
		s.Background(internal.FillAlter(t)),
		s.BorderWidth(1),
		s.BorderColor(t.Border),
		s.Align(s.Center),
		s.Justify(s.Center),
	)
	box.Children(func() {
		ui.Text(label).Style(
			s.TextColor(t.Text),
			s.FontSize(internal.ControlFont(t, cfg.size)),
			s.SingleLine(true),
		)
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

// fireInputEvents 把 cfg.onChg 挂到 el 的 OnChange（用户编辑触发，程序写入
// 不触发；回调内做禁用守卫）。v2 不再每帧轮询 Changed / Submitted：需要
// OnSubmit 的调用方请在 *ui.TextInputElement / *ui.TextAreaElement 上直接
// 先调用 .OnSubmit(...) 再 .Style(...)。
func fireInputEvents(el ui.Element, cfg *controlConfig) {
	if cfg.onChg == nil {
		return
	}
	onChg, disabled := cfg.onChg, cfg.disabled
	el.OnChange(func() {
		if disabled {
			return
		}
		onChg()
	})
}

// TextInput 单行文本输入框（antd Input）。value 由调用方以信号持有（v2）：
//
//	name := ui.NewSignal("")
//	ant.TextInput(name, ant.Placeholder("请输入姓名"), ant.OnChange(app.save))
//
// 共享选项 Size / Disabled / OnChange / Placeholder / AllowClear / AriaLabel /
// Invalid 与 Warning 可用；Loading / OnClick 暂不支持。专属选项 InputPrefix /
// InputSuffix / InputAddonBefore / InputAddonAfter / InputMaxLength /
// InputReadOnly / OnSubmit 见本文件与 control.go。
func TextInput(value *ui.Signal[string], opts ...ControlOption) ui.Element {
	return textInput(value, opts, nil)
}

// textInput 是 TextInput 的实现；password 非 nil 时用它作为密码模式的动态绑定
// （PasswordInput 的眼睛按钮切换 shown 信号，无需重建输入框、焦点不丢）。
func textInput(value *ui.Signal[string], opts []ControlOption, password func() bool) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{size: internal.SizeMiddle}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)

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
			wrap := ui.Box().Style(s.Grow(1))
			wrap.Children(func() {
				ti := ui.TextInput(value)
				if cfg.label != "" {
					ti.Label(cfg.label)
				}
				if cfg.ph != "" {
					ti.Placeholder(cfg.ph)
				}
				if password != nil {
					ti.Password(password)
				}
				if cfg.maxLen > 0 {
					ti.MaxLength(cfg.maxLen)
				}
				if cfg.readonly {
					ti.ReadOnly(true)
				}
				if cfg.onSub != nil {
					onSub, blocked := cfg.onSub, cfg.disabled || cfg.readonly
					ti.OnSubmit(func() {
						if blocked {
							return
						}
						onSub()
					})
				}
				attrs := []s.Attr{
					s.Width(s.Fill),
					s.Height(s.Fill),
					// MyGo 1.0 原生输入框默认有最小宽度；置于固定宽容器（如分页快跳）
					// 时要允许收窄到容器宽度（同 v1 行为）。
					s.MinWidth(0),
					// 小档外框仅 24px 高，去掉原生最小高度限制，避免内层盖住上下描边。
					s.MinHeight(0),
					s.FontSize(internal.ControlFont(t, cfg.size)),
					s.BorderWidth(0),
					s.BorderColor(s.Transparent),
					s.Padding(0),
					s.Radius(0),
					s.Background(s.Palette.Surface),
				}
				if cfg.disabled {
					// antd 禁用：文字 colorTextDisabled；外层关闭 MyGo 的半透明置灰，
					// 由配色本身表达禁用。
					attrs = append(attrs, s.Background(internal.FillDisabled(t)), s.TextColor(internal.TextDisabled(t)))
				}
				if cfg.ph != "" {
					attrs = append(attrs, s.PlaceholderColor(inputPlaceholderColor(t, cfg)))
				}
				inp = ti.Style(attrs...)
			})
			fireInputEvents(inp, cfg)
			if cfg.suffix != nil {
				cfg.suffix()
			}
			// 清除按钮（antd allowClear）：输入类有值即显示，不依赖悬停——对齐
			// antd 6.7.2 的 genAllowClearStyle（clear-icon 只在没有值时
			// visibility:hidden，没有悬停门控）。触屏没有悬停态，键盘 Tab 进来
			// 输入时鼠标也不在控件上，按悬停门控会让清除按钮无法用到。
			if cfg.allowClear && !cfg.disabled && !cfg.readonly {
				ui.Show(func() bool { return value.Get() != "" }, func() {
					clearControl(t, func() {
						value.Set("")
						if cfg.onChg != nil {
							cfg.onChg()
						}
					})
				})
			}
		})
		el = el.Disabled(cfg.disabled).DimDisabled(false)
		if cfg.readonly {
			el = el.ReadOnly(true)
		}
		// 校验状态常驻描边已由 inputFrame 设置；聚焦描边：1px 状态色 + 2px 10% 光环。
		if !cfg.disabled {
			inputFocusRing(el, t, cfg)
		}
		return bindFormInvalidInput(el, t, cfg, formItemInvalidSnapshot())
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
//	pwd := ui.NewSignal("")
//	ant.PasswordInput(pwd, ant.Placeholder("请输入密码"))
func PasswordInput(value *ui.Signal[string], opts ...ControlOption) ui.Element {
	c := ui.Current()
	shown := ui.NewSignal(false)
	host := ui.Row().Style(s.Width(s.Fill))
	// 内置的眼睛按钮放在调用方选项之前：调用方若传 InputSuffix，按 godoc
	// 所述以后传入的为准（覆盖眼睛按钮）。
	eye := InputSuffix(func() {
		t := ui.Untrack(c.Theme)
		btn := ui.ButtonBase().Style(
			s.Width(t.Space(4)),
			s.Height(t.Space(4)),
			s.Align(s.Center),
			s.Justify(s.Center),
		).Label(func() string {
			if shown.Get() {
				return loc().PasswordHide
			}
			return loc().PasswordShow
		})
		// 内置图标集只有 Eye：隐藏态用灰色眼睛，显示态用主色眼睛表示「明文已显示」。
		btn.Children(func() {
			Icon(Eye, IconSizeDIP(t.Space(3.5))).Style(s.TextColor(func() s.Color {
				if shown.Get() {
					return s.Palette.Accent
				}
				return internal.TextTertiary(t)
			}))
		})
		btn.OnClick(func() {
			shown.Set(!shown.Peek())
		})
	})
	all := make([]ControlOption, 0, len(opts)+1)
	all = append(all, eye)
	all = append(all, opts...)
	host.Children(func() {
		// 明文 / 密文跟随 shown 动态切换（原生 TextInput.Password 接收
		// func() bool），不重建输入框，焦点与光标位置保持。
		textInput(value, all, func() bool { return !shown.Get() })
	})
	return host
}

// TextArea 多行文本输入框（antd Input.TextArea）：共享选项的生效范围同
// TextInput（Size / Disabled / OnChange / OnSubmit / Placeholder / AllowClear /
// AriaLabel / Invalid 与 Warning 可用；Loading / OnClick 暂不支持）：
//
//	bio := ui.NewSignal("")
//	ant.TextArea(bio, ant.TextAreaRows(4), ant.Placeholder("介绍一下自己"))
func TextArea(value *ui.Signal[string], opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{size: internal.SizeMiddle, rows: 3}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)

	rows := cfg.rows
	if rows <= 0 {
		// 默认 3 行；显式传 0 / 负数视为未指定。1 行有效（不再被抬到 2 行）。
		rows = 3
	}
	inv := formItemInvalidSnapshot()
	build := func() ui.Element {
		invalid := inv.staticForStyle()
		bg, border, hover := inputFrameColors(t, cfg, invalid)
		attrs := []s.Attr{
			s.MinHeight(t.Space(2) + internal.Rem(t, 1.7)*float32(rows)),
			s.Padding(t.Space(1), internal.InputPaddingX(t, cfg.size)),
			s.Radius(t.Radius),
			s.Background(bg),
			s.Align(s.Start),
			s.BorderWidth(1),
			s.BorderColor(border),
		}
		if !cfg.disabled {
			attrs = append(attrs, s.Hover(s.BorderColor(hover)))
		}
		el := ui.Row().Style(attrs...)
		el = joinRadius(el, t.Radius)
		var inp ui.Element
		el.Children(func() {
			// 外层 TextArea 容器负责边框与内边距。内层再包一层 Grow Box：否则
			// 宽度占满的 TextArea 会挤走后面的清除按钮，clear 落到框外下一行
			// （IN-P1-01）；这也与 TextInput 的做法一致。
			wrap := ui.Box().Style(s.Grow(1))
			wrap.Children(func() {
				ta := ui.TextArea(value)
				// 原生 TextArea 无 Lines 时至少 3 行，TextAreaRows(1)/(2) 会被它的
				// 3 行下限吃掉；按 rows 固定可见行数（超出后滚动），与 HTML rows 一致。
				ta = ta.Lines(rows, rows)
				if cfg.label != "" {
					ta.Label(cfg.label)
				}
				if cfg.ph != "" {
					ta.Placeholder(cfg.ph)
				}
				if cfg.maxLen > 0 {
					ta.MaxLength(cfg.maxLen)
				}
				ta.ReadOnly(cfg.readonly)
				if cfg.onSub != nil {
					onSub, blocked := cfg.onSub, cfg.disabled || cfg.readonly
					ta.OnSubmit(func() {
						if blocked {
							return
						}
						onSub()
					})
				}
				tattrs := []s.Attr{
					s.Width(s.Fill),
					// 与 TextInput 的内层一致：窄容器里允许收缩到可用宽度。
					s.MinWidth(0),
					s.MinHeight(0),
					s.BorderWidth(0),
					s.BorderColor(s.Transparent),
					s.Padding(0),
					s.Radius(0),
					s.Background(s.Palette.Surface),
					s.FontSize(internal.ControlFont(t, cfg.size)),
				}
				if cfg.disabled {
					tattrs = append(tattrs, s.Background(internal.FillDisabled(t)), s.TextColor(internal.TextDisabled(t)))
				}
				if cfg.ph != "" {
					tattrs = append(tattrs, s.PlaceholderColor(inputPlaceholderColor(t, cfg)))
				}
				inp = ta.Style(tattrs...)
			})
			// 清除按钮（antd allowClear）：TextArea 与 Input 同样支持。有值即
			// 显示，不依赖悬停（同 TextInput，见其注释）。antd 的 TextArea 把
			// 清除图标放在框内右上角（textarea.js：top = paddingXS、inline-end =
			// paddingInline），不是跟在文字后面。这里把 grow 输入区作为第一个
			// Row 子项、clear 作为定宽第二子项（Row 顶部对齐），clear 就固定在
			// 框内右上角；marginTop 让它的上沿离框顶约 8px（antd paddingXS）。
			// 必须放在 el.Children 内：早先它在 Children 回调之后创建，会挂到
			// TextArea 的父节点上（卡片/列），从而出现在整个输入框下方左侧。
			if cfg.allowClear && !cfg.disabled && !cfg.readonly {
				ui.Show(func() bool { return value.Get() != "" }, func() {
					btn := clearControl(t, func() {
						value.Set("")
						if cfg.onChg != nil {
							cfg.onChg()
						}
					})
					btn.Style(s.MarginTop(t.Space(1)))
				})
			}
		})
		fireInputEvents(inp, cfg)
		el = el.Disabled(cfg.disabled).DimDisabled(false)
		if cfg.readonly {
			el = el.ReadOnly(true)
		}
		// 聚焦描边：FocusWithin 状态样式（内层输入聚焦时生效）。
		if !cfg.disabled {
			inputFocusRing(el, t, cfg)
		}
		return bindFormInvalidInput(el, t, cfg, inv)
	}
	if cfg.showCount {
		// antd showCount：右下角「当前 / 上限」统计，45% 文字色（随信号更新）。
		col := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
		col.Children(func() {
			build()
			limit := ""
			if cfg.maxLen > 0 {
				limit = " / " + strconv.Itoa(cfg.maxLen)
			}
			cnt := ui.Row().Style(s.Width(s.Fill), s.Justify(s.End))
			cnt.Children(func() {
				// 与 MaxLength 同口径：HTML maxlength / MyGo 按 UTF-16 码元计数
				// （emoji 等增补平面字符算 2），否则计数器会低估、到上限也到不了 5。
				ui.Text(func() string {
					return strconv.Itoa(len(utf16.Encode([]rune(value.Get())))) + limit
				}).Style(
					s.TextColor(internal.TextTertiary(t)),
					s.FontSize(t.FontSize),
					s.SingleLine(true),
				)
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
//	q := ui.NewSignal("")
//	ant.SearchInput(q, ant.Placeholder("搜索…"), ant.OnSubmit(app.search))
func SearchInput(query *ui.Signal[string], opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{size: internal.SizeMiddle}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)
	size := cfg.size

	// 与右侧主色按钮首尾相接（antd Input.Search + Space.Compact）：
	// 按钮复用 Button 的 solid 色板（悬停提亮、按下加深、禁用配色），
	// 悬停 / 按下 / 禁用用样式状态表达。
	build := func() ui.Element {
		inp := TextInput(query, opts...)
		return inp.Style(s.Grow(1))
	}
	search := func() {
		h := internal.ControlHeight(t, size)
		pal := buttonPalette2(t, "solid", "primary", false)
		if cfg.disabled {
			pal = buttonDisabled(t, "solid")
		}
		attrs := []s.Attr{
			s.Height(h),
			s.MinWidth(h + t.Space(2)),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Radius(0),
			s.Padding(0, t.Space(2)),
			s.Background(pal.Bg),
			s.BorderWidth(1),
			s.BorderColor(pal.Border),
			s.TextColor(pal.Fg),
		}
		if !cfg.disabled {
			attrs = append(attrs,
				s.Hover(s.Background(pal.BgHover), s.BorderColor(pal.BorderHover), s.TextColor(pal.FgHover)),
				s.Pressed(s.Background(pal.BgPressed), s.BorderColor(pal.BorderPressed), s.TextColor(pal.FgPressed)),
			)
		}
		btn := ui.ButtonBase().Style(attrs...).Label(loc().Search)
		if cfg.disabled {
			// 禁用配色已由 buttonDisabled 显式给出，关闭 MyGo 的 50% 自动淡出
			// （否则 #F5F5F5 / #D9D9D9 被洗成 #FAFAFA / #EAEAEA，与紧邻的
			// 禁用输入框颜色不一致）。
			btn = btn.Disabled(true).DimDisabled(false)
		}
		btn.Children(func() {
			// 图标颜色跟随按钮文字色（含 Hover / Pressed 状态）。
			Icon(Search, IconSizeDIP(internal.Rem(t, 1.0)))
		})
		btn.OnClick(func() {
			if cfg.disabled {
				return
			}
			if cfg.onSub != nil {
				cfg.onSub()
			}
		})
	}
	// antd Input.Search 默认 width:100%：输入框占满剩余宽度，按钮贴右端。
	return compactGroup([]compactCell{
		{fn: func() { build() }, grow: true},
		{fn: search},
	}).Style(s.Width(s.Fill))
}

// numberInputWidthUnits / numberInputWidthAffixUnits NumberInput 的默认宽度
// （主题单位）：antd InputNumber 默认 90px、带前后缀约 128px，按 4px 留白单位
// 折算为 22.5 / 32 单位。
const (
	numberInputWidthUnits      = 22.5
	numberInputWidthAffixUnits = 32
)

// NumberInput 数字输入（antd InputNumber）。值由调用方以信号持有（*ui.Signal[float64]）；
// 取值区间与步长走 Option（不传 NumberRange 时不限制取值，步长默认 1）。共享选项的
// 生效范围同 TextInput（Size / Disabled / OnChange / OnSubmit / Placeholder /
// AllowClear / AriaLabel / Invalid 与 Warning 可用；Loading / OnClick
// 暂不支持）：
//
//	port := ui.NewSignal(8080.0)
//	ant.NumberInput(port,
//	    ant.NumberRange(1, 65535),
//	    ant.OnChange(app.restart))
//
// 自绘 antd 形态：一个输入框 + 右侧上下两个步进按钮共用外框。MyGo 原语
// 的 NumberInput 是「文本输入框 + 两个独立描边按钮」的组合，套进带边框的
// inputFrame 后会盖住外框上下边、行尾只剩一段圆角残片，所以这里改为
// 用 TextInput 与步进按钮自行拼装。
func NumberInput(value *ui.Signal[float64], opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{size: internal.SizeMiddle}
	applyOptions(cfg, opts)
	lo, hi, step := cfg.numberBounds()
	if !cfg.numRange {
		// antd InputNumber 没有默认上下限：未传 NumberRange 时不截断
		// （Slider 的 0–100 默认不在此处，它各自调用 numberBounds）。
		lo, hi = math.Inf(-1), math.Inf(1)
	}
	t := ui.Untrack(c.Theme)
	h := internal.ControlHeight(t, cfg.size)
	// 步进按钮列宽（antd 约 22px）。
	handlerW := t.Space(5.5)
	// 输入框与按钮列之间留 4px，避免数字贴住按钮。
	// antd InputNumber 默认宽度 90px（不随父容器拉满）；带前缀 / 后缀时按内容加宽，
	// 避免数值被截断。需要满宽时由调用方在返回值上 .Style(s.Width(s.Fill))。
	width := t.Space(numberInputWidthUnits)
	if cfg.prefix != nil || cfg.suffix != nil {
		width = t.Space(numberInputWidthAffixUnits)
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

	// 编辑缓冲：用户键入的原文保留到失焦，不做逐帧格式化（否则输入
	// “1.” 会被改写成 “1”）。
	text := ui.NewSignal(format(value.Peek()))
	// 是否悬停在外框上（含内部子元素）：步进按钮列的显隐门槛。
	hovered := ui.NewSignal(false)

	inv := formItemInvalidSnapshot()
	bg, border, hover := inputFrameColors(t, cfg, inv.staticForStyle())
	frameAttrs := []s.Attr{
		s.Width(width),
		s.Height(h),
		s.Padding(0, t.Space(1), 0, internal.InputPaddingX(t, cfg.size)),
		s.Radius(t.Radius),
		s.Background(bg),
		s.Align(s.Center),
		s.Gap(t.Space(1)),
		s.BorderWidth(1),
		s.BorderColor(border),
	}
	if !cfg.disabled {
		frameAttrs = append(frameAttrs, s.Hover(s.BorderColor(hover)))
	}
	frame := ui.Row().Style(frameAttrs...)
	frame = joinRadius(frame, t.Radius)
	frame.OnHover(func(in bool) {
		hovered.Set(in)
	})

	stepBy := func(delta float64) {
		cur := value.Peek()
		v := clamp(cur + delta)
		if v != cur {
			value.Set(v)
			if cfg.onChg != nil {
				cfg.onChg()
			}
		}
		text.Set(format(v))
	}

	var inp ui.Element
	frame.Children(func() {
		if cfg.prefix != nil {
			cfg.prefix()
		}
		// 同 TextInput：包一层 Box，避免与上一页同位置的 TextArea 节点复用编辑器状态。
		numWrap := ui.Box().Style(s.Grow(1))
		numWrap.Children(func() {
			ti := ui.TextInput(text)
			if cfg.label != "" {
				ti.Label(cfg.label)
			}
			if cfg.ph != "" {
				ti.Placeholder(cfg.ph)
			}
			if cfg.readonly {
				ti.ReadOnly(true)
			}
			// 用户键入：仅在是区间内的合法数字时写回信号并触发回调。
			ti.OnChange(func() {
				if cfg.disabled {
					return
				}
				// ParseFloat 会接受 "Inf"/"Infinity" 等字面量并返回 ±Inf；无默认
				// 上下限时 Inf 能通过下面的区间比较，写进信号后显示成 "+Inf"。
				if v, err := strconv.ParseFloat(strings.TrimSpace(text.Peek()), 64); err == nil &&
					!math.IsInf(v, 0) && !math.IsNaN(v) && v >= lo && v <= hi {
					v = clamp(v)
					if v != value.Peek() {
						value.Set(v)
						if cfg.onChg != nil {
							cfg.onChg()
						}
					}
				}
			})
			// 上下方向键步进（antd InputNumber 键盘行为）。
			ti.OnTextKey(func(k ui.TextKey) bool {
				if cfg.disabled || cfg.readonly || k.Mods != 0 {
					return false
				}
				switch k.Key {
				case ui.KeyUp:
					stepBy(step)
					return true
				case ui.KeyDown:
					stepBy(-step)
					return true
				}
				return false
			})
			// OnSubmit（antd onPressEnter）：与 TextInput 一致。
			if cfg.onSub != nil {
				onSub, blocked := cfg.onSub, cfg.disabled || cfg.readonly
				ti.OnSubmit(func() {
					if blocked {
						return
					}
					onSub()
				})
			}
			attrs := []s.Attr{
				s.Width(s.Fill),
				s.BorderWidth(0),
				s.BorderColor(s.Transparent),
				s.Padding(0),
				s.Radius(0),
				s.Background(s.Palette.Surface),
				s.FontSize(internal.ControlFont(t, cfg.size)),
			}
			if cfg.disabled {
				attrs = append(attrs, s.Background(internal.FillDisabled(t)), s.TextColor(internal.TextDisabled(t)))
			}
			if cfg.ph != "" {
				attrs = append(attrs, s.PlaceholderColor(inputPlaceholderColor(t, cfg)))
			}
			inp = ti.Style(attrs...)
		})

		// 程序写入 value 或输入失焦时，把编辑缓冲重新对齐到格式化后的值
		// （聚焦期间的键入不被覆盖）。
		type displayState struct {
			v       float64
			focused bool
		}
		ui.Watch(func() displayState {
			return displayState{v: value.Get(), focused: inp.Focused()}
		}, func(cur, _ displayState) {
			if !cur.focused {
				text.Set(format(cur.v))
			}
		})

		// 清除按钮（antd allowClear）：InputNumber 与 Input 同款（genAllowClearStyle），
		// 有值即显示，不依赖悬停；点击回到区间内的「零」（NumberRange 不含 0 时
		// 取最近的边界，否则会清出一个越界值）。值已在边界「零」上时没有可清除
		// 的变化：不显示清除按钮，点击也不会空触发 OnChange。
		if cfg.allowClear && !cfg.disabled && !cfg.readonly {
			clearTo := clamp(0)
			ui.Show(func() bool { return value.Get() != clearTo }, func() {
				clearControl(t, func() {
					cur := value.Peek()
					value.Set(clearTo)
					text.Set(format(clearTo))
					if clearTo != cur && cfg.onChg != nil {
						cfg.onChg()
					}
				})
			})
		}
		// 后缀（单位/图标）：与 Input 一致，紧贴输入区右侧、步进列之前。
		if cfg.suffix != nil {
			cfg.suffix()
		}

		// antd InputNumber：禁用 / 只读时隐藏步进按钮列（display:none）；默认态也不显示
		// （handleOpacity 0），悬停或聚焦时才展开。v2 用 OnHover 信号 + Focused 绑定
		// 驱动 ui.Show（样式状态无法切换子元素显隐）。
		ui.Show(func() bool {
			return !cfg.disabled && !cfg.readonly && (hovered.Get() || inp.Focused())
		}, func() {
			handlers := ui.Column().Style(
				s.Height(h-t.Space(0.5)),
				s.Width(handlerW),
				// 与输入区之间的 1px 分隔线（antd action 的左边框）。
				s.BorderWidth(0, 0, 0, 1),
				s.BorderColor(s.Palette.Border),
			)
			handlers.Children(func() {
				half := (h - t.Space(0.5)) / 2
				for _, ar := range []struct {
					icon string
					dir  float64
				}{
					{Up, step},
					{Down, -step},
				} {
					exhausted := func() bool {
						// 用 Get：在 Disabled 绑定里读取时跟随 value 变化。
						return ar.dir > 0 && value.Get() >= hi || ar.dir < 0 && value.Get() <= lo
					}
					battrs := []s.Attr{
						s.Width(s.Fill),
						s.Height(half),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Radius(t.Radius * 0.5),
						s.TextColor(s.Palette.TextMuted),
						s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
						// 到达边界（或禁用）时保持静默外观，不残留悬停高亮。
						s.Disabled(s.Background(s.Transparent), s.TextColor(s.Palette.TextMuted)),
					}
					if ar.dir < 0 {
						// antd action-down 的上边框：上下两个步进按钮之间的分隔线。
						battrs = append(battrs, s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))
					}
					btn := ui.ButtonBase().Style(battrs...).Disabled(func() bool {
						return cfg.disabled || exhausted()
					}).DimDisabled(false)
					btn.Children(func() {
						// 图标颜色跟随按钮文字色（含 Hover 状态）。
						Icon(ar.icon, IconSizeDIP(internal.Rem(t, 0.55)))
					})
					btn.OnClick(func() {
						if cfg.disabled || exhausted() {
							return
						}
						stepBy(ar.dir)
					})
				}
			})
		})
	})
	frame = frame.Disabled(cfg.disabled).DimDisabled(false)
	if cfg.readonly {
		frame = frame.ReadOnly(true)
	}
	// 聚焦描边与 Input 一致：1px 状态色 + 2px 10% 光环（FocusWithin 状态样式）。
	if !cfg.disabled {
		inputFocusRing(frame, t, cfg)
	}
	return bindFormInvalidInput(frame, t, cfg, inv)
}

// stepDecimals 返回步长的小数位数（0.01 → 2）。
func stepDecimals(step float64) int {
	s := strconv.FormatFloat(step, 'f', -1, 64)
	if i := strings.IndexByte(s, '.'); i >= 0 {
		return len(s) - i - 1
	}
	return 0
}
