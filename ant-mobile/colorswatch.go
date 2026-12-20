package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ColorSwatchPicker 是本地扩展（antd-mobile v5.43 上游没有 SwatchPicker /
// ColorPicker）：一排圆形色块的单选控件。每个色块可配朗读名，选中态显示
// 主题色圆环与对勾，供主题色、标签色等非语义色选择使用。

// ColorSwatch 描述一个可选色块。
type ColorSwatch struct {
	Color s.Color // 色块颜色
	Label string  // 无障碍朗读名（必填）
}

// ColorSwatchOption 定制 ColorSwatchPicker。
type ColorSwatchOption func(*colorSwatchConfig)

type colorSwatchConfig struct {
	size     float32
	gap      float32
	onChange func(index int)
}

// ColorSwatchSizeDIP 覆盖色块边长（裸 DIP；默认 32）。
func ColorSwatchSizeDIP(dip float32) ColorSwatchOption {
	return func(cfg *colorSwatchConfig) { cfg.size = dip }
}

// ColorSwatchGapDIP 覆盖色块间距（裸 DIP；默认 8）。
func ColorSwatchGapDIP(dip float32) ColorSwatchOption {
	return func(cfg *colorSwatchConfig) { cfg.gap = dip }
}

// ColorSwatchOnChange 选中项变化回调（在 selected 更新后调用）。
func ColorSwatchOnChange(fn func(index int)) ColorSwatchOption {
	return func(cfg *colorSwatchConfig) { cfg.onChange = fn }
}

// ColorSwatchPicker 渲染单选色块组，selected 为选中索引信号（-1 表示未选）。
// 点击立即更新 selected 并触发 ColorSwatchOnChange。
//
//	antmobile.ColorSwatchPicker(selected, []antmobile.ColorSwatch{
//	    {Color: pink, Label: "主题颜色：粉色"},
//	    {Color: cyan, Label: "主题颜色：青色"},
//	})
func ColorSwatchPicker(selected *ui.Signal[int], swatches []ColorSwatch, opts ...ColorSwatchOption) ui.Element {
	if selected == nil {
		panic("antmobile.ColorSwatchPicker: selected signal must not be nil")
	}
	cfg := colorSwatchConfig{size: 32, gap: 8}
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
	size := cfg.size
	if size <= 0 {
		size = 32
	}
	gap := cfg.gap
	if gap <= 0 {
		gap = 8
	}
	row := ui.Row().Style(s.Width(s.Fill), s.Gap(gap), s.Align(s.Center))
	row.Children(func() {
		ui.Dynamic(func() {
			active := selected.Get()
			for i, sw := range swatches {
				idx, swatch := i, sw
				attrs := []s.Attr{
					s.Width(size), s.Height(size), s.Radius(size / 2),
					s.Background(swatch.Color),
					s.BorderWidth(2),
					s.BorderColor(tok.Background),
					s.Align(s.Center), s.Justify(s.Center),
					s.Shrink(0),
				}
				if active == idx {
					attrs = append(attrs,
						s.BorderWidth(2), s.BorderColor(tok.Text),
						s.Shadow(s.BoxShadow{Blur: 0, Spread: 1, Color: tok.Text}),
					)
				}
				btn := ui.ButtonBase().Style(attrs...)
				if swatch.Label != "" {
					btn.Label(swatch.Label)
				}
				btn.AccessSelected(func() bool { return active == idx })
				btn.Children(func() {
					if active == idx {
						Icon(IconCheckOutline, IconColor(tok.TextLightSolid), IconSizeDIP(size/2))
					}
				})
				btn.OnClick(func() {
					selected.Set(idx)
					if cfg.onChange != nil {
						cfg.onChange(idx)
					}
				})
			}
		})
	})
	return row
}
