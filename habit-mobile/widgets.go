package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
)

// 应用内通用小部件：页面列、卡片、章节标题、按钮、胶囊、主题徽标等。

// pageColumn 是每个页签滚动内容的根列。
func pageColumn() ui.Element {
	return ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(12, 12, 28, 12),
		s.Gap(14),
	)
}

// cardColumn 是 white / dark 卡片容器：圆角 16、1px 边框、内边距 14。
func cardColumn(tok *antmobile.MobileToken) ui.Element {
	return ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(14),
		s.Gap(10),
		s.Radius(16),
		s.Background(tok.Background),
		s.BorderWidth(1),
		s.BorderColor(tok.Border),
	)
}

// sectionHeader 是章节标题行（大标题 + 说明）。
func sectionHeader(tok *antmobile.MobileToken, title, subtitle string) ui.Element {
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(2), s.Padding(2, 2, 0, 2))
	col.Children(func() {
		ui.Text(title).Style(
			s.FontSize(17), s.FontWeight(700), s.TextColor(tok.Text), s.LineHeight(1.3),
		).Role(ui.RoleHeading)
		if subtitle != "" {
			ui.Text(subtitle).Style(s.FontSize(12), s.TextColor(tok.TextSecondary))
		}
	})
	return col
}

// themeBadge 是主题的彩色圆角图标底。
func themeBadge(dark bool, th Theme, size float32) ui.Element {
	accent := themeAccent(dark, th)
	box := ui.Box().Style(
		s.Width(size), s.Height(size), s.Shrink(0),
		s.Radius(size*0.32),
		s.Background(accent.Alpha(0.14)),
		s.Align(s.Center), s.Justify(s.Center),
	)
	box.Children(func() {
		antmobile.Icon(themeIcon(th), antmobile.IconColor(accent), antmobile.IconSizeDIP(size*0.52))
	})
	return box
}

// pill 是一个小圆角标签（彩色文字 + 同色淡底）。
func pill(text string, fg, bg s.Color) ui.Element {
	p := ui.Row().Style(
		s.Padding(3, 8),
		s.Radius(999),
		s.Background(bg),
		s.Align(s.Center),
		s.Shrink(0),
	)
	p.Children(func() {
		ui.Text(text).Style(s.FontSize(11), s.FontWeight(600), s.TextColor(fg), s.SingleLine(true))
	})
	return p
}

// filledButton 是实心主按钮。aria 是读屏朗读名（默认与可见文字一致）。
func filledButton(text, aria string, tok *antmobile.MobileToken, fn func()) ui.Element {
	btn := ui.ButtonBase().Style(
		s.Padding(8, 14),
		s.Radius(10),
		s.Background(tok.Primary),
		s.Align(s.Center), s.Justify(s.Center),
		s.Pressed(s.Opacity(0.85)),
	)
	btn.Label(aria)
	btn.Children(func() {
		ui.Text(text).Style(
			s.FontSize(13), s.FontWeight(600),
			s.TextColor(tok.TextLightSolid), s.SingleLine(true),
		)
	})
	btn.OnClick(fn)
	return btn
}

// outlineButton 是描边按钮（取消 / 次要动作）。
func outlineButton(text, aria string, tok *antmobile.MobileToken, fn func()) ui.Element {
	btn := ui.ButtonBase().Style(
		s.Padding(8, 14),
		s.Radius(10),
		s.Background(tok.Background),
		s.BorderWidth(1), s.BorderColor(tok.Border),
		s.Align(s.Center), s.Justify(s.Center),
		s.Pressed(s.Background(tok.Border)),
	)
	btn.Label(aria)
	btn.Children(func() {
		ui.Text(text).Style(
			s.FontSize(13), s.FontWeight(600),
			s.TextColor(tok.Text), s.SingleLine(true),
		)
	})
	btn.OnClick(fn)
	return btn
}

// textButton 是无底无边的文字按钮。
func textButton(text, aria string, color s.Color, fn func()) ui.Element {
	btn := ui.ButtonBase().Style(
		s.Padding(6, 8),
		s.Radius(8),
		s.Background(s.Transparent),
		s.Align(s.Center), s.Justify(s.Center),
		s.Pressed(s.Opacity(0.6)),
	)
	btn.Label(aria)
	btn.Children(func() {
		ui.Text(text).Style(s.FontSize(12), s.FontWeight(600), s.TextColor(color), s.SingleLine(true))
	})
	btn.OnClick(fn)
	return btn
}

// textButtonDisabled 是可禁用的文字按钮（自定义主题上移 / 下移的边界态）。
func textButtonDisabled(text, aria string, color, disabledColor s.Color, enabled bool, fn func()) ui.Element {
	btn := ui.ButtonBase().Style(
		s.Padding(6, 8),
		s.Radius(8),
		s.Background(s.Transparent),
		s.Align(s.Center), s.Justify(s.Center),
		s.Pressed(s.Opacity(0.6)),
	)
	btn.Label(aria)
	btn.Disabled(!enabled).DimDisabled(false)
	tc := color
	if !enabled {
		tc = disabledColor
	}
	btn.Children(func() {
		ui.Text(text).Style(s.FontSize(12), s.FontWeight(600), s.TextColor(tc), s.SingleLine(true))
	})
	if enabled {
		btn.OnClick(fn)
	}
	return btn
}

// iconButton 是仅图标的可点击按钮（带朗读名）。
func iconButton(svg, aria string, color s.Color, sizeDIP float32, fn func()) ui.Element {
	btn := ui.ButtonBase().Style(
		s.Width(32), s.Height(32), s.Radius(8),
		s.Background(s.Transparent),
		s.Align(s.Center), s.Justify(s.Center),
		s.Pressed(s.Opacity(0.6)),
	)
	btn.Label(aria)
	btn.Children(func() {
		antmobile.Icon(svg, antmobile.IconColor(color), antmobile.IconSizeDIP(sizeDIP))
	})
	btn.OnClick(fn)
	return btn
}

// stepIconButton 是可禁用的图标按钮（打卡面板的前一天 / 后一天）。
func stepIconButton(svg, aria string, enabled bool, color, disabledColor s.Color, fn func()) ui.Element {
	btn := ui.ButtonBase().Style(
		s.Width(32), s.Height(32), s.Radius(8),
		s.Background(s.Transparent),
		s.Align(s.Center), s.Justify(s.Center),
		s.Pressed(s.Opacity(0.6)),
	)
	btn.Label(aria)
	btn.Disabled(!enabled).DimDisabled(false)
	iconColor := color
	if !enabled {
		iconColor = disabledColor
	}
	btn.Children(func() {
		antmobile.Icon(svg, antmobile.IconColor(iconColor), antmobile.IconSizeDIP(18))
	})
	if enabled {
		btn.OnClick(fn)
	}
	return btn
}

// hairline 返回 1px 分隔线。
func hairline(tok *antmobile.MobileToken) ui.Element {
	return ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(tok.Border), s.Shrink(0))
}

// statTile 是趋势页的统计小格。
func statTile(tok *antmobile.MobileToken, label, value, unit string) ui.Element {
	tile := ui.Column().Style(
		s.Grow(1), s.Shrink(1), s.Basis(0),
		s.Padding(10, 8),
		s.Radius(12),
		s.Background(tok.FillContent),
		s.Gap(3),
		s.AlignSelf(s.Stretch),
	)
	tile.Children(func() {
		ui.Text(label).Style(s.FontSize(11), s.TextColor(tok.TextSecondary))
		row := ui.Row().Style(s.Align(s.Baseline), s.Gap(3), s.AlignSelf(s.Stretch))
		row.Children(func() {
			ui.Text(value).Style(s.FontSize(17), s.FontWeight(700), s.TextColor(tok.Text), s.LineHeight(1.2))
			if unit != "" {
				ui.Text(unit).Style(s.FontSize(10), s.TextColor(tok.TextSecondary))
			}
		})
	})
	return tile
}

func todayPercent(v float64) float32 { return float32(clampFloat(v, 0, 100)) }

func percentText(v float64) string { return fmt.Sprintf("%.0f%%", clampFloat(v, 0, 100)) }
