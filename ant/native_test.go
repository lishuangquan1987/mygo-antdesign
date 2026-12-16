package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func TestNativeWrappersRender(t *testing.T) {
	date := ui.NewSignal(time.Date(2026, 11, 27, 0, 0, 0, 0, time.Local))
	tokens := ui.NewSignalFunc([]string{"Go"}, nil)
	amount := ui.NewSignal("12.30")
	name := ui.NewSignal("旧名字")
	open := ui.NewSignal(true)
	general := ui.NewSignal(false)
	view := func() {
		ant.Apply(ant.Light())
		col := ui.Column().Style(s.Gap(8), s.Width(s.Fill))
		col.Children(func() {
			ant.Link("查看文档", "https://example.com")
			ant.DecimalInput(amount, ant.DecimalBounds("0", "1000000", "0.01"))
			ant.Calendar(date)
			ant.TokenField(tokens, []string{"Go", "GUI"})
			ant.EditableText(name)
			ant.Meter(72, ant.MeterLevels(&ui.MeterLevels{Warning: 60, Critical: 85}))
			ant.Collapsible("折叠项", func() {
				ant.Paragraph("折叠内容")
			}, ant.CollapsibleOpen(open))
			ant.Accordion(func() {
				ant.AccordionItem("常规", func() {
					ant.Paragraph("常规内容")
				}, ant.CollapsibleOpen(general))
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
	if tt.FrameRequested() {
		t.Error("原生包装控件持续请求帧")
	}
}

// TestLinkOnClick Link 收 ControlOption，OnClick 须在跳转前生效（曾被静默忽略）。
func TestLinkOnClick(t *testing.T) {
	fired := 0
	view := func() {
		ant.Apply(ant.Light())
		ant.Link("查看文档", "https://example.com", ant.OnClick(func() { fired++ }))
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
// 的 OnChange 由原生控件在用户改动时触发（v2 经 el.OnChange 接线）——登记到
// 适用矩阵前先验证。
func TestNativeWrapperOnChange(t *testing.T) {
	type probe struct {
		name  string
		build func(fired *int) ui.Element
		typed string
	}
	amount := ui.NewSignal("1.00")
	tokens := ui.NewSignalFunc([]string{}, nil)
	name := ui.NewSignal("")
	probes := []probe{
		{"DecimalInput", func(f *int) ui.Element {
			return ant.DecimalInput(amount, ant.OnChange(func() { *f++ }))
		}, "5"},
		{"TokenField", func(f *int) ui.Element {
			return ant.TokenField(tokens, nil, ant.OnChange(func() { *f++ }))
		}, "go"},
		{"EditableText", func(f *int) ui.Element {
			return ant.EditableText(name, ant.OnChange(func() { *f++ }))
		}, "x"},
	}
	for _, p := range probes {
		t.Run(p.name, func(t *testing.T) {
			fired := 0
			view := func() {
				ant.Apply(ant.Light())
				ui.Column().Children(func() { p.build(&fired) })
			}
			tt := ui.NewTester(view, 320, 80)
			tt.Frame()
			tt.ClickAt(ui.Point{X: 40, Y: 16})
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
	open := ui.NewSignal(false)
	view := func() {
		ant.Apply(ant.Light())
		ant.Popover(func() {
			ant.Button("详情", ant.OnClick(func() { open.Set(true) }))
		}, open, func() {
			ant.Paragraph("气泡内容")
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
	view := func() {
		ant.Apply(ant.Light())
		ant.ContextMenu(func() {
			ant.Paragraph("右键这一行")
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
