package ant_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

func TestLocaleCustomText(t *testing.T) {
	// 换英文文案：确认框按钮、空状态、表单必填提示全部跟随。
	l := ant.DefaultLocale()
	l.Ok, l.Cancel = "OK", "Cancel"
	l.Empty = "No data"
	l.FormRequired = "This field is required"
	ant.SetLocale(l)
	defer ant.SetLocale(ant.DefaultLocale())

	open := true
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.Confirm(c, &open, "删除确认", ant.ConfirmContent("该操作不可撤销"), ant.ModalOnOk(func() {}))
		ant.Empty(c)
		ant.FormItem(c, "邮箱", func() {}, ant.FormItemRequired(),
			ant.FormItemValue(func() string { return "" }))
	}
	tt := ui.NewTester(view, 480, 320)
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
