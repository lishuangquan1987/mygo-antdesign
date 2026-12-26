package ant

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// SelectSearch 可搜索下拉（antd Select showSearch）：键入关键字过滤候选，
// 只能选中候选之一（与 Combobox 的差别是值受限）。*selected 是唯一真源：调用方
// 程序化改值会同步到触发器与过滤关键字。共享选项 Size / Disabled / OnChange /
// OnSubmit / Placeholder / AllowClear / AriaLabel / Invalid（含 Warning）可用
// （OnSubmit 只在 Enter 未命中候选时触发）；Loading / OnClick 不生效：
//
//	city := ui.NewSignal("")
//	ant.SelectSearch(city, []string{"北京", "上海", "广州"})
//
// 状态绑定为 *ui.Signal[string]（选中值）；输入框的过滤关键字是控件内部信号
// （用 ui.NewSignal 自管），通过 ui.Watch 跟随 selected 的程序化改写。
// OnChange 只在用户选中不同候选（或清除）时触发。
func SelectSearch(selected *ui.Signal[string], options []string, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)
	size := cfg.controlSize()

	// query：输入框的过滤关键字（控件自管状态，不对外暴露）。
	query := ui.NewSignal(selected.Peek())
	// *selected 是唯一真源：调用方程序化改值（与当前关键字不同）时同步到输入框。
	ui.Watch(selected.Get, func(v, _ string) {
		if query.Peek() != v {
			query.Set(v)
		}
	})

	label := loc().SelectSearchLabel
	if cfg.label != "" {
		label = cfg.label
	}
	// 触发器外框与 TextInput 同款：内层原语在闭包内创建并去掉自带的边框 /
	// 内边距 / 圆角，外框统一描边，右端带下拉箭头（antd Select showSearch
	// 仍是 Select，保留箭头）。禁用态 / 悬停描边由 inputFrame 统一给出。
	frame := inputFrame(t, cfg)
	// SelectSearch 是 Select 而非输入框：antd .ant-select 基础是 `transition:
	// all 300ms`（select-input.js:104），覆盖 inputFrame 的 Input 200ms。
	frame.Style(ui.Animate(&ui.Transition{Animation: selectTriggerMotion, Colors: true, Shadow: true}))
	// FocusWithin 状态描边 + 光环：输入聚焦时自动应用（v2 不再轮询 Focused）。
	inputFocusRing(frame, t, cfg)
	// MyGo 的 ComboboxBase 把弹层固定锚在内层输入元素上（anchorTo 未导出，
	// Popup 的 MinWidth 也取输入宽）。若输入只占外框内容区（中档 x=12、
	// 宽 292、高 18），弹层就会窄于触发器 40px、顶边又上移盖住外框底边。
	// 这里去掉外框水平内边距与间距，让输入撑满整个外框并把内边距移到输入
	// 自身；箭头 / 清除按钮绝对定位叠在右端不参与布局。这样锚点几何等于
	// 外框：弹层 x=外框 x、top=外框底+4、宽=外框宽，三档尺寸与紧凑密度一致。
	frame.Style(s.Padding(0), s.Gap(0), s.Position(s.Relative))
	h := internal.ControlHeight(t, size)
	padX := internal.InputPaddingX(t, size)
	padY := (h - internal.ControlFont(t, size)*1.32) / 2
	// 箭头继承外框文字色：antd .ant-select-suffix 启用恒 colorTextQuaternary，
	// 无 hover 变色；禁用 colorTextDisabled。
	if cfg.disabled {
		frame.Style(s.TextColor(internal.TextDisabled(t)))
	} else {
		frame.Style(s.TextColor(internal.TextQuaternary(t)))
	}
	var cb *ui.ComboboxParts
	frame.Children(func() {
		// 包一层 Box：避免与上一页同位置的 TextArea 节点复用编辑器状态（同 TextInput）。
		ui.Box().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			cb = ui.ComboboxBase(query)
			inp := cb.Input
			inp.Placeholder(cfg.placeholder()).Label(label)
			if cfg.disabled {
				// 关闭自动淡出（同 Combobox）。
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
				s.Grow(1), s.Width(s.Fill), s.Height(h), s.MinHeight(0), s.MinWidth(0),
				s.Padding(padY, padX, padY, padX+t.Space(7)),
				s.Radius(0), s.BorderWidth(0),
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
	})
	// 右端叠加层：清除按钮（antd allowClear，有选中项即出现并替代箭头）或
	// 下拉箭头。绝对定位在外框右缘，不参与输入框宽度计算，保证锚点=外框。
	frame.Children(func() {
		overlay := ui.Row().Style(
			s.Position(s.Absolute), s.Right(0), s.Top(0), s.Bottom(0), s.Width(t.Space(7)),
			s.Align(s.Center), s.Justify(s.Center), s.Gap(0),
		)
		overlay.Children(func() {
			arrow := func() {
				Icon(Down, IconSizeDIP(t.Space(3))).Style(
					s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
					ui.Animate(selectClearVisibilityTransition()),
				)
			}
			if cfg.allowClear {
				ui.Show(func() bool {
					return selected.Get() != "" && !cfg.disabled
				}, func() {
					// antd Select showSearch 仍是 Select，清除按钮走 .ant-select-clear
					// （select/style/index.js:48-82）：线形 Close 图标继承
					// colorTextQuaternary→hover colorIcon（本库 TextTertiary），
					// color/opacity 200ms ease；不是输入类 clearControl 的实心圆叉。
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
						query.Set("")
						if cfg.onChg != nil {
							cfg.onChg()
						}
					})
				}, arrow)
			} else {
				arrow()
			}
		})
	})

	cb.Popup(func(panel ui.Element) {
		internal.PopupPanelSlide(t, panel)
		panel.Style(s.Padding(t.Space(1)))
		ui.For(func() []string {
			q := strings.ToLower(strings.TrimSpace(query.Get()))
			if q == "" {
				return options
			}
			out := make([]string, 0, len(options))
			for _, opt := range options {
				if strings.Contains(strings.ToLower(opt), q) {
					out = append(out, opt)
				}
			}
			return out
		}, func(opt string) string { return opt }, func(opt string) {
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
			item.OnClick(func() {
				if selected.Peek() == o {
					return
				}
				selected.Set(o)
				if cfg.onChg != nil {
					cfg.onChg()
				}
			})
		})
		cb.Empty(func() {
			ui.Text(loc().NoMatches).Style(
				s.TextColor(s.Palette.TextMuted), s.FontSize(internal.FontText(t, 0.86)), s.Padding(t.Space(2)),
			)
		})
	})
	return frame
}
