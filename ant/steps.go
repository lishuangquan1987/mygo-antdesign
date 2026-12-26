package ant

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// stepColorMotion 对齐 antd steps 的 CSS transition：steps 的图标/标题/
// 副标题/内容/rail 是 300ms（未写 timing-function → CSS 默认 ease），
// icon.js 的图标则列 background-color/border/color/inset/transform 300ms。
var stepColorMotion = ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}

// StepStatus 步骤的生命周期状态（antd items[].status：wait / process / finish /
// error），不是语义状态，故不复用 ant.Status。零值 StepAuto 表示由 current 推导。
type StepStatus string

const (
	StepAuto    StepStatus = ""
	StepWait    StepStatus = "wait"
	StepProcess StepStatus = "process"
	StepFinish  StepStatus = "finish"
	StepError   StepStatus = "error"
)

// StepItem 步骤项（antd StepItem）：Title 必填；Content 为详情描述（antd
// description）；SubTitle 为副标题；Icon 为自定义图标（包内图标常量）；Status
// 显式指定状态（默认按 current 推导，优先于 StepsStatus）；Disabled 禁止点击切换。
type StepItem struct {
	Title    string
	Content  string
	SubTitle string
	Icon     string
	Status   StepStatus
	Disabled bool
}

// StepsOption 定制 Steps。
type StepsOption func(*stepsConfig)

type stepsConfig struct {
	vertical   bool
	titleBelow bool       // antd titlePlacement="vertical"：标题放图标下方
	dot        bool       // antd type="dot"
	outlined   bool       // antd variant="outlined"（默认 filled）
	size       SizeKind   // antd size（零值 Middle；Small 为小号）
	curStatus  StepStatus // StepsStatus 为当前步骤显式指定的状态；StepAuto 表示未指定
	percent    float64
	hasPercent bool
	onChange   func(index int)
}

// StepsOnChange 点击某一步时的回调（antd onChange）；设置后步骤可点击切换。
func StepsOnChange(fn func(index int)) StepsOption { return func(c *stepsConfig) { c.onChange = fn } }

// StepsVertical 竖向步骤条（antd orientation="vertical"）。
func StepsVertical() StepsOption { return func(c *stepsConfig) { c.vertical = true } }

// StepsTitleVertical 标题放在图标下方（antd titlePlacement="vertical"；默认在图标右侧）。
func StepsTitleVertical() StepsOption { return func(c *stepsConfig) { c.titleBelow = true } }

// StepsSize 设置尺寸档（antd size）：Small 为小号（图标 24px），默认中档。
// antd Steps 只有 small / medium 两档，Large 为本库扩展（图标 40px）。
func StepsSize(s SizeKind) StepsOption { return func(c *stepsConfig) { c.size = s } }

// StepsDot 点状步骤条（antd type="dot"）：以 8px 圆点代替编号图标，标题放下方。
func StepsDot() StepsOption { return func(c *stepsConfig) { c.dot = true } }

// StepsStatus 设置当前步骤的状态（antd status）：StepError / StepProcess /
// StepFinish / StepWait 都对当前步生效（StepAuto 恢复按 current 推导）。
// 给任意一步（不限于当前步）指定状态，用 StepItem 的 Status 字段
// （如 {Title: "第二步", Status: ant.StepError}），它优先于本选项。
func StepsStatus(st StepStatus) StepsOption { return func(c *stepsConfig) { c.curStatus = st } }

// StepsClickable 允许点击切换步骤但不关心回调（等价于传入空实现的
// StepsOnChange；与 StepsOnChange 同传时以后传入的为准）。
func StepsClickable() StepsOption { return func(c *stepsConfig) { c.onChange = func(int) {} } }

// StepsOutlined 描边变体（antd variant="outlined"）：图标白底描边而非浅底填充。
func StepsOutlined() StepsOption { return func(c *stepsConfig) { c.outlined = true } }

// StepsPercent 当前步骤的进度（antd percent，0–100）：在当前步骤图标外圈
// 显示环形进度（底环 colorSplit、进度主色，取代图标内的进度横条）。
func StepsPercent(p float64) StepsOption {
	return func(c *stepsConfig) { c.percent, c.hasPercent = p, true }
}

// Step 纯标题步骤项的便捷构造（等价 StepItem{Title: title}）。
func Step(title string) StepItem { return StepItem{Title: title} }

// Steps 步骤条（antd Steps）。current 为当前步骤下标的信号（*ui.Signal[int]，
// 由调用方 ui.NewSignal 创建并持有），之前的步骤为完成态。v2 保留模式下，
// 步骤的外观随 current 信号变化由内部 ui.Dynamic 重建整段步骤条（无内部
// 持久状态，等价 v1 的逐帧重算）：
//
//	step := ui.NewSignal(0)
//	ant.Steps(step, []ant.StepItem{ant.Step("填写信息"), ant.Step("确认订单"), ant.Step("支付")})
//	ant.Steps(step, []ant.StepItem{
//	    {Title: "已完成", Content: "这是描述"},
//	    {Title: "进行中", Content: "这是描述", SubTitle: "剩余 00:00:08"},
//	    {Title: "等待中", Content: "这是描述"},
//	}, ant.StepsPercent(60))
//
// 默认标题在图标右侧、详情在标题下方（antd 6 的 titlePlacement="horizontal"）。
// 点击切换需配合 StepsOnChange（或 StepsClickable），信号的新值即时反映到
// 图标 / 连接线 / 标题状态。
func Steps(current *ui.Signal[int], items []StepItem, opts ...StepsOption) ui.Element {
	c := ui.Current()
	cfg := &stepsConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	if cfg.dot {
		// antd：点状步骤条强制标题放下方。
		cfg.titleBelow = true
	}
	// current 收敛到 [0, len(items)]：antd/rc-steps 的 current 是「当前步骤」，
	// current == len(items) 是合法的「全部完成」（所有 i < current 为 finish），
	// 不能夹到 len-1，否则「全部完成」永远显示为最后一步 process。超过 len 的
	// 越界值仍夹到末位下标（保留既有越界钳制语义，见 fix_regressions_test）。
	ui.Watch(current.Get, func(cur, _ int) {
		if len(items) == 0 {
			return
		}
		want := cur
		if want < 0 {
			want = 0
		}
		if want > len(items) {
			want = len(items) - 1
		}
		if want != cur {
			current.Set(want)
		}
	})
	t := ui.Untrack(c.Theme)
	// 宿主保持 v1 的「宽度撑满」；整段步骤条在 ui.Dynamic 中按 current 重建，
	// current 信号变化时状态（图标 / 连接线 / 文字色 / 进度环）整体刷新。
	host := ui.Box().Style(s.Width(s.Fill))
	// current 变化会重建 Dynamic 内的整段步骤；Wave 状态挂在这个稳定 host
	// 上，点击后仍能用点击前图标盒播完 400ms / 2s 的扩散环。
	stepWave := newStableClickWave(host, t.Accent)
	host.Children(func() {
		ui.Dynamic(func() {
			cur := current.Get()
			if cur < 0 {
				cur = 0
			}
			if len(items) > 0 && cur > len(items) {
				cur = len(items) - 1
			}
			if cfg.vertical {
				stepsVertical(t, cur, current, items, cfg, stepWave)
			} else {
				stepsHorizontal(t, cur, current, items, cfg, stepWave)
			}
		})
	})
	return host
}

// stepsStatusOf 推导第 i 步的状态：显式 Status 优先；否则 i < current 为 finish、
// i == current 为 process（或 StepsStatus 指定的状态）、其余为 wait。
func stepsStatusOf(items []StepItem, current int, cfg *stepsConfig, i int) StepStatus {
	if st := items[i].Status; st != StepAuto {
		return st
	}
	switch {
	case i < current:
		return StepFinish
	case i == current:
		if cfg.curStatus != StepAuto {
			return cfg.curStatus
		}
		return StepProcess
	}
	return StepWait
}

// stepsIcon 绘制步骤图标：编号 / 对勾 / 叉 / 自定义图标；filled 变体为浅底 + 彩色
// 字，outlined 为白底 + 彩色描边。
func stepsIcon(t *ui.Theme, it StepItem, st StepStatus, cfg *stepsConfig, index int, active bool, hostWave *stableClickWave) (ui.Element, func(StepStatus)) {
	size := internal.ControlHeight(t, cfg.size)
	if cfg.dot {
		// 点状：8px 圆点（当前 10px），放在 32px 见方的占位里保持行高一致。
		d := t.Space(2)
		color := internal.TextDisabled(t)
		switch st {
		case StepProcess, StepFinish:
			color = t.Accent
			if st == StepProcess {
				d = t.Space(2.5)
			}
		case StepError:
			color = t.Danger
		}
		if it.Disabled {
			color = internal.TextDisabled(t)
		}
		box := ui.Box().Style(s.Width(internal.ControlHeight(t, Middle)), s.Height(internal.ControlHeight(t, Middle)), s.Align(s.Center), s.Justify(s.Center))
		box.Children(func() {
			ui.Box().Style(s.Width(d), s.Height(d), s.Radius(d/2), s.Background(color))
		})
		trigger := func(nextStep StepStatus) {
			if hostWave == nil || !cfg.clickable(it) {
				return
			}
			// current 改变后该步会成为当前步；antd Wave 在更新后的 rAF
			// 读计算样式，所以环色取 nextStep 的状态色（通常变成主色）。
			dd := d
			if nextStep == StepProcess {
				dd = t.Space(2.5)
			}
			b := box.Bounds()
			target := ui.Rect{X: b.X + (b.W-dd)/2, Y: b.Y + (b.H-dd)/2, W: dd, H: dd}
			hostWave.fire(target, stepsWaveColor(t, it, nextStep, cfg), func(ui.Rect) [4]float32 {
				return [4]float32{dd / 2, dd / 2, dd / 2, dd / 2}
			})
		}
		return box, trigger
	}
	icon := ui.Box().Style(s.Width(size), s.Height(size), s.Radius(size/2), s.Align(s.Center), s.Justify(s.Center))
	// 文字 / 图标色与底色按状态 × 变体取（antd steps/style/status.js）。
	var bg, border, fg s.Color
	switch st {
	case StepFinish, StepProcess:
		bg, border, fg = BgColor(t, t.Accent), s.Transparent, t.Accent
		if cfg.outlined {
			bg, border = t.Surface, t.Accent
		}
	case StepError:
		bg, border, fg = BgColor(t, t.Danger), s.Transparent, t.Danger
		if cfg.outlined {
			bg, border = t.Surface, t.Danger
		}
	default:
		// antd filled wait：编号文字 colorTextLabel = colorTextSecondary（0.65）；
		// custom icon 的 wait 色才是 colorTextDisabled（0.25）。之前误用了
		// PlaceholderColor（0.25），等待步骤的编号几乎看不清。
		bg, border, fg = internal.FillTertiary(t), s.Transparent, internal.Ink(t).Alpha(0.65)
		if it.Icon != "" {
			fg = internal.TextDisabled(t)
		}
		if cfg.outlined {
			bg, border, fg = t.Surface, internal.TextDisabled(t), internal.TextDisabled(t)
		}
	}

	if it.Disabled {
		// antd 禁用步骤：图标与文字统一取禁用色（不参与状态高亮）。
		bg, border, fg = internal.FillDisabled(t), s.Transparent, internal.TextDisabled(t)
		if cfg.outlined {
			bg, border = t.Surface, internal.TextDisabled(t)
		}
	}
	icon = icon.Style(s.Background(bg), s.BorderWidth(1), s.BorderColor(border),
		ui.Animate(&ui.Transition{Animation: stepColorMotion, Colors: true}))
	if it.Icon != "" {
		// 自定义图标（antd item-custom）：不加底色与描边，仅按状态着色。
		icon = icon.Style(s.Background(s.Transparent), s.BorderWidth(0))
	}
	// 可点击步骤的图标悬停（antd status.js）：filled 图标底色取 primaryBgHover
	// （出错取 errorBgFilledHover）；outlined 描边取 primaryHover / errorHover。
	// 自定义图标没有底 / 描边，不改底色。
	if cfg.onChange != nil && !it.Disabled && !active && it.Icon == "" {
		if st == StepError {
			if cfg.outlined {
				icon = icon.Style(s.GroupHover(s.BorderColor(HoverColor(t, t.Danger))))
			} else {
				icon = icon.Style(s.GroupHover(s.Background(errorBgFilledHover(t, t.Danger))))
			}
		} else if cfg.outlined {
			icon = icon.Style(s.GroupHover(s.BorderColor(HoverColor(t, t.Accent))))
		} else {
			icon = icon.Style(s.GroupHover(s.Background(BgHoverColor(t, t.Accent))))
		}
	}
	// 无障碍名称与状态一致（Tester 的 HasText 也能据此定位）。
	switch st {
	case StepFinish:
		icon.Label(loc().StepFinish)
	case StepError:
		icon.Label(loc().StepError)
	case StepProcess:
		icon.Label(loc().StepProcess)
	default:
		icon.Label(loc().StepWait)
	}
	icon.Children(func() {
		switch {
		case it.Icon != "":
			Icon(it.Icon, IconSizeDIP(internal.ControlHeight(t, Small)), IconColor(fg)) // antd customIconFontSize = controlHeightSM（24px）
		case st == StepFinish:
			Icon(Check, IconSizeDIP(t.FontSize), IconColor(fg))
		case st == StepError:
			Icon(Close, IconSizeDIP(t.FontSize), IconColor(fg))
		default:
			numAttrs := []s.Attr{s.TextColor(fg), s.FontSize(t.FontSize)}
			if cfg.onChange != nil && !it.Disabled && !active {
				hover := HoverColor(t, t.Accent)
				if st == StepError {
					hover = HoverColor(t, t.Danger)
				}
				numAttrs = append(numAttrs, s.GroupHover(s.TextColor(hover)),
					ui.Animate(&ui.Transition{Animation: stepColorMotion, Colors: true}))
			}
			ui.Textf("%d", index+1).Style(numAttrs...)
		}
		if st == StepProcess && cfg.hasPercent {
			// antd 6 percent：图标外圈的环形进度（底环 colorSplit、进度 colorPrimary），
			// 取代图标内底部的短横。
			pct := float32(cfg.percent / 100)
			if pct < 0 {
				pct = 0
			}
			if pct > 1 {
				pct = 1
			}
			icon.Draw(func(p *ui.Painter, r ui.Rect) {
				cx, cy := r.X+r.W/2, r.Y+r.H/2
				radius := r.W/2 - 1
				p.StrokePath((&ui.Path{}).Circle(cx, cy, radius), 2, internal.SplitColor(t))
				if pct > 0 {
					arc := (&ui.Path{})
					steps := int(pct * 360)
					if steps < 1 {
						steps = 1
					}
					for i := 0; i <= steps; i++ {
						a := -math.Pi/2 + 2*math.Pi*float64(pct)*float64(i)/float64(steps)
						x := cx + radius*float32(math.Cos(a))
						y := cy + radius*float32(math.Sin(a))
						if i == 0 {
							arc.MoveTo(x, y)
						} else {
							arc.LineTo(x, y)
						}
					}
					arc.Cap(ui.RoundCap)
					p.StrokePath(arc, 2, t.Accent)
				}
			})
		}
	})
	trigger := func(nextStep StepStatus) {
		if hostWave == nil || !cfg.clickable(it) {
			return
		}
		hostWave.fire(icon.Bounds(), stepsWaveColor(t, it, nextStep, cfg), func(ui.Rect) [4]float32 {
			return [4]float32{size / 2, size / 2, size / 2, size / 2}
		})
	}
	return icon, trigger
}

// clickable 表达 antd Wave 的 disabled: item.disabled || !onChange。
func (c *stepsConfig) clickable(it StepItem) bool {
	return c.onChange != nil && !it.Disabled
}

// stepsWaveColor 取 antd Steps Wave 的计算色：filled 用 icon 的 color；
// outlined 没有 colorSource，按 border → bg 顺序找有效色。状态、尺寸、
// 描边/底色的规则与 stepsIcon 同一份映射，点击后传 nextStep 的新状态。
func stepsWaveColor(t *ui.Theme, it StepItem, st StepStatus, cfg *stepsConfig) s.Color {
	if cfg.dot {
		c := internal.TextDisabled(t)
		switch st {
		case StepProcess, StepFinish:
			c = t.Accent
		case StepError:
			c = t.Danger
		}
		if it.Disabled {
			c = internal.TextDisabled(t)
		}
		return c
	}
	var bg, border, fg s.Color
	switch st {
	case StepFinish, StepProcess:
		bg, border, fg = BgColor(t, t.Accent), s.Transparent, t.Accent
		if cfg.outlined {
			bg, border = t.Surface, t.Accent
		}
	case StepError:
		bg, border, fg = BgColor(t, t.Danger), s.Transparent, t.Danger
		if cfg.outlined {
			bg, border = t.Surface, t.Danger
		}
	default:
		bg, border, fg = internal.FillTertiary(t), s.Transparent, internal.Ink(t).Alpha(0.65)
		if it.Icon != "" {
			fg = internal.TextDisabled(t)
		}
		if cfg.outlined {
			bg, border, fg = t.Surface, internal.TextDisabled(t), internal.TextDisabled(t)
		}
	}
	if it.Disabled {
		bg, border, fg = internal.FillDisabled(t), s.Transparent, internal.TextDisabled(t)
		if cfg.outlined {
			bg, border = t.Surface, internal.TextDisabled(t)
		}
	}
	if cfg.outlined {
		return targetWaveColor(t, border, bg)
	}
	return fg
}

// stepsRailStatus 第 i 步之后那段连接线的状态：antd 默认按「下一步」的状态
// 着色（railFollowPrevStatus 为 false 时取 nextStatus）——出错步之前的线为
// 红色、之后的线为灰色；按本步状态着色会把红色线放到出错步之后。
func stepsRailStatus(items []StepItem, current int, cfg *stepsConfig, i int) StepStatus {
	if i+1 < len(items) {
		return stepsStatusOf(items, current, cfg, i+1)
	}
	return stepsStatusOf(items, current, cfg, i)
}

// stepsRailColor 是连接线在某状态下的颜色（antd rail）：完成 / 当前主色，等待
// colorTextDisabled，出错 colorError。
func stepsRailColor(t *ui.Theme, st StepStatus) s.Color {
	color := internal.TextDisabled(t)
	switch st {
	case StepFinish, StepProcess:
		// rail-process / rail-finish 都为主色（连接线按「下一步」状态取色，通向当前步
		// 的那段即 process）。
		color = t.Accent
	case StepError:
		color = t.Danger
	}
	return color
}

// stepsRail 连接线（antd rail）：1px（点状 2px）；颜色按该段线「到达的步」的状态
// （stepsRailStatus 取下一步）：通向已完成 / 当前步的线为主色，通向等待步的为
// colorTextDisabled，通向出错步的为 colorError。
func stepsRail(t *ui.Theme, st StepStatus, cfg *stepsConfig, vertical bool) ui.Element {
	color := stepsRailColor(t, st)
	w := internal.LineWidth // antd rail lineWidth 1px，不随密度缩放（Space(0.25) 在紧凑档只有 0.75px，会被舍入成 0 而消失）
	if cfg.dot {
		w = t.Space(0.5)
	}
	if vertical {
		return ui.Box().Style(s.Width(w), s.Grow(1), s.Background(color))
	}
	return ui.Box().Style(s.Height(w), s.Grow(1), s.Background(color))
}

// stepsTextHover 给可点击步骤的标题 / 描述加 antd 的悬停色：antd 的
// `[role='button']:not(-active):hover` 把 title/content 变成 colorPrimaryHover，
// 出错项变成 colorErrorHover。GroupHover 依赖尺寸 wrap 上的 Group（见
// stepsClickable）；不可点击（无 onChange）、禁用、或当前步（active）时没有
// 悬停反馈（当前步的标题/描述/图标保持当前态颜色）。
func stepsTextHover(t *ui.Theme, cfg *stepsConfig, it StepItem, st StepStatus, active bool) []s.Attr {
	if cfg.onChange == nil || it.Disabled || active {
		return nil
	}
	hover := HoverColor(t, t.Accent)
	if st == StepError {
		hover = HoverColor(t, t.Danger)
	}
	return []s.Attr{
		s.GroupHover(s.TextColor(hover)),
		ui.Animate(&ui.Transition{Animation: stepColorMotion, Colors: true}),
	}
}

// stepsTitleColor 标题色：等待 colorTextTertiary、出错 colorError、其余 colorText。
func stepsTitleColor(t *ui.Theme, st StepStatus) s.Color {
	switch st {
	case StepWait:
		return internal.TextTertiary(t)
	case StepError:
		return t.Danger
	}
	return t.Text
}

// stepsTitleColorFor 标题色：禁用项统一 colorTextDisabled，否则按状态取色。
func stepsTitleColorFor(t *ui.Theme, it StepItem, st StepStatus) s.Color {
	if it.Disabled {
		return internal.TextDisabled(t)
	}
	return stepsTitleColor(t, st)
}

// stepsTitle 横向布局的标题（图标右侧）。
func stepsTitle(t *ui.Theme, cfg *stepsConfig, it StepItem, st StepStatus, active bool) {
	attrs := []s.Attr{s.FontSize(internal.ControlFont(t, Large)), s.FontWeight(600), s.LineHeight(1.4), s.TextColor(stepsTitleColorFor(t, it, st)), s.NoShrink(true)}
	attrs = append(attrs, stepsTextHover(t, cfg, it, st, active)...)
	ui.Text(it.Title).Style(attrs...)
}

// stepsContentColor 步骤描述色：错误项 colorError、当前项 colorText，其余 colorTextDescription
// （antd 6.7.2 .ant-steps-item-active / -error .ant-steps-item-content）。
func stepsContentColor(t *ui.Theme, st StepStatus) s.Color {
	switch st {
	case StepError:
		return t.Danger
	case StepProcess:
		return t.Text
	}
	return internal.TextTertiary(t)
}

// stepsContentColorFor 描述色：禁用项统一 colorTextDisabled，否则按状态取色。
func stepsContentColorFor(t *ui.Theme, it StepItem, st StepStatus) s.Color {
	if it.Disabled {
		return internal.TextDisabled(t)
	}
	return stepsContentColor(t, st)
}

// stepsSection 标题 / 副标题 / 详情（titleBelow / 竖向布局共用）。标题 16px
// （antd fontSizeLG）、600 字重；副标题与详情 14px。below 为 true 时居中放在图标下方。
func stepsSection(t *ui.Theme, cfg *stepsConfig, it StepItem, st StepStatus, below bool, active bool) {
	titleAttrs := []s.Attr{s.FontSize(internal.ControlFont(t, Large)), s.FontWeight(600), s.LineHeight(1.4), s.TextColor(stepsTitleColorFor(t, it, st))}
	titleAttrs = append(titleAttrs, stepsTextHover(t, cfg, it, st, active)...)
	title := func() {
		ui.Text(it.Title).Style(titleAttrs...)
	}
	subColor := internal.TextTertiary(t)
	if it.Disabled {
		subColor = internal.TextDisabled(t)
	}
	sub := func() {
		ui.Text(it.SubTitle).Style(s.FontSize(t.FontSize), s.LineHeight(bodyLineHeight), s.TextColor(subColor)) // antd 副标题：colorTextDescription
	}
	content := func(align s.Alignment) {
		attrs := []s.Attr{s.FontSize(t.FontSize), s.LineHeight(bodyLineHeight), s.TextColor(stepsContentColorFor(t, it, st)), s.TextAlign(align)}
		attrs = append(attrs, stepsTextHover(t, cfg, it, st, active)...)
		ui.Text(it.Content).Style(attrs...)
	}
	if below {
		col := ui.Column().Style(s.Align(s.Center), s.Gap(t.Space(0.5)))
		col.Children(func() {
			title()
			if it.SubTitle != "" {
				sub()
			}
			if it.Content != "" {
				content(s.Center)
			}
		})
		return
	}
	col := ui.Column().Style(s.Gap(t.Space(0.5)))
	col.Children(func() {
		row := ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.End))
		row.Children(func() {
			title()
			if it.SubTitle != "" {
				sub()
			}
		})
		if it.Content != "" {
			content(s.Start)
		}
	})
}

// stepsClickable 可点击步骤：非禁用项点击后切换 current 信号（回调在信号写入后
// 触发；整条步骤条的 ui.Dynamic 已随信号刷新）。
func stepsClickable(el ui.Element, items []StepItem, it StepItem, cfg *stepsConfig, current *ui.Signal[int], i int, trigger func(StepStatus)) {
	if cfg.onChange == nil {
		return
	}
	if it.Disabled {
		// 禁用步骤：阻断焦点/点击并暴露禁用语义，视觉由标题/图标/描述色表达。
		el.Disabled(true).DimDisabled(false)
		return
	}
	// 可点击的整项作为 Group：标题 / 描述 / 图标的 GroupHover 样式跟随整项悬停，
	// 对应 antd `[role='button']:not(-active):hover` 的配色。悬停不改布局。
	el.Group()
	// 可点击步骤：补焦点与按钮角色，Enter/Space 由 MyGo 的焦点激活逻辑
	// 转为 OnClick，保证键盘可达。
	el.Focusable().Role(ui.RoleButton).OnClick(func() {
		nextStep := stepsStatusOf(items, i, cfg, i) // current 将变为 i（或已是 i）
		if trigger != nil {
			trigger(nextStep)
		}
		if current.Peek() == i {
			return
		}
		current.Set(i)
		cfg.onChange(i)
	})
}

// stepsHorizontal 横向步骤条：图标在左、标题在右（或下方），连接线在图标中线高度。
func stepsHorizontal(t *ui.Theme, current int, currentSig *ui.Signal[int], items []StepItem, cfg *stepsConfig, stepWave *stableClickWave) ui.Element {
	rowAttrs := []s.Attr{s.Width(s.Fill), s.Align(s.Start)}
	if cfg.titleBelow {
		// 标题置底 / 点状使用行级覆盖层画 rail（见下），它相对整行定位。
		rowAttrs = append(rowAttrs, s.Position(s.Relative))
	}
	row := ui.Row().Style(rowAttrs...)
	row.Children(func() {
		iconSize := internal.ControlHeight(t, cfg.size)
		if cfg.dot {
			iconSize = internal.ControlHeight(t, Middle)
		}
		for i, it := range items {
			st := stepsStatusOf(items, current, cfg, i)
			last := i == len(items)-1
			active := i == current
			if cfg.titleBelow {
				// 项等宽（antd flex: 1 1 0%），图标与文字居中；连接线在行级
				// 覆盖层里画（见循环之后）：每一步的列宽相同，rail 从本项图标
				// 右缘 + 4px 到下一项图标左缘 - 4px（antd label-placement）。
				item := ui.Column().Style(s.Align(s.Center), s.Width(s.Fill))
				item.Children(func() {
					_, trigger := stepsIcon(t, it, st, cfg, i, active, stepWave)
					stepsClickable(item, items, it, cfg, currentSig, i, trigger)
					stepsSection(t, cfg, it, st, true, active)
				})
				continue
			}
			// 图标在左、标题在右：antd 非末项 flex: 1 1 auto、末项 flex: 0 1 auto
			// （按内容宽），项间 16px。之前所有项都 Width(Fill) 等分，900px 窄窗口
			// 下末项也占 1/3，把前两项挤出折行（「进行中」「剩余 00:00:08」断成两行）。
			itemAttrs := []s.Attr{s.Gap(t.Space(0.5))}
			if !last {
				itemAttrs = append(itemAttrs, s.Grow(1))
			}
			if i > 0 {
				itemAttrs = append(itemAttrs, s.MarginStart(t.Space(4)))
			}
			item := ui.Column().Style(itemAttrs...)
			var trigger func(StepStatus)
			item.Children(func() {
				// 末项没有 rail，head 保持内容宽（Width(Fill) 会让末项把整行剩余
				// 宽度吃掉，前两项就只剩最小内容宽，标题/副标题在 900px 窗口下
				// 卡到折行）；非末项的 head 撑满自己的弹性列，rail 的 Grow(1) 才
				// 有剩余宽度可占。
				headAttrs := []s.Attr{s.Align(s.Center), s.Gap(t.Space(2))}
				if !last {
					headAttrs = append(headAttrs, s.Width(s.Fill))
				}
				head := ui.Row().Style(headAttrs...)
				head.Children(func() {
					_, trigger = stepsIcon(t, it, st, cfg, i, active, stepWave)
					stepsTitle(t, cfg, it, st, active)
					if it.SubTitle != "" {
						ui.Text(it.SubTitle).Style(s.FontSize(t.FontSize), s.LineHeight(bodyLineHeight), s.TextColor(internal.TextTertiary(t)), s.NoShrink(true)) // antd 副标题：colorTextDescription；窄窗口由 rail 让出宽度，标题/副标题不折行
					}
					if !last {
						// head 的 Gap 已给 rail 前留 8px；rail 再留 8px（antd 的
						// marginInlineStart 16 是相对标题/副标题末尾的总间距）。
						// 若这里再写 MarginStart(16)，与 Gap 相加为 24，比 antd 多 8px，
						// 窄窗口下正好把「进行中」/「剩余 00:00:08」挤到折行。
						stepsRail(t, stepsRailStatus(items, current, cfg, i), cfg, false).Style(s.MarginStart(t.Space(2)))
					}
				})
				if it.Content != "" {
					attrs := []s.Attr{s.FontSize(t.FontSize), s.LineHeight(bodyLineHeight), s.PaddingStart(iconSize + t.Space(2)), s.TextColor(stepsContentColorFor(t, it, st))}
					attrs = append(attrs, stepsTextHover(t, cfg, it, st, active)...)
					ui.Text(it.Content).Style(attrs...)
				}
			})
			stepsClickable(item, items, it, cfg, currentSig, i, trigger)
		}
		// 标题置底 / 点状的 rail：antd 的 rail 宽 = 项宽 - 图标宽 - 2×gap，
		// 起点 = 项中心 + iconSize/2 + gap。之前把 rail 放在本项内部并 Right(0)，
		// 只画到项边界，离下一图标还有约半项宽（实测 135px）的空缺。整行
		// 覆盖层按等分列宽直接画，不依赖跨出父项的绝对定位。
		if cfg.titleBelow && len(items) > 1 {
			overlay := ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0)).PassThrough(true)
			overlay.Draw(func(p *ui.Painter, r ui.Rect) {
				n := float32(len(items))
				itemW := r.W / n
				w := internal.LineWidth
				if cfg.dot {
					w = t.Space(0.5)
				}
				railGap := t.Space(1)
				for i := 0; i+1 < len(items); i++ {
					color := stepsRailColor(t, stepsRailStatus(items, current, cfg, i))
					x1 := r.X + (float32(i)+0.5)*itemW + iconSize/2 + railGap
					x2 := r.X + (float32(i)+1.5)*itemW - iconSize/2 - railGap
					if x2 <= x1 {
						continue
					}
					y := r.Y + iconSize/2 - w/2
					p.Fill(ui.Rect{X: x1, Y: y, W: x2 - x1, H: w}, color, 0)
				}
			})
		}
	})
	return row
}

// stepsVertical 竖向步骤条：左列图标与向下的连接线，右列标题与详情。
func stepsVertical(t *ui.Theme, current int, currentSig *ui.Signal[int], items []StepItem, cfg *stepsConfig, stepWave *stableClickWave) ui.Element {
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		for i, it := range items {
			st := stepsStatusOf(items, current, cfg, i)
			last := i == len(items)-1
			active := i == current
			// antd steps/style/vertical：项最小高 controlHeight×1.5（48）、非末项
			// paddingBottom 12；wrapper 列间距 margin 16。之前图标之间只加
			// MarginTop(12)，标题/描述列没有下边距，下一标题紧贴上一描述（实测
			// 标题间距约 45px；antd 为 header 32 + content 22 + 12 = 66px）。
			rowAttrs := []s.Attr{s.Width(s.Fill), s.Align(s.Stretch), s.Gap(t.Space(4)), s.MinHeight(t.Space(12))}
			if !last {
				rowAttrs = append(rowAttrs, s.PaddingBottom(t.Space(3)))
			}
			row := ui.Row().Style(rowAttrs...)
			var trigger func(StepStatus)
			row.Children(func() {
				left := ui.Column().Style(s.Align(s.Center))
				left.Children(func() {
					// 项间距由上一行的 padding-bottom 提供，连接线从本图标底部一直
					// 延伸到下一图标顶部。
					_, trigger = stepsIcon(t, it, st, cfg, i, active, stepWave)
					if !last {
						stepsRail(t, stepsRailStatus(items, current, cfg, i), cfg, true)
					}
				})
				iconSize := internal.ControlHeight(t, cfg.size)
				headingH := iconSize
				if headingH < t.Space(6) {
					headingH = t.Space(6)
				}
				bodyAttrs := []s.Attr{s.Gap(0)}
				if cfg.dot {
					headingH = t.Space(6)
					// 点状竖向：标题与详情左对齐、顶部与圆点对齐。
					bodyAttrs = append(bodyAttrs, s.Gap(t.Space(0.5)), s.Padding(t.Space(1), 0, 0, 0))
				}
				body := ui.Column().Style(bodyAttrs...)
				body.Children(func() {
					headAttrs := []s.Attr{s.Gap(t.Space(2)), s.Align(s.Center)}
					if !cfg.dot {
						// 标题行最小高 = heading-height（图标与标题行高中的大者），
						// 标题在图标中线居中（antd label-placement）。
						headAttrs = append(headAttrs, s.MinHeight(headingH))
					}
					head := ui.Row().Style(headAttrs...)
					head.Children(func() {
						titleAttrs := []s.Attr{s.FontSize(internal.ControlFont(t, Large)), s.FontWeight(600), s.LineHeight(1.4), s.TextColor(stepsTitleColorFor(t, it, st))}
						titleAttrs = append(titleAttrs, stepsTextHover(t, cfg, it, st, active)...)
						ui.Text(it.Title).Style(titleAttrs...)
						if it.SubTitle != "" {
							subColor := internal.TextTertiary(t)
							if it.Disabled {
								subColor = internal.TextDisabled(t)
							}
							ui.Text(it.SubTitle).Style(s.FontSize(t.FontSize), s.LineHeight(bodyLineHeight), s.TextColor(subColor)) // antd 副标题：colorTextDescription
						}
					})
					if it.Content != "" {
						attrs := []s.Attr{s.FontSize(t.FontSize), s.LineHeight(bodyLineHeight), s.TextColor(stepsContentColorFor(t, it, st))}
						attrs = append(attrs, stepsTextHover(t, cfg, it, st, active)...)
						ui.Text(it.Content).Style(attrs...)
					}
				})
			})
			stepsClickable(row, items, it, cfg, currentSig, i, trigger)
		}
	})
	return col
}
