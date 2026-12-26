package ant

import (
	"slices"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// transferItemColorMotion 对齐 antd transfer/style/index.js:170-175：列表项
// list-content-item 声明 transition: all 300ms（未写 timing-function → CSS
// 默认 ease）。本库行的 hover（SurfaceHover）与勾选底色（SelectionBg）状态
// 变化由 Colors 过渡补间。
var transferItemColorMotion = ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}

// TransferItem 穿梭框的一项。
type TransferItem struct {
	// Key 唯一标识（已选列表 *right 写的是 Key）；留空时用 Label。
	// 同一列表内须唯一，与 TreeNode.Key / CollapseItem.Key 同一约定。
	Key string
	// Label 显示文字（搜索也按它过滤）。
	Label string
	// Disabled 单条禁用（antd dataSource[].disabled）：仍显示，但不勾选、不可
	// 被全选/反选选中、不参与移动；行与复选框呈禁用色。
	Disabled bool
}

// TransferTitles 两列标题（默认「未选」/「已选」）。
func TransferTitles(left, right string) ControlOption {
	return func(c *controlConfig) { c.transferTitles = [2]string{left, right} }
}

// TransferSearchable 两列都显示搜索框（antd showSearch），按 Label 过滤。
func TransferSearchable() ControlOption {
	return func(c *controlConfig) { c.transferSearchable = true }
}

// Transfer 穿梭框（antd Transfer）：左列候选、右列已选，中间按钮移动。
// 交互：点击行选中（可多选），▶ 移到右列、◀ 移回左列。right 为调用方持有的
// 已选 Key 列表信号（保持 items 顺序）；右列变化后经共享选项 OnChange 回调，
// 读取 right 信号即可：
//
//	right := ui.NewSignalFunc([]string(nil), slices.Equal)
//	ant.Transfer(right, items, ant.OnChange(func() { app.save(right.Peek()) }))
//
// 共享选项 Disabled / OnChange / AriaLabel 与专属选项 TransferTitles /
// TransferSearchable 可用；Disabled 禁用整个穿梭框（行、搜索框与移动按钮）。
// 单条禁用用 TransferItem.Disabled；全选 / 反选在列表头的下拉里（antd
// header-dropdown，hover 或点击箭头唤出）。
// Size / Loading / Placeholder / AllowClear / Invalid / OnClick 不生效。
//
// 与 v1 的差异：right 绑定由 *[]string 改为 *ui.Signal[[]string]；内部的
// 勾选集、两侧搜索词都改用 ui.NewSet / ui.NewSignal，不再逐帧同步或轮询。
func Transfer(right *ui.Signal[[]string], items []TransferItem, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)
	// Key 留空回退到 Label（拷贝一份，不改调用方的切片）。
	keys := make([]TransferItem, len(items))
	for i, it := range items {
		if it.Key == "" {
			it.Key = it.Label
		}
		keys[i] = it
	}
	items = keys
	leftTitle, rightTitle := cfg.transferTitles[0], cfg.transferTitles[1]
	if leftTitle == "" {
		leftTitle = loc().TransferLeftTitle
	}
	if rightTitle == "" {
		rightTitle = loc().TransferRightTitle
	}
	// 新增 Locale 字段对旧的自定义 Locale 可能是零值（SetLocale 整体替换），
	// 这里逐个回退到 DefaultLocale 的默认文案，保持兼容。
	dl := DefaultLocale()
	selectAllText, deselectAllText := loc().TransferSelectAll, loc().TransferDeselectAll
	if selectAllText == "" {
		selectAllText = dl.TransferSelectAll
	}
	if deselectAllText == "" {
		deselectAllText = dl.TransferDeselectAll
	}
	invertText := loc().TransferSelectInvert
	if invertText == "" {
		invertText = dl.TransferSelectInvert
	}
	selectMenuText := loc().TransferSelectMenu
	if selectMenuText == "" {
		selectMenuText = dl.TransferSelectMenu
	}

	// 控件自管状态：构造时创建一次（不在绑定或回调里新建信号）。
	picked := ui.NewSet[string]()  // 当前勾选（待移动）的 Key
	queryLeft := ui.NewSignal("")  // 左列搜索词
	queryRight := ui.NewSignal("") // 右列搜索词

	// 两列等高（antd Transfer 列表固定高度、容器 align-items: stretch）；
	// 列与操作列间距 antd actions margin: 0 8px（Space(2)）。
	host := ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Stretch))
	if cfg.label != "" {
		host.Label(cfg.label)
	}
	if cfg.disabled {
		host.Disabled(true).DimDisabled(false)
	}

	// onRight 读取已选集合（订阅 right 信号）；仅在绑定 / 事件处理器中调用。
	onRight := func() map[string]bool {
		vals := right.Get()
		m := make(map[string]bool, len(vals))
		for _, k := range vals {
			m[k] = true
		}
		return m
	}
	// sideItems 返回某一侧的条目（保持 items 顺序）。
	sideItems := func(toRight bool) []TransferItem {
		m := onRight()
		out := make([]TransferItem, 0, len(items))
		for _, it := range items {
			if m[it.Key] == toRight {
				out = append(out, it)
			}
		}
		return out
	}
	// 两侧条目按 right 记忆化：计数文本、列表与箭头状态共享结果，避免
	// 每次绑定/重建都全量扫描 items 并分配 map（大列表 O(n²)）。
	leftItems := ui.NewMemoFunc(func() []TransferItem { return sideItems(false) }, slices.Equal)
	rightItems := ui.NewMemoFunc(func() []TransferItem { return sideItems(true) }, slices.Equal)
	// filterSide 返回某一侧经过搜索过滤后的可见条目（保持 items 顺序）。
	// antd 的列表头计数、全选三态与行列表都基于过滤后的可见项。
	filterSide := func(toRight bool, query *ui.Signal[string]) []TransferItem {
		var shown []TransferItem
		if toRight {
			shown = rightItems.Get()
		} else {
			shown = leftItems.Get()
		}
		if cfg.transferSearchable {
			q := strings.ToLower(strings.TrimSpace(query.Get()))
			if q != "" {
				filtered := make([]TransferItem, 0, len(shown))
				for _, it := range shown {
					if strings.Contains(strings.ToLower(it.Label), q) {
						filtered = append(filtered, it)
					}
				}
				shown = filtered
			}
		}
		return shown
	}

	// move 把已勾选的条目移到另一侧：按 items 顺序重建已选列表并写回信号。
	move := func(toRight bool) {
		if cfg.disabled {
			return
		}
		m := make(map[string]bool, len(right.Peek()))
		for _, k := range right.Peek() {
			m[k] = true
		}
		changed := false
		for _, it := range items {
			if it.Disabled || !picked.Has(it.Key) {
				continue
			}
			picked.Delete(it.Key)
			if m[it.Key] != toRight {
				m[it.Key] = toRight
				changed = true
			}
		}
		if !changed {
			return
		}
		out := make([]string, 0, len(m))
		for _, it := range items {
			if m[it.Key] {
				out = append(out, it.Key)
			}
		}
		right.Set(out)
		if cfg.onChg != nil {
			cfg.onChg()
		}
	}

	panel := func(title string, toRight bool, query *ui.Signal[string]) ui.Element {
		// 禁用时整列铺 colorBgContainerDisabled（antd .ant-transfer-disabled）。
		bg := s.Palette.Surface
		if cfg.disabled {
			bg = internal.FillDisabled(t)
		}
		col := ui.Column().Style(
			s.Width(t.Space(45)),
			s.Height(t.Space(50)), // antd listHeight 200：固定高 + 内部滚动（不随条数增长）
			s.Radius(t.Radius),
			s.Background(bg),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
		)
		// visible 是当前搜索过滤后的可见项；status 0=未选 1=部分 2=全选（antd 三态）。
		visible := func() []TransferItem { return filterSide(toRight, query) }
		// enabled 是可见项里未单条禁用的项：全选 / 反选 / 计数只作用于它们
		// （antd getEnabledItemKeys(filteredItems)）；disabled 行仍计入总数与列表。
		enabled := func() []TransferItem {
			shown := visible()
			out := make([]TransferItem, 0, len(shown))
			for _, it := range shown {
				if !it.Disabled {
					out = append(out, it)
				}
			}
			return out
		}
		status := func() int {
			itemsEnabled := enabled()
			if len(itemsEnabled) == 0 {
				return 0
			}
			n := 0
			for _, it := range itemsEnabled {
				if picked.Has(it.Key) {
					n++
				}
			}
			switch {
			case n == 0:
				return 0
			case n == len(itemsEnabled):
				return 2
			}
			return 1
		}
		col.Children(func() {
			// antd 6.7.2 Transfer 头部顺序：[三态全选复选框][已选/总数][右对齐标题]；
			// 40px 高、水平内边距 12（transfer/style header paddingSM）、子项间距 4。
			head := ui.Row().Style(
				s.Width(s.Fill),
				s.Height(t.Space(10)),
				s.Padding(0, t.Space(3)),
				s.Background(s.Transparent),
				s.Gap(t.Space(1)),
				s.Align(s.Center),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(internal.SplitColor(t)), // antd 头部底线 colorSplit
			)
			head.Children(func() {
				transferSelectAllBox(t, cfg, picked, enabled, status, title)
				transferHeaderDropdown(t, cfg, picked, enabled, status, title, selectAllText, deselectAllText, invertText, selectMenuText)
				// 计数随 right / 搜索词更新：勾选后显示「已选/可见总数 项」，否则「总数 项」。
				ui.Text(func() string {
					shown := visible()
					selected := 0
					for _, it := range shown {
						if !it.Disabled && picked.Has(it.Key) {
							selected++
						}
					}
					total := sprintf(loc().ItemCountFormat, len(shown))
					if selected > 0 {
						return strconv.Itoa(selected) + "/" + total
					}
					return total
				}).Style(s.TextColor(s.Palette.Text), s.FontSize(t.FontSize), s.NoShrink(true))
				ui.Box().Style(s.Grow(1))
				ui.Text(title).Style(s.FontSize(t.FontSize), s.TextColor(s.Palette.Text), s.SingleLine(true))
			})
			if cfg.transferSearchable {
				// 用 antd 标准 Input（32px 高、圆角 6、边框、prefix 放大镜、有值时
				// allowClear 清除按钮）；宽度按面板 180 − 2 边框 − 16 左右留白 = 162。
				// 不能依赖 FillWidth（它按整页宽度解析，会顶出面板右边界）。
				ui.Box().Children(func() {
					TextInput(query,
						Placeholder(loc().Search),
						AriaLabel(loc().Search),
						AllowClear(),
						Disabled(cfg.disabled),
						InputPrefix(func() {
							Icon(Search, IconSizeDIP(internal.FontText(t, 1.0)), IconColor(internal.TextTertiary(t)))
						}),
					).Style(s.Width(t.Space(40.5)), s.Margin(t.Space(2)))
				})
			}
			// 列表体固定在面板剩余高度内滚动（antd 200 高：header 40 + 搜索 48）。
			// 行列表依赖 right 与搜索词，用 ui.Dynamic 重建；行的勾选态/悬停态
			// 走信号绑定与样式的状态，点击不重建行，保留焦点。
			scroll := ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1))
			scroll.Children(func() {
				ui.Dynamic(func() {
					shown := visible()
					for _, it := range shown {
						key, label := it.Key, it.Label
						rowDisabled := cfg.disabled || it.Disabled
						// ButtonBase 默认主轴居中：显式 Justify(Start) 让复选框与文字
						// 左对齐、与搜索框同缘。
						rowAttrs := []s.Attr{
							s.Width(s.Fill),
							// antd：min-height 32、padding 5px 12px（长 Label 可换行前先省略）。
							s.MinHeight(t.Space(8)),
							s.Padding(t.Space(1.25), t.Space(3)),
							s.Justify(s.Start),
							s.Align(s.Center),
							s.Gap(t.Space(2)),
							ui.Animate(&ui.Transition{Animation: transferItemColorMotion, Colors: true}),
						}
						if !rowDisabled {
							rowAttrs = append(rowAttrs, s.Hover(s.Background(s.Palette.SurfaceHover)))
						}
						row := ui.ButtonBase().Style(rowAttrs...).Group().Label(label)
						if !rowDisabled {
							// 勾选行：浅主色底；悬停取 antd
							// controlItemBgActiveHover（= BgHoverColor / colorPrimaryBgHover，
							// 同 Table 选中行），不是保持 SelectionBg。
							row.Style(s.When(
								func() bool { return picked.Has(key) },
								s.Of(s.Background(SelectionBg(t)), s.Hover(s.Background(BgHoverColor(t, t.Accent)))),
							))
						}
						row.Disabled(rowDisabled).DimDisabled(false)
						row.Children(func() {
							// antd Transfer 行首是方形复选框，选中为主色实心 + 勾。
							transferCheckbox(t, cfg, picked, key, it.Disabled)
							// antd `.ant-transfer-list-item-text`：flex 占满余宽、单行省略号。
							ui.Text(label).Style(s.TextColor(transferLabelColor(t, cfg, it.Disabled)), s.FontSize(t.FontSize), s.SingleLine(true), s.Grow(1))
						})
						row.OnClick(func() {
							if rowDisabled {
								return
							}
							picked.Toggle(key)
						})
					}
					if len(shown) == 0 {
						// 空态在列表体（面板高 - 头部 - 搜索）内垂直居中（antd margin:auto 0）。
						emptyH := t.Space(50) - t.Space(10) - t.Space(0.5)
						if cfg.transferSearchable {
							emptyH -= t.Space(12)
						}
						empty := ui.Row().Style(s.Width(s.Fill), s.MinHeight(emptyH), s.Align(s.Center), s.Justify(s.Center))
						empty.Children(func() {
							ui.Text(loc().Empty).Style(s.TextColor(internal.TextDisabled(t)), s.FontSize(t.FontSize)) // antd not-found：colorTextDisabled
						})
					}
				})
			})
		})
		return col
	}

	host.Children(func() {
		panel(leftTitle, false, queryLeft)
		// 中间操作列：AlignSelf(Center) 让两个按钮在两列之间垂直居中
		// （宿主 Row 是 Start 对齐，不设的话按钮会贴在顶部）。
		mid := ui.Column().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.AlignSelf(s.Center))
		mid.Children(func() {
			// antd 操作按钮：primary small（24×24、圆角 4、1px 描边）；所在列表有
			// 勾选行时主色实底（描边同底色）+ 白色箭头，否则禁用态
			// （colorBgContainerDisabled 底 + colorBorder 描边 + colorTextDisabled 箭头）。
			arrow := func(svg string, toRight bool) {
				// active 读取 right 与 picked 信号：所在源列表里有勾选项且未禁用。
				active := func() bool {
					if cfg.disabled {
						return false
					}
					m := onRight()
					for _, it := range items {
						if !it.Disabled && picked.Has(it.Key) && m[it.Key] == !toRight {
							return true
						}
					}
					return false
				}
				btn := ui.ButtonBase().Style(
					s.Width(t.Space(6)),
					s.Height(t.Space(6)),
					s.Radius(internal.ControlRadius(t, Small)),
					s.BorderWidth(1),
					s.BorderColor(t.Border),
					s.Background(internal.FillDisabled(t)),
					s.Align(s.Center),
					s.Justify(s.Center),
					// antd transfer/style/index.js:267-277 的 actions 直接使用
					// antd Button（small primary）；button/style/index.js:34 对其
					// color/background-color/border-color/opacity 声明
					// motionDurationMid 200ms + motionEaseInOut。本库自绘
					// ButtonBase 的 active/inactive hover、pressed 色此前硬切。
					ui.Animate(&ui.Transition{Animation: internal.MotionMid(), Colors: true}),
					s.Hover(s.Background(internal.FillDisabled(t)), s.BorderColor(t.Border)),
					s.Pressed(s.Background(internal.FillDisabled(t)), s.BorderColor(t.Border)),
					s.When(active, s.Of(
						s.Background(s.Palette.Accent),
						s.BorderColor(s.Palette.Accent),
						s.Hover(s.Background(HoverColor(t, t.Accent)), s.BorderColor(HoverColor(t, t.Accent))),
						s.Pressed(s.Background(ActiveColor(t, t.Accent)), s.BorderColor(ActiveColor(t, t.Accent))),
					)),
				).Disabled(cfg.disabled).DimDisabled(false)
				if toRight {
					btn.Label(loc().TransferMoveRight)
				} else {
					btn.Label(loc().TransferMoveLeft)
				}
				btn.Children(func() {
					ui.Dynamic(func() {
						color := internal.TextDisabled(t)
						if active() {
							color = s.Palette.AccentText
						}
						Icon(svg, IconSizeDIP(t.Space(3)), IconColor(color))
					})
				})
				btn.OnClick(func() {
					move(toRight)
				})
			}
			arrow(Right, true)
			arrow(Left, false)
		})
		panel(rightTitle, true, queryRight)
	})
	return host
}

// transferHeaderDropdown 是列表头全选复选框旁的 antd header-dropdown：16px 的
// 下拉箭头，悬停或点击唤出菜单；菜单项为「全选 / 取消全选」与「反选」，只作用
// 于当前可见且未单条禁用的项（antd getEnabledItemKeys(filteredItems)）。
// 文案来自新增 Locale 字段（TransferSelectAll / TransferDeselectAll /
// TransferSelectInvert / TransferSelectMenu）；旧的自定义 Locale 未填这些字段时
// 调用方已回退 DefaultLocale。
func transferHeaderDropdown(t *ui.Theme, cfg *controlConfig, picked *ui.Set[string], enabled func() []TransferItem, status func() int, title, selectAllText, deselectAllText, invertText, menuLabel string) ui.Element {
	c := ui.Current()
	open := ui.NewSignal(false)
	var anchorHover, panelHover bool
	var closeTimer func()
	cancelClose := func() {
		if closeTimer != nil {
			closeTimer()
			closeTimer = nil
		}
	}
	onHoverChange := func() {
		if cfg.disabled {
			return
		}
		if anchorHover || panelHover {
			cancelClose()
			open.Set(true)
			return
		}
		cancelClose()
		closeTimer = c.After(150*time.Millisecond, func() {
			closeTimer = nil
			if !anchorHover && !panelHover {
				open.Set(false)
			}
		})
	}
	anchor := ui.ButtonBase().Style(
		s.Width(t.Space(4)),
		s.Height(t.Space(4)),
		s.Radius(internal.ControlRadius(t, Small)),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
		s.Background(s.Transparent),
		s.Hover(s.Background(internal.FillSecondary(t))),
		s.When(open.Get, s.Background(internal.FillSecondary(t))),
	).Label(menuLabel + " " + title).Disabled(cfg.disabled).DimDisabled(false)
	anchor.Children(func() {
		Icon(Down, IconSizeDIP(t.Space(3)), IconColor(internal.TextTertiary(t)))
	})
	anchor.OnHover(func(in bool) {
		anchorHover = in
		onHoverChange()
	})
	anchor.OnClick(func() {
		if cfg.disabled {
			return
		}
		open.Set(!open.Peek())
	})
	ui.Watch(open.Get, func(on, _ bool) {
		if !on {
			panelHover = false
			cancelClose()
		}
	})
	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		panel.OnHover(func(in bool) {
			panelHover = in
			onHoverChange()
		})
		internal.PopupPanelSlide(t, panel)
		ui.Dynamic(func() {
			itemsEnabled := enabled()
			all := status() == 2
			first := selectAllText
			if all {
				first = deselectAllText
			}
			items := []MenuItem{
				{Label: first, OnSelect: func() {
					if all {
						for _, it := range itemsEnabled {
							picked.Delete(it.Key)
						}
						return
					}
					for _, it := range itemsEnabled {
						picked.Add(it.Key)
					}
				}},
				{Label: invertText, OnSelect: func() {
					for _, it := range itemsEnabled {
						picked.Toggle(it.Key)
					}
				}},
			}
			dropdownMenu(t, items, func() { open.Set(false) })
		})
	})
	return anchor
}

// transferSelectAllBox 是列表头的三态全选复选框（antd Section.js
// showSelectAll 默认开启的 Checkbox）：未选空框 / 部分选中的主色小方块 /
// 全选主色实底白勾；点击在「全选当前可见项」与「取消当前可见项」间切换，
// 搜索时只作用于过滤后的可见项（antd getEnabledItemKeys(filteredItems)）。
// status 0=未选 1=部分 2=全选；空列表（或整控件禁用）时复选框禁用。
func transferSelectAllBox(t *ui.Theme, cfg *controlConfig, picked *ui.Set[string], enabled func() []TransferItem, status func() int, title string) ui.Element {
	disabledNow := func() bool { return cfg.disabled || len(enabled()) == 0 }
	box := ui.ButtonBase().Style(
		s.Width(t.Space(4)),
		s.Height(t.Space(4)),
		s.Radius(internal.ControlRadius(t, Small)),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
		s.BorderWidth(1),
		// antd checkbox/style/index.js:66：方块 transition: all 300ms（默认 CSS ease）。
		ui.Animate(&ui.Transition{Animation: transferItemColorMotion, Colors: true}),
		s.Background(t.Surface),
		s.BorderColor(t.Border),
		// 未选 / 半选：悬停描边转主色；全选：主色实底 + 主色 hover 阶。
		s.When(func() bool { return status() != 2 && !disabledNow() }, s.Hover(s.BorderColor(t.Accent))),
		s.When(func() bool { return status() == 2 },
			s.Background(t.Accent),
			s.BorderColor(t.Accent),
			// antd checkbox/style/index.js:121-124,142-145：checked hover 的
			// borderColor transparent（背景仍是 colorPrimaryHover）。
			s.Hover(s.Background(HoverColor(t, t.Accent)), s.BorderColor(s.Transparent)),
		),
		// 禁用（整控件禁用或当前没有可见项）最后覆盖，保持灰底 + 常规描边。
		s.When(disabledNow,
			s.Background(internal.FillDisabled(t)),
			s.BorderColor(t.Border),
			s.Hover(s.Background(internal.FillDisabled(t)), s.BorderColor(t.Border)),
		),
	).Disabled(disabledNow).DimDisabled(false).Group().Label(loc().SelectAll + " " + title)
	box.Checked(func() bool { return status() == 2 })
	box.AccessMixed(func() bool { return status() == 1 })
	box.Role(ui.RoleCheckBox)
	box.Children(func() {
		ui.Dynamic(func() {
			switch status() {
			case 2:
				fg := s.Color(white)
				if disabledNow() {
					fg = internal.TextDisabled(t)
				}
				Icon(Check, IconSizeDIP(t.Space(2.5)), IconColor(fg))
			case 1:
				// antd 半选：白底灰描边 + 8px 主色实心方块（禁用为灰方块）。
				fill := s.Palette.Accent
				if disabledNow() {
					fill = internal.TextDisabled(t)
				}
				ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2)), s.Radius(t.Space(0.5)), s.Background(fill))
			}
		})
	})
	box.OnClick(func() {
		if disabledNow() {
			return
		}
		shown := enabled()
		if status() == 2 {
			for _, it := range shown {
				picked.Delete(it.Key)
			}
			return
		}
		for _, it := range shown {
			picked.Add(it.Key)
		}
	})
	return box
}

// transferLabelColor 穿梭框行文字色：默认正文色，禁用（整列或单条）时取禁用文字色。
func transferLabelColor(t *ui.Theme, cfg *controlConfig, itemDisabled bool) s.Color {
	if cfg.disabled || itemDisabled {
		return internal.TextDisabled(t)
	}
	return t.Text
}

// transferCheckbox 绘制 antd 风格的 16px 复选方框；勾选态由 picked 集合的
// 响应式读取驱动（点击行只改集合，不重建行）。不复用 checkbox.go 的私有
// helper，避免分组间签名互锁。
func transferCheckbox(t *ui.Theme, cfg *controlConfig, picked *ui.Set[string], key string, itemDisabled bool) ui.Element {
	checked := func() bool { return picked.Has(key) }
	off := cfg.disabled || itemDisabled
	box := ui.Box().Style(
		s.Width(t.Space(4)),
		s.Height(t.Space(4)),
		s.Radius(internal.ControlRadius(t, Small)),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
		s.BorderWidth(1),
		// antd checkbox/style/index.js:66：方块 transition: all 300ms（默认 CSS ease）。
		ui.Animate(&ui.Transition{Animation: transferItemColorMotion, Colors: true}),
		// 未勾选：容器色底 + 常规描边，悬停（含所在行悬停）描边转主色。
		s.When(func() bool { return !checked() },
			s.Background(t.Surface),
			s.BorderColor(t.Border),
			s.Hover(s.BorderColor(t.Accent)),
			s.GroupHover(s.BorderColor(t.Accent)),
		),
		// 勾选：主色实底 + 白勾；hover/组 hover 时 background
		// colorPrimaryHover、border transparent（antd checkbox :121-124,142-145）。
		s.When(checked,
			s.Background(t.Accent),
			s.BorderColor(t.Accent),
			s.Hover(s.Background(HoverColor(t, t.Accent)), s.BorderColor(s.Transparent)),
			s.GroupHover(s.Background(HoverColor(t, t.Accent)), s.BorderColor(s.Transparent)),
		),
		// 禁用：浅灰底 + 常规描边（后写覆盖前面的状态）。
		s.When(off,
			s.Background(internal.FillDisabled(t)),
			s.BorderColor(t.Border),
			s.Hover(s.Background(internal.FillDisabled(t)), s.BorderColor(t.Border)),
			s.GroupHover(s.BorderColor(t.Border)),
		),
	)
	box.Children(func() {
		ui.Dynamic(func() {
			if checked() {
				fg := s.Color(white)
				if off {
					fg = internal.TextDisabled(t)
				}
				Icon(Check, IconSizeDIP(t.Space(2.5)), IconColor(fg))
			}
		})
	})
	return box
}
