package ant

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// paginationJumpMotion 对齐 antd 6.7.2 pagination/style/index.js:264-301：
// jump-prev/jump-next 的 `.ant-pagination-item-link-icon` 与
// `.ant-pagination-item-ellipsis` 都是 `transition: all 200ms`（未写
// timing-function → CSS 默认 ease）；hover 时图标 opacity 0→1、省略号 1→0。
var paginationJumpMotion = ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}

// PaginationOption 定制 Pagination。
type PaginationOption func(*paginationConfig)

type paginationConfig struct {
	onChange  func(page int)
	disabled  bool
	showTotal bool
	pageSize  int // 初始每页条数；0 表示不启用每页条数选择
	quickJump bool
	sizeKind  SizeKind // PaginationSize；零值即 SizeMiddle（默认32px项）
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

// PaginationSize 设置分页尺寸档（antd Pagination size）：Small 对齐 antd 的
// size="small"（页码/箭头/省略号 24×24、项间距4px、快跳输入框24高44宽、
// options 左外边距2px，size changer 为 Small Select）；Large 为 40×40、
// 项间距12px、快跳输入框40高50宽、options 左外边距16px；Middle/零值为
// antd 默认 32×32、间距8px、快跳框32高50宽、options 左距16px。圆角与14px
// 文字字号三档不变（antd small/large 只改 item-size/spacing 与 Input 尺寸）。
func PaginationSize(s SizeKind) PaginationOption {
	return func(c *paginationConfig) { c.sizeKind = s }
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
// 样式对齐 antd 6.7.2：默认 32×32 页码项、6px 圆角（PaginationSize 可选
// Small 24×24 / Large 40×40 及其项间距、快跳框尺寸）；选中页白底 + 主色描边 +
// 主色文字（600 字重），非选中项悬停 / 按下出灰底，首尾带上一页 / 下一页箭头。
func Pagination(current *ui.Signal[int], total int, opts ...PaginationOption) ui.Element {
	c := ui.Current()
	cfg := &paginationConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	switch cfg.sizeKind {
	case Small, Large:
	default:
		cfg.sizeKind = Middle
	}
	// antd pagination/style/index.js:464-474 的 item-size-actual 与
	// item-spacing-actual（controlHeight / controlHeightSM / controlHeightLG、
	// marginXS / marginXXS / marginSM）及 quick-jumper 的小/大输入档。
	itemUnits, gapUnits, optionsMarginUnits, quickWidthUnits := float32(8), float32(2), float32(4), float32(12.5)
	quickSize := Middle
	switch cfg.sizeKind {
	case Small:
		itemUnits, gapUnits, optionsMarginUnits, quickWidthUnits = 6, 1, 0.5, 11
		quickSize = Small
	case Large:
		itemUnits, gapUnits, quickWidthUnits = 10, 3, 12.5
		quickSize = Large
	}

	// 组件内状态：每页条数（初始值由 PaginationPageSize 给出，之后由控件保存）
	// 与快跳输入框；都在顶层创建一次，不放进 ui.Dynamic 的构建回调。
	size := ui.NewSignal(cfg.pageSize)
	jump := ui.NewSignal("")
	// 省略号悬停态：antd 的 jump-prev / jump-next 悬停时把 ••• 换成双箭头。
	// 页码窗口最多两个省略号，用两个信号（不放进 Dynamic 里重建）。
	jumpHover := [2]*ui.Signal[bool]{ui.NewSignal(false), ui.NewSignal(false)}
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

	row := ui.Row().Style(s.Gap(t.Space(gapUnits)), s.Align(s.Center))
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

			// 页码项（默认 32×32，PaginationSize 三档）：圆角 6、容器底色 + 透明描边；内边距 6px（marginXXS×1.5）。
			item := func(label string, active, disabled bool, onClick func()) ui.Element {
				disabled = disabled || cfg.disabled
				attrs := []s.Attr{
					s.Height(t.Space(itemUnits)),
					s.MinWidth(t.Space(itemUnits)),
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
					hover := HoverColor(t, t.Accent)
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
				// 当前页向读屏报告 selected（antd 的 active page 语义）。
				btn.AccessSelected(active)
				btn.Children(func() {
					ui.Text(label).Style(s.FontSize(t.FontSize), s.FontWeight(s.Weight(weight)), s.SingleLine(true))
				})
				if !disabled && onClick != nil {
					btn.OnClick(onClick)
				}
				// 禁用项不进入焦点、不接受输入，并向读屏报告 disabled
				// （antd Pagination disabled 的行为）；颜色已由 fg / 描边
				// 逐项画好，关掉 Disabled 的自动半透明置灰以免再叠一层。
				btn.Disabled(disabled).DimDisabled(false)
				return btn
			}

			// 箭头页（‹ ›）：透明底、无描边，悬停 / 按下出灰底；图标 12px（fontSizeSM）。
			itemIcon := func(svg string, label string, disabled bool, onClick func()) ui.Element {
				disabled = disabled || cfg.disabled
				fg := s.Palette.Text
				attrs := []s.Attr{
					s.Width(t.Space(itemUnits)),
					s.Height(t.Space(itemUnits)),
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
				btn.Disabled(disabled).DimDisabled(false)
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
			ellipsis := 0
			seenCur := false
			for _, p := range pageWindow(cur, pageCount) {
				if p == 0 {
					// 省略号（antd jump-prev / jump-next）：悬停显示双箭头、点击
					// 按方向跳 5 页；普通态是 •••，禁用态不可交互（保持 •••）。
					hs := jumpHover[ellipsis%2]
					ellipsis++
					delta := -5
					label := loc().PaginationPrev
					if seenCur {
						delta = 5
						label = loc().PaginationNext
					}
					target := clampPage(cur+delta, pageCount)
					hsig := hs
					pagerEllipsis(t, delta, cfg.disabled, hsig, label, t.Space(itemUnits), func() {
						hsig.Set(false)
						if target != current.Peek() {
							current.Set(target)
							fire()
						}
					})
					continue
				}
				if p == cur {
					seenCur = true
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
				// antd .ant-pagination-options：MarginStart 默认16px（与前面的页码项间距8px合计24px）；small 为2px（加4px项间距合计6px）。
				Select(perPage, labels, Size(cfg.sizeKind), Disabled(cfg.disabled), OnChange(func() {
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
				})).Style(s.MarginStart(t.Space(optionsMarginUnits)))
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
				// antd 的快跳是「跳至 [默认50px 输入框；small 44px] 页」：输入框定宽、与页码项同高，
				// 不能 FillWidth（否则会拉成整行大空框）。
				jumpHost := ui.Row().Style(s.Align(s.Center), s.Gap(t.Space(1)), s.MarginStart(t.Space(optionsMarginUnits))) // 同 options：默认左外边距 16px
				jumpHost.Children(func() {
					// 可见文案与无障碍名分开：可见「跳至 … 页」（对齐 antd zh-CN），
					// 无障碍名仍用 loc().PaginationJumpLabel，避免与可见文本同字
					// 造成定位歧义。
					ui.Text(loc().PaginationJumpTo).Style(s.TextColor(s.Palette.Text), s.FontSize(t.FontSize), s.SingleLine(true))
					box := ui.Row().Style(s.Width(t.Space(quickWidthUnits))) // antd quickJumperInputWidth 50px；small 44px
					box.Children(func() {
						TextInput(jump, Size(quickSize), AriaLabel(loc().PaginationJumpLabel), Disabled(cfg.disabled), OnSubmit(func() {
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

// pagerEllipsis 构建 antd Pagination 的 jump-prev / jump-next 省略号：
// 常态是禁用色的 •••，悬停时换成主色双箭头（方向由 delta 的正负决定），
// 点击由调用方按 5 页（rc-pagination 的默认 jump 步长）钳制跳页。
// disabled 时保持 ••• 文本、不可交互；label 复用上一页 / 下一页的读屏名
// （antd 的 jump 按钮同样使用该 title）。
func pagerEllipsis(t *ui.Theme, delta int, disabled bool, hover *ui.Signal[bool], label string, itemSize float32, jump func()) ui.Element {
	attrs := []s.Attr{
		s.Width(itemSize),
		s.MinWidth(itemSize),
		s.Height(itemSize),
		s.Padding(0),
		s.Radius(t.Radius),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(s.Transparent),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true}),
	}
	if !disabled {
		attrs = append(attrs,
			s.Hover(s.Background(internal.FillSecondary(t))),
			s.Pressed(s.Background(internal.Fill(t))),
		)
	}
	btn := ui.ButtonBase().Style(attrs...).Label(label)
	btn.Children(func() {
		// 两层常驻、同位置叠放，hover 时只切 opacity（不再用 ui.Dynamic 硬切）；
		// 不可见层同时 AccessHidden，读屏只看到当前显示的那一层。
		ellipsisLayer := ui.Box().Style(
			s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0),
			s.Align(s.Center), s.Justify(s.Center),
			ui.Animate(&ui.Transition{Animation: paginationJumpMotion, Opacity: true}),
			s.Opacity(func() float32 {
				if !disabled && hover.Get() {
					return 0
				}
				return 1
			}),
		).PassThrough(true).AccessHidden(func() bool { return !disabled && hover.Get() })
		ellipsisLayer.Children(func() {
			ui.Text("•••").Style(s.TextColor(internal.TextDisabled(t)), s.FontSize(t.FontSize))
		})
		iconLayer := ui.Row().Style(
			s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0),
			s.Gap(0), s.Align(s.Center), s.Justify(s.Center),
			ui.Animate(&ui.Transition{Animation: paginationJumpMotion, Opacity: true}),
			s.Opacity(func() float32 {
				if !disabled && hover.Get() {
					return 1
				}
				return 0
			}),
		).PassThrough(true).AccessHidden(func() bool { return disabled || !hover.Get() })
		iconLayer.Children(func() {
			for i := 0; i < 2; i++ {
				if delta < 0 {
					Icon(Left, IconSizeDIP(t.Space(2.25)), IconColor(s.Palette.Accent))
				} else {
					Icon(Right, IconSizeDIP(t.Space(2.25)), IconColor(s.Palette.Accent))
				}
			}
		})
	})
	if !disabled {
		btn.OnHover(func(in bool) { hover.Set(in) })
		btn.OnClick(jump)
	}
	btn.Disabled(disabled).DimDisabled(false)
	return btn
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
