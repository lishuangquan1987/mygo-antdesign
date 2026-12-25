package main

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	samples "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
)

// sidebarWidth 侧栏内容宽度：随密度缩放但不低于 232 DIP（紧凑档 Space=3 下
// 192px 会把「大文本缓冲输入 TextInputBuffer」这类长条目截成省略号）。
func sidebarWidth(t *ui.Theme) float32 {
	w := t.Space(64)
	// 「大」尺寸下 Space(64)=320，会把 960–1280 宽的示例区压得过窄、工具条
	// 被截断；封顶 280 仍能容纳最长条目（紧凑下限 232 同理）。
	if w > 280 {
		w = 280
	}
	if w < 232 {
		w = 232
	}
	return w
}

// sidebar 宽屏左侧栏：品牌 + 搜索 + 分类目录（自身滚动）+ 统计。
func (g *Gallery) sidebar() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	sideW := sidebarWidth(t)
	side := ui.Column().Style(s.Width(sideW), s.Height(s.Fill), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border))

	side.Children(func() {
		g.sidebarSkip()
		g.sidebarBrand()
		g.sidebarSearch(sideW)
		// 目录独占剩余高度并自身滚动；抽屉版不套这层 Scroll，避免双滚动条。
		// 滚动位置存 navScroll：主题切换重建根视图后目录仍停在原处。
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Grow(1)).TrackScroll(g.navScroll).Children(func() {
			g.sidebarNavItems(nil, false)
		})
		g.sidebarFooter()
	})
}

// sidebarSkip 侧栏顶部的键盘「跳到示例内容」入口：第一个 Tab 站，点击后
// 焦点落到首张示例卡的「复制代码」（FocusBind，见 demoCard）。105 个导航项
// 在 Tab 顺序里会把首次到达示例操作的代价抬到上百次 Tab（WCAG 2.4.1）。
func (g *Gallery) sidebarSkip() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	row := ui.Row().Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(4), 0, t.Space(4)), s.Justify(s.End))
	row.Children(func() {
		// 真正的 skip link：平时透明（常驻的可见文字会抢品牌区），键盘 Tab 聚焦
		// 后由 FocusWithin 显示文字与焦点环；仍是第一个 Tab 站。
		link := ui.ButtonBase().Style(s.Height(t.Space(6)), s.Padding(0, t.Space(2)), s.Radius(t.Radius+t.Space(0.5)), s.Opacity(0), s.FocusWithin(s.Opacity(1)), s.Hover(s.Background(s.Palette.SurfaceHover))).Label("跳到示例内容")
		link.Children(func() {
			ui.Text("跳到示例内容").Style(s.TextColor(s.Palette.TextMuted), s.FontSize(fontAt(t, 0.72)), s.SingleLine(true))
		})
		link.OnClick(func() {
			g.skipFocus.Set(1)
		})
	})
}

// drawerSidebarBody 窄屏抽屉里的侧栏内容：品牌 / 搜索固定在顶部，目录独占
// 剩余高度并自身滚动（与宽屏 sidebar() 同构），页脚固定在底部。旧实现整段
// 内容共用抽屉外层滚动：从深页打开抽屉时 ScrollIntoView 会把品牌 + 搜索
// 一起滚出视口，用户找不到搜索入口。width 为抽屉内容区可用宽度（已扣掉
// 抽屉内边距）。点任意导航项后自动关抽屉（afterPick）。
// 触屏版（touch=true）：导航项与分类头的触控高度加大到 44 / 36px——抽屉只
// 在手机上出现，桌面侧栏不受影响。
func (g *Gallery) drawerSidebarBody(width float32) {
	g.sidebarBrand()
	g.sidebarSearch(width)
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Grow(1)).Children(func() {
		g.sidebarNavItems(func() { g.navOpen.Set(false) }, true)
	})
	g.sidebarFooter()
}

// sidebarBrand 品牌区：Logo 标 + 双色字标 + 副标语。
func (g *Gallery) sidebarBrand() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	brand := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(5), t.Space(4), t.Space(4), t.Space(4)), s.Gap(t.Space(2)))
	brand.Children(func() {
		row := ui.Row().Style(s.Align(s.Center), s.Gap(t.Space(2)))
		row.Children(func() {
			logo := ui.Column().Style(s.Width(t.Space(7)), s.Height(t.Space(7)), s.Radius(t.Radius+t.Space(0.5)), s.Background(s.Palette.Accent), s.Align(s.Center), s.Justify(s.Center))
			logo.Children(func() {
				ant.Icon(ant.Appstore, ant.IconSizeDIP(t.Space(4)), ant.IconColor(s.Hex("#fff")))
			})
			ui.Text("mygo").Style(s.FontWeight(700), s.FontSize(t.Rem(1.21)), s.TextColor(s.Palette.Text))
			ui.Text("antdesign").Style(s.FontWeight(700), s.FontSize(t.Rem(1.21)), s.TextColor(s.Palette.Accent))
		})
		ui.Text("Ant Design · MyGo 原生 UI").Style(s.TextColor(s.Palette.TextMuted), s.FontSize(fontAt(t, 0.72)))
	})
}

// sidebarSearch 侧栏搜索框。width 为可用宽度：MyGo 的 FillWidth 按父容器全宽
// 解析，Margin/Padding 都约束不住，会右侧溢出、边框压到分隔线，故用显式值。
// 输入值绑定 query 信号；清空按钮按 query 是否有值经 ui.Show 显隐。
func (g *Gallery) sidebarSearch(width float32) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	// 可见标签替代低对比占位符：antd 的 colorTextPlaceholder（0.25 alpha）亮色
	// 在 #fff 上仅 1.84:1、暗色 2.25:1，而搜索框此前只有占位符文字提示。现在
	// 上方常显「搜索控件 / 分类」（TextMuted 0.65 → 7:1/8:1），输入框不再依赖
	// 低对比 placeholder。
	box := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	box.Children(func() {
		ui.Text("搜索控件 / 分类").Style(s.TextColor(s.Palette.TextMuted), s.FontSize(fontAt(t, 0.72)), s.SingleLine(true), s.Padding(0, t.Space(4)))
		ant.TextInput(g.query,
			ant.InputPrefix(func() {
				ant.Icon(ant.Search, ant.IconSizeDIP(t.Space(4)), ant.IconColor(s.Palette.TextMuted))
				pad := ui.Box().Style(s.Width(t.Space(1)))
				pad.Children(func() {})
			}),
			ant.InputSuffix(func() {
				ui.Show(func() bool { return g.query.Get() != "" }, func() {
					// 命中区：桌面 24×24（WCAG 2.5.8 最小目标），抽屉/触屏 36×36
					// （与项目触控基准一致）；图标仍 10px，不放大外观。
					hit := t.Space(6)
					if g.narrow() {
						hit = t.Space(9)
					}
					clr := ui.ButtonBase().Style(s.Width(hit), s.Height(hit), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Space(2))).Label("清空搜索")
					clr.Children(func() {
						ant.Icon(ant.Close, ant.IconSizeDIP(t.Space(2.5)), ant.IconColor(s.Palette.TextMuted))
					})
					clr.OnClick(func() {
						g.query.Set("")
					})
				})
			}),
			ant.AriaLabel("搜索控件"),
		).Style(s.Width(width-t.Space(8)), s.Margin(0, t.Space(4))) // 侧栏宽 - 左右各 Space(4)
	})
}

// navKey 决定侧栏目录列表何时重建：搜索词变化（条目集合）或当前页变化
// （选中高亮与滚入视野）。分类折叠由每个分类自己的 ui.Dynamic 跟随
// collapsed 集合，不必重建整个目录。
type navKey struct {
	query    string
	selected string
}

// sidebarNavItems 分类目录：顶部「组件总览」固定项 + 按类别分组的控件项。
// 不含滚动容器，宽屏侧栏与窄屏抽屉共用。afterPick 非 nil 时点选后回调（关抽屉）。
// touch 为 true（抽屉）时分类头与导航项按触屏尺寸渲染。
func (g *Gallery) sidebarNavItems(afterPick func(), touch bool) {
	ui.DynamicOn(func() navKey {
		return navKey{query: g.query.Get(), selected: g.selected.Get()}
	}, func(k navKey) {
		c := ui.Current()
		t := ui.Untrack(c.Theme)
		nav := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(1), t.Space(3), t.Space(1)), s.Gap(t.Space(0.5)))
		nav.Children(func() {
			filtered := g.filtered(k.query)

			// 「组件总览」入口固定在目录最上方。
			g.navItem(homeName, homeName == k.selected, afterPick, touch)

			if len(filtered) == 0 {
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
				// 分类头（箭头方向）与子项显隐跟随 collapsed 集合：折叠 / 展开只
				// 重建这一分类的子树，不重建整个目录。
				ui.Dynamic(func() {
					// 搜索期间忽略折叠：命中项不能因为之前的折叠被吞掉（分类头显示
					// “通用 2”却 0 条目）。清空搜索后恢复用户原来的折叠集合。
					folded := g.collapsed.Has(cat) && k.query == ""
					g.categoryHead(cat, len(group), touch, folded)
					if folded {
						return
					}
					for _, p := range group {
						g.navItem(p.Name, p.Name == k.selected, afterPick, touch)
					}
				})
			}
		})
	})
}

// sidebarFooter 底部统计。
func (g *Gallery) sidebarFooter() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	footer := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(3), t.Space(5)), s.Gap(t.Space(0.5)), s.BorderWidth(1), s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))
	footer.Children(func() {
		ui.Textf("%d 个控件 · %d 个示例", len(samples.Pages()), samples.FragmentCount()).
			Style(s.TextColor(s.Palette.TextMuted), s.FontSize(fontAt(t, 0.7)))
		ui.Text("MIT License · "+version).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(fontAt(t, 0.7)))
	})
}

// categoryHead 侧栏分类标题：可点击折叠/展开（antd Menu 子菜单样式，
// 箭头指示状态，hover 浅底）。touch 为 true（抽屉）时高度 36px（桌面 28px）
// ——分类头也是触控目标，28px 在手机上点不中。folded 为本次构建时的折叠
// 状态（由外层 ui.Dynamic 绑定 collapsed 集合重建）；点击写集合。
func (g *Gallery) categoryHead(cat samples.Category, n int, touch bool, folded bool) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	h := t.Space(7)
	if touch {
		h = t.Space(9)
	}
	head := ui.ButtonBase().Style(s.Width(s.Fill), s.Height(h), s.Padding(0, t.Space(3)), s.Radius(t.Radius+t.Space(0.5)), s.Align(s.Center), s.Gap(t.Space(1)), s.Hover(s.Background(s.Palette.SurfaceHover))) // 折叠箭头与标题文字之间留 4px（此前贴在一起）
	// APG disclosure：把展开/折叠状态暴露给辅助技术（aria-expanded）。
	head = head.Expanded(!folded)
	head.Children(func() {
		arrow := ant.Down
		if folded {
			arrow = ant.Right
		}
		ant.Icon(arrow, ant.IconSizeDIP(t.Space(3)), ant.IconColor(s.Palette.TextMuted))
		ui.Textf("%s %d", string(cat), n).
			Style(s.TextColor(s.Palette.TextMuted), s.FontSize(fontAt(t, 0.75)), s.FontWeight(600), s.SingleLine(true), s.Grow(1))
	})
	head.OnClick(func() {
		g.collapsed.Toggle(cat)
	})
}

// navItem 侧栏目录里的一项（对齐 antd Menu：40px 项高、8px 圆角、
// 选中浅主色底 + 主色文字，hover 出浅填充；文案「中文名 英文名」）。
// after 非 nil 时点选后回调（窄屏抽屉用它关闭自己）。touch 为 true（抽屉）
// 时项高 44px（Apple HIG / Material 触控标准；桌面鼠标 40px 够用）。
// 列表由 navKey 的 selected 变化重建，因此 selected 在构建期读取一次即可。
func (g *Gallery) navItem(name string, selected bool, after func(), touch bool) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	h := t.Space(10)
	if touch {
		h = t.Space(11)
	}
	attrs := []s.Attr{
		s.Width(s.Fill), s.Height(h), s.Padding(0, t.Space(3)), s.Radius(t.Radius + t.Space(0.5)),
		s.Align(s.Center), s.Justify(s.Start), s.Gap(t.Space(1)),
	}
	if selected {
		// antd Menu 选中底 controlItemBgActive = colorPrimaryBg（主色浅底），
		// 比 MyGo 默认 Selection（25% 主色）更浅，主色文字对比度更高。
		attrs = append(attrs, s.Background(ant.SelectionBg(t)))
	} else {
		attrs = append(attrs, s.Hover(s.Background(s.Palette.SurfaceHover)))
	}
	item := ui.ButtonBase().Style(attrs...)
	if selected {
		// 当前页语义（aria-current="page"）：辅助技术能读出侧栏选中的是哪一项。
		item = item.Current(ui.CurrentPage)
	}
	if selected && g.revealed != name {
		// 切页后的首次构建把选中项滚入视野（搜索 / 深链 / 上一页下一页导航时
		// 选中项可能在目录首屏之外）；只在切页时调用一次。
		// 用 Align 零值（最小滚动）：选中项已完整可见时不跳（旧 Center 每次
		// 都把列表居中、连点相邻页也会整列移动）；需要滚时才滚动到刚好看全。
		// 注意不能用 NearestContainer：导航刚构建时外层 ScrollView 的滚动范围
		// 尚未布局，该模式不会把深页选中项滚出来（实测 Y 恒为 0）。
		// 抽屉（touch）里不自动滚：抽屉内容高于视口时，把深页选中项滚入视野
		// 会把顶部的品牌 + 搜索一起滚出首屏（正是 SH-P2-04 的原问题）。打开
		// 抽屉时保持顶部品牌/搜索可见，由用户自己滚动目录；宽屏侧栏不滚动
		// 页面其他部分，仍自动滚到选中项。
		if !touch {
			item.ScrollIntoView(ui.ScrollIntoViewOptions{})
		}
		g.revealed = name
	}
	item.Children(func() {
		textColor := s.Palette.Text
		if selected {
			// 选中项文字必须在选中浅底上达到 4.5:1：antd 默认的 colorPrimary
			// on colorPrimaryBg 亮 3.66:1 / 暗 2.47:1 不足，这里从官方色阶
			// 出发（亮 Active / 暗 Hover）再按对比度向黑 / 向白提阶，保持
			// 主色色系。
			textColor = selectionTextColor(t)
		}
		zh := samples.PageZh(name)
		if zh == "" {
			zh = name
		}
		ui.Text(zh).
			Style(s.TextColor(textColor), s.FontSize(fontAt(t, 0.9)), s.SingleLine(true))
		// 英文页名才加英文副标题（antd 官网双语形制）；「IDE 风格」这类中文页名
		// 只显示中文名「IDE 布局示例」，不再出现「IDE 布局示例 IDE 风格」近义重复。
		if name != homeName && isASCIIPageName(name) {
			subColor := s.Palette.TextMuted
			if selected {
				subColor = selectionTextColor(t)
			}
			ui.Text(name).
				Style(s.TextColor(subColor), s.FontSize(fontAt(t, 0.72)), s.SingleLine(true), s.Grow(1))
		}
	})
	item.OnClick(func() {
		g.searchOrigin = "" // 用户主动挑选搜索结果：清空搜索后停在本页，不回搜索前页
		g.selected.Set(name)
		g.codeTab.Set(0)
		writeHashPage(name) // wasm 在线预览：深链同步（桌面为 no-op）
		if after != nil {
			after()
		}
	})
}

// relativeLuminance 返回 sRGB 颜色的 WCAG 相对亮度（0..1）。
func relativeLuminance(c s.Color) float64 {
	lin := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.03928 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}

// contrastRatio 返回两色之间的 WCAG 对比度（1..21）。
func contrastRatio(a, b s.Color) float64 {
	la, lb := relativeLuminance(a), relativeLuminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// selectionTextColor 返回侧栏选中项在 ant.SelectionBg 底色上的文字色，
// 保证 ≥ 4.5:1（search 选中的中英文两行都用它）。从 antd 官方主色阶出发：
// 亮色取 Active 阶，暗色取 Hover 阶；仍不足时向黑（亮）/ 向白（暗）逐阶
// 提级直到达标——默认蓝亮 #0958d9（5.50:1）/ 暗 #69b1ff 附近（≥4.5:1），
// 四个品牌色也各自达标，不牺牲“浅主色底 + 主色系文字”的 antd 形制。
func selectionTextColor(t *ui.Theme) s.Color {
	bg := ant.SelectionBg(t)
	col := ant.ActiveColor(t, t.Accent)
	if t.Dark {
		col = ant.HoverColor(t, t.Accent)
	}
	return boostContrast(col, bg, t.Dark)
}

// boostContrast 把 col 向黑（亮）/ 向白（暗）逐阶混合，直到与 bg 的对比度
// ≥ 4.6:1（留一点余量）；已达标（如默认蓝亮 Active #0958d9 = 5.50:1）时
// 原样返回。纯函数，供测试验证品牌色全组合。
func boostContrast(col, bg s.Color, dark bool) s.Color {
	ink := s.RGB(0, 0, 0)
	if dark {
		ink = s.RGB(255, 255, 255)
	}
	for i := 0; i < 24 && contrastRatio(col, bg) < 4.6; i++ {
		if dark {
			col = col.Mix(ink, 0.06)
		} else {
			col = col.Mix(ink, 0.08)
		}
	}
	return col
}
