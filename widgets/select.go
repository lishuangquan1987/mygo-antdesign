package ant

import (
	"slices"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/icon"
	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// ControlOption 选择类控件（Checkbox/Radio/Switch/Slider/Rate/Segmented）
// 的通用选项。
type ControlOption func(*controlConfig)

type controlConfig struct {
	disabled   bool
	loading    bool
	onChg      func()
	ph         string
	label      string
	size       internal.SizeKind
	sizeSet    bool
	invalid    bool
	maxCount   int
	allowClear bool
	// marks 滑块的刻度标注（antd Slider marks），键为取值、值为文案。
	marks map[float64]string
}

// controlSize 尺寸档：controlConfig 的零值等于 internal.SizeSmall，
// 与「未指定」无法区分（internal.SizeOf 会把小档归一回中档），所以必须靠
// sizeSet 标记判断是否显式传了 ControlSize(Small)。
func (cfg *controlConfig) controlSize() internal.SizeKind {
	if cfg.sizeSet {
		return cfg.size
	}
	return internal.SizeMiddle
}

// ControlLoading 加载中（antd Switch loading）：轨道内显示旋转指示，
// 期间不可切换；样式与禁用不同（仍保持主题色）。
func ControlLoading(b bool) ControlOption { return func(c *controlConfig) { c.loading = b } }

// SliderMarks 滑块刻度标注（antd Slider marks）：在对应位置下方标出
// 取值与文案，便于表达分档语义。
func SliderMarks(m map[float64]string) ControlOption {
	return func(c *controlConfig) { c.marks = m }
}

// ControlAllowClear 有值时显示清除按钮（antd allowClear）：清空选择。
func ControlAllowClear() ControlOption { return func(c *controlConfig) { c.allowClear = true } }

// ControlMaxCount 多选上限（antd maxCount）：达到上限后不再接受新增。
func ControlMaxCount(n int) ControlOption { return func(c *controlConfig) { c.maxCount = n } }

// ControlInvalid 校验失败态（antd status="error"）：触发器描边转错误色。
func ControlInvalid(b bool) ControlOption { return func(c *controlConfig) { c.invalid = b } }

// controlBorder 触发器描边色：错误态用语义红，否则常规描边。
func controlBorder(t *ui.Theme, cfg *controlConfig) ui.Color {
	if cfg.invalid {
		return t.Danger
	}
	return t.Border
}

// ControlSize 尺寸档（antd size）：小 / 中 / 大，作用于选择类控件的
// 触发器高度、内边距与字号。默认中档。
func ControlSize(s SizeKind) ControlOption {
	return func(c *controlConfig) { c.size = s; c.sizeSet = true }
}

// ControlDisabled 禁用（antd disabled）。
func ControlDisabled(b bool) ControlOption { return func(c *controlConfig) { c.disabled = b } }

// OnChange 值变化回调（antd onChange；Changed 为本帧变化语义）。
func OnChange(fn func()) ControlOption { return func(c *controlConfig) { c.onChg = fn } }

// ControlPlaceholder 空值时的占位文字（antd placeholder）：选择类控件的
// 触发器与输入框共用；留空时按控件默认（「请选择」）。
func ControlPlaceholder(s string) ControlOption { return func(c *controlConfig) { c.ph = s } }

// ControlLabel 无障碍标签（Switch 等无文字控件的朗读名）。
func ControlLabel(s string) ControlOption { return func(c *controlConfig) { c.label = s } }

// placeholder 返回占位文字，缺省「请选择」。
func (c *controlConfig) placeholder() string {
	if c.ph != "" {
		return c.ph
	}
	return "请选择"
}

// applyControl 应用通用选项并在值变化时触发回调。
func applyControl(el ui.Element, cfg *controlConfig) {
	if cfg.disabled {
		el.Disabled(true)
	}
	if cfg.onChg != nil && el.Changed() {
		cfg.onChg()
	}
}

// Checkbox 复选框（antd Checkbox）。选中色为品牌色（来自主题 Accent）：
//
//	var agree bool
//	ant.Checkbox(c, &agree, "同意协议", ant.OnChange(app.validate))
func Checkbox(c *ui.Context, checked *bool, label string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		o(cfg)
	}
	t := c.Theme()

	// antd 的复选框与文字间距 8px（原生控件内部间距不可调，这里自绘一行）。
	row := ui.Row(c).Gap(t.Space(2)).AlignItems(ui.Center)
	var box ui.Element
	row.Children(func() {
		box = ui.Checkbox(c, checked, "")
		if cfg.disabled {
			box.Disabled(true)
		}
		// antd：禁用控件的标签降为次要色。
		lblColor := t.Text
		if cfg.disabled {
			lblColor = t.TextMuted
		}
		lbl := ui.Text(c, label).TextColor(lblColor).FontSize(t.FontSize)
		if !cfg.disabled && lbl.Clicked() {
			*checked = !*checked
			if cfg.onChg != nil {
				cfg.onChg()
			}
		}
	})
	if cfg.onChg != nil && box.Changed() {
		cfg.onChg()
	}
	return row
}

// RadioGroupItem 供 RadioGroup 内使用的单项。泛型对齐 antd 的受控值。
//
//	ant.RadioGroup(c, func() {
//	    ant.Radio(c, &size, "small", "小")
//	    ant.Radio(c, &size, "large", "大")
//	})
func RadioGroup(c *ui.Context, fn func()) ui.Element {
	return ui.RadioGroup(c, fn)
}

// Radio 单选项（antd Radio）。自绘圆环与内点：MyGo 原语的「禁用自动
// 变淡」会把选中内点一起洗掉，「禁用选中」与「禁用未选」看起来完全相同；
// 这里在禁用态关闭自动变淡，显式给出 antd 的禁用色（灰环 + 灰点 +
// 次要色文字），可交互性仍由 Disabled 保证。
func Radio[T comparable](c *ui.Context, selected *T, value T, label string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		o(cfg)
	}
	t := c.Theme()

	build := func() ui.Element {
		on := *selected == value
		row := ui.RadioBase(c, selected, value).Gap(t.Space(2)).AlignItems(ui.Center)
		row.Children(func() {
			dot := ui.Box(c).Size(t.Space(4), t.Space(4)).Radius(t.Space(2)).Shrink(0)
			inner := t.AccentText
			switch {
			case cfg.disabled && on:
				dot.Background(t.Surface.Mix(t.Text, 0.04)).Border(1, t.Border)
				inner = t.Text.Alpha(0.30)
			case cfg.disabled:
				dot.Background(t.Surface).Border(1, t.Border)
			case on:
				dot.Background(t.Accent)
			default:
				dot.Background(t.Surface).Border(1, t.Border.Mix(t.Text, 0.25))
				if row.Hovered() {
					dot.Border(1, t.Accent)
				}
			}
			dot.DrawOver(func(p *ui.Painter, r ui.Rect) {
				if on {
					d := t.Space(1.5)
					p.Fill(ui.Rect{X: r.X + (r.W-d)/2, Y: r.Y + (r.H-d)/2, W: d, H: d}, inner, d/2)
				}
			})
			lbl := t.Text
			if cfg.disabled {
				lbl = t.TextMuted
			}
			ui.Text(c, label).TextColor(lbl).FontSize(t.FontSize)
		})
		if cfg.disabled {
			row.Disabled(true)
			// MyGo 的禁用默认把整体按 50% 变淡；这里已显式给出 antd 禁用配色，
			// 再叠一次变淡会让「禁用选中」的圆环/内点与「禁用未选」糊成一样浅，
			// 所以关掉自动变淡（只影响这一个单选项）。
			row.DimDisabled(false)
		}
		if cfg.onChg != nil && row.Changed() {
			cfg.onChg()
		}
		return row
	}
	return build()
}

// Switch 开关（antd Switch）。开为品牌色：
//
//	ant.Switch(c, &app.enabled, ant.OnChange(app.toggle))
//
// 尺寸对齐 antd：44×22 轨道、18px 圆形滑块、2px 内边距；选中为主色。
func Switch(c *ui.Context, on *bool, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		o(cfg)
	}
	return switchControl(c, on, cfg)
}

// switchControl 自绘 antd Switch 轨道与滑块（原生 Switch 尺寸固定 40×22）。
func switchControl(c *ui.Context, on *bool, cfg *controlConfig) ui.Element {
	t := c.Theme()
	track := ui.ButtonBase(c).
		Size(t.Space(11), t.Space(5.5)).
		Radius(t.Space(2.75)).
		AlignItems(ui.Center).
		// ButtonBase 默认把子级居中：滑块必须从轨道左端起排，
		// 关闭态才是「贴左 2px」，而不是浮在轨道中间。
		Justify(ui.Start).
		Role(ui.RoleSwitch)
	if cfg.label != "" {
		track.Label(cfg.label)
	} else {
		track.Label("开关")
	}
	switch {
	case cfg.loading:
		// antd loading：轨道底色退为承托色，显示旋转指示。
		track.Background(t.Accent.Mix(internal.LayoutBg(t), 0.62))
	case *on:
		track.Background(t.Accent)
	default:
		// antd 关闭态轨道 = colorText 25%（亮 #bfbfbf / 暗 白 25%）。
		// 用 t.Border（#d9d9d9）太浅，白滑块压上去几乎看不出轨道。
		track.Background(t.Text.Alpha(0.25))
	}
	if cfg.disabled {
		track.Disabled(true)
	}
	track.Children(func() {
		// 滑块始终存在：加载中也在轨道上，旋转指示放进滑块里。
		// （此前 loading 分支直接丢弃滑块、把 Spinner 画在轨道中央，
		// 开关看起来像一个加载中的药丸，不是 antd 的 Switch。）
		knob := ui.Box(c).
			Size(t.Space(4.5), t.Space(4.5)).
			Radius(t.Space(2.25)).
			Center().
			Background(t.Surface)
		if cfg.loading {
			// 滑块里的旋转指示：Spinner 的布局尺寸是字号的 1.25 倍，
			// 用 Scale 缩到滑块内部，布局仍占一个滑块宽。
			knob.Children(func() {
				ui.Spinner(c).TextColor(t.Accent).Scale(0.62, 0.62)
			})
		} else {
			knob.Children(func() {})
		}
		if *on {
			knob.MarginStart(t.Space(6))
		} else {
			knob.MarginStart(t.Space(0.5))
		}
	})
	if !cfg.disabled && !cfg.loading && track.Clicked() {
		*on = !*on
		if cfg.onChg != nil {
			cfg.onChg()
		}
	}
	return track
}

// SwitchWithLabel 带旁边文字的开关（组合 Switch + 标签文本）。
func SwitchWithLabel(c *ui.Context, on *bool, label string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		o(cfg)
	}
	t := c.Theme()
	row := ui.Row(c).Gap(t.Space(2)).AlignItems(ui.Center)
	row.Children(func() {
		switchControl(c, on, cfg)
		// antd：禁用控件的标签降为次要色。
		lblColor := t.Text
		if cfg.disabled {
			lblColor = t.TextMuted
		}
		lbl := ui.Text(c, label).TextColor(lblColor).FontSize(t.FontSize)
		if !cfg.disabled && lbl.Clicked() {
			*on = !*on
			if cfg.onChg != nil {
				cfg.onChg()
			}
		}
	})
	return row
}

// Slider 滑动条（antd Slider）。宽度默认随父容器，可用返回值链式
// .FillWidth() / .Width() 调整：
//
//	ant.Slider(c, &volume, 0, 100, ant.OnChange(app.setVolume)).FillWidth()
func Slider(c *ui.Context, value *float64, lo, hi float64, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		o(cfg)
	}
	el := antSlider(c, value, lo, hi, cfg)
	if len(cfg.marks) == 0 {
		return el
	}
	// 刻度行（antd Slider marks）：滑轨下方按取值比例排布标注。
	return sliderWithMarks(c, el, cfg, lo, hi)
}

// antSlider 自绘 antd Slider：4px 轨道 + 14px 圆形手柄（白底 + 2px 主色描边）。
//
// MyGo 原生 Slider 的手柄是 20×16 的白色胶囊、只靠一层 8% 阴影勾边，
// 在白色卡片上几乎看不见（尤其静止态）；antd 的手柄是带 2px 主色环的
// 14px 圆点，任何底色上都清晰。轨道同理：antd 是 fillSecondary 4px 圆条，
// 已填充段为主色。
func antSlider(c *ui.Context, value *float64, lo, hi float64, cfg *controlConfig) ui.Element {
	t := c.Theme()
	thumb := t.Space(3.5)
	rail := t.Space(1)
	el := ui.SliderBase(c, value, lo, hi).
		Height(t.Space(5)).
		MinWidth(t.Space(20)).
		PaddingX(thumb / 2).
		FocusRing(false)
	// 禁用与 OnChange 统一走 applyControl（SliderBase 的 Changed 由它转回调）。
	applyControl(el, cfg)
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		frac := float32(0)
		if hi > lo {
			frac = float32((*value - lo) / (hi - lo))
		}
		if frac < 0 {
			frac = 0
		}
		if frac > 1 {
			frac = 1
		}
		railBg := internal.FillSecondary(t)
		fill := t.Accent
		ring := t.Accent
		if cfg.disabled {
			railBg = internal.FillDisabled(t)
			fill = internal.TextDisabled(t)
			ring = internal.TextDisabled(t)
		}
		cy := r.Y + r.H/2
		start := r.X + thumb/2
		x := start + (r.W-thumb)*frac
		p.Fill(ui.Rect{X: start, Y: cy - rail/2, W: r.W - thumb, H: rail}, railBg, rail/2)
		if x > start {
			p.Fill(ui.Rect{X: start, Y: cy - rail/2, W: x - start, H: rail}, fill, rail/2)
		}
		k := ui.Rect{X: x - thumb/2, Y: cy - thumb/2, W: thumb, H: thumb}
		p.Fill(k, t.Surface, thumb/2)
		p.Stroke(k, ring, thumb/2, 2)
	})
	return el
}

// sliderWithMarks 在滑轨下方拼一行刻度标注。标注按取值从 lo 到 hi
// 的顺序平铺，首项贴左、末项贴右、中间项均分（antd Slider marks 的排布）。
func sliderWithMarks(c *ui.Context, el ui.Element, cfg *controlConfig, lo, hi float64) ui.Element {
	t := c.Theme()
	col := ui.Column(c).FillWidth().Gap(t.Space(1.5))
	col.Children(func() {
		el.FillWidth()
		keys := make([]float64, 0, len(cfg.marks))
		for k := range cfg.marks {
			keys = append(keys, k)
		}
		sort.Float64s(keys)
		row := ui.Row(c).FillWidth().AlignItems(ui.Center)
		row.Children(func() {
			for i, k := range keys {
				cell := ui.Text(c, cfg.marks[k]).
					TextColor(t.TextMuted).
					FontSize(internal.FontText(t, 0.86)).
					SingleLine().
					Shrink(0)
				// 首尾贴两端、中间均分：除末项外都吃一份伸缩。
				if i < len(keys)-1 {
					cell.Grow(1)
				}
			}
		})
	})
	_ = lo
	_ = hi
	return col
}

// RangeSliderDouble 范围滑动条（antd Slider range）。
func RangeSliderDouble(c *ui.Context, low, high *float64, lo, hi, step float64, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		o(cfg)
	}
	el := ui.RangeSlider(c, low, high, lo, hi, step)
	applyControl(el, cfg)
	return el
}

// Rate 评分（antd Rate）：
//
//	ant.Rate(c, &score, 5, ant.OnChange(app.submit))
func Rate(c *ui.Context, value *int, max int, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		o(cfg)
	}
	el := ui.Rating(c, value, max)
	applyControl(el, cfg)
	return el
}

// Segmented 分段控制器（antd Segmented）。selected 为选中下标：
//
//	ant.Segmented(c, &tab, []string{"全部", "进行中", "已完成"}, ant.OnChange(app.filter))
func Segmented(c *ui.Context, selected *int, labels []string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		o(cfg)
	}
	// 自绘 antd Segmented：灰底承托容器、选中项白底 + 描边 + 轻阴影
	// （MyGo 原生 Segmented 为系统样式：白底容器、选中灰底，与 antd 相反）。
	// 尺寸档按 antd controlHeight 缩放：large 40 / middle 32 / small 24，
	// 项高 = 档高 - 2×容器内边距，字号同步（否则 ControlSize 对分段无效）。
	t := c.Theme()
	size := cfg.controlSize()
	h := internal.ControlHeight(t, size)
	font := internal.ControlFont(t, size)
	padX := internal.ControlPaddingX(t, size) - t.Space(1)
	group := ui.Row(c).
		Padding(t.Space(0.5)).
		Radius(t.Radius + t.Space(0.5)).
		Background(internal.LayoutBg(t)).
		AlignItems(ui.Center)
	group.Children(func() {
		for i, lb := range labels {
			i, lb := i, lb
			it := ui.ButtonBase(c).
				Height(h-t.Space(1)).
				Padding(0, padX).
				Radius(t.Radius * 0.67).
				Center()
			if cfg.disabled {
				// 禁用：选中项保留白色 thumb（antd 禁用 Segment 仍有 thumb），
				// 否则白底与承托灰底只差 1/255、选中不可辨；文字统一禁用色，
				// 选中项再深一档以便区分。
				bg := internal.LayoutBg(t)
				textColor := internal.TextDisabled(t)
				if *selected == i {
					bg = t.Surface
					it.Border(1, t.Border)
					textColor = t.Text.Alpha(0.45)
				}
				it.Background(bg)
				it.Children(func() {
					ui.Text(c, lb).TextColor(textColor).FontSize(font)
				})
			} else if *selected == i {
				it.Background(t.Surface)
				it.Border(1, t.Border)
				it.Shadow(0, 1, 2, 0, t.Text.Alpha(0.08))
				it.Children(func() {
					ui.Text(c, lb).TextColor(t.Text).FontSize(font).FontWeight(500)
				})
			} else {
				it.Children(func() {
					ui.Text(c, lb).TextColor(t.TextMuted).FontSize(font)
				})
			}
			if it.Clicked() && !cfg.disabled {
				*selected = i
				if cfg.onChg != nil {
					cfg.onChg()
				}
			}
		}
	})
	applyControl(group, cfg)
	return group
}

// Select 下拉选择（antd Select）。selected 与 options 由调用方持有；自绘
// antd 规格的触发器（32px 高、11px 水平内边距、6px 圆角、右侧箭头）与
// 下拉面板（32px 选项、选中/悬停浅底），键盘导航由 SelectBase 提供：
//
//	var city string
//	ant.Select(c, &city, []string{"北京", "上海", "广州"}, ant.OnChange(app.reload))
//
// SelectGroup 下拉分组（antd OptGroup）：组标题 + 一组选项。
type SelectGroup struct {
	Label   string
	Options []string
}

func Select(c *ui.Context, selected *string, options []string, opts ...ControlOption) ui.Element {
	return selectCore(c, selected, []SelectGroup{{Options: options}}, opts...)
}

// SelectGrouped 带分组标题的下拉（antd 分组选择）。
func SelectGrouped(c *ui.Context, selected *string, groups []SelectGroup, opts ...ControlOption) ui.Element {
	return selectCore(c, selected, groups, opts...)
}

func selectCore(c *ui.Context, selected *string, groups []SelectGroup, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		o(cfg)
	}
	t := c.Theme()

	before := *selected
	sel := ui.SelectBase(c, selected)

	// 触发器：与 Input 同高的 antd Select 外框。
	sel.Trigger.
		Height(internal.ControlHeight(t, cfg.controlSize())).
		Padding(0, t.Space(3)).
		Radius(t.Radius).
		Border(1, controlBorder(t, cfg)).
		Background(t.Surface).
		AlignItems(ui.Center).
		Justify(ui.SpaceBetween).
		Gap(t.Space(1))
	if cfg.disabled {
		sel.Trigger.Disabled(true)
		sel.Trigger.Background(internal.FillDisabled(t))
	}
	sel.Trigger.Children(func() {
		label := *selected
		color := t.Text
		if label == "" {
			label, color = cfg.placeholder(), internal.PlaceholderColor(t)
		}
		if cfg.disabled {
			color = internal.TextDisabled(t)
		}
		// 文字占满剩余宽度，箭头才能稳定贴在右端（否则 SingleLine 文本
		// 会把箭头挤出触发器可视区）。
		ui.Text(c, label).TextColor(color).
			FontSize(internal.ControlFont(t, cfg.controlSize())).SingleLine().Grow(1)
		if cfg.allowClear && *selected != "" && !cfg.disabled {
			x := ui.ButtonBase(c).Size(t.Space(4), t.Space(4)).Radius(t.Space(2)).
				Center().Label("清空选择")
			x.Children(func() {
				icon.Icon(c, icon.Close, t.Space(2.5), icon.WithColor(t.TextMuted))
			})
			if x.Hovered() {
				x.Background(t.SurfaceHover)
			}
			if x.Clicked() {
				*selected = ""
				if cfg.onChg != nil {
					cfg.onChg()
				}
			}
		}
		icon.Icon(c, icon.Down, t.Space(3), icon.WithColor(map[bool]ui.Color{true: internal.TextDisabled(t), false: t.TextMuted}[cfg.disabled]))
	})

	// 下拉面板：8px 内边距、6px 圆角、32px 选项高。
	sel.Popup(func(panel ui.Element) {
		panel.Padding(t.Space(1)).
			Radius(t.Radius+t.Space(0.5)).
			Background(t.Surface).
			Border(1, t.Border).
			Shadow(0, 6, 16, 0, internal.PanelShadow(t))
		for _, grp := range groups {
			if grp.Label != "" {
				head := ui.Row(c).FillWidth().Padding(t.Space(1), t.Space(2))
				head.Children(func() {
					ui.Text(c, grp.Label).TextColor(t.TextMuted).
						FontSize(internal.FontText(t, 0.86))
				})
			}
			for _, opt := range grp.Options {
				opt := opt
				item := sel.Item(opt).
					Height(internal.ControlHeight(t, internal.SizeSmall)).
					Padding(0, t.Space(2)).
					Radius(t.Radius * 0.67).
					AlignItems(ui.Center)
				if opt == *selected {
					item.Background(internal.SelectionBg(t))
				} else if item.Highlighted() {
					item.Background(t.SurfaceHover)
				}
				item.Children(func() {
					ui.Text(c, opt).TextColor(t.Text).
						FontSize(internal.ControlFont(t, cfg.controlSize())).SingleLine()
				})
			}
		}
	})

	if *selected != before && cfg.onChg != nil {
		cfg.onChg()
	}
	return sel.Trigger
}

// Combobox 可输入下拉（antd AutoComplete / Combobox）：输入过滤 + 下拉候选。
//
//	var q string
//	ant.Combobox(c, &q, []string{"重启服务", "重启网关"}, ant.OnChange(app.suggest))
func Combobox(c *ui.Context, selected *string, options []string, opts ...ControlOption) ui.Element {
	return comboboxCore(c, selected, options, opts)
}

// comboboxCore Combobox 的自绘实现：ui.ComboboxBase 触发器输入框 +
// 候选面板（Select 同款观感），键入文本保留在 *selected。
func comboboxCore(c *ui.Context, selected *string, options []string, opts []ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		o(cfg)
	}
	t := c.Theme()

	before := *selected
	cb := ui.ComboboxBase(c, selected)
	// 输入框对齐 antd：32px 高、11px 水平内边距、6px 圆角、1px 描边。
	cb.Input.
		Height(internal.ControlHeight(t, cfg.controlSize())).
		Padding(0, internal.ControlPaddingX(t, cfg.controlSize())).
		Radius(t.Radius).
		Border(1, controlBorder(t, cfg)).
		Background(t.Surface).
		Placeholder(cfg.placeholder()).
		PlaceholderColor(internal.PlaceholderColor(t)).
		FontSize(internal.ControlFont(t, cfg.controlSize()))
	if cfg.disabled {
		cb.Input.Disabled(true)
		cb.Input.Background(internal.FillDisabled(t))
	}

	// 候选面板与 Select 相同：8px 圆角、32px 选项、选中/悬停浅底。
	cb.Popup(func(panel ui.Element) {
		panel.Padding(t.Space(1)).
			Radius(t.Radius+t.Space(0.5)).
			Background(t.Surface).
			Border(1, t.Border).
			Shadow(0, 6, 16, 0, internal.PanelShadow(t))
		for _, opt := range options {
			opt := opt
			item := cb.Item(opt).
				Height(internal.ControlHeight(t, internal.SizeSmall)).
				Padding(0, t.Space(2)).
				Radius(t.Radius * 0.67).
				AlignItems(ui.Center)
			if opt == *selected {
				item.Background(internal.SelectionBg(t))
			} else if item.Highlighted() {
				item.Background(t.SurfaceHover)
			}
			item.Children(func() {
				ui.Text(c, opt).TextColor(t.Text).
					FontSize(internal.ControlFont(t, cfg.controlSize())).SingleLine()
			})
		}
	})

	// ComboboxBase 只报告 Chosen，需由调用方写回输入文本。
	if chosen, ok := cb.Chosen(); ok {
		*selected = chosen
		if chosen != before && cfg.onChg != nil {
			cfg.onChg()
		}
	}
	return cb.Input
}

// SelectMulti 多选下拉（antd Select mode="multiple"）。selected 由调用方
// 持有，点击选项切换选中，触发器内以标签展示已选：
//
//	var tags []string
//	ant.SelectMulti(c, &tags, []string{"前端", "后端", "设计"}, ant.OnChange(app.save))
func SelectMulti(c *ui.Context, selected *[]string, options []string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		o(cfg)
	}
	t := c.Theme()
	before := slices.Clone(*selected)

	host := ui.Row(c)
	open := ui.Local(host, "ant.selectmulti.open", func() bool { return false })
	has := func(v string) bool { return slices.Contains(*selected, v) }

	trigger := ui.ButtonBase(c).
		MinHeight(internal.ControlHeight(t, cfg.controlSize())).
		Padding(t.Space(1), t.Space(2)).
		Radius(t.Radius).
		Border(1, controlBorder(t, cfg)).
		Background(t.Surface).
		AlignItems(ui.Center).
		Gap(t.Space(1))
	trigger.Label("多选下拉")
	if cfg.disabled {
		trigger.Disabled(true)
	}
	trigger.Children(func() {
		chips := ui.Row(c).Gap(t.Space(1)).AlignItems(ui.Center).Grow(1)
		if trigger.Hovered() && !cfg.disabled {
			trigger.Border(1, t.Accent)
		}
		chips.Children(func() {
			if len(*selected) == 0 {
				ui.Text(c, cfg.placeholder()).TextColor(map[bool]ui.Color{true: internal.TextDisabled(t), false: internal.PlaceholderColor(t)}[cfg.disabled]).
					FontSize(internal.ControlFont(t, cfg.controlSize()))
				return
			}
			for _, v := range *selected {
				v := v
				chip := ui.Row(c).Height(t.Space(5)).
					Padding(0, t.Space(1.5)).
					Radius(t.Radius * 0.67).
					Background(internal.FillSecondary(t)).
					AlignItems(ui.Center).Gap(t.Space(1))
				chip.Children(func() {
					ui.Text(c, v).TextColor(t.Text).FontSize(internal.FontText(t, 0.86)).SingleLine()
					x := ui.ButtonBase(c).Size(t.Space(3.5), t.Space(3.5)).
						Radius(t.Space(1.75)).Center().Label("移除 " + v)
					if x.Hovered() {
						x.Background(t.Text.Alpha(0.08))
					}
					x.Children(func() {
						icon.Icon(c, icon.Close, t.Space(2), icon.WithColor(t.TextMuted))
					})
					if x.Clicked() && !cfg.disabled {
						*selected = slices.DeleteFunc(*selected, func(s string) bool { return s == v })
					}
				})
			}
		})
		icon.Icon(c, icon.Down, t.Space(3), icon.WithColor(t.TextMuted))
	})
	if trigger.Clicked() && !cfg.disabled {
		*open = !*open
	}

	ui.PopoverBase(c, trigger, open, func(panel ui.Element) {
		internal.PopupPanel(t, panel)
		box := ui.Column(c).Width(t.Space(56)).Gap(t.Space(1)).
			Padding(t.Space(1))
		box.Children(func() {
			for _, opt := range options {
				opt := opt
				item := ui.ButtonBase(c).FillWidth().
					Height(internal.ControlHeight(t, internal.SizeSmall)).
					Padding(0, t.Space(2)).
					Radius(t.Radius * 0.67).
					// ButtonBase 默认居中：选项要像菜单项一样左对齐，
					// 否则复选框与文字会缩在面板中间。
					Justify(ui.Start).
					AlignItems(ui.Center).Gap(t.Space(2))
				if item.Hovered() {
					item.Background(t.SurfaceHover)
				}
				item.Children(func() {
					box := ui.Box(c).Size(t.Space(4), t.Space(4)).
						Radius(t.Space(0.5)).Border(1, t.Border).Center()
					if has(opt) {
						box.Background(t.Accent)
						box.Border(1, t.Accent)
						box.Children(func() {
							icon.Icon(c, icon.Check, t.Space(2.5), icon.WithColor(t.AccentText))
						})
					} else {
						box.Children(func() {})
					}
					ui.Text(c, opt).TextColor(t.Text).
						FontSize(internal.ControlFont(t, cfg.controlSize())).SingleLine()
				})
				if item.Clicked() {
					if has(opt) {
						*selected = slices.DeleteFunc(*selected, func(s string) bool { return s == opt })
					} else {
						if cfg.maxCount > 0 && len(*selected) >= cfg.maxCount {
							continue
						}
						*selected = append(*selected, opt)
					}
				}
			}
		})
	})

	if !slices.Equal(before, *selected) && cfg.onChg != nil {
		cfg.onChg()
	}
	return host
}

// SelectSearch 可搜索下拉（antd Select showSearch）：键入关键字过滤候选，
// 只能选中候选之一（与 Combobox 的差别是值受限）：
//
//	var city string
//	ant.SelectSearch(c, &city, []string{"北京", "上海", "广州"})
func SelectSearch(c *ui.Context, selected *string, options []string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		o(cfg)
	}
	t := c.Theme()

	host := ui.Row(c)
	query := ui.Local(host, "ant.selectsearch.query", func() string { return *selected })
	before := *selected

	cb := ui.ComboboxBase(c, query)
	cb.Input.
		Placeholder(cfg.placeholder()).
		Label("城市选择").
		Height(internal.ControlHeight(t, cfg.controlSize())).
		Padding(0, internal.ControlPaddingX(t, cfg.controlSize())).
		Radius(t.Radius).
		Border(1, controlBorder(t, cfg)).
		Background(t.Surface).
		FontSize(internal.ControlFont(t, cfg.controlSize()))
	if cfg.disabled {
		cb.Input.Disabled(true)
	}

	q := strings.ToLower(strings.TrimSpace(*query))
	var matched []string
	for _, opt := range options {
		if q == "" || strings.Contains(strings.ToLower(opt), q) {
			matched = append(matched, opt)
		}
	}

	cb.Popup(func(panel ui.Element) {
		panel.Padding(t.Space(1)).
			Radius(t.Radius+t.Space(0.5)).
			Background(t.Surface).
			Border(1, t.Border).
			Shadow(0, 6, 16, 0, internal.PanelShadow(t))
		for _, opt := range matched {
			opt := opt
			item := cb.Item(opt).
				Height(internal.ControlHeight(t, internal.SizeSmall)).
				Padding(0, t.Space(2)).
				Radius(t.Radius * 0.67).
				AlignItems(ui.Center)
			if opt == *selected {
				item.Background(internal.SelectionBg(t))
			} else if item.Highlighted() {
				item.Background(t.SurfaceHover)
			}
			item.Children(func() {
				ui.Text(c, opt).TextColor(t.Text).
					FontSize(internal.ControlFont(t, cfg.controlSize())).SingleLine()
			})
		}
		if len(matched) == 0 {
			ui.Text(c, "无匹配项").TextColor(t.TextMuted).
				FontSize(internal.FontText(t, 0.86)).Padding(t.Space(2))
		}
	})

	if chosen, ok := cb.Chosen(); ok {
		*selected = chosen
		*query = chosen
		if chosen != before && cfg.onChg != nil {
			cfg.onChg()
		}
	}
	return cb.Input
}

// CheckboxAll 三态复选框（全选框：全选/半选/未选），antd 表格表头场景：
//
//	var all ui.CheckState
//	ant.CheckboxAll(c, &all, "全选")
func CheckboxAll(c *ui.Context, state *ui.CheckState, label string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		o(cfg)
	}
	el := ui.CheckboxState(c, state, label)
	applyControl(el, cfg)
	return el
}

// AutoComplete 自动补全（antd AutoComplete）：保留用户键入内容，同时给出
// 候选建议；与 ant.Combobox 的差别是值不限于候选之一：
//
//	ant.AutoComplete(c, &app.city, []string{"北京", "上海", "广州"})
//
//	ant.AutoComplete(c, &app.city, []string{"北京", "上海", "广州"})
//
// 基于自绘的 Combobox 触发器与候选面板（与 Select 同款观感），并按输入
// 过滤候选（antd 默认 filterOption：包含即命中，不区分大小写）；键入的
// 自由文本保留在 *value，不限于候选之一。
func AutoComplete(c *ui.Context, value *string, suggestions []string, opts ...ControlOption) ui.Element {
	q := strings.ToLower(strings.TrimSpace(*value))
	filtered := suggestions
	if q != "" {
		filtered = make([]string, 0, len(suggestions))
		for _, s := range suggestions {
			if strings.Contains(strings.ToLower(s), q) {
				filtered = append(filtered, s)
			}
		}
	}
	return comboboxCore(c, value, filtered, opts)
}

// Toggle 保持按下的按钮（antd 编辑器工具条场景，例如加粗、斜体）：按下时
// 主色浅底 + 主色文字，未按下为常规描边按钮：
//
//	ant.Toggle(c, &app.bold, "B", ant.OnChange(app.save))
func Toggle(c *ui.Context, on *bool, label string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		o(cfg)
	}
	t := c.Theme()
	// 自绘 antd 外观（MyGo 原生 Toggle 按下为 SurfacePressed 灰底，
	// 与 antd 的主色高亮不一致），用 ToggleBase 保留点击/键盘语义。
	var el ui.Element
	host := ui.Row(c).AlignItems(ui.Center)
	host.Children(func() {
		el = ui.ToggleBase(c, on).Height(internal.ControlHeight(t, cfg.controlSize())).
			Padding(0, t.Space(3)).
			Radius(t.Radius).
			Center()
		if cfg.disabled {
			// 禁用 + 选中若继续用主色，会被引擎的 50% 淡出洗成「浅蓝描边」，
			// 比旁边完全灰化的未选项更抢眼，看起来仍可点；这里显式灰化。
			bg := t.Surface
			if *on {
				bg = t.Surface.Mix(t.Text, 0.04)
			}
			el.Background(bg).Border(1, t.Border)
			el.Children(func() {
				ui.Text(c, label).TextColor(internal.TextDisabled(t)).FontSize(t.FontSize).SingleLine()
			})
		} else if *on {
			el.Background(t.Accent.Alpha(0.12)).Border(1, t.Accent)
			el.Children(func() {
				ui.Text(c, label).TextColor(t.Accent).FontSize(t.FontSize).SingleLine()
			})
		} else {
			el.Background(t.Surface).Border(1, t.Border)
			el.Children(func() {
				ui.Text(c, label).TextColor(t.Text).FontSize(t.FontSize).SingleLine()
			})
		}
		applyControl(el, cfg)
	})
	return host
}

// ToggleGroup 连体状态按钮组（antd Radio.Button 组）：外侧圆角、内侧 1px
// 分隔，选中项主色描边 + 主色文字。*selected 为选中下标：
//
//	ant.ToggleGroup(c, &app.align, []string{"左", "中", "右"}, ant.OnChange(app.save))
func ToggleGroup(c *ui.Context, selected *int, labels []string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		o(cfg)
	}
	t := c.Theme()
	// 自绘 antd Radio.Button：MyGo 原生 ToggleGroup 的槽为浅灰承托容器、
	// 按下为灰底且随父容器撑满宽度，与 antd 的连体按钮组不一致。
	group := ui.Row(c).Shrink(0).Radius(t.Radius).AlignItems(ui.Center)
	if cfg.disabled {
		group.Disabled(true)
	}
	group.Children(func() {
		for i, lb := range labels {
			i, lb := i, lb
			last := i == len(labels)-1
			picked := *selected == i
			it := ui.ToggleBase(c, new(bool)).
				Height(internal.ControlHeight(t, cfg.controlSize())).
				Padding(0, t.Space(4)).
				Center()
			// 连体按钮：只有首尾外角是圆角，中间项保持直角，接缝才连贯。
			switch {
			case i == 0 && last:
				it.Radius(t.Radius)
			case i == 0:
				it.Radius(t.Radius, 0, 0, t.Radius)
			case last:
				it.Radius(0, t.Radius, t.Radius, 0)
			default:
				it.Radius(0)
			}
			if cfg.disabled {
				// 禁用组整体降级：灰底灰字，选中项也不再出主色（否则看起来仍可点）。
				bg := t.Surface
				if picked {
					bg = t.Surface.Mix(t.Text, 0.04)
				}
				it.Background(bg).Border(1, t.Border)
				it.Children(func() {
					ui.Text(c, lb).TextColor(internal.TextDisabled(t)).FontSize(t.FontSize).SingleLine()
				})
			} else if picked {
				it.Background(t.Surface).Border(1, t.Accent)
				it.Children(func() {
					ui.Text(c, lb).TextColor(t.Accent).FontSize(t.FontSize).SingleLine()
				})
			} else {
				it.Background(t.Surface).Border(1, t.Border)
				it.Children(func() {
					ui.Text(c, lb).TextColor(t.Text).FontSize(t.FontSize).SingleLine()
				})
			}
			// 非首项左移 1px 压掉相邻描边的双线；选中项的左接缝用主色阴影覆盖；
			// 后一项则去掉左边框，让选中项的右主色边框露出来（若仍用负边距，
			// 后一项的不透明底会把这条 1px 主色右边框盖住，选中框右边开口）。
			if i > 0 {
				if *selected == i-1 {
					it.BorderWidth(1, 1, 1, 0)
				} else {
					it.MarginStart(-1)
				}
			}
			if picked && i > 0 && !cfg.disabled {
				it.Shadow(-1, 0, 0, 0, t.Accent)
			}
			if it.Clicked() && !cfg.disabled {
				*selected = i
				if cfg.onChg != nil {
					cfg.onChg()
				}
			}
		}
	})
	return group
}
