package ant_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXFloatButtonCursor：antd 6.7.2 float-button/FloatButton.js:12
// 用 Button 渲染 FloatButton（:93-111）：根 cursor 继承
// button/style/index.js:33 的 pointer；禁用由 variant.js:244-246 的
// &:disabled / .ant-btn-disabled 覆盖为 not-allowed。float-button/BackTop.js:84-90
// 的 FloatButton.BackTop 复用同一 Button（旧 back-top/style/index.js:21
// 也是 pointer），故 v1 的 FloatButton 与共享其实现的 BackTop 都覆盖。
// v1 feedback_more.go 的 FloatButton 自绘 ButtonBase（改前启/禁用全
// default(0)），本轮只按 cfg.disabled 设 pointer / not-allowed；不改
// 大小/圆角/配色/阴影/按压/hover/点击/API/token/golden/v2。v1 没有
// loading/href/badge/FloatButtonGroup API，故不声称 Button loading 的
// cursor:default（button/style/index.js:79-82）或 group 等已对齐；既有
// Access/a11y 未改：启用 RoleButton/Focusable=true/Disabled=false，
// FloatDisabled 时 RoleButton/Focusable=false/Disabled=true（BackTop 同）。
func TestUIUXFloatButtonCursor(t *testing.T) {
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
		for _, p := range []ui.Point{
			{X: b.X + b.W/2, Y: b.Y + b.H/2},
			{X: b.X + 1, Y: b.Y + 1},
			{X: b.X + b.W - 2, Y: b.Y + 1},
			{X: b.X + 1, Y: b.Y + b.H - 2},
			{X: b.X + b.W - 2, Y: b.Y + b.H - 2},
		} {
			checkPoint(t, tt, p.X, p.Y, want, what)
		}
	}
	buttonRect := func(t *testing.T, tt *ui.Tester, name string, wantDisabled bool) ui.Rect {
		t.Helper()
		var info ui.AccessInfo
		var ok bool
		if name == "" {
			// MyGo AccessByRole(name="") 是通配任意 name，不能证明空名；
			// 在 AccessAll 中只认 RoleButton 且 Name 明确为空者。
			for _, a := range tt.AccessAll() {
				if a.Role == ui.RoleButton && a.Name == "" {
					info, ok = a, true
					break
				}
			}
		} else {
			info, ok = tt.Access(name)
		}
		if !ok {
			t.Fatalf("找不到按钮 Access %q", name)
		}
		if info.Role != ui.RoleButton {
			t.Fatalf("%q Role=%v，want RoleButton", name, info.Role)
		}
		if info.Name != name {
			t.Fatalf("%q Access.Name=%q，want %q", name, info.Name, name)
		}
		if info.Disabled != wantDisabled || info.Focusable != !wantDisabled {
			t.Fatalf("%q Disabled=%v Focusable=%v，want Disabled=%v Focusable=%v",
				name, info.Disabled, info.Focusable, wantDisabled, !wantDisabled)
		}
		if info.Bounds.W <= 0 || info.Bounds.H <= 0 {
			t.Fatalf("%q bounds=%+v 不可见", name, info.Bounds)
		}
		return info.Bounds
	}

	t.Run("circle_tooltip_disabled_toggle", func(t *testing.T) {
		disabled, clicked := false, 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			opts := []ant.FloatButtonOption{
				ant.FloatInline(), ant.FloatTooltip("帮助"),
				ant.FloatOnClick(func() { clicked++ }),
			}
			if disabled {
				opts = append(opts, ant.FloatDisabled())
			}
			ant.FloatButton(c, opts...)
		}, 640, 480)
		tt.Frame()
		b := buttonRect(t, tt, "帮助", false)
		if b.W != 40 || b.H != 40 {
			t.Fatalf("默认 circle bounds=%+v，want 40×40", b)
		}
		checkRect(t, tt, b, ui.CursorPointer, "FloatButton 启用")
		checkPoint(t, tt, b.X-2, b.Y+b.H/2, ui.CursorDefault, "启用按钮左外2px")
		checkPoint(t, tt, b.X+b.W+2, b.Y+b.H/2, ui.CursorDefault, "启用按钮右外2px")

		// Pressed 仍 pointer、CancelPress 不触发点击。
		tt.Press(b.X+b.W/2, b.Y+b.H/2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("按下 FloatButton 时 cursor=%v，want pointer", got)
		}
		tt.CancelPress()
		tt.Frame()
		if clicked != 0 {
			t.Fatalf("CancelPress 后 clicked=%d，want 0", clicked)
		}
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("CancelPress 后仍悬停 cursor=%v，want pointer", got)
		}
		tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
		tt.Frame()
		if clicked != 1 {
			t.Fatalf("点击启用 FloatButton 后 clicked=%d，want 1", clicked)
		}

		// 启用→FloatDisabled：整块 pointer→not-allowed，点击不触发。
		disabled = true
		tt.Frame()
		bd := buttonRect(t, tt, "帮助", true)
		checkRect(t, tt, bd, ui.CursorNotAllowed, "FloatDisabled")
		checkPoint(t, tt, bd.X-2, bd.Y+bd.H/2, ui.CursorDefault, "禁用按钮左外2px")
		tt.ClickAt(bd.X+bd.W/2, bd.Y+bd.H/2)
		tt.Frame()
		if clicked != 1 {
			t.Fatalf("点击禁用 FloatButton 后 clicked=%d，want 1", clicked)
		}

		// 禁用→启用：立即恢复 pointer，可再次点击。
		disabled = false
		tt.Frame()
		be := buttonRect(t, tt, "帮助", false)
		checkRect(t, tt, be, ui.CursorPointer, "FloatButton 回启用")
		tt.ClickAt(be.X+be.W/2, be.Y+be.H/2)
		tt.Frame()
		if clicked != 2 {
			t.Fatalf("回启用点击后 clicked=%d，want 2", clicked)
		}
	})

	t.Run("primary_and_square_description", func(t *testing.T) {
		primaryClicked, squareClicked := 0, 0
		primaryDisabled, squareDisabled := false, false
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Row(c).Gap(12).Children(func() {
				popts := []ant.FloatButtonOption{
					ant.FloatInline(), ant.FloatPrimary(), ant.FloatTooltip("主操作"),
					ant.FloatOnClick(func() { primaryClicked++ }),
				}
				sopts := []ant.FloatButtonOption{
					ant.FloatInline(), ant.FloatShape(ant.FloatShapeSquare),
					ant.FloatDescription("帮助"), ant.FloatOnClick(func() { squareClicked++ }),
				}
				if primaryDisabled {
					popts = append(popts, ant.FloatDisabled())
				}
				if squareDisabled {
					sopts = append(sopts, ant.FloatDisabled())
				}
				ant.FloatButton(c, popts...)
				ant.FloatButton(c, sopts...)
			})
		}, 640, 480)
		tt.Frame()
		pb := buttonRect(t, tt, "主操作", false)
		sb := buttonRect(t, tt, "帮助", false)
		if pb.W != 40 || pb.H != 40 {
			t.Fatalf("primary circle bounds=%+v，want 40×40", pb)
		}
		if sb.W != 40 || sb.H <= 40 {
			t.Fatalf("square description bounds=%+v，want 宽40且含文字高度>40", sb)
		}
		checkRect(t, tt, pb, ui.CursorPointer, "FloatPrimary circle")
		checkRect(t, tt, sb, ui.CursorPointer, "square description")
		// Row 的 gap 不属于按钮，保持 default。
		checkPoint(t, tt, pb.X+pb.W+1, pb.Y+pb.H/2, ui.CursorDefault, "两个 FloatButton 间 gap")
		tt.ClickAt(pb.X+pb.W/2, pb.Y+pb.H/2)
		tt.Frame()
		if primaryClicked != 1 || squareClicked != 0 {
			t.Fatalf("点 primary 后 primary=%d square=%d，want 1/0", primaryClicked, squareClicked)
		}

		// 只禁用 primary：它整块 not-allowed，square 仍 pointer 可点。
		primaryDisabled = true
		tt.Frame()
		pbd := buttonRect(t, tt, "主操作", true)
		checkRect(t, tt, pbd, ui.CursorNotAllowed, "FloatPrimary 禁用")
		sbLive := buttonRect(t, tt, "帮助", false)
		checkPoint(t, tt, sbLive.X+sbLive.W/2, sbLive.Y+sbLive.H/2, ui.CursorPointer, "primary 禁用时 square 仍启用")
		tt.ClickAt(pbd.X+pbd.W/2, pbd.Y+pbd.H/2)
		tt.Frame()
		if primaryClicked != 1 || squareClicked != 0 {
			t.Fatalf("点禁用 primary 后 primary=%d square=%d，want 1/0", primaryClicked, squareClicked)
		}

		// primary 回启用后，仅禁用无 tooltip 的 square description：它
		// not-allowed，primary 仍 pointer。
		primaryDisabled = false
		squareDisabled = true
		tt.Frame()
		pbe := buttonRect(t, tt, "主操作", false)
		sbd := buttonRect(t, tt, "帮助", true)
		checkPoint(t, tt, pbe.X+pbe.W/2, pbe.Y+pbe.H/2, ui.CursorPointer, "square 禁用时 primary 仍启用")
		checkRect(t, tt, sbd, ui.CursorNotAllowed, "square description 禁用")
		tt.ClickAt(sbd.X+sbd.W/2, sbd.Y+sbd.H/2)
		tt.Frame()
		if primaryClicked != 1 || squareClicked != 0 {
			t.Fatalf("点禁用 square 后 primary=%d square=%d，want 1/0", primaryClicked, squareClicked)
		}

		squareDisabled = false
		tt.Frame()
		sbe := buttonRect(t, tt, "帮助", false)
		checkRect(t, tt, sbe, ui.CursorPointer, "square description 回启用")
		tt.ClickAt(sbe.X+sbe.W/2, sbe.Y+sbe.H/2)
		tt.Frame()
		if primaryClicked != 1 || squareClicked != 1 {
			t.Fatalf("点 square 后 primary=%d square=%d，want 1/1", primaryClicked, squareClicked)
		}
	})

	t.Run("fixed_placement", func(t *testing.T) {
		disabled, clicked := false, 0
		right, bottom := float32(6), float32(12)
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			opts := []ant.FloatButtonOption{
				ant.FloatTooltip("固定帮助"), ant.FloatOnClick(func() { clicked++ }),
				ant.FloatOffset(right, bottom),
			}
			if disabled {
				opts = append(opts, ant.FloatDisabled())
			}
			ant.FloatButton(c, opts...)
		}, 640, 480)
		tt.Frame()
		b := buttonRect(t, tt, "固定帮助", false)
		if b.W != 40 || b.H != 40 {
			t.Fatalf("fixed FloatButton bounds=%+v，want 40×40", b)
		}
		checkRect(t, tt, b, ui.CursorPointer, "fixed FloatButton")
		checkPoint(t, tt, b.X-2, b.Y+b.H/2, ui.CursorDefault, "fixed 按钮左外2px")
		checkPoint(t, tt, 100, 100, ui.CursorDefault, "窗口空白")
		tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
		tt.Frame()
		if clicked != 1 {
			t.Fatalf("点击 fixed FloatButton 后 clicked=%d，want 1", clicked)
		}
		disabled = true
		tt.Frame()
		bd := buttonRect(t, tt, "固定帮助", true)
		checkRect(t, tt, bd, ui.CursorNotAllowed, "fixed FloatButton 禁用")
		checkPoint(t, tt, bd.X-2, bd.Y+bd.H/2, ui.CursorDefault, "fixed 禁用按钮左外2px")
		tt.ClickAt(bd.X+bd.W/2, bd.Y+bd.H/2)
		tt.Frame()
		if clicked != 1 {
			t.Fatalf("点击 fixed 禁用按钮后 clicked=%d，want 1", clicked)
		}
		disabled = false
		tt.Frame()
		be := buttonRect(t, tt, "固定帮助", false)
		checkRect(t, tt, be, ui.CursorPointer, "fixed FloatButton 回启用")
		// 自定义 FloatOffset 后仍是同一 cursor 语义（启/禁都不依赖默认偏移）。
		right, bottom = 1, 2
		tt.Frame()
		custom := buttonRect(t, tt, "固定帮助", false)
		if custom.X == be.X && custom.Y == be.Y {
			t.Fatalf("FloatOffset(%v,%v) 后 bounds 未变化: %+v", right, bottom, custom)
		}
		checkRect(t, tt, custom, ui.CursorPointer, "FloatOffset 自定义位置启用")
		tt.ClickAt(custom.X+custom.W/2, custom.Y+custom.H/2)
		tt.Frame()
		if clicked != 2 {
			t.Fatalf("点击自定义偏移 fixed 按钮后 clicked=%d，want 2", clicked)
		}
		disabled = true
		tt.Frame()
		customD := buttonRect(t, tt, "固定帮助", true)
		checkRect(t, tt, customD, ui.CursorNotAllowed, "FloatOffset 自定义位置禁用")
		checkPoint(t, tt, customD.X-2, customD.Y+customD.H/2, ui.CursorDefault, "自定义偏移禁用按钮左外2px")
		tt.ClickAt(customD.X+customD.W/2, customD.Y+customD.H/2)
		tt.Frame()
		if clicked != 2 {
			t.Fatalf("点击自定义偏移禁用按钮后 clicked=%d，want 2", clicked)
		}
		// 偏移归零（right/bottom<=0）也必须保持相同 cursor 语义。
		right, bottom = 0, 0
		disabled = false
		tt.Frame()
		zero := buttonRect(t, tt, "固定帮助", false)
		if zero.X == custom.X && zero.Y == custom.Y {
			t.Fatalf("FloatOffset(%v,%v) 后 bounds 未变化: %+v", right, bottom, zero)
		}
		checkRect(t, tt, zero, ui.CursorPointer, "FloatOffset(0,0) 启用")
		tt.ClickAt(zero.X+zero.W/2, zero.Y+zero.H/2)
		tt.Frame()
		if clicked != 3 {
			t.Fatalf("点击零偏移 fixed 按钮后 clicked=%d，want 3", clicked)
		}
		disabled = true
		tt.Frame()
		zeroD := buttonRect(t, tt, "固定帮助", true)
		checkRect(t, tt, zeroD, ui.CursorNotAllowed, "FloatOffset(0,0) 禁用")
		checkPoint(t, tt, zeroD.X-2, zeroD.Y+zeroD.H/2, ui.CursorDefault, "零偏移禁用按钮左外2px")
		tt.ClickAt(zeroD.X+zeroD.W/2, zeroD.Y+zeroD.H/2)
		tt.Frame()
		if clicked != 3 {
			t.Fatalf("点击零偏移禁用按钮后 clicked=%d，want 3", clicked)
		}
	})

	t.Run("plain_circle_without_tooltip", func(t *testing.T) {
		clicked, noCbDisabled := 0, false
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ui.Row(c).Gap(12).Children(func() {
					ant.FloatButton(c, ant.FloatInline(), ant.FloatOnClick(func() { clicked++ }))
					// 无 OnClick（nil 回调）的 FloatButton 仍应 pointer。
					nopts := []ant.FloatButtonOption{ant.FloatInline(), ant.FloatTooltip("无回调")}
					if noCbDisabled {
						nopts = append(nopts, ant.FloatDisabled())
					}
					ant.FloatButton(c, nopts...)
				})
			})
		}, 640, 480)
		tt.Frame()
		// 无 tooltip 且无 description 时没有 Label；buttonRect 显式
		// 断言 RoleButton 的 Name 为空（不把 AccessByRole 通配当空名）。
		b := buttonRect(t, tt, "", false)
		checkRect(t, tt, b, ui.CursorPointer, "无 tooltip circle")
		checkPoint(t, tt, b.X-2, b.Y+b.H/2, ui.CursorDefault, "无 tooltip 按钮左外2px")
		nb := buttonRect(t, tt, "无回调", false)
		checkRect(t, tt, nb, ui.CursorPointer, "nil OnClick circle")
		checkPoint(t, tt, nb.X-1, nb.Y+nb.H/2, ui.CursorDefault, "两个 circle 间 gap")
		tt.ClickAt(nb.X+nb.W/2, nb.Y+nb.H/2)
		tt.Frame()
		if clicked != 0 {
			t.Fatalf("点击无回调按钮后 clicked=%d，want 0", clicked)
		}
		tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
		tt.Frame()
		if clicked != 1 {
			t.Fatalf("点击无 tooltip FloatButton 后 clicked=%d，want 1", clicked)
		}
		// nil 回调的按钮被禁用时同样 not-allowed。
		noCbDisabled = true
		tt.Frame()
		nbd := buttonRect(t, tt, "无回调", true)
		checkRect(t, tt, nbd, ui.CursorNotAllowed, "nil OnClick circle 禁用")
		noCbDisabled = false
		tt.Frame()
		nbe := buttonRect(t, tt, "无回调", false)
		checkPoint(t, tt, nbe.X+nbe.W/2, nbe.Y+nbe.H/2, ui.CursorPointer, "nil OnClick circle 回启用")
	})

	t.Run("backtop_alias", func(t *testing.T) {
		disabled, clicked := false, 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			opts := []ant.FloatButtonOption{
				ant.FloatInline(), ant.FloatOnClick(func() { clicked++ }),
			}
			if disabled {
				opts = append(opts, ant.FloatDisabled())
			}
			ant.BackTop(c, opts...)
		}, 640, 480)
		tt.Frame()
		name := ant.DefaultLocale().BackTop
		b := buttonRect(t, tt, name, false)
		checkRect(t, tt, b, ui.CursorPointer, "BackTop 启用")
		checkPoint(t, tt, b.X-2, b.Y+b.H/2, ui.CursorDefault, "BackTop 左外2px")
		tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
		tt.Frame()
		if clicked != 1 {
			t.Fatalf("点击 BackTop 后 clicked=%d，want 1", clicked)
		}

		disabled = true
		tt.Frame()
		bd := buttonRect(t, tt, name, true)
		checkRect(t, tt, bd, ui.CursorNotAllowed, "BackTop FloatDisabled")
		tt.ClickAt(bd.X+bd.W/2, bd.Y+bd.H/2)
		tt.Frame()
		if clicked != 1 {
			t.Fatalf("点击禁用 BackTop 后 clicked=%d，want 1", clicked)
		}
		disabled = false
		tt.Frame()
		be := buttonRect(t, tt, name, false)
		checkRect(t, tt, be, ui.CursorPointer, "BackTop 回启用")
	})

	t.Run("initially_disabled", func(t *testing.T) {
		// 首帧就传 FloatDisabled（没有此前启用/悬停历史）也必须
		// not-allowed，不能被 Hovered() 之类的状态判断漏掉。
		clicked := 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ant.FloatButton(c, ant.FloatInline(), ant.FloatTooltip("初始禁用"),
				ant.FloatDisabled(), ant.FloatOnClick(func() { clicked++ }))
		}, 640, 480)
		tt.Frame()
		b := buttonRect(t, tt, "初始禁用", true)
		checkRect(t, tt, b, ui.CursorNotAllowed, "首帧禁用 FloatButton")
		checkPoint(t, tt, b.X-2, b.Y+b.H/2, ui.CursorDefault, "首帧禁用按钮左外2px")
		tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
		tt.Frame()
		if clicked != 0 {
			t.Fatalf("点击首帧禁用按钮后 clicked=%d，want 0", clicked)
		}
		checkRect(t, tt, buttonRect(t, tt, "初始禁用", true), ui.CursorNotAllowed, "首帧禁用点击后")
	})

	t.Run("field_combinations", func(t *testing.T) {
		disabled := false
		clicks := [4]int{}
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			extra := []ant.FloatButtonOption{}
			if disabled {
				extra = append(extra, ant.FloatDisabled())
			}
			build := func(opts ...ant.FloatButtonOption) {
				all := append([]ant.FloatButtonOption{}, opts...)
				all = append(all, extra...)
				ant.FloatButton(c, all...)
			}
			ui.Column(c).Padding(20).Gap(8).Children(func() {
				// primary × square × description（无 tooltip）。
				build(ant.FloatInline(), ant.FloatPrimary(), ant.FloatShape(ant.FloatShapeSquare),
					ant.FloatDescription("主色方形"), ant.FloatOnClick(func() { clicks[0]++ }))
				// square 但没有 description（tooltip 给名字）。
				build(ant.FloatInline(), ant.FloatShape(ant.FloatShapeSquare),
					ant.FloatTooltip("无描述方形"), ant.FloatOnClick(func() { clicks[1]++ }))
				// 自定义 FloatIcon，而不是默认 File/Up。
				build(ant.FloatInline(), ant.FloatIcon(ant.QuestionCircle),
					ant.FloatTooltip("自定义图标"), ant.FloatOnClick(func() { clicks[2]++ }))
				// primary 且没有 tooltip/description（Access 名为空）。
				build(ant.FloatInline(), ant.FloatPrimary(), ant.FloatOnClick(func() { clicks[3]++ }))
			})
		}, 640, 480)
		tt.Frame()
		names := []string{"主色方形", "无描述方形", "自定义图标", ""}
		for _, name := range names {
			b := buttonRect(t, tt, name, false)
			checkRect(t, tt, b, ui.CursorPointer, "字段组合 "+name)
			tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
			tt.Frame()
		}
		if clicks != [4]int{1, 1, 1, 1} {
			t.Fatalf("字段组合启用点击 clicks=%v，want [1 1 1 1]", clicks)
		}
		disabled = true
		tt.Frame()
		for _, name := range names {
			b := buttonRect(t, tt, name, true)
			checkRect(t, tt, b, ui.CursorNotAllowed, "字段组合禁用 "+name)
			tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
			tt.Frame()
		}
		if clicks != [4]int{1, 1, 1, 1} {
			t.Fatalf("字段组合禁用点击 clicks=%v，want [1 1 1 1]", clicks)
		}
		disabled = false
		tt.Frame()
		for _, name := range names {
			b := buttonRect(t, tt, name, false)
			checkPoint(t, tt, b.X+b.W/2, b.Y+b.H/2, ui.CursorPointer, "字段组合回启用 "+name)
		}
	})

	t.Run("theme_density_matrix", func(t *testing.T) {
		themes := []struct {
			name  string
			apply func(*ui.Context)
		}{
			{"light_standard", func(c *ui.Context) { ant.Apply(c, ant.Light()) }},
			{"light_compact", func(c *ui.Context) { ant.Apply(c, ant.Light(ant.WithDensity(ant.Compact))) }},
			{"dark_standard", func(c *ui.Context) { ant.Apply(c, ant.Dark()) }},
			{"dark_compact", func(c *ui.Context) { ant.Apply(c, ant.Dark(ant.WithDensity(ant.Compact))) }},
		}
		for _, tc := range themes {
			t.Run(tc.name, func(t *testing.T) {
				disabled := false
				clicks := [3]int{}
				tt := ui.NewTester(func(c *ui.Context) {
					tc.apply(c)
					ui.Column(c).Padding(20).Gap(8).Children(func() {
						opts := []ant.FloatButtonOption{
							ant.FloatInline(), ant.FloatShape(ant.FloatShapeSquare),
							ant.FloatDescription("帮助"), ant.FloatTooltip("主题帮助"),
							ant.FloatOnClick(func() { clicks[0]++ }),
						}
						bt := []ant.FloatButtonOption{
							ant.FloatInline(), ant.FloatOnClick(func() { clicks[1]++ }),
						}
						prime := []ant.FloatButtonOption{
							ant.FloatInline(), ant.FloatPrimary(), ant.FloatTooltip("主题主色"),
							ant.FloatOnClick(func() { clicks[2]++ }),
						}
						if disabled {
							opts = append(opts, ant.FloatDisabled())
							bt = append(bt, ant.FloatDisabled())
							prime = append(prime, ant.FloatDisabled())
						}
						ant.FloatButton(c, opts...)
						ant.FloatButton(c, prime...)
						ant.BackTop(c, bt...)
					})
				}, 640, 480)
				tt.Frame()
				fb := buttonRect(t, tt, "主题帮助", false)
				bt := buttonRect(t, tt, ant.DefaultLocale().BackTop, false)
				pr := buttonRect(t, tt, "主题主色", false)
				checkRect(t, tt, fb, ui.CursorPointer, tc.name+" FloatButton")
				checkRect(t, tt, bt, ui.CursorPointer, tc.name+" BackTop")
				checkRect(t, tt, pr, ui.CursorPointer, tc.name+" FloatPrimary")
				tt.ClickAt(fb.X+fb.W/2, fb.Y+fb.H/2)
				tt.ClickAt(bt.X+bt.W/2, bt.Y+bt.H/2)
				tt.ClickAt(pr.X+pr.W/2, pr.Y+pr.H/2)
				tt.Frame()
				if clicks != [3]int{1, 1, 1} {
					t.Fatalf("%s 启用点击 clicks=%v，want [1 1 1]", tc.name, clicks)
				}

				disabled = true
				tt.Frame()
				fbd := buttonRect(t, tt, "主题帮助", true)
				btd := buttonRect(t, tt, ant.DefaultLocale().BackTop, true)
				prd := buttonRect(t, tt, "主题主色", true)
				checkRect(t, tt, fbd, ui.CursorNotAllowed, tc.name+" FloatButton 禁用")
				checkRect(t, tt, btd, ui.CursorNotAllowed, tc.name+" BackTop 禁用")
				checkRect(t, tt, prd, ui.CursorNotAllowed, tc.name+" FloatPrimary 禁用")
				tt.ClickAt(fbd.X+fbd.W/2, fbd.Y+fbd.H/2)
				tt.ClickAt(btd.X+btd.W/2, btd.Y+btd.H/2)
				tt.ClickAt(prd.X+prd.W/2, prd.Y+prd.H/2)
				tt.Frame()
				if clicks != [3]int{1, 1, 1} {
					t.Fatalf("%s 禁用点击 clicks=%v，want [1 1 1]", tc.name, clicks)
				}

				disabled = false
				tt.Frame()
				fbe := buttonRect(t, tt, "主题帮助", false)
				bte := buttonRect(t, tt, ant.DefaultLocale().BackTop, false)
				pre := buttonRect(t, tt, "主题主色", false)
				checkPoint(t, tt, fbe.X+fbe.W/2, fbe.Y+fbe.H/2, ui.CursorPointer, tc.name+" FloatButton 回启用")
				checkPoint(t, tt, bte.X+bte.W/2, bte.Y+bte.H/2, ui.CursorPointer, tc.name+" BackTop 回启用")
				checkPoint(t, tt, pre.X+pre.W/2, pre.Y+pre.H/2, ui.CursorPointer, tc.name+" FloatPrimary 回启用")
			})
		}
	})
}
