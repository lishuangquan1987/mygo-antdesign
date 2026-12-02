package widgets

import (
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal"
)

// Switch 开关（antd Switch）。开为品牌色：
//
//	ant.Switch(c, &app.enabled, ant.OnChange(app.toggle))
//
// 尺寸对齐 antd：44×22 轨道、18px 圆形滑块、2px 内边距；选中为主色。
func Switch(c *ui.Context, on *bool, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		o(cfg)
	}
	return switchControl(c, on, cfg)
}

// switchControl 自绘 antd Switch 轨道与滑块（原生 Switch 尺寸固定 40×22）。
func switchControl(c *ui.Context, on *bool, cfg *controlConfig) ui.Element {
	t := c.Theme()
	track := ui.ButtonBase(c).
		Size(t.Space(11), t.Space(5.5)).
		Radius(t.Space(2.75)).
		AlignItems(ui.Center).
		// ButtonBase 默认把子级居中：滑块必须从轨道左端起排，
		// 关闭态才是「贴左 2px」，而不是浮在轨道中间。
		Justify(ui.Start).
		Role(ui.RoleSwitch)
	if cfg.label != "" {
		track.Label(cfg.label)
	} else {
		track.Label("开关")
	}
	switch {
	case cfg.loading:
		// antd loading：轨道底色退为承托色，显示旋转指示。
		track.Background(t.Accent.Mix(internal.LayoutBg(t), 0.62))
	case *on:
		track.Background(t.Accent)
	default:
		// antd 关闭态轨道 = colorText 25%（亮 #bfbfbf / 暗 白 25%）。
		// 用 t.Border（#d9d9d9）太浅，白滑块压上去几乎看不出轨道。
		track.Background(t.Text.Alpha(0.25))
	}
	if cfg.disabled {
		track.Disabled(true)
	}
	track.Children(func() {
		// 滑块始终存在：加载中也在轨道上，旋转指示放进滑块里。
		// （此前 loading 分支直接丢弃滑块、把 Spinner 画在轨道中央，
		// 开关看起来像一个加载中的药丸，不是 antd 的 Switch。）
		knob := ui.Box(c).
			Size(t.Space(4.5), t.Space(4.5)).
			Radius(t.Space(2.25)).
			Center().
			Background(t.Surface)
		if cfg.loading {
			// 滑块里的旋转指示：Spinner 的布局尺寸是字号的 1.25 倍，
			// 用 Scale 缩到滑块内部，布局仍占一个滑块宽。
			knob.Children(func() {
				ui.Spinner(c).TextColor(t.Accent).Scale(0.62, 0.62)
			})
		} else {
			knob.Children(func() {})
		}
		if *on {
			knob.MarginStart(t.Space(6))
		} else {
			knob.MarginStart(t.Space(0.5))
		}
	})
	if !cfg.disabled && !cfg.loading && track.Clicked() {
		*on = !*on
		if cfg.onChg != nil {
			cfg.onChg()
		}
	}
	return track
}

// SwitchWithLabel 带旁边文字的开关（组合 Switch + 标签文本）。
func SwitchWithLabel(c *ui.Context, on *bool, label string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{}
	for _, o := range opts {
		o(cfg)
	}
	t := c.Theme()
	row := ui.Row(c).Gap(t.Space(2)).AlignItems(ui.Center)
	row.Children(func() {
		switchControl(c, on, cfg)
		// antd：禁用控件的标签降为次要色。
		lblColor := t.Text
		if cfg.disabled {
			lblColor = t.TextMuted
		}
		lbl := ui.Text(c, label).TextColor(lblColor).FontSize(t.FontSize)
		if !cfg.disabled && lbl.Clicked() {
			*on = !*on
			if cfg.onChg != nil {
				cfg.onChg()
			}
		}
	})
	return row
}
