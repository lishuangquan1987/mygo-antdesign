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

// 旧式 FormOnSubmit 的提交按钮用键盘 Enter 激活也必须触发；此前只监听
// footer 指针释放，键盘激活被漏掉。
func TestFormOnSubmitKeyboard(t *testing.T) {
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
	if err := tt.Focus("提交"); err != nil {
		t.Fatalf("聚焦提交按钮失败: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if submitted != 1 {
		t.Errorf("键盘激活后 FormOnSubmit 触发 %d 次, want 1", submitted)
	}
}

// 旧式 FormFooter 中自带 OnClick 的「重置」不应触发提交；无 OnClick 的
// 「提交」自动绑定 OnSubmit，且点击 footer 空白文案也不算提交。
func TestFormLegacyFooterButtonIsolation(t *testing.T) {
	resets, submits := 0, 0
	view := func() {
		Form([]FormItemConfig{
			{Label: "姓名", Child: func() { Input(ui.NewSignal("")) }},
		},
			FormFooter(func() {
				Button("重置", ButtonFill(FillOutline), ButtonOnClick(func() { resets++ }))
				Button("提交", ButtonColor(ColorPrimary), ButtonBlock())
				ui.Text("说明文字")
			}),
			FormOnSubmit(func() { submits++ }))
	}
	tt := ui.NewTester(view, 390, 420)
	tt.Frame()
	if err := tt.Click("重置"); err != nil {
		t.Fatalf("点击重置失败: %v", err)
	}
	if resets != 1 || submits != 0 {
		t.Fatalf("点击重置后 resets=%d submits=%d, want 1/0", resets, submits)
	}
	if err := tt.Click("说明文字"); err != nil {
		t.Fatalf("点击 footer 说明文字失败: %v", err)
	}
	if submits != 0 {
		t.Errorf("点击 footer 空白文案不应提交，submits=%d", submits)
	}
	if err := tt.Click("提交"); err != nil {
		t.Fatalf("点击提交失败: %v", err)
	}
	if resets != 1 || submits != 1 {
		t.Fatalf("点击提交后 resets=%d submits=%d, want 1/1", resets, submits)
	}
	if err := tt.Focus("提交"); err != nil {
		t.Fatalf("聚焦提交按钮失败: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if submits != 2 {
		t.Errorf("提交按钮键盘激活后 submits=%d, want 2", submits)
	}
}

// FormFooterSubmit 显式传入 submit：重置与提交互不干扰，键盘激活提交有效。
func TestFormFooterSubmitExplicit(t *testing.T) {
	resets, submits := 0, 0
	view := func() {
		Form([]FormItemConfig{
			{Label: "姓名", Child: func() { Input(ui.NewSignal("")) }},
		},
			FormFooterSubmit(func(submit func()) {
				Button("重置", ButtonFill(FillOutline), ButtonOnClick(func() { resets++ }))
				Button("提交", ButtonColor(ColorPrimary), ButtonBlock(), ButtonOnClick(submit))
			}),
			FormOnSubmit(func() { submits++ }))
	}
	tt := ui.NewTester(view, 390, 420)
	tt.Frame()
	if err := tt.Click("重置"); err != nil {
		t.Fatalf("点击重置失败: %v", err)
	}
	if resets != 1 || submits != 0 {
		t.Fatalf("显式 footer 点击重置后 resets=%d submits=%d, want 1/0", resets, submits)
	}
	if err := tt.Click("提交"); err != nil {
		t.Fatalf("点击提交失败: %v", err)
	}
	if submits != 1 {
		t.Fatalf("显式 footer 点击提交后 submits=%d, want 1", submits)
	}
	if err := tt.Focus("提交"); err != nil {
		t.Fatalf("聚焦提交按钮失败: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if submits != 2 || resets != 1 {
		t.Errorf("显式 footer 键盘提交后 resets=%d submits=%d, want 1/2", resets, submits)
	}
}
