package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Avatar（antd-mobile v5.43.0 Avatar 换肤自建，docs/design/16 §6.4）。
//
// 视觉规格（avatar.css）：默认 44px 见方、圆角 4px（antd-mobile 的头像
// 不是圆形，方形圆角是默认形态）；内容三种：图片、文字、图标。文字与图标
// 头像的底色取 Fallback 的 #EEEEEE（Border 同值），文字用主文本色。

// AvatarOption 定制头像。
type AvatarOption func(*avatarConfig)

type avatarConfig struct {
	size    float32 // DIP；0 = 44
	radius  float32 // -1 = 未设置（默认 4）
	onClick func()
	label   string
	hasBg   bool
	bg      s.Color
}

// AvatarSizeDIP 覆盖头像边长（裸 DIP；默认 44）。
func AvatarSizeDIP(dip float32) AvatarOption { return func(cfg *avatarConfig) { cfg.size = dip } }

// AvatarRadiusDIP 覆盖圆角（裸 DIP；默认 4，传 0 即直角）。
func AvatarRadiusDIP(dip float32) AvatarOption { return func(cfg *avatarConfig) { cfg.radius = dip } }

// AvatarOnClick 点击回调。
func AvatarOnClick(fn func()) AvatarOption { return func(cfg *avatarConfig) { cfg.onClick = fn } }

// AvatarAriaLabel 无障碍朗读名。
func AvatarAriaLabel(label string) AvatarOption { return func(cfg *avatarConfig) { cfg.label = label } }

// AvatarBackground 覆盖头像底色（本地扩展；默认文字 / 图标头像用灰底）。
// 用于主题色淡底头像或状态徽标，可配合 AvatarRadiusDIP、头像内的自定义颜色图标。
func AvatarBackground(c s.Color) AvatarOption {
	return func(cfg *avatarConfig) { cfg.hasBg, cfg.bg = true, c }
}

// AvatarText 文字头像：Box 灰底 + 主文本色、字号随边长缩放（约 0.36 倍）。
//
//	antmobile.AvatarText("李")
func AvatarText(label string, opts ...AvatarOption) ui.Element {
	cfg := applyAvatar(opts)
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	size, radius := float32(44), float32(4)
	bg := themeOf(c).Surface
	if tok != nil {
		bg = tok.Border
	}
	if cfg.hasBg {
		bg = cfg.bg
	}
	if cfg.size > 0 {
		size = cfg.size
	}
	if cfg.radius >= 0 {
		radius = cfg.radius
	}
	font := size * 0.36
	el := ui.Box().Style(
		s.Width(size), s.Height(size),
		s.Radius(radius),
		s.Background(bg),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.AlignSelf(s.Start),
	)
	el.Children(func() {
		ui.Text(label).Style(
			s.TextColor(avatarText(tok, c)),
			s.FontSize(font),
			s.SingleLine(true),
		)
	})
	finishAvatar(el, &cfg, label)
	return el
}

// AvatarImage 图片头像：固定边长、圆角，加载占位用 Box 底。
//
//	antmobile.AvatarImage(ui.Image(nil)) // 由应用传入已配置的图片元素
func AvatarImage(img ui.Element, opts ...AvatarOption) ui.Element {
	cfg := applyAvatar(opts)
	c := ui.Current()
	tok := tokenOf(c)
	size, radius := float32(44), float32(4)
	bg := themeOf(c).Surface
	if tok != nil {
		bg = tok.Border
	}
	if cfg.hasBg {
		bg = cfg.bg
	}
	if cfg.size > 0 {
		size = cfg.size
	}
	if cfg.radius >= 0 {
		radius = cfg.radius
	}
	el := ui.Box().Style(
		s.Width(size), s.Height(size),
		s.Radius(radius),
		s.Background(bg),
		s.Overflow(s.Clip),
		s.AlignSelf(s.Start),
	)
	el.Children(func() {
		img.Style(s.Width(size), s.Height(size))
		// img 在调用方求值参数时已挂到外层容器（ui.Element 是即时挂载的
		// 节点），这里把它移入头像框，避免出现「图片在外 + 空头像框」。
		img.ReparentTo(el)
	})
	finishAvatar(el, &cfg, "")
	return el
}

// AvatarIcon 图标头像：Box 灰底居中一个主题图标。
//
//	antmobile.AvatarIcon(antmobile.Icon(antmobile.IconUserOutline))
func AvatarIcon(icon ui.Element, opts ...AvatarOption) ui.Element {
	cfg := applyAvatar(opts)
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	size, radius := float32(44), float32(4)
	bg := themeOf(c).Surface
	if tok != nil {
		bg = tok.Border
	}
	if cfg.hasBg {
		bg = cfg.bg
	}
	if cfg.size > 0 {
		size = cfg.size
	}
	if cfg.radius >= 0 {
		radius = cfg.radius
	}
	el := ui.Box().Style(
		s.Width(size), s.Height(size),
		s.Radius(radius),
		s.Background(bg),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.AlignSelf(s.Start),
	)
	el.Children(func() {
		icon.Style(s.Align(s.Center))
		// 同 AvatarImage：调用方内联传入的图标先在当前父节点挂载，需要
		// 移入灰底头像框；否则会出现裸图标与空灰块并排。
		icon.ReparentTo(el)
	})
	finishAvatar(el, &cfg, "")
	return el
}

func applyAvatar(opts []AvatarOption) avatarConfig {
	// radius 零值即「直角」，故以 -1 作为未设置哨兵（默认 4px）。
	cfg := avatarConfig{radius: -1}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	return cfg
}

// finishAvatar 收尾头像的无障碍标签与点击语义。fallbackName 是可见文字
// 头像的正文；图标 / 图片头像没有正文，必须由 AvatarAriaLabel 提供名字，
// 缺名时只保留指针点击，不暴露无名的 RoleButton。
func finishAvatar(el ui.Element, cfg *avatarConfig, fallbackName string) {
	if cfg.label != "" {
		el.Label(cfg.label)
	}
	if cfg.onClick != nil {
		name := cfg.label
		if name == "" {
			name = fallbackName
		}
		makeClickable(el, name, cfg.onClick)
	}
}

// avatarText 文字头像的文字色：主文本色。
func avatarText(tok *MobileToken, c *ui.Context) s.Color {
	if tok != nil {
		return tok.Text
	}
	return themeOf(c).Text
}
