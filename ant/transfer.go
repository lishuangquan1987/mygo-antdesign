package ant

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// TransferItem 穿梭框的一项。
type TransferItem struct {
	// Key 唯一标识（已选列表 *right 写的是 Key）；留空时用 Label。
	// 同一列表内须唯一，与 TreeNode.Key / CollapseItem.Key 同一约定。
	Key string
	// Label 显示文字（搜索也按它过滤）。
	Label string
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

	// 控件自管状态：构造时创建一次（不在绑定或回调里新建信号）。
	picked := ui.NewSet[string]()  // 当前勾选（待移动）的 Key
	queryLeft := ui.NewSignal("")  // 左列搜索词
	queryRight := ui.NewSignal("") // 右列搜索词

	// 两列等高（antd Transfer 列表固定高度、容器 align-items: stretch）。
	host := ui.Row().Style(s.Gap(t.Space(3)), s.Align(s.Stretch))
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
			if !picked.Has(it.Key) {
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
		itemsMemo := leftItems
		if toRight {
			itemsMemo = rightItems
		}
		// 禁用时整列铺 colorBgContainerDisabled（antd .ant-transfer-disabled）。
		bg := s.Palette.Surface
		if cfg.disabled {
			bg = internal.FillDisabled(t)
		}
		col := ui.Column().Style(
			s.Width(t.Space(45)),
			s.MinHeight(t.Space(50)), // antd listHeight 200
			s.Radius(t.Radius),
			s.Background(bg),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
		)
		col.Children(func() {
			// antd Transfer 头部：40px 高、浅灰底、14px 标题 + 12px 计数。
			head := ui.Row().Style(
				s.Width(s.Fill),
				s.Height(t.Space(10)),
				s.Padding(0, t.Space(4)),
				s.Background(s.Transparent),
				s.Justify(s.SpaceBetween),
				s.Align(s.Center),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(internal.SplitColor(t)), // antd 头部底线 colorSplit
			)
			head.Children(func() {
				ui.Text(title).Style(s.FontSize(t.FontSize), s.TextColor(s.Palette.Text))
				// 计数随 right 信号更新（绑定里读取信号）。
				ui.Text(func() string {
					return sprintf(loc().ItemCountFormat, len(itemsMemo.Get()))
				}).Style(s.TextColor(s.Palette.Text), s.FontSize(t.FontSize))
			})
			if cfg.transferSearchable {
				// 面板宽 Space(45)=180；输入框用显式宽度（180-2 边框-16 左右留白），
				// 不能用 FillWidth——它按整页宽度解析，会顶出面板右边界。
				ui.Box().Children(func() {
					ui.TextInput(query).Placeholder(loc().Search).Search().Style(
						s.Width(t.Space(38)),
						s.Height(t.Space(7)),
						s.Margin(t.Space(2)),
						s.Padding(0, t.Space(2)),
						s.Radius(t.Radius),
						s.BorderWidth(1),
						s.BorderColor(s.Palette.Border),
						s.FontSize(t.FontSize),
					).Disabled(cfg.disabled).DimDisabled(false).Label(loc().Search)
				})
			}
			// 行列表：依赖 right 与搜索词，用 ui.Dynamic 重建；行的勾选态/悬停态
			// 走信号绑定与样式的状态，点击不重建行，保留焦点。
			ui.Dynamic(func() {
				shown := itemsMemo.Get()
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
				for _, it := range shown {
					key, label := it.Key, it.Label
					// ButtonBase 默认主轴居中：显式 Justify(Start) 让复选框与文字
					// 左对齐、与搜索框同缘。
					row := ui.ButtonBase().Style(
						s.Width(s.Fill),
						s.Height(t.Space(8)),
						s.Padding(0, t.Space(4)),
						s.Justify(s.Start),
						s.Align(s.Center),
						s.Gap(t.Space(2)),
						s.Hover(s.Background(s.Palette.SurfaceHover)),
					).Group().Label(label)
					if !cfg.disabled {
						// 勾选行：浅主色底（保持悬停时为勾选底色）。
						row.Style(s.When(
							func() bool { return picked.Has(key) },
							s.Of(s.Background(SelectionBg(t)), s.Hover(s.Background(SelectionBg(t)))),
						))
					}
					row.Disabled(cfg.disabled).DimDisabled(false)
					row.Children(func() {
						// antd Transfer 行首是方形复选框，选中为主色实心 + 勾。
						transferCheckbox(t, cfg, picked, key)
						ui.Text(label).Style(s.TextColor(transferLabelColor(t, cfg)), s.FontSize(t.FontSize))
					})
					row.OnClick(func() {
						if cfg.disabled {
							return
						}
						picked.Toggle(key)
					})
				}
				if len(shown) == 0 {
					empty := ui.Row().Style(s.Width(s.Fill), s.MinHeight(t.Space(30)), s.Grow(1), s.Align(s.Center), s.Justify(s.Center)) // 填满列表体剩余高度并垂直居中（antd margin: auto 0）
					empty.Children(func() {
						ui.Text(loc().Empty).Style(s.TextColor(internal.TextDisabled(t)), s.FontSize(t.FontSize)) // antd not-found：colorTextDisabled
					})
				}
			})
		})
		return col
	}

	host.Children(func() {
		panel(leftTitle, false, queryLeft)
		// 中间操作列：AlignSelf(Center) 让两个按钮在两列之间垂直居中
		// （宿主 Row 是 Start 对齐，不设的话按钮会贴在顶部）。
		mid := ui.Column().Style(s.Gap(t.Space(2)), s.Align(s.Center), s.AlignSelf(s.Center))
		mid.Children(func() {
			// antd 操作按钮：primary small（24×24、圆角 6）；所在列表有勾选行时为
			// 主色实底 + 白色箭头，否则为禁用态（colorBgContainerDisabled 底 +
			// colorTextDisabled 箭头）。
			arrow := func(svg string, toRight bool) {
				// active 读取 right 与 picked 信号：所在源列表里有勾选项且未禁用。
				active := func() bool {
					if cfg.disabled {
						return false
					}
					m := onRight()
					for _, it := range items {
						if picked.Has(it.Key) && m[it.Key] == !toRight {
							return true
						}
					}
					return false
				}
				btn := ui.ButtonBase().Style(
					s.Width(t.Space(6)),
					s.Height(t.Space(6)),
					s.Radius(t.Radius),
					s.BorderWidth(0),
					s.BorderColor(s.Transparent),
					s.Background(internal.FillDisabled(t)),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.When(active, s.Of(
						s.Background(s.Palette.Accent),
						s.Hover(s.Background(HoverColor(t, t.Accent))),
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

// transferLabelColor 穿梭框行文字色：默认正文色，禁用时取禁用文字色。
func transferLabelColor(t *ui.Theme, cfg *controlConfig) s.Color {
	if cfg.disabled {
		return internal.TextDisabled(t)
	}
	return t.Text
}

// transferCheckbox 绘制 antd 风格的 16px 复选方框；勾选态由 picked 集合的
// 响应式读取驱动（点击行只改集合，不重建行）。不复用 checkbox.go 的私有
// helper，避免分组间签名互锁。
func transferCheckbox(t *ui.Theme, cfg *controlConfig, picked *ui.Set[string], key string) ui.Element {
	checked := func() bool { return picked.Has(key) }
	box := ui.Box().Style(
		s.Width(t.Space(4)),
		s.Height(t.Space(4)),
		s.Radius(internal.ControlRadius(t, Small)),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
		s.BorderWidth(1),
		// 未勾选：容器色底 + 常规描边，悬停（含所在行悬停）描边转主色。
		s.When(func() bool { return !checked() },
			s.Background(t.Surface),
			s.BorderColor(t.Border),
			s.Hover(s.BorderColor(t.Accent)),
			s.GroupHover(s.BorderColor(t.Accent)),
		),
		// 勾选：主色实底 + 白勾。
		s.When(checked,
			s.Background(t.Accent),
			s.BorderColor(t.Accent),
		),
		// 禁用：浅灰底 + 常规描边（后写覆盖前面的状态）。
		s.When(cfg.disabled,
			s.Background(internal.FillDisabled(t)),
			s.BorderColor(t.Border),
		),
	)
	box.Children(func() {
		ui.Dynamic(func() {
			if checked() {
				fg := s.Color(white)
				if cfg.disabled {
					fg = internal.TextDisabled(t)
				}
				Icon(Check, IconSizeDIP(t.Space(2.5)), IconColor(fg))
			}
		})
	})
	return box
}
