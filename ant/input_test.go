package ant_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func TestInputRendersAndTypes(t *testing.T) {
	// 渲染不 panic（占位文本是否可见由截图基线覆盖，HasText 不统计
	// 原语内部占位文本）。
	v := ui.NewSignal("")
	view := func() {
		ant.Apply(ant.Light())
		ant.TextInput(v, ant.Placeholder("请输入姓名"))
	}
	tt := ui.NewTester(view, 320, 120)
	tt.Frame()
	if tt.FrameRequested() {
		t.Error("输入框持续请求帧")
	}
}

func TestInputOnChangedAndOnSubmit(t *testing.T) {
	changed, submitted := 0, 0
	v := ui.NewSignal("")
	view := func() {
		ant.Apply(ant.Light())
		ant.TextInput(v,
			ant.Placeholder("姓名"),
			ant.OnChange(func() { changed++ }),
			ant.OnSubmit(func() { submitted++ }))
	}
	tt := ui.NewTester(view, 320, 120)
	tt.Frame()
	// 点击输入框区域聚焦，再键入。
	tt.ClickAt(ui.Point{X: 160, Y: 16})
	tt.Type("go")
	tt.Frame()
	if changed == 0 {
		t.Error("OnChange 未触发")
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
	v := ui.NewSignal("")
	view := func() {
		ant.Apply(ant.Light())
		ant.TextInput(v, ant.Disabled(true),
			ant.OnChange(func() { changed++ }))
	}
	tt := ui.NewTester(view, 320, 120)
	tt.Frame()
	tt.ClickAt(ui.Point{X: 160, Y: 16})
	tt.Type("x")
	tt.Frame()
	if changed != 0 {
		t.Error("禁用输入框不应触发 OnChange")
	}
}

func TestTextAreaAndSearchAndNumber(t *testing.T) {
	bio, query := ui.NewSignal(""), ui.NewSignal("")
	num := ui.NewSignal(8080.0)
	view := func() {
		ant.Apply(ant.Light())
		ant.TextArea(bio, ant.TextAreaRows(3), ant.Placeholder("介绍一下自己"))
		ant.SearchInput(query, ant.Placeholder("搜索…"))
		ant.NumberInput(num, ant.NumberRange(1, 65535))
	}
	tt := ui.NewTester(view, 360, 280)
	tt.Frame()
	if tt.FrameRequested() {
		t.Error("录入控件持续请求帧")
	}
	// 数字输入修改值应回调 OnChange。
	changed := 0
	view2 := func() {
		ant.Apply(ant.Light())
		ant.NumberInput(num,
			ant.AriaLabel("端口"), ant.OnChange(func() { changed++ }))
	}
	tt2 := ui.NewTester(view2, 240, 100)
	tt2.Frame()
	r, ok := tt2.Find("端口")
	if !ok && r.W == 0 {
		t.Fatal("未找到数字输入")
	}
	tt2.ClickAt(ui.Point{X: r.X + 20, Y: r.Y + r.H/2})
	tt2.Key(ui.Cmd, ui.KeyA)
	tt2.Type("42")
	tt2.Frame()
	if changed == 0 {
		t.Error("NumberInput 修改值未触发 OnChange")
	}
}

func TestInputFollowsThemeAndDensity(t *testing.T) {
	// 4 种主题组合渲染不 panic、不持续请求帧；视觉由截图基线覆盖。
	for _, tk := range []*ant.AntToken{
		ant.Light(),
		ant.Dark(),
		ant.Light(ant.WithDensity(ant.Compact)),
		ant.Dark(ant.WithDensity(ant.Compact), ant.WithPrimary(s.Hex("#7c3aed"))),
	} {
		token := tk
		v := ui.NewSignal("")
		n := ui.NewSignal(1.0)
		view := func() {
			ant.Apply(token)
			ant.TextInput(v, ant.Placeholder("标准"))
			ant.PasswordInput(v, ant.Size(ant.Small))
			ant.TextArea(v, ant.TextAreaRows(2))
			ant.SearchInput(v)
			ant.NumberInput(n)
		}
		tt := ui.NewTester(view, 360, 300)
		tt.Frame()
		if tt.FrameRequested() {
			t.Errorf("密度 %v 下录入控件持续请求帧", token.Density)
		}
	}
}
