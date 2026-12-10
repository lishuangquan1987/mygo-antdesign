package ant_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

func TestNativeWrappersRender(t *testing.T) {
	date := time.Date(2026, 11, 27, 0, 0, 0, 0, time.Local)
	tokens := []string{"Go"}
	amount := "12.30"
	name := "旧名字"
	open := true
	general := false
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		col := ui.Column(c).Gap(8).FillWidth()
		col.Children(func() {
			ant.Link(c, "查看文档", "https://example.com")
			ant.DecimalInput(c, &amount, ant.DecimalBounds("0", "1000000", "0.01"))
			ant.Calendar(c, &date)
			ant.TokenField(c, &tokens, []string{"Go", "GUI"})
			ant.EditableText(c, &name)
			ant.Meter(c, 72, ant.MeterLevels(&ui.MeterLevels{Warning: 60, Critical: 85}))
			ant.Collapsible(c, "折叠项", func() {
				ant.Paragraph(c, "折叠内容")
			}, ant.CollapsibleOpen(&open))
			ant.Accordion(c, func() {
				ant.AccordionItem(c, "常规", func() {
					ant.Paragraph(c, "常规内容")
				}, ant.CollapsibleOpen(&general))
			})
		})
	}
	tt := ui.NewTester(view, 640, 900)
	tt.Frame()
	for _, want := range []string{"查看文档", "折叠项", "折叠内容", "常规"} {
		if !tt.HasText(want) {
			t.Errorf("未渲染 %q", want)
		}
	}
	if tt.FramePending() {
		t.Error("原生包装控件持续请求帧")
	}
}

// TestLinkOnClick Link 收 ControlOption，OnClick 须在跳转前生效（曾被静默忽略）。
func TestLinkOnClick(t *testing.T) {
	fired := 0
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.Link(c, "查看文档", "https://example.com", ant.OnClick(func() { fired++ }))
	}
	tt := ui.NewTester(view, 320, 80)
	tt.Frame()
	if err := tt.Click("查看文档"); err != nil {
		t.Fatalf("点击链接失败: %v", err)
	}
	tt.Frame()
	if fired != 1 {
		t.Errorf("OnClick 触发 %d 次, want 1", fired)
	}
}

// TestNativeWrapperOnChange 原生薄包装（DecimalInput / TokenField / EditableText）
// 的 OnChange 经 applyControl 的 Changed() 边沿触发——登记到适用矩阵前先验证。
func TestNativeWrapperOnChange(t *testing.T) {
	type probe struct {
		name  string
		build func(c *ui.Context, fired *int) ui.Element
		typed string
	}
	amount, tokens, name := "1.00", []string{}, ""
	probes := []probe{
		{"DecimalInput", func(c *ui.Context, f *int) ui.Element {
			return ant.DecimalInput(c, &amount, ant.OnChange(func() { *f++ }))
		}, "5"},
		{"TokenField", func(c *ui.Context, f *int) ui.Element {
			return ant.TokenField(c, &tokens, nil, ant.OnChange(func() { *f++ }))
		}, "go"},
		{"EditableText", func(c *ui.Context, f *int) ui.Element {
			return ant.EditableText(c, &name, ant.OnChange(func() { *f++ }))
		}, "x"},
	}
	for _, p := range probes {
		t.Run(p.name, func(t *testing.T) {
			fired := 0
			view := func(c *ui.Context) {
				ant.Apply(c, ant.Light())
				ui.Column(c).Children(func() { p.build(c, &fired) })
			}
			tt := ui.NewTester(view, 320, 80)
			tt.Frame()
			tt.ClickAt(40, 16)
			if p.name == "EditableText" {
				// 原生 ui.EditableText：聚焦后按 Enter 才进入编辑。
				tt.Key(0, ui.KeyEnter)
			}
			tt.Type(p.typed)
			// TokenField / EditableText 的值在按 Enter 时提交。
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if fired == 0 {
				t.Errorf("%s: 键入后 OnChange 未触发", p.name)
			}
		})
	}
}

func TestPopoverOpens(t *testing.T) {
	open := false
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.Popover(c, func() {
			ant.Button(c, "详情", ant.OnClick(func() { open = true }))
		}, &open, func() {
			ant.Paragraph(c, "气泡内容")
		})
	}
	tt := ui.NewTester(view, 420, 300)
	tt.Frame()
	if err := tt.Click("详情"); err != nil {
		t.Fatalf("点击触发器失败: %v", err)
	}
	tt.Frame()
	if !tt.HasText("气泡内容") {
		t.Error("Popover 内容未显示")
	}
}

func TestContextMenuChooses(t *testing.T) {
	chosen := ""
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.ContextMenu(c, func() {
			ant.Paragraph(c, "右键这一行")
		}, []ant.ContextMenuItem{
			{ID: "rename", Label: "重命名"},
			{ID: "delete", Label: "删除", Danger: true},
		}, ant.ContextMenuOnSelect(func(id string) { chosen = id }))
	}
	tt := ui.NewTester(view, 480, 320)
	tt.Frame()
	if err := tt.RightClick("右键这一行"); err != nil {
		t.Fatalf("右键失败: %v", err)
	}
	tt.Frame()
	if !tt.HasText("重命名") {
		t.Fatal("右键菜单未弹出")
	}
	if err := tt.Click("删除"); err != nil {
		t.Fatalf("点击菜单项失败: %v", err)
	}
	tt.Frame()
	if chosen != "delete" {
		t.Errorf("选择 = %q, want delete", chosen)
	}
}
