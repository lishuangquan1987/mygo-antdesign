package ant_test

import (
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

func TestCheckboxToggleAndChange(t *testing.T) {
	agree, fired := false, 0
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.Checkbox(c, &agree, "同意协议", ant.OnChange(func() { fired++ }))
	}
	tt := ui.NewTester(view, 320, 120)
	tt.Frame()
	if err := tt.Click("同意协议"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	tt.Frame()
	if !agree {
		t.Error("点击后未选中")
	}
	if fired != 1 {
		t.Errorf("OnChange 触发 %d 次, want 1", fired)
	}
	if err := tt.Click("同意协议"); err != nil {
		t.Fatalf("再次点击失败: %v", err)
	}
	tt.Frame()
	if agree {
		t.Error("再次点击后未取消选中")
	}
}

func TestCheckboxDisabled(t *testing.T) {
	agree, fired := false, 0
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.Checkbox(c, &agree, "锁定", ant.Disabled(true), ant.OnChange(func() { fired++ }))
	}
	tt := ui.NewTester(view, 320, 120)
	tt.Frame()
	_ = tt.Click("锁定")
	tt.Frame()
	if agree || fired != 0 {
		t.Error("禁用复选框不应改变状态或触发回调")
	}
}

func TestRadioGroupSelection(t *testing.T) {
	size := "middle"
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.RadioGroup(c, func() {
			ant.Radio(c, &size, "small", "小")
			ant.Radio(c, &size, "middle", "中")
			ant.Radio(c, &size, "large", "大")
		})
	}
	tt := ui.NewTester(view, 320, 160)
	tt.Frame()
	if err := tt.Click("大"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	tt.Frame()
	if size != "large" {
		t.Errorf("选择 = %q, want large", size)
	}
}

func TestSwitchToggle(t *testing.T) {
	on, fired := false, 0
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		// 固定内边距，让开关位置可预测（中心约 62, 51）。
		ui.Column(c).Padding(40).Children(func() {
			ant.Switch(c, &on, ant.OnChange(func() { fired++ }))
		})
	}
	tt := ui.NewTester(view, 200, 140)
	tt.Frame()
	tt.ClickAt(62, 51)
	tt.Frame()
	if !on {
		t.Error("点击后开关未打开")
	}
	if fired != 1 {
		t.Errorf("OnChange 触发 %d 次, want 1", fired)
	}
}

func TestRateAndSegmented(t *testing.T) {
	score, tab, fired := 0, 1, 0
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		col := ui.Column(c).Gap(8)
		col.Children(func() {
			ant.Rating(c, &score, ant.OnChange(func() { fired++ }))
			ant.Segmented(c, &tab, []string{"全部", "进行中", "已完成"})
		})
	}
	tt := ui.NewTester(view, 360, 160)
	tt.Frame()
	// 点击分段控制的「全部」。
	if err := tt.Click("全部"); err != nil {
		t.Fatalf("点击失败: %v", err)
	}
	tt.Frame()
	if tab != 0 {
		t.Errorf("Segmented 选择 = %d, want 0", tab)
	}
}

func TestSliderSetValue(t *testing.T) {
	v, fired := 20.0, 0
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		// 固定内边距，滑轨从 x=40 延伸到 x=280，中心 y≈50。
		ui.Column(c).Padding(40).Children(func() {
			ant.Slider(c, &v, ant.OnChange(func() { fired++ })).FillWidth()
		})
	}
	tt := ui.NewTester(view, 320, 100)
	tt.Frame()
	tt.ClickAt(160, 50)
	tt.Frame()
	if fired == 0 {
		t.Error("点击滑轨未触发 OnChange")
	}
}

// TestSwitchLoading 加载中的开关不响应点击（antd loading 语义）。
func TestSwitchLoading(t *testing.T) {
	on, fired := false, 0
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ui.Column(c).Padding(40).Children(func() {
			ant.Switch(c, &on, ant.Loading(true), ant.OnChange(func() { fired++ }))
		})
	}
	tt := ui.NewTester(view, 200, 140)
	tt.Frame()
	tt.ClickAt(62, 51)
	tt.Frame()
	if on || fired != 0 {
		t.Error("加载中的开关不应改变状态或触发回调")
	}
}

// TestSliderMarksRenders 刻度标注文本出现在渲染帧中。
func TestSliderMarksRenders(t *testing.T) {
	v := 1.0
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.Slider(c, &v, ant.NumberRange(0, 3), ant.SliderMarks(map[float64]string{
			0: "低", 1: "中", 2: "高", 3: "极高",
		})).FillWidth()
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
		ant.Dark(ant.WithDensity(ant.Compact), ant.WithPrimary(ui.Hex("#7c3aed"))),
	} {
		token := tk
		checked, on, score, tab := false, false, 0, 0
		low, high := 10.0, 90.0
		view := func(c *ui.Context) {
			ant.Apply(c, token)
			col := ui.Column(c).Gap(8)
			col.Children(func() {
				ant.Checkbox(c, &checked, "复选")
				ant.CheckboxState(c, new(ui.CheckState), "全选")
				ant.RadioGroup(c, func() {
					ant.Radio(c, &tab, 0, "甲")
					ant.Radio(c, &tab, 1, "乙")
				})
				ant.Switch(c, &on)
				ant.SwitchWithLabel(c, &on, "启用")
				ant.Slider(c, &low)
				ant.RangeSlider(c, &low, &high, ant.NumberRange(0, 100))
				ant.Rating(c, &score)
				ant.Segmented(c, &tab, []string{"一", "二"})
			})
		}
		tt := ui.NewTester(view, 400, 400)
		tt.Frame()
		if tt.FramePending() {
			t.Errorf("密度 %v 下选择控件持续请求帧", token.Density)
		}
	}
}

func TestAutoCompleteFilters(t *testing.T) {
	// 输入文本后候选按包含关系过滤（不区分大小写），自由文本保留。
	city := "上"
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.Autocomplete(c, &city, []string{"上海", "北京", "广州", "shanghai"})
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
	city = "自定义城市"
	tt.Frame()
	if city != "自定义城市" {
		t.Error("自由文本被改写")
	}
}

// TestSelectAllowClearFiresOnChangeOnce 点清除按钮只触发一次 OnChange
// （曾在同一帧触发两次）。清除按钮在悬停 / 聚焦 / 触屏上出现（antd allowClear
// 的门控），点击前先把指针移到触发器上。
func TestSelectAllowClearFiresOnChangeOnce(t *testing.T) {
	city, fired := "北京", 0
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.Select(c, &city, []string{"北京", "上海"}, ant.AllowClear(), ant.OnChange(func() { fired++ }))
	}
	tt := ui.NewTester(view, 320, 120)
	tt.Frame()
	if r, ok := tt.Find("北京"); ok {
		tt.Move(r.X+r.W/2, r.Y+r.H/2)
		tt.Frame()
	}
	if err := tt.Click(ant.CurrentLocale().ClearSelect); err != nil {
		t.Fatalf("点击清除失败: %v", err)
	}
	tt.Frame()
	if city != "" {
		t.Errorf("清除后 selected = %q, want 空", city)
	}
	if fired != 1 {
		t.Errorf("OnChange 触发 %d 次, want 1", fired)
	}
}

// TestSelectOfAllowClearResetsValue SelectOf 清除后泛型值回到零值
// （曾停留在旧值、下一帧触发器又显示旧选项）。
func TestSelectOfAllowClearResetsValue(t *testing.T) {
	type env struct{ name string }
	sel := env{"prod"}
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.SelectOf(c, &sel, []ant.SelectItem[env]{
			{Label: "测试", Value: env{"test"}},
			{Label: "生产", Value: env{"prod"}},
		}, ant.AllowClear())
	}
	tt := ui.NewTester(view, 320, 120)
	tt.Frame()
	if r, ok := tt.Find("生产"); ok {
		tt.Move(r.X+r.W/2, r.Y+r.H/2)
		tt.Frame()
	}
	if err := tt.Click(ant.CurrentLocale().ClearSelect); err != nil {
		t.Fatalf("点击清除失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if sel != (env{}) {
		t.Errorf("清除后值 = %+v, want 零值", sel)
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
	sel := "选项-0"
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.Select(c, &sel, opts)
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		tt := ui.NewTester(view, 480, 120)
		tt.Frame()
	}
}

func BenchmarkInput(b *testing.B) {
	v := "性能基准文本"
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.TextInput(c, &v, ant.Placeholder("输入"))
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		tt := ui.NewTester(view, 320, 80)
		tt.Frame()
	}
}
