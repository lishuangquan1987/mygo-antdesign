package antmobile

import (
	"sort"
	"strconv"
	"strings"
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
	onConfirm      func(values []int)
	onCancel       func()
	onChange       func(values []int)
	onClose        func()
	confirmText    string
	cancelText     string
	loading        bool
	loadingContent func() ui.Element
	renderLabel    func(column int, option string) ui.Element
}

// PickerColumns 设置多列滚轮（每列的选项；设置后 options 参数被忽略，
// 第一列绑定 selected、其余列内部持有，确定回调返回各列选中索引）。
func PickerColumns(cols []PickerColumn) PickerOption {
	return func(c *pickerConfig) { c.columns = columnsOf(cols) }
}

// PickerTitle 弹层标题。
func PickerTitle(text string) PickerOption { return func(c *pickerConfig) { c.title = text } }

// PickerConfirmText 确定按钮文案（antd-mobile PickerProps.confirmText）。空字符串
// 回退当前 Locale 的 ConfirmPicker（默认「确定」）；仅 Picker 头部生效
// （PickerView 无按钮）。按钮按文字自然宽度布局，文案不改变 button 角色、可访问
// 名来源与点击命中。
func PickerConfirmText(text string) PickerOption {
	return func(c *pickerConfig) { c.confirmText = text }
}

// PickerCancelText 取消按钮文案（antd-mobile PickerProps.cancelText）。空字符串
// 回退当前 Locale 的 Cancel（默认「取消」）；仅 Picker 头部生效（PickerView
// 无按钮）。
func PickerCancelText(text string) PickerOption {
	return func(c *pickerConfig) { c.cancelText = text }
}

// PickerAriaLabel 滚轮列的无障碍朗读名（单列直接使用；多列时第 2 列起追加
// " 2" / " 3" 序号；未设置时回退用 PickerTitle）。DatePicker 自带年 / 月 / 日 /
// 时 / 分 / 秒 / 周 / 星期 / 季度朗读名，不读本项。
func PickerAriaLabel(label string) PickerOption { return func(c *pickerConfig) { c.label = label } }

// PickerOnSelect 选择回调（兼容旧 API，参数为各列选中索引）：Picker 在确定时
// 回调（等价于上游 onConfirm 与新选项 PickerOnConfirm）；PickerView 无确定
// 按钮，在任一列值有效变化时回调（等价于实时回调 PickerOnChange）。
//
// Picker 确定时回调顺序为 PickerOnSelect → PickerOnConfirm → PickerOnClose；
// 旧 PickerOnSelect 与新 PickerOnConfirm 同时设置时两者都会调用（各一次，互不
// 替代）。PickerView 值变化时先调用 PickerOnSelect，再调用 PickerOnChange。
// Picker 形态的滚轮草稿变化、取消与初始挂载都不会触发 PickerOnSelect。
func PickerOnSelect(fn func(values []int)) PickerOption {
	return func(c *pickerConfig) { c.onSelect = fn }
}

// PickerOnConfirm 确认回调（对齐 antd-mobile PickerProps.onConfirm，参数为各列
// 最终选中索引）：仅 Picker 形态、非 loading 时点击「确定」触发一次。触发前先
// 把最终值写回 selected（仅第一列绑定 selected；值未变化时不重复写入），随后按
// PickerOnSelect（兼容旧回调）→ PickerOnConfirm → PickerOnClose 的顺序调用；
// 旧 PickerOnSelect 与新 PickerOnConfirm 同时设置时两者都会调用。取消、滚轮
// 草稿变化与初始挂载不触发。PickerView 无确定动作，本选项不生效。
func PickerOnConfirm(fn func(values []int)) PickerOption {
	return func(c *pickerConfig) { c.onConfirm = fn }
}

// PickerOnCancel 取消回调（对齐 antd-mobile PickerProps.onCancel）：仅 Picker
// 形态点击「取消」时触发一次（loading 不影响取消）。调用前先把滚轮草稿复位为
// 已确认值，且不写回 selected、不触发 PickerOnChange；随后按 PickerOnCancel →
// PickerOnClose 的顺序调用。取消不会触发 PickerOnSelect / PickerOnConfirm /
// PickerOnChange。PickerView 无取消动作，本选项不生效。
func PickerOnCancel(fn func()) PickerOption {
	return func(c *pickerConfig) { c.onCancel = fn }
}

// PickerOnChange 实时变化回调（对齐 antd-mobile 滚轮 onSelect 的实时语义，
// 参数为当前各列选中索引；取自草稿值，不代表已确认）：Picker 形态在任一列
// 滚轮值有效变化时回调一次，不等待「确定」，也不写回 selected；取消复位、确认
// 与初始挂载不触发。PickerView 形态在任一列值有效变化时回调（包括外部写入
// selected）；初始挂载不触发。与 PickerOnSelect 同时用于 PickerView 时每次
// 有效变化先调用 PickerOnSelect，再调用 PickerOnChange。一次有效变化只回调一次。
func PickerOnChange(fn func(values []int)) PickerOption {
	return func(c *pickerConfig) { c.onChange = fn }
}

// PickerOnClose 关闭回调（Picker 的取消 / 确定都触发；PickerView 无关闭动作）。
// 取消时在 PickerOnCancel 之后调用；确定时在 PickerOnSelect / PickerOnConfirm
// 之后调用；loading 时点击确定不关闭也不回调。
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

// PickerRenderLabel 自定义 Picker / PickerView 每项滚轮的显示标签（对齐
// antd-mobile PickerProps.renderLabel / PickerViewProps.renderLabel）。回调
// 参数：column 为从 0 开始的列索引（单列恒为 0；PickerColumns 多列按列顺序），
// option 为该列的原始选项字符串（也是滚轮的值与无障碍当前值，不受显示标签
// 影响）。Picker 与 PickerView 共用本 Option：两者都生效。
//
// 与上游差异：antd-mobile 的 renderLabel(item: PickerColumnItem) 接收含
// label / value / key 的完整项，默认返回 item.label；本地 PickerColumn 只有
// Options []string，没有独立的 label/value，因此以列索引 + 原始 option 字符串
// 作为参数。回调只在候选列构建时逐项调用一次（DatePicker 的日期列在候选变化时
// 重建），选中项变化只移动滚轮而不重建标签，也不提供 selected 参数——选中态
// 由共享的 34 DIP 选中带 / 上下边框标示。加载态（PickerLoading）不构建滚轮，
// 因此不调用回调。
//
// 返回的节点只替换标签槽内容：槽继承原 ui.Text 的文字色、tok.FontSize8（16）
// 字号与行高，并把 NoWrap 继承到子文本保持单行（子文本显式 NoWrap(false) 可
// 覆盖），节点自身的显式样式优先；固定 34 DIP 行高，短标签水平居中，最多占满
// 列宽，超长标签从列左缘开始单行裁切（不会换行、撑破列宽/列高或影响多列布局/
// 滚动/条带/选中边框/拖动/点击/键盘与 ARIA）。需要图标、前缀或后缀等多节点时
// 请在回调内用 ui.Row 组合（每次回调新建元素，不要跨列/跨项复用同一 Element）。
//
// 未传、传 nil 或回调对某项返回零值 ui.Element{} 时回退旧 ui.Text(option)
// 路径（整图像素一致）；可逐项混合自定义与零值回退。nil Option 无效。
func PickerRenderLabel(fn func(column int, option string) ui.Element) PickerOption {
	return func(c *pickerConfig) { c.renderLabel = fn }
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
				s.Shrink(1),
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
		titleAttrs := []s.Attr{
			s.Grow(1), s.Shrink(1),
			s.Padding(dip4, dip4),
			s.Align(s.Center),
			s.Justify(s.Center),
		}
		if title != "" {
			// 标题有内容时保留至少 20% 宽度：超长取消/确定文案改为换行，
			// 不把标题挤到 0 宽（默认文案下标题本来就更宽，布局不变）。
			titleAttrs = append(titleAttrs, s.MinWidth(s.Percent(20)))
		}
		titleBox := ui.Box().Style(titleAttrs...)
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
				s.Shrink(1),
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

// pickerWheelsRowLabeled 是多列滚轮行（填满父容器高度），把可选标签 builder
// 与对应列索引传给每个滚轮列；builder 为 nil 时完全保持旧路径。
func pickerWheelsRowLabeled(sigs []*ui.Signal[int], cols [][]string, labels []string, renderLabel func(column int, option string) ui.Element) ui.Element {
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
				if renderLabel != nil {
					pickerWheelFillLabeledBuilder(sigs[idx], cols[idx], label, idx, renderLabel)
				} else {
					pickerWheelFillLabeled(sigs[idx], cols[idx], label)
				}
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
	// 实时回调只在滚轮草稿真正变化时触发：known 记录最后一次已通知或由程序
	// 写入的草稿值，初始挂载、取消复位与外部同步 selected 都只更新 known。
	known := pickerIndicesKeyOf(picked())
	resetDrafts := func() {
		drafts[0].Set(clampPickerIndex(selected.Peek(), len(cols[0])))
		for i := 1; i < len(drafts); i++ {
			drafts[i].Set(clampPickerIndex(committed[i], len(cols[i])))
		}
		known = pickerIndicesKeyOf(picked())
	}
	// 外部改 selected 时同步第一列草稿（取消后或下次打开也回到已确认值）。
	ui.Watch(selected.Get, func(v, _ int) {
		target := clampPickerIndex(v, len(cols[0]))
		if drafts[0].Peek() != target {
			vals := picked()
			vals[0] = target
			known = pickerIndicesKeyOf(vals)
			drafts[0].Set(target)
		}
	})
	ui.Watch(func() string {
		out := make([]int, len(drafts))
		for i := range drafts {
			out[i] = clampPickerIndex(drafts[i].Get(), len(cols[i]))
		}
		return pickerIndicesKeyOf(out)
	}, func(v, _ string) {
		if v == known {
			return
		}
		known = v
		if cfg.onChange != nil {
			cfg.onChange(picked())
		}
	})
	cancelText := cfg.cancelText
	if cancelText == "" {
		cancelText = loc().Cancel
	}
	confirmText := cfg.confirmText
	if confirmText == "" {
		confirmText = loc().ConfirmPicker
	}
	root := ui.Column().Style(
		s.Width(s.Fill),
		s.Height(dip300),
		s.Background(tok.Background),
		s.Overflow(s.Clip),
		s.AlignSelf(s.Stretch),
	)
	root.Children(func() {
		pickerHeader(cfg.title, cancelText, confirmText, func() {
			resetDrafts()
			if cfg.onCancel != nil {
				cfg.onCancel()
			}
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
				cfg.onSelect(clonePickerValues(values))
			}
			if cfg.onConfirm != nil {
				cfg.onConfirm(clonePickerValues(values))
			}
			if cfg.onClose != nil {
				cfg.onClose()
			}
		}, tok, cfg.loading)
		if cfg.loading {
			pickerLoadingBody(cfg.loadingContent)
		} else {
			pickerWheelsRowLabeled(drafts, cols, wheelLabels(cfg, len(cols)), cfg.renderLabel)
		}
	})
	return root
}

// PickerView 内嵌滚轮（无弹层、无按钮行；高 240）。PickerOnSelect 在此作为
// 选择变化回调（任一列值有效变化时给出各列索引）；PickerOnChange 为同一时机
// 的实时回调（先旧后新，各一次；初始挂载不触发）。PickerOnClose /
// PickerOnCancel / PickerOnConfirm 与按钮文案选项仅 Picker 弹层有效：
// PickerView 无关闭、取消与确定动作，忽略这些选项。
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
				if cfg.renderLabel != nil {
					pickerWheelFillLabeledBuilder(sigs[idx], cols[idx], labels[idx], idx, cfg.renderLabel)
				} else {
					pickerWheelFillLabeled(sigs[idx], cols[idx], labels[idx])
				}
			})
		}
	})
	if cfg.onSelect != nil || cfg.onChange != nil {
		first := true
		ui.Watch(func() string {
			values := make([]int, len(sigs))
			for i := range sigs {
				values[i] = clampPickerIndex(sigs[i].Get(), len(cols[i]))
			}
			return pickerIndicesKeyOf(values)
		}, func(_, _ string) {
			if first {
				first = false
				return
			}
			values := make([]int, len(sigs))
			for i := range sigs {
				values[i] = clampPickerIndex(sigs[i].Peek(), len(cols[i]))
			}
			if cfg.onSelect != nil {
				cfg.onSelect(clonePickerValues(values))
			}
			if cfg.onChange != nil {
				cfg.onChange(clonePickerValues(values))
			}
		})
	}
	return row
}

// DatePickerOption 定制日期选择弹层。
type DatePickerOption func(*datePickerConfig)

// DatePickerPrecisionKind 日期选择器的精度（antd-mobile DatePickerProps.precision
// 的完整集合）。零值（""）与 DatePickerPrecisionDay 等价，保持旧默认的三列
// 年 / 月 / 日；未知值（如 "bogus"）按 DatePickerPrecisionDay 处理，不 panic。
//
// 各常量的字符串值与列含义（注意 TypeScript 直觉：字符串 "week" 是 2 列的周
// 精度，3 列“周 + 星期”的字符串值是 "week-day"）：
//   - Year（"year"）：1 列年；输出当年 1 月 1 日 00:00:00。
//   - Month（"month"）：2 列年 / 月；输出当月 1 日 00:00:00。
//   - Day（"day"，默认）：3 列年 / 月 / 日；保留当前值 / 草稿的时分秒、纳秒与
//     location（本地旧行为；上游 convertStringArrayToDate 会把缺失字段归零，这里
//     为不破坏既有默认行为而保留时分秒）。
//   - Hour（"hour"）：4 列年 / 月 / 日 / 时（0–23）；分钟、秒与纳秒归零。
//   - Minute（"minute"）：5 列年 / 月 / 日 / 时 / 分（0–59）；秒与纳秒归零。
//   - Second（"second"）：6 列年 / 月 / 日 / 时 / 分 / 秒（0–59）；纳秒归零
//     （对齐上游 convertStringArrayToDate 只取到秒、不带毫秒）。
//   - Week（"week"）：2 列 ISO 周年 / ISO 周（1–53）；输出该 ISO 周的周一
//     00:00:00（本地 location）。"week" 只有 2 列、不选星期；需要 3 列的 ISO
//     周年 / ISO 周 / ISO 星期请用 DatePickerPrecisionWeekDay。
//   - WeekDay（"week-day"）：3 列 ISO 周年 / ISO 周 / ISO 星期（1=周一..7=周日）；
//     输出所选 ISO 星期几 00:00:00（本地 location）。
//   - Quarter（"quarter"）：2 列公历年 / 季度（1–4）；输出该季度第一天
//     （1/1、4/1、7/1、10/1）00:00:00（本地 location）。
//
// ISO 周年 / ISO 周 / ISO 星期用 time.Time.ISOWeek 与本地日历字段计算，不做
// 跨时区瞬时换算；跨年周按 ISO 规则（如 2026-12-31 属于 ISO 2026-W53，
// 2027-01-01 仍属于 ISO 2026-W53），每年 ISO 周数为 52 或 53。Week / WeekDay /
// Quarter 的第一列在 DatePickerRenderLabel 与 DatePickerFilter 中的 kind 仍为
// DatePickerPrecisionYear（对齐上游 week / quarter utils 的 'year'）；后续列
// 分别为 DatePickerPrecisionWeek / DatePickerPrecisionWeekDay（仅 WeekDay 第
// 三列）/ DatePickerPrecisionQuarter。
//
// 年 / 月 / 时 / 分 / 秒精度的归一规则对齐上游 convertStringArrayToDate 对缺失
// 字段的默认值（月默认 1、日默认 1、时分秒默认 0）；Go 的纳秒在 Hour /
// Minute / Second 下归零，Week / WeekDay / Quarter 归零到对应日 00:00:00，
// Day 默认兼容路径则保留输入值已有纳秒。
type DatePickerPrecisionKind string

const (
	// DatePickerPrecisionYear 只选择年份（输出当年 1 月 1 日 00:00:00）。
	DatePickerPrecisionYear DatePickerPrecisionKind = "year"
	// DatePickerPrecisionMonth 选择年与月（输出当月 1 日 00:00:00）。
	DatePickerPrecisionMonth DatePickerPrecisionKind = "month"
	// DatePickerPrecisionDay 选择年、月、日（默认；保留时分秒）。
	DatePickerPrecisionDay DatePickerPrecisionKind = "day"
	// DatePickerPrecisionHour 选择年、月、日、时（分钟、秒与纳秒归零）。
	DatePickerPrecisionHour DatePickerPrecisionKind = "hour"
	// DatePickerPrecisionMinute 选择年、月、日、时、分（秒与纳秒归零）。
	DatePickerPrecisionMinute DatePickerPrecisionKind = "minute"
	// DatePickerPrecisionSecond 选择年、月、日、时、分、秒（纳秒归零）。
	DatePickerPrecisionSecond DatePickerPrecisionKind = "second"
	// DatePickerPrecisionWeek 选择 ISO 周年与 ISO 周（2 列，周 1–53）；输出该
	// ISO 周的周一 00:00:00。字符串值 "week"（注意不是 3 列的 week-day）。
	DatePickerPrecisionWeek DatePickerPrecisionKind = "week"
	// DatePickerPrecisionWeekDay 选择 ISO 周年、ISO 周与 ISO 星期（3 列，星期
	// 1=周一..7=周日）；输出所选 ISO 星期几 00:00:00。字符串值 "week-day"。
	DatePickerPrecisionWeekDay DatePickerPrecisionKind = "week-day"
	// DatePickerPrecisionQuarter 选择公历年与季度（2 列，季度 1–4）；输出该季度
	// 第一天（1/1、4/1、7/1、10/1）00:00:00。字符串值 "quarter"。
	DatePickerPrecisionQuarter DatePickerPrecisionKind = "quarter"
)

type datePickerConfig struct {
	title          string
	onSelect       func()
	onConfirm      func(time.Time)
	onCancel       func()
	onChange       func(time.Time)
	onClose        func()
	confirmText    string
	cancelText     string
	loading        bool
	loadingContent func() ui.Element
	min            time.Time
	max            time.Time
	hasMin         bool
	hasMax         bool
	precision      DatePickerPrecisionKind
	renderLabel    func(kind DatePickerPrecisionKind, value int) ui.Element
	filter         func(kind DatePickerPrecisionKind, value int, date time.Time) bool
}

// DatePickerPrecision 设置日期精度（antd-mobile DatePickerProps.precision，
// DatePicker 与 DatePickerView 共用）。零值或空字符串与 DatePickerPrecisionDay
// 等价；未知值（如 "bogus"）回退 Day。可选取值、字符串值与列数：Year(1 列) /
// Month(2) / Day(3，默认) / Hour(4) / Minute(5) / Second(6) / Week(2：
// ISO 周年、ISO 周) / WeekDay(3：ISO 周年、ISO 周、ISO 星期 1=周一..7=周日) /
// Quarter(2：公历年、季度 1–4)；输出与归零规则见 DatePickerPrecisionKind。
// "week" 是 2 列，3 列请用 "week-day"。tillNow 未提供：本地值为纯
// *ui.Signal[time.Time]，没有“至今”状态位，重开时无法区分“至今”与具体时间。
func DatePickerPrecision(kind DatePickerPrecisionKind) DatePickerOption {
	return func(c *datePickerConfig) { c.precision = kind }
}

// DatePickerMin 设置可选日期下限（antd-mobile DatePickerProps.min），闭区间，
// DatePicker 与 DatePickerView 共用。DatePickerMax 语义对称，二者可单独设置。
//
// 默认与兼容（两个组件一致）：
//   - 未显式设置 DatePickerMin 且未显式设置 DatePickerMax（或传入零值
//     time.Time）时，保持本地旧默认：年份候选为当前年-10..当前年+10，月 / 日
//     为完整范围；初始值或外部写入超出该默认范围时扩展年份候选以包含该年，
//     不夹断、不写回原值（因此既有“外部年份在默认范围外保留原值”的行为不变）。
//     需要严格范围时须显式设置至少一项。
//   - 显式设置任一项后进入严格模式：缺省一侧回退当前年-10（1 月 1 日）/
//     当前年+10（12 月 31 日 23:59:59）的完整年份；零值 time.Time 视为未设置该项，不会
//     把公元 1 年当成边界。之后再次设置以最后一次为准，传零值即清除该项。
//   - 严格模式按精度比较边界（见下）；若归一后 min > max，收敛为单点：显式
//     设置了 Min 时取 min 为上下界，仅显式设置了 Max 时取 max 为上下界；不
//     panic，候选列仍为完整可操作的单点范围。
//   - min == max（同一精度点）同样收敛为单点候选，仍可确认 / 取消。
//
// 精度与夹取：
//   - Year 只比较年份；Month 比较年与月（忽略日 / 时分秒）；Day 只比较各自
//     time.Time 时区下的日历“年-月-日”，忽略时分秒；Hour / Minute / Second
//     依次把边界截断到对应单位（忽略更小的字段，例如 Hour 精度下
//     min=10:30 只取 10:00、max=08:45 只取 08:00；Second 精度下忽略纳秒）。
//     比较始终使用各自 time.Time 的日历字段，不做跨时区瞬时换算。
//   - Week / WeekDay：按 ISO 周年与 ISO 周（WeekDay 再加 ISO 星期，1=周一..
//     7=周日）比较，边界取 min / max 各自所在 ISO 周（WeekDay 取所在 ISO
//     星期几），不先折算到当周周一；比较不做跨时区瞬时换算。缺省一侧回退
//     当前 ISO 周年 ±10 的完整 ISO 年（第 1 周周一 00:00:00 到末周周日
//     23:59:59）。因此 min=2026-12-31（ISO 2026-W53-4）在 Week 下只允许
//     2026-W53，在 WeekDay 下为 W53 周四..周日；max=2027-01-01（ISO
//     2026-W53-5）仍属 2026-W53，Week 下允许 2026-W53，WeekDay 下到 W53
//     周五为止。注意 Week 输出总是该 ISO 周的周一 00:00:00，所以“min 所在
//     周的周一”可能早于 min 时刻（对齐上游：DatePicker 先按时间戳夹取再转
//     成 ISO 周 / 星期；Week 下同一 ISO 周视为同一点，WeekDay 下同周不同
//     星期仍按星期比较）。
//   - Quarter：按公历年与季度（季度 = (月-1)/3+1，1..4）比较，边界取 min /
//     max 所在公历年与季度；缺省一侧回退当前公历年 ±10 的完整年份
//     （1 月 1 日 00:00:00 到 12 月 31 日 23:59:59.999999999）。
//     min / max 所指的当年 / 当月 / 当天 / 当时 / 当分 / 当秒都包含在闭区间内；
//     边界不要求传入字段已归一，超出精度的字段会被忽略。
//   - 缺省一侧的时间精度边界仍覆盖完整年份：未设置 Max 时回退当前年+10 的
//     12 月 31 日 23:59:59（Hour 精度候选时可到 23 时、Minute 到 23:59、Second
//     到 23:59:59）；未设置 Min 时为当前年-10 的 1 月 1 日 00:00:00。
//     对 Week / WeekDay“当前年”为 ISO 周年，缺省边界覆盖该 ISO 年的完整
//     周；对 Quarter 为公历年（Q1..Q4）。
//   - 列候选：年列恒为 min.Year..max.Year；月列在最小年份从 min.Month 起、
//     最大年份到 max.Month 止，中间年份 1..12；日列在最小年月的 min.Day 起、
//     最大年月的 max.Day 止，其它月份按当月实际天数。切年 / 切月会把已选月 /
//     日夹进新候选范围（例如 3 月 31 日切到 4 月上限 10 日时变 4 月 10 日）。
//     时间精度继续收紧时间列：在最小日期的时列从 min.Hour 起、最大日期的时列
//     到 max.Hour 止，其它日期 0..23；在最小日期的 min.Hour 时，分列从
//     min.Minute 起，在最大日期的 max.Hour 时，分列到 max.Minute 止，其它 0..59；
//     秒列同理（最小日期的 min.Hour:min.Minute 从 min.Second 起、最大日期的
//     max.Hour:max.Minute 到 max.Second 止，其它 0..59）。切日 / 时 / 分时把已选
//     时 / 分 / 秒夹进新候选范围（例如在最大日期把时切到较小的 max.Hour 时分钟
//     夹到 max.Minute，在最小日期把时切回 min.Hour 时分钟夹到 min.Minute）。
//   - Week / WeekDay 列候选：年列为 min..max 的 ISO 周年；周列按所选 ISO 周年
//     取 1..该年 ISO 周数（52 或 53），最小 ISO 周年从 min 的 ISO 周起、最大
//     ISO 周年到 max 的 ISO 周止；WeekDay 的星期列 1..7，仅在最小 ISO 周年
//     的 min 所在周从 min 的 ISO 星期几起、最大 ISO 周年的 max 所在周到
//     max 的 ISO 星期几止，其它周为 1..7。切年 / 切周时把已选周 / 星期夹进
//     新候选范围。Quarter 列候选：年列为 min..max 公历年（默认兼容模式恒为
//     当前公历年±10）；季度列 1..4，最小年份从 min 的季度起、最大年份到 max
//     的季度止，其它完整年份 1..4。切年时把已选季度夹进新范围。
//   - Day 精度夹取保留输入值的时分秒、纳秒与 location；Year / Month 精度归一
//     到 1 月 1 日 / 当月 1 日 00:00:00；Hour / Minute / Second 夹取与写回值中
//     未选中的更小时间字段归零（Hour：分 / 秒 / 纳秒 0；Minute：秒 / 纳秒 0；
//     Second：纳秒 0）。
//     Week 夹取与写回归一为所选 ISO 周的周一 00:00:00；WeekDay 为所选 ISO
//     星期几 00:00:00；Quarter 为所选季度首日 00:00:00；三者均归零时分秒
//     纳秒并保留输入值的 location。
//   - DatePicker：初始值与外部 value 只更新夹取 / 归一后的草稿，确认前不写回
//     value；确认时写回夹取后的日期并按旧顺序触发 OnSelect / OnConfirm /
//     OnClose（参数与顺序见各回调 godoc）；取消保持 value 原样。
//   - DatePickerView：零值初始仅按当前日期夹取显示、构建期不写回；显式范围下
//     初始非零值超界会在构建期静默夹取并写回（不触发回调）。构建后外部写入
//     超界日期会夹取并写回，OnSelect / OnChange 以夹取后的有效日期各触发一次；
//     范围内外部写入保持原值，回调参数按精度归一。默认兼容模式下超界只扩展
//     年份列、不写回；时间精度下区间内原值的隐藏字段不被改写，但回调参数按
//     精度归零，外部写入超出默认年列范围时扩展年列并仅按时间精度归一显示 / 回调。
//     设置 DatePickerFilter 时，年份候选窗口 / 过滤夹取 / 写回与回调判定
//     共用同一窗口（详见 DatePickerFilter），被 filter 排除的年份会夹到窗口
//     内最近可选年份并写回有效值。
func DatePickerMin(t time.Time) DatePickerOption {
	return func(c *datePickerConfig) {
		c.min = t
		c.hasMin = !t.IsZero()
	}
}

// DatePickerMax 设置可选日期上限（antd-mobile DatePickerProps.max），闭区间。
// 默认值、零值处理、严格模式 vs 默认兼容模式、min > max 收敛、按精度比较与
// 联动的完整语义同 DatePickerMin（该 godoc 为详细说明）。
func DatePickerMax(t time.Time) DatePickerOption {
	return func(c *datePickerConfig) {
		c.max = t
		c.hasMax = !t.IsZero()
	}
}

// DatePickerTitle 弹层标题（DatePicker 用；DatePickerView 无头部）。
func DatePickerTitle(text string) DatePickerOption {
	return func(c *datePickerConfig) { c.title = text }
}

// DatePickerConfirmText 确定按钮文案（antd-mobile DatePickerProps.confirmText）。
// 空字符串回退当前 Locale 的 ConfirmPicker（默认「确定」）；仅 DatePicker 头部
// 生效（DatePickerView 无头部与按钮）。按钮按文字自然宽度布局，文案不改变
// button 角色、可访问名来源与点击命中。
func DatePickerConfirmText(text string) DatePickerOption {
	return func(c *datePickerConfig) { c.confirmText = text }
}

// DatePickerCancelText 取消按钮文案（antd-mobile DatePickerProps.cancelText）。
// 空字符串回退当前 Locale 的 Cancel（默认「取消」）；仅 DatePicker 头部生效
// （DatePickerView 无头部与按钮）。
func DatePickerCancelText(text string) DatePickerOption {
	return func(c *datePickerConfig) { c.cancelText = text }
}

// DatePickerLoading 设置日期选择器的加载状态（antd-mobile DatePicker /
// DatePickerView 继承自 Picker/PickerView 的 loading，默认 false）。加载时：
// DatePicker 保留取消/标题/确定头部，确定 40% 透明度并禁用且点击不会写回
// 日期或关闭，取消仍可用，头部下方由居中 32×32 SpinLoading 替换日期时间
// 滚轮；DatePickerView 用同尺寸居中 SpinLoading（240 高、主题背景）替换
// 日期时间滚轮。DatePickerLoading(false) 保持原滚轮与提交行为。默认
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

// DatePickerRenderLabel 自定义 DatePicker / DatePickerView 各日期时间列每项的
// 显示标签（对齐 antd-mobile DatePickerProps.renderLabel /
// DatePickerViewProps.renderLabel）。回调参数：kind 为列对应的精度类型
// （DatePickerPrecisionYear / Month / Day / Hour / Minute / Second / Week /
// WeekDay / Quarter），value 为该列的数值（公历年 / ISO 周年如 2026、月份
// 1–12、日 1–31、时 0–23、分 0–59、秒 0–59、ISO 周 1–53、ISO 星期 1=周一..
// 7=周日、季度 1–4），不是带单位后缀的显示字符串。DatePicker 与
// DatePickerView 共用本 Option：两者都生效。
//
// 精度与列：Year 只调用 Year 列；Month 依次调用 Year / Month；Day（默认；
// 零值或未知精度按 Day 归一）依次调用 Year / Month / Day；Hour 追加 Hour 列；
// Minute 追加 Minute 列；Second 追加 Second 列（依次为 Year / Month / Day /
// Hour / Minute / Second，六列）；Week 依次调用 Year / Week（第一列 ISO 周年
// 的 kind 与上游一致仍为 Year）；WeekDay 依次调用 Year / Week / WeekDay；
// Quarter 依次调用 Year / Quarter（第一列公历年的 kind 仍为 Year）。候选列仍
// 由 DatePickerMin / DatePickerMax / DatePickerPrecision 决定，自定义标签不会
// 新增、删除或改变列数、候选范围与联动夹取。当前不提供 tillNow，不会出现
// 'now' 类型回调。
//
// 与上游差异：antd-mobile RenderLabel(type, data, { selected }) 额外提供
// selected 布尔以及 'now' 类型；本地标签在候选列构建时逐项构建，选中变化只
// 移动滚轮（选中带 / 上下边框标示选中行），不会为 selected 重建标签，因此
// 不提供 selected 参数，标签不应依赖选中态。年 / 月 / 日 / 时 / 分 / 秒 / 周 /
// 星期 / 季度数值与上游一致；上游默认对 hour / minute / second 补零、对 now
// 用 Locale 文案，本地各数值列默认文本均使用十进制整数（滚轮选项字符串同时
// 也是值与 ARIA 当前值，故不单独补零；需要补零或单位后缀时用本回调自定义
// 显示）。
//
// 返回的节点只替换标签槽内容：槽继承原 ui.Text 的文字色、tok.FontSize8（16）
// 字号与行高，并把 NoWrap 继承到子文本保持单行（子文本显式 NoWrap(false) 可
// 覆盖），节点自身的显式样式优先；固定 34 DIP 行高，短标签水平居中，最多占满
// 列宽，超长标签从列左缘开始单行裁切（不会换行、撑破列宽/列高或影响多列布局、
// 滚动、选中带、拖动/点击/键盘与 ARIA 朗读名 / 原始数值）。多节点（图标 +
// 年/月/日/时/分/秒文字等）请在回调内用 ui.Row 组合，每次回调新建元素，不要跨项复用
// 同一 Element。
//
// 未传、传 nil 或回调对某项返回零值 ui.Element{} 时回退旧数字 ui.Text 路径
// （整图像素一致）；可逐项混合自定义与零值回退。加载态（DatePickerLoading）
// 不构建滚轮，不调用回调。nil Option 无效。
func DatePickerRenderLabel(fn func(kind DatePickerPrecisionKind, value int) ui.Element) DatePickerOption {
	return func(c *datePickerConfig) { c.renderLabel = fn }
}

// DatePickerFilter 过滤 DatePicker / DatePickerView 各列候选（对齐 antd-mobile
// DatePickerProps.filter / DatePickerViewProps.filter，DatePicker 与
// DatePickerView 共用）。fn 为 nil 或未设置时不过滤。回调参数：kind 为列对应
// 的 DatePickerPrecisionKind（Year / Month / Day / Hour / Minute / Second /
// Week / WeekDay / Quarter；Week / WeekDay / Quarter 的第一列年列 kind 仍为
// Year），value 为该列候选数值，date 为“当前前缀 + 该候选值”按上游
// convertStringArrayToDate 规则构造的日期（缺失字段默认 1 月 1 日 00:00:00；
// 如 year 列为该年 1 月 1 日、week 年列为该 ISO 周年的第 1 周周一、week-day
// 的星期列为所选 ISO 周该星期几 00:00:00、季度列为该季度首日 00:00:00），
// 保留当前值的 location。返回 true 保留该候选；返回 false 从滚轮候选列移除。
//
// 过滤只作用于“已按 DatePickerMin / DatePickerMax 收紧后的候选范围”，不改变
// 列范围本身与联动规则。过滤后候选集合用于滚轮列、无障碍范围与 RenderLabel。
//
// 年份候选窗口是“滚轮显示 / filter 夹取 / 有效值写回与回调判定”的同一真源：
// 显式 DatePickerMin 或 DatePickerMax（strict 模式）时固定为 [min,max] 的年份；
// 未设置时沿用默认兼容模式（当前年±10，Week / WeekDay 按 ISO 周年、Quarter 按
// 公历年），并在初始值或外部写入值的年份超出窗口时向外扩展（只扩不缩，与
// 未设置 filter 的滚轮行为一致）。因此初值 2045 等超出默认窗口的大年份在带
// filter 时同样可见；外部写入被 filter 排除的年份时，若该窗口内仍有可选项，
// 年列也按下面的夹取规则归一，并把夹取后的有效值写回 value（DatePickerView）
// 或草稿（DatePicker 确认时写回），不会出现“滚轮显示 2045、value/确认 2027”
// 的分裂。
//
// 若某列过滤后仍有候选、但命中选中值 / 边界夹取值的项被排除，则把它夹到最近
// 的可选项：优先取 >= 当前值的第一个候选项，否则取最后一个候选项（确定性
// “向上就近，否则取末项”）；该夹取视为正常选择变化——DatePicker 进入草稿并
// 触发 DatePickerOnChange，确认时写回夹取后的日期；DatePickerView 写回有效
// 值并触发 OnSelect / OnChange。DatePickerView 构建时对非零初值静默写回夹取
// 结果（不回调）；构建后外部写入被夹取 / 被过滤排除时写回夹取后的有效值并
// 回调一次。DatePicker 初值只进入草稿，确认前不写回。
//
// 若某列过滤后为空：该列滚轮无任何选项（不绘制行、无障碍当前值为空、不
// panic）；该列保留按 min/max 夹取后的原选中数值，其它列继续联动；确认 /
// 回调按该保留数值构造日期，不会强制写回被过滤掉的值。需要“至少一项”的调用
// 方应在回调中保证返回 true。过滤只改变候选，不在选中变化时重建未受影响的
// 标签（与 RenderLabel 一样按候选列构建）。加载态（DatePickerLoading）不构建
// 滚轮，也不调用 filter。
//
// 传 nil 或未设置时不过滤，保持旧行为与像素不变。
func DatePickerFilter(fn func(kind DatePickerPrecisionKind, value int, date time.Time) bool) DatePickerOption {
	return func(c *datePickerConfig) { c.filter = fn }
}

// DatePickerOnSelect 选择回调（兼容旧 API，值由信号持有）：DatePicker 在确定时
// 回调（等价于上游 DatePickerProps.onConfirm 与新选项 DatePickerOnConfirm）；
// DatePickerView 无确定按钮，在日期值有效变化时回调（等价于实时
// DatePickerOnChange）。
//
// DatePicker 确定时回调顺序为 DatePickerOnSelect → DatePickerOnConfirm →
// DatePickerOnClose；旧 DatePickerOnSelect 与新 DatePickerOnConfirm 同时设置时
// 两者都会调用（各一次，互不替代）。DatePickerView 值变化时先调用
// DatePickerOnSelect，再调用 DatePickerOnChange。DatePicker 形态的滚轮草稿变化、
// 取消与初始挂载都不会触发 DatePickerOnSelect。
func DatePickerOnSelect(fn func()) DatePickerOption {
	return func(c *datePickerConfig) { c.onSelect = fn }
}

// DatePickerOnConfirm 确认回调（对齐 antd-mobile DatePickerProps.onConfirm）：
// 仅 DatePicker 形态、非 loading 时点击「确定」触发一次，参数为最终提交的日期
// （已写回 value）。触发前先把草稿日期写回 value（与现值不同时），随后按
// DatePickerOnSelect（兼容旧回调）→ DatePickerOnConfirm → DatePickerOnClose 的
// 顺序调用；旧 DatePickerOnSelect 与新 DatePickerOnConfirm 同时设置时两者都会
// 调用。取消、滚轮草稿变化与初始挂载不触发。DatePickerView 无确定动作，本选项
// 不生效。
func DatePickerOnConfirm(fn func(time.Time)) DatePickerOption {
	return func(c *datePickerConfig) { c.onConfirm = fn }
}

// DatePickerOnCancel 取消回调（对齐 antd-mobile DatePickerProps.onCancel）：仅
// DatePicker 形态点击「取消」时触发一次（loading 不影响取消）。调用前先把草稿
// 日期复位为 value（零值用初始显示日期），不写回 value、不触发
// DatePickerOnChange；随后按 DatePickerOnCancel → DatePickerOnClose 的顺序调用。
// 取消不会触发 DatePickerOnSelect / DatePickerOnConfirm / DatePickerOnChange。
// DatePickerView 无取消动作，本选项不生效。
// 注意：只覆盖 DatePicker 自身「取消」按钮；宿主 Popup 的遮罩 / 关闭图标 /
// Esc 等外部关闭不会触发本回调，也不会重置未确认草稿——在默认保活的 Popup
// 中使用 DatePicker 请给宿主 Popup 传 PopupDestroyOnClose(true)（详见
// DatePicker 的“保活 Popup 边界”说明）。
func DatePickerOnCancel(fn func()) DatePickerOption {
	return func(c *datePickerConfig) { c.onCancel = fn }
}

// DatePickerOnChange 实时变化回调（对齐 antd-mobile 实时 onSelect 语义）：参数为
// 当前草稿日期，不代表已确认写入 value。DatePicker 形态在任一日期滚轮值有效
// 变化时回调一次，不等待「确定」，也不写回 value；取消复位、确认与初始挂载不
// 触发。DatePickerView 形态在 value 有效变化时回调（滚轮或外部写入），初始
// 挂载不触发；与 DatePickerOnSelect 同时设置时每次有效变化先调用
// DatePickerOnSelect，再调用 DatePickerOnChange。一次有效变化只回调一次。
// 回调日期按当前 precision 归一：Year / Month 归零隐藏字段；Day 保留时分秒；
// Hour 归零分钟 / 秒 / 纳秒；Minute 归零秒 / 纳秒；Second 归零纳秒；Week 归到
// 该 ISO 周周一 00:00:00；WeekDay 归到所选 ISO 星期几 00:00:00；Quarter 归到
// 该季度首日 00:00:00。设置了 DatePickerFilter 时，回调参数为过滤夹取后的
// 有效日期。
func DatePickerOnChange(fn func(time.Time)) DatePickerOption {
	return func(c *datePickerConfig) { c.onChange = fn }
}

// DatePickerOnClose 关闭回调（DatePicker 用；DatePickerView 无关闭动作）。
// 取消时在 DatePickerOnCancel 之后调用；确定时在 DatePickerOnSelect /
// DatePickerOnConfirm 之后调用；loading 时点击确定不关闭也不回调。
func DatePickerOnClose(fn func()) DatePickerOption {
	return func(c *datePickerConfig) { c.onClose = fn }
}

const datePickerDefaultSpanYears = 10

// normalizeDatePickerPrecision 把零值 / 未知精度归一为 Day（默认旧行为）；
// year / month / day / hour / minute / second / week / week-day / quarter
// 原样返回。
func normalizeDatePickerPrecision(kind DatePickerPrecisionKind) DatePickerPrecisionKind {
	switch kind {
	case DatePickerPrecisionYear, DatePickerPrecisionMonth, DatePickerPrecisionDay,
		DatePickerPrecisionHour, DatePickerPrecisionMinute, DatePickerPrecisionSecond,
		DatePickerPrecisionWeek, DatePickerPrecisionWeekDay, DatePickerPrecisionQuarter:
		return kind
	default:
		return DatePickerPrecisionDay
	}
}

func datePickerColumnCount(kind DatePickerPrecisionKind) int {
	switch normalizeDatePickerPrecision(kind) {
	case DatePickerPrecisionYear:
		return 1
	case DatePickerPrecisionMonth:
		return 2
	case DatePickerPrecisionDay:
		return 3
	case DatePickerPrecisionHour:
		return 4
	case DatePickerPrecisionMinute:
		return 5
	case DatePickerPrecisionSecond:
		return 6
	case DatePickerPrecisionWeek, DatePickerPrecisionQuarter:
		return 2
	case DatePickerPrecisionWeekDay:
		return 3
	default:
		return 3
	}
}

// datePickerModel 是一个日期选择器的精度与边界模型。strict 为 false 时保持
// 本地旧默认：年份候选以当前年±10 为基线、值超界只扩展年份候选而不夹断；
// strict 为 true（显式设置了 DatePickerMin 或 DatePickerMax 任一项）时严格
// 按 [min,max] 闭区间夹取。比较统一用“各自时区的日历字段”，不做跨时区瞬时
// 换算，按精度只比较年 / 月 / 日 / 时 / 分 / 秒中截至该精度的字段。
type datePickerModel struct {
	precision DatePickerPrecisionKind
	strict    bool
	min       time.Time
	max       time.Time
	filter    func(kind DatePickerPrecisionKind, value int, date time.Time) bool
}

func datePickerMonthDays(year, month int) int {
	return time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func datePickerDefaultBounds(now time.Time) (time.Time, time.Time) {
	loc := now.Location()
	lo := time.Date(now.Year()-datePickerDefaultSpanYears, 1, 1, 0, 0, 0, 0, loc)
	// 上界取 12 月 31 日最后一刻，时间精度截断后仍覆盖完整年份（Hour 可到 23 时，
	// Minute 可到 23:59，Second 可到 23:59:59）；Day / Month / Year 截断后与旧默认
	// 的 12 月 31 日 00:00 等价。
	hi := time.Date(now.Year()+datePickerDefaultSpanYears, 12, 31, 23, 59, 59, 999999999, loc)
	return lo, hi
}

// datePickerDefaultBoundsFor 按精度给出默认兼容模式的完整年份边界：既有精度
// 沿用 datePickerDefaultBounds（当前公历年±10）；Week / WeekDay 以当前 ISO
// 周年±10 的完整 ISO 年（第 1 周周一 00:00:00 到末周周日 23:59:59.999999999）
// 为边界；Quarter 沿用当前公历年±10 的完整年份。
func datePickerDefaultBoundsFor(kind DatePickerPrecisionKind, now time.Time) (time.Time, time.Time) {
	switch normalizeDatePickerPrecision(kind) {
	case DatePickerPrecisionWeek, DatePickerPrecisionWeekDay:
		loc := now.Location()
		isoYear := datePickerISOYear(now)
		lo := datePickerISOWeekMonday(isoYear-datePickerDefaultSpanYears, 1, loc)
		hiMonday := datePickerISOWeekMonday(
			isoYear+datePickerDefaultSpanYears,
			datePickerISOYearWeeks(isoYear+datePickerDefaultSpanYears),
			loc,
		)
		last := hiMonday.AddDate(0, 0, 6)
		hi := time.Date(last.Year(), last.Month(), last.Day(), 23, 59, 59, 999999999, loc)
		return lo, hi
	default:
		return datePickerDefaultBounds(now)
	}
}

// datePickerISOWeekday 返回 ISO 星期（1=周一..7=周日）。
func datePickerISOWeekday(t time.Time) int {
	wd := int(t.Weekday())
	if wd == 0 {
		return 7
	}
	return wd
}

func datePickerISOYear(t time.Time) int {
	y, _ := t.ISOWeek()
	return y
}

func datePickerISOWeek(t time.Time) int {
	_, w := t.ISOWeek()
	return w
}

// datePickerISOYearWeeks 返回某 ISO 周年的周数（52 或 53）：12 月 28 日恒在
// 该年最后一个 ISO 周内。
func datePickerISOYearWeeks(year int) int {
	_, w := time.Date(year, 12, 28, 0, 0, 0, 0, time.UTC).ISOWeek()
	return w
}

// datePickerISOWeekMonday 返回指定 ISO 周年 / ISO 周的周一 00:00:00（loc）。
// 1 月 4 日恒在 ISO 第 1 周，等价于 dayjs(`${year}-01-04`).isoWeek(w) 的周一。
func datePickerISOWeekMonday(isoYear, isoWeek int, loc *time.Location) time.Time {
	jan4 := time.Date(isoYear, 1, 4, 0, 0, 0, 0, loc)
	return jan4.AddDate(0, 0, -(datePickerISOWeekday(jan4)-1)+(isoWeek-1)*7)
}

func datePickerQuarterOf(t time.Time) int {
	return (int(t.Month())-1)/3 + 1
}

// datePickerQuarterStart 返回公历年 + 季度（1..4）的第一天 00:00:00（loc）。
func datePickerQuarterStart(year, quarter int, loc *time.Location) time.Time {
	return time.Date(year, time.Month((quarter-1)*3+1), 1, 0, 0, 0, 0, loc)
}

// datePickerYearOf 返回用于年列范围的“年”：Week / WeekDay 为 ISO 周年，其它
// 精度（含 Quarter）为公历年。
func datePickerYearOf(t time.Time, kind DatePickerPrecisionKind) int {
	switch normalizeDatePickerPrecision(kind) {
	case DatePickerPrecisionWeek, DatePickerPrecisionWeekDay:
		return datePickerISOYear(t)
	default:
		return t.Year()
	}
}

// datePickerBoundAt 把边界截断到精度粒度（只影响比较与候选，不改原字段的
// location）：年精度取 1 月 1 日、月精度取当月 1 日、日精度取当天 0 点；
// Hour 取当时 0 分、Minute 取当分 0 秒、Second 取当秒 0 纳秒；Week 取所在
// ISO 周的周一 0 点；WeekDay 取当天 0 点（保留 ISO 星期）；Quarter 取所在
// 季度首日 0 点。
func datePickerBoundAt(t time.Time, kind DatePickerPrecisionKind) time.Time {
	loc := t.Location()
	switch kind {
	case DatePickerPrecisionYear:
		return time.Date(t.Year(), 1, 1, 0, 0, 0, 0, loc)
	case DatePickerPrecisionMonth:
		return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, loc)
	case DatePickerPrecisionHour:
		return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), 0, 0, 0, loc)
	case DatePickerPrecisionMinute:
		return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), 0, 0, loc)
	case DatePickerPrecisionSecond:
		return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), 0, loc)
	case DatePickerPrecisionWeek:
		return datePickerISOWeekMonday(datePickerISOYear(t), datePickerISOWeek(t), loc)
	case DatePickerPrecisionWeekDay:
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
	case DatePickerPrecisionQuarter:
		return datePickerQuarterStart(t.Year(), datePickerQuarterOf(t), loc)
	default:
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
	}
}

// datePickerKey 把日期映射成可按精度比较的日历序号（年 < 月 < 日 < 时 < 分 <
// 秒；周 / 季度使用各自的 ISO 周年+周(+星期) / 公历年+季度序号，同一精度内
// 严格按时间先后单调）。
func datePickerKey(t time.Time, kind DatePickerPrecisionKind) int64 {
	year := int64(t.Year()) * 10000000000
	month := int64(t.Month()) * 100000000
	day := int64(t.Day()) * 1000000
	hour := int64(t.Hour()) * 10000
	minute := int64(t.Minute()) * 100
	second := int64(t.Second())
	switch kind {
	case DatePickerPrecisionYear:
		return year
	case DatePickerPrecisionMonth:
		return year + month
	case DatePickerPrecisionHour:
		return year + month + day + hour
	case DatePickerPrecisionMinute:
		return year + month + day + hour + minute
	case DatePickerPrecisionSecond:
		return year + month + day + hour + minute + second
	case DatePickerPrecisionWeek:
		return int64(datePickerISOYear(t))*100 + int64(datePickerISOWeek(t))
	case DatePickerPrecisionWeekDay:
		return int64(datePickerISOYear(t))*10000 + int64(datePickerISOWeek(t))*10 + int64(datePickerISOWeekday(t))
	case DatePickerPrecisionQuarter:
		return int64(t.Year())*10 + int64(datePickerQuarterOf(t))
	default:
		return year + month + day
	}
}

func newDatePickerModel(cfg datePickerConfig, now time.Time) datePickerModel {
	kind := normalizeDatePickerPrecision(cfg.precision)
	lo, hi := datePickerDefaultBoundsFor(kind, now)
	m := datePickerModel{
		precision: kind,
		strict:    cfg.hasMin || cfg.hasMax,
		filter:    cfg.filter,
	}
	if cfg.hasMin {
		lo = cfg.min
	}
	if cfg.hasMax {
		hi = cfg.max
	}
	lo = datePickerBoundAt(lo, kind)
	hi = datePickerBoundAt(hi, kind)
	if datePickerKey(lo, kind) > datePickerKey(hi, kind) {
		// min > max 的确定性处理：收敛为单点。有显式 Min 时以 min 为准
		// （包括只给 Min 且晚于默认 max 的情形）；仅显式 Max 时以 max 为准。
		if cfg.hasMin {
			hi = lo
		} else {
			lo = hi
		}
	}
	m.min, m.max = lo, hi
	return m
}

// monthRange 返回给定年份在当前模型下可选的月份闭区间。默认兼容模式恒为
// 1..12；严格模式只在最小 / 最大年份收紧边界。
func (m datePickerModel) monthRange(year int) (int, int) {
	if !m.strict {
		return 1, 12
	}
	lo, hi := 1, 12
	if year == m.min.Year() {
		lo = int(m.min.Month())
	}
	if year == m.max.Year() {
		hi = int(m.max.Month())
	}
	if lo > hi {
		lo = hi
	}
	return lo, hi
}

// dayRange 返回给定年月的可选日闭区间。默认兼容模式为该月全部天数；严格
// 模式在最小年月从 min.Day 起、最大年月到 max.Day 止。
func (m datePickerModel) dayRange(year, month int) (int, int) {
	last := datePickerMonthDays(year, month)
	if !m.strict {
		return 1, last
	}
	lo, hi := 1, last
	if year == m.min.Year() && month == int(m.min.Month()) {
		lo = m.min.Day()
	}
	if year == m.max.Year() && month == int(m.max.Month()) {
		hi = m.max.Day()
	}
	if lo > hi {
		hi = lo
	}
	return lo, hi
}

// hourRange 返回给定日期的可选时闭区间。默认兼容模式恒为 0..23；严格模式在
// 最小日期从 min.Hour 起、最大日期到 max.Hour 止。
func (m datePickerModel) hourRange(year, month, day int) (int, int) {
	if !m.strict {
		return 0, 23
	}
	lo, hi := 0, 23
	if m.min.Year() == year && int(m.min.Month()) == month && m.min.Day() == day {
		lo = m.min.Hour()
	}
	if m.max.Year() == year && int(m.max.Month()) == month && m.max.Day() == day {
		hi = m.max.Hour()
	}
	if lo > hi {
		hi = lo
	}
	return lo, hi
}

// minuteRange 返回给定日期与小时的可选分闭区间。严格模式在最小日期的
// min.Hour 时从 min.Minute 起、最大日期的 max.Hour 时到 max.Minute 止。
func (m datePickerModel) minuteRange(year, month, day, hour int) (int, int) {
	if !m.strict {
		return 0, 59
	}
	lo, hi := 0, 59
	if m.min.Year() == year && int(m.min.Month()) == month && m.min.Day() == day &&
		m.min.Hour() == hour {
		lo = m.min.Minute()
	}
	if m.max.Year() == year && int(m.max.Month()) == month && m.max.Day() == day &&
		m.max.Hour() == hour {
		hi = m.max.Minute()
	}
	if lo > hi {
		hi = lo
	}
	return lo, hi
}

// secondRange 返回给定日期、小时与分钟的可选秒闭区间。严格模式在最小日期的
// min.Hour:min.Minute 从 min.Second 起、最大日期的 max.Hour:max.Minute 到
// max.Second 止。
func (m datePickerModel) secondRange(year, month, day, hour, minute int) (int, int) {
	if !m.strict {
		return 0, 59
	}
	lo, hi := 0, 59
	if m.min.Year() == year && int(m.min.Month()) == month && m.min.Day() == day &&
		m.min.Hour() == hour && m.min.Minute() == minute {
		lo = m.min.Second()
	}
	if m.max.Year() == year && int(m.max.Month()) == month && m.max.Day() == day &&
		m.max.Hour() == hour && m.max.Minute() == minute {
		hi = m.max.Second()
	}
	if lo > hi {
		hi = lo
	}
	return lo, hi
}

// isoWeekRange 返回给定 ISO 周年在模型下可选的 ISO 周闭区间。默认兼容模式
// 恒为 1..该年 ISO 周数（52 / 53）；严格模式在最小 ISO 周年从 min 的 ISO 周
// 起、最大 ISO 周年到 max 的 ISO 周止。
func (m datePickerModel) isoWeekRange(isoYear int) (int, int) {
	lo, hi := 1, datePickerISOYearWeeks(isoYear)
	if !m.strict {
		return lo, hi
	}
	minYear, minWeek := datePickerISOYear(m.min), datePickerISOWeek(m.min)
	maxYear, maxWeek := datePickerISOYear(m.max), datePickerISOWeek(m.max)
	if isoYear == minYear {
		lo = minWeek
	}
	if isoYear == maxYear {
		hi = maxWeek
	}
	if lo > hi {
		hi = lo
	}
	return lo, hi
}

// isoWeekDayRange 返回给定 ISO 周年与周在模型下可选的 ISO 星期闭区间
// （1=周一..7=周日）。默认兼容模式恒为 1..7；严格模式仅在包含 min / max 的
// 那一周收紧：最小周的星期从 min 的 ISO 星期几起、最大周到 max 的 ISO 星期
// 几止。
func (m datePickerModel) isoWeekDayRange(isoYear, isoWeek int) (int, int) {
	lo, hi := 1, 7
	if !m.strict {
		return lo, hi
	}
	if isoYear == datePickerISOYear(m.min) && isoWeek == datePickerISOWeek(m.min) {
		lo = datePickerISOWeekday(m.min)
	}
	if isoYear == datePickerISOYear(m.max) && isoWeek == datePickerISOWeek(m.max) {
		hi = datePickerISOWeekday(m.max)
	}
	if lo > hi {
		hi = lo
	}
	return lo, hi
}

// quarterRange 返回给定公历年在模型下可选的季度闭区间（1..4）。默认兼容
// 模式恒为 1..4；严格模式在最小年份从 min 的季度起、最大年份到 max 的季度
// 止。
func (m datePickerModel) quarterRange(year int) (int, int) {
	lo, hi := 1, 4
	if !m.strict {
		return lo, hi
	}
	if year == m.min.Year() {
		lo = datePickerQuarterOf(m.min)
	}
	if year == m.max.Year() {
		hi = datePickerQuarterOf(m.max)
	}
	if lo > hi {
		hi = lo
	}
	return lo, hi
}

func datePickerAtPrecision(t time.Time, kind DatePickerPrecisionKind) time.Time {
	loc := t.Location()
	switch kind {
	case DatePickerPrecisionYear:
		return time.Date(t.Year(), 1, 1, 0, 0, 0, 0, loc)
	case DatePickerPrecisionMonth:
		return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, loc)
	case DatePickerPrecisionHour:
		return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), 0, 0, 0, loc)
	case DatePickerPrecisionMinute:
		return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), 0, 0, loc)
	case DatePickerPrecisionSecond:
		return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), 0, loc)
	case DatePickerPrecisionWeek:
		return datePickerISOWeekMonday(datePickerISOYear(t), datePickerISOWeek(t), loc)
	case DatePickerPrecisionWeekDay:
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
	case DatePickerPrecisionQuarter:
		return datePickerQuarterStart(t.Year(), datePickerQuarterOf(t), loc)
	default:
		return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), loc)
	}
}

// datePickerMerge 把 target 的精度内日历字段套到 base 上（保留 base 的
// location；日精度保留 base 的时分秒与纳秒，年 / 月 / 时 / 分 / 秒精度按上游
// 把精度之外的更小时间字段归零）。
func datePickerMerge(base, target time.Time, kind DatePickerPrecisionKind) time.Time {
	loc := base.Location()
	switch kind {
	case DatePickerPrecisionYear:
		return time.Date(target.Year(), 1, 1, 0, 0, 0, 0, loc)
	case DatePickerPrecisionMonth:
		return time.Date(target.Year(), target.Month(), 1, 0, 0, 0, 0, loc)
	case DatePickerPrecisionHour:
		return time.Date(target.Year(), target.Month(), target.Day(), target.Hour(), 0, 0, 0, loc)
	case DatePickerPrecisionMinute:
		return time.Date(target.Year(), target.Month(), target.Day(), target.Hour(), target.Minute(), 0, 0, loc)
	case DatePickerPrecisionSecond:
		return time.Date(target.Year(), target.Month(), target.Day(), target.Hour(), target.Minute(), target.Second(), 0, loc)
	case DatePickerPrecisionWeek:
		return datePickerISOWeekMonday(datePickerISOYear(target), datePickerISOWeek(target), loc)
	case DatePickerPrecisionWeekDay:
		return time.Date(target.Year(), target.Month(), target.Day(), 0, 0, 0, 0, loc)
	case DatePickerPrecisionQuarter:
		return datePickerQuarterStart(target.Year(), datePickerQuarterOf(target), loc)
	default:
		return time.Date(target.Year(), target.Month(), target.Day(), base.Hour(), base.Minute(), base.Second(), base.Nanosecond(), loc)
	}
}

// effective 返回 t 在模型下的有效显示日期：零值取 now；严格模式先按精度夹到
// [min,max]；最后按精度归一隐藏字段（日精度保留时分秒与纳秒，时 / 分 / 秒
// 精度把更小字段归零）。
func (m datePickerModel) effective(t, now time.Time) time.Time {
	if t.IsZero() {
		t = now
	}
	if m.strict {
		key := datePickerKey(t, m.precision)
		if key < datePickerKey(m.min, m.precision) {
			return datePickerMerge(t, m.min, m.precision)
		}
		if key > datePickerKey(m.max, m.precision) {
			return datePickerMerge(t, m.max, m.precision)
		}
	}
	return datePickerAtPrecision(t, m.precision)
}

// outOfRange 报告非零 t 是否在显式 [min,max] 之外（按精度比较）；默认兼容
// 模式永远返回 false。
func (m datePickerModel) outOfRange(t time.Time) bool {
	if !m.strict || t.IsZero() {
		return false
	}
	key := datePickerKey(t, m.precision)
	return key < datePickerKey(m.min, m.precision) || key > datePickerKey(m.max, m.precision)
}

// columns 返回当前精度各列的 DatePickerPrecisionKind。Week / WeekDay / Quarter
// 的第一列年列（ISO 周年 / 公历年）kind 仍为 DatePickerPrecisionYear，与上游
// week / quarter utils 传给 renderLabel / filter 的 'year' 一致。
func (m datePickerModel) columns() []DatePickerPrecisionKind {
	switch m.precision {
	case DatePickerPrecisionYear:
		return []DatePickerPrecisionKind{DatePickerPrecisionYear}
	case DatePickerPrecisionMonth:
		return []DatePickerPrecisionKind{DatePickerPrecisionYear, DatePickerPrecisionMonth}
	case DatePickerPrecisionHour:
		return []DatePickerPrecisionKind{
			DatePickerPrecisionYear, DatePickerPrecisionMonth, DatePickerPrecisionDay, DatePickerPrecisionHour,
		}
	case DatePickerPrecisionMinute:
		return []DatePickerPrecisionKind{
			DatePickerPrecisionYear, DatePickerPrecisionMonth, DatePickerPrecisionDay, DatePickerPrecisionHour,
			DatePickerPrecisionMinute,
		}
	case DatePickerPrecisionSecond:
		return []DatePickerPrecisionKind{
			DatePickerPrecisionYear, DatePickerPrecisionMonth, DatePickerPrecisionDay, DatePickerPrecisionHour,
			DatePickerPrecisionMinute, DatePickerPrecisionSecond,
		}
	case DatePickerPrecisionWeek:
		return []DatePickerPrecisionKind{DatePickerPrecisionYear, DatePickerPrecisionWeek}
	case DatePickerPrecisionWeekDay:
		return []DatePickerPrecisionKind{
			DatePickerPrecisionYear, DatePickerPrecisionWeek, DatePickerPrecisionWeekDay,
		}
	case DatePickerPrecisionQuarter:
		return []DatePickerPrecisionKind{DatePickerPrecisionYear, DatePickerPrecisionQuarter}
	default:
		return []DatePickerPrecisionKind{
			DatePickerPrecisionYear, DatePickerPrecisionMonth, DatePickerPrecisionDay,
		}
	}
}

// datePickerValuesOf 把日期转换成当前精度各列的原始数值（年 / ISO 周年 / 周 /
// 星期 / 季度等）。Week 只取前两列，WeekDay 取三列；标准精度按列数截取。
func datePickerValuesOf(t time.Time, kind DatePickerPrecisionKind) []int {
	switch normalizeDatePickerPrecision(kind) {
	case DatePickerPrecisionYear:
		return []int{t.Year()}
	case DatePickerPrecisionMonth:
		return []int{t.Year(), int(t.Month())}
	case DatePickerPrecisionHour:
		return []int{t.Year(), int(t.Month()), t.Day(), t.Hour()}
	case DatePickerPrecisionMinute:
		return []int{t.Year(), int(t.Month()), t.Day(), t.Hour(), t.Minute()}
	case DatePickerPrecisionSecond:
		return []int{t.Year(), int(t.Month()), t.Day(), t.Hour(), t.Minute(), t.Second()}
	case DatePickerPrecisionWeek:
		return []int{datePickerISOYear(t), datePickerISOWeek(t)}
	case DatePickerPrecisionWeekDay:
		return []int{datePickerISOYear(t), datePickerISOWeek(t), datePickerISOWeekday(t)}
	case DatePickerPrecisionQuarter:
		return []int{t.Year(), datePickerQuarterOf(t)}
	default:
		return []int{t.Year(), int(t.Month()), t.Day()}
	}
}

// rawRangeAt 返回第 c 列在当前前缀与年列范围下的原始候选闭区间（未过滤）。
// ylo / yhi 仅对第 0 列（年 / ISO 周年 / 公历年）生效，默认兼容模式下由调用方
// 按初始值或外部写入扩展；其余列直接复用模型的 min / max 收紧函数。
func (m datePickerModel) rawRangeAt(c int, prefix []int, ylo, yhi int) (int, int) {
	if c == 0 {
		return ylo, yhi
	}
	switch m.precision {
	case DatePickerPrecisionMonth:
		return m.monthRange(prefix[0])
	case DatePickerPrecisionDay, DatePickerPrecisionHour, DatePickerPrecisionMinute, DatePickerPrecisionSecond:
		switch c {
		case 1:
			return m.monthRange(prefix[0])
		case 2:
			return m.dayRange(prefix[0], prefix[1])
		case 3:
			return m.hourRange(prefix[0], prefix[1], prefix[2])
		case 4:
			return m.minuteRange(prefix[0], prefix[1], prefix[2], prefix[3])
		default:
			return m.secondRange(prefix[0], prefix[1], prefix[2], prefix[3], prefix[4])
		}
	case DatePickerPrecisionWeek:
		return m.isoWeekRange(prefix[0])
	case DatePickerPrecisionWeekDay:
		if c == 1 {
			return m.isoWeekRange(prefix[0])
		}
		return m.isoWeekDayRange(prefix[0], prefix[1])
	case DatePickerPrecisionQuarter:
		return m.quarterRange(prefix[0])
	default:
		return ylo, yhi
	}
}

// candidateDate 把“当前前缀 + 第 c 列候选值”构造为日期，供 filter 回调使用；
// 缺失字段的默认规则对齐上游 convertStringArrayToDate（月 / 日默认 1，时分秒
// 默认 0），周 / 季度使用各自的转换（周为 ISO 周周一 00:00:00，星期列为该日
// 00:00:00，季度为季度首日 00:00:00）。loc 为当前选择值或初始显示值的
// location。
func (m datePickerModel) candidateDate(c int, prefix []int, v int, loc *time.Location) time.Time {
	switch m.precision {
	case DatePickerPrecisionYear:
		return time.Date(v, 1, 1, 0, 0, 0, 0, loc)
	case DatePickerPrecisionMonth, DatePickerPrecisionDay, DatePickerPrecisionHour,
		DatePickerPrecisionMinute, DatePickerPrecisionSecond:
		// 对齐上游 date-picker-date-utils 的 convertStringArrayToDate：缺失的
		// 月 / 日默认 1，时 / 分 / 秒默认 0；只使用前缀中已选出的更粗列。
		switch c {
		case 0:
			return time.Date(v, 1, 1, 0, 0, 0, 0, loc)
		case 1:
			return time.Date(prefix[0], time.Month(v), 1, 0, 0, 0, 0, loc)
		case 2:
			return time.Date(prefix[0], time.Month(prefix[1]), v, 0, 0, 0, 0, loc)
		case 3:
			return time.Date(prefix[0], time.Month(prefix[1]), prefix[2], v, 0, 0, 0, loc)
		case 4:
			return time.Date(prefix[0], time.Month(prefix[1]), prefix[2], prefix[3], v, 0, 0, loc)
		default:
			return time.Date(prefix[0], time.Month(prefix[1]), prefix[2], prefix[3], prefix[4], v, 0, loc)
		}
	case DatePickerPrecisionWeek:
		if c == 0 {
			return datePickerISOWeekMonday(v, 1, loc)
		}
		return datePickerISOWeekMonday(prefix[0], v, loc)
	case DatePickerPrecisionWeekDay:
		switch c {
		case 0:
			return datePickerISOWeekMonday(v, 1, loc)
		case 1:
			return datePickerISOWeekMonday(prefix[0], v, loc)
		default:
			return datePickerISOWeekMonday(prefix[0], prefix[1], loc).AddDate(0, 0, v-1)
		}
	case DatePickerPrecisionQuarter:
		if c == 0 {
			return time.Date(v, 1, 1, 0, 0, 0, 0, loc)
		}
		return datePickerQuarterStart(prefix[0], v, loc)
	default:
		return time.Date(v, 1, 1, 0, 0, 0, 0, loc)
	}
}

// columnValuesAt 返回第 c 列在原始候选范围上经 filter 过滤后的候选值列表
// （升序）。filter 为 nil 时即连续整数范围；过滤后为空返回空切片（不是 nil
// 语义，调用方以 len 判断）。
func (m datePickerModel) columnValuesAt(c int, prefix []int, ylo, yhi int, loc *time.Location) []int {
	lo, hi := m.rawRangeAt(c, prefix, ylo, yhi)
	if hi < lo {
		return nil
	}
	cols := m.columns()
	kind := cols[c]
	out := make([]int, 0, hi-lo+1)
	for v := lo; v <= hi; v++ {
		if m.filter != nil && !m.filter(kind, v, m.candidateDate(c, prefix, v, loc)) {
			continue
		}
		out = append(out, v)
	}
	return out
}

// datePickerSnapValue 返回候选列表中对 v 的确定性夹取结果：若 v 在列表中则
// 原样返回；否则取 >= v 的第一个候选；不存在时取最后一个候选。空列表返回 v
// （由调用方保留原值）。
func datePickerSnapValue(v int, cands []int) int {
	if len(cands) == 0 {
		return v
	}
	i := sort.SearchInts(cands, v)
	if i < len(cands) {
		return cands[i]
	}
	return cands[len(cands)-1]
}

// normalizeValues 按列顺序把原始选择归一为当前模型下的有效选择：每列先夹进
// min/max 收紧后的范围，若设置了 filter 且该列过滤后仍有候选，则把值夹到
// 最近的可选候选（见 datePickerSnapValue）；过滤后为空的列保留范围夹取后的
// 原值。前缀使用前面列归一后的结果，与滚轮联动 / filter 的“当前前缀”一致。
func (m datePickerModel) normalizeValues(vals []int, ylo, yhi int, loc *time.Location) []int {
	n := len(m.columns())
	out := make([]int, n)
	prefix := make([]int, 0, n)
	for c := 0; c < n; c++ {
		v := 0
		if c < len(vals) {
			v = vals[c]
		}
		lo, hi := m.rawRangeAt(c, prefix, ylo, yhi)
		v = clampInt(v, lo, hi)
		if m.filter != nil {
			cands := m.columnValuesAt(c, prefix, ylo, yhi, loc)
			if len(cands) > 0 {
				v = datePickerSnapValue(v, cands)
			}
		}
		out[c] = v
		prefix = append(prefix, v)
	}
	return out
}

// dateFromValues 用归一后的各列数值构造输出日期。src 提供 location；Day 精度
// 还保留 src 的时分秒与纳秒（旧兼容行为）。Week 输出该 ISO 周周一 00:00:00，
// WeekDay 输出所选 ISO 星期几 00:00:00，Quarter 输出季度首日 00:00:00。
func (m datePickerModel) dateFromValues(vals []int, src time.Time) time.Time {
	loc := src.Location()
	switch m.precision {
	case DatePickerPrecisionYear:
		return time.Date(vals[0], 1, 1, 0, 0, 0, 0, loc)
	case DatePickerPrecisionMonth:
		return time.Date(vals[0], time.Month(vals[1]), 1, 0, 0, 0, 0, loc)
	case DatePickerPrecisionDay:
		return time.Date(vals[0], time.Month(vals[1]), vals[2], src.Hour(), src.Minute(), src.Second(), src.Nanosecond(), loc)
	case DatePickerPrecisionHour:
		return time.Date(vals[0], time.Month(vals[1]), vals[2], vals[3], 0, 0, 0, loc)
	case DatePickerPrecisionMinute:
		return time.Date(vals[0], time.Month(vals[1]), vals[2], vals[3], vals[4], 0, 0, loc)
	case DatePickerPrecisionSecond:
		return time.Date(vals[0], time.Month(vals[1]), vals[2], vals[3], vals[4], vals[5], 0, loc)
	case DatePickerPrecisionWeek:
		return datePickerISOWeekMonday(vals[0], vals[1], loc)
	case DatePickerPrecisionWeekDay:
		return datePickerISOWeekMonday(vals[0], vals[1], loc).AddDate(0, 0, vals[2]-1)
	case DatePickerPrecisionQuarter:
		return datePickerQuarterStart(vals[0], vals[1], loc)
	default:
		return time.Date(vals[0], 1, 1, 0, 0, 0, 0, loc)
	}
}

// yearRangeFor 返回年列（年 / ISO 周年 / 公历年）候选范围。严格模式为 min /
// max 的年；默认兼容模式为当前精度下的“当前年±10”，并把 t 的年扩展纳入
// （t 为零时不扩展）。
func (m datePickerModel) yearRangeFor(now, t time.Time) (int, int) {
	if m.strict {
		return datePickerYearOf(m.min, m.precision), datePickerYearOf(m.max, m.precision)
	}
	base := datePickerYearOf(now, m.precision)
	lo, hi := base-datePickerDefaultSpanYears, base+datePickerDefaultSpanYears
	if !t.IsZero() {
		y := datePickerYearOf(t, m.precision)
		if y < lo {
			lo = y
		}
		if y > hi {
			hi = y
		}
	}
	return lo, hi
}

// datePickerYearWindow 是过滤 / 周 / 季度滚轮与有效值归一、写回判定共享的
// 年份候选窗口单一真源：滚轮显示的年列候选、filter 夹取、DatePickerView 外部
// 写入判定与 DatePicker 草稿都读取同一份 [lo,hi]。
//
// 严格模式固定为 min / max 的年份；默认兼容模式以当前年±10 为基线，初始值
// 或外部写入的年份超出窗口时向外扩展（只扩不缩，与旧滚轮“外部大年份仍可见”
// 的语义一致）。扩展只发生在输入值到达时，filter 夹取/写回后的有效值本身
// 作为下一次归一的当前值。
type datePickerYearWindow struct {
	lo *ui.Signal[int]
	hi *ui.Signal[int]
}

func newDatePickerYearWindow(model datePickerModel, now, initial time.Time) *datePickerYearWindow {
	lo, hi := model.yearRangeFor(now, initial)
	return &datePickerYearWindow{lo: ui.NewSignal(lo), hi: ui.NewSignal(hi)}
}

// bounds 返回当前年份候选窗口（供非响应式归一 / 写回判定使用）。
func (w *datePickerYearWindow) bounds() (int, int) {
	if w == nil {
		return 0, -1
	}
	return w.lo.Peek(), w.hi.Peek()
}

// widen 在默认兼容模式下把 t 的年份纳入窗口（严格模式及零值保持窗口不变）。
// 与旧滚轮的外部写入扩展一致：只扩大、不收缩。
func (w *datePickerYearWindow) widen(model datePickerModel, t time.Time) {
	if w == nil || model.strict || t.IsZero() {
		return
	}
	y := datePickerYearOf(t, model.precision)
	lo, hi := w.lo.Peek(), w.hi.Peek()
	if y < lo {
		w.lo.Set(y)
	}
	if y > hi {
		w.hi.Set(y)
	}
}

// effectiveFilteredIn 返回 t 在显式年份窗口 [ylo,yhi] 与模型（含 filter）下的
// 有效日期：零值取 now；先按精度 / 严格范围得到 effective，再在 filter 存在时
// 逐列夹到最近可选项（年列同样参与），并按精度构造输出。filter 为 nil 时与
// effective 完全等价。调用方必须传入与实际滚轮相同的年份窗口，避免“滚轮
// 按扩展窗口显示、写回按收窄窗口判定”的分裂。
func (m datePickerModel) effectiveFilteredIn(t, now time.Time, ylo, yhi int) time.Time {
	if m.filter == nil {
		return m.effective(t, now)
	}
	if t.IsZero() {
		t = now
	}
	eff := m.effective(t, now)
	vals := datePickerValuesOf(eff, m.precision)
	vals = m.normalizeValues(vals, ylo, yhi, t.Location())
	return m.dateFromValues(vals, t)
}

// effectiveFiltered 是 effectiveFilteredIn 的便捷入口：年份窗口由 t 自身按
// yearRangeFor 推导（t 为零时用默认 now±10）。保留给不持有共享窗口的调用方。
func (m datePickerModel) effectiveFiltered(t, now time.Time) time.Time {
	if m.filter == nil {
		return m.effective(t, now)
	}
	if t.IsZero() {
		t = now
	}
	ylo, yhi := m.yearRangeFor(now, t)
	return m.effectiveFilteredIn(t, now, ylo, yhi)
}

// filterChanged 报告非零 t 的有效日期是否因 filter 夹取而不同于仅按精度 /
// 范围归一的结果（用于 DatePickerView 构建 / 外部写入的静默 / 回调写回判断）。
func (m datePickerModel) filterChanged(t, now time.Time) bool {
	if m.filter == nil || t.IsZero() {
		return false
	}
	return !m.effectiveFiltered(t, now).Equal(m.effective(t, now))
}

func datePickerRangeLabels(lo, hi int) []string {
	if hi < lo {
		return nil
	}
	out := make([]string, 0, hi-lo+1)
	for v := lo; v <= hi; v++ {
		out = append(out, strconv.Itoa(v))
	}
	return out
}

// datePickerWheelColumnLabel 返回日期时间滚轮的朗读名，全部走 Locale：
// 年 / 月 / 日沿用既有 WheelYear / WheelMonth / WheelDay；Week / WeekDay /
// Quarter 与 Hour / Minute / Second 分别使用新增的 WheelWeek / WheelWeekDay /
// WheelQuarter 与 WheelHour / WheelMinute / WheelSecond（默认「周 / 星期 /
// 季度 / 时 / 分 / 秒」），自定义 Locale 漏填时经 locOr 回退 DefaultLocale。
// Week / WeekDay / Quarter 的第一列年列 kind 为 Year，朗读名仍为年。
func datePickerWheelColumnLabel(kind DatePickerPrecisionKind) string {
	switch normalizeDatePickerPrecision(kind) {
	case DatePickerPrecisionYear:
		return locOr(loc().WheelYear, DefaultLocale().WheelYear)
	case DatePickerPrecisionMonth:
		return locOr(loc().WheelMonth, DefaultLocale().WheelMonth)
	case DatePickerPrecisionDay:
		return locOr(loc().WheelDay, DefaultLocale().WheelDay)
	case DatePickerPrecisionHour:
		return locOr(loc().WheelHour, DefaultLocale().WheelHour)
	case DatePickerPrecisionMinute:
		return locOr(loc().WheelMinute, DefaultLocale().WheelMinute)
	case DatePickerPrecisionSecond:
		return locOr(loc().WheelSecond, DefaultLocale().WheelSecond)
	case DatePickerPrecisionWeek:
		return locOr(loc().WheelWeek, DefaultLocale().WheelWeek)
	case DatePickerPrecisionWeekDay:
		return locOr(loc().WheelWeekDay, DefaultLocale().WheelWeekDay)
	case DatePickerPrecisionQuarter:
		return locOr(loc().WheelQuarter, DefaultLocale().WheelQuarter)
	default:
		return string(kind)
	}
}

// datePickerWheelsWithLabel 按模型渲染日期时间滚轮（年列默认当前年±10；严格
// 范围下按边界收紧年 / 月 / 日 / 时 / 分 / 秒候选并逐级联动夹取）。precision=
// Year 只渲染年列，Month 渲染年 / 月，Day 渲染年 / 月 / 日，Hour 追时时列，
// Minute 追加分列，Second 追到秒列（共 4 / 5 / 6 列）。年 / 月 / 日列
// Accessibility 标签仍为本地化的年 / 月 / 日；时 / 分 / 秒列用精度名。
// 滚轮只写 value 传入的信号；DatePicker 传草稿，DatePickerView 传受控 value。
// 额外接受可选的日期标签 builder（kind 为列精度，value 为数值）；nil 时完全
// 保持旧文本 / 像素路径，builder 返回零值 Element 的项回退旧数字文本。
func datePickerWheelsWithLabel(value *ui.Signal[time.Time], fill bool, model datePickerModel, now time.Time, yearWin *datePickerYearWindow, renderLabel func(kind DatePickerPrecisionKind, value int) ui.Element) ui.Element {
	switch model.precision {
	case DatePickerPrecisionWeek, DatePickerPrecisionWeekDay, DatePickerPrecisionQuarter:
		return datePickerFilteredWheelsWithLabel(value, fill, model, now, yearWin, renderLabel)
	}
	if model.filter != nil {
		return datePickerFilteredWheelsWithLabel(value, fill, model, now, yearWin, renderLabel)
	}
	init := value.Peek()
	initEff := model.effective(init, now)
	baseLo, baseHi := datePickerDefaultBounds(now)
	// 两个年份边界在构建期初始化（其后不再改）；后续年份列标签的 ui.Dynamic
	// 仍以 Get 读取它们。OwnedWrite 只表示这里的初始化 Set 是控件自己的模型
	// 状态，而非在视图主体同步外部信号。
	loYearS := ui.NewSignal(baseLo.Year()).OwnedWrite()
	hiYearS := ui.NewSignal(baseHi.Year()).OwnedWrite()
	if model.strict {
		loYearS.Set(model.min.Year())
		hiYearS.Set(model.max.Year())
	} else if !init.IsZero() {
		// 默认兼容模式：初始值超出当前年±10 时扩展年份候选以包含它。
		if init.Year() < baseLo.Year() {
			loYearS.Set(init.Year())
		}
		if init.Year() > baseHi.Year() {
			hiYearS.Set(init.Year())
		}
	}

	initY := clampInt(initEff.Year(), loYearS.Peek(), hiYearS.Peek())
	mlo, mhi := model.monthRange(initY)
	initM := clampInt(int(initEff.Month()), mlo, mhi)
	dlo, dhi := model.dayRange(initY, initM)
	initD := clampInt(initEff.Day(), dlo, dhi)
	hlo, hhi := model.hourRange(initY, initM, initD)
	initH := clampInt(initEff.Hour(), hlo, hhi)
	nlo, nhi := model.minuteRange(initY, initM, initD, initH)
	initMin := clampInt(initEff.Minute(), nlo, nhi)
	slo, shi := model.secondRange(initY, initM, initD, initH, initMin)
	initSec := clampInt(initEff.Second(), slo, shi)

	ys := ui.NewSignal(initY)
	ms := ui.NewSignal(initM)
	ds := ui.NewSignal(initD)
	hourS := ui.NewSignal(initH)
	minuteS := ui.NewSignal(initMin)
	secondS := ui.NewSignal(initSec)
	yi := ui.NewSignal(clampInt(initY-loYearS.Peek(), 0, hiYearS.Peek()-loYearS.Peek()))
	mi := ui.NewSignal(clampInt(initM-mlo, 0, mhi-mlo))
	di := ui.NewSignal(clampInt(initD-dlo, 0, dhi-dlo))
	hiIdx := ui.NewSignal(clampInt(initH-hlo, 0, hhi-hlo))
	ni := ui.NewSignal(clampInt(initMin-nlo, 0, nhi-nlo))
	si := ui.NewSignal(clampInt(initSec-slo, 0, shi-slo))

	syncing := false
	normalizeSelection := func(y, m, d, h, min, sec int) (int, int, int, int, int, int) {
		lo, hi := loYearS.Peek(), hiYearS.Peek()
		y = clampInt(y, lo, hi)
		mlo, mhi := model.monthRange(y)
		m = clampInt(m, mlo, mhi)
		dlo, dhi := model.dayRange(y, m)
		d = clampInt(d, dlo, dhi)
		hlo, hhi := model.hourRange(y, m, d)
		h = clampInt(h, hlo, hhi)
		nlo, nhi := model.minuteRange(y, m, d, h)
		min = clampInt(min, nlo, nhi)
		slo, shi := model.secondRange(y, m, d, h, min)
		sec = clampInt(sec, slo, shi)
		return y, m, d, h, min, sec
	}
	setSelection := func(y, m, d, h, min, sec int) {
		y, m, d, h, min, sec = normalizeSelection(y, m, d, h, min, sec)
		syncing = true
		ys.Set(y)
		ms.Set(m)
		ds.Set(d)
		hourS.Set(h)
		minuteS.Set(min)
		secondS.Set(sec)
		lo, hi := loYearS.Peek(), hiYearS.Peek()
		yi.Set(clampInt(y-lo, 0, hi-lo))
		mlo, mhi := model.monthRange(y)
		mi.Set(clampInt(m-mlo, 0, mhi-mlo))
		dlo, dhi := model.dayRange(y, m)
		di.Set(clampInt(d-dlo, 0, dhi-dlo))
		hlo, hhi := model.hourRange(y, m, d)
		hiIdx.Set(clampInt(h-hlo, 0, hhi-hlo))
		nlo, nhi := model.minuteRange(y, m, d, h)
		ni.Set(clampInt(min-nlo, 0, nhi-nlo))
		slo, shi := model.secondRange(y, m, d, h, min)
		si.Set(clampInt(sec-slo, 0, shi-slo))
		syncing = false
	}
	makeDate := func(y, m, d, h, min, sec int) time.Time {
		src := value.Peek()
		if src.IsZero() {
			src = initEff
		}
		loc := src.Location()
		switch model.precision {
		case DatePickerPrecisionYear:
			return time.Date(y, 1, 1, 0, 0, 0, 0, loc)
		case DatePickerPrecisionMonth:
			return time.Date(y, time.Month(m), 1, 0, 0, 0, 0, loc)
		case DatePickerPrecisionHour:
			return time.Date(y, time.Month(m), d, h, 0, 0, 0, loc)
		case DatePickerPrecisionMinute:
			return time.Date(y, time.Month(m), d, h, min, 0, 0, loc)
		case DatePickerPrecisionSecond:
			return time.Date(y, time.Month(m), d, h, min, sec, 0, loc)
		default:
			return time.Date(y, time.Month(m), d, src.Hour(), src.Minute(), src.Second(), src.Nanosecond(), loc)
		}
	}
	commit := func(y, m, d, h, min, sec int) {
		y, m, d, h, min, sec = normalizeSelection(y, m, d, h, min, sec)
		setSelection(y, m, d, h, min, sec)
		next := makeDate(y, m, d, h, min, sec)
		if !next.Equal(value.Peek()) {
			value.Set(next)
		}
	}
	// currentEffective 用于区分“用户改滚轮”与“组件按当前 value 同步索引”：
	// setSelection 写索引信号后，Watch 的 apply 可能在稍后的刷新里才运行；此时
	// 先看观察到的索引是否已等于当前 value 的有效选择索引，相同就说明是同步
	// 而非用户选择，直接返回，避免把范围内原值（如月精度下的隐藏日）写回成
	// 归一后的日期。零值受控信号没有当前值，不做该短路。
	currentEffective := func() (time.Time, bool) {
		v := value.Peek()
		if v.IsZero() {
			return time.Time{}, false
		}
		return model.effective(v, now), true
	}

	cols := datePickerColumnCount(model.precision)
	firstY := true
	ui.Watch(yi.Get, func(idx, _ int) {
		if firstY {
			firstY = false
			return
		}
		if syncing {
			return
		}
		lo, hi := loYearS.Peek(), hiYearS.Peek()
		if eff, ok := currentEffective(); ok && idx == clampInt(eff.Year()-lo, 0, hi-lo) {
			return
		}
		commit(lo+clampInt(idx, 0, hi-lo), ms.Peek(), ds.Peek(), hourS.Peek(), minuteS.Peek(), secondS.Peek())
	})
	if cols >= 2 {
		firstM := true
		ui.Watch(mi.Get, func(idx, _ int) {
			if firstM {
				firstM = false
				return
			}
			if syncing {
				return
			}
			y := ys.Peek()
			mlo, mhi := model.monthRange(y)
			if eff, ok := currentEffective(); ok && eff.Year() == y &&
				idx == clampInt(int(eff.Month())-mlo, 0, mhi-mlo) {
				return
			}
			commit(y, mlo+clampInt(idx, 0, mhi-mlo), ds.Peek(), hourS.Peek(), minuteS.Peek(), secondS.Peek())
		})
	}
	if cols >= 3 {
		firstD := true
		ui.Watch(di.Get, func(idx, _ int) {
			if firstD {
				firstD = false
				return
			}
			if syncing {
				return
			}
			y, m := ys.Peek(), ms.Peek()
			dlo, dhi := model.dayRange(y, m)
			if eff, ok := currentEffective(); ok && eff.Year() == y && int(eff.Month()) == m &&
				idx == clampInt(eff.Day()-dlo, 0, dhi-dlo) {
				return
			}
			commit(y, m, dlo+clampInt(idx, 0, dhi-dlo), hourS.Peek(), minuteS.Peek(), secondS.Peek())
		})
	}
	if cols >= 4 {
		firstH := true
		ui.Watch(hiIdx.Get, func(idx, _ int) {
			if firstH {
				firstH = false
				return
			}
			if syncing {
				return
			}
			y, m, d := ys.Peek(), ms.Peek(), ds.Peek()
			hlo, hhi := model.hourRange(y, m, d)
			if eff, ok := currentEffective(); ok && eff.Year() == y && int(eff.Month()) == m &&
				eff.Day() == d && idx == clampInt(eff.Hour()-hlo, 0, hhi-hlo) {
				return
			}
			commit(y, m, d, hlo+clampInt(idx, 0, hhi-hlo), minuteS.Peek(), secondS.Peek())
		})
	}
	if cols >= 5 {
		firstN := true
		ui.Watch(ni.Get, func(idx, _ int) {
			if firstN {
				firstN = false
				return
			}
			if syncing {
				return
			}
			y, m, d, h := ys.Peek(), ms.Peek(), ds.Peek(), hourS.Peek()
			nlo, nhi := model.minuteRange(y, m, d, h)
			if eff, ok := currentEffective(); ok && eff.Year() == y && int(eff.Month()) == m &&
				eff.Day() == d && eff.Hour() == h && idx == clampInt(eff.Minute()-nlo, 0, nhi-nlo) {
				return
			}
			commit(y, m, d, h, nlo+clampInt(idx, 0, nhi-nlo), secondS.Peek())
		})
	}
	if cols >= 6 {
		firstS := true
		ui.Watch(si.Get, func(idx, _ int) {
			if firstS {
				firstS = false
				return
			}
			if syncing {
				return
			}
			y, m, d, h, min := ys.Peek(), ms.Peek(), ds.Peek(), hourS.Peek(), minuteS.Peek()
			slo, shi := model.secondRange(y, m, d, h, min)
			if eff, ok := currentEffective(); ok && eff.Year() == y && int(eff.Month()) == m &&
				eff.Day() == d && eff.Hour() == h && eff.Minute() == min &&
				idx == clampInt(eff.Second()-slo, 0, shi-slo) {
				return
			}
			commit(y, m, d, h, min, slo+clampInt(idx, 0, shi-slo))
		})
	}
	firstValue := true
	ui.WatchFunc(value.Get, func(v, _ time.Time) {
		if firstValue {
			firstValue = false
			return
		}
		if v.IsZero() {
			return
		}
		eff := model.effective(v, now)
		if !model.strict {
			// 默认兼容模式：外部写入超出当前年±10 时扩展年份候选，不夹断值。
			lo, hi := loYearS.Peek(), hiYearS.Peek()
			if v.Year() < lo {
				syncing = true
				loYearS.Set(v.Year())
				syncing = false
			}
			if v.Year() > hi {
				syncing = true
				hiYearS.Set(v.Year())
				syncing = false
			}
		}
		setSelection(eff.Year(), int(eff.Month()), eff.Day(), eff.Hour(), eff.Minute(), eff.Second())
	}, func(a, b time.Time) bool { return a.Equal(b) })

	row := ui.Row().Style(s.AlignSelf(s.Stretch))
	if fill {
		row.Style(s.Grow(1), s.Shrink(1), s.Height(s.Fill))
	} else {
		row.Style(s.Height(pickerWheelHeightDIP))
	}
	kindForColumn := func(col int) DatePickerPrecisionKind {
		switch col {
		case 0:
			return DatePickerPrecisionYear
		case 1:
			return DatePickerPrecisionMonth
		case 2:
			return DatePickerPrecisionDay
		case 3:
			return DatePickerPrecisionHour
		case 4:
			return DatePickerPrecisionMinute
		default:
			return DatePickerPrecisionSecond
		}
	}
	dateWheel := func(sig *ui.Signal[int], items []string, label string, col int) ui.Element {
		if renderLabel == nil {
			return pickerWheelFillLabeled(sig, items, label)
		}
		kind := kindForColumn(col)
		return pickerWheelFillLabeledBuilder(sig, items, label, col, func(_ int, option string) ui.Element {
			v, err := strconv.Atoi(option)
			if err != nil {
				return ui.Element{}
			}
			return renderLabel(kind, v)
		})
	}
	row.Children(func() {
		for col := 0; col < cols; col++ {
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
						lo, hi := loYearS.Get(), hiYearS.Get()
						dateWheel(yi, datePickerRangeLabels(lo, hi), datePickerWheelColumnLabel(DatePickerPrecisionYear), idx)
					})
				case 1:
					ui.Dynamic(func() {
						y := ys.Get()
						mlo, mhi := model.monthRange(y)
						dateWheel(mi, datePickerRangeLabels(mlo, mhi), datePickerWheelColumnLabel(DatePickerPrecisionMonth), idx)
					})
				case 2:
					ui.Dynamic(func() {
						y, m := ys.Get(), ms.Get()
						dlo, dhi := model.dayRange(y, m)
						dateWheel(di, datePickerRangeLabels(dlo, dhi), datePickerWheelColumnLabel(DatePickerPrecisionDay), idx)
					})
				case 3:
					ui.Dynamic(func() {
						y, m, d := ys.Get(), ms.Get(), ds.Get()
						hlo, hhi := model.hourRange(y, m, d)
						dateWheel(hiIdx, datePickerRangeLabels(hlo, hhi), datePickerWheelColumnLabel(DatePickerPrecisionHour), idx)
					})
				case 4:
					ui.Dynamic(func() {
						y, m, d, h := ys.Get(), ms.Get(), ds.Get(), hourS.Get()
						nlo, nhi := model.minuteRange(y, m, d, h)
						dateWheel(ni, datePickerRangeLabels(nlo, nhi), datePickerWheelColumnLabel(DatePickerPrecisionMinute), idx)
					})
				default:
					ui.Dynamic(func() {
						y, m, d, h, min := ys.Get(), ms.Get(), ds.Get(), hourS.Get(), minuteS.Get()
						slo, shi := model.secondRange(y, m, d, h, min)
						dateWheel(si, datePickerRangeLabels(slo, shi), datePickerWheelColumnLabel(DatePickerPrecisionSecond), idx)
					})
				}
			})
		}
	})
	return row
}

// datePickerFilteredWheelsWithLabel 是日期时间滚轮的通用（过滤 / 周 / 季度）
// 实现：用于 Week / WeekDay / Quarter 精度，以及任意精度设置了 DatePickerFilter
// 的情形（未设置 filter 的旧精度仍走 datePickerWheelsWithLabel 的原路径，保证
// 旧像素与行为不变）。
//
// 状态模型：valsS 保存各列已归一的有效选中数值（供后续列候选的前缀与输出
// 构造），idxs 为对应滚轮列在当前候选列表中的索引。候选列表由
// datePickerModel.columnValuesAt 按“当前前缀 + min/max 收紧 + filter”生成；
// 过滤后为空的列保留范围夹取后的原选中值，滚轮收到 0 项（不绘制行、无障碍
// 当前值为空、不 panic）。用户改某列滚轮索引时只把该列索引映射为候选数值，
// 其余列保留原选中值后逐列归一（范围夹取 + filter 最近候选夹取），再构造日期
// 写回 value（DatePicker 为草稿信号，DatePickerView 为受控值）。value 外部变化
// 时把日期转为各列数值并归一（含非严格模式扩展年列），年份窗口来自与调用方
// 共享的 datePickerYearWindow（滚轮显示 / effectiveFilteredIn / 写回判定同一
// 真源）。程序内同步索引使用 knownKey 去重，避免再次当作滚轮选择。
func datePickerFilteredWheelsWithLabel(value *ui.Signal[time.Time], fill bool, model datePickerModel, now time.Time, yearWin *datePickerYearWindow, renderLabel func(kind DatePickerPrecisionKind, value int) ui.Element) ui.Element {
	cols := model.columns()
	n := len(cols)
	init := value.Peek()
	if yearWin == nil {
		yearWin = newDatePickerYearWindow(model, now, init)
	}
	loYearS, hiYearS := yearWin.lo, yearWin.hi
	ylo, yhi := loYearS.Peek(), hiYearS.Peek()
	initEff := model.effectiveFilteredIn(init, now, ylo, yhi)
	loc := init.Location()
	if init.IsZero() {
		loc = initEff.Location()
	}
	srcTime := func() time.Time {
		s := value.Peek()
		if s.IsZero() {
			return initEff
		}
		return s
	}

	vals := model.normalizeValues(datePickerValuesOf(initEff, model.precision), ylo, yhi, loc)

	valsS := make([]*ui.Signal[int], n)
	idxs := make([]*ui.Signal[int], n)
	initIdxs := make([]int, n)
	for c := 0; c < n; c++ {
		valsS[c] = ui.NewSignal(vals[c])
		cands := model.columnValuesAt(c, vals[:c], ylo, yhi, loc)
		idx := 0
		if len(cands) > 0 {
			idx = sort.SearchInts(cands, vals[c])
			if idx >= len(cands) || cands[idx] != vals[c] {
				idx = clampPickerIndex(idx, len(cands))
			}
		}
		initIdxs[c] = idx
	}
	for c := 0; c < n; c++ {
		idxs[c] = ui.NewSignal(initIdxs[c])
	}
	knownKey := pickerIndicesKeyOf(initIdxs)
	syncing := false

	// setState 把归一后的选择写入 valsS（前缀）与 idxs（滚轮索引），并先更新
	// knownKey，使程序写入引发的索引 watcher 不会当作滚轮变化。
	setState := func(next []int, ylo, yhi int) {
		next = model.normalizeValues(next, ylo, yhi, loc)
		newIdxs := make([]int, n)
		for c := 0; c < n; c++ {
			cands := model.columnValuesAt(c, next[:c], ylo, yhi, loc)
			idx := 0
			if len(cands) > 0 {
				idx = sort.SearchInts(cands, next[c])
				if idx >= len(cands) || cands[idx] != next[c] {
					idx = clampPickerIndex(idx, len(cands))
				}
			}
			newIdxs[c] = idx
		}
		knownKey = pickerIndicesKeyOf(newIdxs)
		syncing = true
		for c := 0; c < n; c++ {
			if valsS[c].Peek() != next[c] {
				valsS[c].Set(next[c])
			}
		}
		for c := 0; c < n; c++ {
			if idxs[c].Peek() != newIdxs[c] {
				idxs[c].Set(newIdxs[c])
			}
		}
		syncing = false
	}

	parseKey := func(key string) []int {
		parts := strings.Split(key, ",")
		out := make([]int, len(parts))
		for i, p := range parts {
			out[i], _ = strconv.Atoi(p)
		}
		return out
	}

	// 滚轮索引变化：区分程序同步与真实用户选择。真实选择发生时，把变化列
	// 索引映射为候选数值；前面列保持当前数值；后面列先保留原选中数值，再
	// 由 normalizeValues 按新的前缀做 min/max + filter 联动夹取。
	ui.Watch(func() string {
		cur := make([]int, n)
		for c := 0; c < n; c++ {
			cur[c] = idxs[c].Get()
		}
		return pickerIndicesKeyOf(cur)
	}, func(key, _ string) {
		if syncing || key == knownKey {
			return
		}
		oldIdx := parseKey(knownKey)
		newIdx := parseKey(key)
		changed := -1
		for c := 0; c < n; c++ {
			if c >= len(newIdx) {
				break
			}
			if c >= len(oldIdx) || oldIdx[c] != newIdx[c] {
				changed = c
				break
			}
		}
		if changed < 0 {
			return
		}
		desired := make([]int, n)
		for c := 0; c < n; c++ {
			desired[c] = valsS[c].Peek()
		}
		for c := 0; c <= changed; c++ {
			cands := model.columnValuesAt(c, desired[:c], loYearS.Peek(), hiYearS.Peek(), loc)
			if len(cands) == 0 || c >= len(newIdx) {
				continue
			}
			desired[c] = cands[clampPickerIndex(newIdx[c], len(cands))]
		}
		final := model.normalizeValues(desired, loYearS.Peek(), hiYearS.Peek(), loc)
		setState(final, loYearS.Peek(), hiYearS.Peek())
		next := model.dateFromValues(final, srcTime())
		if !next.Equal(value.Peek()) {
			value.Set(next)
		}
	})

	// 外部写入 value：非严格模式扩展年列；把日期转成各列数值并按当前年列范围
	// 归一（严格夹取与 filter 夹取在 effective / normalize 中完成），同步滚轮。
	firstValue := true
	ui.WatchFunc(value.Get, func(v, _ time.Time) {
		if firstValue {
			firstValue = false
			return
		}
		if v.IsZero() {
			return
		}
		yearWin.widen(model, v)
		ylo, yhi := loYearS.Peek(), hiYearS.Peek()
		eff := model.effective(v, now)
		next := model.normalizeValues(datePickerValuesOf(eff, model.precision), ylo, yhi, loc)
		setState(next, ylo, yhi)
	}, func(a, b time.Time) bool { return a.Equal(b) })

	row := ui.Row().Style(s.AlignSelf(s.Stretch))
	if fill {
		row.Style(s.Grow(1), s.Shrink(1), s.Height(s.Fill))
	} else {
		row.Style(s.Height(pickerWheelHeightDIP))
	}
	row.Children(func() {
		for col := 0; col < n; col++ {
			idx := col
			cell := ui.Box().Style(
				s.Grow(1), s.Shrink(1),
				s.Height(s.Fill),
				s.Overflow(s.Clip),
			)
			cell.Children(func() {
				ui.Dynamic(func() {
					ylo, yhi := loYearS.Get(), hiYearS.Get()
					prefix := make([]int, idx)
					for j := 0; j < idx; j++ {
						prefix[j] = valsS[j].Get()
					}
					cands := model.columnValuesAt(idx, prefix, ylo, yhi, loc)
					items := make([]string, len(cands))
					for i, v := range cands {
						items[i] = strconv.Itoa(v)
					}
					kind := cols[idx]
					label := datePickerWheelColumnLabel(kind)
					if renderLabel == nil {
						pickerWheelFillLabeled(idxs[idx], items, label)
						return
					}
					pickerWheelFillLabeledBuilder(idxs[idx], items, label, idx, func(_ int, option string) ui.Element {
						v, err := strconv.Atoi(option)
						if err != nil {
							return ui.Element{}
						}
						return renderLabel(kind, v)
					})
				})
			})
		}
	})
	return row
}

// DatePicker 受控日期滚轮 + 头部 cancel / title / confirm（高 300）。范围与
// 精度用 DatePickerMin / DatePickerMax / DatePickerPrecision 配置（默认兼容
// 模式与显式严格范围的语义详见 DatePickerMin godoc）：
//
//	date := ui.NewSignal(time.Now())
//	antmobile.DatePicker(date, antmobile.DatePickerTitle("选择日期"))
//
// 草稿与取消：滚轮只改内部草稿，点「取消」回滚到 value 的有效值且不写回，
// 点「确定」才写回。**保活 Popup 边界**：若把 DatePicker 放进默认保活的
// Popup（未传 PopupDestroyOnClose(true)），经遮罩点击 / 关闭图标 / Esc 等
// Popup 侧路径关闭时 DatePicker 内容不会被卸载，其未确认草稿不会自动复位，
// 重开会保留上次未确认的草稿（仅 DatePicker 自身的「取消」按钮会回滚）。
// 本地 DatePicker 拿不到宿主 Popup 的可见性信号，MyGo 也没有可靠入口供其
// 感知外部关闭，因此无法在库内通用重置；在默认保活的 Popup 中使用
// DatePicker 请给该 Popup 传 PopupDestroyOnClose(true)（或自行在关闭时重新
// 挂载 DatePicker / 重置草稿）。宿主 Popup 关闭后重开重建 DatePicker 时草稿
// 会按 value 的有效值重新开始。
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
	now := time.Now()
	model := newDatePickerModel(cfg, now)
	yearWin := newDatePickerYearWindow(model, now, value.Peek())
	// 加载态不构建滚轮，也不调用 DatePickerFilter；按精度 / 范围归一即可。
	effValue := func(t time.Time) time.Time {
		if cfg.loading {
			return model.effective(t, now)
		}
		yearWin.widen(model, t)
		ylo, yhi := yearWin.bounds()
		return model.effectiveFilteredIn(t, now, ylo, yhi)
	}
	initial := effValue(value.Peek())
	draft := ui.NewSignal(initial)
	// 实时回调只在滚轮草稿真正变化时触发：knownDraft 记录最后一次已通知或
	// 由程序写入的草稿日期，初始挂载、取消复位与外部 value 同步都只更新它，
	// 不触发 DatePickerOnChange。
	knownDraft := initial
	ui.Watch(value.Get, func(v, _ time.Time) {
		if v.IsZero() {
			return
		}
		target := effValue(v)
		if !draft.Peek().Equal(target) {
			knownDraft = target
			draft.Set(target)
		}
	})
	ui.Watch(draft.Get, func(v, _ time.Time) {
		if v.Equal(knownDraft) {
			return
		}
		knownDraft = v
		if cfg.onChange != nil {
			cfg.onChange(v)
		}
	})
	resetDraft := func() {
		cur := value.Peek()
		if cur.IsZero() {
			cur = initial
		} else {
			cur = effValue(cur)
		}
		if !draft.Peek().Equal(cur) {
			knownDraft = cur
			draft.Set(cur)
		}
	}
	cancelText := cfg.cancelText
	if cancelText == "" {
		cancelText = loc().Cancel
	}
	confirmText := cfg.confirmText
	if confirmText == "" {
		confirmText = loc().ConfirmPicker
	}
	root := ui.Column().Style(
		s.Width(s.Fill),
		s.Height(dip300),
		s.Background(tok.Background),
		s.Overflow(s.Clip),
		s.AlignSelf(s.Stretch),
	)
	root.Children(func() {
		pickerHeader(cfg.title, cancelText, confirmText, func() {
			resetDraft()
			if cfg.onCancel != nil {
				cfg.onCancel()
			}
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
			if cfg.onConfirm != nil {
				cfg.onConfirm(chosen)
			}
			if cfg.onClose != nil {
				cfg.onClose()
			}
		}, tok, cfg.loading)
		if cfg.loading {
			pickerLoadingBody(cfg.loadingContent)
		} else {
			datePickerWheelsWithLabel(draft, true, model, now, yearWin, cfg.renderLabel)
		}
	})
	return root
}

// DatePickerView 内嵌日期滚轮（无弹层；高 240）。DatePickerOnSelect 在日期值
// 有效变化时回调；DatePickerOnChange 为同一时机的实时回调（值变化时先旧后新，
// 各一次；初始挂载不触发）。DatePickerTitle / DatePickerOnClose /
// DatePickerOnConfirm / DatePickerOnCancel / DatePickerConfirmText /
// DatePickerCancelText 仅 DatePicker 有效：DatePickerView 无头部、按钮与关闭/
// 取消/确定动作，忽略这些选项。
//
// DatePickerMin / DatePickerMax / DatePickerPrecision 与 DatePicker 共用同一
// 语义（详见 DatePickerMin 与 DatePickerPrecisionKind）：默认兼容模式保留旧
// 行为（年份当前年±10、初始 / 外部超界扩展年份列且不夹断值）；显式设置任一边
// 界后严格夹取，构建后外部 Set 超界会夹取并写回，OnSelect / OnChange 以夹取
// 后的有效日期各触发一次（范围内部写入保持原值，回调参数按精度归一）。
// 设置 DatePickerFilter 时，过滤夹取（含年份列）使用与滚轮显示相同的年份
// 窗口，夹取后的有效值会写回 value 并回调一次（规则详见 DatePickerFilter）。
//
// value 为零值时滚轮暂以当前日期作为初始显示，但构建期不写回 value；
// 显式范围下初始非零值超界会在构建期静默夹取并写回（不触发回调）；用户首次
// 滚动滚轮后才把选定日期写入 value（DatePicker 则是确定后才写）。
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
	now := time.Now()
	model := newDatePickerModel(cfg, now)
	initial := value.Peek()
	yearWin := newDatePickerYearWindow(model, now, initial)
	effFiltered := func(t time.Time) time.Time {
		yearWin.widen(model, t)
		ylo, yhi := yearWin.bounds()
		return model.effectiveFilteredIn(t, now, ylo, yhi)
	}
	if model.outOfRange(initial) || model.filterChanged(initial, now) {
		// 显式范围下初始非零值也夹进 [min,max]；filter 把初始值夹到另一可选
		// 项时同样静默写回。构建期回调 watcher 尚未安装，因此不触发
		// OnSelect / OnChange。
		corrected := effFiltered(initial)
		applied := false
		// 构建期静默夹取是 DatePickerView 的既有契约。用同步执行一次 apply 的
		// Watch 写回受控信号（apply 中才允许写），之后 done 阻止再写。
		ui.Watch(value.Get, func(_, _ time.Time) {
			if applied {
				return
			}
			applied = true
			value.Set(corrected)
		})
	}
	el := datePickerWheelsWithLabel(value, false, model, now, yearWin, cfg.renderLabel)
	if model.strict || model.filter != nil || cfg.onSelect != nil || cfg.onChange != nil {
		first := true
		last := time.Time{}
		fire := func(eff time.Time) {
			if cfg.onSelect != nil {
				cfg.onSelect()
			}
			if cfg.onChange != nil {
				cfg.onChange(eff)
			}
		}
		ui.WatchFunc(value.Get, func(v, _ time.Time) {
			if first {
				first = false
				if !v.IsZero() {
					last = effFiltered(v)
				}
				return
			}
			if v.IsZero() {
				return
			}
			eff := model.effective(v, now)
			if model.outOfRange(v) {
				// 显式范围：外部写入超界日期时夹取并写回；即便夹取后与上次
				// 有效选择相同，也按旧回调语义对这次真实值变化通知一次。
				// last 先更新，写回引发的再次回调不会重复通知。
				eff = effFiltered(v)
				last = eff
				value.Set(eff)
				fire(eff)
				return
			}
			if filtered := effFiltered(v); !filtered.Equal(eff) {
				// filter 把范围内值夹到另一可选值：同严格夹取一样写回并通知
				// 一次；last 先更新，写回引发的再次回调不会重复通知。
				last = filtered
				value.Set(filtered)
				fire(filtered)
				return
			}
			if eff.Equal(last) {
				return
			}
			last = eff
			fire(eff)
		}, func(a, b time.Time) bool { return a.Equal(b) })
	}
	return el
}

// pickerIndicesKeyOf encodes already-normalized column indices for change
// detection without reading signals (the caller reads them as needed).
func pickerIndicesKeyOf(values []int) string {
	var b strings.Builder
	for i, v := range values {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.Itoa(v))
	}
	return b.String()
}

// clonePickerValues returns a caller-owned copy so callbacks cannot mutate shared
// state or each other's slice.
func clonePickerValues(values []int) []int {
	out := make([]int, len(values))
	copy(out, values)
	return out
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
