package antmobile

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// Form 构建：必填标记、错误态、footer。
func TestForm(t *testing.T) {
	name := ui.NewSignal("")
	submitted := false
	view := func() {
		Form([]FormItemConfig{
			{Label: "姓名", Required: true, Child: func() { Input(name, InputPlaceholder("请输入")) }},
			{Label: "手机号", Invalid: true, InvalidText: "手机号格式不正确",
				Child: func() { Input(ui.NewSignal("")) }},
			{Label: "备注", Help: "选填",
				Child: func() { TextArea(ui.NewSignal(""), TextAreaRows(2)) }},
		},
			FormHeader("注册"),
			FormFooter(func() {
				Button("提交", ButtonColor(ColorPrimary), ButtonBlock(), ButtonOnClick(func() { submitted = true }))
			}))
	}
	tt := ui.NewTester(view, 390, 500)
	tt.Frame()
	if err := tt.Click("提交"); err != nil {
		t.Fatalf("点击提交失败: %v", err)
	}
	if !submitted {
		t.Error("提交回调应触发")
	}
	if err := tt.Click("手机号格式不正确"); err != nil {
		t.Errorf("错误文案应可定位: %v", err)
	}
	if err := tt.Click("选填"); err != nil {
		t.Errorf("帮助文案应可定位: %v", err)
	}
}

// FormOnSubmit 在底部提交按钮点击时触发（含无自身回调的纯按钮）。
func TestFormOnSubmit(t *testing.T) {
	submitted := 0
	view := func() {
		Form([]FormItemConfig{
			{Label: "姓名", Child: func() { Input(ui.NewSignal("")) }},
		},
			FormFooter(func() {
				Button("提交", ButtonColor(ColorPrimary), ButtonBlock())
			}),
			FormOnSubmit(func() { submitted++ }))
	}
	tt := ui.NewTester(view, 390, 400)
	tt.Frame()
	if err := tt.Click("提交"); err != nil {
		t.Fatalf("点击提交失败: %v", err)
	}
	if submitted != 1 {
		t.Errorf("FormOnSubmit 触发 %d 次, want 1", submitted)
	}
}
