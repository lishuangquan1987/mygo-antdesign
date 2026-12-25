package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func TestMentionsKeyboard(t *testing.T) {
	value := ui.NewSignal("@")
	changed := 0
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(16)).Children(func() {
			ant.Mentions(value, []string{"张三", "张四", "李四"}, ant.OnChange(func() { changed++ }))
		})
	}
	tt := ui.NewTester(view, 480, 200)
	tt.Frame()
	tt.ClickAt(ui.Point{X: 80, Y: 32})
	tt.Type("张")
	tt.Frame()
	if !tt.HasText("张三") {
		t.Fatal("候选未打开")
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if got, want := value.Peek(), "@张四 "; got != want {
		t.Fatalf("键盘选中候选后 value=%q, want %q", got, want)
	}
	if changed == 0 {
		t.Fatal("OnChange 未触发")
	}
}

func TestTourKeyboardAndModalFocus(t *testing.T) {
	open := ui.NewSignal(true)
	step := ui.NewSignal(0)
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(16)).Children(func() {
			ant.Button("背景按钮", ant.OnClick(func() {}))
			ant.Tour(open, []ant.TourStep{{Title: "欢迎", Description: "第一步"}, {Title: "完成", Description: "第二步"}}, ant.TourCurrent(step))
		})
	}
	tt := ui.NewTester(view, 1000, 700)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("欢迎") {
		t.Fatal("Tour 首步未显示")
	}
	if tt.Focused("背景按钮") {
		t.Fatal("Tour 打开后背景按钮仍获焦")
	}
	// DialogBase 在 Esc 时应当关掉 open。
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open.Peek() {
		t.Fatal("Esc 未关闭 Tour")
	}
	// 重新打开，验证左右键翻步（方向键由卡片/遮罩的 OnKey 接管）。
	open.Set(true)
	tt.Frame()
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if step.Peek() != 1 {
		t.Fatalf("→ 后 step=%d, want 1", step.Peek())
	}
	tt.Frame()
	if !tt.Focused(ant.CurrentLocale().TourDone) {
		t.Fatalf("进入末步后焦点应回到主按钮 %q，实际 focused=%v", ant.CurrentLocale().TourDone, uxleadFocusNames(tt))
	}
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if step.Peek() != 0 {
		t.Fatalf("← 后 step=%d, want 0", step.Peek())
	}
	tt.Frame()
	if !tt.Focused(ant.CurrentLocale().TourNext) {
		t.Fatalf("从末步返回首步后焦点应回到「%s」，实际 focused=%v", ant.CurrentLocale().TourNext, uxleadFocusNames(tt))
	}
}

func uxleadFocusNames(tt *ui.Tester) []string {
	var out []string
	for _, a := range tt.AccessAll() {
		if a.Focused {
			out = append(out, a.Name)
		}
	}
	return out
}

// Anchor 激活墨条 300ms 平滑滑动：点击末项后立即帧仍在旧位置附近，约 400ms
// 后到达新项位置。通过左侧 2px 轨道的强调色像素带检测。
func TestAnchorInkSlidesOver300ms(t *testing.T) {
	active := ui.NewSignal("a1")
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(16)).Children(func() {
			ant.Anchor(active, []ant.AnchorItem{{ID: "a1", Label: "概览"}, {ID: "a2", Label: "明细"}, {ID: "a3", Label: "设置"}})
		})
	}
	tt := ui.NewTester(view, 500, 240)
	tt.Frame()
	tt.Frame()
	inkTop := func() int {
		img := tt.Image()
		top := -1
		for y := 0; y < 240; y++ {
			for x := 15; x <= 19; x++ {
				p := img.RGBAAt(x, y)
				// 强调色蓝（#1677ff）：B 明显高于 R；灰色轨道 R≈G≈B。
				if int(p.B) > int(p.R)+40 {
					if top < 0 {
						top = y
					}
				}
			}
		}
		return top
	}
	oldTop := inkTop()
	if oldTop < 0 {
		t.Fatal("初始未找到蓝色墨条")
	}
	if err := tt.Click("设置"); err != nil {
		t.Fatalf("点击设置失败: %v", err)
	}
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	mid := inkTop()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	final := inkTop()
	if final <= oldTop+40 {
		t.Fatalf("墨条未移动到末项: old=%d final=%d", oldTop, final)
	}
	if mid <= oldTop+2 || mid >= final-2 {
		t.Fatalf("100ms 时墨条应在旧/新位置之间（300ms 过渡），实际 old=%d mid=%d final=%d", oldTop, mid, final)
	}
}

func TestNotificationStacksAndMovesUp(t *testing.T) {
	a, b := ui.NewSignal(true), ui.NewSignal(true)
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Children(func() {
			ant.Notification(a, "部署完成", ant.NotificationDescription("v0.3.0 已上线"))
			ant.Notification(b, "构建失败", ant.NotificationDescription("请查看日志"))
		})
	}
	tt := ui.NewTester(view, 1280, 800)
	tt.Frame()
	tt.Frame()
	ra, oka := tt.Find("部署完成")
	rb, okb := tt.Find("构建失败")
	if !oka || !okb {
		t.Fatalf("通知标题缺失: a=%v b=%v", oka, okb)
	}
	// antd 6.7.2 默认 stack（threshold=3）展开态也按最新在顶排列：
	// 后打开的「构建失败」在顶部，「部署完成」在它下方并间隔 16px。
	if rb.Y >= ra.Y || ra.Y < rb.Y+rb.H {
		t.Fatalf("最新通知应在顶部且不重叠：first=(y%.1f h%.1f) second y=%.1f", ra.Y, ra.H, rb.Y)
	}
	firstY := ra.Y
	b.Set(false)
	tt.Frame()
	tt.Frame()
	ra2, ok := tt.Find("部署完成")
	if !ok {
		t.Fatal("关闭最新通知后旧通知丢失")
	}
	if ra2.Y >= firstY {
		t.Fatalf("关闭最新通知后旧通知未上移: before %.1f after %.1f", firstY, ra2.Y)
	}
}

func TestAnchorCurrentSemantics(t *testing.T) {
	active := ui.NewSignal("a1")
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(16)).Children(func() {
			ant.Anchor(active, []ant.AnchorItem{{ID: "a1", Label: "概览"}, {ID: "a2", Label: "明细"}, {ID: "a3", Label: "设置"}})
		})
	}
	tt := ui.NewTester(view, 500, 240)
	tt.Frame()
	if err := tt.Click("明细"); err != nil {
		t.Fatalf("点击明细失败: %v", err)
	}
	tt.Frame()
	found := false
	for _, a := range tt.AccessAll() {
		if a.Name == "明细" && a.Current == ui.CurrentLocation {
			found = true
		}
	}
	if !found {
		t.Fatal("点击后 Anchor 当前项没有 aria-current=location 语义")
	}
}

// 通知所在子树经 ui.Dynamic 重建后，旧 Watch 会被清理；注册表必须在每次
// 构建时重新挂 Watch，否则关闭第一条后第二条不再上移（Round 2 新 P1）。
func TestNotificationStackSurvivesDynamicRebuild(t *testing.T) {
	a, b := ui.NewSignal(true), ui.NewSignal(true)
	rev := ui.NewSignal(0)
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Children(func() {
			ant.Notification(b, "构建失败", ant.NotificationDescription("请查看日志"))
			ui.Dynamic(func() {
				_ = rev.Get() // 外部重建触发：同一 open 信号、同一条登记
				ant.Notification(a, "部署完成", ant.NotificationDescription("v0.3.0 已上线"))
			})
		})
	}
	tt := ui.NewTester(view, 1280, 800)
	tt.Frame()
	tt.Frame()

	// 重建第一条通知（旧子树的 Watch 被清理，注册表里仍命中同一 open）。
	rev.Set(1)
	tt.Frame()
	tt.Frame()
	rb, ok := tt.Find("构建失败")
	if !ok {
		t.Fatal("重建后第二条通知丢失")
	}
	before := rb.Y
	a.Set(false)
	tt.Frame()
	tt.Frame()
	rb2, ok := tt.Find("构建失败")
	if !ok {
		t.Fatal("关闭重建后的第一条通知时第二条丢失")
	}
	if rb2.Y >= before {
		t.Fatalf("重建后关闭第一条，第二条未上移: before %.1f after %.1f", before, rb2.Y)
	}
}
