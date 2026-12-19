package antmobile

import (
	"time"

	"testing"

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

// SearchBar 清除按钮默认 onlyShowClearWhenFocus：非空但未聚焦不显示，
// 聚焦后显示；点清除后输入框保持聚焦。
func TestSearchBarClearVisible(t *testing.T) {
	q := ui.NewSignal("已有文本")
	view := func() {
		SearchBar(q)
	}
	tt := ui.NewTester(view, 390, 60)
	tt.Frame()
	if err := tt.Click(loc().Clear); err == nil {
		t.Error("未聚焦时不应显示清除按钮")
	}
	if err := tt.Focus(loc().Search); err != nil {
		t.Fatalf("聚焦搜索框失败: %v", err)
	}
	tt.Frame()
	if err := tt.Click(loc().Clear); err != nil {
		t.Fatalf("聚焦且非空时清除按钮应可见: %v", err)
	}
	if q.Get() != "" {
		t.Errorf("点击清除后值应为空, got %q", q.Get())
	}
	// 清除按钮不可聚焦：点击后输入框仍保持焦点，可继续输入。
	tt.Type("新")
	if q.Get() != "新" {
		t.Errorf("清除后仍应聚焦可继续输入, got %q", q.Get())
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

// NumberKeyboard：0 键回调 "0"、自定义键回调、退格回调；主键区最后一格为透明占位。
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
