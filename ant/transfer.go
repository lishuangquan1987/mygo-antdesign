package ant

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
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
// 交互：点击行选中（可多选），▶ 移到右列、◀ 移回左列。right 由调用方持有
// （已选 Key 列表，保持 items 顺序）；右列变化经共享选项 OnChange 回调，
// 读取 *right 即可：
//
//	ant.Transfer(c, &right, items, ant.OnChange(func() { app.save(right) }))
//
// 共享选项 Disabled / OnChange / AriaLabel 与专属选项 TransferTitles /
// TransferSearchable 可用；Disabled 禁用整个穿梭框（行、搜索框与移动按钮）。
// Size / Loading / Placeholder / AllowClear / Invalid / OnClick 不生效。
func Transfer(right *[]string, items []TransferItem, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := c.Theme()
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

	// 两列等高（antd Transfer 列表固定高度、容器 align-items: stretch）。
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	host := ui.Row().Style(s.Gap(t.Space(3)), s.Align(s.Stretch))
	if cfg.label != "" {
		host.Label(cfg.label)
	}
	if cfg.disabled {
		host.Disabled(true)
	}
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	chosen := ui.Local(host, "ant.extra.transfer.chosen", func() map[string]bool {
		return map[string]bool{}
	})
	picked := ui.Local(host, "ant.extra.transfer.picked", func() map[string]bool {
		return map[string]bool{}
	})
	queryLeft := ui.Local(host, "ant.extra.transfer.q.left", func() string { return "" })
	queryRight := ui.Local(host, "ant.extra.transfer.q.right", func() string { return "" })

	// lastRight 记录上一帧写回 *right 的内容：每帧与之不同即视为调用方程序化修改
	// 了 *right（首帧或「清空 / 重置」），以调用方的值为准重建已选集合——否则
	// *right 只在首帧被读取，之后调用方再改它会被静默忽略。
	lastRight := ui.Local(host, "ant.extra.transfer.last", func() []string { return nil })
	if !slices.Equal(*right, *lastRight) {
		*chosen = map[string]bool{}
		for _, k := range *right {
			(*chosen)[k] = true
		}
		*lastRight = slices.Clone(*right)
	}

	sync := func() {
		out := make([]string, 0, len(*chosen))
		for _, it := range items {
			if (*chosen)[it.Key] {
				out = append(out, it.Key)
			}
		}
		*right = out
		*lastRight = slices.Clone(out)
		if cfg.onChg != nil {
			cfg.onChg()
		}
	}

	move := func(toRight bool) {
		changed := false
		for _, it := range items {
			if !(*picked)[it.Key] {
				continue
			}
			if toRight != (*chosen)[it.Key] {
				(*chosen)[it.Key] = toRight
				changed = true
			}
			delete(*picked, it.Key)
		}
		if changed {
			sync()
		}
	}

	// 左右两列内容。
	var leftItems, rightItems []TransferItem
	for _, it := range items {
		if (*chosen)[it.Key] {
			rightItems = append(rightItems, it)
		} else {
			leftItems = append(leftItems, it)
		}
	}

	panel := func(title string, list []TransferItem, query *string) ui.Element {
		// 禁用时整列铺 colorBgContainerDisabled（antd .ant-transfer-disabled）。
		bg := s.Palette.Surface
		if cfg.disabled {
			bg = internal.FillDisabled(t)
		}
		// TODO(mygo 1.0): .Width(t.Space(45)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		col := ui.Column().Style(s.Width(t.Space(45)), s.Radius(t.Radius), s.Background(bg), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border))
		// 双栏等高：antd Transfer 左右两栏高度一致，否则一侧有 3 条、另一侧
		// 只有 1 条时底边参差，中间的箭头看起来也没对齐。
		// TODO(mygo 1.0): .MinHeight is an attribute now: put s.MinHeight(…) in the element's Style, given a signal or a function of the state
		col.MinHeight(t.Space(50)) // antd listHeight 200
		col.Children(func() {
			// antd Transfer 头部：40px 高、浅灰底、14px 标题 + 12px 计数。
			// TODO(mygo 1.0): .Height(t.Space(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			head := ui.Row().Style(s.Width(s.Fill), s.Height(t.Space(10)), s.Padding(0, t.Space(4)), s.Background(s.Transparent), s.Justify(s.SpaceBetween), s.Align(s.Center))
			// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
			head.Border(1, internal.SplitColor(t)) // antd 头部底线 colorSplit
			// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
			head.BorderWidth(0, 0, 1, 0)
			head.Children(func() {
				ui.Text(title).Style(s.FontSize(t.FontSize), s.TextColor(s.Palette.Text))                                            // antd 标题常规字重
				ui.Textf("%s", sprintf(loc().ItemCountFormat, len(list))).Style(s.TextColor(s.Palette.Text), s.FontSize(t.FontSize)) // antd 计数同标题：常规 14px 正文色
			})
			if cfg.transferSearchable {
				// 面板宽 Space(44)=176；输入框用显式宽度（176-2 边框-16 左右留白），
				// 不能用 FillWidth——它按整页宽度解析，会顶出面板右边界。
				// 同 TextInput：包一层 Box，避免与上一页同位置的 TextArea 节点复用编辑器状态。
				ui.Box().Children(func() {
					// TODO(mygo 1.0): .Width(t.Space(38)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Height(t.Space(7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Margin(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.TextInput(query).Placeholder(loc().Search).Search().
						Style(s.Width(t.Space(38)), s.Height(t.Space(7)), s.Margin(t.Space(2)), s.Padding(0, t.Space(2)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
							Border), s.FontSize(t.FontSize))
				})
			}
			q := strings.ToLower(strings.TrimSpace(*query))
			shown := list
			if cfg.transferSearchable && q != "" {
				shown = nil
				for _, it := range list {
					if strings.Contains(strings.ToLower(it.Label), q) {
						shown = append(shown, it)
					}
				}
			}
			for _, it := range shown {
				key, label := it.Key, it.Label
				// ButtonBase 默认主轴居中：不定 Justify(Start) 时「复选框 + 文字」
				// 会整块居中在行里，和上方搜索框左边界对不齐。
				// TODO(mygo 1.0): .Height(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.ButtonBase().Style(s.Width(s.Fill), s.Height(t.Space(8)), s.Padding(0, t.Space(4)), s.Justify(s.Start), s.Align(s.Center), s.Gap(t.Space(2)))
				row.Children(func() {
					// antd Transfer 行首是方形复选框，选中为主色实心 + 勾。
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					checkboxFace(t, cfg, (*picked)[key], false, row.Hovered())
					ui.Text(label).Style(s.TextColor(checkboxLabelColor(t, cfg)), s.FontSize(t.FontSize))
				})
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				if cfg.disabled {
					// 禁用态不画悬停 / 选中底色（宿主已 Disabled，点击不会到达）。
				} else if (*picked)[key] {
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					row.Background(SelectionBg(t))
				} else if row.Hovered() {
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					row.Background(s.Palette.SurfaceHover)
				}
				// TODO(mygo 1.0): this handler changes (*picked)[key], which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				row.OnClick(func() {
					if (*picked)[key] {
						delete(*picked, key)
					} else {
						(*picked)[key] = true
					}
				})
			}
			if len(shown) == 0 {
				// TODO(mygo 1.0): .MinHeight(t.Space(30)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				empty := ui.Row().Style(s.Width(s.Fill), s.MinHeight(t.Space(30)), s.Grow(1), s.Align(s.Center), s.Justify(s.Center)) // 填满列表体剩余高度并垂直居中（antd margin: auto 0）
				empty.Children(func() {
					ui.Text(loc().Empty).Style(s.TextColor(internal.TextDisabled(t)), s.FontSize(t.FontSize)) // antd not-found：colorTextDisabled
				})
			}
		})
		return col
	}

	host.Children(func() {
		panel(leftTitle, leftItems, queryLeft)
		// 中间操作列：AlignSelf(Center) 让两个按钮在两列之间垂直居中
		// （宿主 Row 是 Start 对齐，不设的话按钮会贴在顶部）。
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		mid := ui.Column().Style(s.Gap(t.Space(2)), s.Align(s.Center), s.AlignSelf(s.Center))
		mid.Children(func() {
			// antd Transfer 中间操作：32×32 描边按钮 + 箭头。
			arrow := func(svg string, toRight bool) {
				// antd 操作按钮：primary small（24×24、圆角 6）；所在列表有选中行时为
				// 主色实底 + 白色箭头，否则为禁用态（colorBgContainerDisabled 底 +
				// colorTextDisabled 箭头）——此前始终是描边按钮，看不出能否移动。
				active := false
				src := leftItems
				if !toRight {
					src = rightItems
				}
				for _, it := range src {
					if (*picked)[it.Key] && !cfg.disabled {
						active = true
					}
				}
				bg := internal.FillDisabled(t)
				if active {
					bg = s.Palette.Accent
				}
				// TODO(mygo 1.0): .Size(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				btn := ui.ButtonBase().Style(s.Width(t.Space(6)), s.Height(t.Space(6)), s.Radius(t.Radius), s.BorderWidth(0), s.BorderColor(s.Transparent), s.Background(bg), s.Align(s.Center), s.Justify(s.Center))
				if toRight {
					btn.Label(loc().TransferMoveRight)
				} else {
					btn.Label(loc().TransferMoveLeft)
				}
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				if active && btn.Hovered() {
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					btn.Background(HoverColor(t, s.Palette.Accent))
				}
				btn.Children(func() {
					color := internal.TextDisabled(t) // 禁用态箭头 colorTextDisabled
					switch {
					case cfg.disabled:
						color = internal.TextDisabled(t)
					case active:
						color = s.Palette.AccentText
					}
					Icon(svg, IconSizeDIP(t.Space(3)), IconColor(color))
				})
				btn.OnClick(func() {
					move(toRight)
				})
			}
			arrow(Right, true)
			arrow(Left, false)
		})
		panel(rightTitle, rightItems, queryRight)
	})
	return host
}
