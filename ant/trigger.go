package ant

import (
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// triggerBox Cascader / TreeSelect 共用的下拉触发器，对齐 antd Select
// 触发器样式：按尺寸档取高度、11px 水平内边距、6px 圆角、右端下拉箭头，
// 占位文字弱化，悬停时描边转品牌色；Invalid / Warning 为错误 / 警告
// 描边；AriaLabel 为朗读名；AllowClear 在有值且悬停 / 聚焦 / 触屏上以清除按钮替代箭头。
// openFns（可选）报告浮层是否展开：展开时与 Focused 一样保留主色描边与
// 2px 10% 焦点光环（antd Select 打开期间一直是 focused 外观）。
// isPlaceholder 为 true 时显示占位文字，onClear 在点击清除按钮时调用。
func triggerBox(c *ui.Context, t *ui.Theme, text string, isPlaceholder bool, cfg *controlConfig, onClear func(), openFns ...func() bool) ui.Element {
	size := cfg.controlSize()
	disabled := cfg.disabled
	open := len(openFns) > 0 && openFns[0] != nil && openFns[0]()
	el := ui.Row(c).
		Height(internal.ControlHeight(t, size)).
		Padding(0, internal.InputPaddingX(t, size)).
		Radius(t.Radius).
		MinWidth(t.Space(50)).
		// Column 默认在交叉轴拉伸子级：不显式 AlignSelf(Start) 时触发器会被拉成
		// 整张卡片宽，而浮层只有 224px，看起来像「细长输入框 + 小方浮层」错位。
		// antd 的下拉触发器是行内控件（约 200–240px），这里取内容宽 + 最小 200px。
		AlignSelf(ui.Start).
		Gap(t.Space(2)).
		Justify(ui.SpaceBetween)
	joinRadius(el, t.Radius).
		AlignItems(ui.Center)
	el.Cursor(selectTriggerCursor(cfg, false))
	el.Role(ui.RolePopUpButton).
		HasPopup(ui.PopupListBox).
		Expanded(open).
		Value(text)
	if !disabled {
		// 与 v2 一致：触发器可 Tab 聚焦，用 antd 的描边/光环而不是
		// MyGo 自动 FocusRing；Enter/Space 经 Clicked 走调用方现有 toggle。
		el.Focusable().FocusRing(false)
	}
	triggerMotion := internal.MotionSelectTrigger()
	el.Transition(ui.ElementTransition{
		Duration: triggerMotion.Duration,
		Ease:     triggerMotion.Ease,
		Colors:   true,
		Shadows:  true,
	})
	if cfg.label != "" {
		el.Label(cfg.label)
	} else {
		// RolePopUpButton 是 leaf role，子文字不再单独进无障碍树；像 v2
		// triggerBox 一样把当前显示值当 Name。显式 AriaLabel 时则用
		// Value(text) 暴露选中值，不把自定义朗读名覆盖掉。
		el.Label(text)
	}
	if disabled {
		// 禁用底色用统一 helper（亮 #F5F5F5 / 暗比容器略亮），不能用
		// t.Background——那已经是容器色，禁用态会和可点态无法区分。
		el.Background(internal.FillDisabled(t)).Border(1, t.Border)
	} else {
		el.Background(t.Surface).Border(1, controlBorder(t, cfg))
	}
	if !disabled {
		switch {
		case el.FocusWithin() || open:
			// antd activeBorderColor + 2px 10% 光环；打开中即使 Tab 把焦点
			// 移进浮层也保持主色环。FocusWithin 在焦点落到子级期间也维持
			// 外框；clear 已由 TabStop(false) 移出 Tab 顺序。指针点 clear
			// 时 KeepFocus 不让它取得焦点，清值后 Focus 回触发器（Round17，
			// antd rc-select 的 pointerdown preventDefault + container.focus）。
			col := inputStatusBase(t, controlStatus(cfg))
			el.Border(1, col).Shadow(0, 0, 0, 2, col.Alpha(0.1))
		case el.Hovered():
			el.Border(1, inputStatusColor(t, controlStatus(cfg))) // antd hoverBorderColor
		}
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
		case open:
			// antd 6 select-input.js：single 选择器打开时已选文案 opacity .25
			// （v2 triggerBox 同规则）；占位/禁用分支优先。
			color = t.Text.Alpha(0.25)
		}
		ui.Text(c, text).TextColor(color).
			FontSize(internal.ControlFont(t, size)).SingleLine()
		// 清除按钮（antd allowClear）：有值且悬停 / 聚焦 / 触屏上出现，替代下拉箭头。
		if cfg.allowClear {
			showClear := !disabled && !isPlaceholder && selectClearVisible(c, el)
			var x ui.Element
			if showClear {
				// antd 6.7.2 clear 是原生 <button>（SelectInput/index.js:218-221，
				// 默认可 Tab 聚焦）；v1 这里沿用既有的 TabStop(false) 边界（§3，
				// 本轮未改），隐藏进 leaf 树后不让键盘落到读屏看不到的焦点。
				// 点击清值仍可用；KeepFocus 阻止 pointerdown 抢焦点，清值后
				// Focus 回触发器（Round17，对齐 antd 的 preventDefault +
				// container.focus）。
				x = ui.ButtonBase(c).Size(t.Space(4), t.Space(4)).Radius(t.Radius).Center().
					Label(loc().ClearSelect).TabStop(false).FocusRing(false).KeepFocus().Cursor(ui.CursorPointer)
			}
			iconColor := selectClearIconColor(t, el, showClear && (x.Hovered() || x.FocusVisible()))
			if showClear {
				x.Children(func() { clearIcon(c, iconColor) })
				if x.Clicked() && !disabled && onClear != nil {
					el.Focus()
					onClear()
				}
				return
			}
		}
		// 下拉箭头使用 antd 的 chevron-down 图标。
		// .ant-select-suffix 启用恒 colorTextQuaternary，无 hover/focus 变色；
		// 禁用 colorTextDisabled。
		arrowColor := internal.TextQuaternary(t)
		if disabled {
			arrowColor = internal.TextDisabled(t)
		}
		Icon(c, Down, IconSizeDIP(t.Space(3)), IconColor(arrowColor))
	})
	return el
}
