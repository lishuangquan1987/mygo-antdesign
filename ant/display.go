package ant

import (
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// tagColor 标签预设色系（antd Tag 的 color 属性常用子集）。包内类型：外部经
// TagSuccess / TagWarning 等 Option 设置，不直接使用枚举值。
type tagColor string

const (
	tagColorDefault tagColor = "default"
	tagColorSuccess tagColor = "success"
	tagColorWarning tagColor = "warning"
	tagColorError   tagColor = "error"
	tagColorPrimary tagColor = "primary"
	tagColorMagenta tagColor = "magenta"
	tagColorCyan    tagColor = "cyan"
	tagColorGold    tagColor = "gold"
)

// tagColors 语义色到主题色的映射：antd 的彩色标签是「淡底 + 深字 +
// 淡描边」，全部从主题语义色派生（暗色主题自动成立）。
type tagPalette struct {
	Bg, Fg, Border style.Color
}

func tagPal(t *ui.Theme, col tagColor) tagPalette {
	// 淡底以容器色（Surface）为混合基准，而不是页面底色：暗色下页面底色
	// 是纯黑，混出来的标签底比卡片还深，标签形状会消失。
	switch col {
	case tagColorSuccess:
		return tagPalette{BgColor(t, t.Success), t.Success, BorderColor(t, t.Success)}
	case tagColorWarning:
		return tagPalette{BgColor(t, t.Warning), t.Warning, BorderColor(t, t.Warning)}
	case tagColorError:
		return tagPalette{BgColor(t, t.Danger), t.Danger, BorderColor(t, t.Danger)}
	case tagColorPrimary:
		return tagPalette{BgColor(t, t.Accent), t.Accent, BorderColor(t, t.Accent)}
	case tagColorMagenta:
		// antd magenta 官方色板（generate("#EB2F96")）：此前用「预设紫 + 危险色」
		// 混出的品红调近似，现在与 cyan / gold 一样走 palette.go 的官方色板。
		m := PresetColor(t, PresetMagenta)
		return tagPalette{BgColor(t, m), m, BorderColor(t, m)}
	case tagColorCyan:
		// antd 预设色标签 = 色板 1 底 / 3 描边 / 7 文字（genPresetColor.js）；
		// cyan 走 palette.go 的官方色板（此前用 Success 混 Accent 近似，偏灰偏淡）。
		c := PresetColor(t, PresetCyan)
		return tagPalette{BgColor(t, c), ActiveColor(t, c), BorderColor(t, c)}
	case tagColorGold:
		g := PresetColor(t, PresetGold)
		return tagPalette{BgColor(t, g), ActiveColor(t, g), BorderColor(t, g)}
	default:
		return tagPalette{internal.FillTertiary(t), t.Text, t.Border}
	}
}

// Tag 标签（antd Tag）。TagClosable 时在标签尾部显示关闭按钮并触发
// TagOnClose：
//
//	ant.Tag(c, "进行中", ant.TagSuccess())
//	ant.Tag(c, "可关闭", ant.TagClosable(), ant.TagOnClose(func() { app.remove(id) }))
func Tag(text string, opts ...TagOption) ui.Element {
	c := ui.Current()
	cfg := &tagConfig{color: tagColorDefault}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	pal := tagPal(t, cfg.color)
	if cfg.custom != nil {
		// antd 自定义色标签（.ant-tag-has-color）：实底该色 + 白字，描边同底色。
		pal = tagPalette{*cfg.custom, white, *cfg.custom}
	} else if cfg.preset != nil {
		c := PresetColor(t, *cfg.preset)
		pal = tagPalette{BgColor(t, c), ActiveColor(t, c), BorderColor(t, c)}
	}

	// Row：文字与关闭按钮横向排列（ui.Box 是纵向容器，会把关闭按钮堆到下一行）。
	// TODO(mygo 1.0): .Height(t.Space(5.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(pal.Bg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(pal.Border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	el := ui.Row().Style(style.Height(t.Space(5.5)), style.AlignSelf(style.Start), style.Padding(0, t.Space(1.5)), style.Radius(internal.ControlRadius(t, Small)), style.Background(pal.Bg), style.BorderWidth(1), style.BorderColor(pal.Border))
	el.Children(func() {
		// TODO(mygo 1.0): .TextColor(pal.Fg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(text).Style(style.TextColor(pal.Fg), style.FontSize(internal.FontText(t, 0.86)), style.SingleLine(true))
		if cfg.closable {
			// TODO(mygo 1.0): .Size(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Radius(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MarginStart(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MarginStart(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			x := ui.ButtonBase().Style(style.Width(t.Space(4)), style.Height(t.Space(4)), style.Radius(t.Space(2)), style.Align(style.Center), style.Justify(style.Center), style.MarginStart(t.Space(1))).Label(loc().Close)
			// antd 关闭图标 colorIcon（0.45），悬停 colorTextHeading。
			iconColor := internal.TextTertiary(t)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if cfg.custom != nil {
				// 实底标签上的关闭图标跟随白字（antd .ant-tag-has-color .ant-tag-close-icon）。
				iconColor = white
			} else if x.Hovered() {
				iconColor = style.Palette.Text
			}
			x.Children(func() {
				Icon(Close, IconSizeDIP(t.Space(2.5)), IconColor(iconColor))
			})
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if x.Clicked() && cfg.onClose != nil {
				cfg.onClose()
			}
		}
	})
	return el
}

// TagOption 定制 Tag。
type TagOption func(*tagConfig)

type tagConfig struct {
	color    tagColor
	custom   *style.Color // 自定义实底色（TagColor）
	preset   *Preset      // 预设色板（TagPreset）
	closable bool
	onClose  func()
}

// TagColor 自定义实底标签（antd color 传任意色值）：底色与描边为该色、文字与
// 关闭图标为白色。语义色用 TagSuccess / TagPrimary 等，色板预设色（antd 的
// color="purple"）用 TagPreset，两者都是「淡底 + 深字 + 淡描边」：
//
//	ant.Tag(c, "自定义", ant.TagColor(ui.Hex("#87d068")))
func TagColor(col style.Color) TagOption {
	return func(c *tagConfig) { c.custom = &col; c.preset = nil }
}

// TagPreset 预设色板标签（antd color="purple" 这类预设色名）：底色取色板 1 阶、
// 文字 7 阶、描边 3 阶（与 antd genPresetColor 一致），暗色主题自动换表。可用的
// 预设见 Preset 常量（PresetBlue / PresetRed / PresetGreen / PresetGold /
// PresetPurple / PresetGeekblue / PresetCyan / PresetMagenta）；任意色值请用
// TagColor：
//
//	ant.Tag(c, "紫色", ant.TagPreset(ant.PresetPurple))
func TagPreset(p Preset) TagOption {
	return func(c *tagConfig) { c.preset = &p; c.custom = nil }
}

// TagSuccess 成功色标签。
func TagSuccess() TagOption { return func(c *tagConfig) { c.color = tagColorSuccess } }

// TagWarning 警告色标签。
func TagWarning() TagOption { return func(c *tagConfig) { c.color = tagColorWarning } }

// TagError 错误色标签。
func TagError() TagOption { return func(c *tagConfig) { c.color = tagColorError } }

// TagPrimary 品牌色标签。
func TagPrimary() TagOption { return func(c *tagConfig) { c.color = tagColorPrimary } }

// TagMagenta 洋红标签。
func TagMagenta() TagOption { return func(c *tagConfig) { c.color = tagColorMagenta } }

// TagCyan 青色标签。
func TagCyan() TagOption { return func(c *tagConfig) { c.color = tagColorCyan } }

// TagGold 金色标签。
func TagGold() TagOption { return func(c *tagConfig) { c.color = tagColorGold } }

// TagClosable 可关闭标签（显示关闭按钮）；关闭时的回调用 TagOnClose。
func TagClosable() TagOption { return func(c *tagConfig) { c.closable = true } }

// TagOnClose 点击关闭按钮时的回调（antd onClose；需同时 TagClosable）。
func TagOnClose(fn func()) TagOption { return func(c *tagConfig) { c.onClose = fn } }

// BadgeOption 定制计数徽标。
type BadgeOption func(*badgeConfig)

type badgeConfig struct {
	color    *style.Color // 徽标底色（默认 colorError）
	overflow int          // 封顶数值，超过显示「N+」（默认 99）
}

// BadgeColor 设置徽标底色（antd color，如品牌蓝 / 自定义色）。
func BadgeColor(col style.Color) BadgeOption { return func(c *badgeConfig) { c.color = &col } }

// BadgeOverflow 设置封顶数值（antd overflowCount，默认 99）。
func BadgeOverflow(n int) BadgeOption { return func(c *badgeConfig) { c.overflow = n } }

// Badge 徽标（antd Badge）：叠在子内容右上角的计数徽标，count <= 0 不显示，
// 超过封顶（默认 99）显示「99+」。与原生 ui.Badge(c, text) 不同——原生是行内
// 文字药丸，这里是 antd 的骑角计数；文字药丸请用 ui.Badge 或 ant.Tag。
// 徽标高 20、12px 白字、1px 容器色描边，通过 Overlay + AttachTo 叠在内容右上角：
//
//	ant.Badge(c, 5, func() { ant.Button(c, "消息") })
//	ant.Badge(c, 120, func() { ant.Button(c, "消息") }, ant.BadgeOverflow(999))
//
// badgeAnchor 徽标的内容容器：外层 Row 收缩为内容宽并作为绘制宿主，
// 内层 anchor 承载调用方内容；徽标骑在 anchor 的右上角。
func badgeAnchor(fn func()) (host, anchor ui.Element) {
	host = ui.Row().Style(style.Align(style.Start))
	host.Children(func() {
		anchor = ui.Row()
		anchor.Children(fn)
	})
	return host, anchor
}

func Badge(count int, fn func(), opts ...BadgeOption) ui.Element {
	c := ui.Current()
	cfg := &badgeConfig{overflow: 99}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	text := ""
	bg := style.Palette.Danger
	var bw, bh float32
	if count > 0 {
		text = strconv.Itoa(count)
		if count > cfg.overflow {
			text = strconv.Itoa(cfg.overflow) + "+"
		}
		if cfg.color != nil {
			bg = *cfg.color
		}
		bh = t.Space(5)
		bw = badgeWidth(t, text, bh)
	}
	host := ui.Row().Style(style.Align(style.Start))
	var anchor ui.Element
	host.Children(func() {
		anchor = ui.Row()
		anchor.Children(fn)
		if text != "" {
			// 透明文本节点：徽标本体由 DrawOver 绘制（见下），不在文本树里；
			// 这里补一个绝对定位（不占布局）的透明文本，供朗读与测试按文字定位。
			// TODO(mygo 1.0): .Top(-bh / 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Right(-bw / 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Right(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(text).Style(style.Position(style.Absolute), style.Top(-bh/2), style.Right(-bw/2), style.FontSize(internal.FontText(t, 0.86)), style.TextColor(style.Transparent), style.SingleLine(true))
		}
	})
	if count > 0 {
		// antd .ant-badge-count：高 20、内边距 8、白字、1px colorBgContainer 描边，
		// 中心骑在内容右上角上。画在 anchor 的 DrawOver 里而不是窗口级
		// ui.Overlay：Overlay 不随滚动容器裁剪——滚出视口的徽标会浮到粘性
		// 页头上，还会被 AttachTo 的窗口边缘避让钳到视口边、叠在无关内容上。
		font := internal.FontText(t, 0.86)
		// TODO(mygo 1.0): c.MeasureText is gone: lay the text out with ui.ShapeText, or its spans with ui.ShapeRichText, and read its Width and Height
		tw, th := c.MeasureText(1e9, ui.Span{Text: text, Style: style.FontSize(font)})
		// 徽标伸到宿主布局框之外：宿主提到兄弟之上绘制（ZIndex），否则间距很小时
		// 会被后绘制的相邻控件盖住（antd 徽标 z-index 高于同级内容）。
		// TODO(mygo 1.0): .ZIndex is an attribute now: put s.ZIndex(…) in the element's Style, given a signal or a function of the state
		host.ZIndex(1)
		anchor.DrawOver(func(p *ui.Painter, r ui.Rect) {
			b := ui.Rect{X: r.X + r.W - bw/2, Y: r.Y - bh/2, W: bw, H: bh}
			p.Fill(b, bg, bh/2)
			p.Border(b, style.Palette.Surface, 1, bh/2)
			p.Text(b.X+(bw-tw)/2, b.Y+(bh-th)/2, text, font, style.Palette.AccentText)
		})
	}
	return host
}

// badgeWidth 徽标宽度：文字宽 + 左右各 8px 内边距，不小于高度（圆形）。
func badgeWidth(t *ui.Theme, text string, h float32) float32 {
	c := ui.Current()
	// TODO(mygo 1.0): c.MeasureText is gone: lay the text out with ui.ShapeText, or its spans with ui.ShapeRichText, and read its Width and Height
	tw, _ := c.MeasureText(1e9, ui.Span{Text: text, Style: style.FontSize(internal.FontText(t, 0.86))})
	w := tw + t.Space(2)*2
	if w < h {
		w = h
	}
	return w
}

// BadgeDot 红点徽标（antd Badge dot）：6px 红点、1px 容器色描边，叠在内容右上角。
// 与 Badge 同样画在 anchor 的 DrawOver 里（随滚动容器裁剪，见 Badge）。颜色默认
// 为危险色，可用 BadgeColor 覆盖（如「在线」用成功色）：
//
//	ant.BadgeDot(c, func() { ant.Avatar(c, "李") })
//	ant.BadgeDot(c, func() { ant.Avatar(c, "李") }, ant.BadgeColor(c.Theme().Success))
func BadgeDot(fn func(), opts ...BadgeOption) ui.Element {
	c := ui.Current()
	cfg := &badgeConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	fill := style.Palette.Danger
	if cfg.color != nil {
		fill = *cfg.color
	}
	host, anchor := badgeAnchor(fn)
	host.ZIndex(1) // 红点伸到宿主布局框之外：在兄弟之上绘制（同 Badge）
	d := t.Space(1.5)
	anchor.DrawOver(func(p *ui.Painter, r ui.Rect) {
		b := ui.Rect{X: r.X + r.W - d/2, Y: r.Y - d/2, W: d, H: d}
		p.Fill(b, fill, d/2)
		p.Border(b, style.Palette.Surface, 1, d/2)
	})
	return host
}

// BadgeStatusKind 状态徽标类型（antd Badge status）。
type BadgeStatusKind int

const (
	BadgeStatusSuccess BadgeStatusKind = iota + 1
	BadgeStatusProcessing
	BadgeStatusDefault
	BadgeStatusError
	BadgeStatusWarning
)

// badgeStatusColor 状态色：成功绿、进行中主色、默认灰、错误红、警告橙。
func badgeStatusColor(t *ui.Theme, k BadgeStatusKind) style.Color {
	switch k {
	case BadgeStatusSuccess:
		return t.Success
	case BadgeStatusProcessing:
		return t.Accent
	case BadgeStatusError:
		return t.Danger
	case BadgeStatusWarning:
		return t.Warning
	default:
		// antd .ant-badge-status-default 的底色是 colorTextPlaceholder（.25 浅灰），
		// 不是次要文字色——浅灰才能表达「非活跃」。
		return internal.PlaceholderColor(t)
	}
}

// BadgeStatus 状态徽标（antd Badge status）：彩色圆点 + 状态文字，用于
// 列表行的状态展示：
//
//	ant.BadgeStatus(c, ant.BadgeStatusSuccess, "运行中")
func BadgeStatus(kind BadgeStatusKind, text string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// 圆点与文字的间距为 marginXS = 8px（antd .ant-badge-status-text）。
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(style.Gap(t.Space(2)), style.Align(style.Center))
	row.Children(func() {
		// TODO(mygo 1.0): .Size(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Radius(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(badgeStatusColor(t, kind)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		dot := ui.Box().Style(style.Width(t.Space(1.5)), style.Height(t.Space(1.5)), style.Radius(t.Space(0.75)), style.Background(badgeStatusColor(t, kind)))
		dot.Children(func() {})
		ui.Text(text).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize), style.SingleLine(true))
	})
	return row
}

// AvatarOption 定制 Avatar。
type AvatarOption func(*avatarConfig)

type avatarConfig struct {
	size   internal.SizeKind
	square bool
	color  *style.Color
	image  *ui.Bitmap
}

// AvatarImage 头像图片（antd src）；有图片时不显示首字。
func AvatarImage(img *ui.Bitmap) AvatarOption { return func(c *avatarConfig) { c.image = img } }

// AvatarSize 头像尺寸（antd size：小 24 / 中 32 / 大 40，默认中）。
func AvatarSize(s SizeKind) AvatarOption { return func(c *avatarConfig) { c.size = s } }

// AvatarSquare 方形（antd shape="square"，圆角 4；默认圆形）。
func AvatarSquare() AvatarOption { return func(c *avatarConfig) { c.square = true } }

// AvatarColor 自定义底色（antd style backgroundColor）。
func AvatarColor(col style.Color) AvatarOption { return func(c *avatarConfig) { c.color = &col } }

// Avatar 头像（antd Avatar）：首字回退、可选图片、三档尺寸、圆 / 方形、自定义底色。
// 与原生 ui.Avatar(c, name, image) 的差异：可选图片改为 AvatarImage 选项：
//
//	ant.Avatar(c, "李")
//	ant.Avatar(c, "Li", ant.AvatarImage(img), ant.AvatarSize(ant.Large), ant.AvatarSquare())
func Avatar(name string, opts ...AvatarOption) ui.Element {
	cfg := &avatarConfig{size: internal.SizeMiddle}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	return avatarBuild(name, cfg.image, cfg)
}

// avatarBuild 自绘 antd Avatar：colorTextQuaternary 底 + 白色首字（大档用
// 大号字体，小 / 中档用默认字号——与 antd 一致），圆形（方形圆角 4）；
// 有图片时用图片填充并按形状裁切。
func avatarBuild(name string, img *ui.Bitmap, cfg *avatarConfig) ui.Element {
	c := ui.Current()
	t := c.Theme()
	size := internal.ControlHeight(t, cfg.size)
	radius := size / 2
	if cfg.square {
		radius = internal.ControlRadius(t, Small)
	}
	bg := internal.TextQuaternary(t).Mix(t.Surface, 0.6)
	if img != nil {
		bg = style.Palette.Surface
	}
	if cfg.color != nil {
		bg = *cfg.color
	}
	// 不设 AlignSelf(Start)：它会覆盖父容器的交叉轴对齐（Row 的 AlignItems(Center)
	// 对头像失效，不同尺寸并排时顶边对齐）；antd Avatar 在 flex 行里随 align-items
	// 居中。Box 的宽高已显式给定，Column 的交叉轴拉伸不会把它拉宽。
	// TODO(mygo 1.0): .Size(size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(radius) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(bg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	el := ui.Box().Style(style.Width(size), style.Height(size), style.Align(style.Center), style.Justify(style.Center), style.Radius(radius), style.Background(bg), style.Overflow(style.Clip))
	font := t.FontSize
	if cfg.size == internal.SizeLarge {
		font = internal.ControlFont(t, internal.SizeLarge)
	}
	el.Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if img != nil {
			// TODO(mygo 1.0): .Width(size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Height(size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Image(img).Style(style.Width(size), style.Height(size))
			return
		}
		initial := name
		if r := []rune(name); len(r) > 0 {
			initial = string(r[0])
		}
		ui.Text(initial).Style(style.TextColor(style.Palette.AccentText), style.FontSize(font))
	})
	return el
}

// Card 卡片（antd Card）：头部（可选）、内容区、底部操作区（可选）。
//
//	ant.Card(c, "卡片标题", func() {
//	    ant.Paragraph(c, "卡片内容")
//	}, ant.CardExtra(func() { ant.Button(c, "更多", ant.ButtonText()) }))
func Card(title string, body func(), opts ...CardOption) ui.Element {
	// antd 默认带边框（bordered=true），零值需显式归一。
	c := ui.Current()
	cfg := &cardConfig{bordered: true}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()

	el := ui.Column().Style(style.Width(style.Fill), style.Radius(internal.ControlRadius(t, Large)), style.Background(style.Palette.
		Surface))
	if cfg.bordered {
		// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
		el.Border(1, internal.BorderSecondary(t)) // antd colorBorderSecondary
	}
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if cfg.hoverable && el.Hovered() {
		// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(s.BoxShadow{X, Y, Blur, Spread, Color}) in the element's Style, given a signal or a function of the state; an element's shadows, outer and inset, are one s.Shadow(first, more…), in their order
		el.Shadow(0, t.Space(1.5), t.Space(3), 0, style.Palette.Text.Alpha(0.12))
	}
	el.Children(func() {
		if title != "" || cfg.extra != nil {
			// antd Card 头部：内边距 0 24px、min-height 56（小号 0 12px / 38），
			// 标题与 extra 垂直居中——头部高度不随 extra 的高度变化（此前
			// 头部按内容撑高，带小号按钮与中号按钮的两个示例头部高度不一致）。
			headPadV, headPadH, headMinH := float32(0), t.Space(6), t.Space(14)
			if cfg.size == Small {
				headPadV, headPadH, headMinH = 0, t.Space(3), t.Space(9.5)
			}
			// TODO(mygo 1.0): .MinHeight(headMinH) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(headPadH) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			head := ui.Row().Style(style.Width(style.Fill), style.MinHeight(headMinH), style.Padding(headPadV, headPadH), style.Justify(style.SpaceBetween), style.Align(style.Center))
			head.Children(func() {
				if title != "" {
					titleEl := ui.Text(title).Style(style.FontWeight(600), style.TextColor(style.Palette.Text))
					if cfg.size == Small {
						// TODO(mygo 1.0): .FontSize is an attribute now: put s.FontSize(…) in the element's Style, given a signal or a function of the state
						titleEl.FontSize(t.FontSize)
					} else {
						// TODO(mygo 1.0): .FontSize is an attribute now: put s.FontSize(…) in the element's Style, given a signal or a function of the state
						titleEl.FontSize(internal.ControlFont(t, Large))
					}
				}
				if cfg.extra != nil {
					// 包一层居中的 Row：Button 自带 AlignSelf(Start)，直接放在头部
					// Row 里会贴到头部顶部，与垂直居中的标题错位。
					extra := ui.Row().Style(style.Align(style.Center))
					extra.Children(cfg.extra)
				}
			})
			// 头部与内容之间的一条分隔线。
			line := ui.Box().Style(style.Width(style.Fill), style.Height(internal.LineWidth), style.BorderWidth(1), style.BorderColor(internal.BorderSecondary(t))) // 1px 分隔线（此前盒子 4px 高，头部多出 3px）
			// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
			line.BorderWidth(0, 0, 1, 0)
			line.Children(func() {})
		}
		contentPad := t.Space(6)
		if cfg.size == Small {
			contentPad = t.Space(3) // antd 小号 Card 内容内边距 12px
		}
		// TODO(mygo 1.0): .Padding(contentPad) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		content := ui.Column().Style(style.Width(style.Fill), style.Padding(contentPad), style.Gap(t.Space(2)))
		content.Children(body)
		if cfg.actions != nil {
			line := ui.Box().Style(style.Width(style.Fill), style.Height(internal.LineWidth), style.BorderWidth(1), style.BorderColor(internal.BorderSecondary(t))) // 1px 分隔线（此前盒子 4px 高，头部多出 3px）
			// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
			line.BorderWidth(1, 0, 0, 0)
			line.Children(func() {})
			// 底部操作栏：每项上下外边距 12px（antd actionsLiMargin），均分宽度，
			// 相邻项之间一条 colorBorderSecondary 竖线（antd li 的 border-inline-start）。
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			foot := ui.Row().Style(style.Width(style.Fill), style.Padding(t.Space(3), 0), style.Gap(t.Space(2)), style.Justify(style.SpaceAround), style.Align(style.Center)).
				Dividers(style.Rule{Width: 1, Color: internal.BorderSecondary(t)})
			foot.Children(cfg.actions)
		}
	})
	return el
}

// CardOption 定制 Card。
type CardOption func(*cardConfig)

type cardConfig struct {
	extra     func()
	actions   func()
	bordered  bool
	hoverable bool
	size      SizeKind
}

// CardBordered 是否显示边框（antd bordered，默认 true）。
func CardBordered(b bool) CardOption { return func(c *cardConfig) { c.bordered = b } }

// CardHoverable 悬停时抬升阴影（antd hoverable）。
func CardHoverable() CardOption { return func(c *cardConfig) { c.hoverable = true } }

// CardSize 设置尺寸档（antd size）：Small 为紧凑内边距（头尾与内容区都
// 收紧），默认中档。
func CardSize(s SizeKind) CardOption { return func(c *cardConfig) { c.size = s } }

// CardExtra 头部右侧附加内容。
func CardExtra(fn func()) CardOption { return func(c *cardConfig) { c.extra = fn } }

// CardActions 底部操作区。
func CardActions(fn func()) CardOption { return func(c *cardConfig) { c.actions = fn } }
