package ant

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// BreadcrumbItem 面包屑项（antd items 的 RouteItemType）：Title 必填；Icon 为
// 包内图标常量（放在文字前）；Href 使该项成为链接；Menu 非空时该项带下拉箭头、
// 悬停弹出菜单（antd menu）；OnClick 为点击回调。最后一项视为当前页，不响应点击。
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
// 分隔符「/」两侧各留 8px。与原生 ui.Breadcrumbs(c, items []string, chosen *int)
// 不同：ant 没有 chosen 状态指针，末项即当前页，点击走 Href / OnClick；条目为
// []BreadcrumbItem（纯文字项用 Breadcrumb）：
//
//	ant.Breadcrumbs(c, []ant.BreadcrumbItem{
//	    {Title: "首页", Icon: ant.Home, Href: "/"},
//	    {Title: "组件", Menu: []ant.MenuItem{{Label: "通用"}, {Label: "布局"}}},
//	    {Title: "按钮"},
//	})
func Breadcrumbs(items []BreadcrumbItem, opts ...BreadcrumbsOption) ui.Element {
	c := ui.Current()
	cfg := &breadcrumbConfig{separator: "/"}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	row := ui.Row().Style(style.Align(style.Center), style.Wrap(true)).Role(ui.RoleNavigation)
	row.Children(func() {
		for i, it := range items {
			if i > 0 {
				// TODO(mygo 1.0): .Margin(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(cfg.separator).Style(style.TextColor(internal.TextTertiary(t)), style.Margin(0, t.Space(2)), style.FontSize(t.FontSize))
			}
			last := i == len(items)-1
			if last {
				bcItem(it.Title, it.Icon, internal.Rem(t, 1), style.Palette.Text)
				continue
			}
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			link := ui.ButtonBase().Style(style.Padding(0, t.Space(1)), style.Radius(internal.ControlRadius(t, Small)), style.Align(style.Center), style.Justify(style.Center))
			fg := internal.TextTertiary(t)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if link.Hovered() {
				fg = style.Palette.Text
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				link.Background(internal.FillSecondary(t))
			}
			link.Children(func() {
				bcItem(it.Title, it.Icon, internal.Rem(t, 1), fg)
				if len(it.Menu) > 0 {
					// 下拉箭头（antd dropdownIcon），12px、与文字间隔 4px。
					// TODO(mygo 1.0): .Width(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Style(style.Width(t.Space(1)))
					Icon(Down, IconSizeDIP(internal.FontText(t, 0.86)), IconColor(fg))
				}
			})
			if len(it.Menu) > 0 {
				link.PopoverMenu(func(m *ui.Menu) {
					for _, mi := range it.Menu {
						if mi.Separator {
							m.Separator()
							continue
						}
						item := m.Item(mi.Label)
						if mi.Disabled {
							item.Disabled(true)
						}
						if mi.Danger {
							item.Danger()
						}
						if item.Chosen() && mi.OnSelect != nil {
							mi.OnSelect()
						}
					}
				})
			}
			link.OnClick(func() {
				if it.Href != "" {
					// TODO(mygo 1.0): c.Router is gone: keep the *ui.Router you made, or use the *ui.Route a page's function gets
					if r := c.Router(); r != nil && isLinkPath(it.Href) {
						r.Push(it.Href)
					} else {
						c.OpenURL(it.Href)
					}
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
func bcItem(title, icon string, iconSize float32, color style.Color) {
	c := ui.Current()
	if icon == "" {
		// TODO(mygo 1.0): .FontSize(c.Theme().FontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(title).Style(style.TextColor(color), style.FontSize(c.Theme().FontSize))
		return
	}
	// TODO(mygo 1.0): .Gap(c.Theme().Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(style.Gap(c.Theme().Space(1)), style.Align(style.Center))
	row.Children(func() {
		Icon(icon, IconSizeDIP(iconSize), IconColor(color))
		// TODO(mygo 1.0): .FontSize(c.Theme().FontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(title).Style(style.TextColor(color), style.FontSize(c.Theme().FontSize))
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
	// leaveDelay 悬停模式的关闭延迟（antd mouseLeaveDelay，默认 150ms）；
	// 轮询间隔（20ms）保持内置。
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
// 之上叠加）。禁用触发器请用 DropdownDisabled()：经本选项传 Disabled 只改
// 按钮外观，悬停模式下菜单仍会弹出。
//
//	ant.Dropdown(c, "更多操作", items, ant.DropdownButtonStyle(ant.ButtonText()))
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
//	ant.Dropdown(c, "更多操作", []ant.MenuItem{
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
	t := c.Theme()

	host := ui.Row()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(host, "ant.dropdown.open", func() bool { return false })
	leftAt := ui.Local(host, "ant.dropdown.leftAt", func() time.Time { return time.Time{} })
	// 触发器点击的上一帧状态（点击触发模式的开合用上升沿），须在 Children 之前取。
	clicked := ui.Local(host, "ant.dropdown.clicked", func() bool { return false })
	var anchor, trig ui.Element
	host.Children(func() {
		anchor = ui.Row()
		anchor.Children(func() {
			btnOpts := []ControlOption{ButtonIcon(Down), ButtonIconPlacement(IconPlacementEnd)}
			if cfg.disabled {
				btnOpts = append(btnOpts, Disabled(true))
			}
			btnOpts = append(btnOpts, cfg.button...)
			trig = Button(label, btnOpts...)
			if cfg.trigger == TriggerClick && !cfg.disabled {
				// 点击开合不占用 OnClick：经 DropdownButtonStyle 传入的 OnClick 要留给
				// 调用方（此前内部 OnClick 会被调用方的覆盖，菜单永远打不开）。
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if trig.Clicked() && !*clicked {
					*open = !*open
				}
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				*clicked = trig.Clicked()
			}
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if cfg.disabled {
				trig.Disabled(true)
			} else if cfg.trigger != TriggerClick && trig.Hovered() {
				*open = true
				*leftAt = time.Time{}
			}
		})
	})
	if *open && cfg.disabled {
		*open = false
	}
	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if cfg.trigger != TriggerClick && !anchor.Hovered() && !panel.Hovered() {
			// 悬停模式：指针离开触发器与菜单 leaveDelay（默认 150ms，antd 的
			// mouseLeaveDelay）后再关闭，避免跨过锚点与面板之间的缝隙时立即消失。
			if leftAt.IsZero() {
				*leftAt = c.Now()
			}
			if c.Now().Sub(*leftAt) >= cfg.leaveDelay {
				*open = false
			} else {
				// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
				c.After(20 * time.Millisecond)
			}
		} else {
			*leftAt = time.Time{}
		}
		internal.PopupPanel(t, panel)
		// TODO(mygo 1.0): .MinWidth(t.Space(30)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		menu := ui.Column().Style(style.MinWidth(t.Space(30)), style.Padding(t.Space(1)))
		menu.Children(func() {
			for _, it := range items {
				if it.Separator {
					// TODO(mygo 1.0): .Height(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Margin(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(0.25)), style.Background(internal.SplitColor(t)), style.Margin(t.Space(1), 0))
					continue
				}
				// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.ButtonBase().Style(style.Width(style.Fill), style.Height(internal.ControlHeight(t, Small)), style.Padding(0, t.Space(3)), style.Radius(internal.ControlRadius(t, Small)), style.Gap(t.Space(2)))
				fg := style.Palette.Text
				switch {
				case it.Disabled:
					fg = internal.TextDisabled(t)
				case it.Danger:
					fg = style.Palette.Danger
				}
				if !it.Disabled {
					// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					switch {
					case row.Pressed():
						bg := internal.FillSecondary(t)
						if it.Danger {
							bg = BgHoverColor(t, style.Palette.Danger)
						}
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						row.Background(bg)
					case row.Hovered():
						bg := internal.FillTertiary(t)
						if it.Danger {
							bg = BgColor(t, style.Palette.Danger)
						}
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						row.Background(bg)
					}
				}
				row.Children(func() {
					if it.Icon != "" {
						Icon(it.Icon, IconSizeDIP(t.FontSize), IconColor(fg))
					}
					ui.Text(it.Label).Style(style.TextColor(fg), style.FontSize(t.FontSize), style.SingleLine(true))
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if row.Clicked() && !it.Disabled {
					*open = false
					if it.OnSelect != nil {
						it.OnSelect()
					}
				}
			}
		})
	})
	return host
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
// 是初始值，之后由控件自己保存（与 TablePageSize 一致），调用方无需声明状态。
func PaginationPageSize(size int) PaginationOption {
	return func(c *paginationConfig) { c.pageSize = size }
}

// PaginationQuickJumper 显示页码快跳输入框（antd showQuickJumper）：
// 输入页码后按 Enter 跳转；超出范围时收敛到边界页。
func PaginationQuickJumper() PaginationOption {
	return func(c *paginationConfig) { c.quickJump = true }
}

// Pagination 分页器（antd Pagination）。current 由调用方持有（1 起）。total
// 的含义随 PaginationPageSize 变化：不传时 total 是总页数；传了
// PaginationPageSize 后 total 是条目总数，页数由 total / pageSize 推算
// （与 antd 的 total 一致）：
//
//	ant.Pagination(c, &page, 42, ant.PaginationOnChange(app.loadPage)) // 共 42 页
//	ant.Pagination(c, &page, 420, ant.PaginationPageSize(10))           // 共 420 条
//
// 样式对齐 antd 6.7.2：32×32 页码项、6px 圆角；选中页白底 + 主色描边 + 主色文字
// （600 字重），非选中项悬停 / 按下出灰底，首尾带上一页/下一页箭头。
func Pagination(current *int, total int, opts ...PaginationOption) ui.Element {
	c := ui.Current()
	cfg := &paginationConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()

	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(style.Gap(t.Space(2)), style.Align(style.Center))
	// 每页条数：调用方给初始值，之后由控件自己保存（同 TablePageSize 的约定）。
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	size := ui.Local(row, "ant.pagination.pageSize", func() int { return cfg.pageSize })
	if cfg.pageSize > 0 && *size <= 0 {
		// 首帧之后才打开每页条数（选项动态变化）时补齐初始值。
		*size = cfg.pageSize
	}

	// 页数：默认 total 即页数；启用每页条数时 total 视为条目总数。
	pageCount := total
	itemTotal := 0
	if *size > 0 {
		itemTotal = total
		pageCount = (total + *size - 1) / *size
	}
	if pageCount < 1 {
		pageCount = 1
	}
	if *current < 1 {
		*current = 1
	}
	if *current > pageCount {
		*current = pageCount
	}

	fire := func() {
		if cfg.onChange != nil {
			cfg.onChange(*current)
		}
	}
	item := func(label string, active, disabled bool, onClick func()) ui.Element {
		disabled = disabled || cfg.disabled
		// antd 页码项：32×32、圆角 6、容器底色 + 透明描边；内边距 6px（marginXXS×1.5）。
		// TODO(mygo 1.0): .Height(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .MinWidth(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		btn := ui.ButtonBase().
			Style(style.Height(t.Space(8)), style.MinWidth(t.Space(8)), style.Padding(0, t.Space(1.5)), style.Radius(t.Radius), style.BorderWidth(1), style.BorderColor(style.Transparent), style.Background(style.Palette.
				Surface), style.Align(style.Center), style.Justify(style.Center))
		fg, weight := style.Palette.Text, 400
		switch {
		case disabled:
			// antd disabled：项透明、文字禁用色；选中页描边 colorBorder、
			// 底色 controlItemBgActiveDisabled（colorFill）、文字禁用色。
			fg = internal.TextDisabled(t)
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			btn.Background(style.Transparent)
			if active {
				// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				btn.Background(internal.Fill(t)).Border(1, style.Palette.Border)
			}
		case active:
			// antd 选中页：容器底色 + 主色描边 + 主色文字 + 600 字重；悬停描边 / 文字取 hover 阶。
			hover := HoverColor(t, style.Palette.Accent)
			// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
			btn.Border(1, style.Palette.Accent)
			fg, weight = style.Palette.Accent, 600
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if btn.Hovered() {
				// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
				btn.Border(1, hover)
				fg = hover
			}
		default:
			// 非选中页：悬停 colorBgTextHover、按下 colorBgTextActive。
			// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			switch {
			case btn.Pressed():
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				btn.Background(internal.Fill(t))
			case btn.Hovered():
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				btn.Background(internal.FillSecondary(t))
			}
		}
		btn.Children(func() {
			ui.Text(label).Style(style.TextColor(fg), style.FontSize(t.FontSize), style.FontWeight(style.Weight(weight)), style.SingleLine(true))
		})
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		if !disabled && btn.Clicked() && onClick != nil {
			onClick()
		}
		return btn
	}

	// 箭头页（‹ ›）：透明底、无描边，悬停 / 按下出灰底；图标 12px（fontSizeSM）。
	itemIcon := func(svg string, label string, disabled bool, onClick func()) {
		disabled = disabled || cfg.disabled
		// TODO(mygo 1.0): .Size(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		btn := ui.ButtonBase().Style(style.Width(t.Space(8)), style.Height(t.Space(8)), style.Padding(0), style.Radius(t.Radius), style.Align(style.Center), style.Justify(style.Center)).Label(label)
		fg := style.Palette.Text
		if disabled {
			fg = internal.TextDisabled(t)
		} else {
			// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			switch {
			case btn.Pressed():
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				btn.Background(internal.Fill(t))
			case btn.Hovered():
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				btn.Background(internal.FillSecondary(t))
			}
		}
		btn.Children(func() {
			Icon(svg, IconSizeDIP(t.Space(3)), IconColor(fg))
		})
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		if !disabled && btn.Clicked() && onClick != nil {
			onClick()
		}
	}

	row.Children(func() {
		if cfg.showTotal {
			if itemTotal > 0 {
				ui.Text(sprintf(loc().PaginationTotalItemsFormat, itemTotal)).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize), style.NoShrink(true), style.SingleLine(true))
			} else {
				ui.Text(sprintf(loc().PaginationTotalPagesFormat, pageCount)).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize), style.SingleLine(true))
			}
		}
		// 上一页箭头：与其余页码项同级直接构建（无需再包一层 Children）。
		itemIcon(Left, loc().PaginationPrev, *current <= 1, func() {
			*current--
			fire()
		})
		pages := pageWindow(*current, pageCount)
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for _, p := range pages {
			if p == 0 { // 省略号（antd jump-prev/next 的 •••，禁用色）
				// TODO(mygo 1.0): .Size(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				box := ui.Box().Style(style.Width(t.Space(8)), style.Height(t.Space(8)), style.Align(style.Center), style.Justify(style.Center))
				box.Children(func() {
					ui.Text("•••").Style(style.TextColor(internal.TextDisabled(t)), style.FontSize(t.FontSize))
				})
				continue
			}
			item(fmt.Sprintf("%d", p), p == *current, false, func() {
				*current = p
				fire()
			})
		}
		itemIcon(Right, loc().PaginationNext, *current >= pageCount, func() {
			*current++
			fire()
		})
		// 每页条数选择（antd showSizeChanger）：选项与选中值都由
		// PaginationPerPageFormat 现场格式化，选中后按下标映射回整数，
		// 不做任何字符串解析（换 Locale / 改语序均不影响）。
		if *size > 0 {
			presets := []int{10, 20, 50, 100}
			// 当前值不在预设内时追加为一个选项（antd 同样会把当前值列出）。
			if !slices.Contains(presets, *size) {
				presets = append(presets, *size)
				slices.Sort(presets)
			}
			labels := make([]string, len(presets))
			for i, n := range presets {
				labels[i] = sprintf(loc().PaginationPerPageFormat, n)
			}
			cur := sprintf(loc().PaginationPerPageFormat, *size)
			// antd .ant-pagination-options：marginInlineStart 16px（与前面的页码项间距合计 24px）。
			// TODO(mygo 1.0): .MarginStart(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MarginStart(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			Select(&cur, labels).Style(style.MarginStart(t.Space(4)))
			if i := slices.Index(labels, cur); i >= 0 {
				if n := presets[i]; n != *size {
					*size = n
					*current = 1
					fire()
				}
			}
		}
		// 页码快跳（antd showQuickJumper）：输入页码按 Enter 跳转。
		// 用 OnSubmit 回调而非 Submitted() 查询：嵌套在行容器内时
		// Submitted() 不逐层传播（见 docs/06 §11.4 排坑）。
		if cfg.quickJump && pageCount > 1 {
			jump := ui.Local(row, "ant.pagination.jump", func() string { return "" })
			// antd 的快跳是「跳至 [50px 输入框] 页」：输入框定宽、与页码项同高，
			// 不能 FillWidth（否则会拉成整行大空框）。
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MarginStart(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MarginStart(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			jumpHost := ui.Row().Style(style.Align(style.Center), style.Gap(t.Space(1)), style.MarginStart(t.Space(4))) // 同 options：左外边距 16px
			jumpHost.Children(func() {
				// 可见文案与无障碍名分开：可见「跳至 … 页」（对齐 antd zh-CN），
				// 无障碍名仍用 loc().PaginationJumpLabel，避免与可见文本同字
				// 造成定位歧义。
				ui.Text(loc().PaginationJumpTo).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize), style.SingleLine(true))
				// TODO(mygo 1.0): .Width(t.Space(12.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				box := ui.Row().Style(style.Width(t.Space(12.5))) // antd quickJumperInputWidth = 50px
				box.Children(func() {
					TextInput(jump, Size(Middle), AriaLabel(loc().PaginationJumpLabel), OnSubmit(func() {
						if n, err := strconv.Atoi(strings.TrimSpace(*jump)); err == nil {
							if n < 1 {
								n = 1
							}
							if n > pageCount {
								n = pageCount
							}
							if n != *current {
								*current = n
								fire()
							}
						}
						*jump = ""
					}))
				})
				ui.Text(loc().PaginationPageUnit).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize), style.SingleLine(true))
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

// sidebarSel 栈：Sidebar 构建期间记录当前 selected 指针，SidebarItem
// 据此实现 antd 选中态。MyGo 的 Sidebar 未选中焦点时用灰色底（AppKit
// 惯例），与 antd Menu 的 item-selected（主色浅底 + 主色文字）不符，
// 这里在包装层覆盖。
var sidebarSel struct {
	mu       sync.Mutex
	selected []*string
}

func sidebarSelPush(selected *string) {
	sidebarSel.mu.Lock()
	sidebarSel.selected = append(sidebarSel.selected, selected)
	sidebarSel.mu.Unlock()
}

func sidebarSelPop() {
	sidebarSel.mu.Lock()
	sidebarSel.selected = sidebarSel.selected[:len(sidebarSel.selected)-1]
	sidebarSel.mu.Unlock()
}

// sidebarSelChosen 返回当前构建中的侧栏是否选中了 id。
func sidebarSelChosen(id string) bool {
	sidebarSel.mu.Lock()
	defer sidebarSel.mu.Unlock()
	if n := len(sidebarSel.selected); n > 0 {
		return *sidebarSel.selected[n-1] == id
	}
	return false
}

// Sidebar 侧栏导航（antd Menu inline / Layout.Sider）：分区 + 条目 + 选中态，
// 条目 40px 高、圆角 8、内边距 16，选中项 colorPrimaryBg 浅底 + 主色文字，
// 悬停 colorBgTextHover；分区标题 14px、45% 文字色；右缘 1px colorSplit：
//
//	var chosen string
//	ant.Sidebar(c, &chosen, func() {
//	    ant.SidebarSection(c, "收件箱", func() {
//	        ant.SidebarItem(c, "inbox", "收件箱")
//	        ant.SidebarItem(c, "sent", "已发送")
//	    })
//	})
func Sidebar(selected *string, fn func(), opts ...SidebarOption) ui.Element {
	c := ui.Current()
	cfg := &sidebarConfig{width: 48}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	sidebarSelPush(selected)
	defer sidebarSelPop()
	sidebarDepthPush(0)
	defer sidebarDepthPop()
	// TODO(mygo 1.0): .Width(t.Space(cfg.width)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(style.Height(style.Fill), style.NoShrink(true), style.Width(t.Space(cfg.width)), style.Padding(t.Space(1), 0, t.Space(1), 0), style.BorderWidth(1), style.BorderWidth(0, 1, 0, 0), style.BorderColor(internal.SplitColor(t)))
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
//	ant.SidebarItem(c, "inbox", "收件箱")
//	ant.SidebarItem(c, "", "已发送") // 等价于 id = "已发送"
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
// （分区内 28），点击写回 selected。
func sidebarItem(id, label string, svg *ui.SVG) ui.Element {
	c := ui.Current()
	t := c.Theme()
	padX := t.Space(4)
	if sidebarDepthCurrent() > 0 {
		padX = internal.Rem(t, 2)
	}
	// 不用 FillWidth：它按父容器全宽解析、Margin 约束不住，选中 / 悬停底色会
	// 越过右缘 4px 盖住分割线；Sidebar 的条目都在 Column 里，交叉轴默认拉伸，
	// 宽度自然是「列宽 − 左右外边距」（antd 条目 width: calc(100% - 8px)）。
	// TODO(mygo 1.0): .Margin(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(padX) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	el := ui.ButtonBase().
		Style(style.Height(internal.ControlHeight(t, Large)), style.Margin(0, t.Space(1)), style.Padding(0, padX), style.Radius(internal.ControlRadius(t, Large)), style.Gap(internal.Rem(t, 0.71)), style.Justify(style.Start), style.Align(style.Center)).Label(label)
	chosen := sidebarSelChosen(id)
	fg := style.Palette.Text
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	switch {
	case chosen:
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		el.Background(SelectionBg(t))
		fg = style.Palette.Accent
	case el.Hovered():
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		el.Background(internal.FillSecondary(t))
	}
	el.Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if svg != nil {
			ui.Icon(svg).Style(style.Width(t.FontSize), style.Height(t.FontSize), style.TextColor(fg))
		}
		ui.Text(label).Style(style.TextColor(fg), style.FontSize(t.FontSize), style.SingleLine(true))
	})
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	if el.Clicked() && !chosen {
		if p := sidebarSelPtr(); p != nil {
			*p = id
		}
	}
	return el
}

// sidebarSelPtr 返回当前构建中侧栏的 selected 指针。
func sidebarSelPtr() *string {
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
	// open 非 nil：可折叠分区，展开状态由调用方持有（受控）。
	open *bool
	// collapsible：可折叠分区，展开状态由控件自己保存（初始收起）。
	collapsible bool
}

// SidebarSectionOpen 可折叠分区，展开状态由调用方持有（受控）：程序修改即可
// 展开 / 收起。
func SidebarSectionOpen(open *bool) SidebarSectionOption {
	return func(c *sidebarSectionConfig) { c.open = open }
}

// SidebarSectionCollapsible 可折叠分区，展开状态由控件自己保存（初始收起），
// 调用方无需为它声明状态。
func SidebarSectionCollapsible() SidebarSectionOption {
	return func(c *sidebarSectionConfig) { c.collapsible = true }
}

// SidebarSection 侧栏分区（antd Menu.ItemGroup）：默认是不可折叠的分组标题，
// 14px、45% 文字色、始终展开。可折叠分区（antd SubMenu 标题）用
// SidebarSectionCollapsible（状态由控件保存）或 SidebarSectionOpen（受控）
// 开启：标题取 colorText、点击折叠。内边距 8px 16px：
//
//	ant.SidebarSection(c, "邮件", func() {
//	    ant.SidebarItem(c, "inbox", "收件箱")
//	})
//	ant.SidebarSection(c, "导航", func() { ... }, ant.SidebarSectionCollapsible())
//	ant.SidebarSection(c, "导航", func() { ... }, ant.SidebarSectionOpen(&app.navOpen))
func SidebarSection(title string, fn func(), opts ...SidebarSectionOption) ui.Element {
	c := ui.Current()
	cfg := &sidebarSectionConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	col := ui.Column().Style(style.Width(style.Fill))
	col.Children(func() {
		open := cfg.open
		if open == nil && cfg.collapsible {
			// 非受控的可折叠分区：展开状态存元素局部。
			// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
			open = ui.Local(col, "ant.sidebar.section.open", func() bool { return false })
		}
		if open == nil {
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			head := ui.Row().Style(style.Width(style.Fill), style.Padding(t.Space(2), t.Space(4)), style.Align(style.Center))
			head.Children(func() {
				ui.Text(title).Style(style.TextColor(internal.TextTertiary(t)), style.FontSize(t.FontSize), style.LineHeight(bodyLineHeight), style.SingleLine(true))
			})
		} else {
			// TODO(mygo 1.0): .Margin(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			head := ui.ButtonBase().Style(style.Width(style.Fill), style.Height(internal.ControlHeight(t, Large)), style.Margin(0, t.Space(1)), style.Padding(0, t.Space(4)), style.Radius(internal.ControlRadius(t, Large)), style.Justify(style.SpaceBetween)).Label(title)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if head.Hovered() {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				head.Background(internal.FillSecondary(t))
			}
			head.Children(func() {
				// 可折叠分区标题（antd SubMenu 标题）取 colorText；仅不可折叠分组才是灰色。
				ui.Text(title).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize), style.SingleLine(true))
				arrow := Down
				if *open {
					arrow = Up
				}
				Icon(arrow, IconSizeDIP(t.Space(3)), IconColor(internal.TextTertiary(t)))
			})
			// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			head.OnClick(func() {
				*open = !*open
			})
			if !*open {
				return
			}
		}
		sidebarDepthPush(sidebarDepthCurrent() + 1)
		defer sidebarDepthPop()
		fn()
	})
	return col
}
