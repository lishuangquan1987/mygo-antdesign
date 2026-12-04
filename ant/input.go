package ant

import (
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// TextInputOption 定制文本录入类控件（Input / TextArea / SearchInput / NumberInput）。
type TextInputOption func(*inputConfig)

type inputConfig struct {
	size       internal.SizeKind
	ph         string
	label      string
	password   bool
	disabled   bool
	readonly   bool
	maxLen     int
	rows       int
	allowClear bool
	prefix     func(*ui.Context)
	suffix     func(*ui.Context)
	onChg      func()
	onSub      func()
	status     Status // StatusError / StatusWarning（antd status）
	addonB     string // 前置标签（antd addonBefore）
	addonA     string // 后置标签（antd addonAfter）
	showCount  bool   // TextArea 字数统计（antd showCount）
	// 数值输入（NumberInput）的取值区间与步长；未显式设置时 numberBounds()
	// 回退到 0–100、步长 1。
	numRange bool
	lo, hi   float64
	step     float64
}

// InputError 校验错误态（antd status="error"）：描边与焦点环为错误色。
func InputError() TextInputOption { return func(c *inputConfig) { c.status = StatusError } }

// InputWarning 校验警告态（antd status="warning"）：描边与焦点环为警告色。
func InputWarning() TextInputOption { return func(c *inputConfig) { c.status = StatusWarning } }

// AddonBefore 前置标签（antd addonBefore）：与输入框首尾相接的灰色标签块。
func AddonBefore(s string) TextInputOption { return func(c *inputConfig) { c.addonB = s } }

// AddonAfter 后置标签（antd addonAfter）。
func AddonAfter(s string) TextInputOption { return func(c *inputConfig) { c.addonA = s } }

// ShowCount TextArea 显示字数统计（antd showCount）：右下角「当前 / 上限」。
func ShowCount() TextInputOption { return func(c *inputConfig) { c.showCount = true } }

// InputNumberRange 数值输入的取值区间（antd InputNumber 的 min / max）。
// 不传时默认 0–100。
func InputNumberRange(lo, hi float64) TextInputOption {
	return func(c *inputConfig) { c.lo, c.hi, c.numRange = lo, hi, true }
}

// InputNumberStep 数值输入的步长（antd step），同时决定显示的小数位数。
// 不传时默认 1（整数）。
func InputNumberStep(step float64) TextInputOption {
	return func(c *inputConfig) { c.step = step }
}

// numberBounds 返回数值输入实际使用的区间与步长：未显式设置时 0–100、步长 1。
func (cfg *inputConfig) numberBounds() (lo, hi, step float64) {
	lo, hi, step = 0, 100, 1
	if cfg.numRange {
		lo, hi = cfg.lo, cfg.hi
	}
	if cfg.step > 0 {
		step = cfg.step
	}
	return lo, hi, step
}

// InputSize 尺寸档（antd size）。
func InputSize(s SizeKind) TextInputOption { return func(c *inputConfig) { c.size = s } }

// PlaceholderText 占位提示（antd placeholder）。
func PlaceholderText(s string) TextInputOption { return func(c *inputConfig) { c.ph = s } }

// InputLabel 无障碍标签（对齐 MyGo 原语 Label，屏幕阅读器与测试定位用）。
func InputLabel(s string) TextInputOption { return func(c *inputConfig) { c.label = s } }

// PasswordInput 密码模式（显示为圆点）。
func PasswordInput() TextInputOption { return func(c *inputConfig) { c.password = true } }

// InputDisabled 禁用（antd disabled）。
func InputDisabled(b bool) TextInputOption { return func(c *inputConfig) { c.disabled = b } }

// InputReadOnly 只读（antd readOnly）。
func InputReadOnly(b bool) TextInputOption { return func(c *inputConfig) { c.readonly = b } }

// MaxLengthText 最大输入长度。
func MaxLengthText(n int) TextInputOption { return func(c *inputConfig) { c.maxLen = n } }

// Rows TextArea 行数（antd rows，默认 3）。
func Rows(n int) TextInputOption { return func(c *inputConfig) { c.rows = n } }

// InputPrefix 前缀（antd prefix）。
func InputPrefix(fn func(*ui.Context)) TextInputOption { return func(c *inputConfig) { c.prefix = fn } }

// InputSuffix 后缀（antd suffix）。
func InputSuffix(fn func(*ui.Context)) TextInputOption { return func(c *inputConfig) { c.suffix = fn } }

// InputAllowClear 内容非空时在右端显示清除按钮（antd allowClear）。
func InputAllowClear() TextInputOption { return func(c *inputConfig) { c.allowClear = true } }

// OnChanged 值变化回调（每帧 el.Changed() 边沿触发）。
func OnChanged(fn func()) TextInputOption { return func(c *inputConfig) { c.onChg = fn } }

// OnSubmit 单行输入框内按 Enter 回调（antd onPressEnter）。
func OnSubmit(fn func()) TextInputOption { return func(c *inputConfig) { c.onSub = fn } }

// inputFrame 统一的输入框容器：高度、底色、圆角、内边距与状态描边
// （默认 1px colorBorder；悬停 colorPrimaryHover；禁用灰底——对齐 antd）。
// 聚焦描边由各 Input 函数在内层原语 Focused() 后追加（容器不可聚焦）。
func inputFrame(c *ui.Context, t *ui.Theme, cfg *inputConfig) ui.Element {
	el := ui.Row(c).FillWidth().
		Height(internal.ControlHeight(t, cfg.size)).
		Padding(0, internal.InputPaddingX(t, cfg.size)).
		Radius(t.Radius).
		Background(t.Surface).
		AlignItems(ui.Center).
		Gap(t.Space(1))
	if cfg.disabled {
		el.Background(internal.FillDisabled(t)).Border(1, t.Border)
	} else {
		el.Border(1, t.Border)
		if el.Hovered() {
			el.Border(1, inputStatusColor(t, cfg.status))
		}
	}
	return el
}

// inputStatusColor 返回 status 对应的强调色（无 status 时为主色）；antd 悬停与
// 聚焦都用这一色阶的 hover 版本：error → colorErrorHover、warning → colorWarningHover。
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

// inputEffectiveStatus 把 FormItem 的校验失败映射为 error（控件自身的 status 优先）。
func inputEffectiveStatus(status Status) Status {
	if status != "" {
		return status
	}
	if formItemInvalidGet() {
		return "error"
	}
	return status
}

// inputFocusRing 聚焦态：1px 状态色描边 + 2px 10% 同色光环（antd box-shadow
// controlOutline），不改变布局尺寸。
func inputFocusRing(el ui.Element, t *ui.Theme, cfg *inputConfig) {
	col := inputStatusColor(t, cfg.status)
	el.Border(1, col).Shadow(0, 0, 0, 2, col.Alpha(0.1))
}

// addonBox 前置 / 后置标签块（antd addon）：colorFillAlter 底、colorBorder 描边、
// 与输入框同高同内边距。
func addonBox(c *ui.Context, t *ui.Theme, cfg *inputConfig, label string) ui.Element {
	box := ui.Box(c).Height(internal.ControlHeight(t, cfg.size)).
		Padding(0, internal.InputPaddingX(t, cfg.size)).
		Background(internal.FillAlter(t)).Border(1, t.Border).Center()
	box.Children(func() {
		ui.Text(c, label).TextColor(t.Text).FontSize(internal.ControlFont(t, cfg.size)).SingleLine()
	})
	return box
}

// withAddons 有前置 / 后置标签时把输入框包成紧凑组合（首尾圆角、相邻描边重叠）。
// build 在组合单元内部构建输入框，保证元素挂在正确的父节点下。
func withAddons(c *ui.Context, t *ui.Theme, cfg *inputConfig, build func(*ui.Context) ui.Element) ui.Element {
	items := []func(*ui.Context){func(c *ui.Context) { build(c) }}
	if cfg.addonA != "" {
		items = append(items, func(c *ui.Context) { addonBox(c, t, cfg, cfg.addonA) })
	}
	if cfg.addonB != "" {
		items = append([]func(*ui.Context){func(c *ui.Context) { addonBox(c, t, cfg, cfg.addonB) }}, items...)
	}
	return SpaceCompact(c, items...)
}

// fireInputEvents Changed/Submitted 的边沿回调（Changed 本身是「本帧是否
// 变化」语义，天然是边沿）。
func fireInputEvents(el ui.Element, cfg *inputConfig) {
	if cfg.onChg != nil && el.Changed() {
		cfg.onChg()
	}
	if cfg.onSub != nil && el.Submitted() {
		cfg.onSub()
	}
}

// Input 单行文本输入框（antd Input）。value 由调用方持有（即时模式）：
//
//	var name string
//	ant.TextInput(c, &name, ant.PlaceholderText("请输入姓名"), ant.OnChanged(app.save))
func TextInput(c *ui.Context, value *string, opts ...TextInputOption) ui.Element {
	cfg := &inputConfig{size: internal.SizeMiddle}
	for _, o := range opts {
		o(cfg)
	}
	t := c.Theme()

	build := func(c *ui.Context) ui.Element {
		el := inputFrame(c, t, cfg)
		var inp ui.Element
		el.Children(func() {
			if cfg.prefix != nil {
				cfg.prefix(c)
			}
			// 内层原语自带的边框/内边距与圆角由外层 inputFrame 统一负责，
			// 这里清空避免出现双边框与额外的右端圆角。
			inp = ui.TextInput(c, value).Grow(1).Background(t.Surface).
				FontSize(internal.ControlFont(t, cfg.size)).
				Border(0, ui.Transparent).Padding(0).Radius(0)
			if cfg.disabled {
				// antd 禁用：文字 colorTextDisabled；外层关闭 MyGo 的半透明置灰，
				// 由配色本身表达禁用。
				inp.TextColor(internal.TextDisabled(t))
			}
			if cfg.label != "" {
				inp.Label(cfg.label)
			}
			if cfg.ph != "" {
				inp.Placeholder(cfg.ph).PlaceholderColor(internal.PlaceholderColor(t))
			}
			if cfg.password {
				inp.Password()
			}
			if cfg.maxLen > 0 {
				inp.MaxLength(cfg.maxLen)
			}
			if cfg.suffix != nil {
				cfg.suffix(c)
			}
			if cfg.allowClear && !cfg.disabled && !cfg.readonly && *value != "" {
				x := ui.ButtonBase(c).Size(t.Space(4), t.Space(4)).Radius(t.Space(2)).
					Center().Label(internal.Loc().Clear)
				iconColor := internal.TextTertiary(t) // antd colorIcon
				if x.Hovered() {
					iconColor = t.Text // antd colorIconHover
				}
				x.Children(func() {
					Icon(c, Close, t.Space(2.5), WithColor(iconColor))
				})
				if x.Clicked() {
					*value = ""
					if cfg.onChg != nil {
						cfg.onChg()
					}
				}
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
			case inputEffectiveStatus(cfg.status) != "":
				el.Border(1, inputStatusColor(t, cfg.status))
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

// TextArea 多行文本输入框（antd Input.TextArea）：
//
//	var bio string
//	ant.TextArea(c, &bio, ant.Rows(4), ant.PlaceholderText("介绍一下自己"))
func TextArea(c *ui.Context, value *string, opts ...TextInputOption) ui.Element {
	cfg := &inputConfig{size: internal.SizeMiddle, rows: 3}
	for _, o := range opts {
		o(cfg)
	}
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
		if cfg.disabled {
			el.Background(internal.FillDisabled(t)).Border(1, t.Border)
		} else {
			el.Border(1, t.Border)
			if inputEffectiveStatus(cfg.status) != "" {
				el.Border(1, inputStatusColor(t, cfg.status))
			} else if el.Hovered() {
				el.Border(1, inputStatusColor(t, cfg.status))
			}
		}
		var inp ui.Element
		el.Children(func() {
			// 外层 TextArea 容器负责边框与内边距。
			inp = ui.TextArea(c, value).Grow(1).FillWidth().Background(t.Surface).
				Border(0, ui.Transparent).Padding(0).Radius(0).
				FontSize(internal.ControlFont(t, cfg.size))
			if cfg.disabled {
				inp.TextColor(internal.TextDisabled(t))
			}
			if cfg.label != "" {
				inp.Label(cfg.label)
			}
			if cfg.ph != "" {
				inp.Placeholder(cfg.ph).PlaceholderColor(internal.PlaceholderColor(t))
			}
			if cfg.maxLen > 0 {
				inp.MaxLength(cfg.maxLen)
			}
			// 清除按钮（antd allowClear）：TextArea 与 Input 同样支持，此前
			// 实现缺失，示例写着「同样支持清除」却看不到按钮。
			if cfg.allowClear && !cfg.disabled && !cfg.readonly && *value != "" {
				x := ui.ButtonBase(c).Size(t.Space(4), t.Space(4)).Radius(t.Space(2)).
					Center().Label(internal.Loc().Clear)
				iconColor := internal.TextTertiary(t)
				if x.Hovered() {
					iconColor = t.Text
				}
				x.Children(func() {
					Icon(c, Close, t.Space(2.5), WithColor(iconColor))
				})
				if x.Clicked() {
					*value = ""
					if cfg.onChg != nil {
						cfg.onChg()
					}
				}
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
			case inputEffectiveStatus(cfg.status) != "":
				el.Border(1, inputStatusColor(t, cfg.status))
			}
		}
		fireInputEvents(inp, cfg)
		return el
	}
	if cfg.showCount {
		// antd showCount：右下角「当前 / 上限」统计，45% 文字色。
		col := ui.Column(c).FillWidth().Gap(t.Space(1))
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
//
//	var q string
//	ant.SearchInput(c, &q, ant.PlaceholderText("搜索…"), ant.OnSubmit(app.search))
func SearchInput(c *ui.Context, query *string, opts ...TextInputOption) ui.Element {
	cfg := &inputConfig{size: internal.SizeMiddle}
	for _, o := range opts {
		o(cfg)
	}
	t := c.Theme()
	size := cfg.size

	// 与右侧主色按钮首尾相接（antd Input.Search + Space.Compact）：
	// 按钮复用 Button 的 solid 色板（悬停提亮、按下加深、禁用配色）。
	build := func(c *ui.Context) ui.Element {
		inp := TextInput(c, query, opts...)
		inp.Grow(1)
		return inp
	}
	search := func(c *ui.Context) {
		h := internal.ControlHeight(t, size)
		pal := buttonPalette2(t, "solid", "primary", false)
		if cfg.disabled {
			pal = buttonDisabled(t, "solid")
		}
		bg, fg, border := pal.Bg, pal.Fg, pal.Border
		btn := ui.ButtonBase(c).Height(h).MinWidth(h+t.Space(2)).Center().
			Radius(0).Padding(0, t.Space(2)).Label(internal.Loc().Search)
		if !cfg.disabled {
			switch {
			case btn.Pressed():
				bg, fg, border = pal.BgPressed, pal.FgPressed, pal.BorderPressed
			case btn.Hovered():
				bg, fg, border = pal.BgHover, pal.FgHover, pal.BorderHover
			}
		}
		btn.Background(bg).Border(1, border)
		btn.Children(func() {
			Icon(c, Search, internal.Rem(t, 1.0), WithColor(fg))
		})
		if cfg.disabled {
			btn.Disabled(true)
		} else if btn.Clicked() && cfg.onSub != nil {
			cfg.onSub()
		}
	}
	return SpaceCompact(c, func(c *ui.Context) { build(c) }, search)
}

// NumberInput 数字输入（antd InputNumber）。值必须传 *float64；取值区间与
// 步长走 Option（不传为 0–100、步长 1）：
//
//	var port float64 = 8080
//	ant.NumberInput(c, &port,
//	    ant.InputNumberRange(1, 65535),
//	    ant.OnChanged(app.restart))
//
// 自绘 antd 形态：一个输入框 + 右侧上下两个步进按钮共用外框。MyGo 原语
// 的 NumberInput 是「文本输入框 + 两个独立描边按钮」的组合，套进带边框的
// inputFrame 后会盖住外框上下边、行尾只剩一段圆角残片，所以这里改为
// 用 TextInput 与步进按钮自行拼装。
func NumberInput(c *ui.Context, value *float64, opts ...TextInputOption) ui.Element {
	cfg := &inputConfig{size: internal.SizeMiddle}
	for _, o := range opts {
		o(cfg)
	}
	lo, hi, step := cfg.numberBounds()
	t := c.Theme()
	h := internal.ControlHeight(t, cfg.size)
	// 步进按钮列宽（antd 约 22px）。
	handlerW := t.Space(5.5)
	// 输入框与按钮列之间留 4px，避免数字贴住按钮。
	frame := ui.Row(c).FillWidth().Height(h).
		Padding(0, t.Space(1), 0, internal.InputPaddingX(t, cfg.size)).
		Radius(t.Radius).Background(t.Surface).
		AlignItems(ui.Center).Gap(t.Space(1))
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
			cfg.prefix(c)
		}
		// 编辑缓冲：用户键入的原文保留到失焦，不做逐帧格式化（否则输入
		// “1.” 会被改写成 “1”）。
		text := ui.Local(frame, "ant.number.text", func() string { return format(*value) })
		inp = ui.TextInput(c, text).Grow(1).
			Border(0, ui.Transparent).Padding(0).Radius(0).
			Background(t.Surface).FontSize(internal.ControlFont(t, cfg.size))
		if cfg.label != "" {
			inp.Label(cfg.label)
		}
		if cfg.ph != "" {
			inp.Placeholder(cfg.ph).PlaceholderColor(internal.PlaceholderColor(t))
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
		if !inp.Focused() {
			*text = format(*value)
		}
		// 后缀（单位/图标）：与 Input 一致，紧贴输入区右侧、步进列之前。
		if cfg.suffix != nil {
			cfg.suffix(c)
		}

		handlers := ui.Column(c).Height(h - t.Space(0.5)).Width(handlerW)
		handlers.Children(func() {
			half := (h - t.Space(0.5)) / 2
			for _, ar := range []struct {
				icon string
				dir  float64
			}{
				{Up, step},
				{Down, -step},
			} {
				ar := ar
				exhausted := ar.dir > 0 && *value >= hi || ar.dir < 0 && *value <= lo
				btn := ui.ButtonBase(c).FillWidth().Height(half).Center().
					Radius(t.Radius * 0.5)
				col := t.TextMuted
				if !exhausted && btn.Hovered() {
					btn.Background(t.SurfaceHover)
					col = t.Text
				}
				btn.Children(func() {
					Icon(c, ar.icon, internal.Rem(t, 0.55), WithColor(col))
				})
				if !cfg.disabled && !exhausted && btn.Clicked() {
					stepBy(ar.dir)
				}
			}
		})
	})
	frame.Disabled(cfg.disabled).DimDisabled(false)
	if cfg.readonly {
		frame.ReadOnly(true)
	}
	if cfg.disabled {
		frame.Background(internal.FillDisabled(t)).Border(1, t.Border)
	} else if frame.Hovered() {
		frame.Border(1, inputStatusColor(t, cfg.status))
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
