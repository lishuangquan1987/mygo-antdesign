package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Segmented（antd-mobile v5.43.0 Segmented 换肤，docs/design/16 §6.4）。
//
// 视觉规格（segmented.less）：容器 FillContent 灰底、2px 内边距、圆角 2px；
// 选中项白底（Background）+ 圆角 2px + 轻阴影；未选中文字 TextSecondary、
// 选中 Text；label 行高 28px、左右 11px；禁用项 Weak 色。
//
// 与 ui.Segmented / ant.Segmented 语义不同：这里是 antd-mobile 的灰底白块
// 形态（桌面 antd 是主色底白字）。

// SegmentedOption 定制分段选择器。
type SegmentedOption func(*segmentedConfig)

type segmentedConfig struct {
	disabled bool
	onChange func(index int)
	block    bool
	label    string
}

// SegmentedDisabled 整组禁用。
func SegmentedDisabled(b bool) SegmentedOption { return func(c *segmentedConfig) { c.disabled = b } }

// SegmentedOnChange 选中变化回调（参数为索引）。
func SegmentedOnChange(fn func(index int)) SegmentedOption {
	return func(c *segmentedConfig) { c.onChange = fn }
}

// SegmentedBlock 撑满父容器（各页平分宽度）。
func SegmentedBlock(b bool) SegmentedOption { return func(c *segmentedConfig) { c.block = b } }

// SegmentedAriaLabel 无障碍朗读名。
func SegmentedAriaLabel(label string) SegmentedOption {
	return func(c *segmentedConfig) { c.label = label }
}

// Segmented 受控分段选择器（选中索引由信号绑定，条目切片驱动）：
//
//	cur := ui.NewSignal(0)
//	antmobile.Segmented(cur, []string{"日", "周", "月"}, antmobile.SegmentedOnChange(...))
func Segmented(selected *ui.Signal[int], items []string, opts ...SegmentedOption) ui.Element {
	if selected == nil {
		panic("antmobile.Segmented: selected signal must not be nil")
	}
	cfg := segmentedConfig{}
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
	const (
		pad    = float32(2)  // segmented.less padding: 2px
		radius = float32(2)  // border-radius: 2px（组件基准）
		lineH  = float32(28) // label line-height: 28px
		padX   = float32(11) // label 左右 11px
	)

	root := ui.Box().Style(
		s.Padding(pad),
		s.Radius(radius),
		s.Background(tok.FillContent),
		s.AlignSelf(s.Start),
	)
	if cfg.block {
		root.Style(s.AlignSelf(s.Stretch))
	}
	root.Children(func() {
		ui.Dynamic(func() {
			cur := selected.Get()
			row := ui.Row().Style(s.Align(s.Stretch), s.AlignSelf(s.Stretch))
			if cfg.block {
				row.Style(s.AlignSelf(s.Stretch))
			}
			row.Children(func() {
				for i, label := range items {
					item := i
					sel := cur == item
					btn := ui.ButtonBase().Style(
						s.Height(lineH),
						s.Padding(0, padX),
						s.Radius(radius),
					)
					// 选中底色随信号刷新（背景在容器，文字色在 Text 上——
					// MyGo 的 Text 不继承容器文字色）。
					btn.Style(s.Dynamic(func() s.Attr {
						if selected.Get() == item {
							return s.Of(
								s.Background(tok.Background),
								s.Shadow(s.BoxShadow{Y: 2, Blur: 8, Spread: -2, Color: s.RGB(0, 0, 0).Alpha(0.05)}),
							)
						}
						return s.Background(s.Transparent)
					}))
					btn.Children(func() {
						ui.Text(label).Style(
							s.Dynamic(func() s.Attr {
								if cfg.disabled {
									return s.TextColor(tok.Weak)
								}
								if selected.Get() == item {
									return s.TextColor(tok.Text)
								}
								return s.TextColor(tok.TextSecondary)
							}),
							s.SingleLine(true),
						)
					})
					if cfg.disabled {
						btn.Disabled(true).DimDisabled(false)
					} else {
						btn.OnClick(func() {
							selected.Set(item)
							if cfg.onChange != nil {
								cfg.onChange(item)
							}
						})
					}
					_ = sel
				}
			})
		})
	})
	if cfg.label != "" {
		root.Label(cfg.label)
	}
	return root
}
