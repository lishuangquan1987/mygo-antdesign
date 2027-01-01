package ant

import (
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// TabsOption 定制 Tabs。
type TabsOption func(*tabsConfig)

type tabsConfig struct {
	onChange func(index int)
	card     bool
	centered bool
	vertical bool
	size     internal.SizeKind
}

// TabsOnChange 页签切换回调（antd Tabs onChange）。
func TabsOnChange(fn func(index int)) TabsOption {
	return func(c *tabsConfig) { c.onChange = fn }
}

// TabsCard 卡片式页签（antd Tabs type="card"）：页签带描边与浅底，
// 选中项白底并盖住下边线。与 TabsVertical 同传时卡片样式优先（竖向被忽略）。
func TabsCard() TabsOption { return func(c *tabsConfig) { c.card = true } }

// TabsCentered 页签居中排列（antd centered）。竖向页签（TabsVertical）下被忽略。
func TabsCentered() TabsOption { return func(c *tabsConfig) { c.centered = true } }

// TabsVertical 左侧竖向页签（antd tabPosition="left"）：导航在左、页签纵向排列。
// 与 TabsCard 同传时 TabsCard 优先（竖向被忽略）。
func TabsVertical() TabsOption { return func(c *tabsConfig) { c.vertical = true } }

// TabsSize 页签尺寸档（antd size）：小档矮一点、大档高一点且字号 16。
func TabsSize(s SizeKind) TabsOption { return func(c *tabsConfig) { c.size = s } }

// TabItem 页签项（antd items）：Label 必填，Icon 为包内图标常量（文字前），
// Disabled 为禁用项。
type TabItem struct {
	Label    string
	Icon     string
	Disabled bool
}

// Tab 纯文字页签的便捷构造（等价 TabItem{Label: label}）。
func Tab(label string) TabItem { return TabItem{Label: label} }

// tabCursor：antd 6.7.2 tabs/style/index.js:526-537 的 .ant-tabs-tab 启用
// 时 pointer，:596-598 的 &-disabled 为 not-allowed（三种 tabPosition /
// card 共用同一 .ant-tabs-tab 根）。v1 三种 builder 的 ButtonBase 都需要。
func tabCursor(disabled bool) ui.Cursor {
	if disabled {
		return ui.CursorNotAllowed
	}
	return ui.CursorPointer
}

// Tabs 页签（antd Tabs）。selected 为选中下标，TabsOnChange 报告切换。与原生
// ui.Tabs(c, &sel, labels...) 的映射：变参标签收敛为 []TabItem（ant.Tab("…")），
// 位置参数顺序不变。只渲染导航条，不渲染内容面板——请按 *selected 自行
// 切换内容（switch *tab { case 0: … }）：
//
//	ant.Tabs(c, &tab, []ant.TabItem{ant.Tab("常规"), ant.Tab("外观"), {Label: "日历", Icon: ant.IconCalendar}})
//
// 样式对齐 antd 6.7.2：页签内边距 12px 0（小 8 / 大 16）、间距 32px、选中项主色 +
// 2px 下划线、悬停 colorPrimaryHover、按下 colorPrimaryActive，导航底线为
// colorBorderSecondary。
func Tabs(c *ui.Context, selected *int, items []TabItem, opts ...TabsOption) ui.Element {
	cfg := &tabsConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	return tabsBuild(c, selected, items, cfg)
}

// tabsBuild 实现 Tabs（antd 6.7.2 components/tabs/style）：横向线型 / 卡片型与左侧
// 竖向三种导航；内容面板由调用方按 *selected 自行渲染。
func tabsBuild(c *ui.Context, selected *int, items []TabItem, cfg *tabsConfig) ui.Element {
	t := c.Theme()
	size := cfg.size
	font := internal.ControlFont(t, size)
	if cfg.vertical && !cfg.card {
		return tabsVertical(c, selected, items, cfg, font)
	}

	// 导航：底部 1px colorBorderSecondary；线型页签间距 32，卡片型间距 2（cardGutter）。
	nav := ui.Row(c).FillWidth().AlignItems(ui.End).
		Border(1, internal.BorderSecondary(t)).BorderWidth(0, 0, 1, 0)
	if cfg.card {
		nav.Gap(t.Space(0.5))
	} else {
		nav.Gap(t.Space(8))
	}
	if cfg.centered {
		nav.Justify(ui.Center)
	}
	nav.Children(func() {
		for i, it := range items {
			active := i == *selected
			var tab ui.Element
			if cfg.card {
				tab = tabsCardTab(c, it, active, size, font)
			} else {
				tab = tabsLineTab(c, it, active, size, font)
			}
			if tab.Clicked() && !it.Disabled && *selected != i {
				*selected = i
				if cfg.onChange != nil {
					cfg.onChange(i)
				}
			}
		}
	})
	return nav
}

// tabsLineTab 线型页签：内边距 12px 0（小 8 / 大 16），选中项主色 + 2px 下划线，
// 悬停 colorPrimaryHover、按下 colorPrimaryActive、禁用 colorTextDisabled。
func tabsLineTab(c *ui.Context, it TabItem, active bool, size internal.SizeKind, font float32) ui.Element {
	t := c.Theme()
	padY := t.Space(3)
	switch size {
	case internal.SizeSmall:
		padY = t.Space(2)
	case internal.SizeLarge:
		padY = t.Space(4)
	}
	tab := ui.ButtonBase(c).Padding(padY, 0, 0, 0).
		Disabled(it.Disabled).DimDisabled(false).Cursor(tabCursor(it.Disabled))
	color := tabColor(t, tab, it, active)
	tab.Children(func() {
		col := ui.Column(c)
		col.Children(func() {
			tabsLabel(c, it, font, color)
			// 墨条（ink-bar）贴导航底线：绝对定位在页签底部，压住导航的 1px 底线
			// （antd .ant-tabs-ink-bar 位于 nav 底边，而不是文字正下方）。
			bar := ui.Box(c).Height(t.Space(0.5))
			if active {
				bar.Background(t.Accent)
			} else {
				bar.Background(ui.Transparent)
			}
			bar.Children(func() {})
			bar.Absolute().Bottom(-1).Left(0).Right(0)
		})
	})
	return tab
}

// tabsCardTab 卡片型页签：高 40（小 32 / 大 48）、圆角 8、描边 colorBorderSecondary、
// 底色 colorFillAlter；选中项容器底色 + 主色文字，并以高度补 2px 压住导航底线。
func tabsCardTab(c *ui.Context, it TabItem, active bool, size internal.SizeKind, font float32) ui.Element {
	t := c.Theme()
	h := internal.ControlHeight(t, internal.SizeLarge) // controlHeightLG 40
	padX := t.Space(4)
	switch size {
	case internal.SizeSmall:
		h = internal.ControlHeight(t, internal.SizeMiddle)
		padX = t.Space(2)
	case internal.SizeLarge:
		h = t.Space(12)
	}
	tab := ui.ButtonBase(c).Height(h).Padding(0, padX).
		Border(1, internal.BorderSecondary(t)).BorderWidth(1, 1, 0, 1).
		Radius(internal.ControlRadius(t, internal.SizeLarge), internal.ControlRadius(t, internal.SizeLarge), 0, 0).
		Disabled(it.Disabled).DimDisabled(false).Cursor(tabCursor(it.Disabled))
	if active {
		tab.Background(t.Surface)
	} else {
		tab.Background(internal.FillAlter(t))
	}
	color := tabColor(t, tab, it, active)
	tab.Children(func() {
		tabsLabel(c, it, font, color)
		if active {
			// antd 选中卡片页签 border-bottom-color: colorBgContainer：所有页签同高，
			// 用 1px 容器色盖住导航底线（不再把选中项加高 2px，避免顶边锯齿）。
			cover := ui.Box(c).Height(t.Space(0.25)).Background(t.Surface)
			cover.Absolute().Bottom(-1).Left(0).Right(0)
			cover.Children(func() {})
		}
	})
	return tab
}

// tabsVertical 左侧竖向页签（antd tabPosition="left"）：项内边距 8px 16px、居中文字、
// 项间距 16、右侧 2px 指示条；导航右侧 1px colorBorderSecondary。
func tabsVertical(c *ui.Context, selected *int, items []TabItem, cfg *tabsConfig, font float32) ui.Element {
	t := c.Theme()
	// 导航宽度随最宽页签（最小 40 = controlHeight × 1.25）且不参与收缩（antd flex: none）；
	// 右侧 1px colorBorderSecondary。
	col := ui.Column(c).Shrink(0).
		Border(1, internal.SplitColor(t)).BorderWidth(0, 1, 0, 0). // antd .ant-tabs-nav::before：各方位统一 colorSplit（此前误用 colorBorder）
		MinWidth(t.Space(10))
	col.Children(func() {
		for i, it := range items {
			active := i == *selected
			tab := ui.ButtonBase(c).FillWidth().Padding(t.Space(2), t.Space(4)).
				Disabled(it.Disabled).DimDisabled(false).Cursor(tabCursor(it.Disabled))
			if i > 0 {
				tab.MarginTop(t.Space(4))
			}
			if tab.Hovered() && !it.Disabled && !active {
				tab.Background(internal.FillTertiary(t))
			}
			color := tabColor(t, tab, it, active)
			tab.Children(func() {
				tabsLabel(c, it, font, color)
				if active {
					// 右侧 2px 指示条（antd 竖向 ink-bar）。
					ui.Box(c).Absolute().Right(0).Top(0).Bottom(0).Width(t.Space(0.5)).Background(t.Accent)
				}
			})
			if tab.Clicked() && !it.Disabled && *selected != i {
				*selected = i
				if cfg.onChange != nil {
					cfg.onChange(i)
				}
			}
		}
	})
	return col
}

// tabColor 页签文字在各状态下的颜色（antd itemColor / itemHoverColor /
// itemActiveColor / itemSelectedColor / colorTextDisabled）。
func tabColor(t *ui.Theme, tab ui.Element, it TabItem, active bool) ui.Color {
	switch {
	case it.Disabled:
		return internal.TextDisabled(t)
	case active:
		return t.Accent
	case tab.Pressed():
		return ActiveColor(t, t.Accent)
	case tab.Hovered():
		return HoverColor(t, t.Accent)
	}
	return t.Text
}

// tabsLabel 渲染「图标 + 文字」：图标与文字间距 8px（antd tab-icon marginInlineEnd）。
func tabsLabel(c *ui.Context, it TabItem, font float32, color ui.Color) {
	row := ui.Row(c).Gap(c.Theme().Space(2)).AlignItems(ui.Center)
	row.Children(func() {
		if it.Icon != "" {
			Icon(c, it.Icon, IconSizeDIP(internal.FontText(c.Theme(), 1.0)), IconColor(color))
		}
		ui.Text(c, it.Label).TextColor(color).FontSize(font).SingleLine()
	})
}
