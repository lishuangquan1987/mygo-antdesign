package ant

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// pageOf 返回一页的构建函数（闭包捕获当前上下文 c）。
func pageOf(title string) func() {
	return func() { ui.Text(title) }
}

// TestCarouselArrows 左右箭头切换页面。
func TestCarouselArrows(t *testing.T) {
	view := func() {
		Apply(Light())
		Carousel([]func(){pageOf("第一页"), pageOf("第二页"), pageOf("第三页")},
			CarouselArrows())
	}
	tt := ui.NewTester(view, 480, 260)
	tt.Frame()
	if !tt.HasText("第一页") {
		t.Fatal("初始应显示第一页")
	}
	if err := tt.Click("下一页"); err != nil {
		t.Fatalf("点下一页失败: %v", err)
	}
	tt.Frame()
	if !tt.HasText("第二页") {
		t.Fatal("点下一页后应显示第二页")
	}
	if err := tt.Click("上一页"); err != nil {
		t.Fatalf("点上一页失败: %v", err)
	}
	tt.Frame()
	if !tt.HasText("第一页") {
		t.Fatal("点上一页后应回到第一页")
	}
}

// TestCarouselAutoplay 自动播放：时间推进后切到下一页。
func TestCarouselAutoplay(t *testing.T) {
	view := func() {
		Apply(Light())
		Carousel([]func(){pageOf("甲"), pageOf("乙")},
			CarouselAutoplay(time.Second))
	}
	tt := ui.NewTester(view, 400, 220)
	tt.Frame()
	if !tt.HasText("甲") {
		t.Fatal("初始应为甲")
	}
	tt.Advance(1200 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("乙") {
		t.Fatal("1.2s 后应自动切到乙")
	}
}

// TestUploadExtensions 扩展名过滤与数量上限。
func TestUploadExtensions(t *testing.T) {
	cfg := &uploadConfig{exts: []string{".png", ".PDF"}, maxCount: 2}
	if !allowedExt(cfg, "/tmp/a.PNG") {
		t.Error(".PNG 应匹配 .png（不区分大小写）")
	}
	if !allowedExt(cfg, "/tmp/b.pdf") {
		t.Error(".pdf 应匹配 .PDF")
	}
	if allowedExt(cfg, "/tmp/c.txt") {
		t.Error(".txt 不应通过")
	}
	files := ui.NewSignalFunc([]UploadFile(nil), nil)
	addPaths(cfg, files, []string{"/tmp/a.png", "/tmp/b.pdf", "/tmp/c.png", "/tmp/d.png"})
	if got := files.Peek(); len(got) != 2 {
		t.Fatalf("maxCount=2 应只收 2 个，实收 %d", len(got))
	}
	for _, f := range files.Peek() {
		if strings.HasSuffix(f.Name, ".txt") {
			t.Errorf("不应收 %s", f.Name)
		}
	}
	// 去重：同一路径重复传入不新增。
	addPaths(cfg, files, []string{"/tmp/a.png"})
	if len(files.Peek()) != 2 {
		t.Errorf("重复路径不应新增，现有 %d", len(files.Peek()))
	}
}

// TestUploadOpenDialog 注入文件选择器：不打开系统对话框（阻塞且 Tester
// 不可触发），改为调用注入的 fn 取路径。
func TestUploadOpenDialog(t *testing.T) {
	picked := 0
	var got []UploadFile
	files := ui.NewSignalFunc([]UploadFile(nil), nil)
	view := func() {
		Apply(Light())
		Upload(files,
			UploadOpenDialog(func() []string { picked++; return []string{"/tmp/a.png"} }),
			UploadOnChange(func(fs []UploadFile) { got = fs }))
	}
	tt := ui.NewTester(view, 480, 200)
	tt.Frame()
	rect, ok := tt.Find("点击选择或拖拽文件到此处")
	if !ok {
		t.Fatal("未找到拖放区")
	}
	tt.ClickAt(rect.Center())
	tt.Frame()
	if picked != 1 {
		t.Fatalf("注入选择器被调用 %d 次, want 1", picked)
	}
	if len(got) != 1 || got[0].Name != "a.png" {
		t.Errorf("文件列表 = %v, want [a.png]", got)
	}
}

// TestUploadDialogFilters: UploadExtensions 规范化后传给系统文件对话框
// （去空白 / 转小写 / 去前导点）；未限定类型时不过滤。
func TestUploadDialogFilters(t *testing.T) {
	if got := uploadDialogFilters(&uploadConfig{}); got != nil {
		t.Errorf("无 UploadExtensions 时 filters = %+v，期望 nil（不限类型）", got)
	}
	got := uploadDialogFilters(&uploadConfig{exts: []string{"PNG", ".jpg", " ", ".JPEG"}})
	if len(got) != 1 {
		t.Fatalf("filters 数 = %d，期望 1", len(got))
	}
	if got[0].Name != loc().UploadDialog {
		t.Errorf("filter 名称 = %q，期望 Locale.UploadDialog %q", got[0].Name, loc().UploadDialog)
	}
	if want := []string{"png", "jpg", "jpeg"}; !slices.Equal(got[0].Extensions, want) {
		t.Errorf("filter 扩展名 = %v，期望 %v", got[0].Extensions, want)
	}
}
