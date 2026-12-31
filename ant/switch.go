package ant

import (
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// Switch 开关（antd Switch）。开为品牌色：
//
//	ant.Switch(c, &app.enabled, ant.OnChange(app.toggle))
//
// 尺寸对齐 antd：44×22 轨道、18px 圆形滑块、2px 内边距；选中为主色。
// 共享选项中 Size / Disabled / Loading / OnChange / AriaLabel 生效（Size 只
// 区分 Small 与其余两档）；Placeholder / AllowClear / Invalid / OnClick 不生效。
func Switch(c *ui.Context, on *bool, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	return switchControl(c, on, cfg)
}

// switchControl 自绘 antd Switch 轨道与滑块（原生 Switch 尺寸固定 40×22）。
// 默认高 22（字号 × 行高）、滑块 18、最小宽 44；小号高 16、滑块 12、最小宽 28。
func switchControl(c *ui.Context, on *bool, cfg *controlConfig) ui.Element {
	t := c.Theme()
	h, knob, minW := t.Space(5.5), t.Space(4.5), t.Space(11)
	if cfg.controlSize() == internal.SizeSmall {
		h, knob, minW = t.Space(4), t.Space(3), t.Space(7)
	}
	track := ui.ButtonBase(c).
		MinWidth(minW).
		AlignSelf(ui.Start). // 行内控件：Column 中不被交叉轴拉伸
		Height(h).
		Padding(0, t.Space(0.5)).
		Radius(h / 2).
		AlignItems(ui.Center).
		Gap(t.Space(2)).
		Role(ui.RoleSwitch)
	if cfg.label != "" {
		track.Label(cfg.label)
	} else {
		track.Label(loc().SwitchLabel)
	}
	inkOff := internal.TextQuaternary(t) // antd 关闭态 = colorTextQuaternary
	switch {
	case cfg.loading:
		// antd loading：整体 65% 不透明度，滑块内显示旋转指示。
		track.Background(inkOff)
		if *on {
			track.Background(t.Accent)
		}
	case *on:
		track.Background(t.Accent)
		if !cfg.disabled && track.Hovered() {
			track.Background(HoverColor(t, t.Accent))
		}
	default:
		track.Background(inkOff)
		if !cfg.disabled && track.Hovered() {
			track.Background(internal.TextTertiary(t))
		}
	}
	// antd 6.7.2 Switch 根 `.ant-switch` 是 transition: all 200ms，不写
	// timing-function → CSS 默认 ease；轨道底色与 root opacity 共用它；
	// handle 的位移/阴影是独立的 200ms ease-in-out（见下方 knobEl）。
	switchMotion := internal.MotionSwitch()
	track.Transition(ui.ElementTransition{
		Duration: switchMotion.Duration,
		Ease:     switchMotion.Ease,
		Colors:   true,
	})
	// antd disabled/loading 的 root 是 `transition: all 200ms`（CSS ease）：
	// root opacity 会补到 0.65，而不是直接瞬变。筛选器里的 `* { boxShadow:none }`
	// 匹配后代元素，不匹配 handle 的 ::before，所以滑块阴影保持。
	rootOpacity := float32(1)
	if cfg.disabled || cfg.loading {
		rootOpacity = 0.65
	}
	if faded := track.AnimateTo("ant.switch.root.opacity", rootOpacity, switchMotion); faded < 1 {
		// 启用态本来就默认 opacity=1，不必显式再乘积（会引入 1 级取整差、改动
		// 无关的启用截图）；禁用/回程时写成动画值。
		track.Opacity(faded)
	}
	if cfg.disabled || cfg.loading {
		track.Disabled(true)
		// 关掉 MyGo 的 50% 置灰，改画 antd 的 root opacity 0.65（已在上方过渡）。
		track.DimDisabled(false)
	}
	text := func(s string) {
		if s == "" {
			return
		}
		ui.Text(c, s).TextColor(t.AccentText).FontSize(internal.FontText(t, 0.86)).SingleLine()
	}
	knobEl := func() {
		// 把手固定为白色（antd switch.handleBg 默认 #fff，不随主题取 colorBgContainer），
		// 暗色下才不会与深色轨道融为「镂空」。
		k := ui.Box(c).Size(knob, knob).Radius(knob / 2).Center().Background(white)
		// 开/关时文字与滑块的子元素顺序互换；Key 让滑块身份跟着自身走，
		// 否则 Position Transition 会把新节点直接摆到终点。
		k.Key("ant.switch.handle")
		// antd：handle 的 all 200ms ease-in-out（位移与阴影一起过渡）；根轨道
		// 底色仍是 Round 2 的 200ms CSS ease。
		handleMotion := internal.MotionSwitchHandle()
		k.Transition(ui.ElementTransition{
			Duration: handleMotion.Duration,
			Ease:     handleMotion.Ease,
			Position: true,
			Shadows:  true,
		})
		// antd：handle::before 的阴影在所有状态都存在；disabled/loading 只把 root
		// opacity 降到 65%。`.ant-switch-disabled *` 不命中 ::before。
		k.Shadow(0, t.Space(0.5), t.Space(1), 0, internal.HandleShadow(t))
		if cfg.loading {
			// 滑块里的旋转指示：Spinner 的布局尺寸是字号的 1.25 倍，
			// 用 Scale 缩到滑块内部，布局仍占一个滑块宽。
			k.Children(func() {
				ui.Spinner(c).TextColor(t.Accent).Scale(0.62, 0.62)
			})
		}
	}
	track.Children(func() {
		// 关：滑块在左、文字在右；开：文字在左、滑块在右（antd inner 布局）。
		if *on {
			track.Justify(ui.End)
			text(cfg.checkedText)
			knobEl()
		} else {
			track.Justify(ui.Start)
			knobEl()
			text(cfg.uncheckedText)
		}
	})
	if !cfg.disabled && !cfg.loading && track.Clicked() {
		*on = !*on
		if cfg.onChg != nil {
			cfg.onChg()
		}
	}
	return track
}

// SwitchWithLabel 带旁边文字的开关（组合 Switch + 标签文本）：点击文字与点击
// 轨道等效。共享选项中 Size / Disabled / Loading / OnChange / AriaLabel 生效
// （Loading 与 Disabled 时文字同样不可点）；Size 只区分 Small 与其余两档。
func SwitchWithLabel(c *ui.Context, on *bool, label string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := c.Theme()
	row := ui.Row(c).Gap(t.Space(2)).AlignItems(ui.Center)
	row.Children(func() {
		switchControl(c, on, cfg)
		// antd：禁用控件的标签为 colorTextDisabled。
		lblColor := checkboxLabelColor(t, cfg)
		lbl := ui.Text(c, label).TextColor(lblColor).FontSize(t.FontSize)
		if !cfg.disabled && !cfg.loading && lbl.Clicked() {
			*on = !*on
			if cfg.onChg != nil {
				cfg.onChg()
			}
		}
	})
	return row
}
