package ant

import (
	"slices"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// radioRingColorMotion 对齐 antd 6.7.2 radio/style/index.js:143-158：
// `.ant-radio` 外环本体的 transition: all 200ms 未写 timing-function → CSS
// 默认 ease；内点另有 300ms EaseInOutCirc（见下方 Radio 内点 Transition）。
var radioRingColorMotion = ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}

// Checkbox 复选框（antd Checkbox）。16px 方块、圆角 4，选中为主色实底 + 白勾，
// 悬停时未选中描边变主色、选中底色取 hover 阶；禁用为浅灰底 + 灰描边 + 25% 勾：
//
//	agree := ui.NewSignal(false)
//	ant.Checkbox(agree, "同意协议", ant.OnChange(app.validate))
//
// 共享选项中 Disabled / OnChange / AriaLabel 生效（默认文字即朗读名，AriaLabel
// 用于覆盖它，如图标复选框）；Checkbox 无尺寸档，Size / Loading / Placeholder /
// AllowClear / Invalid / OnClick 不生效。CheckboxState / CheckboxGroup / Radio 同此。
// 状态绑定为 MyGo 1.0 信号：勾选状态存于 *ui.Signal[bool]，OnChange 只在用户切换
// 时触发（程序写信号用 ui.Watch / ui.Effect 跟随）。
func Checkbox(checked *ui.Signal[bool], label string, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)
	if label != "" {
		markSelfNamedControl()
	}
	if g := checkboxGroupFor(t); g != nil && g.disabled {
		// antd Checkbox.Group disabled：整组生效，子项无需再传 Disabled。
		cfg.disabled = true
	}

	// 自绘方块 + 文字（间距 8px）；CheckboxBase 负责点击 / 空格切换与 OnChange。
	// 位于 CheckboxGroup 内时把状态信号登记给组，供主框推导全选 / 半选。
	checkboxGroupRegister(t, checked)
	row := ui.CheckboxBase(checked).Style(s.Gap(t.Space(2)), s.Align(s.Center))
	row.Group() // 供方块用 GroupHover 跟随整行悬停
	faceSize, faceRadius := t.Space(4), internal.ControlRadius(t, Small)
	var wave *clickWave
	var hover *ui.Signal[bool]
	if !cfg.disabled {
		// antd Checkbox.js 把 TARGET_CLS 加在 16px 图标本体，component=Checkbox
		// 走 wave-quick（300ms EaseInOutCSS）；WaveEffect 只给勾选后的状态，
		// 取消勾选不播（input.checked 为 false）。
		hover = ui.NewSignal(false)
		wave = newClickWave(row, clickWaveConfig{
			quick: true,
			rect: func(r ui.Rect) ui.Rect {
				return ui.Rect{X: r.X, Y: r.Y + (r.H-faceSize)/2, W: faceSize, H: faceSize}
			},
			radius: faceRadius,
			color: func() s.Color {
				if hover.Peek() {
					return HoverColor(t, t.Accent)
				}
				return t.Accent
			},
			fallback: t.Accent,
		})
	}
	focusFaceRing(row, faceSize, faceRadius, wave)
	if cfg.label != "" {
		row.Label(cfg.label)
	}
	row.Children(func() {
		checkboxFace(t, cfg, func() ui.CheckState {
			if checked.Get() {
				return ui.CheckOn
			}
			return ui.CheckOff
		})
		ui.Text(label).Style(s.TextColor(checkboxLabelColor(t, cfg)), s.FontSize(t.FontSize))
	})
	if cfg.disabled {
		// 关闭 MyGo 的 50% 自动淡出：禁用配色已按 antd 显式绘制（灰底 +
		// 25% 勾 + 禁用色文字），再叠一层淡出会把 25% 洗成约 12.5%（与
		// 同文件 Radio 的处理一致）。
		row.Disabled(true).DimDisabled(false)
	}
	if wave != nil {
		row.OnHover(func(in bool) { hover.Set(in) })
		row.OnChange(func() {
			if checked.Peek() {
				wave.start()
			}
		})
	}
	if cfg.onChg != nil {
		row.OnChange(cfg.onChg)
	}
	return row
}

// checkboxLabelColor 复选框 / 单选框文字色：默认 colorText，禁用 colorTextDisabled。
func checkboxLabelColor(t *ui.Theme, cfg *controlConfig) s.Color {
	if cfg.disabled {
		return internal.TextDisabled(t)
	}
	return t.Text
}

// checkboxFace 绘制 16px 复选方块（antd checkbox）：checked 实底 + 白勾；mixed 为
// 白底灰描边 + 8px 主色方块点；未选中白底灰描边，悬停描边主色；禁用浅灰底。
// state 在绑定里读取 (checked / mixed) 信号，方块与图标随状态就地更新。
func checkboxFace(t *ui.Theme, cfg *controlConfig, state func() ui.CheckState) ui.Element {
	// antd Checkbox：勾选图标入场 200ms EaseOutBack + 延迟 100ms，退场 100ms
	// EaseInBack（checkbox/style/index.js:84,137）；半选点走基础过渡 100ms
	// EaseInBack。退场不沿用入场的延迟（ExitDelay 负值 = 不等）。
	pop := []s.Attr{
		ui.Animate(&ui.Transition{
			Animation:    ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseOutBack, Delay: 100 * time.Millisecond},
			ExitDuration: 100 * time.Millisecond,
			ExitEase:     internal.EaseInBack,
			ExitDelay:    -time.Nanosecond,
			Pose:         true,
			Opacity:      true,
		}),
		s.Enter(s.Pose(s.Transform{Scale: 0.3}), s.Opacity(0)),
		s.Exit(s.Pose(s.Transform{Scale: 0.3}), s.Opacity(0)),
	}
	mixedPop := []s.Attr{
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 100 * time.Millisecond, Ease: internal.EaseInBack}, Pose: true, Opacity: true}),
		s.Enter(s.Pose(s.Transform{Scale: 0.3}), s.Opacity(0)),
		s.Exit(s.Pose(s.Transform{Scale: 0.3}), s.Opacity(0)),
	}
	box := ui.Box().Style(
		s.Width(t.Space(4)), s.Height(t.Space(4)), s.Radius(internal.ControlRadius(t, Small)),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		// antd Checkbox 方块：all 300ms（默认 CSS ease，checkbox/style/index.js:66）。
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true}),
		s.Dynamic(func() s.Attr {
			switch {
			case cfg.disabled:
				return s.Of(s.Background(internal.FillDisabled(t)), s.BorderWidth(1), s.BorderColor(t.Border))
			case state() == ui.CheckOn:
				bg := t.Accent
				hover := HoverColor(t, t.Accent)
				return s.Of(
					s.Background(bg), s.BorderWidth(1), s.BorderColor(bg),
					// antd checkbox/style/index.js:121-124,142-145：选中项 hover
					// colorPrimaryHover + borderColor transparent（边框仍 1px）。
					s.Hover(s.Background(hover), s.BorderColor(s.Transparent)),
					s.GroupHover(s.Background(hover), s.BorderColor(s.Transparent)),
				)
			default: // 未选中或半选：白底灰描边，悬停描边主色
				return s.Of(
					s.Background(t.Surface), s.BorderWidth(1), s.BorderColor(t.Border),
					s.Hover(s.BorderColor(t.Accent)),
					s.GroupHover(s.BorderColor(t.Accent)),
				)
			}
		}),
	)
	box.Children(func() {
		ui.Dynamic(func() {
			switch state() {
			case ui.CheckOn:
				fg := white
				if cfg.disabled {
					fg = internal.TextDisabled(t)
				}
				Icon(Check, IconSizeDIP(t.Space(2.5)), IconColor(fg)).Style(pop...)
			case ui.CheckMixed:
				// antd 6 indeterminate：底色 colorBgContainer、描边 colorBorder（悬停才变主色，
				// 已由上方状态样式处理），中央 8×8 主色方块（::after scale(1)，无圆角）。
				dot := t.Accent
				if cfg.disabled {
					dot = internal.TextDisabled(t)
				}
				ui.Box().Style(append(mixedPop, s.Width(t.Space(2)), s.Height(t.Space(2)), s.Background(dot))...)
			}
		})
	})
	return box
}

// CheckboxState 三态复选框（antd Checkbox indeterminate：全选 / 半选 / 未选），
// 典型场景是「全选」框：
//
//	all := ui.NewSignal(ui.CheckOff)
//	ant.CheckboxState(all, "全选")
//
// 共享选项中 Disabled / OnChange / AriaLabel 生效，其余不生效（同 Checkbox）。
// 状态绑定为 *ui.Signal[ui.CheckState]（CheckOff / CheckOn / CheckMixed）。
func CheckboxState(state *ui.Signal[ui.CheckState], label string, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)
	if label != "" {
		markSelfNamedControl()
	}
	row := ui.CheckboxStateBase(state).Style(s.Gap(t.Space(2)), s.Align(s.Center))
	row.Group()
	faceSize, faceRadius := t.Space(4), internal.ControlRadius(t, Small)
	var wave *clickWave
	var hover *ui.Signal[bool]
	if !cfg.disabled {
		hover = ui.NewSignal(false)
		wave = newClickWave(row, clickWaveConfig{
			quick: true,
			rect: func(r ui.Rect) ui.Rect {
				return ui.Rect{X: r.X, Y: r.Y + (r.H-faceSize)/2, W: faceSize, H: faceSize}
			},
			radius: faceRadius,
			color: func() s.Color {
				if hover.Peek() {
					return HoverColor(t, t.Accent)
				}
				return t.Accent
			},
			fallback: t.Accent,
		})
	}
	focusFaceRing(row, faceSize, faceRadius, wave)
	if cfg.label != "" {
		row.Label(cfg.label)
	}
	row.Children(func() {
		checkboxFace(t, cfg, func() ui.CheckState { return state.Get() })
		ui.Text(label).Style(s.TextColor(checkboxLabelColor(t, cfg)), s.FontSize(t.FontSize))
	})
	if cfg.disabled {
		// 关闭自动淡出（理由同 Checkbox：禁用配色已显式绘制）。
		row.Disabled(true).DimDisabled(false)
	}
	if wave != nil {
		row.OnHover(func(in bool) { hover.Set(in) })
		row.OnChange(func() {
			if state.Peek() == ui.CheckOn {
				wave.start()
			}
		})
	}
	if cfg.onChg != nil {
		row.OnChange(cfg.onChg)
	}
	return row
}

// checkboxGroupState 是一个 CheckboxGroup 的登记状态：组内「显示中」的子复选框
// 信号、组禁用标记，以及一个用于在小项增删时唤醒聚合 memo 的版本信号。
// 状态对象随 CheckboxGroup 的局部主题作用域传下去，延迟重建（ui.Show /
// ui.Dynamic）的子项也能登记进来并参与全选 / 半选。
//
// 登记以 checkboxGroupEntry 实体为单位而不是信号指针：ui.Dynamic 重建分支时
// 新分支先登记同一个信号、旧分支随后注销，按信号注销会把新旧两条一起删掉，
// 重建后可见的子项就掉出了组（主框全选不再作用于它）。
type checkboxGroupEntry struct {
	p *ui.Signal[bool]
}

type checkboxGroupState struct {
	mu       sync.Mutex
	items    []*checkboxGroupEntry
	disabled bool
	seq      int
	version  *ui.Signal[int]
}

func (g *checkboxGroupState) snapshot() []*ui.Signal[bool] {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := make([]*ui.Signal[bool], 0, len(g.items))
	for _, e := range g.items {
		if e != nil && e.p != nil {
			out = append(out, e.p)
		}
	}
	return out
}

func (g *checkboxGroupState) touch() {
	g.mu.Lock()
	g.seq++
	n := g.seq
	g.mu.Unlock()
	g.version.Set(n)
}

// CheckboxGroup 复选组：一个主复选框控制下方一组复选框（antd Checkbox.Group
// 配「全选」的惯例）。主框为自绘三态复选框，子项用 Checkbox 构建：
//
//	ant.CheckboxGroup("通知方式", func() {
//	    ant.Checkbox(app.mail, "邮件")
//	    ant.Checkbox(app.sms, "短信")
//	})
//
// 共享选项中 Disabled / OnChange（主框切换时）/ AriaLabel 生效，其余不生效。
// 主框状态由子项信号实时推导（全选 / 半选 / 未选），无需调用方再维护聚合值。
// 组的作用域（子项登记与 Disabled）会跨 ant.Sub 以及 ui.Show / ui.Dynamic
// 延迟构建的子树继承。直接用 ui.Themed 换主题（不经 ant.Sub）会切断这份
// 主题作用域：同步子项仍由内部栈兜底，但之后延迟重建的子项不再登记 /
// 不继承 Disabled。需要局部主题时请用 ant.Sub。
func CheckboxGroup(label string, fn func(), opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)
	if label != "" {
		markSelfNamedControl()
	}
	state := &checkboxGroupState{version: ui.NewSignal(0).OwnedWrite(), disabled: cfg.disabled}
	scope := childScopeTheme(t, func(sc *buildScope) { sc.group = state })
	// 同步构建后备栈：裸 ui.Themed 换主题会切断标记主题的作用域（无法登记），
	// 但同步构建的子孙仍需登记 / 继承禁用。旧全局栈保留为后备；延迟重建时栈
	// 已空，按作用域走。
	checkboxGroupPush(state)
	defer checkboxGroupPop()
	wrap := scopeThemed(scope).Style(
		s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(1), 0, 0, 0),
		s.Background(s.Transparent),
	)

	wrap.Children(func() {
		// 主框先建（位于子项列上方），等子项收集完毕后再绑定状态与交互。
		all := ui.ButtonBase().Role(ui.RoleCheckBox)
		// 子项列：各 Checkbox 把状态信号登记到本组的构建作用域；组禁用时子项一并禁用。
		childCol := ui.Column().Style(s.Padding(0, 0, 0, t.Space(4)), s.Gap(t.Space(1)))
		childCol.Children(fn)

		// 聚合状态：读版本信号让后登记 / 移除的子项也能触发重算，再读快照里
		// 每个信号的值。
		agg := ui.NewMemo(func() ui.CheckState {
			state.version.Get()
			items := state.snapshot()
			st := ui.CheckOff
			on, total := 0, 0
			for _, p := range items {
				if p != nil {
					total++
					if p.Get() {
						on++
					}
				}
			}
			switch {
			case total > 0 && on == total:
				st = ui.CheckOn
			case on > 0:
				st = ui.CheckMixed
			}
			return st
		})
		all.Style(s.Gap(t.Space(2)), s.Align(s.Center), s.Justify(s.Start))
		all.Group()
		faceSize, faceRadius := t.Space(4), internal.ControlRadius(t, Small)
		var wave *clickWave
		var hover *ui.Signal[bool]
		if !cfg.disabled {
			hover = ui.NewSignal(false)
			wave = newClickWave(all, clickWaveConfig{
				quick: true,
				rect: func(r ui.Rect) ui.Rect {
					return ui.Rect{X: r.X, Y: r.Y + (r.H-faceSize)/2, W: faceSize, H: faceSize}
				},
				radius: faceRadius,
				color: func() s.Color {
					if hover.Peek() {
						return HoverColor(t, t.Accent)
					}
					return t.Accent
				},
				fallback: t.Accent,
			})
		}
		focusFaceRing(all, faceSize, faceRadius, wave)
		if cfg.label != "" {
			all.Label(cfg.label)
		}
		all.Checked(func() bool { return agg.Get() == ui.CheckOn }).
			AccessMixed(func() bool { return agg.Get() == ui.CheckMixed })
		all.Children(func() {
			checkboxFace(t, cfg, func() ui.CheckState { return agg.Get() })
			ui.Text(label).Style(s.TextColor(checkboxLabelColor(t, cfg)), s.FontSize(t.FontSize))
		})
		if cfg.disabled {
			// 关闭自动淡出（理由同 Checkbox：禁用配色已显式绘制）。
			all.Disabled(true).DimDisabled(false)
		}
		if wave != nil {
			all.OnHover(func(in bool) { hover.Set(in) })
		}
		// 主框点击：未全选则全选，否则全部取消；随后回调组 OnChange。
		all.OnClick(func() {
			if cfg.disabled {
				return
			}
			set := agg.Peek() != ui.CheckOn
			changed := false
			for _, p := range state.snapshot() {
				if p != nil && p.Peek() != set {
					p.Set(set)
					changed = true
				}
			}
			if changed && set && wave != nil {
				wave.start()
			}
			if changed && cfg.onChg != nil {
				cfg.onChg()
			}
		})
	})
	return wrap
}

// checkboxGroupSync 是同步构建 CheckboxGroup 子项时的后备栈（见 CheckboxGroup）。
var checkboxGroupSync struct {
	mu     sync.Mutex
	states []*checkboxGroupState
}

func checkboxGroupPush(g *checkboxGroupState) {
	checkboxGroupSync.mu.Lock()
	checkboxGroupSync.states = append(checkboxGroupSync.states, g)
	checkboxGroupSync.mu.Unlock()
}

func checkboxGroupPop() {
	checkboxGroupSync.mu.Lock()
	n := len(checkboxGroupSync.states)
	if n > 0 {
		checkboxGroupSync.states = checkboxGroupSync.states[:n-1]
	}
	checkboxGroupSync.mu.Unlock()
}

// checkboxGroupFor 先按作用域找所在组，找不到再退回同步构建栈（裸 ui.Themed
// 的同步子项）。两者都没有时不在组内。
func checkboxGroupFor(t *ui.Theme) *checkboxGroupState {
	if sc := buildScopeOf(t); sc != nil && sc.group != nil {
		return sc.group
	}
	checkboxGroupSync.mu.Lock()
	defer checkboxGroupSync.mu.Unlock()
	if n := len(checkboxGroupSync.states); n > 0 {
		return checkboxGroupSync.states[n-1]
	}
	return nil
}

// checkboxGroupRegister 把一个子复选框的状态信号登记到所在组；子项被移除时
// 由 OnCleanup 注销并唤醒聚合。优先随作用域走（延迟重建），同步构建时再退回
// checkboxGroupSync。注销按登记实体删除（见 checkboxGroupEntry）。
func checkboxGroupRegister(t *ui.Theme, p *ui.Signal[bool]) {
	g := checkboxGroupFor(t)
	if g == nil {
		return
	}
	e := &checkboxGroupEntry{p: p}
	g.mu.Lock()
	g.items = append(g.items, e)
	g.mu.Unlock()
	g.touch()
	ui.OnCleanup(func() {
		g.mu.Lock()
		g.items = slices.DeleteFunc(g.items, func(q *checkboxGroupEntry) bool { return q == e })
		g.mu.Unlock()
		g.touch()
	})
}

// RadioGroup 单选组（antd Radio.Group）：泛型对齐 antd 的受控值，组内的 Radio 共用同一个 *ui.Signal[T]。
//
//	ant.RadioGroup(func() {
//	    ant.Radio(size, "small", "小")
//	    ant.Radio(size, "large", "大")
//	})
func RadioGroup(fn func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	// antd Radio.Group 默认是横向 inline 流（radio-wrapper 为 inline-flex、
	// marginInlineEnd 8）；MyGo 的 ui.RadioGroup 默认纵列，这里显式排成一行。
	return ui.RadioGroup(fn).Style(s.Direction(s.Horizontal), s.Gap(t.Space(2)), s.Align(s.Center))
}

// Radio 单选项（antd Radio）。自绘 16px 圆环与内点：MyGo 原语的「禁用自动
// 变淡」会把选中内点一起洗掉，「禁用选中」与「禁用未选」看起来完全相同；
// 这里在禁用态关闭自动变淡，显式给出 antd 的禁用色（灰环 + 灰点 +
// 禁用色文字），可交互性仍由 Disabled 保证。
//
// 共享选项中 Disabled / OnChange / AriaLabel 生效，其余不生效（同 Checkbox）。
// 选中值绑定为 *ui.Signal[T]：选中项由 selected.Get() == value 推导。
//
//	ant.Radio(size, "small", "小")
func Radio[T comparable](selected *ui.Signal[T], value T, label string, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)
	if label != "" {
		markSelfNamedControl()
	}

	row := ui.RadioBase(selected, value).Style(s.Gap(t.Space(2)), s.Align(s.Center))
	row.Group()
	faceSize, faceRadius := t.Space(4), t.Space(2)
	var wave *clickWave
	var hover *ui.Signal[bool]
	if !cfg.disabled {
		// 普通 Radio 的 TARGET_CLS 在 16px 圆环本体；isButtonType 才是整颗
		// Radio.Button 的普通 400ms / 2s wave。此处本体走 wave-quick。
		hover = ui.NewSignal(false)
		wave = newClickWave(row, clickWaveConfig{
			quick: true,
			rect: func(r ui.Rect) ui.Rect {
				return ui.Rect{X: r.X, Y: r.Y + (r.H-faceSize)/2, W: faceSize, H: faceSize}
			},
			radius: faceRadius,
			color: func() s.Color {
				if hover.Peek() {
					return HoverColor(t, t.Accent)
				}
				return t.Accent
			},
			fallback: t.Accent,
		})
	}
	focusFaceRing(row, faceSize, faceRadius, wave)
	if cfg.label != "" {
		row.Label(cfg.label)
	}
	row.Children(func() {
		inner := white
		if cfg.disabled {
			// antd：禁用态（无论是否选中）圆内底都是 colorBgContainerDisabled、描边
			// colorBorder，选中时内点为 colorTextDisabled。
			inner = internal.TextDisabled(t)
		}
		dot := ui.Box().Style(
			s.Width(t.Space(4)), s.Height(t.Space(4)), s.Radius(t.Space(2)), s.NoShrink(true),
			s.Align(s.Center), s.Justify(s.Center),
			ui.Animate(&ui.Transition{Animation: radioRingColorMotion, Colors: true, Shadow: true}),
			s.Dynamic(func() s.Attr {
				switch {
				case cfg.disabled:
					return s.Of(s.Background(internal.FillDisabled(t)), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
				case selected.Get() == value:
					hover := HoverColor(t, t.Accent)
					return s.Of(
						s.Background(s.Palette.Accent), s.BorderWidth(1), s.BorderColor(s.Palette.Accent),
						// antd radio/style/index.js:191-193：选中项 hover 背景
						// colorPrimaryHover 且 borderColor transparent（不是 hover
						// border 色）。未选中项 hover 仍是 border→colorPrimary。
						s.Hover(s.Background(hover), s.BorderColor(s.Transparent)),
						s.GroupHover(s.Background(hover), s.BorderColor(s.Transparent)),
					)
				default:
					return s.Of(
						s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
						s.Hover(s.BorderColor(s.Palette.Accent)),
						s.GroupHover(s.BorderColor(s.Palette.Accent)),
					)
				}
			}),
		)
		dot.Children(func() {
			ui.Dynamic(func() {
				if selected.Get() == value {
					ui.Box().Style(
						s.Width(t.Space(1.5)), s.Height(t.Space(1.5)), s.Radius(t.Space(0.75)),
						s.Background(inner),
						// antd Radio 内点：300ms EaseInOutCirc，scale(0)→1 + opacity 0→1
						// （radio/style/index.js:161-174,195-201）；圆环另走 200ms CSS ease。
						ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseInOutCirc}, Pose: true, Opacity: true}),
						s.Enter(s.Pose(s.Transform{Scale: 0}), s.Opacity(0)),
						s.Exit(s.Pose(s.Transform{Scale: 0}), s.Opacity(0)),
					)
				}
			})
		})
		ui.Text(label).Style(s.TextColor(checkboxLabelColor(t, cfg)), s.FontSize(t.FontSize))
	})
	if cfg.disabled {
		row.Disabled(true)
		// MyGo 的禁用默认把整体按 50% 变淡；这里已显式给出 antd 禁用配色，
		// 再叠一次变淡会让「禁用选中」的圆环/内点与「禁用未选」糊成一样浅，
		// 所以关掉自动变淡（只影响这一个单选项）。
		row.DimDisabled(false)
	}
	if wave != nil {
		// 点已选中的 radio 也触发 click/Wave（antd 未按选中态过滤）；指针
		// 释放且仍在本行内才播，拖出取消与 Secondary click 不播。键盘 Space /
		// Enter 走下面的 OnChange。
		row.OnHover(func(in bool) { hover.Set(in) })
		wave.watchPointer()
		row.OnChange(wave.start)
	}
	if cfg.onChg != nil {
		row.OnChange(cfg.onChg)
	}
	return row
}

// focusFaceRing 把键盘焦点环收窄到 16px 控件本体（复选框方块 / 单选圆环）：
// antd 的 `&:has(input:focus-visible)` 画在 .ant-checkbox / .ant-radio 本体上，
// 不是含标签的整行。MyGo 默认焦点环跟着可聚焦 row 走，会圈住整行（Radio 在
// 纵向列里甚至是整列宽）；这里关掉 row 自己的环，在 row 上 DrawOver，按
// FocusVisible 用 Painter.FocusRing 只圈本体（3px colorPrimaryBorder、
// offset 1，圆角随本体）。DrawOver 只能有一个，所以同在本体上的 Wave
// 也由这里合并绘制：removed 时是纯 focus ring，wave 时仍保留键盘焦点。
func focusFaceRing(row ui.Element, size, radius float32, wave *clickWave) {
	row.FocusRing(false)
	row.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if wave != nil {
			wave.paint(p, r)
		}
		if row.FocusVisible() {
			p.FocusRing(ui.Rect{X: r.X, Y: r.Y + (r.H-size)/2, W: size, H: size}, radius)
		}
	})
}
