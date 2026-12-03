package ant

import (
	"strconv"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// TagColor 标签预设色系（antd Tag 的 color 属性常用子集）。
type TagColor string

const (
	TagColorDefault TagColor = "default"
	TagColorSuccess TagColor = "success"
	TagColorWarning TagColor = "warning"
	TagColorError   TagColor = "error"
	TagColorPrimary TagColor = "primary"
	TagColorMagenta TagColor = "magenta"
	TagColorCyan    TagColor = "cyan"
	TagColorGold    TagColor = "gold"
)

// tagColors 语义色到主题色的映射：antd 的彩色标签是「淡底 + 深字 +
// 淡描边」，全部从主题语义色派生（暗色主题自动成立）。
type tagPalette struct {
	Bg, Fg, Border ui.Color
}

func tagPal(t *ui.Theme, col TagColor) tagPalette {
	// 淡底以容器色（Surface）为混合基准，而不是页面底色：暗色下页面底色
	// 是纯黑，混出来的标签底比卡片还深，标签形状会消失。
	switch col {
	case TagColorSuccess:
		return tagPalette{BgColor(t, t.Success), t.Success, BorderColor(t, t.Success)}
	case TagColorWarning:
		return tagPalette{BgColor(t, t.Warning), t.Warning, BorderColor(t, t.Warning)}
	case TagColorError:
		return tagPalette{BgColor(t, t.Danger), t.Danger, BorderColor(t, t.Danger)}
	case TagColorPrimary:
		return tagPalette{BgColor(t, t.Accent), t.Accent, BorderColor(t, t.Accent)}
	case TagColorMagenta:
		// antd magenta-6 / -1；从 Danger 与 Warning 混出洋红调。
		m := t.Danger.Mix(t.Warning, 0.4)
		return tagPalette{m.Mix(t.Surface, 0.85), m, m.Mix(t.Surface, 0.6)}
	case TagColorCyan:
		// antd cyan-6 / -1；从 Success 与 Accent 混出青色调。
		m := t.Success.Mix(t.Accent, 0.5)
		return tagPalette{m.Mix(t.Surface, 0.85), m, m.Mix(t.Surface, 0.6)}
	case TagColorGold:
		m := t.Warning
		return tagPalette{m.Mix(t.Surface, 0.88), m.Mix(t.Text, 0.15), m.Mix(t.Surface, 0.65)}
	default:
		return tagPalette{internal.FillTertiary(t), t.Text, t.Border}
	}
}

// Tag 标签（antd Tag）。closable 时在标签尾部显示关闭按钮并触发 OnClose：
//
//	ant.Tag(c, "进行中", ant.TagSuccess())
//	ant.Tag(c, "可关闭", ant.TagClosable(func() { app.remove(id) }))
func Tag(c *ui.Context, text string, opts ...TagOption) ui.Element {
	cfg := &tagConfig{color: TagColorDefault}
	for _, o := range opts {
		o(cfg)
	}
	t := c.Theme()
	pal := tagPal(t, cfg.color)

	// Row：文字与关闭按钮横向排列（ui.Box 是纵向容器，会把关闭按钮堆到下一行）。
	el := ui.Row(c).Height(t.Space(5.5)).
		Padding(0, t.Space(1.5)).
		Radius(internal.ControlRadius(t, Small)). // antd tag 圆角 = borderRadiusSM
		Background(pal.Bg).
		Border(1, pal.Border)
	el.Children(func() {
		ui.Text(c, text).TextColor(pal.Fg).FontSize(internal.FontText(t, 0.86)).SingleLine()
		if cfg.closable {
			x := ui.ButtonBase(c).Size(t.Space(4), t.Space(4)).
				Radius(t.Space(2)).Center().MarginStart(t.Space(1)).Label("关闭")
			// antd 关闭图标 colorIcon（0.45），悬停 colorTextHeading。
			iconColor := internal.TextTertiary(t)
			if x.Hovered() {
				iconColor = t.Text
			}
			x.Children(func() {
				Icon(c, Close, t.Space(2.5), WithColor(iconColor))
			})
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
	color    TagColor
	closable bool
	onClose  func()
}

// TagSuccess 成功色标签。
func TagSuccess() TagOption { return func(c *tagConfig) { c.color = TagColorSuccess } }

// TagWarning 警告色标签。
func TagWarning() TagOption { return func(c *tagConfig) { c.color = TagColorWarning } }

// TagError 错误色标签。
func TagError() TagOption { return func(c *tagConfig) { c.color = TagColorError } }

// TagPrimary 品牌色标签。
func TagPrimary() TagOption { return func(c *tagConfig) { c.color = TagColorPrimary } }

// TagMagenta 洋红标签。
func TagMagenta() TagOption { return func(c *tagConfig) { c.color = TagColorMagenta } }

// TagCyan 青色标签。
func TagCyan() TagOption { return func(c *tagConfig) { c.color = TagColorCyan } }

// TagGold 金色标签。
func TagGold() TagOption { return func(c *tagConfig) { c.color = TagColorGold } }

// TagClosable 可关闭标签，关闭时回调。
func TagClosable(fn func()) TagOption { return func(c *tagConfig) { c.closable, c.onClose = true, fn } }

// BadgeOption 定制计数徽标。
type BadgeOption func(*badgeConfig)

type badgeConfig struct {
	color    *ui.Color // 徽标底色（默认 colorError）
	overflow int       // 封顶数值，超过显示「N+」（默认 99）
}

// BadgeColor 设置徽标底色（antd color，如品牌蓝 / 自定义色）。
func BadgeColor(col ui.Color) BadgeOption { return func(c *badgeConfig) { c.color = &col } }

// BadgeOverflow 设置封顶数值（antd overflowCount，默认 99）。
func BadgeOverflow(n int) BadgeOption { return func(c *badgeConfig) { c.overflow = n } }

// Badge 徽标（antd Badge）。count <= 0 不显示；超过封顶（默认 99）显示「99+」。
// 徽标高 20、12px 白字、1px 容器色描边，通过 Overlay + AttachTo 叠在内容右上角：
//
//	ant.Badge(c, 5, func() { ant.Button(c, "消息") })
//	ant.Badge(c, 120, func() { ant.Button(c, "消息") }, ant.BadgeOverflow(999))
func Badge(c *ui.Context, count int, fn func(), opts ...BadgeOption) ui.Element {
	cfg := &badgeConfig{overflow: 99}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	// 外层 Row 内的内容容器收缩为内容宽度，作为徽标定位锚点
	// （先于 Overlay 构建，同帧有效）。
	host := ui.Row(c).AlignItems(ui.Start)
	var anchor ui.Element
	host.Children(func() {
		anchor = ui.Row(c)
		anchor.Children(fn)
	})
	if count > 0 {
		ui.Overlay(c, func() {
			text := strconv.Itoa(count)
			if count > cfg.overflow {
				text = strconv.Itoa(cfg.overflow) + "+"
			}
			bg := t.Danger
			if cfg.color != nil {
				bg = *cfg.color
			}
			// antd .ant-badge-count：高 20、内边距 8、白字、1px colorBgContainer 描边。
			badge := ui.Box(c).
				MinHeight(t.Space(5)).
				Padding(0, t.Space(2)).
				Radius(t.Space(2.5)).
				Background(bg).
				Shadow(0, 0, 0, 1, t.Surface).
				AlignItems(ui.Center)
			badge.Children(func() {
				ui.Text(c, text).TextColor(t.AccentText).FontSize(internal.FontText(t, 0.86)).SingleLine()
			})
			// 徽标中心骑在内容右上角上。
			badge.AttachTo(anchor, ui.AnchorTopRight, ui.AnchorCenter)
		})
	}
	return host
}

// BadgeDot 红点徽标（antd Badge dot）：6px 红点、1px 容器色描边，叠在内容右上角。
func BadgeDot(c *ui.Context, fn func()) ui.Element {
	t := c.Theme()
	host := ui.Row(c).AlignItems(ui.Start)
	var anchor ui.Element
	host.Children(func() {
		anchor = ui.Row(c)
		anchor.Children(fn)
	})
	ui.Overlay(c, func() {
		dot := ui.Box(c).Size(t.Space(1.5), t.Space(1.5)).Radius(t.Space(0.75)).
			Background(t.Danger).Shadow(0, 0, 0, 1, t.Surface)
		dot.Children(func() {})
		dot.AttachTo(anchor, ui.AnchorTopRight, ui.AnchorCenter)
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
func badgeStatusColor(t *ui.Theme, k BadgeStatusKind) ui.Color {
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
		return t.TextMuted
	}
}

// BadgeStatus 状态徽标（antd Badge status）：彩色圆点 + 状态文字，用于
// 列表行的状态展示：
//
//	ant.BadgeStatus(c, ant.BadgeStatusSuccess, "运行中")
func BadgeStatus(c *ui.Context, kind BadgeStatusKind, text string) ui.Element {
	t := c.Theme()
	row := ui.Row(c).Gap(t.Space(1.5)).AlignItems(ui.Center)
	row.Children(func() {
		dot := ui.Box(c).Size(t.Space(1.5), t.Space(1.5)).Radius(t.Space(0.75)).
			Background(badgeStatusColor(t, kind))
		dot.Children(func() {})
		ui.Text(c, text).TextColor(t.Text).FontSize(t.FontSize).SingleLine()
	})
	return row
}

// AvatarOption 定制 Avatar。
type AvatarOption func(*avatarConfig)

type avatarConfig struct {
	size     internal.SizeKind
	square   bool
	color    *ui.Color
	fontSize float32
}

// AvatarSize 头像尺寸（antd size：小 24 / 中 32 / 大 40，默认中）。
func AvatarSize(s SizeKind) AvatarOption { return func(c *avatarConfig) { c.size = s } }

// AvatarSquare 方形（antd shape="square"，圆角 4；默认圆形）。
func AvatarSquare() AvatarOption { return func(c *avatarConfig) { c.square = true } }

// AvatarColor 自定义底色（antd style backgroundColor）。
func AvatarColor(col ui.Color) AvatarOption { return func(c *avatarConfig) { c.color = &col } }

// AvatarStyled 头像（antd Avatar）：首字回退、三档尺寸、圆 / 方形、自定义底色：
//
//	ant.AvatarStyled(c, "李")
//	ant.AvatarStyled(c, "Li", ant.AvatarSize(ant.Large), ant.AvatarSquare())
func AvatarStyled(c *ui.Context, name string, opts ...AvatarOption) ui.Element {
	cfg := &avatarConfig{size: internal.SizeMiddle}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	return avatarBuild(c, name, nil, cfg)
}

// AvatarEl 头像（antd Avatar）。name 提供首字符回退，image 可为 nil：
//
//	ant.AvatarEl(c, "李")
//	ant.AvatarEl(c, "Li", img)
func AvatarEl(c *ui.Context, name string, image ...*ui.Bitmap) ui.Element {
	var img *ui.Bitmap
	if len(image) > 0 {
		img = image[0]
	}
	return avatarBuild(c, name, img, &avatarConfig{size: internal.SizeMiddle})
}

// avatarBuild 自绘 antd Avatar：colorTextQuaternary 底 + 白色首字（字号 = 尺寸档字号），
// 圆形（方形圆角 4）；有图片时用图片填充并按形状裁切。
func avatarBuild(c *ui.Context, name string, img *ui.Bitmap, cfg *avatarConfig) ui.Element {
	t := c.Theme()
	size := internal.ControlHeight(t, internal.SizeOf(cfg.size))
	radius := size / 2
	if cfg.square {
		radius = internal.ControlRadius(t, Small)
	}
	bg := internal.TextQuaternary(t).Mix(t.Surface, 0.6)
	if img != nil {
		bg = t.Surface
	}
	if cfg.color != nil {
		bg = *cfg.color
	}
	el := ui.Box(c).Size(size, size).Center().Radius(radius).Background(bg).Clip()
	font := t.FontSize
	if cfg.size == internal.SizeLarge {
		font = internal.ControlFont(t, internal.SizeLarge)
	}
	el.Children(func() {
		if img != nil {
			ui.Image(c, img).Width(size).Height(size)
			return
		}
		initial := name
		if r := []rune(name); len(r) > 0 {
			initial = string(r[0])
		}
		ui.Text(c, initial).TextColor(t.AccentText).FontSize(font)
	})
	return el
}

// Card 卡片（antd Card）：头部（可选）、内容区、底部操作区（可选）。
//
//	ant.Card(c, "卡片标题", ant.CardExtra(func() { ... }), func() {
//	    ant.Paragraph(c, "卡片内容")
//	})
func Card(c *ui.Context, title string, body func(), opts ...CardOption) ui.Element {
	// antd 默认带边框（bordered=true），零值需显式归一。
	cfg := &cardConfig{bordered: true}
	for _, o := range opts {
		o(cfg)
	}
	t := c.Theme()

	el := ui.Column(c).FillWidth().
		Radius(internal.ControlRadius(t, Large)). // antd Card 圆角 = borderRadiusLG
		Background(t.Surface)
	if cfg.bordered {
		el.Border(1, internal.BorderSecondary(t)) // antd colorBorderSecondary
	}
	if cfg.hoverable && el.Hovered() {
		el.Shadow(0, t.Space(1.5), t.Space(3), 0, t.Text.Alpha(0.12))
	}
	el.Children(func() {
		if title != "" || cfg.extra != nil {
			headPadV, headPadH := t.Space(4), t.Space(6)
			if cfg.small {
				headPadV, headPadH = t.Space(2), t.Space(4)
			}
			head := ui.Row(c).FillWidth().
				Padding(headPadV, headPadH).
				Justify(ui.SpaceBetween).
				AlignItems(ui.Center)
			head.Children(func() {
				if title != "" {
					titleEl := ui.Text(c, title).FontWeight(600).TextColor(t.Text)
					if cfg.small {
						titleEl.FontSize(t.FontSize)
					} else {
						titleEl.FontSize(internal.ControlFont(t, Large))
					}
				}
				if cfg.extra != nil {
					cfg.extra(c)
				}
			})
			// 头部与内容之间的一条分隔线。
			line := ui.Box(c).FillWidth().Height(t.Space(1)).Border(1, internal.BorderSecondary(t))
			line.BorderWidth(0, 0, 1, 0)
			line.Children(func() {})
		}
		contentPad := t.Space(6)
		if cfg.small {
			contentPad = t.Space(4)
		}
		content := ui.Column(c).FillWidth().Padding(contentPad).Gap(t.Space(2))
		content.Children(body)
		if cfg.actions != nil {
			line := ui.Box(c).FillWidth().Height(t.Space(1)).Border(1, internal.BorderSecondary(t))
			line.BorderWidth(1, 0, 0, 0)
			line.Children(func() {})
			// 底部操作栏：每项上下外边距 12px（antd actionsLiMargin），均分宽度。
			foot := ui.Row(c).FillWidth().Padding(t.Space(3), 0).Gap(t.Space(2)).
				Justify(ui.SpaceAround).AlignItems(ui.Center)
			foot.Children(func() { cfg.actions(c) })
		}
	})
	return el
}

// CardOption 定制 Card。
type CardOption func(*cardConfig)

type cardConfig struct {
	extra     func(*ui.Context)
	actions   func(*ui.Context)
	bordered  bool
	hoverable bool
	small     bool
}

// CardBordered 是否显示边框（antd bordered，默认 true）。
func CardBordered(b bool) CardOption { return func(c *cardConfig) { c.bordered = b } }

// CardHoverable 悬停时抬升阴影（antd hoverable）。
func CardHoverable() CardOption { return func(c *cardConfig) { c.hoverable = true } }

// CardSmall 紧凑内边距（antd size="small"）：头尾与内容区都收紧。
func CardSmall() CardOption { return func(c *cardConfig) { c.small = true } }

// CardExtra 头部右侧附加内容。
func CardExtra(fn func(*ui.Context)) CardOption { return func(c *cardConfig) { c.extra = fn } }

// CardActions 底部操作区。
func CardActions(fn func(*ui.Context)) CardOption { return func(c *cardConfig) { c.actions = fn } }
