package ant_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXUploadActionIconStatusColorTransition：antd 6.7.2
// upload/style/list.js:49-51 给操作区 icon 声明 `transition: all 300ms`
// （缺省 CSS ease），:85-89 的 error 态把它设为 colorError。本库列表的
// Close Icon 始终 TextMuted 且位于随 Status 重建的 ui.Dynamic 内；把颜色做
// 成 ForStore 行作用域的持久 AnimatedColor（TextMuted↔Danger 300ms），子
// Icon 用 TextColor 绑定读取，使重建前后也保持同一条补间。
func TestUIUXUploadActionIconStatusColorTransition(t *testing.T) {
	files := ui.NewSignalFunc([]ant.UploadFile{
		{Name: "a.zip", Path: "/a.zip"},
	}, slices.Equal)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(20), s.Width(s.Fill)).Children(func() {
			ant.Upload(files)
		})
	}, 600, 260)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	removeName := fmt.Sprintf(ant.DefaultLocale().UploadRemoveFormat, "a.zip")
	btn, ok := tt.AccessByRole(ui.RoleButton, removeName)
	if !ok {
		t.Fatal("找不到移除按钮", removeName)
	}
	// Done 态的移除按钮默认 opacity 0，hover 行让它显示出来；先等行 hover
	// 背景自身的 300ms 过渡停稳，再取图标颜色的稳定基准。
	name, ok := tt.Find("a.zip")
	if !ok {
		t.Fatal("找不到文件名 a.zip")
	}
	tt.MoveTo(name.Center())
	tt.Frame()
	for i := 0; i < 30 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
	if tt.FrameRequested() {
		t.Fatal("hover 行后的背景过渡未停稳")
	}
	before := uploadMinRGBSum(tt.Image(), btn.Bounds)
	if before < 330 || before > 360 {
		t.Errorf("Upload 移除图标初始 minSum=%d，want TextMuted≈345", before)
	}
	files.Set([]ant.UploadFile{{Name: "a.zip", Path: "/a.zip", Status: ant.UploadError, Error: "网络中断"}})
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Upload Error 应启动 300ms 操作图标颜色过渡并请求帧")
	}
	btn, ok = tt.AccessByRole(ui.RoleButton, removeName)
	if !ok {
		t.Fatal("错误态找不到移除按钮")
	}
	first := uploadMinRGBSum(tt.Image(), btn.Bounds)
	errorSamples := []int{first}
	for i := 0; i < 30 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		errorSamples = append(errorSamples, uploadMinRGBSum(tt.Image(), btn.Bounds))
	}
	if tt.FrameRequested() {
		t.Fatal("Upload 操作图标切 Error 的过渡超过预期帧仍未停稳")
	}
	final := errorSamples[len(errorSamples)-1]
	if final < 460 || final > 480 {
		t.Errorf("Upload 操作图标 Error 终态 minSum=%d，want colorError≈472", final)
	}
	hasMiddle := false
	for _, v := range errorSamples {
		if v != before && v != final {
			hasMiddle = true
			break
		}
	}
	if !hasMiddle {
		t.Errorf("Upload 操作图标 Error 应经过中间色：before=%d samples=%v", before, errorSamples)
	}
	// Error 解除：Danger → TextMuted 也平滑过渡并停帧。
	files.Set([]ant.UploadFile{{Name: "a.zip", Path: "/a.zip"}})
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Upload Error→Done 应启动操作图标回程颜色过渡")
	}
	doneSamples := []int{uploadMinRGBSum(tt.Image(), btn.Bounds)}
	for i := 0; i < 30 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		doneSamples = append(doneSamples, uploadMinRGBSum(tt.Image(), btn.Bounds))
	}
	if tt.FrameRequested() {
		t.Fatal("Upload 操作图标 Done 回程过渡超过预期帧仍未停稳")
	}
	if got := doneSamples[len(doneSamples)-1]; got != before {
		t.Errorf("Upload 操作图标 Done 回程终态 minSum=%d，want 初始 %d", got, before)
	}
	hasMiddle = false
	for _, v := range doneSamples {
		if v != final && v != before {
			hasMiddle = true
			break
		}
	}
	if !hasMiddle {
		t.Errorf("Upload 操作图标 Done 回程应经过中间色：final=%d samples=%v", final, doneSamples)
	}
}
