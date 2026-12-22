package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Tabs（antd-mobile v5.43.0 Tabs 自建，docs/design/16 §6.3）。
//
// 视觉规格（tabs.less）：header 下 1px 描边；页签文字 17px、上下 8/10px、
// 左右 12px；选中主色 + 底部 2px 主色指示条（圆角同高）；禁用 50% 透明度；
// 内容区 padding 12px。可横滑页签（ScrollView）。
//
// 与 ui.Tabs / ant.Tabs 语义不同：antd-mobile 的指示条是底部细线；
// Tabs 默认只渲染页签行（内容由应用配 PageView），传 TabsContent 时渲染
// 当前页签的内容面板（默认 12px 内边距，可经 TabsContentPadding(false) 关闭）。

// TabsOption 定制页签。
type TabsOption func(*tabsConfig)

type tabsConfig struct {
	disabled       []bool
	onChange       func(index int)
	contentPadding bool
	content        func(index int)
}

// TabsDisabled 逐项禁用（长度不足时按 false）。
func TabsDisabled(disabled []bool) TabsOption { return func(c *tabsConfig) { c.disabled = disabled } }

// TabsOnChange 选中变化回调（参数为索引）。
func TabsOnChange(fn func(index int)) TabsOption { return func(c *tabsConfig) { c.onChange = fn } }

// TabsContentPadding 内容区带 12px 内边距（默认带；与 PageView 组合时可关）。
func TabsContentPadding(b bool) TabsOption { return func(c *tabsConfig) { c.contentPadding = b } }

// TabsContent 当前页签的内容面板构建函数（索引即 selected 的当前值）。
// 提供后 Tabs 会在页签行下方用 Dynamic 切换对应面板，并带 RoleTabPanel
// 语义；不提供时保持旧行为（仅页签行 + 可选 12px 占位，内容由应用自配）。
func TabsContent(fn func(index int)) TabsOption {
	return func(c *tabsConfig) { c.content = fn }
}

// Tabs 受控页签（选中索引由信号绑定；条目切片驱动）：
//
//	cur := ui.NewSignal(0)
//	antmobile.Tabs(cur, []string{"首页", "订单", "我的"},
//	    antmobile.TabsOnChange(func(i int) {}))
func Tabs(selected *ui.Signal[int], items []string, opts ...TabsOption) ui.Element {
	if selected == nil {
		panic("antmobile.Tabs: selected signal must not be nil")
	}
	cfg := tabsConfig{contentPadding: true}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	sp := tok.Spacing
	font17 := tok.FontSize9
	const (
		lineH  = float32(2) // active-line-height: 2px
		padX   = float32(12)
		padTop = float32(8)
		padBot = float32(10)
	)

	// antd-mobile Tabs 动效：墨条位置 / 宽度与横向自动滚动使用 react-spring
	// （tension 300，clamp 由 MyGo 弹簧近似 + 位移逐帧绘制）；两侧 30px
	// 渐变遮罩透明度随滚动淡入淡出。
	inkSpring := ui.Animation{Spring: ui.SpringOptions{Mass: 1, Stiffness: 300, Damping: 26}}
	maskSpring := ui.Animation{Spring: ui.SpringOptions{Mass: 1, Stiffness: 170, Damping: 26}}
	lineX := ui.NewAnimated(0, inkSpring)
	lineW := ui.NewAnimated(0, inkSpring)
	scrollState := ui.NewScrollState()

	disabledAt := func(i int) bool { return i >= 0 && i < len(cfg.disabled) && cfg.disabled[i] }
	nextEnabled := func(from, dir int) int {
		n := len(items)
		for k := 1; k <= n; k++ {
			i := (from + dir*k + n*2) % n
			if !disabledAt(i) {
				return i
			}
		}
		return from
	}

	root := ui.Column().Style(s.AlignSelf(s.Stretch))
	root.Children(func() {
		header := ui.Column().Style(
			s.AlignSelf(s.Stretch),
			s.Position(s.Relative),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(tok.Border),
		)
		header.Children(func() {
			// 页签行：横向排布、可横向滚动（overflow-x: scroll）。
			row := ui.ScrollView().Style(
				s.Direction(s.Horizontal),
				s.Overflow(s.ScrollX),
				s.Align(s.Center),
				s.AlignSelf(s.Stretch),
			).TrackScroll(scrollState).Role(ui.RoleTabList)
			tabs := make([]ui.Element, len(items))
			row.Children(func() {
				for i, label := range items {
					idx := i
					disabled := disabledAt(idx)
					tab := ui.ButtonBase().Style(
						s.Position(s.Relative),
						s.Padding(padTop, padX, padBot, padX),
						s.Background(s.Transparent),
						s.Shrink(0),
						s.Align(s.Center),
						s.Justify(s.Center),
					)
					tab.Children(func() {
						ui.Text(label).Style(
							s.Dynamic(func() s.Attr {
								if selected.Get() == idx {
									return s.TextColor(tok.Primary)
								}
								return s.TextColor(tok.Text)
							}),
							s.FontSize(font17),
							s.LineHeight(25.0/17.0),
							s.SingleLine(true),
						)
					})
					tab.Role(ui.RoleTab).Label(label).AccessSelected(func() bool {
						return selected.Get() == idx
					})
					if disabled {
						tab.Disabled(true).DimDisabled(false)
						tab.Style(s.Opacity(0.5))
					} else {
						tab.OnClick(func() {
							if selected.Get() == idx {
								return
							}
							selected.Set(idx)
							if cfg.onChange != nil {
								cfg.onChange(idx)
							}
						})
						// 键盘左右方向键切换页签（跳过禁用项，与 antd-mobile 一致）。
						// 起点是当前焦点所在的页签 idx（Tab 可把焦点放到非选中项），
						// 而不是 selected：与 JumboTabs 的审计修复保持一致。
						tab.OnKey(func(k ui.KeyEvent) bool {
							if k.Mods != 0 || len(items) == 0 {
								return false
							}
							var dir int
							switch k.Key {
							case ui.KeyLeft:
								dir = -1
							case ui.KeyRight:
								dir = 1
							default:
								return false
							}
							cur := idx
							nxt := nextEnabled(cur, dir)
							if nxt != cur {
								if selected.Peek() != nxt {
									selected.Set(nxt)
									if cfg.onChange != nil {
										cfg.onChange(nxt)
									}
								}
								if nxt < len(tabs) {
									tabs[nxt].Focus()
								}
							}
							return true
						})
					}
					tabs[idx] = tab
				}
			})

			// 两侧滚动渐变遮罩（30px，透明度随滚动弹簧淡入淡出）。
			leftMask := ui.Box().Style(
				s.Position(s.Absolute), s.Left(0), s.Top(0), s.Bottom(0),
				s.Width(dip30),
				ui.LiveOpacity(ui.AnimateTo(func() float32 {
					if scrollState.X() > 0.5 {
						return 1
					}
					return 0
				}, maskSpring)),
			).PassThrough(true)
			leftMask.Draw(func(p *ui.Painter, r ui.Rect) {
				p.FillGradient(r, ui.LinearGradient{
					From: tok.Background, To: tok.Background.Alpha(0), Angle: 90,
				}, 0)
			})
			rightMask := ui.Box().Style(
				s.Position(s.Absolute), s.Right(0), s.Top(0), s.Bottom(0),
				s.Width(dip30),
				ui.LiveOpacity(ui.AnimateTo(func() float32 {
					if scrollState.X() < scrollState.MaxX()-0.5 {
						return 1
					}
					return 0
				}, maskSpring)),
			).PassThrough(true)
			rightMask.Draw(func(p *ui.Painter, r ui.Rect) {
				p.FillGradient(r, ui.LinearGradient{
					From: tok.Background, To: tok.Background.Alpha(0), Angle: 270,
				}, 0)
			})

			// 单个墨条：跨页签滑动（antd-mobile tabs 的 active line 平滑位移）。
			ink := ui.Box().Style(
				s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0),
			).PassThrough(true)
			ink.Draw(func(p *ui.Painter, r ui.Rect) {
				if len(items) == 0 {
					return
				}
				x := r.X + lineX.Peek() - scrollState.X()
				w := lineW.Peek()
				if w <= 0 || x+w < r.X || x > r.X+r.W {
					return
				}
				y := r.Y + r.H - 1 - lineH // 压在 1px 底边之上
				p.Fill(ui.Rect{X: x, Y: y, W: w, H: lineH}, tok.Primary, 1)
			})

			// 测量同步：尺寸 / 选中变化时更新墨条（首次直接到位）并滚动居中。
			inited := false
			ui.Effect(func() {
				_ = selected.Get()
				if len(items) == 0 || len(tabs) != len(items) {
					return
				}
				widths := make([]float32, len(tabs))
				total := float32(0)
				for i := range tabs {
					w := tabs[i].Size().Get().Width
					if w > 0 {
						widths[i] = w
					}
					total += widths[i]
				}
				if total <= 0 {
					return
				}
				idx := clampInt(selected.Get(), 0, len(items)-1)
				start := float32(0)
				for i := 0; i < idx; i++ {
					start += widths[i]
				}
				tx := start + padX
				tw := widths[idx] - 2*padX
				if tw < 0 {
					tw = 0
				}
				if !inited {
					inited = true
					lineX.Jump(tx)
					lineW.Jump(tw)
				} else {
					lineX.Set(tx)
					lineW.Set(tw)
				}
				viewW := row.Size().Get().Width
				if viewW > 0 {
					maxScroll := total - viewW
					if maxScroll < 0 {
						maxScroll = 0
					}
					target := start + widths[idx]/2 - viewW/2
					if target < 0 {
						target = 0
					}
					if target > maxScroll {
						target = maxScroll
					}
					scrollState.ScrollTo(target, 0, inkSpring)
				}
			})
			ui.Effect(func() {
				lineX.Get()
				lineW.Get()
				_ = scrollState.X()
				ink.Repaint()
			})
		})
		if cfg.content != nil && len(items) > 0 {
			panel := ui.Box().Style(s.Width(s.Fill), s.AlignSelf(s.Stretch)).Role(ui.RoleTabPanel)
			if cfg.contentPadding {
				panel.Style(s.Padding(dip12))
			}
			panel.Children(func() {
				ui.Dynamic(func() {
					idx := clampInt(selected.Get(), 0, len(items)-1)
					cfg.content(idx)
				})
			})
		} else if cfg.contentPadding {
			ui.Box().Style(s.Height(sp * 3))
		}
	})
	return root
}

// CapsuleTabsOption 定制胶囊页签。
type CapsuleTabsOption func(*capsuleConfig)

type capsuleConfig struct {
	onChange func(index int)
	disabled []bool
	content  func(index int)
}

// CapsuleTabsOnChange 选中变化回调。
func CapsuleTabsOnChange(fn func(index int)) CapsuleTabsOption {
	return func(c *capsuleConfig) { c.onChange = fn }
}

// CapsuleTabsDisabled 逐项禁用（长度不足时按 false；禁用项样式降透明、
// 不可点击 / 聚焦，方向键切换会跳过）。
func CapsuleTabsDisabled(disabled []bool) CapsuleTabsOption {
	return func(c *capsuleConfig) { c.disabled = disabled }
}

// CapsuleTabsContent 当前胶囊页签的内容面板构建函数；提供后在页签行下方
// 用 Dynamic 切换对应面板（12px 内边距，RoleTabPanel 语义）。
func CapsuleTabsContent(fn func(index int)) CapsuleTabsOption {
	return func(c *capsuleConfig) { c.content = fn }
}

// CapsuleTabs 受控胶囊页签（灰底容器内滚动页签、选中白底圆角块）：
//
//	cur := ui.NewSignal(0)
//	antmobile.CapsuleTabs(cur, []string{"选项一", "选项二"})
func CapsuleTabs(selected *ui.Signal[int], items []string, opts ...CapsuleTabsOption) ui.Element {
	if selected == nil {
		panic("antmobile.CapsuleTabs: selected signal must not be nil")
	}
	cfg := capsuleConfig{}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	scrollState := ui.NewScrollState()
	scrollSpring := ui.Animation{Spring: ui.SpringOptions{Mass: 1, Stiffness: 300, Damping: 26}}
	maskSpring := ui.Animation{Spring: ui.SpringOptions{Mass: 1, Stiffness: 170, Damping: 26}}
	disabledAt := func(i int) bool { return i >= 0 && i < len(cfg.disabled) && cfg.disabled[i] }
	nextEnabled := func(from, dir int) int {
		n := len(items)
		for k := 1; k <= n; k++ {
			i := (from + dir*k + n*2) % n
			if !disabledAt(i) {
				return i
			}
		}
		return from
	}

	root := ui.Column().Style(s.AlignSelf(s.Stretch))
	root.Children(func() {
		header := ui.Box().Style(
			s.AlignSelf(s.Stretch),
			s.Position(s.Relative),
			s.Padding(dip12, dip6),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(tok.Border),
		)
		header.Children(func() {
			list := ui.ScrollView().Style(
				s.Direction(s.Horizontal),
				s.Overflow(s.ScrollX),
				s.Align(s.Center),
				s.AlignSelf(s.Stretch),
			).TrackScroll(scrollState).Role(ui.RoleTabList)
			wraps := make([]ui.Element, len(items))
			btns := make([]ui.Element, len(items))
			list.Children(func() {
				for i, label := range items {
					idx := i
					disabled := disabledAt(idx)
					wrap := ui.Box().Style(
						s.Grow(1), s.Shrink(0),
						s.Padding(0, dip6),
						s.Align(s.Center),
					)
					var btn ui.Element
					wrap.Children(func() {
						btn = ui.ButtonBase().Style(
							s.Padding(dip8, dip20),
							s.Radius(dip20),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.Shrink(0),
							s.Dynamic(func() s.Attr {
								if selected.Get() == idx {
									return s.Background(tok.Primary)
								}
								return s.Background(tok.FillContent)
							}),
						)
						btn.Children(func() {
							ui.Text(label).Style(
								s.FontSize(tok.FontSize7),
								s.SingleLine(true),
								s.Dynamic(func() s.Attr {
									if selected.Get() == idx {
										return s.TextColor(tok.TextLightSolid)
									}
									return s.TextColor(tok.Text)
								}),
							)
						})
						btn.Role(ui.RoleTab).Label(label).AccessSelected(func() bool {
							return selected.Get() == idx
						})
						if disabled {
							btn.Disabled(true).DimDisabled(false)
							btn.Style(s.Opacity(0.5))
						} else {
							btn.OnClick(func() {
								if selected.Get() == idx {
									return
								}
								selected.Set(idx)
								if cfg.onChange != nil {
									cfg.onChange(idx)
								}
							})
							btn.OnKey(func(k ui.KeyEvent) bool {
								if k.Mods != 0 || len(items) == 0 {
									return false
								}
								var dir int
								switch k.Key {
								case ui.KeyLeft:
									dir = -1
								case ui.KeyRight:
									dir = 1
								default:
									return false
								}
								// 从当前焦点项 idx 出发（非 selected），避免 Tab 移到
								// 未选中项后按方向键被拉回 selected 附近。
								cur := idx
								nxt := nextEnabled(cur, dir)
								if nxt != cur {
									if selected.Peek() != nxt {
										selected.Set(nxt)
										if cfg.onChange != nil {
											cfg.onChange(nxt)
										}
									}
									if nxt < len(btns) {
										btns[nxt].Focus()
									}
								}
								return true
							})
						}
					})
					wraps[idx] = wrap
					btns[idx] = btn
				}
			})
			// 滚动边缘渐变（antd-mobile CapsuleTabs 使用 ScrollMask）。
			leftMask := ui.Box().Style(
				s.Position(s.Absolute), s.Left(0), s.Top(0), s.Bottom(0), s.Width(dip30),
				ui.LiveOpacity(ui.AnimateTo(func() float32 {
					if scrollState.X() > 0.5 {
						return 1
					}
					return 0
				}, maskSpring)),
			).PassThrough(true)
			leftMask.Draw(func(p *ui.Painter, r ui.Rect) {
				p.FillGradient(r, ui.LinearGradient{From: tok.Background, To: tok.Background.Alpha(0), Angle: 90}, 0)
			})
			rightMask := ui.Box().Style(
				s.Position(s.Absolute), s.Right(0), s.Top(0), s.Bottom(0), s.Width(dip30),
				ui.LiveOpacity(ui.AnimateTo(func() float32 {
					if scrollState.X() < scrollState.MaxX()-0.5 {
						return 1
					}
					return 0
				}, maskSpring)),
			).PassThrough(true)
			rightMask.Draw(func(p *ui.Painter, r ui.Rect) {
				p.FillGradient(r, ui.LinearGradient{From: tok.Background, To: tok.Background.Alpha(0), Angle: 270}, 0)
			})
			// 选中项滚动到中间（antd-mobile useTabListScroll 动画）。
			ui.Effect(func() {
				idx := clampInt(selected.Get(), 0, len(wraps)-1)
				if len(wraps) == 0 {
					return
				}
				total := float32(0)
				start := float32(0)
				for i := range wraps {
					w := wraps[i].Size().Get().Width
					if i < idx {
						start += w
					}
					total += w
				}
				if total <= 0 {
					return
				}
				viewW := list.Size().Get().Width
				if viewW <= 0 {
					return
				}
				activeW := wraps[idx].Size().Get().Width
				maxScroll := total + 12 - viewW
				if maxScroll < 0 {
					maxScroll = 0
				}
				target := start - 6 + activeW/2 - viewW/2
				if target < 0 {
					target = 0
				}
				if target > maxScroll {
					target = maxScroll
				}
				scrollState.ScrollTo(target, 0, scrollSpring)
			})
		})
		if cfg.content != nil && len(items) > 0 {
			panel := ui.Box().Style(
				s.Width(s.Fill), s.AlignSelf(s.Stretch), s.Padding(dip12),
			).Role(ui.RoleTabPanel)
			panel.Children(func() {
				ui.Dynamic(func() {
					idx := clampInt(selected.Get(), 0, len(items)-1)
					cfg.content(idx)
				})
			})
		}
	})
	return root
}
