package widgets

import (
	"sort"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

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

// RangeSliderDouble 范围滑动条（antd Slider range）。区间与步长走
// NumberRange / NumberStep。
func RangeSliderDouble(c *ui.Context, low, high *float64, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		o(cfg)
	}
	lo, hi, step := cfg.numberBounds()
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
