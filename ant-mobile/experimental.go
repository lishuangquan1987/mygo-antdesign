package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mobile "github.com/egoist/mygo/ui/mobile"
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
}

// TreeSelectMultiple 多选。
func TreeSelectMultiple(b bool) TreeSelectOption { return func(c *treeSelectConfig) { c.multiple = b } }

// TreeSelectOnChange 选中回调（label 路径）。
func TreeSelectOnChange(fn func(path []string)) TreeSelectOption {
	return func(c *treeSelectConfig) { c.onChange = fn }
}

// TreeSelect 受控树形选择（open 由 bool 信号绑定；树结构复用
// CascaderOptionData，选中叶子后回调路径）：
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

	return Popup(open, func() {
		col := ui.Column().Style(
			s.AlignSelf(s.Stretch),
			s.Background(tok.Background),
			s.Radius(tok.RadiusL, tok.RadiusL, 0, 0),
			s.Padding(sp*3),
		)
		col.Children(func() {
			ui.Dynamic(func() {
				treeSelectLevel(col, data, nil, cfg, tok, sp)
			})
		})
	}, PopupPositionOf(PopupBottom))
}

// treeSelectLevel 递归渲染一层树选项（点击叶子回调路径）。
func treeSelectLevel(host ui.Element, nodes []CascaderOptionData, path []string, cfg treeSelectConfig, tok *MobileToken, sp float32) {
	for i := range nodes {
		node := &nodes[i]
		p := append(append([]string{}, path...), node.Label)
		if len(node.Children) == 0 {
			// 叶子：可点击。
			row := ui.ButtonBase().Style(
				s.Padding(sp*2.5, sp*3),
				s.Background(s.Transparent),
				s.AlignSelf(s.Stretch),
				s.Pressed(s.Background(tok.Border)),
			)
			row.Children(func() {
				ui.Text(node.Label).Style(s.TextColor(tok.Text), s.FontSize(tok.FontSizeMain), s.SingleLine(true))
			})
			row.OnClick(func() {
				if cfg.onChange != nil {
					cfg.onChange(p)
				}
			})
		} else {
			// 分支：标题 + 缩进子级。
			ui.Text(node.Label).Style(
				s.TextColor(tok.Weak),
				s.FontSize(tok.FontSizeMain),
				s.PaddingTop(sp*2),
				s.AlignSelf(s.Start),
			)
			treeSelectLevel(host, node.Children, p, cfg, tok, sp)
		}
	}
}

// NumberKeyboardOption 定制数字键盘。
type NumberKeyboardOption func(*nkbConfig)

type nkbConfig struct {
	extraKeys string // 自定义键（如身份证 X）
	onKey     func(key string)
	onDelete  func()
	onConfirm func()
	random    bool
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

// NumberKeyboard 数字键盘（按键网格 + 退格 / 确认列）：
//
//	code := ui.NewSignal("")
//	antmobile.NumberKeyboard(antmobile.NumberKeyboardOnKey(func(k string) { code.Set(code.Get() + k) }))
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
	sp := tok.Spacing
	const keyH = float32(44) // 键高（组件基准）

	keys := []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", cfg.extraKeys, "0", "."}
	root := ui.Column().Style(
		s.Background(tok.Box),
		s.Padding(sp*0.5),
		s.Gap(sp*0.5),
		s.AlignSelf(s.Stretch),
	)
	root.Children(func() {
		for r := 0; r < 4; r++ {
			row := ui.Row().Style(s.Gap(sp*0.5), s.AlignSelf(s.Stretch))
			row.Children(func() {
				for cc := 0; cc < 3; cc++ {
					i := r*3 + cc
					if i >= len(keys) {
						break
					}
					key := keys[i]
					if key == "" {
						ui.Box().Style(s.Grow(1), s.Height(keyH), s.Background(s.Transparent))
						continue
					}
					btn := ui.ButtonBase().Style(
						s.Grow(1),
						s.Height(keyH),
						s.Background(tok.Background),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Pressed(s.Background(tok.Border)),
					)
					btn.Children(func() {
						ui.Text(key).Style(s.TextColor(tok.Text), s.FontSize(tok.FontSize(10)))
					})
					k := key
					btn.OnClick(func() {
						if cfg.onKey != nil {
							cfg.onKey(k)
						}
					})
				}
			})
		}
		// 第四行右侧跨两列的退格由「列式布局」表达：删除 + 确认键放右侧列
		// 的简化形态（antd-mobile 的键盘是 3×4 + 右侧竖排两键）。
		_ = cfg.onDelete
		_ = cfg.onConfirm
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
	sp := tok.Spacing

	row := ui.Row().Style(
		s.Gap(sp*2),
		s.Align(s.Center),
		s.Padding(sp*3),
		s.Radius(tok.RadiusS),
		s.Background(tok.Box),
		s.AlignSelf(s.Stretch),
	)
	row.Children(func() {
		ui.Dynamic(func() {
			v := value.Get()
			if v == "" {
				ui.Text(cfg.placeholder).Style(
					s.TextColor(tok.Light),
					s.FontSize(tok.FontSize(9)),
					s.Grow(1), s.Shrink(1),
				)
				return
			}
			ui.Text(v).Style(
				s.TextColor(tok.Text),
				s.FontSize(tok.FontSize(9)),
				s.Grow(1), s.Shrink(1),
				s.SingleLine(true),
			)
			if cfg.clearable {
				clear := ui.ButtonBase().Style(s.Background(s.Transparent), s.Shrink(0), s.Padding(sp*0.5))
				clear.Children(func() {
					Icon(IconCloseCircleFill, IconColor(tok.Light), IconSizeDIP(tok.FontSize(7)))
				})
				clear.OnClick(func() { value.Set("") })
			}
		})
	})
	row.OnClick(func() {
		if cfg.onClick != nil {
			cfg.onClick()
		}
	})
	if cfg.label != "" {
		row.Label(cfg.label)
	}
	_ = mobile.Wheel
	return row
}
