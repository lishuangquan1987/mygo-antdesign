package ant

import (
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// selectMultiOptionCursor：antd select/style/dropdown.js:121-126 的
// `.ant-select-item-option-disabled { cursor:not-allowed }`。rc-select
// OptionList 的 overMaxCount（multiple 且已达到 maxCount）会让未选项进入
// mergedDisabled，而已选项仍可点（用于移除）；v1 的 maxCount 点击 guard
// 正是“未选且已达上限不允许新增”，cursor 必须同口径，不能一律 pointer。
func selectMultiOptionCursor(cfg *controlConfig, selected []string, opt string) ui.Cursor {
	if cfg.maxCount > 0 && len(selected) >= cfg.maxCount && !slices.Contains(selected, opt) {
		return ui.CursorNotAllowed
	}
	return ui.CursorPointer
}

// SelectMulti 多选下拉（antd Select mode="multiple"）。selected 由调用方
// 持有，点击选项切换选中，触发器内以标签展示已选：
//
//	var tags []string
//	ant.SelectMulti(c, &tags, []string{"前端", "后端", "设计"}, ant.OnChange(app.save))
//
// 共享选项 Size / Disabled / OnChange / Placeholder / AllowClear / AriaLabel /
// Invalid（含 Warning）可用；Loading / OnClick 不生效。专属选项
// SelectMultiMaxCount 限定最多可选几项。
func SelectMulti(c *ui.Context, selected *[]string, options []string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := c.Theme()
	before := slices.Clone(*selected)

	host := ui.Row(c)
	open := ui.Local(host, "ant.selectmulti.open", func() bool { return false })
	has := func(v string) bool { return slices.Contains(*selected, v) }

	trigger := ui.ButtonBase(c).Cursor(selectTriggerCursor(cfg, true)).
		// MinHeight 不含描边（单选 Select 的 Height 含描边）：减去上下 1px 描边，
		// 两者的总高才一致（中档 32、小档 24）。
		MinHeight(internal.ControlHeight(t, cfg.controlSize())-2).
		Padding(t.Space(1), t.Space(2)).
		Radius(t.Radius).
		Border(1, controlBorder(t, cfg)).
		Background(t.Surface).
		AlignItems(ui.Center).
		Gap(t.Space(1))
	// antd `.ant-select` 根 `transition: all 300ms`（select-input.js:104）：
	// hover 与 focus/open 的描边/焦点阴影沿 MotionSelectTrigger 的 CSS ease。
	triggerMotion := internal.MotionSelectTrigger()
	trigger.Transition(ui.ElementTransition{
		Duration: triggerMotion.Duration,
		Ease:     triggerMotion.Ease,
		Colors:   true,
		Shadows:  true,
	})
	if cfg.label != "" {
		trigger.Label(cfg.label)
	} else {
		trigger.Label(loc().SelectMultiLabel)
	}
	if cfg.disabled {
		// 与 v2 SelectMulti 对齐：禁用选择器显式灰底/描边 + 灰字，不再
		// 叠 MyGo 的整棵子树 50% 自动淡化（会连箭头一起重复减淡）。
		trigger.Disabled(true).DimDisabled(false)
		trigger.Background(internal.FillDisabled(t)).Border(1, t.Border)
	}
	// v2/antd Select focused/open：activeBorderColor（colorPrimary）+ 2px
	// 10% 光环；hover 用 hoverBorderColor。焦点态优先于 hover，禁用不响应。
	if !cfg.disabled {
		switch {
		case trigger.Focused() || *open:
			col := inputStatusBase(t, controlStatus(cfg))
			trigger.Border(1, col).Shadow(0, 0, 0, 2, col.Alpha(0.1))
		case trigger.Hovered():
			trigger.Border(1, inputStatusColor(t, controlStatus(cfg)))
		}
	}
	trigger.Children(func() {
		chips := ui.Row(c).Gap(t.Space(1)).AlignItems(ui.Center).Grow(1)
		chips.Children(func() {
			if len(*selected) == 0 {
				ui.Text(c, cfg.placeholder()).TextColor(map[bool]ui.Color{true: internal.TextDisabled(t), false: internal.PlaceholderColor(t)}[cfg.disabled]).
					FontSize(internal.ControlFont(t, cfg.controlSize()))
				return
			}
			for _, v := range *selected {
				// antd 标签高度 multipleItemHeight：small 16 / middle 24 / large 32，
				// 文字继承 14px；内边距 inline-start 8 / inline-end 4，移除图标 colorTextQuaternary。
				chipH := t.Space(6)
				switch cfg.controlSize() {
				case internal.SizeSmall:
					chipH = t.Space(4)
				case internal.SizeLarge:
					chipH = t.Space(8)
				}
				chip := ui.Row(c).Height(chipH).
					Padding(0, t.Space(1)).
					Radius(t.Radius * 0.67).
					Background(internal.FillSecondary(t)).
					AlignItems(ui.Center).Gap(t.Space(1))
				chip.Children(func() {
					// 小档标签 16px 高，文字用 12px（antd small 标签字号）；其余档继承 14px。
					tagFont := t.FontSize
					if cfg.controlSize() == internal.SizeSmall {
						tagFont = internal.FontText(t, 0.86)
					}
					tagColor := t.Text
					if cfg.disabled {
						tagColor = internal.TextDisabled(t)
					}
					ui.Text(c, v).TextColor(tagColor).FontSize(tagFont).PaddingStart(t.Space(1)).SingleLine()
					// antd select-input-multiple.js:97
					// `.ant-select-selection-item-remove { cursor:pointer }`；
					// rc-select MultipleContent.js:109 closable=!disabled&&
					// !itemDisabled，:77-83 仅 closable 时渲染 remove。禁用
					// 标签只保留文本，不显示不可点的移除按钮。
					if !cfg.disabled {
						x := ui.ButtonBase(c).Cursor(ui.CursorPointer).
							Size(t.Space(3.5), t.Space(3.5)).
							Radius(t.Space(1.75)).Center().Label(sprintf(loc().RemoveTagFormat, v))
						if x.Hovered() {
							x.Background(t.Text.Alpha(0.08))
						}
						x.Children(func() {
							Icon(c, Close, IconSizeDIP(t.Space(2)), IconColor(internal.TextQuaternary(t)))
						})
						if x.Clicked() {
							*selected = slices.DeleteFunc(*selected, func(s string) bool { return s == v })
						}
					}
				})
			}
		})
		if cfg.allowClear {
			showClear := len(*selected) > 0 && !cfg.disabled && selectClearVisible(c, trigger)
			var x ui.Element
			if showClear {
				// 清除图标（antd allowClear）：有选中项且悬停 / 聚焦 / 触屏上出现，替代下拉箭头。
				x = ui.ButtonBase(c).Size(t.Space(4), t.Space(4)).Radius(t.Space(2)).
					Center().Label(loc().ClearSelect).KeepFocus().Cursor(ui.CursorPointer)
			}
			iconColor := selectClearIconColor(t, trigger, showClear && (x.Hovered() || x.FocusVisible()))
			if showClear {
				x.Children(func() { clearIcon(c, iconColor) })
				if x.Clicked() {
					*selected = nil
					trigger.Focus()
				}
				return
			}
		}
		Icon(c, Down, IconSizeDIP(t.Space(3)), IconColor(internal.TextQuaternary(t))) // antd 箭头 colorTextQuaternary（与单选 Select 一致）
	})
	if trigger.Clicked() && !cfg.disabled {
		*open = !*open
	}

	ui.PopoverBase(c, trigger, open, func(panel ui.Element) {
		internal.PopupPanel(t, panel)
		// 下拉宽度对齐触发器：antd 的 Select 下拉最小宽度等于选择框宽度（多选
		// 全宽时尤其明显，此前固定 224 会缩成一条窄菜单）。触发器已在上一帧
		// 完成布局，取它的宽度扣掉面板内边距与描边即为内容宽度。
		w := trigger.Bounds().W
		if w > 0 {
			w -= 2*t.Space(1) + 2
		}
		box := ui.Column(c).Width(t.Space(56)).Gap(t.Space(1)).
			Padding(t.Space(1))
		if w > t.Space(56) {
			box.Width(w)
		}
		box.Children(func() {
			for _, opt := range options {
				item := ui.ButtonBase(c).FillWidth().Cursor(selectMultiOptionCursor(cfg, *selected, opt)).
					Height(internal.ControlHeight(t, cfg.controlSize())).
					Padding(0, t.Space(2)).
					Radius(t.Radius * 0.67).
					// ButtonBase 默认居中：选项要像菜单项一样左对齐，
					// 否则复选框与文字会缩在面板中间。
					Justify(ui.Start).
					AlignItems(ui.Center).Gap(t.Space(2))
				if item.Hovered() {
					item.Background(t.SurfaceHover)
				}
				item.Children(func() {
					box := ui.Box(c).Size(t.Space(4), t.Space(4)).
						Radius(t.Space(0.5)).Border(1, t.Border).Center()
					if has(opt) {
						box.Background(t.Accent)
						box.Border(1, t.Accent)
						box.Children(func() {
							Icon(c, Check, IconSizeDIP(t.Space(2.5)), IconColor(t.AccentText))
						})
					} else {
						box.Children(func() {})
					}
					ui.Text(c, opt).TextColor(t.Text).
						FontSize(internal.ControlFont(t, cfg.controlSize())).SingleLine()
				})
				if item.Clicked() {
					if has(opt) {
						*selected = slices.DeleteFunc(*selected, func(s string) bool { return s == opt })
					} else {
						if cfg.maxCount > 0 && len(*selected) >= cfg.maxCount {
							continue
						}
						*selected = append(*selected, opt)
					}
				}
			}
		})
	})

	if !slices.Equal(before, *selected) && cfg.onChg != nil {
		cfg.onChg()
	}
	return host
}
