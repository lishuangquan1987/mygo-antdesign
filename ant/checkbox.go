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
	if cfg.label != "" {
		row.Label(cfg.label)
	}
	row.Children(func() {
		checkboxFace(c, t, cfg, *checked, false, row.Hovered())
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

// checkboxFace 绘制 16px 复选方块（antd checkbox）：checked 实底 + 白勾；mixed 为
// 白底灰描边 + 8px 主色方块点；未选中白底灰描边，悬停描边主色；禁用浅灰底。
func checkboxFace(c *ui.Context, t *ui.Theme, cfg *controlConfig, checked, mixed, hovered bool) ui.Element {
	box := ui.Box(c).Size(t.Space(4), t.Space(4)).
		Radius(internal.ControlRadius(t, Small)).Center().Shrink(0)
	var fg ui.Color
	switch {
	case cfg.disabled:
		box.Background(internal.FillDisabled(t)).Border(1, t.Border)
		fg = internal.TextDisabled(t)
	case checked:
		bg := t.Accent
		if hovered {
			bg = HoverColor(t, t.Accent)
		}
		box.Background(bg).Border(1, bg)
		fg = white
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
		switch {
		case checked:
			Icon(c, Check, IconSizeDIP(t.Space(2.5)), IconColor(fg))
		case mixed:
			// antd 6 indeterminate：底色 colorBgContainer、描边 colorBorder（悬停才变主色，
			// 已由上方 hovered 分支处理），中央 8×8 主色方块（::after scale(1)，无圆角）。
			dot := t.Accent
			if cfg.disabled {
				dot = internal.TextDisabled(t)
			}
			ui.Box(c).Size(t.Space(2), t.Space(2)).Background(dot)
		}
	})
	// antd 6.7.2 checkbox/style/index.js:66：方块 all 300ms（默认 CSS ease）。
	boxTransition := internal.MotionCheckbox()
	box.Transition(ui.ElementTransition{
		Duration: boxTransition.Duration,
		Ease:     boxTransition.Ease,
		Colors:   true,
	})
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
	if cfg.label != "" {
		row.Label(cfg.label)
	}
	row.Children(func() {
		checkboxFace(c, t, cfg, *state == ui.CheckOn, *state == ui.CheckMixed, row.Hovered())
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
		all := ui.CheckboxStateBase(c, &state).Gap(t.Space(2)).AlignItems(ui.Center)
		if cfg.label != "" {
			all.Label(cfg.label)
		}
		all.Children(func() {
			checkboxFace(c, t, cfg, state == ui.CheckOn, state == ui.CheckMixed, all.Hovered())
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
	if cfg.label != "" {
		row.Label(cfg.label)
	}
	row.Children(func() {
		dot := ui.Box(c).Size(t.Space(4), t.Space(4)).Radius(t.Space(2)).Shrink(0)
		inner := white
		switch {
		case cfg.disabled && on:
			// antd：禁用态（无论是否选中）圆内底都是 colorBgContainerDisabled、描边
			// colorBorder，选中时内点为 colorTextDisabled（此前禁用选中误用白底，
			// 与紧邻的禁用未选中底色不一致）。
			dot.Background(internal.FillDisabled(t)).Border(1, t.Border)
			inner = internal.TextDisabled(t)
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
		dot.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if on {
				d := t.Space(1.5)
				p.Fill(ui.Rect{X: r.X + (r.W-d)/2, Y: r.Y + (r.H-d)/2, W: d, H: d}, inner, d/2)
			}
		})
		// antd radio/style/index.js:143-158：外环 transition: all 200ms（CSS ease）。
		radioMotion := internal.MotionRadioRing()
		dot.Transition(ui.ElementTransition{
			Duration: radioMotion.Duration,
			Ease:     radioMotion.Ease,
			Colors:   true,
			Shadows:  true,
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
