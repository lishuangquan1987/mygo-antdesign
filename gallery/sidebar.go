package main

import (
	"github.com/egoist/mygo/ui"
	"github.com/lishuangquan1987/mygo-antdesign/ant"
	samples "github.com/lishuangquan1987/mygo-antdesign/samples"
)

// sidebar 左侧：品牌、搜索、分类目录与统计。
func (g *Gallery) sidebar(c *ui.Context) {
	t := c.Theme()
	// 侧栏宽度随密度缩放，但不低于 232 DIP：紧凑档（Space = 3）下 192px 会把
	// 「大文本缓冲输入 TextInputBuffer」这类长条目截成省略号。
	sideW := t.Space(64)
	if sideW < 232 {
		sideW = 232
	}
	side := ui.Column(c).Width(sideW).FillHeight().
		Background(t.Surface).
		Border(1, t.Border).BorderWidth(0, 1, 0, 0)

	side.Children(func() {
		// 品牌区：Logo 标 + 双色字标 + 副标语。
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

		// 搜索框：复用库自身的 Input（antd Input 规范：容器底描边、
		// 聚焦主色描边 + 2px 焦点环），前缀搜索图标，后缀 allowClear。
		// 宽度用显式值（侧栏 Space(64) - 左右各 Space(4)）：
		// FillWidth 百分比按父容器全宽解析，Margin/Padding 都约束不住，
		// 会右侧溢出、边框压到分隔线。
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
		).Width(sideW-t.Space(8)).Margin(0, t.Space(4)) // 侧栏宽 - 左右各 Space(4)

		// 目录。顶部留白 Space(2)：搜索框与「组件总览」之间需要呼吸空间，
		// 否则首条目贴着输入框下沿。底部留白（Padding 第四参即下边距）：
		// 滚到底时最后一项与统计区分隔线之间留出呼吸空间。
		ui.Scroll(c).Fill().Grow(1).Children(func() {
			nav := ui.Column(c).FillWidth().
				Padding(t.Space(2), t.Space(1), t.Space(3), t.Space(1)).
				Gap(t.Space(0.5))
			nav.Children(func() {
				filtered := g.filtered()

				// 「组件总览」入口固定在目录最上方。
				g.navItem(c, homeName, homeName == g.selected)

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
					g.categoryHead(c, cat, len(group))
					if g.collapsed[cat] {
						continue
					}
					for _, p := range group {
						g.navItem(c, p.Name, p.Name == g.selected)
					}
				}
			})
		})

		// 底部统计。
		footer := ui.Column(c).FillWidth().
			Padding(t.Space(3), t.Space(5)).
			Gap(t.Space(0.5)).
			Border(1, t.Border).BorderWidth(1, 0, 0, 0)
		footer.Children(func() {
			ui.Textf(c, "%d 个控件 · %d 个示例", len(samples.Pages()), samples.FragmentCount()).
				TextColor(t.TextMuted).FontSize(fontAt(t, 0.7))
			ui.Text(c, "MIT License · "+version).TextColor(t.TextMuted).FontSize(fontAt(t, 0.7))
		})
	})
}

// categoryHead 侧栏分类标题：可点击折叠/展开（antd Menu 子菜单样式，
// 箭头指示状态，hover 浅底）。
func (g *Gallery) categoryHead(c *ui.Context, cat samples.Category, n int) {
	t := c.Theme()
	folded := g.collapsed[cat]
	head := ui.ButtonBase(c).FillWidth().
		Height(t.Space(7)).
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
func (g *Gallery) navItem(c *ui.Context, name string, selected bool) {
	t := c.Theme()
	item := ui.ButtonBase(c).FillWidth().
		Height(t.Space(10)).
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
	}
}
