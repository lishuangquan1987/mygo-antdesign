package ant_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func TestLocaleCustomText(t *testing.T) {
	// 换英文文案：确认框按钮、空状态、表单必填提示全部跟随。
	l := ant.DefaultLocale()
	l.Ok, l.Cancel = "OK", "Cancel"
	l.Empty = "No data"
	l.FormRequired = "This field is required"
	ant.SetLocale(l)
	defer ant.SetLocale(ant.DefaultLocale())

	open := ui.NewSignal(true)
	email := ui.NewSignal("")
	view := func() {
		ant.Apply(ant.Light())
		ant.Confirm(open, "删除确认", ant.ConfirmContent("该操作不可撤销"), ant.ModalOnOk(func() {}))
		ant.Empty()
		ant.FormItem("邮箱", func() {}, ant.FormItemRequired(),
			ant.FormItemValue(email.Get))
	}
	tt := ui.NewTester(view, 480, 320)
	tt.Frame()
	// antd 默认 onChange 校验：未触碰不报必填；首次值变化后清空才触发本地化必填文案。
	email.Set("a")
	tt.Frame()
	email.Set("")
	tt.Frame()
	for _, want := range []string{"OK", "Cancel", "No data", "This field is required"} {
		if !tt.HasText(want) {
			t.Errorf("自定义文案 %q 未生效", want)
		}
	}
	for _, gone := range []string{"确定", "取消", "暂无数据", "此项为必填项"} {
		if tt.HasText(gone) {
			t.Errorf("默认中文文案 %q 仍在（应已被自定义文案替换）", gone)
		}
	}
}
