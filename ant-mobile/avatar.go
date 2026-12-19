package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Avatar（antd-mobile v5.43.0 Avatar 换肤自建，docs/design/16 §6.4）。
//
// 视觉规格（avatar.less）：默认 44px 见方、圆角 4px（antd-mobile 的头像
// 不是圆形，方形圆角是它的默认形态）；内容三种：图片（ui.Image）、文字、
// 图标。文字头像按 antd-mobile 文档的用法配 Box 灰底 + 主文本色。

// AvatarOption 定制头像。
type AvatarOption func(*avatarConfig)

type avatarConfig struct {
	size    float32 // DIP；0 = 44
	radius  float32 // -1 = 未设置（默认 4）
	onClick func()
	label   string
}

// AvatarSizeDIP 覆盖头像边长（裸 DIP；默认 44）。
func AvatarSizeDIP(dip float32) AvatarOption { return func(cfg *avatarConfig) { cfg.size = dip } }

// AvatarRadiusDIP 覆盖圆角（裸 DIP；默认 4，传 0 即直角）。
func AvatarRadiusDIP(dip float32) AvatarOption { return func(cfg *avatarConfig) { cfg.radius = dip } }

// AvatarOnClick 点击回调。
func AvatarOnClick(fn func()) AvatarOption { return func(cfg *avatarConfig) { cfg.onClick = fn } }

// AvatarAriaLabel 无障碍朗读名。
func AvatarAriaLabel(label string) AvatarOption { return func(cfg *avatarConfig) { cfg.label = label } }

// AvatarText 文字头像：Box 灰底 + 主文本色、字号随边长缩放（约 0.36 倍）。
//
//	antmobile.AvatarText("李")
func AvatarText(label string, opts ...AvatarOption) ui.Element {
	cfg := avatarConfig{}
	applyAvatar(&cfg, opts)
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	size, radius := float32(44), tok.RadiusS
	bg := tok.Box
	if tok == nil {
		bg = themeOf(c).Surface
	} else {
		radius = tok.RadiusS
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
	finishAvatar(el, &cfg)
	return el
}

// AvatarImage 图片头像：固定边长、圆角，加载占位用 Box 底。
//
//	antmobile.AvatarImage(ui.Image(nil)) // 由应用传入已配置的图片元素
func AvatarImage(img ui.Element, opts ...AvatarOption) ui.Element {
	cfg := avatarConfig{}
	applyAvatar(&cfg, opts)
	c := ui.Current()
	tok := tokenOf(c)
	size, radius := float32(44), float32(4)
	if tok != nil {
		radius = tok.RadiusS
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
		s.AlignSelf(s.Start),
	)
	el.Children(func() {
		img.Style(s.Width(size), s.Height(size))
	})
	finishAvatar(el, &cfg)
	return el
}

// AvatarIcon 图标头像：Box 灰底居中一个主题图标。
//
//	antmobile.AvatarIcon(antmobile.Icon(antmobile.IconUserOutline))
func AvatarIcon(icon ui.Element, opts ...AvatarOption) ui.Element {
	cfg := avatarConfig{}
	applyAvatar(&cfg, opts)
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	size, radius := float32(44), tok.RadiusS
	bg := tok.Box
	if tok == nil {
		bg = themeOf(c).Surface
	} else {
		radius = tok.RadiusS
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
	})
	finishAvatar(el, &cfg)
	return el
}

func applyAvatar(cfg *avatarConfig, opts []AvatarOption) {
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
}

func finishAvatar(el ui.Element, cfg *avatarConfig) {
	if cfg.label != "" {
		el.Label(cfg.label)
	}
	if cfg.onClick != nil {
		el.OnClick(cfg.onClick)
	}
}

// avatarText 文字头像的文字色：主文本色。
func avatarText(tok *MobileToken, c *ui.Context) s.Color {
	if tok != nil {
		return tok.Text
	}
	return themeOf(c).Text
}
