package ant

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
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
// 非末项为 45% 文字色的链接（悬停变正文色并出浅底），末项为正文色当前页，
// 分隔符「/」两侧各留 8px。与原生 ui.Breadcrumbs（v1 为 chosen 指针，v2 为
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
			if last {
				lastColor := s.Palette.Text
				bcItem(it.Title, it.Icon, internal.Rem(t, 1), &lastColor)
				continue
			}
			// 非末项链接：文字色设在链接元素上（后代继承），悬停变正文色并出
			// 浅底（取代 v1 的 Hovered() 轮询）。
			link := ui.ButtonBase().Style(
				s.Padding(0, t.Space(1)),
				s.Radius(internal.ControlRadius(t, Small)),
				s.Align(s.Center), s.Justify(s.Center),
				s.TextColor(internal.TextTertiary(t)),
				s.Hover(s.TextColor(s.Palette.Text), s.Background(internal.FillSecondary(t))),
			)
			link.Children(func() {
				bcItem(it.Title, it.Icon, internal.Rem(t, 1), nil)
				if len(it.Menu) > 0 {
					// 下拉箭头（antd dropdownIcon），12px、与文字间隔 4px。
					ui.Box().Style(s.Width(t.Space(1)))
					Icon(Down, IconSizeDIP(internal.FontText(t, 0.86)))
				}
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
					internal.PopupPanelSlide(t, panel, false)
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
		internal.PopupPanelSlide(t, panel, false)
		dropdownMenu(t, items, func() { open.Set(false) })
	})
	return host
}

// dropdownMenu 渲染下拉菜单面板的内容（Dropdown 与 BreadcrumbItem.Menu 共用）：
// 分隔线 + 菜单项；项高 32px、悬停出浅底、危险项红字、禁用项 25% 文字。点击
// 禁用项无效，否则先调 onPick（关闭菜单）再调 OnSelect。
func dropdownMenu(t *ui.Theme, items []MenuItem, onPick func()) ui.Element {
	menu := ui.Column().Style(s.MinWidth(t.Space(30)), s.Padding(t.Space(1)))
	menu.Children(func() {
		for _, it := range items {
			if it.Separator {
				ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(0.25)), s.Background(internal.SplitColor(t)), s.Margin(t.Space(1), 0))
				continue
			}
			attrs := []s.Attr{
				s.Width(s.Fill),
				s.Height(internal.ControlHeight(t, Small)),
				s.Padding(0, t.Space(3)),
				s.Radius(internal.ControlRadius(t, Small)),
				s.Gap(t.Space(2)),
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
					// 危险项：悬停浅红底、按下更深一档（v1: BgColor / BgHoverColor）。
					attrs = append(attrs,
						s.Hover(s.Background(BgColor(t, s.Palette.Danger))),
						s.Pressed(s.Background(BgHoverColor(t, s.Palette.Danger))),
					)
				} else {
					attrs = append(attrs,
						s.Hover(s.Background(internal.FillTertiary(t))),
						s.Pressed(s.Background(internal.FillSecondary(t))),
					)
				}
			}
			row := ui.ButtonBase().Style(attrs...)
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

// PaginationOption 定制 Pagination。
type PaginationOption func(*paginationConfig)

type paginationConfig struct {
	onChange  func(page int)
	disabled  bool
	showTotal bool
	pageSize  int // 初始每页条数；0 表示不启用每页条数选择
	quickJump bool
}

// PaginationOnChange 页码变化回调。
func PaginationOnChange(fn func(page int)) PaginationOption {
	return func(c *paginationConfig) { c.onChange = fn }
}

// PaginationDisabled 禁用整个分页器（antd disabled，默认 false）。
func PaginationDisabled() PaginationOption {
	return func(c *paginationConfig) { c.disabled = true }
}

// PaginationShowTotal 显示总数文案（antd showTotal「共 N 页」）。
func PaginationShowTotal() PaginationOption {
	return func(c *paginationConfig) { c.showTotal = true }
}

// PaginationPageSize 启用每页条数（antd showSizeChanger）：此时 total 视为
// 条目总数（而非页数），页数按每页条数折算，并给出 10/20/50/100 的选择。传入的
// 是初始值，之后由控件内信号保存（与 TablePageSize 一致），调用方无需声明状态。
func PaginationPageSize(size int) PaginationOption {
	return func(c *paginationConfig) { c.pageSize = size }
}

// PaginationQuickJumper 显示页码快跳输入框（antd showQuickJumper）：
// 输入页码后按 Enter 跳转；超出范围时收敛到边界页。
func PaginationQuickJumper() PaginationOption {
	return func(c *paginationConfig) { c.quickJump = true }
}

// Pagination 分页器（antd Pagination）。current 为页码信号（*ui.Signal[int]，
// 由调用方 ui.NewSignal 创建并持有，1 起）。total 的含义随 PaginationPageSize
// 变化：不传时 total 是总页数；传了 PaginationPageSize 后 total 是条目总数，
// 页数由 total / pageSize 推算（与 antd 的 total 一致）。v2 保留模式下：页码、
// 每页条数与快跳输入都是信号；页码 / 页数 / 每页条数变化时由内部 ui.Dynamic
// 重建页码行，程序修改 current 为越界值时收敛到 [1, 页数]：
//
//	page := ui.NewSignal(1)
//	ant.Pagination(page, 42, ant.PaginationOnChange(app.loadPage)) // 共 42 页
//	ant.Pagination(page, 420, ant.PaginationPageSize(10))           // 共 420 条
//
// 样式对齐 antd 6.7.2：32×32 页码项、6px 圆角；选中页白底 + 主色描边 + 主色文字
// （600 字重），非选中项悬停 / 按下出灰底，首尾带上一页 / 下一页箭头。
func Pagination(current *ui.Signal[int], total int, opts ...PaginationOption) ui.Element {
	c := ui.Current()
	cfg := &paginationConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)

	// 组件内状态：每页条数（初始值由 PaginationPageSize 给出，之后由控件保存）
	// 与快跳输入框；都在顶层创建一次，不放进 ui.Dynamic 的构建回调。
	size := ui.NewSignal(cfg.pageSize)
	jump := ui.NewSignal("")
	// 每页条数选择器的选中标签信号（Select 受控于此信号）。
	var perPage *ui.Signal[string]
	if cfg.pageSize > 0 {
		perPage = ui.NewSignal(sprintf(loc().PaginationPerPageFormat, cfg.pageSize))
	}

	pageCountOf := func(sz int) int {
		if sz > 0 {
			n := (total + sz - 1) / sz
			if n < 1 {
				n = 1
			}
			return n
		}
		if total < 1 {
			return 1
		}
		return total
	}
	clampPage := func(cur, pageCount int) int {
		if cur < 1 {
			return 1
		}
		if cur > pageCount {
			return pageCount
		}
		return cur
	}
	// 当前页码越界（<1 或 >页数）时把绑定信号收敛到边界（等价 v1 渲染期的夹取
	// 与写回）；写在 Watch 的 apply 中，不在绑定计算里写信号。
	ui.Watch(current.Get, func(cur, _ int) {
		if want := clampPage(cur, pageCountOf(size.Peek())); want != cur {
			current.Set(want)
		}
	})

	fire := func() {
		if cfg.onChange != nil {
			cfg.onChange(current.Peek())
		}
	}

	row := ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center))
	row.Children(func() {
		ui.Dynamic(func() {
			cur := current.Get()
			sz := size.Get()
			pageCount := pageCountOf(sz)
			itemTotal := 0
			if sz > 0 {
				itemTotal = total
			}
			cur = clampPage(cur, pageCount)

			// 页码项：32×32、圆角 6、容器底色 + 透明描边；内边距 6px（marginXXS×1.5）。
			item := func(label string, active, disabled bool, onClick func()) ui.Element {
				disabled = disabled || cfg.disabled
				attrs := []s.Attr{
					s.Height(t.Space(8)),
					s.MinWidth(t.Space(8)),
					s.Padding(0, t.Space(1.5)),
					s.Radius(t.Radius),
					s.BorderWidth(1),
					s.BorderColor(s.Transparent),
					s.Background(s.Palette.Surface),
					s.Align(s.Center),
					s.Justify(s.Center),
					ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true, Shadow: true}),
				}
				fg, weight := s.Palette.Text, 400
				switch {
				case disabled:
					// antd disabled：项透明、文字禁用色；选中页描边 colorBorder、
					// 底色 controlItemBgActiveDisabled（colorFill）、文字禁用色。
					fg = internal.TextDisabled(t)
					attrs = append(attrs, s.Background(s.Transparent))
					if active {
						attrs = append(attrs, s.Background(internal.Fill(t)), s.BorderColor(s.Palette.Border))
					}
				case active:
					// antd 选中页：容器底色 + 主色描边 + 主色文字 + 600 字重；
					// 悬停描边 / 文字取 hover 阶。
					hover := HoverColor(t, s.Palette.Accent)
					fg, weight = s.Palette.Accent, 600
					attrs = append(attrs,
						s.BorderColor(s.Palette.Accent),
						s.Hover(s.BorderColor(hover), s.TextColor(hover)),
					)
				default:
					// 非选中页：悬停 colorBgTextHover、按下 colorBgTextActive。
					attrs = append(attrs,
						s.Hover(s.Background(internal.FillSecondary(t))),
						s.Pressed(s.Background(internal.Fill(t))),
					)
				}
				attrs = append(attrs, s.TextColor(fg))
				btn := ui.ButtonBase().Style(attrs...)
				btn.Children(func() {
					ui.Text(label).Style(s.FontSize(t.FontSize), s.FontWeight(s.Weight(weight)), s.SingleLine(true))
				})
				if !disabled && onClick != nil {
					btn.OnClick(onClick)
				}
				return btn
			}

			// 箭头页（‹ ›）：透明底、无描边，悬停 / 按下出灰底；图标 12px（fontSizeSM）。
			itemIcon := func(svg string, label string, disabled bool, onClick func()) ui.Element {
				disabled = disabled || cfg.disabled
				fg := s.Palette.Text
				attrs := []s.Attr{
					s.Width(t.Space(8)),
					s.Height(t.Space(8)),
					s.Padding(0),
					s.Radius(t.Radius),
					s.Align(s.Center),
					s.Justify(s.Center),
					ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true}),
				}
				if disabled {
					fg = internal.TextDisabled(t)
				} else {
					attrs = append(attrs,
						s.Hover(s.Background(internal.FillSecondary(t))),
						s.Pressed(s.Background(internal.Fill(t))),
					)
				}
				attrs = append(attrs, s.TextColor(fg))
				btn := ui.ButtonBase().Style(attrs...).Label(label)
				btn.Children(func() {
					Icon(svg, IconSizeDIP(t.Space(3)))
				})
				if !disabled && onClick != nil {
					btn.OnClick(onClick)
				}
				return btn
			}

			if cfg.showTotal {
				if itemTotal > 0 {
					ui.Text(sprintf(loc().PaginationTotalItemsFormat, itemTotal)).Style(s.TextColor(s.Palette.Text), s.FontSize(t.FontSize), s.NoShrink(true), s.SingleLine(true))
				} else {
					ui.Text(sprintf(loc().PaginationTotalPagesFormat, pageCount)).Style(s.TextColor(s.Palette.Text), s.FontSize(t.FontSize), s.SingleLine(true))
				}
			}
			// 上一页箭头：与其余页码项同级直接构建（无需再包一层 Children）。
			itemIcon(Left, loc().PaginationPrev, cur <= 1, func() {
				current.Set(cur - 1)
				fire()
			})
			for _, p := range pageWindow(cur, pageCount) {
				if p == 0 { // 省略号（antd jump-prev/next 的 •••，禁用色）
					box := ui.Box().Style(s.Width(t.Space(8)), s.Height(t.Space(8)), s.Align(s.Center), s.Justify(s.Center))
					box.Children(func() {
						ui.Text("•••").Style(s.TextColor(internal.TextDisabled(t)), s.FontSize(t.FontSize))
					})
					continue
				}
				page := p
				item(fmt.Sprintf("%d", page), page == cur, false, func() {
					current.Set(page)
					fire()
				})
			}
			itemIcon(Right, loc().PaginationNext, cur >= pageCount, func() {
				current.Set(cur + 1)
				fire()
			})
		})
		// 每页条数选择与快跳输入框各自独立成块，只依赖 size：
		// 翻页（current 变化）不会重建它们，输入框焦点与下拉弹层得以保留。
		if perPage != nil {
			ui.Dynamic(func() {
				sz := size.Get()
				if sz <= 0 {
					return
				}
				// 每页条数选择（antd showSizeChanger）：选项与选中值都由
				// PaginationPerPageFormat 现场格式化，选中后按下标映射回整数，
				// 不做任何字符串解析（换 Locale / 改语序均不影响）。
				presets := []int{10, 20, 50, 100}
				// 当前值不在预设内时追加为一个选项（antd 同样会把当前值列出）。
				if !slices.Contains(presets, sz) {
					presets = append(presets, sz)
					slices.Sort(presets)
				}
				labels := make([]string, len(presets))
				for i, n := range presets {
					labels[i] = sprintf(loc().PaginationPerPageFormat, n)
				}
				// antd .ant-pagination-options：marginInlineStart 16px（与前面的页码项间距合计 24px）。
				Select(perPage, labels, Disabled(cfg.disabled), OnChange(func() {
					if cfg.disabled {
						return
					}
					i := slices.Index(labels, perPage.Peek())
					if i < 0 {
						return
					}
					n := presets[i]
					if n == size.Peek() {
						return
					}
					size.Set(n)
					current.Set(1)
					fire()
				})).Style(s.MarginStart(t.Space(4)))
			})
		}
		// 页码快跳（antd showQuickJumper）：输入页码按 Enter 跳转。
		// 用 OnSubmit 回调而非 Submitted() 查询：嵌套在行容器内时
		// Submitted() 不逐层传播（见 docs/06 §11.4 排坑）。
		if cfg.quickJump {
			ui.Dynamic(func() {
				sz := size.Get()
				if pageCountOf(sz) <= 1 {
					return
				}
				// antd 的快跳是「跳至 [50px 输入框] 页」：输入框定宽、与页码项同高，
				// 不能 FillWidth（否则会拉成整行大空框）。
				jumpHost := ui.Row().Style(s.Align(s.Center), s.Gap(t.Space(1)), s.MarginStart(t.Space(4))) // 同 options：左外边距 16px
				jumpHost.Children(func() {
					// 可见文案与无障碍名分开：可见「跳至 … 页」（对齐 antd zh-CN），
					// 无障碍名仍用 loc().PaginationJumpLabel，避免与可见文本同字
					// 造成定位歧义。
					ui.Text(loc().PaginationJumpTo).Style(s.TextColor(s.Palette.Text), s.FontSize(t.FontSize), s.SingleLine(true))
					box := ui.Row().Style(s.Width(t.Space(12.5))) // antd quickJumperInputWidth = 50px
					box.Children(func() {
						TextInput(jump, Size(Middle), AriaLabel(loc().PaginationJumpLabel), Disabled(cfg.disabled), OnSubmit(func() {
							if cfg.disabled {
								return
							}
							pageCount := pageCountOf(size.Peek())
							if n, err := strconv.Atoi(strings.TrimSpace(jump.Peek())); err == nil {
								if n < 1 {
									n = 1
								}
								if n > pageCount {
									n = pageCount
								}
								if n != current.Peek() {
									current.Set(n)
									fire()
								}
							}
							jump.Set("")
						}))
					})
					ui.Text(loc().PaginationPageUnit).Style(s.TextColor(s.Palette.Text), s.FontSize(t.FontSize), s.SingleLine(true))
				})
			})
		}
	})
	return row
}

// pageWindow 生成分页页码序列：0 表示省略号。
func pageWindow(cur, total int) []int {
	if total <= 7 {
		out := make([]int, 0, total)
		for i := 1; i <= total; i++ {
			out = append(out, i)
		}
		return out
	}
	var out []int
	add := func(p ...int) { out = append(out, p...) }
	switch {
	case cur <= 3:
		add(1, 2, 3, 4, 5, 0, total)
	case cur >= total-2:
		add(1, 0, total-4, total-3, total-2, total-1, total)
	default:
		add(1, 0, cur-1, cur, cur+1, 0, total)
	}
	return out
}

// SidebarOption 定制 Sidebar。
type SidebarOption func(*sidebarConfig)

type sidebarConfig struct {
	width float32 // 主题单位数
}

// SidebarWidth 侧栏宽度（主题单位数，默认 48；随密度缩放）。
func SidebarWidth(units float32) SidebarOption {
	return func(c *sidebarConfig) { c.width = units }
}

// sidebarSel 栈：Sidebar 构建期间记录当前 selected 信号，SidebarItem 据此
// 实现 antd 选中态（选中项由 s.When 跟随信号，无需每帧重建）。MyGo 的
// Sidebar 未选中焦点时用灰色底（AppKit 惯例），与 antd Menu 的 item-selected
// （主色浅底 + 主色文字）不符，这里在包装层覆盖。
var sidebarSel struct {
	mu       sync.Mutex
	selected []*ui.Signal[string]
}

func sidebarSelPush(selected *ui.Signal[string]) {
	sidebarSel.mu.Lock()
	sidebarSel.selected = append(sidebarSel.selected, selected)
	sidebarSel.mu.Unlock()
}

func sidebarSelPop() {
	sidebarSel.mu.Lock()
	sidebarSel.selected = sidebarSel.selected[:len(sidebarSel.selected)-1]
	sidebarSel.mu.Unlock()
}

// Sidebar 侧栏导航（antd Menu inline / Layout.Sider）：分区 + 条目 + 选中态，
// 条目 40px 高、圆角 8、内边距 16，选中项 colorPrimaryBg 浅底 + 主色文字，
// 悬停 colorBgTextHover；分区标题 14px、45% 文字色；右缘 1px colorSplit：
//
//	chosen := ui.NewSignal("inbox")
//	ant.Sidebar(chosen, func() {
//	    ant.SidebarSection("收件箱", func() {
//	        ant.SidebarItem("inbox", "收件箱")
//	        ant.SidebarItem("sent", "已发送")
//	    })
//	})
func Sidebar(selected *ui.Signal[string], fn func(), opts ...SidebarOption) ui.Element {
	c := ui.Current()
	cfg := &sidebarConfig{width: 48}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	sidebarSelPush(selected)
	defer sidebarSelPop()
	sidebarDepthPush(0)
	defer sidebarDepthPop()
	col := ui.Column().Style(
		s.Height(s.Fill),
		s.NoShrink(true),
		s.Width(t.Space(cfg.width)),
		s.Padding(t.Space(1), 0, t.Space(1), 0),
		s.BorderWidth(0, 1, 0, 0),
		s.BorderColor(internal.SplitColor(t)),
	)
	col.Children(fn)
	return col
}

// sidebarDepth 栈：SidebarSection 构建期间记录嵌套深度，条目据此缩进
// （antd 分组内条目 padding-inline 为 2em = 28px）。
var sidebarDepth struct {
	mu     sync.Mutex
	levels []int
}

func sidebarDepthPush(n int) {
	sidebarDepth.mu.Lock()
	sidebarDepth.levels = append(sidebarDepth.levels, n)
	sidebarDepth.mu.Unlock()
}

func sidebarDepthPop() {
	sidebarDepth.mu.Lock()
	sidebarDepth.levels = sidebarDepth.levels[:len(sidebarDepth.levels)-1]
	sidebarDepth.mu.Unlock()
}

func sidebarDepthCurrent() int {
	sidebarDepth.mu.Lock()
	defer sidebarDepth.mu.Unlock()
	if n := len(sidebarDepth.levels); n > 0 {
		return sidebarDepth.levels[n-1]
	}
	return 0
}

// SidebarItemOption 定制 SidebarItem。
type SidebarItemOption func(*sidebarItemConfig)

type sidebarItemConfig struct{ icon *ui.SVG }

// SidebarIcon 条目左侧图标（14px，与文字间隔 10px）：name 为包内图标常量
// （Home / Setting / IconCalendar …，与 TabItem.Icon / StepItem.Icon 同一约定）。
func SidebarIcon(name string) SidebarItemOption {
	return func(c *sidebarItemConfig) {
		svg, _ := parseSVG(name)
		c.icon = svg
	}
}

// SidebarSVGIcon 用自定义 SVG 作条目图标（接收 *ui.SVG）；内置图标请用
// SidebarIcon。
func SidebarSVGIcon(svg *ui.SVG) SidebarItemOption {
	return func(c *sidebarItemConfig) { c.icon = svg }
}

// SidebarItem 侧栏条目，图标经 SidebarIcon 设置（对齐原生 SidebarItem 的
// 可选图标）。选中态对齐 antd Menu：colorPrimaryBg 浅底 + 主色文字；
// 悬停 colorBgTextHover。id 是写回 Sidebar 的选中值，留空时用 label（与
// AnchorItem.ID / TransferItem.Key / TreeNode.Key 同一约定）：
//
//	ant.SidebarItem("inbox", "收件箱")
//	ant.SidebarItem("", "已发送") // 等价于 id = "已发送"
func SidebarItem(id, label string, opts ...SidebarItemOption) ui.Element {
	if id == "" {
		id = label
	}
	cfg := &sidebarItemConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	return sidebarItem(id, label, cfg.icon)
}

// sidebarItem 自绘 antd Menu 条目：40px 高、左右各 4px 外边距、圆角 8、内边距 16
// （分区内 28），点击写回 selected 信号；选中态由 s.When 跟随信号。
func sidebarItem(id, label string, svg *ui.SVG) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	padX := t.Space(4)
	if sidebarDepthCurrent() > 0 {
		padX = internal.Rem(t, 2)
	}
	sel := sidebarSelPtr()
	chosen := func() bool {
		return sel != nil && sel.Get() == id
	}
	// 不用 FillWidth：它按父容器全宽解析、Margin 约束不住，选中 / 悬停底色会
	// 越过右缘 4px 盖住分割线；Sidebar 的条目都在 Column 里，交叉轴默认拉伸，
	// 宽度自然是「列宽 − 左右外边距」（antd 条目 width: calc(100% - 8px)）。
	el := ui.ButtonBase().Style(
		s.Height(internal.ControlHeight(t, Large)),
		s.Margin(0, t.Space(1)),
		s.Padding(0, padX),
		s.Radius(internal.ControlRadius(t, Large)),
		s.Gap(internal.Rem(t, 0.71)),
		s.Justify(s.Start),
		s.Align(s.Center),
		s.TextColor(s.Palette.Text),
		s.Hover(s.Background(internal.FillSecondary(t))),
		// 选中项：主色浅底 + 主色文字；悬停时保持选中底色（v1: chosen 优先）。
		s.When(chosen, s.Of(
			s.Background(SelectionBg(t)),
			s.TextColor(s.Palette.Accent),
			s.Hover(s.Background(SelectionBg(t)), s.TextColor(s.Palette.Accent)),
		)),
	).Label(label)
	el.Children(func() {
		if svg != nil {
			ui.Icon(svg).Style(s.Width(t.FontSize), s.Height(t.FontSize))
		}
		ui.Text(label).Style(s.FontSize(t.FontSize), s.SingleLine(true))
	})
	el.OnClick(func() {
		if sel != nil && sel.Peek() != id {
			sel.Set(id)
		}
	})
	return el
}

// sidebarSelPtr 返回当前构建中侧栏的 selected 信号。
func sidebarSelPtr() *ui.Signal[string] {
	sidebarSel.mu.Lock()
	defer sidebarSel.mu.Unlock()
	if n := len(sidebarSel.selected); n > 0 {
		return sidebarSel.selected[n-1]
	}
	return nil
}

// SidebarSectionOption 定制 SidebarSection：默认是不可折叠的分组标题，用
// 选项把它变成可折叠分区（antd SubMenu）。
type SidebarSectionOption func(*sidebarSectionConfig)

type sidebarSectionConfig struct {
	// open 非 nil：可折叠分区，展开状态由调用方的信号持有（受控）。
	open *ui.Signal[bool]
	// collapsible：可折叠分区，展开状态由控件内 ui.NewSignal 保存（初始收起）。
	collapsible bool
}

// SidebarSectionOpen 可折叠分区，展开状态由调用方持有（受控，*ui.Signal[bool]）：
// 程序修改信号即可展开 / 收起。
func SidebarSectionOpen(open *ui.Signal[bool]) SidebarSectionOption {
	return func(c *sidebarSectionConfig) { c.open = open }
}

// SidebarSectionCollapsible 可折叠分区，展开状态由控件内 ui.NewSignal 保存
// （初始收起），调用方无需为它声明状态。
func SidebarSectionCollapsible() SidebarSectionOption {
	return func(c *sidebarSectionConfig) { c.collapsible = true }
}

// SidebarSection 侧栏分区（antd Menu.ItemGroup）：默认是不可折叠的分组标题，
// 14px、45% 文字色、始终展开。可折叠分区（antd SubMenu 标题）用
// SidebarSectionCollapsible（状态由控件保存）或 SidebarSectionOpen（受控信号）
// 开启：标题取 colorText、点击折叠。内边距 8px 16px：
//
//	ant.SidebarSection("邮件", func() {
//	    ant.SidebarItem("inbox", "收件箱")
//	})
//	ant.SidebarSection("导航", func() { ... }, ant.SidebarSectionCollapsible())
//	ant.SidebarSection("导航", func() { ... }, ant.SidebarSectionOpen(navOpen))
func SidebarSection(title string, fn func(), opts ...SidebarSectionOption) ui.Element {
	c := ui.Current()
	cfg := &sidebarSectionConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		open := cfg.open
		if open == nil && cfg.collapsible {
			// 非受控的可折叠分区：展开状态存在组件内创建的信号里。
			open = ui.NewSignal(false)
		}
		if open == nil {
			head := ui.Row().Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(4)), s.Align(s.Center))
			head.Children(func() {
				ui.Text(title).Style(s.TextColor(internal.TextTertiary(t)), s.FontSize(t.FontSize), s.LineHeight(bodyLineHeight), s.SingleLine(true))
			})
			sidebarDepthPush(sidebarDepthCurrent() + 1)
			defer sidebarDepthPop()
			fn()
			return
		}
		isOpen := func() bool { return open.Get() }
		head := ui.ButtonBase().Style(
			s.Width(s.Fill),
			s.Height(internal.ControlHeight(t, Large)),
			s.Margin(0, t.Space(1)),
			s.Padding(0, t.Space(4)),
			s.Radius(internal.ControlRadius(t, Large)),
			s.Justify(s.SpaceBetween),
			s.Hover(s.Background(internal.FillSecondary(t))),
		).Label(title)
		head.Children(func() {
			// 可折叠分区标题（antd SubMenu 标题）取 colorText；仅不可折叠分组才是灰色。
			ui.Text(title).Style(s.TextColor(s.Palette.Text), s.FontSize(t.FontSize), s.SingleLine(true))
			// 箭头随展开信号切换：收起 ▾、展开 ▴。
			ui.Show(isOpen,
				func() { Icon(Up, IconSizeDIP(t.Space(3)), IconColor(internal.TextTertiary(t))) },
				func() { Icon(Down, IconSizeDIP(t.Space(3)), IconColor(internal.TextTertiary(t))) },
			)
		})
		head.OnClick(func() {
			open.Set(!open.Peek())
		})
		// 子项在构建期一次性建好（嵌套分区的缩进依赖构建期深度栈），收起时用
		// Hidden 隐藏：不占空间、不绘制、不接收输入，同时保留子项状态。
		sidebarDepthPush(sidebarDepthCurrent() + 1)
		defer sidebarDepthPop()
		body := ui.Column().Style(s.Width(s.Fill)).Hidden(func() bool { return !open.Get() })
		body.Children(func() {
			fn()
		})
	})
	return col
}
