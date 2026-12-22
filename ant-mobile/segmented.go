package antmobile

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Segmented（antd-mobile v5.43.0 Segmented 换肤，docs/design/16 §6.4）。
//
// 视觉规格（segmented.css）：容器 FillContent 灰底、2px 内边距、圆角 2px；
// 选中项白底（Background）+ 圆角 2px + 三层轻阴影，未选中文字
// TextSecondary、选中 Text；label 行高 28px、左右 11px，最小高度 10px；
// 禁用项 Weak 色、不响应点击；block 模式撑满父宽、各项等分；过渡 0.3s
// cubic-bezier(0.645,0.045,0.355,1)。
//
// 与 ui.Segmented / ant.Segmented 语义不同：这里是 antd-mobile 的灰底白块
// 形态（桌面 antd 是主色底白字）。

// SegmentedOption 定制分段选择器。
type SegmentedOption func(*segmentedConfig)

type segmentedConfig struct {
	disabled bool
	onChange func(index int)
	block    bool
	label    string
}

// SegmentedDisabled 整组禁用。
func SegmentedDisabled(b bool) SegmentedOption { return func(c *segmentedConfig) { c.disabled = b } }

// SegmentedOnChange 选中变化回调（参数为索引）。
func SegmentedOnChange(fn func(index int)) SegmentedOption {
	return func(c *segmentedConfig) { c.onChange = fn }
}

// SegmentedBlock 撑满父容器（各页平分宽度）。
func SegmentedBlock(b bool) SegmentedOption { return func(c *segmentedConfig) { c.block = b } }

// SegmentedAriaLabel 无障碍朗读名。
func SegmentedAriaLabel(label string) SegmentedOption {
	return func(c *segmentedConfig) { c.label = label }
}

// Segmented 受控分段选择器（选中索引由信号绑定，条目切片驱动）：
//
//	cur := ui.NewSignal(0)
//	antmobile.Segmented(cur, []string{"日", "周", "月"}, antmobile.SegmentedOnChange(...))
func Segmented(selected *ui.Signal[int], items []string, opts ...SegmentedOption) ui.Element {
	if selected == nil {
		panic("antmobile.Segmented: selected signal must not be nil")
	}
	cfg := segmentedConfig{}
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
	const (
		pad    = float32(2)  // segmented.css padding: 2px
		radius = float32(2)  // border-radius: 2px
		lineH  = float32(28) // label line-height: 28px
		padX   = float32(11) // label 左右 11px
		fontSz = float32(13) // 继承全局主字号 13px
	)
	// antd-mobile Segmented：选中块由独立 thumb 表达，切换时 x / width 以
	// 0.3s cubic-bezier(0.645,0.045,0.355,1) 平移过渡；文字色 0.3s 过渡。
	anim := ui.Animation{Duration: 300 * time.Millisecond, Ease: easeMdBaz}
	thumbX := ui.NewAnimated(0, anim)
	thumbW := ui.NewAnimated(0, anim)

	root := ui.Box().Style(
		s.Padding(pad),
		s.Radius(radius),
		s.Background(tok.FillContent),
		s.AlignSelf(s.Start),
		s.LineHeight(lineH/fontSz),
	)
	if cfg.block {
		root.Style(s.AlignSelf(s.Stretch))
	}
	root.Children(func() {
		group := ui.Row().Style(
			s.Width(s.Fill),
			s.Position(s.Relative),
			s.Align(s.Stretch),
		).Role(ui.RoleTabList)
		if cfg.label != "" {
			group.Label(cfg.label)
		}
		var (
			thumb ui.Element
			btns  []ui.Element
		)
		group.Children(func() {
			// thumb 先于页签项绘制（位于文字下层）。
			thumb = ui.Box().Style(
				s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
			).PassThrough(true)
			thumb.Draw(func(p *ui.Painter, r ui.Rect) {
				w := thumbW.Peek()
				if w <= 0 {
					return
				}
				x := r.X + thumbX.Peek()
				rect := ui.Rect{X: x, Y: r.Y, W: w, H: r.H}
				p.Shadow(rect, radius, 0, 2, 8, -2, overlayBlack(0.05))
				p.Shadow(rect, radius, 0, 1, 4, -1, overlayBlack(0.07))
				p.Shadow(rect, radius, 0, 0, 1, 0, overlayBlack(0.08))
				p.Fill(rect, tok.Background, radius)
			})
			for i, label := range items {
				item := i
				btn := ui.ButtonBase().Style(
					s.Position(s.Relative),
					s.Padding(0, padX),
					s.Radius(radius),
					s.Shrink(0),
					s.MinWidth(0),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Background(s.Transparent),
				)
				if cfg.block {
					btn.Style(s.Grow(1), s.Shrink(1), s.Basis(0), s.MinWidth(0))
				}
				btn.Role(ui.RoleTab).Label(label).AccessSelected(func() bool {
					return selected.Get() == item
				})
				btn.Children(func() {
					ui.Text(label).Style(
						s.FontSize(fontSz),
						s.LineHeight(lineH/fontSz),
						s.SingleLine(true),
						ui.Animate(&ui.Transition{Animation: anim, Colors: true}),
						s.Dynamic(func() s.Attr {
							switch {
							case cfg.disabled:
								return s.TextColor(tok.Weak)
							case selected.Get() == item:
								return s.TextColor(tok.Text)
							default:
								return s.TextColor(tok.TextSecondary)
							}
						}),
					)
				})
				if cfg.disabled {
					btn.Disabled(true).DimDisabled(false)
				} else {
					btn.OnClick(func() {
						if selected.Get() == item {
							return
						}
						selected.Set(item)
						if cfg.onChange != nil {
							cfg.onChange(item)
						}
					})
					// roving tabindex 思路的键盘切换：←/→ 循环、Home/End 首尾，
					// 与 Tabs / CapsuleTabs 一致，切换后把焦点移到目标页签。
					// 起点是当前焦点项 item（Tab 可把焦点移到非选中项），不是
					// selected；目标与已经选中的项相同时不重复触发 onChange。
					btn.OnKey(func(k ui.KeyEvent) bool {
						if k.Mods != 0 || len(items) == 0 {
							return false
						}
						n := len(items)
						cur := item
						var next int
						switch k.Key {
						case ui.KeyLeft:
							next = (cur - 1 + n) % n
						case ui.KeyRight:
							next = (cur + 1) % n
						case ui.KeyHome:
							next = 0
						case ui.KeyEnd:
							next = n - 1
						default:
							return false
						}
						if selected.Peek() != next {
							selected.Set(next)
							if cfg.onChange != nil {
								cfg.onChange(next)
							}
						}
						if next != cur && next < len(btns) {
							btns[next].Focus()
						}
						return true
					})
				}
				btns = append(btns, btn)
			}
		})
		// 选中块跟随：尺寸 / 选中变化时更新（首次直接到位）。
		inited := false
		ui.Effect(func() {
			idx := selected.Get()
			if len(btns) == 0 {
				return
			}
			total := float32(0)
			x := float32(0)
			found := idx >= 0 && idx < len(btns)
			activeX, activeW := float32(0), float32(0)
			for i := range btns {
				w := btns[i].Size().Get().Width
				if i == idx {
					activeX, activeW = x, w
				}
				x += w
				total += w
			}
			if total <= 0 {
				return
			}
			if !found {
				activeW = 0
			}
			if !inited {
				inited = true
				thumbX.Jump(activeX)
				thumbW.Jump(activeW)
			} else {
				thumbX.Set(activeX)
				thumbW.Set(activeW)
			}
		})
		ui.Effect(func() {
			thumbX.Get()
			thumbW.Get()
			thumb.Repaint()
		})
	})
	return root
}
