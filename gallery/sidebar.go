package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lishuangquan1987/mygo-antdesign/ant"
	samples "github.com/lishuangquan1987/mygo-antdesign/samples"
)

// sidebarWidth 侧栏内容宽度：随密度缩放但不低于 232 DIP（紧凑档 Space=3 下
// 192px 会把「大文本缓冲输入 TextInputBuffer」这类长条目截成省略号）。
func sidebarWidth(t *ui.Theme) float32 {
	w := t.Space(64)
	if w < 232 {
		w = 232
	}
	return w
}

// sidebar 宽屏左侧栏：品牌 + 搜索 + 分类目录（自身滚动）+ 统计。
func (g *Gallery) sidebar() {
	c := ui.Current()
	t := c.Theme()
	sideW := sidebarWidth(t)
	// TODO(mygo 1.0): .Width(sideW) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	side := ui.Column().Style(s.Width(sideW), s.Height(s.Fill), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.
		Border))

	side.Children(func() {
		g.sidebarBrand()
		g.sidebarSearch(sideW)
		// 目录独占剩余高度并自身滚动；抽屉版不套这层 Scroll，避免双滚动条。
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Grow(1)).Children(func() {
			g.sidebarNavItems(nil, false)
		})
		g.sidebarFooter()
	})
}

// drawerSidebarBody 窄屏抽屉里的侧栏内容：与宽屏侧栏共用品牌/搜索/目录/统计，
// 但不套内层 Scroll——抽屉自身已提供滚动容器。width 为抽屉内容区可用宽度
// （已扣掉抽屉内边距）。点任意导航项后自动关抽屉（afterPick）。
// 触屏版（touch=true）：导航项与分类头的触控高度加大到 44 / 36px——抽屉只
// 在手机上出现，桌面侧栏不受影响。
func (g *Gallery) drawerSidebarBody(width float32) {
	g.sidebarBrand()
	g.sidebarSearch(width)
	g.sidebarNavItems(func() { g.navOpen = false }, true)
	g.sidebarFooter()
}

// sidebarBrand 品牌区：Logo 标 + 双色字标 + 副标语。
func (g *Gallery) sidebarBrand() {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	brand := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(5), t.Space(4), t.Space(4), t.Space(4)), s.Gap(t.Space(2)))
	brand.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.Row().Style(s.Align(s.Center), s.Gap(t.Space(2)))
		row.Children(func() {
			// TODO(mygo 1.0): .Size(t.Space(7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Radius(t.Radius + t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			logo := ui.Column().Style(s.Width(t.Space(7)), s.Height(t.Space(7)), s.Radius(t.Radius+t.Space(0.5)), s.Background(s.Palette.
				Accent), s.Align(s.Center), s.Justify(s.Center))
			logo.Children(func() {
				ant.Icon(ant.Appstore, ant.IconSizeDIP(t.Space(4)), ant.IconColor(s.Hex("#fff")))
			})
			// TODO(mygo 1.0): .FontSize(t.Rem(1.21)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("mygo").Style(s.FontWeight(700), s.FontSize(t.Rem(1.21)), s.TextColor(s.Palette.Text))
			// TODO(mygo 1.0): .FontSize(t.Rem(1.21)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("antdesign").Style(s.FontWeight(700), s.FontSize(t.Rem(1.21)), s.TextColor(s.Palette.Accent))
		})
		ui.Text("Ant Design · MyGo 原生 UI").Style(s.TextColor(s.Palette.TextMuted), s.FontSize(fontAt(t, 0.72)))
	})
}

// sidebarSearch 侧栏搜索框。width 为可用宽度：MyGo 的 FillWidth 按父容器全宽
// 解析，Margin/Padding 都约束不住，会右侧溢出、边框压到分隔线，故用显式值。
func (g *Gallery) sidebarSearch(width float32) {
	c := ui.Current()
	t := c.Theme()
	ant.TextInput(&g.query,
		ant.InputPrefix(func() {
			ant.Icon(ant.Search, ant.IconSizeDIP(t.Space(4)), ant.IconColor(s.Palette.TextMuted))
			// TODO(mygo 1.0): .Width(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			pad := ui.Box().Style(s.Width(t.Space(1)))
			pad.Children(func() {})
		}),
		ant.InputSuffix(func() {
			if g.query == "" {
				return
			}
			// TODO(mygo 1.0): .Size(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Radius(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			clr := ui.ButtonBase().Style(s.Width(t.Space(4)), s.Height(t.Space(4)), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Space(2))).Label("清空搜索")
			clr.Children(func() {
				ant.Icon(ant.Close, ant.IconSizeDIP(t.Space(2.5)), ant.IconColor(s.Palette.TextMuted))
			})
			// TODO(mygo 1.0): this handler changes g.query, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			clr.OnClick(func() {
				g.query = ""
			})
		}),
		ant.Placeholder("搜索控件 / 分类"),
		ant.AriaLabel("搜索控件"),
	).Width(width-t.Space(8)).Margin(0, t.Space(4)) // 侧栏宽 - 左右各 Space(4)
}

// sidebarNavItems 分类目录：顶部「组件总览」固定项 + 按类别分组的控件项。
// 不含滚动容器，宽屏侧栏与窄屏抽屉共用。afterPick 非 nil 时点选后回调（关抽屉）。
// touch 为 true（抽屉）时分类头与导航项按触屏尺寸渲染。
func (g *Gallery) sidebarNavItems(afterPick func(), touch bool) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	nav := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(1), t.Space(3), t.Space(1)), s.Gap(t.Space(0.5)))
	nav.Children(func() {
		filtered := g.filtered()

		// 「组件总览」入口固定在目录最上方。
		g.navItem(homeName, homeName == g.selected, afterPick, touch)

		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if len(filtered) == 0 {
			// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			empty := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(4), t.Space(2)), s.Gap(t.Space(1)))
			empty.Children(func() {
				ui.Text("未找到匹配的控件").Style(s.TextColor(s.Palette.TextMuted), s.FontSize(fontAt(t, 0.86)))
				ui.Text("试试「Button」「表格」「反馈」").Style(s.TextColor(s.Palette.TextMuted), s.FontSize(fontAt(t, 0.72)))
			})
			return
		}
		for _, cat := range samples.CategoryOrder {
			var group []samples.ControlPage
			for _, p := range filtered {
				if p.Category == cat {
					group = append(group, p)
				}
			}
			if len(group) == 0 {
				continue
			}
			g.categoryHead(cat, len(group), touch)
			if g.collapsed[cat] {
				continue
			}
			for _, p := range group {
				g.navItem(p.Name, p.Name == g.selected, afterPick, touch)
			}
		}
	})
}

// sidebarFooter 底部统计。
func (g *Gallery) sidebarFooter() {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	footer := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(3), t.Space(5)), s.Gap(t.Space(0.5)), s.BorderWidth(1), s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.
		Border))
	footer.Children(func() {
		ui.Textf("%d 个控件 · %d 个示例", len(samples.Pages()), samples.FragmentCount()).
			Style(s.TextColor(s.Palette.TextMuted), s.FontSize(fontAt(t, 0.7)))
		ui.Text("MIT License · "+version).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(fontAt(t, 0.7)))
	})
}

// categoryHead 侧栏分类标题：可点击折叠/展开（antd Menu 子菜单样式，
// 箭头指示状态，hover 浅底）。touch 为 true（抽屉）时高度 36px（桌面 28px）
// ——分类头也是触控目标，28px 在手机上点不中。
func (g *Gallery) categoryHead(cat samples.Category, n int, touch bool) {
	c := ui.Current()
	t := c.Theme()
	folded := g.collapsed[cat]
	h := t.Space(7)
	if touch {
		h = t.Space(9)
	}
	// TODO(mygo 1.0): .Height(h) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(t.Radius + t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	head := ui.ButtonBase().Style(s.Width(s.Fill), s.Height(h), s.Padding(0, t.Space(3)), s.Radius(t.Radius+t.Space(0.5)), s.Align(s.Center), s.Gap(t.Space(1))) // 折叠箭头与标题文字之间留 4px（此前贴在一起）
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if head.Hovered() {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		head.Background(s.Palette.SurfaceHover)
	}
	head.Children(func() {
		arrow := ant.Down
		if folded {
			arrow = ant.Right
		}
		ant.Icon(arrow, ant.IconSizeDIP(t.Space(3)), ant.IconColor(s.Palette.TextMuted))
		ui.Textf("%s %d", string(cat), n).
			Style(s.TextColor(s.Palette.TextMuted), s.FontSize(fontAt(t, 0.75)), s.FontWeight(600), s.SingleLine(true), s.Grow(1))
	})
	// TODO(mygo 1.0): this handler changes g.collapsed, g.collapsed[cat], which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	head.OnClick(func() {
		if g.collapsed == nil {
			g.collapsed = make(map[samples.Category]bool)
		}
		g.collapsed[cat] = !g.collapsed[cat]
	})
}

// navItem 侧栏目录里的一项（对齐 antd Menu：40px 项高、8px 圆角、
// 选中浅主色底 + 主色文字，hover 出浅填充；文案「中文名 英文名」）。
// after 非 nil 时点选后回调（窄屏抽屉用它关闭自己）。touch 为 true（抽屉）
// 时项高 44px（Apple HIG / Material 触控标准；桌面鼠标 40px 够用）。
func (g *Gallery) navItem(name string, selected bool, after func(), touch bool) {
	c := ui.Current()
	t := c.Theme()
	h := t.Space(10)
	if touch {
		h = t.Space(11)
	}
	// TODO(mygo 1.0): .Height(h) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(t.Radius + t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	item := ui.ButtonBase().Style(s.Width(s.Fill), s.Height(h), s.Padding(0, t.Space(3)), s.Radius(t.Radius+t.Space(0.5)), s.Align(s.Center), s.Justify(s.Start), s.Gap(t.Space(1)))
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if selected {
		// antd Menu 选中底 controlItemBgActive = colorPrimaryBg（主色浅底），
		// 比 MyGo 默认 Selection（25% 主色）更浅，主色文字对比度更高。
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		item.Background(ant.SelectionBg(t))
		// 切页后的那一帧把选中项滚入视野（搜索 / 深链 / 上一页下一页导航时
		// 选中项可能在目录首屏之外）；只在切换帧调用，否则用户无法手动滚离。
		if g.revealed != name {
			// 居中滚入：默认的「最小滚动」会把选中项贴到搜索框下沿（上方的
			// 顶部留白被滚走、上一条目露出半行残影）。
			// TODO(mygo 1.0): ScrollIntoViewOptions has one Align for both axes in 1.0 (zero: as little as shows it): Inline was left out
			item.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center})
			g.revealed = name
		}
	} else if item.Hovered() {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		item.Background(s.Palette.SurfaceHover)
	}
	item.Children(func() {
		// TODO(mygo 1.0): .TextColor(map[bool]s.Color{true: s.Palette.Accent, false: s.Palette.Text}[selected]) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(samples.PageZh(name)).
			Style(s.TextColor(map[bool]s.Color{true: s.Palette.Accent, false: s.Palette.Text}[selected]), s.FontSize(fontAt(t, 0.9)), s.SingleLine(true))
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if name != homeName {
			// TODO(mygo 1.0): .TextColor(map[bool]s.Color{true: s.Palette.Accent, false: s.Palette.TextMuted}[selected]) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(name).
				Style(s.TextColor(map[bool]s.Color{true: s.Palette.Accent, false: s.Palette.TextMuted}[selected]), s.FontSize(fontAt(t, 0.72)), s.SingleLine(true), s.Grow(1))
		}
	})
	// TODO(mygo 1.0): this handler changes g.selected, g.codeTab, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	item.OnClick(func() {
		g.selected = name
		g.codeTab = 0
		writeHashPage(name) // wasm 在线预览：深链同步（桌面为 no-op）
		if after != nil {
			after()
		}
	})
}
