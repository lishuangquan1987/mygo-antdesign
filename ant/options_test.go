package ant_test

import (
	"testing"

	"github.com/egoist/mygo/style"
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
		view func()
	}{
		{"button-color-variant", func() {
			ant.Apply(ant.Light())
			ant.Button("紫", ant.ButtonColor(ant.ColorPurple), ant.ButtonVariant(ant.VariantOutlined))
			ant.Button("块", ant.Block())
		}},
		{"tag-magenta", func() {
			ant.Apply(ant.Light())
			ant.Tag("新品", ant.TagMagenta())
		}},
		{"card-variants", func() {
			ant.Apply(ant.Light())
			ant.Card("卡片", func() { ui.Text("内容") },
				ant.CardBordered(false), ant.CardHoverable(), ant.CardSize(ant.Small))
		}},
		{"alert-options", func() {
			ant.Apply(ant.Light())
			ant.Alert("提示条", ant.AlertBanner(), ant.AlertShowIcon(true), ant.AlertDescription("说明文字"))
		}},
		{"collapse-ghost", func() {
			ant.Apply(ant.Light())
			ant.Collapse([]ant.CollapseItem{{Key: "k", Header: "分组", Content: func() {
				ui.Text("内容")
			}}}, ant.CollapseGhost())
		}},
		{"empty-skeleton", func() {
			ant.Apply(ant.Light())
			ant.Empty(ant.EmptyImage(func() { ui.Text("插图") }))
			ant.Skeleton(ant.SkeletonRows(3), ant.SkeletonTitle(false))
		}},
		{"form-layouts", func() {
			ant.Apply(ant.Light())
			name := ""
			ant.Form(func() {
				ant.FormItem("名称", func() { ant.TextInput(&name) })
			}, ant.FormLayout(ant.FormLayoutInline))
			ant.Form(func() {
				ant.FormItem("名称", func() { ant.TextInput(&name) })
			}, ant.FormLayout(ant.FormLayoutHorizontal), ant.FormLabelWidth(80))
		}},
		{"input-options", func() {
			ant.Apply(ant.Light())
			v := "只读值"
			ant.TextInput(&v, ant.InputReadOnly(), ant.InputMaxLength(12),
				ant.InputPrefix(func() { ui.Text("¥") }),
				ant.InputSuffix(func() { ui.Text("元") }))
			ant.SearchInput(&v, ant.AllowClear())
		}},
		{"space-flex", func() {
			ant.Apply(ant.Light())
			ant.Space(ant.SpaceGap(3), ant.SpaceAlign(style.Center)).Children(func() {
				ui.Text("甲")
				ui.Text("乙")
			})
			ant.Flex(ant.FlexGrow(1)).Children(func() { ui.Text("伸缩") })
		}},
		{"list-selection", func() {
			ant.Apply(ant.Light())
			// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
			var st ui.ListState
			// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
			ant.List(&st, 3, func(i int) { ui.Textf("行 %d", i) },
				ant.ListSelection(new(ui.Selection[int])))
		}},
		{"control-options", func() {
			ant.Apply(ant.Light())
			sel := ""
			ant.Select(&sel, []string{"甲", "乙"},
				ant.Size(ant.Large), ant.AllowClear(),
				ant.Invalid(true), ant.AriaLabel("选择项"))
			v := 1.0
			ant.Slider(&v, ant.NumberRange(0, 10), ant.NumberStep(2))
		}},
		{"progress-text", func() {
			ant.Apply(ant.Light())
			// 文本默认显示；ProgressShowText 已删除（默认即显示）。
			ant.Progress(40)
			ant.Progress(60, ant.ProgressShowText(false))
		}},
		{"tour-texts", func() {
			ant.Apply(ant.Light())
			open, cur := true, 0
			ant.Tour(&open, []ant.TourStep{{Title: "第一步", Description: "说明"}},
				ant.TourCurrent(&cur), ant.TourFinishText("知道了"), ant.TourSkipText("不用了"))
		}},
		{"float-anchor", func() {
			ant.Apply(ant.Light())
			ant.FloatButton(ant.FloatOnClick(func() {}), ant.FloatTooltip("帮助"), ant.FloatOffset(4, 4))
			active := "a"
			ant.Anchor(&active, []ant.AnchorItem{{ID: "a", Label: "第一节"}},
				ant.AnchorOnSelect(func(string) {}), ant.AnchorWidth(20))
		}},
		{"split-aliases", func() {
			ant.Apply(ant.Light())
			size := float32(50)
			ant.Split(func() { ui.Text("左") }, func() { ui.Text("右") }, ant.SplitSizeDIP(&size))
			ant.SplitVertical(func() { ui.Text("上") }, func() { ui.Text("下") }, ant.SplitSizeDIP(&size))
		}},
		{"mygo-aliases", func() {
			ant.Apply(ant.Light())
			s := ""
			ant.Autocomplete(&s, []string{"北京"})
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if svg, err := ui.ParseSVG([]byte(ant.Close)); err == nil {
				ant.SVGIcon(svg)
			}
			var state ui.CheckState
			ant.CheckboxState(&state, "全选")
			col := style.Hex("#1677ff")
			ant.ColorPicker(&col)
			ant.Scroll().Children(func() { ui.Text("可滚动") })
			ant.Message("已保存", ant.MessageType(ant.StatusSuccess), ant.MessageDuration(0))
			ant.Message("失败", ant.MessageType(ant.StatusError))
			ant.Notify("标题", ant.NotifyDescription("描述"), ant.NotifyType(ant.StatusInfo), ant.NotifyDuration(0),
				ant.NotifyAction("查看", func() {}))
		}},
		{"modal-texts", func() {
			ant.Apply(ant.Light())
			open := true
			ant.Modal(&open, "标题", func() { ui.Text("正文") },
				ant.ModalOkText("好的"), ant.ModalCancelText("算了"), ant.ModalShowCancel(false))
		}},
		{"drawer-closable", func() {
			ant.Apply(ant.Light())
			open := true
			ant.Drawer(&open, "抽屉", func() { ui.Text("内容") }, ant.DrawerClosable(false))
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
