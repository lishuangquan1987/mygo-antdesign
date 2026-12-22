package main

import (
	"fmt"
	"os"
	"os/exec"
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
	// 页面既在 GitHub Pages 项目子路径（/mygo-antdesign/）发布，也会被 preview
	// 工作流在本地 http.server 根路径打开：站内导航 / favicon 用相对链接，两种
	// 部署位置都解析到本地产物；不能写成根路径绝对 URL，也不能写死生产域名。
	site := "https://example.test/site"
	for _, want := range []string{
		`href="favicon.svg"`,
		`href="controls/"`,
		`href="v1/"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("index.html 缺少相对站内链接 %s", want)
		}
	}
	if idx := strings.Index(html, `href="/`); idx >= 0 {
		t.Errorf("index.html 不应有根路径绝对链接：%q", html[idx:min(len(html), idx+40)])
	}
	if strings.Contains(html, `href="`+site+`/controls/"`) || strings.Contains(html, `href="`+site+`/v1/"`) {
		t.Error("index.html 的站内导航不应写死生产绝对地址（本地预览会跳出到线上）")
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "BUILD_VERSION.txt")); strings.TrimSpace(string(got)) != "9.9.9" {
		t.Errorf("BUILD_VERSION.txt = %q, 期望 9.9.9", got)
	}
	if !strings.Contains(html, `<div class="ver">v2 · v9.9.9</div>`) {
		t.Errorf("页面左下角版本应显示 v9.9.9")
	}
	if _, err := os.Stat(filepath.Join(dir, ".nojekyll")); err != nil {
		t.Errorf(".nojekyll 未生成: %v", err)
	}
	if st, err := os.Stat(filepath.Join(dir, "gallery.wasm.gz")); err != nil || st.Size() == 0 {
		t.Errorf("wasm.gz 未生成或为空: %v", err)
	}
}

// 版本标签规则：semver（含预发布）补 v；dev-/preview- 等非数字前缀原样显示，
// 避免模板写死 v 后拼出 vdev-… / vpreview-…。
func TestDisplayVersion(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"2.0.0", "v2.0.0"},
		{"2.0.0-rc.2", "v2.0.0-rc.2"},
		{"v2.0.0", "v2.0.0"},
		{"dev-abc1234", "dev-abc1234"},
		{"preview-abc1234", "preview-abc1234"},
		{"", "dev"},
	} {
		if got := displayVersion(tc.in); got != tc.want {
			t.Errorf("displayVersion(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	// 端到端：preview 前缀不应被拼成 vpreview-。
	dir := testWebDir(t)
	if err := run(dir, "preview-abc1234", "https://example.test/site", 0); err != nil {
		t.Fatalf("run: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	html := string(data)
	if !strings.Contains(html, `<div class="ver">v2 · preview-abc1234</div>`) {
		t.Error("preview 版本标签应原样显示 preview-…")
	}
	if strings.Contains(html, "vpreview-") || strings.Contains(html, "vdev-") {
		t.Error("版本标签不应出现 vpreview- / vdev- 双前缀")
	}
}

// TestV1ArchiveUsesRelativeLinks 调用 tools/pages/v1_archive.py，确认 v1 归档
// 加载页的 favicon / v1 控件文档 / v2 根链接都用相对路径（项目 Pages 子路径与
// 本地 http.server 预览都可达），canonical 保留传入的绝对站点地址。
func TestV1ArchiveUsesRelativeLinks(t *testing.T) {
	py := ""
	for _, cand := range []string{"python3", "python"} {
		if p, err := exec.LookPath(cand); err == nil {
			py = p
			break
		}
	}
	if py == "" {
		t.Skip("未找到 python3/python，跳过 v1_archive.py 测试")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gallery.abc123.wasm"), []byte("fake-wasm"), 0o644); err != nil {
		t.Fatal(err)
	}
	script, err := filepath.Abs("v1_archive.py")
	if err != nil {
		t.Fatal(err)
	}
	site := "https://example.test/proj/v1"
	cmd := exec.Command(py, script,
		"--web-dir", dir,
		"--version", "v1.2.3",
		"--prefix", "/v1",
		"--site-url", site,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("v1_archive.py 执行失败: %v\n%s", err, out)
	}
	data, err := os.ReadFile(filepath.Join(dir, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	html := string(data)
	for _, want := range []string{
		`<link rel="canonical" href="https://example.test/proj/v1/"`,
		`href="favicon.svg"`,
		`href="controls/"`,
		`href="../"`,
		`v1.2.3`,
		`fetch("gallery.abc123.wasm.gz")`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("v1 index.html 缺少 %q", want)
		}
	}
	if idx := strings.Index(html, `href="/`); idx >= 0 {
		t.Errorf("v1 index.html 不应有根路径绝对链接（缺站点前缀）：%q", html[idx:min(len(html), idx+40)])
	}
	for _, abs := range []string{`href="https://example.test/proj/v1/controls/"`, `href="https://example.test/proj/"`} {
		if strings.Contains(html, abs) {
			t.Errorf("v1 index.html 站内链接不应写死绝对地址：%s", abs)
		}
	}
	for _, leftover := range []string{"__SITE__", "__V2__", "__PREFIX__", "__VERSION__", "__WASM_GZ__", "__DESC__"} {
		if strings.Contains(html, leftover) {
			t.Errorf("v1 index.html 有未替换占位符 %q", leftover)
		}
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "BUILD_VERSION.txt")); strings.TrimSpace(string(got)) != "1.2.3" {
		t.Errorf("v1 BUILD_VERSION.txt = %q, 期望 1.2.3", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "gallery.abc123.wasm.gz")); err != nil {
		t.Errorf("v1 wasm.gz 未生成: %v", err)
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
