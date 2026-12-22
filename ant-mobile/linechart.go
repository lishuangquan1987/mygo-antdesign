package antmobile

import (
	"fmt"
	"math"
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	uichart "github.com/egoist/mygo/ui/chart"
)

// LineChartPoint 是折线图上的一个数据点：Label 是横轴短标签，FullLabel 是
// 可选的完整标签（用于描述与朗读）；Value 是纵轴数值，Count 是该点背后的
// 记录条数。Count == 0 的点仍参与曲线绘制与选点，但不画数据圆点（与
// habit-mobile 趋势图中「无打卡」的时间桶一致）；只有一个点的系列例外，
// 单点时仍画一个圆点，避免零宽曲线完全不可见。
//
// Value 必须是有限数值；NaN / ±Inf 会按 0 参与绘图与默认描述。负值受支持：
// 纵轴范围取 [min(0, 最小值), max(0, 最大值)] 后按 Nice 刻度规整；纯正数数据
// 仍从 0 起（与 habit 趋势图一致）。
type LineChartPoint struct {
	Label     string
	FullLabel string
	Value     float64
	Count     int
}

// LineChartOption 定制 LineChart。
type LineChartOption func(*lineChartConfig)

// lineChartConfig 是一张折线图解析后的配置。color 为零值表示取当前 Token
// 的 Primary；xTicks 为 nil 表示自动挑选横轴刻度。
type lineChartConfig struct {
	color         s.Color
	hasColor      bool
	heightDIP     float32
	ariaLabel     string
	overview      string
	describePoint func(i int, p LineChartPoint) string
	description   func(selected int) string
	xTicks        []int
	showPeak      bool
	unit          string
	valueFormat   func(float64) string
}

// LineChartColor 覆盖强调色（曲线、面积填充、峰值辅助线 / 峰值圆点、选中
// 叠加层）。默认取当前主题 Token 的 Primary。
func LineChartColor(c s.Color) LineChartOption {
	return func(cfg *lineChartConfig) { cfg.hasColor, cfg.color = true, c }
}

// LineChartHeightDIP 设置整张图的高度（裸 DIP，默认 214）。
func LineChartHeightDIP(dip float32) LineChartOption {
	return func(cfg *lineChartConfig) { cfg.heightDIP = dip }
}

// LineChartAriaLabel 设置绘图区的无障碍朗读名。默认取 Locale.LineChartAria
// （简体中文默认「折线图」）。
func LineChartAriaLabel(label string) LineChartOption {
	return func(cfg *lineChartConfig) { cfg.ariaLabel = label }
}

// LineChartOverview 设置默认无障碍描述中的静态概览：未选点时就是整段
// 描述，选中时按 Locale.LineChartSelectedFormat 与点文案拼接（默认
// 「概览，已选 点文案」）。传了 LineChartDescription 时本项不参与描述。
func LineChartOverview(text string) LineChartOption {
	return func(cfg *lineChartConfig) { cfg.overview = text }
}

// LineChartDescribePoint 给出单个点的文案，用于键盘选点时向读屏器
// Announce，以及默认描述中的选中点部分。未提供时默认文案由
// Locale.LineChartPointFormat / LineChartZeroCountFormat 生成（默认
// 「FullLabel：<value><unit>」，FullLabel 为空则用 Label；Count == 0 时
// 再由 zero-count 格式包一层「（0）」）。默认值随 SetLocale 本地化。
func LineChartDescribePoint(fn func(i int, p LineChartPoint) string) LineChartOption {
	return func(cfg *lineChartConfig) { cfg.describePoint = fn }
}

// LineChartDescription 构建完整的无障碍描述；selected 为当前选中索引，
// 未选中时为 -1。设置后根节点的 Description 直接采用它的返回值；未设置
// 时使用 LineChartOverview 与 LineChartDescribePoint 拼出默认描述。
func LineChartDescription(fn func(selected int) string) LineChartOption {
	return func(cfg *lineChartConfig) { cfg.description = fn }
}

// LineChartXTicks 显式指定横轴刻度对应的点索引。传 nil 使用自动刻度：
// 7 个点全部标注；30 个点取 {0, 5, 10, 15, 20, 25, 29}；12 个点取
// {0, 2, 4, 6, 8, 10}；不足 7 个点全部标注；其余长度在 0..n-1 中均匀
// 取不超过 7 个索引。越界索引会被忽略。
func LineChartXTicks(indices []int) LineChartOption {
	return func(cfg *lineChartConfig) { cfg.xTicks = slices.Clone(indices) }
}

// LineChartShowPeak 控制峰值强调：在首个等于最大正值（max > 0）的点处画
// 一条很淡的竖向辅助线，并在该点 Count > 0 时把它画成放大的圆点。默认开启。
func LineChartShowPeak(b bool) LineChartOption {
	return func(cfg *lineChartConfig) { cfg.showPeak = b }
}

// LineChartUnit 是默认点描述中数值的可选后缀，例如 " min"。
func LineChartUnit(unit string) LineChartOption {
	return func(cfg *lineChartConfig) { cfg.unit = unit }
}

// LineChartValueFormat 设置默认点描述中的数值格式化函数；未提供时使用
// strconv.FormatFloat(v, 'f', -1, 64)。
func LineChartValueFormat(fn func(float64) string) LineChartOption {
	return func(cfg *lineChartConfig) { cfg.valueFormat = fn }
}

// 折线图几何基准（沿用 habit-mobile 趋势图的视觉基线）。这些值属于图表
// 自身几何 / 绘制参数，集中登记，避免在样式调用里散落裸数字。
const (
	lineChartDefaultHeightDIP = float32(214)
	lineChartLeftPad          = float32(0.055)
	lineChartRightPad         = float32(0.045)
	lineChartGridWidth        = float32(1)
	lineChartAreaAlpha        = float32(0.13)
	lineChartLineWidth        = float32(2.5)
	lineChartPeakGuideWidth   = float32(1)
	lineChartPeakGuideAlpha   = float32(0.18)
	lineChartPeakRingRadius   = float32(5)
	lineChartPeakRingDIP      = float32(10)
	lineChartPeakDotRadius    = float32(3.5)
	lineChartPeakDotDIP       = float32(7)
	lineChartDotRingRadius    = float32(3.5)
	lineChartDotRingDIP       = float32(7)
	lineChartDotRadius        = float32(2.3)
	lineChartDotDIP           = float32(4.6)
	lineChartSelLineWidth     = float32(1)
	lineChartSelLineAlpha     = float32(0.4)
	lineChartSelRingDIP       = float32(16)
	lineChartSelRingRadius    = float32(8)
	lineChartSelRingOffset    = float32(8)
	lineChartSelRingBorder    = float32(3)
)

// LineChart 绘制一张平滑面积折线图：横向网格线、淡面积填充、圆润折线、
// Count > 0 的数据点与峰值强调；选点时叠加竖向指示线和圆环。点按、拖动
// 或鼠标划过绘图区会选中最近的点；聚焦后可用 ← / → 逐点移动、Home / End
// 到首尾、Enter / Space 开始选点、Esc 清除，键盘选点会向读屏器朗读该点。
//
// selected 保存选中索引，未选中为 -1；为 nil 时 panic。points 为空时返回
// 空的 ui.Box()。根节点暴露 RoleImage 与朗读名，Description 随选中点动态
// 更新。
//
// 文案默认取自 Locale（LineChartAria / LineChartPointFormat /
// LineChartZeroCountFormat / LineChartSelectedFormat），可经选项整体或逐项
// 覆盖，便于业务侧本地化（habit-mobile 用 LineChartDescription 保留原有
// 中文措辞）：
//
//	selected := ui.NewSignal(-1)
//	LineChart(selected, points,
//		LineChartAriaLabel("Weekly minutes"),
//		LineChartOverview("Weekly minutes trend."),
//		LineChartDescribePoint(func(i int, p LineChartPoint) string { ... }),
//		LineChartUnit(" min"),
//	)
//
// 本控件是从 habit-mobile 趋势图抽取的 ant-mobile 本地扩展（antd-mobile
// 没有折线图组件）。
func LineChart(selected *ui.Signal[int], points []LineChartPoint, opts ...LineChartOption) ui.Element {
	if selected == nil {
		panic("antmobile.LineChart: selected signal must not be nil")
	}
	cfg := lineChartConfig{
		heightDIP: lineChartDefaultHeightDIP,
		showPeak:  true,
	}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	if cfg.heightDIP <= 0 {
		cfg.heightDIP = lineChartDefaultHeightDIP
	}
	if len(points) == 0 {
		return ui.Box()
	}
	lc := loc()
	fallback := DefaultLocale()
	lineChartText := func(v, def string) string {
		if v != "" {
			return v
		}
		return def
	}
	if cfg.ariaLabel == "" {
		cfg.ariaLabel = lineChartText(lc.LineChartAria, fallback.LineChartAria)
	}
	pointFormat := lineChartText(lc.LineChartPointFormat, fallback.LineChartPointFormat)
	zeroCountFormat := lineChartText(lc.LineChartZeroCountFormat, fallback.LineChartZeroCountFormat)
	selectedFormat := lineChartText(lc.LineChartSelectedFormat, fallback.LineChartSelectedFormat)

	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	accent := tok.Primary
	if cfg.hasColor {
		accent = cfg.color
	}
	formatValue := cfg.valueFormat
	if formatValue == nil {
		formatValue = func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	}
	pts := slices.Clone(points)
	for i := range pts {
		if math.IsNaN(pts[i].Value) || math.IsInf(pts[i].Value, 0) {
			pts[i].Value = 0
		}
	}
	n := len(pts)

	// 横向位置：两侧留少量空白，最后一个点不会贴边；只有一个点时居中。
	xAt := func(i int) float32 {
		if n <= 1 {
			return 0.5
		}
		return lineChartLeftPad + (1-lineChartLeftPad-lineChartRightPad)*float32(i)/float32(n-1)
	}
	fracs := make([]float32, n)
	for i := range fracs {
		fracs[i] = xAt(i)
	}

	// 纵轴范围与峰值：峰值取首个 Value == max 且 max > 0 的点（与 habit 一致）。
	// 负值也纳入范围；纯正数仍以 0 为下限（与旧习惯一致）。
	minValue, maxValue := pts[0].Value, pts[0].Value
	for _, p := range pts[1:] {
		if p.Value < minValue {
			minValue = p.Value
		}
		if p.Value > maxValue {
			maxValue = p.Value
		}
	}
	peakIdx := -1
	if cfg.showPeak && maxValue > 0 {
		for i, p := range pts {
			if p.Value == maxValue {
				peakIdx = i
				break
			}
		}
	}
	lo, hi := minValue, maxValue
	if lo > 0 {
		lo = 0
	}
	if hi < 0 {
		hi = 0
	}
	if hi == lo {
		hi = lo + 1
	}
	y := uichart.NewLinear(lo, hi).Nice(4)
	yTicks := y.Ticks(4)

	// describePoint 是一条数据点的读屏 / 描述文案。
	describePoint := func(i int) string {
		p := pts[i]
		if cfg.describePoint != nil {
			return cfg.describePoint(i, p)
		}
		name := p.FullLabel
		if name == "" {
			name = p.Label
		}
		text := fmt.Sprintf(pointFormat, name, formatValue(p.Value), cfg.unit)
		if p.Count == 0 {
			text = fmt.Sprintf(zeroCountFormat, text)
		}
		return text
	}
	sel := selected
	// selectPoint 选中某一点；announce 只在键盘操作时为 true。
	selectPoint := func(i int, announce bool) {
		if i < 0 || i >= n {
			return
		}
		if sel.Peek() == i {
			return
		}
		sel.Set(i)
		if announce {
			c.Announce(describePoint(i))
		}
	}

	tickIdx := cfg.xTicks
	if tickIdx == nil {
		tickIdx = lineChartAutoTicks(n)
	}
	xTicks := make([]uichart.Tick, 0, len(tickIdx))
	for _, i := range tickIdx {
		if i < 0 || i >= n {
			continue
		}
		xTicks = append(xTicks, uichart.Tick{At: xAt(i), Value: float64(i), Label: pts[i].Label})
	}

	axes := uichart.Axes{
		Left:   yTicks,
		Bottom: xTicks,
		Gap:    dip8,
		Label: func(side uichart.Side, t uichart.Tick) {
			ui.Text(t.Label).Style(s.FontSize(tok.FontSize2), s.TextColor(tok.Weak), s.NoWrap(true))
		},
	}
	plot := uichart.Plot(axes, func(area ui.Element) {
		area.Draw(func(p *ui.Painter, r ui.Rect) {
			// 横向网格线（每个 y 刻度）。
			for _, tick := range yTicks {
				gy := uichart.Y(r, tick.At)
				p.Line(r.X, gy, r.X+r.W, gy, lineChartGridWidth, tok.Border)
			}
			// 峰值辅助竖线（很淡），帮助对齐最高点与横轴。
			if peakIdx >= 0 {
				mx := uichart.X(r, xAt(peakIdx))
				p.Line(mx, r.Y, mx, r.Y+r.H, lineChartPeakGuideWidth, accent.Alpha(lineChartPeakGuideAlpha))
			}
			xs := make([]float32, n)
			ys := make([]float32, n)
			for i, pt := range pts {
				xs[i] = xAt(i)
				ys[i] = y.At(pt.Value)
			}
			// 面积淡填 + 平滑折线。
			p.FillPath(uichart.Area(r, xs, nil, ys, uichart.CurveMonotone), accent.Alpha(lineChartAreaAlpha))
			p.StrokePath(uichart.Line(r, xs, ys, uichart.CurveMonotone), lineChartLineWidth, accent)
			// 数据点：有记录的桶才画圆点；峰值点稍大并加背景色描边。
			for i, pt := range pts {
				if pt.Count == 0 && n > 1 {
					continue
				}
				cx, cy := uichart.X(r, xs[i]), uichart.Y(r, ys[i])
				if i == peakIdx {
					p.Fill(ui.Rect{X: cx - lineChartPeakRingRadius, Y: cy - lineChartPeakRingRadius, W: lineChartPeakRingDIP, H: lineChartPeakRingDIP}, tok.Background, lineChartPeakRingRadius)
					p.Fill(ui.Rect{X: cx - lineChartPeakDotRadius, Y: cy - lineChartPeakDotRadius, W: lineChartPeakDotDIP, H: lineChartPeakDotDIP}, accent, lineChartPeakDotRadius)
				} else {
					p.Fill(ui.Rect{X: cx - lineChartDotRingRadius, Y: cy - lineChartDotRingRadius, W: lineChartDotRingDIP, H: lineChartDotRingDIP}, tok.Background, lineChartDotRingRadius)
					p.Fill(ui.Rect{X: cx - lineChartDotRadius, Y: cy - lineChartDotRadius, W: lineChartDotDIP, H: lineChartDotDIP}, accent, lineChartDotRadius)
				}
			}
		})

		// 选点叠加层：竖向指示线 + 加大的圆点（随 selected 重建）。
		area.Children(func() {
			ui.Dynamic(func() {
				i := sel.Get()
				if i < 0 || i >= n {
					return
				}
				fx := xAt(i)
				fy := y.At(pts[i].Value)
				ui.Box().Style(
					s.Position(s.Absolute),
					s.Left(s.Percent(100*fx)), s.Top(0), s.Bottom(0), s.Width(lineChartSelLineWidth),
					s.Background(accent.Alpha(lineChartSelLineAlpha)),
				)
				ui.Box().Style(
					s.Position(s.Absolute),
					s.Width(lineChartSelRingDIP), s.Height(lineChartSelRingDIP), s.Radius(lineChartSelRingRadius),
					s.Left(s.Percent(100*fx)), s.Top(s.Percent(100*(1-fy))),
					s.MarginLeft(-lineChartSelRingOffset), s.MarginTop(-lineChartSelRingOffset),
					s.Background(tok.Background), s.BorderWidth(lineChartSelRingBorder), s.BorderColor(accent),
				)
			})
		})

		// 点按 / 拖动：选最近的桶；离开后保留选择，方便读数和截图。
		area.OnPointer(func(ev ui.PointerEvent) {
			if ev.Button != 0 || (ev.Kind != ui.PointerPress && ev.Kind != ui.PointerMove) {
				return
			}
			if w := area.Bounds().W; w > 0 {
				if i := uichart.Nearest(fracs, ev.X/w); i >= 0 {
					selectPoint(i, false)
				}
			}
		})
		// 纯悬停移动只会走 OnPointerMove（OnPointer 只收到按下与按住后的
		// 移动），所以这里补上划过选点，语义与「点按 / 拖动 / 划过」一致。
		area.OnPointerMove(func(x, _ float32) {
			if w := area.Bounds().W; w > 0 {
				if i := uichart.Nearest(fracs, x/w); i >= 0 {
					selectPoint(i, false)
				}
			}
		})
		// 键盘读数：← → 逐点移动，Home / End 到首尾，Esc 清除，Enter / Space 开始选点。
		area.Focusable().OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 {
				return false
			}
			cur := sel.Peek()
			if cur < 0 || cur >= n {
				cur = -1
			}
			switch k.Key {
			case ui.KeyRight:
				if cur < 0 {
					selectPoint(0, true)
				} else if cur < n-1 {
					selectPoint(cur+1, true)
				}
				return true
			case ui.KeyLeft:
				if cur < 0 {
					selectPoint(n-1, true)
				} else if cur > 0 {
					selectPoint(cur-1, true)
				}
				return true
			case ui.KeyHome:
				selectPoint(0, true)
				return true
			case ui.KeyEnd:
				selectPoint(n-1, true)
				return true
			case ui.KeyEnter, ui.KeySpace:
				if cur < 0 {
					selectPoint(0, true)
				}
				return true
			case ui.KeyEscape:
				if cur < 0 {
					return false
				}
				sel.Set(-1)
				return true
			}
			return false
		})
		area.Role(ui.RoleImage).Label(cfg.ariaLabel)
		if cfg.description != nil {
			area.Description(func() string {
				i := sel.Get()
				if i < 0 || i >= n {
					i = -1
				}
				return cfg.description(i)
			})
		} else {
			area.Description(func() string {
				i := sel.Get()
				if i >= 0 && i < n {
					if cfg.overview == "" {
						return describePoint(i)
					}
					return fmt.Sprintf(selectedFormat, cfg.overview, describePoint(i))
				}
				return cfg.overview
			})
		}
	})
	plot.Style(s.Width(s.Fill), s.Height(cfg.heightDIP))
	return plot
}

// lineChartAutoTicks 返回自动横轴刻度的点索引：7 / 30 / 12 个点沿用 habit
// 趋势图的固定刻度，其余长度全部标注（<= 7）或均匀取至多 7 个。
func lineChartAutoTicks(n int) []int {
	switch n {
	case 7:
		return []int{0, 1, 2, 3, 4, 5, 6}
	case 30:
		return []int{0, 5, 10, 15, 20, 25, 29}
	case 12:
		return []int{0, 2, 4, 6, 8, 10}
	}
	if n <= 7 {
		out := make([]int, n)
		for i := range out {
			out[i] = i
		}
		return out
	}
	const maxTicks = 7
	out := make([]int, 0, maxTicks)
	for i := 0; i < maxTicks; i++ {
		idx := int(math.Round(float64(i) * float64(n-1) / float64(maxTicks-1)))
		if len(out) == 0 || idx != out[len(out)-1] {
			out = append(out, idx)
		}
	}
	return out
}
