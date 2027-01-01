package ant

import (
	"sync"
	"sync/atomic"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// Checkbox 复选框（antd Checkbox）。16px 方块、圆角 4，选中为主色实底 + 白勾，
// 悬停时未选中描边变主色、选中底色取 hover 阶；禁用为浅灰底 + 灰描边 + 25% 勾：
//
//	var agree bool
//	ant.Checkbox(c, &agree, "同意协议", ant.OnChange(app.validate))
//
// 共享选项中 Disabled / OnChange / AriaLabel 生效（默认文字即朗读名，AriaLabel
// 用于覆盖它，如图标复选框）；Checkbox 无尺寸档，Size / Loading / Placeholder /
// AllowClear / Invalid / OnClick 不生效。CheckboxState / CheckboxGroup / Radio 同此。
func Checkbox(c *ui.Context, checked *bool, label string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	if checkboxGroupDisabled.Load() > 0 {
		// antd Checkbox.Group disabled：整组生效，子项无需再传 Disabled。
		cfg.disabled = true
	}
	t := c.Theme()

	// 自绘方块 + 文字（间距 8px）；CheckboxBase 负责点击 / 空格切换与 Changed。
	// 位于 CheckboxGroup 内时把状态指针登记给组，供主框推导全选 / 半选。
	checkboxGroupRegister(checked)
	row := ui.CheckboxBase(c, checked).Gap(t.Space(2)).AlignItems(ui.Center)
	row.Cursor(choiceCursor(cfg))
	if cfg.label != "" {
		row.Label(cfg.label)
	}
	row.Children(func() {
		checkboxFace(c, t, cfg, *checked, false, row.Hovered(), true)
		ui.Text(c, label).TextColor(checkboxLabelColor(t, cfg)).FontSize(t.FontSize)
	})
	if cfg.disabled {
		// 关闭 MyGo 的 50% 自动淡出：禁用配色已按 antd 显式绘制（灰底 +
		// 25% 勾 + 禁用色文字），再叠一层淡出会把 25% 洗成约 12.5%（与
		// 同文件 Radio 的处理一致）。
		row.Disabled(true).DimDisabled(false)
	}
	if cfg.onChg != nil && row.Changed() {
		cfg.onChg()
	}
	return row
}

// checkboxLabelColor 复选框 / 单选框文字色：默认 colorText，禁用 colorTextDisabled。
func checkboxLabelColor(t *ui.Theme, cfg *controlConfig) ui.Color {
	if cfg.disabled {
		return internal.TextDisabled(t)
	}
	return t.Text
}

// choiceCursor 是 antd Checkbox / Radio / Radio.Button wrapper 的光标：
// 启用 pointer，disabled not-allowed（checkbox/style/index.js:33、:180；
// radio/style/index.js:120、:129、:281、:440）。CheckboxState 与
// CheckboxGroup 主框是同一类选择控件，Toggle / ToggleGroup 是 Radio.Button。
func choiceCursor(cfg *controlConfig) ui.Cursor {
	if cfg.disabled {
		return ui.CursorNotAllowed
	}
	return ui.CursorPointer
}

// checkboxMarkMotion 把一个标记的 Scale 与透明度各自用 AnimateTo 补间，再写回元素。
// 两条值可各走 antd 的曲线（v0.11.1 的 Pose 只有一条 Easing）；animate=false 时
// 用 Jump 立即落位，供 CheckboxGroup 首次推导主框状态（上一帧尚无子项）用，避免
// 初始同步也发起补间。Scale 走 AnimateTo 而不是 AnimatePose 是为了能用 Jump。
// freeze=true 用于带 Delay 的重新入场：v0.11.1 的 Delay 会让旧退场继续跑完，
// 而 CSS transition-delay 会冻结当下值；先把刚读到的当前值 Jump 落定，再挂
// 同一个带 Delay 的 AnimateTo，才能延迟结束后从该值补向新目标。
func checkboxMarkMotion(mark ui.Element, key string, scale, opacity float32,
	scaleAnim, fadeAnim ui.Animation, animate, freeze bool) {
	if animate {
		s := mark.AnimateTo(key+".scale", scale, scaleAnim)
		o := mark.AnimateTo(key+".opacity", opacity, fadeAnim)
		if freeze && scaleAnim.Delay > 0 {
			mark.Jump(key+".scale", s)
			s = mark.AnimateTo(key+".scale", scale, scaleAnim)
		}
		if freeze && fadeAnim.Delay > 0 {
			mark.Jump(key+".opacity", o)
			o = mark.AnimateTo(key+".opacity", opacity, fadeAnim)
		}
		mark.Scale(s, s).Opacity(o)
		return
	}
	s := mark.Jump(key+".scale", scale)
	o := mark.Jump(key+".opacity", opacity)
	mark.Scale(s, s).Opacity(o)
}

// checkboxFace 绘制 16px 复选方块（antd checkbox）：checked 实底 + 白勾；mixed 为
// 白底灰描边 + 8px 主色方块点；未选中白底灰描边，悬停描边主色；禁用浅灰底。
// animate=false 只用于 CheckboxGroup 首次状态同步，详见 checkboxMarkMotion。
func checkboxFace(c *ui.Context, t *ui.Theme, cfg *controlConfig, checked, mixed, hovered, animate bool) ui.Element {
	box := ui.Box(c).Size(t.Space(4), t.Space(4)).
		Radius(internal.ControlRadius(t, Small)).Center().Shrink(0)
	checkFG := white
	if cfg.disabled {
		checkFG = internal.TextDisabled(t)
	}
	prevChecked := ui.Local(box, "ant.checkbox.prevChecked", func() bool { return checked })
	prevMixed := ui.Local(box, "ant.checkbox.prevMixed", func() bool { return mixed })
	checkChanged := *prevChecked != checked
	mixedChanged := *prevMixed != mixed
	*prevChecked = checked
	*prevMixed = mixed
	switch {
	case cfg.disabled:
		box.Background(internal.FillDisabled(t)).Border(1, t.Border)
	case checked:
		bg := t.Accent
		if hovered {
			bg = HoverColor(t, t.Accent)
		}
		box.Background(bg).Border(1, bg)
	case mixed:
		box.Background(t.Surface).Border(1, t.Border)
		if hovered {
			box.Border(1, t.Accent)
		}
	default:
		box.Background(t.Surface).Border(1, t.Border)
		if hovered {
			box.Border(1, t.Accent)
		}
	}
	box.Children(func() {
		// antd Checkbox 勾：入场 200ms EaseOutBack + 100ms 延迟；退场 transform
		// 100ms EaseInBack，而基础规则单独声明 opacity 100ms（CSS 默认 ease）。
		// Scale 与透明度都走 AnimateTo→元素属性（Opacity 自带 0..1 钳制），因为
		// v0.11.1 的 Pose 只有一条曲线，而 Motion.Opacity 超调不钳制。
		check := Icon(c, Check, IconSizeDIP(t.Space(2.5)), IconColor(checkFG))
		if checked {
			checkboxMarkMotion(check, "ant.checkbox.check", 1, 1,
				internal.MotionCheckboxCheck(), internal.MotionCheckboxCheck(), animate, checkChanged)
		} else {
			checkboxMarkMotion(check, "ant.checkbox.check", 0, 0,
				internal.MotionCheckboxCheckExit(), internal.MotionCheckboxMarkFade(), animate, checkChanged)
		}
		// antd 6 indeterminate：中央 8×8 主色方块（::after scale(1)，无圆角）。
		// 半选点 100ms EaseInBack 入场/退场，隐藏态同 antd 的 scale(0)。
		dot := t.Accent
		if cfg.disabled {
			dot = internal.TextDisabled(t)
		}
		// 常驻勾仍占原来的居中流式位置；半选点用同内容盒大小的绝对层覆盖，
		// 避免两个标记同时存在时并排布局把勾挤偏。
		mixedLayer := ui.Box(c).Absolute().Left(0).Top(0).
			Size(t.Space(4)-2, t.Space(4)-2).Center()
		mixedLayer.Children(func() {
			mixedMark := ui.Box(c).Size(t.Space(2), t.Space(2)).Background(dot)
			mixedMotion := internal.MotionCheckboxMixed()
			if mixed {
				checkboxMarkMotion(mixedMark, "ant.checkbox.mixed", 1, 1,
					mixedMotion, internal.MotionCheckboxMarkFade(), animate, mixedChanged)
			} else {
				checkboxMarkMotion(mixedMark, "ant.checkbox.mixed", 0, 0,
					mixedMotion, internal.MotionCheckboxMarkFade(), animate, mixedChanged)
			}
		})
	})
	// antd 6.7.2 checkbox/style/index.js:66：方块 all 300ms（默认 CSS ease）。
	// 组首次同步（animate=false）用负 Duration：颜色立即显示，同时保留 transition
	// 记录，下一帧的真实状态切换才不会被当 fresh 而直接跳色。
	boxTransition := internal.MotionCheckbox()
	boxMotion := ui.ElementTransition{
		Duration: boxTransition.Duration,
		Ease:     boxTransition.Ease,
		Colors:   true,
	}
	if !animate {
		boxMotion.Duration = -1
	}
	box.Transition(boxMotion)
	return box
}

// CheckboxState 三态复选框（antd Checkbox indeterminate：全选 / 半选 / 未选），
// 典型场景是「全选」框：
//
//	var all ui.CheckState
//	ant.CheckboxState(c, &all, "全选")
//
// 共享选项中 Disabled / OnChange / AriaLabel 生效，其余不生效（同 Checkbox）。
func CheckboxState(c *ui.Context, state *ui.CheckState, label string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := c.Theme()
	row := ui.CheckboxStateBase(c, state).Gap(t.Space(2)).AlignItems(ui.Center)
	row.Cursor(choiceCursor(cfg))
	if cfg.label != "" {
		row.Label(cfg.label)
	}
	row.Children(func() {
		checkboxFace(c, t, cfg, *state == ui.CheckOn, *state == ui.CheckMixed, row.Hovered(), true)
		ui.Text(c, label).TextColor(checkboxLabelColor(t, cfg)).FontSize(t.FontSize)
	})
	if cfg.disabled {
		// 关闭自动淡出（理由同 Checkbox：禁用配色已显式绘制）。
		row.Disabled(true).DimDisabled(false)
	}
	if cfg.onChg != nil && row.Changed() {
		cfg.onChg()
	}
	return row
}

// checkboxGroup 栈：CheckboxGroup 构建期间收集组内复选框的状态指针，
// 主复选框据此显示全选 / 半选，并一次性切换全部子项。
var checkboxGroup struct {
	mu    sync.Mutex
	items [][]*bool
}

// CheckboxGroup 复选组：一个主复选框控制下方一组复选框（antd Checkbox.Group
// 配「全选」的惯例）。主框为自绘三态复选框，子项用 Checkbox 构建：
//
//	ant.CheckboxGroup(c, "通知方式", func() {
//	    ant.Checkbox(c, &app.mail, "邮件")
//	    ant.Checkbox(c, &app.sms, "短信")
//	})
//
// 共享选项中 Disabled / OnChange（主框切换时）/ AriaLabel 生效，其余不生效。
func CheckboxGroup(c *ui.Context, label string, fn func(), opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := c.Theme()
	wrap := ui.Column(c).FillWidth().Gap(t.Space(1)).Padding(t.Space(1), 0, 0, 0)
	// 子项状态指针跨帧稳定：上一帧登记的指针与本帧相同，主框按其绘制，
	// 子项紧随其后构建并刷新登记（首帧主框可能晚一帧更新，settle 后一致）。
	stored := ui.Local(wrap, "ant.checkboxgroup.items", func() []*bool { return nil })
	motionReady := ui.Local(wrap, "ant.checkboxgroup.motionReady", func() bool { return false })
	items := *stored
	*stored = nil
	checkboxGroup.mu.Lock()
	checkboxGroup.items = append(checkboxGroup.items, (*stored)[:0])
	slot := len(checkboxGroup.items) - 1
	checkboxGroup.mu.Unlock()
	// defer 弹栈：子项构建闭包 panic 时组栈不残留（与 Form 的 formLayouts 同一契约）。
	defer func() {
		checkboxGroup.mu.Lock()
		*stored = checkboxGroup.items[slot]
		checkboxGroup.items = checkboxGroup.items[:slot]
		checkboxGroup.mu.Unlock()
	}()
	wrap.Children(func() {
		// 主框：由子项状态推导 全选 / 半选 / 未选；点击时整组切换。
		state := ui.CheckOff
		on, total := 0, 0
		for _, p := range items {
			if p != nil {
				total++
				if *p {
					on++
				}
			}
		}
		switch {
		case total > 0 && on == total:
			state = ui.CheckOn
		case on > 0:
			state = ui.CheckMixed
		}
		animate := *motionReady
		if len(items) > 0 {
			// 首帧 items 为空（子项还没构建）→ 主框先按未选画；第二帧拿到子项状态
			// 是“同步”不是用户切换，必须立即落位，不能像状态切换那样补间。
			*motionReady = true
		}
		all := ui.CheckboxStateBase(c, &state).Gap(t.Space(2)).AlignItems(ui.Center)
		all.Cursor(choiceCursor(cfg))
		if cfg.label != "" {
			all.Label(cfg.label)
		}
		all.Children(func() {
			checkboxFace(c, t, cfg, state == ui.CheckOn, state == ui.CheckMixed, all.Hovered(), animate)
			ui.Text(c, label).TextColor(checkboxLabelColor(t, cfg)).FontSize(t.FontSize)
		})
		if cfg.disabled {
			// 关闭自动淡出（理由同 Checkbox：禁用配色已显式绘制）。
			all.Disabled(true).DimDisabled(false)
		}
		if all.Changed() {
			set := state == ui.CheckOn
			for _, p := range items {
				if p != nil {
					*p = set
				}
			}
			if cfg.onChg != nil {
				cfg.onChg()
			}
		}
		// 子项列：Checkbox 会把状态指针登记到栈顶；组禁用时子项一并禁用。
		ui.Column(c).Padding(0, 0, 0, t.Space(4)).Gap(t.Space(1)).Children(func() {
			if cfg.disabled {
				checkboxGroupDisabled.Add(1)
				defer func() { checkboxGroupDisabled.Add(-1) }()
			}
			fn()
		})
	})
	return wrap
}

// checkboxGroupDisabled 当前是否正在构建一个禁用的 CheckboxGroup 的子项
// （构建期同步计数，子项 Checkbox 据此自动禁用）。用原子计数而非裸 int，
// 与其余构建期全局状态「同一类语义一律带并发防护」的公约一致（见
// form.go formLayouts 的注释）。
var checkboxGroupDisabled atomic.Int32

// checkboxGroupRegister 把一个子复选框的状态指针登记到当前组。
func checkboxGroupRegister(p *bool) {
	checkboxGroup.mu.Lock()
	defer checkboxGroup.mu.Unlock()
	if n := len(checkboxGroup.items); n > 0 {
		checkboxGroup.items[n-1] = append(checkboxGroup.items[n-1], p)
	}
}

// RadioGroup 单选组（antd Radio.Group）：泛型对齐 antd 的受控值，组内的 Radio 共用同一个 *T。
//
//	ant.RadioGroup(c, func() {
//	    ant.Radio(c, &size, "small", "小")
//	    ant.Radio(c, &size, "large", "大")
//	})
func RadioGroup(c *ui.Context, fn func()) ui.Element {
	return ui.RadioGroup(c, fn)
}

// Radio 单选项（antd Radio）。自绘 16px 圆环与内点：MyGo 原语的「禁用自动
// 变淡」会把选中内点一起洗掉，「禁用选中」与「禁用未选」看起来完全相同；
// 这里在禁用态关闭自动变淡，显式给出 antd 的禁用色（灰环 + 灰点 +
// 禁用色文字），可交互性仍由 Disabled 保证。
//
// 共享选项中 Disabled / OnChange / AriaLabel 生效，其余不生效（同 Checkbox）。
//
//	ant.Radio(c, &size, "small", "小")
func Radio[T comparable](c *ui.Context, selected *T, value T, label string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := c.Theme()

	on := *selected == value
	row := ui.RadioBase(c, selected, value).Gap(t.Space(2)).AlignItems(ui.Center)
	row.Cursor(choiceCursor(cfg))
	if cfg.label != "" {
		row.Label(cfg.label)
	}
	row.Children(func() {
		dot := ui.Box(c).Size(t.Space(4), t.Space(4)).Radius(t.Space(2)).Shrink(0).Center()
		inner := white
		if cfg.disabled {
			inner = internal.TextDisabled(t)
		}
		switch {
		case cfg.disabled && on:
			// antd：禁用态（无论是否选中）圆内底都是 colorBgContainerDisabled、描边
			// colorBorder，选中时内点为 colorTextDisabled（此前禁用选中误用白底，
			// 与紧邻的禁用未选中底色不一致）。
			dot.Background(internal.FillDisabled(t)).Border(1, t.Border)
		case cfg.disabled:
			dot.Background(internal.FillDisabled(t)).Border(1, t.Border)
		case on:
			bg := t.Accent
			if row.Hovered() {
				bg = HoverColor(t, t.Accent)
			}
			dot.Background(bg).Border(1, bg)
		default:
			dot.Background(t.Surface).Border(1, t.Border)
			if row.Hovered() {
				dot.Border(1, t.Accent)
			}
		}
		// antd radio/style/index.js:143-158：外环 transition: all 200ms（CSS ease）。
		radioMotion := internal.MotionRadioRing()
		dot.Transition(ui.ElementTransition{
			Duration: radioMotion.Duration,
			Ease:     radioMotion.Ease,
			Colors:   true,
			Shadows:  true,
		})
		dot.Children(func() {
			// antd Radio 内点：300ms EaseInOutCirc，scale(0)→1 + opacity 0→1
			// （radio/style/index.js:161-174,195-201）。v0.11.1 的 Pose/Motion
			// 把 Scale 0 当作默认 1，用 0.01 近似 antd 的 scale(0)；Pose.Fade
			// 0=不透明、1=透明，常驻子节点以便状态切换时从当前 pose 补间。
			mark := ui.Box(c).Size(t.Space(1.5), t.Space(1.5)).Radius(t.Space(0.75)).Background(inner)
			dotMotion := internal.MotionRadioDot()
			if on {
				mark.AnimatePose(ui.Pose{Scale: 1}, dotMotion)
			} else {
				mark.AnimatePose(ui.Pose{Scale: 0.01, Fade: 1}, dotMotion)
			}
		})
		ui.Text(c, label).TextColor(checkboxLabelColor(t, cfg)).FontSize(t.FontSize)
	})
	if cfg.disabled {
		row.Disabled(true)
		// MyGo 的禁用默认把整体按 50% 变淡；这里已显式给出 antd 禁用配色，
		// 再叠一次变淡会让「禁用选中」的圆环/内点与「禁用未选」糊成一样浅，
		// 所以关掉自动变淡（只影响这一个单选项）。
		row.DimDisabled(false)
	}
	if cfg.onChg != nil && row.Changed() {
		cfg.onChg()
	}
	return row
}
