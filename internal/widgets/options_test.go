package widgets_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/internal/icon"
	"github.com/lishuangquan1987/mygo-antdesign/internal/theme"
	"github.com/lishuangquan1987/mygo-antdesign/internal/widgets"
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
			widgets.Button(c, "紫", widgets.Color(widgets.ColorPurple), widgets.Variant(widgets.VariantOutlined))
			widgets.Button(c, "块", widgets.Block(true))
		}},
		{"tag-magenta", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			widgets.Tag(c, "新品", widgets.TagMagenta())
		}},
		{"card-variants", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			widgets.Card(c, "卡片", func() { ui.Text(c, "内容") },
				widgets.CardBordered(false), widgets.CardHoverable(), widgets.CardSmall())
		}},
		{"alert-options", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			widgets.Alert(c, "提示条", widgets.AlertBanner(), widgets.AlertShowIcon(true), widgets.AlertDescription("说明文字"))
		}},
		{"collapse-ghost", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			widgets.Collapse(c, []widgets.CollapseItem{{Key: "k", Header: "分组", Content: func() {
				ui.Text(c, "内容")
			}}}, widgets.CollapseGhost())
		}},
		{"empty-skeleton", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			widgets.Empty(c, widgets.EmptyImage(func(c *ui.Context) { ui.Text(c, "插图") }))
			widgets.Skeleton(c, widgets.SkeletonRows(3), widgets.SkeletonTitle(false))
		}},
		{"form-layouts", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			name := ""
			widgets.Form(c, func() {
				widgets.FormItem(c, "名称", func() { widgets.Input(c, &name) })
			}, widgets.FormLayoutInline())
			widgets.Form(c, func() {
				widgets.FormItem(c, "名称", func() { widgets.Input(c, &name) })
			}, widgets.FormLayoutHorizontal(80))
		}},
		{"input-options", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			v := "只读值"
			widgets.Input(c, &v, widgets.InputReadOnly(true), widgets.MaxLengthText(12),
				widgets.InputPrefix(func(c *ui.Context) { ui.Text(c, "¥") }),
				widgets.InputSuffix(func(c *ui.Context) { ui.Text(c, "元") }))
			widgets.SearchInput(c, &v, widgets.InputAllowClear())
		}},
		{"space-flex", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			widgets.Space(c, widgets.GapUnits(3), widgets.SpaceAlign(ui.Center)).Children(func() {
				ui.Text(c, "甲")
				ui.Text(c, "乙")
			})
			widgets.Flex(c, widgets.FlexGrow(1)).Children(func() { ui.Text(c, "伸缩") })
		}},
		{"list-selection", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			var st ui.ListState
			widgets.List(c, &st, 3, func(i int) { ui.Textf(c, "行 %d", i) },
				widgets.ListSelection(new(ui.Selection[int])))
		}},
		{"control-options", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			sel := ""
			widgets.Select(c, &sel, []string{"甲", "乙"},
				widgets.ControlSize(widgets.Large), widgets.ControlAllowClear(),
				widgets.ControlInvalid(true), widgets.ControlLabel("选择项"))
			v := 1.0
			widgets.StepSlider(c, &v, widgets.NumberRange(0, 10), widgets.NumberStep(2))
		}},
		{"progress-text", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			widgets.ProgressLine(c, 40, widgets.ProgressShowText())
			widgets.ProgressLine(c, 60, widgets.ProgressHideText())
		}},
		{"tour-texts", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			open, cur := true, 0
			widgets.Tour(c, &open, []widgets.TourStep{{Title: "第一步", Description: "说明"}}, &cur,
				widgets.TourOkText("知道了"), widgets.TourSkipText("不用了"))
		}},
		{"float-anchor", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			widgets.FloatButton(c, "帮助", func() {}, widgets.FloatButtonOffset(4, 4))
			active := 0
			widgets.Anchor(c, []widgets.AnchorItem{{ID: "a", Label: "第一节"}}, &active, func(string) {},
				widgets.AnchorWidth(20))
		}},
		{"split-aliases", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			size := float32(50)
			widgets.Split(c, &size, func() { ui.Text(c, "左") }, func() { ui.Text(c, "右") })
			widgets.SplitterVertical(c, &size, func() { ui.Text(c, "上") }, func() { ui.Text(c, "下") })
		}},
		{"mygo-aliases", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			s := ""
			widgets.Autocomplete(c, &s, []string{"北京"})
			if svg, err := ui.ParseSVG([]byte(icon.Close)); err == nil {
				widgets.Icon(c, svg)
			}
			var state ui.CheckState
			widgets.CheckboxState(c, &state, "全选")
			col := ui.Hex("#1677ff")
			widgets.ColorWell(c, &col)
			widgets.Scroll(c).Children(func() { ui.Text(c, "可滚动") })
			widgets.Message(c, "已保存", widgets.MessageType("success"), widgets.MessageDuration(0))
			widgets.MessageTypeTyped(c, "error", "失败")
			widgets.Notify(c, "标题", "描述", widgets.NotifyType("info"), widgets.NotifyDuration(0),
				widgets.NotifyAction("查看", func() {}))
		}},
		{"modal-texts", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			open := true
			widgets.Modal(c, &open, "标题", func() { ui.Text(c, "正文") },
				widgets.OkText("好的"), widgets.CancelText("算了"), widgets.HideCancel())
		}},
		{"drawer-closable", func(c *ui.Context) {
			theme.Apply(c, theme.Light())
			open := true
			widgets.Drawer(c, &open, "抽屉", func() { ui.Text(c, "内容") }, widgets.DrawerClosable(false))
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
