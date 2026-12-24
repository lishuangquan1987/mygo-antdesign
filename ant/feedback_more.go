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
		size := internal.Rem(t, 0.9)
		// antd 水印默认字色 rgba(0,0,0,0.15)；过低的 8% 在浅色底上几乎看不出。
		col := style.Palette.Text.Alpha(0.15)
		stepX := t.Space(26)
		stepY := t.Space(12)
		// 显式按宿主矩形裁剪：行末最后一个字块会越出右缘，且 DrawOver 的画笔
		// 在首个绘制调用前尚未同步到宿主的变换/裁剪（Gallery 里曾表现为字块
		// 按上一张卡片的位置继续平铺到卡片之外）；Clip 同时解决这两点。
		p.Clip(r, 0, func() {
			// 首行/首列从宿主左上角起排（不偏移半格）：宿主高度不足半格时
			// （例如只包一行文字，22px < stepY/2=36px）原来循环一次都不执行，
			// 水印整块不渲染，示例看起来像控件坏了。末行/末列用 y+size 判定，
			// 保证字形不越出宿主矩形（TestWatermarkClipsToHost）。
			// MyGo 1.0 的 Painter 用 ShapeText 排版、Text 绘制排版结果。
			line := p.ShapeText(text, style.FontSize(size), r.W)
			for row, y := 0, r.Y; y+size <= r.Y+r.H; row, y = row+1, y+stepY {
				// 交错网格（antd gap 翻倍）：偶数行从左上角起排，奇数行右移半格。
				x0 := r.X
				if row%2 == 1 {
					x0 += stepX / 2
				}
				for x := x0; x < r.X+r.W; x += stepX {
					p.Text(line, x, y, col)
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
	host.Children(func() {
		ph := loc().MentionPlaceholder
		if cfg.ph != "" {
			ph = cfg.ph
		}
		// 共享选项原样转发给底层 TextInput（Size / Disabled / AriaLabel /
		// Invalid / AllowClear / OnChange 等），只把占位默认值放在最前面。
		all := make([]ControlOption, 0, len(opts)+1)
		all = append(all, Placeholder(ph))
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
	field = field.Expanded(open)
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
				item.OnClick(func() {
					insertCandidate(m)
				})
			})
		})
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
			).Role(ui.RoleDialog)
			keyFn := func(k ui.KeyEvent) bool {
				if k.Mods != 0 {
					return false
				}
				switch k.Key {
				case ui.KeyLeft:
					if cur := clamp(current.Peek()); cur > 0 {
						current.Set(cur - 1)
						return true
					}
				case ui.KeyRight:
					if cur := clamp(current.Peek()); cur < len(steps)-1 {
						current.Set(cur + 1)
						return true
					}
				}
				return false
			}
			backdrop.OnKey(keyFn)
			panel.OnKey(keyFn)
			panel.Children(func() {
				head := ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(t.Space(2)))
				head.Children(func() {
					ui.Text(func() string {
						return steps[clamp(current.Get())].Title
					}).Style(style.Grow(1), style.TextColor(style.Palette.Text), style.FontSize(internal.Rem(t, 1.14)), style.FontWeight(600))
					Button("", ButtonText(), ButtonIcon(Close), Size(Small), AriaLabel(loc().Close), OnClick(func() {
						open.Set(false)
					}))
				})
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
						Button(loc().TourPrev, Size(Small), OnClick(func() {
							if cur := clamp(current.Peek()); cur > 0 {
								current.Set(cur - 1)
							}
						}))
					})
					ui.Show(func() bool { return clamp(current.Get()) < len(steps)-1 }, func() {
						Button(loc().TourNext, Primary(), Size(Small), OnClick(func() {
							cur := clamp(current.Peek())
							if cur < len(steps)-1 {
								current.Set(cur + 1)
							}
						}))
					}, func() {
						Button(cfg.okText, Primary(), Size(Small), OnClick(func() {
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

// NotificationOption 定制 Notification。
type NotificationOption func(*notificationConfig)

type notificationConfig struct {
	typ         Status
	description string
	duration    time.Duration
	actionText  string
	actionFn    func()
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

// NotificationDuration 自动关闭时间（antd notification duration）：大于 0 时
// 卡片显示到点后自动把 open 写回 false；默认 0 表示常驻，需手动关闭。
// 悬停不会暂停计时（antd 默认悬停暂停，这里是简化实现）。
func NotificationDuration(d time.Duration) NotificationOption {
	return func(c *notificationConfig) { c.duration = d }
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
	open   *ui.Signal[bool]
	height float32 // 估算卡片高 + 间距（主题单位换算后的 px）
	seq    int
}

type notifRegistry struct {
	mu      sync.Mutex
	rev     *ui.Signal[int]
	entries []*notifEntry
	seen    map[*ui.Signal[bool]]*notifEntry
}

var notifRegistries sync.Map // map[*ui.Context]*notifRegistry
var notifRegistryMu sync.Mutex

func notificationRegistry(c *ui.Context) *notifRegistry {
	notifRegistryMu.Lock()
	defer notifRegistryMu.Unlock()
	if v, ok := notifRegistries.Load(c); ok {
		return v.(*notifRegistry)
	}
	r := &notifRegistry{rev: ui.NewSignal(0), seen: map[*ui.Signal[bool]]*notifEntry{}}
	notifRegistries.Store(c, r)
	return r
}

func (r *notifRegistry) register(open *ui.Signal[bool], height float32) (*notifEntry, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if e, ok := r.seen[open]; ok {
		e.height = height
		return e, false
	}
	e := &notifEntry{open: open, height: height, seq: len(r.entries)}
	r.entries = append(r.entries, e)
	r.seen[open] = e
	return e, true
}

func (r *notifRegistry) top(entry *notifEntry) float32 {
	off := float32(0)
	r.mu.Lock()
	for _, e := range r.entries {
		if e == entry {
			break
		}
		if e.open.Peek() {
			off += e.height
		}
	}
	r.mu.Unlock()
	return off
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

// Notification 通知卡片（antd Notification）：右上角卡片，带标题与关闭按钮，
// 由 *ui.Signal[bool] 控制显示；与顶部自动消失的轻提示 ant.Notify 的区别是
// 位置、卡片形态与是否受控。补充说明用 NotificationDescription，自动关闭用
// NotificationDuration（默认常驻），底部操作按钮用 NotificationAction：
// 不支持 key 就地更新（需要请用 Notify）：
//
//	showNotice := ui.NewSignal(true)
//	ant.Notification(showNotice, "部署完成",
//	    ant.NotificationDescription("v0.3.0 已上线"))
func Notification(open *ui.Signal[bool], title string, opts ...NotificationOption) ui.Element {
	c := ui.Current()
	cfg := &notificationConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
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
	entry, _ := reg.register(open, cardH+t.Space(4))
	// Watch 必须在每次构建时注册：通知所在子树被 ui.Dynamic 重建后，旧分支的
	// Watch 会随清理失效；若只在首次登记时注册，重建后的卡片再收起就不会推进
	// rev，后续通知不再上移（会与已关闭的卡片留下空位 / 重叠）。重复构建由
	// 作用域自动清理旧 Watch，不会累积。
	ui.Watch(open.Get, func(on, _ bool) {
		_ = on
		reg.rev.Set(reg.rev.Peek() + 1)
	})
	// 自动关闭计时不挂在 Show 的分支清理上：事件处理器会合并同一批信号
	// 写入，动作回调把 open 立刻写回 true 时，Show 看不到中间的 false，
	// 旧分支不会卸载，旧计时也就不会取消。用版本号显式重开一轮计时。
	timerRev := ui.NewSignal(0)
	if cfg.duration > 0 {
		ui.Watch(func() int {
			if !open.Get() {
				return 0
			}
			return timerRev.Get() + 1
		}, func(generation, _ int) {
			if generation == 0 {
				return
			}
			// 再次运行时 Watch 会先执行上一轮 OnCleanup，取消旧计时器。
			cancel := c.After(cfg.duration, func() { open.Set(false) })
			ui.OnCleanup(cancel)
		})
	}
	host.Children(func() {
		ui.Show(open, func() {
			ui.Overlay(func() {
				// antd Notification：宽 384、内边距 16px 24px、圆角 8、二级阴影；
				// 标题 14px/600、描述 14px colorTextDescription、22px outlined 语义色图标、
				// 关闭图标 colorTextTertiary（右上角）。
				card := ui.Box().Style(
					style.Position(style.Absolute),
					style.Right(t.Space(6)),
					style.Dynamic(func() style.Attr {
						_ = reg.rev.Get()
						return style.Of(style.Top(t.Space(6) + reg.top(entry)))
					}),
					style.Width(t.Space(96)),
					style.Padding(t.Space(5), t.Space(6)),
					style.Radius(internal.ControlRadius(t, Large)),
					style.Background(internal.BgElevated(t)),
					style.Shadow(style.BoxShadow{X: 0, Y: t.Space(1.5), Blur: t.Space(4), Spread: 0, Color: internal.PanelShadow(t)}),
				)
				card.Children(func() {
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
							style.Hover(style.TextColor(style.Palette.Text), style.Background(style.Palette.SurfaceHover)),
						).Label(loc().Close)
						closeBtn.Children(func() { Icon(Close, IconSizeDIP(t.Space(3.5))) })
						closeBtn.OnClick(func() {
							open.Set(false)
						})
					})
				})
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
				// 独立悬浮按钮带二级阴影（boxShadowSecondary）；暗色主题阴影几乎不可见。
				style.Shadow(style.BoxShadow{X: 0, Y: t.Space(1.5), Blur: t.Space(4), Spread: 0, Color: internal.PanelShadow(t)}),
			}
			if cfg.shape == FloatShapeSquare {
				attrs = append(attrs, style.Radius(internal.ControlRadius(t, Large)))
				if cfg.description != "" {
					// antd square + description：基准宽 40，图标在上、文字在下；
					// 用 MinWidth 而不是固定 Width，紧凑档（30px）下 "HELP" 这类
					// 单词不会被圆角裁成 "HE…"，按钮随文字自然增宽。
					attrs = append(attrs,
						style.MinWidth(t.Space(10)),
						style.Padding(t.Space(1), t.Space(1)),
					)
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
			btn.OnClick(func() {
				if !cfg.disabled && cfg.onClick != nil {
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
	// height:100%），激活项处叠加 2px 主色墨条。此前每项各画一段深灰短条、项间留空，
	// 看起来像三枚短划而不是轨道。墨条与轨道都画在列的 DrawOver 里，位置随条目
	// 高度推算，条目自身不再画指示条。
	// antd 6.7.2 Anchor：条目上下 padding 4 + 行高 22 = 30px，激活墨条
	// 与标题同高 22px（此前 36/28 比 antd 大 20%，视觉偏重）。
	itemH, inkH := t.Space(7.5), t.Space(5.5)
	col.DrawOver(func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 2, H: r.H}, internal.SplitColor(t), 0)
		// Draw 不跟踪信号：读 Peek，由下方 Effect 在 active 变化时重绘。
		act := active.Peek()
		for i := range items {
			if items[i].ID == act {
				p.Fill(ui.Rect{X: r.X, Y: r.Y + itemH*float32(i) + (itemH-inkH)/2, W: 2, H: inkH}, style.Palette.Accent, 0)
			}
		}
	})
	ui.Effect(func() {
		active.Get()
		col.Repaint()
	})
	col.Children(func() {
		for _, it := range items {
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
					fg := style.Palette.Text // antd link-title 为 colorText，仅激活项为 colorPrimary
					if current {
						fg = style.Palette.Accent
					}
					// 左侧 2px 轨道与激活墨条统一由列上的 DrawOver 绘制（见上），
					// 条目内不再放指示条占位元素。
					ui.Text(it.Label).Style(style.TextColor(fg), style.FontSize(t.FontSize), style.SingleLine(true))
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

// BorderBeam 边框流光（本库自建的装饰效果，非 antd 组件）：用主题色渐变做一圈流光边框，
// 内容由 content 构建（简化：静态渐变，未做旋转动画）：
//
//	ant.BorderBeam(func() { ant.Card("卡片", func() { ... }) })
func BorderBeam(content func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	// MyGo 1.0 的边框渐变是样式属性 ui.BorderGradient(ui.ConicGradient{…})。
	box := ui.Box().Style(
		style.Padding(internal.HalfLineWidth),
		style.Radius(t.Radius),
		style.BorderWidth(internal.HalfLineWidth),
		style.BorderColor(style.Palette.Accent),
		ui.BorderGradient(ui.ConicGradient{Stops: []ui.GradientStop{
			{At: 0, Color: style.Palette.Accent},
			{At: 0.35, Color: style.Palette.Success},
			{At: 0.7, Color: style.Palette.Warning},
			{At: 1, Color: style.Palette.Accent},
		}}),
	)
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
