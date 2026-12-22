package antmobile

import (
	"time"

	"math/rand/v2"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TreeSelect / NumberKeyboard / VirtualInput
// （antd-mobile v5.43.0 Experimental，docs/design/16 §6.8）。
//
// Experimental — 对齐 antd-mobile v5.43.0 实验性接口，后续可能随上游调整。

// TreeSelectOption 定制树形选择。
type TreeSelectOption func(*treeSelectConfig)

type treeSelectConfig struct {
	multiple bool
	onChange func(path []string)
	onCheck  func(path []string, checked bool)
}

// TreeSelectMultiple 多选。
func TreeSelectMultiple(b bool) TreeSelectOption { return func(c *treeSelectConfig) { c.multiple = b } }

// TreeSelectOnChange 选中回调（label 路径）。
func TreeSelectOnChange(fn func(path []string)) TreeSelectOption {
	return func(c *treeSelectConfig) { c.onChange = fn }
}

// TreeSelectOnCheck 多选勾选状态回调（仅 TreeSelectMultiple 时触发；
// path 为 label 路径，checked = true 为勾选、false 为取消，先于 OnChange）。
func TreeSelectOnCheck(fn func(path []string, checked bool)) TreeSelectOption {
	return func(c *treeSelectConfig) { c.onCheck = fn }
}

// TreeSelect 受控树形选择（open 由 bool 信号绑定；树结构复用
// CascaderOptionData；单选点击叶子即回调并关闭，多选（TreeSelectMultiple）
// 逐项勾选/取消）：
//
//	open := ui.NewSignal(false)
//	antmobile.TreeSelect(open, data, TreeSelectOnChange(func(path []string) {}))
func TreeSelect(open *ui.Signal[bool], data []CascaderOptionData, opts ...TreeSelectOption) ui.Element {
	if open == nil {
		panic("antmobile.TreeSelect: open signal must not be nil")
	}
	cfg := treeSelectConfig{}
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
	sel := ui.NewSet[string]()

	return Popup(open, func() {
		col := ui.Column().Style(
			s.AlignSelf(s.Stretch),
			s.Background(tok.Background),
			s.Radius(tok.RadiusL, tok.RadiusL, 0, 0),
			s.Padding(sp*3),
		)
		col.Children(func() {
			treeSelectLevel(data, nil, 0, cfg, tok, sp, sel, open)
		})
	}, PopupPositionOf(PopupBottom),
		// 单选点叶子会自行关闭；多选只切换勾选，不关闭弹层，必须提供
		// 明确可用的关闭途径（遮罩点击 + 右上关闭按钮），否则弹层无法退出。
		PopupCloseOnMaskClick(true),
		PopupShowCloseIcon(true))
}

// treeSelectLevel 递归渲染一层树选项（点击叶子回调路径；depth 控制子级缩进）。
func treeSelectLevel(nodes []CascaderOptionData, path []string, depth int, cfg treeSelectConfig, tok *MobileToken, sp float32, sel *ui.Set[string], open *ui.Signal[bool]) {
	indent := sp * float32(3+depth*4)
	for i := range nodes {
		node := &nodes[i]
		p := append(append([]string{}, path...), node.Label)
		key := strings.Join(p, "\x00")
		if len(node.Children) == 0 {
			// 叶子：可点击（多选时行尾显示主色对勾）。
			row := ui.ButtonBase().Style(
				s.Padding(sp*2.5, indent),
				s.Background(s.Transparent),
				s.AlignSelf(s.Stretch),
				s.Pressed(s.Background(tok.Border)),
			)
			if cfg.multiple {
				row.Role(ui.RoleCheckBox).Checked(func() bool { return sel.Has(key) })
			}
			row.Children(func() {
				ui.Text(node.Label).Style(
					s.TextColor(tok.Text),
					s.FontSize(tok.FontSizeMain),
					s.Grow(1), s.Shrink(1),
					s.SingleLine(true),
				)
				if cfg.multiple {
					ui.Dynamic(func() {
						if sel.Has(key) {
							Icon(IconCheckOutline, IconColor(tok.Primary), IconSizeDIP(tok.FontSize(9)))
						}
					})
				}
			})
			row.OnClick(func() {
				if cfg.multiple {
					checked := !sel.Has(key)
					sel.Toggle(key)
					if cfg.onCheck != nil {
						cfg.onCheck(p, checked)
					}
				} else {
					open.Set(false)
				}
				if cfg.onChange != nil {
					cfg.onChange(p)
				}
			})
		} else {
			// 分支：标题 + 缩进子级。
			ui.Text(node.Label).Style(
				s.TextColor(tok.Weak),
				s.FontSize(tok.FontSizeMain),
				s.Padding(sp*2, indent, 0, indent),
				s.AlignSelf(s.Stretch),
			)
			treeSelectLevel(node.Children, p, depth+1, cfg, tok, sp, sel, open)
		}
	}
}

// NumberKeyboardOption 定制数字键盘。
type NumberKeyboardOption func(*nkbConfig)

type nkbConfig struct {
	extraKeys   string // 自定义键（如身份证 X / 小数点）
	confirmText string // 确认键文案；空 = 默认 4×3 网格无右侧列
	onKey       func(key string)
	onDelete    func()
	onConfirm   func()
	random      bool
}

// NumberKeyboardOnKey 按键回调（数字 / 自定义键）。
func NumberKeyboardOnKey(fn func(key string)) NumberKeyboardOption {
	return func(c *nkbConfig) { c.onKey = fn }
}

// NumberKeyboardOnDelete 退格回调。
func NumberKeyboardOnDelete(fn func()) NumberKeyboardOption {
	return func(c *nkbConfig) { c.onDelete = fn }
}

// NumberKeyboardOnConfirm 确认回调。
func NumberKeyboardOnConfirm(fn func()) NumberKeyboardOption {
	return func(c *nkbConfig) { c.onConfirm = fn }
}

// NumberKeyboardExtra 自定义键（默认键盘无；传入如 "X" 显示在 0 旁）。
func NumberKeyboardExtra(key string) NumberKeyboardOption {
	return func(c *nkbConfig) { c.extraKeys = key }
}

// NumberKeyboardRandom 随机键位（安全键盘）。
func NumberKeyboardRandom(b bool) NumberKeyboardOption { return func(c *nkbConfig) { c.random = b } }

// NumberKeyboardConfirmText 显示右侧竖排确认键（退格 48px + 确认 144px，占
// 25% 宽），0 键随之变为 2/3 宽。空（默认）时为 antd-mobile 默认的 4×3
// 等宽网格：1–9、最后一行 [自定义键 | 0 | 退格]，没有确认键；需要
// NumberKeyboardOnConfirm 时请显式传入文案（如「确定」）。
func NumberKeyboardConfirmText(text string) NumberKeyboardOption {
	return func(c *nkbConfig) { c.confirmText = text }
}

// NumberKeyboard 数字键盘（对齐 antd-mobile number-keyboard.js / css）：
//
//   - 默认（confirmText 为空）：4×3 等宽网格，1–9 + 最后一行
//     [自定义键 | 0 | 退格]；无确认键、无右侧列。
//
//   - 传 NumberKeyboardConfirmText("确定")：1–9 之后最后一行是 0（2/3 宽）
//
//   - 自定义键 / 占位（1/3），右侧 25% 为退格 48 + 确认 144 竖排。
//
//   - 退格键支持长按：按住 700ms 后每 150ms 连续删除（antd 同）；点击仍
//     删除一次。随机键位只打乱 1–9。
//
//     code := ui.NewSignal("")
//     antmobile.NumberKeyboard(antmobile.NumberKeyboardOnKey(func(k string) { code.Set(code.Get() + k) }))
func NumberKeyboard(opts ...NumberKeyboardOption) ui.Element {
	cfg := nkbConfig{}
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
	const (
		keyH      = float32(48)  // number-keyboard.css key height 48px
		okH       = float32(144) // confirm key height 144px（3 行）
		keyFont   = float32(22)  // key font-size 22px
		okFont    = float32(16)  // confirm font-size 16px
		keyBorder = float32(1)
	)

	digits := []string{"1", "2", "3", "4", "5", "6", "7", "8", "9"}
	if cfg.random {
		rand.Shuffle(len(digits), func(i, j int) { digits[i], digits[j] = digits[j], digits[i] })
	}
	root := ui.Column().Style(
		s.AlignSelf(s.Stretch),
		s.Background(tok.Box),
	)
	// keyStyle 主键区单键：上 / 右边框（底 / 左无边框，antd key base）。
	keyAttrs := func(lastCol bool) []s.Attr {
		if lastCol {
			return []s.Attr{
				s.Height(keyH),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.BorderWidth(keyBorder, 0, 0, 0),
				s.BorderColor(tok.Border),
			}
		}
		return []s.Attr{
			s.Height(keyH),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.BorderWidth(keyBorder, keyBorder, 0, 0),
			s.BorderColor(tok.Border),
		}
	}
	// 退格长按连续删除（antd: touchstart 后 700ms 删一次，随后每 150ms 一次；
	// touchend 停表后 click 再删一次）。
	var holdCancel, repeatCancel func()
	stopRepeat := func() {
		if holdCancel != nil {
			holdCancel()
			holdCancel = nil
		}
		if repeatCancel != nil {
			repeatCancel()
			repeatCancel = nil
		}
	}
	deleteOnce := func() {
		if cfg.onDelete != nil {
			cfg.onDelete()
		}
	}
	startRepeat := func() {
		stopRepeat()
		var tick func()
		tick = func() {
			deleteOnce()
			repeatCancel = c.After(150*time.Millisecond, tick)
		}
		holdCancel = c.After(700*time.Millisecond, func() {
			holdCancel = nil
			tick()
		})
	}
	ui.OnCleanup(stopRepeat)
	attachRepeat := func(btn ui.Element) {
		btn.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				startRepeat()
			case ui.PointerRelease, ui.PointerCancel:
				stopRepeat()
			}
		})
	}
	renderDigitRow := func(keys []string) {
		row := ui.Row().Style(s.AlignSelf(s.Stretch), s.Align(s.Stretch))
		row.Children(func() {
			for ci, key := range keys {
				lastCol := ci == len(keys)-1
				btn := ui.ButtonBase().Style(append(keyAttrs(lastCol),
					s.Grow(1), s.Shrink(1), s.Basis(0),
					s.Background(tok.Background),
					s.Pressed(s.Background(darken(tok.Background, 0.1))),
				)...)
				k := key
				btn.Children(func() {
					ui.Text(key).Style(
						s.TextColor(tok.Text),
						s.FontSize(keyFont),
					)
				})
				btn.OnClick(func() {
					if cfg.onKey != nil {
						cfg.onKey(k)
					}
				})
			}
		})
	}
	renderBackspace := func(lastCol bool) {
		del := ui.ButtonBase().Style(append(keyAttrs(lastCol),
			s.Grow(1), s.Shrink(1), s.Basis(0),
			s.Background(tok.Background),
			s.Pressed(s.Background(darken(tok.Background, 0.1))),
		)...)
		del.Label(loc().KeyboardDelete)
		del.Children(func() {
			Icon(IconTextDeletionOutline, IconColor(tok.Text), IconSizeDIP(keyFont))
		})
		del.OnClick(func() {
			stopRepeat()
			deleteOnce()
		})
		attachRepeat(del)
	}
	renderZero := func(grow float32, lastCol bool) {
		zero := ui.ButtonBase().Style(append(keyAttrs(lastCol),
			s.Grow(grow), s.Shrink(1), s.Basis(0),
			s.Background(tok.Background),
			s.Pressed(s.Background(darken(tok.Background, 0.1))),
		)...)
		zero.Children(func() {
			ui.Text("0").Style(s.TextColor(tok.Text), s.FontSize(keyFont))
		})
		zero.OnClick(func() {
			if cfg.onKey != nil {
				cfg.onKey("0")
			}
		})
	}
	renderExtra := func(lastCol bool) {
		if cfg.extraKeys == "" {
			// 空位占位：保留格线但不响应点击（antd customKey 为空）。
			ui.Box().Style(append(keyAttrs(lastCol),
				s.Grow(1), s.Shrink(1), s.Basis(0),
				s.Background(tok.Box),
			)...)
			return
		}
		extra := ui.ButtonBase().Style(append(keyAttrs(lastCol),
			s.Grow(1), s.Shrink(1), s.Basis(0),
			s.Background(tok.Background),
			s.Pressed(s.Background(darken(tok.Background, 0.1))),
		)...)
		extra.Children(func() {
			ui.Text(cfg.extraKeys).Style(s.TextColor(tok.Text), s.FontSize(keyFont))
		})
		k := cfg.extraKeys
		extra.OnClick(func() {
			if cfg.onKey != nil {
				cfg.onKey(k)
			}
		})
	}

	root.Children(func() {
		if cfg.confirmText == "" {
			// 默认 4×3 等宽网格（无确认列）。
			renderDigitRow(digits[0:3])
			renderDigitRow(digits[3:6])
			renderDigitRow(digits[6:9])
			row := ui.Row().Style(s.AlignSelf(s.Stretch), s.Align(s.Stretch))
			row.Children(func() {
				renderExtra(false)
				renderZero(1, false)
				renderBackspace(true)
			})
			// 底部安全区（白色底）。
			footer := ui.Column().Style(s.AlignSelf(s.Stretch), s.Background(tok.Background))
			footer.Children(func() {
				SafeArea(SafeAreaBottom)
			})
			return
		}
		// 有确认键：主键区 75% + 右侧 25% 退格 / 确认列。
		wrapper := ui.Row().Style(
			s.AlignSelf(s.Stretch),
			s.Align(s.Stretch),
			s.Height(keyH*4),
			s.Shrink(0),
		)
		wrapper.Children(func() {
			// 主键区（flex: 1）：1-9 三行 + 第四行「0」（占 2/3 宽）+ 自定义键（1/3）。
			main := ui.Column().Style(s.Grow(3), s.Shrink(1), s.Basis(0), s.MinWidth(0))
			main.Children(func() {
				renderDigitRow(digits[0:3])
				renderDigitRow(digits[3:6])
				renderDigitRow(digits[6:9])
				row := ui.Row().Style(s.AlignSelf(s.Stretch), s.Align(s.Stretch))
				row.Children(func() {
					// '0'：key-mid（flex-basis 66.67%）。
					renderZero(2, false)
					// 自定义键（空 = 透明占位键，保留格线）。
					renderExtra(true)
				})
			})
			// 右侧确认列（宽 25%）：退格 48 + 确认 144。
			side := ui.Column().Style(s.Grow(1), s.Shrink(1), s.Basis(0), s.MinWidth(0))
			side.Children(func() {
				del := ui.ButtonBase().Style(
					s.Height(keyH),
					s.Shrink(0),
					s.Background(tok.Background),
					s.BorderWidth(keyBorder, 0, 0, keyBorder),
					s.BorderColor(tok.Border),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Pressed(s.Background(darken(tok.Background, 0.1))),
				)
				del.Label(loc().KeyboardDelete)
				del.Children(func() {
					Icon(IconTextDeletionOutline, IconColor(tok.Text), IconSizeDIP(keyFont))
				})
				del.OnClick(func() {
					stopRepeat()
					deleteOnce()
				})
				attachRepeat(del)
				confirm := ui.ButtonBase().Style(
					s.Height(okH),
					s.Shrink(0),
					s.Background(tok.Primary),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Pressed(s.Background(darken(tok.Primary, 0.1))),
				)
				confirm.Label(cfg.confirmText)
				confirm.Children(func() {
					ui.Text(cfg.confirmText).Style(
						s.TextColor(tok.TextLightSolid),
						s.FontSize(okFont),
					)
				})
				confirm.OnClick(func() {
					if cfg.onConfirm != nil {
						cfg.onConfirm()
					}
				})
			})
		})
		// 底部安全区（白色底）。
		footer := ui.Column().Style(s.AlignSelf(s.Stretch), s.Background(tok.Background))
		footer.Children(func() {
			SafeArea(SafeAreaBottom)
		})
	})
	return root
}

// VirtualInputOption 定制虚拟输入框。
type VirtualInputOption func(*virtualConfig)

type virtualConfig struct {
	placeholder string
	clearable   bool
	onClick     func()
	label       string
}

// VirtualInputPlaceholder 占位文案。
func VirtualInputPlaceholder(text string) VirtualInputOption {
	return func(c *virtualConfig) { c.placeholder = text }
}

// VirtualInputClearable 显示清除按钮。
func VirtualInputClearable(b bool) VirtualInputOption {
	return func(c *virtualConfig) { c.clearable = b }
}

// VirtualInputOnClick 点击回调（弹出 NumberKeyboard 等由应用驱动）。
func VirtualInputOnClick(fn func()) VirtualInputOption {
	return func(c *virtualConfig) { c.onClick = fn }
}

// VirtualInputAriaLabel 无障碍朗读名。
func VirtualInputAriaLabel(label string) VirtualInputOption {
	return func(c *virtualConfig) { c.label = label }
}

// VirtualInput 只读展示框（禁用系统键盘，点击后由应用弹出虚拟键盘）：
//
//	val := ui.NewSignal("")
//	antmobile.VirtualInput(val, VirtualInputPlaceholder("请输入验证码"))
func VirtualInput(value *ui.Signal[string], opts ...VirtualInputOption) ui.Element {
	if value == nil {
		panic("antmobile.VirtualInput: value signal must not be nil")
	}
	cfg := virtualConfig{}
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
	focused := ui.NewSignal(false)
	root := ui.Row().Style(
		s.AlignSelf(s.Stretch),
		s.Align(s.Center),
		s.MinHeight(tok.FontSize9*1.5),
		s.LineHeight(1.5),
	)
	root.Focusable().FocusRing(false).Role(ui.RoleTextField)
	root.Value(func() string { return value.Get() })
	if cfg.placeholder != "" {
		root.Placeholder(cfg.placeholder)
	}
	root.Children(func() {
		ui.Dynamic(func() {
			v := value.Get()
			if v == "" {
				ui.Text(cfg.placeholder).Style(
					s.TextColor(tok.Light),
					s.FontSize(tok.FontSize9),
					s.LineHeight(1.5),
					s.Grow(1), s.Shrink(1),
					s.SingleLine(true),
				)
			} else {
				ui.Text(v).Style(
					s.TextColor(tok.Text),
					s.FontSize(tok.FontSize9),
					s.LineHeight(1.5),
					s.Grow(1), s.Shrink(1),
					s.SingleLine(true),
				)
			}
			if cfg.clearable && v != "" && focused.Get() {
				clearName := loc().Clear
				if clearName == "" {
					clearName = DefaultLocale().Clear
				}
				clear := ui.Box().Style(
					s.Shrink(0), s.MarginStart(tok.Space(2)), s.Padding(tok.Space(0.75)),
					s.TextColor(tok.Light),
				)
				clear.Children(func() {
					Icon(IconCloseCircleFill, IconSizeDIP(tok.FontSize6))
				})
				makeClickable(clear, clearName, func() {
					value.Set("")
					root.Focus()
				})
				// 焦点从根移到清除按钮时根会 OnFocus(false)；清除按钮自己接住
				// 焦点并保持 focused=true，否则 Dynamic 会把它重建掉，点击/Enter
				// 还没触发回调按钮就消失了。
				clear.KeepFocus()
				clear.OnFocus(func(in bool) { focused.Set(in) })
			}
		})
	})
	// 聚焦光标：2px 宽、1.1em 高，1s linear 闪烁（60% 亮 -> 80% 淡出 -> 熄灭）。
	root.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !focused.Peek() {
			return
		}
		v := value.Peek()
		if v == "" {
			return
		}
		alpha := float32(1)
		if !p.ReduceMotion() {
			phase := float32(p.Now().UnixMilli()%1000) / 1000
			switch {
			case phase < 0.6:
				alpha = 1
			case phase < 0.8:
				alpha = 1 - (phase-0.6)/0.2
			default:
				alpha = 0
			}
			p.RepaintAfter(16 * time.Millisecond)
		}
		if alpha <= 0 {
			return
		}
		line := p.ShapeText(v, s.FontSize(tok.FontSize9), 0)
		x := r.X + line.Width
		h := tok.FontSize9 * 1.3 * 0.95
		cy := r.Y + r.H/2
		p.Fill(ui.Rect{X: x, Y: cy - h/2, W: 2, H: h}, tok.Primary.Alpha(alpha), 1)
	})
	root.OnFocus(func(in bool) { focused.Set(in) })
	root.OnClick(func() {
		root.Focus()
		if cfg.onClick != nil {
			cfg.onClick()
		}
	})
	if cfg.label != "" {
		root.Label(cfg.label)
	} else if cfg.placeholder != "" {
		// 与原生输入框的 placeholder 读屏习惯一致：没有显式标签时以占位文案作
		// 为 textfield 的可访问名，而不是只留下一个无名的文本框。
		root.Label(cfg.placeholder)
	}
	return root
}
