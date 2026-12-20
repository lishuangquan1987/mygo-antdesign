package antmobile

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PickerView 滚轮的精确几何（对齐 antd-mobile v5.43.0 picker-view.css）：
// 视口高 240、行高 34（可见约 7 行）、字号 --adm-font-size-8（16px）；
// 上下遮罩用与背景同色的线性渐变（选中行上下 1px 边框），选中项文字
// 不被放大——远近渐隐完全由遮罩完成。
const (
	pickerWheelHeightDIP = float32(240)
	pickerWheelItemDIP   = float32(34)
	pickerWheelPadDIP    = float32(6)
)

// pickerWheelFill 填满父容器的滚轮列（Picker / Cascader 的 body）。
func pickerWheelFill(value *ui.Signal[int], items []string) ui.Element {
	return pickerWheelWith(value, items, s.Height(s.Fill), "")
}

// pickerWheelFillLabeled 同 pickerWheelFill，并给滚轮设置无障碍朗读名。
func pickerWheelFillLabeled(value *ui.Signal[int], items []string, label string) ui.Element {
	return pickerWheelWith(value, items, s.Height(s.Fill), label)
}

func pickerWheelWith(value *ui.Signal[int], items []string, height s.Attr, label string) ui.Element {
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	if value == nil {
		panic("antmobile.pickerWheel: value signal must not be nil")
	}
	n := len(items)
	clamp := func(v int) int {
		if n == 0 {
			return 0
		}
		if v < 0 {
			return 0
		}
		if v >= n {
			return n - 1
		}
		return v
	}

	// antd-mobile Wheel 的 react-spring 配置：tension 400、mass 0.8（friction 26）。
	anim := ui.Animation{Spring: ui.SpringOptions{Mass: 0.8, Stiffness: 400, Damping: 26}}
	home := func(i int) float32 { return -pickerWheelItemDIP/2 - float32(i)*pickerWheelItemDIP }
	y := ui.NewAnimated(home(clamp(value.Peek())), anim)

	root := ui.Box().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Position(s.Relative),
		s.Overflow(s.Clip),
		s.Background(tok.Background),
	)
	root.Style(height).Focusable().Role(ui.RoleSlider)
	if label != "" {
		root.Label(label)
	}
	// 读屏可读出当前选项与范围（滑块角色：min=0、max=n-1、now=当前索引）。
	root.Value(func() string {
		if n == 0 {
			return ""
		}
		return items[clamp(value.Get())]
	})
	root.Range(0, float64(maxInt(n-1, 0)), func() float64 {
		return float64(clamp(value.Get()))
	})

	// 拖动状态（闭包只在事件回调中读写）。
	dragging := false
	moved := false
	var startWinY, startY, rawPos float32
	var lastY, lastT, velocity float64
	minY := -pickerWheelItemDIP/2 - float32(maxInt(n-1, 0))*pickerWheelItemDIP
	maxY := -pickerWheelItemDIP / 2
	rubber := func(pos float32) float32 {
		const (
			dim = float32(pickerWheelItemDIP * 50)
			k   = float32(0.2)
		)
		rb := func(dist float32) float32 { return dist * dim * k / (dim + k*dist) }
		if pos < minY {
			return minY - rb(minY-pos)
		}
		if pos > maxY {
			return maxY + rb(pos-maxY)
		}
		return pos
	}

	selectIdx := func(i int) {
		if n == 0 {
			return
		}
		i = clamp(i)
		if !dragging {
			y.Set(home(i))
		}
		if value.Peek() != i {
			value.Set(i)
		}
	}

	onPtr := func(ev ui.PointerEvent) {
		if n == 0 {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			dragging = true
			moved = false
			startWinY = ev.Window.Y
			startY = y.Peek()
			rawPos = startY
			lastY = float64(startY)
			// ev.Time 是平台单调时钟毫秒（PointerCancel / 平台未提供时为 0）；
			// 不与真实时钟混用。Time 为 0 时 lastT 保持 0，速度采样被跳过，
			// 松手落点退化为纯位置取整（与无速度时行为一致）。
			lastT = ev.Time
			velocity = 0
		case ui.PointerMove:
			if !dragging {
				return
			}
			dy := ev.Window.Y - startWinY
			rawPos = startY + dy
			if dy > 3 || dy < -3 {
				moved = true
			}
			// 速度采样只在事件带单调时间戳时进行：dt <= 0（同帧批处理事件
			// 或平台未提供 Time）跳过本次采样，保留上次速度，不捏造时间戳。
			if ev.Time > 0 {
				if dt := ev.Time - lastT; dt > 0 {
					v := (float64(rawPos) - lastY) / dt
					// 限制极端瞬时速度（真实滑动 1~3 px/ms）。
					if v > 4 {
						v = 4
					} else if v < -4 {
						v = -4
					}
					velocity = v
					lastY = float64(rawPos)
					lastT = ev.Time
				}
			}
			y.Jump(rubber(rawPos))
		case ui.PointerRelease:
			if !dragging {
				return
			}
			dragging = false
			// antd-mobile：松手位置 + 速度×50 后按行高四舍五入。
			pos := rawPos + float32(velocity)*50
			if pos < minY {
				pos = minY
			}
			if pos > maxY {
				pos = maxY
			}
			idx := int(math.Round(float64((pos - home(0)) / -pickerWheelItemDIP)))
			selectIdx(idx)
		case ui.PointerCancel:
			if !dragging {
				return
			}
			dragging = false
			idx := int(math.Round(float64((rawPos - home(0)) / -pickerWheelItemDIP)))
			selectIdx(idx)
		}
	}

	root.Children(func() {
		track := ui.Column().Style(
			s.Position(s.Absolute),
			s.Left(0), s.Right(0),
			s.Top(s.Percent(50)),
			ui.LivePose(ui.AnimatedPose{Y: y}),
		)
		track.Children(func() {
			for i := range items {
				idx := i
				row := ui.Row().Style(
					s.Height(pickerWheelItemDIP),
					s.Shrink(0),
					s.Padding(0, pickerWheelPadDIP),
					s.Align(s.Center),
					s.Justify(s.Center),
				)
				row.Children(func() {
					ui.Text(items[idx]).Style(
						s.TextColor(tok.Text),
						s.FontSize(tok.FontSize8),
						s.SingleLine(true),
					)
				})
				row.DragAxis(s.Vertical).OnPointer(onPtr)
				row.OnClick(func() {
					if moved {
						moved = false
						return
					}
					selectIdx(idx)
				})
			}
		})
	})

	// 遮罩与选中行上下边框（画在内容之上，不拦截输入）。
	root.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		topH := (r.H - pickerWheelItemDIP) / 2
		if topH > 0 {
			half := topH / 2
			// 顶：上 1.0 → 中 0.8 → 下 0.6（CSS mask linear-gradient）。
			p.FillGradient(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: half}, ui.LinearGradient{
				From: tok.Background.Alpha(1), To: tok.Background.Alpha(0.8), Angle: 180,
			}, 0)
			p.FillGradient(ui.Rect{X: r.X, Y: r.Y + half, W: r.W, H: topH - half}, ui.LinearGradient{
				From: tok.Background.Alpha(0.8), To: tok.Background.Alpha(0.6), Angle: 180,
			}, 0)
			// 底：上 0.6 → 中 0.8 → 下 1.0。
			by := r.Y + topH + pickerWheelItemDIP
			bh := topH
			p.FillGradient(ui.Rect{X: r.X, Y: by, W: r.W, H: bh / 2}, ui.LinearGradient{
				From: tok.Background.Alpha(0.6), To: tok.Background.Alpha(0.8), Angle: 180,
			}, 0)
			p.FillGradient(ui.Rect{X: r.X, Y: by + bh/2, W: r.W, H: bh - bh/2}, ui.LinearGradient{
				From: tok.Background.Alpha(0.8), To: tok.Background.Alpha(1), Angle: 180,
			}, 0)
		}
		// 中间选中行上下各 1px 边框（mask-middle 的 border-top/bottom）。
		lineY := r.Y + topH
		if lineY >= r.Y && lineY+pickerWheelItemDIP <= r.Y+r.H+1 {
			p.Fill(ui.Rect{X: r.X, Y: lineY, W: r.W, H: 1}, tok.Border, 0)
			p.Fill(ui.Rect{X: r.X, Y: lineY + pickerWheelItemDIP - 1, W: r.W, H: 1}, tok.Border, 0)
		}
	})

	root.DragAxis(s.Vertical).OnPointer(onPtr)
	root.OnKey(func(k ui.KeyEvent) bool {
		switch k.Key {
		case ui.KeyUp:
			selectIdx(clamp(value.Peek()) - 1)
			return true
		case ui.KeyDown:
			selectIdx(clamp(value.Peek()) + 1)
			return true
		case ui.KeyHome:
			selectIdx(0)
			return true
		case ui.KeyEnd:
			selectIdx(n - 1)
			return true
		}
		return false
	})
	ui.Watch(value.Get, func(v, _ int) {
		if n == 0 || dragging {
			return
		}
		y.Set(home(clamp(v)))
	})
	return root
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
