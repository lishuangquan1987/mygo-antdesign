package ant_test

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// mentionsOptionPoint returns a point in the blank right part of a Mentions
// option row (away from its text), for sampling the row's background.
func mentionsOptionPoint(t *testing.T, tt *ui.Tester, label string) ui.Point {
	t.Helper()
	for _, n := range tt.Access().Nodes {
		if strings.Contains(n.Label, label) && n.Bounds.W > 80 {
			return ui.Point{
				X: float32(n.Bounds.X+n.Bounds.W) - 8,
				Y: float32(n.Bounds.Y + n.Bounds.H/2),
			}
		}
	}
	t.Fatalf("找不到 Mentions 选项 %q 的整行 bounds", label)
	return ui.Point{}
}

// TestUIUXMentionsOptionColorTransition：antd mentions/style/index.js:54-68
// 给候选行的 background-color 300ms ease 过渡；本库此前键盘高亮与
// 悬停都是硬切。现在按同一 300ms EaseCSS 插值：键盘把高亮从张三移到张四时，
// 张三从选中蓝底逐帧回到面板底色、张四到达蓝底；鼠标悬停另一项时从面板底色
// 平滑过渡到 hover 底，两者都会逐帧请求、300ms 后停稳。
func TestUIUXMentionsOptionColorTransition(t *testing.T) {
	value := ui.NewSignal("@")
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(16)).Children(func() {
			ant.Mentions(value, []string{"张三", "张四", "李四"})
		})
	}
	tt := ui.NewTester(view, 480, 220)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.ClickAt(ui.Point{X: 80, Y: 32})
	tt.Type("张")
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("Mentions 打开动画已结束仍请求帧")
	}

	first := mentionsOptionPoint(t, tt, "张三")
	// 键入「张」后候选只剩张三、张四；初始 active 是张三，张四这时候是普通项。
	plain := mentionsOptionPoint(t, tt, "张四")
	sample := func(p ui.Point) uint32 { return uiuxPx(tt.Image(), p.X, p.Y) }
	activeColor := sample(first)
	plainColor := sample(plain)
	if activeColor == plainColor {
		t.Fatalf("首项初始高亮背景应与普通项不同：active=%06x plain=%06x", activeColor, plainColor)
	}

	// 键盘把 active 从第一项移到第二项：第一项从高亮蓝底过渡回面板底色。
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("Mentions 键盘移动高亮应启动颜色过渡并请求帧")
	}
	afterKey := sample(first)
	if afterKey == activeColor || afterKey == plainColor {
		t.Errorf("按键后首项背景未进入过渡中间态：got=%06x start=%06x end=%06x", afterKey, activeColor, plainColor)
	}
	tt.Advance(48 * time.Millisecond)
	mid := sample(first)
	if mid == activeColor || mid == plainColor || mid == afterKey {
		t.Errorf("48ms 后首项背景应继续在起止之间插值：got=%06x start=%06x afterKey=%06x end=%06x", mid, activeColor, afterKey, plainColor)
	}
	if !tt.FrameRequested() {
		t.Error("Mentions 颜色过渡中途应继续请求帧")
	}
	tt.Advance(300 * time.Millisecond)
	settled := sample(first)
	if settled != plainColor {
		t.Errorf("300ms 后首项背景应回到面板底色：got=%06x want=%06x", settled, plainColor)
	}
	if got := sample(plain); got != activeColor {
		t.Errorf("键盘高亮新项应到达选中底色：got=%06x want=%06x", got, activeColor)
	}
	if tt.FrameRequested() {
		t.Error("Mentions 高亮颜色过渡结束后仍请求帧")
	}

	// 悬停普通项：从面板底色平滑过渡到 hover 背景（同一 CSS 过渡）。
	if err := tt.Hover("张三"); err != nil {
		t.Fatalf("悬停候选失败：%v", err)
	}
	if !tt.FrameRequested() {
		t.Fatal("Mentions 候选悬停应启动背景色过渡")
	}
	hover0 := sample(first)
	tt.Advance(48 * time.Millisecond)
	hoverMid := sample(first)
	if hoverMid == hover0 || hoverMid == plainColor {
		t.Errorf("悬停 48ms 的背景应处于 hover 过渡中：hover0=%06x mid=%06x start=%06x", hover0, hoverMid, plainColor)
	}
	tt.Advance(300 * time.Millisecond)
	hoverEnd := sample(first)
	if hoverEnd == plainColor || hoverEnd == hoverMid {
		t.Errorf("悬停结束后应到达稳定 hover 底色：end=%06x mid=%06x plain=%06x", hoverEnd, hoverMid, plainColor)
	}
	if tt.FrameRequested() {
		t.Error("Mentions 悬停颜色过渡结束后仍请求帧")
	}
}
