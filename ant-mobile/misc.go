package antmobile

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PasscodeInput / JumboTabs / SideBar / Footer
// （antd-mobile v5.43.0 M2–M3，docs/design/16 §6.3 / 6.5 / 6.8）。

// PasscodeOption 定制验证码输入格。
type PasscodeOption func(*passcodeConfig)

type passcodeConfig struct {
	length   int
	password bool
	plain    bool
	disabled bool
	error    bool
	onChange func()
	label    string
}

// PasscodeLength 位数（默认 6）。
func PasscodeLength(n int) PasscodeOption { return func(c *passcodeConfig) { c.length = n } }

// PasscodePassword 密码点显示（antd-mobile 默认即密码点；无独立效果，保留
// 兼容——掩码默认开，明文用 PasscodePlain(true)）。
func PasscodePassword(b bool) PasscodeOption { return func(c *passcodeConfig) { c.password = b } }

// PasscodePlain 明文显示已输入字符（antd-mobile plain；默认 false 显示密码点）。
func PasscodePlain(b bool) PasscodeOption { return func(c *passcodeConfig) { c.plain = b } }

// PasscodeDisabled 禁用。
func PasscodeDisabled(b bool) PasscodeOption { return func(c *passcodeConfig) { c.disabled = b } }

// PasscodeError 校验失败态（antd-mobile error）：红色描边 + 红色光晕，并播放
// antd-mobile 的 3 次 100ms 左右抖动动画（adm-shake-horizontal）。
func PasscodeError(b bool) PasscodeOption { return func(c *passcodeConfig) { c.error = b } }

// PasscodeOnChange 输入变化回调。
func PasscodeOnChange(fn func()) PasscodeOption { return func(c *passcodeConfig) { c.onChange = fn } }

// PasscodeAriaLabel 无障碍朗读名。
func PasscodeAriaLabel(label string) PasscodeOption {
	return func(c *passcodeConfig) { c.label = label }
}

// PasscodeInput 受控验证码输入格（值由字符串信号绑定；基于
// ui.OneTimeCodeInput：点击聚焦、键盘逐格输入、退格 / 方向键 / 粘贴，
// 主色高亮当前格、密码点显示）：
//
//	code := ui.NewSignal("")
//	antmobile.PasscodeInput(code, antmobile.PasscodePassword(true))
func PasscodeInput(code *ui.Signal[string], opts ...PasscodeOption) ui.Element {
	if code == nil {
		panic("antmobile.PasscodeInput: code signal must not be nil")
	}
	cfg := passcodeConfig{length: 6}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	if cfg.length < 1 {
		cfg.length = 6
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	const (
		cellSize = float32(40) // passcode-input.css --cell-size: 40px
		borderW  = float32(1)
	)
	innerW := float32(cfg.length) * cellSize
	focused := ui.NewSignal(false)

	// 错误抖动：antd-mobile adm-shake-horizontal 100ms × 3（位移序列）。
	shake := ui.NewAnimated(0, ui.Animation{})
	if cfg.error {
		shake.Play([]ui.Keyframe{
			{At: 0, Value: 0},
			{At: 10 * time.Millisecond, Value: -4},
			{At: 20 * time.Millisecond, Value: 5},
			{At: 30 * time.Millisecond, Value: -1},
			{At: 40 * time.Millisecond, Value: 8},
			{At: 50 * time.Millisecond, Value: 0},
			{At: 60 * time.Millisecond, Value: -8},
			{At: 70 * time.Millisecond, Value: 1},
			{At: 80 * time.Millisecond, Value: -5},
			{At: 90 * time.Millisecond, Value: 4},
			{At: 100 * time.Millisecond, Value: 0},
		}, ui.KeyframeOptions{Repeat: 2})
	}

	// 外框：1px 描边、圆角 8、overflow hidden；聚焦 / 错误切换描边与 2px 光晕。
	outer := ui.Row().Style(
		s.AlignSelf(s.Start),
		s.Shrink(0),
		s.Width(innerW+2*borderW),
		s.Height(cellSize+2*borderW),
		s.BorderWidth(borderW),
		s.BorderColor(tok.Border),
		s.Radius(tok.RadiusM),
		s.Overflow(s.Clip),
		s.Background(tok.Background),
		ui.LivePose(ui.AnimatedPose{X: shake}),
		s.Dynamic(func() s.Attr {
			switch {
			case cfg.error:
				return s.Of(s.BorderColor(tok.Danger), s.Shadow(s.BoxShadow{Blur: 2, Color: tok.Danger}))
			case focused.Get():
				return s.Of(s.BorderColor(tok.Primary), s.Shadow(s.BoxShadow{Blur: 2, Color: tok.Primary}))
			}
			return s.Of(s.BorderColor(tok.Border), s.Shadow(s.BoxShadow{}))
		}),
	)
	if cfg.disabled {
		outer.Style(s.Opacity(0.4))
	}
	outer.Children(func() {
		el := ui.OneTimeCodeInput(code).Length(cfg.length)
		// 掩码显示：默认即密码点；仅 PasscodePlain(true) 请求明文时关闭
		// （PasscodePassword(b) 与默认行为重叠，b=false 不覆盖 Plain 请求）。
		if !cfg.plain {
			el.Masked(true)
		}
		el.Style(
			s.Gap(0),
			s.Radius(0),
			s.Padding(0),
			s.Width(innerW),
			s.Height(cellSize),
			s.FontSize(tok.FontSize10),
			s.BorderColor(s.Transparent),
		)
		if cfg.disabled {
			el.Disabled(true).DimDisabled(false)
		}
		if cfg.label != "" {
			el.Label(cfg.label)
		}
		if cfg.onChange != nil {
			el.OnChange(cfg.onChange)
		}
		el.OnFocus(func(in bool) { focused.Set(in) })
	})
	// 格间 1px 竖线（覆盖在 OTP 格之上）。
	outer.DrawOver(func(p *ui.Painter, r ui.Rect) {
		for i := 1; i < cfg.length; i++ {
			// 每格 box-sizing: border-box，格间分隔线在格内右缘（40px 格边界前一像素）。
			x := r.X + borderW + float32(i)*cellSize - 1
			p.Fill(ui.Rect{X: x, Y: r.Y + borderW, W: 1, H: cellSize}, tok.Border, 0)
		}
	})
	// 聚焦光标：当前待输入格居中 2×1.1em 竖条，1s linear 闪烁（60% 亮，
	// 80% 淡出，其余熄灭；减弱动态时静态显示）。
	outer.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !focused.Peek() || cfg.disabled {
			return
		}
		n := len([]rune(code.Peek()))
		if n >= cfg.length {
			return
		}
		alpha := float32(1)
		if !p.ReduceMotion() {
			phase := float32(p.Now().UnixMilli()%1000) / 1000
			switch {
			case phase < 0.6:
				alpha = 1
			case phase < 0.8:
				alpha = 1 - (phase-0.6)/0.2
			default:
				alpha = 0
			}
			p.RepaintAfter(16 * time.Millisecond)
		}
		if alpha <= 0 {
			return
		}
		cx := r.X + borderW + (float32(n)+0.5)*cellSize
		h := tok.FontSize10 * 1.1
		cy := r.Y + r.H/2
		p.Fill(ui.Rect{X: cx - 1, Y: cy - h/2, W: 2, H: h}, tok.Primary.Alpha(alpha), 1)
	})
	return outer
}

// JumboTabsOption 定制大号页签。
type JumboTabsOption func(*jumboConfig)

type jumboConfig struct {
	onChange func(index int)
	disabled []bool
	content  func(index int)
}

// JumboTabsOnChange 选中变化回调。
func JumboTabsOnChange(fn func(index int)) JumboTabsOption {
	return func(c *jumboConfig) { c.onChange = fn }
}

// JumboTabsDisabled 逐项禁用（长度不足时按 false）；禁用项降透明、不可
// 点击 / 聚焦，方向键切换会跳过。
func JumboTabsDisabled(disabled []bool) JumboTabsOption {
	return func(c *jumboConfig) { c.disabled = disabled }
}

// JumboTabsContent 当前大号页签的内容面板构建函数；提供后在页签行下方用
// Dynamic 切换对应面板（12px 内边距，RoleTabPanel 语义）。
func JumboTabsContent(fn func(index int)) JumboTabsOption {
	return func(c *jumboConfig) { c.content = fn }
}

// JumboTab 一个大号页签（标题 + 描述）。
type JumboTab struct {
	Title       string
	Description string
}

// JumboTabs 受控大号页签（选中索引由信号绑定）：
//
//	cur := ui.NewSignal(0)
//	antmobile.JumboTabs(cur, []antmobile.JumboTab{
//	    {Title: "月付", Description: "每月自动续费"},
//	})
func JumboTabs(selected *ui.Signal[int], items []JumboTab, opts ...JumboTabsOption) ui.Element {
	if selected == nil {
		panic("antmobile.JumboTabs: selected signal must not be nil")
	}
	cfg := jumboConfig{}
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
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(tok.Border),
		)
		header.Children(func() {
			list := ui.ScrollView().Style(
				s.Direction(s.Horizontal),
				s.Overflow(s.ScrollX),
				s.Padding(0, dip8),
				s.Align(s.Center),
				s.AlignSelf(s.Stretch),
			).TrackScroll(scrollState).Role(ui.RoleTabList)
			wraps := make([]ui.Element, len(items))
			btns := make([]ui.Element, len(items))
			list.Children(func() {
				for i := range items {
					idx := i
					item := items[i]
					disabled := disabledAt(idx)
					wrap := ui.Box().Style(
						s.Grow(1), s.Shrink(0),
						s.Padding(0, dip4),
						s.Align(s.Center),
					)
					var btn ui.Element
					wrap.Children(func() {
						btn = ui.ButtonBase().Style(
							s.Direction(s.Vertical),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.Padding(dip12, 0),
							s.Shrink(0),
						)
						btn.Children(func() {
							ui.Text(item.Title).Style(
								s.FontSize(tok.FontSize9),
								s.LineHeight(24.0/17.0),
								s.Padding(0, dip4),
								s.SingleLine(true),
								s.Dynamic(func() s.Attr {
									if selected.Get() == idx {
										return s.TextColor(tok.Primary)
									}
									return s.TextColor(tok.Text)
								}),
							)
							if item.Description != "" {
								descBox := ui.Box().Style(
									s.Padding(0, dip8),
									s.Radius(dip10),
									s.AlignSelf(s.Center),
									s.Dynamic(func() s.Attr {
										if selected.Get() == idx {
											return s.Background(tok.Primary)
										}
										return s.Background(tok.FillContent)
									}),
								)
								descBox.Children(func() {
									ui.Text(item.Description).Style(
										s.FontSize(tok.FontSizeMain),
										s.LineHeight(1.5),
										s.SingleLine(true),
										s.Dynamic(func() s.Attr {
											if selected.Get() == idx {
												return s.TextColor(tok.TextLightSolid)
											}
											return s.TextColor(tok.Weak)
										}),
									)
								})
							}
						})
						btn.Role(ui.RoleTab).Label(item.Title).AccessSelected(func() bool {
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
								cur := clampInt(selected.Peek(), 0, len(items)-1)
								nxt := nextEnabled(cur, dir)
								if nxt != cur {
									selected.Set(nxt)
									if cfg.onChange != nil {
										cfg.onChange(nxt)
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
			ui.Effect(func() {
				if len(wraps) == 0 {
					return
				}
				idx := clampInt(selected.Get(), 0, len(wraps)-1)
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
				maxScroll := total + 16 - viewW
				if maxScroll < 0 {
					maxScroll = 0
				}
				target := start + activeW/2 - viewW/2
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

// SideBarOption 定制侧栏。
type SideBarOption func(*sidebarConfig)

type sidebarConfig struct {
	onChange func(index int)
	disabled []bool
}

// SideBarOnChange 选中变化回调。
func SideBarOnChange(fn func(index int)) SideBarOption {
	return func(c *sidebarConfig) { c.onChange = fn }
}

// SideBarDisabled 逐项禁用（长度不足时按 false）；禁用项降透明、不可点击
// 或聚焦，不改变当前选中项。
func SideBarDisabled(disabled []bool) SideBarOption {
	return func(c *sidebarConfig) { c.disabled = disabled }
}

// SideBar 受控垂直侧栏（选中索引由信号绑定）：
//
//	cur := ui.NewSignal(0)
//	antmobile.SideBar(cur, []string{"分类一", "分类二"})
func SideBar(selected *ui.Signal[int], items []string, opts ...SideBarOption) ui.Element {
	if selected == nil {
		panic("antmobile.SideBar: selected signal must not be nil")
	}
	cfg := sidebarConfig{}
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
	disabledAt := func(i int) bool { return i >= 0 && i < len(cfg.disabled) && cfg.disabled[i] }

	// side-bar.css：宽 105px、高 100%、FillContent 底、纵向滚动——条目
	// 超出可视高度时可滚动（此前无 ScrollView，条目多时被直接裁切）。
	col := ui.Column().Style(
		s.Width(dip105),
		s.Height(s.Percent(100)),
		s.Background(tok.FillContent),
	)
	col.Children(func() {
		scroll := ui.ScrollView().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
		)
		scroll.Children(func() {
			itemsCol := ui.Column().Style(s.Shrink(0), s.Overflow(s.Clip)).Role(ui.RoleList)
			itemsCol.Children(func() {
				for i, label := range items {
					idx := i
					disabled := disabledAt(idx)
					btn := ui.ButtonBase().Style(
						s.Padding(dip16, dip12),
						s.AlignSelf(s.Stretch),
						s.Shrink(0),
						s.Position(s.Relative),
						s.Align(s.Center),
						s.Justify(s.Start),
					)
					btn.Style(s.Dynamic(func() s.Attr {
						if selected.Get() == idx {
							return s.Background(tok.Background)
						}
						return s.Background(tok.FillContent)
					}))
					btn.Children(func() {
						// 左侧 2px 主色指示条（active 时显示）。
						ui.Dynamic(func() {
							if selected.Get() == idx {
								ui.Box().Style(
									s.Position(s.Absolute), s.Left(0), s.Top(0),
									s.Width(dip2), s.Height(s.Percent(100)),
									s.Background(tok.Primary), s.Radius(dip2),
								)
							}
						})
						ui.Text(label).Style(
							s.Dynamic(func() s.Attr {
								if selected.Get() == idx {
									return s.TextColor(tok.Primary)
								}
								return s.TextColor(tok.Text)
							}),
							s.FontSize(tok.FontSizeMain),
							s.SingleLine(true),
						)
					})
					btn.Role(ui.RoleListItem).Label(label).AccessSelected(func() bool {
						return selected.Get() == idx
					})
					if disabled {
						btn.Disabled(true).DimDisabled(false)
						btn.Style(s.Opacity(0.5))
						continue
					}
					btn.OnClick(func() {
						if selected.Get() == idx {
							return
						}
						selected.Set(idx)
						if cfg.onChange != nil {
							cfg.onChange(idx)
						}
					})
					// 选中项相邻行右侧画 8px 凹陷圆角（side-bar.css corner）：
					// 下一行选中 → 本行右下白角；上一行选中 → 本行右上白角。
					btn.DrawOver(func(p *ui.Painter, r ui.Rect) {
						if selected.Peek() == idx {
							return
						}
						if idx+1 < len(items) && selected.Peek() == idx+1 {
							sideBarCorner(p, r, false, tok.Background)
						}
						if idx > 0 && selected.Peek() == idx-1 {
							sideBarCorner(p, r, true, tok.Background)
						}
					})
				}
			})
		})
		extra := ui.Box().Style(s.Grow(1), s.Shrink(1), s.AlignSelf(s.Stretch))
		extra.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if len(items) > 0 && selected.Peek() == len(items)-1 {
				sideBarCorner(p, r, true, tok.Background)
			}
		})
	})
	return col
}

// sideBarCorner 在行矩形右上 / 右下画 antd SideBar 的 8px 凹角（白底填充）。
// antd corner.js 路径为 30×30 viewBox 的右下角曲线，top 变体旋转 -90°。
func sideBarCorner(p *ui.Painter, r ui.Rect, top bool, color s.Color) {
	const cs = float32(8)
	x0, y0 := r.X+r.W-cs, r.Y+r.H-cs
	if top {
		y0 = r.Y
	}
	pm := func(u, v float32) (float32, float32) {
		return x0 + u*cs/30, y0 + v*cs/30
	}
	var path ui.Path
	if top {
		// 映射 (u,v)→(v,30-u)：M(30,30) C(30,13.43)(16.57,0)(0,0) L(30,0) Z
		ax, ay := pm(30, 30)
		path.MoveTo(ax, ay)
		cx1, cy1 := pm(30, 13.43)
		cx2, cy2 := pm(16.57, 0)
		ex, ey := pm(0, 0)
		path.CubeTo(cx1, cy1, cx2, cy2, ex, ey)
		lx, ly := pm(30, 0)
		path.LineTo(lx, ly)
	} else {
		// 翻转路径：M(0,30) C(16.57,30)(30,16.57)(30,0) L(30,30) Z
		ax, ay := pm(0, 30)
		path.MoveTo(ax, ay)
		cx1, cy1 := pm(16.57, 30)
		cx2, cy2 := pm(30, 16.57)
		ex, ey := pm(30, 0)
		path.CubeTo(cx1, cy1, cx2, cy2, ex, ey)
		lx, ly := pm(30, 30)
		path.LineTo(lx, ly)
	}
	path.Close()
	p.FillPath(&path, color)
}

// FooterOption 定制页脚。
type FooterOption func(*footerConfig)

type footerConfig struct {
	links  []string
	onLink func(index int)
	label  string
}

// FooterLinks 链接文案列表。
func FooterLinks(items []string) FooterOption { return func(c *footerConfig) { c.links = items } }

// FooterOnLink 链接点击回调。
func FooterOnLink(fn func(index int)) FooterOption { return func(c *footerConfig) { c.onLink = fn } }

// FooterLabel 无障碍朗读名。
func FooterLabel(label string) FooterOption { return func(c *footerConfig) { c.label = label } }

// Footer 页脚（链接行 + 版权说明由调用方内容闭包外的 Label 表达）：
//
//	antmobile.Footer(antmobile.FooterLinks([]string{"官网", "隐私政策"}))
func Footer(opts ...FooterOption) ui.Element {
	cfg := footerConfig{}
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
	font13 := tok.FontSizeMain

	// footer.css：纵向居中列、Background 底；链接行 margin 8px 0、
	// 主色文字、竖线 Divider 分隔（高 0.9em ≈ 11.7px、左右 16px）。
	col := ui.Column().Style(
		s.Align(s.Center),
		s.AlignSelf(s.Stretch),
		s.Background(tok.Background),
	)
	col.Children(func() {
		if len(cfg.links) > 0 {
			row := ui.Row().Style(
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Margin(dip8, 0),
			)
			row.Children(func() {
				for i, link := range cfg.links {
					idx := i
					if i > 0 {
						ui.Box().Style(
							s.Width(1),
							s.Height(font13*0.9),
							s.Margin(0, dip16),
							s.Background(tok.Border),
						)
					}
					btn := ui.ButtonBase().Style(
						s.Background(s.Transparent),
						s.Padding(0),
						s.Shrink(0),
					)
					btn.Children(func() {
						ui.Text(link).Style(
							s.TextColor(tok.Primary),
							s.FontSize(font13),
							s.SingleLine(true),
						)
					})
					btn.OnClick(func() {
						if cfg.onLink != nil {
							cfg.onLink(idx)
						}
					})
				}
			})
		}
	})
	if cfg.label != "" {
		col.Label(cfg.label)
	}
	return col
}
