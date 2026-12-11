package ant_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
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
			ant.Apply(c, ant.Light())
			ant.Button(c, "紫", ant.ButtonColor(ant.ColorPurple), ant.ButtonVariant(ant.VariantOutlined))
			ant.Button(c, "块", ant.Block())
		}},
		{"tag-magenta", func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ant.Tag(c, "新品", ant.TagMagenta())
		}},
		{"card-variants", func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ant.Card(c, "卡片", func() { ui.Text(c, "内容") },
				ant.CardBordered(false), ant.CardHoverable(), ant.CardSize(ant.Small))
		}},
		{"alert-options", func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ant.Alert(c, "提示条", ant.AlertBanner(), ant.AlertShowIcon(true), ant.AlertDescription("说明文字"))
		}},
		{"collapse-ghost", func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ant.Collapse(c, []ant.CollapseItem{{Key: "k", Header: "分组", Content: func() {
				ui.Text(c, "内容")
			}}}, ant.CollapseGhost())
		}},
		{"empty-skeleton", func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ant.Empty(c, ant.EmptyImage(func() { ui.Text(c, "插图") }))
			ant.Skeleton(c, ant.SkeletonRows(3), ant.SkeletonTitle(false))
		}},
		{"form-layouts", func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			name := ""
			ant.Form(c, func() {
				ant.FormItem(c, "名称", func() { ant.TextInput(c, &name) })
			}, ant.FormLayout(ant.FormLayoutInline))
			ant.Form(c, func() {
				ant.FormItem(c, "名称", func() { ant.TextInput(c, &name) })
			}, ant.FormLayout(ant.FormLayoutHorizontal), ant.FormLabelWidth(80))
		}},
		{"input-options", func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			v := "只读值"
			ant.TextInput(c, &v, ant.InputReadOnly(), ant.InputMaxLength(12),
				ant.InputPrefix(func() { ui.Text(c, "¥") }),
				ant.InputSuffix(func() { ui.Text(c, "元") }))
			ant.SearchInput(c, &v, ant.AllowClear())
		}},
		{"space-flex", func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ant.Space(c, ant.SpaceGap(3), ant.SpaceAlign(ui.Center)).Children(func() {
				ui.Text(c, "甲")
				ui.Text(c, "乙")
			})
			ant.Flex(c, ant.FlexGrow(1)).Children(func() { ui.Text(c, "伸缩") })
		}},
		{"list-selection", func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			var st ui.ListState
			ant.List(c, &st, 3, func(i int) { ui.Textf(c, "行 %d", i) },
				ant.ListSelection(new(ui.Selection[int])))
		}},
		{"control-options", func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			sel := ""
			ant.Select(c, &sel, []string{"甲", "乙"},
				ant.Size(ant.Large), ant.AllowClear(),
				ant.Invalid(true), ant.AriaLabel("选择项"))
			v := 1.0
			ant.Slider(c, &v, ant.NumberRange(0, 10), ant.NumberStep(2))
		}},
		{"progress-text", func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			// 文本默认显示；ProgressShowText 已删除（默认即显示）。
			ant.Progress(c, 40)
			ant.Progress(c, 60, ant.ProgressShowText(false))
		}},
		{"tour-texts", func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			open, cur := true, 0
			ant.Tour(c, &open, []ant.TourStep{{Title: "第一步", Description: "说明"}},
				ant.TourCurrent(&cur), ant.TourFinishText("知道了"), ant.TourSkipText("不用了"))
		}},
		{"float-anchor", func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			ant.FloatButton(c, ant.FloatOnClick(func() {}), ant.FloatTooltip("帮助"), ant.FloatOffset(4, 4))
			active := "a"
			ant.Anchor(c, &active, []ant.AnchorItem{{ID: "a", Label: "第一节"}},
				ant.AnchorOnSelect(func(string) {}), ant.AnchorWidth(20))
		}},
		{"split-aliases", func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			size := float32(50)
			ant.Split(c, func() { ui.Text(c, "左") }, func() { ui.Text(c, "右") }, ant.SplitSizeDIP(&size))
			ant.SplitVertical(c, func() { ui.Text(c, "上") }, func() { ui.Text(c, "下") }, ant.SplitSizeDIP(&size))
		}},
		{"mygo-aliases", func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			s := ""
			ant.Autocomplete(c, &s, []string{"北京"})
			if svg, err := ui.ParseSVG([]byte(ant.Close)); err == nil {
				ant.SVGIcon(c, svg)
			}
			var state ui.CheckState
			ant.CheckboxState(c, &state, "全选")
			col := ui.Hex("#1677ff")
			ant.ColorPicker(c, &col)
			ant.Scroll(c).Children(func() { ui.Text(c, "可滚动") })
			ant.Message(c, "已保存", ant.MessageType(ant.StatusSuccess), ant.MessageDuration(0))
			ant.Message(c, "失败", ant.MessageType(ant.StatusError))
			ant.Notify(c, "标题", ant.NotifyDescription("描述"), ant.NotifyType(ant.StatusInfo), ant.NotifyDuration(0),
				ant.NotifyAction("查看", func() {}))
		}},
		{"modal-texts", func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			open := true
			ant.Modal(c, &open, "标题", func() { ui.Text(c, "正文") },
				ant.ModalOkText("好的"), ant.ModalCancelText("算了"), ant.ModalShowCancel(false))
		}},
		{"drawer-closable", func(c *ui.Context) {
			ant.Apply(c, ant.Light())
			open := true
			ant.Drawer(c, &open, "抽屉", func() { ui.Text(c, "内容") }, ant.DrawerClosable(false))
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(tc.view, 720, 480)
			tt.Frame()
			if tt.Image() == nil {
				t.Fatal("无渲染帧")
			}
		})
	}
}
