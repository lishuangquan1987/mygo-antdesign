package antmobile

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Rate / Slider / Stepper（antd-mobile v5.43.0 换肤，docs/design/16 §6.5）。
//
// Rate：星 24px（padding 3px、antd 原生 Star SVG 路径 42×40，每星盒 31.2×30）、
// 选中 antd-mobile Yellow（--adm-color-yellow #ff9f18）、未选中 Border 灰；
// allowHalf 时左半叠加同形星（50% 裁切）。
// Slider：容器 padding 5px 14px，轨道 3px FillContent 圆角 3、填充主色、
// thumb 28px 白底圆 + 阴影 0 2px 5px rgba(0,0,0,.12) + 12px 三竖条图标；
// 禁用填充叠白 60%、图标 40% 透明、阴影减半。
// Stepper：100×28（44 输入 + 2×28 按钮）、无边框、圆角 2px、溢出裁切；
// 按钮 FillContent 底、Primary 15px 图标（边界/禁用变 Weak）、按压 8% 黑叠层；
// 中间 2px 透明左右边隔开，输入 FillContent 底、13px 居中。

// ---------- Rate ----------

// RateOption 定制评分。
type RateOption func(*rateConfig)

type rateConfig struct {
	max       int
	allowHalf bool
	clearable bool
	disabled  bool
	onChange  func()
	label     string
}

// RateCount 星标个数（默认 5）。
func RateCount(n int) RateOption { return func(c *rateConfig) { c.max = n } }

// RateAllowHalf 允许半星（值信号用 *ui.Signal[float64] 保存 x.5）。
func RateAllowHalf(b bool) RateOption { return func(c *rateConfig) { c.allowHalf = b } }

// RateClearable 再点当前星清零（antd-mobile 默认开启）。
func RateClearable(b bool) RateOption { return func(c *rateConfig) { c.clearable = b } }

// RateDisabled 禁用。
func RateDisabled(b bool) RateOption { return func(c *rateConfig) { c.disabled = b } }

// RateOnChange 评分变化回调。
func RateOnChange(fn func()) RateOption { return func(c *rateConfig) { c.onChange = fn } }

// RateAriaLabel 无障碍朗读名。
func RateAriaLabel(label string) RateOption { return func(c *rateConfig) { c.label = label } }

// rateValue 是 Rate 值信号的元素类型：int 用于整星，float64 可保存半星。
type rateValue interface {
	~int | ~float64
}

// antd-mobile rate/star.js 原形 SVG（42×40）。
const rateStarSVG = `<svg viewBox="0 0 42 40" xmlns="http://www.w3.org/2000/svg"><path d="m21 34-10.52 5.53a2 2 0 0 1-2.902-2.108l2.01-11.714-8.511-8.296a2 2 0 0 1 1.108-3.411l11.762-1.71 5.26-10.657a2 2 0 0 1 3.586 0l5.26 10.658L39.815 14a2 2 0 0 1 1.108 3.411l-8.51 8.296 2.009 11.714a2 2 0 0 1-2.902 2.109L21 34Z" fill="currentColor" fill-rule="evenodd"/></svg>`

// rateStarGeometry 常量：星字号 24、padding 0.125em=3、SVG 42×40 宽高比。
const (
	rateStarSize = float32(24)
	rateStarPad  = float32(3)
	rateStarImgW = rateStarSize * 42.0 / 40.0 // 25.2
	rateStarBoxW = rateStarImgW + 2*rateStarPad
	rateStarBoxH = rateStarSize + 2*rateStarPad
)

// Rate 受控评分（整星值 *ui.Signal[int]）：
//
//	v := ui.NewSignal(0)
//	antmobile.Rate(v, antmobile.RateCount(5))
func Rate(value *ui.Signal[int], opts ...RateOption) ui.Element {
	return rateOf(value, opts...)
}

// RateFloat 半星评分（*ui.Signal[float64]；配合 RateAllowHalf 使用）。
func RateFloat(value *ui.Signal[float64], opts ...RateOption) ui.Element {
	return rateOf(value, opts...)
}

func rateOf[T rateValue](value *ui.Signal[T], opts ...RateOption) ui.Element {
	if value == nil {
		panic("antmobile.Rate: value signal must not be nil")
	}
	cfg := rateConfig{max: 5, clearable: true}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	if cfg.max <= 0 {
		cfg.max = 5
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	starSVG, _ := parseSVG(rateStarSVG)
	get := func() float64 { return float64(value.Get()) }
	apply := func(v float64) {
		v = math.Max(0, math.Min(float64(cfg.max), v))
		// 先按信号元素类型 T 转换（int 信号会截断 x.5），再与当前值比较：
		// 否则 int 信号 + RateAllowHalf 点半星/按 0.5 步进时，值没变却每次都
		// 触发 OnChange（apply(2.5) → Set(2)，仍 ≠ get()=2）。
		converted := T(v)
		if converted == value.Peek() {
			return
		}
		value.Set(converted)
		if cfg.onChange != nil {
			cfg.onChange()
		}
	}
	bound := func(x float32) float64 {
		w := rateStarBoxW * float32(cfg.max)
		if w <= 0 {
			return 0
		}
		raw := float64(x/w) * float64(cfg.max)
		if raw < 0 {
			raw = 0
		}
		if raw > float64(cfg.max) {
			raw = float64(cfg.max)
		}
		var v float64
		if cfg.allowHalf {
			v = math.Ceil(raw*2) / 2
		} else {
			v = math.Ceil(raw)
		}
		return math.Max(0, math.Min(float64(cfg.max), v))
	}
	anim := ui.Animation{Duration: 300 * time.Millisecond, Ease: easeCSS}
	colorFor := func(active bool) s.Color {
		if active {
			return tok.Yellow
		}
		return tok.Border
	}
	root := ui.Row().Style(
		s.Width(rateStarBoxW*float32(cfg.max)),
		s.Height(rateStarBoxH),
		s.Shrink(0),
		s.AlignSelf(s.Start),
		s.Align(s.Center),
	)
	if cfg.label != "" {
		root.Label(cfg.label)
	} else {
		// 未显式给朗读名时用 Locale.RatingStarsFormat 的默认名（如「5 星」），
		// 避免 slider 以无名控件暴露给读屏。
		root.Label(fmt.Sprintf(loc().RatingStarsFormat, cfg.max))
	}
	// 读屏语义：slider（0..max，当前分值，步长 1 / 0.5）；方向键 / Home / End
	// 调整，clearable 时 Backspace 清零。指针点击 / 拖动逻辑保持不变。
	rateStep := float64(1)
	if cfg.allowHalf {
		rateStep = 0.5
	}
	root.Role(ui.RoleSlider).
		Range(0, float64(cfg.max), get).
		Step(rateStep).
		Value(func() string { return strconv.FormatFloat(get(), 'f', -1, 64) }).
		AccessDisabled(cfg.disabled)
	if !cfg.disabled {
		root.Focusable()
		root.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 {
				return false
			}
			switch k.Key {
			case ui.KeyRight, ui.KeyUp:
				apply(math.Min(float64(cfg.max), get()+rateStep))
				return true
			case ui.KeyLeft, ui.KeyDown:
				apply(math.Max(0, get()-rateStep))
				return true
			case ui.KeyHome:
				apply(0)
				return true
			case ui.KeyEnd:
				apply(float64(cfg.max))
				return true
			case ui.KeyBackspace:
				if cfg.clearable {
					apply(0)
					return true
				}
			}
			return false
		})
		var pressing bool
		var moved bool
		var pressX float32
		var pressVal float64
		root.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button != 0 {
					return
				}
				pressing = true
				moved = false
				pressX = ev.X
				pressVal = get()
			case ui.PointerMove:
				if !pressing {
					return
				}
				if !moved && math.Abs(float64(ev.X-pressX)) > 4 {
					moved = true
				}
				if moved {
					apply(bound(ev.X))
				}
			case ui.PointerRelease, ui.PointerCancel:
				if !pressing {
					return
				}
				pressing = false
				if !moved && ev.Kind == ui.PointerRelease {
					v := bound(ev.X)
					if cfg.clearable && v == pressVal {
						if pressVal != 0 {
							apply(0)
						}
					} else {
						apply(v)
					}
				}
			}
		})
	} else {
		root.Disabled(true).DimDisabled(false)
	}
	root.Children(func() {
		for i := 0; i < cfg.max; i++ {
			star := float64(i + 1)
			halfVal := float64(i) + 0.5
			box := ui.Box().Style(
				s.Position(s.Relative),
				s.Width(rateStarBoxW),
				s.Height(rateStarBoxH),
				s.Shrink(0),
			)
			box.Children(func() {
				renderStar := func(active func() bool, half bool) {
					var layer ui.Element
					if half {
						layer = ui.Box().Style(
							s.Position(s.Absolute),
							s.Left(0), s.Top(0),
							s.Width(rateStarBoxW*0.5), s.Height(rateStarBoxH),
							s.Padding(rateStarPad, 0, rateStarPad, rateStarPad),
							s.Overflow(s.Clip),
						)
					} else {
						layer = ui.Box().Style(
							s.Width(rateStarBoxW), s.Height(rateStarBoxH),
							s.Padding(rateStarPad),
						)
					}
					layer.Children(func() {
						if starSVG == nil {
							return
						}
						ui.Image(starSVG).Style(
							s.Width(rateStarImgW), s.Height(rateStarSize),
							s.Dynamic(func() s.Attr {
								if active() {
									return s.TextColor(colorFor(true))
								}
								return s.TextColor(colorFor(false))
							}),
							ui.Animate(&ui.Transition{Animation: anim, Colors: true}),
						)
					})
				}
				renderStar(func() bool { return get() >= star }, false)
				if cfg.allowHalf {
					renderStar(func() bool { return get() >= halfVal }, true)
				}
			})
		}
	})
	return root
}

// ---------- Slider ----------

// SliderOption 定制滑块。
type SliderOption func(*sliderConfig)

type sliderConfig struct {
	lo       float64
	hi       float64
	hasRange bool
	step     float64
	disabled bool
	onChange func()
	label    string
}

// SliderRange 滑块取值区间（默认 0–100）。
func SliderRange(lo, hi float64) SliderOption {
	return func(c *sliderConfig) { c.lo, c.hi, c.hasRange = lo, hi, true }
}

// SliderStep 步长（默认 1，与 antd-mobile 一致；0 = 连续）。
func SliderStep(step float64) SliderOption { return func(c *sliderConfig) { c.step = step } }

// SliderDisabled 禁用。
func SliderDisabled(b bool) SliderOption { return func(c *sliderConfig) { c.disabled = b } }

// SliderOnChange 值变化回调。
func SliderOnChange(fn func()) SliderOption { return func(c *sliderConfig) { c.onChange = fn } }

// SliderAriaLabel 无障碍朗读名。
func SliderAriaLabel(label string) SliderOption { return func(c *sliderConfig) { c.label = label } }

// Slider 受控滑块（值由信号绑定，范围走 Option）：
//
//	v := ui.NewSignal(50.0)
//	antmobile.Slider(v, antmobile.SliderRange(0, 100), antmobile.SliderStep(5))
func Slider(value *ui.Signal[float64], opts ...SliderOption) ui.Element {
	if value == nil {
		panic("antmobile.Slider: value signal must not be nil")
	}
	cfg := sliderConfig{step: 1}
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
	lo, hi := float64(0), float64(100)
	if cfg.hasRange {
		lo, hi = cfg.lo, cfg.hi
	}
	el := ui.SliderBase(value, lo, hi, ui.SliderOptions{Step: cfg.step})
	el.Style(
		s.Height(dip29),
		s.AlignSelf(s.Stretch),
		s.Shrink(1),
		s.Padding(dip5, dip14),
	)
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		// 内容区：padding 5px 14px 内，轨道容器上下 8px，轨道高 3px。
		x0 := r.X + 14
		w := r.W - 28
		if w < 0 {
			w = 0
		}
		trackY := r.Y + 5 + 8
		const trackH = float32(3)
		f := float32(0)
		if hi > lo {
			f = float32(math.Max(0, math.Min(1, (value.Peek()-lo)/(hi-lo))))
		}
		track := ui.Rect{X: x0, Y: trackY, W: w, H: trackH}
		p.Fill(track, tok.FillContent, 3)
		fillW := w * f
		if fillW > 0 {
			fill := ui.Rect{X: x0, Y: trackY, W: fillW, H: trackH}
			p.Fill(fill, tok.Primary, 3)
			if cfg.disabled {
				p.Fill(fill, pureWhite.Alpha(0.6), 3)
			}
		}
		cx := x0 + w*f
		cy := trackY + trackH/2
		thumb := ui.Rect{X: cx - 14, Y: cy - 14, W: 28, H: 28}
		shadowAlpha := float32(0.12)
		if cfg.disabled {
			shadowAlpha = 0.06
		}
		p.Shadow(thumb, 14, 0, 2, 5, 0, overlayBlack(shadowAlpha))
		p.Fill(thumb, tok.TextLightSolid, 14)
		// 12×12 ThumbIcon（24 viewBox：三根圆角竖条，scale 0.5）。
		iconColor := tok.Primary
		if cfg.disabled {
			iconColor = tok.Primary.Alpha(0.4)
		}
		ix, iy := cx-6, cy-6
		p.Fill(ui.Rect{X: ix + 5, Y: iy, W: 2, H: 12}, iconColor, 1)
		p.Fill(ui.Rect{X: ix, Y: iy + 2, W: 2, H: 8}, iconColor, 1)
		p.Fill(ui.Rect{X: ix + 10, Y: iy + 2, W: 2, H: 8}, iconColor, 1)
	})
	ui.Effect(func() {
		value.Get()
		el.Repaint()
	})
	el.Disabled(cfg.disabled).DimDisabled(false)
	if cfg.label != "" {
		el.Label(cfg.label)
	}
	if cfg.onChange != nil {
		el.OnChange(cfg.onChange)
	}
	return el
}

// ---------- Stepper ----------

// StepperOption 定制步进器。
type StepperOption func(*stepperConfig)

type stepperConfig struct {
	min      float64
	max      float64
	hasMax   bool
	step     float64
	disabled bool
	onChange func()
	label    string
}

// StepperRange 取值区间（未设置时下界 0、无上界；max 仅在设置后生效）。
func StepperRange(lo, hi float64) StepperOption {
	return func(c *stepperConfig) { c.min, c.max, c.hasMax = lo, hi, true }
}

// StepperStep 步长（默认 1）。
func StepperStep(step float64) StepperOption { return func(c *stepperConfig) { c.step = step } }

// StepperDisabled 禁用。
func StepperDisabled(b bool) StepperOption { return func(c *stepperConfig) { c.disabled = b } }

// StepperOnChange 值变化回调。
func StepperOnChange(fn func()) StepperOption { return func(c *stepperConfig) { c.onChange = fn } }

// StepperAriaLabel 无障碍朗读名。
func StepperAriaLabel(label string) StepperOption { return func(c *stepperConfig) { c.label = label } }

// stepperHeight 步进器高度（antd-mobile 组件基准 28px）。
const stepperHeight = float32(28)

// Stepper 受控步进器（值由信号绑定；antd-mobile 的「− 值 +」外观）：
//
//	v := ui.NewSignal(1.0)
//	antmobile.Stepper(v, antmobile.StepperRange(0, 10), antmobile.StepperStep(1))
func Stepper(value *ui.Signal[float64], opts ...StepperOption) ui.Element {
	if value == nil {
		panic("antmobile.Stepper: value signal must not be nil")
	}
	cfg := stepperConfig{step: 1}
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

	normalize := func(v float64) float64 {
		if v < cfg.min {
			v = cfg.min
		}
		if cfg.hasMax && v > cfg.max {
			v = cfg.max
		}
		if cfg.step > 0 {
			// 极端的有限值（如 1e308、step 1e-300）在按 step 取整的中间
			// 运算里可能溢出成 ±Inf：此时保留已钳制好的有限 v，不能把
			// 非有限值写进受控信号。正常的有限结果仍照旧 round。
			snapped := cfg.min + math.Round((v-cfg.min)/cfg.step)*cfg.step
			snapped = math.Round(snapped*1e6) / 1e6
			if !math.IsNaN(snapped) && !math.IsInf(snapped, 0) {
				v = snapped
			}
			if cfg.hasMax && v > cfg.max {
				v = cfg.max
			}
		}
		return v
	}
	commit := func(v float64) {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return
		}
		v = normalize(v)
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return
		}
		if v == value.Peek() {
			return
		}
		value.Set(v)
		if cfg.onChange != nil {
			cfg.onChange()
		}
	}

	focused := false
	text := ui.NewSignal(formatStepper(value.Peek()))
	ui.Watch(value.Get, func(v, _ float64) {
		if !focused {
			text.Set(formatStepper(v))
		}
	})

	const (
		inputW  = float32(44)
		buttonW = stepperHeight
		rootW   = inputW + 2*buttonW // 100
	)
	root := ui.Row().Style(
		s.Width(rootW), s.Height(stepperHeight),
		s.AlignSelf(s.Start),
		s.Shrink(0),
		s.Align(s.Center),
		s.Position(s.Relative),
		s.Radius(dip2),
		s.Overflow(s.Clip),
	)
	root.Children(func() {
		stepBtn := func(down bool) ui.Element {
			btn := ui.ButtonBase().Style(
				s.Width(buttonW), s.Height(stepperHeight),
				s.Shrink(0),
				s.BorderWidth(0),
				s.Radius(0),
				s.Background(tok.FillContent),
				s.Align(s.Center), s.Justify(s.Center),
			)
			if !cfg.disabled {
				btn.Style(s.Pressed(s.Background(darken(tok.FillContent, 0.08))))
			}
			if down {
				btn.Label(loc().StepDown)
			} else {
				btn.Label(loc().StepUp)
			}
			btn.Children(func() {
				ui.Dynamic(func() {
					v := value.Get()
					off := cfg.disabled ||
						(down && v <= cfg.min) ||
						(!down && cfg.hasMax && v >= cfg.max)
					color := tok.Primary
					if off {
						color = tok.Weak
					}
					svg := IconAddOutline
					if down {
						svg = IconMinusOutline
					}
					Icon(svg, IconColor(color), IconSizeDIP(tok.FontSize7))
				})
			})
			// 边界与整组禁用都暴露 disabled 语义（不可聚焦 / 点击），并且不
			// 进入 ButtonBase 默认的整块淡化（只有图标变灰，与 antd 一致）。
			btn.Disabled(func() bool {
				v := value.Get()
				return cfg.disabled ||
					(down && v <= cfg.min) ||
					(!down && cfg.hasMax && v >= cfg.max)
			}).DimDisabled(false)
			btn.OnClick(func() {
				v := value.Peek()
				if down {
					if v <= cfg.min {
						return
					}
					commit(v - cfg.step)
				} else {
					if cfg.hasMax && v >= cfg.max {
						return
					}
					commit(v + cfg.step)
				}
				// 输入框聚焦时 Watch 不覆盖用户输入；按钮步进后主动同步展示文本。
				text.Set(formatStepper(value.Peek()))
			})
			return btn
		}
		stepBtn(true)
		middle := ui.Row().Style(
			s.Grow(1), s.Shrink(1),
			s.Height(stepperHeight),
			s.MinWidth(0),
			s.BorderWidth(0, 2, 0, 2),
			s.BorderColor(s.Transparent),
		)
		middle.Children(func() {
			field := ui.TextInput(text).Style(
				s.Grow(1), s.Shrink(1),
				s.MinWidth(0),
				s.Height(stepperHeight),
				s.MinHeight(stepperHeight),
				s.Padding(0),
				s.BorderWidth(0),
				s.Radius(0),
				s.Background(tok.FillContent),
				s.FontSize(tok.FontSizeMain),
				s.TextColor(tok.Text),
				s.TextAlign(s.Center),
			)
			field.Role(ui.RoleTextField)
			if cfg.label != "" {
				field.Label(cfg.label)
			}
			field.OnFocus(func(in bool) {
				focused = in
				if !in {
					// 失焦后回写格式化文本（antd stepper 同）。
					text.Set(formatStepper(value.Peek()))
				}
			})
			field.OnChange(func() {
				raw := strings.TrimSpace(text.Get())
				if raw == "" {
					return
				}
				f, err := strconv.ParseFloat(raw, 64)
				if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
					return
				}
				commit(f)
			})
			// 键盘步进：上 / 下方向键按 step 调整，Home / End 跳到范围边界
			// （与数字输入框的常见 a11y 习惯一致，并遵守 min / max 钳制）。
			field.OnKey(func(k ui.KeyEvent) bool {
				// 带修饰键的 Home/End/↑/↓ 是文本编辑快捷键（Shift 选择、
				// Ctrl/Alt 移动光标等），不能被步进器劫持。
				if cfg.disabled || k.Mods != 0 {
					return false
				}
				apply := func(v float64) {
					commit(v)
					text.Set(formatStepper(value.Peek()))
				}
				switch k.Key {
				case ui.KeyUp:
					apply(value.Peek() + cfg.step)
					return true
				case ui.KeyDown:
					apply(value.Peek() - cfg.step)
					return true
				case ui.KeyHome:
					apply(cfg.min)
					return true
				case ui.KeyEnd:
					if cfg.hasMax {
						apply(cfg.max)
						return true
					}
				}
				return false
			})
			if cfg.disabled {
				field.Disabled(true).DimDisabled(false)
				field.Style(s.Opacity(0.4))
			}
		})
		stepBtn(false)
	})
	// 朗读名绑在内部 textfield 上（而非只挂在外层 Row），读屏聚焦输入框时
	// 才能读出「购买数量」这类标签；外层 Row 无 role，不需要重复命名。
	return root
}

// formatStepper 把步进器数值格式化为展示文本（整数省略小数位）。
func formatStepper(v float64) string {
	if v == math.Trunc(v) {
		if v >= math.MinInt64 && v < math.MaxInt64 {
			return strconv.FormatInt(int64(v), 10)
		}
		// 超出 int64 的整数不能转换（会回绕成负数），用紧凑的指数形式。
		return strconv.FormatFloat(v, 'g', -1, 64)
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}
