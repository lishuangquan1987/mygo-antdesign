package widgets

import (
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
	"github.com/lishuangquan1987/mygo-antdesign/internal/icon"
)

// InputOption 定制文本录入类控件（Input / TextArea / SearchInput / NumberInput）。
type InputOption func(*inputConfig)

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
	// 数值输入（NumberInput）的取值区间与步长；未显式设置时 numberBounds()
	// 回退到 0–100、步长 1。
	numRange bool
	lo, hi   float64
	step     float64
}

// InputNumberRange 数值输入的取值区间（antd InputNumber 的 min / max）。
// 不传时默认 0–100。
func InputNumberRange(lo, hi float64) InputOption {
	return func(c *inputConfig) { c.lo, c.hi, c.numRange = lo, hi, true }
}

// InputNumberStep 数值输入的步长（antd step），同时决定显示的小数位数。
// 不传时默认 1（整数）。
func InputNumberStep(step float64) InputOption {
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
func InputSize(s SizeKind) InputOption { return func(c *inputConfig) { c.size = s } }

// PlaceholderText 占位提示（antd placeholder）。
func PlaceholderText(s string) InputOption { return func(c *inputConfig) { c.ph = s } }

// InputLabel 无障碍标签（对齐 MyGo 原语 Label，屏幕阅读器与测试定位用）。
func InputLabel(s string) InputOption { return func(c *inputConfig) { c.label = s } }

// PasswordInput 密码模式（显示为圆点）。
func PasswordInput() InputOption { return func(c *inputConfig) { c.password = true } }

// InputDisabled 禁用（antd disabled）。
func InputDisabled(b bool) InputOption { return func(c *inputConfig) { c.disabled = b } }

// InputReadOnly 只读（antd readOnly）。
func InputReadOnly(b bool) InputOption { return func(c *inputConfig) { c.readonly = b } }

// MaxLengthText 最大输入长度。
func MaxLengthText(n int) InputOption { return func(c *inputConfig) { c.maxLen = n } }

// Rows TextArea 行数（antd rows，默认 3）。
func Rows(n int) InputOption { return func(c *inputConfig) { c.rows = n } }

// InputPrefix 前缀（antd prefix）。
func InputPrefix(fn func(*ui.Context)) InputOption { return func(c *inputConfig) { c.prefix = fn } }

// InputSuffix 后缀（antd suffix）。
// InputAllowClear 内容非空时在右端显示清除按钮（antd allowClear）。
func InputAllowClear() InputOption { return func(c *inputConfig) { c.allowClear = true } }

func InputSuffix(fn func(*ui.Context)) InputOption { return func(c *inputConfig) { c.suffix = fn } }

// OnChanged 值变化回调（每帧 el.Changed() 边沿触发）。
func OnChanged(fn func()) InputOption { return func(c *inputConfig) { c.onChg = fn } }

// OnSubmit 单行输入框内按 Enter 回调（antd onPressEnter）。
func OnSubmit(fn func()) InputOption { return func(c *inputConfig) { c.onSub = fn } }

// inputFrame 统一的输入框容器：高度、底色、圆角、内边距与状态描边
// （默认 1px colorBorder，聚焦 2px 焦点色，禁用灰底——对齐 antd）。
// 聚焦描边由各 Input 函数在内层原语 Focused() 后追加（容器不可聚焦）。
func inputFrame(c *ui.Context, t *ui.Theme, cfg *inputConfig) ui.Element {
	el := ui.Row(c).FillWidth().
		Height(internal.ControlHeight(t, cfg.size)).
		Padding(0, internal.ControlPaddingX(t, cfg.size)).
		Radius(t.Radius).
		Background(t.Surface).
		AlignItems(ui.Center).
		Gap(t.Space(1))
	if cfg.disabled {
		el.Background(internal.FillDisabled(t)).Border(1, t.Border)
	} else {
		el.Border(1, t.Border)
	}
	return el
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
//	ant.Input(c, &name, ant.PlaceholderText("请输入姓名"), ant.OnChanged(app.save))
func Input(c *ui.Context, value *string, opts ...InputOption) ui.Element {
	cfg := &inputConfig{size: internal.SizeMiddle}
	for _, o := range opts {
		o(cfg)
	}
	t := c.Theme()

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
				Center().Label("清除内容")
			x.Children(func() {
				icon.Icon(c, icon.Close, t.Space(2.5), icon.WithColor(t.TextMuted))
			})
			if x.Hovered() {
				x.Background(t.SurfaceHover)
			}
			if x.Clicked() {
				*value = ""
				if cfg.onChg != nil {
					cfg.onChg()
				}
			}
		}
	})
	el.Disabled(cfg.disabled)
	if cfg.readonly {
		el.ReadOnly(true)
	}

	// 聚焦描边：antd 为 1px 主色边框 + 2px 半透明焦点环（box-shadow），
	// 不改变布局尺寸。
	if !cfg.disabled && inp.Focused() {
		el.Border(1, t.Accent).Shadow(0, 0, 0, 2, t.Accent.Alpha(0.12))
	}
	fireInputEvents(inp, cfg)
	return el
}

// TextArea 多行文本输入框（antd Input.TextArea）：
//
//	var bio string
//	ant.TextArea(c, &bio, ant.Rows(4), ant.PlaceholderText("介绍一下自己"))
func TextArea(c *ui.Context, value *string, opts ...InputOption) ui.Element {
	cfg := &inputConfig{size: internal.SizeMiddle, rows: 3}
	for _, o := range opts {
		o(cfg)
	}
	t := c.Theme()

	rows := cfg.rows
	if rows < 2 {
		rows = 2
	}
	el := ui.Row(c).
		MinHeight(t.Space(2)+internal.Rem(t, 1.7)*float32(rows)).
		Padding(t.Space(1), internal.ControlPaddingX(t, cfg.size)).
		Radius(t.Radius).
		Background(t.Surface).
		AlignItems(ui.Start)
	if cfg.disabled {
		el.Background(internal.FillDisabled(t)).Border(1, t.Border)
	} else {
		el.Border(1, t.Border)
	}
	var inp ui.Element
	el.Children(func() {
		// 外层 TextArea 容器负责边框与内边距。
		inp = ui.TextArea(c, value).Grow(1).FillWidth().Background(t.Surface).
			Border(0, ui.Transparent).Padding(0).Radius(0).
			FontSize(internal.ControlFont(t, cfg.size))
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
				Center().Label("清除内容")
			x.Children(func() {
				icon.Icon(c, icon.Close, t.Space(2.5), icon.WithColor(t.TextMuted))
			})
			if x.Hovered() {
				x.Background(t.SurfaceHover)
			}
			if x.Clicked() {
				*value = ""
				if cfg.onChg != nil {
					cfg.onChg()
				}
			}
		}
	})
	el.Disabled(cfg.disabled)
	if cfg.readonly {
		el.ReadOnly(true)
	}

	// 聚焦描边：查询内层输入元素的焦点状态。
	if !cfg.disabled && inp.Focused() {
		el.Border(2, t.Focus)
	}
	fireInputEvents(inp, cfg)
	return el
}

// SearchInput 搜索框（antd Input.Search）：输入框 + 右侧附着的主色
// 搜索按钮（antd 的 .ant-input-search-button），Enter 提交触发 OnSubmit。
//
//	var q string
//	ant.SearchInput(c, &q, ant.PlaceholderText("搜索…"), ant.OnSubmit(app.search))
func SearchInput(c *ui.Context, query *string, opts ...InputOption) ui.Element {
	cfg := &inputConfig{size: internal.SizeMiddle}
	for _, o := range opts {
		o(cfg)
	}
	t := c.Theme()

	row := ui.Row(c).FillWidth().AlignItems(ui.Center)
	row.Children(func() {
		inp := Input(c, query, opts...)
		inp.Grow(1)
		// 与右侧按钮拼成一体：去掉右边框与右圆角。
		inp.BorderWidth(1, 0, 1, 1)
		inp.Radius(t.Radius, 0, 0, t.Radius)

		h := internal.ControlHeight(t, cfg.size)
		btn := ui.ButtonBase(c).
			Height(h).
			Width(h+t.Space(2)).
			Background(t.Accent).
			Border(1, t.Accent).
			Radius(0, t.Radius, t.Radius, 0).
			Center()
		btn.Children(func() {
			icon.Icon(c, icon.Search, internal.Rem(t, 1.0), icon.WithColor(t.AccentText))
		})
	})
	return row
}

// NumberInputV 数字输入（antd InputNumber）。值必须传 *float64；取值区间与
// 步长走 Option（不传为 0–100、步长 1）：
//
//	var port float64 = 8080
//	ant.NumberInputV(c, &port,
//	    ant.InputNumberRange(1, 65535),
//	    ant.OnChanged(app.restart))
//
// 自绘 antd 形态：一个输入框 + 右侧上下两个步进按钮共用外框。MyGo 原语
// 的 NumberInput 是「文本输入框 + 两个独立描边按钮」的组合，套进带边框的
// inputFrame 后会盖住外框上下边、行尾只剩一段圆角残片，所以这里改为
// 用 TextInput 与步进按钮自行拼装。
func NumberInputV(c *ui.Context, value *float64, opts ...InputOption) ui.Element {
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
		Padding(0, t.Space(1), 0, internal.ControlPaddingX(t, cfg.size)).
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
				{icon.Up, step},
				{icon.Down, -step},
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
					icon.Icon(c, ar.icon, internal.Rem(t, 0.55), icon.WithColor(col))
				})
				if !cfg.disabled && !exhausted && btn.Clicked() {
					stepBy(ar.dir)
				}
			}
		})
	})
	frame.Disabled(cfg.disabled)
	if cfg.readonly {
		frame.ReadOnly(true)
	}
	// 聚焦描边与 Input 一致：1px 主色 + 2px 半透明焦点环（不改布局）。
	if !cfg.disabled && inp.Focused() {
		frame.Border(1, t.Accent).Shadow(0, 0, 0, 2, t.Accent.Alpha(0.12))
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
