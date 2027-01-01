package ant

import (
	"math"
	"strconv"
	"strings"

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
func inputPlaceholderColor(t *ui.Theme, cfg *controlConfig) ui.Color {
	if cfg.disabled {
		return internal.TextDisabled(t)
	}
	return internal.PlaceholderColor(t)
}

// inputFrame 统一的输入框容器：高度、底色、圆角、内边距与状态描边
// （默认 1px colorBorder；悬停 colorPrimaryHover；禁用灰底——对齐 antd）。
// 聚焦描边由各 Input 函数在内层原语 Focused() 后追加（容器不可聚焦）。
func inputFrame(c *ui.Context, t *ui.Theme, cfg *controlConfig) ui.Element {
	el := ui.Row(c).FillWidth().
		Height(internal.ControlHeight(t, cfg.size)).
		Padding(0, internal.InputPaddingX(t, cfg.size)).
		Radius(t.Radius).
		Background(t.Surface).
		AlignItems(ui.Center).
		Gap(t.Space(1))
	joinRadius(el, t.Radius)
	if cfg.disabled {
		el.Background(internal.FillDisabled(t)).Border(1, t.Border)
	} else {
		el.Border(1, t.Border)
		if el.Hovered() {
			el.Border(1, inputStatusColor(t, cfg.inputStatus()))
		}
	}
	// antd 6 Input: `transition: all .2s`（CSS ease）；悬停 / 聚焦描边与
	// 聚焦光环都随 200ms 过渡，而不是逐帧硬切。
	inputMotion := internal.MotionInput()
	el.Transition(ui.ElementTransition{
		Duration: inputMotion.Duration,
		Ease:     inputMotion.Ease,
		Colors:   true,
		Shadows:  true,
	})
	return el
}

// clearIcon antd allowClear 的清除图标：实心圆叉（CloseCircleFilled，12px）。
// 颜色由调用方给：输入类 colorTextQuaternary → hover colorText，Select 系
// colorTextQuaternary → hover/focus-visible colorIcon（TextTertiary）。
func clearIcon(c *ui.Context, color ui.Color) {
	ui.Box(c).Size(c.Theme().Space(3), c.Theme().Space(3)).Radius(c.Theme().Space(1.5)).
		Background(color).Center().Children(func() {
		Icon(c, Close, IconSizeDIP(c.Theme().Space(1.5)), IconColor(c.Theme().Surface))
	})
}

// clearControl antd allowClear 的清除按钮（输入类 / 数值类控件共用）：外观
// 为 clearIcon 的圆形按钮，点击后执行 onClear（各控件决定清空动作：文本类
// 清空字符串，数值类归零并重置编辑缓冲）。
func clearControl(c *ui.Context, t *ui.Theme, onClear func()) {
	x := ui.ButtonBase(c).Size(t.Space(4), t.Space(4)).Radius(t.Space(2)).
		Center().Label(loc().Clear).Cursor(ui.CursorPointer)
	iconColor := internal.TextQuaternary(t) // antd colorTextQuaternary
	if x.Hovered() {
		iconColor = t.Text // antd colorIconHover
	}
	x.Children(func() {
		clearIcon(c, iconColor)
	})
	if x.Clicked() {
		onClear()
	}
}

// inputActionCursor：文本输入类内部交互节点的 cursor。antd 6.7.2
// input/style/index.js:411-431 的 password-icon 启用 pointer、禁用
// not-allowed；Search 按钮是 antd Button（input/Search.js:134-146），
// 沿用 Button pointer/not-allowed；input-number/style/index.js:145-165
// 的 action 启用 pointer、到上下限的 *-disabled not-allowed。
func inputActionCursor(disabled bool) ui.Cursor {
	if disabled {
		return ui.CursorNotAllowed
	}
	return ui.CursorPointer
}

// inputStatusBase 返回 status 的本色（antd outlined 变体的静态描边与聚焦描边：
// error → colorError，warning → colorWarning；无 status 时为主色）。
func inputStatusBase(t *ui.Theme, status Status) ui.Color {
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
func inputStatusColor(t *ui.Theme, status Status) ui.Color {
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
	el.Border(1, col).Shadow(0, 0, 0, 2, col.Alpha(0.1))
}

// addonBox 前置 / 后置标签块（antd addon）：colorFillAlter 底、colorBorder 描边、
// 与输入框同高同内边距。
func addonBox(c *ui.Context, t *ui.Theme, cfg *controlConfig, label string) ui.Element {
	box := ui.Box(c).Height(internal.ControlHeight(t, cfg.size)).
		Padding(0, internal.InputPaddingX(t, cfg.size)).
		Background(internal.FillAlter(t)).Border(1, t.Border).Center()
	if cfg.disabled {
		// antd input/style/variants.js:114-117 的 group-wrapper-disabled
		// 使 addon 继承 not-allowed；v1 addon 是输入框的兄弟，不会继承
		// inputFrame 的 cursor/Disabled，需显式设，DimDisabled(false)
		// 保持既有禁用配色不被自动淡化。
		box.Cursor(ui.CursorNotAllowed).Disabled(true).DimDisabled(false)
	}
	box.Children(func() {
		ui.Text(c, label).TextColor(t.Text).FontSize(internal.ControlFont(t, cfg.size)).SingleLine()
	})
	return box
}

// withAddons 有前置 / 后置标签时把输入框包成紧凑组合（首尾圆角、相邻描边重叠）。
// build 在组合单元内部构建输入框，保证元素挂在正确的父节点下。
func withAddons(c *ui.Context, t *ui.Theme, cfg *controlConfig, build func(*ui.Context) ui.Element) ui.Element {
	cells := []compactCell{{fn: func() { build(c) }, grow: true}}
	if cfg.addonA != "" {
		cells = append(cells, compactCell{fn: func() { addonBox(c, t, cfg, cfg.addonA) }})
	}
	if cfg.addonB != "" {
		cells = append([]compactCell{{fn: func() { addonBox(c, t, cfg, cfg.addonB) }}}, cells...)
	}
	return compactGroup(c, cells)
}

// fireInputEvents Changed/Submitted 的边沿回调（Changed 本身是「本帧是否
// 变化」语义，天然是边沿）。
func fireInputEvents(el ui.Element, cfg *controlConfig) {
	if cfg.onChg != nil && el.Changed() {
		cfg.onChg()
	}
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
func TextInput(c *ui.Context, value *string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{size: internal.SizeMiddle}
	applyOptions(cfg, opts)
	t := c.Theme()

	build := func(c *ui.Context) ui.Element {
		el := inputFrame(c, t, cfg)
		var inp ui.Element
		el.Children(func() {
			if cfg.prefix != nil {
				cfg.prefix()
			}
			// 内层原语自带的边框/内边距与圆角由外层 inputFrame 统一负责，
			// 这里清空避免出现双边框与额外的右端圆角。
			// 包一层 Box：MyGo 按树位置复用节点状态，单行输入若与上一页同位置的
			// TextArea 节点匹配，会继承多行编辑器的纵向滚动偏移（文字上移一行）。
			wrap := ui.Box(c).Grow(1)
			wrap.Children(func() {
				inp = ui.TextInput(c, value).FillWidth().
					FontSize(internal.ControlFont(t, cfg.size)).
					Border(0, ui.Transparent).Padding(0).Radius(0).Background(t.Surface)
			})
			if cfg.disabled {
				// antd 禁用：文字 colorTextDisabled；外层关闭 MyGo 的半透明置灰，
				// 由配色本身表达禁用。
				// input/style/variants.js:7-16、159-162 disabled 根与内部
				// input[disabled] 均 cursor:not-allowed；MyGo editable 会自动
				// 取 CursorText，必须在内层显式覆盖（Pagination 快跳依赖）。
				inp.Cursor(ui.CursorNotAllowed)
				// genDisabledStyle 的根（外框）也为 not-allowed；只设内层
				// 会让外框 padding/suffix 区域仍落回 default（审查探针）。
				el.Cursor(ui.CursorNotAllowed)
				inp.Background(internal.FillDisabled(t)).TextColor(internal.TextDisabled(t))
			}
			if cfg.label != "" {
				inp.Label(cfg.label)
			}
			if cfg.ph != "" {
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
				clearControl(c, t, func() {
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
				el.Border(1, inputStatusBase(t, cfg.inputStatus()))
			}
		}
		fireInputEvents(inp, cfg)
		return el
	}
	if cfg.addonB != "" || cfg.addonA != "" {
		return withAddons(c, t, cfg, build)
	}
	return build(c)
}

// PasswordInput 密码输入框（antd Input.Password）：以圆点显示，右侧默认带
// 「显示 / 隐藏」眼睛按钮（点击切换明文）；其余选项与 TextInput 相同（若同时
// 传 InputSuffix，以后传入的为准）。共享选项的生效范围同 TextInput
// （Loading / OnClick 不生效）：
//
//	var pwd string
//	ant.PasswordInput(c, &pwd, ant.Placeholder("请输入密码"))
func PasswordInput(c *ui.Context, value *string, opts ...ControlOption) ui.Element {
	host := ui.Row(c).FillWidth()
	shown := ui.Local(host, "ant.password.shown", func() bool { return false })
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	// 内置的眼睛按钮放在调用方选项之前：调用方若传 InputSuffix，按 godoc
	// 所述以后传入的为准（覆盖眼睛按钮）。
	all := make([]ControlOption, 0, len(opts)+2)
	all = append(all, func(cfg *controlConfig) { cfg.password = !*shown })
	all = append(all, InputSuffix(func() {
		eye := ui.ButtonBase(c).Size(c.Theme().Space(4), c.Theme().Space(4)).Center().
			Cursor(inputActionCursor(cfg.disabled))
		if *shown {
			eye.Label(loc().PasswordHide)
		} else {
			eye.Label(loc().PasswordShow)
		}
		eye.Children(func() {
			// 内置图标集只有 Eye：隐藏态用灰色眼睛，显示态用主色眼睛表示「明文已显示」。
			col := internal.TextTertiary(c.Theme())
			if *shown {
				col = c.Theme().Accent
			}
			Icon(c, Eye, IconSizeDIP(c.Theme().Space(3.5)), IconColor(col))
		})
		if eye.Clicked() {
			*shown = !*shown
		}
	}))
	all = append(all, opts...)
	host.Children(func() { TextInput(c, value, all...) })
	return host
}

// TextArea 多行文本输入框（antd Input.TextArea）：共享选项的生效范围同
// TextInput（Size / Disabled / OnChange / OnSubmit / Placeholder / AllowClear /
// AriaLabel / Invalid 与 Warning 可用；Loading / OnClick 暂不支持）：
//
//	var bio string
//	ant.TextArea(c, &bio, ant.TextAreaRows(4), ant.Placeholder("介绍一下自己"))
func TextArea(c *ui.Context, value *string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{size: internal.SizeMiddle, rows: 3}
	applyOptions(cfg, opts)
	t := c.Theme()

	rows := cfg.rows
	if rows < 2 {
		rows = 2
	}
	build := func(c *ui.Context) ui.Element {
		el := ui.Row(c).
			MinHeight(t.Space(2)+internal.Rem(t, 1.7)*float32(rows)).
			Padding(t.Space(1), internal.InputPaddingX(t, cfg.size)).
			Radius(t.Radius).
			Background(t.Surface).
			AlignItems(ui.Start)
		joinRadius(el, t.Radius)
		if cfg.disabled {
			el.Background(internal.FillDisabled(t)).Border(1, t.Border)
		} else {
			el.Border(1, t.Border)
			if inputEffectiveStatus(cfg.inputStatus()) != "" {
				el.Border(1, inputStatusBase(t, cfg.inputStatus()))
			} else if el.Hovered() {
				el.Border(1, inputStatusColor(t, cfg.inputStatus()))
			}
		}
		var inp ui.Element
		el.Children(func() {
			// 外层 TextArea 容器负责边框与内边距。
			inp = ui.TextArea(c, value).Grow(1).FillWidth().MinHeight(0).
				Border(0, ui.Transparent).Padding(0).Radius(0).Background(t.Surface).
				FontSize(internal.ControlFont(t, cfg.size))
			if cfg.disabled {
				inp.Cursor(ui.CursorNotAllowed)
				el.Cursor(ui.CursorNotAllowed)
				inp.Background(internal.FillDisabled(t)).TextColor(internal.TextDisabled(t))
			}
			if cfg.label != "" {
				inp.Label(cfg.label)
			}
			if cfg.ph != "" {
				inp.Placeholder(cfg.ph).PlaceholderColor(inputPlaceholderColor(t, cfg))
			}
			if cfg.maxLen > 0 {
				inp.MaxLength(cfg.maxLen)
			}
			// 清除按钮（antd allowClear）：TextArea 与 Input 同样支持。有值即
			// 显示，不依赖悬停（同 TextInput，见其注释）。
			if cfg.allowClear && !cfg.disabled && !cfg.readonly && *value != "" {
				clearControl(c, t, func() {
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
				el.Border(1, inputStatusBase(t, cfg.inputStatus()))
			}
		}
		fireInputEvents(inp, cfg)
		// antd textarea/style: `transition: all 300ms`（CSS ease）：边框与
		// 聚焦光环用 300ms 过渡。
		textAreaMotion := internal.MotionTextArea()
		el.Transition(ui.ElementTransition{
			Duration: textAreaMotion.Duration,
			Ease:     textAreaMotion.Ease,
			Colors:   true,
			Shadows:  true,
		})
		return el
	}
	if cfg.showCount {
		// antd showCount：右下角「当前 / 上限」统计，45% 文字色。
		col := ui.Column(c).FillWidth().Gap(t.Space(1))
		if cfg.disabled {
			// showCount 行与输入框 frame 是兄弟，frame 的 cursor 不覆盖它；
			// antd 的 affix-wrapper-disabled 规则让计数区（pointer-events
			// none）随禁用根为 not-allowed。
			col.Cursor(ui.CursorNotAllowed)
		}
		col.Children(func() {
			build(c)
			limit := ""
			if cfg.maxLen > 0 {
				limit = " / " + strconv.Itoa(cfg.maxLen)
			}
			cnt := ui.Row(c).FillWidth().Justify(ui.End)
			cnt.Children(func() {
				ui.Textf(c, "%d%s", len([]rune(*value)), limit).TextColor(internal.TextTertiary(t)).
					FontSize(t.FontSize).SingleLine()
			})
		})
		return col
	}
	return build(c)
}

// SearchInput 搜索框（antd Input.Search）：输入框 + 右侧附着的主色
// 搜索按钮（antd 的 .ant-input-search-button），Enter 提交触发 OnSubmit。
// 共享选项的生效范围同 TextInput（Loading / OnClick 暂不支持）：
//
//	var q string
//	ant.SearchInput(c, &q, ant.Placeholder("搜索…"), ant.OnSubmit(app.search))
func SearchInput(c *ui.Context, query *string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{size: internal.SizeMiddle}
	applyOptions(cfg, opts)
	t := c.Theme()
	size := cfg.size

	// 与右侧主色按钮首尾相接（antd Input.Search + Space.Compact）：
	// 按钮复用 Button 的 solid 色板（悬停提亮、按下加深、禁用配色）。
	build := func(c *ui.Context) ui.Element {
		inp := TextInput(c, query, opts...)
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
		btn := ui.ButtonBase(c).Height(h).MinWidth(h+t.Space(2)).Center().
			Radius(0).Padding(0, t.Space(2)).Label(loc().Search).
			Cursor(inputActionCursor(cfg.disabled))
		if !cfg.disabled {
			switch {
			case btn.Pressed():
				bg, fg, border = pal.BgPressed, pal.FgPressed, pal.BorderPressed
			case btn.Hovered():
				bg, fg, border = pal.BgHover, pal.FgHover, pal.BorderHover
			}
		}
		btn.Background(bg).Border(1, border)
		fg = btn.AnimateColor("ant.input.search.fg", fg, internal.MotionMid())
		// 右侧 Search 按钮沿用 Button 的 200ms motionEaseInOut 状态色过渡。
		searchMotion := internal.MotionMid()
		btn.Transition(ui.ElementTransition{
			Duration: searchMotion.Duration,
			Ease:     searchMotion.Ease,
			Colors:   true,
			Shadows:  true,
		})
		btn.Children(func() {
			Icon(c, Search, IconSizeDIP(internal.Rem(t, 1.0)), IconColor(fg))
		})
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
	return compactGroup(c, []compactCell{
		{fn: func() { build(c) }, grow: true},
		{fn: search},
	}).FillWidth()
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
func NumberInput(c *ui.Context, value *float64, opts ...ControlOption) ui.Element {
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
	frame := ui.Row(c).Width(width).Height(h).
		Padding(0, t.Space(1), 0, internal.InputPaddingX(t, cfg.size)).
		Radius(t.Radius).Background(t.Surface).
		AlignItems(ui.Center).Gap(t.Space(1))
	joinRadius(frame, t.Radius)
	if cfg.disabled {
		frame.Background(internal.FillDisabled(t)).Border(1, t.Border)
	} else {
		frame.Border(1, t.Border)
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
		text := ui.Local(frame, "ant.number.text", func() string { return format(*value) })
		// 同 TextInput：包一层 Box，避免与上一页同位置的 TextArea 节点复用编辑器状态。
		numWrap := ui.Box(c).Grow(1)
		numWrap.Children(func() {
			inp = ui.TextInput(c, text).FillWidth().
				Border(0, ui.Transparent).Padding(0).Radius(0).Background(t.Surface).
				FontSize(internal.ControlFont(t, cfg.size))
		})
		if cfg.disabled {
			inp.Cursor(ui.CursorNotAllowed)
			frame.Cursor(ui.CursorNotAllowed)
			inp.Background(internal.FillDisabled(t)).TextColor(internal.TextDisabled(t))
		} else {
			inp.Background(t.Surface)
		}
		if cfg.label != "" {
			inp.Label(cfg.label)
		}
		if cfg.ph != "" {
			phColor := internal.PlaceholderColor(t)
			if cfg.disabled {
				phColor = internal.TextDisabled(t)
			}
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
		if inp.Shortcut(0, ui.KeyUp) {
			stepBy(step)
		}
		if inp.Shortcut(0, ui.KeyDown) {
			stepBy(-step)
		}
		// OnSubmit（antd onPressEnter）：与 TextInput 一致。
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
			clearControl(c, t, func() {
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
		if showHandlers := !cfg.disabled && !cfg.readonly && (frame.Hovered() || inp.Focused()); showHandlers {
			handlers := ui.Column(c).Height(h-t.Space(0.5)).Width(handlerW).Border(1, t.Border).BorderWidth(0, 0, 0, 1) // 与输入区之间的 1px 分隔线（antd action 的左边框）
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
					btn := ui.ButtonBase(c).FillWidth().Height(half).Center().
						Radius(t.Radius * 0.5).Cursor(inputActionCursor(exhausted))
					if ar.dir < 0 {
						// antd action-down 的上边框：上下两个步进按钮之间的分隔线。
						btn.Border(1, t.Border).BorderWidth(1, 0, 0, 0)
					}
					col := t.TextMuted
					if !exhausted && btn.Hovered() {
						btn.Background(t.SurfaceHover)
						col = t.Text
					}
					btn.Children(func() {
						Icon(c, ar.icon, IconSizeDIP(internal.Rem(t, 0.55)), IconColor(col))
					})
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
	if cfg.disabled {
		frame.Background(internal.FillDisabled(t)).Border(1, t.Border)
	} else if frame.Hovered() {
		frame.Border(1, inputStatusColor(t, cfg.inputStatus()))
	} else if st := inputEffectiveStatus(cfg.inputStatus()); st != "" {
		// 校验态（Invalid / Warning / 所在 FormItem 校验失败）静态可见，
		// 与 TextInput 一致（此前只在悬停或聚焦时才变色）。
		frame.Border(1, inputStatusBase(t, st))
	}
	// 聚焦描边与 Input 一致：1px 状态色 + 2px 10% 光环（不改布局）。
	if !cfg.disabled && inp.Focused() {
		inputFocusRing(frame, t, cfg)
	}
	// antd InputNumber 继承 Input 的 `transition: all .2s`（CSS ease）。
	inputMotion := internal.MotionInput()
	frame.Transition(ui.ElementTransition{
		Duration: inputMotion.Duration,
		Ease:     inputMotion.Ease,
		Colors:   true,
		Shadows:  true,
	})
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
