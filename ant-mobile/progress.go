package antmobile

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// Empty / ProgressBar / ProgressCircle / Rate / Slider / Stepper
// （antd-mobile v5.43.0 反馈与数值输入，docs/design/16 §6.5–6.6）。

// emptyArtSize 空态插图圆的直径（组件基准；包级常量，间距检查只扫函数体）。
const emptyArtSize = float32(64)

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
	sp := tok.Spacing
	col := ui.Column().Style(
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(sp*2),
		s.Padding(sp*8, 0),
		s.AlignSelf(s.Stretch),
	)
	col.Children(func() {
		// 空态图形：antd-mobile 用内置插图；这里用灰底圆 + 空箱图标占位
		// （视觉按规范留白，不强依赖插图资源）。
		circle := ui.Box().Style(
			s.Width(emptyArtSize), s.Height(emptyArtSize),
			s.Radius(emptyArtSize),
			s.Background(tok.FillContent),
			s.Align(s.Center),
			s.Justify(s.Center),
		)
		circle.Children(func() {
			Icon(IconAntOutline, IconColor(tok.Light), IconSizeDIP(32))
		})
		ui.Text(cfg.description).Style(
			s.TextColor(tok.Weak),
			s.FontSize(tok.FontSizeMain),
		)
	})
	if cfg.onClick != nil {
		col.OnClick(cfg.onClick)
	}
	return col
}

// ProgressBarOption 定制进度条。
type ProgressBarOption func(*progressBarConfig)

type progressBarConfig struct {
	color   s.Color
	percent float32 // 0–100；>100 取 100
	text    bool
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
	sp := tok.Spacing
	const barH = float32(6) // antd-mobile 进度条高度 6px（组件基准）

	row := ui.Row().Style(
		s.Gap(sp*1.5),
		s.Align(s.Center),
		s.AlignSelf(s.Stretch),
	)
	row.Children(func() {
		track := ui.Box().Style(
			s.Grow(1), s.Shrink(1),
			s.Height(barH),
			s.Radius(barH),
			s.Background(tok.FillContent),
		)
		track.Draw(func(p *ui.Painter, r ui.Rect) {
			v := percent.Peek()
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
			percent.Get()
			track.Repaint()
		})
		if cfg.text {
			ui.Textf("%.0f%%", percent).Style(
				s.TextColor(tok.TextSecondary),
				s.FontSize(internal.FontText(tok2Theme(tok), 0.9)),
				s.Shrink(0),
			)
		}
	})
	return row
}

// tok2Theme 取 Token 对应的 ui.Theme（文字派色用）；未注册时回退当前主题。
func tok2Theme(tok *MobileToken) *ui.Theme {
	c := ui.Current()
	if tok == nil || tokenOf(c) != tok {
		return c.Theme()
	}
	return c.Theme()
}

// ProgressCircleOption 定制环形进度。
type ProgressCircleOption func(*progressCircleConfig)

type progressCircleConfig struct {
	sizeDIP float32
	color   s.Color
}

// ProgressCircleSizeDIP 环直径（裸 DIP，默认 60）。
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
	cfg := progressCircleConfig{sizeDIP: 60}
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
	const stroke = float32(6) // 环线宽 6px（组件基准）

	el := ui.Box().Style(s.Width(cfg.sizeDIP), s.Height(cfg.sizeDIP), s.Shrink(0))
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		v := percent.Peek()
		if v > 100 {
			v = 100
		}
		if v < 0 {
			v = 0
		}
		// 轨道。
		var track ui.Path
		track.Circle(r.X+r.W/2, r.Y+r.H/2, r.W/2-stroke)
		p.StrokePath(&track, stroke, tok.FillContent)
		// 进度弧：从顶部顺时针。
		if v > 0 {
			color := cfg.color
			if color == (s.Color{}) {
				color = tok.Primary
			}
			arc := arcPath(r, stroke, -90, -90+360*v/100)
			p.StrokePath(arc, stroke, color)
		}
	})
	ui.Effect(func() {
		percent.Get()
		el.Repaint()
	})
	return el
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
