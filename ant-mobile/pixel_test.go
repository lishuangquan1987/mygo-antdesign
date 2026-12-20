package antmobile

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Selector 单选：再次点击已选项取消（信号置 -1），回调收到 -1。
func TestSelectorDeselect(t *testing.T) {
	cur := ui.NewSignal(1)
	changed := 99
	view := func() {
		Selector(cur, []string{"选项甲", "选项乙"}, SelectorOnChange(func(i int) { changed = i }))
	}
	tt := ui.NewTester(view, 390, 120)
	tt.Frame()
	if err := tt.Click("选项乙"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	if cur.Get() != -1 || changed != -1 {
		t.Errorf("再次点击应取消: cur=%d changed=%d, want -1/-1", cur.Get(), changed)
	}
}

// SelectorMulti 多选切换与网格布局（SelectorColumns）。
func TestSelectorMultiGrid(t *testing.T) {
	sel := ui.NewSet[int]()
	view := func() {
		SelectorMulti(sel, []string{"A", "B", "C"},
			SelectorMultiple(true), SelectorColumns(2))
	}
	tt := ui.NewTester(view, 300, 160)
	tt.Frame()
	if err := tt.Click("A"); err != nil {
		t.Fatalf("点击 A 失败: %v", err)
	}
	if err := tt.Click("C"); err != nil {
		t.Fatalf("点击 C 失败: %v", err)
	}
	if !sel.Has(0) || sel.Has(1) || !sel.Has(2) {
		t.Errorf("多选集合 = %v, want {0,2}", sel.Keys())
	}
	// 再点 A 取消。
	if err := tt.Click("A"); err != nil {
		t.Fatalf("再次点击 A 失败: %v", err)
	}
	if sel.Has(0) {
		t.Error("再次点击 A 应取消选中")
	}
}

// RateFloat 半星点击与再次点击清除。
func TestRateHalf(t *testing.T) {
	v := ui.NewSignal(0.0)
	view := func() {
		RateFloat(v, RateAllowHalf(true), RateCount(5))
	}
	tt := ui.NewTester(view, 200, 60)
	tt.Frame()
	// 第 1 颗星左半：x≈7.8 落在星格 31.2 的左侧 25% 处 → 0.5。
	tt.ClickAt(ui.Point{X: 7, Y: 15})
	if v.Get() != 0.5 {
		t.Fatalf("点击左半应得 0.5, got %v", v.Get())
	}
	// 同一半星再点：清除归零。
	tt.ClickAt(ui.Point{X: 7, Y: 15})
	if v.Get() != 0 {
		t.Errorf("再点当前值应清零, got %v", v.Get())
	}
	// 第 2 颗星右半 → 2。
	tt.ClickAt(ui.Point{X: 51, Y: 15})
	if v.Get() != 2 {
		t.Errorf("点击第 2 颗应得 2, got %v", v.Get())
	}
}

// SearchBar 默认对齐 antd-mobile：clearable 默认开、onlyShowClearWhenFocus
// 默认 false（非空即显示清除按钮）；显式开启聚焦限制后才随焦点显隐。
func TestSearchBarClearVisible(t *testing.T) {
	q := ui.NewSignal("已有文本")
	view := func() {
		SearchBar(q)
	}
	tt := ui.NewTester(view, 390, 60)
	tt.Frame()
	if err := tt.Click(loc().Clear); err != nil {
		t.Fatalf("非空未聚焦时应显示清除按钮: %v", err)
	}
	if q.Get() != "" {
		t.Fatalf("点击清除后值应为空, got %q", q.Get())
	}
	tt.Frame()
	if err := tt.Click(loc().Clear); err == nil {
		t.Error("清空后不应显示清除按钮")
	}

	q2 := ui.NewSignal("已有文本")
	view2 := func() {
		SearchBar(q2, SearchBarOnlyShowClearWhenFocus(true))
	}
	tt2 := ui.NewTester(view2, 390, 60)
	tt2.Frame()
	if err := tt2.Click(loc().Clear); err == nil {
		t.Error("onlyShowClearWhenFocus 未聚焦时不应显示清除按钮")
	}
	if err := tt2.Focus(loc().Search); err != nil {
		t.Fatalf("聚焦搜索框失败: %v", err)
	}
	tt2.Frame()
	if err := tt2.Click(loc().Clear); err != nil {
		t.Fatalf("聚焦且非空时清除按钮应可见: %v", err)
	}
	if q2.Get() != "" {
		t.Errorf("点击清除后值应为空, got %q", q2.Get())
	}
	// 清除按钮不可聚焦：点击后输入框仍保持焦点，可继续输入。
	tt2.Type("新")
	if q2.Get() != "新" {
		t.Errorf("清除后仍应聚焦可继续输入, got %q", q2.Get())
	}
}

// Switch 轨道文字随选中切换。
func TestSwitchCheckedText(t *testing.T) {
	on := ui.NewSignal(false)
	view := func() {
		Switch(on, SwitchCheckedText("开"), SwitchUncheckedText("关"))
	}
	tt := ui.NewTester(view, 120, 60)
	tt.Frame()
	if err := tt.Click("关"); err != nil {
		t.Fatalf("未选中文字应可见: %v", err)
	}
	if !on.Get() {
		t.Fatal("点击后应开启")
	}
	tt.Frame()
	if err := tt.Click("开"); err != nil {
		t.Errorf("选中文字应可见: %v", err)
	}
}

// 关键控件外框尺寸对齐 antd-mobile CSS 基准。
func TestPixelMetrics(t *testing.T) {
	var sw, seg, st ui.Element
	view := func() {
		sw = Switch(ui.NewSignal(false))
		seg = Segmented(ui.NewSignal(0), []string{"日", "周"})
		st = Stepper(ui.NewSignal(1.0), StepperRange(0, 2))
	}
	tt := ui.NewTester(view, 390, 200)
	tt.Frame()
	if b := sw.Bounds(); b.W != 51 || b.H != 31 {
		t.Errorf("Switch 尺寸 = %.1fx%.1f, want 51x31", b.W, b.H)
	}
	if b := seg.Bounds(); b.H != 32 {
		t.Errorf("Segmented 高 = %.1f, want 32", b.H)
	}
	if b := st.Bounds(); b.W != 100 || b.H != 28 {
		t.Errorf("Stepper 尺寸 = %.1fx%.1f, want 100x28", b.W, b.H)
	}
}

// DialogAlert 只有确认按钮（antd Dialog.alert 语义），取消按钮不渲染。
func TestDialogAlertSingleButton(t *testing.T) {
	ok := false
	view := func() {
		DialogAlert("提示", "操作成功", DialogOnConfirm(func() { ok = true }))
	}
	tt := ui.NewTester(view, 390, 400)
	tt.Frame()
	if err := tt.Click(loc().Cancel); err == nil {
		t.Error("DialogAlert 不应显示取消按钮")
	}
	if err := tt.Click(loc().Ok); err != nil {
		t.Fatalf("确认按钮应可点: %v", err)
	}
	if !ok {
		t.Error("确认回调应触发")
	}
}

// CenterPopup 的关闭图标应能关闭弹层。
func TestCenterPopupCloseIcon(t *testing.T) {
	open := ui.NewSignal(true)
	closed := false
	view := func() {
		CenterPopup(open, func() { ui.Text("内容") },
			PopupShowCloseIcon(true), PopupOnClose(func() { closed = true }))
	}
	tt := ui.NewTester(view, 390, 400)
	tt.Frame()
	if err := tt.Click(loc().Close); err != nil {
		t.Fatalf("关闭图标应可定位: %v", err)
	}
	if open.Get() {
		t.Error("点击关闭图标后弹层应关闭")
	}
	if !closed {
		t.Error("关闭图标应触发 onClose")
	}
}

// Avatar 默认 44px 见方；AvatarRadiusDIP(0) 允许直角，不影响默认圆角路径。
func TestAvatarDefaultSize(t *testing.T) {
	var a ui.Element
	view := func() { a = AvatarText("李") }
	ui.NewTester(view, 100, 100).Frame()
	if b := a.Bounds(); b.W != 44 || b.H != 44 {
		t.Errorf("Avatar 默认尺寸 = %.1fx%.1f, want 44x44", b.W, b.H)
	}
}

// NoticeBarOnClose：点击关闭按钮隐藏整条并回调（不触发整条 onClick）。
func TestNoticeBarCloseButton(t *testing.T) {
	closedBar, closedBtn := false, 0
	view := func() {
		NoticeBar("可关闭公告", NoticeBarClosable(true),
			NoticeBarOnClick(func() { closedBar = true }),
			NoticeBarOnClose(func() { closedBtn++ }))
	}
	tt := ui.NewTester(view, 390, 120)
	tt.Frame()
	if err := tt.Click(loc().Close); err != nil {
		t.Fatalf("关闭按钮应可定位: %v", err)
	}
	tt.Frame()
	if closedBtn != 1 || closedBar {
		t.Errorf("closedBtn=%d closedBar=%v, want 1/false", closedBtn, closedBar)
	}
	if err := tt.Click("可关闭公告"); err == nil {
		t.Error("关闭后公告栏应隐藏")
	}
}

// NumberKeyboard（默认 4×3 网格）：0 键回调 "0"、自定义键回调、退格回调。
func TestNumberKeyboardKeys(t *testing.T) {
	var keys []string
	deleted := 0
	view := func() {
		NumberKeyboard(
			NumberKeyboardOnKey(func(k string) { keys = append(keys, k) }),
			NumberKeyboardOnDelete(func() { deleted++ }),
			NumberKeyboardExtra("X"),
		)
	}
	tt := ui.NewTester(view, 390, 240)
	tt.Frame()
	if err := tt.Click("0"); err != nil {
		t.Fatalf("点击 0 键失败: %v", err)
	}
	if err := tt.Click("X"); err != nil {
		t.Fatalf("点击自定义键失败: %v", err)
	}
	if err := tt.Click(loc().KeyboardDelete); err != nil {
		t.Fatalf("点击退格失败: %v", err)
	}
	if len(keys) != 2 || keys[0] != "0" || keys[1] != "X" || deleted != 1 {
		t.Errorf("keys=%v deleted=%d, want [0 X]/1", keys, deleted)
	}
}

// NumberKeyboard 默认无确认列（confirmText 为空）：4×3 等宽网格，数字 0 与
// 自定义键、退格同在第四行；点击「确定」不存在。传 ConfirmText 后确认键出现
// 并触发 OnConfirm。
func TestNumberKeyboardDefaultAndConfirmLayout(t *testing.T) {
	confirmed := 0
	view := func() {
		NumberKeyboard(
			NumberKeyboardExtra("."),
			NumberKeyboardConfirmText("确定"),
			NumberKeyboardOnConfirm(func() { confirmed++ }),
		)
	}
	tt := ui.NewTester(view, 390, 220)
	tt.Frame()
	zero, ok0 := tt.Find("0")
	extra, ok1 := tt.Find(".")
	del, ok2 := tt.Find(loc().KeyboardDelete)
	_, ok3 := tt.Find("确定")
	if !ok0 || !ok1 || !ok2 || !ok3 {
		t.Fatalf("有确认键布局应含 0 / 自定义键 / 退格 / 确定: %v %v %v %v", ok0, ok1, ok2, ok3)
	}
	if extra.Y < zero.Y-1 || extra.Y > zero.Y+1 || extra.X <= zero.X || del.X <= extra.X {
		t.Errorf("有确认键时 0 应与自定义键同处第四行、退格在右侧列: 0=%+v .=%+v del=%+v", zero, extra, del)
	}
	if err := tt.Click("确定"); err != nil {
		t.Fatalf("点击确定失败: %v", err)
	}
	if confirmed != 1 {
		t.Errorf("OnConfirm=%d, want 1", confirmed)
	}

	// 默认无 ConfirmText：没有确认键，0/自定义键/退格同排。
	tt2 := ui.NewTester(func() { NumberKeyboard(NumberKeyboardExtra(".")) }, 390, 220)
	tt2.Frame()
	if err := tt2.Click("确定"); err == nil {
		t.Error("默认 4×3 布局不应渲染确认键")
	}
	z, zok := tt2.Find("0")
	ex, eok := tt2.Find(".")
	dl, dok := tt2.Find(loc().KeyboardDelete)
	if !zok || !eok || !dok {
		t.Fatalf("默认布局应含 0 / 自定义键 / 退格: %v %v %v", zok, eok, dok)
	}
	if ex.X >= z.X || z.X >= dl.X || ex.Y < z.Y-1 || ex.Y > z.Y+1 {
		t.Errorf("默认第四行应依次为自定义键 / 0 / 退格: .=%+v 0=%+v del=%+v", ex, z, dl)
	}
}

// NumberKeyboard 退格长按：700ms 后开始连续删除（每 150ms），松手停止。
func TestNumberKeyboardLongPressDelete(t *testing.T) {
	deleted := 0
	view := func() {
		NumberKeyboard(NumberKeyboardOnDelete(func() { deleted++ }))
	}
	tt := ui.NewTester(view, 390, 240)
	tt.Frame()
	del, ok := tt.Find(loc().KeyboardDelete)
	if !ok {
		t.Fatal("退格键应可定位")
	}
	p := ui.Point{X: del.X + del.W/2, Y: del.Y + del.H/2}
	tt.PressButton(p, 0, 1)
	tt.Advance(500 * time.Millisecond)
	if deleted != 0 {
		t.Errorf("按住 500ms 尚不应重复删除: deleted=%d", deleted)
	}
	tt.Advance(450 * time.Millisecond) // 累计 950ms：700ms + 850ms 各一次
	if deleted < 2 {
		t.Errorf("长按 950ms 应至少删除 2 次: deleted=%d", deleted)
	}
	tt.ReleaseButton(p, 0)
	tt.Advance(500 * time.Millisecond)
	after := deleted
	tt.Advance(500 * time.Millisecond)
	if deleted != after {
		t.Errorf("松手后不应继续重复删除: before=%d after=%d", after, deleted)
	}
}

// Popover 默认浅色，PopoverDark 切换深色。
func TestPopoverModes(t *testing.T) {
	open := ui.NewSignal(true)
	view := func() {
		btn := Button("锚点")
		Popover(btn, open, PopoverContent(func() { ui.Text("浅色气泡") }), PopoverPlacementOf(PopoverBottom))
		Button("锚点2")
		Popover(Button("锚点2"), open, PopoverContent(func() { ui.Text("深色气泡") }), PopoverDark(true))
	}
	ui.NewTester(view, 390, 200).Frame()
}

// Tabs 方向键切换（跳过禁用项）并触发 onChange。
func TestTabsKeyboard(t *testing.T) {
	cur := ui.NewSignal(0)
	changed := -1
	view := func() {
		Tabs(cur, []string{"首页", "订单", "禁用", "我的"},
			TabsDisabled([]bool{false, false, true, false}),
			TabsOnChange(func(i int) { changed = i }))
	}
	tt := ui.NewTester(view, 390, 120)
	tt.Frame()
	if err := tt.Focus("首页"); err != nil {
		t.Fatalf("聚焦页签失败: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	if cur.Get() != 1 || changed != 1 {
		t.Fatalf("按右方向键应切到订单: cur=%d changed=%d", cur.Get(), changed)
	}
	tt.Frame()
	// 再按右方向键跳过「禁用」到「我的」。
	tt.Key(0, ui.KeyRight)
	if cur.Get() != 3 {
		t.Errorf("应跳过禁用项到我的, got %d", cur.Get())
	}
	tt.Frame()
	tt.Key(0, ui.KeyLeft)
	if cur.Get() != 1 {
		t.Errorf("按左方向键应回到订单, got %d", cur.Get())
	}
}

// VirtualInput：聚焦后显示清除按钮，点击清除不触发整框 onClick。
func TestVirtualInputClearAndFocus(t *testing.T) {
	val := ui.NewSignal("1234")
	clicks := 0
	view := func() {
		VirtualInput(val, VirtualInputPlaceholder("请输入"), VirtualInputClearable(true),
			VirtualInputOnClick(func() { clicks++ }))
	}
	tt := ui.NewTester(view, 300, 60)
	tt.Frame()
	if err := tt.Click(loc().Clear); err == nil {
		t.Error("未聚焦时不应显示清除按钮")
	}
	if err := tt.Click("1234"); err != nil {
		t.Fatalf("点击输入框失败: %v", err)
	}
	if clicks != 1 {
		t.Errorf("点击输入框应触发 onClick 一次, got %d", clicks)
	}
	if err := tt.Click(loc().Clear); err != nil {
		t.Fatalf("聚焦非空应显示清除按钮: %v", err)
	}
	if val.Get() != "" {
		t.Errorf("清除后值应为空, got %q", val.Get())
	}
	if clicks != 1 {
		t.Error("点击清除不应触发整框 onClick")
	}
}

// Dropdown 菜单面板挂在锚点下方（而不是窗口左上角绝对定位）。
func TestDropdownBelowAnchor(t *testing.T) {
	open := ui.NewSignal(true)
	view := func() {
		Dropdown(open, func() {
			Button("筛选")
		}, DropdownOptions([]string{"全部", "进行中"}))
	}
	tt := ui.NewTester(view, 390, 300)
	tt.Frame()
	tt.Advance(500 * time.Millisecond) // 等 slide-up 弹性入场结束
	anchor, ok := tt.Find("筛选")
	if !ok {
		t.Fatal("锚点按钮应可定位")
	}
	item, ok := tt.Find("全部")
	if !ok {
		t.Fatal("菜单项应可定位")
	}
	if item.Y < anchor.Y+anchor.H-0.5 {
		t.Errorf("下拉面板应在锚点下方: 锚点=%+v 菜单项=%+v", anchor, item)
	}
	if item.X < anchor.X-0.5 || item.X > anchor.X+anchor.W+80 {
		t.Errorf("下拉面板应靠近锚点左缘: 锚点=%+v 菜单项=%+v", anchor, item)
	}
}

// FloatingBubble：拖动不触发点击、拖动中回调偏移、松手后可正常点击。
func TestFloatingBubbleDragClick(t *testing.T) {
	var bubble ui.Element
	clicked := 0
	var offX, offY float32
	view := func() {
		bubble = FloatingBubble(
			FloatingBubbleOnClick(func() { clicked++ }),
			FloatingBubbleOnOffsetChange(func(x, y float32) { offX, offY = x, y }),
		)
	}
	tt := ui.NewTester(view, 300, 400)
	tt.Frame()
	b := bubble.Bounds()
	cx, cy := b.X+b.W/2, b.Y+b.H/2
	tt.FingerDown(ui.Point{X: cx, Y: cy})
	tt.FingerMove(ui.Point{X: cx, Y: cy + 30})
	tt.FingerMove(ui.Point{X: cx, Y: cy + 100})
	tt.FingerUp(ui.Point{X: cx, Y: cy + 100})
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	if clicked != 0 {
		t.Errorf("拖动松手不应触发 OnClick, clicked=%d", clicked)
	}
	if offY <= 0 {
		t.Errorf("拖动过程应回调 onOffsetChange 且 y>0, got x=%v y=%v", offX, offY)
	}
	b2 := bubble.Bounds()
	if b2.Y > 400 || b2.Y+b2.H < 0 || b2.X < 0 || b2.X+b2.W > 300 {
		t.Errorf("气泡应被限制在窗口边界内: %+v", b2)
	}
	tt.ClickAt(ui.Point{X: b2.X + b2.W/2, Y: b2.Y + b2.H/2})
	if clicked != 1 {
		t.Errorf("普通点击应触发 OnClick 一次, clicked=%d", clicked)
	}
}

// SwipeAction：滑动展开后点内容只收起并拦截内容按钮点击；收起后内容按钮可用。
func TestSwipeActionOpenTapCloses(t *testing.T) {
	contentClicks, actionTaps := 0, 0
	view := func() {
		SwipeAction(func() {
			ui.Row().Style(s.Height(60), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.End), s.PaddingEnd(12)).Children(func() {
				Button("内容按钮", ButtonOnClick(func() { contentClicks++ }))
			})
		}, SwipeActionRight(SwipeActionAction{Text: "删除", OnTap: func() { actionTaps++ }}))
	}
	tt := ui.NewTester(view, 390, 120)
	tt.Frame()
	// 从左侧空白区左滑展开（内容按钮在右侧，展开后仍处于可视区并被遮罩盖住）。
	tt.FingerDown(ui.Point{X: 120, Y: 30})
	tt.FingerMove(ui.Point{X: 60, Y: 30})
	tt.FingerMove(ui.Point{X: 10, Y: 30})
	tt.FingerUp(ui.Point{X: 10, Y: 30})
	tt.Advance(500 * time.Millisecond)
	// 展开后操作按钮出现于右侧。
	if _, ok := tt.Find("删除"); !ok {
		t.Fatal("左滑后应露出操作按钮")
	}
	btn, ok := tt.Find("内容按钮")
	if !ok {
		t.Fatal("内容按钮应可定位")
	}
	// 点击被透明层拦住：只收起，不触发内容按钮。
	tt.ClickAt(ui.Point{X: btn.X + btn.W/2, Y: btn.Y + btn.H/2})
	tt.Advance(500 * time.Millisecond)
	if contentClicks != 0 {
		t.Errorf("展开时点击内容不应触发内容按钮, contentClicks=%d", contentClicks)
	}
	// 收起后再点内容按钮应正常触发。
	btn2, ok := tt.Find("内容按钮")
	if !ok {
		t.Fatal("收起后内容按钮应可定位")
	}
	tt.ClickAt(ui.Point{X: btn2.X + btn2.W/2, Y: btn2.Y + btn2.H/2})
	if contentClicks != 1 {
		t.Errorf("收起后点击内容按钮应触发一次, contentClicks=%d", contentClicks)
	}
	// 再展开并点击操作按钮：触发 OnTap 并收起。
	tt.FingerDown(ui.Point{X: 120, Y: 30})
	tt.FingerMove(ui.Point{X: 60, Y: 30})
	tt.FingerMove(ui.Point{X: 10, Y: 30})
	tt.FingerUp(ui.Point{X: 10, Y: 30})
	tt.Advance(500 * time.Millisecond)
	if err := tt.Click("删除"); err != nil {
		t.Fatalf("展开后操作按钮应可点击: %v", err)
	}
	if actionTaps != 1 {
		t.Errorf("点击操作按钮应触发 OnTap 一次, actionTaps=%d", actionTaps)
	}
}

// SwipeAction 的收起：点内容、点行外、点动作按钮都应触发 OnClose；关闭
// closeOnTouchOutside 后点行外不收起。
func TestSwipeActionCloseCallbacks(t *testing.T) {
	contentClicks, actionTaps, closes := 0, 0, 0
	view := func() {
		SwipeAction(func() {
			ui.Row().Style(s.Height(60), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.End), s.PaddingEnd(12)).Children(func() {
				Button("内容按钮", ButtonOnClick(func() { contentClicks++ }))
			})
		},
			SwipeActionRight(SwipeActionAction{Text: "删除", OnTap: func() { actionTaps++ }}),
			SwipeActionOnClose(func() { closes++ }))
	}
	tt := ui.NewTester(view, 390, 120)
	tt.Frame()
	open := func() {
		tt.FingerDown(ui.Point{X: 120, Y: 30})
		tt.FingerMove(ui.Point{X: 60, Y: 30})
		tt.FingerMove(ui.Point{X: 10, Y: 30})
		tt.FingerUp(ui.Point{X: 10, Y: 30})
		tt.Advance(500 * time.Millisecond)
	}
	open()
	btn, ok := tt.Find("内容按钮")
	if !ok {
		t.Fatal("内容按钮应可定位")
	}
	tt.ClickAt(ui.Point{X: btn.X + btn.W/2, Y: btn.Y + btn.H/2})
	tt.Advance(400 * time.Millisecond)
	if closes != 1 || contentClicks != 0 {
		t.Errorf("点内容收起后 closes=%d contentClicks=%d, want 1/0", closes, contentClicks)
	}
	// 展开后点行外（下方空白）自动收起并触发 OnClose。
	open()
	if _, ok := tt.Find("删除"); !ok {
		t.Fatal("左滑后应露出操作按钮")
	}
	tt.ClickAt(ui.Point{X: 195, Y: 100})
	tt.Advance(400 * time.Millisecond)
	if closes != 2 {
		t.Errorf("点行外收起后 closes=%d, want 2", closes)
	}
	// 展开后点动作按钮：OnTap 一次且 OnClose 一次。
	open()
	if err := tt.Click("删除"); err != nil {
		t.Fatalf("点击删除失败: %v", err)
	}
	tt.Advance(400 * time.Millisecond)
	if closes != 3 || actionTaps != 1 || contentClicks != 0 {
		t.Errorf("点动作后 closes=%d actionTaps=%d contentClicks=%d, want 3/1/0", closes, actionTaps, contentClicks)
	}
}

// IndexBar 拖动选择：松手时的点击不应把选中项改回按压起点行。
func TestIndexBarDragSelect(t *testing.T) {
	cur := ui.NewSignal(0)
	last := 0
	view := func() {
		IndexBar(cur, []string{"A", "B", "C"}, IndexBarOnSelect(func(i int) { last = i }))
	}
	tt := ui.NewTester(view, 390, 200)
	tt.Frame()
	a, ok := tt.Find("A")
	if !ok {
		t.Fatal("A 应可定位")
	}
	c, ok := tt.Find("C")
	if !ok {
		t.Fatal("C 应可定位")
	}
	tt.FingerDown(ui.Point{X: a.X + a.W/2, Y: a.Y + a.H/2})
	tt.FingerMove(ui.Point{X: c.X + c.W/2, Y: c.Y + c.H/2})
	tt.FingerUp(ui.Point{X: c.X + c.W/2, Y: c.Y + c.H/2})
	if cur.Get() != 2 || last != 2 {
		t.Errorf("拖动到第三项后应选中 2, got cur=%d last=%d", cur.Get(), last)
	}
}

// ImageViewer：双击图片缩放不关闭，单击（延迟区分双击）关闭。
func TestImageViewerTapAndDoubleTap(t *testing.T) {
	open := ui.NewSignal(true)
	page := ui.NewSignal(0)
	closed := 0
	view := func() {
		ImageViewer(open, page, 1, func(i int) {
			ui.Textf("图片 %d", i+1)
		}, ImageViewerOnClose(func() { closed++ }))
	}
	tt := ui.NewTester(view, 390, 400)
	tt.Frame()
	tt.ClickCount(ui.Point{X: 195, Y: 200}, 2)
	tt.Advance(400 * time.Millisecond)
	if closed != 0 {
		t.Errorf("双击应缩放图片而非关闭, closed=%d", closed)
	}
	tt.ClickAt(ui.Point{X: 195, Y: 200})
	tt.Advance(300 * time.Millisecond)
	if closed != 1 {
		t.Errorf("单击图片（等待双击判定后）应关闭, closed=%d", closed)
	}
}

// 每个窗口（ui.Context）各安装一次 Toast 视口：多窗口 / 多 Tester 下
// 第二个窗口不能因为进程级标记而跳过安装。
func TestToastViewportInstalledPerWindow(t *testing.T) {
	before := toastViewportInstalls.Load()
	tt1 := ui.NewTester(func() {
		Apply(Light())
		Button("弹1", ButtonOnClick(func() { Toast("一号窗口") }))
	}, 300, 200)
	tt1.Frame()
	if err := tt1.Click("弹1"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	tt1.Frame()
	tt2 := ui.NewTester(func() {
		Apply(Light())
		Button("弹2", ButtonOnClick(func() { Toast("二号窗口") }))
	}, 300, 200)
	tt2.Frame()
	if err := tt2.Click("弹2"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	tt2.Frame()
	if got := toastViewportInstalls.Load() - before; got != 2 {
		t.Errorf("两个窗口应各安装一次 Toast 视口，新增 %d 次，want 2", got)
	}
}

// PasscodeError 构建错误态与抖动动画不 panic。
func TestPasscodeErrorState(t *testing.T) {
	code := ui.NewSignal("123")
	view := func() {
		PasscodeInput(code, PasscodeLength(6), PasscodeError(true))
	}
	tt := ui.NewTester(view, 300, 100)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
}

// Button 彩色描边按钮：边框必须用语义色（antd button.css :not(.default)
// --border-color: var(--color)），且透明底的 outline 按压时要有 8% 黑色
// 覆盖反馈（不能因 darken(Transparent) 仍透明而无反应）。
func TestButtonColorOutlineAndPressed(t *testing.T) {
	var el ui.Element
	view := func() {
		Button("描边", ButtonColor(ColorPrimary), ButtonFill(FillOutline))
		el = Button("描边二", ButtonColor(ColorPrimary), ButtonFill(FillOutline))
	}
	tt := ui.NewTester(view, 160, 120)
	tt.Frame()
	b := el.Bounds()
	img := tt.Image()
	if img == nil {
		t.Fatal("无渲染帧")
	}
	// 顶部边框中心应出现主色（蓝通道显著高于红通道），而不是默认 Border 灰。
	cx, top := int(b.X+b.W/2), int(b.Y)
	blueFound := false
	for dy := 0; dy < 3; dy++ {
		px := img.RGBAAt(cx, top+dy)
		if int(px.B) > int(px.R)+60 {
			blueFound = true
			break
		}
	}
	if !blueFound {
		t.Error("primary + outline 按钮边框应为语义主色，不能是默认灰 Border")
	}
	// 按住按钮：内部底色应叠黑压暗，不再是纯白 / 透明原色。
	tt.PressButton(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}, 0, 1)
	tt.Frame()
	img = tt.Image()
	inside := img.RGBAAt(int(b.X+6), int(b.Y+b.H/2))
	if inside.R > 249 && inside.G > 249 && inside.B > 249 {
		t.Errorf("outline 按钮按压态应叠黑 8%% 覆盖层，内部仍为 %+v", inside)
	}
	tt.ReleaseButton(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}, 0)
}
