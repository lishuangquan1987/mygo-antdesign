package antmobile

import (
	"time"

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
	font17 := tok.FontSize9
	anim := ui.Animation{Duration: 300 * time.Millisecond, Ease: easeCSS}

	root := ui.Column().Style(
		s.AlignSelf(s.Stretch),
		s.Background(tok.Background),
		s.BorderWidth(1, 0, 1, 0), s.BorderColor(tok.Border),
		s.Overflow(s.Clip),
	)
	root.Children(func() {
		for i := range items {
			item := &items[i]
			idx := i
			panel := ui.Column().Style(s.AlignSelf(s.Stretch), s.Background(tok.Background))
			panel.Children(func() {
				// 标题行：List.Item 结构（左 12、content 右 12、main 上下 12）。
				header := ui.ButtonBase().Style(
					s.PaddingStart(dip12),
					s.Background(tok.Background),
					s.AlignSelf(s.Stretch),
					s.Align(s.Center),
					s.Justify(s.Start),
				)
				if !item.Disabled {
					header.Style(s.Pressed(s.Background(tok.Border)))
				}
				header.Children(func() {
					content := ui.Row().Style(
						s.Grow(1), s.Shrink(1),
						s.PaddingEnd(dip12),
						s.Align(s.Center),
						s.BorderColor(tok.Border),
					)
					if i > 0 {
						content.Style(s.BorderWidth(1, 0, 0, 0))
					}
					content.Children(func() {
						main := ui.Row().Style(
							s.Grow(1), s.Shrink(1),
							s.Padding(dip12, 0),
							s.Align(s.Center),
						)
						if item.Disabled {
							main.Style(s.Opacity(0.4))
						}
						main.Children(func() {
							ui.Text(item.Title).Style(
								s.TextColor(tok.Text),
								s.FontSize(font17),
								s.LineHeight(1.5),
								s.Grow(1), s.Shrink(1),
								s.SingleLine(true),
							)
						})
						// 箭头：19px Light 色，展开旋转 180°（0.3s 过渡）。
						arrow := ui.Box().Style(
							s.Shrink(0),
							s.MarginStart(dip4),
							s.Width(dip19), s.Height(dip19),
							s.Align(s.Center), s.Justify(s.Center),
							s.Pose(func() s.Transform {
								if active.Get() == idx {
									return s.Transform{Rotate: 180}
								}
								return s.Transform{}
							}),
							ui.Animate(&ui.Transition{Animation: anim, Pose: true}),
						)
						if item.Disabled {
							arrow.Style(s.Opacity(0.4))
						}
						arrow.Children(func() {
							Icon(IconDownOutline, IconColor(tok.Light), IconSizeDIP(19))
						})
					})
				})
				// 展开 / 收起状态通过读屏描述提示（Locale.CollapseExpand / Fold），
				// 标题本身仍是可访问名，不改变可见文本。
				header.Description(func() string {
					if active.Get() == idx {
						return loc().CollapseFold
					}
					return loc().CollapseExpand
				})
				header.Disabled(item.Disabled).DimDisabled(false)
				if !item.Disabled {
					header.OnClick(func() {
						if active.Get() == idx {
							active.Set(-1)
						} else {
							active.Set(idx)
						}
						if cfg.onChange != nil {
							cfg.onChange(idx)
						}
					})
				}
				// 展开内容：CollapsePanelContent 内的 List.Item 结构（左 12、
				// 右 12、main 上下 12、上 1px 线、与标题同为 13px Weak）。
				// 展开 / 收起用 antd-mobile 的 spring（mass 1 / tension 200 /
				// friction 25 / precision .01）做高度动画。
				if item.Content != nil {
					ui.Show(func() bool { return active.Get() == idx }, func() {
						body := ui.Box().Style(
							s.PaddingStart(dip12),
							s.Background(tok.Background),
							s.AlignSelf(s.Stretch),
							s.Overflow(s.Clip),
							ui.Animate(&ui.Transition{Animation: ui.Animation{Spring: ui.SpringOptions{
								Mass: 1, Stiffness: 200, Damping: 25, Precision: 0.01,
							}}}),
							s.Enter(s.Collapse(true)),
							s.Exit(s.Collapse(true)),
						)
						body.Children(func() {
							content := ui.Row().Style(
								s.PaddingEnd(dip12),
								s.BorderWidth(1, 0, 0, 0),
								s.BorderColor(tok.Border),
								s.TextColor(tok.Weak),
								s.FontSize(tok.FontSizeMain),
								s.LineHeight(1.5),
							)
							content.Children(func() {
								main := ui.Column().Style(
									s.Grow(1), s.Shrink(1),
									s.Padding(dip12, 0),
								)
								main.Children(item.Content)
							})
						})
					})
				}
			})
		}
	})
	return root
}
