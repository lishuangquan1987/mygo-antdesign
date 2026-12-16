package ant

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// triggerBox Cascader / TreeSelect 共用的下拉触发器，对齐 antd Select
// 触发器样式：按尺寸档取高度、11px 水平内边距、6px 圆角、右端下拉箭头，
// 占位文字弱化，悬停时描边转品牌色；Invalid / Warning 为错误 / 警告
// 描边；AriaLabel 为朗读名；AllowClear 在有值且悬停 / 聚焦 / 触屏上以清除按钮替代箭头。
// isPlaceholder 为 true 时显示占位文字，onClear 在点击清除按钮时调用。
func triggerBox(t *ui.Theme, text string, isPlaceholder bool, cfg *controlConfig, onClear func()) ui.Element {
	size := cfg.controlSize()
	disabled := cfg.disabled
	// TODO(mygo 1.0): .Height(internal.ControlHeight(t, size)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(internal.InputPaddingX(t, size)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(t.Radius) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .MinWidth(t.Space(50)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	el := ui.Row().
		Style(s.Height(internal.ControlHeight(t, size)), s.Padding(0, internal.InputPaddingX(t, size)), s.Radius(t.Radius), s.MinWidth(t.Space(50)), s.AlignSelf(s.Start), s.Gap(t.Space(2)), s.Justify(s.SpaceBetween))
	joinRadius(el, t.Radius).
		Style(s.Align(s.Center))
	if cfg.label != "" {
		el.Label(cfg.label)
	}
	if disabled {
		// 禁用底色用统一 helper（亮 #F5F5F5 / 暗比容器略亮），不能用
		// t.Background——那已经是容器色，禁用态会和可点态无法区分。
		// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		el.Background(internal.FillDisabled(t)).Border(1, t.Border)
	} else {
		// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		el.Background(t.Surface).Border(1, controlBorder(t, cfg))
	}
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if !disabled && el.Hovered() {
		// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
		el.Border(1, inputStatusColor(t, cfg.inputStatus())) // antd hoverBorderColor
	}
	el.Children(func() {
		// 占位文字用 placeholder 色（0.25），次要文字色会让空下拉看起来像已选值；
		// 禁用态统一降为 colorTextDisabled，与 Input/Select 一致。
		color := t.Text
		switch {
		case disabled:
			color = internal.TextDisabled(t)
		case isPlaceholder:
			color = internal.PlaceholderColor(t)
		}
		// TODO(mygo 1.0): .TextColor(color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .FontSize(internal.ControlFont(t, size)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(text).Style(s.TextColor(color), s.FontSize(internal.ControlFont(t, size)), s.SingleLine(true))
		// 清除按钮（antd allowClear）：有值且悬停 / 聚焦 / 触屏上出现，替代下拉箭头。
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if cfg.allowClear && !isPlaceholder && selectClearVisible(el) {
			// TODO(mygo 1.0): .Size(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Radius(t.Radius) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			x := ui.ButtonBase().Style(s.Width(t.Space(4)), s.Height(t.Space(4)), s.Radius(t.Radius), s.Align(s.Center), s.Justify(s.Center)).Label(loc().ClearSelect)
			x.Children(func() {
				Icon(Close, IconSizeDIP(t.Space(2.5)), IconColor(t.TextMuted))
			})
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if x.Hovered() {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				x.Background(t.SurfaceHover)
			}
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if x.Clicked() && onClear != nil {
				onClear()
			}
			return
		}
		// 下拉箭头使用 antd 的 chevron-down 图标。
		arrowColor := t.TextMuted
		if disabled {
			arrowColor = internal.TextDisabled(t)
		}
		Icon(Down, IconSizeDIP(t.Space(3)), IconColor(arrowColor))
	})
	return el
}
