package ant_test

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

// 本文件是 pkg.go.dev 上的可运行示例（Godoc Example），覆盖 ant 包中
// mygo 原生控件没有的缺口控件。每个示例在无窗口环境下渲染并打印结果。

// 树：TreeNode 递归描述层级，分支自带展开箭头（TreeDefaultExpand 首帧
// 全展开），点叶子用 TreeOnSelect 拿到 Key。
func ExampleTree() {
	selected := ""
	nodes := []ant.TreeNode{
		{Label: "src", Children: []ant.TreeNode{
			{Label: "main.go", Key: "main"},
			{Label: "go.mod"},
		}},
	}
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.Tree(c, nodes,
			ant.TreeDefaultExpand(),
			ant.TreeOnSelect(func(key string) { selected = key }))
	}
	tt := ui.NewTester(view, 320, 200)
	tt.Frame()
	fmt.Println("branch:", tt.HasText("src"))
	fmt.Println("leaf:", tt.HasText("main.go"))
	_ = tt.Click("main.go")
	tt.Frame()
	fmt.Println("selected:", selected)
	// Output:
	// branch: true
	// leaf: true
	// selected: main
}

// 上传：文件列表由调用方持有（预置初值即回填）；真实选择文件用
// UploadOpenDialog 注入（Tester 环境无法打开系统对话框）。
func ExampleUpload() {
	files := []ant.UploadFile{{Name: "季度报告.pdf"}}
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		ant.Upload(c, &files,
			ant.UploadMultiple(),
			ant.UploadAcceptHint("PDF / 图片"),
			ant.UploadHint("点击选择或拖拽文件到此处"),
		)
	}
	tt := ui.NewTester(view, 460, 260)
	tt.Frame()
	fmt.Println("hint:", tt.HasText("点击选择或拖拽文件到此处"))
	fmt.Println("file:", tt.HasText("季度报告.pdf"))
	fmt.Println("accept:", tt.HasText("支持 PDF / 图片"))
	// Output:
	// hint: true
	// file: true
	// accept: true
}

// 走马灯：一次显示一页，底部指示点切换；CarouselArrows 打开左右箭头
// （标签为「上一页 / 下一页」，键盘与读屏都可用）。
func ExampleCarousel() {
	view := func(c *ui.Context) {
		ant.Apply(c, ant.Light())
		pages := []func(){
			func() { ui.Text(c, "第一页：概览") },
			func() { ui.Text(c, "第二页：明细") },
		}
		ant.Carousel(c, pages, ant.CarouselArrows(), ant.CarouselHeight(20))
	}
	tt := ui.NewTester(view, 420, 220)
	tt.Frame()
	fmt.Println("first:", tt.HasText("第一页：概览"))
	_ = tt.Click("下一页")
	tt.Frame()
	fmt.Println("second:", tt.HasText("第二页：明细"))
	// Output:
	// first: true
	// second: true
}
