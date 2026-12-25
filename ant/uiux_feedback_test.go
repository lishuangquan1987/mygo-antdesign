package ant_test

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// fbuxSettle 在点击/打开后推进动画并稳定布局（与 gallery 截图测试的等待方式一致）。
func fbuxSettle(tt *ui.Tester, d time.Duration) {
	tt.Frame()
	tt.Advance(d)
	tt.Frame()
	tt.Frame()
}

func fbuxRect(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(name)
	if !ok {
		t.Fatalf("找不到 %q（texts=%v）", name, tt.Texts())
	}
	return r
}

func fbuxCloseBounds(tt *ui.Tester) (ui.Rect, bool) {
	name := ant.CurrentLocale().Close
	for _, a := range tt.AccessAll() {
		if a.Name == name && a.Bounds.W > 0 {
			return a.Bounds, true
		}
	}
	return ui.Rect{}, false
}

func fbuxAccessNamed(tt *ui.Tester, name string) (ui.AccessInfo, bool) {
	for _, a := range tt.AccessAll() {
		if a.Name == name {
			return a, true
		}
	}
	return ui.AccessInfo{}, false
}

func fbuxPixel(tt *ui.Tester, x, y float32) (uint8, uint8, uint8) {
	p := tt.Image().RGBAAt(int(x), int(y))
	return p.R, p.G, p.B
}

func fbuxNearRGB(r, g, b uint8, want s.Color, tol int) bool {
	d := func(a uint8, c uint8) int {
		if a > c {
			return int(a) - int(c)
		}
		return int(c) - int(a)
	}
	return d(r, want.R) <= tol && d(g, want.G) <= tol && d(b, want.B) <= tol
}

func fbuxNearPx(a, b uint8, tol int) bool {
	if a > b {
		return int(a)-int(b) <= tol
	}
	return int(b)-int(a) <= tol
}

func fbuxAbs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// FB-01 / FB-17：Modal 在窄窗内应收缩进视口（左右 16px 安全距），且默认
// top:100px（不是垂直居中），关闭按钮落在窗口内。
func TestUIUXModalNarrowWindow(t *testing.T) {
	open := ui.NewSignal(false)
	view := func() {
		ant.Apply(ant.Light())
		root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(12))
		root.Children(func() {
			ant.Button("打开对话框", ant.Primary(), ant.OnClick(func() { open.Set(true) }))
			ant.Modal(open, "确认操作", func() { ant.Paragraph("此操作不可撤销，是否继续？") })
		})
	}
	tt := ui.NewTester(view, 480, 420)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if err := tt.Click("打开对话框"); err != nil {
		t.Fatalf("打开 Modal 失败: %v", err)
	}
	fbuxSettle(tt, 500*time.Millisecond)

	title := fbuxRect(t, tt, "确认操作")
	// 480 宽：背板左右各 16，面板宽 448，内容左 24 → 标题 x=40。
	if title.X < 24 || title.X+title.W > 456 {
		t.Errorf("窄窗 Modal 标题框越界: x=%.1f w=%.1f（窗口 480，左右应各留 16）", title.X, title.W)
	}
	if title.Y < 108 || title.Y > 134 {
		t.Errorf("Modal 默认应为 antd 的 top:100px（标题 y≈120），实际 y=%.1f", title.Y)
	}
	if b, ok := fbuxCloseBounds(tt); !ok {
		t.Error("找不到 Modal 关闭按钮")
	} else if b.X < 0 || b.X+b.W > 480 || b.Y < 0 {
		t.Errorf("窄窗 Modal 关闭按钮越界: %+v", b)
	}
	okR := fbuxRect(t, tt, "确定")
	if okR.X+okR.W > 456 {
		t.Errorf("窄窗 Modal 确定按钮越界: x=%.1f w=%.1f", okR.X, okR.W)
	}
}

// FB-02：长正文不把弹窗撑出窗口；正文内部滚动可到达末尾按钮，头部/底部按钮
// 始终留在窗口内。
func TestUIUXModalLongBodyScrolls(t *testing.T) {
	open := ui.NewSignal(true)
	clicked := 0
	view := func() {
		ant.Apply(ant.Light())
		ant.Modal(open, "很长的对话框", func() {
			for i := 0; i < 24; i++ {
				ant.Paragraph("这是第段较长的正文内容，用来验证弹窗内容达到窗口高度上限时能否滚动阅读，而不是被裁掉。")
			}
			ant.Button("正文末尾按钮", ant.OnClick(func() { clicked++ }))
		})
	}
	tt := ui.NewTester(view, 900, 500)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	fbuxSettle(tt, 500*time.Millisecond)

	okR := fbuxRect(t, tt, "确定")
	if okR.Y+okR.H > 500 {
		t.Fatalf("长正文时底部操作按钮被撑出窗口: %+v", okR)
	}
	// 在正文区域滚轮到底（正文 ScrollView 在标题与底部按钮之间）。
	for i := 0; i < 10; i++ {
		tt.Scroll(ui.Point{X: 450, Y: 260}, 0, 2000)
		tt.Frame()
	}
	end, ok := tt.Find("正文末尾按钮")
	if !ok {
		t.Fatal("滚动后仍找不到正文末尾按钮")
	}
	if end.Y < 0 || end.Y+end.H > 500 {
		t.Fatalf("正文滚动后末尾按钮仍不可见: %+v（窗口高 500）", end)
	}
	if err := tt.Click("正文末尾按钮"); err != nil {
		t.Fatalf("滚动后点击正文末尾按钮失败: %v", err)
	}
	tt.Frame()
	if clicked != 1 {
		t.Errorf("正文末尾按钮点击回调 %d 次，期望 1", clicked)
	}
	if r, ok := tt.Find("确定"); !ok || r.Y+r.H > 500 {
		t.Errorf("滚动正文后底部操作按钮应仍可见: %+v ok=%v", r, ok)
	}
}

// FB-03：Confirm 默认 416 宽（104 单位）、无关闭按钮、标题左侧 22px warning
// 图标 + 12px 间距（标题 x≈300，而非 214/248/266）。
func TestUIUXConfirmDefaults(t *testing.T) {
	open := ui.NewSignal(true)
	view := func() {
		ant.Apply(ant.Light())
		ant.Confirm(open, "删除项目", ant.ConfirmContent("此操作不可撤销，是否继续？"),
			ant.ConfirmDanger(), ant.ModalOnOk(func() {}))
	}
	tt := ui.NewTester(view, 900, 600)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	fbuxSettle(tt, 500*time.Millisecond)

	title := fbuxRect(t, tt, "删除项目")
	// 900 宽：面板 416 居中 → x=242；内容 padding 24 → 266；图标 22 + 间距 12 → 300。
	if title.X < 294 || title.X > 306 {
		t.Errorf("Confirm 标题 x=%.1f，期望 ≈300（宽 416 + 24 内距 + 22 图标 + 12 间距）", title.X)
	}
	if title.Y < 108 || title.Y > 134 {
		t.Errorf("Confirm 标题 y=%.1f，期望 ≈120（top 100 + 容器上内距 20）", title.Y)
	}
	desc := fbuxRect(t, tt, "此操作不可撤销，是否继续？")
	if fbuxAbs(desc.X-title.X) > 1 {
		t.Errorf("Confirm 描述应与标题左对齐: title.x=%.1f desc.x=%.1f", title.X, desc.X)
	}
	// 默认不渲染关闭按钮（antd ConfirmDialog closable 默认 false）。
	if a, ok := fbuxAccessNamed(tt, ant.CurrentLocale().Close); ok {
		t.Errorf("Confirm 默认不应有关闭按钮，却找到 %q（%+v）", a.Name, a.Bounds)
	}
	// 图标区域应为 warning 色（采样图标左缘内侧，避开中央白色感叹号）。
	want := ant.Light().Warning
	r, g, b := fbuxPixel(tt, title.X-29, title.Y+title.H/2)
	if !fbuxNearRGB(r, g, b, want, 14) {
		t.Errorf("Confirm 图标位置像素 rgb(%d,%d,%d)，期望 warning 色 rgb(%d,%d,%d)", r, g, b, want.R, want.G, want.B)
	}
	// 仍需有取消/确定两个操作按钮。
	fbuxRect(t, tt, "取消")
	fbuxRect(t, tt, "确定")
}

// FB-06：Tooltip 默认最大宽度 250 并换行（不再 SingleLine 截断）；短提示仍应
// 居中在锚点附近（回归：不可因作用域主题包裹把锚点撑成整行）。
func TestUIUXTooltipDefaultMaxWidth(t *testing.T) {
	const long = "这是一段较长的提示文案，超过最大宽度后会自动换行显示，避免气泡变得过宽遮挡内容。"
	view := func() {
		ant.Apply(ant.Light())
		root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(12))
		root.Children(func() {
			ant.Tooltip("删除后不可恢复", func() { ant.Button("悬停提示") })
			ant.Tooltip(long, func() { ant.Button("长提示按钮") })
		})
	}
	tt := ui.NewTester(view, 420, 360)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// 短提示：气泡应居中于按钮附近（锚点未被撑宽）。
	shortBtn := fbuxRect(t, tt, "悬停提示")
	tt.MoveTo(shortBtn.Center())
	tt.Frame()
	tt.Advance(700 * time.Millisecond)
	tt.Frame()
	st, ok := tt.Find("删除后不可恢复")
	if !ok {
		t.Fatal("短 Tooltip 未显示")
	}
	btnCenter, tipCenter := shortBtn.X+shortBtn.W/2, st.X+st.W/2
	if fbuxAbs(btnCenter-tipCenter) > 12 {
		t.Errorf("Tooltip 未居中于锚点: 按钮中心 %.1f，气泡中心 %.1f", btnCenter, tipCenter)
	}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	tt.Advance(200 * time.Millisecond)

	// 长提示：默认 maxWidth=250（文本宽应 ≤ 234 = 250 - 左右 8px 内距）且换行。
	btn := fbuxRect(t, tt, "长提示按钮")
	tt.MoveTo(btn.Center())
	tt.Frame()
	tt.Advance(700 * time.Millisecond)
	tt.Frame()
	tr, ok := tt.Find(long)
	if !ok {
		t.Fatalf("长 Tooltip 未显示（texts=%v）", tt.Texts())
	}
	if tr.W > 251 {
		t.Errorf("长 Tooltip 默认应受 maxWidth 250 约束（文本宽 ≤234），实际 w=%.1f", tr.W)
	}
	if tr.H < 30 {
		t.Errorf("长 Tooltip 应换行显示（多行），实际 h=%.1f（单行 18.5）", tr.H)
	}
}

// FB-08 / FB-20：Message 长文在窗口内换行（不再 SingleLine 截断）；默认时长
// 3 秒（antd message DEFAULT_DURATION），3.2s 后消失。
func TestUIUXMessageWrapsAndDefaultsToThreeSeconds(t *testing.T) {
	const long = "这是一条非常长的提示文案，用来验证超过窗口宽度时是否会换行或溢出，而不是被裁掉。"
	view := func() {
		ant.Apply(ant.Light())
		root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(12))
		root.Children(func() {
			ant.Button("长消息", ant.OnClick(func() { ant.Message(long) }))
			ant.Button("普通消息", ant.OnClick(func() { ant.Message("已保存") }))
		})
	}
	tt := ui.NewTester(view, 480, 320)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if err := tt.Click("长消息"); err != nil {
		t.Fatalf("点击长消息失败: %v", err)
	}
	fbuxSettle(tt, 300*time.Millisecond)
	r, ok := tt.Find(long)
	if !ok {
		t.Fatalf("长 Message 未显示（texts=%v）", tt.Texts())
	}
	// 窗口 480，左右 24 内距 → 气泡最宽 432；文本应换行而不是取 480 截断。
	if r.X < 20 || r.X+r.W > 457 {
		t.Errorf("长 Message 文本越出左右 24px 安全距: x=%.1f w=%.1f（窗口 480）", r.X, r.W)
	}
	if r.H < 30 {
		t.Errorf("长 Message 应换行显示（多行），实际 h=%.1f（单行为 18.5）", r.H)
	}

	// 默认时长 3s：300ms 后显示；再过 2.4s（累计 2.7s）仍显示；再过 0.5s（3.2s）消失。
	tt2 := ui.NewTester(view, 480, 320)
	tt2.SetLocale("zh-Hans")
	tt2.Frame()
	tt2.Frame()
	if err := tt2.Click("普通消息"); err != nil {
		t.Fatalf("点击普通消息失败: %v", err)
	}
	tt2.Frame()
	tt2.Advance(300 * time.Millisecond)
	tt2.Frame()
	if !tt2.HasText("已保存") {
		t.Fatal("Message 在 300ms 时不应消失")
	}
	tt2.Advance(2400 * time.Millisecond)
	tt2.Frame()
	if !tt2.HasText("已保存") {
		t.Fatal("Message 在 2.7s 时应仍显示（默认 3s，不是旧 4s）")
	}
	tt2.Advance(500 * time.Millisecond)
	tt2.Frame()
	if tt2.HasText("已保存") {
		t.Errorf("Message 应在默认 3s 到期后消失（3.2s 仍显示）")
	}
}

// FB-09：Alert with-description 使用 antd 6.7.2 的 20×24 内距、24px 图标、
// 12px 图标后间距（标题 x≈85、y≈45）。
func TestUIUXAlertWithDescriptionMetrics(t *testing.T) {
	const desc = "v0.3.0 已上线到生产环境，回滚请使用上一版本号。"
	view := func() {
		ant.Apply(ant.Light())
		root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24))
		root.Children(func() {
			ant.Alert("部署已完成", ant.AlertType(ant.StatusSuccess),
				ant.AlertDescription(desc), ant.AlertClosable())
		})
	}
	tt := ui.NewTester(view, 900, 400)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	title := fbuxRect(t, tt, "部署已完成")
	// 24 root + 1 边框 + 24 padding + 24 图标 + 12 间距 = 85。
	if title.X < 82 || title.X > 92 {
		t.Errorf("Alert with-description 标题 x=%.1f，期望 ≈85（20×24 内距 + 24 图标 + 12 间距）", title.X)
	}
	// 24 root + 20 上内距（含边框）→ 标题 y≈45（旧 12px 上内距为 ≈37）。
	if title.Y < 42 || title.Y > 52 {
		t.Errorf("Alert with-description 标题 y=%.1f，期望 ≈45（上内距 20）", title.Y)
	}
	if d, ok := tt.Find(desc); !ok || fbuxAbs(d.X-title.X) > 1 {
		t.Errorf("Alert 描述应与标题左对齐: title.x=%.1f desc=%+v ok=%v", title.X, d, ok)
	}
}

// FB-10：banner 未显式传 AlertType 时默认 warning（与 antd banner 默认一致）；
// 显式 Info 仍为 info。通过三张横幅的底色像素比较（不写死色值）。
func TestUIUXAlertBannerDefaultsToWarning(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24))
		root.Children(func() {
			ant.Alert("默认横幅", ant.AlertBanner())
			ant.Alert("信息横幅", ant.AlertType(ant.StatusInfo), ant.AlertBanner())
			ant.Alert("警告横幅", ant.AlertType(ant.StatusWarning), ant.AlertBanner())
		})
	}
	tt := ui.NewTester(view, 900, 300)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	def := fbuxRect(t, tt, "默认横幅")
	info := fbuxRect(t, tt, "信息横幅")
	warn := fbuxRect(t, tt, "警告横幅")
	bg := func(r ui.Rect) (uint8, uint8, uint8) {
		// 取横幅右侧空白处（x=840）标题行中心；远离文字与图标。
		return fbuxPixel(tt, 840, r.Y+r.H/2)
	}
	dr, dg, db := bg(def)
	ir, ig, ib := bg(info)
	wr, wg, wb := bg(warn)
	if !fbuxNearPx(dr, wr, 2) || !fbuxNearPx(dg, wg, 2) || !fbuxNearPx(db, wb, 2) {
		t.Errorf("AlertBanner 默认底色 rgb(%d,%d,%d) 应等于显式 Warning rgb(%d,%d,%d)", dr, dg, db, wr, wg, wb)
	}
	if fbuxNearPx(dr, ir, 2) && fbuxNearPx(dg, ig, 2) && fbuxNearPx(db, ib, 2) {
		t.Errorf("AlertBanner 默认底色不应与显式 Info 相同（当前仍为 info）")
	}
}

// FB-13：Popconfirm 有 warning 图标（标题 x 右移 ≈22px）且标题/描述间距 4px。
func TestUIUXPopconfirmIconAndDescription(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24))
		root.Children(func() {
			ant.Popconfirm("删除后不可恢复", func() ui.Element { return ant.Button("删除记录") },
				ant.PopconfirmOnConfirm(func() {}),
				ant.PopconfirmTitle("确认删除？"),
				ant.PopconfirmOkText("删除"), ant.PopconfirmCancelText("取消"))
		})
	}
	tt := ui.NewTester(view, 900, 500)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if err := tt.Click("删除记录"); err != nil {
		t.Fatalf("打开 Popconfirm 失败: %v", err)
	}
	fbuxSettle(tt, 400*time.Millisecond)
	title := fbuxRect(t, tt, "确认删除？")
	desc := fbuxRect(t, tt, "删除后不可恢复")
	// 旧实现标题 x=37；有 14px 图标 + 8px 间距后 ≈59。
	if title.X < 55 {
		t.Errorf("Popconfirm 标题 x=%.1f，期望有 14px warning 图标 + 8px 间距后 ≥55", title.X)
	}
	if gap := desc.Y - (title.Y + title.H); gap < 2 || gap > 6 {
		t.Errorf("Popconfirm description 与 title 间距 %.1f，期望 ≈4（antd marginXXS）", gap)
	}
	// 仅 message（无 title）也应显示 warning 图标：标题 x 同样右移。
	view2 := func() {
		ant.Apply(ant.Light())
		root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24))
		root.Children(func() {
			ant.Popconfirm("确定删除这一项？", func() ui.Element { return ant.Button("删除记录") })
		})
	}
	tt2 := ui.NewTester(view2, 900, 500)
	tt2.SetLocale("zh-Hans")
	tt2.Frame()
	tt2.Frame()
	if err := tt2.Click("删除记录"); err != nil {
		t.Fatalf("打开无标题 Popconfirm 失败: %v", err)
	}
	fbuxSettle(tt2, 400*time.Millisecond)
	only := fbuxRect(t, tt2, "确定删除这一项？")
	if only.X < 55 {
		t.Errorf("无标题 Popconfirm 标题 x=%.1f，期望同样有 warning 图标（≥55）", only.X)
	}
}

// FB-14：Popover 标题下不再有分隔线/额外 8px padding；标题底到正文顶仅 8px。
func TestUIUXPopoverTitleGap(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		open := ui.NewSignal(false)
		root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24))
		root.Children(func() {
			ant.Popover(func() {
				ant.Button("显示气泡", ant.OnClick(func() { open.Set(true) }))
			}, open, func() {
				ant.Paragraph("这是 Popover 的气泡内容。")
			}, ant.PopoverTitle("气泡标题"))
		})
	}
	tt := ui.NewTester(view, 900, 500)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if err := tt.Click("显示气泡"); err != nil {
		t.Fatalf("打开 Popover 失败: %v", err)
	}
	fbuxSettle(tt, 400*time.Millisecond)
	title := fbuxRect(t, tt, "气泡标题")
	body := fbuxRect(t, tt, "这是 Popover 的气泡内容。")
	gap := body.Y - (title.Y + title.H)
	if gap < 4 || gap > 10 {
		t.Errorf("Popover 标题→正文间距 %.1f，期望 ≈8（旧实现 8 padding + 1 border + 8 gap = 17）", gap)
	}
}

// FB-15 / FB-07：Drawer 贴边（无 4px 缝）、关闭按钮 24×24、标题不竖排；
// DrawerWidth(20) 抬到 160px 下限，而合法宽度 DrawerWidth(80)=320 不被夹小。
func TestUIUXDrawerWidthFloorAndFlushHeader(t *testing.T) {
	narrow := ui.NewSignal(false)
	view := func() {
		ant.Apply(ant.Light())
		root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(12))
		root.Children(func() {
			ant.Button("打开窄抽屉", ant.Primary(), ant.OnClick(func() { narrow.Set(true) }))
			ant.Drawer(narrow, "窄抽屉", func() {
				ui.Text("DrawerWidth(20)：适合放筛选条件或简要信息。").Style(s.TextColor(s.Palette.Text))
			}, ant.DrawerWidth(20))
		})
	}
	tt := ui.NewTester(view, 900, 600)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if err := tt.Click("打开窄抽屉"); err != nil {
		t.Fatalf("打开窄抽屉失败: %v", err)
	}
	fbuxSettle(tt, 500*time.Millisecond)

	title := fbuxRect(t, tt, "窄抽屉")
	// 900 - 160 + 24 = 764（旧 80px 时 841）。
	if title.X < 756 || title.X > 772 {
		t.Errorf("DrawerWidth(20) 标题 x=%.1f，期望≈764（宽度下限 160 → 900-160+24）", title.X)
	}
	if title.W < 30 || title.H > 30 {
		t.Errorf("窄抽屉标题应单行可读: w=%.1f h=%.1f（旧实现一字一行 w=16 h=63）", title.W, title.H)
	}
	// 贴边后标题顶部应 ≈17（旧 4px margin 时 ≈21）。
	if title.Y > 19.5 {
		t.Errorf("Drawer 面板应贴顶（无 4px 外缝），标题 y=%.1f 期望≈17", title.Y)
	}
	body := fbuxRect(t, tt, "DrawerWidth(20)：适合放筛选条件或简要信息。")
	if body.X > 800 || body.W < 80 {
		t.Errorf("窄抽屉正文被挤窄: x=%.1f w=%.1f（期望 x≈764、w≈112）", body.X, body.W)
	}
	closeB, ok := fbuxCloseBounds(tt)
	if !ok {
		t.Fatal("找不到 Drawer 关闭按钮")
	}
	// 项目 Gallery 工具条统一 36px 触控目标；Drawer 关闭按钮按项目口径取
	// 36×36（antd 原生 24×24，故意取舍，见 drawer.go 注释）。
	if closeB.W < 34 || closeB.W > 38 || closeB.H < 34 || closeB.H > 38 {
		t.Errorf("Drawer 关闭按钮应为项目 36×36 触控目标，实际 %+v", closeB)
	}
	if closeB.X+closeB.W < 873 || closeB.X+closeB.W > 880 {
		t.Errorf("Drawer 关闭按钮未贴右（右缘应≈876）: %+v", closeB)
	}

	// 合法宽度 320 不应被下限夹小。
	wide := ui.NewSignal(false)
	view2 := func() {
		ant.Apply(ant.Light())
		root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(12))
		root.Children(func() {
			ant.Button("打开宽抽屉", ant.Primary(), ant.OnClick(func() { wide.Set(true) }))
			ant.Drawer(wide, "宽抽屉", func() { ui.Text("正文") }, ant.DrawerWidth(80))
		})
	}
	tt2 := ui.NewTester(view2, 900, 600)
	tt2.SetLocale("zh-Hans")
	tt2.Frame()
	tt2.Frame()
	if err := tt2.Click("打开宽抽屉"); err != nil {
		t.Fatalf("打开宽抽屉失败: %v", err)
	}
	fbuxSettle(tt2, 500*time.Millisecond)
	wTitle := fbuxRect(t, tt2, "宽抽屉")
	// 900 - 320 + 24 = 604。
	if wTitle.X < 596 || wTitle.X > 612 {
		t.Errorf("DrawerWidth(80) 不应被下限影响: 标题 x=%.1f，期望≈604（宽 320）", wTitle.X)
	}
}

// Tooltip 箭头画在气泡外侧（锚点与气泡 6 DIP 间隙内），方向随实际放置侧；
// 主体外不应被元素矩形裁掉。
func TestUIUXTooltipArrow(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24))
		root.Children(func() {
			ant.Tooltip("删除后不可恢复", func() { ant.Button("删除", ant.Danger()) })
		})
	}
	tt := ui.NewTester(view, 900, 500)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	btn, ok := fbuxAccessNamed(tt, "删除")
	if !ok {
		t.Fatal("找不到锚点按钮")
	}
	tt.MoveTo(btn.Bounds.Center())
	tt.Frame()
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	text, ok := tt.Find("删除后不可恢复")
	if !ok {
		t.Fatal("Tooltip 未显示")
	}
	tipTop := text.Y - 6 // 气泡上内边距 6
	cx := btn.Bounds.X + btn.Bounds.W/2
	arrowY := tipTop - 3 // 气泡外、锚点与气泡的间隙内
	r, g, b := fbuxPixel(tt, cx, arrowY)
	if r > 100 || g > 100 || b > 100 {
		t.Fatalf("锚点正下方的气泡外侧应有深色箭头，实际 (%d,%d)=rgb(%d,%d,%d)", int(cx), int(arrowY), r, g, b)
	}
	// 箭头只有 12 宽：同一高度两侧应为空（页面白底）。
	for _, dx := range []float32{-10, 10} {
		r, g, b := fbuxPixel(tt, cx+dx, arrowY)
		if r < 240 || g < 240 || b < 240 {
			t.Errorf("箭头两侧 %.0fpx 处不应为深色，实际 rgb(%d,%d,%d)", dx, r, g, b)
		}
	}
}

// Notification 堆叠表按元素生命周期引用计数：全部卸载后清空；重新挂载时
// 不能把上一轮仍 open 的旧信号条目继续计入偏移。
func TestUIUXNotificationRegistryCleansAfterUnmount(t *testing.T) {
	show := ui.NewSignal(true)
	phase := ui.NewSignal(0)
	a1, b1 := ui.NewSignal(true), ui.NewSignal(true)
	a2, b2 := ui.NewSignal(true), ui.NewSignal(true)
	view := func() {
		ant.Apply(ant.Light())
		ui.Show(show, func() {
			if phase.Get() == 0 {
				ant.Notification(a1, "第一轮甲")
				ant.Notification(b1, "第一轮乙")
				return
			}
			ant.Notification(a2, "第二轮甲")
			ant.Notification(b2, "第二轮乙")
		})
	}
	tt := ui.NewTester(view, 1280, 800)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Find("第一轮甲"); !ok {
		t.Fatal("第一轮通知未显示")
	}
	// 整组卸载（registry refs 归零、表删除），但旧 open 信号故意保持 true。
	show.Set(false)
	tt.Frame()
	tt.Frame()
	if tt.HasText("第一轮甲") {
		t.Fatal("show=false 后第一轮通知仍显示")
	}
	phase.Set(1)
	show.Set(true)
	tt.Frame()
	tt.Frame()
	ra, oka := tt.Find("第二轮甲")
	rb, okb := tt.Find("第二轮乙")
	if !oka || !okb {
		t.Fatalf("第二轮通知缺失: a=%v b=%v", oka, okb)
	}
	// 最新（b2）在顶部，y≈44；若旧注册表未清理，旧 a1/b1 仍 open 会把
	// 较旧的 a2 推到更下方。
	if rb.Y > 70 {
		t.Fatalf("第二轮最新通知被上一轮残留推下: y=%.1f（应≈44）", rb.Y)
	}
	if ra.Y < rb.Y+rb.H+10 || ra.Y > 140 {
		t.Fatalf("第二轮旧通知位置异常（未按最新在顶或受残留影响）: a.y=%.1f b.y=%.1f", ra.Y, rb.Y)
	}
}

// 高度变化（文案变长换行 / 重建）应推进 rev，后续通知重新计算位置，不能重叠。
func TestUIUXNotificationHeightChangeReflows(t *testing.T) {
	a, b := ui.NewSignal(true), ui.NewSignal(true)
	long := ui.NewSignal(false)
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Children(func() {
			ant.Notification(a, "高度变化甲", ant.NotificationDescription("固定描述"))
			ui.Dynamic(func() {
				desc := "短描述"
				if long.Get() {
					desc = strings.Repeat("这是一段会折成多行的通知描述，用来验证高度变化后旧通知会重新排布。", 5)
				}
				ant.Notification(b, "高度变化乙", ant.NotificationDescription(desc))
			})
		})
	}
	tt := ui.NewTester(view, 1280, 800)
	tt.Frame()
	tt.Frame()
	before, ok := tt.Find("高度变化甲")
	if !ok {
		t.Fatal("旧通知缺失")
	}
	long.Set(true)
	tt.Frame()
	tt.Frame()
	tt.Frame()
	after, ok := tt.Find("高度变化甲")
	if !ok {
		t.Fatal("最新通知变高后旧通知缺失")
	}
	if after.Y < before.Y+40 {
		t.Fatalf("最新通知变高后旧通知未下移: before %.1f after %.1f", before.Y, after.Y)
	}
}

// ContextMenu 对齐 antd Dropdown 菜单：条目高 32（padding 5×12 + 行高 22），
// 字号 14，面板圆角 8 无描边有投影（通过可访问 bounds 校验条目）。
func TestUIUXContextMenuMetrics(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.ContextMenu(func() {
				ant.Paragraph("右键这一行")
			}, []ant.ContextMenuItem{{ID: "rename", Label: "重命名"}, {ID: "delete", Label: "删除", Danger: true}})
		})
	}
	tt := ui.NewTester(view, 480, 320)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if err := tt.RightClick("右键这一行"); err != nil {
		t.Fatalf("右键失败: %v", err)
	}
	tt.Frame()
	item, ok := fbuxAccessNamed(tt, "重命名")
	if !ok {
		t.Fatal("右键菜单项未显示")
	}
	if item.Bounds.H < 30 || item.Bounds.H > 34 {
		t.Fatalf("ContextMenu 条目高应为 32（antd lineHeight 22 + 上下 5），实际 %.1f (%+v)", item.Bounds.H, item.Bounds)
	}
	txt, ok := tt.Find("重命名")
	if !ok {
		t.Fatal("找不到菜单项文字")
	}
	if txt.X-item.Bounds.X < 10 || txt.X-item.Bounds.X > 14 {
		t.Errorf("菜单项左内边距应≈12，实际 %.1f（item %+v text %+v）", txt.X-item.Bounds.X, item.Bounds, txt)
	}
}

// Notification 未传 Duration 时默认 4.5s 自动关闭（antd DEFAULT_DURATION）；
// 显式 NotificationDuration(0) 才是常驻。
func TestUIUXNotificationDefaultDuration(t *testing.T) {
	open := ui.NewSignal(true)
	view := func() {
		ant.Apply(ant.Light())
		ant.Notification(open, "默认时长通知")
	}
	tt := ui.NewTester(view, 640, 360)
	tt.Frame()
	if !tt.HasText("默认时长通知") {
		t.Fatal("通知未显示")
	}
	tt.Advance(4300 * time.Millisecond)
	tt.Frame()
	if !open.Peek() || !tt.HasText("默认时长通知") {
		t.Fatal("4.3s 时默认 4.5s 通知不应提前关闭")
	}
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if open.Peek() || tt.HasText("默认时长通知") {
		t.Fatal("4.7s 后默认 4.5s 通知应已关闭")
	}
}

// Notification 的 pauseOnHover 默认开启（antd Notification useNotification
// `pauseOnHover = true`）：指针停入卡片冻结计时，移到卡片内其它子元素仍保持
// 悬停，移出后在剩余时长到期时关闭，而不是重新计满一整轮。
func TestUIUXNotificationHoverPausesAndResumesTimer(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Notification(open, "部署完成",
			ant.NotificationDescription("v2 已上线"),
			ant.NotificationDuration(2*time.Second))
	}, 700, 420)
	tt.Frame()
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	if !open.Peek() {
		t.Fatal("2s 通知不应在 800ms 提前关闭")
	}
	title, ok := tt.Find("部署完成")
	if !ok {
		t.Fatal("找不到通知标题")
	}
	tt.MoveTo(ui.Point{X: title.X + title.W/2, Y: title.Y + title.H/2})
	tt.Frame()
	tt.Advance(3 * time.Second)
	tt.Frame()
	if !open.Peek() {
		t.Fatal("指针悬停在通知上时计时未暂停：已越过原 2s 期限")
	}
	// 在卡片内部从标题移到描述：这是同一悬停区，不能恢复计时。
	desc, ok := tt.Find("v2 已上线")
	if !ok {
		t.Fatal("找不到通知描述")
	}
	tt.MoveTo(ui.Point{X: desc.X + desc.W/2, Y: desc.Y + desc.H/2})
	tt.Frame()
	tt.Advance(2 * time.Second)
	tt.Frame()
	if !open.Peek() {
		t.Fatal("指针在卡片内部移动后误恢复了计时")
	}
	// 移出卡片：已过 800ms，还剩约 1.2s。
	tt.MoveTo(ui.Point{X: 8, Y: 380})
	tt.Frame()
	tt.Advance(700 * time.Millisecond)
	tt.Frame()
	if !open.Peek() {
		t.Fatal("移出后剩余约 1.2s，700ms 时通知不应关闭")
	}
	tt.Advance(450 * time.Millisecond)
	tt.Frame()
	if open.Peek() {
		t.Fatal("移出后继续按剩余时长计满仍未关闭")
	}
	tt.Close()
}

// NotificationPauseOnHover(false) 对齐 antd 的 pauseOnHover=false：悬停时
// 不冻结计时，到点仍自动关闭；显式 true 与默认行为一样暂停。卡片本身无论
// 该选项取值都接收悬停命中（真实通知 DOM 不会把指针漏给背后按钮）。
func TestUIUXNotificationPauseOnHoverOption(t *testing.T) {
	for _, tc := range []struct {
		name  string
		pause bool
		open  bool
	}{
		{"disabled", false, false},
		{"enabled", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(true)
			tt := ui.NewTester(func() {
				ant.Apply(ant.Light())
				ant.Notification(open, "部署完成",
					ant.NotificationDescription("v2 已上线"),
					ant.NotificationDuration(1200*time.Millisecond),
					ant.NotificationPauseOnHover(tc.pause))
			}, 700, 420)
			tt.Frame()
			title, ok := tt.Find("部署完成")
			if !ok {
				t.Fatal("找不到通知标题")
			}
			tt.MoveTo(ui.Point{X: title.X + title.W/2, Y: title.Y + title.H/2})
			tt.Frame()
			tt.Advance(1500 * time.Millisecond)
			tt.Frame()
			if got := open.Peek(); got != tc.open {
				t.Fatalf("PauseOnHover=%v 悬停 1.5s 后 open=%v，want %v", tc.pause, got, tc.open)
			}
			tt.Close()
		})
	}
}

// FloatButton square + 长 description：按钮固定 40px（紧凑 30px），长文案在
// 框内换行，不能把按钮横向撑宽（Round 1 button 域遗留 P2）。
func TestUIUXFloatButtonLongDescriptionStays40(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
			ant.FloatButton(
				ant.FloatShape(ant.FloatShapeSquare),
				ant.FloatDescription("LONG DESCRIPTION"),
				ant.FloatInline(),
			)
		})
	}
	tt := ui.NewTester(view, 600, 300)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	found := false
	for _, a := range tt.AccessAll() {
		if strings.Contains(a.Name, "LONG DESCRIPTION") {
			found = true
			if a.Bounds.W < 38 || a.Bounds.W > 42 {
				t.Fatalf("FloatButton square 长描述应保持 40px 宽，实际 %+v (%q)", a.Bounds, a.Name)
			}
		}
	}
	if !found {
		t.Fatal("找不到 FloatButton 长描述的可访问节点")
	}
}
