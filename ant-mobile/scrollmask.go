package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScrollMask（antd-mobile v5.43.0 内部组件，docs/design/16 §6.6）。
//
// 在滚动容器边缘叠一层与页面底色同色的线性渐变，提示「还有内容可滚」；
// 纯绘制层不拦截输入。角落圆角按宿主矩形裁剪。

// ScrollMaskOption 定制边缘渐变。
type ScrollMaskOption func(*scrollMaskConfig)

type scrollMaskConfig struct {
	top, bottom, left, right bool
	sizeDIP                  float32
}

// ScrollMaskTop 顶部渐变（默认关）。
func ScrollMaskTop(b bool) ScrollMaskOption { return func(c *scrollMaskConfig) { c.top = b } }

// ScrollMaskBottom 底部渐变（默认开）。
func ScrollMaskBottom(b bool) ScrollMaskOption { return func(c *scrollMaskConfig) { c.bottom = b } }

// ScrollMaskLeft 左侧渐变（默认关）。
func ScrollMaskLeft(b bool) ScrollMaskOption { return func(c *scrollMaskConfig) { c.left = b } }

// ScrollMaskRight 右侧渐变（默认关）。
func ScrollMaskRight(b bool) ScrollMaskOption { return func(c *scrollMaskConfig) { c.right = b } }

// ScrollMaskSizeDIP 渐变深度（裸 DIP；默认 32）。
func ScrollMaskSizeDIP(dip float32) ScrollMaskOption {
	return func(c *scrollMaskConfig) { c.sizeDIP = dip }
}

// ScrollMask 为内容容器叠加滚动边缘渐变（默认底部）：
//
//	antmobile.ScrollMask(func() { /* 可滚动内容 */ },
//	    antmobile.ScrollMaskTop(true), antmobile.ScrollMaskBottom(true))
func ScrollMask(content func(), opts ...ScrollMaskOption) ui.Element {
	cfg := scrollMaskConfig{bottom: true}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	if cfg.sizeDIP <= 0 {
		cfg.sizeDIP = defaultScrollMaskSize
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	clear := tok.Background.Alpha(0)
	host := ui.Box().Style(
		s.Position(s.Relative),
		s.AlignSelf(s.Stretch),
		s.Grow(1), s.Shrink(1),
	)
	host.Children(func() {
		if content != nil {
			content()
		}
		host.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.H <= 0 {
				return
			}
			size := cfg.sizeDIP
			p.Clip(r, 0, func() {
				if cfg.top {
					p.FillGradient(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: size}, ui.LinearGradient{
						From: tok.Background, To: clear, Angle: 180, // 自上向下淡出
					}, 0)
				}
				if cfg.bottom {
					p.FillGradient(ui.Rect{X: r.X, Y: r.Y + r.H - size, W: r.W, H: size}, ui.LinearGradient{
						From: tok.Background, To: clear, Angle: 0, // 自下向上淡出
					}, 0)
				}
				if cfg.left {
					p.FillGradient(ui.Rect{X: r.X, Y: r.Y, W: size, H: r.H}, ui.LinearGradient{
						From: tok.Background, To: clear, Angle: 90, // 自左向右淡出
					}, 0)
				}
				if cfg.right {
					p.FillGradient(ui.Rect{X: r.X + r.W - size, Y: r.Y, W: size, H: r.H}, ui.LinearGradient{
						From: tok.Background, To: clear, Angle: 270, // 自右向左淡出
					}, 0)
				}
			})
		})
	})
	return host
}

// defaultScrollMaskSize 渐变深度默认值（组件基准；antd-mobile 用 24–32px）。
const defaultScrollMaskSize = float32(32)
