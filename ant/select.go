package ant

import (
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// selectOptionColorMotion 对齐 antd select/style/dropdown.js:87：选项行
// `background-color 300ms ease`（未写 timing-function → CSS 默认 ease）。
// Select / SelectMulti / SelectSearch / Combobox 共用（同一包）。
var selectOptionColorMotion = ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}

// selectClearColorMotion 对齐 antd 6.7.2 select/style/index.js:48-82：
// `.ant-select-clear` 声明 transition: color, opacity 200ms ease（CSS 默认
// ease）；hover / focus-visible 由 colorTextQuaternary→colorIcon（colorIcon
// 本库用 TextTertiary）。
var selectClearColorMotion = ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}

// selectClearVisibilityTransition 供 .ant-select-clear 与 .ant-select-suffix
// 共用：两者都有 opacity/color 200ms ease。antd 的 opacity 由
// :hover/:focus-within 门控，且 clear 在值清空时直接卸载；本库沿用 v2
// 「有值即显 clear、否则 arrow」取舍，把同一过渡用于值驱动的分支切换。
// clear 栏位仍由 ui.Show 切换，Enter/Exit Opacity(0) 让旧节点退场淡出、
// 新节点淡入（Show 自动保留退场 ghost 并从 Enter 起播）；Colors 保持既有
// hover 与 disabled / 主题色的过渡。
func selectClearVisibilityTransition() *ui.Transition {
	return &ui.Transition{Animation: selectClearColorMotion, Colors: true, Opacity: true}
}

// selectTriggerMotion 对齐 antd 6.7.2 select/style/select-input.js:104：
// `.ant-select` 基类声明 `transition: all 300ms`（CSS 默认 ease）。
// Select / SelectMulti / SelectSearch / Combobox / Autocomplete 与
// Cascader / TreeSelect 的 triggerBox 外框共用；边框/文字/焦点光环随
// Colors+Shadow 300ms 过渡。`.ant-select-clear` 另有 200ms 规则，见上。
var selectTriggerMotion = ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}

// selectOptionBackground 计算 SelectBase 单选/多选 option 行的当前底色。
// 平时无底；active（item.Focused()，指针悬停 / 键盘高亮）用 optionActiveBg
// （#f5f5f5）；selected 用 optionSelectedBg；selected 且 active 用
// dropdown.js 的 option-selected + option-active 规则 =
// controlItemBgActiveHover（主色浅底的 hover 阶，亮 #bae0ff）。
// ComboboxBase 的 active 是其 Checked 状态（不是 Focused），由
// SelectSearch / Combobox 在 Dynamic 里用 s.Checked 状态色处理。
func selectOptionBackground(t *ui.Theme, selected, active bool, activeBg s.Color) s.Attr {
	switch {
	case selected && active:
		return s.Background(BgHoverColor(t, t.Accent))
	case selected:
		return s.Background(SelectionBg(t))
	case active:
		return s.Background(activeBg)
	}
	return s.Attr{}
}

// SelectGroup 下拉分组（antd OptGroup）：组标题 + 一组选项 + 可选的本组禁用
// 标签（antd options[].disabled）。Disabled 按 Label 整串精确匹配（区分大小写），
// 只作用于本组 Options；同一列表内重复等价一次，未出现在本组 Options 的标签忽略。
// nil / 空切片不改变画面与行为。全组共用的禁用标签见 SelectDisabledOptions。
type SelectGroup struct {
	Label    string
	Options  []string
	Disabled []string
}

// SelectDisabledOptions 按 Label 逐项禁用下拉选项（antd options[].disabled）。
// 作用于 Select / SelectGrouped / SelectOf / SelectMulti / SelectSearch；其它
// 接收 ControlOption 的控件忽略（与 SelectMultiMaxCount 相同，仅 Select 系列读取）。
//
// Label 按整串精确匹配、区分大小写；同一列表里的重复标签等价一次，列表中不存在
// 的标签被忽略；nil / 空切片无变化。重复传本 Option 以最后一次非空列表为准。
// SelectGrouped 中它对所有分组生效，SelectGroup.Disabled 只禁用该组内的同名项；
// SelectOf 另可用 SelectItem.Disabled 按值禁用，两处任一命中即禁用。
//
// 禁用项保留在下拉原位与原有尺寸，文字用主题的禁用文字色（选中且禁用时底色
// 用主题的禁用容器色，对齐 antd option-disabled / option-selected 规则），无
// hover / active / selected 高亮、无选中字重与主色勾选。点击、Enter / 空格、
// 方向键、Home / End、type-ahead 均不会选中它，鼠标移入也不会成为 active；
// 信号不变、不触发 OnChange。整控件 Disabled(true) 优先于逐项禁用；程序写
// selected 到禁用项仍显示其 Label / 文案，AllowClear 仍可清除。
func SelectDisabledOptions(labels []string) ControlOption {
	return func(c *controlConfig) {
		if len(labels) == 0 {
			return
		}
		// 复制调用方切片，避免其后续改写影响已应用的配置。
		c.disabledOptions = append([]string(nil), labels...)
	}
}

// selectLabelDisabled 报告 Label 是否被 SelectDisabledOptions 或所在分组的
// Disabled 列表命中；group 为 nil 表示控件没有分组（SelectMulti / SelectSearch）。
func selectLabelDisabled(cfg *controlConfig, label string, group []string) bool {
	return slices.Contains(cfg.disabledOptions, label) || slices.Contains(group, label)
}

// selectAddDisabledLabels 由 SelectOf 追加 SelectItem.Disabled 对应的 Label：
// 不覆盖调用方经 SelectDisabledOptions 给出的列表，也不改写其切片。
func selectAddDisabledLabels(labels []string) ControlOption {
	return func(c *controlConfig) {
		for _, l := range labels {
			if !slices.Contains(c.disabledOptions, l) {
				c.disabledOptions = append(c.disabledOptions, l)
			}
		}
	}
}

// Select 下拉选择（antd Select）。selected 与 options 由调用方持有；自绘
// antd 规格的触发器（32px 高、11px 水平内边距、6px 圆角、右侧箭头）与
// 下拉面板（32px 选项、选中/悬停浅底），键盘导航由 SelectBase 提供：
//
//	city := ui.NewSignal("")
//	ant.Select(city, []string{"北京", "上海", "广州"}, ant.OnChange(app.reload))
//
// 状态绑定为 *ui.Signal[string]（与原生 ui.Select 一致）。共享选项
// Size / Disabled / OnChange / Placeholder / AllowClear / AriaLabel /
// Invalid（含 Warning）可用；Loading / OnClick 不生效。多选上限
// SelectMultiMaxCount 只对 SelectMulti 生效，传给本控件会被忽略。
// 逐项禁用用 SelectDisabledOptions（nil / 空无变化）；禁用项仍在列表原位、
// 可被读屏浏览，但不可选，见 SelectDisabledOptions 的完整语义。
// OnChange 只在用户选择不同值（或清除）时触发；程序写信号用 ui.Watch 跟随。
func Select(selected *ui.Signal[string], options []string, opts ...ControlOption) ui.Element {
	return selectCore(selected, []SelectGroup{{Options: options}}, opts...)
}

// SelectGrouped 带分组标题的下拉（antd 分组选择）。共享选项的生效范围同
// Select（Loading / OnClick 不生效）。逐项禁用可用 SelectDisabledOptions
// （作用于全部分组）或 SelectGroup.Disabled（只作用于该组）。状态绑定为
// *ui.Signal[string]。
func SelectGrouped(selected *ui.Signal[string], groups []SelectGroup, opts ...ControlOption) ui.Element {
	return selectCore(selected, groups, opts...)
}

func selectCore(selected *ui.Signal[string], groups []SelectGroup, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)
	inv := formItemInvalidSnapshot()
	size := cfg.controlSize()

	sel := ui.SelectBase(selected)
	trigger := sel.Trigger
	hover := ui.NewSignal(false)
	focus := ui.NewSignal(false)
	if !cfg.disabled {
		trigger.OnHover(func(in bool) { hover.Set(in) })
		trigger.OnFocus(func(in bool) { focus.Set(in) })
	}
	// 触发器：与 Input 同高的 antd Select 外框；内边距 11（paddingSM - lineWidth）。
	// 描边与箭头色随 焦点 / 展开 / 悬停 优先级切换，由信号驱动样式。
	trigger.Style(
		s.Height(internal.ControlHeight(t, size)),
		s.Padding(0, internal.InputPaddingX(t, size)),
		s.Radius(t.Radius),
		s.BorderWidth(1),
		// antd .ant-select 基础 `transition: all 300ms`（select-input.js:104）。
		ui.Animate(&ui.Transition{Animation: selectTriggerMotion, Colors: true, Shadow: true}),
		s.Background(s.Palette.Surface),
		s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(t.Space(1)),
		s.Dynamic(func() s.Attr {
			invalid := inv.value()
			status := controlStatusWith(cfg, invalid)
			border := controlBorderWith(t, cfg, invalid)
			// antd Select token：activeBorderColor=colorPrimary（focus），
			// hoverBorderColor=colorPrimaryHover（hover）；2px 10% 光环
			// 对齐 activeOutlineColor（controlOutline）。
			focusCol := inputStatusBaseWith(t, status, false)
			hoverBorder := inputStatusColorWith(t, status, false)
			switch {
			case cfg.disabled:
				return s.Of(
					s.Background(internal.FillDisabled(t)),
					s.BorderColor(t.Border),
					s.TextColor(internal.TextDisabled(t)),
				)
			case focus.Get() || sel.Open():
				return s.Of(
					s.BorderColor(focusCol),
					s.Shadow(s.BoxShadow{Spread: 2, Color: focusCol.Alpha(0.1)}),
					// antd .ant-select-suffix 恒 colorTextQuaternary（无 hover/focus 变色）
					s.TextColor(internal.TextQuaternary(t)),
				)
			case hover.Get():
				return s.Of(
					s.BorderColor(hoverBorder),
					s.TextColor(internal.TextQuaternary(t)),
				)
			default:
				return s.Of(s.BorderColor(border), s.TextColor(internal.TextQuaternary(t)))
			}
		}),
	)
	joinRadius(trigger, t.Radius)
	if cfg.disabled {
		trigger.Disabled(true).DimDisabled(false)
	}
	if cfg.label != "" {
		trigger.Label(cfg.label)
	} else {
		// 显式给触发器一个干净的可访问名（当前值 / 占位），不再由子元素文本与
		// 清除按钮的「清空选择」拼成「上海 清空选择」。与 antd aria-label/值语义一致。
		trigger.Label(func() string {
			if v := selected.Get(); v != "" {
				return v
			}
			return cfg.placeholder()
		})
	}
	if cfg.syncFn != nil || cfg.onChg != nil {
		trigger.OnChange(func() {
			if cfg.syncFn != nil {
				cfg.syncFn() // 泛型包装器先把选中文案同步回泛型值
			}
			if cfg.onChg != nil {
				cfg.onChg()
			}
		})
	}
	trigger.Children(func() {
		// 文字占满剩余宽度，箭头才能稳定贴在右端（否则 SingleLine 文本
		// 会把箭头挤出触发器可视区）。
		ui.Text(func() string {
			if v := selected.Get(); v != "" {
				return v
			}
			return cfg.placeholder()
		}).Style(
			s.FontSize(internal.ControlFont(t, size)),
			s.SingleLine(true), s.Grow(1),
			s.TextColor(func() s.Color {
				switch {
				case cfg.disabled:
					return internal.TextDisabled(t)
				case selected.Get() == "":
					return internal.PlaceholderColor(t)
				case sel.Open():
					// antd 6 select-input.js：single 选择器打开时已选文案 opacity .25
					return s.Palette.Text.Alpha(0.25)
				}
				return s.Palette.Text
			}),
		)
		// 清除图标（antd allowClear）：colorTextQuaternary，悬停 colorIcon。
		// v2 改为有选中项即出现，替代 v1 的悬停门控（触屏 / 键盘可达）。
		showClear := func() bool { return !cfg.disabled && selected.Get() != "" }
		// 箭头（antd .ant-select-suffix）：启用恒 colorTextQuaternary，无 hover/focus
		// 变色；颜色继承触发器 TextColor（Dynamic；disabled 为 TextDisabled）。
		arrow := func() {
			Icon(Down, IconSizeDIP(t.Space(3))).Style(
				s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
				ui.Animate(selectClearVisibilityTransition()),
			)
		}
		if cfg.allowClear {
			// antd select/style/index.js：清除图标出现时隐藏箭头（suffix:not(:last-child)
			// opacity 0），200ms 淡出/淡入；不是「× 与 ⌄ 并排」。分支切换仍由
			// ui.Show(clear, arrow) + selectClearVisibilityTransition 的 Enter/Exit 实现。
			ui.Show(showClear, func() {
				x := ui.ButtonBase().Style(
					s.Width(t.Space(4)), s.Height(t.Space(4)), s.Radius(t.Space(2)),
					s.Align(s.Center), s.Justify(s.Center),
					s.TextColor(internal.TextQuaternary(t)),
					s.Hover(s.TextColor(internal.TextTertiary(t))),
					// antd .ant-select-clear 的 color/opacity 200ms ease。
					s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
					ui.Animate(selectClearVisibilityTransition()),
				).Label(loc().ClearSelect)
				x.Children(func() {
					Icon(Close, IconSizeDIP(t.Space(2.5)))
				})
				x.OnClick(func() {
					// 只清值：泛型值同步与 OnChange 统一交给触发器的 OnChange
					// （selectCore 的 syncFn / cfg.onChg），这里不再单独触发。
					if selected.Peek() != "" {
						selected.Set("")
						trigger.SetChanged()
					}
				})
			}, arrow)
		} else {
			arrow()
		}
	})

	// 下拉面板：4px 内边距、8px 圆角、32px 选项高、选项内边距 0 12。
	sel.Popup(func(panel ui.Element) {
		// 浮层内有焦点时按 Esc 同样会经过 beta.19 的退场清焦点瞬态；在
		// SelectBase 的 layer 关闭前把焦点交回触发器并关闭（后设置的 OnKey
		// 先运行，命中后不把 Esc 交给层的默认 dismiss）。
		panel.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 || k.Key != ui.KeyEscape || !sel.Open() {
				return false
			}
			trigger.Focus()
			sel.Close()
			return true
		})
		internal.PopupPanelSlide(t, panel)
		panel.Style(s.Padding(t.Space(1)))
		for _, grp := range groups {
			if grp.Label != "" {
				head := ui.Row().Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(3)))
				head.Children(func() {
					ui.Text(grp.Label).Style(s.TextColor(internal.TextTertiary(t)), s.FontSize(internal.FontText(t, 0.86)))
				})
			}
			for _, opt := range grp.Options {
				disabled := selectLabelDisabled(cfg, opt, grp.Disabled)
				item := sel.Item(opt).Label(opt)
				// MyGo beta.15 起，带 Exit 的浮层在开始退场时就把它内部的焦点
				// 清到 0，随后 popLayer 才归还锚点。选择后若让焦点停在选项上，
				// Form 的 OnFocusLeave 会在这一段瞬态里误判为真实失焦（即使
				// 点击后焦点马上回到触发器）。选择项自己的 OnClick 在关闭
				// 浮层的 choose 之后、反应式刷新之前运行：先归还触发器焦点，
				// 与 antd 选择后焦点留在触发器的行为一致，也避免失焦校验误发。
				item.OnClick(func() { trigger.Focus() })
				if disabled {
					// MyGo SelectBase 自动跳过 Disabled 项的点击、聚焦、方向键 /
					// Home / End、type-ahead 与悬停高亮；这里只补 antd 的禁用
					// 视觉：colorTextDisabled 文字、选中且禁用时用
					// colorBgContainerDisabled 底色（dropdown.js &-disabled），
					// 不加粗、不出现 selected/active 主色高亮。
					// KeepFocus：点击禁用项不清掉当前 active / 焦点（MyGo 按下 disabled
					// 子树的默认行为会把焦点清到 0），之后方向键仍从原 active 继续；
					// antd 的 rc-select 也保持输入焦点。点击本身仍被 Disabled 拦下。
					item.Disabled(true).DimDisabled(false).KeepFocus()
					item.Style(
						s.Height(internal.ControlHeight(t, size)),
						s.Padding(0, t.Space(3)),
						s.Radius(internal.ControlRadius(t, Small)),
						s.Align(s.Center),
						s.Dynamic(func() s.Attr {
							if selected.Get() == opt {
								return s.Background(internal.FillDisabled(t))
							}
							return s.Attr{}
						}),
						ui.Animate(&ui.Transition{Animation: selectOptionColorMotion, Colors: true}),
					)
					item.Children(func() {
						ui.Text(opt).Style(
							s.TextColor(internal.TextDisabled(t)),
							s.FontSize(internal.ControlFont(t, size)),
							s.SingleLine(true),
						)
					})
					continue
				}
				// 选项高亮 = 焦点（键盘 / 指针悬停），选中 = Checked；
				// 选中且 active 用 controlItemBgActiveHover（antd dropdown.js
				// option-selected + option-active），由下面按运行时状态求底色。
				item.Style(
					s.Height(internal.ControlHeight(t, size)),
					s.Padding(0, t.Space(3)),
					s.Radius(internal.ControlRadius(t, Small)),
					s.Align(s.Center),
					s.Dynamic(func() s.Attr {
						return selectOptionBackground(t, selected.Get() == opt, item.Focused(), internal.FillTertiary(t))
					}),
					ui.Animate(&ui.Transition{Animation: selectOptionColorMotion, Colors: true}),
				)
				item.Children(func() {
					ui.Text(opt).Style(
						s.TextColor(s.Palette.Text),
						s.FontSize(internal.ControlFont(t, size)), // 字号随尺寸档
						s.SingleLine(true),
						s.Dynamic(func() s.Attr {
							if selected.Get() == opt {
								return s.FontWeight(s.Semibold) // antd 选中项：colorText + 600 字重
							}
							return s.Attr{}
						}),
					)
				})
			}
		}
	})
	return trigger
}

// SelectItem 泛型下拉的一个选项（antd options 的 label / value / disabled）。
type SelectItem[T any] struct {
	// Label 显示文案（选中后触发器上也显示它）。
	Label string
	// Value 选中后写回的值。
	Value T
	// Disabled 禁用本项（antd option.disabled，尾部新增字段，默认 false 保持
	// 旧行为）：仍显示 Label 并留在列表原位，但点击 / Enter / 空格 / 方向键 /
	// Home / End / type-ahead 都不会选中它，鼠标移入也不会成为 active；信号
	// 不变、不触发 OnChange。若当前值对应此项，触发器仍显示它的 Label，下拉
	// 项用禁用色且不显示 selected 高亮。程序写 selected 到该值仍可显示 Label。
	Disabled bool
}

// SelectOf 泛型下拉选择（antd Select 的 labelInValue / {label, value}）：
// 值与显示文案解耦，枚举等类型无需先转字符串。共享选项的生效范围同
// Select（Loading / OnClick 不生效）：
//
//	var sel env
//	ant.SelectOf(selected, []ant.SelectItem[env]{
//	    {Label: "测试", Value: env{"test"}},
//	    {Label: "生产", Value: env{"prod"}},
//	}, ant.OnChange(app.reconnect))
//
// 状态绑定为 *ui.Signal[T]；选项按 Label 显示、按 Value 回写。同一 Label 不得
// 出现两次（选中态按 Label 回查）；程序写 selected 时触发器文案随之同步。
// 逐项禁用用 SelectItem.Disabled（尾部字段，默认 false 保持旧行为）或
// SelectDisabledOptions（按 Label，两者任一命中即禁用）；禁用项仍保留在 Label /
// Value 映射里，所以程序写 selected 到禁用项仍会显示其 Label，清除仍把泛型值
// 归零（AllowClear / 清空逻辑不变）；用户无法选中禁用项，syncFn 不会由用户操作
// 写回禁用值。
func SelectOf[T comparable](selected *ui.Signal[T], items []SelectItem[T], opts ...ControlOption) ui.Element {
	labels := make([]string, 0, len(items))
	disabledLabels := make([]string, 0, len(items))
	byLabel := make(map[string]T, len(items))
	labelOf := make(map[T]string, len(items))
	for _, it := range items {
		labels = append(labels, it.Label)
		byLabel[it.Label] = it.Value
		labelOf[it.Value] = it.Label
		if it.Disabled {
			disabledLabels = append(disabledLabels, it.Label)
		}
	}
	cur := labelOf[selected.Peek()]
	curSig := ui.NewSignal(cur)
	// 程序写 T 值时把触发器文案同步为对应 Label（未命中则为空 → 显示占位）。
	ui.Watch(selected.Get, func(v, _ T) {
		l := labelOf[v]
		if curSig.Peek() != l {
			curSig.Set(l)
		}
	})
	// syncFn 选项放在最后：值变化后、调用方 OnChange 前执行，把选中的 Label
	// 回写成泛型值，保证回调里读到的是新值（v1 由闭包变量承担，v2 改为信号）。
	// 先复制调用方传入的 opts：追加到原切片底层数组会污染/竞争调用方的切片。
	opts = append(append([]ControlOption(nil), opts...), func(cfg *controlConfig) {
		cfg.syncFn = func() {
			if v, ok := byLabel[curSig.Peek()]; ok {
				selected.Set(v)
			} else {
				// 清除后 Label 为空：查不到对应项，此时须显式写回零值，否则泛型值
				// 停留在旧值、下一帧又由旧值反查出旧文案（AllowClear 失效）。
				var zero T
				selected.Set(zero)
			}
		}
	})
	if len(disabledLabels) > 0 {
		// SelectItem.Disabled 的标签追加到 SelectDisabledOptions 列表；在
		// selectCore 里与调用方给出的禁用标签同样按 Label 渲染 / 交互。
		opts = append(opts, selectAddDisabledLabels(disabledLabels))
	}
	return Select(curSig, labels, opts...)
}
