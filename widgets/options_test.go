package ant_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/icon"
	"github.com/lishuangquan1987/mygo-antdesign/theme"
	ant "github.com/lishuangquan1987/mygo-antdesign/widgets"
)

// TestOptionsSmoke 逐个启用「只设置配置字段」的 Option。
//
// 这些选项本身没有逻辑，只把值写进 config；漏测时最容易出现的错误是
// 「字段拼错 / 选项没被控件读取」——两者都不会编译失败，只有渲染才知道。
// 每个用例独立渲染一帧，失败时能直接定位到是哪个控件。
func TestOptionsSmoke(t *testing.T) {
	cases := []struct {
		name string
		view func(*ui.Context)
	}{
		{"button-color-variant", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			ant.Button(c, "紫", ant.Color(ant.ColorPurple), ant.Variant(ant.VariantOutlined))
			ant.Button(c, "块", ant.Block(true))
		}},
		{"tag-magenta", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			ant.Tag(c, "新品", ant.TagMagenta())
		}},
		{"card-variants", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			ant.Card(c, "卡片", func() { ui.Text(c, "内容") },
				ant.CardBordered(false), ant.CardHoverable(), ant.CardSmall())
		}},
		{"alert-options", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			ant.Alert(c, "提示条", ant.AlertBanner(), ant.AlertShowIcon(true), ant.AlertDescription("说明文字"))
		}},
		{"collapse-ghost", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			ant.Collapse(c, []ant.CollapseItem{{Key: "k", Header: "分组", Content: func() {
				ui.Text(c, "内容")
			}}}, ant.CollapseGhost())
		}},
		{"empty-skeleton", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			ant.Empty(c, ant.EmptyImage(func(c *ui.Context) { ui.Text(c, "插图") }))
			ant.Skeleton(c, ant.SkeletonRows(3), ant.SkeletonTitle(false))
		}},
		{"form-layouts", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			name := ""
			ant.Form(c, func() {
				ant.FormItem(c, "名称", func() { ant.Input(c, &name) })
			}, ant.FormLayoutInline())
			ant.Form(c, func() {
				ant.FormItem(c, "名称", func() { ant.Input(c, &name) })
			}, ant.FormLayoutHorizontal(80))
		}},
		{"input-options", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			v := "只读值"
			ant.Input(c, &v, ant.InputReadOnly(true), ant.MaxLengthText(12),
				ant.InputPrefix(func(c *ui.Context) { ui.Text(c, "¥") }),
				ant.InputSuffix(func(c *ui.Context) { ui.Text(c, "元") }))
			ant.SearchInput(c, &v, ant.InputAllowClear())
		}},
		{"space-flex", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			ant.Space(c, ant.GapUnits(3), ant.SpaceAlign(ui.Center)).Children(func() {
				ui.Text(c, "甲")
				ui.Text(c, "乙")
			})
			ant.Flex(c, ant.FlexGrow(1)).Children(func() { ui.Text(c, "伸缩") })
		}},
		{"list-selection", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			var st ui.ListState
			ant.List(c, &st, 3, func(i int) { ui.Textf(c, "行 %d", i) },
				ant.ListSelection(new(ui.Selection[int])))
		}},
		{"control-options", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			sel := ""
			ant.Select(c, &sel, []string{"甲", "乙"},
				ant.ControlSize(ant.Large), ant.ControlAllowClear(),
				ant.ControlInvalid(true), ant.ControlLabel("选择项"))
			v := 1.0
			ant.StepSlider(c, &v, ant.NumberRange(0, 10), ant.NumberStep(2))
		}},
		{"progress-text", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			ant.ProgressLine(c, 40, ant.ProgressShowText())
			ant.ProgressLine(c, 60, ant.ProgressHideText())
		}},
		{"tour-texts", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			open, cur := true, 0
			ant.Tour(c, &open, []ant.TourStep{{Title: "第一步", Description: "说明"}}, &cur,
				ant.TourOkText("知道了"), ant.TourSkipText("不用了"))
		}},
		{"float-anchor", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			ant.FloatButton(c, "帮助", func() {}, ant.FloatButtonOffset(4, 4))
			active := 0
			ant.Anchor(c, []ant.AnchorItem{{ID: "a", Label: "第一节"}}, &active, func(string) {},
				ant.AnchorWidth(20))
		}},
		{"split-aliases", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			size := float32(50)
			ant.Split(c, &size, func() { ui.Text(c, "左") }, func() { ui.Text(c, "右") })
			ant.SplitterVertical(c, &size, func() { ui.Text(c, "上") }, func() { ui.Text(c, "下") })
		}},
		{"mygo-aliases", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			s := ""
			ant.Autocomplete(c, &s, []string{"北京"})
			if svg, err := ui.ParseSVG([]byte(icon.Close)); err == nil {
				ant.Icon(c, svg)
			}
			var state ui.CheckState
			ant.CheckboxState(c, &state, "全选")
			col := ui.Hex("#1677ff")
			ant.ColorWell(c, &col)
			ant.Scroll(c).Children(func() { ui.Text(c, "可滚动") })
			ant.Message(c, "已保存", ant.MessageType("success"), ant.MessageDuration(0))
			ant.MessageTypeTyped(c, "error", "失败")
			ant.Notify(c, "标题", "描述", ant.NotifyType("info"), ant.NotifyDuration(0),
				ant.NotifyAction("查看", func() {}))
		}},
		{"modal-texts", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			open := true
			ant.Modal(c, &open, "标题", func() { ui.Text(c, "正文") },
				ant.OkText("好的"), ant.CancelText("算了"), ant.HideCancel())
		}},
		{"drawer-closable", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			open := true
			ant.Drawer(c, &open, "抽屉", func() { ui.Text(c, "内容") }, ant.DrawerClosable(false))
		}},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(tc.view, 720, 480)
			tt.Frame()
			if tt.Image() == nil {
				t.Fatal("无渲染帧")
			}
		})
	}
}
