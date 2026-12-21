package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Ellipsis（antd-mobile v5.43.0 Ellipsis 自建，docs/design/16 §6.4）。
//
// 单行 / 多行省略由 MyGo 文本的 MaxLines 截断并补「…」；expandable 时
// 下方给出展开 / 收起切换（默认收起为 rows 行，展开后显示全文）。
// 文本起始方向（direction）与中间省略由应用自行截串；本控件聚焦
// 端上最常用的「末尾省略 + 展开收起」。

// EllipsisOption 定制文本省略。
type EllipsisOption func(*ellipsisConfig)

type ellipsisConfig struct {
	rows         int
	expandable   bool
	expandText   string
	collapseText string
	onClick      func()
	label        string
}

// EllipsisRows 收起时显示的行数（默认 1；多行超出以「…」截断）。
func EllipsisRows(n int) EllipsisOption { return func(c *ellipsisConfig) { c.rows = n } }

// EllipsisExpandable 显示展开 / 收起切换（默认收起）。
func EllipsisExpandable(b bool) EllipsisOption { return func(c *ellipsisConfig) { c.expandable = b } }

// EllipsisExpandText 展开按钮文案（默认 Locale「展开」）。
func EllipsisExpandText(text string) EllipsisOption {
	return func(c *ellipsisConfig) { c.expandText = text }
}

// EllipsisCollapseText 收起按钮文案（默认 Locale「收起」）。
func EllipsisCollapseText(text string) EllipsisOption {
	return func(c *ellipsisConfig) { c.collapseText = text }
}

// EllipsisOnClick 文本点击回调。
func EllipsisOnClick(fn func()) EllipsisOption { return func(c *ellipsisConfig) { c.onClick = fn } }

// EllipsisAriaLabel 无障碍朗读名。
func EllipsisAriaLabel(label string) EllipsisOption {
	return func(c *ellipsisConfig) { c.label = label }
}

// Ellipsis 文本省略控件：
//
//	antmobile.Ellipsis("一段很长的描述文字……", antmobile.EllipsisRows(2),
//	    antmobile.EllipsisExpandable(true))
func Ellipsis(content string, opts ...EllipsisOption) ui.Element {
	cfg := ellipsisConfig{rows: 1}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	if cfg.rows < 1 {
		cfg.rows = 1
	}
	if cfg.expandText == "" {
		cfg.expandText = loc().NoticeExpand
	}
	if cfg.collapseText == "" {
		cfg.collapseText = loc().NoticeCollapse
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	sp := tok.Spacing

	expanded := ui.NewSignal(false)
	root := ui.Column().Style(
		s.AlignSelf(s.Stretch),
		s.Shrink(1),
		s.Gap(sp*0.5),
		s.LineHeight(1.5), // ellipsis.css line-height: 1.5
		s.Overflow(s.Clip),
	)
	root.Children(func() {
		ui.Dynamic(func() {
			rows := cfg.rows
			if cfg.expandable && expanded.Get() {
				rows = 0 // 展开：不限行数
			}
			text := ui.Text(content)
			attrs := []s.Attr{
				s.TextColor(tok.Text),
				s.FontSize(tok.FontSizeMain),
				s.LineHeight(1.5),
			}
			if rows == 1 {
				attrs = append(attrs, s.SingleLine(true))
			} else if rows > 1 {
				attrs = append(attrs, s.MaxLines(rows))
			}
			text.Style(attrs...)
			if cfg.onClick != nil {
				name := cfg.label
				if name == "" {
					name = content
				}
				makeClickable(text, name, cfg.onClick)
			}
		})
		if cfg.expandable {
			toggle := ui.ButtonBase().Style(
				s.AlignSelf(s.Start),
				s.Background(s.Transparent),
				s.Padding(0),
				s.Shrink(0),
			)
			toggle.Children(func() {
				ui.Text(func() string {
					if expanded.Get() {
						return cfg.collapseText
					}
					return cfg.expandText
				}).Style(
					s.TextColor(tok.Primary),
					s.FontSize(tok.FontSizeMain),
					s.LineHeight(1.5),
					s.SingleLine(true),
				)
			})
			toggle.OnClick(func() {
				expanded.Set(!expanded.Get())
			})
		}
	})
	if cfg.label != "" {
		root.Label(cfg.label)
	}
	return root
}
