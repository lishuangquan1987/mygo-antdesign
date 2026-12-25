package antmobile

import (
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Picker / PickerView / DatePicker / DatePickerView
// （antd-mobile v5.43.0 换肤，docs/design/16 §6.5）。
//
// 布局对齐 antd-mobile picker.css / picker-view.css：
// Picker 总高 300（顶部 cancel / title / confirm 头部 + 下方填满的滚轮区），
// PickerView 为 240 高纯滚轮；滚轮由 pickerWheel 按 picker-view.css 精确绘制
// （行高 34、字号 16、上下背景渐变遮罩与选中行上下 1px 边框）。

// PickerColumn 一列滚轮的选项。
type PickerColumn struct {
	// Options 本列选项（按序）。
	Options []string
}

// PickerOption 定制选择器。
type PickerOption func(*pickerConfig)

type pickerConfig struct {
	title          string
	label          string
	columns        [][]string
	onSelect       func(values []int)
	onClose        func()
	loading        bool
	loadingContent func() ui.Element
}

// PickerColumns 设置多列滚轮（每列的选项；设置后 options 参数被忽略，
// 第一列绑定 selected、其余列内部持有，确定回调返回各列选中索引）。
func PickerColumns(cols []PickerColumn) PickerOption {
	return func(c *pickerConfig) { c.columns = columnsOf(cols) }
}

// PickerTitle 弹层标题。
func PickerTitle(text string) PickerOption { return func(c *pickerConfig) { c.title = text } }

// PickerAriaLabel 滚轮列的无障碍朗读名（单列直接使用；多列时第 2 列起追加
// " 2" / " 3" 序号；未设置时回退用 PickerTitle）。DatePicker 自带年 / 月 / 日
// 朗读名，不读本项。
func PickerAriaLabel(label string) PickerOption { return func(c *pickerConfig) { c.label = label } }

// PickerOnSelect 选择回调（参数为各列选中索引）：Picker 在确定时回调；
// PickerView 无确定按钮，在任一列选择变化时回调。
func PickerOnSelect(fn func(values []int)) PickerOption {
	return func(c *pickerConfig) { c.onSelect = fn }
}

// PickerOnClose 关闭回调（Picker 的取消 / 确定都触发；PickerView 无关闭动作）。
func PickerOnClose(fn func()) PickerOption { return func(c *pickerConfig) { c.onClose = fn } }

// PickerLoading 设置加载状态（antd-mobile Picker / PickerView loading，默认
// false）。加载时：PickerView 用居中的默认 SpinLoading 替换滚轮与选项；Picker
// 仍保留取消 / 标题 / 确定 头部，确定按钮降至 40% 不透明度、aria-disabled 且
// 点击不会写回或关闭，取消仍可正常关闭。默认 loadingContent 为 SpinLoading
// （32×32）；自定义 loadingContent 用 PickerLoadingContent。
func PickerLoading(b bool) PickerOption { return func(c *pickerConfig) { c.loading = b } }

// PickerLoadingContent 设置 loading 时居中的自定义内容（antd-mobile Picker /
// PickerView 的 loadingContent）。仅在 PickerLoading(true)/loading 为真时
// 调用一次内容闭包（在 loading 容器内构建并返回一个元素），取代默认 32×32
// SpinLoading；未设置仍为 SpinLoading。内容容器仍是 Picker 头部下方填满的
// 居中区域（Picker）或 240 高主题背景居中区域（PickerView），因此不会挤动
// 头部、尺寸和边框。传 nil 或 loading=false 不调用内容闭包。
func PickerLoadingContent(content func() ui.Element) PickerOption {
	return func(c *pickerConfig) { c.loadingContent = content }
}

// pickerLoadingView 是 PickerView 形态（日期/级联内嵌滚轮）的加载区：
// 240 高、主题背景、裁切、居中 32×32 SpinLoading。对齐 antd-mobile
// picker-view.css 的 .adm-picker-view-loading-content（width/height100%，
// flex 居中）与 spin-loading.css 默认 --size:32px。
func pickerLoadingView(tok *MobileToken, content func() ui.Element) ui.Element {
	loaded := ui.Row().Style(
		s.Width(s.Fill),
		s.Height(pickerWheelHeightDIP),
		s.Background(tok.Background),
		s.Overflow(s.Clip),
		s.AlignSelf(s.Stretch),
		s.Align(s.Center), s.Justify(s.Center),
	)
	loaded.Children(func() {
		if content != nil {
			content()
		} else {
			SpinLoading()
		}
	})
	return loaded
}

// pickerLoadingBody 是 Picker 弹层形态（Picker / DatePicker / CascadePicker）
// 头部下方面板：撑满剩余高度并把 32×32 SpinLoading 居中。
func pickerLoadingBody(content func() ui.Element) ui.Element {
	body := ui.Box().Style(
		s.AlignSelf(s.Stretch),
		s.Grow(1), s.Shrink(1),
		s.Align(s.Center), s.Justify(s.Center),
	)
	body.Children(func() {
		if content != nil {
			content()
		} else {
			SpinLoading()
		}
	})
	return body
}

func columnsOf(cols []PickerColumn) [][]string {
	out := make([][]string, len(cols))
	for i := range cols {
		out[i] = cols[i].Options
	}
	return out
}

// pickerHeader 顶部操作栏（antd-mobile picker-header）：高约 46，
// 左右按钮 15px 主色、内边距 8，标题居中 15px 文本色，底部 1px 分割线。
func pickerHeader(title, cancelText, okText string, onCancel, onOK func(), tok *MobileToken, okDisabled bool) ui.Element {
	header := ui.Row().Style(
		s.Shrink(0),
		s.AlignSelf(s.Stretch),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Padding(dip4, dip4),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(tok.Border),
	)
	header.Children(func() {
		if cancelText != "" {
			cancel := ui.ButtonBase().Style(
				s.Background(s.Transparent),
				s.Padding(dip8, dip8),
				s.Shrink(0),
			)
			cancel.Children(func() {
				ui.Text(cancelText).Style(
					s.TextColor(tok.Primary),
					s.FontSize(tok.FontSize7),
				)
			})
			cancel.OnClick(func() {
				if onCancel != nil {
					onCancel()
				}
			})
		}
		titleBox := ui.Box().Style(
			s.Grow(1), s.Shrink(1),
			s.Padding(dip4, dip4),
			s.Align(s.Center),
			s.Justify(s.Center),
		)
		titleBox.Children(func() {
			ui.Text(title).Style(
				s.TextColor(tok.Text),
				s.FontSize(tok.FontSize7),
				s.SingleLine(true),
			)
		})
		if okText != "" {
			okAttrs := []s.Attr{
				s.Background(s.Transparent),
				s.Padding(dip8, dip8),
				s.Shrink(0),
			}
			if okDisabled {
				// antd-mobile picker.css .adm-picker-header-button-disabled:
				// opacity .4 / cursor not-allowed；JS 的 onClick 在 loading 时提前返回。
				okAttrs = append(okAttrs, s.Opacity(0.4), s.Cursor(s.CursorNotAllowed))
			}
			ok := ui.ButtonBase().Style(okAttrs...).Disabled(okDisabled).DimDisabled(false)
			ok.Children(func() {
				ui.Text(okText).Style(
					s.TextColor(tok.Primary),
					s.FontSize(tok.FontSize7),
				)
			})
			ok.OnClick(func() {
				if onOK != nil {
					onOK()
				}
			})
		}
	})
	return header
}

// pickerWheelsRow 多列滚轮行（填满父容器高度）。
func pickerWheelsRow(sigs []*ui.Signal[int], cols [][]string, labels []string) ui.Element {
	row := ui.Row().Style(s.AlignSelf(s.Stretch), s.Grow(1), s.Shrink(1))
	row.Children(func() {
		for i := range cols {
			idx := i
			cell := ui.Box().Style(
				s.Grow(1), s.Shrink(1),
				s.Height(s.Fill),
				s.Overflow(s.Clip),
			)
			cell.Children(func() {
				label := ""
				if idx < len(labels) {
					label = labels[idx]
				}
				pickerWheelFillLabeled(sigs[idx], cols[idx], label)
			})
		}
	})
	return row
}

// wheelLabels 解析滚轮各列朗读名：显式 PickerAriaLabel 优先，否则回退标题；
// 多列从第 2 列起追加数字序号以区分。
func wheelLabels(cfg pickerConfig, n int) []string {
	out := make([]string, n)
	base := cfg.label
	if base == "" {
		base = cfg.title
	}
	if base == "" {
		return out
	}
	for i := range out {
		if n == 1 || i == 0 {
			out[i] = base
		} else {
			out[i] = base + " " + strconv.Itoa(i+1)
		}
	}
	return out
}

// Picker 滚轮选择（顶部 cancel / title / confirm + 240 高滚轮区，整块高 300）：
//
//	val := ui.NewSignal(0)
//	antmobile.Picker(val, []string{"周一", "周二"}, PickerTitle("选择"))
//
// 说明：antd-mobile 的 Picker 是自带底部弹层的命令式组件；这里为受控信号
// 形态——弹层开合由应用控制（open 信号交给 Popup），Picker 渲染其内部
// 面板（头部 + 滚轮）。
func Picker(selected *ui.Signal[int], options []string, opts ...PickerOption) ui.Element {
	if selected == nil {
		panic("antmobile.Picker: selected signal must not be nil")
	}
	cfg := pickerConfig{}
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
	cols := cfg.columns
	if len(cols) == 0 {
		cols = [][]string{options}
	}
	// 草稿 / 已确认值分离（对齐 antd-mobile Picker 的 innerValue）：
	// 滚轮只改草稿，取消不改 selected；确定时才把草稿写回 selected。
	drafts := make([]*ui.Signal[int], len(cols))
	for i := range cols {
		start := 0
		if i == 0 {
			start = selected.Peek()
		}
		drafts[i] = ui.NewSignal(clampPickerIndex(start, len(cols[i])))
	}
	committed := make([]int, len(cols))
	committed[0] = selected.Peek()
	picked := func() []int {
		out := make([]int, len(drafts))
		for i := range drafts {
			out[i] = clampPickerIndex(drafts[i].Peek(), len(cols[i]))
		}
		return out
	}
	resetDrafts := func() {
		drafts[0].Set(clampPickerIndex(selected.Peek(), len(cols[0])))
		for i := 1; i < len(drafts); i++ {
			drafts[i].Set(clampPickerIndex(committed[i], len(cols[i])))
		}
	}
	// 外部改 selected 时同步第一列草稿（取消后或下次打开也回到已确认值）。
	ui.Watch(selected.Get, func(v, _ int) {
		target := clampPickerIndex(v, len(cols[0]))
		if drafts[0].Peek() != target {
			drafts[0].Set(target)
		}
	})
	root := ui.Column().Style(
		s.Width(s.Fill),
		s.Height(dip300),
		s.Background(tok.Background),
		s.Overflow(s.Clip),
		s.AlignSelf(s.Stretch),
	)
	root.Children(func() {
		pickerHeader(cfg.title, loc().Cancel, loc().ConfirmPicker, func() {
			resetDrafts()
			if cfg.onClose != nil {
				cfg.onClose()
			}
		}, func() {
			if cfg.loading {
				return
			}
			values := picked()
			if values[0] != selected.Peek() {
				selected.Set(values[0])
			}
			copy(committed, values)
			if cfg.onSelect != nil {
				cfg.onSelect(values)
			}
			if cfg.onClose != nil {
				cfg.onClose()
			}
		}, tok, cfg.loading)
		if cfg.loading {
			pickerLoadingBody(cfg.loadingContent)
		} else {
			pickerWheelsRow(drafts, cols, wheelLabels(cfg, len(cols)))
		}
	})
	return root
}

// PickerView 内嵌滚轮（无弹层、无按钮行；高 240）。PickerOnSelect 在此作为
// 选择变化回调（任一列滚轮变化时给出各列索引）；PickerOnClose 仅 Picker
// 弹层有效，PickerView 无关闭动作。
//
//	val := ui.NewSignal(0)
//	antmobile.PickerView(val, []string{"选项甲", "选项乙"})
func PickerView(selected *ui.Signal[int], options []string, opts ...PickerOption) ui.Element {
	if selected == nil {
		panic("antmobile.PickerView: selected signal must not be nil")
	}
	cfg := pickerConfig{}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	cols := cfg.columns
	if len(cols) == 0 {
		cols = [][]string{options}
	}
	sigs := make([]*ui.Signal[int], len(cols))
	sigs[0] = selected
	for i := 1; i < len(cols); i++ {
		sigs[i] = ui.NewSignal(0)
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	if cfg.loading {
		return pickerLoadingView(tok, cfg.loadingContent)
	}
	row := ui.Row().Style(
		s.Width(s.Fill),
		s.Height(pickerWheelHeightDIP),
		s.Background(tok.Background),
		s.Overflow(s.Clip),
		s.AlignSelf(s.Stretch),
	)
	labels := wheelLabels(cfg, len(cols))
	row.Children(func() {
		for i := range cols {
			idx := i
			cell := ui.Box().Style(
				s.Grow(1), s.Shrink(1),
				s.Height(s.Fill),
				s.Overflow(s.Clip),
			)
			cell.Children(func() {
				pickerWheelFillLabeled(sigs[idx], cols[idx], labels[idx])
			})
		}
	})
	if cfg.onSelect != nil {
		first := true
		ui.Watch(func() string { return signalIndicesKey(sigs, true) }, func(_, _ string) {
			if first {
				first = false
				return
			}
			values := make([]int, len(sigs))
			for i := range sigs {
				values[i] = clampPickerIndex(sigs[i].Peek(), len(cols[i]))
			}
			cfg.onSelect(values)
		})
	}
	return row
}

// DatePickerOption 定制日期选择弹层。
type DatePickerOption func(*datePickerConfig)

type datePickerConfig struct {
	title          string
	onSelect       func()
	onClose        func()
	loading        bool
	loadingContent func() ui.Element
}

// DatePickerTitle 弹层标题（DatePicker 用；DatePickerView 无头部）。
func DatePickerTitle(text string) DatePickerOption {
	return func(c *datePickerConfig) { c.title = text }
}

// DatePickerLoading 设置日期选择器的加载状态（antd-mobile DatePicker /
// DatePickerView 继承自 Picker/PickerView 的 loading，默认 false）。加载时：
// DatePicker 保留取消/标题/确定头部，确定 40% 透明度并禁用且点击不会写回
// 日期或关闭，取消仍可用，头部下方由居中 32×32 SpinLoading 替换年月日
// 滚轮；DatePickerView 用同尺寸居中 SpinLoading（240 高、主题背景）替换
// 年月日滚轮。DatePickerLoading(false) 保持原滚轮与提交行为。默认
// loadingContent 即 SpinLoading；自定义用 DatePickerLoadingContent。
func DatePickerLoading(b bool) DatePickerOption {
	return func(c *datePickerConfig) { c.loading = b }
}

// DatePickerLoadingContent 设置 DatePicker / DatePickerView loading 时的
// 自定义居中内容（antd-mobile DatePickerProps / DatePickerViewProps 的
// loadingContent）：值为真且 DatePickerLoading(true) 时在 Picker/PickerView
// 的 loading 容器内调用内容闭包，取代默认 SpinLoading；nil 或不处于 loading
// 时不调用。弹层的禁用确定与取消行为不受自定义内容影响。
func DatePickerLoadingContent(content func() ui.Element) DatePickerOption {
	return func(c *datePickerConfig) { c.loadingContent = content }
}

// DatePickerOnSelect 选择回调（值由信号持有）：DatePicker 在确定时回调；
// DatePickerView 无确定按钮，在日期值变化时回调。
func DatePickerOnSelect(fn func()) DatePickerOption {
	return func(c *datePickerConfig) { c.onSelect = fn }
}

// DatePickerOnClose 关闭回调（DatePicker 用；DatePickerView 无关闭动作）。
func DatePickerOnClose(fn func()) DatePickerOption {
	return func(c *datePickerConfig) { c.onClose = fn }
}

// datePickerWheels 年月日三列滚轮（antd-mobile DatePickerView：年列
// 默认当前年 ±10，月 1..12，日按当月的天数联动；标签为纯数字）。
func datePickerWheels(value *ui.Signal[time.Time], fill bool) ui.Element {
	curYear := time.Now().Year()
	init := value.Peek()
	if init.IsZero() {
		init = time.Now()
	}
	minYear, maxYear := curYear-10, curYear+10
	if init.Year() < minYear {
		minYear = init.Year()
	}
	if init.Year() > maxYear {
		maxYear = init.Year()
	}
	yearLabels := func(lo, hi int) []string {
		years := make([]string, 0, hi-lo+1)
		for y := lo; y <= hi; y++ {
			years = append(years, strconv.Itoa(y))
		}
		return years
	}
	// 年份列范围可随外部值扩展：初始范围仍为当前年 ±10（含初始值），
	// 但外部 Set 到范围外时扩展 min/max，而不是把调用方日期夹断再写回。
	minYearS := ui.NewSignal(minYear)
	maxYearS := ui.NewSignal(maxYear)
	months := make([]string, 12)
	for m := 1; m <= 12; m++ {
		months[m-1] = strconv.Itoa(m)
	}
	yi := ui.NewSignal(clampInt(init.Year()-minYear, 0, maxYear-minYear))
	mi := ui.NewSignal(int(init.Month()) - 1)
	di := ui.NewSignal(init.Day() - 1)

	dayCount := func(y, m int) int {
		return time.Date(y, time.Month(m)+1, 0, 0, 0, 0, 0, time.UTC).Day()
	}
	selectedYear := func() int {
		lo, hi := minYearS.Peek(), maxYearS.Peek()
		return lo + clampInt(yi.Peek(), 0, hi-lo)
	}
	syncing := false
	push := func() {
		if syncing {
			return
		}
		y := selectedYear()
		m := clampInt(mi.Peek(), 0, 11) + 1
		n := dayCount(y, m)
		d := clampInt(di.Peek(), 0, n-1) + 1
		cur := value.Peek()
		loc := cur.Location()
		if cur.IsZero() {
			// 零值受控信号：滚轮以当前日期作初始显示，但构建期不写回；
			// 用户首次滚动后按初始显示（当前日期）的时区写入。
			loc = init.Location()
		}
		if cur.Year() != y || int(cur.Month()) != m || cur.Day() != d {
			value.Set(time.Date(y, time.Month(m), d, cur.Hour(), cur.Minute(), cur.Second(), cur.Nanosecond(), loc))
		}
	}
	firstApply := true
	ui.Watch(func() [3]int { return [3]int{yi.Get(), mi.Get(), di.Get()} }, func(v, prev [3]int) {
		if syncing {
			return
		}
		// Watch 的首次 apply 在建树期立即运行。零值受控信号不能在构建期被
		// 改写（DatePickerView 以前会把零值悄悄写成“今天”）；等用户首次
		// 滚动滚轮，或外部先写入非零值后的首次交互，再走正常吸附与写回。
		if firstApply {
			firstApply = false
			if value.Peek().IsZero() {
				return
			}
		}
		// 月/年变化导致当月天数变少时把日吸附到末日。
		lo, hi := minYearS.Peek(), maxYearS.Peek()
		y := lo + clampInt(v[0], 0, hi-lo)
		m := clampInt(v[1], 0, 11) + 1
		n := dayCount(y, m)
		if v[2] > n-1 {
			syncing = true
			di.Set(n - 1)
			syncing = false
		}
		push()
	})
	ui.Watch(value.Get, func(v, _ time.Time) {
		if v.IsZero() {
			return
		}
		lo, hi := minYearS.Peek(), maxYearS.Peek()
		if v.Year() < lo {
			lo = v.Year()
			minYearS.Set(lo)
		}
		if v.Year() > hi {
			hi = v.Year()
			maxYearS.Set(hi)
		}
		yy := v.Year() - lo
		mm := int(v.Month()) - 1
		dd := v.Day() - 1
		if yi.Peek() == yy && mi.Peek() == mm && di.Peek() == dd {
			return
		}
		syncing = true
		yi.Set(yy)
		mi.Set(mm)
		di.Set(dd)
		syncing = false
	})

	row := ui.Row().Style(s.AlignSelf(s.Stretch))
	if fill {
		row.Style(s.Grow(1), s.Shrink(1), s.Height(s.Fill))
	} else {
		row.Style(s.Height(pickerWheelHeightDIP))
	}
	row.Children(func() {
		for col := 0; col < 3; col++ {
			idx := col
			cell := ui.Box().Style(
				s.Grow(1), s.Shrink(1),
				s.Height(s.Fill),
				s.Overflow(s.Clip),
			)
			cell.Children(func() {
				switch idx {
				case 0:
					ui.Dynamic(func() {
						lo, hi := minYearS.Get(), maxYearS.Get()
						pickerWheelFillLabeled(yi, yearLabels(lo, hi), loc().WheelYear)
					})
				case 1:
					pickerWheelFillLabeled(mi, months, loc().WheelMonth)
				default:
					ui.Dynamic(func() {
						lo, hi := minYearS.Get(), maxYearS.Get()
						y := lo + clampInt(yi.Get(), 0, hi-lo)
						m := clampInt(mi.Get(), 0, 11) + 1
						n := dayCount(y, m)
						days := make([]string, n)
						for d := 1; d <= n; d++ {
							days[d-1] = strconv.Itoa(d)
						}
						pickerWheelFillLabeled(di, days, loc().WheelDay)
					})
				}
			})
		}
	})
	return row
}

// DatePicker 受控日期滚轮 + 头部 cancel / title / confirm（高 300）：
//
//	date := ui.NewSignal(time.Now())
//	antmobile.DatePicker(date, antmobile.DatePickerTitle("选择日期"))
func DatePicker(value *ui.Signal[time.Time], opts ...DatePickerOption) ui.Element {
	if value == nil {
		panic("antmobile.DatePicker: value signal must not be nil")
	}
	cfg := datePickerConfig{}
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
	// 草稿信号：滚轮只改 draft，取消回滚到外部 value，确定时才提交；
	// 对齐 antd-mobile DatePicker 的 pickerValue 语义（此前滚动即写 selected
	// 导致取消也回不去）。
	initial := value.Peek()
	if initial.IsZero() {
		initial = time.Now()
	}
	draft := ui.NewSignal(initial)
	ui.Watch(value.Get, func(v, _ time.Time) {
		if !v.IsZero() && !draft.Peek().Equal(v) {
			draft.Set(v)
		}
	})
	resetDraft := func() {
		cur := value.Peek()
		if cur.IsZero() {
			cur = initial
		}
		draft.Set(cur)
	}
	root := ui.Column().Style(
		s.Width(s.Fill),
		s.Height(dip300),
		s.Background(tok.Background),
		s.Overflow(s.Clip),
		s.AlignSelf(s.Stretch),
	)
	root.Children(func() {
		pickerHeader(cfg.title, loc().Cancel, loc().ConfirmPicker, func() {
			resetDraft()
			if cfg.onClose != nil {
				cfg.onClose()
			}
		}, func() {
			if cfg.loading {
				return
			}
			chosen := draft.Peek()
			if !chosen.Equal(value.Peek()) {
				value.Set(chosen)
			}
			if cfg.onSelect != nil {
				cfg.onSelect()
			}
			if cfg.onClose != nil {
				cfg.onClose()
			}
		}, tok, cfg.loading)
		if cfg.loading {
			pickerLoadingBody(cfg.loadingContent)
		} else {
			datePickerWheels(draft, true)
		}
	})
	return root
}

// DatePickerView 内嵌日期滚轮（无弹层；高 240）。DatePickerOnSelect 在
// 日期值变化时回调；DatePickerTitle / DatePickerOnClose 仅 DatePicker 有效。
//
// value 为零值时滚轮暂以当前日期作为初始显示，但构建期不写回 value；
// 用户首次滚动滚轮后才把选定日期写入 value（DatePicker 则是确定后才写）。
func DatePickerView(value *ui.Signal[time.Time], opts ...DatePickerOption) ui.Element {
	if value == nil {
		panic("antmobile.DatePickerView: value signal must not be nil")
	}
	cfg := datePickerConfig{}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	if cfg.loading {
		c := ui.Current()
		tok := tokenOf(c)
		if tok == nil {
			tok = fallbackToken
		}
		return pickerLoadingView(tok, cfg.loadingContent)
	}
	el := datePickerWheels(value, false)
	if cfg.onSelect != nil {
		first := true
		ui.Watch(value.Get, func(_, _ time.Time) {
			if first {
				first = false
				return
			}
			cfg.onSelect()
		})
	}
	return el
}

func clampInt(v, lo, hi int) int {
	if hi < lo {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// clampPickerIndex 把索引夹到 n 个选项的有效范围；空列按 0 处理（滚轮
// 自身对空数据不渲染任何项，也不会 panic）。
func clampPickerIndex(v, n int) int {
	if n <= 0 {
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
