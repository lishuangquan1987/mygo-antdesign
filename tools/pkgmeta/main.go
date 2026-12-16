// Command pkgmeta 依据 Release 的 SHA256SUMS 生成包管理器清单：
//
//	packaging/homebrew/mygo-ant-design-gallery.rb.tmpl  → mygo-ant-design-gallery.rb
//	packaging/scoop/mygo-ant-design-gallery.json.tmpl   → mygo-ant-design-gallery.json
//
// Release 工作流在生成 SHA256SUMS 后调用它，把结果作为附件上传；维护者把它
// 复制到 homebrew-tap / scoop bucket 仓库即可完成 `brew install` / `scoop install`。
//
//	go run ./tools/pkgmeta -version 0.6.1 -sums SHA256SUMS -out dist/packaging
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"
)

var (
	flagVersion = flag.String("version", "", "版本号（不带 v 前缀）")
	flagSums    = flag.String("sums", "", "SHA256SUMS 文件路径")
	flagOut     = flag.String("out", "packaging/out", "输出目录")
	flagRepo    = flag.String("repo", "https://github.com/lishuangquan1987/mygo-antdesign/v2", "仓库地址")
	flagBrew    = flag.String("brew-tmpl", "packaging/homebrew/mygo-ant-design-gallery.rb.tmpl", "Homebrew formula 模板")
	flagScoop   = flag.String("scoop-tmpl", "packaging/scoop/mygo-ant-design-gallery.json.tmpl", "Scoop manifest 模板")
)

// 归档文件名：mygo-ant-design-gallery-<版本>-<goos>-<goarch>.<zip|tar.gz>。
var archiveRe = regexp.MustCompile(`^mygo-ant-design-gallery-\S+?-([a-z]+)-([a-z0-9]+)\.(?:zip|tar\.gz)$`)

func main() {
	flag.Parse()
	if *flagVersion == "" || *flagSums == "" {
		fmt.Fprintln(os.Stderr, "pkgmeta: 必须提供 -version 与 -sums")
		flag.Usage()
		os.Exit(1)
	}
	sums, err := readSums(*flagSums)
	if err != nil {
		fmt.Fprintln(os.Stderr, "pkgmeta:", err)
		os.Exit(1)
	}
	files, err := render(*flagVersion, *flagRepo, sums)
	if err != nil {
		fmt.Fprintln(os.Stderr, "pkgmeta:", err)
		os.Exit(1)
	}
	if err := os.MkdirAll(*flagOut, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "pkgmeta:", err)
		os.Exit(1)
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(*flagOut, name), data, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "pkgmeta:", err)
			os.Exit(1)
		}
		fmt.Printf("pkgmeta: 写入 %s\n", filepath.Join(*flagOut, name))
	}
}

// readSums 解析 `sha256sum` 输出（`<hash>  <file>` 或 `<hash> *<file>`）。
func readSums(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	sums := map[string]string{}
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			continue
		}
		hash := fields[0]
		name := strings.TrimPrefix(fields[1], "*")
		m := archiveRe.FindStringSubmatch(name)
		if m == nil {
			continue
		}
		sums[m[1]+"-"+m[2]] = hash
	}
	if len(sums) == 0 {
		return nil, fmt.Errorf("%s 里没有可识别的归档（期望 mygo-ant-design-gallery-<版本>-<系统>-<架构>.zip/tar.gz）", path)
	}
	return sums, nil
}

// render 渲染两份清单，返回文件名 → 内容。
func render(version, repo string, sums map[string]string) (map[string][]byte, error) {
	data := struct {
		Version string
		Repo    string
		Sums    map[string]string
	}{version, repo, sums}

	files := map[string][]byte{}
	for _, it := range []struct {
		tmpl, out string
		need      []string
	}{
		{*flagBrew, "mygo-ant-design-gallery.rb", []string{"darwin-amd64", "darwin-arm64", "linux-amd64", "linux-arm64"}},
		{*flagScoop, "mygo-ant-design-gallery.json", []string{"windows-amd64"}},
	} {
		for _, key := range it.need {
			if sums[key] == "" {
				return nil, fmt.Errorf("%s 缺少 %s 归档的 SHA256", it.out, key)
			}
		}
		text, err := os.ReadFile(it.tmpl)
		if err != nil {
			return nil, err
		}
		t, err := template.New(it.out).Option("missingkey=error").Parse(string(text))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", it.tmpl, err)
		}
		var b strings.Builder
		if err := t.Execute(&b, data); err != nil {
			return nil, fmt.Errorf("%s: %w", it.tmpl, err)
		}
		files[it.out] = []byte(b.String())
	}
	return files, nil
}
