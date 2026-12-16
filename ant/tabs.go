package ant

import (
	"github.com/egoist/mygo/style"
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
func Tabs(selected *int, items []TabItem, opts ...TabsOption) ui.Element {
	cfg := &tabsConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	return tabsBuild(selected, items, cfg)
}

// tabsBuild 实现 Tabs（antd 6.7.2 components/tabs/style）：横向线型 / 卡片型与左侧
// 竖向三种导航；内容面板由调用方按 *selected 自行渲染。
func tabsBuild(selected *int, items []TabItem, cfg *tabsConfig) ui.Element {
	c := ui.Current()
	t := c.Theme()
	size := cfg.size
	font := internal.ControlFont(t, size)
	if cfg.vertical && !cfg.card {
		return tabsVertical(selected, items, cfg, font)
	}

	// 导航：底部 1px colorBorderSecondary；线型页签间距 32，卡片型间距 2（cardGutter）。
	nav := ui.Row().Style(style.Width(style.Fill), style.Align(style.End), style.BorderWidth(1), style.BorderWidth(0, 0, 1, 0), style.BorderColor(internal.BorderSecondary(t)))
	if cfg.card {
		// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
		nav.Gap(t.Space(0.5))
	} else {
		// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
		nav.Gap(t.Space(8))
	}
	if cfg.centered {
		// TODO(mygo 1.0): .Justify is an attribute now: put s.Justify(…) in the element's Style, given a signal or a function of the state
		nav.Justify(style.Center)
	}
	nav.Children(func() {
		for i, it := range items {
			active := i == *selected
			var tab ui.Element
			if cfg.card {
				tab = tabsCardTab(it, active, size, font)
			} else {
				tab = tabsLineTab(it, active, size, font)
			}
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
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
func tabsLineTab(it TabItem, active bool, size internal.SizeKind, font float32) ui.Element {
	c := ui.Current()
	t := c.Theme()
	padY := t.Space(3)
	switch size {
	case internal.SizeSmall:
		padY = t.Space(2)
	case internal.SizeLarge:
		padY = t.Space(4)
	}
	// TODO(mygo 1.0): .Padding(padY) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	tab := ui.ButtonBase().Style(style.Padding(padY, 0, 0, 0))
	color := tabColor(t, tab, it, active)
	tab.Children(func() {
		col := ui.Column()
		col.Children(func() {
			tabsLabel(it, font, color)
			// 墨条（ink-bar）贴导航底线：绝对定位在页签底部，压住导航的 1px 底线
			// （antd .ant-tabs-ink-bar 位于 nav 底边，而不是文字正下方）。
			// TODO(mygo 1.0): .Height(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			bar := ui.Box().Style(style.Height(t.Space(0.5)))
			if active {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				bar.Background(style.Palette.Accent)
			} else {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				bar.Background(style.Transparent)
			}
			bar.Children(func() {})
			// TODO(mygo 1.0): .Right is an attribute now: put s.Right(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Bottom is an attribute now: put s.Bottom(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Absolute is an attribute now: put s.Position(s.Absolute) in the element's Style, given a signal or a function of the state
			bar.Absolute().Bottom(-1).Left(0).Right(0)
		})
	})
	return tab
}

// tabsCardTab 卡片型页签：高 40（小 32 / 大 48）、圆角 8、描边 colorBorderSecondary、
// 底色 colorFillAlter；选中项容器底色 + 主色文字，并以高度补 2px 压住导航底线。
func tabsCardTab(it TabItem, active bool, size internal.SizeKind, font float32) ui.Element {
	c := ui.Current()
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
	// TODO(mygo 1.0): .Padding(padX) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	tab := ui.ButtonBase().Style(style.Height(h), style.Padding(0, padX), style.BorderWidth(1), style.BorderWidth(1, 1, 0, 1), style.BorderColor(internal.BorderSecondary(t)), style.Radius(internal.ControlRadius(t, internal.SizeLarge), internal.ControlRadius(t, internal.SizeLarge), 0, 0))
	if active {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		tab.Background(style.Palette.Surface)
	} else {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		tab.Background(internal.FillAlter(t))
	}
	color := tabColor(t, tab, it, active)
	tab.Children(func() {
		tabsLabel(it, font, color)
		if active {
			// antd 选中卡片页签 border-bottom-color: colorBgContainer：所有页签同高，
			// 用 1px 容器色盖住导航底线（不再把选中项加高 2px，避免顶边锯齿）。
			// TODO(mygo 1.0): .Height(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			cover := ui.Box().Style(style.Height(t.Space(0.25)), style.Background(style.Palette.Surface))
			// TODO(mygo 1.0): .Right is an attribute now: put s.Right(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Bottom is an attribute now: put s.Bottom(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Absolute is an attribute now: put s.Position(s.Absolute) in the element's Style, given a signal or a function of the state
			cover.Absolute().Bottom(-1).Left(0).Right(0)
			cover.Children(func() {})
		}
	})
	return tab
}

// tabsVertical 左侧竖向页签（antd tabPosition="left"）：项内边距 8px 16px、居中文字、
// 项间距 16、右侧 2px 指示条；导航右侧 1px colorBorderSecondary。
func tabsVertical(selected *int, items []TabItem, cfg *tabsConfig, font float32) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// 导航宽度随最宽页签（最小 40 = controlHeight × 1.25）且不参与收缩（antd flex: none）；
	// 右侧 1px colorBorderSecondary。
	// TODO(mygo 1.0): .MinWidth(t.Space(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(style.NoShrink(true), style.BorderWidth(1), style.BorderWidth(0, 1, 0, 0), style.BorderColor(internal.SplitColor(t)), style.MinWidth(t.Space(10)))
	col.Children(func() {
		for i, it := range items {
			active := i == *selected
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			tab := ui.ButtonBase().Style(style.Width(style.Fill), style.Padding(t.Space(2), t.Space(4)))
			if i > 0 {
				// TODO(mygo 1.0): .MarginTop is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
				tab.MarginTop(t.Space(4))
			}
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if tab.Hovered() && !it.Disabled && !active {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				tab.Background(internal.FillTertiary(t))
			}
			color := tabColor(t, tab, it, active)
			tab.Children(func() {
				tabsLabel(it, font, color)
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if active {
					// 右侧 2px 指示条（antd 竖向 ink-bar）。
					// TODO(mygo 1.0): .Width(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Style(style.Position(style.Absolute), style.Right(0), style.Top(0), style.Bottom(0), style.Width(t.Space(0.5)), style.Background(style.Palette.Accent))
				}
			})
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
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
func tabColor(t *ui.Theme, tab ui.Element, it TabItem, active bool) style.Color {
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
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
func tabsLabel(it TabItem, font float32, color style.Color) {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(style.Gap(c.Theme().Space(2)), style.Align(style.Center))
	row.Children(func() {
		if it.Icon != "" {
			Icon(it.Icon, IconSizeDIP(internal.FontText(c.Theme(), 1.0)), IconColor(color))
		}
		ui.Text(it.Label).Style(style.TextColor(color), style.FontSize(font), style.SingleLine(true))
	})
}
