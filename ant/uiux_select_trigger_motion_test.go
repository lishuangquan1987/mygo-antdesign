package ant_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// TestUIUXMotionSelectTriggerHoverTransition：antd 6.7.2 `.ant-select` 根
// `transition: all 300ms`（select/style/select-input.js:104，未写
// timing-function → CSS 默认 ease）覆盖 hover 的描边色。v1 原先逐帧直接
// 换色；本轮 selectCore 挂 MotionSelectTrigger 的 Colors Transition 后，
// 悬停首帧仍是基色，80ms 中间，320ms 到 hoverBorderColor(#4096ff)，移出
// 同样按 300ms 回默认 #d9d9d9 且到位停帧。
func TestUIUXMotionSelectTriggerHoverTransition(t *testing.T) {
	city := "北京"
	tt := ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(24).Children(func() {
			ant.Select(c, &city, []string{"北京", "上海"}, ant.AriaLabel("城市"))
		})
	}, 360, 120)
	tt.Frame()
	tt.Move(2, 2)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RolePopUpButton, "城市")
	if !ok {
		t.Fatal("找不到 Select 触发器")
	}
	b := info.Bounds
	cx, top := int(b.X+b.W/2), int(b.Y)
	px := func() color.RGBA {
		return tt.Image().RGBAAt(cx, top)
	}
	base := color.RGBA{R: 217, G: 217, B: 217, A: 255}
	if !uiuxMotionRGB(px(), base.R, base.G, base.B) {
		t.Fatalf("hover 前 Select 描边 = %v，want #d9d9d9", px())
	}
	if tt.FramePending() {
		t.Fatal("静止 Select 不应请求帧")
	}
	tt.Move(b.X+b.W/2, b.Y+b.H/2)
	if got := px(); !uiuxMotionRGB(got, 217, 217, 217) {
		t.Fatalf("Select hover 首帧已从基色起跳：%v", got)
	}
	if !tt.FramePending() {
		t.Fatal("Select hover 应启动 300ms 描边过渡")
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	if mid := px(); !uiuxMotionRGB(mid, 149, 187, 234) {
		t.Fatalf("Select hover 80ms 描边 = %v，want CSS ease 中间色 rgb(149 187 234)", mid)
	}
	if !tt.FramePending() {
		t.Fatal("Select hover 80ms 过渡应仍在进行")
	}
	tt.Advance(240 * time.Millisecond)
	tt.Frame()
	if got := px(); !uiuxMotionRGB(got, 64, 150, 255) {
		t.Fatalf("Select hover 320ms 描边 = %v，want #4096ff", got)
	}
	if tt.FramePending() {
		t.Fatal("Select hover 过渡结束后仍请求帧")
	}
	tt.Move(2, 2)
	if got := px(); !uiuxMotionRGB(got, 64, 150, 255) {
		t.Fatalf("Select 移出首帧描边已跳回：%v", got)
	}
	if !tt.FramePending() {
		t.Fatal("Select 移出应启动 300ms 描边过渡")
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	if mid := px(); !uiuxMotionRGB(mid, 132, 180, 238) {
		t.Fatalf("Select 移出 80ms 描边 = %v，want CSS ease 中间色 rgb(132 180 238)", mid)
	}
	tt.Advance(240 * time.Millisecond)
	tt.Frame()
	if got := px(); !uiuxMotionRGB(got, 217, 217, 217) {
		t.Fatalf("Select 移出 320ms 描边 = %v，want #d9d9d9", got)
	}
	if tt.FramePending() {
		t.Fatal("Select 移出过渡结束后仍请求帧")
	}
}

// TestUIUXMotionSelectTriggerFocusTransition：同一根节点 transition:all
// 300ms 也包括 focus 状态的主色描边（#1677ff，activeBorderColor）与 2px
// 10% 焦点阴影（Colors+Shadows
// Transition）。测试用 WithoutFocusRing 关掉 MyGo 自己的 FocusRing，才能
// 单独观察 antd 的 box-shadow：focus 首帧描边仍旧色、阴影未出现；80ms
// 描边与阴影都是中间态；300ms 描边 #1677ff、阴影 rgb(231,241,255) 并停帧；
// Tab 到后置按钮后首帧保持终态，300ms 描边回 #d9d9d9、阴影回白并停帧。
func TestUIUXMotionSelectTriggerFocusTransition(t *testing.T) {
	city := "北京"
	tt := ui.NewTester(func(c *ui.Context) {
		ant.Apply(c, ant.Light(ant.WithoutFocusRing()))
		ui.Column(c).Padding(24).Children(func() {
			ant.Select(c, &city, []string{"北京", "上海"}, ant.AriaLabel("城市"))
			ui.Button(c, "后")
		})
	}, 360, 140)
	tt.Frame()
	tt.Move(2, 2)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RolePopUpButton, "城市")
	if !ok {
		t.Fatal("找不到 Select 触发器")
	}
	b := info.Bounds
	cx, top := int(b.X+b.W/2), int(b.Y)
	pxBorder := func() color.RGBA { return tt.Image().RGBAAt(cx, top) }
	pxShadow := func() color.RGBA { return tt.Image().RGBAAt(cx, top-1) }
	if !uiuxMotionRGB(pxBorder(), 217, 217, 217) || !uiuxMotionRGB(pxShadow(), 255, 255, 255) {
		t.Fatalf("初始 Select 描边/焦点阴影 = %v/%v，want #d9d9d9/白", pxBorder(), pxShadow())
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	info, _ = tt.AccessByRole(ui.RolePopUpButton, "城市")
	if !info.Focused {
		t.Fatal("Tab 后 Select 触发器未获得焦点")
	}
	if !uiuxMotionRGB(pxBorder(), 217, 217, 217) {
		t.Fatalf("focus 首帧描边已跳：%v", pxBorder())
	}
	if !uiuxMotionRGB(pxShadow(), 255, 255, 255) {
		t.Fatalf("focus 首帧焦点阴影已出现：%v", pxShadow())
	}
	if !tt.FramePending() {
		t.Fatal("focus 应启动 300ms 描边与焦点阴影过渡")
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	if mid := pxBorder(); !uiuxMotionRGB(mid, 130, 173, 234) {
		t.Fatalf("focus 80ms 描边 = %v，want CSS ease 中间色 rgb(130 173 234)", mid)
	}
	if mid := pxShadow(); !uiuxMotionNearRGB(mid, 244, 249, 255, 1) {
		t.Fatalf("focus 80ms 阴影点 = %v，want 中间色 ≈rgb(244 249 255)", mid)
	}
	if !tt.FramePending() {
		t.Fatal("focus 80ms 过渡应仍在进行")
	}
	tt.Advance(220 * time.Millisecond)
	tt.Frame()
	if got := pxBorder(); !uiuxMotionRGB(got, 22, 119, 255) {
		t.Fatalf("focus 300ms 描边 = %v，want activeBorderColor #1677ff", got)
	}
	if got := pxShadow(); !uiuxMotionNearRGB(got, 231, 241, 255, 2) {
		t.Fatalf("focus 300ms 阴影点 = %v，want ≈rgb(231 241 255)", got)
	}
	if tt.FramePending() {
		t.Fatal("focus 过渡结束后仍请求帧")
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	info, _ = tt.AccessByRole(ui.RolePopUpButton, "城市")
	if info.Focused {
		t.Fatal("Tab 离开 Select 后仍 focused")
	}
	if got := pxBorder(); !uiuxMotionRGB(got, 22, 119, 255) {
		t.Fatalf("blur 首帧描边已跳：%v", got)
	}
	if got := pxShadow(); !uiuxMotionNearRGB(got, 231, 241, 255, 2) {
		t.Fatalf("blur 首帧焦点阴影已消失：%v", got)
	}
	if !tt.FramePending() {
		t.Fatal("blur 应启动 300ms 描边与焦点阴影淡出")
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	if mid := pxBorder(); !uiuxMotionRGB(mid, 109, 163, 238) {
		t.Fatalf("blur 80ms 描边 = %v，want CSS ease 中间色 rgb(109 163 238)", mid)
	}
	if mid := pxShadow(); !uiuxMotionNearRGB(mid, 242, 248, 255, 1) {
		t.Fatalf("blur 80ms 阴影点 = %v，want 中间色 ≈rgb(242 248 255)", mid)
	}
	if !tt.FramePending() {
		t.Fatal("blur 80ms 过渡应仍在进行")
	}
	tt.Advance(220 * time.Millisecond)
	tt.Frame()
	if got := pxBorder(); !uiuxMotionRGB(got, 217, 217, 217) {
		t.Fatalf("blur 300ms 描边 = %v，want #d9d9d9", got)
	}
	if got := pxShadow(); !uiuxMotionRGB(got, 255, 255, 255) {
		t.Fatalf("blur 300ms 阴影点 = %v，want 白", got)
	}
	if tt.FramePending() {
		t.Fatal("blur 过渡结束后仍请求帧")
	}
}
