package antmobile

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Switch（antd-mobile v5.43.0 Switch 换肤，docs/design/16 §6.5）。
//
// 视觉规格（switch.css）：轨道 51×31、圆角 31px（选中主色底，未选中 Border
// 灰）；内部 :before 白色圆角层 inset 2px（选中缩放为 0）；把手 27×27 白色
// 圆、三层阴影（选中右移 20px）；内部文字 15px、未选中 Weak / 选中白字、
// 左右 margin 随状态过渡；禁用/加载 40% 不透明度、把手内 14px 转圈；过渡
// 200ms（颜色、把手位置、before 缩放）。

// SwitchOption 定制开关。
type SwitchOption func(*switchConfig)

type switchConfig struct {
	disabled      bool
	loading       bool
	onChange      func()
	label         string
	checkedText   string
	uncheckedText string
}

// SwitchDisabled 禁用（不响应点击，40% 不透明度）。
func SwitchDisabled(b bool) SwitchOption { return func(c *switchConfig) { c.disabled = b } }

// SwitchLoading 加载中（把手内转圈、点击拦截，40% 不透明度）。
func SwitchLoading(b bool) SwitchOption { return func(c *switchConfig) { c.loading = b } }

// SwitchOnChange 状态切换回调（切换后的新值由信号持有）。
func SwitchOnChange(fn func()) SwitchOption { return func(c *switchConfig) { c.onChange = fn } }

// SwitchAriaLabel 无障碍朗读名。
func SwitchAriaLabel(label string) SwitchOption { return func(c *switchConfig) { c.label = label } }

// SwitchCheckedText 选中时轨道内文字。
func SwitchCheckedText(text string) SwitchOption {
	return func(c *switchConfig) { c.checkedText = text }
}

// SwitchUncheckedText 未选中时轨道内文字。
func SwitchUncheckedText(text string) SwitchOption {
	return func(c *switchConfig) { c.uncheckedText = text }
}

// Switch 受控开关（状态由信号绑定）：
//
//	on := ui.NewSignal(false)
//	antmobile.Switch(on, antmobile.SwitchOnChange(func() { ... }))
func Switch(on *ui.Signal[bool], opts ...SwitchOption) ui.Element {
	if on == nil {
		panic("antmobile.Switch: on signal must not be nil")
	}
	cfg := switchConfig{}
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
		trW      = float32(51) // switch.css --width: 51px
		trH      = float32(31) // --height: 31px
		bw       = float32(2)  // --border-width: 2px
		handle   = trH - 2*bw  // 27px
		slideX   = trW - 2*bw - handle
		spinSize = float32(14) // .adm-switch-spin-icon 14×14
	)
	anim := ui.Animation{Duration: 200 * time.Millisecond, Ease: easeCSS}
	guard := cfg.disabled || cfg.loading
	// 轨道内文字随选中在左右 margin 间移动（antd-mobile: transition margin 200ms）：
	// 文字层占满轨道居中，用偏移量表达 margin 中心（未选中 +13 / 选中 -13）。
	textShift := ui.AnimateTo(func() float32 {
		shift := (handle + bw + 5 - 8) / 2
		if on.Get() {
			return -shift
		}
		return shift
	}, anim)

	el := ui.ButtonBase().Style(
		s.Width(trW), s.Height(trH),
		s.Shrink(0),
		s.AlignSelf(s.Center),
		s.Position(s.Relative),
		s.Radius(trH),
		s.Overflow(s.Clip),
	)
	// Switch 的可访问语义：角色 switch + 实时 checked；默认名随状态读作
	// 「已开启 / 已关闭」，显式 SwitchAriaLabel 时覆盖。ButtonBase 本身已可
	// 聚焦并支持 Enter / Space 触发 OnClick。
	el.Role(ui.RoleSwitch).Checked(func() bool { return on.Get() })
	if guard {
		el.Style(s.Opacity(0.4))
	}
	el.Children(func() {
		track := ui.Box().Style(
			s.Width(trW), s.Height(trH),
			s.Position(s.Relative),
			s.Radius(dip31),
			s.Overflow(s.Clip),
			s.Dynamic(func() s.Attr {
				if on.Get() {
					return s.Background(tok.Primary)
				}
				return s.Background(tok.Border)
			}),
			ui.Animate(&ui.Transition{Animation: anim, Colors: true}),
		)
		track.Children(func() {
			// 未选中时的白色内层（选中缩放到 0）。
			ui.Box().Style(
				s.Position(s.Absolute),
				s.Left(bw), s.Top(bw), s.Right(bw), s.Bottom(bw),
				s.Radius(handle),
				s.Background(tok.Background),
				s.Pose(func() s.Transform {
					if on.Get() {
						return s.Transform{Scale: 0}
					}
					return s.Transform{Scale: 1}
				}),
				ui.Animate(&ui.Transition{Animation: anim, Pose: true}),
			)
			// 轨道内文字。
			if cfg.checkedText != "" || cfg.uncheckedText != "" {
				inner := ui.Row().Style(
					s.Position(s.Absolute),
					s.Left(0), s.Top(0), s.Width(trW), s.Height(trH),
					s.Align(s.Center), s.Justify(s.Center),
					ui.LivePose(ui.AnimatedPose{X: textShift}),
				)
				inner.Children(func() {
					ui.Dynamic(func() {
						text := cfg.uncheckedText
						color := tok.Weak
						if on.Get() {
							text = cfg.checkedText
							color = tok.TextLightSolid
						}
						if text == "" {
							return
						}
						ui.Text(text).Style(
							s.TextColor(color),
							s.FontSize(tok.FontSize7),
							s.LineHeight(trH/tok.FontSize7),
							s.SingleLine(true),
						)
					})
				})
			}
			// 把手。
			knob := ui.Row().Style(
				s.Position(s.Absolute),
				s.Left(bw), s.Top(bw),
				s.Width(handle), s.Height(handle),
				s.Radius(handle),
				s.Background(tok.TextLightSolid),
				s.Align(s.Center), s.Justify(s.Center),
				s.Shadow(
					s.BoxShadow{Blur: 2, Color: overlayBlack(0.2)},
					s.BoxShadow{Y: 2, Blur: 11.5, Color: overlayBlack(0.08)},
					s.BoxShadow{X: -1, Y: 2, Blur: 2, Color: overlayBlack(0.1)},
				),
				s.Pose(func() s.Transform {
					if on.Get() {
						return s.Transform{X: slideX}
					}
					return s.Transform{}
				}),
				ui.Animate(&ui.Transition{Animation: anim, Pose: true, Shadow: true}),
			)
			if cfg.loading {
				knob.Children(func() {
					spin := ui.Box().Style(s.Width(spinSize), s.Height(spinSize), s.Shrink(0))
					spin.Draw(func(p *ui.Painter, r ui.Rect) {
						// antd switch SpinIcon：14px 旋转弧 1s linear infinite。
						deg := float32(0)
						if !p.ReduceMotion() {
							deg = float32(p.Now().UnixMilli()%1000) / 1000 * 360
							p.RepaintAfter(16 * time.Millisecond)
						}
						// spin-icon.js：28×28 viewBox 的 1px 环弧，CSS 缩到 14px。
						cx, cy := r.X+r.W/2, r.Y+r.H/2
						rad := r.W * 6.27 / 14
						stroke := r.W * 0.97 / 14
						var arc ui.Path
						arc.Cap(ui.ButtCap)
						const steps = 28
						for i := 0; i <= steps; i++ {
							a := deg + 300*float32(i)/steps
							x := cx + rad*cosd(a)
							y := cy + rad*sind(a)
							if i == 0 {
								arc.MoveTo(x, y)
							} else {
								arc.LineTo(x, y)
							}
						}
						p.StrokePath(&arc, stroke, tok.Primary)
					})
				})
			}
		})
	})
	el.Disabled(guard).DimDisabled(false)
	if cfg.label != "" {
		el.Label(cfg.label)
	} else {
		el.Label(func() string {
			if on.Get() {
				return loc().SwitchOn
			}
			return loc().SwitchOff
		})
	}
	el.OnClick(func() {
		if guard {
			return
		}
		on.Set(!on.Get())
		if cfg.onChange != nil {
			cfg.onChange()
		}
	})
	return el
}
