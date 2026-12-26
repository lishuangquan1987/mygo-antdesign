package antmobile

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Button（antd-mobile v5.43.0 Button 换肤，docs/design/16 §6.1）。
//
// 视觉规格（button.less）：padding 7px 12px、字号第 9 档（17px）、行高 1.4、
// 圆角 4px（RadiusS）、描边 1px（--adm-color-border）；按压态是黑色 8% 叠加
// （::before text-dark-solid opacity .08），不是桌面 antd 的换底色。
// color 非 default 时整颗按钮以语义色为底、白字；fill=outline 反转为透明底 +
// 语义色文字；fill=none 无描边。尺寸三档：mini/small 上下 3px（mini 字号
// 主档 13px、small 第 7 档 15px）、middle 默认、large 上下 11px + 第 10 档
// 18px。disabled 与 loading 均整体 40% 不透明度；loading 另把内容替换为
// DotLoading + 可选 loadingText，点击被拦截。
//
// 与 ui.Button / ant.Button 语义不同：antd-mobile 没有 danger 独立属性
// （danger 用 ColorDanger 表达），shape 的 rounded 是全圆角胶囊。

// ButtonOption 定制 Button。
type ButtonOption func(*controlConfig)

func applyButton(cfg *controlConfig, opts []ButtonOption) {
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
}

// ButtonColor 设置语义色（default / primary / success / warning / danger）。
func ButtonColor(k ColorKind) ButtonOption { return func(c *controlConfig) { c.color = k } }

// ButtonFill 设置填充方式（solid / outline / none，默认 solid）。
func ButtonFill(k FillKind) ButtonOption { return func(c *controlConfig) { c.fill = k } }

// ButtonShape 设置形状（default / rounded / rectangular）。
func ButtonShape(k ShapeKind) ButtonOption { return func(c *controlConfig) { c.shape = k } }

// ButtonSize 设置尺寸（mini / small / middle / large）。
func ButtonSize(k SizeKind) ButtonOption { return func(c *controlConfig) { c.size = k } }

// ButtonBlock 宽度撑满父容器（antd-mobile block）。
func ButtonBlock() ButtonOption { return func(c *controlConfig) { c.block = true } }

// ButtonDisabled 禁用（不响应点击，40% 不透明度）。
func ButtonDisabled(b bool) ButtonOption { return func(c *controlConfig) { c.disabled = b } }

// ButtonLoading 加载中：整按钮 40% 不透明度（antd-mobile 将 loading 并入
// disabled class），内容替换为加载圈，点击被拦截。
func ButtonLoading(b bool) ButtonOption { return func(c *controlConfig) { c.loading = b } }

// ButtonLoadingText 加载中的替换文字（与加载圈并排）。
func ButtonLoadingText(text string) ButtonOption {
	return func(c *controlConfig) { c.loadingText = text }
}

// ButtonOnClick 点击回调；loading / disabled 时拦截。
func ButtonOnClick(fn func()) ButtonOption { return func(c *controlConfig) { c.onClk = fn } }

// ButtonAriaLabel 无障碍朗读名。
func ButtonAriaLabel(label string) ButtonOption { return func(c *controlConfig) { c.label = label } }

// ButtonContent 自定义按钮内容闭包（antd-mobile Button 的 children 能力）。
// 非空时替代可见文字 label 子项，可用于纯图标按钮或图标 + 文字的复合内容；
// 无可见文字的图标按钮需提供 ButtonAriaLabel，或把 label 参数作为可访问名
// （未设 ButtonAriaLabel 时 Button 会回退用 label 作为朗读名）。loading 态
// 仍由加载圈 / loadingText 替换。
func ButtonContent(fn func()) ButtonOption { return func(c *controlConfig) { c.content = fn } }

// Button 返回一个 antd-mobile 外观的按钮：
//
//	antmobile.Button("主要按钮", antmobile.ButtonColor(antmobile.ColorPrimary))
//	antmobile.Button("次要", antmobile.ButtonFill(antmobile.FillOutline))
func Button(label string, opts ...ButtonOption) ui.Element {
	cfg := &controlConfig{color: ColorDefault, fill: FillSolid, shape: ShapeDefault, size: SizeMiddle}
	applyButton(cfg, opts)
	// 枚举零值 / 未知值按文档契约归一为默认档（ColorKind 零值即 Default、
	// FillKind 零值即 Solid、ShapeKind 零值即 Default、SizeKind 零值即
	// Middle）；否则显式零值会走进“语义色 + 非 solid”分支，按钮变透明。
	cfg.color = normalizeColorKind(cfg.color)
	cfg.fill = normalizeFillKind(cfg.fill)
	cfg.shape = normalizeShapeKind(cfg.shape)
	cfg.size = normalizeSizeKind(cfg.size)

	c := ui.Current()
	// 旧式 FormFooter + FormOnSubmit：footer 作用域内未自带 OnClick 的按钮
	// 自动成为提交按钮（键盘激活也走同一 OnClick）；自带回调的按钮不受影响。
	if cfg.onClk == nil {
		cfg.onClk = activeFormSubmit(c)
	}
	t := themeOf(c)
	tok := tokenOf(c)

	// 度量（button.less；token 缺失时回退 ui.Theme 基准）。
	font17, font15, font18, font13 := float32(17), float32(15), float32(18), float32(13)
	radius := float32(4)
	sp := float32(4)
	if tok != nil {
		font17, font15, font18, font13 = tok.FontSize(9), tok.FontSize(7), tok.FontSize(10), tok.FontSizeMain
		radius = tok.RadiusS
		sp = tok.Spacing
	}
	padV, padH, font := sp*7/4, sp*3, font17 // middle：7px 12px
	switch cfg.size {
	case SizeMini:
		padV, font = sp*3/4, font13
	case SizeSmall:
		padV, font = sp*3/4, font15
	case SizeLarge:
		padV, font = sp*11/4, font18
	}
	if cfg.size == SizeMini && cfg.shape == ShapeRounded {
		padH = dip9 // button.css .adm-button-mini.adm-button-shape-rounded: 0 9px
	}

	// 配色（antd-mobile ::before 按压叠加是黑色 8%；语义底色按钮同规则）。
	accent := colorOf(tok, cfg.color)
	textCol := t.Text
	bg := t.Background
	border := t.Border
	borderW := float32(1)
	switch {
	case cfg.color == ColorDefault && cfg.fill == FillOutline:
		// default + outline：透明底 + 主文本色描边（button.less）。
		bg, border = s.Transparent, t.Text
	case cfg.color == ColorDefault && cfg.fill == FillNone:
		bg, borderW = s.Transparent, 0
	case cfg.color != ColorDefault && cfg.fill == FillSolid:
		// 语义色为底、白字。
		textCol, bg, border = tokTextLightSolid(tok), accent, accent
	case cfg.color != ColorDefault:
		// outline / none：透明底 + 语义色文字。
		textCol, bg = accent, s.Transparent
		if cfg.fill == FillOutline {
			// button.css：非 default 按钮 --border-color: var(--color)，
			// 彩色描边按钮的边框与文字同色，不是默认 Border 灰。
			border = accent
		}
		if cfg.fill == FillNone {
			borderW = 0
		}
	}
	pressedBg := darken(bg, 0.08)
	if bg == s.Transparent {
		// 透明底（outline / none）叠黑 8% 覆盖层，按压态才可见；darken 对
		// alpha=0 的透明色仍是透明。
		pressedBg = overlayBlack(0.08)
	}

	// 按压态：MyGo 的 Pressed 状态下叠加黑 8%（亮色）——用 Pressed 属性表达
	// antd-mobile 的 ::before。暗色主题按 antd-mobile 无独立 dark 规范，
	// 同样黑 8%。
	attrs := []s.Attr{
		s.Height(font*1.4 + padV*2 + 2*borderW), // 行高 1.4 + 上下 padding + 描边
		s.Padding(padV, padH),
		s.Radius(radius),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(bg),
		s.TextColor(textCol),
		s.FontSize(font),
		s.BorderWidth(borderW),
		s.BorderColor(border),
		s.Pressed(s.Background(pressedBg)),
		// button.css: transition: opacity ease 0.15s。antd-mobile 的按压层是
		// ::before 的 opacity 0→.08 过渡；本库用 Pressed Background 模拟该
		// 叠层（solid 为 darken 8%，透明底为黑 8%），实际变化的是背景色，
		// 因此同一 150ms CSS ease 还要带 Colors 才会补间按压/松开。
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: easeCSS}, Opacity: true, Colors: true}),
	}
	switch cfg.shape {
	case ShapeRounded:
		// 全圆角胶囊：1000px 半径在任意按钮高度下都饱和为半圆
		// （button.less 的 --border-radius: 1000px），属视觉基准值。
		attrs = append(attrs, s.Radius(1000))
	case ShapeRectangular:
		attrs = append(attrs, s.Radius(0)) // 直角：视觉基准（0 = 无圆角）
	}
	if cfg.block {
		attrs = append(attrs, s.Width(s.Fill), s.AlignSelf(s.Stretch))
	} else {
		attrs = append(attrs, s.AlignSelf(s.Start))
	}
	if cfg.disabled || cfg.loading {
		// antd-mobile Button：disabled = props.disabled || loading，loading
		// 也套用 adm-button-disabled 的 40% 整体不透明度（button.css:85-87）；
		// 点击由下方 guard 拦截。
		attrs = append(attrs, s.Opacity(0.4))
	}

	guard := cfg.disabled || cfg.loading
	el := ui.ButtonBase().Style(attrs...)
	el.Disabled(guard).DimDisabled(false) // 禁用外观由配色自己画
	if cfg.label != "" {
		el.Label(cfg.label)
	} else if label != "" {
		// label 参数始终作为可访问名回退：普通态文字子项在 loading 时会被加载圈
		// 替换，若此刻不设置 Label，按钮会变成一个无名的禁用按钮。
		el.Label(label)
	}
	if cfg.onClk != nil {
		el.OnClick(func() {
			if !guard {
				cfg.onClk()
			}
		})
	}
	el.Children(func() {
		if cfg.loading {
			row := ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Height(font*1.4)) // loading-wrapper height 1.4em
			row.Children(func() {
				// antd-mobile loading-icon 是 DotLoading（currentColor、60%）。
				loader := ui.Box().Style(s.Opacity(0.6), s.Shrink(0))
				loader.Children(func() {
					dotLoading(textCol, font)
				})
				if cfg.loadingText != "" {
					ui.Text(cfg.loadingText).Style(s.TextColor(textCol), s.FontSize(font), s.SingleLine(true))
				}
			})
			return
		}
		if cfg.content != nil {
			cfg.content()
			return
		}
		if label != "" {
			ui.Text(label).Style(s.TextColor(textCol), s.FontSize(font), s.SingleLine(true))
		}
	})
	return el
}

// tokTextLightSolid 返回深底上的浅色文字（语义色按钮的白字）。
func tokTextLightSolid(tok *MobileToken) s.Color {
	if tok != nil {
		return tok.TextLightSolid
	}
	return pureWhite
}
