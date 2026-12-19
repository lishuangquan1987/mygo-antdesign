package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ErrorBlock / Result / ResultPage（antd-mobile v5.43.0 自建，
// docs/design/16 §6.6）。
//
// ErrorBlock：100px 状态插图 + 标题（15px 弱色）+ 描述（13px 弱色）+
// 可选按钮区；内置四态文案走 Locale。Result：状态图标（语义色）+ 标题 +
// 描述 + 按钮区。ResultPage 是整页布局包装（SafeArea + 居中）。

// ErrorBlockStatus 错误块的状态。
type ErrorBlockStatus string

const (
	ErrorBlockDefault      ErrorBlockStatus = "default"
	ErrorBlockDisconnected ErrorBlockStatus = "disconnected"
	ErrorBlockEmpty        ErrorBlockStatus = "empty"
	ErrorBlockBusy         ErrorBlockStatus = "busy"
)

// ErrorBlockOption 定制错误块。
type ErrorBlockOption func(*errorBlockConfig)

type errorBlockConfig struct {
	title       string
	description string
	onClick     func()
	buttonText  string
}

// ErrorBlockTitle 覆盖标题。
func ErrorBlockTitle(text string) ErrorBlockOption {
	return func(c *errorBlockConfig) { c.title = text }
}

// ErrorBlockDescription 覆盖描述。
func ErrorBlockDescription(text string) ErrorBlockOption {
	return func(c *errorBlockConfig) { c.description = text }
}

// ErrorBlockButton 操作按钮文字（空 = 不显示）。
func ErrorBlockButton(text string) ErrorBlockOption {
	return func(c *errorBlockConfig) { c.buttonText = text }
}

// ErrorBlockOnButton 按钮回调。
func ErrorBlockOnButton(fn func()) ErrorBlockOption {
	return func(c *errorBlockConfig) { c.onClick = fn }
}

// errorBlockTexts 返回某状态的默认标题与描述（文案真源在 Locale）。
func errorBlockTexts(st ErrorBlockStatus) (string, string) {
	l := loc()
	switch st {
	case ErrorBlockDisconnected:
		return l.ErrorDisconnectedTitle, l.ErrorDisconnectedDesc
	case ErrorBlockEmpty:
		return l.ErrorEmptyTitle, l.ErrorEmptyDesc
	case ErrorBlockBusy:
		return l.ErrorBusyTitle, l.ErrorBusyDesc
	}
	return l.ErrorDefaultTitle, l.ErrorDefaultDesc
}

// ErrorBlock 错误占位块：
//
//	antmobile.ErrorBlock(antmobile.ErrorBlockDisconnected)
func ErrorBlock(status ErrorBlockStatus, opts ...ErrorBlockOption) ui.Element {
	cfg := errorBlockConfig{}
	title, desc := errorBlockTexts(status)
	cfg.title, cfg.description = title, desc
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	col := ui.Column().Style(
		s.Align(s.Center),
		s.AlignSelf(s.Stretch),
	)
	col.Children(func() {
		imgRow := ui.Row().Style(
			s.Width(s.Fill),
			s.Height(dip100),
			s.Justify(s.Center),
			s.Align(s.Center),
			s.Shrink(0),
		)
		imgRow.Children(func() {
			errorArt(status)
		})
		descBox := ui.Column().Style(
			s.AlignSelf(s.Stretch),
			s.MarginTop(12),
		)
		descBox.Children(func() {
			if cfg.title != "" {
				// error-block.css：description 弱色，标题仅覆盖字号 15（继承弱色）。
				ui.Text(cfg.title).Style(
					s.TextColor(tok.Weak),
					s.FontSize(tok.FontSize7),
					s.LineHeight(1.4),
					s.AlignSelf(s.Stretch),
					s.TextAlign(s.Center),
				)
			}
			if cfg.description != "" {
				ui.Text(cfg.description).Style(
					s.TextColor(tok.Weak),
					s.FontSize(tok.FontSize4),
					s.LineHeight(1.4),
					s.MarginTop(8),
					s.AlignSelf(s.Stretch),
					s.TextAlign(s.Center),
				)
			}
		})
		if cfg.buttonText != "" {
			btnRow := ui.Row().Style(
				s.AlignSelf(s.Stretch),
				s.Justify(s.Center),
				s.MarginTop(12),
			)
			btnRow.Children(func() {
				Button(cfg.buttonText, ButtonColor(ColorPrimary), ButtonFill(FillOutline), ButtonSize(SizeSmall), ButtonOnClick(cfg.onClick))
			})
		}
	})
	return col
}

// errorArt 返回状态内置插图（antd-mobile error-block/images 原形 SVG，100px 方）。
func errorArt(status ErrorBlockStatus) ui.Element {
	svgData := errorBlockDefaultSVG
	switch status {
	case ErrorBlockDisconnected:
		svgData = errorBlockDisconnectedSVG
	case ErrorBlockEmpty:
		svgData = errorBlockEmptySVG
	case ErrorBlockBusy:
		svgData = errorBlockBusySVG
	}
	if svg, ok := parseSVG(svgData); ok {
		return ui.Image(svg).Style(s.Width(dip100), s.Height(dip100))
	}
	return ui.Box().Style(s.Width(dip100), s.Height(dip100))
}

// ResultOption 定制结果页。
type ResultOption func(*resultConfig)

type resultConfig struct {
	icon        string
	color       s.Color
	description string
	buttons     func()
}

// ResultIcon 覆盖图标（默认按 status 给语义图标）。
func ResultIcon(svg string) ResultOption { return func(c *resultConfig) { c.icon = svg } }

// ResultColor 覆盖图标色。
func ResultColor(c s.Color) ResultOption { return func(cfg *resultConfig) { cfg.color = c } }

// ResultDescription 描述文案。
func ResultDescription(text string) ResultOption {
	return func(c *resultConfig) { c.description = text }
}

// ResultButtons 按钮区闭包。
func ResultButtons(fn func()) ResultOption { return func(c *resultConfig) { c.buttons = fn } }

// Result 状态结果页：
//
//	antmobile.Result("提交成功", antmobile.ResultStatus(antmobile.ResultSuccess))
func Result(title string, opts ...ResultOption) ui.Element {
	cfg := resultConfig{}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	col := ui.Column().Style(
		s.Align(s.Center),
		s.Padding(dip32, dip12),
		s.AlignSelf(s.Stretch),
		s.Background(tok.Background),
	)
	col.Children(func() {
		color := cfg.color
		icon := cfg.icon
		if icon == "" {
			icon = IconCheckCircleFill
		}
		if color == (s.Color{}) {
			color = tok.Primary
		}
		iconBox := ui.Box().Style(
			s.Width(dip64), s.Height(dip64),
			s.Padding(dip6),
			s.MarginBottom(20),
			s.Align(s.Center), s.Justify(s.Center),
			s.Shrink(0),
		)
		iconBox.Children(func() {
			Icon(icon, IconColor(color), IconSizeDIP(52))
		})
		ui.Text(title).Style(
			s.TextColor(tok.Text),
			s.FontSize(tok.FontSize10),
			s.LineHeight(1.4),
			s.AlignSelf(s.Stretch),
			s.TextAlign(s.Center),
		)
		if cfg.description != "" {
			ui.Text(cfg.description).Style(
				s.TextColor(tok.Weak),
				s.FontSize(tok.FontSizeMain),
				s.LineHeight(1.4),
				s.MarginTop(8),
				s.AlignSelf(s.Stretch),
				s.TextAlign(s.Center),
			)
		}
		if cfg.buttons != nil {
			cfg.buttons()
		}
	})
	return col
}

// ResultStatus 语义状态（图标与颜色联动）。
func ResultStatus(st ErrorBlockStatus) ResultOption {
	switch st {
	case ErrorBlockDisconnected:
		return func(c *resultConfig) { c.icon = IconCloseCircleFill; c.color = tokenDanger() }
	case ErrorBlockBusy:
		return func(c *resultConfig) { c.icon = IconClockCircleFill; c.color = tokenSuccess() }
	case ErrorBlockEmpty:
		return func(c *resultConfig) { c.icon = IconInformationCircleFill; c.color = tokenPrimary() }
	}
	return func(c *resultConfig) { c.icon = IconCheckCircleFill; c.color = tokenPrimary() }
}

// tokenXxx 语义色便捷取值（fallback 兜底）。
func tokenDanger() s.Color  { return fallbackToken.Danger }
func tokenSuccess() s.Color { return fallbackToken.Success }
func tokenPrimary() s.Color { return fallbackToken.Primary }

// ResultPage 整页结果布局（SafeArea + 居中 + 底部留白）。
//
//	antmobile.ResultPage(func() { antmobile.Result("提交成功") })
func ResultPage(content func()) ui.Element {
	col := ui.Column().Style(s.AlignSelf(s.Stretch), s.Grow(1))
	col.Children(func() {
		SafeArea(SafeAreaTop)
		mid := ui.Column().Style(
			s.Grow(1), s.Shrink(1),
			s.Justify(s.Center),
			s.AlignSelf(s.Stretch),
		)
		mid.Children(content)
		SafeArea(SafeAreaBottom)
	})
	return col
}
