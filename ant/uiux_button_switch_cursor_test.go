package ant_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXButtonSwitchCursor：antd 6.7.2 的交互光标。
//   - button/style/index.js:33 根 `.ant-btn { cursor:pointer }`；:79-82
//     `.ant-btn-loading { cursor:default }`；variant.js:244-250 disabled 在
//     variant（base/shared 之后）生成 `:disabled, .ant-btn-disabled {
//     cursor:not-allowed }`，同 specificity 后出，所以 disabled+loading 是
//     not-allowed。cursor 不在 transition 属性里，切换逐帧立即生效。
//   - switch/style/index.js:249 根 `.ant-switch { cursor:pointer }`，:264-268
//     `&-loading, &-disabled { cursor:not-allowed }`（含后代），所以 Switch
//     的 loading 与 disabled 都是 not-allowed（与 Button 的 loading=default
//     不同）。
//
// v1 除了 Segmented（Round 20/21），Button/Switch 根此前没设 Cursor，
// 全部落回 CursorDefault。SwitchWithLabel 是 v1 自有的「轨道 + 可点文字」
// 包装（antd 没有）；这里让同样可点击的文字保持与轨道一致的 pointer /
// not-allowed，不把整行空白也设为 pointer。
func TestUIUXButtonSwitchCursor(t *testing.T) {
	center := func(t *testing.T, tt *ui.Tester, label string) ui.Point {
		t.Helper()
		info, ok := tt.Access(label)
		if !ok {
			t.Fatalf("找不到可访问控件 %q", label)
		}
		return ui.Point{
			X: info.Bounds.X + info.Bounds.W/2,
			Y: info.Bounds.Y + info.Bounds.H/2,
		}
	}
	settle := func(tt *ui.Tester) {
		for i := 0; i < 3; i++ {
			tt.Frame()
		}
		tt.Move(2, 2)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
	}
	moveAndCheck := func(t *testing.T, tt *ui.Tester, p ui.Point, want ui.Cursor, where string) {
		t.Helper()
		tt.Move(p.X, p.Y)
		tt.Frame()
		if got := tt.Cursor(); got != want {
			t.Fatalf("%s hover cursor = %v，want %v", where, got, want)
		}
	}

	t.Run("button_variants_pointer", func(t *testing.T) {
		variants := []struct {
			label string
			opts  []ant.ControlOption
		}{
			{"光标默认", nil},
			{"光标主要", []ant.ControlOption{ant.Primary()}},
			{"光标虚线", []ant.ControlOption{ant.Dashed()}},
			{"光标文字", []ant.ControlOption{ant.ButtonText()}},
			{"光标链接", []ant.ControlOption{ant.ButtonLink()}},
			{"光标危险", []ant.ControlOption{ant.Primary(), ant.Danger()}},
		}
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Gap(8).Padding(24).Children(func() {
				for _, v := range variants {
					opts := append([]ant.ControlOption{ant.AriaLabel(v.label)}, v.opts...)
					ant.Button(c, v.label, opts...)
				}
			})
		}, 360, 480)
		settle(tt)
		for _, v := range variants {
			p := center(t, tt, v.label)
			tt.Move(p.X, p.Y)
			tt.Frame()
			if got := tt.Cursor(); got != ui.CursorPointer {
				t.Fatalf("Button %s hover cursor = %v，want CursorPointer（antd .ant-btn 基础规则）", v.label, got)
			}
		}

		// :active 不改 cursor，按下期间仍 pointer。
		p := center(t, tt, "光标默认")
		tt.Move(p.X, p.Y)
		tt.Frame()
		tt.Press(p.X, p.Y)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("Button pressed cursor = %v，want CursorPointer", got)
		}
		tt.CancelPress()
		tt.Frame()
	})

	t.Run("button_state_sequence", func(t *testing.T) {
		disabled, loading := false, false
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.Button(c, "按钮状态", ant.AriaLabel("按钮状态"),
					ant.Disabled(disabled), ant.Loading(loading))
			})
		}, 360, 180)
		settle(tt)
		p := center(t, tt, "按钮状态")
		moveAndCheck(t, tt, p, ui.CursorPointer, "Button 启用")

		disabled = true
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorNotAllowed {
			t.Fatalf("Button 启用→disabled cursor = %v，want CursorNotAllowed（立即）", got)
		}
		// disabled + loading：disabled 规则后出，仍 not-allowed。
		loading = true
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorNotAllowed {
			t.Fatalf("Button disabled+loading cursor = %v，want CursorNotAllowed（disabled 覆盖 loading default）", got)
		}
		disabled = false
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorDefault {
			t.Fatalf("Button loading-only cursor = %v，want CursorDefault", got)
		}
		loading = false
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("Button loading→启用 cursor = %v，want CursorPointer（不能残留 default）", got)
		}
		tt.Move(2, 2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorDefault {
			t.Fatalf("Button 范围外 cursor = %v，want CursorDefault", got)
		}
	})

	t.Run("switch_state_sequence", func(t *testing.T) {
		on, disabled, loading := false, false, false
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.Switch(c, &on, ant.AriaLabel("光标开关"),
					ant.Disabled(disabled), ant.Loading(loading))
			})
		}, 360, 180)
		settle(tt)
		p := center(t, tt, "光标开关")
		moveAndCheck(t, tt, p, ui.CursorPointer, "Switch 关")
		on = true
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("Switch 开 cursor = %v，want CursorPointer", got)
		}
		disabled = true
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorNotAllowed {
			t.Fatalf("Switch 启用→disabled cursor = %v，want CursorNotAllowed（立即）", got)
		}
		loading = true
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorNotAllowed {
			t.Fatalf("Switch disabled+loading cursor = %v，want CursorNotAllowed", got)
		}
		disabled = false
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorNotAllowed {
			t.Fatalf("Switch loading-only cursor = %v，want CursorNotAllowed（loading 并入 mergedDisabled）", got)
		}
		loading = false
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("Switch loading→启用 cursor = %v，want CursorPointer（不能残留 not-allowed）", got)
		}
		tt.Move(2, 2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorDefault {
			t.Fatalf("Switch 范围外 cursor = %v，want CursorDefault", got)
		}
	})

	t.Run("switch_with_label_cursor", func(t *testing.T) {
		on, disabled, loading := false, false, false
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(24).Children(func() {
				ant.SwitchWithLabel(c, &on, "启用通知", ant.AriaLabel("通知开关"),
					ant.Disabled(disabled), ant.Loading(loading))
			})
		}, 420, 180)
		settle(tt)
		track := center(t, tt, "通知开关")
		trackInfo, _ := tt.Access("通知开关")
		lbl, ok := tt.Find("启用通知")
		if !ok {
			t.Fatal("找不到 SwitchWithLabel 的可点击文字")
		}
		labelPt := ui.Point{X: lbl.X + lbl.W/2, Y: lbl.Y + lbl.H/2}
		moveAndCheck(t, tt, track, ui.CursorPointer, "SwitchWithLabel 轨道启用")
		moveAndCheck(t, tt, labelPt, ui.CursorPointer, "SwitchWithLabel 文字启用")
		gapRight := trackInfo.Bounds.X + trackInfo.Bounds.W
		if gapRight >= lbl.X {
			t.Fatalf("SwitchWithLabel 轨道右缘 %.1f 与文字左缘 %.1f 之间应有 Gap", gapRight, lbl.X)
		}
		gapPt := ui.Point{X: (gapRight + lbl.X) / 2, Y: labelPt.Y}
		moveAndCheck(t, tt, gapPt, ui.CursorDefault, "SwitchWithLabel 间隙")
		disabled = true
		tt.Frame()
		tt.Move(labelPt.X, labelPt.Y)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorNotAllowed {
			t.Fatalf("SwitchWithLabel 文字 disabled cursor = %v，want CursorNotAllowed", got)
		}
		moveAndCheck(t, tt, track, ui.CursorNotAllowed, "SwitchWithLabel 轨道 disabled")
		loading = true
		tt.Frame()
		disabled = false
		tt.Frame()
		moveAndCheck(t, tt, labelPt, ui.CursorNotAllowed, "SwitchWithLabel 文字 loading")
		loading = false
		tt.Frame()
		moveAndCheck(t, tt, labelPt, ui.CursorPointer, "SwitchWithLabel 文字回启用")
		tt.Move(2, 2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorDefault {
			t.Fatalf("SwitchWithLabel 整行外 cursor = %v，want CursorDefault", got)
		}
	})
}
