package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	sample "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/alldemos"
)

// testWebDir 构造一个最小 web 构建目录（假 wasm），返回目录路径。
func testWebDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	// 内容可压缩的假 wasm 即可，本测试不解析 wasm。
	if err := os.WriteFile(filepath.Join(dir, "gallery.wasm"), []byte(strings.Repeat("wasm-bytes-", 100)), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// registryCounts 按 run 的两个口径计算页数：在线体验用 Web 子集，静态文档
// 用全量桌面分组（alldemos.All()，含 native）。
func registryCounts() (webPages, docPages, snippets int) {
	stats := pageCountsForDeploy()
	return stats.webPages, stats.docPages, stats.webSamples
}

func TestRunRendersTemplateWithRegistryCounts(t *testing.T) {
	for _, d := range alldemos.Web() {
		if d.Name == "原生补充" {
			t.Fatal("Web 预览统计不应包含依赖桌面能力的 native 示例")
		}
	}
	dir := testWebDir(t)
	wantPages, wantDocPages, wantSnippets := registryCounts()
	if wantPages == 0 || wantSnippets == 0 {
		t.Fatal("示例注册表为空")
	}
	if wantDocPages <= wantPages {
		t.Fatalf("静态文档页数 %d 应多于 Web 预览页数 %d（native 分组只进静态文档）", wantDocPages, wantPages)
	}
	if err := run(dir, "9.9.9", "https://example.test/site/", 0); err != nil {
		t.Fatalf("run: %v", err)
	}
	htmlBytes, err := os.ReadFile(filepath.Join(dir, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	html := string(htmlBytes)
	if strings.Contains(html, "{{") {
		t.Errorf("index.html 仍有未替换的占位符")
	}
	// 页面文案中的控件页数必须来自注册表，而不是硬编码。
	if !strings.Contains(html, fmt.Sprintf("在线体验 %d 个控件页", wantPages)) {
		t.Errorf("index.html 缺少当前控件页数文案（期望 %d 页）", wantPages)
	}
	// 静态文档链接必须用全量口径，不能沿用 Web 预览的页数。
	if !strings.Contains(html, fmt.Sprintf("静态控件文档（%d 个控件页", wantDocPages)) {
		t.Errorf("index.html 的静态文档链接应使用全量页数 %d", wantDocPages)
	}
	if strings.Contains(html, fmt.Sprintf("静态控件文档（%d 个控件页", wantPages)) {
		t.Errorf("index.html 的静态文档链接误用了 Web 预览页数 %d", wantPages)
	}
	if !strings.Contains(html, "gallery.wasm.gz") {
		t.Errorf("index.html 应引用压缩后的 wasm 文件名")
	}
	if !strings.Contains(html, `content="https://example.test/site/"`) {
		t.Errorf("canonical 应使用去尾斜杠的站点地址")
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "BUILD_VERSION.txt")); strings.TrimSpace(string(got)) != "9.9.9" {
		t.Errorf("BUILD_VERSION.txt = %q, 期望 9.9.9", got)
	}
	if _, err := os.Stat(filepath.Join(dir, ".nojekyll")); err != nil {
		t.Errorf(".nojekyll 未生成: %v", err)
	}
	if st, err := os.Stat(filepath.Join(dir, "gallery.wasm.gz")); err != nil || st.Size() == 0 {
		t.Errorf("wasm.gz 未生成或为空: %v", err)
	}
}

// TestPageCountsCachedAndFull 确认两种口径都被缓存且静态文档口径就是全量
// 桌面端注册表的 sample.Pages() 结果（不能因重复调用被 Web 口径覆盖）。
func TestPageCountsCachedAndFull(t *testing.T) {
	stats := pageCountsForDeploy()
	if again := pageCountsForDeploy(); again != stats {
		t.Errorf("pageCountsForDeploy 第二次调用结果变了: %+v -> %+v", stats, again)
	}
	if got := len(sample.Pages()); got != stats.docPages {
		t.Errorf("静态文档页数 = %d，但全量 sample.Pages() = %d", stats.docPages, got)
	}
	if stats.webPages <= 0 || stats.webSamples <= 0 {
		t.Errorf("Web 口径统计不应为 0: %+v", stats)
	}
}

func TestRunRejectsMissingOrDuplicateWasm(t *testing.T) {
	dir := t.TempDir()
	if err := run(dir, "1", "https://example.test", 0); err == nil {
		t.Fatal("缺少 wasm 时应报错")
	}
	if err := os.WriteFile(filepath.Join(dir, "a.wasm"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.wasm"), []byte("b"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run(dir, "1", "https://example.test", 0); err == nil {
		t.Fatal("多个 wasm 时应报错")
	}
}

func TestRunEnforcesSizeBudget(t *testing.T) {
	dir := testWebDir(t)
	err := run(dir, "1", "https://example.test", 1)
	if err == nil {
		t.Fatal("超过 -max-bytes 时应报错")
	}
	if !strings.Contains(err.Error(), "预算") {
		t.Errorf("错误信息应提到预算，实际: %v", err)
	}
}
