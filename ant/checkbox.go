package ant

import (
	"time"

	"sync"
	"sync/atomic"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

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
	if checkboxGroupDisabled.Load() > 0 {
		// antd Checkbox.Group disabled：整组生效，子项无需再传 Disabled。
		cfg.disabled = true
	}
	t := ui.Untrack(c.Theme)

	// 自绘方块 + 文字（间距 8px）；CheckboxBase 负责点击 / 空格切换与 OnChange。
	// 位于 CheckboxGroup 内时把状态信号登记给组，供主框推导全选 / 半选。
	checkboxGroupRegister(checked)
	row := ui.CheckboxBase(checked).Style(s.Gap(t.Space(2)), s.Align(s.Center))
	row.Group() // 供方块用 GroupHover 跟随整行悬停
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
	pop := []s.Attr{
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseOutBack}, Pose: true, Opacity: true}),
		s.Enter(s.Pose(s.Transform{Scale: 0.3}), s.Opacity(0)),
		s.Exit(s.Pose(s.Transform{Scale: 0.3}), s.Opacity(0)),
	}
	box := ui.Box().Style(
		s.Width(t.Space(4)), s.Height(t.Space(4)), s.Radius(internal.ControlRadius(t, Small)),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		ui.Animate(&ui.Transition{Animation: internal.MotionMid(), Colors: true}),
		s.Dynamic(func() s.Attr {
			switch {
			case cfg.disabled:
				return s.Of(s.Background(internal.FillDisabled(t)), s.BorderWidth(1), s.BorderColor(t.Border))
			case state() == ui.CheckOn:
				bg := t.Accent
				hover := HoverColor(t, t.Accent)
				return s.Of(
					s.Background(bg), s.BorderWidth(1), s.BorderColor(bg),
					s.Hover(s.Background(hover), s.BorderColor(hover)),
					s.GroupHover(s.Background(hover), s.BorderColor(hover)),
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
				ui.Box().Style(append(pop, s.Width(t.Space(2)), s.Height(t.Space(2)), s.Background(dot))...)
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
	row := ui.CheckboxStateBase(state).Style(s.Gap(t.Space(2)), s.Align(s.Center))
	row.Group()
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
	if cfg.onChg != nil {
		row.OnChange(cfg.onChg)
	}
	return row
}

// checkboxGroup 栈：CheckboxGroup 构建期间收集组内复选框的状态信号，
// 主复选框据此显示全选 / 半选，并一次性切换全部子项。
var checkboxGroup struct {
	mu    sync.Mutex
	items [][]*ui.Signal[bool]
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
func CheckboxGroup(label string, fn func(), opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)
	wrap := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(1), 0, 0, 0))

	// 构建期登记栈：fn() 里的子 Checkbox 把各自的 *ui.Signal[bool] 登记到栈顶。
	checkboxGroup.mu.Lock()
	checkboxGroup.items = append(checkboxGroup.items, nil)
	slot := len(checkboxGroup.items) - 1
	checkboxGroup.mu.Unlock()
	// defer 弹栈：子项构建闭包 panic 时组栈不残留（与 Form 的 formLayouts 同一契约）。
	defer func() {
		checkboxGroup.mu.Lock()
		checkboxGroup.items = checkboxGroup.items[:slot]
		checkboxGroup.mu.Unlock()
	}()

	wrap.Children(func() {
		// 主框先建（位于子项列上方），等子项收集完毕后再绑定状态与交互。
		all := ui.ButtonBase().Role(ui.RoleCheckBox)
		// 子项列：Checkbox 会把状态信号登记到栈顶；组禁用时子项一并禁用。
		childCol := ui.Column().Style(s.Padding(0, 0, 0, t.Space(4)), s.Gap(t.Space(1)))
		childCol.Children(func() {
			if cfg.disabled {
				checkboxGroupDisabled.Add(1)
				defer func() { checkboxGroupDisabled.Add(-1) }()
			}
			fn()
		})
		checkboxGroup.mu.Lock()
		items := append([]*ui.Signal[bool](nil), checkboxGroup.items[slot]...)
		checkboxGroup.mu.Unlock()

		// 聚合状态：读取全部子项信号，任一变化即重算；全选 / 半选 / 未选。
		agg := ui.NewMemo(func() ui.CheckState {
			state := ui.CheckOff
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
				state = ui.CheckOn
			case on > 0:
				state = ui.CheckMixed
			}
			return state
		})
		all.Style(s.Gap(t.Space(2)), s.Align(s.Center), s.Justify(s.Start))
		all.Group()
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
		// 主框点击：未全选则全选，否则全部取消；随后回调组 OnChange。
		all.OnClick(func() {
			if cfg.disabled {
				return
			}
			set := agg.Peek() != ui.CheckOn
			changed := false
			for _, p := range items {
				if p != nil && p.Peek() != set {
					p.Set(set)
					changed = true
				}
			}
			if changed && cfg.onChg != nil {
				cfg.onChg()
			}
		})
	})
	return wrap
}

// checkboxGroupDisabled 当前是否正在构建一个禁用的 CheckboxGroup 的子项
// （构建期同步计数，子项 Checkbox 据此自动禁用）。用原子计数而非裸 int，
// 与其余构建期全局状态「同一类语义一律带并发防护」的公约一致（见
// form.go formLayouts 的注释）。
var checkboxGroupDisabled atomic.Int32

// checkboxGroupRegister 把一个子复选框的状态信号登记到当前组。
func checkboxGroupRegister(p *ui.Signal[bool]) {
	checkboxGroup.mu.Lock()
	defer checkboxGroup.mu.Unlock()
	if n := len(checkboxGroup.items); n > 0 {
		checkboxGroup.items[n-1] = append(checkboxGroup.items[n-1], p)
	}
}

// RadioGroup 单选组（antd Radio.Group）：泛型对齐 antd 的受控值，组内的 Radio 共用同一个 *ui.Signal[T]。
//
//	ant.RadioGroup(func() {
//	    ant.Radio(size, "small", "小")
//	    ant.Radio(size, "large", "大")
//	})
func RadioGroup(fn func()) ui.Element {
	return ui.RadioGroup(fn)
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

	row := ui.RadioBase(selected, value).Style(s.Gap(t.Space(2)), s.Align(s.Center))
	row.Group()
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
			ui.Animate(&ui.Transition{Animation: internal.MotionMid(), Colors: true, Shadow: true}),
			s.Dynamic(func() s.Attr {
				switch {
				case cfg.disabled:
					return s.Of(s.Background(internal.FillDisabled(t)), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
				case selected.Get() == value:
					hover := HoverColor(t, s.Palette.Accent)
					return s.Of(
						s.Background(s.Palette.Accent), s.BorderWidth(1), s.BorderColor(s.Palette.Accent),
						s.Hover(s.Background(hover), s.BorderColor(hover)),
						s.GroupHover(s.Background(hover), s.BorderColor(hover)),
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
						ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseOutBack}, Pose: true, Opacity: true}),
						s.Enter(s.Pose(s.Transform{Scale: 0.1}), s.Opacity(0)),
						s.Exit(s.Pose(s.Transform{Scale: 0.1}), s.Opacity(0)),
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
	if cfg.onChg != nil {
		row.OnChange(cfg.onChg)
	}
	return row
}
