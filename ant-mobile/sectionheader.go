package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SectionHeader 是本地扩展（antd-mobile v5.43 上游没有对应组件）：页面内的
// 章节标题，含主标题（默认第 9 档字号 17px / 700，RoleHeading）与可选说明
// （默认第 4 档字号 12px，TextSecondary）。不绘制背景，仅作为内容分组的
// 排版标题；默认左右 2px、上 2px、下 0 内边距。

// SectionHeaderOption 定制 SectionHeader。
type SectionHeaderOption func(*sectionHeaderConfig)

type sectionHeaderConfig struct {
	subtitle string
}

// SectionHeaderSubtitle 设置章节说明文案（默认空，不渲染说明行）。
func SectionHeaderSubtitle(text string) SectionHeaderOption {
	return func(cfg *sectionHeaderConfig) { cfg.subtitle = text }
}

// SectionHeader 渲染章节标题与可选说明：
//
//	antmobile.SectionHeader("今日主题", antmobile.SectionHeaderSubtitle("轻点打卡"))
func SectionHeader(title string, opts ...SectionHeaderOption) ui.Element {
	cfg := sectionHeaderConfig{}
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
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(sp/2), s.Padding(sp/2, sp/2, 0, sp/2))
	col.Children(func() {
		ui.Text(title).Style(
			s.FontSize(tok.FontSize9), s.FontWeight(700), s.TextColor(tok.Text), s.LineHeight(1.3),
		).Role(ui.RoleHeading)
		if cfg.subtitle != "" {
			ui.Text(cfg.subtitle).Style(s.FontSize(tok.FontSize4), s.TextColor(tok.TextSecondary))
		}
	})
	return col
}
