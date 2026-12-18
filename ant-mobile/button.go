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
// 18px。disabled 整体 40% 不透明度。loading 替换内容为 DotLoading + 可选
// loadingText，点击被拦截。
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

// ButtonLoading 加载中：内容替换为加载圈，点击被拦截。
func ButtonLoading(b bool) ButtonOption { return func(c *controlConfig) { c.loading = b } }

// ButtonLoadingText 加载中的替换文字（与加载圈并排）。
func ButtonLoadingText(text string) ButtonOption { return func(c *controlConfig) { c.ph = text } }

// ButtonOnClick 点击回调；loading / disabled 时拦截。
func ButtonOnClick(fn func()) ButtonOption { return func(c *controlConfig) { c.onClk = fn } }

// ButtonAriaLabel 无障碍朗读名。
func ButtonAriaLabel(label string) ButtonOption { return func(c *controlConfig) { c.label = label } }

// Button 返回一个 antd-mobile 外观的按钮：
//
//	antmobile.Button("主要按钮", antmobile.ButtonColor(antmobile.ColorPrimary))
//	antmobile.Button("次要", antmobile.ButtonFill(antmobile.FillOutline))
func Button(label string, opts ...ButtonOption) ui.Element {
	cfg := &controlConfig{color: ColorDefault, fill: FillSolid, shape: ShapeDefault, size: SizeMiddle}
	applyButton(cfg, opts)

	c := ui.Current()
	t := c.Theme()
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
		if cfg.fill == FillNone {
			borderW = 0
		}
	}

	// 按压态：MyGo 的 Pressed 状态下叠加黑 8%（亮色）——用 Pressed 属性表达
	// antd-mobile 的 ::before。暗色主题按 antd-mobile 无独立 dark 规范，
	// 同样黑 8%。
	attrs := []s.Attr{
		s.Height(font*1.4 + padV*2 + 2), // 行高 1.4 + 上下 padding + 描边
		s.Padding(padV, padH),
		s.Radius(radius),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(bg),
		s.TextColor(textCol),
		s.FontSize(font),
		s.BorderWidth(borderW),
		s.BorderColor(border),
		s.Pressed(s.Background(bg.Mix(s.RGB(0, 0, 0), 0.08))),
	}
	if cfg.shape == ShapeRounded {
		// 全圆角胶囊：1000px 半径在任意按钮高度下都饱和为半圆
		// （button.less 的 --border-radius: 1000px），属视觉基准值。
		attrs = append(attrs, s.Radius(1000))
	} else if cfg.shape == ShapeRectangular {
		attrs = append(attrs, s.Radius(0)) // 直角：视觉基准（0 = 无圆角）
	}
	if cfg.block {
		attrs = append(attrs, s.Width(s.Fill), s.AlignSelf(s.Stretch))
	} else {
		attrs = append(attrs, s.AlignSelf(s.Start))
	}
	if cfg.disabled {
		// disabled：40% 不透明度（button.less），不响应点击。
		attrs = append(attrs, s.Opacity(0.4))
	}

	guard := cfg.disabled || cfg.loading
	el := ui.ButtonBase().Style(attrs...)
	el.Disabled(guard).DimDisabled(false) // 禁用外观由配色自己画
	if cfg.label != "" {
		el.Label(cfg.label)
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
			row := ui.Row().Style(s.Align(s.Center), s.Gap(sp), s.Justify(s.Center))
			row.Children(func() {
				// antd-mobile loading-icon 是 DotLoading（currentColor、60%）。
				dotLoading(textCol, font*0.9)
				if cfg.ph != "" {
					ui.Text(cfg.ph).Style(s.TextColor(textCol), s.FontSize(font), s.SingleLine(true))
				}
			})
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
	return s.RGB(255, 255, 255)
}

// dotLoading 画 antd-mobile 的 DotLoading：三个小圆点闪烁。颜色随调用方
// （currentColor 语义），尺寸为直径 DIP。动画由 MyGo 的 ui.Animate 驱动。
func dotLoading(color s.Color, sizeDIP float32) {
	el := ui.Box().Draw(func(p *ui.Painter, r ui.Rect) {
		dot := r.W / 6
		gap := dot * 0.8
		total := dot*3 + gap*2
		x0 := r.X + (r.W-total)/2
		cy := r.Y + r.H/2
		// 三点的相位差由绘制时间决定（Reduce Motion 时静止在中间态）。
		phase := dotPhase()
		for i := range 3 {
			a := 0.3 + 0.7*bounce(phase+float32(i)*0.25)
			p.Fill(ui.Rect{X: x0 + float32(i)*(dot+gap), Y: cy - dot/2, W: dot, H: dot}, color.Alpha(a), dot/2)
		}
	}).Style(s.Width(sizeDIP), s.Height(sizeDIP*0.6))
	_ = el
}

// dotPhase 返回循环相位（0–1）；Reduce Motion 时恒 0.25。
func dotPhase() float32 {
	c := ui.Current()
	if ui.Untrack(c.Preferences).ReduceMotion {
		return 0.25
	}
	return float32(c.Now().Sub(c.Now().Truncate(900*time.Millisecond)).Seconds()) / 0.9
}

// bounce 把 0–1 相位映射为 0–1–0 的往返波形。
func bounce(phase float32) float32 {
	p := phase - float32(int(phase)) // 取小数部分
	if p < 0.5 {
		return p * 2
	}
	return (1 - p) * 2
}
