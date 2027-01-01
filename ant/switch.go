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
// 尺寸对齐 antd：44×22 轨道、18px 圆形滑块、2px 内边距；选中为主色。带
// checked/unchecked 文字时轨道宽按 antd inner 内容自动增长（如「开/关」45）。
// 共享选项中 Size / Disabled / Loading / OnChange / AriaLabel 生效（Size 只
// 区分 Small 与其余两档）；Placeholder / AllowClear / Invalid / OnClick 不生效。
func Switch(c *ui.Context, on *bool, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	return switchControl(c, on, cfg)
}

// switchCursor 是 antd Switch 根的光标：基础 pointer（switch/style/index.js:
// 249），loading 与 disabled 都并入 mergedDisabled，共用 not-allowed
// （:264-268，连后代也是），所以 Switch 的 loading 不是 Button 的 default。
func switchCursor(cfg *controlConfig) ui.Cursor {
	if cfg.disabled || cfg.loading {
		return ui.CursorNotAllowed
	}
	return ui.CursorPointer
}

// switchControl 自绘 antd Switch 轨道与滑块（原生 Switch 尺寸固定 40×22）。
// 默认高 22（字号 × 行高）、滑块 18、最小宽 44；小号高 16、滑块 12、最小宽 28。
func switchControl(c *ui.Context, on *bool, cfg *controlConfig) ui.Element {
	t := c.Theme()
	h, knob, minW := t.Space(5.5), t.Space(4.5), t.Space(11)
	small := cfg.controlSize() == internal.SizeSmall
	if small {
		h, knob, minW = t.Space(4), t.Space(3), t.Space(7)
	}
	// antd switch/style 的 inner 几何（默认 22/18/2 → innerMin=9、
	// innerMax=24；小号 16/12/2 → 6/18）。根宽随两个标签中较宽者增长：
	// 无字保持 minWidth，有字为 innerMax+innerMin+标签宽（"开/关" 默认
	// 45、小号 36；"已开启/已关闭" 69），与 antd 的 inline-block 宽度一致。
	pad := t.Space(0.5)
	innerMin := knob / 2
	innerMax := knob + 3*pad
	font := internal.FontText(t, 0.86)
	measure := func(s string) float32 {
		if s == "" {
			return 0
		}
		w, _ := c.MeasureText(1e9, ui.Span{Text: s, Size: font})
		return w
	}
	checkedW, uncheckedW := measure(cfg.checkedText), measure(cfg.uncheckedText)
	labelW := checkedW
	if uncheckedW > labelW {
		labelW = uncheckedW
	}
	trackW := innerMax + innerMin + labelW
	if trackW < minW {
		trackW = minW
	}
	// span 的 width:auto 填满 inner 的内容盒；minWidth 占主导时它也会相应
	// 变宽（antd mixed/long 实测 span 宽 = 内容盒宽，文字在 span 内居中）。
	contentW := trackW - innerMax - innerMin
	// 隐藏一侧的 span 偏移：antd margin-inline-start = ±calc(100% −
	// (handle+2*padding) + innerMax*2)，即标签内容宽 + 2*innerMax −
	// (knob+2*pad)。默认 38（"开/关"）或 62（长标签），小号 32。
	shift := contentW + 2*innerMax - (knob + 2*pad)
	// :active 时可见 span 的 margin 微移：默认 padding*2=4，小号
	// marginXXS/2=2。
	nudge := 2 * pad
	if small {
		nudge = pad
	}
	track := ui.ButtonBase(c).
		MinWidth(minW).
		Width(trackW).
		AlignSelf(ui.Start). // 行内控件：Column 中不被交叉轴拉伸
		Height(h).
		Padding(0, pad).
		Radius(h / 2).
		AlignItems(ui.Center).
		Role(ui.RoleSwitch)
	track.Cursor(switchCursor(cfg))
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
	label := func(s string, x float32) {
		if s == "" {
			return
		}
		box := ui.Box(c).Absolute().Start(x).Top(0).Width(contentW).Height(h).Center()
		box.Children(func() {
			ui.Text(c, s).TextColor(t.AccentText).FontSize(font).SingleLine()
		})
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
		k := ui.Box(c).Size(knob, knob).Center().AlignItems(ui.Start).ZIndex(1)
		// 开/关时 track 的 Justify Start/End 改锚点（文字已独立在 inner
		// 里滑动）；Key 让滑块身份不随重建丢失，否则 Position Transition
		// 会把新节点直接摆到终点。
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
		// knob 仍在流的首/尾（Justify Start/End）之间做 200ms Position 位移；
		// inner 绝对铺满轨道并 Clip 两个同宽标签，knob 的
		// ZIndex(1) 使它永远盖在文字之上（对应 antd positioned handle）。
		if *on {
			track.Justify(ui.End)
		} else {
			track.Justify(ui.Start)
		}
		knobEl()
		// antd inner padding-inline-start/end 与 checked/unchecked span 的
		// margin-inline-start/end 都是 200ms ease-in-out（MotionSwitchHandle
		// 与 handle 同曲线）。它们的和就是两个 span 的逻辑起点；把和画成
		// 两条 AnimateTo 通道，逐帧从当前值补到新目标（中途反转也不跳）。
		innerMotion := internal.MotionSwitchHandle()
		checkedXTarget, uncheckedXTarget := innerMax-shift, innerMax
		if *on {
			checkedXTarget, uncheckedXTarget = innerMin, innerMin+shift
			if !cfg.disabled && !cfg.loading && track.Pressed() {
				checkedXTarget -= nudge
			}
		} else if !cfg.disabled && !cfg.loading && track.Pressed() {
			uncheckedXTarget += nudge
		}
		checkedX := track.AnimateTo("ant.switch.inner.checkedX", checkedXTarget, innerMotion)
		uncheckedX := track.AnimateTo("ant.switch.inner.uncheckedX", uncheckedXTarget, innerMotion)
		inner := ui.Box(c).Absolute().Start(0).Top(0).Size(trackW, h).
			Radius(h / 2).Clip()
		inner.Children(func() {
			label(cfg.checkedText, checkedX)
			label(cfg.uncheckedText, uncheckedX)
		})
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
		// SwitchWithLabel 是 v1 自有的可点击文字包装（antd 没有）；可点时
		// 与轨道一起用 pointer，disabled/loading 一起用 not-allowed。
		lbl.Cursor(switchCursor(cfg))
		if !cfg.disabled && !cfg.loading && lbl.Clicked() {
			*on = !*on
			if cfg.onChg != nil {
				cfg.onChg()
			}
		}
	})
	return row
}
