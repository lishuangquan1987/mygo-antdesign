package ant

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/icon"
	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// ---------- Watermark ----------

// Watermark 水印（antd Watermark）：在内容之上平铺半透明文字，且不拦截输入：
//
//	ant.Watermark(c, "内部资料", func() { ant.Paragraph(c, "正文") })
//
// 水印只覆盖内容自身的矩形（antd 同样限制在包裹容器内），不铺满整窗：
// 覆盖层是窗口级的（ui.Overlay），用它绘制时必须按宿主矩形取范围，
// 否则整页（含侧栏、工具条）都会被铺满。
func Watermark(c *ui.Context, text string, content func()) ui.Element {
	t := c.Theme()
	host := ui.Column(c).FillWidth()
	// 宿主矩形在绘制阶段回写：覆盖层之后绘制，同帧即可读到。
	area := ui.Local(host, "ant.watermark.area", func() ui.Rect { return ui.Rect{} })
	host.Draw(func(_ *ui.Painter, r ui.Rect) { *area = r })
	host.Children(content)
	ui.Overlay(c, func() {
		layer := ui.Box(c).Fill().IgnoreInput(true).PassThrough()
		layer.Draw(func(p *ui.Painter, _ ui.Rect) {
			r := *area
			if r.W <= 0 || r.H <= 0 {
				return
			}
			size := internal.Rem(t, 0.9)
			col := t.Text.Alpha(0.08)
			stepX := t.Space(30)
			stepY := t.Space(18)
			// 首行/首列从宿主左上角起排（不偏移半格）：宿主高度不足半格时
			// （例如只包一行文字，22px < stepY/2=36px）原来循环一次都不执行，
			// 水印整块不渲染，示例看起来像控件坏了。末行/末列用 y+size 判定，
			// 保证字形不越出宿主矩形（TestWatermarkClipsToHost）。
			for y := r.Y; y+size <= r.Y+r.H; y += stepY {
				for x := r.X; x < r.X+r.W; x += stepX {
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
func Mentions(c *ui.Context, value *string, options []string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		o(cfg)
	}
	t := c.Theme()

	host := ui.Column(c).FillWidth()
	open := ui.Local(host, "ant.mentions.open", func() bool { return false })
	var field ui.Element
	host.Children(func() {
		ph := "输入 @ 提及成员"
		if cfg.ph != "" {
			ph = cfg.ph
		}
		opts := []InputOption{PlaceholderText(ph)}
		if cfg.disabled {
			opts = append(opts, InputDisabled(true))
		}
		if cfg.onChg != nil {
			opts = append(opts, OnChanged(cfg.onChg))
		}
		field = Input(c, value, opts...)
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
}

// TourOkText 完成按钮文字（默认「完成」）。
func TourOkText(s string) TourOption { return func(c *tourConfig) { c.okText = s } }

// TourSkipText 跳过按钮文字（默认「跳过」）。
func TourSkipText(s string) TourOption { return func(c *tourConfig) { c.skipText = s } }

// Tour 漫游引导（antd Tour，简化版）：右下角浮动卡片 + 上一步/下一步，
// 高亮锚定目标由应用自行处理；current 为当前步骤下标，open 为开关：
//
//	var open bool
//	var step int
//	ant.Tour(c, &open, []ant.TourStep{{Title: "欢迎", Description: "..."}}, &step)
func Tour(c *ui.Context, open *bool, steps []TourStep, current *int, opts ...TourOption) ui.Element {
	cfg := &tourConfig{okText: internal.Loc().TourDone, skipText: internal.Loc().TourSkip}
	for _, o := range opts {
		o(cfg)
	}
	t := c.Theme()
	host := ui.Row(c)
	if !*open || len(steps) == 0 {
		return host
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
				if Button(c, "上一步", Size(Small)).Clicked() {
					if *current > 0 {
						*current--
					}
				}
				next := "下一步"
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

type notificationConfig struct{ typ AlertType }

// NotificationType 通知类型（antd notification type）：显示语义色图标，
// 取值同 Alert（AlertSuccess / AlertInfo / AlertWarning / AlertError）。
func NotificationType(typ AlertType) NotificationOption {
	return func(c *notificationConfig) { c.typ = typ }
}

// Notification 通知卡片（antd Notification）：右上角浮层，带标题、描述与
// 关闭按钮；与底部轻提示 ant.Notify 的区别是位置与样式：
//
//	ant.Notification(c, &app.showNotice, "部署完成", "v0.3.0 已上线")
func Notification(c *ui.Context, open *bool, title, description string, opts ...NotificationOption) ui.Element {
	cfg := &notificationConfig{}
	for _, o := range opts {
		o(cfg)
	}
	t := c.Theme()
	host := ui.Row(c)
	if !*open {
		return host
	}
	ui.Overlay(c, func() {
		card := ui.Box(c).Absolute().Right(t.Space(6)).Top(t.Space(6)).
			Width(t.Space(70)).
			Padding(t.Space(3)).
			Radius(t.Radius).
			Background(t.Surface).
			Border(1, t.Border)
		card.Children(func() {
			row := ui.Row(c).FillWidth().Gap(t.Space(2)).AlignItems(ui.Start)
			row.Children(func() {
				// 类型图标：语义色圆底 + 矢量字形（与 Alert 同一套画法）。
				if cfg.typ != "" {
					badge := ui.Box(c).Size(t.Space(4), t.Space(4)).
						Radius(t.Space(2)).Background(alertColor(t, cfg.typ)).Center()
					badge.Children(func() { alertGlyph(c, cfg.typ, t.AccentText) })
				}
				body := ui.Column(c).Grow(1).Gap(t.Space(1))
				body.Children(func() {
					ui.Text(c, title).TextColor(t.Text).FontSize(internal.FontText(t, 0.95)).FontWeight(600)
					ui.Text(c, description).TextColor(t.TextMuted).FontSize(internal.FontText(t, 0.86))
				})
				closeBtn := ui.ButtonBase(c).Size(t.Space(5), t.Space(5)).Center().Label("关闭")
				closeBtn.Children(func() { icon.Icon(c, icon.Close, t.Space(2.5), icon.WithColor(t.TextMuted)) })
				if closeBtn.Clicked() {
					*open = false
				}
			})
		})
	})
	return host
}

// ---------- FloatButton ----------

// FloatButtonOption 定制 FloatButton。
type FloatButtonOption func(*floatButtonConfig)

type floatButtonConfig struct {
	right  float32 // 主题单位数
	bottom float32
}

// FloatButtonOffset 距窗口右下角的距离（单位数，默认 6）。
func FloatButtonOffset(right, bottom float32) FloatButtonOption {
	return func(c *floatButtonConfig) { c.right, c.bottom = right, bottom }
}

// FloatButton 悬浮按钮（antd FloatButton）：固定在窗口右下角的主色圆钮：
//
//	ant.FloatButton(c, "↑", func() { app.scrollTop() })
func FloatButton(c *ui.Context, label string, onClick func(), opts ...FloatButtonOption) ui.Element {
	cfg := &floatButtonConfig{right: 6, bottom: 6}
	for _, o := range opts {
		o(cfg)
	}
	t := c.Theme()
	host := ui.Row(c)
	ui.Overlay(c, func() {
		btn := ui.ButtonBase(c).Absolute().
			Right(t.Space(cfg.right)).Bottom(t.Space(cfg.bottom)).
			Size(t.Space(12), t.Space(12)).
			Radius(t.Space(6)).
			Background(t.Accent)
		btn.Children(func() {
			// 单字符（↑/+/？这类图标式文案）用大一号字号，否则 48px 圆钮里
			// 只有 16px 的字形墨迹（实测 ↑ 仅 10×14px），按钮显得空、笔画发虚。
			fs := internal.Rem(t, 1.14)
			if utf8.RuneCountInString(label) == 1 {
				fs = t.Space(6)
			}
			ui.Text(c, label).TextColor(t.AccentText).FontSize(fs)
		})
		if btn.Clicked() && onClick != nil {
			onClick()
		}
	})
	return host
}

// ---------- Anchor ----------

// AnchorItem 锚点项。
type AnchorItem struct {
	ID    string
	Label string
}

// AnchorOption 定制 Anchor。
type AnchorOption func(*anchorConfig)

type anchorConfig struct{ width float32 }

// AnchorWidth 锚点导航宽度（单位数，默认 40）。
func AnchorWidth(units float32) AnchorOption { return func(c *anchorConfig) { c.width = units } }

// Anchor 锚点导航（antd Anchor 的目录部分）：高亮当前项，点击回调由调用方
// 滚动到对应位置：
//
//	ant.Anchor(c, []ant.AnchorItem{{ID: "intro", Label: "介绍"}}, &app.active,
//	    func(id string) { app.scrollTo(id) })
func Anchor(c *ui.Context, items []AnchorItem, active *int, onSelect func(id string), opts ...AnchorOption) ui.Element {
	cfg := &anchorConfig{width: 40}
	for _, o := range opts {
		o(cfg)
	}
	t := c.Theme()
	col := ui.Column(c).Width(t.Space(cfg.width)).Gap(t.Space(1))
	col.Children(func() {
		for i, it := range items {
			// antd 垂直 Anchor 条目左对齐 + 左侧指示条：ButtonBase 默认居中，
			// 不定 Justify(Start) 时文字会在整列里水平居中、左边缘与
			// 卡片标题对不齐，标签长短不同时还会参差。
			item := ui.ButtonBase(c).FillWidth().
				Height(t.Space(7)).
				Padding(0, t.Space(2)).
				Radius(t.Radius * 0.67).
				Justify(ui.Start)
			if i == *active {
				item.Background(internal.SelectionBg(t))
			}
			item.Children(func() {
				fg := t.TextMuted
				if i == *active {
					fg = t.Accent
				}
				ui.Text(c, it.Label).TextColor(fg).FontSize(internal.FontText(t, 0.9)).SingleLine()
			})
			if item.Clicked() {
				*active = i
				if onSelect != nil {
					onSelect(it.ID)
				}
			}
		}
	})
	return col
}

// ---------- BorderBeam ----------

// BorderBeam 边框流光（antd BorderBeam）：用主题色渐变做一圈流光边框，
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

// Masonry 瀑布流（antd Masonry 的简化版）：按最短列贪心分配，列高均衡；
// 不做虚拟滚动：
//
//	ant.Masonry(c, 3, []func(*ui.Context){ card1, card2, card3 })
func Masonry(c *ui.Context, cols int, items []func(*ui.Context)) ui.Element {
	if cols < 1 {
		cols = 1
	}
	t := c.Theme()
	row := ui.Row(c).FillWidth().Gap(t.Space(3)).AlignItems(ui.Start)
	row.Children(func() {
		buckets := make([][]func(*ui.Context), cols)
		for i, it := range items {
			buckets[i%cols] = append(buckets[i%cols], it)
		}
		for _, bucket := range buckets {
			col := ui.Column(c).Grow(1).Gap(t.Space(3))
			col.Children(func() {
				for _, item := range bucket {
					item(c)
				}
			})
		}
	})
	return row
}
