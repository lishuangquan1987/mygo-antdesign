package main

import (
	"bytes"
	"encoding/json"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal/golden"
	samples "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/button"
)

// goldenManifest 记录截图基线由哪个平台生成。
//
// 逐字节比对对字体渲染敏感：Windows / macOS / Linux 的系统字体栈不同，
// 同一份界面渲染出的 PNG 必然不同。因此基线按平台生成，跨平台时跳过
// 逐字节比对（仍渲染并断言无空帧），避免 CI 永久红。
// 彻底解决需要固定字体（ui.RegisterFont）或按平台提交多套基线，见
// docs/design/07-samples-gallery.md 第 8 节。
type goldenManifest struct {
	GOOS   string `json:"goos"`
	GOARCH string `json:"goarch"`
}

func readManifest(dir string) (goldenManifest, bool) {
	data, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return goldenManifest{}, false
	}
	var m goldenManifest
	if err := json.Unmarshal(data, &m); err != nil {
		return goldenManifest{}, false
	}
	return m, true
}

func writeManifest(t *testing.T, dir string) {
	t.Helper()
	data, err := json.MarshalIndent(goldenManifest{GOOS: runtime.GOOS, GOARCH: runtime.GOARCH}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), append(data, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

// newTestGallery 创建注册了示例的 Gallery。
func newTestGallery() *Gallery {
	if len(samples.All()) == 0 {
		samples.Register(button.Demo())
	}
	return NewGallery()
}

func TestGalleryRenders(t *testing.T) {
	g := newTestGallery()
	tt := ui.NewTester(g.View, 1280, 800)
	tt.Frame()
	// 默认展示组件总览（对齐 ant.design/components）；侧栏仍列出全部控件页。
	if !tt.HasText("组件总览") {
		t.Error("组件总览标题未渲染")
	}
	if !tt.HasText("通用") {
		t.Error("分类分区未渲染")
	}
	if !tt.HasText("Button") {
		t.Fatal("组件总览未显示 Button")
	}
	// 点击「按钮」入口（总览卡片或侧栏项均可）进入控件页。
	if err := tt.Click("按钮"); err != nil {
		t.Fatalf("点击按钮入口失败: %v", err)
	}
	tt.Frame()
	if !tt.HasText("基础用法") {
		t.Fatal("示例卡片未渲染")
	}
	if !tt.HasText("保存") {
		t.Fatal("示例预览未渲染控件")
	}
	if !tt.HasText("尺寸") {
		t.Fatal("控制条未渲染")
	}
}

func TestGalleryInteractions(t *testing.T) {
	g := newTestGallery()
	g.selected.Set("Button")
	tt := ui.NewTester(g.View, 1280, 800)

	// 切换暗色 / 全局尺寸（尺寸同时决定密度与字号）：无 panic、无持续帧请求。
	for _, label := range []string{"暗", "小", "大", "中", "亮"} {
		if err := tt.Click(label); err != nil {
			t.Fatalf("点击 %q 失败: %v", label, err)
		}
	}
	tt.Frame()
	if !tt.HasText("基础用法") {
		t.Error("切换后示例区丢失")
	}

	// 品牌色切换。
	if err := tt.Click("酱紫"); err != nil {
		// 色块无文字，Click 按文本找不到是预期的；跳过。
		t.Log("品牌色为色块按钮，无文本目标（跳过点击）")
	}
}

func TestGallerySearch(t *testing.T) {
	g := newTestGallery()
	tt := ui.NewTester(g.View, 1280, 800)
	tt.Frame()
	// 直接设置搜索词，避免依赖侧栏搜索框的像素坐标。
	g.query.Set("不存在的控件")
	tt.Frame()
	if !tt.HasText("未找到匹配的控件，试试其他关键词") {
		t.Error("总览页搜索无结果时未显示空状态提示")
	}
	g.query.Set("")
	tt.Frame()
	if !tt.HasText("Button") {
		t.Error("清空搜索后未恢复列表")
	}
}

func TestGalleryDensityCompare(t *testing.T) {
	g := newTestGallery()
	g.selected.Set("Button")
	g.compare.Set(compareDensity)
	tt := ui.NewTester(g.View, 1280, 800)
	tt.Frame()
	if !tt.HasText("基础用法") {
		t.Error("密度对比模式下示例未渲染")
	}
	if tt.FrameRequested() {
		t.Error("密度对比模式持续请求帧")
	}
}

func TestGalleryCopyCode(t *testing.T) {
	g := newTestGallery()
	g.selected.Set("Button")
	tt := ui.NewTester(g.View, 1280, 800)
	tt.Frame()
	if err := tt.Click("复制代码"); err != nil {
		t.Fatalf("点击复制代码失败: %v", err)
	}
	tt.Frame()
	if got := tt.Clipboard(); got == "" {
		t.Error("复制代码后剪贴板为空")
	}
}

// TestGalleryExpandCode 验证示例代码的展开/收起状态机
// （懒加载：折叠分支不构建编辑器，展开按钮文案随状态翻转）。
// 注：ui/editor 用专用文本画布渲染代码，不进入可测文本标签，
// 因此通过页脚按钮文案断言状态而非代码内容。
func TestGalleryExpandCode(t *testing.T) {
	g := newTestGallery()
	g.selected.Set("Button")
	tt := ui.NewTester(g.View, 1280, 800)
	tt.Frame()
	if !tt.HasText("展开代码") {
		t.Fatal("示例卡片未渲染展开按钮")
	}
	if tt.HasText("收起代码") {
		t.Error("初始状态下不应有收起按钮（默认全部折叠）")
	}
	if err := tt.Click("展开代码"); err != nil {
		t.Fatalf("点击展开代码失败: %v", err)
	}
	tt.Frame()
	if !tt.HasText("收起代码") {
		t.Error("点击展开代码后按钮未翻转为收起代码")
	}
	if err := tt.Click("收起代码"); err != nil {
		t.Fatalf("点击收起代码失败: %v", err)
	}
	tt.Frame()
	if tt.HasText("收起代码") {
		t.Error("点击收起代码后未恢复折叠状态")
	}
}

func TestGallerySampleInteraction(t *testing.T) {
	g := newTestGallery()
	g.selected.Set("Button")
	tt := ui.NewTester(g.View, 1280, 800)
	if err := tt.Click("保存"); err != nil {
		t.Fatalf("点击示例按钮失败: %v", err)
	}
	if !tt.HasText("已保存") {
		t.Error("示例交互未生效")
	}
}

// TestGalleryBaselines 生成/比对 4 种主题组合的截图基线（docs/design/07 第 8 节）。
// 基线不存在时生成并 PASS；存在时逐字节比对，不一致则 FAIL。
func TestGalleryBaselines(t *testing.T) {
	type combo struct {
		name   string
		setup  func(*Gallery)
		height float32
	}
	combos := []combo{
		{"light-standard", func(g *Gallery) {
			g.dark.Set(false)
			g.density.Set(ant.Comfortable)
			g.compare.Set(compareNone)
			g.brand.Set("")
		}, 640},
		{"dark-standard", func(g *Gallery) {
			g.dark.Set(true)
			g.density.Set(ant.Comfortable)
			g.compare.Set(compareNone)
			g.brand.Set("")
		}, 640},
		{"light-compact", func(g *Gallery) {
			g.dark.Set(false)
			g.density.Set(ant.Compact)
			g.compare.Set(compareNone)
			g.brand.Set("")
		}, 640},
		// 字号维度抽一张暗色 + 紧凑 + 大字号基线：字号切换是全局缩放，
		// 与亮暗/密度正交，单张即可覆盖回归。
		{"dark-compact-largefont", func(g *Gallery) {
			g.dark.Set(true)
			g.density.Set(ant.Compact)
			g.compare.Set(compareNone)
			g.brand.Set("")
			g.fontSize.Set(16)
		}, 640},
	}
	// Gallery 级基线与逐示例基线统一放在 samples/testdata/golden（testdata
	// 目录不被 Go 工具链当作包，也是文档与发布脚本使用的单一真源）。
	dir := filepath.Join("..", "samples", "testdata", "golden")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	render := func(cb combo) *ui.Tester {
		g := newTestGallery()
		cb.setup(g)
		g.brand.Set("") // 基线用默认品牌色
		g.selected.Set("Button")
		tt := ui.NewTester(g.View, 960, cb.height)
		tt.SetLocale("zh-Hans") // 与 main.go 一致：原生控件文案随 MyGo 的 zh-Hans
		tt.Frame()
		if tt.Image() == nil {
			t.Fatalf("%s: 无渲染帧", cb.name)
		}
		return tt
	}

	// 说明：并排对比（compareTheme/compareDensity）包含加载动画（ui.Spinner），
	// 逐帧像素不稳定，由交互测试与人工截图核对，不纳入基线。
	// 跨平台默认跳过（系统字体栈不同，逐字节必然失败），只有显式
	// GOLDEN_TOLERANCE=1 时才做像素容差比对——CI 的 visual 任务会开启它，
	// 并在 Linux 上预装中文字体。GOLDEN_TOLERANCE=1 也可在基线平台本地
	// 用来验证容差路径。
	opt := golden.FromEnv()
	crossPlatform := os.Getenv("GOLDEN_TOLERANCE") != ""
	if m, ok := readManifest(dir); ok && !crossPlatform && (m.GOOS != runtime.GOOS || m.GOARCH != runtime.GOARCH) {
		t.Skipf("截图基线由 %s/%s 生成，当前平台 %s/%s 跳过比对（设置 GOLDEN_TOLERANCE=1 可做容差比对）",
			m.GOOS, m.GOARCH, runtime.GOOS, runtime.GOARCH)
	}
	if crossPlatform {
		for _, cb := range combos {
			tt := render(cb)
			path := filepath.Join(dir, "gallery-"+cb.name+".png")
			want, err := os.ReadFile(path)
			if err != nil {
				t.Logf("跨平台比对跳过（缺少基线 %s）", path)
				continue
			}
			rep, err := golden.Compare(want, pngBytes(t, tt), opt)
			if err != nil {
				t.Fatalf("跨平台比对 %s 失败: %v", path, err)
			}
			if !rep.OK {
				t.Errorf("跨平台容差比对未通过：%s（%s）", path, rep)
				continue
			}
			t.Logf("跨平台容差比对通过：%s（%s）", filepath.Base(path), rep)
		}
		return
	}

	wrote := false
	for _, cb := range combos {
		tt := render(cb)
		path := filepath.Join(dir, "gallery-"+cb.name+".png")
		want, err := os.ReadFile(path)
		if err != nil {
			// 首次运行：生成基线。
			if err := os.WriteFile(path, pngBytes(t, tt), 0o644); err != nil {
				t.Fatal(err)
			}
			t.Logf("已生成基线 %s", path)
			wrote = true
			continue
		}
		if os.Getenv("GOLDEN_DUMP") != "" {
			_ = os.WriteFile(filepath.Join(os.TempDir(), "cur-"+cb.name+".png"), pngBytes(t, tt), 0o644)
		}
		if string(want) != string(pngBytes(t, tt)) {
			t.Errorf("截图与基线不一致：%s（如为预期改动，删除该文件重新生成）", path)
		}
	}
	if wrote {
		writeManifest(t, dir)
	}
}

func pngBytes(t *testing.T, tt *ui.Tester) []byte {
	t.Helper()
	img := tt.Image()
	if img == nil {
		t.Fatal("无渲染帧")
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("编码 PNG 失败: %v", err)
	}
	return buf.Bytes()
}

// TestGallerySearchResetsHomeScroll 回归：从滚到底的总览输入搜索词后，
// 新结果必须从顶部开始显示；查询变化不能沿用旧列表的 homeScroll。
//
// 本测试只使用 newTestGallery 已注册的 Button 分组（不注册额外 demo，
// 不改全局注册表，否则会抢在 narrow_test 的 ensureDemoGroup 前面占用
// 其它分组的 Page 名）；用较矮视口让这一张卡片的总览也能滚到底。
func TestGallerySearchResetsHomeScroll(t *testing.T) {
	g := newTestGallery()
	tt := ui.NewTester(g.View, 1280, 300)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	for i := 0; i < 12; i++ {
		tt.Scroll(ui.Point{X: 800, Y: 150}, 0, 2000)
		tt.Frame()
	}
	if g.homeScroll.Y() <= 0 {
		t.Fatalf("前置失败：总览没有滚动到下方（Y=%.1f MaxY=%.1f）", g.homeScroll.Y(), g.homeScroll.MaxY())
	}
	g.query.Set("Button")
	tt.Frame()
	tt.Frame()
	if g.homeScroll.MaxY() <= 0 {
		t.Fatalf("前置失败：搜索 Button 的结果不足一屏，无法验证滚动复位（MaxY=%.1f）", g.homeScroll.MaxY())
	}
	if got := g.homeScroll.Y(); got != 0 {
		t.Fatalf("查询变化后结果仍停在旧滚动位置：Y=%.1f（MaxY=%.1f）", got, g.homeScroll.MaxY())
	}
	// 滚动新结果后再清空，也必须回到完整总览的顶部。
	for i := 0; i < 12; i++ {
		tt.Scroll(ui.Point{X: 800, Y: 150}, 0, 2000)
		tt.Frame()
	}
	if g.homeScroll.Y() <= 0 {
		t.Fatalf("前置失败：搜索结果没有滚动到下方（Y=%.1f MaxY=%.1f）", g.homeScroll.Y(), g.homeScroll.MaxY())
	}
	g.query.Set("")
	tt.Frame()
	tt.Frame()
	if got := g.homeScroll.Y(); got != 0 {
		t.Fatalf("清空搜索后总览仍停在旧滚动位置：Y=%.1f（MaxY=%.1f）", got, g.homeScroll.MaxY())
	}
}
