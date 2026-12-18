package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Mask（antd-mobile 反馈组件）：全屏遮罩。透明度按 antd-mobile 的
// --adm-color-text 反色（亮色主题下黑 45%、暗色主题下白 45%），点击遮罩
// 的关闭语义由调用方（Popup / Dialog / ActionSheet）通过 onClick 表达；
// 本组件只负责铺遮罩与拦截穿透。

// MaskOption 定制遮罩。
type MaskOption func(*maskConfig)

type maskConfig struct {
	opacity   float32 // 0 = 主题默认
	onClick   func()
	invisible bool // visible=false：占位但不拦截（antd-mobile visible/destroyOnClose 之外的低频用法）
}

// MaskOpacity 覆盖遮罩不透明度（0–1）。
func MaskOpacity(o float32) MaskOption { return func(c *maskConfig) { c.opacity = o } }

// MaskOnClick 点击遮罩回调（Popup 的 closeOnMaskClick 语义）。
func MaskOnClick(fn func()) MaskOption { return func(c *maskConfig) { c.onClick = fn } }

// Mask 返回铺满父容器的遮罩元素：
//
//	ui.Overlay().Children(func() {
//	    antmobile.Mask(antmobile.MaskOnClick(close))
//	    // 弹层内容
//	})
func Mask(opts ...MaskOption) ui.Element {
	cfg := maskConfig{}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	el := ui.Box().Style(
		s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
	)
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		_ = r
		th := p.Theme()
		// antd-mobile 遮罩色：文本色的反相（亮色下用黑、暗色下用白）。
		base := s.RGB(0, 0, 0)
		if th.Dark {
			base = s.RGB(255, 255, 255)
		}
		op := cfg.opacity
		if op == 0 {
			op = 0.45
		}
		p.Fill(r, base.Alpha(op), 0)
	})
	if cfg.onClick != nil {
		el.OnClick(cfg.onClick)
	}
	return el
}
