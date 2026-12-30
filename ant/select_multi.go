package ant

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// SelectMulti 多选下拉（antd Select mode="multiple"）。selected 由调用方
// 持有，点击选项切换选中，触发器内以标签展示已选：
//
//	tags := ui.NewSignalFunc([]string(nil), slices.Equal)
//	ant.SelectMulti(tags, []string{"前端", "后端", "设计"}, ant.OnChange(app.save))
//
// 状态绑定为 *ui.Signal[[]string]（切片不可比较，调用方用 ui.NewSignalFunc
// 配 slices.Equal 创建）。共享选项 Size / Disabled / OnChange / Placeholder /
// AllowClear / AriaLabel / Invalid（含 Warning）可用；Loading / OnClick 不生效。
// 专属选项 SelectMultiMaxCount 限定最多可选几项：达到上限后未选中的选项被禁用，
// 已选中的仍可取消。逐项禁用用 SelectDisabledOptions（按 Label 整串精确匹配；
// nil / 空无变化）。显式禁用始终优先于多选上限：被 SelectDisabledOptions 命中
// 的项无论是否已选、是否达到上限都不可切换，已选项的标签不显示移除按钮；
// SelectMultiMaxCount 只禁用达到上限后尚未选中的项（显式禁用项同样不可选），
// 不豁免显式禁用项，已选中的非显式禁用项仍可点选取消或用标签 × 移除，
// AllowClear 仍清空全部已选。OnChange 只在用户增删选项或清除（值真的改变）时
// 触发。
func SelectMulti(selected *ui.Signal[[]string], options []string, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)
	size := cfg.controlSize()

	inv := formItemInvalidSnapshot()
	sel := ui.SelectBaseMultiple(selected)
	trigger := sel.Trigger
	hover := ui.NewSignal(false)
	focus := ui.NewSignal(false)
	if !cfg.disabled {
		trigger.OnHover(func(in bool) { hover.Set(in) })
		trigger.OnFocus(func(in bool) { focus.Set(in) })
	}
	trigger.Style(
		// 高度与单选 Select 一致：32（antd controlHeight，MyGo 的 Height/MinHeight 已含
		// 描边）。此前 MinHeight(30) + 4px 垂直内边距被标签撑到 34；垂直 padding 收到
		// 1px 后，MinHeight 直接给 ControlHeight 得 32。
		s.MinHeight(internal.ControlHeight(t, size)),
		// antd multiple 的垂直内边距为 1px（select-input-multiple.js：multi-padding-vertical），
		// 标签 24 + 上下 1 + 描边 = 32，与单选 Select 同高；原先 4px 内边距把触发器撑到 34。
		s.Padding(t.Space(0.25), t.Space(2)),
		s.Radius(t.Radius), s.BorderWidth(1),
		s.Align(s.Center), s.Justify(s.Start), s.Gap(t.Space(1)),
		// antd .ant-select 基础 `transition: all 300ms`（select-input.js:104）。
		ui.Animate(&ui.Transition{Animation: selectTriggerMotion, Colors: true, Shadow: true}),
		s.Dynamic(func() s.Attr {
			invalid := inv.value()
			status := controlStatusWith(cfg, invalid)
			focusCol := inputStatusBaseWith(t, status, false)
			hoverCol := inputStatusColorWith(t, status, false)
			switch {
			case cfg.disabled:
				// antd 禁用选择器（含 multiple）底色 colorBgContainerDisabled
				// （select-input.js &-disabled / token multipleSelectorBgDisabled）。
				return s.Of(s.Background(internal.FillDisabled(t)), s.BorderColor(t.Border))
			case focus.Get() || sel.Open():
				// antd Select focused/open：activeBorderColor（colorPrimary）+ 2px 10% 光环。
				return s.Of(
					s.Background(s.Palette.Surface),
					s.BorderColor(focusCol),
					s.Shadow(s.BoxShadow{Spread: 2, Color: focusCol.Alpha(0.1)}),
				)
			case hover.Get():
				// antd hoverBorderColor（悬停描边取主色 / 语义色）
				return s.Of(s.Background(s.Palette.Surface), s.BorderColor(hoverCol))
			default:
				return s.Of(s.Background(s.Palette.Surface), s.BorderColor(controlBorderWith(t, cfg, invalid)))
			}
		}),
	)
	joinRadius(trigger, t.Radius)
	if cfg.label != "" {
		trigger.Label(cfg.label)
	} else {
		trigger.Label(loc().SelectMultiLabel)
	}
	if cfg.disabled {
		// 禁用样式已显式给出（灰底 + 标签/占位文字 TextDisabled），不再叠 MyGo 的
		// 整体自动淡化，否则标签会被重复减淡、看不清。
		trigger.Disabled(true).DimDisabled(false)
	}
	// 选项切换由 SelectBaseMultiple 经 setByUser(userChanged(trigger)) 报告；
	// 标签移除 / 清除按钮走 trigger.SetChanged()，统一在这里触发 OnChange。
	if cfg.onChg != nil {
		trigger.OnChange(cfg.onChg)
	}

	arrow := func() {
		Icon(Down, IconSizeDIP(t.Space(3)), IconColor(internal.TextQuaternary(t))).Style(
			s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
			ui.Animate(selectClearVisibilityTransition()),
		) // antd 箭头 colorTextQuaternary（与单选 Select 一致）
	}
	trigger.Children(func() {
		// antd multiple 的 content 是 flex-wrap: wrap（select-input-multiple.js）：标签
		// 放不下时换行、触发器随行数增高。原先不换行，8 个标签会被压到只剩「… ×」。
		chips := ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.Grow(1), s.Wrap(true))
		chips.Children(func() {
			ui.Dynamic(func() {
				vals := selected.Get()
				if len(vals) == 0 {
					ui.Text(cfg.placeholder()).Style(
						s.TextColor(func() s.Color {
							if cfg.disabled {
								return internal.TextDisabled(t)
							}
							return internal.PlaceholderColor(t)
						}),
						s.FontSize(internal.ControlFont(t, size)),
					)
					return
				}
				for _, v := range vals {
					tag := v
					// antd 标签高度 multipleItemHeight：small 16 / middle 24 / large 32，
					// 文字继承 14px；内边距 inline-start 8 / inline-end 4。移除图标初始
					// colorIcon（TextTertiary）、hover colorIconHover（Palette.Text），
					// antd select-input-multiple.js:89-104 对 remove 自身无 transition、无背景。
					chipH := t.Space(6)
					switch size {
					case internal.SizeSmall:
						chipH = t.Space(4)
					case internal.SizeLarge:
						chipH = t.Space(8)
					}
					chip := ui.Row().Style(
						s.Height(chipH), s.Padding(0, t.Space(1)), s.Radius(t.Radius*0.67),
						s.Background(internal.FillSecondary(t)), s.Align(s.Center), s.Gap(t.Space(1)),
					)
					chip.Children(func() {
						// 小档标签 16px 高，文字用 12px（antd small 标签字号）；其余档继承 14px。
						tagFont := t.FontSize
						if size == internal.SizeSmall {
							tagFont = internal.FontText(t, 0.86)
						}
						ui.Text(tag).Style(
							s.TextColor(func() s.Color {
								if cfg.disabled {
									return internal.TextDisabled(t)
								}
								return s.Palette.Text
							}), s.FontSize(tagFont),
							s.PaddingStart(t.Space(1)), s.SingleLine(true),
						)
						if cfg.disabled || !selectLabelDisabled(cfg, tag, nil) {
							// antd 多个选择器：closable = !disabled && !itemDisabled。
							// 显式禁用项的标签不显示移除按钮（整控件 Disabled 的旧
							// 观感保持原样，优先于逐项禁用）；AllowClear 仍可清空全部。
							x := ui.ButtonBase().Style(
								s.Width(t.Space(3.5)), s.Height(t.Space(3.5)), s.Radius(t.Space(1.75)),
								s.Align(s.Center), s.Justify(s.Center),
								s.TextColor(internal.TextTertiary(t)),
								s.Hover(s.TextColor(s.Palette.Text)),
							).Label(sprintf(loc().RemoveTagFormat, tag))
							x.Children(func() {
								Icon(Close, IconSizeDIP(t.Space(2)))
							})
							x.OnClick(func() {
								if cfg.disabled {
									return
								}
								selected.Update(func(xs []string) []string {
									return slices.DeleteFunc(xs, func(s string) bool { return s == tag })
								})
								trigger.SetChanged()
							})
						}
					})
				}
			})
		})
		if cfg.allowClear {
			ui.Show(func() bool {
				return len(selected.Get()) > 0 && !cfg.disabled
			}, func() {
				// 清除图标（antd allowClear）：有选中项即出现，替代下拉箭头。
				x := ui.ButtonBase().Style(
					s.Width(t.Space(4)), s.Height(t.Space(4)), s.Radius(t.Space(2)),
					s.Align(s.Center), s.Justify(s.Center),
					// antd .ant-select-clear：colorTextQuaternary→hover colorIcon
					// （本库 TextTertiary），color/opacity 200ms ease。
					s.TextColor(internal.TextQuaternary(t)),
					s.Hover(s.TextColor(internal.TextTertiary(t))),
					s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
					ui.Animate(selectClearVisibilityTransition()),
				).Label(loc().ClearSelect)
				x.Children(func() {
					Icon(Close, IconSizeDIP(t.Space(2.5)))
				})
				x.OnClick(func() {
					if cfg.disabled || len(selected.Peek()) == 0 {
						return
					}
					selected.Set(nil)
					trigger.SetChanged()
				})
			}, arrow)
		} else {
			arrow()
		}
	})

	sel.Popup(func(panel ui.Element) {
		// 同 ant.Select：选项 / 面板内按 Esc 先把焦点交回触发器再关闭，避免
		// beta.19 退场清焦点的瞬态误触 Form onBlur 校验。
		panel.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 || k.Key != ui.KeyEscape || !sel.Open() {
				return false
			}
			trigger.Focus()
			sel.Close()
			return true
		})
		internal.PopupPanelSlide(t, panel)
		// 下拉宽度对齐触发器：antd 的 Select 下拉最小宽度等于选择框宽度（多选
		// 全宽时尤其明显，此前固定 224 会缩成一条窄菜单）。触发器已完成布局，
		// 取它的宽度扣掉面板内边距与描边后作为内容宽度。
		w := trigger.Bounds().W
		if w > 0 {
			w -= 2*t.Space(1) + 2
		}
		wAttr := s.Width(t.Space(56))
		if w > t.Space(56) {
			wAttr = s.Width(w)
		}
		box := ui.Column().Style(wAttr, s.Gap(t.Space(1)), s.Padding(t.Space(1)))
		box.Children(func() {
			for _, opt := range options {
				o := opt
				explicitDisabled := selectLabelDisabled(cfg, o, nil)
				// disabledFor 上限后未选中的项（已选中的仍可取消）；antd disabled option 的
				// 文字用 colorTextDisabled（dropdown.js &-option-disabled），从「看起来
				// 仍可选」改为灰显。原先 .DimDisabled(false) 且没改文字色 → 视觉不可辨。
				disabledFor := func() bool {
					if cfg.maxCount <= 0 {
						return false
					}
					cur := selected.Get()
					return len(cur) >= cfg.maxCount && !slices.Contains(cur, o)
				}
				item := sel.Item(o).Label(o)
				item.Style(
					s.Width(s.Fill), s.Height(internal.ControlHeight(t, size)),
					s.Padding(0, t.Space(3)), s.Radius(t.Radius*0.67),
					s.Justify(s.Start), s.Align(s.Center), s.Gap(t.Space(2)),
					// 选中行与 antd 一致：controlItemBgActive 浅底（选中优先于焦点 /
					// 悬停）；选中且 active（Focused）用 controlItemBgActiveHover
					// #bae0ff。字重 600 与右侧 CheckOutlined 由下面的 children 给出。
					s.Dynamic(func() s.Attr {
						if explicitDisabled {
							if slices.Contains(selected.Get(), o) {
								// antd &-disabled.option-selected：禁用容器底
								// colorBgContainerDisabled，不用 selected 蓝底。
								return s.Background(internal.FillDisabled(t))
							}
							return s.Attr{}
						}
						return selectOptionBackground(t, slices.Contains(selected.Get(), o), item.Focused(), t.SurfaceHover)
					}),
					ui.Animate(&ui.Transition{Animation: selectOptionColorMotion, Colors: true}),
				)
				switch {
				case explicitDisabled:
					// 显式禁用无论是否已选、是否达到上限都不可切换；关闭自动淡化。
					// KeepFocus 同单选：点击禁用项不丢掉当前 active / 焦点。
					item.Disabled(true).DimDisabled(false).KeepFocus()
				case cfg.maxCount > 0:
					// 达到上限后禁用未选项（已选项仍可取消）；关闭自动淡化以保持与 v1 相同观感。
					item.Disabled(disabledFor).DimDisabled(false)
				}
				item.Children(func() {
					ui.Text(o).Style(
						s.TextColor(func() s.Color {
							if explicitDisabled || disabledFor() {
								return internal.TextDisabled(t)
							}
							return s.Palette.Text
						}),
						s.FontSize(internal.ControlFont(t, size)), s.SingleLine(true), s.Grow(1),
						s.Dynamic(func() s.Attr {
							if slices.Contains(selected.Get(), o) && !explicitDisabled {
								return s.FontWeight(s.Semibold) // antd optionSelectedFontWeight 600
							}
							return s.Attr{}
						}),
					)
					// antd 6.7.2 multiple：选中项右侧显示 CheckOutlined（默认
					// menuItemSelectedIcon），颜色 colorPrimary；未选项没有复选框。
					ui.Dynamic(func() {
						if !slices.Contains(selected.Get(), o) {
							return
						}
						if explicitDisabled {
							// rc-select 对禁用且选中的项照样渲染勾选图标，但 antd
							// 样式仅给 selected:not(disabled) 主色；此处用禁用文字色。
							Icon(Check, IconSizeDIP(t.Space(3)), IconColor(internal.TextDisabled(t)))
							return
						}
						Icon(Check, IconSizeDIP(t.Space(3)), IconColor(s.Palette.Accent))
					})
				})
			}
		})
	})
	return trigger
}
