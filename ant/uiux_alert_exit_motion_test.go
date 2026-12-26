package ant_test

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXAlertCloseExitMotion：antd Alert 的 leave transition 同时收束
// max-height / opacity / padding-top / padding-bottom（各 300ms
// motionEaseInOutCirc；Alert 本身没有通用 margin-bottom）。旧实现只用
// style.Exit(Collapse, Opacity)：MyGo 的退出影子不重跑子级动态样式，标题与
// 描述停在原 y 等盒子裁掉；现在关闭会原地平移标题（8px 上内边距收到 0）、
// 连续收起高度与透明度，300ms 后才把整条提示从树上移除。退场一开始就从无障碍
// 树隐藏，且在途重复点关闭不会重复触发 AlertOnClose。
func TestUIUXAlertCloseExitMotion(t *testing.T) {
	closed := 0
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(s.Fill), s.Gap(8)).Children(func() {
			ant.Alert("即将关闭的提示", ant.AlertClosable(), ant.AlertOnClose(func() { closed++ }))
			ant.Alert("下方提示")
		})
	}
	tt := ui.NewTester(view, 480, 220)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("静止 Alert 不应请求帧")
	}
	title0 := fbuxRect(t, tt, "即将关闭的提示")
	below0 := fbuxRect(t, tt, "下方提示")

	if err := tt.Click("关闭"); err != nil {
		t.Fatalf("点击关闭失败：%v", err)
	}
	if closed != 1 {
		t.Fatalf("AlertOnClose 触发 %d 次，want 1", closed)
	}
	if !tt.FrameRequested() {
		t.Fatal("Alert 关闭应请求退场动画帧")
	}
	// 退场动画不该等到 300ms 后才从无障碍树消失。
	for _, n := range tt.Access().Nodes {
		if strings.Contains(n.Label, "即将关闭的提示") {
			t.Error("退场开始时提示仍在无障碍树中")
		}
	}
	// 视觉文本此时仍存在（正在裁切/淡出），读取布局确认已经上移。
	if !tt.HasText("即将关闭的提示") {
		t.Fatal("300ms 退场中提示文本被提前整体移除")
	}
	title1, ok := tt.Find("即将关闭的提示")
	if !ok {
		t.Fatal("退场首帧找不到提示标题")
	}
	if title1.Y >= title0.Y {
		t.Errorf("关闭首帧标题未开始上移：before=%.2f after=%.2f", title0.Y, title1.Y)
	}

	// 在途重复点关闭不重复回调（按钮仍保留绘制直到整条移除）。
	if err := tt.Click("关闭"); err == nil && closed != 1 {
		t.Errorf("退场途中再次点关闭，AlertOnClose 变成 %d 次", closed)
	}

	// 在 300ms 的退场帧序列里必须出现一帧：上下内边距已明显收束（标题上移），
	// 下方条目的 y 连续减小，但提示还没被整体移除。
	var midBelow float32
	movedAt := -1
	for i := 0; i < 12; i++ {
		tt.Advance(16 * time.Millisecond)
		title, ok := tt.Find("即将关闭的提示")
		if !ok {
			break
		}
		below := fbuxRect(t, tt, "下方提示")
		if title.Y <= title0.Y-4 && below.Y <= below0.Y-20 && movedAt < 0 {
			movedAt = i
			midBelow = below.Y
			if !tt.FrameRequested() {
				t.Error("退场中途应继续请求动画帧")
			}
		}
	}
	if movedAt < 0 {
		t.Error("退场帧序列中没有出现既上移标题又上移下方提示的中间帧")
	}

	// 退场结束：整条移除、布局回稳、无剩余帧请求。
	if tt.HasText("即将关闭的提示") {
		t.Error("300ms 后提示仍未移除")
	}
	if tt.FrameRequested() {
		t.Error("Alert 退场结束后仍请求帧")
	}
	belowEnd := fbuxRect(t, tt, "下方提示")
	if movedAt >= 0 && belowEnd.Y >= midBelow {
		t.Errorf("退场结束后下方提示未回到最终位置：mid=%.2f end=%.2f", midBelow, belowEnd.Y)
	}
	if closed != 1 {
		t.Errorf("AlertOnClose 共触发 %d 次，want 1", closed)
	}
}

// TestUIUXAlertCloseExitDescriptionPadding：with-description 的 20px 上内边距
// 同样在 leave 中收到 0——标题与其描述一起上移约 16px（同一 300ms 曲线），
// 而不是停在上方等盒子裁掉。
func TestUIUXAlertCloseExitDescriptionPadding(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(s.Fill)).Children(func() {
			ant.Alert("部署已完成", ant.AlertType(ant.StatusSuccess),
				ant.AlertDescription("v0.3.0 已上线到生产环境。"), ant.AlertClosable())
			ant.Alert("下方提示")
		})
	}
	tt := ui.NewTester(view, 900, 400)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	title0 := fbuxRect(t, tt, "部署已完成")
	desc0 := fbuxRect(t, tt, "v0.3.0 已上线到生产环境。")
	below0 := fbuxRect(t, tt, "下方提示")

	if err := tt.Click("关闭"); err != nil {
		t.Fatalf("点击关闭失败：%v", err)
	}
	movedAt := -1
	for i := 0; i < 12; i++ {
		tt.Advance(16 * time.Millisecond)
		title, ok := tt.Find("部署已完成")
		if !ok {
			break
		}
		desc, ok := tt.Find("v0.3.0 已上线到生产环境。")
		if !ok {
			t.Fatal("with-description 退场中途描述提前整体消失")
		}
		if title.Y <= title0.Y-10 && desc.Y <= desc0.Y-10 && movedAt < 0 {
			movedAt = i
		}
	}
	if movedAt < 0 {
		t.Error("with-description 退场帧序列中没有标题/描述一起随 20px 上内边距上移的中间帧")
	}
	if desc0.Y <= title0.Y {
		t.Error("with-description 的标题/描述原本应有上下间距")
	}
	if tt.HasText("部署已完成") {
		t.Error("with-description 300ms 退场结束后仍未移除")
	}
	if !tt.HasText("下方提示") {
		t.Error("with-description 退场完成后下方提示不应消失")
	}
	if below := fbuxRect(t, tt, "下方提示"); below.Y >= below0.Y {
		t.Error("退场结束后下方提示未上移")
	}
}

// TestUIUXAlertCloseReduceMotion：减少动态效果时与旧行为一致，点击后立即移除，
// 不请求动画帧。
func TestUIUXAlertCloseReduceMotion(t *testing.T) {
	closed := 0
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(s.Fill)).Children(func() {
			ant.Alert("立即关闭的提示", ant.AlertClosable(), ant.AlertOnClose(func() { closed++ }))
			ant.Alert("下方提示")
		})
	}
	tt := ui.NewTester(view, 480, 220)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.SetReduceMotion(true)
	tt.Frame()
	tt.Frame()
	if err := tt.Click("关闭"); err != nil {
		t.Fatalf("点击关闭失败：%v", err)
	}
	if tt.HasText("立即关闭的提示") {
		t.Error("ReduceMotion 下关闭应立即移除提示")
	}
	if tt.FrameRequested() {
		t.Error("ReduceMotion 下关闭不应请求退场帧")
	}
	if closed != 1 {
		t.Errorf("ReduceMotion 下 AlertOnClose 触发 %d 次，want 1", closed)
	}
}

// TestUIUXAlertCloseIconHoverColorTransition：antd 6.7.2
// alert/style/index.js:170-175 的关闭图标声明 `transition: color 200ms`
// （未写 timing-function → CSS 默认 ease），hover 由 colorIcon 过渡到
// colorIconHover。本库关闭按钮只在父级 TextColor/Hover 间硬切，图标继承色
// 因此也瞬间跳变。给关闭按钮挂 200ms EaseCSS Colors；不碰 Alert 退场的
// 300ms alertMotion（在另一个 el 上）。
func TestUIUXAlertCloseIconHoverColorTransition(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(s.Fill)).Children(func() {
			ant.Alert("即将关闭的提示", ant.AlertClosable())
		})
	}, 480, 140)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("静止 Alert 不应请求帧")
	}
	var btn ui.AccessInfo
	for _, a := range tt.AccessAll() {
		if a.Name == "关闭" && a.Role == ui.RoleButton {
			btn = a
			break
		}
	}
	if btn.Bounds.W == 0 {
		t.Fatal("找不到 Alert 关闭按钮")
	}
	// 关闭图标是 16×16 的矢量叉号，用按钮矩形内最深像素的 RGB 和作为
	// 文字色（TextTertiary → Text）的连续量：越深越小。
	minSum := func() int { return uploadMinRGBSum(tt.Image(), btn.Bounds) }
	before := minSum()
	tt.MoveTo(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Alert 关闭按钮 hover 应启动 200ms 文字色过渡并请求帧")
	}
	first := minSum()
	if first == before {
		t.Errorf("Alert 关闭图标 hover 首帧仍为初始色：minSum=%d", first)
	}
	hoverSamples := []int{first}
	for i := 0; i < 24 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		hoverSamples = append(hoverSamples, minSum())
	}
	if tt.FrameRequested() {
		t.Fatal("Alert 关闭图标 hover 过渡超过预期帧仍未停稳")
	}
	final := hoverSamples[len(hoverSamples)-1]
	if before < 400 || before > 470 {
		t.Errorf("Alert 关闭图标初始 minSum=%d，want colorIcon≈434", before)
	}
	if final < 130 || final > 190 {
		t.Errorf("Alert 关闭图标 hover 终态 minSum=%d，want colorIconHover≈155", final)
	}
	hasMiddle := false
	for _, v := range hoverSamples {
		if v != before && v != final {
			hasMiddle = true
			break
		}
	}
	if !hasMiddle {
		t.Errorf("Alert 关闭图标 hover 应经过中间色：before=%d samples=%v", before, hoverSamples)
	}
	// 指针移出：同样请求帧，200ms 平滑回到初始图标色。
	tt.MoveTo(ui.Point{X: 4, Y: 4})
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Alert 关闭按钮 hover 移出应启动回程过渡并请求帧")
	}
	leaveSamples := []int{minSum()}
	for i := 0; i < 24 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		leaveSamples = append(leaveSamples, minSum())
	}
	if tt.FrameRequested() {
		t.Fatal("Alert 关闭图标移出过渡超过预期帧仍未停稳")
	}
	if got := leaveSamples[len(leaveSamples)-1]; got != before {
		t.Errorf("Alert 关闭图标移出终态 minSum=%d，want 初始 %d", got, before)
	}
	hasMiddle = false
	for _, v := range leaveSamples {
		if v != final && v != before {
			hasMiddle = true
			break
		}
	}
	if !hasMiddle {
		t.Errorf("Alert 关闭图标移出应经过中间色：final=%d samples=%v", final, leaveSamples)
	}
}
