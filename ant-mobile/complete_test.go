package antmobile

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// Card 标题 / 副标题 / extra / 页脚与点击回调。
func TestCard(t *testing.T) {
	clicked := false
	view := func() {
		Card(func() {
			ui.Text("卡片正文")
		},
			CardTitle("标题"),
			CardSubtitle("副标题"),
			CardExtra("更多"),
			CardFooter("页脚"),
			CardOnClick(func() { clicked = true }),
		)
	}
	tt := ui.NewTester(view, 390, 240)
	tt.Frame()
	for _, s := range []string{"标题", "副标题", "更多", "卡片正文", "页脚"} {
		if err := tt.Click(s); err != nil {
			t.Errorf("%s 应可定位: %v", s, err)
		}
	}
	if !clicked {
		t.Error("点击卡片应触发 onClick")
	}
}

// Ellipsis 展开 / 收起切换。
func TestEllipsisExpand(t *testing.T) {
	onClick := false
	view := func() {
		Ellipsis("一段很长的描述文字，用于验证省略与展开切换。",
			EllipsisRows(2),
			EllipsisExpandable(true),
			EllipsisOnClick(func() { onClick = true }),
		)
	}
	tt := ui.NewTester(view, 390, 160)
	tt.Frame()
	if err := tt.Click("一段很长的描述文字，用于验证省略与展开切换。"); err != nil {
		t.Fatalf("正文应可定位: %v", err)
	}
	if !onClick {
		t.Error("点击正文应触发 onClick")
	}
	if err := tt.Click(loc().NoticeExpand); err != nil {
		t.Fatalf("展开按钮应可定位: %v", err)
	}
	if err := tt.Click(loc().NoticeCollapse); err != nil {
		t.Errorf("展开后应显示收起按钮: %v", err)
	}
}

// ScrollMask 不拦截内容点击，四向参数均可构建。
func TestScrollMask(t *testing.T) {
	clicked := false
	view := func() {
		ScrollMask(func() {
			Button("内容按钮", ButtonOnClick(func() { clicked = true }))
		}, ScrollMaskTop(true), ScrollMaskBottom(true),
			ScrollMaskLeft(true), ScrollMaskRight(true), ScrollMaskSizeDIP(24))
	}
	tt := ui.NewTester(view, 390, 200)
	tt.Frame()
	if err := tt.Click("内容按钮"); err != nil {
		t.Fatalf("遮罩不拦截底层按钮: %v", err)
	}
	if !clicked {
		t.Error("底层按钮回调应触发")
	}
}

// SpinLoading / Loading / DotLoading 构建与文案。
func TestLoading(t *testing.T) {
	view := func() {
		SpinLoading(LoadingText("加载中"), LoadingSizeDIP(20), LoadingAriaLabel("加载"))
		Loading(LoadingText("别名加载"))
		DotLoading(LoadingText("点状加载"), LoadingColor(Dark().Primary))
		SpinLoading()
		DotLoading()
	}
	tt := ui.NewTester(view, 390, 200)
	tt.Frame()
	for _, s := range []string{"加载中", "别名加载", "点状加载"} {
		if err := tt.Click(s); err != nil {
			t.Errorf("%s 应可定位: %v", s, err)
		}
	}
	// 动画帧驱动可推进。
	tt.Advance(50 * time.Millisecond)
}

// Popover 打开显示内容，点击外部关闭并回调。
func TestPopover(t *testing.T) {
	open := ui.NewSignal(false)
	closed := false
	view := func() {
		ui.Column().Style().Children(func() {
			btn := Button("更多", ButtonOnClick(func() { open.Set(!open.Peek()) }))
			Popover(btn, open,
				PopoverContent(func() { ui.Text("气泡内容") }),
				PopoverPlacementOf(PopoverBottom),
				PopoverArrow(true),
				PopoverOnClose(func() { closed = true }),
			)
			ui.Text("外部区域")
		})
	}
	tt := ui.NewTester(view, 390, 300)
	tt.Frame()
	if err := tt.Click("更多"); err != nil {
		t.Fatalf("锚点应可定位: %v", err)
	}
	if !open.Get() {
		t.Fatal("点击锚点后应打开")
	}
	tt.Frame()
	if err := tt.Click("气泡内容"); err != nil {
		t.Fatalf("气泡内容应可定位: %v", err)
	}
	if err := tt.Click("外部区域"); err != nil {
		t.Fatalf("外部区域应可定位: %v", err)
	}
	if open.Get() {
		t.Error("点击外部应关闭气泡")
	}
	if !closed {
		t.Error("关闭应触发 onClose")
	}
}

// Popover 按 Esc 关闭并回调 onClose。
func TestPopoverEscape(t *testing.T) {
	open := ui.NewSignal(true)
	closed := 0
	view := func() {
		btn := Button("锚点")
		Popover(btn, open,
			PopoverContent(func() { ui.Text("气泡内容") }),
			PopoverOnClose(func() { closed++ }),
		)
	}
	tt := ui.NewTester(view, 390, 300)
	tt.Frame()
	if _, ok := tt.Find("气泡内容"); !ok {
		t.Fatal("气泡应打开")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open.Get() {
		t.Error("Esc 应关闭气泡")
	}
	if closed != 1 {
		t.Errorf("Esc 关闭应回调 onClose 一次, got %d", closed)
	}
}

// Image 选项构建、可点击与无障碍名。
func TestImage(t *testing.T) {
	clicked := false
	view := func() {
		Image("/nonexistent/photo.png",
			ImageFit(ImageFitContain),
			ImageWidthDIP(120), ImageHeightDIP(80),
			ImageRadiusDIP(8),
			ImagePlaceholder(Dark().Border),
			ImageOnClick(func() { clicked = true }),
			ImageAriaLabel("示例图"),
		)
	}
	tt := ui.NewTester(view, 390, 120)
	tt.Frame()
	if err := tt.Click("示例图"); err != nil {
		t.Fatalf("图片应可定位: %v", err)
	}
	if !clicked {
		t.Error("点击图片应触发 onClick")
	}
}

// CheckboxGroup 勾选切换、禁用与回调。
func TestCheckboxGroup(t *testing.T) {
	sel := ui.NewSet[int]()
	changed := -1
	view := func() {
		CheckboxGroup(sel, []string{"选项甲", "选项乙", "选项丙"},
			CheckboxGroupVertical(true),
			CheckboxGroupDisabled([]bool{false, true, false}),
			CheckboxGroupOnChange(func(i int) { changed = i }),
			CheckboxGroupAriaLabel("多选组"),
		)
	}
	tt := ui.NewTester(view, 390, 200)
	tt.Frame()
	if err := tt.Click("选项甲"); err != nil {
		t.Fatalf("选项甲应可定位: %v", err)
	}
	if !sel.Has(0) || changed != 0 {
		t.Errorf("勾选甲失败: has=%v changed=%d", sel.Has(0), changed)
	}
	if err := tt.Click("选项甲"); err != nil {
		t.Fatalf("再次点击甲失败: %v", err)
	}
	if sel.Has(0) {
		t.Error("再次点击应取消勾选")
	}
	if err := tt.Click("选项乙"); err != nil {
		t.Fatalf("选项乙应可定位: %v", err)
	}
	if sel.Has(1) {
		t.Error("禁用项不应被勾选")
	}
}

// Calendar 独立月视图：点选日期回写信号并触发回调。
func TestCalendar(t *testing.T) {
	day := ui.NewSignal(time.Date(2026, 12, 10, 0, 0, 0, 0, time.Local))
	var chosen time.Time
	view := func() {
		Calendar(day, CalendarOnChoose(func(d time.Time) { chosen = d }))
	}
	tt := ui.NewTester(view, 390, 400)
	tt.Frame()
	if err := tt.Click("17"); err != nil {
		t.Fatalf("日期 17 应可定位: %v", err)
	}
	if chosen.Day() != 17 || day.Get().Day() != 17 {
		t.Errorf("点选后 chosen=%v day=%v，应均为 17 日", chosen, day.Get())
	}
}

// CalendarPicker 弹层标题生效。
func TestCalendarPickerTitle(t *testing.T) {
	open := ui.NewSignal(true)
	day := ui.NewSignal(time.Date(2026, 12, 10, 0, 0, 0, 0, time.Local))
	view := func() {
		CalendarPicker(open, day, CalendarTitle("选择日期"))
	}
	tt := ui.NewTester(view, 390, 500)
	tt.Frame()
	if _, ok := tt.Find("选择日期"); !ok {
		t.Error("弹层应显示标题「选择日期」")
	}
}

func TestCalendarNilSignal(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nil 信号应 panic")
		}
	}()
	view := func() { Calendar(nil) }
	ui.NewTester(view, 200, 200).Frame()
}

// CenterPopup 受控居中弹出。
func TestCenterPopup(t *testing.T) {
	open := ui.NewSignal(true)
	closed := false
	view := func() {
		CenterPopup(open, func() {
			Button("居中按钮")
		}, PopupCloseOnMaskClick(true), PopupOnClose(func() { closed = true }))
	}
	tt := ui.NewTester(view, 390, 400)
	tt.Frame()
	if err := tt.Click("居中按钮"); err != nil {
		t.Fatalf("居中按钮应可定位: %v", err)
	}
	// 点遮罩关闭。
	tt.ClickAt(ui.Point{X: 10, Y: 10})
	if open.Get() {
		t.Error("点击遮罩应关闭")
	}
	if !closed {
		t.Error("关闭应触发 onClose")
	}
}

// Picker 多列滚轮：第一列绑定信号，确定回调返回各列索引。
func TestPickerColumns(t *testing.T) {
	sel := ui.NewSignal(1)
	var got []int
	view := func() {
		Picker(sel, nil,
			PickerColumns([]PickerColumn{
				{Options: []string{"周一", "周二"}},
				{Options: []string{"上午", "下午"}},
			}),
			PickerOnSelect(func(values []int) { got = values }),
		)
	}
	tt := ui.NewTester(view, 390, 400)
	tt.Frame()
	if err := tt.Click(loc().ConfirmPicker); err != nil {
		t.Fatalf("确定应可定位: %v", err)
	}
	if len(got) != 2 || got[0] != 1 || got[1] != 0 {
		t.Errorf("values = %v, want [1 0]", got)
	}
}

// CascaderView（Tabs + CheckList）：按层级进入下一层列表，切换父级后
// 旧子级列表消失；页签显示已选 label 或占位「请选择」。
func TestCascadeDepth(t *testing.T) {
	data := []CascaderOptionData{
		{Label: "浙江", Children: []CascaderOptionData{
			{Label: "杭州", Children: []CascaderOptionData{{Label: "西湖"}, {Label: "滨江"}}},
			{Label: "宁波", Children: []CascaderOptionData{{Label: "海曙"}}},
		}},
		{Label: "江苏", Children: []CascaderOptionData{
			{Label: "南京", Children: []CascaderOptionData{{Label: "玄武"}}},
		}},
	}
	top := ui.NewSignal(0)
	view := func() {
		CascaderView(top, data)
	}
	tt := ui.NewTester(view, 390, 320)
	tt.Frame()
	// 初始选中浙江后自动进入第二层列表（杭州 / 宁波）。
	for _, s := range []string{"杭州", "宁波"} {
		if _, ok := tt.Find(s); !ok {
			t.Errorf("%s 应可见", s)
		}
	}
	if _, ok := tt.Find("南京"); ok {
		t.Error("未切换父级前南京不应可见")
	}
	if _, ok := tt.Find("浙江"); !ok {
		t.Error("页签应显示已选父级浙江")
	}
	// 点选第二层杭州后进入第三层列表（西湖 / 滨江）。
	if err := tt.Click("杭州"); err != nil {
		t.Fatalf("杭州应可定位: %v", err)
	}
	for _, s := range []string{"西湖", "滨江"} {
		if _, ok := tt.Find(s); !ok {
			t.Errorf("选中杭州后 %s 应可见", s)
		}
	}
	// 外部改父级为江苏：自动回到江苏的子级列表（南京）。
	top.Set(1)
	tt.Frame()
	for _, s := range []string{"南京"} {
		if _, ok := tt.Find(s); !ok {
			t.Errorf("切换父级后 %s 应可见", s)
		}
	}
	if _, ok := tt.Find("杭州"); ok {
		t.Error("切换父级后旧子列选项应消失")
	}
	if _, ok := tt.Find("西湖"); ok {
		t.Error("切换父级后旧深层选项应消失")
	}
}

// CascadePicker 弹层确定返回完整路径。
func TestCascadePickerPath(t *testing.T) {
	open := ui.NewSignal(true)
	top := ui.NewSignal(1)
	var got []string
	data := []CascaderOptionData{
		{Label: "浙江", Children: []CascaderOptionData{{Label: "杭州"}}},
		{Label: "江苏", Children: []CascaderOptionData{
			{Label: "南京", Children: []CascaderOptionData{{Label: "玄武"}}},
		}},
	}
	view := func() {
		CascadePicker(open, top, data, CascadeOnSelect(func(path []string) { got = path }))
	}
	tt := ui.NewTester(view, 390, 500)
	tt.Frame()
	if err := tt.Click(loc().ConfirmPicker); err != nil {
		t.Fatalf("确定应可定位: %v", err)
	}
	want := []string{"江苏", "南京", "玄武"}
	if len(got) != len(want) {
		t.Fatalf("path = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("path = %v, want %v", got, want)
			break
		}
	}
}

// Stepper 换肤交互：加减步进、边界禁用、输入框同步。
func TestStepperStep(t *testing.T) {
	v := ui.NewSignal(1.0)
	changed := 0
	view := func() {
		Stepper(v, StepperRange(0, 2), StepperStep(1), StepperOnChange(func() { changed++ }))
	}
	tt := ui.NewTester(view, 390, 120)
	tt.Frame()
	if err := tt.Click(loc().StepUp); err != nil {
		t.Fatalf("加号应可定位: %v", err)
	}
	if v.Get() != 2 {
		t.Errorf("加一后 = %v, want 2", v.Get())
	}
	// 已达上界，再加仍为 2。
	if err := tt.Click(loc().StepUp); err != nil {
		t.Fatalf("加号应仍可定位: %v", err)
	}
	if v.Get() != 2 {
		t.Errorf("上界钳制 = %v, want 2", v.Get())
	}
	if err := tt.Click(loc().StepDown); err != nil {
		t.Fatalf("减号应可定位: %v", err)
	}
	if v.Get() != 1 {
		t.Errorf("减一后 = %v, want 1", v.Get())
	}
	if changed == 0 {
		t.Error("步进应触发 onChange")
	}
}

// NumberKeyboard 右侧退格 / 确认列与主键区。
func TestNumberKeyboardColumn(t *testing.T) {
	var keys []string
	deleted, confirmed := false, false
	view := func() {
		NumberKeyboard(
			NumberKeyboardConfirmText(loc().KeyboardConfirm),
			NumberKeyboardOnKey(func(k string) { keys = append(keys, k) }),
			NumberKeyboardOnDelete(func() { deleted = true }),
			NumberKeyboardOnConfirm(func() { confirmed = true }),
		)
	}
	tt := ui.NewTester(view, 390, 320)
	tt.Frame()
	if err := tt.Click("0"); err != nil {
		t.Fatalf("数字 0 应可定位: %v", err)
	}
	if len(keys) != 1 || keys[0] != "0" {
		t.Errorf("keys = %v, want [0]", keys)
	}
	if err := tt.Click(loc().KeyboardDelete); err != nil {
		t.Fatalf("退格应可定位: %v", err)
	}
	if err := tt.Click(loc().KeyboardConfirm); err != nil {
		t.Fatalf("确认应可定位: %v", err)
	}
	if !deleted || !confirmed {
		t.Errorf("deleted=%v confirmed=%v, want true/true", deleted, confirmed)
	}
}

// TreeSelect 多选逐项切换、不关闭弹层。
func TestTreeSelectMultiple(t *testing.T) {
	open := ui.NewSignal(true)
	var paths [][]string
	data := []CascaderOptionData{
		{Label: "华东", Children: []CascaderOptionData{{Label: "上海"}, {Label: "杭州"}}},
	}
	view := func() {
		TreeSelect(open, data,
			TreeSelectMultiple(true),
			TreeSelectOnChange(func(path []string) { paths = append(paths, path) }),
		)
	}
	tt := ui.NewTester(view, 390, 400)
	tt.Frame()
	if err := tt.Click("上海"); err != nil {
		t.Fatalf("点击上海失败: %v", err)
	}
	if !open.Get() {
		t.Error("多选点击叶子不应关闭")
	}
	if err := tt.Click("杭州"); err != nil {
		t.Fatalf("点击杭州失败: %v", err)
	}
	if len(paths) != 2 || paths[1][1] != "杭州" {
		t.Errorf("paths = %v", paths)
	}
	// 子级相对分支标题缩进。
	branch, ok1 := tt.Find("华东")
	leaf, ok2 := tt.Find("上海")
	if ok1 && ok2 && leaf.X <= branch.X {
		t.Errorf("叶子应缩进于分支标题之下: 华东 X=%v 上海 X=%v", branch.X, leaf.X)
	}
}

// WaterMark 支持旋转参数。
func TestWaterMarkRotation(t *testing.T) {
	view := func() {
		WaterMark(func() {
			List([]ListItem{{Title: "内容行"}})
		}, "机密", WaterMarkRotation(30), WaterMarkOpacity(0.1), WaterMarkGap(40, 40))
	}
	ui.NewTester(view, 390, 200).Frame()
}

// IndexBar 触摸按下滑动实时定位索引。
func TestIndexBarTouch(t *testing.T) {
	cur := ui.NewSignal(0)
	picked := -1
	view := func() {
		ui.Column().Style().Children(func() {
			IndexBar(cur, []string{"A", "B", "C"},
				IndexBarOnSelect(func(i int) { picked = i }))
		})
	}
	tt := ui.NewTester(view, 200, 200)
	tt.Frame()
	rB, ok := tt.Find("B")
	if !ok {
		t.Fatal("B 应可定位")
	}
	tt.FingerDown(ui.Point{X: rB.Center().X, Y: rB.Center().Y})
	if cur.Get() != 1 || picked != 1 {
		t.Errorf("按住 B: cur=%d picked=%d, want 1/1", cur.Get(), picked)
	}
	// 下滑到 C。
	rC, _ := tt.Find("C")
	tt.FingerMove(ui.Point{X: rC.Center().X, Y: rC.Center().Y})
	if cur.Get() != 2 || picked != 2 {
		t.Errorf("滑到 C: cur=%d picked=%d, want 2/2", cur.Get(), picked)
	}
	tt.FingerUp(ui.Point{X: rC.Center().X, Y: rC.Center().Y})
}

// IndexBar 轻点单项只触发一次 onSelect（指针按下与 click 不重复回调）。
func TestIndexBarTapOnce(t *testing.T) {
	cur := ui.NewSignal(0)
	selects := 0
	view := func() {
		IndexBar(cur, []string{"A", "B", "C"}, IndexBarOnSelect(func(i int) { selects++ }))
	}
	tt := ui.NewTester(view, 200, 200)
	tt.Frame()
	if err := tt.Click("B"); err != nil {
		t.Fatalf("B 应可点击: %v", err)
	}
	if cur.Get() != 1 || selects != 1 {
		t.Errorf("单击 B: cur=%d selects=%d, want 1/1", cur.Get(), selects)
	}
}

// FloatingPanel 把手上下拖拽吸附到最近档位。
func TestFloatingPanelDrag(t *testing.T) {
	anchor := ui.NewSignal(0)
	onAnchor := -1
	view := func() {
		FloatingPanel(anchor, func() {
			ui.Text("面板内容")
		}, FloatingPanelAnchors([]float32{150, 300}),
			FloatingPanelOnAnchor(func(i int) { onAnchor = i }))
	}
	tt := ui.NewTester(view, 390, 500)
	tt.Frame()
	// anchors 是 DIP 高度：初始 150px，内容在底部，把手在面板顶部。
	r, ok := tt.Find("面板内容")
	if !ok {
		t.Fatal("面板内容应可定位")
	}
	handleY := r.Y - 14
	tt.FingerDown(ui.Point{X: 195, Y: handleY})
	tt.FingerMove(ui.Point{X: 195, Y: handleY - 140})
	tt.FingerUp(ui.Point{X: 195, Y: handleY - 140})
	tt.Frame()
	if anchor.Get() != 1 || onAnchor != 1 {
		t.Errorf("上拖应吸附到 300px 档: anchor=%d onAnchor=%d, want 1/1", anchor.Get(), onAnchor)
	}
	if err := tt.Click("面板内容"); err != nil {
		t.Errorf("拖拽展开后内容仍应可定位: %v", err)
	}
}

// FloatingBubble 默认仅纵向拖动（antd-mobile axis="y"），不磁吸。
func TestFloatingBubbleDrag(t *testing.T) {
	clicked := false
	var gotOffset ui.Point
	view := func() {
		FloatingBubble(FloatingBubbleOnClick(func() { clicked = true }),
			FloatingBubbleOnOffsetChange(func(x, y float32) { gotOffset = ui.Point{X: x, Y: y} }))
	}
	tt := ui.NewTester(view, 200, 100)
	tt.Frame()
	tt.FingerDown(ui.Point{X: 24, Y: 24})
	tt.FingerMove(ui.Point{X: 100, Y: 40})
	tt.FingerMove(ui.Point{X: 130, Y: 40})
	tt.FingerUp(ui.Point{X: 130, Y: 40})
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	// 默认 axis="y"：横向不移动，纵向跟随 +16 → 中心 (24, 40)。
	tt.ClickAt(ui.Point{X: 24, Y: 40})
	if !clicked {
		t.Error("纵向拖拽后气泡应仍可点击")
	}
	if gotOffset.X != 0 || gotOffset.Y != 16 {
		t.Errorf("默认 axis=y 偏移 = (%v,%v), want (0,16)", gotOffset.X, gotOffset.Y)
	}
}

// FloatingBubble axis="xy" + magnetic="x" 松手吸附左右边界。
func TestFloatingBubbleMagnetic(t *testing.T) {
	clicked := false
	view := func() {
		FloatingBubble(FloatingBubbleAxis("xy"), FloatingBubbleMagnetic("x"),
			FloatingBubbleOnClick(func() { clicked = true }))
	}
	tt := ui.NewTester(view, 200, 100)
	tt.Frame()
	tt.FingerDown(ui.Point{X: 24, Y: 24})
	tt.FingerMove(ui.Point{X: 120, Y: 40})
	tt.FingerUp(ui.Point{X: 120, Y: 40})
	tt.Frame()
	tt.Advance(800 * time.Millisecond)
	// 吸附右边界：目标偏移 X = 200 - 48 = 152，中心 x = 176。
	tt.ClickAt(ui.Point{X: 176, Y: 40})
	if !clicked {
		t.Error("磁吸右边界后点击应触发 onClick")
	}
}

// InfiniteScroll 加载 / 失败 / 没有更多三态与触底回调。
func TestInfiniteScrollStates(t *testing.T) {
	loading := ui.NewSignal(false)
	failed := ui.NewSignal(false)
	hasMore := true
	loads, retries := 0, 0
	view := func() {
		ui.Column().Style().Children(func() {
			InfiniteScroll(
				InfiniteScrollHasMore(func() bool { return hasMore }),
				InfiniteScrollOnLoad(func() { loads++ }),
				InfiniteScrollOnRetry(func() { retries++ }),
				InfiniteScrollLoading(loading),
				InfiniteScrollFailed(failed),
			)
		})
	}
	tt := ui.NewTester(view, 390, 200)
	tt.Frame()
	if loads == 0 {
		t.Fatal("进入视口应触发 OnLoad")
	}
	loading.Set(true)
	tt.Frame()
	if err := tt.Click(loc().InfLoading); err != nil {
		t.Errorf("加载中文案应可定位: %v", err)
	}
	before := loads
	tt.Frame()
	if loads != before {
		t.Errorf("加载中不应重复触发: %d -> %d", before, loads)
	}
	loading.Set(false)
	failed.Set(true)
	tt.Frame()
	if err := tt.Click(loc().InfFailed); err != nil {
		t.Errorf("失败文案应可定位: %v", err)
	}
	if err := tt.Click(loc().InfRetry); err != nil {
		t.Fatalf("重试按钮应可定位: %v", err)
	}
	if retries != 1 || failed.Get() {
		t.Errorf("重试后 retries=%d failed=%v, want 1/false", retries, failed.Get())
	}
	// hasMore 为非响应式回调：经 failed 信号变化触发重新求值。
	hasMore = false
	loading.Set(false)
	failed.Set(true)
	tt.Frame()
	failed.Set(false)
	tt.Frame()
	if err := tt.Click(loc().InfNoMore); err != nil {
		t.Errorf("没有更多文案应可定位: %v", err)
	}
}

// Swiper 自动播放与循环。
func TestSwiperAutoplay(t *testing.T) {
	page := ui.NewSignal(0)
	changed := -1
	view := func() {
		Swiper(page, 3, func(i int) { ui.Textf("第 %d 页", i+1) },
			SwiperAutoplay(true), SwiperLoop(true), SwiperOnChange(func(i int) { changed = i }))
	}
	tt := ui.NewTester(view, 390, 200)
	tt.Frame()
	tt.Advance(swiperAutoplayInterval + 100*time.Millisecond)
	if page.Get() != 1 || changed != 1 {
		t.Errorf("自动播放后 page=%d changed=%d, want 1/1", page.Get(), changed)
	}
	tt.Advance(swiperAutoplayInterval)
	tt.Advance(swiperAutoplayInterval)
	if page.Get() != 0 {
		t.Errorf("循环应回到第 0 页，got %d", page.Get())
	}
}

// ImageViewer 横滑翻页与页码同步。
func TestImageViewerSwipe(t *testing.T) {
	open := ui.NewSignal(true)
	page := ui.NewSignal(0)
	view := func() {
		ImageViewer(open, page, 3, func(i int) {
			ui.Textf("图片 %d", i+1)
		})
	}
	tt := ui.NewTester(view, 390, 400)
	tt.Frame()
	tt.FingerDown(ui.Point{X: 320, Y: 200})
	tt.FingerMove(ui.Point{X: 240, Y: 200})
	tt.FingerMove(ui.Point{X: 100, Y: 200})
	tt.FingerUp(ui.Point{X: 100, Y: 200})
	tt.Advance(600 * time.Millisecond)
	if page.Get() != 1 {
		t.Fatalf("左滑应翻到第 2 张，got %d", page.Get())
	}
	if err := tt.Click("2/3"); err != nil {
		t.Errorf("翻页后页码应更新为 2/3: %v", err)
	}
}

// CalendarRange 区间选择：两次点击成范围（逆序自动排序），完成后
// 再点开启新一轮。
func TestCalendarRange(t *testing.T) {
	start := ui.NewSignal(time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local))
	end := ui.NewSignal(time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local))
	var got [][2]time.Time
	view := func() {
		CalendarRange(start, end, CalendarOnRange(func(s, e time.Time) {
			got = append(got, [2]time.Time{s, e})
		}))
	}
	tt := ui.NewTester(view, 390, 500)
	tt.Frame()
	if err := tt.Click("5"); err != nil {
		t.Fatalf("点击 5 失败: %v", err)
	}
	if start.Get().Day() != 5 || end.Get().Day() != 5 || len(got) != 0 {
		t.Fatalf("首次点击应为起点且不回调: start=%d end=%d got=%d",
			start.Get().Day(), end.Get().Day(), len(got))
	}
	if err := tt.Click("16"); err != nil {
		t.Fatalf("点击 16 失败: %v", err)
	}
	if len(got) != 1 || got[0][0].Day() != 5 || got[0][1].Day() != 16 {
		t.Fatalf("应形成 [5,16]: got=%v", got)
	}
	if err := tt.Click("20"); err != nil {
		t.Fatalf("点击 20 失败: %v", err)
	}
	if err := tt.Click("8"); err != nil {
		t.Fatalf("点击 8 失败: %v", err)
	}
	if len(got) != 2 || got[1][0].Day() != 8 || got[1][1].Day() != 20 {
		t.Fatalf("逆序点击应排序为 [8,20]: got=%v", got)
	}
}

// Calendar 月份切换与外部值同步。
func TestCalendarMonthNav(t *testing.T) {
	day := ui.NewSignal(time.Date(2026, 12, 10, 0, 0, 0, 0, time.Local))
	view := func() { Calendar(day) }
	tt := ui.NewTester(view, 390, 500)
	tt.Frame()
	if _, ok := tt.Find("2026年12月"); !ok {
		t.Fatal("初始应显示 2026年12月")
	}
	if err := tt.Click(loc().CalendarNextMonth); err != nil {
		t.Fatalf("下一月按钮应可点: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("2027年1月"); !ok {
		t.Error("翻页后应显示 2027年1月")
	}
	if err := tt.Click(loc().CalendarPrevMonth); err != nil {
		t.Fatalf("上一月按钮应可点: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("2026年12月"); !ok {
		t.Error("翻回后应显示 2026年12月")
	}
	day.Set(time.Date(2027, 3, 15, 0, 0, 0, 0, time.Local))
	tt.Frame()
	if _, ok := tt.Find("2027年3月"); !ok {
		t.Error("外部改值后视图应跟随到 2027年3月")
	}
}

// Calendar min/max 限制不可选日期。
func TestCalendarBounds(t *testing.T) {
	day := ui.NewSignal(time.Date(2026, 12, 12, 0, 0, 0, 0, time.Local))
	minD := time.Date(2026, 12, 10, 0, 0, 0, 0, time.Local)
	maxD := time.Date(2026, 12, 20, 0, 0, 0, 0, time.Local)
	view := func() {
		Calendar(day, CalendarMinDate(minD), CalendarMaxDate(maxD))
	}
	tt := ui.NewTester(view, 390, 500)
	tt.Frame()
	_ = tt.Click("5") // 早于最小日期
	if day.Get().Day() != 12 {
		t.Errorf("早于 min 的日期不应可选中: day=%d", day.Get().Day())
	}
	_ = tt.Click("25") // 晚于最大日期
	if day.Get().Day() != 12 {
		t.Errorf("晚于 max 的日期不应可选中: day=%d", day.Get().Day())
	}
	if err := tt.Click("17"); err != nil {
		t.Fatalf("范围内日期 17 应可点: %v", err)
	}
	if day.Get().Day() != 17 {
		t.Errorf("点击 17 后 day=%d, want 17", day.Get().Day())
	}
}

// TreeSelectOnCheck 多选回调区分勾选 / 取消。
func TestTreeSelectOnCheck(t *testing.T) {
	open := ui.NewSignal(true)
	var states []bool
	var lastPath []string
	data := []CascaderOptionData{
		{Label: "华东", Children: []CascaderOptionData{{Label: "上海"}, {Label: "杭州"}}},
	}
	view := func() {
		TreeSelect(open, data, TreeSelectMultiple(true),
			TreeSelectOnCheck(func(path []string, checked bool) {
				lastPath = path
				states = append(states, checked)
			}))
	}
	tt := ui.NewTester(view, 390, 400)
	tt.Frame()
	if err := tt.Click("上海"); err != nil {
		t.Fatalf("点击上海失败: %v", err)
	}
	if err := tt.Click("上海"); err != nil {
		t.Fatalf("再次点击上海失败: %v", err)
	}
	if len(states) != 2 || states[0] != true || states[1] != false {
		t.Errorf("应依次回调勾选 / 取消: states=%v", states)
	}
	if len(lastPath) != 2 || lastPath[1] != "上海" {
		t.Errorf("路径应为 华东/上海: %v", lastPath)
	}
}

// InfiniteScrollHasMoreSignal 驱动「没有更多」三态。
func TestInfiniteScrollHasMoreSignal(t *testing.T) {
	more := ui.NewSignal(true)
	loads := 0
	view := func() {
		ui.Column().Style().Children(func() {
			InfiniteScroll(
				InfiniteScrollHasMoreSignal(more),
				InfiniteScrollOnLoad(func() { loads++ }),
			)
		})
	}
	tt := ui.NewTester(view, 390, 200)
	tt.Frame()
	if loads == 0 {
		t.Fatal("进入视口应触发 OnLoad")
	}
	more.Set(false)
	tt.Frame()
	if err := tt.Click(loc().InfNoMore); err != nil {
		t.Errorf("信号为 false 应显示没有更多: %v", err)
	}
	if loads != 1 {
		t.Errorf("没有更多后不应再加载: loads=%d", loads)
	}
	more.Set(true)
	tt.Frame()
	if loads != 2 {
		t.Errorf("恢复更多后应重新触发加载: loads=%d", loads)
	}
}

// CalendarPicker 使用草稿信号：点选日期但关闭（不确认）不改外部信号、不触发
// OnChoose；确认时才一次写回并回调一次（修复点选即回调、确认再回调）。
func TestCalendarPickerStagesUntilConfirm(t *testing.T) {
	open := ui.NewSignal(true)
	day := ui.NewSignal(time.Date(2026, 12, 10, 0, 0, 0, 0, time.Local))
	chosen := 0
	var got time.Time
	view := func() {
		CalendarPicker(open, day, CalendarOnChoose(func(d time.Time) {
			chosen++
			got = d
		}))
	}
	tt := ui.NewTester(view, 390, 520)
	tt.Frame()
	if err := tt.Click("17"); err != nil {
		t.Fatalf("点击草稿日期 17 失败: %v", err)
	}
	if day.Get().Day() != 10 || chosen != 0 {
		t.Fatalf("未确认前外部 day=%d chosen=%d, want 10/0", day.Get().Day(), chosen)
	}
	if err := tt.Click(loc().Close); err != nil {
		t.Fatalf("点击关闭失败: %v", err)
	}
	tt.Advance(600 * time.Millisecond) // 等退出弹簧动画结束，遮罩完全离场
	tt.Frame()
	if open.Get() {
		t.Fatal("点击关闭后弹层应关闭")
	}
	if day.Get().Day() != 10 || chosen != 0 {
		t.Errorf("关闭后外部 day=%d chosen=%d, want 10/0", day.Get().Day(), chosen)
	}
	// 重新打开：草稿回到外部值 10，再点 17 并确认 → 写回 17 且只回调一次。
	open.Set(true)
	tt.Advance(600 * time.Millisecond) // 等弹出弹簧动画到位
	tt.Frame()
	tt.Frame()
	if err := tt.Click("17"); err != nil {
		t.Fatalf("重新打开后点击 17 失败: %v", err)
	}
	if err := tt.Click(loc().CalendarConfirm); err != nil {
		t.Fatalf("点击确认失败: %v", err)
	}
	tt.Frame()
	if day.Get().Day() != 17 || chosen != 1 || got.Day() != 17 {
		t.Errorf("确认后 day=%d chosen=%d got=%v, want 17/1/17日", day.Get().Day(), chosen, got)
	}
}

// CalendarPickerView 显式 min/max 决定月份范围（此前忽略边界、固定当前月
// 起的 7 个月，导致历史范围看不到、远期上限也被截断）。
func TestCalendarPickerViewMonthBounds(t *testing.T) {
	day := ui.NewSignal(time.Date(2025, 3, 15, 0, 0, 0, 0, time.Local))
	view := func() {
		CalendarPickerView(day,
			CalendarMinDate(time.Date(2025, 1, 1, 0, 0, 0, 0, time.Local)),
			CalendarMaxDate(time.Date(2025, 6, 30, 0, 0, 0, 0, time.Local)))
	}
	tt := ui.NewTester(view, 390, 2400)
	tt.Frame()
	for _, want := range []string{"2025年1月", "2025年6月"} {
		if _, ok := tt.Find(want); !ok {
			t.Errorf("显式边界内月份 %q 应渲染", want)
		}
	}
	if _, ok := tt.Find("2026年12月"); ok {
		t.Error("显式 max 之外的月份 2026年12月 不应渲染")
	}
}
