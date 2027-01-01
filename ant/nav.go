package ant

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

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
func Breadcrumbs(c *ui.Context, items []BreadcrumbItem, opts ...BreadcrumbsOption) ui.Element {
	cfg := &breadcrumbConfig{separator: "/"}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	row := ui.Row(c).AlignItems(ui.Center).Wrap().Role(ui.RoleNavigation)
	row.Children(func() {
		for i, it := range items {
			if i > 0 {
				ui.Text(c, cfg.separator).TextColor(internal.TextTertiary(t)).
					Margin(0, t.Space(2)).FontSize(t.FontSize)
			}
			last := i == len(items)-1
			if last {
				bcItem(c, it.Title, it.Icon, internal.Rem(t, 1), t.Text)
				continue
			}
			link := ui.ButtonBase(c).Padding(0, t.Space(1)).
				Radius(internal.ControlRadius(t, Small)).Center()
			fg := internal.TextTertiary(t)
			if link.Hovered() {
				fg = t.Text
				link.Background(internal.FillSecondary(t))
			}
			link.Children(func() {
				bcItem(c, it.Title, it.Icon, internal.Rem(t, 1), fg)
				if len(it.Menu) > 0 {
					// 下拉箭头（antd dropdownIcon），12px、与文字间隔 4px。
					ui.Box(c).Width(t.Space(1))
					Icon(c, Down, IconSizeDIP(internal.FontText(t, 0.86)), IconColor(fg))
				}
			})
			if len(it.Menu) > 0 {
				// MyGo 0.11.1 PopoverMenuOptions.Item 在 popovermenu.go:1357-1359
				// 按构建顺序对每个非分隔菜单行调用一次，但菜单禁用只标
				// AccessDisabled/unavailable，Element.IsDisabled() 读不到。
				// 按同一顺序把 MenuItem.Disabled 映射到行，逐行设 cursor。
				disabledItems := make([]bool, 0, len(it.Menu))
				for _, mi := range it.Menu {
					if !mi.Separator {
						disabledItems = append(disabledItems, mi.Disabled)
					}
				}
				seen := 0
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
				}, ui.PopoverMenuOptions{Item: func(item ui.Element) {
					disabled := false
					if seen < len(disabledItems) {
						disabled = disabledItems[seen]
					}
					seen++
					item.Cursor(menuItemCursor(disabled))
				}})
			}
			if link.Clicked() {
				if it.Href != "" {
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
			}
		}
	})
	return row
}

// bcItem 渲染「图标 + 文字」：图标 14px（antd iconFontSize = fontSize），与文字间隔 4px。
func bcItem(c *ui.Context, title, icon string, iconSize float32, color ui.Color) {
	if icon == "" {
		ui.Text(c, title).TextColor(color).FontSize(c.Theme().FontSize)
		return
	}
	row := ui.Row(c).Gap(c.Theme().Space(1)).AlignItems(ui.Center)
	row.Children(func() {
		Icon(c, icon, IconSizeDIP(iconSize), IconColor(color))
		ui.Text(c, title).TextColor(color).FontSize(c.Theme().FontSize)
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

// menuItemCursor：antd 6.7.2 menu/style/index.js:23-64 与 dropdown/style/
// index.js:201-234 的菜单项启用 pointer、禁用项 not-allowed（悬停也一样）。
func menuItemCursor(disabled bool) ui.Cursor {
	if disabled {
		return ui.CursorNotAllowed
	}
	return ui.CursorPointer
}

// Dropdown 下拉菜单（antd Dropdown + Menu）：触发按钮为 default 型 + 下拉箭头，
// 默认悬停弹出、移开关闭；菜单项 32px 高、悬停出浅底、危险项红字、禁用项 25% 文字：
//
//	ant.Dropdown(c, "更多操作", []ant.MenuItem{
//	    {Label: "编辑", OnSelect: app.edit},
//	    {Separator: true},
//	    {Label: "删除", Danger: true, OnSelect: app.remove},
//	})
func Dropdown(c *ui.Context, label string, items []MenuItem, opts ...DropdownOption) ui.Element {
	cfg := &dropdownConfig{trigger: TriggerHover, leaveDelay: 150 * time.Millisecond}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()

	host := ui.Row(c)
	open := ui.Local(host, "ant.dropdown.open", func() bool { return false })
	leftAt := ui.Local(host, "ant.dropdown.leftAt", func() time.Time { return time.Time{} })
	// 触发器点击的上一帧状态（点击触发模式的开合用上升沿），须在 Children 之前取。
	clicked := ui.Local(host, "ant.dropdown.clicked", func() bool { return false })
	var anchor, trig ui.Element
	host.Children(func() {
		anchor = ui.Row(c)
		anchor.Children(func() {
			btnOpts := []ControlOption{ButtonIcon(Down), ButtonIconPlacement(IconPlacementEnd)}
			if cfg.disabled {
				btnOpts = append(btnOpts, Disabled(true))
			}
			btnOpts = append(btnOpts, cfg.button...)
			trig = Button(c, label, btnOpts...)
			if cfg.trigger == TriggerClick && !cfg.disabled {
				// 点击开合不占用 OnClick：经 DropdownButtonStyle 传入的 OnClick 要留给
				// 调用方（此前内部 OnClick 会被调用方的覆盖，菜单永远打不开）。
				if trig.Clicked() && !*clicked {
					*open = !*open
				}
				*clicked = trig.Clicked()
			}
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
	ui.PopoverBase(c, anchor, open, func(panel ui.Element) {
		if cfg.trigger != TriggerClick && !anchor.Hovered() && !panel.Hovered() {
			// 悬停模式：指针离开触发器与菜单 leaveDelay（默认 150ms，antd 的
			// mouseLeaveDelay）后再关闭，避免跨过锚点与面板之间的缝隙时立即消失。
			if leftAt.IsZero() {
				*leftAt = c.Now()
			}
			if c.Now().Sub(*leftAt) >= cfg.leaveDelay {
				*open = false
			} else {
				c.After(20 * time.Millisecond)
			}
		} else {
			*leftAt = time.Time{}
		}
		internal.PopupPanel(t, panel)
		menu := ui.Column(c).MinWidth(t.Space(30)).Padding(t.Space(1))
		menu.Children(func() {
			for _, it := range items {
				if it.Separator {
					ui.Box(c).FillWidth().Height(t.Space(0.25)).Background(internal.SplitColor(t)).
						Margin(t.Space(1), 0)
					continue
				}
				row := ui.ButtonBase(c).FillWidth().
					Height(internal.ControlHeight(t, Small)).
					Padding(0, t.Space(3)).
					Radius(internal.ControlRadius(t, Small)).
					Gap(t.Space(2)).
					Disabled(it.Disabled).DimDisabled(false).Cursor(menuItemCursor(it.Disabled))
				fg := t.Text
				switch {
				case it.Disabled:
					fg = internal.TextDisabled(t)
				case it.Danger:
					fg = t.Danger
				}
				if !it.Disabled {
					switch {
					case row.Pressed():
						bg := internal.FillSecondary(t)
						if it.Danger {
							bg = BgHoverColor(t, t.Danger)
						}
						row.Background(bg)
					case row.Hovered():
						bg := internal.FillTertiary(t)
						if it.Danger {
							bg = BgColor(t, t.Danger)
						}
						row.Background(bg)
					}
				}
				row.Children(func() {
					if it.Icon != "" {
						Icon(c, it.Icon, IconSizeDIP(t.FontSize), IconColor(fg))
					}
					ui.Text(c, it.Label).TextColor(fg).FontSize(t.FontSize).SingleLine()
				})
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

// paginationCursor：antd 6.7.2 pagination/style/index.js:326、333、421
// 的页码项 / prev、next / jump pointer；:12-56、166、222、245 的禁用
// （整器 disabled，或首末页 prev/next 自带 -disabled）为 not-allowed。
// v1 页码项和箭头均 ButtonBase 默认 cursor 0，需要逐项设。
func paginationCursor(disabled bool) ui.Cursor {
	if disabled {
		return ui.CursorNotAllowed
	}
	return ui.CursorPointer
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
func Pagination(c *ui.Context, current *int, total int, opts ...PaginationOption) ui.Element {
	cfg := &paginationConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()

	row := ui.Row(c).Gap(t.Space(2)).AlignItems(ui.Center)
	// 每页条数：调用方给初始值，之后由控件自己保存（同 TablePageSize 的约定）。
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
		btn := ui.ButtonBase(c).
			Height(t.Space(8)).
			MinWidth(t.Space(8)).
			Padding(0, t.Space(1.5)).
			Radius(t.Radius).
			Border(1, ui.Transparent).
			Background(t.Surface).
			Center().
			Disabled(disabled).DimDisabled(false).
			Cursor(paginationCursor(disabled))
		fg, weight := t.Text, 400
		switch {
		case disabled:
			// antd disabled：项透明、文字禁用色；选中页描边 colorBorder、
			// 底色 controlItemBgActiveDisabled（colorFill）、文字禁用色。
			fg = internal.TextDisabled(t)
			btn.Background(ui.Transparent)
			if active {
				btn.Background(internal.Fill(t)).Border(1, t.Border)
			}
		case active:
			// antd 选中页：容器底色 + 主色描边 + 主色文字 + 600 字重；悬停描边 / 文字取 hover 阶。
			hover := HoverColor(t, t.Accent)
			btn.Border(1, t.Accent)
			fg, weight = t.Accent, 600
			if btn.Hovered() {
				btn.Border(1, hover)
				fg = hover
			}
		default:
			// 非选中页：悬停 colorBgTextHover、按下 colorBgTextActive。
			switch {
			case btn.Pressed():
				btn.Background(internal.Fill(t))
			case btn.Hovered():
				btn.Background(internal.FillSecondary(t))
			}
		}
		btn.Children(func() {
			ui.Text(c, label).TextColor(fg).FontSize(t.FontSize).FontWeight(weight).SingleLine()
		})
		if !disabled && btn.Clicked() && onClick != nil {
			onClick()
		}
		return btn
	}

	// 箭头页（‹ ›）：透明底、无描边，悬停 / 按下出灰底；图标 12px（fontSizeSM）。
	itemIcon := func(svg string, label string, disabled bool, onClick func()) {
		disabled = disabled || cfg.disabled
		btn := ui.ButtonBase(c).Size(t.Space(8), t.Space(8)).
			Padding(0).
			Radius(t.Radius).
			Center().Label(label).
			Disabled(disabled).DimDisabled(false).
			Cursor(paginationCursor(disabled))
		fg := t.Text
		if disabled {
			fg = internal.TextDisabled(t)
		} else {
			switch {
			case btn.Pressed():
				btn.Background(internal.Fill(t))
			case btn.Hovered():
				btn.Background(internal.FillSecondary(t))
			}
		}
		btn.Children(func() {
			Icon(c, svg, IconSizeDIP(t.Space(3)), IconColor(fg))
		})
		if !disabled && btn.Clicked() && onClick != nil {
			onClick()
		}
	}

	row.Children(func() {
		if cfg.showTotal {
			if itemTotal > 0 {
				ui.Text(c, sprintf(loc().PaginationTotalItemsFormat, itemTotal)).TextColor(t.Text). // antd total-text 继承 colorText
															FontSize(t.FontSize).Shrink(0).SingleLine()
			} else {
				ui.Text(c, sprintf(loc().PaginationTotalPagesFormat, pageCount)).TextColor(t.Text).
					FontSize(t.FontSize).SingleLine()
			}
		}
		// 上一页箭头：与其余页码项同级直接构建（无需再包一层 Children）。
		itemIcon(Left, loc().PaginationPrev, *current <= 1, func() {
			*current--
			fire()
		})
		pages := pageWindow(*current, pageCount)
		for _, p := range pages {
			if p == 0 { // 省略号（antd jump-prev/next 的 •••，禁用色）
				box := ui.Box(c).Size(t.Space(8), t.Space(8)).Center()
				box.Children(func() {
					ui.Text(c, "•••").TextColor(internal.TextDisabled(t)).FontSize(t.FontSize)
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
			Select(c, &cur, labels, Disabled(cfg.disabled)).MarginStart(t.Space(4))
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
			jumpHost := ui.Row(c).AlignItems(ui.Center).Gap(t.Space(1)).MarginStart(t.Space(4)) // 同 options：左外边距 16px
			jumpHost.Children(func() {
				// 可见文案与无障碍名分开：可见「跳至 … 页」（对齐 antd zh-CN），
				// 无障碍名仍用 loc().PaginationJumpLabel，避免与可见文本同字
				// 造成定位歧义。
				ui.Text(c, loc().PaginationJumpTo).TextColor(t.Text).FontSize(t.FontSize).SingleLine()
				box := ui.Row(c).Width(t.Space(12.5)) // antd quickJumperInputWidth = 50px
				box.Children(func() {
					TextInput(c, jump, Size(Middle), Disabled(cfg.disabled), AriaLabel(loc().PaginationJumpLabel), OnSubmit(func() {
						if cfg.disabled {
							return
						}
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
				ui.Text(c, loc().PaginationPageUnit).TextColor(t.Text).FontSize(t.FontSize).SingleLine()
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
func Sidebar(c *ui.Context, selected *string, fn func(), opts ...SidebarOption) ui.Element {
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
	col := ui.Column(c).FillHeight().Shrink(0).Width(t.Space(cfg.width)).
		// 水平留白由条目自身的 Margin(0, Space(1)) 提供：Column 的水平 Padding 不参与
		// 子项 FillWidth 的宽度计算，叠加会让选中高亮越过右侧分割线。
		Padding(t.Space(1), 0, t.Space(1), 0).Border(1, internal.SplitColor(t)).BorderWidth(0, 1, 0, 0)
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
func SidebarItem(c *ui.Context, id, label string, opts ...SidebarItemOption) ui.Element {
	if id == "" {
		id = label
	}
	cfg := &sidebarItemConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	return sidebarItem(c, id, label, cfg.icon)
}

// sidebarItem 自绘 antd Menu 条目：40px 高、左右各 4px 外边距、圆角 8、内边距 16
// （分区内 28），点击写回 selected。
func sidebarItem(c *ui.Context, id, label string, svg *ui.SVG) ui.Element {
	t := c.Theme()
	padX := t.Space(4)
	if sidebarDepthCurrent() > 0 {
		padX = internal.Rem(t, 2)
	}
	// 不用 FillWidth：它按父容器全宽解析、Margin 约束不住，选中 / 悬停底色会
	// 越过右缘 4px 盖住分割线；Sidebar 的条目都在 Column 里，交叉轴默认拉伸，
	// 宽度自然是「列宽 − 左右外边距」（antd 条目 width: calc(100% - 8px)）。
	el := ui.ButtonBase(c).
		Height(internal.ControlHeight(t, Large)).
		Margin(0, t.Space(1)).
		Padding(0, padX).
		Radius(internal.ControlRadius(t, Large)).
		Gap(internal.Rem(t, 0.71)).
		Justify(ui.Start).
		AlignItems(ui.Center).Label(label)
	chosen := sidebarSelChosen(id)
	fg := t.Text
	switch {
	case chosen:
		el.Background(SelectionBg(t))
		fg = t.Accent
	case el.Hovered():
		el.Background(internal.FillSecondary(t))
	}
	el.Children(func() {
		if svg != nil {
			ui.Icon(c, svg).Width(t.FontSize).Height(t.FontSize).TextColor(fg)
		}
		ui.Text(c, label).TextColor(fg).FontSize(t.FontSize).SingleLine()
	})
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
func SidebarSection(c *ui.Context, title string, fn func(), opts ...SidebarSectionOption) ui.Element {
	cfg := &sidebarSectionConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		open := cfg.open
		if open == nil && cfg.collapsible {
			// 非受控的可折叠分区：展开状态存元素局部。
			open = ui.Local(col, "ant.sidebar.section.open", func() bool { return false })
		}
		if open == nil {
			head := ui.Row(c).FillWidth().Padding(t.Space(2), t.Space(4)).AlignItems(ui.Center)
			head.Children(func() {
				ui.Text(c, title).TextColor(internal.TextTertiary(t)).FontSize(t.FontSize).
					LineHeight(bodyLineHeight).SingleLine()
			})
		} else {
			head := ui.ButtonBase(c).FillWidth().Height(internal.ControlHeight(t, Large)).
				Margin(0, t.Space(1)).Padding(0, t.Space(4)).Radius(internal.ControlRadius(t, Large)).
				Justify(ui.SpaceBetween).Label(title)
			if head.Hovered() {
				head.Background(internal.FillSecondary(t))
			}
			head.Children(func() {
				// 可折叠分区标题（antd SubMenu 标题）取 colorText；仅不可折叠分组才是灰色。
				ui.Text(c, title).TextColor(t.Text).FontSize(t.FontSize).SingleLine()
				arrow := Down
				if *open {
					arrow = Up
				}
				Icon(c, arrow, IconSizeDIP(t.Space(3)), IconColor(internal.TextTertiary(t)))
			})
			if head.Clicked() {
				*open = !*open
			}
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
