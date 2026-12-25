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
		// MyGo 1.0 的 OneTimeCode 读外层 Disabled 只拦输入，格子本身仍是
		// 白底深字；用统一透明度把整组格子做成可辨识的禁用观感（原生不
		// 暴露逐格禁用色，故不改单格颜色）。
		out = out.Disabled(true).DimDisabled(false).Style(s.Opacity(0.45))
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

// ShortcutRecorderAriaLabel 无障碍名称：直接命名可聚焦的录制字段，读屏先读
// 它再读当前快捷键；未设置时按钮名由占位文字 / 当前快捷键自然给出。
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

// ShortcutRecorder 快捷键录制框（ant 层按 MyGo ui.ShortcutRecorder 的行为
// 自绘，以修正其无障碍名称并让清空按钮跟随 ant.Locale）：
// 点击或聚焦后按 Enter / Space 开始录制，按下带修饰键的按键或功能键即写入
// value；Esc 取消、Backspace / Delete 清空。录制中按 Tab 焦点移走也会结束
// 录制（不改 value）。录到的组合键需带 Shift 以外的修饰键，或为 F1–F12。
//
// 与原生的差异：不接管窗口级按键捕获，也不检测菜单项快捷键冲突；录制只
// 作用于获得焦点的录制框。Validate 返回的错误文案显示在框内（Danger 色）
// 并保持录制；清空 / 取消按钮是不可 Tab 聚焦但可被读屏命名的按钮。
//
//	keys := ui.NewSignal(ui.KeyShortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyK})
//	ant.ShortcutRecorder(keys, ant.ShortcutRecorderAriaLabel("显示启动器"))
func ShortcutRecorder(value *ui.Signal[ui.KeyShortcut], opts ...ShortcutRecorderOption) ui.Element {
	c := ui.Current()
	cfg := &shortcutRecorderConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	placeholder := cfg.placeholder
	if placeholder == "" {
		placeholder = loc().ShortcutRecorderPlaceholder
	}
	recording := ui.NewSignal(false)
	refused := ui.NewSignal("")
	stop := func() {
		if !recording.Peek() {
			return
		}
		recording.Set(false)
		refused.Set("")
		if cfg.onRecording != nil {
			cfg.onRecording(false)
		}
	}
	start := func() {
		if recording.Peek() {
			return
		}
		refused.Set("")
		recording.Set(true)
		if cfg.onRecording != nil {
			cfg.onRecording(true)
		}
	}

	frame := inputFrame(t, &controlConfig{size: internal.SizeMiddle})
	frame.Children(func() {
		field := ui.ButtonBase().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Align(s.Center),
			s.Justify(s.Start),
			s.Gap(t.Space(1)),
			s.Padding(0, t.Space(0.5)),
			s.Radius(0),
		)
		if cfg.ariaLabel != "" {
			field = field.Label(cfg.ariaLabel)
		}
		field.Children(func() {
			ui.Text(func() string {
				if recording.Get() {
					if why := refused.Get(); why != "" {
						return why
					}
					return placeholder
				}
				if v := value.Get(); !v.IsZero() {
					return v.String()
				}
				return placeholder
			}).Style(
				s.SingleLine(true),
				s.FontSize(t.FontSize),
				s.TextColor(func() s.Color {
					switch {
					case recording.Get() && refused.Get() != "":
						return t.Danger
					case recording.Get() || value.Peek().IsZero():
						return internal.TextTertiary(t)
					}
					return t.Text
				}),
			)
		})
		field.OnClick(start)
		field.OnKey(func(k ui.KeyEvent) bool {
			if !recording.Peek() {
				return false
			}
			switch {
			case k.Key == ui.KeyUnknown:
				return true
			case k.Key == ui.KeyTab && k.Mods&^ui.Shift == 0:
				// 焦点移走，录制结束；OnFocus(false) 负责 stop。
				return false
			case k.Key == ui.KeyEscape && k.Mods == 0:
				stop()
				return true
			case (k.Key == ui.KeyBackspace || k.Key == ui.KeyDelete) && k.Mods == 0:
				value.Set(ui.KeyShortcut{})
				stop()
				return true
			}
			mods := k.Mods & (ui.Super | ui.Ctrl | ui.Alt | ui.Shift)
			if (k.Key < ui.KeyF1 || k.Key > ui.KeyF12) && mods&^ui.Shift == 0 {
				// 只带 Shift 的输入键 / 无修饰键的普通键不构成快捷键。
				return true
			}
			sc := ui.KeyShortcut{Mods: mods, Key: k.Key}
			if sc != value.Peek() {
				if cfg.validate != nil {
					if err := cfg.validate(sc); err != nil {
						refused.Set(err.Error())
						return true
					}
				}
				value.Set(sc)
			}
			stop()
			return true
		})
		field.OnFocus(func(in bool) {
			if !in {
				stop()
			}
		})
		// 清空 / 取消：保留非聚焦按钮（同原生），但名称走 Locale（不再是
		// 上游写死的英文 "Clear"），录制中读作「取消」。
		ui.Show(func() bool {
			return recording.Get() || !value.Get().IsZero()
		}, func() {
			x := ui.Box().Style(
				s.Width(t.Space(4)),
				s.Height(t.Space(4)),
				s.Radius(t.Space(2)),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.NoShrink(true),
			).Role(ui.RoleButton).Label(func() string {
				if recording.Get() {
					return loc().Cancel
				}
				return loc().Clear
			})
			x.Children(func() {
				clearIcon()
			})
			x.OnClick(func() {
				if recording.Peek() {
					stop()
					return
				}
				value.Set(ui.KeyShortcut{})
			})
		})
	})
	inputFocusRing(frame, t, &controlConfig{size: internal.SizeMiddle})
	return frame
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
