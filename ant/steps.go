package ant

import (
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// StepStatus 步骤状态（antd items[].status）。零值 StepAuto 表示由 current 推导。
type StepStatus string

const (
	StepAuto    StepStatus = ""
	StepWait    StepStatus = "wait"
	StepProcess StepStatus = "process"
	StepFinish  StepStatus = "finish"
	StepError   StepStatus = "error"
)

// StepItem 步骤项（antd StepItem）：Title 必填；Content 为详情描述；SubTitle 为
// 副标题；Icon 为自定义图标（包内图标常量）；Status 显式指定状态（默认按 current
// 推导）；Disabled 禁止点击切换。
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
	titleBelow bool     // antd titlePlacement="vertical"：标题放图标下方
	dot        bool     // antd type="dot"
	outlined   bool     // antd variant="outlined"（默认 filled）
	size       SizeKind // antd size（零值 Middle；Small 为小号）
	errorAt    int      // 出错步骤下标，-1 表示无，-2 表示当前步骤出错（antd status="error"）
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
func StepsSize(s SizeKind) StepsOption { return func(c *stepsConfig) { c.size = s } }

// StepsDot 点状步骤条（antd type="dot"）：以 8px 圆点代替编号图标，标题放下方。
func StepsDot() StepsOption { return func(c *stepsConfig) { c.dot = true } }

// StepsError 指定出错的步骤下标（antd status="error" 作用于指定步）。
func StepsError(i int) StepsOption { return func(c *stepsConfig) { c.errorAt = i } }

// StepsStatus 设置当前步骤的状态（antd status）：StepError 时当前步骤显示为
// 错误态；其余取值保持默认（当前步为 StepProcess）。需要指定某一步出错用
// StepsError(i)。
func StepsStatus(st StepStatus) StepsOption {
	return func(c *stepsConfig) {
		if st == StepError {
			c.errorAt = -2
		}
	}
}

// StepsClickable 允许点击切换步骤但不关心回调（等价于传入空实现的
// StepsOnChange）。
func StepsClickable() StepsOption { return func(c *stepsConfig) { c.onChange = func(int) {} } }

// StepsOutlined 描边变体（antd variant="outlined"）：图标白底描边而非浅底填充。
func StepsOutlined() StepsOption { return func(c *stepsConfig) { c.outlined = true } }

// StepsPercent 当前步骤的进度（antd percent，0–100）：在当前步骤图标底部显示进度条。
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
func Steps(c *ui.Context, current *int, items []StepItem, opts ...StepsOption) ui.Element {
	cfg := &stepsConfig{errorAt: -1}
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
		return stepsVertical(c, t, current, items, cfg)
	}
	return stepsHorizontal(c, t, current, items, cfg)
}

// stepsStatusOf 推导第 i 步的状态：显式 Status 优先；否则 i < current 为 finish、
// i == current 为 process（errorAt 命中时为 error）、其余为 wait。
func stepsStatusOf(items []StepItem, current *int, cfg *stepsConfig, i int) StepStatus {
	if st := items[i].Status; st != StepAuto {
		return st
	}
	switch {
	case i < *current:
		return StepFinish
	case i == *current:
		if cfg.errorAt == -2 || cfg.errorAt == i {
			return StepError
		}
		return StepProcess
	}
	return StepWait
}

// stepsIcon 绘制步骤图标：编号 / 对勾 / 叉 / 自定义图标；filled 变体为浅底 + 彩色
// 字，outlined 为白底 + 彩色描边。
func stepsIcon(c *ui.Context, t *ui.Theme, it StepItem, st StepStatus, cfg *stepsConfig, index int) ui.Element {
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
		box := ui.Box(c).Size(internal.ControlHeight(t, Middle), internal.ControlHeight(t, Middle)).Center()
		box.Children(func() {
			ui.Box(c).Size(d, d).Radius(d / 2).Background(color)
		})
		return box
	}
	icon := ui.Box(c).Size(size, size).Radius(size / 2).Center()
	// 文字 / 图标色与底色按状态 × 变体取（antd steps/style/status.js）。
	var bg, border, fg ui.Color
	switch st {
	case StepFinish, StepProcess:
		bg, border, fg = BgColor(t, t.Accent), ui.Transparent, t.Accent
		if cfg.outlined {
			bg, border = t.Surface, t.Accent
		}
	case StepError:
		bg, border, fg = BgColor(t, t.Danger), ui.Transparent, t.Danger
		if cfg.outlined {
			bg, border = t.Surface, t.Danger
		}
	default:
		bg, border, fg = internal.FillTertiary(t), ui.Transparent, t.TextMuted
		if cfg.outlined {
			bg, border, fg = t.Surface, internal.TextDisabled(t), internal.TextDisabled(t)
		}
	}
	icon.Background(bg).Border(1, border)
	// 无障碍名称与状态一致（Tester 的 HasText 也能据此定位）。
	switch st {
	case StepFinish:
		icon.Label(internal.Loc().StepFinish)
	case StepError:
		icon.Label(internal.Loc().StepError)
	case StepProcess:
		icon.Label(internal.Loc().StepProcess)
	default:
		icon.Label(internal.Loc().StepWait)
	}
	icon.Children(func() {
		switch {
		case it.Icon != "":
			Icon(c, it.Icon, t.FontSize, WithColor(fg))
		case st == StepFinish:
			Icon(c, Check, t.FontSize, WithColor(fg))
		case st == StepError:
			Icon(c, Close, t.FontSize, WithColor(fg))
		default:
			ui.Textf(c, "%d", index+1).TextColor(fg).FontSize(t.FontSize)
		}
	})
	if st == StepProcess && cfg.hasPercent {
		// antd percent：当前步骤图标底部 2px 进度条。
		pct := float32(cfg.percent / 100)
		if pct < 0 {
			pct = 0
		}
		if pct > 1 {
			pct = 1
		}
		icon.Draw(func(p *ui.Painter, r ui.Rect) {
			bar := ui.Rect{X: r.X + 2, Y: r.Y + r.H - 4, W: (r.W - 4) * pct, H: 2}
			p.Fill(bar, t.Accent, 1)
		})
	}
	return icon
}

// stepsRail 连接线（antd rail）：1px（点状 2px），已完成 / 当前为主色，等待为禁用色。
func stepsRail(c *ui.Context, t *ui.Theme, st StepStatus, cfg *stepsConfig, vertical bool) ui.Element {
	color := internal.TextDisabled(t)
	switch st {
	case StepFinish, StepProcess:
		color = t.Accent
	case StepError:
		color = t.Danger
	}
	w := t.Space(0.25)
	if cfg.dot {
		w = t.Space(0.5)
	}
	rail := ui.Box(c)
	if vertical {
		rail.Width(w).Grow(1).Background(color)
	} else {
		rail.Height(w).Grow(1).Background(color)
	}
	return rail
}

// stepsSection 标题 / 副标题 / 详情。标题 16px（antd fontSizeLG），行高 32；
// 副标题与详情 14px、colorTextDescription。below 为 true 时居中放在图标下方。
func stepsSection(c *ui.Context, t *ui.Theme, it StepItem, st StepStatus, below bool) {
	var titleColor ui.Color
	switch st {
	case StepWait:
		titleColor = internal.TextTertiary(t)
	case StepError:
		titleColor = t.Danger
	default:
		titleColor = t.Text
	}
	title := func() {
		ui.Text(c, it.Title).FontSize(internal.ControlFont(t, Large)).FontWeight(600).
			LineHeight(1.4).TextColor(titleColor).SingleLine()
	}
	sub := func() {
		ui.Text(c, it.SubTitle).FontSize(t.FontSize).LineHeight(bodyLineHeight).
			TextColor(t.TextMuted).SingleLine()
	}
	content := func(align ui.Align) {
		ui.Text(c, it.Content).FontSize(t.FontSize).LineHeight(bodyLineHeight).
			TextColor(internal.TextTertiary(t)).TextAlign(align)
	}
	if below {
		col := ui.Column(c).AlignItems(ui.Center).Gap(t.Space(0.5))
		col.Children(func() {
			title()
			if it.SubTitle != "" {
				sub()
			}
			if it.Content != "" {
				content(ui.Center)
			}
		})
		return
	}
	col := ui.Column(c).Gap(t.Space(0.5))
	col.Children(func() {
		row := ui.Row(c).Gap(t.Space(2)).AlignItems(ui.End)
		row.Children(func() {
			title()
			if it.SubTitle != "" {
				sub()
			}
		})
		if it.Content != "" {
			content(ui.Start)
		}
	})
}

// stepsClickable 可点击步骤：非禁用项点击后切换 current。
func stepsClickable(el ui.Element, it StepItem, cfg *stepsConfig, current *int, i int) {
	if cfg.onChange == nil || it.Disabled {
		return
	}
	if el.Clicked() && *current != i {
		*current = i
		cfg.onChange(i)
	}
}

// stepsHorizontal 横向步骤条：图标在左、标题在右（或下方），连接线在图标中线高度。
func stepsHorizontal(c *ui.Context, t *ui.Theme, current *int, items []StepItem, cfg *stepsConfig) ui.Element {
	row := ui.Row(c).FillWidth().AlignItems(ui.Start)
	if cfg.titleBelow {
		row.Padding(0, 0)
	}
	row.Children(func() {
		iconSize := internal.ControlHeight(t, cfg.size)
		if cfg.dot {
			iconSize = internal.ControlHeight(t, Middle)
		}
		for i, it := range items {
			i, it := i, it
			st := stepsStatusOf(items, current, cfg, i)
			last := i == len(items)-1
			if cfg.titleBelow {
				item := ui.Column(c).AlignItems(ui.Center).Gap(t.Space(3))
				if !last {
					item.Grow(1)
				}
				item.Children(func() {
					stepsIcon(c, t, it, st, cfg, i)
					stepsSection(c, t, it, st, true)
				})
				stepsClickable(item, it, cfg, current, i)
				if !last {
					// 连接线：从图标右缘到下一步图标左缘，位于图标中线高度。
					rail := stepsRail(c, t, st, cfg, false)
					rail.MarginTop(iconSize/2 - t.Space(0.125)).MarginStart(t.Space(0.5))
				}
				continue
			}
			// 非末项：图标 + 文字按内容宽度（Shrink(0)，标题不截断），连接线瓜分剩余空间。
			item := ui.Row(c).Gap(t.Space(2)).AlignItems(ui.Start).Shrink(0)
			item.Children(func() {
				stepsIcon(c, t, it, st, cfg, i)
				sec := ui.Column(c).Shrink(0)
				sec.Children(func() { stepsSection(c, t, it, st, false) })
			})
			stepsClickable(item, it, cfg, current, i)
			if !last {
				rail := stepsRail(c, t, st, cfg, false)
				rail.MarginTop(iconSize/2 - t.Space(0.125)).MarginStart(t.Space(4))
			}
		}
	})
	return row
}

// stepsVertical 竖向步骤条：左列图标与向下的连接线，右列标题与详情。
func stepsVertical(c *ui.Context, t *ui.Theme, current *int, items []StepItem, cfg *stepsConfig) ui.Element {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		for i, it := range items {
			i, it := i, it
			st := stepsStatusOf(items, current, cfg, i)
			last := i == len(items)-1
			row := ui.Row(c).FillWidth().AlignItems(ui.Stretch).Gap(t.Space(3))
			if !last {
				row.Padding(0, 0, t.Space(3), 0)
			}
			row.Children(func() {
				left := ui.Column(c).AlignItems(ui.Center)
				left.Children(func() {
					stepsIcon(c, t, it, st, cfg, i)
					if !last {
						stepsRail(c, t, st, cfg, true)
					}
				})
				body := ui.Column(c).Gap(t.Space(0.5))
				if cfg.dot {
					// 点状竖向：标题与详情左对齐、顶部与圆点对齐。
					body.Padding(t.Space(1), 0, 0, 0)
				} else {
					body.Padding(0, 0, 0, 0)
				}
				body.Children(func() {
					var titleColor ui.Color
					switch st {
					case StepWait:
						titleColor = internal.TextTertiary(t)
					case StepError:
						titleColor = t.Danger
					default:
						titleColor = t.Text
					}
					head := ui.Row(c).Gap(t.Space(2)).AlignItems(ui.End)
					head.Children(func() {
						ui.Text(c, it.Title).FontSize(internal.ControlFont(t, Large)).FontWeight(600).
							LineHeight(1.4).TextColor(titleColor).SingleLine()
						if it.SubTitle != "" {
							ui.Text(c, it.SubTitle).FontSize(t.FontSize).LineHeight(bodyLineHeight).
								TextColor(t.TextMuted).SingleLine()
						}
					})
					if it.Content != "" {
						ui.Text(c, it.Content).FontSize(t.FontSize).LineHeight(bodyLineHeight).
							TextColor(internal.TextTertiary(t))
					}
				})
			})
			stepsClickable(row, it, cfg, current, i)
		}
	})
	return col
}
