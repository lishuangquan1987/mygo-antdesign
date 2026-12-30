package ant

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// sliderStateMotion 对齐 antd 6.7.2 slider/style/index.js:49-57,85-133：
// rail/track 的 background-color 与 handle 的 inset/size/box-shadow/outline
// 都是 200ms transition（motionDurationMid，未写 timing-function → CSS 默认
// ease）。本地 hoverP/activeP 两个 AnimateTo 驱动这些值。
var sliderStateMotion = ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}

// sliderDotStateMotion 对齐 antd slider/style/index.js:162-170：dot 的
// border-color 为 300ms transition（motionDurationSlow，未写 timing-function
// → CSS 默认 ease）；本地 dotP 驱动非激活 dot 的边框颜色插值。
var sliderDotStateMotion = ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}

// sliderBubbleMotionIn/Out 对齐 antd Tooltip 的 zoom-big-fast：100ms，入场
// motionEaseOutCirc、退场 motionEaseInOutCirc；scale 0.8↔1 与 opacity 0↔1
// 同一条进度（style/motion/zoom.js 的 zoomBigIn/Out、initZoomMotion）。
var (
	sliderBubbleMotionIn  = internal.MotionZoomFastIn()
	sliderBubbleMotionOut = ui.Animation{Duration: 100 * time.Millisecond, Ease: internal.EaseInOutCirc}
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
	// 点击刻度文字：同 antd marks 点击 → 值直接跳到该刻度（不经过 step 吸附）。
	pick := func(k float64) {
		if cfg.disabled {
			return
		}
		if k < lo {
			k = lo
		}
		if k > hi {
			k = hi
		}
		if k == value.Peek() {
			return
		}
		value.Set(k)
		if cfg.onChg != nil {
			cfg.onChg()
		}
	}
	return sliderWithMarks(build, cfg, lo, hi, cfg.markActive, pick)
}

// formatSliderValue 把滑块值格式化为 antd default tipFormatter 的样式
// （isNumber(val) ? val.toString() : ”），如 30、0.5、12.5。
func formatSliderValue(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// sliderHandleHot 报告指针（元素框内 x）是否落在手柄命中区：手柄中心相对
// 元素框为 thumb/2 + (width-thumb)·frac，命中区为半径 thumb/2+2（贴近 antd
// handle ::before 的扩展选区）。
func sliderHandleHot(x, width float32, v, lo, hi float64, thumb float32) bool {
	if width <= 0 || hi <= lo {
		return false
	}
	f := float32((v - lo) / (hi - lo))
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	d := x - (thumb/2 + (width-thumb)*f)
	if d < 0 {
		d = -d
	}
	return d <= thumb/2+2
}

// sliderBubbleProgress 为值气泡维护独立的显隐进度：出现走 MotionZoomFastIn，
// 消失走 sliderBubbleMotionOut（100ms EaseInOutCirc）；中途反向时 Animated
// 从当前值接着走，不跳回端点。
// 退场期间目标虽已为假，进度尚未到0，DrawOver 仍按它继续绘制气泡。
func sliderBubbleProgress(shown func() bool) *ui.Animated {
	p := ui.NewAnimated(0, sliderBubbleMotionIn)
	ui.Watch(shown, func(on, _ bool) {
		if on {
			p.Animate(1, sliderBubbleMotionIn)
		} else if p.Peek() > 0 {
			p.Animate(0, sliderBubbleMotionOut)
		}
	})
	return p
}

// sliderValueBubble 在滑轨上方画 antd SliderTooltip 式的当前值气泡（反色底
// + 反色文字与箭头，沿用仓库 Tooltip 的配色、6px/8px 内边距、圆角 token 和
// 16px 圆角楔形箭头）。
// cx 是活动手柄中心 x，attachTop/attachBottom 是手柄上下缘的窗口坐标；气泡
// 底边默认在手柄上方留 8px 间隙。若上方空间不足（气泡顶边会越过窗口顶部），
// 像 antd Tooltip 的上溢自动调整一样翻到下方，以手柄下缘+8px 为顶边，箭头
// 也随气泡翻到上方指向手柄；水平同样按 Tooltip 的可视区避让把气泡夹进
// [0, viewportWidth]（窗口比气泡还窄时贴左，仍会超出窗口右侧）。reveal 是
// 0..1 的显隐进度：scale=0.8+0.2·reveal，绕朝向手柄的底边/顶边中点缩放，
// 箭头、圆角、文字与填充的透明度一起跟随。
func sliderValueBubble(p *ui.Painter, t *ui.Theme, text string, cx, attachTop, attachBottom, viewportWidth, reveal float32) {
	if reveal <= 0 {
		return
	}
	if reveal > 1 {
		reveal = 1
	}
	font := t.FontSize
	layout := ui.ShapeText(text, s.FontSize(font), 1e9)
	padX, padY, gap := t.Space(2), t.Space(1.5), t.Space(2)
	bw, bh := layout.Width+2*padX, layout.Height+2*padY
	b := ui.Rect{X: cx - bw/2, Y: attachTop - gap - bh, W: bw, H: bh}
	flipped := b.Y < 0
	if flipped {
		b.Y = attachBottom + gap
	}
	if b.X+bw > viewportWidth {
		b.X = viewportWidth - bw
	}
	if b.X < 0 {
		b.X = 0
	}
	scale := 0.8 + 0.2*reveal
	// antd Tooltip 默认显示箭头（useMergedArrow 的 show 默认 true），SliderTooltip
	// 直接渲染 Tooltip，因此与气泡共用圆角16px楔形（外弧4/尖弧2）并让水平
	// 位置跟随夹取后的气泡边缘，最小边距同 arrowOffset 12。
	const arrowOffset, top = float32(12), float32(1)
	ax := clampF(cx, b.X+arrowOffset, b.X+bw-arrowOffset)
	// zoom-big：上方 placement 的变换原点在气泡底边中点，翻到下方后在顶边
	// 中点，气泡朝箭头所在侧收拢。对矩形、箭头顶点与文字做同一缩放。
	ox, oy := b.X+bw/2, b.Y+bh
	if flipped {
		oy = b.Y
	}
	tx := func(x float32) float32 { return ox + (x-ox)*scale }
	ty := func(y float32) float32 { return oy + (y-oy)*scale }
	draw := ui.Rect{X: tx(b.X), Y: ty(b.Y), W: bw * scale, H: bh * scale}
	inverse := internal.InverseFill(t).Alpha(reveal)
	p.Fill(draw, inverse, t.Radius*scale)
	baseY, rotation := b.Y+bh-top, float32(180)
	if flipped { // 气泡在下方，箭头在顶边向上指向手柄
		baseY, rotation = b.Y+top, 0
	}
	arrowPath := tooltipRoundedArrowPath(ax, baseY)
	p.Transform(ui.Scaling(scale, scale).Around(ox, oy), func() {
		p.Transform(ui.Rotation(rotation).Around(ax, baseY), func() {
			p.FillPath(arrowPath, inverse)
		})
	})
	if scale != 1 {
		layout = ui.ShapeText(text, s.FontSize(font*scale), 1e9)
	}
	p.Text(layout, draw.X+(draw.W-layout.Width)/2, draw.Y+(draw.H-layout.Height)/2, internal.InverseText(t).Alpha(reveal))
}

// antSlider 自绘 antd Slider（6.7.2 slider/style）：4px 轨道 colorFillTertiary、
// 已填充段 colorPrimaryBorder、10px 白底手柄 + 2px colorPrimaryBorder 描边；
// 滑轨 hover 只提亮 rail/track/dot（rail → colorFillSecondary、track →
// colorPrimaryBorderHover）；手柄 hover / 按下 / 键盘聚焦才放大到 12px、
// 2.5px colorPrimary 描边 + 外圈 6px 的 20% 主色光环（handleActiveOutlineColor）。
func antSlider(value *ui.Signal[float64], lo, hi float64, cfg *controlConfig) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	win := c.Size()
	thumb := t.Space(2.5)
	rail := t.Space(1)
	hover := ui.NewSignal(false)
	press := ui.NewSignal(false)
	focus := ui.NewSignal(false)
	// ptr 是指针在元素框内的 x（-1 = 不在元素上）。antd 只有手柄自己的
	// :hover 放大手柄；滑轨 hover 只提亮 rail / track / 未激活 dot。
	ptr := ui.NewSignal(float32(-1))
	// hot：指针当前是否落在手柄命中区（由 OnPointerMove 用元素宽度算出），
	// 供 200ms 过渡的目标函数读取；Draw 里仍用同一几何即时判定显示气泡。
	hot := ui.NewSignal(false)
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
				hot.Set(false)
			}
		})
		el.OnPress(func(down bool) { press.Set(down) })
		el.OnFocus(func(in bool) { focus.Set(in) })
		el.OnPointerMove(func(x, y float32) {
			ptr.Set(x)
			hot.Set(sliderHandleHot(x, el.Bounds().W, value.Peek(), lo, hi, thumb))
		})
	}
	// antd slider/style 的过渡：轨道 / 手柄颜色与尺寸 200ms（motionDurationMid），
	// dot 边框 300ms（motionDurationSlow），均未写 timing-function → CSS ease。
	// 自绘用 MyGo AnimateTo 驱动三个进度：
	// hoverP（滑轨 hover）、activeP（手柄活动：命中 / 按下 / 焦点）、dotP（dot）。
	hoverP := ui.AnimateTo(func() float32 {
		if !cfg.disabled && hover.Get() {
			return 1
		}
		return 0
	}, sliderStateMotion)
	activeP := ui.AnimateTo(func() float32 {
		if !cfg.disabled && (hot.Get() || press.Get() || focus.Get()) {
			return 1
		}
		return 0
	}, sliderStateMotion)
	dotP := ui.AnimateTo(func() float32 {
		if !cfg.disabled && hover.Get() {
			return 1
		}
		return 0
	}, sliderDotStateMotion)
	bubbleP := sliderBubbleProgress(func() bool {
		if cfg.disabled {
			return false
		}
		if press.Get() || el.FocusVisible() {
			return true
		}
		return hover.Get() && ptr.Get() >= 0 &&
			sliderHandleHot(ptr.Get(), el.Bounds().W, value.Get(), lo, hi, thumb)
	})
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

		// 过渡进度（200ms 轨道/手柄；300ms dot）驱动尺寸与颜色插值：
		// 0 → 默认态，hoverP=1 → 滑轨 hover，activeP=1 → antd 手柄活动态。
		hp, ap, dp := hoverP.Peek(), activeP.Peek(), dotP.Peek()
		railBg := internal.FillTertiary(t).Mix(internal.FillSecondary(t), hp)
		fill := BorderColor(t, t.Accent).Mix(HoverLightColor(t, t.Accent), hp)
		ring := BorderColor(t, t.Accent).Mix(HoverLightColor(t, t.Accent), hp).Mix(s.Palette.Accent, ap)
		ringW := float32(2) + 0.5*ap
		size := thumb + (t.Space(3)-thumb)*ap
		// antd .ant-slider-handle:hover / :active / :focus：12px、2.5px 主色描边、
		// 外圈 6px 的 20% 主色光环（slider/style/index.js 的 handle 段，
		// prepareComponentToken 的 handleSizeHover / handleLineWidthHover /
		// handleActiveOutlineColor）。键盘 Tab 聚焦手柄也走这一态；过渡由
		// activeP 驱动。antd .ant-slider:hover 只提亮 rail/track/未激活 dot。
		if cfg.disabled {
			railBg = internal.FillDisabled(t)
			fill = internal.FillDisabled(t)
			ring = t.Surface.Mix(internal.Ink(t), 0.25)
			ringW = 2
			size = thumb
		}
		p.Fill(ui.Rect{X: start, Y: cy - rail/2, W: r.W - thumb, H: rail}, railBg, rail/2)
		if x > start {
			p.Fill(ui.Rect{X: start, Y: cy - rail/2, W: x - start, H: rail}, fill, rail/2)
		}
		if len(cfg.marks) > 0 {
			sliderMarkDots(p, t, cfg, lo, hi, start, r.W-thumb, cy, func(f float32) bool { return f <= frac }, dp)
		}
		if !cfg.disabled && ap > 0.001 {
			// antd handleActiveOutlineColor：6px、主色 20%；画在手柄白底之下，
			// 随 activeP 淡入并外扩（0 → 6px 每边）。
			halo := size + 12*ap
			p.Fill(ui.Rect{X: x - halo/2, Y: cy - halo/2, W: halo, H: halo}, s.Palette.Accent.Alpha(0.2*ap), halo/2)
		}
		k := ui.Rect{X: x - size/2, Y: cy - size/2, W: size, H: size}
		p.Fill(k, s.Palette.Surface, size/2)
		p.Border(k, ring, ringW, size/2)
		// antd SliderTooltip：指针悬停在手柄上、按下拖动、或键盘聚焦时显示
		// 当前值；mouseup 后若 FocusVisible 为假便收起。显隐走独立100ms
		// zoom-big-fast，退场期间进度仍>0，因此继续画最后位置的气泡。
		if reveal := bubbleP.Peek(); reveal > 0.001 {
			sliderValueBubble(p, t, formatSliderValue(value.Peek()), x, cy-size/2, cy+size/2, win.Peek().Width, reveal)
		}
	})
	ui.Effect(func() {
		value.Get()
		hover.Get()
		press.Get()
		focus.Get()
		ptr.Get()
		hoverP.Get()
		activeP.Get()
		dotP.Get()
		bubbleP.Get()
		_ = el.FocusVisible()
		el.Repaint()
	})
	return el
}

// sliderWithMarks 在滑轨下方拼一行刻度标注：build 创建滑轨本体（放进本列，
// 使其与标注在同一列布局），标注按取值比例定位（antd Slider marks 的
// left: percent% + translateX(-50%)，即刻度文字以刻度值为中心），第 k 个标注
// 落在 (k-lo)/(hi-lo) 处。active 在绑定中读取信号，决定刻度文字是否激活。
func sliderWithMarks(build func() ui.Element, cfg *controlConfig, lo, hi float64, active func(k float64) bool, pick func(k float64)) ui.Element {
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
				txt := ui.Text(cfg.marks[key]).Style(
					s.Position(s.Absolute),
					s.InsetStart(s.Percent(pct)),
					s.TranslatePercent(-50, 0),
					s.Translate(thumb/2-thumb*frac, 0),
					s.TextColor(func() s.Color { return markColor(key, t, active) }),
					s.FontSize(t.FontSize), s.SingleLine(true), s.NoShrink(true), // antd 刻度文字 14px（colorTextDescription；已激活为正文色）
				)
				// antd 的 mark / dot 可点击把值跳到该刻度（rc-slider Slider.js
				// mergeProps `Marks onClick: changeToCloseValue`；Mark.js onClick）。
				// 文字可点；轨道的原生点击仍覆盖 dot 附近（点击位置 → 吸附值）。
				if !cfg.disabled {
					txt.Style(s.Cursor(s.CursorPointer))
					if pick != nil {
						kk := key
						txt.OnClick(func() { pick(kk) })
					}
				}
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
func sliderMarkDots(p *ui.Painter, t *ui.Theme, cfg *controlConfig, lo, hi float64, start, width, cy float32, active func(f float32) bool, hover float32) {
	span := hi - lo
	if span <= 0 {
		span = 1
	}
	d := t.Space(2)
	idle, live := internal.BorderSecondary(t), BorderColor(t, t.Accent)
	if cfg.disabled {
		idle, live = internal.FillDisabled(t), internal.FillDisabled(t)
	} else if hover > 0 {
		// antd `.ant-slider:hover .ant-slider-dot { border-color: colorFillContentHover }`
		// （= colorFill，亮 0.15 / 暗 0.18）；已激活的 dot 仍回到 dotActiveBorderColor。
		// 300ms 过渡（dotP）：hover 0→1 时边框颜色渐变。
		idle = idle.Mix(internal.Fill(t), hover)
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
	// 点击刻度文字：同 antd（rc-slider changeToCloseValue）把离 k 最近的手柄
	// 移到 k（等距优先低柄；不越过另一柄，即钳制在另一柄内侧）。
	pick := func(k float64) {
		if cfg.disabled {
			return
		}
		if k < lo {
			k = lo
		}
		if k > hi {
			k = hi
		}
		lv, hv := low.Peek(), high.Peek()
		if math.Abs(k-lv) <= math.Abs(k-hv) {
			if k > hv {
				k = hv
			}
			if k != lv {
				low.Set(k)
				if cfg.onChg != nil {
					cfg.onChg()
				}
			}
			return
		}
		if k < lv {
			k = lv
		}
		if k != hv {
			high.Set(k)
			if cfg.onChg != nil {
				cfg.onChg()
			}
		}
	}
	return sliderWithMarks(build, cfg, lo, hi, cfg.markActive, pick)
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
	win := ui.Current().Size()
	thumb := t.Space(2.5)
	rail := t.Space(1)
	hover := ui.NewSignal(false)
	// ptr 为指针在元素框内的 x（-1 = 不在元素上）。
	ptr := ui.NewSignal(float32(-1))
	pressed := ui.NewSignal(false)
	// focusWithin：焦点在范围滑块里（某个原生 knob 聚焦）。activeKnob 是当前
	// “活动”的 knob（0 低 / 1 高 / -1 无）。MyGo 不暴露聚焦的是哪个原生 knob
	// （ui.FocusWithin 只有布尔；Tab 在引擎层消费、不进 OnKey，见 Round3 回执）：
	// 进入时若指针正悬停某柄就取该柄，否则取低柄（Tab 先到 low）；之后哪一柄的值
	// 发生变化（方向键 / 拖动），活动柄就切到它。Tab 只换到另一 knob、不改值时，
	// 高亮会慢半拍到第一次改值 —— 这是上游限制下的最佳近似（不再两柄同亮）。
	// 这些状态由本控件根据原生 RangeSlider 的焦点 / 值变化镜像（Effect 中同步），
	// 是控件自身模型的一部分，故采用 OwnedWrite（beta.19 起 Effect 写入会被报告）。
	focusWithin := ui.NewSignal(false).OwnedWrite()
	activeKnob := ui.NewSignal(-1).OwnedWrite()
	keyboardFocus := ui.NewSignal(false).OwnedWrite()
	hot0 := ui.NewSignal(false)
	hot1 := ui.NewSignal(false)
	prevLo, prevHi := low.Peek(), high.Peek()
	if !cfg.disabled {
		el.OnHover(func(in bool) {
			hover.Set(in)
			if !in {
				ptr.Set(-1)
				hot0.Set(false)
				hot1.Set(false)
			}
		})
		el.OnPress(func(down bool) {
			pressed.Set(down)
			if down {
				keyboardFocus.Set(false)
			}
		})
		el.OnPointerMove(func(x, y float32) {
			ptr.Set(x)
			w := el.Bounds().W
			hot0.Set(sliderHandleHot(x, w, low.Peek(), lo, hi, thumb))
			hot1.Set(sliderHandleHot(x, w, high.Peek(), lo, hi, thumb))
		})
	}
	// antd 过渡：rail/track/handle 200ms（motionDurationMid），dot 300ms。
	hoverP := ui.AnimateTo(func() float32 {
		if !cfg.disabled && hover.Get() {
			return 1
		}
		return 0
	}, sliderStateMotion)
	act0P := ui.AnimateTo(func() float32 {
		if !cfg.disabled && ((focusWithin.Get() && activeKnob.Get() == 0) || hot0.Get()) {
			return 1
		}
		return 0
	}, sliderStateMotion)
	act1P := ui.AnimateTo(func() float32 {
		if !cfg.disabled && ((focusWithin.Get() && activeKnob.Get() == 1) || hot1.Get()) {
			return 1
		}
		return 0
	}, sliderStateMotion)
	dotP := ui.AnimateTo(func() float32 {
		if !cfg.disabled && hover.Get() {
			return 1
		}
		return 0
	}, sliderDotStateMotion)
	bubble0P := sliderBubbleProgress(func() bool {
		return !cfg.disabled && (hot0.Get() || (pressed.Get() && activeKnob.Get() == 0) ||
			(keyboardFocus.Get() && activeKnob.Get() == 0))
	})
	bubble1P := sliderBubbleProgress(func() bool {
		return !cfg.disabled && (hot1.Get() || (pressed.Get() && activeKnob.Get() == 1) ||
			(keyboardFocus.Get() && activeKnob.Get() == 1))
	})
	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		within := !cfg.disabled && focusWithin.Peek()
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
		hp, a0, a1, dp := hoverP.Peek(), act0P.Peek(), act1P.Peek(), dotP.Peek()
		railBg := internal.FillTertiary(t).Mix(internal.FillSecondary(t), hp)
		fill := BorderColor(t, t.Accent).Mix(HoverLightColor(t, t.Accent), hp)
		ring := BorderColor(t, t.Accent).Mix(HoverLightColor(t, t.Accent), hp)
		if cfg.disabled {
			railBg, fill, ring = internal.FillDisabled(t), internal.FillDisabled(t), t.Surface.Mix(internal.Ink(t), 0.25)
		}
		p.Fill(ui.Rect{X: start, Y: cy - rail/2, W: width, H: rail}, railBg, rail/2)
		if x1 > x0 {
			p.Fill(ui.Rect{X: x0, Y: cy - rail/2, W: x1 - x0, H: rail}, fill, rail/2)
		}
		if len(cfg.marks) > 0 {
			sliderMarkDots(p, t, cfg, lo, hi, start, width, cy, func(f float32) bool {
				return f >= frac(lowV) && f <= frac(highV)
			}, dp)
		}
		szAt := func(ap float32) float32 { return thumb + (t.Space(3)-thumb)*ap }
		for i, x := range []float32{x0, x1} {
			ap := a0
			if i == 1 {
				ap = a1
			}
			sz := szAt(ap)
			rw := float32(2) + 0.5*ap
			col := ring.Mix(t.Accent, ap)
			if cfg.disabled {
				sz, rw, col = thumb, 2, ring
			} else if ap > 0.001 {
				// antd handle 活动态：12px、2.5px 主色、外圈 6px 的 20% 主色光环。
				halo := sz + 12*ap
				p.Fill(ui.Rect{X: x - halo/2, Y: cy - halo/2, W: halo, H: halo}, t.Accent.Alpha(0.2*ap), halo/2)
			}
			k := ui.Rect{X: x - sz/2, Y: cy - sz/2, W: sz, H: sz}
			p.Fill(k, t.Surface, sz/2)
			p.Border(k, col, rw, sz/2)
		}
		if !cfg.disabled {
			// antd SliderTooltip（range）：悬停/拖动某柄或键盘聚焦活动柄时显示该柄的值。
			// 鼠标点击后（keyboardFocus=false、pressed 已释放、hot 由指针决定）气泡
			// 收起，同 antd mouseup 后 focusOpen 关闭；手柄的 :focus 活动态仍保留。
			if reveal := bubble0P.Peek(); reveal > 0.001 {
				sliderValueBubble(p, t, formatSliderValue(lowV), x0, cy-szAt(a0)/2, cy+szAt(a0)/2, win.Peek().Width, reveal)
			}
			if reveal := bubble1P.Peek(); reveal > 0.001 {
				sliderValueBubble(p, t, formatSliderValue(highV), x1, cy-szAt(a1)/2, cy+szAt(a1)/2, win.Peek().Width, reveal)
			}
		}
	})
	ui.Effect(func() {
		lv, hv := low.Get(), high.Get()
		withinNow := el.FocusWithin()
		if withinNow {
			if !focusWithin.Peek() {
				focusWithin.Set(true)
				ak := 0 // Tab 进入范围滑块先到低柄
				if hot1.Peek() {
					ak = 1 // 指针点按的是高柄（click 前的 PointerMove 命中它）
				}
				activeKnob.Set(ak)
				keyboardFocus.Set(!pressed.Peek())
			}
			// 值变即活动柄：方向键 / 拖动作用于哪一柄，就把焦点高亮与气泡切到它。
			if lv != prevLo {
				activeKnob.Set(0)
			}
			if hv != prevHi {
				activeKnob.Set(1)
			}
		} else if focusWithin.Peek() {
			focusWithin.Set(false)
			keyboardFocus.Set(false)
			activeKnob.Set(-1)
		}
		prevLo, prevHi = lv, hv
		hover.Get()
		ptr.Get()
		pressed.Get()
		keyboardFocus.Get()
		hoverP.Get()
		act0P.Get()
		act1P.Get()
		dotP.Get()
		bubble0P.Get()
		bubble1P.Get()
		el.Repaint()
	})
	return el
}

// RatingMax 评分的满分（星标个数，antd Rate 的 count）；不传时为 5。
func RatingMax(max int) ControlOption {
	return func(c *controlConfig) { c.ratingMax = max }
}

// Rating 评分（antd Rate）：五角星 20px（尺寸档 Small 15 / Middle 20 /
// Large 25，按 antd `starSize = controlHeight × 0.625` 随密度缩放）；选中为
// yellow-6 实心，未选中为 colorFillContent；悬停预览并放大 1.1（200ms 过渡）；
// 再次点击当前分值清零。满分默认 5（antd count 默认值），用 RatingMax(n) 调整：
//
//	ant.Rating(score, ant.OnChange(app.submit))
//	ant.Rating(score, ant.RatingMax(10), ant.Size(ant.Large))
//
// 无障碍对齐 antd Rate：行是 RoleRadioGroup，每颗星是 RoleRadio + Checked
// （value > index）+ PositionInSet；每颗星可聚焦（Tab 逐星 / 点击 / AT），
// 方向键 / Home / End 改值，Enter/Space 选中该星（再按清零，与点击一致）。
// 键盘聚焦的星画 1px 黄色虚线框（同 antd `:focus-visible` 的 starColor 虚线）
// 并放大 1.1。状态绑定为 *ui.Signal[int]（0 表示未评分）。
// 共享选项中 Size / Disabled / OnChange / AriaLabel 生效。
func Rating(value *ui.Signal[int], opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	max := cfg.ratingMax
	if max <= 0 {
		max = 5
	}
	t := ui.Untrack(c.Theme)
	// antd rate/style prepareComponentToken: starSize = controlHeight × 0.625,
	// starSizeSM = controlHeightSM × 0.625, starSizeLG = controlHeightLG × 0.625。
	size := internal.ControlHeight(t, cfg.size) * starSizeRatio
	// 悬停预览到第几颗（-1 为无）；在绑定中读取，驱动缩放与自绘。
	hover := ui.NewSignal(-1)
	baseLabel := cfg.label
	if baseLabel == "" {
		baseLabel = loc().RatingLabel
	}
	row := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)))
	row.Role(ui.RoleRadioGroup)
	row.Label(baseLabel)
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
	// 键盘：任一颗星聚焦时，方向键 ±1、Home 清零、End 满分（星标自身处理，
	// 不在根行上再挂一份以免重复）。Enter / Space 由 MyGo 的 activateKey
	// 自动触发该星的 OnClick（与 antd：星上 Enter → 点击一致）。
	onKey := func(k ui.KeyEvent) bool {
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
	}
	var stars []ui.Element
	row.Children(func() {
		for i := 0; i < max; i++ {
			idx := i
			// antd Rate：star-first/second 的 `transition: all 200ms`（CSS 默认
			// ease，不是 motionEaseInOut）；> div 的 hover/focus 缩放同为
			// 200ms ease。把星芯渲染成一颗 AnimatedColor，让点击、悬停预览、
			// 再次点击清零都从旧色平滑过渡，而不是硬切。
			starFill := ui.AnimateColorTo(func() s.Color {
				filled := idx < value.Get()
				if h := hover.Get(); h >= 0 && !cfg.disabled {
					filled = idx <= h
				}
				if cfg.disabled {
					filled = idx < value.Get()
				}
				if filled {
					return antdYellow
				}
				return internal.FillSecondary(t) // antd 未选中星：colorFillContent
			}, ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS})
			var star ui.Element
			star = ui.Box().Style(
				s.Width(size), s.Height(size), s.Align(s.Center), s.Justify(s.Center),
				s.NoShrink(true), // 与原 ButtonBase 一致：窄容器下星星不被压缩
				ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}, Pose: true}),
				s.Scale(func() float32 {
					if !cfg.disabled && (hover.Get() == idx || star.FocusVisible()) {
						return 1.1 // 悬停预览 / 键盘焦点放大 1.1（antd starHoverScale）
					}
					return 1
				}),
			)
			star.Focusable().Role(ui.RoleRadio).
				Checked(func() bool { return value.Get() > idx }).
				PositionInSet(idx+1, max).
				Label(fmt.Sprintf("%s %d", baseLabel, idx+1))
			star.OnKey(onKey)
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
				path := rateStarPath(r)
				// antd Rate 禁用只禁交互：实星仍是 yellow-6、空星 colorFillContent，
				// 评分值保持可辨识；目标色已由 starFill 的闭包按此规则计算。
				p.FillPath(path, starFill.Peek())
				if !cfg.disabled && star.FocusVisible() {
					// antd rate/style: `&-star > div:focus-visible { outline:
					// lineWidthFocus dashed starColor; transform: scale(1.1) }`。
					// 星盒外扩 1px 画 1px 黄色虚线框（outline 默认在 border 外）。
					p.StrokeDashed(ui.Rect{X: r.X - 1, Y: r.Y - 1, W: r.W + 2, H: r.H + 2}, antdYellow, 1, 1)
				}
			})
			ui.Effect(func() {
				starFill.Get()
				star.Repaint()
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

// starSizeRatio 是 antd Rate 的星标相对控件高度的比例（starSize = controlHeight × 0.625）。
const starSizeRatio = 0.625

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
