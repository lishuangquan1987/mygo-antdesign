// Package extrademo 提供缺口控件（extra 包）的示例。
package extrademo

import (
	_ "embed"
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
	samples "github.com/lishuangquan1987/mygo-antdesign/samples"
)

//go:embed demo.go
var demoSrc string

// Demo 返回缺口控件的示例集合。
func Demo() samples.WidgetDemo {
	return samples.WidgetDemo{
		Name:     "缺口控件",
		Package:  "ant",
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
				Title:       "树形下拉选择",
				Description: "TreeSelect 触发器展开树形浮层，选中节点后收起。",
				Code:        samples.Extract(demoSrc, "treeselect"),
				View:        TreeSelectDemo,
				Page:        "TreeSelect",
			},
			{
				Title:       "树选择禁用",
				Description: "禁用的树形下拉，选中部门保持可见。",
				Code:        samples.Extract(demoSrc, "treeselectdisabled"),
				View:        TreeSelectDisabledDemo,
				Page:        "TreeSelect",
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
				Title:       "禁用评分",
				Description: "Rating 禁用后展示评分但不响应点击。",
				Code:        samples.Extract(demoSrc, "ratereadonly"),
				View:        RateReadonlyDemo,
				Page:        "Rating",
			},
			{
				Title:       "固定步长",
				Description: "Slider 按 step 吸附并显示刻度。",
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
				Description: "ColorPicker 触发器（32px 描边框 + 24px 色块），点击展开取色。",
				Code:        samples.Extract(demoSrc, "colorwell"),
				View:        ColorWellDemo,
				Page:        "ColorPicker",
			},
			{
				Title:       "常驻色板",
				Description: "ColorPanel 直接铺开色板，适合设置面板。",
				Code:        samples.Extract(demoSrc, "colorpanel"),
				View:        ColorPanelDemo,
				Page:        "ColorPicker",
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
				Description: "Badge 包裹文字按钮展示未读数。",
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
				Description: "TreeDefaultExpand 初始展开全部层级，并演示选中态（TreeSelected 高亮当前节点）。",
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
				Description: "UploadMultiple + UploadMaxCount 限制数量与类型；UploadOpenDialog 注入文件选择。",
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
				Description: "文件列表由调用方持有：给切片预置初值即回填（antd defaultFileList）。",
				Code:        samples.Extract(demoSrc, "uploadinitial"),
				View:        UploadInitialDemo,
				Page:        "Upload",
			},
			{
				Title:       "固定表头",
				Description: "TableVirtualHeightDIP 固定表头，表体独立滚动。",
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
				Description: "TablePageSize(3) 即分页：页码默认由控件自己保存，TableOnPageChange 监听翻页。",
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
				Description: "TableSelection 与 TablePageSize / TableCurrent 组合。",
				Code:        samples.Extract(demoSrc, "tableselp"),
				View:        TableSelPageDemo,
				Page:        "Table",
			},
			{
				Title:       "走马灯受控页码",
				Description: "CarouselCurrent 把当前页绑定到调用方的 *int（程序切页），CarouselOnChange 报告用户切页。",
				Code:        samples.Extract(demoSrc, "carouselcurrent"),
				View:        CarouselCurrentDemo,
				Page:        "Carousel",
			},
			{
				Title:       "禁用穿梭框",
				Description: "共享选项 Disabled 禁用整个穿梭框（行、搜索框与移动按钮）。",
				Code:        samples.Extract(demoSrc, "transferdisabled"),
				View:        TransferDisabledDemo,
				Page:        "Transfer",
			},
		},
	}
}

// sample:tree
func TreeDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	picked := ui.Local(col, "ant.sample.ant.tree", func() string { return "" })
	col.Children(func() {
		nodes := []ant.TreeNode{
			{Label: "src", Children: []ant.TreeNode{
				{Label: "main.go", Key: "main"},
				{Label: "view.go", Key: "view"},
				{Label: "widgets", Children: []ant.TreeNode{
					{Label: "button.go", Key: "btn"},
					{Label: "input.go", Key: "input"},
				}},
			}},
			{Label: "theme", Children: []ant.TreeNode{
				{Label: "token.go", Key: "token"},
			}},
			{Label: "go.mod", Key: "gomod"},
		}
		ant.Tree(nodes, ant.TreeDefaultExpand(),
			ant.TreeOnSelect(func(key string) { *picked = key }))
		if *picked != "" {
			ant.Tag("已选 "+*picked, ant.TagSuccess())
		}
	})
}

// /sample

// sample:cascader
func CascaderDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	region := ui.Local(col, "ant.sample.ant.cascader", func() []string { return nil })
	col.Children(func() {
		ant.Cascader(region, []ant.CascaderNode{
			{Label: "浙江", Children: []ant.CascaderNode{
				{Label: "杭州"},
				{Label: "宁波"},
			}},
			{Label: "广东", Children: []ant.CascaderNode{{Label: "广州"}}},
		}, ant.Placeholder("请选择地区"))
		if len(*region) > 0 {
			ant.Tag(strings.Join(*region, " / "), ant.TagSuccess())
		}
	})
}

// /sample

// sample:treeselect
func TreeSelectDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	org := ui.Local(col, "ant.sample.ant.treeselect", func() string { return "" })
	col.Children(func() {
		ant.TreeSelect(org, []ant.TreeNode{
			{Label: "研发部", Key: "rd", Children: []ant.TreeNode{
				{Label: "前端组", Key: "fe"},
				{Label: "后端组", Key: "be"},
			}},
			{Label: "产品部", Key: "pm"},
		}, ant.Placeholder("选择部门"))
		if *org != "" {
			ant.Tag("已选择："+*org, ant.TagSuccess())
		}
	})
}

// /sample

// sample:upload
func UploadDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	count := ui.Local(col, "ant.sample.ant.upload", func() int { return 0 })
	files := ui.Local(col, "ant.sample.ant.upload.files", func() []ant.UploadFile { return nil })
	col.Children(func() {
		// 只接受图片与 PDF，最多 3 个（超出部分被忽略）。
		ant.Upload(files, ant.UploadMultiple(),
			ant.UploadAcceptHint("PNG / JPG / PDF"),
			ant.UploadExtensions([]string{"png", "jpg", "pdf"}),
			ant.UploadMaxCount(3),
			ant.UploadOnChange(func(files []ant.UploadFile) { *count = len(files) }))
		if *count > 0 {
			ant.TextMuted("已选择文件（见列表）")
		}
	})
}

// /sample

// sample:transfer
func TransferDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	right := ui.Local(col, "ant.sample.ant.transfer", func() []string { return []string{"b"} })
	col.Children(func() {
		items := []ant.TransferItem{
			{Key: "a", Label: "列表项 A"},
			{Key: "b", Label: "列表项 B"},
			{Key: "c", Label: "列表项 C"},
		}
		ant.Transfer(right, items,
			ant.TransferTitles("候选", "已选"),
			ant.TransferSearchable())
	})
}

// /sample

// sample:carousel
func CarouselDemo() {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(5)))
	col.Children(func() {
		// 箭头 + 圆点 + 3 秒自动播放（系统偏好「减少动态」时自动暂停）。
		ant.Carousel([]func(){
			func() { ant.Title("欢迎使用", ant.H3) },
			func() { ant.Title("第二页", ant.H3) },
			func() { ant.Title("第三页", ant.H3) },
		}, ant.CarouselHeight(24),
			ant.CarouselArrows(),
			ant.CarouselDots(true),
			ant.CarouselAutoplay(3*time.Second))
		// TODO(mygo 1.0): .Gap(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.Row().Style(s.Gap(t.Space(5)), s.Align(s.Center))
		row.Children(func() {
			ant.QRCode("https://github.com/lishuangquan1987/mygo-antdesign", ant.QRCodeSizeDIP(88))
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			info := ui.Column().Style(s.Gap(t.Space(1)))
			info.Children(func() {
				ant.Title("扫码访问项目仓库", ant.H5)
				ant.Paragraph("github.com/lishuangquan1987/mygo-antdesign", ant.TextSecondary())
			})
		})
	})
}

// /sample

// sample:cascaderdisabled
func CascaderDisabledDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	region := ui.Local(col, "ant.sample.ant.dis.cascader", func() []string {
		return []string{"浙江", "杭州"}
	})
	col.Children(func() {
		ant.Cascader(region, []ant.CascaderNode{
			{Label: "浙江", Children: []ant.CascaderNode{
				{Label: "杭州"},
				{Label: "宁波"},
			}},
			{Label: "广东", Children: []ant.CascaderNode{{Label: "广州"}}},
		}, ant.Disabled(true))
	})
}

// /sample

// sample:treeselectdisabled
func TreeSelectDisabledDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	org := ui.Local(col, "ant.sample.ant.dis.treeselect", func() string { return "fe" })
	col.Children(func() {
		ant.TreeSelect(org, []ant.TreeNode{
			{Label: "研发部", Key: "rd", Children: []ant.TreeNode{
				{Label: "前端组", Key: "fe"},
				{Label: "后端组", Key: "be"},
			}},
			{Label: "产品部", Key: "pm"},
		}, ant.Disabled(true))
	})
}

// /sample

// sample:tagstatus
func TagStatusDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Gap(c.Theme().Space(2)), s.Wrap(true))
	row.Children(func() {
		ant.Tag("成功", ant.TagSuccess())
		ant.Tag("警告", ant.TagWarning())
		ant.Tag("错误", ant.TagError())
		ant.Tag("主色", ant.TagPrimary())
	})
}

// /sample

// sample:ratereadonly
func RateReadonlyDemo() {
	// FillWidth 与评分页首个示例对齐（星级左对齐，不居中）。
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	score := ui.Local(col, "ant.sample.ant.ratereadonly", func() int { return 3 })
	col.Children(func() {
		ant.Rating(score, ant.Disabled(true))
	})
}

// /sample

// sample:sliderstep
func SliderStepDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	v := ui.Local(col, "ant.sample.ant.sliderstep", func() float64 { return 30 })
	col.Children(func() {
		// NumberStep：取值按步长吸附；SliderMarks：在滑轨下方标出刻度
		// （吸附与刻度是两件事，需分别声明）。
		ant.Slider(v, ant.NumberStep(10),
			ant.SliderMarks(map[float64]string{0: "0", 30: "30", 100: "100"})).FillWidth()
	})
}

// /sample

// sample:togglegroupdisabled
func ToggleGroupDisabledDemo() {
	col := ui.Column()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	sel := ui.Local(col, "ant.sample.ant.tgdis", func() int { return 1 })
	col.Children(func() {
		ant.ToggleGroup(sel, []string{"左", "中", "右"}, ant.Disabled(true))
	})
}

// /sample

// sample:toggledisabled
func ToggleDisabledDemo() {
	c := ui.Current()
	col := ui.Column()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	on := ui.Local(col, "ant.sample.ant.tgdon", func() bool { return true })
	off := ui.Local(col, "ant.sample.ant.tgdoff", func() bool { return false })
	col.Children(func() {
		// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.Row().Style(s.Gap(c.Theme().Space(2)))
		row.Children(func() {
			ant.Toggle(on, "B", ant.Disabled(true))
			ant.Toggle(off, "I", ant.Disabled(true))
		})
	})
}

// /sample

// sample:colorwell
func ColorWellDemo() {
	col := ui.Column()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	colr := ui.Local(col, "ant.sample.ant.colorwell", func() s.Color { return s.Palette.Accent }) // 初始值取主题主色：暗色 / 切换品牌色时跟随
	col.Children(func() {
		ant.ColorPicker(colr)
	})
}

// /sample

// sample:colorpanel
func ColorPanelDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	colr := ui.Local(col, "ant.sample.ant.colorpanel", func() s.Color { return s.Hex("#722ed1") })
	col.Children(func() {
		// 面板宽度固定（240px），靠左放置：与同页其它示例共用左对齐基准。
		row := ui.Row().Style(s.Width(s.Fill))
		row.Children(func() { ant.ColorPanel(colr) })
	})
}

// /sample

// sample:decimalrange
func DecimalDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	v := ui.Local(col, "ant.sample.ant.decimal", func() string { return "1.50" })
	col.Children(func() {
		ant.DecimalInput(v, ant.DecimalBounds("0", "9.99", "0.01"))
	})
}

// /sample

// sample:tablesort
func TableSortDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		ant.Table(
			[]ant.TableColumn{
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
func QRCodeLongDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Gap(c.Theme().Space(6)), s.Wrap(true), s.Align(s.Center))
	row.Children(func() {
		ant.QRCode("https://ant.design/components/qr-code-cn")
		ant.QRCode("MYGO-ANTDESIGN-2026-QR-CODE-LONG-CONTENT-TEST")
	})
}

// /sample

// sample:tableselect
func TableSelectDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
	sel := ui.Local(col, "ant.sample.ant.tablesel", func() ui.Selection[int] { return ui.Selection[int]{} })
	col.Children(func() {
		ant.Table(
			[]ant.TableColumn{{Title: "部门"}, {Title: "人数", Width: 96}},
			[][]string{{"平台研发", "32"}, {"产品设计", "12"}, {"质量保障", "8"}},
			ant.TableSelection(sel))
		ui.Textf("已选 %d 行", sel.Len()).Style(s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:badgenum
func BadgeNumDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Gap(c.Theme().Space(6)), s.Align(s.Center))
	row.Children(func() {
		ant.Badge(5, func() { ant.Button("收件箱") })
		ant.Badge(0, func() { ant.Button("已完成") })
	})
}

// /sample

// sample:carousel2
func Carousel2Demo() {
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		ant.Carousel([]func(){
			func() { ant.Title("第一页", ant.H4) },
			func() { ant.Title("第二页", ant.H4) },
		})
	})
}

// /sample

// sample:transfer2
func Transfer2Demo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	right := ui.Local(col, "ant.sample.ant.transfer2", func() []string { return nil })
	col.Children(func() {
		ant.Transfer(right, []ant.TransferItem{
			{Key: "x", Label: "候选项 X"},
			{Key: "y", Label: "候选项 Y"},
			{Key: "z", Label: "候选项 Z"},
		})
	})
}

// /sample

// sample:tablesize
func TableSizeDemo() {
	c := ui.Current()
	cols := []ant.TableColumn{{Title: "部门"}, {Title: "人数", Width: 88}}
	rows := [][]string{{"平台研发", "32"}, {"产品设计", "12"}}
	// TODO(mygo 1.0): .Gap(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(3)))
	col.Children(func() {
		ant.Table(cols, rows, ant.TableSize(ant.Small))
		// 不传 TableSize 即默认（中）档。
		ant.Table(cols, rows)
		ant.Table(cols, rows, ant.TableSize(ant.Large))
	})
}

// /sample

// sample:tablebordered
func TableBorderedDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		ant.Table(
			[]ant.TableColumn{{Title: "主机"}, {Title: "状态"}, {Title: "区域", Width: 96}},
			[][]string{{"web-01", "运行中", "华东"}, {"db-02", "已停止", "华北"}},
			ant.TableBordered())
	})
}

// /sample

// sample:treedefault
func TreeDefaultDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TreeSelected 绑定选中节点：点击即高亮（主色浅底 + 主色文字）。
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	sel := ui.Local(col, "ant.sample.tree.selected", func() string { return "fe" })
	col.Children(func() {
		ant.Tree([]ant.TreeNode{
			{Label: "研发中心", Key: "rd", Children: []ant.TreeNode{
				{Label: "前端组", Key: "fe"},
				{Label: "后端组", Key: "be"},
			}},
			{Label: "产品部", Key: "pm"},
		}, ant.TreeDefaultExpand(), ant.TreeSelected(sel))
	})
}

// /sample

// sample:treecontrolled
func TreeControlledDemo() {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(3)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	allOpen := ui.Local(col, "ant.sample.ant.treeopen", func() bool { return false })
	col.Children(func() {
		// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.Row().Style(s.Gap(c.Theme().Space(2)), s.Align(s.Center))
		row.Children(func() {
			ant.Button("展开全部", ant.OnClick(func() { *allOpen = true }))
			ant.Button("折叠全部", ant.OnClick(func() { *allOpen = false }))
		})
		ant.Tree([]ant.TreeNode{
			{Label: "后端服务", Key: "svc", Children: []ant.TreeNode{
				{Label: "网关", Key: "gw", Children: []ant.TreeNode{
					{Label: "鉴权", Key: "auth"},
				}},
				{Label: "缓存", Key: "cache"},
			}},
			{Label: "前端应用", Key: "app", Children: []ant.TreeNode{
				{Label: "Web", Key: "web"},
			}},
		}, ant.TreeAllExpanded(allOpen))
	})
}

// /sample

// sample:uploadmulti
func UploadMultiDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	files := ui.Local(col, "ant.sample.ant.uploadmulti", func() []ant.UploadFile { return nil })
	col.Children(func() {
		ant.Upload(files,
			ant.UploadMultiple(),
			ant.UploadMaxCount(3),
			// AcceptHint 同时充当类型与数量提示（文案由 Locale 的「支持 %s」格式化，
			// 这里不再以「支持」开头），不另传 UploadHint 重复一遍。
			ant.UploadAcceptHint("PNG / JPG，最多 3 张"),
			ant.UploadExtensions([]string{".png", ".jpg"}),
			// UploadOpenDialog：注入文件选择（示例里不打开系统对话框，直接返回示例路径）。
			ant.UploadOpenDialog(func() []string { return []string{"/tmp/demo.png", "/tmp/demo2.png"} }),
		)
	})
}

// /sample

// sample:uploadhint
func UploadHintDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	files := ui.Local(col, "ant.sample.ant.uploadhint", func() []ant.UploadFile { return nil })
	col.Children(func() {
		ant.Upload(files,
			ant.UploadAcceptHint("PDF"),
			ant.UploadExtensions([]string{".pdf"}),
			ant.UploadHint("单个文件不超过 10 MB"),
		)
	})
}

// /sample

// sample:transfersearch
func TransferSearchDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	right := ui.Local(col, "ant.sample.ant.trsearch", func() []string { return []string{"b"} })
	col.Children(func() {
		ant.Transfer(right, []ant.TransferItem{
			{Key: "a", Label: "权限 A"},
			{Key: "b", Label: "权限 B"},
			{Key: "c", Label: "权限 C"},
			{Key: "d", Label: "权限 D"},
		}, ant.TransferSearchable())
	})
}

// /sample

// sample:transfertitles
func TransferTitlesDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	right := ui.Local(col, "ant.sample.ant.trtitles", func() []string { return nil })
	col.Children(func() {
		ant.Transfer(right, []ant.TransferItem{
			{Key: "a", Label: "候选人 A"},
			{Key: "b", Label: "候选人 B"},
		}, ant.TransferTitles("待入职", "已入职"))
	})
}

// /sample

// sample:transferdisabled
func TransferDisabledDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	right := ui.Local(col, "ant.sample.ant.trdisabled", func() []string { return []string{"b"} })
	col.Children(func() {
		// Disabled 禁用整个穿梭框：行、搜索框与移动按钮都不可操作（antd disabled）。
		ant.Transfer(right, []ant.TransferItem{
			{Key: "a", Label: "选项 A"},
			{Key: "b", Label: "选项 B"},
			{Key: "c", Label: "选项 C"},
		}, ant.Disabled(true), ant.TransferSearchable())
	})
}

// /sample

// sample:uploadinitial
func UploadInitialDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// 文件列表由调用方持有：预置初始值只需给切片一个初值（antd defaultFileList）。
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	files := ui.Local(col, "ant.sample.ant.uploadinitial", func() []ant.UploadFile {
		return []ant.UploadFile{{Name: "设计规范.pdf"}, {Name: "封面图.png"}}
	})
	col.Children(func() {
		ant.Upload(files,
			ant.UploadHint("拖拽或点击继续添加"),
		)
	})
}

// /sample

// sample:tablefixed
func TableFixedDemo() {
	c := ui.Current()
	cols := []ant.TableColumn{{Title: "工单号", Width: 120}, {Title: "标题"}, {Title: "状态", Width: 88}}
	rows := make([][]string, 0, 20)
	for i := 0; i < 20; i++ {
		rows = append(rows, []string{
			fmt.Sprintf("SO-%03d", i+1),
			fmt.Sprintf("第 %d 条工单内容", i+1),
			"处理中",
		})
	}
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		// 表体高度至少 3 行：40px 比一行还矮，首行文字会被表体视口裁掉半行。
		ant.Table(cols, rows, ant.TableVirtualHeightDIP(c.Theme().Space(30)))
	})
}

// /sample

// sample:uploadpicture
func UploadPictureDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	files := ui.Local(col, "ant.sample.ant.uploadpicture", func() []ant.UploadFile {
		return []ant.UploadFile{{Name: "封面.png"}, {Name: "详情.jpg"}}
	})
	col.Children(func() {
		ant.Upload(files,
			ant.UploadPictureCard(),
			ant.UploadMultiple(),
			ant.UploadAcceptHint("图片"),
			ant.UploadExtensions([]string{".png", ".jpg"}),
		)
	})
}

// /sample

// sample:tableempty
func TableEmptyDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		ant.Table(
			[]ant.TableColumn{{Title: "主机"}, {Title: "状态"}, {Title: "区域", Width: 96}},
			nil,
			ant.TableEmpty("没有符合条件的记录，试试清除筛选"))
	})
}

// /sample

// sample:tablepage
func TablePageDemo() {
	cols := []ant.TableColumn{{Title: "工单", Width: 110}, {Title: "标题"}, {Title: "状态", Width: 84}}
	rows := make([][]string, 0, 8)
	for i := 0; i < 8; i++ {
		rows = append(rows, []string{
			fmt.Sprintf("SO-%03d", i+1),
			fmt.Sprintf("第 %d 条工单", i+1),
			"处理中",
		})
	}
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		// 只传 TablePageSize 即分页：当前页由控件自己保存，调用方无需声明页码状态
		// （需要程序控制页码时再传 TableCurrent 绑定）。
		ant.Table(cols, rows, ant.TablePageSize(3),
			ant.TableOnPageChange(func(p int) { ant.Message(fmt.Sprintf("翻到第 %d 页", p)) }))
	})
}

// /sample

// sample:tabletree
func TableTreeDemo() {
	c := ui.Current()
	cols := []ant.TableColumn{{Title: "名称"}, {Title: "大小", Width: 90, Align: s.End}}
	rows := [][]string{
		{"src", ""},
		{"  main.go", "4.2 KB"},
		{"  ant.go", "1.8 KB"},
		{"docs", ""},
		{"  README.md", "2.1 KB"},
	}
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		ant.Table(cols, rows, ant.TableRender(func(row, col int) ui.Element {
			c := ui.Current()
			if col != 0 {
				// TODO(mygo 1.0): .FontSize(c.Theme().FontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				return ui.Text(rows[row][col]).Style(s.TextColor(s.Palette.Text), s.FontSize(c.Theme().FontSize))
			}
			isBranch := rows[row][1] == ""
			name := strings.TrimLeft(rows[row][0], " ")
			indent := len(rows[row][0]) - len(name)
			// TODO(mygo 1.0): .Gap(c.Theme().Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			box := ui.Row().Style(s.Align(s.Center), s.Gap(c.Theme().Space(1)))
			// 子项按层级缩进（每级 24px），父项留出箭头位让名称左边缘对齐。
			if indent > 0 {
				// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
				box.Padding(0, 0, 0, c.Theme().Space(6))
			} else {
				// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
				box.Padding(0, 0, 0, c.Theme().Space(0.5))
			}
			box.Children(func() {
				if isBranch {
					ant.Icon(ant.Down, ant.IconSizeDIP(c.Theme().Space(3)), ant.IconColor(s.Palette.TextMuted))
				}
				// TODO(mygo 1.0): .FontSize(c.Theme().FontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(name).Style(s.TextColor(s.Palette.Text), s.FontSize(c.Theme().FontSize))
			})
			return box
		}))
	})
}

// /sample

// sample:tablealign
func TableAlignDemo() {
	cols := []ant.TableColumn{
		{Title: "部门"},
		{Title: "人数", Width: 80, Align: s.End},
		{Title: "预算(万)", Width: 100, Align: s.End},
	}
	rows := [][]string{
		{"平台研发", "32", "128.5"},
		{"产品设计", "12", "46.0"},
		{"质量保障", "8", "31.2"},
	}
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		ant.Table(cols, rows)
	})
}

// /sample

// sample:tablesummary
func TableSummaryDemo() {
	c := ui.Current()
	cols := []ant.TableColumn{{Title: "项目"}, {Title: "金额", Width: 96, Align: s.End}}
	rows := [][]string{
		{"服务器", "12,800"},
		{"带宽", "3,600"},
		{"存储", "1,200"},
	}
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		ant.Table(cols, rows, ant.TableSummary(func() {
			row := ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween))
			row.Children(func() {
				// TODO(mygo 1.0): .FontSize(c.Theme().FontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("合计").Style(s.TextColor(s.Palette.Text), s.FontWeight(600), s.FontSize(c.Theme().FontSize))
				// TODO(mygo 1.0): .FontSize(c.Theme().FontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("17,600").Style(s.TextColor(s.Palette.Text), s.FontWeight(600), s.FontSize(c.Theme().FontSize))
			})
		}))
	})
}

// /sample

// sample:tableselp
func TableSelPageDemo() {
	c := ui.Current()
	cols := []ant.TableColumn{{Title: "成员"}, {Title: "角色", Width: 96}, {Title: "状态", Width: 84}}
	rows := make([][]string, 0, 7)
	for i := 0; i < 7; i++ {
		rows = append(rows, []string{
			fmt.Sprintf("成员 %d", i+1),
			"开发者",
			"在职",
		})
	}
	// TODO(mygo 1.0): .Gap(c.Theme().Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(c.Theme().Space(1)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	// TODO(mygo 1.0): ui.Selection is gone: a multiple selection is a *ui.Set[K] (ui.NewSet[K]()) given to the collection's .SelectMany, one row a *ui.Signal[K] given to .Select
	sel := ui.Local(col, "ant.sample.ant.tableselp.sel", func() ui.Selection[int] { return ui.Selection[int]{} })
	page := ui.Local(col, "ant.sample.ant.tableselp.page", func() int { return 1 })
	col.Children(func() {
		ant.Table(cols, rows,
			ant.TableSelection(sel),
			ant.TablePageSize(3), ant.TableCurrent(page))
		ui.Textf("已选 %d 人", sel.Len()).Style(s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:carouselcurrent
func CarouselCurrentDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	cur := ui.Local(col, "ant.sample.ant.carouselcur", func() int { return 0 })
	pages := []func(){
		func() { ant.Title("第一页", ant.H4) },
		func() { ant.Title("第二页", ant.H4) },
		func() { ant.Title("第三页", ant.H4) },
	}
	col.Children(func() {
		// 页码由调用方持有：按钮直接改 *cur 即可切页；CarouselOnChange 报告用户切页。
		// 已在首页 / 末页时对应按钮置灰，避免点了没有反应。
		prev := []ant.ControlOption{ant.OnClick(func() {
			if *cur > 0 {
				*cur--
			}
		})}
		if *cur == 0 {
			prev = append(prev, ant.Disabled(true))
		}
		next := []ant.ControlOption{ant.OnClick(func() {
			if *cur < len(pages)-1 {
				*cur++
			}
		})}
		if *cur == len(pages)-1 {
			next = append(next, ant.Disabled(true))
		}
		// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(c.Theme().Space(2))).Children(func() {
			ant.Button("上一页", prev...)
			ant.Button("下一页", next...)
		})
		ant.Carousel(pages, ant.CarouselCurrent(cur), ant.CarouselHeight(16),
			ant.CarouselOnChange(func(i int) { ant.Message(fmt.Sprintf("切到第 %d 页", i+1)) }))
	})
}

// /sample
