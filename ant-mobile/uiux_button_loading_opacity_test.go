package antmobile

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestUIUXButtonLoadingOpacity：antd-mobile 5.43.0
// es/components/button/button.js:26 定义 `disabled = props.disabled || loading`，
// :54 把 loading 也标记为 `adm-button-disabled`；button.css:85-87 的
// `.adm-button-disabled { opacity: 0.4 }`。本库 Button 原先只在 cfg.disabled
// 时加 `s.Opacity(0.4)`，而 DimDisabled(false) 取消了 ButtonBase 自身淡化，
// 所以 loading 主色实底按钮保持全不透明（仅 dot loader 自有 0.6）。
// 旧探针（390×260、Column padding16/gap12）：普通/加载/禁用同为 primary
// 实底时，左侧内边距采样普通 22,119,255；loading 也是 22,119,255（但
// Access Disabled=true、点击不回调）；disabled 已是 40% 合成的 162,201,255。
func TestUIUXButtonLoadingOpacity(t *testing.T) {
	clicked := 0
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
			Button("普通按钮", ButtonColor(ColorPrimary))
			Button("加载按钮", ButtonColor(ColorPrimary), ButtonLoading(true), ButtonOnClick(func() { clicked++ }))
			Button("禁用按钮", ButtonColor(ColorPrimary), ButtonDisabled(true))
		})
	}, 390, 260)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	pixel := func(name string) (ui.AccessInfo, colorRGB) {
		info, ok := tt.AccessByRole(ui.RoleButton, name)
		if !ok {
			t.Fatalf("找不到按钮 %s", name)
		}
		b := info.Bounds
		c := tt.Image().RGBAAt(int(b.X)+4, int(b.Y+b.H/2))
		return info, colorRGB{R: c.R, G: c.G, B: c.B}
	}
	normalInfo, normal := pixel("普通按钮")
	loadingInfo, loading := pixel("加载按钮")
	_, disabled := pixel("禁用按钮")
	if normalInfo.Disabled {
		t.Errorf("普通按钮不应为 disabled：info=%+v", normalInfo)
	}
	if !loadingInfo.Disabled {
		t.Errorf("loading Button 应为 disabled 状态：%+v", loadingInfo)
	}
	if loading != disabled {
		t.Errorf("loading 按钮实底 RGB=%v，应与 disabled 的 40%% 合成 %v 一致", loading, disabled)
	}
	if loading == normal {
		t.Errorf("loading 按钮实底 RGB=%v 仍与普通按钮相同（旧实现未整体淡化）", loading)
	}
	if int(disabled.R)-int(normal.R) < 50 {
		t.Errorf("实底采样差过小：normal=%v disabled=%v，疑似没采到背景", normal, disabled)
	}
	if err := tt.Click("加载按钮"); err == nil && clicked != 0 {
		t.Errorf("loading 按钮点击不应回调，clicked=%d", clicked)
	}
	// 普通 primary 按钮实底不应被本次改动牵连。
	if normal != (colorRGB{R: 22, G: 119, B: 255}) {
		t.Errorf("普通 primary 按钮实底=%v，want 22,119,255", normal)
	}
}

type colorRGB struct{ R, G, B uint8 }
