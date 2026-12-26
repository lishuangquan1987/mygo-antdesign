package ant

import (
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// Status 共享的语义状态（antd 的 type / status：info / success / warning /
// error）。Alert / Message / Notify / 输入校验态共用这一组常量，避免各控件
// 自定义裸字符串：
type Status string

const (
	StatusInfo    Status = "info"
	StatusSuccess Status = "success"
	StatusWarning Status = "warning"
	StatusError   Status = "error"
)

// Alert 的级别直接用 ant.Status（StatusInfo / StatusSuccess / StatusWarning /
// StatusError），与 Message / Notify 共用同一组常量。

// alertPalette 级别 → 主题语义色。
func alertColor(t *ui.Theme, typ Status) style.Color {
	switch typ {
	case StatusSuccess:
		return t.Success
	case StatusWarning:
		return t.Warning
	case StatusError:
		return t.Danger
	default:
		return t.Accent
	}
}

// alertGlyph 绘制级别图标（antd Alert 默认 Filled 图标：CheckCircleFilled 等）：
// 语义色实心圆 + 白色勾 / 叉 / 感叹号 / 信息点。
func alertGlyph(typ Status, fg style.Color, size float32) {
	g := ui.Box().Style(style.Width(size), style.Height(size), style.Radius(size/2), style.Background(fg), style.Align(style.Center), style.Justify(style.Center))
	g.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Border(ui.Rect{X: r.X + 0.75, Y: r.Y + 0.75, W: r.W - 1.5, H: r.H - 1.5}, fg, 1.5, r.W/2)
	})
	g.Children(func() {
		switch typ {
		case StatusSuccess:
			Icon(Check, IconSizeDIP(size*0.5), IconColor(white))
		case StatusError:
			Icon(Close, IconSizeDIP(size*0.45), IconColor(white))
		case StatusWarning:
			g2 := ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
				w := r.W * 0.16
				p.Fill(ui.Rect{X: r.X + (r.W-w)/2, Y: r.Y + r.H*0.2, W: w, H: r.H * 0.38}, white, w/2)
				d := r.W * 0.16
				p.Fill(ui.Rect{X: r.X + (r.W-d)/2, Y: r.Y + r.H*0.7, W: d, H: d}, white, d/2)
			})
			g2.Children(func() {})
		default:
			g2 := ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
				d := r.W * 0.16
				p.Fill(ui.Rect{X: r.X + (r.W-d)/2, Y: r.Y + r.H*0.22, W: d, H: d}, white, d/2)
				w := r.W * 0.16
				p.Fill(ui.Rect{X: r.X + (r.W-w)/2, Y: r.Y + r.H*0.44, W: w, H: r.H * 0.34}, white, w/2)
			})
			g2.Children(func() {})
		}
	})
}

// AlertOption 定制 Alert。
type AlertOption func(*alertConfig)

type alertConfig struct {
	typ         Status
	typeSet     bool // 显式设置过 AlertType；banner 默认级别只在未设置时生效
	description string
	closable    bool
	onClose     func()
	showIcon    bool
	banner      bool
}

// AlertBanner 横幅样式（antd banner）：去圆角与描边（内边距与常规 Alert 一致，
// 可无缝堆叠），适合贴容器顶边。未显式传 AlertType 时默认 Warning——与
// antd 6.7.2 的 banner 默认级别一致（非 banner 默认仍是 StatusInfo）。
func AlertBanner() AlertOption { return func(c *alertConfig) { c.banner = true } }

// AlertShowIcon 是否显示语义图标（antd showIcon）。本库默认显示；antd 的默认值
// 是不显示（banner 模式才显示），这是有意的差异。
func AlertShowIcon(b bool) AlertOption { return func(c *alertConfig) { c.showIcon = b } }

// AlertType 设置级别（antd type）：StatusInfo（默认）/ StatusSuccess /
// StatusWarning / StatusError。显式传给 AlertBanner 的 AlertType 优先于
// banner 的默认 Warning。
func AlertType(typ Status) AlertOption {
	return func(c *alertConfig) { c.typ, c.typeSet = typ, true }
}

// AlertDescription 补充说明（第二行小字）。
func AlertDescription(s string) AlertOption { return func(c *alertConfig) { c.description = s } }

// AlertClosable 显示关闭按钮（antd closable）；关闭时的回调用 AlertOnClose。
func AlertClosable() AlertOption { return func(c *alertConfig) { c.closable = true } }

// AlertOnClose 点击关闭按钮时的回调（antd onClose；需同时 AlertClosable）。
func AlertOnClose(fn func()) AlertOption { return func(c *alertConfig) { c.onClose = fn } }

// Alert 提示条（antd Alert）：淡底、彩色图标与标题，可带说明与关闭：
//
//	ant.Alert("保存成功", ant.AlertType(ant.StatusSuccess), ant.AlertDescription("配置已写入 server.json"))
//
// AlertClosable 点击后在原地按 antd 的 300ms EaseInOutCirc 曲线收束高度、
// 透明度与上下内边距，再移除自身（无障碍树立即隐藏）；AlertOnClose 在点击
// 当刻触发一次，ReduceMotion 时直接移除。调用方若在该回调里同步卸载 Alert，
// 会立即截断退场。
func Alert(title string, opts ...AlertOption) ui.Element {
	c := ui.Current()
	cfg := &alertConfig{typ: StatusInfo, showIcon: true}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	if cfg.banner && !cfg.typeSet {
		cfg.typ = StatusWarning
	}
	t := ui.Untrack(c.Theme)
	color := alertColor(t, cfg.typ)

	// 组件内关闭状态：关闭后先原地播退场，结束再整条从树上移除
	// （ui.Show 跟随 visible）。antd Alert leave 同时收束 max-height、opacity、
	// padding-top、padding-bottom（各 300ms motionEaseInOutCirc；本库 Alert 无
	// 通用 margin-bottom）。这里不用 style.Exit：MyGo 的退出影子盒不重跑子级
	// 的动态样式，内边距会停在原值；改由 closing 信号驱动 live 样式变更，
	// 让 ui.Transition 同时动画 Collapse 与 Opacity，padding 用 ui.Animated
	// 驱动，退场期间内容保持可绘制但立即从无障碍树隐藏。
	padV, padH := t.Space(2), t.Space(3) // antd 默认内边距 8px 12px
	if cfg.description != "" {
		padV, padH = t.Space(5), t.Space(6) // antd withDescriptionPadding 20px 24px
	}
	alertMotion := ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseInOutCirc}
	host := ui.Column().Style(style.Width(style.Fill))
	visible := ui.NewSignal(true)
	closing := ui.NewSignal(false)
	padVAnim := ui.NewAnimated(padV, alertMotion)
	var closeTimer func()
	ui.OnCleanup(func() {
		if closeTimer != nil {
			closeTimer()
			closeTimer = nil
		}
	})
	host.Children(func() {
		ui.Show(visible, func() {
			radius := t.Radius + t.Space(0.5)
			borderW := float32(1)
			if cfg.banner {
				// antd banner：无描边、无圆角，内边距与常规 Alert 一致（可无缝堆叠）。
				radius, borderW = 0, 0
			}
			// antd Alert：内边距 8px 12px、圆角 8、底色 colorXxxBg（色板 1 号）、
			// 描边 colorXxxBorder（色板 3 号）、语义色图标（antd 默认无显式字号，
			// 继承正文 14px；带描述时才用 fontSizeHeading3 24px）。
			// 带描述时（with-description）：图标与关闭按钮顶对齐（flex-start），
			// 内边距 20px 24px（withDescriptionPadding）、标题 16px、图标 24px
			// （fontSizeHeading3）、图标后间距 12px（marginSM）。
			align, titleSize, iconSize := style.Center, t.FontSize, t.FontSize
			rowGap := t.Space(2)
			if cfg.description != "" {
				align, titleSize, iconSize = style.Start, internal.Rem(t, 1.14), t.Space(6)
				rowGap = t.Space(3)
			}
			el := ui.Row().Style(
				style.Width(style.Fill),
				style.Dynamic(func() style.Attr { return style.Padding(padVAnim.Get(), padH) }),
				style.Dynamic(func() style.Attr {
					if closing.Get() {
						return style.Of(style.Collapse(true), style.Opacity(0))
					}
					return style.Of(style.Collapse(false), style.Opacity(1))
				}),
				style.Gap(rowGap),
				style.Radius(radius),
				// antd Alert 关闭：closing 驱动 live 样式，300ms 同时收束 Collapse
				// 高度、透明度与上下内边距；结束时 timer 才把提示从 ui.Show 移除。
				ui.Animate(&ui.Transition{Animation: alertMotion, Opacity: true}),
				style.Background(BgColor(t, color)),
				style.BorderWidth(borderW),
				style.BorderColor(BorderColor(t, color)),
				style.Align(align),
			)
			el.AccessHidden(closing)
			el.Children(func() {
				if cfg.showIcon {
					// 语义色字形（实心圆内的白色勾 / 叉 / 感叹号 / 信息点）。
					badge := ui.Box().Style(style.Width(iconSize), style.Height(iconSize), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center))
					badge.Children(func() {
						alertGlyph(cfg.typ, color, iconSize)
					})
				}
				body := ui.Column().Style(style.Grow(1), style.Gap(t.Space(2))) // antd 带描述时标题与描述间距 8px
				body.Children(func() {
					ui.Text(title).Style(style.TextColor(style.Palette.Text), style.FontSize(titleSize))
					if cfg.description != "" {
						// antd 6.7.2：with-description 的描述是 14px colorText
						// （不是 colorTextDescription；旧台账沿用 v5 的 0.45 灰）。
						ui.Text(cfg.description).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize))
					}
				})
				if cfg.closable {
					// antd 关闭图标 colorIcon，悬停 colorTextHeading。Icon 不显式给
					// IconColor 时跟随父级文字色，所以悬停改父级 TextColor 即可。
					x := ui.ButtonBase().Style(
						style.Width(t.Space(4)),
						style.Height(t.Space(4)),
						style.Align(style.Center),
						style.Justify(style.Center),
						style.TextColor(internal.TextTertiary(t)),
						style.Hover(style.TextColor(style.Palette.Text)),
						// antd 6.7.2 alert/style/index.js:170-175：关闭图标
						// color 200ms（未写 timing-function → CSS ease），hover
						// 由 colorIcon 过渡到 colorIconHover（本库 Text）。
						ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true}),
					).Label(loc().Close)
					x.Children(func() {
						Icon(Close, IconSizeDIP(t.Space(3)))
					})
					x.OnClick(func() {
						if closing.Peek() {
							return
						}
						if ui.Untrack(c.Preferences).ReduceMotion {
							visible.Set(false)
						} else {
							closing.Set(true)
							padVAnim.Set(0)
							closeTimer = c.After(alertMotion.Duration, func() {
								closeTimer = nil
								visible.Set(false)
							})
						}
						if cfg.onClose != nil {
							cfg.onClose()
						}
					})
				}
			})
		})
	})
	return host
}

// ModalOption 定制 Modal。
type ModalOption func(*modalConfig)

type modalConfig struct {
	okText     string
	cancelText string
	onOk       func()
	onCancel   func()
	showCancel bool    // 默认 true（取消按钮默认显示）
	content    string  // Confirm 的正文（ConfirmContent）；Modal 不使用
	width      float32 // 面板宽度（主题单位数，默认 130 = antd 520px）
	dangerOk   bool    // 确认按钮用危险色（ConfirmDanger）
	confirm    bool    // Confirm：antd Modal.confirm 布局（无 header/关闭按钮，icon + title + content）
}

// ModalOkText 确认按钮文字（默认「确定」）。
func ModalOkText(s string) ModalOption { return func(c *modalConfig) { c.okText = s } }

// ModalCancelText 取消按钮文字（默认「取消」）。
func ModalCancelText(s string) ModalOption { return func(c *modalConfig) { c.cancelText = s } }

// ModalOnOk 点击确认回调。先关闭对话框（open 信号置 false）再回调；回调里把
// open 置回 true 可保持打开（antd onOk 的受控语义）。
func ModalOnOk(fn func()) ModalOption { return func(c *modalConfig) { c.onOk = fn } }

// ModalOnCancel 取消回调：点击取消按钮、右上角关闭按钮、遮罩或按 Esc 都会触发；
// 程序化把 open 置 false（以及点确认关闭）不触发。
func ModalOnCancel(fn func()) ModalOption { return func(c *modalConfig) { c.onCancel = fn } }

// ModalShowCancel 是否显示取消按钮（默认显示）；只要确认按钮的对话框传
// ModalShowCancel(false)。
func ModalShowCancel(b bool) ModalOption { return func(c *modalConfig) { c.showCancel = b } }

// ConfirmContent 确认框的补充说明文字（次要正文，antd Modal.confirm 的
// content，可省略——只有一句话时直接放在 title 里）。
func ConfirmContent(s string) ModalOption { return func(c *modalConfig) { c.content = s } }

// ModalWidth 对话框面板宽度（主题单位数，默认 130 = antd 520px；随密度缩放，
// 用法同 DrawerWidth）。传大宽度不会被默认上限（160）钳回；窄窗口下仍受视口
// 约束（左右各留 16px，面板最大宽度不超过窗口内容区）。
func ModalWidth(units float32) ModalOption { return func(c *modalConfig) { c.width = units } }

// ConfirmDanger 确认按钮用危险色（antd Modal.confirm 的
// okButtonProps danger）：删除等破坏性操作的确认框请开它。
func ConfirmDanger() ModalOption { return func(c *modalConfig) { c.dangerOk = true } }

// Modal 模态对话框（antd Modal）。open 由调用方用 *ui.Signal[bool] 持有；点击
// 遮罩、按 Esc 或关闭 / 取消按钮都会把 open 置 false 并经 ModalOnCancel 通知；
// 程序化 open.Set(false) 只关闭不触发 ModalOnCancel。点确认先置 false 再回调
// ModalOnOk（回调里把 open 置回 true 可保持打开，antd onOk 的受控语义）。与原生 ui.Dialog(open, fn) 的差异：标题为位置参数
// （antd title），内容闭包在其后：
//
//	confirmOpen := ui.NewSignal(false)
//	ant.Modal(confirmOpen, "确认删除", func() {
//	    ant.Paragraph("删除后不可恢复。")
//	}, ant.ModalOnOk(app.doRemove), ant.ModalOkText("删除"), ant.ModalWidth(160))
func Modal(open *ui.Signal[bool], title string, body func(), opts ...ModalOption) ui.Element {
	cfg := &modalConfig{okText: loc().Ok, cancelText: loc().Cancel, showCancel: true}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	return modalElement(open, title, body, cfg)
}

// modalElement 用已解析的 cfg 构建 Modal 元素。Modal 与 Confirm 共用，避免
// Confirm 把同一批 ModalOption 应用两次（自定义选项若有副作用会执行两遍）。
func modalElement(open *ui.Signal[bool], title string, body func(), cfg *modalConfig) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)

	host := ui.Row()
	// DialogBase 只能直接开关一个信号（遮罩点击 / Esc 会把它置 false），但
	// ModalOnCancel 只在「用户取消」时触发，程序化 open.Set(false) 不应触发。
	// 因此给 DialogBase 一个内部代理信号 shown：
	//   - open → shown：外部打开 / 程序化关闭同步到对话框；
	//   - shown → open：仅当 open 仍为 true 时把它置 false（DialogBase 的遮罩 /
	//     Esc 关闭），然后触发 onCancel；
	//   - 取消 / 关闭按钮先置 userClose 标记再写 open，同样触发 onCancel；
	//   - 确认按钮置 okClosing 标记，关闭不触发 onCancel。
	shown := ui.NewSignal(open.Peek())
	okClosing := ui.NewSignal(false)
	userClose := ui.NewSignal(false)
	ui.Watch(open.Get, func(v, _ bool) {
		if v {
			okClosing.Set(false)
		}
		if shown.Peek() != v {
			shown.Set(v)
		}
	})
	ui.Watch(shown.Get, func(v, prev bool) {
		if v || !prev {
			return
		}
		fireCancel := false
		if open.Peek() {
			// DialogBase 的遮罩 / Esc 关闭：open 仍是 true，同步关闭并回调。
			open.Set(false)
			fireCancel = !okClosing.Peek()
		} else if userClose.Peek() {
			fireCancel = true
		}
		userClose.Set(false)
		if fireCancel && cfg.onCancel != nil {
			cfg.onCancel()
		}
	})
	host.Children(func() {
		// 直接用 DialogBase 的 panel 作对话框面板：此前在 ui.Modal 的原生面板
		// 里再套一层 Column，原生面板自带的 20px 内边距与更重的阴影会露在
		// 内层面板外，形成「对话框外还有一圈底色」的接缝（圆角也一大一小）。
		// DialogBase 的面板无预设外观，这里按 antd Modal 一次性画全。
		ui.DialogBase(shown, func(backdrop, panel ui.Element) {
			// antd 6.7.2 Modal 默认 top:100px（不是垂直居中），wrap 左右留 16px；
			// 这里用背板内边距表达：顶部 25 单位（100px）、左右/底 4 单位（16px）。
			// 窄窗下面板宽度按 100% 上限收缩，不再以 520px 溢出窗口。
			backdrop.Style(
				style.Background(internal.Mask()),
				style.Padding(t.Space(25), t.Space(4), t.Space(4), t.Space(4)),
				style.Align(style.Center),
				style.Justify(style.Start),
				// antd Modal root：mask fade 200ms linear（style/motion/fade.js）。
				ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.Linear}, Opacity: true}),
				style.Enter(style.Opacity(0)), style.Exit(style.Opacity(0)),
			)

			// 面板：宽 520（130×4）、圆角 8、colorBgElevated；内容区内边距由
			// 头 / 身 / 脚各自给（20px 24px），面板本身不留 padding。
			width := t.Space(130)
			if cfg.width > 0 {
				width = t.Space(cfg.width) // ModalWidth 与默认值同为主题单位，须走 t.Space 换算
			}
			// 正文滚动高度上限：窗口高 − 顶部 100 − 底部 16 − 头部（20+32+8，按关闭
			// 按钮 32px 预留，标题行实际 24px）− 脚部（12+32+20）。窄窗/长正文时
			// 只有正文滚动，头部与操作按钮始终留在窗口内。
			// 读 c.Size().Get()（不是 Peek）：打开后改变窗口高度时，样式依赖重新
			// 求值，正文最大高度随窗口实时重算（antd 的 wrap 滚动行为等价）。
			bodyMax := func() float32 {
				h := c.Size().Get().Height - t.Space(60)
				if h < t.Space(12) {
					h = t.Space(12)
				}
				return h
			}
			// 面板是 antd Modal 的 zoom：scale(0.2)→1 + opacity 0→1；入场被 Modal
			// 样式覆盖为 300ms EaseOutCirc，退场 200ms EaseInOutCirc（modal/style/
			// index.js:20-27,312；style/motion/zoom.js:9-10,139-140,168-181）。阴影按矩形绘制、
			// 不跟随圆角，暗色下会留方角黑块（PanelShadow 在暗色返回全透明），
			// 故只在亮色主题画。
			attrs := []style.Attr{
				style.Width(width),
				style.MaxWidth(style.Percent(100)),
				style.MaxHeight(style.Percent(100)),
				style.Padding(0),
				style.Gap(0),
				style.Radius(t.Radius + t.Space(0.5)),
				style.Background(style.Palette.Surface),
				ui.Animate(&ui.Transition{
					Animation:    ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseOutCirc},
					ExitDuration: 200 * time.Millisecond,
					ExitEase:     internal.EaseInOutCirc,
					Pose:         true,
					Opacity:      true,
				}),
				style.Enter(style.Opacity(0), style.Scale(0.2)),
				style.Exit(style.Opacity(0), style.Scale(0.2)),
			}
			if !internal.IsDark(t) {
				attrs = append(attrs, style.Shadow(style.BoxShadow{X: 0, Y: 6, Blur: 16, Spread: 0, Color: internal.PanelShadow(t)}))
			}
			panel.Style(attrs...)
			panel.Children(func() {
				if cfg.confirm {
					// antd Modal.confirm：header 隐藏、无关闭按钮；容器内边距 20px 24px；
					// 默认图标 ExclamationCircleFilled，22px（fontHeight），warning 色，
					// 与标题段间距 12px；标题/正文在图标右侧，行间距 8px。
					content := ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(5), t.Space(6), 0, t.Space(6)))
					content.Children(func() {
						row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Start))
						row.Children(func() {
							badge := ui.Box().Style(
								style.Width(t.Space(5.5)), style.Height(t.Space(5.5)),
								style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center),
								style.MarginTop(t.Space(0.25)), // 与标题行居中：modalTitleHeight 24 − icon 22
							)
							badge.Children(func() {
								alertGlyph(StatusWarning, alertColor(t, StatusWarning), t.Space(5.5))
							})
							para := ui.Column().Style(style.Grow(1), style.Gap(t.Space(2)))
							para.Children(func() {
								ui.Text(title).Style(style.FontSize(internal.ControlFont(t, Large)), style.LineHeight(1.5), style.FontWeight(600), style.TextColor(style.Palette.Text))
								body()
							})
						})
					})
				} else {
					// antd Modal：头部内边距 20px 24px 8px（标题行高 1.5=24px，下留 8px）；
					// 关闭按钮 32px，绝对定位距上/右各 12px（antd modalHeaderHeight 56）、
					// 圆角 4（borderRadiusSM）、图标 16px、悬停浅底。
					x := ui.ButtonBase().Style(
						style.Position(style.Absolute),
						style.Top(t.Space(3)),
						style.Right(t.Space(3)),
						style.Width(t.Space(8)),
						style.Height(t.Space(8)),
						style.Radius(internal.ControlRadius(t, Small)),
						style.Align(style.Center),
						style.Justify(style.Center),
						style.TextColor(internal.TextTertiary(t)),
						style.Hover(style.Background(internal.FillSecondary(t)), style.TextColor(style.Palette.Text)),
						// antd 6.7.2 modal/style/index.js:129-162 的 .ant-modal-close
						// 声明 color 与 background-color 各 200ms（motionDurationMid，
						// 未写 timing-function → CSS ease）；:159-166 默认 colorIcon、
						// hover colorIconHover / colorBgTextHover、active
						// colorBgTextActive（本地 Fill(t)，同 pagination）。本库用
						// TextTertiary / Text 对齐 colorIcon 体系（同 Alert 关闭按钮），
						// 并让图标继承按钮色。
						style.Pressed(style.Background(internal.Fill(t))),
						ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true}),
					).Label(loc().Close)
					x.Children(func() {
						Icon(Close, IconSizeDIP(t.Space(4)))
					})
					x.OnClick(func() {
						userClose.Set(true)
						open.Set(false)
					})
					head := ui.Row().Style(style.Width(style.Fill), style.Padding(t.Space(5), t.Space(6), t.Space(2), t.Space(6)))
					head.Children(func() {
						ui.Text(title).Style(style.FontSize(internal.ControlFont(t, Large)), style.LineHeight(1.5), style.FontWeight(600), style.TextColor(style.Palette.Text), style.Grow(1))
					})
					// 内容：左右 24px。超过可用高度时正文内部滚动；antd 是 wrap 整体
					// 滚动，这里保留头/脚固定，保证长正文时操作按钮仍可点到。
					scroll := ui.ScrollView().Style(style.Width(style.Fill), style.MaxHeight(bodyMax), style.Shrink(1))
					scroll.Children(func() {
						content := ui.Column().Style(style.Width(style.Fill), style.Padding(0, t.Space(6)), style.Gap(t.Space(2)))
						content.Children(body)
					})
				}
				// 底部操作区。
				foot := ui.Row().Style(style.Width(style.Fill), style.Padding(t.Space(3), t.Space(6), t.Space(5), t.Space(6)), style.Gap(t.Space(2)), style.Justify(style.End))
				foot.Children(func() {
					if cfg.showCancel {
						Button(cfg.cancelText, OnClick(func() {
							userClose.Set(true)
							open.Set(false)
						}))
					}
					okOpts := []ControlOption{Primary()}
					if cfg.dangerOk {
						okOpts = append(okOpts, Danger())
					}
					okOpts = append(okOpts, OnClick(func() {
						okClosing.Set(true)
						open.Set(false)
						if cfg.onOk != nil {
							cfg.onOk()
						}
						// onOk 把 open 置回 true 保持打开（受控语义）时，清掉 OK 标记。
						if open.Peek() {
							okClosing.Set(false)
						}
					}))
					Button(cfg.okText, okOpts...)
				})
			})
		})
	})
	return host
}

// MessageOption 定制 Message。
type MessageOption func(*messageConfig)

type messageConfig struct {
	typ     Status
	key     string
	timeout time.Duration
}

// MessageType 消息类型（决定图标与色调），语义常量见 Status。
func MessageType(typ Status) MessageOption {
	return func(c *messageConfig) { c.typ = typ }
}

// MessageKey 消息标识（antd message 的 key）：相同 key 的消息会就地更新
// 而不是叠加；配合 MessageDismiss 可手动关闭，配合再次 Message 可实现
// 「上传中 → 上传完成」的就地更新。缺省时用单调递增序号。
func MessageKey(key string) MessageOption {
	return func(c *messageConfig) { c.key = key }
}

// MessageDuration 显示时长（默认 3 秒，同 antd message；负数表示常驻直到
// 手动关闭；0 等价于不传，落回默认 3 秒——与负数语义不同，勿混淆）。
func MessageDuration(d time.Duration) MessageOption {
	return func(c *messageConfig) { c.timeout = d }
}

// toastSeq 单调递增的 Toast 序号：调用方未指定 key 时避免「同文案互相
// 覆盖」（此前 ID 直接用文案，两条「已保存」会顶掉彼此）。UI 线程使用。
var toastSeq uint64

// Message 轻提示（antd message）：窗口顶部居中短暂出现的全局消息，白底胶囊 +
// 语义色图标（success / warning / error / info）：
//
//	ant.Message("已保存", ant.MessageType(ant.StatusSuccess))
//	ant.Message("上传中…", ant.MessageKey("upload")) // 就地更新 / MessageDismiss
//
// 返回该条提示的 key（发送后可用于 MessageDismiss 精确关闭；未指定 MessageKey 时
// 为自动分配的单调序号）。Message 是命令式的「发送一次」：请在事件回调里调用，
// 不要在 view 顶层调用（MyGo 1.0 的视图只执行一次，构建时调用同样只会弹一条）。
func Message(text string, opts ...MessageOption) string {
	c := ui.Current()
	cfg := &messageConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	id := cfg.key
	if id == "" {
		toastSeq++
		id = strconv.FormatUint(toastSeq, 10)
	}
	// antd 6.7.2 message 默认 3 秒（useMessage.js DEFAULT_DURATION = 3）。
	if cfg.timeout == 0 {
		cfg.timeout = 3 * time.Second
	}
	c.AddToast(ui.Toast{ID: id, Title: text, Type: string(cfg.typ), Timeout: cfg.timeout})
	return id
}

// MessageDismiss 手动关闭一条 Message / Notify（antd message.destroy(key)）；
// key 为发送时的 MessageKey / NotifyKey 或 Message / Notify 的返回值。
// 空串等价于 MessageDismissAll（关闭全部提示）。
func MessageDismiss(key string) {
	c := ui.Current()
	c.CloseToast(key)
}

// MessageDismissAll 关闭全部 Message / Notify。
func MessageDismissAll() { c := ui.Current(); c.CloseToast("") }

// antToastViewport 渲染窗口内的 MyGo 轻提示（AddToast），外观对齐 antd message /
// notification：顶部居中、白底、圆角 8、二级阴影、内边距 9px 12px、16px 语义色图标 +
// 8px 间距、14px 文字。有描述时标题加粗、描述用次要文字色（antd notification），
// 有操作按钮时在右侧渲染文字按钮，点击执行 OnAction 并关闭该条。
// 按 MyGo 1.0 的 ToastViewportBase(viewport, toast) 签名：viewport 给提示列定位与
// 间距，toast 每次为一条提示（ToastParts）搭建内容。由 Apply 调用一次，所有使用
// ant 主题的应用自动获得。
func antToastViewport() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.ToastViewportBase(func(viewport ui.Element) {
		// 提示层的根铺满窗口：视口本身不拦截指针，否则即使没有 toast，顶部
		// 一段（视口内边距）也会挡住页面首行点击；PassThrough 只让视口自身
		// 透传，toast 子项仍正常接收点击 / 悬停。
		// 左右 24px 内边距 + 子项 MaxWidth 100%：对齐 antd 6 message notice
		// `maxWidth: calc(100vw - 48px)`，长文案在窗口内换行而不是溢出/截断。
		viewport.Style(
			style.Padding(t.Space(2), t.Space(6)),
			style.Align(style.Center),
			style.Justify(style.Start),
			style.Gap(t.Space(2)),
		).PassThrough(true)
	}, func(msg ui.ToastParts) {
		msg.Root.Style(
			style.Direction(style.Horizontal),
			style.Gap(t.Space(2)),
			style.Padding(t.Space(2.25), t.Space(3)),
			style.Radius(internal.ControlRadius(t, Large)),
			style.Background(style.Palette.Surface),
			style.BorderWidth(1),
			style.BorderColor(internal.BorderSecondary(t)),
			style.Shadow(style.BoxShadow{X: 0, Y: t.Space(1.5), Blur: t.Space(4), Spread: 0, Color: internal.PanelShadow(t)}),
			style.Align(style.Center),
			style.MaxWidth(style.Percent(100)),
			// antd 6.7.2 Message 复用 rc-notification top 布局：从
			// translateY(-64px)+opacity 0 进入，退场回到同一偏移并淡出。
			// antd 共享 notice 样式覆盖 rc 默认 300ms，给 transform/inset/
			// clip-path/opacity 200ms motionEaseInOut；MyGo Toast 的 For
			// 有 Exit，可保留这张卡到 200ms 退场完成再卸载。
			ui.Animate(&ui.Transition{
				Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseAntdInOut},
				Pose:      true,
				Opacity:   true,
			}),
			style.Enter(style.Pose(style.Transform{Y: -t.Space(16)}), style.Opacity(0)),
			style.Exit(style.Pose(style.Transform{Y: -t.Space(16)}), style.Opacity(0)),
		)
		msg.Root.Children(func() {
			// 语义色图标（antd message 的 CheckCircleOutlined 等）。
			color, typ := style.Palette.Accent, StatusInfo
			switch msg.Type {
			case string(StatusSuccess):
				color, typ = style.Palette.Success, StatusSuccess
			case string(StatusError):
				color, typ = style.Palette.Danger, StatusError
			case string(StatusWarning):
				color, typ = style.Palette.Warning, StatusWarning
			}
			alertGlyph(typ, color, t.Space(4))
			if msg.Description == "" {
				// 不设 SingleLine：长消息按 antd 允许换行，不再以省略号丢内容。
				ui.Text(msg.Title).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize))
			} else {
				col := ui.Column().Style(style.Shrink(1), style.Gap(t.Space(0.5)))
				col.Children(func() {
					ui.Text(msg.Title).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize), style.FontWeight(600))
					ui.Text(msg.Description).Style(style.TextColor(style.Palette.TextMuted), style.FontSize(t.FontSize))
				})
			}
			if msg.Action != "" {
				Button(msg.Action, ButtonText(), Size(Small), OnClick(func() {
					if msg.OnAction != nil {
						msg.OnAction()
					}
					msg.Dismiss()
				}))
			}
		})
	})
}

// NotifyOption 定制 Notify。
type NotifyOption func(*notifyConfig)

type notifyConfig struct {
	typ         Status
	key         string
	timeout     time.Duration
	description string
	action      string
	onAction    func()
}

// NotifyType 通知类型（语义常量见 Status）。
func NotifyType(typ Status) NotifyOption {
	return func(c *notifyConfig) { c.typ = typ }
}

// NotifyDescription 通知的补充描述（次要文字色，可省略——一行提示不要传它）。
func NotifyDescription(s string) NotifyOption {
	return func(c *notifyConfig) { c.description = s }
}

// NotifyKey 通知标识（antd notification 的 key）：相同 key 的通知就地更新；
// 缺省时用单调递增序号。
func NotifyKey(key string) NotifyOption {
	return func(c *notifyConfig) { c.key = key }
}

// NotifyDuration 通知显示时长（默认 4 秒；负数表示常驻）。
func NotifyDuration(d time.Duration) NotifyOption {
	return func(c *notifyConfig) { c.timeout = d }
}

// NotifyAction 通知上的操作按钮（antd notification 的 btn）。
func NotifyAction(text string, fn func()) NotifyOption {
	return func(c *notifyConfig) { c.action, c.onAction = text, fn }
}

// Notify 通知（antd notification 的轻量形态）：与 Message 同在窗口顶部居中自动消失，
// 可带描述与操作按钮（描述用次要文字色，按钮点击后执行回调并关闭该条）。
// 一行提示直接给文案，需要补充说明再加 NotifyDescription：
//
//	ant.Notify("这是一个错误", ant.NotifyType(ant.StatusError))
//	ant.Notify("部署完成", ant.NotifyDescription("v0.3.1 已上线"),
//	    ant.NotifyAction("查看", app.openLog))
//
// 需要右上角常驻、受控关闭的通知卡片请用 Notification。
//
// 返回该条通知的 key（语义同 Message：可用于 MessageDismiss / NotifyKey 就地更新）。
func Notify(title string, opts ...NotifyOption) string {
	c := ui.Current()
	cfg := &notifyConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	id := cfg.key
	if id == "" {
		toastSeq++
		id = strconv.FormatUint(toastSeq, 10)
	}
	c.AddToast(ui.Toast{
		ID:          id,
		Title:       title,
		Description: cfg.description,
		Action:      cfg.action,
		OnAction:    cfg.onAction,
		Type:        string(cfg.typ),
		Timeout:     cfg.timeout,
	})
	return id
}

// ProgressOption 定制 Progress。
type ProgressOption func(*progressConfig)

type progressConfig struct {
	showText        bool
	status          Status
	statusSet       bool // 显式设置过状态；否则 value ≥ 100 自动进入 success（antd）
	value           *ui.Signal[float64]
	steps           int
	stepsGapDIP     float32 // ProgressCircle steps 段尾间隔 DIP；默认2.4
	stepsGapSet     bool
	align           ProgressAlignKind
	infoPos         ProgressPositionKind
	height          float32  // 线形轨道高度（主题单位）；0 用默认 2 = 8px
	size            SizeKind // ProgressSize 预设；Small 为 antd size="small"，其余按默认
	sizeDIP         float32  // ProgressSizeDIP 数值 size（同时给宽高/直径），0 未设
	sizeDIPSet      bool
	sizeWidth       float32 // ProgressSizePairDIP 的 [width,height]（0 表示该维用默认）
	sizeHeight      float32
	sizePairSet     bool
	format          func(int) string
	format2         func(int, int) string // antd format(percent, successPercent) 双参形式
	stroke          style.Color
	strokeSet       bool
	strokeColors    []style.Color
	strokeColorsSet bool
	strokeGradient  ui.LinearGradient
	gradientSet     bool
	rail            style.Color
	railSet         bool
	success         float64
	successOn       bool
	sucColor        style.Color
	sucColorOn      bool
}

// ProgressAlignKind 进度数值的水平对齐（antd percentPosition.align）。
type ProgressAlignKind string

const (
	ProgressAlignStart  ProgressAlignKind = "start"
	ProgressAlignCenter ProgressAlignKind = "center"
	ProgressAlignEnd    ProgressAlignKind = "end"
)

// ProgressPositionKind 进度数值在轨道内部还是外部（antd percentPosition.type）。
type ProgressPositionKind string

const (
	ProgressPositionOuter ProgressPositionKind = "outer"
	ProgressPositionInner ProgressPositionKind = "inner"
)

// ProgressPercentPosition 设置线形进度数值的位置（antd percentPosition）：
// align 为 start / center / end，placement 为 outer（轨道外）或 inner（填充
// 轨道内）。默认 end + outer。outer 的 start 把数值放在轨道左侧、end 在
// 右侧，center 把数值居中放在轨道下方（间距 4px）。inner 使用白色百分比
// 文字（即使 success / error 也显示百分比而非状态徽标），文字沿填充区按
// align 对齐；分段 Progress 只沿用 inner 强制文字的规则，布局不由它改变；
// ProgressCircle 不接受布局改变（inner 仅使状态成功/失败时仍显示百分比）。
// 轨道内文字拥挤时可配 ProgressHeight 加高轨道；0–100 的百分比仍即时更新。
func ProgressPercentPosition(align ProgressAlignKind, placement ProgressPositionKind) ProgressOption {
	return func(c *progressConfig) {
		c.align = align
		c.infoPos = placement
	}
}

// ProgressHeight 设置线形 Progress 的轨道高度，单位为主题间距（t.Space），
// 默认 2（标准档 8px）。只影响线形（连续与分段）的轨道高度，不改变宽度；
// ProgressCircle 忽略此选项。antd 默认 8px 的轨道放内嵌文字会裁切，内部
// 百分比（ProgressPositionInner）可配 ProgressHeight(5)（20px）等高度。
func ProgressHeight(units float32) ProgressOption {
	return func(c *progressConfig) { c.height = units }
}

// ProgressSize 设置 antd Progress 的预设尺寸（antd Progress size 的
// small / medium 子集）。Small：线形轨道高 6px、百分比文字 12px；Steps
// 每段 2×8；Circle 直径 60、中心文字 15px，成功/失败状态图标为文字字号的
// 14/12 倍（antd circleIconFontSize；Small 请求 17.5 DIP、默认 28 DIP）。
// Middle/零值保持 antd 默认：线形 8px 高 / 14px 文字，Steps 14×8，Circle
// 120 直径 / 24px 文字。antd 6.7.2 的 ProgressSize 类型不包含 large，本库
// 对 Large 与未知值也按默认中档处理（与 antd 运行时回退一致）。手动
// ProgressHeight 的线形高度优先于 Small 预设。
func ProgressSize(s SizeKind) ProgressOption {
	return func(c *progressConfig) {
		c.size = s
		c.sizeDIP, c.sizeDIPSet = 0, false
		c.sizeWidth, c.sizeHeight, c.sizePairSet = 0, 0, false
	}
}

// ProgressSizeDIP 设置 antd Progress 的数值尺寸（裸 DIP；对应 size 的
// number 形式），并覆盖此前的 ProgressSize 预设。线形同时把总宽度与轨道
// 高度设为该值；分段 Steps 把每段宽和段高都设为该值；Circle 设为正方形
// 直径，中心文字按直径×0.15+6 缩放（取整，保持 DirectWrite 清晰），状态
// 图标再乘 t.FontSize/12（antd fontSize/fontSizeSM em）；圆环线宽为 antd
// Circle 的 max(3, 直径×0.06) DIP（默认直径 120
// 即 7.2 DIP；Small 60 为 3.6 DIP），不再是固定的 6 DIP。Circle 直径
// ≤20 时按 antd smallCircle 隐藏中心文字/状态图标（上游额外包装 Tooltip，
// 本库不另包提示）。dip≤0 清除数值尺寸并恢复默认（Middle）；传本选项后再传
// ProgressSize 或 ProgressSizePairDIP 会覆盖它。
func ProgressSizeDIP(dip float32) ProgressOption {
	return func(c *progressConfig) {
		c.size = Middle
		c.sizeWidth, c.sizeHeight, c.sizePairSet = 0, 0, false
		if dip > 0 {
			c.sizeDIP, c.sizeDIPSet = dip, true
		} else {
			c.sizeDIP, c.sizeDIPSet = 0, false
		}
	}
}

// ProgressSizePairDIP 设置 antd Progress 的 [width,height]（或
// {width,height}）尺寸，裸 DIP；只作用于线形与 Steps，并按 antd 的提示
// 不接受数组/对象的 Circle 忽略（Circle 用 ProgressSizeDIP 或预设）。对
// 连续线形：width>0 固定整条进度占位宽度；width≤0 保持默认填满可用宽度。
// 对 Steps：width>0 为每段宽度，width≤0 用默认 14 DIP。height>0 覆盖
// 轨道或段高且优先于 ProgressHeight；height≤0 沿用 ProgressHeight 或默认
// 高度。它会清除此前 ProgressSizeDIP / ProgressSize 设置；
// 后传其中任一又会覆盖本选项。与 antd 一样宽度只接受数值，不支持百分比
// 等 CSS 字符串。
func ProgressSizePairDIP(width, height float32) ProgressOption {
	return func(c *progressConfig) {
		c.size = Middle
		c.sizeDIP, c.sizeDIPSet = 0, false
		c.sizeWidth, c.sizeHeight, c.sizePairSet = width, height, true
	}
}

// ProgressFormat 设置进度文字的单参模板（antd format 的简化版，只传取整后
// 的百分比；需要第二参 successPercent 请用 ProgressFormatWithSuccess）。
// 默认是 "%d%%"；fn 接收本库钳制并四舍五入到
// 0–100 的整数，返回要显示的完整文案。按 antd 规则，传了自定义模板后即使
// success / error 也显示该文字（线形外置文字会跟随状态色；不再切状态徽标），
// inner 与 Circle 同步使用该文案。传 nil 恢复默认模板。fn 会在目标值变化时
// 按 ProgressValue 的即时值调用，不由宽度动画驱动。
func ProgressFormat(fn func(int) string) ProgressOption {
	return func(c *progressConfig) {
		c.format = fn
		c.format2 = nil
	}
}

// ProgressFormatWithSuccess 设置 antd format(percent, successPercent) 的
// 双参版本：percent 是当前进度钳制到0–100并四舍五入的整数，successPercent
// 是 ProgressSuccess 的 success 值按同规则取整（未传 ProgressSuccess 时为0；
// 超出0–100同样钳制）。线形、inner、Steps 与 Circle 共用该文案；传了自定义
// 格式后 success/error 也显示文字而不切状态徽标。与 ProgressFormat 共用同一
// 模板槽：后调用者覆盖前者；传 nil 恢复默认 "%d%%"。
func ProgressFormatWithSuccess(fn func(percent, successPercent int) string) ProgressOption {
	return func(c *progressConfig) {
		c.format = nil
		c.format2 = fn
	}
}

// ProgressStrokeColor 设置进度填充的自定义实色（antd strokeColor 的实色
// 子集）：覆盖 default / success / error 状态色，连续线形、分段点亮段与
// Circle 进度弧都生效，状态徽标/文字色仍按状态语义。传零值恢复主题色。
// Steps 的逐段数组色用 ProgressStrokeColors，连续线形渐变用
// ProgressStrokeGradient；success.strokeColor 的实色由 ProgressSuccessColor
// 支持（antd SuccessProps 该字段类型为 string，无渐变形式）。线形 inner 在浅色
// 自定义轨道上会按 antd 的 indicator-bright 规则改用黑色 45% 文字，保证
// 白色百分比不会消失；active 扫光与 300ms 过渡仍照常工作。后调用的
// ProgressStrokeColors 或 ProgressStrokeGradient 会覆盖此处单色，反之亦然。
func ProgressStrokeColor(color style.Color) ProgressOption {
	return func(c *progressConfig) {
		c.stroke, c.strokeSet = color, color.IsSet()
		c.strokeColors, c.strokeColorsSet = nil, false
		c.strokeGradient, c.gradientSet = ui.LinearGradient{}, false
	}
}

// ProgressStrokeColors 设置 antd strokeColor 的数组形式：Steps 第 i 段点亮时
// 用 colors[i]（未点亮的段仍用 ProgressRailColor/默认 rail）；数组短于段数或
// 某项为零值时，该段回退主题的 default/状态色，与 antd 未指定内联
// backgroundColor 时走默认 class 一致。连续线形与 Circle 按 antd 的
// strokeColorNotArray=strokeColor[0] 规则只取首个有效色（数组首项为零值时
// 回退状态色）。传空数组等价恢复默认状态色。会复制切片，之后修改原切片
// 不影响已构建控件。与 ProgressStrokeColor / ProgressStrokeGradient 共用
// 同一槽，后调用者覆盖。
func ProgressStrokeColors(colors []style.Color) ProgressOption {
	copied := append([]style.Color(nil), colors...)
	return func(c *progressConfig) {
		c.strokeColors, c.strokeColorsSet = copied, true
		c.stroke, c.strokeSet = style.Color{}, false
		c.strokeGradient, c.gradientSet = ui.LinearGradient{}, false
	}
}

// ProgressStrokeGradient 设置连续线形 Progress 的线性渐变填充（antd
// strokeColor 渐变对象的 MyGo 形式）。传入 ui.LinearGradient：From / To
// 或 Stops 给色，Angle 是 MyGo 的角度（顺时针从向上起算；与 antd 默认
// "to right" 等价的是 Angle:90）。渐变铺在填充块自身的宽度上，因此 40%
// 时终点色落在当前填充右端而非整条轨道末端，与 antd Line 对 track 内联
// linear-gradient 的行为一致；ProgressValue 宽度动画会持续重算填充宽，
// 渐变随之伸缩。与 ProgressStrokeColor / ProgressStrokeColors 共用槽，
// 后调用者覆盖；调用时会复制 Stops，之后修改入参不影响已构建控件。
// From/To 未设置时回退主题 Accent；Stops 优先于 From/To。
// 连续线形与连续 Circle 使用渐变：Circle 把同一 Stops 从圆顶（0）顺时针
// 铺满一整圈，对应 antd conic-gradient(from 0deg) 的渐变取色，并像 antd
// 一样把渐变弧的线帽切为 butt；Circle 的 Angle 不参与（圆环只有整圈
// conic 映射）。Steps 按 antd strokeColorNotGradient 忽略渐变、沿用状态色。
// Circle 同时使用 ProgressSuccess 双弧时，本轮保留既有成功色/主色实弧，
// 不把渐变叠进成功分段。线形 inner 的 indicator-bright 取首个有效渐变色
// 判断亮度。
func ProgressStrokeGradient(g ui.LinearGradient) ProgressOption {
	copied := g
	if len(g.Stops) > 0 {
		copied.Stops = append([]ui.GradientStop(nil), g.Stops...)
	}
	return func(c *progressConfig) {
		c.strokeGradient, c.gradientSet = copied, true
		c.stroke, c.strokeSet = style.Color{}, false
		c.strokeColors, c.strokeColorsSet = nil, false
	}
}

// ProgressRailColor 设置未完成轨道的自定义实色（antd railColor，旧名
// trailColor 不另设）：连续线形/Circle 的 rail 与分段 Steps 的未点亮段
// 同步使用；传零值恢复主题默认。不影响已完成填充或 active 高光。
func ProgressRailColor(color style.Color) ProgressOption {
	return func(c *progressConfig) {
		c.rail, c.railSet = color, color.IsSet()
	}
}

// ProgressSuccess 叠一段成功色（antd success.percent）；成功绿默认取主题
// Success，可用 ProgressSuccessColor 覆盖；success 为 0–100（钳制）。
// 线形与 Circle 的 antd 6.7.2 语义不同，本库都按实际实现对齐：
//   - 线形：success 轨嵌在当前完成 track 内，宽度是当前填充的
//     successPercent%，整条轨道是 value%×successPercent%。Progress(60,
//     ProgressSuccess(30)) 的绿色段占当前填充30%、整轨约18%，蓝段到60%。
//   - Circle：@rc-component/progress 把 [success, percent-success] 画成
//     从 12 点开始的绝对弧：成功弧 0→success%，剩余弧 success→percent%
//     （蓝/剩余色在后并覆盖圆帽）；success 可超过当前 percent。
//
// Steps 不使用 success（与 antd Steps 一致）。ProgressValue 的 300ms 动画
// 中线形成功段随填充按比例伸缩、Circle 的成功弧固定而剩余弧平滑延长。
func ProgressSuccess(percent float64) ProgressOption {
	return func(c *progressConfig) {
		c.success, c.successOn = percent, true
	}
}

// ProgressSuccessColor 设置 ProgressSuccess 成功段/成功弧的实色（antd
// success.strokeColor）；零值恢复主题 Success。它不改变整体 status 或
// 剩余进度填充的自定义色。
func ProgressSuccessColor(color style.Color) ProgressOption {
	return func(c *progressConfig) {
		c.sucColor, c.sucColorOn = color, color.IsSet()
	}
}

// ProgressShowText 是否显示条尾百分比（antd showInfo，默认显示）；Progress 与
// ProgressCircle 共用。
func ProgressShowText(b bool) ProgressOption { return func(c *progressConfig) { c.showText = b } }

// ProgressActive 把线形进度条设为 antd 的 active 状态：在已填充的轨道上每
// 2.4s 扫过一道容器色高光（EaseOutQuint，infinite）。value≥100 也保持 active
// 而非自动 success；进度值与日志文字不受影响。ProgressCircle 无 active 条纹
// （antd 的 active 规则只作用于 line track::after），传此选项只改状态。
func ProgressActive() ProgressOption {
	return func(c *progressConfig) { c.status, c.statusSet = progressStatusActive, true }
}

const progressStatusActive Status = "active"

// ProgressSteps 把 Progress 渲染成 n 段分段进度（antd steps）：线形每段
// 14×8、间隔2，按 round(n × value / 100) 点亮前几段；ProgressCircle 则画 n
// 段等角环弧、butt 端帽，不画连续底轨（默认按 antd gap=2 折算为2.4 DIP，可
// 用 ProgressStepsGapDIP 调整）。n≤0 时保持连续进度。与 ProgressValue 联用时
// 线形按300ms宽度过渡逐段亮灭；Circle 点亮段固定角度，颜色按300ms过渡，单
// 段状态色随 success / error 变化。Circle 与 ProgressSuccess 同用时按
// rc-progress 的 percentArray[1]（value-successPercent，钳制0）计算分段进度，
// 不画成功弧；Steps 不叠加线形 continuous track 的 ProgressActive 扫光。
func ProgressSteps(n int) ProgressOption {
	return func(c *progressConfig) { c.steps = n }
}

// ProgressStepsGapDIP 设置 ProgressCircle 各分段尾部的间隔（DIP；传0无间隔，
// 负数按0）。默认2.4 DIP，对应 antd steps 未写 gap 时 rc-progress 的
// gap=2 在120px圆上的实际像素（2×120/100）。仅对 ProgressSteps(n>0) 的
// ProgressCircle 生效，线形 Steps 与连续圆环忽略。
func ProgressStepsGapDIP(dip float32) ProgressOption {
	return func(c *progressConfig) {
		if dip < 0 {
			dip = 0
		}
		c.stepsGapDIP, c.stepsGapSet = dip, true
	}
}

// ProgressValue 把进度值绑定到信号（0–100）。提供后以信号为值来源并忽略位置
// 参数 value（可传 0 作为初值占位）；百分比与状态标签按目标值即刻更新，线形
// 填充宽度与轨道色、环形进度弧按 antd 的 300ms 过渡平滑推进。信号不可为 nil。
//
//	progress := ui.NewSignal(float64(68))
//	ant.Progress(0, ant.ProgressValue(progress))
func ProgressValue(v *ui.Signal[float64]) ProgressOption {
	return func(c *progressConfig) { c.value = v }
}

// progressClamp 把进度值钳制到 antd 的 0–100。
func progressClamp(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

// progressStartValue 是构建时的值：有信号绑定用信号当前值，否则用静态 value。
func progressStartValue(cfg *progressConfig, value float64) float64 {
	if cfg.value != nil {
		return cfg.value.Peek()
	}
	return value
}

// progressRead 在样式/绘制回调里读当前值：绑定信号时订阅变化，静态时恒为 value。
func progressRead(cfg *progressConfig, value float64) func() float64 {
	if cfg.value != nil {
		return cfg.value.Get
	}
	return func() float64 { return value }
}

// progressLineColor 是线形轨道的状态色：默认主色，显式 success/error 或
// 自动达成 100 的 success 用语义色。
func progressLineColor(cfg *progressConfig, value float64) style.Color {
	if color, ok := progressPrimaryStroke(cfg); ok {
		// antd 的 strokeColor 写在 track 内联 background 上，会覆盖
		// status-exception/success 的 CSS 状态色。
		return color
	}
	switch progressStatus(cfg, value) {
	case StatusSuccess:
		return style.Palette.Success
	case StatusError:
		return style.Palette.Danger
	}
	return style.Palette.Accent
}

// progressPrimaryStroke 取连续 Line/Circle 的 strokeColor：数组按 antd
// strokeColorNotArray 只认第一项；单色用 ProgressStrokeColor。返回的
// ok=false 表示没有有效自定义色，应回退当前状态色。
func progressPrimaryStroke(cfg *progressConfig) (style.Color, bool) {
	if cfg.strokeColorsSet {
		if len(cfg.strokeColors) > 0 && cfg.strokeColors[0].IsSet() {
			return cfg.strokeColors[0], true
		}
		return style.Color{}, false
	}
	if cfg.strokeSet {
		return cfg.stroke, true
	}
	return style.Color{}, false
}

// progressLineGradient 返回线形 Progress 的有效渐变与用于 inner 文字的
// 首个有效颜色（与 antd 取 Object.values(strokeColor)[0] 同向近似）：
// Stops 非空时取首项颜色、优先于 From/To（同 antd handleGradient 的 rest
// 分支）；否则缺省的 From/To 回退当前主题 Accent（antd 缺省分别回退
// presetPrimaryColors.blue）。渐变的 Stops 已是 Options 时复制的切片。
func progressLineGradient(cfg *progressConfig) (ui.LinearGradient, style.Color, bool) {
	if !cfg.gradientSet {
		return ui.LinearGradient{}, style.Color{}, false
	}
	g := cfg.strokeGradient
	if len(g.Stops) > 0 {
		first := style.Color{}
		for _, st := range g.Stops {
			if st.Color.IsSet() {
				first = st.Color
				break
			}
		}
		return g, first, true
	}
	if !g.From.IsSet() {
		g.From = style.Palette.Accent
	}
	if !g.To.IsSet() {
		g.To = style.Palette.Accent
	}
	return g, g.From, true
}

// progressCircleGradient 把 ProgressStrokeGradient 的线性描述转成 Circle 的
// 整圈 conic：antd 的 Circle 梯度是 getPtgColors 的百分比 stops 加到
// conic-gradient(from 0deg)（以及被 conic 覆盖的 linear 底层）；这里复用
// progressLineGradient 已解析的 From/To 缺省与 Stops 优先级，将无 Stops 的
// 两端映射至 At=0/1。Angle 不参与 Circle；Oklab 跟随用户传入的渐变。
func progressCircleGradient(cfg *progressConfig) (ui.ConicGradient, bool) {
	g, _, ok := progressLineGradient(cfg)
	if !ok {
		return ui.ConicGradient{}, false
	}
	stops := g.Stops
	if len(stops) == 0 {
		stops = []ui.GradientStop{{Color: g.From, At: 0}, {Color: g.To, At: 1}}
	}
	return ui.ConicGradient{Stops: stops, Oklab: g.Oklab}, true
}

// progressStatus 生效的状态：未显式设置时 value ≥ 100 自动为 success（antd）。
func progressStatus(cfg *progressConfig, value float64) Status {
	if !cfg.statusSet && value >= 100 {
		return StatusSuccess
	}
	return cfg.status
}

// statusBadge 线形进度条的状态图标：实心圆 + 白色勾 / 叉（CheckCircleFilled /
// CloseCircleFilled），14px。图标固定白色（与 alertGlyph 一致）：暗色主题下
// t.Surface 是深色，用它会在语义色底上画出深色勾叉。
func statusBadge(ok bool, color style.Color, size SizeKind) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	diameter, glyphSize := t.Space(3.5), t.Space(2)
	if size == Small {
		diameter, glyphSize = t.Space(3), t.Space(1.75) // antd Progress small 图标 12px
	}
	ui.Box().Style(style.Width(diameter), style.Height(diameter), style.Radius(diameter/2), style.Background(color), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
		glyph := Check
		if !ok {
			glyph = Close
		}
		Icon(glyph, IconSizeDIP(glyphSize), IconColor(white))
	})
}

// Progress 线形进度条（antd Progress）。value 0–100（超出部分按 0 / 100 截断；
// 与原生 ui.Progress 取 0..1、负值表示活动条不同）：
//
//	ant.Progress(68)
func Progress(value float64, opts ...ProgressOption) ui.Element {
	c := ui.Current()
	cfg := &progressConfig{showText: true}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	if cfg.align != ProgressAlignStart && cfg.align != ProgressAlignCenter {
		cfg.align = ProgressAlignEnd
	}
	if cfg.infoPos != ProgressPositionInner {
		cfg.infoPos = ProgressPositionOuter
	}
	heightUnits := cfg.height
	if heightUnits <= 0 {
		heightUnits = 2
		if cfg.size == Small && cfg.steps <= 0 {
			heightUnits = 1.5 // antd Progress small：线形 6px（默认 8）
		}
	}
	t := ui.Untrack(c.Theme)

	initial := progressStartValue(cfg, value)
	read := progressRead(cfg, value)
	frac := progressClamp(initial) / 100
	// 状态色（antd status）：成功绿 / 异常红 / 默认主色。轨道用浅填充色。
	barColor := progressLineColor(cfg, initial)
	lineGradient, _, gradientOn := progressLineGradient(cfg)
	// antd 线形 track 的 `transition: all 300ms motionEaseInOutCirc`：
	// 宽度与背景色一起过渡。静态 Progress 不建动画，保持原有布局与像素；
	// 只有绑定 ProgressValue 时才按目标值推动这两个属性。
	var pctAnim *ui.Animated
	var colorAnim *ui.AnimatedColor
	if cfg.value != nil {
		motion := ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseInOutCirc}
		pctAnim = ui.NewAnimated(float32(progressClamp(initial)), motion)
		ui.Watch(func() float64 {
			return float64(progressClamp(read()))
		}, func(next, _ float64) {
			pctAnim.Set(float32(next))
		})
		colorAnim = ui.AnimateColorTo(func() style.Color {
			return progressLineColor(cfg, read())
		}, motion)
	}

	// antd 线形进度条默认高 8px（= Space(2)）；ProgressHeight 可按主题单位加高。
	h := t.Space(heightUnits)
	// antd getSize 的数值/数组覆盖：数值 size 同时给宽高；数组的 width 给
	// 连续线形总宽或 Steps 每段宽，height 覆盖轨道/段高。显式高度优先于
	// ProgressHeight 与 Small 预设；宽度 ≤0 保持该形态的默认布局。
	if cfg.sizeDIPSet {
		h = cfg.sizeDIP
	} else if cfg.sizePairSet && cfg.sizeHeight > 0 {
		h = cfg.sizeHeight
	}
	lineWidthDIP := float32(0)
	if cfg.sizeDIPSet {
		lineWidthDIP = cfg.sizeDIP
	} else if cfg.sizePairSet && cfg.sizeWidth > 0 {
		lineWidthDIP = cfg.sizeWidth
	}
	innerLine := cfg.infoPos == ProgressPositionInner && cfg.steps <= 0
	centerOuter := cfg.steps <= 0 && cfg.infoPos == ProgressPositionOuter && cfg.align == ProgressAlignCenter
	indicator := func() {
		if !cfg.showText {
			return
		}
		if cfg.value != nil {
			ui.Dynamic(func() { progressLineIndicator(t, cfg, read()) })
		} else {
			progressLineIndicator(t, cfg, initial)
		}
	}
	track := func() {
		if cfg.steps > 0 {
			stepWidth := t.Space(3.5)
			if cfg.size == Small {
				stepWidth = t.Space(0.5) // antd Progress small Steps：每段 2px
			}
			if cfg.sizeDIPSet {
				stepWidth = cfg.sizeDIP
			} else if cfg.sizePairSet && cfg.sizeWidth > 0 {
				stepWidth = cfg.sizeWidth
			}
			segments := ui.Row().Style(style.Gap(t.Space(0.5)), style.Height(h), style.Align(style.Center))
			segments.Children(func() {
				for i := 0; i < cfg.steps; i++ {
					idx := i
					segColor := func() style.Color { return progressSegmentColor(t, cfg, read(), idx) }
					if cfg.value != nil {
						anim := ui.AnimateColorTo(segColor, ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS})
						ui.Box().Style(style.Width(stepWidth), style.Height(h), style.Background(func() style.Color { return anim.Get() }))
					} else {
						ui.Box().Style(style.Width(stepWidth), style.Height(h), style.Background(segColor()))
					}
				}
			})
			return
		}
		railColor := style.Palette.SurfacePressed
		if cfg.railSet {
			railColor = cfg.rail
		}
		trackAttrs := []style.Attr{style.Height(h), style.Radius(h), style.Background(railColor)}
		if centerOuter {
			trackAttrs = append(trackAttrs, style.Width(style.Fill))
		} else {
			trackAttrs = append(trackAttrs, style.Grow(1))
		}
		rail := ui.Row().Style(trackAttrs...)
		rail.Children(func() {
			newFill := func(inner bool) ui.Element {
				attrs := []style.Attr{style.Height(h), style.Radius(h)}
				if inner {
					attrs = append(attrs, style.Align(style.Center))
				}
				return ui.Row().Style(attrs...)
			}
			if pctAnim != nil {
				fill := newFill(innerLine)
				fill.Style(style.Width(func() float32 {
					return rail.Size().Get().Width * pctAnim.Get() / 100
				}))
				if gradientOn {
					fill.Style(ui.GradientFill(lineGradient))
				} else {
					fill.Style(style.Background(func() style.Color { return colorAnim.Get() }))
				}
				if innerLine {
					fill.Children(indicator)
					fill.Style(style.MinWidth(func() float32 {
						return progressInnerMinWidth(t, cfg, read())
					}))
				}
				progressSuccessSegment(cfg, fill)
				if cfg.status == progressStatusActive {
					progressActiveStripe(fill)
				}
			} else if frac > 0 || innerLine {
				fill := newFill(innerLine)
				fill.Style(style.Basis(style.Percent(float32(frac * 100))))
				if gradientOn {
					fill.Style(ui.GradientFill(lineGradient))
				} else {
					fill.Style(style.Background(barColor))
				}
				if innerLine {
					fill.Children(indicator)
					fill.Style(style.MinWidth(progressInnerMinWidth(t, cfg, initial)))
				}
				progressSuccessSegment(cfg, fill)
				if cfg.status == progressStatusActive {
					progressActiveStripe(fill)
				}
			}
		})
	}
	if cfg.steps > 0 {
		// antd steps 不使用 percentPosition 的水平布局；数值仍排在分段轨道后。
		row := ui.Row().Style(style.Gap(t.Space(2)), style.Align(style.Center))
		row.Children(func() {
			track()
			indicator()
		})
		return row
	}
	if innerLine {
		row := ui.Row().Style(style.Gap(t.Space(2)), style.Align(style.Center))
		if lineWidthDIP > 0 {
			row.Style(style.Width(lineWidthDIP))
		}
		row.Children(track)
		return row
	}
	if centerOuter {
		// antd -body-layout-bottom：flex-direction: column; align-items: center;
		// gap: marginXXS(4px)。DOM 顺序是轨道后数值，所以数值在条下方居中。
		widthAttr := style.Width(style.Fill)
		if lineWidthDIP > 0 {
			widthAttr = style.Width(lineWidthDIP)
		}
		col := ui.Column().Style(widthAttr, style.Gap(t.Space(1)), style.Align(style.Center))
		col.Children(func() {
			track()
			indicator()
		})
		return col
	}
	row := ui.Row().Style(style.Gap(t.Space(2)), style.Align(style.Center))
	if lineWidthDIP > 0 {
		row.Style(style.Width(lineWidthDIP))
	}
	row.Children(func() {
		if cfg.align == ProgressAlignStart {
			indicator()
			track()
		} else {
			track()
			indicator()
		}
	})
	return row
}

// progressSegmentColor 是分段 Progress 一段的状态色：antd current =
// round(steps × percent /100)，索引 ≤ current-1 的段点亮为 defaultColor
// （随 success / error 状态改变），其余为 remainingColor=colorFillSecondary。
func progressSegmentColor(t *ui.Theme, cfg *progressConfig, value float64, index int) style.Color {
	current := int(math.Round(float64(cfg.steps) * progressClamp(value) / 100))
	if index <= current-1 {
		if cfg.strokeColorsSet {
			if index >= 0 && index < len(cfg.strokeColors) && cfg.strokeColors[index].IsSet() {
				return cfg.strokeColors[index]
			}
			// antd 数组引用 undefined 时该段走 .ant-progress-steps-item-active
			// 的 defaultColor，而不是取别的段或第一项。
			switch progressStatus(cfg, value) {
			case StatusSuccess:
				return style.Palette.Success
			case StatusError:
				return style.Palette.Danger
			default:
				return style.Palette.Accent
			}
		}
		return progressLineColor(cfg, value)
	}
	if cfg.railSet {
		return cfg.rail
	}
	return internal.FillSecondary(t)
}

// progressLineIndicator 画出线形进度条的状态徽标或百分比文字。外置时
// success / error 用状态徽标；antd 的 inner 模式始终显示百分比文字（即使
// success / error），连续线形用 white、padding-inline 4px，并按
// percentPosition.align 在填充轨道的 start / center / end 对齐。
// 绑定 ProgressValue 时由 ui.Dynamic 在目标值变化时重建（文字即时更新）。
func progressLineIndicator(t *ui.Theme, cfg *progressConfig, value float64) {
	if cfg.infoPos == ProgressPositionInner && cfg.steps <= 0 {
		wrap := ui.Row().Style(
			style.Width(style.Fill),
			style.Padding(0, t.Space(1)),
			style.Align(style.Center),
			style.Justify(progressAlign(cfg.align)),
		)
		textColor := white
		if c, ok := progressPrimaryStroke(cfg); ok && progressStrokeIsLight(t, c) {
			textColor = black.Alpha(0.45) // antd indicator-bright
		} else if _, c, ok := progressLineGradient(cfg); ok && progressStrokeIsLight(t, c) {
			textColor = black.Alpha(0.45) // antd 渐变同样取首色判亮度
		}
		wrap.Children(func() { progressLineIndicatorText(t, cfg, value, textColor) })
		return
	}
	if cfg.infoPos == ProgressPositionInner {
		// antd 的 steps 不套用 inner 的白色/布局样式，但 Text 分支仍因
		// infoPosition === 'inner' 显示百分比（不切成功/失败徽标）。
		progressLineIndicatorText(t, cfg, value, progressIndicatorColor(cfg, value))
		return
	}
	if progressHasFormat(cfg) {
		// antd progressInfo：传了 format 就始终走文字分支（success/error
		// 也不再切状态徽标），外置文字颜色仍跟随状态。
		progressLineIndicatorText(t, cfg, value, progressIndicatorColor(cfg, value))
		return
	}
	switch progressStatus(cfg, value) {
	case StatusSuccess:
		// antd：状态为 success / error 时以实心圆图标代替百分比文字。
		statusBadge(true, style.Palette.Success, cfg.size)
	case StatusError:
		statusBadge(false, style.Palette.Danger, cfg.size)
	default:
		progressLineIndicatorText(t, cfg, value, style.Palette.Text)
	}
}

// progressLineIndicatorText 是线形百分比文字：与条形填充同样钳制 0–100
// （此前 value=150 会显示「150%」，与 godoc 的截断声称不符）。
func progressLineIndicatorText(t *ui.Theme, cfg *progressConfig, value float64, color style.Color) {
	font := t.FontSize
	if cfg.size == Small {
		font = internal.Rem(t, 0.86) // antd Progress small：fontSizeSM=12px
	}
	ui.Text(progressText(cfg, value)).Style(style.TextColor(color), style.FontSize(font), style.SingleLine(true))
}

// progressIndicatorColor 是外置指示文字的状态色：success / error 时与
// antd base style 的 `status-success/exception .indicator` 一致；inner 的
// `.indicator-inner { color: colorWhite }` 优先级更高，由调用方覆盖。
func progressIndicatorColor(cfg *progressConfig, value float64) style.Color {
	switch progressStatus(cfg, value) {
	case StatusSuccess:
		return style.Palette.Success
	case StatusError:
		return style.Palette.Danger
	default:
		return style.Palette.Text
	}
}

// progressStrokeIsLight 近似 antd @ant-design/fast-color 的亮度判断（加权
// 0.299R+0.587G+0.114B ≥128 视为浅色）。仅当调用方显式给出浅色
// strokeColor 且用 inner 线形时，antd 才启用 indicator-bright 的黑色 45%
// 文字，避免默认白字在浅底上不可读。
func progressStrokeIsLight(t *ui.Theme, color style.Color) bool {
	resolved := t.Resolve(color)
	return 299*int(resolved.R)+587*int(resolved.G)+114*int(resolved.B) >= 128000
}

// progressPercent 把值四舍五入并截断到 antd 的 0–100。
func progressPercent(value float64) int {
	pct := int(value + 0.5)
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	return pct
}

// progressCircleStepLit 是 Circle steps 的目标点亮段数（rc-progress
// getStepStokeList）：percent 先按 antd getPercentage 取剩余段（有 success
// 时扣掉 successPercent，钳制0），再 round(n × percent / 100) 并钳回 0..n。
func progressCircleStepLit(cfg *progressConfig, value float64) int {
	if cfg.steps <= 0 {
		return 0
	}
	used := progressClamp(value)
	if cfg.successOn {
		used -= progressClamp(cfg.success)
		if used < 0 {
			used = 0
		}
	}
	lit := int(math.Round(float64(cfg.steps) * used / 100))
	if lit < 0 {
		lit = 0
	}
	if lit > cfg.steps {
		lit = cfg.steps
	}
	return lit
}

// progressText 返回展示的文字：自定义 format（antd 的单参数简化版）或默认
// "%d%%"。ProgressValue 的目标值变化时，指示文字会立即调用它。
func progressText(cfg *progressConfig, value float64) string {
	pct := progressPercent(value)
	if cfg.format2 != nil {
		success := 0
		if cfg.successOn {
			success = progressPercent(cfg.success)
		}
		return cfg.format2(pct, success)
	}
	if cfg.format != nil {
		return cfg.format(pct)
	}
	return strconv.Itoa(pct) + "%"
}

// progressHasFormat 表示是否设置了任意一种自定义模板（单参或双参）。antd
// progressInfo 在 format 存在时始终走文字分支，success/error 也不换徽标。
func progressHasFormat(cfg *progressConfig) bool {
	return cfg.format != nil || cfg.format2 != nil
}

// progressInnerMinWidth 对齐 antd track 的 `min-width:max-content`：内嵌文字
// 较宽（如 0% / 100%）时填充轨道至少容纳文字与 padding-inline 4px×2，避免
// 低进度下白色百分比被 0 宽轨道裁掉。宽度由 MyGo 的字体排版实测，动态值
// 变化时随文字即时重算。
func progressInnerMinWidth(t *ui.Theme, cfg *progressConfig, value float64) float32 {
	label := ui.ShapeText(progressText(cfg, value), style.Of(style.FontSize(t.FontSize), style.SingleLine(true)), 0)
	return label.Width + 2*t.Space(1)
}

// progressAlign 把 antd 的 percentPosition.align 转成 MyGo 的 justify 值。
func progressAlign(a ProgressAlignKind) style.Alignment {
	switch a {
	case ProgressAlignStart:
		return style.Start
	case ProgressAlignCenter:
		return style.Center
	default:
		return style.End
	}
}

// progressSuccessSegment 复刻 antd 6.7.2 Line 的 success track：它嵌在当前
// 完成 track 内（因此宽度是完成填充的 success%，整条轨道则为
// value%×success%）。用 DrawOver 画在填充实际宽度之上，ProgressValue 的
// 300ms 宽度动画中每帧按当前 r.W 重算，所以成功段也随填充按比例伸缩；圆角
// 随轨道高（inherit lineBorderRadius），active 扫光在其后覆盖。
func progressSuccessSegment(cfg *progressConfig, el ui.Element) {
	if !cfg.successOn {
		return
	}
	pct := progressClamp(cfg.success) / 100
	if pct <= 0 {
		return
	}
	color := style.Palette.Success
	if cfg.sucColorOn {
		color = cfg.sucColor
	}
	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		w := r.W * float32(pct)
		if w > r.W {
			w = r.W
		}
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: w, H: r.H}, color, r.H/2)
	})
}

// progressActiveStripe 复刻 antd 线形 track::after 的 infinite 扫光：
// 0–20% 停留在 translateX(-100%) scaleX(0)、opacity .1→.5（宽度为 0 不可见），
// 20–100% 在 EaseOutQuint 下从左侧展开到整条轨道（opacity .5→0）。颜色是
// colorBgContainer（style.Palette.Background）并以 ::after 的 alpha 覆盖在填充色上。
func progressActiveStripe(el ui.Element) {
	const period = 2400 * time.Millisecond
	var started time.Time
	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || p.ReduceMotion() {
			return
		}
		now := p.Now()
		if started.IsZero() {
			started = now
		}
		p.AnimationFrame()
		phase := float64(now.Sub(started)%period) / float64(period)
		if phase <= 0.2 {
			return
		}
		e := internal.EaseOutQuint(float32((phase - 0.2) / 0.8))
		overlay := style.Palette.Background.Alpha(0.5 * (1 - e))
		p.Clip(r, r.H/2, func() {
			p.Fill(ui.Rect{
				X: r.X - r.W*(1-e)/2,
				Y: r.Y,
				W: r.W * e,
				H: r.H,
			}, overlay, 0)
		})
	})
}

// Confirm 确认对话框的便捷封装（antd Modal.confirm 观感，与 ant.Modal
// 同一套自绘样式）：默认宽 416px（104 单位）、左侧语义警告图标、标题与正文在
// 图标右侧，默认没有右上角关闭按钮（antd Modal.confirm 的 closable 默认 false），
// 底部取消 + 确认两个按钮。只给标题即可弹出；补充说明用 ConfirmContent。
// 返回 Modal 的元素，便于调用方继续组合（不需要时可忽略返回值）：
//
//	open := ui.NewSignal(false)
//	ant.Confirm(open, "确定删除？", ant.ConfirmContent("此操作不可撤销"),
//	    ant.ConfirmDanger(), ant.ModalOnOk(app.doDelete))
func Confirm(open *ui.Signal[bool], title string, opts ...ModalOption) ui.Element {
	c := ui.Current()
	// antd 6.7.2 ConfirmDialog 默认宽 416px（104 单位），且不显示关闭按钮。
	cfg := &modalConfig{okText: loc().Ok, cancelText: loc().Cancel, showCancel: true, width: 104, confirm: true}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	body := func() {
		if cfg.content != "" {
			ui.Text(cfg.content).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize))
		}
	}
	return modalElement(open, title, body, cfg)
}

// SpinnerOption 定制 Spinner。
type SpinnerOption func(*spinConfig)

type spinConfig struct {
	tip    string
	center bool
}

// SpinnerTip 加载提示文字（antd tip）。
func SpinnerTip(s string) SpinnerOption { return func(c *spinConfig) { c.tip = s } }

// SpinnerCenter 在容器内居中（antd 的居中加载态）。
func SpinnerCenter() SpinnerOption { return func(c *spinConfig) { c.center = true } }

// Spinner 加载中（antd Spin）。与原生 ui.Spinner(c) 同义，按 antd 外观绘制：
// 旋转指示器 + 可选提示文字。
//
//	ant.Spinner(ant.SpinnerTip("加载中…"))
//	ant.Spinner(ant.SpinnerCenter(), ant.SpinnerTip("正在保存"))
func Spinner(opts ...SpinnerOption) ui.Element {
	c := ui.Current()
	cfg := &spinConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)

	// antd Spin：指示器在上、提示文字在下（纵向排布，间距 12px），文字 14px 且
	// 与指示器同为主色（此前横向排布 + 次要色小字）。
	attrs := []style.Attr{style.Gap(t.Space(3)), style.Align(style.Center)}
	if cfg.center {
		attrs = append(attrs, style.Width(style.Fill))
	}
	col := ui.Column().Style(attrs...)
	col.Children(func() {
		ui.Spinner().Style(style.TextColor(style.Palette.Accent))
		if cfg.tip != "" {
			ui.Text(cfg.tip).Style(style.TextColor(style.Palette.Accent), style.FontSize(t.FontSize), style.SingleLine(true))
		}
	})
	return col
}

// ProgressStatus 设置进度条状态（antd status）：StatusSuccess / StatusError 使用
// 语义色并以图标代替百分比，其余（含零值 StatusInfo）为默认主色。
func ProgressStatus(s Status) ProgressOption {
	return func(c *progressConfig) { c.status, c.statusSet = s, true }
}

// ProgressCircle 环形进度条（antd Progress type="circle"）：用 Canvas
// 风格的 Draw 回调绘制底环 + 进度弧，中心显示百分比：
//
//	ant.ProgressCircle(68)
//	ant.ProgressCircle(100, ant.ProgressStatus(ant.StatusSuccess))
func ProgressCircle(value float64, opts ...ProgressOption) ui.Element {
	c := ui.Current()
	cfg := &progressConfig{showText: true}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	initial := progressStartValue(cfg, value)
	read := progressRead(cfg, value)
	col := progressLineColor(cfg, initial)
	railColor := internal.FillSecondary(t)
	if cfg.railSet {
		railColor = cfg.rail
	}
	// @rc-component/progress Circle 的 stroke-dashoffset 与 stroke 是
	// .3s ease（antd 6.7.2 依赖 ~1.1.0；useTransitionDuration 把时长钉在
	// .3s）。MyGo Canvas 自绘没有 CSS，用同一时长的 Animated 驱动弧长与
	// 状态色；静态调用不建动画。
	var pctAnim *ui.Animated
	var colorAnim *ui.AnimatedColor
	var stepAnims []*ui.AnimatedColor
	if cfg.value != nil {
		motion := ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}
		pctAnim = ui.NewAnimated(float32(progressClamp(initial)), motion)
		ui.Watch(func() float64 {
			return float64(progressClamp(read()))
		}, func(next, _ float64) {
			pctAnim.Set(float32(next))
		})
		colorAnim = ui.AnimateColorTo(func() style.Color {
			return progressLineColor(cfg, read())
		}, motion)
		if cfg.steps > 0 {
			// Circle steps 的弧长/位置固定，点亮状态按目标值即时切换；每段
			// 的 stroke 颜色各自做 antd `.circle-path` 的 300ms ease 过渡，
			// 从 rail 过渡到主色/状态色（或反向）。
			stepAnims = make([]*ui.AnimatedColor, cfg.steps)
			for i := range stepAnims {
				idx := i
				stepAnims[idx] = ui.AnimateColorTo(func() style.Color {
					v := read()
					if idx < progressCircleStepLit(cfg, v) {
						return progressLineColor(cfg, v)
					}
					return railColor
				}, motion)
			}
		}
	}
	// antd Circle.js 先由 getSize 得 width/height（数值 size 即正方形直径），
	// 再由 rc-progress 的 100 单位 viewBox 映到 CSS 像素：strokeWidth 传
	// max(3/width*100, 6) 单位，实际线宽 = max(3, width×0.06) DIP。中心
	// 字号为 width×0.15+6；与 antd 相同随直径缩放（取整保留锐利字形）。
	size := progressCircleDiameter(t, cfg)
	thick := progressCircleStrokeDIP(size)
	circleGradient, circleGradientOn := progressCircleGradient(cfg)
	circleGradientOn = circleGradientOn && cfg.steps <= 0 && !cfg.successOn

	box := ui.Box().Style(style.Width(size), style.Height(size), style.Align(style.Center), style.Justify(style.Center))
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		radius := (r.W - thick) / 2
		if cfg.steps <= 0 {
			// 连续圆环：整圈底轨 + 圆帽进度弧/成功双弧。steps 模式不画整圈
			// 底轨，而由每一段自己画 rail 色（与 rc Circle 的 !stepCount 分支一致）。
			bg := (&ui.Path{}).Circle(cx, cy, radius).Cap(ui.RoundCap)
			p.StrokePath(bg, thick, railColor)
		}
		frac := float32(progressClamp(initial) / 100)
		arcColor := col
		if pctAnim != nil {
			frac = pctAnim.Peek() / 100
			arcColor = colorAnim.Peek()
		}
		// 进度弧从 12 点钟起、顺时针：ui.Path.Circle 的起点在 3 点钟方向
		// （Trim 只能从那里开始），所以这里按角度自建折线（1° 一段，
		// 半径 60px 级别看不出棱角），与 antd Progress 的起点一致。
		// start/span 都是整圈的比例，用于 Circle success 的绝对分段弧。
		arcPath := func(start, span float32) *ui.Path {
			arc := (&ui.Path{})
			steps := int(span * 360)
			if steps < 1 {
				steps = 1
			}
			for i := 0; i <= steps; i++ {
				a := -math.Pi/2 + 2*math.Pi*float64(start+span*float32(i)/float32(steps))
				x := cx + radius*float32(math.Cos(a))
				y := cy + radius*float32(math.Sin(a))
				if i == 0 {
					arc.MoveTo(x, y)
				} else {
					arc.LineTo(x, y)
				}
			}
			return arc
		}
		drawArc := func(start, span float32, color style.Color, capMode ui.LineCap) {
			if span <= 0 {
				return
			}
			arc := arcPath(start, span)
			arc.Cap(capMode)
			p.StrokePath(arc, thick, color)
		}
		// antd 的 Circle 渐变把线条的 strokeLinecap 强制为 butt，并用整圈的
		// conic-gradient(from 0deg) 取色（顶部为色标 0、顺时针）。MyGo 的
		// StrokePathConicGradient 以 arc.Bounds()+半线宽为矩形中心；把该
		// 矩形的中心换算成相对于圆心 (cx,cy) 的 Center 比例，才能让非满弧
		// 的渐变仍按整圈角度取色，而不是随残缺包围盒偏移。
		drawGradientArc := func(start, span float32) {
			if span <= 0 {
				return
			}
			arc := arcPath(start, span).Cap(ui.ButtCap)
			b := arc.Bounds()
			half := thick / 2
			w, h := b.W+thick, b.H+thick
			if w <= 0 || h <= 0 {
				return
			}
			g := circleGradient
			g.Center = ui.Point{X: (cx - (b.X - half)) / w, Y: (cy - (b.Y - half)) / h}
			p.StrokePathConicGradient(arc, thick, g)
		}
		if cfg.steps > 0 {
			// rc-progress getStepStokeList：stepCount 个等角短弧，stepPtg=1/n，
			// butt 端帽；每段弧尾扣去 gap（100-viewBox 的2单位在120px圆上
			// 等于2.4 DIP，可用 ProgressStepsGapDIP 覆盖）。
			// 点亮前 round(n×剩余进度/100) 段：有 ProgressSuccess 时用
			// percentArray[1]=value−success（antd Circle.js 的 steps 分支），
			// 不画成功弧/成功色覆盖。动态时未点亮/点亮颜色由 stepAnims 过渡。
			stepCount := cfg.steps
			gap := float32(2) * r.W / 100
			if cfg.stepsGapSet {
				gap = cfg.stepsGapDIP
			}
			gapFraction := float32(0)
			if radius > 0 {
				gapFraction = gap / float32(2*math.Pi*float64(radius))
			}
			span := float32(1)/float32(stepCount) - gapFraction
			lit := progressCircleStepLit(cfg, read())
			for i := 0; i < stepCount; i++ {
				color := railColor
				if stepAnims != nil {
					// 默认用现有可见轨道色，不复刻 antd 6.7.2 未传
					// railColor 时可能让未亮段落回 defaultColor 的上游回退。
					color = stepAnims[i].Peek()
				} else if i < lit {
					color = arcColor
				}
				drawArc(float32(i)/float32(stepCount), span, color, ui.ButtCap)
			}
			return
		}
		if cfg.successOn {
			// antd Circle（@rc-component/progress 1.1.0）把 getPercentage 的
			// [success, percent-success] 画成从12点起的两段绝对弧；路径列表
			// reverse 后先画剩余段、再画成功段（圆帽重叠处成功色在上）。
			// success 独立于整体 percent；超过当前进度时也会画到 success 处。
			successColor := style.Palette.Success
			if cfg.sucColorOn {
				successColor = cfg.sucColor
			}
			successFrac := float32(progressClamp(cfg.success)) / 100
			remain := frac - successFrac
			if remain < 0 {
				remain = 0
			}
			drawArc(successFrac, remain, arcColor, ui.RoundCap)
			drawArc(0, successFrac, successColor, ui.RoundCap)
		} else if circleGradientOn {
			drawGradientArc(0, frac)
		} else {
			drawArc(0, frac, arcColor, ui.RoundCap)
		}
	})
	if pctAnim != nil {
		// 自绘不跟踪信号（同 Rating 星标）：弧长/颜色动画的每一帧都要重绘。
		ui.Effect(func() {
			_ = pctAnim.Get()
			_ = colorAnim.Get()
			for _, a := range stepAnims {
				_ = a.Get()
			}
			box.Repaint()
		})
	}
	box.Children(func() {
		if cfg.showText && size > 20 {
			if cfg.value != nil {
				ui.Dynamic(func() { progressCircleIndicator(t, cfg, read()) })
			} else {
				progressCircleIndicator(t, cfg, value)
			}
		}
	})
	return box
}

// progressCircleIndicator 是环形进度中心的目标值显示：success / error 态以
// 状态色的勾 / 叉图标代替百分比（antd）；percentPosition.type=inner 时 antd
// 的共享 Text 分支始终返回百分比，因此此时不切状态图标。绑定 ProgressValue
// 时由 ui.Dynamic 按目标值即时重建，弧线本身的移动是独立的 300ms 过渡。
func progressCircleIndicator(t *ui.Theme, cfg *progressConfig, value float64) {
	if cfg.infoPos == ProgressPositionInner || progressHasFormat(cfg) {
		progressCircleText(t, cfg, value)
		return
	}
	switch progressStatus(cfg, value) {
	case StatusSuccess:
		Icon(Check, IconSizeDIP(progressCircleIconSize(t, cfg)), IconColor(style.Palette.Success))
	case StatusError:
		Icon(Close, IconSizeDIP(progressCircleIconSize(t, cfg)), IconColor(style.Palette.Danger))
	default:
		progressCircleText(t, cfg, value)
	}
}

func progressCircleText(t *ui.Theme, cfg *progressConfig, value float64) {
	// 与线形 Progress 一致：文字同样钳制 0–100，并支持自定义 format。
	font := progressCircleFontDIP(progressCircleDiameter(t, cfg))
	ui.Text(progressText(cfg, value)).
		Style(style.TextColor(style.Palette.Text), style.FontSize(font))
}

// progressCircleIconSize 是 Circle 成功/失败中心图标的尺寸：antd
// circleIconFontSize = fontSize/fontSizeSM em 相对 indicator 字号（默认
// 24×14/12=28，Small 15×14/12=17.5），与 Circle 的 width×.15+6 字号一起缩放。
// 本库无独立 fontSizeSM，以 internal.MinFont(12) 为小号基准。
func progressCircleIconSize(t *ui.Theme, cfg *progressConfig) float32 {
	font := progressCircleFontDIP(progressCircleDiameter(t, cfg))
	base := t.FontSize
	if base <= 0 {
		base = 14
	}
	return font * base / internal.MinFont
}

// progressCircleDiameter 是 Circle 的实际直径 DIP：数值 size 原样使用，
// 否则 Small=60、默认=120（按主题密度单位换算，与既有预设一致）。数组/or
// object size 按 antd 的 warning 仅适用于 line/steps，Circle 不读取 pair。
func progressCircleDiameter(t *ui.Theme, cfg *progressConfig) float32 {
	if cfg.sizeDIPSet {
		return cfg.sizeDIP
	}
	units := float32(30)
	if cfg.size == Small {
		units = 15
	}
	return t.Space(units)
}

// progressCircleStrokeDIP 复刻 antd Circle.js 的 strokeWidth 默认值经
// rc-progress 100 单位 viewBox 缩放后的实际线宽 max(3, 0.06×D) DIP；
// 极小直径时线宽不超过直径本身，避免负半径。数值/预设/密度共用同一式。
func progressCircleStrokeDIP(diameter float32) float32 {
	thick := diameter * 0.06
	if thick < 3 {
		thick = 3
	}
	if thick > diameter {
		thick = diameter
	}
	return thick
}

// progressCircleFontDIP 是 antd Circle width*.15+6 的整数字号版本。antd
// 默认 120→24、Small 60→15 与本库既有结果一致；自定义直径按同式同缩放。
func progressCircleFontDIP(diameter float32) float32 {
	font := float32(math.Round(float64(diameter*0.15 + 6)))
	if font < 1 {
		font = 1
	}
	return font
}
