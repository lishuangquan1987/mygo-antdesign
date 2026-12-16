package ant

import (
	"math"
	"sort"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// Slider 滑动条（antd Slider）。宽度默认随父容器，可用返回值链式
// .FillWidth() / .Width() 调整。取值区间默认 0–100（antd 的 min / max
// 默认值），需要别的区间用共享选项 NumberRange(lo, hi)：
//
//	ant.Slider(c, &volume, ant.OnChange(app.setVolume)).FillWidth()
//	ant.Slider(c, &level, ant.NumberRange(0, 3), ant.SliderMarks(map[float64]string{…}))
//
// 共享选项中 Disabled / OnChange / AriaLabel / NumberRange / NumberStep 生效
// （专属选项 SliderMarks）；Size / Loading / Placeholder / AllowClear /
// Invalid / OnClick 不生效。
func Slider(value *float64, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	lo, hi := cfg.lo, cfg.hi
	if !cfg.numRange {
		lo, hi = 0, 100
	}
	el := antSlider(value, lo, hi, cfg)
	// 刻度激活判定：手柄已到（含）的刻度为已激活。
	cfg.markActive = func(k float64) bool { return k <= *value }
	if len(cfg.marks) == 0 {
		return el
	}
	// 刻度行（antd Slider marks）：滑轨下方按取值比例排布标注。
	return sliderWithMarks(el, cfg, lo, hi, cfg.markActive)
}

// antSlider 自绘 antd Slider（6.7.2 slider/style）：4px 轨道 colorFillTertiary、
// 已填充段 colorPrimaryBorder、10px 白底手柄 + 2px colorPrimaryBorder 描边；
// 悬停手柄放大到 12px、描边 3px；按下描边 colorPrimary 并外扩 20% 光环。
func antSlider(value *float64, lo, hi float64, cfg *controlConfig) ui.Element {
	c := ui.Current()
	t := c.Theme()
	thumb := t.Space(2.5)
	rail := t.Space(1)
	// TODO(mygo 1.0): .Height(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .MinWidth(t.Space(20)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .PaddingX(thumb / 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	el := ui.SliderBase(value, lo, hi).
		Style(s.Height(t.Space(5)), s.MinWidth(t.Space(20)), s.Padding(0, thumb/2, 0, thumb/2)).
		FocusRing(false)
	// 禁用与 OnChange 统一走 applyControl（SliderBase 的 Changed 由它转回调）。
	applyControl(el, cfg)
	// NumberStep：取值吸附到步长网格（antd step；相对区间下限的整数倍），由框架
	// 在输入阶段吸附，回调读到的是吸附后的值。不传时连续取值。
	if cfg.step > 0 {
		el.Step(cfg.step)
	}
	if cfg.disabled {
		// 关闭 MyGo 的 50% 自动淡出：禁用配色已在 Draw 里按 antd token 显式
		// 绘制（FillDisabled 轨道 / 0.25 手柄环），再叠淡出会比 antd 淡一档。
		el.DimDisabled(false)
	}
	// AriaLabel：显式朗读名（此前被静默忽略，矩阵却标为支持）。
	if cfg.label != "" {
		el.Label(cfg.label)
	}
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
		railBg := internal.FillTertiary(t)
		fill := BorderColor(t, s.Palette.Accent)
		ring, ringW, size := BorderColor(t, s.Palette.Accent), float32(2), thumb
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if el.Hovered() && !cfg.disabled {
			// 悬停：轨道 / 手柄描边取 colorPrimaryBorderHover，手柄放大到 12px、描边 3px。
			fill = HoverLightColor(t, s.Palette.Accent)
			ring, ringW, size = HoverLightColor(t, s.Palette.Accent), 3, t.Space(3)
			// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
			if el.Pressed() {
				// 按下：描边 colorPrimary + 20% 光环。
				ring = s.Palette.Accent
				p.Fill(ui.Rect{X: r.X + (r.W-thumb)*frac - thumb/2 - 2, Y: r.Y + r.H/2 - thumb/2 - 2, W: thumb + 4, H: thumb + 4},
					s.Palette.Accent.Alpha(0.2), (thumb+4)/2)
			}
		}
		if cfg.disabled {
			railBg = internal.FillDisabled(t)
			fill = internal.FillDisabled(t)
			ring = t.Surface.Mix(internal.Ink(t), 0.25)
			size = thumb
		}
		cy := r.Y + r.H/2
		start := r.X + thumb/2
		x := start + (r.W-thumb)*frac
		p.Fill(ui.Rect{X: start, Y: cy - rail/2, W: r.W - thumb, H: rail}, railBg, rail/2)
		if x > start {
			p.Fill(ui.Rect{X: start, Y: cy - rail/2, W: x - start, H: rail}, fill, rail/2)
		}
		if len(cfg.marks) > 0 {
			sliderMarkDots(p, t, cfg, lo, hi, start, r.W-thumb, cy, func(f float32) bool { return f <= frac })
		}
		k := ui.Rect{X: x - size/2, Y: cy - size/2, W: size, H: size}
		p.Fill(k, s.Palette.Surface, size/2)
		p.Border(k, ring, ringW, size/2)
	})
	return el
}

// sliderWithMarks 在滑轨下方拼一行刻度标注：标注按取值比例定位（antd Slider
// marks 的 left: percent%），第 k 个标注落在 (k-lo)/(hi-lo) 处——用按取值差
// 分配伸缩量的间隔块实现，标注本身不伸缩。
func sliderWithMarks(el ui.Element, cfg *controlConfig, lo, hi float64, active func(k float64) bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)))
	col.Children(func() {
		// TODO(mygo 1.0): .FillWidth is an attribute now: put s.Width(s.Fill) in the element's Style, given a signal or a function of the state
		el.FillWidth()
		keys := make([]float64, 0, len(cfg.marks))
		for k := range cfg.marks {
			keys = append(keys, k)
		}
		sort.Float64s(keys)
		span := hi - lo
		if span <= 0 {
			span = 1
		}
		row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center))
		row.Children(func() {
			// 间隔块：权重 = 相邻刻度的取值差；末尾再补一块，使最后一个标注
			// 之前的伸缩量只由它前面的间隔决定。
			gap := func(from, to float64) {
				if w := (to - from) / span; w > 0 {
					// TODO(mygo 1.0): .Grow(float32(w)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Grow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Style(s.Grow(float32(w)))
				}
			}
			prev := lo
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for _, k := range keys {
				gap(prev, k)
				prev = k
				// TODO(mygo 1.0): .TextColor(markColor(k, t, active)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(cfg.marks[k]).
					Style(s.TextColor(markColor(k, t, active)), s.FontSize(t.FontSize), s.SingleLine(true), s.NoShrink(true)) // antd 刻度文字 14px（colorTextDescription；已激活为正文色）

			}
			gap(prev, hi)
		})
	})
	return col
}

// markColor 刻度文字颜色：antd 为 colorTextDescription，已激活为 colorText。
func markColor(k float64, t *ui.Theme, active func(float64) bool) s.Color {
	if active != nil && active(k) {
		return t.Text
	}
	return internal.TextTertiary(t)
}

// sliderMarkDots 在轨道上每个刻度处画 antd 的刻度圆点（.ant-slider-dot）：
// 8px、容器色填充 + 2px colorBorderSecondary 描边，与 4px 轨道垂直居中；
// 已激活（active 返回 true）的圆点描边为 colorPrimaryBorder。须在画手柄之前
// 调用，手柄经过刻度时盖在圆点上。start / width 为轨道（扣掉手柄宽度后）
// 的起点与长度。
func sliderMarkDots(p *ui.Painter, t *ui.Theme, cfg *controlConfig, lo, hi float64, start, width, cy float32, active func(f float32) bool) {
	span := hi - lo
	if span <= 0 {
		span = 1
	}
	d := t.Space(2)
	idle, live := internal.BorderSecondary(t), BorderColor(t, t.Accent)
	if cfg.disabled {
		idle, live = internal.FillDisabled(t), internal.FillDisabled(t)
	}
	for k := range cfg.marks {
		f := float32((k - lo) / span)
		if f < 0 || f > 1 {
			continue
		}
		x := start + width*f
		dot := ui.Rect{X: x - d/2, Y: cy - d/2, W: d, H: d}
		p.Fill(dot, t.Surface, d/2)
		ring := idle
		if active(f) {
			ring = live
		}
		p.Border(dot, ring, 2, d/2)
	}
}

// RangeSlider 范围滑动条（antd Slider range）。区间与步长走 NumberRange /
// NumberStep——与原生 ui.RangeSlider(c, low, high, lo, hi, step) 的位置参数不同，
// 可选的区间与步长按公约降为 Option。拖拽由 MyGo 的 RangeSlider 提供（命中区域不变），
// 外观由 DrawOver 按 antd 重绘：先用容器色盖住原生轨道 / 手柄，再画 4px 轨道、
// 浅蓝已选段与两个 10px 白底 + colorPrimaryBorder 描边的手柄；SliderMarks 与
// Slider 一样在轨道下方按取值比例排布刻度。
//
//	ant.RangeSlider(c, &lo, &hi, ant.NumberRange(0, 100), ant.NumberStep(10), ant.SliderMarks(map[float64]string{0: "0", 100: "100"}))
//
// 共享选项中 Disabled / OnChange / AriaLabel 生效（专属选项 NumberRange /
// NumberStep / SliderMarks）；Size / Loading / Placeholder / AllowClear /
// Invalid / OnClick 不生效。
func RangeSlider(low, high *float64, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	lo, hi, step := cfg.numberBounds()
	el := ui.RangeSlider(low, high, lo, hi, step)
	applyControl(el, cfg)
	if cfg.disabled {
		// 同 Slider：禁用配色已显式绘制，关闭自动淡出。
		el.DimDisabled(false)
	}
	if cfg.label != "" {
		el.Label(cfg.label)
	}
	t := c.Theme()
	el = rangeSliderTrack(el, cfg, t, low, high, lo, hi)
	// 刻度激活判定：落在当前区间内的刻度为已激活。
	cfg.markActive = func(k float64) bool { return k >= *low && k <= *high }
	if len(cfg.marks) == 0 {
		return el
	}
	// 刻度行（antd Slider marks）：与 Slider 相同，滑轨下方按取值比例排布标注。
	return sliderWithMarks(el, cfg, lo, hi, cfg.markActive)
}

// rangeSliderTrack 用 DrawOver 按 antd 重绘原生范围滑块的外观。
func rangeSliderTrack(el ui.Element, cfg *controlConfig, t *ui.Theme, low, high *float64, lo, hi float64) ui.Element {
	thumb := t.Space(2.5)
	rail := t.Space(1)
	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		// 盖住原生绘制（轨道 / 手柄 / 刻度）。
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}, t.Surface, 0)
		span := hi - lo
		if span <= 0 {
			span = 1
		}
		frac := func(v float64) float32 {
			f := float32((v - lo) / span)
			if f < 0 {
				f = 0
			}
			if f > 1 {
				f = 1
			}
			return f
		}
		cy := r.Y + r.H/2
		start, width := r.X+thumb/2, r.W-thumb
		x0, x1 := start+width*frac(*low), start+width*frac(*high)
		railBg, fill, ring := internal.FillTertiary(t), BorderColor(t, t.Accent), BorderColor(t, t.Accent)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if cfg.disabled {
			railBg, fill, ring = internal.FillDisabled(t), internal.FillDisabled(t), t.Surface.Mix(internal.Ink(t), 0.25)
		} else if el.Hovered() {
			fill, ring = HoverLightColor(t, t.Accent), HoverLightColor(t, t.Accent)
		}
		p.Fill(ui.Rect{X: start, Y: cy - rail/2, W: width, H: rail}, railBg, rail/2)
		if x1 > x0 {
			p.Fill(ui.Rect{X: x0, Y: cy - rail/2, W: x1 - x0, H: rail}, fill, rail/2)
		}
		if len(cfg.marks) > 0 {
			sliderMarkDots(p, t, cfg, lo, hi, start, width, cy, func(f float32) bool {
				return f >= frac(*low) && f <= frac(*high)
			})
		}
		for _, x := range []float32{x0, x1} {
			k := ui.Rect{X: x - thumb/2, Y: cy - thumb/2, W: thumb, H: thumb}
			p.Fill(k, t.Surface, thumb/2)
			p.Border(k, ring, 2, thumb/2)
		}
	})
	return el
}

// RatingMax 评分的满分（星标个数，antd Rate 的 count）；不传时为 5。
func RatingMax(max int) ControlOption {
	return func(c *controlConfig) { c.ratingMax = max }
}

// Rating 评分（antd Rate）：20px 五角星，选中为 yellow-6 实心，未选中为浅灰描边；
// 悬停预览并放大 1.1；再次点击当前分值清零。满分默认 5（antd count 默认值），
// 用 RatingMax(n) 调整：
//
//	ant.Rating(c, &score, ant.OnChange(app.submit))
//	ant.Rating(c, &score, ant.RatingMax(10))
//
// 共享选项中 Disabled / OnChange / AriaLabel 生效；Size 暂不支持（antd Rate
// 无尺寸档，星标固定 20px）。
func Rating(value *int, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	max := cfg.ratingMax
	if max <= 0 {
		max = 5
	}
	t := c.Theme()
	size := t.Space(5) // antd starSize = controlHeight × 0.625 = 20
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2))).Role(ui.RoleSlider)
	if cfg.label != "" {
		row.Label(cfg.label)
	} else {
		row.Label(loc().RatingLabel)
	}
	// 悬停预览到第几颗（-1 为无）。
	hover := -1
	row.Children(func() {
		for i := 0; i < max; i++ {
			// TODO(mygo 1.0): .Size(size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			star := ui.ButtonBase().Style(s.Width(size), s.Height(size), s.Align(s.Center), s.Justify(s.Center))
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if cfg.disabled {
				// antd Rate 禁用只禁交互（实星仍是 yellow-6）；星级的 flagDisabled
				// 会触发 MyGo 的 50% 自动淡出、把实星整体洗淡（与注释宣称的
				// 「不整体淡出」相反），这里关掉（外层 row 的处理救不到星层）。
				star.Disabled(true).DimDisabled(false)
			} else if star.Hovered() {
				hover = i
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				star.Scale(1.1, 1.1)
			}
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if star.Clicked() && !cfg.disabled {
				if *value == i+1 {
					*value = 0
				} else {
					*value = i + 1
				}
				if cfg.onChg != nil {
					cfg.onChg()
				}
			}
			star.Draw(func(p *ui.Painter, r ui.Rect) {
				filled, color := i < *value, antdYellow
				if hover >= 0 {
					filled, color = i <= hover, antdYellow
				}
				if cfg.disabled {
					// antd Rate 禁用只禁交互：实星仍是 yellow-6、空星 colorFillContent，
					// 评分值保持可辨识。
					filled = i < *value
				}
				path := rateStarPath(r)
				if filled {
					p.FillPath(path, color)
				} else {
					p.FillPath(path, internal.FillSecondary(t)) // antd 未选中星：colorFillContent 实心
				}
			})
		}
	})
	if cfg.disabled {
		// antd Rate 禁用不整体淡出（保留 yellow-6 实星），只禁止交互。
		row.Disabled(true).DimDisabled(false)
	}
	return row
}

// rateStarPath 返回 r 内的五角星路径（与 MyGo ui.Rating 同形）。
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
