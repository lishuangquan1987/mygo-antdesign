package ant

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// BreadcrumbItem 面包屑项（antd items 的 RouteItemType）：Title 必填；Icon 为
// 包内图标常量（放在文字前）；Href 使该项成为链接；Menu 非空时该项带下拉箭头、
// 悬停弹出下拉菜单（antd menu；MyGo 1.0 用 PopoverBase + 信号实现，v1 误用
// ui.PopoverMenu 右键菜单）；OnClick 为点击回调。最后一项视为当前页，不响应点击。
type BreadcrumbItem struct {
	Title   string
	Icon    string
	Href    string
	Menu    []MenuItem
	OnClick func()
}

// Breadcrumb 纯文字面包屑项的便捷构造（等价 BreadcrumbItem{Title: title}），
// 与 `Tab(label)` / `Step(title)` 的条目便捷构造同一命名。
func Breadcrumb(title string) BreadcrumbItem { return BreadcrumbItem{Title: title} }

// BreadcrumbsOption 定制 Breadcrumb。
type BreadcrumbsOption func(*breadcrumbConfig)

type breadcrumbConfig struct {
	separator string
	onClick   func(index int)
}

// BreadcrumbsSeparator 自定义分隔符（antd separator，默认 "/"）。
func BreadcrumbsSeparator(s string) BreadcrumbsOption {
	return func(c *breadcrumbConfig) { c.separator = s }
}

// BreadcrumbsOnClick 任一项被点击时的回调（下标为该项序号；antd items[].onClick
// 的统一形式）。带 Href 的项仍会打开链接。
func BreadcrumbsOnClick(fn func(index int)) BreadcrumbsOption {
	return func(c *breadcrumbConfig) { c.onClick = fn }
}

// Breadcrumbs 面包屑（antd Breadcrumb）：显示当前页面在层级结构中的位置；
// 非末项为 45% 文字色的链接（悬停变正文色并出浅底），未配置交互的末项为
// 正文色当前页；末项若配置了 Href / OnClick / Menu 也按 antd 渲染为可交互项
// （当前色、可聚焦/点击/展开菜单），分隔符「/」两侧各留 8px，链接的 4px
// 左右内边距用等量负外边距抵消，首项文字仍与内容左缘对齐。与原生
// ui.Breadcrumbs（v1 为 chosen 指针，v2 为
// onPick 回调）不同：ant 没有选中状态，末项即当前页，点击走 Href / OnClick；条目为
// []BreadcrumbItem（纯文字项用 Breadcrumb）：
//
//	ant.Breadcrumbs([]ant.BreadcrumbItem{
//	    {Title: "首页", Icon: ant.Home, Href: "/"},
//	    {Title: "组件", Menu: []ant.MenuItem{{Label: "通用"}, {Label: "布局"}}},
//	    {Title: "按钮"},
//	})
//
// v2 说明：MyGo 1.0 移除了 c.Router()，带 Href 的项点击时统一用 c.OpenURL
// 打开（站内路径也交给系统打开）。站内跳转请在 BreadcrumbItem.OnClick 或
// BreadcrumbsOnClick 中调用自己持有的 *ui.Router 的 Push。
func Breadcrumbs(items []BreadcrumbItem, opts ...BreadcrumbsOption) ui.Element {
	c := ui.Current()
	cfg := &breadcrumbConfig{separator: "/"}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	row := ui.Row().Style(s.Align(s.Center), s.Wrap(true)).Role(ui.RoleNavigation)
	row.Children(func() {
		for i, it := range items {
			if i > 0 {
				ui.Text(cfg.separator).Style(s.TextColor(internal.TextTertiary(t)), s.Margin(0, t.Space(2)), s.FontSize(t.FontSize))
			}
			last := i == len(items)-1
			interactive := !last || it.Href != "" || it.OnClick != nil || len(it.Menu) > 0
			if !interactive {
				// 未配置交互的末项：当前页纯文本（antd 渲染为 span，不可聚焦）。
				lastColor := s.Palette.Text
				bcItem(it.Title, it.Icon, internal.Rem(t, 1), &lastColor)
				continue
			}
			// 链接项：悬停变正文色并出浅底（取代 v1 的 Hovered() 轮询）。
			// 末项带交互时仍用正文色（antd 对所有 <a> 都给 colorText，当前项
			// 只差在 separator 为空）。antd breadcrumb/style/index.js:25-36 的
			// 链接只对 color 声明 200ms transition（background 即时）；因此文字
			// 色放到 GroupHover 的内容 Row 上并挂 Colors，背景仍由链接的
			// Hover(Background) 立即切换。
			baseColor := internal.TextTertiary(t)
			if last {
				baseColor = s.Palette.Text
			}
			linkAttrs := []s.Attr{
				s.Padding(0, t.Space(1)),
				// antd `a { margin-inline: -4px }`：抵消左右 4px 内边距，首项
				// 文字左缘与内容对齐、文字末尾到分隔符为 8px（不是 12px）。
				s.Margin(0, t.Space(-1)),
				s.Radius(internal.ControlRadius(t, Small)),
				s.Align(s.Center), s.Justify(s.Center),
				s.Hover(s.Background(internal.FillSecondary(t))),
			}
			link := ui.ButtonBase().Style(linkAttrs...).Group()
			link.Children(func() {
				content := ui.Row().Style(
					s.Align(s.Center), s.Justify(s.Center),
					s.TextColor(baseColor),
					s.GroupHover(s.TextColor(s.Palette.Text)),
					ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true}),
				)
				content.Children(func() {
					bcItem(it.Title, it.Icon, internal.Rem(t, 1), nil)
					if len(it.Menu) > 0 {
						// 下拉箭头（antd dropdownIcon），12px、与文字间隔 4px。
						ui.Box().Style(s.Width(t.Space(1)))
						Icon(Down, IconSizeDIP(internal.FontText(t, 0.86)))
					}
				})
			})
			// 带菜单的项：悬停弹出 antd 风格下拉菜单（鼠标可移入菜单选择），指针
			// 离开触发器与菜单后延迟关闭；与 Dropdown 悬停模式同一套逻辑。
			var menuOpen *ui.Signal[bool]
			if len(it.Menu) > 0 {
				menu := ui.NewSignal(false)
				menuOpen = menu
				var anchorHover, panelHover bool
				var closeTimer func()
				cancelClose := func() {
					if closeTimer != nil {
						closeTimer()
						closeTimer = nil
					}
				}
				onHoverChange := func() {
					if anchorHover || panelHover {
						cancelClose()
						menu.Set(true)
						return
					}
					cancelClose()
					closeTimer = c.After(150*time.Millisecond, func() {
						closeTimer = nil
						if !anchorHover && !panelHover {
							menu.Set(false)
						}
					})
				}
				link.OnHover(func(in bool) {
					anchorHover = in
					onHoverChange()
				})
				ui.Watch(menu.Get, func(on, _ bool) {
					if !on {
						panelHover = false
						cancelClose()
					}
				})
				ui.PopoverBase(link, menu, func(panel ui.Element) {
					panel.OnHover(func(in bool) {
						panelHover = in
						onHoverChange()
					})
					internal.PopupPanelSlide(t, panel)
					dropdownMenu(t, it.Menu, func() { menu.Set(false) })
				})
			}
			link.OnClick(func() {
				if menuOpen != nil {
					menuOpen.Set(false)
				}
				if it.Href != "" {
					// v2：c.Router() 已移除，统一用系统打开 Href；站内跳转用 OnClick。
					c.OpenURL(it.Href)
				}
				if it.OnClick != nil {
					it.OnClick()
				}
				if cfg.onClick != nil {
					cfg.onClick(i)
				}
			})
		}
	})
	return row
}

// bcItem 渲染「图标 + 文字」：图标 14px（antd iconFontSize = fontSize），与文字间隔 4px。
// color 为 nil 时文字 / 图标沿用外层元素设置的文本色（含悬停状态），供面包屑
// 链接使用；末项当前页传具体颜色。
func bcItem(title, icon string, iconSize float32, color *s.Color) {
	c := ui.Current()
	textAttrs := []s.Attr{s.FontSize(ui.Untrack(c.Theme).FontSize)}
	if color != nil {
		textAttrs = append(textAttrs, s.TextColor(*color))
	}
	if icon == "" {
		ui.Text(title).Style(textAttrs...)
		return
	}
	row := ui.Row().Style(s.Gap(ui.Untrack(c.Theme).Space(1)), s.Align(s.Center))
	row.Children(func() {
		if color != nil {
			Icon(icon, IconSizeDIP(iconSize), IconColor(*color))
		} else {
			Icon(icon, IconSizeDIP(iconSize))
		}
		ui.Text(title).Style(textAttrs...)
	})
}

// DropdownOption 定制 Dropdown。
type DropdownOption func(*dropdownConfig)

// Trigger 下拉触发方式（antd Dropdown 的 trigger）。
type Trigger string

const (
	// TriggerHover 悬停弹出（默认，antd trigger="hover"）。
	TriggerHover Trigger = "hover"
	// TriggerClick 点击弹出（antd trigger="click"）。
	TriggerClick Trigger = "click"
)

type dropdownConfig struct {
	disabled bool
	trigger  Trigger         // 默认 TriggerHover（antd trigger）
	button   []ControlOption // 触发按钮外观（默认 default 型 + 下拉箭头）
	// leaveDelay 悬停模式的关闭延迟（antd mouseLeaveDelay，默认 150ms）。
	leaveDelay time.Duration
}

// DropdownDisabled 禁用触发按钮（antd disabled，默认 false）。
func DropdownDisabled() DropdownOption { return func(c *dropdownConfig) { c.disabled = true } }

// DropdownTrigger 设置触发方式（antd trigger）：TriggerHover（默认）悬停
// 弹出、TriggerClick 点击弹出。
func DropdownTrigger(mode Trigger) DropdownOption {
	return func(c *dropdownConfig) { c.trigger = mode }
}

// DropdownDelay 悬停模式的关闭延迟（antd mouseLeaveDelay，默认 150ms）：
// 指针离开触发器与菜单后延迟多久关闭，用于跨过缝隙时的容错。
func DropdownDelay(d time.Duration) DropdownOption {
	return func(c *dropdownConfig) { c.leaveDelay = d }
}

// DropdownButtonStyle 自定义触发按钮外观（在默认的「default 型 + 下拉箭头」
// 之上叠加）。经本选项传入的 OnClick 在点击触发模式（DropdownTrigger(TriggerClick)）
// 下仍会与开合一起被调用。禁用触发器请用 DropdownDisabled()：经本选项传
// Disabled 只改按钮外观，悬停模式下菜单仍会弹出。
//
//	ant.Dropdown("更多操作", items, ant.DropdownButtonStyle(ant.ButtonText()))
func DropdownButtonStyle(opts ...ControlOption) DropdownOption {
	return func(c *dropdownConfig) { c.button = append(c.button, opts...) }
}

// MenuItem 下拉菜单项（antd Menu.Item / Menu 的 items）。
type MenuItem struct {
	Label    string
	Icon     string // 包内图标常量（可选）
	Danger   bool
	Disabled bool
	// Separator 为 true 时该项是一条分隔线（Label 忽略）。
	Separator bool
	OnSelect  func()
}

// Dropdown 下拉菜单（antd Dropdown + Menu）：触发按钮为 default 型 + 下拉箭头，
// 默认悬停弹出、移开关闭；菜单项 32px 高、悬停出浅底、危险项红字、禁用项 25% 文字：
//
//	ant.Dropdown("更多操作", []ant.MenuItem{
//	    {Label: "编辑", OnSelect: app.edit},
//	    {Separator: true},
//	    {Label: "删除", Danger: true, OnSelect: app.remove},
//	})
func Dropdown(label string, items []MenuItem, opts ...DropdownOption) ui.Element {
	c := ui.Current()
	cfg := &dropdownConfig{trigger: TriggerHover, leaveDelay: 150 * time.Millisecond}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)

	host := ui.Row()
	// 弹出状态与悬停跟踪全部由信号 / 事件回调驱动（v2 不再每帧轮询 Hovered）。
	open := ui.NewSignal(false)
	var anchorHover, panelHover bool
	var closeTimer func()
	cancelClose := func() {
		if closeTimer != nil {
			closeTimer()
			closeTimer = nil
		}
	}
	resetPanelHover := func() {
		panelHover = false
		cancelClose()
	}
	// 悬停模式：指针在锚点或面板上即保持打开；两处都离开后延迟 leaveDelay
	// （antd mouseLeaveDelay，默认 150ms）再关闭，避免跨过锚点与面板之间的
	// 缝隙时立即消失。
	onHoverChange := func() {
		if cfg.disabled || cfg.trigger == TriggerClick {
			return
		}
		if anchorHover || panelHover {
			cancelClose()
			open.Set(true)
			return
		}
		cancelClose()
		closeTimer = c.After(cfg.leaveDelay, func() {
			closeTimer = nil
			if !anchorHover && !panelHover {
				open.Set(false)
			}
		})
	}
	// 面板关闭（点击菜单项、按 Esc、点击外部）时清掉悬停标记与待关闭定时器，
	// 避免卸载后残留的 panelHover 让下次悬停无法正常关闭。
	ui.Watch(open.Get, func(on, _ bool) {
		if !on {
			resetPanelHover()
		}
	})
	var anchor ui.Element
	host.Children(func() {
		anchor = ui.Row()
		anchor.Children(func() {
			btnOpts := []ControlOption{ButtonIcon(Down), ButtonIconPlacement(IconPlacementEnd)}
			if cfg.disabled {
				btnOpts = append(btnOpts, Disabled(true))
			}
			btnOpts = append(btnOpts, cfg.button...)
			if cfg.trigger == TriggerClick && !cfg.disabled {
				// 点击开合不占用 OnClick：MyGo 1.0 的 OnClick 是单一处理器，先把经
				// DropdownButtonStyle 传入的回调取出来，再组合成「开合 + 调用方回调」。
				userCfg := &controlConfig{}
				applyOptions(userCfg, btnOpts)
				btnOpts = append(btnOpts, OnClick(func() {
					open.Set(!open.Peek())
					if userCfg.onClick != nil {
						userCfg.onClick()
					}
				}))
			}
			Button(label, btnOpts...)
		})
		if cfg.trigger != TriggerClick && !cfg.disabled {
			anchor.OnHover(func(in bool) {
				anchorHover = in
				onHoverChange()
			})
		}
	})
	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		// 悬停模式下面板进入 / 离开也参与开合判断（面板在打开时才会被构建）。
		if cfg.trigger != TriggerClick && !cfg.disabled {
			panel.OnHover(func(in bool) {
				panelHover = in
				onHoverChange()
			})
		}
		internal.PopupPanelSlide(t, panel)
		dropdownMenu(t, items, func() { open.Set(false) })
	})
	return host
}

// menuColorMotion 是 antd Menu item 的 300ms CSS ease 颜色过渡
// （menu/style/index.js:23-38,194-195）。Dropdown 的菜单项不用它：antd
// dropdown.js:191-192 通过 OverrideProvider 把菜单 prefixCls 换成
// ant-dropdown-menu，生效的是 dropdown/style/index.js:201-214 的 200ms。
var menuColorMotion = ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}

// dropdownMenuMotion 对齐 antd 6.7.2 dropdown/style/index.js:201-214：
// `.ant-dropdown-menu-item` 的 `transition: all motionDurationMid` = 200ms，
// 未写 timing-function → CSS 默认 ease；hover/active 的底色与危险项文字色走它。
var dropdownMenuMotion = ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}

// dropdownMenu 渲染下拉菜单面板的内容（Dropdown 与 BreadcrumbItem.Menu 共用）：
// 分隔线 + 菜单项；项高 32px、悬停出浅底、危险项红字、禁用项 25% 文字。点击
// 禁用项无效，否则先调 onPick（关闭菜单）再调 OnSelect。
func dropdownMenu(t *ui.Theme, items []MenuItem, onPick func()) ui.Element {
	menu := ui.Column().Style(s.MinWidth(t.Space(30)), s.Padding(t.Space(1))).Role(ui.RoleMenu)
	menu.Children(func() {
		for _, it := range items {
			if it.Separator {
				ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(0.25)), s.Background(internal.SplitColor(t)), s.Margin(t.Space(1), 0)).Role(ui.RoleSeparator)
				continue
			}
			attrs := []s.Attr{
				s.Width(s.Fill),
				// antd 6.7.2 dropdown 菜单项高 32（paddingBlock = (controlHeight -
				// fontSize*lineHeight)/2 = 5.5，line-height 21 + 11 = 32）。此前用
				// Small 的 24，与 godoc「32px」及 antd 都不符。
				s.Height(internal.ControlHeight(t, internal.SizeMiddle)),
				s.Padding(0, t.Space(3)),
				s.Radius(internal.ControlRadius(t, Small)),
				s.Gap(t.Space(2)),
				ui.Animate(&ui.Transition{Animation: dropdownMenuMotion, Colors: true}),
			}
			fg := s.Palette.Text
			switch {
			case it.Disabled:
				fg = internal.TextDisabled(t)
			case it.Danger:
				fg = s.Palette.Danger
			}
			attrs = append(attrs, s.TextColor(fg))
			if !it.Disabled {
				if it.Danger {
					// antd 6.7.2 dropdown/style/status.js：危险项 hover 为实心 colorError
					// 底 + 白色文字（colorTextLightSolid）；不再是旧版浅红底红字
					// （BgColor / BgHoverColor 为 v1 antd 4/5 观感）。
					attrs = append(attrs,
						s.Hover(s.Background(s.Palette.Danger), s.TextColor(white)),
						s.Pressed(s.Background(ActiveColor(t, t.Danger)), s.TextColor(white)),
					)
				} else {
					attrs = append(attrs,
						s.Hover(s.Background(internal.FillTertiary(t))),
						s.Pressed(s.Background(internal.FillSecondary(t))),
					)
				}
			}
			row := ui.ButtonBase().Style(attrs...).Role(ui.RoleMenuItem)
			if it.Disabled {
				// 禁用项同时有语义（Access disabled、不可聚焦）与视觉（25% 文字，
				// 保持显式颜色、不再叠自动淡化）。此前只在 OnClick 里早退，Access
				// 仍报 disabled=false / focusable=true。
				row = row.Disabled(true).DimDisabled(false)
			}
			row.Children(func() {
				if it.Icon != "" {
					Icon(it.Icon, IconSizeDIP(t.FontSize))
				}
				ui.Text(it.Label).Style(s.FontSize(t.FontSize), s.SingleLine(true))
			})
			row.OnClick(func() {
				if it.Disabled {
					return
				}
				if onPick != nil {
					onPick()
				}
				if it.OnSelect != nil {
					it.OnSelect()
				}
			})
		}
	})
	return menu
}
