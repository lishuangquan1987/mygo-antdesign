package main

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	sample "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
)

// TestGenerate 冒烟测试：在仓库根目录运行时能生成全部控件页、目录页、
// sitemap 与 robots，且页面含 SEO 基础标签（CI 守卫，防止模板改坏后
// 线上文档站静默变成空页）。
func TestGenerate(t *testing.T) {
	out := t.TempDir()
	for k, v := range map[string]string{"out": out, "golden": "../../samples/testdata/golden/controls", "og-image": "../../docs/images/gallery.png", "tokens": "../../tokens"} {
		if err := flag.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	generate()
	for _, f := range []string{
		"controls/index.html", "controls/button.html", "sitemap.xml", "robots.txt",
		"llms.txt", "favicon.svg", "tokens/tokens.css", "tokens/light-standard.json",
	} {
		if _, err := os.Stat(filepath.Join(out, f)); err != nil {
			t.Fatalf("缺少产物 %s: %v", f, err)
		}
	}
	data, err := os.ReadFile(filepath.Join(out, "controls", "button.html"))
	if err != nil {
		t.Fatal(err)
	}
	page := string(data)
	for _, want := range []string{`lang="zh-CN"`, `<meta name="description"`, `rel="canonical"`, `og:image`, `application/ld+json`, `/#/Button`, `<pre><code>`} {
		if !strings.Contains(page, want) {
			t.Errorf("控件页缺少 %s", want)
		}
	}
	if !strings.Contains(page, "tokens/tokens.css") {
		t.Error("页脚缺少设计 Token 下载入口")
	}
	if strings.Contains(page, "ZgotmplZ") {
		t.Error("控件页存在模板转义占位符 ZgotmplZ")
	}
	entries, _ := os.ReadDir(filepath.Join(out, "controls", "shots"))
	if len(entries) == 0 {
		t.Error("未复制任何示例截图到 controls/shots")
	}
	sm, _ := os.ReadFile(filepath.Join(out, "sitemap.xml"))
	// URL 数 = 首页 + 目录页 + 每个控件页（以真实注册表为准，不写死页数）。
	if want := 2 + len(sample.Pages()); strings.Count(string(sm), "<url>") < want {
		t.Errorf("sitemap 少于 %d 个 URL（首页 + 目录 + %d 控件页）", want, len(sample.Pages()))
	}

	// 1.0 改名后的旧 URL 重定向桩页：必须存在、指向新页且带 canonical，
	// 且不进 sitemap（避免搜索引擎收录桩页）。
	for old, cur := range map[string]string{
		"rate": "rating", "breadcrumb": "breadcrumbs", "splitter": "split",
		"hyperlink": "link", "datepicker": "dateinput", "timepicker": "timeinput",
		"spin": "spinner", "input": "textinput",
	} {
		data, err := os.ReadFile(filepath.Join(out, "controls", old+".html"))
		if err != nil {
			t.Errorf("旧 URL %s.html 缺少重定向桩页: %v", old, err)
			continue
		}
		page := string(data)
		if !strings.Contains(page, `http-equiv="refresh" content="0; url=`+cur+`.html"`) {
			t.Errorf("%s.html 未重定向到 %s.html", old, cur)
		}
		if !strings.Contains(page, "/controls/"+cur+".html") {
			t.Errorf("%s.html 缺少指向 %s.html 的 canonical", old, cur)
		}
		if _, err := os.Stat(filepath.Join(out, "controls", cur+".html")); err != nil {
			t.Errorf("重定向目标 %s.html 不存在: %v", cur, err)
		}
		if strings.Contains(string(sm), "/controls/"+old+".html") {
			t.Errorf("重定向桩页 %s.html 不应进入 sitemap", old)
		}
	}
}
