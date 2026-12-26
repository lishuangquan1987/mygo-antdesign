package ant

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// triggerBox Cascader / TreeSelect 共用的下拉触发器，对齐 antd Select
// 触发器样式：按尺寸档取高度、11px 水平内边距、6px 圆角、右端下拉箭头，
// 占位文字弱化，悬停时描边转品牌色；Invalid / Warning 为错误 / 警告
// 描边；AriaLabel 为朗读名；AllowClear 在有值时以清除按钮替代箭头（v2 有值即显，不做悬停门控）。
// text / isPlaceholder 是读取选中值信号的函数（保留模式下文案与占位态随信号变化）；
// onClear 在点击清除按钮时调用。
// openFns（可选）报告浮层是否展开：展开时已选文字按 antd 6 的
// `.ant-select-open .ant-select-content-has-value { opacity: .25 }` 淡化，并保留
// 主色描边 / 光环（与聚焦一致）。省略时行为与旧调用方完全相同。
func triggerBox(t *ui.Theme, text func() string, isPlaceholder func() bool, cfg *controlConfig, onClear func(), openFns ...func() bool) ui.Element {
	size := cfg.controlSize()
	disabled := cfg.disabled
	open := func() bool { return len(openFns) > 0 && openFns[0] != nil && openFns[0]() }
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
		// antd .ant-select 基础 `transition: all 300ms`（select-input.js:104）。
		ui.Animate(&ui.Transition{Animation: selectTriggerMotion, Colors: true, Shadow: true}),
	)
	if !disabled {
		// antd hoverBorderColor：悬停时描边取主色 / 语义色。
		// 聚焦态（Focused）：antd Select / Cascader / TreeSelect 的聚焦是
		// 「状态色描边 + 2px 10% 光环」（select/style/select-input.js :focus）。
		// 之前只有 Hover，Tab 进入时 Access 报 Focused 但视觉零变化。
		focusCol := inputStatusBaseWith(t, cfg.inputStatus(), invalid)
		hoverCol := inputStatusColorWith(t, cfg.inputStatus(), invalid)
		el = el.Style(
			s.Hover(s.BorderColor(hoverCol)),
			s.Focused(
				s.BorderColor(focusCol),
				s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 2, Color: focusCol.Alpha(0.1)}),
			),
			// 展开中（即使 Tab 把焦点移进浮层）：保留主色描边 + 光环（antd Select
			// 浮层打开期间一直处于 focused 外观）。
			s.When(open, s.BorderColor(focusCol),
				s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 2, Color: focusCol.Alpha(0.1)})),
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
			case open():
				// antd 6 select-input.js：single 选择器打开时，已选文案 opacity .25
				return t.Text.Alpha(0.25)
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
				// antd Cascader/TreeSelect 经 useSelectStyle 共享 .ant-select-clear：
				// colorTextQuaternary→hover colorIcon（本库 TextTertiary），
				// color/opacity 200ms ease；无 hover 背景色。
				s.TextColor(internal.TextQuaternary(t)),
				s.Hover(s.TextColor(internal.TextTertiary(t))),
				s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
				ui.Animate(selectClearVisibilityTransition()),
			).Label(loc().ClearSelect)
			x.Children(func() {
				Icon(Close, IconSizeDIP(t.Space(2.5)))
			})
			x.OnClick(func() {
				onClear()
			})
		}, func() {
			// 下拉箭头使用 antd 的 chevron-down 图标；.ant-select-suffix 启用恒
			// colorTextQuaternary（无 hover/focus 变色），禁用为 colorTextDisabled。
			arrowColor := internal.TextQuaternary(t)
			if disabled {
				arrowColor = internal.TextDisabled(t)
			}
			Icon(Down, IconSizeDIP(t.Space(3)), IconColor(arrowColor)).Style(
				s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
				ui.Animate(selectClearVisibilityTransition()),
			)
		})
	})
	return el
}
