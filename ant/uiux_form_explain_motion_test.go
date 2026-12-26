package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXFormExplainEnterExitMotion：antd form/style/explain.js 的校验说明
// 入/出场：motionDurationFast(100ms) motionEaseInOut，条目同时过渡 height
// （overflow hidden）、opacity、transform translateY(-5px)。本库此前用 ui.Show
// 直接换文案（硬切），本轮给动态错误/帮助文本接 Enter/Exit 的
// Collapse+Opacity+Pose。无 help 时错误出现应撑开字段高度、消失应收起回来。
func TestUIUXFormExplainEnterExitMotion(t *testing.T) {
	name := ui.NewSignal("x")
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(560)).Children(func() {
			ant.Form(func() {
				ant.FormItem("用户名", func() {
					ant.TextInput(name, ant.Placeholder("请输入用户名"))
				}, ant.FormItemRequired(), ant.FormItemValue(name.Get))
			})
			ui.Text("下方内容")
		})
	}
	tt := ui.NewTester(view, 620, 240)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("Form 静止时不应请求帧")
	}
	before := fbuxRect(t, tt, "下方内容").Y
	if tt.HasText("此项为必填项") {
		t.Fatal("未触碰的空字段不应显示错误")
	}

	// 第一次值变（x→""）触发校验，错误出现并展开高度。
	name.Set("")
	tt.Frame()
	if !tt.HasText("此项为必填项") || !tt.FrameRequested() {
		t.Fatalf("错误出现首帧应显示并请求 100ms 动效帧：has=%v req=%v", tt.HasText("此项为必填项"), tt.FrameRequested())
	}
	errFirst, ok := tt.Find("此项为必填项")
	if !ok {
		t.Fatal("错误出现首帧找不到错误文本")
	}
	firstBelow := fbuxRect(t, tt, "下方内容").Y
	if firstBelow <= before {
		t.Errorf("错误出现首帧字段下方内容应已开始下移：before=%.2f first=%.2f", before, firstBelow)
	}
	var belowYs []float32
	var errYs []float32
	for i := 0; i < 8; i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		belowYs = append(belowYs, fbuxRect(t, tt, "下方内容").Y)
		if r, ok := tt.Find("此项为必填项"); ok {
			errYs = append(errYs, r.Y)
		}
	}
	end := belowYs[len(belowYs)-1]
	if end <= before+15 {
		t.Errorf("错误展开后字段高度应增加（下方内容下移≥15）：before=%.2f end=%.2f", before, end)
	}
	sawMid := false
	for _, y := range append([]float32{firstBelow}, belowYs...) {
		if y > before+0.2 && y < end-0.2 {
			sawMid = true
		}
	}
	if !sawMid {
		t.Errorf("错误展开应经过中间高度：before=%.2f end=%.2f first=%.2f ys=%v", before, end, firstBelow, belowYs)
	}
	lastErr := errYs[len(errYs)-1]
	if errFirst.Y >= lastErr-0.3 {
		t.Errorf("错误文本应从 translateY(-5px) 的偏上位置落位：first=%.2f final=%.2f", errFirst.Y, lastErr)
	}
	if tt.FrameRequested() {
		t.Error("错误展开约 100ms 后仍请求帧")
	}

	// 改成合法值：错误退场，高度收回到原来的位置。
	name.Set("abc")
	tt.Frame()
	if tt.HasText("此项为必填项") {
		t.Error("修正后错误文本应立即从文本树退出（退场影子不可读）")
	}
	if !tt.FrameRequested() {
		t.Fatal("错误退场应请求 100ms 动效帧")
	}
	leaveFirst := fbuxRect(t, tt, "下方内容").Y
	if leaveFirst >= end {
		t.Errorf("错误退场首帧字段下方应已开始上移：end=%.2f first=%.2f", end, leaveFirst)
	}
	var leaveYs []float32
	for i := 0; i < 8; i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		leaveYs = append(leaveYs, fbuxRect(t, tt, "下方内容").Y)
	}
	if got := leaveYs[len(leaveYs)-1]; got < before-0.5 || got > before+0.5 {
		t.Errorf("错误退场结束后字段应回到初始高度：got=%.2f want≈%.2f", got, before)
	}
	sawLeaveMid := false
	for _, y := range append([]float32{leaveFirst}, leaveYs...) {
		if y > before+0.2 && y < end-0.2 {
			sawLeaveMid = true
		}
	}
	if !sawLeaveMid {
		t.Errorf("错误退场应经过中间高度：before=%.2f end=%.2f first=%.2f ys=%v", before, end, leaveFirst, leaveYs)
	}
	if tt.FrameRequested() {
		t.Error("错误退场停稳后仍请求帧")
	}
}

// TestUIUXFormExplainSwapMotion：有 help 时错误替代 help；两个条目各自走
// Enter/Exit（旧条目让位、新条目落位），修正后 help 回来也经过中间位置。
func TestUIUXFormExplainSwapMotion(t *testing.T) {
	name := ui.NewSignal("x")
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(560)).Children(func() {
			ant.Form(func() {
				ant.FormItem("用户名", func() {
					ant.TextInput(name, ant.Placeholder("请输入用户名"))
				}, ant.FormItemRequired(), ant.FormItemValue(name.Get), ant.FormItemHelp("4-16 个字符"))
			})
		})
	}
	tt := ui.NewTester(view, 620, 240)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	help0 := fbuxRect(t, tt, "4-16 个字符")

	name.Set("")
	tt.Frame()
	if !tt.HasText("此项为必填项") {
		t.Fatal("校验失败后应显示必填错误")
	}
	if tt.HasText("4-16 个字符") {
		t.Error("错误显示时 help 应让位（退场影子不可读）")
	}
	if !tt.FrameRequested() {
		t.Fatal("错误替代 help 应有 100ms 动效帧")
	}
	err0, ok := tt.Find("此项为必填项")
	if !ok {
		t.Fatal("首次出现找不到错误文本")
	}
	tt.Advance(16 * time.Millisecond)
	tt.Frame()
	err1, _ := tt.Find("此项为必填项")
	if err0.Y == err1.Y {
		t.Errorf("错误替代 help 时文本应经过中间 y：first=%.2f next=%.2f", err0.Y, err1.Y)
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	errFinal := fbuxRect(t, tt, "此项为必填项")
	if err0.Y == errFinal.Y {
		t.Error("错误文本的入场位移未落位")
	}
	if tt.FrameRequested() {
		t.Error("错误替代 help 动效结束后仍请求帧")
	}

	// 修正后 help 回到原位，也经过入场的中间位置。
	name.Set("abc")
	tt.Frame()
	if tt.HasText("此项为必填项") {
		t.Error("修正后错误文本应退出")
	}
	if !tt.HasText("4-16 个字符") || !tt.FrameRequested() {
		t.Fatalf("修正后 help 应回来并入场：has=%v req=%v", tt.HasText("4-16 个字符"), tt.FrameRequested())
	}
	helpFirst := fbuxRect(t, tt, "4-16 个字符")
	tt.Advance(16 * time.Millisecond)
	tt.Frame()
	helpMid := fbuxRect(t, tt, "4-16 个字符")
	if helpMid.Y == helpFirst.Y {
		t.Errorf("help 入场应经过中间 y：first=%.2f mid=%.2f", helpFirst.Y, helpMid.Y)
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	helpFinal := fbuxRect(t, tt, "4-16 个字符")
	if helpFinal.Y < help0.Y-0.5 || helpFinal.Y > help0.Y+0.5 {
		t.Errorf("help 落位后应回到原本的 y：before=%.2f final=%.2f", help0.Y, helpFinal.Y)
	}
	if tt.FrameRequested() {
		t.Error("help 回场动效结束后仍请求帧")
	}
}
