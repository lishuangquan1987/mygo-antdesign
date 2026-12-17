package ant

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// TestFormatNumberNonFinite formatNumber 对 ±Inf / NaN 不应拼出「+,Inf」这类非法文本。
func TestFormatNumberNonFinite(t *testing.T) {
	cases := []struct {
		v    float64
		want string
	}{
		{math.Inf(1), "+Inf"},
		{math.Inf(-1), "-Inf"},
		{math.NaN(), "NaN"},
	}
	for _, c := range cases {
		if got := formatNumber(c.v, 2); got != c.want {
			t.Errorf("formatNumber(%v) = %q, want %q", c.v, got, c.want)
		}
	}
}

// TestGridColumnsNonPositive 0 / 负列数应钳制为 1 列，仍按网格排版且不 panic。
func TestGridColumnsNonPositive(t *testing.T) {
	for _, cols := range []int{0, -3} {
		view := func() {
			Apply(Light())
			g := Grid(GridColumns(cols))
			g.Children(func() {
				ui.Text("格一")
				ui.Text("格二")
			})
		}
		tt := ui.NewTester(view, 360, 160)
		tt.Frame()
		if !tt.HasText("格一") || !tt.HasText("格二") {
			t.Errorf("GridColumns(%d) 子项未渲染", cols)
		}
	}
}

// TestFormItemExplicitErrorBeatsRequired 显式 FormItemErrorText 优先于必填默认文案。
func TestFormItemExplicitErrorBeatsRequired(t *testing.T) {
	name := ui.NewSignal("")
	view := func() {
		Apply(Light())
		Form(func() {
			FormItem("邮箱", func() { TextInput(name) },
				FormItemRequired(),
				FormItemErrorText("请填写公司邮箱"))
		})
	}
	tt := ui.NewTester(view, 420, 200)
	tt.Frame()
	if !tt.HasText("请填写公司邮箱") {
		t.Error("显式错误文案未显示")
	}
	if tt.HasText(loc().FormRequired) {
		t.Error("显式错误文案应优先于必填默认文案")
	}
}

// TestPopconfirmPreservesTriggerOnClick 气泡确认框不再覆盖触发器自身的 OnClick。
func TestPopconfirmPreservesTriggerOnClick(t *testing.T) {
	clicks := 0
	view := func() {
		Apply(Light())
		Popconfirm("确认删除？", func() ui.Element {
			return Button("删除", OnClick(func() { clicks++ }))
		})
	}
	tt := ui.NewTester(view, 480, 260)
	tt.Frame()
	if err := tt.Click("删除"); err != nil {
		t.Fatalf("点击触发器失败: %v", err)
	}
	tt.Frame()
	if clicks != 1 {
		t.Errorf("触发器 OnClick 触发 %d 次, want 1", clicks)
	}
	if !tt.HasText("确认删除？") {
		t.Error("Popconfirm 气泡未弹出")
	}
}

// TestPickerDisabledNotDoubleDimmed 禁用日期框只按 antd 禁用色绘制，不再叠加 50% 淡化。
func TestPickerDisabledNotDoubleDimmed(t *testing.T) {
	th := Light().toTheme()
	want := internal.FillDisabled(th)
	d := ui.NewSignal(time.Date(2026, 11, 27, 0, 0, 0, 0, time.Local))
	view := func() {
		Apply(Light())
		DateInput(d, Disabled(true))
	}
	tt := ui.NewTester(view, 320, 120)
	tt.Frame()
	got := tt.Image().RGBAAt(200, 16)
	if got.R != want.R || got.G != want.G || got.B != want.B {
		t.Errorf("禁用日期框底色 = rgb(%d,%d,%d), want rgb(%d,%d,%d)（不应叠加自动淡化）",
			got.R, got.G, got.B, want.R, want.G, want.B)
	}
}

// TestUploadNoChangeNoOnChange 重复选择已存在文件不应触发 OnChange。
func TestUploadNoChangeNoOnChange(t *testing.T) {
	changed := 0
	files := ui.NewSignalFunc([]UploadFile(nil), nil)
	view := func() {
		Apply(Light())
		Upload(files,
			UploadOpenDialog(func() []string { return []string{"/tmp/a.png"} }),
			UploadOnChange(func([]UploadFile) { changed++ }))
	}
	tt := ui.NewTester(view, 480, 200)
	tt.Frame()
	rect, ok := tt.Find(loc().UploadHint)
	if !ok {
		t.Fatal("未找到拖放区")
	}
	tt.ClickAt(rect.Center())
	tt.Frame()
	tt.ClickAt(rect.Center())
	tt.Frame()
	if changed != 1 {
		t.Errorf("重复选择同一文件后 OnChange 触发 %d 次, want 1", changed)
	}
}

// TestUploadPictureCardHidesAddAtMaxCount 图片卡片达到数量上限后隐藏上传格。
func TestUploadPictureCardHidesAddAtMaxCount(t *testing.T) {
	render := func(files []UploadFile, max int) *ui.Tester {
		sig := ui.NewSignalFunc(files, nil)
		view := func() {
			Apply(Light())
			Upload(sig, UploadPictureCard(), UploadMaxCount(max))
		}
		tt := ui.NewTester(view, 480, 240)
		tt.Frame()
		return tt
	}
	full := render([]UploadFile{{Name: "a.png", Path: "/tmp/a.png"}}, 1)
	if _, ok := full.Find(loc().UploadClick); ok {
		t.Error("达到 maxCount 后图片卡片上传格应隐藏")
	}
	notFull := render([]UploadFile{{Name: "a.png", Path: "/tmp/a.png"}}, 2)
	if _, ok := notFull.Find(loc().UploadClick); !ok {
		t.Error("未达 maxCount 时图片卡片上传格应显示")
	}
}

// TestTabsClampsOutOfRange 越界选中下标钳制到合法范围。
func TestTabsClampsOutOfRange(t *testing.T) {
	tab := ui.NewSignal(99)
	view := func() {
		Apply(Light())
		Tabs(tab, []TabItem{Tab("常规"), Tab("外观")})
	}
	tt := ui.NewTester(view, 360, 120)
	tt.Frame()
	if tab.Peek() != 1 {
		t.Errorf("越界选中下标钳制后 = %d, want 1", tab.Peek())
	}
	tab.Set(-5)
	tt.Frame()
	if tab.Peek() != 0 {
		t.Errorf("负选中下标钳制后 = %d, want 0", tab.Peek())
	}
}

// TestTabsDisabledNotSelectable 禁用页签点击不改变选中项。
func TestTabsDisabledNotSelectable(t *testing.T) {
	tab := ui.NewSignal(0)
	view := func() {
		Apply(Light())
		Tabs(tab, []TabItem{Tab("常规"), {Label: "禁用", Disabled: true}})
	}
	tt := ui.NewTester(view, 360, 120)
	tt.Frame()
	_ = tt.Click("禁用")
	tt.Frame()
	if tab.Peek() != 0 {
		t.Errorf("禁用页签被点击后选中 = %d, want 0", tab.Peek())
	}
}

// TestStepsClampsAndBlocksDisabled 步骤条越界钳制，禁用步骤不可点击切换。
func TestStepsClampsAndBlocksDisabled(t *testing.T) {
	step := ui.NewSignal(99)
	view := func() {
		Apply(Light())
		Steps(step, []StepItem{Step("填写"), Step("确认"), Step("支付")}, StepsClickable())
	}
	tt := ui.NewTester(view, 560, 160)
	tt.Frame()
	if step.Peek() != 2 {
		t.Errorf("越界 current 钳制后 = %d, want 2", step.Peek())
	}
	step.Set(0)
	tt.Frame()
	if err := tt.Click("确认"); err != nil {
		t.Fatalf("点击步骤失败: %v", err)
	}
	tt.Frame()
	if step.Peek() != 1 {
		t.Errorf("点击可点击步骤后 current = %d, want 1", step.Peek())
	}

	disabledStep := ui.NewSignal(0)
	view2 := func() {
		Apply(Light())
		Steps(disabledStep, []StepItem{Step("填写"), {Title: "确认", Disabled: true}}, StepsClickable())
	}
	tt2 := ui.NewTester(view2, 560, 160)
	tt2.Frame()
	_ = tt2.Click("确认")
	tt2.Frame()
	if disabledStep.Peek() != 0 {
		t.Errorf("禁用步骤被点击后 current = %d, want 0", disabledStep.Peek())
	}
}

// TestRatingKeyboard 评分作为 slider 角色响应方向键 / Home / End。
func TestRatingKeyboard(t *testing.T) {
	score := ui.NewSignal(2)
	view := func() {
		Apply(Light())
		Rating(score)
	}
	tt := ui.NewTester(view, 360, 120)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if score.Peek() != 3 {
		t.Fatalf("右方向键后 = %d, want 3", score.Peek())
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if score.Peek() != 5 {
		t.Errorf("End 后 = %d, want 5", score.Peek())
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if score.Peek() != 0 {
		t.Errorf("Home 后 = %d, want 0", score.Peek())
	}

	disabledScore := ui.NewSignal(2)
	view2 := func() {
		Apply(Light())
		Rating(disabledScore, Disabled(true))
	}
	tt2 := ui.NewTester(view2, 360, 120)
	tt2.Frame()
	tt2.Key(0, ui.KeyTab)
	tt2.Frame()
	tt2.Key(0, ui.KeyRight)
	tt2.Frame()
	if disabledScore.Peek() != 2 {
		t.Errorf("禁用评分响应键盘后 = %d, want 2", disabledScore.Peek())
	}
}

// TestTransferDisabledNotDoubleDimmedAndSearchLabel 禁用穿梭框不叠加自动淡化，
// 搜索框带无障碍名。
func TestTransferDisabledNotDoubleDimmedAndSearchLabel(t *testing.T) {
	th := Light().toTheme()
	want := internal.FillDisabled(th)
	right := ui.NewSignalFunc([]string{}, nil)
	view := func() {
		Apply(Light())
		Transfer(right, []TransferItem{{Key: "a", Label: "A"}},
			TransferSearchable(), Disabled(true))
	}
	tt := ui.NewTester(view, 480, 260)
	tt.Frame()
	got := tt.Image().RGBAAt(90, 180)
	if got.R != want.R || got.G != want.G || got.B != want.B {
		t.Errorf("禁用穿梭框面板底色 = rgb(%d,%d,%d), want rgb(%d,%d,%d)",
			got.R, got.G, got.B, want.R, want.G, want.B)
	}
	if _, ok := tt.Find(loc().Search); !ok {
		t.Error("穿梭框搜索框缺少无障碍名")
	}
}

// TestPaginationKeepsControlsAcrossPageChange 翻页不会重建每页条数选择与快跳输入框。
func TestPaginationKeepsControlsAcrossPageChange(t *testing.T) {
	page := ui.NewSignal(1)
	view := func() {
		Apply(Light())
		Pagination(page, 1000, PaginationQuickJumper(), PaginationPageSize(10))
	}
	tt := ui.NewTester(view, 800, 140)
	tt.Frame()
	// 1. 快跳输入框：输入 "1" 后外部翻页，焦点与内容仍保留，继续输入 "2" 得到 12。
	rect, ok := tt.Find(loc().PaginationJumpLabel)
	if !ok {
		t.Fatal("未找到快跳输入框")
	}
	tt.ClickAt(rect.Center())
	tt.Type("1")
	tt.Frame()
	page.Set(2)
	tt.Frame()
	tt.Type("2")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if page.Peek() != 12 {
		t.Errorf("外部翻页后快跳输入仍应保留焦点/内容，回车后 page = %d, want 12", page.Peek())
	}

	// 2. 每页条数下拉：打开弹层后外部翻页，弹层不关闭。
	page2 := ui.NewSignal(1)
	view2 := func() {
		Apply(Light())
		Pagination(page2, 100, PaginationPageSize(10))
	}
	tt2 := ui.NewTester(view2, 720, 140)
	tt2.Frame()
	label := sprintf(loc().PaginationPerPageFormat, 10)
	if err := tt2.Click(label); err != nil {
		t.Fatalf("打开每页条数下拉失败: %v", err)
	}
	tt2.Frame()
	if !tt2.HasText(sprintf(loc().PaginationPerPageFormat, 20)) {
		t.Fatal("每页条数下拉未展开")
	}
	page2.Set(2)
	tt2.Frame()
	if !tt2.HasText(sprintf(loc().PaginationPerPageFormat, 20)) {
		t.Error("翻页后每页条数下拉弹层被重建关闭")
	}
}

// TestConfirmOptionAppliedOnce Confirm 不应把传入的 ModalOption 应用两次。
func TestConfirmOptionAppliedOnce(t *testing.T) {
	applied := 0
	open := ui.NewSignal(true)
	view := func() {
		Apply(Light())
		Confirm(open, "标题", func(*modalConfig) { applied++ })
	}
	tt := ui.NewTester(view, 640, 360)
	tt.Frame()
	if applied != 1 {
		t.Errorf("ModalOption 应用 %d 次, want 1", applied)
	}
}

// TestSelectOfDoesNotMutateCallerSlice SelectOf 追加内部选项不应覆盖调用方切片底层数组。
func TestSelectOfDoesNotMutateCallerSlice(t *testing.T) {
	sentinelCalled := false
	backing := make([]ControlOption, 2)
	backing[1] = func(*controlConfig) { sentinelCalled = true }
	base := backing[:1]
	sel := ui.NewSignal("a")
	view := func() {
		Apply(Light())
		SelectOf(sel, []SelectItem[string]{{Label: "A", Value: "a"}}, base...)
	}
	tt := ui.NewTester(view, 240, 120)
	tt.Frame()
	backing[1](&controlConfig{})
	if !sentinelCalled {
		t.Error("SelectOf 覆盖了调用方切片底层数组")
	}
}

// TestTypographyCopyTimerResets 连续点击复制会顺延 3 秒恢复，而不是被旧定时器提前复位。
func TestTypographyCopyTimerResets(t *testing.T) {
	view := func() {
		Apply(Light())
		Paragraph("订单号 202411260001", TextCopyable())
	}
	tt := ui.NewTester(view, 480, 160)
	tt.Frame()
	if err := tt.Click(loc().Copy); err != nil {
		t.Fatalf("点击复制失败: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find(loc().CopySuccess); !ok {
		t.Fatal("点击后未进入复制成功态")
	}
	tt.Advance(2 * time.Second)
	tt.Frame()
	if err := tt.Click(loc().CopySuccess); err != nil {
		t.Fatalf("再次点击复制失败: %v", err)
	}
	tt.Frame()
	tt.Advance(2 * time.Second)
	tt.Frame()
	if _, ok := tt.Find(loc().CopySuccess); !ok {
		t.Error("第二次点击应把成功态顺延到 3 秒，旧定时器不应提前复位")
	}
	tt.Advance(1500 * time.Millisecond)
	tt.Frame()
	if _, ok := tt.Find(loc().Copy); !ok {
		t.Error("第二次点击 3 秒后应恢复为复制态")
	}
}

// TestSidebarSectionPanicRestoresDepth 子闭包 panic 时缩进深度栈必须恢复。
func TestSidebarSectionPanicRestoresDepth(t *testing.T) {
	before := sidebarDepthCurrent()
	func() {
		defer func() {
			if recover() == nil {
				t.Error("预期子闭包 panic 继续向外传播")
			}
		}()
		view := func() {
			Apply(Light())
			SidebarSection("坏分区", func() { panic("boom") }, SidebarSectionCollapsible())
		}
		tt := ui.NewTester(view, 240, 200)
		tt.Frame()
	}()
	if got := sidebarDepthCurrent(); got != before {
		t.Errorf("panic 后缩进深度 = %d, want %d", got, before)
	}
}
