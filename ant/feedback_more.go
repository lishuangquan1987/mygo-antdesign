package ant

import (
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// ---------- Watermark ----------

// Watermark 水印（antd Watermark）：在内容之上平铺半透明文字，且不拦截输入：
//
//	ant.Watermark("内部资料", func() { ant.Paragraph("正文") })
//
// 水印只覆盖内容自身的矩形（antd 同样限制在包裹容器内），不铺满整窗。
// 实现用宿主上的 DrawOver（画在子级之后）并显式按宿主矩形 Clip，而不是窗口级
// ui.Overlay：覆盖层的绘制顺序与「宿主矩形回写」有先后依赖，首帧/无头渲染下
// 容易画不出来（TestWatermarkClipsToHost 曾在 CI 上两帧完全一致）；DrawOver
// 不吃鼠标事件，Clip 保证字块不越出宿主。
func Watermark(text string, content func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	host := ui.Column().Style(style.Width(style.Fill))
	host.Children(content)
	host.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		// antd 6.7.2 Watermark 默认：fontSizeLG=16、gap=[100,100]、rotate=-22°。
		size := t.Space(4)
		// antd 水印默认字色 rgba(0,0,0,0.15)；过低的 8% 在浅色底上几乎看不出。
		col := style.Palette.Text.Alpha(0.15)
		line := p.ShapeText(text, style.FontSize(size), 0)
		stepX := line.Width + t.Space(25) // 文案自然宽 + 默认 gapX 100
		stepY := size + t.Space(25)       // 字号 + 默认 gapY 100
		rotation := float32(-22)          // antd 默认 rotate=-22（向左上倾斜）
		// 显式按宿主矩形裁剪：行末最后一个字块会越出右缘，且 DrawOver 的画笔
		// 在首个绘制调用前尚未同步到宿主的变换/裁剪（Gallery 里曾表现为字块
		// 按上一张卡片的位置继续平铺到卡片之外）；Clip 同时解决这两点。
		p.Clip(r, 0, func() {
			// 以旋转前的矩形格子铺满宿主并向四周多铺一圈（宿主比格子小时也能
			// 看到字形），再围绕每格中心旋转 -22°。Clip 把越出宿主的部分裁掉
			// （TestWatermarkClipsToHost / ClipsInScroll）。奇偶行错开半格，保持
			// 斜向水印的均匀密度。
			for row, cy := 0, r.Y-stepY/2; cy < r.Y+r.H+stepY/2; row, cy = row+1, cy+stepY {
				x0 := r.X - stepX/2
				if row%2 == 1 {
					x0 += stepX / 2
				}
				for cx := x0; cx < r.X+r.W+stepX/2; cx += stepX {
					p.Transform(ui.Rotation(rotation).Around(cx, cy), func() {
						p.Text(line, cx-line.Width/2, cy-line.Height/2, col)
					})
				}
			}
		})
	})
	return host
}

// ---------- Mentions ----------

// Mentions 提及输入（antd Mentions）：键入「@」后弹出候选，选中后插入，
// 值由调用方持有的 *ui.Signal[string] 控制（与 TextInput 一致）：
//
//	reply := ui.NewSignal("")
//	ant.Mentions(reply, []string{"张三", "李四"})
//
// 共享选项的生效范围同 TextInput（Loading / OnClick 不生效）。
func Mentions(value *ui.Signal[string], options []string, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)

	host := ui.Column().Style(style.Width(style.Fill))
	open := ui.NewSignal(false)
	matches := ui.NewSignalFunc([]string(nil), nil)
	activeIdx := ui.NewSignal(0)
	var field ui.Element
	var inner ui.Element
	host.Children(func() {
		ph := loc().MentionPlaceholder
		if cfg.ph != "" {
			ph = cfg.ph
		}
		// 共享选项原样转发给底层 TextInput（Size / Disabled / AriaLabel /
		// Invalid / AllowClear / OnChange 等），只把占位默认值放在最前面。
		all := make([]ControlOption, 0, len(opts)+1)
		all = append(all, Placeholder(ph))
		// 捕获真正持有焦点的内层 TextField：Expanded / ActiveDescendant 必须挂在
		// 它身上（外层 inputFrame 只是不可聚焦的描边容器），否则读屏读不到。
		all = append(all, captureTextInput(&inner))
		all = append(all, opts...)
		field = TextInput(value, all...)
	})
	activeCandidate := func() string {
		ms := matches.Peek()
		idx := activeIdx.Peek()
		if idx < 0 || idx >= len(ms) {
			return ""
		}
		return ms[idx]
	}
	insertCandidate := func(m string) {
		cur := value.Peek()
		_, at := mentionFragment(cur)
		if at < 0 {
			open.Set(false)
			return
		}
		next := cur[:at] + "@" + m + " "
		if next == cur {
			return
		}
		value.Set(next)
		open.Set(false)
		if cfg.onChg != nil {
			cfg.onChg()
		}
	}
	// 值变化 → 重新计算最后一个「@」后的候选，并同步开合状态（Watch 的 apply
	// 可以写信号；弹出面板里的列表用 ui.For 跟随 matches 信号）。
	ui.Watch(value.Get, func(v, _ string) {
		frag, at := mentionFragment(v)
		var m []string
		if at >= 0 {
			for _, o := range options {
				if strings.HasPrefix(o, frag) {
					m = append(m, o)
				}
			}
		}
		matches.Set(m)
		activeIdx.Set(0)
		open.Set(len(m) > 0)
	})
	// 键盘操作与 antd Mentions 一致：↑/↓ 移动高亮、Enter 插入当前候选、
	// Esc 收起。输入框自身持有焦点，按键先冒泡到外层控件，再交给这里。
	inner.Expanded(open)
	field.OnKey(func(k ui.KeyEvent) bool {
		if cfg.disabled || k.Mods != 0 {
			return false
		}
		if !open.Peek() {
			if k.Key == ui.KeyDown && len(matches.Peek()) > 0 {
				open.Set(true)
				return true
			}
			return false
		}
		n := len(matches.Peek())
		switch k.Key {
		case ui.KeyDown:
			if n > 0 {
				activeIdx.Set((activeIdx.Peek() + 1) % n)
			}
			return true
		case ui.KeyUp:
			if n > 0 {
				activeIdx.Set((activeIdx.Peek() - 1 + n) % n)
			}
			return true
		case ui.KeyEnter:
			if m := activeCandidate(); m != "" {
				insertCandidate(m)
				return true
			}
		case ui.KeyEscape:
			open.Set(false)
			return true
		}
		return false
	})

	// optionEls 记录当前候选对应的 option 节点，供 ActiveDescendant（ARIA
	// aria-activedescendant）指向高亮项；键盘焦点始终留在文本输入框上。
	var optionEls []ui.Element
	ui.PopoverBase(field, open, func(panel ui.Element) {
		internal.PopupPanel(t, panel)
		panel.Role(ui.RoleListBox)
		box := ui.Column().Style(style.Width(t.Space(40)), style.Gap(t.Space(1)), style.Padding(t.Space(1)))
		box.Children(func() {
			ui.For(matches, func(m string) string { return m }, func(m string) {
				item := ui.ButtonBase().Style(
					style.Width(style.Fill),
					style.Height(internal.ControlHeight(t, cfg.controlSize())),
					style.Padding(0, t.Space(3)),
					style.Justify(style.Start),
					style.Radius(internal.ControlRadius(t, cfg.controlSize())),
					// antd mentions/style/index.js:54-68 的选项：
					// transition background-color 300ms ease；悬停和键盘高亮都走这条颜色过渡。
					ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true}),
					style.Dynamic(func() style.Attr {
						ms := matches.Get()
						idx := activeIdx.Get()
						if idx >= 0 && idx < len(ms) && ms[idx] == m {
							return style.Of(style.Background(SelectionBg(t)))
						}
						return style.Of(style.Hover(style.Background(internal.FillSecondary(t))))
					}),
				)
				item.Role(ui.RoleOption).AccessSelected(func() bool {
					ms := matches.Get()
					idx := activeIdx.Get()
					return idx >= 0 && idx < len(ms) && ms[idx] == m
				})
				item.Children(func() {
					ui.Text(m).Style(style.TextColor(style.Palette.Text), style.FontSize(internal.ControlFont(t, cfg.controlSize())))
				})
				// 把候选节点登记到当前下标；重建（matches 变化）时覆盖同一位置。
				if ms := matches.Peek(); len(ms) > 0 {
					idx := -1
					for i, x := range ms {
						if x == m {
							idx = i
							break
						}
					}
					if idx >= 0 {
						for len(optionEls) <= idx {
							optionEls = append(optionEls, ui.Element{})
						}
						optionEls[idx] = item
						if open.Peek() && activeIdx.Peek() == idx {
							inner.ActiveDescendant(item)
						}
					}
				}
				item.OnClick(func() {
					insertCandidate(m)
				})
			})
		})
	})
	// 高亮移动（↑/↓ 或重算候选重置到 0）时更新 aria-activedescendant。
	ui.Effect(func() {
		ms := matches.Get()
		idx := activeIdx.Get()
		if !open.Get() || idx < 0 || idx >= len(ms) || idx >= len(optionEls) {
			inner.ActiveDescendant(ui.Element{})
			return
		}
		inner.ActiveDescendant(optionEls[idx])
	})
	return host
}

// mentionFragment 返回最后一个「@」之后的片段与其位置（无 @ 时 at = -1）。
func mentionFragment(s string) (frag string, at int) {
	at = strings.LastIndex(s, "@")
	if at < 0 {
		return "", -1
	}
	rest := s[at+1:]
	if strings.ContainsAny(rest, " \t\n") {
		return "", -1
	}
	return rest, at
}

// ---------- Tour ----------

// TourStep 漫游引导的一步。
type TourStep struct {
	Title       string
	Description string
}

// TourOption 定制 Tour。
type TourOption func(*tourConfig)

type tourConfig struct {
	okText   string
	skipText string
	// current 当前步骤下标；未设置时用组件内信号。
	current *ui.Signal[int]
}

// TourFinishText 最后一步「完成」按钮的文字（默认「完成」；antd Tour 的最后
// 一步没有 ok 按钮，故不叫 OkText）。上一步 / 下一步文案走 Locale。
func TourFinishText(s string) TourOption { return func(c *tourConfig) { c.okText = s } }

// TourSkipText 跳过按钮文字（默认「跳过」）。
func TourSkipText(s string) TourOption { return func(c *tourConfig) { c.skipText = s } }

// TourCurrent 当前步骤下标（可写：上一步/下一步会修改它）；不设置时用组件内信号。
func TourCurrent(cur *ui.Signal[int]) TourOption { return func(c *tourConfig) { c.current = cur } }

// tourCloseColorMotion 对齐 antd 6.7.2 tour/style/index.js:65-87：
// `.ant-tour-close` 的 color/background-color 为 200ms（motionDurationMid），
// 未写 timing-function → CSS 默认 ease；尺寸为 closeBtnSize =
// fontSize × lineHeight（默认 14×1.5715≈22），初始 colorIcon、hover
// colorIconHover + colorBgTextHover、active colorBgTextActive。
var tourCloseColorMotion = ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}

// Tour 漫游引导（antd Tour，简化版）：右下角浮动卡片 + 上一步/下一步，
// 高亮锚定目标由应用自行处理；open 为开关，当前步骤下标经 TourCurrent
// 设置（不设置时组件内部自持信号）：
//
//	tourOpen, tourStep := ui.NewSignal(true), ui.NewSignal(0)
//	ant.Tour(tourOpen, []ant.TourStep{{Title: "欢迎", Description: "..."}},
//	    ant.TourCurrent(tourStep))
func Tour(open *ui.Signal[bool], steps []TourStep, opts ...TourOption) ui.Element {
	c := ui.Current()
	cfg := &tourConfig{okText: loc().TourDone, skipText: loc().TourSkip}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	host := ui.Row()
	if len(steps) == 0 {
		return host
	}
	current := cfg.current
	if current == nil {
		current = ui.NewSignal(0)
	}
	clamp := func(v int) int {
		if v < 0 {
			return 0
		}
		if v >= len(steps) {
			return len(steps) - 1
		}
		return v
	}
	ui.Watch(current.Get, func(v, _ int) {
		if cv := clamp(v); cv != v {
			current.Set(cv)
		}
	})

	host.Children(func() {
		// DialogBase 提供真正的模态语义：焦点留在引导内、Tab 不会走到遮罩后
		// 的背景按钮、Esc 关闭、辅助技术只看到引导。此前用非模态 ui.Overlay，
		// 这三点全部缺失（键盘用户会被带到背景控件上）。
		ui.DialogBase(open, func(backdrop, panel ui.Element) {
			backdrop.Style(
				style.Background(internal.Mask()),
				style.Align(style.End),
				style.Justify(style.End),
				style.Padding(t.Space(6)),
			)
			panel.Style(
				style.Width(style.Percent(92)),
				style.MaxWidth(t.Space(130)),
				style.Padding(t.Space(5)),
				style.Radius(internal.ControlRadius(t, Large)),
				style.Background(internal.BgElevated(t)),
				style.BorderWidth(1),
				style.BorderColor(style.Palette.Border),
				style.Shadow(style.BoxShadow{X: 0, Y: t.Space(1.5), Blur: t.Space(5), Spread: 0, Color: internal.PanelShadow(t)}),
				// antd Tour 卡片由 Popover 承载：zoom-big 200ms，scale .8→1 +
				// opacity；入场 EaseOutCirc、退场 EaseInOutCirc。
				ui.Animate(&ui.Transition{Animation: internal.MotionZoomIn(), ExitEase: internal.EaseInOutCirc, Pose: true, Opacity: true}),
				style.Enter(style.Opacity(0), style.Pose(style.Transform{Scale: 0.8})),
				style.Exit(style.Opacity(0), style.Pose(style.Transform{Scale: 0.8})),
			).Role(ui.RoleDialog)
			// 下一步/完成/上一步按钮随步骤切换由 ui.Show 替换。按钮被替换（尤其
			// 「下一步」→「完成」）时浏览器/原生焦点会随旧节点消失；在切换后把焦点
			// 还给当前主按钮，避免键盘用户进入末步后焦点丢到窗口根（antd 的
			// Next/Finish 是同一按钮，焦点自然保留）。
			var prevBtn, nextBtn, finishBtn ui.Element
			focusSoon := func(el *ui.Element) {
				c.Post(func() {
					if el.ID() != 0 {
						el.Focus()
					}
				})
			}
			keyFn := func(k ui.KeyEvent) bool {
				if k.Mods != 0 {
					return false
				}
				switch k.Key {
				case ui.KeyLeft:
					if cur := clamp(current.Peek()); cur > 0 {
						nxt := cur - 1
						current.Set(nxt)
						// 回到首步会移除「上一步」（可能正获焦）；从末步返回会移除
						// 「完成」。相应把焦点还给仍存在的按钮。
						if nxt == 0 {
							focusSoon(&nextBtn)
						} else if cur == len(steps)-1 {
							focusSoon(&prevBtn)
						}
						return true
					}
				case ui.KeyRight:
					if cur := clamp(current.Peek()); cur < len(steps)-1 {
						nxt := cur + 1
						current.Set(nxt)
						if nxt == len(steps)-1 {
							focusSoon(&finishBtn)
						}
						return true
					}
				}
				return false
			}
			backdrop.OnKey(keyFn)
			panel.OnKey(keyFn)
			panel.Children(func() {
				closeSize := t.FontSize * bodyLineHeight
				// antd tour/style/index.js:96-102：header 宽 calc(100%-closeBtnSize)，
				// 关闭按钮不再占 header 流式布局。右侧留 closeBtnSize 相当于该 calc；
				// MinHeight 保持 antd 14×1.5715 的标题行高，避免去掉按钮后 header 矮 1px。
				head := ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.MinHeight(closeSize), style.Padding(0, closeSize, 0, 0))
				head.Children(func() {
					ui.Text(func() string {
						return steps[clamp(current.Get())].Title
					}).Style(style.Grow(1), style.TextColor(style.Palette.Text), style.FontSize(internal.Rem(t, 1.14)), style.FontWeight(600))
				})
				closeBtn := Button("", ButtonText(), ButtonIcon(Close), Size(Small), AriaLabel(loc().Close), OnClick(func() {
					open.Set(false)
				}))
				// antd tour/style/index.js:65-79：close 是 panel 直接子级且
				// position:absolute（top/insetInlineEnd=padding），不参与 header
				// 高度。Top/Right 按 MyGo 的 padding box 语义等于 panel 边框内沿
				// + padding（1+20=21，与旧 flow 位置相同）。
				// ButtonText 默认是 colorText 初始 + colorFillTertiary hover、
				// 200ms easeInOut；Tour 的关闭按钮另有 antd 规则（见
				// tourCloseColorMotion 注释）。后置 Style 覆盖 Button 分层，
				// 保留其 RoleButton、焦点环、键盘激活、点击与图标继承。
				closeBtn.Style(
					style.Position(style.Absolute),
					style.Top(t.Space(5)),
					style.Right(t.Space(5)),
					style.Width(closeSize),
					style.Height(closeSize),
					style.TextColor(internal.TextTertiary(t)),
					style.Hover(style.Background(internal.FillSecondary(t)), style.TextColor(style.Palette.Text)),
					style.Pressed(style.Background(internal.Fill(t)), style.TextColor(style.Palette.Text)),
					ui.Animate(&ui.Transition{Animation: tourCloseColorMotion, Colors: true}),
				)
				ui.Text(func() string {
					return steps[clamp(current.Get())].Description
				}).Style(style.MarginTop(t.Space(2)), style.TextColor(style.Palette.TextMuted), style.FontSize(t.FontSize), style.LineHeight(1.5715))
				// 指示点：当前步为主色，其余为边线色。
				dots := ui.Row().Style(style.MarginTop(t.Space(4)), style.Gap(t.Space(1.5)), style.Align(style.Center))
				dots.Children(func() {
					for i := range steps {
						idx := i
						ui.Box().Style(
							style.Width(t.Space(1.5)),
							style.Height(t.Space(1.5)),
							style.Radius(t.Space(0.75)),
							style.Background(func() style.Color {
								if clamp(current.Get()) == idx {
									return style.Palette.Accent
								}
								return style.Palette.Border
							}),
						)
					}
				})
				row := ui.Row().Style(style.Width(style.Fill), style.MarginTop(t.Space(4)), style.Gap(t.Space(2)), style.Justify(style.End), style.Align(style.Center))
				row.Children(func() {
					count := ui.NewMemo(func() int { return clamp(current.Get()) + 1 })
					ui.Textf("%d / %d", count, len(steps)).
						Style(style.Grow(1), style.TextColor(style.Palette.TextMuted), style.FontSize(internal.FontText(t, 0.86)))
					Button(cfg.skipText, Size(Small)).OnClick(func() {
						open.Set(false)
					})
					ui.Show(func() bool { return clamp(current.Get()) > 0 }, func() {
						prevBtn = Button(loc().TourPrev, Size(Small), OnClick(func() {
							if cur := clamp(current.Peek()); cur > 0 {
								current.Set(cur - 1)
								if cur-1 == 0 {
									focusSoon(&nextBtn)
								}
							}
						}))
					})
					ui.Show(func() bool { return clamp(current.Get()) < len(steps)-1 }, func() {
						nextBtn = Button(loc().TourNext, Primary(), Size(Small), OnClick(func() {
							cur := clamp(current.Peek())
							if cur < len(steps)-1 {
								current.Set(cur + 1)
								if cur+1 == len(steps)-1 {
									focusSoon(&finishBtn)
								}
							}
						}))
					}, func() {
						finishBtn = Button(cfg.okText, Primary(), Size(Small), OnClick(func() {
							open.Set(false)
						}))
					})
				})
			})
		})
	})
	return host
}

// ---------- Notification ----------

// notificationCloseColorMotion 对齐 antd 6.7.2
// notification/style/notification.js:178-200：`.ant-notification-notice-close`
// 的 color/background-color 200ms（motionDurationMid，未写 timing-function
// → CSS 默认 ease）；初始 colorIcon、hover colorIconHover +
// colorBgTextHover（FillSecondary），active colorBgTextActive（Fill）。
var notificationCloseColorMotion = ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}

// NotificationOption 定制 Notification。
type NotificationOption func(*notificationConfig)

type notificationConfig struct {
	typ          Status
	description  string
	duration     time.Duration
	durationSet  bool
	pauseOnHover bool
	showProgress bool
	stack        bool
	stackSet     bool
	threshold    int
	thresholdSet bool
	actionText   string
	actionFn     func()
}

// NotificationType 通知类型（antd notification type）：显示语义色图标，取值
// 同 Alert（StatusSuccess / StatusInfo / StatusWarning / StatusError）。
func NotificationType(typ Status) NotificationOption {
	return func(c *notificationConfig) { c.typ = typ }
}

// NotificationDescription 通知卡片的补充描述（次要文字色，可省略）。
func NotificationDescription(s string) NotificationOption {
	return func(c *notificationConfig) { c.description = s }
}

// NotificationDuration 自动关闭时间（antd notification duration）：未传时
// 默认 4.5s（同 antd DEFAULT_DURATION）；大于 0 时到点自动把 open 写回 false；
// 显式传 0 表示常驻，需手动关闭。和 antd 默认 pauseOnHover 一样，指针悬停时
// 冻结计时，移出后从剩余时长继续；默认 stack 下悬停列表中的任一卡片都会暂停
// 全部启用 pauseOnHover 的计时器，详见 NotificationPauseOnHover。
func NotificationDuration(d time.Duration) NotificationOption {
	return func(c *notificationConfig) { c.duration, c.durationSet = d, true }
}

// NotificationPauseOnHover 是否参与悬停暂停（antd notification pauseOnHover，
// 默认 true）。antd 默认 stack 开启时，任一通知的悬停（含卡片上方 16px 的
// 透明悬停桥）是列表级状态，会暂停其他同样启用本选项的计时器；栈关闭
// （NotificationStack(false)）时，悬停只暂停指针所在的卡片。传 false 的卡
// 无论自身还是其他卡被悬停都照常计时到点。显式常驻 NotificationDuration(0)
// 时无计时可暂停。
func NotificationPauseOnHover(b bool) NotificationOption {
	return func(c *notificationConfig) { c.pauseOnHover = b }
}

// NotificationShowProgress 在卡片底部显示自动关闭倒计时条（antd
// notification showProgress，默认关闭）：仅当 NotificationDuration 为正数
// 时出现（默认 4.5s 或任意 >0 时长），显式常驻 NotificationDuration(0) 或
// 负数不会画。条从全宽的蓝紫渐变随剩余时间按比例收缩；暂停计时（默认悬停）
// 时同步冻结，恢复后续跑，NotificationPauseOnHover(false) 时始终连续走。
func NotificationShowProgress() NotificationOption {
	return func(c *notificationConfig) { c.showProgress = true }
}

// NotificationStack 是否启用通知列表的折叠堆叠（antd notification 的 stack
// 配置，默认开启）。这是整个通知列表共享的配置而不是单卡外观：同一 Context
// 的多个 Notification 应传相同值；多张卡传不同值时，后构建的一张覆盖先前值。
// 默认折叠阈值为 3，可用 NotificationStackThreshold 调整。传 false 时始终按
// 最新在顶线性排列，不缩放、不裁切、不隐藏旧卡，悬停也不改变布局（与 antd
// stack=false 一致）。设置会被当前列表保留直到全部通知卸载：恢复默认需再
// 显式传 NotificationStack(true)，自定义阈值恢复 3 需传 NotificationStackThreshold(3)。
func NotificationStack(b bool) NotificationOption {
	return func(c *notificationConfig) { c.stack, c.stackSet = b, true }
}

// NotificationStackThreshold 设置通知列表开始折叠堆叠的阈值（antd 的
// stack.threshold，默认 3）；超过该条数且未悬停时才折叠。仅在启用堆叠时
// 生效。与 antd 6.7.2 一样，折叠时最多只显示最新 3 条：阈值小于 3 会进一步
// 减少可见/可点击的条数，大于 3 时仍受「最多 3 条」限制（超过阈值的部分
// 悬停仍可展开）。负数按 0 处理；阈值 0 折叠时所有卡隐藏，只能由列表悬停展开。
func NotificationStackThreshold(n int) NotificationOption {
	return func(c *notificationConfig) {
		if n < 0 {
			n = 0
		}
		c.threshold, c.thresholdSet = n, true
	}
}

// NotificationAction 卡片底部的操作按钮（antd notification btn / actions）：
// 点击后先关闭通知（open 写 false），再执行 fn。
func NotificationAction(text string, fn func()) NotificationOption {
	return func(c *notificationConfig) {
		c.actionText = text
		c.actionFn = fn
	}
}

// notifEntry 是一条通知在窗口级堆叠表里的记录。每张卡片只改自己的样式
// 信号；打开 / 关闭时递增窗口的 rev，其他卡片通过 Dynamic 重新读取索引，
// 因此多条同时出现不会叠在同一坐标。
type notifEntry struct {
	open         *ui.Signal[bool]
	height       float32 // 估算卡片高 + 间距（主题单位换算后的 px；实测前/无卡时回退）
	gap          float32 // 与下一条之间的间距
	card         ui.Element
	seq          int
	hover        bool        // 指针正在卡片上；>3 条时悬停任意可见卡展开列表
	timer        *notifTimer // 当前卡片计时器；悬停暂停由注册表统一协调
	pauseOnHover bool        // 本卡 NotificationPauseOnHover 值
	last         notifLayout
}

type notifRegistry struct {
	mu        sync.Mutex
	rev       *ui.Signal[int]
	entries   []*notifEntry
	seen      map[*ui.Signal[bool]]*notifEntry
	refs      int  // 仍挂在本 Context 上的 Notification 元素数（重建新旧交替不归零）
	stack     bool // antd stack 配置，默认 true
	threshold int  // antd stack.threshold，默认 3
	c         *ui.Context
	listHover bool // 上次同步时的列表悬停：stack 开启且任一打开卡片被悬停
	hoverSync bool // 已有一帧末的列表悬停同步待执行
}

var notifRegistries sync.Map // map[*ui.Context]*notifRegistry
var notifRegistryMu sync.Mutex

func notificationRegistry(c *ui.Context) *notifRegistry {
	notifRegistryMu.Lock()
	defer notifRegistryMu.Unlock()
	if v, ok := notifRegistries.Load(c); ok {
		return v.(*notifRegistry)
	}
	r := &notifRegistry{
		rev:       ui.NewSignal(0),
		seen:      map[*ui.Signal[bool]]*notifEntry{},
		stack:     true,
		threshold: notifStackThreshold,
		c:         c,
	}
	notifRegistries.Store(c, r)
	return r
}

// configure 应用列表级 stack 配置：只有显式传了对应选项的 Notification 才
// 覆盖，未传的卡不会把设置恢复默认。返回值表示配置是否变化，供构建方在
// 本轮结束后推进 rev，让所有卡的 Dynamic 样式重算。
func (r *notifRegistry) configure(cfg *notificationConfig) bool {
	if !cfg.stackSet && !cfg.thresholdSet {
		return false
	}
	r.mu.Lock()
	changed := false
	if cfg.stackSet && r.stack != cfg.stack {
		r.stack = cfg.stack
		changed = true
	}
	if cfg.thresholdSet && r.threshold != cfg.threshold {
		r.threshold = cfg.threshold
		changed = true
	}
	r.mu.Unlock()
	if changed {
		r.refreshListHover()
	}
	return changed
}

func (r *notifRegistry) register(open *ui.Signal[bool], height, gap float32) (*notifEntry, bool, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if e, ok := r.seen[open]; ok {
		changed := e.height != height || e.gap != gap
		e.height = height
		e.gap = gap
		e.card = ui.Element{} // 旧卡片节点已随重建卸载，等新卡构建后再登记
		return e, false, changed
	}
	e := &notifEntry{open: open, height: height, gap: gap, seq: len(r.entries)}
	r.entries = append(r.entries, e)
	r.seen[open] = e
	return e, true, true
}

const (
	notifStackThreshold = 3
	// antd notification/style/index.js 的 DEFAULT_COLLAPSED_STACK_VISIBLE_COUNT：
	// 即使把 stack.threshold 调大，折叠中仍只有最新 3 条可见、可点击。
	notifStackVisible = 3
)

// notifLayout 是一条通知在 antd 默认 stack 下的目标排布：Top 是相对窗口
// 顶部的卡片位置，Scale 对齐 rc-notification 的
// `1 - min(index, 2) * 0.06`，ClipTop 表示折叠时旧卡只露出的下半部，
// Hidden 是超过 threshold 的最旧卡（opacity 0、不接收指针）。
type notifLayout struct {
	top    float32
	scale  float32
	clip   bool
	hidden bool
}

// layout 计算 antd 6.7.2 默认 Notification stack 的目标位置。rc-notification
// 2.1.1 用 configList（最旧→最新）反序遍历：最新的在顶部，旧卡向上压在
// 它后面（y = 前一张底 + offset(8px) - 自身高）；不超过 3 条或悬停任一条时
// 为展开排布（最新在上，旧卡按 gap 向下排）。关闭的卡不在 configList 内。
func (r *notifRegistry) layout(entry *notifEntry) notifLayout {
	active := make([]*notifEntry, 0, len(r.entries))
	hovering := false
	r.mu.Lock()
	if !entry.open.Peek() {
		// 退场中的卡已从 antd configList 移除，但 CSS Motion 会保持它最后
		// 的视觉状态（位置/缩放/裁切/隐藏）再淡出；不能因 open=false 回退
		// 到可见默认排布，否则被 stack 隐藏的旧卡会在退场时突然露出来。
		last := entry.last
		r.mu.Unlock()
		return last
	}
	for _, e := range r.entries {
		if !e.open.Peek() {
			continue
		}
		active = append(active, e)
		hovering = hovering || e.hover
	}
	collapsed := r.stack && len(active) > r.threshold && !hovering
	out := notifLayout{scale: 1}
	cursor := float32(0)
	prevBottom := float32(0)
	for i := len(active) - 1; i >= 0; i-- {
		e := active[i]
		// index 0 是最新（最靠近窗口顶部）；CSS 只对前两张应用 .94/.88 缩放。
		index := len(active) - 1 - i
		h := e.height - e.gap
		// 以卡片实测高度为准（支持折行/混合语言/操作区）；Size().Get() 在
		// Dynamic 样式中建立依赖，卡片高度变化时后续卡片会自动重排。
		if e.card.ID() != 0 {
			if measured := e.card.Size().Get().Height; measured > 0 {
				h = measured
			}
		}
		var y float32
		if collapsed {
			// offset 是 antd 默认的 8px；随主题换算等于列表 gap 的一半。
			if index > 0 {
				y = prevBottom + e.gap/2 - h
			}
			prevBottom = y + h
			if index >= r.threshold && e == entry {
				out.hidden = true
			}
			// antd 的 noticeBeyondStackVisibleCountCls（nth-last-child）在
			// threshold > 3 时仍隐藏最新三条之外的旧卡。
			if index >= notifStackVisible && e == entry {
				out.hidden = true
			}
			if e == entry {
				out.top = y
				scaled := index
				if scaled > 2 {
					scaled = 2
				}
				out.scale = 1 - float32(scaled)*0.06
				out.clip = index > 0
			}
		} else {
			y = cursor
			cursor += h + e.gap
			if e == entry {
				out.top = y
			}
		}
	}
	entry.last = out
	r.mu.Unlock()
	return out
}

// pointerEnabled 与 collapsed stack 下 `.rc-notification-stack:not(...expanded)
// .notice:not(.stack-in-threshold) { pointer-events:none }` 一致：只有最新
// 三条可见（折叠时旧卡上半部由 ClipInset 自行吞掉命中）。
func (r *notifRegistry) pointerEnabled(entry *notifEntry) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	active := 0
	hovering := false
	newerThan := 0
	for _, e := range r.entries {
		if !e.open.Peek() {
			continue
		}
		active++
		hovering = hovering || e.hover
		if e.seq > entry.seq {
			newerThan++
		}
	}
	if !r.stack || active <= r.threshold || hovering {
		return true
	}
	limit := r.threshold
	if limit > notifStackVisible {
		limit = notifStackVisible
	}
	return newerThan < limit
}

// anyHoverLocked 报告是否有打开的通知正被悬停。调用方持有 r.mu。
func (r *notifRegistry) anyHoverLocked() bool {
	for _, e := range r.entries {
		if e.open.Peek() && e.hover {
			return true
		}
	}
	return false
}

func (r *notifRegistry) hoverTimersLocked() []*notifTimer {
	var timers []*notifTimer
	for _, e := range r.entries {
		if e.timer != nil && e.pauseOnHover && e.open.Peek() {
			timers = append(timers, e.timer)
		}
	}
	return timers
}

// refreshListHover 对齐 rc-notification NotificationList 的 listHovering：
// stack 开启时悬停任意通知（或其悬停桥）是整张列表的悬停，而非只暂停当前
// 卡片——rc-notification 把 listHovering 作为 forcedHovering 传给每个
// Notification，只有 pauseOnHover=true 的计时器会暂停。stack=false 时
// 各卡只由自己的悬停控制。
//
// 暂停立即生效；续跑则 Post 到下一帧再确认。MyGo 的 moveHover 会先对旧
// 祖先发 false、再对新祖先发 true；若在 false 时立刻续跑，从一张卡移到另
// 一张卡会短暂重启全部计时器。rc 的 listHovering 是列表容器的连续状态，
// 没有这一瞬间；延后一拍若发现列表仍悬停（或又进入另一张卡）就不续跑。
func (r *notifRegistry) refreshListHover() {
	r.mu.Lock()
	active := r.stack && r.anyHoverLocked()
	if active == r.listHover {
		r.mu.Unlock()
		return
	}
	r.listHover = active
	if active {
		timers := r.hoverTimersLocked()
		r.mu.Unlock()
		for _, t := range timers {
			t.pause()
		}
		return
	}
	// 若已有一拍后的确认在排队，由它读取最终状态；不要重复领取同一批计时器。
	if r.hoverSync {
		r.mu.Unlock()
		return
	}
	r.hoverSync = true
	c := r.c
	r.mu.Unlock()
	c.Post(func() {
		r.mu.Lock()
		r.hoverSync = false
		if r.listHover {
			r.mu.Unlock()
			return
		}
		timers := r.hoverTimersLocked()
		r.mu.Unlock()
		for _, t := range timers {
			t.resume()
		}
	})
}

// setTimer 登记一次 Notification 构建所创建的计时器。fresh 表示这是一条
// 新打开的通知：若此时列表已经被指针悬停，它也应像 rc 的 forcedHovering
// effect 一样从第一帧起暂停。既有元素重建/动作重试的新一轮计时不在这里
// 强制暂停——rc 的悬停 effect 依赖未变，不会把刚 rewind 的 walking 再停住。
func (r *notifRegistry) setTimer(entry *notifEntry, timer *notifTimer, pauseOnHover, fresh bool) {
	r.mu.Lock()
	entry.timer = timer
	entry.pauseOnHover = pauseOnHover
	pause := timer != nil && pauseOnHover && fresh && r.listHover
	r.mu.Unlock()
	if pause {
		timer.pause()
	}
}

// setHover 记录指针是否在卡片上并通知所有卡片的 Dynamic 样式重算。
func (r *notifRegistry) setHover(entry *notifEntry, in bool) {
	r.mu.Lock()
	if entry.hover == in {
		r.mu.Unlock()
		return
	}
	entry.hover = in
	stack := r.stack
	timer, pauseOnHover := entry.timer, entry.pauseOnHover
	r.mu.Unlock()
	if stack {
		r.refreshListHover()
	} else if timer != nil && pauseOnHover {
		if in {
			timer.pause()
		} else {
			timer.resume()
		}
	}
	r.rev.Set(r.rev.Peek() + 1)
}

// setCard 登记当前构建出的卡片节点（供 top 读取实测高度；不在 r.mu 内访问
// 节点，避免在样式求值中重入锁）。
func (r *notifRegistry) setCard(entry *notifEntry, card ui.Element) {
	r.mu.Lock()
	if entry.card.ID() != card.ID() {
		entry.card = card
	}
	r.mu.Unlock()
}

// retain/release 管理 Context 级堆叠表的生命周期：每个 Notification 元素
// 构建时 retain，元素卸载时 release；全部卸载后从 notifRegistries 删除并清空
// entries/seen，避免长期进程里按 *ui.Context 无限累积（旧实现永不移除）。
func (r *notifRegistry) retain() {
	notifRegistryMu.Lock()
	r.refs++
	notifRegistryMu.Unlock()
}

func (r *notifRegistry) release(c *ui.Context) {
	notifRegistryMu.Lock()
	r.refs--
	remove := r.refs <= 0
	if remove {
		notifRegistries.Delete(c)
	}
	notifRegistryMu.Unlock()
	if remove {
		r.mu.Lock()
		r.entries = nil
		r.seen = map[*ui.Signal[bool]]*notifEntry{}
		r.listHover = false
		r.hoverSync = false
		r.mu.Unlock()
	}
}

// notifLineCount 估算 384px 宽卡片里标题 / 描述折成几行：CJK 按字数，西文按
// 字宽折算。只用于垂直堆叠的占位估计，不参与排版本身。
func notifLineCount(s string, perLine int) int {
	if s == "" {
		return 0
	}
	n := utf8.RuneCountInString(s)
	if n <= perLine {
		return 1
	}
	return (n + perLine - 1) / perLine
}

// notifTimer 是 notification 的自动关闭计时器，对应 rc-notification 的
// useNoticeTimer：已用时间跨悬停累计，不因移入移出重置。reset 用于每轮重开
// 计满 duration；pause 扣掉已经走过的时间，resume 只安排剩余时间。
type notifTimer struct {
	c         *ui.Context
	duration  time.Duration
	remaining time.Duration
	started   time.Time
	running   bool
	paused    bool
	cancel    func()
	onDone    func()
	wake      func() // 倒计时条的重绘入口；resume 后唤起一帧，Draw 才会继续要帧
}

func (n *notifTimer) start() {
	if n.running || n.paused || n.remaining <= 0 {
		return
	}
	n.started = n.c.Now()
	n.running = true
	if n.wake != nil {
		n.wake()
	}
	n.cancel = n.c.After(n.remaining, func() {
		n.cancel = nil
		n.running = false
		n.paused = false
		n.remaining = 0
		n.onDone()
	})
}

func (n *notifTimer) stop() {
	if n.cancel != nil {
		n.cancel()
		n.cancel = nil
	}
	n.running = false
	n.paused = false
}

// reset 开始完整的一轮（打开、重开或操作按钮重启计时）。
func (n *notifTimer) reset() {
	n.stop()
	n.remaining = n.duration
	n.start()
}

// pause 冻结计时并保留剩余时间。stop 会清 paused，所以随后再置上。
func (n *notifTimer) pause() {
	if !n.running {
		return
	}
	elapsed := n.c.Now().Sub(n.started)
	if elapsed >= n.remaining {
		n.remaining = 0
	} else {
		n.remaining -= elapsed
	}
	n.stop()
	n.paused = true
}

func (n *notifTimer) resume() {
	if !n.paused {
		return
	}
	n.paused = false
	if n.remaining <= 0 {
		n.onDone()
		return
	}
	n.start()
}

// fraction 是仍剩余的比例 0–1，供 showProgress 的倒计时条逐帧读取。
// running 时 remaining 保存的是本轮起点剩余量，须减去 started 至今的时间；
// pause 已把已用时间扣回 remaining 并置 running=false，故直接返回它。
func (n *notifTimer) fraction() float32 {
	if n.duration <= 0 {
		return 0
	}
	rem := n.remaining
	if n.running {
		rem -= n.c.Now().Sub(n.started)
	}
	if rem <= 0 {
		return 0
	}
	if rem > n.duration {
		rem = n.duration
	}
	return float32(rem) / float32(n.duration)
}

// notificationCountdown 画 antd notification-notice-progress：绝对定位在
// 卡片底部，左右各让出 borderRadiusLG(8)、高 notificationProgressHeight(2)，
// 两端圆角；底轨 colorFillQuaternary 近似 antd 的 rgba(0,0,0,.04)，填充为
// progressBg = linear-gradient(90deg, colorPrimaryBorderHover, colorPrimary)
// 在本库取 HoverColor→Accent。剩余比例来自 notifTimer，按原生 progress 的
// 收缩方向从左铺满、右缘随剩余量退回；计时运行时由 Draw 请求下一帧
// （paused、常驻、ReduceMotion 下仍按真实时间显示，不额外动画插值）。
func notificationCountdown(t *ui.Theme, timer *notifTimer) ui.Element {
	radius := internal.ControlRadius(t, Large)
	bar := ui.Box().Style(
		style.Position(style.Absolute),
		style.Left(radius),
		style.Right(radius),
		style.Bottom(0),
		style.Height(t.Space(0.5)),
		style.Radius(radius),
	)
	stops := []ui.GradientStop{
		{Color: HoverColor(t, t.Accent), At: 0},
		{Color: t.Accent, At: 1},
	}
	bar.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		p.Fill(r, internal.FillQuaternary(t), radius)
		if timer.running {
			p.AnimationFrame()
		}
		frac := timer.fraction()
		if frac <= 0 {
			return
		}
		p.FillGradient(ui.Rect{X: r.X, Y: r.Y, W: r.W * frac, H: r.H},
			ui.LinearGradient{Angle: 90, Stops: stops}, radius)
	})
	timer.wake = bar.Repaint
	return bar
}

// Notification 通知卡片（antd Notification）：右上角卡片，带标题与关闭按钮，
// 由 *ui.Signal[bool] 控制显示；与顶部自动消失的轻提示 ant.Notify 的区别是
// 位置、卡片形态与是否受控。补充说明用 NotificationDescription，自动关闭用
// NotificationDuration（默认常驻），底部操作按钮用 NotificationAction：
// 不支持 key 就地更新（需要请用 Notify）：
//
//	showNotice := ui.NewSignal(true)
//	ant.Notification(showNotice, "部署完成",
//	    ant.NotificationDescription("v0.3.0 已上线"))
//
// 默认 4.5s 后自动关闭；需常驻请传 NotificationDuration(0)。
func Notification(open *ui.Signal[bool], title string, opts ...NotificationOption) ui.Element {
	c := ui.Current()
	cfg := &notificationConfig{pauseOnHover: true}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	if !cfg.durationSet {
		cfg.duration = 4500 * time.Millisecond // antd DEFAULT_DURATION
	}
	host := ui.Row()
	// 高度估算：上下 padding 20 + 标题行高 + 描述 / 操作区 + 16px 间距。
	// 只用于把后续通知向下推，视觉高度仍由卡片内容自身决定。
	lineH := t.Space(5.5)
	cardH := 2*t.Space(5) + float32(notifLineCount(title, 16))*lineH
	if cfg.description != "" {
		cardH += t.Space(1) + float32(notifLineCount(cfg.description, 19))*lineH
	}
	if cfg.actionText != "" {
		cardH += t.Space(2) + t.Space(8)
	}
	reg := notificationRegistry(c)
	stackChanged := reg.configure(cfg)
	entry, fresh, changed := reg.register(open, cardH+t.Space(4), t.Space(4))
	// 按元素生命周期引用计数：全部 Notification 卸载后删除本 Context 的
	// 堆叠表（含 entries/seen），避免按 *ui.Context 永久累积。
	reg.retain()
	ui.OnCleanup(func() { reg.release(c) })
	if !fresh || changed || stackChanged {
		// 重建/文案变化会改变卡片节点或估算高度：通知其他卡片的 Dynamic 样式
		// 重新求值（实测高度在布局后也会通过 Size reader 自动触发）。Post 到
		// 构建结束之后，避免在构建中同步改信号。
		c.Post(func() { reg.rev.Set(reg.rev.Peek() + 1) })
	}
	// Watch 必须在每次构建时注册：通知所在子树被 ui.Dynamic 重建后，旧分支的
	// Watch 会随清理失效；若只在首次登记时注册，重建后的卡片再收起就不会推进
	// rev，后续通知不再上移（会与已关闭的卡片留下空位 / 重叠）。重复构建由
	// 作用域自动清理旧 Watch，不会累积。
	ui.Watch(open.Get, func(on, _ bool) {
		_ = on
		reg.rev.Set(reg.rev.Peek() + 1)
		reg.refreshListHover()
	})
	// 自动关闭计时不挂在 Show 的分支清理上：事件处理器会合并同一批信号
	// 写入，动作回调把 open 立刻写回 true 时，Show 看不到中间的 false，
	// 旧分支不会卸载，旧计时也就不会取消。用版本号显式重开一轮计时。
	timerRev := ui.NewSignal(0)
	var timer *notifTimer
	if cfg.duration > 0 {
		timer = &notifTimer{c: c, duration: cfg.duration, remaining: cfg.duration}
		timer.onDone = func() { open.Set(false) }
		ui.OnCleanup(timer.stop)
		ui.Watch(func() int {
			if !open.Get() {
				return 0
			}
			return timerRev.Get() + 1
		}, func(generation, _ int) {
			if generation == 0 {
				timer.stop()
				return
			}
			timer.reset()
		})
	}
	// 即使本轮没有计时器也要登记，清除重建前可能残留的旧 timer / 选项。
	reg.setTimer(entry, timer, cfg.pauseOnHover, fresh)
	host.Children(func() {
		// antd Notification 的 notice 由 rc-notification 以 CSS Motion 保留至
		// 退场结束；ui.Show 不支持 Exit，所以用单行 For（s.Exit 存在）让卡片
		// 退场期间留在 ghost 层，结束后再卸载。
		ui.For(func() []bool {
			if open.Get() {
				return []bool{true}
			}
			return nil
		}, func(v bool) bool { return v }, func(bool) {
			ui.Overlay(func() {
				// antd Notification：宽 384、内边距 16px 24px、圆角 8、二级阴影；
				// 标题 14px/600、描述 14px colorTextDescription、22px outlined 语义色图标、
				// 关闭图标 colorTextTertiary（右上角）。
				card := ui.Box().Style(
					style.Position(style.Absolute),
					style.Right(t.Space(6)),
					style.Dynamic(func() style.Attr {
						_ = reg.rev.Get()
						l := reg.layout(entry)
						attrs := []style.Attr{
							style.Top(t.Space(6) + l.top),
							style.Scale(l.scale),
							style.Opacity(func() float32 {
								if l.hidden {
									return 0
								}
								return 1
							}),
						}
						// antd 的 opacity:0 连阴影一起隐藏；MyGo 的 Opacity(0)
						// 不作用到独立绘制的 box shadow，因此隐藏卡同时把阴影
						// 归零（Shadow 过渡与 300ms 透明度同步）。
						if l.hidden {
							attrs = append(attrs, style.Shadow(style.BoxShadow{}))
						} else {
							attrs = append(attrs, style.Shadow(style.BoxShadow{
								X: 0, Y: t.Space(1.5), Blur: t.Space(4), Spread: 0, Color: internal.PanelShadow(t),
							}))
						}
						switch {
						case l.hidden:
							// MyGo 的 Opacity(0) 不会同时抹掉阴影；整盒裁切到
							// 100% 才能像 CSS opacity:0 一样连阴影一同隐藏。
							attrs = append(attrs, style.ClipInset(style.Inset{
								Top: 100, Right: 100, Bottom: 100, Left: 100, Percent: true,
							}))
						case l.clip:
							// 折叠 stack 中除最新一张外都按 antd topRight 规则
							// clip-path: inset(50% -50% -50% -50%) 只露下半部。
							attrs = append(attrs, style.ClipInset(style.Inset{
								Top: 50, Right: -50, Bottom: -50, Left: -50, Percent: true,
							}))
						default:
							attrs = append(attrs, style.ClipInset(style.Inset{}))
						}
						return style.Of(attrs...)
					}),
					style.Width(t.Space(96)),
					style.Padding(t.Space(5), t.Space(6)),
					style.Radius(internal.ControlRadius(t, Large)),
					style.Background(internal.BgElevated(t)),
					// @rc-component/notification@2.1.1 assets/index.css（antd 6.7.2
					// 依赖 ~2.1.1）：topRight enter 从 translateX(64px)+opacity0
					// 到 0/opacity1，leave 回到 +64px+opacity0；300ms，曲线
					// cubic-bezier(.22,1,.36,1)。而不是旧版从顶部 -64px 落下。
					style.Origin(0.5, 1),
					ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseOutQuintCSS}, ExitEase: internal.EaseOutQuintCSS, Pose: true, Opacity: true, Shadow: true, Position: true, ClipInset: true}),
					style.Enter(style.Pose(style.Transform{X: t.Space(16)}), style.Opacity(0)),
					style.Exit(style.Pose(style.Transform{X: t.Space(16)}), style.Opacity(0)),
				)
				// 即使 pauseOnHover=false 仍挂 OnHover：卡片需要像真实 DOM
				// 通知一样接收悬停命中，不能把指针漏给背后的按钮；同时
				// 悬停任一可见卡会把 >3 条的默认 stack 展开。
				card.OnHover(func(in bool) {
					reg.setHover(entry, in)
				})
				// 折叠 stack 中超过 threshold 的旧卡 pointer-events:none。
				card.HitTest(func(_, _ float32, _ ui.Rect) bool {
					return reg.pointerEnabled(entry)
				})
				card.Children(func() {
					// antd notification/style/notification.js:62-68 的 notice::after：
					// insetInline:0、top:-margin、height:margin，透明但接收指针，补上
					// 卡片上方与上一张之间的空隙。它作为卡片的子节点，悬停时与
					// 卡片共享同一条祖先悬停链——从卡片移入桥不会触发卡片的
					// OnHover(false)，列表级暂停与折叠展开因此连续。桥在卡片的
					// clip/transform 内，折叠裁切时随卡片一起裁掉，和 CSS 一致。
					ui.Box().Style(
						style.Position(style.Absolute),
						style.Left(0),
						style.Right(0),
						style.Top(-t.Space(4)),
						style.Height(t.Space(4)),
					).OnHover(func(bool) {})
					row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Start))
					row.Children(func() {
						// 类型图标：语义色圆环 + 字形（与 Alert 同一套画法）。
						if cfg.typ != "" {
							alertGlyph(cfg.typ, alertColor(t, cfg.typ), t.Space(6))
						}
						body := ui.Column().Style(style.Grow(1), style.Gap(t.Space(2)))
						body.Children(func() {
							ui.Text(title).Style(style.TextColor(style.Palette.Text), style.FontSize(internal.Rem(t, 1.14)))
							if cfg.description != "" {
								ui.Text(cfg.description).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize))
							}
							if cfg.actionText != "" {
								row := ui.Row().Style(style.Width(style.Fill), style.MarginTop(t.Space(3)), style.Gap(t.Space(2)), style.Justify(style.End))
								row.Children(func() {
									Button(cfg.actionText, Primary(), Size(Small), OnClick(func() {
										open.Set(false)
										timerRev.Set(timerRev.Peek() + 1)
										if cfg.actionFn != nil {
											cfg.actionFn()
										}
									}))
								})
							}
						})
						// 关闭图标 colorTextTertiary，悬停 colorTextHeading：Icon 不给显式
						// IconColor 时跟随父级文字色，悬停改父级 TextColor 即可。
						closeBtn := ui.ButtonBase().Style(
							style.Width(t.Space(5.5)),
							style.Height(t.Space(5.5)),
							style.Radius(internal.ControlRadius(t, Small)),
							style.Align(style.Center),
							style.Justify(style.Center),
							style.TextColor(internal.TextTertiary(t)),
							style.Hover(style.TextColor(style.Palette.Text), style.Background(internal.FillSecondary(t))),
							style.Pressed(style.TextColor(style.Palette.Text), style.Background(internal.Fill(t))),
							ui.Animate(&ui.Transition{Animation: notificationCloseColorMotion, Colors: true}),
						).Label(loc().Close)
						closeBtn.Children(func() { Icon(Close, IconSizeDIP(t.Space(3.5))) })
						closeBtn.OnClick(func() {
							open.Set(false)
						})
					})
					if cfg.showProgress && timer != nil {
						notificationCountdown(t, timer)
					}
				})
				reg.setCard(entry, card)
			})
		})
	})
	return host
}

// ---------- FloatButton ----------

// FloatButtonType 悬浮按钮类型（antd type）：default 为白底描边，primary 为主色实底。
type FloatButtonType string

const (
	FloatTypeDefault FloatButtonType = "default"
	FloatTypePrimary FloatButtonType = "primary"
)

// FloatButtonShape 悬浮按钮形状（antd shape）。
type FloatButtonShape string

const (
	FloatShapeCircle FloatButtonShape = "circle"
	FloatShapeSquare FloatButtonShape = "square"
)

// FloatButtonOption 定制 FloatButton。
type FloatButtonOption func(*floatButtonConfig)

type floatButtonConfig struct {
	typ         FloatButtonType
	shape       FloatButtonShape
	icon        string // antd 图标常量；默认 File
	description string // 按钮内文字，仅 square 形状支持（antd description）
	tooltip     string // 气泡提示（antd tooltip）
	onClick     func()
	right       float32 // 距窗口右侧（主题单位数，默认 6 = marginLG 24）
	bottom      float32 // 距窗口底部（主题单位数，默认 12 = marginXXL 48）
	disabled    bool
	inline      bool // 就地渲染（不固定到窗口右下角），供文档 / 演示区域使用
}

// FloatType 设置类型：FloatTypeDefault（白底描边，默认）/ FloatTypePrimary（主色实底）。
func FloatType(t FloatButtonType) FloatButtonOption { return func(c *floatButtonConfig) { c.typ = t } }

// FloatPrimary 主色实底（antd type="primary"）。
func FloatPrimary() FloatButtonOption { return FloatType(FloatTypePrimary) }

// FloatShape 设置形状：FloatShapeCircle（默认）/ FloatShapeSquare。
func FloatShape(s FloatButtonShape) FloatButtonOption {
	return func(c *floatButtonConfig) { c.shape = s }
}

// FloatIcon 设置图标（包内图标常量，如 QuestionCircle）；默认 File。
func FloatIcon(svg string) FloatButtonOption { return func(c *floatButtonConfig) { c.icon = svg } }

// FloatDescription 按钮内文字（仅 square 形状支持；antd FloatButton 的
// description，v5 曾叫 content）。
func FloatDescription(s string) FloatButtonOption {
	return func(c *floatButtonConfig) { c.description = s }
}

// FloatTooltip 设置气泡提示（antd tooltip）。
func FloatTooltip(s string) FloatButtonOption { return func(c *floatButtonConfig) { c.tooltip = s } }

// FloatOnClick 点击回调。
func FloatOnClick(fn func()) FloatButtonOption { return func(c *floatButtonConfig) { c.onClick = fn } }

// FloatOffset 距窗口右下角的距离（主题单位数，默认右 6 / 下 12，即 antd
// 的 marginLG 24 与 marginXXL 48）。
func FloatOffset(right, bottom float32) FloatButtonOption {
	return func(c *floatButtonConfig) { c.right, c.bottom = right, bottom }
}

// FloatDisabled 禁用。
func FloatDisabled() FloatButtonOption { return func(c *floatButtonConfig) { c.disabled = true } }

// FloatInline 在父容器内就地渲染按钮（不固定到窗口右下角、忽略 FloatOffset），
// 供文档站 / Gallery 这类需要把按钮放进演示区域的场景使用；antd 文档站的
// demo 同样覆盖了固定定位。实际应用保持默认的固定定位即可。
func FloatInline() FloatButtonOption { return func(c *floatButtonConfig) { c.inline = true } }

// FloatButton 悬浮按钮（antd FloatButton）：固定在窗口右下角，40px 见方，默认白底
// 描边 + 二级阴影、File 图标；FloatPrimary 为主色实底。square 形状可带文字。
// 无障碍建议配 FloatTooltip（或 FloatDescription）提供朗读名——纯图标形态
// 默认没有可朗读的文字。文档 / Gallery 这类演示场景用 FloatInline() 让按钮
// 就地渲染：
//
//	ant.FloatButton(ant.FloatOnClick(app.help), ant.FloatIcon(ant.QuestionCircle))
//	ant.FloatButton(ant.FloatPrimary(), ant.FloatShape(ant.FloatShapeSquare), ant.FloatDescription("HELP"))
//	ant.FloatButton(ant.FloatInline(), ant.FloatDescription("HELP")) // 演示区域内渲染
func FloatButton(opts ...FloatButtonOption) ui.Element {
	c := ui.Current()
	cfg := &floatButtonConfig{typ: FloatTypeDefault, shape: FloatShapeCircle, icon: File, right: 6, bottom: 12}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	host := ui.Row().Style(style.AlignSelf(style.Start))
	place := func(fixed bool) {
		var btn ui.Element
		build := func() {
			// 配色沿用 Button 的 color × variant：default = outlined，primary = solid。
			variant := VariantOutlined
			color := ColorDefault
			if cfg.typ == FloatTypePrimary {
				variant, color = VariantSolid, ColorPrimary
			}
			pal := buttonPalette2(t, string(variant), string(color), false)
			if cfg.disabled {
				pal = buttonDisabled(t, string(variant))
			}
			attrs := []style.Attr{
				style.MinHeight(internal.ControlHeight(t, Large)),
				style.MinWidth(internal.ControlHeight(t, Large)),
				style.Padding(t.Space(1), 0),
				style.Gap(t.Space(0.5)),
				style.Align(style.Center),
				style.Justify(style.Center),
				style.Background(pal.Bg),
				style.TextColor(pal.Fg),
				style.BorderWidth(1),
				style.BorderColor(pal.Border),
				// antd FloatButton 复用 ant-btn 的外观规则：color / background /
				// border / box-shadow 200ms easeInOut（button/style/index.js:34）。
				// 与 Button 相同用 MotionMid + Colors + Shadow。
				ui.Animate(&ui.Transition{Animation: internal.MotionMid(), Colors: true, Shadow: true}),
				// 独立悬浮按钮带二级阴影（boxShadowSecondary）；暗色主题阴影几乎不可见。
				style.Shadow(style.BoxShadow{X: 0, Y: t.Space(1.5), Blur: t.Space(4), Spread: 0, Color: internal.PanelShadow(t)}),
			}
			if cfg.shape == FloatShapeSquare {
				attrs = append(attrs, style.Radius(internal.ControlRadius(t, Large)))
				if cfg.description != "" {
					// antd square + description：固定 40px（紧凑档随主题 30px），
					// 图标在上、文字在下；长 description 在 40px 内换行，不再把按钮
					// 横向撑宽（此前 MinWidth + 无 SingleLine 会让长文案按钮变宽）。
					// 不额外加横向 padding：内容区即整个 40px，紧凑档 "HELP" 也不会
					// 因左右各 4px 内距被迫折成两行。
					attrs = append(attrs, style.Width(t.Space(10)))
				}
			} else {
				attrs = append(attrs, style.Radius(internal.CircleRadius(internal.ControlHeight(t, Large))))
			}
			if !cfg.disabled {
				attrs = append(attrs,
					style.Hover(style.Background(pal.BgHover), style.TextColor(pal.FgHover), style.BorderColor(pal.BorderHover)),
					style.Pressed(style.Background(pal.BgPressed), style.TextColor(pal.FgPressed), style.BorderColor(pal.BorderPressed)),
				)
			}
			btn = ui.ButtonBase().Style(attrs...)
			btn.Children(func() {
				// 图标 = fontSizeIcon × 1.5 = 18px（antd floatButtonIconSize）。
				// Icon / Text 不显式给颜色：跟随 btn 的 TextColor（含 Hover / Pressed）。
				if cfg.description != "" {
					// antd .ant-float-btn：flex-direction column、gap 2px、文字 fontSizeSM。
					ui.Column().Style(style.Align(style.Center), style.Gap(t.Space(0.5))).Children(func() {
						Icon(cfg.icon, IconSizeDIP(internal.Rem(t, 1.29)))
						ui.Text(cfg.description).Style(style.FontSize(internal.FontText(t, 0.86)))
					})
					return
				}
				Icon(cfg.icon, IconSizeDIP(internal.Rem(t, 1.29)))
			})
			btn.Disabled(cfg.disabled).DimDisabled(false)
			// 无障碍名称：有气泡提示用提示文字，否则用文字内容。
			if name := cfg.tooltip; name != "" {
				btn.Label(name)
			} else if cfg.description != "" {
				btn.Label(cfg.description)
			}
			var wave *clickWave
			var hover *ui.Signal[bool]
			if !cfg.disabled {
				// antd FloatButton 复用 Button，点击同样是目标色的 6px
				// box-shadow 扩散环（400ms / 2s）；禁用时无反馈。
				ringRadius := internal.ControlRadius(t, Large)
				if cfg.shape != FloatShapeSquare {
					ringRadius = internal.CircleRadius(internal.ControlHeight(t, Large))
				}
				hover = ui.NewSignal(false)
				wave = attachClickWave(btn, clickWaveConfig{
					radius: ringRadius,
					color: func() style.Color {
						if hover.Peek() {
							return targetWaveColor(t, pal.BorderHover, pal.BgHover)
						}
						return targetWaveColor(t, pal.Border, pal.Bg)
					},
					fallback: t.Accent,
				})
				btn.OnHover(func(in bool) { hover.Set(in) })
			}
			btn.OnClick(func() {
				if cfg.disabled {
					return
				}
				if wave != nil {
					wave.start()
				}
				if cfg.onClick != nil {
					cfg.onClick()
				}
			})
		}
		// 定位落在最外层元素上（有气泡时是 Tooltip 的宿主行），保证气泡锚点
		// 有真实的尺寸。
		var el ui.Element
		if cfg.tooltip != "" {
			el = Tooltip(cfg.tooltip, build)
		} else {
			build()
			el = btn
		}
		if fixed {
			el.Style(
				style.Position(style.Absolute),
				style.Right(t.Space(cfg.right)),
				style.Bottom(t.Space(cfg.bottom)),
			)
		}
	}
	if cfg.inline {
		host.Children(func() { place(false) })
		return host
	}
	ui.Overlay(func() { place(true) })
	return host
}

// BackTop 回到顶部按钮（antd FloatButton.BackTop 的桌面形态）：Up 图标的圆形
// 悬浮按钮。桌面无页面滚动概念，点击行为由调用方经 FloatOnClick 把视图滚回顶部：
//
//	if app.scrolled {
//	    ant.BackTop(ant.FloatOnClick(app.scrollTop))
//	}
func BackTop(opts ...FloatButtonOption) ui.Element {
	base := []FloatButtonOption{FloatIcon(Up), FloatTooltip(loc().BackTop)}
	return FloatButton(append(base, opts...)...)
}

// ---------- Anchor ----------

// AnchorItem 锚点项。
type AnchorItem struct {
	// ID 选中回调的标识（AnchorOnSelect 的参数、active 信号的匹配值），
	// 留空时用 Label。
	ID string
	// Label 显示文字。
	Label string
}

// AnchorOption 定制 Anchor。
type AnchorOption func(*anchorConfig)

type anchorConfig struct {
	width    float32
	onSelect func(id string)
}

// AnchorWidth 锚点导航宽度（单位数，默认 40）。
func AnchorWidth(units float32) AnchorOption { return func(c *anchorConfig) { c.width = units } }

// AnchorOnSelect 点击锚点回调，参数为 AnchorItem.ID（由调用方滚动到对应位置）。
// 回调触发前已把 active 更新为该 ID，回调里读到的即是新值。
func AnchorOnSelect(fn func(id string)) AnchorOption {
	return func(c *anchorConfig) { c.onSelect = fn }
}

// anchorTitleMotion 对齐 antd 6.7.2 anchor/style/index.js:29-42：
// `.ant-anchor-link-title` 声明 `transition: all ${motionDurationSlow}`
// （300ms，未写 timing-function → CSS 默认 ease）；active 项的 title 由
// colorText 转 colorPrimary。本库条目在 ui.Dynamic 中随 active 重建，所以把
// AnimatedColor 放在条目循环的持久作用域，由新建的 Text 读取延续补间。
var anchorTitleMotion = ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}

// Anchor 锚点导航（antd Anchor 的目录部分）：高亮当前项，点击回调经
// AnchorOnSelect 设置。active 是当前锚点的 AnchorItem.ID 信号（与 AnchorOnSelect
// 的参数同一类型）：点击某项时先写回 active 再触发回调；ID 不匹配任何项
// 时不高亮。
//
//	active := ui.NewSignal("intro")
//	ant.Anchor(active, []ant.AnchorItem{{Label: "介绍"}},
//	    ant.AnchorOnSelect(app.scrollTo))
func Anchor(active *ui.Signal[string], items []AnchorItem, opts ...AnchorOption) ui.Element {
	c := ui.Current()
	cfg := &anchorConfig{width: 40}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	// ID 留空回退到 Label（与 ContextMenuItem.ID / TableColumn.ID 同一约定）。
	ids := make([]AnchorItem, len(items))
	for i, it := range items {
		if it.ID == "" {
			it.ID = it.Label
		}
		ids[i] = it
	}
	items = ids
	col := ui.Column().Style(style.Width(t.Space(cfg.width)))
	// antd Anchor：左侧一条贯穿整个目录的 2px colorSplit 轨道（.ant-anchor::before，
	// height:100%），激活项处叠加 2px 主色墨条（高度同标题 22px）。轨道画在列的
	// DrawOver 里；墨条是绝对定位子元素，随 active 用 300ms easeInOut 滑动。
	// antd 6.7.2 Anchor：条目上下 padding 4 + 行高 22 = 30px，激活墨条
	// 与标题同高 22px（此前 36/28 比 antd 大 20%，视觉偏重）。
	itemH, inkH := t.Space(7.5), t.Space(5.5)
	inkPos := ui.NewSignal(float32(-1)) // 墨条相对列顶的偏移；-1 表示无激活项
	col.DrawOver(func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 2, H: r.H}, internal.SplitColor(t), 0)
		if y := inkPos.Peek(); y >= 0 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + y + (itemH-inkH)/2, W: t.Space(0.125), H: inkH}, style.Palette.Accent, 0)
		}
	})
	// 墨条位置 = 激活项下标 × 条目高 + (条目高 - 墨条高)/2；antd 6.7.2
	// anchor/style/index.js:59-64 的 `.ant-anchor-ink` 为 `transition: top
	// 300ms ease-in-out`（CSS ease-in-out，即 internal.EaseInOutCSS，不是
	// MyGo 的三次方 EaseInOut）。目标变化时从当前位置沿该曲线滑向新项。
	// 位移走 LivePose（只改绘制，不逐帧重建样式）。
	activeIdx := func() int {
		act := active.Get()
		for i := range items {
			if items[i].ID == act {
				return i
			}
		}
		return -1
	}
	inkY := ui.AnimateTo(func() float32 {
		idx := activeIdx()
		if idx < 0 {
			return -1
		}
		return float32(idx) * itemH
	}, ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseInOutCSS})
	// 墨条不占布局流（仍在列 DrawOver 中画，与轨道同层），但位置由 AnimateTo
	// 驱动：Effect 每帧读取动画值写回 inkPos 并重绘。这样不依赖绝对定位的
	// 包含块语义，也不会因为墨条成为子元素而影响条目布局/焦点顺序。
	ui.Effect(func() {
		inkPos.Set(inkY.Get())
		col.Repaint()
	})
	col.Children(func() {
		for _, it := range items {
			titleColor := ui.AnimateColorTo(func() style.Color {
				if it.ID == active.Get() {
					return style.Palette.Accent
				}
				return style.Palette.Text
			}, anchorTitleMotion)
			// antd 垂直 Anchor 条目左对齐 + 左侧指示条：ButtonBase 默认居中，
			// 不定 Justify(Start) 时文字会在整列里水平居中、左边缘与
			// 卡片标题对不齐，标签长短不同时还会参差。
			ui.Dynamic(func() {
				current := it.ID == active.Get()
				attrs := []style.Attr{
					style.Width(style.Fill),
					style.Height(itemH),
					style.Padding(0, 0, 0, t.Space(4)),
					style.Radius(t.Radius * 0.67),
					style.Justify(style.Start),
					style.Gap(t.Space(1)),
				}
				if !current {
					attrs = append(attrs, style.Hover(style.Background(internal.FillSecondary(t))))
				}
				item := ui.ButtonBase().Style(attrs...)
				if current {
					item = item.Current(ui.CurrentLocation)
				}
				item.Children(func() {
					// 左侧 2px 轨道与激活墨条统一由列上的 DrawOver 绘制（见上），
					// 条目内不再放指示条占位元素。
					ui.Text(it.Label).Style(
						style.TextColor(func() style.Color { return titleColor.Get() }),
						style.FontSize(t.FontSize),
						style.SingleLine(true),
					)
				})
				item.OnClick(func() {
					active.Set(it.ID)
					if cfg.onSelect != nil {
						cfg.onSelect(it.ID)
					}
				})
			})
		}
	})
	return col
}

// ---------- BorderBeam ----------

const borderBeamPeriod = 3 * time.Second

// BorderBeam 边框流光（本库自建的装饰效果，非 antd 组件）：用主题色 conic 渐变做
// 一圈流光边框，角度每 3 秒线性转完一圈（无限循环）。动画只重算渐变角度，不改
// 内外层布局；ReduceMotion 时停在原静态渐变（角度0，不请求动画帧）。内容由
// content 构建：
//
//	ant.BorderBeam(func() { ant.Card("卡片", func() { ... }) })
func BorderBeam(content func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	stops := []ui.GradientStop{
		{At: 0, Color: style.Palette.Accent},
		{At: 0.35, Color: style.Palette.Success},
		{At: 0.7, Color: style.Palette.Warning},
		{At: 1, Color: style.Palette.Accent},
	}
	// MyGo 1.0 的边框渐变是样式属性 ui.BorderGradient(ui.ConicGradient{…})。
	attrs := []style.Attr{
		style.Padding(internal.HalfLineWidth),
		style.Radius(t.Radius),
		style.BorderWidth(internal.HalfLineWidth),
		style.BorderColor(style.Palette.Accent),
	}
	if ui.Untrack(c.Preferences).ReduceMotion {
		attrs = append(attrs, ui.BorderGradient(ui.ConicGradient{Stops: stops}))
	} else {
		turn := ui.Loop(borderBeamPeriod, ui.Linear)
		attrs = append(attrs, style.Dynamic(func() style.Attr {
			return ui.BorderGradient(ui.ConicGradient{
				Stops: stops,
				Angle: turn.Get() * 360,
			})
		}))
	}
	box := ui.Box().Style(attrs...)
	box.Children(func() {
		inner := ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(3)), style.Radius(t.Radius), style.Background(style.Palette.
			Surface))
		inner.Children(content)
	})
	return box
}

// ---------- Masonry ----------

// Masonry 瀑布流（本库自建的布局，非 antd 组件）：条目按列轮流分配（第 i 项放进
// 第 i % cols 列），各列等宽、顶部对齐；不做虚拟滚动：
//
//	ant.Masonry(3, []func(){ card1, card2, card3 })
func Masonry(cols int, items []func()) ui.Element {
	c := ui.Current()
	if cols < 1 {
		cols = 1
	}
	t := ui.Untrack(c.Theme)
	row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Start))
	row.Children(func() {
		buckets := make([][]func(), cols)
		for i, it := range items {
			buckets[i%cols] = append(buckets[i%cols], it)
		}
		for _, bucket := range buckets {
			col := ui.Column().Style(style.Grow(1), style.Gap(t.Space(3)))
			col.Children(func() {
				for _, item := range bucket {
					item()
				}
			})
		}
	})
	return row
}
