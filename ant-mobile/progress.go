package antmobile

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Empty / ProgressBar / ProgressCircle / Rate / Slider / Stepper
// （antd-mobile v5.43.0 反馈与数值输入，docs/design/16 §6.5–6.6）。

// EmptyOption 定制空状态。
type EmptyOption func(*emptyConfig)

type emptyConfig struct {
	description string
	onClick     func()
}

// EmptyDescription 空状态描述（默认 Locale「暂无数据」）。
func EmptyDescription(text string) EmptyOption { return func(c *emptyConfig) { c.description = text } }

// EmptyOnClick 点击回调（整块可点击的场景）。
func EmptyOnClick(fn func()) EmptyOption { return func(c *emptyConfig) { c.onClick = fn } }

// Empty 空状态占位：居中图标 + 弱色描述。
//
//	antmobile.Empty()
//	antmobile.Empty(antmobile.EmptyDescription("没有订单"))
func Empty(opts ...EmptyOption) ui.Element {
	cfg := emptyConfig{description: loc().Empty}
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
	col := ui.Column().Style(
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Padding(dip24, 0),
		s.AlignSelf(s.Stretch),
	)
	col.Children(func() {
		imgRow := ui.Row().Style(s.AlignSelf(s.Stretch), s.Justify(s.Center))
		imgRow.Children(func() {
			if svg, ok := parseSVG(emptyIconSVG); ok {
				ui.Image(svg).Style(s.Width(dip64), s.Height(dip41))
			}
		})
		if cfg.description != "" {
			ui.Text(cfg.description).Style(
				s.TextColor(tok.Light),
				s.FontSize(tok.FontSize6),
				s.MarginTop(dip8),
			)
		}
	})
	if cfg.onClick != nil {
		col.OnClick(cfg.onClick)
	}
	return col
}

// ProgressBarOption 定制进度条。
type ProgressBarOption func(*progressBarConfig)

type progressBarConfig struct {
	color s.Color
	text  bool
}

// ProgressBarColor 覆盖进度色（默认主色）。
func ProgressBarColor(c s.Color) ProgressBarOption {
	return func(cfg *progressBarConfig) { cfg.color = c }
}

// ProgressBarText 显示百分比文字。
func ProgressBarText(b bool) ProgressBarOption { return func(cfg *progressBarConfig) { cfg.text = b } }

// ProgressBar 受控线性进度条（值 0–100 由信号绑定）：
//
//	p := ui.NewSignal(60.0)
//	antmobile.ProgressBar(p, antmobile.ProgressBarText(true))
func ProgressBar(percent *ui.Signal[float32], opts ...ProgressBarOption) ui.Element {
	if percent == nil {
		panic("antmobile.ProgressBar: percent signal must not be nil")
	}
	cfg := progressBarConfig{}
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
	const barH = float32(8) // progress-bar.css --track-width: 8px

	// 百分比先归一到有限的 0–100：NaN/±Inf 直接交给 MyGo 动画会 panic
	// （ui: animation values must be finite），NaN 还会渗入绘制矩形。
	shown := ui.NewSignal(sanitizePercent(percent.Peek()))
	// 宽度 0.3s 过渡（antd-mobile .adm-progress-bar-fill transition width .3s）。
	anim := ui.NewAnimated(shown.Peek(), ui.Animation{Duration: 300 * time.Millisecond, Ease: easeCSS})
	ui.Watch(percent.Get, func(v, _ float32) {
		clean := sanitizePercent(v)
		shown.Set(clean)
		anim.Set(clean)
	})

	row := ui.Row().Style(
		s.Align(s.Center),
		s.AlignSelf(s.Stretch),
	)
	row.Children(func() {
		track := ui.Box().Style(
			s.Grow(1), s.Shrink(1),
			s.Height(barH),
			s.Radius(barH), // 默认 rounded: true
			s.Background(tok.Border),
			s.Overflow(s.Clip),
		)
		track.Draw(func(p *ui.Painter, r ui.Rect) {
			v := anim.Peek()
			if v > 100 {
				v = 100
			}
			if v < 0 {
				v = 0
			}
			if v <= 0 {
				return
			}
			w := r.W * v / 100
			color := cfg.color
			if color == (s.Color{}) {
				color = tok.Primary
			}
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: w, H: r.H}, color, barH)
		})
		ui.Effect(func() {
			anim.Get()
			track.Repaint()
		})
		if cfg.text {
			textBox := ui.Box().Style(
				s.Width(dip56),
				s.PaddingStart(dip8),
				s.Shrink(0),
				s.AlignSelf(s.Stretch),
				s.Justify(s.Center),
			)
			textBox.Children(func() {
				ui.Textf("%.0f%%", shown).Style(
					s.TextColor(tok.Weak),
					s.FontSize(tok.FontSizeMain),
					s.LineHeight(1.5),
				)
			})
		}
	})
	return row
}

// ProgressCircleOption 定制环形进度。
type ProgressCircleOption func(*progressCircleConfig)

type progressCircleConfig struct {
	sizeDIP float32
	color   s.Color
}

// ProgressCircleSizeDIP 环直径（裸 DIP，默认 50）。
func ProgressCircleSizeDIP(dip float32) ProgressCircleOption {
	return func(cfg *progressCircleConfig) { cfg.sizeDIP = dip }
}

// ProgressCircleColor 覆盖进度色。
func ProgressCircleColor(c s.Color) ProgressCircleOption {
	return func(cfg *progressCircleConfig) { cfg.color = c }
}

// ProgressCircle 受控环形进度（值 0–100 由信号绑定）：
//
//	p := ui.NewSignal(72.0)
//	antmobile.ProgressCircle(p)
func ProgressCircle(percent *ui.Signal[float32], opts ...ProgressCircleOption) ui.Element {
	if percent == nil {
		panic("antmobile.ProgressCircle: percent signal must not be nil")
	}
	cfg := progressCircleConfig{sizeDIP: 50}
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
	const stroke = float32(3) // progress-circle.css --track-width: 3px

	// 同 ProgressBar：非有限百分比在进入动画 / 弧线计算前归一为 0–100。
	clean := sanitizePercent(percent.Peek())
	// 弧长过渡 0.35s（progress-circle.css transition stroke-dashoffset 0.35s）。
	anim := ui.NewAnimated(clean, ui.Animation{Duration: 350 * time.Millisecond, Ease: easeCSS})
	ui.Watch(percent.Get, func(v, _ float32) { anim.Set(sanitizePercent(v)) })

	el := ui.Box().Style(s.Width(cfg.sizeDIP), s.Height(cfg.sizeDIP), s.Shrink(0))
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		v := anim.Peek()
		if v > 100 {
			v = 100
		}
		if v < 0 {
			v = 0
		}
		// 轨道：Border 色满环。
		var track ui.Path
		track.Circle(r.X+r.W/2, r.Y+r.H/2, r.W/2-stroke/2)
		p.StrokePath(&track, stroke, tok.Border)
		// 进度弧：从顶部顺时针，圆头端点。
		if v > 0 {
			color := cfg.color
			if color == (s.Color{}) {
				color = tok.Primary
			}
			arc := arcPath(r, stroke/2, -90, -90+360*v/100)
			p.StrokePath(arc, stroke, color)
		}
	})
	ui.Effect(func() {
		anim.Get()
		el.Repaint()
	})
	return el
}

// sanitizePercent 把进度百分比归一为有限的 0–100：NaN → 0，+Inf → 100，
// -Inf → 0，其余夹到区间内。供 ProgressBar / ProgressCircle 的动画与绘制使用。
func sanitizePercent(v float32) float32 {
	f := float64(v)
	if math.IsNaN(f) || f <= 0 {
		return 0
	}
	if f >= 100 {
		return 100
	}
	return v
}

// arcPath 圆弧路径（角度制，0 = 3 点钟方向；steps 每 3° 一段折线近似）。
func arcPath(r ui.Rect, inset float32, from, to float32) *ui.Path {
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	rad := r.W/2 - inset
	var path ui.Path
	for a := from; a <= to; a += 3 {
		x := cx + rad*cosd(a)
		y := cy + rad*sind(a)
		if a == from {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	return &path
}

func cosd(deg float32) float32 {
	return float32(math.Cos(float64(deg) * math.Pi / 180))
}

func sind(deg float32) float32 {
	return float32(math.Sin(float64(deg) * math.Pi / 180))
}
