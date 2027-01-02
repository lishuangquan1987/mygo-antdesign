package ant_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXTypographyDisabledCursor：antd 6.7.2 typography/style/index.js:32-35
// 对 .ant-typography-disabled 根设 cursor:not-allowed；typography/Base/index.js
// 369-371 按 disabled 在共用根加类，Paragraph.js:5-14、Text.js:24-29、
// Title.js:18-22 均把属性交给 Base。混入的 mark 包裹与 copy 操作区仍是根
// 的子孙：style/mixins.js:49-64 让 disabled link actions 保持 pointer-events
// auto，style/index.js:52-63 的 copy 操作套 operationUnit（es/style/index.js
// :145-170，:151 pointer）。v1 Paragraph/Title 的 TextDisabled（或
// TextType(TextKindDisabled)，最终 typ 为准）此前整块 default；Round46 在
// typographyBox 的最外层根设 CursorNotAllowed，使纯文本、mark 的 Row、copy
// 的 Row（含文本与操作前间隙）统一 not-allowed，复制按钮自己的 pointer
// 仍覆盖、复制及成功/3 秒复位行为不变。边界：仅 cursor（不改 disabled 色、
// 字体、装饰、布局、几何、user-select、动画/API/token/golden/v2）；v1 无
// editable/expandable/link；Access/a11y 旧状态未改（TextDisabled 的文本仍
// RoleText/Focusable=false/Disabled=false，copy 仍 RoleButton/Focusable=true/
// Disabled=false、名「复制」/成功后「复制成功」）。TextKind 为单值、后设
// 类型覆盖前值，故只有最终 typ 为 disabled 才有 not-allowed。
func TestUIUXTypographyDisabledCursor(t *testing.T) {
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
		// 中心、四角贴边内 0.5px、四边中点贴边内 0.5px 与四角内缩 1px。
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
	buttonBounds := func(t *testing.T, tt *ui.Tester, name string) []ui.Rect {
		t.Helper()
		var out []ui.Rect
		for _, info := range tt.AccessAll() {
			if info.Role != ui.RoleButton || info.Name != name {
				continue
			}
			if info.Disabled || !info.Focusable || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
				t.Fatalf("按钮 %q Disabled=%v Focusable=%v bounds=%+v 无效",
					name, info.Disabled, info.Focusable, info.Bounds)
			}
			out = append(out, info.Bounds)
		}
		return out
	}
	copyButton := func(t *testing.T, tt *ui.Tester, name string) ui.Rect {
		t.Helper()
		buttons := buttonBounds(t, tt, name)
		if len(buttons) != 1 {
			t.Fatalf("按钮 %q 有 %d 个，want 1", name, len(buttons))
		}
		return buttons[0]
	}
	checkCopyGap := func(t *testing.T, tt *ui.Tester, b ui.Rect, want ui.Cursor, what string) {
		t.Helper()
		for _, dx := range []float32{-1, -2, -3, -4} {
			checkPoint(t, tt, b.X+dx, b.Y+b.H/2, want, what)
		}
	}
	// 单行用例为 640 宽窗口 + Column.Padding(20)：Typography 根/Row 横跨
	// x=20..620。x=320 验证文字/按钮以右仍由根命中；x=18/622 是根外 default。
	themes := []struct {
		name  string
		apply func(*ui.Context)
	}{
		{"light_standard", func(c *ui.Context) { ant.Apply(c, ant.Light()) }},
		{"light_compact", func(c *ui.Context) { ant.Apply(c, ant.Light(ant.WithDensity(ant.Compact))) }},
		{"dark_standard", func(c *ui.Context) { ant.Apply(c, ant.Dark()) }},
		{"dark_compact", func(c *ui.Context) { ant.Apply(c, ant.Dark(ant.WithDensity(ant.Compact))) }},
	}
	titleLevels := []ant.TitleLevel{ant.H1, ant.H2, ant.H3, ant.H4, ant.H5}

	t.Run("paragraph_plain_root", func(t *testing.T) {
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Gap(8).Children(func() {
				ant.Paragraph(c, "启用说明")
				ant.Paragraph(c, "禁用说明", ant.TextDisabled())
			})
		}, 640, 480)
		tt.Frame()
		enabled := textAccess(t, tt, "启用说明")
		disabled := textAccess(t, tt, "禁用说明")
		checkRect(t, tt, enabled, ui.CursorDefault, "启用 Paragraph 文本")
		checkRect(t, tt, disabled, ui.CursorNotAllowed, "禁用 Paragraph 根区")
		checkPoint(t, tt, disabled.X-2, disabled.Y+disabled.H/2, ui.CursorDefault, "禁用 Paragraph 左外")
		checkPoint(t, tt, disabled.X+disabled.W+2, disabled.Y+disabled.H/2, ui.CursorDefault, "禁用 Paragraph 右外")
		checkPoint(t, tt, disabled.X+disabled.W/2, enabled.Y+enabled.H+4, ui.CursorDefault, "启用与禁用之间的 Gap")
	})

	t.Run("paragraph_decorated_variants", func(t *testing.T) {
		variants := []struct {
			name string
			opts []ant.TypographyOption
		}{
			{"strong", []ant.TypographyOption{ant.TextStrong()}},
			{"delete", []ant.TypographyOption{ant.TextDelete()}},
			{"underline", []ant.TypographyOption{ant.TextUnderline()}},
			{"italic", []ant.TypographyOption{ant.TextItalic()}},
			{"marked", []ant.TypographyOption{ant.TextMarked()}},
			{"ellipsis1", []ant.TypographyOption{ant.TextEllipsis(1)}},
			{"ellipsis2", []ant.TypographyOption{ant.TextEllipsis(2)}},
			{"strong_marked", []ant.TypographyOption{ant.TextStrong(), ant.TextMarked()}},
			{"allflags_e1", []ant.TypographyOption{ant.TextStrong(), ant.TextDelete(), ant.TextUnderline(),
				ant.TextItalic(), ant.TextMarked(), ant.TextEllipsis(1)}},
			{"allflags_e2", []ant.TypographyOption{ant.TextStrong(), ant.TextDelete(), ant.TextUnderline(),
				ant.TextItalic(), ant.TextMarked(), ant.TextEllipsis(2)}},
		}
		for _, tc := range themes {
			for _, v := range variants {
				tt := ui.NewTester(func(c *ui.Context) {
					tc.apply(c)
					ui.Column(c).Padding(20).Children(func() {
						opts := append([]ant.TypographyOption{ant.TextDisabled()}, v.opts...)
						ant.Paragraph(c, "禁用变体 "+v.name, opts...)
					})
				}, 640, 480)
				tt.Frame()
				b := textAccess(t, tt, "禁用变体 "+v.name)
				checkRect(t, tt, b, ui.CursorNotAllowed, tc.name+" "+v.name+" 禁用文本")
				checkPoint(t, tt, b.X-2, b.Y+b.H/2, ui.CursorDefault, tc.name+" "+v.name+" 左外")
				checkPoint(t, tt, 320, b.Y+b.H/2, ui.CursorNotAllowed, tc.name+" "+v.name+" 根区右侧空余")
				checkPoint(t, tt, 622, b.Y+b.H/2, ui.CursorDefault, tc.name+" "+v.name+" 根区右外")
			}
		}
	})

	t.Run("paragraph_copyable_state", func(t *testing.T) {
		text := "禁用复制"
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.Paragraph(c, text, ant.TextDisabled(), ant.TextCopyable())
			})
		}, 640, 480)
		tt.Frame()
		tb := textAccess(t, tt, text)
		b := copyButton(t, tt, "复制")
		checkRect(t, tt, tb, ui.CursorNotAllowed, "禁用复制文本")
		checkRect(t, tt, b, ui.CursorPointer, "禁用复制的按钮")
		checkCopyGap(t, tt, b, ui.CursorNotAllowed, "禁用复制的按钮左间隙")
		checkPoint(t, tt, tb.X-2, tb.Y+tb.H/2, ui.CursorDefault, "禁用复制行左外")
		checkPoint(t, tt, 320, b.Y+b.H/2, ui.CursorNotAllowed, "禁用复制行右侧空余")
		checkPoint(t, tt, 622, b.Y+b.H/2, ui.CursorDefault, "禁用复制行右外")
		checkPoint(t, tt, tb.X+tb.W/2, tb.Y-2, ui.CursorDefault, "禁用复制行上方")
		checkPoint(t, tt, tb.X+tb.W/2, tb.Y+tb.H+2, ui.CursorDefault, "禁用复制行下方")
		tt.SetClipboard("sentinel")
		tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
		tt.Frame()
		if got := tt.Clipboard(); got != text {
			t.Fatalf("禁用复制 clipboard=%q，want %q", got, text)
		}
		sb := copyButton(t, tt, "复制成功")
		checkRect(t, tt, sb, ui.CursorPointer, "禁用文本的复制成功按钮")
		checkRect(t, tt, tb, ui.CursorNotAllowed, "复制成功后禁用文本")
		checkCopyGap(t, tt, sb, ui.CursorNotAllowed, "复制成功后按钮左间隙")
		tt.Advance(4 * time.Second)
		tt.Frame()
		if got := tt.Clipboard(); got != text {
			t.Fatalf("3 秒复位后 clipboard=%q，want %q", got, text)
		}
		checkRect(t, tt, copyButton(t, tt, "复制"), ui.CursorPointer, "复位后的复制按钮")
		checkRect(t, tt, textAccess(t, tt, text), ui.CursorNotAllowed, "复位后的禁用文本")
	})

	t.Run("copy_content_variants", func(t *testing.T) {
		cases := []struct {
			name    string
			text    string
			copy    string
			want    string
			hasText bool
			extra   []ant.TypographyOption
		}{
			{"custom", "禁用原文", "自定义内容", "自定义内容", true, nil},
			{"empty_source_custom", "", "显式内容", "显式内容", false, nil},
			{"empty_copyable", "", "", "", false, nil},
			{"strong_copy_nonmarked", "禁用强复制", "", "禁用强复制", true, []ant.TypographyOption{ant.TextStrong()}},
		}
		for _, tc := range cases {
			tt := ui.NewTester(func(c *ui.Context) {
				ant.Apply(c, ant.Light())
				ui.Column(c).Padding(20).Children(func() {
					opts := append([]ant.TypographyOption{ant.TextDisabled(), ant.TextCopyable()}, tc.extra...)
					if tc.copy != "" {
						opts = append(opts, ant.TextCopyContent(tc.copy))
					}
					ant.Paragraph(c, tc.text, opts...)
				})
			}, 640, 480)
			tt.Frame()
			b := copyButton(t, tt, "复制")
			checkRect(t, tt, b, ui.CursorPointer, tc.name+" 的复制按钮")
			checkCopyGap(t, tt, b, ui.CursorNotAllowed, tc.name+" 的按钮左间隙")
			checkPoint(t, tt, 18, b.Y+b.H/2, ui.CursorDefault, tc.name+" 行左外")
			checkPoint(t, tt, 320, b.Y+b.H/2, ui.CursorNotAllowed, tc.name+" 行右侧空余")
			checkPoint(t, tt, 622, b.Y+b.H/2, ui.CursorDefault, tc.name+" 行右外")
			if tc.hasText {
				checkRect(t, tt, textAccess(t, tt, tc.text), ui.CursorNotAllowed, tc.name+" 正文")
			}
			tt.SetClipboard("sentinel")
			tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
			tt.Frame()
			if got := tt.Clipboard(); got != tc.want {
				t.Fatalf("%s clipboard=%q，want %q", tc.name, got, tc.want)
			}
			checkRect(t, tt, copyButton(t, tt, "复制成功"), ui.CursorPointer, tc.name+" 复制成功按钮")
		}
	})

	t.Run("empty_paragraph_disabled_root", func(t *testing.T) {
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Gap(8).Children(func() {
				ant.Paragraph(c, "空文本锚点")
				ant.Paragraph(c, "", ant.TextDisabled())
			})
		}, 640, 480)
		tt.Frame()
		anchor := textAccess(t, tt, "空文本锚点")
		checkRect(t, tt, anchor, ui.CursorDefault, "空文本前的启用锚点")
		emptyY := anchor.Y + anchor.H + 8 + anchor.H/2
		checkPoint(t, tt, anchor.X+0.5, emptyY, ui.CursorNotAllowed, "空文本禁用根区左")
		checkPoint(t, tt, anchor.X+anchor.W/2, emptyY, ui.CursorNotAllowed, "空文本禁用根区中")
		checkPoint(t, tt, anchor.X+anchor.W-0.5, emptyY, ui.CursorNotAllowed, "空文本禁用根区右")
		checkPoint(t, tt, anchor.X-2, emptyY, ui.CursorDefault, "空文本禁用根区左外")
		checkPoint(t, tt, anchor.X+anchor.W+2, emptyY, ui.CursorDefault, "空文本禁用根区右外")
		checkPoint(t, tt, anchor.X+anchor.W/2, anchor.Y+anchor.H+4, ui.CursorDefault, "空文本禁用根区上方 Gap")
	})

	t.Run("empty_paragraph_decorated_roots", func(t *testing.T) {
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Gap(8).Children(func() {
				ant.Paragraph(c, "空文本装饰锚点")
				ant.Paragraph(c, "", ant.TextDisabled(), ant.TextStrong(), ant.TextDelete(), ant.TextUnderline(),
					ant.TextItalic(), ant.TextMarked(), ant.TextEllipsis(2))
			})
		}, 640, 480)
		tt.Frame()
		anchor := textAccess(t, tt, "空文本装饰锚点")
		emptyY := anchor.Y + anchor.H + 8 + anchor.H/2
		checkRect(t, tt, anchor, ui.CursorDefault, "空原文装饰锚点")
		checkPoint(t, tt, anchor.X+0.5, emptyY, ui.CursorNotAllowed, "空原文全装饰根区左")
		checkPoint(t, tt, 320, emptyY, ui.CursorNotAllowed, "空原文全装饰根区中")
		checkPoint(t, tt, anchor.X+anchor.W-0.5, emptyY, ui.CursorNotAllowed, "空原文全装饰根区右")
		checkPoint(t, tt, anchor.X-2, emptyY, ui.CursorDefault, "空原文全装饰根区左外")
		checkPoint(t, tt, 622, emptyY, ui.CursorDefault, "空原文全装饰根区右外")
		checkPoint(t, tt, anchor.X+anchor.W/2, anchor.Y+anchor.H+4, ui.CursorDefault, "空原文全装饰上方 Gap")

		copyText := "空标记自定义"
		tct := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.Paragraph(c, "", ant.TextDisabled(), ant.TextStrong(), ant.TextDelete(), ant.TextUnderline(),
					ant.TextItalic(), ant.TextMarked(), ant.TextEllipsis(2), ant.TextCopyable(),
					ant.TextCopyContent(copyText))
			})
		}, 640, 480)
		tct.Frame()
		b := copyButton(t, tct, "复制")
		checkRect(t, tct, b, ui.CursorPointer, "空原文全装饰复制按钮")
		checkCopyGap(t, tct, b, ui.CursorNotAllowed, "空原文全装饰复制按钮左间隙")
		checkPoint(t, tct, 320, b.Y+b.H/2, ui.CursorNotAllowed, "空原文全装饰复制行根区空余")
		checkPoint(t, tct, 18, b.Y+b.H/2, ui.CursorDefault, "空原文全装饰复制行左外")
		checkPoint(t, tct, 622, b.Y+b.H/2, ui.CursorDefault, "空原文全装饰复制行右外")
		tct.SetClipboard("sentinel")
		tct.ClickAt(b.X+b.W/2, b.Y+b.H/2)
		tct.Frame()
		if got := tct.Clipboard(); got != copyText {
			t.Fatalf("空原文全装饰复制 clipboard=%q，want %q", got, copyText)
		}
		checkRect(t, tct, copyButton(t, tct, "复制成功"), ui.CursorPointer, "空原文全装饰复制成功按钮")
	})

	t.Run("empty_title_disabled_root", func(t *testing.T) {
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Gap(8).Children(func() {
				ant.Title(c, "空标题锚点", ant.H4)
				ant.Title(c, "", ant.H4, ant.TextDisabled())
			})
		}, 640, 480)
		tt.Frame()
		anchor := textAccess(t, tt, "空标题锚点")
		emptyY := anchor.Y + anchor.H + 8 + anchor.H/2
		checkRect(t, tt, anchor, ui.CursorDefault, "空标题启用 H4 锚点")
		checkPoint(t, tt, anchor.X+0.5, emptyY, ui.CursorNotAllowed, "空标题禁用根区左")
		checkPoint(t, tt, 320, emptyY, ui.CursorNotAllowed, "空标题禁用根区中")
		checkPoint(t, tt, 619.5, emptyY, ui.CursorNotAllowed, "空标题禁用根区右")
		checkPoint(t, tt, 18, emptyY, ui.CursorDefault, "空标题禁用根区左外")
		checkPoint(t, tt, 622, emptyY, ui.CursorDefault, "空标题禁用根区右外")
		checkPoint(t, tt, 320, anchor.Y+anchor.H+4, ui.CursorDefault, "空标题禁用根区上方 Gap")

		ct := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.Title(c, "", ant.H4, ant.TextDisabled(), ant.TextCopyable())
			})
		}, 640, 480)
		ct.Frame()
		b := copyButton(t, ct, "复制")
		checkRect(t, ct, b, ui.CursorPointer, "空标题复制按钮")
		checkCopyGap(t, ct, b, ui.CursorNotAllowed, "空标题复制按钮左间隙")
		checkPoint(t, ct, 320, b.Y+b.H/2, ui.CursorNotAllowed, "空标题复制根区中")
		checkPoint(t, ct, 619.5, b.Y+b.H/2, ui.CursorNotAllowed, "空标题复制根区右")
		checkPoint(t, ct, 18, b.Y+b.H/2, ui.CursorDefault, "空标题复制根区左外")
		checkPoint(t, ct, 622, b.Y+b.H/2, ui.CursorDefault, "空标题复制根区右外")
		ct.SetClipboard("sentinel")
		ct.ClickAt(b.X+b.W/2, b.Y+b.H/2)
		ct.Frame()
		if got := ct.Clipboard(); got != "" {
			t.Fatalf("空标题复制 clipboard=%q，want empty", got)
		}
		checkRect(t, ct, copyButton(t, ct, "复制成功"), ui.CursorPointer, "空标题复制成功按钮")
	})

	t.Run("title_levels_default_and_disabled", func(t *testing.T) {
		for _, tc := range themes {
			for _, lv := range titleLevels {
				levelTag := fmt.Sprintf("H%d", int(lv))
				tag := tc.name + " " + levelTag
				enabledText, disabledText := "启用标题 "+levelTag, "禁用标题 "+levelTag
				tt := ui.NewTester(func(c *ui.Context) {
					tc.apply(c)
					ui.Column(c).Padding(20).Gap(8).Children(func() {
						ant.Title(c, enabledText, lv)
						ant.Title(c, disabledText, lv, ant.TextDisabled())
					})
				}, 640, 480)
				tt.Frame()
				enabled := textAccess(t, tt, enabledText)
				disabled := textAccess(t, tt, disabledText)
				checkRect(t, tt, enabled, ui.CursorDefault, tag+" 启用标题")
				checkRect(t, tt, disabled, ui.CursorNotAllowed, tag+" 禁用标题")
				checkPoint(t, tt, disabled.X-2, disabled.Y+disabled.H/2, ui.CursorDefault, tag+" 禁用标题左外")
				checkPoint(t, tt, 622, disabled.Y+disabled.H/2, ui.CursorDefault, tag+" 禁用标题右外")
				checkPoint(t, tt, disabled.X+disabled.W/2, enabled.Y+enabled.H+4, ui.CursorDefault, tag+" 启禁标题之间 Gap")
			}
		}
	})

	t.Run("title_copyable_levels", func(t *testing.T) {
		for _, tc := range themes {
			for _, lv := range titleLevels {
				levelTag := fmt.Sprintf("H%d", int(lv))
				tag := tc.name + " " + levelTag
				enabledText, disabledText := "启用复制标题 "+levelTag, "禁用复制标题 "+levelTag
				tt := ui.NewTester(func(c *ui.Context) {
					tc.apply(c)
					ui.Column(c).Padding(20).Gap(8).Children(func() {
						ant.Title(c, enabledText, lv, ant.TextCopyable())
						ant.Title(c, disabledText, lv, ant.TextDisabled(), ant.TextCopyable())
					})
				}, 640, 480)
				tt.Frame()
				checkRect(t, tt, textAccess(t, tt, enabledText), ui.CursorDefault, tag+" 启用复制标题正文")
				checkRect(t, tt, textAccess(t, tt, disabledText), ui.CursorNotAllowed, tag+" 禁用复制标题正文")
				buttons := buttonBounds(t, tt, "复制")
				if len(buttons) != 2 {
					t.Fatalf("%s 找到 %d 个复制按钮，want 2", tag, len(buttons))
				}
				for i, b := range buttons {
					checkRect(t, tt, b, ui.CursorPointer, fmt.Sprintf("%s 第%d个复制按钮", tag, i))
					gapWant, remainderWant := ui.CursorDefault, ui.CursorDefault
					if i == 1 {
						gapWant, remainderWant = ui.CursorNotAllowed, ui.CursorNotAllowed
					}
					checkCopyGap(t, tt, b, gapWant, tag+" 复制按钮左间隙")
					checkPoint(t, tt, 400, b.Y+b.H/2, remainderWant, tag+" 复制行右侧空余")
					checkPoint(t, tt, 18, b.Y+b.H/2, ui.CursorDefault, tag+" 复制行左外")
					checkPoint(t, tt, 622, b.Y+b.H/2, ui.CursorDefault, tag+" 复制行右外")
				}
				wantCopy := []string{enabledText, disabledText}
				for i, b := range buttons {
					tt.SetClipboard("sentinel")
					tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
					tt.Frame()
					if got := tt.Clipboard(); got != wantCopy[i] {
						t.Fatalf("%s 第 %d 个按钮 clipboard=%q，want %q", tag, i, got, wantCopy[i])
					}
				}
				successes := buttonBounds(t, tt, "复制成功")
				if len(successes) != 2 {
					t.Fatalf("%s 找到 %d 个复制成功按钮，want 2", tag, len(successes))
				}
				for i, b := range successes {
					checkRect(t, tt, b, ui.CursorPointer, tag+" 复制成功按钮")
					gapWant := ui.CursorDefault
					if i == 1 {
						gapWant = ui.CursorNotAllowed
					}
					checkCopyGap(t, tt, b, gapWant, tag+" 复制成功按钮左间隙")
				}
			}
		}
	})

	t.Run("title_copyable_disabled", func(t *testing.T) {
		text := "禁用标题复制"
		tt := ui.NewTester(func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ui.Column(c).Padding(20).Children(func() {
				ant.Title(c, text, ant.H3, ant.TextDisabled(), ant.TextStrong(), ant.TextMarked(), ant.TextCopyable())
			})
		}, 640, 480)
		tt.Frame()
		tb := textAccess(t, tt, text)
		b := copyButton(t, tt, "复制")
		checkRect(t, tt, tb, ui.CursorNotAllowed, "禁用装饰标题正文")
		checkRect(t, tt, b, ui.CursorPointer, "禁用装饰标题复制按钮")
		checkCopyGap(t, tt, b, ui.CursorNotAllowed, "禁用装饰标题按钮左间隙")
		checkPoint(t, tt, tb.X-2, tb.Y+tb.H/2, ui.CursorDefault, "禁用装饰标题行左外")
		checkPoint(t, tt, 320, b.Y+b.H/2, ui.CursorNotAllowed, "禁用装饰标题行右侧空余")
		checkPoint(t, tt, 622, b.Y+b.H/2, ui.CursorDefault, "禁用装饰标题行右外")
		tt.SetClipboard("")
		tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
		tt.Frame()
		if got := tt.Clipboard(); got != text {
			t.Fatalf("禁用装饰标题 clipboard=%q，want %q", got, text)
		}
		sb := copyButton(t, tt, "复制成功")
		checkRect(t, tt, sb, ui.CursorPointer, "禁用装饰标题复制成功按钮")
		checkRect(t, tt, tb, ui.CursorNotAllowed, "复制成功后禁用装饰标题正文")
		checkCopyGap(t, tt, sb, ui.CursorNotAllowed, "复制成功后禁用装饰标题按钮左间隙")
	})

	t.Run("title_decorated_variants", func(t *testing.T) {
		variants := []struct {
			name string
			opts []ant.TypographyOption
		}{
			{"strong", []ant.TypographyOption{ant.TextStrong()}},
			{"marked", []ant.TypographyOption{ant.TextMarked()}},
			{"strong_marked", []ant.TypographyOption{ant.TextStrong(), ant.TextMarked()}},
			{"delete", []ant.TypographyOption{ant.TextDelete()}},
			{"underline", []ant.TypographyOption{ant.TextUnderline()}},
			{"italic", []ant.TypographyOption{ant.TextItalic()}},
			{"ellipsis1", []ant.TypographyOption{ant.TextEllipsis(1)}},
			{"ellipsis2", []ant.TypographyOption{ant.TextEllipsis(2)}},
			{"allflags_e1", []ant.TypographyOption{ant.TextStrong(), ant.TextDelete(), ant.TextUnderline(),
				ant.TextItalic(), ant.TextMarked(), ant.TextEllipsis(1)}},
			{"allflags_e2", []ant.TypographyOption{ant.TextStrong(), ant.TextDelete(), ant.TextUnderline(),
				ant.TextItalic(), ant.TextMarked(), ant.TextEllipsis(2)}},
		}
		for _, tc := range themes {
			for _, lv := range titleLevels {
				for _, v := range variants {
					what := fmt.Sprintf("%s H%d %s", tc.name, int(lv), v.name)
					enabledText, disabledText := "启用标题 "+v.name, "禁用标题 "+v.name
					tt := ui.NewTester(func(c *ui.Context) {
						tc.apply(c)
						ui.Column(c).Padding(20).Gap(8).Children(func() {
							ant.Title(c, enabledText, lv, v.opts...)
							opts := append([]ant.TypographyOption{ant.TextDisabled()}, v.opts...)
							ant.Title(c, disabledText, lv, opts...)
						})
					}, 640, 480)
					tt.Frame()
					enabled := textAccess(t, tt, enabledText)
					disabled := textAccess(t, tt, disabledText)
					checkRect(t, tt, enabled, ui.CursorDefault, what+" 启用标题")
					checkRect(t, tt, disabled, ui.CursorNotAllowed, what+" 禁用标题")
					checkPoint(t, tt, 500, enabled.Y+enabled.H/2, ui.CursorDefault, what+" 启用根区右侧")
					checkPoint(t, tt, 500, disabled.Y+disabled.H/2, ui.CursorNotAllowed, what+" 禁用根区右侧")
					checkPoint(t, tt, 622, disabled.Y+disabled.H/2, ui.CursorDefault, what+" 禁用根区右外")
					checkPoint(t, tt, 300, enabled.Y+enabled.H+4, ui.CursorDefault, what+" 启禁之间 Gap")
				}
			}
		}
	})

	t.Run("title_decorated_copy_variants", func(t *testing.T) {
		variants := []struct {
			name string
			opts []ant.TypographyOption
			copy string
		}{
			{"strong_copy", []ant.TypographyOption{ant.TextStrong(), ant.TextCopyable()}, ""},
			{"custom_copy", []ant.TypographyOption{ant.TextCopyable(), ant.TextCopyContent("标题自定义复制")}, "标题自定义复制"},
			{"marked_copy", []ant.TypographyOption{ant.TextMarked(), ant.TextCopyable()}, ""},
			{"strong_marked_copy", []ant.TypographyOption{ant.TextStrong(), ant.TextMarked(), ant.TextCopyable()}, ""},
			{"delete_copy", []ant.TypographyOption{ant.TextDelete(), ant.TextCopyable()}, ""},
			{"underline_copy", []ant.TypographyOption{ant.TextUnderline(), ant.TextCopyable()}, ""},
			{"italic_copy", []ant.TypographyOption{ant.TextItalic(), ant.TextCopyable()}, ""},
			{"ellipsis1_copy", []ant.TypographyOption{ant.TextEllipsis(1), ant.TextCopyable()}, ""},
			{"ellipsis2_copy", []ant.TypographyOption{ant.TextEllipsis(2), ant.TextCopyable()}, ""},
			{"allflags_e1_copy", []ant.TypographyOption{ant.TextStrong(), ant.TextDelete(), ant.TextUnderline(),
				ant.TextItalic(), ant.TextMarked(), ant.TextEllipsis(1), ant.TextCopyable(),
				ant.TextCopyContent("标题自定义复制")}, "标题自定义复制"},
			{"allflags_copy", []ant.TypographyOption{ant.TextStrong(), ant.TextDelete(), ant.TextUnderline(),
				ant.TextItalic(), ant.TextMarked(), ant.TextEllipsis(2), ant.TextCopyable(),
				ant.TextCopyContent("标题自定义复制")}, "标题自定义复制"},
		}
		for _, tc := range themes {
			for _, lv := range titleLevels {
				for _, v := range variants {
					what := fmt.Sprintf("%s H%d %s", tc.name, int(lv), v.name)
					enabledText, disabledText := "启用复制标题 "+v.name, "禁用复制标题 "+v.name
					tt := ui.NewTester(func(c *ui.Context) {
						tc.apply(c)
						ui.Column(c).Padding(20).Gap(8).Children(func() {
							ant.Title(c, enabledText, lv, v.opts...)
							opts := append([]ant.TypographyOption{ant.TextDisabled()}, v.opts...)
							ant.Title(c, disabledText, lv, opts...)
						})
					}, 640, 480)
					tt.Frame()
					checkRect(t, tt, textAccess(t, tt, enabledText), ui.CursorDefault, what+" 启用正文")
					checkRect(t, tt, textAccess(t, tt, disabledText), ui.CursorNotAllowed, what+" 禁用正文")
					buttons := buttonBounds(t, tt, "复制")
					if len(buttons) != 2 {
						t.Fatalf("%s 找到 %d 个复制按钮，want 2", what, len(buttons))
					}
					for i, b := range buttons {
						checkRect(t, tt, b, ui.CursorPointer, what+" 复制按钮")
						gapWant := ui.CursorDefault
						if i == 1 {
							gapWant = ui.CursorNotAllowed
						}
						checkCopyGap(t, tt, b, gapWant, what+" 复制按钮左间隙")
					}
					wantCopy := []string{enabledText, disabledText}
					if v.copy != "" {
						wantCopy = []string{v.copy, v.copy}
					}
					for i, b := range buttons {
						tt.SetClipboard("sentinel")
						tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
						tt.Frame()
						if got := tt.Clipboard(); got != wantCopy[i] {
							t.Fatalf("%s 第 %d 个按钮 clipboard=%q，want %q", what, i, got, wantCopy[i])
						}
					}
					successes := buttonBounds(t, tt, "复制成功")
					if len(successes) != 2 {
						t.Fatalf("%s 找到 %d 个复制成功按钮，want 2", what, len(successes))
					}
					for i, b := range successes {
						checkRect(t, tt, b, ui.CursorPointer, what+" 复制成功按钮")
						gapWant := ui.CursorDefault
						if i == 1 {
							gapWant = ui.CursorNotAllowed
						}
						checkCopyGap(t, tt, b, gapWant, what+" 复制成功按钮左间隙")
					}
				}
			}
		}
	})

	t.Run("type_alias_and_option_order", func(t *testing.T) {
		cases := []struct {
			name string
			opts []ant.TypographyOption
			want ui.Cursor
		}{
			{"alias_disabled", []ant.TypographyOption{ant.TextType(ant.TextKindDisabled)}, ui.CursorNotAllowed},
			{"danger_then_disabled", []ant.TypographyOption{ant.TextDanger(), ant.TextDisabled()}, ui.CursorNotAllowed},
			{"disabled_then_danger", []ant.TypographyOption{ant.TextDisabled(), ant.TextDanger()}, ui.CursorDefault},
			{"disabled_then_secondary", []ant.TypographyOption{ant.TextDisabled(), ant.TextSecondary()}, ui.CursorDefault},
			{"secondary_then_disabled", []ant.TypographyOption{ant.TextSecondary(), ant.TextDisabled()}, ui.CursorNotAllowed},
			{"disabled_then_default", []ant.TypographyOption{ant.TextDisabled(), ant.TextType(ant.TextKindDefault)}, ui.CursorDefault},
			{"success_then_disabled", []ant.TypographyOption{ant.TextSuccess(), ant.TextDisabled()}, ui.CursorNotAllowed},
			{"disabled_then_warning", []ant.TypographyOption{ant.TextDisabled(), ant.TextWarning()}, ui.CursorDefault},
		}
		for _, tc := range cases {
			tt := ui.NewTester(func(c *ui.Context) {
				ant.Apply(c, ant.Light())
				ui.Column(c).Padding(20).Children(func() {
					ant.Paragraph(c, "类型顺序 "+tc.name, tc.opts...)
				})
			}, 640, 480)
			tt.Frame()
			checkRect(t, tt, textAccess(t, tt, "类型顺序 "+tc.name), tc.want, tc.name)
		}
	})

	t.Run("theme_density_matrix", func(t *testing.T) {
		for _, tc := range themes {
			t.Run(tc.name, func(t *testing.T) {
				tt := ui.NewTester(func(c *ui.Context) {
					tc.apply(c)
					ui.Column(c).Padding(20).Gap(8).Children(func() {
						ant.Paragraph(c, "启用正文")
						ant.Paragraph(c, "禁用正文", ant.TextDisabled())
						ant.Paragraph(c, "禁用标记", ant.TextDisabled(), ant.TextStrong(), ant.TextMarked())
						ant.Paragraph(c, "禁用复制", ant.TextDisabled(), ant.TextCopyable())
						ant.Title(c, "启用标题", ant.H4)
						ant.Title(c, "启用标题复制", ant.H4, ant.TextCopyable())
						ant.Title(c, "禁用标题", ant.H4, ant.TextDisabled())
						ant.Title(c, "禁用标题复制", ant.H4, ant.TextDisabled(), ant.TextCopyable())
					})
				}, 640, 480)
				tt.Frame()
				checkRect(t, tt, textAccess(t, tt, "启用正文"), ui.CursorDefault, tc.name+" 启用正文")
				checkRect(t, tt, textAccess(t, tt, "启用标题"), ui.CursorDefault, tc.name+" 启用标题")
				checkRect(t, tt, textAccess(t, tt, "启用标题复制"), ui.CursorDefault, tc.name+" 启用标题复制正文")
				for _, text := range []string{"禁用正文", "禁用标记", "禁用复制", "禁用标题", "禁用标题复制"} {
					checkRect(t, tt, textAccess(t, tt, text), ui.CursorNotAllowed, tc.name+" "+text)
				}
				buttons := buttonBounds(t, tt, "复制")
				if len(buttons) != 3 {
					t.Fatalf("%s 找到 %d 个复制按钮，want 3", tc.name, len(buttons))
				}
				for i, b := range buttons {
					checkRect(t, tt, b, ui.CursorPointer, fmt.Sprintf("%s 第%d个复制按钮", tc.name, i))
					gapWant := ui.CursorNotAllowed
					if i == 1 {
						gapWant = ui.CursorDefault
					}
					checkCopyGap(t, tt, b, gapWant, tc.name+" 复制按钮左间隙")
				}
				wantCopy := []string{"禁用复制", "启用标题复制", "禁用标题复制"}
				for i, b := range buttons {
					tt.SetClipboard("sentinel")
					tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
					tt.Frame()
					if got := tt.Clipboard(); got != wantCopy[i] {
						t.Fatalf("%s 第 %d 个按钮 clipboard=%q，want %q", tc.name, i, got, wantCopy[i])
					}
				}
				successes := buttonBounds(t, tt, "复制成功")
				if len(successes) != 3 {
					t.Fatalf("%s 找到 %d 个复制成功按钮，want 3", tc.name, len(successes))
				}
				for i, b := range successes {
					checkRect(t, tt, b, ui.CursorPointer, tc.name+" 复制成功按钮")
					gapWant := ui.CursorNotAllowed
					if i == 1 {
						gapWant = ui.CursorDefault
					}
					checkCopyGap(t, tt, b, gapWant, tc.name+" 复制成功按钮左间隙")
				}
			})
		}
	})
}
