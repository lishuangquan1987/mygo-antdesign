package ant_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXCardHoverableCursor：antd 6.7.2 card/style/index.js:253-260
// 的 .ant-card-hoverable 根设 cursor:pointer，并把它与 :hover 的边框/阴影
// 同放在 hoverable 块；card/Card.js:176-179 仅在 hoverable 时加根类。
// v1 ant/display.go 的 Card 返回根 Column，原本只有
// cfg.hoverable && el.Hovered() 的阴影分支，从未设 cursor。Round48 仅在
// cfg.hoverable 时给该根设 ui.CursorPointer；普通 Card 保持 default。
// 不改既有 hover 阴影条件、边框/圆角/颜色/布局/几何/动画/API/token/golden/v2。
//
// 边界：antd card/style/index.js:81-133 还让 actions 的 li > span 单独
// cursor:pointer；v1 CardActions 直接把用户闭包放进底部 Row，没有可包一层
// 的 action item DOM。本轮不把整个 footer/普通文本设为 pointer，也不逐个
// 包装闭包内容；非 hoverable Card 的普通操作文本仍 default，操作按钮保持
// 自己的 pointer（既有 Button 行为）。hoverable 根 pointer 自然由 footer
// 的普通文本/内边距继承；纯 hoverable 根之外仍 default，不泄漏到父级或相邻。
// Card 没有 Disabled / OnClick / AriaLabel / loading / tabs / cover / meta
// 这些额外 API；未声称点击/键盘语义、user-select 或新增过渡动画。
func TestUIUXCardHoverableCursor(t *testing.T) {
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
	checkOutside := func(t *testing.T, tt *ui.Tester, b ui.Rect, what string) {
		t.Helper()
		cx, cy := b.X+b.W/2, b.Y+b.H/2
		checkPoint(t, tt, b.X-2, cy, ui.CursorDefault, what+" 左外")
		checkPoint(t, tt, b.X+b.W+2, cy, ui.CursorDefault, what+" 右外")
		checkPoint(t, tt, cx, b.Y-2, ui.CursorDefault, what+" 上外")
		checkPoint(t, tt, cx, b.Y+b.H+2, ui.CursorDefault, what+" 下外")
	}
	// 测试把 Label("卡片根") 临时加在 Card 返回的根 Column 上，只用于从
	// Access 读取整卡 bounds；Label 使该根成为有名字的 RoleGroup。Card 本身
	// 不设这个 Label，也不改其 API/布局/命中/焦点或禁用状态。
	rootAccess := func(t *testing.T, tt *ui.Tester, name string) ui.Rect {
		t.Helper()
		info, ok := tt.Access(name)
		if !ok {
			t.Fatalf("找不到 Card 根 Access %q", name)
		}
		if info.Role != ui.RoleGroup || info.Name != name || info.Focusable || info.Disabled {
			t.Fatalf("%q Role=%v Name=%q Focusable=%v Disabled=%v，want RoleGroup/同名/false/false",
				name, info.Role, info.Name, info.Focusable, info.Disabled)
		}
		if info.Bounds.W <= 2 || info.Bounds.H <= 2 {
			t.Fatalf("%q bounds=%+v 太小", name, info.Bounds)
		}
		return info.Bounds
	}
	textAccess := func(t *testing.T, tt *ui.Tester, name string) ui.Rect {
		t.Helper()
		info, ok := tt.Access(name)
		if !ok {
			t.Fatalf("找不到文本 Access %q", name)
		}
		if info.Role != ui.RoleText || info.Name != name || info.Focusable || info.Disabled {
			t.Fatalf("%q Role=%v Focusable=%v Disabled=%v，want RoleText/false/false",
				name, info.Role, info.Focusable, info.Disabled)
		}
		return info.Bounds
	}
	buttonAccess := func(t *testing.T, tt *ui.Tester, name string) ui.Rect {
		t.Helper()
		info, ok := tt.Access(name)
		if !ok {
			t.Fatalf("找不到按钮 Access %q", name)
		}
		if info.Role != ui.RoleButton || info.Name != name || info.Disabled || !info.Focusable {
			t.Fatalf("%q Role=%v Name=%q Disabled=%v Focusable=%v，want RoleButton/同名/false/true",
				name, info.Role, info.Name, info.Disabled, info.Focusable)
		}
		return info.Bounds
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

	t.Run("plain_hoverable_and_action_boundary", func(t *testing.T) {
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Gap(12).Children(func() {
				plain := ant.Card(c, "普通标题", func() {
					ant.Paragraph(c, "普通正文")
				},
					ant.CardExtra(func() { ant.Button(c, "普通更多", ant.ButtonText()) }),
					ant.CardActions(func() {
						ui.Text(c, "普通操作文本")
						ant.Button(c, "普通操作按钮")
					}))
				plain.Label("普通卡片根")
				hover := ant.Card(c, "悬停标题", func() {
					ant.Paragraph(c, "悬停正文")
				},
					ant.CardHoverable(),
					ant.CardExtra(func() { ant.Button(c, "悬停更多", ant.ButtonText()) }),
					ant.CardActions(func() {
						ui.Text(c, "悬停操作文本")
						ant.Button(c, "悬停操作按钮")
					}))
				hover.Label("悬停卡片根")
			})
		}, 720, 560)
		tt.Frame()
		plain := rootAccess(t, tt, "普通卡片根")
		hover := rootAccess(t, tt, "悬停卡片根")
		checkRect(t, tt, plain, ui.CursorDefault, "普通 Card 根")
		checkOutside(t, tt, plain, "普通 Card")
		checkRect(t, tt, hover, ui.CursorPointer, "CardHoverable 根")
		checkOutside(t, tt, hover, "CardHoverable")
		for _, name := range []string{"普通标题", "普通正文", "普通操作文本"} {
			checkRect(t, tt, textAccess(t, tt, name), ui.CursorDefault, "普通 Card "+name)
		}
		for _, name := range []string{"悬停标题", "悬停正文", "悬停操作文本"} {
			checkRect(t, tt, textAccess(t, tt, name), ui.CursorPointer, "CardHoverable "+name)
		}
		for _, name := range []string{"普通更多", "普通操作按钮", "悬停更多", "悬停操作按钮"} {
			b := buttonAccess(t, tt, name)
			checkPoint(t, tt, b.X+b.W/2, b.Y+b.H/2, ui.CursorPointer, name)
		}
		// 非 hoverable 的 CardActions 普通文本仍 default：这是登记边界，
		// 不把整个 footer 的 padding/普通文本误设为 pointer。
		checkPoint(t, tt, plain.X+plain.W/2, plain.Y+plain.H-12,
			ui.CursorDefault, "普通 footer padding")
	})

	t.Run("hover_and_dynamic_toggle", func(t *testing.T) {
		var hoverable bool
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				opts := []ant.CardOption{}
				if hoverable {
					opts = append(opts, ant.CardHoverable())
				}
				card := ant.Card(c, "切换标题", func() { ant.Paragraph(c, "切换正文") }, opts...)
				card.Label("切换卡片根")
			})
		}, 640, 480)
		tt.Frame()
		b0 := rootAccess(t, tt, "切换卡片根")
		checkRect(t, tt, b0, ui.CursorDefault, "初始普通 Card")
		hoverable = true
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("指针仍在同一位置时切到 CardHoverable，cursor = %v，want %v", got, ui.CursorPointer)
		}
		b1 := rootAccess(t, tt, "切换卡片根")
		if b1 != b0 {
			t.Fatalf("切到 CardHoverable bounds=%+v，原 %+v", b1, b0)
		}
		checkRect(t, tt, b1, ui.CursorPointer, "动态切到 CardHoverable")
		cx, cy := b1.X+b1.W/2, b1.Y+b1.H/2
		tt.Move(cx, cy)
		tt.Frame()
		tt.Press(cx, cy)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("CardHoverable 按下时 cursor = %v，want %v", got, ui.CursorPointer)
		}
		// 按住后拖出根外：普通 Card 根不是点击/按压目标，指针在外应 default；
		// 若实现读取 el.Clicked() 把根变成 clickable，pressed 会把它留在外
		// 面的 cursor 继续报 pointer，并抢走可点击父级的点击。
		tt.Move(b1.X-2, cy)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorDefault {
			t.Fatalf("CardHoverable 按住后移到根外 cursor = %v，want %v", got, ui.CursorDefault)
		}
		tt.CancelPress()
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorDefault {
			t.Fatalf("CardHoverable 根外 CancelPress 后 cursor = %v，want %v", got, ui.CursorDefault)
		}
		tt.Move(cx, cy)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("CardHoverable 取消按压后移回根内 cursor = %v，want %v", got, ui.CursorPointer)
		}
		tt.Press(cx, cy)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("CardHoverable 移回根内再次按下 cursor = %v，want %v", got, ui.CursorPointer)
		}
		tt.Release(cx, cy)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("CardHoverable 释放时 cursor = %v，want %v", got, ui.CursorPointer)
		}
		tt.ClickAt(cx, cy)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("CardHoverable 点击后 cursor = %v，want %v", got, ui.CursorPointer)
		}
		if b := rootAccess(t, tt, "切换卡片根"); b != b0 {
			t.Fatalf("按下/释放/点击后 bounds=%+v，原 %+v", b, b0)
		}
		// 标题行中间的空白处不是文字/按钮：整张 hoverable 根在该处也必须保持
		// pointer 穿过按下、释放的帧。
		px, py := b1.X+b1.W/2, b1.Y+20
		tt.Move(px, py)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("CardHoverable 标题行空白处 cursor = %v，want %v", got, ui.CursorPointer)
		}
		tt.Press(px, py)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("CardHoverable 标题行空白处按下时 cursor = %v，want %v", got, ui.CursorPointer)
		}
		tt.Release(px, py)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("CardHoverable 标题行空白处释放时 cursor = %v，want %v", got, ui.CursorPointer)
		}
		checkOutside(t, tt, b1, "动态 CardHoverable")
		hoverable = false
		tt.Frame()
		checkRect(t, tt, b0, ui.CursorDefault, "动态切回普通 Card")
		hoverable = true
		tt.Frame()
		if b2 := rootAccess(t, tt, "切换卡片根"); b2 != b0 {
			t.Fatalf("再次切到 CardHoverable bounds=%+v，原 %+v", b2, b0)
		}
		checkRect(t, tt, b0, ui.CursorPointer, "再次切到 CardHoverable")
		checkPoint(t, tt, b0.X-2, b0.Y+b0.H/2, ui.CursorDefault, "动态切到 CardHoverable 左外")
	})

	t.Run("hoverable_does_not_capture_parent_click", func(t *testing.T) {
		clicks := 0
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			parent := ui.Column(c).FillWidth().Padding(20).OnClick(func() { clicks++ })
			parent.Children(func() {
				card := ant.Card(c, "父级点击", func() {
					ant.Paragraph(c, "可点击父内正文")
				}, ant.CardHoverable())
				card.Label("父内卡片根")
			})
		}, 640, 480)
		tt.Frame()
		b := rootAccess(t, tt, "父内卡片根")
		checkRect(t, tt, b, ui.CursorPointer, "可点击父内 CardHoverable 根")
		clicks = 0
		tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
		tt.Frame()
		if clicks != 1 {
			t.Fatalf("点击可点击父内的 CardHoverable 后父 OnClick=%d 次，want 1", clicks)
		}
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("点击可点击父内的 CardHoverable 后 cursor = %v，want %v", got, ui.CursorPointer)
		}
		if b2 := rootAccess(t, tt, "父内卡片根"); b2 != b {
			t.Fatalf("点击可点击父内的 CardHoverable 后 bounds=%+v，原 %+v", b2, b)
		}
	})

	t.Run("pressed_focusable_child_keeps_root_pointer", func(t *testing.T) {
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				card := ant.Card(c, "可聚焦子块", func() {
					ui.Column(c).FillWidth().Height(32).Focusable().Label("探针可聚焦子块")
				}, ant.CardHoverable())
				card.Label("可聚焦父卡片根")
			})
		}, 640, 480)
		tt.Frame()
		b := rootAccess(t, tt, "可聚焦父卡片根")
		checkRect(t, tt, b, ui.CursorPointer, "含可聚焦子块的 CardHoverable 根")
		probe, ok := tt.Access("探针可聚焦子块")
		if !ok || !probe.Focusable || probe.Bounds.W <= 0 || probe.Bounds.H <= 0 {
			t.Fatalf("找不到有效可聚焦子块 Access: ok=%v Focusable=%v bounds=%+v",
				ok, probe.Focusable, probe.Bounds)
		}
		cx, cy := probe.Bounds.X+probe.Bounds.W/2, probe.Bounds.Y+probe.Bounds.H/2
		tt.Move(cx, cy)
		tt.Frame()
		tt.Press(cx, cy)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("可聚焦子块按下时 cursor = %v，want %v", got, ui.CursorPointer)
		}
		// 子块是 MyGo interactive target，按压期间 hover 链冻结。根仍须保留
		// 无条件 pointer（Hovered-only 门控会因 pointer 离开 root 而误回 default）。
		tt.Move(b.X-2, cy)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("按住可聚焦子块拖到 Card 根外 cursor = %v，want %v", got, ui.CursorPointer)
		}
		tt.Release(b.X-2, cy)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorDefault {
			t.Fatalf("在根外释放后 cursor = %v，want %v", got, ui.CursorDefault)
		}
		tt.Move(cx, cy)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("释放后移回可聚焦子块 cursor = %v，want %v", got, ui.CursorPointer)
		}
	})

	t.Run("minimal_and_contentless_shapes", func(t *testing.T) {
		shapes := []struct {
			name    string
			title   string
			extra   bool
			actions bool
		}{
			{"empty_root", "", false, false},
			{"header_only", "仅有标题", false, false},
			{"extra_only", "", true, false},
			{"actions_only", "", false, true},
		}
		for _, shape := range shapes {
			for _, hoverable := range []bool{false, true} {
				what := fmt.Sprintf("%s hoverable=%v", shape.name, hoverable)
				tt := ui.NewTester(func(c *ui.Context) {
					ant.Apply(c, ant.Light())
					ui.Column(c).Padding(20).Children(func() {
						opts := []ant.CardOption{}
						if hoverable {
							opts = append(opts, ant.CardHoverable())
						}
						if shape.extra {
							opts = append(opts, ant.CardExtra(func() {
								ant.Button(c, "形状更多", ant.ButtonText())
							}))
						}
						if shape.actions {
							opts = append(opts, ant.CardActions(func() {
								ui.Text(c, "形状操作文本")
								ant.Button(c, "形状操作按钮")
							}))
						}
						card := ant.Card(c, shape.title, func() {}, opts...)
						card.Label("卡片根")
					})
				}, 640, 480)
				tt.Frame()
				b := rootAccess(t, tt, "卡片根")
				want := ui.CursorDefault
				if hoverable {
					want = ui.CursorPointer
				}
				checkRect(t, tt, b, want, what+" 根")
				checkOutside(t, tt, b, what)
			}
		}
	})

	t.Run("option_cross_matrix", func(t *testing.T) {
		sizes := []struct {
			name string
			opt  ant.CardOption
		}{
			{"unspecified", nil},
			{"middle", ant.CardSize(ant.Middle)},
			{"small", ant.CardSize(ant.Small)},
			{"large", ant.CardSize(ant.Large)},
		}
		titles := []struct {
			name  string
			title string
		}{
			{"no_title", ""},
			{"title", "交叉标题"},
		}
		for _, th := range themes {
			for _, hoverable := range []bool{false, true} {
				for _, bordered := range []bool{true, false} {
					for _, sz := range sizes {
						for _, ti := range titles {
							for _, extra := range []bool{false, true} {
								for _, actions := range []bool{false, true} {
									what := fmt.Sprintf("%s hoverable=%v bordered=%v size=%s title=%s extra=%v actions=%v",
										th.name, hoverable, bordered, sz.name, ti.name, extra, actions)
									tt := ui.NewTester(func(c *ui.Context) {
										th.apply(c)
										ui.Column(c).Padding(20).Children(func() {
											opts := []ant.CardOption{}
											if hoverable {
												opts = append(opts, ant.CardHoverable())
											}
											opts = append(opts, ant.CardBordered(bordered))
											if sz.opt != nil {
												opts = append(opts, sz.opt)
											}
											if extra {
												opts = append(opts, ant.CardExtra(func() {
													ant.Button(c, "交叉更多", ant.ButtonText())
												}))
											}
											if actions {
												opts = append(opts, ant.CardActions(func() {
													ui.Text(c, "交叉操作文本")
													ant.Button(c, "交叉操作按钮")
												}))
											}
											card := ant.Card(c, ti.title, func() {
												ant.Paragraph(c, "交叉正文")
											}, opts...)
											card.Label("卡片根")
										})
									}, 720, 560)
									tt.Frame()
									b := rootAccess(t, tt, "卡片根")
									want := ui.CursorDefault
									if hoverable {
										want = ui.CursorPointer
									}
									checkRect(t, tt, b, want, what+" 根")
									checkOutside(t, tt, b, what)
								}
							}
						}
					}
				}
			}
		}
	})
}
