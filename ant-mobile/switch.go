package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Switch（antd-mobile v5.43.0 Switch 换肤，docs/design/16 §6.5）。
//
// 与 ui/mobile.Switch 语义不同：这里是 antd-mobile 的尺寸与配色（51×31、
// 2px 白描边、圆角全圆、选中主色底），不跟随系统 Look。
//
// 视觉规格（switch.less）：轨道 51×31（选中主色底、未选中 Border 灰底）、
// 描边 2px、把手 = 轨道高-2×2（白色、阴影）、全圆角；禁用 40% 不透明度；
// loading 时把手内转圈、点击拦截。

// SwitchOption 定制开关。
type SwitchOption func(*switchConfig)

type switchConfig struct {
	disabled bool
	loading  bool
	onChange func()
	label    string
}

// SwitchDisabled 禁用（不响应点击，40% 不透明度）。
func SwitchDisabled(b bool) SwitchOption { return func(c *switchConfig) { c.disabled = b } }

// SwitchLoading 加载中（把手内转圈、点击拦截）。
func SwitchLoading(b bool) SwitchOption { return func(c *switchConfig) { c.loading = b } }

// SwitchOnChange 状态切换回调（切换后的新值由信号持有）。
func SwitchOnChange(fn func()) SwitchOption { return func(c *switchConfig) { c.onChange = fn } }

// SwitchAriaLabel 无障碍朗读名。
func SwitchAriaLabel(label string) SwitchOption { return func(c *switchConfig) { c.label = label } }

// Switch 受控开关（状态由信号绑定）：
//
//	on := ui.NewSignal(false)
//	antmobile.Switch(on, antmobile.SwitchOnChange(func() { ... }))
func Switch(on *ui.Signal[bool], opts ...SwitchOption) ui.Element {
	if on == nil {
		panic("antmobile.Switch: on signal must not be nil")
	}
	cfg := switchConfig{}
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
		trW = float32(51) // switch.less --width: 51px（组件基准）
		trH = float32(31) // --height: 31px
		bw  = float32(2)  // --border-width: 2px
	)
	spinSize := float32(14) // switch.less spin-icon 14×14（组件基准）
	handle := trH - 2*bw
	el := ui.ButtonBase().Style(
		s.Width(trW), s.Height(trH),
		s.Radius(trH),
		s.AlignSelf(s.Start),
		s.Shrink(0),
	)
	el.Style(s.Dynamic(func() s.Attr {
		if on.Get() {
			return s.Background(tok.Primary)
		}
		return s.Background(tok.Border)
	}))
	el.Children(func() {
		// 滑块位置随选中信号移动（左 bw / 右对齐）。
		inner := ui.Row().Style(
			s.Position(s.Absolute), s.Top(bw),
			s.Left(func() float32 {
				if on.Get() {
					return trW - bw - handle
				}
				return bw
			}),
			s.Width(handle), s.Height(handle),
			s.Radius(handle),
			s.Background(tok.TextLightSolid),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Shadow(s.BoxShadow{Y: 2, Blur: 11.5, Spread: 0, Color: s.RGB(0, 0, 0).Alpha(0.08)}),
		)
		if cfg.loading {
			inner.Children(func() {
				ui.Spinner().Style(s.Width(spinSize), s.Height(spinSize), s.TextColor(tok.Weak))
			})
		}
	})
	guard := cfg.disabled || cfg.loading
	el.Disabled(guard).DimDisabled(false)
	if cfg.disabled {
		el.Style(s.Opacity(0.4))
	}
	if cfg.label != "" {
		el.Label(cfg.label)
	}
	el.OnClick(func() {
		if guard {
			return
		}
		on.Set(!on.Get())
		if cfg.onChange != nil {
			cfg.onChange()
		}
	})
	return el
}
