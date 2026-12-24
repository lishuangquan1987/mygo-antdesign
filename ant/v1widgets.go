package ant

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// OneTimeCodeOption 定制 OneTimeCodeInput。
type OneTimeCodeOption func(*oneTimeCodeConfig)

type oneTimeCodeConfig struct {
	length       int
	groups       []int
	masked       bool
	alphanumeric bool
	accept       func(r rune) (rune, bool)
	onComplete   func(code string)
	onSubmit     func()
	ariaLabel    string
	disabled     bool
}

// oneTimeCodeLength 返回按当前选项应用后验证码的实际位数，供默认本地化
// 文案使用；规则与 ui.OneTimeCodeElement.Length / Groups 一致。
func (c *oneTimeCodeConfig) oneTimeCodeLength() int {
	if len(c.groups) > 0 {
		n := 0
		for _, size := range c.groups {
			if size > 0 {
				n += size
			}
		}
		if n < 1 {
			return 1
		}
		return n
	}
	if c.length > 0 {
		return c.length
	}
	return 6
}

// OneTimeCodeLength 验证码位数（默认 6）。
func OneTimeCodeLength(n int) OneTimeCodeOption {
	return func(c *oneTimeCodeConfig) { c.length = n }
}

// OneTimeCodeGroups 把各位分组，组间显示短线（如 3, 3 显示 123-456），总位数
// 为各组之和。
func OneTimeCodeGroups(sizes ...int) OneTimeCodeOption {
	return func(c *oneTimeCodeConfig) { c.groups = append([]int(nil), sizes...) }
}

// OneTimeCodeMasked 输入内容以圆点遮蔽（密码式验证码）。开启后输入法与辅助
// 技术读不到内容。
func OneTimeCodeMasked(on bool) OneTimeCodeOption {
	return func(c *oneTimeCodeConfig) { c.masked = on }
}

// OneTimeCodeAlphanumeric 接受字母与数字（如 K7Q2PX）；默认仅数字。
func OneTimeCodeAlphanumeric() OneTimeCodeOption {
	return func(c *oneTimeCodeConfig) { c.alphanumeric = true }
}

// OneTimeCodeAccept 自定义接受的字符集：fn 返回该字符在验证码中的取值与是否
// 接受，替代默认的数字规则（与 OneTimeCodeAlphanumeric 同传时以本选项为准）。
func OneTimeCodeAccept(fn func(r rune) (rune, bool)) OneTimeCodeOption {
	return func(c *oneTimeCodeConfig) { c.accept = fn }
}

// OneTimeCodeOnComplete 填满最后一位时的回调（用户输入、粘贴或自动填充触发；
// 程序写信号不触发）。
func OneTimeCodeOnComplete(fn func(code string)) OneTimeCodeOption {
	return func(c *oneTimeCodeConfig) { c.onComplete = fn }
}

// OneTimeCodeOnSubmit 在输入框内按 Enter 的回调。
func OneTimeCodeOnSubmit(fn func()) OneTimeCodeOption {
	return func(c *oneTimeCodeConfig) { c.onSubmit = fn }
}

// OneTimeCodeAriaLabel 无障碍名称（替代默认的 Locale.OneTimeCodeLabelFormat，
// 默认「6 位验证码」）。
func OneTimeCodeAriaLabel(s string) OneTimeCodeOption {
	return func(c *oneTimeCodeConfig) { c.ariaLabel = s }
}

// OneTimeCodeDisabled 禁用输入（浅灰不可编辑）。
func OneTimeCodeDisabled(on bool) OneTimeCodeOption {
	return func(c *oneTimeCodeConfig) { c.disabled = on }
}

// OneTimeCodeInput 一次性验证码输入（MyGo 1.0 新增原生控件 ui.OneTimeCodeInput，
// antd Input.OTP 的对应物）：一组等宽方格，输入、粘贴、退格与方向键按格移动；
// 支持分组、字母数字、掩码与完成/提交回调。
//
//	code := ui.NewSignal("")
//	ant.OneTimeCodeInput(code,
//	    ant.OneTimeCodeGroups(3, 3),
//	    ant.OneTimeCodeOnComplete(func(v string) { verify(v) }),
//	)
func OneTimeCodeInput(value *ui.Signal[string], opts ...OneTimeCodeOption) ui.Element {
	cfg := &oneTimeCodeConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	el := ui.OneTimeCodeInput(value)
	if cfg.length > 0 {
		el = el.Length(cfg.length)
	}
	if len(cfg.groups) > 0 {
		el = el.Groups(cfg.groups...)
	}
	if cfg.alphanumeric {
		el = el.Alphanumeric()
	}
	if cfg.accept != nil {
		el = el.Accept(cfg.accept)
	}
	el = el.Masked(cfg.masked)
	if cfg.onComplete != nil {
		el = el.OnComplete(cfg.onComplete)
	}
	if cfg.onSubmit != nil {
		el = el.OnSubmit(cfg.onSubmit)
	}
	out := el.Element
	length := cfg.oneTimeCodeLength()
	defaultLabel := ""
	if format := loc().OneTimeCodeLabelFormat; format != "" {
		defaultLabel = sprintf(format, length)
	}
	label := cfg.ariaLabel
	if label == "" {
		label = defaultLabel
	}
	out = out.Label(label)
	// OneTimeCode 的原生默认占位由 MyGo 自己的语言设置生成；显式写入 ant 的
	// 本地化值，既让 ant.SetLocale 生效，也确保空框的占位与朗读名一致。
	out = out.Placeholder(defaultLabel)
	if cfg.disabled {
		out = out.Disabled(true)
	}
	return out
}

// ShortcutRecorderOption 定制 ShortcutRecorder。
type ShortcutRecorderOption func(*shortcutRecorderConfig)

type shortcutRecorderConfig struct {
	placeholder string
	ariaLabel   string
	validate    func(ui.KeyShortcut) error
	onRecording func(recording bool)
}

// ShortcutRecorderPlaceholder 未录制快捷键时显示的占位文案（默认取
// Locale.ShortcutRecorderPlaceholder，中文文案「录制快捷键」）。
func ShortcutRecorderPlaceholder(s string) ShortcutRecorderOption {
	return func(c *shortcutRecorderConfig) { c.placeholder = s }
}

// ShortcutRecorderAriaLabel 无障碍名称（挂在录制框外层的名称）。
//
// 已知上游限制（MyGo v1.0.0-beta.14）：ui.ShortcutRecorder 把真正可聚焦的
// 输入区作为内部子元素，Label 只作用于 ant 包装的外层容器（role=group）；
// 读屏/辅助技术聚焦录制框时读到的按钮名仍是当前快捷键（如 “Ctrl+Shift+K”），
// 不是这里给的应用名称。ant 层的 Element 无法触达内部子节点，在本仓库内不能
// 修正；需 MyGo 把 Label 传到其内部 focusable field（或暴露该 field 的句柄）。
// 选项与字段保留不变，上游修复后自动成为焦点名，无需改 API。
func ShortcutRecorderAriaLabel(s string) ShortcutRecorderOption {
	return func(c *shortcutRecorderConfig) { c.ariaLabel = s }
}

// ShortcutRecorderValidate 校验回调：返回非 nil 错误时拒绝该快捷键并把错误
// 文案显示在录制框中。
func ShortcutRecorderValidate(fn func(ui.KeyShortcut) error) ShortcutRecorderOption {
	return func(c *shortcutRecorderConfig) { c.validate = fn }
}

// ShortcutRecorderOnRecording 开始 / 结束录制时收到 true / false，应用可据此
// 暂停全局快捷键。
func ShortcutRecorderOnRecording(fn func(recording bool)) ShortcutRecorderOption {
	return func(c *shortcutRecorderConfig) { c.onRecording = fn }
}

// ShortcutRecorder 快捷键录制框（MyGo 1.0 新增原生控件 ui.ShortcutRecorder）：
// 点击或聚焦后按 Enter / Space 开始录制，按下带修饰键的按键或功能键即写入
// value；Esc 取消、Backspace / Delete 清空。
//
// 无障碍标题目前只命名外层容器，焦点朗读名仍为快捷键值，见
// ShortcutRecorderAriaLabel 的上游限制说明。
//
//	keys := ui.NewSignal(ui.KeyShortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyK})
//	ant.ShortcutRecorder(keys, ant.ShortcutRecorderAriaLabel("显示启动器"))
func ShortcutRecorder(value *ui.Signal[ui.KeyShortcut], opts ...ShortcutRecorderOption) ui.Element {
	cfg := &shortcutRecorderConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	el := ui.ShortcutRecorder(value)
	if cfg.placeholder != "" {
		el = el.Placeholder(cfg.placeholder)
	} else {
		el = el.Placeholder(loc().ShortcutRecorderPlaceholder)
	}
	if cfg.validate != nil {
		el = el.Validate(cfg.validate)
	}
	if cfg.onRecording != nil {
		el = el.OnRecording(cfg.onRecording)
	}
	out := el.Element
	if cfg.ariaLabel != "" {
		out = out.Label(cfg.ariaLabel)
	}
	return out
}

// PreviewCardOption 定制 PreviewCard。
type PreviewCardOption func(*previewCardConfig)

type previewCardConfig struct {
	open       *ui.Signal[bool]
	delay      time.Duration
	closeDelay time.Duration
	placement  ui.Placement
}

// PreviewCardOpen 受控开关：卡片开合时由 MyGo 写入该信号，应用也可直接置位
// 打开或关闭（如点击卡片内链接后关闭）。
func PreviewCardOpen(open *ui.Signal[bool]) PreviewCardOption {
	return func(c *previewCardConfig) { c.open = open }
}

// PreviewCardDelay 指针悬停或键盘聚焦多久后弹出卡片（默认 0.6 秒；负值立即）。
func PreviewCardDelay(d time.Duration) PreviewCardOption {
	return func(c *previewCardConfig) { c.delay = d }
}

// PreviewCardCloseDelay 指针离开触发器与卡片后多久关闭（默认 0.3 秒；负值立即）。
func PreviewCardCloseDelay(d time.Duration) PreviewCardOption {
	return func(c *previewCardConfig) { c.closeDelay = d }
}

// PreviewCardPlacement 卡片相对触发器的位置（默认在触发器下方居中、间隔 8px）。
func PreviewCardPlacement(p ui.Placement) PreviewCardOption {
	return func(c *previewCardConfig) { c.placement = p }
}

// PreviewCard 悬停预览卡片（MyGo 1.0 新增原生控件 ui.PreviewCard）：指针在
// anchor 上停留（或键盘聚焦）后弹出 richer 的内容预览，离开延迟关闭；卡片可
// 交互、Esc 或点击外部关闭。默认带 antd 浮层外观（与 Popover 同圆角描边阴影），
// 内容由 body 构建：
//
//	ant.PreviewCard(func() {
//	    ant.Link("@ada", "https://example.com/ada")
//	}, func() {
//	    ant.Title("Ada Lovelace", ant.H5)
//	    ant.Paragraph("分析机笔记作者")
//	})
func PreviewCard(anchor func(), body func(), opts ...PreviewCardOption) ui.Element {
	c := ui.Current()
	cfg := &previewCardConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	host := ui.Row()
	var anchorEl ui.Element
	host.Children(func() {
		anchorEl = ui.Row()
		anchorEl.Children(anchor)
	})
	ui.PreviewCard(anchorEl, func(panel ui.Element) {
		internal.PopupPanel(t, panel)
		box := ui.Column().Style(
			s.MinWidth(t.Space(44)),
			s.Padding(t.Space(3)),
			s.Gap(t.Space(1)),
		)
		box.Children(body)
	}, ui.PreviewCardOptions{
		Open:       cfg.open,
		Delay:      cfg.delay,
		CloseDelay: cfg.closeDelay,
		Placement:  cfg.placement,
	})
	return host
}
