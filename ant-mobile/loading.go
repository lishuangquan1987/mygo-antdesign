package antmobile

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SpinLoading / DotLoading / Loading（antd-mobile v5.43.0 加载指示，
// docs/design/16 §6.6）。
//
// SpinLoading：32×32、2px 呼吸弧（r=15，dashoffset 30↔80 1.2s 往复，默认
// Weak 色）；DotLoading：100×40 三个 8×8 圆角块 y=16↔6↔26 2s 循环（默认
// Weak 色、1em 高 2.5em 宽）；Loading 是 SpinLoading 的别名。动画由
// Painter.RepaintAfter 驱动，系统减弱动态（Reduce Motion）时静止。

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

// LoadingColor 覆盖指示颜色（默认 Weak 色）。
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
		color = tok.Weak // spin-loading.css --color: var(--adm-color-weak)
	}
	el := ui.Box().Style(s.Width(size), s.Height(size), s.Shrink(0)).Role(ui.RoleProgress)
	if cfg.label != "" {
		el.Label(cfg.label)
	}
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		// spin-loading.js/.css：32×32 viewBox、r=15、stroke-width=2；
		// svg 整体 0.8s 匀速旋转，stroke-dashoffset 80↔30 以 1.2s 反向呼吸，
		// stroke-linecap: square。
		stroke := r.W * 2.0 / 32.0
		rad := r.W * 15.0 / 32.0
		var rot, tt float32
		if !p.ReduceMotion() {
			now := p.Now().UnixMilli()
			p.RepaintAfter(16 * time.Millisecond)
			rot = float32(now%800) / 800 * 360
			ms := float32(now % 2400)
			if ms <= 1200 {
				tt = ms / 1200
			} else {
				tt = 2 - ms/1200
			}
		}
		offset := 80 - 50*tt // 80 → 30 → 80（react-spring from 80 to 30 reverse）
		circ := 2 * 3.14159265358979 * 15
		frac := (circ - float64(offset)) / circ
		if frac < 0.05 {
			frac = 0.05
		}
		if frac > 0.95 {
			frac = 0.95
		}
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		var path ui.Path
		path.Cap(ui.SquareCap)
		steps := int(frac * 120)
		if steps < 2 {
			steps = 2
		}
		for i := 0; i <= steps; i++ {
			a := rot + float32(i)/float32(steps)*float32(frac)*360
			x := cx + rad*cosd(a)
			y := cy + rad*sind(a)
			if i == 0 {
				path.MoveTo(x, y)
			} else {
				path.LineTo(x, y)
			}
		}
		p.StrokePath(&path, stroke, color)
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
		color = tok.Weak // dot-loading default color Weak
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

// dotLoading 画 antd-mobile 的 DotLoading：100×40 viewBox 三个 8×8 圆角方块
// 在 y=16↔6↔26 间 2s 循环（每点延迟 0.2s）；sizeDIP 为 1em 高度，宽 2.5em。
func dotLoading(color s.Color, sizeDIP float32) ui.Element {
	el := ui.Box().Draw(func(p *ui.Painter, r ui.Rect) {
		scale := r.H / 40
		now := float64(0)
		if !p.ReduceMotion() {
			now = float64(p.Now().UnixMilli()) / 1000
			p.RepaintAfter(16 * time.Millisecond)
		}
		for i := range 3 {
			x := r.X + float32(20+i*26)*scale
			y := float32(16)
			if !p.ReduceMotion() {
				ph := now - float64(i)*0.2
				ph = ph - 2*mathFloor(ph/2)
				t := ph / 2
				switch {
				case t < 0.1:
					y = 16 + (6-16)*float32(t/0.1)
				case t < 0.3:
					y = 6 + (26-6)*float32((t-0.1)/0.2)
				case t < 0.4:
					y = 26 + (16-26)*float32((t-0.3)/0.1)
				}
			}
			rect := ui.Rect{
				X: x, Y: r.Y + y*scale,
				W: 8 * scale, H: 8 * scale,
			}
			p.Fill(rect, color, 2*scale)
		}
	}).Style(
		s.Width(sizeDIP*2.5), s.Height(sizeDIP),
		s.Shrink(0),
	)
	return el
}

// mathFloor 返回 floor(v)，供相位取模（避免额外依赖 package math 的导出名冲突）。
func mathFloor(v float64) float64 {
	if v >= 0 {
		return float64(int64(v))
	}
	return float64(int64(v) - 1)
}
