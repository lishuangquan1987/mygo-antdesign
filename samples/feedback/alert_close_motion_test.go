package feedback_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/feedback"
)

// TestAlertDemoCloseExitMotion：两条 Alert 关闭示例都在 AlertOnClose 里用
// c.After(300ms) 延后切换到占位文案，不能在同一事件里从父级卸载而截断退场。
func TestAlertDemoCloseExitMotion(t *testing.T) {
	for _, tc := range []struct {
		name string
		view func()
	}{
		{"with-description", feedback.AlertDescDemo},
		{"no-icon-close", feedback.AlertNoIconCloseDemo},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				ant.Apply(ant.Light())
				tc.view()
			}, 900, 400)
			defer tt.Close()
			tt.SetLocale("zh-Hans")
			tt.Frame()
			tt.Frame()
			title := "部署已完成"
			if tc.name == "no-icon-close" {
				title = "新版本可用"
			}
			if !tt.HasText(title) {
				t.Fatalf("示例初始没有显示 %q", title)
			}
			if err := tt.Click("关闭"); err != nil {
				t.Fatalf("点击关闭失败：%v", err)
			}
			if !tt.HasText(title) {
				t.Fatal("示例在关闭点击的同帧就卸载了 Alert，退场被截断")
			}
			if !tt.FrameRequested() {
				t.Fatal("示例关闭后没有开始退场动画")
			}
			tt.Advance(100 * time.Millisecond)
			if !tt.HasText(title) {
				t.Fatal("示例退场应等 300ms 结束，100ms 时仍在绘制")
			}
			for i := 0; i < 16 && tt.HasText(title); i++ {
				tt.Advance(16 * time.Millisecond)
			}
			if tt.HasText(title) {
				t.Fatal("示例退场结束后 Alert 仍未移除")
			}
			for i := 0; i < 4 && !tt.HasText("提示已关闭"); i++ {
				tt.Advance(16 * time.Millisecond)
			}
			if !tt.HasText("提示已关闭") {
				t.Error("退场结束后应切换到「提示已关闭」占位文案")
			}
			if tt.FrameRequested() {
				t.Error("示例退场结束后不应仍请求帧")
			}
		})
	}
}
