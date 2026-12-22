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
			s.MarginTop(dip12),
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
					s.MarginTop(dip8),
					s.AlignSelf(s.Stretch),
					s.TextAlign(s.Center),
				)
			}
		})
		if cfg.buttonText != "" {
			btnRow := ui.Row().Style(
				s.AlignSelf(s.Stretch),
				s.Justify(s.Center),
				s.MarginTop(dip12),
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
	statusColor statusResolver // ResultStatus 延迟取主题色；优先于 color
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
		if cfg.statusColor != nil && cfg.color == (s.Color{}) {
			color = cfg.statusColor(tok)
		}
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
			s.MarginBottom(dip20),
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
				s.MarginTop(dip8),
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

// Result 语义状态常量：给 ResultStatus 使用。ResultStatus 仍兼容传入旧的
// ErrorBlock* 状态（Default≈Success、Disconnected≈Error、Empty≈Info、
// Busy≈Waiting），已有调用无需改动。
const (
	// ResultSuccess 成功（勾图标 + 主色）。
	ResultSuccess ErrorBlockStatus = "success"
	// ResultError 失败（叉图标 + Danger）。
	ResultError ErrorBlockStatus = "error"
	// ResultInfo 信息提示（信息图标 + 主色）。
	ResultInfo ErrorBlockStatus = "info"
	// ResultWaiting 等待 / 处理中（时钟图标 + Warning，不是成功绿）。
	ResultWaiting ErrorBlockStatus = "waiting"
)

// ResultStatus 语义状态（图标与颜色联动）：接受 ResultSuccess / ResultError /
// ResultInfo / ResultWaiting，也兼容旧的 ErrorBlock* 状态常量。等待 / 处理中
// （ResultWaiting 或 ErrorBlockBusy）使用时钟图标 + Warning 色；成功 / 信息
// 用主色，失败用 Danger。
func ResultStatus(st ErrorBlockStatus) ResultOption {
	switch st {
	case ErrorBlockDisconnected, ResultError:
		// 颜色在 Result 构建期经 tokenOf 取当前主题（ResultStatus 本身
		// 不持有构建上下文），避免暗色 / 定制主题下仍是亮色预设值。
		return func(c *resultConfig) { c.icon = IconCloseCircleFill; c.statusColor = semanticDanger }
	case ErrorBlockBusy, ResultWaiting:
		return func(c *resultConfig) { c.icon = IconClockCircleFill; c.statusColor = semanticWarning }
	case ErrorBlockEmpty, ResultInfo:
		return func(c *resultConfig) { c.icon = IconInformationCircleFill; c.statusColor = semanticPrimary }
	}
	return func(c *resultConfig) { c.icon = IconCheckCircleFill; c.statusColor = semanticPrimary }
}

// statusResolver 从当前主题解析语义色（延迟到构建期求值）。
type statusResolver func(tok *MobileToken) s.Color

func semanticDanger(tok *MobileToken) s.Color  { return tok.Danger }
func semanticPrimary(tok *MobileToken) s.Color { return tok.Primary }
func semanticWarning(tok *MobileToken) s.Color { return tok.Warning }

// tokenXxx 语义色便捷取值（fallback 兜底；仅测试与无主题上下文场景使用。
// 控件内取语义色请走 statusResolver / tokenOf——这些函数不随主题切换）。
func tokenDanger() s.Color  { return fallbackToken.Danger }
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
