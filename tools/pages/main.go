// Command pages 把 mygo build -platform web 的产物整理成可部署的静态预览：
// gzip 压缩 wasm、从模板生成加载页（index.html）、写入 BUILD_VERSION.txt、
// 关闭 Jekyll（.nojekyll），并在超预算时返回非零退出码。
//
// 以前这段逻辑内联在 release.yml 的 python 脚本里，页面文案（控件页数等）与
// 示例注册表脱节；现在页数/示例数直接从 samples 注册表计算，模板见
// index.html.tmpl（占位符：{{PAGES}} / {{EXAMPLES}} / {{VERSION}} /
// {{WASM_GZ}} / {{SITE}}）。
//
// 用法：
//
//	go run ./tools/pages -dir gallery/dist/web -version 2.0.0 \
//	    -site https://lishuangquan1987.github.io/mygo-antdesign \
//	    -max-bytes 6291456
package main

import (
	"compress/gzip"
	_ "embed"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	sample "github.com/lishuangquan1987/mygo-antdesign/v2/samples"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/button"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/display"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/divider"
	extrademo "github.com/lishuangquan1987/mygo-antdesign/v2/samples/extrademo"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/feedback"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/ide"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/input"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/layout"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/native"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/nav"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/selectdemo"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/table"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/theme"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/typography"
)

// indexTmpl 是 v2 根路径加载页模板；占位符由 run 用 samples 注册表与构建参数替换。
//
//go:embed index.html.tmpl
var indexTmpl string

func main() {
	dir := flag.String("dir", "", "web 构建产物目录（含 *.wasm、wasm_exec.js）")
	version := flag.String("version", "dev", "页面显示的版本号")
	site := flag.String("site", "https://lishuangquan1987.github.io/mygo-antdesign", "站点根 URL（canonical / og:url 用）")
	maxBytes := flag.Int64("max-bytes", 0, "wasm gzip 后的大小预算（字节），0 表示不限制")
	flag.Parse()
	if *dir == "" {
		fmt.Fprintln(os.Stderr, "缺少 -dir")
		os.Exit(2)
	}
	if err := run(*dir, *version, *site, *maxBytes); err != nil {
		fmt.Fprintln(os.Stderr, "pages:", err)
		os.Exit(1)
	}
}

func run(dir, version, site string, maxBytes int64) error {
	wasm, err := findWasm(dir)
	if err != nil {
		return err
	}
	gzName := wasm + ".gz"
	gzSize, err := gzipFile(filepath.Join(dir, wasm), filepath.Join(dir, gzName))
	if err != nil {
		return err
	}
	if maxBytes > 0 && gzSize > maxBytes {
		return fmt.Errorf("wasm gzip 体积 %d 字节超过预算 %d 字节（超出 %d）；如属预期请调整 release.yml 的 -max-bytes",
			gzSize, maxBytes, gzSize-maxBytes)
	}

	all := collectDemos()
	if len(sample.All()) == 0 {
		for _, d := range all {
			sample.Register(d)
		}
	}
	pages := len(sample.Pages())
	examples := 0
	for _, d := range all {
		examples += len(d.Samples)
	}

	html := strings.NewReplacer(
		"{{PAGES}}", fmt.Sprint(pages),
		"{{EXAMPLES}}", fmt.Sprint(examples),
		"{{VERSION}}", version,
		"{{WASM_GZ}}", gzName,
		"{{SITE}}", strings.TrimRight(site, "/"),
	).Replace(indexTmpl)
	if left := strings.Index(html, "{{"); left >= 0 {
		return fmt.Errorf("模板仍有未替换的占位符: %s", html[left:min(len(html), left+24)])
	}
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(html), 0o644); err != nil {
		return err
	}
	// 版本标记：页面加载前先显示构建版本，一眼确认线上是不是刚发布的版本；
	// 也用于排查「发布后网站还是旧的」。
	if err := os.WriteFile(filepath.Join(dir, "BUILD_VERSION.txt"), []byte(version+"\n"), 0o644); err != nil {
		return err
	}
	// 关闭 Jekyll：避免以下划线开头的资源被 Pages 忽略。
	if err := os.WriteFile(filepath.Join(dir, ".nojekyll"), nil, 0o644); err != nil {
		return err
	}
	fmt.Printf("pages: %s（%d 个控件页 / %d 个示例），wasm gzip %.2f MB（%d 字节）\n",
		filepath.Join(dir, "index.html"), pages, examples, float64(gzSize)/(1024*1024), gzSize)
	return nil
}

// findWasm 在构建目录中定位唯一的 wasm 产物，返回文件名（不含目录）。
func findWasm(dir string) (string, error) {
	matches, err := filepath.Glob(filepath.Join(dir, "*.wasm"))
	if err != nil {
		return "", err
	}
	if len(matches) != 1 {
		return "", fmt.Errorf("在 %s 里期望恰好一个 .wasm，实际找到 %d 个", dir, len(matches))
	}
	return filepath.Base(matches[0]), nil
}

// gzipFile 以最高压缩级别把 src 压到 dst，返回压缩后字节数。
// 不写入源文件名与时间戳（等价 gzip -n），保证同输入产出字节稳定。
func gzipFile(src, dst string) (int64, error) {
	in, err := os.Open(src)
	if err != nil {
		return 0, err
	}
	defer func() { _ = in.Close() }()
	out, err := os.Create(dst)
	if err != nil {
		return 0, err
	}
	defer func() { _ = out.Close() }()
	zw, err := gzip.NewWriterLevel(out, gzip.BestCompression)
	if err != nil {
		return 0, err
	}
	zw.ModTime = time.Time{}
	zw.OS = 255
	if _, err := io.Copy(zw, in); err != nil {
		return 0, err
	}
	if err := zw.Close(); err != nil {
		return 0, err
	}
	st, err := out.Stat()
	if err != nil {
		return 0, err
	}
	return st.Size(), nil
}

// collectDemos 返回全部示例文档，与 gallery/main.go 的注册顺序保持一致。
func collectDemos() []sample.WidgetDemo {
	return []sample.WidgetDemo{
		button.Demo(), theme.Demo(), typography.Demo(), divider.Demo(),
		layout.Demo(), input.Demo(), selectdemo.Demo(), display.Demo(),
		table.Demo(), feedback.Demo(), nav.Demo(), extrademo.Demo(),
		ide.Demo(), native.Demo(),
	}
}
