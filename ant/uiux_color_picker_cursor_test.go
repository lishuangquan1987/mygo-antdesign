package ant_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXColorPickerCursor：antd 6.7.2 color-picker/style/index.js:203-212
// 的 .ant-color-picker-trigger 设 cursor:pointer；同文件 :236-243 的
// .ant-color-picker-trigger-disabled 覆盖为 cursor:not-allowed。v1
// ant/media.go 的 ColorPicker 自绘 32px ButtonBase 触发器（Small / Large 为
// 24 / 40；紧凑密度按 ControlHeight 缩为 18 / 24 / 30），改前启用与禁用
// 均未设 cursor、全 default。Round47 仅按 cfg.disabled 给trigger 根设置
// CursorPointer / CursorNotAllowed；不改颜色块、边角圆角、hover 描边、
// 弹层打开/关闭、内部原生取色面板、布局/几何/动画/API/token/golden/v2。
// 边界：只覆盖 ColorPicker 的触发器根（含色块子节点区域）；antd
// color-picker/style/picker.js:37 的取色手柄 pointer、presets/clear 等
// 面板内部 cursor 不覆盖——v1 的 ColorPicker 弹层及 ColorPanel 用 MyGo
// 原生 ui.ColorPicker，无 antd 的对应手柄 DOM/API。触发器无独立 Disabled
// API控制鼠标样式之外的禁用语义，旧 Access 保持：启用 RoleButton/
// Focusable=true/Disabled=false，Disabled(true) 后 RoleButton/Focusable=false/
// Disabled=true；AriaLabel 可替换默认名「选择颜色」。未声称 user-select。
func TestUIUXColorPickerCursor(t *testing.T) {
	checkPoint := func(t *testing.T, tt *ui.Tester, x, y float32, want ui.Cursor, what string) {
		t.Helper()
		tt.Move(x, y)
		tt.Frame()
		if got := tt.Cursor(); got != want {
			t.Fatalf("%s (%.1f,%.1f) cursor = %v，want %v", what, x, y, got, want)
		}
	}
	checkRect := func(t *testing.T, tt *ui.Tester, b ui.Rect, want ui.Cursor, what string) {
		t.Helper()
		if b.W <= 2 || b.H <= 2 {
			t.Fatalf("%s bounds=%+v 太小", what, b)
		}
		// 中心、四角内缩 1px、四角与四边中点贴边内 0.5px 共 13 点。
		for _, p := range []ui.Point{
			{X: b.X + b.W/2, Y: b.Y + b.H/2},
			{X: b.X + 0.5, Y: b.Y + 0.5},
			{X: b.X + b.W - 0.5, Y: b.Y + 0.5},
			{X: b.X + 0.5, Y: b.Y + b.H - 0.5},
			{X: b.X + b.W - 0.5, Y: b.Y + b.H - 0.5},
			{X: b.X + 0.5, Y: b.Y + b.H/2},
			{X: b.X + b.W - 0.5, Y: b.Y + b.H/2},
			{X: b.X + b.W/2, Y: b.Y + 0.5},
			{X: b.X + b.W/2, Y: b.Y + b.H - 0.5},
			{X: b.X + 1, Y: b.Y + 1},
			{X: b.X + b.W - 2, Y: b.Y + 1},
			{X: b.X + 1, Y: b.Y + b.H - 2},
			{X: b.X + b.W - 2, Y: b.Y + b.H - 2},
		} {
			checkPoint(t, tt, p.X, p.Y, want, what)
		}
	}
	pickerAccess := func(t *testing.T, tt *ui.Tester, name string, disabled bool) ui.Rect {
		t.Helper()
		info, ok := tt.Access(name)
		if !ok {
			t.Fatalf("找不到 ColorPicker Access %q", name)
		}
		if info.Role != ui.RoleButton || info.Name != name {
			t.Fatalf("%q Role=%v Name=%q，want RoleButton/同名", name, info.Role, info.Name)
		}
		if info.Disabled != disabled || info.Focusable != !disabled {
			t.Fatalf("%q Disabled=%v Focusable=%v，want %v/%v",
				name, info.Disabled, info.Focusable, disabled, !disabled)
		}
		if info.Bounds.W <= 0 || info.Bounds.H <= 0 {
			t.Fatalf("%q bounds=%+v 不可见", name, info.Bounds)
		}
		return info.Bounds
	}
	checkOutside := func(t *testing.T, tt *ui.Tester, b ui.Rect, what string) {
		t.Helper()
		cx, cy := b.X+b.W/2, b.Y+b.H/2
		checkPoint(t, tt, b.X-2, cy, ui.CursorDefault, what+" 左外")
		checkPoint(t, tt, b.X+b.W+2, cy, ui.CursorDefault, what+" 右外")
		checkPoint(t, tt, cx, b.Y-2, ui.CursorDefault, what+" 上外")
		checkPoint(t, tt, cx, b.Y+b.H+2, ui.CursorDefault, what+" 下外")
	}
	themes := []struct {
		name    string
		apply   func(*ui.Context)
		heights [3]float32 // small, middle, large（标准 24/32/40；Compact 18/24/30）
	}{
		{"light_standard", func(c *ui.Context) { ant.Apply(c, ant.Light()) }, [3]float32{24, 32, 40}},
		{"light_compact", func(c *ui.Context) { ant.Apply(c, ant.Light(ant.WithDensity(ant.Compact))) }, [3]float32{18, 24, 30}},
		{"dark_standard", func(c *ui.Context) { ant.Apply(c, ant.Dark()) }, [3]float32{24, 32, 40}},
		{"dark_compact", func(c *ui.Context) { ant.Apply(c, ant.Dark(ant.WithDensity(ant.Compact))) }, [3]float32{18, 24, 30}},
	}

	t.Run("default_pointer_press_and_popup", func(t *testing.T) {
		color := ui.Hex("#1677ff")
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() { ant.ColorPicker(c, &color) })
		}, 640, 480)
		tt.Frame()
		before := len(tt.AccessAll())
		if before != 1 {
			t.Fatalf("关闭态 AccessAll=%d，want 1", before)
		}
		b := pickerAccess(t, tt, "选择颜色", false)
		if b.W != 32 || b.H != 32 {
			t.Fatalf("默认 ColorPicker bounds=%+v，want 32×32", b)
		}
		checkRect(t, tt, b, ui.CursorPointer, "默认 ColorPicker 触发器")
		checkOutside(t, tt, b, "默认 ColorPicker")
		cx, cy := b.X+b.W/2, b.Y+b.H/2
		tt.Press(cx, cy)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("Press 触发器中心 cursor=%v，want %v", got, ui.CursorPointer)
		}
		tt.Move(b.X+b.W+24, b.Y+b.H+24)
		tt.Frame()
		tt.CancelPress()
		tt.Frame()
		if len(tt.AccessAll()) != before {
			t.Fatal("Press/CancelPress 不应打开 ColorPicker 面板")
		}
		if got := tt.Cursor(); got != ui.CursorDefault {
			t.Fatalf("CancelPress 后在触发器外 cursor=%v，want default", got)
		}
		checkRect(t, tt, b, ui.CursorPointer, "取消按压后的触发器")
		tt.ClickAt(cx, cy)
		tt.Frame()
		if len(tt.AccessAll()) <= before {
			t.Fatal("点击启用的 ColorPicker 后未展开面板")
		}
	})

	t.Run("size_theme_state_matrix", func(t *testing.T) {
		sizes := []struct {
			name string
			opt  ant.ControlOption
			idx  int
		}{
			{"small", ant.Size(ant.Small), 0},
			{"middle", nil, 1},
			{"large", ant.Size(ant.Large), 2},
		}
		states := []struct {
			disabled bool
			cursor   ui.Cursor
		}{
			{false, ui.CursorPointer},
			{true, ui.CursorNotAllowed},
		}
		for _, tc := range themes {
			for _, sz := range sizes {
				for _, st := range states {
					what := fmt.Sprintf("%s %s disabled=%v", tc.name, sz.name, st.disabled)
					color := ui.Hex("#722ed1")
					tt := ui.NewTester(func(c *ui.Context) {
						tc.apply(c)
						ui.Column(c).Padding(20).Children(func() {
							opts := []ant.ControlOption{}
							if sz.opt != nil {
								opts = append(opts, sz.opt)
							}
							if st.disabled {
								opts = append(opts, ant.Disabled(true))
							}
							ant.ColorPicker(c, &color, opts...)
						})
					}, 640, 480)
					tt.Frame()
					b := pickerAccess(t, tt, "选择颜色", st.disabled)
					wantSize := tc.heights[sz.idx]
					if b.W != wantSize || b.H != wantSize {
						t.Fatalf("%s bounds=%+v，want %v×%v", what, b, wantSize, wantSize)
					}
					checkRect(t, tt, b, st.cursor, what+" 触发器")
					checkOutside(t, tt, b, what)
				}
			}
		}
	})

	t.Run("aria_label_and_options", func(t *testing.T) {
		cases := []struct {
			name       string
			label      string
			opts       []ant.ControlOption
			disabled   bool
			want       ui.Cursor
			openPanel  bool
			customName bool
		}{
			{
				"aria_enabled_invalid",
				"主题色选择",
				[]ant.ControlOption{ant.AriaLabel("主题色选择"), ant.Invalid(true), ant.Size(ant.Large)},
				false,
				ui.CursorPointer,
				true,
				true,
			},
			{
				"aria_disabled_small",
				"禁用主题色",
				[]ant.ControlOption{ant.AriaLabel("禁用主题色"), ant.Disabled(true), ant.Size(ant.Small)},
				true,
				ui.CursorNotAllowed,
				false,
				true,
			},
			{
				"aria_enabled_valid",
				"主题色选择",
				[]ant.ControlOption{ant.AriaLabel("主题色选择"), ant.Size(ant.Small), ant.OnChange(func() {})},
				false,
				ui.CursorPointer,
				true,
				true,
			},
			{
				"aria_disabled_invalid",
				"禁用主题色无效",
				[]ant.ControlOption{ant.AriaLabel("禁用主题色无效"), ant.Disabled(true), ant.Invalid(true), ant.Size(ant.Large), ant.OnChange(func() {})},
				true,
				ui.CursorNotAllowed,
				false,
				true,
			},
			{
				"invalid_enabled_default_name",
				"选择颜色",
				[]ant.ControlOption{ant.Invalid(true)},
				false,
				ui.CursorPointer,
				true,
				false,
			},
			{
				"invalid_disabled_default_name",
				"选择颜色",
				[]ant.ControlOption{ant.Invalid(true), ant.Disabled(true), ant.Size(ant.Large)},
				true,
				ui.CursorNotAllowed,
				false,
				false,
			},
			{
				"warning_enabled_label",
				"主题色警告",
				[]ant.ControlOption{ant.AriaLabel("主题色警告"), ant.Warning(), ant.OnChange(func() {})},
				false,
				ui.CursorPointer,
				true,
				true,
			},
			{
				"warning_disabled_label",
				"禁用主题色警告",
				[]ant.ControlOption{ant.AriaLabel("禁用主题色警告"), ant.Warning(), ant.Disabled(true), ant.OnChange(func() {})},
				true,
				ui.CursorNotAllowed,
				false,
				true,
			},
		}
		for _, theme := range themes {
			for _, tc := range cases {
				what := theme.name + " " + tc.name
				color := ui.Hex("#eb2f96")
				tt := ui.NewTester(func(c *ui.Context) {
					theme.apply(c)
					ui.Column(c).Padding(20).Children(func() {
						ant.ColorPicker(c, &color, tc.opts...)
					})
				}, 640, 480)
				tt.Frame()
				b := pickerAccess(t, tt, tc.label, tc.disabled)
				checkRect(t, tt, b, tc.want, what)
				checkOutside(t, tt, b, what)
				if tc.customName {
					if _, ok := tt.Access("选择颜色"); ok {
						t.Fatalf("%s 仍存在默认 Access 名「选择颜色」，AriaLabel 未生效", what)
					}
				}
				before := len(tt.AccessAll())
				tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
				tt.Frame()
				if tc.openPanel && len(tt.AccessAll()) <= before {
					t.Fatalf("%s 点击后未展开面板", what)
				}
				if !tc.openPanel && len(tt.AccessAll()) != before {
					t.Fatalf("%s 禁用点击后面板打开（AccessAll %d→%d）", what, before, len(tt.AccessAll()))
				}
			}
		}
	})

	t.Run("option_cross_matrix", func(t *testing.T) {
		sizes := []struct {
			name string
			opt  ant.ControlOption
			idx  int
		}{
			{"small", ant.Size(ant.Small), 0},
			{"middle", ant.Size(ant.Middle), 1},
			{"large", ant.Size(ant.Large), 2},
		}
		labels := []struct {
			name   string
			label  string
			custom bool
		}{
			{"default_name", "选择颜色", false},
			{"aria", "交叉主题色", true},
		}
		statuses := []struct {
			name string
			opts []ant.ControlOption
		}{
			{"valid", nil},
			{"invalid", []ant.ControlOption{ant.Invalid(true)}},
			{"warning", []ant.ControlOption{ant.Warning()}},
			{"invalid_warning", []ant.ControlOption{ant.Invalid(true), ant.Warning()}},
		}
		callbacks := []struct {
			name string
			fn   func()
		}{
			{"no_change", nil},
			{"on_change", func() {}},
		}
		for _, theme := range themes {
			for _, sz := range sizes {
				for _, disabled := range []bool{false, true} {
					for _, lb := range labels {
						for _, status := range statuses {
							for _, cb := range callbacks {
								what := fmt.Sprintf("%s %s disabled=%v %s %s %s",
									theme.name, sz.name, disabled, lb.name, status.name, cb.name)
								color := ui.Hex("#13c2c2")
								tt := ui.NewTester(func(c *ui.Context) {
									theme.apply(c)
									ui.Column(c).Padding(20).Children(func() {
										opts := []ant.ControlOption{sz.opt}
										if disabled {
											opts = append(opts, ant.Disabled(true))
										}
										if lb.custom {
											opts = append(opts, ant.AriaLabel(lb.label))
										}
										if len(status.opts) > 0 {
											opts = append(opts, status.opts...)
										}
										if cb.fn != nil {
											opts = append(opts, ant.OnChange(cb.fn))
										}
										ant.ColorPicker(c, &color, opts...)
									})
								}, 640, 480)
								tt.Frame()
								b := pickerAccess(t, tt, lb.label, disabled)
								wantSize := theme.heights[sz.idx]
								if b.W != wantSize || b.H != wantSize {
									t.Fatalf("%s bounds=%+v，want %v×%v", what, b, wantSize, wantSize)
								}
								wantCursor := ui.CursorPointer
								if disabled {
									wantCursor = ui.CursorNotAllowed
								}
								checkRect(t, tt, b, wantCursor, what)
							}
						}
					}
				}
			}
		}
	})

	t.Run("disabled_click_does_not_open_or_change_cursor", func(t *testing.T) {
		color := ui.Hex("#52c41a")
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.ColorPicker(c, &color, ant.Disabled(true))
			})
		}, 640, 480)
		tt.Frame()
		before := len(tt.AccessAll())
		b := pickerAccess(t, tt, "选择颜色", true)
		checkRect(t, tt, b, ui.CursorNotAllowed, "禁用 ColorPicker 触发器")
		checkOutside(t, tt, b, "禁用 ColorPicker")
		tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
		tt.Frame()
		if len(tt.AccessAll()) != before {
			t.Fatalf("禁用点击后面板打开（AccessAll %d→%d）", before, len(tt.AccessAll()))
		}
		b2 := pickerAccess(t, tt, "选择颜色", true)
		if b2 != b {
			t.Fatalf("禁用点击后 bounds=%+v，want 不变 %+v", b2, b)
		}
		checkRect(t, tt, b2, ui.CursorNotAllowed, "禁用点击后的触发器")
	})

	t.Run("disabled_toggle_roundtrip", func(t *testing.T) {
		disabled := false
		color := ui.Hex("#fa8c16")
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				if disabled {
					ant.ColorPicker(c, &color, ant.Disabled(true))
				} else {
					ant.ColorPicker(c, &color)
				}
			})
		}, 640, 480)
		tt.Frame()
		b := pickerAccess(t, tt, "选择颜色", false)
		checkRect(t, tt, b, ui.CursorPointer, "初始启用 ColorPicker")
		disabled = true
		tt.Frame()
		bDisabled := pickerAccess(t, tt, "选择颜色", true)
		checkRect(t, tt, bDisabled, ui.CursorNotAllowed, "切到禁用 ColorPicker")
		checkOutside(t, tt, bDisabled, "切到禁用 ColorPicker")
		disabled = false
		tt.Frame()
		bEnabled := pickerAccess(t, tt, "选择颜色", false)
		if bEnabled != b {
			t.Fatalf("回启用后 bounds=%+v，want 原 %+v", bEnabled, b)
		}
		checkRect(t, tt, bEnabled, ui.CursorPointer, "回启用 ColorPicker")
		checkOutside(t, tt, bEnabled, "回启用 ColorPicker")
	})
}
