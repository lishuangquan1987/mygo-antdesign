package ant

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// Combobox 可输入下拉（antd Combobox）：点击触发器展开全部候选，候选按原顺序
// 列出、不过滤；键入的自由文本保留在 *selected，值不限于候选之一。与原生
// ui.Combobox 的差异：原生按输入前缀过滤候选并在失焦时回退到已选项，ant 不过滤、
// 不回退；需要按输入过滤候选请用 Autocomplete。三个可键入的下拉的分工：
// SelectSearch 值限于候选、按输入过滤；Combobox 值不限、不过滤；Autocomplete
// 值不限、按输入过滤。三者的 OnChange 都只在候选被选中（点选或回车）时触发，
// 键入自由文本不触发。
//
//	q := ui.NewSignal("")
//	ant.Combobox(q, []string{"重启服务", "重启网关"}, ant.OnChange(app.picked))
//
// 状态绑定为 *ui.Signal[string]（即输入框文本，原生 ui.Combobox 同款）。
// 共享选项 Size / Disabled / OnChange / OnSubmit / Placeholder / AllowClear /
// AriaLabel / Invalid（含 Warning）可用；Loading / OnClick 不生效。
// OnSubmit 只在 Enter 未命中候选时触发（选中候选走 OnChange）。
func Combobox(selected *ui.Signal[string], options []string, opts ...ControlOption) ui.Element {
	return comboboxCore(selected, func() []string { return options }, opts, false)
}

// comboboxCore Combobox / Autocomplete 的自绘实现：ui.ComboboxBase 触发器输入框 +
// 候选面板（Select 同款观感），键入文本保留在 selected；optionsFn 在 For 的绑定中
// 读取（可随输入信号动态给出候选）。
//
// emitTypedChange 区分两个控件的 OnChange 语义（对齐 antd 6.7.2）：
//   - Combobox（false）：只有候选落定（点选 / 回车）才触发 OnChange；键入自由文本
//     不触发；
//   - Autocomplete（true）：input 的 value 变化即触发 OnChange（键入 / 粘贴 / 清空 /
//     候选落定导致的文本变化）；候选落定与文本变化同一次值变化只触发一次。
func comboboxCore(selected *ui.Signal[string], optionsFn func() []string, opts []ControlOption, emitTypedChange bool) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)
	size := cfg.controlSize()

	// 记录最近一次「落定」的值（初始值、程序写值、候选被点选 / 回车选中或清除）。
	// 用户键入 / 粘贴的自由文本不算落定：input.OnChange 标 dirty，选中候选时
	// 即使候选文案与键入文本相同也要回调；只有既未编辑过、又等于上次落定值
	// （重复点选当前候选）才不触发 OnChange。
	committed := selected.Peek()
	// notified 是 Autocomplete 语义下最近一次已触发 OnChange 的值：键入时随
	// inp.OnChange 更新，候选落定时与它比较可避免「文本变化 + Item.OnClick」
	// 对同一次值变化回调两次。
	notified := selected.Peek()
	dirty := false

	// 触发器外框与 Select / TextInput 同款：内层输入在闭包内创建并去掉自带的
	// 边框 / 内边距 / 圆角，外框统一描边（与 SelectSearch 同一结构），
	// 右端可放 allowClear 的清除按钮。
	frame := inputFrame(t, cfg)
	// Combobox/Autocomplete 在 antd 是 Select（AutoComplete 用 Select 渲染），
	// 外框是 `.ant-select` 的 `transition: all 300ms`，覆盖 inputFrame 的
	// Input 200ms；Hover/Focus 目标色与 inputFrame 相同（hover/active）。
	frame.Style(ui.Animate(&ui.Transition{Animation: selectTriggerMotion, Colors: true, Shadow: true}))
	// FocusWithin 状态描边 + 光环：输入聚焦时由引擎就地切换（v2 不再轮询 Focused）。
	inputFocusRing(frame, t, cfg)
	var cb *ui.ComboboxParts
	frame.Children(func() {
		// 包一层 Box：避免与上一页同位置的 TextArea 节点复用编辑器状态（同 TextInput）。
		ui.Box().Style(s.Grow(1)).Children(func() {
			// ComboboxBase 必须在闭包内创建：构造时即把输入节点挂到当前父容器。
			cb = ui.ComboboxBase(selected)
			inp := cb.Input
			// 自由编辑（键入 / 粘贴 / 剪切 / 撤销）置 dirty；候选落定时
			// ComboboxBase 改写输入文本也可能触发本回调，但紧随其后的
			// Item.OnClick 会统一收口（清 dirty 并提交）。程序直接写 selected
			// 不经过输入框，不会触发本回调。
			inp.OnChange(func() {
				dirty = true
				// Autocomplete：input 的 value 变化即触发 OnChange（antd 6.7.2
				// AutoComplete onChange 语义）。Combobox 保持仅在候选落定时触发。
				if emitTypedChange && !cfg.disabled && cfg.onChg != nil {
					if v := selected.Peek(); v != notified {
						notified = v
						cfg.onChg()
					}
				}
			})
			inp.Placeholder(cfg.placeholder())
			if cfg.label != "" {
				inp.Label(cfg.label)
			}
			if cfg.disabled {
				// 关闭 MyGo 的 50% 自动淡出：antd 禁用态靠 colorBgContainerDisabled /
				// colorTextDisabled / colorBorder 表达，不整体变淡（此前 #F5F5F5 /
				// #D9D9D9 被洗成 #FAFAFA / #EAEAEA，与并排的禁用 Select 不一致）。
				inp.Disabled(true).DimDisabled(false)
			}
			if cfg.onSub != nil {
				// 与 TextInput 一致：禁用 / 只读时拦截提交。
				onSub, blocked := cfg.onSub, cfg.disabled || cfg.readonly
				inp.OnSubmit(func() {
					if blocked {
						return
					}
					onSub()
				})
			}
			attrs := []s.Attr{
				s.Grow(1), s.Padding(0), s.Radius(0), s.BorderWidth(0),
				s.Background(s.Palette.Surface),
				s.FontSize(internal.ControlFont(t, size)),
				s.PlaceholderColor(internal.PlaceholderColor(t)), // antd 占位 colorTextPlaceholder
				s.TextColor(s.Palette.Text),
			}
			if cfg.disabled {
				attrs = append(attrs,
					s.Background(internal.FillDisabled(t)),
					s.TextColor(internal.TextDisabled(t)),
				)
			}
			inp.Style(attrs...)
		})
		// 清除按钮（antd allowClear）：有内容即出现，点击清空输入并触发 OnChange。
		if cfg.allowClear {
			ui.Show(func() bool {
				return selected.Get() != "" && !cfg.disabled
			}, func() {
				// antd AutoComplete 由 Select 渲染（AutoComplete.js:9,101,152-159），
				// 清除按钮走 .ant-select-clear（select/style/index.js:48-82）：
				// 线形 Close 图标继承 colorTextQuaternary→hover colorIcon（本库
				// TextTertiary），color/opacity 200ms ease；不是输入类实心圆叉。
				x := ui.ButtonBase().Style(
					s.Width(t.Space(4)), s.Height(t.Space(4)), s.Radius(t.Space(2)),
					s.Align(s.Center), s.Justify(s.Center),
					s.TextColor(internal.TextQuaternary(t)),
					s.Hover(s.TextColor(internal.TextTertiary(t))),
					s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
					ui.Animate(selectClearVisibilityTransition()),
				).Label(loc().Clear)
				x.Children(func() {
					Icon(Close, IconSizeDIP(t.Space(2.5)))
				})
				x.OnClick(func() {
					if selected.Peek() == "" {
						return
					}
					selected.Set("")
					committed = ""
					notified = ""
					dirty = false
					if cfg.onChg != nil {
						cfg.onChg()
					}
				})
			})
		}
		// 程序写值 / 外部重置 / 用户自由编辑都同步 committed 与 notified：外部重置后若
		// 保留旧 notified，随后重新键入同一文本，或点选与旧文本同名的候选，会被误判为
		// 「值未变化」而漏一次 Autocomplete 的 OnChange（P2-1）。用户键入时 inp.OnChange
		// 也已同步过同一 v；候选落定的 dirty 仍为真，Item.OnClick 仍会处理（不重复回调）。
		// Watch 在事件处理器之后触发，不会抢在 inp.OnChange / Item.OnClick 之前吞掉落定。
		ui.Watch(selected.Get, func(v, _ string) {
			committed = v
			notified = v
		})
	})

	// 候选面板与 Select 相同：8px 圆角、选项高随尺寸档、选中/悬停浅底。
	cb.Popup(func(panel ui.Element) {
		internal.PopupPanelSlide(t, panel)
		panel.Style(s.Padding(t.Space(1)))
		ui.For(optionsFn, func(opt string) string { return opt }, func(opt string) {
			o := opt
			item := cb.Item(o).Label(o).Style(
				s.Height(internal.ControlHeight(t, size)),
				s.Padding(0, t.Space(2)),
				s.Radius(t.Radius*0.67),
				s.Align(s.Center),
				s.Dynamic(func() s.Attr {
					if selected.Get() == o {
						// 已选且高亮（ComboboxBase 的 Checked = active，指针悬停 /
						// 方向键）用 controlItemBgActiveHover。
						return s.Of(
							s.Background(SelectionBg(t)),
							s.Checked(s.Background(BgHoverColor(t, t.Accent))),
						)
					}
					// 高亮（指针悬停 / 方向键）= Checked 状态；悬停浅底。
					return s.Of(s.Checked(s.Background(s.Palette.SurfaceHover)))
				}),
				ui.Animate(&ui.Transition{Animation: selectOptionColorMotion, Colors: true}),
			)
			item.Children(func() {
				ui.Text(o).Style(
					s.TextColor(s.Palette.Text), s.FontSize(internal.ControlFont(t, size)), s.SingleLine(true),
				)
			})
			// 选中候选（点选或回车）时值已写回 selected；只有值真的变化才回调。
			item.OnClick(func() {
				if dirty || o != committed {
					committed = o
					dirty = false
					if cfg.onChg != nil {
						if emitTypedChange {
							// Autocomplete：若候选落定改写了 input 文本，inp.OnChange
							// 已为这次值变化回调过；只有文本没走 input 回调时补发。
							if v := selected.Peek(); v != notified {
								notified = v
								cfg.onChg()
							}
						} else {
							cfg.onChg()
						}
					}
				}
			})
		})
	})
	return frame
}

// Autocomplete 自动补全（antd Autocomplete）：保留用户键入内容，同时给出
// 候选建议；与 ant.Combobox 的差别是候选按输入过滤（包含即命中，不区分大小写）：
//
//	ant.Autocomplete(city, []string{"北京", "上海", "广州"})
//
// 基于自绘的 Combobox 触发器与候选面板（与 Select 同款观感）；键入的
// 自由文本保留在 value，不限于候选之一。OnChange 对齐 antd 6.7.2 AutoComplete：
// input 的 value 变化就触发（键入 / 粘贴 / 清空 / 候选落定造成文本变化）——
// 与 Combobox 不同（后者只在候选落定时触发）；值未变（点选与当前文本相同的
// 候选、重复点选同一项）不重复回调。suggestions 是控件创建时的候选切片，过滤在
// 绑定中按键入信号实时进行（需要候选随其它状态变化时，把控件放进 ui.Dynamic 重建）。
// 共享选项生效范围同 Combobox（含 Placeholder / AllowClear）。
func Autocomplete(value *ui.Signal[string], suggestions []string, opts ...ControlOption) ui.Element {
	filtered := func() []string {
		q := strings.ToLower(strings.TrimSpace(value.Get()))
		if q == "" {
			return suggestions
		}
		out := make([]string, 0, len(suggestions))
		for _, s := range suggestions {
			if strings.Contains(strings.ToLower(s), q) {
				out = append(out, s)
			}
		}
		return out
	}
	return comboboxCore(value, filtered, opts, true)
}
