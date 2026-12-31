package ant

import (
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// switchHandleActiveInset 对应 antd 6.7.2 switchHandleActiveInset: '-30%'：
// 按下时 handle 白底只向轨道内侧多伸出 handle 宽度的 30%。
const switchHandleActiveInset = float32(0.30)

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
		handleMotion := internal.MotionSwitchHandle()
		// antd `.ant-switch:not(.ant-switch-disabled):active
		// .ant-switch-handle::before`：按下时 inset-inline-end/start 从 0
		// 变到 -30%（200ms ease-in-out），只向轨道内侧拉长 handle 的白底；
		// handle 自身 18×18 的布局和 Position 位移不变。loading 在 antd
		// Switch 里并入 mergedDisabled，因此同样不触发 active。
		var insetStartTarget, insetEndTarget float32
		if !cfg.disabled && !cfg.loading && track.Pressed() {
			if *on {
				insetStartTarget = knob * switchHandleActiveInset
			} else {
				insetEndTarget = knob * switchHandleActiveInset
			}
		}
		// 两个 inset 各自补间，像 antd 的两个 CSS 属性一样在松开/换态时
		// 从当前值转向新目标（不会因锚点立刻翻转而跳边）。
		insetStart := track.AnimateTo("ant.switch.handle.insetStart", insetStartTarget, handleMotion)
		insetEnd := track.AnimateTo("ant.switch.handle.insetEnd", insetEndTarget, handleMotion)
		faceW := knob + insetStart + insetEnd
		// 外层固定为滑块尺寸：按下只放大内层脸，不挤动文字或轨道布局。
		// 外层跨轴用逻辑 Start、face 用逻辑 MarginStart(-insetStart)：
		// LTR 的 Start 在左/RTL 在右，两侧 inset 均与 antd RTL 镜像一致。
		k := ui.Box(c).Size(knob, knob).Center().AlignItems(ui.Start)
		// 开/关时文字与滑块的子元素顺序互换；Key 让滑块身份跟着自身走，
		// 否则 Position Transition 会把新节点直接摆到终点。
		k.Key("ant.switch.handle")
		// antd：handle 的 all 200ms ease-in-out；外层 k 保持 Position 位移，
		// face 自己挂 Colors/Shadows Transition；根轨道底色仍是 Round 2
		// 的 200ms CSS ease。
		k.Transition(ui.ElementTransition{
			Duration: handleMotion.Duration,
			Ease:     handleMotion.Ease,
			Position: true,
		})
		k.Children(func() {
			// antd handle::before 的白色胶囊（handleBg 固定 #fff，不随主题取
			// colorBgContainer）与阴影。disabled/loading 时阴影仍保留：
			// `.ant-switch-disabled *` 不命中伪元素；只降 root opacity。
			face := ui.Box(c).Height(knob).Width(faceW).Shrink(0).Center().
				MarginStart(-insetStart).
				Radius(knob / 2).Background(white)
			// 宽度已经由上面两个 AnimateTo 的 inset 逐帧算好；不能再挂 Width
			// Transition，否则二次插值会让 200ms 到不了目标宽度。
			face.Transition(ui.ElementTransition{
				Duration: handleMotion.Duration,
				Ease:     handleMotion.Ease,
				Colors:   true,
				Shadows:  true,
			})
			face.Shadow(0, t.Space(0.5), t.Space(1), 0, internal.HandleShadow(t))
			if cfg.loading {
				// 滑块里的旋转指示：Spinner 的布局尺寸是字号的 1.25 倍，
				// 用 Scale 缩到滑块内部，布局仍占一个滑块宽。
				face.Children(func() {
					ui.Spinner(c).TextColor(t.Accent).Scale(0.62, 0.62)
				})
			}
		})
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
