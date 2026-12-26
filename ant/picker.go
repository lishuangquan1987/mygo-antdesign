package ant

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// pickerCellColorMotion 对齐 antd date-picker/style/panel.js:478-497：
// time-panel-cell-inner 的 background-color 200ms（未写 timing-function → CSS
// 默认 ease）。本库 TimeInput 的小时 / 分钟选项在选中底与悬停底间切换；
// 同时复用于时钟后缀按钮的 hover 背景：picker suffix 声明 opacity/color
// motionDurationMid（date-picker/style/index.js:156-164，200ms CSS ease）。
var pickerCellColorMotion = ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}

// DateInput 日期选择框（antd DatePicker）。date 由调用方以信号持有（v2）：
// 选项复用 ControlOption（Size / Disabled / OnChange / AriaLabel / Invalid 与
// Warning 生效；Loading / Placeholder / AllowClear / OnSubmit 不生效）。
// InputReadOnly 半生效：原生外框进入只读（键盘不可改值），但点击仍会弹出的
// 原生选择层不受 ReadOnly 拦截（Enter 不产生 Submitted，占位文字由原生按
// 日期格式绘制）：
//
//	birthday := ui.NewSignal(time.Time{})
//	ant.DateInput(birthday, ant.OnChange(app.validate))
func DateInput(date *ui.Signal[time.Time], opts ...ControlOption) ui.Element {
	return wrapPicker(func() ui.Element { return ui.DateInput(date) }, opts)
}

// TimeInput 时间选择框（antd TimePicker）：MyGo 原生 ui.TimeInput 的分段输入
// 之上增加 antd 式下拉时间面板。tm 由调用方以信号持有；共享选项的生效范围
// 同 DateInput（Size / Disabled / OnChange / AriaLabel / Invalid 与 Warning）：
//
//	start := ui.NewSignal(time.Time{})
//	ant.TimeInput(start, ant.Disabled(true))
//
// 交互：
//   - 分段输入保持原生行为：点小时 / 分钟段后键入数字、↑↓ 步进、←→ 换段；
//   - 字段右侧的时钟按钮（可 Tab 聚焦，Enter/Space 打开）展开下拉面板：
//     左侧小时 00–23、右侧分钟 00–59 两列可滚动列表；
//   - 点小时更新小时并保持面板打开；点分钟更新分钟、提交并关闭；
//   - 面板打开时焦点在小时列表：↑↓ 调小时（保持打开），→ 或 Enter 移到分钟
//     列表，↑↓ 调分钟，Enter 或 Esc 关闭；← 从分钟列回到小时列；
//   - 面板为 listbox + option（含选中态）语义；时钟按钮对读屏报 expanded。
//
// 数值每次真实变化（包括面板选择）触发 OnChange；Disabled / InputReadOnly 时
// 不提供时钟按钮，也不修改值。零值 tm 首次选择时刻时以当天日期承载时分（不
// 再停留在 0001-01-01），保持原始时区与秒；非零值保留日期、秒与位置。
func TimeInput(tm *ui.Signal[time.Time], opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{size: internal.SizeMiddle}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)
	open := ui.NewSignal(false)
	height := internal.ControlHeight(t, cfg.size)
	widthAttr := s.Width(t.Space(56))
	if sc := buildScopeOf(t); sc != nil && sc.form != nil && sc.form.layout == FormLayoutInline {
		widthAttr = s.Width(s.Fill)
	}
	// 外层盒子作为 Popover 的锚点（与字段同宽同高）；原生分段输入填满它，
	// 时钟按钮绝对定位叠在右端空白处，不挤占小时 / 分钟 / AM-PM 分段。
	outer := ui.Box().Style(widthAttr, s.Height(height))
	var clock ui.Element
	outer.Children(func() {
		// TimeInput 的每个分段自带原生焦点 pill/ring（键盘 Tab 可见），
		// 这里只接 outlined 边框的 hover/focus 过渡，不再叠加外框 2px halo。
		pick := wrapPickerWidth(func() ui.Element { return ui.TimeInput(tm) }, opts, 56, false)
		pick.Style(s.Width(s.Fill), s.Height(s.Fill))
		if cfg.disabled || cfg.readonly {
			return
		}
		clock = ui.ButtonBase().Style(
			s.Width(t.Space(7)),
			s.Height(t.Space(7)),
			s.Padding(0),
			s.Radius(t.Radius),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Attach(s.AnchorRight, s.AnchorRight),
			s.Margin(0, t.Space(1), 0, 0),
			s.Hover(s.Background(internal.FillSecondary(t))),
			ui.Animate(&ui.Transition{Animation: pickerCellColorMotion, Colors: true}),
		).Label(timePickerTriggerLabel(cfg))
		clock.Children(func() {
			Icon(iconClockCircle, IconSizeDIP(t.Space(4)), IconColor(internal.TextTertiary(t)))
		})
		clock.Expanded(open.Get)
		clock.OnClick(func() {
			open.Set(!open.Peek())
		})
	})
	if cfg.disabled || cfg.readonly {
		return outer
	}

	// setTime 修改时分并保持/提交：真实变化才写信号、回调 OnChange（选中同一
	// 时刻不重复回调，但分钟列点击仍会关闭面板）。零值以当天日期承载时刻。
	setTime := func(hour, minute int, close bool) {
		cur := tm.Peek()
		if !cur.IsZero() && cur.Hour() == hour && cur.Minute() == minute {
			if close {
				open.Set(false)
			}
			return
		}
		base := cur
		sec, nsec := cur.Second(), cur.Nanosecond()
		if base.IsZero() {
			base = time.Now()
			sec, nsec = 0, 0
		}
		next := time.Date(base.Year(), base.Month(), base.Day(), hour, minute, sec, nsec, base.Location())
		tm.Set(next)
		if close {
			open.Set(false)
		}
		if cfg.onChg != nil {
			cfg.onChg()
		}
	}

	ui.PopoverBase(outer, open, func(panel ui.Element) {
		// antd TimePicker 面板走 slide-up/slide-down（200ms，入场 EaseOutQuint /
		// 退场 EaseInQuint），不是 zoom-big（date-picker/style/index.js:445）。
		internal.PopupPanelSlide(t, panel)
		// 面板内容：两列（小时 / 分钟）。每列是可聚焦的 listbox，选项为
		// RoleOption + 选中态；选项本身不占 Tab 位（键盘在列内用 ↑↓ 调整）。
		box := ui.Column().Style(s.Width(t.Space(38)), s.Padding(t.Space(2)), s.Gap(t.Space(1)))
		buildColumn := func(label string, n int, isHour bool) (ui.Element, []ui.Element) {
			var opts []ui.Element
			scroll := ui.ScrollView().Style(
				s.Width(t.Space(15)),
				s.MaxHeight(t.Space(40)),
				s.Shrink(1),
			).Role(ui.RoleListBox).Label(label).Focusable()
			scroll.Children(func() {
				list := ui.Column().Style(s.Width(s.Fill), s.Gap(0))
				list.Children(func() {
					for i := 0; i < n; i++ {
						idx := i
						item := ui.Box().Style(
							s.Width(s.Fill),
							s.Height(internal.ControlHeight(t, cfg.size)),
							s.Padding(0, t.Space(2)),
							s.Radius(internal.ControlRadius(t, cfg.size)),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.Dynamic(func() s.Attr {
								cur := tm.Get()
								active := cur.Minute()
								if isHour {
									active = cur.Hour()
								}
								if active == idx {
									return s.Of(s.Background(SelectionBg(t)))
								}
								// antd time cell hoverBg = controlItemBgHover =
								// colorFillTertiary（SurfaceHover #f5f5f5），不是 FillSecondary。
								return s.Of(s.Hover(s.Background(t.SurfaceHover)))
							}),
							ui.Animate(&ui.Transition{Animation: pickerCellColorMotion, Colors: true}),
						).Role(ui.RoleOption).Label(fmt.Sprintf("%02d", idx)).AccessSelected(func() bool {
							if isHour {
								return tm.Get().Hour() == idx
							}
							return tm.Get().Minute() == idx
						})
						item.Children(func() {
							ui.Text(fmt.Sprintf("%02d", idx)).Style(
								s.TextColor(t.Text),
								s.FontSize(internal.ControlFont(t, cfg.size)),
								s.SingleLine(true),
							)
						})
						item.OnClick(func() {
							cur := tm.Peek()
							if isHour {
								setTime(idx, cur.Minute(), false)
							} else {
								setTime(cur.Hour(), idx, true)
							}
						})
						opts = append(opts, item)
					}
				})
			})
			return scroll, opts
		}
		var hourBox, minuteBox ui.Element
		var hourOpts, minuteOpts []ui.Element
		box.Children(func() {
			row := ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Start))
			row.Children(func() {
				hourBox, hourOpts = buildColumn("HH", 24, true)
				minuteBox, minuteOpts = buildColumn("MM", 60, false)
			})
		})
		// ActiveDescendant 始终指向两列当前选中项（供读屏在列表内定位）。
		syncActive := func() {
			cur := tm.Peek()
			if h := cur.Hour(); h >= 0 && h < len(hourOpts) {
				hourBox.ActiveDescendant(hourOpts[h])
			}
			if m := cur.Minute(); m >= 0 && m < len(minuteOpts) {
				minuteBox.ActiveDescendant(minuteOpts[m])
			}
		}
		// reveal 让选中项滚到列中可见处（面板打开时即定位到当前时间；键盘改值
		// 时跟随，只滚这一列，不带动外层页面）。直接算行高/视口高并 ScrollTo，
		// 不依赖首帧尚未布局完成的元素几何。
		reveal := func() {
			cur := tm.Peek()
			rowH := internal.ControlHeight(t, cfg.size)
			viewH := t.Space(40)
			scrollTo := func(box ui.Element, idx, count int) {
				off := float32(idx)*rowH - (viewH-rowH)/2
				if maxOff := float32(count)*rowH - viewH; off > maxOff {
					off = maxOff
				}
				if off < 0 {
					off = 0
				}
				box.ScrollTo(0, off)
			}
			scrollTo(hourBox, cur.Hour(), 24)
			scrollTo(minuteBox, cur.Minute(), 60)
		}
		// 两列共用同一套按键规则：↑↓ 调值，←→（或 ENTER 在小小时列）换列，
		// 分钟列 ENTER / 任一列 ESC 关闭。按键只在本列 listbox 聚焦时到达。
		keyFn := func(isHour bool) func(ui.KeyEvent) bool {
			return func(k ui.KeyEvent) bool {
				if k.Mods != 0 {
					return false
				}
				cur := tm.Peek()
				h, m := cur.Hour(), cur.Minute()
				switch k.Key {
				case ui.KeyUp, ui.KeyDown:
					step := -1
					if k.Key == ui.KeyDown {
						step = 1
					}
					if isHour {
						h = (h + step + 24) % 24
						setTime(h, m, false)
					} else {
						m = (m + step + 60) % 60
						setTime(h, m, false)
					}
					syncActive()
					reveal()
					return true
				case ui.KeyLeft:
					if !isHour {
						hourBox.Focus(ui.FocusOptions{PreventScroll: true})
					}
					return true
				case ui.KeyRight:
					if isHour {
						minuteBox.Focus(ui.FocusOptions{PreventScroll: true})
					}
					return true
				case ui.KeyEnter:
					if isHour {
						minuteBox.Focus(ui.FocusOptions{PreventScroll: true})
					} else {
						open.Set(false)
					}
					return true
				case ui.KeyEscape:
					open.Set(false)
					return true
				}
				return false
			}
		}
		hourBox.OnKey(keyFn(true)).AutoFocus()
		minuteBox.OnKey(keyFn(false))
		syncActive()
		// 首帧构建时列表还没布局，直接 ScrollTo 会被夹到 0；排到一两帧之后
		// （第一次让列表完成布局，第二次按已确定的滚动范围滚到当前选中项）。
		// 不依赖弹层入场缩放的中间几何，面板打开后随即定位到当前时分。
		c.After(16*time.Millisecond, func() {
			c.After(16*time.Millisecond, reveal)
		})
	})
	return outer
}

// timePickerTriggerLabel 时钟按钮的可访问名：显式标签（AriaLabel / FormItem
// 标签）优先，没有时用通用的「请选择」；不新增 Locale 字段（1.0 冻结面不动）。
func timePickerTriggerLabel(cfg *controlConfig) string {
	if cfg.label != "" {
		return cfg.label
	}
	return loc().SelectPlaceholder
}

// iconClockCircle 时钟图标（antd ClockCircleOutlined），仅用于 TimeInput 的
// 面板触发按钮；随 IconColor 取主题色，不另生成图标基线。
const iconClockCircle = `<?xml version="1.0" standalone="no"?><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1024 1024" fill="currentColor"><path d="M512 64C264.6 64 64 264.6 64 512s200.6 448 448 448 448-200.6 448-448S759.4 64 512 64zm0 820c-205.4 0-372-166.6-372-372s166.6-372 372-372 372 166.6 372 372-166.6 372-372 372z"/><path d="M686.7 638.6L544.1 535.5V288c0-4.4-3.6-8-8-8h-48c-4.4 0-8 3.6-8 8v275.3c0 2.6 1.2 5 3.3 6.5l165.4 120.6c3.6 2.6 8.6 1.9 11.2-1.7l28.6-39c2.6-3.6 1.9-8.6-1.7-11.2z"/></svg>`

// DateRangeInput 日期范围输入（MyGo 1.0 新增原生控件 ui.DateRangeInput）：单输入框
// + 双月范围日历弹层，点击框展开日历，依次点两天完成选择，选中区间自动写入 r
// （*ui.Signal[ui.DateRange]）。选项与 DateInput 一致（Size / Disabled / OnChange /
// AriaLabel / Invalid 与 Warning 生效；Placeholder 由 MyGo 按区域文案绘制）：
//
//	range := ui.NewSignal(ui.DateRange{Start: from, End: to})
//	ant.DateRangeInput(range, ant.AriaLabel("订单日期"))
func DateRangeInput(r *ui.Signal[ui.DateRange], opts ...ControlOption) ui.Element {
	return wrapPickerWidth(func() ui.Element { return ui.DateRangeInput(r) }, opts, 76, true)
}

// RangeCalendar 日期范围日历（MyGo 1.0 新增原生控件 ui.RangeCalendar）：常驻展示
// 月历并选择起止两天，写出 r；可选显示月份数（RangeCalendarMonths）与选完回调：
//
//	range := ui.NewSignal(ui.DateRange{})
//	ant.RangeCalendar(range, ant.RangeCalendarMonths(2))
func RangeCalendar(r *ui.Signal[ui.DateRange], opts ...RangeCalendarOption) ui.Element {
	cfg := &rangeCalendarConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	// 与 Calendar 一致：用内容宽度的 Row 收拢原生 RangeCalendar。原生的
	// 翻月箭头是 Left:0 / Right:0 的绝对定位行，直接放进 Fill 父容器会把
	// 下一月箭头撑到卡片最右（远离两个月网格）。Row 不设 Fill 时宽度回到内容宽。
	row := ui.Row()
	row.Children(func() {
		el := ui.RangeCalendar(r)
		if cfg.months > 0 {
			el = el.Months(cfg.months)
		}
		if cfg.onChoose != nil {
			el.OnChoose(cfg.onChoose)
		}
	})
	return row
}

// RangeCalendarOption 定制 RangeCalendar。
type RangeCalendarOption func(*rangeCalendarConfig)

type rangeCalendarConfig struct {
	months   int
	onChoose func(ui.DateRange)
}

// RangeCalendarMonths 并排显示的月份数（1–3，默认 1）。
func RangeCalendarMonths(n int) RangeCalendarOption {
	return func(c *rangeCalendarConfig) { c.months = n }
}

// RangeCalendarOnChoose 选完一个完整区间后的回调（收到刚写入 r 的范围）。
func RangeCalendarOnChoose(fn func(ui.DateRange)) RangeCalendarOption {
	return func(c *rangeCalendarConfig) { c.onChoose = fn }
}

// DateRangePicker 日期范围选择（antd RangePicker 的轻量实现）：两个日期
// 输入框并排、中缝箭头分隔，start > end 时自动交换起止。opts 同时作用于两端
// （AriaLabel / Size / Disabled / OnChange / Invalid 与 Warning 两端相同，任一端
// 变化都触发 OnChange；Placeholder 暂不生效）：
//
//	from, to := ui.NewSignal(time.Time{}), ui.NewSignal(time.Time{})
//	ant.DateRangePicker(from, to, ant.OnChange(app.query))
//
// 任一端为零值表示尚未选完，调用方用 time.Time.IsZero() 判断；两端都
// 非零时 OnChange 回调里即可拿到完整范围（回调前已完成起止交换）。
func DateRangePicker(start, end *ui.Signal[time.Time], opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{size: internal.SizeMiddle}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)
	row := ui.Row().Style(s.Align(s.Center), s.Gap(t.Space(1)), s.Height(internal.ControlHeight(t, cfg.size)))
	// 任一端由用户改动后：先保证起止有序，再把（用户传入的）OnChange 包进去。
	// 这里给两端共同追加最后一个选项，覆盖 cc.onChg 为「排序 + 原回调」。
	rangeOpts := make([]ControlOption, 0, len(opts)+1)
	rangeOpts = append(rangeOpts, opts...)
	rangeOpts = append(rangeOpts, func(cc *controlConfig) {
		cc.onChg = func() {
			if cfg.disabled {
				return
			}
			if a, b := start.Peek(), end.Peek(); !a.IsZero() && !b.IsZero() && a.After(b) {
				start.Set(b)
				end.Set(a)
			}
			if cfg.onChg != nil {
				cfg.onChg()
			}
		}
	})
	row.Children(func() {
		wrapPicker(func() ui.Element { return ui.DateInput(start) }, rangeOpts)
		ui.Text("→").Style(s.TextColor(s.Palette.TextMuted), s.FontSize(internal.ControlFont(t, cfg.size)))
		wrapPicker(func() ui.Element { return ui.DateInput(end) }, rangeOpts)
	})
	// 程序写入（含初始值）倒挂时也自动交换：Watch 的 apply 允许写信号；
	// 交换后下一次计算已有序，自然停止。
	ui.Watch(func() [2]time.Time {
		return [2]time.Time{start.Get(), end.Get()}
	}, func(cur, _ [2]time.Time) {
		if !cur[0].IsZero() && !cur[1].IsZero() && cur[0].After(cur[1]) {
			start.Set(cur[1])
			end.Set(cur[0])
		}
	})
	return row
}

// wrapPicker 统一的日期/时间包装：原语自带边框与弹出交互，这里对齐
// antd 的控件高度、字号与圆角，并接上通用选项。
func wrapPicker(build func() ui.Element, opts []ControlOption) ui.Element {
	return wrapPickerWidth(build, opts, 56, true)
}

// wrapPickerWidth 同 wrapPicker，widthUnits 为自然宽度（主题单位数；默认 56 即
// 224px，日期范围单框更长故用 76 即 304px）；focusHalo 控制聚焦时是否叠加
// 外框 2px shadow（TimeInput 为 false，保留分段原生 pill/ring 避免双环）。
func wrapPickerWidth(build func() ui.Element, opts []ControlOption, widthUnits float32, focusHalo bool) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{size: internal.SizeMiddle}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)
	// 日期/时间选择器给一个 antd 常用的自然宽度（224px），不再被父容器
	// 拉满整卡；需要满宽时调用方再 .Style(s.Width(s.Fill)) 覆盖。
	// 行内 Form（FormLayoutInline）的控件列固定为 40 单位（160px）：picker 的
	// 224px 自然宽会溢出该列，被后面的按钮盖住。行内布局里改为填满自己的列；
	// 其余布局保留 antd 常见的自然宽度（DateInput/TimeInput 224px）。
	widthAttr := s.Width(t.Space(widthUnits))
	if sc := buildScopeOf(t); sc != nil && sc.form != nil && sc.form.layout == FormLayoutInline {
		widthAttr = s.Width(s.Fill)
	}
	// 日期 / 时间选择器在 antd 6.7.2 与 Input 同为 outlined 变体：
	// date-picker/style/index.js:94 root transition border / box-shadow /
	// background-color 200ms（默认 CSS ease）；input/style/variants.js:25-39
	// hover 只换 border（hoverBorderColor）并保持白底，:focus-within 换
	// activeBorderColor=primary + activeShadow=controlOutline。此前这三个
	// wrapper 只继承 MyGo DateInput 的 buttonStyle：hover 变灰底、DateInput
	// 的原生即时 focus ring 颜色偏深且无过渡，TimeInput 则只有硬切主色边。
	inv := formItemInvalidSnapshot()
	invalid := inv.staticForStyle()
	bg, border, _ := inputFrameColors(t, cfg, invalid)
	attrs := []s.Attr{
		widthAttr,
		s.Height(internal.ControlHeight(t, cfg.size)),
		s.FontSize(internal.ControlFont(t, cfg.size)),
		s.Radius(t.Radius),
		s.Background(bg),
		s.BorderWidth(1),
		s.BorderColor(border),
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS},
			Colors:    true,
			Shadow:    true,
		}),
	}
	if !cfg.disabled {
		// MyGo 原生 DateInput 的 buttonStyle 自带 Hover(SurfaceHover)，antd
		// picker hover 背景仍是容器色；只覆盖 Background，边框 hover 交回
		// inputFocusRing 的互斥 When 层（见其注释）。
		attrs = append(attrs, s.Hover(s.Background(bg)))
	}
	if cfg.disabled {
		// antd 禁用：浅灰底（colorBgContainerDisabled）+ colorTextDisabled，与 TextInput 一致。
		attrs = append(attrs, s.TextColor(internal.TextDisabled(t)))
	}
	el := build().Style(attrs...)
	el = el.FocusRing(false)
	if !cfg.disabled {
		if focusHalo {
			inputFocusRing(el, t, cfg)
		} else {
			inputFocusBorder(el, t, cfg)
		}
	}
	el = bindFormInvalidInput(el, t, cfg, inv)
	if cfg.label != "" {
		el.Label(cfg.label)
	}
	if cfg.disabled {
		// 关闭 MyGo 的 50% 自动淡化：禁用配色已在上面按 antd token 显式绘制。
		el = el.Disabled(true).DimDisabled(false)
	}
	if cfg.readonly {
		el = el.ReadOnly(true)
	}
	// 日期 / 时间原语在用户改动后触发 OnChange（userChanged）；guard 后调 cfg.onChg。
	fireInputEvents(el, cfg)
	return el
}
