// Package extrademo 提供缺口控件（extra 包）的示例。
package extrademo

import (
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	samples "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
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
				Description: "Tree 分支展开/折叠，叶子与分支点击选中；TreeTitleRender 在标题后追加弱色节点 Key。",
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
				Description: "TreeSelect 可搜索/选择部门；勾选入口用 TreeSelectTreeTitleRender 在标题后追加 Key，并展示策略摘要与树外观透传。",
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
				Description: "预置「设计规范.pdf」让 UploadItemRender 自定义行（行首「自定义行」）与 UploadListExtra 文件名后「已选」标记首屏可见；仅接受 PNG / JPG / PDF，最多 3 个，可继续点击选择或拖入，列表可移除。",
				Code:        samples.Extract(demoSrc, "upload"),
				View:        UploadDemo,
			},
			{
				Title:       "穿梭框",
				Description: "Transfer 点击行选中，▶ 移入右列、◀ 移回；行级 Disabled 不可选、全选会跳过它。",
				Code:        samples.Extract(demoSrc, "transfer"),
				View:        TransferDemo,
			},
			{
				Title:       "走马灯与二维码",
				Description: "Carousel 指示点切换页面；QRCode 默认深色码配浅底。",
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
				Description: "Slider 按 step 吸附并显示刻度；下方读数随拖动实时更新。",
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
				Title:       "取色块三档尺寸",
				Description: "ColorPicker 触发器的 Small / Middle / Large 三档：色块 16 / 24 / 32px，描边随档位变化。",
				Code:        samples.Extract(demoSrc, "colorpickersize"),
				View:        ColorPickerSizeDemo,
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
				Description: "TableColumn.Sortable 点击表头切换升序 / 降序，第三次点击取消排序。",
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
				Description: "TableSize：Small 8×8、显式 Middle 12×8；不传为默认 16×16。",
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
				Description: "UploadMultiple + UploadMaxCount 限制数量与类型；超出部分经 UploadOnReject 报告，UploadOpenDialog 注入文件选择。",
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
				Title:       "上传状态",
				Description: "UploadFile.Status 驱动行内状态：UploadUploading + Percent 进度、UploadError + Error 错误、UploadDone 完成。",
				Code:        samples.Extract(demoSrc, "uploadstatus"),
				View:        UploadStatusDemo,
				Page:        "Upload",
			},
			{
				Title:       "禁用上传",
				Description: "UploadDisabled 禁用拖放区与已有文件行的全部操作；已选文件保持可见。",
				Code:        samples.Extract(demoSrc, "uploaddisabled"),
				View:        UploadDisabledDemo,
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
				Description: "TableExpandable：按 children 展开/收起子行并逐级缩进（expanded=nil 自管），并与 TablePageSize(2) 组合：按顶层行分页，后代跟随所属顶层行（本示例 4 个顶层行、2 页）。点击「名称」表头体验树形递归排序：每层兄弟独立比较、父→子树前序显示、后代随所属顶层行整页归属。箭头朗读名走 TableExpand/TableCollapse。",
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
				Description: "CarouselCurrent 把当前页绑定到调用方的 *ui.Signal[int]（程序切页），CarouselOnChange 报告用户切页。",
				Code:        samples.Extract(demoSrc, "carouselcurrent"),
				View:        CarouselCurrentDemo,
				Page:        "Carousel",
			},
			{
				Title:       "二维码状态与配色",
				Description: "QRCodeStatus 展示过期 / 已扫描 / 加载中；QRCodeOnRefresh 触发刷新，QRCodeColor / QRCodeBgColor 定制码点与底色，QRCodeBordered(false) 为无边框形态；QRCodeErrorLevel 切换 L/M/Q/H 纠错级别，QRCodeIcon / QRCodeIconSizeDIP 在中心挖空并绘制24px位图图标。",
				Code:        samples.Extract(demoSrc, "qrcodeoptions"),
				View:        QRCodeOptionsDemo,
				Page:        "QRCode",
			},
			{
				Title:       "禁用穿梭框",
				Description: "共享选项 Disabled 禁用整个穿梭框（行、搜索框与移动按钮）。",
				Code:        samples.Extract(demoSrc, "transferdisabled"),
				View:        TransferDisabledDemo,
				Page:        "Transfer",
			},
			{
				Title:       "受控展开集合",
				Description: "TreeExpanded 把逐节点展开状态交给调用方的 ui.Set[string]：按钮增删分支，用户点击分支也会写回集合。",
				Code:        samples.Extract(demoSrc, "treeexpanded"),
				View:        TreeExpandedDemo,
				Page:        "Tree",
			},
			{
				Title:       "级联选择三档尺寸",
				Description: "Cascader 触发器的 Small / Middle / Large 三档尺寸；默认 Middle。",
				Code:        samples.Extract(demoSrc, "cascadersize"),
				View:        CascaderSizeDemo,
			},
			{
				Title:       "树形下拉三档尺寸",
				Description: "TreeSelect 触发器的 Small / Middle / Large 三档尺寸；默认 Middle。",
				Code:        samples.Extract(demoSrc, "treeselectsize"),
				View:        TreeSelectSizeDemo,
			},
			{
				Title:       "固定列与横向滚动",
				Description: "TableColumn.Fixed 左右固定列配合 TableScrollXDIP：中间列横向滚动，固定列保留底色与边缘阴影。",
				Code:        samples.Extract(demoSrc, "tablefixedcols"),
				View:        TableFixedColumnsDemo,
				Page:        "Table",
			},
		},
	}
}

// sample:tree
func TreeDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	picked := ui.NewSignal("")
	checked := ui.NewSet("main", "btn")
	checkedCount := ui.NewSignal(checked.PeekLen())
	col.Children(func() {
		nodes := []ant.TreeNode{
			{Label: "src", Icon: ant.Folder, Children: []ant.TreeNode{
				{Label: "main.go", Key: "main"},
				{Label: "view.go", Key: "view"},
				{Label: "widgets", Children: []ant.TreeNode{
					{Label: "button.go", Key: "btn"},
					{Label: "input.go", Key: "input", Disabled: true},
				}},
			}},
			{Label: "theme", Icon: ant.Folder, Children: []ant.TreeNode{
				{Label: "token.go", Key: "token"},
			}},
			{Label: "go.mod", Key: "gomod"},
		}
		ant.Tree(nodes, ant.TreeDefaultExpand(),
			ant.TreeShowLine(), ant.TreeBlockNode(), ant.TreeSwitcherIcon(nil), ant.TreeLeafIcon(ant.File),
			// 自定义标题内容：Label 为主，叶子/节点 Key 以弱色小字跟随；Icon 仍由 Tree 渲染在前面。
			ant.TreeTitleRender(func(n ant.TreeNode) ui.Element {
				return ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Text(n.Label).Style(s.FontSize(14), s.TextColor(s.Palette.Text), s.SingleLine(true))
					if n.Key != "" {
						ui.Text(n.Key).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
					}
				})
			}),
			ant.TreeCheckable(), ant.TreeChecked(checked), ant.TreeCheckStrictly(false),
			ant.TreeOnCheck(func(checkedKeys, halfChecked []string) { checkedCount.Set(len(checkedKeys)) }),
			ant.TreeOnSelect(func(key string) { picked.Set(key) }))
		ui.Dynamic(func() {
			if key := picked.Get(); key != "" {
				ant.Tag("已选 "+key, ant.TagSuccess())
			}
		})
		ui.Dynamic(func() {
			ant.Tag(fmt.Sprintf("已勾选 %d 项", checkedCount.Get()), ant.TagPrimary())
		})
	})
}

// /sample

// sample:uploadstatus
func UploadStatusDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	files := ui.NewSignalFunc([]ant.UploadFile{
		{Name: "报告.pdf", Path: "/tmp/report.pdf", Status: ant.UploadUploading, Percent: 45},
		{Name: "失败.zip", Path: "/tmp/failed.zip", Status: ant.UploadError, Error: "网络中断"},
		{Name: "已完成.pdf", Path: "/tmp/done.pdf"},
	}, slices.Equal)
	col.Children(func() {
		ant.Upload(files,
			ant.UploadOnPreview(nil), ant.UploadOnDownload(nil),
			ant.UploadShowPreviewIcon(false), ant.UploadShowDownloadIcon(false))
	})
}

// /sample

// sample:uploaddisabled
func UploadDisabledDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	files := ui.NewSignalFunc([]ant.UploadFile{{Name: "设计规范.pdf", Path: "/tmp/spec.pdf"}}, slices.Equal)
	col.Children(func() {
		ant.Upload(files, ant.UploadDisabled())
	})
}

// /sample

// sample:qrcodeoptions
func QRCodeOptionsDemo() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(5)), s.Wrap(true), s.Align(s.End))
	row.Children(func() {
		ant.QRCode("https://ant.design", ant.QRCodeSizeDIP(112),
			ant.QRCodeStatus(ant.QRCodeExpired),
			ant.QRCodeOnRefresh(func() { ant.Message("已刷新二维码") }))
		ant.QRCode("https://ant.design", ant.QRCodeSizeDIP(112),
			ant.QRCodeStatus(ant.QRCodeScanned))
		ant.QRCode("https://ant.design", ant.QRCodeSizeDIP(112),
			ant.QRCodeStatus(ant.QRCodeLoading))
		ant.QRCode("https://ant.design", ant.QRCodeSizeDIP(112),
			ant.QRCodeColor(s.Hex("#cf1322")), ant.QRCodeBgColor(s.Hex("#e6f4ff")))
		ant.QRCode("https://ant.design", ant.QRCodeSizeDIP(112),
			ant.QRCodeBordered(false))
		ui.Column().Style(s.Align(s.Center), s.Gap(t.Space(1))).Children(func() {
			ant.QRCode("https://ant.design", ant.QRCodeSizeDIP(112),
				ant.QRCodeErrorLevel(ant.QRCodeErrorHigh))
			ui.Text("纠错 H").Style(s.FontSize(t.FontSize), s.TextColor(s.Palette.TextMuted))
		})
		logo := image.NewRGBA(image.Rect(0, 0, 16, 16))
		for y := 0; y < 16; y++ {
			for x := 0; x < 16; x++ {
				logo.SetRGBA(x, y, color.RGBA{R: 255, G: 136, B: 0, A: 255})
			}
		}
		ui.Column().Style(s.Align(s.Center), s.Gap(t.Space(1))).Children(func() {
			ant.QRCode("https://ant.design", ant.QRCodeSizeDIP(112),
				ant.QRCodeErrorLevel(ant.QRCodeErrorQuartile),
				ant.QRCodeIcon(ui.NewBitmap(logo)),
				ant.QRCodeIconSizeDIP(24))
			ui.Text("图标 24 · 纠错 Q").Style(s.FontSize(t.FontSize), s.TextColor(s.Palette.TextMuted))
		})
	})
}

// /sample

// sample:cascader
func CascaderDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	region := ui.NewSignalFunc([]string(nil), slices.Equal)
	col.Children(func() {
		ant.Cascader(region, []ant.CascaderNode{
			{Label: "浙江", Children: []ant.CascaderNode{
				{Label: "杭州"},
				{Label: "宁波"},
			}},
			{Label: "广东", Children: []ant.CascaderNode{{Label: "广州"}}},
		}, ant.Placeholder("请选择地区"))
		ui.Dynamic(func() {
			if path := region.Get(); len(path) > 0 {
				ant.Tag(strings.Join(path, " / "), ant.TagSuccess())
			}
		})
	})
}

// /sample

// sample:treeselect
func TreeSelectDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	org := ui.NewSignal("")
	depts := ui.NewSet("fe", "be")
	nodes := []ant.TreeNode{
		{Label: "研发部", Key: "rd", Children: []ant.TreeNode{
			{Label: "前端组", Key: "fe"},
			{Label: "后端组", Key: "be"},
		}},
		{Label: "产品部", Key: "pm"},
	}
	col.Children(func() {
		// ShowSearch：触发器可直接键入过滤（默认按 Label 子串、大小写不敏感），
		// Enter 只提交当前高亮命中；TreeNodeFilterProp 可切 "key"，
		// FilterTreeNode 可传自定义谓词（nil 回落 prop 规则）。
		ant.TreeSelect(org, nodes, ant.Placeholder("搜索或选择部门"),
			ant.TreeSelectShowSearch(),
			ant.TreeSelectTreeNodeFilterProp("label"),
			ant.TreeSelectFilterTreeNode(nil))
		ui.Dynamic(func() {
			if v := org.Get(); v != "" {
				ant.Tag("已选择："+v, ant.TagSuccess())
			}
		})
		ant.TreeSelectChecked(depts, nodes, ant.Placeholder("勾选部门（可多选）"),
			ant.TreeSelectCheckStrictly(false), ant.AllowClear(),
			// 勾选摘要只显示父级（研发部），树外观透传开关：连接线、整块节点、
			// 默认展开全部并替换展开/折叠箭头。
			ant.TreeSelectShowCheckedStrategy(ant.TreeSelectShowParent),
			ant.TreeSelectTreeLine(), ant.TreeSelectTreeBlockNode(),
			ant.TreeSelectTreeDefaultExpandAll(),
			// 仅树行标题替换；触发器/勾选摘要仍用 Label（研发部）。
			ant.TreeSelectTreeTitleRender(func(n ant.TreeNode) ui.Element {
				return ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Text(n.Label).Style(s.TextColor(s.Palette.Text), s.SingleLine(true))
					if n.Key != "" {
						ui.Text(n.Key).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
					}
				})
			}),
			ant.TreeSelectTreeSwitcherIcon(func(expanded bool) ui.Element {
				if expanded {
					return ant.Icon(ant.Down, ant.IconSizeDIP(12))
				}
				return ant.Icon(ant.Right, ant.IconSizeDIP(12))
			}),
		)
	})
}

// /sample

// sample:upload
func UploadDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	// 首屏预置 1 个已完成文件，让 UploadItemRender 的「自定义行」标记立即可见；
	// count 初值与 files 一致，之后由 OnChange 随文件增删更新。
	count := ui.NewSignal(1)
	files := ui.NewSignalFunc([]ant.UploadFile{{Name: "设计规范.pdf", Path: "/tmp/spec.pdf"}}, slices.Equal)
	col.Children(func() {
		// 只接受图片与 PDF，最多 3 个（超出部分被忽略）；预置文件已占 1 个名额。
		ant.Upload(files, ant.UploadMultiple(),
			ant.UploadAcceptHint("PNG / JPG / PDF"),
			ant.UploadExtensions([]string{"png", "jpg", "pdf"}),
			ant.UploadMaxCount(3),
			// UploadItemRender 包装已构建的列表行：在 origin 前加自定义标记，
			// origin 内的移除按钮与键盘/动画保持不变。
			ant.UploadItemRender(func(origin ui.Element, file ant.UploadFile, files []ant.UploadFile) ui.Element {
				return ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					// 行内与 origin 并排：Tag 不参与收缩，避免文字被压成省略号。
					ant.Tag("自定义行", ant.TagPrimary()).Style(s.Shrink(0))
				})
			}),
			// UploadListExtra 在文件名之后、操作按钮之前追加每文件节点；图片卡片不调用。
			ant.UploadListExtra(func(file ant.UploadFile) ui.Element {
				return ant.Tag("已选", ant.TagSuccess()).Style(s.Shrink(0))
			}),
			// UploadIconRender 替换文本行/卡片图标槽（返回零值回落默认 File）；图标尺寸/颜色由调用方负责。
			ant.UploadIconRender(func(file ant.UploadFile, pictureCard bool) ui.Element {
				return ant.Icon(ant.File, ant.IconSizeDIP(16), ant.IconColor(s.Palette.Accent))
			}),
			ant.UploadOnChange(func(files []ant.UploadFile) { count.Set(len(files)) }))
		ui.Dynamic(func() {
			if count.Get() > 0 {
				ant.TextMuted(fmt.Sprintf("已选 %d / 3 个文件：行首「自定义行」由 UploadItemRender 添加，文件名后「已选」由 UploadListExtra 添加，可继续添加或移除", count.Get()))
			}
		})
	})
}

// /sample

// sample:transfer
func TransferDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	right := ui.NewSignalFunc([]string{"b"}, slices.Equal)
	col.Children(func() {
		items := []ant.TransferItem{
			{Key: "a", Label: "列表项 A"},
			{Key: "b", Label: "列表项 B"},
			{Key: "c", Label: "列表项 C"},
			{Key: "d", Label: "列表项 D（禁用）", Disabled: true},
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
	t := ui.Untrack(c.Theme)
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
		row := ui.Row().Style(s.Gap(t.Space(5)), s.Align(s.Center))
		row.Children(func() {
			ant.QRCode("https://github.com/lishuangquan1987/mygo-antdesign", ant.QRCodeSizeDIP(88))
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
	region := ui.NewSignalFunc([]string{"浙江", "杭州"}, slices.Equal)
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
	org := ui.NewSignal("fe")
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
	row := ui.Row().Style(s.Gap(ui.Untrack(c.Theme).Space(2)), s.Wrap(true))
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
	score := ui.NewSignal(3)
	col.Children(func() {
		ant.Rating(score, ant.Disabled(true))
	})
}

// /sample

// sample:sliderstep
func SliderStepDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(1)))
	v := ui.NewSignal(30.0)
	col.Children(func() {
		// NumberStep：取值按步长吸附；SliderMarks：在滑轨下方标出刻度
		// （吸附与刻度是两件事，需分别声明）。
		ant.Slider(v, ant.NumberStep(10),
			ant.SliderMarks(map[float64]string{0: "0", 30: "30", 100: "100"})).Style(s.Width(s.Fill))
		ui.Textf("当前值：%v", v).Style(s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:togglegroupdisabled
func ToggleGroupDisabledDemo() {
	col := ui.Column()
	sel := ui.NewSignal(1)
	col.Children(func() {
		ant.ToggleGroup(sel, []string{"左", "中", "右"}, ant.Disabled(true))
	})
}

// /sample

// sample:toggledisabled
func ToggleDisabledDemo() {
	c := ui.Current()
	col := ui.Column()
	on := ui.NewSignal(true)
	off := ui.NewSignal(false)
	col.Children(func() {
		row := ui.Row().Style(s.Gap(ui.Untrack(c.Theme).Space(2)))
		row.Children(func() {
			ant.Toggle(on, "B", ant.Disabled(true))
			ant.Toggle(off, "I", ant.Disabled(true))
		})
	})
}

// /sample

// sample:colorpickersize
func ColorPickerSizeDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(2)))
	small := ui.NewSignal(s.Palette.Accent)
	middle := ui.NewSignal(s.Palette.Accent)
	large := ui.NewSignal(s.Palette.Accent)
	col.Children(func() {
		ant.ColorPicker(small, ant.Size(ant.Small))
		ant.ColorPicker(middle)
		ant.ColorPicker(large, ant.Size(ant.Large))
	})
}

// /sample

// sample:cascadersize
func CascaderSizeDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(2)))
	small := ui.NewSignalFunc([]string(nil), slices.Equal)
	middle := ui.NewSignalFunc([]string(nil), slices.Equal)
	large := ui.NewSignalFunc([]string(nil), slices.Equal)
	nodes := []ant.CascaderNode{
		{Label: "浙江", Children: []ant.CascaderNode{{Label: "杭州"}, {Label: "宁波"}}},
		{Label: "广东", Children: []ant.CascaderNode{{Label: "广州"}}},
	}
	col.Children(func() {
		ant.Cascader(small, nodes, ant.Size(ant.Small), ant.Placeholder("小号"))
		ant.Cascader(middle, nodes, ant.Placeholder("中号"))
		ant.Cascader(large, nodes, ant.Size(ant.Large), ant.Placeholder("大号"))
	})
}

// /sample

// sample:treeselectsize
func TreeSelectSizeDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(2)))
	small := ui.NewSignal("")
	middle := ui.NewSignal("")
	large := ui.NewSignal("")
	nodes := []ant.TreeNode{
		{Label: "研发部", Key: "rd", Children: []ant.TreeNode{{Label: "前端组", Key: "fe"}, {Label: "后端组", Key: "be"}}},
		{Label: "产品部", Key: "pm"},
	}
	col.Children(func() {
		ant.TreeSelect(small, nodes, ant.Size(ant.Small), ant.Placeholder("小号"))
		ant.TreeSelect(middle, nodes, ant.Placeholder("中号"))
		ant.TreeSelect(large, nodes, ant.Size(ant.Large), ant.Placeholder("大号"))
	})
}

// /sample

// sample:colorpanel
func ColorPanelDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	colr := ui.NewSignal(s.Hex("#722ed1"))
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
	v := ui.NewSignal("1.50")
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
	row := ui.Row().Style(s.Gap(ui.Untrack(c.Theme).Space(6)), s.Wrap(true), s.Align(s.Center))
	row.Children(func() {
		ant.QRCode("https://ant.design/components/qr-code-cn")
		ant.QRCode("MYGO-ANTDESIGN-2026-QR-CODE-LONG-CONTENT-TEST")
	})
}

// /sample

// sample:tableselect
func TableSelectDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	sel := ui.NewSet[int]()
	col.Children(func() {
		ant.Table(
			[]ant.TableColumn{{Title: "部门"}, {Title: "人数", Width: 96}},
			[][]string{{"平台研发", "32"}, {"产品设计", "12"}, {"质量保障", "8"}},
			ant.TableSelection(sel))
		ui.Text(func() string { return fmt.Sprintf("已选 %d 行", sel.Len()) }).Style(s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:badgenum
func BadgeNumDemo() {
	c := ui.Current()
	row := ui.Row().Style(s.Gap(ui.Untrack(c.Theme).Space(6)), s.Align(s.Center))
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
	right := ui.NewSignalFunc([]string(nil), slices.Equal)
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
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(3)))
	col.Children(func() {
		ant.Table(cols, rows, ant.TableSize(ant.Small))
		// 不传 TableSize 即 antd 的默认档（16×16）。
		ant.Table(cols, rows)
		// 显式 Middle 对应 antd 的 middle（12×8）；Large 与默认同为 16×16。
		ant.Table(cols, rows, ant.TableSize(ant.Middle))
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
	// TreeSelected 绑定选中节点：点击即高亮（主色浅底 + 正文色文字）。
	sel := ui.NewSignal("fe")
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
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(3)))
	allOpen := ui.NewSignal(false)
	col.Children(func() {
		row := ui.Row().Style(s.Gap(ui.Untrack(c.Theme).Space(2)), s.Align(s.Center))
		row.Children(func() {
			ant.Button("展开全部", ant.OnClick(func() { allOpen.Set(true) }))
			ant.Button("折叠全部", ant.OnClick(func() { allOpen.Set(false) }))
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
	files := ui.NewSignalFunc([]ant.UploadFile(nil), slices.Equal)
	col.Children(func() {
		ant.Upload(files,
			ant.UploadMultiple(),
			ant.UploadMaxCount(3),
			// AcceptHint 同时充当类型与数量提示（文案由 Locale 的「支持 %s」格式化，
			// 这里不再以「支持」开头），不另传 UploadHint 重复一遍。
			ant.UploadAcceptHint("PNG / JPG，最多 3 张"),
			ant.UploadExtensions([]string{".png", ".jpg"}),
			ant.UploadOnReject(func(rejected []ant.UploadFile) {
				ant.Message(fmt.Sprintf("超出数量限制，忽略 %d 个文件", len(rejected)))
			}),
			// UploadOpenDialog：注入文件选择（示例里不打开系统对话框，直接返回示例路径）。
			ant.UploadOpenDialog(func() []string { return []string{"/tmp/demo.png", "/tmp/demo2.png"} }),
		)
	})
}

// /sample

// sample:uploadhint
func UploadHintDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	files := ui.NewSignalFunc([]ant.UploadFile(nil), slices.Equal)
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
	right := ui.NewSignalFunc([]string{"b"}, slices.Equal)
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
	right := ui.NewSignalFunc([]string(nil), slices.Equal)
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
	right := ui.NewSignalFunc([]string{"b"}, slices.Equal)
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
	files := ui.NewSignalFunc([]ant.UploadFile{{Name: "设计规范.pdf"}, {Name: "封面图.png"}}, slices.Equal)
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
		// 表体高度约 3.5 行（192px，随密度缩放），表头固定、表体独立滚动。
		ant.Table(cols, rows, ant.TableVirtualHeightDIP(ui.Untrack(c.Theme).Space(48)))
	})
}

// /sample

// sample:uploadpicture
func UploadPictureDemo() {
	col := ui.Column().Style(s.Width(s.Fill))
	files := ui.NewSignalFunc([]ant.UploadFile{{Name: "封面.png"}, {Name: "详情.jpg"}}, slices.Equal)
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

// sample:tablefixedcols
func TableFixedColumnsDemo() {
	cols := []ant.TableColumn{
		{Title: "工单号", Width: 104, Fixed: ant.TableFixedLeft},
		{Title: "标题", Width: 152, Fixed: ant.TableFixedLeft},
		{Title: "负责人", Width: 92},
		{Title: "进度", Width: 84},
		{Title: "优先级", Width: 86},
		{Title: "更新时间", Width: 134},
		{Title: "状态", Width: 96, Fixed: ant.TableFixedRight},
	}
	rows := [][]string{
		{"SO-2401", "产线设备巡检", "张敏", "80%", "高", "2026-12-28 09:30", "处理中"},
		{"SO-2402", "入库单复核", "李雷", "100%", "中", "2026-12-28 10:12", "已完成"},
		{"SO-2403", "库存盘点差异", "韩梅", "45%", "高", "2026-12-28 11:05", "处理中"},
		{"SO-2404", "供应商对账", "王芳", "60%", "低", "2026-12-28 13:40", "待审核"},
		{"SO-2405", "设备保养排期", "赵强", "20%", "中", "2026-12-28 15:20", "处理中"},
	}
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		// 左两列与右一列固定；中间四列在横向轨道中滚动，边缘阴影提示可滚方向。
		ant.Table(cols, rows, ant.TableScrollXDIP(680))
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
	cols := []ant.TableColumn{{Title: "名称", Sortable: true}, {Title: "大小", Width: 90, Align: s.End}}
	rows := [][]string{
		{"src", ""},
		{"main.go", "4.2 KB"},
		{"ant.go", "1.8 KB"},
		{"docs", ""},
		{"README.md", "2.1 KB"},
		{"assets", ""},
		{"logo.svg", "0.8 KB"},
		{"tests", ""},
		{"smoke_test.go", "1.2 KB"},
	}
	col := ui.Column().Style(s.Width(s.Fill))
	col.Children(func() {
		// children 返回每行的直接子行下标：展开/收起与层级缩进由 Table 负责，
		// expanded 传 nil 即由控件自管展开集合。与 TablePageSize(2) 组合时
		// 按顶层行分页（src/docs 在第1页，assets/tests 在第2页），展开后的
		// 后代与所属顶层行留在同一页。
		ant.Table(cols, rows, ant.TableExpandable(func(row int) []int {
			switch row {
			case 0:
				return []int{1, 2}
			case 3:
				return []int{4}
			case 5:
				return []int{6}
			case 7:
				return []int{8}
			}
			return nil
		}, nil), ant.TablePageSize(2))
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
				ui.Text("合计").Style(s.TextColor(s.Palette.Text), s.FontWeight(600), s.FontSize(ui.Untrack(c.Theme).FontSize))
				ui.Text("17,600").Style(s.TextColor(s.Palette.Text), s.FontWeight(600), s.FontSize(ui.Untrack(c.Theme).FontSize))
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
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(ui.Untrack(c.Theme).Space(1)))
	sel := ui.NewSet[int]()
	page := ui.NewSignal(1)
	col.Children(func() {
		ant.Table(cols, rows,
			ant.TableSelection(sel),
			ant.TablePageSize(3), ant.TableCurrent(page))
		ui.Text(func() string { return fmt.Sprintf("已选 %d 人", sel.Len()) }).Style(s.TextColor(s.Palette.TextMuted))
	})
}

// /sample

// sample:carouselcurrent
func CarouselCurrentDemo() {
	c := ui.Current()
	col := ui.Column().Style(s.Width(s.Fill))
	cur := ui.NewSignal(0)
	pages := []func(){
		func() { ant.Title("第一页", ant.H4) },
		func() { ant.Title("第二页", ant.H4) },
		func() { ant.Title("第三页", ant.H4) },
	}
	col.Children(func() {
		// 页码由调用方持有：按钮直接改 cur 即可切页；CarouselOnChange 报告用户切页。
		// 已在首页 / 末页时对应按钮置灰，避免点了没有反应。
		// 禁用态由当前页决定，用 ui.Dynamic 随页码信号重建这一行按钮。
		ui.Dynamic(func() {
			prev := []ant.ControlOption{ant.OnClick(func() {
				cur.Update(func(n int) int {
					if n > 0 {
						return n - 1
					}
					return n
				})
			})}
			if cur.Get() == 0 {
				prev = append(prev, ant.Disabled(true))
			}
			next := []ant.ControlOption{ant.OnClick(func() {
				cur.Update(func(n int) int {
					if n < len(pages)-1 {
						return n + 1
					}
					return n
				})
			})}
			if cur.Get() == len(pages)-1 {
				next = append(next, ant.Disabled(true))
			}
			ui.Row().Style(s.Gap(c.Theme().Space(2))).Children(func() {
				ant.Button("上一页", prev...)
				ant.Button("下一页", next...)
			})
		})
		ant.Carousel(pages, ant.CarouselCurrent(cur), ant.CarouselHeight(16),
			ant.CarouselOnChange(func(i int) { ant.Message(fmt.Sprintf("切到第 %d 页", i+1)) }))
	})
}

// /sample

// sample:treeexpanded
func TreeExpandedDemo() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	col := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
	expanded := ui.NewSet("rd")
	col.Children(func() {
		row := ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center))
		row.Children(func() {
			ant.Button("展开前端组", ant.OnClick(func() {
				expanded.Add("rd")
				expanded.Add("fe")
			}))
			ant.Button("折叠全部", ant.OnClick(func() { expanded.Clear() }))
		})
		ant.Tree([]ant.TreeNode{
			{Label: "研发中心", Key: "rd", Children: []ant.TreeNode{
				{Label: "前端组", Key: "fe", Children: []ant.TreeNode{
					{Label: "组件库", Key: "ui"},
					{Label: "状态管理", Key: "store"},
				}},
				{Label: "后端组", Key: "be"},
			}},
			{Label: "产品部", Key: "pm", Children: []ant.TreeNode{
				{Label: "设计组", Key: "design"},
			}},
			{Label: "go.mod", Key: "gomod"},
		}, ant.TreeExpanded(expanded))
		ui.Dynamic(func() {
			ant.Tag(fmt.Sprintf("已展开分支：%d", expanded.Len()), ant.TagPrimary())
		})
	})
}

// /sample
