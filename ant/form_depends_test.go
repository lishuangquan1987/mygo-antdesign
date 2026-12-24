package ant_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func TestFormItemDepends(t *testing.T) {
	start, end := ui.NewSignal("2026-11-01"), ui.NewSignal("2026-10-01")
	view := func() {
		ant.Apply(ant.Light())
		ant.FormItem("结束日期", func() {}, ant.FormItemValue(end.Get),
			ant.FormItemDepends(
				map[string]func() string{"start": start.Get},
				func(cur string, deps map[string]string) string {
					if deps["start"] > cur {
						return "结束日期不能早于开始日期"
					}
					return ""
				}))
	}
	tt := ui.NewTester(view, 480, 160)
	tt.Frame()
	// antd 默认 onChange 校验：首次值变化前不显示跨字段错误。
	if tt.HasText("结束日期不能早于开始日期") {
		t.Error("未触碰时不应显示跨字段校验错误")
	}
	// 首次值变化（改到合法值）→ touched；仍无错误。
	end.Set("2026-12-01")
	tt.Frame()
	if tt.HasText("结束日期不能早于开始日期") {
		t.Error("依赖值合法时不应显示错误")
	}
	// 已触碰后改回早于开始日期 → 错误出现。
	end.Set("2026-10-01")
	tt.Frame()
	if !tt.HasText("结束日期不能早于开始日期") {
		t.Error("触碰到非法依赖值后跨字段校验错误未显示")
	}
	// 修正后错误消失（live 跟随依赖信号）。
	end.Set("2026-12-01")
	tt.Frame()
	if tt.HasText("结束日期不能早于开始日期") {
		t.Error("依赖值修正后错误仍显示")
	}
}
