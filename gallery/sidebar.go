package main

import (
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
func (g *Gallery) sidebar(c *ui.Context) {
	t := c.Theme()
	sideW := sidebarWidth(t)
	side := ui.Column(c).Width(sideW).FillHeight().
		Background(t.Surface).
		Border(1, t.Border).BorderWidth(0, 1, 0, 0)

	side.Children(func() {
		g.sidebarBrand(c)
		g.sidebarSearch(c, sideW)
		// 目录独占剩余高度并自身滚动；抽屉版不套这层 Scroll，避免双滚动条。
		ui.Scroll(c).Fill().Grow(1).Children(func() {
			g.sidebarNavItems(c, nil, false)
		})
		g.sidebarFooter(c)
	})
}

// drawerSidebarBody 窄屏抽屉里的侧栏内容：与宽屏侧栏共用品牌/搜索/目录/统计，
// 但不套内层 Scroll——抽屉自身已提供滚动容器。width 为抽屉内容区可用宽度
// （已扣掉抽屉内边距）。点任意导航项后自动关抽屉（afterPick）。
// 触屏版（touch=true）：导航项与分类头的触控高度加大到 44 / 36px——抽屉只
// 在手机上出现，桌面侧栏不受影响。
func (g *Gallery) drawerSidebarBody(c *ui.Context, width float32) {
	g.sidebarBrand(c)
	g.sidebarSearch(c, width)
	g.sidebarNavItems(c, func() { g.navOpen = false }, true)
	g.sidebarFooter(c)
}

// sidebarBrand 品牌区：Logo 标 + 双色字标 + 副标语。
func (g *Gallery) sidebarBrand(c *ui.Context) {
	t := c.Theme()
	brand := ui.Column(c).FillWidth().
		Padding(t.Space(5), t.Space(4), t.Space(4), t.Space(4)).
		Gap(t.Space(2))
	brand.Children(func() {
		row := ui.Row(c).AlignItems(ui.Center).Gap(t.Space(2))
		row.Children(func() {
			logo := ui.Column(c).Size(t.Space(7), t.Space(7)).
				Radius(t.Radius + t.Space(0.5)).
				Background(t.Accent).
				Center()
			logo.Children(func() {
				ant.Icon(c, ant.Appstore, ant.IconSizeDIP(t.Space(4)), ant.IconColor(ui.Hex("#fff")))
			})
			ui.Text(c, "mygo").FontWeight(700).FontSize(t.Rem(1.21)).TextColor(t.Text)
			ui.Text(c, "antdesign").FontWeight(700).FontSize(t.Rem(1.21)).TextColor(t.Accent)
		})
		ui.Text(c, "Ant Design · MyGo 原生 UI").TextColor(t.TextMuted).FontSize(fontAt(t, 0.72))
	})
}

// sidebarSearch 侧栏搜索框。width 为可用宽度：MyGo 的 FillWidth 按父容器全宽
// 解析，Margin/Padding 都约束不住，会右侧溢出、边框压到分隔线，故用显式值。
func (g *Gallery) sidebarSearch(c *ui.Context, width float32) {
	t := c.Theme()
	ant.TextInput(c, &g.query,
		ant.InputPrefix(func() {
			ant.Icon(c, ant.Search, ant.IconSizeDIP(t.Space(4)), ant.IconColor(t.TextMuted))
			pad := ui.Box(c).Width(t.Space(1))
			pad.Children(func() {})
		}),
		ant.InputSuffix(func() {
			if g.query == "" {
				return
			}
			clr := ui.ButtonBase(c).Size(t.Space(4), t.Space(4)).Center().Radius(t.Space(2)).Label("清空搜索")
			clr.Children(func() {
				ant.Icon(c, ant.Close, ant.IconSizeDIP(t.Space(2.5)), ant.IconColor(t.TextMuted))
			})
			if clr.Clicked() {
				g.query = ""
			}
		}),
		ant.Placeholder("搜索控件 / 分类"),
		ant.AriaLabel("搜索控件"),
	).Width(width-t.Space(8)).Margin(0, t.Space(4)) // 侧栏宽 - 左右各 Space(4)
}

// sidebarNavItems 分类目录：顶部「组件总览」固定项 + 按类别分组的控件项。
// 不含滚动容器，宽屏侧栏与窄屏抽屉共用。afterPick 非 nil 时点选后回调（关抽屉）。
// touch 为 true（抽屉）时分类头与导航项按触屏尺寸渲染。
func (g *Gallery) sidebarNavItems(c *ui.Context, afterPick func(), touch bool) {
	t := c.Theme()
	nav := ui.Column(c).FillWidth().
		Padding(t.Space(2), t.Space(1), t.Space(3), t.Space(1)).
		Gap(t.Space(0.5))
	nav.Children(func() {
		filtered := g.filtered()

		// 「组件总览」入口固定在目录最上方。
		g.navItem(c, homeName, homeName == g.selected, afterPick, touch)

		if len(filtered) == 0 {
			empty := ui.Column(c).FillWidth().Padding(t.Space(4), t.Space(2)).Gap(t.Space(1))
			empty.Children(func() {
				ui.Text(c, "未找到匹配的控件").TextColor(t.TextMuted).FontSize(fontAt(t, 0.86))
				ui.Text(c, "试试「Button」「表格」「反馈」").TextColor(t.TextMuted).FontSize(fontAt(t, 0.72))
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
			g.categoryHead(c, cat, len(group), touch)
			if g.collapsed[cat] {
				continue
			}
			for _, p := range group {
				g.navItem(c, p.Name, p.Name == g.selected, afterPick, touch)
			}
		}
	})
}

// sidebarFooter 底部统计。
func (g *Gallery) sidebarFooter(c *ui.Context) {
	t := c.Theme()
	footer := ui.Column(c).FillWidth().
		Padding(t.Space(3), t.Space(5)).
		Gap(t.Space(0.5)).
		Border(1, t.Border).BorderWidth(1, 0, 0, 0)
	footer.Children(func() {
		ui.Textf(c, "%d 个控件 · %d 个示例", len(samples.Pages()), samples.FragmentCount()).
			TextColor(t.TextMuted).FontSize(fontAt(t, 0.7))
		ui.Text(c, "MIT License · "+version).TextColor(t.TextMuted).FontSize(fontAt(t, 0.7))
	})
}

// categoryHead 侧栏分类标题：可点击折叠/展开（antd Menu 子菜单样式，
// 箭头指示状态，hover 浅底）。touch 为 true（抽屉）时高度 36px（桌面 28px）
// ——分类头也是触控目标，28px 在手机上点不中。
func (g *Gallery) categoryHead(c *ui.Context, cat samples.Category, n int, touch bool) {
	t := c.Theme()
	folded := g.collapsed[cat]
	h := t.Space(7)
	if touch {
		h = t.Space(9)
	}
	head := ui.ButtonBase(c).FillWidth().
		Height(h).
		Padding(0, t.Space(3)).
		Radius(t.Radius + t.Space(0.5)).
		AlignItems(ui.Center).
		Gap(t.Space(1)) // 折叠箭头与标题文字之间留 4px（此前贴在一起）
	if head.Hovered() {
		head.Background(t.SurfaceHover)
	}
	head.Children(func() {
		arrow := ant.Down
		if folded {
			arrow = ant.Right
		}
		ant.Icon(c, arrow, ant.IconSizeDIP(t.Space(3)), ant.IconColor(t.TextMuted))
		ui.Textf(c, "%s %d", string(cat), n).
			TextColor(t.TextMuted).FontSize(fontAt(t, 0.75)).FontWeight(600).
			SingleLine().Grow(1)
	})
	if head.Clicked() {
		if g.collapsed == nil {
			g.collapsed = make(map[samples.Category]bool)
		}
		g.collapsed[cat] = !g.collapsed[cat]
	}
}

// navItem 侧栏目录里的一项（对齐 antd Menu：40px 项高、8px 圆角、
// 选中浅主色底 + 主色文字，hover 出浅填充；文案「中文名 英文名」）。
// after 非 nil 时点选后回调（窄屏抽屉用它关闭自己）。touch 为 true（抽屉）
// 时项高 44px（Apple HIG / Material 触控标准；桌面鼠标 40px 够用）。
func (g *Gallery) navItem(c *ui.Context, name string, selected bool, after func(), touch bool) {
	t := c.Theme()
	h := t.Space(10)
	if touch {
		h = t.Space(11)
	}
	item := ui.ButtonBase(c).FillWidth().
		Height(h).
		Padding(0, t.Space(3)).
		Radius(t.Radius + t.Space(0.5)).
		AlignItems(ui.Center).
		// ButtonBase 默认居中：条目必须左对齐，「组件总览」这类无英文名
		// 的单行条目才不会被居中成标题。
		Justify(ui.Start).
		Gap(t.Space(1))
	if selected {
		// antd Menu 选中底 controlItemBgActive = colorPrimaryBg（主色浅底），
		// 比 MyGo 默认 Selection（25% 主色）更浅，主色文字对比度更高。
		item.Background(ant.SelectionBg(t))
		// 切页后的那一帧把选中项滚入视野（搜索 / 深链 / 上一页下一页导航时
		// 选中项可能在目录首屏之外）；只在切换帧调用，否则用户无法手动滚离。
		if g.revealed != name {
			// 居中滚入：默认的「最小滚动」会把选中项贴到搜索框下沿（上方的
			// 顶部留白被滚走、上一条目露出半行残影）。
			item.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollCenter, Inline: ui.ScrollNearest})
			g.revealed = name
		}
	} else if item.Hovered() {
		item.Background(t.SurfaceHover)
	}
	item.Children(func() {
		ui.Text(c, samples.PageZh(name)).
			TextColor(map[bool]ui.Color{true: t.Accent, false: t.Text}[selected]).
			FontSize(fontAt(t, 0.9)).
			SingleLine()
		if name != homeName {
			ui.Text(c, name).
				TextColor(map[bool]ui.Color{true: t.Accent, false: t.TextMuted}[selected]).
				FontSize(fontAt(t, 0.72)).
				SingleLine().Grow(1)
		}
	})
	if item.Clicked() {
		g.selected = name
		g.codeTab = 0
		writeHashPage(name) // wasm 在线预览：深链同步（桌面为 no-op）
		if after != nil {
			after()
		}
	}
}
