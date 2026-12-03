package internal

import "github.com/egoist/mygo/ui"

// 本文件集中 antd v5 的「填充类」颜色派生：antd 的 fill/placeholder 令牌
// 在亮暗两套主题里方向不同（亮色是黑色叠层、暗色是白色叠层），控件里
// 直接 Background/Surface 混合会在暗色下把层级做反（例如禁用输入框比
// 卡片更暗、表头比容器更黑）。统一走这里的 helper，语义与 antd 对齐。

// FillAlter antd colorFillAlter：容器的次级填充（Table/Descriptions 表头、
// 折叠面板头部）。亮色 rgba(0,0,0,0.02)、暗色 rgba(255,255,255,0.04)。
func FillAlter(t *ui.Theme) ui.Color {
	if IsDark(t) {
		return t.Surface.Mix(t.Text, 0.04)
	}
	return t.Surface.Mix(t.Text, 0.02)
}

// FillDisabled antd colorBgContainerDisabled：禁用控件的底色。
// 亮色 rgba(0,0,0,0.04)（≈#F5F5F5）、暗色 rgba(255,255,255,0.04)（比容器略亮）。
func FillDisabled(t *ui.Theme) ui.Color { return t.Surface.Mix(t.Text, 0.04) }

// FillSecondary antd colorFillSecondary：选中标签、次级填充。
// 亮色 rgba(0,0,0,0.06)（≈#F0F0F0）、暗色 rgba(255,255,255,0.12)。
func FillSecondary(t *ui.Theme) ui.Color {
	if IsDark(t) {
		return t.Surface.Mix(t.Text, 0.12)
	}
	return t.Surface.Mix(t.Text, 0.06)
}

// TextDisabled antd colorTextDisabled：禁用态文字/图标。
func TextDisabled(t *ui.Theme) ui.Color { return t.Text.Alpha(0.25) }

// PlaceholderColor antd colorTextPlaceholder：占位文字，比次要文字更浅，
// 否则空输入框看起来像已经填了内容。
func PlaceholderColor(t *ui.Theme) ui.Color { return t.Text.Alpha(0.25) }

// SelectionBg 选中项底色（antd Menu/Table/Tree 的 colorPrimaryBg）：
// 主色约 10% 叠在容器色上。MyGo 主题的 Selection 是 25% 主色，
// 亮色下偏重、暗色下主色文字对比度不足，统一改用更浅的一档。
func SelectionBg(t *ui.Theme) ui.Color { return t.Surface.Mix(t.Accent, 0.10) }
