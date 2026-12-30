package ant_test

import (
	"maps"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// ---------- helpers (fbt prefix) ----------

func fbtClickField(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	a := fxField(t, tt, name)
	tt.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	tt.Frame()
}

// fbtClickBlank 点击内容下方空白处：把焦点从当前字段移走（用于失焦）。
func fbtClickBlank(tt *ui.Tester, height float32) {
	tt.ClickAt(ui.Point{X: 560, Y: height - 8})
	tt.Frame()
}

func fbtClickAccess(t *testing.T, tt *ui.Tester, role ui.AccessRole, name string) {
	t.Helper()
	a, ok := tt.AccessByRole(role, name)
	if !ok {
		t.Fatalf("未找到 role=%v name=%q", role, name)
	}
	tt.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	tt.Frame()
}

// fbtClickFirstRole 点击第一个可见的指定角色（Select/TreeSelect 的触发器名字会随
// 已选值变化，按角色找更稳）。
func fbtClickFirstRole(t *testing.T, tt *ui.Tester, role ui.AccessRole) {
	t.Helper()
	for _, a := range tt.AccessAll() {
		if a.Role == role && a.Bounds.W > 0 && a.Bounds.H > 0 && !a.Offscreen {
			tt.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
			tt.Frame()
			return
		}
	}
	t.Fatalf("未找到可点击的 role=%v", role)
}

// fbtReplaceField 聚焦字段后全选并替换为 text（空串即清空）。
func fbtReplaceField(t *testing.T, tt *ui.Tester, name, text string) {
	t.Helper()
	fbtClickField(t, tt, name)
	tt.Key(ui.Cmd, ui.KeyA)
	if text == "" {
		tt.Key(0, ui.KeyBackspace)
	} else {
		tt.Type(text)
	}
	tt.Frame()
}

// fbtFields 返回同名（重复 label）的可见文本框，按文档顺序。
func fbtFields(t *testing.T, tt *ui.Tester, name string) []ui.AccessInfo {
	t.Helper()
	var out []ui.AccessInfo
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleTextField && a.Name == name && a.Bounds.W > 0 && a.Bounds.H > 0 {
			out = append(out, a)
		}
	}
	if len(out) == 0 {
		t.Fatalf("未找到可访问名 %q 的文本框", name)
	}
	return out
}

// 默认（未传 FormValidateTriggerOnBlur）：旧 onChange 实时校验完全不变。
func TestFormBlurTriggerDefaultUnchanged(t *testing.T) {
	inst := ant.NewFormInstance()
	sig := ui.NewSignal("x")
	tt := fiMount(t, 280, func() {
		ant.FormItem("字段", func() {
			ant.TextInput(sig, ant.Placeholder("字段输入"))
		}, ant.FormItemValueBinding(sig.Get, sig.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "字段必填"}))
	}, ant.FormController(inst))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	if tt.HasText("字段必填") {
		t.Fatal("未触碰字段不应显示错误")
	}
	sig.Set("")
	fiSettle(tt)
	if !tt.HasText("字段必填") {
		t.Fatal("默认 onChange 模式下值变化应立即显示错误")
	}
	if got := inst.GetFieldError("字段"); got != "" {
		t.Fatalf("默认 onChange 的实时校验不应写控制器快照: GetFieldError=%q", got)
	}
	sig.Set("abc")
	fiSettle(tt)
	if tt.HasText("字段必填") {
		t.Fatal("默认 onChange 模式下改回合法值应立即清除错误")
	}
}

// FormValidateTriggerOnBlur 是 Form 构建期局部开关：只影响本 Form；其它 Form、
// 不传选项的 Form 以及 Form 外的裸 FormItem 都保持默认 onChange 行为。
func TestFormBlurPerFormIsolation(t *testing.T) {
	instA := ant.NewFormInstance()
	sigA, sigB, sigC := ui.NewSignal("x"), ui.NewSignal("x"), ui.NewSignal("x")
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(620), s.Gap(12)).Children(func() {
			ant.Form(func() {
				ant.FormItem("失焦字段", func() {
					ant.TextInput(sigA, ant.Placeholder("失焦字段输入"))
				}, ant.FormItemValueBinding(sigA.Get, sigA.Set),
					ant.FormItemRules(ant.FormRule{Required: true, Message: "失焦必填"}))
			}, ant.FormController(instA), ant.FormValidateTriggerOnBlur())
			ant.Form(func() {
				ant.FormItem("实时字段", func() {
					ant.TextInput(sigB, ant.Placeholder("实时字段输入"))
				}, ant.FormItemValueBinding(sigB.Get, sigB.Set),
					ant.FormItemRules(ant.FormRule{Required: true, Message: "实时必填"}))
			}, ant.FormController(ant.NewFormInstance()))
			ant.FormItem("裸字段", func() {
				ant.TextInput(sigC, ant.Placeholder("裸字段输入"))
			}, ant.FormItemValueBinding(sigC.Get, sigC.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "裸必填"}))
		})
	}, 720, 480)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	sigA.Set("")
	sigB.Set("")
	sigC.Set("")
	fiSettle(tt)
	if tt.HasText("失焦必填") {
		t.Fatal("onBlur Form 的值变化不应即时显示错误")
	}
	if !tt.HasText("实时必填") {
		t.Fatal("未传选项的 Form 应保持 onChange 实时校验")
	}
	if !tt.HasText("裸必填") {
		t.Fatal("Form 外的裸 FormItem 不应读取其它 Form 的 onBlur 开关")
	}

	// onBlur Form 聚焦后失焦才显示；其它两个仍保持各自行为。
	fbtClickField(t, tt, "失焦字段")
	fbtClickBlank(tt, 480)
	fiSettle(tt)
	if !tt.HasText("失焦必填") {
		t.Fatal("onBlur Form 失焦后应显示错误")
	}
	if instA.GetFieldError("失焦字段") != "失焦必填" {
		t.Fatalf("onBlur Form GetFieldError=%q", instA.GetFieldError("失焦字段"))
	}
}

// 空值字段首次失焦：之前不报错；失焦后按当前值求必填并写快照/Invalid/读屏描述；
// 再次聚焦不清错，再失焦重算仍保持同一个错误（即使值未改）。
func TestFormBlurEmptyValueErrorOnBlur(t *testing.T) {
	inst := ant.NewFormInstance()
	sig := ui.NewSignal("")
	tt := fiMount(t, 340, func() {
		ant.FormItem("用户名", func() {
			ant.TextInput(sig, ant.Placeholder("用户名输入"))
		}, ant.FormItemValueBinding(sig.Get, sig.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "用户名必填"}))
	}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	if tt.HasText("用户名必填") {
		t.Fatal("首次未触碰字段不应在失焦前显示错误")
	}
	if got := inst.GetFieldError("用户名"); got != "" {
		t.Fatalf("失焦前 GetFieldError=%q, want 空串", got)
	}

	// 仅聚焦不校验。
	fbtClickField(t, tt, "用户名")
	fiSettle(tt)
	if tt.HasText("用户名必填") || inst.GetFieldError("用户名") != "" {
		t.Fatalf("聚焦本身不应校验: shown=%v err=%q", tt.HasText("用户名必填"), inst.GetFieldError("用户名"))
	}

	// 失焦：空值必填错误出现并写快照。
	fbtClickBlank(tt, 340)
	fiSettle(tt)
	if !tt.HasText("用户名必填") || fxTextCount(tt, "用户名必填") != 1 {
		t.Fatalf("空值失焦后应显示一次必填错误: count=%d", fxTextCount(tt, "用户名必填"))
	}
	if fa := fxField(t, tt, "用户名"); !fa.Invalid {
		t.Fatal("失焦校验失败后字段应 Invalid")
	}
	if got := inst.GetFieldError("用户名"); got != "用户名必填" {
		t.Fatalf("失焦后 GetFieldError=%q, want 用户名必填", got)
	}
	if errs := inst.GetFieldsError(); !maps.Equal(errs, map[string]string{"用户名": "用户名必填"}) {
		t.Fatalf("失焦后 GetFieldsError()=%v", errs)
	}

	// 再次聚焦：错误不清；值未改再失焦：重算仍同一错误，只显示一次。
	fbtClickField(t, tt, "用户名")
	fiSettle(tt)
	if !tt.HasText("用户名必填") {
		t.Fatal("已有失焦错误在聚焦输入后不应立即清除")
	}
	fbtClickBlank(tt, 340)
	fiSettle(tt)
	if !tt.HasText("用户名必填") || fxTextCount(tt, "用户名必填") != 1 {
		t.Fatalf("值未改再失焦应重算并保持一次错误: count=%d", fxTextCount(tt, "用户名必填"))
	}
	if got := inst.GetFieldError("用户名"); got != "用户名必填" {
		t.Fatalf("再次失焦后 GetFieldError=%q", got)
	}
}

// 聚焦中改值：不即时增错/清错；已有失焦错误在聚焦输入/改值时保持到下次失焦；
// 下次失焦按当前值重算（合法则清除，非法则出现/保持）。
func TestFormBlurValueChangesWhileFocusedDoNotValidateOrClear(t *testing.T) {
	inst := ant.NewFormInstance()
	sig := ui.NewSignal("")
	tt := fiMount(t, 320, func() {
		ant.FormItem("字段", func() {
			ant.TextInput(sig, ant.Placeholder("字段输入"))
		}, ant.FormItemValueBinding(sig.Get, sig.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "字段必填"}))
	}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// 聚焦后输入合法值：不即时校验，无错误。
	fbtClickField(t, tt, "字段")
	tt.Type("x")
	fiSettle(tt)
	if sig.Peek() != "x" {
		t.Fatalf("输入后 sig=%q, want x", sig.Peek())
	}
	if tt.HasText("字段必填") || inst.GetFieldError("字段") != "" {
		t.Fatalf("聚焦中输入不应校验: shown=%v err=%q", tt.HasText("字段必填"), inst.GetFieldError("字段"))
	}
	fbtClickBlank(tt, 320)
	fiSettle(tt)
	if tt.HasText("字段必填") {
		t.Fatal("合法值失焦不应显示错误")
	}

	// 聚焦后清空成非法值：聚焦中不增加错误。
	fbtReplaceField(t, tt, "字段", "")
	fiSettle(tt)
	if sig.Peek() != "" {
		t.Fatalf("清空后 sig=%q, want 空串", sig.Peek())
	}
	if tt.HasText("字段必填") || inst.GetFieldError("字段") != "" {
		t.Fatalf("聚焦中改到非法值不应即时显示/写错误: shown=%v err=%q",
			tt.HasText("字段必填"), inst.GetFieldError("字段"))
	}
	// 失焦才出现必填错误。
	fbtClickBlank(tt, 320)
	fiSettle(tt)
	if !tt.HasText("字段必填") {
		t.Fatal("非法值失焦后应显示必填错误")
	}
	if got := inst.GetFieldError("字段"); got != "字段必填" {
		t.Fatalf("失焦后 GetFieldError=%q, want 字段必填", got)
	}

	// 已有错误时聚焦改回合法值：错误不清（快照保留），直到再次失焦才重算清除。
	fbtReplaceField(t, tt, "字段", "abc")
	fiSettle(tt)
	if sig.Peek() != "abc" {
		t.Fatalf("改值后 sig=%q, want abc", sig.Peek())
	}
	if !tt.HasText("字段必填") {
		t.Fatal("失焦错误在聚焦输入改为合法值时不应立即清除")
	}
	if got := inst.GetFieldError("字段"); got != "字段必填" {
		t.Fatalf("聚焦中改值不应改快照: GetFieldError=%q", got)
	}
	if fa := fxField(t, tt, "字段"); !fa.Invalid {
		t.Fatal("聚焦中改值不应清除 Invalid")
	}
	// 再失焦：按当前合法值重算 → 清除。
	fbtClickBlank(tt, 320)
	fiSettle(tt)
	if tt.HasText("字段必填") {
		t.Fatal("合法值再次失焦后应清除错误")
	}
	if got := inst.GetFieldError("字段"); got != "" {
		t.Fatalf("再次失焦后 GetFieldError=%q, want 空串", got)
	}
	if fa := fxField(t, tt, "字段"); fa.Invalid {
		t.Fatal("再次失焦通过后字段不应 Invalid")
	}
}

// 显式 ValidateField / ValidateFields / Submit 在 onBlur 模式下仍立即求值并写
// 错误快照/回调和显示；显式失败不会被聚焦中的值变化清除；显式通过立即清错。
func TestFormBlurExplicitValidateFieldValidateFieldsSubmit(t *testing.T) {
	inst := ant.NewFormInstance()
	aSig, bSig := ui.NewSignal(""), ui.NewSignal("")
	var finish, finishFailed, validateFailed int
	var failedArgs []string
	tt := fiMount(t, 420, func() {
		ant.FormItem("甲", func() {
			ant.TextInput(aSig, ant.Placeholder("甲输入"))
		}, ant.FormItemValueBinding(aSig.Get, aSig.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "甲必填"}))
		ant.FormItem("乙", func() {
			ant.TextInput(bSig, ant.Placeholder("乙输入"))
		}, ant.FormItemValueBinding(bSig.Get, bSig.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "乙必填"}))
	}, ant.FormController(inst), ant.FormValidateTriggerOnBlur(),
		ant.FormOnFinish(func() { finish++ }),
		ant.FormOnFinishFailed(func() { finishFailed++ }),
		ant.FormOnValidateFailed(func(errs []string) {
			validateFailed++
			failedArgs = append([]string(nil), errs...)
		}))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// 聚焦甲后显式 ValidateField：立即显示错误（即使未失焦、未触碰）。
	fbtClickField(t, tt, "甲")
	if got := inst.ValidateField("甲"); got != "甲必填" {
		t.Fatalf("ValidateField(甲)=%q, want 甲必填", got)
	}
	fiSettle(tt)
	if !tt.HasText("甲必填") || tt.HasText("乙必填") {
		t.Fatalf("ValidateField 只应显示甲错误: 甲=%v 乙=%v", tt.HasText("甲必填"), tt.HasText("乙必填"))
	}
	if got := inst.GetFieldError("甲"); got != "甲必填" {
		t.Fatalf("ValidateField 后 GetFieldError(甲)=%q", got)
	}
	if errs := inst.GetFieldsError(); !maps.Equal(errs, map[string]string{"甲": "甲必填", "乙": ""}) {
		t.Fatalf("ValidateField 后 GetFieldsError()=%v", errs)
	}

	// 显式失败后聚焦中改为合法值：错误/快照保持，不被 Watch 悄悄清掉。
	fbtReplaceField(t, tt, "甲", "a")
	fiSettle(tt)
	if !tt.HasText("甲必填") {
		t.Fatal("显式失败后的错误不应被聚焦中的值变化清除")
	}
	if got := inst.GetFieldError("甲"); got != "甲必填" {
		t.Fatalf("聚焦改值不应改显式错误快照: %q", got)
	}
	// 显式 ValidateField 通过才清除。
	if got := inst.ValidateField("甲"); got != "" {
		t.Fatalf("修正后 ValidateField(甲)=%q, want 空串", got)
	}
	fiSettle(tt)
	if tt.HasText("甲必填") || inst.GetFieldError("甲") != "" {
		t.Fatalf("显式通过后应清错: shown=%v err=%q", tt.HasText("甲必填"), inst.GetFieldError("甲"))
	}

	// ValidateFields：无视触碰/focus，立即显示乙错误。
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"乙必填"}) {
		t.Fatalf("ValidateFields()=%v, want [乙必填]", got)
	}
	fiSettle(tt)
	if !tt.HasText("乙必填") || inst.GetFieldError("乙") != "乙必填" {
		t.Fatalf("ValidateFields 后乙错误未显示: shown=%v err=%q", tt.HasText("乙必填"), inst.GetFieldError("乙"))
	}
	if finish != 0 || finishFailed != 0 || validateFailed != 0 {
		t.Fatalf("ValidateFields 不应触发提交回调: %d/%d/%d", finish, finishFailed, validateFailed)
	}

	// Submit 失败：回调/明细 + 错误快照/显示；SetFieldValue 不自动清旧错。
	inst.Submit()
	if validateFailed != 1 || finishFailed != 1 || finish != 0 {
		t.Fatalf("失败 Submit 回调=%d/%d/%d, want 1/1/0", validateFailed, finishFailed, finish)
	}
	if !slices.Equal(failedArgs, []string{"乙必填"}) {
		t.Fatalf("OnValidateFailed 明细=%v, want [乙必填]", failedArgs)
	}
	inst.SetFieldValue("乙", "b")
	if got := inst.GetFieldError("乙"); got != "乙必填" {
		t.Fatalf("SetFieldValue 不应自动清快照: GetFieldError(乙)=%q", got)
	}
	fiSettle(tt)
	if !tt.HasText("乙必填") {
		t.Fatal("SetFieldValue 后旧错误应保持到显式校验/失焦")
	}
	inst.Submit()
	if finish != 1 || finishFailed != 1 || validateFailed != 1 {
		t.Fatalf("成功 Submit 回调=%d/%d/%d, want 1/1/1", finish, finishFailed, validateFailed)
	}
	if inst.GetFieldError("乙") != "" {
		t.Fatalf("成功 Submit 后 GetFieldError(乙)=%q, want 空串", inst.GetFieldError("乙"))
	}
	fiSettle(tt)
	if tt.HasText("乙必填") {
		t.Fatal("成功 Submit 后错误应清除")
	}
}

// 旧失焦错误先存在、随后显式校验成功：立即清错（旧失焦错误不得盖住成功的显式
// 校验）；旧失焦错误也不能盖住随后通过的 ValidateFields。
func TestFormBlurExplicitSuccessOverridesOldBlurError(t *testing.T) {
	inst := ant.NewFormInstance()
	sig := ui.NewSignal("")
	tt := fiMount(t, 320, func() {
		ant.FormItem("字段", func() {
			ant.TextInput(sig, ant.Placeholder("字段输入"))
		}, ant.FormItemValueBinding(sig.Get, sig.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "字段必填"}))
	}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// 先得到失焦错误（空值失焦）。
	fbtClickField(t, tt, "字段")
	fbtClickBlank(tt, 320)
	fiSettle(tt)
	if !tt.HasText("字段必填") || inst.GetFieldError("字段") != "字段必填" {
		t.Fatalf("失焦错误未建立: shown=%v err=%q", tt.HasText("字段必填"), inst.GetFieldError("字段"))
	}

	// 聚焦改合法值（失焦错误保持），显式 ValidateField 成功 → 清错。
	fbtReplaceField(t, tt, "字段", "ok")
	fiSettle(tt)
	if !tt.HasText("字段必填") {
		t.Fatal("改合法值后未显式校验前，失焦错误应保持")
	}
	if got := inst.ValidateField("字段"); got != "" {
		t.Fatalf("ValidateField(字段)=%q, want 空串", got)
	}
	fiSettle(tt)
	if tt.HasText("字段必填") || inst.GetFieldError("字段") != "" {
		t.Fatalf("显式成功应清掉旧失焦错误: shown=%v err=%q", tt.HasText("字段必填"), inst.GetFieldError("字段"))
	}

	// 再制造失焦错误（清空后失焦），改回合法值后 ValidateFields 成功也应清错。
	fbtReplaceField(t, tt, "字段", "")
	fbtClickBlank(tt, 320)
	fiSettle(tt)
	if !tt.HasText("字段必填") {
		t.Fatal("清空失焦后应再次显示错误")
	}
	fbtReplaceField(t, tt, "字段", "ok2")
	fiSettle(tt)
	if !tt.HasText("字段必填") {
		t.Fatal("显式校验前错误应仍在")
	}
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("ValidateFields()=%v, want nil", got)
	}
	fiSettle(tt)
	if tt.HasText("字段必填") || inst.GetFieldError("字段") != "" {
		t.Fatalf("ValidateFields 成功应清旧失焦错误: shown=%v err=%q", tt.HasText("字段必填"), inst.GetFieldError("字段"))
	}
}

// ResetFields：清快照/静音/显示回未触碰；不改应用值；之后聚焦改值不立即显示，
// 下次失焦或显式校验再显示；Reset 后可重新失焦。
func TestFormBlurResetFieldsSemantics(t *testing.T) {
	inst := ant.NewFormInstance()
	sig := ui.NewSignal("")
	tt := fiMount(t, 320, func() {
		ant.FormItem("字段", func() {
			ant.TextInput(sig, ant.Placeholder("字段输入"))
		}, ant.FormItemValueBinding(sig.Get, sig.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "字段必填"}))
	}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// 空值失焦 → 错误。
	fbtClickField(t, tt, "字段")
	fbtClickBlank(tt, 320)
	fiSettle(tt)
	if !tt.HasText("字段必填") || inst.GetFieldError("字段") != "字段必填" {
		t.Fatalf("初始失焦错误未建立: shown=%v err=%q", tt.HasText("字段必填"), inst.GetFieldError("字段"))
	}

	// ResetFields：清错/静音，不改应用值（仍为空）。
	inst.ResetFields()
	fiSettle(tt)
	if tt.HasText("字段必填") || inst.GetFieldError("字段") != "" {
		t.Fatalf("ResetFields 后应清错/快照: shown=%v err=%q", tt.HasText("字段必填"), inst.GetFieldError("字段"))
	}
	if sig.Peek() != "" {
		t.Fatalf("ResetFields 不应改应用值: sig=%q", sig.Peek())
	}
	if fa := fxField(t, tt, "字段"); fa.Invalid {
		t.Fatal("ResetFields 后字段不应 Invalid")
	}

	// Reset 后聚焦改合法值：不显示错误；失焦通过仍无错误。
	fbtReplaceField(t, tt, "字段", "abc")
	fiSettle(tt)
	if tt.HasText("字段必填") {
		t.Fatal("Reset 后聚焦中改值不应显示错误")
	}
	fbtClickBlank(tt, 320)
	fiSettle(tt)
	if tt.HasText("字段必填") || inst.GetFieldError("字段") != "" {
		t.Fatalf("Reset 后合法值失焦不应报错: shown=%v err=%q", tt.HasText("字段必填"), inst.GetFieldError("字段"))
	}

	// Reset 后聚焦清空成非法值：不立即显示；下次失焦重新显示。
	fbtReplaceField(t, tt, "字段", "")
	fiSettle(tt)
	if tt.HasText("字段必填") {
		t.Fatal("Reset 后聚焦中改为非法值不应即时显示")
	}
	fbtClickBlank(tt, 320)
	fiSettle(tt)
	if !tt.HasText("字段必填") || inst.GetFieldError("字段") != "字段必填" {
		t.Fatalf("Reset 后再次失焦应重新显示错误: shown=%v err=%q", tt.HasText("字段必填"), inst.GetFieldError("字段"))
	}

	// Reset 后显式 ValidateField 失败 → 立即显示（不依赖失焦）。
	inst.ResetFields()
	fiSettle(tt)
	if tt.HasText("字段必填") {
		t.Fatal("ResetFields 后错误应隐藏")
	}
	if got := inst.ValidateField("字段"); got != "字段必填" {
		t.Fatalf("Reset 后 ValidateField=%q, want 字段必填", got)
	}
	fiSettle(tt)
	if !tt.HasText("字段必填") || inst.GetFieldError("字段") != "字段必填" {
		t.Fatalf("Reset 后显式校验失败应显示: shown=%v err=%q", tt.HasText("字段必填"), inst.GetFieldError("字段"))
	}
}

// SetFieldValue / SetFieldsValue 只写值：不触发失焦/校验；写响应式信号也不在
// onBlur 模式即时校验/清错；已有错误保持到下次失焦或显式校验；GetFieldValue(s)
// 照常读到新值。
func TestFormBlurSetFieldValueDoesNotValidateOrClear(t *testing.T) {
	inst := ant.NewFormInstance()
	sig := ui.NewSignal("x")
	tt := fiMount(t, 320, func() {
		ant.FormItem("字段", func() {
			ant.TextInput(sig, ant.Placeholder("字段输入"))
		}, ant.FormItemValueBinding(sig.Get, sig.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "字段必填"}))
	}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// 未触碰时 SetFieldsValue 写成非法空值：不显示错误/不写快照。
	if got := inst.SetFieldsValue(map[string]string{"字段": ""}); !slices.Equal(got, []string{"字段"}) {
		t.Fatalf("SetFieldsValue()=%v, want [字段]", got)
	}
	fiSettle(tt)
	if sig.Peek() != "" {
		t.Fatalf("SetFieldsValue 后 sig=%q, want 空串", sig.Peek())
	}
	if got := inst.GetFieldValue("字段"); got != "" {
		t.Fatalf("SetFieldsValue 后 GetFieldValue=%q, want 空串", got)
	}
	if tt.HasText("字段必填") || inst.GetFieldError("字段") != "" {
		t.Fatalf("SetFieldsValue 不应触发表单校验: shown=%v err=%q", tt.HasText("字段必填"), inst.GetFieldError("字段"))
	}

	// 失焦触发校验 → 错误。
	fbtClickField(t, tt, "字段")
	fbtClickBlank(tt, 320)
	fiSettle(tt)
	if !tt.HasText("字段必填") || inst.GetFieldError("字段") != "字段必填" {
		t.Fatalf("失焦后应显示错误: shown=%v err=%q", tt.HasText("字段必填"), inst.GetFieldError("字段"))
	}

	// 写回合法值：不触发失焦/校验，旧错误与快照保持；GetFieldValue 读到新值。
	if !inst.SetFieldValue("字段", "ok") {
		t.Fatal("SetFieldValue(字段, ok) 应返回 true")
	}
	fiSettle(tt)
	if sig.Peek() != "ok" || inst.GetFieldValue("字段") != "ok" {
		t.Fatalf("SetFieldValue 后 sig=%q GetFieldValue=%q, want ok/ok", sig.Peek(), inst.GetFieldValue("字段"))
	}
	if !tt.HasText("字段必填") || inst.GetFieldError("字段") != "字段必填" {
		t.Fatalf("SetFieldValue 不应清除旧错误: shown=%v err=%q", tt.HasText("字段必填"), inst.GetFieldError("字段"))
	}

	// 聚焦状态下 SetFieldValue 改值：仍不即时校验/清错。
	fbtClickField(t, tt, "字段")
	inst.SetFieldValue("字段", "")
	fiSettle(tt)
	if tt.HasText("字段必填") == false || inst.GetFieldError("字段") != "字段必填" {
		t.Fatalf("聚焦中 SetFieldValue 不应即时校验/清错: shown=%v err=%q", tt.HasText("字段必填"), inst.GetFieldError("字段"))
	}
	inst.SetFieldValue("字段", "ok")
	fiSettle(tt)
	if !tt.HasText("字段必填") {
		t.Fatal("聚焦中 SetFieldValue 改为合法值也不应立即清旧错")
	}
	// 失焦才重算清除。
	fbtClickBlank(tt, 320)
	fiSettle(tt)
	if tt.HasText("字段必填") || inst.GetFieldError("字段") != "" {
		t.Fatalf("失焦重算后应清错: shown=%v err=%q", tt.HasText("字段必填"), inst.GetFieldError("字段"))
	}

	// 再写非法值：不自动出/写错误；显式 ValidateField 才显示。
	inst.SetFieldValue("字段", "")
	fiSettle(tt)
	if tt.HasText("字段必填") || inst.GetFieldError("字段") != "" {
		t.Fatalf("SetFieldValue 单独不应触发校验: shown=%v err=%q", tt.HasText("字段必填"), inst.GetFieldError("字段"))
	}
	if got := inst.ValidateField("字段"); got != "字段必填" {
		t.Fatalf("ValidateField=%q, want 字段必填", got)
	}
	fiSettle(tt)
	if !tt.HasText("字段必填") {
		t.Fatal("显式 ValidateField 后应显示错误")
	}
}

// Depends 只在失焦或显式校验/提交时读取依赖当前值；依赖字段值变化不自动重算本
// 字段；失焦时读取最新依赖；显式校验可清掉旧错。
func TestFormBlurDependsOnlyOnBlurOrExplicit(t *testing.T) {
	inst := ant.NewFormInstance()
	pass := ui.NewSignal("secret")
	confirm := ui.NewSignal("secret")
	tt := fiMount(t, 400, func() {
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
				}))
	}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// 初始一致：失焦无错。
	fbtClickField(t, tt, "确认密码")
	fbtClickBlank(tt, 400)
	fiSettle(tt)
	if tt.HasText("两次密码不一致") || inst.GetFieldError("确认密码") != "" {
		t.Fatalf("一致时失焦不应报错: shown=%v err=%q", tt.HasText("两次密码不一致"), inst.GetFieldError("确认密码"))
	}

	// 改依赖字段：不自动重算确认密码。
	if !inst.SetFieldValue("密码", "changed") {
		t.Fatal("SetFieldValue(密码, changed) 失败")
	}
	fiSettle(tt)
	if tt.HasText("两次密码不一致") || inst.GetFieldError("确认密码") != "" {
		t.Fatalf("依赖变化不应自动重算本字段: shown=%v err=%q", tt.HasText("两次密码不一致"), inst.GetFieldError("确认密码"))
	}

	// 确认密码失焦：读最新依赖 → 不一致错误。
	fbtClickField(t, tt, "确认密码")
	fbtClickBlank(tt, 400)
	fiSettle(tt)
	if !tt.HasText("两次密码不一致") || inst.GetFieldError("确认密码") != "两次密码不一致" {
		t.Fatalf("失焦时应读依赖当前值报错: shown=%v err=%q", tt.HasText("两次密码不一致"), inst.GetFieldError("确认密码"))
	}

	// 依赖改回一致：旧错误不自动清，快照保持。
	inst.SetFieldValue("密码", "secret")
	fiSettle(tt)
	if !tt.HasText("两次密码不一致") || inst.GetFieldError("确认密码") != "两次密码不一致" {
		t.Fatalf("依赖改回一致不应自动清错: shown=%v err=%q", tt.HasText("两次密码不一致"), inst.GetFieldError("确认密码"))
	}
	// 显式 ValidateField 读取最新依赖 → 清除旧错。
	if got := inst.ValidateField("确认密码"); got != "" {
		t.Fatalf("依赖一致时 ValidateField=%q, want 空串", got)
	}
	fiSettle(tt)
	if tt.HasText("两次密码不一致") || inst.GetFieldError("确认密码") != "" {
		t.Fatalf("显式校验通过应清错: shown=%v err=%q", tt.HasText("两次密码不一致"), inst.GetFieldError("确认密码"))
	}

	// 依赖再次变不一致：不自动出错；失焦才出错；显式 ValidateFields 可清。
	inst.SetFieldValue("密码", "changed")
	fiSettle(tt)
	if tt.HasText("两次密码不一致") {
		t.Fatal("依赖变化不应自动显示错误（即使此前显式校验过）")
	}
	fbtClickField(t, tt, "确认密码")
	fbtClickBlank(tt, 400)
	fiSettle(tt)
	if !tt.HasText("两次密码不一致") {
		t.Fatal("依赖不一致时失焦应显示错误")
	}
	inst.SetFieldValue("密码", "secret")
	fiSettle(tt)
	if !tt.HasText("两次密码不一致") {
		t.Fatal("旧失焦依赖错误应保持到显式校验")
	}
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("依赖恢复后 ValidateFields()=%v, want nil", got)
	}
	fiSettle(tt)
	if tt.HasText("两次密码不一致") {
		t.Fatal("ValidateFields 成功后应清除旧依赖错误")
	}
}

// 静态 FormItemErrorText 始终最高：失焦/显式校验的规则错误写入快照但不显示；
// ResetFields 不清静态错误；静态错误不拦截 Submit（规则通过时）。
func TestFormBlurStaticErrorTextPriority(t *testing.T) {
	inst := ant.NewFormInstance()
	sig := ui.NewSignal("")
	var finish, finishFailed int
	tt := fiMount(t, 420, func() {
		ant.FormItem("静态", func() {
			ant.TextInput(sig, ant.Placeholder("静态输入"))
		}, ant.FormItemErrorText("静态错误"), ant.FormItemValueBinding(sig.Get, sig.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "规则必填"}))
		ant.FormItem("纯静态", func() {}, ant.FormItemErrorText("纯静态错误"))
	}, ant.FormController(inst), ant.FormValidateTriggerOnBlur(),
		ant.FormOnFinish(func() { finish++ }),
		ant.FormOnFinishFailed(func() { finishFailed++ }))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	if !tt.HasText("静态错误") || !tt.HasText("纯静态错误") {
		t.Fatal("初始应显示静态错误文案")
	}
	if inst.GetFieldError("静态") != "" || inst.GetFieldError("纯静态") != "" {
		t.Fatalf("静态错误不应计入规则快照: %q / %q", inst.GetFieldError("静态"), inst.GetFieldError("纯静态"))
	}

	// 失焦：规则必填写入快照，但界面仍只显示静态错误（一次）。
	fbtClickField(t, tt, "静态")
	fbtClickBlank(tt, 420)
	fiSettle(tt)
	if !tt.HasText("静态错误") || fxTextCount(tt, "静态错误") != 1 {
		t.Fatalf("静态错误应仍显示一次: count=%d", fxTextCount(tt, "静态错误"))
	}
	if tt.HasText("规则必填") {
		t.Fatal("静态错误存在时不应显示规则错误文案")
	}
	if got := inst.GetFieldError("静态"); got != "规则必填" {
		t.Fatalf("失焦后规则快照=%q, want 规则必填", got)
	}

	// ResetFields：清快照但静态错误仍在、字段仍 Invalid。
	inst.ResetFields()
	fiSettle(tt)
	if !tt.HasText("静态错误") || inst.GetFieldError("静态") != "" {
		t.Fatalf("ResetFields 应清规则快照但保留静态错误: shown=%v err=%q",
			tt.HasText("静态错误"), inst.GetFieldError("静态"))
	}
	if fa := fxField(t, tt, "静态"); !fa.Invalid {
		t.Fatal("静态错误字段 ResetFields 后仍应 Invalid")
	}

	// 再失焦：规则快照重新写入；静态仍最高。
	fbtClickField(t, tt, "静态")
	fbtClickBlank(tt, 420)
	fiSettle(tt)
	if inst.GetFieldError("静态") != "规则必填" || tt.HasText("规则必填") {
		t.Fatalf("再次失焦: err=%q ruleShown=%v", inst.GetFieldError("静态"), tt.HasText("规则必填"))
	}
	// 规则填合法值 + 失焦：规则快照清空，静态错误仍显示；Submit 成功（纯静态不拦截）。
	fbtReplaceField(t, tt, "静态", "ok")
	fbtClickBlank(tt, 420)
	fiSettle(tt)
	if inst.GetFieldError("静态") != "" || !tt.HasText("静态错误") {
		t.Fatalf("合法值失焦后快照应清空、静态错误仍在: err=%q shown=%v", inst.GetFieldError("静态"), tt.HasText("静态错误"))
	}
	inst.Submit()
	if finish != 1 || finishFailed != 0 {
		t.Fatalf("静态错误不应拦截规则已通过的 Submit: finish=%d failed=%d", finish, finishFailed)
	}
}

// Select 浮层：打开/选择期间不触发失焦校验；关闭回到字段后再移走才校验；已有
// 错误在重新聚焦/打开/选择合法值时保留，移走后按当前值重算。
func TestFormBlurSelectOverlay(t *testing.T) {
	inst := ant.NewFormInstance()
	sel := ui.NewSignal("")
	note := ui.NewSignal("")
	tt := fiMount(t, 420, func() {
		ant.FormItem("城市", func() {
			ant.Select(sel, []string{"北京", "上海"}, ant.Placeholder("请选择城市"), ant.AriaLabel("城市下拉"))
		}, ant.FormItemValueBinding(sel.Get, sel.Set),
			ant.FormItemRules(ant.FormRule{
				Check: func(s string) bool { return s != "上海" }, Message: "不能选择上海",
			}))
		ant.FormItem("备注", func() {
			ant.TextInput(note, ant.Placeholder("备注输入"))
		})
	}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// 打开浮层：焦点进入浮层但仍在字段内部，不触发失焦校验。
	fbtClickFirstRole(t, tt, ui.RolePopUpButton)
	if tt.HasText("不能选择上海") {
		t.Fatal("打开 Select 浮层不应触发失焦校验")
	}
	// 选非法值：浮层内操作期间不触发；选完焦点回到触发器也不触发。
	fbtClickAccess(t, tt, ui.RoleListItem, "上海")
	if tt.HasText("不能选择上海") || inst.GetFieldError("城市") != "" {
		t.Fatalf("选择浮层选项期间不应触发失焦校验: shown=%v err=%q", tt.HasText("不能选择上海"), inst.GetFieldError("城市"))
	}
	if sel.Peek() != "上海" {
		t.Fatalf("选择后 sel=%q, want 上海", sel.Peek())
	}
	// 焦点移出到其它字段：触发失焦校验 → 错误。
	fbtClickField(t, tt, "备注")
	fiSettle(tt)
	if !tt.HasText("不能选择上海") || inst.GetFieldError("城市") != "不能选择上海" {
		t.Fatalf("关闭回字段后再移走应触发失焦校验: shown=%v err=%q",
			tt.HasText("不能选择上海"), inst.GetFieldError("城市"))
	}

	// 重新打开浮层：已有错误不清；改选合法值（未移走）错误保留；移走后清除。
	fbtClickFirstRole(t, tt, ui.RolePopUpButton)
	if !tt.HasText("不能选择上海") {
		t.Fatal("重新聚焦/打开 Select 浮层不应清除已有错误")
	}
	fbtClickAccess(t, tt, ui.RoleListItem, "北京")
	if !tt.HasText("不能选择上海") {
		t.Fatal("选择合法值但尚未移走时旧错误应保留")
	}
	if sel.Peek() != "北京" {
		t.Fatalf("改选后 sel=%q, want 北京", sel.Peek())
	}
	fbtClickField(t, tt, "备注")
	fiSettle(tt)
	if tt.HasText("不能选择上海") || inst.GetFieldError("城市") != "" {
		t.Fatalf("合法值移走后应清除错误: shown=%v err=%q", tt.HasText("不能选择上海"), inst.GetFieldError("城市"))
	}
}

// TreeSelect 浮层：同 Select，打开/在树内操作不触发，回到触发器后再移走才校验。
func TestFormBlurTreeSelectOverlay(t *testing.T) {
	inst := ant.NewFormInstance()
	sel := ui.NewSignal("")
	note := ui.NewSignal("")
	tt := fiMount(t, 420, func() {
		ant.FormItem("部门", func() {
			ant.TreeSelect(sel, []ant.TreeNode{{Key: "a", Label: "甲"}, {Key: "b", Label: "乙"}},
				ant.Placeholder("请选择部门"), ant.AriaLabel("部门下拉"))
		}, ant.FormItemValueBinding(sel.Get, sel.Set),
			ant.FormItemRules(ant.FormRule{
				Check: func(s string) bool { return s != "b" }, Message: "不能选择乙",
			}))
		ant.FormItem("备注", func() {
			ant.TextInput(note, ant.Placeholder("备注输入"))
		})
	}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	fbtClickFirstRole(t, tt, ui.RolePopUpButton)
	if tt.HasText("不能选择乙") {
		t.Fatal("打开 TreeSelect 浮层不应触发失焦校验")
	}
	fbtClickAccess(t, tt, ui.RoleTreeItem, "乙")
	if tt.HasText("不能选择乙") || inst.GetFieldError("部门") != "" {
		t.Fatalf("树内选择期间不应触发失焦校验: shown=%v err=%q", tt.HasText("不能选择乙"), inst.GetFieldError("部门"))
	}
	if sel.Peek() != "b" {
		t.Fatalf("选择后 sel=%q, want b", sel.Peek())
	}
	fbtClickField(t, tt, "备注")
	fiSettle(tt)
	if !tt.HasText("不能选择乙") || inst.GetFieldError("部门") != "不能选择乙" {
		t.Fatalf("TreeSelect 移走焦点后应校验: shown=%v err=%q", tt.HasText("不能选择乙"), inst.GetFieldError("部门"))
	}

	fbtClickFirstRole(t, tt, ui.RolePopUpButton)
	if !tt.HasText("不能选择乙") {
		t.Fatal("重新打开 TreeSelect 不应清除已有错误")
	}
	fbtClickAccess(t, tt, ui.RoleTreeItem, "甲")
	if !tt.HasText("不能选择乙") {
		t.Fatal("选择合法树节点但尚未移走时旧错误应保留")
	}
	fbtClickField(t, tt, "备注")
	fiSettle(tt)
	if tt.HasText("不能选择乙") || inst.GetFieldError("部门") != "" {
		t.Fatalf("合法树节点移走后应清除错误: shown=%v err=%q", tt.HasText("不能选择乙"), inst.GetFieldError("部门"))
	}
}

// TreeSelectShowSearch 的提交由独立 commit 关闭浮层：选择后任何瞬时失焦
// 都不得触发 onBlur 校验，焦点必须回到搜索输入框而不是落到空焦点。
func TestFormBlurTreeSelectShowSearchOverlay(t *testing.T) {
	inst := ant.NewFormInstance()
	sel := ui.NewSignal("")
	note := ui.NewSignal("")
	tt := fiMount(t, 420, func() {
		ant.FormItem("部门", func() {
			ant.TreeSelect(sel, []ant.TreeNode{{Key: "a", Label: "甲"}, {Key: "b", Label: "乙"}},
				ant.TreeSelectShowSearch(), ant.Placeholder("请选择部门"), ant.AriaLabel("部门搜索"))
		}, ant.FormItemValueBinding(sel.Get, sel.Set),
			ant.FormItemRules(ant.FormRule{
				Check: func(s string) bool { return s != "b" }, Message: "不能选择乙",
			}))
		ant.FormItem("备注", func() {
			ant.TextInput(note, ant.Placeholder("备注输入"))
		})
	}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	fbtClickAccess(t, tt, ui.RoleComboBox, "部门搜索")
	if tt.HasText("不能选择乙") || inst.GetFieldError("部门") != "" {
		t.Fatal("打开 ShowSearch 浮层不应触发失焦校验")
	}
	fbtClickAccess(t, tt, ui.RoleTreeItem, "乙")
	if tt.HasText("不能选择乙") || inst.GetFieldError("部门") != "" {
		t.Fatalf("ShowSearch 树内选择期间不应触发失焦校验: shown=%v err=%q",
			tt.HasText("不能选择乙"), inst.GetFieldError("部门"))
	}
	if sel.Peek() != "b" {
		t.Fatalf("ShowSearch 选择后 sel=%q, want b", sel.Peek())
	}
	if inp, ok := tt.AccessByRole(ui.RoleComboBox, "部门搜索"); !ok || !inp.Focused {
		t.Fatalf("ShowSearch 提交后焦点应回到搜索输入框: ok=%v info=%+v", ok, inp)
	}
	fbtClickField(t, tt, "备注")
	fiSettle(tt)
	if !tt.HasText("不能选择乙") || inst.GetFieldError("部门") != "不能选择乙" {
		t.Fatalf("ShowSearch 关闭回字段后再移走应触发校验: shown=%v err=%q",
			tt.HasText("不能选择乙"), inst.GetFieldError("部门"))
	}
}

// Cascader 叶节点点击（以及键盘 commitAt）关闭浮层时同样先归回触发器焦点：
// 选择期间不触发 onBlur，移走焦点后才校验。
func TestFormBlurCascaderOverlay(t *testing.T) {
	inst := ant.NewFormInstance()
	path := ui.NewSignalFunc([]string(nil), slices.Equal)
	note := ui.NewSignal("")
	tt := fiMount(t, 500, func() {
		ant.FormItem("地区", func() {
			ant.Cascader(path, []ant.CascaderNode{
				{Label: "浙江", Children: []ant.CascaderNode{{Label: "杭州"}, {Label: "宁波"}}},
			}, ant.Placeholder("请选择地区"), ant.AriaLabel("地区下拉"))
		}, ant.FormItemValueBinding(
			func() string { return strings.Join(path.Peek(), "/") },
			func(string) {}),
			ant.FormItemRules(ant.FormRule{
				Check: func(s string) bool { return s != "浙江/杭州" }, Message: "不能选杭州",
			}))
		ant.FormItem("备注", func() {
			ant.TextInput(note, ant.Placeholder("备注输入"))
		})
	}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	fbtClickAccess(t, tt, ui.RolePopUpButton, "地区下拉")
	if tt.HasText("不能选杭州") || inst.GetFieldError("地区") != "" {
		t.Fatal("打开 Cascader 浮层不应触发失焦校验")
	}
	if err := tt.Click("浙江"); err != nil {
		t.Fatalf("点击一级选项失败: %v", err)
	}
	tt.Frame()
	if err := tt.Click("杭州"); err != nil {
		t.Fatalf("点击叶子选项失败: %v", err)
	}
	tt.Frame()
	if got := strings.Join(path.Peek(), "/"); got != "浙江/杭州" {
		t.Fatalf("Cascader 选择后 path=%q, want 浙江/杭州", got)
	}
	if tt.HasText("不能选杭州") || inst.GetFieldError("地区") != "" {
		t.Fatalf("Cascader 叶子选择期间不应触发失焦校验: shown=%v err=%q",
			tt.HasText("不能选杭州"), inst.GetFieldError("地区"))
	}
	if trigger, ok := tt.AccessByRole(ui.RolePopUpButton, "地区下拉"); !ok || !trigger.Focused {
		t.Fatalf("Cascader 提交后焦点应回到触发器: ok=%v info=%+v", ok, trigger)
	}
	fbtClickField(t, tt, "备注")
	fiSettle(tt)
	if !tt.HasText("不能选杭州") || inst.GetFieldError("地区") != "不能选杭州" {
		t.Fatalf("Cascader 关闭回触发器后再移走应触发校验: shown=%v err=%q",
			tt.HasText("不能选杭州"), inst.GetFieldError("地区"))
	}
}

// TimeInput 选择分钟提交关闭后，把焦点交回首个时间分段（而非时钟按钮）；
// 面板内的失焦瞬态不触发 onBlur，移走焦点后才校验。
func TestFormBlurTimeInputOverlay(t *testing.T) {
	inst := ant.NewFormInstance()
	tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
	note := ui.NewSignal("")
	tt := fiMount(t, 580, func() {
		ant.FormItem("时间", func() {
			ant.TimeInput(tm, ant.AriaLabel("开始时间"))
		}, ant.FormItemValueBinding(
			func() string { return tm.Peek().Format("15:04") },
			func(string) {}),
			ant.FormItemRules(ant.FormRule{
				Check: func(s string) bool { return s != "14:31" }, Message: "不能选 31 分",
			}))
		ant.FormItem("备注", func() {
			ant.TextInput(note, ant.Placeholder("备注输入"))
		})
	}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	tixOpenPanel(t, tt, "开始时间")
	if tt.HasText("不能选 31 分") || inst.GetFieldError("时间") != "" {
		t.Fatal("打开 TimeInput 浮层不应触发失焦校验")
	}
	mm := tixCol(t, tt, "MM")
	o31, ok := tixOpt(tt, mm, "31")
	if !ok {
		t.Fatal("面板中未找到分钟 31")
	}
	tt.ClickAt(fxCenterOf(o31))
	tt.Frame()
	tixWait(tt)
	if got := tm.Peek().Format("15:04"); got != "14:31" {
		t.Fatalf("点分钟 31 后 tm=%s, want 14:31", got)
	}
	if tt.HasText("不能选 31 分") || inst.GetFieldError("时间") != "" {
		t.Fatalf("TimeInput 选择期间不应触发失焦校验: shown=%v err=%q",
			tt.HasText("不能选 31 分"), inst.GetFieldError("时间"))
	}
	if clock, ok := tt.AccessByRole(ui.RoleButton, "开始时间"); ok && clock.Focused {
		t.Fatal("TimeInput 提交后焦点不应留在时钟按钮")
	}
	focusedField := false
	for _, a := range tt.AccessAll() {
		if a.Focused && a.Role != ui.RoleButton {
			focusedField = true
			break
		}
	}
	if !focusedField {
		t.Fatal("TimeInput 提交后焦点应回到时间分段")
	}
	fbtClickField(t, tt, "备注")
	fiSettle(tt)
	if !tt.HasText("不能选 31 分") || inst.GetFieldError("时间") != "不能选 31 分" {
		t.Fatalf("TimeInput 关闭回分段后再移走应触发校验: shown=%v err=%q",
			tt.HasText("不能选 31 分"), inst.GetFieldError("时间"))
	}
}

// TimeInputNeedConfirm 的「确定」/「取消」从面板按钮关闭后，都要把焦点交回
// 时间分段；未确认的草稿不改值。只有之后真的移走焦点才触发 onBlur 校验。
func TestFormBlurTimeInputNeedConfirmOverlay(t *testing.T) {
	for _, tc := range []struct {
		name         string
		button       string
		invalidValue string
	}{
		{name: "confirm", button: "确定", invalidValue: "14:31"},
		{name: "cancel", button: "取消", invalidValue: "14:30"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			inst := ant.NewFormInstance()
			tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
			note := ui.NewSignal("")
			msg := "不能选 " + tc.invalidValue
			tt := fiMount(t, 580, func() {
				ant.FormItem("时间", func() {
					ant.TimeInput(tm, ant.AriaLabel("开始时间"), ant.TimeInputNeedConfirm())
				}, ant.FormItemValueBinding(
					func() string { return tm.Peek().Format("15:04") },
					func(string) {}),
					ant.FormItemRules(ant.FormRule{
						Check: func(s string) bool { return s != tc.invalidValue }, Message: msg,
					}))
				ant.FormItem("备注", func() {
					ant.TextInput(note, ant.Placeholder("备注输入"))
				})
			}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
			defer tt.Close()
			tt.SetLocale("zh-Hans")
			tt.Frame()

			tixOpenPanel(t, tt, "开始时间")
			mtiClick(t, tt, "MM", "31")
			mtiClickButton(t, tt, tc.button)
			tixWait(tt)
			if got := tm.Peek().Format("15:04"); got != tc.invalidValue {
				t.Fatalf("%s 后 tm=%s, want %s", tc.button, got, tc.invalidValue)
			}
			if tt.HasText(msg) || inst.GetFieldError("时间") != "" {
				t.Fatalf("%s 关闭面板不应触发失焦校验: shown=%v err=%q",
					tc.button, tt.HasText(msg), inst.GetFieldError("时间"))
			}
			focusedStepper := false
			for _, a := range tt.AccessAll() {
				if a.Role == ui.RoleStepper && a.Focused {
					focusedStepper = true
					break
				}
			}
			if !focusedStepper {
				t.Fatalf("%s 关闭后焦点应回到时间分段", tc.button)
			}
			fbtClickField(t, tt, "备注")
			fiSettle(tt)
			if !tt.HasText(msg) || inst.GetFieldError("时间") != msg {
				t.Fatalf("%s 后移走焦点应触发校验: shown=%v err=%q",
					tc.button, tt.HasText(msg), inst.GetFieldError("时间"))
			}
		})
	}
}

// 「此刻」按钮与面板内 Esc 也是从面板关闭的路径：同样不误触失焦校验，
// 焦点回到时间分段；之后真正移走才按当前值校验。
func TestFormBlurTimeInputDismissalPaths(t *testing.T) {
	for _, tc := range []struct {
		name   string
		opts   []ant.ControlOption
		action func(t *testing.T, tt *ui.Tester)
	}{
		{
			name: "show-now",
			opts: []ant.ControlOption{ant.TimeInputShowNow()},
			action: func(t *testing.T, tt *ui.Tester) {
				t.Helper()
				mtiClickButton(t, tt, "此刻")
				tixWait(tt)
			},
		},
		{
			name: "escape",
			action: func(t *testing.T, tt *ui.Tester) {
				t.Helper()
				tt.Key(0, ui.KeyEscape)
				tt.Frame()
				tixWait(tt)
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			inst := ant.NewFormInstance()
			tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
			note := ui.NewSignal("")
			const msg = "时间不合法"
			tt := fiMount(t, 580, func() {
				opts := append([]ant.ControlOption{ant.AriaLabel("开始时间")}, tc.opts...)
				ant.FormItem("时间", func() {
					ant.TimeInput(tm, opts...)
				}, ant.FormItemValueBinding(
					func() string { return tm.Peek().Format("15:04") },
					func(string) {}),
					ant.FormItemRules(ant.FormRule{
						Check: func(string) bool { return false }, Message: msg,
					}))
				ant.FormItem("备注", func() {
					ant.TextInput(note, ant.Placeholder("备注输入"))
				})
			}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
			defer tt.Close()
			tt.SetLocale("zh-Hans")
			tt.Frame()

			tixOpenPanel(t, tt, "开始时间")
			tc.action(t, tt)
			if tt.HasText(msg) || inst.GetFieldError("时间") != "" {
				t.Fatalf("%s 关闭面板不应触发失焦校验: shown=%v err=%q",
					tc.name, tt.HasText(msg), inst.GetFieldError("时间"))
			}
			focusedStepper := false
			for _, a := range tt.AccessAll() {
				if a.Role == ui.RoleStepper && a.Focused {
					focusedStepper = true
					break
				}
			}
			if !focusedStepper {
				t.Fatalf("%s 关闭后焦点应回到时间分段", tc.name)
			}
			fbtClickField(t, tt, "备注")
			fiSettle(tt)
			if !tt.HasText(msg) || inst.GetFieldError("时间") != msg {
				t.Fatalf("%s 关闭回字段后再移走应触发校验: shown=%v err=%q",
					tc.name, tt.HasText(msg), inst.GetFieldError("时间"))
			}
		})
	}
}

// Select 的 Escape 路径不经过选项 OnClick：焦点在选项上时按 Esc 仍须先回
// 触发器再关闭，关闭后不误校验，之后真正移走才校验。
func TestFormBlurSelectEscapeFromOption(t *testing.T) {
	inst := ant.NewFormInstance()
	sel := ui.NewSignal("上海")
	note := ui.NewSignal("")
	tt := fiMount(t, 360, func() {
		ant.FormItem("城市", func() {
			ant.Select(sel, []string{"北京", "上海"}, ant.Placeholder("请选择城市"), ant.AriaLabel("城市下拉"))
		}, ant.FormItemValueBinding(sel.Get, sel.Set),
			ant.FormItemRules(ant.FormRule{Check: func(string) bool { return false }, Message: "不应失焦"}))
		ant.FormItem("备注", func() {
			ant.TextInput(note, ant.Placeholder("备注输入"))
		})
	}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	fbtClickAccess(t, tt, ui.RolePopUpButton, "城市下拉")
	if option, ok := tt.AccessByRole(ui.RoleListItem, "上海"); !ok || !option.Focused {
		t.Fatalf("前置条件：Select 打开后焦点应在已选项上，ok=%v option=%+v", ok, option)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	uiuxSelSettle(tt)
	fiSettle(tt)
	if tt.HasText("不应失焦") || inst.GetFieldError("城市") != "" {
		t.Fatalf("Esc 从选项关闭 Select 时误触失焦校验: shown=%v err=%q",
			tt.HasText("不应失焦"), inst.GetFieldError("城市"))
	}
	if trigger, ok := tt.AccessByRole(ui.RolePopUpButton, "城市下拉"); !ok || !trigger.Focused {
		t.Fatalf("Select Esc 后焦点未回触发器: ok=%v info=%+v", ok, trigger)
	}
	fbtClickField(t, tt, "备注")
	fiSettle(tt)
	if !tt.HasText("不应失焦") || inst.GetFieldError("城市") != "不应失焦" {
		t.Fatalf("Select Esc 回触发器后再移走应校验: shown=%v err=%q",
			tt.HasText("不应失焦"), inst.GetFieldError("城市"))
	}
}

// TreeSelect / TreeSelectShowSearch 在树内获焦后按 Esc：不经过 commit 也要
// 先归回触发器/搜索框再关闭，不误触失焦校验。
func TestFormBlurTreeSelectEscapeFromTree(t *testing.T) {
	for _, tc := range []struct {
		name   string
		search bool
	}{
		{name: "plain"},
		{name: "show-search", search: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			inst := ant.NewFormInstance()
			sel := ui.NewSignal("a")
			note := ui.NewSignal("")
			tt := fiMount(t, 420, func() {
				ant.FormItem("部门", func() {
					opts := []ant.ControlOption{
						ant.Placeholder("请选择部门"),
					}
					if tc.search {
						opts = append(opts, ant.TreeSelectShowSearch(), ant.AriaLabel("部门搜索"))
					} else {
						opts = append(opts, ant.AriaLabel("部门下拉"))
					}
					ant.TreeSelect(sel, []ant.TreeNode{{Key: "a", Label: "甲"}, {Key: "b", Label: "乙"}}, opts...)
				}, ant.FormItemValueBinding(sel.Get, sel.Set),
					ant.FormItemRules(ant.FormRule{Check: func(string) bool { return false }, Message: "不应失焦"}))
				ant.FormItem("备注", func() {
					ant.TextInput(note, ant.Placeholder("备注输入"))
				})
			}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
			defer tt.Close()
			tt.SetLocale("zh-Hans")
			tt.Frame()

			triggerName, triggerRole := "部门下拉", ui.RolePopUpButton
			if tc.search {
				triggerName, triggerRole = "部门搜索", ui.RoleComboBox
			}
			fbtClickAccess(t, tt, triggerRole, triggerName)
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			if !tssTreeFocused(tt) {
				t.Fatal("前置条件：Tab 后焦点应在树内")
			}
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			uiuxSelSettle(tt)
			fiSettle(tt)
			if tt.HasText("不应失焦") || inst.GetFieldError("部门") != "" {
				t.Fatalf("Esc 从树内关闭 TreeSelect 时误触失焦校验: shown=%v err=%q",
					tt.HasText("不应失焦"), inst.GetFieldError("部门"))
			}
			if trigger, ok := tt.AccessByRole(triggerRole, triggerName); !ok || !trigger.Focused {
				t.Fatalf("TreeSelect Esc 后焦点未回字段: ok=%v info=%+v", ok, trigger)
			}
			fbtClickField(t, tt, "备注")
			fiSettle(tt)
			if !tt.HasText("不应失焦") || inst.GetFieldError("部门") != "不应失焦" {
				t.Fatalf("TreeSelect Esc 回字段后再移走应校验: shown=%v err=%q",
					tt.HasText("不应失焦"), inst.GetFieldError("部门"))
			}
		})
	}
}

// Cascader 点击分支后焦点留在列项上，Esc 不经过 commitAt：同样应先回触发器
// 再关闭，不误触失焦校验。
func TestFormBlurCascaderEscapeAfterBranch(t *testing.T) {
	inst := ant.NewFormInstance()
	path := ui.NewSignalFunc([]string{"浙江", "杭州"}, slices.Equal)
	note := ui.NewSignal("")
	tt := fiMount(t, 500, func() {
		ant.FormItem("地区", func() {
			ant.Cascader(path, []ant.CascaderNode{
				{Label: "浙江", Children: []ant.CascaderNode{{Label: "杭州"}, {Label: "宁波"}}},
			}, ant.Placeholder("请选择地区"), ant.AriaLabel("地区下拉"))
		}, ant.FormItemValueBinding(
			func() string { return strings.Join(path.Peek(), "/") },
			func(string) {}),
			ant.FormItemRules(ant.FormRule{Check: func(string) bool { return false }, Message: "不应失焦"}))
		ant.FormItem("备注", func() {
			ant.TextInput(note, ant.Placeholder("备注输入"))
		})
	}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	fbtClickAccess(t, tt, ui.RolePopUpButton, "地区下拉")
	if err := tt.Click("浙江"); err != nil {
		t.Fatalf("点击一级选项失败: %v", err)
	}
	tt.Frame()
	focused := ""
	for _, a := range tt.AccessAll() {
		if a.Focused {
			focused = a.Name
			break
		}
	}
	if focused != "浙江" {
		t.Fatalf("前置条件：点击分支后焦点应在该选项上，实际 %q", focused)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	uiuxSelSettle(tt)
	fiSettle(tt)
	if tt.HasText("不应失焦") || inst.GetFieldError("地区") != "" {
		t.Fatalf("Esc 从已下钻选项关闭 Cascader 时误触失焦校验: shown=%v err=%q",
			tt.HasText("不应失焦"), inst.GetFieldError("地区"))
	}
	if trigger, ok := tt.AccessByRole(ui.RolePopUpButton, "地区下拉"); !ok || !trigger.Focused {
		t.Fatalf("Cascader Esc 后焦点未回触发器: ok=%v info=%+v", ok, trigger)
	}
	fbtClickField(t, tt, "备注")
	fiSettle(tt)
	if !tt.HasText("不应失焦") || inst.GetFieldError("地区") != "不应失焦" {
		t.Fatalf("Cascader Esc 回触发器后再移走应校验: shown=%v err=%q",
			tt.HasText("不应失焦"), inst.GetFieldError("地区"))
	}
}

// TimeInput 有页脚时，焦点在「此刻 / 取消 / 确定」按钮上按 Esc 也要归回
// 时间分段再关闭；NeedConfirm 下丢弃草稿，不误触失焦校验。
func TestFormBlurTimeInputEscapeFromFooter(t *testing.T) {
	for _, button := range []string{"此刻", "取消", "确定"} {
		t.Run(button, func(t *testing.T) {
			inst := ant.NewFormInstance()
			tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
			note := ui.NewSignal("")
			changed := 0
			tt := fiMount(t, 580, func() {
				ant.FormItem("时间", func() {
					ant.TimeInput(tm, ant.AriaLabel("开始时间"), ant.TimeInputNeedConfirm(), ant.TimeInputShowNow(),
						ant.OnChange(func() { changed++ }))
				}, ant.FormItemValueBinding(
					func() string { return tm.Peek().Format("15:04") },
					func(string) {}),
					ant.FormItemRules(ant.FormRule{Check: func(string) bool { return false }, Message: "不应失焦"}))
				ant.FormItem("备注", func() {
					ant.TextInput(note, ant.Placeholder("备注输入"))
				})
			}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
			defer tt.Close()
			tt.SetLocale("zh-Hans")
			tt.Frame()

			tixOpenPanel(t, tt, "开始时间")
			// 先改草稿到 14:31 再 Tab 到页脚按钮：Esc 时必须丢弃草稿。
			mtiClick(t, tt, "MM", "31")
			if got := tm.Peek().Format("15:04"); got != "14:30" || changed != 0 {
				t.Fatalf("改草稿不应写回：tm=%s changed=%d", got, changed)
			}
			mtiTabTo(t, tt, button)
			if b, ok := tt.AccessByRole(ui.RoleButton, button); !ok || !b.Focused {
				t.Fatalf("前置条件：焦点应在页脚按钮 %q 上", button)
			}
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			tixWait(tt)
			fiSettle(tt)
			if tt.HasText("不应失焦") || inst.GetFieldError("时间") != "" {
				t.Fatalf("Esc 从页脚 %s 关闭 TimeInput 时误触失焦校验: shown=%v err=%q",
					button, tt.HasText("不应失焦"), inst.GetFieldError("时间"))
			}
			focusedStepper := false
			for _, a := range tt.AccessAll() {
				if a.Role == ui.RoleStepper && a.Focused {
					focusedStepper = true
					break
				}
			}
			if !focusedStepper {
				t.Fatalf("TimeInput 页脚 %s 上 Esc 后焦点未回时间分段", button)
			}
			if got := tm.Peek().Format("15:04"); got != "14:30" || changed != 0 {
				t.Fatalf("页脚 %s 上 Esc 后草稿应丢弃：tm=%s changed=%d", button, got, changed)
			}
			tixOpenPanel(t, tt, "开始时间")
			mtiSel(t, tt, "HH", "14", true)
			mtiSel(t, tt, "MM", "30", true)
			tixCloseByClock(t, tt, "开始时间")
			fbtClickField(t, tt, "备注")
			fiSettle(tt)
			if !tt.HasText("不应失焦") || inst.GetFieldError("时间") != "不应失焦" {
				t.Fatalf("TimeInput 页脚 Esc 回分段后再移走应校验: shown=%v err=%q",
					tt.HasText("不应失焦"), inst.GetFieldError("时间"))
			}
		})
	}
}

// TimeInputUse12Hours 的自绘字段也应归回首段（自定义字段的 Focus 不在
// Element 上）；12 小时面板末列 AM/PM 提交关闭时同样不误触失焦校验。
func TestFormBlurTimeInput12HourOverlay(t *testing.T) {
	inst := ant.NewFormInstance()
	tm := ui.NewSignal(time.Date(2026, 11, 27, 14, 30, 0, 0, time.Local))
	note := ui.NewSignal("")
	tt := fiMount(t, 580, func() {
		ant.FormItem("时间", func() {
			ant.TimeInput(tm, ant.AriaLabel("开始时间"), ant.TimeInputUse12Hours())
		}, ant.FormItemValueBinding(
			func() string { return tm.Peek().Format("15:04") },
			func(string) {}),
			ant.FormItemRules(ant.FormRule{
				Check: func(s string) bool { return s != "14:31" }, Message: "不能选 31 分",
			}))
		ant.FormItem("备注", func() {
			ant.TextInput(note, ant.Placeholder("备注输入"))
		})
	}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	tixOpenPanel(t, tt, "开始时间")
	mtiClick(t, tt, "MM", "31")
	if tt.HasText("不能选 31 分") || inst.GetFieldError("时间") != "" {
		t.Fatal("12 小时面板选分钟未到末列，不应关闭或校验")
	}
	mtiClick(t, tt, "AM/PM", "下午")
	tixWait(tt)
	if got := tm.Peek().Format("15:04"); got != "14:31" {
		t.Fatalf("12 小时面板提交后 tm=%s, want 14:31", got)
	}
	if tt.HasText("不能选 31 分") || inst.GetFieldError("时间") != "" {
		t.Fatalf("12 小时面板提交不应触发失焦校验: shown=%v err=%q",
			tt.HasText("不能选 31 分"), inst.GetFieldError("时间"))
	}
	focusedStepper := false
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleStepper && a.Focused {
			focusedStepper = true
			break
		}
	}
	if !focusedStepper {
		t.Fatal("12 小时面板提交后焦点应回到小时段")
	}
	fbtClickField(t, tt, "备注")
	fiSettle(tt)
	if !tt.HasText("不能选 31 分") || inst.GetFieldError("时间") != "不能选 31 分" {
		t.Fatalf("12 小时面板关闭回字段后再移走应触发校验: shown=%v err=%q",
			tt.HasText("不能选 31 分"), inst.GetFieldError("时间"))
	}
}

// 焦点路径：点击 FormItemHelp 文本（runEl 外）/Tab 到其它字段/点击空白/窗口失焦
// 都触发失焦校验；Disabled 字段不可聚焦，不会误触发自己的失焦校验。
func TestFormBlurHelpTabDisabledAndWindowBlur(t *testing.T) {
	inst := ant.NewFormInstance()
	sigA, sigB, sigDis := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
	tt := fiMount(t, 420, func() {
		ant.FormItem("甲", func() {
			ant.TextInput(sigA, ant.Placeholder("甲输入"))
		}, ant.FormItemValueBinding(sigA.Get, sigA.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "甲必填"}), ant.FormItemHelp("帮助甲"))
		ant.FormItem("乙", func() {
			ant.TextInput(sigB, ant.Placeholder("乙输入"))
		}, ant.FormItemValueBinding(sigB.Get, sigB.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "乙必填"}))
		ant.FormItem("禁用", func() {
			ant.TextInput(sigDis, ant.Placeholder("禁用输入"), ant.Disabled(true))
		}, ant.FormItemValueBinding(sigDis.Get, sigDis.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "禁用必填"}))
	}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// 1) 输入 -> 点击 FormItemHelp 文本（runEl 外）：焦点离开字段，触发校验。
	fbtClickField(t, tt, "甲")
	helpRect, ok := tt.Find("帮助甲")
	if !ok {
		t.Fatal("未找到帮助文本 帮助甲")
	}
	tt.ClickAt(ui.Point{X: helpRect.X + helpRect.W/2, Y: helpRect.Y + helpRect.H/2})
	fiSettle(tt)
	if !tt.HasText("甲必填") || inst.GetFieldError("甲") != "甲必填" {
		t.Fatalf("从输入移到 FormItemHelp 应触发失焦校验: shown=%v err=%q",
			tt.HasText("甲必填"), inst.GetFieldError("甲"))
	}

	// 2) Tab 从甲移到乙：甲的失焦触发，乙刚获焦不触发。
	inst.ResetFields()
	fiSettle(tt)
	fbtClickField(t, tt, "甲")
	tt.Key(0, ui.KeyTab)
	fiSettle(tt)
	if !tt.HasText("甲必填") {
		t.Fatal("Tab 移出甲应触发甲失焦校验")
	}
	if tt.HasText("乙必填") {
		t.Fatal("Tab 刚移到乙不应触发乙失焦校验")
	}
	if got := inst.GetFieldError("甲"); got != "甲必填" {
		t.Fatalf("Tab 后 GetFieldError(甲)=%q", got)
	}

	// 3) 清掉既有状态/焦点（点空白让乙失焦，再 Reset），点击 Disabled 字段：
	// 它不可聚焦也不会失焦，不误触发自己的必填校验。
	fbtClickBlank(tt, 420)
	inst.ResetFields()
	fiSettle(tt)
	dis := fxField(t, tt, "禁用")
	tt.ClickAt(ui.Point{X: dis.Bounds.X + dis.Bounds.W/2, Y: dis.Bounds.Y + dis.Bounds.H/2})
	fiSettle(tt)
	if tt.HasText("禁用必填") || inst.GetFieldError("禁用") != "" {
		t.Fatalf("Disabled 字段不应因点击而失焦校验: shown=%v err=%q",
			tt.HasText("禁用必填"), inst.GetFieldError("禁用"))
	}
	if tt.HasText("甲必填") || tt.HasText("乙必填") {
		t.Fatal("未聚焦任何字段时点击 Disabled 字段不应触发其它字段校验")
	}

	// 4) 窗口失焦：字段持有焦点时窗口失去键盘焦点也按 leave 校验。
	fbtClickField(t, tt, "甲")
	tt.SetFocused(false)
	fiSettle(tt)
	if !tt.HasText("甲必填") {
		t.Fatal("窗口失焦应触发当前字段的失焦校验")
	}
	tt.SetFocused(true)
	inst.ResetFields()
	fiSettle(tt)
	if tt.HasText("甲必填") {
		t.Fatal("ResetFields 后应清错")
	}
}

// 重复 label 共享槽：失焦验证与显式 ValidateField 同样按 label 校验当前活动
// （最后注册）的规则/求值器；较早被遮蔽注册的失焦不会用自己的规则覆盖共享
// 快照；错误只显示在最后活动 FormItem 上；ResetFields 共享清除。
func TestFormBlurDuplicateLabelSharedSlot(t *testing.T) {
	inst := ant.NewFormInstance()
	sigA, sigB := ui.NewSignal(""), ui.NewSignal("")
	tt := fiMount(t, 420, func() {
		ant.FormItem("重名", func() {
			ant.TextInput(sigA, ant.Placeholder("第一个重名输入"))
		}, ant.FormItemValueBinding(sigA.Get, sigA.Set),
			ant.FormItemRules(ant.FormRule{
				Check: func(string) bool { return true }, Message: "第一条规则",
			}))
		ant.FormItem("重名", func() {
			ant.TextInput(sigB, ant.Placeholder("第二个重名输入"))
		}, ant.FormItemValueBinding(sigB.Get, sigB.Set),
			ant.FormItemRules(ant.FormRule{
				Required: true, Message: "第二条规则",
			}))
	}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	fields := fbtFields(t, tt, "重名")
	if len(fields) != 2 {
		t.Fatalf("重复 label 字段数=%d, want 2", len(fields))
	}

	// 失焦最后注册的字段 → 只显示一次其规则错误（第二条规则）。
	tt.ClickAt(ui.Point{X: fields[1].Bounds.X + fields[1].Bounds.W/2, Y: fields[1].Bounds.Y + fields[1].Bounds.H/2})
	fbtClickBlank(tt, 420)
	fiSettle(tt)
	if !tt.HasText("第二条规则") || fxTextCount(tt, "第二条规则") != 1 {
		t.Fatalf("最后注册字段失焦应显示一次第二条规则: count=%d", fxTextCount(tt, "第二条规则"))
	}
	if tt.HasText("第一条规则") {
		t.Fatal("较早注册的 FormItem 不应显示共享快照错误")
	}
	if inst.GetFieldError("重名") != "第二条规则" {
		t.Fatalf("重复 label GetFieldError=%q, want 第二条规则", inst.GetFieldError("重名"))
	}
	fields = fbtFields(t, tt, "重名")
	if fields[0].Invalid {
		t.Fatal("较早被遮蔽的 FormItem 不应 Invalid")
	}
	if !fields[1].Invalid {
		t.Fatal("最后活动 FormItem 应 Invalid")
	}

	// ResetFields 共享清除。
	inst.ResetFields()
	fiSettle(tt)
	if tt.HasText("第二条规则") || inst.GetFieldError("重名") != "" {
		t.Fatalf("ResetFields 后共享错误应清除: shown=%v err=%q", tt.HasText("第二条规则"), inst.GetFieldError("重名"))
	}

	// 失焦较早被遮蔽的字段：仍校验 label 当前活动（最后注册）的规则，而不是
	// 较早注册自己的规则；错误显示在最后活动 FormItem 上，第一条规则从不出现。
	fields = fbtFields(t, tt, "重名")
	tt.ClickAt(ui.Point{X: fields[0].Bounds.X + fields[0].Bounds.W/2, Y: fields[0].Bounds.Y + fields[0].Bounds.H/2})
	fbtClickBlank(tt, 420)
	fiSettle(tt)
	if !tt.HasText("第二条规则") || fxTextCount(tt, "第二条规则") != 1 {
		t.Fatalf("较早注册字段失焦应触发共享槽按活动规则校验: count=%d", fxTextCount(tt, "第二条规则"))
	}
	if tt.HasText("第一条规则") {
		t.Fatal("被遮蔽注册的失焦不应使用自己的规则覆盖共享快照")
	}
	if inst.GetFieldError("重名") != "第二条规则" {
		t.Fatalf("较早注册字段失焦后 GetFieldError=%q, want 第二条规则", inst.GetFieldError("重名"))
	}
	fields = fbtFields(t, tt, "重名")
	if fields[0].Invalid || !fields[1].Invalid {
		t.Fatalf("共享错误只应显示在最后活动 FormItem: first.Invalid=%v second.Invalid=%v",
			fields[0].Invalid, fields[1].Invalid)
	}
}

// Dynamic 重建 FormItem：保留共享失焦错误快照（新 FormItem 立即可见），新失焦
// 可以重算清除；值变化在聚焦中仍不清错。
func TestFormBlurDynamicRebuildKeepsResult(t *testing.T) {
	inst := ant.NewFormInstance()
	stage := ui.NewSignal(0)
	sig := ui.NewSignal("")
	tt := fiMount(t, 380, func() {
		ui.Dynamic(func() {
			if stage.Get() == 0 {
				ant.FormItem("动态", func() {
					ant.TextInput(sig, ant.Placeholder("动态输入"))
				}, ant.FormItemValueBinding(sig.Get, sig.Set),
					ant.FormItemRules(ant.FormRule{Required: true, Message: "动态必填"}))
				return
			}
			ant.FormItem("动态", func() {
				ant.TextInput(sig, ant.Placeholder("动态输入"))
			}, ant.FormItemValueBinding(sig.Get, sig.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "动态必填"}))
		})
	}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// 失焦产生错误快照。
	fbtClickField(t, tt, "动态")
	fbtClickBlank(tt, 380)
	fiSettle(tt)
	if !tt.HasText("动态必填") || inst.GetFieldError("动态") != "动态必填" {
		t.Fatalf("失焦错误未建立: shown=%v err=%q", tt.HasText("动态必填"), inst.GetFieldError("动态"))
	}

	// Dynamic 重建（同一 Form/绑定，共享槽位）：错误快照保留显示。
	stage.Set(1)
	tt.Frame()
	fiSettle(tt)
	if !tt.HasText("动态必填") || fxTextCount(tt, "动态必填") != 1 {
		t.Fatalf("Dynamic 重建后应保留一次失焦错误: count=%d", fxTextCount(tt, "动态必填"))
	}
	if inst.GetFieldError("动态") != "动态必填" {
		t.Fatalf("Dynamic 重建后 GetFieldError=%q", inst.GetFieldError("动态"))
	}
	if fa := fxField(t, tt, "动态"); !fa.Invalid {
		t.Fatal("Dynamic 重建后字段应 Invalid")
	}

	// 重建后的新 FormItem 聚焦改合法值：仍不清旧错；失焦才重算清除。
	fbtReplaceField(t, tt, "动态", "abc")
	fiSettle(tt)
	if !tt.HasText("动态必填") {
		t.Fatal("Dynamic 重建后聚焦改值不应立即清错")
	}
	fbtClickBlank(tt, 380)
	fiSettle(tt)
	if tt.HasText("动态必填") || inst.GetFieldError("动态") != "" {
		t.Fatalf("重建后的新失焦应重算清除: shown=%v err=%q", tt.HasText("动态必填"), inst.GetFieldError("动态"))
	}
}

// 整个 Form 被 ui.Dynamic 重建：新 formConfig/绑定状态归零（旧失焦错误不残留），
// 新 Form 的失焦校验工作正常。
func TestFormBlurWholeFormRebuildResetsState(t *testing.T) {
	inst := ant.NewFormInstance()
	stage := ui.NewSignal(0)
	sig := ui.NewSignal("")
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(600)).Children(func() {
			ui.Dynamic(func() {
				if stage.Get() == 0 {
					ant.Form(func() {
						ant.FormItem("重建", func() {
							ant.TextInput(sig, ant.Placeholder("重建输入"))
						}, ant.FormItemValueBinding(sig.Get, sig.Set),
							ant.FormItemRules(ant.FormRule{Required: true, Message: "重建必填"}))
					}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
					return
				}
				ant.Form(func() {
					ant.FormItem("重建", func() {
						ant.TextInput(sig, ant.Placeholder("重建输入"))
					}, ant.FormItemValueBinding(sig.Get, sig.Set),
						ant.FormItemRules(ant.FormRule{Required: true, Message: "重建必填"}))
				}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
			})
		})
	}, 660, 340)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	fbtClickField(t, tt, "重建")
	fbtClickBlank(tt, 340)
	fiSettle(tt)
	if !tt.HasText("重建必填") || inst.GetFieldError("重建") != "重建必填" {
		t.Fatalf("Form 重建前失焦错误未建立: shown=%v err=%q", tt.HasText("重建必填"), inst.GetFieldError("重建"))
	}

	// 整个 Form 重建：状态归零，不残留旧失焦错误。
	stage.Set(1)
	tt.Frame()
	fiSettle(tt)
	if tt.HasText("重建必填") {
		t.Fatal("整个 Form 重建后不应残留旧失焦错误")
	}
	if got := inst.GetFieldsError(); !maps.Equal(got, map[string]string{"重建": ""}) {
		t.Fatalf("Form 重建后 GetFieldsError()=%v, want {重建: \"\"}", got)
	}
	if fa := fxField(t, tt, "重建"); fa.Invalid {
		t.Fatal("Form 重建后字段不应 Invalid")
	}

	// 新 Form 的失焦校验正常工作。
	fbtClickField(t, tt, "重建")
	fbtClickBlank(tt, 340)
	fiSettle(tt)
	if !tt.HasText("重建必填") || inst.GetFieldError("重建") != "重建必填" {
		t.Fatalf("重建后的 Form 失焦应显示错误: shown=%v err=%q", tt.HasText("重建必填"), inst.GetFieldError("重建"))
	}
}

// 失焦 getter 内重入控制器：getter 调 ResetFields（更晚序号）时旧的失焦结果
// 不覆盖 Reset 的快照（错误不显示）；getter 调 ValidateField 时显式结果优先，
// 旧失焦结果不覆盖它；均不死锁。
func TestFormBlurGetterReentrantController(t *testing.T) {
	t.Run("ResetFieldsInsideGetterWins", func(t *testing.T) {
		inst := ant.NewFormInstance()
		cur := ""
		armed := false
		tt := fiMount(t, 300, func() {
			ant.FormItem("重入", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("重入输入"))
			}, ant.FormItemValueBinding(func() string {
				if armed {
					armed = false
					inst.ResetFields()
				}
				return cur
			}, func(v string) { cur = v }),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "重入必填"}))
		}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		// 失焦 getter 内 ResetFields（序号更晚）：失焦结果作废，不显示错误。
		fbtClickField(t, tt, "重入")
		armed = true
		fbtClickBlank(tt, 300)
		fiSettle(tt)
		if armed {
			t.Fatal("getter 内 ResetFields 未执行")
		}
		if tt.HasText("重入必填") || inst.GetFieldError("重入") != "" {
			t.Fatalf("getter 内 ResetFields 应作废本次失焦结果: shown=%v err=%q",
				tt.HasText("重入必填"), inst.GetFieldError("重入"))
		}

		// 之后再失焦（getter 不再重入）→ 正常计算并显示；无死锁。
		fbtClickField(t, tt, "重入")
		fbtClickBlank(tt, 300)
		fiSettle(tt)
		if !tt.HasText("重入必填") || inst.GetFieldError("重入") != "重入必填" {
			t.Fatalf("再次失焦应正常报错: shown=%v err=%q", tt.HasText("重入必填"), inst.GetFieldError("重入"))
		}
	})

	t.Run("ValidateFieldInsideGetterWins", func(t *testing.T) {
		inst := ant.NewFormInstance()
		cur := ""
		armed := false
		var inner any
		tt := fiMount(t, 300, func() {
			ant.FormItem("重入", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("重入输入"))
			}, ant.FormItemValueBinding(func() string {
				if armed {
					armed = false
					inner = inst.ValidateField("重入")
				}
				return cur
			}, func(v string) { cur = v }),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "重入必填"}))
		}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		// 失焦 getter 内调 ValidateField（更晚序号）：显式结果保留，失焦不覆盖。
		fbtClickField(t, tt, "重入")
		armed = true
		fbtClickBlank(tt, 300)
		fiSettle(tt)
		if armed {
			t.Fatal("getter 内 ValidateField 未执行")
		}
		if s, ok := inner.(string); !ok || s != "重入必填" {
			t.Fatalf("inner ValidateField=%v, want 重入必填", inner)
		}
		if !tt.HasText("重入必填") || inst.GetFieldError("重入") != "重入必填" {
			t.Fatalf("getter 内显式校验结果应保留: shown=%v err=%q",
				tt.HasText("重入必填"), inst.GetFieldError("重入"))
		}

		// 值改合法后旧错保留；再次失焦（不再重入）→ 清除。
		inst.SetFieldValue("重入", "ok")
		fiSettle(tt)
		if !tt.HasText("重入必填") {
			t.Fatal("改合法值后旧错应保留到再次失焦/显式校验")
		}
		fbtClickField(t, tt, "重入")
		fbtClickBlank(tt, 300)
		fiSettle(tt)
		if tt.HasText("重入必填") || inst.GetFieldError("重入") != "" {
			t.Fatalf("再次失焦应清除错误: shown=%v err=%q", tt.HasText("重入必填"), inst.GetFieldError("重入"))
		}
	})
}

// 未绑定 FormController 的 Form 也支持 FormValidateTriggerOnBlur：失焦结果保存在
// Form 级 label 错误信号中（无 GetFieldError 等控制器接口）；FormItemRequired 的
// 默认必填文案在失焦时显示；聚焦改值不清错，再失焦重算清除。
func TestFormBlurWithoutController(t *testing.T) {
	sig := ui.NewSignal("")
	tt := fiMount(t, 320, func() {
		ant.FormItem("必填", func() {
			ant.TextInput(sig, ant.Placeholder("必填输入"))
		}, ant.FormItemValueBinding(sig.Get, sig.Set), ant.FormItemRequired())
	}, ant.FormValidateTriggerOnBlur())
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	if tt.HasText("此项为必填项") {
		t.Fatal("未触碰字段不应在失焦前显示必填错误")
	}
	// 聚焦中输入合法值：不即时校验。
	fbtClickField(t, tt, "必填")
	tt.Type("x")
	fiSettle(tt)
	if sig.Peek() != "x" {
		t.Fatalf("输入后 sig=%q, want x", sig.Peek())
	}
	if tt.HasText("此项为必填项") {
		t.Fatal("聚焦中输入不应即时显示必填错误")
	}
	// 清空成非法值后失焦：显示必填（无控制器走 Form 级失焦结果信号）。
	fbtReplaceField(t, tt, "必填", "")
	fbtClickBlank(tt, 320)
	fiSettle(tt)
	if !tt.HasText("此项为必填项") || fxTextCount(tt, "此项为必填项") != 1 {
		t.Fatalf("无控制器的 onBlur Form 空值失焦应显示必填错误: count=%d", fxTextCount(tt, "此项为必填项"))
	}
	if fa := fxField(t, tt, "必填"); !fa.Invalid || !strings.Contains(fa.Description, "此项为必填项") {
		t.Fatalf("失焦失败字段应 Invalid/Description: invalid=%v desc=%q", fa.Invalid, fa.Description)
	}
	// 聚焦改合法值：旧错保留；失焦重算清除。
	fbtReplaceField(t, tt, "必填", "ok")
	fiSettle(tt)
	if !tt.HasText("此项为必填项") {
		t.Fatal("聚焦改合法值不应立即清除失焦错误")
	}
	fbtClickBlank(tt, 320)
	fiSettle(tt)
	if tt.HasText("此项为必填项") || fxField(t, tt, "必填").Invalid {
		t.Fatalf("再次失焦合法值应清除错误: shown=%v invalid=%v", tt.HasText("此项为必填项"), fxField(t, tt, "必填").Invalid)
	}
}

// 并发 SetFieldValue(s)/ValidateFields/ValidateField/ResetFields/GetFieldValue(s)/
// GetFieldError(s) 与 onBlur 模式共存：无死锁、无 panic、-race 干净；结束后主线程
// 的失焦校验结果确定。
func TestFormBlurConcurrentAccess(t *testing.T) {
	inst := ant.NewFormInstance()
	var mu sync.Mutex
	a, b := "x", "y"
	read := func(p *string) string {
		mu.Lock()
		defer mu.Unlock()
		return *p
	}
	write := func(p *string, v string) {
		mu.Lock()
		*p = v
		mu.Unlock()
	}
	var getA, getB, setA, setB, expA, expB atomic.Int64
	tt := fiMount(t, 380, func() {
		ant.FormItem("甲", func() {
			ant.TextInput(ui.NewSignal(""), ant.Placeholder("甲输入"))
		}, ant.FormItemValueBinding(func() string {
			getA.Add(1)
			return read(&a)
		}, func(v string) {
			setA.Add(1)
			write(&a, v)
		}), ant.FormItemRules(ant.FormRule{Required: true, Message: "并发甲必填"}))
		ant.FormItem("乙", func() {
			ant.TextInput(ui.NewSignal(""), ant.Placeholder("乙输入"))
		}, ant.FormItemValueBinding(func() string {
			getB.Add(1)
			return read(&b)
		}, func(v string) {
			setB.Add(1)
			write(&b, v)
		}), ant.FormItemRules(ant.FormRule{Required: true, Message: "并发乙必填"}))
	}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	const goroutines, rounds = 6, 30
	var wg sync.WaitGroup
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < rounds; i++ {
				switch (g + i) % 6 {
				case 0:
					if v := inst.GetFieldValue("甲"); v != "" && v != "x" {
						t.Errorf("并发 GetFieldValue(甲)=%q", v)
					}
				case 1:
					got := inst.GetFieldsValue()
					if len(got) != 2 {
						t.Errorf("并发 GetFieldsValue()=%v, want 2 字段", got)
					}
					if v := got["甲"]; v != "" && v != "x" {
						t.Errorf("并发 GetFieldsValue 甲=%q", v)
					}
					if v := got["乙"]; v != "" && v != "y" {
						t.Errorf("并发 GetFieldsValue 乙=%q", v)
					}
				case 2:
					if !inst.SetFieldValue("甲", "") {
						t.Errorf("并发 SetFieldValue(甲) 应返回 true")
					}
					expA.Add(1)
				case 3:
					if got := inst.SetFieldsValue(map[string]string{"甲": "x", "乙": ""}); !slices.Equal(got, []string{"甲", "乙"}) {
						t.Errorf("并发 SetFieldsValue()=%v, want [甲 乙]", got)
					}
					expA.Add(1)
					expB.Add(1)
				case 4:
					for _, msg := range inst.ValidateFields() {
						if msg != "并发甲必填" && msg != "并发乙必填" {
							t.Errorf("并发 ValidateFields 返回意外文案 %q", msg)
						}
					}
				default:
					inst.ResetFields()
				}
				if got := inst.GetFieldError("甲"); got != "" && got != "并发甲必填" {
					t.Errorf("并发 GetFieldError(甲)=%q", got)
				}
			}
		}(g)
	}
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("BUG: 并发 onBlur 模式控制器调用未在超时内完成（可能死锁）")
	}
	if got, want := setA.Load(), expA.Load(); got != want {
		t.Fatalf("甲 setter 调用次数=%d, want %d", got, want)
	}
	if got, want := setB.Load(), expB.Load(); got != want {
		t.Fatalf("乙 setter 调用次数=%d, want %d", got, want)
	}
	if getA.Load() == 0 || getB.Load() == 0 {
		t.Fatalf("并发 Get* 未调用 getter: getA=%d getB=%d", getA.Load(), getB.Load())
	}

	// 并发结束后主线程：显式校验清稿，再验证失焦校验的确定结果。
	if !inst.SetFieldValue("甲", "ok") || !inst.SetFieldValue("乙", "ok") {
		t.Fatal("并发结束后主线程 SetFieldValue 应返回 true")
	}
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("两字段合法后 ValidateFields()=%v, want nil", got)
	}
	if !inst.SetFieldValue("甲", "") {
		t.Fatal("SetFieldValue(甲, 空) 应返回 true")
	}
	if got := inst.GetFieldError("甲"); got != "" {
		t.Fatalf("SetFieldValue 后 GetFieldError(甲)=%q, want 空串（未校验）", got)
	}
	// 主线程失焦：空值必填 → 显示并写快照。
	fbtClickField(t, tt, "甲")
	fbtClickBlank(tt, 380)
	fiSettle(tt)
	if !tt.HasText("并发甲必填") || inst.GetFieldError("甲") != "并发甲必填" {
		t.Fatalf("并发后失焦应报甲必填: shown=%v err=%q", tt.HasText("并发甲必填"), inst.GetFieldError("甲"))
	}
	if tt.HasText("并发乙必填") || inst.GetFieldError("乙") != "" {
		t.Fatalf("并发后乙合法不应报错: shown=%v err=%q", tt.HasText("并发乙必填"), inst.GetFieldError("乙"))
	}
	// 写回合法值 + 失焦 → 清除。
	if !inst.SetFieldValue("甲", "ok") {
		t.Fatal("SetFieldValue(甲, ok) 应返回 true")
	}
	fbtClickField(t, tt, "甲")
	fbtClickBlank(tt, 380)
	fiSettle(tt)
	if tt.HasText("并发甲必填") || inst.GetFieldError("甲") != "" {
		t.Fatalf("失焦重算后应清除甲错误: shown=%v err=%q", tt.HasText("并发甲必填"), inst.GetFieldError("甲"))
	}
}

// 未传选项与传 FormValidateTriggerOnBlur 的初始画面逐像素一致（默认零像素
// 回归）；默认 onChange 表单在值变化后即时显示错误，而 onBlur 表单要等失焦；
// 二者在“都显示同一失焦/实时错误”与“都恢复”时画面逐像素一致。
func TestFormBlurDefaultPixelsAndBehavior(t *testing.T) {
	build := func(opts ...ant.FormOption) (*ui.Tester, *ui.Signal[string], *ant.FormInstance) {
		t.Helper()
		sig := ui.NewSignal("x")
		inst := ant.NewFormInstance()
		tt := fiMount(t, 300, func() {
			ant.FormItem("字段", func() {
				ant.TextInput(sig, ant.Placeholder("字段输入"))
			}, ant.FormItemValueBinding(sig.Get, sig.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "字段必填"}),
				ant.FormItemHelp("字段帮助"))
		}, append([]ant.FormOption{ant.FormController(inst)}, opts...)...)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		return tt, sig, inst
	}
	plainTT, plainSig, _ := build()
	defer plainTT.Close()
	blurTT, blurSig, blurInst := build(ant.FormValidateTriggerOnBlur())
	defer blurTT.Close()

	// 初始：开关本身不改变任何像素。
	if !fiSamePixels(plainTT.Image(), blurTT.Image()) {
		t.Fatal("初始画面：传 FormValidateTriggerOnBlur 与旧默认 Form 像素不一致")
	}
	if plainTT.HasText("字段必填") || blurTT.HasText("字段必填") {
		t.Fatal("初始都不应显示错误")
	}

	// 值变非法：默认 Form 即时显示错误；onBlur Form 不显示。
	plainSig.Set("")
	blurSig.Set("")
	fiSettle(plainTT)
	fiSettle(blurTT)
	if !plainTT.HasText("字段必填") {
		t.Fatal("默认 Form 值变化应即时显示错误")
	}
	if blurTT.HasText("字段必填") {
		t.Fatal("onBlur Form 值变化不应即时显示错误")
	}

	// onBlur Form 失焦后也显示同一错误 → 两画面一致（错误视觉/Invalid/布局同源）。
	fbtClickField(t, blurTT, "字段")
	fbtClickBlank(blurTT, 300)
	fiSettle(blurTT)
	if !blurTT.HasText("字段必填") {
		t.Fatal("onBlur Form 失焦后应显示错误")
	}
	if !fiSamePixels(plainTT.Image(), blurTT.Image()) {
		t.Fatal("双方都显示失焦/实时必填错误时画面应逐像素一致")
	}

	// 默认 Form 改合法 → 清错；onBlur Form 聚焦改合法仍保留旧错。
	plainSig.Set("x")
	blurSig.Set("x")
	fiSettle(plainTT)
	fiSettle(blurTT)
	if plainTT.HasText("字段必填") {
		t.Fatal("默认 Form 改合法值应清错")
	}
	if !blurTT.HasText("字段必填") {
		t.Fatal("onBlur Form 聚焦改合法值不应立即清错")
	}
	if fiSamePixels(plainTT.Image(), blurTT.Image()) {
		t.Fatal("onBlur 旧失焦错误应保留（与默认即时清错画面不同）")
	}
	// onBlur Form 再次失焦重算通过 → 清错；两画面恢复一致。
	fbtClickField(t, blurTT, "字段")
	fbtClickBlank(blurTT, 300)
	fiSettle(blurTT)
	if blurTT.HasText("字段必填") || blurInst.GetFieldError("字段") != "" {
		t.Fatalf("再次失焦应清错: shown=%v err=%q", blurTT.HasText("字段必填"), blurInst.GetFieldError("字段"))
	}
	if !fiSamePixels(plainTT.Image(), blurTT.Image()) {
		t.Fatal("双方都清除错误后画面应逐像素一致")
	}
}
