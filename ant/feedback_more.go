package ant

import (
	"strings"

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
func Watermark(c *ui.Context, text string, content func()) ui.Element {
	t := c.Theme()
	host := ui.Column(c).FillWidth()
	host.Children(content)
	host.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		size := internal.Rem(t, 0.9)
		// antd 水印默认字色 rgba(0,0,0,0.15)；过低的 8% 在浅色底上几乎看不出。
		col := t.Text.Alpha(0.15)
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
func Mentions(c *ui.Context, value *string, options []string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := c.Theme()

	host := ui.Column(c).FillWidth()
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
		field = TextInput(c, value, all...)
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

	ui.PopoverBase(c, field, open, func(panel ui.Element) {
		internal.PopupPanel(t, panel)
		box := ui.Column(c).Width(t.Space(40)).Gap(t.Space(1)).
			Padding(t.Space(1))
		box.Children(func() {
			for _, m := range matches {
				item := ui.ButtonBase(c).FillWidth().
					Height(t.Space(7)).
					Padding(0, t.Space(2)).
					// ButtonBase 默认居中：候选要像菜单项一样左对齐。
					Justify(ui.Start).
					Radius(t.Radius * 0.67)
				item.Children(func() {
					ui.Text(c, m).TextColor(t.Text).FontSize(internal.FontText(t, 0.9))
				})
				if item.Clicked() {
					*value = (*value)[:at] + "@" + m + " "
					*open = false
					if cfg.onChg != nil {
						cfg.onChg()
					}
				}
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
func Tour(c *ui.Context, open *bool, steps []TourStep, opts ...TourOption) ui.Element {
	cfg := &tourConfig{okText: loc().TourDone, skipText: loc().TourSkip}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	host := ui.Row(c)
	if !*open || len(steps) == 0 {
		return host
	}
	current := cfg.current
	if current == nil {
		current = ui.Local(host, "ant.tour.current", func() int { return 0 })
	}
	if *current < 0 {
		*current = 0
	}
	if *current >= len(steps) {
		*current = len(steps) - 1
	}
	step := steps[*current]

	ui.Overlay(c, func() {
		// 遮罩：antd Tour 默认把整页压暗，引导卡片才「浮」得出来；
		// 没有遮罩时卡片只是贴在右下角的一张普通卡片，看起来不像引导。
		ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).
			Background(internal.Mask())
		card := ui.Box(c).Absolute().Right(t.Space(6)).Bottom(t.Space(6)).
			Width(t.Space(70)).
			Padding(t.Space(3)).
			Radius(t.Radius+t.Space(0.5)).
			Background(t.Surface).
			Border(1, t.Border).
			Shadow(0, 6, 16, 0, internal.PanelShadow(t))
		card.Children(func() {
			ui.Text(c, step.Title).TextColor(t.Text).FontSize(internal.Rem(t, 1.05)).FontWeight(600)
			ui.Text(c, step.Description).TextColor(t.TextMuted).FontSize(internal.FontText(t, 0.9))
			row := ui.Row(c).Gap(t.Space(2)).Justify(ui.End)
			row.Children(func() {
				ui.Textf(c, "%d / %d", *current+1, len(steps)).
					TextColor(t.TextMuted).FontSize(internal.FontText(t, 0.8))
				if Button(c, cfg.skipText, Size(Small)).Clicked() {
					*open = false
				}
				if Button(c, loc().TourPrev, Size(Small)).Clicked() {
					if *current > 0 {
						*current--
					}
				}
				next := loc().TourNext
				if *current == len(steps)-1 {
					next = cfg.okText
				}
				if Button(c, next, Primary(), Size(Small)).Clicked() {
					if *current == len(steps)-1 {
						*open = false
					} else {
						(*current)++
					}
				}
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
func Notification(c *ui.Context, open *bool, title string, opts ...NotificationOption) ui.Element {
	cfg := &notificationConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	host := ui.Row(c)
	if !*open {
		return host
	}
	ui.Overlay(c, func() {
		// antd Notification：宽 384、内边距 16px 24px、圆角 8、二级阴影；
		// 标题 14px/600、描述 14px colorTextDescription、22px outlined 语义色图标、
		// 关闭图标 colorTextTertiary（右上角）。
		card := ui.Box(c).Absolute().Right(t.Space(6)).Top(t.Space(6)).
			Width(t.Space(96)).
			Padding(t.Space(4), t.Space(6)).
			Radius(internal.ControlRadius(t, Large)).
			Background(t.Surface).
			Shadow(0, t.Space(1.5), t.Space(4), 0, internal.PanelShadow(t))
		card.Children(func() {
			row := ui.Row(c).FillWidth().Gap(t.Space(4)).AlignItems(ui.Start)
			row.Children(func() {
				// 类型图标：语义色圆环 + 字形（与 Alert 同一套画法）。
				if cfg.typ != "" {
					alertGlyph(c, cfg.typ, alertColor(t, cfg.typ), t.Space(4))
				}
				body := ui.Column(c).Grow(1).Gap(t.Space(1))
				body.Children(func() {
					ui.Text(c, title).TextColor(t.Text).FontSize(t.FontSize).FontWeight(600)
					if cfg.description != "" {
						ui.Text(c, cfg.description).TextColor(internal.TextTertiary(t)).FontSize(t.FontSize)
					}
				})
				closeBtn := ui.ButtonBase(c).Size(t.Space(5), t.Space(5)).Center().Label(loc().Close)
				iconColor := internal.TextTertiary(t)
				if closeBtn.Hovered() {
					iconColor = t.Text
				}
				closeBtn.Children(func() { Icon(c, Close, IconSizeDIP(t.Space(3)), IconColor(iconColor)) })
				if closeBtn.Clicked() {
					*open = false
				}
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
func FloatButton(c *ui.Context, opts ...FloatButtonOption) ui.Element {
	cfg := &floatButtonConfig{typ: FloatTypeDefault, shape: FloatShapeCircle, icon: File, right: 6, bottom: 12}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	host := ui.Row(c).AlignSelf(ui.Start)
	place := func(fixed bool) {
		var btn ui.Element
		build := func() {
			btn = ui.ButtonBase(c).
				MinHeight(internal.ControlHeight(t, Large)). // 带文字的方形按钮高度随内容（antd height: auto）
				MinWidth(internal.ControlHeight(t, Large)).
				Padding(t.Space(1), 0).
				Gap(t.Space(0.5)).
				Center()
			if cfg.shape == FloatShapeSquare {
				btn.Radius(internal.ControlRadius(t, Large))
				if cfg.description != "" {
					btn.Width(t.Space(10)) // antd square + description：宽 40，图标在上、文字在下
				}
			} else {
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
				switch {
				case btn.Pressed():
					bg, fg, border = pal.BgPressed, pal.FgPressed, pal.BorderPressed
				case btn.Hovered():
					bg, fg, border = pal.BgHover, pal.FgHover, pal.BorderHover
				}
			}
			btn.Background(bg).Border(1, border)
			// antd FloatButton 渲染 Button（FloatButton.js:12,93-111），根
			// cursor 继承 button/style/index.js:33 的 pointer；禁用由
			// variant.js:244-246 的 &:disabled/&-disabled 覆盖为 not-allowed。
			// v1 无 loading/group API，BackTop 复用本 FloatButton 实现。
			if cfg.disabled {
				btn.Cursor(ui.CursorNotAllowed)
			} else {
				btn.Cursor(ui.CursorPointer)
			}
			// 独立悬浮按钮带二级阴影（boxShadowSecondary）；暗色主题阴影几乎不可见。
			btn.Shadow(0, t.Space(1.5), t.Space(4), 0, internal.PanelShadow(t))
			btn.Children(func() {
				// 图标 = fontSizeIcon × 1.5 = 18px（antd floatButtonIconSize）。
				if cfg.description != "" {
					// antd .ant-float-btn：flex-direction column、gap 2px、文字 fontSizeSM。
					ui.Column(c).AlignItems(ui.Center).Gap(t.Space(0.5)).Children(func() {
						Icon(c, cfg.icon, IconSizeDIP(internal.Rem(t, 1.29)), IconColor(fg))
						ui.Text(c, cfg.description).TextColor(fg).FontSize(internal.FontText(t, 0.86)).SingleLine()
					})
					return
				}
				Icon(c, cfg.icon, IconSizeDIP(internal.Rem(t, 1.29)), IconColor(fg))
				if cfg.description != "" {
					ui.Text(c, cfg.description).TextColor(fg).FontSize(internal.FontText(t, 0.86)).SingleLine()
				}
			})
			btn.Disabled(cfg.disabled).DimDisabled(false)
			// 无障碍名称：有气泡提示用提示文字，否则用文字内容。
			if name := cfg.tooltip; name != "" {
				btn.Label(name)
			} else if cfg.description != "" {
				btn.Label(cfg.description)
			}
			if btn.Clicked() && !cfg.disabled && cfg.onClick != nil {
				cfg.onClick()
			}
		}
		// 定位落在最外层元素上（有气泡时是 Tooltip 的宿主行），保证气泡锚点
		// 有真实的尺寸。
		var el ui.Element
		if cfg.tooltip != "" {
			el = Tooltip(c, cfg.tooltip, build)
		} else {
			build()
			el = btn
		}
		if fixed {
			el.Absolute().Right(t.Space(cfg.right)).Bottom(t.Space(cfg.bottom))
		}
	}
	if cfg.inline {
		host.Children(func() { place(false) })
		return host
	}
	ui.Overlay(c, func() { place(true) })
	return host
}

// BackTop 回到顶部按钮（antd FloatButton.BackTop 的桌面形态）：Up 图标的圆形
// 悬浮按钮。桌面无页面滚动概念，点击行为由调用方经 FloatOnClick 把视图滚回顶部：
//
//	if app.scrolled {
//	    ant.BackTop(c, ant.FloatOnClick(app.scrollTop))
//	}
func BackTop(c *ui.Context, opts ...FloatButtonOption) ui.Element {
	base := []FloatButtonOption{FloatIcon(Up), FloatTooltip(loc().BackTop)}
	return FloatButton(c, append(base, opts...)...)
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
func Anchor(c *ui.Context, active *string, items []AnchorItem, opts ...AnchorOption) ui.Element {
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
	col := ui.Column(c).Width(t.Space(cfg.width))
	// antd Anchor：左侧一条贯穿整个目录的 2px colorSplit 轨道（.ant-anchor::before，
	// height:100%），激活项处叠加 2px 主色墨条。此前每项各画一段深灰短条、项间留空，
	// 看起来像三枚短划而不是轨道。墨条与轨道都画在列的 DrawOver 里，位置随条目
	// 高度推算，条目自身不再画指示条。
	itemH, inkH := t.Space(9), t.Space(7)
	col.DrawOver(func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 2, H: r.H}, internal.SplitColor(t), 0)
		for i := range items {
			if items[i].ID == *active {
				p.Fill(ui.Rect{X: r.X, Y: r.Y + itemH*float32(i) + (itemH-inkH)/2, W: 2, H: inkH}, t.Accent, 0)
			}
		}
	})
	col.Children(func() {
		for _, it := range items {
			// antd 垂直 Anchor 条目左对齐 + 左侧指示条：ButtonBase 默认居中，
			// 不定 Justify(Start) 时文字会在整列里水平居中、左边缘与
			// 卡片标题对不齐，标签长短不同时还会参差。
			item := ui.ButtonBase(c).FillWidth().
				// antd .ant-anchor-link：padding 7px 0 7px 16px，高 36；轨道占最左 2px，
				// 文字从 16px 起。
				Height(itemH).
				Padding(0, 0, 0, t.Space(4)).
				Radius(t.Radius * 0.67).
				Justify(ui.Start).Gap(t.Space(1))
			current := it.ID == *active
			if !current && item.Hovered() {
				item.Background(internal.FillSecondary(t))
			}
			item.Children(func() {
				fg := t.Text // antd link-title 为 colorText，仅激活项为 colorPrimary
				if current {
					fg = t.Accent
				}
				// antd Anchor：左侧 2px 墨线指示当前项（标题前），文字取主色。
				ui.Box(c).Width(0).Height(0). // 占位：指示条改由列的 DrawOver 统一绘制（连续轨道 + 激活墨条）
								Background(fg).Radius(t.Space(0.25))
				ui.Text(c, it.Label).TextColor(fg).FontSize(t.FontSize).SingleLine()
			})
			if item.Clicked() {
				*active = it.ID
				if cfg.onSelect != nil {
					cfg.onSelect(it.ID)
				}
			}
		}
	})
	return col
}

// ---------- BorderBeam ----------

// BorderBeam 边框流光（本库自建的装饰效果，非 antd 组件）：用主题色渐变做一圈流光边框，
// 内容由 content 构建（简化：静态渐变，未做旋转动画）：
//
//	ant.BorderBeam(c, func() { ant.Card(c, "卡片", func() { ... }) })
func BorderBeam(c *ui.Context, content func()) ui.Element {
	t := c.Theme()
	box := ui.Box(c).Padding(t.Space(1)/2).Radius(t.Radius).
		Border(t.Space(1)/2, t.Accent)
	box.BorderConicGradient(ui.ConicGradient{Stops: []ui.GradientStop{
		{At: 0, Color: t.Accent},
		{At: 0.35, Color: t.Success},
		{At: 0.7, Color: t.Warning},
		{At: 1, Color: t.Accent},
	}})
	box.Children(func() {
		inner := ui.Column(c).FillWidth().Padding(t.Space(3)).
			Radius(t.Radius).Background(t.Surface)
		inner.Children(content)
	})
	return box
}

// ---------- Masonry ----------

// Masonry 瀑布流（本库自建的布局，非 antd 组件）：条目按列轮流分配（第 i 项放进
// 第 i % cols 列），各列等宽、顶部对齐；不做虚拟滚动：
//
//	ant.Masonry(c, 3, []func(){ card1, card2, card3 })
func Masonry(c *ui.Context, cols int, items []func()) ui.Element {
	if cols < 1 {
		cols = 1
	}
	t := c.Theme()
	row := ui.Row(c).FillWidth().Gap(t.Space(3)).AlignItems(ui.Start)
	row.Children(func() {
		buckets := make([][]func(), cols)
		for i, it := range items {
			buckets[i%cols] = append(buckets[i%cols], it)
		}
		for _, bucket := range buckets {
			col := ui.Column(c).Grow(1).Gap(t.Space(3))
			col.Children(func() {
				for _, item := range bucket {
					item()
				}
			})
		}
	})
	return row
}
