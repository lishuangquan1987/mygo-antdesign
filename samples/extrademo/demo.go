// Package extrademo 提供缺口控件（extra 包）的示例。
package extrademo

import (
	_ "embed"
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/extra"
	"github.com/lishuangquan1987/mygo-antdesign/icon"
	samples "github.com/lishuangquan1987/mygo-antdesign/samples"
	widgets "github.com/lishuangquan1987/mygo-antdesign/widgets"
)

//go:embed demo.go
var demoSrc string

// Demo 返回缺口控件的示例集合。
func Demo() samples.WidgetDemo {
	return samples.WidgetDemo{
		Name:     "缺口控件",
		Package:  "extra",
		Category: samples.CatDisplay,
		Summary:  "Tree / Cascader / TreeSelect / Upload / Transfer / Carousel / QRCode：基于底座组合实现。",
		Samples: []samples.Sample{
			{
				Title:       "树形控件",
				Description: "Tree 分支展开/折叠，叶子与分支点击选中。",
				Code:        samples.Extract(demoSrc, "tree"),
				View:        TreeDemo,
			},
			{
				Title:       "级联选择",
				Description: "Cascader 逐级下钻的多列浮层，叶子完成选择。",
				Code:        samples.Extract(demoSrc, "cascader"),
				View:        CascaderDemo,
			},
			{
				Title:       "级联禁用",
				Description: "禁用的级联选择，已选路径保持可见。",
				Code:        samples.Extract(demoSrc, "cascaderdisabled"),
				View:        CascaderDisabledDemo,
				Page:        "Cascader",
			},
			{
				Title:       "树选择禁用",
				Description: "禁用的树形下拉，选中部门保持可见。",
				Code:        samples.Extract(demoSrc, "treeselectdisabled"),
				View:        TreeSelectDisabledDemo,
				Page:        "TreeSelect",
			},
			{
				Title:       "树形下拉选择",
				Description: "TreeSelect 触发器展开树形浮层，选中节点后收起。",
				Code:        samples.Extract(demoSrc, "treeselect"),
				View:        TreeSelectDemo,
			},
			{
				Title:       "上传",
				Description: "Upload 点击选择文件（系统对话框）或拖入，列表可移除。",
				Code:        samples.Extract(demoSrc, "upload"),
				View:        UploadDemo,
			},
			{
				Title:       "穿梭框",
				Description: "Transfer 点击行选中，▶ 移入右列、◀ 移回。",
				Code:        samples.Extract(demoSrc, "transfer"),
				View:        TransferDemo,
			},
			{
				Title:       "走马灯与二维码",
				Description: "Carousel 指示点切换页面；QRCode 码色随主题。",
				Code:        samples.Extract(demoSrc, "carousel"),
				View:        CarouselDemo,
			},
			{
				Title:       "状态标签",
				Description: "Tag 的语义色标签：成功 / 警告 / 错误 / 主色。",
				Code:        samples.Extract(demoSrc, "tagstatus"),
				View:        TagStatusDemo,
				Page:        "Tag",
			},
			{
				Title:       "只读评分",
				Description: "Rate 禁用后展示评分但不响应点击。",
				Code:        samples.Extract(demoSrc, "ratereadonly"),
				View:        RateReadonlyDemo,
				Page:        "Rating",
			},
			{
				Title:       "固定步长",
				Description: "StepSlider 按 step 吸附刻度。",
				Code:        samples.Extract(demoSrc, "sliderstep"),
				View:        SliderStepDemo,
				Page:        "Slider",
			},
			{
				Title:       "分组禁用",
				Description: "ToggleGroup 整组禁用。",
				Code:        samples.Extract(demoSrc, "togglegroupdisabled"),
				View:        ToggleGroupDisabledDemo,
				Page:        "ToggleGroup",
			},
			{
				Title:       "开关按钮禁用",
				Description: "Toggle 禁用态，保持按下外观但不可点。",
				Code:        samples.Extract(demoSrc, "toggledisabled"),
				View:        ToggleDisabledDemo,
				Page:        "Toggle",
			},
			{
				Title:       "取色块",
				Description: "ColorWell 小色块，点击展开取色。",
				Code:        samples.Extract(demoSrc, "colorwell"),
				View:        ColorWellDemo,
				Page:        "ColorWell",
			},
			{
				Title:       "常驻色板",
				Description: "ColorPanel 直接铺开色板，适合设置面板。",
				Code:        samples.Extract(demoSrc, "colorpanel"),
				View:        ColorPanelDemo,
				Page:        "ColorPicker",
			},
			{
				Title:       "步进范围",
				Description: "Stepper 限定上下限与步长。",
				Code:        samples.Extract(demoSrc, "stepperrange"),
				View:        StepperDemo2,
				Page:        "Stepper",
			},
			{
				Title:       "小数范围",
				Description: "DecimalInput 用字符串上下限约束精度。",
				Code:        samples.Extract(demoSrc, "decimalrange"),
				View:        DecimalDemo,
				Page:        "DecimalInput",
			},
			{
				Title:       "可排序表格",
				Description: "TableColumn.Sortable 点击表头排序。",
				Code:        samples.Extract(demoSrc, "tablesort"),
				View:        TableSortDemo,
				Page:        "Table",
			},
			{
				Title:       "长文本二维码",
				Description: "QRCode 内容越长码点越密，仍可扫描。",
				Code:        samples.Extract(demoSrc, "qrlong"),
				View:        QRCodeLongDemo,
				Page:        "QRCode",
			},
			{
				Title:       "行选择",
				Description: "TableSelection 勾选行，配合 Selection 记录已选键。",
				Code:        samples.Extract(demoSrc, "tableselect"),
				View:        TableSelectDemo,
				Page:        "Table",
			},
			{
				Title:       "数量徽标",
				Description: "Badge 包裹图标按钮展示未读数。",
				Code:        samples.Extract(demoSrc, "badgenum"),
				View:        BadgeNumDemo,
				Page:        "Badge",
			},
			{
				Title:       "两页轮播",
				Description: "Carousel 两页内容切换。",
				Code:        samples.Extract(demoSrc, "carousel2"),
				View:        Carousel2Demo,
				Page:        "Carousel",
			},
			{
				Title:       "空初始穿梭",
				Description: "Transfer 初始右侧为空，全部待选。",
				Code:        samples.Extract(demoSrc, "transfer2"),
				View:        Transfer2Demo,
				Page:        "Transfer",
			},
			{
				Title:       "表格尺寸",
				Description: "TableSize 三档：紧凑 / 默认 / 宽松。",
				Code:        samples.Extract(demoSrc, "tablesize"),
				View:        TableSizeDemo,
				Page:        "Table",
			},
			{
				Title:       "带边框表格",
				Description: "TableBordered 外框与表头分隔线。",
				Code:        samples.Extract(demoSrc, "tablebordered"),
				View:        TableBorderedDemo,
				Page:        "Table",
			},
			{
				Title:       "默认展开树",
				Description: "TreeDefaultExpand 初始展开全部层级。",
				Code:        samples.Extract(demoSrc, "treedefault"),
				View:        TreeDefaultDemo,
				Page:        "Tree",
			},
			{
				Title:       "受控展开树",
				Description: "TreeAllExpanded 由外部按钮统一控制全部分支展开与折叠。",
				Code:        samples.Extract(demoSrc, "treecontrolled"),
				View:        TreeControlledDemo,
				Page:        "Tree",
			},
			{
				Title:       "多文件上传",
				Description: "UploadMultiple + UploadMaxCount 限制数量与类型。",
				Code:        samples.Extract(demoSrc, "uploadmulti"),
				View:        UploadMultiDemo,
				Page:        "Upload",
			},
			{
				Title:       "上传提示",
				Description: "UploadHint 自定义提示文案与允许扩展名。",
				Code:        samples.Extract(demoSrc, "uploadhint"),
				View:        UploadHintDemo,
				Page:        "Upload",
			},
			{
				Title:       "可搜索穿梭框",
				Description: "TransferSearchable 支持关键字过滤。",
				Code:        samples.Extract(demoSrc, "transfersearch"),
				View:        TransferSearchDemo,
				Page:        "Transfer",
			},
			{
				Title:       "穿梭框标题",
				Description: "TransferTitles 自定义左右列表标题。",
				Code:        samples.Extract(demoSrc, "transfertitles"),
				View:        TransferTitlesDemo,
				Page:        "Transfer",
			},
			{
				Title:       "已有文件列表",
				Description: "UploadInitial 预置文件列表，展示回填形态。",
				Code:        samples.Extract(demoSrc, "uploadinitial"),
				View:        UploadInitialDemo,
				Page:        "Upload",
			},
			{
				Title:       "固定表头",
				Description: "TableVirtual 固定表头，表体独立滚动。",
				Code:        samples.Extract(demoSrc, "tablefixed"),
				View:        TableFixedDemo,
				Page:        "Table",
			},
			{
				Title:       "图片卡片上传",
				Description: "UploadPictureCard 缩略格平铺，末尾「+ 上传」，点击格子移除。",
				Code:        samples.Extract(demoSrc, "uploadpicture"),
				View:        UploadPictureDemo,
				Page:        "Upload",
			},
			{
				Title:       "空数据表格",
				Description: "TableEmpty 自定义无数据文案，替代默认「暂无数据」。",
				Code:        samples.Extract(demoSrc, "tableempty"),
				View:        TableEmptyDemo,
				Page:        "Table",
			},
			{
				Title:       "表格分页",
				Description: "TablePagination 每页 3 行，页码切换。",
				Code:        samples.Extract(demoSrc, "tablepage"),
				View:        TablePageDemo,
				Page:        "Table",
			},
			{
				Title:       "树形数据",
				Description: "TableRender 给首列加缩进与展开箭头，模拟树形表格。",
				Code:        samples.Extract(demoSrc, "tabletree"),
				View:        TableTreeDemo,
				Page:        "Table",
			},
			{
				Title:       "列右对齐",
				Description: "TableColumn.Align 让数字列右对齐，便于比大小。",
				Code:        samples.Extract(demoSrc, "tablealign"),
				View:        TableAlignDemo,
				Page:        "Table",
			},
			{
				Title:       "汇总行",
				Description: "TableSummary 在数据行后追加合计行。",
				Code:        samples.Extract(demoSrc, "tablesummary"),
				View:        TableSummaryDemo,
				Page:        "Table",
			},
			{
				Title:       "多选加翻页",
				Description: "TableSelection 与 TablePagination 组合。",
				Code:        samples.Extract(demoSrc, "tableselp"),
				View:        TableSelPageDemo,
				Page:        "Table",
			},
		},
	}
}

// sample:tree
func TreeDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	picked := ui.Local(col, "ant.sample.extra.tree", func() string { return "" })
	col.Children(func() {
		nodes := []extra.TreeNode{
			{Label: "src", Children: []extra.TreeNode{
				{Label: "main.go", Key: "main"},
				{Label: "view.go", Key: "view"},
				{Label: "widgets", Children: []extra.TreeNode{
					{Label: "button.go", Key: "btn"},
					{Label: "input.go", Key: "input"},
				}},
			}},
			{Label: "theme", Children: []extra.TreeNode{
				{Label: "token.go", Key: "token"},
			}},
			{Label: "go.mod", Key: "gomod"},
		}
		extra.Tree(c, nodes, extra.TreeDefaultExpand(),
			extra.OnTreeNodeSelect(func(key string) { *picked = key }))
		if *picked != "" {
			widgets.Tag(c, "已选 "+*picked, widgets.TagSuccess())
		}
	})
}

// /sample

// sample:cascader
func CascaderDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	region := ui.Local(col, "ant.sample.extra.cascader", func() []string { return nil })
	col.Children(func() {
		extra.Cascader(c, region, []extra.CascaderNode{
			{Label: "浙江", Children: []extra.CascaderNode{
				{Label: "杭州"},
				{Label: "宁波"},
			}},
			{Label: "广东", Children: []extra.CascaderNode{{Label: "广州"}}},
		}, extra.CascaderPlaceholder("请选择地区"))
		if len(*region) > 0 {
			widgets.Tag(c, strings.Join(*region, " / "), widgets.TagSuccess())
		}
	})
}

// /sample

// sample:treeselect
func TreeSelectDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	org := ui.Local(col, "ant.sample.extra.treeselect", func() string { return "" })
	col.Children(func() {
		extra.TreeSelect(c, org, []extra.TreeNode{
			{Label: "研发部", Key: "rd", Children: []extra.TreeNode{
				{Label: "前端组", Key: "fe"},
				{Label: "后端组", Key: "be"},
			}},
			{Label: "产品部", Key: "pm"},
		}, extra.TreeSelectPlaceholder("选择部门"))
	})
}

// /sample

// sample:upload
func UploadDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	count := ui.Local(col, "ant.sample.extra.upload", func() int { return 0 })
	col.Children(func() {
		// 只接受图片与 PDF，最多 3 个（超出部分被忽略）。
		extra.Upload(c, extra.UploadMultiple(true),
			extra.UploadAccept("PNG / JPG / PDF"),
			extra.UploadExtensions("png", "jpg", "pdf"),
			extra.UploadMaxCount(3),
			extra.UploadOnChange(func(files []extra.UploadFile) { *count = len(files) }))
		if *count > 0 {
			widgets.TextMuted(c, "已选择文件（见列表）")
		}
	})
}

// /sample

// sample:transfer
func TransferDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	right := ui.Local(col, "ant.sample.extra.transfer", func() []string { return []string{"b"} })
	col.Children(func() {
		items := []extra.TransferItem{
			{Key: "a", Label: "列表项 A"},
			{Key: "b", Label: "列表项 B"},
			{Key: "c", Label: "列表项 C"},
		}
		extra.Transfer(c, items, right,
			extra.TransferTitles("候选", "已选"),
			extra.TransferSearchable(true))
	})
}

// /sample

// sample:carousel
func CarouselDemo(c *ui.Context) {
	t := c.Theme()
	col := ui.Column(c).FillWidth().Gap(t.Space(5))
	col.Children(func() {
		// 箭头 + 圆点 + 3 秒自动播放（系统偏好「减少动态」时自动暂停）。
		extra.Carousel(c, []func(*ui.Context){
			func(c *ui.Context) { widgets.Title(c, "欢迎使用", widgets.H3) },
			func(c *ui.Context) { widgets.Title(c, "第二页", widgets.H3) },
			func(c *ui.Context) { widgets.Title(c, "第三页", widgets.H3) },
		}, extra.CarouselHeight(96),
			extra.CarouselArrows(true),
			extra.CarouselDots(true),
			extra.CarouselAutoplay(3*time.Second))
		row := ui.Row(c).Gap(t.Space(5)).AlignItems(ui.Center)
		row.Children(func() {
			extra.QRCode(c, "https://github.com/lishuangquan1987/mygo-antdesign", extra.QRCodeSize(88))
			info := ui.Column(c).Gap(t.Space(1))
			info.Children(func() {
				widgets.Title(c, "扫码访问项目仓库", widgets.H5)
				widgets.Paragraph(c, "github.com/lishuangquan1987/mygo-antdesign", widgets.Secondary())
			})
		})
	})
}

// /sample

// sample:cascaderdisabled
func CascaderDisabledDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	region := ui.Local(col, "ant.sample.extra.dis.cascader", func() []string {
		return []string{"浙江", "杭州"}
	})
	col.Children(func() {
		extra.Cascader(c, region, []extra.CascaderNode{
			{Label: "浙江", Children: []extra.CascaderNode{
				{Label: "杭州"},
				{Label: "宁波"},
			}},
			{Label: "广东", Children: []extra.CascaderNode{{Label: "广州"}}},
		}, extra.CascaderDisabled(true))
	})
}

// /sample

// sample:treeselectdisabled
func TreeSelectDisabledDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	org := ui.Local(col, "ant.sample.extra.dis.treeselect", func() string { return "fe" })
	col.Children(func() {
		extra.TreeSelect(c, org, []extra.TreeNode{
			{Label: "研发部", Key: "rd", Children: []extra.TreeNode{
				{Label: "前端组", Key: "fe"},
				{Label: "后端组", Key: "be"},
			}},
			{Label: "产品部", Key: "pm"},
		}, extra.TreeSelectDisabled(true))
	})
}

// /sample

// sample:tagstatus
func TagStatusDemo(c *ui.Context) {
	row := ui.Row(c).Gap(c.Theme().Space(2)).Wrap()
	row.Children(func() {
		widgets.Tag(c, "成功", widgets.TagSuccess())
		widgets.Tag(c, "警告", widgets.TagWarning())
		widgets.Tag(c, "错误", widgets.TagError())
		widgets.Tag(c, "主色", widgets.TagPrimary())
	})
}

// /sample

// sample:ratereadonly
func RateReadonlyDemo(c *ui.Context) {
	// FillWidth 与评分页首个示例对齐（星级左对齐，不居中）。
	col := ui.Column(c).FillWidth()
	score := ui.Local(col, "ant.sample.extra.ratereadonly", func() int { return 3 })
	col.Children(func() {
		widgets.Rate(c, score, 5, widgets.ControlDisabled(true))
	})
}

// /sample

// sample:sliderstep
func SliderStepDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	v := ui.Local(col, "ant.sample.extra.sliderstep", func() float64 { return 30 })
	col.Children(func() {
		widgets.StepSlider(c, v, widgets.NumberRange(0, 100), widgets.NumberStep(10)).FillWidth()
	})
}

// /sample

// sample:togglegroupdisabled
func ToggleGroupDisabledDemo(c *ui.Context) {
	col := ui.Column(c)
	sel := ui.Local(col, "ant.sample.extra.tgdis", func() int { return 1 })
	col.Children(func() {
		widgets.ToggleGroup(c, sel, []string{"左", "中", "右"}, widgets.ControlDisabled(true))
	})
}

// /sample

// sample:toggledisabled
func ToggleDisabledDemo(c *ui.Context) {
	col := ui.Column(c)
	on := ui.Local(col, "ant.sample.extra.tgdon", func() bool { return true })
	off := ui.Local(col, "ant.sample.extra.tgdoff", func() bool { return false })
	col.Children(func() {
		row := ui.Row(c).Gap(c.Theme().Space(2))
		row.Children(func() {
			widgets.Toggle(c, on, "B", widgets.ControlDisabled(true))
			widgets.Toggle(c, off, "I", widgets.ControlDisabled(true))
		})
	})
}

// /sample

// sample:colorwell
func ColorWellDemo(c *ui.Context) {
	col := ui.Column(c)
	colr := ui.Local(col, "ant.sample.extra.colorwell", func() ui.Color { return ui.Hex("#1677ff") })
	col.Children(func() {
		widgets.ColorWell(c, colr)
	})
}

// /sample

// sample:colorpanel
func ColorPanelDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	colr := ui.Local(col, "ant.sample.extra.colorpanel", func() ui.Color { return ui.Hex("#722ed1") })
	col.Children(func() {
		// 面板宽度固定（240px）：与同页「颜色选择器」示例一致做水平居中，
		// 否则贴左会留下约 690px 单边空白、两张卡片视觉重心左右跳。
		row := ui.Row(c).FillWidth().Justify(ui.Center)
		row.Children(func() { widgets.ColorPanel(c, colr) })
	})
}

// /sample

// sample:stepperrange
func StepperDemo2(c *ui.Context) {
	col := ui.Column(c)
	v := ui.Local(col, "ant.sample.extra.stepper2", func() float64 { return 5 })
	col.Children(func() {
		widgets.Stepper(c, v, widgets.NumberRange(0, 10))
	})
}

// /sample

// sample:decimalrange
func DecimalDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	v := ui.Local(col, "ant.sample.extra.decimal", func() string { return "1.50" })
	col.Children(func() {
		widgets.DecimalInput(c, v, widgets.DecimalBounds("0", "9.99", "0.01"))
	})
}

// /sample

// sample:tablesort
func TableSortDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		widgets.Table(c,
			[]widgets.TableColumn{
				{Title: "部门", Sortable: true},
				{Title: "人数", Width: 100},
			},
			[][]string{
				{"平台研发", "32"},
				{"产品设计", "12"},
				{"质量保障", "8"},
			})
	})
}

// /sample

// sample:qrlong
func QRCodeLongDemo(c *ui.Context) {
	row := ui.Row(c).Gap(c.Theme().Space(6)).Wrap().AlignItems(ui.Center)
	row.Children(func() {
		extra.QRCode(c, "https://ant.design/components/qr-code-cn")
		extra.QRCode(c, "MYGO-ANTDESIGN-2026-QR-CODE-LONG-CONTENT-TEST")
	})
}

// /sample

// sample:tableselect
func TableSelectDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	sel := ui.Local(col, "ant.sample.extra.tablesel", func() ui.Selection[int] { return ui.Selection[int]{} })
	col.Children(func() {
		widgets.Table(c,
			[]widgets.TableColumn{{Title: "部门"}, {Title: "人数", Width: 96}},
			[][]string{{"平台研发", "32"}, {"产品设计", "12"}, {"质量保障", "8"}},
			widgets.TableSelection(sel))
		ui.Textf(c, "已选 %d 行", sel.Len()).TextColor(c.Theme().TextMuted)
	})
}

// /sample

// sample:badgenum
func BadgeNumDemo(c *ui.Context) {
	row := ui.Row(c).Gap(c.Theme().Space(6)).AlignItems(ui.Center)
	row.Children(func() {
		widgets.Badge(c, 5, func() { widgets.Button(c, "收件箱") })
		widgets.Badge(c, 0, func() { widgets.Button(c, "已完成") })
	})
}

// /sample

// sample:carousel2
func Carousel2Demo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		extra.Carousel(c, []func(*ui.Context){
			func(c *ui.Context) { widgets.Title(c, "第一页", widgets.H4) },
			func(c *ui.Context) { widgets.Title(c, "第二页", widgets.H4) },
		})
	})
}

// /sample

// sample:transfer2
func Transfer2Demo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	right := ui.Local(col, "ant.sample.extra.transfer2", func() []string { return nil })
	col.Children(func() {
		extra.Transfer(c, []extra.TransferItem{
			{Key: "x", Label: "候选项 X"},
			{Key: "y", Label: "候选项 Y"},
			{Key: "z", Label: "候选项 Z"},
		}, right)
	})
}

// /sample

// sample:tablesize
func TableSizeDemo(c *ui.Context) {
	cols := []widgets.TableColumn{{Title: "部门"}, {Title: "人数", Width: 88}}
	rows := [][]string{{"平台研发", "32"}, {"产品设计", "12"}}
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(3))
	col.Children(func() {
		widgets.Table(c, cols, rows, widgets.TableSize(widgets.Small))
		widgets.Table(c, cols, rows, widgets.TableSize(widgets.Large))
	})
}

// /sample

// sample:tablebordered
func TableBorderedDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		widgets.Table(c,
			[]widgets.TableColumn{{Title: "主机"}, {Title: "状态"}, {Title: "区域", Width: 96}},
			[][]string{{"web-01", "运行中", "华东"}, {"db-02", "已停止", "华北"}},
			widgets.TableBordered(true))
	})
}

// /sample

// sample:treedefault
func TreeDefaultDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		extra.Tree(c, []extra.TreeNode{
			{Label: "研发中心", Key: "rd", Children: []extra.TreeNode{
				{Label: "前端组", Key: "fe"},
				{Label: "后端组", Key: "be"},
			}},
			{Label: "产品部", Key: "pm"},
		}, extra.TreeDefaultExpand())
	})
}

// /sample

// sample:treecontrolled
func TreeControlledDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(3))
	allOpen := ui.Local(col, "ant.sample.extra.treeopen", func() bool { return false })
	col.Children(func() {
		row := ui.Row(c).Gap(c.Theme().Space(2)).AlignItems(ui.Center)
		row.Children(func() {
			widgets.Button(c, "展开全部", widgets.OnClick(func() { *allOpen = true }))
			widgets.Button(c, "折叠全部", widgets.OnClick(func() { *allOpen = false }))
		})
		extra.Tree(c, []extra.TreeNode{
			{Label: "后端服务", Key: "svc", Children: []extra.TreeNode{
				{Label: "网关", Key: "gw", Children: []extra.TreeNode{
					{Label: "鉴权", Key: "auth"},
				}},
				{Label: "缓存", Key: "cache"},
			}},
			{Label: "前端应用", Key: "app", Children: []extra.TreeNode{
				{Label: "Web", Key: "web"},
			}},
		}, extra.TreeAllExpanded(allOpen))
	})
}

// /sample

// sample:uploadmulti
func UploadMultiDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		extra.Upload(c,
			extra.UploadMultiple(true),
			extra.UploadMaxCount(3),
			extra.UploadAccept("仅图片"),
			extra.UploadExtensions(".png", ".jpg"),
			extra.UploadHint("最多 3 张，PNG / JPG"),
		)
	})
}

// /sample

// sample:uploadhint
func UploadHintDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		extra.Upload(c,
			extra.UploadAccept("仅 PDF"),
			extra.UploadExtensions(".pdf"),
			extra.UploadHint("单个文件不超过 10 MB"),
		)
	})
}

// /sample

// sample:transfersearch
func TransferSearchDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	right := ui.Local(col, "ant.sample.extra.trsearch", func() []string { return []string{"b"} })
	col.Children(func() {
		extra.Transfer(c, []extra.TransferItem{
			{Key: "a", Label: "权限 A"},
			{Key: "b", Label: "权限 B"},
			{Key: "c", Label: "权限 C"},
			{Key: "d", Label: "权限 D"},
		}, right, extra.TransferSearchable(true))
	})
}

// /sample

// sample:transfertitles
func TransferTitlesDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	right := ui.Local(col, "ant.sample.extra.trtitles", func() []string { return nil })
	col.Children(func() {
		extra.Transfer(c, []extra.TransferItem{
			{Key: "a", Label: "候选人 A"},
			{Key: "b", Label: "候选人 B"},
		}, right, extra.TransferTitles("待入职", "已入职"))
	})
}

// /sample

// sample:uploadinitial
func UploadInitialDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		extra.Upload(c,
			extra.UploadHint("拖拽或点击继续添加"),
			extra.UploadInitial("设计规范.pdf", "封面图.png"),
		)
	})
}

// /sample

// sample:tablefixed
func TableFixedDemo(c *ui.Context) {
	cols := []widgets.TableColumn{{Title: "工单号", Width: 120}, {Title: "标题"}, {Title: "状态", Width: 88}}
	rows := make([][]string, 0, 20)
	for i := 0; i < 20; i++ {
		rows = append(rows, []string{
			fmt.Sprintf("SO-%03d", i+1),
			fmt.Sprintf("第 %d 条工单内容", i+1),
			"处理中",
		})
	}
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		// 表体高度至少 3 行：40px 比一行还矮，首行文字会被表体视口裁掉半行。
		widgets.Table(c, cols, rows, widgets.TableVirtual(c.Theme().Space(30)))
	})
}

// /sample

// sample:uploadpicture
func UploadPictureDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		extra.Upload(c,
			extra.UploadPictureCard(),
			extra.UploadMultiple(true),
			extra.UploadAccept("图片"),
			extra.UploadExtensions(".png", ".jpg"),
			extra.UploadInitial("封面.png", "详情.jpg"),
		)
	})
}

// /sample

// sample:tableempty
func TableEmptyDemo(c *ui.Context) {
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		widgets.Table(c,
			[]widgets.TableColumn{{Title: "主机"}, {Title: "状态"}, {Title: "区域", Width: 96}},
			nil,
			widgets.TableEmpty("没有符合条件的记录，试试清除筛选"))
	})
}

// /sample

// sample:tablepage
func TablePageDemo(c *ui.Context) {
	cols := []widgets.TableColumn{{Title: "工单", Width: 110}, {Title: "标题"}, {Title: "状态", Width: 84}}
	rows := make([][]string, 0, 8)
	for i := 0; i < 8; i++ {
		rows = append(rows, []string{
			fmt.Sprintf("SO-%03d", i+1),
			fmt.Sprintf("第 %d 条工单", i+1),
			"处理中",
		})
	}
	col := ui.Column(c).FillWidth()
	page := ui.Local(col, "ant.sample.extra.tablepage", func() int { return 1 })
	col.Children(func() {
		widgets.Table(c, cols, rows, widgets.TablePagination(3, page, nil))
	})
}

// /sample

// sample:tabletree
func TableTreeDemo(c *ui.Context) {
	cols := []widgets.TableColumn{{Title: "名称"}, {Title: "大小", Width: 90, Align: ui.End}}
	rows := [][]string{
		{"src", ""},
		{"  main.go", "4.2 KB"},
		{"  theme.go", "1.8 KB"},
		{"docs", ""},
		{"  README.md", "2.1 KB"},
	}
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		widgets.Table(c, cols, rows, widgets.TableRender(func(c *ui.Context, row, col int) ui.Element {
			if col != 0 {
				return ui.Text(c, rows[row][col]).TextColor(c.Theme().Text).FontSize(c.Theme().FontSize)
			}
			isBranch := rows[row][1] == ""
			name := strings.TrimLeft(rows[row][0], " ")
			indent := len(rows[row][0]) - len(name)
			box := ui.Row(c).AlignItems(ui.Center).Gap(c.Theme().Space(1))
			// 子项按层级缩进（每级 24px），父项留出箭头位让名称左边缘对齐。
			if indent > 0 {
				box.Padding(0, 0, 0, c.Theme().Space(6))
			} else {
				box.Padding(0, 0, 0, c.Theme().Space(0.5))
			}
			box.Children(func() {
				if isBranch {
					icon.Icon(c, icon.Down, c.Theme().Space(3), icon.WithColor(c.Theme().TextMuted))
				}
				ui.Text(c, name).TextColor(c.Theme().Text).FontSize(c.Theme().FontSize)
			})
			return box
		}))
	})
}

// /sample

// sample:tablealign
func TableAlignDemo(c *ui.Context) {
	cols := []widgets.TableColumn{
		{Title: "部门"},
		{Title: "人数", Width: 80, Align: ui.End},
		{Title: "预算(万)", Width: 100, Align: ui.End},
	}
	rows := [][]string{
		{"平台研发", "32", "128.5"},
		{"产品设计", "12", "46.0"},
		{"质量保障", "8", "31.2"},
	}
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		widgets.Table(c, cols, rows)
	})
}

// /sample

// sample:tablesummary
func TableSummaryDemo(c *ui.Context) {
	cols := []widgets.TableColumn{{Title: "项目"}, {Title: "金额", Width: 96, Align: ui.End}}
	rows := [][]string{
		{"服务器", "12,800"},
		{"带宽", "3,600"},
		{"存储", "1,200"},
	}
	col := ui.Column(c).FillWidth()
	col.Children(func() {
		widgets.Table(c, cols, rows, widgets.TableSummary(func(c *ui.Context) {
			row := ui.Row(c).FillWidth().Justify(ui.SpaceBetween)
			row.Children(func() {
				ui.Text(c, "合计").TextColor(c.Theme().Text).FontWeight(600).FontSize(c.Theme().FontSize)
				ui.Text(c, "17,600").TextColor(c.Theme().Text).FontWeight(600).FontSize(c.Theme().FontSize)
			})
		}))
	})
}

// /sample

// sample:tableselp
func TableSelPageDemo(c *ui.Context) {
	cols := []widgets.TableColumn{{Title: "成员"}, {Title: "角色", Width: 96}, {Title: "状态", Width: 84}}
	rows := make([][]string, 0, 7)
	for i := 0; i < 7; i++ {
		rows = append(rows, []string{
			fmt.Sprintf("成员 %d", i+1),
			"开发者",
			"在职",
		})
	}
	col := ui.Column(c).FillWidth().Gap(c.Theme().Space(1))
	sel := ui.Local(col, "ant.sample.extra.tableselp.sel", func() ui.Selection[int] { return ui.Selection[int]{} })
	page := ui.Local(col, "ant.sample.extra.tableselp.page", func() int { return 1 })
	col.Children(func() {
		widgets.Table(c, cols, rows,
			widgets.TableSelection(sel),
			widgets.TablePagination(3, page, nil))
		ui.Textf(c, "已选 %d 人", sel.Len()).TextColor(c.Theme().TextMuted)
	})
}

// /sample
