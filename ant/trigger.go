package ant

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// triggerBox Cascader / TreeSelect 共用的下拉触发器，对齐 antd Select
// 触发器样式：按尺寸档取高度、11px 水平内边距、6px 圆角、右端下拉箭头，
// 占位文字弱化，悬停时描边转品牌色；Invalid / Warning 为错误 / 警告
// 描边；AriaLabel 为朗读名；AllowClear 在有值且悬停 / 聚焦 / 触屏上以清除按钮替代箭头。
// text / isPlaceholder 是读取选中值信号的函数（保留模式下文案与占位态随信号变化）；
// onClear 在点击清除按钮时调用。
func triggerBox(t *ui.Theme, text func() string, isPlaceholder func() bool, cfg *controlConfig, onClear func()) ui.Element {
	size := cfg.controlSize()
	disabled := cfg.disabled
	inv := formItemInvalidSnapshot()
	invalid := inv.staticForStyle()
	bg, border := t.Surface, controlBorderWith(t, cfg, invalid)
	if disabled {
		// 禁用底色用统一 helper（亮 #F5F5F5 / 暗比容器略亮），不能用
		// t.Background——那已经是容器色，禁用态会和可点态无法区分。
		bg, border = internal.FillDisabled(t), t.Border
	}
	el := ui.Row().Style(
		s.Height(internal.ControlHeight(t, size)),
		s.Padding(0, internal.InputPaddingX(t, size)),
		s.Radius(t.Radius),
		s.MinWidth(t.Space(50)),
		s.AlignSelf(s.Start),
		s.Gap(t.Space(2)),
		s.Justify(s.SpaceBetween),
		s.Align(s.Center),
		s.Background(bg),
		s.BorderWidth(1),
		s.BorderColor(border),
	)
	if !disabled {
		// antd hoverBorderColor：悬停时描边取主色 / 语义色。
		// 聚焦态（Focused）：antd Select / Cascader / TreeSelect 的聚焦是
		// 「状态色描边 + 2px 10% 光环」（select/style/select-input.js :focus）。
		// 之前只有 Hover，Tab 进入时 Access 报 Focused 但视觉零变化。
		stateCol := inputStatusColorWith(t, cfg.inputStatus(), invalid)
		el = el.Style(
			s.Hover(s.BorderColor(stateCol)),
			s.Focused(
				s.BorderColor(stateCol),
				s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 2, Color: stateCol.Alpha(0.1)}),
			),
		)
	}
	joinRadius(el, t.Radius)
	el = bindFormInvalidControl(el, t, cfg, inv)
	if cfg.label != "" {
		el.Label(cfg.label)
	}
	el.Children(func() {
		// 占位文字用 placeholder 色（0.25），次要文字色会让空下拉看起来像已选值；
		// 禁用态统一降为 colorTextDisabled，与 Input/Select 一致。
		color := func() s.Color {
			switch {
			case disabled:
				return internal.TextDisabled(t)
			case isPlaceholder():
				return internal.PlaceholderColor(t)
			}
			return t.Text
		}
		ui.Text(text).Style(s.TextColor(color), s.FontSize(internal.ControlFont(t, size)), s.SingleLine(true))
		// 清除按钮（antd allowClear）：有值即出现（v2 见 selectClearVisible），替代下拉箭头。
		ui.Show(func() bool {
			return cfg.allowClear && !disabled && !isPlaceholder() && onClear != nil
		}, func() {
			x := ui.ButtonBase().Style(
				s.Width(t.Space(4)), s.Height(t.Space(4)), s.Radius(t.Radius),
				s.Align(s.Center), s.Justify(s.Center),
				s.Hover(s.Background(t.SurfaceHover)),
			).Label(loc().ClearSelect)
			x.Children(func() {
				Icon(Close, IconSizeDIP(t.Space(2.5)), IconColor(t.TextMuted))
			})
			x.OnClick(func() {
				onClear()
			})
		}, func() {
			// 下拉箭头使用 antd 的 chevron-down 图标。
			arrowColor := t.TextMuted
			if disabled {
				arrowColor = internal.TextDisabled(t)
			}
			Icon(Down, IconSizeDIP(t.Space(3)), IconColor(arrowColor))
		})
	})
	return el
}
