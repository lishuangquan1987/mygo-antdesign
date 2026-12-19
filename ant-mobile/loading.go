package antmobile

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SpinLoading / DotLoading / Loading（antd-mobile v5.43.0 加载指示，
// docs/design/16 §6.6）。
//
// SpinLoading：环形轨道 + 旋转弧（默认 32px 主色）；DotLoading：三点跳动；
// Loading 是 SpinLoading 的别名（antd-mobile 同）。三者支持尺寸 / 颜色 /
// 包裹文案（LoadingText 时与指示并排）。动画由 Painter 的 RepaintAfter
// 驱动，系统减弱动态（Reduce Motion）时静止。

// LoadingOption 定制加载指示。
type LoadingOption func(*loadingConfig)

type loadingConfig struct {
	sizeDIP float32
	color   s.Color
	text    string
	label   string
}

// LoadingSizeDIP 指示尺寸（裸 DIP；Spin/Loading 默认 32，Dot 跟随主字号）。
func LoadingSizeDIP(dip float32) LoadingOption {
	return func(c *loadingConfig) { c.sizeDIP = dip }
}

// LoadingColor 覆盖指示颜色（默认主色）。
func LoadingColor(color s.Color) LoadingOption {
	return func(c *loadingConfig) { c.color = color }
}

// LoadingText 在指示旁显示文案（横排）。
func LoadingText(text string) LoadingOption {
	return func(c *loadingConfig) { c.text = text }
}

// LoadingAriaLabel 无障碍朗读名。
func LoadingAriaLabel(label string) LoadingOption {
	return func(c *loadingConfig) { c.label = label }
}

// spinLoadingSize SpinLoading 默认直径（antd-mobile 组件基准 32px）。
const spinLoadingSize = float32(32)

// SpinLoading 环形旋转加载指示：
//
//	antmobile.SpinLoading()
//	antmobile.SpinLoading(antmobile.LoadingSizeDIP(20), antmobile.LoadingText("加载中"))
func SpinLoading(opts ...LoadingOption) ui.Element {
	cfg := loadingConfig{sizeDIP: spinLoadingSize}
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
	if cfg.text == "" {
		return spinIndicator(cfg, tok)
	}
	return loadingWithText(func() ui.Element { return spinIndicator(cfg, tok) }, cfg, tok)
}

// Loading 是 SpinLoading 的别名（antd-mobile 的 Loading 组件即 SpinLoading）。
func Loading(opts ...LoadingOption) ui.Element { return SpinLoading(opts...) }

// spinIndicator 绘制旋转弧指示。
func spinIndicator(cfg loadingConfig, tok *MobileToken) ui.Element {
	size := cfg.sizeDIP
	if size <= 0 {
		size = spinLoadingSize
	}
	color := cfg.color
	if color == (s.Color{}) {
		color = tok.Primary
	}
	el := ui.Box().Style(s.Width(size), s.Height(size), s.Shrink(0)).Role(ui.RoleProgress)
	if cfg.label != "" {
		el.Label(cfg.label)
	}
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		stroke := r.W * 0.12
		if stroke < 2 {
			stroke = 2
		}
		deg := float32(0)
		if !p.ReduceMotion() {
			deg = float32(p.Now().UnixMilli()%1000) / 1000 * 360
			p.RepaintAfter(16 * time.Millisecond)
		}
		var track ui.Path
		track.Circle(r.X+r.W/2, r.Y+r.H/2, r.W/2-stroke/2)
		p.StrokePath(&track, stroke, color.Alpha(0.2))
		p.StrokePath(arcPath(r, stroke/2, deg, deg+270), stroke, color)
	})
	return el
}

// DotLoading 三点跳动加载指示：
//
//	antmobile.DotLoading(antmobile.LoadingText("上传中"))
func DotLoading(opts ...LoadingOption) ui.Element {
	cfg := loadingConfig{}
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
	size := cfg.sizeDIP
	if size <= 0 {
		size = tok.FontSizeMain
	}
	color := cfg.color
	if color == (s.Color{}) {
		color = tok.Primary
	}
	build := func() ui.Element {
		ind := dotLoading(color, size)
		if cfg.label != "" {
			ind.Label(cfg.label)
		}
		return ind
	}
	if cfg.text == "" {
		return build()
	}
	return loadingWithText(build, cfg, tok)
}

// loadingWithText 把指示与文案并排为一行（指示在行容器内现建）。
func loadingWithText(build func() ui.Element, cfg loadingConfig, tok *MobileToken) ui.Element {
	sp := tok.Spacing
	row := ui.Row().Style(
		s.Align(s.Center),
		s.Gap(sp*2),
		s.Shrink(0),
		s.AlignSelf(s.Start),
	)
	row.Children(func() {
		build()
		ui.Text(cfg.text).Style(
			s.TextColor(tok.TextSecondary),
			s.FontSize(tok.FontSizeMain),
			s.SingleLine(true),
		)
	})
	return row
}

// dotLoading 画 antd-mobile 的 DotLoading：三个小圆点依次明灭（颜色随调用方，
// 尺寸为直径 DIP）。由 Painter.RepaintAfter 驱动动画；Reduce Motion 静止。
func dotLoading(color s.Color, sizeDIP float32) ui.Element {
	el := ui.Box().Draw(func(p *ui.Painter, r ui.Rect) {
		dot := r.W / 6
		gap := dot * 0.8
		total := dot*3 + gap*2
		x0 := r.X + (r.W-total)/2
		cy := r.Y + r.H/2
		phase := float32(0.25)
		if !p.ReduceMotion() {
			phase = float32(p.Now().UnixMilli()%900) / 900
			p.RepaintAfter(30 * time.Millisecond)
		}
		for i := range 3 {
			a := 0.3 + 0.7*bounce(phase+float32(i)*0.25)
			p.Fill(ui.Rect{X: x0 + float32(i)*(dot+gap), Y: cy - dot/2, W: dot, H: dot}, color.Alpha(a), dot/2)
		}
	}).Style(s.Width(sizeDIP), s.Height(sizeDIP*0.6), s.Shrink(0))
	return el
}

// bounce 把 0–1 相位映射为 0–1–0 的往返波形。
func bounce(phase float32) float32 {
	p := phase - float32(int(phase)) // 取小数部分
	if p < 0.5 {
		return p * 2
	}
	return (1 - p) * 2
}
