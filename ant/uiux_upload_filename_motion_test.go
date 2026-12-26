package ant_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXUploadFilenameStatusColorTransition：antd 6.7.2
// upload/style/list.js:37 的文件名声明 `transition: all 300ms`（缺省 CSS
// ease），list.js:82-87 的 error 态把文件名颜色设为 colorError。本库的文件
// 名在 ui.Dynamic 中随 Status 重建，子 Text 没有过渡；改为把响应式 TextColor
// 放在持久的 ForStore 行上（与行的 300ms Colors 共用 Transition），让新
// Text 继承正在补间的文字色。测 Done→Error 与 Error→Done 两个方向。
func TestUIUXUploadFilenameStatusColorTransition(t *testing.T) {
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
	if tt.FrameRequested() {
		t.Fatal("静止 Upload 列表不应请求帧")
	}
	name, ok := tt.Find("a.zip")
	if !ok {
		t.Fatal("找不到文件名 a.zip")
	}
	// 保存初始文字矩形作为同一行内的扫描区域；错误态的列布局把文件名上移
	// 到上行，仍与这个矩形有重叠（不能把 Error 文案的红字一起纳入采样）。
	minSum := func() int { return uploadMinRGBSum(tt.Image(), name) }
	before := minSum()
	if before < 85 || before > 105 {
		t.Errorf("文件名初始 minSum=%d，want colorText≈93", before)
	}
	files.Set([]ant.UploadFile{{Name: "a.zip", Path: "/a.zip", Status: ant.UploadError, Error: "网络中断"}})
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("文件名切 Error 应启动 300ms 文字色过渡并请求帧")
	}
	if !tt.HasText("网络中断") {
		t.Fatal("错误态未显示错误文案")
	}
	first := minSum()
	if first == before || first == 411 {
		t.Errorf("文件名 Error 首帧应处于 Text→Danger 之间：got=%d", first)
	}
	errorSamples := []int{first}
	for i := 0; i < 30 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		errorSamples = append(errorSamples, minSum())
	}
	if tt.FrameRequested() {
		t.Fatal("文件名 Error 过渡超过预期帧仍未停稳")
	}
	final := errorSamples[len(errorSamples)-1]
	if final < 400 || final > 420 {
		t.Errorf("文件名 Error 终态 minSum=%d，want colorError≈411", final)
	}
	hasMiddle := false
	for _, v := range errorSamples {
		if v != before && v != final {
			hasMiddle = true
			break
		}
	}
	if !hasMiddle {
		t.Errorf("文件名 Error 应经过中间色：before=%d samples=%v", before, errorSamples)
	}
	// 回程：错误解除，Danger → Text 也平滑过渡并停帧。
	files.Set([]ant.UploadFile{{Name: "a.zip", Path: "/a.zip"}})
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("文件名 Error→Done 应启动回程文字色过渡并请求帧")
	}
	if tt.HasText("网络中断") {
		t.Error("Error→Done 后错误文案未消失")
	}
	doneSamples := []int{minSum()}
	for i := 0; i < 30 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		doneSamples = append(doneSamples, minSum())
	}
	if tt.FrameRequested() {
		t.Fatal("文件名 Done 回程过渡超过预期帧仍未停稳")
	}
	if got := doneSamples[len(doneSamples)-1]; got != before {
		t.Errorf("文件名 Done 回程终态 minSum=%d，want 初始 %d", got, before)
	}
	hasMiddle = false
	for _, v := range doneSamples {
		if v != final && v != before {
			hasMiddle = true
			break
		}
	}
	if !hasMiddle {
		t.Errorf("文件名 Done 回程应经过中间色：final=%d samples=%v", final, doneSamples)
	}
	if got, ok := tt.Find("a.zip"); !ok || got.X != name.X || got.Y != name.Y || got.W != name.W || got.H != name.H {
		t.Errorf("Error→Done 后文件名矩形未回到初始：got=%+v want=%+v", got, name)
	}
}
