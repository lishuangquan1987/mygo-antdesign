package ant_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXSliderCursor：antd 6.7.2 slider/style/index.js:34-41 的 `.ant-slider`
// cursor:pointer、:109-116 的 `.ant-slider-handle` pointer；:176-200 的
// `.ant-slider-disabled` 根/handle/dot/mark-text 为 not-allowed。v1
// ant/slider.go 的 Slider/RangeSlider 用 MyGo SliderBase/RangeSlider 作为
// 单个交互根（Range 两个 RoleSlider 手柄是根的子节点，flagDraggable 不
// 阻断根 cursor），改前根/手柄 cursor 全 default(0)，Access.Disabled 准确。
// 本轮只在根按 cfg.disabled 设 pointer / not-allowed，范围手柄继承根 pointer。
// 边界：v1 SliderMarks 标注是根外纯文本（未实现 antd mark 点击），antd
// `.ant-slider-mark-text` pointer 不在本切片；未改拖拽/步长/OnChange/几何/
// 颜色/动画/API/token/golden/v2。
func TestUIUXSliderCursor(t *testing.T) {
	checkRect := func(t *testing.T, tt *ui.Tester, b ui.Rect, want ui.Cursor, what string) {
		t.Helper()
		if b.W <= 0 || b.H <= 0 {
			t.Fatalf("%s bounds 不可见 =%+v", what, b)
		}
		for _, p := range []ui.Point{
			{X: b.X + b.W/2, Y: b.Y + b.H/2},
			{X: b.X + 1, Y: b.Y + b.H/2},
			{X: b.X + b.W - 1, Y: b.Y + b.H/2},
			{X: b.X + b.W/2, Y: b.Y + 1},
			{X: b.X + b.W/2, Y: b.Y + b.H - 1},
		} {
			tt.Move(p.X, p.Y)
			tt.Frame()
			if got := tt.Cursor(); got != want {
				t.Fatalf("%s (%.1f,%.1f) cursor = %v，want %v", what, p.X, p.Y, got, want)
			}
		}
	}
	checkPoint := func(t *testing.T, tt *ui.Tester, x, y float32, want ui.Cursor, what string) {
		t.Helper()
		tt.Move(x, y)
		tt.Frame()
		if got := tt.Cursor(); got != want {
			t.Fatalf("%s (%.1f,%.1f) cursor = %v，want %v", what, x, y, got, want)
		}
	}
	themes := []struct {
		name  string
		apply func(*ui.Context)
	}{
		{"light_standard", func(c *ui.Context) { ant.Apply(c, ant.Light()) }},
		{"light_compact", func(c *ui.Context) { ant.Apply(c, ant.Light(ant.WithDensity(ant.Compact))) }},
		{"dark_standard", func(c *ui.Context) { ant.Apply(c, ant.Dark()) }},
		{"dark_compact", func(c *ui.Context) { ant.Apply(c, ant.Dark(ant.WithDensity(ant.Compact))) }},
	}

	t.Run("slider_enabled", func(t *testing.T) {
		value, fired := 20.0, 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.Slider(c, &value, ant.AriaLabel("音量"), ant.OnChange(func() { fired++ })).FillWidth()
			})
		}, 480, 140)
		tt.Frame()
		info, ok := tt.Access("音量")
		if !ok {
			t.Fatal("找不到 Slider 可访问根（AriaLabel=音量）")
		}
		if info.Role != ui.RoleSlider || info.Disabled {
			t.Fatalf("Slider 根 Role=%v Disabled=%v，want RoleSlider/false", info.Role, info.Disabled)
		}
		b := info.Bounds
		checkRect(t, tt, b, ui.CursorPointer, "Slider 根")
		checkPoint(t, tt, b.X+b.W/2, b.Y+b.H+5, ui.CursorDefault, "Slider 根外")
		tt.ClickAt(b.X+b.W*0.75, b.Y+b.H/2)
		tt.Frame()
		if fired == 0 || value <= 20 {
			t.Fatalf("点击滑轨后 fired=%d value=%.1f，want fired>0/value>20", fired, value)
		}
		info2, ok := tt.Access("音量")
		if !ok {
			t.Fatal("点击后找不到 Slider 根")
		}
		checkRect(t, tt, info2.Bounds, ui.CursorPointer, "点击后 Slider 根")
		for _, endpoint := range []float64{0, 100} {
			value = endpoint
			tt.Frame()
			info3, ok := tt.Access("音量")
			if !ok {
				t.Fatalf("Slider value=%.0f 时找不到根", endpoint)
			}
			checkRect(t, tt, info3.Bounds, ui.CursorPointer, "Slider 端点")
		}
		tt.Press(b.X+b.W/2, b.Y+b.H/2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("Slider 按下时 cursor = %v，want CursorPointer", got)
		}
		tt.Release(b.X+b.W/2, b.Y+b.H/2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("Slider 松开后 cursor = %v，want CursorPointer", got)
		}
	})

	t.Run("slider_disabled", func(t *testing.T) {
		value, fired := 20.0, 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.Slider(c, &value, ant.AriaLabel("禁用音量"), ant.Disabled(true), ant.NumberRange(0, 100),
					ant.SliderMarks(map[float64]string{0: "0", 50: "50", 100: "100"}),
					ant.OnChange(func() { fired++ })).FillWidth()
			})
		}, 480, 140)
		tt.Frame()
		info, ok := tt.Access("禁用音量")
		if !ok || !info.Disabled {
			t.Fatalf("禁用 Slider Access ok=%v Disabled=%v，want true/true", ok, info.Disabled)
		}
		b := info.Bounds
		checkRect(t, tt, b, ui.CursorNotAllowed, "禁用 Slider 根")
		checkPoint(t, tt, b.X+b.W/2, b.Y+b.H+5, ui.CursorDefault, "禁用 Slider 根外")
		tt.ClickAt(b.X+b.W*0.75, b.Y+b.H/2)
		tt.Frame()
		if value != 20 || fired != 0 {
			t.Fatalf("禁用 Slider 点击后 value=%.1f fired=%d，want 20/0", value, fired)
		}
		for _, endpoint := range []float64{0, 100} {
			value = endpoint
			tt.Frame()
			info2, ok := tt.Access("禁用音量")
			if !ok {
				t.Fatalf("禁用 Slider value=%.0f 时找不到根", endpoint)
			}
			checkRect(t, tt, info2.Bounds, ui.CursorNotAllowed, "禁用 Slider 端点")
		}
	})

	t.Run("range_enabled", func(t *testing.T) {
		low, high, fired := 20.0, 80.0, 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.RangeSlider(c, &low, &high, ant.NumberRange(0, 100), ant.AriaLabel("价格区间"),
					ant.SliderMarks(map[float64]string{0: "0", 50: "50", 100: "100"}),
					ant.OnChange(func() { fired++ })).FillWidth()
			})
		}, 480, 140)
		tt.Frame()
		group, ok := tt.AccessByRole(ui.RoleGroup, "")
		if !ok || group.Disabled {
			t.Fatalf("RangeSlider 根 ok=%v Disabled=%v，want true/false", ok, group.Disabled)
		}
		b := group.Bounds
		checkRect(t, tt, b, ui.CursorPointer, "RangeSlider 根")
		for _, name := range []string{"价格区间 minimum", "价格区间 maximum"} {
			h, ok := tt.Access(name)
			if !ok || h.Disabled {
				t.Fatalf("RangeSlider %s ok=%v Disabled=%v，want true/false", name, ok, h.Disabled)
			}
			checkRect(t, tt, h.Bounds, ui.CursorPointer, "RangeSlider "+name+" 手柄")
		}
		tt.ClickAt(b.X+b.W*0.9, b.Y+b.H/2)
		tt.Frame()
		if high <= 80 || fired == 0 || low != 20 {
			t.Fatalf("点击 Range 轨道后 low=%.1f high=%.1f fired=%d，want 20/80+/fired>0", low, high, fired)
		}
		max2, ok := tt.Access("价格区间 maximum")
		if !ok {
			t.Fatal("点击后找不到 RangeSlider maximum 手柄")
		}
		checkRect(t, tt, max2.Bounds, ui.CursorPointer, "移动后的 maximum 手柄")
		low, high = 0, 100
		tt.Frame()
		for _, name := range []string{"价格区间 minimum", "价格区间 maximum"} {
			h, ok := tt.Access(name)
			if !ok {
				t.Fatalf("端点处找不到 RangeSlider %s 手柄", name)
			}
			checkRect(t, tt, h.Bounds, ui.CursorPointer, "RangeSlider 端点手柄")
		}
		tt.Press(b.X+b.W/2, b.Y+b.H/2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("RangeSlider 按下时 cursor = %v，want CursorPointer", got)
		}
		tt.Release(b.X+b.W/2, b.Y+b.H/2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("RangeSlider 松开后 cursor = %v，want CursorPointer", got)
		}
	})

	t.Run("range_disabled", func(t *testing.T) {
		low, high, fired := 20.0, 80.0, 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.RangeSlider(c, &low, &high, ant.NumberRange(0, 100), ant.AriaLabel("禁用价格区间"),
					ant.SliderMarks(map[float64]string{0: "0", 50: "50", 100: "100"}),
					ant.Disabled(true), ant.OnChange(func() { fired++ })).FillWidth()
			})
		}, 480, 140)
		tt.Frame()
		group, ok := tt.AccessByRole(ui.RoleGroup, "")
		if !ok || !group.Disabled {
			t.Fatalf("禁用 RangeSlider 根 ok=%v Disabled=%v，want true/true", ok, group.Disabled)
		}
		b := group.Bounds
		checkRect(t, tt, b, ui.CursorNotAllowed, "禁用 RangeSlider 根")
		for _, name := range []string{"禁用价格区间 minimum", "禁用价格区间 maximum"} {
			h, ok := tt.Access(name)
			if !ok || !h.Disabled {
				t.Fatalf("禁用 RangeSlider %s ok=%v Disabled=%v，want true/true", name, ok, h.Disabled)
			}
			checkRect(t, tt, h.Bounds, ui.CursorNotAllowed, "禁用 RangeSlider "+name+" 手柄")
		}
		tt.ClickAt(b.X+b.W*0.9, b.Y+b.H/2)
		tt.Frame()
		if low != 20 || high != 80 || fired != 0 {
			t.Fatalf("禁用 RangeSlider 点击后 low=%.1f high=%.1f fired=%d，want 20/80/0", low, high, fired)
		}
		low, high = 0, 100
		tt.Frame()
		for _, name := range []string{"禁用价格区间 minimum", "禁用价格区间 maximum"} {
			h, ok := tt.Access(name)
			if !ok {
				t.Fatalf("禁用 RangeSlider 端点处找不到 %s", name)
			}
			checkRect(t, tt, h.Bounds, ui.CursorNotAllowed, "禁用 RangeSlider 端点手柄")
		}
	})

	t.Run("slider_with_marks", func(t *testing.T) {
		value, fired := 1.0, 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.Slider(c, &value, ant.NumberRange(0, 3), ant.AriaLabel("带刻度音量"),
					ant.SliderMarks(map[float64]string{
						0: "低", 1: "中", 2: "高", 3: "极高",
					}), ant.OnChange(func() { fired++ })).FillWidth()
			})
		}, 480, 160)
		tt.Frame()
		for _, label := range []string{"低", "中", "高", "极高"} {
			if !tt.HasText(label) {
				t.Fatalf("SliderMarks 标注 %q 未渲染", label)
			}
		}
		root, ok := tt.Access("带刻度音量")
		if !ok || root.Disabled {
			t.Fatalf("带 marks Slider 根 ok=%v Disabled=%v，want true/false", ok, root.Disabled)
		}
		checkRect(t, tt, root.Bounds, ui.CursorPointer, "带 marks Slider 根")
		b := root.Bounds
		tt.ClickAt(b.X+b.W*0.75, b.Y+b.H/2)
		tt.Frame()
		if fired == 0 || value <= 1 {
			t.Fatalf("带 marks Slider 点击后 value=%.1f fired=%d，want >1/fired>0", value, fired)
		}
	})

	t.Run("range_default_and_overlap", func(t *testing.T) {
		cases := []struct {
			name     string
			low      float64
			high     float64
			disabled bool
		}{
			{"enabled_normal", 20, 80, false},
			{"enabled_overlap", 40, 40, false},
			{"disabled_normal", 20, 80, true},
			{"disabled_overlap", 40, 40, true},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				low, high := tc.low, tc.high
				tt := ui.NewTester(func(c *ui.Context) {
					ant.Apply(c, ant.Light())
					ui.Column(c).Padding(20).FillWidth().Children(func() {
						ant.RangeSlider(c, &low, &high, ant.Disabled(tc.disabled)).FillWidth()
					})
				}, 480, 140)
				tt.Frame()
				group, ok := tt.AccessByRole(ui.RoleGroup, "")
				if !ok || group.Disabled != tc.disabled {
					t.Fatalf("%s RangeSlider 根 ok=%v Disabled=%v，want true/%v",
						tc.name, ok, group.Disabled, tc.disabled)
				}
				want := ui.CursorPointer
				if tc.disabled {
					want = ui.CursorNotAllowed
				}
				checkRect(t, tt, group.Bounds, want, "默认区间 RangeSlider 根")
				for _, name := range []string{"minimum", "maximum"} {
					h, ok := tt.Access(name)
					if !ok || h.Disabled != tc.disabled {
						t.Fatalf("%s %s ok=%v Disabled=%v，want true/%v",
							tc.name, name, ok, h.Disabled, tc.disabled)
					}
					checkRect(t, tt, h.Bounds, want, "默认区间 "+name+" 手柄")
				}
			})
		}
	})

	t.Run("theme_density_matrix", func(t *testing.T) {
		for _, tc := range themes {
			t.Run(tc.name, func(t *testing.T) {
				for _, disabled := range []bool{false, true} {
					name := "enabled"
					want := ui.CursorPointer
					if disabled {
						name = "disabled"
						want = ui.CursorNotAllowed
					}
					t.Run(name, func(t *testing.T) {
						v, low, high := 50.0, 20.0, 80.0
						tt := ui.NewTester(func(c *ui.Context) {
							tc.apply(c)
							ui.Column(c).Padding(20).FillWidth().Children(func() {
								ant.Slider(c, &v, ant.Disabled(disabled)).FillWidth()
								ant.RangeSlider(c, &low, &high, ant.NumberRange(0, 100),
									ant.Disabled(disabled)).FillWidth()
							})
						}, 480, 220)
						tt.Frame()
						sl, ok := tt.AccessByRole(ui.RoleSlider, "")
						if !ok || sl.Disabled != disabled {
							t.Fatalf("%s Slider 根 ok=%v Disabled=%v，want true/%v", tc.name, ok, sl.Disabled, disabled)
						}
						checkRect(t, tt, sl.Bounds, want, "Slider 根")
						group, ok := tt.AccessByRole(ui.RoleGroup, "")
						if !ok || group.Disabled != disabled {
							t.Fatalf("%s RangeSlider 根 ok=%v Disabled=%v，want true/%v", tc.name, ok, group.Disabled, disabled)
						}
						checkRect(t, tt, group.Bounds, want, "RangeSlider 根")
						for _, knob := range []string{"minimum", "maximum"} {
							h, ok := tt.Access(knob)
							if !ok || h.Disabled != disabled {
								t.Fatalf("%s RangeSlider %s ok=%v Disabled=%v，want true/%v", tc.name, knob, ok, h.Disabled, disabled)
							}
							checkRect(t, tt, h.Bounds, want, "RangeSlider "+knob+" 手柄")
						}
					})
				}
			})
		}
	})
}
