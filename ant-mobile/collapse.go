package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Collapse（antd-mobile v5.43.0 Collapse 自建，docs/design/16 §6.4）。
//
// 视觉规格（collapse.less）：复用 List 的行样式（header 上下 12px、主文字
// 17px）；箭头展开时旋转 180°；内容弱色主字号。手风琴模式由活跃键信号
// 表达（-1 表示全关）。

// CollapseItem 描述一个折叠面板。
type CollapseItem struct {
	// Title 面板标题。
	Title string
	// Content 展开内容闭包。
	Content func()
	// Disabled 禁用面板（不可展开）。
	Disabled bool
}

// CollapseOption 定制折叠面板组。
type CollapseOption func(*collapseConfig)

type collapseConfig struct {
	onChange func(index int)
}

// CollapseOnChange 展开变化回调（参数为面板索引）。
func CollapseOnChange(fn func(index int)) CollapseOption {
	return func(c *collapseConfig) { c.onChange = fn }
}

// Collapse 受控折叠面板组（activeKey 由信号绑定；-1 = 全部收起）：
//
//	active := ui.NewSignal(-1)
//	antmobile.Collapse(active, []antmobile.CollapseItem{
//	    {Title: "第一项", Content: func() { ... }},
//	})
func Collapse(active *ui.Signal[int], items []CollapseItem, opts ...CollapseOption) ui.Element {
	if active == nil {
		panic("antmobile.Collapse: active signal must not be nil")
	}
	cfg := collapseConfig{}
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
	font17 := tok.FontSize(9)

	root := ui.Column().Style(
		s.AlignSelf(s.Stretch),
		s.Background(tok.Background),
		s.BorderWidth(1), s.BorderColor(tok.Border),
	)
	root.Children(func() {
		for i := range items {
			item := &items[i]
			idx := i
			panel := ui.Column().Style(s.AlignSelf(s.Stretch))
			if i > 0 {
				panel.Style(s.BorderWidth(1, 0, 0, 0), s.BorderColor(tok.Border))
			}
			panel.Children(func() {
				header := ui.Row().Style(
					s.Padding(sp*3, sp*3),
					s.Align(s.Center),
					s.AlignSelf(s.Stretch),
					s.Background(tok.Background),
				)
				header.Children(func() {
					ui.Text(item.Title).Style(
						s.TextColor(tok.Text),
						s.FontSize(font17),
						s.Grow(1),
						s.Shrink(1),
						s.SingleLine(true),
					)
					// 箭头：展开时旋转 180°（样式属性跟随 Dynamic 子树重建）。
					ui.Dynamic(func() {
						el := Icon(IconDownOutline, IconColor(tok.Light), IconSizeDIP(font17))
						if active.Get() == idx {
							el.Style(s.Rotate(180))
						}
					})
				})
				header.OnClick(func() {
					if item.Disabled {
						return
					}
					if active.Get() == idx {
						active.Set(-1)
					} else {
						active.Set(idx)
					}
					if cfg.onChange != nil {
						cfg.onChange(idx)
					}
				})
				// 内容：仅展开的面板构建（Dynamic 子树重建）。
				ui.Dynamic(func() {
					if active.Get() == idx && item.Content != nil {
						body := ui.Box().Style(
							s.Padding(0, sp*3, sp*3),
							s.AlignSelf(s.Stretch),
						)
						body.Children(item.Content)
					}
				})
			})
		}
	})
	return root
}
