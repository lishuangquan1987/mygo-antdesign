package ant_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

func TestInputRendersAndTypes(t *testing.T) {
	// 渲染不 panic（占位文本是否可见由截图基线覆盖，HasText 不统计
	// 原语内部占位文本）。
	v := ""
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.TextInput(c, &v, ant.PlaceholderText("请输入姓名"))
	}
	tt := ui.NewTester(view, 320, 120)
	tt.Frame()
	if tt.FramePending() {
		t.Error("输入框持续请求帧")
	}
}

func TestInputOnChangedAndOnSubmit(t *testing.T) {
	changed, submitted := 0, 0
	v := ""
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.TextInput(c, &v,
			ant.PlaceholderText("姓名"),
			ant.OnChanged(func() { changed++ }),
			ant.OnSubmit(func() { submitted++ }))
	}
	tt := ui.NewTester(view, 320, 120)
	tt.Frame()
	// 点击输入框区域聚焦，再键入。
	tt.ClickAt(160, 16)
	tt.Type("go")
	tt.Frame()
	if changed == 0 {
		t.Error("OnChanged 未触发")
	}
	if submitted != 0 {
		t.Errorf("未按 Enter 时 OnSubmit 不应触发")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if submitted != 1 {
		t.Errorf("OnSubmit 触发 %d 次, want 1", submitted)
	}
}

func TestInputDisabled(t *testing.T) {
	changed := 0
	v := ""
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.TextInput(c, &v, ant.InputDisabled(true),
			ant.OnChanged(func() { changed++ }))
	}
	tt := ui.NewTester(view, 320, 120)
	tt.Frame()
	tt.ClickAt(160, 16)
	tt.Type("x")
	tt.Frame()
	if changed != 0 {
		t.Error("禁用输入框不应触发 OnChanged")
	}
}

func TestTextAreaAndSearchAndNumber(t *testing.T) {
	bio, query := "", ""
	num := 8080.0
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.TextArea(c, &bio, ant.Rows(3), ant.PlaceholderText("介绍一下自己"))
		ant.SearchInput(c, &query, ant.PlaceholderText("搜索…"))
		ant.NumberInput(c, &num, ant.InputNumberRange(1, 65535))
	}
	tt := ui.NewTester(view, 360, 280)
	tt.Frame()
	if tt.FramePending() {
		t.Error("录入控件持续请求帧")
	}
	// 数字输入修改值应回调 OnChanged。
	changed := 0
	view2 := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.NumberInput(c, &num,
			ant.InputLabel("端口"), ant.OnChanged(func() { changed++ }))
	}
	tt2 := ui.NewTester(view2, 240, 100)
	tt2.Frame()
	r, ok := tt2.Find("端口")
	if !ok && r.W == 0 {
		t.Fatal("未找到数字输入")
	}
	tt2.ClickAt(r.X+20, r.Y+r.H/2)
	tt2.Key(ui.Cmd, ui.KeyA)
	tt2.Type("42")
	tt2.Frame()
	if changed == 0 {
		t.Error("NumberInput 修改值未触发 OnChanged")
	}
}

func TestInputFollowsThemeAndDensity(t *testing.T) {
	// 4 种主题组合渲染不 panic、不持续请求帧；视觉由截图基线覆盖。
	for _, tk := range []*ant.AntToken{
		ant.Light(),
		ant.Dark(),
		ant.Light(ant.WithDensity(ant.Compact)),
		ant.Dark(ant.WithDensity(ant.Compact), ant.WithPrimary(ui.Hex("#7c3aed"))),
	} {
		token := tk
		v := ""
		n := 1.0
		view := func(c *ui.Context) {
			ant.Apply(c, token)
			ant.TextInput(c, &v, ant.PlaceholderText("标准"))
			ant.TextInput(c, &v, ant.InputSize(ant.Small), ant.PasswordInput())
			ant.TextArea(c, &v, ant.Rows(2))
			ant.SearchInput(c, &v)
			ant.NumberInput(c, &n)
		}
		tt := ui.NewTester(view, 360, 300)
		tt.Frame()
		if tt.FramePending() {
			t.Errorf("密度 %v 下录入控件持续请求帧", token.Density)
		}
	}
}
