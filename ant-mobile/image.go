package antmobile

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/netimage"
)

// Image（antd-mobile v5.43.0 Image 换肤，docs/design/16 §6.4）。
//
// 包装 MyGo 的 netimage.Image：加载中占位、加载完成淡入、磁盘/内存缓存；
// 尺寸、圆角、填充方式、占位色可配，点击回调可选。远程 URL 与本地路径
// 都由 netimage 的加载器处理。

// ImageFitKind 图片填充方式（antd-mobile fit 属性）。
type ImageFitKind string

const (
	// ImageFitContain 保持比例完整显示（留白）。
	ImageFitContain ImageFitKind = "contain"
	// ImageFitFill 拉伸填满（antd-mobile 默认 fit='fill'）。
	ImageFitFill ImageFitKind = "fill"
	// ImageFitCover 保持比例铺满（裁切超出部分）。
	ImageFitCover ImageFitKind = "cover"
	// ImageFitScaleDown 小图原尺寸、大图按 Contain 缩小。
	ImageFitScaleDown ImageFitKind = "scale-down"
)

// ImageOption 定制图片。
type ImageOption func(*imageConfig)

type imageConfig struct {
	fit         ImageFitKind
	widthDIP    float32
	heightDIP   float32
	radiusDIP   float32
	placeholder s.Color
	onClick     func()
	label       string
}

// ImageFit 设置填充方式（默认 Fill）。
func ImageFit(k ImageFitKind) ImageOption { return func(c *imageConfig) { c.fit = k } }

// ImageWidthDIP 图片宽度（裸 DIP；antd-mobile Image 默认 100% 宽时由调用方给）。
func ImageWidthDIP(dip float32) ImageOption { return func(c *imageConfig) { c.widthDIP = dip } }

// ImageHeightDIP 图片高度（裸 DIP）。
func ImageHeightDIP(dip float32) ImageOption { return func(c *imageConfig) { c.heightDIP = dip } }

// ImageRadiusDIP 圆角（裸 DIP）。
func ImageRadiusDIP(dip float32) ImageOption { return func(c *imageConfig) { c.radiusDIP = dip } }

// ImagePlaceholder 加载中占位色（默认 FillContent）。
func ImagePlaceholder(color s.Color) ImageOption {
	return func(c *imageConfig) { c.placeholder = color }
}

// ImageOnClick 点击回调。
func ImageOnClick(fn func()) ImageOption { return func(c *imageConfig) { c.onClick = fn } }

// ImageAriaLabel 无障碍朗读名。
func ImageAriaLabel(label string) ImageOption { return func(c *imageConfig) { c.label = label } }

// Image 显示一张图片（加载中占位、加载后淡入；默认 fit=fill 拉伸填满）。
// src 可以是 http(s) URL（经 netimage 缓存 / 异步加载），也可以是**内联 SVG
// 标记**（以 `<svg` 开头）——本地直接解析渲染、无需网络，适合内嵌插画 / 离线
// 示例 / 作为 ImageUploader 的本地预览源；此时 ImagePlaceholder 被忽略。
//
//	antmobile.Image("https://example.com/a.png",
//	    antmobile.ImageWidthDIP(120), antmobile.ImageHeightDIP(80),
//	    antmobile.ImageRadiusDIP(8), antmobile.ImageFit(antmobile.ImageFitCover))
func Image(src string, opts ...ImageOption) ui.Element {
	cfg := imageConfig{fit: ImageFitFill}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	if cfg.fit == "" {
		cfg.fit = ImageFitFill
	}
	fit := ui.FillBox
	switch cfg.fit {
	case ImageFitContain:
		fit = ui.Contain
	case ImageFitCover:
		fit = ui.Cover
	case ImageFitScaleDown:
		fit = ui.ScaleDown
	}
	placeholder := cfg.placeholder
	if placeholder == (s.Color{}) {
		c := ui.Current()
		if tok := tokenOf(c); tok != nil {
			placeholder = tok.FillContent
		} else if th := themeOf(c); th != nil {
			placeholder = th.Surface
		}
	}
	var el ui.Element
	local := false
	if trimmed := strings.TrimSpace(src); strings.HasPrefix(trimmed, "<svg") {
		// 本地内联 SVG：同步解析，离线可用（失败时回退 URL 加载路径）。
		if svg, err := ui.ParseSVG([]byte(trimmed)); err == nil {
			img := ui.Image(svg)
			img.Fit(fit)
			el = img.Element
			local = true
		}
	}
	if !local {
		el = netimage.Image(src, netimage.Options{
			Placeholder: placeholder,
			Fit:         fit,
		})
	}
	attrs := []s.Attr{}
	if cfg.widthDIP > 0 {
		attrs = append(attrs, s.Width(cfg.widthDIP))
	}
	if cfg.heightDIP > 0 {
		attrs = append(attrs, s.Height(cfg.heightDIP))
	}
	if cfg.radiusDIP > 0 {
		attrs = append(attrs, s.Radius(cfg.radiusDIP))
	}
	if len(attrs) > 0 {
		el.Style(attrs...)
	}
	if cfg.label != "" {
		el.Label(cfg.label)
	}
	if cfg.onClick != nil {
		// Image 没有可见文字内容：只有 ImageAriaLabel 提供名字时才提升为
		// 可聚焦 RoleButton；无名字时仅保留指针点击。
		el = makeClickable(el, cfg.label, cfg.onClick)
	}
	return el
}
