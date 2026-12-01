package extra

import (
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/icon"
	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// triggerBox Cascader/TreeSelect 共用的下拉触发器，对齐 antd Select
// 触发器样式：32px 高、11px 水平内边距、6px 圆角、右端下拉箭头，
// 占位文字弱化，悬停时描边转品牌色。
func triggerBox(c *ui.Context, t *ui.Theme, text string, isPlaceholder bool, disabled bool) ui.Element {
	el := ui.Row(c).
		Height(internal.ControlHeight(t, internal.SizeMiddle)).
		Padding(0, internal.ControlPaddingX(t, internal.SizeMiddle)).
		Radius(t.Radius).
		MinWidth(t.Space(50)).
		// Column 默认在交叉轴拉伸子级：不显式 AlignSelf(Start) 时触发器会被拉成
		// 整张卡片宽，而浮层只有 224px，看起来像「细长输入框 + 小方浮层」错位。
		// antd 的下拉触发器是行内控件（约 200–240px），这里取内容宽 + 最小 200px。
		AlignSelf(ui.Start).
		Gap(t.Space(2)).
		Justify(ui.SpaceBetween).
		AlignItems(ui.Center)
	if disabled {
		// 禁用底色用统一 helper（亮 #F5F5F5 / 暗比容器略亮），不能用
		// t.Background——暗色 BgLayout=#000 会在卡片上挖出一个更黑的洞。
		el.Background(internal.FillDisabled(t)).Border(1, t.Border)
	} else {
		el.Background(t.Surface).Border(1, t.Border)
	}
	if !disabled && el.Hovered() {
		el.Border(1, t.Accent)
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
			FontSize(internal.ControlFont(t, internal.SizeMiddle)).SingleLine()
		// 下拉箭头使用 antd 的 chevron-down 图标。
		arrowColor := t.TextMuted
		if disabled {
			arrowColor = internal.TextDisabled(t)
		}
		icon.Icon(c, icon.Down, t.Space(3), icon.WithColor(arrowColor))
	})
	return el
}
