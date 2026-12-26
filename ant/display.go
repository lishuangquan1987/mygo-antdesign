package ant

import (
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// tagColorMotion 对齐 antd 6.7.2 tag/style/index.js:32,42-50：.ant-tag 与
// .ant-tag-close-icon 都声明 `transition: all 200ms`（motionDurationMid，
// 未写 timing-function → CSS 默认 ease）；此前误用 internal.MotionMid 的
// antd motionEaseInOut。
var tagColorMotion = ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}

// cardHoverMotion 对齐 antd 6.7.2 card/style/index.js:253-259：
// `.ant-card-hoverable` 的 box-shadow / border-color 都是 200ms transition
// （motionDurationMid，未写 timing-function → CSS 默认 ease）；此前误用
// internal.MotionMid 的 antd motionEaseInOut。
var cardHoverMotion = ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}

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
		return tagPalette{BgColor(t, m), ActiveColor(t, m), BorderColor(t, m)}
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
// TagOnClose；TagOnClick 让标签本体可点击，并按 antd 规则在点击时播放
// Wave 扩散环（只有传了点击回调的 Tag 才有 Wave，纯展示 Tag 没有）：
//
//	ant.Tag("进行中", ant.TagSuccess(), ant.TagOnClick(func() { app.select(id) }))
//	ant.Tag("可关闭", ant.TagClosable(), ant.TagOnClose(func() { app.remove(id) }))
func Tag(text string, opts ...TagOption) ui.Element {
	c := ui.Current()
	cfg := &tagConfig{color: tagColorDefault}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	pal := tagPal(t, cfg.color)
	if cfg.custom != nil {
		// antd 自定义色标签（.ant-tag-has-color）：实底该色 + 白字，描边同底色。
		pal = tagPalette{*cfg.custom, white, *cfg.custom}
	} else if cfg.preset != nil {
		c := PresetColor(t, *cfg.preset)
		pal = tagPalette{BgColor(t, c), ActiveColor(t, c), BorderColor(t, c)}
	}

	// Row：文字与关闭按钮横向排列（ui.Box 是纵向容器，会把关闭按钮堆到下一行）。
	// antd 6.7.2 tag：paddingInline 7、内容高 18.86 + 1px 描边 ≈ 21、圆角 4；
	// 关闭图标距文字 paddingXXS-lineWidth = 3px（不含描边总宽 8/边）。
	el := ui.Row().Style(style.Height(t.Space(5.25)), style.AlignSelf(style.Start), style.Padding(0, t.Space(1.75)), style.Radius(internal.ControlRadius(t, Small)), style.Background(pal.Bg), style.BorderWidth(1), style.BorderColor(pal.Border), ui.Animate(&ui.Transition{Animation: tagColorMotion, Colors: true, Opacity: true}))
	el.Children(func() {
		ui.Text(text).Style(style.TextColor(pal.Fg), style.FontSize(internal.FontText(t, 0.86)), style.SingleLine(true))
		if cfg.closable {
			// Group + GroupHover 让关闭按钮悬停时图标转正文色（无需每帧轮询）。
			x := ui.ButtonBase().Style(style.Width(t.Space(4)), style.Height(t.Space(4)), style.Radius(t.Space(2)), style.Align(style.Center), style.Justify(style.Center), style.MarginStart(t.Space(0.75))).Group().Label(loc().Close)
			x.Children(func() {
				if cfg.custom != nil {
					// 实底标签上的关闭图标跟随白字（antd .ant-tag-has-color .ant-tag-close-icon）。
					Icon(Close, IconSizeDIP(t.Space(2.5)), IconColor(white))
				} else {
					// antd 关闭图标 colorIcon（0.45），悬停 colorTextHeading。
					Icon(Close, IconSizeDIP(t.Space(2.5))).Style(style.TextColor(internal.TextTertiary(t)), style.GroupHover(style.TextColor(style.Palette.Text)), ui.Animate(&ui.Transition{Animation: tagColorMotion, Colors: true}))
				}
			})
			x.OnClick(func() {
				if cfg.onClose != nil {
					cfg.onClose()
				}
			})
		}
	})
	if cfg.onClick != nil {
		// antd Tag isNeedWave = onClick != nil || child is <a>：点击回调在即
		// 触发 Wave；半径取标签圆角，颜色按 getTargetWaveColor 先取 border。
		// 关闭按钮是独立命中目标，其 OnClick 不会冒泡到这一层（antd 的
		// CloseIcon 也是 stopPropagation）。
		wave := attachClickWave(el, clickWaveConfig{
			radius:   internal.ControlRadius(t, Small),
			color:    func() style.Color { return pal.Border },
			fallback: t.Accent,
		})
		el.OnClick(func() {
			wave.start()
			cfg.onClick()
		})
	}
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
	onClick  func()
}

// TagColor 自定义实底标签（antd color 传任意色值）：底色与描边为该色、文字与
// 关闭图标为白色。语义色用 TagSuccess / TagPrimary 等，色板预设色（antd 的
// color="purple"）用 TagPreset，两者都是「淡底 + 深字 + 淡描边」：
//
//	ant.Tag("自定义", ant.TagColor(s.Hex("#87d068")))
func TagColor(col style.Color) TagOption {
	return func(c *tagConfig) { c.custom = &col; c.preset = nil }
}

// TagPreset 预设色板标签（antd color="purple" 这类预设色名）：底色取色板 1 阶、
// 文字 7 阶、描边 3 阶（与 antd genPresetColor 一致），暗色主题自动换表。可用的
// 预设见 Preset 常量（PresetBlue / PresetRed / PresetGreen / PresetGold /
// PresetPurple / PresetGeekblue / PresetCyan / PresetMagenta）；任意色值请用
// TagColor：
//
//	ant.Tag("紫色", ant.TagPreset(ant.PresetPurple))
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

// TagOnClick 点击标签本体时的回调（antd Tag onClick）。与 antd 一致，提供
// 点击回调的标签同时启用 Wave 点击反馈；关闭按钮的点击只走 TagOnClose，
// 不会误触这里的回调。
func TagOnClick(fn func()) TagOption { return func(c *tagConfig) { c.onClick = fn } }

// BadgeOption 定制计数徽标。
type BadgeOption func(*badgeConfig)

type badgeConfig struct {
	color    *style.Color // 徽标底色（默认 colorError）
	overflow int          // 封顶数值，超过显示「N+」（默认 99）
}

// BadgeColor 设置徽标底色（antd color，如品牌蓝 / 自定义色）。计数文字按
// WCAG AA 自动取白 / 深色：白字不足 4.5:1 时底色改用同色系 Active 阶，
// 仍不足的亮底（success / warning）改深色字。
func BadgeColor(col style.Color) BadgeOption { return func(c *badgeConfig) { c.color = &col } }

// BadgeOverflow 设置封顶数值（antd overflowCount，默认 99）。
func BadgeOverflow(n int) BadgeOption { return func(c *badgeConfig) { c.overflow = n } }

// Badge 徽标（antd Badge）：叠在子内容右上角的计数徽标，count <= 0 不显示，
// 超过封顶（默认 99）显示「99+」。与原生 ui.Badge(text) 不同——原生是行内
// 文字药丸，这里是 antd 的骑角计数；文字药丸请用 ui.Badge 或 ant.Tag。
// 徽标高 20、12px 白字、1px 容器色描边，通过 Overlay + AttachTo 叠在内容右上角：
//
//	ant.Badge(5, func() { ant.Button("消息") })
//	ant.Badge(120, func() { ant.Button("消息") }, ant.BadgeOverflow(999))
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
	t := ui.Untrack(c.Theme)
	text := ""
	bg := style.Palette.Danger
	fg := white
	var bw, bh float32
	if count > 0 {
		text = strconv.Itoa(count)
		if cfg.overflow >= 0 && count > cfg.overflow {
			text = strconv.Itoa(cfg.overflow) + "+"
		}
		if cfg.color != nil {
			bg = *cfg.color
		}
		// antd badgeTextColor = colorTextLightSolid（默认白），但 12px 红/绿底
		// 白字只有 3.27 / 2.27:1。这里在保持白字优先的前提下，按 WCAG AA
		// (4.5:1) 选色：白字不够先换同色系 Active 阶；仍不够（warning/success
		// 等亮底）改深色字，底色不变。
		bg, fg = badgeCountColors(t, bg)
		bh = t.Space(5)
		bw = badgeWidth(t, text, bh)
	}
	host := ui.Row().Style(style.Align(style.Start))
	if count > 0 {
		// 徽标伸到宿主布局框之外：宿主提到兄弟之上绘制（ZIndex），否则间距很小时
		// 会被后绘制的相邻控件盖住（antd 徽标 z-index 高于同级内容）。
		host.Style(style.ZIndex(1))
	}
	var anchor ui.Element
	host.Children(func() {
		anchor = ui.Row()
		anchor.Children(fn)
		if text != "" {
			// 透明文本节点：徽标本体由 DrawOver 绘制（见下），不在文本树里；
			// 这里补一个绝对定位（不占布局）的透明文本，供朗读与测试按文字定位。
			ui.Text(text).Style(style.Position(style.Absolute), style.Top(-bh/2), style.Right(-bw/2), style.FontSize(internal.FontText(t, 0.86)), style.TextColor(style.Transparent), style.SingleLine(true))
		}
	})
	if count > 0 {
		// antd .ant-badge-count：高 20、内边距 8、1px colorBgContainer 描边，
		// 中心骑在内容右上角上。画在 anchor 的 DrawOver 里而不是窗口级
		// ui.Overlay：Overlay 不随滚动容器裁剪——滚出视口的徽标会浮到粘性
		// 页头上，还会被 AttachTo 的窗口边缘避让钳到视口边、叠在无关内容上。
		font := internal.FontText(t, 0.86)
		// 用 ui.ShapeText 排版徽标文字，读取 Width / Height 用于居中。
		layout := ui.ShapeText(text, style.FontSize(font), 1e9)
		tw, th := layout.Width, layout.Height
		anchor.DrawOver(func(p *ui.Painter, r ui.Rect) {
			b := ui.Rect{X: r.X + r.W - bw/2, Y: r.Y - bh/2, W: bw, H: bh}
			p.Fill(b, bg, bh/2)
			p.Border(b, style.Palette.Surface, 1, bh/2)
			p.Text(layout, b.X+(bw-tw)/2, b.Y+(bh-th)/2, fg)
		})
	}
	return host
}

// badgeWidth 徽标宽度：文字宽 + 左右各 8px 内边距，不小于高度（圆形）。
func badgeWidth(t *ui.Theme, text string, h float32) float32 {
	tw := ui.ShapeText(text, style.FontSize(internal.FontText(t, 0.86)), 1e9).Width
	w := tw + t.Space(2)*2
	if w < h {
		w = h
	}
	return w
}

// badgeRelativeLuma 返回 WCAG 2.x 的相对亮度（sRGB 线性化，0..1）。不能用
// internal.Luma：它是 IsDark 用的加权亮度，没做 sRGB 线性化，算出的对比度
// 会把 #ff4d4f 的白字 3.27:1 高估成 ~2.1（口径不同）。
func badgeRelativeLuma(c style.Color) float64 {
	lin := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}

// badgeContrast 返回 a、b 的 WCAG 对比度（1..21）。
func badgeContrast(a, b style.Color) float64 {
	la, lb := badgeRelativeLuma(a), badgeRelativeLuma(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// badgeCountColors 给计数徽标挑底/字色：保底 4.5:1。白字能上就上（antd 观感）；
// 不够则先用同色系 Active 阶（亮红 / 主色 / 暗色 success 等可达标），仍不够的
// 亮底（success 亮、warning 亮暗）换深字，避免白字糊在 12px 数字上。
func badgeCountColors(t *ui.Theme, bg style.Color) (fill, fg style.Color) {
	// style.Palette.*（以及调用方传的 s.Palette.*）是绘制期才解析的符号色，
	// 先按当前主题解析，否则对比度会把它当成黑色占位。
	bg = t.Resolve(bg)
	if badgeContrast(white, bg) >= 4.5 {
		return bg, white
	}
	if alt := ActiveColor(t, bg); badgeContrast(white, alt) >= 4.5 {
		return alt, white
	}
	dark := internal.Ink(t) // 亮色主题黑字
	if t.Dark {
		dark = t.Background // 暗色主题背景为近黑，作暗字
	}
	if badgeContrast(dark, bg) > badgeContrast(white, bg) {
		return bg, dark
	}
	return bg, white
}

// BadgeDot 红点徽标（antd Badge dot）：6px 红点、1px 容器色描边，叠在内容右上角。
// 与 Badge 同样画在 anchor 的 DrawOver 里（随滚动容器裁剪，见 Badge）。颜色默认
// 为危险色，可用 BadgeColor 覆盖（如「在线」用成功色）：
//
//	ant.BadgeDot(func() { ant.Avatar("李") })
//	ant.BadgeDot(func() { ant.Avatar("李") }, ant.BadgeColor(s.Hex("#52c41a")))
func BadgeDot(fn func(), opts ...BadgeOption) ui.Element {
	c := ui.Current()
	cfg := &badgeConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	fill := style.Palette.Danger
	if cfg.color != nil {
		fill = *cfg.color
	}
	host, anchor := badgeAnchor(fn)
	host.Style(style.ZIndex(1)) // 红点伸到宿主布局框之外：在兄弟之上绘制（同 Badge）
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
//	ant.BadgeStatus(ant.BadgeStatusSuccess, "运行中")
func BadgeStatus(kind BadgeStatusKind, text string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	// 圆点与文字的间距为 marginXS = 8px（antd .ant-badge-status-text）。
	row := ui.Row().Style(style.Gap(t.Space(2)), style.Align(style.Center))
	row.Children(func() {
		color := badgeStatusColor(t, kind)
		dot := ui.Box().Style(style.Width(t.Space(1.5)), style.Height(t.Space(1.5)), style.Radius(t.Space(0.75)), style.Background(color))
		dot.Children(func() {
			if kind == BadgeStatusProcessing && !ui.Untrack(c.Preferences).ReduceMotion {
				// antd 6.7.2 .ant-badge-status-processing::after（badge/style/index.js:188-191）：
				// 1px 描边的圆环以 badgeProcessingDuration 1.2s、CSS ease-in-out
				// （animationTimingFunction: 'ease-in-out'）无限从 0.8 放大到 2.4、
				// 透明度 0.5→0（同文件 antStatusProcessing keyframes）。用两个绘制期 Keyframes 动画
				// （LivePose/LiveOpacity）：只改绘制，不跑绑定、不重建样式，只在
				// 存在「进行中」状态时请求帧；减少动态效果时不创建，等同静态。
				scale := ui.Keyframes([]ui.Keyframe{
					{At: 0, Value: 0.8},
					{At: 1200 * time.Millisecond, Value: 2.4, Ease: internal.EaseInOutCSS},
				}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
				fade := ui.Keyframes([]ui.Keyframe{
					{At: 0, Value: 0.5},
					{At: 1200 * time.Millisecond, Value: 0, Ease: internal.EaseInOutCSS},
				}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
				ring := ui.Box().Style(
					style.Position(style.Absolute), style.Left(0), style.Top(0),
					style.Width(t.Space(1.5)), style.Height(t.Space(1.5)),
					style.Radius(t.Space(0.75)), style.BorderWidth(1), style.BorderColor(HoverColor(t, color)),
					ui.LivePose(ui.AnimatedPose{Scale: scale}), ui.LiveOpacity(fade),
				)
				ring.Children(func() {})
			}
		})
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
// 与原生 ui.Avatar(name, image) 的差异：可选图片改为 AvatarImage 选项：
//
//	ant.Avatar("李")
//	ant.Avatar("Li", ant.AvatarImage(img), ant.AvatarSize(ant.Large), ant.AvatarSquare())
func Avatar(name string, opts ...AvatarOption) ui.Element {
	cfg := &avatarConfig{size: internal.SizeMiddle}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	return avatarBuild(name, cfg.image, cfg)
}

// avatarBuild 自绘 antd Avatar：colorTextQuaternary 底 + 白色首字（colorTextLightSolid；
// 各档字号均为 14px），圆形；方形圆角随档位 4 / 6 / 8（antd borderRadiusSM /
// borderRadius / borderRadiusLG）；有图片时用图片填充并按形状裁切。
func avatarBuild(name string, img *ui.Bitmap, cfg *avatarConfig) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	size := internal.ControlHeight(t, cfg.size)
	radius := size / 2
	if cfg.square {
		// antd avatarSizeStyle 按档位取 radius：small 4 / middle 6 / large 8。
		radius = internal.ControlRadius(t, cfg.size)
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
	el := ui.Box().Style(style.Width(size), style.Height(size), style.Align(style.Center), style.Justify(style.Center), style.Radius(radius), style.Background(bg), style.Overflow(style.Clip))
	// antd prepareComponentToken 的 textFontSize / LG / SM 均为 fontSize(14)，
	// 大号头像只是容器 40px，首字不放大。
	font := t.FontSize
	el.Children(func() {
		if img != nil {
			// 图片头像用 name 作可访问名称（antd src 头像的 alt；MyGo Image 的
			// Role 已是 RoleImage）。首字回退被图片取代，但朗读名不回退为空。
			ui.Image(img).Label(name).Style(style.Width(size), style.Height(size))
			return
		}
		initial := name
		if r := []rune(name); len(r) > 0 {
			// antd Avatar 对中文名取最后一个字符（「李双全」→「全」），
			// 非中文取首字母。
			if isCJK(r[0]) {
				initial = string(r[len(r)-1])
			} else {
				initial = string(r[0])
			}
		}
		// antd avatarColor = colorTextLightSolid：恒白，不随主色亮度翻转。
		ui.Text(initial).Style(style.TextColor(white), style.FontSize(font))
	})
	return el
}

// Card 卡片（antd Card）：头部（可选）、内容区、底部操作区（可选）。
//
//	ant.Card("卡片标题", func() {
//	    ant.Paragraph("卡片内容")
//	}, ant.CardExtra(func() { ant.Button("更多", ant.ButtonText()) }))
func Card(title string, body func(), opts ...CardOption) ui.Element {
	// antd 默认带边框（bordered=true），零值需显式归一。
	c := ui.Current()
	cfg := &cardConfig{bordered: true}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)

	elStyle := []style.Attr{
		style.Width(style.Fill),
		style.Radius(internal.ControlRadius(t, Large)),
		style.Background(style.Palette.Surface),
	}
	if cfg.bordered {
		// antd colorBorderSecondary 描边。
		elStyle = append(elStyle, style.BorderWidth(1), style.BorderColor(internal.BorderSecondary(t)))
	} else {
		// antd 对非 bordered 卡常驻加 boxShadowTertiary（三层轻阴影），去掉
		// 边框后仍能靠阴影与底色分层；此前只删了描边，卡片在白底上隐形。
		shadows := cardShadowTertiary(t)
		elStyle = append(elStyle, style.Shadow(shadows[0], shadows[1:]...))
	}
	if cfg.hoverable {
		// antd hoverable：悬停时边框变透明并换成 boxShadowCard 三档阴影，
		// box-shadow / border-color 走 motionDurationMid(200ms) 过渡。
		shadows := cardShadowHover(t)
		elStyle = append(elStyle,
			style.Hover(style.BorderColor(style.Transparent), style.Shadow(shadows[0], shadows[1:]...)),
			ui.Animate(&ui.Transition{Animation: cardHoverMotion, Shadow: true, Colors: true}),
		)
	}
	el := ui.Column().Style(elStyle...)
	el.Children(func() {
		if title != "" || cfg.extra != nil {
			// antd Card 头部：内边距 0 24px、min-height 56（小号 0 12px / 38），
			// 标题与 extra 垂直居中——头部高度不随 extra 的高度变化（此前
			// 头部按内容撑高，带小号按钮与中号按钮的两个示例头部高度不一致）。
			headPadV, headPadH, headMinH := float32(0), t.Space(6), t.Space(14)
			if cfg.size == Small {
				headPadV, headPadH, headMinH = 0, t.Space(3), t.Space(9.5)
			}
			head := ui.Row().Style(style.Width(style.Fill), style.MinHeight(headMinH), style.Padding(headPadV, headPadH), style.Justify(style.SpaceBetween), style.Align(style.Center))
			head.Children(func() {
				if title != "" {
					fontSize := internal.ControlFont(t, Large)
					if cfg.size == Small {
						fontSize = t.FontSize
					}
					ui.Text(title).Style(style.FontWeight(600), style.TextColor(style.Palette.Text), style.FontSize(fontSize))
				} else if cfg.extra != nil {
					// 无标题但有 extra：SpaceBetween 遇上单个子项会把 extra 贴左；
					// 插一个 Grow(1) 占位把 extra 推到右侧（antd extra 的
					// margin-inline-start:auto）。
					ui.Box().Style(style.Grow(1)).Children(func() {})
				}
				if cfg.extra != nil {
					// 包一层居中的 Row：Button 自带 AlignSelf(Start)，直接放在头部
					// Row 里会贴到头部顶部，与垂直居中的标题错位。
					extra := ui.Row().Style(style.Align(style.Center))
					extra.Children(cfg.extra)
				}
			})
			// 头部与内容之间的一条分隔线。
			line := ui.Box().Style(style.Width(style.Fill), style.Height(internal.LineWidth), style.BorderWidth(0, 0, 1, 0), style.BorderColor(internal.BorderSecondary(t))) // 1px 分隔线（此前盒子 4px 高，头部多出 3px）
			line.Children(func() {})
		}
		contentPad := t.Space(6)
		if cfg.size == Small {
			contentPad = t.Space(3) // antd 小号 Card 内容内边距 12px
		}
		content := ui.Column().Style(style.Width(style.Fill), style.Padding(contentPad), style.Gap(t.Space(2)))
		content.Children(body)
		if cfg.actions != nil || len(cfg.actionItems) > 0 {
			line := ui.Box().Style(style.Width(style.Fill), style.Height(internal.LineWidth), style.BorderWidth(1, 0, 0, 0), style.BorderColor(internal.BorderSecondary(t))) // 1px 分隔线（此前盒子 4px 高，头部多出 3px）
			line.Children(func() {})
			if len(cfg.actionItems) > 0 {
				// CardActionsEach：每个动作一个闭包 → 各占等宽一格（Row 内
				// Grow(1) 平均分配，等价 antd actions li 的 width:100/n%），内容
				// 居中，相邻格之间的竖线落在等分处。
				foot := ui.Row().Style(style.Width(style.Fill), style.Padding(t.Space(3), 0), style.Align(style.Center)).
					Dividers(style.Rule{Width: 1, Color: internal.BorderSecondary(t)})
				foot.Children(func() {
					for _, item := range cfg.actionItems {
						cell := ui.Row().Style(style.Grow(1), style.Justify(style.Center), style.Align(style.Center))
						cell.Children(item)
					}
				})
			} else {
				// 旧 CardActions(fn)：每项上下外边距 12px（antd actionsLiMargin），
				// 相邻项之间一条 colorBorderSecondary 竖线。单个闭包内子项数量
				// 构建期不可知（MyGo Children 只追加、不能枚举），保持 SpaceAround。
				foot := ui.Row().Style(style.Width(style.Fill), style.Padding(t.Space(3), 0), style.Gap(t.Space(2)), style.Justify(style.SpaceAround), style.Align(style.Center)).
					Dividers(style.Rule{Width: 1, Color: internal.BorderSecondary(t)})
				foot.Children(cfg.actions)
			}
		}
	})
	return el
}

// CardOption 定制 Card。
type CardOption func(*cardConfig)

type cardConfig struct {
	extra       func()
	actions     func()
	actionItems []func()
	bordered    bool
	hoverable   bool
	size        SizeKind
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

// CardActions 底部操作区（单个闭包，里面的子项全部由调用方放）。旧接口保持
// SpaceAround 排布：一个闭包里的子项构建期无法枚举/逐格包裹，三个以上不等宽
// 动作时中点不等分。需要 antd 的等宽操作格（li width:100/n%）请用
// CardActionsEach。
func CardActions(fn func()) CardOption { return func(c *cardConfig) { c.actions = fn } }

// CardActionsEach 底部操作区，每个动作一个构建闭包：每个动作各占等宽的一格
// 并居中，相邻格之间画 colorBorderSecondary 竖线，对齐 antd Card actions 的
// <li style="width:100/n%"> 等分。示例：
//
//	ant.CardActionsEach(
//	    func() { ant.Button("编辑", ant.ButtonText()) },
//	    func() { ant.Button("分享", ant.ButtonText()) },
//	)
//
// 旧的 CardActions(fn) 仍可用；它只有一个闭包，构建期无法枚举其中子项来逐格
// 包裹，所以保持 SpaceAround 排布（三项以上且宽度不等时中点不等分）。需要
// antd 等分时用 CardActionsEach。
func CardActionsEach(items ...func()) CardOption {
	return func(c *cardConfig) { c.actionItems = items }
}

// cardShadowColor 返回 antd 6.7.2 的阴影颜色：alias 里 boxShadow* 由
// colorShadow 乘系数派生——亮色 colorShadow = #000（alpha 即系数），暗色
// colorShadow = rgba(255,255,255,0.2)（系数再乘 0.2）。
func cardShadowColor(t *ui.Theme, alpha float32) style.Color {
	if t.Dark {
		return internal.Ink(t).Alpha(0.2 * alpha)
	}
	return internal.Ink(t).Alpha(alpha)
}

// cardShadowTertiary 是 antd boxShadowTertiary（无边框卡片的常驻阴影）：
//
//	0 1px 2px 0 rgba(0,0,0,.05), 0 1px 6px -1px rgba(0,0,0,.03), 0 2px 4px 0 rgba(0,0,0,.03)
//
// 长度经 t.Space 随密度缩放，颜色系数按主题明暗换基色。
func cardShadowTertiary(t *ui.Theme) []style.BoxShadow {
	return []style.BoxShadow{
		{Y: t.Space(0.25), Blur: t.Space(0.5), Color: cardShadowColor(t, 0.05)},
		{Y: t.Space(0.25), Blur: t.Space(1.5), Spread: -t.Space(0.25), Color: cardShadowColor(t, 0.03)},
		{Y: t.Space(0.5), Blur: t.Space(1), Color: cardShadowColor(t, 0.03)},
	}
}

// cardShadowHover 是 antd boxShadowCard（hoverable 卡片的悬停阴影）：
//
//	0 1px 2px -2px rgba(0,0,0,.16), 0 3px 6px 0 rgba(0,0,0,.12), 0 5px 12px 4px rgba(0,0,0,.09)
func cardShadowHover(t *ui.Theme) []style.BoxShadow {
	return []style.BoxShadow{
		{Y: t.Space(0.25), Blur: t.Space(0.5), Spread: -t.Space(0.5), Color: cardShadowColor(t, 0.16)},
		{Y: t.Space(0.75), Blur: t.Space(1.5), Color: cardShadowColor(t, 0.12)},
		{Y: t.Space(1.25), Blur: t.Space(3), Spread: t.Space(1), Color: cardShadowColor(t, 0.09)},
	}
}

// isCJK 判断 rune 是否为 CJK 统一表意文字（含扩展 A；与 antd Avatar 的
// 中文字符判断同口径），Avatar 对中文名取末字回退。
func isCJK(r rune) bool {
	return (r >= 0x4E00 && r <= 0x9FFF) || (r >= 0x3400 && r <= 0x4DBF)
}
