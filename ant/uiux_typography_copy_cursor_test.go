package ant_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXTypographyCopyCursor：antd 6.7.2 typography/style/index.js:52-63
// 给 .ant-typography-copy（以及 expand/edit）统一套 operationUnit(token)，
// es/style/index.js:145-170 的 :151 设 cursor:pointer；Base/CopyBtn.js:35-45
// 是原生 button，Base/index.js:310-325 的 renderCopy 仅看 enableCopy，
// 不因 Typography disabled 隐藏（disabled 文本仍可复制）。v1
// ant/typography.go 的 withCopyAction 自绘 ui.ButtonBase（改前复制及复制
// 成功态中心/四角 cursor 全 default(0)）；本轮只在该按钮加
// Cursor(ui.CursorPointer)。不改复制/成功/3秒复位行为、文本颜色/字号/
// 省略/标记/布局或几何/动画/API/token/golden/v2。边界：v1 没有 antd
// Typography 的 editable/expandable（省略展开）操作，故这类 expand/edit
// pointer 未覆盖；TextDisabled 的文本元素 cursor 已在 Round46 对齐
// typography/style/index.js:32-35 的 .ant-typography-disabled not-allowed，
// 复制按钮仍 pointer。既有 Access/a11y 未改：
// copy 按钮 RoleButton/Focusable=true/Disabled=false，朗读名「复制」，
// 成功后「复制成功」；文本为 RoleText/Focusable=false，无 disabled 状态。
func TestUIUXTypographyCopyCursor(t *testing.T) {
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
	copyButton := func(t *testing.T, tt *ui.Tester, name string) ui.Rect {
		t.Helper()
		info, ok := tt.Access(name)
		if !ok {
			t.Fatalf("找不到复制按钮 Access %q", name)
		}
		if info.Role != ui.RoleButton || info.Name != name {
			t.Fatalf("%q Role=%v Name=%q，want RoleButton/同名", name, info.Role, info.Name)
		}
		if info.Disabled || !info.Focusable {
			t.Fatalf("%q Disabled=%v Focusable=%v，want false/true", name, info.Disabled, info.Focusable)
		}
		if info.Bounds.W <= 0 || info.Bounds.H <= 0 {
			t.Fatalf("%q bounds=%+v 不可见", name, info.Bounds)
		}
		return info.Bounds
	}
	textAccess := func(t *testing.T, tt *ui.Tester, name string) ui.Rect {
		t.Helper()
		info, ok := tt.Access(name)
		if !ok {
			t.Fatalf("找不到文本 Access %q", name)
		}
		if info.Role != ui.RoleText || info.Focusable || info.Disabled {
			t.Fatalf("%q Role=%v Focusable=%v Disabled=%v，want RoleText/false/false",
				name, info.Role, info.Focusable, info.Disabled)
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

	t.Run("paragraph_copy_and_success", func(t *testing.T) {
		text := "订单号 202411260001"
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.Paragraph(c, text, ant.TextCopyable())
			})
		}, 640, 480)
		tt.Frame()
		tb := textAccess(t, tt, text)
		checkRect(t, tt, tb, ui.CursorDefault, "段文本本体")
		b := copyButton(t, tt, "复制")
		if b.W != 16 || b.H != 16 {
			t.Fatalf("copy bounds=%+v，want 16×16", b)
		}
		checkRect(t, tt, b, ui.CursorPointer, "复制按钮")
		checkPoint(t, tt, b.X-2, b.Y+b.H/2, ui.CursorDefault, "复制按钮左间隙")
		checkPoint(t, tt, b.X+b.W+2, b.Y+b.H/2, ui.CursorDefault, "复制按钮右外")
		checkPoint(t, tt, b.X+b.W/2, b.Y-2, ui.CursorDefault, "复制按钮上外")
		checkPoint(t, tt, b.X+b.W/2, b.Y+b.H+2, ui.CursorDefault, "复制按钮下外")

		tt.SetClipboard("sentinel")
		tt.Press(b.X+b.W/2, b.Y+b.H/2)
		tt.Frame()
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("按下复制按钮 cursor=%v，want pointer", got)
		}
		tt.CancelPress()
		tt.Frame()
		if got := tt.Clipboard(); got != "sentinel" {
			t.Fatalf("CancelPress 后 clipboard=%q，want sentinel", got)
		}
		if _, ok := tt.Access("复制"); !ok {
			t.Fatal("CancelPress 后复制按钮不应变复制成功")
		}
		if got := tt.Cursor(); got != ui.CursorPointer {
			t.Fatalf("CancelPress 后仍悬停 cursor=%v，want pointer", got)
		}

		tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
		tt.Frame()
		if got := tt.Clipboard(); got != text {
			t.Fatalf("点击复制后 clipboard=%q，want %q", got, text)
		}
		if _, ok := tt.Access("复制"); ok {
			t.Fatal("复制成功态仍找到「复制」")
		}
		sb := copyButton(t, tt, "复制成功")
		checkRect(t, tt, sb, ui.CursorPointer, "复制成功按钮")
		checkPoint(t, tt, sb.X-2, sb.Y+sb.H/2, ui.CursorDefault, "复制成功按钮左间隙")

		// 3 秒成功态到期后复位为「复制」，复制按钮仍 pointer。
		tt.Advance(4 * time.Second)
		tt.Frame()
		if _, ok := tt.Access("复制成功"); ok {
			t.Fatal("复制成功态 4s 后应复位")
		}
		rb := copyButton(t, tt, "复制")
		checkRect(t, tt, rb, ui.CursorPointer, "复位后的复制按钮")
	})

	t.Run("custom_copy_content", func(t *testing.T) {
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.Paragraph(c, "订单号", ant.TextCopyable(), ant.TextCopyContent("202411260001"))
			})
		}, 640, 480)
		tt.Frame()
		checkRect(t, tt, textAccess(t, tt, "订单号"), ui.CursorDefault, "自定义复制内容的文本")
		b := copyButton(t, tt, "复制")
		checkRect(t, tt, b, ui.CursorPointer, "自定义复制内容按钮")
		tt.SetClipboard("")
		tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
		tt.Frame()
		if got := tt.Clipboard(); got != "202411260001" {
			t.Fatalf("自定义复制内容 clipboard=%q，want 202411260001", got)
		}
		checkRect(t, tt, copyButton(t, tt, "复制成功"), ui.CursorPointer, "自定义复制成功按钮")
	})

	t.Run("empty_copyable_text", func(t *testing.T) {
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.Paragraph(c, "", ant.TextCopyable())
			})
		}, 640, 480)
		tt.Frame()
		b := copyButton(t, tt, "复制")
		checkRect(t, tt, b, ui.CursorPointer, "空文本的复制按钮")
		checkPoint(t, tt, b.X-2, b.Y+b.H/2, ui.CursorDefault, "空文本复制按钮左间隙")
		tt.SetClipboard("sentinel")
		tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
		tt.Frame()
		if got := tt.Clipboard(); got != "" {
			t.Fatalf("空文本复制 clipboard=%q，want empty", got)
		}
		checkRect(t, tt, copyButton(t, tt, "复制成功"), ui.CursorPointer, "空文本复制成功按钮")
	})

	t.Run("empty_source_custom_copy_content", func(t *testing.T) {
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.Paragraph(c, "", ant.TextCopyable(), ant.TextCopyContent("显式内容"))
			})
		}, 640, 480)
		tt.Frame()
		b := copyButton(t, tt, "复制")
		checkRect(t, tt, b, ui.CursorPointer, "空文本+自定义内容的复制按钮")
		tt.SetClipboard("sentinel")
		tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
		tt.Frame()
		if got := tt.Clipboard(); got != "显式内容" {
			t.Fatalf("空文本+自定义内容 clipboard=%q，want 显式内容", got)
		}
		checkRect(t, tt, copyButton(t, tt, "复制成功"), ui.CursorPointer, "空文本+自定义内容的复制成功")
	})

	t.Run("title_copy", func(t *testing.T) {
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.Title(c, "发布说明", ant.H4, ant.TextCopyable())
			})
		}, 640, 480)
		tt.Frame()
		checkRect(t, tt, textAccess(t, tt, "发布说明"), ui.CursorDefault, "H4 标题文本")
		b := copyButton(t, tt, "复制")
		checkRect(t, tt, b, ui.CursorPointer, "Title 复制按钮")
		checkPoint(t, tt, b.X-2, b.Y+b.H/2, ui.CursorDefault, "Title 复制按钮左侧")
		tt.SetClipboard("")
		tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
		tt.Frame()
		if got := tt.Clipboard(); got != "发布说明" {
			t.Fatalf("Title 复制 clipboard=%q，want 发布说明", got)
		}
		checkRect(t, tt, copyButton(t, tt, "复制成功"), ui.CursorPointer, "Title 复制成功")
	})

	t.Run("disabled_text_still_copyable", func(t *testing.T) {
		text := "禁用文字仍可复制"
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.Paragraph(c, text, ant.TextDisabled(), ant.TextCopyable())
			})
		}, 640, 480)
		tt.Frame()
		tb := textAccess(t, tt, text)
		// Round46：TextDisabled 根区 not-allowed；copy 按钮仍 pointer。
		checkRect(t, tt, tb, ui.CursorNotAllowed, "TextDisabled 文本本体")
		b := copyButton(t, tt, "复制")
		checkRect(t, tt, b, ui.CursorPointer, "TextDisabled 的复制按钮")
		checkPoint(t, tt, b.X-2, b.Y+b.H/2, ui.CursorNotAllowed, "TextDisabled 复制按钮左间隙")
		tt.SetClipboard("")
		tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
		tt.Frame()
		if got := tt.Clipboard(); got != text {
			t.Fatalf("TextDisabled 复制 clipboard=%q，want %q", got, text)
		}
		checkRect(t, tt, copyButton(t, tt, "复制成功"), ui.CursorPointer, "TextDisabled 复制成功")
	})

	t.Run("typography_option_variants", func(t *testing.T) {
		type variant struct {
			name string
			opts []ant.TypographyOption
			copy string
		}
		makeAll := func(name string, typ ant.TypographyOption, ellipsis int) variant {
			opts := []ant.TypographyOption{}
			if typ != nil {
				opts = append(opts, typ)
			}
			opts = append(opts, ant.TextStrong(), ant.TextDelete(), ant.TextUnderline(),
				ant.TextItalic(), ant.TextMarked(), ant.TextEllipsis(ellipsis),
				ant.TextCopyContent("组合复制内容"))
			return variant{name: name, opts: opts, copy: "组合复制内容"}
		}
		makeStrongMarked := func(name string, typ ant.TypographyOption) variant {
			opts := []ant.TypographyOption{}
			if typ != nil {
				opts = append(opts, typ)
			}
			opts = append(opts, ant.TextStrong(), ant.TextMarked())
			return variant{name: name, opts: opts}
		}
		variants := []variant{
			{"secondary", []ant.TypographyOption{ant.TextSecondary()}, ""},
			{"success", []ant.TypographyOption{ant.TextSuccess()}, ""},
			{"warning", []ant.TypographyOption{ant.TextWarning()}, ""},
			{"danger", []ant.TypographyOption{ant.TextDanger()}, ""},
			{"strong", []ant.TypographyOption{ant.TextStrong()}, ""},
			{"delete", []ant.TypographyOption{ant.TextDelete()}, ""},
			{"underline", []ant.TypographyOption{ant.TextUnderline()}, ""},
			{"italic", []ant.TypographyOption{ant.TextItalic()}, ""},
			{"marked", []ant.TypographyOption{ant.TextMarked()}, ""},
			{"ellipsis1", []ant.TypographyOption{ant.TextEllipsis(1)}, ""},
			{"ellipsis2", []ant.TypographyOption{ant.TextEllipsis(2)}, ""},
			makeAll("allflags_e1", nil, 1),
			makeAll("allflags_default", nil, 2),
			makeAll("allflags_secondary", ant.TextSecondary(), 2),
			makeAll("allflags_success", ant.TextSuccess(), 2),
			makeAll("allflags_warning", ant.TextWarning(), 2),
			makeAll("allflags_danger", ant.TextDanger(), 2),
			makeAll("allflags_disabled", ant.TextDisabled(), 2),
			makeStrongMarked("strong_marked", nil),
			makeStrongMarked("strong_marked_secondary", ant.TextSecondary()),
			makeStrongMarked("strong_marked_success", ant.TextSuccess()),
			makeStrongMarked("strong_marked_warning", ant.TextWarning()),
			makeStrongMarked("strong_marked_danger", ant.TextDanger()),
			makeStrongMarked("strong_marked_disabled", ant.TextDisabled()),
		}
		for _, tc := range themes {
			for _, v := range variants {
				tt := ui.NewTester(func(c *ui.Context) {
					tc.apply(c)
					ui.Column(c).Padding(20).Children(func() {
						opts := []ant.TypographyOption{ant.TextCopyable()}
						opts = append(opts, v.opts...)
						ant.Paragraph(c, "变体文本 "+v.name, opts...)
					})
				}, 640, 480)
				tt.Frame()
				text := "变体文本 " + v.name
				disabled := v.name == "allflags_disabled" || v.name == "strong_marked_disabled"
				textCursor, gapCursor := ui.CursorDefault, ui.CursorDefault
				if disabled {
					textCursor, gapCursor = ui.CursorNotAllowed, ui.CursorNotAllowed
				}
				checkRect(t, tt, textAccess(t, tt, text), textCursor, tc.name+" "+v.name+" 文本")
				b := copyButton(t, tt, "复制")
				checkRect(t, tt, b, ui.CursorPointer, tc.name+" "+v.name+" 复制按钮")
				checkPoint(t, tt, b.X-2, b.Y+b.H/2, gapCursor, tc.name+" "+v.name+" 复制按钮左间隙")
				want := text
				if v.copy != "" {
					want = v.copy
				}
				tt.SetClipboard("")
				tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
				tt.Frame()
				if got := tt.Clipboard(); got != want {
					t.Fatalf("%s %s 复制 clipboard=%q，want %q", tc.name, v.name, got, want)
				}
				checkRect(t, tt, copyButton(t, tt, "复制成功"), ui.CursorPointer, tc.name+" "+v.name+" 复制成功")
			}
		}
	})

	t.Run("theme_density_matrix", func(t *testing.T) {
		for _, tc := range themes {
			t.Run(tc.name, func(t *testing.T) {
				tt := ui.NewTester(func(c *ui.Context) {
					tc.apply(c)
					ui.Column(c).Padding(20).Gap(8).Children(func() {
						ant.Paragraph(c, "常规复制", ant.TextCopyable())
						ant.Paragraph(c, "禁用复制", ant.TextDisabled(), ant.TextCopyable())
					})
				}, 640, 480)
				tt.Frame()
				checkRect(t, tt, textAccess(t, tt, "常规复制"), ui.CursorDefault, tc.name+" 常规文本")
				checkRect(t, tt, textAccess(t, tt, "禁用复制"), ui.CursorNotAllowed, tc.name+" 禁用文本")
				var buttons []ui.Rect
				for _, a := range tt.AccessAll() {
					if a.Role == ui.RoleButton && a.Name == "复制" {
						buttons = append(buttons, a.Bounds)
					}
				}
				if len(buttons) != 2 {
					t.Fatalf("%s 找到 %d 个复制按钮，want 2", tc.name, len(buttons))
				}
				wantCopy := []string{"常规复制", "禁用复制"}
				for i, b := range buttons {
					checkRect(t, tt, b, ui.CursorPointer, tc.name+" 复制按钮")
					gapCursor := ui.CursorDefault
					if i == 1 {
						gapCursor = ui.CursorNotAllowed
					}
					checkPoint(t, tt, b.X-2, b.Y+b.H/2, gapCursor, tc.name+" 复制按钮左间隙")
					tt.SetClipboard("")
					tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
					tt.Frame()
					if got := tt.Clipboard(); got != wantCopy[i] {
						t.Fatalf("%s 第%d个复制 clipboard=%q，want %q", tc.name, i, got, wantCopy[i])
					}
				}
				sb := copyButton(t, tt, "复制成功")
				checkRect(t, tt, sb, ui.CursorPointer, tc.name+" 复制成功")
			})
		}
	})
}
