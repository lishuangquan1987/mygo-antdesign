package ant_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXProgressFormatWithSuccess：antd 的 format 会收到
// (validProgress(percent), validProgress(successPercent))；未传 success 时
// 第二参为0。本库新双参选项沿用单参版的整数钳制/四舍五入约定，线形、Steps、
// Circle 与 success/error 自动切文字分支都覆盖；ProgressValue 更新时第一参
// 立即跟随目标值。ProgressFormat 与双参版共用模板槽：后调用者覆盖，nil 恢复默认。
func TestUIUXProgressFormatWithSuccess(t *testing.T) {
	var gotP, gotS int
	value := ui.NewSignal(float64(68.4))
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(style.Width(style.Fill), style.Padding(24), style.Gap(16)).Children(func() {
			ant.Progress(0, ant.ProgressValue(value), ant.ProgressSuccess(30.6),
				ant.ProgressFormatWithSuccess(func(percent, successPercent int) string {
					gotP, gotS = percent, successPercent
					return fmt.Sprintf("%d|%d", percent, successPercent)
				})).Style(style.Width(style.Fill))
			ant.Progress(45,
				ant.ProgressFormatWithSuccess(func(percent, successPercent int) string {
					return fmt.Sprintf("p%d s%d", percent, successPercent)
				})).Style(style.Width(style.Fill))
			ant.Progress(60, ant.ProgressSteps(5), ant.ProgressSuccess(20),
				ant.ProgressFormatWithSuccess(func(percent, successPercent int) string {
					return fmt.Sprintf("steps %d/%d", percent, successPercent)
				})).Style(style.Width(style.Fill))
		})
	}, 620, 300)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	t.Logf("callback percent=%d successPercent=%d", gotP, gotS)
	if gotP != 68 || gotS != 31 {
		t.Errorf("format 参数=(%d,%d)，want (68,31)（68.4/30.6 按本库既有规则四舍五入）", gotP, gotS)
	}
	if !tt.HasExactText("68|31") {
		t.Error("线形双参模板未显示 68|31")
	}
	if !tt.HasExactText("p45 s0") {
		t.Error("未传 ProgressSuccess 时第二参应为0 并显示 p45 s0")
	}
	if !tt.HasExactText("steps 60/20") {
		t.Error("Steps + ProgressSuccess 的 format 第二参也应收到20并显示 steps 60/20")
	}
	value.Set(70.6)
	tt.Frame()
	if gotP != 71 || gotS != 31 || !tt.HasExactText("71|31") {
		t.Errorf("ProgressValue 更新后应即时用目标值调用模板：(%d,%d)，want (71,31)", gotP, gotS)
	}
	tt.Close()

	// Circle 在100%自动 success 时，双参 format 也必须走文字分支而非勾图标。
	var cp, cs int
	tc := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.ProgressCircle(100, ant.ProgressSuccess(30),
			ant.ProgressFormatWithSuccess(func(percent, successPercent int) string {
				cp, cs = percent, successPercent
				return fmt.Sprintf("完成 %d / %d", percent, successPercent)
			}))
	}, 260, 260)
	tc.SetLocale("zh-Hans")
	tc.Frame()
	if cp != 100 || cs != 30 || !tc.HasExactText("完成 100 / 30") {
		t.Errorf("Circle success 应显示双参模板文字: params=(%d,%d)", cp, cs)
	}
	tc.Close()

	// 线形 error 状态同样切文字；后调用的模板覆盖前者；nil 恢复默认百分比。
	tr := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(style.Width(style.Fill), style.Padding(24), style.Gap(16)).Children(func() {
			ant.Progress(50, ant.ProgressStatus(ant.StatusError),
				ant.ProgressFormatWithSuccess(func(percent, successPercent int) string {
					return fmt.Sprintf("ERR %d-%d", percent, successPercent)
				})).Style(style.Width(style.Fill))
			ant.Progress(50,
				ant.ProgressFormatWithSuccess(func(percent, successPercent int) string { return "双参先" }),
				ant.ProgressFormat(func(percent int) string { return "单参覆盖" })).Style(style.Width(style.Fill))
			ant.Progress(50,
				ant.ProgressFormat(func(percent int) string { return "单参先" }),
				ant.ProgressFormatWithSuccess(func(percent, successPercent int) string { return "双参覆盖" })).Style(style.Width(style.Fill))
			ant.Progress(50, ant.ProgressFormatWithSuccess(nil)).Style(style.Width(style.Fill))
		})
	}, 620, 340)
	tr.SetLocale("zh-Hans")
	tr.Frame()
	for _, text := range []string{"ERR 50-0", "单参覆盖", "双参覆盖", "50%"} {
		if !tr.HasExactText(text) {
			t.Errorf("error/模板覆盖/恢复默认场景缺少文字 %q", text)
		}
	}
	for _, text := range []string{"双参先", "单参先"} {
		if tr.HasExactText(text) {
			t.Errorf("被后调用模板覆盖的文字不应残留: %q", text)
		}
	}
	tr.Close()
}
