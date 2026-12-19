package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Steps（antd-mobile v5.43.0 Steps 自建，docs/design/16 §6.4）。
//
// 视觉规格：圆点节点（当前步主色实心、已完成主色、待完成 Border 灰）、
// 节点间连线（已完成主色、待完成 Border）、标题主文字 13px、描述弱色。
// 水平默认；direction vertical 由 StepVertical 表达。

// Step 描述一步。
type Step struct {
	// Title 步骤标题。
	Title string
	// Description 步骤描述（可省）。
	Description string
	// Status 覆盖状态（finish / error；当前步由 current 信号决定）。
	Status string
}

// StepsOption 定制步骤条。
type StepsOption func(*stepsConfig)

type stepsConfig struct {
	direction string // horizontal / vertical
	onChange  func(index int)
}

// StepsVertical 纵向步骤条。
func StepsVertical(b bool) StepsOption {
	return func(c *stepsConfig) {
		if b {
			c.direction = "vertical"
		}
	}
}

// StepsOnChange 点击步骤回调。
func StepsOnChange(fn func(index int)) StepsOption { return func(c *stepsConfig) { c.onChange = fn } }

// Steps 受控步骤条（当前步索引由信号绑定）：
//
//	cur := ui.NewSignal(1)
//	antmobile.Steps(cur, []antmobile.Step{
//	    {Title: "填写信息"}, {Title: "确认订单"}, {Title: "完成"},
//	})
func Steps(current *ui.Signal[int], items []Step, opts ...StepsOption) ui.Element {
	if current == nil {
		panic("antmobile.Steps: current signal must not be nil")
	}
	cfg := stepsConfig{direction: "horizontal"}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	sp := tok.Spacing
	font13, font11 := tok.FontSizeMain, tok.FontSize(3)
	const nodeSize = float32(18) // 节点圆直径（组件基准）

	if cfg.direction == "vertical" {
		return stepsVertical(current, items, cfg, tok, sp, font13, font11, nodeSize)
	}
	row := ui.Row().Style(s.Align(s.Start), s.AlignSelf(s.Stretch))
	row.Children(func() {
		for i := range items {
			idx := i
			// 当前步信号驱动每步重建（圆点 / 连线 / 标题色随 current 刷新）。
			ui.Dynamic(func() {
				state := stepState(current.Get(), idx, &items[idx])
				col := ui.Column().Style(
					s.Align(s.Center),
					s.Grow(1),
					s.Shrink(1),
					s.Gap(sp),
				)
				col.Children(func() {
					// 连线 + 圆点行。
					line := ui.Row().Style(s.Align(s.Center), s.AlignSelf(s.Stretch))
					line.Children(func() {
						// 首尾留白：Token 1 倍（4px）。
						if idx > 0 {
							ui.Box().Style(
								s.Height(1), s.Grow(1), s.Shrink(1),
								s.Background(lineColor(state >= stateDone, tok)),
							)
						} else {
							ui.Box().Style(s.Height(1), s.Width(sp), s.Background(s.Transparent))
						}
						dotColor := tok.Border
						switch {
						case state == stateError:
							dotColor = tok.Danger
						case state >= stateDone:
							dotColor = tok.Primary
						}
						ui.Box().Style(
							s.Width(nodeSize), s.Height(nodeSize),
							s.Radius(nodeSize),
							s.Background(dotColor),
							s.Shrink(0),
						).Children(func() {
							if state == stateDone {
								Icon(IconCheckOutline, IconColor(tok.TextLightSolid), IconSizeDIP(10))
							}
						})
						if idx < len(items)-1 {
							ui.Box().Style(
								s.Height(1), s.Grow(1), s.Shrink(1),
								s.Background(lineColor(state >= stateDone, tok)),
							)
						} else {
							ui.Box().Style(s.Height(1), s.Width(sp), s.Background(s.Transparent))
						}
					})
					titleColor := tok.Text
					switch state {
					case stateError:
						titleColor = tok.Danger
					case stateWait:
						titleColor = tok.Weak
					}
					ui.Text(items[idx].Title).Style(
						s.TextColor(titleColor),
						s.FontSize(font13),
						s.SingleLine(true),
					)
					if items[idx].Description != "" {
						ui.Text(items[idx].Description).Style(
							s.TextColor(tok.Weak),
							s.FontSize(font11),
							s.SingleLine(true),
						)
					}
				})
			})
		}
	})
	return row
}

// 步骤状态（内部序：wait < current < done < error）。
const (
	stateWait = iota
	stateCurrent
	stateDone
	stateError
)

// stepState 计算某步的状态。
func stepState(cur, idx int, item *Step) int {
	if item != nil && item.Status == "error" {
		return stateError
	}
	if item != nil && item.Status == "finish" {
		return stateDone
	}
	switch {
	case idx < cur:
		return stateDone
	case idx == cur:
		return stateCurrent
	}
	return stateWait
}

// lineColor 连线颜色：完成段主色、未完成 Border。
func lineColor(done bool, tok *MobileToken) s.Color {
	if done {
		return tok.Primary
	}
	return tok.Border
}

// stepsVertical 纵向步骤条。
func stepsVertical(current *ui.Signal[int], items []Step, cfg stepsConfig, tok *MobileToken, sp, font13, font11, nodeSize float32) ui.Element {
	col := ui.Column().Style(s.AlignSelf(s.Start), s.Shrink(0))
	col.Children(func() {
		for i := range items {
			idx := i
			// 当前步信号驱动每行重建（导轨 / 圆点 / 标题色随 current 刷新）。
			ui.Dynamic(func() {
				state := stepState(current.Get(), idx, &items[idx])
				row := ui.Row().Style(s.Align(s.Start), s.Gap(sp*2))
				row.Children(func() {
					rail := ui.Column().Style(s.Align(s.Center), s.Shrink(0))
					rail.Children(func() {
						if idx > 0 {
							ui.Box().Style(s.Width(1), s.Height(sp*2), s.Background(lineColor(state >= stateDone, tok)))
						}
						dotColor := tok.Border
						switch {
						case state == stateError:
							dotColor = tok.Danger
						case state >= stateDone:
							dotColor = tok.Primary
						case state == stateCurrent:
							dotColor = tok.Primary
						}
						ui.Box().Style(
							s.Width(nodeSize), s.Height(nodeSize),
							s.Radius(nodeSize),
							s.Background(dotColor),
							s.Shrink(0),
						)
						if idx < len(items)-1 {
							ui.Box().Style(s.Width(1), s.Height(sp*4), s.Background(lineColor(state >= stateDone, tok)))
						}
					})
					texts := ui.Column().Style(s.Gap(sp*0.5), s.Shrink(1))
					texts.Children(func() {
						titleColor := tok.Text
						switch state {
						case stateError:
							titleColor = tok.Danger
						case stateWait:
							titleColor = tok.Weak
						}
						ui.Text(items[idx].Title).Style(s.TextColor(titleColor), s.FontSize(font13), s.SingleLine(true))
						if items[idx].Description != "" {
							ui.Text(items[idx].Description).Style(s.TextColor(tok.Weak), s.FontSize(font11))
						}
					})
				})
			})
		}
	})
	return col
}
