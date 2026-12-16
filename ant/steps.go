package ant

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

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

// Steps 步骤条（antd Steps）。current 为当前步骤下标（0 起），之前的步骤为完成态：
//
//	ant.Steps(c, &step, []ant.StepItem{ant.Step("填写信息"), ant.Step("确认订单"), ant.Step("支付")})
//	ant.Steps(c, &step, []ant.StepItem{
//	    {Title: "已完成", Content: "这是描述"},
//	    {Title: "进行中", Content: "这是描述", SubTitle: "剩余 00:00:08"},
//	    {Title: "等待中", Content: "这是描述"},
//	}, ant.StepsPercent(60))
//
// 默认标题在图标右侧、详情在标题下方（antd 6 的 titlePlacement="horizontal"）。
func Steps(current *int, items []StepItem, opts ...StepsOption) ui.Element {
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
	t := c.Theme()
	if cfg.vertical {
		return stepsVertical(t, current, items, cfg)
	}
	return stepsHorizontal(t, current, items, cfg)
}

// stepsStatusOf 推导第 i 步的状态：显式 Status 优先；否则 i < current 为 finish、
// i == current 为 process（或 StepsStatus 指定的状态）、其余为 wait。
func stepsStatusOf(items []StepItem, current *int, cfg *stepsConfig, i int) StepStatus {
	if st := items[i].Status; st != StepAuto {
		return st
	}
	switch {
	case i < *current:
		return StepFinish
	case i == *current:
		if cfg.curStatus != StepAuto {
			return cfg.curStatus
		}
		return StepProcess
	}
	return StepWait
}

// stepsIcon 绘制步骤图标：编号 / 对勾 / 叉 / 自定义图标；filled 变体为浅底 + 彩色
// 字，outlined 为白底 + 彩色描边。
func stepsIcon(t *ui.Theme, it StepItem, st StepStatus, cfg *stepsConfig, index int) ui.Element {
	size := internal.ControlHeight(t, cfg.size)
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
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
		box := ui.Box().Style(style.Width(internal.ControlHeight(t, Middle)), style.Height(internal.ControlHeight(t, Middle)), style.Align(style.Center), style.Justify(style.Center))
		box.Children(func() {
			// TODO(mygo 1.0): .Size(d) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Radius(d / 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(style.Width(d), style.Height(d), style.Radius(d/2), style.Background(color))
		})
		return box
	}
	// TODO(mygo 1.0): .Size(size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(size / 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	icon := ui.Box().Style(style.Width(size), style.Height(size), style.Radius(size/2), style.Align(style.Center), style.Justify(style.Center))
	// 文字 / 图标色与底色按状态 × 变体取（antd steps/style/status.js）。
	var bg, border, fg style.Color
	switch st {
	case StepFinish, StepProcess:
		bg, border, fg = BgColor(t, t.Accent), style.Transparent, t.Accent
		if cfg.outlined {
			bg, border = t.Surface, t.Accent
		}
	case StepError:
		bg, border, fg = BgColor(t, t.Danger), style.Transparent, t.Danger
		if cfg.outlined {
			bg, border = t.Surface, t.Danger
		}
	default:
		bg, border, fg = internal.FillTertiary(t), style.Transparent, internal.PlaceholderColor(t) // antd filled wait：colorTextLabel
		if cfg.outlined {
			bg, border, fg = t.Surface, internal.TextDisabled(t), internal.TextDisabled(t)
		}
	}
	// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	icon.Background(bg).Border(1, border)
	if it.Icon != "" {
		// 自定义图标（antd item-custom）：不加底色与描边，仅按状态着色。
		// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		icon.Background(style.Transparent).Border(0, style.Transparent)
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
			// TODO(mygo 1.0): .TextColor(fg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .FontSize(t.FontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Textf("%d", index+1).Style(style.TextColor(fg), style.FontSize(t.FontSize))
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
	return icon
}

// stepsRailStatus 第 i 步之后那段连接线的状态：antd 默认按「下一步」的状态
// 着色（railFollowPrevStatus 为 false 时取 nextStatus）——出错步之前的线为
// 红色、之后的线为灰色；按本步状态着色会把红色线放到出错步之后。
func stepsRailStatus(items []StepItem, current *int, cfg *stepsConfig, i int) StepStatus {
	if i+1 < len(items) {
		return stepsStatusOf(items, current, cfg, i+1)
	}
	return stepsStatusOf(items, current, cfg, i)
}

// stepsRail 连接线（antd rail）：1px（点状 2px）；颜色按该段线「到达的步」的状态
// （stepsRailStatus 取下一步）：通向已完成 / 当前步的线为主色，通向等待步的为
// colorTextDisabled，通向出错步的为 colorError。
func stepsRail(t *ui.Theme, st StepStatus, cfg *stepsConfig, vertical bool) ui.Element {
	color := internal.TextDisabled(t)
	switch st {
	case StepFinish, StepProcess:
		// rail-process / rail-finish 都为主色（连接线按「下一步」状态取色，通向当前步
		// 的那段即 process）。
		color = t.Accent
	case StepError:
		color = t.Danger
	}
	w := internal.LineWidth // antd rail lineWidth 1px，不随密度缩放（Space(0.25) 在紧凑档只有 0.75px，会被舍入成 0 而消失）
	if cfg.dot {
		w = t.Space(0.5)
	}
	rail := ui.Box()
	if vertical {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
		rail.Width(w).Grow(1).Background(color)
	} else {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
		rail.Height(w).Grow(1).Background(color)
	}
	return rail
}

// stepsTitleColor 标题色：等待 colorTextTertiary、出错 colorError、其余 colorText。
func stepsTitleColor(t *ui.Theme, st StepStatus) style.Color {
	switch st {
	case StepWait:
		return internal.TextTertiary(t)
	case StepError:
		return t.Danger
	}
	return t.Text
}

// stepsTitle 横向布局的标题（图标右侧）。
func stepsTitle(t *ui.Theme, it StepItem, st StepStatus) {
	// TODO(mygo 1.0): .TextColor(stepsTitleColor(t, st)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Text(it.Title).Style(style.FontSize(internal.ControlFont(t, Large)), style.FontWeight(600), style.LineHeight(1.4), style.TextColor(stepsTitleColor(t, st)), style.SingleLine(true))
}

// stepsContentColor 步骤描述色：错误项 colorError、当前项 colorText，其余 colorTextDescription
// （antd 6.7.2 .ant-steps-item-active / -error .ant-steps-item-content）。
func stepsContentColor(t *ui.Theme, st StepStatus) style.Color {
	switch st {
	case StepError:
		return t.Danger
	case StepProcess:
		return t.Text
	}
	return internal.TextTertiary(t)
}

// stepsSection 标题 / 副标题 / 详情（titleBelow / 竖向布局共用）。标题 16px
// （antd fontSizeLG）、600 字重；副标题与详情 14px。below 为 true 时居中放在图标下方。
func stepsSection(t *ui.Theme, it StepItem, st StepStatus, below bool) {
	title := func() {
		// TODO(mygo 1.0): .TextColor(stepsTitleColor(t, st)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(it.Title).Style(style.FontSize(internal.ControlFont(t, Large)), style.FontWeight(600), style.LineHeight(1.4), style.TextColor(stepsTitleColor(t, st)), style.SingleLine(true))
	}
	sub := func() {
		// TODO(mygo 1.0): .FontSize(t.FontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(it.SubTitle).Style(style.FontSize(t.FontSize), style.LineHeight(bodyLineHeight), style.TextColor(internal.TextTertiary(t)), style.SingleLine(true)) // antd 副标题：colorTextDescription
	}
	content := func(align style.Alignment) {
		// TODO(mygo 1.0): .FontSize(t.FontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(stepsContentColor(t, st)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(it.Content).Style(style.FontSize(t.FontSize), style.LineHeight(bodyLineHeight), style.TextColor(stepsContentColor(t, st)), style.TextAlign(align))
	}
	if below {
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		col := ui.Column().Style(style.Align(style.Center), style.Gap(t.Space(0.5)))
		col.Children(func() {
			title()
			if it.SubTitle != "" {
				sub()
			}
			if it.Content != "" {
				content(style.Center)
			}
		})
		return
	}
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(style.Gap(t.Space(0.5)))
	col.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.Row().Style(style.Gap(t.Space(2)), style.Align(style.End))
		row.Children(func() {
			title()
			if it.SubTitle != "" {
				sub()
			}
		})
		if it.Content != "" {
			content(style.Start)
		}
	})
}

// stepsClickable 可点击步骤：非禁用项点击后切换 current。
func stepsClickable(el ui.Element, it StepItem, cfg *stepsConfig, current *int, i int) {
	if cfg.onChange == nil || it.Disabled {
		return
	}
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	if el.Clicked() && *current != i {
		*current = i
		cfg.onChange(i)
	}
}

// stepsHorizontal 横向步骤条：图标在左、标题在右（或下方），连接线在图标中线高度。
func stepsHorizontal(t *ui.Theme, current *int, items []StepItem, cfg *stepsConfig) ui.Element {
	row := ui.Row().Style(style.Width(style.Fill), style.Align(style.Start))
	row.Children(func() {
		iconSize := internal.ControlHeight(t, cfg.size)
		if cfg.dot {
			iconSize = internal.ControlHeight(t, Middle)
		}
		for i, it := range items {
			st := stepsStatusOf(items, current, cfg, i)
			last := i == len(items)-1
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if cfg.titleBelow {
				// 项等宽（antd flex: 1 1 0%），图标与文字居中；连接线绝对定位，
				// 从图标右缘 + 4px 延伸到下一项图标左缘 - 4px。
				item := ui.Column().Style(style.Align(style.Center), style.Width(style.Fill))
				item.Children(func() {
					stepsIcon(t, it, st, cfg, i)
					stepsSection(t, it, st, true)
					if !last {
						// TODO(mygo 1.0): .Top(iconSize/2 - t.Space(0.125)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						railWrap := ui.Row().Style(style.Position(style.Absolute), style.Top(iconSize/2-t.Space(0.125)), style.Left(style.Percent(
							50)), style.Right(0), style.Align(style.Center))
						railWrap.Children(func() {
							// TODO(mygo 1.0): .Width(iconSize/2 + t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Box().Style(style.Width(iconSize/2+t.Space(1)), style.NoShrink(true))
							rail := stepsRail(t, stepsRailStatus(items, current, cfg, i), cfg, false)
							// TODO(mygo 1.0): .MarginEnd is an attribute now: put s.MarginEnd(…) in the element's Style, given a signal or a function of the state
							// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
							rail.Grow(1).MarginEnd(-t.Space(1))
						})
					}
				})
				stepsClickable(item, it, cfg, current, i)
				continue
			}
			// 图标在左、标题在右：项等宽（antd flex: 1 1 auto）；连接线放在标题行内、
			// 从标题末尾 + 16px 起占满剩余宽度（不与描述争空间）；描述在标题下一行，
			// 左侧与标题对齐。
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			item := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(0.5)))
			item.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				head := ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(t.Space(2)))
				head.Children(func() {
					stepsIcon(t, it, st, cfg, i)
					stepsTitle(t, it, st)
					if it.SubTitle != "" {
						// TODO(mygo 1.0): .FontSize(t.FontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(it.SubTitle).Style(style.FontSize(t.FontSize), style.LineHeight(bodyLineHeight), style.TextColor(internal.TextTertiary(t)), style.SingleLine(true)) // antd 副标题：colorTextDescription
					}
					if !last {
						rail := stepsRail(t, stepsRailStatus(items, current, cfg, i), cfg, false)
						// TODO(mygo 1.0): .MarginStart is an attribute now: put s.MarginStart(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
						rail.Grow(1).MarginStart(t.Space(4))
					}
				})
				if it.Content != "" {
					// TODO(mygo 1.0): .FontSize(t.FontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .PaddingStart(iconSize + t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.PaddingStart(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(stepsContentColor(t, st)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(it.Content).Style(style.FontSize(t.FontSize), style.LineHeight(bodyLineHeight), style.PaddingStart(iconSize+t.Space(2)), style.TextColor(stepsContentColor(t, st)))
				}
			})
			stepsClickable(item, it, cfg, current, i)
		}
	})
	return row
}

// stepsVertical 竖向步骤条：左列图标与向下的连接线，右列标题与详情。
func stepsVertical(t *ui.Theme, current *int, items []StepItem, cfg *stepsConfig) ui.Element {
	col := ui.Column().Style(style.Width(style.Fill))
	col.Children(func() {
		for i, it := range items {
			st := stepsStatusOf(items, current, cfg, i)
			last := i == len(items)-1
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(style.Width(style.Fill), style.Align(style.Stretch), style.Gap(t.Space(3)))
			row.Children(func() {
				left := ui.Column().Style(style.Align(style.Center))
				left.Children(func() {
					ic := stepsIcon(t, it, st, cfg, i)
					if i > 0 {
						// 项间距放在图标上方，连接线才能从上一图标底部一直延伸到本图标顶部
						// （antd 竖向 rail 绝对定位：top 图标底 + 6px、bottom 6px）。
						// TODO(mygo 1.0): .MarginTop is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
						ic.MarginTop(t.Space(3))
					}
					if !last {
						stepsRail(t, stepsRailStatus(items, current, cfg, i), cfg, true)
					}
				})
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				body := ui.Column().Style(style.Gap(t.Space(0.5)))
				if cfg.dot {
					// 点状竖向：标题与详情左对齐、顶部与圆点对齐。
					// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
					body.Padding(t.Space(1), 0, 0, 0)
				}
				body.Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					head := ui.Row().Style(style.Gap(t.Space(2)), style.Align(style.End))
					head.Children(func() {
						// TODO(mygo 1.0): .TextColor(stepsTitleColor(t, st)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(it.Title).Style(style.FontSize(internal.ControlFont(t, Large)), style.FontWeight(600), style.LineHeight(1.4), style.TextColor(stepsTitleColor(t, st)), style.SingleLine(true))
						if it.SubTitle != "" {
							// TODO(mygo 1.0): .FontSize(t.FontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(it.SubTitle).Style(style.FontSize(t.FontSize), style.LineHeight(bodyLineHeight), style.TextColor(internal.TextTertiary(t)), style.SingleLine(true)) // antd 副标题：colorTextDescription
						}
					})
					if it.Content != "" {
						// TODO(mygo 1.0): .FontSize(t.FontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .TextColor(stepsContentColor(t, st)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(it.Content).Style(style.FontSize(t.FontSize), style.LineHeight(bodyLineHeight), style.TextColor(stepsContentColor(t, st)))
					}
				})
			})
			stepsClickable(row, it, cfg, current, i)
		}
	})
	return col
}
