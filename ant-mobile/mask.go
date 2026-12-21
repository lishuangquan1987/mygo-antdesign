package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Mask（antd-mobile 反馈组件）：全屏遮罩。默认黑色 55% 透明度（mask.js
// opacityRecord.default = 0.55，color 默认 black），点击遮罩的关闭语义由
// 调用方（Popup / Dialog / ActionSheet）通过 onClick 表达；本组件只负责
// 铺遮罩与拦截穿透。

// MaskOption 定制遮罩。
type MaskOption func(*maskConfig)

type maskConfig struct {
	opacity    float32 // 默认 0.55
	opacitySet bool    // 显式 MaskOpacity(0) 也是合法值
	onClick    func()
}

// MaskOpacity 覆盖遮罩不透明度（0–1；0 为完全透明）。
func MaskOpacity(o float32) MaskOption {
	return func(c *maskConfig) { c.opacity, c.opacitySet = o, true }
}

// MaskOnClick 点击遮罩回调（Popup 的 closeOnMaskClick 语义）。
func MaskOnClick(fn func()) MaskOption { return func(c *maskConfig) { c.onClick = fn } }

// Mask 返回铺满父容器的遮罩元素：
//
//	ui.Overlay(func() {
//	    antmobile.Mask(antmobile.MaskOnClick(close))
//	    // 弹层内容
//	})
func Mask(opts ...MaskOption) ui.Element {
	cfg := maskConfig{opacity: 0.55}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	el := ui.Box().Style(
		s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
	)
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		// mask.js：默认 color black，rgba(0,0,0,0.55)。opacity 的零值由上面
		// 的显式默认兜底，MaskOpacity(0) 合法地画出全透明遮罩。
		op := cfg.opacity
		if !cfg.opacitySet && op == 0 {
			op = 0.55
		}
		p.Fill(r, overlayBlack(op), 0)
	})
	if cfg.onClick != nil {
		el.OnClick(cfg.onClick)
	}
	return el
}
