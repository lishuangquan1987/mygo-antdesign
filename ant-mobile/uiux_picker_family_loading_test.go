package antmobile

import (
	"bytes"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// checkPickerLoadingSpinner 断言居中 32×32 的 SpinLoading：通过无障碍
// RoleProgress 找到它，核对尺寸/圆心并让调用处继续做内容与状态断言。
func checkPickerLoadingSpinner(t *testing.T, tt *ui.Tester, width, centerY float32) ui.AccessInfo {
	t.Helper()
	spinner := pickerLoadingSpinner(t, tt)
	if spinner.Bounds.W != 32 || spinner.Bounds.H != 32 {
		t.Errorf("loading SpinLoading 尺寸=%v×%v，want 32×32", spinner.Bounds.W, spinner.Bounds.H)
	}
	if got := spinner.Bounds.X + spinner.Bounds.W/2; math.Abs(float64(got-width/2)) > 1.5 {
		t.Errorf("loading SpinLoading 水平中心=%.1f，want %.1f", got, width/2)
	}
	if got := spinner.Bounds.Y + spinner.Bounds.H/2; math.Abs(float64(got-centerY)) > 2 {
		t.Errorf("loading SpinLoading 垂直中心=%.1f，want %.1f", got, centerY)
	}
	return spinner
}

// pickerFamilyLoadingData 是级联加载态的新鲜测试数据，标签不与 header/按钮
// 文案重叠，便于用 HasText 确认 loading 时没有任何滚轮/列表项。
func pickerFamilyLoadingData() []CascaderOptionData {
	return []CascaderOptionData{
		{Label: "浙A", Children: []CascaderOptionData{{Label: "杭A"}, {Label: "宁A"}}},
		{Label: "苏B", Children: []CascaderOptionData{{Label: "南B"}}},
	}
}

// TestDatePickerLoadingState：antd-mobile DatePickerProps 通过
// Pick<PickerProps,...> 带 loading/loadingContent，复用 Picker 的 loading
// 表现。DatePicker loading=true 时保留标题/取消/确定，确定禁用且点击不写回
// 或触发回调；头部下方是居中 32×32 SpinLoading，不再渲染年月日滚轮。
func TestDatePickerLoadingState(t *testing.T) {
	day := ui.NewSignal(time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC))
	before := day.Peek()
	selects, closes := 0, 0
	tt := ui.NewTester(func() {
		DatePicker(day,
			DatePickerTitle("选择日期"),
			DatePickerLoading(true),
			DatePickerOnSelect(func() { selects++ }),
			DatePickerOnClose(func() { closes++ }),
		)
	}, 390, 600)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.HasText("选择日期") {
		t.Error("DatePicker loading 时应保留标题")
	}
	if tt.HasText("12") {
		t.Errorf("DatePicker loading=true 时不应渲染月份滚轮 12：%q", tt.Texts())
	}
	checkPickerLoadingSpinner(t, tt, 390, 173.27054)
	confirm, ok := tt.AccessByRole(ui.RoleButton, loc().ConfirmPicker)
	if !ok || !confirm.Disabled {
		t.Errorf("DatePicker loading 时确定应 aria-disabled：ok=%v disabled=%v", ok, confirm.Disabled)
	}
	if cancel, ok := tt.AccessByRole(ui.RoleButton, loc().Cancel); !ok || cancel.Disabled {
		t.Errorf("DatePicker loading 时取消应可用：ok=%v disabled=%v", ok, cancel.Disabled)
	}
	if r, ok := tt.Find(loc().ConfirmPicker); ok {
		tt.ClickAt(r.Center())
		tt.Frame()
	}
	if !day.Peek().Equal(before) || selects != 0 || closes != 0 {
		t.Errorf("DatePicker loading 点击确定不应写回/回调：day=%v selects=%d closes=%d", day.Peek(), selects, closes)
	}
	if err := tt.Click(loc().Cancel); err != nil {
		t.Fatalf("DatePicker loading 点击取消失败：%v", err)
	}
	tt.Frame()
	if !day.Peek().Equal(before) || closes != 1 || selects != 0 {
		t.Errorf("DatePicker loading 取消后 day=%v selects=%d closes=%d，want 原值/0/1", day.Peek(), selects, closes)
	}
}

// TestDatePickerLoadingFalseKeepsWheels：DatePickerLoading(false) 不应接管
// 默认滚轮/提交路径；月份滚轮与确定仍可用，onSelect 回调恰好一次。
func TestDatePickerLoadingFalseKeepsWheels(t *testing.T) {
	day := ui.NewSignal(time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC))
	selects := 0
	tt := ui.NewTester(func() {
		DatePicker(day, DatePickerTitle("选择日期"),
			DatePickerLoading(false),
			DatePickerOnSelect(func() { selects++ }))
	}, 390, 600)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.HasText("12") {
		t.Errorf("DatePickerLoading(false) 应渲染月份 12：%q", tt.Texts())
	}
	if err := tt.Click(loc().ConfirmPicker); err != nil {
		t.Fatalf("DatePickerLoading(false) 确定失败：%v", err)
	}
	tt.Frame()
	if selects != 1 {
		t.Errorf("DatePickerLoading(false) onSelect=%d want 1", selects)
	}
}

// TestDatePickerViewLoadingState：antd-mobile DatePickerViewProps 同样 Pick
// PickerViewProps 的 loading/loadingContent；loading=true 时 240 高滚轮区
// 用居中 SpinLoading 替换，周日/日期滚轮文本消失，value 不被改写。
func TestDatePickerViewLoadingState(t *testing.T) {
	day := ui.NewSignal(time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC))
	before := day.Peek()
	tt := ui.NewTester(func() {
		DatePickerView(day, DatePickerLoading(true))
	}, 390, 260)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if tt.HasText("12") {
		t.Errorf("DatePickerView loading=true 时不应渲染月份滚轮 12：%q", tt.Texts())
	}
	checkPickerLoadingSpinner(t, tt, 390, 120)
	if !day.Peek().Equal(before) {
		t.Errorf("DatePickerView loading 不应改写 date：got %v want %v", day.Peek(), before)
	}
}

// TestCascadePickerLoadingState：antd-mobile CascadePicker 复用 Picker props，
// loading=true 时保留取消/标题/确定；确定禁用点击不提交不关闭；头部下方
// 居中 SpinLoading 替换级联滚轮；取消关闭并仍触发取消/关闭回调。
func TestCascadePickerLoadingState(t *testing.T) {
	open := ui.NewSignal(true)
	top := ui.NewSignal(0)
	data := pickerFamilyLoadingData()
	cancels, closes, picks := 0, 0, 0
	tt := ui.NewTester(func() {
		CascadePicker(open, top, data,
			CascadeTitle("选择地区"), CascadeLoading(true),
			CascadeOnCancel(func() { cancels++ }),
			CascadeOnClose(func() { closes++ }),
			CascadeOnSelect(func([]string) { picks++ }),
		)
	}, 390, 600)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.HasText("选择地区") {
		t.Error("CascadePicker loading 时应保留标题")
	}
	for _, item := range []string{"浙A", "苏B", "杭A", "宁A", "南B"} {
		if tt.HasText(item) {
			t.Errorf("CascadePicker loading=true 时不应渲染级联滚轮项 %q", item)
		}
	}
	// Popup 底部锚定的 300 高面板：头部/滚轮区相对顶部窗口内缩 126.73，
	// 底部面板在 600 高窗口中从 y=300 开始，故 spin 中心=473.27054。
	checkPickerLoadingSpinner(t, tt, 390, 473.27054)
	confirm, ok := tt.AccessByRole(ui.RoleButton, loc().ConfirmPicker)
	if !ok || !confirm.Disabled {
		t.Errorf("CascadePicker loading 时确定应禁用：ok=%v disabled=%v", ok, confirm.Disabled)
	}
	if r, ok := tt.Find(loc().ConfirmPicker); ok {
		tt.ClickAt(r.Center())
		tt.Frame()
	}
	if !open.Peek() || top.Peek() != 0 || picks != 0 || closes != 0 || cancels != 0 {
		t.Errorf("CascadePicker loading 点确定不应提交/关闭：open=%v top=%d picks=%d closes=%d cancels=%d",
			open.Peek(), top.Peek(), picks, closes, cancels)
	}
	if err := tt.Click(loc().Cancel); err != nil {
		t.Fatalf("CascadePicker loading 取消失败：%v", err)
	}
	tt.Frame()
	if open.Peek() || top.Peek() != 0 || cancels != 1 || closes != 1 || picks != 0 {
		t.Errorf("CascadePicker loading 取消后 open=%v top=%d cancels=%d closes=%d picks=%d，want false/0/1/1/0",
			open.Peek(), top.Peek(), cancels, closes, picks)
	}
}

// TestCascadePickerViewLoadingState：CascadePickerViewWith 用同一个
// CascadeLoading(true)，240 高 SpinLoading 居中替换级联滚轮；selected 不变。
func TestCascadePickerViewLoadingState(t *testing.T) {
	top := ui.NewSignal(0)
	calls := 0
	tt := ui.NewTester(func() {
		CascadePickerViewWith(top, pickerFamilyLoadingData(),
			CascadeLoading(true), CascadeOnChange(func([]string) { calls++ }))
	}, 390, 260)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	for _, item := range []string{"浙A", "苏B", "杭A", "宁A", "南B"} {
		if tt.HasText(item) {
			t.Errorf("CascadePickerView loading=true 时不应渲染滚轮项 %q", item)
		}
	}
	checkPickerLoadingSpinner(t, tt, 390, 120)
	if top.Peek() != 0 || calls != 0 {
		t.Errorf("CascadePickerView loading 不应改 selected/onChange：top=%d calls=%d", top.Peek(), calls)
	}
}

// TestCascadePickerViewLoadingFalseKeepsWheels：CascadeLoading(false) 原路径
// 正常，级联滚轮项在文本树/可访问树中可见，且没有 SpinLoading。
func TestCascadePickerViewLoadingFalseKeepsWheels(t *testing.T) {
	top := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		CascadePickerViewWith(top, pickerFamilyLoadingData(), CascadeLoading(false))
	}, 390, 260)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.HasText("浙A") || !tt.HasText("苏B") {
		t.Errorf("CascadeLoading(false) 应保留级联滚轮：%q", tt.Texts())
	}
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleProgress {
			t.Error("CascadeLoading(false) 不应出现 SpinLoading")
		}
	}
}

// TestCascadeViewLoadingSkeleton：antd-mobile CascaderView loading 的形态不是
// SpinLoading，而是 Tabs 内容区的 4 行动画 Skeleton（宽 80/80/90/60%，
// 高18）；Tabs 保留。CascadeLoading(false) 继续渲染列表项。
func TestCascadeViewLoadingSkeleton(t *testing.T) {
	data := []CascaderOptionData{{Label: "选项甲"}, {Label: "选项乙"}}
	sel := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		CascaderViewWith(sel, data, CascadeLoading(true))
	}, 390, 400)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if tt.HasText("选项乙") {
		t.Errorf("CascaderView loading 时不应渲染 CheckList 选项乙：%q", tt.Texts())
	}
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleProgress {
			t.Error("CascaderView loading 用 Skeleton，不应显示 SpinLoading")
		}
	}
	before := append([]byte(nil), tt.Image().Pix...)
	tt.Advance(200 * time.Millisecond)
	if bytes.Equal(before, tt.Image().Pix) {
		t.Error("CascaderView loading 的 Skeleton 扫光应改变像素")
	}
	tt.Close()

	tt2 := ui.NewTester(func() {
		CascaderViewWith(ui.NewSignal(0), data, CascadeLoading(false))
	}, 390, 400)
	defer tt2.Close()
	tt2.SetLocale("zh-Hans")
	tt2.Frame()
	if !tt2.HasText("选项乙") {
		t.Errorf("CascadeLoading(false) 应保留列表选项乙：%q", tt2.Texts())
	}
}

// TestCascaderLoadingSkeleton：Cascader 把 CascadeLoading 传给内部
// CascaderView；弹层标题/取消/确定仍存在，标题下显示 Skeleton 而非列表项。
// 与滚轮 Picker 不同，下游 antd 的 Cascader 头部确定在 loading 时未禁用；
// 本库保持该上游语义，不额外添加禁用。
func TestCascaderLoadingSkeleton(t *testing.T) {
	open := ui.NewSignal(true)
	data := []CascaderOptionData{{Label: "选项甲"}, {Label: "选项乙"}}
	tt := ui.NewTester(func() {
		Cascader(open, data, CascadeTitle("选择地区"), CascadeLoading(true))
	}, 390, 600)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.HasText("选择地区") {
		t.Error("Cascader loading 时应保留标题")
	}
	if tt.HasText("选项乙") {
		t.Errorf("Cascader loading 时不应渲染 CheckList 选项乙：%q", tt.Texts())
	}
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleProgress {
			t.Error("Cascader loading 用 Skeleton，不应显示 SpinLoading")
		}
	}
	if confirm, ok := tt.AccessByRole(ui.RoleButton, loc().ConfirmPicker); !ok || confirm.Disabled {
		t.Errorf("Cascader 上游没有在 loading 时禁用确定：ok=%v info=%+v", ok, confirm)
	}
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	before := append([]byte(nil), tt.Image().Pix...)
	tt.Advance(200 * time.Millisecond)
	if bytes.Equal(before, tt.Image().Pix) {
		t.Error("Cascader loading Skeleton 应在弹层入场停稳后仍扫光改变像素")
	}
}

// TestPickerLoadingContent：antd-mobile Picker / PickerView 的
// loadingContent in loading 容器内取代默认 SpinLoading；该内容仍被
// 原大小、居中的 placeholder 包围，头部/禁用确定行为保持不变。
func TestPickerLoadingContent(t *testing.T) {
	t.Run("PickerView", func(t *testing.T) {
		calls := 0
		tt := ui.NewTester(func() {
			PickerView(ui.NewSignal(0), []string{"甲", "乙"},
				PickerLoading(true),
				PickerLoadingContent(func() ui.Element {
					calls++
					return ui.Text("正在加载星辰")
				}))
		}, 390, 260)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		rect, ok := tt.Find("正在加载星辰")
		if !ok {
			t.Fatalf("PickerView loadingContent 未显示：%q", tt.Texts())
		}
		if math.Abs(float64(rect.X+rect.W/2-195)) > 2 || math.Abs(float64(rect.Y+rect.H/2-120)) > 2 {
			t.Errorf("loadingContent 应在 390×240 区域居中：%+v", rect)
		}
		if calls != 1 {
			t.Errorf("loadingContent 闭包调用=%d want 1（loading 时构建一次）", calls)
		}
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleProgress {
				t.Error("自定义 loadingContent 时不应再绘制默认 SpinLoading")
			}
		}
		if tt.HasText("甲") || tt.HasText("乙") {
			t.Errorf("loadingContent 时应隐藏滚轮选项：%q", tt.Texts())
		}
	})

	t.Run("Picker header and disabled confirm", func(t *testing.T) {
		tt := ui.NewTester(func() {
			Picker(ui.NewSignal(0), []string{"甲", "乙"}, PickerTitle("选择时段"),
				PickerLoading(true),
				PickerLoadingContent(func() ui.Element { return ui.Text("加载时段中") }))
		}, 390, 600)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if !tt.HasText("选择时段") || !tt.HasText("加载时段中") {
			t.Errorf("Picker loadingContent 应保留标题并显示自定义内容：%q", tt.Texts())
		}
		if confirm, ok := tt.AccessByRole(ui.RoleButton, loc().ConfirmPicker); !ok || !confirm.Disabled {
			t.Errorf("自定义 loadingContent 不应解除确定禁用：ok=%v disabled=%v", ok, confirm.Disabled)
		}
		if tt.HasText("甲") || tt.HasText("乙") {
			t.Errorf("Picker loadingContent 时应隐藏滚轮：%q", tt.Texts())
		}
	})
}

// TestDatePickerLoadingContent：DatePicker / DatePickerView 的
// loadingContent 同样取代 SpinLoading，月份滚轮隐藏且确定保持禁用。
func TestDatePickerLoadingContent(t *testing.T) {
	day := ui.NewSignal(time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC))
	t.Run("DatePicker", func(t *testing.T) {
		tt := ui.NewTester(func() {
			DatePicker(day, DatePickerTitle("选择日期"),
				DatePickerLoading(true),
				DatePickerLoadingContent(func() ui.Element { return ui.Text("正在加载日期") }))
		}, 390, 600)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if !tt.HasText("正在加载日期") || !tt.HasText("选择日期") {
			t.Errorf("DatePicker loadingContent/标题未显示：%q", tt.Texts())
		}
		if tt.HasText("12") {
			t.Errorf("DatePicker loadingContent 时应隐藏月份滚轮：%q", tt.Texts())
		}
		if confirm, ok := tt.AccessByRole(ui.RoleButton, loc().ConfirmPicker); !ok || !confirm.Disabled {
			t.Errorf("DatePicker loadingContent 应保留禁用确定：ok=%v disabled=%v", ok, confirm.Disabled)
		}
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleProgress {
				t.Error("自定义 DatePicker loadingContent 不应有默认 SpinLoading")
			}
		}
	})
	t.Run("DatePickerView", func(t *testing.T) {
		tt := ui.NewTester(func() {
			DatePickerView(day, DatePickerLoading(true),
				DatePickerLoadingContent(func() ui.Element { return ui.Text("日期准备中") }))
		}, 390, 260)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		rect, ok := tt.Find("日期准备中")
		if !ok {
			t.Fatalf("DatePickerView loadingContent 未显示：%q", tt.Texts())
		}
		if math.Abs(float64(rect.X+rect.W/2-195)) > 2 || math.Abs(float64(rect.Y+rect.H/2-120)) > 2 {
			t.Errorf("DatePickerView loadingContent 应在 390×240 区域内居中：%+v", rect)
		}
	})
}

// TestCascadeLoadingContent：CascadePicker / CascadePickerViewWith 的
// loadingContent 取代 SpinLoading，同时保留禁用确定与隐藏级联滚轮。
// CascaderViewWith 上游无 loadingContent，传入该选项应不调用闭包、仍走 Skeleton。
func TestCascadeLoadingContent(t *testing.T) {
	t.Run("CascadePicker", func(t *testing.T) {
		open := ui.NewSignal(true)
		top := ui.NewSignal(0)
		tt := ui.NewTester(func() {
			CascadePicker(open, top, pickerFamilyLoadingData(),
				CascadeTitle("选择地区"), CascadeLoading(true),
				CascadeLoadingContent(func() ui.Element { return ui.Text("行政区域加载中") }))
		}, 390, 600)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if !tt.HasText("行政区域加载中") || !tt.HasText("选择地区") {
			t.Errorf("CascadePicker loadingContent/标题未显示：%q", tt.Texts())
		}
		if tt.HasText("浙A") || tt.HasText("杭A") {
			t.Errorf("CascadePicker loadingContent 时应隐藏级联滚轮：%q", tt.Texts())
		}
		if confirm, ok := tt.AccessByRole(ui.RoleButton, loc().ConfirmPicker); !ok || !confirm.Disabled {
			t.Errorf("CascadePicker loadingContent 应保留禁用确定：ok=%v disabled=%v", ok, confirm.Disabled)
		}
	})
	t.Run("CascadePickerViewWith", func(t *testing.T) {
		tt := ui.NewTester(func() {
			CascadePickerViewWith(ui.NewSignal(0), pickerFamilyLoadingData(),
				CascadeLoading(true),
				CascadeLoadingContent(func() ui.Element { return ui.Text("级联加载中") }))
		}, 390, 260)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		rect, ok := tt.Find("级联加载中")
		if !ok {
			t.Fatalf("CascadePickerView loadingContent 未显示：%q", tt.Texts())
		}
		if math.Abs(float64(rect.X+rect.W/2-195)) > 2 || math.Abs(float64(rect.Y+rect.H/2-120)) > 2 {
			t.Errorf("CascadePickerView loadingContent 应在 390×240 区域内居中：%+v", rect)
		}
		if tt.HasText("浙A") || tt.HasText("杭A") {
			t.Errorf("CascadePickerView loadingContent 时应隐藏级联滚轮：%q", tt.Texts())
		}
	})
	t.Run("CascaderView ignores loadingContent", func(t *testing.T) {
		calls := 0
		tt := ui.NewTester(func() {
			CascaderViewWith(ui.NewSignal(0),
				[]CascaderOptionData{{Label: "选项甲"}, {Label: "选项乙"}},
				CascadeLoading(true),
				CascadeLoadingContent(func() ui.Element {
					calls++
					return ui.Text("不支持的自定义内容")
				}))
		}, 390, 400)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if calls != 0 || tt.HasText("不支持的自定义内容") {
			t.Errorf("CascaderView 上游无 loadingContent；闭包不应被调用：calls=%d texts=%q", calls, tt.Texts())
		}
		if tt.HasText("选项乙") {
			t.Errorf("CascaderView 的 loading 仍应显示 Skeleton 而不是选项：%q", tt.Texts())
		}
	})
}

// TestLoadingContentNotCalledWhenNotLoading：loadingContent 仅在 loading=true
// 时调用；loading=false 时闭包零调用且原滚轮/列表照常。
func TestLoadingContentNotCalledWhenNotLoading(t *testing.T) {
	calls := 0
	content := func() ui.Element {
		calls++
		return ui.Text("不应出现")
	}
	tt := ui.NewTester(func() {
		PickerView(ui.NewSignal(0), []string{"甲", "乙"},
			PickerLoading(false), PickerLoadingContent(content))
		DatePickerView(ui.NewSignal(time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)),
			DatePickerLoading(false), DatePickerLoadingContent(content))
		CascadePickerViewWith(ui.NewSignal(0), pickerFamilyLoadingData(),
			CascadeLoading(false), CascadeLoadingContent(content))
	}, 390, 900)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if calls != 0 || tt.HasText("不应出现") {
		t.Errorf("loading=false 时 loadingContent 不应被调用：calls=%d texts=%q", calls, tt.Texts())
	}
}
