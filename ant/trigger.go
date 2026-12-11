package ant

import (
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// triggerBox Cascader / TreeSelect 共用的下拉触发器，对齐 antd Select
// 触发器样式：按尺寸档取高度、11px 水平内边距、6px 圆角、右端下拉箭头，
// 占位文字弱化，悬停时描边转品牌色；Invalid / Warning 为错误 / 警告
// 描边；AriaLabel 为朗读名；AllowClear 在有值且悬停 / 聚焦 / 触屏上以清除按钮替代箭头。
// isPlaceholder 为 true 时显示占位文字，onClear 在点击清除按钮时调用。
func triggerBox(c *ui.Context, t *ui.Theme, text string, isPlaceholder bool, cfg *controlConfig, onClear func()) ui.Element {
	size := cfg.controlSize()
	disabled := cfg.disabled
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
	if cfg.label != "" {
		el.Label(cfg.label)
	}
	if disabled {
		// 禁用底色用统一 helper（亮 #F5F5F5 / 暗比容器略亮），不能用
		// t.Background——那已经是容器色，禁用态会和可点态无法区分。
		el.Background(internal.FillDisabled(t)).Border(1, t.Border)
	} else {
		el.Background(t.Surface).Border(1, controlBorder(t, cfg))
	}
	if !disabled && el.Hovered() {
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
		ui.Text(c, text).TextColor(color).
			FontSize(internal.ControlFont(t, size)).SingleLine()
		// 清除按钮（antd allowClear）：有值且悬停 / 聚焦 / 触屏上出现，替代下拉箭头。
		if cfg.allowClear && !isPlaceholder && selectClearVisible(c, el) {
			x := ui.ButtonBase(c).Size(t.Space(4), t.Space(4)).Radius(t.Radius).Center().Label(loc().ClearSelect)
			x.Children(func() {
				Icon(c, Close, IconSizeDIP(t.Space(2.5)), IconColor(t.TextMuted))
			})
			if x.Hovered() {
				x.Background(t.SurfaceHover)
			}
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
		Icon(c, Down, IconSizeDIP(t.Space(3)), IconColor(arrowColor))
	})
	return el
}
