package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
)

// 应用层只保留布局组合：页面滚动列与 ant-mobile 控件的薄封装。
// 按钮 / 卡片 / 标签 / 统计格 / 头像 / 分隔线 / 章节标题全部直接使用
// ant-mobile 控件（缺失能力已上收到 ant-mobile 包）。

// pageColumn 是每个页签滚动内容的根列（纯布局）。
func pageColumn() ui.Element {
	return ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(12, 12, 28, 12),
		s.Gap(14),
	)
}

// habitCard 是内容卡片的薄封装：使用 ant-mobile Card，并通过 Card 选项复用
// 小步打卡的圆角 16 / 1px 主题描边 / 全出血正文（内边距与间距由正文列负责）。
func habitCard(body func(), opts ...antmobile.CardOption) ui.Element {
	all := []antmobile.CardOption{
		antmobile.CardFlush(true),
		antmobile.CardRadiusDIP(16),
		antmobile.CardBordered(true),
	}
	all = append(all, opts...)
	return antmobile.Card(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(10), s.Padding(14)).Children(body)
	}, all...)
}

// themeAvatar 是主题图标头像：ant-mobile AvatarIcon + 主题色淡底与图标色。
func themeAvatar(dark bool, th Theme, size float32) ui.Element {
	accent := themeAccent(dark, th)
	avatar := antmobile.AvatarIcon(
		antmobile.Icon(themeIcon(th), antmobile.IconColor(accent), antmobile.IconSizeDIP(size*0.52)),
		antmobile.AvatarSizeDIP(size),
		antmobile.AvatarRadiusDIP(size*0.32),
		antmobile.AvatarBackground(accent.Alpha(0.14)),
	)
	avatar.Style(s.Shrink(0)) // 行内文案再长也不挤压主题图标
	return avatar
}

func todayPercent(v float64) float32 { return float32(clampFloat(v, 0, 100)) }

func percentText(v float64) string { return fmt.Sprintf("%.0f%%", clampFloat(v, 0, 100)) }
