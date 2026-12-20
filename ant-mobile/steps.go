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
	if cfg.direction == "vertical" {
		return stepsVertical(current, items, tok, cfg.onChange)
	}
	root := ui.Row().Style(
		s.AlignSelf(s.Stretch),
		s.Align(s.Start),
		s.Padding(dip8, 0),
	)
	root.Children(func() {
		for i := range items {
			idx := i
			ui.Dynamic(func() {
				state := stepState(current.Get(), idx, &items[idx])
				step := ui.Column().Style(s.Grow(1), s.Shrink(1), s.Basis(0), s.MinWidth(0))
				if cfg.onChange != nil {
					// 对齐 antd-mobile Steps：提供 onChange 时步骤可点击 / 键盘激活，
					// 由调用方在回调里更新 current（受控模式）。
					step.Focusable().Role(ui.RoleButton).Label(items[idx].Title)
					step.OnClick(func() { cfg.onChange(idx) })
					step.OnKey(func(k ui.KeyEvent) bool {
						switch k.Key {
						case ui.KeyEnter, ui.KeySpace:
							cfg.onChange(idx)
							return true
						}
						return false
					})
				}
				step.Children(func() {
					// 指示器：24px 高，横线从中心伸向下一步中心（末项无线）。
					ind := ui.Box().Style(s.Width(s.Fill), s.Height(dip24), s.Position(s.Relative))
					ind.Children(func() {
						if idx < len(items)-1 {
							lineColor := tok.Border
							if state == stateDone {
								lineColor = tok.Primary
							}
							ui.Box().Style(
								s.Position(s.Absolute),
								s.Left(s.Percent(50)), s.Top(dip11_5),
								s.Width(s.Percent(100)), s.Height(1),
								s.Background(lineColor),
							)
						}
						dotColor := tok.Border
						switch state {
						case stateError:
							dotColor = tok.Danger
						case stateDone, stateCurrent:
							dotColor = tok.Primary
						}
						ui.Box().Style(
							s.Position(s.Absolute),
							s.Left(s.Percent(50)), s.Top(dip8),
							s.TranslatePercent(-50, 0),
							s.Width(dip8), s.Height(dip8), s.Radius(dip4),
							s.Background(dotColor),
						)
					})
					// 内容区：上下 2px/8px 内边距，标题 13px，描述 12px 弱色上距 4。
					content := ui.Column().Style(
						s.Align(s.Center),
						s.AlignSelf(s.Stretch),
						s.Padding(dip2, dip8, 0, dip8),
					)
					content.Children(func() {
						titleColor := tok.Text
						switch state {
						case stateWait:
							titleColor = tok.Weak
						case stateCurrent:
							titleColor = tok.Primary
						case stateError:
							titleColor = tok.Danger
						}
						ui.Text(items[idx].Title).Style(
							s.TextColor(titleColor),
							s.FontSize(tok.FontSizeMain),
							s.LineHeight(1.5),
							s.TextAlign(s.Center),
							s.SingleLine(true),
						)
						if items[idx].Description != "" {
							ui.Text(items[idx].Description).Style(
								s.TextColor(tok.Weak),
								s.FontSize(tok.FontSize4),
								s.MarginTop(dip4),
								s.TextAlign(s.Center),
							)
						}
					})
				})
			})
		}
	})
	return root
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
	if item != nil {
		switch item.Status {
		case "error":
			return stateError
		case "finish":
			return stateDone
		case "process":
			return stateCurrent
		case "wait":
			return stateWait
		}
	}
	switch {
	case idx < cur:
		return stateDone
	case idx == cur:
		return stateCurrent
	}
	return stateWait
}

// stepsVertical 纵向步骤条（steps.css .adm-steps-vertical）。
func stepsVertical(current *ui.Signal[int], items []Step, tok *MobileToken, onChange func(index int)) ui.Element {
	col := ui.Column().Style(
		s.AlignSelf(s.Stretch),
		s.Padding(dip8, dip16),
	)
	col.Children(func() {
		for i := range items {
			idx := i
			ui.Dynamic(func() {
				state := stepState(current.Get(), idx, &items[idx])
				row := ui.Row().Style(s.Align(s.Stretch), s.AlignSelf(s.Stretch))
				if onChange != nil {
					row.Focusable().Role(ui.RoleButton).Label(items[idx].Title)
					row.OnClick(func() { onChange(idx) })
					row.OnKey(func(k ui.KeyEvent) bool {
						switch k.Key {
						case ui.KeyEnter, ui.KeySpace:
							onChange(idx)
							return true
						}
						return false
					})
				}
				row.Children(func() {
					ind := ui.Box().Style(s.Width(dip24), s.Shrink(0), s.Position(s.Relative))
					ind.Children(func() {
						if idx < len(items)-1 {
							lineColor := tok.Border
							if state == stateDone {
								lineColor = tok.Primary
							}
							ui.Box().Style(
								s.Position(s.Absolute),
								s.Left(dip12), s.Top(dip9_75),
								s.Width(1), s.Height(s.Percent(100)),
								s.Background(lineColor),
							)
						}
						dotColor := tok.Border
						switch state {
						case stateError:
							dotColor = tok.Danger
						case stateDone, stateCurrent:
							dotColor = tok.Primary
						}
						ui.Box().Style(
							s.Position(s.Absolute),
							s.Left(dip12), s.Top(dip5_75),
							s.TranslatePercent(-50, 0),
							s.Width(dip8), s.Height(dip8), s.Radius(dip4),
							s.Background(dotColor),
						)
					})
					content := ui.Column().Style(
						s.Grow(1), s.Shrink(1),
						s.AlignSelf(s.Stretch),
					)
					if idx < len(items)-1 {
						content.Style(s.PaddingBottom(dip24))
					}
					content.Children(func() {
						titleColor := tok.Text
						switch state {
						case stateWait:
							titleColor = tok.Weak
						case stateCurrent:
							titleColor = tok.Primary
						case stateError:
							titleColor = tok.Danger
						}
						ui.Text(items[idx].Title).Style(
							s.TextColor(titleColor),
							s.FontSize(tok.FontSizeMain),
							s.LineHeight(1.5),
						)
						if items[idx].Description != "" {
							ui.Text(items[idx].Description).Style(
								s.TextColor(tok.Weak),
								s.FontSize(tok.FontSize4),
								s.PaddingTop(dip4),
							)
						}
					})
				})
			})
		}
	})
	return col
}
