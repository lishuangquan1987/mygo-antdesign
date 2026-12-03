package ant

import (
	"fmt"
	"strconv"
	"strings"
	"sync"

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
	Menu    []MenuItemData
	OnClick func()
}

// BreadcrumbOption 定制 Breadcrumb。
type BreadcrumbOption func(*breadcrumbConfig)

type breadcrumbConfig struct {
	separator string
	onClick   func(index int)
}

// BreadcrumbSeparator 自定义分隔符（antd separator，默认 "/"）。
func BreadcrumbSeparator(s string) BreadcrumbOption {
	return func(c *breadcrumbConfig) { c.separator = s }
}

// BreadcrumbOnClick 任一项被点击时的回调（下标为该项序号；antd items[].onClick
// 的统一形式）。带 Href 的项仍会打开链接。
func BreadcrumbOnClick(fn func(index int)) BreadcrumbOption {
	return func(c *breadcrumbConfig) { c.onClick = fn }
}

// Breadcrumb 面包屑（antd Breadcrumb）：显示当前页面在层级结构中的位置；
// 非末项为 45% 文字色的链接（悬停变正文色并出浅底），末项为正文色当前页，
// 分隔符「/」两侧各留 8px：
//
//	ant.Breadcrumb(c, []ant.BreadcrumbItem{
//	    {Title: "首页", Icon: ant.Home, Href: "/"},
//	    {Title: "组件", Menu: []ant.MenuItemData{{Label: "通用"}, {Label: "布局"}}},
//	    {Title: "按钮"},
//	})
func Breadcrumb(c *ui.Context, items []BreadcrumbItem, opts ...BreadcrumbOption) ui.Element {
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
			i, it := i, it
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
					Icon(c, Down, internal.FontText(t, 0.86), WithColor(fg))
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
		Icon(c, icon, iconSize, WithColor(color))
		ui.Text(c, title).TextColor(color).FontSize(c.Theme().FontSize)
	})
}

// Breadcrumbs 字符串项的面包屑（MyGo ui.Breadcrumbs 的签名）：chosen 为当前层级，
// 点击某一项即把 *chosen 设为其下标：
//
//	ant.Breadcrumbs(c, []string{"首页", "列表", "详情"}, &level)
func Breadcrumbs(c *ui.Context, items []string, chosen *int) ui.Element {
	bi := make([]BreadcrumbItem, len(items))
	for i, s := range items {
		bi[i] = BreadcrumbItem{Title: s}
	}
	return Breadcrumb(c, bi, BreadcrumbOnClick(func(i int) { *chosen = i }))
}

// TabsOption 定制 Tabs。
type TabsOption func(*tabsConfig)

type tabsConfig struct {
	onChange func(index int)
	card     bool
	centered bool
	size     internal.SizeKind
}

// TabsOnChange 页签切换回调（antd Tabs onChange）。
func TabsOnChange(fn func(index int)) TabsOption {
	return func(c *tabsConfig) { c.onChange = fn }
}

// TabsCard 卡片式页签（antd Tabs type="card"）：页签带描边与浅底，
// 选中项白底并盖住下边线。
func TabsCard() TabsOption { return func(c *tabsConfig) { c.card = true } }

// TabsCentered 页签居中排列（antd centered）。
func TabsCentered() TabsOption { return func(c *tabsConfig) { c.centered = true } }

// TabsSize 页签尺寸档（antd size）：小档矮一点、字号小一档。
func TabsSize(s SizeKind) TabsOption { return func(c *tabsConfig) { c.size = s } }

// Tabs 页签（antd Tabs）。selected 为选中下标，Changed 报告切换：
//
//	ant.Tabs(c, &tab, []string{"常规", "外观", "高级"}, ant.TabsOnChange(app.load))
//
// 样式对齐 antd v5：页签间距 32px、选中项主色 + 2px 下划线、悬停变主色，
// 整行底部 1px 分隔线。
func Tabs(c *ui.Context, selected *int, labels []string, opts ...TabsOption) ui.Element {
	cfg := &tabsConfig{}
	for _, o := range opts {
		o(cfg)
	}
	t := c.Theme()
	row := ui.Row(c).FillWidth().
		Gap(t.Space(8)).
		Border(1, t.Border).
		BorderWidth(0, 0, 1, 0)
	if cfg.card {
		row.Gap(0).AlignItems(ui.End)
	}
	if cfg.centered {
		row.Justify(ui.Center)
	}
	row.Children(func() {
		for i, label := range labels {
			i := i
			active := i == *selected
			var tab ui.Element
			if cfg.card {
				h := t.Space(8)
				if internal.SizeOf(cfg.size) == internal.SizeSmall {
					h = t.Space(6)
				}
				tab = ui.ButtonBase(c).
					Height(h).
					Padding(0, t.Space(4))
				// antd card 型页签：卡片顶角圆、只画上/左/右三边，
				// 底边由容器横线衔接；激活页签压住横线形成「连通」。
				tab.Border(1, t.Border).
					BorderWidth(1, 1, 0, 1).
					Radius(t.Radius, t.Radius, 0, 0)
				if active {
					tab.Background(t.Surface)
					// 用高度补 2px 压住容器底线：负底边距会把这一个页签整体
					// 往下推 2px，选中页签顶边与同排其它页签错位（锯齿）。
					tab.Height(h + t.Space(0.5))
				} else {
					tab.Background(internal.FillAlter(t))
				}
				tab.Children(func() {
					color := t.TextMuted
					if active {
						// antd v5 card 型页签选中项文字为主色（与线型页签一致）。
						color = t.Accent
					}
					ui.Text(c, label).TextColor(color).FontSize(t.FontSize).SingleLine()
				})
			} else {
				tab = ui.ButtonBase(c).Padding(t.Space(3), 0, 0, 0)
				tab.Children(func() {
					col := ui.Column(c).Gap(t.Space(1))
					col.Children(func() {
						color := t.Text
						if active {
							color = t.Accent
						} else if tab.Hovered() {
							color = t.AccentHover
						}
						ui.Text(c, label).TextColor(color).FontSize(t.FontSize).SingleLine()
						bar := ui.Box(c).FillWidth().Height(t.Space(0.5))
						if active {
							bar.Background(t.Accent)
						} else {
							bar.Background(ui.Transparent)
						}
						bar.Children(func() {})
					})
				})
			}
			if tab.Clicked() {
				if *selected != i {
					*selected = i
					if cfg.onChange != nil {
						cfg.onChange(i)
					}
				}
			}
		}
	})
	return row
}

// DropdownOption 定制 Dropdown。
type DropdownOption func(*dropdownConfig)

type dropdownConfig struct {
	disabled bool
}

// DropdownDisabled 禁用触发按钮。
func DropdownDisabled(b bool) DropdownOption { return func(c *dropdownConfig) { c.disabled = b } }

// MenuItemData 下拉菜单项（antd Menu.Item）。
type MenuItemData struct {
	Label    string
	Danger   bool
	Disabled bool
	// Separator 为 true 时该项是一条分隔线（Label 忽略）。
	Separator bool
	OnSelect  func()
}

// Dropdown 下拉菜单（antd Dropdown + Menu）：
//
//	ant.Dropdown(c, "操作", []ant.MenuItemData{
//	    {Label: "编辑", OnSelect: app.edit},
//	    {Separator: true},
//	    {Label: "删除", Danger: true, OnSelect: app.remove},
//	})
func Dropdown(c *ui.Context, label string, items []MenuItemData, opts ...DropdownOption) ui.Element {
	cfg := &dropdownConfig{}
	for _, o := range opts {
		o(cfg)
	}
	el := ui.MenuButton(c, label, func(m *ui.Menu) {
		for _, it := range items {
			if it.Separator {
				m.Separator()
				continue
			}
			mi := m.Item(it.Label)
			if it.Disabled {
				mi.Disabled(true)
			}
			if it.Danger {
				mi.Danger()
			}
			if mi.Chosen() && it.OnSelect != nil {
				it.OnSelect()
			}
		}
	})
	if cfg.disabled {
		el.Disabled(true)
	}
	return el
}

// PaginationOption 定制 Pagination。
type PaginationOption func(*paginationConfig)

type paginationConfig struct {
	onChange  func(page int)
	disabled  bool
	showTotal bool
	pageSize  *int
	quickJump bool
}

// OnPageChange 页码变化回调。
func OnPageChange(fn func(page int)) PaginationOption {
	return func(c *paginationConfig) { c.onChange = fn }
}

// PaginationDisabled 禁用整个分页器（antd disabled）。
func PaginationDisabled(b bool) PaginationOption {
	return func(c *paginationConfig) { c.disabled = b }
}

// PaginationShowTotal 显示总数文案（antd showTotal「共 N 页」）。
func PaginationShowTotal() PaginationOption {
	return func(c *paginationConfig) { c.showTotal = true }
}

// PaginationPageSize 启用每页条数（antd showSizeChanger）：此时 total 视为
// 条目总数（而非页数），页数按 *pageSize 折算，并提供 10/20/50/100 的选择。
func PaginationPageSize(size *int) PaginationOption {
	return func(c *paginationConfig) { c.pageSize = size }
}

// PaginationQuickJumper 显示页码快跳输入框（antd showQuickJumper）：
// 输入页码后按 Enter 跳转；超出范围时收敛到边界页。
func PaginationQuickJumper(b bool) PaginationOption {
	return func(c *paginationConfig) { c.quickJump = b }
}

// Pagination 分页器（antd Pagination）。current 由调用方持有（1 起）：
//
//	ant.Pagination(c, &page, 42, ant.OnPageChange(app.loadPage))
//
// 样式对齐 antd v5：32×32 页码、6px 圆角、选中主色底白字、非选中悬停
// 显示主色描边，首尾带上一页/下一页箭头。
func Pagination(c *ui.Context, current *int, total int, opts ...PaginationOption) ui.Element {
	cfg := &paginationConfig{}
	for _, o := range opts {
		o(cfg)
	}
	t := c.Theme()

	// 页数：默认 total 即页数；启用每页条数时 total 视为条目总数。
	pageCount := total
	itemTotal := 0
	if cfg.pageSize != nil && *cfg.pageSize > 0 {
		itemTotal = total
		pageCount = (total + *cfg.pageSize - 1) / *cfg.pageSize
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
		btn := ui.ButtonBase(c).
			Height(t.Space(8)).
			MinWidth(t.Space(8)).
			Padding(0, t.Space(2)).
			Radius(t.Radius).
			Center()
		fg := t.Text
		if active {
			btn.Background(t.Accent)
			fg = t.AccentText
		} else {
			btn.Border(1, ui.Transparent)
			if btn.Hovered() && !disabled {
				btn.Border(1, t.Accent)
				fg = t.Accent
			}
		}
		if disabled {
			// antd disabled 分页整体置灰：文字变弱，选中项不再是主色实底
			//（否则看起来仍可点）。
			fg = t.TextMuted
			if active {
				btn.Background(internal.FillAlter(t))
			}
		}
		btn.Children(func() {
			ui.Text(c, label).TextColor(fg).FontSize(t.FontSize).SingleLine()
		})
		if !disabled && btn.Clicked() && onClick != nil {
			onClick()
		}
		return btn
	}

	// 箭头页（‹ ›）：用 SVG 图标替代字符，保证在方形按钮内居中。
	itemIcon := func(svg string, label string, disabled bool, onClick func()) {
		disabled = disabled || cfg.disabled
		btn := ui.ButtonBase(c).Size(t.Space(8), t.Space(8)).
			Padding(0, t.Space(2)).
			Radius(t.Radius).
			Center().Label(label)
		fg := t.Text
		if btn.Hovered() && !disabled {
			btn.Border(1, t.Accent)
			fg = t.Accent
		}
		if disabled {
			fg = t.TextMuted
		}
		btn.Children(func() {
			Icon(c, svg, t.Space(3), WithColor(fg))
		})
		if !disabled && btn.Clicked() && onClick != nil {
			onClick()
		}
	}

	row := ui.Row(c).Gap(t.Space(2)).AlignItems(ui.Center)
	row.Children(func() {
		if cfg.showTotal {
			if itemTotal > 0 {
				ui.Text(c, internal.Sprintf(internal.Loc().PaginationTotalItemsFormat, itemTotal)).TextColor(t.TextMuted).
					FontSize(t.FontSize).SingleLine()
			} else {
				ui.Text(c, internal.Sprintf(internal.Loc().PaginationTotalPagesFormat, pageCount)).TextColor(t.TextMuted).
					FontSize(t.FontSize).SingleLine()
			}
		}
		row.Children(func() {
			itemIcon(Left, "上一页", *current <= 1, func() {
				*current--
				fire()
			})
		})
		pages := pageWindow(*current, pageCount)
		for _, p := range pages {
			p := p
			if p == 0 { // 省略号
				box := ui.Box(c).Size(t.Space(8), t.Space(8)).Center()
				box.Children(func() {
					ui.Text(c, "…").TextColor(t.TextMuted).FontSize(t.FontSize)
				})
				continue
			}
			item(fmt.Sprintf("%d", p), p == *current, false, func() {
				*current = p
				fire()
			})
		}
		itemIcon(Right, "下一页", *current >= pageCount, func() {
			*current++
			fire()
		})
		// 每页条数选择（antd showSizeChanger）。
		if cfg.pageSize != nil && *cfg.pageSize > 0 {
			cur := internal.Sprintf(internal.Loc().PaginationPerPageFormat, *cfg.pageSize)
			sel := Select(c, &cur, []string{"10 条/页", "20 条/页", "50 条/页", "100 条/页"})
			if cur != internal.Sprintf(internal.Loc().PaginationPerPageFormat, *cfg.pageSize) {
				var n int
				if _, err := fmt.Sscanf(cur, "%d", &n); err == nil && n > 0 {
					*cfg.pageSize = n
					*current = 1
					fire()
				}
			}
			_ = sel
		}
		// 页码快跳（antd showQuickJumper）：输入页码按 Enter 跳转。
		// 用 OnSubmit 回调而非 Submitted() 查询：嵌套在行容器内时
		// Submitted() 不逐层传播（见 docs/06 §11.4 排坑）。
		if cfg.quickJump && pageCount > 1 {
			jump := ui.Local(row, "ant.pagination.jump", func() string { return "" })
			// antd 的快跳是「跳至 [50px 输入框] 页」：输入框定宽、与页码项同高，
			// 不能 FillWidth（否则会拉成整行大空框）。
			jumpHost := ui.Row(c).AlignItems(ui.Center).Gap(t.Space(1))
			jumpHost.Children(func() {
				// 可见文案与无障碍名分开：可见「跳至 … 页」（对齐 antd zh-CN），
				// 无障碍名仍用 Loc().PaginationJumpLabel，避免与可见文本同字
				// 造成定位歧义。
				ui.Text(c, "跳至").TextColor(t.Text).FontSize(t.FontSize).SingleLine()
				box := ui.Row(c).Width(t.Space(12))
				box.Children(func() {
					Input(c, jump, InputSize(Middle), InputLabel(internal.Loc().PaginationJumpLabel), OnSubmit(func() {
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
				ui.Text(c, "页").TextColor(t.Text).FontSize(t.FontSize).SingleLine()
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
		add(1, 2, 3, 4, 0, total)
	case cur >= total-2:
		add(1, 0, total-3, total-2, total-1, total)
	default:
		add(1, 0, cur-1, cur, cur+1, 0, total)
	}
	return out
}

// Steps 步骤条（antd Steps）。current 为当前步骤下标（0 起），之前的
// 步骤显示完成态：
//
//	ant.Steps(c, &step, []string{"填写信息", "确认订单", "支付"})
func Steps(c *ui.Context, current *int, labels []string, opts ...StepsOption) ui.Element {
	cfg := &stepsConfig{error: -1}
	for _, o := range opts {
		o(cfg)
	}
	t := c.Theme()
	if cfg.vertical {
		return stepsVertical(c, t, current, labels, cfg)
	}

	// AlignItems(Start) + 连接线 MarginTop：让线落在圆心高度
	//（圆 Size(Space(8))，圆心距顶 Space(4)，线高 Space(0.5)）。
	row := ui.Row(c).FillWidth().Padding(0, t.Space(4)).AlignItems(ui.Start)
	if cfg.dot {
		// 点状模式没有圆圈高度撑起垂直空间，补一点上内边距避免圆点被裁。
		row.Padding(t.Space(1), t.Space(4))
	}
	row.Children(func() {
		for i, label := range labels {
			if i > 0 {
				// 连接线：完成的实心，未完成的描边。
				line := ui.Box(c).Grow(1).Height(t.Space(0.5)).
					Margin(t.Space(3.75), 0, 0, 0).
					Border(1, t.Border)
				if i <= *current {
					line.BorderStyle(ui.BorderSolid)
					line.Border(1, t.Accent)
				}
				line.BorderWidth(0, 0, 1, 0)
				line.Children(func() {})
			}
			done := i < *current
			now := i == *current
			failed := i == cfg.error

			item := ui.Column(c).Gap(t.Space(1)).AlignItems(ui.Center)
			item.Children(func() {
				if cfg.dot {
					// antd progressDot：已完成/当前为实心点，未开始为浅色点。
					d := t.Space(2)
					dotColor := internal.LayoutBg(t).Mix(t.Text, 0.15)
					switch {
					case failed:
						dotColor = t.Danger
					case done, now:
						dotColor = t.Accent
					}
					dot := ui.Box(c).Size(d, d).Radius(t.Space(1)).Background(dotColor)
					dot.Children(func() {})
					color := t.TextMuted
					if now || done {
						color = t.Text
					}
					if failed {
						color = t.Danger
					}
					ui.Text(c, label).TextColor(color).FontSize(t.FontSize).SingleLine()
					return
				}
				d := t.Space(8)
				if cfg.small {
					d = t.Space(6)
				}
				circle := ui.Box(c).Size(d, d).Radius(d / 2).Center()
				switch {
				case failed:
					// antd status="error"：红圈白叉。
					circle.Background(t.Danger)
					circle.Label("出错")
					circle.Children(func() {
						Icon(c, Close, t.Space(3.5), WithColor(t.AccentText))
					})
				case done:
					circle.Background(t.Accent)
					circle.Label("已完成")
					circle.Children(func() {
						Icon(c, Check, t.Space(3.5), WithColor(t.AccentText))
					})
				case now:
					circle.Background(t.Accent.Mix(internal.LayoutBg(t), 0.85))
					circle.Border(1, t.Accent)
					circle.Children(func() {
						ui.Textf(c, "%d", i+1).TextColor(t.Accent).FontSize(internal.Rem(t, 1.14))
					})
				default:
					circle.Background(internal.LayoutBg(t).Mix(t.Text, 0.05))
					circle.Children(func() {
						ui.Textf(c, "%d", i+1).TextColor(t.TextMuted).FontSize(internal.Rem(t, 1.14))
					})
				}
				color := t.TextMuted
				if now || done {
					color = t.Text
				}
				if failed {
					color = t.Danger
				}
				ui.Text(c, label).TextColor(color).FontSize(t.FontSize).SingleLine()
			})
		}
	})
	return row
}

// stepsConfig 定制 Steps。
type stepsConfig struct {
	vertical bool
	error    int // 出错的步骤下标，-1 表示无
	dot      bool
	small    bool
}

// StepsSize 小号步骤条（antd size="small"）：圆圈与字号整体收一档。
func StepsSizeSmall() StepsOption { return func(c *stepsConfig) { c.small = true } }

// StepsDot 点状步骤条（antd progressDot）：用小圆点代替编号圆圈。
func StepsDot() StepsOption { return func(c *stepsConfig) { c.dot = true } }

// StepsOption 定制 Steps。
type StepsOption func(*stepsConfig)

// StepsVertical 竖向步骤条（antd direction="vertical"）。
func StepsVertical() StepsOption { return func(c *stepsConfig) { c.vertical = true } }

// StepsError 指定出错步骤（antd status="error"）。
func StepsError(i int) StepsOption { return func(c *stepsConfig) { c.error = i } }

// stepsVertical 竖向排布：左列圆点与竖线，右列标题。
func stepsVertical(c *ui.Context, t *ui.Theme, current *int, labels []string, cfg *stepsConfig) ui.Element {
	col := ui.Column(c).FillWidth().Padding(t.Space(2), 0)
	col.Children(func() {
		for i, label := range labels {
			i := i
			done := i < *current
			now := i == *current
			failed := i == cfg.error

			row := ui.Row(c).FillWidth().AlignItems(ui.Start).Gap(t.Space(2))
			row.Children(func() {
				// 左侧：圆点 + 向下的竖线（竖线在圆点正下方居中，
				// 之前画在文字列里导致连接线错位）。
				left := ui.Column(c).AlignItems(ui.Center).Gap(t.Space(1))
				left.Children(func() {
					circle := ui.Box(c).Size(t.Space(8), t.Space(8)).Radius(t.Space(4)).Center()
					switch {
					case failed:
						circle.Background(t.Danger)
						circle.Children(func() {
							Icon(c, Close, t.Space(3.5), WithColor(t.AccentText))
						})
					case done:
						circle.Background(t.Accent)
						circle.Children(func() {
							Icon(c, Check, t.Space(3.5), WithColor(t.AccentText))
						})
					case now:
						circle.Background(t.Accent.Mix(internal.LayoutBg(t), 0.85))
						circle.Border(1, t.Accent)
						circle.Children(func() {
							ui.Textf(c, "%d", i+1).TextColor(t.Accent).FontSize(internal.Rem(t, 1.14))
						})
					default:
						circle.Background(internal.LayoutBg(t).Mix(t.Text, 0.05))
						circle.Children(func() {
							ui.Textf(c, "%d", i+1).TextColor(t.TextMuted).FontSize(internal.Rem(t, 1.14))
						})
					}
					if i < len(labels)-1 {
						// 已完成的步骤之后那段连接线用主色，与横向步骤条的
						// `i <= current` 判定保持一致（否则竖向流程看起来全程未开始）。
						lineColor := t.Border
						if done {
							lineColor = t.Accent
						}
						ui.Box(c).Width(t.Space(0.5)).Height(t.Space(3)).Background(lineColor)
					}
				})
				body := ui.Column(c).Grow(1).Gap(t.Space(0.5)).Padding(t.Space(1), 0, 0, 0)
				body.Children(func() {
					color := t.TextMuted
					if now || done {
						color = t.Text
					}
					if failed {
						color = t.Danger
					}
					ui.Text(c, label).TextColor(color).FontSize(t.FontSize).SingleLine()
				})
			})
		}
	})
	return col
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

// Sidebar 侧栏导航（antd Menu / Layout.Sider）：分区 + 条目 + 选中态，
// 复用 MyGo 的 Sidebar（键盘导航、滚动、选中项跟随）：
//
//	var chosen string
//	ant.Sidebar(c, &chosen, func() {
//	    ant.SidebarSection(c, "收件箱", nil, func() {
//	        ant.SidebarItem(c, "inbox", "收件箱")
//	        ant.SidebarItem(c, "sent", "已发送")
//	    })
//	})
func Sidebar(c *ui.Context, selected *string, fn func(), opts ...SidebarOption) ui.Element {
	cfg := &sidebarConfig{width: 48}
	for _, o := range opts {
		o(cfg)
	}
	t := c.Theme()
	sidebarSelPush(selected)
	defer sidebarSelPop()
	return ui.Sidebar(c, selected, fn).
		Width(t.Space(cfg.width)).
		FillHeight()
}

// SidebarItem 侧栏条目（无图标）。选中态对齐 antd Menu：主色 12% 浅底 +
// 主色文字（亮色 ≈ #e6f4ff/#1677ff，暗色同理派生）。
func SidebarItem(c *ui.Context, id, label string) ui.Element {
	el := ui.SidebarItem(c, id, nil, label)
	return styleSidebarItem(c, el, id)
}

// SidebarItemWithIcon 带图标的侧栏条目。
func SidebarItemWithIcon(c *ui.Context, id, label string, svg *ui.SVG) ui.Element {
	el := ui.SidebarItem(c, id, svg, label)
	return styleSidebarItem(c, el, id)
}

// styleSidebarItem 覆盖 MyGo 侧栏未聚焦时的灰色选中底为 antd 主色浅底。
// 键盘聚焦时框架的焦点环仍会绘制，导航可用性不变。
func styleSidebarItem(c *ui.Context, el ui.Element, id string) ui.Element {
	if sidebarSelChosen(id) {
		t := c.Theme()
		el.Background(t.Accent.Mix(t.Surface, 0.88)).TextColor(t.Accent)
	}
	return el
}

// SidebarSection 侧栏分区；open 为 nil 时始终展开。
func SidebarSection(c *ui.Context, title string, open *bool, fn func()) ui.Element {
	return ui.SidebarSection(c, title, open, fn)
}
