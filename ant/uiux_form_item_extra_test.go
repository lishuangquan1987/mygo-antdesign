package ant_test

import (
	"image"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// ---------- helpers (fex prefix; reuse fi*/fx*/fbt*/fbux* from existing tests) ----------

func fexRect(t *testing.T, tt *ui.Tester, text string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(text)
	if !ok {
		t.Fatalf("找不到文本 %q（texts=%v）", text, tt.Texts())
	}
	return r
}

// fexDarkest 返回矩形内最深文本像素的 RGB 和（越小越深）：用于比较 weak 说明文字颜色。
func fexDarkest(tt *ui.Tester, r ui.Rect) int {
	im := tt.Image()
	b := im.Bounds()
	x0, y0 := int(r.X), int(r.Y)
	x1, y1 := int(r.X+r.W+0.999), int(r.Y+r.H+0.999)
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	if y0 < b.Min.Y {
		y0 = b.Min.Y
	}
	if x1 > b.Max.X {
		x1 = b.Max.X
	}
	if y1 > b.Max.Y {
		y1 = b.Max.Y
	}
	best := 1 << 30
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			rr, gg, bb, _ := im.At(x, y).RGBA()
			sum := int(rr>>8) + int(gg>>8) + int(bb>>8)
			if sum < best {
				best = sum
			}
		}
	}
	return best
}

func fexOverlap(a, b ui.Rect) bool {
	return a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H
}

// 未传 extra / FormItemExtra("") / 仅空白 extra：初始、帮助、错误各状态整图逐像素
// 与旧 FormItem 完全一致，Description 与旧无 extra 文本逐字一致。
func TestFormItemExtraDefaultAndEmptyPixelsUnchanged(t *testing.T) {
	build := func(help string, extraOpts ...ant.FormItemOption) (*ui.Tester, *ui.Signal[string]) {
		t.Helper()
		sig := ui.NewSignal("x")
		opts := []ant.FormItemOption{
			ant.FormItemValueBinding(sig.Get, sig.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "字段必填"}),
		}
		if help != "" {
			opts = append(opts, ant.FormItemHelp(help))
		}
		opts = append(opts, extraOpts...)
		tt := fiMount(t, 320, func() {
			ant.FormItem("字段", func() {
				ant.TextInput(sig, ant.Placeholder("字段输入"))
			}, opts...)
		})
		tt.SetLocale("zh-Hans")
		tt.Frame()
		return tt, sig
	}

	t.Run("InitialAndError", func(t *testing.T) {
		legacy, sigLegacy := build("")
		defer legacy.Close()
		empty, sigEmpty := build("", ant.FormItemExtra(""))
		defer empty.Close()
		ws, sigWS := build("", ant.FormItemExtra(" \t\n "))
		defer ws.Close()

		if !fiSamePixels(legacy.Image(), empty.Image()) {
			t.Fatal("FormItemExtra(\"\") 初始画面应与旧 FormItem 逐像素一致")
		}
		if !fiSamePixels(legacy.Image(), ws.Image()) {
			t.Fatal("仅空白 FormItemExtra 初始画面应与旧 FormItem 逐像素一致")
		}
		for name, tt := range map[string]*ui.Tester{"legacy": legacy, "empty": empty, "whitespace": ws} {
			fa := fxField(t, tt, "字段")
			if fa.Invalid || fa.Description != "" {
				t.Fatalf("%s 初始 Access 状态不应改变: Invalid=%v Description=%q", name, fa.Invalid, fa.Description)
			}
			if len(tt.Texts()) != 2 || tt.Texts()[0] != "字段" || tt.Texts()[1] != "x" {
				t.Fatalf("%s 初始可见文本=%v, want [字段 x]（标签 + TextInput 值）", name, tt.Texts())
			}
		}

		// 同一错误状态：三者画面/读屏描述一致。
		sigLegacy.Set("")
		sigEmpty.Set("")
		sigWS.Set("")
		fiSettle(legacy)
		fiSettle(empty)
		fiSettle(ws)
		if !fiSamePixels(legacy.Image(), empty.Image()) || !fiSamePixels(legacy.Image(), ws.Image()) {
			t.Fatal("空/空白 extra 的错误状态画面应与旧 FormItem 逐像素一致")
		}
		for name, tt := range map[string]*ui.Tester{"legacy": legacy, "empty": empty, "whitespace": ws} {
			fa := fxField(t, tt, "字段")
			if !fa.Invalid || fa.Description != "字段必填" || !tt.HasText("字段必填") {
				t.Fatalf("%s 错误状态不应改变: Invalid=%v Description=%q hasErr=%v",
					name, fa.Invalid, fa.Description, tt.HasText("字段必填"))
			}
		}
	})

	t.Run("WithHelpAndError", func(t *testing.T) {
		legacy, sigLegacy := build("帮助说明")
		defer legacy.Close()
		empty, sigEmpty := build("帮助说明", ant.FormItemExtra(""))
		defer empty.Close()
		ws, sigWS := build("帮助说明", ant.FormItemExtra("\t  \n"))
		defer ws.Close()

		if !fiSamePixels(legacy.Image(), empty.Image()) || !fiSamePixels(legacy.Image(), ws.Image()) {
			t.Fatal("带 help 时空/空白 extra 初始画面应与旧 FormItem 逐像素一致")
		}
		for name, tt := range map[string]*ui.Tester{"legacy": legacy, "empty": empty, "whitespace": ws} {
			if fa := fxField(t, tt, "字段"); fa.Description != "帮助说明" || !tt.HasText("帮助说明") {
				t.Fatalf("%s 带 help 初始描述应保持帮助原文: %q", name, fa.Description)
			}
		}

		sigLegacy.Set("")
		sigEmpty.Set("")
		sigWS.Set("")
		fiSettle(legacy)
		fiSettle(empty)
		fiSettle(ws)
		if !fiSamePixels(legacy.Image(), empty.Image()) || !fiSamePixels(legacy.Image(), ws.Image()) {
			t.Fatal("带 help 时空/空白 extra 的错误状态画面应与旧 FormItem 逐像素一致")
		}
		for name, tt := range map[string]*ui.Tester{"legacy": legacy, "empty": empty, "whitespace": ws} {
			fa := fxField(t, tt, "字段")
			if fa.Description != "字段必填" || tt.HasText("帮助说明") || !tt.HasText("字段必填") {
				t.Fatalf("%s 带 help 错误时应仍由错误替代 help: Description=%q texts=%v", name, fa.Description, tt.Texts())
			}
		}
	})
}

// 只 extra（无 help/错误）：常驻可见、弱色/说明字号与 help 一致、不成为控件名、
// 不产生 RoleAlert/读屏播报；help+extra 同显顺序正确。
func TestFormItemExtraOnlyWeakStyleAndA11y(t *testing.T) {
	sigHelp, sigOnly, sigBoth := ui.NewSignal("a"), ui.NewSignal("b"), ui.NewSignal("c")
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(600)).Children(func() {
			ant.Form(func() {
				ant.FormItem("帮助字段", func() {
					ant.TextInput(sigHelp, ant.Placeholder("帮助输入"))
				}, ant.FormItemValueBinding(sigHelp.Get, sigHelp.Set), ant.FormItemHelp("对照帮助"))
				ant.FormItem("说明字段", func() {
					ant.TextInput(sigOnly, ant.Placeholder("说明输入"))
				}, ant.FormItemValueBinding(sigOnly.Get, sigOnly.Set), ant.FormItemExtra("常驻说明"))
				ant.FormItem("两者字段", func() {
					ant.TextInput(sigBoth, ant.Placeholder("两者输入"))
				}, ant.FormItemValueBinding(sigBoth.Get, sigBoth.Set),
					ant.FormItemHelp("顺序帮助"), ant.FormItemExtra("顺序补充"))
			})
		})
	}, 660, 360)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.UseScreenReader()
	tt.Frame()

	helpRect := fexRect(t, tt, "对照帮助")
	extraOnly := fexRect(t, tt, "常驻说明")
	helpBoth := fexRect(t, tt, "顺序帮助")
	extraBoth := fexRect(t, tt, "顺序补充")

	// 只 extra：作为独立说明文本在字段下方常驻；弱色/字号与 help 一致。
	fa := fxField(t, tt, "说明字段")
	if fa.Invalid || fa.Description != "常驻说明" || fa.Name != "说明字段" {
		t.Fatalf("只 extra 字段 Access 不对: Name=%q Description=%q Invalid=%v", fa.Name, fa.Description, fa.Invalid)
	}
	if !tt.HasText("常驻说明") || fxTextCount(tt, "常驻说明") != 1 {
		t.Fatalf("只 extra 应显示一次: count=%d", fxTextCount(tt, "常驻说明"))
	}
	if extraOnly.Y < fa.Bounds.Y+fa.Bounds.H-0.5 {
		t.Fatalf("extra 应在控件下方: extra=%+v field=%+v", extraOnly, fa.Bounds)
	}
	// 与 help 同字号（同高）、同弱色（最深像素和相同/相近，明显浅于主文本 Danger/Text）。
	helpDark := fexDarkest(tt, helpRect)
	bothHelpDark := fexDarkest(tt, helpBoth)
	extraDark := fexDarkest(tt, extraOnly)
	extraBothDark := fexDarkest(tt, extraBoth)
	for name, got := range map[string]int{"onlyExtra": extraDark, "bothExtra": extraBothDark} {
		if got > 650 {
			t.Fatalf("%s 说明文字应为主色弱化文本，不像浅色背景: darkestSum=%d", name, got)
		}
		if fexAbsInt(got-helpDark) > 8 || fexAbsInt(got-bothHelpDark) > 8 {
			t.Fatalf("%s 颜色应与 FormItemHelp 弱色一致: extra=%d help=%d bothHelp=%d", name, got, helpDark, bothHelpDark)
		}
	}
	for name, r := range map[string]ui.Rect{"onlyExtra": extraOnly, "bothExtra": extraBoth, "help": helpRect} {
		if r.H <= 0 || r.H > 30 {
			t.Fatalf("%s 高度异常（应说明字号单行）: %+v", name, r)
		}
	}
	if fexAbsFloat(extraOnly.H-helpRect.H) > 1 || fexAbsFloat(extraOnly.H-extraBoth.H) > 1 {
		t.Fatalf("extra/help 说明字号应一致: onlyExtra.H=%.2f help.H=%.2f bothExtra.H=%.2f",
			extraOnly.H, helpRect.H, extraBoth.H)
	}

	// help+extra 顺序：help 在前、extra 在后，不重叠。
	if !(helpBoth.Y < extraBoth.Y) || helpBoth.Y+helpBoth.H > extraBoth.Y+0.5 {
		t.Fatalf("help 应在 extra 之前且不重叠: help=%+v extra=%+v", helpBoth, extraBoth)
	}
	if fexOverlap(helpBoth, extraBoth) {
		t.Fatalf("help 与 extra 不应重叠: help=%+v extra=%+v", helpBoth, extraBoth)
	}
	if fa3 := fxField(t, tt, "两者字段"); fa3.Description != "顺序帮助\n顺序补充" || fa3.Invalid {
		t.Fatalf("help+extra Description 不对: %q Invalid=%v", fa3.Description, fa3.Invalid)
	}
	// extra 不带 RoleAlert：初始无任何 alert 播报。
	if alerts := tt.Alerts(); len(alerts) != 0 {
		t.Fatalf("只显示 extra/help 不应产生 RoleAlert 播报: %v", alerts)
	}
}

func fexAbsInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func fexAbsFloat(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// help→error→清除→再次失败：extra 始终在，错误/help 顺序正确，不替代 extra。
func TestFormItemExtraHelpAndErrorOrderAndPersistence(t *testing.T) {
	sig := ui.NewSignal("x")
	tt := fiMount(t, 360, func() {
		ant.FormItem("字段", func() {
			ant.TextInput(sig, ant.Placeholder("字段输入"))
		}, ant.FormItemValueBinding(sig.Get, sig.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "字段必填"}),
			ant.FormItemHelp("字段帮助"), ant.FormItemExtra("补充说明"))
	})
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	help := fexRect(t, tt, "字段帮助")
	extra := fexRect(t, tt, "补充说明")
	if !(help.Y < extra.Y) || help.Y+help.H > extra.Y+0.5 || fexOverlap(help, extra) {
		t.Fatalf("初始 help 应在 extra 前且不重叠: help=%+v extra=%+v", help, extra)
	}
	if fa := fxField(t, tt, "字段"); fa.Invalid || fa.Description != "字段帮助\n补充说明" {
		t.Fatalf("初始 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
	}

	// 失败：错误替代 help，但 extra 仍在错误之后。
	sig.Set("")
	fiSettle(tt)
	err := fexRect(t, tt, "字段必填")
	extra = fexRect(t, tt, "补充说明")
	if tt.HasText("字段帮助") {
		t.Fatal("错误出现时旧行为：help 应仍被替代/隐藏")
	}
	if tt.HasText("补充说明") && fxTextCount(tt, "补充说明") != 1 {
		t.Fatalf("错误时 extra 应常驻一次: count=%d", fxTextCount(tt, "补充说明"))
	}
	if !(err.Y < extra.Y) || err.Y+err.H > extra.Y+0.5 || fexOverlap(err, extra) {
		t.Fatalf("错误应在 extra 前且不重叠: err=%+v extra=%+v", err, extra)
	}
	if fa := fxField(t, tt, "字段"); !fa.Invalid || fa.Description != "字段必填\n补充说明" {
		t.Fatalf("错误时 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
	}

	// 修正：错误清除，help 回到 extra 之前，extra 仍在。
	sig.Set("ok")
	fiSettle(tt)
	if tt.HasText("字段必填") {
		t.Fatal("修正后错误应清除")
	}
	help = fexRect(t, tt, "字段帮助")
	extra = fexRect(t, tt, "补充说明")
	if !(help.Y < extra.Y) || help.Y+help.H > extra.Y+0.5 || fexOverlap(help, extra) {
		t.Fatalf("错误清除后 help 应在 extra 前且不重叠: help=%+v extra=%+v", help, extra)
	}
	if fa := fxField(t, tt, "字段"); fa.Invalid || fa.Description != "字段帮助\n补充说明" {
		t.Fatalf("清除后 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
	}

	// 再次失败：extra 仍常驻在错误之后，不出错消失。
	sig.Set("")
	fiSettle(tt)
	err = fexRect(t, tt, "字段必填")
	extra = fexRect(t, tt, "补充说明")
	if tt.HasText("字段帮助") || fxTextCount(tt, "补充说明") != 1 {
		t.Fatalf("再次失败 extra 仍应常驻一次且 help 隐藏: help=%v extraCount=%d",
			tt.HasText("字段帮助"), fxTextCount(tt, "补充说明"))
	}
	if !(err.Y < extra.Y) || err.Y+err.H > extra.Y+0.5 || fexOverlap(err, extra) {
		t.Fatalf("再次失败错误应在 extra 前且不重叠: err=%+v extra=%+v", err, extra)
	}
	if fa := fxField(t, tt, "字段"); !fa.Invalid || fa.Description != "字段必填\n补充说明" {
		t.Fatalf("再次失败 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
	}
}

// Required（默认必填文案）/ Rules / Depends 失败与通过时 extra 都常驻，帮助仍按
// 旧行为错误时隐藏、通过时回来。
func TestFormItemExtraRequiredRulesDepends(t *testing.T) {
	t.Run("Required", func(t *testing.T) {
		sig := ui.NewSignal("")
		tt := fiMount(t, 360, func() {
			ant.FormItem("字段", func() {
				ant.TextInput(sig, ant.Placeholder("字段输入"))
			}, ant.FormItemValueBinding(sig.Get, sig.Set), ant.FormItemRequired(),
				ant.FormItemHelp("必填帮助"), ant.FormItemExtra("必填补充"))
		})
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		if fa := fxField(t, tt, "字段"); fa.Invalid || fa.Description != "必填帮助\n必填补充" {
			t.Fatalf("初始 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
		}
		// 首次值变化为合法：已触碰但无错；help/extra 保持。
		sig.Set("x")
		fiSettle(tt)
		if tt.HasText("此项为必填项") || !tt.HasText("必填帮助") || !tt.HasText("必填补充") {
			t.Fatalf("合法值不应报错且 help/extra 应显示: texts=%v", tt.Texts())
		}
		// 空值失败：默认必填文案替代 help，extra 仍在。
		sig.Set("")
		fiSettle(tt)
		err := fexRect(t, tt, "此项为必填项")
		extra := fexRect(t, tt, "必填补充")
		if tt.HasText("必填帮助") || fxTextCount(tt, "必填补充") != 1 || !(err.Y < extra.Y) {
			t.Fatalf("必填失败时 help 应隐藏、extra 常驻其后: texts=%v", tt.Texts())
		}
		if fa := fxField(t, tt, "字段"); !fa.Invalid || fa.Description != "此项为必填项\n必填补充" {
			t.Fatalf("必填失败 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
		}
		// 通过：错误清除、help 回来、extra 仍在。
		sig.Set("ok")
		fiSettle(tt)
		help := fexRect(t, tt, "必填帮助")
		extra = fexRect(t, tt, "必填补充")
		if tt.HasText("此项为必填项") || !(help.Y < extra.Y) || fxTextCount(tt, "必填补充") != 1 {
			t.Fatalf("通过后 help/extra 顺序或数量不对: texts=%v", tt.Texts())
		}
		if fa := fxField(t, tt, "字段"); fa.Invalid || fa.Description != "必填帮助\n必填补充" {
			t.Fatalf("通过后 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
		}
	})

	t.Run("Rules", func(t *testing.T) {
		sig := ui.NewSignal("ok")
		tt := fiMount(t, 360, func() {
			ant.FormItem("字段", func() {
				ant.TextInput(sig, ant.Placeholder("字段输入"))
			}, ant.FormItemValueBinding(sig.Get, sig.Set),
				ant.FormItemRules(ant.FormRule{
					Check: func(s string) bool { return s != "bad" }, Message: "规则错误",
				}), ant.FormItemHelp("规则帮助"), ant.FormItemExtra("规则补充"))
		})
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		sig.Set("bad")
		fiSettle(tt)
		err := fexRect(t, tt, "规则错误")
		extra := fexRect(t, tt, "规则补充")
		if tt.HasText("规则帮助") || fxTextCount(tt, "规则补充") != 1 || !(err.Y < extra.Y) {
			t.Fatalf("Rules 失败时 help 隐藏 extra 常驻: texts=%v", tt.Texts())
		}
		if fa := fxField(t, tt, "字段"); !fa.Invalid || fa.Description != "规则错误\n规则补充" {
			t.Fatalf("Rules 失败 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
		}
		sig.Set("ok")
		fiSettle(tt)
		help := fexRect(t, tt, "规则帮助")
		extra = fexRect(t, tt, "规则补充")
		if tt.HasText("规则错误") || !(help.Y < extra.Y) || fxTextCount(tt, "规则补充") != 1 {
			t.Fatalf("Rules 通过后 help/extra 不对: texts=%v", tt.Texts())
		}
		if fa := fxField(t, tt, "字段"); fa.Invalid || fa.Description != "规则帮助\n规则补充" {
			t.Fatalf("Rules 通过 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
		}
	})

	t.Run("Depends", func(t *testing.T) {
		pass := ui.NewSignal("secret")
		confirm := ui.NewSignal("secret")
		tt := fiMount(t, 440, func() {
			ant.FormItem("密码", func() {
				ant.TextInput(pass, ant.Placeholder("密码输入"))
			}, ant.FormItemValueBinding(pass.Get, pass.Set))
			ant.FormItem("确认密码", func() {
				ant.TextInput(confirm, ant.Placeholder("确认密码输入"))
			}, ant.FormItemValueBinding(confirm.Get, confirm.Set),
				ant.FormItemDepends(map[string]func() string{"密码": pass.Get},
					func(cur string, deps map[string]string) string {
						if cur != deps["密码"] {
							return "两次密码不一致"
						}
						return ""
					}),
				ant.FormItemHelp("确认帮助"), ant.FormItemExtra("确认补充"))
		})
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		if fa := fxField(t, tt, "确认密码"); fa.Description != "确认帮助\n确认补充" {
			t.Fatalf("Depends 初始描述不对: %q", fa.Description)
		}
		// 确认值变化后失配：错误替代帮助，extra 常驻。
		confirm.Set("other")
		fiSettle(tt)
		err := fexRect(t, tt, "两次密码不一致")
		extra := fexRect(t, tt, "确认补充")
		if tt.HasText("确认帮助") || fxTextCount(tt, "确认补充") != 1 || !(err.Y < extra.Y) {
			t.Fatalf("Depends 失配时 help 隐藏 extra 常驻: texts=%v", tt.Texts())
		}
		if fa := fxField(t, tt, "确认密码"); !fa.Invalid || fa.Description != "两次密码不一致\n确认补充" {
			t.Fatalf("Depends 失配 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
		}
		// 依赖字段改为与当前确认值一致：通过，help 回来、extra 常驻。
		pass.Set("other")
		fiSettle(tt)
		help := fexRect(t, tt, "确认帮助")
		extra = fexRect(t, tt, "确认补充")
		if tt.HasText("两次密码不一致") || !(help.Y < extra.Y) || fxTextCount(tt, "确认补充") != 1 {
			t.Fatalf("Depends 通过后 help/extra 不对: texts=%v", tt.Texts())
		}
		if fa := fxField(t, tt, "确认密码"); fa.Invalid || fa.Description != "确认帮助\n确认补充" {
			t.Fatalf("Depends 通过 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
		}
		// 依赖再变失配：再次失败，extra 仍常驻。
		pass.Set("changed")
		fiSettle(tt)
		err = fexRect(t, tt, "两次密码不一致")
		extra = fexRect(t, tt, "确认补充")
		if tt.HasText("确认帮助") || !(err.Y < extra.Y) || fxTextCount(tt, "确认补充") != 1 {
			t.Fatalf("Depends 再次失败时 help 隐藏 extra 常驻: texts=%v", tt.Texts())
		}
		// 依赖恢复一致：extra 仍在。
		pass.Set("other")
		fiSettle(tt)
		help = fexRect(t, tt, "确认帮助")
		extra = fexRect(t, tt, "确认补充")
		if !(help.Y < extra.Y) || fxTextCount(tt, "确认补充") != 1 {
			t.Fatalf("Depends 再次通过后 extra 应常驻: texts=%v", tt.Texts())
		}
	})
}

// 静态 FormItemErrorText 优先级最高：错误显示时 help 隐藏，但 extra 仍在静态错误
// 之后；静态错误不计入快照、不拦截 Submit，Reset 不清静态错误但 extra 仍常驻。
func TestFormItemExtraStaticErrorTextPriority(t *testing.T) {
	inst := ant.NewFormInstance()
	sig := ui.NewSignal("x")
	var finish, finishFailed int
	tt := fiMount(t, 460, func() {
		ant.FormItem("静态", func() {
			ant.TextInput(sig, ant.Placeholder("静态输入"))
		}, ant.FormItemValueBinding(sig.Get, sig.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "规则必填"}),
			ant.FormItemErrorText("静态错误"), ant.FormItemHelp("静态帮助"), ant.FormItemExtra("静态补充"))
		ant.FormItem("纯静态", func() {},
			ant.FormItemErrorText("纯静态错误"), ant.FormItemHelp("纯静态帮助"), ant.FormItemExtra("纯静态补充"))
	}, ant.FormController(inst),
		ant.FormOnFinish(func() { finish++ }),
		ant.FormOnFinishFailed(func() { finishFailed++ }))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// 初始：静态错误可见、help 隐藏、extra 在静态错误之后。
	err := fexRect(t, tt, "静态错误")
	extra := fexRect(t, tt, "静态补充")
	pureErr := fexRect(t, tt, "纯静态错误")
	pureExtra := fexRect(t, tt, "纯静态补充")
	if tt.HasText("静态帮助") || tt.HasText("纯静态帮助") || !(err.Y < extra.Y) || !(pureErr.Y < pureExtra.Y) {
		t.Fatalf("静态错误初始顺序不对: texts=%v", tt.Texts())
	}
	if fa := fxField(t, tt, "静态"); !fa.Invalid || fa.Description != "静态错误\n静态补充" {
		t.Fatalf("静态错误初始 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
	}

	// 规则也失败：显示仍由静态错误压住 help，extra 常驻；GetFieldError 只有规则错误。
	sig.Set("")
	fiSettle(tt)
	if got := inst.ValidateField("静态"); got != "规则必填" {
		t.Fatalf("ValidateField(静态)=%q, want 规则必填", got)
	}
	fiSettle(tt)
	err = fexRect(t, tt, "静态错误")
	extra = fexRect(t, tt, "静态补充")
	if tt.HasText("规则必填") || tt.HasText("静态帮助") || fxTextCount(tt, "静态补充") != 1 || !(err.Y < extra.Y) {
		t.Fatalf("规则失败时静态仍应最高且 extra 常驻: texts=%v", tt.Texts())
	}
	if fa := fxField(t, tt, "静态"); !fa.Invalid || fa.Description != "静态错误\n静态补充" {
		t.Fatalf("规则失败时静态 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
	}
	if got := inst.GetFieldError("静态"); got != "规则必填" {
		t.Fatalf("GetFieldError(静态)=%q, want 规则必填（不含 extra）", got)
	}
	if got := inst.GetFieldsError(); got["静态"] != "规则必填" || got["纯静态"] != "" {
		t.Fatalf("GetFieldsError=%v", got)
	}

	// ResetFields：清快照/静音，但静态错误与 extra 都保留，help 仍被静态错误压住。
	inst.ResetFields()
	fiSettle(tt)
	err = fexRect(t, tt, "静态错误")
	extra = fexRect(t, tt, "静态补充")
	if inst.GetFieldError("静态") != "" || tt.HasText("静态帮助") || fxTextCount(tt, "静态补充") != 1 || !(err.Y < extra.Y) {
		t.Fatalf("Reset 后静态错误/extra 应保留: err=%q texts=%v", inst.GetFieldError("静态"), tt.Texts())
	}
	if fa := fxField(t, tt, "静态"); !fa.Invalid || fa.Description != "静态错误\n静态补充" {
		t.Fatalf("Reset 后静态 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
	}

	// 规则通过 + Submit 成功：静态错误不拦截提交，extra 仍常驻。
	sig.Set("ok")
	fiSettle(tt)
	inst.Submit()
	if finish != 1 || finishFailed != 0 {
		t.Fatalf("静态错误不应拦截 Submit: finish=%d failed=%d", finish, finishFailed)
	}
	err = fexRect(t, tt, "静态错误")
	extra = fexRect(t, tt, "静态补充")
	pureErr = fexRect(t, tt, "纯静态错误")
	pureExtra = fexRect(t, tt, "纯静态补充")
	if !(err.Y < extra.Y) || !(pureErr.Y < pureExtra.Y) || fxTextCount(tt, "静态补充") != 1 || fxTextCount(tt, "纯静态补充") != 1 {
		t.Fatalf("Submit 后静态错误/extra 应仍常驻: texts=%v", tt.Texts())
	}
}

// 读屏 Description 合并矩阵：旧无 extra 文本逐字不变；顺序 error → 仅无错误时的
// help → extra；空段不加分隔符；AriaLabel 优先；extra 不作为可访问名/RoleAlert。
func TestFormItemExtraDescriptionMatrix(t *testing.T) {
	build := func(opts ...ant.FormItemOption) (*ui.Tester, *ui.Signal[string]) {
		t.Helper()
		sig := ui.NewSignal("x")
		all := []ant.FormItemOption{ant.FormItemValueBinding(sig.Get, sig.Set)}
		all = append(all, opts...)
		tt := fiMount(t, 340, func() {
			ant.FormItem("字段", func() {
				ant.TextInput(sig, ant.Placeholder("字段输入"))
			}, all...)
		})
		tt.SetLocale("zh-Hans")
		tt.Frame()
		return tt, sig
	}

	cases := []struct {
		name string
		opts []ant.FormItemOption
		want string
	}{
		{"NeitherLegacyEmpty", nil, ""},
		{"HelpOnly", []ant.FormItemOption{ant.FormItemHelp("帮助说明")}, "帮助说明"},
		{"ExtraOnly", []ant.FormItemOption{ant.FormItemExtra("补充说明")}, "补充说明"},
		{"HelpAndExtra", []ant.FormItemOption{ant.FormItemHelp("帮助说明"), ant.FormItemExtra("补充说明")}, "帮助说明\n补充说明"},
		{"StaticErrorAndExtra", []ant.FormItemOption{ant.FormItemErrorText("静态错误"), ant.FormItemExtra("补充说明")}, "静态错误\n补充说明"},
		{"StaticErrorHelpAndExtra", []ant.FormItemOption{ant.FormItemErrorText("静态错误"), ant.FormItemHelp("帮助说明"), ant.FormItemExtra("补充说明")}, "静态错误\n补充说明"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tt, _ := build(tc.opts...)
			defer tt.Close()
			fa := fxField(t, tt, "字段")
			if fa.Description != tc.want {
				t.Fatalf("Description=%q, want %q", fa.Description, tc.want)
			}
			if fa.Name != "字段" {
				t.Fatalf("extra/help 不应成为控件名: Name=%q", fa.Name)
			}
			if tc.want != "" && strings.Count(fa.Description, "补充说明") > 1 {
				t.Fatalf("Description 中 extra 不应重复播报: %q", fa.Description)
			}
		})
	}

	t.Run("RuleErrorThenHelpThenExtra", func(t *testing.T) {
		tt, sig := build(ant.FormItemRequired(), ant.FormItemHelp("帮助说明"), ant.FormItemExtra("补充说明"))
		defer tt.Close()
		if fa := fxField(t, tt, "字段"); fa.Description != "帮助说明\n补充说明" {
			t.Fatalf("初始 Description=%q", fa.Description)
		}
		sig.Set("")
		fiSettle(tt)
		fa := fxField(t, tt, "字段")
		if !fa.Invalid || fa.Description != "此项为必填项\n补充说明" {
			t.Fatalf("错误时 Description=%q Invalid=%v", fa.Description, fa.Invalid)
		}
		sig.Set("ok")
		fiSettle(tt)
		fa = fxField(t, tt, "字段")
		if fa.Invalid || fa.Description != "帮助说明\n补充说明" {
			t.Fatalf("修正后 Description=%q Invalid=%v", fa.Description, fa.Invalid)
		}
	})

	t.Run("AriaLabelExtraOnly", func(t *testing.T) {
		sig := ui.NewSignal("x")
		tt := fiMount(t, 320, func() {
			ant.FormItem("字段", func() {
				ant.TextInput(sig, ant.Placeholder("字段输入"), ant.AriaLabel("自定义名称"))
			}, ant.FormItemValueBinding(sig.Get, sig.Set), ant.FormItemExtra("补充说明"))
		})
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		fa := fxField(t, tt, "自定义名称")
		if fa.Name != "自定义名称" || fa.Description != "补充说明" {
			t.Fatalf("AriaLabel + extra Access 不对: Name=%q Description=%q", fa.Name, fa.Description)
		}
	})

	t.Run("ExtraNotRoleAlertNoDuplicate", func(t *testing.T) {
		sig := ui.NewSignal("x")
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(560)).Children(func() {
				ant.Form(func() {
					ant.FormItem("字段", func() {
						ant.TextInput(sig, ant.Placeholder("字段输入"))
					}, ant.FormItemValueBinding(sig.Get, sig.Set), ant.FormItemRequired(),
						ant.FormItemHelp("帮助说明"), ant.FormItemExtra("补充说明"))
				})
			})
		}, 620, 340)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.UseScreenReader()
		tt.Frame()
		if alerts := tt.Alerts(); len(alerts) != 0 {
			t.Fatalf("初始无错误不应有 alert: %v", alerts)
		}
		sig.Set("")
		fiSettle(tt)
		alerts := tt.Alerts()
		joined := strings.Join(alerts, "|")
		if !strings.Contains(joined, "此项为必填项") {
			t.Fatalf("错误仍应作为 RoleAlert 播报: %v", alerts)
		}
		if strings.Contains(joined, "补充说明") {
			t.Fatalf("extra 不应作为 RoleAlert 播报/重复播报: %v", alerts)
		}
		if fxTextCount(tt, "补充说明") != 1 || fxTextCount(tt, "此项为必填项") != 1 {
			t.Fatalf("错误/extra 应各显示一次: err=%d extra=%d", fxTextCount(tt, "此项为必填项"), fxTextCount(tt, "补充说明"))
		}
	})
}

// FormItemExtra 重复调用后调用者生效（含空串清除/nil 忽略）；清除为空后与旧
// FormItem（含 help/错误）画面逐像素一致。
func TestFormItemExtraOptionLastWinsAndClearing(t *testing.T) {
	t.Run("LastWinsIgnoresNil", func(t *testing.T) {
		var nilOpt ant.FormItemOption
		sig := ui.NewSignal("x")
		tt := fiMount(t, 340, func() {
			ant.FormItem("字段", func() {
				ant.TextInput(sig, ant.Placeholder("字段输入"))
			}, ant.FormItemValueBinding(sig.Get, sig.Set),
				ant.FormItemHelp("帮助说明"),
				ant.FormItemExtra("第一版补充"), nilOpt, ant.FormItemExtra("第二版补充"), nilOpt)
		})
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if tt.HasText("第一版补充") || fxTextCount(tt, "第二版补充") != 1 {
			t.Fatalf("后调用 extra 应最后者生效且 nil 忽略: texts=%v", tt.Texts())
		}
		help := fexRect(t, tt, "帮助说明")
		extra := fexRect(t, tt, "第二版补充")
		if !(help.Y < extra.Y) || fexOverlap(help, extra) {
			t.Fatalf("最终 extra 应在 help 之后: help=%+v extra=%+v", help, extra)
		}
		if fa := fxField(t, tt, "字段"); fa.Description != "帮助说明\n第二版补充" {
			t.Fatalf("Description=%q", fa.Description)
		}
	})

	t.Run("EmptyOrWhitespaceClearsToLegacyPixels", func(t *testing.T) {
		build := func(extraOpts ...ant.FormItemOption) (*ui.Tester, *ui.Signal[string]) {
			t.Helper()
			sig := ui.NewSignal("x")
			opts := []ant.FormItemOption{
				ant.FormItemValueBinding(sig.Get, sig.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "字段必填"}),
				ant.FormItemHelp("帮助说明"),
			}
			opts = append(opts, extraOpts...)
			tt := fiMount(t, 340, func() {
				ant.FormItem("字段", func() {
					ant.TextInput(sig, ant.Placeholder("字段输入"))
				}, opts...)
			})
			tt.SetLocale("zh-Hans")
			tt.Frame()
			return tt, sig
		}
		legacy, sigLegacy := build()
		defer legacy.Close()
		clearedEmpty, sigEmpty := build(ant.FormItemExtra("第一版补充"), ant.FormItemExtra(""))
		defer clearedEmpty.Close()
		clearedWS, sigWS := build(ant.FormItemExtra("第一版补充"), ant.FormItemExtra("  \t\n "))
		defer clearedWS.Close()

		if !fiSamePixels(legacy.Image(), clearedEmpty.Image()) || !fiSamePixels(legacy.Image(), clearedWS.Image()) {
			t.Fatal("extra 先设后清空/清空白时，初始画面应与无 extra 的旧 FormItem 逐像素一致")
		}
		for name, tt := range map[string]*ui.Tester{"legacy": legacy, "clearedEmpty": clearedEmpty, "clearedWS": clearedWS} {
			fa := fxField(t, tt, "字段")
			if fa.Description != "帮助说明" || !tt.HasText("帮助说明") || tt.HasText("第一版补充") {
				t.Fatalf("%s 清空后描述/文本不对: Description=%q texts=%v", name, fa.Description, tt.Texts())
			}
		}
		sigLegacy.Set("")
		sigEmpty.Set("")
		sigWS.Set("")
		fiSettle(legacy)
		fiSettle(clearedEmpty)
		fiSettle(clearedWS)
		if !fiSamePixels(legacy.Image(), clearedEmpty.Image()) || !fiSamePixels(legacy.Image(), clearedWS.Image()) {
			t.Fatal("清空 extra 后错误状态画面应与旧 FormItem 逐像素一致")
		}
		for name, tt := range map[string]*ui.Tester{"legacy": legacy, "clearedEmpty": clearedEmpty, "clearedWS": clearedWS} {
			fa := fxField(t, tt, "字段")
			if fa.Description != "字段必填" || tt.HasText("第一版补充") || tt.HasText("帮助说明") {
				t.Fatalf("%s 清空后错误状态不对: Description=%q texts=%v", name, fa.Description, tt.Texts())
			}
		}
	})
}

// 本项 onBlur + 控制器：SetFieldValue(s)/GetFieldValue(s) 只读写、ResetFields 清
// 错静音，但 extra 在初始/写值/失焦错误/再次失焦清除/Reset 后始终在正确位置。
func TestFormItemExtraSetGetResetOnBlur(t *testing.T) {
	inst := ant.NewFormInstance()
	sig := ui.NewSignal("x")
	tt := fiMount(t, 380, func() {
		ant.FormItem("字段", func() {
			ant.TextInput(sig, ant.Placeholder("字段输入"))
		}, ant.FormItemValueBinding(sig.Get, sig.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "字段必填"}),
			ant.FormItemHelp("帮助说明"), ant.FormItemExtra("常驻补充"),
			ant.FormItemValidateTriggerOnBlur())
	}, ant.FormController(inst))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	if fa := fxField(t, tt, "字段"); fa.Description != "帮助说明\n常驻补充" || inst.GetFieldValue("字段") != "x" {
		t.Fatalf("初始 Access/GetFieldValue 不对: Description=%q val=%q", fa.Description, inst.GetFieldValue("字段"))
	}

	// SetFieldValue 只写不触发校验；extra/help 仍在，Description 不变。
	if !inst.SetFieldValue("字段", "") {
		t.Fatal("SetFieldValue 应返回 true")
	}
	fiSettle(tt)
	help := fexRect(t, tt, "帮助说明")
	extra := fexRect(t, tt, "常驻补充")
	if inst.GetFieldValue("字段") != "" || tt.HasText("字段必填") || fexOverlap(help, extra) || !(help.Y < extra.Y) {
		t.Fatalf("SetFieldValue 后不应触发校验且 help/extra 保持: val=%q texts=%v", inst.GetFieldValue("字段"), tt.Texts())
	}
	if got := inst.GetFieldsValue(); got["字段"] != "" || len(got) != 1 {
		t.Fatalf("GetFieldsValue=%v", got)
	}

	// 失焦：错误替代 help，extra 在错误之后；快照不含 extra。
	fbtClickField(t, tt, "字段")
	fbtClickBlank(tt, 380)
	fiSettle(tt)
	err := fexRect(t, tt, "字段必填")
	extra = fexRect(t, tt, "常驻补充")
	if tt.HasText("帮助说明") || !(err.Y < extra.Y) || fxTextCount(tt, "常驻补充") != 1 {
		t.Fatalf("失焦错误后 extra 应常驻错误之后: texts=%v", tt.Texts())
	}
	if fa := fxField(t, tt, "字段"); !fa.Invalid || fa.Description != "字段必填\n常驻补充" {
		t.Fatalf("失焦错误 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
	}
	if got := inst.GetFieldError("字段"); got != "字段必填" {
		t.Fatalf("GetFieldError=%q（不应含 extra）", got)
	}

	// SetFieldValue 写合法值：onBlur 不清错/不改快照，extra 仍常驻；Get 读到新值。
	if !inst.SetFieldValue("字段", "ok") {
		t.Fatal("SetFieldValue(ok) 应返回 true")
	}
	fiSettle(tt)
	if !tt.HasText("字段必填") || inst.GetFieldError("字段") != "字段必填" {
		t.Fatalf("SetFieldValue 不应清旧失焦错误: texts=%v err=%q", tt.Texts(), inst.GetFieldError("字段"))
	}
	if inst.GetFieldValue("字段") != "ok" || inst.GetFieldsValue()["字段"] != "ok" {
		t.Fatalf("GetFieldValue(s)=%q/%v", inst.GetFieldValue("字段"), inst.GetFieldsValue())
	}
	if tt.HasText("帮助说明") || fxTextCount(tt, "常驻补充") != 1 {
		t.Fatalf("失焦错误未清除前 help 应仍隐藏、extra 常驻: texts=%v", tt.Texts())
	}

	// 再次失焦：合法值清错，help 回来在 extra 前。
	fbtClickField(t, tt, "字段")
	fbtClickBlank(tt, 380)
	fiSettle(tt)
	help = fexRect(t, tt, "帮助说明")
	extra = fexRect(t, tt, "常驻补充")
	if tt.HasText("字段必填") || inst.GetFieldError("字段") != "" || !(help.Y < extra.Y) || fxTextCount(tt, "常驻补充") != 1 {
		t.Fatalf("合法值再失焦应清错并恢复 help+extra: texts=%v err=%q", tt.Texts(), inst.GetFieldError("字段"))
	}

	// 写非法值但未失焦，ResetFields 后：错误清除、help 回来、extra 仍在；不改应用值。
	inst.SetFieldValue("字段", "")
	fiSettle(tt)
	inst.ResetFields()
	fiSettle(tt)
	help = fexRect(t, tt, "帮助说明")
	extra = fexRect(t, tt, "常驻补充")
	if tt.HasText("字段必填") || inst.GetFieldError("字段") != "" || sig.Peek() != "" {
		t.Fatalf("Reset 后应清错且不改应用值: texts=%v err=%q sig=%q", tt.Texts(), inst.GetFieldError("字段"), sig.Peek())
	}
	if !(help.Y < extra.Y) || fxTextCount(tt, "常驻补充") != 1 {
		t.Fatalf("Reset 后 help 应在 extra 前且 extra 常驻: help=%+v extra=%+v", help, extra)
	}
	if fa := fxField(t, tt, "字段"); fa.Invalid || fa.Description != "帮助说明\n常驻补充" {
		t.Fatalf("Reset 后 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
	}
}

// Form onBlur 下逐项 trigger 混合：onChange 项与继承 onBlur 项的 extra 都按各自
// 实时/失焦状态显示在错误之后，互不影响。
func TestFormItemExtraOnBlurAndOnChangeMixed(t *testing.T) {
	inst := ant.NewFormInstance()
	liveSig, blurSig := ui.NewSignal("x"), ui.NewSignal("y")
	tt := fiMount(t, 460, func() {
		ant.FormItem("实时", func() {
			ant.TextInput(liveSig, ant.Placeholder("实时输入"))
		}, ant.FormItemValueBinding(liveSig.Get, liveSig.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "实时必填"}),
			ant.FormItemHelp("实时帮助"), ant.FormItemExtra("实时补充"),
			ant.FormItemValidateTriggerOnChange())
		ant.FormItem("失焦", func() {
			ant.TextInput(blurSig, ant.Placeholder("失焦输入"))
		}, ant.FormItemValueBinding(blurSig.Get, blurSig.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "失焦必填"}),
			ant.FormItemHelp("失焦帮助"), ant.FormItemExtra("失焦补充"))
	}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	helpLive := fexRect(t, tt, "实时帮助")
	extraLive := fexRect(t, tt, "实时补充")
	helpBlur := fexRect(t, tt, "失焦帮助")
	extraBlur := fexRect(t, tt, "失焦补充")
	if !(helpLive.Y < extraLive.Y) || !(helpBlur.Y < extraBlur.Y) {
		t.Fatal("初始两项 help 都应在 extra 前")
	}
	if fa := fxField(t, tt, "实时"); fa.Description != "实时帮助\n实时补充" {
		t.Fatalf("实时初始 Description=%q", fa.Description)
	}
	if fa := fxField(t, tt, "失焦"); fa.Description != "失焦帮助\n失焦补充" {
		t.Fatalf("失焦初始 Description=%q", fa.Description)
	}

	// 实时项值变空：即时失败，实时错误替代实时 help，实时 extra 仍在；失焦项不动。
	liveSig.Set("")
	fiSettle(tt)
	errLive := fexRect(t, tt, "实时必填")
	extraLive = fexRect(t, tt, "实时补充")
	if tt.HasText("实时帮助") || !(errLive.Y < extraLive.Y) || fxTextCount(tt, "实时补充") != 1 {
		t.Fatalf("实时失败时实时 help 隐藏 extra 常驻: texts=%v", tt.Texts())
	}
	if fa := fxField(t, tt, "实时"); !fa.Invalid || fa.Description != "实时必填\n实时补充" {
		t.Fatalf("实时失败 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
	}
	if !tt.HasText("失焦帮助") || !tt.HasText("失焦补充") || tt.HasText("失焦必填") {
		t.Fatalf("失焦项不应随实时项失败: texts=%v", tt.Texts())
	}

	// 失焦项值变空：不即时失败，help/extra 保持；失焦后才失败，extra 仍在错误后。
	blurSig.Set("")
	fiSettle(tt)
	if tt.HasText("失焦必填") || !tt.HasText("失焦帮助") || !tt.HasText("失焦补充") {
		t.Fatalf("失焦项值变不应即时失败且 help/extra 保持: texts=%v", tt.Texts())
	}
	fbtClickField(t, tt, "失焦")
	fbtClickBlank(tt, 460)
	fiSettle(tt)
	errBlur := fexRect(t, tt, "失焦必填")
	extraBlur = fexRect(t, tt, "失焦补充")
	if tt.HasText("失焦帮助") || !(errBlur.Y < extraBlur.Y) || fxTextCount(tt, "失焦补充") != 1 {
		t.Fatalf("失焦失败时失焦 help 隐藏 extra 常驻: texts=%v", tt.Texts())
	}
	if fa := fxField(t, tt, "失焦"); !fa.Invalid || fa.Description != "失焦必填\n失焦补充" {
		t.Fatalf("失焦失败 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
	}

	// 实时项改合法：即时恢复 help+extra；失焦项错误/extra 不受影响。
	liveSig.Set("ok")
	fiSettle(tt)
	helpLive = fexRect(t, tt, "实时帮助")
	extraLive = fexRect(t, tt, "实时补充")
	if tt.HasText("实时必填") || !(helpLive.Y < extraLive.Y) || fxTextCount(tt, "实时补充") != 1 {
		t.Fatalf("实时项改合法后 help/extra 不对: texts=%v", tt.Texts())
	}
	if !tt.HasText("失焦必填") || fxTextCount(tt, "失焦补充") != 1 {
		t.Fatalf("实时项恢复不应影响失焦项: texts=%v", tt.Texts())
	}
}

// 没有 FormController 的 onBlur：失焦/再次失焦更新错误，extra 始终在错误之后且
// 读屏 Description 合并正确（无快照 API 不参与）。
func TestFormItemExtraOnBlurWithoutController(t *testing.T) {
	sig := ui.NewSignal("")
	tt := fiMount(t, 360, func() {
		ant.FormItem("字段", func() {
			ant.TextInput(sig, ant.Placeholder("字段输入"))
		}, ant.FormItemValueBinding(sig.Get, sig.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "失焦必填"}),
			ant.FormItemHelp("失焦帮助"), ant.FormItemExtra("失焦补充"),
			ant.FormItemValidateTriggerOnBlur())
	}, ant.FormValidateTriggerOnBlur())
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	help := fexRect(t, tt, "失焦帮助")
	extra := fexRect(t, tt, "失焦补充")
	if !(help.Y < extra.Y) || fexOverlap(help, extra) {
		t.Fatalf("初始 help/extra 顺序不对: help=%+v extra=%+v", help, extra)
	}
	if fa := fxField(t, tt, "字段"); fa.Invalid || fa.Description != "失焦帮助\n失焦补充" {
		t.Fatalf("初始 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
	}

	// 聚焦改合法值：onBlur 不即时出错，help/extra 保持。
	fbtClickField(t, tt, "字段")
	tt.Type("x")
	fiSettle(tt)
	if !tt.HasText("失焦帮助") || !tt.HasText("失焦补充") || tt.HasText("失焦必填") {
		t.Fatalf("聚焦改合法值不应影响 help/extra: texts=%v", tt.Texts())
	}
	// 清空失焦：错误替代 help，extra 仍在错误后。
	fbtReplaceField(t, tt, "字段", "")
	fiSettle(tt)
	if tt.HasText("失焦必填") || !tt.HasText("失焦帮助") {
		t.Fatalf("聚焦中清空不应即时校验: texts=%v", tt.Texts())
	}
	fbtClickBlank(tt, 360)
	fiSettle(tt)
	err := fexRect(t, tt, "失焦必填")
	extra = fexRect(t, tt, "失焦补充")
	if tt.HasText("失焦帮助") || !(err.Y < extra.Y) || fxTextCount(tt, "失焦补充") != 1 {
		t.Fatalf("无控制器失焦失败 extra 应常驻错误后: texts=%v", tt.Texts())
	}
	if fa := fxField(t, tt, "字段"); !fa.Invalid || fa.Description != "失焦必填\n失焦补充" {
		t.Fatalf("无控制器失焦失败 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
	}

	// 改合法值：旧失焦错误保留，extra 仍常驻；再失焦清除，help 回来。
	fbtReplaceField(t, tt, "字段", "ok")
	fiSettle(tt)
	if !tt.HasText("失焦必填") || fxTextCount(tt, "失焦补充") != 1 {
		t.Fatalf("无控制器旧失焦错误/extra 应保持: texts=%v", tt.Texts())
	}
	fbtClickBlank(tt, 360)
	fiSettle(tt)
	help = fexRect(t, tt, "失焦帮助")
	extra = fexRect(t, tt, "失焦补充")
	if tt.HasText("失焦必填") || !(help.Y < extra.Y) || fxTextCount(tt, "失焦补充") != 1 {
		t.Fatalf("无控制器再次失焦应清错并恢复 help+extra: texts=%v", tt.Texts())
	}
	if fa := fxField(t, tt, "字段"); fa.Invalid || fa.Description != "失焦帮助\n失焦补充" {
		t.Fatalf("无控制器清除后 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
	}
}

// Dynamic 重建 FormItem：extra 按重建时 Options 更新/清除，失焦/错误快照保留，
// 错误/help 顺序与 Description 随之刷新；整 Form 重建后状态重置但 extra 常驻。
func TestFormItemExtraDynamicRebuild(t *testing.T) {
	t.Run("DynamicExtraUpdatesAndRemoves", func(t *testing.T) {
		inst := ant.NewFormInstance()
		stage := ui.NewSignal(0)
		sig := ui.NewSignal("x")
		tt := fiMount(t, 440, func() {
			ui.Dynamic(func() {
				opts := []ant.FormItemOption{
					ant.FormItemValueBinding(sig.Get, sig.Set),
					ant.FormItemRules(ant.FormRule{Required: true, Message: "动态必填"}),
					ant.FormItemHelp("动态帮助"),
				}
				switch stage.Get() {
				case 0:
					opts = append(opts, ant.FormItemExtra("动态补充一"))
				case 1:
					opts = append(opts, ant.FormItemExtra("动态补充二"))
				default:
					opts = append(opts, ant.FormItemExtra(""))
				}
				ant.FormItem("动态", func() {
					ant.TextInput(sig, ant.Placeholder("动态输入"))
				}, opts...)
			})
		}, ant.FormController(inst))
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		help := fexRect(t, tt, "动态帮助")
		extra := fexRect(t, tt, "动态补充一")
		if !(help.Y < extra.Y) || fexOverlap(help, extra) || fxTextCount(tt, "动态补充一") != 1 {
			t.Fatalf("Dynamic stage0 help/extra 不对: texts=%v", tt.Texts())
		}
		if fa := fxField(t, tt, "动态"); fa.Description != "动态帮助\n动态补充一" {
			t.Fatalf("stage0 Description=%q", fa.Description)
		}

		// 触发错误后 Dynamic 重建为第二版 extra：错误/快照保留，extra 换成新版并仍在错误后。
		sig.Set("")
		fiSettle(tt)
		err := fexRect(t, tt, "动态必填")
		extra = fexRect(t, tt, "动态补充一")
		if got := inst.ValidateField("动态"); got != "动态必填" {
			t.Fatalf("ValidateField(动态)=%q", got)
		}
		fiSettle(tt)
		if tt.HasText("动态帮助") || !(err.Y < extra.Y) || inst.GetFieldError("动态") != "动态必填" {
			t.Fatalf("stage0 错误/extra 不对: texts=%v err=%q", tt.Texts(), inst.GetFieldError("动态"))
		}
		stage.Set(1)
		tt.Frame()
		fiSettle(tt)
		err = fexRect(t, tt, "动态必填")
		extra = fexRect(t, tt, "动态补充二")
		if tt.HasText("动态帮助") || tt.HasText("动态补充一") || !(err.Y < extra.Y) ||
			fxTextCount(tt, "动态补充二") != 1 || inst.GetFieldError("动态") != "动态必填" {
			t.Fatalf("Dynamic stage1 更新 extra 后不对: texts=%v err=%q", tt.Texts(), inst.GetFieldError("动态"))
		}
		if fa := fxField(t, tt, "动态"); !fa.Invalid || fa.Description != "动态必填\n动态补充二" {
			t.Fatalf("stage1 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
		}

		// 重建为无 extra：extra 节点/描述都移除，错误仍保留；修正后 help 回来。
		stage.Set(2)
		tt.Frame()
		fiSettle(tt)
		if tt.HasText("动态补充一") || tt.HasText("动态补充二") || !tt.HasText("动态必填") {
			t.Fatalf("移除 extra 后不应残留或影响错误: texts=%v", tt.Texts())
		}
		if fa := fxField(t, tt, "动态"); fa.Description != "动态必填" || inst.GetFieldError("动态") != "动态必填" {
			t.Fatalf("无 extra 时 Description/错误快照不对: Description=%q err=%q", fa.Description, inst.GetFieldError("动态"))
		}
		sig.Set("ok")
		fiSettle(tt)
		if fa := fxField(t, tt, "动态"); fa.Invalid || fa.Description != "动态帮助" || !tt.HasText("动态帮助") {
			t.Fatalf("Dynamic 修正后无 extra 的 help 恢复不对: Description=%q texts=%v", fa.Description, tt.Texts())
		}
	})

	t.Run("WholeFormRebuildKeepsExtra", func(t *testing.T) {
		inst := ant.NewFormInstance()
		stage := ui.NewSignal(0)
		sig := ui.NewSignal("x")
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(600)).Children(func() {
				ui.Dynamic(func() {
					if stage.Get() == 0 {
						ant.Form(func() {
							ant.FormItem("重建", func() {
								ant.TextInput(sig, ant.Placeholder("重建输入"))
							}, ant.FormItemValueBinding(sig.Get, sig.Set),
								ant.FormItemRules(ant.FormRule{Required: true, Message: "重建必填"}),
								ant.FormItemHelp("重建帮助"), ant.FormItemExtra("重建补充"))
						}, ant.FormController(inst))
						return
					}
					ant.Form(func() {
						ant.FormItem("重建", func() {
							ant.TextInput(sig, ant.Placeholder("重建输入"))
						}, ant.FormItemValueBinding(sig.Get, sig.Set),
							ant.FormItemRules(ant.FormRule{Required: true, Message: "重建必填"}),
							ant.FormItemHelp("重建帮助"), ant.FormItemExtra("重建补充"))
					}, ant.FormController(inst))
				})
			})
		}, 660, 420)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		// stage0 失败：错误 + extra；整 Form 重建后错误快照归零，help+extra 回来。
		sig.Set("")
		fiSettle(tt)
		err := fexRect(t, tt, "重建必填")
		extra := fexRect(t, tt, "重建补充")
		if tt.HasText("重建帮助") || !(err.Y < extra.Y) || !tt.HasText("重建补充") {
			t.Fatalf("整 Form 重建前错误/extra 不对: texts=%v", tt.Texts())
		}
		stage.Set(1)
		tt.Frame()
		fiSettle(tt)
		if tt.HasText("重建必填") || inst.GetFieldError("重建") != "" {
			t.Fatalf("整 Form 重建后旧错误应归零: texts=%v err=%q", tt.Texts(), inst.GetFieldError("重建"))
		}
		help := fexRect(t, tt, "重建帮助")
		extra = fexRect(t, tt, "重建补充")
		if !(help.Y < extra.Y) || fxTextCount(tt, "重建补充") != 1 {
			t.Fatalf("整 Form 重建后 help+extra 应常驻: help=%+v extra=%+v", help, extra)
		}
		if fa := fxField(t, tt, "重建"); fa.Description != "重建帮助\n重建补充" || fa.Invalid {
			t.Fatalf("整 Form 重建后 initial Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
		}
		// 重建后的新字段再次失败：extra 仍然在错误之后。
		sig.Set("y")
		fiSettle(tt)
		sig.Set("")
		fiSettle(tt)
		err = fexRect(t, tt, "重建必填")
		extra = fexRect(t, tt, "重建补充")
		if tt.HasText("重建帮助") || !(err.Y < extra.Y) || fxTextCount(tt, "重建补充") != 1 {
			t.Fatalf("整 Form 重建后再次失败 extra 应常驻: texts=%v", tt.Texts())
		}
	})
}

// 局部主题重建（Dynamic inside Form 内 ant.Sub(Light/Dark/Compact)）：FormItem 重建
// 后 extra 仍常驻、error/help 顺序与 Description 正确，弱色跟随新主题，旧错误快照
// 不丢失；清除后 help 回来。
func TestFormItemExtraThemeRebuild(t *testing.T) {
	inst := ant.NewFormInstance()
	stage := ui.NewSignal(0)
	sig := ui.NewSignal("x")
	tt := fiMount(t, 440, func() {
		ui.Dynamic(func() {
			var tok *ant.AntToken
			switch stage.Get() {
			case 1:
				tok = ant.Dark()
			case 2:
				tok = ant.Light(ant.WithDensity(ant.Compact))
			default:
				tok = ant.Light()
			}
			ant.Sub(tok).Children(func() {
				ant.FormItem("主题", func() {
					ant.TextInput(sig, ant.Placeholder("主题输入"))
				}, ant.FormItemValueBinding(sig.Get, sig.Set),
					ant.FormItemRules(ant.FormRule{Required: true, Message: "主题必填"}),
					ant.FormItemHelp("主题帮助"), ant.FormItemExtra("主题补充"))
			})
		})
	}, ant.FormController(inst))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	help := fexRect(t, tt, "主题帮助")
	extra := fexRect(t, tt, "主题补充")
	if !(help.Y < extra.Y) || fexOverlap(help, extra) {
		t.Fatalf("亮色初始 help/extra 顺序不对: help=%+v extra=%+v", help, extra)
	}
	lightDark := fexDarkest(tt, extra)
	if fa := fxField(t, tt, "主题"); fa.Description != "主题帮助\n主题补充" {
		t.Fatalf("亮色初始 Description=%q", fa.Description)
	}

	// 触发错误，然后主题重建为 Dark：FormItem 重建但错误快照保留，extra 仍常驻于错误后，
	// 弱色随主题变化（不再与亮色相同）。
	sig.Set("")
	fiSettle(tt)
	stage.Set(1)
	tt.Frame()
	fiSettle(tt)
	err := fexRect(t, tt, "主题必填")
	extra = fexRect(t, tt, "主题补充")
	darkDark := fexDarkest(tt, extra)
	if tt.HasText("主题帮助") || !(err.Y < extra.Y) || fexOverlap(err, extra) || fxTextCount(tt, "主题补充") != 1 {
		t.Fatalf("Dark 重建后错误/extra 常驻顺序不对: texts=%v", tt.Texts())
	}
	if darkDark == lightDark {
		t.Fatalf("Dark 主题重建后 extra 弱色应跟随主题变化: light=%d dark=%d", lightDark, darkDark)
	}
	if fa := fxField(t, tt, "主题"); !fa.Invalid || fa.Description != "主题必填\n主题补充" {
		t.Fatalf("Dark 重建后 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
	}

	// 再重建为亮色紧凑：错误仍保留，extra 仍在错误后且弱色回到亮色。
	stage.Set(2)
	tt.Frame()
	fiSettle(tt)
	err = fexRect(t, tt, "主题必填")
	extra = fexRect(t, tt, "主题补充")
	if !(err.Y < extra.Y) || fexOverlap(err, extra) || fxTextCount(tt, "主题补充") != 1 {
		t.Fatalf("Compact 主题重建后错误/extra 顺序不对: texts=%v", tt.Texts())
	}
	if got := fexDarkest(tt, extra); got != lightDark {
		t.Fatalf("Compact 亮色主题 extra 弱色应回到亮色: got=%d want=%d", got, lightDark)
	}
	if fa := fxField(t, tt, "主题"); !fa.Invalid || fa.Description != "主题必填\n主题补充" {
		t.Fatalf("Compact 重建后 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
	}

	// 修正：错误清除，help 回来在 extra 之前，extra 仍常驻。
	sig.Set("ok")
	fiSettle(tt)
	help = fexRect(t, tt, "主题帮助")
	extra = fexRect(t, tt, "主题补充")
	if tt.HasText("主题必填") || !(help.Y < extra.Y) || fexOverlap(help, extra) || fxTextCount(tt, "主题补充") != 1 {
		t.Fatalf("主题重建后修正应恢复 help+extra: texts=%v", tt.Texts())
	}
	if fa := fxField(t, tt, "主题"); fa.Invalid || fa.Description != "主题帮助\n主题补充" {
		t.Fatalf("主题重建后修正 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
	}
}

// 纵向 / 水平 / 行内布局：extra 均在控件与 help/error 之后、随布局所在列对齐，
// 不重叠、不越界；错误替代 help 但 extra 仍在；清除后 help 回到 extra 前。
func TestFormItemExtraLayouts(t *testing.T) {
	cases := []struct {
		name   string
		layout ant.FormLayoutKind
		height float32
	}{
		{"Vertical", ant.FormLayoutVertical, 360},
		{"Horizontal", ant.FormLayoutHorizontal, 360},
		{"Inline", ant.FormLayoutInline, 360},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inst := ant.NewFormInstance()
			sig := ui.NewSignal("x")
			opts := []ant.FormOption{ant.FormController(inst), ant.FormLayout(tc.layout)}
			tt := fiMount(t, tc.height, func() {
				ant.FormItem("字段", func() {
					ant.TextInput(sig, ant.Placeholder("字段输入"))
				}, ant.FormItemValueBinding(sig.Get, sig.Set),
					ant.FormItemRules(ant.FormRule{Required: true, Message: "字段必填"}),
					ant.FormItemHelp("布局帮助"), ant.FormItemExtra("布局补充"))
			}, opts...)
			defer tt.Close()
			tt.SetLocale("zh-Hans")
			tt.Frame()

			field := fxField(t, tt, "字段")
			label := fexRect(t, tt, "字段")
			help := fexRect(t, tt, "布局帮助")
			extra := fexRect(t, tt, "布局补充")
			if !(help.Y < extra.Y) || help.Y+help.H > extra.Y+0.5 || fexOverlap(help, extra) {
				t.Fatalf("%s 初始 help 应在 extra 前且不重叠: help=%+v extra=%+v", tc.name, help, extra)
			}
			if fexOverlap(extra, field.Bounds) || fexOverlap(extra, label) {
				t.Fatalf("%s extra 不应与控件/标签重叠: extra=%+v field=%+v label=%+v", tc.name, extra, field.Bounds, label)
			}
			if extra.Y < field.Bounds.Y+field.Bounds.H-0.5 {
				t.Fatalf("%s extra 应在控件下方: extra=%+v field=%+v", tc.name, extra, field.Bounds)
			}
			if extra.X < 0 || extra.X+extra.W > 660.5 || extra.Y+extra.H > tc.height+0.5 {
				t.Fatalf("%s extra 越出窗口: extra=%+v window=(660,%.0f)", tc.name, extra, tc.height)
			}
			if tc.layout != ant.FormLayoutVertical && !(extra.X > label.X+label.W) {
				t.Fatalf("%s extra 应在标签右侧的控件列内: extra=%+v label=%+v", tc.name, extra, label)
			}
			if fa := fxField(t, tt, "字段"); fa.Description != "布局帮助\n布局补充" || fa.Invalid {
				t.Fatalf("%s 初始 Access 不对: Description=%q Invalid=%v", tc.name, fa.Description, fa.Invalid)
			}

			// 失败：错误替代 help，extra 仍在错误后、不重叠。
			sig.Set("")
			fiSettle(tt)
			err := fexRect(t, tt, "字段必填")
			extra = fexRect(t, tt, "布局补充")
			field = fxField(t, tt, "字段")
			if tt.HasText("布局帮助") || !(err.Y < extra.Y) || err.Y+err.H > extra.Y+0.5 || fexOverlap(err, extra) {
				t.Fatalf("%s 失败时错误/extra 顺序不对: err=%+v extra=%+v texts=%v", tc.name, err, extra, tt.Texts())
			}
			if fexOverlap(extra, field.Bounds) || extra.X < 0 || extra.X+extra.W > 660.5 {
				t.Fatalf("%s 失败时 extra 与控件重叠/越界: extra=%+v field=%+v", tc.name, extra, field.Bounds)
			}
			if fa := fxField(t, tt, "字段"); !fa.Invalid || fa.Description != "字段必填\n布局补充" {
				t.Fatalf("%s 失败 Access 不对: Description=%q Invalid=%v", tc.name, fa.Description, fa.Invalid)
			}

			// 修正：help 回到 extra 前，extra 仍常驻。
			sig.Set("ok")
			fiSettle(tt)
			help = fexRect(t, tt, "布局帮助")
			extra = fexRect(t, tt, "布局补充")
			if tt.HasText("字段必填") || !(help.Y < extra.Y) || help.Y+help.H > extra.Y+0.5 || fexOverlap(help, extra) {
				t.Fatalf("%s 修正后 help/extra 顺序不对: help=%+v extra=%+v", tc.name, help, extra)
			}
			if fa := fxField(t, tt, "字段"); fa.Invalid || fa.Description != "布局帮助\n布局补充" {
				t.Fatalf("%s 修正后 Access 不对: Description=%q Invalid=%v", tc.name, fa.Description, fa.Invalid)
			}
		})
	}
}

// 窄窗（340px）下长 extra 在所有布局中换行：不溢出窗口、不覆盖控件/帮助/错误/
// 下方内容，extra 高度随换行增长且始终排在 help/error 之后。
func TestFormItemExtraNarrowWrapNoOverlap(t *testing.T) {
	longExtra := "这是一段很长很长的常驻说明文字用于验证在窄窗口中能够正确换行并且不会溢出或遮住其它字段和下方内容"
	cases := []struct {
		name   string
		layout ant.FormLayoutKind
	}{
		{"VerticalNarrow", ant.FormLayoutVertical},
		{"HorizontalNarrow", ant.FormLayoutHorizontal},
		{"InlineNarrow", ant.FormLayoutInline},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inst := ant.NewFormInstance()
			shortSig, longSig := ui.NewSignal("a"), ui.NewSignal("x")
			tt := ui.NewTester(func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Padding(16), s.Width(s.Fill)).Children(func() {
					ant.Form(func() {
						ant.FormItem("短字段", func() {
							ant.TextInput(shortSig, ant.Placeholder("短字段输入"))
						}, ant.FormItemValueBinding(shortSig.Get, shortSig.Set), ant.FormItemExtra("短说明"))
						ant.FormItem("长字段", func() {
							ant.TextInput(longSig, ant.Placeholder("长字段输入"))
						}, ant.FormItemValueBinding(longSig.Get, longSig.Set),
							ant.FormItemRules(ant.FormRule{Required: true, Message: "长字段必填"}),
							ant.FormItemHelp("长帮助"), ant.FormItemExtra(longExtra))
					}, ant.FormController(inst), ant.FormLayout(tc.layout))
					ui.Text("下方标记")
				})
			}, 340, 620)
			defer tt.Close()
			tt.SetLocale("zh-Hans")
			tt.Frame()

			shortRect := fexRect(t, tt, "短说明")
			longRect := fexRect(t, tt, longExtra)
			helpRect := fexRect(t, tt, "长帮助")
			below := fbuxRect(t, tt, "下方标记")
			field := fxField(t, tt, "长字段")
			if !(longRect.H > shortRect.H*1.5) {
				t.Fatalf("%s 长 extra 应在窄窗换行：shortH=%.2f longH=%.2f", tc.name, shortRect.H, longRect.H)
			}
			if longRect.X < -0.5 || longRect.X+longRect.W > 340.5 {
				t.Fatalf("%s 长 extra 水平越出 340px 窗口: %+v", tc.name, longRect)
			}
			if helpRect.Y+helpRect.H > longRect.Y+0.5 || fexOverlap(helpRect, longRect) {
				t.Fatalf("%s 长 help 应在长 extra 之上且不重叠: help=%+v extra=%+v", tc.name, helpRect, longRect)
			}
			if fexOverlap(longRect, field.Bounds) || longRect.Y < field.Bounds.Y+field.Bounds.H-0.5 {
				t.Fatalf("%s 长 extra 不应覆盖控件: extra=%+v field=%+v", tc.name, longRect, field.Bounds)
			}
			if below.Y < longRect.Y+longRect.H-0.5 {
				t.Fatalf("%s 下方标记应排在长 extra 之后不重叠/不覆盖: below=%+v extra=%+v", tc.name, below, longRect)
			}
			if fa := fxField(t, tt, "长字段"); fa.Description != "长帮助\n"+longExtra {
				t.Fatalf("%s 初始 Description 不对: %q", tc.name, fa.Description)
			}

			// 失败：错误替代 help，长 extra 继续换行并排在错误后；下方内容仍在其后。
			longSig.Set("")
			fiSettle(tt)
			errRect := fexRect(t, tt, "长字段必填")
			longRect = fexRect(t, tt, longExtra)
			below = fbuxRect(t, tt, "下方标记")
			field = fxField(t, tt, "长字段")
			if tt.HasText("长帮助") || !(errRect.Y < longRect.Y) || errRect.Y+errRect.H > longRect.Y+0.5 || fexOverlap(errRect, longRect) {
				t.Fatalf("%s 失败时错误/长 extra 顺序不对: err=%+v extra=%+v texts=%v", tc.name, errRect, longRect, tt.Texts())
			}
			if !(longRect.H > shortRect.H*1.5) {
				t.Fatalf("%s 失败态长 extra 仍应换行多行：shortH=%.2f longH=%.2f", tc.name, shortRect.H, longRect.H)
			}
			if longRect.X < -0.5 || longRect.X+longRect.W > 340.5 || longRect.Y+longRect.H > 620.5 {
				t.Fatalf("%s 失败态长 extra 越出窄窗: %+v", tc.name, longRect)
			}
			if fexOverlap(longRect, field.Bounds) || below.Y < longRect.Y+longRect.H-0.5 {
				t.Fatalf("%s 失败态长 extra 与控件/下方标记重叠: extra=%+v field=%+v below=%+v", tc.name, longRect, field.Bounds, below)
			}
			if fa := fxField(t, tt, "长字段"); !fa.Invalid || fa.Description != "长字段必填\n"+longExtra {
				t.Fatalf("%s 失败态 Description 不对: Invalid=%v %q", tc.name, fa.Invalid, fa.Description)
			}

			// 修正：错误清除，help 回到长 extra 之前，长 extra 仍换行且不覆盖下方内容。
			longSig.Set("ok")
			fiSettle(tt)
			helpRect = fexRect(t, tt, "长帮助")
			longRect = fexRect(t, tt, longExtra)
			below = fbuxRect(t, tt, "下方标记")
			field = fxField(t, tt, "长字段")
			if tt.HasText("长字段必填") || !(helpRect.Y < longRect.Y) || helpRect.Y+helpRect.H > longRect.Y+0.5 || fexOverlap(helpRect, longRect) {
				t.Fatalf("%s 修正后 help/长 extra 顺序不对: help=%+v extra=%+v", tc.name, helpRect, longRect)
			}
			if !(longRect.H > shortRect.H*1.5) || longRect.X < -0.5 || longRect.X+longRect.W > 340.5 {
				t.Fatalf("%s 修正后长 extra 应继续换行且不水平越界: %+v", tc.name, longRect)
			}
			if fexOverlap(longRect, field.Bounds) || below.Y < longRect.Y+longRect.H-0.5 {
				t.Fatalf("%s 修正后长 extra 与控件/下方标记重叠: extra=%+v field=%+v below=%+v", tc.name, longRect, field.Bounds, below)
			}
			if fa := fxField(t, tt, "长字段"); fa.Invalid || fa.Description != "长帮助\n"+longExtra {
				t.Fatalf("%s 修正后 Description 不对: Invalid=%v %q", tc.name, fa.Invalid, fa.Description)
			}
		})
	}
}

// extra 不参与校验/提交/错误快照：ValidateField/ValidateFields/Submit/失败明细都
// 只含规则错误，GetFieldError(s)/GetFieldsError 不含 extra；extra 在这些操作及
// ResetFields 后始终常驻，旧 onBlur/逐项 trigger 语义不回归。
func TestFormItemExtraSubmitAndErrorSnapshotUnaffected(t *testing.T) {
	inst := ant.NewFormInstance()
	sig := ui.NewSignal("x")
	var finish, finishFailed, validateFailed int
	var failedArgs []string
	tt := fiMount(t, 400, func() {
		ant.FormItem("字段", func() {
			ant.TextInput(sig, ant.Placeholder("字段输入"))
		}, ant.FormItemValueBinding(sig.Get, sig.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "字段必填"}),
			ant.FormItemHelp("字段帮助"), ant.FormItemExtra("字段补充"))
	}, ant.FormController(inst),
		ant.FormOnFinish(func() { finish++ }),
		ant.FormOnFinishFailed(func() { finishFailed++ }),
		ant.FormOnValidateFailed(func(errs []string) {
			validateFailed++
			failedArgs = append([]string(nil), errs...)
		}))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	if inst.GetFieldError("字段") != "" || tt.HasText("字段补充") == false {
		t.Fatal("初始不应有规则错误且 extra 应可见")
	}
	// 触碰后清空：实时错误出现但无显式快照；extra 常驻。
	sig.Set("")
	fiSettle(tt)
	if !tt.HasText("字段必填") || inst.GetFieldError("字段") != "" || fxTextCount(tt, "字段补充") != 1 {
		t.Fatalf("实时错误初始状态不对: texts=%v err=%q", tt.Texts(), inst.GetFieldError("字段"))
	}
	// 显式 ValidateField：写快照（仅规则错误），extra 不影响其值/显示。
	if got := inst.ValidateField("字段"); got != "字段必填" {
		t.Fatalf("ValidateField=%q", got)
	}
	fiSettle(tt)
	if got := inst.GetFieldError("字段"); got != "字段必填" {
		t.Fatalf("GetFieldError=%q（不应含 extra）", got)
	}
	if got := inst.GetFieldsError(); len(got) != 1 || got["字段"] != "字段必填" {
		t.Fatalf("GetFieldsError=%v", got)
	}
	if !tt.HasText("字段补充") || fxTextCount(tt, "字段补充") != 1 || !strings.Contains(fxField(t, tt, "字段").Description, "字段补充") {
		t.Fatalf("ValidateField 后 extra 应仍在/描述含 extra: texts=%v", tt.Texts())
	}

	// Submit 失败：回调/明细只带规则错误，不含 extra；extra 仍在。
	inst.Submit()
	if validateFailed != 1 || finishFailed != 1 || finish != 0 {
		t.Fatalf("失败 Submit 回调=%d/%d/%d, want 1/1/0", validateFailed, finishFailed, finish)
	}
	if len(failedArgs) != 1 || failedArgs[0] != "字段必填" {
		t.Fatalf("OnValidateFailed=%v（不应含 extra）", failedArgs)
	}
	if tt.HasText("字段帮助") || !tt.HasText("字段补充") || fxTextCount(tt, "字段补充") != 1 {
		t.Fatalf("失败 Submit 后 help 应隐藏且 extra 常驻: texts=%v", tt.Texts())
	}

	// 值改合法（实时清错但显式快照保留），Submit 成功清快照：help 回来、extra 常驻。
	sig.Set("ok")
	fiSettle(tt)
	if tt.HasText("字段必填") || !tt.HasText("字段帮助") || !tt.HasText("字段补充") ||
		inst.GetFieldError("字段") != "字段必填" {
		t.Fatalf("值改合法后实时/快照状态不对: texts=%v err=%q", tt.Texts(), inst.GetFieldError("字段"))
	}
	inst.Submit()
	if finish != 1 || finishFailed != 1 || validateFailed != 1 {
		t.Fatalf("成功 Submit 回调=%d/%d/%d, want 1/1/1", finish, finishFailed, validateFailed)
	}
	if inst.GetFieldError("字段") != "" || tt.HasText("字段必填") || fxTextCount(tt, "字段补充") != 1 {
		t.Fatalf("成功 Submit 后应清错且 extra 常驻: err=%q texts=%v", inst.GetFieldError("字段"), tt.Texts())
	}
	if fa := fxField(t, tt, "字段"); fa.Invalid || fa.Description != "字段帮助\n字段补充" {
		t.Fatalf("成功 Submit 后 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
	}

	// ResetFields 后 extra 仍常驻，Description 保持 help+extra。
	inst.ResetFields()
	fiSettle(tt)
	if fa := fxField(t, tt, "字段"); fa.Invalid || fa.Description != "字段帮助\n字段补充" {
		t.Fatalf("ResetFields 后 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
	}
	help := fexRect(t, tt, "字段帮助")
	extra := fexRect(t, tt, "字段补充")
	if !(help.Y < extra.Y) || fxTextCount(tt, "字段补充") != 1 {
		t.Fatalf("ResetFields 后 help/extra 顺序不对: help=%+v extra=%+v", help, extra)
	}
}

func fexRedPixels(tt *ui.Tester, r ui.Rect) int {
	im := tt.Image()
	b := im.Bounds()
	x0, y0 := int(r.X), int(r.Y)
	x1, y1 := int(r.X+r.W+0.999), int(r.Y+r.H+0.999)
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	if y0 < b.Min.Y {
		y0 = b.Min.Y
	}
	if x1 > b.Max.X {
		x1 = b.Max.X
	}
	if y1 > b.Max.Y {
		y1 = b.Max.Y
	}
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			rr, gg, bb, _ := im.At(x, y).RGBA()
			r8, g8, b8 := int(rr>>8), int(gg>>8), int(bb>>8)
			// Danger 红（r 明显高于 g/b）；排除弱说明文字的暖灰（r-g 约 36）。
			if r8 > g8+70 && r8 > b8+70 && r8 > 110 {
				n++
			}
		}
	}
	return n
}

func fexNeutralDarkPixels(tt *ui.Tester, r ui.Rect) int {
	im := tt.Image()
	b := im.Bounds()
	x0, y0 := int(r.X), int(r.Y)
	x1, y1 := int(r.X+r.W+0.999), int(r.Y+r.H+0.999)
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	if y0 < b.Min.Y {
		y0 = b.Min.Y
	}
	if x1 > b.Max.X {
		x1 = b.Max.X
	}
	if y1 > b.Max.Y {
		y1 = b.Max.Y
	}
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			rr, gg, bb, _ := im.At(x, y).RGBA()
			r8, g8, b8 := int(rr>>8), int(gg>>8), int(bb>>8)
			mx, mn := max(r8, g8, b8), min(r8, g8, b8)
			if mx-mn <= 6 && r8+g8+b8 < 650 {
				n++
			}
		}
	}
	return n
}

func fexCloneImage(im *image.RGBA) *image.RGBA {
	out := image.NewRGBA(im.Bounds())
	copy(out.Pix, im.Pix)
	return out
}

// fexBandDiff 统计 band 内与参考稳定帧 ref 逐像素不同的数量（任一通道差>3）：
// 用于证明退场/入场影子确实在过渡帧仍被绘制，而不依赖具体文字颜色（extra 的
// 暖灰弱色会干扰按颜色计数）。
func fexBandDiff(im, ref *image.RGBA, r ui.Rect) int {
	b := im.Bounds()
	x0, y0 := int(r.X), int(r.Y)
	x1, y1 := int(r.X+r.W+0.999), int(r.Y+r.H+0.999)
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	if y0 < b.Min.Y {
		y0 = b.Min.Y
	}
	if x1 > b.Max.X {
		x1 = b.Max.X
	}
	if y1 > b.Max.Y {
		y1 = b.Max.Y
	}
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			r1, g1, b1, _ := im.At(x, y).RGBA()
			r2, g2, b2, _ := ref.At(x, y).RGBA()
			if fexAbsDiff(int(r1>>8)-int(r2>>8)) > 3 || fexAbsDiff(int(g1>>8)-int(g2>>8)) > 3 || fexAbsDiff(int(b1>>8)-int(b2>>8)) > 3 {
				n++
			}
		}
	}
	return n
}

func fexAbsDiff(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// R17-02 过渡回归：有非空 extra 时 explain Text 仍必须是 ui.Show 的直接孩子，
// 动态规则错误退场时 100ms Collapse/Opacity/Pose 与无 extra 旧路径一致；extra
// 作为 Show 外常驻兄弟不随分支重建，其位移轨迹与无 extra 路径下方标记一致。
func TestFormItemExtraExplainExitMotion(t *testing.T) {
	motionTester := func(t *testing.T, help string, withExtra bool) (*ui.Tester, *ui.Signal[string]) {
		t.Helper()
		sig := ui.NewSignal("x")
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(600)).Children(func() {
				ant.Form(func() {
					opts := []ant.FormItemOption{
						ant.FormItemValueBinding(sig.Get, sig.Set),
						ant.FormItemRules(ant.FormRule{Required: true, Message: "字段必填"}),
					}
					if help != "" {
						opts = append(opts, ant.FormItemHelp(help))
					}
					if withExtra {
						opts = append(opts, ant.FormItemExtra("常驻补充"))
					}
					ant.FormItem("字段", func() {
						ant.TextInput(sig, ant.Placeholder("字段输入"))
					}, opts...)
				})
				ui.Text("下方标记")
			})
		}, 660, 420)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		return tt, sig
	}
	type motionSample struct {
		y       float32
		red     int
		neutral int
		img     *image.RGBA
	}
	takeSample := func(t *testing.T, tt *ui.Tester, below string, band ui.Rect) motionSample {
		t.Helper()
		return motionSample{
			y:       fbuxRect(t, tt, below).Y,
			red:     fexRedPixels(tt, band),
			neutral: fexNeutralDarkPixels(tt, band),
			img:     fexCloneImage(tt.Image()),
		}
	}

	t.Run("ErrorOnlyExitMatchesNoExtra", func(t *testing.T) {
		baseTT, baseSig := motionTester(t, "", false)
		defer baseTT.Close()
		extraTT, extraSig := motionTester(t, "", true)
		defer extraTT.Close()

		// 两边先显示规则错误并停稳，再改成合法值触发 100ms 退场。
		baseSig.Set("")
		extraSig.Set("")
		baseTT.Frame()
		extraTT.Frame()
		baseTT.Advance(220 * time.Millisecond)
		baseTT.Frame()
		extraTT.Advance(220 * time.Millisecond)
		extraTT.Frame()
		baseField := fxField(t, baseTT, "字段")
		extraField := fxField(t, extraTT, "字段")
		extraBefore := fbuxRect(t, extraTT, "常驻补充")
		baseMarkerBefore := fbuxRect(t, baseTT, "下方标记")
		// 说明区从控件外框底（内文本底 + 内边距）之后开始；避开输入框边框的
		// Invalid 颜色过渡，只量 explain/extra 文案区域。
		baseBand := ui.Rect{X: 20, Y: baseField.Bounds.Y + baseField.Bounds.H + 8, W: 560, H: baseMarkerBefore.Y - (baseField.Bounds.Y + baseField.Bounds.H + 8) - 1}
		extraBand := ui.Rect{X: 20, Y: extraField.Bounds.Y + extraField.Bounds.H + 8, W: 560, H: extraBefore.Y - (extraField.Bounds.Y + extraField.Bounds.H + 8) - 1}

		baseSig.Set("ok")
		baseTT.Frame()
		extraSig.Set("ok")
		extraTT.Frame()
		if !baseTT.FrameRequested() || !extraTT.FrameRequested() {
			t.Fatalf("错误退场首帧应请求 100ms 动效帧: noExtra=%v extra=%v", baseTT.FrameRequested(), extraTT.FrameRequested())
		}
		base0 := takeSample(t, baseTT, "下方标记", baseBand)
		extra0 := takeSample(t, extraTT, "常驻补充", extraBand)

		baseTT.Advance(50 * time.Millisecond)
		extraTT.Advance(50 * time.Millisecond)
		base50 := takeSample(t, baseTT, "下方标记", baseBand)
		extra50 := takeSample(t, extraTT, "常驻补充", extraBand)

		baseTT.Advance(50 * time.Millisecond)
		extraTT.Advance(50 * time.Millisecond)
		base100 := takeSample(t, baseTT, "下方标记", baseBand)
		extra100 := takeSample(t, extraTT, "常驻补充", extraBand)

		baseTT.Advance(80 * time.Millisecond)
		extraTT.Advance(80 * time.Millisecond)
		baseEnd := takeSample(t, baseTT, "下方标记", baseBand)
		extraEnd := takeSample(t, extraTT, "常驻补充", extraBand)
		t.Logf("no-extra y: 0=%.2f 50=%.2f 100=%.2f end=%.2f red=%d/%d/%d/%d neutral=%d/%d/%d/%d diff=%d/%d/%d",
			base0.y, base50.y, base100.y, baseEnd.y, base0.red, base50.red, base100.red, baseEnd.red,
			base0.neutral, base50.neutral, base100.neutral, baseEnd.neutral,
			fexBandDiff(base0.img, baseEnd.img, baseBand), fexBandDiff(base50.img, baseEnd.img, baseBand), fexBandDiff(base100.img, baseEnd.img, baseBand))
		t.Logf("extra    y: 0=%.2f 50=%.2f 100=%.2f end=%.2f red=%d/%d/%d/%d neutral=%d/%d/%d/%d diff=%d/%d/%d",
			extra0.y, extra50.y, extra100.y, extraEnd.y, extra0.red, extra50.red, extra100.red, extraEnd.red,
			extra0.neutral, extra50.neutral, extra100.neutral, extraEnd.neutral,
			fexBandDiff(extra0.img, extraEnd.img, extraBand), fexBandDiff(extra50.img, extraEnd.img, extraBand), fexBandDiff(extra100.img, extraEnd.img, extraBand))

		// 两路首帧都应看到退场高度/位置仍离最终位置有明显距离（不是瞬移），
		// 且随后的帧单调向最终位置收起。
		for name, s := range map[string]struct{ t0, t50, t100, end motionSample }{
			"noExtra": {base0, base50, base100, baseEnd},
			"extra":   {extra0, extra50, extra100, extraEnd},
		} {
			if !(s.t0.y > s.end.y+5) || !(s.t0.y >= s.t50.y-0.5) || !(s.t50.y >= s.t100.y-0.5) {
				t.Fatalf("%s 下方/extra 应随退场高度平滑上移并在 0/50/100ms 处于中间态: %+v", name, s)
			}
		}
		// extra 路径的位移轨迹与无 extra 路径的下方标记一致（同一 Show 高度收起）。
		for name, pair := range map[string][2]motionSample{
			"t0": {base0, extra0}, "t50": {base50, extra50}, "t100": {base100, extra100}, "end": {baseEnd, extraEnd},
		} {
			db, de := pair[0].y-baseEnd.y, pair[1].y-extraEnd.y
			if fexAbsFloat(de-db) > 3 {
				t.Fatalf("%s 有 extra 退场高度差 %.2f 应与无 extra 下方标记 %.2f 一致", name, de, db)
			}
		}
		// 退场中的错误节点首帧仍被绘制（相对结束帧有大量像素差，红像素显著高于
		// 静态残值），100ms 已收尽回到结束帧；无 extra 与有 extra 行为一致。旧
		// Column 立即移除时首帧相对结束帧像素差为 0。
		if fexBandDiff(base0.img, baseEnd.img, baseBand) <= 100 || fexBandDiff(extra0.img, extraEnd.img, extraBand) <= 100 {
			t.Fatalf("错误退场首帧应仍有退场节点: diff noExtra=%d extra=%d",
				fexBandDiff(base0.img, baseEnd.img, baseBand), fexBandDiff(extra0.img, extraEnd.img, extraBand))
		}
		if base0.red <= baseEnd.red+50 || extra0.red <= extraEnd.red+50 {
			t.Fatalf("错误退场首帧红像素应显著高于结束静态值: noExtra=%d→%d extra=%d→%d",
				base0.red, baseEnd.red, extra0.red, extraEnd.red)
		}
		if fexBandDiff(base100.img, baseEnd.img, baseBand) > 2 || fexBandDiff(extra100.img, extraEnd.img, extraBand) > 2 {
			t.Fatalf("错误退场 100ms 应已收尽回结束帧: diff noExtra=%d extra=%d",
				fexBandDiff(base100.img, baseEnd.img, baseBand), fexBandDiff(extra100.img, extraEnd.img, extraBand))
		}
		// 全程仍保留常驻 extra（未被包入退场节点/未消失）。
		if fxTextCount(extraTT, "常驻补充") != 1 {
			t.Fatalf("错误退场全程 extra 应常驻一次: count=%d", fxTextCount(extraTT, "常驻补充"))
		}
	})

	t.Run("HelpSwapExitMatchesNoExtra", func(t *testing.T) {
		baseTT, baseSig := motionTester(t, "字段帮助", false)
		defer baseTT.Close()
		extraTT, extraSig := motionTester(t, "字段帮助", true)
		defer extraTT.Close()

		// 初始：帮助显示；触发错误后帮助退场、错误入场，帮助 Text 仍须是直接孩子。
		extraTopBefore := fbuxRect(t, extraTT, "常驻补充").Y
		baseMarkerBefore := fbuxRect(t, baseTT, "下方标记").Y
		baseField := fxField(t, baseTT, "字段")
		extraField := fxField(t, extraTT, "字段")
		// 避开输入框边框的 Invalid 颜色过渡，只量控件下方 explain 文案区域。
		baseBand := ui.Rect{X: 20, Y: baseField.Bounds.Y + baseField.Bounds.H + 8, W: 560, H: baseMarkerBefore - (baseField.Bounds.Y + baseField.Bounds.H + 8) - 1}
		extraBand := ui.Rect{X: 20, Y: extraField.Bounds.Y + extraField.Bounds.H + 8, W: 560, H: extraTopBefore - (extraField.Bounds.Y + extraField.Bounds.H + 8) - 1}

		baseSig.Set("")
		baseTT.Frame()
		extraSig.Set("")
		extraTT.Frame()
		if !baseTT.FrameRequested() || !extraTT.FrameRequested() {
			t.Fatalf("错误出现/帮助退场首帧应请求动效帧: noExtra=%v extra=%v", baseTT.FrameRequested(), extraTT.FrameRequested())
		}
		if baseTT.HasText("字段帮助") || extraTT.HasText("字段帮助") {
			t.Fatal("错误出现时 help 应退出可读文本树")
		}
		if !baseTT.HasText("字段必填") || !extraTT.HasText("字段必填") {
			t.Fatal("错误出现时应可读")
		}
		base0 := takeSample(t, baseTT, "下方标记", baseBand)
		extra0 := takeSample(t, extraTT, "常驻补充", extraBand)

		baseTT.Advance(50 * time.Millisecond)
		extraTT.Advance(50 * time.Millisecond)
		base50 := takeSample(t, baseTT, "下方标记", baseBand)
		extra50 := takeSample(t, extraTT, "常驻补充", extraBand)

		baseTT.Advance(50 * time.Millisecond)
		extraTT.Advance(50 * time.Millisecond)
		base100 := takeSample(t, baseTT, "下方标记", baseBand)
		extra100 := takeSample(t, extraTT, "常驻补充", extraBand)

		baseTT.Advance(80 * time.Millisecond)
		extraTT.Advance(80 * time.Millisecond)
		baseEnd := takeSample(t, baseTT, "下方标记", baseBand)
		extraEnd := takeSample(t, extraTT, "常驻补充", extraBand)
		t.Logf("no-extra swap y: 0=%.2f 50=%.2f 100=%.2f end=%.2f red=%d/%d/%d/%d neutral=%d/%d/%d/%d diff=%d/%d/%d",
			base0.y, base50.y, base100.y, baseEnd.y, base0.red, base50.red, base100.red, baseEnd.red,
			base0.neutral, base50.neutral, base100.neutral, baseEnd.neutral,
			fexBandDiff(base0.img, baseEnd.img, baseBand), fexBandDiff(base50.img, baseEnd.img, baseBand), fexBandDiff(base100.img, baseEnd.img, baseBand))
		t.Logf("extra    swap y: 0=%.2f 50=%.2f 100=%.2f end=%.2f red=%d/%d/%d/%d neutral=%d/%d/%d/%d diff=%d/%d/%d",
			extra0.y, extra50.y, extra100.y, extraEnd.y, extra0.red, extra50.red, extra100.red, extraEnd.red,
			extra0.neutral, extra50.neutral, extra100.neutral, extraEnd.neutral,
			fexBandDiff(extra0.img, extraEnd.img, extraBand), fexBandDiff(extra50.img, extraEnd.img, extraBand), fexBandDiff(extra100.img, extraEnd.img, extraBand))

		// 帮助退场影子在首帧仍被绘制（相对结束帧有大量像素差、中性灰影子计数
		// 高于结束静态值），100ms 已收尽回到结束帧；有 extra 与无 extra 一致。旧
		// Column 立即移除时首帧中性计数就等于结束静态值、像素差仅错误入场部分。
		for name, s := range map[string]struct{ t0, t50, t100, end motionSample }{
			"noExtra": {base0, base50, base100, baseEnd},
			"extra":   {extra0, extra50, extra100, extraEnd},
		} {
			band := baseBand
			if name == "extra" {
				band = extraBand
			}
			if s.t0.neutral <= s.end.neutral+50 {
				t.Fatalf("%s 帮助退场首帧影子灰像素应显著高于结束静态值: t0=%d end=%d", name, s.t0.neutral, s.end.neutral)
			}
			if fexBandDiff(s.t0.img, s.end.img, band) <= fexBandDiff(s.t50.img, s.end.img, band) {
				t.Fatalf("%s 帮助退场首帧像素差应大于 50ms（帮助影子在退场、错误入场中）: %d vs %d",
					name, fexBandDiff(s.t0.img, s.end.img, band), fexBandDiff(s.t50.img, s.end.img, band))
			}
			if fexBandDiff(s.t100.img, s.end.img, band) > 2 {
				t.Fatalf("%s 帮助退场/错误入场 100ms 应已落定: diff=%d", name, fexBandDiff(s.t100.img, s.end.img, band))
			}
		}
		// 错误入场在结束帧为红；extra 常驻未消失。
		if baseEnd.red <= 0 || extraEnd.red <= 0 {
			t.Fatalf("错误入场落定应有红像素: noExtra=%d extra=%d", baseEnd.red, extraEnd.red)
		}
		if fxTextCount(extraTT, "常驻补充") != 1 {
			t.Fatalf("帮助退场/错误入场后 extra 应仍常驻一次: count=%d", fxTextCount(extraTT, "常驻补充"))
		}
		// 位移轨迹（帮助退场+错误入场导致 Show 组高度变化）与无 extra 路径的下方
		// 标记一致，验证 extra 不在旧 Column 内随分支瞬移。
		for name, pair := range map[string][2]motionSample{
			"t0": {base0, extra0}, "t50": {base50, extra50}, "t100": {base100, extra100}, "end": {baseEnd, extraEnd},
		} {
			db, de := pair[0].y-baseEnd.y, pair[1].y-extraEnd.y
			if fexAbsFloat(de-db) > 3 {
				t.Fatalf("%s 帮助交换时 extra 位移 %.2f 应与无 extra 下方标记 %.2f 一致", name, de, db)
			}
		}
	})
}
