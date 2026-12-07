// Package table 提供表格控件的示例。
package table

import (
	_ "embed"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
	samples "github.com/lishuangquan1987/mygo-antdesign/samples"
)

//go:embed demo.go
var demoSrc string

// Demo 返回表格控件的示例集合。
func Demo() samples.WidgetDemo {
	return samples.WidgetDemo{
		Name:     "表格",
		Package:  "ant",
		Category: samples.CatDisplay,
		Summary:  "Table：列定义、表头排序、限高滚动、行多选与自定义单元格。",
		Samples: []samples.Sample{
			{
				Title:       "基础表格",
				Description: "可排序列表头；TableVirtualHeightDIP 限高，滚动看全部行。",
				Code:        samples.Extract(demoSrc, "basic"),
				View:        Basic,
				Page:        "Table",
			},
			{
				Title:       "行多选与自定义单元格",
				Description: "TableSelection 行多选，TableRender 自绘单元格。",
				Code:        samples.Extract(demoSrc, "render"),
				View:        Render,
				Page:        "Table",
			},
			{
				Title:       "自定义排序",
				Description: "TableColumn.Comparator 自定义比较器（antd sorter 的 compare），升序/降序自动取反。",
				Code:        samples.Extract(demoSrc, "comparator"),
				View:        ComparatorDemo,
				Page:        "Table",
			},
			{
				Title:       "泛型表格与稳定选中",
				Description: "TableOf 携带行 Key 与原始数据，TableSelectionOf 的选中集按 Key 标识——数据行数变化时不会错位。",
				Code:        samples.Extract(demoSrc, "tableof"),
				View:        TableOfDemo,
				Page:        "Table",
			},
			{
				Title:       "排序变化回调",
				Description: "TableOnSort 在点击表头切换升降序时回调（首帧不触发），可据此请求服务端排序。",
				Code:        samples.Extract(demoSrc, "tableonsort"),
				View:        TableOnSortDemo,
				Page:        "Table",
			},
		},
	}
}

// sample:basic
func Basic(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		rows := [][]string{
			{"张三", "研发部", "34"},
			{"李四", "产品部", "28"},
			{"王五", "运营部", "42"},
			{"赵六", "研发部", "25"},
		}
		ant.Table(c, []ant.TableColumn{
			{Title: "姓名", Sortable: true},
			{Title: "部门", Sortable: true},
			{Title: "年龄", Sortable: true},
		}, rows, ant.TableVirtualHeightDIP(c.Theme().Space(30)))
	})
}

// /sample

// sample:comparator
func ComparatorDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		rows := [][]string{
			{"20 km", "远"},
			{"3 km", "近"},
			{"1 km", "最近"},
		}
		ant.Table(c, []ant.TableColumn{
			{
				Title: "里程", Sortable: true,
				// 「3 km」不是纯数字，自定义比较器按前缀数值排序。
				Comparator: func(a, b string) int {
					na, _ := strconv.Atoi(strings.Fields(a)[0])
					nb, _ := strconv.Atoi(strings.Fields(b)[0])
					return na - nb
				},
			},
			{Title: "备注"},
		}, rows)
	})
}

// /sample

// sample:render
func Render(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	chosen := ui.Local(col, "ant.sample.table.render.chosen", func() ui.Selection[int] {
		var sel ui.Selection[int]
		sel.Add(0) // 初始选中首行，示例一进来就能看到选中态
		return sel
	})
	col.Children(func() {
		rows := [][]string{
			{"张三", "研发部", "在职"},
			{"李四", "产品部", "试用"},
			{"王五", "运营部", "离职"},
		}
		ant.Table(c, []ant.TableColumn{
			{Title: "姓名", Sortable: true},
			{Title: "部门"},
			{Title: "状态"},
		}, rows,
			ant.TableSelection(chosen),
			ant.TableRender(func(c *ui.Context, row, col int) ui.Element {
				switch col {
				case 1:
					return ant.Tag(c, rows[row][col], ant.TagPrimary())
				case 2:
					if rows[row][col] == "离职" {
						return ant.Tag(c, rows[row][col], ant.TagError())
					}
					return ant.Tag(c, rows[row][col], ant.TagSuccess())
				default:
					return ui.Text(c, rows[row][col])
				}
			}),
		)
	})
}

// /sample

// sample:tableof
func TableOfDemo(c *ui.Context) {
	type user struct{ name, city string }
	rows := []ant.TableRow[user]{
		{Key: "u1", Cells: []string{"张三", "北京"}, Value: user{"张三", "北京"}},
		{Key: "u2", Cells: []string{"李四", "上海"}, Value: user{"李四", "上海"}},
		{Key: "u3", Cells: []string{"王五", "广州"}, Value: user{"王五", "广州"}},
	}
	cols := []ant.TableColumn{{Title: "姓名"}, {Title: "城市"}}
	col := ui.Column(c).FillWidth()
	chosen := ui.Local(col, "ant.sample.table.of", func() *ui.Selection[string] {
		return new(ui.Selection[string])
	})
	col.Children(func() {
		ant.TableOf(c, cols, rows, ant.TableSelectionOf(*chosen))
		ui.Textf(c, "已选 %d 行", (*chosen).Len()).TextColor(c.Theme().TextMuted)
	})
}

// /sample

// sample:tableonsort
func TableOnSortDemo(c *ui.Context) {
	cols := []ant.TableColumn{
		{ID: "name", Title: "姓名", Sortable: true},
		{ID: "age", Title: "年龄", Sortable: true},
	}
	rows := [][]string{{"张三", "30"}, {"李四", "25"}, {"王五", "35"}}
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		ant.Table(c, cols, rows, ant.TableOnSort(func(col string, desc bool) {
			order := "升序"
			if desc {
				order = "降序"
			}
			ant.Message(c, "服务端排序：按 "+col+" "+order)
		}))
	})
}

// /sample
