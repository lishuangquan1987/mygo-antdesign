package ant

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// SelectSearch 可搜索下拉（antd Select showSearch）：键入关键字过滤候选，
// 只能选中候选之一（与 Combobox 的差别是值受限）。*selected 是唯一真源：调用方
// 程序化改值会同步到触发器与过滤关键字。共享选项 Size / Disabled / OnChange /
// OnSubmit / Placeholder / AllowClear / AriaLabel / Invalid（含 Warning）可用
// （OnSubmit 只在 Enter 未命中候选时触发）；Loading / OnClick 不生效：
//
//	var city string
//	ant.SelectSearch(c, &city, []string{"北京", "上海", "广州"})
func SelectSearch(c *ui.Context, selected *string, options []string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := c.Theme()

	host := ui.Row(c)
	query := ui.Local(host, "ant.selectsearch.query", func() string { return *selected })
	// *selected 是唯一真源：调用方程序化改值（与上一帧记录不同）时同步到
	// 输入框，否则首帧之后再也不会读取 *selected。
	lastSel := ui.Local(host, "ant.selectsearch.last", func() string { return *selected })
	if *selected != *lastSel {
		*query = *selected
		*lastSel = *selected
	}
	before := *selected

	label := loc().SelectSearchLabel
	if cfg.label != "" {
		label = cfg.label
	}
	// 触发器外框与 TextInput 同款：内层原语在闭包内创建并去掉自带的边框 /
	// 内边距 / 圆角，外框统一描边，右端带下拉箭头（antd Select showSearch
	// 仍是 Select，保留箭头）。
	frame := ui.Row(c).FillWidth().
		Height(internal.ControlHeight(t, cfg.controlSize())).
		Padding(0, internal.InputPaddingX(t, cfg.controlSize())).
		Radius(t.Radius).
		Background(t.Surface).
		AlignItems(ui.Center).
		Gap(t.Space(1))
	frame.Cursor(selectTriggerCursor(cfg, true))
	joinRadius(frame, t.Radius)
	// antd `.ant-select` 根 `transition: all 300ms`（select-input.js:104）：
	// 搜索选择仍沿用 Select 触发器状态色与焦点阴影的同一过渡。
	triggerMotion := internal.MotionSelectTrigger()
	frame.Transition(ui.ElementTransition{
		Duration: triggerMotion.Duration,
		Ease:     triggerMotion.Ease,
		Colors:   true,
		Shadows:  true,
	})
	if cfg.disabled {
		frame.Background(internal.FillDisabled(t))
	}
	var cb ui.ComboboxParts
	// antd .ant-select-suffix：启用恒 colorTextQuaternary，无 hover/focus 变色。
	arrowColor := internal.TextQuaternary(t)
	frame.Children(func() {
		// 包一层 Box：避免与上一页同位置的 TextArea 节点复用编辑器状态（同 TextInput）。
		ui.Box(c).Grow(1).Children(func() {
			cb = ui.ComboboxBase(c, query)
			// antd BaseSelect 关闭（rawOpen=false）时会清空 searchValue；
			// MyGo 只把 open 置 false，不动输入文字。SelectSearch 又用
			// *query 驱动过滤与 allowClear 可见性，所以关闭态把搜索词同步
			// 回当前选中值（空即 ""），否则 Esc / 失焦 / 禁用后残留旧词，
			// clear 会继续占着 suffix 槽，重新打开也会只显示旧过滤结果。
			if !cb.Open() && *query != *selected {
				*query = *selected
			}
			cb.Input.
				Placeholder(cfg.placeholder()).
				PlaceholderColor(internal.PlaceholderColor(t)). // antd 占位 colorTextPlaceholder（此前落到原生默认的 65% 灰，像已输入的值）
				Label(label).
				FontSize(internal.ControlFont(t, cfg.controlSize())).
				Border(0, ui.Transparent).Padding(0).Radius(0).Grow(1).Cursor(selectTriggerCursor(cfg, true)).
				Background(t.Surface)
			if cfg.disabled {
				// antd BaseSelect disabled 时 nextOpen=false 并 triggerOpen(false)；
				// MyGo combobox disabled 会跳过 afterInput，不会自行关闭已开的
				// popup，所以这里显式关。
				cb.SetOpen(false)
				cb.Input.Disabled(true).DimDisabled(false).TextColor(internal.TextDisabled(t)) // 关闭自动淡出（同 Combobox）
				cb.Input.Background(internal.FillDisabled(t))
			}
		})
		frame.Border(1, controlBorder(t, cfg))
		if !cfg.disabled {
			switch {
			case cb.Input.Focused():
				col := inputStatusBase(t, controlStatus(cfg))
				frame.Border(1, col).Shadow(0, 0, 0, 2, col.Alpha(0.1))
			case cb.Input.Hovered() || frame.Hovered():
				frame.Border(1, inputStatusColor(t, controlStatus(cfg)))
			case controlStatus(cfg) != "":
				frame.Border(1, inputStatusBase(t, controlStatus(cfg)))
			}
		} else {
			arrowColor = internal.TextDisabled(t)
		}
		// 清除按钮（antd allowClear）：有选中项或搜索词，且悬停 / 聚焦 /
		// 触屏上出现，替代下拉箭头。antd rc-select useAllowClear 的条件是
		// displayValues.length || mergedSearchValue；SelectSearch 的
		// `*query` 就承担后者（空选中但输入了搜索词时也要显示 clear）。
		if cfg.allowClear {
			showClear := (*selected != "" || *query != "") && !cfg.disabled && selectClearVisible(c, frame)
			var x ui.Element
			if showClear {
				x = ui.ButtonBase(c).Size(t.Space(4), t.Space(4)).Radius(t.Space(2)).
					Center().Label(loc().Clear).KeepFocus().Cursor(ui.CursorPointer)
			}
			iconColor := selectClearIconColor(t, frame, showClear && (x.Hovered() || x.FocusVisible()))
			if showClear {
				x.Children(func() { clearIcon(c, iconColor) })
				if x.Clicked() {
					hadValue := *selected != ""
					*selected = ""
					*query = ""
					*lastSel = ""
					cb.Input.Focus()
					// OnChange 是值变化回调：只有清掉真实选中值才触发；仅清
					// 搜索词时 selected 未变，不报 OnChange。
					if hadValue && cfg.onChg != nil {
						cfg.onChg()
					}
				}
				return
			}
		}
		if !cfg.disabled && cb.Open() {
			// antd 6.7.2 select/useIcons.js: open && showSearch 时 suffix
			// 从 DownOutlined 换成 SearchOutlined（同一 12px、同箭头色）。
			Icon(c, Search, IconSizeDIP(t.Space(3)), IconColor(arrowColor))
			return
		}
		Icon(c, Down, IconSizeDIP(t.Space(3)), IconColor(arrowColor))
	})

	q := strings.ToLower(strings.TrimSpace(*query))
	var matched []string
	for _, opt := range options {
		if q == "" || strings.Contains(strings.ToLower(opt), q) {
			matched = append(matched, opt)
		}
	}

	cb.Popup(func(panel ui.Element) {
		panel.Padding(t.Space(1)).
			Radius(t.Radius+t.Space(0.5)).
			Background(t.Surface).
			Border(1, t.Border).
			Shadow(0, 6, 16, 0, internal.PanelShadow(t))
		for _, opt := range matched {
			item := cb.Item(opt).Cursor(ui.CursorPointer).
				Height(internal.ControlHeight(t, cfg.controlSize())).
				Padding(0, t.Space(2)).
				Radius(t.Radius * 0.67).
				AlignItems(ui.Center)
			if opt == *selected {
				item.Background(SelectionBg(t))
			} else if item.Highlighted() {
				item.Background(t.SurfaceHover)
			}
			item.Children(func() {
				ui.Text(c, opt).TextColor(t.Text).
					FontSize(internal.ControlFont(t, cfg.controlSize())).SingleLine()
			})
		}
		if len(matched) == 0 {
			ui.Text(c, loc().NoMatches).TextColor(t.TextMuted).
				FontSize(internal.FontText(t, 0.86)).Padding(t.Space(2))
		}
	})

	if chosen, ok := cb.Chosen(); ok {
		*selected = chosen
		*query = chosen
		*lastSel = chosen
		if chosen != before && cfg.onChg != nil {
			cfg.onChg()
		}
	} else if cfg.onSub != nil && cb.Input.Submitted() {
		// Enter 未命中候选时的纯提交（OnSubmit / antd onPressEnter；与
		// Combobox 一致，choose 路径的 Submitted 已被原生清零）。
		cfg.onSub()
	}
	return frame
}
