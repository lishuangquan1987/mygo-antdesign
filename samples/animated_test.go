package sample_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/theme"
)

// TestAnimatedSamplesSmoke 纳入基线排除（animated）的动画/网络示例的
// 冒烟回归：推进时间多帧渲染不 panic、帧收敛（不无限请求重绘）。
// 像素逐字节比对仍按 golden_test 的 animated 排除表跳过。
func TestAnimatedSamplesSmoke(t *testing.T) {
	for _, demo := range allDemos() {
		for _, s := range demo.Samples {
			if !animated[demo.Name+"/"+s.Title] {
				continue
			}
			name := demo.Name + "/" + s.Title
			t.Run(name, func(t *testing.T) {
				tt := ui.NewTester(func(c *ui.Context) {
					theme.Apply(c, theme.Light())
					s.View(c)
				}, 480, 360)
				tt.Frame()
				// 推进 1.5s：覆盖加载动画/自动播放的时间相关路径。
				for _, d := range []time.Duration{100, 300, 500, 600} {
					tt.Advance(d * time.Millisecond)
					tt.Frame()
				}
				if tt.FramePending() {
					t.Errorf("动画示例 %s 持续请求帧（未收敛）", name)
				}
			})
		}
	}
}
