package ant

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// ---------- Watermark ----------

// Watermark 水印（antd Watermark）：在内容之上平铺半透明文字，且不拦截输入：
//
//	ant.Watermark(c, "内部资料", func() { ant.Paragraph(c, "正文") })
//
// 水印只覆盖内容自身的矩形（antd 同样限制在包裹容器内），不铺满整窗。
// 实现用宿主上的 DrawOver（画在子级之后）并显式按宿主矩形 Clip，而不是窗口级
// ui.Overlay：覆盖层的绘制顺序与「宿主矩形回写」有先后依赖，首帧/无头渲染下
// 容易画不出来（TestWatermarkClipsToHost 曾在 CI 上两帧完全一致）；DrawOver
// 不吃鼠标事件，Clip 保证字块不越出宿主。
func Watermark(text string, content func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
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
			for row, y := 0, r.Y; y+size <= r.Y+r.H; row, y = row+1, y+stepY {
				// 交错网格（antd gap 翻倍）：偶数行从左上角起排，奇数行右移半格。
				x0 := r.X
				if row%2 == 1 {
					x0 += stepX / 2
				}
				for x := x0; x < r.X+r.W; x += stepX {
					p.Text(x, y, text, size, col)
				}
			}
		})
	})
	return host
}

// ---------- Mentions ----------

// Mentions 提及输入（antd Mentions）：键入「@」后弹出候选，选中后插入，
// 值仍以 *string 受控：
//
//	ant.Mentions(c, &app.reply, []string{"张三", "李四"})
//
// 共享选项的生效范围同 TextInput（Loading / OnClick 不生效）。
func Mentions(value *string, options []string, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := c.Theme()

	host := ui.Column().Style(style.Width(style.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(host, "ant.mentions.open", func() bool { return false })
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
	frag, at := mentionFragment(*value)
	var matches []string
	if at >= 0 {
		for _, o := range options {
			if strings.HasPrefix(o, frag) {
				matches = append(matches, o)
			}
		}
	}
	*open = len(matches) > 0

	ui.PopoverBase(field, open, func(panel ui.Element) {
		internal.PopupPanel(t, panel)
		// TODO(mygo 1.0): .Width(t.Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		box := ui.Column().Style(style.Width(t.Space(40)), style.Gap(t.Space(1)), style.Padding(t.Space(1)))
		box.Children(func() {
			for _, m := range matches {
				// TODO(mygo 1.0): .Height(t.Space(7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				item := ui.ButtonBase().Style(style.Width(style.Fill), style.Height(t.Space(7)), style.Padding(0, t.Space(2)), style.Justify(style.Start), style.Radius(t.Radius*0.67))
				item.Children(func() {
					ui.Text(m).Style(style.TextColor(style.Palette.Text), style.FontSize(internal.FontText(t, 0.9)))
				})
				// TODO(mygo 1.0): this handler changes *value, *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				item.OnClick(func() {
					*value = (*value)[:at] + "@" + m + " "
					*open = false
					if cfg.onChg != nil {
						cfg.onChg()
					}
				})
			}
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
	// current 当前步骤下标；未设置时用组件内状态（ui.Local）。
	current *int
}

// TourFinishText 最后一步「完成」按钮的文字（默认「完成」；antd Tour 的最后
// 一步没有 ok 按钮，故不叫 OkText）。上一步 / 下一步文案走 Locale。
func TourFinishText(s string) TourOption { return func(c *tourConfig) { c.okText = s } }

// TourSkipText 跳过按钮文字（默认「跳过」）。
func TourSkipText(s string) TourOption { return func(c *tourConfig) { c.skipText = s } }

// TourCurrent 当前步骤下标（可写：上一步/下一步会修改它）；不设置时用组件内状态。
func TourCurrent(cur *int) TourOption { return func(c *tourConfig) { c.current = cur } }

// Tour 漫游引导（antd Tour，简化版）：右下角浮动卡片 + 上一步/下一步，
// 高亮锚定目标由应用自行处理；open 为开关，当前步骤下标经 TourCurrent
// 设置（不设置时组件内部自持状态）：
//
//	app.tourOpen, app.tourStep = true, 0 // 跨帧存活的状态（App 字段）
//	ant.Tour(c, &app.tourOpen, []ant.TourStep{{Title: "欢迎", Description: "..."}},
//	    ant.TourCurrent(&app.tourStep))
func Tour(open *bool, steps []TourStep, opts ...TourOption) ui.Element {
	c := ui.Current()
	cfg := &tourConfig{okText: loc().TourDone, skipText: loc().TourSkip}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	host := ui.Row()
	if !*open || len(steps) == 0 {
		return host
	}
	current := cfg.current
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if current == nil {
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		current = ui.Local(host, "ant.tour.current", func() int { return 0 })
	}
	if *current < 0 {
		*current = 0
	}
	if *current >= len(steps) {
		*current = len(steps) - 1
	}
	step := steps[*current]

	ui.Overlay(func() {
		// 遮罩：antd Tour 默认把整页压暗，引导卡片才「浮」得出来；
		// 没有遮罩时卡片只是贴在右下角的一张普通卡片，看起来不像引导。
		ui.Box().Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0), style.Background(internal.Mask()))
		// TODO(mygo 1.0): .Right(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Right(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Bottom(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Bottom(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Width(t.Space(70)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Radius(t.Radius + t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		card := ui.Box().Style(style.Position(style.Absolute), style.Right(t.Space(6)), style.Bottom(t.Space(6)), style.Width(t.Space(70)), style.Padding(t.Space(3)), style.Radius(t.Radius+t.Space(0.5)), style.Background(style.Palette.
			Surface), style.BorderWidth(1), style.BorderColor(style.Palette.
			Border), style.Shadow(style.BoxShadow{X: 0, Y: 6, Blur: 16, Spread: 0, Color: internal.PanelShadow(t)}))
		card.Children(func() {
			ui.Text(step.Title).Style(style.TextColor(style.Palette.Text), style.FontSize(internal.Rem(t, 1.05)), style.FontWeight(600))
			ui.Text(step.Description).Style(style.TextColor(style.Palette.TextMuted), style.FontSize(internal.FontText(t, 0.9)))
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(style.Gap(t.Space(2)), style.Justify(style.End))
			row.Children(func() {
				ui.Textf("%d / %d", *current+1, len(steps)).
					Style(style.TextColor(style.Palette.TextMuted), style.FontSize(internal.FontText(t, 0.8)))
				// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				Button(cfg.skipText, Size(Small)).OnClick(func() {
					*open = false
				})
				// TODO(mygo 1.0): this handler changes *current, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				Button(loc().TourPrev, Size(Small)).OnClick(func() {
					if *current > 0 {
						*current--
					}
				})
				next := loc().TourNext
				if *current == len(steps)-1 {
					next = cfg.okText
				}
				// TODO(mygo 1.0): this handler changes (*current), which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				Button(next, Primary(), Size(Small)).OnClick(func() {
					if *current == len(steps)-1 {
						*open = false
					} else {
						(*current)++
					}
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

// Notification 通知卡片（antd Notification）：右上角常驻卡片，带标题与
// 关闭按钮，由 *open 控制显示；与顶部自动消失的轻提示 ant.Notify 的区别是
// 位置、常驻与是否受控。只有标题时直接给 title，补充说明用
// NotificationDescription（不支持自动消失、操作按钮与 key 就地更新——需要
// 这些请用 Notify）：
//
//	app.showNotice = true // 跨帧存活的状态（App 字段）
//	ant.Notification(c, &app.showNotice, "部署完成",
//	    ant.NotificationDescription("v0.3.0 已上线"))
func Notification(open *bool, title string, opts ...NotificationOption) ui.Element {
	c := ui.Current()
	cfg := &notificationConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	host := ui.Row()
	if !*open {
		return host
	}
	ui.Overlay(func() {
		// antd Notification：宽 384、内边距 16px 24px、圆角 8、二级阴影；
		// 标题 14px/600、描述 14px colorTextDescription、22px outlined 语义色图标、
		// 关闭图标 colorTextTertiary（右上角）。
		// TODO(mygo 1.0): .Right(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Right(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Top(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Width(t.Space(96)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Shadow(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Shadow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		card := ui.Box().Style(style.Position(style.Absolute), style.Right(t.Space(6)), style.Top(t.Space(6)), style.Width(t.Space(96)), style.Padding(t.Space(4), t.Space(6)), style.Radius(internal.ControlRadius(t, Large)), style.Background(style.Palette.
			Surface), style.Shadow(style.BoxShadow{X: 0, Y: t.Space(1.5), Blur: t.Space(4), Spread: 0, Color: internal.PanelShadow(t)}))
		card.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(4)), style.Align(style.Start))
			row.Children(func() {
				// 类型图标：语义色圆环 + 字形（与 Alert 同一套画法）。
				if cfg.typ != "" {
					alertGlyph(cfg.typ, alertColor(t, cfg.typ), t.Space(4))
				}
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				body := ui.Column().Style(style.Grow(1), style.Gap(t.Space(1)))
				body.Children(func() {
					ui.Text(title).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize), style.FontWeight(600))
					if cfg.description != "" {
						ui.Text(cfg.description).Style(style.TextColor(internal.TextTertiary(t)), style.FontSize(t.FontSize))
					}
				})
				// TODO(mygo 1.0): .Size(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				closeBtn := ui.ButtonBase().Style(style.Width(t.Space(5)), style.Height(t.Space(5)), style.Align(style.Center), style.Justify(style.Center)).Label(loc().Close)
				iconColor := internal.TextTertiary(t)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				if closeBtn.Hovered() {
					iconColor = style.Palette.Text
				}
				closeBtn.Children(func() { Icon(Close, IconSizeDIP(t.Space(3)), IconColor(iconColor)) })
				// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				closeBtn.OnClick(func() {
					*open = false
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
//	ant.FloatButton(c, ant.FloatOnClick(app.help), ant.FloatIcon(ant.QuestionCircle))
//	ant.FloatButton(c, ant.FloatPrimary(), ant.FloatShape(ant.FloatShapeSquare), ant.FloatDescription("HELP"))
//	ant.FloatButton(c, ant.FloatInline(), ant.FloatDescription("HELP")) // 演示区域内渲染
func FloatButton(opts ...FloatButtonOption) ui.Element {
	c := ui.Current()
	cfg := &floatButtonConfig{typ: FloatTypeDefault, shape: FloatShapeCircle, icon: File, right: 6, bottom: 12}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	host := ui.Row().Style(style.AlignSelf(style.Start))
	place := func(fixed bool) {
		var btn ui.Element
		build := func() {
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			btn = ui.ButtonBase().
				Style(style.MinHeight(internal.ControlHeight(t, Large)), style.MinWidth(internal.ControlHeight(t, Large)), style.Padding(t.Space(1), 0), style.Gap(t.Space(0.5)), style.Align(style.Center), style.Justify(style.Center))
			if cfg.shape == FloatShapeSquare {
				// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
				btn.Radius(internal.ControlRadius(t, Large))
				if cfg.description != "" {
					// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
					btn.Width(t.Space(10)) // antd square + description：宽 40，图标在上、文字在下
				}
			} else {
				// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
				btn.Radius(internal.ControlHeight(t, Large) / 2)
			}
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
			bg, fg, border := pal.Bg, pal.Fg, pal.Border
			if !cfg.disabled {
				// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				switch {
				case btn.Pressed():
					bg, fg, border = pal.BgPressed, pal.FgPressed, pal.BorderPressed
				case btn.Hovered():
					bg, fg, border = pal.BgHover, pal.FgHover, pal.BorderHover
				}
			}
			// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			btn.Background(bg).Border(1, border)
			// 独立悬浮按钮带二级阴影（boxShadowSecondary）；暗色主题阴影几乎不可见。
			// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(s.BoxShadow{X, Y, Blur, Spread, Color}) in the element's Style, given a signal or a function of the state; an element's shadows, outer and inset, are one s.Shadow(first, more…), in their order
			btn.Shadow(0, t.Space(1.5), t.Space(4), 0, internal.PanelShadow(t))
			btn.Children(func() {
				// 图标 = fontSizeIcon × 1.5 = 18px（antd floatButtonIconSize）。
				if cfg.description != "" {
					// antd .ant-float-btn：flex-direction column、gap 2px、文字 fontSizeSM。
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(style.Align(style.Center), style.Gap(t.Space(0.5))).Children(func() {
						Icon(cfg.icon, IconSizeDIP(internal.Rem(t, 1.29)), IconColor(fg))
						// TODO(mygo 1.0): .TextColor(fg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(cfg.description).Style(style.TextColor(fg), style.FontSize(internal.FontText(t, 0.86)), style.SingleLine(true))
					})
					return
				}
				Icon(cfg.icon, IconSizeDIP(internal.Rem(t, 1.29)), IconColor(fg))
				if cfg.description != "" {
					// TODO(mygo 1.0): .TextColor(fg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(cfg.description).Style(style.TextColor(fg), style.FontSize(internal.FontText(t, 0.86)), style.SingleLine(true))
				}
			})
			btn.Disabled(cfg.disabled).DimDisabled(false)
			// 无障碍名称：有气泡提示用提示文字，否则用文字内容。
			if name := cfg.tooltip; name != "" {
				btn.Label(name)
			} else if cfg.description != "" {
				btn.Label(cfg.description)
			}
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if btn.Clicked() && !cfg.disabled && cfg.onClick != nil {
				cfg.onClick()
			}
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
			// TODO(mygo 1.0): .Bottom is an attribute now: put s.Bottom(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Right is an attribute now: put s.Right(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Absolute is an attribute now: put s.Position(s.Absolute) in the element's Style, given a signal or a function of the state
			el.Absolute().Right(t.Space(cfg.right)).Bottom(t.Space(cfg.bottom))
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
//	    ant.BackTop(c, ant.FloatOnClick(app.scrollTop))
//	}
func BackTop(opts ...FloatButtonOption) ui.Element {
	base := []FloatButtonOption{FloatIcon(Up), FloatTooltip(loc().BackTop)}
	return FloatButton(append(base, opts...)...)
}

// ---------- Anchor ----------

// AnchorItem 锚点项。
type AnchorItem struct {
	// ID 选中回调的标识（AnchorOnSelect 的参数、*active 的匹配值），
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
// AnchorOnSelect 设置。active 为当前锚点的 AnchorItem.ID（与 AnchorOnSelect
// 的参数同一类型）：点击某项时先写回 *active 再触发回调；ID 不匹配任何项
// 时不高亮。
//
//	active := ui.Local(host, "app.anchor", func() string { return "intro" })
//	ant.Anchor(c, active, []ant.AnchorItem{{Label: "介绍"}},
//	    ant.AnchorOnSelect(app.scrollTo))
func Anchor(active *string, items []AnchorItem, opts ...AnchorOption) ui.Element {
	c := ui.Current()
	cfg := &anchorConfig{width: 40}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	// ID 留空回退到 Label（与 ContextMenuItem.ID / TableColumn.ID 同一约定）。
	ids := make([]AnchorItem, len(items))
	for i, it := range items {
		if it.ID == "" {
			it.ID = it.Label
		}
		ids[i] = it
	}
	items = ids
	// TODO(mygo 1.0): .Width(t.Space(cfg.width)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(style.Width(t.Space(cfg.width)))
	// antd Anchor：左侧一条贯穿整个目录的 2px colorSplit 轨道（.ant-anchor::before，
	// height:100%），激活项处叠加 2px 主色墨条。此前每项各画一段深灰短条、项间留空，
	// 看起来像三枚短划而不是轨道。墨条与轨道都画在列的 DrawOver 里，位置随条目
	// 高度推算，条目自身不再画指示条。
	itemH, inkH := t.Space(9), t.Space(7)
	col.DrawOver(func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 2, H: r.H}, internal.SplitColor(t), 0)
		for i := range items {
			if items[i].ID == *active {
				p.Fill(ui.Rect{X: r.X, Y: r.Y + itemH*float32(i) + (itemH-inkH)/2, W: 2, H: inkH}, style.Palette.Accent, 0)
			}
		}
	})
	col.Children(func() {
		for _, it := range items {
			// antd 垂直 Anchor 条目左对齐 + 左侧指示条：ButtonBase 默认居中，
			// 不定 Justify(Start) 时文字会在整列里水平居中、左边缘与
			// 卡片标题对不齐，标签长短不同时还会参差。
			// TODO(mygo 1.0): .Height(itemH) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			item := ui.ButtonBase().Style(style.Width(style.Fill), style.Height(itemH), style.Padding(0, 0, 0, t.Space(4)), style.Radius(t.Radius*0.67), style.Justify(style.Start), style.Gap(t.Space(1)))
			current := it.ID == *active
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if !current && item.Hovered() {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				item.Background(internal.FillSecondary(t))
			}
			item.Children(func() {
				fg := style.Palette.Text // antd link-title 为 colorText，仅激活项为 colorPrimary
				if current {
					fg = style.Palette.Accent
				}
				// antd Anchor：左侧 2px 墨线指示当前项（标题前），文字取主色。
				// TODO(mygo 1.0): .Radius(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(style.Width(0), style.Height(0), style.Background(fg), style.Radius(t.Space(0.25)))
				ui.Text(it.Label).Style(style.TextColor(fg), style.FontSize(t.FontSize), style.SingleLine(true))
			})
			// TODO(mygo 1.0): this handler changes *active, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			item.OnClick(func() {
				*active = it.ID
				if cfg.onSelect != nil {
					cfg.onSelect(it.ID)
				}
			})
		}
	})
	return col
}

// ---------- BorderBeam ----------

// BorderBeam 边框流光（本库自建的装饰效果，非 antd 组件）：用主题色渐变做一圈流光边框，
// 内容由 content 构建（简化：静态渐变，未做旋转动画）：
//
//	ant.BorderBeam(c, func() { ant.Card(c, "卡片", func() { ... }) })
func BorderBeam(content func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(1) / 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(t.Space(1) / 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	box := ui.Box().Style(style.Padding(t.Space(1)/2), style.Radius(t.Radius), style.BorderWidth(t.Space(1)/2), style.BorderColor(style.Palette.
		Accent))
	// TODO(mygo 1.0): a border's gradient is an attribute in 1.0 (ui.BorderGradient(ui.ConicGradient{…}))
	box.BorderConicGradient(ui.ConicGradient{Stops: []ui.GradientStop{
		{At: 0, Color: style.Palette.Accent},
		{At: 0.35, Color: style.Palette.Success},
		{At: 0.7, Color: style.Palette.Warning},
		{At: 1, Color: style.Palette.Accent},
	}})
	box.Children(func() {
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
//	ant.Masonry(c, 3, []func(){ card1, card2, card3 })
func Masonry(cols int, items []func()) ui.Element {
	c := ui.Current()
	if cols < 1 {
		cols = 1
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Start))
	row.Children(func() {
		buckets := make([][]func(), cols)
		for i, it := range items {
			buckets[i%cols] = append(buckets[i%cols], it)
		}
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for _, bucket := range buckets {
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
