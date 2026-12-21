package antmobile

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 复审 2-2：主题在 ui.Watch 的 apply 里换代（gallery 真实写法），正在显示的
// 命令式 Dialog 必须保留并重放；不能跟着旧 apply 的 owner 一起销毁且无回调。
func TestImperativeDialogSurvivesThemeRebuild(t *testing.T) {
	dark := ui.NewSignal(false)
	rev := ui.NewSignal(0)
	confirmed, canceled, closed := 0, 0, 0
	view := func() {
		ui.Watch(dark.Get, func(d bool, _ bool) {
			if d {
				Apply(Dark())
			} else {
				Apply(Light())
			}
			rev.Update(func(n int) int { return n + 1 })
		})
		ui.DynamicOn(rev.Get, func(int) {
			Button("打开确认", ButtonOnClick(func() {
				DialogConfirm("确认", "主题切换保留",
					DialogOnConfirm(func() { confirmed++ }),
					DialogOnCancel(func() { canceled++ }),
					DialogOnClose(func() { closed++ }))
			}))
		})
	}
	tt := ui.NewTester(view, 390, 600)
	tt.Frame()
	tt.Frame()
	if err := tt.Click("打开确认"); err != nil {
		t.Fatalf("点击打开确认: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if _, found := tt.Find("主题切换保留"); !found {
		t.Fatalf("确认框未显示：texts=%v", tt.Texts())
	}

	dark.Set(true)
	tt.Frame()
	tt.Frame()
	tt.Frame()
	if _, found := tt.Find("主题切换保留"); !found {
		t.Fatalf("主题重建后正在显示的 Dialog 被丢掉：texts=%v", tt.Texts())
	}
	if confirmed+canceled+closed != 0 {
		t.Fatalf("仅仅主题重建不应触发关闭回调：ok=%d cancel=%d close=%d", confirmed, canceled, closed)
	}
	if err := tt.Click(loc().Cancel); err != nil {
		t.Fatalf("重放后的 Dialog 取消按钮应可点: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if canceled != 1 || closed != 1 || confirmed != 0 {
		t.Fatalf("取消后回调 ok=%d cancel=%d close=%d, want 0/1/1", confirmed, canceled, closed)
	}
	if _, found := tt.Find("主题切换保留"); found {
		t.Fatalf("取消后 Dialog 应移除：texts=%v", tt.Texts())
	}
}

// 复审 2-2：只在 Show 分支里调用 Sub 安装过宿主；分支卸载后宿主不能跟着
// 丢掉。先验证已打开的 Dialog 在卸载时重放，再验证之后从外层回调弹窗。
func TestDialogHostSurvivesSubShowBranchUnmount(t *testing.T) {
	show := ui.NewSignal(true)
	confirmed := 0
	view := func() {
		ui.Show(show, func() {
			Sub(Light()).Children(func() {
				Button("分支弹窗", ButtonOnClick(func() {
					DialogAlert("提示", "分支内已打开", DialogOnConfirm(func() { confirmed++ }))
				}))
			})
		})
		Button("卸载后弹窗", ButtonOnClick(func() {
			DialogAlert("提示", "Show 卸载后仍可弹", DialogOnConfirm(func() { confirmed++ }))
		}))
	}
	tt := ui.NewTester(view, 390, 500)
	tt.Frame()
	tt.Frame()
	if err := tt.Click("分支弹窗"); err != nil {
		t.Fatalf("点击分支弹窗: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if _, found := tt.Find("分支内已打开"); !found {
		t.Fatalf("分支内 Dialog 未显示：texts=%v", tt.Texts())
	}
	show.Set(false)
	tt.Frame()
	tt.Frame()
	tt.Frame()
	if _, found := tt.Find("分支内已打开"); !found {
		t.Fatalf("Show 分支卸载后正在显示的 Dialog 被丢掉：texts=%v", tt.Texts())
	}
	if err := tt.Click(loc().Ok); err != nil {
		t.Fatalf("重放 Dialog 的确定按钮应可点: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if confirmed != 1 {
		t.Fatalf("分支内 Dialog 确认回调 = %d, want 1", confirmed)
	}
	if err := tt.Click("卸载后弹窗"); err != nil {
		t.Fatalf("Show 卸载后外层按钮应可点: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if _, found := tt.Find("Show 卸载后仍可弹"); !found {
		t.Fatalf("Show 分支卸载后宿主丢失，后续回调无法弹窗：texts=%v", tt.Texts())
	}
	if err := tt.Click(loc().Ok); err != nil {
		t.Fatalf("点击确定: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if confirmed != 2 {
		t.Fatalf("Show 卸载后弹窗确认回调 = %d, want 2", confirmed)
	}
}

// 复审 2-2：Dynamic 分支内 Sub 安装的宿主随分支卸载后，外层按钮回调仍可弹。
func TestDialogHostSurvivesSubDynamicBranchUnmount(t *testing.T) {
	show := ui.NewSignal(true)
	confirmed := 0
	view := func() {
		ui.Dynamic(func() {
			if show.Get() {
				Sub(Light()).Children(func() {
					Button("动态分支", ButtonOnClick(func() {}))
				})
			}
		})
		Button("动态卸载后弹窗", ButtonOnClick(func() {
			DialogAlert("提示", "Dynamic 卸载后仍可弹", DialogOnConfirm(func() { confirmed++ }))
		}))
	}
	tt := ui.NewTester(view, 390, 500)
	tt.Frame()
	tt.Frame()
	show.Set(false)
	tt.Frame()
	tt.Frame()
	tt.Frame()
	if err := tt.Click("动态卸载后弹窗"); err != nil {
		t.Fatalf("Dynamic 分支卸载后外层按钮应可点: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if _, found := tt.Find("Dynamic 卸载后仍可弹"); !found {
		t.Fatalf("Dynamic 分支卸载后宿主丢失，后续回调无法弹窗：texts=%v", tt.Texts())
	}
	if err := tt.Click(loc().Ok); err != nil {
		t.Fatalf("点击确定: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if confirmed != 1 {
		t.Fatalf("Dynamic 卸载后弹窗确认回调 = %d, want 1", confirmed)
	}
}

// 复审 2-4：同一回调里 DialogAlert(); DialogClear()，After(0) 里仍 pending
// 的请求必须按 generation 丢弃，不能清空后又冒出来。
func TestDialogClearDropsPendingAfterRequest(t *testing.T) {
	confirmed := 0
	view := func() {
		Apply(Light())
		Button("弹完立即清", ButtonOnClick(func() {
			DialogAlert("提示", "不应出现的待入队弹窗")
			DialogClear()
		}))
		Button("清后再弹", ButtonOnClick(func() {
			DialogAlert("提示", "清楚后仍可正常弹窗", DialogOnConfirm(func() { confirmed++ }))
		}))
	}
	tt := ui.NewTester(view, 390, 500)
	tt.Frame()
	tt.Frame()
	if err := tt.Click("弹完立即清"); err != nil {
		t.Fatalf("点击弹完立即清: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if _, found := tt.Find("不应出现的待入队弹窗"); found {
		t.Fatalf("DialogClear 没有丢弃同回调里 pending 的 Dialog：texts=%v", tt.Texts())
	}
	if len(tt.Texts()) == 0 {
		t.Fatal("视图文本不应为空")
	}
	if err := tt.Click("清后再弹"); err != nil {
		t.Fatalf("清空后再次点击弹窗: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if _, found := tt.Find("清楚后仍可正常弹窗"); !found {
		t.Fatalf("DialogClear 之后的新弹窗应正常显示：texts=%v", tt.Texts())
	}
	if err := tt.Click(loc().Ok); err != nil {
		t.Fatalf("点击确定: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if confirmed != 1 {
		t.Fatalf("清空后新弹窗确认回调 = %d, want 1", confirmed)
	}
}

// 复审 2-3：Sub(WithPrimary(red)) 内的输入事件回调同步弹 Dialog，宿主是
// 窗口兄弟层，但弹出内容仍要捕获并使用调用处的局部主题 / Token。
func TestSubImperativeDialogKeepsLocalTheme(t *testing.T) {
	red := s.RGB(255, 0, 0)
	var gotAccent s.Color
	var gotPrimary s.Color
	var got *MobileToken
	bodyCalls := 0
	view := func() {
		Apply(Light())
		Sub(Light(WithPrimary(red))).Children(func() {
			Button("红主题弹窗", ButtonOnClick(func() {
				DialogAlert("提示", "局部主题弹窗", DialogBody(func(body ui.Element) {
					bodyCalls++
					c := ui.Current()
					tok := tokenOf(c)
					if tok != nil {
						got = tok
						gotPrimary = tok.Primary
					}
					gotAccent = c.Theme().Accent
				}))
			}))
		})
	}
	tt := ui.NewTester(view, 390, 500)
	tt.Frame()
	tt.Frame()
	if err := tt.Click("红主题弹窗"); err != nil {
		t.Fatalf("点击红主题弹窗: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if _, found := tt.Find("局部主题弹窗"); !found {
		t.Fatalf("Sub 内回调的命令式 Dialog 未显示：texts=%v", tt.Texts())
	}
	if bodyCalls != 1 {
		t.Fatalf("DialogBody 构建次数 = %d, want 1", bodyCalls)
	}
	if got == nil || gotAccent != red || gotPrimary != red {
		t.Fatalf("Sub 内命令式 Dialog 未捕获局部主题：accent=%v primary=%v want %v", gotAccent, gotPrimary, red)
	}
	if err := tt.Click(loc().Ok); err != nil {
		t.Fatalf("点击确定: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if _, found := tt.Find("局部主题弹窗"); found {
		t.Fatalf("Dialog 确认后仍显示：texts=%v", tt.Texts())
	}
}

// 复审 2-3：Modal 同样要在 Sub 的局部主题下构建（看主按钮的实心底色）。
func TestSubImperativeModalKeepsLocalTheme(t *testing.T) {
	red := s.RGB(255, 0, 0)
	confirmed := 0
	view := func() {
		Apply(Light())
		Sub(Light(WithPrimary(red))).Children(func() {
			Button("红主题模态", ButtonOnClick(func() {
				ModalShow("提示", "局部主题模态", ModalOnConfirm(func() { confirmed++ }))
			}))
		})
	}
	tt := ui.NewTester(view, 390, 500)
	tt.Frame()
	tt.Frame()
	if err := tt.Click("红主题模态"); err != nil {
		t.Fatalf("点击红主题模态: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if _, found := tt.Find("局部主题模态"); !found {
		t.Fatalf("Sub 内回调的命令式 Modal 未显示：texts=%v", tt.Texts())
	}
	r, found := tt.Find(loc().Ok)
	if !found {
		t.Fatalf("Modal 的主按钮应可定位：texts=%v", tt.Texts())
	}
	img := tt.Image()
	sawRed := false
	for y := int(r.Y) + 4; y < int(r.Y+r.H)-4; y++ {
		for x := int(r.X) + 4; x < int(r.X+r.W)-4; x++ {
			px := img.RGBAAt(x, y)
			if px.R > 200 && px.G < 80 && px.B < 80 {
				sawRed = true
			}
		}
	}
	if !sawRed {
		t.Fatalf("Modal 主按钮没有局部主题红色：rect=%v", r)
	}
	if err := tt.Click(loc().Ok); err != nil {
		t.Fatalf("点击确定: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if confirmed != 1 {
		t.Fatalf("Modal 确认回调 = %d, want 1", confirmed)
	}
}
