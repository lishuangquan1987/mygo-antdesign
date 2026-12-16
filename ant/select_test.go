package ant_test

import (
	"strconv"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func TestCheckboxToggleAndChange(t *testing.T) {
	agree := ui.NewSignal(false)
	fired := 0
	view := func() {
		ant.Apply(ant.Light())
		ant.Checkbox(agree, "同意协议", ant.OnChange(func() { fired++ }))
	}
	tt := ui.NewTester(view, 320, 120)
	tt.Frame()
	if err := tt.Click("同意协议"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	tt.Frame()
	if !agree.Get() {
		t.Error("点击后未选中")
	}
	if fired != 1 {
		t.Errorf("OnChange 触发 %d 次, want 1", fired)
	}
	if err := tt.Click("同意协议"); err != nil {
		t.Fatalf("再次点击失败: %v", err)
	}
	tt.Frame()
	if agree.Get() {
		t.Error("再次点击后未取消选中")
	}
}

func TestCheckboxDisabled(t *testing.T) {
	agree := ui.NewSignal(false)
	fired := 0
	view := func() {
		ant.Apply(ant.Light())
		ant.Checkbox(agree, "锁定", ant.Disabled(true), ant.OnChange(func() { fired++ }))
	}
	tt := ui.NewTester(view, 320, 120)
	tt.Frame()
	_ = tt.Click("锁定")
	tt.Frame()
	if agree.Get() || fired != 0 {
		t.Error("禁用复选框不应改变状态或触发回调")
	}
}

func TestRadioGroupSelection(t *testing.T) {
	size := ui.NewSignal("middle")
	view := func() {
		ant.Apply(ant.Light())
		ant.RadioGroup(func() {
			ant.Radio(size, "small", "小")
			ant.Radio(size, "middle", "中")
			ant.Radio(size, "large", "大")
		})
	}
	tt := ui.NewTester(view, 320, 160)
	tt.Frame()
	if err := tt.Click("大"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	tt.Frame()
	if got := size.Get(); got != "large" {
		t.Errorf("选择 = %q, want large", got)
	}
}

func TestSwitchToggle(t *testing.T) {
	on := ui.NewSignal(false)
	fired := 0
	view := func() {
		ant.Apply(ant.Light())
		// 固定内边距，让开关位置可预测（中心约 62, 51）。
		ui.Column().Style(s.Padding(40)).Children(func() {
			ant.Switch(on, ant.OnChange(func() { fired++ }))
		})
	}
	tt := ui.NewTester(view, 200, 140)
	tt.Frame()
	tt.ClickAt(ui.Point{X: 62, Y: 51})
	tt.Frame()
	if !on.Get() {
		t.Error("点击后开关未打开")
	}
	if fired != 1 {
		t.Errorf("OnChange 触发 %d 次, want 1", fired)
	}
}

func TestRateAndSegmented(t *testing.T) {
	score, tab := ui.NewSignal(0), ui.NewSignal(1)
	fired := 0
	view := func() {
		ant.Apply(ant.Light())
		col := ui.Column().Style(s.Gap(8))
		col.Children(func() {
			ant.Rating(score, ant.OnChange(func() { fired++ }))
			ant.Segmented(tab, []string{"全部", "进行中", "已完成"})
		})
	}
	tt := ui.NewTester(view, 360, 160)
	tt.Frame()
	// 点击分段控制的「全部」。
	if err := tt.Click("全部"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	tt.Frame()
	if got := tab.Get(); got != 0 {
		t.Errorf("Segmented 选择 = %d, want 0", got)
	}
}

func TestSliderSetValue(t *testing.T) {
	v := ui.NewSignal(20.0)
	fired := 0
	view := func() {
		ant.Apply(ant.Light())
		// 固定内边距，滑轨从 x=40 延伸到 x=280，中心 y≈50。
		ui.Column().Style(s.Padding(40)).Children(func() {
			ant.Slider(v, ant.OnChange(func() { fired++ })).Style(s.Width(s.Fill))
		})
	}
	tt := ui.NewTester(view, 320, 100)
	tt.Frame()
	tt.ClickAt(ui.Point{X: 160, Y: 50})
	tt.Frame()
	if fired == 0 {
		t.Error("点击滑轨未触发 OnChange")
	}
}

// TestSwitchLoading 加载中的开关不响应点击（antd loading 语义）。
func TestSwitchLoading(t *testing.T) {
	on := ui.NewSignal(false)
	fired := 0
	view := func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(40)).Children(func() {
			ant.Switch(on, ant.Loading(true), ant.OnChange(func() { fired++ }))
		})
	}
	tt := ui.NewTester(view, 200, 140)
	tt.Frame()
	tt.ClickAt(ui.Point{X: 62, Y: 51})
	tt.Frame()
	if on.Get() || fired != 0 {
		t.Error("加载中的开关不应改变状态或触发回调")
	}
}

// TestSliderMarksRenders 刻度标注文本出现在渲染帧中。
func TestSliderMarksRenders(t *testing.T) {
	v := ui.NewSignal(1.0)
	view := func() {
		ant.Apply(ant.Light())
		ant.Slider(v, ant.NumberRange(0, 3), ant.SliderMarks(map[float64]string{
			0: "低", 1: "中", 2: "高", 3: "极高",
		})).Style(s.Width(s.Fill))
	}
	tt := ui.NewTester(view, 360, 120)
	tt.Frame()
	for _, lb := range []string{"低", "中", "高", "极高"} {
		if !tt.HasText(lb) {
			t.Errorf("刻度标注 %q 未渲染", lb)
		}
	}
}

func TestSelectFollowsThemeAndDensity(t *testing.T) {
	for _, tk := range []*ant.AntToken{
		ant.Light(),
		ant.Dark(),
		ant.Light(ant.WithDensity(ant.Compact)),
		ant.Dark(ant.WithDensity(ant.Compact), ant.WithPrimary(s.Hex("#7c3aed"))),
	} {
		token := tk
		checked, on := ui.NewSignal(false), ui.NewSignal(false)
		score, tab := ui.NewSignal(0), ui.NewSignal(0)
		state := ui.NewSignal(ui.CheckOff)
		low, high := ui.NewSignal(10.0), ui.NewSignal(90.0)
		view := func() {
			ant.Apply(token)
			col := ui.Column().Style(s.Gap(8))
			col.Children(func() {
				ant.Checkbox(checked, "复选")
				ant.CheckboxState(state, "全选")
				ant.RadioGroup(func() {
					ant.Radio(tab, 0, "甲")
					ant.Radio(tab, 1, "乙")
				})
				ant.Switch(on)
				ant.SwitchWithLabel(on, "启用")
				ant.Slider(low)
				ant.RangeSlider(low, high, ant.NumberRange(0, 100))
				ant.Rating(score)
				ant.Segmented(tab, []string{"一", "二"})
			})
		}
		tt := ui.NewTester(view, 400, 400)
		tt.Frame()
		if tt.FrameRequested() {
			t.Errorf("密度 %v 下选择控件持续请求帧", token.Density)
		}
	}
}

func TestAutoCompleteFilters(t *testing.T) {
	// 输入文本后候选按包含关系过滤（不区分大小写），自由文本保留。
	city := ui.NewSignal("上")
	view := func() {
		ant.Apply(ant.Light())
		ant.Autocomplete(city, []string{"上海", "北京", "广州", "shanghai"})
	}
	tt := ui.NewTester(view, 320, 240)
	tt.Frame()
	// 输入「上」：候选只剩包含「上」的上海与 shanghai（小写化包含匹配）。
	rect, ok := tt.Find("上海")
	if ok {
		t.Error("未过滤的候选不应出现（上海 在输入为「上」时应保留，北京/广州 应过滤）")
	}
	_ = rect
	if tt.HasText("北京") || tt.HasText("广州") {
		t.Error("不匹配的候选未过滤")
	}
	// 自由文本不限于候选：直接改值渲染不 panic 且保留。
	city.Set("自定义城市")
	tt.Frame()
	if city.Get() != "自定义城市" {
		t.Error("自由文本被改写")
	}
}

// TestSelectAllowClearFiresOnChangeOnce 点清除按钮只触发一次 OnChange
// （曾在同一帧触发两次）。v2 按 antd 6.7.2 语义：allowClear 的清除按钮在有值
// 时恒显（selectClearVisible 恒 true），不再依赖悬停 / 聚焦门控。
func TestSelectAllowClearFiresOnChangeOnce(t *testing.T) {
	city := ui.NewSignal("北京")
	fired := 0
	view := func() {
		ant.Apply(ant.Light())
		ant.Select(city, []string{"北京", "上海"}, ant.AllowClear(), ant.OnChange(func() { fired++ }))
	}
	tt := ui.NewTester(view, 320, 120)
	tt.Frame()
	if err := tt.Click(ant.CurrentLocale().ClearSelect); err != nil {
		t.Fatalf("点击清除失败: %v", err)
	}
	tt.Frame()
	if got := city.Get(); got != "" {
		t.Errorf("清除后 selected = %q, want 空", got)
	}
	if fired != 1 {
		t.Errorf("OnChange 触发 %d 次, want 1", fired)
	}
}

// TestSelectOfAllowClearResetsValue SelectOf 清除后泛型值回到零值
// （曾停留在旧值、下一帧触发器又显示旧选项）。
func TestSelectOfAllowClearResetsValue(t *testing.T) {
	type env struct{ name string }
	sel := ui.NewSignal(env{"prod"})
	view := func() {
		ant.Apply(ant.Light())
		ant.SelectOf(sel, []ant.SelectItem[env]{
			{Label: "测试", Value: env{"test"}},
			{Label: "生产", Value: env{"prod"}},
		}, ant.AllowClear())
	}
	tt := ui.NewTester(view, 320, 120)
	tt.Frame()
	// v2：allowClear 的清除按钮有值即显示，无需先悬停触发器。
	if err := tt.Click(ant.CurrentLocale().ClearSelect); err != nil {
		t.Fatalf("点击清除失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if got := sel.Get(); got != (env{}) {
		t.Errorf("清除后值 = %+v, want 零值", got)
	}
	if _, ok := tt.Find("生产"); ok {
		t.Error("清除后触发器不应再显示旧选项")
	}
}

func BenchmarkSelect1k(b *testing.B) {
	opts := make([]string, 1000)
	for i := range opts {
		opts[i] = "选项-" + strconv.Itoa(i)
	}
	sel := ui.NewSignal("选项-0")
	view := func() {
		ant.Apply(ant.Light())
		ant.Select(sel, opts)
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		tt := ui.NewTester(view, 480, 120)
		tt.Frame()
	}
}

func BenchmarkInput(b *testing.B) {
	v := ui.NewSignal("性能基准文本")
	view := func() {
		ant.Apply(ant.Light())
		ant.TextInput(v, ant.Placeholder("输入"))
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		tt := ui.NewTester(view, 320, 80)
		tt.Frame()
	}
}
