package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Space / Grid / AutoCenter（antd-mobile v5.43.0 布局组件自建，
// docs/design/16 §6.2）。这些组件没有独立视觉皮肤，只提供 antd-mobile
// 的布局语义；间距一律走 Token。

// SpaceOption 定制间距容器。
type SpaceOption func(*spaceConfig)

type spaceConfig struct {
	vertical bool
	gapMul   float32 // Token 倍数；0 = 默认 2（antd-mobile --gap 8px）
	block    bool
	justify  s.Alignment
	align    s.Alignment
	onClick  func()
}

// SpaceVertical 纵向排布（默认横向）。
func SpaceVertical(b bool) SpaceOption { return func(c *spaceConfig) { c.vertical = b } }

// SpaceGap 覆盖间距（Token 倍数；antd-mobile 默认 --gap: 8px = 2 倍）。
func SpaceGap(mul float32) SpaceOption { return func(c *spaceConfig) { c.gapMul = mul } }

// SpaceBlock 撑满父容器主轴。
func SpaceBlock(b bool) SpaceOption { return func(c *spaceConfig) { c.block = b } }

// SpaceJustify 主轴对齐。
func SpaceJustify(j s.Alignment) SpaceOption { return func(c *spaceConfig) { c.justify = j } }

// SpaceAlign 交叉轴对齐。
func SpaceAlign(a s.Alignment) SpaceOption { return func(c *spaceConfig) { c.align = a } }

// SpaceOnClick 点击回调。
func SpaceOnClick(fn func()) SpaceOption { return func(c *spaceConfig) { c.onClick = fn } }

// Space 间距容器：子元素按固定间距排布。
//
//	antmobile.Space(func() { ... }, antmobile.SpaceVertical(true), antmobile.SpaceGap(3))
func Space(content func(), opts ...SpaceOption) ui.Element {
	cfg := spaceConfig{gapMul: 2}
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
	gap := tok.Space(cfg.gapMul)
	attrs := []s.Attr{s.Gap(gap), s.Align(cfg.align)}
	if cfg.vertical {
		attrs = append(attrs, s.Direction(s.Vertical), s.Justify(cfg.justify))
		if cfg.block {
			attrs = append(attrs, s.AlignSelf(s.Stretch), s.Grow(1))
		} else {
			attrs = append(attrs, s.AlignSelf(s.Start))
		}
		el := ui.Column().Style(attrs...)
		el.Children(content)
		if cfg.onClick != nil {
			el.OnClick(cfg.onClick)
		}
		return el
	}
	attrs = append(attrs, s.Justify(cfg.justify))
	if cfg.block {
		attrs = append(attrs, s.AlignSelf(s.Stretch))
	} else {
		attrs = append(attrs, s.AlignSelf(s.Start))
	}
	el := ui.Row().Style(attrs...)
	el.Children(content)
	if cfg.onClick != nil {
		el.OnClick(cfg.onClick)
	}
	return el
}

// GridOption 定制栅格。
type GridOption func(*gridConfig)

type gridConfig struct {
	columns int
	gapMul  float32
}

// GridGap 间距（Token 倍数）。
func GridGap(mul float32) GridOption { return func(c *gridConfig) { c.gapMul = mul } }

// Grid 栅格：固定列数、自动换行（antd-mobile Grid columns 2–5）。
//
//	antmobile.Grid(3, func(i int) { /* 第 i 格内容，越界即停 */ }, 9)
func Grid(columns int, cell func(i int), count int, opts ...GridOption) ui.Element {
	cfg := gridConfig{columns: columns}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	if cfg.columns < 1 {
		cfg.columns = 1
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	gap := tok.Space(cfg.gapMul)
	root := ui.Column().Style(s.Gap(gap), s.AlignSelf(s.Stretch))
	root.Children(func() {
		for r := 0; r*cfg.columns < count; r++ {
			row := ui.Row().Style(s.Gap(gap), s.AlignSelf(s.Stretch))
			row.Children(func() {
				for col := 0; col < cfg.columns; col++ {
					i := r*cfg.columns + col
					cellBox := ui.Box().Style(s.Grow(1), s.Shrink(1), s.Basis(0), s.MinWidth(0))
					if i < count {
						cellBox.Children(func() { cell(i) })
					}
				}
			})
		}
	})
	return root
}

// AutoCenter 水平居中包装（antd-mobile AutoCenter）：
// 外层 flex 居中，内容包在 flex: 0 1 auto 的内层中（不被拉伸、可收缩）。
//
//	antmobile.AutoCenter(func() { antmobile.Tag("居中标签") })
func AutoCenter(content func()) ui.Element {
	el := ui.Row().Style(s.Justify(s.Center), s.AlignSelf(s.Stretch))
	el.Children(func() {
		inner := ui.Box().Style(s.Grow(0), s.Shrink(1), s.AlignSelf(s.Center))
		inner.Children(content)
	})
	return el
}
