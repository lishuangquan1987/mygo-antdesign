package ant_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXCloseButtonCursor：antd 6.7.2 对四类关闭按钮显式 cursor:pointer：
// alert/style/index.js:160-168 的 .ant-alert-close-icon，
// modal/style/index.js:129-146 的 .ant-modal-close，
// drawer/style/index.js:145-163 的 .ant-drawer-close，
// tag/style/index.js:42-46 的 .ant-tag-close-icon。
// v1 这四处都是 ui.ButtonBase（Label(loc().Close)，朗读名「关闭」）：
// feedback.go 的 Alert/Modal、drawer.go、display.go 的 Tag；改前中心 cursor
// 全 default(0)、Access.Disabled=false/Focusable=true。本轮只给四个按钮根
// 加 pointer，未改打开/关闭、回调、动画、颜色、几何或 API。
// 边界：v1 四处均无禁用关闭选项、v1 Tag 亦无 antd checkable tag；antd
// Alert/Tag disabled close not-allowed 与 Modal/Drawer :disabled pointer-events:none 无对应状态。
// 本切片只覆盖这四类；Notification/Image preview 等其它关闭形态仍未覆盖。
func TestUIUXCloseButtonCursor(t *testing.T) {
	checkClose := func(t *testing.T, tt *ui.Tester) ui.Rect {
		t.Helper()
		info, ok := tt.Access("关闭")
		if !ok {
			t.Fatal("找不到关闭按钮")
		}
		if info.Disabled || !info.Focusable {
			t.Fatalf("关闭 Disabled=%v Focusable=%v，want false/true", info.Disabled, info.Focusable)
		}
		b := info.Bounds
		if b.W <= 0 || b.H <= 0 {
			t.Fatalf("关闭 bounds 不可见 =%+v", b)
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
			if got := tt.Cursor(); got != ui.CursorPointer {
				t.Fatalf("关闭 (%.1f,%.1f) cursor = %v，want CursorPointer", p.X, p.Y, got)
			}
		}
		return b
	}
	checkDefault := func(t *testing.T, tt *ui.Tester, name string) {
		t.Helper()
		info, ok := tt.Access(name)
		if !ok {
			t.Fatalf("找不到非按钮文本 %q", name)
		}
		b := info.Bounds
		tt.Move(b.X+b.W/2, b.Y+b.H/2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorDefault {
			t.Fatalf("%s (%.1f,%.1f) cursor = %v，want CursorDefault", name, b.X+b.W/2, b.Y+b.H/2, got)
		}
	}
	themeCases := []struct {
		name  string
		apply func(*ui.Context)
	}{
		{"light_standard", func(c *ui.Context) { ant.Apply(c, ant.Light()) }},
		{"light_compact", func(c *ui.Context) { ant.Apply(c, ant.Light(ant.WithDensity(ant.Compact))) }},
		{"dark_standard", func(c *ui.Context) { ant.Apply(c, ant.Dark()) }},
		{"dark_compact", func(c *ui.Context) { ant.Apply(c, ant.Dark(ant.WithDensity(ant.Compact))) }},
	}

	t.Run("alert", func(t *testing.T) {
		closed := 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.Alert(c, "可关闭的提示", ant.AlertClosable(), ant.AlertOnClose(func() { closed++ }))
			})
		}, 520, 200)
		tt.Frame()
		b := checkClose(t, tt)
		checkDefault(t, tt, "可关闭的提示")
		titleInfo, ok := tt.Access("可关闭的提示")
		if !ok {
			t.Fatal("找不到 Alert 标题")
		}
		ix, iy := titleInfo.Bounds.X-16, titleInfo.Bounds.Y+titleInfo.Bounds.H/2
		tt.Move(ix, iy)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorDefault {
			t.Fatalf("Alert 图标区 (%.1f,%.1f) cursor = %v，want CursorDefault", ix, iy, got)
		}
		if err := tt.Click("关闭"); err != nil {
			t.Fatalf("点击 Alert 关闭失败: %v", err)
		}
		tt.Frame()
		if closed != 1 || tt.HasText("可关闭的提示") {
			t.Fatalf("Alert 点击关闭后 OnClose=%d HasText=%v，want 1/false", closed, tt.HasText("可关闭的提示"))
		}
		tt.Move(b.X+b.W/2, b.Y+b.H/2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorDefault {
			t.Fatalf("Alert 关闭后原关闭点 cursor = %v，want CursorDefault", got)
		}
	})

	t.Run("alert_description", func(t *testing.T) {
		closed := 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.Alert(c, "可关闭的提示", ant.AlertDescription("附带说明"),
					ant.AlertClosable(), ant.AlertOnClose(func() { closed++ }))
			})
		}, 520, 220)
		tt.Frame()
		checkClose(t, tt)
		checkDefault(t, tt, "可关闭的提示")
		checkDefault(t, tt, "附带说明")
		if err := tt.Click("关闭"); err != nil {
			t.Fatalf("点击带描述 Alert 关闭失败: %v", err)
		}
		tt.Frame()
		if closed != 1 || tt.HasText("附带说明") {
			t.Fatalf("带描述 Alert 点击关闭后 OnClose=%d HasText=%v，want 1/false", closed, tt.HasText("附带说明"))
		}
	})

	t.Run("tag", func(t *testing.T) {
		closed := 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Row(c).Padding(20).Children(func() {
				ant.Tag(c, "可关闭", ant.TagClosable(), ant.TagOnClose(func() { closed++ }))
			})
		}, 520, 200)
		tt.Frame()
		checkClose(t, tt)
		checkDefault(t, tt, "可关闭")
		if err := tt.Click("关闭"); err != nil {
			t.Fatalf("点击 Tag 关闭失败: %v", err)
		}
		tt.Frame()
		if closed != 1 || !tt.HasText("可关闭") {
			t.Fatalf("Tag 点击关闭后 OnClose=%d HasText=%v，want 1/true", closed, tt.HasText("可关闭"))
		}
		checkClose(t, tt)
	})

	t.Run("alert_banner_no_icon", func(t *testing.T) {
		closed := 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).FillWidth().Children(func() {
				ant.Alert(c, "横幅提示", ant.AlertBanner(), ant.AlertShowIcon(false),
					ant.AlertClosable(), ant.AlertOnClose(func() { closed++ }))
			})
		}, 520, 180)
		tt.Frame()
		checkClose(t, tt)
		checkDefault(t, tt, "横幅提示")
		if err := tt.Click("关闭"); err != nil {
			t.Fatalf("点击横幅 Alert 关闭失败: %v", err)
		}
		tt.Frame()
		if closed != 1 || tt.HasText("横幅提示") {
			t.Fatalf("横幅 Alert 点击关闭后 OnClose=%d HasText=%v，want 1/false", closed, tt.HasText("横幅提示"))
		}
	})

	t.Run("modal", func(t *testing.T) {
		open, canceled := true, 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ant.Modal(c, &open, "确认操作", func() { ant.Paragraph(c, "弹窗内容") },
				ant.ModalOnCancel(func() { canceled++ }))
		}, 640, 420)
		tt.Frame()
		if !tt.FramePending() {
			t.Fatal("Modal 开场首帧应处于动画中")
		}
		checkClose(t, tt)
		tt.Advance(100 * time.Millisecond)
		tt.Frame()
		if !tt.FramePending() {
			t.Fatal("Modal 100ms 应仍在动画中")
		}
		checkClose(t, tt)
		tt.Advance(500 * time.Millisecond)
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("Modal 600ms 应已结束动画")
		}
		b := checkClose(t, tt)
		checkDefault(t, tt, "确认操作")
		checkDefault(t, tt, "弹窗内容")
		if err := tt.Click("关闭"); err != nil {
			t.Fatalf("点击 Modal 关闭失败: %v", err)
		}
		tt.Frame()
		if canceled != 1 || open || tt.HasText("弹窗内容") {
			t.Fatalf("Modal 点击关闭后 OnCancel=%d open=%v HasText=%v，want 1/false/false",
				canceled, open, tt.HasText("弹窗内容"))
		}
		tt.Move(b.X+b.W/2, b.Y+b.H/2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorDefault {
			t.Fatalf("Modal 关闭后原关闭点 cursor = %v，want CursorDefault", got)
		}
	})

	t.Run("drawer", func(t *testing.T) {
		open := true
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ant.Drawer(c, &open, "设置", func() { ant.Paragraph(c, "抽屉内容") })
		}, 640, 420)
		tt.Frame()
		tt.Advance(107 * time.Millisecond)
		tt.Frame()
		if !tt.FramePending() {
			t.Fatal("Drawer 107ms 应仍在动画中")
		}
		checkClose(t, tt)
		tt.Advance(43 * time.Millisecond)
		tt.Frame()
		if !tt.FramePending() {
			t.Fatal("Drawer 150ms 应仍在动画中")
		}
		checkClose(t, tt)
		tt.Advance(450 * time.Millisecond)
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("Drawer 600ms 应已结束动画")
		}
		b := checkClose(t, tt)
		checkDefault(t, tt, "设置")
		checkDefault(t, tt, "抽屉内容")
		if err := tt.Click("关闭"); err != nil {
			t.Fatalf("点击 Drawer 关闭失败: %v", err)
		}
		tt.Frame()
		if open || tt.HasText("抽屉内容") {
			t.Fatalf("Drawer 点击关闭后 open=%v HasText=%v，want false/false", open, tt.HasText("抽屉内容"))
		}
		tt.Move(b.X+b.W/2, b.Y+b.H/2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorDefault {
			t.Fatalf("Drawer 关闭后原关闭点 cursor = %v，want CursorDefault", got)
		}
	})

	t.Run("alert_types", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			typ  ant.Status
		}{
			{"info", ant.StatusInfo},
			{"success", ant.StatusSuccess},
			{"warning", ant.StatusWarning},
			{"error", ant.StatusError},
		} {
			t.Run(tc.name, func(t *testing.T) {
				tt := ui.NewTester(func(c *ui.Context) {
					ant.Apply(c, ant.Light())
					ui.Column(c).Padding(20).FillWidth().Children(func() {
						ant.Alert(c, "可关闭的提示", ant.AlertType(tc.typ), ant.AlertClosable())
					})
				}, 520, 200)
				tt.Frame()
				checkClose(t, tt)
				checkDefault(t, tt, "可关闭的提示")
			})
		}
	})

	t.Run("tag_variants", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			opt  ant.TagOption
		}{
			{"success", ant.TagSuccess()},
			{"warning", ant.TagWarning()},
			{"error", ant.TagError()},
			{"primary", ant.TagPrimary()},
			{"magenta", ant.TagMagenta()},
			{"cyan", ant.TagCyan()},
			{"gold", ant.TagGold()},
			{"preset", ant.TagPreset(ant.PresetPurple)},
			{"custom", ant.TagColor(ui.Hex("#87d068"))},
		} {
			t.Run(tc.name, func(t *testing.T) {
				closed := 0
				tt := ui.NewTester(func(c *ui.Context) {
					ant.Apply(c, ant.Light())
					ui.Row(c).Padding(20).Children(func() {
						ant.Tag(c, "可关闭", tc.opt, ant.TagClosable(),
							ant.TagOnClose(func() { closed++ }))
					})
				}, 520, 200)
				tt.Frame()
				checkClose(t, tt)
				checkDefault(t, tt, "可关闭")
				if err := tt.Click("关闭"); err != nil {
					t.Fatalf("点击 %s Tag 关闭失败: %v", tc.name, err)
				}
				tt.Frame()
				if closed != 1 || !tt.HasText("可关闭") {
					t.Fatalf("%s Tag 点击关闭后 OnClose=%d HasText=%v，want 1/true",
						tc.name, closed, tt.HasText("可关闭"))
				}
				checkClose(t, tt)
			})
		}
	})

	t.Run("alert_config_matrix", func(t *testing.T) {
		for _, tc := range []struct {
			name             string
			banner, showIcon bool
			onClose          bool
		}{
			{"icon", false, true, true},
			{"no_icon_no_callback", false, false, false},
			{"banner_icon", true, true, true},
			{"banner_no_icon", true, false, true},
		} {
			t.Run(tc.name, func(t *testing.T) {
				closed := 0
				tt := ui.NewTester(func(c *ui.Context) {
					ant.Apply(c, ant.Light())
					opts := []ant.AlertOption{ant.AlertClosable()}
					if tc.banner {
						opts = append(opts, ant.AlertBanner())
					}
					if !tc.showIcon {
						opts = append(opts, ant.AlertShowIcon(false))
					}
					if tc.onClose {
						opts = append(opts, ant.AlertOnClose(func() { closed++ }))
					}
					ui.Column(c).Padding(20).FillWidth().Children(func() {
						ant.Alert(c, "可关闭的提示", opts...)
					})
				}, 520, 200)
				tt.Frame()
				checkClose(t, tt)
				checkDefault(t, tt, "可关闭的提示")
				if err := tt.Click("关闭"); err != nil {
					t.Fatalf("点击 %s Alert 关闭失败: %v", tc.name, err)
				}
				tt.Frame()
				want := 1
				if !tc.onClose {
					want = 0
				}
				if closed != want || tt.HasText("可关闭的提示") {
					t.Fatalf("%s Alert 点击关闭后 OnClose=%d HasText=%v，want %d/false",
						tc.name, closed, tt.HasText("可关闭的提示"), want)
				}
			})
		}
	})

	t.Run("modal_no_cancel_and_width", func(t *testing.T) {
		open := true
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ant.Modal(c, &open, "确认操作", func() { ant.Paragraph(c, "弹窗内容") },
				ant.ModalShowCancel(false), ant.ModalWidth(60))
		}, 640, 420)
		tt.Frame()
		tt.Advance(600 * time.Millisecond)
		tt.Frame()
		checkClose(t, tt)
		checkDefault(t, tt, "确认操作")
		checkDefault(t, tt, "弹窗内容")
		if _, ok := tt.Access("取消"); ok {
			t.Fatal("ModalShowCancel(false) 不应渲染取消按钮")
		}
		if err := tt.Click("关闭"); err != nil {
			t.Fatalf("点击无取消按钮 Modal 的关闭失败: %v", err)
		}
		tt.Frame()
		if open || tt.HasText("弹窗内容") {
			t.Fatalf("无取消按钮 Modal 点击关闭后 open=%v HasText=%v，want false/false",
				open, tt.HasText("弹窗内容"))
		}
	})

	t.Run("drawer_custom_width", func(t *testing.T) {
		open := true
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ant.Drawer(c, &open, "设置", func() { ant.Paragraph(c, "抽屉内容") },
				ant.DrawerWidth(60))
		}, 640, 420)
		tt.Frame()
		tt.Advance(600 * time.Millisecond)
		tt.Frame()
		checkClose(t, tt)
		checkDefault(t, tt, "设置")
		checkDefault(t, tt, "抽屉内容")
		if err := tt.Click("关闭"); err != nil {
			t.Fatalf("点击非默认宽度 Drawer 关闭失败: %v", err)
		}
		tt.Frame()
		if open || tt.HasText("抽屉内容") {
			t.Fatalf("非默认宽度 Drawer 点击关闭后 open=%v HasText=%v，want false/false",
				open, tt.HasText("抽屉内容"))
		}
	})

	t.Run("theme_density_matrix", func(t *testing.T) {
		for _, tc := range themeCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Run("alert", func(t *testing.T) {
					tt := ui.NewTester(func(c *ui.Context) {
						tc.apply(c)
						ui.Column(c).Padding(20).FillWidth().Children(func() {
							ant.Alert(c, "可关闭的提示", ant.AlertClosable())
						})
					}, 520, 200)
					tt.Frame()
					checkClose(t, tt)
					checkDefault(t, tt, "可关闭的提示")
				})
				t.Run("tag", func(t *testing.T) {
					tt := ui.NewTester(func(c *ui.Context) {
						tc.apply(c)
						ui.Row(c).Padding(20).Children(func() {
							ant.Tag(c, "可关闭", ant.TagClosable())
						})
					}, 520, 200)
					tt.Frame()
					checkClose(t, tt)
					checkDefault(t, tt, "可关闭")
				})
				t.Run("modal", func(t *testing.T) {
					open := true
					tt := ui.NewTester(func(c *ui.Context) {
						tc.apply(c)
						ant.Modal(c, &open, "确认操作", func() { ant.Paragraph(c, "弹窗内容") })
					}, 640, 420)
					tt.Frame()
					tt.Advance(600 * time.Millisecond)
					tt.Frame()
					checkClose(t, tt)
					checkDefault(t, tt, "确认操作")
					checkDefault(t, tt, "弹窗内容")
				})
				t.Run("drawer", func(t *testing.T) {
					open := true
					tt := ui.NewTester(func(c *ui.Context) {
						tc.apply(c)
						ant.Drawer(c, &open, "设置", func() { ant.Paragraph(c, "抽屉内容") })
					}, 640, 420)
					tt.Frame()
					tt.Advance(600 * time.Millisecond)
					tt.Frame()
					checkClose(t, tt)
					checkDefault(t, tt, "设置")
					checkDefault(t, tt, "抽屉内容")
				})
			})
		}
	})
}
