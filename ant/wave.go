package ant

import (
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// antd 6.7.2 Wave（_util/wave/style.js）：点击后元素外的 0→6px 扩散环，
// box-shadow 400ms、opacity 2s，均走 motionEaseOutCirc；Checkbox / Radio
// 本体的 wave-quick 两段都为 300ms motionEaseInOut。这里不用布局或
// box-shadow 样式属性，而是用 DrawOver 按 antd 的过渡逐帧画同一个环：
// 不占位、不改变圆角盒，也不会被 Controls 的状态 Transition 抢走。
const (
	waveSpread         = 6 // antd box-shadow `0 0 0 6px`，视觉基准
	waveRestOpacity    = 0.2
	waveSpreadDuration = 400 * time.Millisecond
	waveFadeDuration   = 2 * time.Second
	waveQuickDuration  = 300 * time.Millisecond
)

// clickWaveConfig 是单个控件的波纹外观与目标区。rect 把宿主盒收窄到
// 实际 antd wave target（例如 Checkbox / Radio 的 16px 本体、Steps 的图标）；
// radii 按 MyGo style.Radius 的顺序 TL/TR/BR/BL 给四角。
type clickWaveConfig struct {
	quick    bool
	radius   float32
	radii    func(ui.Rect) [4]float32
	rect     func(ui.Rect) ui.Rect
	color    func() s.Color
	fallback s.Color
}

// clickWave 是一个可重叠、可重触发且不占布局的 Wave。触发只登记一个
// 待绘制标记；下一帧在 DrawOver 里按 Painter.Now 建立起点并按时间推进，
// 所以 Tester.Advance 推进虚拟时钟、真实窗口和 ReduceMotion 都用同一通路。
type clickWave struct {
	el  ui.Element
	cfg clickWaveConfig

	mu      sync.Mutex
	pending bool
	active  bool
	since   time.Time
	color   s.Color
}

func newClickWave(el ui.Element, cfg clickWaveConfig) *clickWave {
	return &clickWave{el: el, cfg: cfg}
}

// attachClickWave 把波纹挂到占满元素盒子的普通控件上（Button / Switch …）。
func attachClickWave(el ui.Element, cfg clickWaveConfig) *clickWave {
	w := newClickWave(el, cfg)
	el.DrawOver(w.paint)
	return w
}

// start 在用户点击后调用（禁用 / loading 由调用方拦截）。连续点击不排队，
// 后一次从下一帧重新开始，和 antd 每次 click 再插一个 wave-holder 一样
// 呈现一次新的扩散与淡出，而不是接在旧环的位置突然跳变。
func (w *clickWave) start() {
	if w == nil {
		return
	}
	var color s.Color
	if w.cfg.color != nil {
		color = w.cfg.color()
	}
	w.mu.Lock()
	w.pending = true
	w.color = color
	w.mu.Unlock()
	w.el.Repaint()
}

// watchPointer 给由底层控件自己处理点击的按钮式目标补点击时机（如
// Radio.Button 的重复点击、或 built-in OnClick 不能覆盖时必须保留它）。
// OnPointer 是 MyGo 的可叠加钩子；只在主键释放且仍在目标盒内时触发，
// 拖出取消和 Secondary click 不触发。
func (w *clickWave) watchPointer() {
	if w == nil {
		return
	}
	w.el.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind != ui.PointerRelease || ev.Button != 0 {
			return
		}
		b := w.el.Bounds()
		if ev.X >= 0 && ev.Y >= 0 && ev.X < b.W && ev.Y < b.H {
			w.start()
		}
	})
}

func (w *clickWave) paint(p *ui.Painter, r ui.Rect) {
	if w == nil {
		return
	}
	now := p.Now()
	w.mu.Lock()
	if w.pending {
		w.pending = false
		if p.ReduceMotion() {
			// antd genNoMotionStyle 下过渡为 none：环形停在 opacity 0 的终态，
			// 实际不可见，也不能持续请求帧。
			w.active = false
		} else {
			w.since = now
			w.active = true
		}
	}
	active, since, color := w.active, w.since, w.color
	w.mu.Unlock()
	if !active || p.ReduceMotion() {
		return
	}

	elapsed := now.Sub(since)
	if elapsed < 0 {
		elapsed = 0
	}
	spreadTime, fadeTime := waveSpreadDuration, waveFadeDuration
	ease := internal.EaseOutCirc
	if w.cfg.quick {
		spreadTime, fadeTime = waveQuickDuration, waveQuickDuration
		ease = internal.EaseInOutCSS
	}
	if elapsed >= fadeTime {
		w.mu.Lock()
		if w.since.Equal(since) {
			w.active = false
		}
		w.mu.Unlock()
		return
	}
	p.AnimationFrame()

	box := r
	if w.cfg.rect != nil {
		box = w.cfg.rect(r)
	}
	var radii [4]float32
	if w.cfg.radii != nil {
		radii = w.cfg.radii(box)
	} else {
		radii = [4]float32{w.cfg.radius, w.cfg.radius, w.cfg.radius, w.cfg.radius}
	}
	color = waveVisibleColor(color, w.cfg.fallback)
	if color.A == 0 {
		return
	}

	spread := float32(waveSpread) * ease(min(float32(elapsed)/float32(spreadTime), 1))
	alpha := float32(waveRestOpacity) * (1 - ease(min(float32(elapsed)/float32(fadeTime), 1)))
	if spread <= 0 || alpha <= 0 {
		return
	}
	// CSS 的 currentcolor 会乘上 opacity；style.Color.Alpha 把两种情况
	// 统一成一个带 alpha 的颜色交给 ShadowRadii。只画盒外，不覆盖内容。
	p.ShadowRadii(box, radii, 0, 0, 0, spread, color.Alpha(alpha))
}

// waveVisibleColor 复刻 antd _util/wave/util.js 的 getTargetWaveColor：
// 透明与纯白不是有效波色，最终退回 colorPrimary。
func waveVisibleColor(c, fallback s.Color) s.Color {
	if validWaveColor(c) {
		return c
	}
	if validWaveColor(fallback) {
		return fallback
	}
	return s.Color{}
}

func validWaveColor(c s.Color) bool {
	return c.IsSet() && c.A != 0 && (c.A != 255 || c.R != 255 || c.G != 255 || c.B != 255)
}

// targetWaveColor 模拟 antd 从元素 border-color → background-color 取首个
// 有效色的顺序。palette 是控件点击后实际呈现的颜色组合，调用时传候选
// 描边、底色与最终 colorPrimary 回退色。
func targetWaveColor(t *ui.Theme, border, bg s.Color) s.Color {
	if validWaveColor(border) {
		return border
	}
	if validWaveColor(bg) {
		return bg
	}
	return t.Accent
}

// stableClickWave 挂在不会被重建的宿主上，把触发瞬间目标控件的盒
// 固定下来。antd Wave 是目标里的独立节点，目标重渲染仍复用它；MyGo 的
// Steps 在 current 变化时整个 Dynamic 子体重建，若把 wave 挂在图标
// 自己身上，点击刚触发就被卸载。宿主上的这份状态跨重建保留，按点击
// 前的目标盒与触发时算好的新状态色继续播放同一动画。
type stableClickWave struct {
	wave  *clickWave
	rect  ui.Rect
	radii [4]float32
	color s.Color
}

func newStableClickWave(host ui.Element, fallback s.Color) *stableClickWave {
	w := &stableClickWave{}
	w.wave = newClickWave(host, clickWaveConfig{
		rect:     func(ui.Rect) ui.Rect { return w.rect },
		radii:    func(ui.Rect) [4]float32 { return w.radii },
		color:    func() s.Color { return w.color },
		fallback: fallback,
	})
	host.DrawOver(w.wave.paint)
	return w
}

func (w *stableClickWave) fire(rect ui.Rect, color s.Color, radii func(ui.Rect) [4]float32) {
	if w == nil {
		return
	}
	w.rect = rect
	w.radii = radii(rect)
	w.color = color
	w.wave.start()
}
