package ant

import (
	"math"
	"strconv"
	"strings"
	"time"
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

// InputShowCount 单行 TextInput 显示字数统计（antd Input showCount）：输入框
// 右侧 suffix 区内的「当前 / 上限」（未设 InputMaxLength 时只显示当前数）。
// 计数口径与 InputMaxLength 一致，按 UTF-16 码元（emoji 算 2）。
func InputShowCount() ControlOption { return func(c *controlConfig) { c.showCount = true } }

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

// PlaceholderColor 自定义输入框的占位文字颜色，仅由 TextInput、PasswordInput、
// SearchInput、TextArea、NumberInput、TextInputBuffer、TextAreaBuffer、Mentions
// 及旧单值 TreeSelect 的 ShowSearch 搜索输入框读取。其它接收 ControlOption 的
// 控件（如 Combobox、Autocomplete、SelectSearch、TokenField、Select、Cascader、
// 日期时间）会忽略此选项。未指定时沿用 antd colorTextPlaceholder；禁用时始终
// 使用 colorTextDisabled，已有输入值时不显示占位文字。
//
// 默认 Light / Dark 保留 antd 的低对比 colorTextPlaceholder（约 1.84:1 / 2.25:1），
// 不改变默认视觉；需要更高可读性时，可传 ui.Current().Theme().TextMuted
// （约 7.00:1 / 8.21:1），或改用已经提高该 token 的 HighContrast 预设。
func PlaceholderColor(col s.Color) ControlOption {
	return func(c *controlConfig) { c.placeholderColor = &col }
}

// inputPlaceholderColor 占位文字色：禁用态用 colorTextDisabled（antd），其余为
// 调用方指定的 PlaceholderColor，未指定时回退 colorTextPlaceholder。
func inputPlaceholderColor(t *ui.Theme, cfg *controlConfig) s.Color {
	if cfg.disabled {
		return internal.TextDisabled(t)
	}
	if cfg.placeholderColor != nil {
		return *cfg.placeholderColor
	}
	return internal.PlaceholderColor(t)
}

// textAreaMotion antd input/style/textarea.js:16：原生 textarea 声明
// transition: all motionDurationSlow（300ms，未写 timing-function → CSS 默认
// ease），覆盖共享 outlined 的边框与 :focus-within 阴影。TextArea 与
// TextAreaBuffer 两个自建外框使用同一时长/曲线。
var textAreaMotion = ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}

// inputFrameColors 输入框外框三态配色的单一来源（TextInput / TextArea /
// NumberInput 与 DateInput / TimeInput / DateRangeInput 共用，避免状态色
// 规则漂移）：返回底色、常规描边、悬停描边。
// 禁用态由 antd 配色显式绘制（灰底 + 常规描边），悬停描边不生效。
func inputFrameColors(t *ui.Theme, cfg *controlConfig, invalid bool) (bg, border, hover s.Color) {
	bg, border = t.Surface, t.Border
	hover = inputStatusColorWith(t, cfg.inputStatus(), invalid)
	if inputEffectiveStatusWith(cfg.inputStatus(), invalid) != "" {
		// 校验态常驻描边（Invalid / Warning / 所在 FormItem 校验失败）；悬停
		// 仍取对应语义色的 hover 阶（antd hoverBorderColor = colorErrorBorderHover /
		// colorWarningBorderHover），不能停在静态色上没反馈。
		border = inputStatusBaseWith(t, cfg.inputStatus(), invalid)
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
	bg, border, _ := inputFrameColors(t, cfg, inv.staticForStyle())
	r := internal.ControlRadius(t, cfg.size)
	attrs := []s.Attr{
		s.Width(s.Fill),
		s.Height(internal.ControlHeight(t, cfg.size)),
		s.Padding(0, internal.InputPaddingX(t, cfg.size)),
		// 尺寸圆角：small 4 / middle 6 / large 8（antd borderRadiusSM / LG）。
		s.Radius(r),
		s.Background(bg),
		s.Align(s.Center),
		s.Gap(t.Space(1)),
		s.BorderWidth(1),
		s.BorderColor(border),
		// antd 6 Input：`transition: all .2s`（未写 timing-function，即 CSS
		// ease = cubic-bezier(.25,.1,.25,1)，不是 motionEaseInOut）；悬停 /
		// 聚焦描边与聚焦光环都随之 200ms 过渡。
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS},
			Colors:    true,
			Shadow:    true,
		}),
	}
	// 悬停/聚焦边色由 inputFocusRing 的互斥 When 层负责：MyGo 的状态合并
	// 顺序 Hover 晚于 FocusWithin（style/attr.go:190-193），若保留
	// s.Hover(BorderColor())，鼠标悬停中点击聚焦会停在 hover 色。
	el := ui.Row().Style(attrs...)
	el = joinRadius(el, r)
	return bindFormInvalidInput(el, t, cfg, inv)
}

// clearIcon antd allowClear 的清除图标：实心圆叉（CloseCircleFilled，12px）。
// 色阶对齐 antd genAllowClearStyle：colorTextQuaternary（25%）→ hover
// colorIcon（45%）→ active colorText（88%）；不再一悬停就跳到正文色。
func clearIcon() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Box().Style(
		s.Width(t.Space(3)),
		s.Height(t.Space(3)),
		s.Radius(t.Space(1.5)),
		s.Background(internal.TextQuaternary(t)),
		s.Hover(s.Background(internal.TextTertiary(t))),
		s.Pressed(s.Background(t.Text)),
		// antd input/style/index.js:307-337 genAllowClearStyle：清除图标
		// `transition: color 300ms`（未写 timing-function → CSS ease），
		// hover 从 colorTextQuaternary 到 colorIcon、active 到 colorText。
		// 本库用圆底 Box 的 Background 模拟 currentColor 的实心圆叉，故
		// 给同一 Box 的背景色挂同一 300ms Colors 过渡。
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true}),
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

// inputFocusRing 开关态：聚焦为 1px 状态色描边 + 2px 10% 同色光环（antd
// box-shadow controlOutline），悬停为对应语义的 hover 边色，不改变布局尺寸。
// 调用方应在构建期调用一次，不要放进 `if inp.Focused()` 这类一次性判断里。
// 边框色不能直接用 s.Hover(BorderColor)：MyGo 状态合并顺序 FocusWithin 在前、
// Hover 在后（style/attr.go:190-193），鼠标悬停中点击聚焦时 hover 边色会盖掉
// 聚焦 active 边色（实测 TextInput 点击后停在 64,150,255）。因此 hover 用
// OnHover 信号，悬停/聚焦边色由互斥的 When 层决定，FocusWithin 只保留 shadow。
func inputFocusRing(el ui.Element, t *ui.Theme, cfg *controlConfig) {
	inputFocusRingWithHover(el, t, cfg, nil)
}

// inputFocusRingWithHover 与 inputFocusRing 相同，但让调用方能复用边框
// hover 信号做同帧起跑的其它过渡（NumberInput 的动作列）。hovered 为 nil
// 时按原行为新建。OnHover 是单回调，添加第二个会覆盖边框的绑定。
func inputFocusRingWithHover(el ui.Element, t *ui.Theme, cfg *controlConfig, hovered *ui.Signal[bool]) {
	col := inputFocusBorderWithHover(el, t, cfg, hovered)
	el.Style(s.FocusWithin(
		s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 2, Color: col.Alpha(0.1)}),
	))
}

// inputFocusBorder 只安装 inputFocusRing 的悬停/聚焦边色，返回 active 边色。
// 复合输入控件若自带分段原生焦点指示（TimeInput），由调用方只调用本函数而
// 不叠加外框 shadow，避免键盘 Tab 时原生分段环与外层光环形成双环。
func inputFocusBorder(el ui.Element, t *ui.Theme, cfg *controlConfig) s.Color {
	return inputFocusBorderWithHover(el, t, cfg, nil)
}

func inputFocusBorderWithHover(el ui.Element, t *ui.Theme, cfg *controlConfig, hovered *ui.Signal[bool]) s.Color {
	invalid := formItemInvalidSnapshot().staticForStyle()
	col := inputStatusBaseWith(t, cfg.inputStatus(), invalid)
	_, _, hoverCol := inputFrameColors(t, cfg, invalid)
	if hovered == nil {
		hovered = ui.NewSignal(false)
	}
	el.Style(
		s.When(func() bool { return hovered.Get() && !el.FocusWithin() }, s.BorderColor(hoverCol)),
		s.When(func() bool { return el.FocusWithin() }, s.BorderColor(col)),
	)
	el.OnHover(func(in bool) { hovered.Set(in) })
	return col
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
// captureTextInput 仅供包内包装控件使用（不导出）：把 textInput 实际构建出的
// 内层 ui.TextInput 原语写进 out。外层 inputFrame 本身不可聚焦；Mentions /
// Autocomplete 等包装控件要把 Expanded / ActiveDescendant 挂到真正持有焦点的
// 内层输入框上，读屏才读得到（挂在外层包装上无效）。
func captureTextInput(out *ui.Element) ControlOption {
	return func(c *controlConfig) { c.captureInner = out }
}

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
				// 常规尺寸下 MyGo 输入框的自然行高放得进外框内容区（Fill 即可）；
				// 紧凑密度 Small 的外框只有 18px，内容区 16px 小于自然行高，内层
				// 不透明底色会上下盖住描边，只剩左右括号。此时像 NumberInput
				// 一样显式收束到内容高，避免文字以外的高度溢出。
				innerH := internal.ControlHeight(t, cfg.size) - 2*internal.LineWidth
				heightAttr := s.Height(s.Fill)
				if innerH < t.FontSize*1.5 {
					heightAttr = s.Height(innerH)
				}
				attrs := []s.Attr{
					s.Width(s.Fill),
					heightAttr,
					// MyGo 1.0 原生输入框默认有最小宽度；置于固定宽容器（如分页快跳）
					// 时要允许收窄到容器宽度（同 v1 行为）。
					s.MinWidth(0),
					// 小档外框仅 24px 高（紧凑 Small 18px），去掉原生最小高度限制，避免内层盖住上下描边。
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
				// 包内包装控件需要拿到内层可聚焦的输入框（见 captureTextInput）。
				// ti 是 *ui.TextInputElement，Style 返回的 inp 即该 TextField 节点
				// 的 ui.Element 句柄；ARIA 状态挂到它上面才生效。
				if cfg.captureInner != nil {
					*cfg.captureInner = inp
				}
			})
			fireInputEvents(inp, cfg)
			if cfg.suffix != nil {
				cfg.suffix()
			}
			// 单行 showCount：antd 把计数作为 affix suffix 放在框内右侧（颜色
			// colorTextDescription 45%）；与 TextArea 的右下 data-count 位置不同。
			if cfg.showCount {
				limit := ""
				if cfg.maxLen > 0 {
					limit = " / " + strconv.Itoa(cfg.maxLen)
				}
				ui.Text(func() string {
					return strconv.Itoa(len(utf16.Encode([]rune(value.Get())))) + limit
				}).Style(
					s.TextColor(internal.TextTertiary(t)),
					s.FontSize(internal.ControlFont(t, cfg.size)),
					s.SingleLine(true),
				)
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
						// SearchInput 注入：清除（antd onSearch source='clear'）也要提交。
						if cfg.onClear != nil {
							cfg.onClear()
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
		hover := ui.NewSignal(false)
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
		btn.OnHover(func(in bool) { hover.Set(in) })
		// 内置图标集只有 Eye（无 EyeInvisible）：隐藏态是灰色睁眼；显示明文时
		// 在眼睛上叠一条斜线（Draw），对应 antd 的 EyeInvisibleOutlined 二态，
		// 不再只靠颜色区分。颜色沿用 colorIcon（45%）/ 显示态主色，hover 与
		// antd input/style/index.js:411-418 一样转 colorIconHover（colorText）：
		// 该图标 `transition: all 300ms`（缺省 CSS ease）也随之补间。
		btn.Children(func() {
			sz := t.Space(3.5)
			ui.ZStack().Style(s.Width(sz), s.Height(sz)).Children(func() {
				Icon(Eye, IconSizeDIP(sz)).Style(s.TextColor(func() s.Color {
					if hover.Get() {
						return s.Palette.Text
					}
					if shown.Get() {
						return s.Palette.Accent
					}
					return internal.TextTertiary(t)
				}), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true}))
				ui.Show(shown, func() {
					ui.Box().Style(s.Width(sz), s.Height(sz)).Draw(func(p *ui.Painter, r ui.Rect) {
						var slash ui.Path
						slash.MoveTo(r.X+r.W*0.16, r.Y+r.H*0.84).LineTo(r.X+r.W*0.84, r.Y+r.H*0.16)
						p.StrokePath(&slash, 1.5, s.Palette.Accent)
					})
				})
			})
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
		bg, border, _ := inputFrameColors(t, cfg, invalid)
		// 行高对齐 antd：lineHeight 1.5715 × fontSize（标准档 14→22px），
		// 外框高 = 上下 padding 8 + rows×22 + 上下 1px 描边（antd rows=3 → 76，
		// rows=6 → 142；此前 1.7×14=24/行 偏高了 2px/行）。
		r := internal.ControlRadius(t, cfg.size)
		font := internal.ControlFont(t, cfg.size)
		lineRatio := float32(1.5715)
		padV := t.Space(1)
		if cfg.size == internal.SizeLarge {
			// antd large：fontSizeLG 16 / lineHeightLG 1.5（24/行）/ paddingBlockLG 7。
			lineRatio = 1.5
			padV = t.Space(1.75)
		}
		minH := 2*padV + float32(rows)*font*lineRatio + 2*internal.LineWidth
		attrs := []s.Attr{
			s.MinHeight(minH),
			s.Padding(padV, internal.InputPaddingX(t, cfg.size)),
			s.Radius(r),
			s.Background(bg),
			s.Align(s.Start),
			s.BorderWidth(1),
			s.BorderColor(border),
			// antd input/style/textarea.js:16 的 all 300ms CSS ease 覆盖
			// outlined border 与 focus-within 阴影（TextInput 为 200ms）。
			ui.Animate(&ui.Transition{Animation: textAreaMotion, Colors: true, Shadow: true}),
		}
		// 悬停/聚焦边色由 inputFocusRing 的互斥 When 层负责（同上）。
		el := ui.Row().Style(attrs...)
		el = joinRadius(el, r)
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
					s.FontSize(font),
					// MyGo TextArea 默认行高 1.7em；显式压到 antd 的 1.5715，
					// 否则内容/插入符与按 22px 算出的外框对不齐。
					s.LineHeight(lineRatio),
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

// SearchEnterButton 搜索框右侧显示主色实底 Enter 按钮（antd Input.Search 的
// enterButton）：默认 false 是 antd 默认的白底描边 icon-only 按钮；传入本选项
// 后为 primary solid（主色实底 + 白图标）。按钮始终是 icon-only 方形。
func SearchEnterButton() ControlOption { return func(c *controlConfig) { c.searchEnterButton = true } }

// SearchInput 搜索框（antd Input.Search）：输入框 + 右侧附着的搜索按钮（antd
// 的 .ant-input-search-button）。默认按钮为白底描边 icon-only（antd 默认）；
// SearchEnterButton() 切换为主色实底。Enter、点击按钮、点击 AllowClear 清除
// 都触发 OnSubmit（清除对应 antd onSearch(..., {source:'clear'})）。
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

	// 与右侧按钮首尾相接（antd Input.Search + Space.Compact）：默认按钮复用
	// Button 默认描边色板，SearchEnterButton 的实底色板（悬停 / 按下 / 禁用）。
	// 清理由 TextInput 内部执行，这里追加一个内部选项挂上 onClear → OnSubmit。
	inputOpts := make([]ControlOption, 0, len(opts)+1)
	inputOpts = append(inputOpts, opts...)
	inputOpts = append(inputOpts, func(cc *controlConfig) {
		cc.onClear = func() {
			if cfg.onSub != nil {
				cfg.onSub()
			}
		}
	})
	build := func() ui.Element {
		inp := TextInput(query, inputOpts...)
		return inp.Style(s.Grow(1))
	}
	search := func() {
		h := internal.ControlHeight(t, size)
		// antd：默认 color=default（白底 1px 描边 icon-only，宽 = 按钮高）；
		// enterButton 才有 color=primary + variant=solid。
		palVariant, palColor := "outlined", ""
		if cfg.searchEnterButton {
			palVariant, palColor = "solid", "primary"
		}
		pal := buttonPalette2(t, palVariant, palColor, false)
		if cfg.disabled {
			pal = buttonDisabled(t, palVariant)
		}
		// 方形 icon-only：宽度 = 高度（antd .ant-btn-icon-only { width: btn-height }），
		// 不再用 h+8 的宽按钮，否则白底默认态的轮廓会显成矩形。
		attrs := []s.Attr{
			s.Width(h),
			s.MinWidth(h),
			s.Height(h),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Radius(0),
			s.Padding(0),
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

// numberInputActionsMotion 对齐 antd 6.7.2 input-number/style/index.js:171-200
// 的 input-mode `.actions`：默认 width=handleVisibleWidth(0)、opacity=0；
// 悬停输入框或其中任一控件聚焦时 width=handleWidth(22px)、opacity=1，
// `transition: all motionDurationMid` → 200ms、缺省 CSS ease。动作列本身
// 用该过渡；内部 action 的 200ms linear 颜色/高度过渡另由按钮承担。
var numberInputActionsMotion = ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}

// NumberInput 数字输入（antd InputNumber）。值由调用方以信号持有（*ui.Signal[float64]）；
// 取值区间与步长走 Option（不传 NumberRange 时不限制取值，步长默认 1）。共享选项的
// 生效范围同 TextInput（Size / Disabled / OnChange / OnSubmit / Placeholder /
// AllowClear / AriaLabel / Invalid 与 Warning 可用；Loading / OnClick
// 暂不支持）：
// enabled 且 controls 未关闭时默认遵循 antd handleVisible="auto"：动作列默认
// 隐藏，悬停输入框或其中任一控件聚焦时200ms展开。NumberInputHandleVisible() 对应
// 组件 token handleVisible=true，动作列从初始即宽22/不透明1、输入区初始让位；
// 禁用 / 只读 / controls=false（NumberInputControls(false)）仍不渲染动作列，输入区
// 用完整可用宽。controls=false 只隐藏按钮，键盘 ↑/↓ 步进仍生效。步进按钮有
// NumberIncrease / NumberDecrease 朗读名，可 Tab 聚焦、Enter 步进。
// NumberInputUpIcon / NumberInputDownIcon 可分别替换两个步进字形（antd
// controls={{upIcon,downIcon}}）；空串或未传保持默认 Up/Down。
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
	r := internal.ControlRadius(t, cfg.size)
	// 外框内容高（扣掉上下 1px 描边）：步进列与内层 TextInput 都按这个高度，
	// 小号 / 紧凑档才不会顶破上下描边。
	contentH := h - 2*internal.LineWidth
	// 步进按钮列宽（antd 约 22px）。
	handlerW := t.Space(5.5)
	// 输入框与按钮列之间留 4px，避免数字贴住按钮。
	// antd InputNumber 默认宽度 90px（不随父容器拉满）；带前缀 / 后缀时按内容加宽，
	// 避免数值被截断。需要满宽时由调用方在返回值上 .Style(s.Width(s.Fill))。
	width := t.Space(numberInputWidthUnits)
	if cfg.prefix != nil || cfg.suffix != nil {
		width = t.Space(numberInputWidthAffixUnits)
	}
	// 步进列紧贴外框右内缘（antd actions 在 border 内缘不留 padding）；禁用 /
	// 只读没有步进列，恢复 Input 常规右内边距（11），文字两侧对称。
	framePadR := internal.InputPaddingX(t, cfg.size)
	if !cfg.disabled && !cfg.readonly && !cfg.numControlsOff {
		framePadR = 0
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
	inv := formItemInvalidSnapshot()
	bg, border, _ := inputFrameColors(t, cfg, inv.staticForStyle())
	frameAttrs := []s.Attr{
		s.Width(width),
		s.Height(h),
		s.Padding(0, framePadR, 0, internal.InputPaddingX(t, cfg.size)),
		// 尺寸圆角：small 4 / middle 6 / large 8（antd borderRadiusSM / LG）。
		s.Radius(r),
		s.Background(bg),
		s.Align(s.Center),
		s.Gap(t.Space(1)),
		s.BorderWidth(1),
		s.BorderColor(border),
		// antd InputNumber 继承 Input 的 `transition: all .2s`（CSS ease）：
		// 悬停描边与聚焦后的 1px 主色边 + 2px 10% 光环都走 200ms 过渡。
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS},
			Colors:    true,
			Shadow:    true,
		}),
	}
	// 悬停/聚焦边色由 inputFocusRing 的互斥 When 层负责（同上）。
	frame := ui.Row().Style(frameAttrs...)
	frame = joinRadius(frame, r)
	// input-number/style/index.js:197 以根元素的 :hover / .focused 展开 actions；
	// Group 把根的 FocusWithin 借给槽内动作列；悬停由与边框共用的即时
	// OnHover 信号驱动，避免 GroupHover 的额外一帧滞后。
	frame = frame.Group()
	actionsHover := ui.NewSignal(false)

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
		// MinWidth(0)：让输入区在固定总宽（默认 90px）里允许收缩，为步进列
		// 让位；否则内层输入的最小宽度把它顶出外框，右侧描边 / 步进箭头会
		// 溢出到框外（NumberInput 窄宽度被裁成 "[12]"、箭头游离）。
		numWrap := ui.Box().Style(s.Grow(1), s.MinWidth(0))
		numWrap.Children(func() {
			// MyGo TextInput 对父级 flex 的动态宽度不重排（但对内层 Box
			// 自身 Width 属性变化会逐帧跟随）。中间 Box 把 numWrap 的实测
			// 宽度作为自身 Width，TextInput 用 Fill：actions 显隐导致输入区
			// 收展时，不会留下文字/光标在动作列下面。外层仍 Grow 自适应
			// 前缀/后缀/AllowClear 对可用宽的动态变化。
			fit := ui.Box().Style(
				s.Width(func() float32 { return numWrap.Size().Get().Width }),
				s.Height(contentH),
				s.Overflow(s.Clip),
			)
			fit.Children(func() {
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
					s.MinWidth(0),
					// MyGo TextInput 基础样式带 MinHeight(28)：小号外框内容高只有
					// 22px，不清掉这个下限会向上/下溢出并盖住外框上下描边。
					s.MinHeight(0),
					// 内层输入只占外框的内容高（扣掉上下各 1px 描边）。不设时 MyGo
					// TextInput 保持默认 32px，小号（24px）会上下各溢出 4px、盖住
					// 外框的上下边，只剩左右括号状残线。
					s.Height(contentH),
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

		// antd 6.7.2 handleVisible="auto"：动作列初始 width=0、opacity=0，
		// 悬停输入框或组内聚焦后展开为 handleWidth=22px、opacity=1；
		// NumberInputHandleVisible() 对应 token handleVisible=true，初始即取
		// handleVisibleWidth=22/opacity=1。禁用 / 只读时不渲染。按钮保留 Tab
		// 可访问，焦点进入输入框即展开（auto），视觉隐藏
		// 不等于从可访问树移除。列直接参与 Row 布局：width增长时numWrap的
		// Grow自动收缩，右缘因 Row 总宽不变而固定、左缘向左；离开反向恢复。
		// 这与 antd .actions 的 absolute 右锚定同向，无需额外 Pose。
		if !cfg.disabled && !cfg.readonly && !cfg.numControlsOff {
			handlers := ui.Column().Style(
				s.Height(contentH),
				s.Shrink(0),
				s.Width(0),
				s.Opacity(0),
				s.Align(s.Start),
				// 200ms EaseCSS 的 `.actions` all transition：Width + Opacity。
				// hover 用与边框共用的即时 OnHover 信号，和边框同帧起跑；
				// GroupHover 会晚一帧，208ms 边界检查会出现滞后。
				s.When(func() bool { return cfg.numHandleVisible || actionsHover.Get() },
					s.Width(handlerW), s.Opacity(1)),
				s.GroupFocusWithin(s.Width(handlerW), s.Opacity(1)),
				ui.Animate(&ui.Transition{
					Animation: numberInputActionsMotion,
					Width:     true,
					Opacity:   true,
				}),
				// 与输入区之间的 1px 分隔线（antd action 的左边框）。
				s.BorderWidth(0, 0, 0, 1),
				s.BorderColor(s.Palette.Border),
				// antd .actions { overflow: hidden }：hover 高度 50%→60% 时
				// 另一按钮被顶到列底之外的部分裁掉，不溢出外框/相邻控件。
				s.Overflow(s.Clip),
			)
			handlers.Children(func() {
				hovers := []*ui.Signal[bool]{ui.NewSignal(false), ui.NewSignal(false)}
				for i, ar := range []struct {
					icon  string
					label string
					dir   float64
				}{
					{Up, loc().NumberIncrease, step},
					{Down, loc().NumberDecrease, -step},
				} {
					exhausted := func() bool {
						// 用 Get：在 Disabled 绑定里读取时跟随 value 变化。
						return ar.dir > 0 && value.Get() >= hi || ar.dir < 0 && value.Get() <= lo
					}
					otherExhausted := func() bool {
						// 另一按钮耗尽时它的 hover 也不应让当前项按 sibling 缩小。
						return ar.dir > 0 && value.Get() <= lo || ar.dir < 0 && value.Get() >= hi
					}
					selfHover, otherHover := hovers[i], hovers[1-i]
					battrs := []s.Attr{
						s.Width(s.Fill),
						// antd :205-208 声明 hover 高度 60%（另一项仍 50%），但
						// browser 的 flex:auto 会按 flex-shrink 分配：实测
						// Edge159 100px 容器最终 hovered 54.547 / sibling
						// 45.453（60/110 与 50/110）。用两侧 hover 信号同步
						// 驱动 Height（和恒等于 contentH），不依赖 MyGo Column
						// 只压缩后一项的高度。
						s.Height(func() float32 {
							// antd 两项都 flex:auto：hover 只把该项的 basis 50→60；
							// exhausted/disabled 项不增高但仍以 50 参与 shrink
							// （不能 early return half：上项耗尽、悬停下项时应
							// 50/110=13.636364 / 60/110=16.363636）。
							selfBasis, otherBasis := float32(0.5), float32(0.5)
							if selfHover.Get() && !exhausted() {
								selfBasis = 0.6
							}
							if otherHover.Get() && !otherExhausted() {
								otherBasis = 0.6
							}
							return contentH * selfBasis / (selfBasis + otherBasis)
						}),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Radius(r * 0.5),
						// antd input-number/style/index.js:146-166：action 初始
						// colorIcon（本库 TextTertiary），hover 只把文字色改为
						// handleHoverColor=colorPrimary（不换背景），disabled 色
						// 为 colorTextDisabled。
						s.TextColor(internal.TextTertiary(t)),
						// antd input-number/style/index.js:205-208：hover 非
						// disabled 的 action 高度 50%→60%（200ms linear 随
						// action 的 transition: all 过渡）；高度由上方两侧
						// hover 信号驱动，s.Hover 这里只负责文字色。
						s.Hover(s.TextColor(s.Palette.Accent)),
						// antd input-number/style/index.js:156-157 的 :active 背景
						// handleActiveBg = colorFillAlter（本地 internal.FillAlter(t)）。
						s.Pressed(s.Background(internal.FillAlter(t))),
						// 到达边界（或禁用）时保持静默外观，不残留悬停高亮。
						s.Disabled(s.Background(s.Transparent), s.TextColor(internal.TextDisabled(t))),
						// antd input-number action：`transition: all .2s linear`
						//（悬停 / 按下 / 到达边界禁用的底色与文字色都走 200ms）；
						// Pressed background handleActiveBg→colorFillAlter。
						ui.Animate(&ui.Transition{
							Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.Linear},
							Colors:    true,
							Height:    true,
						}),
					}
					if ar.dir < 0 {
						// antd action-down 的上边框：上下两个步进按钮之间的分隔线。
						battrs = append(battrs, s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))
					}
					// 朗读名走 Locale（antd 无该步进按钮的可访问名，antd 用方向键；
					// 这里按钮可 Tab 聚焦，需要「增加数值 / 减少数值」的名称）。
					btn := ui.ButtonBase().Style(battrs...).Label(ar.label).Disabled(func() bool {
						return cfg.disabled || exhausted()
					}).DimDisabled(false)
					btn.OnHover(func(in bool) { selfHover.Set(in) })
					btn.Children(func() {
						// 图标颜色跟随按钮文字色（含 Hover 状态）。
						glyph := ar.icon
						if ar.dir > 0 && cfg.numUpIcon != "" {
							glyph = cfg.numUpIcon
						}
						if ar.dir < 0 && cfg.numDownIcon != "" {
							glyph = cfg.numDownIcon
						}
						Icon(glyph, IconSizeDIP(internal.Rem(t, 0.55)))
					})
					btn.OnClick(func() {
						if cfg.disabled || exhausted() {
							return
						}
						stepBy(ar.dir)
					})
				}
			})
		}
	})
	frame = frame.Disabled(cfg.disabled).DimDisabled(false)
	if cfg.readonly {
		frame = frame.ReadOnly(true)
	}
	// 聚焦描边与 Input 一致：1px 状态色 + 2px 10% 光环（FocusWithin 状态样式）。
	if !cfg.disabled {
		inputFocusRingWithHover(frame, t, cfg, actionsHover)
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
