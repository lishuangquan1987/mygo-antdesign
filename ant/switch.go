package ant

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// Switch 开关（antd Switch）。开为品牌色：
//
//	ant.Switch(enabled, ant.OnChange(app.toggle))
//
// 状态绑定为 *ui.Signal[bool]（与原生 ui.Switch(on, label) 一致）。尺寸对齐 antd：
// 44×22 轨道、18px 圆形滑块、2px 内边距；选中为主色。OnChange 只在用户切换时
// 触发（程序写信号用 ui.Watch / ui.Effect 跟随）。
// 共享选项中 Size / Disabled / Loading / OnChange / AriaLabel 生效（Size 只
// 区分 Small 与其余两档）；Placeholder / AllowClear / Invalid / OnClick 不生效。
func Switch(on *ui.Signal[bool], opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	return switchControl(on, cfg)
}

// switchControl 自绘 antd Switch 轨道与滑块（原生 Switch 尺寸固定 40×22）。
// 默认高 22（字号 × 行高）、滑块 18、最小宽 44；小号高 16、滑块 12、最小宽 28。
func switchControl(on *ui.Signal[bool], cfg *controlConfig) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	h, knob, minW := t.Space(5.5), t.Space(4.5), t.Space(11)
	if cfg.controlSize() == internal.SizeSmall {
		h, knob, minW = t.Space(4), t.Space(3), t.Space(7)
	}
	var loadingSpin *ui.Animated
	if cfg.loading && !ui.Untrack(c.Preferences).ReduceMotion {
		// antd Switch 的 LoadingOutlined 同样走 .anticon-spin：1s linear 0→360°。
		// 减少动态效果时不建循环动画，保留静态 LoadingOutlined。
		loadingSpin = ui.Loop(time.Second, ui.Linear)
	}
	hover := ui.NewSignal(false)
	inkOff := internal.TextQuaternary(t) // antd 关闭态 = colorTextQuaternary
	track := ui.ButtonBase().Style(
		s.MinWidth(minW), s.AlignSelf(s.Start), s.Height(h),
		// antd 6 Switch：底色 / 滑块位移 / 阴影 200ms ease-in-out 过渡。
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseInOutCSS}, Colors: true, Position: true, Shadow: true}),
		// 轨道内文字按 antd switch-inner 的内缩排：关时文字左侧留滑块半径
		// （innerMinMargin = handleSize/2）作右边距，开时镜像。默认 44 宽下
		// 恰好是 antd 的 9 / 24 内缩；紧凑档下也让文字离开药丸圆角的裁切区。
		s.Padding(0, knob/2, 0, t.Space(0.5)),
		s.When(on, s.Padding(0, t.Space(0.5), 0, knob/2)),
		s.Radius(h/2), s.Align(s.Center), s.Gap(t.Space(0.75)),
		s.Justify(func() s.Alignment {
			if on.Get() {
				return s.End
			}
			return s.Start
		}),
		s.Dynamic(func() s.Attr {
			// 轨道底色：加载 / 开 / 关 三态；悬停取 hover 阶（禁用与加载不响应悬停）。
			bg := inkOff
			switch {
			case cfg.loading:
				if on.Get() {
					bg = s.Palette.Accent
				}
			case on.Get():
				bg = s.Palette.Accent
				if hover.Get() {
					bg = HoverColor(t, t.Accent)
				}
			default:
				if hover.Get() {
					bg = internal.TextTertiary(t)
				}
			}
			return s.Background(bg)
		}),
	).Role(ui.RoleSwitch)
	track.Checked(on)
	track.Label(loc().SwitchLabel)
	if cfg.label != "" {
		track.Label(cfg.label)
	}
	if !cfg.disabled && !cfg.loading {
		track.OnHover(func(in bool) { hover.Set(in) })
	}
	if cfg.disabled || cfg.loading {
		track.Disabled(true)
		// antd 禁用 / 加载：整体 opacity 0.65，而非 MyGo 的 50% 置灰。
		track.DimDisabled(false).Style(ui.LiveOpacity(0.65))
	}
	text := func(lbl string) {
		if lbl == "" {
			return
		}
		ui.Text(lbl).Style(s.TextColor(s.Palette.AccentText), s.FontSize(internal.FontText(t, 0.86)), s.SingleLine(true))
	}
	knobEl := func() {
		// 把手固定为白色（antd switch.handleBg 默认 #fff，不随主题取 colorBgContainer），
		// 暗色下才不会与深色轨道融为「镂空」。
		attrs := []s.Attr{
			s.Width(knob), s.Height(knob), s.Radius(knob / 2),
			s.Align(s.Center), s.Justify(s.Center), s.Background(white),
		}
		if !cfg.disabled && !cfg.loading {
			// antd：禁用 / 加载态把手不带阴影（box-shadow: none）。
			attrs = append(attrs, s.Shadow(s.BoxShadow{
				Y: t.Space(0.5), Blur: t.Space(1), Color: internal.HandleShadow(t),
			}))
		}
		k := ui.Box().Style(attrs...)
		if cfg.loading {
			// antd Switch 的 loading 图标是 LoadingOutlined（不是 Spin 的
			// 四点 Looper）；switchLoadingIconSize = fontSizeIcon * .75。
			// 本地以 fontSizeSM(Rem .86) 作为 fontSizeIcon 的对应度量。
			k.Children(func() {
				// antd：开态 loading 图标取 switchColor（主色）；关态取
				// switchLoadingIconColor = rgba(0,0,0,0.65)。
				icon := s.Palette.Accent
				// 父级 ui.Dynamic 已读取 on.Get() 决定重建，这里用 Peek 拿同一帧值。
				if !on.Peek() {
					icon = black.Alpha(0.65)
				}
				glyph := Icon(IconLoading, IconSizeDIP(internal.Rem(t, 0.86)*0.75))
				glyph.Style(s.TextColor(icon))
				if loadingSpin != nil {
					glyph.Style(s.Rotate(func() float32 { return loadingSpin.Get() * 360 }))
				}
			})
		}
	}
	track.Children(func() {
		// 关：滑块在左、文字在右；开：文字在左、滑块在右（antd inner 布局）。
		ui.Dynamic(func() {
			if on.Get() {
				text(cfg.checkedText)
				knobEl()
			} else {
				knobEl()
				text(cfg.uncheckedText)
			}
		})
	})
	var wave *clickWave
	if !cfg.disabled && !cfg.loading {
		// antd Switch Wrapper 带 Wave；target 是整条轨道，普通 400ms / 2s。
		// 颜色按点击后的计算样式：hover 中的开/关轨道取对应 hover 色，
		// 否则取主色 / colorTextQuaternary。禁用与 loading 都无 Wave。
		wave = attachClickWave(track, clickWaveConfig{
			radius: h / 2,
			color: func() s.Color {
				if on.Peek() {
					if hover.Peek() {
						return HoverColor(t, t.Accent)
					}
					return t.Accent
				}
				if hover.Peek() {
					return internal.TextTertiary(t)
				}
				return inkOff
			},
			fallback: t.Accent,
		})
	}
	track.OnClick(func() {
		if cfg.disabled || cfg.loading {
			return
		}
		on.Set(!on.Peek())
		if wave != nil {
			wave.start()
		}
		if cfg.onChg != nil {
			cfg.onChg()
		}
	})
	return track
}

// SwitchWithLabel 带旁边文字的开关（组合 Switch + 标签文本）：点击文字与点击
// 轨道等效。状态绑定为 *ui.Signal[bool]。共享选项中 Size / Disabled / Loading /
// OnChange / AriaLabel 生效（Loading 与 Disabled 时文字同样不可点）；Size 只
// 区分 Small 与其余两档。
func SwitchWithLabel(on *ui.Signal[bool], label string, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)
	if label != "" {
		markSelfNamedControl()
	}
	row := ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center))
	row.Children(func() {
		// 可见文案默认就是开关的朗读名（AriaLabel 显式给出时优先）。
		trackCfg := *cfg
		if trackCfg.label == "" {
			trackCfg.label = label
		}
		switchControl(on, &trackCfg)
		// antd：禁用控件的标签为 colorTextDisabled。
		lblColor := checkboxLabelColor(t, cfg)
		lbl := ui.Text(label).Style(s.TextColor(lblColor), s.FontSize(t.FontSize))
		lbl.OnClick(func() {
			if cfg.disabled || cfg.loading {
				return
			}
			on.Set(!on.Peek())
			if cfg.onChg != nil {
				cfg.onChg()
			}
		})
	})
	return row
}
