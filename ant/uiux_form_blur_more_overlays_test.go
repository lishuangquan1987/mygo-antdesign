package ant_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// SelectMulti 的候选获焦后按 Esc 也走层的 dismiss，而不是选项 OnClick；
// 必须先归回触发器，不误触发 Form onBlur 校验。
func TestFormBlurSelectMultiEscapeFromOption(t *testing.T) {
	inst := ant.NewFormInstance()
	sel := ui.NewSignalFunc([]string{"上海"}, slices.Equal)
	note := ui.NewSignal("")
	tt := fiMount(t, 360, func() {
		ant.FormItem("城市", func() {
			ant.SelectMulti(sel, []string{"北京", "上海"}, ant.Placeholder("请选择城市"), ant.AriaLabel("城市下拉"))
		}, ant.FormItemValueBinding(func() string { return strings.Join(sel.Peek(), ",") }, func(string) {}),
			ant.FormItemRules(ant.FormRule{Check: func(string) bool { return false }, Message: "不应失焦"}))
		ant.FormItem("备注", func() {
			ant.TextInput(note, ant.Placeholder("备注输入"))
		})
	}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	fbtClickAccess(t, tt, ui.RolePopUpButton, "城市下拉")
	focused := ""
	for _, a := range tt.AccessAll() {
		if a.Focused {
			focused = a.Name
			break
		}
	}
	if focused != "上海" {
		t.Fatalf("前置条件：SelectMulti 打开后焦点应在已选项上，实际 %q", focused)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	uiuxSelSettle(tt)
	fiSettle(tt)
	if tt.HasText("不应失焦") || inst.GetFieldError("城市") != "" {
		t.Fatalf("Esc 从选项关闭 SelectMulti 时误触失焦校验: shown=%v err=%q",
			tt.HasText("不应失焦"), inst.GetFieldError("城市"))
	}
	if trigger, ok := tt.AccessByRole(ui.RolePopUpButton, "城市下拉"); !ok || !trigger.Focused {
		t.Fatalf("SelectMulti Esc 后焦点未回触发器: ok=%v info=%+v", ok, trigger)
	}
	fbtClickField(t, tt, "备注")
	fiSettle(tt)
	if !tt.HasText("不应失焦") || inst.GetFieldError("城市") != "不应失焦" {
		t.Fatalf("SelectMulti Esc 回触发器后再移走应校验: shown=%v err=%q",
			tt.HasText("不应失焦"), inst.GetFieldError("城市"))
	}
}

// TreeSelectChecked 的多选树内获焦后 Esc 也必须先归回触发器；它的面板共用
// TreeSelect 的 Esc 约束，但选项切换不会 commit / close，需单独锁定。
func TestFormBlurTreeSelectCheckedEscapeFromTree(t *testing.T) {
	inst := ant.NewFormInstance()
	checked := ui.NewSet("a")
	note := ui.NewSignal("")
	tt := fiMount(t, 420, func() {
		ant.FormItem("部门", func() {
			ant.TreeSelectChecked(checked, []ant.TreeNode{{Key: "a", Label: "甲"}, {Key: "b", Label: "乙"}},
				ant.Placeholder("请选择部门"), ant.AriaLabel("部门下拉"))
		}, ant.FormItemValueBinding(func() string { return strconv.Itoa(checked.PeekLen()) }, func(string) {}),
			ant.FormItemRules(ant.FormRule{Check: func(string) bool { return false }, Message: "不应失焦"}))
		ant.FormItem("备注", func() {
			ant.TextInput(note, ant.Placeholder("备注输入"))
		})
	}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	fbtClickAccess(t, tt, ui.RolePopUpButton, "部门下拉")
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
		t.Fatalf("Esc 从树内关闭 TreeSelectChecked 时误触失焦校验: shown=%v err=%q",
			tt.HasText("不应失焦"), inst.GetFieldError("部门"))
	}
	if trigger, ok := tt.AccessByRole(ui.RolePopUpButton, "部门下拉"); !ok || !trigger.Focused {
		t.Fatalf("TreeSelectChecked Esc 后焦点未回触发器: ok=%v info=%+v", ok, trigger)
	}
	fbtClickField(t, tt, "备注")
	fiSettle(tt)
	if !tt.HasText("不应失焦") || inst.GetFieldError("部门") != "不应失焦" {
		t.Fatalf("TreeSelectChecked Esc 回触发器后再移走应校验: shown=%v err=%q",
			tt.HasText("不应失焦"), inst.GetFieldError("部门"))
	}
}
