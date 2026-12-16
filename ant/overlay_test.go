package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

func TestTooltipRendersAnchor(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		ant.Tooltip("删除后不可恢复", func() {
			ant.Button("删除", ant.Danger())
		})
	}
	tt := ui.NewTester(view, 360, 160)
	tt.Frame()
	if !tt.HasText("删除") {
		t.Error("Tooltip 锚点未渲染")
	}
}

func TestPopconfirmConfirmAndCancel(t *testing.T) {
	confirmed := 0
	view := func() {
		ant.Apply(ant.Light())
		ant.Popconfirm("确定删除这一项？", func() ui.Element {
			return ant.Button("删除")
		},
			ant.PopconfirmOnConfirm(func() { confirmed++ }),
			ant.PopconfirmTitle("删除确认"), ant.PopconfirmDanger())
	}
	tt := ui.NewTester(view, 480, 260)
	tt.Frame()
	if err := tt.Click("删除"); err != nil {
		t.Fatalf("点击触发器失败: %v", err)
	}
	tt.Frame()
	if !tt.HasText("确定删除这一项？") || !tt.HasText("删除确认") {
		t.Fatal("Popconfirm 气泡未弹出")
	}
	if err := tt.Click("确定"); err != nil {
		t.Fatalf("点击确定失败: %v", err)
	}
	tt.Frame()
	if confirmed != 1 {
		t.Errorf("onConfirm 触发 %d 次, want 1", confirmed)
	}

	// 再次打开并取消：不应触发回调。
	if err := tt.Click("删除"); err != nil {
		t.Fatalf("再次点击触发器失败: %v", err)
	}
	tt.Frame()
	if err := tt.Click("取消"); err != nil {
		t.Fatalf("点击取消失败: %v", err)
	}
	tt.Frame()
	if confirmed != 1 {
		t.Errorf("取消后 onConfirm 触发 %d 次, want 1", confirmed)
	}
}

func TestCollapseToggle(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		ant.Collapse([]ant.CollapseItem{
			{Header: "基础设置", Content: func() { ant.Paragraph("基础内容") }},
			{Header: "高级设置", Content: func() { ant.Paragraph("高级内容") }},
		}, ant.CollapseDefaultOpen([]string{"基础设置"}))
	}
	tt := ui.NewTester(view, 480, 320)
	tt.Frame()
	if !tt.HasText("基础内容") {
		t.Fatal("默认展开项的内容未渲染")
	}
	if tt.HasText("高级内容") {
		t.Error("未展开项的内容不应渲染")
	}
	if err := tt.Click("高级设置"); err != nil {
		t.Fatalf("点击高级设置失败: %v", err)
	}
	tt.Frame()
	if !tt.HasText("高级内容") {
		t.Error("点击后高级设置未展开")
	}
}

func TestCollapseAccordion(t *testing.T) {
	view := func() {
		ant.Apply(ant.Light())
		ant.Collapse([]ant.CollapseItem{
			{Header: "第一项", Content: func() { ant.Paragraph("内容一") }},
			{Header: "第二项", Content: func() { ant.Paragraph("内容二") }},
		}, ant.CollapseAccordion(), ant.CollapseDefaultOpen([]string{"第一项"}))
	}
	tt := ui.NewTester(view, 480, 320)
	tt.Frame()
	if !tt.HasText("内容一") {
		t.Fatal("第一项未默认展开")
	}
	if err := tt.Click("第二项"); err != nil {
		t.Fatalf("点击第二项失败: %v", err)
	}
	// 手风琴的关闭在展开帧之后生效，折叠动画需要多帧；推进到稳定。
	for i := 0; i < 40; i++ {
		tt.Frame()
		if !tt.FramePending() {
			break
		}
	}
	if !tt.HasText("内容二") {
		t.Error("第二项未展开")
	}
	if tt.HasText("内容一") {
		t.Error("手风琴模式下其余项应关闭")
	}
}

func TestFormItems(t *testing.T) {
	name := ""
	email := ""
	view := func() {
		ant.Apply(ant.Light())
		ant.Form(func() {
			ant.FormItem("用户名", func() { ant.TextInput(&name) },
				ant.FormItemRequired())
			ant.FormItem("邮箱", func() { ant.TextInput(&email) },
				ant.FormItemHelp("用于接收通知"),
				ant.FormItemErrorText("邮箱格式不正确"))
			ant.Fieldset("其他", func() {
				ant.FormItem("备注", func() { ant.TextInput(new(string)) })
			})
		})
	}
	tt := ui.NewTester(view, 560, 320)
	tt.Frame()
	for _, want := range []string{"用户名", "邮箱", "邮箱格式不正确", "其他", "备注"} {
		if !tt.HasText(want) {
			t.Errorf("表单元素 %q 未渲染", want)
		}
	}
	// antd：进入错误态后帮助文字让位给错误文案。
	if tt.HasText("用于接收通知") {
		t.Error("错误态不应再显示帮助文字")
	}
}

func TestOverlayFollowsThemeAndDensity(t *testing.T) {
	for _, tk := range []*ant.AntToken{
		ant.Light(),
		ant.Dark(),
		ant.Light(ant.WithDensity(ant.Compact)),
		ant.Dark(ant.WithDensity(ant.Compact), ant.WithPrimary(s.Hex("#7c3aed"))),
	} {
		token := tk
		view := func() {
			ant.Apply(token)
			col := ui.Column().Style(s.Gap(8))
			col.Children(func() {
				ant.Tooltip("提示", func() { ant.Button("悬停") })
				ant.Popconfirm("确定？", func() ui.Element {
					return ant.Button("删除")
				}, ant.PopconfirmDanger())
				ant.Collapse([]ant.CollapseItem{
					{Header: "分组", Content: func() { ant.Paragraph("内容") }},
				}, ant.CollapseDefaultOpen([]string{"分组"}))
				ant.Form(func() {
					ant.FormItem("字段", func() { ant.TextInput(new(string)) })
				})
			})
		}
		tt := ui.NewTester(view, 480, 420)
		tt.Frame()
		if tt.FramePending() {
			t.Errorf("密度 %v 下浮层/表控件持续请求帧", token.Density)
		}
	}
}

func TestTooltipShowsOnHover(t *testing.T) {
	view := func() {
		c := ui.Current()
		ant.Apply(ant.Light())
		t := c.Theme()
		// TODO(mygo 1.0): .Padding(t.Space(16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Padding(t.Space(16))).Children(func() {
			ant.Tooltip("提示内容", func() {
				ant.Button("悬停我")
			})
		})
	}
	tt := ui.NewTester(view, 360, 200)
	tt.Frame()
	r, ok := tt.Find("悬停我")
	if !ok {
		t.Fatal("找不到锚点")
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Advance(2 * time.Second)
	tt.Frame()
	if !tt.HasText("提示内容") {
		t.Fatalf("悬停后未显示提示，texts=%v", tt.Texts())
	}
}
