package ant

import (
	"math"
	"sort"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// Slider 滑动条（antd Slider）。宽度默认随父容器，可用返回值链式
// .Style(s.Width(…)) 调整。取值区间默认 0–100（antd 的 min / max
// 默认值），需要别的区间用共享选项 NumberRange(lo, hi)：
//
//	ant.Slider(volume, ant.OnChange(app.setVolume))
//	ant.Slider(level, ant.NumberRange(0, 3), ant.SliderMarks(map[float64]string{…}))
//
// 状态绑定为 *ui.Signal[float64]（与原生 ui.Slider(value, lo, hi) 一致）。
// 共享选项中 Disabled / OnChange / AriaLabel / NumberRange / NumberStep 生效
// （专属选项 SliderMarks）；Size / Loading / Placeholder / AllowClear /
// Invalid / OnClick 不生效。OnChange 只在用户拖动 / 按键改值时触发。
func Slider(value *ui.Signal[float64], opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	// 默认区间 0–100 与 RangeSlider 共用 numberBounds（单一真源）；step 为 0
	// 表示连续取值（不吸附步长网格），由 antSlider 区分。
	lo, hi, _ := cfg.numberBounds()
	build := func() ui.Element { return antSlider(value, lo, hi, cfg) }
	if len(cfg.marks) == 0 {
		return build()
	}
	// 刻度激活判定：手柄已到（含）的刻度为已激活（在绑定中读取信号）。
	cfg.markActive = func(k float64) bool { return k <= value.Get() }
	return sliderWithMarks(build, cfg, lo, hi, cfg.markActive)
}

// antSlider 自绘 antd Slider（6.7.2 slider/style）：4px 轨道 colorFillTertiary、
// 已填充段 colorPrimaryBorder、10px 白底手柄 + 2px colorPrimaryBorder 描边；
// 滑轨 hover 只提亮 rail/track/dot（rail → colorFillSecondary、track →
// colorPrimaryBorderHover）；手柄 hover / 按下 / 键盘聚焦才放大到 12px、
// 2.5px colorPrimary 描边 + 外圈 6px 的 20% 主色光环（handleActiveOutlineColor）。
func antSlider(value *ui.Signal[float64], lo, hi float64, cfg *controlConfig) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	thumb := t.Space(2.5)
	rail := t.Space(1)
	hover := ui.NewSignal(false)
	press := ui.NewSignal(false)
	focus := ui.NewSignal(false)
	// ptr 是指针在元素框内的 x（-1 = 不在元素上）。antd 只有手柄自己的
	// :hover 放大手柄；滑轨 hover 只提亮 rail / track / 未激活 dot。
	ptr := ui.NewSignal(float32(-1))
	var so ui.SliderOptions
	if cfg.step > 0 {
		so.Step = cfg.step
	}
	el := ui.SliderBase(value, lo, hi, so).Style(
		s.Width(s.Fill), s.Height(t.Space(5)), s.MinWidth(t.Space(20)),
		s.Padding(0, thumb/2, 0, thumb/2),
	).FocusRing(false)
	// 禁用与 OnChange 统一走 applyControl（SliderBase 的改值经 setByUser 触发 OnChange）。
	applyControl(el, cfg)
	if cfg.disabled {
		// 关闭 MyGo 的 50% 自动淡出：禁用配色已在 Draw 里按 antd token 显式
		// 绘制（FillDisabled 轨道 / 0.25 手柄环），再叠淡出会比 antd 淡一档。
		el.DimDisabled(false)
	}
	if cfg.label != "" {
		el.Label(cfg.label)
	}
	// 悬停 / 按下 / 焦点只驱动自绘外观：用信号更新，Draw 以 Peek 读取，
	// Effect 在值或交互态变化时请求重绘。FocusRing(false) 关掉了 MyGo 的整条
	// 轨道焦点环：antd 的焦点长在手柄上（12px 手柄 + 主色描边 + 20% 外圈光环），
	// 由 Draw 按 focus 信号绘制（Tab 聚焦可见，替代原先完全无变化的焦点态）。
	if !cfg.disabled {
		el.OnHover(func(in bool) {
			hover.Set(in)
			if !in {
				ptr.Set(-1)
			}
		})
		el.OnPress(func(down bool) { press.Set(down) })
		el.OnFocus(func(in bool) { focus.Set(in) })
		el.OnPointerMove(func(x, y float32) { ptr.Set(x) })
	}
	if cfg.onChg != nil {
		el.OnChange(cfg.onChg)
	}
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		frac := float32(0)
		if hi > lo {
			frac = float32((value.Peek() - lo) / (hi - lo))
		}
		if frac < 0 {
			frac = 0
		}
		if frac > 1 {
			frac = 1
		}
		cy := r.Y + r.H/2
		start := r.X + thumb/2
		x := start + (r.W-thumb)*frac

		railBg := internal.FillTertiary(t)
		fill := BorderColor(t, s.Palette.Accent)
		ring, ringW, size := BorderColor(t, s.Palette.Accent), float32(2), thumb
		hovered := !cfg.disabled && hover.Peek()
		// 指针是否落在当前手柄的命中区里（指针 x 相对元素框；手柄中心相对框
		// 为 thumb/2 + (W-thumb)·frac）。命中区比可见手柄略宽，贴近 antd
		// handle ::before 的扩展选区。
		onHandle := false
		if hovered && ptr.Peek() >= 0 {
			d := ptr.Peek() - (thumb/2 + (r.W-thumb)*frac)
			if d < 0 {
				d = -d
			}
			onHandle = d <= thumb/2+2
		}
		// antd .ant-slider:hover：rail → colorFillSecondary、track → colorPrimaryBorderHover、
		// 未激活 dot 描边 → colorFillContentHover；手柄只换成 2px hover 色描边，不放大。
		if hovered {
			railBg = internal.FillSecondary(t)
			fill = HoverLightColor(t, s.Palette.Accent)
			ring = HoverLightColor(t, s.Palette.Accent)
		}
		// antd .ant-slider-handle:hover / :active / :focus：12px、2.5px 主色描边、
		// 外圈 6px 的 20% 主色光环（slider/style/index.js 的 handle 段，
		// prepareComponentToken 的 handleSizeHover / handleLineWidthHover /
		// handleActiveOutlineColor）。键盘 Tab 聚焦手柄也走这一态。
		active := !cfg.disabled && (onHandle || press.Peek() || focus.Peek())
		if active {
			size = t.Space(3)
			ring, ringW = s.Palette.Accent, 2.5
		}
		if cfg.disabled {
			railBg = internal.FillDisabled(t)
			fill = internal.FillDisabled(t)
			ring = t.Surface.Mix(internal.Ink(t), 0.25)
			size = thumb
		}
		p.Fill(ui.Rect{X: start, Y: cy - rail/2, W: r.W - thumb, H: rail}, railBg, rail/2)
		if x > start {
			p.Fill(ui.Rect{X: start, Y: cy - rail/2, W: x - start, H: rail}, fill, rail/2)
		}
		if len(cfg.marks) > 0 {
			sliderMarkDots(p, t, cfg, lo, hi, start, r.W-thumb, cy, func(f float32) bool { return f <= frac }, hovered)
		}
		if active {
			// antd handleActiveOutlineColor：6px、主色 20%；画在手柄白底之下。
			halo := size + 12
			p.Fill(ui.Rect{X: x - halo/2, Y: cy - halo/2, W: halo, H: halo}, s.Palette.Accent.Alpha(0.2), halo/2)
		}
		k := ui.Rect{X: x - size/2, Y: cy - size/2, W: size, H: size}
		p.Fill(k, s.Palette.Surface, size/2)
		p.Border(k, ring, ringW, size/2)
	})
	ui.Effect(func() {
		value.Get()
		hover.Get()
		press.Get()
		focus.Get()
		ptr.Get()
		el.Repaint()
	})
	return el
}

// sliderWithMarks 在滑轨下方拼一行刻度标注：build 创建滑轨本体（放进本列，
// 使其与标注在同一列布局），标注按取值比例定位（antd Slider marks 的
// left: percent% + translateX(-50%)，即刻度文字以刻度值为中心），第 k 个标注
// 落在 (k-lo)/(hi-lo) 处。active 在绑定中读取信号，决定刻度文字是否激活。
func sliderWithMarks(build func() ui.Element, cfg *controlConfig, lo, hi float64, active func(k float64) bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)))
	col.Children(func() {
		el := build()
		el.Style(s.Width(s.Fill))
		keys := make([]float64, 0, len(cfg.marks))
		for k := range cfg.marks {
			keys = append(keys, k)
		}
		sort.Float64s(keys)
		span := hi - lo
		if span <= 0 {
			span = 1
		}
		// 行宽与滑轨相同；InsetStart(percent) 以整行宽为基准（绝对定位的
		// 百分比相对 padding box，加内边距不会改变基准），而实际手柄/刻度点
		// 的轨道是 r.X+thumb/2 起、长 r.W-thumb。所以再补一个水平偏移
		// thumb/2 - thumb·frac 把“整行百分比坐标”校正到轨道坐标：
		// frac·W + thumb/2 - thumb·frac == thumb/2 + (W-thumb)·frac。
		// 再用 TranslatePercent(-50) 以标签自身宽度居中（同 antd
		// rc-slider Mark 的 translateX(-50%)）。之前用 Grow 权重间隔块左对齐
		// 标签，越靠右越偏离刻度点（R1 P2-01：高 ≈10px、极高 ≈12px）。
		// 行高取 MyGo 文本默认行高 1.32×fontSize（与原 Row 的自然高度一致），
		// 绝对定位的标签才不会把行高压没。
		thumb := t.Space(2.5)
		row := ui.Box().Style(s.Width(s.Fill), s.Height(t.FontSize*markLineHeight))
		row.Children(func() {
			for _, k := range keys {
				key := k
				pct := float32(0)
				if span > 0 {
					pct = float32((key - lo) / span * 100)
				}
				frac := float32(0)
				if span > 0 {
					frac = float32((key - lo) / span)
				}
				ui.Text(cfg.marks[key]).Style(
					s.Position(s.Absolute),
					s.InsetStart(s.Percent(pct)),
					s.TranslatePercent(-50, 0),
					s.Translate(thumb/2-thumb*frac, 0),
					s.TextColor(func() s.Color { return markColor(key, t, active) }),
					s.FontSize(t.FontSize), s.SingleLine(true), s.NoShrink(true), // antd 刻度文字 14px（colorTextDescription；已激活为正文色）
				)
			}
		})
	})
	return col
}

// markLineHeight 是 MyGo 文本的默认行高倍数（fontSize × 1.32，见 MyGo ui 的
// 文本绘制）；刻度行显式取同一高度，保持与原 Row 自然高度一致。
const markLineHeight = 1.32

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
func sliderMarkDots(p *ui.Painter, t *ui.Theme, cfg *controlConfig, lo, hi float64, start, width, cy float32, active func(f float32) bool, hovered bool) {
	span := hi - lo
	if span <= 0 {
		span = 1
	}
	d := t.Space(2)
	idle, live := internal.BorderSecondary(t), BorderColor(t, t.Accent)
	if cfg.disabled {
		idle, live = internal.FillDisabled(t), internal.FillDisabled(t)
	} else if hovered {
		// antd `.ant-slider:hover .ant-slider-dot { border-color: colorFillContentHover }`
		// （= colorFill，亮 0.15 / 暗 0.18）；已激活的 dot 仍回到 dotActiveBorderColor。
		idle = internal.Fill(t)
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
// NumberStep——与原生 ui.RangeSlider(low, high, lo, hi, step) 的位置参数不同，
// 可选的区间与步长按公约降为 Option；上下界绑定改为 *ui.Signal[float64]
// （原生 RangeSlider 即信号）。拖拽由 MyGo 的 RangeSlider 提供（命中区域不变），
// 外观由 DrawOver 按 antd 重绘：先用容器色盖住原生轨道 / 手柄，再画 4px 轨道、
// 浅蓝已选段与两个 10px 白底 + colorPrimaryBorder 描边的手柄；SliderMarks 与
// Slider 一样在轨道下方按取值比例排布刻度。
//
//	ant.RangeSlider(low, high, ant.NumberRange(0, 100), ant.NumberStep(10), ant.SliderMarks(map[float64]string{0: "0", 100: "100"}))
//
// 共享选项中 Disabled / OnChange / AriaLabel 生效（专属选项 NumberRange /
// NumberStep / SliderMarks）；Size / Loading / Placeholder / AllowClear /
// Invalid / OnClick 不生效。
func RangeSlider(low, high *ui.Signal[float64], opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	lo, hi, step := cfg.numberBounds()
	build := func() ui.Element {
		el := ui.RangeSlider(low, high, lo, hi, step)
		// 钉住原生布局高度：MyGo 的 baseStyle 高度随 Theme.Spacing 缩放（紧凑档
		// 28→21、20→15），而原生绘制几何是固定的；DrawOver 只覆盖根元素矩形，
		// 不钉住就会漏出原生刻度与手柄底部的月牙（R1 P1-01）。应用层 Style
		// 不随 Spacing 缩放，故显式给出原生实际使用的 20 / 28（标准档不变）。
		el.Style(s.Height(rangeSliderLayoutHeight(lo, hi, step)))
		applyControl(el, cfg)
		if cfg.disabled {
			// 同 Slider：禁用配色已显式绘制，关闭自动淡出。
			el.DimDisabled(false)
		}
		if cfg.label != "" {
			el.Label(cfg.label)
		}
		t := ui.Untrack(c.Theme)
		el = rangeSliderTrack(el, cfg, t, low, high, lo, hi)
		if cfg.onChg != nil {
			el.OnChange(cfg.onChg)
		}
		return el
	}
	if len(cfg.marks) == 0 {
		return build()
	}
	// 刻度激活判定：落在当前区间内的刻度为已激活（在绑定中读取信号）。
	cfg.markActive = func(k float64) bool { return k >= low.Get() && k <= high.Get() }
	return sliderWithMarks(build, cfg, lo, hi, cfg.markActive)
}

// rangeSliderLayoutHeight 返回原生 ui.RangeSlider 对同一区间 / 步长绘制时使用的
// 高度：无刻度 20、有刻度 28（规则同 MyGo ui.RangeSlider 的 tickCount：
// step > 0、hi > lo、刻度数不超过 61）。原生 knob（20×16）与刻度（y+22）是
// 固定像素，不随密度缩放。
func rangeSliderLayoutHeight(lo, hi, step float64) float32 {
	if step > 0 && hi > lo {
		if n := int(math.Floor((hi-lo)/step+1e-9)) + 1; n <= 61 {
			return 28
		}
	}
	return 20
}

// rangeSliderTrack 用 DrawOver 按 antd 重绘原生范围滑块的外观。
func rangeSliderTrack(el ui.Element, cfg *controlConfig, t *ui.Theme, low, high *ui.Signal[float64], lo, hi float64) ui.Element {
	thumb := t.Space(2.5)
	rail := t.Space(1)
	hover := ui.NewSignal(false)
	// ptr 为指针在元素框内的 x（-1 = 不在元素上）；用来只放大指针所在的那颗手柄。
	ptr := ui.NewSignal(float32(-1))
	if !cfg.disabled {
		el.OnHover(func(in bool) {
			hover.Set(in)
			if !in {
				ptr.Set(-1)
			}
		})
		el.OnPointerMove(func(x, y float32) { ptr.Set(x) })
	}
	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		// 原生两个 knob 各自可聚焦，但 MyGo 没有暴露“当前聚焦的是哪个 knob”；
		// FocusWithin 只知道焦点在范围滑块里。所以组内聚焦时两个手柄都显示 antd
		// 的焦点态（至少键盘焦点可见；无法像 antd 那样只点亮被聚焦的那颗）。
		within := !cfg.disabled && el.FocusWithin()
		if within {
			// 原生 knob 还带着 MyGo 的焦点环（ant 主题为 3px 宽 + 1px 外扩），
			// 它画在 knob 盒之外、也伸出了根矩形；只盖 r 会留下上下两截蓝色
			// 括号。先按主题焦点环尺寸向四周多铺一层表面色把它抹掉，稍后画
			// antd 的 12px 手柄 + 主色描边 + 20% 6px 光环。
			rw := t.FocusRingWidth
			if rw <= 0 {
				rw = 2
			}
			if pad := t.FocusRingOffset + rw; pad > 0 {
				p.Fill(ui.Rect{X: r.X - pad, Y: r.Y - pad, W: r.W + 2*pad, H: r.H + 2*pad}, t.Surface, 0)
			}
		}
		// 盖住原生绘制（轨道 / 手柄 / 刻度）。根高度已钉成原生 20 / 28px，
		// 覆盖矩形因此完整到达刻度和手柄底部（紧凑档同样，R1 P1-01）。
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
		lowV, highV := low.Peek(), high.Peek()
		x0, x1 := start+width*frac(lowV), start+width*frac(highV)
		hovered := !cfg.disabled && hover.Peek()
		active0, active1 := within, within
		if hovered && ptr.Peek() >= 0 {
			dx0 := ptr.Peek() - (thumb/2 + width*frac(lowV))
			if dx0 < 0 {
				dx0 = -dx0
			}
			if dx0 <= thumb/2+2 {
				active0 = true
			}
			dx1 := ptr.Peek() - (thumb/2 + width*frac(highV))
			if dx1 < 0 {
				dx1 = -dx1
			}
			if dx1 <= thumb/2+2 {
				active1 = true
			}
		}
		railBg, fill, ring := internal.FillTertiary(t), BorderColor(t, t.Accent), BorderColor(t, t.Accent)
		if cfg.disabled {
			railBg, fill, ring = internal.FillDisabled(t), internal.FillDisabled(t), t.Surface.Mix(internal.Ink(t), 0.25)
		} else if hovered {
			// antd .ant-slider:hover：rail → colorFillSecondary、track → colorPrimaryBorderHover、
			// 手柄（未活动时）2px hover 描边。
			railBg, fill, ring = internal.FillSecondary(t), HoverLightColor(t, t.Accent), HoverLightColor(t, t.Accent)
		}
		p.Fill(ui.Rect{X: start, Y: cy - rail/2, W: width, H: rail}, railBg, rail/2)
		if x1 > x0 {
			p.Fill(ui.Rect{X: x0, Y: cy - rail/2, W: x1 - x0, H: rail}, fill, rail/2)
		}
		if len(cfg.marks) > 0 {
			sliderMarkDots(p, t, cfg, lo, hi, start, width, cy, func(f float32) bool {
				return f >= frac(lowV) && f <= frac(highV)
			}, hovered)
		}
		for i, x := range []float32{x0, x1} {
			sz, rw, col := thumb, float32(2), ring
			if (i == 0 && active0) || (i == 1 && active1) {
				// antd handle 活动态：12px、2.5px 主色、外圈 6px 的 20% 主色光环。
				sz, rw, col = t.Space(3), 2.5, t.Accent
				halo := sz + 12
				p.Fill(ui.Rect{X: x - halo/2, Y: cy - halo/2, W: halo, H: halo}, t.Accent.Alpha(0.2), halo/2)
			}
			k := ui.Rect{X: x - sz/2, Y: cy - sz/2, W: sz, H: sz}
			p.Fill(k, t.Surface, sz/2)
			p.Border(k, col, rw, sz/2)
		}
	})
	ui.Effect(func() {
		low.Get()
		high.Get()
		hover.Get()
		ptr.Get()
		_ = el.FocusWithin() // 响应式读取：原生 knob 焦点进出时重绘，焦点态才跟得上
		el.Repaint()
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
//	ant.Rating(score, ant.OnChange(app.submit))
//	ant.Rating(score, ant.RatingMax(10))
//
// 状态绑定为 *ui.Signal[int]（0 表示未评分）；悬停预览用 OnHover + 信号驱动自绘与缩放。
// 共享选项中 Disabled / OnChange / AriaLabel 生效；Size 暂不支持（antd Rate
// 无尺寸档，星标固定 20px）。
func Rating(value *ui.Signal[int], opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	max := cfg.ratingMax
	if max <= 0 {
		max = 5
	}
	t := ui.Untrack(c.Theme)
	size := t.Space(5) // antd starSize = controlHeight × 0.625 = 20
	// 悬停预览到第几颗（-1 为无）；在绑定中读取，驱动缩放与自绘。
	hover := ui.NewSignal(-1)
	row := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2))).Focusable().Role(ui.RoleSlider).
		Range(0, float64(max), func() float64 { return float64(value.Get()) }).Step(1)
	if cfg.label != "" {
		row.Label(cfg.label)
	} else {
		row.Label(loc().RatingLabel)
	}
	// setValue 统一改值与回调（键盘 / 点击共用）；越界钳制到 [0, max]。
	setValue := func(v int) {
		if cfg.disabled {
			return
		}
		if v < 0 {
			v = 0
		}
		if v > max {
			v = max
		}
		if value.Peek() == v {
			return
		}
		value.Set(v)
		if cfg.onChg != nil {
			cfg.onChg()
		}
	}
	// 键盘：方向键 ±1、Home 清零、End 满分（评分整体是一个 slider 角色，
	// 由行元素持有焦点，星标不再各自进入 Tab 顺序）。
	row.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 {
			return false
		}
		switch k.Key {
		case ui.KeyLeft, ui.KeyDown:
			setValue(value.Peek() - 1)
		case ui.KeyRight, ui.KeyUp:
			setValue(value.Peek() + 1)
		case ui.KeyHome:
			setValue(0)
		case ui.KeyEnd:
			setValue(max)
		default:
			return false
		}
		return true
	})
	var stars []ui.Element
	row.Children(func() {
		for i := 0; i < max; i++ {
			idx := i
			star := ui.Box().Style(
				s.Width(size), s.Height(size), s.Align(s.Center), s.Justify(s.Center),
				s.NoShrink(true), // 与原 ButtonBase 一致：窄容器下星星不被压缩
				s.Scale(func() float32 {
					if !cfg.disabled && hover.Get() == idx {
						return 1.1 // 悬停预览并放大 1.1
					}
					return 1
				}),
			)
			if !cfg.disabled {
				star.OnHover(func(in bool) {
					if in {
						hover.Set(idx)
					} else if hover.Peek() == idx {
						hover.Set(-1)
					}
				})
			}
			star.OnClick(func() {
				if cfg.disabled {
					return
				}
				if value.Peek() == idx+1 {
					setValue(0)
				} else {
					setValue(idx + 1)
				}
			})
			star.Draw(func(p *ui.Painter, r ui.Rect) {
				filled := idx < value.Peek()
				if h := hover.Peek(); h >= 0 && !cfg.disabled {
					filled = idx <= h
				}
				if cfg.disabled {
					// antd Rate 禁用只禁交互：实星仍是 yellow-6、空星 colorFillContent，
					// 评分值保持可辨识。
					filled = idx < value.Peek()
				}
				path := rateStarPath(r)
				if filled {
					p.FillPath(path, antdYellow)
				} else {
					p.FillPath(path, internal.FillSecondary(t)) // antd 未选中星：colorFillContent 实心
				}
			})
			stars = append(stars, star)
		}
	})
	// 自绘不跟踪信号：值或悬停变化时重绘全部星标。
	ui.Effect(func() {
		value.Get()
		hover.Get()
		for _, st := range stars {
			st.Repaint()
		}
	})
	// 禁用：行元素整体禁用（阻断点击与焦点并暴露禁用语义），关闭 MyGo 的
	// 50% 自动淡出以保留 antd 的实星配色。
	row.Disabled(cfg.disabled).DimDisabled(false)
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
