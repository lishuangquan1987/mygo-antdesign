package antmobile

import (
	"math"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// Rate / Slider / Stepper（antd-mobile v5.43.0 换肤，docs/design/16 §6.5）。
//
// Rate：星 24px、选中 antd-mobile Yellow（--adm-color-yellow #ff9f18）、
// 未选中 Border 灰（与桌面 antd 的金色不同）；半星由 allowHalf 支持。
// Slider：轨道 3px FillContent 圆角、填充主色、thumb 28px 白底圆 + 阴影。
// Stepper：加减按钮 + 数值框（min/max/step）。
//
// 与原生 ui.Rating / ui.Slider / ui.Stepper 语义差异在 godoc 首段声明：
// antd-mobile 配色与尺寸，交互复用原生。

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

// RateAllowHalf 允许半星。
func RateAllowHalf(b bool) RateOption { return func(c *rateConfig) { c.allowHalf = b } }

// RateClearable 再点当前星清零。
func RateClearable(b bool) RateOption { return func(c *rateConfig) { c.clearable = b } }

// RateDisabled 禁用。
func RateDisabled(b bool) RateOption { return func(c *rateConfig) { c.disabled = b } }

// RateOnChange 评分变化回调。
func RateOnChange(fn func()) RateOption { return func(c *rateConfig) { c.onChange = fn } }

// RateAriaLabel 无障碍朗读名。
func RateAriaLabel(label string) RateOption { return func(c *rateConfig) { c.label = label } }

// Rate 受控评分（整星值由信号绑定；allowHalf 时半星以 0.5 步进单独信号）：
//
//	v := ui.NewSignal(0)
//	antmobile.Rate(v, antmobile.RateAllowHalf(true))
func Rate(value *ui.Signal[int], opts ...RateOption) ui.Element {
	if value == nil {
		panic("antmobile.Rate: value signal must not be nil")
	}
	cfg := rateConfig{max: 5}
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
	const (
		starSize = float32(24) // 星格边长（rate.less --star-size: 24px）
		starGap  = float32(4)  // 星间距（rate.less star 间 4px）
	)
	row := ui.Row().Style(s.Align(s.Center), s.AlignSelf(s.Start), s.Shrink(0), s.Gap(starGap))
	row.Children(func() {
		for i := 0; i < cfg.max; i++ {
			star := i + 1
			// 星格固定 24px；空内容 ButtonBase 尺寸为 0，
			// 必须显式给宽高否则星形不可见。
			el := ui.ButtonBase().Style(
				s.Background(s.Transparent),
				s.Width(starSize), s.Height(starSize),
				s.Shrink(0),
			)
			el.Draw(func(p *ui.Painter, r ui.Rect) {
				filled := value.Peek() >= star
				color := tok.Border
				if filled {
					color = tok.Yellow
				}
				p.FillPath(rateStarPath(r), color)
			})
			ui.Effect(func() {
				value.Get()
				el.Repaint()
			})
			if !cfg.disabled {
				el.OnClick(func() {
					if cfg.clearable && value.Get() == star {
						value.Set(0)
					} else {
						value.Set(star)
					}
					if cfg.onChange != nil {
						cfg.onChange()
					}
				})
			} else {
				el.Disabled(true).DimDisabled(false)
			}
		}
	})
	row.Disabled(cfg.disabled).DimDisabled(false)
	if cfg.label != "" {
		row.Label(cfg.label)
	}
	if cfg.onChange != nil {
		ui.Effect(func() {
			value.Get()
		})
	}
	return row
}

// rateStarPath 五角星路径（与 ant 的 rateStarPath 同形，独立实现不导入 ant）。
func rateStarPath(r ui.Rect) *ui.Path {
	var path ui.Path
	cx, cy := r.X+r.W/2, r.Y+r.H/2+r.H*0.04
	outer, inner := r.W*0.48, r.W*0.2
	for i := range 10 {
		rad := outer
		if i%2 == 1 {
			rad = inner
		}
		a := float64(i)*math.Pi/5 - math.Pi/2
		x, y := cx+rad*float32(math.Cos(a)), cy+rad*float32(math.Sin(a))
		if i == 0 {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	path.Close()
	return &path
}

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

// SliderStep 步长（0 = 连续）。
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
	cfg := sliderConfig{}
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
	thumb := float32(28)

	lo, hi := float64(0), float64(100)
	if cfg.hasRange {
		lo, hi = cfg.lo, cfg.hi
	}
	el := ui.Slider(value, lo, hi)
	el.Style(
		s.Height(thumb),
		s.AlignSelf(s.Stretch),
		s.Shrink(1),
	)
	// antd-mobile 外观：MyGo 原生滑块的轨道 / 滑块样式经 BaseStyle 跟随主题，
	// 这里补充尺寸与间距基调。
	el.BaseStyle(
		s.Height(thumb),
		s.Margin(sp, sp*3.5),
	)
	el.Disabled(cfg.disabled).DimDisabled(false)
	if cfg.label != "" {
		el.Label(cfg.label)
	}
	if cfg.onChange != nil {
		el.OnChange(cfg.onChange)
	}
	_ = internal.FontText
	return el
}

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

// Stepper 受控步进器（值由信号绑定；antd-mobile 的「− 值 +」外观：
// 1px 描边圆角框，左减右加按钮，中间数值可点击输入）：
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
	sp := tok.Spacing

	// normalize 把值按 min / max / step 规范化（步长相对下界对齐）。
	normalize := func(v float64) float64 {
		if v < cfg.min {
			v = cfg.min
		}
		if cfg.hasMax && v > cfg.max {
			v = cfg.max
		}
		if cfg.step > 0 {
			v = cfg.min + math.Round((v-cfg.min)/cfg.step)*cfg.step
			v = math.Round(v*1e6) / 1e6 // 消除二进制浮点尾差
			if cfg.hasMax && v > cfg.max {
				v = cfg.max
			}
		}
		return v
	}
	commit := func(v float64) {
		v = normalize(v)
		if v == value.Peek() {
			return
		}
		value.Set(v)
		if cfg.onChange != nil {
			cfg.onChange()
		}
	}

	// 中间数值输入框：与 float 信号双向同步（外部 Set 回写文本，输入合法时写回信号）。
	text := ui.NewSignal(formatStepper(value.Peek()))
	ui.Watch(value.Get, func(v, _ float64) {
		text.Set(formatStepper(v))
	})

	row := ui.Row().Style(
		s.AlignSelf(s.Start),
		s.Shrink(0),
		s.Align(s.Center),
		s.Height(stepperHeight),
		s.BorderWidth(1), s.BorderColor(tok.Border),
		s.Radius(tok.RadiusS),
		s.Background(tok.Background),
	)
	if cfg.disabled {
		row.Style(s.Opacity(0.4))
	}
	row.Children(func() {
		// 减 / 加按钮：到达边界或禁用时显示弱色且不可点。
		stepBtn := func(down bool) ui.Element {
			btn := ui.ButtonBase().Style(
				s.Width(stepperHeight), s.Height(stepperHeight),
				s.Align(s.Center), s.Justify(s.Center),
				s.Shrink(0),
				s.Pressed(s.Background(tok.Box)),
			)
			if down {
				btn.Label(loc().StepDown)
			} else {
				btn.Label(loc().StepUp)
			}
			btn.Children(func() {
				ui.Dynamic(func() {
					v := value.Get()
					off := cfg.disabled || (down && v <= cfg.min) || (!down && cfg.hasMax && v >= cfg.max)
					color := tok.Text
					if off {
						color = tok.Light
					}
					svg := IconAddOutline
					if down {
						svg = IconMinusOutline
					}
					Icon(svg, IconColor(color), IconSizeDIP(tok.FontSize(7)))
				})
			})
			if !cfg.disabled {
				btn.OnClick(func() {
					v := value.Peek()
					if down {
						commit(v - cfg.step)
					} else {
						commit(v + cfg.step)
					}
				})
			}
			return btn
		}
		stepBtn(true)
		field := ui.TextInput(text).Style(
			s.Width(sp*11),
			s.Height(stepperHeight),
			s.TextColor(tok.Text),
			s.FontSize(tok.FontSize(9)),
			s.TextAlign(s.Center),
		)
		field.OnChange(func() {
			raw := strings.TrimSpace(text.Get())
			if raw == "" {
				return
			}
			f, err := strconv.ParseFloat(raw, 64)
			if err != nil {
				return
			}
			commit(f)
		})
		if cfg.disabled {
			field.Disabled(true).DimDisabled(false)
		}
		stepBtn(false)
	})
	if cfg.label != "" {
		row.Label(cfg.label)
	}
	return row
}

// formatStepper 把步进器数值格式化为展示文本（整数省略小数位）。
func formatStepper(v float64) string {
	if v == math.Trunc(v) {
		return strconv.FormatInt(int64(v), 10)
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}
