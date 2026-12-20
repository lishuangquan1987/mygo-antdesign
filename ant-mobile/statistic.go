package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Statistic 是本地扩展（antd-mobile v5.43 上游没有对应组件；antd 桌面有
// Statistic）：一组标题 + 数值 + 单位的紧凑统计格，供仪表盘 / 趋势摘要使用。
// 默认背景为 FillContent、圆角 12、内边距 10/8；自身不设横向伸缩，配合
// antmobile.Grid 的等分单元格均分宽度（直接放进 Row 时按内容宽度）。
// 颜色默认取主题 Text / TextSecondary；主色概览卡可通过选项覆盖底色、
// 数值色与次要文字色。

// StatisticOption 定制 Statistic。
type StatisticOption func(*statisticConfig)

type statisticConfig struct {
	hasBg        bool
	bg           s.Color
	hasColor     bool
	color        s.Color
	hasSecondary bool
	secondary    s.Color
}

// StatisticBackground 覆盖统计格底色（默认 tok.FillContent）。
func StatisticBackground(c s.Color) StatisticOption {
	return func(cfg *statisticConfig) { cfg.hasBg, cfg.bg = true, c }
}

// StatisticColor 覆盖数值颜色（默认 tok.Text）。
func StatisticColor(c s.Color) StatisticOption {
	return func(cfg *statisticConfig) { cfg.hasColor, cfg.color = true, c }
}

// StatisticSecondaryColor 覆盖标题 / 单位颜色（默认 tok.TextSecondary）。
func StatisticSecondaryColor(c s.Color) StatisticOption {
	return func(cfg *statisticConfig) { cfg.hasSecondary, cfg.secondary = true, c }
}

// Statistic 渲染一个统计格：label 为小标题，value 为数值文本，unit 为可选单位。
//
//	antmobile.Statistic("累计", "135", "min")
//	antmobile.Statistic("今日打卡", "4 次", "",
//	    antmobile.StatisticBackground(soft), antmobile.StatisticColor(white))
func Statistic(label, value, unit string, opts ...StatisticOption) ui.Element {
	cfg := statisticConfig{}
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
	sp := tok.Spacing
	bg := tok.FillContent
	if cfg.hasBg {
		bg = cfg.bg
	}
	valueCol := tok.Text
	if cfg.hasColor {
		valueCol = cfg.color
	}
	secondary := tok.TextSecondary
	if cfg.hasSecondary {
		secondary = cfg.secondary
	}
	tile := ui.Column().Style(
		s.Padding(sp*5/2, sp*2),
		s.Radius(tok.RadiusL),
		s.Background(bg),
		s.Gap(sp*3/4),
		s.AlignSelf(s.Stretch),
		s.MinWidth(0),
	)
	tile.Children(func() {
		ui.Text(label).Style(s.FontSize(tok.FontSize3), s.TextColor(secondary), s.SingleLine(true))
		row := ui.Row().Style(s.Align(s.Baseline), s.Gap(sp*3/4), s.AlignSelf(s.Stretch), s.MinWidth(0), s.Overflow(s.Clip))
		row.Children(func() {
			ui.Text(value).Style(
				s.FontSize(tok.FontSize9), s.FontWeight(700), s.TextColor(valueCol), s.LineHeight(1.2),
				s.Shrink(1), s.MinWidth(0), s.SingleLine(true),
			)
			if unit != "" {
				ui.Text(unit).Style(s.FontSize(tok.FontSize2), s.TextColor(secondary), s.Shrink(0), s.SingleLine(true))
			}
		})
	})
	return tile
}
