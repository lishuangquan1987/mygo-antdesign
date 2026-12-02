package widgets_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal/theme"
	widgets "github.com/lishuangquan1987/mygo-antdesign/internal/widgets"
)

func TestFormItemDepends(t *testing.T) {
	start, end := "2026-11-01", "2026-10-01"
	view := func(c *ui.Context) {
		theme.Apply(c, theme.Light())
		widgets.FormItem(c, "结束日期", func() {}, widgets.FormItemValue(func() string { return end }),
			widgets.FormItemDepends(
				map[string]func() string{"start": func() string { return start }},
				func(cur string, deps map[string]string) string {
					if deps["start"] > cur {
						return "结束日期不能早于开始日期"
					}
					return ""
				}))
	}
	tt := ui.NewTester(view, 480, 160)
	tt.Frame()
	if !tt.HasText("结束日期不能早于开始日期") {
		t.Error("跨字段校验错误未显示")
	}
	// 修正后错误消失。
	end = "2026-12-01"
	tt.Frame()
	if tt.HasText("结束日期不能早于开始日期") {
		t.Error("依赖值修正后错误仍显示")
	}
	_ = start
}
