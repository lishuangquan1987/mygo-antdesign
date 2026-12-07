package ant

import (
	"net/url"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// Link 文字链接（antd Typography.Link）：主色文字、无下划线；悬停提亮一档
// （colorLinkHover，色板 4）、按下加深（colorLinkActive，色板 7）。url 不带 scheme
// 时视为应用内路径，在 Router 页面内跳转，否则用系统浏览器打开。禁用用共享
// 选项 Disabled(true)：
//
//	ant.Link(c, "查看文档", "https://ant.design")
//	ant.Link(c, "设置", "/settings")
//	ant.Link(c, "不可用", "/x", ant.Disabled(true))
func Link(c *ui.Context, label, url string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := c.Theme()
	el := ui.Text(c, label).Role(ui.RoleLink).Focusable().Cursor(ui.CursorPointer).LineHeight(bodyLineHeight)
	fg := t.Accent
	switch {
	case cfg.disabled:
		fg = internal.TextDisabled(t)
	case el.Pressed():
		fg = ActiveColor(t, t.Accent)
	case el.Hovered():
		fg = HoverLightColor(t, t.Accent)
	}
	el.TextColor(fg)
	if el.Clicked() && !cfg.disabled {
		if r := c.Router(); r != nil && isLinkPath(url) {
			r.Push(url)
		} else {
			c.OpenURL(url)
		}
	}
	return el
}

// isLinkPath 与 MyGo ui.Link 的判定一致：无 scheme、无 host 的目标视为应用内路径。
func isLinkPath(target string) bool {
	u, err := url.Parse(target)
	return err == nil && u.Scheme == "" && u.Host == "" && u.Opaque == ""
}

func applyControlOpts(el ui.Element, opts []ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	applyControl(el, cfg)
	return el
}

// DecimalInput 精确金额输入（antd InputNumber 的金额场景）：值以字符串
// 受控，绝不经过浮点舍入。区间与步长走 DecimalBounds（空串表示不限制）：
//
//	ant.DecimalInput(c, &app.amount, ant.DecimalBounds("0", "1000000", "0.01"))
func DecimalInput(c *ui.Context, value *string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	lo, hi, step := cfg.decimalBounds()
	el := ui.DecimalInput(c, value, lo, hi, step)
	applyControl(el, cfg)
	return el
}

// Calendar 月历（antd Calendar）：浏览 + 选择日期：
//
//	ant.Calendar(c, &app.date)
func Calendar(c *ui.Context, date *time.Time, opts ...ControlOption) ui.Element {
	// MyGo 原生月历的标题文本带 Grou(1)，在 Shrink(0) 的月历容器里会把
	// 整行撑到父容器可用宽度，而日期格子是固定宽 —— 标题、翻月箭头与网格
	// 错位。用一个内容宽度的 Row 收拢，使标题居中在网格上方。
	row := ui.Row(c)
	row.Children(func() {
		applyControlOpts(ui.Calendar(c, date), opts)
	})
	return row
}

// TokenField 标签输入（antd Select tags 模式）：值以 *[]string 受控，
// 支持候选建议：
//
//	ant.TokenField(c, &app.tags, []string{"Go", "GUI", "Ant Design"})
func TokenField(c *ui.Context, tokens *[]string, suggestions []string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	el := ui.TokenField(c, tokens, suggestions)
	applyControl(el, cfg)
	if cfg.disabled {
		// antd Select tags 禁用：浅灰底 + colorTextDisabled（原生只做元素级禁用）。
		el.Background(internal.FillDisabled(c.Theme())).TextColor(internal.TextDisabled(c.Theme()))
	}
	return el
}

// EditableText 原位重命名文本（antd Typography editable）：
//
//	ant.EditableText(c, &app.name)
func EditableText(c *ui.Context, value *string, opts ...ControlOption) ui.Element {
	return applyControlOpts(ui.EditableText(c, value), opts)
}

// MeterOption 定制 Meter。
type MeterOption func(*meterConfig)

type meterConfig struct {
	lo, hi float64
	levels *ui.MeterLevels
}

// MeterRange 量程（antd Progress 的 0–100 之外的取值范围）。
func MeterRange(lo, hi float64) MeterOption { return func(c *meterConfig) { c.lo, c.hi = lo, hi } }

// MeterLevels 阈值分级（警告/危险分界）。
func MeterLevels(levels *ui.MeterLevels) MeterOption {
	return func(c *meterConfig) { c.levels = levels }
}

// Meter 电平/阈值条（antd Progress 的仪表近似）：按阈值显示成功/警告/危险色：
//
//	ant.Meter(c, 72, ant.MeterLevels(&ui.MeterLevels{Warning: 60, Critical: 85}))
func Meter(c *ui.Context, value float64, opts ...MeterOption) ui.Element {
	cfg := &meterConfig{lo: 0, hi: 100}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	return ui.Meter(c, value, cfg.lo, cfg.hi, cfg.levels)
}

// Collapsible 单个折叠块（antd Collapse 单项；带展开/收起动画）：
//
//	ant.Collapsible(c, "高级设置", &app.advanced, func() {
//	    ant.Paragraph(c, "内容")
//	})
func Collapsible(c *ui.Context, label string, open *bool, fn func()) ui.Element {
	return ui.Collapsible(c, label, open, fn)
}

// Accordion 手风琴（antd Collapse 但每项独立展开）：
//
//	ant.Accordion(c, func() {
//	    ant.AccordionItem(c, "常规", &app.general, func() { ... })
//	})
func Accordion(c *ui.Context, fn func()) ui.Element {
	return ui.Accordion(c, fn)
}

// AccordionItem 手风琴的一项。
func AccordionItem(c *ui.Context, title string, open *bool, fn func()) ui.Element {
	return ui.AccordionItem(c, title, open, fn)
}
